package main

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

func testRuneMatrix(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.NewSlice(types.Typ[types.Int32])))
}

// Read-only test fixtures may contain an anonymous flat row of
// exact scalar values including binary64. Thread-local Rust storage is
// observationally sound only for the same checked read/range subset
// as other table fixtures. Keep reference-bearing types out.
func floatScalarTestTable(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	row, ok := types.Unalias(s.Elem()).(*types.Struct)
	if !ok {
		return nil
	}
	floats := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if types.Identical(f.Type(), types.Typ[types.Float64]) {
			floats = true
		} else if testPrintScalar(f.Type()) == nil {
			return nil
		}
	}
	if !floats {
		return nil
	}
	return row
}

func runeTableType(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	row, ok := types.Unalias(s.Elem()).(*types.Struct)
	if !ok {
		return nil
	}
	matrix := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if testRuneMatrix(f.Type()) {
			matrix = true
			continue
		}
		scalar, ok := types.Unalias(f.Type()).(*types.Basic)
		if !ok || scalar.Kind() == types.Uintptr || scalar.Info()&(types.IsString|types.IsInteger|types.IsBoolean) == 0 {
			return nil
		}
	}
	if !matrix {
		return nil
	}
	return row
}

// A nested string table can use a named row (as regular scalar test
// tables do), but its string-slice fields may never escape mutable aliases.
func stringTableType(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	r, ok := s.Elem().Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	nested := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			return nil
		}
		if testStringSlice(f.Type()) {
			nested = true
		} else if testPrintScalar(f.Type()) == nil {
			return nil
		}
	}
	if !nested {
		return nil
	}
	return r
}

// Static string slices of constant text (raw literals commonly drop their
// opening newline). A proof of both integer bounds avoids lazy panicking
// initializers in the emitted thread-local table.
func (e Emitter) constantTestString(x ast.Expr) bool {
	info := e.p.Info
	if v := info.Types[x].Value; v != nil {
		return v.Kind() == constant.String
	}
	s, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok || s.Slice3 {
		return false
	}
	v := info.Types[s.X].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	size := int64(len(constant.StringVal(v)))
	bound := func(x ast.Expr, def int64) (int64, bool) {
		if x == nil {
			return def, true
		}
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(v)
	}
	lo, lok := bound(s.Low, 0)
	hi, hik := bound(s.High, size)
	return lok && hik && lo >= 0 && lo <= hi && hi <= size
}

func (e Emitter) constantRuneRows(s *ast.ValueSpec, row *types.Struct) bool {
	if len(s.Values) != 1 {
		return false
	}
	l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok {
		return false
	}
	info := e.p.Info
	for _, item := range l.Elts {
		rec, ok := ast.Unparen(item).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(rec).Underlying(), row) {
			return false
		}
		for _, elt := range rec.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			if info.Types[elt].Value != nil || e.constantTestString(elt) {
				continue
			}
			mat, ok := ast.Unparen(elt).(*ast.CompositeLit)
			if ok && testStringSlice(info.TypeOf(mat)) {
				for _, item := range mat.Elts {
					v := item
					if kv, ok := item.(*ast.KeyValueExpr); ok {
						v = kv.Value
					}
					if !e.constantTestString(v) {
						return false
					}
				}
				continue
			}
			if !ok || !testRuneMatrix(info.TypeOf(mat)) {
				return false
			}
			for _, item := range mat.Elts {
				sl, ok := ast.Unparen(item).(*ast.CompositeLit)
				if !ok || !testRuneSlice(info.TypeOf(sl)) {
					return false
				}
				for _, r := range sl.Elts {
					if info.Types[r].Value == nil {
						return false
					}
				}
			}
		}
	}
	return true
}

