package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

type checkedScalarInitBody struct {
	symbol      string
	assignments []*ast.AssignStmt
	aggregate   *eagerLiteralAssignment
}

type checkedScalarInitTasks struct {
	bodies     map[*ast.FuncDecl]checkedScalarInitBody
	packageFns map[*Package][]string
	dotImports map[*ast.ImportSpec]bool
	registries map[*types.Var]*eagerLiteralAssignment
	layouts    map[*types.Named]bool
	lookups    map[*ast.IndexExpr]*eagerRegistryReaders
	ranges     map[*ast.RangeStmt]*eagerRegistryReaders
}

// This startup slice runs the original declarations and each explicit init
// body, not a precomputed final value. Closed, single-threaded command
// graphs may select scalar slots and finitely constructed map registries
// whose complete header use is proved.
func (c *Compiler) planExplicitScalarInit(order []*Package, tests string, profileOK func() bool) *closedPackageInitPlan {
	return c.planExplicitScalarInitObserving(order, tests, profileOK, nil)
}

// Keep the first rejected typed import for a verified eager registry graph.
// The legacy fallback only knows that the explicit init body wasn't picked;
// it cannot describe why the already recognized registry was not admitted.
type checkedStartupImportRefusal struct {
	pos       token.Pos
	pkg, path string
}

func (c *Compiler) planExplicitScalarInitObserving(order []*Package, tests string,
	profileOK func() bool, first *checkedStartupImportRefusal) *closedPackageInitPlan {
	return c.planExplicitScalarInitWithProcess(order, tests, profileOK, first, nil)
}

func (c *Compiler) planExplicitScalarInitWithProcess(order []*Package, tests string,
	profileOK func() bool, first *checkedStartupImportRefusal, process *preparedBorrowedProcessArgv) *closedPackageInitPlan {
	return c.planExplicitScalarInitWithNative(order, tests, profileOK, first, process, nil)
}

