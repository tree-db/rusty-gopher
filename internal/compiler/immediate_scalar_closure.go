package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func directVoidFunctionLiteral(call *ast.CallExpr) *ast.FuncLit {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if lit == nil || len(lit.Type.Params.List) != 0 || lit.Type.Results != nil || lit.Body == nil {
		return nil
	}
	return lit
}

// A nonescaping zero-argument/zero-result literal with no nonlocal exits can
// reuse the enclosing scalar bindings for the duration of one lexical block.
// Unlike a stored closure, there is no lifetime beyond this statement.
func (e Emitter) immediateScalarVoidStatement(stmt *ast.ExprStmt) string {
	call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	lit := directVoidFunctionLiteral(call)
	if lit == nil {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(lit, "immediate scalar closure requires ordinary production code")
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.ReturnStmt, *ast.DeferStmt, *ast.GoStmt, *ast.LabeledStmt:
			e.reject(x, "immediate scalar closure requires a simple local body")
		case *ast.UnaryExpr:
			if x.Op == token.AND || x.Op == token.ARROW {
				e.reject(x, "immediate scalar closure does not admit address-taking or channel receive")
			}
		case *ast.BranchStmt:
			if x.Label != nil {
				e.reject(x, "immediate scalar closure does not admit labeled branches")
			}
		case *ast.Ident:
			obj := e.p.Info.Uses[x]
			if obj == types.Universe.Lookup("recover") {
				e.reject(x, "immediate scalar closure does not admit recover")
			}
			v, ok := obj.(*types.Var)
			if !ok || v.IsField() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
				return true
			}
			b, ok := types.Unalias(v.Type()).(*types.Basic)
			if !ok || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
				v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.slots[v] {
				e.reject(x, "immediate scalar closure requires a non-addressed enclosing local scalar")
			}
		}
		return true
	})
	return "{\n" + e.seq(lit.Body.List, nil) + "}\n"
}
