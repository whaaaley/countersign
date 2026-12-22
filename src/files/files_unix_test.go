//go:build unix

package files

import (
	"path/filepath"
	"syscall"
	"testing"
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
