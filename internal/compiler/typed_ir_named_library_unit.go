package compiler

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func originalTestTarget(prefix string) string {
	return "autotests = false\n\n[[test]]\nname = \"original_go\"\npath = \"" + prefix + "src/go_test_main.rs\"\nharness = false\n"
}

// Test variants have different declarations, initialization and reachable
// bodies. Keep their source tree and receipts together, with their own
// module root. A normal Rust dependency only compiles the production lib.
func (plan *typedIRInitializedLibraryPlan) attachOriginalTests(unit *IRProgram) error {
	p := plan.program
	if unit == nil || unit == p || unit.Compiler == nil || unit.Compiler.root != p.Compiler.root ||
		unit.Entry != 0 || len(unit.TestRoots) == 0 || len(p.TestRoots) != 0 || plan.resource != nil {
		return fmt.Errorf("different initialized library and original unit graph")
	}
	if !sameLibraryToolchain(p, unit) {
		return fmt.Errorf("different initialized library and original unit toolchains")
	}
	files, tests := p.Compiler.files, unit.Compiler.files
	manifest, lock := ordinaryCargoPair("go2rust-output")
	if !bytes.Equal(tests["Cargo.toml"], append(manifest, originalTestTarget("")...)) ||
		!bytes.Equal(tests["Cargo.lock"], lock) || len(tests["src/go_test_main.rs"]) == 0 ||
		len(tests["go2rust-original-test-roots.json"]) == 0 || len(files["src/lib.rs"]) == 0 {
		return fmt.Errorf("missing ordinary Cargo library or original unit target")
	}

	// The same checked module, selected import and production source bytes
	// must be represented in both graphs. Test-only dependencies may add
	// other production packages to the augmented graph.
	selected := false
	for _, pkg := range unit.Packages[1:] {
		if pkg.Path == plan.owner.ImportPath && pkg.Source != nil && pkg.Source.Dir == plan.owner.Dir {
			selected = true
		}
	}
	if !selected {
		return fmt.Errorf("different selected library test package")
	}
	byPath := make(map[string]Entry)
	for _, row := range unit.Compiler.manifest {
		if _, found := byPath[row.Go]; found {
			return fmt.Errorf("duplicate unit source: %s", row.Go)
		}
		byPath[row.Go] = row
	}
	production := make(map[string]bool)
	for _, row := range p.Compiler.manifest {
		production[row.Package] = true
		if other, ok := byPath[row.Go]; !ok || other.Role != "production" ||
			other.Package != row.Package || other.SHA256 != row.SHA256 {
			return fmt.Errorf("different library source in original unit graph: %s", row.Go)
		}
		delete(byPath, row.Go)
	}
	for _, row := range unit.Compiler.manifest {
		if _, extra := byPath[row.Go]; extra && row.Role == "production" && production[row.Package] {
			return fmt.Errorf("additional library source in original unit graph: %s", row.Go)
		}
	}
	for name := range files {
		if strings.HasPrefix(name, "unit/") {
			return fmt.Errorf("original unit target already installed")
		}
	}
	for name, data := range tests {
		if name != "Cargo.toml" && name != "Cargo.lock" {
			files["unit/"+name] = data
		}
	}
	files["Cargo.toml"] = append(files["Cargo.toml"], originalTestTarget("unit/")...)
	return nil
}

// Module custody is independent of the maintenance launch policy. Use the
// ordinary loader and its effective build flags for both library graphs.
func loadOrdinaryLibrarySources(src, selector string, modules *typedIRMaintenanceModuleSnapshot) (*IRProgram, error) {
	root, err := filepath.Abs(src)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	*modules, err = typedIRCaptureMaintenanceModules(root)
	if err != nil {
		return nil, err
	}
	p, err := loadTypedIR(root, selector, "omit")
	if err != nil {
		return nil, err
	}
	return p, typedIRRecheckMaintenanceModules(root, modules)
}

