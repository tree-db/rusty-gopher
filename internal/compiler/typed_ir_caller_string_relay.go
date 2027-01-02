package compiler

// Ordinary direct source-call value ownership. A moves a sole sampled string
// SSA into the already owned by-value local-function ABI. B independently
// forwards a private fresh lexical string Place without observing its
// transient store/load. No provider, stock, runtime or source authority.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

type typedIRCallerStringRelayStage uint8

const (
	typedIRCallerStringRelayCall typedIRCallerStringRelayStage = iota + 1
	typedIRCallerStringRelayBoth
)

type typedIRCallerStringRelayLocal struct {
	declaration                     *ast.AssignStmt
	definition                      *ast.Ident
	rhs                             ast.Expr
	value                           IRValueID
	declare, store, sample          IRInstr
	declarePos, storePos, samplePos typedIRStaticCallablePosition
	storePlace                      IRPlace
}
type typedIRCallerStringRelaySite struct {
	p                  *IRProgram
	q                  *typedIRInterfacePlanner
	frame, callee      *IRFunction
	src                *Package
	instance, target   *typedIRInstance
	sourceCall         *ast.CallExpr
	argument           *ast.Ident
	object             *types.Var
	statement          ast.Stmt
	slot               IRSymbolID
	value              IRValueID
	consumer, producer typedIRStaticCallablePosition
	call, load         IRInstr
	place              IRPlace
	sourceDigest       string
	relay              *typedIRCallerStringRelayLocal
}

