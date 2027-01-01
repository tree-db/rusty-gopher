package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

// A pointer formal is a by-value handle, not its pointee. This plan
// owns only a readonly, nonaddressed lexical carrier in one verified
// ordinary emission. Every old physical sample still clones the actual
// Ptr at its original row. Field/call/alias/runtime ownership is unchanged.
type typedIRReadonlyPointerFormalPlan struct {
	p        *IRProgram
	bindings *typedIRInstanceBindings
	frames   map[*IRFunction]map[IRSymbolID]*typedIRReadonlyPointerFormal
}
type typedIRReadonlyPointerFormal struct {
	frame   *IRFunction
	id      IRSymbolID
	object  *types.Var
	typ     IRTypeID
	pointer *types.Pointer
	record  *types.Struct
	samples map[IRPlaceID]typedIRReadonlyPointerSample
}
type typedIRReadonlyPointerSample struct {
	place IRPlace
	block IRBlockID
	row   int
	load  IRInstr
}
type typedIRReadonlyPointerLexical struct {
	ident      *ast.Ident
	field      *ast.SelectorExpr
	niltest    *ast.BinaryExpr
	assignment *ast.AssignStmt
	method     *ast.SelectorExpr
	call       *ast.CallExpr
}
type typedIRReadonlyPointerUse struct {
	role         uint8 // 1 base, 2 index, 3 input, 4 callee, 5 select, 6 terminator
	pl           IRPlaceID
	block        IRBlockID
	row, ordinal int
}
type typedIRReadonlyPointerValue struct {
	defs int
	uses []typedIRReadonlyPointerUse
}

func (p *typedIRReadonlyPointerFormalPlan) raw(e irRustEmitter, id IRSymbolID) *typedIRReadonlyPointerFormal {
	if p == nil || e.p == nil || p.p != e.p || e.fn == nil || e.interfaces == nil || p.bindings != e.interfaces.familyBindings {
		return nil
	}
	return p.frames[e.fn][id]
}
func (p *typedIRReadonlyPointerFormalPlan) formal(e irRustEmitter, id IRSymbolID) *typedIRReadonlyPointerFormal {
	a := p.raw(e, id)
	if a == nil || a.frame != e.fn || a.id != id || id == 0 || int(id) >= len(e.p.Symbols) || e.p.Symbols[id].Object != a.object || e.p.Symbols[id].Type != a.typ {
		return nil
	}
	return a
}
func (p *typedIRReadonlyPointerFormalPlan) sample(e irRustEmitter, id IRPlaceID) (string, bool, error) {
	if p == nil || e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) {
		return "", false, nil
	}
	pl := e.fn.Places[id]
	if p.raw(e, pl.Symbol) == nil {
		return "", false, nil
	}
	a := p.formal(e, pl.Symbol)
	if a == nil {
		return "", true, fmt.Errorf("different sealed readonly pointer formal identity")
	}
	s, ok := a.samples[id]
	if !ok || s.block != e.block || s.row != e.instructionIndex || e.block == 0 || int(e.block) >= len(e.fn.Blocks) ||
		s.row < 0 || s.row >= len(e.fn.Blocks[e.block].Instrs) || !reflect.DeepEqual(s.place, pl) ||
		!reflect.DeepEqual(s.load, e.fn.Blocks[e.block].Instrs[s.row]) {
		return "", true, fmt.Errorf("different sealed readonly pointer formal sample")
	}
	return e.local(a.id) + ".clone()", true, nil
}

func typedIRReadonlyPointerFormalScope(e irRustEmitter) bool {
	if !e.plainScalarEnabled || !typedIRImmediateFieldStoreOrdinary(e) || e.p == nil || e.interfaces == nil ||
		e.interfaces.familyBindings == nil || !typedIRLocalErrorOrdinaryProfile(e.p, e.interfaces.familyBindings) ||
		e.p.exampleSourceProofMode || e.p.exampleSourceRoot != nil || e.p.exampleCapture != nil ||
		e.recursiveSlices != nil || e.recursiveCallables != nil || e.complexScalars || e.fmtRecovery != nil ||
		e.p.manualManifestPath != "" || len(e.p.manualInitializerOwners) != 0 {
		return false
	}
	return true
}

