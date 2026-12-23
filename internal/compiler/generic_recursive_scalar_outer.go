package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A second non-cyclic owner can retain a pointer to the proven first
// owner. It cannot turn that pointer into a copied header or a node
// edge. This is a separate provider layer, not a permission to activate
// List (or admit the second owner's complete call/test graph).
type recursiveScalarOuterLayout struct {
	named   *types.Named
	inner   *concreteRecursiveScalarOwnerLayout
	strong  map[*types.Var]bool
	symbol  string
}

func checkedRecursiveScalarOuterLayout(n *types.Named, inner *concreteRecursiveScalarOwnerLayout, symbol string) *recursiveScalarOuterLayout {
	if n == nil || inner == nil || inner.named == nil || symbol == "" || n.Origin() == inner.named.Origin() ||
		n.TypeArgs().Len() != 1 || !types.Identical(n.TypeArgs().At(0), types.Typ[types.Int]) ||
		inner.named.TypeArgs().Len() != 1 || inner.named.TypeArgs().At(0) != types.Typ[types.Int] {
		return nil
	}
	origin := n.Origin()
	obj := origin.Obj()
	if origin == n || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() || origin.TypeParams().Len() != 1 {
		return nil
	}
	formal := origin.TypeParams().At(0)
	before, typed := origin.Underlying().(*types.Struct)
	after, specialized := n.Underlying().(*types.Struct)
	if !typed || !specialized || !unconstrainedParam(formal) || before.NumFields() != after.NumFields() {
		return nil
	}
	plan := &recursiveScalarOuterLayout{named: n, inner: inner, strong: map[*types.Var]bool{}, symbol: symbol}
	for i := 0; i < before.NumFields(); i++ {
		from, to := before.Field(i), after.Field(i)
		if from.Embedded() || from.Name() == "_" || before.Tag(i) != "" || from.Origin() != to.Origin() {
			return nil
		}
		if ptr, ok := from.Type().(*types.Pointer); ok {
			target, _ := ptr.Elem().(*types.Named)
			resolved, _ := to.Type().(*types.Pointer)
			if target == nil || resolved == nil || target.Origin() != inner.named.Origin() ||
				target.TypeArgs().Len() != 1 || !types.Identical(target.TypeArgs().At(0), formal) ||
				!types.Identical(resolved.Elem(), inner.named) {
				return nil
			}
			plan.strong[to] = true
		} else if from.Type() != types.Typ[types.Int] || to.Type() != types.Typ[types.Int] {
			return nil
		}
	}
	if len(plan.strong) == 0 {
		return nil
	}
	return plan
}

func (q *recursiveScalarOuterLayout) field(s *types.Selection, recv types.Type, formal *types.TypeParam) *types.Var {
	if q == nil || s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 ||
		!types.Identical(s.Recv(), recv) {
		return nil
	}
	ptr, _ := recv.(*types.Pointer)
	if ptr == nil || !recursiveScalarTemplateNamed(ptr.Elem(), q.named.Origin(), formal) {
		return nil
	}
	st := q.named.Underlying().(*types.Struct)
	i := s.Index()[0]
	f, ok := s.Obj().(*types.Var)
	if !ok || i < 0 || i >= st.NumFields() || f.Origin() != st.Field(i).Origin() {
		return nil
	}
	return st.Field(i)
}

// A nil formal requests the exact originating record, whose scalar formal
// is checked on the receiver/function signature by the caller.
func recursiveScalarTemplateNamed(t types.Type, origin *types.Named, formal *types.TypeParam) bool {
	n, ok := t.(*types.Named)
	return ok && n.Origin() == origin && n.TypeArgs().Len() == 1 &&
		(formal == nil || types.Identical(n.TypeArgs().At(0), formal))
}

func recursiveScalarOuterPtr(s string) string { return "crate::go_ptr::Ptr<" + s + ">" }

func (q *recursiveScalarOuterLayout) rustDecl(innerRust string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "#[derive(Debug, Default)]\npub struct %s {\n", q.symbol)
	st := q.named.Underlying().(*types.Struct)
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		typ, vis := "i64", "pub(crate)"
		if q.strong[f] {
			typ = recursiveScalarOuterPtr(innerRust)
		}
		if f.Exported() {
			vis = "pub"
		}
		fmt.Fprintf(&out, "%s %s: %s,\n", vis, name(f.Name()), typ)
	}
	out.WriteString("}\n")
	return out.String()
}

// Authority is an actual independently prepared local producer body. The
// calling scope will install references to the exact provider's Rust module.
type recursiveScalarFactoryBinding struct {
	pkg       *Package
	origin    *types.Func
	concrete  *types.Named
	qualified string
}

