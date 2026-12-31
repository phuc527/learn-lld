// Package httpx gom phần đọc/ghi JSON của API.
package httpx

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

// maxBody rộng hơn giới hạn 32 KB của file, vì JSON có thể mã hóa một ký tự
// thành nhiều byte.
const maxBody = 256 << 10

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
	if err := dec.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			Error(w, http.StatusRequestEntityTooLarge, "Dữ liệu gửi lên quá lớn.")
			return false
		}
		Error(w, http.StatusBadRequest, "Dữ liệu gửi lên không hợp lệ.")
		return false
	}
	return true
}
