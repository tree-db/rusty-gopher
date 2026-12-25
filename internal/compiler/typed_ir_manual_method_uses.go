package compiler

// The selected local value method uses the ordinary concrete Go
// receiver-copy/callable lowering. Its first explicit manual boundary
// admits only the original immediate source invocation, never a saved
// callable, pointer/embedded receiver, or dynamic interface dispatch.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type typedIRManualMethodSourceKey struct {
	instance IRInstanceID
	selector *ast.SelectorExpr
}

func typedIRManualMethodRefMatches(ref typedIRCallableRef, own *typedIRManualBinding) bool {
	if own == nil || own.decl == nil || own.function == nil || own.decl.receiver == nil {
		return false
	}
	d := own.decl
	sel := ref.Selection
	if d.spec.ReceiverMode == typedIRManualPointerReceiverMode || d.lifecycle!=nil&&d.spec.ReceiverMode==typedIROwnedV7ReceiverMode {
		return typedIRManualPointerMethodRefMatches(ref, own)
	}
	if d.spec.ReceiverMode != typedIRManualValueReceiverMode {
		return false
	}
	if ref.Kind != typedIRBoundMethod || ref.Origin != d.origin ||
		ref.Instance != own.function.Instance || ref.Closure != 0 ||
		ref.DynamicInterface || ref.Indirect || ref.ReceiverMode != typedIRCopyReceiver ||
		ref.ReceiverBase == nil || len(ref.ReceiverPath) != 0 ||
		sel == nil || sel.Kind() != types.MethodVal || sel.Obj() != d.origin ||
		sel.Indirect() || len(sel.Index()) != 1 ||
		!typedIRMethodSiteIdentical(sel.Recv(), d.receiver) ||
		!typedIRMethodSiteIdentical(ref.ReceiverType, d.receiver) ||
		!typedIRMethodSiteIdentical(ref.DeclaredReceiver, d.receiver) ||
		ref.Signature == nil || ref.Signature.Recv() != nil {
		return false
	}
	ordinary := typedIRSignatureWithoutReceiver(d.signature)
	return ordinary != nil && types.Identical(ref.Signature, ordinary)
}

func typedIRManualMethodValueProducer(f *IRFunction, value IRValueID) (IRInstr, IRBlockID, int, bool) {
	var found IRInstr
	var block IRBlockID
	index, count := -1, 0
	if f == nil || len(f.Blocks) < 2 || value == 0 || int(value) >= len(f.Values) || f.Values[value].ID != value {
		return found, 0, -1, false
	}
	for _, b := range f.Blocks[1:] {
		for j, i := range b.Instrs {
			for _, result := range i.Results {
				if result == value {
					found, block, index = i, b.ID, j
					count++
				}
			}
		}
	}
	return found, block, index, count == 1
}

// One actual SSA use, not an inference about signatures or source
// adjacency. References through any evaluated Place or terminator
// are also uses and cannot escape this first direct-call boundary.
func typedIRManualMethodOnlyUse(f *IRFunction, value IRValueID) (IRBlockID, int, bool, bool) {
	if f == nil || value == 0 || len(f.Blocks) < 2 || len(f.Places) == 0 {
		return 0, -1, false, false
	}
	var block IRBlockID
	index, count := -1, 0
	callee := false
	for _, place := range f.Places[1:] {
		if place.Base == value || place.Index == value {
			return 0, -1, false, false
		}
	}
	for _, b := range f.Blocks[1:] {
		for j, i := range b.Instrs {
			if i.Callee == value {
				block, index, callee = b.ID, j, true
				count++
			}
			for _, input := range i.Inputs {
				if input == value {
					block, index, callee = b.ID, j, false
					count++
				}
			}
		}
		for _, input := range b.Term.Inputs {
			if input == value {
				return 0, -1, false, false
			}
		}
	}
	return block, index, callee, count == 1
}

