package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// Bind only the actual physical direct Println's one lexical error
// argument to its current pack/box/load. The copied normalized IRCall
// from planDeferredFmt has no corresponding physical direct IRCall.
// This structural observer has no provider or startup authority.
func (d *typedIRFmtDomain) directPrintlnLocalErrorLoad(i IRInstr) IRValueID {
	if d == nil || d.q == nil || d.fn == nil || d.plan == nil || d.plan.kind != typedIRStdPrintln ||
		d.spec != nil || i.Op != IRCall || i.Symbol == 0 || i.Callee != 0 || i.Closure != 0 ||
		i.Receiver != IRReceiverNone || i.DeclaringReceiver != 0 || len(i.FieldPath) != 0 ||
		len(i.Places) != 0 || i.Ellipsis || i.Spread || len(i.Inputs) != 1 || len(i.Results) != 0 {
		return 0
	}
	q, f := d.q, d.fn
	p, b := q.program, q.familyBindings
	if p == nil || b == nil || b.Program != p || b.Graph == nil || p.Function(f.Symbol) != f ||
		int(i.Symbol) >= len(p.Symbols) || checkTypedIRStockExternalInstance(p, b, i) != nil {
		return 0
	}

	// Do not run the source or whole-body census for ordinary scalar or
	// multi-argument Println sites. The existing fallback still owns them.
	packed, yes := d.defs[i.Inputs[0]]
	if !yes || packed.Op != IRComposite || len(packed.Inputs) != 1 { return 0 }
	boxed, yes := d.defs[packed.Inputs[0]]
	if !yes || boxed.Op != IRBox || len(boxed.Inputs) != 1 { return 0 }
	sampled, yes := d.defs[boxed.Inputs[0]]
	if !yes || sampled.Op != IRLoad || len(sampled.Places) != 1 ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, boxed.Inputs[0]), types.Universe.Lookup("error").Type()) { return 0 }

	// A direct-site certificate, not merely a caller-normalized operation.
	found := 0
	for _, block := range f.Blocks {
		for _, op := range block.Instrs {
			// Existing fmt census omits the separate channel/send sample
			// fields in SelectCases. Do not broaden its sole-use receipt.
			if len(op.SelectCases) != 0 || op.SelectDefault { return 0 }
			if op.Op == IRCall && reflect.DeepEqual(op, i) { found++ }
		}
	}
	if found != 1 { return 0 }
	stock, err := q.actualStockPackage("fmt")
	fn, ok := p.Symbols[i.Symbol].Object.(*types.Func)
	if err != nil || stock == nil || !stock.Complete() || !ok || fn == nil ||
		fn.Pkg() != stock || fn.Origin() != fn || stock.Scope().Lookup("Println") != fn {
		return 0
	}
	sig, ok := fn.Type().(*types.Signature)
	errorType := types.Universe.Lookup("error").Type()
	packType := types.NewSlice(types.Universe.Lookup("any").Type())
	if !ok || !irStdSignature(sig, true, []types.Type{packType}, []types.Type{types.Typ[types.Int], errorType}) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, i.Type), sig) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, i.Inputs[0]), packType) {
		return 0
	}
	src := p.SourcePackage(f.Package)
	if src == nil || src.Type == nil || src.Info == nil { return 0 }
	imported := false
	for _, dep := range src.Type.Imports() {
		if dep == stock { imported = true }
	}
	if !imported { return 0 }
	accept := func(x ast.Expr) bool {
		call, yes := ast.Unparen(x).(*ast.CallExpr)
		if !yes || call.Ellipsis.IsValid() || len(call.Args) != 1 { return false }
		sel, yes := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !yes || src.Info.Selections[sel] != nil || src.Info.Uses[sel.Sel] != fn { return false }
		qual, yes := ast.Unparen(sel.X).(*ast.Ident)
		if !yes { return false }
		pkg, yes := src.Info.Uses[qual].(*types.PkgName)
		if !yes || pkg == nil || pkg.Imported() != stock { return false }
		ref, yes := b.Graph.Resolve(f.Instance, call.Fun)
		return yes && ref.Kind == typedIRDirectFunction && ref.Instance == i.Instance &&
			ref.Origin == fn && ref.Signature != nil && types.Identical(ref.Signature, sig)
	}
	expr, _, _, ok := typedIRWorkerLocalSource(b, f, i.Span, accept)
	if !ok || expr == nil { return 0 }
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || f.Body == nil { return 0 }
	stmt, ok := parentNodes(f.Body)[call].(*ast.ExprStmt)
	if !ok || ast.Unparen(stmt.X) != call { return 0 }
	arg, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	if !ok { return 0 }
	obj, ok := src.Info.Uses[arg].(*types.Var)
	if !ok || obj == nil || !types.Identical(obj.Type(), errorType) { return 0 }
	slot := b.locals[f.Instance][obj]
	if slot == 0 || int(slot) >= len(p.Symbols) || p.Symbols[slot].Object != obj ||
		!d.locals[slot] || d.escaped[slot] { return 0 }
	values, boxes, err := d.directStringPrintBoxes(i, "fmt.Println")
	if err != nil || len(values) != 1 || len(boxes) != 1 || len(boxes[0].Inputs) != 1 { return 0 }
	v := boxes[0].Inputs[0]
	load, ok := d.defs[v]
	if !ok || load.Op != IRLoad || len(load.Inputs) != 0 || len(load.Places) != 1 ||
		len(load.Results) != 1 || load.Results[0] != v || d.uses[v] != 1 ||
		load.Span != p.SpanNode(arg) ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, v), errorType) {
		return 0
	}
	pid := load.Places[0]
	if pid == 0 || int(pid) >= len(f.Places) { return 0 }
	place := f.Places[pid]
	if place.Kind != IRPlaceSymbol || place.Symbol != slot || place.Span != p.SpanNode(arg) ||
		place.Type != p.Symbols[slot].Type || load.Type != place.Type { return 0 }
	return v
}

