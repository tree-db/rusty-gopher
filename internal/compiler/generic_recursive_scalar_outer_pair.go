package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A read-only chain through the proven outer, inner, and node objects.
// Keep each borrow lexical, so later Go statements may still update the
// same physical storage. No Rust references survive this expression.
type recursiveOuterWalk struct {
	typ  types.Type
	rust string
	last *types.Var
}

func (q *recursiveScalarOuterLayout) walk(p *Package, body *recursiveScalarBody, x ast.Expr, recv *types.Var, formal *types.TypeParam) recursiveOuterWalk {
	if listIdent(p.Info, x) == recv {
		return recursiveOuterWalk{types.NewPointer(q.named), "_g_owner.clone()", nil}
	}
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil {
		return recursiveOuterWalk{}
	}
	base := q.walk(p, body, s.X, recv, formal)
	if base.typ == nil {
		return recursiveOuterWalk{}
	}
	pick := p.Info.Selections[s]
	if types.Identical(base.typ, types.NewPointer(q.named)) {
		f := q.field(pick, recv.Type(), formal)
		if f == nil {
			return recursiveOuterWalk{}
		}
		clone := ""
		if q.strong[f] {
			clone = ".clone()"
		}
		return recursiveOuterWalk{f.Type(), "(" + base.rust + ").with(|v| v." + name(f.Name()) + clone + ")", f}
	}
	checkedBase := body.actual(p.Info.TypeOf(s.X))
	if checkedBase == nil || !types.Identical(checkedBase, base.typ) {
		return recursiveOuterWalk{}
	}
	_, f, edge := body.field(pick)
	if f == nil {
		return recursiveOuterWalk{}
	}
	if edge {
		return recursiveOuterWalk{f.Type(), "(" + base.rust + ").load_edge(|v| &v." + name(f.Name()) + ")", f}
	}
	clone := ""
	if _, ok := f.Type().(*types.Pointer); ok {
		clone = ".clone()"
	}
	return recursiveOuterWalk{f.Type(), "(" + base.rust + ").with(|v| v." + name(f.Name()) + clone + ")", f}
}

func (q *recursiveScalarOuterLayout) walkPlan(p *Package, family *recursiveScalarBodyFamily, formal *types.TypeParam) *recursiveScalarBody {
	if q == nil || p == nil || p.Info == nil || family == nil || family.owner == nil || family.node == nil || family.node.runtime == nil ||
		!types.Identical(q.inner.named, family.owner.named) ||
		family.node.runtime.named.TypeArgs().Len() != 1 ||
		family.node.runtime.named.TypeArgs().At(0) != types.Typ[types.Int] {
		return nil
	}
	return &recursiveScalarBody{q: family, p: p, subst: map[*types.TypeParam]types.Type{formal: types.Typ[types.Int]}}
}

func (q *recursiveScalarOuterLayout) rustNodeNilGetter(p *Package, family *recursiveScalarBodyFamily, d *ast.FuncDecl) string {
	f, s, formal := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 || s.Results().At(0).Name() != "" ||
		s.Results().At(0).Type() != types.Typ[types.Bool] || len(d.Body.List) != 1 {
		return ""
	}
	body := q.walkPlan(p, family, formal)
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if body == nil || ret == nil || len(ret.Results) != 1 {
		return ""
	}
	x, _ := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if x == nil || (x.Op != token.EQL && x.Op != token.NEQ) {
		return ""
	}
	a, b := x.X, x.Y
	if listIdent(p.Info, a) == types.Universe.Lookup("nil") {
		a, b = b, a
	}
	walk := q.walk(p, body, a, s.Recv(), formal)
	if listIdent(p.Info, b) != types.Universe.Lookup("nil") ||
		!types.Identical(walk.typ, types.NewPointer(family.node.runtime.named)) {
		return ""
	}
	neg := ""
	if x.Op == token.NEQ {
		neg = "!"
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) -> bool { %s(%s).is_nil() } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), neg, walk.rust)
}

