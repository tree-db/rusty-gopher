package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// Explicit manually-owned local function body. This helper requires
// the separate common IR manual marker, verified source plan and real
// checked concrete shell. It never scans or interprets original body
// syntax, chooses fallback code, or modifies package initialization.
//
// The only allowed wrapper body is ordered formal loads, one actual
// typed manual invocation, and its ordered ordinary return. The user
// Rust source is an independently retained asset, not source text in IR.
func lowerTypedIRManualBody(p *IRProgram, b *typedIRInstanceBindings,
	f *IRFunction) error {
	if p == nil || p.manualPlan == nil || b == nil || f == nil ||
		b.Program != p || f.ManualAdapter <= 0 {
		return fmt.Errorf("missing actual manual local body owner")
	}
	bound, err := p.manualPlan.bind(b, f)
	if err != nil {
		return err
	}
	if b.Graph == nil || b.Graph.manualPlan != p.manualPlan {
		return fmt.Errorf("manual local body has different checked graph owner")
	}
	manual, err := b.Graph.checkedManualInstance(b.Graph.Instance(f.Instance))
	if err != nil { return err }
	if manual != bound.decl || bound.decl.id != f.ManualAdapter || len(f.Locals) != 0 ||
		len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		f.RangeDeferOwner != 0 ||
		f.Entry != 1 || len(f.Blocks) != 2 || f.Blocks[1].ID != f.Entry ||
		len(f.Values) != 1 || len(f.Places) != 1 ||
		f.Blocks[1].Term.Kind != IRTermInvalid || len(f.Blocks[1].Instrs) != 0 ||
		p.manualBodies[f.Symbol] != nil {
		return fmt.Errorf("manual local body is not the actual pristine checked shell")
	}
	span := p.Span(f.File, f.Decl)
	if span.File != f.File || span.End <= span.Start {
		return fmt.Errorf("manual local body lacks actual original declaration span")
	}
	formals, types := typedIRManualFormalInputs(bound,f)
	inputs := make([]IRValueID, 0, len(types))
	for j, id := range formals {
		t := types[j]
		place := f.NewPlace(IRPlace{Kind: IRPlaceSymbol, Type: t, Symbol: id, Span: span})
		value := f.NewValue(t, span)
		f.Emit(f.Entry, IRInstr{Op: IRLoad, Type: t,
			Places: []IRPlaceID{place}, Results: []IRValueID{value}, Span: span})
		inputs = append(inputs, value)
	}
	results := make([]IRValueID, 0, len(bound.results))
	for _, t := range bound.results {
		results = append(results, f.NewValue(t, span))
	}
	f.Emit(f.Entry, IRInstr{Op: IRManualInvoke, Type: f.Signature,
		Symbol: f.Symbol, Instance: f.Instance,
		Inputs: inputs, Results: results, Span: span})
	f.Terminate(f.Entry, IRTerminator{Kind: IRReturn,
		Inputs: append([]IRValueID(nil), results...), Span: span})
	if p.manualBodies == nil {
		p.manualBodies = map[IRSymbolID]*typedIRManualBinding{}
	}
	p.manualBodies[f.Symbol] = bound
	return verifyTypedIRManualBody(p, f)
}

// The owned receiver is sampled from its actual checked local slot first;
// the ordinary argument indices and result ABI never change.
func typedIRManualFormalInputs(b *typedIRManualBinding,f *IRFunction)([]IRSymbolID,[]IRTypeID){
	if b.receiver==0{return f.Params,b.params}
	return append([]IRSymbolID{f.Receiver},f.Params...),append([]IRTypeID{b.receiver},b.params...)
}

func typedIRManualSameValueIDs(a, b []IRValueID) bool {
	if len(a) != len(b) {
		return false
	}
	for j, id := range a {
		if id != b[j] {
			return false
		}
	}
	return true
}
func typedIRManualSamePlaceIDs(a, b []IRPlaceID) bool {
	if len(a) != len(b) {
		return false
	}
	for j, id := range a {
		if id != b[j] {
			return false
		}
	}
	return true
}

