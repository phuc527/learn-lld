package food

// OrderView là đơn hàng kèm các bước có thể làm tiếp.
type OrderView struct {
	Order
	Actions []Action `json:"actions"`
}

// State là ảnh chụp toàn bộ dữ liệu mà UI cần.
type State struct {
	Restaurants []Restaurant `json:"restaurants"`
	Riders      []Rider      `json:"riders"`
	Orders      []OrderView  `json:"orders"` // mới nhất trước
	Strategy    string       `json:"strategy"`
}

// Subscribe đăng ký nhận State, bắt đầu bằng ảnh chụp hiện tại.
// Người gọi phải chạy hàm cancel khi xong.
func (s *Service) Subscribe() (<-chan State, func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan State, 1)
	ch <- s.snapshot()
	s.subscribers[ch] = struct{}{}
	return ch, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.subscribers, ch)
	}
}

// publish không bao giờ chờ client chậm: bản cũ chưa đọc bị thay bằng bản mới.
// An toàn vì mỗi State là đầy đủ, không phải phần thay đổi. Phải giữ s.mu khi gọi.
func (s *Service) publish() {
	if len(s.subscribers) == 0 {
		return
	}
	state := s.snapshot()
	for ch := range s.subscribers {
		select {
		case <-ch:
		default:
		}
		ch <- state
	}
}

// snapshot sao chép dữ liệu để đọc được sau khi nhả khóa. Phải giữ s.mu khi gọi.
func (s *Service) snapshot() State {
	state := State{
		Restaurants: s.restaurants,
		Riders:      make([]Rider, 0, len(s.riders)),
		Orders:      make([]OrderView, 0, len(s.orders)),
		Strategy:    s.strategy,
	}
	for _, r := range s.riders {
		state.Riders = append(state.Riders, *r)
	}
	for i := len(s.orders) - 1; i >= 0; i-- {
		o := s.orders[i]
		state.Orders = append(state.Orders, OrderView{Order: *o, Actions: o.actions()})
	}
	return state
}
