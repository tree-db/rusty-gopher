package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// checkedPackageInitializer is one typed initializer expression and all its
// destinations, in Go's initialization order. In particular, neither a blank
// destination nor one component of a tuple can be dropped before evaluation.
// Declarations without an initializer are not included: they start at zero.
type checkedPackageInitializer struct {
	destinations []*types.Var
	expression   ast.Expr
}

func checkedPackageInitialization(pkg *types.Package, info *types.Info) ([]checkedPackageInitializer, error) {
	if pkg == nil || info == nil {
		return nil, fmt.Errorf("missing checked package initialization")
	}
	out := make([]checkedPackageInitializer, 0, len(info.InitOrder))
	seen := make(map[*types.Var]bool)
	for _, element := range info.InitOrder {
		if element == nil || element.Rhs == nil || len(element.Lhs) == 0 {
			return nil, fmt.Errorf("incomplete checked package initializer")
		}
		for _, dst := range element.Lhs {
			if dst == nil {
				return nil, fmt.Errorf("missing checked package initializer destination")
			}
			if dst.Name() == "_" {
				continue // preserve an effectful blank destination in the expression
			}
			if dst.Pkg() != pkg || dst.Parent() != pkg.Scope() || seen[dst] {
				return nil, fmt.Errorf("unexpected checked package initializer destination: %s", dst.Name())
			}
			seen[dst] = true
		}
		out = append(out, checkedPackageInitializer{
			destinations: append([]*types.Var(nil), element.Lhs...),
			expression:   element.Rhs,
		})
	}
	return out, nil
}

type closedPackageInitUnit struct {
	pkg          *Package
	initializers []checkedPackageInitializer
}

type closedPackageInitPlan struct {
	literalInits        map[*Package]*ast.FuncDecl
	terminalStringPanic bool
	stockTestOnly       bool
	testFixtures        map[*types.Var]bool
	units               []closedPackageInitUnit
	globals             map[*types.Var]bool
	methodInitializers  map[*ast.CallExpr]*directScalarMethodExpression
	effectInitializers  map[*ast.CallExpr]*boundedScalarEffectIIFE
	scalarInitTasks     *checkedScalarInitTasks
	fmtStringers        *startupFmtStringerPlan
}

const closedPackageInitFeature = "closed-package-init"

// This first executable slice deliberately keeps Go's mutable variables on the
// command/test thread. It cannot become the ABI of a library or of a program
// that may move the same Go variable to a different OS thread.
func (c *Compiler) planClosedPackageInitialization(tests string) {
	c.planClosedPackageInitializationWithProfile(tests, c.literalNumericProfile)
}

