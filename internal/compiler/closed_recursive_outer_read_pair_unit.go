package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// An exact same-package unit with bounded producer calls. The existing
// test emitter retains the real synchronous T.Run bodies and scalar
// assertions; this plan only binds the two private pointer factories
// and the selected call of the checked original two-result method.
type preparedRecursiveOuterReadPairUnit struct {
	root   *ast.FuncDecl
	file   *ast.File
	calls  map[*ast.CallExpr]*types.Func
	empty  *ast.FuncDecl
	seeded *ast.FuncDecl
	seed   *preparedRecursiveOuterPairSeed
	uses   map[*ast.Ident]bool
}

func recursiveOuterReadPairEmpty(p *Package, d, ctor *ast.FuncDecl, owner *types.Named) bool {
	if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) != 1 {
		return false
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return false
	}
	open, _ := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if open == nil || len(open.Args) != 0 || open.Ellipsis.IsValid() || !types.Identical(p.Info.TypeOf(open), types.NewPointer(owner)) {
		return false
	}
	id := genericCallee(open.Fun)
	f, _ := p.Info.Uses[id].(*types.Func)
	i, ok := p.Info.Instances[id]
	return f != nil && f == p.Info.Defs[ctor.Name] && ok && i.TypeArgs.Len() == 1 &&
		types.Identical(i.TypeArgs.At(0), types.Typ[types.Int])
}

// On the stock testing.T, Error and Errorf are promoted methods from
// its embedded testing.common. Accept that exact typed path in addition
// to a direct method; arbitrary user promotion cannot acquire the
// private live test handle.
func recursiveOuterReadPairTestDiagnostic(pick *types.Selection) bool {
	if pick == nil || pick.Kind() != types.MethodVal || !standardTestT(pick.Recv()) {
		return false
	}
	method, _ := pick.Obj().(*types.Func)
	if method == nil || method.Pkg() == nil || method.Pkg().Path() != "testing" ||
		(method.Name() != "Error" && method.Name() != "Errorf") {
		return false
	}
	sig, _ := method.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil {
		return false
	}
	index := pick.Index()
	if len(index) == 1 {
		return types.Identical(sig.Recv().Type(), pick.Recv())
	}
	if len(index) != 2 {
		return false
	}
	ptr, _ := types.Unalias(pick.Recv()).(*types.Pointer)
	if ptr == nil {
		return false
	}
	outer, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if outer == nil || outer.Obj().Pkg() != method.Pkg() {
		return false
	}
	row, _ := outer.Underlying().(*types.Struct)
	if row == nil || index[0] < 0 || index[0] >= row.NumFields() {
		return false
	}
	field := row.Field(index[0])
	common, _ := types.Unalias(field.Type()).(*types.Named)
	return field.Embedded() && field.Name() == "common" && common != nil &&
		common.Obj().Pkg() == method.Pkg() && common.Obj().Name() == "common" &&
		types.Identical(sig.Recv().Type(), types.NewPointer(common))
}

func prepareRecursiveOuterReadPairUnit(p *Package, test *ast.File, root *ast.FuncDecl,
	prod *recursiveOuterProducer, roles recursiveOuterProducerRoles, family *recursiveScalarBodyFamily,
	factoryRust, ownerRust, nodeRust string) *preparedRecursiveOuterReadPairUnit {
	q := prepareRecursiveOuterReadPairBody(p, test, root, prod, roles, family, factoryRust, ownerRust, nodeRust)
	if !closesRecursiveOuterUnitFactoryUses(p, q, nil) {
		return nil
	}
	return q
}

