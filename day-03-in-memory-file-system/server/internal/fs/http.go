package fs

import (
	"errors"
	"net/http"

	"memfs/internal/httpx"
)

// Routes đăng ký API vào mux. Đường dẫn file nằm trong query hoặc body,
// không nằm trong URL path, để dấu "/" và ".." không bị proxy hay router sửa.
func (f *FS) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/entries", f.handleList)
	mux.HandleFunc("DELETE /api/entries", f.handleRemove)
	mux.HandleFunc("GET /api/files", f.handleRead)
	mux.HandleFunc("PUT /api/files", f.handleWrite)
	mux.HandleFunc("POST /api/dirs", f.handleMkdir)
	mux.HandleFunc("POST /api/move", f.handleMove)
}

func (f *FS) handleList(w http.ResponseWriter, r *http.Request) {
	dir, entries, err := f.List(r.URL.Query().Get("path"))
	reply(w, struct {
		Entry
		Entries []Entry `json:"entries"`
	}{dir, entries}, err)
}

func (f *FS) handleRead(w http.ResponseWriter, r *http.Request) {
	entry, content, err := f.Read(r.URL.Query().Get("path"))
	reply(w, struct {
		Entry
		Content string `json:"content"`
	}{entry, content}, err)
}

func (f *FS) handleWrite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path       string `json:"path"`
		Content    string `json:"content"`
		CreateOnly bool   `json:"createOnly"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	entry, err := f.Write(req.Path, req.Content, req.CreateOnly)
	reply(w, entry, err)
}

func (f *FS) handleMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	entry, err := f.Mkdir(req.Path)
	reply(w, entry, err)
}

func (f *FS) handleMove(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	entry, err := f.Move(req.From, req.To)
	reply(w, entry, err)
}

func (f *FS) handleRemove(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if err := f.Remove(q.Get("path"), q.Get("recursive") == "true"); err != nil {
		httpx.Error(w, statusOf(err), err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func reply(w http.ResponseWriter, body any, err error) {
	if err != nil {
		httpx.Error(w, statusOf(err), err.Error())
		return
	}
	httpx.Write(w, http.StatusOK, body)
}

func statusOf(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrInvalidPath), errors.Is(err, ErrTooDeep), errors.Is(err, ErrRoot):
		return http.StatusBadRequest
	case errors.Is(err, ErrTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, ErrFull):
		return http.StatusInsufficientStorage
	case errors.Is(err, ErrExists), errors.Is(err, ErrNotDir), errors.Is(err, ErrIsDir),
		errors.Is(err, ErrNotEmpty), errors.Is(err, ErrIntoSelf):
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}
