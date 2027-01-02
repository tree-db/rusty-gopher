package compiler

// Non-granting local interface transport-demand receipt for the next
// neutral inherited File carrier. Only direct private local consumers
// are owned here; actual stock Fprintf/FlagSet/Scanner/Encoder/YAML
// consumers require their own independent source/effect providers.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRInheritedFileFlowCall struct {
	frame, target *IRFunction
	at            typedIRStaticCallablePosition
	source        *ast.CallExpr
	formals       map[int]borrowedProcessFileRole
}
type typedIRInheritedFileFlowFormal struct {
	frame   *IRFunction
	object  *types.Var
	symbol  IRSymbolID
	ordinal int
	roles   map[borrowedProcessFileRole]bool
}
type typedIRInheritedFileFlowUse struct {
	formal     *typedIRInheritedFileFlowFormal
	id         *ast.Ident
	expression ast.Expr
	call       typedIRStaticCallablePosition
	load       typedIRStaticCallablePosition
	place      IRPlaceID
	value      IRValueID
	method     *types.Func
	comparison bool
}
type typedIRInheritedFileLocalFlowProof struct {
	source    *typedIRInheritedFileSourceReceipt
	formatted *typedIRRetainedFileFprintfSource // separately revalidated source contact, not a stock grant
	calls     []*typedIRInheritedFileFlowCall
	formals   []*typedIRInheritedFileFlowFormal
	uses      []typedIRInheritedFileFlowUse
	rows      []typedIRInheritedCarrierRow
	places    []typedIRInheritedCarrierPlace
}

func typedIRInheritedFileFormalMethod(o *typedIRInheritedFileSourceReceipt, form *typedIRInheritedFileFlowFormal) (*types.Func, string) {
	name := "Write"
	if types.Identical(form.object.Type(), o.reader) {
		name = "Read"
	} else if !types.Identical(form.object.Type(), o.writer) {
		return nil, ""
	}
	set := types.NewMethodSet(form.object.Type())
	if set.Len() != 1 {
		return nil, ""
	}
	sel := set.Lookup(o.io, name)
	if sel == nil || len(sel.Index()) != 1 {
		return nil, ""
	}
	f, _ := sel.Obj().(*types.Func)
	if f == nil || f.Pkg() != o.io || f.Name() != name {
		return nil, ""
	}
	return f, name
}
func observeTypedIRInheritedFileLocalFlow(o *typedIRInheritedFileSourceReceipt) (*typedIRInheritedFileLocalFlowProof, error) {
	return observeTypedIRInheritedFileLocalFlowWithFprintf(o, nil)
}

