package guard

import (
	"os"
	"path/filepath"
	"time"
)

// currentFolder is the folder the program runs in, with every symlink resolved.
func currentFolder() (string, error) {
	folder, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(folder)
}

func now() time.Time { return time.Now() }
