package compiler

import (
	"go/ast"
	"go/types"
)

// The outer test helper may accept the result of one exact recursive
// receiver call fed by one same-package pointer-producing call. The ordinary
// method ABI stages its receiver before evaluating that argument, and
// neither frame has another effectful argument to interleave. Stack zero
// locals use an arena handle whose identity is fixed at their declaration.
func (e Emitter) recursiveTestHelperMethodResult(x ast.Expr, want types.Type, stableInt func(ast.Expr, bool) bool) bool {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pick := e.p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return false
	}
	method := pick.Obj().(*types.Func)
	sig := method.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Recv().Type(), want) || !types.Identical(sig.Params().At(0).Type(), want) ||
		!types.Identical(sig.Results().At(0).Type(), want) {
		return false
	}
	host := e.stableRecursiveLexicalHandle(sel.X)
	if host != nil {
		if !types.Identical(host.Type(), want) {
			return false
		}
	} else if host = e.recursiveZeroLocal(sel.X); host == nil || !types.Identical(types.NewPointer(host.Type()), want) {
		return false
	}
	makeCall, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || makeCall.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(makeCall.Fun).(*ast.Ident)
	if !ok {
		return false
	}
	fn, ok := e.p.Info.Uses[id].(*types.Func)
	if !ok || fn.Pkg() != e.p.Type || fn.Parent() != e.p.Type.Scope() || e.c.testHelpers[fn] != nil {
		return false
	}
	ms := fn.Type().(*types.Signature)
	if ms.Recv() != nil || ms.TypeParams().Len() != 0 || ms.Variadic() || ms.Params().Len() != len(makeCall.Args) ||
		ms.Results().Len() != 1 || !types.Identical(ms.Results().At(0).Type(), want) {
		return false
	}
	for _, arg := range makeCall.Args {
		if !stableInt(arg, false) {
			return false
		}
	}
	return true
}
