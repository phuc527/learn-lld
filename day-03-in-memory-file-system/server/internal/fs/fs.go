// Package fs là hệ thống file nằm hoàn toàn trong bộ nhớ.
package fs

import (
	"cmp"
	"errors"
	"slices"
	"sync"
)

var (
	ErrInvalidPath = errors.New("đường dẫn không hợp lệ")
	ErrTooDeep     = errors.New("đường dẫn có quá nhiều tầng")
	ErrNotFound    = errors.New("không tìm thấy đường dẫn này")
	ErrExists      = errors.New("đã có file hoặc thư mục ở đường dẫn này")
	ErrNotDir      = errors.New("một phần của đường dẫn là file, không phải thư mục")
	ErrIsDir       = errors.New("đây là thư mục, không phải file")
	ErrNotEmpty    = errors.New("thư mục không rỗng")
	ErrIntoSelf    = errors.New("không thể chuyển thư mục vào bên trong chính nó")
	ErrRoot        = errors.New("không thể di chuyển hoặc xóa thư mục gốc")
	ErrTooLarge    = errors.New("file vượt quá 32 KB")
	ErrFull        = errors.New("hệ thống file đã đầy")
)

const (
	maxFile  = 32 << 10
	maxTotal = 1 << 20
	maxNodes = 1000
)

type Kind string

const (
	KindFile Kind = "file"
	KindDir  Kind = "dir"
)

// Entry là thông tin của một mục. Items là số con trực tiếp, bằng 0 với file.
type Entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Kind  Kind   `json:"kind"`
	Size  int    `json:"size"`
	Items int    `json:"items"`
}

// FS là mặt tiền an toàn khi dùng đồng thời. Node không bao giờ lọt ra ngoài.
//
// Mỗi thao tác ghi đều kiểm tra xong hết rồi mới sửa cây,
// nên khi trả lỗi thì cây vẫn nguyên vẹn.
//
// ponytail: dung lượng và số node được đếm lại mỗi lần cần. Đủ nhanh với
// maxNodes; cây lớn hơn thì lưu sẵn tổng ở mỗi dir và cập nhật ngược lên gốc.
type FS struct {
	mu   sync.RWMutex
	root *dir
}

func New() *FS {
	return &FS{root: newDir()}
}

// List trả thông tin của thư mục và các con: thư mục trước, rồi theo tên.
func (f *FS) List(p string) (Entry, []Entry, error) {
	names, err := split(p)
	if err != nil {
		return Entry{}, nil, err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	d, err := f.dirAt(names)
	if err != nil {
		return Entry{}, nil, err
	}
	entries := make([]Entry, 0, len(d.children))
	for name, child := range d.children {
		entries = append(entries, entryOf(append(names[:len(names):len(names)], name), child))
	}
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.Name, b.Name))
	})
	return entryOf(names, d), entries, nil
}

func (f *FS) Read(p string) (Entry, string, error) {
	names, err := split(p)
	if err != nil {
		return Entry{}, "", err
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	n, err := f.lookup(names)
	if err != nil {
		return Entry{}, "", err
	}
	target, ok := n.(*file)
	if !ok {
		return Entry{}, "", ErrIsDir
	}
	return entryOf(names, target), target.content, nil
}

// lookup đi từ gốc xuống theo từng tên. Phải giữ khóa khi gọi.
func (f *FS) lookup(names []string) (node, error) {
	var current node = f.root
	for _, name := range names {
		d, ok := current.(*dir)
		if !ok {
			return nil, ErrNotDir
		}
		if current, ok = d.children[name]; !ok {
			return nil, ErrNotFound
		}
	}
	return current, nil
}

func (f *FS) dirAt(names []string) (*dir, error) {
	n, err := f.lookup(names)
	if err != nil {
		return nil, err
	}
	d, ok := n.(*dir)
	if !ok {
		return nil, ErrNotDir
	}
	return d, nil
}

// parentOf trả thư mục cha và tên của mục. names phải khác gốc.
func (f *FS) parentOf(names []string) (*dir, string, error) {
	last := len(names) - 1
	d, err := f.dirAt(names[:last])
	return d, names[last], err
}

func entryOf(names []string, n node) Entry {
	e := Entry{Path: join(names), Kind: KindFile, Size: n.size()}
	if len(names) > 0 {
		e.Name = names[len(names)-1]
	}
	if d, ok := n.(*dir); ok {
		e.Kind = KindDir
		e.Items = len(d.children)
	}
	return e
}
