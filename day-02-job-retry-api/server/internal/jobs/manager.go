package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"jobretry/internal/task"
)

var (
	ErrNotFound     = errors.New("không tìm thấy job")
	ErrInvalidKind  = errors.New("loại job không hợp lệ")
	ErrKeyReused    = errors.New("Idempotency-Key đã dùng cho một job khác")
	ErrNotRetryable = errors.New("chỉ chạy lại được job đã thất bại")
	ErrBusy         = errors.New("hệ thống đang quá tải, hãy thử lại sau")
	ErrClosed       = errors.New("server đang tắt")
)

type Config struct {
	Workers        int
	Capacity       int // số job chưa xong tối đa
	MaxAttempts    int
	AttemptTimeout time.Duration
	BaseDelay      time.Duration
	MaxDelay       time.Duration
}

// Manager nhận job, chạy bằng số worker cố định và tự thử lại khi lỗi tạm thời.
//
// ponytail: mọi job và key nằm mãi trong RAM. Hệ thống thật cần lưu vào
// database hoặc queue bền vững, và có hạn xóa cho job cũ.
type Manager struct {
	cfg Config
	run task.Runner

	// ctx sống cùng Manager, không theo request nào.
	ctx     context.Context
	cancel  context.CancelFunc
	workers sync.WaitGroup

	mu     sync.Mutex
	jobs   map[string]*record
	order  []*record
	keys   map[string]*record
	active int // số job chưa xong
	closed bool
	// queue chứa được Capacity job. Vì active <= Capacity và mỗi job
	// chỉ nằm trong queue một lần, gửi vào queue không bao giờ phải chờ.
	queue chan *record
}

func NewManager(cfg Config, run task.Runner) *Manager {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Manager{
		cfg: cfg, run: run, ctx: ctx, cancel: cancel,
		jobs:  map[string]*record{},
		keys:  map[string]*record{},
		queue: make(chan *record, cfg.Capacity),
	}
	for range cfg.Workers {
		m.workers.Go(m.work)
	}
	return m
}

// Submit nhận job. Gọi lại với cùng key và cùng loại sẽ nhận lại job cũ,
// với replayed là true.
func (m *Manager) Submit(key, kind string) (job Job, replayed bool, err error) {
	if !task.Valid(kind) {
		return Job{}, false, ErrInvalidKind
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	// Kiểm tra key trước sức chứa: gửi lại không tạo thêm việc nên luôn được nhận.
	if r, ok := m.keys[key]; ok {
		if r.Kind != kind {
			return Job{}, false, ErrKeyReused
		}
		return r.snapshot(), true, nil
	}
	r := &record{Job: Job{
		ID:       fmt.Sprintf("JOB-%04d", len(m.order)+1),
		Kind:     kind,
		Attempts: []Attempt{},
	}}
	if err := m.activate(r); err != nil {
		return Job{}, false, err
	}
	m.jobs[r.ID] = r
	m.keys[key] = r
	m.order = append(m.order, r)
	return r.snapshot(), false, nil
}

// Retry chạy lại một job đã thất bại, với đủ số lần thử mới.
func (m *Manager) Retry(id string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.jobs[id]
	if !ok {
		return Job{}, ErrNotFound
	}
	// Kiểm tra và đổi trạng thái trong cùng một lần giữ khóa,
	// nên nhiều lệnh retry cùng lúc chỉ có một lệnh thành công.
	if r.Status != Failed {
		return Job{}, ErrNotRetryable
	}
	if err := m.activate(r); err != nil {
		return Job{}, err
	}
	r.tries = 0
	return r.snapshot(), nil
}

// activate giữ một chỗ và đưa job vào hàng đợi. Phải giữ m.mu khi gọi.
func (m *Manager) activate(r *record) error {
	if m.closed {
		return ErrClosed
	}
	if m.active >= m.cfg.Capacity {
		return ErrBusy
	}
	m.active++
	m.enqueue(r)
	return nil
}

// enqueue phải được gọi khi giữ m.mu và Manager chưa đóng.
func (m *Manager) enqueue(r *record) {
	r.Status = Queued
	m.queue <- r
}

func (m *Manager) Get(id string) (Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.jobs[id]
	if !ok {
		return Job{}, ErrNotFound
	}
	return r.snapshot(), nil
}

// List trả tối đa limit job, mới nhất trước.
func (m *Manager) List(limit int) []Job {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Job, 0, min(limit, len(m.order)))
	for i := len(m.order) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.order[i].snapshot())
	}
	return out
}

// Close ngừng nhận job và chờ các lần thử đang chạy.
// Khi ctx hết hạn, nó hủy các lần thử đó rồi trả lỗi của ctx.
func (m *Manager) Close(ctx context.Context) error {
	m.mu.Lock()
	if !m.closed {
		m.closed = true
		close(m.queue)
	}
	m.mu.Unlock()
	defer m.cancel()

	done := make(chan struct{})
	go func() {
		m.workers.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
