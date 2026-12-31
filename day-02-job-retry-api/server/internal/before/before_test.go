package before

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"jobretry/internal/task"
)

// Các test này ĐẠT khi lỗi còn đó: chúng là bằng chứng cho bảng lỗi trong README.
// Lỗi race và lỗi sập server không có test, vì chúng làm hỏng cả lượt chạy test.

func TestBugDuplicateJobs(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	s := NewServer(func(context.Context, string, int) error { <-block; return nil })
	for range 2 {
		req := httptest.NewRequest("POST", "/jobs", strings.NewReader(`{"kind":"ok"}`))
		req.Header.Set("Idempotency-Key", "same")
		s.submit(httptest.NewRecorder(), req)
	}
	if len(s.jobs) != 2 {
		t.Fatalf("mong đợi lỗi tạo trùng, có %d job", len(s.jobs))
	}
}

func TestBugJobDiesWithRequest(t *testing.T) {
	result := make(chan error, maxRetries+1)
	s := NewServer(func(ctx context.Context, _ string, _ int) error {
		<-ctx.Done()
		result <- ctx.Err()
		return ctx.Err()
	})
	mux := http.NewServeMux()
	s.Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	res, err := http.Post(srv.URL+"/jobs", "application/json", strings.NewReader(`{"kind":"ok"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("mong đợi job bị hủy theo request")
	}
}

func TestBugRetriesPermanentErrorOnceTooOften(t *testing.T) {
	calls := 0
	s := NewServer(func(context.Context, string, int) error { calls++; return task.ErrPermanent })
	s.process(context.Background(), &Job{})
	if calls != 4 {
		t.Fatalf("mong đợi 4 lần thử dù comment ghi tối đa 3, có %d", calls)
	}
}

func TestBugRetryRunsFinishedJobAgain(t *testing.T) {
	block := make(chan struct{})
	started := make(chan struct{})
	s := NewServer(func(context.Context, string, int) error {
		close(started)
		<-block
		return nil
	})
	defer close(block)
	s.jobs["1"] = &Job{ID: "1", Status: "SUCCEEDED"}
	mux := http.NewServeMux()
	s.Routes(mux)
	mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/jobs/1/retry", nil))
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mong đợi job đã xong bị chạy lại")
	}
}
