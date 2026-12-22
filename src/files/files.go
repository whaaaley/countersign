// Package files reads countersign.toml and the files it guards.
package files

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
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

// Read reads countersign.toml and every file the patterns match, by path with /.
func Read(root string, patterns []Pattern) (map[string]File, error) {
	found := map[string]File{}
	for _, base := range slices.Sorted(maps.Keys(bases(patterns))) {
		if err := walk(root, base, patterns, found); err != nil {
			return nil, err
		}
	}
	return found, nil
}

func bases(patterns []Pattern) map[string]bool {
	found := map[string]bool{List: true}
	for _, p := range patterns {
		found[p.base] = true
	}
	return found
}

func walk(root, base string, patterns []Pattern, found map[string]File) error {
	// A folder on the way that is a symlink leads elsewhere, so nothing under it is the project's.
	for i, c := range base {
		if c == '/' {
			if info, err := os.Lstat(filepath.Join(root, base[:i])); err != nil || !info.IsDir() {
				return missing(err)
			}
		}
	}
	return filepath.WalkDir(filepath.Join(root, base), func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return missing(err)
		}
		relative, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		path := filepath.ToSlash(relative)
		if entry.IsDir() {
			if entry.Name() == ".git" && path != base {
				return filepath.SkipDir
			}
			return nil
		}
		if _, read := found[path]; read || !Matched(path, patterns) {
			return nil
		}
		switch {
		case entry.Type() == fs.ModeSymlink:
			target, err := os.Readlink(name)
			found[path] = File{Link: true, Data: []byte(target)}
			return missing(err)
		case !entry.Type().IsRegular():
			return fmt.Errorf("%s is neither a file nor a symlink", path)
		}
		data, err := os.ReadFile(name)
		if err == nil {
			found[path] = File{Data: data}
		}
		return missing(err)
	})
}

// missing drops the error of a file that is not there, which is a deleted file and no failure.
func missing(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
