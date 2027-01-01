package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

// A private lexical pointer local owns a sampled descriptor, not the
// pointed-to storage. The exact declaration reset, sampled assignment,
// and every old value clone remain in the same checked IR row. Initial
// scope is one short declaration (possibly a repeated body/if initializer)
// whose one exact call returns the ordinary record pointer. This does
// not grant any call, callback, pointee, identity or region lowering.
type typedIRPrivatePointerLocalPlan struct {
	p      *IRProgram
	b      *typedIRInstanceBindings
	frames map[*IRFunction]map[IRSymbolID]*typedIRPrivatePointerLocal
}
type typedIRPrivatePointerLocal struct {
	f       *IRFunction
	id      IRSymbolID
	obj     *types.Var
	typ     IRTypeID
	ptr     *types.Pointer
	record  *types.Struct
	def     *ast.Ident
	assign  *ast.AssignStmt
	call    *ast.CallExpr
	ordinal int
	decl    typedIRPrivatePointerLocalRow
	stores  map[IRPlaceID]typedIRPrivatePointerLocalRow
	loads   map[IRPlaceID]typedIRPrivatePointerLocalRow
}
type typedIRPrivatePointerLocalRow struct {
	block IRBlockID
	row   int
	op    IRInstr
	place IRPlace
}
type typedIRPrivatePointerLocalUse struct {
	ident   *ast.Ident
	field   *ast.SelectorExpr
	niltest *ast.BinaryExpr
	call    *ast.CallExpr
	ret     *ast.ReturnStmt
	ordinal int
}

