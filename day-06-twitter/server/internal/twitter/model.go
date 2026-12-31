package twitter

import (
	"cmp"
	"slices"
	"time"
)

// User là thông tin công khai của một người dùng.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Tweet không đổi sau khi đăng, nên chia sẻ con trỏ ra ngoài khóa vẫn an toàn.
type Tweet struct {
	ID        int64     `json:"id"` // Tăng dần, nên so ID cũng là so thời gian.
	Author    User      `json:"author"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

// Person là một người dùng dưới góc nhìn của người đang xem.
type Person struct {
	User
	Followers int  `json:"followers"`
	Following bool `json:"following"`
}

// Page là một trang feed. NextBefore bằng 0 nghĩa là đã hết.
type Page struct {
	Tweets     []*Tweet `json:"tweets"`
	NextBefore int64    `json:"nextBefore"`
	Cost       Cost     `json:"cost"`
}

type account struct {
	User
	tweets    []*Tweet // Cũ trước, mới sau.
	following map[string]*account
	followers map[string]*account
}

// Các hàm dưới đây dùng cho danh sách đã xếp theo ID tăng dần.

func byID(a, b *Tweet) int { return cmp.Compare(a.ID, b.ID) }

// olderThan trả phần đầu danh sách, gồm các tweet có ID nhỏ hơn before.
// Tweet có ID đúng bằng before không cần còn tồn tại.
func olderThan(tweets []*Tweet, before int64) []*Tweet {
	return tweets[:find(tweets, before)]
}

func without(tweets []*Tweet, t *Tweet) []*Tweet {
	i := find(tweets, t.ID)
	return slices.Delete(tweets, i, i+1)
}

// find trả vị trí của tweet đầu tiên có ID từ id trở lên.
func find(tweets []*Tweet, id int64) int {
	i, _ := slices.BinarySearchFunc(tweets, id, func(t *Tweet, id int64) int {
		return cmp.Compare(t.ID, id)
	})
	return i
}
