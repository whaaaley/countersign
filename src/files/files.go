// Package files reads countersign.toml and the files it guards.
package files

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// List is the file that names the guarded files, and is always one of them.
const List = "countersign.toml"

// File is what stands at a guarded path: a file's bytes, or the target of a symlink, which is never followed.
type File struct {
	Link bool   `json:"link,omitempty"`
	Data []byte `json:"data"`
}

func (f File) Equal(other File) bool { return f.Link == other.Link && bytes.Equal(f.Data, other.Data) }

type Pattern struct {
	Source string
	base   string // the folder or file every match sits at or under
	form   *regexp.Regexp
}

// Parse reads the text of a countersign.toml.
func Parse(text []byte) ([]Pattern, error) {
	var list struct {
		Version int       `toml:"version"`
		Files   *[]string `toml:"files"`
	}
	decoder := toml.NewDecoder(bytes.NewReader(text)).DisallowUnknownFields()
	if err := decoder.Decode(&list); err != nil {
		var unknown *toml.StrictMissingError
		if errors.As(err, &unknown) {
			return nil, fmt.Errorf("unknown key %s", strings.Join(unknown.Errors[0].Key(), "."))
		}
		return nil, err
	}
	if list.Version != 1 {
		return nil, fmt.Errorf("version is %d, and countersign reads version = 1", list.Version)
	}
	if list.Files == nil {
		return nil, errors.New("files is missing, a list of the paths to guard")
	}
	patterns := []Pattern{}
	for _, source := range *list.Files {
		pattern, err := compile(source)
		if err != nil {
			return nil, err
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

func compile(source string) (Pattern, error) {
	segments := strings.Split(source, "/")
	if strings.HasPrefix(source, "!") || slices.ContainsFunc(segments, func(s string) bool { return s == "" || s == "." || s == ".." }) {
		return Pattern{}, fmt.Errorf("files holds %q, and each entry is a path inside the project such as scripts/check or .github/workflows/**", source)
	}
	form, plain := "", 0
	for i, segment := range segments {
		last := i == len(segments)-1
		if plain == i && !strings.ContainsAny(segment, "*?") {
			plain++
		}
		switch {
		case segment == "**" && last:
			form += ".+"
			continue
		case segment == "**":
			form += "(?:[^/]+/)*"
			continue
		}
		form += strings.NewReplacer(`\*`, "[^/]*", `\?`, "[^/]").Replace(regexp.QuoteMeta(segment))
		if !last {
			form += "/"
		}
	}
	return Pattern{source, strings.Join(segments[:plain], "/"), regexp.MustCompile("(?s)^(?:" + form + ")$")}, nil
}

func (p Pattern) Matches(path string) bool { return p.form.MatchString(path) }

// Matched reports whether the path is the list itself or matches one of the patterns.
func Matched(path string, patterns []Pattern) bool {
	return path == List || slices.ContainsFunc(patterns, func(p Pattern) bool { return p.Matches(path) })
}

// Read reads every file the patterns match, by path with /, and the list.
func Read(root string, patterns []Pattern) (map[string]File, error) {
	found := map[string]File{}
	top, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer top.Close()
	return found, walk(top, "", patterns, found)
}

// ReadList reads countersign.toml, which has to be a file of its own.
func ReadList(root string) ([]byte, error) {
	top, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer top.Close()
	info, err := top.Lstat(List)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("no %s in the current folder", List)
	case err != nil:
		return nil, err
	case !info.Mode().IsRegular():
		return nil, fmt.Errorf("%s is not a file of its own", List)
	}
	return read(top, List)
}

// walk reads one folder, whose path is empty or ends with /. A symlink is read as itself and never followed.
func walk(folder *os.Root, prefix string, patterns []Pattern, found map[string]File) error {
	listing, err := folder.Open(".")
	if err != nil {
		return err
	}
	names, err := listing.Readdirnames(-1)
	listing.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		path := prefix + name
		info, err := folder.Lstat(name)
		switch {
		case errors.Is(err, fs.ErrNotExist): // deleted since it was listed
		case err != nil:
			return err
		case info.IsDir():
			if !reaches(path, name == ".git", patterns) {
				continue
			}
			inner, err := folder.OpenRoot(name)
			if err != nil {
				return err
			}
			err = stands(folder, name, func() (fs.FileInfo, error) { return inner.Stat(".") }, fs.FileMode.IsDir)
			if err == nil {
				err = walk(inner, path+"/", patterns, found)
			}
			inner.Close()
			if err != nil {
				return err
			}
		case !Matched(path, patterns):
		case info.Mode().Type() == fs.ModeSymlink:
			target, err := folder.Readlink(name)
			if err != nil {
				return err
			}
			found[path] = File{Link: true, Data: []byte(target)}
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is neither a file nor a symlink", path)
		default:
			data, err := read(folder, name)
			if err != nil {
				return err
			}
			found[path] = File{Data: data}
		}
	}
	return nil
}

// reaches reports whether a pattern can match below the folder. One named .git counts only when a pattern spells it out.
func reaches(path string, git bool, patterns []Pattern) bool {
	return slices.ContainsFunc(patterns, func(p Pattern) bool {
		return strings.HasPrefix(p.base+"/", path+"/") || !git && (p.base == "" || strings.HasPrefix(path, p.base+"/"))
	})
}

// read reads the file of that name in the folder.
func read(folder *os.Root, name string) ([]byte, error) {
	file, err := folder.OpenFile(name, openFlags, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if err := stands(folder, name, file.Stat, fs.FileMode.IsRegular); err != nil {
		return nil, err
	}
	return io.ReadAll(file)
}

// stands makes sure that what was opened is the entry itself and of the kind wanted, not what a symlink put in its place leads to.
// It looks after the open, since an open file keeps its identity, while one deleted since a look before can lend it to another.
func stands(folder *os.Root, name string, opened func() (fs.FileInfo, error), kind func(fs.FileMode) bool) error {
	handle, err := opened()
	if err != nil {
		return err
	}
	entry, err := folder.Lstat(name)
	if err != nil {
		return err
	}
	if !kind(entry.Mode()) || !os.SameFile(handle, entry) {
		return fmt.Errorf("%s was replaced while it was read", name)
	}
	return nil
}
