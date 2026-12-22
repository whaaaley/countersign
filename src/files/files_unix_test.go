//go:build darwin || dragonfly || freebsd || linux || netbsd || openbsd

package files

import (
	"io/fs"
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

func TestOpenNeitherTakesNorWaitsForAPipe(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "a"), 0o644); err != nil {
		t.Fatal(err)
	}
	top, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer top.Close()
	done := make(chan string, 1)
	go func() {
		for path, kind := range map[string]func(fs.FileMode) bool{"a": fs.FileMode.IsRegular, "a/x": fs.FileMode.IsRegular} {
			if _, err := open(top, path, kind); err == nil {
				done <- path + " opens"
			}
		}
		_, err := open(top, "a", fs.FileMode.IsDir)
		if err == nil {
			done <- "a opens as a folder"
		}
		close(done)
	}()
	select {
	case wrong := <-done:
		if wrong != "" {
			t.Error(wrong)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("open waits for a pipe's writer")
	}
}
