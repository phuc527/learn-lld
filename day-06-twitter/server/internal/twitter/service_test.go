package twitter

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	s := New([]User{{"a", "A"}, {"b", "B"}}, time.Now)
	post := func(author, text string) error {
		_, _, err := s.Post(author, text)
		return err
	}
	for name, tc := range map[string]struct{ got, want error }{
		"tweet rỗng":          {post("a", " \n "), ErrText},
		"tweet vô hình":       {post("a", "\u200b \u200b"), ErrText},
		"tweet 281 ký tự":     {post("a", strings.Repeat("ạ", 281)), ErrText},
		"tweet 280 ký tự":     {post("a", strings.Repeat("ạ", 280)), nil},
		"người lạ đăng":       {post("x", "hi"), ErrNoUser},
		"follow chính mình":   {s.SetFollow("a", "a", true), ErrSelfFollow},
		"follow người lạ":     {s.SetFollow("a", "x", true), ErrNoUser},
		"bỏ follow khi chưa":  {s.SetFollow("a", "b", false), nil},
		"xóa tweet không còn": {s.Delete("a", 99), nil},
		"người lạ xóa":        {s.Delete("x", 1), ErrNoUser},
		"xóa của người khác":  {s.Delete("b", 1), ErrNotAuthor},
	} {
		if !errors.Is(tc.got, tc.want) {
			t.Errorf("%s: lỗi = %v, cần %v", name, tc.got, tc.want)
		}
	}
}

func TestFollowTwiceKeepsOneCopy(t *testing.T) {
	s := New([]User{{"a", "A"}, {"b", "B"}}, time.Now)
	mustPost(t, s, "b")
	mustFollow(t, s, "a", "b")
	mustFollow(t, s, "a", "b")
	if ids := readAll(t, s, "a", "push", 10); len(ids) != 1 {
		t.Errorf("follow hai lần làm feed có %d tweet, cần 1", len(ids))
	}
	people, err := s.People("a")
	if err != nil || people[1].Followers != 1 || !people[1].Following || people[0].Following {
		t.Errorf("people = %+v, lỗi %v", people, err)
	}
}

func TestTweetLimitPerUser(t *testing.T) {
	s := New([]User{{"a", "A"}}, time.Now)
	for range maxTweets {
		mustPost(t, s, "a")
	}
	if _, _, err := s.Post("a", "thêm"); !errors.Is(err, ErrTooMany) {
		t.Errorf("tweet thứ %d: lỗi = %v, cần ErrTooMany", maxTweets+1, err)
	}
	if err := s.Delete("a", 1); err != nil {
		t.Fatal(err)
	}
	mustPost(t, s, "a")
}

func TestDemo(t *testing.T) {
	now := time.Now()
	s, err := NewDemo(func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.Feed("an", "pull", 0, 10)
	if err != nil || page.NextBefore == 0 {
		t.Fatalf("feed mẫu của An phải có hơn một trang; lỗi %v", err)
	}
	if age := now.Sub(page.Tweets[0].CreatedAt); age != 7*time.Minute {
		t.Errorf("tweet mẫu mới nhất đăng cách đây %v, cần 7 phút", age)
	}
	tweet, _, _ := s.Post("an", "mới")
	if !tweet.CreatedAt.Equal(now) {
		t.Error("sau dữ liệu mẫu phải dùng lại đồng hồ thật")
	}
}

func TestConcurrentUse(t *testing.T) {
	s, err := NewDemo(time.Now)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, u := range demoUsers {
		wg.Go(func() {
			for i := range 100 {
				tweet, _, err := s.Post(u.ID, "song song")
				if err != nil {
					t.Error(err)
					return
				}
				if i%2 == 0 {
					_ = s.Delete(u.ID, tweet.ID)
				}
				if u.ID != "chi" {
					_ = s.SetFollow(u.ID, "chi", i%2 == 0)
				}
			}
		})
		wg.Go(func() {
			for range 100 {
				for _, strategy := range []string{"pull", "push"} {
					page, err := s.Feed(u.ID, strategy, 0, 20)
					if err != nil {
						t.Error(err)
						return
					}
					for i := 1; i < len(page.Tweets); i++ {
						if page.Tweets[i-1].ID <= page.Tweets[i].ID {
							t.Errorf("%s: feed sai thứ tự hoặc bị trùng", strategy)
							return
						}
					}
				}
			}
		})
	}
	wg.Wait()
}
