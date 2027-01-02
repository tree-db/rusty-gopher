package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
)

// Only direct bound method calls on a zero local canonical Builder in an
// ordinary command entry. The separate strings Index/Reader owners remain unchanged.
// Capacity, aliases, copies, escaping
// method values, other methods, and external Writer uses remain refused.
type typedIRLocalStringBuilderSlot struct {
	variable *types.Var
	spec     *ast.ValueSpec
}
type typedIRLocalStringBuilderSite struct {
	receipt       *typedIRCheckedMethodSite
	call          *ast.CallExpr
	method        *types.Func
	slot          IRSymbolID
	address, zero IRValueID
	invocation    typedIRStaticCallablePosition
	instruction   IRInstr
}
type typedIRLocalStringBuilder struct {
	owner    *preparedTypedIRStock
	bindings *typedIRInstanceBindings
	frame    *IRFunction
	source   *Package
	value    *types.Named
	stock    *types.Package
	startup  *typedIRStringIndexSource
	ptr      *types.Pointer
	fields   [2]*types.Var
	methods  map[*types.Func]bool
	slots    map[IRSymbolID]typedIRLocalStringBuilderSlot
	sites    map[IRValueID]typedIRLocalStringBuilderSite
}

func prepareTypedIRLocalStringBuilder(q *preparedTypedIRStock) (*typedIRLocalStringBuilder, error) {
	if q == nil || q.program == nil || q.bindings == nil {
		return nil, nil
	}
	p, b := q.program, q.bindings
	fail := func(reason string) (*typedIRLocalStringBuilder, error) {
		return nil, fmt.Errorf("unproved canonical local strings.Builder: %s", reason)
	}
	var stock *types.Package
	for _, t := range p.Types[1:] {
		named, ok := t.Go.(*types.Named)
		if !ok || named.Obj() == nil || named.Obj().Name() != "Builder" || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != "strings" || p.packageIDs[named.Obj().Pkg()] != 0 {
			continue
		}
		if stock != nil && stock != named.Obj().Pkg() {
			return fail("different actual canonical stock package")
		}
		stock = named.Obj().Pkg()
	}
	if stock == nil {
		return nil, nil
	}
	actual, err := q.owner.actualStockPackage("strings")
	if err != nil || actual != stock || q.stringIndex != nil || q.owner.nativeStringReader != nil || len(p.Packages) != 2 {
		return fail("separate ordinary selected strings package owner")
	}
	plan, err := q.proveLocalStringBuilder(b, stock)
	if err != nil {
		return nil, err
	}
	if plan == nil {
		return fail("missing actual local Builder proof")
	}
	// The existing source authenticator independently checks the complete
	// selected strings/stringslite private initializer inventory and exact
	// builder.go bytes, not an Index provider or operation grant.
	plan.startup, err = authenticateTypedIRStringIndexSource(p, stock)
	if err != nil {
		return nil, err
	}
	return plan, nil
}

