package compiler

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

type typedIRNamedLibraryReceipt struct {
	source         string // absolute caller spelling, before resolving symlinks
	root, selector string
	packages       map[string]namedLibraryPackageDirectory
	directories    map[string]namedLibraryDirectory
}

type namedLibraryPackageDirectory struct {
	lexical, physical string
}

type namedLibraryDirectory struct {
	physical string
	info     os.FileInfo
	boundary namedLibraryModuleBoundary
}

type namedLibraryModuleBoundary struct {
	entry, target  os.FileInfo
	link, resolved string
	content        libraryCandidate
}

func newTypedIRNamedLibraryReceipt(root, selector, physical string) (*typedIRNamedLibraryReceipt, error) {
	receipt := &typedIRNamedLibraryReceipt{
		source:      root,
		root:        root,
		selector:    selector,
		packages:    make(map[string]namedLibraryPackageDirectory),
		directories: make(map[string]namedLibraryDirectory),
	}
	if err := receipt.recordDirectories(selector, physical); err != nil {
		return nil, err
	}
	return receipt, nil
}

func (receipt *typedIRNamedLibraryReceipt) recordPackage(id, lexical, physical string) error {
	if err := receipt.recordDirectories(lexical, physical); err != nil {
		return err
	}
	receipt.packages[id] = namedLibraryPackageDirectory{lexical, physical}
	return nil
}

// Go can select through a lexical alias, then the checker reads the
// resolved directory. Both chains can contain a module boundary.
func (receipt *typedIRNamedLibraryReceipt) recordDirectories(lexical, physical string) error {
	for _, start := range []string{lexical, physical} {
		if !filepath.IsAbs(start) || filepath.Clean(start) != start || !in(receipt.root, start) {
			return fmt.Errorf("invalid initialized library package directory: %s", start)
		}
		for path := start; ; path = filepath.Dir(path) {
			known, ok := receipt.directories[path]
			if !ok {
				var err error
				known, err = snapshotNamedLibraryDirectory(receipt.root, path)
				if err != nil {
					return err
				}
				receipt.directories[path] = known
			}
			if path == start && known.physical != physical {
				return fmt.Errorf("changed initialized library package directory: %s", path)
			}
			if path == receipt.root {
				break
			}
		}
	}
	return nil
}

func snapshotNamedLibraryDirectory(root, path string) (namedLibraryDirectory, error) {
	var result namedLibraryDirectory
	physical, err := filepath.EvalSymlinks(path)
	if err != nil || !in(root, physical) {
		return result, fmt.Errorf("changed or outside-module initialized library package directory: %s", path)
	}
	info, err := os.Lstat(physical)
	if err != nil || !info.IsDir() {
		return result, fmt.Errorf("missing initialized library package directory: %s", path)
	}
	boundary, err := snapshotNamedLibraryBoundary(root, filepath.Join(physical, "go.mod"))
	if err != nil {
		return result, err
	}
	again, resolveErr := filepath.EvalSymlinks(path)
	current, statErr := os.Lstat(physical)
	if resolveErr != nil || again != physical || statErr != nil || !os.SameFile(info, current) {
		return result, fmt.Errorf("changed initialized library package directory: %s", path)
	}
	return namedLibraryDirectory{physical, info, boundary}, nil
}

