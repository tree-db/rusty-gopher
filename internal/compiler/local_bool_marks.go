package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A mark array needs no shared Go backing store when the only uses of
// its header are plain integer-indexed reads in conditions and writes of
// literal bools. All other uses deliberately keep the ordinary slice path.
type localBoolMarks struct {
	makeLen map[*ast.AssignStmt]ast.Expr
	reads   map[*ast.IndexExpr]*types.Var
	stores  map[*ast.AssignStmt]*types.Var
}

func (e Emitter) planLocalBoolMarks(f *ast.FuncDecl) *localBoolMarks {
	if f.Body == nil || e.test || e.genericName != "" || f.Type.TypeParams != nil {
		return nil
	}
	info := e.p.Info
	vars := map[*types.Var]bool{}
	decls := map[*types.Var]*ast.AssignStmt{}
	lens := map[*ast.AssignStmt]ast.Expr{}
	excluded := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			excluded = true
		}
		a, ok := n.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		id, ok := a.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Defs[id].(*types.Var)
		if !ok || !types.Identical(v.Type(), types.NewSlice(types.Typ[types.Bool])) || e.slots[v] {
			return true
		}
		mk, ok := a.Rhs[0].(*ast.CallExpr)
		if !ok || len(mk.Args) != 2 {
			return true
		}
		mi, ok := mk.Fun.(*ast.Ident)
		if !ok || info.Uses[mi] != types.Universe.Lookup("make") {
			return true
		}
		size, ok := mk.Args[1].(*ast.CallExpr)
		if !ok || len(size.Args) != 1 {
			return true
		}
		li, ok := size.Fun.(*ast.Ident)
		if !ok || info.Uses[li] != types.Universe.Lookup("len") {
			return true
		}
		sid, ok := size.Args[0].(*ast.Ident)
		if !ok {
			return true
		}
		sv, ok := info.Uses[sid].(*types.Var)
		if !ok || sv.Pkg() == nil || sv.Parent() == sv.Pkg().Scope() || !types.Identical(sv.Type(), types.Typ[types.String]) {
			return true
		}
		vars[v] = true
		decls[v] = a
		lens[a] = size
		return true
	})
	if excluded || len(vars) == 0 {
		return nil
	}
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	candidate := &localBoolMarks{map[*ast.AssignStmt]ast.Expr{}, map[*ast.IndexExpr]*types.Var{}, map[*ast.AssignStmt]*types.Var{}}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !vars[v] {
			return true
		}
		idx, ok := parents[id].(*ast.IndexExpr)
		if !ok || idx.X != id {
			vars[v] = false
			return true
		}
		index, ok := idx.Index.(*ast.Ident)
		if !ok {
			vars[v] = false
			return true
		}
		ix, ok := info.Uses[index].(*types.Var)
		if !ok || ix.Pkg() == nil || ix.Parent() == ix.Pkg().Scope() || !types.Identical(ix.Type(), types.Typ[types.Int]) {
			vars[v] = false
			return true
		}
		if a, ok := parents[idx].(*ast.AssignStmt); ok && a.Tok == token.ASSIGN && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Lhs[0] == idx {
			val := info.Types[a.Rhs[0]].Value
			if val == nil || val.Kind() != constant.Bool {
				vars[v] = false
				return true
			}
			candidate.stores[a] = v
			return true
		}
		// Restrict reads to guards, never an addressable/reference-producing expression.
		var expr ast.Node = idx
		for {
			switch x := parents[expr].(type) {
			case *ast.ParenExpr:
				expr = x
				continue
			case *ast.UnaryExpr:
				if x.Op == token.NOT {
					expr = x
					continue
				}
			case *ast.BinaryExpr:
				if x.Op == token.LAND || x.Op == token.LOR {
					expr = x
					continue
				}
			case *ast.IfStmt:
				if x.Cond == expr {
					candidate.reads[idx] = v
					return true
				}
			case *ast.ForStmt:
				if x.Cond == expr {
					candidate.reads[idx] = v
					return true
				}
			}
			vars[v] = false
			return true
		}
	})
	for k, v := range candidate.stores {
		if !vars[v] {
			delete(candidate.stores, k)
		}
	}
	for k, v := range candidate.reads {
		if !vars[v] {
			delete(candidate.reads, k)
		}
	}
	for v, ok := range vars {
		if ok {
			a := decls[v]
			candidate.makeLen[a] = lens[a]
		}
	}
	return candidate
}

func (e Emitter) localMarkAssignment(n *ast.AssignStmt) string {
	if e.localMarks != nil {
		if size := e.localMarks.makeLen[n]; size != nil {
			// Run normal validation too; this specializes representation, not admission.
			_ = e.eval(n.Rhs[0], e.p.Info.TypeOf(n.Lhs[0]))
			id := n.Lhs[0].(*ast.Ident)
			v := e.p.Info.Defs[id].(*types.Var)
			return "let mut " + e.object(v, v.Name()) + ": Vec<bool> = vec![false; usize::try_from(" + e.eval(size, nil) + ").expect(\"slice bound out of range\")];\n"
		}
		if v := e.localMarks.stores[n]; v != nil {
			idx := n.Lhs[0].(*ast.IndexExpr)
			return "{ let _g_mark_ix = " + e.eval(idx.Index, nil) + "; let _g_mark_rhs = " + e.eval(n.Rhs[0], types.Typ[types.Bool]) + "; " + e.object(v, v.Name()) + "[usize::try_from(_g_mark_ix).expect(\"slice index out of range\")] = _g_mark_rhs; }\n"
		}
	}
	return ""
}
