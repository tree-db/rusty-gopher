package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type closedRecordFieldRead struct {
	table *types.Var
	index int64
}

type closedRecordFieldTable struct {
	table   *types.Var
	rows    *types.Slice
	length  int64
	allowed map[*ast.Ident]bool
	reads   map[*ast.SelectorExpr]closedRecordFieldRead
	opaque  bool
}

type closedRecordFieldTableKey struct {
	pkg, name string
}

func closedRecordFieldKey(v *types.Var) closedRecordFieldTableKey {
	return closedRecordFieldTableKey{v.Pkg().Path(), v.Name()}
}

func closedRecordFieldLocal(p *Package, x ast.Expr) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() {
		return nil, nil
	}
	return id, v
}

func closedRecordFieldInteger(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func (t *closedRecordFieldTable) index(p *Package, x ast.Expr) (int64, *ast.Ident, bool) {
	if i, ok := closedRecordFieldInteger(p, x); ok {
		return i, nil, i >= 0 && i < t.length
	}
	sub, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if sub == nil || sub.Op != token.SUB {
		return 0, nil, false
	}
	call, _ := ast.Unparen(sub.X).(*ast.CallExpr)
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return 0, nil, false
	}
	fn, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if p.Info.Uses[fn] != types.Universe.Lookup("len") {
		return 0, nil, false
	}
	use, v := closedRecordFieldLocal(p, call.Args[0])
	k, ok := closedRecordFieldInteger(p, sub.Y)
	if v != t.table || !ok || k < 1 || k > t.length {
		return 0, nil, false
	}
	return t.length - k, use, true
}

// Return only a scalar projection (optionally +/- a constant). In particular
// the same selector in a write, an address, a dynamic call, or a row/header
// value is not evidence of a read.
func closedRecordFieldResult(p *Package, stmt *ast.ReturnStmt) *ast.SelectorExpr {
	if len(stmt.Results) != 1 {
		return nil
	}
	x := ast.Unparen(stmt.Results[0])
	if b, ok := x.(*ast.BinaryExpr); ok {
		if b.Op != token.ADD && b.Op != token.SUB {
			return nil
		}
		switch {
		case p.Info.Types[b.Y].Value != nil:
			x = ast.Unparen(b.X)
		case p.Info.Types[b.X].Value != nil:
			x = ast.Unparen(b.Y)
		default:
			return nil
		}
	}
	field, _ := x.(*ast.SelectorExpr)
	return field
}

func markClosedRecordFieldRead(p *Package, stmt *ast.ReturnStmt, tables map[*types.Var]*closedRecordFieldTable) {
	field := closedRecordFieldResult(p, stmt)
	if field == nil {
		return
	}
	sel := p.Info.Selections[field]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
		return
	}
	if size, _ := fixedRecordFieldStorage(sel.Type()); size == 0 {
		return
	}
	ix, _ := ast.Unparen(field.X).(*ast.IndexExpr)
	if ix == nil {
		return
	}
	use, v := closedRecordFieldLocal(p, ix.X)
	t := tables[v]
	if t == nil || !types.Identical(p.Info.TypeOf(ix), t.rows.Elem()) || !types.Identical(sel.Recv(), t.rows.Elem()) {
		return
	}
	row, lenUse, ok := t.index(p, ix.Index)
	if !ok {
		return
	}
	t.allowed[use] = true
	if lenUse != nil {
		t.allowed[lenUse] = true
	}
	t.reads[field] = closedRecordFieldRead{table: v, index: row}
}

// A direct read is safe only for the selected, completely checked Go graph.
// Keep the existing literal ABI admission, but not its optional row-address
// capability. A second checked package identity for the same exported symbol
// is deliberately an opaque use, even if its source looks read-only.
func (c *Compiler) collectClosedRecordFieldReads() {
	c.closedRecordFieldTables, c.closedRecordFieldReads = nil, nil
	tables := map[*types.Var]*closedRecordFieldTable{}
	keys := map[closedRecordFieldTableKey][]*closedRecordFieldTable{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				g, ok := raw.(*ast.GenDecl)
				if !ok || g.Tok != token.VAR {
					continue
				}
				for _, raw := range g.Specs {
					s := raw.(*ast.ValueSpec)
					if !e.staticRecordCollectionDecl(s) {
						continue
					}
					v := p.Info.Defs[s.Names[0]].(*types.Var)
					sl, ok := v.Type().(*types.Slice)
					if !ok || c.liveRecordTables[v] {
						continue
					}
					lit, _ := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
					if lit == nil || len(lit.Elts) == 0 || !types.Identical(p.Info.TypeOf(lit), sl) ||
						!fixedRecordTableFitsStack(types.NewArray(sl.Elem(), int64(len(lit.Elts)))) {
						continue
					}
					dense := true
					for _, elem := range lit.Elts {
						if _, keyed := elem.(*ast.KeyValueExpr); keyed || !e.literalRecordRow(elem) ||
							!types.Identical(p.Info.TypeOf(elem), sl.Elem()) {
							dense = false
							break
						}
					}
					if !dense {
						continue
					}
					t := &closedRecordFieldTable{
						table: v, rows: sl, length: int64(len(lit.Elts)),
						allowed: map[*ast.Ident]bool{}, reads: map[*ast.SelectorExpr]closedRecordFieldRead{},
					}
					tables[v] = t
					k := closedRecordFieldKey(v)
					keys[k] = append(keys[k], t)
				}
			}
		}
	}
	if len(tables) == 0 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.ReturnStmt:
					markClosedRecordFieldRead(p, n, tables)
				case *ast.RangeStmt:
					// The existing flat-table range copies each scalar row;
					// no header or element address is made available to Go.
					if id, v := closedRecordFieldLocal(p, n.X); n.Tok == token.DEFINE && tables[v] != nil {
						tables[v].allowed[id] = true
					}
				case *ast.Ident:
					v, _ := p.Info.Uses[n].(*types.Var)
					if v == nil || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
						break
					}
					for _, t := range keys[closedRecordFieldKey(v)] {
						if v != t.table || p.Type != t.table.Pkg() || !t.allowed[n] {
							t.opaque = true
						}
					}
				}
				return true
			})
		}
	}
	for v, t := range tables {
		if t.opaque || len(t.reads) == 0 {
			continue
		}
		if c.closedRecordFieldTables == nil {
			c.closedRecordFieldTables = map[*types.Var]bool{}
			c.closedRecordFieldReads = map[*ast.SelectorExpr]closedRecordFieldRead{}
		}
		c.closedRecordFieldTables[v] = true
		for field, read := range t.reads {
			c.closedRecordFieldReads[field] = read
		}
	}
}

func (e Emitter) emitClosedRecordFieldRead(field *ast.SelectorExpr) string {
	read, ok := e.c.closedRecordFieldReads[field]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%s.with(|_g_table| _g_table.get(%dusize).%s)",
		e.object(read.table, read.table.Name()), read.index, name(field.Sel.Name))
}
