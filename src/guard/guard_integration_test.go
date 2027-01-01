package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/whaaaley/countersign/src/files"
	"github.com/whaaaley/countersign/src/records"
)

func TestOpenReadsTheProjectOnceItsTurnComes(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	write := func(text string) {
		if err := os.WriteFile(files.List, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("version = 1\nfiles = ['old']\n")
	other, err := records.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	opened := make(chan *Project)
	go func() {
		p, _ := Open()
		opened <- p
	}()
	select {
	case <-opened:
		t.Fatal("opened while another process held the records")
	case <-time.After(50 * time.Millisecond):
	}
	write("version = 1\nfiles = ['new']\n")
	other.Close()
	p := <-opened
	defer p.Close()
	if got := p.Patterns[0].Source; got != "new" {
		t.Errorf("read the list as %s, from before its turn", got)
	}
}

func TestAFolderThatIsNoProjectGetsNoRecords(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	t.Chdir(t.TempDir())
	if _, err := Open(); err == nil {
		t.Fatal("opened a folder with no list")
	}
	if left, _ := os.ReadDir(state); len(left) != 0 {
		t.Errorf("left %v", left)
	}
}

func TestAnAcceptLastsWhileEitherListNamesTheFile(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a", "a\n")
	write("b", "b\n")
	// Each step writes a list, checks what waits, and accepts one of the changes.
	for _, step := range []struct{ list, waits, accept string }{
		{"['a']", "countersign.toml", files.List},
		{"['a', 'b']", "b countersign.toml", "b"},
		{"['a', 'b']", "countersign.toml", files.List},
		{"['a']", "countersign.toml", files.List},
		{"['a', 'b']", "b countersign.toml", files.List},
	} {
		write(files.List, "version = 1\nfiles = "+step.list+"\n")
		p, err := Open()
		if err != nil {
			t.Fatal(err)
		}
		var paths []string
		var id string
		for _, c := range p.Waiting() {
			paths = append(paths, c.Path)
			if c.Path == step.accept {
				id = c.ID
			}
		}
		if got := strings.Join(paths, " "); got != step.waits {
			t.Errorf("with files = %s, %q waits, want %q", step.list, got, step.waits)
		}
		if _, err := p.Accept([]string{id}); err != nil {
			t.Error(err)
		}
		p.Close()
	}
}

func TestAnApprovedListThatCannotBeReadStopsTheWork(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	if err := os.WriteFile(files.List, []byte("version = 1\nfiles = ['a']\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := records.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	r.Approved = map[string]files.File{files.List: {Data: []byte("files = [")}}
	err = r.Save(time.Now(), nil)
	r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if p, err := Open(); err == nil {
		p.Close()
		t.Error("the files it named went unguarded without a word")
	} else if !strings.Contains(err.Error(), "approved countersign.toml") {
		t.Errorf("got %v", err)
	}
}
