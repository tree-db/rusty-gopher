package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Structural census for a local, append-only fixture table. The stored
// constructor expressions and source string arguments are tickets to
// prove independently, not permission to lower arbitrary checked values.
type nativeReplacerRow struct {
	literal *ast.CompositeLit
	handle  ast.Expr
	text    [2]ast.Expr
}

type nativeReplacerCaseTable struct {
	table    *types.Var
	record   *types.Named
	zero     *ast.ValueSpec
	field    *types.Var
	values   [2]*types.Var
	rows     map[*ast.CallExpr][]nativeReplacerRow
	rangeUse *ast.RangeStmt
	item     *types.Var
	replace  *ast.CallExpr
	writer   *nativeReplacerBufferSite
}

func planNativeReplacerCaseTable(p *Package, root *ast.FuncDecl, stock, bytes *types.Package) *nativeReplacerCaseTable {
	if p == nil || p.Info == nil || root == nil || root.Body == nil ||
		stock == nil || stock.Path() != "strings" || bytes == nil || bytes.Path() != "bytes" {
		return nil
	}
	name, _ := stock.Scope().Lookup("Replacer").(*types.TypeName)
	if name == nil || name.IsAlias() {
		return nil
	}
	ptr := types.NewPointer(name.Type())
	var q *nativeReplacerCaseTable
	for _, st := range root.Body.List {
		r, _ := st.(*ast.RangeStmt)
		if r == nil || r.Tok != token.DEFINE || r.Value == nil || r.Body == nil {
			continue
		}
		x, _ := ast.Unparen(r.X).(*ast.Ident)
		y, _ := ast.Unparen(r.Value).(*ast.Ident)
		if x == nil || y == nil {
			continue
		}
		v, _ := p.Info.Uses[x].(*types.Var)
		item, _ := p.Info.Defs[y].(*types.Var)
		if v == nil || item == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
			continue
		}
		s, _ := types.Unalias(v.Type()).(*types.Slice)
		if s == nil || !types.Identical(s.Elem(), item.Type()) {
			continue
		}
		n, _ := types.Unalias(s.Elem()).(*types.Named)
		if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Parent() == p.Type.Scope() ||
			n.TypeParams().Len() != 0 {
			continue
		}
		plain, _ := n.Underlying().(*types.Struct)
		if plain == nil || plain.NumFields() != 3 {
			continue
		}
		fields := [3]*types.Var{plain.Field(0), plain.Field(1), plain.Field(2)}
		if !types.Identical(fields[0].Type(), ptr) ||
			!types.Identical(fields[1].Type(), types.Typ[types.String]) ||
			!types.Identical(fields[2].Type(), types.Typ[types.String]) ||
			fields[0].Anonymous() || fields[1].Anonymous() || fields[2].Anonymous() {
			continue
		}
		if q != nil {
			return nil
		}
		q = &nativeReplacerCaseTable{table: v, record: n, field: fields[0],
			values: [2]*types.Var{fields[1], fields[2]}, rangeUse: r, item: item,
			rows: make(map[*ast.CallExpr][]nativeReplacerRow)}
	}
	if q == nil {
		return nil
	}

	allowed := map[*ast.Ident]bool{ast.Unparen(q.rangeUse.X).(*ast.Ident): true}
	items := 0
	for _, st := range root.Body.List {
		if st == q.rangeUse {
			break
		}
		switch x := st.(type) {
		case *ast.DeclStmt:
			g, _ := x.Decl.(*ast.GenDecl)
			if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
				continue
			}
			s, _ := g.Specs[0].(*ast.ValueSpec)
			if s != nil && len(s.Names) == 1 && p.Info.Defs[s.Names[0]] == q.table {
				if q.zero != nil || s.Type == nil || len(s.Values) != 0 {
					return nil
				}
				q.zero = s
			}
		case *ast.AssignStmt:
			if len(x.Lhs) != 1 {
				continue
			}
			id, _ := ast.Unparen(x.Lhs[0]).(*ast.Ident)
			if id == nil || p.Info.Uses[id] != q.table {
				continue
			}
			if x.Tok != token.ASSIGN || q.zero == nil || len(x.Rhs) != 1 {
				return nil
			}
			a, _ := ast.Unparen(x.Rhs[0]).(*ast.CallExpr)
			if a == nil || a.Ellipsis.IsValid() || len(a.Args) < 2 || len(a.Args) > 65 {
				return nil
			}
			fun, _ := ast.Unparen(a.Fun).(*ast.Ident)
			in, _ := ast.Unparen(a.Args[0]).(*ast.Ident)
			if fun == nil || p.Info.Uses[fun] != types.Universe.Lookup("append") ||
				in == nil || p.Info.Uses[in] != q.table {
				return nil
			}
			allowed[id], allowed[in] = true, true
			for _, item := range a.Args[1:] {
				lit, _ := ast.Unparen(item).(*ast.CompositeLit)
				if lit == nil || len(lit.Elts) != 3 || !types.Identical(p.Info.TypeOf(lit), q.record) {
					return nil
				}
				for _, val := range lit.Elts {
					if _, ok := val.(*ast.KeyValueExpr); ok {
						return nil
					}
				}
				if !types.Identical(p.Info.TypeOf(lit.Elts[0]), ptr) {
					return nil
				}
				q.rows[a] = append(q.rows[a], nativeReplacerRow{lit, lit.Elts[0], [2]ast.Expr{lit.Elts[1], lit.Elts[2]}})
				items++
			}
		}
	}
	if q.zero == nil || items == 0 || items > 256 {
		return nil
	}
	for use, obj := range p.Info.Uses {
		if obj == q.table && !allowed[use] {
			return nil
		}
	}

	// Retain exactly the same per-row receiver and input. In particular,
	// WriteString must consume the loop-local Buffer that is really read
	// afterward, not any equivalent rendered output or temporary buffer.
	valid := true
	allowedReceiver := map[*ast.SelectorExpr]bool{}
	ast.Inspect(q.rangeUse.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		if _, escaped := n.(*ast.FuncLit); escaped {
			valid = false
			return false
		}
		call, _ := n.(*ast.CallExpr)
		if call == nil {
			return true
		}
		fn, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if fn == nil || !q.fieldOf(p, fn.X, q.field) {
			return true
		}
		if call.Ellipsis.IsValid() {
			valid = false
			return false
		}
		if m := nativeReplacerExactMethod(p, fn, stock, ptr, "Replace"); m != nil {
			if q.replace != nil || len(call.Args) != 1 || !q.fieldOf(p, call.Args[0], q.values[0]) ||
				!types.Identical(p.Info.TypeOf(call), types.Typ[types.String]) {
				valid = false
				return false
			}
			q.replace = call
		} else {
			w := prepareNativeReplacerBufferSite(p, q.rangeUse, call, stock, bytes)
			if q.writer != nil || w == nil || !q.fieldOf(p, w.input, q.values[0]) {
				valid = false
				return false
			}
			q.writer = w
		}
		allowedReceiver[ast.Unparen(fn.X).(*ast.SelectorExpr)] = true
		return true
	})
	if !valid || q.replace == nil || q.writer == nil {
		return nil
	}
	if !q.closedRowUses(p, root, allowedReceiver) {
		return nil
	}
	return q
}

