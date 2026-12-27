package records

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/whaaaley/countersign/lib/filelock"
)

// readFolders gives the folder the variable names and the user's home, the error telling only of the home.
func readFolders(variable string) (named, home string, homeErr error) {
	home, homeErr = os.UserHomeDir()
	return os.Getenv(variable), home, homeErr
}

func makeFolder(path string) error { return os.MkdirAll(path, 0o700) }

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

// lock waits for this process's turn, and gives the call that ends it.
func lock(path string) (func(), error) { return filelock.Lock(path, os.O_CREATE|os.O_RDWR) }

func size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// logFile is the log, opened for writing alone and made when it is missing.
type logFile struct{ file *os.File }

func openLog(path string) (logFile, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	return logFile{file}, err
}

func (l logFile) size() (int64, error) {
	info, err := l.file.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// write puts the text at an offset, and returns once it is on the disk.
func (l logFile) write(text string, at int64) error {
	_, err := l.file.WriteAt([]byte(text), at)
	return errors.Join(err, l.file.Sync())
}

func (l logFile) close() error { return l.file.Close() }

// Replace writes a file only the user can read, so that a reader finds the old text or the new one, whole.
func Replace(path string, data []byte) error {
	next, err := os.CreateTemp(filepath.Dir(path), ".next-*")
	if err != nil {
		return err
	}
	defer os.Remove(next.Name())
	_, err = next.Write(data)
	if err = errors.Join(err, next.Sync(), next.Close()); err != nil {
		return err
	}
	return filelock.Rename(next.Name(), path)
}
