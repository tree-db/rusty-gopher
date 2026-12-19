package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// boundedRuneSnapshots recognizes an immediate string snapshot from a fresh
// private rune slice under an exit guard for that exact header. Since the
// upper bound cannot exceed len, Go's hidden conversion capacity is irrelevant.
// This does not certify a saved view, mutation, cap observation, or escape.
func boundedRuneSnapshots(p *Package, body *ast.BlockStmt) map[*ast.SliceExpr]*types.Var {
	info := p.Info
	varOf := func(x ast.Expr) *types.Var { return localRuneVar(p, x) }
	writes := map[*types.Var]int{}
	addressed := map[*types.Var]bool{}
	write := func(x ast.Expr) {
		if v := varOf(x); v != nil {
			writes[v]++
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				write(lhs)
			}
		case *ast.IncDecStmt:
			write(x.X)
		case *ast.RangeStmt:
			if x.Tok == token.ASSIGN {
				write(x.Key)
				write(x.Value)
			}
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				addressed[varOf(x.X)] = true
			}
		}
		return true
	})
	localInt := func(x ast.Expr) *types.Var {
		v := varOf(x)
		if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
			!types.Identical(v.Type(), types.Typ[types.Int]) ||
			writes[v] != 0 || addressed[v] {
			return nil
		}
		return v
	}
	fresh := map[*types.Var]bool{}
	length := func(x ast.Expr) *types.Var {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return nil
		}
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if id == nil || info.ObjectOf(id) != types.Universe.Lookup("len") {
			return nil
		}
		v := varOf(call.Args[0])
		if !fresh[v] {
			return nil
		}
		return v
	}
	sign := func(x ast.Expr) (int, bool) {
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Sign(v), true
	}

	// Only facts from a sibling, earlier if whose sole action exits this
	// function. Branch-local facts or later checks never dominate a view.
	nonnegative := map[*types.Var]bool{}
	boundedBy := map[*types.Var]map[*types.Var]bool{}
	out := map[*ast.SliceExpr]*types.Var{}
	for _, stmt := range body.List {
		switch s := stmt.(type) {
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
				continue
			}
			v := varOf(s.Lhs[0])
			call, _ := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
			if v != nil && writes[v] == 1 && !addressed[v] &&
				call != nil && localRuneSliceInput(p, call) != nil {
				fresh[v] = true
			}
		case *ast.IfStmt:
			if s.Init != nil || s.Else != nil || len(s.Body.List) != 1 {
				continue
			}
			if _, ok := s.Body.List[0].(*ast.ReturnStmt); !ok {
				continue
			}
			cond, _ := ast.Unparen(s.Cond).(*ast.BinaryExpr)
			if cond == nil || cond.Op != token.LSS && cond.Op != token.LEQ {
				continue
			}
			if start := localInt(cond.X); start != nil {
				if z, ok := sign(cond.Y); ok && z == 0 {
					nonnegative[start] = true
				}
			}
			if v, n := length(cond.X), localInt(cond.Y); v != nil && n != nil {
				if boundedBy[v] == nil {
					boundedBy[v] = map[*types.Var]bool{}
				}
				boundedBy[v][n] = true
			}
		case *ast.ReturnStmt:
			ast.Inspect(s, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				input := runeSnapshotInput(p, call)
				view, _ := ast.Unparen(input).(*ast.SliceExpr)
				if view == nil || view.Low != nil || view.High == nil || view.Slice3 {
					return true
				}
				v := varOf(view.X)
				if !fresh[v] {
					return true
				}
				hi := ast.Unparen(view.High)
				limit := localInt(hi)
				if sub, ok := hi.(*ast.BinaryExpr); ok && sub.Op == token.SUB {
					// n >= 0 and k >= 0, both Go int: n-k cannot wrap or
					// exceed n. Negative results still trap on the view.
					n := localInt(sub.X)
					if k, ok := sign(sub.Y); n != nil && nonnegative[n] && ok && k >= 0 {
						limit = n
					}
				}
				if limit != nil && boundedBy[v][limit] {
					out[view] = v
				}
				return true
			})
		}
	}
	return out
}
