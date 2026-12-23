package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Describe one original read-only numerical table exercising both the
// stock FMA direct call and the independently retained package variable.
// Its original comparison can observe NaN class and signed zero, not NaN
// payloads. This descriptor is never a production FMA provider.
type stockExternalOriginalFMAInputs struct {
	root       *ast.FuncDecl
	loop       *ast.RangeStmt
	table      *externalMathTable
	row        *types.Var
	callee     *types.Func
	alias      *types.Var
	aliasSpec  *ast.ValueSpec
	compare    *types.Func
	aliasFirst bool
	used       bool
	direct     *ast.CallExpr
	portable   *ast.CallExpr
	tableCalls map[*ast.CallExpr]*types.Func
}

// Keep one table owner through collection and emission. The legacy rune
// table collector accepts only literal leaves; this exact selected slot
// instead has a checked eager math initializer and a private range-only
// use in the original retained root.
func (q *stockExternalMathPlan) ownsOriginalFMATable(p *Package, v *types.Var, spec *ast.ValueSpec) bool {
	if q == nil || q.pkg != p || p == nil || p.Type == nil || p.Info == nil || q.fma == nil ||
		v == nil || spec == nil || len(spec.Names) != 1 || len(spec.Values) != 1 ||
		p.Info.Defs[spec.Names[0]] != v || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() {
		return false
	}
	f, t := q.fma, q.tables[v]
	return t != nil && f.table == t && t.variable == v && t.spec == spec && t.literal == ast.Unparen(spec.Values[0]) &&
		f.root == q.root && q.functions[f.root] && f.loop != nil && q.ranges[f.loop] == t &&
		len(q.order) == 1 && q.order[0] == t
}

func externalFMAUse(info *types.Info, expr ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	return id != nil && v != nil && info.Uses[id] == v
}

func externalFMAOuter(n ast.Node, parents map[ast.Node]ast.Node) ast.Node {
	for {
		p, ok := parents[n].(*ast.ParenExpr)
		if !ok {
			return n
		}
		n = p
	}
}

func externalFMAFields(p *Package, xs []ast.Expr, row *types.Var, st *types.Struct, start int) bool {
	for i, x := range xs {
		s, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if s == nil || !externalFMAUse(p.Info, s.X, row) {
			return false
		}
		sel := p.Info.Selections[s]
		if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 ||
			sel.Index()[0] != start+i || sel.Obj() != st.Field(start+i) ||
			!types.Identical(sel.Recv(), st) || p.Info.Uses[s.Sel] != sel.Obj() {
			return false
		}
	}
	return true
}

