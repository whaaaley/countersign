// Package records keeps what the user approved, outside the project and readable by the user alone.
package records

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/whaaaley/countersign/src/files"
)

// Records is what the user decided about one project.
type Records struct {
	// Approved is nil until the user approves the project for the first time.
	Approved map[string]files.File `json:"approved"`
	// Rejected holds the reason for each rejected change, by its id.
	Rejected map[string]string `json:"rejected"`

	folder string
	unlock func()
}

// Open waits for this process's turn with the project's records and reads them. Close ends the turn.
func Open(project string) (*Records, error) {
	base := os.Getenv("XDG_STATE_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		base = filepath.Join(home, ".local", "state")
	}
	r := &Records{folder: filepath.Join(base, "countersign", Under(project)), Rejected: map[string]string{}}
	if err := os.MkdirAll(r.folder, 0o700); err != nil {
		return nil, err
	}
	unlock, err := lock(filepath.Join(r.folder, "lock"))
	if err != nil {
		return nil, err
	}
	r.unlock = unlock
	data, err := os.ReadFile(r.path())
	if err == nil {
		err = json.Unmarshal(data, r)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		unlock()
		return nil, fmt.Errorf("the records in %s cannot be read: %w", r.path(), err)
	}
	return r, nil
}

func (r *Records) Close() { r.unlock() }

func (r *Records) path() string { return filepath.Join(r.folder, "records.json") }

// Under is the project's path as folders below another, without a leading / or a drive's colon.
func Under(project string) string {
	return strings.TrimLeft(strings.ReplaceAll(filepath.ToSlash(project), ":", ""), "/")
}

// Save logs the decisions and then replaces the records in one step.
// A crash between the two leaves a change waiting that the log calls decided, and never the reverse.
func (r *Records) Save(now time.Time, decisions []string) error {
	log, err := os.OpenFile(filepath.Join(r.folder, "log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer log.Close()
	for _, decision := range decisions {
		if _, err := fmt.Fprintln(log, now.UTC().Format(time.RFC3339), decision); err != nil {
			return err
		}
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return Replace(r.path(), data)
}

// Replace writes a file only the user can read, so that a reader finds the old text or the new one, whole.
func Replace(path string, data []byte) error {
	next, err := os.CreateTemp(filepath.Dir(path), ".next-*")
	if err != nil {
		return err
	}
	defer os.Remove(next.Name())
	_, err = next.Write(data)
	if err = errors.Join(err, next.Sync(), next.Close()); err != nil {
		return err
	}
	return os.Rename(next.Name(), path)
}
