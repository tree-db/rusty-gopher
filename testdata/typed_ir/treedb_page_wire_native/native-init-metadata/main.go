package main

// Standalone metadata-only entry point for the exact shared linked ELF parser.
// The supplied executable is opened as data. It is never launched here.

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func readNativeReader(path string) ([]byte, error) {
	const maxBytes = 128 * 1024 * 1024
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, fmt.Errorf("native reader path is not canonical")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return nil, fmt.Errorf("native reader path contains a symlink or is unavailable")
	}
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Size() <= 0 || before.Size() > maxBytes {
		return nil, fmt.Errorf("native reader is not a bounded regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	same := func(info os.FileInfo) bool {
		return info.Mode().IsRegular() && os.SameFile(before, info) &&
			info.Size() == before.Size() && info.ModTime() == before.ModTime()
	}
	opened, err := f.Stat()
	if err != nil || !same(opened) {
		return nil, fmt.Errorf("native reader changed before inspection")
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	after, err := f.Stat()
	if err != nil || !same(after) || int64(len(raw)) != before.Size() {
		return nil, fmt.Errorf("native reader changed during inspection")
	}
	current, err := os.Lstat(path)
	if err != nil || !same(current) {
		return nil, fmt.Errorf("native reader path changed during inspection")
	}
	return raw, nil
}

func inspectNativeReader(args []string, out io.Writer) error {
	if len(args) != 2 || args[1] == "" {
		return fmt.Errorf("usage: inspect <absolute-reader-binary> <main-package>")
	}
	raw, err := readNativeReader(args[0])
	if err != nil {
		return err
	}
	evidence, err := typedIRInspectNativeLinkedInitELF(raw, args[1])
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(evidence)
}

func main() {
	if err := inspectNativeReader(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
