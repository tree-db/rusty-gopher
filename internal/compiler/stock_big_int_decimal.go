package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Only a fresh new(Int) receiver can be discarded on an unsuccessful
// SetString without modeling the call's unspecified old receiver value.
// A later production planner still owns string-expression order, the
// private numeric role, and the observable success/false tuple uses.
func stockBigIntFreshDecimalInput(p *Package, pkg *types.Package, call *ast.CallExpr) ast.Expr {
	if call == nil || len(call.Args) != 2 {
		return nil
	}
	sig := stockBigIntSelected(p, call, pkg, "SetString")
	if sig == nil || sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), stockBigIntPointer(pkg)) ||
		!types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool]) {
		return nil
	}
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	fresh, _ := ast.Unparen(sel.X).(*ast.CallExpr)
	base := p.Info.Types[call.Args[1]].Value
	if base == nil || base.Kind() != constant.Int || !stockBigIntNewExpr(p, fresh, pkg) {
		return nil
	}
	k, ok := constant.Int64Val(base)
	if !ok || k != 10 {
		return nil
	}
	return call.Args[0]
}

func planStockBigIntFreshDecimalExample(c *Compiler, p *Package, pkg *types.Package, branch *ast.IfStmt) *stockBigIntStmt {
	bind, _ := branch.Init.(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 || len(bind.Rhs) != 1 {
		return nil
	}
	call, _ := ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	raw := stockBigIntFreshDecimalInput(p, pkg, call)
	if raw == nil {
		return nil
	}
	srcID, _ := ast.Unparen(raw).(*ast.Ident)
	resultID, _ := bind.Lhs[0].(*ast.Ident)
	okID, _ := bind.Lhs[1].(*ast.Ident)
	predID, _ := ast.Unparen(branch.Cond).(*ast.Ident)
	if srcID == nil || resultID == nil || okID == nil || predID == nil {
		return nil
	}
	src, _ := p.Info.Uses[srcID].(*types.Var)
	result, _ := p.Info.Defs[resultID].(*types.Var)
	status, _ := p.Info.Defs[okID].(*types.Var)
	if src == nil || result == nil || status == nil || p.Info.Uses[predID] != status ||
		!types.Identical(src.Type(), types.Typ[types.String]) {
		return nil
	}
	writes := func(body *ast.BlockStmt, expected *types.Var) bool {
		if body == nil || len(body.List) != 1 {
			return false
		}
		stmt, _ := body.List[0].(*ast.ExprStmt)
		if stmt == nil {
			return false
		}
		call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
			!plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
			return false
		}
		id, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
		return id != nil && p.Info.Uses[id] == expected
	}
	otherwise, _ := branch.Else.(*ast.BlockStmt)
	if !writes(branch.Body, result) || !writes(otherwise, status) {
		return nil
	}
	return &stockBigIntStmt{op: stockBigIntFreshDecimalPrint, dst: result, lhs: src, rhs: status}
}
