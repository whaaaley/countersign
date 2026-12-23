// Package requests files each waiting change where a front end the user chose can show it and answer it.
package requests

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/whaaaley/countersign/lib/filelock"
	"github.com/whaaaley/countersign/src/guard"
	"github.com/whaaaley/countersign/src/records"
)

const tool = "countersign"

var name = regexp.MustCompile(`^[0-9a-f]{16}\.toml$`)

type request struct {
	Tool    string `toml:"tool"`
	Project string `toml:"project"`
	Kind    string `toml:"kind"`
	Title   string `toml:"title"`
	Detail  string `toml:"detail"`
}

// File makes the project's folder of requests hold one for each change that waits on an answer, and no other.
// It files nothing when the user has set no folder. The state folder remembers where requests went last,
// so none is left behind to be answered when the user names another folder, or none.
func File(project, state string, waiting []guard.Change) error {
	base, err := folder()
	if err != nil {
		return err
	}
	own := ""
	if base != "" {
		own = filepath.Join(base, records.Under(project), tool)
	}
	marker := filepath.Join(state, "requests")
	last, err := os.ReadFile(marker)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if string(last) != own {
		if len(last) > 0 {
			if err := fill(string(last), nil); err != nil {
				return err
			}
		}
		if err := records.Replace(marker, []byte(own)); err != nil {
			return err
		}
	}
	if own == "" {
		return nil
	}
	wanted := map[string][]byte{}
	for _, c := range waiting {
		if c.Rejected != "" {
			continue
		}
		if wanted[c.ID+".toml"], err = toml.Marshal(ask(project, c)); err != nil {
			return err
		}
	}
	return fill(own, wanted)
}

func ask(project string, c guard.Change) request {
	r := request{tool, project, "changed", guard.Name(c.Path) + " changed", fmt.Sprintf("+%d -%d\n", c.Gained, c.Lost)}
	if c.First {
		r.Kind, r.Title = "unapproved", guard.Name(c.Path)+" and every file it lists were never approved"
	}
	for _, part := range c.Parts {
		r.Detail += part.String()
	}
	return r
}

// fill makes the folder hold the requests wanted, and leaves alone what is no request.
func fill(folder string, wanted map[string][]byte) error {
	filed, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, entry := range filed {
		if _, waits := wanted[entry.Name()]; waits || !name.MatchString(entry.Name()) {
			continue
		}
		// A front end may be reading the request.
		err := filelock.WhenFree(func() error { return os.Remove(filepath.Join(folder, entry.Name())) })
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for file, data := range wanted {
		path := filepath.Join(folder, file)
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
			continue
		}
		if err := os.MkdirAll(folder, 0o700); err != nil {
			return err
		}
		if err := records.Replace(path, data); err != nil {
			return err
		}
	}
	return nil
}

// folder is where the user's config says requests go, or empty when it says nothing.
func folder() (string, error) {
	config, err := records.UserFolder("XDG_CONFIG_HOME", ".config")
	if err != nil {
		return "", err
	}
	path := filepath.Join(config, tool, "config.toml")
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var settings struct {
		Version  int    `toml:"version"`
		Requests string `toml:"requests"`
	}
	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&settings); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	if settings.Version != 1 {
		return "", fmt.Errorf("%s: version is %d, and countersign reads version = 1", path, settings.Version)
	}
	requests := settings.Requests
	if below, ok := strings.CutPrefix(requests, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		requests = filepath.Join(home, below)
	}
	if requests != "" && !filepath.IsAbs(requests) {
		return "", fmt.Errorf("%s: requests is %q, and has to start with / or ~/", path, settings.Requests)
	}
	return requests, nil
}
