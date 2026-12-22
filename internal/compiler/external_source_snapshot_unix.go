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
// The directory handle confines lookup, while nonblocking/no-follow and
// inode checks protect the final path component.
func externalSourceOpenAt(root, rel string, directory bool) (*os.File, os.FileInfo, error) {
	before, err := os.Lstat(root)
	if err != nil || !before.IsDir() {
		return nil, nil, fmt.Errorf("source root is not a directory")
	}
	cache, err := os.OpenRoot(root)
	if err != nil {
		return nil, nil, err
	}
	defer cache.Close()
	open, err := cache.Stat(".")
	if err != nil || !os.SameFile(before, open) {
		return nil, nil, fmt.Errorf("source root changed during lookup")
	}
	parts := strings.Split(rel, "/")
	head := ""
	for _, part := range parts[:len(parts)-1] {
		head = filepath.Join(head, part)
		s, err := cache.Lstat(head)
		if err != nil || !s.IsDir() {
			return nil, nil, fmt.Errorf("non-directory or link within source root")
		}
	}
	leaf := filepath.FromSlash(rel)
	before, err = cache.Lstat(leaf)
	if err != nil || (directory && !before.IsDir()) || (!directory && !before.Mode().IsRegular()) {
		return nil, nil, fmt.Errorf("source member has the wrong file kind")
	}
	flags := os.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK
	if directory {
		flags |= syscall.O_DIRECTORY
	}
	f, err := cache.OpenFile(leaf, flags, 0)
	if err != nil {
		return nil, nil, err
	}
	open, err = f.Stat()
	if err != nil || !os.SameFile(before, open) || (directory && !open.IsDir()) || (!directory && !open.Mode().IsRegular()) {
		f.Close()
		return nil, nil, fmt.Errorf("source member changed during lookup")
	}
	return f, open, nil
}

func externalSourceReadCache(root, rel string, limit int64) ([]byte, error) {
	f, info, err := externalSourceOpenAt(root, rel, false)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info.Size() > limit {
		return nil, fmt.Errorf("source member exceeded bounds")
	}
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(raw)) != info.Size() || int64(len(raw)) > limit {
		return nil, fmt.Errorf("source member changed or exceeded bounds")
	}
	return raw, nil
}

func externalSourceListGo(root, rel string) ([]string, error) {
	f, _, err := externalSourceOpenAt(root, rel, true)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(1025)
	if err != nil && err != io.EOF || len(entries) > 1024 {
		return nil, fmt.Errorf("dependency package directory exceeds bound")
	}
	names := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue // Go package source consists only of direct member files.
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil, fmt.Errorf("non-Go extracted dependency package member")
		}
		if !entry.Type().IsRegular() {
			return nil, fmt.Errorf("non-regular Go file in extracted package")
		}
		if !strings.HasSuffix(entry.Name(), "_test.go") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}
