package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// tied to the same typed *Int as the stock adapter. No generic math/big
// import permission or production Any dispatch is installed by this check.
func stockBigIntWordMethod(p *Package, call *ast.CallExpr, pkg *types.Package) stockBigIntOp {
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return 0
	}
	signature := stockBigIntSelected(p, call, pkg, s.Sel.Name)
	if signature == nil {
		return 0
	}
	params, results := signature.Params(), signature.Results()
	if results.Len() != 1 {
		return 0
	}
	t := results.At(0).Type()
	if params.Len() == 0 {
		switch s.Sel.Name {
		case "IsInt64":
			if types.Identical(t, types.Typ[types.Bool]) {
				return stockBigIntIsSignedWord
			}
		case "Int64":
			if types.Identical(t, types.Typ[types.Int64]) {
				return stockBigIntReadSignedWord
			}
		case "Sign":
			if types.Identical(t, types.Typ[types.Int]) {
				return stockBigIntSign
			}
		case "String":
			if types.Identical(t, types.Typ[types.String]) {
				return stockBigIntText
			}
		}
	}
	if params.Len() == 1 && s.Sel.Name == "SetUint64" &&
		types.Identical(params.At(0).Type(), types.Typ[types.Uint64]) &&
		types.Identical(t, stockBigIntPointer(pkg)) {
		return stockBigIntSetUnsignedWord
	}
	return 0
}

func stockBigIntWordConstant(p *Package, arg ast.Expr) (uint64, bool) {
	m := p.Info.Types[arg].Value
	if m == nil || m.Kind() != constant.Int {
		return 0, false
	}
	return constant.Uint64Val(m)
}

func stockBigIntNewExpr(p *Package, n *ast.CallExpr, pkg *types.Package) bool {
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return false
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	a, _ := ast.Unparen(n.Args[0]).(*ast.SelectorExpr)
	if id == nil || p.Info.Uses[id] != types.Universe.Lookup("new") ||
		a == nil || !p.Info.Types[n.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(n), stockBigIntPointer(pkg)) {
		return false
	}
	qualifier, _ := a.X.(*ast.Ident)
	if qualifier == nil {
		return false
	}
	owner, _ := p.Info.Uses[qualifier].(*types.PkgName)
	return owner != nil && owner.Imported() == pkg && p.Info.Uses[a.Sel] == pkg.Scope().Lookup("Int")
}

func stockBigIntReceiver(p *Package, call *ast.CallExpr) *types.Var {
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	return v
}

// The first typed Int64 in the true arm must execute without an
// intervening expression, mutation, or rebind. The original input is the
// same lexical pointer variable as the exact checked IsInt64 condition.
// This checks ordinary expression order only; a production caller must
// separately prove its receiver ownership, no concurrent interference,
// and the complete package/Any role before using this native adapter.
func stockBigIntInt64Guard(p *Package, pkg *types.Package, branch *ast.IfStmt) (*types.Var, *ast.CallExpr) {
	if branch == nil || branch.Init != nil || branch.Body == nil || len(branch.Body.List) == 0 {
		return nil, nil
	}
	pred, _ := ast.Unparen(branch.Cond).(*ast.CallExpr)
	if pred == nil || stockBigIntWordMethod(p, pred, pkg) != stockBigIntIsSignedWord {
		return nil, nil
	}
	owner := stockBigIntReceiver(p, pred)
	if owner == nil {
		return nil, nil
	}
	var read *ast.CallExpr
	pick := func(a *ast.AssignStmt) *ast.CallExpr {
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil
		}
		id, _ := a.Lhs[0].(*ast.Ident)
		if id == nil || id.Name == "_" {
			return nil
		}
		v, _ := p.Info.Defs[id].(*types.Var)
		if v == nil || !types.Identical(v.Type(), types.Typ[types.Int64]) {
			return nil
		}
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		return call
	}
	switch s := branch.Body.List[0].(type) {
	case *ast.AssignStmt:
		read = pick(s)
	case *ast.IfStmt:
		// Original nested range guards bind i before inspecting its value.
		b, _ := s.Init.(*ast.AssignStmt)
		read = pick(b)
	case *ast.ReturnStmt:
		if len(s.Results) != 1 {
			return nil, nil
		}
		cast, _ := ast.Unparen(s.Results[0]).(*ast.CallExpr)
		if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 {
			return nil, nil
		}
		id, _ := ast.Unparen(cast.Fun).(*ast.Ident)
		if id == nil || p.Info.Uses[id] != types.Universe.Lookup("float64") {
			return nil, nil
		}
		read, _ = ast.Unparen(cast.Args[0]).(*ast.CallExpr)
	}
	if read == nil || stockBigIntWordMethod(p, read, pkg) != stockBigIntReadSignedWord ||
		stockBigIntReceiver(p, read) != owner {
		return nil, nil
	}
	return owner, read
}
