package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"math"
)

func integerConstant(p *Package, x ast.Expr) constant.Value {
	v := p.Info.Types[x].Value
	if v != nil && v.Kind() == constant.Int {
		return v
	}
	return nil
}

// Prove that the already-admitted byte-indexed declaration is total and
// side-effect free when given at least the returned number of bytes. This
// smaller subset admits only constant branches and returns made from
// checked reads, integer conversions and trap-free bit operations. It is
// not a general purity claim for a byte-indexed generic helper.
func totalByteIndexPrefix(p *Package, body *ast.BlockStmt, seq *types.Var) int64 {
	var need int64
	var expr func(ast.Expr) bool
	expr = func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if integerConstant(p, x) != nil {
			return true
		}
		switch a := x.(type) {
		case *ast.IndexExpr:
			id, ok := ast.Unparen(a.X).(*ast.Ident)
			if !ok || p.Info.Uses[id] != seq {
				return false
			}
			v := integerConstant(p, a.Index)
			if v == nil {
				return false
			}
			i, ok := constant.Int64Val(v)
			if !ok || i < 0 || i == math.MaxInt64 {
				return false
			}
			need = max(need, i+1)
			return true
		case *ast.CallExpr:
			t, ok := p.Info.TypeOf(a).(*types.Basic)
			return ok && t.Info()&types.IsInteger != 0 && p.Info.Types[a.Fun].IsType() &&
				len(a.Args) == 1 && !a.Ellipsis.IsValid() && expr(a.Args[0])
		case *ast.BinaryExpr:
			switch a.Op {
			case token.AND, token.OR, token.XOR, token.AND_NOT:
				return expr(a.X) && expr(a.Y)
			case token.SHL, token.SHR:
				v := integerConstant(p, a.Y)
				return v != nil && constant.Sign(v) >= 0 && expr(a.X)
			}
		}
		return false
	}
	var stmt func(ast.Stmt) bool
	stmt = func(s ast.Stmt) bool {
		switch v := s.(type) {
		case *ast.BlockStmt:
			for _, row := range v.List {
				if !stmt(row) {
					return false
				}
			}
			return true
		case *ast.ReturnStmt:
			return len(v.Results) == 1 && expr(v.Results[0])
		case *ast.IfStmt:
			b := p.Info.Types[v.Cond].Value
			return v.Init == nil && b != nil && b.Kind() == constant.Bool &&
				stmt(v.Body) && (v.Else == nil || stmt(v.Else))
		}
		return false
	}
	if !stmt(body) {
		return 0
	}
	return need
}

func guardedByteHeader(p *Package, x ast.Expr) (*types.Var, int64) {
	cmp, ok := ast.Unparen(x).(*ast.BinaryExpr)
	if !ok || cmp.Op != token.GTR {
		return nil, 0
	}
	call, ok := ast.Unparen(cmp.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil, 0
	}
	f, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || p.Info.Uses[f] != types.Universe.Lookup("len") {
		return nil, 0
	}
	id, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok {
		return nil, 0
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() ||
		genericByteIndexType(v.Type()) == "" {
		return nil, 0
	}
	c := integerConstant(p, cmp.Y)
	if c == nil {
		return nil, 0
	}
	bound, ok := constant.Int64Val(c)
	if !ok || bound < 0 || bound == math.MaxInt64 {
		return nil, 0
	}
	return v, bound + 1
}

func byteWordOR(p *Package, x ast.Expr) *ast.BinaryExpr {
	for {
		b, ok := ast.Unparen(x).(*ast.BinaryExpr)
		if !ok {
			return nil
		}
		switch b.Op {
		case token.OR:
			return b
		case token.AND, token.EQL, token.NEQ:
			// Allow only non-effectful constant masks or comparisons
			// around the OR. Other operations get no transferred fact.
			if integerConstant(p, b.Y) != nil {
				x = b.X
			} else if integerConstant(p, b.X) != nil {
				x = b.Y
			} else {
				return nil
			}
		default:
			return nil
		}
	}
}

func sameByteHeader(p *Package, x ast.Expr, v *types.Var) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && p.Info.Uses[id] == v
}

func byteHeaderDoesNotEscape(p *Package, body ast.Node, v *types.Var) bool {
	refers := func(root ast.Node) bool {
		found := false
		ast.Inspect(root, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == v {
				found = true
			}
			return !found
		})
		return found
	}
	safe := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !safe {
			return false
		}
		switch a := n.(type) {
		case *ast.FuncLit:
			// Do not prove anything about a captured header slot, even
			// if the closure appears to be only a reader.
			safe = !refers(a.Body)
			return false
		case *ast.UnaryExpr:
			if a.Op == token.AND && refers(a.X) {
				safe = false
				return false
			}
		}
		return true
	})
	return safe
}

func (e Emitter) planGuardedByteSuffixes(root ast.Node) map[*ast.SliceExpr]bool {
	if len(e.c.genericCalls) == 0 {
		return nil
	}
	var out map[*ast.SliceExpr]bool
	escapeChecked := map[*types.Var]bool{}
	escapes := map[*types.Var]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		if _, closure := n.(*ast.FuncLit); closure {
			return false
		}
		b, ok := n.(*ast.BinaryExpr)
		if !ok || b.Op != token.LAND {
			return true
		}
		v, available := guardedByteHeader(e.p, b.X)
		if v == nil {
			return true
		}
		group := byteWordOR(e.p, b.Y)
		if group == nil {
			return true
		}
		if !escapeChecked[v] {
			escapes[v] = !byteHeaderDoesNotEscape(e.p, root, v)
			escapeChecked[v] = true
		}
		if escapes[v] {
			return true
		}
		var suffixes []*ast.SliceExpr
		var prove func(ast.Expr) bool
		prove = func(x ast.Expr) bool {
			switch a := ast.Unparen(x).(type) {
			case *ast.BinaryExpr:
				return a.Op == token.OR && prove(a.X) && prove(a.Y)
			case *ast.CallExpr:
				g := e.c.genericCalls[a]
				if g == nil || g.totalByteIndexPrefix == 0 || len(a.Args) != 1 ||
					a.Ellipsis.IsValid() || g.totalByteIndexPrefix > available {
					return false
				}
				x := ast.Unparen(a.Args[0])
				if sameByteHeader(e.p, x, v) {
					return true
				}
				s, ok := x.(*ast.SliceExpr)
				if !ok || s.Slice3 || s.Low == nil || s.High != nil || !sameByteHeader(e.p, s.X, v) {
					return false
				}
				k := integerConstant(e.p, s.Low)
				if k == nil {
					return false
				}
				offset, ok := constant.Int64Val(k)
				if !ok || offset < 0 || offset > available-g.totalByteIndexPrefix {
					return false
				}
				suffixes = append(suffixes, s)
				return true
			}
			return false
		}
		if prove(group) && len(suffixes) != 0 {
			if out == nil {
				out = make(map[*ast.SliceExpr]bool)
			}
			for _, s := range suffixes {
				out[s] = true
			}
		}
		return true
	})
	return out
}
