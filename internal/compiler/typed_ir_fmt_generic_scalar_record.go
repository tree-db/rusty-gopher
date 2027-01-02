package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
)

// This nomination is deliberately separate from panic recovery. It accepts
// only concrete generic value records whose fields cannot themselves invoke
// a formatter by default. The separate exact canonical error-field proof
// owns the single optional predeclared error field. No other interface field,
// pointer, promoted or arbitrary callback.
type typedIRFmtGenericRecordSource struct {
	pkg          *Package
	decl         *ast.FuncDecl
	origin       *types.Func
	recv         *types.Var
	named        *types.Named
	fields       *types.Struct
	args         []types.Type
	sub          *typedIRSubstitution
	branch       *ast.IfStmt
	cond         *ast.SelectorExpr
	returns      [2]*ast.ReturnStmt
	errorOrdinal int // -1 for the measured scalar-only route
}

func typedIRFmtGenericError(t types.Type) bool {
	return t != nil && types.Identical(t, types.Universe.Lookup("error").Type())
}

func typedIRFmtGenericScalar(t types.Type) bool {
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Info()&types.IsUntyped == 0 && (b.Info()&(types.IsBoolean|types.IsInteger|types.IsString)) != 0
}
func typedIRFmtGenericRecordNomination(p *IRProgram, d *typedIRDynamicType, m *typedIRMethodBinding) *typedIRFmtGenericRecordSource {
	if p == nil || d == nil || m == nil || m.Method == nil || m.Selection == nil || m.Method.Origin() == m.Method ||
		m.Selection.Obj() != m.Method || m.Selection.Indirect() || len(m.Index) != 1 || len(m.Selection.Index()) != 1 ||
		!types.Identical(m.Receiver, d.Go) || !types.Identical(m.Selection.Recv(), d.Go) {
		return nil
	}
	named, ok := types.Unalias(d.Go).(*types.Named)
	if !ok || named.TypeArgs().Len() == 0 || named.TypeArgs().Len() > 4 || named.TypeArgs().Len() != named.TypeParams().Len() {
		return nil
	}
	fields, ok := named.Underlying().(*types.Struct)
	if !ok || fields.NumFields() < 1 || fields.NumFields() > 8 {
		return nil
	}
	errorOrdinal := -1
	for j := 0; j < fields.NumFields(); j++ {
		v := fields.Field(j)
		if v.Embedded() || v.Name() == "_" {
			return nil
		}
		if typedIRFmtGenericError(v.Type()) {
			if errorOrdinal != -1 {
				return nil
			}
			errorOrdinal = j
		} else if !typedIRFmtGenericScalar(v.Type()) {
			return nil
		}
	}
	origin := m.Method.Origin()
	if origin.Pkg() == nil {
		return nil
	}
	osig, ok := origin.Type().(*types.Signature)
	sig, ok2 := m.Method.Type().(*types.Signature)
	if !ok || !ok2 || osig.Recv() == nil || sig.Recv() == nil || osig.RecvTypeParams().Len() != named.TypeArgs().Len() ||
		osig.TypeParams().Len() != 0 || sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) || !types.Identical(sig.Recv().Type(), named) {
		return nil
	}
	on, ok := types.Unalias(osig.Recv().Type()).(*types.Named)
	if !ok || on.Origin() != named.Origin() {
		return nil
	}
	id := p.packageIDs[origin.Pkg()]
	if id == 0 || int(id) >= len(p.Packages) {
		return nil
	}
	pkg := p.SourcePackage(id)
	if pkg == nil || pkg.Type != origin.Pkg() || pkg.Info == nil {
		return nil
	}
	var decl *ast.FuncDecl
	for _, file := range pkg.Files {
		for _, n := range file.Decls {
			if f, ok := n.(*ast.FuncDecl); ok && pkg.Info.Defs[f.Name] == origin {
				if decl != nil {
					return nil
				}
				decl = f
			}
		}
	}
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 2 {
		return nil
	}
	args := typedIRCopyTypeArgs(named.TypeArgs())
	mapping := map[*types.TypeParam]types.Type{}
	errorArgs := 0
	for j, a := range args {
		if typedIRFmtGenericError(a) {
			errorArgs++
		} else if !typedIRFmtGenericScalar(a) {
			return nil
		}
		mapping[osig.RecvTypeParams().At(j)] = a
	}
	if errorArgs > 1 || errorOrdinal < 0 && errorArgs != 0 {
		return nil
	}
	sub := newTypedIRSubstitution(types.NewContext(), mapping)
	recv, e := sub.Type(osig.Recv().Type())
	if e != nil || !types.Identical(recv, named) {
		return nil
	}
	s := &typedIRFmtGenericRecordSource{pkg: pkg, decl: decl, origin: origin, recv: osig.Recv(), named: named, fields: fields, args: args, sub: sub, errorOrdinal: errorOrdinal}
	branch, ok := decl.Body.List[0].(*ast.IfStmt)
	if !ok || branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 {
		return nil
	}
	cond, ok := ast.Unparen(branch.Cond).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	_, typ, ok := s.field(cond)
	if !ok || !types.Identical(typ, types.Typ[types.Bool]) {
		return nil
	}
	a, ok := branch.Body.List[0].(*ast.ReturnStmt)
	z, ok2 := decl.Body.List[1].(*ast.ReturnStmt)
	if !ok || !ok2 {
		return nil
	}
	s.branch, s.cond, s.returns = branch, cond, [2]*ast.ReturnStmt{a, z}
	errorReturns := 0
	for _, ret := range s.returns {
		_, field, _, ok := s.returnShape(ret)
		if !ok {
			return nil
		}
		if field != nil {
			ord, _, ok := s.field(field)
			if !ok {
				return nil
			}
			if ord == errorOrdinal {
				errorReturns++
			}
		}
	}
	if errorOrdinal >= 0 && errorReturns != 1 {
		return nil
	}
	return s
}
func (s *typedIRFmtGenericRecordSource) field(x *ast.SelectorExpr) (int, types.Type, bool) {
	bad := func() (int, types.Type, bool) { return 0, nil, false }
	id, ok := ast.Unparen(x.X).(*ast.Ident)
	if !ok || s.pkg.Info.Uses[id] != s.recv || !types.Identical(s.pkg.Info.TypeOf(id), s.recv.Type()) {
		return bad()
	}
	selection := s.pkg.Info.Selections[x]
	if selection == nil || selection.Kind() != types.FieldVal || selection.Indirect() || len(selection.Index()) != 1 || !types.Identical(selection.Recv(), s.recv.Type()) {
		return bad()
	}
	ordinal := selection.Index()[0]
	if ordinal < 0 || ordinal >= s.fields.NumFields() {
		return bad()
	}
	original, ok := s.recv.Type().Underlying().(*types.Struct)
	if !ok || ordinal >= original.NumFields() || selection.Obj() != original.Field(ordinal) || s.pkg.Info.Uses[x.Sel] != selection.Obj() {
		return bad()
	}
	concrete, e := s.sub.Type(selection.Obj().Type())
	if e != nil || !types.Identical(concrete, s.fields.Field(ordinal).Type()) {
		return bad()
	}
	expr, e := s.sub.Type(s.pkg.Info.TypeOf(x))
	if e != nil || !types.Identical(expr, concrete) {
		return bad()
	}
	return ordinal, concrete, true
}