func (q *nativeReplacerCaseTable) fieldOf(p *Package, x ast.Expr, field *types.Var) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil {
		return false
	}
	r, _ := ast.Unparen(sel.X).(*ast.Ident)
	pick := p.Info.Selections[sel]
	return r != nil && p.Info.Uses[r] == q.item && pick != nil && pick.Kind() == types.FieldVal &&
		len(pick.Index()) == 1 && pick.Obj() == field && types.Identical(pick.Recv(), q.record)
}

func (q *nativeReplacerCaseTable) closedRowUses(p *Package, root *ast.FuncDecl, recv map[*ast.SelectorExpr]bool) bool {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(root.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	for id, obj := range p.Info.Uses {
		if obj != q.item {
			continue
		}
		var x ast.Node = id
		for {
			if node, ok := parents[x].(*ast.ParenExpr); ok {
				x = node
				continue
			}
			break
		}
		sel, _ := parents[x].(*ast.SelectorExpr)
		if sel == nil || sel.X != x {
			return false
		}
		if q.fieldOf(p, sel, q.field) {
			if !recv[sel] {
				return false
			}
			continue
		}
		if !q.fieldOf(p, sel, q.values[0]) && !q.fieldOf(p, sel, q.values[1]) {
			return false
		}
		x = sel
		for {
			if node, ok := parents[x].(*ast.ParenExpr); ok {
				x = node
				continue
			}
			break
		}
		switch site := parents[x].(type) {
		case *ast.AssignStmt:
			for _, a := range site.Lhs {
				if a == x {
					return false
				}
			}
		case *ast.UnaryExpr:
			if site.Op == token.AND {
				return false
			}
		case *ast.IncDecStmt:
			return false
		case *ast.RangeStmt:
			if site.Key == x || site.Value == x {
				return false
			}
		}
	}
	return true
}
