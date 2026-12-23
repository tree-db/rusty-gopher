package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// These interpreter actions transport a Cell, not an ordinary Any. They
// may preserve an Address/Pack/Iterator marker as well as Go data; the
// consumer must still own its projection. Do not use the transport to
// assert a tag or to infer that all predecessors supply Data.
type nativeVMCellMoves struct {
	stack  *nativeVMStackEmitter
	words  *ordinaryWordRecordPlan
	addr   *nativeVMVariableAddressReady
	p      *Package
	recv   *types.Var
	load   *ast.ExprStmt
	store  *ast.AssignStmt
	popDup *ast.AssignStmt
	dup    [2]*ast.ExprStmt
	cell   *types.Var
}

func prepareNativeVMCellMoves(stack *nativeVMStackEmitter, words *ordinaryWordRecordPlan,
	addr *nativeVMVariableAddressReady, next *types.Func) *nativeVMCellMoves {
	if stack == nil || stack.forks == nil || stack.forks.values == nil || stack.forks.values.storage == nil ||
		words == nil || addr == nil || addr.role == nil || addr.role.recv == nil || next == nil {
		return nil
	}
	s, r := stack.forks.values.storage, addr.role
	w := s.wire
	if w == nil || w.pkg == nil || w.pkg.Info == nil || w.pkg != words.pkg ||
		r.family != stack.forks.values.family || next.Pkg() != w.pkg.Type ||
		w.dup == nil || len(w.dup.Body) != 3 || w.slotGet == nil || w.slotPut == nil {
		return nil
	}
	p := w.pkg
	fn, _ := next.Type().(*types.Signature)
	d := logicalDecl(p, next)
	if fn == nil || fn.Recv() == nil || d == nil || d.Body == nil ||
		!types.Identical(fn.Recv().Type(), r.recv.Type()) {
		return nil
	}
	recv := fn.Recv()
	getField := nativeVMEntryDirectField(p, w.slotGet.X, recv)
	putField := nativeVMEntryDirectField(p, w.slotPut.X, recv)
	if getField != w.values || putField != w.values {
		return nil
	}
	for _, idx := range []ast.Expr{w.slotGet.Index, w.slotPut.Index} {
		call, pick, method := ordinaryNormalizeBoundCall(p, idx)
		if call == nil || pick == nil || method != r.index ||
			len(call.Args) != 1 || call.Ellipsis.IsValid() || !nativeVMWireStackRef(p, pick.X, recv) {
			return nil
		}
		a, _ := ast.Unparen(call.Args[0]).(*ast.TypeAssertExpr)
		if a == nil || words.asserts[a] != 2 {
			return nil
		}
	}

	parents := parentNodes(d.Body)
	loader, _ := closedCallableParent(parents, w.slotGet).(*ast.CallExpr)
	if loader == nil {
		return nil
	}
	load, _ := closedCallableParent(parents, loader).(*ast.ExprStmt)
	store, _ := closedCallableParent(parents, w.slotPut).(*ast.AssignStmt)
	if load == nil || store == nil || store.Tok != token.ASSIGN ||
		len(store.Lhs) != 1 || len(store.Rhs) != 1 || ast.Unparen(store.Lhs[0]) != w.slotPut {
		return nil
	}
	_, push := nativeVMEntryMethodStatement(p, load, recv, w.push, 1)
	pop, sel, f := ordinaryNormalizeBoundCall(p, store.Rhs[0])
	if push == nil || push != loader || ast.Unparen(push.Args[0]) != w.slotGet || pop == nil || sel == nil || f != w.pop ||
		len(pop.Args) != 0 || pop.Ellipsis.IsValid() || !nativeVMWireStackRef(p, sel.X, recv) {
		return nil
	}
	bind := nativeVMF64Assignment(w.dup.Body[0], token.DEFINE, 1, 1)
	if bind == nil {
		return nil
	}
	dpop, dpick, dfn := ordinaryNormalizeBoundCall(p, bind.Rhs[0])
	old := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	if old == nil || !exactRecursiveEmptyInterface(old.Type()) ||
		dpop == nil || dpick == nil || dfn != w.pop || len(dpop.Args) != 0 || dpop.Ellipsis.IsValid() ||
		!nativeVMWireStackRef(p, dpick.X, recv) {
		return nil
	}
	var dup [2]*ast.ExprStmt
	uses := map[ast.Node]bool{}
	for j := range dup {
		stmt, c := nativeVMEntryMethodStatement(p, w.dup.Body[j+1], recv, w.push, 1)
		if stmt == nil || c == nil || !nativeVMWireStackRef(p, c.Args[0], old) {
			return nil
		}
		dup[j] = stmt
		uses[ast.Unparen(c.Args[0])] = true
	}
	for n := range ast.Preorder(d.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != old {
			continue
		}
		if !uses[id] {
			return nil
		}
		delete(uses, id)
	}
	if len(uses) != 0 || parents[w.dup] == nil {
		return nil
	}
	return &nativeVMCellMoves{stack, words, addr, p, recv, load, store, bind, dup, old}
}

func (q *nativeVMCellMoves) stmt(e Emitter, node ast.Stmt) string {
	if q == nil || !q.stack.active(e.c) || e.p != q.p || e.test || e.genericName != "" ||
		e.c.ordinaryWordRecords[e.p.Type] != q.words || e.slots[q.recv] ||
		e.ptrElem(q.recv.Type()) == nil || e.slots[q.cell] {
		return ""
	}
	s := q.stack.forks.values.storage
	v, w := q.stack.forks.values, s.wire
	recv := e.object(q.recv, q.recv.Name())
	stack := "let _g_stack = " + recv + ".with(|e| e." + name(s.stackField.Name()) + ".clone()); "
	index := func(x ast.Expr) string { return e.eval(x, types.Typ[types.Int]) }
	switch node {
	case q.load:
		a := s.scopeRead(e.p, w.slotGet, recv+".clone()", index(w.slotGet.Index))
		if a != "" {
			return "{ let _g_value = " + a + "; " + stack + "_g_stack.with_mut(|s| s.push(_g_value)); }\n"
		}
	case q.store:
		if a := s.scopeWrite(e.p, q.store, recv+".clone()", index(w.slotPut.Index)); a != "" {
			return a + "\n"
		}
	case q.popDup:
		return "let " + e.object(q.cell, q.cell.Name()) + " = { " + stack + "_g_stack.with_mut(|s| s.pop()) };\n"
	case q.dup[0], q.dup[1]:
		// The original pair shares referenced data. The first keeps a
		// shallow Cell clone, the last transfers the original local.
		code := e.object(q.cell, q.cell.Name())
		if node == q.dup[0] {
			code += ".clone()"
		}
		return "{ " + stack + "_g_stack.with_mut(|s| s.push(" + code + ")); }\n"
	case v.family.append.store:
		return v.appendCell(e.p, v.family.append.store, recv+".clone()",
			e.object(v.family.append.index, v.family.append.index.Name())) + "\n"
	case v.family.label.store:
		return v.storeLabel(e.p, v.family.label.store, recv+".clone()", index(v.family.label.index)) + "\n"
	case v.family.grow.guard:
		return v.growSlots(e.p, v.family.grow.guard, recv+".clone()") + "\n"
	}
	return ""
}
