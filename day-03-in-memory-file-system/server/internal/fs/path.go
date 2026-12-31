package fs

import (
	"path"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxName  = 100 // ký tự
	maxDepth = 32  // tầng, không tính gốc
)

// split chuẩn hóa đường dẫn tuyệt đối và tách thành các tên. Gốc cho kết quả rỗng.
//
// path.Clean gộp "//", bỏ "." và xử lý ".." theo mặt chữ: "/a/../b" luôn là "/b",
// kể cả khi "/a" không tồn tại. ".." ở gốc đứng yên tại gốc.
func split(p string) ([]string, error) {
	if !strings.HasPrefix(p, "/") || !utf8.ValidString(p) {
		return nil, ErrInvalidPath
	}
	clean := path.Clean(p)
	if clean == "/" {
		return nil, nil
	}
	names := strings.Split(clean[1:], "/")
	if len(names) > maxDepth {
		return nil, ErrTooDeep
	}
	for _, name := range names {
		if !validName(name) {
			return nil, ErrInvalidPath
		}
	}
	return names, nil
}

// validName cấm khoảng trắng ở hai đầu, vì "a" và "a " nhìn giống hệt nhau.
func validName(name string) bool {
	return name != "" && strings.TrimSpace(name) == name &&
		utf8.RuneCountInString(name) <= maxName &&
		!strings.ContainsFunc(name, unicode.IsControl)
}

func join(names []string) string {
	return "/" + strings.Join(names, "/")
}