func (p *typedIRPrivatePointerLocalPlan) raw(e irRustEmitter, id IRSymbolID) *typedIRPrivatePointerLocal {
	if p == nil || e.p == nil || p.p != e.p || e.fn == nil || e.interfaces == nil || p.b != e.interfaces.familyBindings {
		return nil
	}
	return p.frames[e.fn][id]
}
func (p *typedIRPrivatePointerLocalPlan) slot(e irRustEmitter, id IRSymbolID) *typedIRPrivatePointerLocal {
	c := p.raw(e, id)
	if c == nil || c.f != e.fn || c.id != id || id == 0 || int(id) >= len(e.p.Symbols) || e.p.Symbols[id].Object != c.obj || e.p.Symbols[id].Type != c.typ || c.typ == 0 || int(c.typ) >= len(e.p.Types) || !types.Identical(e.p.Types[c.typ].Go, c.obj.Type()) || p.b.locals[e.fn.Instance][c.obj] != id {
		return nil
	}
	return c
}
func (c typedIRPrivatePointerLocalRow) matches(e irRustEmitter, i IRInstr) bool {
	return e.fn != nil && c.block == e.block && c.row == e.instructionIndex && c.block != 0 && int(c.block) < len(e.fn.Blocks) && c.row >= 0 && c.row < len(e.fn.Blocks[c.block].Instrs) && reflect.DeepEqual(c.op, i) && reflect.DeepEqual(c.op, e.fn.Blocks[c.block].Instrs[c.row])
}
func typedIRPrivatePointerLocalSave(block IRBlockID, row int, op IRInstr, pl IRPlace) typedIRPrivatePointerLocalRow {
	saved := op
	saved.Inputs = append([]IRValueID(nil), op.Inputs...)
	saved.Results = append([]IRValueID(nil), op.Results...)
	saved.Places = append([]IRPlaceID(nil), op.Places...)
	return typedIRPrivatePointerLocalRow{block, row, saved, pl}
}
func (p *typedIRPrivatePointerLocalPlan) declare(e irRustEmitter, i IRInstr) (string, bool, error) {
	if p.raw(e, i.Symbol) == nil {
		if p != nil && e.fn != nil && p.p == e.p {
			for _, c := range p.frames[e.fn] {
				if c.decl.block == e.block && c.decl.row == e.instructionIndex {
					return "", true, fmt.Errorf("different sealed pointer local declaration symbol")
				}
			}
		}
		return "", false, nil
	}
	c := p.slot(e, i.Symbol)
	if c == nil || !c.decl.matches(e, i) {
		return "", true, fmt.Errorf("different sealed pointer local declaration")
	}
	z, err := e.zero(c.typ)
	if err != nil {
		return "", true, err
	}
	return e.local(c.id) + " = " + z + ";\n", true, nil
}
func (p *typedIRPrivatePointerLocalPlan) place(e irRustEmitter, id IRPlaceID, store bool, value string) (string, bool, error) {
	if p == nil || e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) {
		return "", false, nil
	}
	pl := e.fn.Places[id]
	if p.raw(e, pl.Symbol) == nil {
		if p.p == e.p {
			for _, c := range p.frames[e.fn] {
				if _, ok := c.loads[id]; ok {
					return "", true, fmt.Errorf("different sealed pointer local load symbol")
				}
				if _, ok := c.stores[id]; ok {
					return "", true, fmt.Errorf("different sealed pointer local store symbol")
				}
			}
		}
		return "", false, nil
	}
	c := p.slot(e, pl.Symbol)
	if c == nil {
		return "", true, fmt.Errorf("different sealed pointer local identity")
	}
	rows := c.loads
	if store {
		rows = c.stores
	}
	r, ok := rows[id]
	if !ok || !reflect.DeepEqual(r.place, pl) || !r.matches(e, r.op) {
		return "", true, fmt.Errorf("different sealed pointer local physical row")
	}
	if !store {
		return e.local(c.id) + ".clone()", true, nil
	}
	if len(r.op.Inputs) != 1 || value != "("+e.value(r.op.Inputs[0])+").clone()" {
		return "", true, fmt.Errorf("different sealed pointer local sampled store")
	}
	return e.local(c.id) + " = " + value + ";\n", true, nil
}
func (p *typedIRPrivatePointerLocalPlan) ownsPlace(e irRustEmitter, id IRPlaceID) bool {
	if p == nil || p.p != e.p || e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) || e.interfaces == nil || p.b != e.interfaces.familyBindings {
		return false
	}
	if p.raw(e, e.fn.Places[id].Symbol) != nil {
		return true
	}
	for _, c := range p.frames[e.fn] {
		if _, ok := c.loads[id]; ok {
			return true
		}
		if _, ok := c.stores[id]; ok {
			return true
		}
	}
	return false
}
func typedIRPrivatePointerLocalLexical(src *Package, id *ast.Ident, obj types.Object) bool {
	if src == nil || src.Type == nil || src.Info == nil || id == nil || obj == nil || src.Info.Uses[id] != obj || !id.Pos().IsValid() {
		return false
	}
	scope := src.Type.Scope().Innermost(id.Pos())
	if scope == nil {
		return false
	}
	_, actual := scope.LookupParent(id.Name, id.Pos())
	return actual == obj
}
func typedIRPrivatePointerLocalCallSig(info *types.Info, call *ast.CallExpr) *types.Signature {
	if info == nil || call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	t := info.TypeOf(call.Fun)
	if t == nil {
		return nil
	}
	sig, ok := t.Underlying().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != len(call.Args) || sig.TypeParams() != nil && sig.TypeParams().Len() != 0 {
		return nil
	}
	return sig
}

