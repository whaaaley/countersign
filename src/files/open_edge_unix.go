//go:build unix

package files

import (
	"os"

	"golang.org/x/sys/unix"
)

// openAt opens an entry of the folder, but no symlink, and waits for no pipe.
func openAt(folder *os.File, name string) (*os.File, error) {
	for {
		fd, err := unix.Openat(int(folder.Fd()), name, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
		switch err {
		case nil:
			return os.NewFile(uintptr(fd), name), nil
		case unix.EINTR:
			continue
		}
		return nil, err
	}
}
