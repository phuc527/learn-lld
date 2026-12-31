package food

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

var phoOrder = PlaceOrder{RestaurantID: "pho", Items: []OrderItem{{"pho-tai", 2}, {"quay", 1}}}

func place(t *testing.T, s *Service, key string) Order {
	t.Helper()
	o, err := s.Place(key, phoOrder)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func move(t *testing.T, s *Service, id string, role Role, steps ...Status) Order {
	t.Helper()
	var o Order
	for _, to := range steps {
		var err error
		if o, err = s.Transition(id, to, role); err != nil {
			t.Fatalf("%s -> %s: %v", id, to, err)
		}
	}
	return o
}

func TestPlace(t *testing.T) {
	s := NewService()
	first := place(t, s, "k1")
	if first.Total != 140_000 || first.Status != Placed {
		t.Fatalf("đơn sai: %+v", first)
	}
	if again := place(t, s, "k1"); again.ID != first.ID || len(s.orders) != 1 {
		t.Fatal("cùng key phải trả lại đơn cũ")
	}
	other := PlaceOrder{RestaurantID: "pho", Items: []OrderItem{{"quay", 1}}}
	if _, err := s.Place("k1", other); !errors.Is(err, ErrKeyReused) {
		t.Fatalf("cùng key khác nội dung: %v", err)
	}
	for name, items := range map[string][]OrderItem{
		"rỗng":          {},
		"số âm":         {{"quay", -1}},
		"quá nhiều":     {{"quay", maxQuantity + 1}},
		"trùng món":     {{"quay", 1}, {"quay", 1}},
		"món quán khác": {{"suon", 1}},
	} {
		if _, err := s.Place(name, PlaceOrder{"pho", items}); !errors.Is(err, ErrInvalidOrder) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestTransitionRules(t *testing.T) {
	s := NewService()
	id := place(t, s, "k1").ID
	if _, err := s.Transition(id, Delivered, RoleRider); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("nhảy cóc: %v", err)
	}
	if _, err := s.Transition(id, Accepted, RoleCustomer); !errors.Is(err, ErrForbidden) {
		t.Errorf("sai vai trò: %v", err)
	}
	move(t, s, id, RoleRestaurant, Accepted, Preparing)
	if _, err := s.Transition(id, Cancelled, RoleCustomer); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("hủy khi đang nấu: %v", err)
	}
}

func TestWaitingOrderGetsFreedRider(t *testing.T) {
	s := NewService()
	var ids []string
	for i := range 3 {
		id := place(t, s, fmt.Sprint(i)).ID
		move(t, s, id, RoleRestaurant, Accepted, Preparing, Ready)
		ids = append(ids, id)
	}
	if s.orders[0].RiderID != "an" || s.orders[1].RiderID != "binh" {
		t.Fatal("phải gán tài xế gần nhất trước")
	}
	if _, err := s.Transition(ids[2], PickedUp, RoleRider); !errors.Is(err, ErrNoRider) {
		t.Fatalf("đơn thứ 3 phải chờ: %v", err)
	}
	move(t, s, ids[1], RoleRider, PickedUp, Delivered)
	if s.orders[2].RiderID != "binh" {
		t.Fatal("đơn chờ phải nhận tài xế vừa rảnh")
	}
}

func TestFairestStrategy(t *testing.T) {
	s := NewService()
	if err := s.SetStrategy("fairest"); err != nil {
		t.Fatal(err)
	}
	s.riders[0].Delivered = 5
	o := move(t, s, place(t, s, "k").ID, RoleRestaurant, Accepted, Preparing, Ready)
	if o.RiderID != "binh" {
		t.Fatalf("phải chọn người giao ít đơn nhất, được %q", o.RiderID)
	}
}

// Chạy với -race: nhiều đơn sẵn sàng cùng lúc không được trùng tài xế.
func TestConcurrentOrders(t *testing.T) {
	s := NewService()
	states, cancel := s.Subscribe()
	defer cancel()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			o, err := s.Place(fmt.Sprint(i), phoOrder)
			for _, to := range []Status{Accepted, Preparing, Ready} {
				if err == nil {
					_, err = s.Transition(o.ID, to, RoleRestaurant)
				}
			}
			if err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()

	latest := <-states
	assigned := map[string]bool{}
	for _, o := range latest.Orders {
		if o.RiderID == "" {
			continue
		}
		if assigned[o.RiderID] {
			t.Fatalf("tài xế %s bị gán 2 đơn", o.RiderID)
		}
		assigned[o.RiderID] = true
	}
	if len(latest.Orders) != 50 || len(assigned) != len(s.riders) {
		t.Fatalf("%d đơn, %d tài xế được gán", len(latest.Orders), len(assigned))
	}
}
