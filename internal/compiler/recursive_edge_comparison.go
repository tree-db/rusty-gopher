package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Sequence direct method calls before a same-handle edge load or pointer
// comparison. All call frames consume only nontrapping stable scalar operands
// and the same unaliased lexical handle; no promoted method or implicit
// receiver address is eligible.
func (e Emitter) recursiveCallComparison(n *ast.BinaryExpr) bool {
	if n == nil || n.Op != token.EQL && n.Op != token.NEQ {
		return false
	}
	v := e.recursiveComparisonCallReceiver(n.X)
	if v == nil {
		// A plain pointer binding can be copied before the lexical call
		// because the call cannot rebind its unaddressed lexical slot.
		// Do not accept a field/base read on the left: the call may write
		// that field (the reverse-order control still refuses).
		left := e.stableRecursiveLexicalHandle(n.X)
		rhs := e.recursiveComparisonCallReceiver(n.Y)
		return left != nil && rhs != nil && types.Identical(left.Type(), rhs.Type())
	}
	if rhs := e.recursiveComparisonCallReceiver(n.Y); rhs != nil {
		return rhs == v
	}
	base, field := e.recursiveEdgeSelector(n.Y)
	if field == nil {
		base = n.Y
	} else if !types.Identical(v.Type(), field.Type()) {
		return false
	}
	id, ok := ast.Unparen(base).(*ast.Ident)
	return ok && e.p.Info.Uses[id] == v
}

func (e Emitter) recursiveComparisonCallReceiver(x ast.Expr) *types.Var {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	pick := e.p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return nil
	}
	receiver, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.Uses[receiver].(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.openScalarUnstableVar(v) {
		return nil
	}
	fn := pick.Obj().(*types.Func)
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != len(call.Args) || sig.Results().Len() != 1 ||
		!types.Identical(v.Type(), sig.Recv().Type()) || !types.Identical(v.Type(), sig.Results().At(0).Type()) ||
		e.recursivePointer(v.Type()) == nil {
		return nil
	}
	for _, arg := range call.Args {
		t, ok := types.Unalias(e.p.Info.TypeOf(arg)).(*types.Basic)
		if !ok || t.Info()&types.IsInteger == 0 {
			return nil
		}
		if e.p.Info.Types[arg].Value != nil {
			continue
		}
		arg = ast.Unparen(arg)
		if minus, ok := arg.(*ast.UnaryExpr); ok && minus.Op == token.SUB {
			arg = ast.Unparen(minus.X)
		}
		id, ok := arg.(*ast.Ident)
		if !ok {
			return nil
		}
		value, ok := e.p.Info.Uses[id].(*types.Var)
		if !ok || value.Pkg() != e.p.Type || value.Parent() == nil || value.Parent() == e.p.Type.Scope() || e.openScalarUnstableVar(value) {
			return nil
		}
	}
	return v
}

func (e Emitter) stableRecursiveLexicalHandle(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
		e.openScalarUnstableVar(v) || e.recursivePointer(v.Type()) == nil {
		return nil
	}
	return v
}
