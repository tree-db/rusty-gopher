package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Successful callback results enter a real Data cell, but only after
// the original dynamic error guard. No packet, scope word, or retained
// iterator case gains a general scalar error check from this role.
type nativeVMCallResults struct {
	stack  *nativeVMStackEmitter
	cast   *ast.TypeAssertExpr
	push   *ast.ExprStmt
	result *types.Var
	err    *types.Var
	target *types.Label
}

func prepareNativeVMCallResults(stack *nativeVMStackEmitter) *nativeVMCallResults {
	if stack == nil || stack.forks == nil || stack.forks.values == nil || stack.calls == nil ||
		stack.calls.breakError == nil || stack.calls.breakError.source == nil {
		return nil
	}
	w := stack.forks.values.storage.wire
	p := w.pkg
	b := stack.calls.breakError.source
	if b.values.wire != w || w.packet == nil || w.packet.arm == nil || w.packet.invoke == nil ||
		w.result == nil || len(w.packet.arm.Body) < 6 || w.env == nil {
		return nil
	}
	arm := w.packet.arm
	invoke := nativeVMF64Assignment(arm.Body[3], token.DEFINE, 1, 1)
	guard, _ := arm.Body[4].(*ast.IfStmt)
	push, _ := arm.Body[5].(*ast.ExprStmt)
	if invoke == nil || ast.Unparen(invoke.Rhs[0]) != w.packet.invoke ||
		guard == nil || guard.Else != nil || guard.Body == nil || len(guard.Body.List) != 2 ||
		push == nil || ast.Unparen(push.X) != w.result {
		return nil
	}
	v := ordinaryKeysDefined(p.Info, invoke.Lhs[0])
	match := nativeVMF64Assignment(guard.Init, token.DEFINE, 2, 1)
	store := nativeVMF64Assignment(guard.Body.List[0], token.ASSIGN, 1, 1)
	stop, _ := guard.Body.List[1].(*ast.BranchStmt)
	if v == nil || !exactRecursiveEmptyInterface(v.Type()) || !nativeVMWireStackRef(p, w.result.Args[0], v) ||
		!w.errorBranch(guard, v) || match == nil || store == nil || stop == nil ||
		!nativeVMWireStackRef(p, store.Lhs[0], b.err) {
		return nil
	}
	cast, _ := ast.Unparen(match.Rhs[0]).(*ast.TypeAssertExpr)
	if cast == nil || !nativeVMCallActualLoop(p, stop) {
		return nil
	}
	target, _ := p.Info.Uses[stop.Label].(*types.Label)
	return &nativeVMCallResults{stack, cast, push, v, b.err, target}
}

func nativeVMCallActualLoop(p *Package, stop *ast.BranchStmt) bool {
	if stop == nil || stop.Tok != token.BREAK || stop.Label == nil {
		return false
	}
	label, _ := p.Info.Uses[stop.Label].(*types.Label)
	if label == nil {
		return false
	}
	for _, f := range p.Files {
		m := parentNodes(f)
		for node := m[stop]; node != nil; node = m[node] {
			s, _ := node.(*ast.LabeledStmt)
			if s == nil || p.Info.Defs[s.Label] != label {
				continue
			}
			_, loop := s.Stmt.(*ast.ForStmt)
			return loop
		}
	}
	return false
}

func (q *nativeVMCallResults) errorTuple(e Emitter, n *ast.TypeAssertExpr) string {
	if q == nil || !q.stack.active(e.c) || e.p != q.stack.entry.owner.source.p ||
		e.test || e.genericName != "" || n != q.cast {
		return ""
	}
	return nativeVMAnyErrorTuple(e, n.X, q.result.Type())
}

func nativeVMAnyErrorTuple(e Emitter, expr ast.Expr, typ types.Type) string {
	e.c.usesOrdinaryIteratorErrors = true
	return "match " + e.eval(expr, typ) + " { " + ordinaryAnyRustType +
		"::Error(_g_vm_error) => (Some(_g_vm_error), true), _ => (None, false) }"
}

func (q *nativeVMCallResults) pushData(e Emitter, stmt ast.Stmt) string {
	if q == nil || !q.stack.active(e.c) || e.p != q.stack.entry.owner.source.p ||
		e.test || e.genericName != "" || stmt != q.push {
		return ""
	}
	storage := q.stack.forks.values.storage
	return nativeVMEmitDataPush(e, storage, storage.wire.result.Args[0], q.result.Type())
}

func nativeVMEmitDataPush(e Emitter, storage *nativeVMWireStorage, input ast.Expr, typ types.Type) string {
	return nativeVMEmitDataPushValue(e, storage, e.eval(input, typ))
}

func nativeVMEmitDataPushValue(e Emitter, storage *nativeVMWireStorage, arg string) string {
	env := storage.wire.env
	if e.slots[env] || e.ptrElem(env.Type()) == nil {
		return ""
	}
	e.c.usesPtr = true
	return "{ let _g_env = " + e.object(env, env.Name()) + ".clone(); " +
		"let _g_value = " + arg + "; let _g_stack = _g_env.with(|env| env." +
		name(storage.stackField.Name()) + ".clone()); " +
		"_g_stack.with_mut(|s| s.push(crate::go_retained_vm_cell::Cell::Data(_g_value))); }\n"
}

// Pop guards are intentionally separate: original Cell Data result
// handling is independent of proving that the incoming stack arguments
// at these exact source sites cannot contain private VM handles.
type nativeVMCallDataPops struct {
	results *nativeVMCallResults
	first   *ast.CallExpr
	arg     *ast.CallExpr
}

func (q *nativeVMCallResults) prepareDataPops(ownsOperands func(*Package,
	*ast.CaseClause, *ast.CallExpr, *ast.CallExpr, *ast.IndexExpr) bool) *nativeVMCallDataPops {
	if q == nil || ownsOperands == nil {
		return nil
	}
	w := q.stack.forks.values.storage.wire
	if w.first == nil || w.arg == nil || w.first == w.arg || w.fill == nil ||
		!ownsOperands(w.pkg, w.packet.arm, w.first, w.arg, w.fill) {
		return nil
	}
	return &nativeVMCallDataPops{q, w.first, w.arg}
}

func (q *nativeVMCallDataPops) expr(e Emitter, call *ast.CallExpr) string {
	if q == nil || call == nil || call != q.first && call != q.arg ||
		!q.results.stack.active(e.c) || e.p != q.results.stack.entry.owner.source.p ||
		e.test || e.genericName != "" {
		return ""
	}
	return nativeVMEmitDataPop(e, q.results.stack.forks.values.storage)
}

func nativeVMEmitDataPop(e Emitter, storage *nativeVMWireStorage) string {
	env := storage.wire.env
	if e.slots[env] || e.ptrElem(env.Type()) == nil {
		return ""
	}
	e.c.usesPtr = true
	return "{ let _g_stack = " + e.object(env, env.Name()) +
		".with(|env| env." + name(storage.stackField.Name()) + ".clone()); " +
		"let _g_cell = _g_stack.with_mut(|s| s.pop()); " +
		"let Ok(_g_data) = _g_cell.take_data() else { unreachable!(\"checked callback input must be Go data\") }; _g_data }"
}