// This consumes a checked reaching store, not a new family, nilness,
// startup or stock provider. It is deliberately limited to the first
// ordinary default-layout, direct Println sink. Archive enrollment is
// a separate transaction and not part of this preliminary insertion.
func (d *typedIRFmtDomain) checkedFmtLocalErrorCallWrite(v IRValueID, slot IRSymbolID) (IRValueID, bool) {
	if d == nil || d.q == nil || d.fn == nil || d.plan == nil ||
		d.plan.kind != typedIRStdPrintln || d.spec != nil || d.definite[v] ||
		d.localErrorPrintlnLoad != v {
		return 0, false
	}
	q, f := d.q, d.fn
	p, b := q.program, q.familyBindings
	if !typedIRLocalErrorOrdinaryProfile(p, b) ||
		!q.inventoryPending || !q.nativeReturnBuilding || q.stock != nil ||
		slot == 0 || int(slot) >= len(p.Symbols) || !d.locals[slot] ||
		d.escaped[slot] || p.Symbols[slot].Global || len(d.writes[slot]) < 2 {
		return 0, false
	}
	obj, ok := p.Symbols[slot].Object.(*types.Var)
	if !ok || obj == nil || !types.Identical(obj.Type(), types.Universe.Lookup("error").Type()) ||
		b.locals[f.Instance][obj] != slot {
		return 0, false
	}
	src := p.SourcePackage(f.Package)
	if src == nil || src.Type == nil || src.Info == nil || f.Body == nil {
		return 0, false
	}

	w, ok := typedIRObserveLocalErrorWrite(p, b, f, obj, v)
	if !ok || w.Value == 0 || w.Value == v || w.Block == 0 ||
		int(w.Block) >= len(f.Blocks) || w.Row < 0 || w.Row >= len(f.Blocks[w.Block].Instrs) {
		return 0, false
	}
	store := f.Blocks[w.Block].Instrs[w.Row]
	if store.Op != IRStore || len(store.Places) != len(store.Inputs) ||
		w.Ordinal < 0 || w.Ordinal >= len(store.Inputs) || store.Inputs[w.Ordinal] != w.Value {
		return 0, false
	}
	pid := store.Places[w.Ordinal]
	if pid == 0 || int(pid) >= len(f.Places) || f.Places[pid].Kind != IRPlaceSymbol ||
		f.Places[pid].Symbol != slot {
		return 0, false
	}
	censused := false
	for _, id := range d.writes[slot] {
		if id == w.Value { censused = true }
	}
	producer, ok := d.defs[w.Value]
	if !censused || !ok || producer.Op != IRCall || producer.Callee != 0 ||
		producer.Receiver != IRReceiverNone || producer.Closure != 0 || len(producer.Places) != 0 {
		return 0, false
	}

	// Bind the source assignment, the lexical destination and the actual
	// direct call's Go result ordinal. The Store row's ordinal need not
	// equal the call's ordinal (a lowering may split a multi-store).
	matches := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		a, yes := n.(*ast.AssignStmt)
		if !yes || a.Tok != token.ASSIGN || p.SpanNode(a) != store.Span || len(a.Rhs) != 1 {
			return true
		}
		call, yes := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if !yes || p.SpanNode(call) != producer.Span || len(a.Lhs) != len(producer.Results) {
			return true
		}
		sel, yes := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !yes { return true }
		qual, yes := sel.X.(*ast.Ident)
		if !yes { return true }
		pkg, yes := src.Info.Uses[qual].(*types.PkgName)
		if !yes || pkg == nil || pkg.Imported() == nil { return true }
		for ordinal, left := range a.Lhs {
			id, yes := left.(*ast.Ident)
			if !yes || src.Info.Uses[id] != obj || p.SpanNode(id) != f.Places[pid].Span ||
				producer.Results[ordinal] != w.Value {
				continue
			}
			caller, target, err := q.checkedNativeReturnProducer(f, producer, ordinal)
			if err != nil || caller != src.Type || target == nil || src.Info.Uses[sel.Sel] != target ||
				target.Pkg() != pkg.Imported() || !types.Identical(src.Info.TypeOf(call.Fun), target.Type()) {
				continue
			}
			ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
			if !ok || ref.Kind != typedIRDirectFunction || ref.Origin != target ||
				ref.Instance != producer.Instance || ref.Signature == nil ||
				!types.Identical(ref.Signature, target.Type()) {
				continue
			}
			matches++
		}
		return true
	})
	if matches != 1 { return 0, false }
	return w.Value, true
}
