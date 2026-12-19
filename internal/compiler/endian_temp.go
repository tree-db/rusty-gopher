package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
)

// A scratch array qualifies only when it is declared, filled by a typed
// standard-order PutUint, and appended whole in three adjacent statements.
// Counting the actual binding across the whole body excludes retained aliases,
// any other reads, shadowed names, captures, and different execution paths.
type endianTempPlan struct {
	array         map[*types.Var]bool
	store, spread map[*ast.CallExpr]*types.Var
}

func planEndianTemps(f *ast.FuncDecl, info *types.Info) *endianTempPlan {
	if f.Body == nil {
		return nil
	}
	var out *endianTempPlan
	ident := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := info.ObjectOf(id).(*types.Var)
		return v
	}
	fullView := func(x ast.Expr, v *types.Var) bool {
		s, ok := ast.Unparen(x).(*ast.SliceExpr)
		return ok && s.Low == nil && s.High == nil && s.Max == nil && !s.Slice3 && ident(s.X) == v
	}
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if _, ok := node.(*ast.FuncLit); ok {
			return false
		}
		b, ok := node.(*ast.BlockStmt)
		if !ok {
			return true
		}
		for i := 0; i+2 < len(b.List); i++ {
			d, ok := b.List[i].(*ast.DeclStmt)
			if !ok {
				continue
			}
			g, ok := d.Decl.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			vd, ok := g.Specs[0].(*ast.ValueSpec)
			if !ok || len(vd.Names) != 1 || len(vd.Values) != 0 {
				continue
			}
			v, ok := info.Defs[vd.Names[0]].(*types.Var)
			if !ok {
				continue
			}
			arr, ok := v.Type().(*types.Array)
			if !ok || !types.Identical(arr.Elem(), types.Typ[types.Byte]) || (arr.Len() != 2 && arr.Len() != 4 && arr.Len() != 8) {
				continue
			}
			exp, ok := b.List[i+1].(*ast.ExprStmt)
			if !ok {
				continue
			}
			put, ok := ast.Unparen(exp.X).(*ast.CallExpr)
			if !ok || put.Ellipsis.IsValid() || len(put.Args) != 2 || !fullView(put.Args[0], v) {
				continue
			}
			m, ok := ast.Unparen(put.Fun).(*ast.SelectorExpr)
			if !ok || info.Selections[m] == nil || m.Sel.Name != "PutUint"+strconv.FormatInt(arr.Len()*8, 10) {
				continue
			}
			order, ok := ast.Unparen(m.X).(*ast.SelectorExpr)
			if !ok || (order.Sel.Name != "BigEndian" && order.Sel.Name != "LittleEndian") {
				continue
			}
			pkgID, ok := ast.Unparen(order.X).(*ast.Ident)
			if !ok {
				continue
			}
			pkg, ok := info.Uses[pkgID].(*types.PkgName)
			if !ok || pkg.Imported().Path() != "encoding/binary" || pkg.Imported().Scope().Lookup(order.Sel.Name) != info.Uses[order.Sel] {
				continue
			}
			// The word has no calls, conversions, indirections or assignment effects.
			operand := ast.Unparen(put.Args[1])
			if unary, ok := operand.(*ast.UnaryExpr); ok && unary.Op == token.XOR {
				operand = ast.Unparen(unary.X)
			}
			value := ident(operand)
			if value == nil || value.Pkg() == nil || value.Parent() == value.Pkg().Scope() {
				continue
			}
			var basic types.BasicKind
			switch arr.Len() {
			case 2:
				basic = types.Uint16
			case 4:
				basic = types.Uint32
			case 8:
				basic = types.Uint64
			}
			if !types.Identical(value.Type(), types.Typ[basic]) {
				continue
			}
			set, ok := b.List[i+2].(*ast.AssignStmt)
			if !ok || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
				continue
			}
			dst := ident(set.Lhs[0])
			if dst == nil || dst.Pkg() == nil || dst.Parent() == dst.Pkg().Scope() || !types.Identical(dst.Type(), types.NewSlice(types.Typ[types.Byte])) {
				continue
			}
			app, ok := ast.Unparen(set.Rhs[0]).(*ast.CallExpr)
			if !ok || len(app.Args) != 2 || !app.Ellipsis.IsValid() || ident(app.Args[0]) != dst || !fullView(app.Args[1], v) {
				continue
			}
			fn, ok := ast.Unparen(app.Fun).(*ast.Ident)
			if !ok || info.Uses[fn] != types.Universe.Lookup("append") {
				continue
			}
			if out == nil {
				out = &endianTempPlan{map[*types.Var]bool{}, map[*ast.CallExpr]*types.Var{}, map[*ast.CallExpr]*types.Var{}}
			}
			out.array[v] = true
			out.store[put] = v
			out.spread[app] = v
		}
		return true
	})
	// Most sliced arrays are not endian scratch. Only walk references for
	// syntactically plausible candidates, counting their exact bindings inside
	// closures too; an additional observed or retained use forces fallback.
	if out == nil {
		return nil
	}
	uses := make(map[*types.Var]int)
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && out.array[v] {
				uses[v]++
			}
		}
		return true
	})
	for v := range out.array {
		if uses[v] != 2 {
			delete(out.array, v)
		}
	}
	if len(out.array) == 0 {
		return nil
	}
	for call, v := range out.store {
		if !out.array[v] {
			delete(out.store, call)
		}
	}
	for call, v := range out.spread {
		if !out.array[v] {
			delete(out.spread, call)
		}
	}
	return out
}
