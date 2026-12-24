// Package records keeps what the user approved, outside the project and readable by the user alone.
package records

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/whaaaley/countersign/lib/filelock"
	"github.com/whaaaley/countersign/src/files"
)

// Records is what the user decided about one project.
type Records struct {
	// Approved is nil until the user approves the project for the first time.
	Approved map[string]files.File `json:"approved"`
	// Rejected holds the reason for each rejected change, by its id.
	Rejected map[string]string `json:"rejected"`

	// Last is what the log gained with these records, and At the log's length before it.
	Last string `json:"last"`
	At   int64  `json:"at"`

	// Folder holds everything countersign keeps about the project.
	Folder string `json:"-"`
	unlock func()
}

// Open waits for this process's turn with the project's records and reads them. Close ends the turn.
func Open(project string) (*Records, error) {
	base, err := UserFolder("XDG_STATE_HOME", ".local/state")
	if err != nil {
		return nil, err
	}
	r := &Records{Folder: filepath.Join(base, "countersign", apart(project)), Rejected: map[string]string{}}
	if err := os.MkdirAll(r.Folder, 0o700); err != nil {
		return nil, err
	}
	// Without a turn, two commands at once could lose an answer.
	unlock, err := filelock.Lock(filepath.Join(r.Folder, "lock"), os.O_CREATE|os.O_RDWR)
	if errors.Is(err, filelock.ErrNone) {
		return nil, fmt.Errorf("countersign cannot lock its records on %s", runtime.GOOS)
	}
	if err != nil {
		return nil, err
	}
	r.unlock = unlock
	data, err := os.ReadFile(r.path())
	if err == nil {
		err = json.Unmarshal(data, r)
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return r, nil
	case err != nil:
		err = fmt.Errorf("the records in %s cannot be read: %w", r.path(), err)
	default:
		err = r.log()
	}
	if err != nil {
		unlock()
		return nil, err
	}
	return r, nil
}

func (r *Records) Close() { r.unlock() }

func (r *Records) path() string { return filepath.Join(r.Folder, "records.json") }

// UserFolder is the folder the variable names, or the one below the user's home when it names none.
func UserFolder(variable, below string) (string, error) {
	if folder := os.Getenv(variable); filepath.IsAbs(folder) {
		return folder, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, below), err
}

// Under is the project's path as folders below another, without a leading / or the colon of a drive.
func Under(project string) string {
	drive := filepath.VolumeName(project)
	return strings.TrimLeft(filepath.ToSlash(strings.TrimSuffix(drive, ":")+project[len(drive):]), "/")
}

// apart is Under with a ~ after each folder named as a file the records of the project above it hold, so the two never meet.
// A name that already ends in ~ gains one too, so no two projects share a folder.
func apart(project string) string {
	names := strings.Split(Under(project), "/")
	for i, name := range names {
		switch strings.ToLower(strings.TrimRight(name, "~")) {
		case "records.json", "log", "lock", "requests":
			names[i] += "~"
		}
	}
	return strings.Join(names, "/")
}

// Save replaces the records in one step, the decisions they come from among them, and then adds those to the log.
// After a crash between the two, the next Open finishes the log, so neither ever tells of an answer the other lacks.
func (r *Records) Save(now time.Time, decisions []string) error {
	r.Last, r.At = "", 0
	for _, decision := range decisions {
		r.Last += now.UTC().Format(time.RFC3339) + " " + decision + "\n"
	}
	info, err := os.Stat(r.logPath())
	switch {
	case err == nil:
		r.At = info.Size()
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := Replace(r.path(), data); err != nil {
		return err
	}
	// The answer is saved, whatever becomes of the log. The next Open finishes the log, or refuses while it cannot.
	r.log()
	return nil
}

func (r *Records) logPath() string { return filepath.Join(r.Folder, "log") }

// log makes sure the log ends with the last decisions, once and whole.
func (r *Records) log() error {
	file, err := os.OpenFile(r.logPath(), os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err == nil && info.Size() < r.At+int64(len(r.Last)) {
		_, err = file.WriteAt([]byte(r.Last), min(r.At, info.Size()))
		err = errors.Join(err, file.Sync())
	}
	return errors.Join(err, file.Close())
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
	return filelock.Rename(next.Name(), path)
}
