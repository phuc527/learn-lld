package library

import (
	"math"
	"testing"
	"time"
)

func TestSongsRender(t *testing.T) {
	lib, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, track := range lib.Tracks() {
		if track.Duration < 10*time.Second || track.Duration > 25*time.Second {
			t.Errorf("%s dài %v, cần từ 10 đến 25 giây", track.ID, track.Duration)
		}
		// Thời lượng báo cho player phải khớp với độ dài file âm thanh.
		samples := (len(lib.audio[track.ID]) - 44) / 2
		if got := time.Duration(samples) * time.Second / sampleRate; got != track.Duration {
			t.Errorf("%s: file dài %v, player nghĩ là %v", track.ID, got, track.Duration)
		}
	}
}

func TestParseNote(t *testing.T) {
	for token, want := range map[string]note{
		"A4": {440, 1}, "A5:2": {880, 2}, "C4:0.5": {261.63, 0.5}, "-:3": {0, 3},
	} {
		got, err := parseNote(token)
		if err != nil || math.Abs(got.freq-want.freq) > 0.01 || got.beats != want.beats {
			t.Errorf("%s: có %v (%v), cần %v", token, got, err, want)
		}
	}
	for _, token := range []string{"", "H4", "C", "C9", "C4:0", "C4:x", "4"} {
		if _, err := parseNote(token); err == nil {
			t.Errorf("%q phải báo lỗi", token)
		}
	}
}
