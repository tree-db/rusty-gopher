package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// Independently certify the complete live scalar methods of a value
// receiver marker-map record. The actual map handle is the identity;
// neither passing the record by value nor updating through the call
// should snapshot the backing store.
func (r *closedMarkerMapRecord) plainValueMethod(p *Package, d *ast.FuncDecl) (*types.Func, *types.Signature, *types.TypeParam) {
	if r == nil || p == nil || p.Info == nil || d == nil || d.Recv == nil || d.Body == nil ||
		r.record.Obj().Pkg() != p.Type {
		return nil, nil, nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f.Name() == "_" {
		return nil, nil, nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || s.RecvTypeParams().Len() != 1 || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Recv().Name() == "_" || s.Recv().Name() == "" {
		return nil, nil, nil
	}
	n, _ := s.Recv().Type().(*types.Named)
	formal := s.RecvTypeParams().At(0)
	if n == nil || n.Origin() != r.record.Origin() || n.TypeArgs().Len() != 1 ||
		!types.Identical(n.TypeArgs().At(0), formal) {
		return nil, nil, nil
	}
	return f, s, formal
}

func (r *closedMarkerMapRecord) rustKeyType() string {
	if r.key == types.Typ[types.String] {
		return "crate::go_string::Str"
	}
	return "i64"
}

func (r *closedMarkerMapRecord) rustNew(p *Package, d *ast.FuncDecl, symbol string) string {
	if r == nil || p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil ||
		len(d.Body.List) != 1 || p.Type != r.record.Obj().Pkg() || symbol == "" {
		return ""
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Parent() != p.Type.Scope() {
		return ""
	}
	s := f.Type().(*types.Signature)
	if s.TypeParams().Len() != 1 || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || s.Variadic() {
		return ""
	}
	n, _ := s.Results().At(0).Type().(*types.Named)
	if n == nil || n.Origin() != r.record.Origin() || n.TypeArgs().Len() != 1 ||
		!types.Identical(n.TypeArgs().At(0), s.TypeParams().At(0)) {
		return ""
	}
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return ""
	}
	l, _ := ast.Unparen(ret.Results[0]).(*ast.CompositeLit)
	if l == nil || len(l.Elts) != 1 || !types.Identical(p.Info.TypeOf(l), n) {
		return ""
	}
	binding, _ := l.Elts[0].(*ast.KeyValueExpr)
	if binding == nil {
		return ""
	}
	slot, _ := listIdent(p.Info, binding.Key).(*types.Var)
	call, _ := ast.Unparen(binding.Value).(*ast.CallExpr)
	if slot == nil || slot.Origin() != r.slot.Origin() || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != 1 || listIdent(p.Info, call.Fun) != types.Universe.Lookup("make") ||
		!p.Info.Types[ast.Unparen(call.Args[0])].IsType() || !types.Identical(p.Info.TypeOf(call), slot.Type()) {
		return ""
	}
	return fmt.Sprintf("pub fn %s() -> %s { %s { %s: <%s>::literal(Vec::new()) } }\n",
		symbol, r.symbol, r.symbol, name(r.slot.Name()), r.rustMapType())
}

func (r *closedMarkerMapRecord) keyIndex(p *Package, x ast.Expr, recv, key *types.Var) bool {
	idx, _ := ast.Unparen(x).(*ast.IndexExpr)
	if idx == nil || listIdent(p.Info, idx.Index) != key {
		return false
	}
	m := r.receiverField(p, idx.X, recv)
	return m != nil && types.Identical(m.Key(), key.Type()) && emptyMapValue(m.Elem())
}

func (r *closedMarkerMapRecord) rustPut(p *Package, d *ast.FuncDecl) string {
	f, s, tp := r.plainValueMethod(p, d)
	if f == nil || s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), tp) ||
		s.Results().Len() != 0 || len(d.Body.List) != 1 {
		return ""
	}
	a, b := listAssign(d.Body.List[0], token.ASSIGN)
	v, _ := ast.Unparen(b).(*ast.CompositeLit)
	if !r.keyIndex(p, a, s.Recv(), s.Params().At(0)) || v == nil || len(v.Elts) != 0 ||
		!emptyMapValue(p.Info.TypeOf(v)) {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, _g_key: %s) { _g_owner.%s.put(_g_key, ()); } }\n",
		r.symbol, name(f.Name()), r.symbol, r.rustKeyType(), name(r.slot.Name()))
}

