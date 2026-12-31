package fs

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
)

// sample tạo cây: /docs/a.txt (3 byte), /docs/sub/b.txt (5 byte), /empty.
func sample(t *testing.T) *FS {
	t.Helper()
	f := New()
	for _, p := range []string{"/docs/sub", "/empty"} {
		if _, err := f.Mkdir(p); err != nil {
			t.Fatal(err)
		}
	}
	for p, content := range map[string]string{"/docs/a.txt": "abc", "/docs/sub/b.txt": "hello"} {
		if _, err := f.Write(p, content, true); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func TestListAndSize(t *testing.T) {
	f := sample(t)
	root, entries, err := f.List("/")
	if err != nil || root.Size != 8 || root.Path != "/" || len(entries) != 2 {
		t.Fatalf("%+v %+v %v", root, entries, err)
	}
	_, entries, _ = f.List("/docs")
	names := []string{}
	for _, e := range entries {
		names = append(names, e.Path)
	}
	if !slices.Equal(names, []string{"/docs/sub", "/docs/a.txt"}) {
		t.Errorf("thư mục phải đứng trước file: %v", names)
	}
}

func TestErrorsLeaveTreeUntouched(t *testing.T) {
	f := sample(t)
	deep := strings.Repeat("/d", maxDepth-1)
	if _, err := f.Mkdir(deep); err != nil {
		t.Fatal(err)
	}
	before := snapshot(f)
	write := func(p, c string, createOnly bool) error { _, err := f.Write(p, c, createOnly); return err }
	mkdir := func(p string) error { _, err := f.Mkdir(p); return err }
	move := func(from, to string) error { _, err := f.Move(from, to); return err }
	read := func(p string) error { _, _, err := f.Read(p); return err }
	list := func(p string) error { _, _, err := f.List(p); return err }

	for i, c := range []struct{ got, want error }{
		{read("/nope"), ErrNotFound},
		{read("/docs"), ErrIsDir},
		{read("/docs/a.txt/x"), ErrNotDir},
		{list("/docs/a.txt"), ErrNotDir},
		{write("/docs", "x", false), ErrIsDir},
		{write("/", "x", false), ErrIsDir},
		{write("/nope/x", "x", false), ErrNotFound},
		{write("/docs/a.txt", "x", true), ErrExists},
		{write("/big", strings.Repeat("x", maxFile+1), false), ErrTooLarge},
		{mkdir("/"), ErrExists},
		{mkdir("/docs"), ErrExists},
		{mkdir("/docs/a.txt"), ErrExists},
		{mkdir("/docs/a.txt/new/dir"), ErrNotDir},
		{mkdir(deep + "/x/y"), ErrTooDeep},
		{move("/", "/x"), ErrRoot},
		{move("/docs", "/"), ErrExists},
		{move("/nope", "/x"), ErrNotFound},
		{move("/docs", "/docs/sub/docs"), ErrIntoSelf},
		{move("/docs", "/docs"), ErrExists},
		{move("/docs", "/empty"), ErrExists},
		{move("/docs", "/nope/docs"), ErrNotFound},
		{move("/docs", "/empty/../docs/a.txt/x"), ErrIntoSelf},
		{move("/docs", deep+"/docs"), ErrTooDeep},
		{f.Remove("/", true), ErrRoot},
		{f.Remove("/docs", false), ErrNotEmpty},
		{f.Remove("/nope", true), ErrNotFound},
	} {
		if !errors.Is(c.got, c.want) {
			t.Errorf("ca %d: %v, cần %v", i, c.got, c.want)
		}
	}
	if after := snapshot(f); after != before {
		t.Errorf("cây bị đổi dù có lỗi:\n%s\n%s", before, after)
	}
}

func snapshot(f *FS) string {
	var walk func(names []string, n node) string
	walk = func(names []string, n node) string {
		if d, ok := n.(*dir); ok {
			out := []string{}
			for name, c := range d.children {
				out = append(out, walk(append(slices.Clone(names), name), c))
			}
			slices.Sort(out)
			return join(names) + "[" + strings.Join(out, " ") + "]"
		}
		return join(names) + "=" + n.(*file).content
	}
	return walk(nil, f.root)
}

func TestMoveAndRemove(t *testing.T) {
	f := sample(t)
	// "/docs2" chỉ trùng phần đầu của chữ, không nằm trong "/docs".
	if _, err := f.Move("/docs", "/docs2"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Move("/docs2", "/empty/docs"); err != nil {
		t.Fatal(err)
	}
	if _, content, err := f.Read("/empty/docs/sub/b.txt"); err != nil || content != "hello" {
		t.Fatalf("%q %v", content, err)
	}
	if err := f.Remove("/empty", true); err != nil {
		t.Fatal(err)
	}
	if got := snapshot(f); got != "/[]" {
		t.Fatal(got)
	}
}

func TestQuota(t *testing.T) {
	f := New()
	full := strings.Repeat("x", maxFile)
	for i := range maxTotal / maxFile {
		if _, err := f.Write(fmt.Sprintf("/%d", i), full, true); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.Write("/more", "x", true); !errors.Is(err, ErrFull) {
		t.Errorf("đầy: %v", err)
	}
	if _, err := f.Write("/0", full, false); err != nil {
		t.Errorf("ghi đè cùng dung lượng phải được: %v", err)
	}
	if err := f.Remove("/1", false); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write("/more", "x", true); err != nil {
		t.Errorf("xóa xong phải có chỗ: %v", err)
	}

	f = New()
	for i := range maxNodes - 2 {
		if _, err := f.Mkdir(fmt.Sprintf("/%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.Mkdir("/a/b"); !errors.Is(err, ErrFull) || f.root.children["a"] != nil {
		t.Errorf("thiếu chỗ thì không được tạo dở dang: %v", err)
	}
}

// Chạy với -race: di chuyển qua lại cùng lúc không được làm mất hay nhân đôi file.
func TestConcurrentMoves(t *testing.T) {
	f := sample(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			for range 50 {
				f.Move("/docs", "/empty/docs")
				f.Move("/empty/docs", "/docs")
				f.Move("/empty", "/docs/empty")
				f.Move("/docs/empty", "/empty")
				f.List("/")
				f.Write("/docs/a.txt", fmt.Sprintf("%03d", i), false)
			}
		})
	}
	wg.Wait()
	if f.root.count() != 6 || f.root.size() != 8 {
		t.Fatalf("%d node, %d byte: %s", f.root.count(), f.root.size(), snapshot(f))
	}
}
