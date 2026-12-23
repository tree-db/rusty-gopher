package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Tracks the two real arguments into the native VM entry, not arbitrary VM
// output. In the original both the data value and each existing argument
// member are normalized; argument header/backing and any collection aliases
// within either argument remain live.
type ordinaryNormalizedIngress struct {
	p       *Package
	q       *ordinaryNumericNormalizer
	method  *types.Func
	start   *ast.CallExpr
	value   *ast.CallExpr
	args    *ast.RangeStmt
	factory *ast.CallExpr
}

func ordinaryNormalizeMethod(p *Package, method *types.Func) *ast.FuncDecl {
	if method == nil || method.Pkg() != p.Type {
		return nil
	}
	for _, f := range p.Files {
		for _, node := range f.Decls {
			if d, _ := node.(*ast.FuncDecl); d != nil && d.Recv != nil && d.Body != nil && p.Info.Defs[d.Name] == method {
				return d
			}
		}
	}
	return nil
}

// Match one exact selected method binding. Rust must still lower the original
// method with its already-admitted Context, data, and iterator providers.
func ordinaryNormalizeBoundCall(p *Package, expr ast.Expr) (*ast.CallExpr, *ast.SelectorExpr, *types.Func) {
	c, _ := ast.Unparen(expr).(*ast.CallExpr)
	if c == nil {
		return nil, nil, nil
	}
	sel, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil, nil, nil
	}
	b := p.Info.Selections[sel]
	if b == nil || b.Kind() != types.MethodVal || len(b.Index()) != 1 {
		return nil, nil, nil
	}
	fn, _ := b.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil, nil, nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), b.Recv()) {
		return nil, nil, nil
	}
	return c, sel, fn
}

// Prove bindings for an actual caller supplied by the closed app graph.
// The factory and dispatch object come from the existing VM owner proof,
// not the spelling of the receiver or a selected jq query.
func prepareOrdinaryNormalizedIngress(p *Package, q *ordinaryNumericNormalizer,
	method, factory, dispatch *types.Func) *ordinaryNormalizedIngress {
	if p == nil || p.Info == nil || q == nil || q.p != p || !q.keepsHeader ||
		factory == nil || factory.Pkg() != p.Type || dispatch == nil || dispatch.Pkg() != p.Type {
		return nil
	}
	d := ordinaryNormalizeMethod(p, method)
	if d == nil || len(d.Body.List) != 3 {
		return nil
	}
	sig := method.Type().(*types.Signature)
	if sig.Recv() == nil || !sig.Variadic() || sig.Params().Len() != 3 || sig.Results().Len() != 1 {
		return nil
	}
	ctx, value, values := sig.Params().At(0), sig.Params().At(1), sig.Params().At(2)
	if !exactRecursiveEmptyInterface(value.Type()) || ordinaryAnyCollectionTag(values.Type()) != "Array" {
		return nil
	}
	guard, _ := d.Body.List[0].(*ast.IfStmt)
	if !ordinaryNormalizeArityGuard(p, guard, values, sig.Recv()) {
		return nil
	}
	loop, _ := d.Body.List[1].(*ast.RangeStmt)
	if !ordinaryNormalizeRange(p, q.fn, values, loop) {
		return nil
	}
	r, _ := d.Body.List[2].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	c, callee, start := ordinaryNormalizeBoundCall(p, r.Results[0])
	if start != dispatch || c == nil || !c.Ellipsis.IsValid() || len(c.Args) != 3 ||
		!ordinaryNormalizeRef(p, c.Args[0], sig.Recv()) || !ordinaryNormalizeRef(p, c.Args[2], values) {
		return nil
	}
	seed, _ := ast.Unparen(c.Args[1]).(*ast.CallExpr)
	if seed == nil || seed.Ellipsis.IsValid() || len(seed.Args) != 1 ||
		!ordinaryNormalizeRef(p, seed.Fun, q.fn) || !ordinaryNormalizeRef(p, seed.Args[0], value) {
		return nil
	}
	newOwner, _ := ast.Unparen(callee.X).(*ast.CallExpr)
	if newOwner == nil || newOwner.Ellipsis.IsValid() || len(newOwner.Args) != 1 ||
		!ordinaryNormalizeRef(p, newOwner.Fun, factory) || !ordinaryNormalizeRef(p, newOwner.Args[0], ctx) {
		return nil
	}
	return &ordinaryNormalizedIngress{p: p, q: q, method: method, start: c, value: seed, args: loop, factory: newOwner}
}

