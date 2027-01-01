package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strings"
)

// This separate ordinary immediate Store plan owns only a discarded final
// one-field Place. The existing producer and old Store renderer must already
// succeed. No source re-evaluation, address, rebind, or late-order change.
type typedIRImmediateFieldStorePlan struct {
	program *IRProgram
	used    int
}

func typedIRImmediateFieldStoreRuntime(before string) (string, bool) {
	var want string
	switch typedIRManualDigest([]byte(before)) {
	case typedIRImmediateSliceReadBaseSHA:
		want = "42366c0c59579eb94971b14eff0b958c1e9bf41855b99c782b0562e39e81a2e3"
	case typedIRImmediateSliceReadV1SHA:
		want = "c169614665a3780234fa337e1d16b24c201943ba8da8ee5c71b2435a83c21356"
	case typedIRImmediateSliceRangeReadV1SHA:
		want = "7b91923bc8ccff9a3728f854e03c2b2b80406c84f8623b93048eee6a52b2883e"
	case typedIRImmediateFieldReadBaseSHA:
		want = "be1c7c2bc49d8604a409d366ad358df943175a12e508c5b3d1267818fe80b456"
	case typedIRImmediateFieldReadDirectSHA:
		want = "209316fc2186b4799cbba089821f2802368d069fe1682df19f8ae618e67457e3"
	case typedIRImmediateFieldReadRangeSHA:
		want = "7d4531051f67dae6d9b7d4a20bca220f4d39c9f97cb275ca9cd9d83c3b4f8e4f"
	default:
		return "", false
	}
	const anchor = "    fn validate(&self) {\n"
	const addition = `    // Immediate write of one already sampled pointer field. No
    // projected field Place, identity, or escaping reference.
    pub fn write_field_value<U: 'static>(&self, project: fn(&mut T) -> &mut U, value: U) {
        let mut value = Some(value);
        self.location.write(&mut |slot| {
            *project(slot) = value.take().expect("location write called twice");
        });
    }

`
	if strings.Count(before, anchor) != 1 {
		return "", false
	}
	out := strings.Replace(before, anchor, addition+anchor, 1)
	if typedIRManualDigest([]byte(out)) != want {
		return "", false
	}
	return out, true
}
func typedIRImmediateFieldStoreOrdinary(e irRustEmitter) bool {
	p, q := e.p, e.interfaces
	if p == nil || p.Compiler == nil || p.Entry == 0 || p.IntBits != 64 || q == nil || q.program != p || q.inventoryPending ||
		q.familyBindings == nil || q.familyBindings.Program != p || q.familyBindings.Graph == nil ||
		q.stock == nil || !q.stock.matches(p, q) || q.stock.bindings != q.familyBindings || len(q.stock.initializationActions()) != 0 ||
		e.immediateSliceReads == nil || e.immediateSliceReads.program != p || e.immediateFieldReads == nil || e.immediateFieldReads.program != p ||
		!typedIRPlainScalarCommand(e) ||
		p.StockProfile == nil || p.StockProfile.GoVersion != "go1.26.3" || p.StockProfile.GoOS != "linux" || p.StockProfile.GoArch != "amd64" ||
		p.StockProfile.GoAMD64 != "v1" || p.StockProfile.GoFlags != "" || p.StockProfile.GoExperiment != "" ||
		p.Compiler.heapProfileName != "" || p.Compiler.heapClasses != "" || p.Compiler.typedIRReadableLocals || p.Compiler.typedIRReadableModules ||
		p.exampleSourceProofMode || p.exampleSourceRoot != nil || p.exampleCapture != nil ||
		p.TestingGoVersion != "" || p.TestingGoRoot != "" || len(p.TestingProfile) != 0 ||
		p.manualManifestPath != "" || len(p.manualInitializerOwners) != 0 || p.constantEarlyReturnExplicitAppend ||
		e.localTemplate != nil || e.readableSSA != nil || e.readableSlots != nil || e.parentHeader || e.ordinaryRegion || e.compoundChannelBox || e.regionProof != nil ||
		e.archiveLibrary != nil || e.archiveRunnable != nil || e.privateAppend != nil || e.privateAppendPhases != nil ||
		e.focusedLocalFragment != nil || e.focusedMethodBinarySearch != nil || e.focusedEndianAppend != nil || e.focusedEndianRead != nil ||
		e.focusedScalarStock != nil || e.focusedFunctionClosure != nil || e.focusedClosureNilPredicate != nil || e.focusedRootCutFragment != nil {
		return false
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Symbol != p.Entry || entry.Decl == nil || entry.Decl.Name == nil || entry.Receiver != 0 || entry.Closure != 0 || entry.InitOwner || int(p.Entry) >= len(p.Symbols) {
		return false
	}
	entrySource := p.SourcePackage(entry.Package)
	entryObject, ok := p.Symbols[p.Entry].Object.(*types.Func)
	if !ok || entrySource == nil || entrySource.Type == nil || entrySource.Info == nil || entrySource.Type.Name() != "main" || entryObject.Name() != "main" || entryObject.Pkg() != entrySource.Type || entrySource.Info.Defs[entry.Decl.Name] != entryObject {
		return false
	}
	g := q.familyBindings.Graph
	// Normal reachable ordinary source always records this exact program,
	// even when no checked constant-return reduction is selected. Preserve
	// that common identity; exclude only stale/foreign graph custody or any
	// actual reduced instance from this initial independent Store profile.
	if g.archiveCutObservation != nil || g.selectedSourceProgram != nil || g.manualPlan != nil ||
		g.constantEarlyReturnProgram != p || !g.constantEarlyReturnOrdinaryGraph() || g.expanded != len(g.instances) {
		return false
	}
	for n, x := range g.instances {
		if x == nil || x.ID != IRInstanceID(n+1) || x.constantEarlyReturn != nil {
			return false
		}
	}
	return true
}
func newTypedIRImmediateFieldStorePlan(e irRustEmitter) *typedIRImmediateFieldStorePlan {
	if !typedIRImmediateFieldStoreOrdinary(e) {
		return nil
	}
	for _, base := range []string{genericMemoryRuntime, e.immediateSliceReads.runtime, e.immediateSliceReads.rangeRuntime} {
		if _, ok := typedIRImmediateFieldStoreRuntime(base); !ok {
			return nil
		}
		read, ok := typedIRImmediateFieldReadRuntime(base)
		if !ok {
			return nil
		}
		if _, ok := typedIRImmediateFieldStoreRuntime(read); !ok {
			return nil
		}
	}
	return &typedIRImmediateFieldStorePlan{program: e.p}
}

type typedIRFieldStoreSink struct {
	place IRPlaceID // only this exact Place.Base, or exact Store input
	row   int
}
type typedIRFieldStoreSource struct {
	e      irRustEmitter
	pkg    *Package
	b      *typedIRInstanceBindings
	cursor int // walk exactly backwards across still-sampled rows
}

func typedIRFieldStoreNoExtras(i IRInstr) bool {
	return i.Token == token.ILLEGAL && i.Constant == nil && i.Symbol == 0 && i.Callee == 0 && i.Closure == 0 && i.Instance == 0 && i.Receiver == IRReceiverNone && i.DeclaringReceiver == 0 &&
		len(i.FieldPath) == 0 && len(i.SelectCases) == 0 && !i.SelectDefault && !i.Spread && !i.Ellipsis && i.BoundMask == 0 && len(i.CompositeKeys) == 0 && i.Index == 0
}
func (w *typedIRFieldStoreSource) actualValue(v IRValueID, t IRTypeID, n ast.Node) bool {
	f, p := w.e.fn, w.e.p
	return v != 0 && int(v) < len(f.Values) && f.Values[v].ID == v && f.Values[v].Type == t && f.Values[v].Span == p.SpanNode(n)
}
func (w *typedIRFieldStoreSource) actualPointer(n ast.Expr, t IRTypeID) (*types.Pointer, bool) {
	p := w.e.p
	checked := w.pkg.Info.TypeOf(n)
	if checked == nil || t == 0 || int(t) >= len(p.Types) || p.Types[t].ID != t || p.Types[t].Go == nil {
		return nil, false
	}
	ptr, ok := types.Unalias(checked).(*types.Pointer)
	return ptr, ok && types.Identical(checked, p.Types[t].Go)
}

// Exact unique value producer and only the captured Store input or
// captured Place.Base reference. Include all actual physical use forms.
func (w *typedIRFieldStoreSource) valueCensus(v IRValueID, def int, sink typedIRFieldStoreSink) bool {
	f, e := w.e.fn, w.e
	defs, uses := 0, 0
	for _, block := range f.Blocks[1:] {
		for at, i := range block.Instrs {
			for _, x := range i.Results {
				if x == v {
					defs++
					if block.ID != e.block || at != def {
						return false
					}
				}
			}
			for j, x := range i.Inputs {
				if x == v {
					uses++
					if sink.place != 0 || block.ID != e.block || at != sink.row || j != 0 {
						return false
					}
				}
			}
			if i.Callee == v {
				return false
			}
			for _, c := range i.SelectCases {
				if c.Channel == v || c.Send == v {
					return false
				}
			}
		}
		for _, x := range block.Term.Inputs {
			if x == v {
				return false
			}
		}
	}
	for _, pl := range f.Places[1:] {
		if pl.Base == v {
			uses++
			if sink.place == 0 || pl.ID != sink.place {
				return false
			}
		}
		if pl.Index == v {
			return false
		}
	}
	return defs == 1 && uses == 1
}
func (w *typedIRFieldStoreSource) placeCensus(id IRPlaceID, row int, parent IRPlaceID) bool {
	f, e := w.e.fn, w.e
	if id == 0 || int(id) >= len(f.Places) {
		return false
	}
	refs, parentRefs, children := 0, 0, 0
	for _, pl := range f.Places[1:] {
		if pl.Parent == id {
			return false
		}
		if parent != 0 && pl.Parent == parent {
			children++
			if pl.ID != id {
				return false
			}
		}
	}
	for _, block := range f.Blocks[1:] {
		for at, i := range block.Instrs {
			for j, pl := range i.Places {
				if parent != 0 && pl == parent {
					parentRefs++
				}
				if pl == id {
					refs++
					if block.ID != e.block || at != row || j != 0 {
						return false
					}
				}
			}
		}
	}
	return refs == 1 && parentRefs == 0 && (parent == 0 || children == 1)
}

// Bind the source selector and physical dereference/field pair. This helper
// does not evaluate a pointer, validate a nil place or emit a projection.
func (w *typedIRFieldStoreSource) field(sel *ast.SelectorExpr, id IRPlaceID, row int) (IRPlace, IRPlace, IRType, bool) {
	e, p, f := w.e, w.e.p, w.e.fn
	failure := func() (IRPlace, IRPlace, IRType, bool) { return IRPlace{}, IRPlace{}, IRType{}, false }
	if sel == nil || id == 0 || int(id) >= len(f.Places) {
		return failure()
	}
	field := f.Places[id]
	if field.ID != id || field.Kind != IRPlaceField || field.Parent == 0 || field.Parent >= id || field.Parent+1 != id ||
		field.Base != 0 || field.Index != 0 || field.Symbol != 0 || len(field.Field) != 1 || field.Span != p.SpanNode(sel) {
		return failure()
	}
	parent := f.Places[field.Parent]
	if parent.ID != field.Parent || parent.Kind != IRPlaceDeref || parent.Parent != 0 || parent.Symbol != 0 ||
		parent.Index != 0 || parent.Base == 0 || len(parent.Field) != 0 || parent.Span != field.Span {
		return failure()
	}
	baseID, ok := e.memoryValueType(parent.Base)
	if !ok {
		return failure()
	}
	receiver, ok := w.actualPointer(sel.X, baseID)
	if !ok {
		return failure()
	}
	b, ok := e.memoryShape(baseID)
	record, recordOK := e.memoryShape(parent.Type)
	result, resultOK := e.memoryShape(field.Type)
	if !ok || !recordOK || !resultOK || b.Kind != IRTypePointer || b.ID != baseID || b.Elem != parent.Type ||
		record.Kind != IRTypeStruct || result.Kind != IRTypePointer || result.ID != field.Type {
		return failure()
	}
	sourceRecord, ok := receiver.Elem().Underlying().(*types.Struct)
	if !ok || record.Go == nil || !types.Identical(sourceRecord, record.Go) {
		return failure()
	}
	selection := w.pkg.Info.Selections[sel]
	checked := w.pkg.Info.TypeOf(sel.X)
	idx := field.Field[0]
	if selection == nil || selection.Kind() != types.FieldVal || !selection.Indirect() || !types.Identical(selection.Recv(), checked) ||
		len(selection.Index()) != 1 || selection.Index()[0] != idx || idx < 0 || idx >= sourceRecord.NumFields() || idx >= len(record.Fields) {
		return failure()
	}
	obj := sourceRecord.Field(idx)
	if obj == nil || obj.Embedded() || selection.Obj() != obj || record.Fields[idx].Go != obj || record.Fields[idx].Embedded ||
		record.Fields[idx].Type != field.Type || w.pkg.Info.Uses[sel.Sel] != obj {
		return failure()
	}
	selected := w.pkg.Info.TypeOf(sel)
	if selected == nil || !types.Identical(selected, obj.Type()) || field.Type == 0 || int(field.Type) >= len(p.Types) ||
		p.Types[field.Type].Go == nil || !types.Identical(selected, p.Types[field.Type].Go) {
		return failure()
	}
	if _, ok := types.Unalias(selected).(*types.Pointer); !ok {
		return failure()
	}
	if !w.placeCensus(id, row, field.Parent) {
		return failure()
	}
	return field, parent, record, true
}

// Walk the exact source operand from the Store backwards, consuming one
// actual physical row for a local pointer, zero for canonical nil only
// via its own typed IRZero, or two rows for a one-selector pointer read.
// No arbitrary computed receiver, additional field chain, or call.
func (w *typedIRFieldStoreSource) value(expr ast.Expr, v IRValueID, t IRTypeID, sink typedIRFieldStoreSink, selectorOK, nilOK bool) bool {
	e, p, f := w.e, w.e.p, w.e.fn
	if w.cursor < 0 || !w.actualValue(v, t, expr) {
		return false
	}
	at := w.cursor
	i := f.Blocks[e.block].Instrs[at]
	if !typedIRFieldStoreNoExtras(i) || len(i.Results) != 1 || i.Results[0] != v || i.Type != t ||
		i.Span != p.SpanNode(expr) || len(i.Inputs) != 0 || !w.valueCensus(v, at, sink) {
		return false
	}
	w.cursor--
	if id, ok := expr.(*ast.Ident); ok {
		if w.pkg.Info.Uses[id] == types.Universe.Lookup("nil") {
			return nilOK && i.Op == IRZero && len(i.Places) == 0
		}
		object, ok := w.pkg.Info.Uses[id].(*types.Var)
		if !ok || object == nil || i.Op != IRLoad || len(i.Places) != 1 {
			return false
		}
		if _, ok := w.actualPointer(id, t); !ok {
			return false
		}
		owner := w.b.locals[f.Instance][object]
		if owner == 0 || int(owner) >= len(p.Symbols) {
			return false
		}
		sym := p.Symbols[owner]
		if sym.ID != owner || sym.Kind != IRSymbolVar || sym.Global || sym.External || sym.Object != object ||
			sym.Package != f.Package || sym.Type != t {
			return false
		}
		local := f.Receiver == owner
		for _, ids := range [][]IRSymbolID{f.Params, f.Locals} {
			for _, id := range ids {
				if id == owner {
					local = true
				}
			}
		}
		placeID := i.Places[0]
		if !local || placeID == 0 || int(placeID) >= len(f.Places) {
			return false
		}
		slot := f.Places[placeID]
		return slot.ID == placeID && slot.Kind == IRPlaceSymbol && slot.Symbol == owner && slot.Type == t &&
			slot.Parent == 0 && slot.Base == 0 && slot.Index == 0 && len(slot.Field) == 0 && slot.Span == p.SpanNode(id) && w.placeCensus(placeID, at, 0)
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || !selectorOK || i.Op != IRLoad || len(i.Places) != 1 {
		return false
	}
	if _, ok := sel.X.(*ast.Ident); !ok {
		return false
	}
	field, parent, _, ok := w.field(sel, i.Places[0], at)
	if !ok || field.Type != t {
		return false
	}
	bt, ok := e.memoryValueType(parent.Base)
	return ok && w.value(sel.X, parent.Base, bt, typedIRFieldStoreSink{place: parent.ID}, false, false)
}
func typedIRImmediateFieldStoreSource(e irRustEmitter, i IRInstr) (IRPlace, IRPlace, IRType, bool) {
	p, f, q := e.p, e.fn, e.interfaces
	failure := func() (IRPlace, IRPlace, IRType, bool) { return IRPlace{}, IRPlace{}, IRType{}, false }
	if p == nil || f == nil || p.Function(f.Symbol) != f || f.Instance == 0 || f.InitOwner || f.Closure != 0 || f.Decl == nil || f.Body == nil ||
		f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		e.functionHasDefer() || e.atomicInt32Owner().ownsFrame(f) ||
		q == nil || q.program != p || q.inventoryPending || q.familyBindings == nil || q.familyBindings.Program != p || q.familyBindings.Graph == nil ||
		i.Span.File == 0 || i.Span.File != f.File || !typedIRFieldStoreNoExtras(i) ||
		i.Op != IRStore || i.Type != 0 || len(i.Inputs) != 1 || len(i.Results) != 0 || len(i.Places) != 1 ||
		e.block == 0 || int(e.block) >= len(f.Blocks) || f.Blocks[e.block].ID != e.block ||
		e.instructionIndex < 2 || e.instructionIndex >= len(f.Blocks[e.block].Instrs) ||
		!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex], i) {
		return failure()
	}
	b := q.familyBindings
	pkg, inst, roots := typedIRMethodSiteSourceRoots(b, f)
	if pkg == nil || pkg.Info == nil || inst == nil || inst.ID != f.Instance || inst.External ||
		inst.Origin == nil || inst.Signature == nil || inst.Decl != f.Decl || f.Decl.Name == nil ||
		pkg.Info.Defs[f.Decl.Name] != inst.Origin || f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) ||
		p.Symbols[f.Symbol].Object != inst.Origin || b.functions[f.Instance] != f.Symbol ||
		len(inst.Args) != 0 || len(roots) != 1 || roots[0] != f.Body {
		return failure()
	}
	sig, ok := inst.Origin.Type().(*types.Signature)
	if !ok || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
		return failure()
	}
	var assign *ast.AssignStmt
	count := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if r, ok := n.(*ast.RangeStmt); ok && b.Graph.RangeClosure(f.Instance, r) != nil {
			return false
		}
		if a, ok := n.(*ast.AssignStmt); ok && p.SpanNode(a) == i.Span {
			assign = a
			count++
		}
		return true
	})
	if count != 1 || assign == nil || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return failure()
	}
	lhs, ok := assign.Lhs[0].(*ast.SelectorExpr)
	if !ok {
		return failure()
	}
	w := &typedIRFieldStoreSource{e: e, pkg: pkg, b: b, cursor: e.instructionIndex - 1}
	field, parent, record, ok := w.field(lhs, i.Places[0], e.instructionIndex)
	if !ok {
		return failure()
	}
	bt, ok := e.memoryValueType(parent.Base)
	rt, rOK := e.memoryValueType(i.Inputs[0])
	if !ok || !rOK || rt != field.Type {
		return failure()
	}
	// The original lowerer samples the LHS address operands before the
	// RHS; both old and new Store consume them afterwards. These exact
	// simple value chains cannot call, rebind a sampled variable, or
	// introduce the separate bare-LHS side-effectful RHS order issue.
	if !w.value(assign.Rhs[0], i.Inputs[0], rt, typedIRFieldStoreSink{row: e.instructionIndex}, true, true) ||
		!w.value(lhs.X, parent.Base, bt, typedIRFieldStoreSink{place: parent.ID}, true, false) {
		return failure()
	}
	return field, parent, record, true
}

