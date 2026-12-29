//go:build !unix

package compiler

import "os"

func openLibraryCandidate(path string) (*os.File, error) {
	return os.Open(path)
}