// Exact wrapper-only IR operations, including all common metadata.
// Do not admit extra symbol/callee/capture/field/receiver/spread edges
// simply because the visible result arity and Rust types match.
func typedIRSameManualInstruction(a, b IRInstr) bool {
	return a.Op == b.Op && a.Type == b.Type && a.Symbol == b.Symbol &&
		a.Callee == b.Callee && a.Instance == b.Instance &&
		a.Closure == b.Closure && a.Receiver == b.Receiver &&
		a.DeclaringReceiver == b.DeclaringReceiver &&
		len(a.FieldPath) == 0 && len(b.FieldPath) == 0 &&
		a.Spread == b.Spread && a.Ellipsis == b.Ellipsis &&
		a.BoundMask == b.BoundMask &&
		len(a.CompositeKeys) == 0 && len(b.CompositeKeys) == 0 &&
		a.Token == b.Token && a.Constant == nil && b.Constant == nil &&
		a.Index == b.Index && a.Span == b.Span &&
		typedIRManualSameValueIDs(a.Inputs, b.Inputs) &&
		typedIRManualSameValueIDs(a.Results, b.Results) &&
		typedIRManualSamePlaceIDs(a.Places, b.Places)
}

func typedIRManualSameTypeIDs(a, b []IRTypeID) bool {
	if len(a) != len(b) {
		return false
	}
	for j, id := range a {
		if id != b[j] {
			return false
		}
	}
	return true
}

// This is an additional exact check, NOT a substitute for the common
// IR function verifier. That verifier still checks symbol/type/place
// ownership, SSA definitions/dominance and normal return semantics.
// F also checks all references to selected manual local symbols,
// requiring the first bounded direct-call-only boundary.
func verifyTypedIRManualBody(p *IRProgram, f *IRFunction) error {
	if p == nil || f == nil {
		return fmt.Errorf("missing manual body verification owner")
	}
	if f.ManualAdapter == 0 {
		if p.manualBodies[f.Symbol] != nil {
			return fmt.Errorf("ordinary function carries a manual body receipt")
		}
		if p.manualPlan != nil && f.Symbol != 0 && int(f.Symbol) < len(p.Symbols) {
			origin, _ := p.Symbols[f.Symbol].Object.(*types.Func)
			if p.manualPlan.declaration(origin) != nil {
				return fmt.Errorf("explicit manual declaration lost its manual body marker")
			}
		}
		for _, block := range f.Blocks {
			for _, i := range block.Instrs {
				if i.Op == IRManualInvoke {
					return irUnsupported(i.Span, "ordinary function cannot contain manual invocation")
				}
			}
		}
		return nil
	}
	fail := func(msg string) error {
		return irUnsupported(IRSpan{File: f.File}, "invalid typed manual body: "+msg)
	}
	if f.ManualAdapter < 0 || p.manualPlan == nil || f.Entry != 1 ||
		len(f.Blocks) != 2 || f.Blocks[1].ID != f.Entry || f.InitOwner ||
		f.Closure != 0 || f.RangeDeferOwner != 0 ||
		len(f.Locals) != 0 || len(f.Captures) != 0 || len(f.CapturedCells) != 0 {
		return fail("different actual local wrapper shell")
	}
	bound := p.manualBodies[f.Symbol]
	if bound == nil || bound.decl == nil || bound.function != f ||
		bound.bindings == nil || bound.decl.id != f.ManualAdapter {
		return fail("missing retained exact declaration/ABI")
	}
	actual, err := p.manualPlan.bind(bound.bindings, f)
	if err != nil {
		return err
	}
	graph := bound.bindings.Graph
	if graph == nil || graph.manualPlan != p.manualPlan {
		return fail("different actual local manual graph owner")
	}
	manual, err := graph.checkedManualInstance(graph.Instance(f.Instance))
	if err != nil { return err }
	if manual != bound.decl || actual.decl != bound.decl || actual.receiver!=bound.receiver || actual.receiverValue!=bound.receiverValue ||
		!typedIRManualSameTypeIDs(actual.params, bound.params) ||
		!typedIRManualSameTypeIDs(actual.results, bound.results) {
		return fail("different final checked Go declaration/ABI")
	}
	span := p.Span(f.File, f.Decl)
	if span.File != f.File || span.End <= span.Start {
		return fail("missing actual declaration span")
	}
	formals, formalTypes := typedIRManualFormalInputs(actual,f)
	n, r := len(formalTypes), len(actual.results)
	block := f.Blocks[1]
	if len(block.Instrs) != n+1 || len(f.Places) != n+1 ||
		len(f.Values) != n+r+1 || len(formals) != n || len(f.Results) != r || r == 0 {
		return fail("different exact wrapper body census")
	}
	inputs := make([]IRValueID, n)
	for j, t := range formalTypes {
		placeID, valueID := IRPlaceID(j+1), IRValueID(j+1)
		place, value := f.Places[placeID], f.Values[valueID]
		if place.ID != placeID || place.Kind != IRPlaceSymbol ||
			place.Type != t || place.Symbol != formals[j] ||
			place.Parent != 0 || place.Base != 0 || place.Index != 0 ||
			len(place.Field) != 0 || place.Span != span ||
			value.ID != valueID || value.Type != t || value.Span != span {
			return fail("different actual ordered formal place or value")
		}
		expected := IRInstr{Op: IRLoad, Type: t,
			Places: []IRPlaceID{placeID}, Results: []IRValueID{valueID}, Span: span}
		if !typedIRSameManualInstruction(block.Instrs[j], expected) {
			return fail("formal is not sampled exactly once in ABI order")
		}
		inputs[j] = valueID
	}
	results := make([]IRValueID, r)
	for j, t := range actual.results {
		id := IRValueID(n+j+1)
		v := f.Values[id]
		if v.ID != id || v.Type != t || v.Span != span {
			return fail("different actual ordered owned result")
		}
		results[j] = id
	}
	invoke := IRInstr{Op: IRManualInvoke, Type: f.Signature,
		Symbol: f.Symbol, Instance: f.Instance, Inputs: inputs, Results: results, Span: span}
	if !typedIRSameManualInstruction(block.Instrs[n], invoke) {
		return fail("different actual sole typed invocation")
	}
	term := block.Term
	if term.Kind != IRReturn || term.UseResultSlots || len(term.Targets) != 0 ||
		term.Span != span || !typedIRManualSameValueIDs(term.Inputs, results) {
		return fail("different ordinary ordered return")
	}
	return nil
}

