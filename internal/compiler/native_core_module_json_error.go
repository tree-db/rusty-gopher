package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type nativeCoreModuleJSONError struct {
	p      *Package
	named  *types.Named
	fields [3]*types.Var
	load   *types.Func
	record *ast.UnaryExpr
	view   *types.Func
	method *types.Func
}

// This is the actual core .json module file error from the numbered
// decoder, not the CLI iterator's similarly named record. The original
// Seek+ReadAll owner hands over the exact named literal and raw cause.
func prepareNativeCoreModuleJSONError(p *Package, named *types.Named, load, view, method *types.Func,
	birth *ast.UnaryExpr,
) *nativeCoreModuleJSONError {
	if p == nil || p.Info == nil || p.Type == nil || named == nil || load == nil || view == nil ||
		method == nil || birth == nil || birth.Op != token.AND || named.Obj().Pkg() != p.Type ||
		named.Obj().Exported() || load.Pkg() != p.Type || view.Pkg() != p.Type || method.Pkg() != p.Type {
		return nil
	}
	const nameMethod = "JSONParseError"
	ptr := types.NewPointer(named)
	ms := types.NewMethodSet(ptr)
	r, m := ms.Lookup(nil, nameMethod), ms.Lookup(nil, "Error")
	record, _ := named.Underlying().(*types.Struct)
	if ms.Len() != 2 || r == nil || m == nil || r.Obj() != view || m.Obj() != method ||
		len(r.Index()) != 1 || len(m.Index()) != 1 || record == nil || record.NumFields() != 3 || named.TypeArgs().Len() != 0 ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) ||
		!types.Identical(p.Info.TypeOf(birth), ptr) {
		return nil
	}
	q := &nativeCoreModuleJSONError{p: p, named: named, load: load, record: birth, view: view, method: method}
	for i, t := range []types.Type{types.Typ[types.String], types.Typ[types.String], types.Universe.Lookup("error").Type()} {
		f := record.Field(i)
		if f.Embedded() || f.Exported() || !types.Identical(f.Type(), t) {
			return nil
		}
		q.fields[i] = f
	}
	d := logicalDecl(p, load)
	g := logicalDecl(p, view)
	errMethod := logicalDecl(p, method)
	if d == nil || d.Body == nil || g == nil || g.Body == nil || len(g.Body.List) != 1 ||
		errMethod == nil || errMethod.Body == nil ||
		!q.returnedBy(d) {
		return nil
	}
	sig, _ := view.Type().(*types.Signature)
	ret, _ := g.Body.List[0].(*ast.ReturnStmt)
	if sig == nil || sig.Recv() == nil || sig.Params().Len() != 0 || sig.Results().Len() != 3 ||
		ret == nil || len(ret.Results) != 3 {
		return nil
	}
	for i, x := range ret.Results {
		if nativeVMEntryDirectField(p, x, sig.Recv()) != q.fields[i] {
			return nil
		}
	}
	lit, _ := ast.Unparen(birth.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 3 || lit.Type == nil {
		return nil
	}
	born, _ := ast.Unparen(lit.Type).(*ast.Ident)
	if born == nil || p.Info.Uses[born] != named.Obj() {
		return nil
	}
	refs := map[*ast.Ident]bool{born: true}
	for _, d := range []*ast.FuncDecl{g, errMethod} {
		if d.Recv == nil || len(d.Recv.List) != 1 {
			return nil
		}
		id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, named)
		if id == nil || refs[id] {
			return nil
		}
		refs[id] = true
	}
	for id, used := range p.Info.Uses {
		if used == named.Obj() && !refs[id] {
			return nil
		}
	}
	return q
}

func (q *nativeCoreModuleJSONError) returnedBy(d *ast.FuncDecl) bool {
	for n := range ast.Preorder(d.Body) {
		r, _ := n.(*ast.ReturnStmt)
		if r != nil && len(r.Results) == 2 && q.p.Info.Types[r.Results[0]].IsNil() &&
			ast.Unparen(r.Results[1]) == q.record {
			return true
		}
	}
	return false
}

