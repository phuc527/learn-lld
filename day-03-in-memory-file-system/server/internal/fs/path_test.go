package fs

import (
	"errors"
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	for in, want := range map[string]string{
		"/": "/", "//a//b/": "/a/b", "/a/./b/../c": "/a/c", "/../../x": "/x", "/tài liệu": "/tài liệu",
	} {
		names, err := split(in)
		if err != nil || join(names) != want {
			t.Errorf("%q: %q, %v; cần %q", in, join(names), err, want)
		}
	}
	for _, in := range []string{
		"", "a/b", "/ /x", "/a ", "/a\n", "/\xff", "/" + strings.Repeat("a", maxName+1),
	} {
		if _, err := split(in); !errors.Is(err, ErrInvalidPath) {
			t.Errorf("%q: %v", in, err)
		}
	}
}