func (e irRustEmitter) memoryImmediateFieldStore(i IRInstr, old string) (string, bool) {
	plan := e.immediateFieldStores
	if plan == nil || plan.program != e.p || e.fn == nil || len(i.Places) != 1 || i.Places[0] == 0 || int(i.Places[0]) >= len(e.fn.Places) ||
		e.fn.Places[i.Places[0]].Kind != IRPlaceField || !e.memoryUsesPlaces() || !typedIRImmediateFieldStoreOrdinary(e) {
		return "", false
	}
	field, parent, record, ok := typedIRImmediateFieldStoreSource(e, i)
	if !ok {
		return "", false
	}
	idx := field.Field[0]
	name := e.memoryFieldName(idx, record.Fields[idx].Name)
	if !typedIRImmediateFieldReadName.MatchString(name) {
		return "", false
	}
	ptr := "(" + e.value(parent.Base) + ").deref_place()"
	rhs := "(" + e.value(i.Inputs[0]) + ").clone()"
	legacy := fmt.Sprintf("((%s).field(%d, |v| &v.%s, |v| &mut v.%s)).store(%s);\n", ptr, idx, name, name, rhs)
	if legacy != old {
		return "", false
	}
	plan.used++
	return "(" + ptr + ").write_field_value(|v| &mut v." + name + ", " + rhs + ");\n", true
}

var typedIRImmediateFieldStoreRow = regexp.MustCompile(`(?m)^\(\(t_[0-9]+\)\.deref_place\(\)\)\.write_field_value\(\|v\| &mut v\.f_[0-9]+_g_[A-Za-z0-9_]+, \(t_[0-9]+\)\.clone\(\)\);$`)

func (s *typedIRImmediateFieldStorePlan) finish(out map[string][]byte) error {
	if s == nil {
		return nil
	}
	actual := 0
	for path, body := range out {
		if strings.HasSuffix(path, ".rs") && path != "src/go_memory.rs" {
			actual += len(typedIRImmediateFieldStoreRow.FindAllIndex(body, -1))
		}
	}
	if actual != s.used {
		return fmt.Errorf("different final immediate pointer-field Store census")
	}
	if actual == 0 {
		return nil
	}
	runtime, ok := typedIRImmediateFieldStoreRuntime(string(out["src/go_memory.rs"]))
	if !ok {
		return fmt.Errorf("different exact predecessor for immediate pointer-field Store runtime")
	}
	out["src/go_memory.rs"] = []byte(runtime)
	return nil
}
