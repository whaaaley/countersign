package files

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
)

// disk is the project's folder, and reaches nothing outside it.
type disk struct{ top *os.Root }

func openDisk(root string) (disk, error) {
	top, err := os.OpenRoot(root)
	return disk{top}, err
}

func (d disk) close() { d.top.Close() }

// mode is what stands at the path, and a symlink is read as itself.
func (d disk) mode(path string) (fs.FileMode, error) {
	info, err := d.top.Lstat(path)
	if err != nil {
		return 0, err
	}
	return info.Mode(), nil
}

func (d disk) target(path string) (string, error) { return d.top.Readlink(path) }

func (d disk) names(folder string) ([]string, error) {
	listing, err := d.open(folder, fs.FileMode.IsDir)
	if err != nil {
		return nil, err
	}
	defer listing.Close()
	return listing.Readdirnames(-1)
}

func (d disk) read(path string) (File, error) {
	file, err := d.open(path, fs.FileMode.IsRegular)
	if err != nil {
		return File{}, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return File{}, err
	}
	data, err := io.ReadAll(file)
	return File{Exec: info.Mode()&0o100 != 0, Data: data}, err
}

// open opens the entry at the path one name at a time, following no symlink, and refuses any but the kind wanted.
func (d disk) open(path string, kind func(fs.FileMode) bool) (*os.File, error) {
	file, err := d.top.Open(".")
	if path != "." {
		for name := range strings.SplitSeq(path, "/") {
			if err != nil {
				break
			}
			above := file
			file, err = openAt(above, name)
			above.Close()
		}
	}
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: path, Err: err}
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
