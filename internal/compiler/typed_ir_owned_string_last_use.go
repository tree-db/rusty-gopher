package compiler

// Checked source/IR theorem and exact ordinary physical row transaction
// for the two independent
// owned immutable-string transfers proposed by the historical H2D hand
// experiment. The transaction may move only the exact selected owned
// value after the existing stock provider has rendered its original
// checked row. No stock/provider/runtime authority is acquired here.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

type typedIRLastUseStringProof struct {
	p                  *IRProgram
	q                  *typedIRInterfacePlanner
	b                  *typedIRInstanceBindings
	owner              *typedIRNumErrorOwner
	nativeProof        *typedIRNativeReturnProof
	nativeReceipt      *typedIRNativeReturnReceipt
	nativeContract     *typedIRNativeReturnedFamilyContract
	returned           *ast.ReturnStmt
	f                  *IRFunction
	src                *Package
	inst               *typedIRInstance
	call               *ast.CallExpr
	argument           *ast.Ident
	object             *types.Var
	slot               IRSymbolID
	value              IRValueID
	producer, consumer typedIRStaticCallablePosition
	load, callOp       IRInstr
	place              IRPlace
	sourceDigest       string
}
type typedIRLastUseStringFormalProof struct {
	sample        *typedIRLastUseStringProof
	formalOrdinal int
	legacy        string
}

// Source authority does not require the stock-free ordinary pointer/field
// gate: an actual already prepared stock call may have legitimate startup
// owners. No new stock/startup authority is obtained by this theorem.
func typedIRLastUseStringFrame(e irRustEmitter) (*Package, *typedIRInstance, bool) {
	p, q, f := e.p, e.interfaces, e.fn
	if p == nil || q == nil || f == nil || p.Compiler == nil || p.Entry == 0 || len(p.TestRoots) != 0 ||
		p.IntBits != 64 || p.StockProfile == nil || p.StockProfile.GoVersion != "go1.26.3" ||
		p.StockProfile.GoOS != "linux" || p.StockProfile.GoArch != "amd64" || p.StockProfile.GoAMD64 != "v1" ||
		p.StockProfile.GoFlags != "" || p.StockProfile.GoExperiment != "" ||
		p.archiveSource != nil || p.ownedV7 != nil || p.pureSDKDiagnostic != nil || p.exampleSourceProofMode || p.exampleSourceRoot != nil || p.exampleCapture != nil ||
		p.Compiler.typedIRReadableLocals || p.Compiler.typedIRReadableModules ||
		p.Compiler.heapProfileName != "" || p.Compiler.heapClasses != "" ||
		!typedIRNativeReturnedOrdinaryProfile(p) ||
		q.program != p || q.inventoryPending || q.familyBindings == nil || q.familyBindings.Program != p ||
		q.familyBindings.Graph == nil || q.stock == nil || !q.stock.matches(p, q) ||
		q.stock.bindings != q.familyBindings || len(p.Functions) > 128 ||
		e.localTemplate != nil || e.readableSSA != nil || e.readableSlots != nil || e.sharedPointers != nil ||
		e.frozenArrays != nil || e.sharedScalarArrays != nil || e.recursiveSlices != nil || e.recursiveCallables != nil ||
		e.complexScalars || e.recoverPlan != nil || e.fmtRecovery != nil || e.negativeShift != nil ||
		e.byteRegion != nil || e.archiveLibrary != nil || e.archiveRunnable != nil ||
		e.privateAppend != nil || e.privateAppendPhases != nil || e.ordinaryResource != nil ||
		e.focusedLocalFragment != nil || e.focusedEndianAppend != nil || e.focusedEndianRead != nil ||
		e.focusedScalarStock != nil || e.focusedFunctionClosure != nil || e.focusedMethodBinarySearch != nil ||
		e.focusedClosureNilPredicate != nil || e.focusedRootCutFragment != nil ||
		e.parentHeader || e.ordinaryRegion || e.compoundChannelBox || e.regionProof != nil ||
		f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f ||
		f.Instance == 0 || f.Receiver != 0 || f.Closure != 0 || f.InitOwner || f.ManualAdapter != 0 ||
		f.localResource != nil || f.RangeDeferOwner != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		f.Decl == nil || f.Decl.Name == nil || f.Body == nil || f.Decl.Body != f.Body ||
		e.functionHasDefer() || f.Entry != 1 || len(f.Blocks) != 2 || f.Blocks[1].ID != 1 ||
		f.Blocks[1].Term.Kind != IRReturn || f.Blocks[1].Term.UseResultSlots || len(f.Blocks[1].Term.Targets) != 0 ||
		len(f.Blocks[1].Instrs) != 4 || len(f.Values) > 8192 || len(f.Places) > 8192 ||
		p.checkSourceSnapshot() != nil || verifyTypedIR(p) != nil || len(p.Compiler.files) != 0 {
		return nil, nil, false
	}
	b := q.familyBindings
	src, inst, roots := typedIRMethodSiteSourceRoots(b, f)
	if src == nil || src.Type == nil || src.Info == nil || inst == nil || inst.ID != f.Instance || inst.External || inst.InitOwner ||
		inst.Origin == nil || inst.Signature == nil || inst.Decl != f.Decl || inst.constantEarlyReturn != nil ||
		len(inst.Args) != 0 || b.functions[f.Instance] != f.Symbol || src.Info.Defs[f.Decl.Name] != inst.Origin ||
		p.Symbols[f.Symbol].Object != inst.Origin || len(roots) != 1 || roots[0] != f.Body ||
		f.Signature == 0 || int(f.Signature) >= len(p.Types) || !types.Identical(p.Types[f.Signature].Go, inst.Signature) {
		return nil, nil, false
	}
	sig, ok := inst.Origin.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		!types.Identical(sig, inst.Signature) || sig.Params().Len() != len(f.Params) {
		return nil, nil, false
	}
	valid := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.RangeStmt, *ast.ForStmt, *ast.IfStmt,
			*ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt, *ast.BranchStmt, *ast.LabeledStmt:
			valid = false
			return false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				valid = false
				return false
			}
		}
		return true
	})
	if !valid {
		return nil, nil, false
	}
	return src, inst, true
}

