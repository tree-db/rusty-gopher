package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"
)

// A proved private lexical Func slot stores only a sampled callable
// descriptor. Its original evaluated RHS, declaration resets, Store
// clone, two Load clones, nil test and indirect call stay in their
// original checked IR rows. No change to projection or callable owners.
type typedIRPrivateCallableLocalPlan struct {
	p      *IRProgram
	b      *typedIRInstanceBindings
	frames map[*IRFunction]map[IRSymbolID]*typedIRPrivateCallableLocal
}
type typedIRPrivateCallableLocal struct {
	f                     *IRFunction
	id                    IRSymbolID
	obj                   *types.Var
	typ                   IRTypeID
	def                   *ast.Ident
	assign                *ast.AssignStmt
	rhs, byteIndex        *ast.IndexExpr
	selector              *ast.SelectorExpr
	receiver, data, index *ast.Ident
	field                 *types.Var
	ordinal               int
	cond                  *ast.IfStmt
	test                  *ast.BinaryExpr
	call                  *ast.CallExpr
	nilUse, callUse       *ast.Ident
	decl, store           typedIRPrivatePointerLocalRow
	loads                 map[IRPlaceID]typedIRPrivatePointerLocalRow
	// Selected original producer / consumer / path receipts. They are
	// rederived on a fresh selected-frame check before rendering.
	witness []typedIRPrivatePointerLocalRow
	path    []IRPlace
	branch  IRTerminator
}

func (p *typedIRPrivateCallableLocalPlan) raw(e irRustEmitter, id IRSymbolID) *typedIRPrivateCallableLocal {
	if p == nil || e.p == nil || p.p != e.p || e.fn == nil || e.interfaces == nil || p.b != e.interfaces.familyBindings {
		return nil
	}
	return p.frames[e.fn][id]
}
func (p *typedIRPrivateCallableLocalPlan) slot(e irRustEmitter, id IRSymbolID) *typedIRPrivateCallableLocal {
	c := p.raw(e, id)
	if c == nil || c.f != e.fn || c.id != id || id == 0 || int(id) >= len(e.p.Symbols) || e.p.Symbols[id].Object != c.obj || e.p.Symbols[id].Type != c.typ || c.typ == 0 || int(c.typ) >= len(e.p.Types) || !types.Identical(e.p.Types[c.typ].Go, c.obj.Type()) || p.b.locals[e.fn.Instance][c.obj] != id {
		return nil
	}
	return c
}
func (p *typedIRPrivateCallableLocalPlan) ownsPlace(e irRustEmitter, id IRPlaceID) bool {
	if p == nil || p.p != e.p || e.fn == nil || id == 0 || int(id) >= len(e.fn.Places) || e.interfaces == nil || p.b != e.interfaces.familyBindings {
		return false
	}
	if p.raw(e, e.fn.Places[id].Symbol) != nil {
		return true
	}
	for _, c := range p.frames[e.fn] {
		if c.store.place.ID == id {
			return true
		}
		if _, ok := c.loads[id]; ok {
			return true
		}
	}
	return false
}
func (p *typedIRPrivateCallableLocalPlan) declare(e irRustEmitter, i IRInstr) (string, bool, error) {
	if p.raw(e, i.Symbol) == nil {
		if p != nil && p.p == e.p && e.fn != nil {
			for _, c := range p.frames[e.fn] {
				if c.decl.block == e.block && c.decl.row == e.instructionIndex {
					return "", true, fmt.Errorf("different sealed callable local declaration symbol")
				}
			}
		}
		return "", false, nil
	}
	c := p.slot(e, i.Symbol)
	if c == nil || !c.decl.matches(e, i) {
		return "", true, fmt.Errorf("different sealed callable local declaration")
	}
	z, err := e.zero(c.typ)
	if err != nil {
		return "", true, err
	}
	return e.local(c.id) + " = " + z + ";\n", true, nil
}
func (p *typedIRPrivateCallableLocalPlan) place(e irRustEmitter, id IRPlaceID, store bool, value string) (string, bool, error) {
	if !p.ownsPlace(e, id) {
		return "", false, nil
	}
	pl := e.fn.Places[id]
	c := p.slot(e, pl.Symbol)
	if c == nil {
		return "", true, fmt.Errorf("different sealed callable local identity")
	}
	var r typedIRPrivatePointerLocalRow
	if store {
		if c.store.place.ID != id {
			return "", true, fmt.Errorf("different sealed callable local Store place")
		}
		r = c.store
	} else {
		r = c.loads[id]
	}
	if r.block == 0 || !reflect.DeepEqual(r.place, pl) || !r.matches(e, r.op) {
		return "", true, fmt.Errorf("different sealed callable local physical row")
	}
	if !store {
		return e.local(c.id) + ".clone()", true, nil
	}
	if len(r.op.Inputs) != 1 || value != "("+e.value(r.op.Inputs[0])+").clone()" {
		return "", true, fmt.Errorf("different sealed callable local sampled Store")
	}
	return e.local(c.id) + " = " + value + ";\n", true, nil
}
func (p *typedIRPrivateCallableLocalPlan) recheckFrame(e irRustEmitter) error {
	if p == nil || e.fn == nil || len(p.frames[e.fn]) == 0 {
		return nil
	}
	if p.p != e.p || e.interfaces == nil || p.b != e.interfaces.familyBindings {
		return fmt.Errorf("different sealed callable local program")
	}
	fresh := prepareTypedIRPrivateCallableLocals(e)
	if fresh == nil || !reflect.DeepEqual(p.frames[e.fn], fresh.frames[e.fn]) {
		return fmt.Errorf("different sealed callable local frame proof")
	}
	return nil
}

