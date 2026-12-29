//go:build unix

package compiler

import (
	"os"
	"syscall"
)

// A candidate is a regular leaf when inspected. Refuse subsequent leaf
// links and avoid blocking if the leaf is replaced by a FIFO before open.
func openLibraryCandidate(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
}