// A provisional BigInt import is a physical binding from the completed
// provider ticket, not a package-name allowance. The rest of the original
// initializer, import and effect fences remain in this same scheduler.
func (c *Compiler) planExplicitScalarInitWithNative(order []*Package, tests string,
	profileOK func() bool, first *checkedStartupImportRefusal, process *preparedBorrowedProcessArgv,
	big *preparedNativeBigIntProgram) *closedPackageInitPlan {
	if tests != "omit" || big != nil && (big.program == nil || big.shapes == nil ||
		c.heapProfileName != heapMode || big.goRoot == "" || big.goRoot != c.heapGoRoot) {
		return nil
	}
	q := &checkedScalarInitTasks{
		bodies: map[*ast.FuncDecl]checkedScalarInitBody{}, packageFns: map[*Package][]string{},
		dotImports: map[*ast.ImportSpec]bool{}, registries: map[*types.Var]*eagerLiteralAssignment{},
		layouts: map[*types.Named]bool{}, lookups: map[*ast.IndexExpr]*eagerRegistryReaders{},
		ranges: map[*ast.RangeStmt]*eagerRegistryReaders{},
	}
	p := &closedPackageInitPlan{globals: map[*types.Var]bool{}, scalarInitTasks: q}
	nstores, processImports, bigImports := 0, 0, 0
	var borrowedFormat *borrowedProcessConsolePlan
	if process != nil && process.pinned && process.compiler == c && c.heapProfileName == heapMode {
		borrowedFormat = process.checkedProcessConsole()
	}
	fmtPinned := false
	for _, pkg := range order {
		if pkg.ForTest != "" || c.testOnly[pkg.ImportPath] || len(pkg.Files) == 0 || len(pkg.GoFiles) != len(pkg.Files) {
			return nil
		}
		pending := map[*ast.FuncDecl]*eagerLiteralAssignment{}
		for _, file := range pkg.Files {
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				owned := planEagerLiteralAssignment(pkg, d)
				if owned == nil {
					continue
				}
				reads := checkedEagerRegistryReaders(pkg, d, owned)
				if reads == nil || q.registries[owned.destination] != nil {
					return nil
				}
				pending[d], q.registries[owned.destination] = owned, owned
				for _, n := range owned.records {
					q.layouts[n] = true
				}
				for x := range reads.lookup {
					q.lookups[x] = reads
				}
				for x := range reads.ranges {
					q.ranges[x] = reads
				}
			}
		}
		for i, file := range pkg.Files {
			name := filepath.Base(c.fs.File(file.Pos()).Name())
			// Go's loader supplies the canonical file presentation order.
			if name != filepath.Base(pkg.GoFiles[i]) || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			for _, group := range file.Comments {
				for _, cm := range group.List {
					if strings.HasPrefix(cm.Text, "//go:") || strings.HasPrefix(cm.Text, "//line ") || strings.HasPrefix(cm.Text, "/*line ") {
						return nil
					}
				}
			}
			for _, im := range file.Imports {
				if !c.closedInitLocalImport(pkg, im) && !c.checkedStartupFloatPredicateImport(pkg, file, im) {
					if c.preparedProcessStartupImport(process, pkg, file, im) {
						processImports++
						continue // one exact F or D import; nothing has installed yet
					}
					if c.preparedProcessIOTypeImport(process, pkg, file, im) {
						continue // exact typed io declarations; no process role or call permission
					}
					if borrowedFormat.ownsFormatImport(pkg, file, im) {
						if !fmtPinned {
							fmtPinned = pinnedBorrowedFormatSources(c.heapGoRoot)
						}
						if !fmtPinned {
							return nil
						}
						continue // exact scalar Format and shared stdout, no further fmt use
					}
					if big != nil && big.program.checkedImport(pkg, file, im) {
						bigImports++
						continue
					}
					if first != nil && len(q.registries) != 0 {
						if binding := checkedInitImport(pkg, im); binding != nil {
							*first = checkedStartupImportRefusal{im.Pos(), pkg.ImportPath, binding.Imported().Path()}
						}
					}
					return nil
				}
				if im.Name != nil && im.Name.Name == "." {
					// go/types has already resolved each unqualified object
					// to its exact origin package. Never enable a stock
					// or otherwise unselected dot import.
					q.dotImports[im] = true
				}
			}
			for _, raw := range file.Decls {
				d, ok := raw.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, item := range d.Specs {
					spec := item.(*ast.ValueSpec)
					for _, id := range spec.Names {
						if id.Name == "_" && len(spec.Values) == 0 {
							continue
						}
						slot, _ := pkg.Info.Defs[id].(*types.Var)
						if id.Name == "_" || slot == nil || slot.Pkg() != pkg.Type || slot.Parent() != pkg.Type.Scope() {
							return nil
						}
						if !explicitInitBuiltinScalar(slot.Type()) &&
							(q.registries[slot] == nil || len(spec.Values) != 0) {
							return nil
						}
						p.globals[slot] = true
					}
				}
			}
		}
		rows, err := checkedPackageInitialization(pkg.Type, pkg.Info)
		if err != nil {
			return nil
		}
		for _, row := range rows {
			if len(row.destinations) != 1 || !p.globals[row.destinations[0]] ||
				!explicitInitScalarValue(pkg, row.expression, p.globals) {
				return nil
			}
		}
		p.units = append(p.units, closedPackageInitUnit{pkg, rows})
		for _, file := range pkg.Files {
			singleThread := true
			ast.Inspect(file, func(n ast.Node) bool {
				if !singleThread {
					return false
				}
				switch x := n.(type) {
				case *ast.GoStmt, *ast.SendStmt, *ast.SelectStmt, *ast.ChanType, *ast.DeferStmt:
					singleThread = false
				case *ast.UnaryExpr:
					singleThread = x.Op != token.ARROW
				case *ast.CallExpr:
					if id, _ := ast.Unparen(x.Fun).(*ast.Ident); id != nil &&
						pkg.Info.ObjectOf(id) == types.Universe.Lookup("recover") {
						singleThread = false
					}
					p.terminalStringPanic = p.terminalStringPanic || ordinaryPackageInitStringPanic(pkg.Info, x)
				}
				return singleThread
			})
			if !singleThread {
				return nil
			}
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d == nil || d.Recv != nil || d.Name.Name != "init" {
					continue
				}
				if d.Body == nil {
					return nil
				}
				body := checkedScalarInitBody{symbol: fmt.Sprintf("__rg_scalar_init_%d", len(q.packageFns[pkg])), aggregate: pending[d]}
				if body.aggregate != nil {
					if !p.globals[body.aggregate.destination] {
						return nil
					}
					q.bodies[d] = body
					q.packageFns[pkg] = append(q.packageFns[pkg], body.symbol)
					nstores++
					continue
				}
				for _, s := range d.Body.List {
					a, _ := s.(*ast.AssignStmt)
					if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
						return nil
					}
					id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
					if id == nil {
						return nil
					}
					dst, _ := pkg.Info.ObjectOf(id).(*types.Var)
					if dst == nil || dst.Pkg() != pkg.Type || !p.globals[dst] ||
						!explicitInitScalarValue(pkg, a.Rhs[0], p.globals) {
						return nil
					}
					body.assignments = append(body.assignments, a)
					nstores++
				}
				q.bodies[d] = body
				q.packageFns[pkg] = append(q.packageFns[pkg], body.symbol)
			}
		}
	}
	if nstores == 0 || process != nil && processImports != 2 ||
		big != nil && (bigImports == 0 || bigImports != len(big.program.imports)) {
		return nil
	}
	if !profileOK() {
		fail(closedPackageInitFeature, "explicit scalar init tasks require stock Go 1.26.3 Linux/amd64 v1, empty GOEXPERIMENT and GOFLAGS")
	}
	return p
}

