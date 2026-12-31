package twitter

import (
	"fmt"
	"time"
)

var demoUsers = []User{
	{"an", "An"}, {"binh", "Bình"}, {"chi", "Chi"},
	{"dung", "Dũng"}, {"ha", "Hà"}, {"minh", "Minh"},
}

// Chi được mọi người follow, để thấy push phải ghi nhiều khi có nhiều follower.
var demoFollows = map[string][]string{
	"an":   {"binh", "chi", "dung"},
	"binh": {"chi"},
	"dung": {"chi", "an"},
	"ha":   {"chi", "minh"},
	"minh": {"chi"},
}

// Cũ trước, mới sau.
var demoTweets = []struct{ author, text string }{
	{"chi", "Chào mọi người, mình vừa tạo tài khoản."},
	{"binh", "Sáng nay cà phê ngon lạ."},
	{"dung", "Có ai đọc Designing Data-Intensive Applications chưa?"},
	{"an", "Mình đọc được nửa cuốn rồi, rất đáng đọc."},
	{"minh", "Hôm nay học Go: slice không phải là mảng."},
	{"chi", "Mẹo nhỏ: đặt tên hàm theo việc nó làm, không theo cách nó làm."},
	{"ha", "Trời mưa, chạy bộ trong nhà vậy."},
	{"binh", "Vừa sửa xong một bug chỉ xuất hiện lúc nửa đêm."},
	{"chi", "Bug lúc nửa đêm thường là do múi giờ."},
	{"dung", "Cuối tuần này ai đi leo núi không?"},
	{"an", "Cho mình một chỗ nhé."},
	{"minh", "Heap là cây nhị phân nằm gọn trong một mảng."},
	{"chi", "Đọc code của người khác mỗi ngày 15 phút, sau một năm sẽ khác hẳn."},
	{"ha", "Bánh mì trứng vẫn là bữa sáng số một."},
	{"binh", "Test chạy nhanh thì mới có người chạy test."},
	{"dung", "Leo núi dời sang tuần sau vì mưa."},
	{"chi", "Đừng tối ưu trước khi đo."},
	{"minh", "Đã hiểu vì sao phân trang bằng số trang hay bị lặp bài."},
	{"an", "Tuần này mình làm lab thiết kế mỗi ngày."},
	{"chi", "Mình có thêm người follow, cảm ơn mọi người!"},
}

// NewDemo tạo Service có sẵn dữ liệu, để giao diện không trống khi mở lần đầu.
func NewDemo(now func() time.Time) (*Service, error) {
	// Các tweet mẫu cách nhau 7 phút, tweet cuối đăng 7 phút trước.
	clock := now().Add(-time.Duration(len(demoTweets)+1) * 7 * time.Minute)
	s := New(demoUsers, func() time.Time { return clock })
	for viewer, others := range demoFollows {
		for _, other := range others {
			if err := s.SetFollow(viewer, other, true); err != nil {
				return nil, fmt.Errorf("follow mẫu %s, %s: %w", viewer, other, err)
			}
		}
	}
	for _, t := range demoTweets {
		clock = clock.Add(7 * time.Minute)
		if _, _, err := s.Post(t.author, t.text); err != nil {
			return nil, fmt.Errorf("tweet mẫu %q: %w", t.text, err)
		}
	}
	s.now = now
	return s, nil
}