func (q *preparedTypedIRStock) proveLocalStringBuilder(b *typedIRInstanceBindings, stock *types.Package) (*typedIRLocalStringBuilder, error) {
	if q == nil || q.program == nil || stock == nil || b == nil {
		return nil, nil
	}
	p := q.program
	fail := func(reason string) (*typedIRLocalStringBuilder, error) {
		return nil, fmt.Errorf("unproved canonical local strings.Builder: %s", reason)
	}
	obj, _ := stock.Scope().Lookup("Builder").(*types.TypeName)
	if obj == nil || obj.Pkg() != stock || obj.IsAlias() {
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
	if b != q.bindings || b.Program != p || b.Graph == nil || q.profile == nil || q.profile != p.StockProfile || q.owner == nil || q.owner.program != p || q.stringIndex != nil || q.owner.nativeStringReader != nil || len(p.Packages) != 2 || !typedIRMathPureOrdinaryCommand(p, p.StockProfile) || p.IntBits != 64 ||
		!stock.Complete() || typedIRParamLen(value.TypeParams()) != 0 {
		return fail("actual ordinary selected source profile")
	}
	frame := p.Function(p.Entry)
	if frame == nil || frame.Closure != 0 || frame.Receiver != 0 || frame.InitOwner ||
		len(frame.Captures) != 0 || len(frame.CapturedCells) != 0 || !typedIRStaticCallableFamilyBody(b, frame) {
		return fail("ordinary local command entry frame")
	}
	source := p.SourcePackage(frame.Package)
	if source == nil || source.Type == nil || source.Info == nil {
		return fail("actual source package")
	}
	direct := false
	for _, dep := range source.Type.Imports() {
		if dep == stock {
			direct = true
		}
	}
	if !direct {
		return fail("actual direct strings source import")
	}
	shape, ok := value.Underlying().(*types.Struct)
	if !ok || shape.NumFields() != 2 {
		return fail("actual nominal Builder record")
	}
	plan := &typedIRLocalStringBuilder{owner: q, bindings: b, frame: frame, source: source, value: value, stock: stock, ptr: types.NewPointer(value),
		methods: map[*types.Func]bool{}, slots: map[IRSymbolID]typedIRLocalStringBuilderSlot{}, sites: map[IRValueID]typedIRLocalStringBuilderSite{}}
	for j, name := range []string{"addr", "buf"} {
		field := shape.Field(j)
		if field.Name() != name || field.Pkg() != stock || field.Embedded() || shape.Tag(j) != "" {
			return fail("actual canonical Builder fields")
		}
		plan.fields[j] = field
	}
	if !types.Identical(plan.fields[0].Type(), plan.ptr) || !types.Identical(plan.fields[1].Type(), types.NewSlice(types.Typ[types.Byte])) {
		return fail("actual canonical private field types")
	}
	for name, sig := range map[string]struct{ params, results []types.Type }{
		"Len":         {nil, []types.Type{types.Typ[types.Int]}},
		"String":      {nil, []types.Type{types.Typ[types.String]}},
		"WriteString": {[]types.Type{types.Typ[types.String]}, []types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}},
		"WriteByte":   {[]types.Type{types.Typ[types.Byte]}, []types.Type{types.Universe.Lookup("error").Type()}},
	} {
		sel := types.NewMethodSet(plan.ptr).Lookup(stock, name)
		if sel == nil || len(sel.Index()) != 1 {
			return fail("actual Builder method set")
		}
		f, ok := sel.Obj().(*types.Func)
		if !ok || f.Origin() != f || f.Pkg() != stock {
			return fail("actual Builder method identity")
		}
		s, ok := f.Type().(*types.Signature)
		if !ok || s.Recv() == nil || !types.Identical(s.Recv().Type(), plan.ptr) ||
			!irStdSignature(typedIRStockCallableSignature(s), false, sig.params, sig.results) {
			return fail("actual Builder callable signature")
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
				if !ok || imported.Imported() != stock || imported.Pkg() != source.Type {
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
				plan.slots[slot] = typedIRLocalStringBuilderSlot{v, spec}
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
	// A nested type containing the stock record is not owned here. No unrelated storage or stock named/alias type is admitted.
	for _, t := range p.Types[1:] {
		if t.Go == nil {
			continue
		}
		a := types.Unalias(t.Go)
		if types.Identical(a, value) || types.Identical(a, plan.ptr) || types.Identical(a, value.Underlying()) {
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
		if named, ok := a.(*types.Named); ok && named.Obj().Pkg() == stock {
			return fail("unowned stock strings nominal storage")
		}
		if alias, ok := t.Go.(*types.Alias); ok && alias.Obj().Pkg() == stock {
			return fail("unowned stock strings alias storage")
		}
		if typedIRManualLocalResourceGoContains(a, value) {
			return fail("no other actual stock Builder storage shape")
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
						return fail("actual zero Builder declaration")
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
					return fail("sole actual zero Builder store")
				}
				initial = op.Inputs[0]
				z, ok := ix.producer(initial)
				if !ok || z.Op != IRZero || z.Span != p.SpanNode(s.spec) || len(z.Results) != 1 ||
					len(z.Inputs) != 0 || len(z.Places) != 0 || census.uses[initial] != 1 ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, initial), value) ||
					!ix.dominates(ix.positions[initial], typedIRStaticCallablePosition{block.ID, j}) {
					return fail("actual zero Builder value")
				}
				init = typedIRStaticCallablePosition{block.ID, j}
				stores[pid] = true
				zeroes[initial] = true
			}
		}
		if declaration.block == 0 || init.block == 0 || !ix.dominates(declaration, init) || census.symbols[slot] != 1 {
			return fail("complete ordinary local Builder initialization")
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
					return fail("actual original bound Builder method receipt")
				}
				id, ok := ast.Unparen(receipt.selector.X).(*ast.Ident)
				if !ok {
					return fail("actual lexical Builder receiver")
				}
				v, _ := source.Info.Uses[id].(*types.Var)
				if v != s.variable {
					continue
				}
				call := callBySelector[receipt.selector]
				if call == nil || seenCalls[call] || uses[id] || len(i.Inputs) != 1 || len(i.Results) != 1 || i.Receiver != IRReceiverPointer {
					return fail("direct nonescaping Builder call")
				}
				recv := i.Inputs[0]
				address, ok := ix.producer(recv)
				refAt := typedIRStaticCallablePosition{block.ID, j}
				if !ok || address.Op != IRAddress || address.Span != p.SpanNode(receipt.selector) || len(address.Places) != 1 || len(address.Inputs) != 0 || len(address.Results) != 1 ||
					census.uses[recv] != 1 || !ix.dominates(init, ix.positions[recv]) || !ix.dominates(ix.positions[recv], refAt) ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, recv), plan.ptr) {
					return fail("actual nonescaping Builder address producer")
				}
				pid := address.Places[0]
				if pid == 0 || int(pid) >= len(frame.Places) || frame.Places[pid].Kind != IRPlaceSymbol || frame.Places[pid].Symbol != slot || frame.Places[pid].Span != p.SpanNode(id) ||
					!x.symbol(id, pid, value) || addressPlaces[pid] || len(census.placeUses[pid]) != 1 || census.parents[pid] != 0 {
					return fail("actual Builder receiver lexical place")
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
							return fail("actual immediate bound Builder call")
						}
						invocation = typedIRStaticCallablePosition{bb.ID, k}
						actual = op
					}
				}
				sig := typedIRStockCallableSignature(method.Type())
				if invocation.block == 0 || !ix.dominates(refAt, invocation) || len(call.Args) != sig.Params().Len() || len(actual.Inputs) != sig.Params().Len() ||
					(len(actual.Results) != 0 && len(actual.Results) != sig.Results().Len()) {
					return fail("actual Builder operand/result arity")
				}
				x.after = refAt
				for k, arg := range call.Args {
					if !x.value(arg, actual.Inputs[k], sig.Params().At(k).Type(), invocation, 0, false) {
						return fail("actual original sampled byte/string operand")
					}
				}
				x.after = typedIRStaticCallablePosition{}
				for k, result := range actual.Results {
					if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, frame, result), sig.Results().At(k).Type()) {
						return fail("actual Builder transported result type")
					}
				}
				plan.sites[result] = typedIRLocalStringBuilderSite{receipt: receipt, call: call, method: method, slot: slot, address: recv, zero: initial, invocation: invocation, instruction: typedIRMethodSiteCloneInstruction(actual)}
				uses[id] = true
				seenCalls[call] = true
				addresses[recv] = true
				addressPlaces[pid] = true
			}
		}
	}
	if len(seenCalls) != len(callBySelector) || len(plan.sites) == 0 {
		return fail("complete original physical Builder method roster")
	}
	// Account for every actual source reference and every physical place
	// and value with this record or pointer type; no other stock use.
	for _, row := range p.Packages[1:] {
		if row.Source == nil || row.Source.Info == nil {
			return fail("actual complete source packages")
		}
		for id, object := range row.Source.Info.Uses {
			if object != nil && object.Pkg() == stock && object != obj {
				method, _ := object.(*types.Func)
				allowed := false
				for sel, call := range callBySelector {
					if sel.Sel == id && seenCalls[call] && plan.methods[method] {
						allowed = true
						break
					}
				}
				if row.Source != source || !allowed {
					return fail("unowned stock strings source occurrence")
				}
			}
			if object == obj && (row.Source != source || !typeUses[id]) {
				return fail("unowned Builder type source occurrence")
			}
			if v, ok := object.(*types.Var); ok && variables[v] != 0 && (row.Source != source || !uses[id]) {
				return fail("unowned Builder lexical use")
			}
		}
	}
	for _, f := range p.Functions {
		if f != nil {
			for _, block := range f.Blocks[1:] {
				for _, op := range block.Instrs {
					if op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) {
						continue
					}
					object := p.Symbols[op.Symbol].Object
					if object == nil || object.Pkg() != stock {
						continue
					}
					method, _ := object.(*types.Func)
					if f != frame || op.Op != IRMethodRef || !plan.methods[method] || len(op.Results) != 1 || plan.sites[op.Results[0]].receipt == nil {
						return fail("unowned physical strings operation")
					}
				}
			}
		}
		if f == nil {
			return fail("actual complete physical frames")
		}
		for _, slot := range append(append([]IRSymbolID{}, f.Captures...), f.CapturedCells...) {
			if plan.slots[slot].variable != nil {
				return fail("escaping Builder capture")
			}
		}
		for j, place := range f.Places[1:] {
			typ := typedIRMethodSiteType(p, place.Type)
			if typ == nil {
				continue
			}
			slot := plan.slots[place.Symbol]
			if !types.Identical(typ, value) && !types.Identical(typ, plan.ptr) && slot.variable == nil {
				continue
			}
			if f != frame || slot.variable == nil || place.Kind != IRPlaceSymbol || !types.Identical(typ, value) {
				return fail("unowned physical Builder storage")
			}
			pid := IRPlaceID(j + 1)
			if stores[pid] || addressPlaces[pid] {
				continue
			}
			if len(census.placeUses[pid]) != 0 || census.parents[pid] != 0 ||
				(place.Span != p.SpanNode(slot.spec) && place.Span != p.SpanNode(slot.spec.Names[0])) {
				return fail("unowned actual Builder place")
			}
		}
		for _, v := range f.Values[1:] {
			t := typedIRMethodSiteType(p, v.Type)
			if t == nil {
				continue
			}
			if types.Identical(t, value) {
				if f != frame || !zeroes[v.ID] {
					return fail("unowned Builder value or copy")
				}
			}
			if types.Identical(t, plan.ptr) {
				if f != frame || !addresses[v.ID] {
					return fail("unowned Builder pointer or escape")
				}
			}
		}
	}
	return plan, nil
}

