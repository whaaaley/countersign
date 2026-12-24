//go:build unix

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Git skips a hook that is not executable, so losing the bit switches the hook off with its text as approved.
func TestAnExecuteBitWaits(t *testing.T) {
	run := approved(t, "rules/hook", "rules/note")
	chmod := func(path string, mode os.FileMode) {
		t.Helper()
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	chmod("rules/hook", 0o755)
	run(0, "rules/hook: changed, now executable\n", "diff")
	run(0, "accepted", "accept", "--id", id(t, "rules/hook"))
	run(0, "every guarded file is as approved", "check")

	chmod("rules/hook", 0o644)
	run(1, "1 change waits", "check")
	run(0, "rules/hook: changed, no longer executable\n", "diff")
	chmod("rules/hook", 0o700)
	run(0, "every guarded file is as approved", "check")

	write(t, "rules/new", "new\n")
	chmod("rules/new", 0o755)
	run(0, "rules/new: added, now executable\n", "diff")
}

// Records from before the bit was kept never approved it, so it is asked for once.
func TestAnOlderRecordAsksForTheBit(t *testing.T) {
	run := approved(t, "rules/hook", "rules/note")
	if err := os.Chmod("rules/hook", 0o755); err != nil {
		t.Fatal(err)
	}
	run(0, "accepted", "accept", "--id", id(t, "rules/hook"))
	found, err := filepath.Glob(filepath.Join(os.Getenv("XDG_STATE_HOME"), "countersign", "*"))
	if err != nil || len(found) != 1 {
		t.Fatalf("records are in %q, %v", found, err)
	}
	var path string
	filepath.WalkDir(found[0], func(at string, _ os.DirEntry, _ error) error {
		if filepath.Base(at) == "records.json" {
			path = at
		}
		return nil
	})
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	older := bytes.ReplaceAll(data, []byte(`"exec":true,`), nil)
	if bytes.Equal(older, data) {
		t.Fatalf("the records keep no execute bit:\n%s", data)
	}
	if err := os.WriteFile(path, older, 0o600); err != nil {
		t.Fatal(err)
	}
	run(1, "1 change waits", "check")
	run(0, "rules/hook: changed, now executable\n", "diff")
}
