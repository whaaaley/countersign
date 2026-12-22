//go:build unix

package files

import (
	"os"
	"syscall"
)

// An entry replaced by a pipe cannot keep the open waiting.
const openFlags = os.O_RDONLY | syscall.O_NONBLOCK
