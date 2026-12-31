// Package player là trình phát nhạc: trạng thái, hàng đợi, shuffle và repeat.
package player

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	"musicplayer/internal/library"
)

const (
	maxQueue = 200
	// Nghe quá mốc này thì "bài trước" phát lại từ đầu bài thay vì lùi.
	restartAfter = 3 * time.Second
)

var (
	ErrEmptyQueue    = errors.New("hàng đợi đang trống")
	ErrQueueFull     = fmt.Errorf("hàng đợi đã đủ %d bài", maxQueue)
	ErrItemNotFound  = errors.New("bài này không còn trong hàng đợi")
	ErrTrackNotFound = errors.New("không tìm thấy bài hát trong thư viện")
	ErrTrackChanged  = errors.New("trình phát đã chuyển sang bài khác")
	ErrBadRepeat     = errors.New("kiểu lặp không hợp lệ")
)

// Status là trạng thái phát.
type Status string

const (
	Stopped Status = "stopped"
	Playing Status = "playing"
	Paused  Status = "paused"
)

// Item là một mục trong hàng đợi. Nó có ID riêng vì một bài có thể được thêm
// nhiều lần.
type Item struct {
	ID    int           `json:"id"`
	Track library.Track `json:"track"`
}

// Player không có goroutine đếm giờ. Nó chỉ nhớ "đang ở offset vào lúc since",
// rồi tính vị trí thật mỗi khi có người hỏi hoặc ra lệnh.
//
// Hàng đợi trống thì status luôn là Stopped và current là 0. Ngược lại current
// luôn là một vị trí hợp lệ trong order.
type Player struct {
	mu  sync.Mutex
	now func() time.Time
	rng *rand.Rand
	lib *library.Library

	queue   []Item // Thứ tự người dùng thêm vào.
	order   []Item // Thứ tự phát, khác queue khi bật shuffle.
	current int    // Vị trí trong order.
	nextID  int

	status  Status
	offset  time.Duration
	since   time.Time // Chỉ có nghĩa khi đang phát.
	shuffle bool
	repeat  Repeat
}

// New tạo player trống. Đồng hồ và nguồn ngẫu nhiên truyền từ ngoài để test
// không phải chờ và luôn cho cùng kết quả.
func New(lib *library.Library, now func() time.Time, rng *rand.Rand) *Player {
	return &Player{lib: lib, now: now, rng: rng, nextID: 1, status: Stopped, repeat: RepeatOff}
}

// State là ảnh chụp trạng thái để trả cho client.
type State struct {
	Status     Status `json:"status"`
	Shuffle    bool   `json:"shuffle"`
	Repeat     Repeat `json:"repeat"`
	PositionMs int64  `json:"positionMs"`
	CurrentID  int    `json:"currentId"` // 0 khi hàng đợi trống.
	Queue      []Item `json:"queue"`     // Theo thứ tự phát.
}

// State trả trạng thái tại thời điểm này.
func (p *Player) State() State {
	state, _ := p.do(func() error { return nil })
	return state
}

// do là đường đi chung của mọi lệnh: khóa, đuổi kịp đồng hồ, chạy lệnh, rồi
// chụp trạng thái. Lệnh nào cũng thấy đúng bài đang phát, không phải bài cũ.
func (p *Player) do(command func() error) (State, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.catchUp()
	if err := command(); err != nil {
		return State{}, err
	}
	state := State{
		Status: p.status, Shuffle: p.shuffle, Repeat: p.repeat,
		PositionMs: p.position().Milliseconds(),
		// Bản sao, vì JSON được ghi sau khi đã nhả khóa.
		Queue: append([]Item{}, p.order...),
	}
	if len(p.order) > 0 {
		state.CurrentID = p.order[p.current].ID
	}
	return state, nil
}

func (p *Player) position() time.Duration {
	if p.status != Playing {
		return p.offset
	}
	return p.offset + p.now().Sub(p.since)
}

// catchUp chuyển qua các bài đã hết kể từ lần gọi trước.
func (p *Player) catchUp() {
	if p.status != Playing {
		return
	}
	now := p.now()
	left := p.offset + now.Sub(p.since)
	start, cycle := p.current, time.Duration(0)
	for left >= p.order[p.current].Track.Duration {
		length := p.order[p.current].Track.Duration
		left -= length
		cycle += length
		next, ok := repeatRules[p.repeat].onEnd(p.current, len(p.order))
		if !ok {
			p.finish()
			return
		}
		p.current = next
		if next == start {
			// Đã đi trọn một vòng. Bỏ qua các vòng giống hệt, nên dù nhiều ngày
			// không ai mở trang thì vòng lặp này vẫn ngắn.
			left %= cycle
		}
	}
	p.offset, p.since = left, now
}

// jump chuyển đến đầu mục i, giữ nguyên trạng thái phát.
func (p *Player) jump(i int) {
	p.current = i
	p.seek(0)
}

func (p *Player) seek(to time.Duration) {
	p.offset, p.since = to, p.now()
}

// finish dừng và quay về đầu danh sách, sẵn sàng phát lại.
func (p *Player) finish() {
	p.status = Stopped
	p.jump(0)
}

// rearrange tính lại thứ tự phát mà vẫn ở đúng mục hiện tại.
func (p *Player) rearrange(by arrange) {
	if len(p.order) == 0 {
		return
	}
	id := p.order[p.current].ID
	p.order = by(p.queue, id)
	p.current = indexOf(p.order, id)
}

func removeID(items []Item, id int) []Item {
	return slices.DeleteFunc(items, func(item Item) bool { return item.ID == id })
}
