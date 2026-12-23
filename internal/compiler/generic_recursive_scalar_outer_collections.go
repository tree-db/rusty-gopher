package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const recursiveOuterIntSlice = "crate::go_slice::Slice<i64>"

// This plan reports the allocation boundary to its eventual closed
// caller. A range can allocate at most the captured Slice header's
// length. A forwarding closure that appends during a node walk instead
// needs a finite topology proof for each reachable call, including
// transitive calls. Current code does not install either plan.
type recursiveOuterAllocation uint8

const (
	recursiveOuterFixedAllocations recursiveOuterAllocation = iota
	recursiveOuterBySliceLength
	recursiveOuterByNodeTraversal
	recursiveOuterForwardedCallback // budget comes from the actual forwarded callback at each caller
)

type recursiveOuterCollectionBody struct {
	origin     *types.Func
	rust       string
	allocation recursiveOuterAllocation
}

func recursiveOuterDefined(p *Package, stmt ast.Stmt) (*types.Var, ast.Expr) {
	x, rhs := listAssign(stmt, token.DEFINE)
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" || rhs == nil {
		return nil, nil
	}
	slot, _ := p.Info.Defs[id].(*types.Var)
	return slot, rhs
}

func recursiveOuterIntZero(info *types.Info, x ast.Expr) bool {
	v := info.Types[ast.Unparen(x)]
	return v.Value != nil && v.Value.Kind() == constant.Int && constant.Sign(v.Value) == 0 &&
		(v.Type == types.Typ[types.Int] || v.Type == types.Typ[types.UntypedInt])
}

func recursiveOuterScalarSlice(typ types.Type, param *types.TypeParam) bool {
	slice, _ := typ.(*types.Slice)
	return slice != nil && types.Identical(slice.Elem(), param)
}

func (q *recursiveScalarOuterLayout) plannedCounterSlice(p *Package, stmt ast.Stmt,
	recv *types.Var, formal *types.TypeParam) (*types.Var, *types.Var) {
	slot, source := recursiveOuterDefined(p, stmt)
	call, _ := ast.Unparen(source).(*ast.CallExpr)
	if slot == nil || !recursiveOuterScalarSlice(slot.Type(), formal) || call == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		listIdent(p.Info, call.Fun) != types.Universe.Lookup("make") ||
		!p.Info.Types[ast.Unparen(call.Args[0])].IsType() ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), slot.Type()) ||
		!types.Identical(p.Info.TypeOf(call), slot.Type()) {
		return nil, nil
	}
	sel, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != recv {
		return nil, nil
	}
	counter := q.field(p.Info.Selections[sel], recv.Type(), formal)
	if counter == nil || counter.Type() != types.Typ[types.Int] {
		return nil, nil
	}
	return slot, counter
}

func recursiveOuterReturnSlot(p *Package, stmt ast.Stmt, want *types.Var) bool {
	r, _ := stmt.(*ast.ReturnStmt)
	return want != nil && r != nil && len(r.Results) == 1 && listIdent(p.Info, r.Results[0]) == want
}

