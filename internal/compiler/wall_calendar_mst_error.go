package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The MST text projection intentionally does not expose a fabricated
// *time.ParseError. Certify the original assignment, its immediate nil check,
// and the nontrapping replacement by an independent formatting error.
// The real Timefmt parse body has this structure; no source names are used.
func (c *Compiler) closedWallMSTErrorUse(p *Package, call *ast.CallExpr, parents map[ast.Node]ast.Node) bool {
	child := ast.Node(call)
	for {
		wrapper, ok := parents[child].(*ast.ParenExpr)
		if !ok {
			break
		}
		child = wrapper
	}
	a, ok := parents[child].(*ast.AssignStmt)
	if !ok || len(a.Lhs) != 2 || len(a.Rhs) != 1 || a.Tok != token.ASSIGN {
		return false
	}
	err, ok := ast.Unparen(a.Lhs[1]).(*ast.Ident)
	if !ok {
		return false
	}
	variable, ok := p.Info.ObjectOf(err).(*types.Var)
	if !ok || variable.Pkg() != p.Type || variable.Parent() == p.Type.Scope() || !goError(variable.Type()) {
		return false
	}
	b, ok := parents[a].(*ast.BlockStmt)
	if !ok {
		// Case clauses hold a list directly, as does the stock Timefmt
		// zone arm. No following statement may intervene in either form.
		arm, ok := parents[a].(*ast.CaseClause)
		if !ok {
			return false
		}
		return c.closedWallMSTReplacement(p, arm.Body, a, call, variable)
	}
	return c.closedWallMSTReplacement(p, b.List, a, call, variable)
}

func (c *Compiler) closedWallMSTReplacement(p *Package, list []ast.Stmt, a *ast.AssignStmt, original *ast.CallExpr, variable *types.Var) bool {
	for i, stmt := range list {
		if stmt != a {
			continue
		}
		if i+1 == len(list) {
			return false
		}
		gate, ok := list[i+1].(*ast.IfStmt)
		if !ok || gate.Init != nil || gate.Else != nil || len(gate.Body.List) != 2 {
			return false
		}
		cond, ok := ast.Unparen(gate.Cond).(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ {
			return false
		}
		x, y := ast.Unparen(cond.X), ast.Unparen(cond.Y)
		if p.Info.Types[x].IsNil() {
			x, y = y, x
		}
		id, ok := x.(*ast.Ident)
		if !ok || p.Info.ObjectOf(id) != variable || !p.Info.Types[y].IsNil() {
			return false
		}
		replace, ok := gate.Body.List[0].(*ast.AssignStmt)
		if !ok || replace.Tok != token.ASSIGN || len(replace.Lhs) != 1 || len(replace.Rhs) != 1 {
			return false
		}
		to, ok := ast.Unparen(replace.Lhs[0]).(*ast.Ident)
		if !ok || p.Info.ObjectOf(to) != variable {
			return false
		}
		finish, ok := gate.Body.List[1].(*ast.ReturnStmt)
		if !ok || len(finish.Results) != 0 {
			return false
		}
		callee, ok := ast.Unparen(replace.Rhs[0]).(*ast.CallExpr)
		if !ok || callee.Ellipsis.IsValid() || len(callee.Args) != 2 || len(original.Args) != 3 {
			return false
		}
		f := c.standardImportedFunc(p, callee)
		if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Errorf" || !c.standardFmtErrors {
			return false
		}
		v := p.Info.Types[ast.Unparen(callee.Args[0])].Value
		if v == nil || v.Kind() != constant.String || !singleWallReplacementQuote(constant.StringVal(v)) {
			return false
		}
		// The original already evaluated the same immutable source slice.
		// Its three distinct operand positions are bound to the same exact
		// locals in the replacement; no mutating statement is in between.
		return sameWallErrorStringSlice(p.Info, original.Args[1], callee.Args[1])
	}
	return false
}

func singleWallReplacementQuote(format string) bool {
	count := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return false
		}
		switch format[i] {
		case '%':
		case 'q':
			count++
		default:
			return false
		}
	}
	return count == 1
}

func sameWallErrorStringSlice(info *types.Info, left, right ast.Expr) bool {
	a, ok := ast.Unparen(left).(*ast.SliceExpr)
	b, valid := ast.Unparen(right).(*ast.SliceExpr)
	if !ok || !valid || a.Slice3 || b.Slice3 || a.Low == nil || b.Low == nil || a.High == nil || b.High == nil ||
		!types.Identical(info.TypeOf(a), types.Typ[types.String]) || !types.Identical(info.TypeOf(b), types.Typ[types.String]) {
		return false
	}
	for _, xs := range [][2]ast.Expr{{a.X, b.X}, {a.Low, b.Low}, {a.High, b.High}} {
		l, ok := ast.Unparen(xs[0]).(*ast.Ident)
		r, valid := ast.Unparen(xs[1]).(*ast.Ident)
		if !ok || !valid {
			return false
		}
		v, ok := info.ObjectOf(l).(*types.Var)
		if !ok || v.IsField() || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() || info.ObjectOf(r) != v {
			return false
		}
	}
	return true
}
