package player

import (
	"errors"
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
	"time"

	"musicplayer/internal/library"
)

var lib = sync.OnceValue(func() *library.Library {
	l, err := library.New()
	if err != nil {
		panic(err)
	}
	return l
})

// rig là player với đồng hồ giả: test tự vặn giờ, không phải chờ.
type rig struct {
	*Player
	t     *testing.T
	clock time.Time
}

func newRig(t *testing.T, items int) *rig {
	r := &rig{t: t, clock: time.Unix(1000, 0)}
	r.Player = New(lib(), func() time.Time { return r.clock }, rand.New(rand.NewPCG(1, 2)))
	tracks := lib().Tracks()
	for i := range items {
		r.must(r.Add(tracks[i%len(tracks)].ID))
	}
	return r
}

func (r *rig) must(state State, err error) State {
	r.t.Helper()
	if err != nil {
		r.t.Fatal(err)
	}
	return state
}

func (r *rig) wait(d time.Duration) { r.clock = r.clock.Add(d) }

// length là thời lượng của mục có ID này.
func (r *rig) length(id int) time.Duration {
	return r.order[indexOf(r.order, id)].Track.Duration
}

func (r *rig) expect(status Status, id int, position time.Duration) {
	r.t.Helper()
	s := r.State()
	if s.Status != status || s.CurrentID != id || s.PositionMs != position.Milliseconds() {
		r.t.Fatalf("có %s mục %d tại %dms, cần %s mục %d tại %v",
			s.Status, s.CurrentID, s.PositionMs, status, id, position)
	}
}

func (r *rig) setRepeat(m Repeat) { r.must(r.SetModes(nil, &m)) }
func (r *rig) setShuffle(on bool) { r.must(r.SetModes(&on, nil)) }

func ids(items []Item) []int {
	out := []int{}
	for _, item := range items {
		out = append(out, item.ID)
	}
	return out
}

func TestPlayPauseStop(t *testing.T) {
	r := newRig(t, 2)
	r.expect(Stopped, 1, 0)
	r.must(r.Pause()) // Chưa phát thì tạm dừng không có tác dụng.
	r.expect(Stopped, 1, 0)

	r.must(r.Play())
	r.wait(4 * time.Second)
	r.must(r.Play()) // Bấm phát hai lần không làm mất vị trí.
	r.expect(Playing, 1, 4*time.Second)

	r.must(r.Pause())
	r.wait(time.Hour)
	r.expect(Paused, 1, 4*time.Second)

	r.must(r.Play())
	r.wait(time.Second)
	r.expect(Playing, 1, 5*time.Second)
	r.must(r.Stop())
	r.expect(Stopped, 1, 0)
}

func TestTracksEndByThemselves(t *testing.T) {
	r := newRig(t, 3)
	r.must(r.Play())
	r.wait(r.length(1))
	r.expect(Playing, 2, 0)
	// Không ai hỏi trong lúc bài 2 hết: phần thừa phải tính vào bài 3.
	r.wait(r.length(2) + 2*time.Second)
	r.expect(Playing, 3, 2*time.Second)
	r.wait(time.Hour)
	r.expect(Stopped, 1, 0)
}

func TestRepeat(t *testing.T) {
	r := newRig(t, 3)
	round := r.length(1) + r.length(2) + r.length(3)

	r.setRepeat(RepeatAll)
	r.must(r.Play())
	r.wait(1_000_000*round + r.length(1) + time.Second)
	r.expect(Playing, 2, time.Second)

	r.setRepeat(RepeatOne)
	r.wait(1_000_000 * r.length(2))
	r.expect(Playing, 2, time.Second)
	r.must(r.Next()) // Người dùng bấm thì vẫn sang bài khác.
	r.expect(Playing, 3, 0)
	r.must(r.Next())
	r.expect(Playing, 1, 0)
}

func TestNextAndPrevious(t *testing.T) {
	r := newRig(t, 2)
	r.must(r.Play())
	r.must(r.Next())
	r.expect(Playing, 2, 0)
	r.wait(3 * time.Second)
	r.must(r.Previous()) // Đúng 3 giây: vẫn lùi.
	r.expect(Playing, 1, 0)
	r.must(r.Next())
	r.wait(3*time.Second + time.Millisecond)
	r.must(r.Previous()) // Quá 3 giây: phát lại bài này.
	r.expect(Playing, 2, 0)
	r.must(r.Next()) // Hết danh sách.
	r.expect(Stopped, 1, 0)
	r.must(r.Previous()) // Không có bài trước.
	r.expect(Stopped, 1, 0)
	r.setRepeat(RepeatAll)
	r.must(r.Previous())
	r.expect(Stopped, 2, 0)
}

func TestSeek(t *testing.T) {
	r := newRig(t, 2)
	r.must(r.Play())
	r.must(r.Seek(1, 6*time.Second))
	r.wait(time.Second)
	r.expect(Playing, 1, 7*time.Second)
	r.must(r.Seek(1, -time.Second))
	r.expect(Playing, 1, 0)
	if _, err := r.Seek(2, 0); !errors.Is(err, ErrTrackChanged) {
		t.Fatalf("tua nhầm bài: %v", err)
	}
	r.must(r.Pause())
	r.must(r.Seek(1, time.Hour))
	r.expect(Paused, 1, r.length(1))
	r.must(r.Play())
	r.expect(Playing, 2, 0)
}

func TestShuffleKeepsCurrentAndEveryItem(t *testing.T) {
	r := newRig(t, 50)
	r.must(r.PlayItem(20))
	r.wait(2 * time.Second)
	r.setShuffle(true)
	r.expect(Playing, 20, 2*time.Second)

	order := ids(r.State().Queue)
	if order[0] != 20 || slices.IsSorted(order[1:]) {
		t.Fatalf("thứ tự trộn không đúng: %v", order)
	}
	sorted := slices.Sorted(slices.Values(order))
	if !slices.Equal(sorted, ids(r.queue)) {
		t.Fatalf("mất hoặc trùng mục: %v", sorted)
	}
	r.setShuffle(true) // Bật lại không trộn lần nữa.
	if !slices.Equal(order, ids(r.State().Queue)) {
		t.Fatal("bật shuffle hai lần làm đổi thứ tự")
	}

	r.must(r.Next())
	r.must(r.Next())
	r.must(r.Previous()) // Lùi đúng bài vừa nghe.
	r.expect(Playing, order[1], 0)
	r.setShuffle(false)
	r.expect(Playing, order[1], 0)
	if !slices.IsSorted(ids(r.State().Queue)) {
		t.Fatal("tắt shuffle phải trả lại thứ tự gốc")
	}
}
