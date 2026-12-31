package food

import (
	"errors"
	"fmt"
	"slices"
	"sync"
)

var (
	ErrNotFound          = errors.New("không tìm thấy dữ liệu")
	ErrInvalidOrder      = errors.New("đơn hàng không hợp lệ")
	ErrInvalidTransition = errors.New("đơn đã đổi trạng thái, không làm được bước này")
	ErrForbidden         = errors.New("vai trò này không được làm bước này")
	ErrNoRider           = errors.New("đơn chưa có tài xế")
	ErrKeyReused         = errors.New("Idempotency-Key đã dùng cho một đơn khác")
)

const maxQuantity = 20

type OrderItem struct {
	ItemID   string `json:"itemId"`
	Quantity int    `json:"quantity"`
}

type PlaceOrder struct {
	RestaurantID string      `json:"restaurantId"`
	Items        []OrderItem `json:"items"`
}

func (p PlaceOrder) equal(q PlaceOrder) bool {
	return p.RestaurantID == q.RestaurantID && slices.Equal(p.Items, q.Items)
}

type placement struct {
	request PlaceOrder
	order   *Order
}

// Service giữ toàn bộ dữ liệu của lab trong RAM.
//
// ponytail: một mutex cho mọi thao tác, và đơn không bao giờ bị xóa. Khi cần
// nhiều instance thì chuyển sang database, khóa theo từng đơn và tài xế.
type Service struct {
	mu          sync.Mutex
	restaurants []Restaurant
	riders      []*Rider
	orders      []*Order // theo thứ tự đặt
	placements  map[string]placement
	strategy    string
	subscribers map[chan State]struct{}
}

func NewService() *Service {
	return &Service{
		restaurants: seedRestaurants(),
		riders:      seedRiders(),
		placements:  map[string]placement{},
		strategy:    defaultStrategy,
		subscribers: map[chan State]struct{}{},
	}
}

// Place tạo đơn. Gọi lại với cùng key và cùng nội dung sẽ nhận lại đơn cũ.
func (s *Service) Place(key string, req PlaceOrder) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if p, ok := s.placements[key]; ok {
		if !p.request.equal(req) {
			return Order{}, ErrKeyReused
		}
		return *p.order, nil
	}

	restaurant, ok := s.restaurant(req.RestaurantID)
	if !ok {
		return Order{}, ErrNotFound
	}
	lines, total, err := priceLines(restaurant, req.Items)
	if err != nil {
		return Order{}, err
	}

	order := &Order{
		ID:           fmt.Sprintf("DH-%04d", len(s.orders)+1),
		RestaurantID: restaurant.ID,
		Lines:        lines,
		Total:        total,
		Status:       Placed,
	}
	s.orders = append(s.orders, order)
	s.placements[key] = placement{request: req, order: order}
	s.publish()
	return *order, nil
}

// priceLines tính tiền từ menu trên server, không nhận giá từ client.
func priceLines(r Restaurant, items []OrderItem) ([]OrderLine, int64, error) {
	if len(items) == 0 {
		return nil, 0, ErrInvalidOrder
	}
	var total int64
	lines := make([]OrderLine, 0, len(items))
	seen := map[string]bool{}
	for _, it := range items {
		i := slices.IndexFunc(r.Menu, func(m MenuItem) bool { return m.ID == it.ItemID })
		if i < 0 || seen[it.ItemID] || it.Quantity < 1 || it.Quantity > maxQuantity {
			return nil, 0, ErrInvalidOrder
		}
		seen[it.ItemID] = true
		m := r.Menu[i]
		lines = append(lines, OrderLine{ItemID: m.ID, Name: m.Name, Price: m.Price, Quantity: it.Quantity})
		total += m.Price * int64(it.Quantity)
	}
	return lines, total, nil
}

// Transition chuyển đơn sang trạng thái mới và cập nhật tài xế liên quan.
func (s *Service) Transition(orderID string, to Status, role Role) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	i := slices.IndexFunc(s.orders, func(o *Order) bool { return o.ID == orderID })
	if i < 0 {
		return Order{}, ErrNotFound
	}
	order := s.orders[i]
	if err := order.advance(to, role); err != nil {
		return Order{}, err
	}

	switch to {
	case PickedUp:
		restaurant, _ := s.restaurant(order.RestaurantID)
		s.riderOf(order).Location = restaurant.Location
	case Delivered:
		rider := s.riderOf(order)
		rider.OrderID = ""
		rider.Delivered++
	}
	s.dispatch()
	s.publish()
	return *order, nil
}

// SetStrategy đổi cách gán tài xế cho các đơn sau.
func (s *Service) SetStrategy(name string) error {
	if _, ok := strategies[name]; !ok {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.strategy = name
	s.publish()
	return nil
}

// dispatch gán tài xế rảnh cho các đơn READY, đơn đặt trước được ưu tiên.
// Chạy sau mỗi lần chuyển trạng thái, nên đơn đang chờ sẽ được gán
// ngay khi có tài xế giao xong. Phải giữ s.mu khi gọi.
func (s *Service) dispatch() {
	for _, o := range s.orders {
		if o.Status != Ready || o.RiderID != "" {
			continue
		}
		var free []*Rider
		for _, r := range s.riders {
			if r.OrderID == "" {
				free = append(free, r)
			}
		}
		if len(free) == 0 {
			return
		}
		restaurant, _ := s.restaurant(o.RestaurantID)
		rider := strategies[s.strategy](free, restaurant.Location)
		rider.OrderID = o.ID
		o.RiderID = rider.ID
	}
}

func (s *Service) restaurant(id string) (Restaurant, bool) {
	i := slices.IndexFunc(s.restaurants, func(r Restaurant) bool { return r.ID == id })
	if i < 0 {
		return Restaurant{}, false
	}
	return s.restaurants[i], true
}

func (s *Service) riderOf(o *Order) *Rider {
	i := slices.IndexFunc(s.riders, func(r *Rider) bool { return r.ID == o.RiderID })
	return s.riders[i]
}