func snapshotNamedLibraryBoundary(root, path string) (namedLibraryModuleBoundary, error) {
	var result namedLibraryModuleBoundary
	entry, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return result, fmt.Errorf("read initialized library module boundary: %w", err)
	}
	result.entry = entry
	if entry.Mode()&os.ModeSymlink != 0 {
		result.link, err = os.Readlink(path)
		if err != nil {
			return result, fmt.Errorf("read initialized library module boundary link: %w", err)
		}
	}
	result.resolved, err = filepath.EvalSymlinks(path)
	if err != nil && !(os.IsNotExist(err) && entry.Mode()&os.ModeSymlink != 0) {
		return result, fmt.Errorf("resolve initialized library module boundary: %w", err)
	}
	if result.resolved != "" {
		if !in(root, result.resolved) {
			return result, fmt.Errorf("outside-module initialized library module boundary: %s", path)
		}
		result.target, err = os.Lstat(result.resolved)
		if err != nil {
			return result, fmt.Errorf("stat initialized library module boundary: %w", err)
		}
		if !result.target.IsDir() {
			if !result.target.Mode().IsRegular() {
				return result, fmt.Errorf("irregular initialized library module boundary: %s", path)
			}
			result.content, err = snapshotLibraryCandidate(result.resolved, result.target)
			if err != nil {
				return result, fmt.Errorf("read initialized library module boundary: %w", err)
			}
		}
	}
	current, statErr := os.Lstat(path)
	again, resolveErr := filepath.EvalSymlinks(path)
	if statErr != nil || !sameNamedLibraryObservation(entry, current) ||
		result.resolved != again || resolveErr != nil && !os.IsNotExist(resolveErr) {
		return result, fmt.Errorf("changed initialized library module boundary: %s", path)
	}
	if result.target != nil {
		current, statErr = os.Lstat(result.resolved)
		if statErr != nil || !sameNamedLibraryObservation(result.target, current) {
			return result, fmt.Errorf("changed initialized library module boundary: %s", path)
		}
	}
	return result, nil
}

func sameNamedLibraryEntry(a, b os.FileInfo) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Mode() == b.Mode() && os.SameFile(a, b)
}

// For a single observation also guard the file size and modification time.
func sameNamedLibraryObservation(a, b os.FileInfo) bool {
	return sameNamedLibraryEntry(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

func compareNamedLibraryDirectory(path string, prior, current namedLibraryDirectory) error {
	if prior.physical != current.physical || !os.SameFile(prior.info, current.info) {
		return fmt.Errorf("changed initialized library package directory: %s", path)
	}
	a, b := prior.boundary, current.boundary
	if a.link != b.link || a.resolved != b.resolved || a.content != b.content ||
		!sameNamedLibraryEntry(a.entry, b.entry) || !sameNamedLibraryEntry(a.target, b.target) {
		return fmt.Errorf("changed initialized library module boundary: %s", filepath.Join(path, "go.mod"))
	}
	return nil
}

func (initial *typedIRNamedLibraryReceipt) compareSelection(current *typedIRNamedLibraryReceipt, mode string) error {
	if current == nil || initial.root != current.root || initial.selector != current.selector ||
		!maps.Equal(initial.packages, current.packages) || len(initial.directories) != len(current.directories) {
		return fmt.Errorf("changed initialized library %s package directory selection", mode)
	}
	for _, path := range slices.Sorted(maps.Keys(initial.directories)) {
		now, ok := current.directories[path]
		if !ok {
			return fmt.Errorf("changed initialized library package directory: %s", path)
		}
		if err := compareNamedLibraryDirectory(path, initial.directories[path], now); err != nil {
			return err
		}
	}
	return nil
}

func (receipt *typedIRNamedLibraryReceipt) checkLive(root, selector string) error {
	if receipt == nil || receipt.root != root || receipt.selector != filepath.Join(root, selector) || len(receipt.packages) == 0 {
		return fmt.Errorf("missing initialized library package directory receipt")
	}
	for _, path := range slices.Sorted(maps.Keys(receipt.directories)) {
		prior := receipt.directories[path]
		current, err := snapshotNamedLibraryDirectory(root, path)
		if err != nil {
			return err
		}
		if err := compareNamedLibraryDirectory(path, prior, current); err != nil {
			return err
		}
	}
	// The physical directory may still exist after the caller's path
	// disappeared or started naming a different module.
	resolved, err := filepath.EvalSymlinks(receipt.source)
	if err != nil || resolved != root {
		return fmt.Errorf("changed initialized library source root: %s", receipt.source)
	}
	return nil
}