// Candidate signature checks do not scan physical use tables. Collect
// actual origin-bound formals first, then census all candidate symbol
// storage roles once over the finalized program.
func typedIRReadonlyPointerCandidates(e irRustEmitter, b *typedIRInstanceBindings, f *IRFunction) (*Package, map[IRSymbolID]*typedIRReadonlyPointerFormal) {
	p := e.p
	e.fn = f
	if f == nil || f.Symbol == 0 || int(f.Symbol) >= len(p.Symbols) || p.Function(f.Symbol) != f || f.Instance == 0 ||
		f.Closure != 0 || f.InitOwner || f.ManualAdapter != 0 || f.localResource != nil || f.RangeDeferOwner != 0 ||
		b.RangeReturnOwner(f) != nil || b.RangeBranchOwner(f) != nil || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		f.Decl == nil || f.Decl.Type == nil || f.Decl.Name == nil || f.Body == nil || f.Body != f.Decl.Body ||
		e.functionHasDefer() || !e.memoryUsesPlaces() || e.atomicInt32Owner().ownsFrame(f) ||
		f.Entry == 0 || int(f.Entry) >= len(f.Blocks) || len(f.Blocks) > 128 || len(f.Values) > 8192 || len(f.Places) > 8192 || len(f.Params) > 32 {
		return nil, nil
	}
	src, inst, roots := typedIRMethodSiteSourceRoots(b, f)
	if src == nil || src.Info == nil || src.Type == nil || inst == nil || inst.ID != f.Instance || inst.External || inst.InitOwner || len(inst.Args) != 0 ||
		inst.Origin == nil || inst.Signature == nil || src.Info.Defs[f.Decl.Name] != inst.Origin || p.Symbols[f.Symbol].Object != inst.Origin ||
		len(roots) != 1 || roots[0] != f.Body || f.Signature == 0 || int(f.Signature) >= len(p.Types) ||
		!types.Identical(p.Types[f.Signature].Go, inst.Signature) {
		return nil, nil
	}
	sig, ok := inst.Origin.Type().(*types.Signature)
	if !ok || !types.Identical(sig, inst.Signature) || sig.Params().Len() != len(f.Params) ||
		sig.Variadic() || inst.Signature.Variadic() ||
		sig.TypeParams() != nil && sig.TypeParams().Len() != 0 || sig.RecvTypeParams() != nil && sig.RecvTypeParams().Len() != 0 {
		return nil, nil
	}
	out := map[IRSymbolID]*typedIRReadonlyPointerFormal{}
	add := func(id IRSymbolID, obj, actual *types.Var, fields *ast.FieldList) {
		if id == 0 || int(id) >= len(p.Symbols) || obj == nil || obj != actual || obj.Name() == "_" || fields == nil {
			return
		}
		sym := p.Symbols[id]
		if sym.ID != id || sym.Object != obj || sym.Name != obj.Name() || sym.Kind != IRSymbolVar || sym.Global || sym.External ||
			sym.Package != f.Package || b.locals[f.Instance][obj] != id || sym.Type == 0 || int(sym.Type) >= len(p.Types) ||
			p.Types[sym.Type].ID != sym.Type || p.Types[sym.Type].Kind != IRTypePointer || !types.Identical(p.Types[sym.Type].Go, obj.Type()) {
			return
		}
		ptr, ok := obj.Type().(*types.Pointer)
		if !ok {
			return
		}
		nominal, ok := ptr.Elem().(*types.Named)
		if !ok || nominal.Obj() == nil || nominal.Obj().Pkg() == nil || p.packageIDs[nominal.Obj().Pkg()] == 0 || nominal.TypeParams().Len() != 0 || nominal.TypeArgs().Len() != 0 {
			return
		}
		record, ok := nominal.Underlying().(*types.Struct)
		if !ok || record.NumFields() == 0 {
			return
		}
		carrier, err := e.rustType(sym.Type)
		if err != nil || !strings.HasPrefix(carrier, "crate::go_memory::Ptr<") {
			return
		}
		declarations := 0
		for _, field := range fields.List {
			for _, name := range field.Names {
				if src.Info.Defs[name] == obj {
					if !types.Identical(src.Info.TypeOf(field.Type), obj.Type()) {
						return
					}
					declarations++
				}
			}
		}
		if declarations != 1 || out[id] != nil {
			return
		}
		out[id] = &typedIRReadonlyPointerFormal{frame: f, id: id, object: obj, typ: sym.Type, pointer: ptr, record: record}
	}
	if f.Receiver != 0 {
		add(f.Receiver, sig.Recv(), inst.Signature.Recv(), f.Decl.Recv)
	}
	for n, id := range f.Params {
		add(id, sig.Params().At(n), inst.Signature.Params().At(n), f.Decl.Type.Params)
	}
	return src, out
}