func typedIRCallerStringRelayFrame(e irRustEmitter) (*Package, *typedIRInstance, bool) {
	p, q, f := e.p, e.interfaces, e.fn
	if p == nil || q == nil || f == nil || p.Compiler == nil || p.Entry == 0 || len(p.TestRoots) != 0 ||
		p.IntBits != 64 || p.StockProfile == nil || p.StockProfile.GoVersion != "go1.26.3" ||
		p.StockProfile.GoOS != "linux" || p.StockProfile.GoArch != "amd64" || p.StockProfile.GoAMD64 != "v1" ||
		p.StockProfile.GoFlags != "" || p.StockProfile.GoExperiment != "" || !typedIRNativeReturnedOrdinaryProfile(p) ||
		p.archiveSource != nil || p.ownedV7 != nil || p.pureSDKDiagnostic != nil || p.exampleSourceProofMode || p.exampleSourceRoot != nil || p.exampleCapture != nil ||
		p.Compiler.typedIRReadableLocals || p.Compiler.typedIRReadableModules || p.Compiler.heapProfileName != "" || p.Compiler.heapClasses != "" ||
		q.program != p || q.inventoryPending || q.nativeReturnBuilding || q.processStreams != nil || q.familyBindings == nil || q.familyBindings.Program != p ||
		q.familyBindings.Graph == nil || q.stock == nil || !q.stock.matches(p, q) || q.stock.bindings != q.familyBindings || len(p.Functions) > 128 ||
		e.identityPaths != nil || e.projectedArrayReads != nil || e.byteRegion != nil || e.byteSkip != nil || (e.byteCapture != nil && e.byteCapture.owner == f) || e.recoverInterfaceEmission != nil ||
		e.readonlyPointerFormals != nil || e.privatePointerLocals != nil || e.privateCallableLocals != nil || e.localTemplate != nil ||
		e.readableSSA != nil || e.readableSlots != nil || e.sharedPointers != nil || e.frozenArrays != nil || e.sharedScalarArrays != nil ||
		e.recursiveSlices != nil || e.recursiveCallables != nil || e.complexScalars || e.recoverPlan != nil || e.fmtRecovery != nil || e.negativeShift != nil ||
		e.archiveLibrary != nil || e.archiveRunnable != nil || e.privateAppend != nil || e.privateAppendPhases != nil || e.ordinaryResource != nil ||
		e.focusedLocalFragment != nil || e.focusedMethodBinarySearch != nil || e.focusedEndianAppend != nil || e.focusedEndianRead != nil ||
		e.focusedScalarStock != nil || e.focusedFunctionClosure != nil || e.focusedClosureNilPredicate != nil || e.focusedRootCutFragment != nil ||
		e.parentHeader || e.ordinaryRegion || e.compoundChannelBox || e.regionProof != nil ||
		f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f || f.Instance == 0 || f.Receiver != 0 || f.Closure != 0 ||
		f.InitOwner || f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		f.Decl == nil || f.Decl.Name == nil || f.Body == nil || f.Decl.Body != f.Body || f.Entry == 0 || len(f.Blocks) > 128 ||
		len(f.Values) > 8192 || len(f.Places) > 8192 || e.functionHasDefer() ||
		p.checkSourceSnapshot() != nil || verifyTypedIR(p) != nil || len(p.Compiler.files) != 0 {
		return nil, nil, false
	}
	b := q.familyBindings
	g := b.Graph
	if g.constantEarlyReturnProgram != p || !g.constantEarlyReturnOrdinaryGraph() || g.expanded != len(g.instances) {
		return nil, nil, false
	}
	src, inst, roots := typedIRMethodSiteSourceRoots(b, f)
	if src == nil || src.Type == nil || src.Info == nil || inst == nil || inst.ID != f.Instance || inst.External || inst.InitOwner ||
		inst.Origin == nil || inst.Signature == nil || inst.Decl != f.Decl || inst.Manual != nil || inst.LocalResource != nil || inst.constantEarlyReturn != nil ||
		len(inst.Args) != 0 || b.functions[f.Instance] != f.Symbol || src.Info.Defs[f.Decl.Name] != inst.Origin ||
		p.Symbols[f.Symbol].Object != inst.Origin || len(roots) != 1 || roots[0] != f.Body ||
		f.Signature == 0 || int(f.Signature) >= len(p.Types) || !types.Identical(p.Types[f.Signature].Go, inst.Signature) {
		return nil, nil, false
	}
	sig, ok := inst.Origin.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || !types.Identical(sig, inst.Signature) {
		return nil, nil, false
	}
	if f.File == 0 || int(f.File) >= len(p.Files) || len(p.Files[f.File].Source) == 0 {
		return nil, nil, false
	}
	// The initial tier handles branches but not loops, goto, deferred or
	// concurrent execution. A direct sample/call must execute in one block.
	valid := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.RangeStmt, *ast.ForStmt, *ast.SelectStmt, *ast.BranchStmt, *ast.LabeledStmt:
			valid = false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				valid = false
			}
		}
		return valid
	})
	if !valid {
		return nil, nil, false
	}
	// No backedge is admitted even in a copied verifier-valid CFG.
	visiting, done := map[IRBlockID]bool{}, map[IRBlockID]bool{}
	var visit func(IRBlockID) bool
	visit = func(id IRBlockID) bool {
		if id == 0 || int(id) >= len(f.Blocks) || f.Blocks[id].ID != id || visiting[id] {
			return false
		}
		if done[id] {
			return true
		}
		visiting[id] = true
		for _, to := range f.Blocks[id].Term.Targets {
			if !visit(to) {
				return false
			}
		}
		visiting[id] = false
		done[id] = true
		return true
	}
	if !visit(f.Entry) {
		return nil, nil, false
	}
	for _, blk := range f.Blocks[1:] {
		for _, op := range blk.Instrs {
			switch op.Op {
			case IRGo, IRGoMethod, IRGoClosure, IRGoIndirect, IRDefer, IRChanSend, IRChanRecv, IRSelectReady, IRSelectChoose, IRSelectDeadlock, IRSelectCommit:
				return nil, nil, false
			}
		}
	}
	return src, inst, true
}
func typedIRCallerStringRelayRawIdent(p *IRProgram, id *ast.Ident) bool {
	if id == nil {
		return false
	}
	s := p.SpanNode(id)
	return s.File != 0 && int(s.File) < len(p.Files) && s.Start >= 0 && s.End > s.Start && s.End <= len(p.Files[s.File].Source) &&
		string(p.Files[s.File].Source[s.Start:s.End]) == id.Name
}
func typedIRCallerStringRelayCallStmt(f *IRFunction, c *ast.CallExpr) (ast.Stmt, *ast.BlockStmt, int) {
	var stmt ast.Stmt
	var owner *ast.BlockStmt
	ordinal := -1
	count := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		block, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		for j, s := range block.List {
			same := false
			switch x := s.(type) {
			case *ast.AssignStmt:
				same = len(x.Rhs) == 1 && x.Rhs[0] == c
			case *ast.ReturnStmt:
				same = len(x.Results) == 1 && x.Results[0] == c
			case *ast.ExprStmt:
				same = x.X == c
			}
			if same {
				count++
				stmt = s
				owner = block
				ordinal = j
			}
		}
		return true
	})
	if count != 1 {
		return nil, nil, -1
	}
	return stmt, owner, ordinal
}
func typedIRCallerStringRelayPlace(e irRustEmitter, id IRPlaceID, slot IRSymbolID, t IRTypeID, sp IRSpan) (IRPlace, bool) {
	f := e.fn
	if id == 0 || int(id) >= len(f.Places) {
		return IRPlace{}, false
	}
	p := f.Places[id]
	return p, p.ID == id && p.Kind == IRPlaceSymbol && p.Type == t && p.Symbol == slot && p.Parent == 0 && p.Base == 0 && p.Index == 0 && len(p.Field) == 0 && p.Span == sp
}
func typedIRCallerStringRelayProof(e irRustEmitter, call IRInstr) *typedIRCallerStringRelaySite {
	p, q, f := e.p, e.interfaces, e.fn
	if p == nil || q == nil || f == nil || !typedIRNumErrorTupleDirectCall(call) || call.Token != 0 || call.BoundMask != 0 || call.Index != 0 || call.Constant != nil || len(call.CompositeKeys) != 0 ||
		len(call.Inputs) != 1 || e.block == 0 || int(e.block) >= len(f.Blocks) || f.Blocks[e.block].ID != e.block || e.instructionIndex < 1 ||
		e.instructionIndex >= len(f.Blocks[e.block].Instrs) || !reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex], call) {
		return nil
	}
	src, inst, ok := typedIRCallerStringRelayFrame(e)
	if !ok {
		return nil
	}
	b := q.familyBindings
	g := b.Graph
	target := g.Instance(call.Instance)
	if target == nil || target.ID != call.Instance || target.External || target.InitOwner || target.Origin == nil || target.Signature == nil || target.Package == nil || target.Package.Type == nil || target.Package.Info == nil ||
		target.Decl == nil || target.Decl.Name == nil || target.Decl.Body == nil || target.Manual != nil || target.LocalResource != nil || target.constantEarlyReturn != nil ||
		len(target.Args) != 0 || b.functions[call.Instance] != call.Symbol || int(call.Symbol) >= len(p.Symbols) || target.Origin.Origin() != target.Origin ||
		target.Origin.Pkg() != target.Package.Type || target.Package.Type.Scope().Lookup(target.Origin.Name()) != target.Origin ||
		target.Package.Info.Defs[target.Decl.Name] != target.Origin || g.decls[target.Origin] != (typedIRDeclaration{p: target.Package, decl: target.Decl}) ||
		len(g.byOrigin[target.Origin]) != 1 || g.byOrigin[target.Origin][0] != target.ID {
		return nil
	}
	sig, ok := target.Origin.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || !types.Identical(sig, target.Signature) || sig.Params().Len() != 1 ||
		sig.Params().At(0).Type() != types.Typ[types.String] || len(call.Results) != sig.Results().Len() {
		return nil
	}
	sym := p.Symbols[call.Symbol]
	callee := p.Function(call.Symbol)
	if sym.ID != call.Symbol || sym.Kind != IRSymbolFunc || sym.External || sym.Object != target.Origin || sym.Package != p.packageIDs[target.Package.Type] || callee == nil ||
		callee.Instance != target.ID || callee.Symbol != call.Symbol || callee.Package != sym.Package || callee.Receiver != 0 || callee.Closure != 0 || callee.InitOwner ||
		callee.ManualAdapter != 0 || callee.localResource != nil || callee.Decl != target.Decl || callee.Body != target.Decl.Body || len(callee.Captures) != 0 ||
		len(callee.Params) != 1 || callee.Signature == 0 || int(callee.Signature) >= len(p.Types) || !types.Identical(p.Types[callee.Signature].Go, sig) {
		return nil
	}
	param := callee.Params[0]
	if param == 0 || int(param) >= len(p.Symbols) || p.Symbols[param].Object != sig.Params().At(0) || !typedIRLastUseStringDirectType(e, p.Symbols[param].Type) {
		return nil
	}
	var c *ast.CallExpr
	count := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.CallExpr); ok && p.SpanNode(x) == call.Span {
			c = x
			count++
		}
		return true
	})
	if count != 1 || c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 || !types.Identical(src.Info.TypeOf(c.Fun), sig) {
		return nil
	}
	switch fn := ast.Unparen(c.Fun).(type) {
	case *ast.Ident:
		if target.Package != src || src.Info.Uses[fn] != target.Origin || !typedIRPrivatePointerLocalLexical(src, fn, target.Origin) || !typedIRCallerStringRelayRawIdent(p, fn) {
			return nil
		}
	case *ast.SelectorExpr:
		id, ok := ast.Unparen(fn.X).(*ast.Ident)
		if !ok || src.Info.Selections[fn] != nil || src.Info.Uses[fn.Sel] != target.Origin ||
			!typedIRCallerStringRelayRawIdent(p, id) || !typedIRCallerStringRelayRawIdent(p, fn.Sel) {
			return nil
		}
		pkg, ok := src.Info.Uses[id].(*types.PkgName)
		if !ok || pkg.Pkg() != src.Type || pkg.Imported() != target.Package.Type ||
			!typedIRPrivatePointerLocalLexical(src, id, pkg) || p.packageIDs[pkg.Imported()] == 0 {
			return nil
		}
	default:
		return nil
	}
	edge, ok := g.Resolve(f.Instance, c.Fun)
	if !ok || edge.Kind != typedIRDirectFunction || edge.Instance != call.Instance || edge.Origin != target.Origin || edge.Signature == nil || !types.Identical(edge.Signature, sig) {
		return nil
	}
	stmt, owner, ordinal := typedIRCallerStringRelayCallStmt(f, c)
	if stmt == nil {
		return nil
	}
	arg, ok := c.Args[0].(*ast.Ident)
	if !ok || !typedIRCallerStringRelayRawIdent(p, arg) {
		return nil
	}
	obj, ok := src.Info.Uses[arg].(*types.Var)
	if !ok || obj.Type() != types.Typ[types.String] || !typedIRPrivatePointerLocalLexical(src, arg, obj) || g.owners[obj].owner != f.Decl {
		return nil
	}
	slot := b.locals[f.Instance][obj]
	if slot == 0 || int(slot) >= len(p.Symbols) {
		return nil
	}
	local := p.Symbols[slot]
	if local.ID != slot || local.Object != obj || local.Kind != IRSymbolVar || local.Global || local.External || local.Package != f.Package || !typedIRLastUseStringDirectType(e, local.Type) {
		return nil
	}
	slots := 0
	for _, id := range append(append([]IRSymbolID(nil), f.Params...), f.Locals...) {
		if id == slot {
			slots++
		}
	}
	if slots != 1 {
		return nil
	}
	v := call.Inputs[0]
	sp := p.SpanNode(arg)
	if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Type != local.Type || f.Values[v].Span != sp {
		return nil
	}
	for j, out := range call.Results {
		if out == 0 || int(out) >= len(f.Values) || f.Values[out].ID != out || f.Values[out].Span != call.Span || f.Values[out].Type == 0 ||
			int(f.Values[out].Type) >= len(p.Types) || !types.Identical(p.Types[f.Values[out].Type].Go, sig.Results().At(j).Type()) {
			return nil
		}
	}
	consumer := typedIRStaticCallablePosition{e.block, e.instructionIndex}
	producer := typedIRStaticCallablePosition{e.block, e.instructionIndex - 1}
	load := f.Blocks[producer.block].Instrs[producer.index]
	if load.Op != IRLoad || len(load.Inputs) != 0 || len(load.Results) != 1 || load.Results[0] != v || len(load.Places) != 1 || load.Type != local.Type ||
		load.Span != sp || !typedIRFieldStoreNoExtras(load) || !typedIRLastUseStringSoleOperand(f, v, producer, consumer, 0) {
		return nil
	}
	pl, ok := typedIRCallerStringRelayPlace(e, load.Places[0], slot, local.Type, sp)
	if !ok {
		return nil
	}
	s := &typedIRCallerStringRelaySite{p: p, q: q, frame: f, callee: callee, src: src, instance: inst, target: target, sourceCall: c, argument: arg, object: obj,
		statement: stmt, slot: slot, value: v, consumer: consumer, producer: producer, call: typedIRInterfaceInventoryCloneInstruction(call),
		load: typedIRInterfaceInventoryCloneInstruction(load), place: pl, sourceDigest: typedIRManualDigest(p.Files[f.File].Source)}
	s.relay = typedIRCallerStringRelayLocalProof(e, s, owner, ordinal)
	return s
}
func typedIRCallerStringRelayLocalProof(e irRustEmitter, s *typedIRCallerStringRelaySite, owner *ast.BlockStmt, ordinal int) *typedIRCallerStringRelayLocal {
	p, f, b := s.p, s.frame, s.q.familyBindings
	g := b.Graph
	if owner == nil || ordinal < 1 || ordinal >= len(owner.List) || owner.List[ordinal] != s.statement || s.producer.index < 3 || !e.memoryUsesPlaces() {
		return nil
	}
	decl, ok := owner.List[ordinal-1].(*ast.AssignStmt)
	if !ok || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 {
		return nil
	}
	def, ok := decl.Lhs[0].(*ast.Ident)
	if !ok || def.Name == "_" || s.src.Info.Defs[def] != s.object || g.owners[s.object].decl != def || !typedIRCallerStringRelayRawIdent(p, def) ||
		s.src.Info.TypeOf(decl.Rhs[0]) != types.Typ[types.String] {
		return nil
	}
	defs, uses := 0, 0
	for _, src := range p.Packages[1:] {
		if src.Source == nil || src.Source.Info == nil {
			return nil
		}
		for id, obj := range src.Source.Info.Defs {
			if obj == s.object {
				if id != def {
					return nil
				}
				defs++
			}
		}
		for id, obj := range src.Source.Info.Uses {
			if obj == s.object {
				if id != s.argument || !typedIRPrivatePointerLocalLexical(s.src, id, obj) {
					return nil
				}
				uses++
			}
		}
	}
	if defs != 1 || uses != 1 {
		return nil
	}
	own := 0
	for _, id := range f.Locals {
		if id == s.slot {
			own++
		}
	}
	if own != 1 {
		return nil
	}
	for _, id := range append(append(append(append([]IRSymbolID(nil), f.Params...), f.Results...), f.Captures...), f.CapturedCells...) {
		if id == s.slot {
			return nil
		}
	}
	for id, locals := range b.locals {
		for obj, slot := range locals {
			if (slot == s.slot || obj == s.object) && (id != f.Instance || slot != s.slot || obj != s.object) {
				return nil
			}
		}
	}
	for _, captures := range g.captured {
		if captures[s.object] {
			return nil
		}
	}
	block := s.producer.block
	k := s.producer.index
	dp, sp, rp := typedIRStaticCallablePosition{block, k - 2}, typedIRStaticCallablePosition{block, k - 1}, typedIRStaticCallablePosition{block, k - 3}
	ops := f.Blocks[block].Instrs
	d, st, rhs := ops[dp.index], ops[sp.index], ops[rp.index]
	assignSpan, defSpan, rhsSpan := p.SpanNode(decl), p.SpanNode(def), p.SpanNode(decl.Rhs[0])
	t := p.Symbols[s.slot].Type
	extras := d
	extras.Symbol = 0
	if d.Op != IRDeclare || d.Symbol != s.slot || d.Type != t || d.Span != assignSpan || len(d.Inputs) != 0 || len(d.Results) != 0 || len(d.Places) != 0 || !typedIRFieldStoreNoExtras(extras) ||
		st.Op != IRStore || st.Span != assignSpan || len(st.Inputs) != 1 || len(st.Results) != 0 || len(st.Places) != 1 || !typedIRFieldStoreNoExtras(st) {
		return nil
	}
	storePlace, ok := typedIRCallerStringRelayPlace(e, st.Places[0], s.slot, t, defSpan)
	if !ok || storePlace.ID == s.place.ID {
		return nil
	}
	// Only the already sampled previous load is forwarded. Its existing
	// source expression, place projection, fault and evaluation remain
	// unchanged; no new RHS or address operation is authorized.
	v := st.Inputs[0]
	if v == 0 || v == s.value || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Type != t || f.Values[v].Span != rhsSpan ||
		rhs.Op != IRLoad || rhs.Type != t || rhs.Span != rhsSpan || len(rhs.Results) != 1 || rhs.Results[0] != v || len(rhs.Places) != 1 || len(rhs.Inputs) != 0 ||
		!typedIRFieldStoreNoExtras(rhs) || !typedIRLastUseStringSoleOperand(f, v, rp, sp, 0) {
		return nil
	}
	contacts := map[IRPlaceID]int{storePlace.ID: 0, s.place.ID: 0}
	declarations := 0
	for _, frame := range p.Functions {
		if frame == nil {
			return nil
		}
		if frame != f {
			for _, id := range append(append(append(append(append([]IRSymbolID(nil), frame.Params...), frame.Results...), frame.Locals...), frame.Captures...), frame.CapturedCells...) {
				if id == s.slot {
					return nil
				}
			}
		}
		for _, pl := range frame.Places[1:] {
			if pl.Symbol == s.slot {
				if frame != f || (pl.ID != storePlace.ID && pl.ID != s.place.ID) {
					return nil
				}
			}
			if frame == f && (pl.Parent == storePlace.ID || pl.Parent == s.place.ID) {
				return nil
			}
		}
		for _, blk := range frame.Blocks[1:] {
			for j, op := range blk.Instrs {
				pos := typedIRStaticCallablePosition{blk.ID, j}
				if op.Symbol == s.slot {
					if frame != f || pos != dp || !reflect.DeepEqual(op, d) {
						return nil
					}
					declarations++
				}
				if frame != f {
					continue
				}
				for _, id := range op.Places {
					if _, found := contacts[id]; found {
						if id == storePlace.ID && pos != sp || id == s.place.ID && pos != s.producer {
							return nil
						}
						contacts[id]++
					}
				}
			}
		}
	}
	if declarations != 1 || contacts[storePlace.ID] != 1 || contacts[s.place.ID] != 1 {
		return nil
	}
	return &typedIRCallerStringRelayLocal{declaration: decl, definition: def, rhs: decl.Rhs[0], value: v, declare: typedIRInterfaceInventoryCloneInstruction(d),
		store: typedIRInterfaceInventoryCloneInstruction(st), sample: typedIRInterfaceInventoryCloneInstruction(rhs), declarePos: dp, storePos: sp, samplePos: rp, storePlace: storePlace}
}

