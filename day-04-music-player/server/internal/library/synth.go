package library

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const sampleRate = 22050

type note struct {
	freq  float64 // 0 là khoảng lặng.
	beats float64
}

// render biến một bài thành file WAV mono 16 bit và trả thời lượng thật của nó.
func render(s song) ([]byte, time.Duration, error) {
	var samples []int16
	for _, token := range strings.Fields(s.notes) {
		n, err := parseNote(token)
		if err != nil {
			return nil, 0, err
		}
		samples = append(samples, tone(n.freq, n.beats*60/s.bpm)...)
	}
	length := time.Duration(len(samples)) * time.Second / sampleRate
	return wav(samples), length, nil
}

// parseNote đọc "C#4:1.5": tên nốt, quãng tám, số phách. Không ghi phách là 1.
func parseNote(token string) (note, error) {
	name, length, hasLength := strings.Cut(token, ":")
	beats := 1.0
	if hasLength {
		var err error
		if beats, err = strconv.ParseFloat(length, 64); err != nil || beats <= 0 {
			return note{}, fmt.Errorf("số phách không hợp lệ: %q", token)
		}
	}
	if name == "-" {
		return note{0, beats}, nil
	}
	if len(name) < 2 {
		return note{}, fmt.Errorf("nốt không hợp lệ: %q", token)
	}
	letter, octave := name[:len(name)-1], int(name[len(name)-1]-'0')
	step, ok := map[string]int{
		"C": 0, "C#": 1, "D": 2, "D#": 3, "E": 4, "F": 5,
		"F#": 6, "G": 7, "G#": 8, "A": 9, "A#": 10, "B": 11,
	}[letter]
	if !ok || octave < 0 || octave > 8 {
		return note{}, fmt.Errorf("nốt không hợp lệ: %q", token)
	}
	// Nốt A4 là 440 Hz, mỗi nửa cung nhân thêm căn bậc 12 của 2.
	semitones := (octave-4)*12 + step - 9
	return note{440 * math.Pow(2, float64(semitones)/12), beats}, nil
}

// tone tạo một nốt nhỏ dần, giống tiếng gảy đàn.
func tone(freq, seconds float64) []int16 {
	out := make([]int16, int(seconds*sampleRate))
	for i := range out {
		t := float64(i) / sampleRate
		angle := 2 * math.Pi * freq * t
		wave := math.Sin(angle) + 0.4*math.Sin(2*angle) + 0.15*math.Sin(3*angle)
		// Vào và ra êm trong 10 ms, nếu không sẽ có tiếng "tách" giữa hai nốt.
		edge := min(1, t/0.01, (seconds-t)/0.01)
		out[i] = int16(wave * edge * math.Exp(-2.5*t) * 9000)
	}
	return out
}

// wav gắn phần đầu 44 byte của định dạng WAV vào trước dữ liệu.
func wav(samples []int16) []byte {
	size := uint32(len(samples) * 2)
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	put := func(v any) { binary.Write(&buf, binary.LittleEndian, v) } // bytes.Buffer không bao giờ lỗi.
	put(36 + size)
	buf.WriteString("WAVEfmt ")
	put(uint32(16))             // Độ dài phần mô tả.
	put([]uint16{1, 1})         // PCM, một kênh.
	put(uint32(sampleRate))     // Số mẫu mỗi giây.
	put(uint32(sampleRate * 2)) // Số byte mỗi giây.
	put([]uint16{2, 16})        // Byte mỗi mẫu, bit mỗi mẫu.
	buf.WriteString("data")
	put(size)
	put(samples)
	return buf.Bytes()
}