func (r *closedMarkerMapRecord) rustPresence(p *Package, d *ast.FuncDecl) string {
	f, s, tp := r.plainValueMethod(p, d)
	if f == nil || s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), tp) ||
		s.Results().Len() != 1 || s.Results().At(0).Name() != "" || s.Results().At(0).Type() != types.Typ[types.Bool] ||
		len(d.Body.List) != 2 {
		return ""
	}
	assign, _ := d.Body.List[0].(*ast.AssignStmt)
	ret, _ := d.Body.List[1].(*ast.ReturnStmt)
	if assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 || len(assign.Rhs) != 1 ||
		ret == nil || len(ret.Results) != 1 || !r.keyIndex(p, assign.Rhs[0], s.Recv(), s.Params().At(0)) {
		return ""
	}
	blank, _ := assign.Lhs[0].(*ast.Ident)
	id, _ := assign.Lhs[1].(*ast.Ident)
	ok, _ := p.Info.Defs[id].(*types.Var)
	if blank == nil || blank.Name != "_" || ok == nil || id.Name == "_" || ok.Type() != types.Typ[types.Bool] ||
		listIdent(p.Info, ret.Results[0]) != ok {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, _g_key: %s) -> bool { _g_owner.%s.get_ok(&_g_key).1 } }\n",
		r.symbol, name(f.Name()), r.symbol, r.rustKeyType(), name(r.slot.Name()))
}

func (r *closedMarkerMapRecord) rustRemove(p *Package, d *ast.FuncDecl) string {
	f, s, tp := r.plainValueMethod(p, d)
	if f == nil || s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), tp) ||
		s.Results().Len() != 0 || len(d.Body.List) != 1 {
		return ""
	}
	call := closedMarkerMapExprCall(d.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		listIdent(p.Info, call.Fun) != types.Universe.Lookup("delete") ||
		r.receiverField(p, call.Args[0], s.Recv()) == nil || listIdent(p.Info, call.Args[1]) != s.Params().At(0) {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, _g_key: %s) { _g_owner.%s.delete(&_g_key); } }\n",
		r.symbol, name(f.Name()), r.symbol, r.rustKeyType(), name(r.slot.Name()))
}

func (r *closedMarkerMapRecord) rustSize(p *Package, d *ast.FuncDecl) string {
	f, s, _ := r.plainValueMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || s.Results().At(0).Type() != types.Typ[types.Int] ||
		len(d.Body.List) != 1 {
		return ""
	}
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return ""
	}
	call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		listIdent(p.Info, call.Fun) != types.Universe.Lookup("len") ||
		r.receiverField(p, call.Args[0], s.Recv()) == nil {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) -> i64 { _g_owner.%s.len() } }\n",
		r.symbol, name(f.Name()), r.symbol, name(r.slot.Name()))
}

