package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
)

// Only direct bound method calls on a zero local canonical Buffer in an
// ordinary command entry. The existing bytes provider still owns its
// separate comparison/search APIs. Capacity, aliases, copies, escaping
// method values, other methods, and external Writer uses remain refused.
type typedIRBytesBufferSlot struct {
	variable *types.Var
	spec     *ast.ValueSpec
}
type typedIRBytesBufferSite struct {
	receipt       *typedIRCheckedMethodSite
	call          *ast.CallExpr
	method        *types.Func
	slot          IRSymbolID
	address, zero IRValueID
	invocation    typedIRStaticCallablePosition
	instruction   IRInstr
}
type typedIRBytesBuffer struct {
	owner         *typedIRBytesProvider
	bindings      *typedIRInstanceBindings
	frame         *IRFunction
	source        *Package
	value, readOp *types.Named
	ptr           *types.Pointer
	fields        [3]*types.Var
	methods       map[*types.Func]bool
	slots         map[IRSymbolID]typedIRBytesBufferSlot
	sites         map[IRValueID]typedIRBytesBufferSite
}

func (q *typedIRBytesProvider) prepareLocalBuffer(b *typedIRInstanceBindings) (*typedIRBytesBuffer, error) {
	if q == nil || q.program == nil || q.stock == nil || b == nil {
		return nil, nil
	}
	p := q.program
	fail := func(reason string) (*typedIRBytesBuffer, error) {
		return nil, fmt.Errorf("native bytes comparison does not own stock named storage type: unproved canonical local Buffer: %s", reason)
	}
	obj, _ := q.stock.Scope().Lookup("Buffer").(*types.TypeName)
	if obj == nil || obj.Pkg() != q.stock || obj.IsAlias() {
		return nil, nil
	}
	value, ok := obj.Type().(*types.Named)
	if !ok || value.Obj() != obj {
		return nil, nil
	}
	active := false
	for _, t := range p.Types[1:] {
		if t.Go != nil && types.Identical(t.Go, value) {
			active = true
		}
	}
	if !active {
		return nil, nil
	}
	if b.Program != p || b.Graph == nil || q.profile == nil || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) || p.IntBits != 64 ||
		!q.stock.Complete() || typedIRParamLen(value.TypeParams()) != 0 {
		return fail("actual ordinary selected source profile")
	}
	// A single actual original frame must own every Buffer declaration.
	// Select by checked lexical local storage, not by a name or entry-point
	// assumption. The complete source/physical exclusion below still rejects
	// every other Buffer place, value, capture, copy, or type occurrence.
	var frame *IRFunction
	for _, candidate := range p.Functions {
		if candidate == nil {
			return fail("actual complete physical frames")
		}
		if candidate.Body == nil {
			continue
		}
		src := p.SourcePackage(candidate.Package)
		if src == nil || src.Type == nil || src.Info == nil {
			return fail("actual source package")
		}
		found := false
		ast.Inspect(candidate.Body, func(n ast.Node) bool {
			if _, nested := n.(*ast.FuncLit); nested {
				return false
			}
			spec, ok := n.(*ast.ValueSpec)
			if !ok {
				return true
			}
			for _, id := range spec.Names {
				v, ok := src.Info.Defs[id].(*types.Var)
				if ok && types.Identical(v.Type(), value) {
					found = true
				}
			}
			return true
		})
		if found {
			if frame != nil && frame != candidate {
				return fail("single actual local Buffer owning frame")
			}
			frame = candidate
		}
	}
	if frame == nil {
		return fail("zero local declarations and original method call roster")
	}
	if frame.Closure != 0 || frame.Receiver != 0 || frame.InitOwner ||
		len(frame.Captures) != 0 || len(frame.CapturedCells) != 0 || !typedIRStaticCallableFamilyBody(b, frame) {
		return fail("ordinary local command owning frame")
	}
	if frame != p.Function(p.Entry) && !typedIRBytesBufferDirectFrameCalls(b, frame) {
		return fail("actual ordinary direct non-entry Buffer owning frame calls")
	}
	source := p.SourcePackage(frame.Package)
	if source == nil || source.Type == nil || source.Info == nil {
		return fail("actual source package")
	}
	direct := false
	for _, dep := range source.Type.Imports() {
		if dep == q.stock {
			direct = true
		}
	}
	if !direct {
		return fail("actual direct bytes source import")
	}
	shape, ok := value.Underlying().(*types.Struct)
	if !ok || shape.NumFields() != 3 {
		return fail("actual nominal Buffer record")
	}
	plan := &typedIRBytesBuffer{owner: q, bindings: b, frame: frame, source: source, value: value, ptr: types.NewPointer(value),
		methods: map[*types.Func]bool{}, slots: map[IRSymbolID]typedIRBytesBufferSlot{}, sites: map[IRValueID]typedIRBytesBufferSite{}}
	for j, name := range []string{"buf", "off", "lastRead"} {
		field := shape.Field(j)
		if field.Name() != name || field.Pkg() != q.stock || field.Embedded() || shape.Tag(j) != "" {
			return fail("actual canonical Buffer fields")
		}
		plan.fields[j] = field
	}
	plan.readOp, _ = plan.fields[2].Type().(*types.Named)
	if !types.Identical(plan.fields[0].Type(), types.NewSlice(types.Typ[types.Byte])) ||
		!types.Identical(plan.fields[1].Type(), types.Typ[types.Int]) ||
		plan.readOp == nil || plan.readOp.Obj().Pkg() != q.stock || plan.readOp.Obj().Name() != "readOp" || (q.stock.Scope().Lookup("readOp") != nil && q.stock.Scope().Lookup("readOp") != plan.readOp.Obj()) ||
		!types.Identical(plan.readOp.Underlying(), types.Typ[types.Int8]) {
		return fail("actual canonical private field types")
	}
	for name, sig := range map[string]struct{ params, results []types.Type }{
		"Len":         {nil, []types.Type{types.Typ[types.Int]}},
		"String":      {nil, []types.Type{types.Typ[types.String]}},
		"WriteString": {[]types.Type{types.Typ[types.String]}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}},
	} {
		sel := types.NewMethodSet(plan.ptr).Lookup(q.stock, name)
		if sel == nil || len(sel.Index()) != 1 {
			return fail("actual Buffer method set")
		}
		f, ok := sel.Obj().(*types.Func)
		if !ok || f.Origin() != f || f.Pkg() != q.stock {
			return fail("actual Buffer method identity")
		}
		s, ok := f.Type().(*types.Signature)
		if !ok || s.Recv() == nil || !types.Identical(s.Recv().Type(), plan.ptr) ||
			!irStdSignature(typedIRStockCallableSignature(s), false, sig.params, sig.results) {
			return fail("actual Buffer callable signature")
		}
		plan.methods[f] = true
	}
	// Complete source roster: only original zero declarations and direct
	// method receiver occurrences. Other uses cannot lend this record's
	// ownership to a copy, another frame, a pointer alias or a method value.
	typeUses := map[*ast.Ident]bool{}
	variables := map[*types.Var]IRSymbolID{}
	callBySelector := map[*ast.SelectorExpr]*ast.CallExpr{}
	good := true
	ast.Inspect(frame.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		if spec, ok := n.(*ast.ValueSpec); ok {
			for _, id := range spec.Names {
				v, ok := source.Info.Defs[id].(*types.Var)
				if !ok || !types.Identical(v.Type(), value) {
					continue
				}
				sx, ok := ast.Unparen(spec.Type).(*ast.SelectorExpr)
				if !ok || len(spec.Names) != 1 || len(spec.Values) != 0 ||
					source.Info.Uses[sx.Sel] != obj || !types.Identical(source.Info.TypeOf(spec.Type), value) {
					good = false
					return false
				}
				qual, ok := ast.Unparen(sx.X).(*ast.Ident)
				if !ok {
					good = false
					return false
				}
				imported, ok := source.Info.Uses[qual].(*types.PkgName)
				if !ok || imported.Imported() != q.stock || imported.Pkg() != source.Type {
					good = false
					return false
				}
				slot := b.locals[frame.Instance][v]
				if slot == 0 || int(slot) >= len(p.Symbols) || variables[v] != 0 || plan.slots[slot].variable != nil {
					good = false
					return false
				}
				row := p.Symbols[slot]
				if row.ID != slot || row.Object != v || row.Global || row.External || row.Package != frame.Package ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, row.Type), value) {
					good = false
					return false
				}
				variables[v] = slot
				plan.slots[slot] = typedIRBytesBufferSlot{v, spec}
				typeUses[sx.Sel] = true
			}
		}
		if c, ok := n.(*ast.CallExpr); ok {
			if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok {
				selection := source.Info.Selections[sel]
				if selection != nil {
					f, _ := selection.Obj().(*types.Func)
					if plan.methods[f] {
						if callBySelector[sel] != nil {
							good = false
							return false
						}
						callBySelector[sel] = c
					}
				}
			}
		}
		return true
	})
	if !good || len(plan.slots) == 0 || len(callBySelector) == 0 {
		return fail("zero local declarations and original method call roster")
	}
	// A nested type containing the stock record is not owned here. The
	// actual type table recursively materializes the private readOp field.
	for _, t := range p.Types[1:] {
		if t.Go == nil {
			continue
		}
		a := types.Unalias(t.Go)
		if types.Identical(a, value) || types.Identical(a, plan.ptr) || types.Identical(a, plan.readOp) || types.Identical(a, value.Underlying()) {
			continue
		}
		canonicalMethod := false
		for method := range plan.methods {
			if types.Identical(a, method.Type()) {
				canonicalMethod = true
			}
		}
		if canonicalMethod {
			continue
		}
		if typedIRManualLocalResourceGoContains(a, value) || typedIRManualLocalResourceGoContains(a, plan.readOp) {
			return fail("no other actual stock Buffer storage shape")
		}
	}
	ix := newTypedIRStaticCallableIndex(b, frame, newTypedIRRecursiveMethodFileIndex(p))
	if ix == nil || ix.base == nil || ix.base.source != source {
		return fail("actual source/physical index")
	}
	x := typedIRClosedIndexedSourceStorage(b, frame, ix)
	census := typedIRClosedIndexedEdges(frame)
	uses := map[*ast.Ident]bool{}
	addresses := map[IRValueID]bool{}
	addressPlaces := map[IRPlaceID]bool{}
	zeroes := map[IRValueID]bool{}
	stores := map[IRPlaceID]bool{}
	seenCalls := map[*ast.CallExpr]bool{}
	// Every allowed slot has precisely the ordinary declaration/zero/store
	// sequence. No other load/store or projection of that stock record.
	for slot, s := range plan.slots {
		var declaration, init typedIRStaticCallablePosition
		var initial IRValueID
		for _, block := range frame.Blocks[1:] {
			for j, op := range block.Instrs {
				if op.Op == IRDeclare && op.Symbol == slot {
					if declaration.block != 0 || op.Span != p.SpanNode(s.spec) || !typedIRMethodSiteIdentical(typedIRMethodSiteType(p, op.Type), value) {
						return fail("actual zero Buffer declaration")
					}
					declaration = typedIRStaticCallablePosition{block.ID, j}
				}
				if op.Op != IRStore || len(op.Places) != 1 || len(op.Inputs) != 1 {
					continue
				}
				pid := op.Places[0]
				if pid == 0 || int(pid) >= len(frame.Places) {
					continue
				}
				place := frame.Places[pid]
				if place.Symbol != slot {
					continue
				}
				if init.block != 0 || place.Kind != IRPlaceSymbol || op.Span != p.SpanNode(s.spec) || len(census.placeUses[pid]) != 1 {
					return fail("sole actual zero Buffer store")
				}
				initial = op.Inputs[0]
				z, ok := ix.producer(initial)
				if !ok || z.Op != IRZero || z.Span != p.SpanNode(s.spec) || len(z.Results) != 1 ||
					len(z.Inputs) != 0 || len(z.Places) != 0 || census.uses[initial] != 1 ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, initial), value) ||
					!ix.dominates(ix.positions[initial], typedIRStaticCallablePosition{block.ID, j}) {
					return fail("actual zero Buffer value")
				}
				init = typedIRStaticCallablePosition{block.ID, j}
				stores[pid] = true
				zeroes[initial] = true
			}
		}
		if declaration.block == 0 || init.block == 0 || !ix.dominates(declaration, init) || census.symbols[slot] != 1 {
			return fail("complete ordinary local Buffer initialization")
		}
		// Actual method receipt, local address and sole callable consumer.
		for _, block := range frame.Blocks[1:] {
			for j, i := range block.Instrs {
				if i.Op != IRMethodRef || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
					continue
				}
				method, _ := p.Symbols[i.Symbol].Object.(*types.Func)
				if !plan.methods[method] {
					continue
				}
				receipt, e := b.checkedBoundMethodSite(frame, i)
				if e != nil || receipt == nil || receipt.ref.Origin != method || receipt.ref.ReceiverMode != typedIRPointerReceiver ||
					receipt.source != source || receipt.block != block.ID || receipt.instructionIndex != j {
					return fail("actual original bound Buffer method receipt")
				}
				id, ok := ast.Unparen(receipt.selector.X).(*ast.Ident)
				if !ok {
					return fail("actual lexical Buffer receiver")
				}
				v, _ := source.Info.Uses[id].(*types.Var)
				if v != s.variable {
					continue
				}
				call := callBySelector[receipt.selector]
				if call == nil || seenCalls[call] || uses[id] || len(i.Inputs) != 1 || len(i.Results) != 1 || i.Receiver != IRReceiverPointer {
					return fail("direct nonescaping Buffer call")
				}
				recv := i.Inputs[0]
				address, ok := ix.producer(recv)
				refAt := typedIRStaticCallablePosition{block.ID, j}
				if !ok || address.Op != IRAddress || address.Span != p.SpanNode(receipt.selector) || len(address.Places) != 1 || len(address.Inputs) != 0 || len(address.Results) != 1 ||
					census.uses[recv] != 1 || !ix.dominates(init, ix.positions[recv]) || !ix.dominates(ix.positions[recv], refAt) ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, recv), plan.ptr) {
					return fail("actual nonescaping Buffer address producer")
				}
				pid := address.Places[0]
				if pid == 0 || int(pid) >= len(frame.Places) || frame.Places[pid].Kind != IRPlaceSymbol || frame.Places[pid].Symbol != slot || frame.Places[pid].Span != p.SpanNode(id) ||
					!x.symbol(id, pid, value) || addressPlaces[pid] || len(census.placeUses[pid]) != 1 || census.parents[pid] != 0 {
					return fail("actual Buffer receiver lexical place")
				}
				result := i.Results[0]
				if census.uses[result] != 1 || plan.sites[result].receipt != nil {
					return fail("actual sole bound callable use")
				}
				var invocation typedIRStaticCallablePosition
				var actual IRInstr
				for _, bb := range frame.Blocks[1:] {
					for k, op := range bb.Instrs {
						if op.Callee != result {
							continue
						}
						if invocation.block != 0 || op.Op != IRCall || op.Symbol != 0 || op.Span != p.SpanNode(call) || op.Spread || op.Ellipsis {
							return fail("actual immediate bound Buffer call")
						}
						invocation = typedIRStaticCallablePosition{bb.ID, k}
						actual = op
					}
				}
				sig := typedIRStockCallableSignature(method.Type())
				if invocation.block == 0 || !ix.dominates(refAt, invocation) || len(call.Args) != sig.Params().Len() || len(actual.Inputs) != sig.Params().Len() ||
					(len(actual.Results) != 0 && len(actual.Results) != sig.Results().Len()) {
					return fail("actual Buffer operand/result arity")
				}
				x.after = refAt
				for k, arg := range call.Args {
					if !x.value(arg, actual.Inputs[k], sig.Params().At(k).Type(), invocation, 0, false) {
						return fail("actual original sampled string operand")
					}
				}
				x.after = typedIRStaticCallablePosition{}
				for k, result := range actual.Results {
					if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, result), sig.Results().At(k).Type()) {
						return fail("actual Buffer transported result type")
					}
				}
				plan.sites[result] = typedIRBytesBufferSite{receipt: receipt, call: call, method: method, slot: slot, address: recv, zero: initial, invocation: invocation, instruction: typedIRMethodSiteCloneInstruction(actual)}
				uses[id] = true
				seenCalls[call] = true
				addresses[recv] = true
				addressPlaces[pid] = true
			}
		}
	}
	if len(seenCalls) != len(callBySelector) || len(plan.sites) == 0 {
		return fail("complete original physical Buffer method roster")
	}
	// Account for every actual source reference and every physical place
	// and value with this record or pointer type; the private readOp type
	// can occur only as the selected record field, never a user value.
	for _, row := range p.Packages[1:] {
		if row.Source == nil || row.Source.Info == nil {
			return fail("actual complete source packages")
		}
		for id, object := range row.Source.Info.Uses {
			if object == obj && (row.Source != source || !typeUses[id]) {
				return fail("unowned Buffer type source occurrence")
			}
			if v, ok := object.(*types.Var); ok && variables[v] != 0 && (row.Source != source || !uses[id]) {
				return fail("unowned Buffer lexical use")
			}
		}
	}
	for _, f := range p.Functions {
		if f == nil {
			return fail("actual complete physical frames")
		}
		for _, slot := range append(append([]IRSymbolID{}, f.Captures...), f.CapturedCells...) {
			if plan.slots[slot].variable != nil {
				return fail("escaping Buffer capture")
			}
		}
		for j, place := range f.Places[1:] {
			typ := typedIRMethodSiteType(p, place.Type)
			if typ == nil {
				continue
			}
			slot := plan.slots[place.Symbol]
			if !types.Identical(typ, value) && !types.Identical(typ, plan.ptr) && !types.Identical(typ, plan.readOp) && slot.variable == nil {
				continue
			}
			if f != frame || slot.variable == nil || place.Kind != IRPlaceSymbol || !types.Identical(typ, value) {
				return fail("unowned physical Buffer storage")
			}
			pid := IRPlaceID(j + 1)
			if stores[pid] || addressPlaces[pid] {
				continue
			}
			if len(census.placeUses[pid]) != 0 || census.parents[pid] != 0 ||
				(place.Span != p.SpanNode(slot.spec) && place.Span != p.SpanNode(slot.spec.Names[0])) {
				return fail("unowned actual Buffer place")
			}
		}
		for _, v := range f.Values[1:] {
			t := typedIRMethodSiteType(p, v.Type)
			if t == nil {
				continue
			}
			if types.Identical(t, value) {
				if f != frame || !zeroes[v.ID] {
					return fail("unowned Buffer value or copy")
				}
			}
			if types.Identical(t, plan.ptr) {
				if f != frame || !addresses[v.ID] {
					return fail("unowned Buffer pointer or escape")
				}
			}
			if types.Identical(t, plan.readOp) {
				return fail("unowned private Buffer scalar")
			}
		}
	}
	return plan, nil
}

