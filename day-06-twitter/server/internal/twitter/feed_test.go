package twitter

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// Chạy lệnh ngẫu nhiên, rồi so cả hai cách với cách tính chậm nhưng chắc chắn
// đúng: gom mọi tweet của những người liên quan, mới nhất trước.
func TestStrategiesMatchModel(t *testing.T) {
	rng := rand.New(rand.NewPCG(6, 2026))
	var users []User
	for i := range 6 {
		users = append(users, User{ID: fmt.Sprint(i), Name: fmt.Sprint("u", i)})
	}
	s := New(users, time.Now)
	pick := func() string { return users[rng.IntN(len(users))].ID }

	var all []*Tweet // Cũ trước, mới sau.
	follows := map[[2]string]bool{}
	for step := range 5000 {
		switch action := rng.IntN(100); {
		case action < 35:
			tweet, _, err := s.Post(pick(), "x")
			if err != nil {
				t.Fatal(err)
			}
			all = append(all, tweet)
		case action < 65 && len(all) > 0:
			i := rng.IntN(len(all))
			if err := s.Delete(all[i].Author.ID, all[i].ID); err != nil {
				t.Fatal(err)
			}
			all = slices.Delete(all, i, i+1)
		default:
			a, b, follow := pick(), pick(), rng.IntN(2) == 0
			if a == b {
				continue
			}
			if err := s.SetFollow(a, b, follow); err != nil {
				t.Fatal(err)
			}
			follows[[2]string{a, b}] = follow
		}

		viewer := pick()
		var want []int64
		for _, tweet := range slices.Backward(all) {
			if tweet.Author.ID == viewer || follows[[2]string{viewer, tweet.Author.ID}] {
				want = append(want, tweet.ID)
			}
		}
		limit := 1 + rng.IntN(maxPage)
		for _, strategy := range []string{"pull", "push"} {
			if got := readAll(t, s, viewer, strategy, limit); !slices.Equal(got, want) {
				t.Fatalf("bước %d, %s, trang %d: feed = %v, cần %v", step, strategy, limit, got, want)
			}
		}
	}
}

// readAll đi hết các trang và trả ID các tweet.
func readAll(t *testing.T, s *Service, viewer, strategy string, limit int) []int64 {
	t.Helper()
	var ids []int64
	var before int64
	for {
		page, err := s.Feed(viewer, strategy, before, limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Tweets) > limit {
			t.Fatalf("trang có %d tweet, tối đa %d", len(page.Tweets), limit)
		}
		ids = append(ids, idsOf(page.Tweets)...)
		if page.NextBefore == 0 {
			return ids
		}
		before = page.NextBefore
	}
}

func idsOf(tweets []*Tweet) []int64 {
	var ids []int64
	for _, tweet := range tweets {
		ids = append(ids, tweet.ID)
	}
	return ids
}

func TestPagingIsStable(t *testing.T) {
	for _, strategy := range []string{"pull", "push"} {
		t.Run(strategy, func(t *testing.T) {
			s := New([]User{{"a", "A"}, {"b", "B"}}, time.Now)
			mustFollow(t, s, "a", "b")
			for i := range 6 {
				mustPost(t, s, []string{"a", "b"}[i%2]) // ID từ 1 đến 6.
			}
			first, err := s.Feed("a", strategy, 0, 3)
			if err != nil || first.NextBefore != 4 {
				t.Fatalf("trang đầu: cursor = %d, lỗi %v; cần 4", first.NextBefore, err)
			}
			mustPost(t, s, "b") // Tweet mới không được đẩy trang sau.
			if err := s.Delete("b", 4); err != nil {
				t.Fatal(err)
			}
			if got := idsOf(first.Tweets); !slices.Equal(got, []int64{6, 5, 4}) {
				t.Errorf("trang đã trả ra bị đổi thành %v", got)
			}
			second, err := s.Feed("a", strategy, first.NextBefore, 3)
			if err != nil {
				t.Fatal(err)
			}
			if got := idsOf(second.Tweets); !slices.Equal(got, []int64{3, 2, 1}) || second.NextBefore != 0 {
				t.Errorf("trang sau = %v, cursor %d; cần 3 2 1 và 0", got, second.NextBefore)
			}
		})
	}
}

func TestCostTradeOff(t *testing.T) {
	users := []User{{"star", "Star"}}
	for i := range 20 {
		users = append(users, User{ID: fmt.Sprint(i)})
	}
	s := New(users, time.Now)
	for i := range 20 {
		fan := fmt.Sprint(i)
		mustFollow(t, s, fan, "star")
		mustFollow(t, s, "star", fan)
		for range 30 {
			mustPost(t, s, fan)
		}
	}
	_, writes, err := s.Post("star", "xin chào")
	if err != nil || writes["pull"] != 1 || writes["push"] != 21 {
		t.Errorf("số danh sách phải ghi = %v, lỗi %v; cần pull 1, push 21", writes, err)
	}
	// Một trang 10 tweet cần lấy 11, để biết còn trang sau. Pull đọc 21 tweet
	// đầu danh sách, rồi thêm một cho mỗi tweet lấy ra, trừ tweet duy nhất của
	// star.
	for strategy, want := range map[string]Cost{
		"pull": {Lists: 21, Tweets: 21 + 10},
		"push": {Lists: 1, Tweets: 11},
	} {
		page, err := s.Feed("star", strategy, 0, 10)
		if err != nil || page.Cost != want {
			t.Errorf("chi phí %s = %+v, lỗi %v; cần %+v", strategy, page.Cost, err, want)
		}
	}
}

func mustPost(t *testing.T, s *Service, author string) {
	t.Helper()
	if _, _, err := s.Post(author, "nội dung"); err != nil {
		t.Fatal(err)
	}
}

func mustFollow(t *testing.T, s *Service, viewer, other string) {
	t.Helper()
	if err := s.SetFollow(viewer, other, true); err != nil {
		t.Fatal(err)
	}
}