func (c *Compiler) planClosedPackageInitializationWithProfile(tests string, literalProfile func() bool) {
	stockUnit := tests == namedStockUnitMode && c.namedStockTestMode && len(c.pkgs) == 1
	var command *Package
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" {
			continue
		}
		if command != nil {
			fail(closedPackageInitFeature, "requires exactly one selected command entry")
		}
		command = p
	}
	if stockUnit && command == nil {
		command = c.pkgs[c.keys()[0]]
		c.retainClosedStockTestGraph(command)
	}
	if command == nil || !stockUnit && command.Type.Scope().Lookup("main") == nil {
		fail(closedPackageInitFeature, "requires a runnable command; library globals are not admitted")
	}
	multi := len(c.pkgs) > 1
	if multi && tests != "omit" {
		fail(closedPackageInitFeature, "the closed dependency profile requires omitted tests")
	}
	order := c.closedInitPackageOrder(command)
	if plan := c.literalInitSequence(order, command, tests, literalProfile); plan != nil {
		c.closedPackageInit = plan
		return
	}
	var explicitImport checkedStartupImportRefusal
	process := c.prepareClosedProcessCommand(tests)
	c.checkWholeNativeCommandFirstGate(order, command, tests, literalProfile, process)
	if plan := c.planExplicitScalarInitWithProcess(order, tests, literalProfile, &explicitImport, process); plan != nil {
		c.closedPackageInit = plan
		for _, unit := range plan.units {
			e := Emitter{c: c, p: unit.pkg}
			for _, f := range unit.pkg.Files {
				e.checkClosedInitSiblingOrder(f)
			}
		}
		if process != nil && !c.installPreparedBorrowedProcessArgv(process, c.installBorrowedProcessIO) {
			// No initializer plan that consumed a provisional process
			// import may reach codegen without all native owners installed.
			c.closedPackageInit = nil
			fail(closedPackageInitFeature, "checked process startup lost its sealed argv and stream roles")
		}
		return
	}
	if explicitImport.pos.IsValid() {
		c.bad(explicitImport.pos, closedPackageInitFeature,
			fmt.Sprintf("explicit startup in %q requires a checked initialization contract for typed import %q",
				explicitImport.pkg, explicitImport.path))
	}
	plan := &closedPackageInitPlan{stockTestOnly: stockUnit, globals: map[*types.Var]bool{}, testFixtures: map[*types.Var]bool{}}
	var unitRoots, pointerGlobals int
	var panicSite ast.Node
	var mayCatchPanic bool
	for _, p := range order {
		initializers, err := checkedPackageInitialization(p.Type, p.Info)
		if err != nil {
			fail(closedPackageInitFeature, err.Error())
		}
		plan.units = append(plan.units, closedPackageInitUnit{p, initializers})
		var methodReceivers map[*types.Var]bool
		if !multi && !stockUnit && tests == "omit" {
			plan.methodInitializers, methodReceivers = checkedMethodInitializers(p, initializers)
		}
		e := Emitter{c: c, p: p}
		var fixtureRows map[*ast.Ident]bool
		if stockUnit {
			fixtureRows = e.closedStockLiteralFixtureRows()
		}
		for _, f := range p.Files {
			posFile := c.fs.File(f.Pos())
			testFile := strings.HasSuffix(posFile.Name(), "_test.go")
			for _, im := range f.Imports {
				if c.closedInitLocalImport(p, im) {
					continue // the entire imported callback graph is checked here
				}
				if c.closedInitByteGrowImport(p, f, im) {
					continue // the emitter checks the pinned source and capacity profile
				}
				mayCatchPanic = true // an opaque imported callback may recover
				imp, err := strconv.Unquote(im.Path.Value)
				switch {
				case err != nil:
					c.bad(im.Pos(), closedPackageInitFeature, "unreadable import")
				case imp == "testing" && testFile:
				case stockUnit && (imp == "io" || imp == "bytes" || imp == "math" || c.omittedBenchmarkImports[im] || c.closedInitUnusedSlicesImport(p, im)):
				case imp == "fmt" || imp == "strings" || imp == "strconv" || imp == "errors":
				default:
					c.bad(im.Pos(), closedPackageInitFeature, "import is outside the closed single-thread profile")
				}
			}
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") &&
						!strings.HasPrefix(comment.Text, "//go:build ") {
						c.bad(comment.Pos(), closedPackageInitFeature, "Go directives outside build constraints are not supported")
					}
				}
			}
			if testFile {
				for _, row := range c.testFileRoots(p, f) {
					if row.Kind != "unit" {
						c.bad(row.decl.Pos(), closedPackageInitFeature, "only one ordinary original test root is supported")
					}
					unitRoots++
				}
			}
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
					c.bad(fn.Pos(), closedPackageInitFeature, "explicit init functions are not yet modeled")
				}
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.VAR {
					continue
				}
				for _, raw := range g.Specs {
					spec := raw.(*ast.ValueSpec)
					if testFile {
						if !stockUnit {
							c.bad(g.Pos(), closedPackageInitFeature, "test-only package globals are not yet modeled")
						}
						v := e.closedInitReadOnlyTestFixture(spec, fixtureRows)
						if v == nil {
							c.bad(spec.Pos(), closedPackageInitFeature, "test package fixtures require total read-only literal values")
						}
						plan.testFixtures[v] = true
						continue
					}
					for _, id := range spec.Names {
						if id.Name == "_" {
							continue
						}
						v, ok := p.Info.Defs[id].(*types.Var)
						if !ok || v.Parent() != p.Type.Scope() {
							c.bad(id.Pos(), closedPackageInitFeature, "unexpected package binding")
						}
						t := types.Unalias(v.Type())
						if _, scalar := t.(*types.Basic); scalar && genericScalar(t) {
							plan.globals[v] = true
							continue
						}
						if methodReceivers[v] {
						plan.globals[v] = true
						continue
					}
					if e.closedInitRecordPointer(t) != nil {
							plan.globals[v] = true
							pointerGlobals++
							continue
						}
						c.bad(id.Pos(), closedPackageInitFeature, "global requires a builtin scalar or pointer to a nonempty plain or fixed-byte local record")
					}
				}
			}
			ast.Inspect(f, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.DeferStmt:
					mayCatchPanic = true
					if multi || stockUnit {
						c.bad(n.Pos(), closedPackageInitFeature, "defer and recover are outside the closed dependency profile")
					}
				case *ast.CallExpr:
					if ordinaryPackageInitStringPanic(p.Info, n) && panicSite == nil {
						panicSite = n
					}
					if id, _ := ast.Unparen(n.Fun).(*ast.Ident); id != nil &&
						p.Info.ObjectOf(id) == types.Universe.Lookup("recover") {
						mayCatchPanic = true
						if multi || stockUnit {
							c.bad(n.Pos(), closedPackageInitFeature, "defer and recover are outside the closed dependency profile")
						}
					}
				case *ast.GoStmt, *ast.SendStmt, *ast.SelectStmt, *ast.ChanType:
					c.bad(n.Pos(), closedPackageInitFeature, "goroutines and channel operations cannot use thread-local package state")
				case *ast.UnaryExpr:
					if n.Op == token.ARROW {
						c.bad(n.Pos(), closedPackageInitFeature, "channel receive cannot use thread-local package state")
					}
				case *ast.SelectorExpr:
					if fn, _ := p.Info.ObjectOf(n.Sel).(*types.Func); fn != nil &&
						fn.Pkg() != nil && fn.Pkg().Path() == "testing" {
						switch fn.Name() {
						case "Fatal", "Fatalf", "Error", "Errorf", "Helper":
						default:
							c.bad(n.Pos(), closedPackageInitFeature, "test API may leave the single-root command scope")
						}
					}
				}
				return true
			})
		}
	}
	if unitRoots > 1 || (tests == unitExamplesMode || stockUnit) && unitRoots != 1 || tests == "omit" && unitRoots != 0 {
		fail(closedPackageInitFeature, "requires omitted tests or exactly one original same-package unit root")
	}
	// Keep the old pointer, fixture and method routes identical. The new
	// scalar-only route admits one exact eager effect, with all remaining
	// initializer rows independently proved passive.
	if pointerGlobals == 0 && len(plan.methodInitializers) == 0 &&
		!(stockUnit && len(plan.globals) == 0 && len(plan.testFixtures) > 0) {
		if !multi && !stockUnit && tests == "omit" {
			plan.effectInitializers = checkedClosedScalarEffectInitializers(plan)
		}
		if len(plan.effectInitializers) == 0 {
			fail(closedPackageInitFeature, "requires an actual pointer-valued package variable")
		}
	}
	if panicSite != nil && !stockUnit {
		if mayCatchPanic || tests != "omit" {
			c.bad(panicSite.Pos(), closedPackageInitFeature, "terminal string panic requires an import-free command without defer, recover, or included tests")
		}
		plan.terminalStringPanic = true
	}
	c.closedPackageInit = plan
	for _, unit := range plan.units {
		e := Emitter{c: c, p: unit.pkg}
		for _, f := range unit.pkg.Files {
			e.checkClosedInitSiblingOrder(f)
		}
	}
}