func prepareRecursiveOuterReadPairBody(p *Package, test *ast.File, root *ast.FuncDecl,
	prod *recursiveOuterProducer, roles recursiveOuterProducerRoles, family *recursiveScalarBodyFamily,
	factoryRust, ownerRust, nodeRust string) *preparedRecursiveOuterReadPairUnit {
	if p == nil || p.Type == nil || p.Info == nil || test == nil || root == nil || root.Body == nil ||
		len(root.Body.List) != 2 || !looksLikeGoTest(root.Name.Name, "Test") || !testingParam(p, root, "T") ||
		prod == nil || prod.layout == nil || roles.tryPeek == nil || roles.ctor == nil ||
		prod.bodies[roles.tryPeek] == "" || prod.bodies[roles.ctor] == "" {
		return nil
	}
	pair, _ := p.Info.Defs[roles.tryPeek.Name].(*types.Func)
	if pair == nil || pair.Pkg() != p.Type {
		return nil
	}
	if budget, ok := prod.budget[pair.Origin()]; !ok || budget != recursiveOuterFixedAllocations || prod.stringPanics[pair.Origin()] {
		return nil
	}
	rootFn, _ := p.Info.Defs[root.Name].(*types.Func)
	if rootFn == nil || rootFn.Pkg() != p.Type || rootFn.Parent() != p.Type.Scope() {
		return nil
	}
	outer := rootFn.Type().(*types.Signature).Params().At(0)
	declarations := map[*types.Func]*ast.FuncDecl{}
	rootInFile := false
	for _, d := range test.Decls {
		if f, ok := d.(*ast.FuncDecl); ok {
			rootInFile = rootInFile || f == root
			obj, _ := p.Info.Defs[f.Name].(*types.Func)
			if obj != nil {
				declarations[obj] = f
			}
		}
	}
	if !rootInFile {
		return nil
	}
	q := &preparedRecursiveOuterReadPairUnit{root: root, file: test, calls: make(map[*ast.CallExpr]*types.Func), uses: map[*ast.Ident]bool{}}
	labels := map[string]bool{}
	for _, stmt := range root.Body.List {
		n := recursiveOuterExprCall(stmt)
		if n == nil || len(n.Args) != 2 || n.Ellipsis.IsValid() {
			return nil
		}
		sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		pick := p.Info.Selections[sel]
		if sel == nil || listIdent(p.Info, sel.X) != outer || pick == nil ||
			pick.Kind() != types.MethodVal || len(pick.Index()) != 1 ||
			!standardTestT(pick.Recv()) || pick.Obj().Pkg() == nil || pick.Obj().Pkg().Path() != "testing" || pick.Obj().Name() != "Run" {
			return nil
		}
		labelValue := p.Info.Types[ast.Unparen(n.Args[0])].Value
		if labelValue == nil || labelValue.Kind() != constant.String {
			return nil
		}
		// These are synchronous witnessed children, not dynamically
		// renamed duplicate harness entries.
		label := constant.StringVal(labelValue)
		if label == "" || len(label) > 128 || labels[label] {
			return nil
		}
		labels[label] = true
		child, _ := ast.Unparen(n.Args[1]).(*ast.FuncLit)
		if child == nil || child.Body == nil || len(child.Body.List) < 2 {
			return nil
		}
		sig := (Emitter{p: p}).subtestCallbackSignature(child)
		if sig == nil {
			return nil
		}
		handle := sig.Params().At(0)
		a, _ := child.Body.List[0].(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
			return nil
		}
		for i, want := range []types.Type{types.Typ[types.Int], types.Typ[types.Bool]} {
			id, _ := a.Lhs[i].(*ast.Ident)
			value, _ := p.Info.Defs[id].(*types.Var)
			if value == nil || !types.Identical(value.Type(), want) {
				return nil
			}
		}
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		method := recursiveOuterSelectedCall(p, call, pair, 0)
		if method == nil {
			return nil
		}
		got, _ := ast.Unparen(method.X).(*ast.CallExpr)
		if got == nil || got.Ellipsis.IsValid() || len(got.Args) != 0 ||
			!types.Identical(p.Info.TypeOf(got), types.NewPointer(prod.layout.named)) {
			return nil
		}
		id, _ := ast.Unparen(got.Fun).(*ast.Ident)
		fn, _ := p.Info.Uses[id].(*types.Func)
		d := declarations[fn]
		if d == nil || d.Body == nil || d.Recv != nil || d.Name.IsExported() {
			return nil
		}
		if recursiveOuterReadPairEmpty(p, d, roles.ctor, prod.layout.named) {
			if q.empty != nil {
				return nil
			}
			q.empty = d
		} else {
			q.seed = prepareRecursiveOuterPairSeed(p, d, prod, roles, family, factoryRust, ownerRust, nodeRust, name(d.Name.Name))
			if q.seed == nil || q.seeded != nil {
				return nil
			}
			q.seeded = d
		}

		// No second provider call, unknown callback, writes, or handle
		// forwarding can piggyback on this ticket. Other ordinary scalar
		// statements still must pass the compiler's standard body emitter.
		allowed := map[*ast.Ident]bool{}
		ok := true
		ast.Inspect(child.Body, func(node ast.Node) bool {
			if !ok {
				return false
			}
			switch x := node.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit, *ast.IncDecStmt:
				ok = false
			case *ast.AssignStmt:
				if x.Tok != token.DEFINE {
					ok = false
					break
				}
				for _, target := range x.Lhs {
					id, _ := target.(*ast.Ident)
					v, _ := p.Info.Defs[id].(*types.Var)
					if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) &&
						!types.Identical(v.Type(), types.Typ[types.Bool]) {
						ok = false
					}
				}
			case *ast.CallExpr:
				if x == call || x == got {
					break
				}
				s, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
				m := p.Info.Selections[s]
				if s == nil || listIdent(p.Info, s.X) != handle || !recursiveOuterReadPairTestDiagnostic(m) {
					ok = false
					break
				}
				id, _ := ast.Unparen(s.X).(*ast.Ident)
				allowed[id] = true
			case *ast.Ident:
				if p.Info.Uses[x] == outer || p.Info.Uses[x] == handle && !allowed[x] {
					ok = false
				}
			}
			return ok
		})
		if !ok {
			return nil
		}
		q.calls[call], q.uses[id] = fn, true
	}
	if q.empty == nil || q.seeded == nil || len(q.calls) != 2 {
		return nil
	}
	return q
}

