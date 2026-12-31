// Package food là hệ thống đặt và giao đồ ăn.
package food

// Point là tọa độ trên bản đồ lưới.
type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// distance là khoảng cách Manhattan, gần với đường phố hơn đường chim bay.
func (p Point) distance(q Point) int {
	return abs(p.X-q.X) + abs(p.Y-q.Y)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// MenuItem có giá là số nguyên VND, không dùng float cho tiền.
type MenuItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

type Restaurant struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Location Point      `json:"location"`
	Menu     []MenuItem `json:"menu"`
}

// Rider chỉ giao một đơn mỗi lúc. OrderID rỗng nghĩa là đang rảnh.
type Rider struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Location  Point  `json:"location"`
	OrderID   string `json:"orderId"`
	Delivered int    `json:"delivered"`
}

// OrderLine chụp lại tên và giá lúc đặt, nên đổi menu không làm sai đơn cũ.
type OrderLine struct {
	ItemID   string `json:"itemId"`
	Name     string `json:"name"`
	Price    int64  `json:"price"`
	Quantity int    `json:"quantity"`
}

type Order struct {
	ID           string      `json:"id"`
	RestaurantID string      `json:"restaurantId"`
	Lines        []OrderLine `json:"lines"`
	Total        int64       `json:"total"`
	Status       Status      `json:"status"`
	RiderID      string      `json:"riderId"`
}

func seedRestaurants() []Restaurant {
	return []Restaurant{
		{ID: "pho", Name: "Phở Thìn Bờ Hồ", Location: Point{2, 3}, Menu: []MenuItem{
			{ID: "pho-tai", Name: "Phở tái", Price: 65_000},
			{ID: "pho-chin", Name: "Phở chín", Price: 60_000},
			{ID: "quay", Name: "Quẩy", Price: 10_000},
		}},
		{ID: "com", Name: "Cơm tấm Cô Ba", Location: Point{8, 6}, Menu: []MenuItem{
			{ID: "suon", Name: "Cơm sườn", Price: 45_000},
			{ID: "suon-bi-cha", Name: "Cơm sườn bì chả", Price: 59_000},
			{ID: "tra-da", Name: "Trà đá", Price: 5_000},
		}},
	}
}

func seedRiders() []*Rider {
	return []*Rider{
		{ID: "an", Name: "An", Location: Point{1, 1}},
		{ID: "binh", Name: "Bình", Location: Point{9, 9}},
	}
}
