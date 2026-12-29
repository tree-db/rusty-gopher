package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A fixed table has a single constant seed and a counted loop over all
// remaining rows. Within a row, only private integer computations and
// initializing each of that row's fields are permitted.
type externalFixedTableInit struct {
	alias  *types.Alias
	record *types.Struct
	values []uint64
	reads  map[*ast.IndexExpr]*ast.SelectorExpr
}

func externalFixedTableTarget(p *Package, expr ast.Expr) (*ast.IndexExpr, *types.Var) {
	index, _ := ast.Unparen(expr).(*ast.IndexExpr)
	if index == nil {
		return nil, nil
	}
	id, _ := ast.Unparen(index.X).(*ast.Ident)
	v, _ := p.Info.Uses[id].(*types.Var)
	return index, v
}

func externalFixedTableDecls(p *Package, f *ast.File, table *types.Var, alias *types.Alias) *ast.ValueSpec {
	var spec *ast.ValueSpec
	var typeSeen bool
	for _, decl := range f.Decls {
		g, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, d := range g.Specs {
			switch d := d.(type) {
			case *ast.TypeSpec:
				if p.Info.Defs[d.Name] == alias.Obj() {
					_, typeSeen = d.Type.(*ast.StructType)
				}
			case *ast.ValueSpec:
				if len(d.Names) == 1 && p.Info.Defs[d.Names[0]] == table && len(d.Values) == 0 {
					spec = d
				}
			}
		}
	}
	if !typeSeen {
		return nil
	}
	return spec
}

func externalFixedTableLoop(p *Package, loop *ast.ForStmt, table *types.Var) *types.Var {
	if loop.Cond == nil {
		return nil
	}
	init, _ := loop.Init.(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil
	}
	start, ok := externalInitCount(p, init.Rhs[0])
	id, _ := init.Lhs[0].(*ast.Ident)
	index, _ := p.Info.Defs[id].(*types.Var)
	post, _ := loop.Post.(*ast.IncDecStmt)
	if !ok || start != 1 || index == nil || index.Type() != types.Typ[types.Int] ||
		post == nil || post.Tok != token.INC || !externalInitSameVar(p, post.X, index) {
		return nil
	}
	cond, _ := ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.LSS || !externalInitSameVar(p, cond.X, index) {
		return nil
	}
	bound, _ := ast.Unparen(cond.Y).(*ast.CallExpr)
	if bound == nil || len(bound.Args) != 1 || !externalInitSameVar(p, bound.Args[0], table) {
		return nil
	}
	lenName, _ := ast.Unparen(bound.Fun).(*ast.Ident)
	if p.Info.Uses[lenName] != types.Universe.Lookup("len") {
		return nil
	}
	return index
}

func externalFixedTableFields(row *types.Struct, seed *ast.CompositeLit, p *Package) ([]uint64, string) {
	if row.NumFields() == 0 || row.NumFields() > 32 {
		return nil, "fixed table rows must have 1–32 integer fields"
	}
	values := make([]uint64, row.NumFields())
	if len(seed.Elts) != len(values) {
		return nil, "fixed table seed must initialize every field"
	}
	var seen uint32
	for i, expr := range seed.Elts {
		field := row.Field(i)
		if pair, ok := expr.(*ast.KeyValueExpr); ok {
			id, _ := pair.Key.(*ast.Ident)
			binding, _ := p.Info.Uses[id].(*types.Var)
			i = externalFixedTableField(row, binding)
			if i < 0 {
				return nil, "fixed table seed field is outside the record"
			}
			field, expr = binding, pair.Value
		}
		kind, ok := externalFixedIntType(field.Type())
		if _, builtin := field.Type().(*types.Basic); !ok || !builtin || field.Embedded() || field.Name() == "_" {
			return nil, "fixed table requires explicit builtin integer fields"
		}
		value, ok := kind.constant(p.Info.Types[expr].Value)
		bit := uint32(1) << i
		if !ok || seen&bit != 0 {
			return nil, "fixed table seed requires one constant integer per field"
		}
		seen |= bit
		values[i] = value
	}
	return values, ""
}

func externalFixedTableField(row *types.Struct, field *types.Var) int {
	for i := 0; i < row.NumFields(); i++ {
		if row.Field(i) == field {
			return i
		}
	}
	return -1
}

