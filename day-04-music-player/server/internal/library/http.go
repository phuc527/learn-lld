package library

import (
	"bytes"
	"net/http"
	"time"

	"musicplayer/internal/httpx"
)

// Routes đăng ký API đọc thư viện vào mux.
func (l *Library) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/tracks", func(w http.ResponseWriter, _ *http.Request) {
		httpx.Write(w, http.StatusOK, l.Tracks())
	})
	mux.HandleFunc("GET /api/tracks/{id}/audio", l.handleAudio)
}

func (l *Library) handleAudio(w http.ResponseWriter, r *http.Request) {
	wav, ok := l.audio[r.PathValue("id")]
	if !ok {
		httpx.Error(w, http.StatusNotFound, "không tìm thấy bài hát trong thư viện")
		return
	}
	w.Header().Set("Content-Type", "audio/wav")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	// ServeContent xử lý header Range, nhờ đó trình duyệt tua được.
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(wav))
}
