package player

import (
	"math/rand/v2"
	"slices"
)

// Repeat là kiểu lặp lại.
type Repeat string

const (
	RepeatOff Repeat = "off"
	RepeatAll Repeat = "all"
	RepeatOne Repeat = "one"
)

// moveFunc nhận vị trí hiện tại và số mục, trả vị trí kế.
// ok = false nghĩa là không còn bài nào để đi tới.
type moveFunc func(i, n int) (next int, ok bool)

func stay(i, _ int) (int, bool)        { return i, true }
func forward(i, n int) (int, bool)     { return i + 1, i+1 < n }
func backward(i, _ int) (int, bool)    { return i - 1, i > 0 }
func wrapForward(i, n int) (int, bool) { return (i + 1) % n, true }
func wrapBack(i, n int) (int, bool)    { return (i - 1 + n) % n, true }

// repeatRule là Strategy của mỗi kiểu lặp. Bài tự hết khác với người dùng bấm
// "bài sau": lặp một bài chỉ áp dụng cho trường hợp đầu.
type repeatRule struct {
	onEnd, onNext, onPrevious moveFunc
}

var repeatRules = map[Repeat]repeatRule{
	RepeatOff: {onEnd: forward, onNext: forward, onPrevious: backward},
	RepeatAll: {onEnd: wrapForward, onNext: wrapForward, onPrevious: wrapBack},
	RepeatOne: {onEnd: stay, onNext: wrapForward, onPrevious: wrapBack},
}

// arrange là Strategy sắp thứ tự phát từ hàng đợi gốc. Nó luôn trả slice mới.
type arrange func(queue []Item, currentID int) []Item

func inOrder(queue []Item, _ int) []Item { return slices.Clone(queue) }

// shuffled đưa mục hiện tại lên đầu và trộn phần còn lại, nên bật shuffle không
// làm đổi bài đang nghe và mỗi mục chỉ phát một lần mỗi vòng.
func shuffled(rng *rand.Rand) arrange {
	return func(queue []Item, currentID int) []Item {
		order := slices.Clone(queue)
		first := indexOf(order, currentID)
		order[0], order[first] = order[first], order[0]
		rest := order[1:]
		// rand.Shuffle dùng thuật toán Fisher-Yates.
		rng.Shuffle(len(rest), func(i, j int) { rest[i], rest[j] = rest[j], rest[i] })
		return order
	}
}

func indexOf(items []Item, id int) int {
	return slices.IndexFunc(items, func(item Item) bool { return item.ID == id })
}
