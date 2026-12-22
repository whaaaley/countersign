//go:build unix

package files

import (
	"fmt"
	"io/fs"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// open opens the entry at the path one name at a time, following no symlink and waiting for no pipe, and refuses any but the kind wanted.
func open(top *os.Root, path string, kind func(fs.FileMode) bool) (*os.File, error) {
	file, err := top.Open(".")
	for name := range strings.SplitSeq(path, "/") {
		if err != nil {
			return nil, err
		}
		above := file
		var fd int
		for {
			fd, err = unix.Openat(int(above.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
			if err != unix.EINTR {
				break
			}
		}
		above.Close()
		if err != nil {
			return nil, &os.PathError{Op: "open", Path: path, Err: err}
		}
		file = os.NewFile(uintptr(fd), path)
	}
	info, err := file.Stat()
	if err == nil && !kind(info.Mode()) {
		err = fmt.Errorf("%s was replaced while it was read", path)
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}
