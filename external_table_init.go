package main

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const (
	externalInitRowLimit  = 4096
	externalInitByteLimit = 1 << 20

	// Leave room for Rust debug temporaries in the default test-thread
	// stack. Count explicit record constructions, not loop iterations:
	// the emitted loop reuses its stack slots.
	externalInitInlineBudget int64 = 64 << 10
	externalFixtureIndexName       = "_g_external_fixture_index"
)

// A pure external-test fixture initialization can be represented by an
// immutable Rust value. This is not lazy execution of arbitrary Go init:
// outside the certified append loop, no code can observe the header,
// initialization order, backing array, or intermediate values.
type externalTableInit struct {
	decl  *ast.FuncDecl
	spec  *ast.ValueSpec
	seed  *ast.CompositeLit
	rows  []*ast.CompositeLit
	index *types.Var
	steps int64
}

func (c *Compiler) planExternalTableInit(p *Package, f *ast.File, fn *ast.FuncDecl) (*types.Var, *externalTableInit, string) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil, nil, "want one bounded integer range"
	}
	loop, ok := fn.Body.List[0].(*ast.RangeStmt)
	if !ok || loop.Value != nil || len(loop.Body.List) == 0 || len(loop.Body.List) > externalInitRowLimit {
		return nil, nil, "want one bounded integer range of fixture appends"
	}
	steps, ok := externalInitCount(p, loop.X)
	switch t := p.Info.TypeOf(loop.X); t {
	case types.Typ[types.Int], types.Typ[types.UntypedInt]:
	default:
		ok = false
	}
	if !ok || steps > externalInitRowLimit {
		return nil, nil, "range length must be a small constant int"
	}
	plan := &externalTableInit{decl: fn, steps: steps}
	if loop.Key != nil {
		id, ok := ast.Unparen(loop.Key).(*ast.Ident)
		if !ok || loop.Tok != token.DEFINE {
			return nil, nil, "range index must be defined in its own loop"
		}
		if id.Name != "_" {
			v, ok := p.Info.Defs[id].(*types.Var)
			if !ok || v.Type() != types.Typ[types.Int] {
				return nil, nil, "range index must be a local int"
			}
			plan.index = v
		}
	}

	var table *types.Var
	var rowType *types.Named
	var byteBound int64
	for _, s := range loop.Body.List {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return nil, nil, "loop body must only append records to its own private table"
		}
		id, ok := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		if !ok {
			return nil, nil, "fixture target must be a private package slice"
		}
		v, ok := p.Info.Uses[id].(*types.Var)
		if !ok || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() || v.Exported() {
			return nil, nil, "fixture target must be a private package slice"
		}
		if table == nil {
			table = v
			slice, ok := table.Type().(*types.Slice)
			if !ok {
				return nil, nil, "fixture target must be a private package slice"
			}
			rowType, ok = slice.Elem().(*types.Named)
			if !ok || rowType.Obj().Pkg() != p.Type || !c.checkPlainRecord(rowType, false) {
				return nil, nil, "fixture rows must be same-package plain named records"
			}
			st := rowType.Underlying().(*types.Struct)
			if st.NumFields() == 0 || st.NumFields() > 32 {
				return nil, nil, "fixture rows must have 1–32 fields"
			}
			for i := 0; i < st.NumFields(); i++ {
				if !externalInitScalar(st.Field(i).Type()) {
					return nil, nil, "fixture fields must be builtin string, bool or integer"
				}
			}
		}
		if v != table {
			return nil, nil, "one init loop may fill just one private table"
		}
		app, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !ok || app.Ellipsis.IsValid() || len(app.Args) < 2 || len(app.Args) > externalInitRowLimit+1 {
			return nil, nil, "want direct builtin append with explicit records"
		}
		builtin, ok := ast.Unparen(app.Fun).(*ast.Ident)
		if !ok || p.Info.Uses[builtin] != types.Universe.Lookup("append") || !externalInitSameVar(p, app.Args[0], table) {
			return nil, nil, "want direct builtin append of the same private table"
		}
		for _, x := range app.Args[1:] {
			row, width, ok := c.externalInitRow(p, x, rowType, plan.index, steps)
			if !ok || len(plan.rows) == externalInitRowLimit || width > externalInitByteLimit-byteBound {
				return nil, nil, "appended rows must be total, bounded scalar and byte-string literals"
			}
			plan.rows = append(plan.rows, row)
			byteBound += width
		}
	}
	if steps*int64(len(plan.rows)) > externalInitRowLimit || steps*byteBound > externalInitByteLimit {
		return nil, nil, "fixture row or string byte budget exceeded"
	}
	for _, raw := range f.Decls {
		g, ok := raw.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			v := s.(*ast.ValueSpec)
			if len(v.Names) == 1 && p.Info.Defs[v.Names[0]] == table && len(v.Values) == 1 {
				plan.spec = v
			}
		}
	}
	if plan.spec == nil {
		return nil, nil, "private table must have an explicit literal in the same test file"
	}
	plan.seed, ok = ast.Unparen(plan.spec.Values[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(p.Info.TypeOf(plan.seed), table.Type()) {
		return nil, nil, "private table must have an explicit, unkeyed row slice literal"
	}
	if steps*int64(len(plan.rows))+int64(len(plan.seed.Elts)) > externalInitRowLimit {
		return nil, nil, "fixture row budget exceeded"
	}
	byteBound *= steps
	for _, x := range plan.seed.Elts {
		_, width, ok := c.externalInitRow(p, x, rowType, nil, 0)
		if !ok || width > externalInitByteLimit-byteBound {
			return nil, nil, "initial table rows must be total, bounded scalar and byte-string literals"
		}
		byteBound += width
	}
	if !externalInitFitsInlineBudget(rowType, plan) {
		return nil, nil, "explicit fixture construction exceeds the 64 KiB native inline budget"
	}
	if diagnosis := c.proveExternalInitUses(p, table, plan); diagnosis != "" {
		return nil, nil, diagnosis
	}
	return table, plan, ""
}

// The TLS body has one push per literal in the seed and loop body.
// Even sequential pushes can leave distinct debug stack slots. Charge each
// emitted row, including its zero-filled fields, using the widest current
// Rust string layout. Also charge expression work (such as nested string
// construction or large explicit byte vectors) even when the resulting
// string is empty. The separate runtime row/byte limits still apply.
func externalInitFitsInlineBudget(t *types.Named, p *externalTableInit) bool {
	st := t.Underlying().(*types.Struct)
	var rowSize int64
	for i := 0; i < st.NumFields(); i++ {
		size, _ := fixedRecordFieldStorage(st.Field(i).Type())
		if size == 0 {
			return false
		}
		// All admitted scalar alignments are at most eight bytes.
		rowSize += (size + 7) / 8 * 8
	}
	remaining := externalInitInlineBudget
	charge := func(row ast.Expr) bool {
		remaining -= rowSize
		ast.Inspect(row, func(n ast.Node) bool {
			if _, ok := n.(ast.Expr); ok {
				remaining -= 24 // widest emitted scalar temporary (Str)
			}
			return remaining >= 0
		})
		return remaining >= 0
	}
	for _, row := range p.seed.Elts {
		if !charge(row) {
			return false
		}
	}
	for _, row := range p.rows {
		if !charge(row) {
			return false
		}
	}
	return true
}

func externalInitCount(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	return n, ok && n >= 0
}

func externalInitScalar(t types.Type) bool {
	b, ok := t.(*types.Basic)
	if !ok {
		return false
	}
	switch b.Kind() {
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.String, types.Bool:
		return true
	}
	return false
}

func externalInitSameVar(p *Package, x ast.Expr, v *types.Var) bool {
	i, ok := ast.Unparen(x).(*ast.Ident)
	return ok && v != nil && p.Info.Uses[i] == v
}

func (c *Compiler) externalInitRow(p *Package, x ast.Expr, t *types.Named, index *types.Var, steps int64) (*ast.CompositeLit, int64, bool) {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || !types.Identical(p.Info.TypeOf(lit), t) {
		return nil, 0, false
	}
	record := t.Underlying().(*types.Struct)
	var total int64
	for i, a := range lit.Elts {
		var f *types.Var
		if pair, ok := a.(*ast.KeyValueExpr); ok {
			id, ok := pair.Key.(*ast.Ident)
			if !ok {
				return nil, 0, false
			}
			f, _ = p.Info.Uses[id].(*types.Var)
			a = pair.Value
		} else if i < record.NumFields() {
			f = record.Field(i)
		}
		if f == nil {
			return nil, 0, false
		}
		if f.Type() == types.Typ[types.String] {
			width, ok := c.externalInitString(p, a, index, steps, 0)
			if !ok || width > externalInitByteLimit-total {
				return nil, 0, false
			}
			total += width
		} else if q := p.Info.Types[a].Value; q == nil || q.Kind() != constant.Int && q.Kind() != constant.Bool {
			if f.Type() != types.Typ[types.Int] || !externalInitSameVar(p, a, index) {
				return nil, 0, false
			}
		}
	}
	return lit, total, true
}

func (c *Compiler) externalInitRepeat(p *Package, a *ast.CallExpr) bool {
	s, ok := ast.Unparen(a.Fun).(*ast.SelectorExpr)
	if !ok || p.Info.Selections[s] != nil || len(a.Args) != 2 || a.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "strings" || c.pkgs["strings"] != nil {
		return false
	}
	f, ok := p.Info.Uses[s.Sel].(*types.Func)
	return ok && f.Pkg() == pkg.Imported() && f == pkg.Imported().Scope().Lookup("Repeat")
}

func (c *Compiler) externalInitString(p *Package, x ast.Expr, index *types.Var, steps int64, depth int) (int64, bool) {
	if depth > 32 {
		return 0, false
	}
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		n := int64(len(constant.StringVal(v)))
		return n, n <= externalInitByteLimit
	}
	switch a := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		if a.Op != token.ADD || p.Info.TypeOf(a) != types.Typ[types.String] {
			return 0, false
		}
		l, lok := c.externalInitString(p, a.X, index, steps, depth+1)
		r, rok := c.externalInitString(p, a.Y, index, steps, depth+1)
		return l + r, lok && rok && l+r <= externalInitByteLimit
	case *ast.CallExpr:
		if c.externalInitRepeat(p, a) {
			v := p.Info.Types[a.Args[0]].Value
			if v == nil || v.Kind() != constant.String {
				return 0, false
			}
			count, ok := externalInitCount(p, a.Args[1])
			if externalInitSameVar(p, a.Args[1], index) {
				count, ok = max(0, steps-1), true
			}
			n := int64(len(constant.StringVal(v)))
			if !ok || n > externalInitByteLimit || n != 0 && count > externalInitByteLimit/n {
				return 0, false
			}
			return n * count, true
		}
		if len(a.Args) != 1 || a.Ellipsis.IsValid() || !p.Info.Types[a.Fun].IsType() || p.Info.TypeOf(a) != types.Typ[types.String] {
			return 0, false
		}
		b, ok := ast.Unparen(a.Args[0]).(*ast.CompositeLit)
		if !ok || !goBytes(p.Info.TypeOf(b)) || len(b.Elts) > externalInitByteLimit {
			return 0, false
		}
		for _, element := range b.Elts {
			v := p.Info.Types[element].Value
			if v == nil || v.Kind() != constant.Int {
				return 0, false
			}
		}
		return int64(len(b.Elts)), true
	}
	return 0, false
}

