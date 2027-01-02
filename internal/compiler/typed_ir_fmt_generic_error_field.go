package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
)

// The sole additional dynamic family is the actual predeclared error field
// of the same selected generic value receiver. Constructors either omit
// the field (true nil), or initialize it from exactly the checked immutable
// error formal, whose only admitted callers sample canonical errors.New.
func typedIRFmtGenericConstructorErrorFormal(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction, s *typedIRFmtGenericRecordSource) (int, bool) {
	if f == nil || f.Decl == nil || f.Body == nil || s.errorOrdinal < 0 || len(f.Body.List) != 1 {
		return 0, false
	}
	pkg := p.SourcePackage(f.Package)
	if pkg == nil || pkg.Info == nil {
		return 0, false
	}
	origin, ok := pkg.Info.Defs[f.Decl.Name].(*types.Func)
	if !ok {
		return 0, false
	}
	sig, ok := origin.Type().(*types.Signature)
	if !ok {
		return 0, false
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return 0, false
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if !ok {
		return 0, false
	}
	t := pkg.Info.TypeOf(lit)
	if t == nil {
		return 0, false
	}
	record, ok := t.Underlying().(*types.Struct)
	if !ok || s.errorOrdinal >= record.NumFields() {
		return 0, false
	}
	target := record.Field(s.errorOrdinal)
	result := -1
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return 0, false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return 0, false
		}
		if pkg.Info.Uses[key] != target {
			continue
		}
		if result >= 0 {
			return 0, false
		}
		id, ok := ast.Unparen(kv.Value).(*ast.Ident)
		if !ok {
			return 0, false
		}
		formal, ok := pkg.Info.Uses[id].(*types.Var)
		if !ok {
			return 0, false
		}
		for j := 0; j < sig.Params().Len(); j++ {
			if sig.Params().At(j) == formal {
				result = j
			}
		}
		if result < 0 {
			return 0, false
		}
		concrete, e := q.familyBindings.Graph.ActualType(f.Instance, formal.Type())
		if e != nil || !typedIRFmtGenericError(concrete) {
			return 0, false
		}
	}
	return result, true
}
func typedIRFmtGenericRecordErrorInput(p *IRProgram, q *typedIRInterfacePlanner, entry *IRFunction, pkg *Package, arg ast.Expr, v IRValueID, rows []IRInstr, producers map[IRValueID]int, uses map[IRValueID][]int, pi int, final bool) bool {
	source, ok := ast.Unparen(arg).(*ast.CallExpr)
	if !ok || len(source.Args) != 1 || source.Ellipsis.IsValid() || pi < 0 || pi >= len(rows) || len(uses[v]) != 1 || !typedIRFmtGenericError(pkg.Info.TypeOf(source)) {
		return false
	}
	fn := typedIRFmtTotalDirectObject(pkg, source)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "errors" || fn.Pkg().Scope().Lookup("New") != fn || fn.Origin() != fn {
		return false
	}
	imported, e := q.actualStockPackage("errors")
	if e != nil || imported != fn.Pkg() {
		return false
	}
	i := rows[pi]
	if i.Op != IRCall || !reflect.DeepEqual(i.Results, []IRValueID{v}) || len(i.Inputs) != 1 || i.Span != p.SpanNode(source) || i.Callee != 0 || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || !p.Symbols[i.Symbol].External || p.Symbols[i.Symbol].Object != fn || i.Instance == 0 {
		return false
	}
	b := q.familyBindings
	ref, ok := b.Graph.Resolve(entry.Instance, source.Fun)
	if !ok || ref.Kind != typedIRDirectFunction || ref.Instance != i.Instance || ref.Origin != fn || b.functions[i.Instance] != i.Symbol {
		return false
	}
	plan, e := q.standardInterfaceCall(i.Symbol)
	if e != nil || plan == nil || plan.kind != typedIRStdErrorNew || plan.errorMethod == 0 {
		return false
	}
	if final && (!q.ownsStandardImport(pkg.Type, imported) || q.stock == nil || q.stock.checkExternalInstance(i) != nil) {
		return false
	}
	lit, ok := ast.Unparen(source.Args[0]).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	text := pkg.Info.Types[lit].Value
	if text == nil || text.Kind() != constant.String {
		return false
	}
	x := i.Inputs[0]
	j, ok := producers[x]
	if !ok || j >= pi || len(uses[x]) != 1 {
		return false
	}
	sample := rows[j]
	return sample.Op == IRConst && sample.Span == p.SpanNode(lit) && sample.Constant != nil && sample.Constant.Kind() == constant.String && constant.StringVal(sample.Constant) == constant.StringVal(text) && len(sample.Places) == 0 && len(sample.Inputs) == 0 && reflect.DeepEqual(sample.Results, []IRValueID{x})
}