// A constant string or one canonical literal scalar Sprintf of a direct
// field. Use the existing checked format parser, never independent formatting.
func (s *typedIRFmtGenericRecordSource) returnShape(ret *ast.ReturnStmt) (*ast.CallExpr, *ast.SelectorExpr, []typedIRFmtPiece, bool) {
	if ret == nil || len(ret.Results) != 1 {
		return nil, nil, nil, false
	}
	expr := ast.Unparen(ret.Results[0])
	tv := s.pkg.Info.Types[expr]
	if tv.Value != nil && tv.Value.Kind() == constant.String && types.AssignableTo(tv.Type, types.Typ[types.String]) {
		return nil, nil, nil, true
	}
	c, ok := expr.(*ast.CallExpr)
	if !ok || len(c.Args) != 2 || c.Ellipsis.IsValid() {
		return nil, nil, nil, false
	}
	fn := typedIRFmtTotalDirectObject(s.pkg, c)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Pkg().Scope().Lookup("Sprintf") != fn || fn.Origin() != fn {
		return nil, nil, nil, false
	}
	actual, ok := ast.Unparen(c.Args[1]).(*ast.SelectorExpr)
	if !ok {
		return nil, nil, nil, false
	}
	_, typ, ok := s.field(actual)
	if !ok {
		return nil, nil, nil, false
	}
	errorField := typedIRFmtGenericError(typ)
	b, ok := types.Unalias(typ).(*types.Basic)
	if !errorField && (!ok || b.Info()&(types.IsInteger|types.IsString) == 0) {
		return nil, nil, nil, false
	}
	lit, ok := ast.Unparen(c.Args[0]).(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil, nil, nil, false
	}
	value := s.pkg.Info.Types[lit].Value
	if value == nil || value.Kind() != constant.String {
		return nil, nil, nil, false
	}
	format := constant.StringVal(value)
	if len(format) > 4096 {
		return nil, nil, nil, false
	}
	pieces, e := parseTypedIRFmtMode(format, 1, false)
	if e != nil {
		return nil, nil, nil, false
	}
	count := 0
	for _, piece := range pieces {
		if piece.index < 0 {
			continue
		}
		if piece.index != 0 || piece.spec.flags != 0 || piece.spec.width != -1 || piece.spec.precision != -1 {
			return nil, nil, nil, false
		}
		count++
		if errorField {
			if piece.spec.verb != 'v' {
				return nil, nil, nil, false
			}
			continue
		}
		if b.Info()&types.IsInteger != 0 && piece.spec.verb != 'v' && piece.spec.verb != 'd' {
			return nil, nil, nil, false
		}
		if b.Info()&types.IsString != 0 && piece.spec.verb != 'v' && piece.spec.verb != 's' {
			return nil, nil, nil, false
		}
	}
	return c, actual, pieces, count == 1
}