// A and B share only the proof of A's final owned consumer. Both stages
// are independently testable and preserve the original renderer and IR.
type typedIRCallerStringRelayEmission struct {
	stage                      typedIRCallerStringRelayStage
	site                       *typedIRCallerStringRelaySite
	declare, store, load, call typedIRLastUseStringPhysicalRow
}

func prepareTypedIRCallerStringRelayEmission(e irRustEmitter, ownedString *typedIRLastUseStringEmission) *typedIRCallerStringRelayEmission {
	if ownedString != nil || e.fn == nil || (e.callerStringRelayStage != typedIRCallerStringRelayCall && e.callerStringRelayStage != typedIRCallerStringRelayBoth) {
		return nil
	}
	var found *typedIRCallerStringRelaySite
	for _, blk := range e.fn.Blocks[1:] {
		for j, i := range blk.Instrs {
			if i.Op != IRCall || len(i.Inputs) != 1 {
				continue
			}
			e.block, e.instructionIndex = blk.ID, j
			if s := typedIRCallerStringRelayProof(e, i); s != nil {
				// Bounded first tier: one qualifying contact per frame.
				if found != nil {
					return nil
				}
				found = s
			}
		}
	}
	if found == nil {
		return nil
	}
	absent := typedIRLastUseStringPhysicalRow{start: -1, end: -1}
	return &typedIRCallerStringRelayEmission{stage: e.callerStringRelayStage, site: found, declare: absent, store: absent, load: absent, call: absent}
}
func (r *typedIRCallerStringRelayEmission) recheck(e irRustEmitter) bool {
	if r == nil || r.site == nil || e.fn != r.site.frame || e.callerStringRelayStage != r.stage {
		return false
	}
	s := r.site
	e.block, e.instructionIndex = s.consumer.block, s.consumer.index
	fresh := typedIRCallerStringRelayProof(e, s.call)
	return fresh != nil && reflect.DeepEqual(fresh, s)
}
func (r *typedIRCallerStringRelayEmission) record(e irRustEmitter, i IRInstr, start int, x string) error {
	if r == nil {
		return nil
	}
	s := r.site
	if s == nil || e.fn != s.frame || start < 0 {
		return fmt.Errorf("different caller string relay frame")
	}
	pos := typedIRStaticCallablePosition{e.block, e.instructionIndex}
	set := func(dst *typedIRLastUseStringPhysicalRow, op IRInstr, old, new string) error {
		if dst.start != -1 || !reflect.DeepEqual(i, op) || x != old || old == "" || new == "" {
			return fmt.Errorf("different actual caller string relay row")
		}
		*dst = typedIRLastUseStringPhysicalRow{start: start, end: start + len(x), old: x, new: new}
		return nil
	}
	if local := s.relay; local != nil && r.stage == typedIRCallerStringRelayBoth {
		slot := e.local(s.slot)
		in := e.value(local.value)
		out := e.value(s.value)
		switch pos {
		case local.declarePos:
			old := slot + " = crate::go_memory::Place::new(<Vec<u8>>::default());\n\n"
			return set(&r.declare, local.declare, old, old)
		case local.storePos:
			old := "(" + slot + ").store((" + in + ").clone());\n\n"
			return set(&r.store, local.store, old, "// Private caller relay: no escaped local string storage.\n\n")
		case s.producer:
			old := out + " = (" + slot + ").load();\n\n"
			return set(&r.load, s.load, old, out+" = std::mem::take(&mut "+in+");\n\n")
		}
	}
	if pos != s.consumer {
		return nil
	}
	if !r.recheck(e) {
		return fmt.Errorf("different actual caller string relay source/IR proof")
	}
	old, err := e.call(i)
	if err != nil {
		return err
	}
	value := e.value(s.value)
	needle := e.symbol(i.Symbol) + "(" + value + ".clone())"
	replacement := e.symbol(i.Symbol) + "(std::mem::take(&mut " + value + "))"
	if strings.Count(old, needle) != 1 || strings.Contains(old, replacement) {
		return fmt.Errorf("different actual owned caller argument")
	}
	return set(&r.call, s.call, old, strings.Replace(old, needle, replacement, 1))
}
func (r *typedIRCallerStringRelayEmission) finish(e irRustEmitter, raw string) (string, error) {
	if r == nil {
		return raw, nil
	}
	if !r.recheck(e) {
		return "", fmt.Errorf("different final caller string relay proof")
	}
	rows := []typedIRLastUseStringPhysicalRow{r.call}
	if r.site.relay != nil && r.stage == typedIRCallerStringRelayBoth {
		d := r.declare
		if d.start < 0 || d.end <= d.start || d.end > len(raw) || raw[d.start:d.end] != d.old || d.old != d.new || strings.Count(raw, d.old) != 1 || d.end != r.store.start || r.store.end != r.load.start || r.load.end != r.call.start {
			return "", fmt.Errorf("different actual caller lexical reset/relay chronology")
		}
		rows = append(rows, r.store, r.load)
	} else if r.declare.start != -1 || r.store.start != -1 || r.load.start != -1 {
		return "", fmt.Errorf("unexpected caller relay row")
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].start < rows[j].start })
	prior := 0
	for _, row := range rows {
		if row.start < prior || row.end <= row.start || row.end > len(raw) || row.old == "" || row.new == "" || row.old == row.new ||
			raw[row.start:row.end] != row.old || strings.Count(raw, row.old) != 1 || strings.Contains(raw, row.new) {
			return "", fmt.Errorf("different final actual caller string row")
		}
		prior = row.end
	}
	result := raw
	for j := len(rows) - 1; j >= 0; j-- {
		row := rows[j]
		result = result[:row.start] + row.new + result[row.end:]
	}
	inverse := result
	for _, row := range rows {
		end := row.start + len(row.new)
		if end > len(inverse) || inverse[row.start:end] != row.new {
			return "", fmt.Errorf("different caller string row inverse")
		}
		inverse = inverse[:row.start] + row.old + inverse[end:]
	}
	if inverse != raw {
		return "", fmt.Errorf("caller string transaction altered unrelated body")
	}
	return result, nil
}

