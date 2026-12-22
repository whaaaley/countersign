package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/whaaaley/countersign/src/guard"
)

// project makes the current folder a project with its own records, and gives a way to run countersign in it.
func project(t *testing.T, files ...string) func(code int, holds string, args ...string) string {
	t.Helper()
	t.Setenv("XDG_STATE_HOME", filepath.Join(t.TempDir(), "state"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	write(t, "countersign.toml", "version = 1\nfiles = ['rules/**']\n")
	for _, file := range files {
		write(t, file, file+"\n")
	}
	return func(code int, holds string, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if got := Run(args, &out, &out); got != code || !strings.Contains(out.String(), holds) {
			t.Errorf("countersign %q exits %d, want %d with %q, and says:\n%s", args, got, code, holds, out.String())
		}
		return out.String()
	}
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

var idForm = regexp.MustCompile(`(?m)^(\S+) ([0-9a-f]{16}) \+\d+ -\d+$`)

// id is the id check prints for the path.
func id(t *testing.T, path string) string {
	t.Helper()
	var out bytes.Buffer
	Run([]string{"check"}, &out, &out)
	for _, m := range idForm.FindAllStringSubmatch(out.String(), -1) {
		if m[1] == path {
			return m[2]
		}
	}
	t.Fatalf("check prints no id for %s:\n%s", path, out.String())
	return ""
}

func TestNothingIsApprovedOnFirstSight(t *testing.T) {
	run := project(t, "rules/a", "rules/b")
	run(1, "countersign.toml "+id(t, "countersign.toml")+" +4 -0\n", "check")
	shown := run(0, "+rules/a\n", "diff")
	for _, want := range []string{"countersign.toml: added\n", "+files = ['rules/**']\n", "rules/b: added\n"} {
		if !strings.Contains(shown, want) {
			t.Errorf("diff does not show %q", want)
		}
	}
	if one := run(0, "rules/b: added\n", "diff", "rules/b"); strings.Contains(one, "rules/a") {
		t.Error("diff of one file shows another")
	}
	old := id(t, "countersign.toml")
	write(t, "rules/a", "sneaked in\n")
	run(2, "no change waits under id "+old, "accept", "--id", old)
	run(0, "accepted countersign.toml", "accept", "--id", id(t, "countersign.toml"))
	run(0, "hint: every guarded file is as approved\n", "check")
	run(0, "hint: nothing waits\n", "diff")
}

// approved is a project whose files are all approved.
func approved(t *testing.T, files ...string) func(code int, holds string, args ...string) string {
	run := project(t, files...)
	run(0, "", "accept", "--id", id(t, "countersign.toml"))
	return run
}

func TestAChangeWaitsUntilItIsAnsweredOrPutBack(t *testing.T) {
	run := approved(t, "rules/a", "rules/b")
	write(t, "rules/a", "looser\n")
	run(1, "rules/a "+id(t, "rules/a")+" +1 -1\nhint: 1 change waits\n", "check")
	run(0, "rules/a "+id(t, "rules/a")+" +1 -1\nrules/a: changed\n@@ -1 +1 @@\n-rules/a\n+looser\n", "diff", "rules/a")
	write(t, "rules/a", "rules/a\n")
	run(0, "", "check")

	write(t, "rules/new", "x")
	if err := os.Remove("rules/b"); err != nil {
		t.Fatal(err)
	}
	run(1, "hint: 2 changes wait\n", "check")
	run(0, "rules/b: deleted\n", "diff")
	run(0, "rules/new: added\n", "diff")
	run(0, "", "accept", "--id", id(t, "rules/new"), "--id", id(t, "rules/b"))
	run(0, "", "check")
	write(t, "rules/b", "rules/b\n")
	run(1, "rules/b ", "check")
}

func TestAnAnswerCoversOnlyWhatItsIDNames(t *testing.T) {
	run := approved(t, "rules/a", "rules/b")
	write(t, "rules/a", "one\n")
	write(t, "rules/b", "one\n")
	a, b := id(t, "rules/a"), id(t, "rules/b")
	write(t, "rules/b", "two\n")
	run(2, "no change waits under id "+b, "accept", "--id", a, "--id", b)
	run(2, "no change waits under id "+b, "reject", "--id", b, "for the older text")
	if got := run(1, "rules/a "+a, "check"); strings.Contains(got, "older text") || !strings.Contains(got, "rules/b ") {
		t.Errorf("after two stale answers check says:\n%s", got)
	}
	run(0, "accepted rules/a "+a+" +1 -1\n", "accept", "--id", a)
	if got := run(1, "rules/b ", "check"); strings.Contains(got, "rules/a") {
		t.Errorf("rules/a waits after its accept:\n%s", got)
	}
}

func TestARejectShowsItsReasonUntilTheFileChanges(t *testing.T) {
	run := approved(t, "rules/a")
	write(t, "rules/a", "looser\n")
	rejected := id(t, "rules/a")
	run(0, "rejected rules/a "+rejected, "reject", "--id", rejected, "keep it\nstrict\x1b[2K")
	run(1, "  rejected: keep it\\nstrict\\x1b[2K\n", "check")
	write(t, "rules/a", "other\n")
	if got := run(1, "rules/a ", "check"); strings.Contains(got, "rejected") {
		t.Errorf("the reason stays on another change:\n%s", got)
	}
	write(t, "rules/a", "looser\n")
	run(1, "rejected: keep it", "check")
	run(0, "", "accept", "--id", rejected)
	run(0, "", "check")
}

func TestTheListGuardsItself(t *testing.T) {
	run := approved(t, "rules/a")
	write(t, "countersign.toml", "version = 1\nfiles = []\n")
	write(t, "rules/a", "looser\n")
	run(1, "rules/a ", "check")
	run(1, "countersign.toml ", "check")
	run(0, "", "accept", "--id", id(t, "countersign.toml"))
	run(0, "", "check")
	run(2, "countersign.toml does not guard rules/a\n", "diff", "rules/a")
	// Back on the list, a file waits again rather than keep its old approval.
	write(t, "rules/a", "rules/a\n")
	write(t, "countersign.toml", "version = 1\nfiles = ['rules/**']\n")
	run(1, "rules/a ", "check")
}

func TestASymlinkIsAChange(t *testing.T) {
	run := approved(t, "rules/a", "other")
	os.Remove("rules/a")
	if err := os.Symlink("../other", "rules/a"); err != nil {
		t.Skip(err)
	}
	run(0, "rules/a: now a symlink to the path below, which is not followed\n@@ -1 +1 @@\n-rules/a\n+../other\n", "diff")
	os.Remove("countersign.toml")
	os.Symlink("other", "countersign.toml")
	run(2, "countersign.toml is not a file of its own", "check")
}

func TestDiffTellsWhatBecameOfASymlink(t *testing.T) {
	run := project(t, "rules/file")
	link := func(target, name string) {
		os.Remove(name)
		if err := os.Symlink(target, name); err != nil {
			t.Skip(err)
		}
	}
	link("x", "rules/link")
	link("x", "rules/moved")
	run(0, "rules/link: added, a symlink to the path below, which is not followed\n@@ -1 +1 @@\n+x\n", "diff")
	run(0, "", "accept", "--id", id(t, "countersign.toml"))
	os.Remove("rules/link")
	write(t, "rules/link", "x")
	link("y", "rules/moved")
	run(0, "rules/link: a file now, no longer a symlink\n", "diff", "rules/link")
	run(1, "rules/link ", "check")
	run(0, "rules/moved: a symlink that leads elsewhere, which is not followed\n@@ -1 +1 @@\n-x\n", "diff")
}

func TestNamesAndTextsCannotMislead(t *testing.T) {
	run := approved(t)
	write(t, "rules/a 0123456789abcdef +0 -0", "\x1b[2Kx\n")
	run(1, `"rules/a 0123456789abcdef +0 -0" `, "check")
	run(0, "+\\x1b[2Kx\n", "diff")
}

func TestRecordsBelongToOneFolderAndOneUser(t *testing.T) {
	run := approved(t, "rules/a")
	state := os.Getenv("XDG_STATE_HOME")
	entries := 0
	err := filepath.WalkDir(state, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		entries++
		info, err := entry.Info()
		if err == nil && info.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
			t.Errorf("%s has mode %v", path, info.Mode())
		}
		if entry.Name() == "log" {
			log, _ := os.ReadFile(path)
			if !regexp.MustCompile(`(?m)^20\d\d-\d\d-\d\dT\S+Z accepted rules/a [0-9a-f]{16}$`).Match(log) {
				t.Errorf("the log says:\n%s", log)
			}
		}
		return err
	})
	if err != nil || entries < 4 {
		t.Fatalf("found %d entries and %v", entries, err)
	}
	copied := t.TempDir()
	if err := os.CopyFS(copied, os.DirFS(".")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(copied)
	run(1, "this project was never approved", "check")
}

func TestDamagedRecordsApproveNothing(t *testing.T) {
	run := approved(t, "rules/a")
	filepath.WalkDir(os.Getenv("XDG_STATE_HOME"), func(path string, entry os.DirEntry, err error) error {
		if err == nil && entry.Name() == "records.json" {
			return os.WriteFile(path, []byte("{"), 0o600)
		}
		return err
	})
	run(2, "records.json cannot be read", "check")
}

func TestAnswersAtOnceAreAllKept(t *testing.T) {
	names := strings.Fields("a b c d e f g h i j")
	run := approved(t)
	for _, name := range names {
		write(t, "rules/"+name, name)
	}
	var group sync.WaitGroup
	for _, name := range names {
		waiting := id(t, "rules/"+name)
		group.Go(func() { run(0, "accepted", "accept", "--id", waiting) })
	}
	group.Wait()
	run(0, "", "check")
}

func TestARequestFollowsEachAnswer(t *testing.T) {
	run := approved(t, "rules/a")
	config, folder := os.Getenv("XDG_CONFIG_HOME"), t.TempDir()
	write(t, filepath.Join(config, "countersign", "config.toml"), "version = 1\nrequests = '"+filepath.ToSlash(folder)+"'\n")
	filed := func() (found string) {
		filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				found += strings.TrimSuffix(entry.Name(), ".toml")
			}
			return err
		})
		return found
	}
	write(t, "rules/a", "looser\n")
	if waiting := id(t, "rules/a"); filed() != waiting {
		t.Errorf("%s waits and %q is filed", waiting, filed())
	}
	run(0, "", "reject", "--id", filed(), "no")
	if filed() != "" {
		t.Errorf("after a reject %q is filed", filed())
	}
	// Taking the file off the list, once accepted, leaves nothing to ask.
	write(t, "countersign.toml", "version = 1\nfiles = []\n")
	run(0, "", "accept", "--id", id(t, "countersign.toml"))
	if filed() != "" {
		t.Errorf("after the list is accepted %q is filed", filed())
	}
	write(t, filepath.Join(config, "countersign", "config.toml"), "version = 2\n")
	run(0, "warning: no request filed for a front end: ", "check")
}