// A pinned original test's constant fixture does not affect eager ordering:
// the literal has no calls, panics or aliases, and only value-range uses
// may observe the private table. Keep the established read-only table ABI.
func (e Emitter) closedInitReadOnlyTestFixture(spec *ast.ValueSpec, fixtureRows map[*ast.Ident]bool) *types.Var {
	if len(spec.Names) != 1 || len(spec.Values) != 1 || ast.IsExported(spec.Names[0].Name) {
		return nil
	}
	v, _ := e.p.Info.Defs[spec.Names[0]].(*types.Var)
	lit, _ := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
	if v == nil || lit == nil {
		return nil
	}
	table, _ := types.Unalias(v.Type()).(*types.Slice)
	if table != nil {
		if !e.privateRecordTable(v.Type(), spec) {
			return nil
		}
		for _, row := range lit.Elts {
			if id, _ := ast.Unparen(row).(*ast.Ident); !e.literalRecordRow(row) && !fixtureRows[id] {
				return nil
			}
		}
	} else if !e.plainNamedValueRecord(v.Type()) || !e.literalRecordRow(lit) {
		return nil
	}
	allowed := map[*ast.Ident]bool{}
	if table != nil {
		for _, file := range e.p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if r, _ := node.(*ast.RangeStmt); r != nil {
					if id, _ := ast.Unparen(r.X).(*ast.Ident); id != nil && e.p.Info.ObjectOf(id) == v {
						allowed[id] = true
					}
				}
				return true
			})
		}
	}
	for id, obj := range e.p.Info.Uses {
		if obj == v && !allowed[id] && (table != nil || !fixtureRows[id]) {
			return nil
		}
	}
	return v
}

