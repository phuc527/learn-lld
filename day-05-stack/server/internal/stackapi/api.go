// Package stackapi đưa stack và thí nghiệm tranh chấp ra HTTP.
package stackapi

import (
	"fmt"
	"net/http"

	"stacklab/internal/httpx"
	"stacklab/internal/race"
	"stacklab/internal/stack"
)

const maxRace = 100

type popResponse[T any] struct {
	Popped T                 `json:"popped"`
	Stack  stack.Snapshot[T] `json:"stack"`
}

// Routes đăng ký API cho một stack. clean chuẩn hóa giá trị gửi lên, hoặc báo
// lỗi bằng câu hiện được cho người dùng.
func Routes[T any](mux *http.ServeMux, kind string, s *stack.SyncStack[T], clean func(T) (T, error)) {
	base := "/api/stacks/" + kind

	mux.HandleFunc("GET "+base, func(w http.ResponseWriter, _ *http.Request) {
		httpx.Write(w, http.StatusOK, s.Snapshot())
	})

	mux.HandleFunc("POST "+base+"/push", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Value *T `json:"value"` // Con trỏ, để phân biệt "thiếu" với số 0.
		}
		if !httpx.Read(w, r, &body) {
			return
		}
		if body.Value == nil {
			httpx.Error(w, http.StatusBadRequest, "Hãy nhập một giá trị.")
			return
		}
		value, err := clean(*body.Value)
		if err != nil {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.Push(value); err != nil { // Chỉ có thể là stack.ErrFull.
			httpx.Error(w, http.StatusConflict, "Stack đã đầy. Hãy Pop bớt trước.")
			return
		}
		httpx.Write(w, http.StatusOK, s.Snapshot())
	})

	mux.HandleFunc("POST "+base+"/pop", func(w http.ResponseWriter, _ *http.Request) {
		value, ok := s.Pop()
		if !ok {
			httpx.Error(w, http.StatusConflict, "Stack đang rỗng, không có gì để Pop.")
			return
		}
		httpx.Write(w, http.StatusOK, popResponse[T]{Popped: value, Stack: s.Snapshot()})
	})

	mux.HandleFunc("DELETE "+base, func(w http.ResponseWriter, _ *http.Request) {
		s.Clear()
		httpx.Write(w, http.StatusOK, s.Snapshot())
	})
}

// RaceRoute đăng ký API chạy thí nghiệm tranh chấp.
func RaceRoute(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/race", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Items   int `json:"items"`
			Workers int `json:"workers"`
		}
		if !httpx.Read(w, r, &body) {
			return
		}
		if min(body.Items, body.Workers) < 1 || max(body.Items, body.Workers) > maxRace {
			httpx.Error(w, http.StatusBadRequest,
				fmt.Sprintf("Số phần tử và số worker phải từ 1 đến %d.", maxRace))
			return
		}
		httpx.Write(w, http.StatusOK, map[string]any{
			"items":        body.Items,
			"workers":      body.Workers,
			"checkThenPop": race.RunCheckThenPop(body.Items, body.Workers),
			"popOnly":      race.RunPopOnly(body.Items, body.Workers),
		})
	})
}
