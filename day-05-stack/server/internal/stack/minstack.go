package stack

// Run là một giá trị nhỏ nhất và số lần nó được push khi đang nhỏ nhất.
type Run[T any] struct {
	Value T   `json:"value"`
	Count int `json:"count"`
}

// MinStack là Stack biết phần tử nhỏ nhất trong O(1). Không an toàn khi nhiều
// goroutine cùng dùng.
type MinStack[T any] struct {
	items   Stack[T]
	mins    Stack[Run[T]] // Càng gần đỉnh càng nhỏ; đỉnh là min hiện tại.
	compare func(a, b T) int
}

// NewMin tạo MinStack. compare trả số âm nếu a < b, 0 nếu bằng, dương nếu a > b,
// giống cmp.Compare. Đảo dấu của nó thì có stack biết phần tử lớn nhất.
func NewMin[T any](compare func(a, b T) int) *MinStack[T] {
	return &MinStack[T]{compare: compare}
}

// Push đặt v lên đỉnh.
func (s *MinStack[T]) Push(v T) {
	s.items.Push(v)
	run := s.mins.top()
	switch {
	case run == nil || s.compare(v, run.Value) < 0:
		s.mins.Push(Run[T]{Value: v, Count: 1})
	case s.compare(v, run.Value) == 0:
		run.Count++
	}
	// v lớn hơn min thì bỏ qua: v luôn bị lấy ra trước min nằm bên dưới nó.
}

// Pop lấy phần tử trên đỉnh ra. ok là false nếu stack rỗng.
func (s *MinStack[T]) Pop() (v T, ok bool) {
	v, ok = s.items.Pop()
	if !ok {
		return v, false
	}
	run := s.mins.top()
	if s.compare(v, run.Value) == 0 {
		run.Count--
		if run.Count == 0 {
			s.mins.Pop()
		}
	}
	return v, true
}

// Peek xem phần tử trên đỉnh mà không lấy ra. ok là false nếu stack rỗng.
func (s *MinStack[T]) Peek() (v T, ok bool) {
	return s.items.Peek()
}

// Min xem phần tử nhỏ nhất. ok là false nếu stack rỗng.
func (s *MinStack[T]) Min() (v T, ok bool) {
	run, ok := s.mins.Peek()
	return run.Value, ok
}

// Len trả số phần tử.
func (s *MinStack[T]) Len() int {
	return s.items.Len()
}
