package requests

import (
	"os"

	"github.com/whaaaley/countersign/lib/filelock"
)

func readHome() (string, error) { return os.UserHomeDir() }

func readFile(path string) ([]byte, error) { return os.ReadFile(path) }

func makeFolder(path string) error { return os.MkdirAll(path, 0o700) }

func names(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	found := make([]string, 0, len(entries))
	for _, entry := range entries {
		found = append(found, entry.Name())
	}
	return found, err
}

// remove waits a moment for a front end that may be reading the file.
func remove(path string) error {
	return filelock.WhenFree(func() error { return os.Remove(path) })
}