// The false tuple must be from actual zero initialization of the receiver's
// scalar formal. The builtin bool objects, actual conditional method, and
// ordered tuple result are checked separately from the success path.
func recursiveOuterZeroPair(p *Package, body *ast.BlockStmt, formal *types.TypeParam) bool {
	if body == nil || len(body.List) != 2 {
		return false
	}
	d, _ := body.List[0].(*ast.DeclStmt)
	r, _ := body.List[1].(*ast.ReturnStmt)
	if d == nil || r == nil || len(r.Results) != 2 ||
		listIdent(p.Info, r.Results[1]) != types.Universe.Lookup("false") {
		return false
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return false
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) != 0 || v.Names[0].Name == "_" {
		return false
	}
	slot, _ := p.Info.Defs[v.Names[0]].(*types.Var)
	return slot != nil && types.Identical(slot.Type(), formal) && listIdent(p.Info, r.Results[0]) == slot
}

// A pair-producing method uses the already verified exact nil predicate,
// and only an authentic checked (zero, false) return. The source's released
// receiver can be read again by its later, independently checked suffix.
func (q *recursiveScalarOuterLayout) tryPairStart(p *Package, family *recursiveScalarBodyFamily, d, nilCheck *ast.FuncDecl) (*types.Func, *types.Signature, *types.TypeParam, *types.Func) {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 2 || len(d.Body.List) < 2 ||
		s.Results().At(0).Name() != "" || s.Results().At(1).Name() != "" ||
		!types.Identical(s.Results().At(0).Type(), tp) || s.Results().At(1).Type() != types.Typ[types.Bool] ||
		q.rustNodeNilGetter(p, family, nilCheck) == "" {
		return nil, nil, nil, nil
	}
	zero, _ := d.Body.List[0].(*ast.IfStmt)
	if zero == nil || zero.Init != nil || zero.Else != nil || !recursiveOuterZeroPair(p, zero.Body, tp) {
		return nil, nil, nil, nil
	}
	call, _ := ast.Unparen(zero.Cond).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil, nil, nil, nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != s.Recv() {
		return nil, nil, nil, nil
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 ||
		!types.Identical(pick.Recv(), s.Recv().Type()) {
		return nil, nil, nil, nil
	}
	target, _ := pick.Obj().(*types.Func)
	if target == nil || target.Origin() != p.Info.Defs[nilCheck.Name] {
		return nil, nil, nil, nil
	}
	return f, s, tp, target
}

func (q *recursiveScalarOuterLayout) rustTryReadPair(p *Package, family *recursiveScalarBodyFamily, d, nilCheck *ast.FuncDecl) string {
	f, s, tp, target := q.tryPairStart(p, family, d, nilCheck)
	if f == nil || len(d.Body.List) != 2 {
		return ""
	}
	ok, _ := d.Body.List[1].(*ast.ReturnStmt)
	if ok == nil || len(ok.Results) != 2 || listIdent(p.Info, ok.Results[1]) != types.Universe.Lookup("true") {
		return ""
	}
	bound := q.walkPlan(p, family, tp)
	if bound == nil {
		return ""
	}
	cell := q.walk(p, bound, ok.Results[0], s.Recv(), tp)
	if cell.typ != types.Typ[types.Int] || cell.last == nil {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) -> (i64, bool) { if %s::%s(_g_owner.clone()) { return (0, false); } (%s, true) } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), q.symbol, name(target.Name()), cell.rust)
}

