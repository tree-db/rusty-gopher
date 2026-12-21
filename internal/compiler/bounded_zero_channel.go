package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Restrict this bridge to two anonymous, single-valued Go payload types.
// In particular, a named type with the same representation is not silently erased.
func zeroChannelToken(t types.Type) (rustType, unit string) {
	switch q := types.Unalias(t).(type) {
	case *types.Struct:
		if q.NumFields() == 0 {
			return "()", "()"
		}
	case *types.Array:
		if q.Len() == 0 && types.Identical(q.Elem(), types.Typ[types.Uint8]) {
			return "[u8; 0]", "[]"
		}
	}
	return "", ""
}

func (a *boundedChannels) freshSignalChannel(x ast.Expr) (*types.Chan, int64) {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !a.isBuiltin(c.Fun, "make") || len(c.Args) < 1 || len(c.Args) > 2 {
		return nil, 0
	}
	q, ok := types.Unalias(a.tv(c)).(*types.Chan)
	if !ok || q.Dir() != types.SendRecv {
		return nil, 0
	}
	var capacity int64
	if len(c.Args) == 2 {
		capacity = a.workerConstantInt(c.Args[1])
		if capacity < 0 || capacity > 64 {
			return nil, 0
		}
	}
	return q, capacity
}

// A sole worker prints optional constants, then signals once by sending
// the unique token or closing the channel. The main goroutine waits once
// and may print after the wait. The sender cannot outlive useful Go work.
func (a *boundedChannels) emitZeroSignal(afterSpawn, body []ast.Stmt, handle *types.Var, q *types.Chan, capacity int64, typ, unit string) string {
	if len(body) == 0 || len(afterSpawn) == 0 {
		return ""
	}
	wait, ok := afterSpawn[0].(*ast.ExprStmt)
	if !ok {
		return ""
	}
	recv := closeWorkerRecv(wait.X)
	if recv == nil || a.v(recv.X, false) != handle {
		return ""
	}
	last := len(body) - 1
	var finish, observe string
	switch op := body[last].(type) {
	case *ast.SendStmt:
		lit, ok := ast.Unparen(op.Value).(*ast.CompositeLit)
		if !ok || len(lit.Elts) != 0 || !types.Identical(a.tv(lit), q.Elem()) || a.v(op.Chan, false) != handle {
			return ""
		}
		finish = "_g_tx.send(" + unit + ").expect(\"proved receiver\");"
		observe = "let _ = _g_rx.recv().expect(\"proved sender\");"
	case *ast.ExprStmt:
		c, ok := ast.Unparen(op.X).(*ast.CallExpr)
		if !ok || !a.isBuiltin(c.Fun, "close") || len(c.Args) != 1 || a.v(c.Args[0], false) != handle {
			return ""
		}
		finish = "drop(_g_tx);"
		observe = "assert!(_g_rx.recv().is_err(), \"sole sender closed\");"
	default:
		return ""
	}
	before := a.purePrints(scopeWith(), body[:last])
	after := a.purePrints(scopeWith(), afterSpawn[1:])
	return fmt.Sprintf("pub fn g_main() {\nstd::thread::scope(|_g_scope| {\nlet (_g_tx, _g_rx) = std::sync::mpsc::sync_channel::<%s>(%d);\n_g_scope.spawn(move || {\n%s%s\n});\n%s\n});\n%s}\n", typ, capacity, before, finish, observe, after)
}

// The value of a discarded make is unobservable, but its Go capacity must
// still be checked; materialize an actual local channel. Never skip an
// arbitrary right-hand side or a computed/effectful capacity.
func (a *boundedChannels) discardZeroChannel(n *ast.AssignStmt) string {
	if n.Tok != token.ASSIGN || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return ""
	}
	id, ok := ast.Unparen(n.Lhs[0]).(*ast.Ident)
	if !ok || id.Name != "_" {
		return ""
	}
	q, cap := a.freshSignalChannel(n.Rhs[0])
	if q == nil {
		return ""
	}
	typ, _ := zeroChannelToken(q.Elem())
	if typ == "" {
		return ""
	}
	return fmt.Sprintf("let _ = std::sync::mpsc::sync_channel::<%s>(%d);\n", typ, cap)
}
