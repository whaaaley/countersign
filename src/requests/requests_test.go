package requests

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"

	"github.com/whaaaley/countersign/src/files"
	"github.com/whaaaley/countersign/src/guard"
	"github.com/whaaaley/countersign/src/records"
)

const project = "/work/p"

// state is the project's state folder, new for each setup.
var state string

// setup makes the user's config hold the text, and gives the folder the project's requests go in when it names $BASE.
func setup(t *testing.T, config string) string {
	t.Helper()
	base, folder := filepath.Join(t.TempDir(), "requests"), t.TempDir()
	state = t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", folder)
	write(t, filepath.Join(folder, "countersign", "config.toml"), strings.ReplaceAll(config, "$BASE", filepath.ToSlash(base)))
	return filepath.Join(base, records.Under(project), "countersign")
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func change(id string) guard.Change {
	part := guard.Part{Path: "rules/a", Old: &files.File{Data: []byte("strict\n")}, New: &files.File{Data: []byte("loose\x1b[2K\n")}}
	return guard.Change{Path: "rules/a", ID: id, Parts: []guard.Part{part}, Gained: 1, Lost: 1}
}

func file(t *testing.T, waiting ...guard.Change) {
	t.Helper()
	if err := File(project, state, waiting); err != nil {
		t.Fatal(err)
	}
}

func filed(t *testing.T, folder string) string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return strings.Join(names, " ")
}

const (
	good = "version = 1\nrequests = '$BASE'\n"
	a    = "aaaaaaaaaaaaaaaa"
	b    = "bbbbbbbbbbbbbbbb"
)

func TestARequestHoldsWhatAFrontEndShows(t *testing.T) {
	folder := setup(t, good)
	first := change(b)
	first.First, first.Path = true, files.List
	file(t, change(a), first)
	for id, want := range map[string]request{
		a: {"countersign", project, "changed", "rules/a changed", "+1 -1\nrules/a: changed\n@@ -1 +1 @@\n-strict\n+loose\\x1b[2K\n"},
		b: {"countersign", project, "unapproved", "countersign.toml and every file it lists were never approved", "+1 -1\nrules/a: changed\n@@ -1 +1 @@\n-strict\n+loose\\x1b[2K\n"},
	} {
		path := filepath.Join(folder, id+".toml")
		data, err := os.ReadFile(path)
		var got request
		if err != nil || toml.Unmarshal(data, &got) != nil || got != want {
			t.Errorf("%s holds %v and\n%s", id, err, data)
		}
		if info, err := os.Stat(path); err != nil || os.PathSeparator == '/' && info.Mode().Perm() != 0o600 {
			t.Errorf("%s: %v, %v", id, info, err)
		}
	}
}

func TestOnlyWhatWaitsOnAnAnswerIsFiled(t *testing.T) {
	folder := setup(t, good)
	file(t, change(a))
	write(t, filepath.Join(folder, "notes.toml"), "not countersign's")
	file(t, change(b))
	if got := filed(t, folder); got != b+".toml notes.toml" {
		t.Errorf("after a newer change the folder holds %s", got)
	}
	rejected := change(b)
	rejected.Rejected = "keep it"
	file(t, rejected)
	if got := filed(t, folder); got != "notes.toml" {
		t.Errorf("after a reject the folder holds %s", got)
	}
	file(t, change(a))
	file(t)
	if got := filed(t, folder); got != "notes.toml" {
		t.Errorf("with nothing waiting the folder holds %s", got)
	}
}

func TestNothingIsFiledUnlessTheUserNamesAFolder(t *testing.T) {
	folder := setup(t, "version = 1\n")
	file(t, change(a))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	file(t, change(a))
	if _, err := os.Stat(folder); err == nil {
		t.Error("made a folder nobody named")
	}
}

func TestNoRequestStaysInAFolderTheUserLeft(t *testing.T) {
	old := setup(t, good)
	kept := state
	file(t, change(a))
	next := setup(t, good)
	state = kept
	file(t, change(a))
	if left, now := filed(t, old), filed(t, next); left != "" || now != a+".toml" {
		t.Errorf("the old folder holds %q and the new one %q", left, now)
	}
	setup(t, "version = 1\n")
	state = kept
	file(t, change(a))
	if left := filed(t, next); left != "" {
		t.Errorf("with no folder set the last one holds %q", left)
	}
}

func TestTheFolderMayStartAtHome(t *testing.T) {
	setup(t, "version = 1\nrequests = '~/asks'\n")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	file(t, change(a))
	if got := filed(t, filepath.Join(home, "asks", "work", "p", "countersign")); got != a+".toml" {
		t.Errorf("the folder holds %s", got)
	}
}

func TestABadConfigIsNamed(t *testing.T) {
	for text, want := range map[string]string{
		"requests = '/x'":                "version is 0",
		"version = 1\nrequests = 'here'": `requests is "here", and has to start with / or ~/`,
		"version = 1\nrequest = '/x'":    "strict mode",
		"version = 1\nrequests = ":       "config.toml: ",
	} {
		setup(t, text)
		if err := File(project, state, nil); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q gives %v, want %q", text, err, want)
		}
	}
}

// hold keeps a file open for a moment, as a reader would. Windows lets nobody replace or remove it until then.
func hold(t *testing.T, path string) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(50*time.Millisecond, func() { file.Close() })
}

func TestFilingWaitsOutAReader(t *testing.T) {
	folder := setup(t, good)
	replaced := change(a)
	file(t, replaced)
	replaced.Gained = 2
	hold(t, filepath.Join(folder, a+".toml"))
	file(t, replaced)
	hold(t, filepath.Join(folder, a+".toml"))
	file(t)
	if got := filed(t, folder); got != "" {
		t.Errorf("the folder still holds %s", got)
	}
}

// A change that waits with no request to show it would never be answered.
func TestWhatKeepsARequestFromBeingFiledIsTold(t *testing.T) {
	mkdir := func(path string) error { return os.MkdirAll(path, 0o700) }
	place := func(path string) error { return errors.Join(mkdir(filepath.Dir(path)), os.WriteFile(path, nil, 0o600)) }
	for name, c := range map[string]struct {
		config string
		block  func(folder string) error
	}{
		"a folder in place of the config":         {good, func(string) error { path := configPath(); return errors.Join(os.Remove(path), mkdir(path)) }},
		"a folder in place of the marker":         {good, func(string) error { return mkdir(filepath.Join(state, "requests")) }},
		"a file in place of the requests' folder": {good, place},
		"a request left behind that cannot be removed": {good, func(string) error {
			left := filepath.Join(state, "left")
			return errors.Join(mkdir(filepath.Join(left, "0123456789abcdef.toml", "held")), os.WriteFile(filepath.Join(state, "requests"), []byte(left), 0o600))
		}},
		"no home for ~": {"version = 1\nrequests = '~/asks'\n", func(string) error {
			return errors.Join(os.Unsetenv("HOME"), os.Unsetenv("USERPROFILE"))
		}},
	} {
		t.Run(name, func(t *testing.T) {
			// Setenv puts each variable back when the test ends, one the test unsets too.
			t.Setenv("HOME", t.TempDir())
			t.Setenv("USERPROFILE", os.Getenv("HOME"))
			if err := c.block(setup(t, c.config)); err != nil {
				t.Fatal(err)
			}
			if err := File(project, state, []guard.Change{change(a)}); err == nil {
				t.Error("filed nothing and said nothing")
			}
		})
	}
}

func configPath() string {
	return filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "countersign", "config.toml")
}
