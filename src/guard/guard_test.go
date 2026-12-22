package guard

import (
	"os"
	"path/filepath"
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