// Reuse existing opaque stock binary64 predicates, whose values do not
// read Go package state. The complete typed qualifier census is required;
// neither an unknown call, a function value nor a dot/blank import is a
// startup contract. Startup still requires total literal RHSs and retains
// the exact existing order/float checks at the original production calls.
func (c *Compiler) checkedStartupFloatPredicateImport(p *Package, file *ast.File, im *ast.ImportSpec) bool {
	if !c.standardMathPredicates || c.pkgs["math"] != nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return false
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Imported().Path() != "math" {
		return false
	}
	matched := map[*ast.Ident]bool{}
	e := Emitter{c: c, p: p}
	ast.Inspect(file, func(node ast.Node) bool {
		call, _ := node.(*ast.CallExpr)
		if call == nil {
			return true
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel == nil {
			return true
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base != nil && p.Info.Uses[base] == binding && e.floatPredicate(call) != "" {
			matched[base] = true
		}
		return true
	})
	for id, use := range p.Info.Uses {
		if use == binding && !matched[id] {
			return false
		}
	}
	return len(matched) != 0
}

func explicitInitBuiltinScalar(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && genericScalar(b)
}

func explicitInitScalarValue(p *Package, expr ast.Expr, slots map[*types.Var]bool) bool {
	x := ast.Unparen(expr)
	if tv := p.Info.Types[x]; tv.Value != nil {
		return explicitInitBuiltinScalar(types.Default(tv.Type))
	}
	id, _ := x.(*ast.Ident)
	if id == nil {
		return false
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v != nil && v.Pkg() == p.Type && slots[v]
}

func (e Emitter) explicitScalarInitBody(d *ast.FuncDecl) (string, string) {
	p := e.c.closedPackageInit
	if p == nil || p.scalarInitTasks == nil {
		return "", ""
	}
	body, ok := p.scalarInitTasks.bodies[d]
	if !ok {
		return "", ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "pub(crate) fn %s() {\n", body.symbol)
	if body.aggregate != nil {
		b.WriteString(e.emitEagerLiteralStore(body.aggregate))
	}
	for _, a := range body.assignments {
		// Borrow the real slot only after evaluating this RHS. The earlier
		// variable initializers and init siblings remain observable.
		code := e.closedInitAssignment(a)
		if code == "" {
			e.reject(a, closedPackageInitFeature+" lost an explicit startup store")
		}
		b.WriteString(code)
	}
	b.WriteString("}\n")
	return b.String(), body.symbol
}

func (c *Compiler) checkedEagerRegistryStartup() *checkedScalarInitTasks {
	if c == nil || c.closedPackageInit == nil {
		return nil
	}
	return c.closedPackageInit.scalarInitTasks
}

func (c *Compiler) eagerStartupRecord(t types.Type) *types.Named {
	p := c.checkedEagerRegistryStartup()
	if p == nil || t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if p.layouts[n] {
		return n
	}
	return nil
}

func (e Emitter) eagerStartupSlice(q *types.Slice) bool {
	if q == nil {
		return false
	}
	p, _ := types.Unalias(q.Elem()).(*types.Pointer)
	return p != nil && e.c.eagerStartupRecord(p.Elem()) != nil
}

// Layout lookup may unalias a value type. Producing a Rust type declaration
// must not: only the original nominal declaration owns a struct definition
// and the existing Go alias gate still governs every alias type declaration.
func (c *Compiler) eagerStartupRecordDecl(o types.Object) *types.Named {
	name, _ := o.(*types.TypeName)
	if name == nil || name.IsAlias() {
		return nil
	}
	n := c.eagerStartupRecord(name.Type())
	if n == nil || n.Obj() != name {
		return nil
	}
	return n
}
