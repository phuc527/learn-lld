// Package task giả lập công việc nền mà job phải làm.
package task

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ErrPermanent đánh dấu lỗi mà thử lại cũng vô ích.
// Mọi lỗi khác được coi là tạm thời.
var ErrPermanent = errors.New("lỗi vĩnh viễn")

const workTime = 600 * time.Millisecond

// flakyFailures là số lần đầu mà job "flaky" thất bại.
const flakyFailures = 2

// Runner làm một lần thử. attempt bắt đầu từ 1.
type Runner func(ctx context.Context, kind string, attempt int) error

func Valid(kind string) bool {
	switch kind {
	case "ok", "flaky", "invalid", "slow":
		return true
	}
	return false
}

// Run là Runner giả lập dùng trong lab.
func Run(ctx context.Context, kind string, attempt int) error {
	if kind == "slow" {
		<-ctx.Done()
		return ctx.Err()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(workTime):
	}
	switch {
	case kind == "flaky" && attempt <= flakyFailures:
		return errors.New("dịch vụ email tạm thời không phản hồi")
	case kind == "invalid":
		return fmt.Errorf("%w: địa chỉ email không tồn tại", ErrPermanent)
	}
	return nil
}