// The shared emitter invokes this only for IRManualInvoke, before
// stock/generic source operations. Clone already sampled Go operand
// values just as an ordinary direct call does. The module identity
// comes from the exact retained declaration, never arbitrary Rust text
// supplied on an IR call site. The normal callable result assignment
// handles either one actual result or the exact actual tuple.
func renderTypedIRManualInvoke(e irRustEmitter, i IRInstr) (string, error) {
	if i.Op != IRManualInvoke || e.p == nil || e.fn == nil ||
		e.fn.ManualAdapter <= 0 || e.interfaces == nil || e.interfaces.program != e.p {
		return "", irUnsupported(i.Span, "manual invocation lacks actual typed emitter owner")
	}
	if err := verifyTypedIRManualBody(e.p, e.fn); err != nil {
		return "", err
	}
	bound := e.p.manualBodies[e.fn.Symbol]
	_,formalTypes:=typedIRManualFormalInputs(bound,e.fn)
	original := e.fn.Blocks[e.fn.Entry].Instrs[len(formalTypes)]
	if !typedIRSameManualInstruction(i, original) {
		return "", irUnsupported(i.Span, "manual invocation differs from verified actual body")
	}
	args := make([]string, len(i.Inputs))
	for j, id := range i.Inputs {
		args[j] = "(" + e.value(id) + ").clone()"
	}
	call := fmt.Sprintf("crate::manual_adapter_%d::call(%s)",
		bound.decl.id, strings.Join(args, ", "))
	return e.callableAssign(i, call)
}
