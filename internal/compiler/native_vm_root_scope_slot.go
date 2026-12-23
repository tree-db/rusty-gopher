package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// The real Compile root takes a live scope pointer into a once-used patch
// thunk. The reserved code slot is appended now; the instruction is built
// from the final id/count only after the original successful compile call.
// This plan never grants the other lazy/deferred callbacks in compiler.go.
type nativeVMRootScopeSlot struct {
	p          *Package
	vars       *nativeCLIArgumentVariables
	words      *ordinaryWordRecordPlan
	compile    *types.Func
	owner      *types.Var
	scope      *types.Var
	scopeID    *types.Var
	scopeCount *types.Var
	vector     *types.Var
	ctor       *types.Func
	lazy       *types.Func
	bind       *ast.AssignStmt
	apply      *ast.ExprStmt
	instr      ast.Expr
	start      *ast.CallExpr
	rootRange  *ast.RangeStmt
	rootStore  *ast.CompositeLit
	storeWord  *ast.CallExpr
}

func prepareNativeVMRootScopeSlot(vars *nativeCLIArgumentVariables, words *ordinaryWordRecordPlan,
	scopeOp, storeOp *types.Const) *nativeVMRootScopeSlot {
	if vars == nil || vars.compile == nil || vars.source == nil || vars.retained == nil ||
		vars.retained.owner == nil || vars.optionField == nil || words == nil || words.owner == nil ||
		words.pkg == nil || words.pkg != vars.retained.pkg || words.pkg.Info == nil ||
		words.pkg.Type == nil || scopeOp == nil || storeOp == nil || scopeOp == storeOp ||
		scopeOp.Pkg() != words.pkg.Type || storeOp.Pkg() != words.pkg.Type ||
		!types.Identical(scopeOp.Type(), words.discriminant.Type()) || !types.Identical(storeOp.Type(), scopeOp.Type()) {
		return nil
	}
	p := words.pkg
	sel, _ := ast.Unparen(vars.compile.Fun).(*ast.SelectorExpr)
	if sel == nil || vars.source.p == nil || vars.source.p.Info == nil {
		return nil
	}
	f, _ := vars.source.p.Info.Uses[sel.Sel].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() ||
		!nativeCLIArgumentImportedCall(vars.source.p, vars.compile, f) {
		return nil
	}
	d := logicalDecl(p, f)
	sig, _ := f.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 13 || sig == nil ||
		!sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 2 {
		return nil
	}
	b := d.Body.List
	newOwner := nativeVMF64Assignment(b[0], token.DEFINE, 1, 1)
	builtin := nativeVMF64Assignment(b[2], token.ASSIGN, 1, 1)
	newScope := nativeVMF64Assignment(b[3], token.DEFINE, 1, 1)
	initScopes := nativeVMF64Assignment(b[4], token.ASSIGN, 1, 1)
	bind := nativeVMF64Assignment(b[5], token.DEFINE, 1, 1)
	loop, _ := b[6].(*ast.RangeStmt)
	check, _ := b[8].(*ast.IfStmt)
	apply, _ := b[9].(*ast.ExprStmt)
	if newOwner == nil || builtin == nil || newScope == nil || initScopes == nil ||
		bind == nil || loop == nil || check == nil || apply == nil {
		return nil
	}
	c := ordinaryKeysDefined(p.Info, newOwner.Lhs[0])
	s := ordinaryKeysDefined(p.Info, newScope.Lhs[0])
	patch := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	fresh, _ := ast.Unparen(newOwner.Rhs[0]).(*ast.UnaryExpr)
	if c == nil || s == nil || patch == nil || fresh == nil || fresh.Op != token.AND ||
		!types.Identical(c.Type(), types.NewPointer(vars.retained.owner)) {
		return nil
	}
	ownerLit, _ := ast.Unparen(fresh.X).(*ast.CompositeLit)
	if ownerLit == nil || len(ownerLit.Elts) != 0 || !types.Identical(p.Info.TypeOf(ownerLit), vars.retained.owner) {
		return nil
	}
	first, firstSel, ctor1 := ordinaryNormalizeBoundCall(p, builtin.Rhs[0])
	next, nextSel, ctor := ordinaryNormalizeBoundCall(p, newScope.Rhs[0])
	builtinField := nativeVMEntryDirectField(p, builtin.Lhs[0], c)
	scopes := nativeVMEntryDirectField(p, initScopes.Lhs[0], c)
	scopeLit, _ := ast.Unparen(initScopes.Rhs[0]).(*ast.CompositeLit)
	if first == nil || firstSel == nil || ctor1 == nil || next == nil || nextSel == nil || ctor == nil ||
		ctor != ctor1 || len(first.Args) != 0 || len(next.Args) != 0 || first.Ellipsis.IsValid() || next.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, firstSel.X, c) || !nativeVMWireStackRef(p, nextSel.X, c) ||
		builtinField == nil || !types.Identical(builtinField.Type(), s.Type()) || scopes == nil || scopeLit == nil ||
		len(scopeLit.Elts) != 1 || !types.Identical(p.Info.TypeOf(scopeLit), scopes.Type()) {
		return nil
	}
	initial := scopeLit.Elts[0]
	if !nativeVMWireStackRef(p, initial, s) {
		return nil
	}
	sl, _ := types.Unalias(scopes.Type()).(*types.Slice)
	if sl == nil || !types.Identical(sl.Elem(), s.Type()) {
		return nil
	}
	call, selected, lazy := ordinaryNormalizeBoundCall(p, bind.Rhs[0])
	if call == nil || selected == nil || lazy == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, selected.X, c) {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	pointer := types.NewPointer(words.owner)
	vector := nativeVMRootScopeLazyVector(p, lazy, c.Type(), pointer)
	if vector == nil || lit == nil || lit.Body == nil || len(lit.Body.List) != 1 ||
		!nativeVMRootScopeFnType(p.Info.TypeOf(lit), pointer) || !nativeVMRootScopeFnType(patch.Type(), nil) {
		return nil
	}
	res := nativeVMWireStackReturn(lit.Body.List[0])
	rec, vv := nativeVMRootScopeInstruction(p, res, words, scopeOp)
	if rec == nil || ordinaryWordArraySize(p.Info.TypeOf(vv)) != 3 || words.boxes[vv] != 3 {
		return nil
	}
	tuple, _ := ast.Unparen(vv).(*ast.CompositeLit)
	if tuple == nil || len(tuple.Elts) != 3 || !nativeVMEntryInt(p, tuple.Elts[2], 0) {
		return nil
	}
	id := nativeVMEntryDirectField(p, tuple.Elts[0], s)
	count := nativeVMEntryDirectField(p, tuple.Elts[1], s)
	if id == nil || count == nil || id == count ||
		!types.Identical(id.Type(), types.Typ[types.Int]) || !types.Identical(count.Type(), types.Typ[types.Int]) {
		return nil
	}

	seal, _ := ast.Unparen(apply.X).(*ast.CallExpr)
	if seal == nil || len(seal.Args) != 0 || seal.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, seal.Fun, patch) || !nativeCLIArgSingleUse(p, d.Body, patch, seal.Fun) {
		return nil
	}
	// The single captured scope local is not reassigned or passed by
	// reference; its live fields may (and do) change before apply.
	usesScope := map[ast.Node]bool{
		ast.Unparen(initial): true,
		ast.Unparen(ast.Unparen(tuple.Elts[0]).(*ast.SelectorExpr).X): true,
		ast.Unparen(ast.Unparen(tuple.Elts[1]).(*ast.SelectorExpr).X): true,
	}
	for n := range ast.Preorder(d.Body) {
		ident, _ := n.(*ast.Ident)
		if ident != nil && p.Info.Uses[ident] == s {
			if !usesScope[ident] {
				return nil
			}
			delete(usesScope, ident)
		}
	}
	if len(usesScope) != 0 {
		return nil
	}
	start := nativeVMRootScopeCompileCall(p, check, c, sig.Params().At(0))
	last, _ := b[12].(*ast.ReturnStmt)
	if start == nil || last == nil || len(last.Results) != 2 ||
		!nativeVMRootScopeReturnsVector(p, last.Results[0], c, vector) {
		return nil
	}
	store, word := nativeVMRootScopeStore(p, loop, c, vars.optionField, vector, words, storeOp)
	if store == nil {
		return nil
	}
	return &nativeVMRootScopeSlot{
		p: p, vars: vars, words: words, compile: f, owner: c, scope: s,
		scopeID: id, scopeCount: count, vector: vector, ctor: ctor, lazy: lazy,
		bind: bind, apply: apply, instr: res, start: start, rootRange: loop, rootStore: store, storeWord: word,
	}
}

