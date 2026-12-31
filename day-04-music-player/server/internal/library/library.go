// Package library chứa các bài hát mẫu và âm thanh của chúng.
package library

import (
	"fmt"
	"time"
)

// Track là thông tin của một bài hát, không kèm âm thanh.
type Track struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	Artist     string        `json:"artist"`
	Duration   time.Duration `json:"-"`
	DurationMs int64         `json:"durationMs"`
}

// Library chỉ đọc sau khi tạo, nên không cần khóa.
type Library struct {
	tracks []Track
	audio  map[string][]byte
}

// New tạo âm thanh cho mọi bài mẫu và giữ trong RAM (khoảng 5 MB).
func New() (*Library, error) {
	lib := &Library{audio: make(map[string][]byte)}
	for _, s := range songs {
		wav, length, err := render(s)
		if err != nil {
			return nil, fmt.Errorf("bài %q: %w", s.id, err)
		}
		lib.audio[s.id] = wav
		lib.tracks = append(lib.tracks, Track{
			ID: s.id, Title: s.title, Artist: s.artist,
			Duration: length, DurationMs: length.Milliseconds(),
		})
	}
	return lib, nil
}

// Tracks trả các bài theo thứ tự hiển thị.
func (l *Library) Tracks() []Track { return l.tracks }

// Find tìm bài theo ID.
func (l *Library) Find(id string) (Track, bool) {
	for _, t := range l.tracks {
		if t.ID == id {
			return t, true
		}
	}
	return Track{}, false
}