func typedIRCallableLocalFirstCall(s ast.Stmt) *ast.CallExpr {
	if x, ok := s.(*ast.IfStmt); ok {
		s = x.Init
	}
	switch x := s.(type) {
	case *ast.AssignStmt:
		if len(x.Rhs) == 1 {
			c, _ := x.Rhs[0].(*ast.CallExpr)
			return c
		}
	case *ast.ExprStmt:
		c, _ := x.X.(*ast.CallExpr)
		return c
	}
	return nil
}
func typedIRCallableLocalSourceCandidate(e irRustEmitter, src *Package, a *ast.AssignStmt, cond *ast.IfStmt) *typedIRPrivateCallableLocal {
	p, f, b := e.p, e.fn, e.interfaces.familyBindings
	if a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || cond.Init != nil || cond.Body == nil || len(cond.Body.List) == 0 {
		return nil
	}
	def, ok := a.Lhs[0].(*ast.Ident)
	if !ok {
		return nil
	}
	obj, ok := src.Info.Defs[def].(*types.Var)
	if !ok || obj.Name() == "_" || obj.Pos() != def.Pos() || obj.Parent() == nil || obj.Parent().Lookup(obj.Name()) != obj {
		return nil
	}
	n, ok := obj.Type().(*types.Named)
	if !ok || n.Obj() == nil || n.Obj().Pkg() == nil || n.Obj().Parent() != n.Obj().Pkg().Scope() || p.packageIDs[n.Obj().Pkg()] == 0 || n.TypeArgs().Len() != 0 || n.TypeParams().Len() != 0 {
		return nil
	}
	sig, ok := n.Underlying().(*types.Signature)
	if !ok || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return nil
	}
	id := b.locals[f.Instance][obj]
	if id == 0 || int(id) >= len(p.Symbols) {
		return nil
	}
	s := p.Symbols[id]
	if s.ID != id || s.Object != obj || s.Kind != IRSymbolVar || s.Global || s.External || s.Package != f.Package || s.Type == 0 || int(s.Type) >= len(p.Types) || p.Types[s.Type].ID != s.Type || p.Types[s.Type].Kind != IRTypeNamed || !types.Identical(p.Types[s.Type].Go, obj.Type()) {
		return nil
	}
	shape, ok := e.memoryShape(s.Type)
	if !ok || shape.Kind != IRTypeSignature {
		return nil
	}
	rt, err := e.rustType(s.Type)
	if err != nil || !strings.HasPrefix(rt, "crate::go_callable::Func<") {
		return nil
	}
	rhs, ok := a.Rhs[0].(*ast.IndexExpr)
	if !ok || !types.Identical(src.Info.TypeOf(rhs), obj.Type()) {
		return nil
	}
	selExpr, ok := rhs.X.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	rec, ok := selExpr.X.(*ast.Ident)
	if !ok {
		return nil
	}
	recType := src.Info.TypeOf(rec)
	ptr, ok := recType.(*types.Pointer)
	if !ok {
		return nil
	}
	recordName, ok := ptr.Elem().(*types.Named)
	if !ok || recordName.Obj() == nil || recordName.Obj().Pkg() == nil || p.packageIDs[recordName.Obj().Pkg()] == 0 || recordName.TypeParams().Len() != 0 || recordName.TypeArgs().Len() != 0 {
		return nil
	}
	record, ok := recordName.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	sel := src.Info.Selections[selExpr]
	if sel == nil || sel.Kind() != types.FieldVal || !sel.Indirect() || !types.Identical(sel.Recv(), ptr) || len(sel.Index()) != 1 {
		return nil
	}
	ordinal := sel.Index()[0]
	if ordinal < 0 || ordinal >= record.NumFields() {
		return nil
	}
	field := record.Field(ordinal)
	if field.Embedded() || field != sel.Obj() || src.Info.Uses[selExpr.Sel] != field || !types.Identical(src.Info.TypeOf(selExpr), field.Type()) || !src.Info.Types[selExpr].Addressable() {
		return nil
	}
	arr, ok := field.Type().(*types.Array)
	if !ok || !types.Identical(arr.Elem(), obj.Type()) {
		return nil
	}
	bi, ok := rhs.Index.(*ast.IndexExpr)
	if !ok || !types.Identical(src.Info.TypeOf(bi), types.Typ[types.Uint8]) {
		return nil
	}
	data, ok := bi.X.(*ast.Ident)
	if !ok {
		return nil
	}
	index, ok := bi.Index.(*ast.Ident)
	if !ok {
		return nil
	}
	sl, ok := src.Info.TypeOf(data).(*types.Slice)
	if !ok || !types.Identical(sl.Elem(), types.Typ[types.Uint8]) || !types.Identical(src.Info.TypeOf(index), types.Typ[types.Int]) {
		return nil
	}
	for _, x := range []*ast.Ident{rec, data, index} {
		v, ok := src.Info.Uses[x].(*types.Var)
		if !ok || !typedIRPrivatePointerLocalLexical(src, x, v) {
			return nil
		}
	}
	test, ok := cond.Cond.(*ast.BinaryExpr)
	if !ok || test.Op != token.NEQ {
		return nil
	}
	var nilUse *ast.Ident
	for _, pair := range [][2]ast.Expr{{test.X, test.Y}, {test.Y, test.X}} {
		x, ok := pair[0].(*ast.Ident)
		z, zok := pair[1].(*ast.Ident)
		if ok && zok && src.Info.Uses[x] == obj && src.Info.Uses[z] == types.Universe.Lookup("nil") {
			nilUse = x
		}
	}
	call := typedIRCallableLocalFirstCall(cond.Body.List[0])
	if nilUse == nil || call == nil {
		return nil
	}
	callUse, ok := call.Fun.(*ast.Ident)
	callSig := typedIRPrivatePointerLocalCallSig(src.Info, call)
	if !ok || callSig == nil || src.Info.Uses[callUse] != obj || callUse == nilUse || !typedIRPrivatePointerLocalLexical(src, nilUse, obj) || !typedIRPrivatePointerLocalLexical(src, callUse, obj) || !types.Identical(callSig, sig) {
		return nil
	}
	if sig.Results().Len() == 0 {
		return nil
	}
	uses := 0
	bad := false
	ast.Inspect(f.Body, func(x ast.Node) bool {
		if i, ok := x.(*ast.Ident); ok && src.Info.Uses[i] == obj {
			uses++
			if i != nilUse && i != callUse || !typedIRPrivatePointerLocalLexical(src, i, obj) {
				bad = true
			}
		}
		return true
	})
	if bad || uses != 2 {
		return nil
	}
	return &typedIRPrivateCallableLocal{f: f, id: id, obj: obj, typ: s.Type, def: def, assign: a, rhs: rhs, byteIndex: bi, selector: selExpr, receiver: rec, data: data, index: index, field: field, ordinal: ordinal, cond: cond, test: test, call: call, nilUse: nilUse, callUse: callUse}
}

