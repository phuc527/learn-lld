package fs

import "slices"

// Write tạo file hoặc ghi đè nội dung. Thư mục cha phải có sẵn.
// createOnly báo ErrExists thay vì ghi đè.
func (f *FS) Write(p, content string, createOnly bool) (Entry, error) {
	names, err := split(p)
	if err != nil {
		return Entry{}, err
	}
	if len(names) == 0 {
		return Entry{}, ErrIsDir
	}
	if len(content) > maxFile {
		return Entry{}, ErrTooLarge
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	parent, name, err := f.parentOf(names)
	if err != nil {
		return Entry{}, err
	}

	oldSize := 0
	existing, exists := parent.children[name]
	switch {
	case exists && createOnly:
		return Entry{}, ErrExists
	case exists:
		if _, ok := existing.(*file); !ok {
			return Entry{}, ErrIsDir
		}
		oldSize = existing.size()
	case f.root.count() >= maxNodes:
		return Entry{}, ErrFull
	}
	if f.root.size()-oldSize+len(content) > maxTotal {
		return Entry{}, ErrFull
	}
	created := &file{content: content}
	parent.children[name] = created
	return entryOf(names, created), nil
}

// Mkdir tạo thư mục cùng mọi thư mục cha còn thiếu.
func (f *FS) Mkdir(p string) (Entry, error) {
	names, err := split(p)
	if err != nil {
		return Entry{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	// Đi xuống hết phần đã có, chưa tạo gì.
	current, depth := f.root, 0
	for ; depth < len(names); depth++ {
		child, ok := current.children[names[depth]]
		if !ok {
			break
		}
		d, ok := child.(*dir)
		if !ok {
			if depth == len(names)-1 {
				return Entry{}, ErrExists
			}
			return Entry{}, ErrNotDir
		}
		current = d
	}
	missing := names[depth:]
	if len(missing) == 0 {
		return Entry{}, ErrExists
	}
	if f.root.count()+len(missing) > maxNodes {
		return Entry{}, ErrFull
	}
	for _, name := range missing {
		d := newDir()
		current.children[name] = d
		current = d
	}
	return entryOf(names, current), nil
}

// Move di chuyển hoặc đổi tên. Đích là đường dẫn mới đầy đủ và phải chưa tồn tại.
func (f *FS) Move(from, to string) (Entry, error) {
	src, err := split(from)
	if err != nil {
		return Entry{}, err
	}
	dst, err := split(to)
	if err != nil {
		return Entry{}, err
	}
	if len(src) == 0 {
		return Entry{}, ErrRoot
	}
	if len(dst) == 0 {
		return Entry{}, ErrExists
	}
	f.mu.Lock()
	defer f.mu.Unlock()

	srcParent, srcName, err := f.parentOf(src)
	if err != nil {
		return Entry{}, err
	}
	moving, ok := srcParent.children[srcName]
	if !ok {
		return Entry{}, ErrNotFound
	}
	// Đưa thư mục vào con của nó sẽ cắt cả nhánh khỏi gốc và tạo vòng lặp.
	_, isDir := moving.(*dir)
	if isDir && len(dst) > len(src) && slices.Equal(dst[:len(src)], src) {
		return Entry{}, ErrIntoSelf
	}
	dstParent, dstName, err := f.parentOf(dst)
	if err != nil {
		return Entry{}, err
	}
	if _, exists := dstParent.children[dstName]; exists {
		return Entry{}, ErrExists
	}
	// Đích hợp lệ nhưng phần nằm sâu nhất của nhánh có thể vượt giới hạn.
	if len(dst)-1+moving.height() > maxDepth {
		return Entry{}, ErrTooDeep
	}

	delete(srcParent.children, srcName)
	dstParent.children[dstName] = moving
	return entryOf(dst, moving), nil
}

// Remove xóa một mục. Thư mục có nội dung chỉ bị xóa khi recursive là true.
func (f *FS) Remove(p string, recursive bool) error {
	names, err := split(p)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		return ErrRoot
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	parent, name, err := f.parentOf(names)
	if err != nil {
		return err
	}
	target, ok := parent.children[name]
	if !ok {
		return ErrNotFound
	}
	if d, ok := target.(*dir); ok && len(d.children) > 0 && !recursive {
		return ErrNotEmpty
	}
	delete(parent.children, name)
	return nil
}
