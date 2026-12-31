package workspace

// Reply là kết quả của một lệnh. Result có nghĩa khác nhau tùy lệnh: ID, giá trị,
// vị trí hoặc số phần tử.
type Reply struct {
	Result int   `json:"result"`
	Calls  int   `json:"calls"` // Số lần gọi hàm của riêng lệnh này.
	State  State `json:"state"`
}

// State là những gì giao diện cần để vẽ.
type State struct {
	Arrays     []ArrayView `json:"arrays"`
	Calls      int         `json:"calls"`      // Tổng số lần gọi hàm từ đầu.
	EagerCalls int         `json:"eagerCalls"` // Số lần phải gọi nếu map tính ngay.
}

// ArrayView là một array. Cells có nil ở những phần tử chưa tính.
type ArrayView struct {
	ID       int    `json:"id"`
	ParentID int    `json:"parentId"` // 0 với array nguồn.
	Depth    int    `json:"depth"`
	Op       string `json:"op"` // Rỗng với array nguồn.
	K        int    `json:"k"`
	Cells    []*int `json:"cells"`
}

// State chụp lại mọi array mà không tính thêm phần tử nào.
func (w *Workspace) State() State {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.state()
}

func (w *Workspace) state() State {
	s := State{Calls: w.calls}
	for _, n := range w.nodes {
		view := ArrayView{
			ID: n.id, ParentID: n.parentID, Depth: n.depth, Op: n.op, K: n.k,
			Cells: make([]*int, n.array.Len()),
		}
		for i := range view.Cells {
			if v, ok := n.array.Peek(i); ok {
				view.Cells[i] = &v
			}
		}
		s.Arrays = append(s.Arrays, view)
		if n.depth > 0 {
			s.EagerCalls += n.array.Len()
		}
	}
	return s
}