// Count *all* physical SSA references in the actual selected frame.
// The ordinal is pinned separately: a sole logical use in a different
// operand, Place root/index, callee, select or terminal is not this use.
func typedIRLastUseStringSoleOperand(f *IRFunction, v IRValueID, producer, consumer typedIRStaticCallablePosition, ordinal int) bool {
	if f == nil || v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v ||
		producer.block != consumer.block || producer.index >= consumer.index || ordinal < 0 {
		return false
	}
	defs, uses := 0, 0
	for _, block := range f.Blocks[1:] {
		for at, i := range block.Instrs {
			if i.Op == IRAddress || i.Op == IRDefer || i.Op == IRGo || i.Op == IRGoMethod || i.Op == IRGoClosure || i.Op == IRGoIndirect {
				return false
			}
			for _, x := range i.Results {
				if x == v {
					defs++
					if block.ID != producer.block || at != producer.index {
						return false
					}
				}
			}
			for j, x := range i.Inputs {
				if x == v {
					uses++
					if block.ID != consumer.block || at != consumer.index || j != ordinal {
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
		if pl.Base == v || pl.Index == v {
			return false
		}
	}
	return defs == 1 && uses == 1
}
func typedIRLastUseStringDirectType(e irRustEmitter, t IRTypeID) bool {
	if t == 0 || int(t) >= len(e.p.Types) {
		return false
	}
	row := e.p.Types[t]
	if row.ID != t || row.Go != types.Typ[types.String] || row.Kind != IRTypeBasic {
		return false
	}
	rust, err := e.rustType(t)
	return err == nil && rust == "Vec<u8>"
}

// Generic sole-owned-SSA theorem, first actual consumer limited to existing
// authenticated NumError ParseUint. This consumer owns the whole Vec and
// moves that same input into the real NumError record on a first fault.
// Type/ownership cannot be admitted by a supplied name or boolean.
func typedIRLastUseOwnedStringSSA(e irRustEmitter, call IRInstr, ordinal int) *typedIRLastUseStringProof {
	p, q, f := e.p, e.interfaces, e.fn
	if p == nil || q == nil || f == nil || ordinal != 0 || !typedIRNumErrorTupleDirectCall(call) || call.Token != 0 || call.BoundMask != 0 || call.Index != 0 || call.Constant != nil || len(call.CompositeKeys) != 0 || len(call.Inputs) != 3 || len(call.Results) != 2 || call.Results[0] == 0 || call.Results[1] == 0 || call.Results[0] == call.Results[1] || e.block == 0 ||
		int(e.block) >= len(f.Blocks) || f.Blocks[e.block].ID != e.block || e.instructionIndex < 0 ||
		e.instructionIndex >= len(f.Blocks[e.block].Instrs) || !reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex], call) {
		return nil
	}
	o := q.nativeNumError
	if o == nil || o.q != q || o.stockTxn == nil || q.stock != o.stockTxn || o.parse == nil || o.stock == nil ||
		o.box == nil || o.box.Dynamic == nil || o.symbol(call.Symbol) != o.parse {
		return nil
	}
	src, inst, ok := typedIRLastUseStringFrame(e)
	if !ok || !o.owns(p, src.Type, o.stock) || !q.ownsStandardImport(src.Type, o.stock) ||
		checkTypedIRStockExternalInstance(p, q.familyBindings, call) != nil || o.checkCall(f, call) != nil {
		return nil
	}
	var c *ast.CallExpr
	count := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if a, ok := n.(*ast.CallExpr); ok && p.SpanNode(a) == call.Span {
			c = a
			count++
		}
		return true
	})
	if count != 1 || c == nil || len(c.Args) != 3 || c.Ellipsis.IsValid() || !typedIRNumErrorTupleSourceSelector(src, c, o.parse) {
		return nil
	}
	edge, ok := q.familyBindings.Graph.Resolve(f.Instance, c.Fun)
	if !ok || edge.Kind != typedIRDirectFunction || edge.Instance != call.Instance || edge.Origin != o.parse || edge.Signature == nil || !types.Identical(edge.Signature, o.parse.Type()) ||
		call.Symbol == 0 || int(call.Symbol) >= len(p.Symbols) || !p.Symbols[call.Symbol].External {
		return nil
	}
	// First tier is precisely the direct returned native-family wrapper.
	// Do not infer a claim for a discarded or unrelated returned result.
	if len(f.Body.List) != 1 {
		return nil
	}
	ret, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 || ret.Results[0] != c || !reflect.DeepEqual(f.Blocks[e.block].Term.Inputs, call.Results) {
		return nil
	}
	native := q.nativeReturned
	if native == nil || native.q != q || native.bindings != q.familyBindings || q.nativeReturnBuilding || q.inventoryPending {
		return nil
	}
	site := typedIRNativeReturnSite{function: f, result: call.Results[1]}
	receipt := native.sites[site]
	contract := native.byDeclaration[typedIRNativeReturnDeclaration{fn: o.parse, ordinal: 1}]
	if receipt == nil || contract == nil || receipt.site != site || receipt.ordinal != 1 || receipt.source != src.Type || receipt.contract != contract || !reflect.DeepEqual(receipt.actual, call) {
		return nil
	}
	provider, ok := contract.provider.(*typedIRNumErrorReturnFamily)
	if !ok || provider == nil || provider.owner == nil || provider.origin != o.parse || provider.owner.q != q || provider.revalidateProducer(q.stock, src.Type, f, call, 1) != nil {
		return nil
	}
	// Both are existing retained indexes, not newly synthesized authority.
	rc, cc := 0, 0
	for _, r := range native.receipts {
		if r == receipt {
			rc++
		}
	}
	for _, x := range native.contracts {
		if x == contract {
			cc++
		}
	}
	if rc != 1 || cc != 1 {
		return nil
	}
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || src.Info.Selections[sel] != nil || src.Info.Uses[sel.Sel] != o.parse {
		return nil
	}
	name, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := src.Info.Uses[name].(*types.PkgName)
	if !ok || pkg.Imported() != o.stock || !typedIRPrivatePointerLocalLexical(src, name, pkg) {
		return nil
	}
	arg, ok := c.Args[0].(*ast.Ident)
	if !ok {
		return nil
	}
	obj, ok := src.Info.Uses[arg].(*types.Var)
	if !ok || obj.Type() != types.Typ[types.String] || !typedIRPrivatePointerLocalLexical(src, arg, obj) {
		return nil
	}
	slot := q.familyBindings.locals[f.Instance][obj]
	if slot == 0 || int(slot) >= len(p.Symbols) {
		return nil
	}
	sym := p.Symbols[slot]
	if sym.ID != slot || sym.Object != obj || sym.Kind != IRSymbolVar || sym.Global || sym.External || sym.Package != f.Package ||
		!typedIRLastUseStringDirectType(e, sym.Type) {
		return nil
	}
	placed := false
	for _, id := range append(append([]IRSymbolID(nil), f.Params...), f.Locals...) {
		if id == slot {
			if placed {
				return nil
			}
			placed = true
		}
	}
	if !placed {
		return nil
	}
	use := typedIRStaticCallablePosition{e.block, e.instructionIndex}
	var prod typedIRStaticCallablePosition
	var load IRInstr
	previous := -1
	for j, v := range call.Inputs {
		if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Span != p.SpanNode(c.Args[j]) {
			return nil
		}
		pos := -1
		for at, op := range f.Blocks[e.block].Instrs {
			for _, out := range op.Results {
				if out == v {
					if pos != -1 {
						return nil
					}
					pos = at
				}
			}
		}
		if pos <= previous || pos >= use.index || pos != j {
			return nil
		}
		previous = pos
		if j == ordinal {
			prod = typedIRStaticCallablePosition{e.block, pos}
			load = f.Blocks[e.block].Instrs[pos]
			continue
		}
		// The initial direct wrapper tier accepts any proved literal integer
		// argument pair; do not move across an opaque argument producer.
		literal, ok := c.Args[j].(*ast.BasicLit)
		if !ok || literal.Kind != token.INT {
			return nil
		}
		tv := src.Info.Types[literal]
		op := f.Blocks[e.block].Instrs[pos]
		if tv.Value == nil || tv.Value.Kind() != constant.Int || op.Op != IRConst || !typedIRNumErrorPrintfPlain(op) ||
			len(op.Inputs) != 0 || len(op.Places) != 0 || len(op.Results) != 1 || op.Results[0] != v || op.Index != 0 || len(op.CompositeKeys) != 0 ||
			op.Span != p.SpanNode(literal) || op.Constant == nil || op.Constant.Kind() != constant.Int || !constant.Compare(op.Constant, token.EQL, tv.Value) ||
			!typedIRNumErrorTupleType(p, f, v, types.Typ[types.Int]) || typedIRNumErrorPrintfUses(f, v) != 1 {
			return nil
		}
	}
	if use.index != 3 || previous != 2 {
		return nil
	}
	v := call.Inputs[0]
	if load.Op != IRLoad || len(load.Inputs) != 0 || len(load.Results) != 1 || load.Results[0] != v ||
		len(load.Places) != 1 || load.Type != sym.Type || f.Values[v].Type != sym.Type || load.Span != p.SpanNode(arg) ||
		!typedIRFieldStoreNoExtras(load) || !typedIRLastUseStringSoleOperand(f, v, prod, use, ordinal) {
		return nil
	}
	id := load.Places[0]
	if id == 0 || int(id) >= len(f.Places) {
		return nil
	}
	pl := f.Places[id]
	if pl.ID != id || pl.Kind != IRPlaceSymbol || pl.Type != sym.Type || pl.Symbol != slot || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 ||
		pl.Span != load.Span {
		return nil
	}
	refs := 0
	for _, op := range f.Blocks[e.block].Instrs {
		for _, x := range op.Places {
			if x == id {
				refs++
			}
		}
	}
	if refs != 1 {
		return nil
	}
	for _, x := range f.Places[1:] {
		if x.Parent == id {
			return nil
		}
	}
	if f.File == 0 || int(f.File) >= len(p.Files) || p.Files[f.File].Source == nil {
		return nil
	}
	return &typedIRLastUseStringProof{p: p, q: q, b: q.familyBindings, owner: o, nativeProof: native, nativeReceipt: receipt, nativeContract: contract, returned: ret, f: f, src: src, inst: inst,
		call: c, argument: arg, object: obj, slot: slot, value: v, producer: prod, consumer: use,
		load: typedIRInterfaceInventoryCloneInstruction(load), callOp: typedIRInterfaceInventoryCloneInstruction(call), place: pl,
		sourceDigest: typedIRManualDigest(p.Files[f.File].Source)}
}

