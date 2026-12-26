package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

type checkedScalarInitBody struct {
	symbol      string
	assignments []*ast.AssignStmt
	aggregate   *eagerLiteralAssignment
	retained    *nativeEagerRetainedRegistry
}

type checkedScalarInitTasks struct {
	bodies     map[*ast.FuncDecl]checkedScalarInitBody
	packageFns map[*Package][]string
	dotImports map[*ast.ImportSpec]bool
	stringTrims map[*ast.CallExpr]startupStringTrim
	utf8Calls       map[*ast.CallExpr]*nativeStartupUTF8Binding
	reflectMetadata map[*Package]*readOnlyReflectPackage
	registries map[*types.Var]*eagerLiteralAssignment
	retainedRegistries map[*types.Var]*nativeEagerRetainedRegistry
	retainedInits map[*ast.FuncDecl]*nativeEagerRetainedRegistry
	declarationRegistries map[*types.Var]*eagerLiteralAssignment
	declarationArrays map[*types.Var]*eagerStartupArray
	arrayReads map[*ast.IndexExpr]*eagerStartupArray
	emptyRecordArrays map[*types.Var]*eagerEmptyRecordArray
	emptyArrayRanges map[*ast.RangeStmt]*eagerEmptyRecordArray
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
	return c.planExplicitScalarInitWithNativeCommandIO(order, tests, profileOK, first, process, big, nil)
}

func (c *Compiler) planExplicitScalarInitWithNativeCommandIO(order []*Package, tests string,
	profileOK func() bool, first *checkedStartupImportRefusal, process *preparedBorrowedProcessArgv,
	big *preparedNativeBigIntProgram, commandIO *preparedNativeCommandIO,
) *closedPackageInitPlan {
	var retained []*nativeEagerRetainedRegistry
	if commandIO!=nil&&commandIO.retainedRegistry!=nil{
		retained=commandIO.retainedRegistrySource(c,commandIO.retainedRegistry.graph)
		if len(retained)!=1{return nil}
	}
	return c.planExplicitScalarInitWithRetainedRegistries(order, tests, profileOK, first, process, big, commandIO, retained)
}