func nativeVMRootScopeFnType(t, result types.Type) bool {
	if t == nil {
		return false
	}
	sig, _ := types.Unalias(t).Underlying().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 0 {
		return false
	}
	if result == nil {
		return sig.Results().Len() == 0
	}
	return sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), result)
}

func nativeVMRootScopeLazyVector(p *Package, lazy *types.Func, owner, pointer types.Type) *types.Var {
	sig, _ := lazy.Type().(*types.Signature)
	d := logicalDecl(p, lazy)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), owner) ||
		sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!nativeVMRootScopeFnType(sig.Params().At(0).Type(), pointer) || !nativeVMRootScopeFnType(sig.Results().At(0).Type(), nil) ||
		d == nil || d.Body == nil || len(d.Body.List) != 3 {
		return nil
	}
	a := nativeVMF64Assignment(d.Body.List[0], token.DEFINE, 1, 1)
	b := nativeVMF64Assignment(d.Body.List[1], token.ASSIGN, 1, 1)
	lit, _ := nativeVMWireStackReturn(d.Body.List[2]).(*ast.FuncLit)
	if a == nil || b == nil || lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
		return nil
	}
	index := ordinaryKeysDefined(p.Info, a.Lhs[0])
	length := nativeCLIArgBuiltin(p, a.Rhs[0], "len", 1)
	app := nativeCLIArgBuiltin(p, b.Rhs[0], "append", 2)
	c := sig.Recv()
	buf := nativeVMEntryDirectField(p, b.Lhs[0], c)
	if index == nil || length == nil || app == nil || buf == nil ||
		nativeVMEntryDirectField(p, length.Args[0], c) != buf ||
		nativeVMEntryDirectField(p, app.Args[0], c) != buf || !p.Info.Types[app.Args[1]].IsNil() {
		return nil
	}
	sl, _ := types.Unalias(buf.Type()).(*types.Slice)
	if sl == nil || !types.Identical(sl.Elem(), pointer) {
		return nil
	}
	store := nativeVMF64Assignment(lit.Body.List[0], token.ASSIGN, 1, 1)
	if store == nil {
		return nil
	}
	dst, _ := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	makeCode, _ := ast.Unparen(store.Rhs[0]).(*ast.CallExpr)
	if dst == nil || makeCode == nil || len(makeCode.Args) != 0 || makeCode.Ellipsis.IsValid() ||
		nativeVMEntryDirectField(p, dst.X, c) != buf || !nativeVMWireStackRef(p, dst.Index, index) ||
		!nativeVMWireStackRef(p, makeCode.Fun, sig.Params().At(0)) {
		return nil
	}
	return buf
}