func preparedRecursiveScalarFactory(p *Package, family *recursiveScalarBodyFamily, decl *ast.FuncDecl, symbol, qualified string) *recursiveScalarFactoryBinding {
	if family == nil || p == nil || decl == nil || qualified == "" {
		return nil
	}
	body, at := family.lowerConstructor(p, decl, symbol)
	origin, _ := p.Info.Defs[decl.Name].(*types.Func)
	if at != nil || body == "" || origin == nil {
		return nil
	}
	ptr, _ := origin.Type().(*types.Signature).Results().At(0).Type().(*types.Pointer)
	if ptr == nil || !recursiveScalarTemplateNamed(ptr.Elem(), family.owner.named.Origin(), nil) {
		return nil
	}
	return &recursiveScalarFactoryBinding{pkg: p, origin: origin, concrete: family.owner.named, qualified: qualified}
}

func (q *recursiveScalarOuterLayout) factoryCall(p *Package, x ast.Expr, formal *types.TypeParam, provider *recursiveScalarFactoryBinding) bool {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || len(c.Args) != 0 || c.Ellipsis.IsValid() ||
		provider == nil || provider.pkg == nil || provider.origin == nil ||
		!types.Identical(provider.concrete, q.inner.named) {
		return false
	}
	idx, _ := ast.Unparen(c.Fun).(*ast.IndexExpr)
	if idx == nil {
		return false
	}
	sel, _ := ast.Unparen(idx.X).(*ast.SelectorExpr)
	if sel == nil {
		return false
	}
	localName, _ := ast.Unparen(sel.X).(*ast.Ident)
	pkg, _ := p.Info.Uses[localName].(*types.PkgName)
	f, _ := p.Info.Uses[sel.Sel].(*types.Func)
	inst, ok := p.Info.Instances[sel.Sel]
	if pkg == nil || pkg.Imported() != provider.pkg.Type || f != provider.origin || !ok ||
		inst.TypeArgs.Len() != 1 || !types.Identical(inst.TypeArgs.At(0), formal) {
		return false
	}
	ptr, _ := p.Info.TypeOf(c).(*types.Pointer)
	return ptr != nil && recursiveScalarTemplateNamed(ptr.Elem(), q.inner.named.Origin(), formal)
}

// Lower the original zero-arg generic addressed owner constructor. This
// emits only the exact checked strong field from its bound constructor,
// rejecting any hidden later operand, init or generated nil substitute.
func (q *recursiveScalarOuterLayout) rustConstructor(p *Package, d *ast.FuncDecl, sym string, provider *recursiveScalarFactoryBinding) string {
	if q == nil || p == nil || p.Info == nil || d == nil || d.Body == nil || sym == "" ||
		d.Recv != nil || len(d.Body.List) != 1 || q.named.Obj().Pkg() != p.Type {
		return ""
	}
	origin, _ := p.Info.Defs[d.Name].(*types.Func)
	if origin == nil || origin.Parent() != p.Type.Scope() {
		return ""
	}
	sig := origin.Type().(*types.Signature)
	if sig.TypeParams().Len() != 1 || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" {
		return ""
	}
	formal := sig.TypeParams().At(0)
	ptr, _ := sig.Results().At(0).Type().(*types.Pointer)
	if ptr == nil || !unconstrainedParam(formal) || !recursiveScalarTemplateNamed(ptr.Elem(), q.named.Origin(), formal) {
		return ""
	}
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return ""
	}
	addr, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if addr == nil || addr.Op != token.AND {
		return ""
	}
	lit, _ := ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit == nil || len(lit.Elts) != 1 || !types.Identical(p.Info.TypeOf(lit), ptr.Elem()) {
		return ""
	}
	field, _ := lit.Elts[0].(*ast.KeyValueExpr)
	if field == nil || !q.factoryCall(p, field.Value, formal, provider) {
		return ""
	}
	key, _ := listIdent(p.Info, field.Key).(*types.Var)
	if key == nil || len(q.strong) != 1 {
		return ""
	}
	for f := range q.strong {
		if f.Origin() == key.Origin() {
			carrier := recursiveScalarOuterPtr(q.symbol)
			return fmt.Sprintf("pub fn %s() -> %s {\n<%s>::new(%s { %s: %s(), ..Default::default() })\n}\n",
				sym, carrier, carrier, q.symbol, name(f.Name()), provider.qualified)
		}
	}
	return ""
}

// A prepared target is tied to one exact provider and its real method body,
// not merely a compatible one-argument Go function.
type recursiveOuterDirectMethod struct {
	origin       *types.Func
	concrete     *types.Named
	receiverRust string
}

func preparedRecursiveOuterDirectMethod(p *Package, family *recursiveScalarBodyFamily, ctor *ast.FuncDecl,
	ctorSymbol string, target *types.Func, receiverRust string) *recursiveOuterDirectMethod {
	if family == nil || p == nil || target == nil || receiverRust == "" {
		return nil
	}
	rendered, at := family.prepareRecursiveScalarBodies(p, ctor, ctorSymbol)
	if at != nil || rendered == nil {
		return nil
	}
	for decl := range rendered {
		f, _ := p.Info.Defs[decl.Name].(*types.Func)
		if decl.Recv == nil || f == nil || f.Origin() != target.Origin() {
			continue
		}
		entry := bindRecursiveScalarMethod(family.owner.named, f, []*types.Named{family.node.runtime.named, family.owner.named})
		if entry == nil {
			return nil
		}
		sig := entry.resolved.Type().(*types.Signature)
		if sig.Params().Len() == 1 && sig.Params().At(0).Type() == types.Typ[types.Int] && sig.Results().Len() == 0 {
			return &recursiveOuterDirectMethod{f.Origin(), family.owner.named, receiverRust}
		}
	}
	return nil
}