type nativeCoreModuleJSONErrorReady struct {
	source *nativeCoreModuleJSONError
	c      *Compiler
	init   *closedPackageInitPlan
}

func (q *nativeCoreModuleJSONError) finish(c *Compiler, init *closedPackageInitPlan,
	ownsDecodeCause func(*Package, *types.Func, *ast.UnaryExpr, *types.Named) bool,
	ownsDisplay func(*Package, *types.Func, *types.Named) bool,
) *nativeCoreModuleJSONErrorReady {
	if q == nil || c == nil || init == nil || ownsDecodeCause == nil || ownsDisplay == nil ||
		!ownsDecodeCause(q.p, q.load, q.record, q.named) || !ownsDisplay(q.p, q.method, q.named) {
		return nil
	}
	return &nativeCoreModuleJSONErrorReady{q, c, init}
}

func (q *nativeCoreModuleJSONErrorReady) active(c *Compiler) bool {
	return q != nil && q.c == c && c.closedPackageInit == q.init && c.usesErrorValues()
}

func (q *nativeCoreModuleJSONErrorReady) ownsCause(p *Package, addr *ast.UnaryExpr, n *types.Named) bool {
	return q != nil && p == q.source.p && addr == q.source.record && n == q.source.named
}

const nativeCoreModuleJSONErrorConstructor = "crate::go_error::new_core_module_json"
const nativeCoreModuleJSONErrorVariant = "CoreModuleJSONRecord"

func (q *nativeCoreModuleJSONErrorReady) cause(addr *ast.UnaryExpr, path, contents, raw string) string {
	if q == nil || addr != q.source.record || path == "" || contents == "" || raw == "" {
		return ""
	}
	return nativeCoreModuleJSONErrorConstructor + "(" + path + ", " + contents + ", " + raw + ")"
}

func (q *nativeCoreModuleJSONErrorReady) rustConstructor(c *Compiler) string {
	e := Emitter{c: c, p: q.source.p}
	goType := e.object(q.source.named.Obj(), q.source.named.Obj().Name())
	var b strings.Builder
	b.WriteString("\npub(crate) fn new_core_module_json(f: Str, contents: Str, cause: GoError) -> GoError {\n")
	b.WriteString("    Some(Value::" + nativeCoreModuleJSONErrorVariant + "(crate::go_ptr::Ptr::new(" + goType + " {")
	for i, v := range []string{"f", "contents", "cause"} {
		b.WriteString(" " + name(q.source.fields[i].Name()) + ": " + v + ",")
	}
	b.WriteString(" })))\n}\n")
	return b.String()
}

// This is the actual sibling CLI Compile-error optional capability,
// not generic fat-interface dispatch. Feed the existing inner CLI
// jsonParseError wrapper and normal outer compileError return emitter.
type nativeCLIModuleJSONReroute struct {
	query  *nativeCLIQueryParseErrorReady
	input  *nativeCoreModuleJSONErrorReady
	json   *nativeCLIJSONRecordReady
	guard  *ast.IfStmt
	assert *ast.TypeAssertExpr
	view   *ast.CallExpr
	tuple  [3]*types.Var
	ret    *ast.ReturnStmt
}

