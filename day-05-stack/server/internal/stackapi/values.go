package stackapi

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxNumber = 1_000_000_000
	maxWord   = 20
)

// CleanNumber nhận số trong khoảng cho phép.
func CleanNumber(n int) (int, error) {
	if n < -maxNumber || n > maxNumber {
		return 0, fmt.Errorf("Số phải từ -%d đến %d.", maxNumber, maxNumber)
	}
	return n, nil
}

// CleanWord bỏ khoảng trắng hai đầu và nhận chữ ngắn trên một dòng.
func CleanWord(word string) (string, error) {
	word = strings.TrimSpace(word)
	// Có những ký tự không phải khoảng trắng mà vẫn vô hình, như U+200B.
	if !strings.ContainsFunc(word, unicode.IsGraphic) {
		return "", errors.New("Hãy nhập chữ, không chỉ khoảng trắng.")
	}
	if utf8.RuneCountInString(word) > maxWord || strings.ContainsFunc(word, unicode.IsControl) {
		return "", fmt.Errorf("Chữ dài tối đa %d ký tự, trên một dòng.", maxWord)
	}
	return word, nil
}
