//go:build go1.24 && unix

package compiler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// Open only a derived cache member, never a caller-supplied source file.
// The directory handle confines path lookup even if a path is changed
// concurrently; nonblocking/no-follow and inode checks protect the leaf.
func externalSourceReadCache(root, rel string, limit int64) ([]byte, error) {
	before, err := os.Lstat(root)
	if err != nil || !before.IsDir() {
		return nil, fmt.Errorf("module cache is not a directory")
	}
	cache, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer cache.Close()
	open, err := cache.Stat(".")
	if err != nil || !os.SameFile(before, open) {
		return nil, fmt.Errorf("module cache changed during lookup")
	}
	parts := strings.Split(rel, "/")
	head := ""
	for _, part := range parts[:len(parts)-1] {
		head = filepath.Join(head, part)
		s, err := cache.Lstat(head)
		if err != nil || !s.IsDir() {
			return nil, fmt.Errorf("non-directory or link within module cache")
		}
	}
	leaf := filepath.FromSlash(rel)
	before, err = cache.Lstat(leaf)
	if err != nil || !before.Mode().IsRegular() || before.Size() > limit {
		return nil, fmt.Errorf("module archive is not a bounded regular file")
	}
	f, err := cache.OpenFile(leaf, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	open, err = f.Stat()
	if err != nil || !os.SameFile(before, open) || !open.Mode().IsRegular() {
		return nil, fmt.Errorf("module archive changed during lookup")
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(raw)) != open.Size() || int64(len(raw)) > limit {
		return nil, fmt.Errorf("module archive changed or exceeded bounds")
	}
	return raw, nil
}
