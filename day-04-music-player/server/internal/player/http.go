package player

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"musicplayer/internal/httpx"
)

// Routes đăng ký API vào mux. Mọi lệnh trả về trạng thái mới.
func (p *Player) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/player", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, p.State(), nil)
	})
	simple := map[string]func() (State, error){
		"play": p.Play, "pause": p.Pause, "stop": p.Stop, "next": p.Next, "previous": p.Previous,
	}
	for name, command := range simple {
		mux.HandleFunc("POST /api/player/"+name, func(w http.ResponseWriter, _ *http.Request) {
			state, err := command()
			reply(w, state, err)
		})
	}
	mux.HandleFunc("PUT /api/player/position", p.handleSeek)
	mux.HandleFunc("PATCH /api/player/modes", p.handleModes)
	mux.HandleFunc("POST /api/queue", p.handleAdd)
	mux.HandleFunc("POST /api/queue/{id}/play", withID(p.PlayItem))
	mux.HandleFunc("DELETE /api/queue/{id}", withID(p.Remove))
}

func (p *Player) handleSeek(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ItemID     int   `json:"itemId"`
		PositionMs int64 `json:"positionMs"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	// Chặn số quá lớn trước khi đổi đơn vị, nếu không phép nhân sẽ tràn số.
	ms := min(max(req.PositionMs, 0), math.MaxInt64/int64(time.Millisecond))
	state, err := p.Seek(req.ItemID, time.Duration(ms)*time.Millisecond)
	reply(w, state, err)
}

func (p *Player) handleModes(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Shuffle *bool   `json:"shuffle"`
		Repeat  *Repeat `json:"repeat"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	state, err := p.SetModes(req.Shuffle, req.Repeat)
	reply(w, state, err)
}

func (p *Player) handleAdd(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TrackID string `json:"trackId"`
	}
	if !httpx.Read(w, r, &req) {
		return
	}
	state, err := p.Add(req.TrackID)
	reply(w, state, err)
}

func withID(command func(id int) (State, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			reply(w, State{}, ErrItemNotFound)
			return
		}
		state, err := command(id)
		reply(w, state, err)
	}
}

func reply(w http.ResponseWriter, state State, err error) {
	if err != nil {
		httpx.Error(w, statusOf(err), err.Error())
		return
	}
	httpx.Write(w, http.StatusOK, state)
}

func statusOf(err error) int {
	switch {
	case errors.Is(err, ErrItemNotFound), errors.Is(err, ErrTrackNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrBadRepeat):
		return http.StatusBadRequest
	case errors.Is(err, ErrEmptyQueue), errors.Is(err, ErrQueueFull), errors.Is(err, ErrTrackChanged):
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}
