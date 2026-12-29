package compiler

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

	foldedEmpty map[ast.Expr]bool
	fixed       *externalFixedTableInit
}

func (c *Compiler) planExternalTableInit(p *Package, f *ast.File, fn *ast.FuncDecl) (*types.Var, *externalTableInit, string) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		if table, plan, reason := c.planExternalFixedTableInit(p, f, fn); plan != nil || reason != "" {
			return table, plan, reason
		}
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
			row, work, ok := c.externalInitRow(p, x, rowType, plan.index, steps, plan)
			next, fits := externalInitBudgetSum(externalInitByteLimit, byteBound, work)
			if !ok || len(plan.rows) == externalInitRowLimit || !fits {
				return nil, nil, "appended rows must be total, bounded scalar and byte-string literals"
			}
			plan.rows = append(plan.rows, row)
			byteBound = next
		}
	}
	loopRows, rowsFit := externalInitBudgetProduct(externalInitRowLimit, steps, int64(len(plan.rows)))
	loopBytes, bytesFit := externalInitBudgetProduct(externalInitByteLimit, steps, byteBound)
	if !rowsFit || !bytesFit {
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
	if _, fits := externalInitBudgetSum(externalInitRowLimit, loopRows, int64(len(plan.seed.Elts))); !fits {
		return nil, nil, "fixture row budget exceeded"
	}
	byteBound = loopBytes
	for _, x := range plan.seed.Elts {
		_, work, ok := c.externalInitRow(p, x, rowType, nil, 0, plan)
		next, fits := externalInitBudgetSum(externalInitByteLimit, byteBound, work)
		if !ok || !fits {
			return nil, nil, "initial table rows must be total, bounded scalar and byte-string literals"
		}
		byteBound = next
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
		if size <= 0 || size > 24 {
			return false
		}
		// All admitted scalar alignments are at most eight bytes, and
		// the planner has already bounded the row to 32 fields.
		rowSize += (size + 7) / 8 * 8
	}
	remaining := externalInitInlineBudget
	charge := func(row ast.Expr) bool {
		if remaining < rowSize {
			return false
		}
		remaining -= rowSize
		fits := true
		ast.Inspect(row, func(n ast.Node) bool {
			if !fits {
				return false
			}
			if _, ok := n.(ast.Expr); ok {
				const temporary = 24 // widest emitted scalar temporary (Str)
				if remaining < temporary {
					fits = false
					return false
				}
				remaining -= temporary
			}
			return true
		})
		return fits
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

func externalInitBudgetSum(limit int64, charges ...int64) (int64, bool) {
	var result int64
	for _, charge := range charges {
		if charge < 0 || charge > limit-result {
			return 0, false
		}
		result += charge
	}
	return result, true
}

func externalInitBudgetProduct(limit, count, each int64) (int64, bool) {
	if count < 0 || each < 0 || count != 0 && each > limit/count {
		return 0, false
	}
	return count * each, true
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

func (c *Compiler) externalInitRow(p *Package, x ast.Expr, t *types.Named, index *types.Var, steps int64, plan *externalTableInit) (*ast.CompositeLit, int64, bool) {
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
			bound, ok := c.externalInitString(p, a, index, steps, 0, plan)
			next, fits := externalInitBudgetSum(externalInitByteLimit, total, bound.work)
			if !ok || !fits {
				return nil, 0, false
			}
			total = next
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

func (p *externalTableInit) noteFoldedEmpty(x ast.Expr) {
	if p == nil {
		return
	}
	if p.foldedEmpty == nil {
		p.foldedEmpty = map[ast.Expr]bool{}
	}
	p.foldedEmpty[x] = true
}

// Keep the final byte length separate from the upper bound on how many
// payload bytes the generated program constructs and copies per evaluation.
type externalInitStringBound struct {
	length int64
	work   int64
}

// Prove totality and bound string construction bytes per evaluation. With no
// plan this is only the original totality check for other package globals.
func (c *Compiler) externalInitString(p *Package, x ast.Expr, index *types.Var, steps int64, depth int, plan *externalTableInit) (externalInitStringBound, bool) {
	var zero externalInitStringBound
	if depth > 32 {
		return zero, false
	}
	if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.String {
		n := int64(len(constant.StringVal(v)))
		return externalInitStringBound{n, n}, n <= externalInitByteLimit
	}
	switch a := ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		if a.Op != token.ADD || p.Info.TypeOf(a) != types.Typ[types.String] {
			return zero, false
		}
		l, lok := c.externalInitString(p, a.X, index, steps, depth+1, plan)
		r, rok := c.externalInitString(p, a.Y, index, steps, depth+1, plan)
		n, fits := externalInitBudgetSum(externalInitByteLimit, l.length, r.length)
		if !lok || !rok || !fits {
			return zero, false
		}
		if n == 0 {
			plan.noteFoldedEmpty(a)
			return zero, true
		}
		if plan == nil {
			return externalInitStringBound{n, n}, true
		}
		// Both Str::add implementations copy the right bytes absent
		// a shortcut. Conservatively also charge the left payload
		// twice (Rc detachment and moving a grown Vec). This counts
		// payload work, not allocator capacity or metadata.
		work, fits := externalInitBudgetSum(externalInitByteLimit, l.work, r.work, r.length, l.length, l.length)
		return externalInitStringBound{n, work}, fits
	case *ast.CallExpr:
		if c.externalInitRepeat(p, a) {
			v := p.Info.Types[a.Args[0]].Value
			if v == nil || v.Kind() != constant.String {
				return zero, false
			}
			count, ok := externalInitCount(p, a.Args[1])
			if externalInitSameVar(p, a.Args[1], index) {
				count, ok = max(0, steps-1), true
			}
			input := int64(len(constant.StringVal(v)))
			n, fits := externalInitBudgetProduct(externalInitByteLimit, count, input)
			if !ok || input > externalInitByteLimit || !fits {
				return zero, false
			}
			// Both operands have now been proved total: a typed
			// constant string and a nonnegative constant or the
			// exact bounded loop variable. Only this fixture AST
			// may skip constructing an input that Repeat discards.
			if n == 0 {
				plan.noteFoldedEmpty(a)
				return zero, true
			}
			if plan == nil || count == 1 {
				return externalInitStringBound{n, n}, true
			}
			work, fits := externalInitBudgetSum(externalInitByteLimit, n, input)
			return externalInitStringBound{n, work}, fits
		}
		if len(a.Args) != 1 || a.Ellipsis.IsValid() || !p.Info.Types[a.Fun].IsType() || p.Info.TypeOf(a) != types.Typ[types.String] {
			return zero, false
		}
		b, ok := ast.Unparen(a.Args[0]).(*ast.CompositeLit)
		if !ok || !goBytes(p.Info.TypeOf(b)) || len(b.Elts) > externalInitByteLimit {
			return zero, false
		}
		for _, element := range b.Elts {
			if _, keyed := element.(*ast.KeyValueExpr); keyed {
				return zero, false
			}
			v := p.Info.Types[element].Value
			if v == nil || v.Kind() != constant.Int {
				return zero, false
			}
		}
		n := int64(len(b.Elts))
		if plan == nil {
			return externalInitStringBound{n, n}, true
		}
		// The byte-slice literal populates a vector; Str::new then
		// takes its own immutable byte snapshot.
		work, fits := externalInitBudgetSum(externalInitByteLimit, n, n)
		return externalInitStringBound{n, work}, fits
	}
	return zero, false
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
			if ordinary && plan.fixed != nil {
				var ancestors []ast.Node
				ast.Inspect(d, func(n ast.Node) bool {
					if n == nil {
						ancestors = ancestors[:len(ancestors)-1]
						return true
					}
					if s, ok := n.(*ast.SelectorExpr); ok {
						if ix := externalFixedTableScalarRead(p, table, s); ix != nil && externalFixedFieldValue(s, ancestors) {
							addRead(ix.X)
							plan.fixed.reads[ix] = s
						}
					}
					ancestors = append(ancestors, n)
					return true
				})
			}
			var diagnosis string
			ast.Inspect(d, func(n ast.Node) bool {
				if diagnosis != "" {
					return false
				}
				switch v := n.(type) {
				case *ast.RangeStmt:
					if ordinary && plan.fixed == nil {
						addRead(v.X)
					}
				case *ast.CallExpr:
					if ordinary && len(v.Args) == 1 && !v.Ellipsis.IsValid() {
						if fun, ok := ast.Unparen(v.Fun).(*ast.Ident); ok && p.Info.Uses[fun] == types.Universe.Lookup("len") {
							addRead(v.Args[0])
						}
					}
					if global && p.Info.Types[v].Value == nil && !p.Info.Types[v.Fun].IsType() {
						if _, ok := c.externalInitString(p, v, nil, 0, 0, nil); !ok {
							diagnosis = "unproved package initializer call could observe the pre-init fixture"
						}
					}
				case *ast.Ident:
					if p.Info.Uses[v] == table && !reads[v] {
						diagnosis = "private init table may only be ranged or read by builtin len after init"
						if plan.fixed != nil {
							diagnosis = "private fixed table permits only builtin len and indexed scalar field reads after init"
						}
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
	if p.fixed != nil {
		return e.externalFixedTableDecl(v, p)
	}
	typ := e.valueType(v.Type(), p.spec)
	rowType := v.Type().(*types.Slice).Elem()
	symbol := "_g_external_fixture_" + name(v.Name())
	var out strings.Builder
	fmt.Fprintf(&out, "std::thread_local! { pub(crate) static %s: %s = {\n", symbol, typ)
	fmt.Fprintf(&out, "let mut _g_fixture_rows = Vec::with_capacity(%d);\n", int64(len(p.seed.Elts))+p.steps*int64(len(p.rows)))
	rows := e
	rows.externalFixtureEmpty = p.foldedEmpty
	for _, row := range p.seed.Elts {
		fmt.Fprintf(&out, "_g_fixture_rows.push(%s);\n", rows.eval(row, rowType))
	}
	if p.steps > 0 {
		// The ordinary g_<identifier> pattern would bind a same-file
		// thread-local global instead of declaring a loop variable in Rust.
		// Override only this typed Go binding, and only inside the row body.
		body := rows
		body.externalFixtureIndex = p.index
		fmt.Fprintf(&out, "for %s in 0i64..%di64 {\n", externalFixtureIndexName, p.steps)
		for _, row := range p.rows {
			fmt.Fprintf(&out, "_g_fixture_rows.push(%s);\n", body.eval(row, rowType))
		}
		out.WriteString("}\n")
	}
	fmt.Fprintf(&out, "<%s>::literal(_g_fixture_rows)\n}; }\n", typ)
	return out.String(), symbol + " as " + name(v.Name()), true
}
