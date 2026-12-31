// Package httpx gom phần đọc/ghi JSON của API.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

// maxBody dư cho mọi lệnh của lab này, vì chúng chỉ gửi vài trường ngắn.
const maxBody = 4 << 10

// Write trả v dưới dạng JSON.
func Write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// Error trả {"error": msg}.
func Error(w http.ResponseWriter, status int, msg string) {
	Write(w, status, map[string]string{"error": msg})
}

// Read đọc body vào dst. Nếu body sai, nó tự trả lỗi và báo false.
func Read(w http.ResponseWriter, r *http.Request, dst any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil {
		// Sau JSON không được còn gì nữa.
		if _, err = dec.Token(); err == io.EOF {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		Error(w, http.StatusRequestEntityTooLarge, "Dữ liệu gửi lên quá lớn.")
		return false
	}
	Error(w, http.StatusBadRequest, "Dữ liệu gửi lên không hợp lệ.")
	return false
}