// These tables are per-thread in emitted Rust. Permit only fresh
// iteration-local row copies and typed readonly uses of their nested slices:
// no alias can escape or mutate the table. This is not general global slices.
func (c *Compiler) collectTestRuneRows() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 {
						continue
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok {
						continue
					}
					row, label := runeTableType(v.Type()), "nested rune"
					if row == nil {
						row, label = stringTableType(v.Type()), "nested string"
					}
					if row == nil {
						row, label = floatScalarTestTable(v.Type()), "flat binary64"
					}
					if row == nil {
						continue
					}
					if ast.IsExported(v.Name()) || !e.constantRuneRows(s, row) {
						c.bad(s.Pos(), "test-rune-table", label+" table requires one private constant-literal test binding")
					}
					if c.testRuneTables == nil {
						c.testRuneTables = map[*types.Var]bool{}
					}
					c.testRuneTables[v] = true
					if label == "flat binary64" {
						c.floatTestRows = true
					}
				}
			}
		}
	}
	if len(c.testRuneTables) == 0 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			e.verifyTestRuneRowUses(file)
		}
	}
}
func outerRuneRowExpr(x ast.Expr, parents map[ast.Node]ast.Node) ast.Expr {
	for {
		p, ok := parents[x].(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = p
	}
}
func (e Emitter) verifyTestRuneRowUses(file *ast.File) {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	rows := map[*types.Var]bool{}
	info := e.p.Info
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !e.c.testRuneTables[v] {
			return true
		}
		expression := outerRuneRowExpr(id, parents)
		r, ok := parents[expression].(*ast.RangeStmt)
		if !ok || r.X != expression || r.Tok != token.DEFINE {
			e.c.bad(id.Pos(), "test-rune-table", "nested rune table may only be ranged with fresh local variables")
		}
		if r.Value != nil {
			dst, ok := r.Value.(*ast.Ident)
			if !ok {
				e.c.bad(r.Value.Pos(), "test-rune-table", "nested rune table needs a fresh row name")
			}
			if dst.Name != "_" {
				row, ok := info.Defs[dst].(*types.Var)
				if !ok {
					e.c.bad(dst.Pos(), "test-rune-table", "nested rune table needs a fresh row variable")
				}
				rows[row] = true
			}
		}
		return true
	})
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !rows[v] {
			return true
		}
		x := outerRuneRowExpr(id, parents)
		sel, ok := parents[x].(*ast.SelectorExpr)
		if !ok || sel.X != x || info.Selections[sel] == nil || info.Selections[sel].Kind() != types.FieldVal {
			e.c.bad(id.Pos(), "test-rune-table", "nested rune test rows must not escape as values")
		}
		x = outerRuneRowExpr(sel, parents)
		for {
			ix, ok := parents[x].(*ast.IndexExpr)
			if !ok || ix.X != x {
				break
			}
			x = outerRuneRowExpr(ix, parents)
		}
		if e.runeRowRead(x, parents[x]) {
			return true
		}
		if testStringSlice(e.p.Info.TypeOf(x)) {
			e.c.bad(x.Pos(), "test-rune-table", "nested string test row permits only value reads, len/cap, and range of string fields")
		}
		e.c.bad(x.Pos(), "test-rune-table", "nested rune test row permits only value reads, len/cap, and direct test diagnostics")
		return false
	})
}
func (e Emitter) runeRowRead(x ast.Expr, parent ast.Node) bool {
	t := e.p.Info.TypeOf(x)
	switch n := parent.(type) {
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == x {
				return false
			}
		}
	case *ast.IncDecStmt:
		if n.X == x {
			return false
		}
	case *ast.RangeStmt:
		if n.Key == x || n.Value == x {
			return false
		}
		if n.X == x && testStringSlice(t) {
			return true // each ranged element is a copied immutable string
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return false
		}
	}
	if _, ok := types.Unalias(t).(*types.Basic); ok {
		return true
	}
	call, ok := parent.(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return false
	}
	info := e.p.Info
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if fn, ok := info.Uses[id].(*types.Builtin); ok && (fn.Name() == "len" || fn.Name() == "cap") {
			return len(call.Args) == 1 && call.Args[0] == x
		}
	}
	if !testRuneSlice(t) {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || e.c.pkgs["testing"] != nil {
		return false
	}
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" ||
		(m.Obj().Name() != "Errorf" && m.Obj().Name() != "Fatalf") {
		return false
	}
	pt, ok := types.Unalias(m.Recv()).(*types.Pointer)
	if !ok {
		return false
	}
	st, ok := types.Unalias(pt.Elem()).(*types.Named)
	if !ok || st.Obj().Pkg() == nil || st.Obj().Pkg().Path() != "testing" || st.Obj().Name() != "T" {
		return false
	}
	for i, a := range call.Args {
		if i > 0 && a == x {
			return true
		}
	}
	return false
}