// The public zero-context forwarding method is still physical Go source.
// Check exact source values and order; the caller independently owns the
// stock context.Background site and the concrete caller's retained iterator.
func (q *ordinaryNormalizedIngress) preparesForwarder(method *types.Func, contextPkg *types.Package) *ast.CallExpr {
	if q == nil || contextPkg == nil || contextPkg.Path() != "context" {
		return nil
	}
	d := ordinaryNormalizeMethod(q.p, method)
	if d == nil || len(d.Body.List) != 1 {
		return nil
	}
	sig := method.Type().(*types.Signature)
	if sig.Recv() == nil || !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) || ordinaryAnyCollectionTag(sig.Params().At(1).Type()) != "Array" {
		return nil
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	call, callee, m := ordinaryNormalizeBoundCall(q.p, r.Results[0])
	if call == nil || m != q.method || !call.Ellipsis.IsValid() || len(call.Args) != 3 ||
		!ordinaryNormalizeRef(q.p, callee.X, sig.Recv()) ||
		!ordinaryNormalizeRef(q.p, call.Args[1], sig.Params().At(0)) ||
		!ordinaryNormalizeRef(q.p, call.Args[2], sig.Params().At(1)) {
		return nil
	}
	back, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if back == nil || back.Ellipsis.IsValid() || len(back.Args) != 0 {
		return nil
	}
	s, _ := ast.Unparen(back.Fun).(*ast.SelectorExpr)
	if s == nil || q.p.Info.Selections[s] != nil {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	qual, _ := q.p.Info.Uses[id].(*types.PkgName)
	f, _ := q.p.Info.Uses[s.Sel].(*types.Func)
	if qual == nil || qual.Imported() != contextPkg || f == nil || f != contextPkg.Scope().Lookup("Background") {
		return nil
	}
	return call
}

func ordinaryNormalizeArityGuard(p *Package, first *ast.IfStmt, values, receiver *types.Var) bool {
	n := 0
	for cur := first; cur != nil; {
		if cur.Init != nil || len(cur.Body.List) != 1 {
			return false
		}
		if _, ret := cur.Body.List[0].(*ast.ReturnStmt); !ret {
			return false
		}
		check, _ := ast.Unparen(cur.Cond).(*ast.BinaryExpr)
		if check == nil || (check.Op != token.GTR && check.Op != token.LSS) {
			return false
		}
		lengthArg := func(x ast.Expr) ast.Expr {
			c, _ := ast.Unparen(x).(*ast.CallExpr)
			if c == nil || c.Ellipsis.IsValid() || len(c.Args) != 1 ||
				!ordinaryNormalizeRef(p, c.Fun, types.Universe.Lookup("len")) {
				return nil
			}
			return c.Args[0]
		}
		left, right := lengthArg(check.X), lengthArg(check.Y)
		if left == nil || right == nil || !ordinaryNormalizeRef(p, left, values) {
			return false
		}
		field, _ := ast.Unparen(right).(*ast.SelectorExpr)
		if field == nil || !ordinaryNormalizeRef(p, field.X, receiver) {
			return false
		}
		sel := p.Info.Selections[field]
		if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
			return false
		}
		n++
		if cur.Else == nil {
			break
		}
		cur, _ = cur.Else.(*ast.IfStmt)
		if cur == nil {
			return false
		}
	}
	return n > 0
}

// A string-key read contributes either the exact existing child or nil
// for absent entry. It does not manufacture a copy, infer any binary
// operator output, or authorize the non-object error branches.
type ordinaryObjectProjection struct {
	fn        *types.Func
	host, key *types.Var
	read      *ast.IndexExpr
}

func prepareOrdinaryObjectProjection(p *Package, fn *types.Func, host, key *types.Var) *ordinaryObjectProjection {
	if p == nil || p.Info == nil || p.Type == nil || fn == nil || fn.Pkg() != p.Type || host == nil || key == nil || host == key {
		return nil
	}
	d := ordinaryNormalizeFunction(p, fn)
	if d == nil || len(d.Body.List) != 1 {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Results().Len() != 1 || !exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	foundHost, foundKey := false, false
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		foundHost, foundKey = foundHost || host == v, foundKey || key == v
	}
	if !foundHost || !foundKey || !exactRecursiveEmptyInterface(host.Type()) || !exactRecursiveEmptyInterface(key.Type()) {
		return nil
	}
	outer, _ := d.Body.List[0].(*ast.TypeSwitchStmt)
	if outer == nil || outer.Init != nil || !ordinaryNormalizeSwitchOn(p, outer, key) {
		return nil
	}
	for _, item := range outer.Body.List {
		cs := item.(*ast.CaseClause)
		k, _ := p.Info.Implicits[cs].(*types.Var)
		if len(cs.List) != 1 || k == nil || !types.Identical(k.Type(), types.Typ[types.String]) {
			continue
		}
		if len(cs.Body) != 1 || !p.Info.Types[cs.List[0]].IsType() || !types.Identical(p.Info.TypeOf(cs.List[0]), k.Type()) {
			return nil
		}
		inner, _ := cs.Body[0].(*ast.TypeSwitchStmt)
		if inner == nil || inner.Init != nil || !ordinaryNormalizeSwitchOn(p, inner, host) {
			return nil
		}
		for _, arm := range inner.Body.List {
			caseOf := arm.(*ast.CaseClause)
			v, _ := p.Info.Implicits[caseOf].(*types.Var)
			if len(caseOf.List) != 1 || v == nil || ordinaryAnyCollectionTag(v.Type()) != "Object" {
				continue
			}
			if len(caseOf.Body) != 1 || !p.Info.Types[caseOf.List[0]].IsType() ||
				!types.Identical(p.Info.TypeOf(caseOf.List[0]), v.Type()) {
				return nil
			}
			r, _ := caseOf.Body[0].(*ast.ReturnStmt)
			if r == nil || len(r.Results) != 1 {
				return nil
			}
			member, _ := ast.Unparen(r.Results[0]).(*ast.IndexExpr)
			if member == nil || !ordinaryNormalizeRef(p, member.X, v) || !ordinaryNormalizeRef(p, member.Index, k) {
				return nil
			}
			return &ordinaryObjectProjection{fn: fn, host: host, key: key, read: member}
		}
	}
	return nil
}