func typedIRPrivatePointerLocalSimpleOperand(e irRustEmitter, src *Package, expr ast.Expr, want types.Type, v IRValueID, produced map[IRValueID]typedIRPrivatePointerLocalRow) (typedIRPrivatePointerLocalRow, bool) {
	p, f := e.p, e.fn
	r := produced[v]
	if v == 0 || int(v) >= len(f.Values) || r.block == 0 || f.Values[v].ID != v || f.Values[v].Type == 0 || int(f.Values[v].Type) >= len(p.Types) || r.op.Type != f.Values[v].Type || !types.Identical(p.Types[f.Values[v].Type].Go, want) || !types.Identical(src.Info.TypeOf(expr), want) || f.Values[v].Span != p.SpanNode(expr) || r.op.Span != f.Values[v].Span || len(r.op.Results) != 1 || r.op.Results[0] != v || len(r.op.Inputs) != 0 {
		return r, false
	}
	id, ident := expr.(*ast.Ident)
	if ident {
		obj := src.Info.Uses[id]
		if !typedIRPrivatePointerLocalLexical(src, id, obj) {
			return r, false
		}
		if variable, ok := obj.(*types.Var); ok {
			b := e.interfaces.familyBindings
			symbol := b.locals[f.Instance][variable]
			if symbol == 0 || int(symbol) >= len(p.Symbols) || p.Symbols[symbol].Object != variable || p.Symbols[symbol].Type != f.Values[v].Type || p.Symbols[symbol].Global || r.op.Op != IRLoad || len(r.op.Places) != 1 || !typedIRFieldStoreNoExtras(r.op) {
				return r, false
			}
			place := r.op.Places[0]
			if place == 0 || int(place) >= len(f.Places) {
				return r, false
			}
			pl := f.Places[place]
			return r, pl.ID == place && pl.Kind == IRPlaceSymbol && pl.Symbol == symbol && pl.Type == f.Values[v].Type && pl.Span == p.SpanNode(id) && pl.Parent == 0 && pl.Base == 0 && pl.Index == 0 && len(pl.Field) == 0
		}
		if _, ok := obj.(*types.Const); !ok {
			return r, false
		}
	} else if _, ok := expr.(*ast.BasicLit); !ok {
		return r, false
	}
	cv := src.Info.Types[expr].Value
	if cv == nil || cv.Kind() == constant.Unknown || r.op.Op != IRConst || r.op.Constant == nil || cv.Kind() != r.op.Constant.Kind() || len(r.op.Places) != 0 {
		return r, false
	}
	extras := r.op
	extras.Constant = nil
	return r, typedIRFieldStoreNoExtras(extras) && constant.Compare(cv, token.EQL, r.op.Constant)
}

// This only rejoins the original callable and its sampled simple operands;
// the existing call/receiver renderer remains authoritative. No guessed
// dynamic target is needed or allowed for an indirect lexical function.
func typedIRPrivatePointerLocalCallSource(e irRustEmitter, src *Package, call *ast.CallExpr, r typedIRPrivatePointerLocalRow, produced map[IRValueID]typedIRPrivatePointerLocalRow, index **typedIRStaticCallableIndex) bool {
	p, f, b := e.p, e.fn, e.interfaces.familyBindings
	op := r.op
	sig := typedIRPrivatePointerLocalCallSig(src.Info, call)
	if sig == nil || op.Op != IRCall || op.Span != p.SpanNode(call) || op.Type == 0 || int(op.Type) >= len(p.Types) || !types.Identical(p.Types[op.Type].Go, sig) || len(op.Inputs) != sig.Params().Len() || len(op.Results) != sig.Results().Len() || op.Closure != 0 || op.Receiver != IRReceiverNone || op.DeclaringReceiver != 0 || len(op.FieldPath) != 0 || len(op.Places) != 0 || op.Ellipsis || op.Spread {
		return false
	}
	owner, parent := typedIRMethodSiteSourceOwner(b, f, call)
	if owner != src || parent != b.Graph.Instance(f.Instance) {
		return false
	}
	ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
	if !ok || ref.DynamicInterface || ref.Signature == nil || !types.Identical(ref.Signature, sig) {
		return false
	}
	previous := -1
	switch ref.Kind {
	case typedIRDirectFunction:
		target := b.Graph.Instance(ref.Instance)
		if ref.Indirect || ref.Closure != 0 || target == nil || target.External || target.InitOwner || target.Origin != ref.Origin || op.Callee != 0 || op.Symbol == 0 || int(op.Symbol) >= len(p.Symbols) || op.Instance != target.ID || b.functions[target.ID] != op.Symbol || p.Symbols[op.Symbol].Object != ref.Origin || p.Function(op.Symbol) == nil || p.Function(op.Symbol).Instance != target.ID {
			return false
		}
	case typedIRIndirectFunction:
		id, ok := call.Fun.(*ast.Ident)
		if !ok || op.Callee == 0 || op.Symbol != 0 || op.Instance != 0 {
			return false
		}
		actual := src.Info.TypeOf(id)
		if actual == nil {
			return false
		}
		sample, ok := typedIRPrivatePointerLocalSimpleOperand(e, src, id, actual, op.Callee, produced)
		if !ok || sample.block != r.block || sample.row >= r.row {
			return false
		}
		previous = sample.row
	case typedIRBoundMethod:
		if op.Callee == 0 || op.Symbol != 0 || op.Instance != 0 {
			return false
		}
		if *index == nil {
			*index = newTypedIRStaticCallableIndex(b, f, newTypedIRRecursiveMethodFileIndex(p))
		}
		if *index == nil {
			return false
		}
		edge, err := typedIRCheckedStaticCallableEdgeWithIndex(b, f, op, *index)
		if err != nil || edge == nil || edge.sourceCall != call || edge.callBlock != r.block || edge.callIndex != r.row || edge.constructorBlock != r.block || edge.constructorIndex >= r.row || edge.ref.Kind != typedIRBoundMethod {
			return false
		}
		previous = edge.constructorIndex
	default:
		return false
	}
	for j, arg := range call.Args {
		sample, ok := typedIRPrivatePointerLocalSimpleOperand(e, src, arg, sig.Params().At(j).Type(), op.Inputs[j], produced)
		if !ok || sample.block != r.block || sample.row <= previous || sample.row >= r.row {
			return false
		}
		previous = sample.row
	}
	return true
}

