package twitter

import "container/heap"

// pull tạo feed lúc đọc (fan-out on read): gộp danh sách tweet của mình và của
// những người mình follow. Đăng bài rẻ, đọc feed tốn hơn khi follow nhiều người.
type pull struct{}

// Service đã ghi tweet vào danh sách của tác giả, nên ở đây không phải làm gì.
func (pull) posted(*account, *Tweet) int { return 1 }
func (pull) deleted(*account, *Tweet)    {}
func (pull) followed(_, _ *account)      {}
func (pull) unfollowed(_, _ *account)    {}

func (pull) page(viewer *account, before int64, limit int) ([]*Tweet, Cost) {
	cost := Cost{Lists: 1 + len(viewer.following)}
	var h newestFirst
	add := func(source *account) {
		if older := olderThan(source.tweets, before); len(older) > 0 {
			h = append(h, older)
			cost.Tweets++
		}
	}
	add(viewer)
	for _, other := range viewer.following {
		add(other)
	}
	heap.Init(&h)

	// Mỗi vòng lấy tweet mới nhất trong các danh sách, rồi thay nó bằng tweet
	// kế tiếp của đúng danh sách đó. Heap không bao giờ lớn hơn số danh sách.
	var tweets []*Tweet
	for len(h) > 0 && len(tweets) < limit {
		list := h[0]
		last := len(list) - 1
		tweets = append(tweets, list[last])
		if last == 0 {
			heap.Pop(&h)
			continue
		}
		h[0] = list[:last]
		cost.Tweets++
		heap.Fix(&h, 0)
	}
	return tweets, cost
}

// newestFirst là heap các danh sách còn lại, danh sách có tweet cuối mới nhất
// nằm trên cùng. Không danh sách nào rỗng.
type newestFirst [][]*Tweet

func (h newestFirst) Len() int { return len(h) }
func (h newestFirst) Less(i, j int) bool {
	return h[i][len(h[i])-1].ID > h[j][len(h[j])-1].ID
}
func (h newestFirst) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *newestFirst) Push(x any)   { *h = append(*h, x.([]*Tweet)) }
func (h *newestFirst) Pop() any {
	last := len(*h) - 1
	x := (*h)[last]
	*h = (*h)[:last]
	return x
}
