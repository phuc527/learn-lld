package twitter

import (
	"cmp"
	"errors"
	"net/http"
	"strconv"

	"twitterlab/internal/httpx"
)

const defaultPage = "10"

// Routes đăng ký API.
//
// {id} trên URL đóng vai người đang đăng nhập. Hệ thống thật phải lấy ID này từ
// phiên đăng nhập, nếu không ai cũng giả làm người khác được.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/users/{id}/people", s.handlePeople)
	mux.HandleFunc("GET /api/users/{id}/feed", s.handleFeed)
	mux.HandleFunc("POST /api/users/{id}/tweets", s.handlePost)
	mux.HandleFunc("DELETE /api/users/{id}/tweets/{tweetId}", s.handleDelete)
	mux.HandleFunc("PUT /api/users/{id}/following/{otherId}", s.handleFollow(true))
	mux.HandleFunc("DELETE /api/users/{id}/following/{otherId}", s.handleFollow(false))
}

func (s *Service) handlePeople(w http.ResponseWriter, r *http.Request) {
	people, err := s.People(r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, people)
}

func (s *Service) handleFeed(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	before, err1 := strconv.ParseInt(cmp.Or(query.Get("before"), "0"), 10, 64)
	limit, err2 := strconv.Atoi(cmp.Or(query.Get("limit"), defaultPage))
	if err1 != nil || err2 != nil {
		fail(w, ErrPage)
		return
	}
	page, err := s.Feed(r.PathValue("id"), cmp.Or(query.Get("strategy"), "pull"), before, limit)
	if err != nil {
		fail(w, err)
		return
	}
	if page.Tweets == nil {
		page.Tweets = []*Tweet{} // Để JSON là [] thay vì null.
	}
	httpx.Write(w, http.StatusOK, page)
}

func (s *Service) handlePost(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if !httpx.Read(w, r, &body) {
		return
	}
	tweet, writes, err := s.Post(r.PathValue("id"), body.Text)
	if err != nil {
		fail(w, err)
		return
	}
	httpx.Write(w, http.StatusCreated, map[string]any{"tweet": tweet, "writes": writes})
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request) {
	tweetID, err := strconv.ParseInt(r.PathValue("tweetId"), 10, 64)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, "ID tweet không hợp lệ.")
		return
	}
	if err := s.Delete(r.PathValue("id"), tweetID); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleFollow trả lại danh sách người dùng, để giao diện có số follower mới.
func (s *Service) handleFollow(follow bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.SetFollow(r.PathValue("id"), r.PathValue("otherId"), follow); err != nil {
			fail(w, err)
			return
		}
		s.handlePeople(w, r)
	}
}

func fail(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, ErrNoUser):
		status = http.StatusNotFound
	case errors.Is(err, ErrNotAuthor):
		status = http.StatusForbidden
	case errors.Is(err, ErrTooMany):
		status = http.StatusConflict
	}
	httpx.Error(w, status, err.Error())
}
