package player

import (
	"errors"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"
)

func TestRemove(t *testing.T) {
	r := newRig(t, 4)
	r.must(r.PlayItem(2))
	r.wait(time.Second)
	r.must(r.Remove(1)) // Trước bài đang phát.
	r.must(r.Remove(4)) // Sau bài đang phát.
	r.expect(Playing, 2, time.Second)
	r.must(r.Remove(2)) // Đang phát: bài kế thế chỗ.
	r.expect(Playing, 3, 0)
	r.must(r.Remove(3)) // Mục cuối cùng.
	r.expect(Stopped, 0, 0)

	if _, err := r.Remove(3); !errors.Is(err, ErrItemNotFound) {
		t.Fatalf("xóa hai lần: %v", err)
	}
	if _, err := r.Play(); !errors.Is(err, ErrEmptyQueue) {
		t.Fatalf("phát hàng đợi trống: %v", err)
	}
	r.setShuffle(true) // Không được panic khi trống.
	r.must(r.Stop())
	r.must(r.Add("canon"))
	r.must(r.Play())
	r.expect(Playing, 5, 0)
}

func TestRemoveLastWhilePlaying(t *testing.T) {
	r := newRig(t, 3)
	r.must(r.PlayItem(3))
	r.must(r.Remove(3)) // Không lặp: hết danh sách.
	r.expect(Stopped, 1, 0)

	r.setRepeat(RepeatAll)
	r.must(r.PlayItem(2))
	r.must(r.Remove(2)) // Có lặp: về bài đầu và phát tiếp.
	r.expect(Playing, 1, 0)
}

func TestAddWhileShuffled(t *testing.T) {
	r := newRig(t, 10)
	r.setShuffle(true)
	r.must(r.Play())
	r.must(r.Next())
	r.must(r.Next())
	played := ids(r.order[:r.current+1])
	for range 50 {
		r.must(r.Add("canon"))
	}
	if !slices.Equal(played, ids(r.order[:3])) {
		t.Fatal("bài mới chen vào phần đã phát")
	}
	r.setShuffle(false)
	if len(r.order) != 60 || !slices.IsSorted(ids(r.order)) {
		t.Fatalf("sai thứ tự gốc: %v", ids(r.order))
	}
}

func TestLimitsAndBadInput(t *testing.T) {
	r := newRig(t, maxQueue)
	if _, err := r.Add("canon"); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("quá giới hạn: %v", err)
	}
	if _, err := r.Add("khong-co"); !errors.Is(err, ErrTrackNotFound) {
		t.Fatalf("bài lạ: %v", err)
	}
	on, bad := true, Repeat("twice")
	if _, err := r.SetModes(&on, &bad); !errors.Is(err, ErrBadRepeat) || r.State().Shuffle {
		t.Fatalf("repeat sai không được đổi shuffle: %v", err)
	}
}

// Chạy nhiều lệnh cùng lúc rồi kiểm tra hai danh sách vẫn khớp nhau.
func TestConcurrentCommands(t *testing.T) {
	p := New(lib(), time.Now, rand.New(rand.NewPCG(3, 4)))
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Go(func() {
			for i := range 100 {
				on := i%2 == 0
				p.Add("canon")
				p.Play()
				p.Next()
				p.SetModes(&on, nil)
				p.Previous()
				p.Remove(worker*100 + i)
				s := p.State()
				if len(s.Queue) > 0 && indexOf(s.Queue, s.CurrentID) < 0 {
					t.Error("mục hiện tại không nằm trong hàng đợi")
				}
			}
		})
	}
	wg.Wait()
	a, b := ids(p.queue), ids(p.order)
	slices.Sort(b)
	if !slices.Equal(a, b) {
		t.Fatalf("hai danh sách lệch nhau: %v và %v", a, b)
	}
}
