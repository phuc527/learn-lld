package workspace

import (
	"errors"
	"net/http"
	"slices"
	"strconv"

	"lazylab/internal/httpx"
)

// Routes đăng ký API. Các lệnh đọc dùng POST, vì chúng làm đổi bộ nhớ đệm mà giao
// diện đang hiển thị.
func (w *Workspace) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/arrays", func(rw http.ResponseWriter, _ *http.Request) {
		httpx.Write(rw, http.StatusOK, w.State())
	})

	mux.HandleFunc("PUT /api/source", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Items []*int `json:"items"`
		}
		if httpx.Read(rw, r, &body) && present(rw, body.Items...) {
			items := make([]int, len(body.Items))
			for i, v := range body.Items {
				items[i] = *v
			}
			reply(rw)(w.Reset(items))
		}
	})

	mux.HandleFunc("POST /api/arrays", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			ParentID *int   `json:"parentId"`
			Op       string `json:"op"`
			K        *int   `json:"k"`
		}
		if httpx.Read(rw, r, &body) && present(rw, body.ParentID, body.K) {
			reply(rw)(w.Map(*body.ParentID, body.Op, *body.K))
		}
	})

	mux.HandleFunc("POST /api/arrays/{id}/at", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Index *int `json:"index"`
		}
		if id, ok := pathID(rw, r); ok && httpx.Read(rw, r, &body) && present(rw, body.Index) {
			reply(rw)(w.At(id, *body.Index))
		}
	})

	mux.HandleFunc("POST /api/arrays/{id}/index-of", func(rw http.ResponseWriter, r *http.Request) {
		var body struct {
			Value *int `json:"value"`
		}
		if id, ok := pathID(rw, r); ok && httpx.Read(rw, r, &body) && present(rw, body.Value) {
			reply(rw)(w.IndexOf(id, *body.Value))
		}
	})

	mux.HandleFunc("POST /api/arrays/{id}/values", func(rw http.ResponseWriter, r *http.Request) {
		if id, ok := pathID(rw, r); ok {
			reply(rw)(w.Values(id))
		}
	})
}

// present trả lỗi nếu thiếu số nào. Không có nó, số bị thiếu sẽ được hiểu là 0.
func present(rw http.ResponseWriter, numbers ...*int) bool {
	missing := slices.Contains(numbers, nil)
	if missing {
		httpx.Error(rw, http.StatusBadRequest, "Dữ liệu gửi lên bị thiếu số.")
	}
	return !missing
}

func pathID(rw http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		httpx.Error(rw, http.StatusBadRequest, "ID array không hợp lệ.")
	}
	return id, err == nil
}

// reply trả hàm nhận thẳng kết quả của một lệnh, để mỗi handler chỉ còn một dòng.
func reply(rw http.ResponseWriter) func(Reply, error) {
	return func(result Reply, err error) {
		switch {
		case err == nil:
			httpx.Write(rw, http.StatusOK, result)
		case errors.Is(err, ErrNoArray):
			httpx.Error(rw, http.StatusNotFound, err.Error())
		case errors.Is(err, ErrFull):
			httpx.Error(rw, http.StatusConflict, err.Error())
		default:
			httpx.Error(rw, http.StatusBadRequest, err.Error())
		}
	}
}
