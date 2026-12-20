package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Only counted-loop reads matter here. Preserve the ordinary owned snapshot
// everywhere else, or if the receiver is addressable through a different
// path, captured, rebound, or not a plain local.
func (e Emitter) planStableLocalStringIndexes(body *ast.BlockStmt) map[*ast.IndexExpr]*types.Var {
	if !e.production() || e.genericName != "" || body == nil {
		return nil
	}
	info := e.p.Info
	var candidates map[*ast.IndexExpr]*types.Var
	up := parentNodes(body)
	local := func(x ast.Expr) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		if v == nil || v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
			e.slots[v] || e.arraySlots[v] {
			return nil
		}
		return v
	}
	var pureIndex func(ast.Expr) bool
	pureIndex = func(x ast.Expr) bool {
		x = ast.Unparen(x)
		t := info.TypeOf(x)
		if t == nil {
			return false
		}
		b, ok := types.Unalias(t).Underlying().(*types.Basic)
		if !ok || b.Info()&types.IsInteger == 0 {
			return false
		}
		if info.Types[x].Value != nil {
			return true
		}
		switch n := x.(type) {
		case *ast.Ident:
			return local(n) != nil
		case *ast.BinaryExpr:
			return (n.Op == token.ADD || n.Op == token.SUB) && pureIndex(n.X) && pureIndex(n.Y)
		}
		return false
	}
	ast.Inspect(body, func(node ast.Node) bool {
		n, ok := node.(*ast.IndexExpr)
		if !ok {
			return true
		}
		v := local(n.X)
		if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) || !pureIndex(n.Index) {
			return true
		}
		inLoop := false
		for p := up[n]; p != nil; p = up[p] {
			switch p.(type) {
			case *ast.FuncLit:
				return true
			case *ast.ForStmt:
				inLoop = true
			}
		}
		if inLoop {
			if candidates == nil {
				candidates = make(map[*ast.IndexExpr]*types.Var)
			}
			candidates[n] = v
		}
		return true
	})
	if len(candidates) == 0 {
		return nil
	}
	unstable := make(map[*types.Var]bool)
	rebind := func(x ast.Expr) {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return
		}
		if v, ok := info.Uses[id].(*types.Var); ok {
			unstable[v] = true
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.AssignStmt:
			for _, x := range n.Lhs {
				rebind(x)
			}
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				if n.Key != nil {
					rebind(n.Key)
				}
				if n.Value != nil {
					rebind(n.Value)
				}
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				rebind(n.X)
			}
		case *ast.Ident:
			if v, ok := info.Uses[n].(*types.Var); ok && goStr(v.Type()) {
				for p := up[n]; p != nil; p = up[p] {
					if _, ok := p.(*ast.FuncLit); ok {
						unstable[v] = true
						break
					}
				}
			}
		}
		return true
	})
	for n, v := range candidates {
		if unstable[v] {
			delete(candidates, n)
		}
	}
	return candidates
}

func (e Emitter) borrowStableLocalStringIndex(n *ast.IndexExpr, emittedHost string) (string, bool) {
	v := e.stableStringIndexes[n]
	if v == nil || e.recursiveBorrow[v] != "" || (e.typedRecover != nil && e.typedRecover.slots[v] != "") {
		return "", false
	}
	// Verify the selected Rust storage. Any other representation retains its
	// original lowering. The caller still uses the normal trapping e.index.
	place := e.object(v, v.Name())
	return place, emittedHost == "("+place+").clone()"
}