// Stronger independent lexical-formal theorem. An owned SSA sample can
// be transferred even if its source formal remains logically live; this
// second proof alone would authorize movement of the private formal.
func typedIRLastUseOwnedStringFormal(e irRustEmitter, s *typedIRLastUseStringProof) *typedIRLastUseStringFormalProof {
	if s == nil || s.f != e.fn || s.p != e.p || s.q != e.interfaces {
		return nil
	}
	fresh := typedIRLastUseOwnedStringSSA(e, s.callOp, 0)
	if fresh == nil || !reflect.DeepEqual(fresh, s) {
		return nil
	}
	f, p, b := s.f, s.p, s.b
	sig, ok := s.inst.Origin.Type().(*types.Signature)
	if !ok {
		return nil
	}
	formal := -1
	for j, id := range f.Params {
		if id == s.slot {
			if formal != -1 || sig.Params().At(j) != s.object {
				return nil
			}
			formal = j
		}
	}
	if formal < 0 {
		return nil
	}
	uses := 0
	valid := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && s.src.Info.Uses[id] == s.object {
			uses++
			if id != s.argument || !typedIRPrivatePointerLocalLexical(s.src, id, s.object) {
				valid = false
			}
		}
		return valid
	})
	if !valid || uses != 1 {
		return nil
	}
	for _, m := range b.Graph.captured {
		if m[s.object] {
			return nil
		}
	}
	for _, frame := range p.Functions {
		if frame == nil || frame.Receiver == s.slot {
			return nil
		}
		for _, group := range [][]IRSymbolID{frame.Params, frame.Results, frame.Locals, frame.Captures, frame.CapturedCells} {
			for _, id := range group {
				if id == s.slot && frame != f {
					return nil
				}
			}
		}
		if frame == f {
			for _, group := range [][]IRSymbolID{frame.Results, frame.Locals, frame.Captures, frame.CapturedCells} {
				for _, id := range group {
					if id == s.slot {
						return nil
					}
				}
			}
		}
		for _, pl := range frame.Places[1:] {
			if pl.Symbol == s.slot && (frame != f || pl.ID != s.place.ID) {
				return nil
			}
		}
		for _, blk := range frame.Blocks[1:] {
			for _, op := range blk.Instrs {
				if op.Symbol == s.slot {
					return nil
				}
			}
		}
	}
	// The existing emitter itself must resolve this source as the private
	// direct owned string local, not a Place/captured/shared slot or other
	// carrier. This comparison is corroboration, not source authority.
	local := e
	local.block = s.producer.block
	local.instructionIndex = s.producer.index
	expr, err := local.load(s.place.ID)
	if err != nil || expr != local.local(s.slot)+".clone()" {
		return nil
	}
	return &typedIRLastUseStringFormalProof{sample: s, formalOrdinal: formal, legacy: expr}
}

