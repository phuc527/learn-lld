// Package twitter chứa người dùng, tweet, quan hệ follow và hai cách tạo feed.
package twitter

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	maxText   = 280
	maxTweets = 500 // Mỗi người, để dữ liệu trong RAM có giới hạn.
	maxPage   = 50
)

var (
	ErrNoUser     = errors.New("Không có người dùng này.")
	ErrNoStrategy = errors.New("Cách tạo feed phải là pull hoặc push.")
	ErrPage       = errors.New("Vị trí hoặc kích thước trang không hợp lệ.")
	ErrText       = fmt.Errorf("Tweet phải có từ 1 đến %d ký tự.", maxText)
	ErrSelfFollow = errors.New("Bạn không thể follow chính mình.")
	ErrNotAuthor  = errors.New("Bạn chỉ xóa được tweet của mình.")
	ErrTooMany    = fmt.Errorf("Bạn đã đăng tối đa %d tweet. Hãy xóa bớt trước.", maxTweets)
)

// Service là cửa duy nhất để đọc và sửa dữ liệu.
//
// Dùng RWMutex vì đọc feed là việc nhiều nhất và phải gộp nhiều danh sách; các
// lần đọc không cần chờ nhau.
type Service struct {
	mu         sync.RWMutex
	now        func() time.Time
	order      []*account // Thứ tự hiển thị.
	accounts   map[string]*account
	tweets     map[int64]*Tweet
	lastID     int64
	strategies map[string]feedStrategy
}

// New tạo Service với danh sách người dùng cố định.
func New(users []User, now func() time.Time) *Service {
	s := &Service{
		now:        now,
		accounts:   map[string]*account{},
		tweets:     map[int64]*Tweet{},
		strategies: map[string]feedStrategy{"pull": pull{}, "push": newPush()},
	}
	for _, u := range users {
		a := &account{User: u, following: map[string]*account{}, followers: map[string]*account{}}
		s.order = append(s.order, a)
		s.accounts[u.ID] = a
	}
	return s
}

// Post đăng tweet. writes cho biết mỗi cách tạo feed phải ghi bao nhiêu danh sách.
func (s *Service) Post(authorID, text string) (t *Tweet, writes map[string]int, err error) {
	text = strings.TrimSpace(text)
	if !strings.ContainsFunc(text, visible) || utf8.RuneCountInString(text) > maxText {
		return nil, nil, ErrText
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	author, ok := s.accounts[authorID]
	if !ok {
		return nil, nil, ErrNoUser
	}
	if len(author.tweets) >= maxTweets {
		return nil, nil, ErrTooMany
	}
	s.lastID++
	t = &Tweet{ID: s.lastID, Author: author.User, Text: text, CreatedAt: s.now()}
	s.tweets[t.ID] = t
	author.tweets = append(author.tweets, t)
	writes = map[string]int{}
	for name, strategy := range s.strategies {
		writes[name] = strategy.posted(author, t)
	}
	return t, writes, nil
}

// Delete xóa tweet của chính mình. Tweet không còn thì coi như đã xóa xong, nên
// gửi lại lệnh vẫn an toàn.
func (s *Service) Delete(userID string, tweetID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	author, ok := s.accounts[userID]
	if !ok {
		return ErrNoUser
	}
	t, ok := s.tweets[tweetID]
	if !ok {
		return nil
	}
	if t.Author.ID != userID {
		return ErrNotAuthor
	}
	delete(s.tweets, tweetID)
	author.tweets = without(author.tweets, t)
	for _, strategy := range s.strategies {
		strategy.deleted(author, t)
	}
	return nil
}

// SetFollow cho viewer follow hoặc bỏ follow other. Lặp lại thì không đổi gì.
func (s *Service) SetFollow(viewerID, otherID string, follow bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	viewer, other := s.accounts[viewerID], s.accounts[otherID]
	if viewer == nil || other == nil {
		return ErrNoUser
	}
	if viewer == other {
		return ErrSelfFollow
	}
	if _, already := viewer.following[otherID]; already == follow {
		return nil
	}
	if follow {
		viewer.following[otherID] = other
		other.followers[viewerID] = viewer
	} else {
		delete(viewer.following, otherID)
		delete(other.followers, viewerID)
	}
	for _, strategy := range s.strategies {
		if follow {
			strategy.followed(viewer, other)
		} else {
			strategy.unfollowed(viewer, other)
		}
	}
	return nil
}

// Feed trả một trang tweet của viewer và những người họ follow, mới nhất trước.
// before là NextBefore của trang trước, hoặc 0 cho trang đầu.
func (s *Service) Feed(viewerID, strategyName string, before int64, limit int) (Page, error) {
	if before < 0 || limit < 1 || limit > maxPage {
		return Page{}, ErrPage
	}
	if before == 0 {
		before = math.MaxInt64
	}
	strategy, ok := s.strategies[strategyName]
	if !ok {
		return Page{}, ErrNoStrategy
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	viewer, ok := s.accounts[viewerID]
	if !ok {
		return Page{}, ErrNoUser
	}
	// Lấy dư một tweet để biết còn trang sau hay không.
	tweets, cost := strategy.page(viewer, before, limit+1)
	page := Page{Tweets: tweets, Cost: cost}
	if len(tweets) > limit {
		page.Tweets = tweets[:limit]
		page.NextBefore = tweets[limit-1].ID
	}
	return page, nil
}

// People liệt kê mọi người, kèm việc viewer có đang follow họ không.
func (s *Service) People(viewerID string) ([]Person, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	viewer, ok := s.accounts[viewerID]
	if !ok {
		return nil, ErrNoUser
	}
	people := make([]Person, len(s.order))
	for i, a := range s.order {
		_, following := viewer.following[a.ID]
		people[i] = Person{User: a.User, Followers: len(a.followers), Following: following}
	}
	return people, nil
}

// visible loại khoảng trắng và ký tự vô hình như U+200B.
func visible(r rune) bool { return unicode.IsGraphic(r) && !unicode.IsSpace(r) }