func typedIRCheckedManualValueMethodUse(p *IRProgram, b *typedIRInstanceBindings, f *IRFunction,
	block IRBlockID, index int, own *typedIRManualBinding) (typedIRManualMethodSourceKey, error) {
	var key typedIRManualMethodSourceKey
	fail := func(span IRSpan) (typedIRManualMethodSourceKey, error) {
		return key, irUnsupported(span, "manual value method requires the actual direct nonpromoted owned receiver call")
	}
	if p == nil || b == nil || b.Program != p || b.Graph == nil || f == nil ||
		own == nil || own.decl == nil || own.decl.receiver == nil || own.function == nil ||
		block == 0 || int(block) >= len(f.Blocks) || f.Blocks[block].ID != block ||
		index <= 0 || index >= len(f.Blocks[block].Instrs) {
		return fail(IRSpan{})
	}
	i := f.Blocks[block].Instrs[index]
	d := own.decl
	mode := IRReceiverCopy
	if d.spec.ReceiverMode == typedIRManualPointerReceiverMode || d.lifecycle!=nil&&d.spec.ReceiverMode==typedIROwnedV7ReceiverMode {
		mode = IRReceiverPointer
	}
	if !typedIRCheckedMethodInstructionShape(i) || i.Receiver != mode ||
		len(i.FieldPath) != 0 || i.Symbol != own.function.Symbol ||
		i.Instance != own.function.Instance || own.receiver == 0 ||
		i.Span.File == 0 || int(i.Span.File) >= len(p.Files) {
		return fail(i.Span)
	}
	target := b.Graph.Instance(i.Instance)
	if target == nil || target.External || target.InitOwner || target.Origin != d.origin ||
		target.Manual != d || target.Decl != d.decl || target.Package != d.pkg ||
		b.functions[i.Instance] != i.Symbol || p.Function(i.Symbol) != own.function ||
		i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) ||
		p.Symbols[i.Symbol].Object != d.origin || p.Symbols[i.Symbol].External ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, own.receiver), d.signature.Recv().Type()) {
		return fail(i.Span)
	}
	sample, callable := i.Inputs[0], i.Results[0]
	sampleOp, sb, si, ok := typedIRManualMethodValueProducer(f, sample)
	if !ok || sb != block || si != index-1 || len(sampleOp.Results) != 1 ||
		sampleOp.Results[0] != sample || f.Values[sample].Span != sampleOp.Span ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, sample), d.signature.Recv().Type()) {
		return fail(i.Span)
	}
	sb, si, sc, ok := typedIRManualMethodOnlyUse(f, sample)
	if !ok || sb != block || si != index || sc {
		return fail(i.Span)
	}
	_, cb, ci, ok := typedIRManualMethodValueProducer(f, callable)
	if !ok || cb != block || ci != index {
		return fail(i.Span)
	}
	cb, ci, cc, ok := typedIRManualMethodOnlyUse(f, callable)
	if !ok || cb != block || ci <= index || !cc {
		return fail(i.Span)
	}
	invoke := f.Blocks[block].Instrs[ci]
	if invoke.Op != IRCall || invoke.Callee != callable || invoke.Symbol != 0 || invoke.Instance != 0 ||
		invoke.Closure != 0 || invoke.Receiver != IRReceiverNone || invoke.DeclaringReceiver != 0 ||
		len(invoke.FieldPath) != 0 || len(invoke.Places) != 0 || invoke.Spread || invoke.Ellipsis ||
		invoke.BoundMask != 0 || len(invoke.CompositeKeys) != 0 || invoke.Token != token.ILLEGAL ||
		invoke.Constant != nil || invoke.Index != 0 || invoke.Span.File != i.Span.File {
		return fail(i.Span)
	}
	// Match the actual original CallExpr, not an independently stored
	// method value with a coincidentally compatible callable signature.
	file := p.Files[i.Span.File]
	if file.AST == nil || file.Source == nil || file.Package != f.Package ||
		p.fileIDs[file.AST] != i.Span.File {
		return fail(i.Span)
	}
	var call *ast.CallExpr
	var source *Package
	count := 0
	ast.Inspect(file.AST, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok || p.SpanNode(c) != invoke.Span || p.SpanNode(c.Fun) != i.Span {
			return true
		}
		q, parent := typedIRMethodSiteSourceOwner(b, f, c)
		r, owner := typedIRMethodSiteSourceOwner(b, f, c.Fun)
		if q != nil && q == r && parent != nil && parent == owner && parent == b.Graph.Instance(f.Instance) {
			call, source = c, q
			count++
		}
		return true
	})
	if count != 1 || call == nil || source == nil || source.Info == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != d.signature.Params().Len() {
		return fail(i.Span)
	}
	selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selector == nil {
		return fail(i.Span)
	}
	ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
	if !ok || !typedIRManualMethodRefMatches(ref, own) ||
		ref.Selection != source.Info.Selections[selector] || ref.ReceiverBase != selector.X ||
		!typedIRMethodSiteIdentical(source.Info.TypeOf(selector.X), d.signature.Recv().Type()) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, i.Type), ref.Signature) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, callable), ref.Signature) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, invoke.Type), ref.Signature) {
		return fail(i.Span)
	}
	receiverExpr := ast.Unparen(selector.X)
	sourceSpan := p.SpanNode(receiverExpr)
	if sourceSpan.File != i.Span.File {
		return fail(i.Span)
	}
	if source.Info.Types[receiverExpr].Addressable() {
		if sampleOp.Op != IRLoad || len(sampleOp.Places) != 1 || sampleOp.Span != i.Span {
			return fail(i.Span)
		}
		id := sampleOp.Places[0]
		if id == 0 || int(id) >= len(f.Places) || f.Places[id].ID != id ||
			f.Places[id].Span != sourceSpan ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, f.Places[id].Type), d.signature.Recv().Type()) {
			return fail(i.Span)
		}
	} else if sampleOp.Span != sourceSpan && sampleOp.Span != p.SpanNode(selector.X) {
		return fail(i.Span)
	}
	// The receiver creation must precede each actual sampled argument.
	// Intervening ordinary argument effects are deliberately preserved.
	if len(invoke.Inputs) != len(own.params) ||
		(len(invoke.Results) != 0 && len(invoke.Results) != len(own.results)) {
		return fail(i.Span)
	}
	for j, value := range invoke.Inputs {
		_, ab, ai, ok := typedIRManualMethodValueProducer(f, value)
		if !ok || ab != block || ai <= index || ai >= ci ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, value), d.signature.Params().At(j).Type()) ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, own.params[j]), d.signature.Params().At(j).Type()) {
			return fail(i.Span)
		}
	}
	for j, value := range invoke.Results {
		_, rb, ri, ok := typedIRManualMethodValueProducer(f, value)
		if !ok || rb != block || ri != ci ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, value), d.signature.Results().At(j).Type()) ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, own.results[j]), d.signature.Results().At(j).Type()) {
			return fail(i.Span)
		}
	}
	return typedIRManualMethodSourceKey{instance: f.Instance, selector: selector}, nil
}