// A selected frame only owns two exact ordinary emitted rows. The normal
// instruction renderer, including the existing prepared stock provider,
// runs first. No replacement is used unless all expected rows and the fresh
// source/physical proof rejoin. The final reversible splice occurs before
// any ordinary source-map/body ownership capture sees the function.
type typedIRLastUseStringPhysicalRow struct {
	start, end int
	old, new   string
}
type typedIRLastUseStringEmission struct {
	sample     *typedIRLastUseStringProof
	formal     *typedIRLastUseStringFormalProof
	load, call typedIRLastUseStringPhysicalRow
}

func typedIRLastUseStringEmissionScope(e irRustEmitter) bool {
	return e.ownedStringLastUseEnabled && e.p != nil && e.fn != nil && e.interfaces != nil && e.interfaces.nativeNumError != nil &&
		e.identityPaths == nil && e.projectedArrayReads == nil && e.recoverInterfaceEmission == nil && e.readonlyPointerFormals == nil &&
		e.privatePointerLocals == nil && e.privateCallableLocals == nil
}

func prepareTypedIRLastUseStringEmission(e irRustEmitter) *typedIRLastUseStringEmission {
	if !typedIRLastUseStringEmissionScope(e) || len(e.fn.Blocks) != 2 || len(e.fn.Blocks[1].Instrs) != 4 {
		return nil
	}
	e.block, e.instructionIndex = e.fn.Blocks[1].ID, 3
	call := e.fn.Blocks[1].Instrs[3]
	if call.Op != IRCall {
		return nil
	}
	s := typedIRLastUseOwnedStringSSA(e, call, 0)
	if s == nil {
		return nil
	}
	f := typedIRLastUseOwnedStringFormal(e, s)
	return &typedIRLastUseStringEmission{sample: s, formal: f,
		load: typedIRLastUseStringPhysicalRow{start: -1, end: -1}, call: typedIRLastUseStringPhysicalRow{start: -1, end: -1}}
}

