package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type stockSelection struct {
	root    string
	version string
	want    map[string]bool // explicit original import paths, not user-provided remappings
}

func newStockSelection(root, selector string, dependencies []string) *stockSelection {
	return newStockSelectionWithDriver(root, selector, dependencies, func(args ...string) *exec.Cmd {
		cmd := exec.Command("go", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOWORK=off")
		return cmd
	})
}

func newStockSelectionWithDriver(root, selector string, dependencies []string, driver func(...string) *exec.Cmd) *stockSelection {
	if selector == "" || selector == "." {
		fail("stdlib-graph", "select one stock library directory, e.g. --package ./go/version")
	}
	cmd := driver("env", "GOROOT", "GOVERSION")
	out, err := cmd.Output()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(lines) != 2 {
		fail("stdlib-graph", "cannot establish the selected Go toolchain root")
	}
	goroot, err := filepath.EvalSymlinks(filepath.Join(lines[0], "src"))
	if err != nil || root != goroot {
		fail("stdlib-graph", "source must be precisely the selected GOROOT/src directory")
	}
	if lines[1] != "go1.26.3" {
		fail("stdlib-graph", "stock standard graph requires Go 1.26.3")
	}
	s := &stockSelection{root: root, version: lines[1], want: map[string]bool{}}
	for _, name := range append([]string{strings.TrimPrefix(selector, "./")}, dependencies...) {
		if name == "" || name == "." || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "\\ :") ||
			filepath.IsAbs(name) || filepath.ToSlash(filepath.Clean(name)) != name || strings.Contains(name, "...") {
			fail("stdlib-graph", "expected one clean standard import path: "+name)
		}
		if s.want[name] {
			fail("stdlib-graph", "duplicate explicit standard library package: "+name)
		}
		s.want[name] = true
	}
	return s
}

// Do not translate the everything-under-GOROOT dependency graph. Standard
// library export data remains available to the Go checker; only these
// selected, actual source packages receive Rust counterparts.
func (s *stockSelection) includes(p GoPackage) bool {
	if !s.want[p.ImportPath] {
		return false
	}
	if !p.Standard || !p.Goroot || p.Dir != filepath.Join(s.root, filepath.FromSlash(p.ImportPath)) {
		fail("stdlib-graph", "not the original standard package directory: "+p.ImportPath)
	}
	return true
}

func (s *stockSelection) finish(c *Compiler, primary *Package) {
	if primary == nil {
		fail("stdlib-graph", "selected standard library package was not loaded")
	}
	seen := map[string]bool{}
	var visit func(*Package)
	visit = func(p *Package) {
		if p == nil || seen[p.ImportPath] {
			return
		}
		seen[p.ImportPath] = true
		for _, imp := range p.Type.Imports() {
			visit(c.pkgs[imp.Path()])
		}
	}
	visit(primary)
	exact := make([]string, 0, len(s.want))
	for k := range s.want {
		exact = append(exact, k)
	}
	sort.Strings(exact)
	var sources []string
	for _, k := range exact {
		if !seen[k] {
			fail("stdlib-graph", "explicit standard dependency is not reachable: "+k)
		}
		sources = append(sources, quote(k))
	}
	c.files["go2rust-stock-stdlib.json"] = []byte("{\"go\":" + quote(s.version) + ",\"packages\":[" + strings.Join(sources, ",") + "]}\n")
}
