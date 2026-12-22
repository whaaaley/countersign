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
// It does nothing when the user has set no folder.
func File(project string, waiting []guard.Change) error {
	base, err := folder()
	if err != nil || base == "" {
		return err
	}
	own := filepath.Join(base, records.Under(project), tool)
	wanted := map[string][]byte{}
	for _, c := range waiting {
		if c.Rejected != "" {
			continue
		}
		r := request{tool, project, "changed", guard.Name(c.Path) + " changed", ""}
		if c.First {
			r.Kind, r.Title = "unapproved", guard.Name(c.Path)+" and every file it lists were never approved"
		}
		detail := []string{fmt.Sprintf("+%d -%d\n", c.Gained, c.Lost)}
		for _, part := range c.Parts {
			detail = append(detail, part.String())
		}
		r.Detail = strings.Join(detail, "")
		if wanted[c.ID+".toml"], err = toml.Marshal(r); err != nil {
			return err
		}
	}
	filed, err := os.ReadDir(own)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, entry := range filed {
		if _, waits := wanted[entry.Name()]; waits || !name.MatchString(entry.Name()) {
			continue
		}
		if err := os.Remove(filepath.Join(own, entry.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	for file, data := range wanted {
		path := filepath.Join(own, file)
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
			continue
		}
		if err := errors.Join(os.MkdirAll(own, 0o700), records.Replace(path, data)); err != nil {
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
