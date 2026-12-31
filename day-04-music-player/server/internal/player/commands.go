package player

import (
	"slices"
	"time"
)

// Play phát tiếp mục hiện tại. Đang phát thì không đổi gì.
func (p *Player) Play() (State, error) {
	return p.do(func() error {
		if len(p.order) == 0 {
			return ErrEmptyQueue
		}
		p.resume()
		return nil
	})
}

// PlayItem phát một mục từ đầu.
func (p *Player) PlayItem(id int) (State, error) {
	return p.do(func() error {
		i := indexOf(p.order, id)
		if i < 0 {
			return ErrItemNotFound
		}
		p.jump(i)
		p.resume()
		return nil
	})
}

func (p *Player) resume() {
	if p.status == Playing {
		return
	}
	p.status = Playing
	p.since = p.now()
}

// Pause giữ vị trí. Chỉ có tác dụng khi đang phát.
func (p *Player) Pause() (State, error) {
	return p.do(func() error {
		if p.status == Playing {
			// Tính vị trí trước khi đổi status, vì position phụ thuộc vào nó.
			p.offset = p.position()
			p.status = Paused
		}
		return nil
	})
}

// Stop dừng và về đầu bài hiện tại.
func (p *Player) Stop() (State, error) {
	return p.do(func() error {
		p.status = Stopped
		p.seek(0)
		return nil
	})
}

// Next sang bài sau, hoặc dừng nếu đang ở bài cuối và không lặp.
func (p *Player) Next() (State, error) {
	return p.do(func() error {
		if len(p.order) == 0 {
			return ErrEmptyQueue
		}
		if i, ok := repeatRules[p.repeat].onNext(p.current, len(p.order)); ok {
			p.jump(i)
		} else {
			p.finish()
		}
		return nil
	})
}

// Previous lùi một bài, hoặc phát lại từ đầu bài nếu đã nghe hơn 3 giây.
func (p *Player) Previous() (State, error) {
	return p.do(func() error {
		if len(p.order) == 0 {
			return ErrEmptyQueue
		}
		i, ok := repeatRules[p.repeat].onPrevious(p.current, len(p.order))
		if !ok || p.position() > restartAfter {
			i = p.current
		}
		p.jump(i)
		return nil
	})
}

// Seek tua trong mục id. Client gửi kèm id để cú tua đến trễ không áp dụng
// nhầm vào bài kế.
func (p *Player) Seek(id int, to time.Duration) (State, error) {
	return p.do(func() error {
		if len(p.order) == 0 || p.order[p.current].ID != id {
			return ErrTrackChanged
		}
		p.seek(min(max(to, 0), p.order[p.current].Track.Duration))
		return nil
	})
}

// SetModes đổi shuffle và repeat. Giá trị nil là giữ nguyên, để hai người đổi
// hai chế độ khác nhau cùng lúc không ghi đè nhau.
func (p *Player) SetModes(shuffle *bool, repeat *Repeat) (State, error) {
	return p.do(func() error {
		if repeat != nil {
			if _, ok := repeatRules[*repeat]; !ok {
				return ErrBadRepeat
			}
			p.repeat = *repeat
		}
		if shuffle == nil || *shuffle == p.shuffle {
			return nil
		}
		p.shuffle = *shuffle
		if p.shuffle {
			p.rearrange(shuffled(p.rng))
		} else {
			p.rearrange(inOrder)
		}
		return nil
	})
}

// Add thêm một bài. Khi bật shuffle, bài mới vào chỗ ngẫu nhiên sau bài hiện
// tại, để chắc chắn được phát trong vòng này.
func (p *Player) Add(trackID string) (State, error) {
	return p.do(func() error {
		track, ok := p.lib.Find(trackID)
		if !ok {
			return ErrTrackNotFound
		}
		if len(p.queue) >= maxQueue {
			return ErrQueueFull
		}
		item := Item{ID: p.nextID, Track: track}
		p.nextID++
		at := len(p.order)
		if p.shuffle && at > 0 {
			at = p.current + 1 + p.rng.IntN(at-p.current)
		}
		p.queue = append(p.queue, item)
		p.order = slices.Insert(p.order, at, item)
		return nil
	})
}

// Remove xóa một mục. Xóa mục hiện tại thì mục kế thế chỗ và giữ trạng thái phát.
func (p *Player) Remove(id int) (State, error) {
	return p.do(func() error {
		i := indexOf(p.order, id)
		if i < 0 {
			return ErrItemNotFound
		}
		_, hasNext := repeatRules[p.repeat].onNext(i, len(p.order))
		p.queue = removeID(p.queue, id)
		p.order = removeID(p.order, id)
		switch {
		case i < p.current:
			p.current--
		case i > p.current:
			// Không ảnh hưởng mục hiện tại.
		case i < len(p.order):
			p.jump(i) // Mục kế đã dồn vào đúng vị trí này.
		case hasNext && len(p.order) > 0:
			p.jump(0)
		default:
			p.finish()
		}
		return nil
	})
}