func stockExternalFMARowScope(p *Package, branch ast.Stmt, got, row *types.Var, st *types.Struct,
) *types.Func {
	g, _ := branch.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return nil
	}
	unary, _ := ast.Unparen(g.Cond).(*ast.UnaryExpr)
	if unary == nil || unary.Op != token.NOT {
		return nil
	}
	call, _ := ast.Unparen(unary.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!externalFMAUse(p.Info, call.Args[0], got) ||
		!externalFMAFields(p, call.Args[1:], row, st, 3) {
		return nil
	}
	report, _ := g.Body.List[0].(*ast.ExprStmt)
	if report == nil {
		return nil
	}
	print, _ := ast.Unparen(report.X).(*ast.CallExpr)
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 6 ||
		!externalFMAFields(p, print.Args[1:4], row, st, 0) ||
		!externalFMAUse(p.Info, print.Args[4], got) || !externalFMAFields(p, print.Args[5:], row, st, 3) {
		return nil
	}
	format := p.Info.Types[print.Args[0]].Value
	if format == nil || format.Kind() != constant.String {
		return nil
	}
	s := constant.StringVal(format)
	if strings.Count(s, "%") != 5 || strings.Count(s, "%g") != 5 {
		return nil // the separately proved testing call only observes numeric %g
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	f, _ := p.Info.Uses[id].(*types.Func)
	if f == nil || f.Pkg() != p.Type || !externalMathGoSignature(f,
		[]types.BasicKind{types.Float64, types.Float64}, types.Bool) {
		return nil
	}
	return f // the existing complete stock test checker owns the helper and Errorf
}

func prepareStockExternalOriginalFMAInputs(q *stockExternalMathPlan,
	vars map[*types.Var]*ast.ValueSpec,
) *stockExternalOriginalFMAInputs {
	if q == nil || q.pkg == nil || q.pkg.Info == nil || q.pkg.Type == nil || q.pkg.ForTest != "math" ||
		q.stock == nil || q.stock.Path() != "math" || q.root == nil || q.root.Body == nil || len(q.root.Body.List) != 1 {
		return nil
	}
	p, root := q.pkg, q.root
	r, _ := root.Body.List[0].(*ast.RangeStmt)
	if r == nil || r.Tok != token.DEFINE || r.Body == nil || len(r.Body.List) != 4 {
		return nil
	}
	key, _ := r.Key.(*ast.Ident)
	rowID, _ := r.Value.(*ast.Ident)
	src, _ := ast.Unparen(r.X).(*ast.Ident)
	row, _ := p.Info.Defs[rowID].(*types.Var)
	global, _ := p.Info.Uses[src].(*types.Var)
	if key == nil || key.Name != "_" || row == nil || global == nil || global.Pkg() != p.Type ||
		global.Parent() != p.Type.Scope() || global.Exported() {
		return nil
	}
	slice, _ := global.Type().(*types.Slice)
	var tableValue *ast.CompositeLit
	spec := vars[global]
	if spec != nil && len(spec.Names) == 1 && len(spec.Values) == 1 && p.Info.Defs[spec.Names[0]] == global {
		tableValue, _ = ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
	}
	if slice == nil || tableValue == nil || !types.Identical(global.Type(), p.Info.TypeOf(tableValue)) ||
		!types.Identical(row.Type(), slice.Elem()) || len(tableValue.Elts) == 0 || len(tableValue.Elts) > 2048 {
		return nil
	}
	st, _ := slice.Elem().(*types.Struct)
	if st == nil || st.NumFields() != 4 {
		return nil
	}
	for i := 0; i < st.NumFields(); i++ {
		field := st.Field(i)
		if field.Pkg() != p.Type || field.Embedded() || field.Name() == "_" || st.Tag(i) != "" ||
			!types.Identical(field.Type(), types.Typ[types.Float64]) {
			return nil
		}
	}
	local := *q
	local.mathCalls = make(map[*ast.CallExpr]*types.Func)
	for _, x := range tableValue.Elts {
		n, _ := ast.Unparen(x).(*ast.CompositeLit)
		if n == nil || !types.Identical(p.Info.TypeOf(n), st) || len(n.Elts) != st.NumFields() {
			return nil
		}
		for _, field := range n.Elts {
			if _, keyed := field.(*ast.KeyValueExpr); keyed || !local.inertInitializer(field, vars, false, 32, 0) {
				return nil
			}
		}
	}
	one, _ := r.Body.List[0].(*ast.AssignStmt)
	two, _ := r.Body.List[2].(*ast.AssignStmt)
	if one == nil || one.Tok != token.DEFINE || len(one.Lhs) != 1 || len(one.Rhs) != 1 ||
		two == nil || two.Tok != token.ASSIGN || len(two.Lhs) != 1 || len(two.Rhs) != 1 {
		return nil
	}
	id, _ := one.Lhs[0].(*ast.Ident)
	got, _ := p.Info.Defs[id].(*types.Var)
	direct, _ := ast.Unparen(one.Rhs[0]).(*ast.CallExpr)
	portable, _ := ast.Unparen(two.Rhs[0]).(*ast.CallExpr)
	if got == nil || !types.Identical(got.Type(), types.Typ[types.Float64]) ||
		!externalFMAUse(p.Info, two.Lhs[0], got) || direct == nil || portable == nil ||
		direct.Ellipsis.IsValid() || portable.Ellipsis.IsValid() ||
		len(direct.Args) != 3 || len(portable.Args) != 3 ||
		!externalFMAFields(p, direct.Args, row, st, 0) || !externalFMAFields(p, portable.Args, row, st, 0) {
		return nil
	}
	canonical := externalCanonicalMathCall(p, q.stock, direct)
	if op, ok := nativeModFMASignature(canonical); !ok || op.goName != "FMA" {
		return nil
	}
	use, _ := ast.Unparen(portable.Fun).(*ast.Ident)
	alias, _ := p.Info.Uses[use].(*types.Var)
	if alias == nil || alias.Pkg() != p.Type || alias.Parent() != p.Type.Scope() ||
		!types.Identical(alias.Type(), canonical.Type()) || !externalFMASourceValue(p, vars[alias], alias, canonical) {
		return nil
	}
	oneEq := stockExternalFMARowScope(p, r.Body.List[1], got, row, st)
	if oneEq == nil || oneEq != stockExternalFMARowScope(p, r.Body.List[3], got, row, st) {
		return nil
	}
	// Other excluded roots can call the alias, but not write, take its
	// address, or publish it as an untracked function value.
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			ref, _ := n.(*ast.Ident)
			if ref == nil {
				continue
			}
			switch p.Info.Uses[ref] {
			case alias:
				outer := externalFMAOuter(ref, parents)
				use, _ := parents[outer].(*ast.CallExpr)
				if use == nil || use.Fun != outer || len(use.Args) != 3 || use.Ellipsis.IsValid() {
					return nil
				}
			case global:
				outer := externalFMAOuter(ref, parents)
				use, _ := parents[outer].(*ast.RangeStmt)
				if use == nil || use.X != outer || use.Tok != token.DEFINE {
					return nil
				}
			}
		}
	}
	aOrder, tableOrder := -1, -1
	for i, init := range p.Info.InitOrder {
		if len(init.Lhs) != 1 {
			continue
		}
		switch init.Lhs[0] {
		case alias:
			aOrder = i
		case global:
			if init.Rhs != tableValue || tableOrder >= 0 {
				return nil
			}
			tableOrder = i
		}
	}
	if aOrder < 0 || tableOrder < 0 || aOrder == tableOrder {
		return nil
	}
	return &stockExternalOriginalFMAInputs{root: root, loop: r, row: row, callee: canonical, alias: alias,
		aliasSpec: vars[alias], compare: oneEq, aliasFirst: aOrder < tableOrder,
		table: &externalMathTable{variable: global, spec: spec, literal: tableValue, elem: st},
		direct: direct, portable: portable, tableCalls: local.mathCalls}
}

