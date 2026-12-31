package jobs

import (
	"errors"
	"net/http"

	"jobretry/internal/httpx"
)

const listLimit = 50

// Routes đăng ký API vào mux.
func (m *Manager) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/jobs", m.handleSubmit)
	mux.HandleFunc("GET /api/jobs", m.handleList)
	mux.HandleFunc("GET /api/jobs/{id}", m.handleGet)
	mux.HandleFunc("POST /api/jobs/{id}/retry", m.handleRetry)
}

func (m *Manager) handleSubmit(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 100 {
		httpx.Error(w, http.StatusBadRequest, "Thiếu Idempotency-Key hợp lệ.")
		return
	}
	var req struct {
		Kind string `json:"kind"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	job, replayed, err := m.Submit(key, req.Kind)
	if replayed {
		w.Header().Set("Idempotent-Replayed", "true")
	}
	accepted(w, job, err)
}

func (m *Manager) handleRetry(w http.ResponseWriter, r *http.Request) {
	job, err := m.Retry(r.PathValue("id"))
	accepted(w, job, err)
}

func (m *Manager) handleList(w http.ResponseWriter, _ *http.Request) {
	httpx.Write(w, http.StatusOK, m.List(listLimit))
}

func (m *Manager) handleGet(w http.ResponseWriter, r *http.Request) {
	job, err := m.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.Write(w, http.StatusOK, job)
}

// accepted trả 202: job đã được nhận nhưng chưa xong,
// client xem kết quả ở địa chỉ trong header Location.
func accepted(w http.ResponseWriter, job Job, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Location", "/api/jobs/"+job.ID)
	httpx.Write(w, http.StatusAccepted, job)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrInvalidKind):
		status = http.StatusBadRequest
	case errors.Is(err, ErrKeyReused), errors.Is(err, ErrNotRetryable):
		status = http.StatusConflict
	case errors.Is(err, ErrBusy), errors.Is(err, ErrClosed):
		w.Header().Set("Retry-After", "5")
		status = http.StatusServiceUnavailable
	}
	httpx.Error(w, status, err.Error())
}