func (r *typedIRLastUseStringEmission) recheck(e irRustEmitter) bool {
	if r == nil || r.sample == nil || !typedIRLastUseStringEmissionScope(e) || e.fn != r.sample.f {
		return false
	}
	s := r.sample
	e.block, e.instructionIndex = s.consumer.block, s.consumer.index
	fresh := typedIRLastUseOwnedStringSSA(e, s.callOp, 0)
	return fresh != nil && reflect.DeepEqual(fresh, s) && reflect.DeepEqual(typedIRLastUseOwnedStringFormal(e, fresh), r.formal)
}

func (r *typedIRLastUseStringEmission) record(e irRustEmitter, i IRInstr, start int, x string) error {
	if r == nil {
		return nil
	}
	s := r.sample
	if s == nil || e.fn != s.f || start < 0 {
		return fmt.Errorf("different owned string emission frame")
	}
	pos := typedIRStaticCallablePosition{e.block, e.instructionIndex}
	if pos == s.producer && r.formal != nil {
		old := e.value(s.value) + " = " + r.formal.legacy + ";\n"
		if r.load.start != -1 || !reflect.DeepEqual(i, s.load) || x != old || r.formal.legacy != e.local(s.slot)+".clone()" {
			return fmt.Errorf("different actual owned string formal row")
		}
		r.load = typedIRLastUseStringPhysicalRow{start: start, end: start + len(x), old: x, new: e.value(s.value) + " = std::mem::take(&mut " + e.local(s.slot) + ");\n"}
		return nil
	}
	if pos != s.consumer {
		return nil
	}
	if r.call.start != -1 || !reflect.DeepEqual(i, s.callOp) || !r.recheck(e) {
		return fmt.Errorf("different actual owned string consumer proof")
	}
	// The original ordinary renderer has just validated the actual
	// stock provider and emitted this instruction. Independently repeat
	// its exact row production on the same sealed, no-recovery stock
	// owner. No other provider, runtime, or call effect is substituted.
	beforeTypes := len(e.p.Types)
	code, handled, err := e.numErrorInstruction(i)
	if err != nil {
		return err
	}
	if !handled || len(e.p.Types) != beforeTypes || x != code+"\n" {
		return fmt.Errorf("different actual owned string stock row")
	}
	needle := "let input=(" + e.value(s.value) + ").clone();"
	prefix := "{ let (number,error)={ " + needle
	if !strings.HasPrefix(x, prefix) || strings.Count(x, needle) != 1 || !strings.HasSuffix(x, "; }\n") {
		return fmt.Errorf("different actual owned string stock input")
	}
	replacement := "let input=std::mem::take(&mut " + e.value(s.value) + ");"
	if strings.Contains(x, replacement) {
		return fmt.Errorf("duplicate actual owned string transfer")
	}
	r.call = typedIRLastUseStringPhysicalRow{start: start, end: start + len(x), old: x, new: strings.Replace(x, needle, replacement, 1)}
	return nil
}

