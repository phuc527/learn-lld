package fs

// node là một mục trong cây: file hoặc thư mục (mẫu Composite).
// Nhờ interface này, code tính toán trên cây không cần biết đang cầm loại nào.
type node interface {
	size() int   // tổng số byte nội dung
	count() int  // số node trong cây con, tính cả chính nó
	height() int // số tầng của cây con, tính cả chính nó
}

type file struct {
	content string
}

func (f *file) size() int   { return len(f.content) }
func (f *file) count() int  { return 1 }
func (f *file) height() int { return 1 }

// dir không lưu tên hay cha của mình: tên là khóa trong map của cha,
// nên đổi tên và di chuyển chỉ là sửa hai map.
type dir struct {
	children map[string]node
}

func newDir() *dir {
	return &dir{children: map[string]node{}}
}

func (d *dir) size() int {
	total := 0
	for _, c := range d.children {
		total += c.size()
	}
	return total
}

func (d *dir) count() int {
	total := 1
	for _, c := range d.children {
		total += c.count()
	}
	return total
}

func (d *dir) height() int {
	tallest := 0
	for _, c := range d.children {
		tallest = max(tallest, c.height())
	}
	return tallest + 1
}
