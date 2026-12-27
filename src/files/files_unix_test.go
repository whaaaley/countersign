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

func TestReadRefusesAGuardedNameThatIsNotUTF8(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a\xff"), nil, 0o644); err != nil {
		t.Skip("the file system takes no such name:", err)
	}
	if _, err := Read(root, patterns(t, "b*")); err != nil {
		t.Fatalf("a name no pattern matches is refused: %v", err)
	}
	if _, err := Read(root, patterns(t, "a*")); err == nil || err.Error() != `"a\xff" is not valid UTF-8, so its approval cannot be kept: rename it` {
		t.Fatalf("error %v", err)
	}
}

func TestOpenNeitherTakesNorWaitsForAPipe(t *testing.T) {
	root := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(root, "a"), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err := openDisk(root)
	if err != nil {
		t.Fatal(err)
	}
	defer project.close()
	done := make(chan string, 1)
	go func() {
		for path, kind := range map[string]func(fs.FileMode) bool{"a": fs.FileMode.IsRegular, "a/x": fs.FileMode.IsRegular} {
			if _, err := project.open(path, kind); err == nil {
				done <- path + " opens"
			}
		}
		_, err := project.open("a", fs.FileMode.IsDir)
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