func (r *typedIRLastUseStringEmission) finish(e irRustEmitter, raw string) (string, error) {
	if r == nil {
		return raw, nil
	}
	if !r.recheck(e) {
		return "", fmt.Errorf("different final owned string source/IR proof")
	}
	rows := []typedIRLastUseStringPhysicalRow{}
	if r.formal != nil {
		rows = append(rows, r.load)
	} else if r.load.start != -1 {
		return "", fmt.Errorf("unexpected owned string formal row")
	}
	rows = append(rows, r.call)
	previous := 0
	for _, row := range rows {
		if row.start < previous || row.end <= row.start || row.end > len(raw) || row.old == "" || row.new == "" ||
			row.old == row.new || raw[row.start:row.end] != row.old || strings.Count(raw, row.old) != 1 || strings.Contains(raw, row.new) {
			return "", fmt.Errorf("different final owned string physical row")
		}
		previous = row.end
	}
	result := raw
	for j := len(rows) - 1; j >= 0; j-- {
		row := rows[j]
		result = result[:row.start] + row.new + result[row.end:]
	}
	inverse := result
	// Reverse in source order, so restored offsets are again the actual
	// original offsets. This is not a pattern-based general text rewrite.
	for _, row := range rows {
		end := row.start + len(row.new)
		if end > len(inverse) || inverse[row.start:end] != row.new {
			return "", fmt.Errorf("different owned string splice inverse")
		}
		inverse = inverse[:row.start] + row.old + inverse[end:]
	}
	if inverse != raw {
		return "", fmt.Errorf("owned string splice changed ordinary body outside its rows")
	}
	return result, nil
}
