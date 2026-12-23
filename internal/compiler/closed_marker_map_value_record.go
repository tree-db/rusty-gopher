package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A concrete value record can copy a single map header without copying
// its contents. Keep this marker-map layout separate from older generic
// scalar/paired-map records: the unnamed empty payload is not an ABI
// for a named or populated struct.
type closedMarkerMapRecord struct {
	record *types.Named
	slot   *types.Var
	key    *types.Basic
	symbol string
}

func checkedClosedMarkerMapRecord(n *types.Named, symbol string) *closedMarkerMapRecord {
	if n == nil || n.Origin() == n || n.TypeArgs().Len() != 1 || n.Origin().TypeParams().Len() != 1 || symbol == "" {
		return nil
	}
	key, _ := n.TypeArgs().At(0).(*types.Basic)
	if key != types.Typ[types.String] && key != types.Typ[types.Int] {
		return nil // do not transfer DeleteRange authority to the NaN-key domain
	}
	org := n.Origin()
	cs, _ := n.Underlying().(*types.Struct)
	os, _ := org.Underlying().(*types.Struct)
	if org.Obj().Pkg() == nil || org.Obj().Parent() != org.Obj().Pkg().Scope() ||
		cs == nil || os == nil || cs.NumFields() != 1 || os.NumFields() != 1 ||
		cs.Tag(0) != "" || os.Tag(0) != "" {
		return nil
	}
	f, prev := cs.Field(0), os.Field(0)
	actual, _ := f.Type().(*types.Map)
	template, _ := prev.Type().(*types.Map)
	if f.Embedded() || f.Name() == "_" || f.Origin() != prev.Origin() ||
		actual == nil || template == nil || !types.Identical(template.Key(), org.TypeParams().At(0)) ||
		actual.Key() != key || !emptyMapValue(template.Elem()) || !emptyMapValue(actual.Elem()) ||
		!types.Identical(template.Elem(), actual.Elem()) {
		return nil
	}
	return &closedMarkerMapRecord{record: n, slot: f, key: key, symbol: symbol}
}

func (r *closedMarkerMapRecord) rustMapType() string {
	k := "i64"
	if r.key == types.Typ[types.String] {
		k = "crate::go_string::Str"
	}
	return "crate::go_map::Map<" + k + ", ()>"
}

func (r *closedMarkerMapRecord) rustDecl() string {
	vis := "pub(crate)"
	if r.slot.Exported() {
		vis = "pub"
	}
	return fmt.Sprintf("#[derive(Clone, Debug, Default)]\npub struct %s { %s %s: %s }\n",
		r.symbol, vis, name(r.slot.Name()), r.rustMapType())
}

// A direct exact field read on the value receiver is a header read.
// Promoted fields, dynamic paths and another copy's field are distinct.
func (r *closedMarkerMapRecord) receiverField(p *Package, x ast.Expr, recv *types.Var) *types.Map {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || listIdent(p.Info, s.X) != recv {
		return nil
	}
	sel := p.Info.Selections[s]
	if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || sel.Index()[0] != 0 ||
		!types.Identical(sel.Recv(), recv.Type()) {
		return nil
	}
	slot, _ := sel.Obj().(*types.Var)
	if slot == nil || slot.Origin() != r.slot.Origin() {
		return nil
	}
	m, _ := slot.Type().(*types.Map)
	return m
}

type closedMarkerMapDeleteRange struct {
	pkg      *Package
	fn       *types.Func
	decl     *ast.FuncDecl
	mapType  *types.Map
	rustName string
}

func exactMarkerMapConstraint(m, key, value *types.TypeParam) bool {
	i, _ := m.Constraint().Underlying().(*types.Interface)
	if i == nil || i.NumMethods() != 0 || i.NumEmbeddeds() != 1 {
		return false
	}
	u, _ := i.EmbeddedType(0).(*types.Union)
	if u == nil || u.Len() != 1 || !u.Term(0).Tilde() {
		return false
	}
	t, _ := u.Term(0).Type().(*types.Map)
	return t != nil && types.Identical(t.Key(), key) && types.Identical(t.Elem(), value)
}

