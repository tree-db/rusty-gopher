package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Extend a checked callback plan with only the dominating value/element
// facts from a fresh sorted key producer. There is no new interface
// assertion policy and no special casing of provider or fixture names.
func (c *Compiler) prepareOrdinaryAnySortedKeyAssertions(q *ordinaryBinaryAnyPlan, compare *ast.FuncDecl) *ordinaryBinaryAnyPlan {
	if q == nil || c.stdlibCallAudit != nil || !c.eligibleOrdinaryAnyDataPackage(q.pkg) || compare == nil ||
		compare.Recv != nil || compare.Body == nil || len(compare.Body.List) != 1 {
		return nil
	}
	p := q.pkg
	info := p.Info
	fns := map[*types.Func]*ast.FuncDecl{}
	for _, file := range p.Files {
		for _, item := range file.Decls {
			if f, ok := item.(*ast.FuncDecl); ok && f.Recv == nil && f.Body != nil {
				if fn, _ := info.Defs[f.Name].(*types.Func); fn != nil {
					fns[fn] = f
				}
			}
		}
	}
	fn, _ := info.Defs[compare.Name].(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fns[fn] != compare {
		return nil
	}
	ret := ordinaryKeysResult(compare.Body.List[0])
	result, _ := ast.Unparen(ret).(*ast.TypeAssertExpr)
	if result == nil || q.result[result] != "Int" {
		return nil
	}
	call, _ := ast.Unparen(result.X).(*ast.CallExpr)
	if call == nil || len(call.Args) < 2 {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 2 || !ordinaryKeysUses(info, call.Args[:2], sig.Params().At(0), sig.Params().At(1)) {
		return nil
	}
	args := q.calls[call]
	if len(args) != len(q.slots) || fns[q.fn] == nil {
		return nil
	}
	array := types.NewSlice(types.Universe.Lookup("any").Type())
	object := types.NewMap(types.Typ[types.String], types.Universe.Lookup("any").Type())
	arrayProvider := ordinaryKeysSelectedLiteral(p, q, fns[q.fn], args, array)
	mapProvider := ordinaryKeysSelectedLiteral(p, q, fns[q.fn], args, object)
	if arrayProvider == nil || mapProvider == nil || !ordinaryKeysReadOnlyCompare(p, fn, arrayProvider) {
		return nil
	}
	msig := info.TypeOf(mapProvider).(*types.Signature)
	body := mapProvider.Body.List
	if len(body) != 4 {
		return nil
	}
	bind, _ := body[0].(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 || len(bind.Rhs) != 2 {
		return nil
	}
	l, r := ordinaryKeysDefined(info, bind.Lhs[0]), ordinaryKeysDefined(info, bind.Lhs[1])
	if l == nil || r == nil || l == r || !exactRecursiveEmptyInterface(l.Type()) || !exactRecursiveEmptyInterface(r.Type()) {
		return nil
	}
	factory := ordinaryKeysCall(info, bind.Rhs[0], nil)
	other := ordinaryKeysCall(info, bind.Rhs[1], nil)
	left, right := msig.Params().At(0), msig.Params().At(1)
	if factory == nil || other == nil || !ordinaryKeysUses(info, factory.Args, left) ||
		!ordinaryKeysUses(info, other.Args, right) || ordinaryKeysTarget(info, factory) != ordinaryKeysTarget(info, other) {
		return nil
	}
	sort := c.ordinaryFreshAnyStringKeys(p, fns, fns[ordinaryKeysTarget(info, factory)], array, object)
	if sort == nil {
		return nil
	}
	first := ordinaryKeysCompareGuard(info, body[1], fn)
	if first == nil || !ordinaryKeysUses(info, first.Args, l, r) {
		return nil
	}
	rng, _ := body[2].(*ast.RangeStmt)
	if rng == nil || rng.Tok != token.DEFINE || len(rng.Body.List) != 1 || !ordinaryKeysBlank(rng.Key) {
		return nil
	}
	rangeAssert := ordinaryKeysAssertion(info, rng.X, l, array)
	k := ordinaryKeysDefined(info, rng.Value)
	step := ordinaryKeysCompareGuard(info, rng.Body.List[0], fn)
	if rangeAssert == nil || k == nil || !exactRecursiveEmptyInterface(k.Type()) || step == nil || len(step.Args) != 2 ||
		ordinaryKeysResult(body[3]) == nil {
		return nil
	}

	// No copy or store can expose l/r outside the verified read-only array
	// call. Each iteration key must go only to the paired source map reads.
	// Those compare calls see the original map values, never the key arrays.
	asserts := []*ast.TypeAssertExpr{rangeAssert}
	for i, operand := range step.Args {
		idx, _ := ast.Unparen(operand).(*ast.IndexExpr)
		if idx == nil || ordinaryBinaryAnyLocal(info, idx.X) != msig.Params().At(i) {
			return nil
		}
		a := ordinaryKeysAssertion(info, idx.Index, k, types.Typ[types.String])
		if a == nil {
			return nil
		}
		asserts = append(asserts, a)
	}
	if !ordinaryKeysUseCount(info, mapProvider.Body, l, 2) || !ordinaryKeysUseCount(info, mapProvider.Body, r, 1) ||
		!ordinaryKeysUseCount(info, mapProvider.Body, k, 2) {
		return nil
	}
	exact := *q
	exact.keySort = sort
	exact.result = make(map[*ast.TypeAssertExpr]string, len(q.result)+3)
	for a, tag := range q.result {
		exact.result[a] = tag
	}
	exact.result[asserts[0]] = "Array"
	exact.result[asserts[1]], exact.result[asserts[2]] = "Str", "Str"
	return &exact
}

func ordinaryKeysSelectedLiteral(p *Package, q *ordinaryBinaryAnyPlan, dispatch *ast.FuncDecl, args []ordinaryBinaryAnyArg, t types.Type) *ast.FuncLit {
	if len(dispatch.Body.List) != 1 {
		return nil
	}
	sig := q.fn.Type().(*types.Signature)
	left := ordinaryKeysTypeCase(p.Info, dispatch.Body.List[0], sig.Params().At(0), t)
	if left == nil || len(left.Body) != 1 {
		return nil
	}
	right := ordinaryKeysTypeCase(p.Info, left.Body[0], sig.Params().At(1), t)
	if right == nil || len(right.Body) != 1 {
		return nil
	}
	tail := ordinaryKeysCall(p.Info, ordinaryKeysResult(right.Body[0]), nil)
	if tail == nil {
		return nil
	}
	l, _ := p.Info.Implicits[left].(*types.Var)
	r, _ := p.Info.Implicits[right].(*types.Var)
	if !ordinaryKeysUses(p.Info, tail.Args, l, r) {
		return nil
	}
	slot := q.tails[tail]
	for i, a := range args {
		if slot == sig.Params().At(i+2) {
			return a.lit
		}
	}
	return nil
}

func ordinaryKeysReadOnlyCompare(p *Package, compare *types.Func, provider *ast.FuncLit) bool {
	info := p.Info
	sig := info.TypeOf(provider).(*types.Signature)
	l, r := sig.Params().At(0), sig.Params().At(1)
	parents := closedCallableParents(provider.Body)
	ok := true
	ast.Inspect(provider.Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id == nil || info.Uses[id] != l && info.Uses[id] != r {
			return true
		}
		switch use := closedCallableParent(parents, id).(type) {
		case *ast.CallExpr:
			ok = ordinaryKeysBuiltin(info, use, "len") && len(use.Args) == 1 && ast.Unparen(use.Args[0]) == id
		case *ast.IndexExpr:
			call, _ := closedCallableParent(parents, use).(*ast.CallExpr)
			if ast.Unparen(use.X) != id || call == nil || ordinaryKeysTarget(info, call) != compare || len(call.Args) != 2 {
				ok = false
				break
			}
			for i, arg := range call.Args {
				idx, _ := ast.Unparen(arg).(*ast.IndexExpr)
				if idx == nil || ordinaryBinaryAnyLocal(info, idx.X) != sig.Params().At(i) {
					ok = false
				}
			}
		default:
			ok = false
		}
		return ok
	})
	return ok
}

func (c *Compiler) ordinaryFreshAnyStringKeys(p *Package, funcs map[*types.Func]*ast.FuncDecl, f *ast.FuncDecl, array, object types.Type) *ast.CallExpr {
	if f == nil || len(f.Body.List) != 1 {
		return nil
	}
	info := p.Info
	fn, _ := info.Defs[f.Name].(*types.Func)
	if fn == nil {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) || !exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	arm := ordinaryKeysTypeCase(info, f.Body.List[0], sig.Params().At(0), object)
	if arm == nil || len(arm.Body) != 3 {
		return nil
	}
	m, _ := info.Implicits[arm].(*types.Var)
	w := ordinaryKeysMake(info, arm.Body[0], array, m)
	rng, _ := arm.Body[1].(*ast.RangeStmt)
	if w == nil || rng == nil || rng.Tok != token.DEFINE || len(rng.Body.List) != 1 ||
		ordinaryBinaryAnyLocal(info, ordinaryKeysResult(arm.Body[2])) != w {
		return nil
	}
	i, k := ordinaryKeysDefined(info, rng.Key), ordinaryKeysDefined(info, rng.Value)
	provider := ordinaryKeysCall(info, rng.X, nil)
	if !ordinaryKeysFill(info, rng.Body.List[0], w, i, k) || provider == nil ||
		!ordinaryKeysUses(info, provider.Args, m) {
		return nil
	}
	return c.ordinaryFreshSortedStringKeys(p, funcs[ordinaryKeysTarget(info, provider)], object)
}

func (c *Compiler) ordinaryFreshSortedStringKeys(p *Package, f *ast.FuncDecl, object types.Type) *ast.CallExpr {
	if f == nil || len(f.Body.List) != 5 {
		return nil
	}
	info, stmts := p.Info, f.Body.List
	fn, _ := info.Defs[f.Name].(*types.Func)
	if fn == nil {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	strs := types.NewSlice(types.Typ[types.String])
	if sig.Params().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), object) ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), strs) {
		return nil
	}
	m := sig.Params().At(0)
	w := ordinaryKeysMake(info, stmts[0], strs, m)
	i := ordinaryKeysZeroInt(info, stmts[1])
	rng, _ := stmts[2].(*ast.RangeStmt)
	if w == nil || i == nil || rng == nil || rng.Tok != token.DEFINE || rng.Value != nil ||
		len(rng.Body.List) != 2 || ordinaryBinaryAnyLocal(info, rng.X) != m ||
		!ordinaryKeysFill(info, rng.Body.List[0], w, i, ordinaryKeysDefined(info, rng.Key)) ||
		ordinaryBinaryAnyLocal(info, ordinaryKeysResult(stmts[4])) != w {
		return nil
	}
	inc, _ := rng.Body.List[1].(*ast.IncDecStmt)
	sort, _ := stmts[3].(*ast.ExprStmt)
	if inc == nil || inc.Tok != token.INC || ordinaryBinaryAnyLocal(info, inc.X) != i || sort == nil {
		return nil
	}
	call := ordinaryKeysCall(info, sort.X, nil)
	if call == nil || !ordinaryKeysUses(info, call.Args, w) {
		return nil
	}
	fun := c.standardImportedFunc(p, call)
	if fun == nil || fun.Pkg() == nil || fun.Pkg().Path() != "sort" ||
		fun.Pkg().Scope().Lookup("Strings") != fun {
		return nil
	}
	ft := fun.Type().(*types.Signature)
	if ft.Recv() != nil || ft.Variadic() || ft.Params().Len() != 1 ||
		!types.Identical(ft.Params().At(0).Type(), strs) || ft.Results().Len() != 0 {
		return nil
	}
	return call
}

