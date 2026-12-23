package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// The original []pathValue continuation is a live slice header, not an
// enumerable user []any nor the owned stream interface. Its first
// frame is produced before the current path frame is recorded.
type nativeVMTailIter struct {
	live      *nativeVMLiveIter
	boundary  *nativeVMPathBoundary
	tailArm   *ast.CaseClause
	frames    *types.Var
	incoming  *types.Var
	suspended *ast.IfStmt
	view      *ast.SliceExpr
	save      *ast.CallExpr
	first     *ast.CallExpr
	path      *ast.IfStmt
	record    *ast.CallExpr
	value     *types.Var
}

func prepareNativeVMTailIter(live *nativeVMLiveIter, boundary *nativeVMPathBoundary) *nativeVMTailIter {
	if live == nil || live.address == nil || live.address.storage == nil || live.dispatch == nil ||
		boundary == nil || boundary.result == nil || boundary.stack != live.address.storage ||
		boundary.result.frame == nil || boundary.depth == nil || live.save == nil {
		return nil
	}
	p, w := live.address.words.pkg, live.address.storage.wire
	q := &nativeVMTailIter{live: live, boundary: boundary}
	frameSlice := types.NewSlice(boundary.result.frame)
	for _, raw := range live.dispatch.Body.List {
		arm, _ := raw.(*ast.CaseClause)
		if arm == nil || len(arm.List) != 1 || !types.Identical(p.Info.TypeOf(arm.List[0]), frameSlice) {
			continue
		}
		if q.tailArm != nil || len(arm.Body) != 1 {
			return nil
		}
		bind := nativeVMF64Assignment(arm.Body[0], token.ASSIGN, 1, 1)
		if bind == nil {
			return nil
		}
		dst := ordinaryIteratorVariable(p.Info, bind.Lhs[0])
		src, _ := p.Info.Implicits[arm].(*types.Var)
		if dst == nil || src == nil || !types.Identical(dst.Type(), frameSlice) ||
			!types.Identical(src.Type(), frameSlice) || !w.reference(bind.Rhs[0], src) {
			return nil
		}
		q.tailArm, q.frames, q.incoming = arm, dst, src
	}
	if q.tailArm == nil {
		return nil
	}
	for _, f := range p.Files {
		par := parentNodes(f)
		branch, _ := par[live.dispatch].(*ast.CaseClause)
		if branch == nil {
			continue
		}
		b := branch.Body
		if len(b) != 7 || b[3] != live.dispatch ||
			!q.resumeTail(b[4]) || !q.firstFrame(b[5], b[6]) {
			return nil
		}
	}
	if q.suspended == nil || q.first == nil || q.path == nil {
		return nil
	}
	return q
}

func (q *nativeVMTailIter) resumeTail(stmt ast.Stmt) bool {
	a := q.live.address
	p, w := a.words.pkg, a.storage.wire
	g, _ := stmt.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 3 {
		return false
	}
	c, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if c == nil || c.Op != token.GTR || !q.boundary.result.int(c.Y, 1) {
		return false
	}
	length := q.boundary.result.producer.values.builtin(c.X, "len", 1)
	if length == nil || !w.reference(length.Args[0], q.frames) {
		return false
	}
	call := func(pos, arity int) (*ast.CallExpr, *types.Func) {
		x, _ := g.Body.List[pos].(*ast.ExprStmt)
		if x == nil {
			return nil, nil
		}
		return w.method(x.X, arity)
	}
	push, pushFn := call(0, 1)
	save, saveFn := call(1, 1)
	pop, popFn := call(2, 0)
	if push == nil || pushFn != w.push || pop == nil || popFn != w.pop ||
		save == nil || saveFn != ordinaryVMCallDirectMethod(p.Info, q.live.save) || !w.reference(save.Args[0], a.pc) {
		return false
	}
	view, _ := ast.Unparen(push.Args[0]).(*ast.SliceExpr)
	if view == nil || view.Slice3 || !q.boundary.result.int(view.Low, 1) || view.High != nil || view.Max != nil ||
		!w.reference(view.X, q.frames) || !types.Identical(p.Info.TypeOf(view), q.frames.Type()) {
		return false
	}
	q.suspended, q.view, q.save = g, view, save
	return true
}

func (q *nativeVMTailIter) zeroFrame(e ast.Expr) bool {
	i, _ := ast.Unparen(e).(*ast.IndexExpr)
	return i != nil && q.live.address.storage.wire.reference(i.X, q.frames) && q.boundary.result.int(i.Index, 0)
}