func nativeVMRootScopeInstruction(p *Package, expr ast.Expr, words *ordinaryWordRecordPlan,
	op *types.Const) (*ast.CompositeLit, ast.Expr) {
	addr, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND || !types.Identical(p.Info.TypeOf(addr), types.NewPointer(words.owner)) {
		return nil, nil
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 2 {
		return nil, nil
	}
	has := false
	var payload ast.Expr
	for _, raw := range lit.Elts {
		kv, _ := raw.(*ast.KeyValueExpr)
		if kv == nil {
			return nil, nil
		}
		id, _ := ast.Unparen(kv.Key).(*ast.Ident)
		if id == nil {
			return nil, nil
		}
		switch p.Info.Uses[id] {
		case words.discriminant:
			tag, _ := ast.Unparen(kv.Value).(*ast.Ident)
			if tag == nil || p.Info.Uses[tag] != op {
				return nil, nil
			}
			has = true
		case words.payload:
			payload = ast.Unparen(kv.Value)
		default:
			return nil, nil
		}
	}
	if !has || payload == nil {
		return nil, nil
	}
	return lit, payload
}

func nativeVMRootScopeCompileCall(p *Package, g *ast.IfStmt, owner, query *types.Var) *ast.CallExpr {
	if g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return nil
	}
	a := nativeVMF64Assignment(g.Init, token.DEFINE, 1, 1)
	cmp, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	ret, _ := g.Body.List[0].(*ast.ReturnStmt)
	if a == nil || cmp == nil || cmp.Op != token.NEQ || ret == nil || len(ret.Results) != 2 {
		return nil
	}
	status := ordinaryKeysDefined(p.Info, a.Lhs[0])
	call, sel, f := ordinaryNormalizeBoundCall(p, a.Rhs[0])
	if status == nil || !goError(status.Type()) || !nativeVMWireStackRef(p, cmp.X, status) ||
		!p.Info.Types[cmp.Y].IsNil() || !p.Info.Types[ret.Results[0]].IsNil() ||
		!nativeVMWireStackRef(p, ret.Results[1], status) ||
		call == nil || sel == nil || f == nil || f.Pkg() != p.Type || f.Exported() || len(call.Args) != 1 ||
		call.Ellipsis.IsValid() || !nativeVMWireStackRef(p, sel.X, owner) || !nativeVMWireStackRef(p, call.Args[0], query) {
		return nil
	}
	return call
}