// Locate exact value copies of private literal test records into private
// test table literals. This is not an allowance for general global reads:
// the existing all-use checks must still qualify both declarations.
func (e Emitter) closedStockLiteralFixtureRows() map[*ast.Ident]bool {
	literals := map[*types.Var]bool{}
	tables := map[*types.Var]*ast.CompositeLit{}
	for _, f := range e.p.Files {
		if !strings.HasSuffix(e.c.fs.PositionFor(f.Pos(), false).Filename, "_test.go") {
			continue
		}
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.GenDecl)
			if d == nil || d.Tok != token.VAR {
				continue
			}
			for _, item := range d.Specs {
				s := item.(*ast.ValueSpec)
				if len(s.Names) != 1 || len(s.Values) != 1 || ast.IsExported(s.Names[0].Name) {
					continue
				}
				v, _ := e.p.Info.Defs[s.Names[0]].(*types.Var)
				lit, _ := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
				if v == nil || lit == nil || v.Parent() != e.p.Type.Scope() ||
					!types.Identical(v.Type(), e.p.Info.TypeOf(lit)) {
					continue
				}
				if _, ok := v.Type().(*types.Slice); ok && e.privateRecordTable(v.Type(), s) {
					tables[v] = lit
				} else if e.plainNamedValueRecord(v.Type()) && e.literalRecordRow(lit) {
					literals[v] = true
				}
			}
		}
	}
	rows := map[*ast.Ident]bool{}
	for table, lit := range tables {
		rowType := table.Type().(*types.Slice).Elem()
		for _, row := range lit.Elts {
			id, _ := ast.Unparen(row).(*ast.Ident)
			v, _ := e.p.Info.Uses[id].(*types.Var)
			if literals[v] && types.Identical(v.Type(), rowType) && e.staticRecordRowReference(id, rowType) {
				rows[id] = true
			}
		}
	}
	return rows
}

func ordinaryPackageInitStringPanic(info *types.Info, call *ast.CallExpr) bool {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil || info.ObjectOf(id) != types.Universe.Lookup("panic") || len(call.Args) != 1 {
		return false
	}
	t := info.TypeOf(call.Args[0])
	if t == nil {
		return false
	}
	b, _ := types.Unalias(t).(*types.Basic)
	return b != nil && b.Info()&types.IsString != 0
}

// A read of a rebindable package slot is not a lexical Go effect. A
// neighboring call may run before it, including on the pinned Go backend.
// Refuse mixed siblings rather than choosing the Rust evaluation order.
func (e Emitter) checkClosedInitSiblingOrder(f *ast.File) {
	e.checkPackageStateSiblingOrder(f, e.c.closedInitGlobal, closedPackageInitFeature)
}

func (e Emitter) checkPackageStateSiblingOrder(f *ast.File, mutable func(*types.Var) bool, feature string) {
	e.checkPackageStateSiblingOrderWithNative(f, mutable, feature, nil)
}

// The selected explicit command can recheck an already complete native
// program without first exposing its pending imports or storage flags.
func (e Emitter) checkNativeClosedInitSiblingOrder(f *ast.File, init *closedPackageInitPlan, program *nativeBigIntProgram) {
	e.checkPackageStateSiblingOrderWithNative(f, func(v *types.Var) bool {
		return v != nil && init != nil && init.globals[v]
	}, closedPackageInitFeature, program)
}

