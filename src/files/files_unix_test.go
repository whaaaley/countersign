//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package files

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestReadRefusesAPipe(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(root, patterns(t, "*")); err == nil || err.Error() != "pipe is neither a file nor a symlink" {
		t.Fatalf("error %v", err)
	}
}

func TestReadNeitherTakesNorWaitsForAPipe(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "a"), 0o644); err != nil {
		t.Fatal(err)
	}
	folder, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer folder.Close()
	done := make(chan error, 1)
	go func() {
		_, err := read(folder, "a")
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("read a pipe")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("read waits for a pipe's writer")
	}
}