// Prepare the authentic dependency body, not a known name or a
// substitute stdlib API. The caller still owes full module provenance
// and physical Rust linkage before activating either specialization.
func prepareClosedMarkerMapDeleteRange(p *Package, d *ast.FuncDecl, m *types.Map,
	rustName string) *closedMarkerMapDeleteRange {
	if p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil ||
		len(d.Body.List) != 1 || m == nil || rustName == "" || !emptyMapValue(m.Elem()) ||
		m.Key() != types.Typ[types.String] && m.Key() != types.Typ[types.Int] {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Parent() != p.Type.Scope() || f.Name() == "_" {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.TypeParams().Len() != 3 || s.Recv() != nil || s.Variadic() ||
		s.Params().Len() != 1 || s.Results().Len() != 0 ||
		!types.Identical(s.Params().At(0).Type(), s.TypeParams().At(0)) ||
		!exactMarkerMapConstraint(s.TypeParams().At(0), s.TypeParams().At(1), s.TypeParams().At(2)) {
		return nil
	}
	t, err := types.Instantiate(nil, s, []types.Type{m, m.Key(), m.Elem()}, true)
	if err != nil || !types.Identical(t.(*types.Signature).Params().At(0).Type(), m) {
		return nil
	}
	walk, _ := d.Body.List[0].(*ast.RangeStmt)
	if walk == nil || walk.Tok != token.DEFINE || walk.Value != nil || walk.Body == nil ||
		len(walk.Body.List) != 1 || listIdent(p.Info, walk.X) != s.Params().At(0) {
		return nil
	}
	id, _ := walk.Key.(*ast.Ident)
	key, _ := p.Info.Defs[id].(*types.Var)
	if key == nil || id.Name == "_" || !types.Identical(key.Type(), s.TypeParams().At(1)) {
		return nil
	}
	call := closedMarkerMapExprCall(walk.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		listIdent(p.Info, call.Fun) != types.Universe.Lookup("delete") ||
		listIdent(p.Info, call.Args[0]) != s.Params().At(0) || listIdent(p.Info, call.Args[1]) != key {
		return nil
	}
	return &closedMarkerMapDeleteRange{pkg: p, fn: f, decl: d, mapType: m, rustName: rustName}
}

func (b *closedMarkerMapDeleteRange) rust() string {
	t := (&closedMarkerMapRecord{key: b.mapType.Key().(*types.Basic)}).rustMapType()
	// Retain the actual range/Delete operation and the original live
	// map backing, including nil. Chosen traversal is one allowed order
	// for these reflexive scalar key types, not Go random-order parity.
	return fmt.Sprintf("pub fn %s(_g_map: %s) { for _g_key in _g_map.keys_at_range_start() { if _g_map.get_ok(&_g_key).1 { _g_map.delete(&_g_key); } } }\n", b.rustName, t)
}

func (r *closedMarkerMapRecord) lowerDeleteRangeWrapper(p *Package, d *ast.FuncDecl,
	b *closedMarkerMapDeleteRange, qualified string) string {
	if r == nil || p == nil || p.Info == nil || d == nil || d.Recv == nil || d.Body == nil ||
		len(d.Body.List) != 1 || b == nil || b.pkg == nil || b.fn == nil || qualified == "" ||
		!types.Identical(r.slot.Type(), b.mapType) || p.Type != r.record.Obj().Pkg() {
		return ""
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil {
		return ""
	}
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || s.RecvTypeParams().Len() != 1 || s.TypeParams().Len() != 0 ||
		s.Variadic() || s.Params().Len() != 0 || s.Results().Len() != 0 {
		return ""
	}
	from, _ := s.Recv().Type().(*types.Named)
	if from == nil || from.Origin() != r.record.Origin() || from.TypeArgs().Len() != 1 ||
		!types.Identical(from.TypeArgs().At(0), s.RecvTypeParams().At(0)) {
		return ""
	}
	call := closedMarkerMapExprCall(d.Body.List[0])
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return ""
	}
	hostMap := r.receiverField(p, call.Args[0], s.Recv())
	if hostMap == nil || !types.Identical(hostMap.Key(), s.RecvTypeParams().At(0)) ||
		!types.Identical(hostMap.Elem(), b.mapType.Elem()) {
		return ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return ""
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	site, _ := p.Info.Uses[id].(*types.PkgName)
	inst, okay := p.Info.Instances[sel.Sel]
	if site == nil || site.Imported() != b.pkg.Type || p.Info.Uses[sel.Sel] != b.fn ||
		!okay || inst.TypeArgs.Len() != 3 || !types.Identical(inst.TypeArgs.At(0), hostMap) ||
		!types.Identical(inst.TypeArgs.At(1), hostMap.Key()) ||
		!types.Identical(inst.TypeArgs.At(2), hostMap.Elem()) {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) { %s(_g_owner.%s.clone()); } }\n",
		r.symbol, name(f.Name()), r.symbol, qualified, name(r.slot.Name()))
}

func closedMarkerMapExprCall(stmt ast.Stmt) *ast.CallExpr {
	expr, _ := stmt.(*ast.ExprStmt)
	if expr == nil {
		return nil
	}
	call, _ := ast.Unparen(expr.X).(*ast.CallExpr)
	return call
}
