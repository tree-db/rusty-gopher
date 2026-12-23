package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Only the real next/suspend/resume arm for the admitted Iter protocol.
// The original path-tail and ordinary collection arms remain independent.
type nativeVMLiveIter struct {
	address *nativeVMCellAddress
	pull    *ordinaryOwnedPullProtocol
	dispatch *ast.TypeSwitchStmt
	arm     *ast.CaseClause
	next    *ast.CallExpr
	iter    *types.Var
	err     *types.Var
	save    *ast.CallExpr
	pushed  *ast.CallExpr
	removed *ast.CallExpr
	out     *ast.CallExpr
	assert  *ast.TypeAssertExpr
	end     *ast.BranchStmt
	failure *ast.BranchStmt
	resume  *ast.BranchStmt
}

func prepareNativeVMLiveIter(a *nativeVMCellAddress, pull *ordinaryOwnedPullProtocol) *nativeVMLiveIter {
	if a == nil || a.storage == nil || a.storage.wire == nil || a.words == nil || a.target == nil ||
		a.pc == nil || pull == nil || pull.next == nil || pull.iface == nil || !pull.pkgs[a.words.pkg] {
		return nil
	}
	p, w := a.words.pkg, a.storage.wire
	want, _ := p.Type.Scope().Lookup("opiter").(*types.Const)
	if want == nil || !types.Identical(want.Type(), a.words.discriminant.Type()) {
		return nil
	}
	r := &nativeVMLiveIter{address: a, pull: pull}
	for _, f := range p.Files {
		par := parentNodes(f)
		b, _ := par[w.dup].(*ast.BlockStmt)
		if b == nil {
			continue
		}
		for _, raw := range b.List {
			arm, _ := raw.(*ast.CaseClause)
			if arm != nil && len(arm.List) == 1 && nativeVMWireStackObject(p.Info, arm.List[0], want) {
				if r.dispatch != nil || !r.findDispatch(arm) {
					return nil
				}
			}
		}
	}
	if r.arm == nil || !r.matchArm() {
		return nil
	}
	return r
}

func (r *nativeVMLiveIter) branch(stmt ast.Stmt, kind token.Token) *ast.BranchStmt {
	p := r.address.words.pkg
	b, _ := stmt.(*ast.BranchStmt)
	if b == nil || b.Tok != kind {
		return nil
	}
	if kind == token.CONTINUE {
		if b.Label == nil {
			return b
		}
		return nil
	}
	if b.Label != nil && p.Info.Uses[b.Label] == r.address.target {
		return b
	}
	return nil
}

func (r *nativeVMLiveIter) errGuard(expr ast.Expr) *types.Var {
	p := r.address.words.pkg
	c, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if c == nil || c.Op != token.NEQ || !nativeVMWireStackObject(p.Info, c.Y, types.Universe.Lookup("nil")) {
		return nil
	}
	v := ordinaryIteratorVariable(p.Info, c.X)
	if v == nil || !goError(v.Type()) {
		return nil
	}
	return v
}

func (r *nativeVMLiveIter) findDispatch(op *ast.CaseClause) bool {
	p, w := r.address.words.pkg, r.address.storage.wire
	if len(op.Body) < 4 {
		return false
	}
	g, _ := op.Body[0].(*ast.IfStmt)
	t, _ := op.Body[3].(*ast.TypeSwitchStmt)
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 ||
		r.branch(g.Body.List[0], token.BREAK) == nil || t == nil || t.Init != nil || t.Body == nil {
		return false
	}
	r.err = r.errGuard(g.Cond)
	state := nativeVMF64Assignment(t.Assign, token.DEFINE, 1, 1)
	if r.err == nil || state == nil {
		return false
	}
	a, _ := ast.Unparen(state.Rhs[0]).(*ast.TypeAssertExpr)
	if a == nil || a.Type != nil {
		return false
	}
	c, f := w.method(a.X, 0)
	if c == nil || f != w.pop {
		return false
	}
	for _, raw := range t.Body.List {
		b, _ := raw.(*ast.CaseClause)
		if b == nil || len(b.List) != 1 || !types.Identical(p.Info.TypeOf(b.List[0]), r.pull.iface) {
			continue
		}
		if r.arm != nil || !r.pull.cases[b] {
			return false
		}
		v, _ := p.Info.Implicits[b].(*types.Var)
		if v == nil || !types.Identical(v.Type(), r.pull.iface) {
			return false
		}
		r.dispatch, r.arm, r.iter = t, b, v
	}
	return r.arm != nil
}

