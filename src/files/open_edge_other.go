//go:build !unix && !windows

package files

import (
	"errors"
	"os"
)

// openAt refuses, since these systems offer no way to open an entry without following a symlink.
func openAt(*os.File, string) (*os.File, error) { return nil, errors.ErrUnsupported }
