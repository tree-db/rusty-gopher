package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type privateIntRows struct {
	decls   map[*ast.AssignStmt]*types.Var
	lengths map[*ast.CallExpr]*types.Var
	reads   map[*ast.IndexExpr]*types.Var
	writes  map[*ast.AssignStmt]*types.Var
}

// This is a representation change, not admission. Require existing counted-
// row evidence and independently prove that the fresh []int header never
// escapes and its elements are only read as scalar values or assigned an int.
func (e Emitter) planPrivateIntRows(f *ast.FuncDecl) *privateIntRows {
	if len(e.c.countedIntSliceReads) == 0 || f.Body == nil || f.Type.TypeParams != nil || e.test || e.genericName != "" {
		return nil
	}
	info := e.p.Info
	parents := map[ast.Node]ast.Node{}
	stack := []ast.Node{}
	blocked := false
	candidates := map[*types.Var]*ast.AssignStmt{}
	counted := map[*types.Var]bool{}
	localInt := func(x ast.Expr) bool {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return false
		}
		v, ok := info.Uses[id].(*types.Var)
		return ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() && types.Identical(v.Type(), types.Typ[types.Int]) && !e.slots[v]
	}
	one := func(x ast.Expr) bool {
		v := info.Types[x].Value
		return v != nil && v.Kind() == constant.Int && constant.Compare(v, token.EQL, constant.MakeInt64(1))
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			blocked = true
		case *ast.IndexExpr:
			if e.c.countedIntSliceReads[x] {
				if id, ok := x.X.(*ast.Ident); ok {
					if v, ok := info.Uses[id].(*types.Var); ok {
						counted[v] = true
					}
				}
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				return true
			}
			id, ok := x.Lhs[0].(*ast.Ident)
			if !ok {
				return true
			}
			v, ok := info.Defs[id].(*types.Var)
			if !ok || !types.Identical(v.Type(), types.NewSlice(types.Typ[types.Int])) || e.slots[v] {
				return true
			}
			mk, ok := x.Rhs[0].(*ast.CallExpr)
			if !ok || len(mk.Args) != 2 {
				return true
			}
			mi, ok := mk.Fun.(*ast.Ident)
			if !ok || info.Uses[mi] != types.Universe.Lookup("make") {
				return true
			}
			b, ok := ast.Unparen(mk.Args[1]).(*ast.BinaryExpr)
			if ok && b.Op == token.ADD && localInt(b.X) && one(b.Y) {
				candidates[v] = x
			}
		}
		return true
	})
	if blocked || len(candidates) == 0 {
		return nil
	}
	result := &privateIntRows{map[*ast.AssignStmt]*types.Var{}, map[*ast.CallExpr]*types.Var{}, map[*ast.IndexExpr]*types.Var{}, map[*ast.AssignStmt]*types.Var{}}
	banned := map[*types.Var]bool{}
	for node, parent := range parents {
		id, ok := node.(*ast.Ident)
		if !ok {
			continue
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || candidates[v] == nil {
			continue
		}
		switch x := parent.(type) {
		case *ast.CallExpr:
			bi, ok := x.Fun.(*ast.Ident)
			if ok && info.Uses[bi] == types.Universe.Lookup("len") && len(x.Args) == 1 && x.Args[0] == id {
				result.lengths[x] = v
			} else {
				banned[v] = true
			}
		case *ast.IndexExpr:
			if x.X != id {
				banned[v] = true
				continue
			}
			ixOK := localInt(x.Index)
			if b, ok := ast.Unparen(x.Index).(*ast.BinaryExpr); ok {
				ixOK = b.Op == token.SUB && localInt(b.X) && one(b.Y)
			}
			if !ixOK {
				banned[v] = true
				continue
			}
			if a, ok := parents[x].(*ast.AssignStmt); ok && len(a.Lhs) == 1 && a.Lhs[0] == x {
				if a.Tok != token.ASSIGN || len(a.Rhs) != 1 || !localInt(a.Rhs[0]) {
					banned[v] = true
				} else {
					result.writes[a] = v
				}
				continue
			}
			if !privateRowScalarUse(parents, x) {
				banned[v] = true
				continue
			}
			result.reads[x] = v
		default:
			banned[v] = true
		}
	}
	live := func(v *types.Var) bool { return counted[v] && !banned[v] }
	for v, a := range candidates {
		if live(v) {
			result.decls[a] = v
		}
	}
	if len(result.decls) == 0 {
		return nil
	}
	for k, v := range result.reads {
		if !live(v) {
			delete(result.reads, k)
		}
	}
	for k, v := range result.writes {
		if !live(v) {
			delete(result.writes, k)
		}
	}
	for k, v := range result.lengths {
		if !live(v) {
			delete(result.lengths, k)
		}
	}
	return result
}

// Admit scalar uses, not Go addressable lvalues. In particular &((row[i]))
// is not a scalar read and must refuse this whole optimization.
func privateRowScalarUse(parents map[ast.Node]ast.Node, x ast.Node) bool {
	for {
		parent := parents[x]
		switch p := parent.(type) {
		case *ast.ParenExpr:
			x = p
			continue
		case *ast.BinaryExpr:
			return p.X == x || p.Y == x
		case *ast.CallExpr:
			for _, a := range p.Args {
				if a == x {
					return true
				}
			}
		case *ast.ReturnStmt:
			for _, r := range p.Results {
				if r == x {
					return true
				}
			}
		case *ast.AssignStmt:
			if len(p.Lhs) == 1 && len(p.Rhs) == 1 && p.Rhs[0] == x {
				_, ok := p.Lhs[0].(*ast.Ident)
				return ok
			}
		}
		return false
	}
}

func (e Emitter) privateIntRowAssignment(a *ast.AssignStmt) string {
	if e.localRows == nil {
		return ""
	}
	if v := e.localRows.decls[a]; v != nil {
		// Retain normal make validation; storage here is never returned/aliased.
		_ = e.eval(a.Rhs[0], e.p.Info.TypeOf(a.Lhs[0]))
		size := a.Rhs[0].(*ast.CallExpr).Args[1]
		return "let mut " + e.object(v, v.Name()) + ": Vec<i64> = vec![0i64; usize::try_from(" + e.eval(size, nil) + ").expect(\"slice bound out of range\")];\n"
	}
	if v := e.localRows.writes[a]; v != nil {
		ix := a.Lhs[0].(*ast.IndexExpr)
		return "{ let _g_row_ix = " + e.eval(ix.Index, nil) + "; let _g_row_rhs = " + e.eval(a.Rhs[0], types.Typ[types.Int]) + "; " + e.object(v, v.Name()) + "[usize::try_from(_g_row_ix).expect(\"slice index out of range\")] = _g_row_rhs; }\n"
	}
	return ""
}