// Go executes every initializer even in unit-examples mode. With nonconstant
// package calls there can be a helper reading the pre-init slice, even if
// all textual table references are in normal functions. Do not admit such
// global calls. Other init bodies must pass their own proof; they cannot
// reach this table. Normal functions can only range or ask for its length.
func (c *Compiler) proveExternalInitUses(p *Package, table *types.Var, plan *externalTableInit) string {
	for _, f := range p.Files {
		for _, d := range f.Decls {
			if d == plan.decl {
				continue
			}
			ordinary := false
			if fn, ok := d.(*ast.FuncDecl); ok {
				ordinary = fn.Recv != nil || fn.Name.Name != "init"
			}
			global := false
			if decl, ok := d.(*ast.GenDecl); ok {
				global = decl.Tok == token.VAR
			}
			reads := map[*ast.Ident]bool{}
			addRead := func(x ast.Expr) {
				if id, ok := ast.Unparen(x).(*ast.Ident); ok && p.Info.Uses[id] == table {
					reads[id] = true
				}
			}
			var diagnosis string
			ast.Inspect(d, func(n ast.Node) bool {
				if diagnosis != "" {
					return false
				}
				switch v := n.(type) {
				case *ast.RangeStmt:
					if ordinary {
						addRead(v.X)
					}
				case *ast.CallExpr:
					if ordinary && len(v.Args) == 1 && !v.Ellipsis.IsValid() {
						if fun, ok := ast.Unparen(v.Fun).(*ast.Ident); ok && p.Info.Uses[fun] == types.Universe.Lookup("len") {
							addRead(v.Args[0])
						}
					}
					if global && p.Info.Types[v].Value == nil && !p.Info.Types[v.Fun].IsType() {
						if _, ok := c.externalInitString(p, v, nil, 0, 0); !ok {
							diagnosis = "unproved package initializer call could observe the pre-init fixture"
						}
					}
				case *ast.Ident:
					if p.Info.Uses[v] == table && !reads[v] {
						diagnosis = "private init table may only be ranged or read by builtin len after init"
					}
				}
				return diagnosis == ""
			})
			if diagnosis != "" {
				return diagnosis
			}
		}
	}
	return ""
}

