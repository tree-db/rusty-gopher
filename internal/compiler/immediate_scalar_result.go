package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// An immediately invoked literal with one scalar return does not have to
// produce a callable value: there are no arguments, local declarations, or
// statements to schedule. The explicit expression whitelist keeps this a
// read-only evaluation at the call site rather than general closure lowering.
func immediateScalarValue(p *Package, call *ast.CallExpr, slots map[*types.Var]bool, depth int) (ast.Expr, *types.Basic) {
	if depth == 0 || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil, nil
	}
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != 1 {
		return nil, nil
	}
	sig, _ := p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() ||
		sig.TypeParams().Len() != 0 || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil, nil
	}
	result := sig.Results().At(0).Type()
	b, _ := types.Unalias(result).(*types.Basic)
	ret, _ := lit.Body.List[0].(*ast.ReturnStmt)
	if b == nil || !genericScalar(b) || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
		!types.Identical(p.Info.TypeOf(call), result) || ret == nil || len(ret.Results) != 1 {
		return nil, nil
	}
	x := ret.Results[0]
	if !immediateScalarReturnExpr(p, x, slots, depth-1) {
		return nil, nil
	}
	return x, b
}

func immediateScalarReturnExpr(p *Package, x ast.Expr, slots map[*types.Var]bool, depth int) bool {
	if depth == 0 {
		return false
	}
	x = ast.Unparen(x)
	tv := p.Info.Types[x]
	if tv.Type == nil {
		return false
	}
	b, _ := types.Unalias(tv.Type).(*types.Basic)
	if b == nil || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 {
		return false
	}
	if tv.Value != nil {
		// Conversions and binary expressions folded by Go's checker carry
		// no dynamic effects; use the existing constant emitter.
		return true
	}
	if !genericScalar(b) {
		return false
	}
	switch v := x.(type) {
	case *ast.Ident:
		val, _ := p.Info.Uses[v].(*types.Var)
		return val != nil && !val.IsField() && val.Pkg() == p.Type &&
			val.Parent() != nil && val.Parent() != p.Type.Scope() && !slots[val]
	case *ast.UnaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.NOT, token.XOR:
			return immediateScalarReturnExpr(p, v.X, slots, depth-1)
		}
	case *ast.BinaryExpr:
		switch v.Op {
		case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT,
			token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return immediateScalarReturnExpr(p, v.X, slots, depth-1) &&
				immediateScalarReturnExpr(p, v.Y, slots, depth-1)
		}
	case *ast.CallExpr:
		body, _ := immediateScalarValue(p, v, slots, depth-1)
		return body != nil
	}
	return false
}

const immediateScalarResultDepth = 64

func (e Emitter) immediateScalarResult(call *ast.CallExpr) string {
	if e.staticDefers || e.typedRecover != nil {
		return ""
	}
	value, result := immediateScalarValue(e.p, call, e.slots, immediateScalarResultDepth)
	if value == nil {
		return ""
	}
	// The Rust block leaves the outer return target unchanged, and
	// preserves the literal's own result-type conversion before use.
	return "{ " + e.eval(value, result) + " }"
}