// The caller and scalar formatter consume distinct checked source/IR
// samples. The first tier only composes such independently owned contacts.
func (r *typedIRCallerStringRelayEmission) disjointPrintf(fr *typedIRDirectUnsignedPrintfFrame) bool {
	if r == nil || fr == nil {
		return true
	}
	s := r.site
	if s == nil || s.p == nil || s.q == nil || s.frame == nil || s.sourceCall == nil || fr.owner == nil || s.frame != fr.fn || s.p != fr.owner.p || s.q != fr.owner.q || len(fr.sites) == 0 {
		return false
	}
	positions := map[typedIRStaticCallablePosition]bool{s.consumer: true, s.producer: true}
	values := map[IRValueID]bool{s.value: true}
	if local := s.relay; local != nil && r.stage == typedIRCallerStringRelayBoth {
		positions[local.declarePos] = true
		positions[local.storePos] = true
		positions[local.samplePos] = true
		values[local.value] = true
	}
	span := s.p.SpanNode(s.sourceCall)
	for _, site := range fr.sites {
		if site == nil || site.proof == nil {
			return false
		}
		p := site.proof
		if p.sourceCall == nil || (s.relay != nil && r.stage == typedIRCallerStringRelayBoth && p.place.ID == s.relay.storePlace.ID) {
			return false
		}
		other := s.p.SpanNode(p.sourceCall)
		if p.p != s.p || p.q != s.q || p.frame != s.frame || p.object == s.object || p.place.Symbol == s.slot || p.place.ID == s.place.ID ||
			span.File == 0 || other.File != span.File || span.End <= span.Start || other.End <= other.Start ||
			(span.Start < other.End && other.Start < span.End) {
			return false
		}
		for _, x := range []typedIRNumErrorTupleSite{p.call, p.format, p.sample, p.box, p.pack} {
			if positions[typedIRStaticCallablePosition{x.block, x.row}] {
				return false
			}
			for _, v := range append(append([]IRValueID(nil), x.op.Inputs...), x.op.Results...) {
				if values[v] {
					return false
				}
			}
		}
	}
	return true
}