func (q *recursiveScalarOuterLayout) originalMethod(p *Package, d *ast.FuncDecl) (*types.Func, *types.Signature, *types.TypeParam) {
	if q == nil || p == nil || d == nil || d.Recv == nil || d.Body == nil || q.named.Obj().Pkg() != p.Type {
		return nil, nil, nil
	}
	fn, _ := p.Info.Defs[d.Name].(*types.Func)
	if fn == nil {
		return nil, nil, nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Recv() == nil || sig.RecvTypeParams().Len() != 1 || sig.Variadic() || sig.Recv().Name() == "_" || sig.Recv().Name() == "" {
		return nil, nil, nil
	}
	rec, _ := sig.Recv().Type().(*types.Pointer)
	formal := sig.RecvTypeParams().At(0)
	if rec == nil || !recursiveScalarTemplateNamed(rec.Elem(), q.named.Origin(), formal) {
		return nil, nil, nil
	}
	return fn, sig, formal
}

// Return the single direct original integer field. The caller keeps its
// actual pointer handle; instead of copying a Queue or List we borrow only
// until the scalar observation has completed.
func (q *recursiveScalarOuterLayout) rustCounterGetter(p *Package, d *ast.FuncDecl) string {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || s.Results().At(0).Type() != types.Typ[types.Int] ||
		len(d.Body.List) != 1 {
		return ""
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return ""
	}
	sel, _ := ast.Unparen(r.Results[0]).(*ast.SelectorExpr)
	if sel == nil || listIdent(p.Info, sel.X) != s.Recv() {
		return ""
	}
	slot := q.field(p.Info.Selections[sel], s.Recv().Type(), tp)
	if slot == nil || slot.Type() != types.Typ[types.Int] {
		return ""
	}
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s) -> i64 { _g_owner.with(|v| v.%s) } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), name(slot.Name()))
}

func (q *recursiveScalarOuterLayout) rustForwardThenCount(p *Package, d *ast.FuncDecl, target *recursiveOuterDirectMethod) string {
	f, s, tp := q.originalMethod(p, d)
	if f == nil || target == nil || !types.Identical(target.concrete, q.inner.named) ||
		s.Params().Len() != 1 || !types.Identical(s.Params().At(0).Type(), tp) ||
		s.Results().Len() != 0 || len(d.Body.List) != 2 {
		return ""
	}
	stmt, _ := d.Body.List[0].(*ast.ExprStmt)
	change, _ := d.Body.List[1].(*ast.IncDecStmt)
	if stmt == nil || change == nil || (change.Tok != token.INC && change.Tok != token.DEC) {
		return ""
	}
	c, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	bump, _ := ast.Unparen(change.X).(*ast.SelectorExpr)
	if c == nil || bump == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 ||
		listIdent(p.Info, c.Args[0]) != s.Params().At(0) || listIdent(p.Info, bump.X) != s.Recv() {
		return ""
	}
	sel, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return ""
	}
	method := p.Info.Selections[sel]
	if method == nil || method.Kind() != types.MethodVal || len(method.Index()) != 1 {
		return ""
	}
	received, _ := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if received == nil || listIdent(p.Info, received.X) != s.Recv() {
		return ""
	}
	inner := q.field(p.Info.Selections[received], s.Recv().Type(), tp)
	count := q.field(p.Info.Selections[bump], s.Recv().Type(), tp)
	selected, _ := method.Obj().(*types.Func)
	ptr, _ := method.Recv().(*types.Pointer)
	if selected == nil || selected.Origin() != target.origin || inner == nil || !q.strong[inner] ||
		count == nil || count.Type() != types.Typ[types.Int] ||
		ptr == nil || !recursiveScalarTemplateNamed(ptr.Elem(), q.inner.named.Origin(), tp) {
		return ""
	}
	op := "wrapping_add"
	if change.Tok == token.DEC {
		op = "wrapping_sub"
	}
	// Release the outer borrow before the forwarded call. If that call
	// does not return, the original later integer store also does not run.
	field := name(count.Name())
	return fmt.Sprintf("impl %s { pub fn %s(_g_owner: %s, _g_value: i64) { let _g_inner = _g_owner.with(|v| v.%s.clone()); %s::%s(_g_inner, _g_value); _g_owner.with_mut(|v| v.%s = v.%s.%s(1)); } }\n",
		q.symbol, name(f.Name()), recursiveScalarOuterPtr(q.symbol), name(inner.Name()), target.receiverRust, name(selected.Name()), field, field, op)
}
