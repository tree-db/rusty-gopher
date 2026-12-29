package compiler

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const typedIRStartupSDKSourceLimit = 512 << 10

// Read a fixed source pin from the SDK selected by the Go driver. The caller
// authenticates the bytes before using the corresponding startup rule.
func readTypedIRStartupSDKSource(root, name string) ([]byte, error) {
	if typedIRArchivedRuntimeRootPins[name] == "" && typedIRExecutableInitPins[name] == "" {
		return nil, fmt.Errorf("unknown ordinary startup SDK source")
	}
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return nil, fmt.Errorf("invalid ordinary startup SDK root")
	}
	path := filepath.Join(root, filepath.FromSlash(name))
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("invalid ordinary startup SDK directory")
		}
		if dir == root {
			break
		}
	}
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Size() > typedIRStartupSDKSourceLimit {
		return nil, fmt.Errorf("invalid ordinary startup SDK source")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) || before.Size() != opened.Size() {
		return nil, fmt.Errorf("ordinary startup SDK source changed during open")
	}
	raw, err := io.ReadAll(io.LimitReader(file, typedIRStartupSDKSourceLimit+1))
	if err != nil || int64(len(raw)) != opened.Size() {
		return nil, fmt.Errorf("ordinary startup SDK source changed during read")
	}
	return raw, nil
}