func TestAnAnswerThatCannotBeSavedChangesNothing(t *testing.T) {
	run := approved(t, "rules/a")
	folder := t.TempDir()
	write(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "countersign", "config.toml"), "version = 1\nrequests = '"+filepath.ToSlash(folder)+"'\n")
	write(t, "rules/a", "looser\n")
	waiting := id(t, "rules/a")
	project, err := guard.Open()
	if err != nil {
		t.Fatal(err)
	}
	records := filepath.Join(project.State(), "records.json")
	project.Close()
	if err := os.Chmod(filepath.Dir(records), 0o500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(filepath.Dir(records), 0o700)
	if probe, err := os.Create(filepath.Join(filepath.Dir(records), "probe")); err == nil {
		probe.Close()
		t.Skip("this user or system writes to a folder without the permission")
	}
	run(2, "countersign: ", "accept", "--id", waiting)
	run(2, "countersign: ", "reject", "--id", waiting, "no")
	var all []string
	filepath.WalkDir(folder, func(path string, entry os.DirEntry, err error) error { all = append(all, path); return nil })
	if !strings.Contains(strings.Join(all, " "), waiting) {
		t.Errorf("the request is gone: %v", all)
	}
	if got := run(1, "rules/a "+waiting, "check"); strings.Contains(got, "rejected") {
		t.Errorf("a reject that was never saved shows:\n%s", got)
	}
}

func TestRefusals(t *testing.T) {
	run := project(t)
	for _, args := range [][]string{{}, {"nonsense"}, {"check", "x"}, {"diff", "a", "b"}, {"accept"}, {"accept", "rules/a"}, {"accept", "--id"}, {"accept", "--id", "x", "--id"},
		{"accept", "x", "y"}, {"reject", "--id", "x"}, {"reject", "--id", "x", " "}, {"reject", "x", "y", "z"}, {"--version", "x"}} {
		run(2, "countersign: usage: countersign check", args...)
	}
	write(t, "countersign.toml", "version = 1\nfiles = ['a/', 3]\n")
	run(2, "countersign: countersign.toml: ", "check")
	os.Remove("countersign.toml")
	run(2, "countersign: no countersign.toml in the current folder\nnext: ", "check")
}

func TestHints(t *testing.T) {
	run := project(t)
	run(1, "hint: countersign.toml lists rules/**, which matches no file\n", "check")
}

func TestHelpAndVersion(t *testing.T) {
	run := project(t)
	for _, arg := range []string{"help", "--help"} {
		run(0, "NAME\n    countersign - ", arg)
	}
	for _, arg := range []string{"--version", "-v"} {
		run(0, "countersign (devel)", arg)
	}
}
