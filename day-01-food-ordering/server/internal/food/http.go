package food

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"foodordering/internal/httpx"
)

const (
	heartbeat    = 15 * time.Second
	writeTimeout = 10 * time.Second
)

// Routes đăng ký API của lab vào mux.
func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/events", s.handleEvents)
	mux.HandleFunc("POST /api/orders", s.handlePlace)
	mux.HandleFunc("POST /api/orders/{id}/transition", s.handleTransition)
	mux.HandleFunc("PUT /api/strategy", s.handleStrategy)
}

func (s *Service) handlePlace(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 100 {
		httpx.Error(w, http.StatusBadRequest, "Thiếu Idempotency-Key hợp lệ.")
		return
	}
	var req PlaceOrder
	if !httpx.Read(w, r, &req) {
		return
	}
	order, err := s.Place(key, req)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.Write(w, http.StatusCreated, order)
}

// handleTransition nhận role từ client vì lab không có đăng nhập.
// Hệ thống thật phải lấy role và chủ đơn từ phiên đăng nhập.
func (s *Service) handleTransition(w http.ResponseWriter, r *http.Request) {
	var req Action
	if !httpx.Read(w, r, &req) {
		return
	}
	order, err := s.Transition(r.PathValue("id"), req.To, req.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, order)
}

func (s *Service) handleStrategy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Strategy string `json:"strategy"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	if err := s.SetStrategy(req.Strategy); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleEvents đẩy State qua Server-Sent Events mỗi khi có thay đổi.
func (s *Service) handleEvents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)

	states, cancel := s.Subscribe()
	defer cancel()
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()

	for {
		msg := ": ping\n\n"
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
		case state := <-states:
			data, err := json.Marshal(state)
			if err != nil {
				return
			}
			msg = fmt.Sprintf("data: %s\n\n", data)
		}
		// Client ngừng đọc thì lệnh ghi phải thất bại, không được treo mãi.
		if err := rc.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
			return
		}
		if _, err := fmt.Fprint(w, msg); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrInvalidOrder):
		status = http.StatusBadRequest
	case errors.Is(err, ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, ErrInvalidTransition), errors.Is(err, ErrNoRider), errors.Is(err, ErrKeyReused):
		status = http.StatusConflict
	}
	httpx.Error(w, status, err.Error())
}