// Exact physical error-field use of the nominated method, independently
// rejoined in the final full-body proof. This provisional check cannot
// authorize other interface fields or any escaping/error callback.
func typedIRFmtGenericRecordErrorSite(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction, s *typedIRFmtGenericRecordSource, i IRInstr, v IRValueID) bool {
	if p == nil || q == nil || f == nil || s == nil || s.errorOrdinal < 0 || f.Decl != s.decl || f.Body != s.decl.Body || p.SourcePackage(f.Package) != s.pkg || p.Function(f.Symbol) != f || f.Receiver == 0 || int(f.Receiver) >= len(p.Symbols) || f.Instance == 0 || q.familyBindings == nil || q.familyBindings.Graph == nil {
		return false
	}
	b := q.familyBindings
	inst := b.Graph.Instance(f.Instance)
	if inst == nil || inst.Origin != s.origin || inst.Decl != s.decl || !typedIRSameArgs(inst.Args, s.args) || inst.Signature == nil || inst.Signature.Recv() == nil || !types.Identical(inst.Signature.Recv().Type(), s.named) || b.locals[f.Instance][s.recv] != f.Receiver {
		return false
	}
	var call *ast.CallExpr
	var field *ast.SelectorExpr
	for _, ret := range s.returns {
		c, x, _, ok := s.returnShape(ret)
		if !ok {
			return false
		}
		if x != nil {
			ord, _, ok := s.field(x)
			if !ok {
				return false
			}
			if ord == s.errorOrdinal {
				if call != nil {
					return false
				}
				call, field = c, x
			}
		}
	}
	if call == nil || field == nil || i.Op != IRLoad || i.Span != p.SpanNode(field) || !reflect.DeepEqual(i.Results, []IRValueID{v}) || len(i.Inputs) != 0 || len(i.Places) != 1 {
		return false
	}
	typ := func(id IRTypeID) types.Type {
		if id == 0 || int(id) >= len(p.Types) {
			return nil
		}
		return p.Types[id].Go
	}
	id := i.Places[0]
	if id == 0 || int(id) >= len(f.Places) || v == 0 || int(v) >= len(f.Values) || !typedIRFmtGenericError(typ(f.Values[v].Type)) {
		return false
	}
	pl := f.Places[id]
	if pl.Kind != IRPlaceField || pl.ID != id || pl.Span != i.Span || !typedIRFmtGenericError(typ(pl.Type)) || len(pl.Field) != 1 || pl.Field[0] != s.errorOrdinal || pl.Parent == 0 || int(pl.Parent) >= len(f.Places) || pl.Symbol != 0 || pl.Base != 0 || pl.Index != 0 {
		return false
	}
	parent := f.Places[pl.Parent]
	if parent.Kind != IRPlaceSymbol || parent.Symbol != f.Receiver || parent.Span != p.SpanNode(ast.Unparen(field.X)) || !types.Identical(typ(parent.Type), s.named) || parent.Parent != 0 || parent.Base != 0 || parent.Index != 0 || len(parent.Field) != 0 {
		return false
	}
	count := 0
	for _, block := range f.Blocks {
		for j, op := range block.Instrs {
			if !reflect.DeepEqual(op, i) {
				continue
			}
			if j != 1 || len(block.Instrs) != 5 {
				return false
			}
			box, pack, direct := block.Instrs[2], block.Instrs[3], block.Instrs[4]
			span := p.SpanNode(call)
			fn := typedIRFmtTotalDirectObject(s.pkg, call)
			if box.Op != IRBox || box.Span != span || !reflect.DeepEqual(box.Inputs, []IRValueID{v}) || len(box.Results) != 1 || pack.Op != IRComposite || pack.Span != span || !reflect.DeepEqual(pack.Inputs, box.Results) || len(pack.Results) != 1 || pack.Index != 1 || !reflect.DeepEqual(pack.CompositeKeys, [][]int{{0}}) ||
				direct.Op != IRCall || direct.Span != span || len(direct.Inputs) != 2 || direct.Inputs[1] != pack.Results[0] || direct.Symbol == 0 || int(direct.Symbol) >= len(p.Symbols) || p.Symbols[direct.Symbol].Object != fn || direct.Callee != 0 || direct.Ellipsis {
				return false
			}
			validValue := func(v IRValueID, t types.Type) bool {
				return v != 0 && int(v) < len(f.Values) && f.Values[v].ID == v && types.Identical(typ(f.Values[v].Type), t)
			}
			anyType := types.Universe.Lookup("any").Type()
			if !validValue(box.Results[0], anyType) || !validValue(pack.Results[0], types.NewSlice(anyType)) {
				return false
			}
			ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
			if !ok || ref.Kind != typedIRDirectFunction || ref.Origin != fn || ref.Instance != direct.Instance || b.functions[direct.Instance] != direct.Symbol {
				return false
			}
			format := block.Instrs[0]
			lit, ok := ast.Unparen(call.Args[0]).(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING || format.Op != IRConst || format.Span != p.SpanNode(lit) || len(format.Results) != 1 || direct.Inputs[0] != format.Results[0] || !validValue(format.Results[0], types.Typ[types.String]) || format.Constant == nil || format.Constant.Kind() != constant.String {
				return false
			}
			value := s.pkg.Info.Types[lit].Value
			if value == nil || value.Kind() != constant.String || constant.StringVal(format.Constant) != constant.StringVal(value) {
				return false
			}
			count++
		}
	}
	return count == 1
}

func (d *typedIRFmtDomain) genericRecordErrorField(v IRValueID, i IRInstr) (bool, error) {
	if d == nil || d.q == nil || d.fn == nil || d.q.program == nil {
		return false, nil
	}
	q, p, f := d.q, d.q.program, d.fn
	for _, c := range q.fmtRecoveryCandidates {
		if !c.genericRecord || !c.total || c.decl != f.Decl {
			continue
		}
		source := typedIRFmtGenericRecordNomination(p, c.dynamic, c.method)
		if source == nil || source.errorOrdinal < 0 || f.Receiver == 0 || int(f.Receiver) >= len(p.Symbols) {
			continue
		}
		typ := p.Symbols[f.Receiver].Type
		if typ == 0 || int(typ) >= len(p.Types) || !types.Identical(p.Types[typ].Go, source.named) {
			continue
		}
		if d.plan == nil || d.plan.kind != typedIRStdSprintf || d.spec == nil || d.spec.verb != 'v' || d.spec.flags != 0 || d.spec.width != -1 || d.spec.precision != -1 ||
			!typedIRFmtGenericRecordErrorSite(p, q, f, source, i, v) || !typedIRFmtGenericRecordCallersPhase(p, q, source, false) {
			return true, fmt.Errorf("unproved exact generic record canonical error field provenance")
		}
		return true, d.nativeErrorFmt()
	}
	return false, nil
}
