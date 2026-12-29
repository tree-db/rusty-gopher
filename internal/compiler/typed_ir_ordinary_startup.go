package compiler

import (
	"fmt"
	"go/types"
	"os/exec"
	"slices"
)

// The archived executable scheduler handles the independent runtime
// root. Reuse that calculation without admitting an archive or treating
// a synthetic test launcher as source.
type typedIROrdinaryStartup struct {
	rows       map[string]typedIRSelectedListPackage
	edges      map[string][]string
	launcher   string
	library    string
	logical    map[string]string
	priorities map[string]string
}

// A checked constant stored in its own scalar package variable cannot
// observe sibling startup. Keep the package in the import graph and in
// emitted code. Only the need for executable ordering can be elided.
func (pkg *IRPackage) needsStartupOrder() bool {
	if len(pkg.InitFuncs) != 0 {
		return true
	}
	for _, init := range pkg.InitOrder {
		if init == nil || len(init.Lhs) != 1 || init.Lhs[0] == nil || pkg.Source == nil || pkg.Source.Info == nil {
			return true
		}
		if _, scalar := init.Lhs[0].Type().Underlying().(*types.Basic); !scalar || pkg.Source.Info.Types[init.Rhs].Value == nil {
			return true
		}
	}
	return false
}

// A chain of source initializers has only one observable order, even
// when the linker interleaves stock tasks. Check each consecutive pair
// for transitive dependence before paying for export inspection.
func (p *IRProgram) needsExecutableStartup() bool {
	var previous IRPackageID
	for _, id := range p.InitPackages {
		pkg := &p.Packages[id]
		if !pkg.needsStartupOrder() {
			continue
		}
		if previous != 0 {
			seen := map[IRPackageID]bool{}
			pending := []IRPackageID{id}
			for len(pending) > 0 && !seen[previous] {
				next := pending[len(pending)-1]
				pending = pending[:len(pending)-1]
				if seen[next] {
					continue
				}
				seen[next] = true
				for _, dep := range p.Packages[next].Source.Type.Imports() {
					if local := p.packageIDs[dep]; local != 0 {
						pending = append(pending, local)
					}
				}
			}
			if !seen[previous] {
				return true
			}
		}
		previous = id
	}
	return false
}

func (p *IRProgram) bindOrdinaryStartup(input []typedIRSelectedListPackage, selection *typedIRTestSelection, profile typedIRGoEnvironment, probe *exec.Cmd) error {
	if profile.GOCACHEPROG != "" || p.ordinaryStartup != nil || p.archiveSource != nil || profile.GOVERSION != "go1.26.3" {
		return fmt.Errorf("ordinary executable requires the pinned Go task graph")
	}
	for name, digest := range typedIRArchivedRuntimeRootPins {
		raw, err := externalSourceReadCache(profile.GOROOT, name, 512<<10)
		if err != nil || externalSHA(raw) != digest {
			return fmt.Errorf("different pinned Go executable startup source: %s", name)
		}
	}
	s := &typedIROrdinaryStartup{rows: make(map[string]typedIRSelectedListPackage), edges: make(map[string][]string), logical: make(map[string]string)}
	if selection != nil {
		s.launcher = selection.base + ".test"
	}
	for _, row := range input {
		id := row.ImportPath
		if !row.Standard || !row.Goroot {
			if selection != nil {
				if id != s.launcher {
					// The unaugmented copy may be listed but does not belong to the binary.
					if selection.logical[id] == "" {
						continue
					}
					s.logical[id] = selection.logical[id]
				}
			} else {
				if !row.DepOnly {
					if s.launcher != "" || s.library != "" {
						return fmt.Errorf("multiple selected ordinary startup roots")
					}
					if row.Name == "main" {
						s.launcher = id
					} else {
						s.library = id
					}
				}
				s.logical[id] = id
			}
		}
		s.rows[id] = row
	}
	if s.library == "" && (s.launcher == "" || s.rows[s.launcher].ImportPath != s.launcher) {
		return fmt.Errorf("missing ordinary executable launcher")
	}
	for _, row := range input {
		id := row.ImportPath
		if _, ok := s.rows[id]; !ok {
			continue
		}
		direct, err := typedIRArchivedDirect(row, s.rows)
		if err != nil {
			return err
		}
		s.edges[id] = direct
	}
	canonical := func(id string) string {
		if name := s.logical[id]; name != "" {
			return name
		}
		return id
	}
	tasks, err := typedIRSelectedInitTasks(s.rows, s.edges, s.launcher, canonical, profile, probe)
	if err != nil {
		return err
	}
	s.priorities = tasks
	order, err := s.project(p)
	if err != nil {
		return err
	}
	p.ordinaryStartup, p.InitPackages = s, order
	return nil
}

func (s *typedIROrdinaryStartup) orderedPackages() ([]string, error) {
	if s.library != "" {
		root := s.rows[s.library]
		if s.launcher != "" || root.ImportPath != s.library || root.Name == "main" || root.DepOnly || root.Standard || root.ForTest != "" {
			return nil, fmt.Errorf("different selected ordinary library startup root")
		}
		closure, err := typedIRArchivedReachable(s.library, s.edges)
		if err != nil || len(closure) != len(s.rows) || !typedIRArchivedExactDeps(root, closure) {
			return nil, fmt.Errorf("different ordinary library startup dependencies")
		}
		return typedIRArchivedStartupOrder(closure, s.edges, s.priorities)
	}
	roots, err := typedIRArchivedRuntimeRootPlanWithPriorities(s.rows, s.edges, s.launcher, s.priorities)
	if err != nil {
		return nil, err
	}
	return roots.EffectiveOrder, nil
}

func (s *typedIROrdinaryStartup) project(p *IRProgram) ([]IRPackageID, error) {
	orderIDs, err := s.orderedPackages()
	if err != nil {
		return nil, err
	}
	local := make(map[string]IRPackageID)
	for index := 1; index < len(p.Packages); index++ {
		pkg := &p.Packages[index]
		if pkg.Path == "" || local[pkg.Path] != 0 || pkg.Source.Type.Path() != pkg.Path {
			return nil, fmt.Errorf("different ordinary executable source path")
		}
		local[pkg.Path] = pkg.ID
	}
	var order []IRPackageID
	seen := make(map[IRPackageID]bool)
	for _, actual := range orderIDs {
		name, ok := s.logical[actual]
		if !ok {
			continue
		}
		id := local[name]
		if id == 0 || seen[id] {
			return nil, fmt.Errorf("different ordinary executable owner: %s", actual)
		}
		imports := p.Packages[id].Source.Type.Imports()
		deps := s.edges[actual]
		if len(imports) != len(deps) {
			return nil, fmt.Errorf("different ordinary executable import count: %s", actual)
		}
		for _, dep := range imports {
			path := dep.Path()
			if x := p.packageIDs[dep]; x != 0 && !seen[x] {
				return nil, fmt.Errorf("unordered ordinary executable dependency: %s", path)
			}
			if !slices.ContainsFunc(deps, func(to string) bool { return s.logical[to] == path || s.logical[to] == "" && to == path }) {
				return nil, fmt.Errorf("different ordinary executable dependency: %s", path)
			}
		}
		seen[id] = true
		order = append(order, id)
	}
	if len(order) != len(local) {
		return nil, fmt.Errorf("incomplete ordinary executable startup projection")
	}
	return order, nil
}
