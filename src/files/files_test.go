package files

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func patterns(t *testing.T, sources ...string) []Pattern {
	t.Helper()
	var all []Pattern
	for _, source := range sources {
		pattern, err := compile(source)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, pattern)
	}
	return all
}

func write(t *testing.T, root string, paths ...string) {
	t.Helper()
	for _, path := range paths {
		name := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(path), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMatches(t *testing.T) {
	for _, c := range []struct {
		pattern   string
		hits, not []string
	}{
		{"scripts/check", []string{"scripts/check"}, []string{"scripts/check2", "a/scripts/check", "scripts"}},
		{".rules/**", []string{".rules/a", ".rules/a/b"}, []string{".rules", "xrules/a", "a/.rules/b"}},
		{"**/*.toml", []string{"a.toml", "a/b/c.toml"}, []string{"a.tom", "atoml"}},
		{"a/**/b", []string{"a/b", "a/x/b", "a/x/y/b"}, []string{"ab", "a/xb"}},
		{"*/b?", []string{"a/bc"}, []string{"a/b", "a/b/", "x/a/bc"}},
		{"a[b]{c}", []string{"a[b]{c}"}, []string{"abc"}},
		{"*", []string{"a\nb"}, []string{"a/b"}},
	} {
		pattern := patterns(t, c.pattern)[0]
		for _, path := range c.hits {
			if !pattern.Matches(path) {
				t.Errorf("%s does not match %q", c.pattern, path)
			}
		}
		for _, path := range c.not {
			if pattern.Matches(path) {
				t.Errorf("%s matches %q", c.pattern, path)
			}
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for text, want := range map[string]string{
		"files = []":                                 "version is 0",
		"version = 2\nfiles = []":                    "version is 2",
		"version = 1":                                "files is missing",
		"version = 1\nfile = []":                     "unknown key file",
		"version = 1\nfiles = [1]":                   "",
		"version = 1\nfiles = [":                     "",
		"version = 1\nfiles = ['']":                  `files holds ""`,
		"version = 1\nfiles = ['../x']":              `files holds "../x"`,
		"version = 1\nfiles = ['/etc/passwd']":       `files holds "/etc/passwd"`,
		"version = 1\nfiles = ['scripts/']":          `files holds "scripts/"`,
		"version = 1\nfiles = ['./a']":               `files holds "./a"`,
		"version = 1\nfiles = ['a', '!scripts/low']": `files holds "!scripts/low"`,
	} {
		if _, err := Parse([]byte(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error %v, want one holding %q", text, err, want)
		}
	}
	if all, err := Parse([]byte("version = 1\nfiles = ['a', 'b/**']")); err != nil || len(all) != 2 {
		t.Errorf("a good list gives %v and %v", all, err)
	}
}

func TestReadTakesOnlyWhatThePatternsMatch(t *testing.T) {
	root := t.TempDir()
	write(t, root, List, "a/b/c", "a/d", "e", ".git/hooks/x", "sub/.git/y", "sub/z")
	for _, c := range []struct{ patterns, want []string }{
		{nil, []string{List}},
		{[]string{"a/**"}, []string{"a/b/c", "a/d", List}},
		{[]string{"a/d", "gone", "gone/deeper", "e/under"}, []string{"a/d", List}},
		{[]string{"**"}, []string{"a/b/c", "a/d", List, "e", "sub/z"}},
		{[]string{".git/hooks/*"}, []string{".git/hooks/x", List}},
	} {
		found, err := Read(root, patterns(t, c.patterns...))
		if got := slices.Sorted(maps.Keys(found)); err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%v reads %v and %v, want %v", c.patterns, got, err, c.want)
		}
	}
}

func TestReadNeverFollowsASymlink(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	write(t, outside, "check", "deep/check")
	write(t, root, List)
	for link, target := range map[string]string{"link": filepath.Join(outside, "check"), "scripts": outside, "gone": "nowhere"} {
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Skip(err)
		}
	}
	found, err := Read(root, patterns(t, "link", "gone", "scripts/check", "scripts/deep/**", "scripts"))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := slices.Sorted(maps.Keys(found)), []string{List, "gone", "link", "scripts"}; !slices.Equal(got, want) {
		t.Fatalf("read %v, want %v", got, want)
	}
	if f := found["link"]; !f.Link || string(f.Data) != filepath.ToSlash(filepath.Join(outside, "check")) {
		t.Errorf("link reads as %v %q", f.Link, f.Data)
	}
	if (File{Link: true, Data: []byte("x")}).Equal(File{Data: []byte("x")}) {
		t.Error("a symlink equals a file that holds its target")
	}
}

func TestOpenTakesNothingASymlinkLeadsTo(t *testing.T) {
	root := t.TempDir()
	write(t, root, "other", "folder/x")
	project, err := openDisk(root)
	if err != nil {
		t.Fatal(err)
	}
	defer project.close()
	for link, target := range map[string]string{"a": "other", "b": "folder"} {
		if err := os.Symlink(target, filepath.Join(root, link)); err != nil {
			t.Skip(err)
		}
	}
	// As when a link takes the place of an entry, or of a folder above it, between the look at it and the open.
	for path, kind := range map[string]func(fs.FileMode) bool{"a": fs.FileMode.IsRegular, "b/x": fs.FileMode.IsRegular, "b": fs.FileMode.IsDir, "folder": fs.FileMode.IsRegular} {
		if file, err := project.open(path, kind); err == nil {
			file.Close()
			t.Errorf("%s opens", path)
		}
	}
	for path, kind := range map[string]func(fs.FileMode) bool{"other": fs.FileMode.IsRegular, "folder/x": fs.FileMode.IsRegular, "folder": fs.FileMode.IsDir, ".": fs.FileMode.IsDir} {
		file, err := project.open(path, kind)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		file.Close()
	}
}
