package records

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows reports this when another process holds a file open and does not share it.
const sharingViolation = syscall.Errno(32)

// lock waits for this process's turn and returns what ends it. The system ends it too when a process dies.
func lock(path string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	for {
		handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err == nil {
			return func() { syscall.CloseHandle(handle) }, nil
		}
		if !errors.Is(err, sharingViolation) {
			return nil, &os.PathError{Op: "lock", Path: path, Err: err}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