func (r *typedIRLocalStringBuilder) method(obj types.Object) bool {
	f, _ := obj.(*types.Func)
	return r != nil && r.methods[f]
}
func (r *typedIRLocalStringBuilder) owns(source, dep *types.Package) bool {
	return r != nil && r.owner != nil && r.source != nil && r.source.Type == source && r.stock == dep && r.startup != nil && r.startup.program == r.owner.program && r.startup.stock == dep && r.startup.profile == r.owner.profile && r.revalidate()
}
func (r *typedIRLocalStringBuilder) recheckStartup() error {
	if !r.revalidate() {
		return fmt.Errorf("changed actual local strings.Builder proof")
	}
	current, err := authenticateTypedIRStringIndexSource(r.owner.program, r.stock)
	if err != nil {
		return err
	}
	if r.startup == nil || *current != *r.startup {
		return fmt.Errorf("changed actual selected strings startup for local Builder")
	}
	return nil
}
func (r *typedIRLocalStringBuilder) revalidate() bool {
	if r == nil || r.owner == nil || r.owner.stringBuilder != r || r.source == nil || r.stock == nil || r.startup == nil || r.startup.program != r.owner.program || r.startup.stock != r.stock || r.startup.profile != r.owner.profile {
		return false
	}
	fresh, e := r.owner.proveLocalStringBuilder(r.bindings, r.stock)
	if e != nil || fresh == nil || fresh.frame != r.frame || fresh.source != r.source || fresh.value != r.value || fresh.stock != r.stock || fresh.fields != r.fields || !reflect.DeepEqual(fresh.methods, r.methods) || !types.Identical(fresh.ptr, r.ptr) ||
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
func (r *typedIRLocalStringBuilder) checkedMethod(f *IRFunction, i IRInstr) (typedIRLocalStringBuilderSite, error) {
	if r != nil && f == r.frame && len(i.Results) == 1 {
		s, ok := r.sites[i.Results[0]]
		if ok && s.receipt != nil && typedIRSameCheckedMethodInstruction(s.receipt.instruction, i) && r.revalidate() {
			return s, nil
		}
	}
	return typedIRLocalStringBuilderSite{}, irUnsupported(i.Span, "different actual proved local Builder method site")
}
func (r *typedIRLocalStringBuilder) instruction(e irRustEmitter, i IRInstr) (string, error) {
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
		return "", irUnsupported(i.Span, "different actual Builder pointer carrier")
	}
	shape, ok := e.memoryShape(ptr.Elem)
	if !ok || shape.Kind != IRTypeStruct || len(shape.Fields) != 2 {
		return "", irUnsupported(i.Span, "different actual Builder record carrier")
	}
	names := [2]string{}
	for j, f := range r.fields {
		if shape.Fields[j].Name != f.Name() || !typedIRMethodSiteIdentical(typedIRMethodSiteType(e.p, shape.Fields[j].Type), f.Type()) {
			return "", irUnsupported(i.Span, "different actual Builder field carrier")
		}
		rust, err := e.rustType(shape.Fields[j].Type)
		if err != nil {
			return "", err
		}
		if j == 1 && rust != "crate::go_memory::Slice<u8>" {
			return "", irUnsupported(i.Span, "different actual Builder field Rust type")
		}
		names[j] = e.memoryFieldName(j, f.Name())
	}
	sig := typedIRStockCallableSignature(s.method.Type())
	a, ret, err := e.interfaceMethodTypes(sig)
	if err != nil {
		return "", err
	}
	buf := fmt.Sprintf("let buf = receiver.deref_place().field(1, |v| &v.%s, |v| &mut v.%s); ", names[1], names[1])
	body := project + buf
	// The checked source and physical census excludes all copies,
	// aliases, unsafe observations and unknown operations. The real
	// copyCheck's self-pointer state is therefore unobservable. Appending
	// uses owned bytes; String snapshots cannot be changed by later writes.
	switch s.method.Name() {
	case "Len":
		body += "buf.load().len()"
	case "String":
		body += "buf.load().to_vec()"
	case "WriteString":
		body += "let n = i64::try_from(arguments.0.len()).expect(\"Go int overflow\"); let mut data = buf.load().to_vec(); data.extend_from_slice(&arguments.0); buf.store(crate::go_memory::Slice::literal(data)); (n, crate::go_interface::InterfaceValue::nil())"
	case "WriteByte":
		body += "let mut data = buf.load().to_vec(); data.push(arguments.0); buf.store(crate::go_memory::Slice::literal(data)); crate::go_interface::InterfaceValue::nil()"
	default:
		return "", irUnsupported(i.Span, "different actual Builder operation")
	}
	expr := fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }", capture, a, ret, a, ret, body)
	return e.value(i.Results[0]) + " = " + expr + ";\n", nil
}
