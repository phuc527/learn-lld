// Package jobs là bản đã sửa của API gửi job và thử lại.
package jobs

import "time"

type Status string

const (
	Queued       Status = "QUEUED"
	Running      Status = "RUNNING"
	WaitingRetry Status = "WAITING_RETRY"
	Succeeded    Status = "SUCCEEDED"
	Failed       Status = "FAILED"
)

// Attempt là kết quả của một lần thử. Error rỗng nghĩa là thành công.
type Attempt struct {
	DurationMs int64  `json:"durationMs"`
	Error      string `json:"error"`
}

// Job là bản sao an toàn để trả ra ngoài.
type Job struct {
	ID       string    `json:"id"`
	Kind     string    `json:"kind"`
	Status   Status    `json:"status"`
	Attempts []Attempt `json:"attempts"`
	// RetryInMs là thời gian còn lại, không phải mốc giờ,
	// nên client lệch đồng hồ vẫn hiện đúng.
	RetryInMs int64 `json:"retryInMs"`
}

// record là job bên trong Manager, chỉ được đọc và sửa khi giữ khóa.
type record struct {
	Job
	tries     int // số lần thử của lượt chạy này, về 0 khi retry thủ công
	startedAt time.Time
	retryAt   time.Time
}

func (r *record) snapshot() Job {
	job := r.Job
	if job.Status == WaitingRetry {
		job.RetryInMs = max(0, time.Until(r.retryAt).Milliseconds())
	}
	return job
}