func (q *nativeVMTailIter) firstFrame(first, path ast.Stmt) bool {
	w, p := q.live.address.storage.wire, q.live.address.words.pkg
	x, _ := first.(*ast.ExprStmt)
	g, _ := path.(*ast.IfStmt)
	if x == nil || g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return false
	}
	push, pushFn := w.method(x.X, 1)
	if push == nil || pushFn != w.push {
		return false
	}
	s, _ := ast.Unparen(push.Args[0]).(*ast.SelectorExpr)
	if s == nil || !q.zeroFrame(s.X) {
		return false
	}
	pick := p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 || pick.Obj() == q.boundary.result.key ||
		!exactRecursiveEmptyInterface(pick.Obj().Type()) {
		return false
	}
	v, _ := pick.Obj().(*types.Var)
	if v == nil || v.Exported() || v.Embedded() {
		return false
	}
	c, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if c == nil || c.Op != token.LAND {
		return false
	}
	neg, _ := ast.Unparen(c.X).(*ast.UnaryExpr)
	zero, _ := ast.Unparen(c.Y).(*ast.BinaryExpr)
	if neg == nil || neg.Op != token.NOT || zero == nil || zero.Op != token.EQL ||
		q.boundary.stackCall(neg.X, q.boundary.result.paths, "empty", 0) == nil ||
		!q.boundary.result.int(zero.Y, 0) {
		return false
	}
	_, depth := logicalSelector(p.Info, zero.X, types.FieldVal, w.env)
	stmt, _ := g.Body.List[0].(*ast.ExprStmt)
	if depth == nil || len(depth.Index()) != 1 || depth.Obj() != q.boundary.depth || stmt == nil {
		return false
	}
	add := q.boundary.stackCall(stmt.X, q.boundary.result.paths, "push", 1)
	if add == nil || !q.zeroFrame(add.Args[0]) {
		return false
	}
	q.first, q.path, q.record, q.value = push, g, add, v
	return true
}

type nativeVMTailIterReady struct {
	source *nativeVMTailIter
	path   *nativeVMPathBoundaryReady
}

func (q *nativeVMTailIter) finish(path *nativeVMPathBoundaryReady,
	ownsTail func(*Package, *ast.TypeSwitchStmt, *ast.CaseClause, *ast.SliceExpr) bool,
	// Needs the original nonempty array/map source arms and their
	// exact retained keys, aliases and typed sort/map mutation fence.
	ownsFrameSources func(*Package, *ast.TypeSwitchStmt, *types.Var, *types.Named) bool,
	ownsFork func(*Package, *ast.CallExpr, *ast.CallExpr) bool,
) *nativeVMTailIterReady {
	if q == nil || path == nil || path.source != q.boundary ||
		ownsTail == nil || ownsFrameSources == nil || ownsFork == nil {
		return nil
	}
	p := q.live.address.words.pkg
	if !ownsTail(p, q.live.dispatch, q.tailArm, q.view) ||
		!ownsFrameSources(p, q.live.dispatch, q.frames, q.boundary.result.frame) ||
		!ownsFork(p, q.live.save, q.save) {
		return nil
	}
	return &nativeVMTailIterReady{q, path}
}

// Render the exact typed Tail case. No data-array extraction can enter
// through the private pathValue slice case.
func (q *nativeVMTailIterReady) resumeArm(p *Package, arm *ast.CaseClause, cell string) string {
	if q == nil || q.source == nil || p != q.source.live.address.words.pkg || arm != q.source.tailArm || cell == "" {
		return ""
	}
	return "match " + cell + " { crate::go_retained_vm_cell::Cell::Tail(_g_existing) => _g_existing, " +
		"_ => unreachable!(\"the selected continuation retains its path header\") }"
}

// After original dispatch selected a nonempty frame slice, keep its
// exact tail view on the shared VM fork. The saved record is read from
// the same header after pushing its current data value.
func (q *nativeVMTailIterReady) continueFrames(p *Package, dispatch *ast.TypeSwitchStmt,
	recv, frameSlice, saveFork string,
) string {
	if q == nil || q.source == nil || p != q.source.live.address.words.pkg ||
		dispatch != q.source.live.dispatch || recv == "" || frameSlice == "" || saveFork == "" {
		return ""
	}
	s := q.source
	stack, paths, depth := name(s.live.address.storage.stackField.Name()), name(s.boundary.result.paths.Name()), name(s.boundary.depth.Name())
	return fmt.Sprintf("{ let (_g_env, _g_frames) = (%s, %s); "+
		"if _g_frames.len() > 1 { let _g_tail = _g_frames.view(Some(1), None, None); "+
		"_g_env.with(|e| e.%s.clone()).with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Tail(_g_tail))); "+
		"%s; let _ = _g_env.with(|e| e.%s.clone()).with_mut(|s| s.pop()); } "+
		"let _g_value = _g_frames.get(0).%s; "+
		"_g_env.with(|e| e.%s.clone()).with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Data(_g_value))); "+
		"if !_g_env.with(|e| e.%s.clone()).with(|s| s.empty()) && _g_env.with(|e| e.%s) == 0 { "+
		"let _g_frame = _g_frames.get(0); _g_env.with(|e| e.%s.clone()).with_mut(|s| "+
		"s.push(%s::PathSlot::Frame(_g_frame))); } }",
		recv, frameSlice, stack, saveFork, stack, name(s.value.Name()), stack, paths, depth, paths, nativeVMWireStackRustModule)
}
