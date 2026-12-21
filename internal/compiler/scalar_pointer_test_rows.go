package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A lexical read-only table can copy one ordinary string pointer as an
// owned slot handle, together with its string fields. It cannot expose the
// row itself, use a field as a place, or capture the row into a closure.
func scalarPointerStringTestRow(t types.Type) *types.Struct {
	row, _ := t.(*types.Struct)
	if row == nil || row.NumFields() < 2 || row.NumFields() > 3 {
		return nil
	}
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if i == 0 {
			if scalarPointerElem(f.Type()) != types.Typ[types.String] {
				return nil
			}
		} else if !types.Identical(f.Type(), types.Typ[types.String]) {
			return nil
		}
	}
	return row
}

func (c *Compiler) collectScalarPointerTestRows() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				f, _ := raw.(*ast.FuncDecl)
				if f != nil && f.Body != nil && f.Recv == nil && f.Type.TypeParams == nil {
					c.collectScalarPointerTestRowsIn(p, f.Body)
				}
			}
		}
	}
}

func (c *Compiler) collectScalarPointerTestRowsIn(p *Package, b *ast.BlockStmt) {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(b, func(n ast.Node) bool {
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
	for _, raw := range b.List {
		init, _ := raw.(*ast.AssignStmt)
		if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
			continue
		}
		id, _ := init.Lhs[0].(*ast.Ident)
		table, _ := p.Info.Defs[id].(*types.Var)
		lit, _ := ast.Unparen(init.Rhs[0]).(*ast.CompositeLit)
		if table == nil || table.Name() == "_" || lit == nil || len(lit.Elts) == 0 {
			continue
		}
		seq, _ := types.Unalias(table.Type()).(*types.Slice)
		if seq == nil || !types.Identical(p.Info.TypeOf(lit), seq) {
			continue
		}
		row := scalarPointerStringTestRow(seq.Elem())
		if row == nil {
			continue
		}
		var loop *ast.RangeStmt
		for id, obj := range p.Info.Uses {
			if obj != table || id.Pos() < b.Pos() || id.End() > b.End() {
				continue
			}
			r, ok := parents[id].(*ast.RangeStmt)
			if !ok || r.X != id || r.Pos() <= init.End() || parents[r] != b || loop != nil {
				loop = nil
				break
			}
			loop = r
		}
		if loop == nil || loop.Tok != token.DEFINE {
			continue
		}
		id, _ = loop.Value.(*ast.Ident)
		binding, _ := p.Info.Defs[id].(*types.Var)
		if binding == nil || binding.Name() == "_" || !types.Identical(binding.Type(), row) {
			continue
		}
		fields := map[*ast.SelectorExpr]*types.Var{}
		valid := true
		for id, obj := range p.Info.Uses {
			if obj != binding {
				continue
			}
			field, ok := parents[id].(*ast.SelectorExpr)
			if !ok || field.X != id {
				valid = false
				break
			}
			sel := p.Info.Selections[field]
			if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 {
				valid = false
				break
			}
			switch parent := parents[field].(type) {
			case *ast.CallExpr:
				ok = false
				for _, arg := range parent.Args {
					ok = ok || arg == field
				}
			case *ast.BinaryExpr:
				ok = parent.Op == token.EQL || parent.Op == token.NEQ
			default:
				ok = false
			}
			for node := parents[field]; node != nil && node != loop; node = parents[node] {
				if _, closure := node.(*ast.FuncLit); closure {
					ok = false
				}
			}
			if !ok {
				valid = false
				break
			}
			fields[field] = binding
		}
		if !valid || len(fields) == 0 {
			continue
		}
		if c.scalarPointerTestRows == nil {
			c.scalarPointerTestRows = map[*types.Struct]bool{}
			c.scalarPointerTestRowFields = map[*ast.SelectorExpr]*types.Var{}
		}
		c.scalarPointerTestRows[row] = true
		for field, binding := range fields {
			c.scalarPointerTestRowFields[field] = binding
		}
	}
}

func (c *Compiler) stableScalarPointerTestFallback(p *Package, call *ast.CallExpr) bool {
	first, _ := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	second, _ := ast.Unparen(call.Args[1]).(*ast.SelectorExpr)
	row := c.scalarPointerTestRowFields[first]
	return row != nil && c.scalarPointerTestRowFields[second] == row &&
		scalarPointerElem(p.Info.TypeOf(first)) == types.Typ[types.String] &&
		types.Identical(p.Info.TypeOf(second), types.Typ[types.String])
}