func (c *Compiler) planExternalFixedTableInit(p *Package, f *ast.File, fn *ast.FuncDecl) (*types.Var, *externalTableInit, string) {
	// Keep the original append diagnostics for shapes without a fixed-array
	// seed. In particular, two unrelated statements are still unsupported.
	if fn.Body == nil || len(fn.Body.List) != 2 {
		return nil, nil, ""
	}
	seed, _ := fn.Body.List[0].(*ast.AssignStmt)
	if seed == nil || seed.Tok != token.ASSIGN || len(seed.Lhs) != 1 || len(seed.Rhs) != 1 {
		return nil, nil, ""
	}
	at, table := externalFixedTableTarget(p, seed.Lhs[0])
	if table == nil || table.Pkg() != p.Type || table.Parent() != p.Type.Scope() || table.Exported() {
		return nil, nil, ""
	}
	array, _ := table.Type().(*types.Array)
	if array == nil {
		return nil, nil, ""
	}
	if array.Len() < 1 || array.Len() > externalInitRowLimit {
		return nil, nil, "fixed table row budget exceeded"
	}
	alias, _ := array.Elem().(*types.Alias)
	if alias == nil || alias.Obj().Pkg() != p.Type || alias.Obj().Parent() != p.Type.Scope() ||
		alias.Obj().Exported() || alias.TypeParams().Len() != 0 {
		return nil, nil, "fixed table needs a private alias to an anonymous record"
	}
	row, _ := alias.Rhs().(*types.Struct)
	spec := externalFixedTableDecls(p, f, table, alias)
	if row == nil || spec == nil {
		return nil, nil, "fixed table needs a zero declaration and a direct record alias in the same file"
	}
	declType, _ := ast.Unparen(spec.Type).(*ast.ArrayType)
	literal, _ := ast.Unparen(seed.Rhs[0]).(*ast.CompositeLit)
	start, constantIndex := externalInitCount(p, at.Index)
	if declType == nil || literal == nil || !constantIndex || start != 0 {
		return nil, nil, "fixed table needs a record seed at index zero"
	}
	arrayAlias, _ := ast.Unparen(declType.Elt).(*ast.Ident)
	seedAlias, _ := ast.Unparen(literal.Type).(*ast.Ident)
	if p.Info.Uses[arrayAlias] != alias.Obj() || p.Info.Uses[seedAlias] != alias.Obj() {
		return nil, nil, "fixed table declaration and seed must name the same private alias"
	}
	first, reason := externalFixedTableFields(row, literal, p)
	if reason != "" {
		return nil, nil, reason
	}
	if !fixedRecordTableFitsStack(array) {
		return nil, nil, "fixed table exceeds the 64 KiB native inline budget"
	}
	if !externalFixedTableFitsSource(array, row, table.Name(), alias.Obj().Name()) {
		return nil, nil, "fixed table emitted byte budget exceeded"
	}
	loop, _ := fn.Body.List[1].(*ast.ForStmt)
	if loop == nil {
		return nil, nil, "fixed table needs one counted integer loop"
	}
	index := externalFixedTableLoop(p, loop, table)
	if index == nil {
		return nil, nil, "fixed table loop must count from one to builtin len with its own int index"
	}

	fixed := &externalFixedTableInit{alias: alias, record: row, reads: map[*ast.IndexExpr]*ast.SelectorExpr{}}
	plan := &externalTableInit{decl: fn, spec: spec, fixed: fixed}
	if reason := c.proveExternalInitUses(p, table, plan); reason != "" {
		return nil, nil, reason
	}
	// The private alias is consumed only as this table's row type. Any
	// additional use would need a separate representation proof.
	for id, obj := range p.Info.Uses {
		if obj == alias.Obj() && id != arrayAlias && id != seedAlias {
			return nil, nil, "fixed table record alias has another use"
		}
	}
	values, failure := evaluateExternalFixedTable(p, table, index, loop.Body, first, row, int(array.Len()))
	if failure != "" {
		return nil, nil, failure
	}
	fixed.values = values
	return table, plan, ""
}

func externalFixedTableFitsSource(array *types.Array, row *types.Struct, tableName, aliasName string) bool {
	// Conservative upper bounds for the exact record and array emitter,
	// including repeated row type and field names, scalar literals and syntax.
	aliasBytes := int64(len(name(aliasName)))
	header := int64(256+len(name(tableName))) + 4*aliasBytes
	rowBytes := 16 + aliasBytes
	for i := 0; i < row.NumFields(); i++ {
		fieldBytes := int64(len(name(row.Field(i).Name())))
		header += 32 + fieldBytes
		rowBytes += 32 + fieldBytes
	}
	allRows, fits := externalInitBudgetProduct(externalInitByteLimit, array.Len(), rowBytes)
	_, totalFits := externalInitBudgetSum(externalInitByteLimit, header, allRows)
	return fits && totalFits
}

