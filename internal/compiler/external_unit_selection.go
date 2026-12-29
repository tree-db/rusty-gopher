package compiler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

// An ordinary parser digest can identify a manifest entry and detect
// sibling edits. Only the strict candidates can authorize a proof.
type externalUnitSelection struct {
	owner    GoPackage
	list     *exec.Cmd
	fallback map[string]bool
	parsed   map[string]externalParsedDigest
}

type externalParsedDigest struct {
	sum  [sha256.Size]byte
	size int64
}

func newExternalUnitSelection(root string, owner GoPackage) *externalUnitSelection {
	return &externalUnitSelection{
		owner: owner, list: externalUnitList(filepath.Dir(root), owner.ImportPath),
		fallback: map[string]bool{}, parsed: map[string]externalParsedDigest{},
	}
}

func (c *Compiler) manifestSourceDigest(path string, raw []byte, captured bool) ([sha256.Size]byte, error) {
	if !captured {
		if sel := c.externalUnitSelection; sel != nil && sel.fallback[path] {
			parsed, ok := sel.parsed[path]
			if !ok {
				return parsed.sum, fmt.Errorf("missing parsed external test source: %s", path)
			}
			return parsed.sum, nil
		}
		var err error
		raw, err = os.ReadFile(path)
		if err != nil {
			return [sha256.Size]byte{}, err
		}
	}
	return sha256.Sum256(raw), nil
}

// Only the selected arithmetic profile reaches this path. Use metadata
// alone under that SDK to reselect active files, including newly created
// files and existing ignored inputs whose build constraints changed.
func externalUnitList(sdk string, paths ...string) *exec.Cmd {
	// Request only identity and source lists. Asking for Stale (as the
	// default -json does) can invoke compile even without -export.
	const fields = "Name,ImportPath,Imports,Dir,Goroot,Standard,ForTest,Module,GoFiles,CgoFiles," +
		"TestGoFiles,XTestGoFiles,SFiles,CFiles,CXXFiles,HFiles,MFiles,FFiles,SwigFiles," +
		"SwigCXXFiles,SysoFiles,EmbedFiles,EmbedPatterns,IgnoredGoFiles,IgnoredOtherFiles"
	args := append([]string{"list", "-buildvcs=false", "-deps", "-json=" + fields}, paths...)
	cmd := exec.Command(filepath.Join(sdk, "bin", "go"), args...)
	cmd.Dir = filepath.Join(sdk, "src")
	// Metadata-only selection needs neither a build cache nor an ambient
	// Go configuration. Use the selected SDK directly even if the caller's
	// PATH launcher was replaced after the exports were read.
	cmd.Env = []string{"GOROOT=" + sdk, "GOENV=off", "GOFLAGS=", "GOEXPERIMENT=",
		"GOTOOLCHAIN=local", "GO111MODULE=off", "GOWORK=off", "GOCACHE=off", "GOCACHEPROG=",
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0"}
	return cmd
}

func (c *Compiler) recheckExternalUnitSelection() error {
	sdk, sel := c.externalUnitSDK, c.externalUnitSelection
	var list *exec.Cmd
	if sdk != nil {
		if !matchesRebuiltStockFile(sdk.exportFile, sdk.exportDigest) {
			return fmt.Errorf("rebuilt test source changed after capture: %s", filepath.Base(sdk.exportFile))
		}
		list = sdk.list
	} else if sel != nil && len(c.externalUnitInputs) != 0 {
		list = sel.list
	} else {
		return nil
	}
	if list == nil || list.Err != nil {
		return fmt.Errorf("missing captured external unit selection")
	}
	rows, err := readOrdinaryRebuiltInputs(typedIRFrozenGoCommand(list, list.Env, list.Args[1:]...), "external unit")
	if err != nil {
		return fmt.Errorf("rebuilt test source changed after capture: %w", err)
	}
	if sdk != nil {
		if digest, ok := fmtStockInputsDigest(c.root, rows); !ok || digest != sdk.digest {
			return fmt.Errorf("rebuilt test source changed after capture: %s dependency closure", sdk.closure)
		}
	}
	if sel == nil {
		return nil
	}
	owner := sel.owner
	row, ok := rows[owner.ImportPath]
	if !ok || row.Dir != owner.Dir || !row.Goroot || !row.Standard || row.Module != nil || row.Name != owner.Name ||
		!sameRebuiltActiveInputFiles(row, owner) || !slices.Equal(row.TestGoFiles, owner.TestGoFiles) ||
		!slices.Equal(row.XTestGoFiles, owner.XTestGoFiles) {
		return fmt.Errorf("external unit selection changed after capture: %s", owner.ImportPath)
	}
	// A formerly unrelated sibling can add a declaration that shadows
	// a predeclared object. Compare every selected sibling against the
	// parser, without enlarging the strict proof's dependency set.
	var buf [32 << 10]byte
	for _, name := range owner.XTestGoFiles {
		path := filepath.Join(owner.Dir, name)
		if _, checked := c.externalUnitInputs[path]; checked {
			continue
		}
		raw, captured := c.parsedByteCapInputs[path]
		if !captured {
			raw, captured = c.capturedOriginalSource(path)
		}
		if !captured {
			raw, captured = c.arithmeticParserSource(path)
		}
		if !captured && !sel.fallback[path] {
			return fmt.Errorf("missing selected external unit input: %s", name)
		}
		expected, err := c.manifestSourceDigest(path, raw, captured)
		if err != nil {
			return err
		}
		size := int64(len(raw))
		if !captured {
			size = sel.parsed[path].size
		}
		st, statErr := os.Stat(path)
		if statErr != nil || st.Size() != size {
			return fmt.Errorf("external unit input changed after capture: %s", name)
		}
		current, ok := rebuiltFileDigest(path, st, buf[:])
		if !ok || current != expected {
			return fmt.Errorf("external unit input changed after capture: %s", name)
		}
	}
	return nil
}
