// Package race cho thấy khóa từng method vẫn chưa đủ, nếu người gọi ghép nhiều
// method lại với nhau.
package race

import (
	"cmp"
	"sync"
	"sync/atomic"

	"stacklab/internal/stack"
)

// CheckThenPop là kết quả của cách "nếu còn phần tử thì lấy".
type CheckThenPop struct {
	SawItem int64 `json:"sawItem"` // Số worker thấy stack còn phần tử.
	Got     int64 `json:"got"`
	Missed  int64 `json:"missed"` // Thấy còn, nhưng đến lúc lấy thì đã hết.
}

// PopOnly là kết quả của cách chỉ gọi Pop rồi xem ok.
type PopOnly struct {
	Got       int64 `json:"got"`
	ToldEmpty int64 `json:"toldEmpty"`
}

// RunCheckThenPop cho mỗi worker gọi Len, rồi Pop nếu thấy còn phần tử.
// Các worker đợi nhau ở giữa hai bước, để lỗi xảy ra lần nào cũng như nhau.
func RunCheckThenPop(items, workers int) CheckThenPop {
	s := filled(items)
	var saw, got, missed atomic.Int64
	var checked, done sync.WaitGroup
	checked.Add(workers)
	for range workers {
		done.Go(func() {
			hasItem := s.Len() > 0
			checked.Done()
			checked.Wait() // Mọi worker đã kiểm tra xong, chưa ai lấy.
			if !hasItem {
				return
			}
			saw.Add(1)
			if _, ok := s.Pop(); ok {
				got.Add(1)
			} else {
				missed.Add(1)
			}
		})
	}
	done.Wait()
	return CheckThenPop{SawItem: saw.Load(), Got: got.Load(), Missed: missed.Load()}
}

// RunPopOnly cho mỗi worker gọi Pop đúng một lần.
func RunPopOnly(items, workers int) PopOnly {
	s := filled(items)
	var got, empty atomic.Int64
	var done sync.WaitGroup
	for range workers {
		done.Go(func() {
			if _, ok := s.Pop(); ok {
				got.Add(1)
			} else {
				empty.Add(1)
			}
		})
	}
	done.Wait()
	return PopOnly{Got: got.Load(), ToldEmpty: empty.Load()}
}

func filled(items int) *stack.SyncStack[int] {
	s := stack.NewSync(items, cmp.Compare[int])
	for i := range items {
		// Sức chứa bằng đúng số phần tử nên không thể đầy.
		_ = s.Push(i)
	}
	return s
}