func typedIRFmtGenericRecordPhysical(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction, s *typedIRFmtGenericRecordSource) bool {
	if p == nil || q == nil || f == nil || s == nil || q.familyBindings == nil || q.familyBindings.Graph == nil || f.Decl != s.decl || f.Body != s.decl.Body ||
		p.SourcePackage(f.Package) != s.pkg || p.Function(f.Symbol) != f || f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || f.Instance == 0 ||
		f.InitOwner || f.Closure != 0 || f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		len(f.Params) != 0 || len(f.Results) != 1 || len(f.Locals) != 0 || f.Entry != 1 || len(f.Blocks) != 5 || len(f.Places) > 9 || len(f.Values) > 16 {
		return false
	}
	b := q.familyBindings
	inst := b.Graph.Instance(f.Instance)
	if inst == nil || inst.Origin != s.origin || inst.Decl != s.decl || inst.Package != s.pkg || inst.External || inst.Manual != nil || inst.LocalResource != nil ||
		!typedIRSameArgs(inst.Args, s.args) || b.functions[f.Instance] != f.Symbol || inst.Signature == nil || inst.Signature.Recv() == nil || !types.Identical(inst.Signature.Recv().Type(), s.named) ||
		p.Symbols[f.Symbol].Object != s.origin || f.Receiver == 0 || int(f.Receiver) >= len(p.Symbols) || b.locals[f.Instance][s.recv] != f.Receiver || p.Symbols[f.Receiver].Object != s.recv {
		return false
	}
	value := func(id IRValueID) types.Type {
		if id == 0 || int(id) >= len(f.Values) || f.Values[id].ID != id {
			return nil
		}
		t := f.Values[id].Type
		if t == 0 || int(t) >= len(p.Types) {
			return nil
		}
		return p.Types[t].Go
	}
	typ := func(id IRTypeID) types.Type {
		if id == 0 || int(id) >= len(p.Types) {
			return nil
		}
		return p.Types[id].Go
	}
	if !types.Identical(typ(p.Symbols[f.Receiver].Type), s.named) {
		return false
	}
	usedValues := map[IRValueID]bool{}
	usedPlaces := map[IRPlaceID]bool{}
	result := func(i IRInstr, want types.Type) IRValueID {
		if len(i.Results) != 1 {
			return 0
		}
		v := i.Results[0]
		if usedValues[v] || !types.Identical(value(v), want) {
			return 0
		}
		usedValues[v] = true
		return v
	}
	noEffects := func(i IRInstr) bool {
		return len(i.SelectCases) == 0 && !i.SelectDefault && i.Callee == 0 && i.Closure == 0 && i.Receiver == 0 && i.DeclaringReceiver == 0 && len(i.FieldPath) == 0 && !i.Spread && !i.Ellipsis && i.BoundMask == 0 && i.Token == token.ILLEGAL
	}
	// The ordinary verifier already checks instruction shapes; bind every
	// actual result and place to the selected checked source in its exact block.
	loadField := func(i IRInstr, x *ast.SelectorExpr) IRValueID {
		ord, t, ok := s.field(x)
		actual, e := b.Graph.ActualType(f.Instance, s.pkg.Info.TypeOf(x))
		if !ok || e != nil || !types.Identical(actual, t) || i.Op != IRLoad || i.Span != p.SpanNode(x) || !noEffects(i) || len(i.Inputs) != 0 || len(i.Places) != 1 || i.Symbol != 0 || i.Instance != 0 || i.Constant != nil || len(i.CompositeKeys) != 0 {
			return 0
		}
		id := i.Places[0]
		if id == 0 || int(id) >= len(f.Places) || usedPlaces[id] {
			return 0
		}
		pl := f.Places[id]
		if pl.ID != id || pl.Kind != IRPlaceField || pl.Span != i.Span || !types.Identical(typ(pl.Type), t) || pl.Symbol != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 1 || pl.Field[0] != ord || pl.Parent == 0 || int(pl.Parent) >= len(f.Places) || usedPlaces[pl.Parent] {
			return 0
		}
		pr := f.Places[pl.Parent]
		if pr.ID != pl.Parent || pr.Kind != IRPlaceSymbol || pr.Symbol != f.Receiver || pr.Span != p.SpanNode(ast.Unparen(x.X)) || !types.Identical(typ(pr.Type), s.named) || pr.Parent != 0 || pr.Base != 0 || pr.Index != 0 || len(pr.Field) != 0 {
			return 0
		}
		usedPlaces[id] = true
		usedPlaces[pl.Parent] = true
		return result(i, t)
	}
	stringConst := func(i IRInstr, x ast.Expr) IRValueID {
		v := s.pkg.Info.Types[ast.Unparen(x)].Value
		if v == nil || v.Kind() != constant.String || i.Op != IRConst || i.Span != p.SpanNode(ast.Unparen(x)) || !noEffects(i) || i.Constant == nil || i.Constant.Kind() != constant.String || constant.StringVal(v) != constant.StringVal(i.Constant) || len(i.Places) != 0 || len(i.Inputs) != 0 || i.Symbol != 0 || i.Instance != 0 || len(i.CompositeKeys) != 0 {
			return 0
		}
		return result(i, types.Typ[types.String])
	}
	term := func(t IRTerminator, kind IRTermKind, span IRSpan, inputs []IRValueID, targets []IRBlockID) bool {
		if t.Kind != kind || t.UseResultSlots || t.Span != span || len(t.Inputs) != len(inputs) || len(t.Targets) != len(targets) {
			return false
		}
		for j, v := range inputs {
			if t.Inputs[j] != v {
				return false
			}
		}
		for j, v := range targets {
			if t.Targets[j] != v {
				return false
			}
		}
		return true
	}
	for id := 1; id < 5; id++ {
		if f.Blocks[id].ID != IRBlockID(id) {
			return false
		}
	}
	entry, jump := f.Blocks[1], f.Blocks[3]
	if len(entry.Instrs) != 1 || len(jump.Instrs) != 0 {
		return false
	}
	cond := loadField(entry.Instrs[0], s.cond)
	span := p.SpanNode(s.branch)
	if cond == 0 || !term(entry.Term, IRBranch, span, []IRValueID{cond}, []IRBlockID{2, 3}) || !term(jump.Term, IRJump, span, nil, []IRBlockID{4}) {
		return false
	}
	for n, ret := range s.returns {
		block := f.Blocks[2+2*n]
		call, field, pieces, ok := s.returnShape(ret)
		if !ok {
			return false
		}
		var out IRValueID
		if call == nil {
			if len(block.Instrs) != 1 {
				return false
			}
			out = stringConst(block.Instrs[0], ret.Results[0])
		} else {
			if len(block.Instrs) != 5 {
				return false
			}
			rows := block.Instrs
			format := stringConst(rows[0], call.Args[0])
			val := loadField(rows[1], field)
			site := p.SpanNode(call)
			if format == 0 || val == 0 {
				return false
			}
			box := rows[2]
			if box.Op != IRBox || box.Span != site || !noEffects(box) || !reflect.DeepEqual(box.Inputs, []IRValueID{val}) || len(box.Places) != 0 || box.Symbol != 0 || box.Instance != 0 || box.Constant != nil || len(box.CompositeKeys) != 0 {
				return false
			}
			bv := result(box, types.Universe.Lookup("any").Type())
			if bv == 0 {
				return false
			}
			pack := rows[3]
			if pack.Op != IRComposite || pack.Span != site || !noEffects(pack) || !reflect.DeepEqual(pack.Inputs, []IRValueID{bv}) || len(pack.Places) != 0 || pack.Symbol != 0 || pack.Instance != 0 || pack.Constant != nil || pack.Index != 1 || !reflect.DeepEqual(pack.CompositeKeys, [][]int{{0}}) {
				return false
			}
			pv := result(pack, types.NewSlice(types.Universe.Lookup("any").Type()))
			if pv == 0 {
				return false
			}
			direct := rows[4]
			fn := typedIRFmtTotalDirectObject(s.pkg, call)
			ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
			if direct.Op != IRCall || direct.Span != site || !noEffects(direct) || !reflect.DeepEqual(direct.Inputs, []IRValueID{format, pv}) || len(direct.Places) != 0 || direct.Constant != nil || len(direct.CompositeKeys) != 0 ||
				!ok || ref.Kind != typedIRDirectFunction || ref.Origin != fn || ref.Instance != direct.Instance || direct.Symbol == 0 || int(direct.Symbol) >= len(p.Symbols) || p.Symbols[direct.Symbol].Object != fn || b.functions[direct.Instance] != direct.Symbol {
				return false
			}
			imported, err := q.actualStockPackage("fmt")
			plan, errPlan := q.standardInterfaceCall(direct.Symbol)
			proof, errProof := q.nativeFmtDomainCensus(f)
			if err != nil || imported != fn.Pkg() || !q.ownsStandardImport(s.pkg.Type, imported) || !p.Symbols[direct.Symbol].External || q.stock == nil || q.stock.checkExternalInstance(direct) != nil || errPlan != nil || plan == nil || plan.kind != typedIRStdSprintf || errProof != nil {
				return false
			}
			packed, errPack := proof.packedValues(pv)
			target, errBox := q.Box(value(val), types.Universe.Lookup("any").Type())
			if errPack != nil || !reflect.DeepEqual(packed, []IRValueID{bv}) || proof.uses[pv] != 1 || proof.uses[bv] != 1 || errBox != nil || target.Nil {
				return false
			}
			if typedIRFmtGenericError(value(val)) {
				if s.errorOrdinal < 0 || !target.ReuseDynamic || target.Dynamic != nil || !typedIRFmtGenericRecordErrorSite(p, q, f, s, rows[1], val) {
					return false
				}
			} else if target.Dynamic == nil || !types.Identical(target.Dynamic.Go, value(val)) {
				return false
			}
			actual, ok := q.fmtPieces[typedIRFmtSite{fn: f, format: format, pack: pv, symbol: direct.Symbol}]
			if !ok || !reflect.DeepEqual(actual, pieces) {
				return false
			}
			out = result(direct, types.Typ[types.String])
		}
		if out == 0 || !term(block.Term, IRReturn, p.SpanNode(ret), []IRValueID{out}, nil) {
			return false
		}
	}
	return len(usedValues) == len(f.Values)-1 && len(usedPlaces) == len(f.Places)-1
}

