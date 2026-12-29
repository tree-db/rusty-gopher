package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

// The archived executable scheduler handles the independent runtime
// root. Reuse that calculation without admitting an archive or treating
// a synthetic test launcher as source.
type typedIROrdinaryStartup struct {
	localOnly  bool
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
	return len(pkg.InitFuncs) != 0 || !pkg.constantInitializers()
}

func (pkg *IRPackage) constantInitializers() bool {
	for _, init := range pkg.InitOrder {
		if init == nil || len(init.Lhs) != 1 || init.Lhs[0] == nil || pkg.Source == nil || pkg.Source.Info == nil {
			return false
		}
		if _, scalar := init.Lhs[0].Type().Underlying().(*types.Basic); !scalar || pkg.Source.Info.Types[init.Rhs].Value == nil {
			return false
		}
	}
	return true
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

// Like cmd/go, process boolean assignments in order, including repeats.
func typedIRRaceGoFlags(flags string) (bool, error) {
	var race bool
	_, err := typedIRVisitGoFlags(flags, func(word string) (bool, error) {
		name, value, explicit := strings.Cut(word, "=")
		if name != "-race" && name != "--race" {
			return false, nil
		}
		if !explicit {
			race = true
			return false, nil
		}
		var err error
		race, err = strconv.ParseBool(value)
		return false, err
	})
	return race, err
}

// Checked local commands can establish every task without reading an
// archive. Try this before consulting any cache helper for a second list.
func (p *IRProgram) bindSourceStartup(selection *typedIRTestSelection, profile typedIRGoEnvironment) bool {
	plainRace := profile.GOFLAGS == "-race" && profile.CGO_ENABLED == "1" && profile.GOOS == "linux" && profile.GOARCH == "amd64"
	if selection != nil || p.ordinaryStartup != nil || p.archiveSource != nil || profile.GOFLAGS != "" && !plainRace {
		return false
	}
	order, ok := p.localCommandStartup()
	if !ok {
		return false
	}
	p.ordinaryStartup, p.InitPackages = &typedIROrdinaryStartup{localOnly: true}, order
	return true
}

func (p *IRProgram) bindOrdinaryStartup(input []typedIRSelectedListPackage, selection *typedIRTestSelection, profile typedIRGoEnvironment, probe *exec.Cmd) error {
	race, err := typedIRRaceGoFlags(profile.GOFLAGS)
	if err != nil {
		return err
	}
	race = race && profile.CGO_ENABLED == "1" && profile.GOOS == "linux" && profile.GOARCH == "amd64"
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
		if race && row.Standard && row.Goroot && (id == "runtime/cgo" || id == "runtime/race") && len(row.CgoFiles) != 0 {
			row.Imports = slices.DeleteFunc(slices.Clone(row.Imports), func(path string) bool { return path == "C" })
		}
		direct, err := typedIRArchivedDirect(row, s.rows)
		if err != nil {
			return err
		}
		s.edges[id] = direct
	}
	// Libraries have no executable launcher or linker-only race roots.
	if race && s.launcher != "" {
		if err := s.projectRaceDependencies(); err != nil {
			return err
		}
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
	if s.localOnly {
		if order, ok := p.localCommandStartup(); ok {
			return order, nil
		}
		return nil, fmt.Errorf("different ordinary source-only startup graph")
	}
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

// A source-only command has no stock task that can postpone a sibling.
// Propagate the compiler's forwarding tasks in dependency order, then
// apply encoded linker priorities. Never infer an uncertain initializer.
func (p *IRProgram) localCommandStartup() ([]IRPackageID, bool) {
	if p.Entry == 0 || int(p.Entry) >= len(p.Symbols) || len(p.TestRoots) != 0 || p.StockProfile == nil {
		return nil, false
	}
	main := p.SourcePackage(p.Symbols[p.Entry].Package)
	if main == nil || main.Type == nil || main.Type.Name() != "main" {
		return nil, false
	}
	launcher := main.Type.Path()
	ids := make(map[string]IRPackageID)
	edges := make(map[string][]string)
	for j := 1; j < len(p.Packages); j++ {
		pkg := &p.Packages[j]
		if pkg.ID != IRPackageID(j) || pkg.Source == nil || pkg.Source.Type == nil || pkg.Path == "" || pkg.Source.Type.Path() != pkg.Path || ids[pkg.Path] != 0 || p.packageIDs[pkg.Source.Type] != pkg.ID {
			return nil, false
		}
		ids[pkg.Path] = pkg.ID
		edges[pkg.Path] = nil
		for _, dep := range pkg.Source.Type.Imports() {
			if p.packageIDs[dep] == 0 {
				return nil, false
			}
			edges[pkg.Path] = append(edges[pkg.Path], dep.Path())
		}
	}
	members, err := typedIRArchivedReachable(launcher, edges)
	if err != nil || len(members) != len(ids) {
		return nil, false
	}
	for _, name := range []string{"src/cmd/link/internal/ld/inittask.go", "src/cmd/compile/internal/pkginit/init.go", "src/cmd/internal/objabi/path.go"} {
		digest := typedIRExecutableInitPins[name]
		if digest == "" {
			digest = typedIRArchivedRuntimeRootPins[name]
		}
		raw, err := externalSourceReadCache(p.StockProfile.GoRoot, name, 512<<10)
		if err != nil || externalSHA(raw) != digest {
			return nil, false
		}
	}
	initial, err := typedIRArchivedLexicalOrder(members, edges)
	if err != nil {
		return nil, false
	}
	priorities := make(map[string]string)
	for _, name := range initial {
		pkg := &p.Packages[ids[name]]
		task := name == launcher
		for _, dep := range edges[name] {
			task = task || priorities[dep] != ""
		}
		for _, init := range pkg.InitFuncs {
			fn := p.Function(init)
			if fn == nil || fn.Body == nil || fn.Package != pkg.ID {
				return nil, false
			}
			// The compiler elides empty init bodies, including lowered
			// empty blocks. Only rely on unmistakable executable code.
			for _, stmt := range fn.Body.List {
				switch stmt.(type) {
				case *ast.AssignStmt, *ast.IncDecStmt, *ast.ExprStmt:
					task = true
				}
			}
			if !task && len(fn.Body.List) != 0 {
				return nil, false
			}
		}
		if task {
			priorities[name] = typedIRNativeInitExpectedSymbol(name, launcher)
		} else if !pkg.constantInitializers() {
			return nil, false
		}
	}
	order, err := typedIRArchivedStartupOrder(members, edges, priorities)
	if err != nil {
		return nil, false
	}
	out := make([]IRPackageID, 0, len(order))
	for _, name := range order {
		out = append(out, ids[name])
	}
	return out, true
}

// The race driver adds stock roots to the linker's Deps. Neither is
// an import of runtime or main. Check their full closure and retain
// every shared dependency. A linker root that could reach local code
// cannot use this projection.
func (s *typedIROrdinaryStartup) projectRaceDependencies() error {
	union := make(map[string]bool)
	for _, root := range []string{"runtime", s.launcher} {
		reach, err := typedIRArchivedReachable(root, s.edges)
		if err != nil {
			return err
		}
		for id := range reach {
			union[id] = true
		}
	}
	for _, root := range []string{"runtime/cgo", "runtime/race"} {
		if union[root] && len(s.rows[root].CgoFiles) != 0 {
			return fmt.Errorf("race driver dependency also imported from source: %s", root)
		}
	}
	if len(union) == len(s.rows) {
		return nil
	}
	complete := make(map[string]bool)
	for id := range union {
		complete[id] = true
	}
	for _, root := range []string{"runtime/cgo", "runtime/race"} {
		reach, err := typedIRArchivedReachable(root, s.edges)
		if err != nil {
			return err
		}
		for id := range reach {
			row := s.rows[id]
			if row.ImportPath != id || !row.Standard || !row.Goroot || !row.DepOnly || row.Module != nil || row.ForTest != "" || s.logical[id] != "" {
				return fmt.Errorf("unproved race linker owner: %s", id)
			}
			complete[id] = true
		}
	}
	main := s.rows[s.launcher]
	if len(complete) != len(s.rows) || !typedIRArchivedExactDeps(main, complete) {
		return fmt.Errorf("different race linker dependency closure")
	}
	main.Deps = slices.DeleteFunc(slices.Clone(main.Deps), func(id string) bool { return !union[id] })
	s.rows[s.launcher] = main
	for id := range s.rows {
		if !union[id] {
			delete(s.rows, id)
			delete(s.edges, id)
		}
	}
	return nil
}