func (e Emitter) externalTableDecl(v *types.Var, p *externalTableInit) (string, string, bool) {
	typ := e.valueType(v.Type(), p.spec)
	rowType := v.Type().(*types.Slice).Elem()
	symbol := "_g_external_fixture_" + name(v.Name())
	var out strings.Builder
	fmt.Fprintf(&out, "std::thread_local! { pub(crate) static %s: %s = {\n", symbol, typ)
	fmt.Fprintf(&out, "let mut _g_fixture_rows = Vec::with_capacity(%d);\n", int64(len(p.seed.Elts))+p.steps*int64(len(p.rows)))
	for _, row := range p.seed.Elts {
		fmt.Fprintf(&out, "_g_fixture_rows.push(%s);\n", e.eval(row, rowType))
	}
	// The ordinary g_<identifier> pattern would bind a same-file
	// thread-local global instead of declaring a loop variable in Rust.
	// Override only this typed Go binding, and only inside the row body.
	body := e
	body.externalFixtureIndex = p.index
	fmt.Fprintf(&out, "for %s in 0i64..%di64 {\n", externalFixtureIndexName, p.steps)
	for _, row := range p.rows {
		fmt.Fprintf(&out, "_g_fixture_rows.push(%s);\n", body.eval(row, rowType))
	}
	fmt.Fprintf(&out, "}\n<%s>::literal(_g_fixture_rows)\n}; }\n", typ)
	return out.String(), symbol + " as " + name(v.Name()), true
}