func typedIRPrivatePointerLocalCandidates(e irRustEmitter, b *typedIRInstanceBindings, f *IRFunction) (*Package, map[IRSymbolID]*typedIRPrivatePointerLocal) {
	// Same actual ordinary frame/profile checks as readonly formal storage.
	// The old function returns the checked frame source even with no formals.
	src, _ := typedIRReadonlyPointerCandidates(e, b, f)
	if src == nil || e.byteRegion != nil && e.byteRegion.owner == f {
		return nil, nil
	}
	p := e.p
	e.fn = f
	out := map[IRSymbolID]*typedIRPrivatePointerLocal{}
	outside := false
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		switch x := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			outside = true
		case *ast.RangeStmt:
			if b.Graph.RangeClosure(f.Instance, x) != nil {
				outside = true
			}
		case *ast.AssignStmt:
			if x.Tok != token.DEFINE || len(x.Rhs) != 1 {
				return true
			}
			if loop, ok := parents[x].(*ast.ForStmt); ok && loop.Init == x {
				return true
			}
			call, ok := x.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}
			sig := typedIRPrivatePointerLocalCallSig(src.Info, call)
			if sig == nil || sig.Results().Len() != len(x.Lhs) {
				return true
			}
			// Exactly new variables/blank positions, not a mixed assignment
			// which might alter existing locals while this slot resets.
			for _, left := range x.Lhs {
				id, ok := left.(*ast.Ident)
				if !ok || id.Name != "_" && src.Info.Defs[id] == nil {
					return true
				}
			}
			for k, left := range x.Lhs {
				def := left.(*ast.Ident)
				obj, ok := src.Info.Defs[def].(*types.Var)
				if !ok || obj.Name() == "_" || obj.Pos() != def.Pos() || obj.Parent() == nil || obj.Parent().Lookup(obj.Name()) != obj || !types.Identical(obj.Type(), sig.Results().At(k).Type()) {
					continue
				}
				id := b.locals[f.Instance][obj]
				if id == 0 || int(id) >= len(p.Symbols) || out[id] != nil {
					continue
				}
				s := p.Symbols[id]
				if s.ID != id || s.Object != obj || s.Name != obj.Name() || s.Kind != IRSymbolVar || s.Global || s.External || s.Package != f.Package || s.Type == 0 || int(s.Type) >= len(p.Types) || p.Types[s.Type].ID != s.Type || p.Types[s.Type].Kind != IRTypePointer || !types.Identical(p.Types[s.Type].Go, obj.Type()) {
					continue
				}
				ptr, ok := obj.Type().(*types.Pointer)
				if !ok {
					continue
				}
				nominal, ok := ptr.Elem().(*types.Named)
				if !ok || nominal.Obj() == nil || nominal.Obj().Pkg() == nil || nominal.Obj().Parent() != nominal.Obj().Pkg().Scope() || p.packageIDs[nominal.Obj().Pkg()] == 0 || nominal.TypeParams().Len() != 0 || nominal.TypeArgs().Len() != 0 {
					continue
				}
				record, ok := nominal.Underlying().(*types.Struct)
				if !ok || record.NumFields() == 0 {
					continue
				}
				carrier, err := e.rustType(s.Type)
				if err != nil || !strings.HasPrefix(carrier, "crate::go_memory::Ptr<") {
					continue
				}
				sp := p.SpanNode(def)
				if sp.File != f.File || sp.Start >= sp.End {
					continue
				}
				out[id] = &typedIRPrivatePointerLocal{f: f, id: id, obj: obj, typ: s.Type, ptr: ptr, record: record, def: def, assign: x, call: call, ordinal: k}
			}
		}
		return true
	})
	if outside || len(out) > 32 {
		return nil, nil
	}
	return src, out
}
func prepareTypedIRPrivatePointerLocals(e irRustEmitter) *typedIRPrivatePointerLocalPlan {
	if !typedIRReadonlyPointerFormalScope(e) || verifyTypedIR(e.p) != nil {
		return nil
	}
	p, b := e.p, e.interfaces.familyBindings
	candidates := map[IRSymbolID]*typedIRPrivatePointerLocal{}
	sources := map[*IRFunction]*Package{}
	for _, f := range p.Functions {
		src, slots := typedIRPrivatePointerLocalCandidates(e, b, f)
		if len(slots) == 0 {
			continue
		}
		sources[f] = src
		for id, c := range slots {
			if candidates[id] != nil {
				return nil
			}
			candidates[id] = c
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
		delete(candidates, f.Receiver)
		for _, group := range [][]IRSymbolID{f.Params, f.Results, f.Captures, f.CapturedCells} {
			for _, id := range group {
				delete(candidates, id)
			}
		}
		for _, id := range f.Locals {
			if c := candidates[id]; c != nil {
				if c.f != f {
					delete(candidates, id)
				} else {
					counts[id]++
				}
			}
		}
		for n, pl := range f.Places[1:] {
			if pl.ID != IRPlaceID(n+1) {
				return nil
			}
			if c := candidates[pl.Symbol]; c != nil && c.f != f {
				delete(candidates, pl.Symbol)
			}
		}
		for n, block := range f.Blocks[1:] {
			if block.ID != IRBlockID(n+1) {
				return nil
			}
			for _, op := range block.Instrs {
				if c := candidates[op.Symbol]; c != nil && (c.f != f || op.Op != IRDeclare) {
					delete(candidates, op.Symbol)
				}
			}
		}
	}
	frames := map[*IRFunction]map[IRSymbolID]*typedIRPrivatePointerLocal{}
	for id, c := range candidates {
		if counts[id] != 1 {
			continue
		}
		if frames[c.f] == nil {
			frames[c.f] = map[IRSymbolID]*typedIRPrivatePointerLocal{}
		}
		frames[c.f][id] = c
	}
	plan := &typedIRPrivatePointerLocalPlan{p: p, b: b, frames: map[*IRFunction]map[IRSymbolID]*typedIRPrivatePointerLocal{}}
	for _, f := range p.Functions {
		if len(frames[f]) == 0 {
			continue
		}
		local := e
		local.fn = f
		produced := map[IRValueID]typedIRPrivatePointerLocalRow{}
		var callIndex *typedIRStaticCallableIndex
		for _, block := range f.Blocks[1:] {
			for k, op := range block.Instrs {
				for _, v := range op.Results {
					if v == 0 || int(v) >= len(f.Values) || produced[v].block != 0 {
						return nil
					}
					produced[v] = typedIRPrivatePointerLocalRow{block.ID, k, op, IRPlace{}}
				}
			}
		}
		for id, c := range frames[f] {
			if typedIRPrivatePointerLocalFrame(local, sources[f], c, produced, &callIndex) {
				if plan.frames[f] == nil {
					plan.frames[f] = map[IRSymbolID]*typedIRPrivatePointerLocal{}
				}
				plan.frames[f][id] = c
			}
		}
	}
	if len(plan.frames) == 0 {
		return nil
	}
	return plan
}

func typedIRPrivatePointerLocalFrame(e irRustEmitter, src *Package, c *typedIRPrivatePointerLocal, produced map[IRValueID]typedIRPrivatePointerLocalRow, callIndex **typedIRStaticCallableIndex) bool {
	p, f := e.p, e.fn
	if src == nil || src.Info == nil || c == nil || c.f != f {
		return false
	}
	roles := map[IRSpan]typedIRPrivatePointerLocalUse{}
	bad := false
	var stack []ast.Node
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		var parent ast.Node
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		stack = append(stack, n)
		id, ok := n.(*ast.Ident)
		if !ok || src.Info.Uses[id] != c.obj {
			return true
		}
		sp := p.SpanNode(id)
		if sp.File != f.File || sp.Start >= sp.End || roles[sp].ident != nil {
			bad = true
			return true
		}
		if !typedIRPrivatePointerLocalLexical(src, id, c.obj) {
			bad = true
			return true
		}
		role := typedIRPrivatePointerLocalUse{ident: id, ordinal: -1}
		switch x := parent.(type) {
		case *ast.SelectorExpr:
			sel := src.Info.Selections[x]
			if x.X != id || sel == nil || sel.Kind() != types.FieldVal || !sel.Indirect() || !types.Identical(sel.Recv(), c.ptr) || len(sel.Index()) != 1 || sel.Index()[0] < 0 || sel.Index()[0] >= c.record.NumFields() || sel.Obj() != c.record.Field(sel.Index()[0]) || c.record.Field(sel.Index()[0]).Embedded() || src.Info.Uses[x.Sel] != sel.Obj() {
				bad = true
				return true
			}
			role.field = x
		case *ast.BinaryExpr:
			if x.Op != token.EQL && x.Op != token.NEQ {
				bad = true
				return true
			}
			var other ast.Expr
			if x.X == id {
				other = x.Y
			} else if x.Y == id {
				other = x.X
			}
			nilID, ok := other.(*ast.Ident)
			if !ok || src.Info.Uses[nilID] != types.Universe.Lookup("nil") {
				bad = true
				return true
			}
			role.niltest = x
		case *ast.CallExpr:
			sig := typedIRPrivatePointerLocalCallSig(src.Info, x)
			if sig == nil {
				bad = true
				return true
			}
			for k, a := range x.Args {
				if a == id {
					role.ordinal = k
				}
			}
			if role.ordinal < 0 || !types.Identical(sig.Params().At(role.ordinal).Type(), c.ptr) {
				bad = true
				return true
			}
			role.call = x
		case *ast.ReturnStmt:
			for k, a := range x.Results {
				if a == id {
					role.ordinal = k
				}
			}
			if role.ordinal < 0 {
				bad = true
				return true
			}
			role.ret = x
		default:
			bad = true
			return true
		}
		roles[sp] = role
		return true
	})
	if bad || len(roles) == 0 || len(roles) > 128 {
		return false
	}
	defspan, assignspan, callspan := p.SpanNode(c.def), p.SpanNode(c.assign), p.SpanNode(c.call)
	own := map[IRPlaceID]IRSpan{}
	children := map[IRPlaceID][]IRPlaceID{}
	for _, pl := range f.Places[1:] {
		if pl.Parent != 0 {
			children[pl.Parent] = append(children[pl.Parent], pl.ID)
		}
		if pl.Symbol != c.id {
			continue
		}
		if pl.Kind != IRPlaceSymbol || pl.Type != c.typ || pl.Parent != 0 || pl.Base != 0 || pl.Index != 0 || len(pl.Field) != 0 || pl.Span != defspan && roles[pl.Span].ident == nil {
			return false
		}
		own[pl.ID] = pl.Span
	}
	if len(own) != len(roles)+1 {
		return false
	}
	for id := range own {
		if len(children[id]) != 0 {
			return false
		}
	}
	var decl, store, producer typedIRPrivatePointerLocalRow
	counts := map[IRPlaceID]int{}
	spans := map[IRSpan]bool{}
	loads := map[IRPlaceID]typedIRPrivatePointerLocalRow{}
	samples := map[IRValueID]typedIRPrivatePointerLocalRow{}
	sampleRole := map[IRValueID]typedIRPrivatePointerLocalUse{}
	rows := 0
	sig := typedIRPrivatePointerLocalCallSig(src.Info, c.call)
	if sig == nil {
		return false
	}
	for _, block := range f.Blocks[1:] {
		rows += len(block.Instrs)
		if rows > 65536 {
			return false
		}
		for k, op := range block.Instrs {
			if op.Symbol == c.id {
				extras := op
				extras.Symbol = 0
				if decl.block != 0 || op.Op != IRDeclare || op.Span != assignspan || op.Type != c.typ || len(op.Inputs) != 0 || len(op.Results) != 0 || len(op.Places) != 0 || !typedIRFieldStoreNoExtras(extras) {
					return false
				}
				decl = typedIRPrivatePointerLocalSave(block.ID, k, op, IRPlace{})
			}
			if op.Op == IRCall && op.Span == callspan {
				if producer.block != 0 || len(op.Results) != sig.Results().Len() || len(op.Inputs) != sig.Params().Len() {
					return false
				}
				for j, v := range op.Results {
					if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Span != callspan || f.Values[v].Type == 0 || int(f.Values[v].Type) >= len(p.Types) || !types.Identical(p.Types[f.Values[v].Type].Go, sig.Results().At(j).Type()) {
						return false
					}
				}
				producer = typedIRPrivatePointerLocalSave(block.ID, k, op, IRPlace{})
			}
			for _, id := range op.Places {
				sp, ok := own[id]
				if !ok {
					continue
				}
				counts[id]++
				if counts[id] != 1 || spans[sp] || len(op.Places) != 1 || !typedIRFieldStoreNoExtras(op) {
					return false
				}
				spans[sp] = true
				if sp == defspan {
					if store.block != 0 || op.Op != IRStore || op.Span != assignspan || len(op.Inputs) != 1 || len(op.Results) != 0 {
						return false
					}
					store = typedIRPrivatePointerLocalSave(block.ID, k, op, f.Places[id])
				} else {
					if op.Op != IRLoad || op.Type != c.typ || op.Span != sp || len(op.Inputs) != 0 || len(op.Results) != 1 {
						return false
					}
					v := op.Results[0]
					if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Type != c.typ || f.Values[v].Span != sp || samples[v].block != 0 {
						return false
					}
					r := typedIRPrivatePointerLocalSave(block.ID, k, op, f.Places[id])
					loads[id] = r
					samples[v] = r
					sampleRole[v] = roles[sp]
				}
			}
		}
	}
	if len(spans) != len(own) || len(loads) != len(roles) || producer.block == 0 || decl.block == 0 || store.block == 0 || producer.block != decl.block || decl.block != store.block || !(producer.row < decl.row && decl.row < store.row) || c.ordinal < 0 || c.ordinal >= len(producer.op.Results) || store.op.Inputs[0] != producer.op.Results[c.ordinal] || !typedIRPrivatePointerLocalCallSource(e, src, c.call, producer, produced, callIndex) {
		return false
	}
	// Whole frame physical use census of original sampled descriptor values
	// as well as exact producer result. Other consumers cannot silently
	// change the checked source role or tuple ordinal.
	values := map[IRValueID]*typedIRReadonlyPointerValue{}
	for v := range samples {
		values[v] = &typedIRReadonlyPointerValue{}
	}
	pv := producer.op.Results[c.ordinal]
	if values[pv] != nil {
		return false
	}
	values[pv] = &typedIRReadonlyPointerValue{}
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
		for k, op := range block.Instrs {
			for _, v := range op.Results {
				if x := values[v]; x != nil {
					x.defs++
				}
			}
			for j, v := range op.Inputs {
				use(v, typedIRReadonlyPointerUse{role: 3, block: block.ID, row: k, ordinal: j})
			}
			use(op.Callee, typedIRReadonlyPointerUse{role: 4, block: block.ID, row: k})
			for j, sc := range op.SelectCases {
				use(sc.Channel, typedIRReadonlyPointerUse{role: 5, block: block.ID, row: k, ordinal: j})
				use(sc.Send, typedIRReadonlyPointerUse{role: 5, block: block.ID, row: k, ordinal: j})
			}
		}
	}
	x := values[pv]
	if x.defs != 1 || len(x.uses) != 1 || x.uses[0] != (typedIRReadonlyPointerUse{role: 3, block: store.block, row: store.row, ordinal: 0}) {
		return false
	}
	for v, r := range samples {
		x := values[v]
		role := sampleRole[v]
		if x.defs != 1 || len(x.uses) != 1 {
			return false
		}
		u := x.uses[0]
		if role.field != nil {
			if u.role != 1 || u.pl == 0 || int(u.pl) >= len(f.Places) {
				return false
			}
			pl := f.Places[u.pl]
			sel := src.Info.Selections[role.field]
			if pl.Kind != IRPlaceDeref || pl.Parent != 0 || pl.Symbol != 0 || pl.Index != 0 || len(pl.Field) != 0 || pl.Base != v || pl.Span != p.SpanNode(role.field) || pl.Type == 0 || int(pl.Type) >= len(p.Types) || !types.Identical(p.Types[pl.Type].Go, c.ptr.Elem()) || len(children[pl.ID]) != 1 {
				return false
			}
			ch := f.Places[children[pl.ID][0]]
			if ch.Kind != IRPlaceField || ch.Base != 0 || ch.Index != 0 || ch.Symbol != 0 || len(ch.Field) != 1 || ch.Field[0] != sel.Index()[0] || ch.Span != pl.Span || ch.Type == 0 || int(ch.Type) >= len(p.Types) || !types.Identical(p.Types[ch.Type].Go, sel.Obj().Type()) {
				return false
			}
		} else if role.ret != nil {
			if u.role != 6 || u.block != r.block || u.ordinal != role.ordinal {
				return false
			}
			term := f.Blocks[u.block].Term
			if term.Kind != IRReturn || term.Span != p.SpanNode(role.ret) || len(term.Inputs) != len(role.ret.Results) {
				return false
			}
		} else {
			if u.role != 3 || u.block != r.block || u.row <= r.row || u.row >= len(f.Blocks[u.block].Instrs) {
				return false
			}
			op := f.Blocks[u.block].Instrs[u.row]
			if role.niltest != nil {
				if u.ordinal != 0 || op.Op != IRIsNil || len(op.Inputs) != 1 || len(op.Results) != 1 || op.Token != role.niltest.Op || op.Span != p.SpanNode(role.niltest) {
					return false
				}
			} else if role.call != nil {
				if op.Op != IRCall || u.ordinal != role.ordinal || op.Span != p.SpanNode(role.call) || len(op.Inputs) != len(role.call.Args) || !typedIRPrivatePointerLocalCallSource(e, src, role.call, typedIRPrivatePointerLocalSave(u.block, u.row, op, IRPlace{}), produced, callIndex) {
					return false
				}
			} else {
				return false
			}
		}
	}
	c.decl = decl
	c.loads = loads
	c.stores = map[IRPlaceID]typedIRPrivatePointerLocalRow{store.place.ID: store}
	return true
}
