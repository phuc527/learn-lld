package stack

import (
	"cmp"
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestCapacity(t *testing.T) {
	s := NewSync(2, cmp.Compare[int])
	for _, v := range []int{1, 2} {
		if err := s.Push(v); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Push(0); !errors.Is(err, ErrFull) {
		t.Errorf("Push khi đầy = %v, cần ErrFull", err)
	}
	if v, _ := s.Min(); v != 1 || s.Len() != 2 {
		t.Errorf("Push bị từ chối vẫn làm đổi stack: min %d, len %d", v, s.Len())
	}
	s.Pop()
	if err := s.Push(0); err != nil {
		t.Errorf("Push sau khi có chỗ = %v", err)
	}
}

func TestClearAndSnapshot(t *testing.T) {
	s := NewSync(3, cmp.Compare[int])
	s.Push(4)
	s.Push(7)
	snap := s.Snapshot()
	if *snap.Top != 7 || *snap.Min != 4 || snap.Capacity != 3 {
		t.Errorf("snapshot sai: top %d, min %d", *snap.Top, *snap.Min)
	}
	s.Clear()
	if !slices.Equal(snap.Items, []int{7, 4}) {
		t.Errorf("snapshot cũ bị đổi theo stack: %v", snap.Items)
	}
	empty := s.Snapshot()
	if empty.Top != nil || empty.Min != nil || empty.Items == nil || empty.Mins == nil {
		t.Errorf("snapshot rỗng cần top/min là nil và danh sách khác nil: %+v", empty)
	}
	s.Push(9)
	if v, ok := s.Min(); v != 9 || !ok {
		t.Errorf("Min sau Clear = %d, %v", v, ok)
	}
}

// Mỗi giá trị được push một lần thì phải được pop đúng một lần.
func TestConcurrentPushPop(t *testing.T) {
	const workers, each = 8, 500
	s := NewSync(workers*each, cmp.Compare[int])
	popped := make([][]int, workers)
	stop := make(chan struct{})
	var writers, reader sync.WaitGroup
	for w := range workers {
		writers.Go(func() {
			for i := range each {
				if err := s.Push(w*each + i); err != nil {
					t.Error(err)
				}
				if i%2 == 0 {
					if v, ok := s.Pop(); ok {
						popped[w] = append(popped[w], v)
					}
				}
			}
		})
	}
	reader.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
				checkSnapshot(t, s.Snapshot())
			}
		}
	})
	writers.Wait()
	close(stop)
	reader.Wait()

	all := slices.Concat(popped...)
	for v, ok := s.Pop(); ok; v, ok = s.Pop() {
		all = append(all, v)
	}
	slices.Sort(all)
	if len(all) != workers*each {
		t.Fatalf("lấy ra %d phần tử, cần %d", len(all), workers*each)
	}
	for i, v := range all {
		if v != i {
			t.Fatalf("mất hoặc trùng phần tử gần giá trị %d", i)
		}
	}
}

func checkSnapshot(t *testing.T, snap Snapshot[int]) {
	if len(snap.Items) == 0 {
		if snap.Min != nil {
			t.Error("stack rỗng mà vẫn có min")
		}
		return
	}
	if want := slices.Min(snap.Items); *snap.Min != want {
		t.Errorf("snapshot lệch: min = %d, cần %d", *snap.Min, want)
	}
	// Push lại các phần tử từ đáy lên thì phải ra đúng stack phụ đó.
	replay := NewMin(cmp.Compare[int])
	for _, v := range slices.Backward(snap.Items) {
		replay.Push(v)
	}
	if want := replay.mins.Items(); !slices.Equal(snap.Mins, want) || *snap.Top != snap.Items[0] {
		t.Errorf("snapshot lệch: top %d, stack phụ %v, cần %v", *snap.Top, snap.Mins, want)
	}
}