func prepareTypedIRReadonlyPointerFormals(e irRustEmitter) *typedIRReadonlyPointerFormalPlan {
	if !typedIRReadonlyPointerFormalScope(e) {
		return nil
	}
	p, b := e.p, e.interfaces.familyBindings
	if verifyTypedIR(p) != nil {
		return nil
	}
	candidates := map[IRSymbolID]*typedIRReadonlyPointerFormal{}
	sources := map[*IRFunction]*Package{}
	for _, f := range p.Functions {
		src, slots := typedIRReadonlyPointerCandidates(e, b, f)
		if len(slots) == 0 {
			continue
		}
		sources[f] = src
		for id, s := range slots {
			if candidates[id] != nil {
				return nil
			}
			candidates[id] = s
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	counts := map[IRSymbolID]int{}
	for _, f := range p.Functions {
		if f == nil || len(f.Places) == 0 || len(f.Blocks) == 0 {
			return nil
		}
		formal := func(id IRSymbolID) {
			if c := candidates[id]; c != nil {
				if c.frame != f {
					delete(candidates, id)
				} else {
					counts[id]++
				}
			}
		}
		formal(f.Receiver)
		for _, id := range f.Params {
			formal(id)
		}
		for _, group := range [][]IRSymbolID{f.Results, f.Locals, f.Captures, f.CapturedCells} {
			for _, id := range group {
				delete(candidates, id)
			}
		}
		for n, pl := range f.Places[1:] {
			if pl.ID != IRPlaceID(n+1) {
				return nil
			}
			if c := candidates[pl.Symbol]; c != nil && c.frame != f {
				delete(candidates, pl.Symbol)
			}
		}
		for n, block := range f.Blocks[1:] {
			if block.ID != IRBlockID(n+1) {
				return nil
			}
			for _, op := range block.Instrs {
				delete(candidates, op.Symbol)
			}
		}
	}
	frames := map[*IRFunction]map[IRSymbolID]*typedIRReadonlyPointerFormal{}
	for id, c := range candidates {
		if counts[id] != 1 {
			continue
		}
		if frames[c.frame] == nil {
			frames[c.frame] = map[IRSymbolID]*typedIRReadonlyPointerFormal{}
		}
		frames[c.frame][id] = c
	}
	plan := &typedIRReadonlyPointerFormalPlan{p: p, bindings: b, frames: map[*IRFunction]map[IRSymbolID]*typedIRReadonlyPointerFormal{}}
	files := newTypedIRRecursiveMethodFileIndex(p)
	for _, f := range p.Functions {
		if len(frames[f]) == 0 {
			continue
		}
		local := e
		local.fn = f
		ok := typedIRReadonlyPointerFrame(local, b, sources[f], frames[f], files)
		if len(ok) != 0 {
			plan.frames[f] = ok
		}
	}
	if len(plan.frames) == 0 {
		return nil
	}
	return plan
}

// Classify only original field bases, canonical nil tests, ordinary
// single pointer-field Store RHS values, or immediate local zero-arg
// void bound receiver samples. Any other lexical occurrence stays old.
func typedIRReadonlyPointerFrame(e irRustEmitter, b *typedIRInstanceBindings, src *Package,
	candidates map[IRSymbolID]*typedIRReadonlyPointerFormal, files *typedIRRecursiveMethodFileIndex) map[IRSymbolID]*typedIRReadonlyPointerFormal {
	p, f := e.p, e.fn
	if src == nil || src.Info == nil {
		return nil
	}
	rows := 0
	for _, block := range f.Blocks[1:] {
		rows += len(block.Instrs)
		if rows > 65536 {
			return nil
		}
	}
	byObject := map[*types.Var]*typedIRReadonlyPointerFormal{}
	totalUses := map[IRSymbolID]int{}
	roles := map[IRSymbolID]map[IRSpan]typedIRReadonlyPointerLexical{}
	bad := map[IRSymbolID]bool{}
	for id, c := range candidates {
		byObject[c.object] = c
		roles[id] = map[IRSpan]typedIRReadonlyPointerLexical{}
	}
	candidate := func(x ast.Expr) *typedIRReadonlyPointerFormal {
		id, ok := x.(*ast.Ident)
		if !ok {
			return nil
		}
		obj, ok := src.Info.Uses[id].(*types.Var)
		if !ok {
			return nil
		}
		return byObject[obj]
	}
	add := func(c *typedIRReadonlyPointerFormal, x ast.Expr, role typedIRReadonlyPointerLexical) {
		id, ok := x.(*ast.Ident)
		if !ok {
			bad[c.id] = true
			return
		}
		sp := p.SpanNode(id)
		if sp.File != f.File || sp.Start >= sp.End || roles[c.id][sp].ident != nil {
			bad[c.id] = true
			return
		}
		role.ident = id
		roles[c.id][sp] = role
	}
	outside := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt:
			outside = true
			return false
		case *ast.RangeStmt:
			if b.Graph.RangeClosure(f.Instance, x) != nil {
				outside = true
				return false
			}
		case *ast.Ident:
			if c := candidate(x); c != nil {
				totalUses[c.id]++
			}
		case *ast.SelectorExpr:
			c := candidate(x.X)
			if c == nil {
				return true
			}
			sel := src.Info.Selections[x]
			if sel == nil {
				bad[c.id] = true
				return true
			}
			if sel.Kind() != types.FieldVal {
				return true
			} // only an actual CallExpr may own MethodVal below
			if !sel.Indirect() || !types.Identical(sel.Recv(), c.pointer) || len(sel.Index()) != 1 || sel.Index()[0] < 0 || sel.Index()[0] >= c.record.NumFields() ||
				sel.Obj() != c.record.Field(sel.Index()[0]) || c.record.Field(sel.Index()[0]).Embedded() || src.Info.Uses[x.Sel] != sel.Obj() {
				bad[c.id] = true
				return true
			}
			add(c, x.X, typedIRReadonlyPointerLexical{field: x})
		case *ast.BinaryExpr:
			if x.Op != token.EQL && x.Op != token.NEQ {
				return true
			}
			left, lok := x.X.(*ast.Ident)
			right, rok := x.Y.(*ast.Ident)
			if !lok || !rok {
				return true
			}
			if c := candidate(left); c != nil && src.Info.Uses[right] == types.Universe.Lookup("nil") {
				add(c, left, typedIRReadonlyPointerLexical{niltest: x})
			}
			if c := candidate(right); c != nil && src.Info.Uses[left] == types.Universe.Lookup("nil") {
				add(c, right, typedIRReadonlyPointerLexical{niltest: x})
			}
		case *ast.AssignStmt:
			if x.Tok != token.ASSIGN || len(x.Lhs) != 1 || len(x.Rhs) != 1 {
				return true
			}
			c := candidate(x.Rhs[0])
			if c == nil {
				return true
			}
			lhs, ok := x.Lhs[0].(*ast.SelectorExpr)
			if !ok {
				return true
			}
			sel := src.Info.Selections[lhs]
			if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || !types.Identical(src.Info.TypeOf(lhs), c.pointer) {
				return true
			}
			add(c, x.Rhs[0], typedIRReadonlyPointerLexical{assignment: x})
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok || len(x.Args) != 0 || x.Ellipsis.IsValid() {
				return true
			}
			c := candidate(sel.X)
			if c == nil {
				return true
			}
			ref, ok := b.Graph.Resolve(f.Instance, sel)
			if !ok || ref.Kind != typedIRBoundMethod || ref.DynamicInterface || ref.ReceiverMode != typedIRPointerReceiver || ref.ReceiverBase != sel.X ||
				ref.Selection == nil || ref.Selection != src.Info.Selections[sel] || ref.Selection.Kind() != types.MethodVal || len(ref.ReceiverPath) != 0 ||
				ref.Signature == nil || ref.Signature.Params().Len() != 0 || ref.Signature.Results().Len() != 0 || ref.Origin == nil ||
				!types.Identical(ref.ReceiverType, c.pointer) || !types.Identical(ref.DeclaredReceiver, c.pointer) {
				return true
			}
			add(c, sel.X, typedIRReadonlyPointerLexical{method: sel, call: x})
		}
		return true
	})
	if outside {
		return nil
	}
	for id := range candidates {
		if bad[id] || totalUses[id] == 0 || totalUses[id] != len(roles[id]) {
			delete(candidates, id)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	placeOwners := map[IRPlaceID]*typedIRReadonlyPointerFormal{}
	children := map[IRPlaceID][]IRPlaceID{}
	for _, pl := range f.Places[1:] {
		if pl.Parent != 0 {
			children[pl.Parent] = append(children[pl.Parent], pl.ID)
		}
		c := candidates[pl.Symbol]
		if c == nil {
			continue
		}
		if pl.Kind != IRPlaceSymbol || pl.Type != c.typ || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 || roles[c.id][pl.Span].ident == nil {
			bad[c.id] = true
			continue
		}
		placeOwners[pl.ID] = c
	}
	for pl, c := range placeOwners {
		if len(children[pl]) != 0 {
			bad[c.id] = true
		}
	}
	type sample struct {
		owner *typedIRReadonlyPointerFormal
		pos   typedIRReadonlyPointerSample
		role  typedIRReadonlyPointerLexical
		value IRValueID
	}
	sampled := map[IRValueID]sample{}
	counts := map[IRPlaceID]int{}
	seenSpans := map[IRSymbolID]map[IRSpan]bool{}
	for _, block := range f.Blocks[1:] {
		for row, op := range block.Instrs {
			for _, pid := range op.Places {
				c := placeOwners[pid]
				if c == nil {
					continue
				}
				counts[pid]++
				pl := f.Places[pid]
				role := roles[c.id][pl.Span]
				span := pl.Span
				if role.method != nil {
					span = p.SpanNode(role.method)
				}
				if !typedIRFieldStoreNoExtras(op) || op.Op != IRLoad || len(op.Places) != 1 || len(op.Inputs) != 0 || len(op.Results) != 1 ||
					op.Type != c.typ || op.Span != span || counts[pid] != 1 {
					bad[c.id] = true
					continue
				}
				v := op.Results[0]
				if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Type != c.typ || f.Values[v].Span != span {
					bad[c.id] = true
					continue
				}
				if old, dup := sampled[v]; dup {
					bad[c.id] = true
					bad[old.owner.id] = true
					continue
				}
				if seenSpans[c.id] == nil {
					seenSpans[c.id] = map[IRSpan]bool{}
				}
				if seenSpans[c.id][pl.Span] {
					bad[c.id] = true
					continue
				}
				seenSpans[c.id][pl.Span] = true
				saved := op
				saved.Inputs = append([]IRValueID(nil), op.Inputs...)
				saved.Results = append([]IRValueID(nil), op.Results...)
				saved.Places = append([]IRPlaceID(nil), op.Places...)
				sampled[v] = sample{c, typedIRReadonlyPointerSample{pl, block.ID, row, saved}, role, v}
			}
		}
	}
	for pid, c := range placeOwners {
		if counts[pid] != 1 {
			bad[c.id] = true
		}
	}
	for id := range candidates {
		if len(seenSpans[id]) != len(roles[id]) {
			bad[id] = true
		}
	}
	// One physical values pass for just actual candidate samples; preserve
	// every distinct reference role rather than collapsing to forbidden.
	values := map[IRValueID]*typedIRReadonlyPointerValue{}
	for v := range sampled {
		values[v] = &typedIRReadonlyPointerValue{}
	}
	use := func(v IRValueID, u typedIRReadonlyPointerUse) {
		if x := values[v]; x != nil && len(x.uses) < 2 {
			x.uses = append(x.uses, u)
		}
	}
	for _, pl := range f.Places[1:] {
		use(pl.Base, typedIRReadonlyPointerUse{role: 1, pl: pl.ID})
		use(pl.Index, typedIRReadonlyPointerUse{role: 2, pl: pl.ID})
	}
	for _, block := range f.Blocks[1:] {
		for j, v := range block.Term.Inputs {
			use(v, typedIRReadonlyPointerUse{role: 6, block: block.ID, ordinal: j})
		}
		for row, op := range block.Instrs {
			for _, v := range op.Results {
				if x := values[v]; x != nil {
					x.defs++
				}
			}
			for j, v := range op.Inputs {
				use(v, typedIRReadonlyPointerUse{role: 3, block: block.ID, row: row, ordinal: j})
			}
			use(op.Callee, typedIRReadonlyPointerUse{role: 4, block: block.ID, row: row})
			for j, sel := range op.SelectCases {
				use(sel.Channel, typedIRReadonlyPointerUse{role: 5, block: block.ID, row: row, ordinal: j})
				use(sel.Send, typedIRReadonlyPointerUse{role: 5, block: block.ID, row: row, ordinal: j})
			}
		}
	}
	var methodIndex *typedIRStaticCallableIndex
	for v, s := range sampled {
		c := s.owner
		if bad[c.id] {
			continue
		}
		x := values[v]
		if x.defs != 1 || len(x.uses) != 1 {
			bad[c.id] = true
			continue
		}
		u := x.uses[0]
		r := s.role
		if r.field != nil {
			if u.role != 1 || u.pl == 0 || int(u.pl) >= len(f.Places) {
				bad[c.id] = true
				continue
			}
			pl := f.Places[u.pl]
			if pl.Kind != IRPlaceDeref || pl.Parent != 0 || pl.Symbol != 0 || pl.Index != 0 || len(pl.Field) != 0 || pl.Base != v ||
				pl.Span != p.SpanNode(r.field) || pl.Type == 0 || int(pl.Type) >= len(p.Types) || !types.Identical(p.Types[pl.Type].Go, c.pointer.Elem()) || len(children[pl.ID]) != 1 {
				bad[c.id] = true
				continue
			}
			child := f.Places[children[pl.ID][0]]
			sel := src.Info.Selections[r.field]
			if child.Kind != IRPlaceField || child.Base != 0 || child.Index != 0 || child.Symbol != 0 || len(child.Field) != 1 ||
				child.Field[0] != sel.Index()[0] || child.Span != pl.Span || child.Type == 0 || int(child.Type) >= len(p.Types) || !types.Identical(p.Types[child.Type].Go, sel.Obj().Type()) {
				bad[c.id] = true
				continue
			}
		} else {
			if u.role != 3 || u.ordinal != 0 || u.block != s.pos.block || u.row <= s.pos.row || u.row >= len(f.Blocks[u.block].Instrs) {
				bad[c.id] = true
				continue
			}
			op := f.Blocks[u.block].Instrs[u.row]
			switch {
			case r.niltest != nil:
				if op.Op != IRIsNil || len(op.Inputs) != 1 || len(op.Results) != 1 || op.Token != r.niltest.Op || op.Span != p.SpanNode(r.niltest) {
					bad[c.id] = true
					continue
				}
			case r.assignment != nil:
				if op.Op != IRStore || len(op.Inputs) != 1 || op.Inputs[0] != v || op.Span != p.SpanNode(r.assignment) {
					bad[c.id] = true
					continue
				}
				local := e
				local.block = u.block
				local.instructionIndex = u.row
				if _, _, _, ok := typedIRImmediateFieldStoreSource(local, op); !ok {
					bad[c.id] = true
					continue
				}
			case r.method != nil:
				if u.row != s.pos.row+1 || op.Op != IRMethodRef || len(op.Inputs) != 1 || op.Inputs[0] != v || len(op.Results) != 1 || op.Span != p.SpanNode(r.method) {
					bad[c.id] = true
					continue
				}
				if methodIndex == nil {
					methodIndex = newTypedIRStaticCallableIndex(b, f, files)
				}
				if methodIndex == nil {
					bad[c.id] = true
					continue
				}
				ref, ok := b.Graph.Resolve(f.Instance, r.method)
				t, _, err := typedIRWorkerLocalMethodWithLookups(b, f, op, methodIndex.base.sourceLookup, methodIndex.base.resultLookup)
				if !ok || err != nil || t == nil || t.Instance != op.Instance ||
					!typedIRBoundSampledReceiverSourceStorage(methodIndex, ref, op, typedIRStaticCallablePosition{u.block, u.row}) {
					bad[c.id] = true
					continue
				}
				callUse := methodIndex.base.uses[op.Results[0]]
				if callUse.forbidden || callUse.calls != 1 || callUse.block != u.block || callUse.index != u.row+1 ||
					callUse.consumer.Op != IRCall || callUse.consumer.Callee != op.Results[0] || len(callUse.consumer.Inputs) != 0 || len(callUse.consumer.Results) != 0 ||
					callUse.consumer.Span != p.SpanNode(r.call) {
					bad[c.id] = true
					continue
				}
			default:
				bad[c.id] = true
				continue
			}
		}
		if c.samples == nil {
			c.samples = map[IRPlaceID]typedIRReadonlyPointerSample{}
		}
		c.samples[s.pos.place.ID] = s.pos
	}
	out := map[IRSymbolID]*typedIRReadonlyPointerFormal{}
	for id, c := range candidates {
		if !bad[id] && len(c.samples) == len(roles[id]) {
			out[id] = c
		}
	}
	return out
}