// Test variants can add packages and files. Their effective Go driver
// profile and target must still match the production graph.
func sameLibraryToolchain(first, second *IRProgram) bool {
	a, b := first.StockProfile, second.StockProfile
	return a != nil && b != nil && first.IntBits == second.IntBits &&
		a.GoRoot == b.GoRoot && a.GoVersion == b.GoVersion &&
		a.GoOS == b.GoOS && a.GoArch == b.GoArch && a.GoAMD64 == b.GoAMD64 &&
		a.GoFlags == b.GoFlags && a.GoExperiment == b.GoExperiment
}

// A byte recheck alone misses newly selected files. Use the same Go tool
// selection (including build constraints and external test variants) and
// compare the complete ordered package and file identities before rename.
func recheckLibrarySelection(p *IRProgram, selector, mode string) error {
	fresh, err := loadTypedIR(p.Compiler.root, selector, mode)
	if err != nil {
		return err
	}
	if !sameLibraryToolchain(p, fresh) {
		return fmt.Errorf("changed initialized library %s toolchain", mode)
	}
	if !slices.Equal(p.InitPackages, fresh.InitPackages) {
		return fmt.Errorf("changed initialized library %s startup order", mode)
	}
	if len(fresh.Packages) != len(p.Packages) || len(fresh.Files) != len(p.Files) {
		return fmt.Errorf("changed initialized library %s source selection", mode)
	}
	for i, pkg := range p.Packages[1:] {
		other := fresh.Packages[i+1]
		if pkg.Path != other.Path || pkg.Name != other.Name || len(pkg.Files) != len(other.Files) {
			return fmt.Errorf("changed initialized library package: %s", pkg.Path)
		}
		for j, id := range pkg.Files {
			file, now := p.Files[id], fresh.Files[other.Files[j]]
			if file.Path != now.Path || file.Physical != now.Physical || !bytes.Equal(file.Source, now.Source) {
				return fmt.Errorf("changed initialized library source: %s", file.Path)
			}
		}
	}
	return nil
}

// Go decides which files belong in each graph. Bracket those decisions
// with the directory inputs, including files whose build constraints
// could change after enumeration. Ignore test files for production alone.
func libraryCandidates(p, unit *IRProgram) (map[string][sha256.Size]byte, error) {
	dirs := make(map[string]bool)
	for _, graph := range []*IRProgram{p, unit} {
		if graph != nil {
			for _, file := range graph.Files[1:] {
				dirs[filepath.Dir(file.Physical)] = true
			}
		}
	}
	files := make(map[string][sha256.Size]byte)
	for _, dir := range slices.Sorted(maps.Keys(dirs)) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || name[0] == '_' || name[0] == '.' || !strings.HasSuffix(name, ".go") ||
				unit == nil && strings.HasSuffix(name, "_test.go") {
				continue
			}
			path := filepath.Join(dir, name)
			info, err := entry.Info()
			if err != nil {
				return nil, err
			}
			if !info.Mode().IsRegular() {
				return nil, fmt.Errorf("irregular initialized library source: %s", path)
			}
			f, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			h := sha256.New()
			_, err = io.Copy(h, f)
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
			if err != nil {
				return nil, err
			}
			files[path] = [sha256.Size]byte(h.Sum(nil))
		}
	}
	return files, nil
}

func (plan *typedIRInitializedLibraryPlan) checkLibrarySources(modules *typedIRMaintenanceModuleSnapshot, unit *IRProgram, selector string) error {
	p := plan.program
	if err := typedIRRecheckMaintenanceModules(p.Compiler.root, modules); err != nil {
		return err
	}
	before, err := libraryCandidates(p, unit)
	if err != nil {
		return err
	}
	if err := recheckLibrarySelection(p, selector, "omit"); err != nil {
		return err
	}
	if unit != nil {
		if err := recheckLibrarySelection(unit, selector, "unit"); err != nil {
			return err
		}
		if err := unit.checkSourceSnapshot(); err != nil {
			return err
		}
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	if err := typedIRRecheckMaintenanceModules(p.Compiler.root, modules); err != nil {
		return err
	}
	after, err := libraryCandidates(p, unit)
	if err != nil {
		return err
	}
	if !maps.Equal(before, after) {
		return fmt.Errorf("changed initialized library source candidates during package selection")
	}
	return nil
}
