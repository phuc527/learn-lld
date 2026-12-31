package twitter

import "slices"

// push tạo feed lúc đăng (fan-out on write): mỗi người có một hộp thư chứa sẵn
// feed của mình. Đọc rẻ, nhưng mỗi thay đổi phải sửa nhiều hộp thư.
type push struct {
	inboxes map[*account][]*Tweet // Cũ trước, mới sau.
}

func newPush() *push {
	return &push{inboxes: map[*account][]*Tweet{}}
}

func (p *push) posted(author *account, t *Tweet) int {
	// Tweet mới luôn có ID lớn nhất, nên nối vào cuối là đúng thứ tự.
	p.inboxes[author] = append(p.inboxes[author], t)
	for _, follower := range author.followers {
		p.inboxes[follower] = append(p.inboxes[follower], t)
	}
	return 1 + len(author.followers)
}

func (p *push) deleted(author *account, t *Tweet) {
	p.inboxes[author] = without(p.inboxes[author], t)
	for _, follower := range author.followers {
		p.inboxes[follower] = without(p.inboxes[follower], t)
	}
}

// followed chép tweet cũ vào hộp thư, nếu không feed chỉ có tweet đăng sau khi
// follow.
func (p *push) followed(viewer, other *account) {
	inbox := append(p.inboxes[viewer], other.tweets...)
	slices.SortFunc(inbox, byID)
	p.inboxes[viewer] = inbox
}

func (p *push) unfollowed(viewer, other *account) {
	p.inboxes[viewer] = slices.DeleteFunc(p.inboxes[viewer], func(t *Tweet) bool {
		return t.Author.ID == other.ID
	})
}

func (p *push) page(viewer *account, before int64, limit int) ([]*Tweet, Cost) {
	older := olderThan(p.inboxes[viewer], before)
	tweets := slices.Clone(older[max(0, len(older)-limit):])
	slices.Reverse(tweets)
	return tweets, Cost{Lists: 1, Tweets: len(tweets)}
}