func (e Emitter) checkPackageStateSiblingOrderWithNative(f *ast.File, mutable func(*types.Var) bool,
	feature string, program *nativeBigIntProgram) {
	reads := map[ast.Expr]ast.Node{}
	cached := map[ast.Expr]bool{}
	mutatingRead := func(input ast.Expr) ast.Node {
		if cached[input] {
			return reads[input]
		}
		cached[input] = true
		ast.Inspect(input, func(node ast.Node) bool {
			if node == nil || reads[input] != nil {
				return false
			}
			if x, ok := node.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
				return false
			}
			switch x := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.Ident:
				if v, _ := e.p.Info.ObjectOf(x).(*types.Var); mutable(v) {
					reads[input] = x
				}
			case *ast.StarExpr:
				if e.p.Info.Types[x].IsValue() {
					reads[input] = x
				}
			case *ast.SelectorExpr:
				if sel := e.p.Info.Selections[x]; sel != nil && sel.Indirect() && sel.Kind() == types.FieldVal {
					reads[input] = x
				}
			}
			return reads[input] == nil
		})
		return reads[input]
	}
	calls := map[ast.Expr]bool{}
	seenCall := map[ast.Expr]bool{}
	check := func(group []ast.Expr) {
		if len(group) < 2 || program != nil && e.nativeBigIntStagedScratchGroup(program, group) {
			// Only the exact emitted outer snapshot group has another order
			// proof. The normal AST walker still descends into every operand.
			return
		}
		var earlierRead ast.Node
		priorCall := false
		for _, expr := range group {
			if expr == nil {
				continue
			}
			if !seenCall[expr] {
				calls[expr], _ = e.orderEffects(expr)
				seenCall[expr] = true
			}
			read := mutatingRead(expr)
			if priorCall && read != nil {
				e.c.bad(read.Pos(), feature, "separate mutable package or pointer reads from sibling calls")
			}
			if calls[expr] && earlierRead != nil {
				e.c.bad(earlierRead.Pos(), feature, "separate mutable package or pointer reads from sibling calls")
			}
			priorCall = priorCall || calls[expr]
			if earlierRead == nil {
				earlierRead = read
			}
		}
	}
	visited := map[ast.Expr]bool{}
	ast.Inspect(f, func(node ast.Node) bool {
		switch x := node.(type) {
		case ast.Expr:
			e.walkSiblingTrapGroups([]ast.Expr{x}, func(sub ast.Expr) bool {
				if visited[sub] {
					return false
				}
				visited[sub] = true
				return true
			}, check)
		case *ast.ReturnStmt:
			check(x.Results)
		case *ast.ValueSpec:
			check(x.Values)
		case *ast.AssignStmt:
			group := append([]ast.Expr(nil), x.Rhs...)
			for _, lhs := range x.Lhs {
				if _, bare := ast.Unparen(lhs).(*ast.Ident); !bare {
					group = append(group, lhs)
				}
			}
			check(group)
		}
		return true
	})
}

func (e Emitter) closedInitRecordPointer(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	p, _ := types.Unalias(t).(*types.Pointer)
	if p == nil {
		return nil
	}
	named, _ := types.Unalias(p.Elem()).(*types.Named)
	if named == nil || e.c.selectedInitPackage(named.Obj().Pkg()) == nil || !e.plainNamedValueRecord(named) && !e.closedInitFixedByteRecord(named) ||
		types.SizesFor("gc", "amd64").Sizeof(named) == 0 {
		return nil
	}
	return named
}

// Reuse existing ArrayField deep-copy and shared-view behavior: a pointer
// aliases the record, but a Go record value copies the bytes. Bound this to
// direct fixed byte arrays; borrowed slices, nested arrays and tags stay out.
func (e Emitter) closedInitFixedByteRecord(named *types.Named) bool {
	if named == nil || e.c.selectedInitPackage(named.Obj().Pkg()) == nil || named.TypeParams().Len() != 0 ||
		named.TypeArgs().Len() != 0 || named.Obj().Parent() != named.Obj().Pkg().Scope() {
		return false
	}
	record, _ := named.Underlying().(*types.Struct)
	if record == nil {
		return false
	}
	arrays := 0
	for i := 0; i < record.NumFields(); i++ {
		field := record.Field(i)
		if field.Embedded() || field.Name() == "_" || record.Tag(i) != "" {
			return false
		}
		if a, _ := field.Type().(*types.Array); a != nil {
			if !types.Identical(a.Elem(), types.Typ[types.Byte]) || a.Len() == 0 || a.Len() > 4096 {
				return false
			}
			arrays++
		} else if !genericScalar(types.Unalias(field.Type())) &&
			!e.plainNamedValueRecord(field.Type()) {
			return false
		}
	}
	return arrays > 0
}