// Both owners originally recorded coordinates in the same legacy frame.
// Change only the caller coordinates they own; derive a private scalar
// formatter receipt copy from exact old ranges, never from text search.
// The normal formatter finish sees precisely the caller result and retains
// its own strict whole-body inverse and final asset/body receipt authority.
func (r *typedIRCallerStringRelayEmission) finishWithPrintf(e irRustEmitter, fr *typedIRDirectUnsignedPrintfFrame, raw string) (string, error) {
	if r == nil {
		return fr.finish(e, raw)
	}
	if fr == nil {
		return r.finish(e, raw)
	}
	fail := func() (string, error) {
		return "", fmt.Errorf("different disjoint caller string/scalar formatter transaction")
	}
	if !r.disjointPrintf(fr) || fr.bodyStart != -1 || fr.rendered != "" || fr.path != "" {
		return fail()
	}
	after, err := r.finish(e, raw)
	if err != nil {
		return "", err
	}
	// Include the retained reset as a physical contact even though it has
	// no delta. Existing caller finish already validated exact chronology.
	rows := []typedIRLastUseStringPhysicalRow{r.call}
	if r.site.relay != nil && r.stage == typedIRCallerStringRelayBoth {
		rows = append(rows, r.declare, r.store, r.load)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].start < rows[j].start })
	last, delta := 0, 0
	for _, row := range rows {
		if row.start < last || row.end <= row.start || row.end > len(raw) || raw[row.start:row.end] != row.old || row.new == "" {
			return fail()
		}
		last = row.end
		delta += len(row.new) - len(row.old)
	}
	if len(after) != len(raw)+delta {
		return fail()
	}
	copied := *fr
	copied.sites = make([]*typedIRDirectUnsignedPrintfSite, len(fr.sites))
	for j, site := range fr.sites {
		clone := *site
		for _, x := range []*typedIRDirectUnsignedPrintfRow{&clone.prelude, &clone.box, &clone.pack, &clone.call} {
			start := x.start
			if start < 0 || start > len(raw) || len(x.old) == 0 || len(x.old) > len(raw)-start || raw[start:start+len(x.old)] != x.old {
				return fail()
			}
			end := start + len(x.old)
			shift := 0
			for _, row := range rows {
				if start < row.end && row.start < end {
					return fail()
				}
				if row.end <= start {
					shift += len(row.new) - len(row.old)
				}
			}
			at := start + shift
			if at < 0 || at > len(after) || len(x.old) > len(after)-at || after[at:at+len(x.old)] != x.old || at-shift != start {
				return fail()
			}
			x.start = at
		}
		copied.sites[j] = &clone
	}
	// The original formatter receipt is unchanged on either success or
	// failure. Only its existing finish publishes the final emitted copy.
	return copied.finish(e, after)
}