func ordinaryKeysTypeCase(info *types.Info, s ast.Stmt, val *types.Var, t types.Type) *ast.CaseClause {
	tw, _ := s.(*ast.TypeSwitchStmt)
	if tw == nil || tw.Init != nil || val == nil {
		return nil
	}
	as, _ := tw.Assign.(*ast.AssignStmt)
	if as == nil || as.Tok != token.DEFINE || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return nil
	}
	a, _ := ast.Unparen(as.Rhs[0]).(*ast.TypeAssertExpr)
	if a == nil || a.Type != nil || ordinaryBinaryAnyLocal(info, a.X) != val {
		return nil
	}
	for _, item := range tw.Body.List {
		arm := item.(*ast.CaseClause)
		if len(arm.List) == 1 && info.Types[arm.List[0]].IsType() && types.Identical(info.TypeOf(arm.List[0]), t) {
			implicit, _ := info.Implicits[arm].(*types.Var)
			if implicit != nil && types.Identical(implicit.Type(), t) {
				return arm
			}
		}
	}
	return nil
}

func ordinaryKeysDefined(info *types.Info, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	v, _ := info.Defs[id].(*types.Var)
	return v
}

func ordinaryKeysBlank(x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && id.Name == "_"
}

func ordinaryKeysUseCount(info *types.Info, body *ast.BlockStmt, v *types.Var, want int) bool {
	count := 0
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && info.Uses[id] == v {
			count++
		}
		return count <= want
	})
	return count == want
}

