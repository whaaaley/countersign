// Package files reads countersign.toml and the files it guards.
package files

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/pelletier/go-toml/v2"
)

// List is the file that names the guarded files, and is always one of them.
const List = "countersign.toml"

// File is what stands at a guarded path: a file's bytes, or the target of a symlink, which is never followed.
type File struct {
	Link bool `json:"link,omitempty"`
	// Exec is whether the file's owner may run it, since Git skips a hook that nobody may.
	Exec bool   `json:"exec,omitempty"`
	Data []byte `json:"data"`
}

func (f File) Equal(other File) bool {
	return f.Link == other.Link && f.Exec == other.Exec && bytes.Equal(f.Data, other.Data)
}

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
	list, err := read(top, List)
	return list.Data, err
}

// walk reads one folder, named with a / at its end, or empty for the project itself. A symlink is read as itself and never followed.
func walk(top *os.Root, folder string, patterns []Pattern, found map[string]File) error {
	listing, err := open(top, cmp.Or(strings.TrimSuffix(folder, "/"), "."), fs.FileMode.IsDir)
	if err != nil {
		return err
	}
	names, err := listing.Readdirnames(-1)
	listing.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		path := folder + name
		info, err := top.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist): // deleted since it was listed
			continue
		case err != nil:
			return err
		case info.IsDir():
			if reaches(path, name == ".git", patterns) {
				err = walk(top, path+"/", patterns, found)
			}
		case !Matched(path, patterns):
		case !utf8.ValidString(path): // the records and ids are JSON, which cannot hold it
			err = fmt.Errorf("%q is not valid UTF-8, so its approval cannot be kept: rename it", path)
		case info.Mode().Type() == fs.ModeSymlink:
			var target string
			target, err = top.Readlink(path)
			// Windows gives a target with backslashes, and one link reads the same on every system.
			found[path] = File{Link: true, Data: []byte(filepath.ToSlash(target))}
		case !info.Mode().IsRegular():
			err = fmt.Errorf("%s is neither a file nor a symlink", path)
		default:
			found[path], err = read(top, path)
		}
		if err != nil {
			return err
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

func read(top *os.Root, path string) (File, error) {
	file, err := open(top, path, fs.FileMode.IsRegular)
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
func open(top *os.Root, path string, kind func(fs.FileMode) bool) (*os.File, error) {
	file, err := top.Open(".")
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
