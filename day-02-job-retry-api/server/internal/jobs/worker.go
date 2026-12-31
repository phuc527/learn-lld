package jobs

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"jobretry/internal/task"
)

// work là vòng lặp của một worker, dừng khi Manager đóng.
func (m *Manager) work() {
	for r := range m.queue {
		kind, attempt, ok := m.begin(r)
		if !ok {
			return
		}
		m.finish(r, m.attempt(r.ID, kind, attempt))
	}
}

func (m *Manager) begin(r *record) (kind string, attempt int, ok bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return "", 0, false
	}
	r.Status = Running
	r.tries++
	r.startedAt = time.Now()
	return r.Kind, r.tries, true
}

// attempt chạy một lần thử ngoài khóa, có hạn thời gian riêng.
func (m *Manager) attempt(id, kind string, attempt int) (err error) {
	ctx, cancel := context.WithTimeout(m.ctx, m.cfg.AttemptTimeout)
	defer cancel()
	// Panic trong goroutine sẽ làm sập cả server, nên phải chặn ở đây.
	defer func() {
		if p := recover(); p != nil {
			log.Printf("%s panic: %v", id, p)
			err = fmt.Errorf("%w: job gặp sự cố", task.ErrPermanent)
		}
	}()
	return m.run(ctx, kind, attempt)
}

// finish ghi kết quả và quyết định: xong, thất bại hẳn, hay chờ thử lại.
func (m *Manager) finish(r *record, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	r.Attempts = append(r.Attempts, Attempt{
		DurationMs: time.Since(r.startedAt).Milliseconds(),
		Error:      message(err),
	})
	switch {
	case err == nil:
		r.Status = Succeeded
		m.active--
	case errors.Is(err, task.ErrPermanent), r.tries >= m.cfg.MaxAttempts:
		r.Status = Failed
		m.active--
	default:
		delay := backoff(m.cfg.BaseDelay, m.cfg.MaxDelay, r.tries)
		r.Status = WaitingRetry
		r.retryAt = time.Now().Add(delay)
		// Chờ bằng timer nên không chiếm worker.
		time.AfterFunc(delay, func() { m.requeue(r) })
	}
}

func (m *Manager) requeue(r *record) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.closed {
		m.enqueue(r)
	}
}

func message(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return "quá thời gian cho phép"
	}
	return err.Error()
}

// backoff nhân đôi thời gian chờ sau mỗi lần thử, tối đa limit.
// Kết quả nằm ngẫu nhiên trong nửa trên [d/2, d], để các job hỏng cùng lúc
// không cùng quay lại dồn vào dịch vụ đang yếu.
func backoff(base, limit time.Duration, tries int) time.Duration {
	d := base
	for i := 1; i < tries && d < limit; i++ {
		d *= 2
	}
	d = min(d, limit)
	return d/2 + rand.N(d/2+1)
}