// Existing Ptr<T> uses shared addressable backing. Preserve identity of
// nonzero local records as slots are read, rebound and copied. Go need not
// promise distinct addresses for separate zero-sized values.
func (e Emitter) closedInitPointerIdentity(n *ast.BinaryExpr, left, right types.Type) string {
	if e.c.closedPackageInit == nil || n.Op != token.EQL && n.Op != token.NEQ ||
		left == nil || right == nil || !types.Identical(left, right) {
		return ""
	}
	if e.closedInitRecordPointer(left) == nil {
		pointer, _ := types.Unalias(left).(*types.Pointer)
		if pointer == nil || e.c.eagerStartupRecord(pointer.Elem()) == nil || e.slotPointerElem(left) == nil {
			return ""
		}
	}
	e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Y}, "package-init pointer comparison mixes calls with potentially trapping operands")
	e.checkStableScalarSnapshots([]ast.Expr{n.X, n.Y}, "package-init pointer comparison requires separate statements for calls and pointer snapshots")
	e.c.usesPtr, e.c.usesScalarPointerIdentity = true, true
	result := "_rg_init_ptr_a.same_scalar_slot(&_rg_init_ptr_b)"
	if n.Op == token.NEQ {
		result = "!" + result
	}
	return "{ let _rg_init_ptr_a = " + e.eval(n.X, left) + "; let _rg_init_ptr_b = " +
		e.eval(n.Y, right) + "; " + result + " }"
}

func (c *Compiler) closedStockTestOnly() bool {
	return c.closedPackageInit != nil && c.closedPackageInit.stockTestOnly
}

func (c *Compiler) closedInitGlobal(v *types.Var) bool {
	return v != nil && (c.defaultIntPackageSlots[v] || c.privatePackageStrings[v] ||
		c.orderedScalarCommand != nil && c.orderedScalarCommand.slots[v] ||
		c.closedPackageInit != nil && c.closedPackageInit.globals[v])
}

func (e Emitter) closedInitStore(v *types.Var, value string) string {
	return e.object(v, v.Name()) + ".with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = " + value + ");\n"
}

func (e Emitter) closedInitAssignment(n *ast.AssignStmt) string {
	if e.c.closedPackageInit == nil {
		return ""
	}
	for _, lhs := range n.Lhs {
		if v := e.globalVar(lhs); e.c.closedInitGlobal(v) {
			if n.Tok != token.ASSIGN || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
				e.reject(n, closedPackageInitFeature+" requires one ordinary package variable assignment")
			}
			// Evaluate the RHS before borrowing the package slot. It may read
			// or update the same global; do not hoist the borrow across a call.
			return "{ let _rg_pkg_rhs = " + e.eval(n.Rhs[0], v.Type()) + ";\n" +
				e.closedInitStore(v, "_rg_pkg_rhs") + "}\n"
		}
	}
	return ""
}

func (c *Compiler) emitClosedPackageInitialization(top *strings.Builder) {
	top.WriteString("fn __rg_init_closed_package() {\n")
	c.emitNativeCommandMathStartup(top)
	for _, unit := range c.closedPackageInit.units {
		if c.closedPackageInit.literalInits[unit.pkg] != nil {
			fmt.Fprintf(top, "crate::%s::__rg_literal_init();\n", packageName(unit.pkg.ImportPath))
		}
		e := Emitter{c: c, p: unit.pkg, checkedPointerValueMethods: true}
		for _, row := range unit.initializers {
			if len(row.destinations) != 1 || !c.closedPackageInit.testFixtures[row.destinations[0]] {
				e.emitClosedPackageInitializer(top, row)
			}
		}
		if p := c.closedPackageInit.scalarInitTasks; p != nil {
			for _, symbol := range p.packageFns[unit.pkg] {
				fmt.Fprintf(top, "crate::%s::%s();\n", packageName(unit.pkg.ImportPath), symbol)
			}
		}
	}
	top.WriteString("}\n")
}