// The target method must resolve to the selected original List method and
// accept the same node carrier. No assumption about API spelling or a
// replaceable list implementation grants this authority.
func preparedRecursiveOuterNodeMethod(p *Package, family *recursiveScalarBodyFamily, ctor *ast.FuncDecl,
	ctorSymbol string, target *types.Func, receiverRust string) *recursiveOuterDirectMethod {
	if family == nil || p == nil || target == nil || receiverRust == "" {
		return nil
	}
	rendered, at := family.prepareRecursiveScalarBodies(p, ctor, ctorSymbol)
	if at != nil || rendered == nil {
		return nil
	}
	for decl := range rendered {
		f, _ := p.Info.Defs[decl.Name].(*types.Func)
		if decl.Recv == nil || f == nil || f.Origin() != target.Origin() {
			continue
		}
		bind := bindRecursiveScalarMethod(family.owner.named, f, []*types.Named{family.node.runtime.named, family.owner.named})
		if bind == nil {
			return nil
		}
		s := bind.resolved.Type().(*types.Signature)
		if s.Results().Len() == 0 && s.Params().Len() == 1 &&
			types.Identical(s.Params().At(0).Type(), types.NewPointer(family.node.runtime.named)) {
			return &recursiveOuterDirectMethod{f.Origin(), family.owner.named, receiverRust}
		}
	}
	return nil
}

func (q *recursiveScalarOuterLayout) rustTryTakePair(p *Package, family *recursiveScalarBodyFamily, d, nilCheck *ast.FuncDecl, remove *recursiveOuterDirectMethod) string {
	f, sig, tp, pred := q.tryPairStart(p, family, d, nilCheck)
	if f == nil || len(d.Body.List) != 5 || remove == nil || !types.Identical(remove.concrete, q.inner.named) {
		return ""
	}
	body := q.walkPlan(p, family, tp)
	assign, _ := d.Body.List[1].(*ast.AssignStmt)
	invoke, _ := d.Body.List[2].(*ast.ExprStmt)
	sub, _ := d.Body.List[3].(*ast.IncDecStmt)
	ret, _ := d.Body.List[4].(*ast.ReturnStmt)
	if body == nil || assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 ||
		invoke == nil || sub == nil || sub.Tok != token.DEC || ret == nil || len(ret.Results) != 2 ||
		listIdent(p.Info, ret.Results[1]) != types.Universe.Lookup("true") {
		return ""
	}
	id, _ := assign.Lhs[0].(*ast.Ident)
	saved, _ := p.Info.Defs[id].(*types.Var)
	if saved == nil || id.Name == "_" || !types.Identical(saved.Type(), tp) || listIdent(p.Info, ret.Results[0]) != saved {
		return ""
	}
	c := q.walk(p, body, assign.Rhs[0], sig.Recv(), tp)
	if c.typ != types.Typ[types.Int] || c.last == nil {
		return ""
	}
	call, _ := ast.Unparen(invoke.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return ""
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return ""
	}
	method, _ := pick.Obj().(*types.Func)
	if method == nil || method.Origin() != remove.origin {
		return ""
	}
	host := q.walk(p, body, sel.X, sig.Recv(), tp)
	arg := q.walk(p, body, call.Args[0], sig.Recv(), tp)
	if !types.Identical(host.typ, types.NewPointer(q.inner.named)) ||
		!types.Identical(arg.typ, types.NewPointer(family.node.runtime.named)) {
		return ""
	}
	dec, _ := ast.Unparen(sub.X).(*ast.SelectorExpr)
	if dec == nil || listIdent(p.Info, dec.X) != sig.Recv() {
		return ""
	}
	count := q.field(p.Info.Selections[dec], sig.Recv().Type(), tp)
	if count == nil || count.Type() != types.Typ[types.Int] {
		return ""
	}
	// Read the payload before the original live receiver and arg reads.
	// Do not hold a borrowed Rust row across removal or the counter store.
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) -> (i64, bool) { if %s::%s(_g_owner.clone()) { return (0, false); } let _g_contents = %s; let _g_inner = %s; let _g_arg = %s; %s::%s(_g_inner, _g_arg); _g_owner.with_mut(|v| v.%s = v.%s.wrapping_sub(1)); (_g_contents, true) } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), q.symbol, name(pred.Name()), c.rust, host.rust, arg.rust,
		remove.receiverRust, name(method.Name()), name(count.Name()), name(count.Name()))
}
