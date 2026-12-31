// Package workspace giữ các lazy array mà giao diện đang hiển thị, và đếm số lần
// các hàm biến đổi được gọi.
package workspace

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"lazylab/internal/lazy"
)

const (
	maxItems = 12
	maxValue = 100 // Nhỏ, để sau 6 phép nhân vẫn là số nguyên an toàn trong JS.
	maxMaps  = 6
)

var (
	ErrNoArray = errors.New("Không còn array này. Có thể tab khác đã làm lại từ đầu.")
	ErrIndex   = errors.New("Vị trí nằm ngoài array.")
	ErrOp      = errors.New("Phép biến đổi phải là add, mul hoặc mod.")
	ErrFull    = fmt.Errorf("Đã có đủ %d phép map. Muốn thử tiếp, hãy đổi nguồn và bỏ mọi map.", maxMaps)
	ErrSource  = fmt.Errorf("Cần từ 1 đến %d số, mỗi số từ -%d đến %d.", maxItems, maxValue, maxValue)
)

// node là một array trong cây: array nguồn, hoặc kết quả map từ array cha.
type node struct {
	id, parentID, depth int
	op                  string
	k                   int
	array               *lazy.Array[int]
}

// Workspace là vùng làm việc dùng chung cho mọi tab.
//
// lazy.Array tự nó đã dùng được từ nhiều goroutine. Khóa ở đây bảo vệ danh sách
// nodes, và để mỗi lệnh đếm đúng số lần gọi hàm của riêng nó.
type Workspace struct {
	mu     sync.Mutex
	nodes  []*node // Array con luôn đứng dưới array cha, trước array ngang hàng kế tiếp.
	lastID int     // Không quay về 0 khi làm lại, để ID cũ không trỏ nhầm.
	calls  int
}

// New tạo Workspace có sẵn vài array, để giao diện không trống khi mở lần đầu.
func New() (*Workspace, error) {
	w := &Workspace{}
	source, err := w.Reset([]int{3, 1, 4, 1, 5, 9, 2, 6})
	if err != nil {
		return nil, err
	}
	doubled, err := w.Map(source.Result, "mul", 2)
	if err != nil {
		return nil, err
	}
	_, err = w.Map(doubled.Result, "add", 1)
	return w, err
}

// Reset bỏ mọi array và bắt đầu lại từ items. Result là ID của array nguồn.
func (w *Workspace) Reset(items []int) (Reply, error) {
	tooBig := func(v int) bool { return v < -maxValue || v > maxValue }
	if len(items) < 1 || len(items) > maxItems || slices.ContainsFunc(items, tooBig) {
		return Reply{}, ErrSource
	}
	return w.do(func() (int, error) {
		w.lastID++
		w.nodes = []*node{{id: w.lastID, array: lazy.From(items)}}
		w.calls = 0
		return w.lastID, nil
	})
}

// Map tạo array mới từ array parentID. Result là ID của array mới.
func (w *Workspace) Map(parentID int, op string, k int) (Reply, error) {
	f, err := transform(op, k)
	if err != nil {
		return Reply{}, err
	}
	return w.do(func() (int, error) {
		at, err := w.find(parentID)
		if err != nil {
			return 0, err
		}
		if len(w.nodes) > maxMaps { // Array nguồn không tính vào giới hạn.
			return 0, ErrFull
		}
		parent := w.nodes[at]
		w.lastID++
		child := &node{
			id: w.lastID, parentID: parentID, depth: parent.depth + 1, op: op, k: k,
			array: parent.array.Map(func(v int) int {
				w.calls++ // Chỉ chạy bên trong do, nên đã có khóa.
				return f(v)
			}),
		}
		// Chèn sau mọi con cháu hiện có của parent.
		at++
		for at < len(w.nodes) && w.nodes[at].depth > parent.depth {
			at++
		}
		w.nodes = slices.Insert(w.nodes, at, child)
		return child.id, nil
	})
}

// At đọc một phần tử. Result là giá trị của nó.
func (w *Workspace) At(id, index int) (Reply, error) {
	return w.read(id, func(a *lazy.Array[int]) (int, error) {
		if index < 0 || index >= a.Len() {
			return 0, ErrIndex
		}
		return a.At(index), nil
	})
}

// IndexOf tìm value. Result là vị trí đầu tiên, hoặc -1.
func (w *Workspace) IndexOf(id, value int) (Reply, error) {
	return w.read(id, func(a *lazy.Array[int]) (int, error) {
		return a.IndexFunc(func(v int) bool { return v == value }), nil
	})
}

// Values tính hết một array. Result là số phần tử.
func (w *Workspace) Values(id int) (Reply, error) {
	return w.read(id, func(a *lazy.Array[int]) (int, error) {
		return len(a.Values()), nil
	})
}

func (w *Workspace) read(id int, fn func(*lazy.Array[int]) (int, error)) (Reply, error) {
	return w.do(func() (int, error) {
		at, err := w.find(id)
		if err != nil {
			return 0, err
		}
		return fn(w.nodes[at].array)
	})
}

// do chạy một lệnh khi đang giữ khóa, và đếm số lần gọi hàm của riêng lệnh đó.
func (w *Workspace) do(fn func() (int, error)) (Reply, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	before := w.calls
	result, err := fn()
	if err != nil {
		return Reply{}, err
	}
	// Reset đưa bộ đếm về 0, nên hiệu có thể âm.
	return Reply{Result: result, Calls: max(0, w.calls-before), State: w.state()}, nil
}

func (w *Workspace) find(id int) (int, error) {
	at := slices.IndexFunc(w.nodes, func(n *node) bool { return n.id == id })
	if at < 0 {
		return 0, ErrNoArray
	}
	return at, nil
}