// A non-entry owner is a single actual ordinary declared function. Every
 // source occurrence and physical reference to that function must be a
 // direct call to the exact same selected instance. No retained callable,
 // closure, receiver, recursive use or alternate instance is admitted.
func typedIRBytesBufferDirectFrameCalls(b *typedIRInstanceBindings, frame *IRFunction) bool {
	if b == nil || b.Program == nil || b.Graph == nil || frame == nil || frame.Decl == nil || frame.Decl.Type == nil || frame.Decl.Recv != nil ||
		frame.Decl.Type.TypeParams != nil || frame.Symbol == 0 || int(frame.Symbol) >= len(b.Program.Symbols) || frame.Instance == 0 {
		return false
	}
	p := b.Program
	source := p.SourcePackage(frame.Package)
	if source == nil || source.Info == nil || source.Type == nil {
		return false
	}
	origin, ok := source.Info.Defs[frame.Decl.Name].(*types.Func)
	if !ok || origin == nil || origin.Pkg() != source.Type || origin.Origin() != origin || p.Symbols[frame.Symbol].Object != origin {
		return false
	}
	used := map[*ast.Ident]bool{}
	total := 0
	for _, caller := range p.Functions {
		if caller == nil || len(caller.Blocks) == 0 {
			return false
		}
		src := p.SourcePackage(caller.Package)
		if src == nil || src.Info == nil {
			return false
		}
		spans := map[IRSpan]int{}
		good := true
		if caller.Body != nil {
			ast.Inspect(caller.Body, func(n ast.Node) bool {
				if !good {
					return false
				}
				if _, nested := n.(*ast.FuncLit); nested {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				var id *ast.Ident
				switch fun := ast.Unparen(call.Fun).(type) {
				case *ast.Ident:
					id = fun
				case *ast.SelectorExpr:
					id = fun.Sel
				}
				if id == nil || src.Info.Uses[id] != origin {
					return true
				}
				ref, ok := b.Graph.Resolve(caller.Instance, call.Fun)
				if !ok || ref.Origin != origin || caller == frame || caller.Closure != 0 || caller.Receiver != 0 ||
					caller.InitOwner || len(caller.Captures) != 0 || len(caller.CapturedCells) != 0 ||
					!typedIRStaticCallableFamilyBody(b, caller) {
					good = false
					return false
				}
				spans[p.SpanNode(call)]++
				used[id] = true
				return true
			})
		}
		if !good {
			return false
		}
		actual := map[IRSpan]int{}
		for _, block := range caller.Blocks[1:] {
			for _, i := range block.Instrs {
				if i.Instance != frame.Instance && i.Symbol != frame.Symbol {
					continue
				}
				if i.Op != IRCall || i.Instance != frame.Instance || i.Symbol != frame.Symbol ||
					i.Callee != 0 || i.Spread || i.Ellipsis || spans[i.Span] != 1 {
					return false
				}
				actual[i.Span]++
				total++
			}
		}
		if !reflect.DeepEqual(spans, actual) {
			return false
		}
	}
	if total == 0 {
		return false
	}
	for _, row := range p.Packages[1:] {
		if row.Source == nil || row.Source.Info == nil {
			return false
		}
		for id, object := range row.Source.Info.Uses {
			if object == origin && !used[id] {
				return false
			}
		}
	}
	return true
}


func (r *typedIRBytesBuffer) allows(t types.Type) bool {
	return r != nil && t != nil && (types.Identical(t, r.value) || types.Identical(t, r.readOp))
}
func (r *typedIRBytesBuffer) method(obj types.Object) bool {
	f, _ := obj.(*types.Func)
	return r != nil && r.methods[f]
}
func (r *typedIRBytesBuffer) revalidate() bool {
	if r == nil || r.owner == nil || r.owner.buffer != r {
		return false
	}
	fresh, e := r.owner.prepareLocalBuffer(r.bindings)
	if e != nil || fresh == nil || fresh.frame != r.frame || fresh.source != r.source || fresh.value != r.value || fresh.readOp != r.readOp || fresh.fields != r.fields || !reflect.DeepEqual(fresh.methods, r.methods) || !types.Identical(fresh.ptr, r.ptr) ||
		!reflect.DeepEqual(fresh.slots, r.slots) || len(fresh.sites) != len(r.sites) {
		return false
	}
	for key, s := range r.sites {
		v, ok := fresh.sites[key]
		if !ok || !s.receipt.same(v.receipt) || s.call != v.call || s.method != v.method || s.slot != v.slot || s.address != v.address || s.zero != v.zero ||
			s.invocation != v.invocation || !reflect.DeepEqual(s.instruction, v.instruction) {
			return false
		}
	}
	return true
}
func (r *typedIRBytesBuffer) checkedMethod(f *IRFunction, i IRInstr) (typedIRBytesBufferSite, error) {
	if r != nil && f == r.frame && len(i.Results) == 1 {
		s, ok := r.sites[i.Results[0]]
		if ok && s.receipt != nil && typedIRSameCheckedMethodInstruction(s.receipt.instruction, i) && r.revalidate() {
			return s, nil
		}
	}
	return typedIRBytesBufferSite{}, irUnsupported(i.Span, "different actual proved local Buffer method site")
}
func (r *typedIRBytesBuffer) instruction(e irRustEmitter, i IRInstr) (string, error) {
	s, err := r.checkedMethod(e.fn, i)
	if err != nil {
		return "", err
	}
	recv, capture, project, err := e.nativePointerMethodReceiver(i)
	if err != nil {
		return "", err
	}
	ptr, ok := e.memoryShape(recv)
	if !ok || ptr.Kind != IRTypePointer || ptr.Elem == 0 || int(ptr.Elem) >= len(e.p.Types) || !types.Identical(e.p.Types[ptr.Elem].Go, r.value) {
		return "", irUnsupported(i.Span, "different actual Buffer pointer carrier")
	}
	shape, ok := e.memoryShape(ptr.Elem)
	if !ok || shape.Kind != IRTypeStruct || len(shape.Fields) != 3 {
		return "", irUnsupported(i.Span, "different actual Buffer record carrier")
	}
	want := []string{"crate::go_memory::Slice<u8>", "i64", "i8"}
	names := [3]string{}
	for j, f := range r.fields {
		if shape.Fields[j].Name != f.Name() || !typedIRMethodSiteIdentical(typedIRMethodSiteType(e.p, shape.Fields[j].Type), f.Type()) {
			return "", irUnsupported(i.Span, "different actual Buffer field carrier")
		}
		rust, err := e.rustType(shape.Fields[j].Type)
		if err != nil {
			return "", err
		}
		if rust != want[j] {
			return "", irUnsupported(i.Span, "different actual Buffer field Rust type")
		}
		names[j] = e.memoryFieldName(j, f.Name())
	}
	sig := typedIRStockCallableSignature(s.method.Type())
	a, ret, err := e.interfaceMethodTypes(sig)
	if err != nil {
		return "", err
	}
	buf := fmt.Sprintf("let buf = receiver.deref_place().field(0, |v| &v.%s, |v| &mut v.%s); ", names[0], names[0])
	off := fmt.Sprintf("let off = receiver.deref_place().field(1, |v| &v.%s, |v| &mut v.%s); ", names[1], names[1])
	last := fmt.Sprintf("let last = receiver.deref_place().field(2, |v| &v.%s, |v| &mut v.%s); ", names[2], names[2])
	body := project + buf
	switch s.method.Name() {
	case "Len":
		body += off + "buf.load().len() - off.load()"
	case "String":
		body += off + "buf.load().view(Some(off.load()), None, None).to_vec()"
	case "WriteString":
		// No read/alias/capacity/copy is admitted; a fresh owned copy of
		// logical contents has the same observable append and String snapshot.
		body += last + "last.store(0i8); let n = i64::try_from(arguments.0.len()).expect(\"Go int overflow\"); let mut data = buf.load().to_vec(); data.extend_from_slice(&arguments.0); buf.store(crate::go_memory::Slice::literal(data)); (n, crate::go_interface::InterfaceValue::nil())"
	default:
		return "", irUnsupported(i.Span, "different actual Buffer operation")
	}
	expr := fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }", capture, a, ret, a, ret, body)
	return e.value(i.Results[0]) + " = " + expr + ";\n", nil
}
