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
	if typedIRArchivedRuntimeRootPins[name] == "" && typedIRExecutableInitPins[name] == "" && name != typedIRArchivedUnitDriver {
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

// The driver's GOROOT may itself be a link. Resolve only that prefix,
// once before selection. Remember both the reported directory entry
// and physical directory, even when a replacement has identical pins.
type typedIRStartupSDK struct {
	reported string
	resolved string
	entry    os.FileInfo
	target   os.FileInfo
}

func captureTypedIRStartupSDK(root string) typedIRStartupSDK {
	s := typedIRStartupSDK{reported: root}
	if !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return s
	}
	s.entry, _ = os.Lstat(root)
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		s.resolved = resolved
		s.target, _ = os.Lstat(resolved)
	}
	return s
}

func (s typedIRStartupSDK) check(root string) error {
	if s.reported == root && s.entry != nil && s.target != nil && s.target.IsDir() {
		now := captureTypedIRStartupSDK(root)
		if now.resolved == s.resolved && now.entry != nil && now.target != nil &&
			os.SameFile(s.entry, now.entry) && os.SameFile(s.target, now.target) {
			return nil
		}
	}
	return fmt.Errorf("different ordinary startup SDK directory")
}

func (s typedIRStartupSDK) matches(name string) bool {
	digest := typedIRExecutableInitPins[name]
	if name == typedIRArchivedUnitDriver {
		digest = typedIRArchivedUnitDriverSHA
	}
	if digest == "" {
		digest = typedIRArchivedRuntimeRootPins[name]
	}
	if digest == "" || s.check(s.reported) != nil {
		return false
	}
	raw, err := readTypedIRStartupSDKSource(s.resolved, name)
	return err == nil && externalSHA(raw) == digest && s.check(s.reported) == nil
}

func (s typedIRStartupSDK) checkLocalPins() error {
	for _, name := range []string{"src/cmd/link/internal/ld/inittask.go", "src/cmd/compile/internal/pkginit/init.go", "src/cmd/internal/objabi/path.go"} {
		if !s.matches(name) {
			return fmt.Errorf("different pinned Go local startup source: %s", name)
		}
	}
	return nil
}

func (s typedIRStartupSDK) checkRuntimePins() error {
	for name := range typedIRArchivedRuntimeRootPins {
		if !s.matches(name) {
			return fmt.Errorf("different pinned Go executable startup source: %s", name)
		}
	}
	return nil
}

func (s typedIRStartupSDK) checkTaskPins() error {
	for name := range typedIRExecutableInitPins {
		if !s.matches(name) {
			return fmt.Errorf("different pinned Go executable init-task source: %s", name)
		}
	}
	return nil
}

// Recheck the source set used by the selected path after staging the crate.
// Archives retain runtime roots even when no command tasks were needed.
func (p *IRProgram) checkStartupSDK() error {
	if p.archiveSource != nil {
		if err := p.archiveSource.checkStartupSDK(); err != nil {
			return err
		}
	}
	s := p.ordinaryStartup
	if s == nil {
		return nil
	}
	if p.StockProfile == nil {
		return fmt.Errorf("missing ordinary startup SDK profile")
	}
	if err := s.sdk.check(p.StockProfile.GoRoot); err != nil {
		return err
	}
	if s.localOnly {
		return s.sdk.checkLocalPins()
	}
	if err := s.sdk.checkRuntimePins(); err != nil {
		return err
	}
	return s.sdk.checkTaskPins()
}