// Initializer RHS expressions do not pass through the ordinary function
// checkMapOrder walk. Share the checked feature reachability and operand
// walker after the selected-package prepasses, without changing legacy
// initializer admission or its dedicated lowering.
func (e Emitter) checkClosedInitializerFeatureOrder(expr ast.Expr) {
	if e.c.stringReaderSeekCallees == nil && e.c.byteSliceSortCallees == nil && e.c.readAtLeastCallees == nil {
		return
	}
	memo := map[ast.Expr]operandOrder{}
	e.walkSiblingTrapGroups([]ast.Expr{expr}, nil, func(group []ast.Expr) {
		if len(group) < 2 {
			return
		}
		switch {
		case e.stringReaderSeekOrderOperands(group):
			e.checkImmediateSiblingTrapOrder(group, "separate buffered I/O or Unicode adapter operands that mix calls with a possible trap", memo)
		case e.byteSliceSortOrderOperands(group):
			e.checkImmediateSiblingTrapOrder(group, "byte-slice SortFunc graph mixes calls with potentially trapping operands", memo)
		}
		if e.readAtLeastOrderOperands(group) {
			e.checkImmediateSiblingTrapOrder(group, readAtLeastOrderDiagnostic, memo)
		}
	})
}

func (e Emitter) emitClosedPackageInitializer(top *strings.Builder, row checkedPackageInitializer) {
	e.checkClosedInitializerFeatureOrder(row.expression)
	if tasks := e.c.checkedEagerRegistryStartup(); tasks != nil && len(row.destinations) == 1 {
		if empty := tasks.emptyRecordArrays[row.destinations[0]]; empty != nil {
			if empty.source != ast.Unparen(row.expression) || empty.slot != row.destinations[0] ||
				!e.c.closedInitGlobal(empty.slot) {
				e.reject(row.expression, "startup zero array lost its exact declaration")
			}
			top.WriteString("{ let _rg_empty_array_rhs: [(); 0] = [];\n" +
				e.closedInitStore(empty.slot, "_rg_empty_array_rhs") + "}\n")
			return
		}
		if registry := tasks.declarationRegistries[row.destinations[0]]; registry != nil {
			if registry.root.source != row.expression || registry.destination != row.destinations[0] {
				e.reject(row.expression, "startup declaration lost its exact map construction")
			}
			top.WriteString(e.emitEagerLiteralStore(registry))
			return
		}
	}
	top.WriteString("{\n")
	names := make([]string, len(row.destinations))
	for i, dst := range row.destinations {
		names[i] = "_"
		if dst.Name() != "_" {
			if !e.c.closedInitGlobal(dst) {
				e.reject(row.expression, closedPackageInitFeature+" initializer writes an unproved slot")
			}
			names[i] = fmt.Sprintf("_rg_pkg_init_%d", i)
		}
	}
	if len(names) == 1 {
		want := row.destinations[0].Type()
		// An untyped blank discards context but still evaluates the RHS.
		if names[0] == "_" {
			want = nil
		}
		call, _ := ast.Unparen(row.expression).(*ast.CallExpr)
		var value string
		if method := e.c.closedPackageInit.methodInitializers[call]; method != nil {
			value = e.emitDirectScalarMethodExpression(method)
		} else if effect := e.c.closedPackageInit.effectInitializers[call]; effect != nil {
			value = e.emitBoundedScalarEffectIIFE(effect)
		} else {
			value = e.eval(row.expression, want)
		}
		fmt.Fprintf(top, "let %s = %s;\n", names[0], value)
	} else {
		fmt.Fprintf(top, "let (%s) = %s;\n", strings.Join(names, ", "), e.eval(row.expression, nil))
	}
	for i, dst := range row.destinations {
		if names[i] != "_" {
			top.WriteString(e.closedInitStore(dst, names[i]))
		}
	}
	top.WriteString("}\n")
}