func nativeVMRootScopeReturnsVector(p *Package, expr ast.Expr, owner, vector *types.Var) bool {
	addr, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return false
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil {
		return false
	}
	matches := 0
	for _, el := range lit.Elts {
		kv, _ := el.(*ast.KeyValueExpr)
		if kv == nil {
			return false
		}
		if nativeVMEntryDirectField(p, kv.Value, owner) == vector {
			matches++
		}
	}
	return matches == 1
}

func nativeVMRootScopeStore(p *Package, loop *ast.RangeStmt, owner, vars, vector *types.Var,
	words *ordinaryWordRecordPlan, want *types.Const) (*ast.CompositeLit, *ast.CallExpr) {
	if loop.Tok != token.DEFINE || loop.Key == nil || loop.Value == nil ||
		loop.Body == nil || len(loop.Body.List) != 3 || nativeVMEntryDirectField(p, loop.X, owner) != vars {
		return nil, nil
	}
	key, _ := ast.Unparen(loop.Key).(*ast.Ident)
	name := ordinaryKeysDefined(p.Info, loop.Value)
	g, _ := loop.Body.List[0].(*ast.IfStmt)
	if key == nil || key.Name != "_" || name == nil || !types.Identical(name.Type(), types.Typ[types.String]) ||
		g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return nil, nil
	}
	r, _ := g.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 2 || !p.Info.Types[r.Results[0]].IsNil() {
		return nil, nil
	}
	info, _ := loop.Body.List[1].(*ast.ExprStmt)
	stmt, _ := loop.Body.List[2].(*ast.ExprStmt)
	if info == nil || stmt == nil {
		return nil, nil
	}
	i, is, ifn := ordinaryNormalizeBoundCall(p, info.X)
	a, as, afn := ordinaryNormalizeBoundCall(p, stmt.X)
	if i == nil || is == nil || ifn == nil || len(i.Args) != 1 || i.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, is.X, owner) || !nativeVMWireStackRef(p, i.Args[0], name) ||
		a == nil || as == nil || afn == nil || len(a.Args) != 1 || a.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, as.X, owner) || !nativeVMRootScopeAppend(p, afn, owner.Type(), vector) {
		return nil, nil
	}
	rec, word := nativeVMRootScopeInstruction(p, a.Args[0], words, want)
	if rec == nil || ordinaryWordArraySize(p.Info.TypeOf(word)) != 2 || words.boxes[word] != 2 {
		return nil, nil
	}
	w, ws, wf := ordinaryNormalizeBoundCall(p, word)
	if w == nil || ws == nil || wf == nil || len(w.Args) != 1 || w.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, ws.X, owner) || !nativeVMWireStackRef(p, w.Args[0], name) {
		return nil, nil
	}
	return rec, w
}

