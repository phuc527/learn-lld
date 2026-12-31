// Package stack có ba kiểu stack, mỗi kiểu thêm một khả năng cho kiểu trước.
package stack

import "slices"

// Stack là ngăn xếp LIFO. Giá trị zero dùng được ngay. Không an toàn khi nhiều
// goroutine cùng dùng.
type Stack[T any] struct {
	items []T // Đỉnh ở cuối slice, nên push và pop không phải dời phần tử.
}

// Push đặt v lên đỉnh.
func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

// Pop lấy phần tử trên đỉnh ra. ok là false nếu stack rỗng.
func (s *Stack[T]) Pop() (v T, ok bool) {
	top := s.top()
	if top == nil {
		return v, false
	}
	v = *top
	// Xóa ô vừa lấy, nếu không slice vẫn giữ con trỏ và GC không thu hồi được.
	clear(s.items[len(s.items)-1:])
	s.items = s.items[:len(s.items)-1]
	return v, true
}

// Peek xem phần tử trên đỉnh mà không lấy ra. ok là false nếu stack rỗng.
func (s *Stack[T]) Peek() (v T, ok bool) {
	top := s.top()
	if top == nil {
		return v, false
	}
	return *top, true
}

// Len trả số phần tử.
func (s *Stack[T]) Len() int {
	return len(s.items)
}

// Items trả bản sao các phần tử, từ đỉnh xuống đáy.
func (s *Stack[T]) Items() []T {
	items := make([]T, len(s.items))
	copy(items, s.items)
	slices.Reverse(items)
	return items
}

// top trả con trỏ tới đỉnh để sửa tại chỗ, hoặc nil nếu rỗng.
func (s *Stack[T]) top() *T {
	if len(s.items) == 0 {
		return nil
	}
	return &s.items[len(s.items)-1]
}