// Same final actual manual body binding census, same expanded graph,
// and complete physical original selected method references. The normal
// receiverless manual census remains independently required.
func verifyTypedIRManualMethodUses(p *IRProgram, b *typedIRInstanceBindings, actual map[IRSymbolID]*typedIRManualBinding) error {
	methods := map[IRSymbolID]*typedIRManualBinding{}
	origins := map[*types.Func]*typedIRManualBinding{}
	for symbol, own := range actual {
		if own == nil || own.decl == nil || own.decl.receiver == nil {
			continue
		}
		if p == nil || p.manualPlan == nil || b == nil || b.Program != p || b.Graph == nil ||
			b.Graph.expanded != len(b.Graph.instances) || b.Graph.manualPlan != p.manualPlan ||
			own.bindings != b || own.function == nil || own.function.Symbol != symbol ||
			p.Function(symbol) != own.function || p.manualBodies[symbol] != own ||
			p.manualPlan.declaration(own.decl.origin) != own.decl || origins[own.decl.origin] != nil {
			return fmt.Errorf("different actual selected manual value method owner")
		}
		methods[symbol] = own
		origins[own.decl.origin] = own
	}
	if len(methods) == 0 {
		return nil
	}
	expected := map[typedIRManualMethodSourceKey]*typedIRManualBinding{}
	for id, refs := range b.Graph.refs {
		for expression, ref := range refs {
			own := origins[ref.Origin]
			if own == nil {
				continue
			}
			selector, _ := expression.(*ast.SelectorExpr)
			if selector == nil || !typedIRManualMethodRefMatches(ref, own) {
				return irUnsupported(p.SpanNode(expression), "manual value method has an unsupported original callable reference")
			}
			key := typedIRManualMethodSourceKey{instance: id, selector: selector}
			if expected[key] != nil {
				return fmt.Errorf("duplicate original selected manual method reference")
			}
			expected[key] = own
		}
	}
	seen := map[typedIRManualMethodSourceKey]bool{}
	seenMethods := map[*typedIRManualBinding]bool{}
	for _, f := range p.Functions {
		if f == nil || len(f.Blocks) < 2 || len(f.Values) == 0 || len(f.Places) == 0 {
			return fmt.Errorf("missing actual selected manual method caller")
		}
		// A selected method symbol is a function, never an actual
		// local/global/capture Place or formal storage slot.
		for _, place := range f.Places[1:] {
			if methods[place.Symbol] != nil {
				return irUnsupported(place.Span, "manual value method cannot be used as a storage Place")
			}
		}
		for _, slots := range [][]IRSymbolID{f.Params, f.Results, f.Locals, f.Captures, f.CapturedCells, []IRSymbolID{f.Receiver}} {
			for _, symbol := range slots {
				if methods[symbol] != nil {
					return fmt.Errorf("manual value method cannot be used as a formal or capture slot")
				}
			}
		}
		for _, block := range f.Blocks[1:] {
			for j, i := range block.Instrs {
				own := methods[i.Symbol]
				if own == nil {
					continue
				}
				if i.Op == IRManualInvoke && f == own.function {
					continue // independently exact wrapper-only body
				}
				if i.Op != IRMethodRef {
					return irUnsupported(i.Span, "manual value method reference has no ordinary direct invocation")
				}
				key, err := typedIRCheckedManualValueMethodUse(p, b, f, block.ID, j, own)
				if err != nil {
					return err
				}
				if expected[key] != own || seen[key] {
					return irUnsupported(i.Span, "different actual original selected manual method source census")
				}
				seen[key] = true
				seenMethods[own] = true
			}
		}
	}
	if len(seen) != len(expected) {return fmt.Errorf("incomplete actual direct manual value method use census")}
 for _,own:=range methods{if !seenMethods[own]&&(p.ownedV7==nil||!p.ownedV7.derivedMissingDirect(own)){return fmt.Errorf("incomplete actual direct manual value method use census")}}
	return nil
}