func externalFixedTableScalarRead(p *Package, table *types.Var, s *ast.SelectorExpr) *ast.IndexExpr {
	index, binding := externalFixedTableTarget(p, s.X)
	field := p.Info.Selections[s]
	if binding != table || field == nil || field.Kind() != types.FieldVal || field.Indirect() || len(field.Index()) != 1 {
		return nil
	}
	return index
}

func externalFixedFieldValue(s *ast.SelectorExpr, ancestors []ast.Node) bool {
	var expr ast.Expr = s
	for i := len(ancestors) - 1; i >= 0; i-- {
		switch n := ancestors[i].(type) {
		case *ast.ParenExpr:
			expr = n
			continue
		case *ast.UnaryExpr:
			return n.Op != token.AND
		case *ast.IncDecStmt:
			return false
		case *ast.RangeStmt:
			return n.Key != expr && n.Value != expr
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if lhs == expr {
					return false
				}
			}
		}
		return true
	}
	return false
}

func (e Emitter) externalFixedAliasDecl(a *ast.TypeSpec) string {
	obj := e.p.Info.Defs[a.Name]
	for _, plan := range e.p.externalTables {
		if f := plan.fixed; f != nil && f.alias.Obj() == obj {
			var decl strings.Builder
			fmt.Fprintf(&decl, "#[allow(non_camel_case_types)]\npub struct %s {\n", name(a.Name.Name))
			for i := 0; i < f.record.NumFields(); i++ {
				field := f.record.Field(i)
				fmt.Fprintf(&decl, "pub(crate) %s: %s,\n", name(field.Name()), e.basic(field.Type(), a))
			}
			decl.WriteString("}\n")
			return decl.String()
		}
	}
	return ""
}

func (e Emitter) externalFixedTableDecl(v *types.Var, p *externalTableInit) (string, string, bool) {
	fixed := p.fixed
	typ := name(fixed.alias.Obj().Name())
	symbol := "_g_external_fixed_" + name(v.Name())
	n := fixed.record.NumFields()
	var out strings.Builder
	fmt.Fprintf(&out, "pub(crate) static %s: [%s; %d] = [\n", symbol, typ, len(fixed.values)/n)
	for row := 0; row < len(fixed.values); row += n {
		fmt.Fprintf(&out, "%s {", typ)
		for i := 0; i < n; i++ {
			field := fixed.record.Field(i)
			kind, _ := externalFixedIntType(field.Type())
			fmt.Fprintf(&out, " %s: ", name(field.Name()))
			if kind.signed {
				fmt.Fprint(&out, int64(fixed.values[row+i]))
			} else {
				fmt.Fprint(&out, fixed.values[row+i])
			}
			fmt.Fprintf(&out, "%s,", e.basic(field.Type(), p.spec))
		}
		out.WriteString(" },\n")
	}
	out.WriteString("];\n")
	return out.String(), symbol + " as " + name(v.Name()), true
}

func (e Emitter) admittedExternalFixedTableIndex(index *ast.IndexExpr) bool {
	if len(e.p.externalTables) == 0 {
		return false
	}
	plan := e.p.externalTables[e.globalVar(index.X)]
	return plan != nil && plan.fixed != nil && plan.fixed.reads[index] != nil
}

func (e Emitter) emitExternalFixedTableRead(s *ast.SelectorExpr) string {
	if len(e.p.externalTables) == 0 {
		return ""
	}
	index, _ := ast.Unparen(s.X).(*ast.IndexExpr)
	if index == nil {
		return ""
	}
	v := e.globalVar(index.X)
	plan := e.p.externalTables[v]
	if plan == nil || plan.fixed == nil || plan.fixed.reads[index] != s {
		return ""
	}
	return "{ let _g_fixed_index = usize::try_from(" + e.eval(index.Index, nil) + ").expect(\"array index out of range\"); " +
		e.object(v, v.Name()) + ".get(_g_fixed_index).expect(\"array index out of range\")." + name(s.Sel.Name) + " }"
}