// The old entry point has no retained registry offer. A later same-load
// command transaction may supply an already prepared exact graph, still
// subject to every original import and function-effect fence below.
func (c *Compiler) planExplicitScalarInitWithRetainedRegistries(order []*Package, tests string,
	profileOK func() bool, first *checkedStartupImportRefusal, process *preparedBorrowedProcessArgv,
	big *preparedNativeBigIntProgram, commandIO *preparedNativeCommandIO,
	retained []*nativeEagerRetainedRegistry,
) *closedPackageInitPlan {
	if commandIO != nil && (commandIO.compiler != c || commandIO.argv != process) {
		return nil
	}
	if tests != "omit" || big != nil && (big.program == nil || big.shapes == nil ||
		c.heapProfileName != heapMode || big.goRoot == "" || big.goRoot != c.heapGoRoot) {
		return nil
	}
	q := &checkedScalarInitTasks{
		bodies: map[*ast.FuncDecl]checkedScalarInitBody{}, packageFns: map[*Package][]string{},
		dotImports: map[*ast.ImportSpec]bool{}, registries: map[*types.Var]*eagerLiteralAssignment{},
		retainedRegistries: map[*types.Var]*nativeEagerRetainedRegistry{}, retainedInits: map[*ast.FuncDecl]*nativeEagerRetainedRegistry{},
		declarationRegistries: map[*types.Var]*eagerLiteralAssignment{},
		declarationArrays: map[*types.Var]*eagerStartupArray{}, arrayReads: map[*ast.IndexExpr]*eagerStartupArray{},
		emptyRecordArrays: map[*types.Var]*eagerEmptyRecordArray{}, emptyArrayRanges: map[*ast.RangeStmt]*eagerEmptyRecordArray{},
		layouts: map[*types.Named]bool{}, lookups: map[*ast.IndexExpr]*eagerRegistryReaders{},
		ranges: map[*ast.RangeStmt]*eagerRegistryReaders{},
	}
	p := &closedPackageInitPlan{globals: map[*types.Var]bool{}, scalarInitTasks: q}
	if len(retained) != 0 {
		seen := map[*Package]bool{}
		for _, pkg := range order {
			seen[pkg] = true
		}
		for _, registry := range retained {
			if registry == nil || registry.pkg == nil || !seen[registry.pkg] || c.pkgs[registry.pkg.ImportPath] != registry.pkg ||
				!q.addRetainedRegistry(registry) {
				return nil
			}
		}
	}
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
		if c.ownsWholeExternalLiteralStartup(pkg) {
			for _, registry := range q.retainedRegistries {
				if registry.pkg == pkg {
					return nil // neither startup owner may be scheduled twice
				}
			}
			if !c.wallCalendarUTCProfile || c.heapProfileName != heapMode {
				return nil
			}
			// The authenticated whole dependency proves every initializer is
			// a closed literal table, with no explicit init functions. Keep
			// its original table lowering and the final graph recheck; do
			// not schedule those definitions as a runtime initializer twice.
			// Retain the exact empty order unit: the first-slot native
			// dependency observation must still see the full checked order.
			p.units = append(p.units, closedPackageInitUnit{pkg, nil})
			continue
		}
		pending := map[*ast.FuncDecl]*eagerLiteralAssignment{}
		declarationCount := 0
		for _, file := range pkg.Files {
			for _, raw := range file.Decls {
				if decl, ok := raw.(*ast.GenDecl); ok && decl.Tok == token.VAR {
					for _, raw := range decl.Specs {
						spec := raw.(*ast.ValueSpec)
						owned := planEagerScalarMapDeclaration(pkg, spec)
						if owned == nil {
							if array := planEagerStartupArray(pkg, spec); array != nil {
								if q.declarationArrays[array.slot] != nil {
									return nil
								}
								q.declarationArrays[array.slot] = array
								declarationCount++
								for site := range array.reads {
									q.arrayReads[site] = array
								}
							} else if empty := planEagerEmptyRecordArray(pkg, spec); empty != nil {
								if q.emptyRecordArrays[empty.slot] != nil {
									return nil
								}
								q.emptyRecordArrays[empty.slot] = empty
								declarationCount++
								for site := range empty.ranges {
									q.emptyArrayRanges[site] = empty
								}
							}
							continue
						}
						reads := checkedEagerRegistryUses(pkg, owned, nil, false)
						if reads == nil || q.registries[owned.destination] != nil {
							return nil
						}
						q.registries[owned.destination], q.declarationRegistries[owned.destination] = owned, owned
						declarationCount++
						for site := range reads.lookup {
							q.lookups[site] = reads
						}
					}
					continue
				}
				d, _ := raw.(*ast.FuncDecl)
				owned := planEagerLiteralAssignment(pkg, d)
				if owned == nil {
					continue
				}
				reads := checkedEagerRegistryReaders(pkg, d, owned)
				if reads == nil || q.registries[owned.destination] != nil || q.retainedRegistries[owned.destination] != nil {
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
		reflectChecked := false
		var reflectMeta *readOnlyReflectPackage
		for i, file := range pkg.Files {
			name := filepath.Base(c.fs.File(file.Pos()).Name())
			// Go's loader supplies the canonical file presentation order.
			if name != filepath.Base(pkg.GoFiles[i]) || strings.HasSuffix(name, "_test.go") {
				return nil
			}
			if !c.checkExplicitInitComments(pkg, i, file) {
				return nil
			}
			for _, im := range file.Imports {
				if !c.closedInitLocalImport(pkg, im) && !c.checkedStartupFloatPredicateImport(pkg, file, im) &&
					!c.checkedStartupTextErrorImport(pkg, file, im) && !c.checkedStartupLexicalSortImport(pkg, file, im) {
					if b := checkedInitImport(pkg, im); b != nil && b.Imported() != nil && b.Imported().Path() == "reflect" {
						if !reflectChecked {
							reflectMeta = c.prepareReadOnlyReflectPackage(pkg)
							reflectChecked = true
						}
						if reflectMeta != nil && reflectMeta.imports[im] == file {
							if q.reflectMetadata == nil {
								q.reflectMetadata = map[*Package]*readOnlyReflectPackage{}
							}
							q.reflectMetadata[pkg] = reflectMeta
							continue // the whole closed type-metadata profile, not live fields
						}
					}
					if trims := c.prepareStartupScalarStrings(pkg, file, i, im); trims != nil {
						for call, site := range trims {
							if q.stringTrims == nil {
								q.stringTrims = map[*ast.CallExpr]startupStringTrim{}
							}
							q.stringTrims[call] = site
						}
						continue // a complete physical byte-string binding
					}
					if c.checkedStartupBase64Import(pkg, file, i, im) {
						continue // existing emitter owns all uses of this exact binding
					}
					if utf8 := c.prepareNativeStartupUTF8(pkg, file, i, im); utf8 != nil {
						for call := range utf8.calls {
							if q.utf8Calls == nil {
								q.utf8Calls = map[*ast.CallExpr]*nativeStartupUTF8Binding{}
							}
							q.utf8Calls[call] = utf8
						}
						continue // whole physical stock UTF-8 binding, byte input only
					}
					if c.preparedProcessStartupImport(process, pkg, file, im) {
						processImports++
						continue // one exact F or D import; nothing has installed yet
					}
					if commandIO.ownsImport(pkg, file, im) {
						continue // same proposed source/input owner, still no installed effects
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
					if format := c.prepareStartupErrorfImport(pkg, file, im, len(order) != 0 && order[len(order)-1].Name == "main"); format != nil {
						if p.fmtStringers == nil {
							p.fmtStringers = newStartupFmtStringerPlan()
						}
						p.fmtStringers.add(format)
						continue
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
						if retained := q.retainedRegistries[slot]; retained != nil {
							if retained.pkg != pkg || retained.decl != spec || len(spec.Values) != 0 {
								return nil
							}
							p.globals[slot] = true
							continue
						}
						if !explicitInitBuiltinScalar(slot.Type()) && q.declarationArrays[slot] == nil && q.emptyRecordArrays[slot] == nil &&
							(q.registries[slot] == nil || len(spec.Values) != 0 && q.declarationRegistries[slot] == nil) {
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
		declarationRows := map[*types.Var]bool{}
		for _, row := range rows {
			if len(row.destinations) != 1 || !p.globals[row.destinations[0]] || q.retainedRegistries[row.destinations[0]] != nil {
				return nil
			}
			if registry := q.declarationRegistries[row.destinations[0]]; registry != nil {
				if registry.root.source != row.expression || declarationRows[registry.destination] {
					return nil
				}
				declarationRows[registry.destination] = true
				nstores++ // this real checker-scheduled declaration owns a store
				continue
			}
			if array := q.declarationArrays[row.destinations[0]]; array != nil {
				if array.source != ast.Unparen(row.expression) || declarationRows[array.slot] {
					return nil
				}
				declarationRows[array.slot] = true
				nstores++
				continue
			}
			if empty := q.emptyRecordArrays[row.destinations[0]]; empty != nil {
				if empty.source != ast.Unparen(row.expression) || declarationRows[empty.slot] {
					return nil
				}
				declarationRows[empty.slot] = true
				nstores++
				continue
			}
			if !explicitInitScalarValue(pkg, row.expression, p.globals) {
				return nil
			}
		}
		if len(declarationRows) != declarationCount {
			return nil
		}
		p.units = append(p.units, closedPackageInitUnit{pkg, rows})
		for _, file := range pkg.Files {
			singleThread := true
			ast.Inspect(file, func(n ast.Node) bool {
				if !singleThread {
					return false
				}
				switch x := n.(type) {
				case *ast.GoStmt, *ast.SendStmt, *ast.ChanType, *ast.DeferStmt:
					singleThread = false
				case *ast.SelectStmt:
					singleThread = commandIO != nil && commandIO.context.permitsControl(pkg, x)
				case *ast.UnaryExpr:
					singleThread = x.Op != token.ARROW || commandIO != nil && commandIO.context.permitsControl(pkg, x)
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
				if registry := q.retainedInits[d]; registry != nil {
					if body.aggregate != nil || registry.pkg != pkg || !p.globals[registry.slot] {
						return nil
					}
					body.retained = registry
					q.bodies[d] = body
					q.packageFns[pkg] = append(q.packageFns[pkg], body.symbol)
					nstores++
					continue
				}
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
	for _, registry := range q.retainedRegistries {
		if q.bodies[registry.init].retained != registry || !p.globals[registry.slot] {
			return nil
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

// The complete physical binding census may cover stock scalar predicates,
// exact stateless numeric calls, and compile-time constants whose native
// emitters are already available. Unknown calls, retained function values,
// and dot/blank imports still don't establish a startup contract. Exact
// RHS, startup effect and operand order checks remain in force.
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
	qualifier := func(x ast.Expr) *ast.Ident {
		sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if sel == nil {
			return nil
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding {
			return nil
		}
		return base
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.CallExpr:
			if base := qualifier(x.Fun); base != nil &&
				(e.floatPredicate(x) != "" || e.stockFloat64BitCast(x) != "" || e.checkedStartupScalarMathCall(x)) {
				matched[base] = true
			}
		case *ast.SelectorExpr:
			if base := qualifier(x); base != nil && checkedStartupScalarMathConstant(p, x, binding.Imported()) {
				matched[base] = true
			}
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

// These two direct calls reuse the existing ordinary native math emitter.
func (e Emitter) checkedStartupScalarMathCall(call *ast.CallExpr) bool {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "math" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return false
	}
	var in types.BasicKind
	switch f.Name() {
	case "Abs":
		in = types.Float64
	case "Inf":
		in = types.Int
	default:
		return false
	}
	s, _ := f.Type().(*types.Signature)
	return s != nil && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 1 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), types.Typ[in]) &&
		types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64])
}

func checkedStartupScalarMathConstant(p *Package, sel *ast.SelectorExpr, pkg *types.Package) bool {
	obj, _ := p.Info.Uses[sel.Sel].(*types.Const)
	if obj == nil || obj.Pkg() != pkg || pkg.Scope().Lookup(obj.Name()) != obj || p.Info.Types[sel].Value == nil {
		return false
	}
	switch obj.Name() {
	case "MaxFloat64":
		return obj.Type() == types.Typ[types.UntypedFloat] && obj.Val().Kind() == constant.Float
	case "MinInt", "MaxInt":
		return obj.Type() == types.Typ[types.UntypedInt] && obj.Val().Kind() == constant.Int
	}
	return false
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
	if body.retained != nil {
		code := body.retained.emitStore(e, body.retained.assign)
		if code == "" {
			e.reject(d, closedPackageInitFeature+" retained registry lost its installed same-graph provider")
		}
		b.WriteString(code)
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