func typedIRCallableLocalCandidates(e irRustEmitter, b *typedIRInstanceBindings, f *IRFunction) (*Package, map[IRSymbolID]*typedIRPrivateCallableLocal) {
	src, _ := typedIRReadonlyPointerCandidates(e, b, f)
	if src == nil || e.byteRegion != nil && e.byteRegion.owner == f {
		return nil, nil
	}
	e.fn = f
	out := map[IRSymbolID]*typedIRPrivateCallableLocal{}
	outside := false
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			outside = true
		case *ast.RangeStmt:
			if b.Graph.RangeClosure(f.Instance, x) != nil {
				outside = true
			}
		case *ast.BlockStmt:
			for j := 0; j+1 < len(x.List); j++ {
				a, ok := x.List[j].(*ast.AssignStmt)
				cond, y := x.List[j+1].(*ast.IfStmt)
				if ok && y {
					if c := typedIRCallableLocalSourceCandidate(e, src, a, cond); c != nil {
						if out[c.id] != nil {
							outside = true
						}
						out[c.id] = c
					}
				}
			}
		}
		return true
	})
	if outside || len(out) > 32 {
		return nil, nil
	}
	return src, out
}

type typedIRCallableLocalFrameCensus struct {
	produced map[IRValueID]typedIRPrivatePointerLocalRow
	values   map[IRValueID]*typedIRReadonlyPointerValue
	placeOps map[IRPlaceID][]typedIRPrivatePointerLocalRow
	children map[IRPlaceID][]IRPlaceID
	decls    map[IRSymbolID][]typedIRPrivatePointerLocalRow
}

