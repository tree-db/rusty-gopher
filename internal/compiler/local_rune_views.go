package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func localRuneVar(p *Package, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v
}

// Both Go and native have the same input length for a private rune conversion
// but can disagree about capacity, including when their old lengths match.
// A checked view must not access one element beyond its *current length*.
// Never infer a relationship between different slice headers' lengths.
func localRuneViewOwners(p *Package, body *ast.BlockStmt) map[*ast.SliceExpr]*types.Var {
	writes := make(map[*types.Var][]ast.Node)
	addr := make(map[*types.Var]bool)
	var loops []*ast.ForStmt
	var views []*ast.SliceExpr
	noteWrite := func(x ast.Expr, node ast.Node) {
		if v := localRuneVar(p, x); v != nil {
			writes[v] = append(writes[v], node)
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.ForStmt:
			loops = append(loops, x)
		case *ast.SliceExpr:
			if v := localRuneVar(p, x.X); v != nil && testRuneSlice(v.Type()) && !x.Slice3 {
				views = append(views, x)
			}
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				noteWrite(lhs, x)
			}
		case *ast.IncDecStmt:
			noteWrite(x.X, x)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				noteWrite(x.Key, x)
				noteWrite(x.Value, x)
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if v := localRuneVar(p, x.X); v != nil {
					addr[v] = true
				}
			}
		}
		return true
	})
	if len(views) == 0 {
		return nil
	}
	lenArg := func(x ast.Expr) ast.Expr {
		c, ok := ast.Unparen(x).(*ast.CallExpr)
		if !ok || len(c.Args) != 1 || c.Ellipsis.IsValid() {
			return nil
		}
		id, _ := ast.Unparen(c.Fun).(*ast.Ident)
		if p.Info.ObjectOf(id) != types.Universe.Lookup("len") {
			return nil
		}
		return c.Args[0]
	}
	zero := func(x ast.Expr) bool {
		tv := p.Info.Types[x]
		return tv.Value != nil && tv.Value.Kind() == constant.Int && constant.Sign(tv.Value) == 0
	}
	nonnegative := map[*types.Var]*ast.BlockStmt{}
	for _, loop := range loops {
		init, io := loop.Init.(*ast.AssignStmt)
		cond, co := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
		post, po := loop.Post.(*ast.IncDecStmt)
		if !io || !co || !po || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
			!zero(init.Rhs[0]) || cond.Op != token.LSS || lenArg(cond.Y) == nil || post.Tok != token.INC {
			continue
		}
		i := localRuneVar(p, init.Lhs[0])
		if i == nil || addr[i] || !types.Identical(i.Type(), types.Typ[types.Int]) ||
			len(writes[i]) != 2 || writes[i][0] != init || writes[i][1] != post ||
			localRuneVar(p, cond.X) != i || localRuneVar(p, post.X) != i {
			continue
		}
		// Every increment reached from the body starts below len(...),
		// hence cannot overflow int; no other writes or aliases to i exist.
		nonnegative[i] = loop.Body
	}
	okView := make(map[*ast.SliceExpr]*types.Var)
	for _, view := range views {
		v := localRuneVar(p, view.X)
		// Absent high defaults to len, never cap. Explicit length is safe
		// only when read from exactly the same typed slice owner.
		if view.High == nil || localRuneVar(p, lenArg(view.High)) == v {
			okView[view] = v
			continue
		}
		d, ok := ast.Unparen(view.High).(*ast.BinaryExpr)
		if !ok || d.Op != token.SUB || localRuneVar(p, lenArg(d.X)) != v {
			continue
		}
		if tv := p.Info.Types[d.Y]; tv.Value != nil && tv.Value.Kind() == constant.Int && constant.Sign(tv.Value) >= 0 {
			okView[view] = v
			continue
		}
		if scope := nonnegative[localRuneVar(p, d.Y)]; scope != nil && scope.Pos() <= view.Pos() && view.End() <= scope.End() {
			okView[view] = v
		}
	}
	return okView
}
