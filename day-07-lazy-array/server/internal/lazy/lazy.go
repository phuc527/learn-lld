// Package lazy có Array: một mảng chỉ tính phần tử khi có người đọc, và nhớ lại
// kết quả.
package lazy

import (
	"slices"
	"sync"
)

// Array là mảng không đổi, có độ dài cố định. Dùng được từ nhiều goroutine.
type Array[T any] struct {
	n       int
	compute func(i int) T
	// cells cấp phát bộ nhớ đệm ở lần đọc đầu tiên. Nó là nil với array nguồn,
	// vì dữ liệu đã có sẵn.
	cells func() []cell[T]
}

// cell là chỗ nhớ một phần tử. Khóa riêng cho từng phần tử, nên các phần tử khác
// nhau vẫn được tính song song.
type cell[T any] struct {
	mu   sync.Mutex
	done bool
	v    T
}

// From tạo Array từ items. Nó chép items, nên sửa items về sau không làm sai
// những gì đã nhớ.
func From[T any](items []T) *Array[T] {
	items = slices.Clone(items)
	return &Array[T]{n: len(items), compute: func(i int) T { return items[i] }}
}

// Map trả Array mới, có phần tử thứ i là f(phần tử thứ i của a). Nó tốn O(1):
// không gọi f, không chép và không cấp phát theo số phần tử.
//
// f phải luôn cho cùng kết quả với cùng đầu vào, và không được đọc Array mới
// này hay Array tạo ra từ nó, nếu không sẽ deadlock.
func (a *Array[T]) Map[U any](f func(T) U) *Array[U] {
	return &Array[U]{
		n:       a.n,
		compute: func(i int) U { return f(a.At(i)) },
		cells:   sync.OnceValue(func() []cell[U] { return make([]cell[U], a.n) }),
	}
}

// Len trả số phần tử.
func (a *Array[T]) Len() int { return a.n }

// At trả phần tử thứ i, và chỉ tính nó nếu chưa tính lần nào. i ngoài khoảng thì
// panic, giống slice.
func (a *Array[T]) At(i int) T {
	if a.cells == nil {
		return a.compute(i)
	}
	c := &a.cells()[i]
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.done {
		// Nếu compute panic thì done vẫn là false, và lần đọc sau sẽ tính lại.
		c.v = a.compute(i)
		c.done = true
	}
	return c.v
}

// Peek trả phần tử thứ i nếu đã tính, và không bao giờ tính nó.
func (a *Array[T]) Peek(i int) (v T, ok bool) {
	if a.cells == nil {
		return a.compute(i), true
	}
	c := &a.cells()[i]
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v, c.done
}

// IndexFunc trả vị trí đầu tiên thỏa match, hoặc -1. Nó dừng ngay khi tìm thấy,
// nên các phần tử phía sau không bị tính.
func (a *Array[T]) IndexFunc(match func(T) bool) int {
	for i := range a.n {
		if match(a.At(i)) {
			return i
		}
	}
	return -1
}

// Values tính mọi phần tử còn thiếu và trả một slice mới.
func (a *Array[T]) Values() []T {
	values := make([]T, a.n)
	for i := range values {
		values[i] = a.At(i)
	}
	return values
}