// Each selected root may lend only its exact original factory identifier.
// A second root cannot open an unaccounted producer use.
func closesRecursiveOuterUnitFactoryUses(p *Package, q *preparedRecursiveOuterReadPairUnit, each *preparedRecursiveOuterEachUnit, tables ...*preparedRecursiveOuterPointerTableUnit) bool {
	return closesRecursiveOuterUnitFactoryUsesWithLive(p,q,each,tables,nil)
}
func closesRecursiveOuterUnitFactoryUsesWithLive(p *Package,q *preparedRecursiveOuterReadPairUnit,each *preparedRecursiveOuterEachUnit,tables []*preparedRecursiveOuterPointerTableUnit,live []*preparedRecursiveOuterLiveUnit)bool{
	if p == nil || p.Info == nil || q == nil || q.empty == nil || q.seeded == nil || q.seed == nil {
		return false
	}
	emptyFn, seededFn := p.Info.Defs[q.empty.Name], p.Info.Defs[q.seeded.Name]
	if emptyFn == nil || seededFn == nil {
		return false
	}
	extra := map[*ast.Ident]bool{}
	roots := map[*ast.FuncDecl]bool{q.root: true}
	if each != nil {
		if each.p != p || each.file != q.file || each.root == q.root || each.seed != q.seed ||
			each.seedUse == nil || p.Info.Uses[each.seedUse] != seededFn || q.uses[each.seedUse] {
			return false
		}
		extra[each.seedUse] = true
		roots[each.root] = true
	}
	if len(tables) > 4 {
		return false
	}
	for _, table := range tables {
		if table == nil || table.p != p || table.file != q.file || table.factories != q ||
			table.root == nil || roots[table.root] || len(table.factoryUses) != 2 {
			return false
		}
		roots[table.root] = true
		for id, fn := range table.factoryUses {
			if id == nil || extra[id] || q.uses[id] || (fn != emptyFn && fn != seededFn) ||
				p.Info.Uses[id] != fn {
				return false
			}
			extra[id] = true
		}
	}
	if len(live)>2 {return false}
	for _,entry:=range live{
		if entry==nil||entry.p!=p||entry.file!=q.file||entry.factories!=q||
			entry.root==nil||roots[entry.root]||len(entry.factoryUses)!=2{return false}
		roots[entry.root]=true
		for id,fn:=range entry.factoryUses{
			if id==nil||extra[id]||q.uses[id]||fn!=emptyFn&&fn!=seededFn||p.Info.Uses[id]!=fn{return false}
			extra[id]=true
		}
	}
	for id, used := range p.Info.Uses {
		if (used == emptyFn || used == seededFn) && !q.uses[id] && !extra[id] {
			return false
		}
	}
	return true
}

func (q *recursiveIntExample) unitFactory(p *Package, file *ast.File, f *ast.FuncDecl) string {
	if q == nil || q.p != p || q.unit == nil || q.unit.file != file {
		return ""
	}
	ns := "crate::" + packageName(p.ImportPath) + "::"
	switch f {
	case q.unit.empty:
		symbol := name(f.Name.Name)
		return "fn " + symbol + "() -> " + recursiveScalarOuterPtr(ns+q.outer.producer.layout.symbol) +
			" { " + ns + name(q.outer.roles.ctor.Name.Name) + "_int() }\n"
	case q.unit.seeded:
		return q.unit.seed.code
	}
	if q.sliceAssert != nil && q.sliceAssert.p == p && q.sliceAssert.file == file && q.sliceAssert.decl == f {
		return q.sliceAssert.intBody()
	}
	return ""
}

func (e Emitter) liveRecursiveOuterReadPair(call *ast.CallExpr) string {
	q := e.c.recursiveIntExample
	if q == nil || q.unit == nil || !e.test || q.p != e.p || q.unit.calls[call] == nil ||
		q.unit.file == nil || call.Pos() < q.unit.file.Pos() || call.End() > q.unit.file.End() {
		return ""
	}
	fn := q.unit.calls[call]
	ns := "crate::" + packageName(q.p.ImportPath) + "::"
	return "{ let _g_held_queue = " + name(fn.Name()) + "(); " +
		ns + q.outer.producer.layout.symbol + "::" + name(q.outer.roles.tryPeek.Name.Name) + "(_g_held_queue) }"
}
