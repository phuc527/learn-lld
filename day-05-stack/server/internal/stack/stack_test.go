package stack

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

func TestStackIsLIFO(t *testing.T) {
	var s Stack[string] // Giá trị zero phải dùng được ngay.
	if _, ok := s.Pop(); ok {
		t.Error("Pop trên stack rỗng phải trả ok = false")
	}
	if _, ok := s.Peek(); ok {
		t.Error("Peek trên stack rỗng phải trả ok = false")
	}
	s.Push("a")
	s.Push("b")
	if v, ok := s.Peek(); v != "b" || !ok || s.Len() != 2 {
		t.Errorf("Peek = %q, %v và Len = %d; cần b, true, 2", v, ok, s.Len())
	}
	if got := s.Items(); !slices.Equal(got, []string{"b", "a"}) {
		t.Errorf("Items = %v, cần đỉnh đứng đầu", got)
	}
	for _, want := range []string{"b", "a"} {
		if v, ok := s.Pop(); v != want || !ok {
			t.Errorf("Pop = %q, %v; cần %q", v, ok, want)
		}
	}
}

func TestPopReleasesValue(t *testing.T) {
	var s Stack[*int]
	s.Push(new(int))
	s.Pop()
	if s.items[:1][0] != nil {
		t.Error("slice vẫn giữ con trỏ của phần tử đã lấy ra")
	}
}

func TestMinWithDuplicates(t *testing.T) {
	s := NewMin(cmp.Compare[int])
	if _, ok := s.Min(); ok {
		t.Error("Min trên stack rỗng phải trả ok = false")
	}
	for _, v := range []int{5, 3, 8, 3, 3} {
		s.Push(v)
	}
	want := []Run[int]{{Value: 3, Count: 3}, {Value: 5, Count: 1}}
	if got := s.mins.Items(); !slices.Equal(got, want) {
		t.Errorf("stack phụ = %v, cần %v", got, want)
	}
	for _, want := range []int{3, 3, 3, 5} {
		s.Pop()
		if got, _ := s.Min(); got != want {
			t.Errorf("Min = %d, cần %d", got, want)
		}
	}
	s.Pop()
	if _, ok := s.Min(); ok || s.mins.Len() != 0 {
		t.Error("stack rỗng thì stack phụ cũng phải rỗng")
	}
}

// So với cách tính chậm nhưng chắc chắn đúng: duyệt cả stack.
func TestMinMatchesFullScan(t *testing.T) {
	compares := map[string]func(a, b int) int{
		"min": cmp.Compare[int],
		"max": func(a, b int) int { return cmp.Compare(b, a) },
	}
	for name, compare := range compares {
		t.Run(name, func(t *testing.T) {
			rng := rand.New(rand.NewPCG(1, 2))
			s := NewMin(compare)
			var model []int
			for step := range 20_000 {
				if rng.IntN(100) < 52 {
					v := rng.IntN(10) // Khoảng hẹp để có nhiều giá trị lặp.
					s.Push(v)
					model = append(model, v)
				} else if v, ok := s.Pop(); ok != (len(model) > 0) {
					t.Fatalf("bước %d: Pop trả ok = %v khi có %d phần tử", step, ok, len(model))
				} else if ok {
					if want := model[len(model)-1]; v != want {
						t.Fatalf("bước %d: Pop = %d, cần %d", step, v, want)
					}
					model = model[:len(model)-1]
				}
				got, ok := s.Min()
				if ok != (len(model) > 0) || s.Len() != len(model) {
					t.Fatalf("bước %d: ok = %v, Len = %d, cần %d phần tử", step, ok, s.Len(), len(model))
				}
				if ok && got != slices.MinFunc(model, compare) {
					t.Fatalf("bước %d: Min = %d với %v", step, got, model)
				}
			}
		})
	}
}

func TestMinWithCustomType(t *testing.T) {
	type task struct {
		name     string
		priority int
	}
	s := NewMin(func(a, b task) int { return cmp.Compare(a.priority, b.priority) })
	s.Push(task{"viết", 2})
	s.Push(task{"sửa lỗi", 1})
	s.Push(task{"dọn", 3})
	if got, _ := s.Min(); got.name != "sửa lỗi" {
		t.Errorf("Min = %v, cần việc có priority 1", got)
	}
}
