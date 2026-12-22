//go:build !(darwin || dragonfly || freebsd || linux || netbsd || openbsd || windows)

package records

// lock does nothing here: Go's standard library holds no file lock for these systems, so commands must run one at a time.
func lock(string) (func(), error) { return func() {}, nil }