// Verify that the root opstore reaches the same physical vector as the lazy
// reservation, rather than accepting any method named append.
func nativeVMRootScopeAppend(p *Package, f *types.Func, owner types.Type, vector *types.Var) bool {
	sig, _ := f.Type().(*types.Signature)
	d := logicalDecl(p, f)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), owner) ||
		sig.Params().Len() != 1 || sig.Results().Len() != 0 || sig.Variadic() ||
		d == nil || d.Body == nil || len(d.Body.List) != 1 {
		return false
	}
	a := nativeVMF64Assignment(d.Body.List[0], token.ASSIGN, 1, 1)
	if a == nil || nativeVMEntryDirectField(p, a.Lhs[0], sig.Recv()) != vector {
		return false
	}
	app := nativeCLIArgBuiltin(p, a.Rhs[0], "append", 2)
	return app != nil && nativeVMEntryDirectField(p, app.Args[0], sig.Recv()) == vector &&
		nativeVMWireStackRef(p, app.Args[1], sig.Params().At(0))
}

type nativeVMRootScopeSlotRender struct {
	owner  *nativeVMRootScopeSlot
	addr   *nativeVMVariableAddressReady
	buffer *nativeVMCodeBuffer
	c      *Compiler
	init   *closedPackageInitPlan
}

// The real compiler object, Code vector and all normal writes must already
// use the same emitted pointer and heap slice representation (including
// through ordinary lazy patches). This is a local specialization of the
// once-used root closure, not a way to waive the other patch obligations.
func (q *nativeVMRootScopeSlot) finish(c *Compiler, init *closedPackageInitPlan,
	vars *nativeCLIArgumentVariablesReady, addr *nativeVMVariableAddressReady,
	buffer *nativeVMCodeBuffer) *nativeVMRootScopeSlotRender {
	if q == nil || c == nil || init == nil || c.heapGoRoot == "" || vars == nil || vars.owner != q.vars ||
		addr == nil || addr.allocator == nil || addr.allocator.producers == nil ||
		addr.allocator.producers.words != q.words || !addr.ownsRuntimeAddresses(q.p, q.scopeID, q.scopeCount) ||
		ordinaryVMCallDirectMethod(q.p.Info, addr.allocator.producers.newScope) != q.ctor ||
		buffer == nil || buffer.root != q || !buffer.ownsBuffer(q.p, q.owner, q.vector, q.lazy, q.start) {
		return nil
	}
	return &nativeVMRootScopeSlotRender{q, addr, buffer, c, init}
}

func (q *nativeVMRootScopeSlotRender) stmt(e Emitter, node ast.Stmt) string {
	if q == nil || e.c != q.c || e.p != q.owner.p || e.test || e.genericName != "" ||
		e.c.closedPackageInit != q.init || e.c.ordinaryWordRecords[e.p.Type] != q.owner.words ||
		!e.c.hasOrdinaryAnyDataRole(e.p) || e.slots[q.owner.owner] || e.slots[q.owner.scope] ||
		e.ptrElem(q.owner.owner.Type()) == nil || e.ptrElem(q.owner.scope.Type()) == nil {
		return ""
	}
	r := q.owner
	if node != r.bind && node != r.apply {
		return ""
	}
	temp := nativeVMCodeSlotTemp(r.bind)
	field := name(r.vector.Name())
	e.c.usesSlice, e.c.usesPtr = true, true
	if node == r.bind {
		return nativeVMReserveCodeSlot(temp, e.object(r.owner, r.owner.Name()), field)
	}
	// The original thunk's constructor reads the live scope id/count and
	// has no effects on the Code vector. Do not hold a borrow through it.
	instr := e.eval(r.instr, e.p.Info.TypeOf(r.instr))
	return nativeVMFinishCodeSlot(temp, instr, field)
}

func nativeVMCodeSlotTemp(decl ast.Stmt) string {
	return fmt.Sprintf("_g_code_slot_%d", decl.Pos())
}

func nativeVMReserveCodeSlot(temp, owner, field string) string {
	return "let " + temp + " = { let _g_c = " + owner + ".clone(); let _g_hdr = _g_c.with(|c| c." +
		field + ".clone()); let _g_at = _g_hdr.len(); " +
		"let _g_new = _g_hdr.append_values(vec![Default::default()], 8, true); " +
		"_g_c.with_mut(|c| c." + field + " = _g_new); (_g_c, _g_at) };\n"
}

func nativeVMFinishCodeSlot(temp, instr, field string) string {
	return "{ let _g_instr = " + instr + "; let _g_hdr = " + temp + ".0.with(|c| c." + field +
		".clone()); _g_hdr.set(" + temp + ".1 as usize, _g_instr); }\n"
}
