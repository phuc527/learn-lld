package workspace

import "fmt"

// op là một phép biến đổi có tham số k.
type op struct {
	minK, maxK int
	apply      func(v, k int) int
}

var ops = map[string]op{
	"add": {-100, 100, func(v, k int) int { return v + k }},
	"mul": {-10, 10, func(v, k int) int { return v * k }},
	// Cộng k rồi chia dư lần nữa, để số âm cũng cho kết quả từ 0 đến k-1.
	"mod": {2, 10, func(v, k int) int { return (v%k + k) % k }},
}

func transform(name string, k int) (func(int) int, error) {
	o, ok := ops[name]
	if !ok {
		return nil, ErrOp
	}
	if k < o.minK || k > o.maxK {
		return nil, fmt.Errorf("Với phép này, k phải từ %d đến %d.", o.minK, o.maxK)
	}
	return func(v int) int { return o.apply(v, k) }, nil
}