func recursiveOuterIndexStore(p *Package, stmt ast.Stmt, slot, i *types.Var) ast.Expr {
	a, _ := stmt.(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	idx, _ := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
	if idx == nil || listIdent(p.Info, idx.X) != slot || listIdent(p.Info, idx.Index) != i {
		return nil
	}
	return a.Rhs[0]
}

func recursiveOuterIncrement(p *Package, stmt ast.Stmt, i *types.Var) bool {
	step, _ := stmt.(*ast.IncDecStmt)
	return step != nil && step.Tok == token.INC && listIdent(p.Info, step.X) == i
}

func recursiveOuterCountedSliceIndex(p *Package, loop *ast.ForStmt, slot *types.Var) *types.Var {
	if loop == nil || loop.Init == nil || loop.Cond == nil || loop.Post == nil || loop.Body == nil {
		return nil
	}
	i, zero := recursiveOuterDefined(p, loop.Init)
	test, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if i == nil || i.Type() != types.Typ[types.Int] || !recursiveOuterIntZero(p.Info, zero) ||
		test == nil || test.Op != token.LSS || listIdent(p.Info, test.X) != i ||
		!recursiveOuterIncrement(p, loop.Post, i) {
		return nil
	}
	n, _ := ast.Unparen(test.Y).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 ||
		listIdent(p.Info, n.Fun) != types.Universe.Lookup("len") ||
		listIdent(p.Info, n.Args[0]) != slot {
		return nil
	}
	return i
}

func recursiveOuterFreshSlice(counter *types.Var) string {
	return "crate::go_slice::Slice::<i64>::make(usize::try_from(_g_owner.with(|v| v." +
		name(counter.Name()) + ")).expect(\"slice length out of range\"), None)"
}

// A drain returns the genuine Slice length/capacity, not the topology
// length. The checked for-loop guarantees its destination index is in
// bounds; each original fallible method call occurs before its store.
func (q *recursiveScalarOuterLayout) planCountedDrain(p *Package, d *ast.FuncDecl,
	take *recursiveOuterStringPanicBody) *recursiveOuterCollectionBody {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !recursiveOuterScalarSlice(s.Results().At(0).Type(), tp) ||
		len(d.Body.List) != 3 || take == nil || take.owner != q ||
		take.origin == nil || take.rust == "" {
		return nil
	}
	slot, count := q.plannedCounterSlice(p, d.Body.List[0], s.Recv(), tp)
	loop, _ := d.Body.List[1].(*ast.ForStmt)
	if slot == nil || count == nil || !recursiveOuterReturnSlot(p, d.Body.List[2], slot) {
		return nil
	}
	i := recursiveOuterCountedSliceIndex(p, loop, slot)
	if i == nil || len(loop.Body.List) != 1 {
		return nil
	}
	call, _ := ast.Unparen(recursiveOuterIndexStore(p, loop.Body.List[0], slot, i)).(*ast.CallExpr)
	if !recursiveOuterOwnCall(p, call, take.origin, s.Recv(), 0) {
		return nil
	}
	return &recursiveOuterCollectionBody{f, fmt.Sprintf(
		"impl %s { pub fn %s(_g_owner: %s) -> %s { let _g_slice = %s; for _g_index in 0.._g_slice.len() { let _g_value = %s::%s(_g_owner.clone()); _g_slice.set(usize::try_from(_g_index).expect(\"index out of range\"), _g_value); } _g_slice } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), recursiveOuterIntSlice, recursiveOuterFreshSlice(count),
		q.symbol, name(take.origin.Name())), recursiveOuterFixedAllocations}
}

func recursiveOuterZeroIndex(p *Package, stmt ast.Stmt) *types.Var {
	d, _ := stmt.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Values) != 0 || len(v.Names) != 1 || v.Names[0].Name == "_" {
		return nil
	}
	i, _ := p.Info.Defs[v.Names[0]].(*types.Var)
	if i != nil && i.Type() == types.Typ[types.Int] {
		return i
	}
	return nil
}