func ordinaryKeysUses(info *types.Info, args []ast.Expr, slots ...*types.Var) bool {
	if len(args) != len(slots) {
		return false
	}
	for i, v := range slots {
		if v == nil || ordinaryBinaryAnyLocal(info, args[i]) != v {
			return false
		}
	}
	return true
}

func ordinaryKeysAssertion(info *types.Info, expr ast.Expr, src *types.Var, target types.Type) *ast.TypeAssertExpr {
	a, _ := ast.Unparen(expr).(*ast.TypeAssertExpr)
	if a != nil && src != nil && a.Type != nil && ordinaryBinaryAnyLocal(info, a.X) == src &&
		types.Identical(info.TypeOf(a.Type), target) && types.Identical(info.TypeOf(a), target) {
		return a
	}
	return nil
}

func ordinaryKeysResult(s ast.Stmt) ast.Expr {
	if ret, ok := s.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
		return ret.Results[0]
	}
	return nil
}

func ordinaryKeysCall(info *types.Info, expr ast.Expr, fn *types.Func) *ast.CallExpr {
	call, _ := ast.Unparen(expr).(*ast.CallExpr)
	if call != nil && !call.Ellipsis.IsValid() && (fn == nil || ordinaryKeysTarget(info, call) == fn) {
		return call
	}
	return nil
}