func externalFMASourceValue(p *Package, spec *ast.ValueSpec, alias *types.Var, fn *types.Func) bool {
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 1 || p.Info.Defs[spec.Names[0]] != alias {
		return false
	}
	id, _ := ast.Unparen(spec.Values[0]).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != fn {
		return false
	}
	matches := 0
	for _, init := range p.Info.InitOrder {
		for _, dst := range init.Lhs {
			if dst == alias {
				if len(init.Lhs) != 1 || init.Rhs != spec.Values[0] {
					return false
				}
				matches++
			}
		}
	}
	return matches == 1
}

// Prove the selected comparison itself, without using a test or helper
// name as eligibility. In particular, signed observations happen only
// after both inputs compare equal (so a raw NaN never enters Signbit).
func externalFMAAlike(p *Package, stock *types.Package, f *types.Func, d *ast.FuncDecl) bool {
	if f == nil || d == nil || d.Body == nil || p.Info.Defs[d.Name] != f || len(d.Body.List) != 2 {
		return false
	}
	s, _ := f.Type().(*types.Signature)
	if s == nil || s.Params().Len() != 2 {
		return false
	}
	a, b := s.Params().At(0), s.Params().At(1)
	sw, _ := d.Body.List[0].(*ast.SwitchStmt)
	if sw == nil || sw.Init != nil || sw.Tag != nil || sw.Body == nil || len(sw.Body.List) != 2 {
		return false
	}
	retExpr := func(st ast.Stmt) ast.Expr {
		ret, _ := st.(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 1 {
			return nil
		}
		return ast.Unparen(ret.Results[0])
	}
	isBool := func(st ast.Stmt, want bool) bool {
		x := retExpr(st)
		if x == nil {
			return false
		}
		v := p.Info.Types[x].Value
		return v != nil && v.Kind() == constant.Bool && constant.BoolVal(v) == want
	}
	if !isBool(d.Body.List[1], false) {
		return false
	}
	first, _ := sw.Body.List[0].(*ast.CaseClause)
	other, _ := sw.Body.List[1].(*ast.CaseClause)
	if first == nil || other == nil || len(first.List) != 1 || len(other.List) != 1 ||
		len(first.Body) != 1 || len(other.Body) != 1 {
		return false
	}
	nans, _ := ast.Unparen(first.List[0]).(*ast.BinaryExpr)
	eq, _ := ast.Unparen(other.List[0]).(*ast.BinaryExpr)
	cmp, _ := retExpr(other.Body[0]).(*ast.BinaryExpr)
	if nans == nil || nans.Op != token.LAND || eq == nil || eq.Op != token.EQL ||
		cmp == nil || cmp.Op != token.EQL || !isBool(first.Body[0], true) ||
		!externalFMAUse(p.Info, eq.X, a) || !externalFMAUse(p.Info, eq.Y, b) {
		return false
	}
	stockBool := func(x ast.Expr, name string, v *types.Var) bool {
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		target := externalCanonicalMathCall(p, stock, call)
		return target != nil && target.Name() == name &&
			externalMathGoSignature(target, []types.BasicKind{types.Float64}, types.Bool) &&
			len(call.Args) == 1 && !call.Ellipsis.IsValid() && externalFMAUse(p.Info, call.Args[0], v)
	}
	return stockBool(nans.X, "IsNaN", a) && stockBool(nans.Y, "IsNaN", b) &&
		stockBool(cmp.X, "Signbit", a) && stockBool(cmp.Y, "Signbit", b)
}
