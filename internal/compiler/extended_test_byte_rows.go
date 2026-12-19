package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// This plan is limited to a dense private byte-table literal (length equals
// capacity), with at least one new constant record, and a fresh header used
// only as the operand of fresh-row ranges. The Go append therefore grows its
// outer backing. Its new capacity is not observable; each nested byte
// header still shares exactly the same read-only contents as the Go copy.
func (e Emitter) extendedTestByteRows(file *ast.File, source ast.Expr, table *types.Var,
	parents map[ast.Node]ast.Node) ([]*ast.RangeStmt, bool) {
	info := e.p.Info
	row := byteTestTableType(table.Type())
	call, ok := parents[source].(*ast.CallExpr)
	if !ok || row == nil || !strings.HasSuffix(e.c.fs.File(file.Pos()).Name(), "_test.go") ||
		len(call.Args) < 2 || len(call.Args) > 17 || call.Args[0] != source || call.Ellipsis.IsValid() ||
		!types.Identical(table.Type(), info.TypeOf(call)) {
		return nil, false
	}
	fn, ok := call.Fun.(*ast.Ident)
	if !ok || info.Uses[fn] != types.Universe.Lookup("append") {
		return nil, false
	}
	for _, arg := range call.Args[1:] {
		// The existing literal validator already recognizes recursive
		// constant byte fixtures; check the one actual row here rather
		// than admitting arbitrary nested expression evaluation.
		lit, ok := ast.Unparen(arg).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(lit), table.Type().Underlying().(*types.Slice).Elem()) ||
			len(lit.Elts) != row.NumFields() {
			return nil, false
		}
		for i, x := range lit.Elts {
			if goBytes(row.Field(i).Type()) {
				if e.nilLiteral(x) {
					continue
				}
				b, ok := ast.Unparen(x).(*ast.CompositeLit)
				if !ok || !goBytes(info.TypeOf(b)) {
					return nil, false
				}
				for _, x := range b.Elts {
					if _, keyed := x.(*ast.KeyValueExpr); keyed {
						return nil, false
					}
					if v := info.Types[x].Value; v == nil || v.Kind() != constant.Int {
						return nil, false
					}
				}
			} else if _, keyed := x.(*ast.KeyValueExpr); keyed ||
				info.Types[x].Value == nil && !e.constantTestString(x) {
				return nil, false
			}
		}
	}
	rhs := outerRuneRowExpr(call, parents)
	a, ok := parents[rhs].(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Rhs[0] != rhs {
		return nil, false
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, false
	}
	binding, ok := info.Defs[id].(*types.Var)
	if !ok || !types.Identical(binding.Type(), table.Type()) {
		return nil, false
	}
	owner := func(n ast.Node) *ast.FuncDecl {
		for p := parents[n]; p != nil; p = parents[p] {
			if d, ok := p.(*ast.FuncDecl); ok {
				return d
			}
			if _, closure := p.(*ast.FuncLit); closure {
				return nil
			}
		}
		return nil
	}
	f := owner(a)
	if f == nil {
		return nil, false
	}
	var ranges []*ast.RangeStmt
	safe := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !safe {
			return false
		}
		id, ok := n.(*ast.Ident)
		if !ok || info.Uses[id] != binding {
			return true
		}
		operand := outerRuneRowExpr(id, parents)
		r, ok := parents[operand].(*ast.RangeStmt)
		if !ok || r.X != operand || r.Tok != token.DEFINE || owner(r) != f {
			safe = false
			return false
		}
		ranges = append(ranges, r)
		return true
	})
	if !safe || len(ranges) == 0 {
		return nil, false
	}
	if e.c.testByteTableAppends == nil {
		e.c.testByteTableAppends = map[*ast.CallExpr]*types.Var{}
	}
	e.c.testByteTableAppends[call] = table
	return ranges, true
}

func (e Emitter) appendExtendedTestRows(n *ast.CallExpr, table *types.Var) string {
	if !e.test {
		e.reject(n, "extended byte fixture is limited to original test ranges")
	}
	e.c.usesSlice = true
	var b strings.Builder
	b.WriteString("{ let mut _g_rows = (")
	b.WriteString(e.globalRead(table))
	b.WriteString(").to_vec(); ")
	for _, x := range n.Args[1:] {
		b.WriteString("_g_rows.push(")
		b.WriteString(e.eval(x, table.Type().Underlying().(*types.Slice).Elem()))
		b.WriteString("); ")
	}
	b.WriteString("crate::go_slice::Slice::literal(_g_rows) }")
	return b.String()
}

// This exact Go conversion snapshots bytes into immutable string storage.
// Do not admit a user function with an identical name or signature.
func (e Emitter) readonlyExtendedByteSnapshot(x ast.Expr, parent ast.Node) bool {
	n, ok := parent.(*ast.CallExpr)
	info := e.p.Info
	return ok && len(n.Args) == 1 && n.Args[0] == x && info.Types[n.Fun].IsType() &&
		goBytes(info.TypeOf(x)) && types.Identical(info.TypeOf(n), types.Typ[types.String])
}
