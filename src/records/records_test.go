package records

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/whaaaley/countersign/src/files"
)

func open(t *testing.T, project string) *Records {
	t.Helper()
	r, err := Open(project)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func save(t *testing.T, r *Records, decision string) {
	t.Helper()
	r.Approved = map[string]files.File{"a": {Data: []byte(decision)}}
	if err := r.Save(time.Unix(0, 0), []string{decision}); err != nil {
		t.Fatal(err)
	}
	r.Close()
}

func TestProjectsShareNoRecords(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	base := t.TempDir()
	save(t, open(t, filepath.Join(base, "ab")), "x")
	for _, name := range []string{"a:b", "ab/c", "Ab2"} {
		if os.PathSeparator == '\\' && strings.Contains(name, ":") {
			continue
		}
		r := open(t, filepath.Join(base, name))
		if r.Approved != nil {
			t.Errorf("%s starts with the approvals of ab", name)
		}
		r.Close()
	}
}

// A project may sit in a folder of another, under a name the outer one's records use.
func TestAProjectInsideAnotherKeepsItsOwnRecords(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	outer := filepath.Join(t.TempDir(), "p")
	projects := []string{outer}
	for _, name := range []string{"records.json", "log", "lock", "requests", "log~", "LOCK2", "a"} {
		projects = append(projects, filepath.Join(outer, name), filepath.Join(outer, name, "log"))
	}
	for _, project := range projects {
		save(t, open(t, project), project)
	}
	for _, project := range projects {
		r := open(t, project)
		if got := string(r.Approved["a"].Data); got != project {
			t.Errorf("%s holds the approval of %q", project, got)
		}
		r.Close()
	}
}

func TestACrashBeforeTheLogIsFinishedByTheNextOpen(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := filepath.Join(t.TempDir(), "p")
	save(t, open(t, project), "first")
	r := open(t, project)
	log := r.logPath()
	before, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	save(t, r, "second")
	whole, err := os.ReadFile(log)
	if err != nil || strings.Count(string(whole), "\n") != 2 {
		t.Fatalf("the log holds %q and %v", whole, err)
	}
	// What a crash leaves: none of the last lines, or part of them.
	for _, torn := range []string{string(before), string(whole[:len(whole)-3]), string(whole)} {
		if err := os.WriteFile(log, []byte(torn), 0o600); err != nil {
			t.Fatal(err)
		}
		r := open(t, project)
		if got, _ := os.ReadFile(log); string(got) != string(whole) {
			t.Errorf("a log left as %q becomes %q, want %q", torn, got, whole)
		}
		if string(r.Approved["a"].Data) != "second" {
			t.Errorf("the records hold %q", r.Approved["a"].Data)
		}
		r.Close()
	}
}

func TestAFailedSaveLogsNothing(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	r := open(t, filepath.Join(t.TempDir(), "p"))
	defer r.Close()
	if err := os.Mkdir(r.path(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := r.Save(time.Unix(0, 0), []string{"accepted a"}); err == nil {
		t.Fatal("saved over a folder")
	}
	if _, err := os.Stat(r.logPath()); err == nil {
		t.Fatal("logged a decision the records lack")
	}
}

func TestALogThatCannotBeWrittenUndoesNoAnswer(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := filepath.Join(t.TempDir(), "p")
	r := open(t, project)
	log := r.logPath()
	if err := os.Mkdir(log, 0o700); err != nil {
		t.Fatal(err)
	}
	save(t, r, "answer")
	if _, err := Open(project); err == nil {
		t.Fatal("opened records whose log cannot be finished")
	}
	if err := os.Remove(log); err != nil {
		t.Fatal(err)
	}
	r = open(t, project)
	defer r.Close()
	if data, err := os.ReadFile(log); err != nil || string(r.Approved["a"].Data) != "answer" || !strings.Contains(string(data), "answer") {
		t.Errorf("the records hold %q and the log %q, %v", r.Approved["a"].Data, data, err)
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

func TestASaveWaitsOutAReader(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	project := filepath.Join(t.TempDir(), "p")
	save(t, open(t, project), "first")
	r := open(t, project)
	hold(t, r.path())
	save(t, r, "second")
}

// Each of these would lose an answer if it passed in silence.
func TestRecordsThatCannotBeKeptAreRefused(t *testing.T) {
	for name, block := range map[string]func(state, project string) error{
		"a file in place of the folder": func(state, _ string) error { return os.WriteFile(filepath.Join(state, "countersign"), nil, 0o600) },
		"a folder in place of the lock": func(state, project string) error {
			return os.MkdirAll(filepath.Join(state, "countersign", Under(project), "lock"), 0o700)
		},
		"no home folder": func(string, string) error {
			return errors.Join(os.Unsetenv("XDG_STATE_HOME"), os.Unsetenv("HOME"), os.Unsetenv("USERPROFILE"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			state, project := t.TempDir(), filepath.Join(t.TempDir(), "p")
			// Setenv puts each variable back when the test ends, one the test unsets too.
			for _, variable := range []string{"HOME", "USERPROFILE"} {
				t.Setenv(variable, state)
			}
			t.Setenv("XDG_STATE_HOME", state)
			if err := block(state, project); err != nil {
				t.Fatal(err)
			}
			if r, err := Open(project); err == nil {
				r.Close()
				t.Error("opened records it cannot keep")
			}
		})
	}
}

func TestFolderOfTakesTheNamedFolderOrTheHome(t *testing.T) {
	gone := errors.New("no home")
	named, home := filepath.Join(t.TempDir(), "named"), filepath.Join(t.TempDir(), "home")
	for _, c := range []struct {
		named, home string
		err         error
		want        string
		wantErr     error
	}{
		{named, home, nil, named, nil},
		{named, "", gone, named, nil},
		{"", home, nil, filepath.Join(home, ".config"), nil},
		{"not/absolute", home, nil, filepath.Join(home, ".config"), nil},
		{"", "", gone, "", gone},
	} {
		if got, err := folderOf(c.named, c.home, ".config", c.err); got != c.want || !errors.Is(err, c.wantErr) {
			t.Errorf("folderOf(%q, %q) = %q, %v, want %q, %v", c.named, c.home, got, err, c.want, c.wantErr)
		}
	}
}
