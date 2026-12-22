//go:build !unix

package files

import (
	"fmt"
	"io/fs"
	"os"
)

// open opens the entry at the path, and refuses it when a symlink or another kind of entry took its place or that of a folder above it.
// It looks after the open, since an open file keeps its identity, while one deleted since a look before can lend it to another.
func open(top *os.Root, path string, kind func(fs.FileMode) bool) (*os.File, error) {
	file, err := top.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	for i := 0; err == nil && i < len(path); i++ {
		var entry fs.FileInfo
		switch {
		case i == len(path)-1:
			entry, err = top.Lstat(path)
			if err == nil && kind(entry.Mode()) && os.SameFile(opened, entry) {
				return file, nil
			}
		case path[i] == '/':
			entry, err = top.Lstat(path[:i])
			if err == nil && entry.IsDir() {
				continue
			}
		default:
			continue
		}
		if err == nil {
			err = fmt.Errorf("%s was replaced while it was read", path)
		}
	}
	file.Close()
	return nil, err
}
