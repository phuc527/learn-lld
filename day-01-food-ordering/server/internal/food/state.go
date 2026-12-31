package food

import "slices"

type Status string

const (
	Placed    Status = "PLACED"
	Accepted  Status = "ACCEPTED"
	Preparing Status = "PREPARING"
	Ready     Status = "READY"
	PickedUp  Status = "PICKED_UP"
	Delivered Status = "DELIVERED"
	Cancelled Status = "CANCELLED"
)

type Role string

const (
	RoleCustomer   Role = "customer"
	RoleRestaurant Role = "restaurant"
	RoleRider      Role = "rider"
)

type transition struct {
	from, to Status
	roles    []Role
}

// transitions là nơi duy nhất định nghĩa luồng của đơn hàng.
// Cặp (from, to) không có trong bảng là không hợp lệ.
var transitions = []transition{
	{Placed, Accepted, []Role{RoleRestaurant}},
	{Placed, Cancelled, []Role{RoleCustomer, RoleRestaurant}},
	{Accepted, Preparing, []Role{RoleRestaurant}},
	{Accepted, Cancelled, []Role{RoleCustomer, RoleRestaurant}},
	{Preparing, Ready, []Role{RoleRestaurant}},
	{Ready, PickedUp, []Role{RoleRider}},
	{PickedUp, Delivered, []Role{RoleRider}},
}

// Action là một bước mà role có thể làm ngay lúc này.
type Action struct {
	To   Status `json:"to"`
	Role Role   `json:"role"`
}

// needsRider là điều kiện duy nhất ngoài bảng: chưa có tài xế thì chưa lấy món được.
func (o *Order) needsRider(to Status) bool {
	return to == PickedUp && o.RiderID == ""
}

// actions cho UI biết cần hiện nút nào, để luật không bị viết lại ở frontend.
func (o *Order) actions() []Action {
	out := []Action{}
	for _, t := range transitions {
		if t.from != o.Status || o.needsRider(t.to) {
			continue
		}
		for _, r := range t.roles {
			out = append(out, Action{To: t.to, Role: r})
		}
	}
	return out
}

// advance chuyển trạng thái, hoặc trả lỗi mà không đổi gì.
func (o *Order) advance(to Status, role Role) error {
	i := slices.IndexFunc(transitions, func(t transition) bool {
		return t.from == o.Status && t.to == to
	})
	if i < 0 {
		return ErrInvalidTransition
	}
	if !slices.Contains(transitions[i].roles, role) {
		return ErrForbidden
	}
	if o.needsRider(to) {
		return ErrNoRider
	}
	o.Status = to
	return nil
}
