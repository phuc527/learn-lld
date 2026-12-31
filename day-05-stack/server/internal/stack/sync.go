package stack

import (
	"errors"
	"sync"
)

// ErrFull báo stack đã đủ sức chứa.
var ErrFull = errors.New("stack is full")

// Snapshot là ảnh chụp toàn bộ stack tại một thời điểm. Các danh sách xếp từ
// đỉnh xuống đáy; Top và Min là nil nếu stack rỗng.
type Snapshot[T any] struct {
	Items    []T      `json:"items"`
	Mins     []Run[T] `json:"mins"`
	Top      *T       `json:"top"`
	Min      *T       `json:"min"`
	Capacity int      `json:"capacity"`
}

// SyncStack là MinStack có sức chứa tối đa, dùng được từ nhiều goroutine.
//
// Mỗi method là một bước trọn vẹn, nhưng hai method gọi liền nhau thì không:
// goroutine khác có thể chen vào giữa. Hãy gọi Pop rồi xem ok, thay vì kiểm tra
// Len trước.
type SyncStack[T any] struct {
	mu       sync.Mutex
	stack    *MinStack[T]
	capacity int
}

// NewSync tạo SyncStack chứa tối đa capacity phần tử.
func NewSync[T any](capacity int, compare func(a, b T) int) *SyncStack[T] {
	return &SyncStack[T]{stack: NewMin(compare), capacity: capacity}
}

// Push đặt v lên đỉnh, hoặc trả ErrFull nếu đã đầy.
func (s *SyncStack[T]) Push(v T) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stack.Len() >= s.capacity {
		return ErrFull
	}
	s.stack.Push(v)
	return nil
}

// Pop lấy phần tử trên đỉnh ra. ok là false nếu stack rỗng.
func (s *SyncStack[T]) Pop() (v T, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stack.Pop()
}

// Peek xem phần tử trên đỉnh mà không lấy ra. ok là false nếu stack rỗng.
func (s *SyncStack[T]) Peek() (v T, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stack.Peek()
}

// Min xem phần tử nhỏ nhất. ok là false nếu stack rỗng.
func (s *SyncStack[T]) Min() (v T, ok bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stack.Min()
}

// Len trả số phần tử lúc gọi; con số có thể cũ ngay khi hàm trả về.
func (s *SyncStack[T]) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stack.Len()
}

// Clear bỏ hết phần tử.
func (s *SyncStack[T]) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stack = NewMin(s.stack.compare)
}

// Snapshot chép toàn bộ stack trong một lần khóa, nên các phần luôn khớp nhau.
func (s *SyncStack[T]) Snapshot() Snapshot[T] {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := Snapshot[T]{
		Items:    s.stack.items.Items(),
		Mins:     s.stack.mins.Items(),
		Capacity: s.capacity,
	}
	if len(snap.Items) > 0 {
		snap.Top = &snap.Items[0]
		snap.Min = &snap.Mins[0].Value
	}
	return snap
}
