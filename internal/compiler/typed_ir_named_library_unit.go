package compiler

import (
	"bytes"
	"fmt"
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
	for _, row := range p.Compiler.manifest {
		if other, ok := byPath[row.Go]; !ok || other.Role != "production" ||
			other.Package != row.Package || other.SHA256 != row.SHA256 {
			return fmt.Errorf("different library source in original unit graph: %s", row.Go)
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

func (plan *typedIRInitializedLibraryPlan) checkLibrarySources(modules *typedIRMaintenanceModuleSnapshot, unit *IRProgram) error {
	p := plan.program
	if err := typedIRRecheckMaintenanceModules(p.Compiler.root, modules); err != nil {
		return err
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return err
	}
	if unit != nil {
		return unit.checkSourceSnapshot()
	}
	return nil
}
