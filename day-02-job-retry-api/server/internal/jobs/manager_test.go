package jobs

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"jobretry/internal/task"
)

var fast = Config{
	Workers: 2, Capacity: 2, MaxAttempts: 4,
	AttemptTimeout: 20 * time.Millisecond, BaseDelay: time.Millisecond, MaxDelay: 4 * time.Millisecond,
}

func start(t *testing.T, run task.Runner) *Manager {
	t.Helper()
	m := NewManager(fast, run)
	t.Cleanup(func() { m.Close(context.Background()) })
	return m
}

func submit(t *testing.T, m *Manager, key, kind string) Job {
	t.Helper()
	job, _, err := m.Submit(key, kind)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func waitFor(t *testing.T, m *Manager, id string, want Status) Job {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if job, _ := m.Get(id); job.Status == want {
			return job
		}
		time.Sleep(time.Millisecond)
	}
	job, _ := m.Get(id)
	t.Fatalf("chờ %s, đang là %+v", want, job)
	return job
}

func TestOutcomes(t *testing.T) {
	m := start(t, func(ctx context.Context, kind string, attempt int) error {
		switch kind {
		case "flaky":
			if attempt < 3 {
				return errors.New("tạm thời")
			}
			return nil
		case "invalid":
			return task.ErrPermanent
		case "slow":
			<-ctx.Done()
			return ctx.Err()
		}
		panic("hỏng")
	})
	for _, c := range []struct {
		kind     string
		want     Status
		attempts int
	}{
		{"flaky", Succeeded, 3},
		{"invalid", Failed, 1},
		{"slow", Failed, 4},
		{"ok", Failed, 1}, // panic không làm sập server
	} {
		job := waitFor(t, m, submit(t, m, c.kind, c.kind).ID, c.want)
		if len(job.Attempts) != c.attempts {
			t.Errorf("%s: %d lần thử, cần %d", c.kind, len(job.Attempts), c.attempts)
		}
	}
}

func TestIdempotencyAndCapacity(t *testing.T) {
	block := make(chan struct{})
	m := start(t, func(context.Context, string, int) error { <-block; return nil })
	defer close(block)
	first := submit(t, m, "a", "ok")
	submit(t, m, "b", "ok")
	if _, _, err := m.Submit("c", "ok"); !errors.Is(err, ErrBusy) {
		t.Errorf("đầy: %v", err)
	}
	if again, replayed, err := m.Submit("a", "ok"); err != nil || !replayed || again.ID != first.ID {
		t.Error("cùng key phải trả lại job cũ, kể cả khi đầy")
	}
	if _, _, err := m.Submit("a", "slow"); !errors.Is(err, ErrKeyReused) {
		t.Errorf("cùng key khác loại: %v", err)
	}
	if _, err := m.Retry(first.ID); !errors.Is(err, ErrNotRetryable) {
		t.Errorf("retry job chưa xong: %v", err)
	}
}

func TestConcurrentRetryRunsOnce(t *testing.T) {
	var calls atomic.Int32
	m := start(t, func(context.Context, string, int) error { calls.Add(1); return task.ErrPermanent })
	id := submit(t, m, "a", "invalid").ID
	waitFor(t, m, id, Failed)

	// Từ đây job bị giữ lại, để không kịp thất bại lần nữa giữa các lệnh retry.
	block := make(chan struct{})
	m.mu.Lock()
	m.run = func(context.Context, string, int) error { calls.Add(1); <-block; return nil }
	m.mu.Unlock()
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := m.Retry(id); err == nil {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	close(block)
	waitFor(t, m, id, Succeeded)
	if ok.Load() != 1 || calls.Load() != 2 {
		t.Fatalf("%d lệnh retry thành công, %d lần chạy", ok.Load(), calls.Load())
	}
}

func TestCloseWaitsForRunningJob(t *testing.T) {
	started, block := make(chan struct{}), make(chan struct{})
	m := NewManager(fast, func(context.Context, string, int) error { close(started); <-block; return nil })
	id := submit(t, m, "a", "ok").ID
	<-started
	expired, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.Close(expired); !errors.Is(err, context.Canceled) {
		t.Fatalf("job còn chạy thì Close phải báo hết hạn: %v", err)
	}
	if _, _, err := m.Submit("b", "ok"); !errors.Is(err, ErrClosed) {
		t.Errorf("đã đóng: %v", err)
	}
	close(block)
	if err := m.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	waitFor(t, m, id, Succeeded)
}

func TestBackoffGrowsAndIsCapped(t *testing.T) {
	for tries, d := range map[int]time.Duration{1: 1, 2: 2, 3: 4, 4: 8, 5: 10, 100: 10} {
		d *= time.Second
		for range 50 {
			if got := backoff(time.Second, 10*time.Second, tries); got < d/2 || got > d {
				t.Fatalf("lần %d: %v ngoài [%v, %v]", tries, got, d/2, d)
			}
		}
	}
}

func TestHTTP(t *testing.T) {
	m := start(t, func(context.Context, string, int) error { return nil })
	mux := http.NewServeMux()
	m.Routes(mux)
	for _, c := range []struct {
		method, path, key, body string
		want                    int
	}{
		{"POST", "/api/jobs", "", `{"kind":"ok"}`, 400},
		{"POST", "/api/jobs", "k", `{`, 400},
		{"POST", "/api/jobs", "k", `{"kind":"x"}`, 400},
		{"POST", "/api/jobs", "k", `{"kind":"ok"}`, 202},
		{"POST", "/api/jobs/JOB-0001/retry", "", "", 409},
		{"POST", "/api/jobs/none/retry", "", "", 404},
		{"GET", "/api/jobs/none", "", "", 404},
		{"GET", "/api/jobs/JOB-0001/retry", "", "", 405},
	} {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		req.Header.Set("Idempotency-Key", c.key)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s %s: %d, cần %d", c.method, c.path, c.body, rec.Code, c.want)
		}
	}
}