// A deliberately closed outer record flow, independent of the total
// callback body: ordinary command locals initialized exactly once by
// concrete checked constructors and boxed directly into literal fmt.Println
// argument packs. A record field cannot escape this first route.
func typedIRFmtGenericRecordCallers(p *IRProgram, q *typedIRInterfacePlanner, s *typedIRFmtGenericRecordSource) bool {
	return typedIRFmtGenericRecordCallersPhase(p, q, s, true)
}
func typedIRFmtGenericRecordCallersPhase(p *IRProgram, q *typedIRInterfacePlanner, s *typedIRFmtGenericRecordSource, final bool) bool {
	entry := p.Function(p.Entry)
	if entry == nil || entry.Decl == nil || entry.Body == nil || entry.Instance == 0 || len(entry.Blocks) != 2 || entry.Entry != 1 {
		return false
	}
	pkg := p.SourcePackage(entry.Package)
	if pkg == nil || pkg.Info == nil {
		return false
	}
	b := q.familyBindings
	rows := entry.Blocks[1].Instrs
	typ := func(id IRTypeID) types.Type {
		if id == 0 || int(id) >= len(p.Types) {
			return nil
		}
		return p.Types[id].Go
	}
	vt := func(f *IRFunction, v IRValueID) types.Type {
		if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v {
			return nil
		}
		return typ(f.Values[v].Type)
	}
	same := func(t types.Type) bool { return t != nil && types.Identical(t, s.named) }
	producers := map[IRValueID]int{}
	uses := map[IRValueID][]int{}
	for j, i := range rows {
		for _, v := range i.Results {
			if _, ok := producers[v]; ok {
				return false
			}
			producers[v] = j
		}
		for _, v := range i.Inputs {
			uses[v] = append(uses[v], j)
		}
		if i.Callee != 0 {
			uses[i.Callee] = append(uses[i.Callee], j)
		}
	}
	sourceAt := func(span IRSpan, kind int) ast.Node {
		var found ast.Node
		multiple := false
		ast.Inspect(entry.Body, func(n ast.Node) bool {
			match := false
			switch n.(type) {
			case *ast.CallExpr:
				match = kind == 1
			case *ast.Ident:
				match = kind == 2
			}
			if match && p.SpanNode(n) == span {
				if found != nil {
					multiple = true
				}
				found = n
			}
			return true
		})
		if multiple {
			return nil
		}
		return found
	}
	slots := map[IRSymbolID]bool{}
	ctors := map[*IRFunction]bool{}
	errorInputs, omittedError := 0, 0
	boxcount := 0
	loads := map[IRValueID]bool{}
	recordResults := map[IRValueID]bool{}
	for j, i := range rows {
		for _, v := range i.Results {
			if same(vt(entry, v)) {
				if i.Op != IRCall && i.Op != IRLoad {
					return false
				}
				recordResults[v] = true
			}
		}
		if i.Op != IRBox || len(i.Inputs) != 1 || !same(vt(entry, i.Inputs[0])) {
			continue
		}
		if len(i.Results) != 1 || !types.Identical(vt(entry, i.Results[0]), types.Universe.Lookup("any").Type()) || len(uses[i.Results[0]]) != 1 {
			return false
		}
		boxcount++
		k := uses[i.Results[0]][0]
		if k <= j {
			return false
		}
		pack := rows[k]
		if pack.Op != IRComposite || len(pack.Results) != 1 || len(uses[pack.Results[0]]) != 1 {
			return false
		}
		ci := uses[pack.Results[0]][0]
		if ci <= k {
			return false
		}
		call := rows[ci]
		raw, ok := sourceAt(call.Span, 1).(*ast.CallExpr)
		if !ok || raw.Ellipsis.IsValid() || i.Span != call.Span || pack.Span != call.Span {
			return false
		}
		fn := typedIRFmtTotalDirectObject(pkg, raw)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" || fn.Pkg().Scope().Lookup("Println") != fn || call.Op != IRCall || call.Symbol == 0 || int(call.Symbol) >= len(p.Symbols) || p.Symbols[call.Symbol].Object != fn || !reflect.DeepEqual(call.Inputs, pack.Results) || !types.Identical(vt(entry, pack.Results[0]), types.NewSlice(types.Universe.Lookup("any").Type())) {
			return false
		}
		imported, err := q.actualStockPackage("fmt")
		plan, errPlan := q.standardInterfaceCall(call.Symbol)
		proof, errProof := q.nativeFmtDomainCensus(entry)
		if err != nil || imported != fn.Pkg() || !p.Symbols[call.Symbol].External || errPlan != nil || plan == nil || plan.kind != typedIRStdPrintln || errProof != nil {
			return false
		}
		if final && (!q.ownsStandardImport(pkg.Type, imported) || q.stock == nil || q.stock.checkExternalInstance(call) != nil) {
			return false
		}
		packed, errPack := proof.packedValues(pack.Results[0])
		if errPack != nil || !reflect.DeepEqual(packed, pack.Inputs) || proof.uses[pack.Results[0]] != 1 || proof.uses[i.Results[0]] != 1 {
			return false
		}
		target, errBox := q.Box(s.named, types.Universe.Lookup("any").Type())
		if errBox != nil || target.Nil || target.Dynamic == nil || !types.Identical(target.Dynamic.Go, s.named) {
			return false
		}
		if final {
			if _, ok := q.fmtPieces[typedIRFmtSite{fn: entry, pack: pack.Results[0], symbol: call.Symbol}]; !ok {
				return false
			}
		}
		pos := -1
		for n, v := range pack.Inputs {
			if v == i.Results[0] {
				if pos != -1 {
					return false
				}
				pos = n
			}
		}
		if pos < 0 || pos >= len(raw.Args) || len(pack.Inputs) != len(raw.Args) || len(pack.CompositeKeys) != len(raw.Args) || !reflect.DeepEqual(pack.CompositeKeys[pos], []int{pos}) {
			return false
		}
		srcid, ok := ast.Unparen(raw.Args[pos]).(*ast.Ident)
		if !ok || !same(pkg.Info.TypeOf(srcid)) {
			return false
		}
		v := i.Inputs[0]
		li, ok := producers[v]
		if !ok || li >= j || len(uses[v]) != 1 {
			return false
		}
		load := rows[li]
		if load.Op != IRLoad || load.Span != p.SpanNode(srcid) || len(load.Places) != 1 {
			return false
		}
		id := load.Places[0]
		if id == 0 || int(id) >= len(entry.Places) {
			return false
		}
		pl := entry.Places[id]
		obj, ok := pkg.Info.Uses[srcid].(*types.Var)
		if !ok || pl.Kind != IRPlaceSymbol || pl.Symbol == 0 || int(pl.Symbol) >= len(p.Symbols) || p.Symbols[pl.Symbol].Object != obj || b.locals[entry.Instance][obj] != pl.Symbol || !same(typ(pl.Type)) || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 {
			return false
		}
		slots[pl.Symbol] = true
		loads[v] = true
	}
	if boxcount == 0 || boxcount > 16 {
		return false
	}
	for slot := range slots {
		stores := 0
		var ctorValue IRValueID
		storeIndex := -1
		for j, i := range rows {
			for _, pid := range i.Places {
				if pid == 0 || int(pid) >= len(entry.Places) {
					return false
				}
				pl := entry.Places[pid]
				if pl.Symbol != slot {
					continue
				}
				if pl.Kind != IRPlaceSymbol || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 || !same(typ(pl.Type)) {
					return false
				}
				switch i.Op {
				case IRStore:
					if len(i.Inputs) != 1 || len(i.Places) != 1 {
						return false
					}
					stores++
					ctorValue = i.Inputs[0]
					storeIndex = j
				case IRLoad:
					if len(i.Results) != 1 {
						return false
					}
					v := i.Results[0]
					if !loads[v] && len(uses[v]) != 0 {
						return false
					}
					if storeIndex < 0 || j <= storeIndex {
						return false
					}
					delete(recordResults, v)
				default:
					return false
				}
			}
		}
		if stores != 1 || len(uses[ctorValue]) != 1 {
			return false
		}
		ci, ok := producers[ctorValue]
		if !ok || ci >= storeIndex {
			return false
		}
		call := rows[ci]
		source, ok := sourceAt(call.Span, 1).(*ast.CallExpr)
		if !ok || source.Ellipsis.IsValid() || call.Op != IRCall || call.Callee != 0 || call.Symbol == 0 || call.Instance == 0 {
			return false
		}
		ref, ok := b.Graph.Resolve(entry.Instance, source.Fun)
		target := p.Function(call.Symbol)
		if !ok || ref.Kind != typedIRDirectFunction || ref.Instance != call.Instance || target == nil || target.Instance != call.Instance || ref.Origin == nil || !typedIRFmtGenericConstructor(p, q, target, s, ref.Origin) {
			return false
		}
		ct := b.Graph.Instance(target.Instance)
		if ct == nil || ct.Signature == nil || len(call.Inputs) != ct.Signature.Params().Len() || len(source.Args) != len(call.Inputs) {
			return false
		}
		if s.errorOrdinal >= 0 {
			// Constructors must either omit the error field (Go's true nil)
			// or initialize it from exactly one immutable error formal.
			formal, ok := typedIRFmtGenericConstructorErrorFormal(p, q, target, s)
			if !ok {
				return false
			}
			if formal < 0 {
				omittedError++
			} else if formal >= len(call.Inputs) {
				return false
			}
			for j := 0; j < ct.Signature.Params().Len(); j++ {
				if typedIRFmtGenericError(ct.Signature.Params().At(j).Type()) != (j == formal) {
					return false
				}
			}
		}
		for k, v := range call.Inputs {
			want := ct.Signature.Params().At(k).Type()
			arg := ast.Unparen(source.Args[k])
			tv := pkg.Info.Types[arg]
			pi, found := producers[v]
			if typedIRFmtGenericError(want) {
				if s.errorOrdinal < 0 || !found || pi >= ci || !typedIRFmtGenericError(vt(entry, v)) || !typedIRFmtGenericRecordErrorInput(p, q, entry, pkg, arg, v, rows, producers, uses, pi, final) {
					return false
				}
				errorInputs++
				continue
			}
			if !found || pi >= ci || !typedIRFmtGenericScalar(vt(entry, v)) || !types.Identical(vt(entry, v), want) || tv.Value == nil || !types.AssignableTo(tv.Type, want) {
				return false
			}
			// The first caller profile admits exactly sampled scalar constants,
			// not a different local value or an arbitrary callback expression.
			sample := rows[pi]
			if sample.Op != IRConst || sample.Span != p.SpanNode(arg) || sample.Constant == nil || sample.Constant.Kind() != tv.Value.Kind() || !constant.Compare(sample.Constant, token.EQL, tv.Value) || len(sample.Inputs) != 0 || len(sample.Places) != 0 || !reflect.DeepEqual(sample.Results, []IRValueID{v}) {
				return false
			}
		}
		ctors[target] = true
		delete(recordResults, ctorValue)
	}
	if len(recordResults) != 0 || len(ctors) == 0 {
		return false
	}
	if s.errorOrdinal >= 0 && (errorInputs == 0 || omittedError == 0) {
		return false
	}
	// Every actual physical record producer or consumer must belong to the
	// admitted constructor, command caller or candidate's receiver body.
	for _, f := range p.Functions {
		if f == nil || f == entry || ctors[f] || f.Decl == s.decl {
			continue
		}
		for j := 1; j < len(f.Values); j++ {
			if same(typ(f.Values[j].Type)) {
				return false
			}
		}
		for j := 1; j < len(f.Places); j++ {
			if same(typ(f.Places[j].Type)) {
				return false
			}
		}
	}
	return true
}
func typedIRFmtGenericConstructor(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction, s *typedIRFmtGenericRecordSource, origin *types.Func) bool {
	if f == nil || f.Decl == nil || f.Body != f.Decl.Body || len(f.Body.List) != 1 || f.Entry != 1 || len(f.Blocks) != 2 || f.Receiver != 0 ||
		f.InitOwner || f.Closure != 0 || f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 || len(f.Locals) != 0 || len(f.Results) != 1 {
		return false
	}
	b := q.familyBindings
	pkg := p.SourcePackage(f.Package)
	inst := b.Graph.Instance(f.Instance)
	if pkg == nil || pkg.Info == nil || pkg.Info.Defs[f.Decl.Name] != origin || inst == nil || inst.Origin != origin || inst.Decl != f.Decl || inst.Package != pkg || inst.External || inst.Manual != nil || inst.LocalResource != nil || inst.Signature == nil || inst.Signature.Results().Len() != 1 || !types.Identical(inst.Signature.Results().At(0).Type(), s.named) || len(inst.Args) == 0 {
		return false
	}
	sig, ok := origin.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Params().Len() != len(f.Params) {
		return false
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if !ok || len(lit.Elts) > s.fields.NumFields() {
		return false
	}
	actual, e := b.Graph.ActualType(f.Instance, pkg.Info.TypeOf(lit))
	if e != nil || !types.Identical(actual, s.named) {
		return false
	}
	block := f.Blocks[1]
	if len(block.Instrs) != len(lit.Elts)+1 || len(f.Values) != len(block.Instrs)+1 {
		return false
	}
	typ := func(id IRTypeID) types.Type {
		if id == 0 || int(id) >= len(p.Types) {
			return nil
		}
		return p.Types[id].Go
	}
	keys := [][]int{}
	inputs := []IRValueID{}
	used := map[int]bool{}
	places := map[IRPlaceID]bool{}
	for j, node := range lit.Elts {
		kv, ok := node.(*ast.KeyValueExpr)
		if !ok {
			return false
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return false
		}
		val := ast.Unparen(kv.Value)
		field, ok := pkg.Info.Uses[key].(*types.Var)
		if !ok || !field.IsField() {
			return false
		}
		tpl := pkg.Info.TypeOf(lit)
		if tpl == nil {
			return false
		}
		template, ok := tpl.Underlying().(*types.Struct)
		if !ok || template.NumFields() != s.fields.NumFields() {
			return false
		}
		ord := -1
		for k := 0; k < template.NumFields(); k++ {
			if template.Field(k) == field {
				ord = k
			}
		}
		if ord < 0 || used[ord] {
			return false
		}
		used[ord] = true
		concrete, e := b.Graph.ActualType(f.Instance, field.Type())
		if e != nil || !types.Identical(concrete, s.fields.Field(ord).Type()) {
			return false
		}
		i := block.Instrs[j]
		if i.Span != p.SpanNode(val) || len(i.Results) != 1 || i.Results[0] == 0 || int(i.Results[0]) >= len(f.Values) || !types.Identical(typ(f.Values[i.Results[0]].Type), concrete) {
			return false
		}
		tv := pkg.Info.Types[val]
		if tv.Value != nil {
			if i.Op != IRConst || i.Constant == nil || i.Constant.Kind() != tv.Value.Kind() || !constant.Compare(i.Constant, token.EQL, tv.Value) || len(i.Places) != 0 || len(i.Inputs) != 0 {
				return false
			}
		} else {
			id, ok := val.(*ast.Ident)
			if !ok || i.Op != IRLoad || len(i.Places) != 1 || len(i.Inputs) != 0 {
				return false
			}
			formal, ok := pkg.Info.Uses[id].(*types.Var)
			if !ok {
				return false
			}
			n := -1
			for k := 0; k < sig.Params().Len(); k++ {
				if sig.Params().At(k) == formal {
					n = k
				}
			}
			pid := i.Places[0]
			if n < 0 || pid == 0 || int(pid) >= len(f.Places) || places[pid] {
				return false
			}
			pl := f.Places[pid]
			if pl.Kind != IRPlaceSymbol || pl.Symbol != f.Params[n] || b.locals[f.Instance][formal] != pl.Symbol || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 {
				return false
			}
			places[pid] = true
		}
		keys = append(keys, []int{ord})
		inputs = append(inputs, i.Results[0])
	}
	i := block.Instrs[len(lit.Elts)]
	if i.Op != IRComposite || i.Span != p.SpanNode(lit) || len(i.Results) != 1 || !reflect.DeepEqual(i.Inputs, inputs) || !reflect.DeepEqual(i.CompositeKeys, keys) || !types.Identical(typ(i.Type), s.named) || len(places) != len(f.Places)-1 {
		return false
	}
	return block.Term.Kind == IRReturn && !block.Term.UseResultSlots && block.Term.Span == p.SpanNode(ret) && reflect.DeepEqual(block.Term.Inputs, i.Results) && len(block.Term.Targets) == 0
}
