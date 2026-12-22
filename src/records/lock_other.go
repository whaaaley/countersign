//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd || windows)

package records

import (
	"fmt"
	"runtime"
)

// lock refuses, since Go's standard library holds no file lock for these systems, and two commands at once could lose an answer.
func lock(string) (func(), error) {
	return nil, fmt.Errorf("countersign cannot lock its records on %s", runtime.GOOS)
}