func (r *nativeVMLiveIter) matchArm() bool {
	a, w := r.address, r.address.storage.wire
	p := a.words.pkg
	b := r.arm.Body
	if len(b) != 2 {
		return false
	}
	g, _ := b[0].(*ast.IfStmt)
	r.end = r.branch(b[1], token.BREAK)
	if g == nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 6 || r.end == nil {
		return false
	}
	set := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	if set == nil {
		return false
	}
	v, ok := ordinaryKeysDefined(p.Info, set.Lhs[0]), ordinaryKeysDefined(p.Info, set.Lhs[1])
	next, _ := ast.Unparen(set.Rhs[0]).(*ast.CallExpr)
	if v == nil || ok == nil || !exactRecursiveEmptyInterface(v.Type()) ||
		!types.Identical(ok.Type(), types.Typ[types.Bool]) || !w.reference(g.Cond, ok) ||
		next == nil || next.Ellipsis.IsValid() || len(next.Args) != 0 || !r.pull.calls[next] {
		return false
	}
	s, _ := ast.Unparen(next.Fun).(*ast.SelectorExpr)
	if s == nil || !w.reference(s.X, r.iter) {
		return false
	}
	m := p.Info.Selections[s]
	if m == nil || m.Kind() != types.MethodVal || m.Obj() != r.pull.next {
		return false
	}
	r.next = next
	call := func(pos, args int) (*ast.CallExpr, *types.Func) {
		x, _ := g.Body.List[pos].(*ast.ExprStmt)
		if x == nil {
			return nil, nil
		}
		return w.method(x.X, args)
	}
	keep, push := call(0, 1)
	save, saveFn := call(1, 1)
	remove, pop := call(2, 0)
	out, outFn := call(4, 1)
	if keep == nil || push != w.push || !w.reference(keep.Args[0], r.iter) ||
		save == nil || saveFn == nil || !w.reference(save.Args[0], a.pc) ||
		remove == nil || pop != w.pop || out == nil || outFn != w.push || !w.reference(out.Args[0], v) {
		return false
	}
	r.pushed, r.save, r.removed, r.out = keep, save, remove, out
	fail, _ := g.Body.List[3].(*ast.IfStmt)
	r.resume = r.branch(g.Body.List[5], token.CONTINUE)
	return r.resume != nil && r.errorRoute(fail, v)
}

func (r *nativeVMLiveIter) errorRoute(g *ast.IfStmt, v *types.Var) bool {
	p, w := r.address.words.pkg, r.address.storage.wire
	if g == nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 2 {
		return false
	}
	bind := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	store := nativeVMF64Assignment(g.Body.List[0], token.ASSIGN, 1, 1)
	r.failure = r.branch(g.Body.List[1], token.BREAK)
	if bind == nil || store == nil || r.failure == nil || !w.reference(store.Lhs[0], r.err) {
		return false
	}
	e, ok := ordinaryKeysDefined(p.Info, bind.Lhs[0]), ordinaryKeysDefined(p.Info, bind.Lhs[1])
	c, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if e == nil || ok == nil || !goError(e.Type()) || c == nil || c.Type == nil || !goError(p.Info.TypeOf(c.Type)) ||
		!w.reference(c.X, v) || !w.reference(g.Cond, ok) || !w.reference(store.Rhs[0], e) {
		return false
	}
	r.assert = c
	return true
}

type nativeVMLiveIterReady struct {
	source *nativeVMLiveIter
}

func (q *nativeVMLiveIter) finish(
	ownsOwnedPull func(*Package, *ordinaryOwnedPullProtocol, *ast.TypeSwitchStmt, *ast.CaseClause, *ast.CallExpr) bool,
	ownsFork func(*Package, *ast.CallExpr, *ast.CallExpr, *ast.CallExpr) bool,
	ownsError func(*Package, *ast.TypeAssertExpr, *types.Var) bool,
	ownsControl func(*Package, *ast.BranchStmt, *ast.BranchStmt, *ast.BranchStmt) bool,
) *nativeVMLiveIterReady {
	if q == nil || ownsOwnedPull == nil || ownsFork == nil || ownsError == nil || ownsControl == nil {
		return nil
	}
	p := q.address.words.pkg
	if !ownsOwnedPull(p, q.pull, q.dispatch, q.arm, q.next) ||
		!ownsFork(p, q.pushed, q.save, q.removed) || !ownsError(p, q.assert, q.err) ||
		!ownsControl(p, q.failure, q.end, q.resume) {
		return nil
	}
	return &nativeVMLiveIterReady{q}
}

func (q *nativeVMLiveIterReady) installed(c *Compiler, p *Package) bool {
	return q != nil && q.source != nil && c != nil && p == q.source.address.words.pkg &&
		c.ordinaryOwnedPull == q.source.pull && c.hasOrdinaryAnyDataRole(p) && c.usesErrorValues()
}

// The emitted Next may yield nil,true. Snapshot the same iterator cell
// into the real fork before removing the temporary above the yielded
// value. Failure exits and the successful continue retain the original
// distinct lexical targets/post behavior supplied by the owner.
func (q *nativeVMLiveIterReady) render(c *Compiler, p *Package, arm *ast.CaseClause,
	recv, pull, saveFork, errSlot, doBreak, exhausted, doContinue string,
) string {
	if !q.installed(c, p) || arm != q.source.arm || recv == "" || pull == "" ||
		saveFork == "" || errSlot == "" || doBreak == "" || exhausted == "" || doContinue == "" {
		return ""
	}
	f := name(q.source.address.storage.stackField.Name())
	return fmt.Sprintf("{ let (_g_owner, _g_iter) = (%s, %s); "+
		"let (_g_value, _g_ok) = _g_iter.next(); if _g_ok { "+
		"_g_owner.with(|e| e.%s.clone()).with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Iterator(_g_iter))); "+
		"%s; let _ = _g_owner.with(|e| e.%s.clone()).with_mut(|s| s.pop()); "+
		"match _g_value { %s::Error(_g_error) => { %s = Some(_g_error); %s }, "+
		"_g_data => { _g_owner.with(|e| e.%s.clone()).with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Data(_g_data))); %s } } "+
		"} else { %s } }",
		recv, pull, f, saveFork, f, ordinaryAnyRustType, errSlot, doBreak, f, doContinue, exhausted)
}
