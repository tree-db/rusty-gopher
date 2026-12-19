package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A scoped test-helper call can transport stable recursive pointer identities,
// not field contents. Copying one before the only nested invocation is
// equivalent to copying it afterward: the exact lexical binding cannot be
// rebound by that call, and the helper enters only after all operands finish.
// The ordinary trap and storage-read checks still run.
func (e Emitter) recursiveTestHelperSnapshots(call *ast.CallExpr, group []ast.Expr) bool {
	if call == nil || len(group) != len(call.Args)+1 || group[0] != call.Fun || call.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.p.Info.Uses[id].(*types.Func)
	if !ok {
		return false
	}
	h := e.c.testHelpers[fn]
	if h == nil || h.packet != nil || len(h.callbacks) != 0 {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != len(call.Args) {
		return false
	}
	stable := func(x ast.Expr) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := e.p.Info.Uses[id].(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != nil && v.Parent() != e.p.Type.Scope() && !e.openScalarUnstableVar(v)
	}
	calls := 0
	var intExpr func(ast.Expr, bool) bool
	intExpr = func(x ast.Expr, allowCall bool) bool {
		basic, ok := types.Unalias(e.p.Info.TypeOf(x)).(*types.Basic)
		if !ok || basic.Info()&types.IsInteger == 0 || basic.Kind() == types.Uintptr {
			return false
		}
		if e.p.Info.Types[x].Value != nil || stable(x) {
			return true
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.BinaryExpr:
			if n.Op == token.ADD || n.Op == token.SUB || n.Op == token.MUL {
				return intExpr(n.X, allowCall) && intExpr(n.Y, allowCall)
			}
		case *ast.UnaryExpr:
			return n.Op == token.SUB && intExpr(n.X, allowCall)
		case *ast.CallExpr:
			callee, ok := ast.Unparen(n.Fun).(*ast.Ident)
			if !allowCall || !ok || n.Ellipsis.IsValid() {
				return false
			}
			f, ok := e.p.Info.Uses[callee].(*types.Func)
			if !ok || f.Pkg() != e.p.Type || f.Parent() != e.p.Type.Scope() || e.c.testHelpers[f] != nil {
				return false
			}
			s := f.Type().(*types.Signature)
			if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() || s.Params().Len() != len(n.Args) || s.Results().Len() != 1 {
				return false
			}
			calls++
			for _, a := range n.Args {
				if !intExpr(a, false) {
					return false
				}
			}
			return calls == 1
		}
		return false
	}
	hasRecursive := false
	for i, x := range call.Args {
		param := sig.Params().At(i)
		if param == h.handle {
			if !e.testHandle(x) || !stable(x) {
				return false
			}
		} else if e.recursivePointer(param.Type()) != nil {
			if !types.Identical(param.Type(), e.p.Info.TypeOf(x)) {
				return false
			}
			if !stable(x) {
				if calls != 0 || !e.recursiveTestHelperMethodResult(x, param.Type(), intExpr) {
					return false
				}
				calls++
			}
			hasRecursive = true
		} else if !intExpr(x, true) {
			return false
		}
	}
	return hasRecursive && calls == 1
}