// Check the same final actual interface inventory. A locally selected
// manual method must not gain an alternate boxed/promoted/dynamic or
// formatter callback entry through the existing general planner.
func verifyTypedIRManualMethodInterfaceScope(p *IRProgram, b *typedIRInstanceBindings, q *typedIRInterfacePlanner) error {
	origins := map[*types.Func]bool{}
	if p != nil && p.manualPlan != nil {
		for _, d := range p.manualPlan.decls {
			if d != nil && d.receiver != nil {
				origins[d.origin] = true
			}
		}
	}
	if len(origins) == 0 {
		return nil
	}
	if b == nil || b.Program != p || b.Graph == nil || b.Graph.manualPlan != p.manualPlan ||
		q == nil || q.program != p || q.familyBindings != b || q.inventoryPending {
		return fmt.Errorf("missing actual final interface scope for manual value method")
	}
	var derived *typedIROwnedV10DynamicProof
 if p.ownedV7!=nil&&p.ownedV7.manifest.Schema==typedIROwnedV10Schema{
  var err error;derived,err=p.ownedV7.verifyDerivedDynamicScope(p,b,q);if err!=nil{return err}
 }
 seen := map[IRTypeID]bool{}
	for _, d := range q.dynamic {
		if d == nil || d.ID == 0 || seen[d.ID] ||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, d.ID), d.Go) {
			return fmt.Errorf("different actual dynamic type inventory for manual value method")
		}
		seen[d.ID] = true
		if !q.boxed[d.ID] && q.fmtNestedMethods[d.ID] == 0 {
			continue
		}
		for _, m := range d.Methods {
			if m.Method == nil || m.Selection == nil {
				return fmt.Errorf("missing actual dynamic method inventory")
			}
			if origins[m.Method.Origin()] && (q.boxed[d.ID] || q.fmtNestedMethods[d.ID] == m.ID) {
    if derived==nil||d.ID!=derived.childID||q.fmtNestedMethods[d.ID]!=0||!derived.selectedMethod(m.Selection,m.Method.Origin(),q.methodSymbols[m.Selection]){return fmt.Errorf("manual value method cannot be selected through a boxed or dynamic receiver")}
   }
		}
	}
	for id, boxed := range q.boxed {
		if boxed && !seen[id] {
			return fmt.Errorf("missing actual boxed type inventory for manual value method")
		}
	}
	for id, method := range q.fmtNestedMethods {
		if method != 0 && !seen[id] {
			return fmt.Errorf("missing actual nested formatter type inventory for manual value method")
		}
	}
	for selection := range q.methodSymbols {
		if selection == nil {
			return fmt.Errorf("missing actual interface method selection")
		}
		if method, ok := selection.Obj().(*types.Func); ok && origins[method.Origin()] {
   if derived==nil||!derived.selectedMethod(selection,method.Origin(),q.methodSymbols[selection]){return fmt.Errorf("manual value method cannot be selected through an interface method")}
  }
	}
	return nil
}