// A separately checked canonical Fprintf contact can partition only its
// one exact original retained field load and direct discarded call. All
// other contacts retain the existing private formal/method flow census.
// No imported stock operation or startup is admitted by this partition.
func observeTypedIRInheritedFileLocalFlowWithFprintf(o *typedIRInheritedFileSourceReceipt, formatted *typedIRRetainedFileFprintfSource) (*typedIRInheritedFileLocalFlowProof, error) {
	bad := func(why string) (*typedIRInheritedFileLocalFlowProof, error) {
		return nil, fmt.Errorf("unproved inherited File local interface flow: %s", why)
	}
	if o == nil || o.geometry == nil || o.program == nil || o.bindings == nil {
		return bad("missing actual carrier and selected operation owner")
	}
	if err := o.revalidate(); err != nil {
		return nil, err
	}
	g, p, b := o.geometry, o.program, o.bindings
	if formatted != nil {
		if formatted.source != o || formatted.q == nil || formatted.q.program != p || formatted.q.familyBindings != b ||
			formatted.origin == nil || len(formatted.sites) == 0 {
			return bad("different independently observed Fprintf contact owner")
		}
		if err := formatted.revalidate(); err != nil {
			return nil, err
		}
	}
	r := &typedIRInheritedFileLocalFlowProof{source: o, formatted: formatted}
	coveredFmt := map[int]bool{}
	type callKey struct {
		frame *IRFunction
		at    typedIRStaticCallablePosition
	}
	callRows := map[callKey]*typedIRInheritedFileFlowCall{}
	formals := map[*IRFunction]map[IRSymbolID]*typedIRInheritedFileFlowFormal{}
	byObject := map[*types.Var]*typedIRInheritedFileFlowFormal{}
	bySymbol := map[IRSymbolID]*typedIRInheritedFileFlowFormal{}
	callsBySource := map[*ast.CallExpr]*typedIRInheritedFileFlowCall{}
	targets := map[*types.Func]*IRFunction{}
	indices := map[*IRFunction]*typedIRInheritedCarrierIndex{}
	for _, u := range g.uses {
		if formatted != nil && u.target.Origin == formatted.origin {
			found := -1
			for j, site := range formatted.sites {
				if site.source == g.source && site.call == u.call && site.frame == u.frame &&
					site.position == u.consumer && site.ordinal == u.ordinal &&
					site.value == u.value && site.fieldLoad == u.fieldLoad && site.fieldPlace == u.fieldPlace &&
					u.arg == 0 {
					if found != -1 {
						return bad("ambiguous independently observed Fprintf contact")
					}
					found = j
				}
			}
			if found < 0 || coveredFmt[found] {
				return bad("unowned or duplicate actual Fprintf transport contact")
			}
			coveredFmt[found] = true
			continue
		}
		if u.target.Kind != typedIRDirectFunction || u.target.Origin == nil || u.target.Origin.Pkg() != g.source.Type || u.target.Origin.Exported() || u.target.DynamicInterface || u.target.Closure != 0 || u.target.Signature == nil {
			return bad("consumer is not actual private direct local function")
		}
		sym, err := b.FunctionSymbol(u.target.Instance)
		if err != nil {
			return nil, err
		}
		target := p.Function(sym)
		if !typedIRStaticCallableFamilyBody(b, target) || target.Receiver != 0 || target.Closure != 0 || target.Decl == nil || target.Instance != u.target.Instance || u.arg < 0 || u.arg >= len(target.Params) || u.arg >= u.target.Signature.Params().Len() {
			return bad("different actual checked local consumer body")
		}
		if old := targets[u.target.Origin]; old != nil && old != target {
			return bad("multiple actual private consumer bodies")
		}
		targets[u.target.Origin] = target
		id := target.Params[u.arg]
		if id == 0 || int(id) >= len(p.Symbols) {
			return bad("different actual formal symbol")
		}
		v, _ := p.Symbols[id].Object.(*types.Var)
		if v == nil || !types.Identical(v.Type(), u.target.Signature.Params().At(u.arg).Type()) || !typedIRMethodSiteIdentical(typedIRMethodSiteType(p, p.Symbols[id].Type), v.Type()) {
			return bad("different actual local interface formal")
		}
		// Independently rejoin the actual lexical formal declaration and
		// ordinal, rather than accepting a copied equal-typed symbol.
		var declared []*types.Var
		for _, field := range target.Decl.Type.Params.List {
			if len(field.Names) == 0 {
				return bad("unnamed private consumer formal")
			}
			for _, name := range field.Names {
				x, _ := g.source.Info.Defs[name].(*types.Var)
				if x == nil {
					return bad("different actual lexical private formal declaration")
				}
				declared = append(declared, x)
			}
		}
		if len(declared) != len(target.Params) || declared[u.arg] != v {
			return bad("different actual checked lexical formal ordinal")
		}
		role := borrowedProcessFileRole(0)
		for _, x := range g.roles {
			if x.ordinal == u.ordinal {
				role = x.role
			}
		}
		if role == 0 || role == borrowedProcessStdin && !types.Identical(v.Type(), o.reader) || role != borrowedProcessStdin && !types.Identical(v.Type(), o.writer) {
			return bad("different actual Reader/Writer formal role")
		}
		if indices[u.frame] == nil {
			indices[u.frame] = typedIRInheritedCarrierIndexFor(u.frame)
		}
		ix := indices[u.frame]
		op, ok := ix.at(u.consumer)
		if !ok || op.Op != IRCall || op.Symbol != target.Symbol || op.Instance != target.Instance || op.Callee != 0 || u.arg >= len(op.Inputs) || op.Inputs[u.arg] != u.value {
			return bad("different actual direct role argument transfer")
		}
		key := callKey{u.frame, u.consumer}
		c := callRows[key]
		if c == nil {
			c = &typedIRInheritedFileFlowCall{frame: u.frame, target: target, at: u.consumer, source: u.call, formals: map[int]borrowedProcessFileRole{}}
			if callsBySource[u.call] != nil {
				return bad("ambiguous local source invocation")
			}
			r.calls = append(r.calls, c)
			callRows[key] = c
			callsBySource[u.call] = c
		}
		if c.target != target || c.source != u.call || c.formals[u.arg] != 0 {
			return bad("different unique role formal at actual call")
		}
		c.formals[u.arg] = role
		if formals[target] == nil {
			formals[target] = map[IRSymbolID]*typedIRInheritedFileFlowFormal{}
		}
		f := formals[target][id]
		if f == nil {
			if byObject[v] != nil || bySymbol[id] != nil {
				return bad("other actual body uses the same formal object/symbol")
			}
			f = &typedIRInheritedFileFlowFormal{frame: target, object: v, symbol: id, ordinal: u.arg, roles: map[borrowedProcessFileRole]bool{}}
			formals[target][id] = f
			byObject[v] = f
			bySymbol[id] = f
			r.formals = append(r.formals, f)
		}
		if f.object != v || f.frame != target || f.ordinal != u.arg {
			return bad("different actual local formal identity")
		}
		f.roles[role] = true
	}
	if formatted != nil && len(coveredFmt) != len(formatted.sites) {
		return bad("incomplete actual Fprintf transport contact partition")
	}
	if len(r.calls) == 0 || len(r.formals) == 0 {
		return bad("missing local direct transport contacts")
	}
	for _, c := range r.calls {
		for _, f := range formals[c.target] {
			if !f.roles[c.formals[f.ordinal]] {
				return bad("local caller has an unproved dynamic transport formal")
			}
		}
	}
	// Exhaust source references to each actual local consumer. A second
	// ordinary call or retained callable elsewhere cannot smuggle in
	// an unrelated interface implementation to this first closed cohort.
	seenCalls := map[*ast.CallExpr]bool{}
	for _, pkg := range p.Packages[1:] {
		src := pkg.Source
		if src == nil || src.Info == nil {
			return bad("different selected caller source owner")
		}
		for _, file := range src.Files {
			up := parentNodes(file)
			var why string
			ast.Inspect(file, func(n ast.Node) bool {
				if why != "" {
					return false
				}
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				fn, _ := src.Info.Uses[id].(*types.Func)
				target := targets[fn]
				if target == nil {
					return true
				}
				call, ok := up[fixtureOuter(id, up)].(*ast.CallExpr)
				if !ok || ast.Unparen(call.Fun) != id || !typedIRPrivatePointerLocalLexical(src, id, fn) || callsBySource[call] == nil || callsBySource[call].target != target || seenCalls[call] {
					why = "unowned private consumer source reference"
					return false
				}
				seenCalls[call] = true
				return true
			})
			if why != "" {
				return bad(why)
			}
		}
		for id, obj := range src.Info.Uses {
			fn, _ := obj.(*types.Func)
			if targets[fn] == nil {
				continue
			}
			matched := false
			for call := range seenCalls {
				if ast.Unparen(call.Fun) == id {
					matched = true
				}
			}
			if !matched {
				return bad("copied private consumer reference")
			}
		}
	}
	if len(seenCalls) != len(r.calls) {
		return bad("missing actual local consumer source call")
	}
	allowedPlaces := map[*IRFunction]map[IRPlaceID]bool{}
	allowedFormalUses := map[*ast.Ident]bool{}
	seenPhysicalCalls := map[callKey]bool{}
	for _, f := range p.Functions {
		if f == nil {
			return bad("missing actual body")
		}
		for _, blk := range f.Blocks[1:] {
			for j, i := range blk.Instrs {
				target := p.Function(i.Symbol)
				if target == nil || formals[target] == nil {
					continue
				}
				key := callKey{f, typedIRStaticCallablePosition{blk.ID, j}}
				if i.Op != IRCall || callRows[key] == nil || callRows[key].target != target || seenPhysicalCalls[key] {
					return bad("unowned actual private consumer instruction")
				}
				seenPhysicalCalls[key] = true
			}
		}
	}
	if len(seenPhysicalCalls) != len(r.calls) {
		return bad("missing actual local consumer invocation")
	}
	for _, formal := range r.formals {
		f := formal.frame
		if indices[f] == nil {
			indices[f] = typedIRInheritedCarrierIndexFor(f)
		}
		ix := indices[f]
		if ix == nil {
			return bad("different physical local consumer frame")
		}
		if allowedPlaces[f] == nil {
			allowedPlaces[f] = map[IRPlaceID]bool{}
		}
		up := parentNodes(f.Body)
		loadFormal := func(id *ast.Ident, value IRValueID, span IRSpan) (typedIRStaticCallablePosition, IRPlaceID, bool) {
			at, load, ok := ix.def(value)
			if !ok || !typedIRInheritedCarrierLoad(p, f, load, formal.object.Type()) || load.Span != span || ix.uses[value] != 1 || ix.placeUses[load.Places[0]] != 1 ||
				!typedIRInheritedCarrierPlaceSymbol(p, f, load.Places[0], formal.symbol, formal.object.Type()) || f.Places[load.Places[0]].Span != p.SpanNode(id) || allowedPlaces[f][load.Places[0]] {
				return typedIRStaticCallablePosition{}, 0, false
			}
			allowedPlaces[f][load.Places[0]] = true
			r.rows = append(r.rows, typedIRInheritedCarrierRow{f, at, typedIRInterfaceInventoryCloneInstruction(load)})
			pl := f.Places[load.Places[0]]
			pl.Field = append([]int(nil), pl.Field...)
			r.places = append(r.places, typedIRInheritedCarrierPlace{f, pl})
			return at, load.Places[0], true
		}
		method, methodName := typedIRInheritedFileFormalMethod(o, formal)
		if method == nil {
			return bad("different actual canonical formal method set")
		}
		var why string
		ast.Inspect(f.Body, func(n ast.Node) bool {
			if why != "" {
				return false
			}
			id, ok := n.(*ast.Ident)
			if !ok || g.source.Info.Uses[id] != formal.object {
				return true
			}
			if allowedFormalUses[id] || !typedIRPrivatePointerLocalLexical(g.source, id, formal.object) {
				why = "different actual lexical formal use"
				return false
			}
			owner, _ := typedIRMethodSiteSourceOwner(b, f, id)
			if owner != g.source {
				why = "formal captured or escaped its direct frame"
				return false
			}
			parent := up[fixtureOuter(id, up)]
			site := typedIRInheritedFileFlowUse{formal: formal, id: id}
			switch x := parent.(type) {
			case *ast.SelectorExpr:
				if ast.Unparen(x.X) != id || x.Sel.Name != methodName || g.source.Info.Uses[x.Sel] != method {
					why = "different actual checked interface method"
					return false
				}
				call, ok := up[fixtureOuter(x, up)].(*ast.CallExpr)
				if !ok || ast.Unparen(call.Fun) != x || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					why = "retained or different interface method use"
					return false
				}
				ref, ok := b.Graph.Resolve(f.Instance, x)
				if !ok || !ref.DynamicInterface || ref.Kind != typedIRBoundMethod || ref.Instance != 0 || ref.Origin == nil || b.Graph.interfaceMethodOrigin(ref.Origin) != b.Graph.interfaceMethodOrigin(method) ||
					ref.Selection != g.source.Info.Selections[x] || ref.ReceiverBase != x.X || ref.ReceiverMode != typedIRInterfaceReceiver || len(ref.ReceiverPath) != 0 ||
					!types.Identical(ref.ReceiverType, formal.object.Type()) || !types.Identical(ref.DeclaredReceiver, formal.object.Type()) || ref.Signature == nil {
					why = "different actual dynamic interface callable"
					return false
				}
				at, op, ok := ix.find(IRCallInterface, p.SpanNode(call))
				if !ok || op.Receiver != IRReceiverInterface || op.Callee != 0 || op.Instance != 0 || op.Closure != 0 || len(op.Inputs) != 2 || len(op.Places) != 0 ||
					op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) || len(op.FieldPath) != 0 || op.Spread || op.Ellipsis ||
					!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, op.Type), ref.Signature) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, op.Inputs[1]), types.NewSlice(types.Typ[types.Byte])) || len(op.Results) != 0 && len(op.Results) != 2 {
					why = "different actual dynamic interface invocation"
					return false
				}
				if len(op.Results) == 2 &&
					(!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, op.Results[0]), types.Typ[types.Int]) ||
						!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, op.Results[1]), types.Universe.Lookup("error").Type())) {
					why = "different actual dynamic method result ABI"
					return false
				}
				seen := 0
				for _, m := range b.interfaceMethods {
					if m.symbol == op.Symbol && m.origin == b.Graph.interfaceMethodOrigin(ref.Origin) && types.Identical(m.receiver, ref.DeclaredReceiver) && types.Identical(m.signature, ref.Signature) {
						seen++
					}
				}
				if seen != 1 || p.Symbols[op.Symbol].Object != b.Graph.interfaceMethodOrigin(ref.Origin) {
					why = "different actual canonical dynamic interface method symbol"
					return false
				}
				load, pl, ok := loadFormal(id, op.Inputs[0], p.SpanNode(call))
				if !ok || !typedIRStaticCallableDominates(f, load, at) {
					why = "different actual sampled interface receiver"
					return false
				}
				site.expression = call
				site.call = at
				site.load = load
				site.place = pl
				site.value = op.Inputs[0]
				site.method = method
				r.rows = append(r.rows, typedIRInheritedCarrierRow{f, at, typedIRInterfaceInventoryCloneInstruction(op)})
			case *ast.BinaryExpr:
				if x.Op != token.EQL && x.Op != token.NEQ {
					why = "unowned local formal operator"
					return false
				}
				left, lok := ast.Unparen(x.X).(*ast.Ident)
				right, rok := ast.Unparen(x.Y).(*ast.Ident)
				if !lok || !rok || left == right {
					why = "different actual two formal comparison"
					return false
				}
				lv, _ := g.source.Info.Uses[left].(*types.Var)
				rv, _ := g.source.Info.Uses[right].(*types.Var)
				lf, rf := byObject[lv], byObject[rv]
				if lf == nil || rf == nil || lf.frame != f || rf.frame != f || !types.Identical(lv.Type(), rv.Type()) || !types.Identical(lv.Type(), o.writer) {
					why = "comparison lacks actual two Writer formals"
					return false
				}
				j := 0
				if right == id {
					j = 1
				} else if left != id {
					why = "different checked comparison operand"
					return false
				}
				at, op, ok := ix.find(IRBinary, p.SpanNode(x))
				plain := op
				plain.Token = token.ILLEGAL
				if !ok || !typedIRProcessStreamPlainTransfer(plain) || op.Token != x.Op || len(op.Inputs) != 2 || len(op.Results) != 1 || !typedIRMethodSiteIdentical(typedIRMethodSiteType(p, op.Type), types.Typ[types.Bool]) {
					why = "different actual interface comparison operation"
					return false
				}
				load, pl, ok := loadFormal(id, op.Inputs[j], p.SpanNode(id))
				if !ok || !typedIRStaticCallableDominates(f, load, at) {
					why = "different actual sampled comparison operand"
					return false
				}
				site.expression = x
				site.call = at
				site.load = load
				site.place = pl
				site.value = op.Inputs[j]
				site.comparison = true
				r.rows = append(r.rows, typedIRInheritedCarrierRow{f, at, typedIRInterfaceInventoryCloneInstruction(op)})
			default:
				why = "local transport formal retained outside direct method/comparison"
				return false
			}
			allowedFormalUses[id] = true
			r.uses = append(r.uses, site)
			return true
		})
		if why != "" {
			return bad(why)
		}
	}
	if len(r.uses) == 0 {
		return bad("missing actual local dynamic transport or comparison")
	}
	for id, obj := range g.source.Info.Uses {
		v, _ := obj.(*types.Var)
		if byObject[v] != nil && !allowedFormalUses[id] {
			return bad("copied, captured or unowned local transport formal use")
		}
	}
	for _, f := range p.Functions {
		for _, id := range append(append([]IRSymbolID(nil), f.Captures...), f.CapturedCells...) {
			if bySymbol[id] != nil {
				return bad("transport consumer formal captured by actual frame")
			}
		}
		for _, pl := range f.Places[1:] {
			if formal := bySymbol[pl.Symbol]; formal != nil && (formal.frame != f || !allowedPlaces[f][pl.ID]) {
				return bad("unowned actual local transport formal place")
			}
		}
		for _, blk := range f.Blocks[1:] {
			for _, op := range blk.Instrs {
				if bySymbol[op.Symbol] != nil {
					return bad("unowned actual formal symbol effect")
				}
			}
		}
	}
	if err := p.checkSourceSnapshot(); err != nil {
		return nil, err
	}
	return r, nil
}
func (r *typedIRInheritedFileLocalFlowProof) revalidate() error {
	if r == nil || r.source == nil {
		return fmt.Errorf("missing actual inherited File local flow")
	}
	fresh, err := observeTypedIRInheritedFileLocalFlowWithFprintf(r.source, r.formatted)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(r, fresh) {
		return fmt.Errorf("different actual inherited File local flow receipt")
	}
	return nil
}
