package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// Immutable nominal records used by the real index operator. The
// identical Preview helper is observed lazily; the retained value and
// nominal identity are not replaced by a preformatted error string.
type nativeVMIndexErrorKind struct {
	id     int
	named  *types.Named
	field  *types.Var
	method *types.Func
	prefix string
}

type nativeVMIndexErrorSite struct {
	kind    *nativeVMIndexErrorKind
	payload ast.Expr
	want    types.Type
	wrap    *ast.CompositeLit
}

type nativeVMIndexErrorSource struct {
	index   *nativeVMIndexResult
	preview *types.Func
	call    *ast.CallExpr
	kinds   []*nativeVMIndexErrorKind
	sites   map[*ast.UnaryExpr]nativeVMIndexErrorSite
}

func prepareNativeVMIndexErrorSource(index *nativeVMIndexResult, direct, preview, render *types.Func) *nativeVMIndexErrorSource {
	if index == nil || index.words == nil || index.words.pkg == nil || direct == nil || preview == nil || render == nil {
		return nil
	}
	p := index.words.pkg
	if p.Info == nil || p.Type == nil || direct.Pkg() != p.Type || preview.Pkg() != p.Type || render.Pkg() != p.Type ||
		direct.Parent() != p.Type.Scope() || preview.Parent() != p.Type.Scope() {
		return nil
	}
	fun, _ := ast.Unparen(index.index.Fun).(*ast.Ident)
	ps := preview.Type().(*types.Signature)
	d := logicalDecl(p, direct)
	if fun == nil || p.Info.Uses[fun] != direct || d == nil || d.Body == nil || ps.Recv() != nil ||
		ps.Variadic() || ps.Params().Len() != 1 || !exactRecursiveEmptyInterface(ps.Params().At(0).Type()) ||
		ps.Results().Len() != 1 || !types.Identical(ps.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	previewCall := nativeVMIndexOriginalPreviewCall(p, preview, render, ps.Params().At(0))
	if previewCall == nil {
		return nil
	}
	q := &nativeVMIndexErrorSource{index: index, preview: preview, call: previewCall, sites: make(map[*ast.UnaryExpr]nativeVMIndexErrorSite)}
	notes := map[*types.Named]*nativeVMIndexErrorKind{}
	canonical := map[*ast.Ident]bool{}
	original := 0
	for node := range ast.Preorder(d.Body) {
		ret, _ := node.(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 1 {
			continue
		}
		addr, _, _, nominal := nativeVMIndexErrorLiteral(p, ret.Results[0])
		if addr == nil {
			continue
		}
		if kind := notes[nominal]; kind == nil {
			newKind, recv := describeNativeVMIndexError(p, nominal, preview)
			if newKind == nil || recv == nil {
				return nil
			}
			newKind.id = len(q.kinds)
			q.kinds = append(q.kinds, newKind)
			notes[nominal], canonical[recv] = newKind, true
		}
		original++
	}
	if len(q.kinds) != 6 || original != 8 {
		return nil
	}
	wantTypes := make(map[*types.TypeName]*nativeVMIndexErrorKind, len(q.kinds))
	for _, kind := range q.kinds {
		wantTypes[kind.named.Obj()] = kind
	}

	for _, file := range p.Files {
		parents := parentNodes(file)
		for node := range ast.Preorder(file) {
			id, _ := node.(*ast.Ident)
			if id == nil || canonical[id] {
				continue
			}
			name, _ := p.Info.Uses[id].(*types.TypeName)
			kind := wantTypes[name]
			if kind == nil {
				continue
			}
			lit, _ := closedCallableParent(parents, id).(*ast.CompositeLit)
			if lit == nil || ast.Unparen(lit.Type) != id {
				return nil // additional pointer origin, assertion, or alias
			}
			addr, _ := closedCallableParent(parents, lit).(*ast.UnaryExpr)
			verified, value, picked, reported := nativeVMIndexErrorLiteral(p, addr)
			if verified != addr || picked != id || reported != kind.named || q.sites[addr].kind != nil {
				return nil
			}
			want := nativeVMIndexErrorDestination(p, parents, addr)
			var wrap *ast.CompositeLit
			if want == nil {
				wrap, _ = closedCallableParent(parents, addr).(*ast.CompositeLit)
				want = nativeVMIndexErrorWrapField(p, wrap, addr)
			}
			if want == nil || !goError(want) && !exactRecursiveEmptyInterface(want) {
				return nil // this lowering does not export a concrete pointer ABI
			}
			q.sites[addr] = nativeVMIndexErrorSite{kind, value, want, wrap}
		}
	}
	count := 0
	for n := range ast.Preorder(index.arrayGuard.Body) {
		addr, _ := n.(*ast.UnaryExpr)
		if q.sites[addr].kind != nil && goError(q.sites[addr].want) {
			count++
		}
	}
	if count != 1 {
		return nil // the real expected-array assignment must not be lost
	}
	return q
}

func nativeVMIndexOriginalPreviewCall(p *Package, observer, render *types.Func, datum *types.Var) *ast.CallExpr {
	d := logicalDecl(p, observer)
	if d == nil || d.Body == nil {
		return nil
	}
	var found *ast.CallExpr
	for n := range ast.Preorder(d.Body) {
		call, _ := n.(*ast.CallExpr)
		if call == nil {
			continue
		}
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if id == nil || p.Info.Uses[id] != render {
			continue
		}
		if found != nil || call.Ellipsis.IsValid() || len(call.Args) != 1 || !nativeVMWireStackRef(p, call.Args[0], datum) {
			return nil
		}
		found = call
	}
	return found
}

func nativeVMIndexErrorWrapField(p *Package, literal *ast.CompositeLit, source *ast.UnaryExpr) types.Type {
	if literal == nil {
		return nil
	}
	n, _ := p.Info.TypeOf(literal).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Exported() {
		return nil
	}
	r, _ := n.Underlying().(*types.Struct)
	if r == nil || len(literal.Elts) != r.NumFields() {
		return nil
	}
	for i, member := range literal.Elts {
		if ast.Unparen(member) == source && goError(r.Field(i).Type()) {
			return r.Field(i).Type()
		}
	}
	return nil
}

func nativeVMIndexErrorLiteral(p *Package, expr ast.Expr) (*ast.UnaryExpr, ast.Expr, *ast.Ident, *types.Named) {
	a, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	if a == nil || a.Op != token.AND {
		return nil, nil, nil, nil
	}
	l, _ := ast.Unparen(a.X).(*ast.CompositeLit)
	if l == nil || l.Type == nil || len(l.Elts) != 1 {
		return nil, nil, nil, nil
	}
	id, _ := ast.Unparen(l.Type).(*ast.Ident)
	n, _ := p.Info.TypeOf(l).(*types.Named)
	if id == nil || n == nil || p.Info.Uses[id] != n.Obj() ||
		!types.Identical(p.Info.TypeOf(a), types.NewPointer(n)) {
		return nil, nil, nil, nil
	}
	return a, l.Elts[0], id, n
}

func describeNativeVMIndexError(p *Package, typ *types.Named, preview *types.Func) (*nativeVMIndexErrorKind, *ast.Ident) {
	if typ == nil || typ.Obj().Pkg() != p.Type || typ.Obj().Exported() || typ.TypeArgs().Len() != 0 {
		return nil, nil
	}
	st, _ := typ.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 1 || st.Field(0).Embedded() ||
		!exactRecursiveEmptyInterface(st.Field(0).Type()) {
		return nil, nil
	}
	ptr := types.NewPointer(typ)
	set := types.NewMethodSet(ptr)
	observe := set.Lookup(nil, "Error")
	if set.Len() != 1 || observe == nil || len(observe.Index()) != 1 ||
		!types.Implements(ptr, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return nil, nil
	}
	f, _ := observe.Obj().(*types.Func)
	if f == nil {
		return nil, nil
	}
	d := logicalDecl(p, f)
	if d == nil || d.Body == nil || len(d.Body.List) != 1 ||
		d.Recv == nil || len(d.Recv.List) != 1 {
		return nil, nil
	}
	id := nativeVMBreakPointerSyntax(p, d.Recv.List[0].Type, typ)
	sum, _ := nativeVMWireStackReturn(d.Body.List[0]).(*ast.BinaryExpr)
	if id == nil || sum == nil || sum.Op != token.ADD {
		return nil, nil
	}
	text := p.Info.Types[sum.X].Value
	call, _ := ast.Unparen(sum.Y).(*ast.CallExpr)
	if text == nil || text.Kind() != constant.String || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != 1 || nativeVMEntryDirectField(p, call.Args[0], f.Type().(*types.Signature).Recv()) != st.Field(0) {
		return nil, nil
	}
	callee, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if callee == nil || p.Info.Uses[callee] != preview {
		return nil, nil
	}
	return &nativeVMIndexErrorKind{named: typ, field: st.Field(0), method: f, prefix: constant.StringVal(text)}, id
}

func nativeVMIndexErrorDestination(p *Package, parent map[ast.Node]ast.Node, source *ast.UnaryExpr) types.Type {
	switch stmt := closedCallableParent(parent, source).(type) {
	case *ast.AssignStmt:
		if stmt.Tok != token.ASSIGN || len(stmt.Lhs) != len(stmt.Rhs) {
			return nil
		}
		for i, expr := range stmt.Rhs {
			if ast.Unparen(expr) == source {
				return p.Info.TypeOf(stmt.Lhs[i])
			}
		}
	case *ast.ReturnStmt:
		var sig *types.Signature
		for n := parent[stmt]; n != nil && sig == nil; n = parent[n] {
			switch x := n.(type) {
			case *ast.FuncDecl:
				fn, _ := p.Info.Defs[x.Name].(*types.Func)
				if fn == nil {
					return nil
				}
				sig = fn.Type().(*types.Signature)
			case *ast.FuncLit:
				sig, _ = p.Info.TypeOf(x).(*types.Signature)
				if sig == nil {
					return nil
				}
			}
		}
		if sig == nil || sig.Results().Len() != len(stmt.Results) {
			return nil
		}
		for i, expr := range stmt.Results {
			if ast.Unparen(expr) == source {
				return sig.Results().At(i).Type()
			}
		}
	}
	return nil
}

type nativeVMIndexErrorRuntime struct {
	source *nativeVMIndexErrorSource
	render *nativeVMIndexRender
}

// The same actual typeErrorPreview -> Preview invocation must be emitted
// by the closed rendering owner. Any nested wrap uses the same actual
// checked outer record/cause path, not an eager str-to-error adapter.
func (q *nativeVMIndexErrorSource) finish(index *nativeVMIndexRender,
	ownsPreview func(*Package, *types.Func, *ast.CallExpr) bool,
	ownsWrapCause func(*Package, *ast.CompositeLit, *ast.UnaryExpr) bool,
) *nativeVMIndexErrorRuntime {
	if q == nil || index == nil || index.index != q.index ||
		ownsPreview == nil || !ownsPreview(q.index.words.pkg, q.preview, q.call) {
		return nil
	}
	for site, origin := range q.sites {
		if origin.wrap != nil && (ownsWrapCause == nil || !ownsWrapCause(q.index.words.pkg, origin.wrap, site)) {
			return nil
		}
	}
	return &nativeVMIndexErrorRuntime{q, index}
}

func (q *nativeVMIndexErrorRuntime) box(e Emitter, expr ast.Expr, want types.Type) string {
	if q == nil || !q.render.active(e) || !e.c.usesErrorValues() {
		return ""
	}
	n, _ := ast.Unparen(expr).(*ast.UnaryExpr)
	site := q.source.sites[n]
	if site.kind == nil || want == nil || !types.Identical(want, site.want) {
		return ""
	}
	code := "crate::go_error::new_vm_index_error(" + strconv.Itoa(site.kind.id) +
		", " + e.eval(site.payload, site.kind.field.Type()) + ")"
	if goError(want) {
		return "Some(" + code + ")"
	}
	e.c.usesOrdinaryIteratorErrors = true
	return ordinaryAnyRustType + "::Error(" + code + ")"
}

func (q *nativeVMIndexErrorRuntime) taggedRuntime(e Emitter, base string) (string, bool) {
	if q == nil {
		return base, true
	}
	if !q.render.active(e) || !e.c.usesErrorValues() {
		return "", false
	}
	const variant = "pub enum Value {\n"
	const display = "pub fn text(&self) -> Str {\n        match self {\n"
	const intRow = "pub fn int_payload(&self) -> Option<(&'static str, i64)> {\n        match self {\n"
	const same = "pub fn same(&self, other: &Self) -> bool {\n        match (self, other) {\n"
	for _, anchor := range []string{variant, display, intRow, same} {
		if strings.Count(base, anchor) != 1 {
			return "", false
		}
	}
	expanded := strings.NewReplacer(
		variant, variant+"    VMIndexError(Rc<VMIndexRecord>),\n",
		display, display+"            Self::VMIndexError(v) => vm_index_text(v),\n",
		intRow, intRow+"            Self::VMIndexError(_) => None,\n",
		same, same+"            (Self::VMIndexError(l), Self::VMIndexError(r)) => Rc::ptr_eq(l, r),\n",
	).Replace(base)
	var prefixes strings.Builder
	for _, kind := range q.source.kinds {
		prefixes.WriteString(strconv.Itoa(kind.id))
		prefixes.WriteString(" => ")
		prefixes.WriteString(rustByteLiteral(kind.prefix))
		prefixes.WriteString(",\n")
	}
	rust := strings.NewReplacer(
		"@prefixes@", prefixes.String(),
		"@preview@", e.object(q.source.preview, q.source.preview.Name()),
	).Replace(nativeVMIndexErrorRust)
	return expanded + rust, true
}

const nativeVMIndexErrorRust = `
use crate::go_closed_any::ScalarAny as VMIndexScalar;

#[derive(Clone, Debug)]
pub struct VMIndexRecord {
    tag: u8,
    payload: VMIndexScalar,
}

pub(crate) fn new_vm_index_error(tag: u8, payload: VMIndexScalar) -> Value {
    Value::VMIndexError(Rc::new(VMIndexRecord { tag, payload }))
}

fn vm_index_text(r: &VMIndexRecord) -> Str {
    let prefix: &[u8] = match r.tag {
        @prefixes@
        _ => unreachable!("unknown native Go index error tag"),
    };
    let preview = @preview@(r.payload.clone());
    Str::new(&[prefix, preview.bytes()].concat())
}
`