func prepareNativeCLIModuleJSONReroute(query *nativeCLIQueryParseErrorReady, input *nativeCoreModuleJSONErrorReady,
	json *nativeCLIJSONRecordReady, run *types.Func, outer *types.Named,
) *nativeCLIModuleJSONReroute {
	if query == nil || query.source == nil || input == nil || json == nil || json.source == nil ||
		input.c != query.c || json.c != query.c || input.init != query.init || json.init != query.init ||
		run == nil || outer == nil || query.source.p != json.source.p || input.source.p == query.source.p {
		return nil
	}
	p := query.source.p
	d := logicalDecl(p, run)
	if d == nil || d.Body == nil || outer.Obj().Pkg() != p.Type {
		return nil
	}
	par := parentNodes(d.Body)
	body, _ := closedCallableParent(par, query.source.fromMod.guard).(*ast.BlockStmt)
	if body == nil || len(body.List) != 3 || body.List[0] != query.source.fromMod.guard {
		return nil
	}
	g, _ := body.List[1].(*ast.IfStmt)
	if g == nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 2 {
		return nil
	}
	a := nativeVMF64Assignment(g.Init, token.DEFINE, 2, 1)
	t := nativeVMF64Assignment(g.Body.List[0], token.DEFINE, 3, 1)
	ret, _ := g.Body.List[1].(*ast.ReturnStmt)
	if a == nil || t == nil || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	assert, _ := ast.Unparen(a.Rhs[0]).(*ast.TypeAssertExpr)
	local := ordinaryKeysDefined(p.Info, a.Lhs[0])
	ok := ordinaryKeysDefined(p.Info, a.Lhs[1])
	actual := ordinaryIteratorVariable(p.Info, query.source.fromMod.assert.X)
	if assert == nil || assert.Type == nil || actual == nil || !nativeVMWireStackRef(p, assert.X, actual) ||
		local == nil || ok == nil || !nativeVMWireStackRef(p, g.Cond, ok) {
		return nil
	}
	ti := p.Info.TypeOf(assert.Type)
	if ti == nil {
		return nil
	}
	iface, _ := ti.Underlying().(*types.Interface)
	if iface == nil || !iface.IsMethodSet() || iface.NumMethods() != 1 || iface.NumEmbeddeds() != 0 ||
		iface.Method(0).Name() != input.source.view.Name() ||
		!types.Identical(iface.Method(0).Type(), input.source.view.Type()) {
		return nil
	}
	call, _ := ast.Unparen(t.Rhs[0]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil || !nativeVMWireStackRef(p, s.X, local) {
		return nil
	}
	f := p.Info.Selections[s]
	if f == nil || f.Kind() != types.MethodVal || f.Obj() != iface.Method(0) {
		return nil
	}
	wrap, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if wrap == nil || wrap.Op != token.AND || !types.Identical(p.Info.TypeOf(wrap), types.NewPointer(outer)) {
		return nil
	}
	wrapped, _ := ast.Unparen(wrap.X).(*ast.CompositeLit)
	if wrapped == nil || len(wrapped.Elts) != 1 || ast.Unparen(wrapped.Elts[0]) != json.source.wrap {
		return nil
	}
	lit, _ := ast.Unparen(json.source.wrap.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 4 || !nativeVMEntryInt(p, lit.Elts[2], 0) {
		return nil
	}
	var tuple [3]*types.Var
	for i, j := range []int{0, 1, 3} {
		tuple[i] = ordinaryIteratorVariable(p.Info, t.Lhs[i])
		if tuple[i] == nil || !nativeVMWireStackRef(p, lit.Elts[j], tuple[i]) ||
			!types.Identical(tuple[i].Type(), input.source.fields[i].Type()) {
			return nil
		}
	}
	return &nativeCLIModuleJSONReroute{query, input, json, g, assert, call, tuple, ret}
}

func (q *nativeCLIModuleJSONReroute) stmt(e Emitter, stmt ast.Stmt, ret types.Type) string {
	if q == nil || !q.query.active(e.c) || !q.input.active(e.c) || !q.json.active(e.c) ||
		e.p != q.query.source.p || e.test || e.genericName != "" || stmt != q.guard {
		return ""
	}
	v, f := q.tuple, q.input.source.fields
	for _, x := range v {
		if e.slots[x] {
			return ""
		}
	}
	raw := e.eval(q.assert.X, types.Universe.Lookup("error").Type())
	return "if let Some(crate::go_error::Value::" + nativeCoreModuleJSONErrorVariant +
		"(_g_mod)) = " + raw + " { let (" + e.object(v[0], v[0].Name()) + ", " +
		e.object(v[1], v[1].Name()) + ", " + e.object(v[2], v[2].Name()) +
		") = _g_mod.with(|p| (p." + name(f[0].Name()) + ".clone(), p." +
		name(f[1].Name()) + ".clone(), p." + name(f[2].Name()) + ".clone())); " +
		e.stmt(q.ret, ret) + " }\n"
}