// Of uses the actual borrowed variadic header. The receiver's independent
// map backing is new, but source values are fetched left-to-right from
// the original Slice without replacing it by a host Vec.
func (r *closedMarkerMapRecord) rustVariadicOf(p *Package, d, ctor, put *ast.FuncDecl,
	ctorSymbol, symbol string) string {
	if r == nil || p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil ||
		len(d.Body.List) != 3 || symbol == "" ||
		r.rustNew(p, ctor, ctorSymbol) == "" || r.rustPut(p, put) == "" {
		return ""
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Parent() != p.Type.Scope() {
		return ""
	}
	s := f.Type().(*types.Signature)
	if s.TypeParams().Len() != 1 || s.Params().Len() != 1 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !s.Variadic() {
		return ""
	}
	tp := s.TypeParams().At(0)
	resTyp, _ := s.Results().At(0).Type().(*types.Named)
	vs, _ := s.Params().At(0).Type().(*types.Slice)
	if resTyp == nil || resTyp.Origin() != r.record.Origin() || resTyp.TypeArgs().Len() != 1 ||
		!types.Identical(resTyp.TypeArgs().At(0), tp) || vs == nil || !types.Identical(vs.Elem(), tp) {
		return ""
	}
	left, initial := listAssign(d.Body.List[0], token.DEFINE)
	resultName, _ := ast.Unparen(left).(*ast.Ident)
	result, _ := p.Info.Defs[resultName].(*types.Var)
	creation, _ := ast.Unparen(initial).(*ast.CallExpr)
	if result == nil || resultName.Name == "_" || !types.Identical(result.Type(), resTyp) ||
		creation == nil || creation.Ellipsis.IsValid() || len(creation.Args) != 0 ||
		!types.Identical(p.Info.TypeOf(creation), resTyp) {
		return ""
	}
	indexed, _ := ast.Unparen(creation.Fun).(*ast.IndexExpr)
	if indexed == nil {
		return ""
	}
	id, _ := ast.Unparen(indexed.X).(*ast.Ident)
	inst, okay := p.Info.Instances[id]
	if id == nil || p.Info.Uses[id] != p.Info.Defs[ctor.Name] || !okay ||
		inst.TypeArgs.Len() != 1 || !types.Identical(inst.TypeArgs.At(0), tp) {
		return ""
	}
	loop, _ := d.Body.List[1].(*ast.RangeStmt)
	ret, _ := d.Body.List[2].(*ast.ReturnStmt)
	if loop == nil || loop.Body == nil || len(loop.Body.List) != 1 || loop.Tok != token.DEFINE ||
		listIdent(p.Info, loop.X) != s.Params().At(0) ||
		ret == nil || len(ret.Results) != 1 || listIdent(p.Info, ret.Results[0]) != result {
		return ""
	}
	blank, _ := loop.Key.(*ast.Ident)
	item, _ := loop.Value.(*ast.Ident)
	val, _ := p.Info.Defs[item].(*types.Var)
	call := closedMarkerMapExprCall(loop.Body.List[0])
	if blank == nil || blank.Name != "_" || val == nil || item.Name == "_" || !types.Identical(val.Type(), tp) ||
		call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() || listIdent(p.Info, call.Args[0]) != val {
		return ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != result {
		return ""
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 ||
		!types.Identical(pick.Recv(), result.Type()) {
		return ""
	}
	target, _ := pick.Obj().(*types.Func)
	if target == nil || target.Origin() != p.Info.Defs[put.Name] {
		return ""
	}
	return fmt.Sprintf("pub fn %s(_g_vals: crate::go_slice::Slice<%s>) -> %s { let _g_set = %s(); for _g_i in 0.._g_vals.len() { let _g_key = _g_vals.get(usize::try_from(_g_i).expect(\"index out of range\")); %s::%s(_g_set.clone(), _g_key); } _g_set }\n",
		symbol, r.rustKeyType(), r.symbol, ctorSymbol, r.symbol, name(target.Name()))
}

// Use the existing legal Go map schedule: initial keys and live
// membership just before a synchronous callback, without holding a
// map borrow. No promise about the stock runtime's random order.
func (r *closedMarkerMapRecord) rustEach(p *Package, d *ast.FuncDecl) string {
	f, s, tp := r.plainValueMethod(p, d)
	if f == nil || s.Params().Len() != 1 || s.Results().Len() != 0 || len(d.Body.List) != 1 {
		return ""
	}
	fn, _ := s.Params().At(0).Type().(*types.Signature)
	if fn == nil || fn.Recv() != nil || fn.Variadic() || fn.TypeParams().Len() != 0 ||
		fn.Params().Len() != 1 || !types.Identical(fn.Params().At(0).Type(), tp) || fn.Results().Len() != 0 {
		return ""
	}
	loop, _ := d.Body.List[0].(*ast.RangeStmt)
	if loop == nil || loop.Tok != token.DEFINE || loop.Value != nil || loop.Body == nil ||
		len(loop.Body.List) != 1 || r.receiverField(p, loop.X, s.Recv()) == nil {
		return ""
	}
	id, _ := loop.Key.(*ast.Ident)
	key, _ := p.Info.Defs[id].(*types.Var)
	call := closedMarkerMapExprCall(loop.Body.List[0])
	if key == nil || id.Name == "_" || !types.Identical(key.Type(), tp) || call == nil ||
		call.Ellipsis.IsValid() || len(call.Args) != 1 || listIdent(p.Info, call.Fun) != s.Params().At(0) ||
		listIdent(p.Info, call.Args[0]) != key {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, mut _g_fn: Option<&mut dyn FnMut(%s)>) { let _g_map = _g_owner.%s; for _g_key in _g_map.keys_at_range_start() { if _g_map.get_ok(&_g_key).1 { _g_fn.as_deref_mut().expect(\"nil Go function\")(_g_key); } } } }\n",
		r.symbol, name(f.Name()), r.symbol, r.rustKeyType(), name(r.slot.Name()))
}