func ordinaryKeysTarget(info *types.Info, call *ast.CallExpr) *types.Func {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id != nil {
		f, _ := info.Uses[id].(*types.Func)
		return f
	}
	return nil
}

func ordinaryKeysBuiltin(info *types.Info, call *ast.CallExpr, name string) bool {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return id != nil && !call.Ellipsis.IsValid() && info.Uses[id] == types.Universe.Lookup(name)
}

func ordinaryKeysMake(info *types.Info, s ast.Stmt, want types.Type, m *types.Var) *types.Var {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Rhs) != 1 || len(a.Lhs) != 1 {
		return nil
	}
	make := ordinaryKeysCall(info, a.Rhs[0], nil)
	if make == nil || !ordinaryKeysBuiltin(info, make, "make") || len(make.Args) != 2 ||
		!info.Types[make.Args[0]].IsType() || !types.Identical(info.TypeOf(make.Args[0]), want) {
		return nil
	}
	length := ordinaryKeysCall(info, make.Args[1], nil)
	if length == nil || !ordinaryKeysBuiltin(info, length, "len") || !ordinaryKeysUses(info, length.Args, m) {
		return nil
	}
	return ordinaryKeysDefined(info, a.Lhs[0])
}

func ordinaryKeysZeroInt(info *types.Info, s ast.Stmt) *types.Var {
	d, _ := s.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	gen, _ := d.Decl.(*ast.GenDecl)
	if gen == nil || gen.Tok != token.VAR || len(gen.Specs) != 1 {
		return nil
	}
	v, _ := gen.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	i := ordinaryKeysDefined(info, v.Names[0])
	if i != nil && types.Identical(i.Type(), types.Typ[types.Int]) {
		return i
	}
	return nil
}

func ordinaryKeysFill(info *types.Info, s ast.Stmt, dest, i, k *types.Var) bool {
	a, _ := s.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		dest == nil || i == nil || k == nil || ordinaryBinaryAnyLocal(info, a.Rhs[0]) != k {
		return false
	}
	idx, _ := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
	return idx != nil && ordinaryBinaryAnyLocal(info, idx.X) == dest && ordinaryBinaryAnyLocal(info, idx.Index) == i
}

func ordinaryKeysCompareGuard(info *types.Info, s ast.Stmt, target *types.Func) *ast.CallExpr {
	guard, _ := s.(*ast.IfStmt)
	if guard == nil || guard.Else != nil || len(guard.Body.List) != 1 {
		return nil
	}
	a, _ := guard.Init.(*ast.AssignStmt)
	cond, _ := ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || cond == nil ||
		cond.Op != token.NEQ {
		return nil
	}
	v := ordinaryKeysDefined(info, a.Lhs[0])
	zero := info.Types[cond.Y].Value
	if v == nil || zero == nil || zero.Kind() != constant.Int || constant.Sign(zero) != 0 ||
		ordinaryBinaryAnyLocal(info, cond.X) != v || ordinaryBinaryAnyLocal(info, ordinaryKeysResult(guard.Body.List[0])) != v {
		return nil
	}
	return ordinaryKeysCall(info, a.Rhs[0], target)
}