func recursiveOuterScalarClosure(p *Package, expr ast.Expr, tp *types.TypeParam,
	statements int) (*ast.BlockStmt, *types.Var) {
	lit, _ := ast.Unparen(expr).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != statements {
		return nil, nil
	}
	s, _ := p.Info.TypeOf(lit).(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != 1 || s.Results().Len() != 0 {
		return nil, nil
	}
	v := s.Params().At(0)
	if v.Name() == "_" || v.Name() == "" || !types.Identical(v.Type(), tp) {
		return nil, nil
	}
	return lit.Body, v
}

// A retained walk uses the producer's live Node.Each. It captures the
// actual local Slice and index cell, so a count/shape mismatch follows
// the original checked store and an underfill leaves zeroes untouched.
func (q *recursiveScalarOuterLayout) planCountedSnapshot(p *Package, family *recursiveScalarBodyFamily,
	d *ast.FuncDecl, walk *recursiveScalarCallableMethod) *recursiveOuterCollectionBody {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !recursiveOuterScalarSlice(s.Results().At(0).Type(), tp) ||
		len(d.Body.List) != 4 || walk == nil || walk.origin == nil {
		return nil
	}
	slot, count := q.plannedCounterSlice(p, d.Body.List[0], s.Recv(), tp)
	i := recursiveOuterZeroIndex(p, d.Body.List[1])
	call := recursiveOuterExprCall(d.Body.List[2])
	sel := recursiveOuterSelectedCall(p, call, walk.origin, 1)
	if slot == nil || count == nil || i == nil || sel == nil ||
		!recursiveOuterReturnSlot(p, d.Body.List[3], slot) {
		return nil
	}
	body := q.walkPlan(p, family, tp)
	if body == nil || !types.Identical(walk.concrete, family.node.runtime.named) {
		return nil
	}
	node := q.walk(p, body, sel.X, s.Recv(), tp)
	code, value := recursiveOuterScalarClosure(p, call.Args[0], tp, 2)
	if !types.Identical(node.typ, types.NewPointer(walk.concrete)) || code == nil ||
		listIdent(p.Info, recursiveOuterIndexStore(p, code.List[0], slot, i)) != value ||
		!recursiveOuterIncrement(p, code.List[1], i) {
		return nil
	}
	return &recursiveOuterCollectionBody{f, fmt.Sprintf(
		"impl %s { pub fn %s(_g_owner: %s) -> %s { let _g_slice = %s; let mut _g_index = 0i64; let _g_head = %s; %s::%s(_g_head, Some(&mut |_g_value| { _g_slice.set(usize::try_from(_g_index).expect(\"index out of range\"), _g_value); _g_index = _g_index.wrapping_add(1); })); _g_slice } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), recursiveOuterIntSlice, recursiveOuterFreshSlice(count),
		node.rust, walk.receiverRust, name(walk.origin.Name())), recursiveOuterFixedAllocations}
}

func recursiveOuterOwnFactory(p *Package, x ast.Expr, ctor *types.Func,
	n *types.Named, tp *types.TypeParam) bool {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || ctor == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	inst, _ := ast.Unparen(call.Fun).(*ast.IndexExpr)
	if inst == nil {
		return false
	}
	id, _ := ast.Unparen(inst.X).(*ast.Ident)
	found, ok := p.Info.Instances[id]
	ptr, _ := p.Info.TypeOf(call).(*types.Pointer)
	return id != nil && p.Info.Uses[id] == ctor && ok && found.TypeArgs.Len() == 1 &&
		types.Identical(found.TypeArgs.At(0), tp) && ptr != nil &&
		recursiveScalarTemplateNamed(ptr.Elem(), n.Origin(), tp)
}

func recursiveOuterSliceConstraint(slice, elem *types.TypeParam) bool {
	constraint, _ := slice.Constraint().Underlying().(*types.Interface)
	if constraint == nil || constraint.NumMethods() != 0 || constraint.NumEmbeddeds() != 1 {
		return false
	}
	set, _ := constraint.EmbeddedType(0).(*types.Union)
	return set != nil && set.Len() == 1 && set.Term(0).Tilde() &&
		recursiveOuterScalarSlice(set.Term(0).Type(), elem)
}

// Of's slice range snapshots only the incoming header. Each read is
// from the actual backing at that iteration and is handed to the exact
// producer method. An unnamed or named slice with underlying []int has
// the same header; no element copy, re-slice or growth is substituted.
func (q *recursiveScalarOuterLayout) planSliceFactory(p *Package, d, ctor, push *ast.FuncDecl, ctorSymbol, symbol string,
	supplier *recursiveScalarFactoryBinding, appendOne *recursiveOuterDirectMethod) *recursiveOuterCollectionBody {
	if q == nil || p == nil || p.Info == nil || d == nil || d.Body == nil || d.Recv != nil ||
		len(d.Body.List) != 3 || symbol == "" ||
		q.rustConstructor(p, ctor, ctorSymbol, supplier) == "" || q.rustForwardThenCount(p, push, appendOne) == "" {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Parent() != p.Type.Scope() || f.Name() == "_" {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.TypeParams().Len() != 2 || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 ||
		s.Params().At(0).Name() == "_" || s.Params().At(0).Name() == "" || s.Results().At(0).Name() != "" {
		return nil
	}
	sliceParam, formal := s.TypeParams().At(0), s.TypeParams().At(1)
	ptr, _ := s.Results().At(0).Type().(*types.Pointer)
	if ptr == nil || !recursiveScalarTemplateNamed(ptr.Elem(), q.named.Origin(), formal) ||
		!unconstrainedParam(formal) || !recursiveOuterSliceConstraint(sliceParam, formal) ||
		!types.Identical(s.Params().At(0).Type(), sliceParam) {
		return nil
	}
	slot, init := recursiveOuterDefined(p, d.Body.List[0])
	origin, _ := p.Info.Defs[ctor.Name].(*types.Func)
	loop, _ := d.Body.List[1].(*ast.RangeStmt)
	if slot == nil || !types.Identical(slot.Type(), ptr) || !recursiveOuterOwnFactory(p, init, origin, q.named, formal) ||
		loop == nil || loop.Tok != token.DEFINE || listIdent(p.Info, loop.X) != s.Params().At(0) ||
		loop.Body == nil || len(loop.Body.List) != 1 || !recursiveOuterReturnSlot(p, d.Body.List[2], slot) {
		return nil
	}
	k, _ := loop.Key.(*ast.Ident)
	v, _ := loop.Value.(*ast.Ident)
	arg, _ := p.Info.Defs[v].(*types.Var)
	method, _ := p.Info.Defs[push.Name].(*types.Func)
	call := recursiveOuterExprCall(loop.Body.List[0])
	if k == nil || k.Name != "_" || arg == nil || v.Name == "_" ||
		!types.Identical(arg.Type(), formal) || !recursiveOuterOwnCall(p, call, method, slot, 1) ||
		listIdent(p.Info, call.Args[0]) != arg {
		return nil
	}
	return &recursiveOuterCollectionBody{f, fmt.Sprintf(
		"pub fn %s(_g_source: %s) -> %s { let _g_owner = %s(); let _g_range_end = _g_source.len(); for _g_index in 0.._g_range_end { let _g_value = _g_source.get(usize::try_from(_g_index).expect(\"index out of range\")); %s::%s(_g_owner.clone(), _g_value); } _g_owner }\n",
		symbol, recursiveOuterIntSlice, recursiveScalarOuterPtr(q.symbol), ctorSymbol, q.symbol, name(method.Name())),
		recursiveOuterBySliceLength}
}

// The copied owner is fresh, but the traversal reads the source
// links in the otherwise unmodified provider. A caller certificate
// still has to exclude unbounded allocating walks.
func (q *recursiveScalarOuterLayout) planRetainedCopy(p *Package, family *recursiveScalarBodyFamily,
	d, ctor, each, push *ast.FuncDecl, ctorSymbol string, supplier *recursiveScalarFactoryBinding,
	walk *recursiveScalarCallableMethod, appendOne *recursiveOuterDirectMethod) *recursiveOuterCollectionBody {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || len(d.Body.List) != 3 ||
		q.rustConstructor(p, ctor, ctorSymbol, supplier) == "" ||
		q.rustDirectCallableForward(p, family, each, walk) == "" ||
		q.rustForwardThenCount(p, push, appendOne) == "" {
		return nil
	}
	target, rhs := recursiveOuterDefined(p, d.Body.List[0])
	origin, _ := p.Info.Defs[ctor.Name].(*types.Func)
	fwd, _ := p.Info.Defs[each.Name].(*types.Func)
	insert, _ := p.Info.Defs[push.Name].(*types.Func)
	call := recursiveOuterExprCall(d.Body.List[1])
	if target == nil || !types.Identical(s.Recv().Type(), s.Results().At(0).Type()) ||
		!types.Identical(target.Type(), s.Results().At(0).Type()) ||
		!recursiveOuterOwnFactory(p, rhs, origin, q.named, tp) ||
		!recursiveOuterOwnCall(p, call, fwd, s.Recv(), 1) ||
		!recursiveOuterReturnSlot(p, d.Body.List[2], target) {
		return nil
	}
	body, value := recursiveOuterScalarClosure(p, call.Args[0], tp, 1)
	if body == nil {
		return nil
	}
	appendCall := recursiveOuterExprCall(body.List[0])
	if !recursiveOuterOwnCall(p, appendCall, insert, target, 1) ||
		listIdent(p.Info, appendCall.Args[0]) != value {
		return nil
	}
	return &recursiveOuterCollectionBody{f, fmt.Sprintf(
		"impl %s { pub fn %s(_g_owner: %s) -> %s { let _g_new = %s(); %s::%s(_g_owner, Some(&mut |_g_value| %s::%s(_g_new.clone(), _g_value))); _g_new } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), recursiveScalarOuterPtr(q.symbol),
		ctorSymbol, q.symbol, name(fwd.Name()), q.symbol, name(insert.Name())), recursiveOuterByNodeTraversal}
}