func typedIRCallableLocalCensus(f *IRFunction) *typedIRCallableLocalFrameCensus {
	x := &typedIRCallableLocalFrameCensus{produced: map[IRValueID]typedIRPrivatePointerLocalRow{}, values: map[IRValueID]*typedIRReadonlyPointerValue{}, placeOps: map[IRPlaceID][]typedIRPrivatePointerLocalRow{}, children: map[IRPlaceID][]IRPlaceID{}, decls: map[IRSymbolID][]typedIRPrivatePointerLocalRow{}}
	value := func(id IRValueID) *typedIRReadonlyPointerValue {
		if id == 0 {
			return nil
		}
		v := x.values[id]
		if v == nil {
			v = &typedIRReadonlyPointerValue{}
			x.values[id] = v
		}
		return v
	}
	use := func(id IRValueID, u typedIRReadonlyPointerUse) {
		if v := value(id); v != nil && len(v.uses) < 2 {
			v.uses = append(v.uses, u)
		}
	}
	for k, pl := range f.Places[1:] {
		if pl.ID != IRPlaceID(k+1) {
			return nil
		}
		if pl.Parent != 0 {
			x.children[pl.Parent] = append(x.children[pl.Parent], pl.ID)
		}
		use(pl.Base, typedIRReadonlyPointerUse{role: 1, pl: pl.ID})
		use(pl.Index, typedIRReadonlyPointerUse{role: 2, pl: pl.ID})
	}
	rows := 0
	for k, bl := range f.Blocks[1:] {
		if bl.ID != IRBlockID(k+1) {
			return nil
		}
		rows += len(bl.Instrs)
		if rows > 65536 {
			return nil
		}
		for j, v := range bl.Term.Inputs {
			use(v, typedIRReadonlyPointerUse{role: 6, block: bl.ID, ordinal: j})
		}
		for j, op := range bl.Instrs {
			r := typedIRPrivatePointerLocalRow{block: bl.ID, row: j, op: op}
			if op.Symbol != 0 && op.Op == IRDeclare {
				x.decls[op.Symbol] = append(x.decls[op.Symbol], r)
			}
			for _, id := range op.Results {
				if id == 0 || int(id) >= len(f.Values) || x.produced[id].block != 0 {
					return nil
				}
				x.produced[id] = r
				value(id).defs++
			}
			for i, id := range op.Inputs {
				use(id, typedIRReadonlyPointerUse{role: 3, block: bl.ID, row: j, ordinal: i})
			}
			use(op.Callee, typedIRReadonlyPointerUse{role: 4, block: bl.ID, row: j})
			for i, s := range op.SelectCases {
				use(s.Channel, typedIRReadonlyPointerUse{role: 5, block: bl.ID, row: j, ordinal: i})
				use(s.Send, typedIRReadonlyPointerUse{role: 5, block: bl.ID, row: j, ordinal: i})
			}
			for _, id := range op.Places {
				if len(x.placeOps[id]) < 2 {
					x.placeOps[id] = append(x.placeOps[id], r)
				}
			}
		}
	}
	return x
}
func (x *typedIRCallableLocalFrameCensus) sole(id IRValueID, u typedIRReadonlyPointerUse) bool {
	v := x.values[id]
	return v != nil && v.defs == 1 && len(v.uses) == 1 && v.uses[0] == u
}
func (x *typedIRCallableLocalFrameCensus) opAt(id IRPlaceID, r typedIRPrivatePointerLocalRow) bool {
	rs := x.placeOps[id]
	return len(rs) == 1 && rs[0].block == r.block && rs[0].row == r.row
}
func typedIRCallableLocalCopyRow(r typedIRPrivatePointerLocalRow) typedIRPrivatePointerLocalRow {
	r.place.Field = append([]int(nil), r.place.Field...)
	q := typedIRPrivatePointerLocalSave(r.block, r.row, r.op, r.place)
	q.op.FieldPath = append([]int(nil), r.op.FieldPath...)
	q.op.SelectCases = append([]IRSelectionCase(nil), r.op.SelectCases...)
	if r.op.CompositeKeys != nil {
		q.op.CompositeKeys = make([][]int, len(r.op.CompositeKeys))
		for i, k := range r.op.CompositeKeys {
			q.op.CompositeKeys[i] = append([]int(nil), k...)
		}
	}
	return q
}
func typedIRCallableLocalFrame(e irRustEmitter, src *Package, c *typedIRPrivateCallableLocal, x *typedIRCallableLocalFrameCensus) bool {
	p, f := e.p, e.fn
	typ := func(id IRTypeID, t types.Type) bool {
		return id != 0 && int(id) < len(p.Types) && types.Identical(p.Types[id].Go, t)
	}
	pl := func(id IRPlaceID) (IRPlace, bool) {
		if id == 0 || int(id) >= len(f.Places) {
			return IRPlace{}, false
		}
		r := f.Places[id]
		return r, r.ID == id
	}
	// Recover the three local symbol places from independently checked source spans.
	uses := map[IRSpan]*ast.Ident{p.SpanNode(c.def): c.def, p.SpanNode(c.nilUse): c.nilUse, p.SpanNode(c.callUse): c.callUse}
	own := map[*ast.Ident]IRPlaceID{}
	for _, q := range f.Places[1:] {
		if q.Symbol != c.id {
			continue
		}
		id := uses[q.Span]
		if id == nil || own[id] != 0 || q.Kind != IRPlaceSymbol || q.Type != c.typ || q.Parent != 0 || q.Base != 0 || q.Index != 0 || len(q.Field) != 0 || len(x.children[q.ID]) != 0 {
			return false
		}
		own[id] = q.ID
	}
	if len(own) != 3 {
		return false
	}
	decls := x.decls[c.id]
	if len(decls) != 1 {
		return false
	}
	decl := decls[0]
	d := decl.op
	d.Symbol = 0
	as := p.SpanNode(c.assign)
	if decl.op.Op != IRDeclare || decl.op.Type != c.typ || decl.op.Span != as || len(decl.op.Inputs) != 0 || len(decl.op.Results) != 0 || len(decl.op.Places) != 0 || !typedIRFieldStoreNoExtras(d) {
		return false
	}
	one := func(id IRPlaceID) (typedIRPrivatePointerLocalRow, bool) {
		q, ok := pl(id)
		r := x.placeOps[id]
		if !ok || len(r) != 1 || len(r[0].op.Places) != 1 || r[0].op.Places[0] != id || !typedIRFieldStoreNoExtras(r[0].op) {
			return typedIRPrivatePointerLocalRow{}, false
		}
		z := r[0]
		z.place = q
		return z, true
	}
	store, ok := one(own[c.def])
	if !ok || store.op.Op != IRStore || store.op.Span != as || len(store.op.Inputs) != 1 || len(store.op.Results) != 0 || store.block != decl.block || store.row <= decl.row {
		return false
	}
	load := func(id IRPlaceID, t IRTypeID, span IRSpan) (typedIRPrivatePointerLocalRow, bool) {
		r, ok := one(id)
		if !ok || r.op.Op != IRLoad || r.op.Type != t || r.op.Span != span || r.place.Span != span || len(r.op.Inputs) != 0 || len(r.op.Results) != 1 {
			return r, false
		}
		v := r.op.Results[0]
		return r, v != 0 && int(v) < len(f.Values) && f.Values[v].ID == v && f.Values[v].Type == t && f.Values[v].Span == span
	}
	ns, ok := load(own[c.nilUse], c.typ, p.SpanNode(c.nilUse))
	if !ok {
		return false
	}
	cs, ok := load(own[c.callUse], c.typ, p.SpanNode(c.callUse))
	if !ok {
		return false
	}
	pv := store.op.Inputs[0]
	prod := x.produced[pv]
	if prod.block == 0 || len(prod.op.Places) != 1 || !x.sole(pv, typedIRReadonlyPointerUse{role: 3, block: store.block, row: store.row, ordinal: 0}) {
		return false
	}
	rhsPlace, ok := pl(prod.op.Places[0])
	if !ok || rhsPlace.Type != c.typ || rhsPlace.Kind != IRPlaceIndex || rhsPlace.Parent == 0 || rhsPlace.Base != 0 || rhsPlace.Index == 0 || rhsPlace.Symbol != 0 || len(rhsPlace.Field) != 0 || len(x.children[rhsPlace.ID]) != 0 {
		return false
	}
	rhs, ok := load(rhsPlace.ID, c.typ, p.SpanNode(c.rhs))
	if !ok || rhs.op.Results[0] != pv || rhs.block != decl.block || rhs.row >= decl.row {
		return false
	}
	field, ok := pl(rhsPlace.Parent)
	if !ok || field.Kind != IRPlaceField || field.Parent == 0 || field.Base != 0 || field.Index != 0 || field.Symbol != 0 || !reflect.DeepEqual(field.Field, []int{c.ordinal}) || field.Span != p.SpanNode(c.selector) || !typ(field.Type, c.field.Type()) || len(x.placeOps[field.ID]) != 0 || !reflect.DeepEqual(x.children[field.ID], []IRPlaceID{rhsPlace.ID}) {
		return false
	}
	deref, ok := pl(field.Parent)
	ptr, ptrOK := src.Info.TypeOf(c.receiver).(*types.Pointer)
	if !ok || !ptrOK || deref.Kind != IRPlaceDeref || deref.Parent != 0 || deref.Base == 0 || deref.Index != 0 || deref.Symbol != 0 || len(deref.Field) != 0 || deref.Span != field.Span || !typ(deref.Type, ptr.Elem()) || len(x.placeOps[deref.ID]) != 0 || !reflect.DeepEqual(x.children[deref.ID], []IRPlaceID{field.ID}) {
		return false
	}
	rec, ok := typedIRPrivatePointerLocalSimpleOperand(e, src, c.receiver, ptr, deref.Base, x.produced)
	if !ok || !x.sole(deref.Base, typedIRReadonlyPointerUse{role: 1, pl: deref.ID}) {
		return false
	}
	br := x.produced[rhsPlace.Index]
	if br.block == 0 || len(br.op.Places) != 1 {
		return false
	}
	bp, ok := pl(br.op.Places[0])
	if !ok || bp.Kind != IRPlaceIndex || bp.Parent != 0 || bp.Base == 0 || bp.Index == 0 || bp.Symbol != 0 || len(bp.Field) != 0 || !typ(bp.Type, types.Typ[types.Uint8]) || len(x.children[bp.ID]) != 0 {
		return false
	}
	byteRead, ok := load(bp.ID, bp.Type, p.SpanNode(c.byteIndex))
	if !ok || byteRead.op.Results[0] != rhsPlace.Index || !x.sole(rhsPlace.Index, typedIRReadonlyPointerUse{role: 2, pl: rhsPlace.ID}) {
		return false
	}
	data, ok := typedIRPrivatePointerLocalSimpleOperand(e, src, c.data, src.Info.TypeOf(c.data), bp.Base, x.produced)
	if !ok || !x.sole(bp.Base, typedIRReadonlyPointerUse{role: 1, pl: bp.ID}) {
		return false
	}
	idx, ok := typedIRPrivatePointerLocalSimpleOperand(e, src, c.index, types.Typ[types.Int], bp.Index, x.produced)
	if !ok || !x.sole(bp.Index, typedIRReadonlyPointerUse{role: 2, pl: bp.ID}) {
		return false
	}
	for _, r := range []typedIRPrivatePointerLocalRow{rec, data, idx} {
		if len(r.op.Places) != 1 || !x.opAt(r.op.Places[0], r) || len(x.children[r.op.Places[0]]) != 0 {
			return false
		}
	}
	if rec.block != rhs.block || data.block != rhs.block || idx.block != rhs.block || byteRead.block != rhs.block || !(rec.row+1 == data.row && data.row+1 == idx.row && idx.row+1 == byteRead.row && byteRead.row+1 == rhs.row && rhs.row+1 == decl.row && decl.row+1 == store.row) {
		return false
	}
	// Independent nil sample and actual call sample.
	nv, cv := ns.op.Results[0], cs.op.Results[0]
	nu, cu := x.values[nv], x.values[cv]
	if nu == nil || cu == nil || nu.defs != 1 || cu.defs != 1 || len(nu.uses) != 1 || len(cu.uses) != 1 {
		return false
	}
	u, w := nu.uses[0], cu.uses[0]
	if u.role != 3 || u.ordinal != 0 || u.block != ns.block || u.row <= ns.row || w.role != 4 || w.block != cs.block || w.row <= cs.row {
		return false
	}
	nop := f.Blocks[u.block].Instrs[u.row]
	cop := f.Blocks[w.block].Instrs[w.row]
	cleanNil := nop
	cleanNil.Token = token.ILLEGAL
	if ns.block != store.block || ns.row != store.row+1 || u.row != ns.row+1 || u.row != len(f.Blocks[ns.block].Instrs)-1 || nop.Op != IRIsNil || nop.Token != token.NEQ || nop.Span != p.SpanNode(c.test) || len(nop.Inputs) != 1 || nop.Inputs[0] != nv || len(nop.Results) != 1 || len(nop.Places) != 0 || !typedIRFieldStoreNoExtras(cleanNil) {
		return false
	}
	bv := nop.Results[0]
	if bv == 0 || int(bv) >= len(f.Values) || f.Values[bv].Type != nop.Type || f.Values[bv].Span != nop.Span || nop.Type == 0 || int(nop.Type) >= len(p.Types) {
		return false
	}
	boolType, ok := p.Types[nop.Type].Go.Underlying().(*types.Basic)
	if !ok || boolType.Info()&types.IsBoolean == 0 || !x.sole(bv, typedIRReadonlyPointerUse{role: 6, block: ns.block, ordinal: 0}) {
		return false
	}
	branch := f.Blocks[ns.block].Term
	if branch.Kind != IRBranch || branch.Span != p.SpanNode(c.cond) || len(branch.Inputs) != 1 || branch.Inputs[0] != bv || len(branch.Targets) != 2 || branch.Targets[0] != cs.block || branch.Targets[1] == cs.block || cs.block == ns.block || branch.UseResultSlots {
		return false
	}
	preds := 0
	for _, block := range f.Blocks[1:] {
		for _, target := range block.Term.Targets {
			if target == cs.block {
				if block.ID != ns.block {
					return false
				}
				preds++
			}
		}
	}
	if preds != 1 || cs.row != 0 {
		return false
	}
	previous := cs.row
	for _, id := range cop.Inputs {
		r := x.produced[id]
		if r.block != cs.block || r.row != previous+1 {
			return false
		}
		previous = r.row
	}
	if w.row != previous+1 {
		return false
	}
	call := typedIRPrivatePointerLocalRow{block: w.block, row: w.row, op: cop}
	cleanCall := cop
	cleanCall.Callee = 0
	if cop.Callee != cv || cop.Symbol != 0 || cop.Instance != 0 || cop.Op != IRCall || !typedIRFieldStoreNoExtras(cleanCall) {
		return false
	}
	var ci *typedIRStaticCallableIndex
	if !typedIRPrivatePointerLocalCallSource(e, src, c.call, call, x.produced, &ci) {
		return false
	}
	sig := typedIRPrivatePointerLocalCallSig(src.Info, c.call)
	if sig == nil || len(cop.Results) != sig.Results().Len() {
		return false
	}
	for j, v := range cop.Results {
		if v == 0 || int(v) >= len(f.Values) || f.Values[v].ID != v || f.Values[v].Span != cop.Span || !typ(f.Values[v].Type, sig.Results().At(j).Type()) || x.values[v] == nil || x.values[v].defs != 1 {
			return false
		}
	}
	c.decl = typedIRCallableLocalCopyRow(decl)
	c.store = typedIRCallableLocalCopyRow(store)
	c.loads = map[IRPlaceID]typedIRPrivatePointerLocalRow{ns.place.ID: typedIRCallableLocalCopyRow(ns), cs.place.ID: typedIRCallableLocalCopyRow(cs)}
	nRow := typedIRPrivatePointerLocalRow{block: u.block, row: u.row, op: nop}
	c.witness = nil
	for _, r := range []typedIRPrivatePointerLocalRow{rec, data, idx, byteRead, rhs, ns, nRow, cs, call} {
		c.witness = append(c.witness, typedIRCallableLocalCopyRow(r))
	}
	for _, id := range cop.Inputs {
		r := x.produced[id]
		if r.block == 0 {
			return false
		}
		c.witness = append(c.witness, typedIRCallableLocalCopyRow(r))
		for _, pid := range r.op.Places {
			q, ok := pl(pid)
			if !ok {
				return false
			}
			q.Field = append([]int(nil), q.Field...)
			c.path = append(c.path, q)
		}
	}
	for _, q := range []IRPlace{deref, field, rhsPlace, bp, f.Places[rec.op.Places[0]], f.Places[data.op.Places[0]], f.Places[idx.op.Places[0]]} {
		q.Field = append([]int(nil), q.Field...)
		c.path = append(c.path, q)
	}
	c.branch = branch
	c.branch.Inputs = append([]IRValueID(nil), branch.Inputs...)
	c.branch.Targets = append([]IRBlockID(nil), branch.Targets...)
	return true
}
func prepareTypedIRPrivateCallableLocals(e irRustEmitter) *typedIRPrivateCallableLocalPlan {
	if !typedIRReadonlyPointerFormalScope(e) || verifyTypedIR(e.p) != nil || e.p.checkSourceSnapshot() != nil {
		return nil
	}
	p, b := e.p, e.interfaces.familyBindings
	candidates := map[IRSymbolID]*typedIRPrivateCallableLocal{}
	sources := map[*IRFunction]*Package{}
	for _, f := range p.Functions {
		src, slots := typedIRCallableLocalCandidates(e, b, f)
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
		for k, pl := range f.Places[1:] {
			if pl.ID != IRPlaceID(k+1) {
				return nil
			}
			if c := candidates[pl.Symbol]; c != nil && c.f != f {
				delete(candidates, pl.Symbol)
			}
		}
		for k, block := range f.Blocks[1:] {
			if block.ID != IRBlockID(k+1) {
				return nil
			}
			for _, op := range block.Instrs {
				if c := candidates[op.Symbol]; c != nil && (c.f != f || op.Op != IRDeclare) {
					delete(candidates, op.Symbol)
				}
			}
		}
	}
	frames := map[*IRFunction][]*typedIRPrivateCallableLocal{}
	for id, c := range candidates {
		if counts[id] == 1 {
			frames[c.f] = append(frames[c.f], c)
		}
	}
	out := &typedIRPrivateCallableLocalPlan{p: p, b: b, frames: map[*IRFunction]map[IRSymbolID]*typedIRPrivateCallableLocal{}}
	for f, slots := range frames {
		local := e
		local.fn = f
		x := typedIRCallableLocalCensus(f)
		if x == nil {
			return nil
		}
		for _, c := range slots {
			if typedIRCallableLocalFrame(local, sources[f], c, x) {
				if out.frames[f] == nil {
					out.frames[f] = map[IRSymbolID]*typedIRPrivateCallableLocal{}
				}
				out.frames[f][c.id] = c
			}
		}
	}
	if len(out.frames) == 0 {
		return nil
	}
	return out
}
