package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const ordinaryOwnedPullRustType = "crate::go_owned_pull::Pull"

type ordinaryOwnedPullSite struct {
	pkg  *Package
	expr ast.Expr
	want types.Type
}

type ordinaryOwnedPullOwner struct {
	pkg    *Package
	method *ast.FuncDecl
}

type ordinaryOwnedPullBinding struct {
	want   types.Type
	source types.Type
	method *types.Func
}

type ordinaryOwnedPullProtocol struct {
	iface *types.Named
	next  *types.Func
	pkgs  map[*Package]bool
	sites map[ast.Expr]ordinaryOwnedPullBinding
	calls map[*ast.CallExpr]bool
	cases map[*ast.CaseClause]bool
}

func ordinaryOwnedPullResult(sig *types.Signature) bool {
	return sig != nil && sig.TypeParams().Len() == 0 && !sig.Variadic() &&
		sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		exactRecursiveEmptyInterface(sig.Results().At(0).Type()) &&
		types.Identical(sig.Results().At(1).Type(), types.Typ[types.Bool])
}

func ordinaryOwnedPullMethod(t *types.Named) *types.Func {
	if t == nil || t.Obj().Pkg() == nil || t.Obj().Pkg().Scope().Lookup(t.Obj().Name()) != t.Obj() ||
		t.TypeParams().Len() != 0 {
		return nil
	}
	i, _ := t.Underlying().(*types.Interface)
	if i == nil || i.NumEmbeddeds() != 0 || i.NumMethods() != 1 || !i.IsMethodSet() {
		return nil
	}
	fn := i.Method(0)
	sig, _ := fn.Type().(*types.Signature)
	if !ordinaryOwnedPullResult(sig) {
		return nil
	}
	return fn
}

func ordinaryOwnedPullOwnerType(t types.Type) bool {
	ptr, pointer := types.Unalias(t).(*types.Pointer)
	if pointer {
		t = ptr.Elem()
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.TypeParams().Len() != 0 || n.Obj().Pkg() == nil ||
		n.Obj().Pkg().Scope().Lookup(n.Obj().Name()) != n.Obj() {
		return false
	}
	switch shape := n.Underlying().(type) {
	case *types.Struct:
		// An empty value receiver can be copied at the boxing site.
		// Nonempty retained owners are shared original pointer slots.
		return pointer || shape.NumFields() == 0
	case *types.Slice:
		return pointer && exactRecursiveEmptyInterface(shape.Elem())
	}
	return false
}

// Each supplied concrete Next owner must already have its own production
// body approval, from the exact typed graph. This ticket only joins receiver
// transport and site identity. It never grants support by a method's spelling.
func (c *Compiler) prepareOrdinaryOwnedPull(graph []*Package, iface *types.Named,
	owners []ordinaryOwnedPullOwner, sites []ordinaryOwnedPullSite, calls []*ast.CallExpr) *ordinaryOwnedPullProtocol {
	next := ordinaryOwnedPullMethod(iface)
	if next == nil || len(owners) == 0 || len(sites) == 0 || len(calls) == 0 ||
		c.recursiveScalarAny || c.sealedNominal != nil {
		return nil
	}
	q := &ordinaryOwnedPullProtocol{iface: iface, next: next,
		pkgs: map[*Package]bool{}, sites: map[ast.Expr]ordinaryOwnedPullBinding{},
		calls: map[*ast.CallExpr]bool{}, cases: map[*ast.CaseClause]bool{}}
	registry := map[ast.Node]*Package{}
	activeDecls := map[*types.Func]bool{}
	ifacePresent := false
	for _, p := range graph {
		if p == nil || p.Type == nil || p.Info == nil || c.pkgs[p.ImportPath] != p || q.pkgs[p] {
			return nil
		}
		q.pkgs[p] = true
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					return false
				}
				registry[n] = p
				if s, _ := n.(*ast.TypeSpec); s != nil && p.Info.Defs[s.Name] == iface.Obj() && !s.Assign.IsValid() {
					ifacePresent = true
				}
				return true
			})
		}
	}
	if !ifacePresent {
		return nil
	}
	for _, owner := range owners {
		if owner.pkg == nil || owner.method == nil || owner.method.Body == nil || owner.method.Recv == nil ||
			registry[owner.method] != owner.pkg {
			return nil
		}
		fn, _ := owner.pkg.Info.Defs[owner.method.Name].(*types.Func)
		if fn == nil || fn.Pkg() != owner.pkg.Type || activeDecls[fn] {
			return nil
		}
		sig, _ := fn.Type().(*types.Signature)
		if !ordinaryOwnedPullResult(sig) || sig.Recv() == nil ||
			!ordinaryOwnedPullOwnerType(sig.Recv().Type()) {
			return nil
		}
		ms := types.NewMethodSet(sig.Recv().Type()).Lookup(next.Pkg(), next.Name())
		if ms == nil || ms.Obj() != fn || len(ms.Index()) != 1 ||
			!types.AssignableTo(sig.Recv().Type(), iface) {
			return nil
		}
		activeDecls[fn] = true
	}
	for _, site := range sites {
		if site.expr == nil || site.pkg == nil || registry[site.expr] != site.pkg ||
			!q.typeIs(site.want) && !exactRecursiveEmptyInterface(site.want) {
			return nil
		}
		// Parenthesized operands use the same checked physical expression.
		x := ast.Unparen(site.expr)
		source := site.pkg.Info.TypeOf(x)
		if source == nil || q.sites[x].source != nil {
			return nil
		}
		source = types.Unalias(source)
		binding := ordinaryOwnedPullBinding{want: site.want, source: source}
		if !q.typeIs(source) {
			ms := types.NewMethodSet(source).Lookup(next.Pkg(), next.Name())
			if ms == nil || len(ms.Index()) != 1 || !types.AssignableTo(source, iface) {
				return nil
			}
			fn, _ := ms.Obj().(*types.Func)
			if !activeDecls[fn] || !types.Identical(source, fn.Type().(*types.Signature).Recv().Type()) {
				return nil // never an unproved receiver, implicit address, or promotion
			}
			binding.method = fn
		}
		q.sites[x] = binding
	}
	// Calls are separately offered by the live-owner checker. It must
	// establish a non-nil interface (including a proven matched type case
	// or checked retained producer); a bare method name is insufficient.
	for _, x := range calls {
		p := registry[x]
		if p == nil || q.calls[x] || len(x.Args) != 0 || x.Ellipsis.IsValid() {
			return nil
		}
		sel, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
		if sel == nil || !q.typeIs(p.Info.TypeOf(sel.X)) {
			return nil
		}
		s := p.Info.Selections[sel]
		if s == nil || s.Kind() != types.MethodVal || s.Obj() != next ||
			len(s.Index()) != 1 || !q.typeIs(s.Recv()) {
			return nil
		}
		q.calls[x] = true
	}
	for n, p := range registry {
		switch x := n.(type) {
		case *ast.TypeSwitchStmt:
			var expression ast.Expr
			switch a := x.Assign.(type) {
			case *ast.ExprStmt:
				expression = a.X
			case *ast.AssignStmt:
				if a.Tok == token.DEFINE && len(a.Rhs) == 1 {
					expression = a.Rhs[0]
				}
			}
			if expression == nil {
				continue
			}
			assertion, _ := ast.Unparen(expression).(*ast.TypeAssertExpr)
			if assertion == nil || assertion.Type != nil ||
				!exactRecursiveEmptyInterface(p.Info.TypeOf(assertion.X)) {
				continue
			}
			for _, item := range x.Body.List {
				a := item.(*ast.CaseClause)
				if len(a.List) == 1 && p.Info.Types[a.List[0]].IsType() &&
					q.typeIs(p.Info.TypeOf(a.List[0])) {
					q.cases[a] = true
				}
			}
		}
	}
	return q
}

func (q *ordinaryOwnedPullProtocol) typeIs(t types.Type) bool {
	return q != nil && t != nil && types.Identical(types.Unalias(t), q.iface)
}

func (c *Compiler) commitOrdinaryOwnedPull(q *ordinaryOwnedPullProtocol) {
	c.ordinaryOwnedPull = q
}

func (e Emitter) ownedPullPlan() *ordinaryOwnedPullProtocol {
	if e.c == nil {
		return nil
	}
	q := e.c.ordinaryOwnedPull
	if q == nil || !q.pkgs[e.p] || e.genericName != "" {
		return nil
	}
	return q
}

func (e Emitter) ownedPullType(t types.Type) bool { return e.ownedPullPlan().typeIs(t) }

func (e Emitter) ownedPullDecl(n *ast.TypeSpec) string {
	t := e.p.Info.Defs[n.Name]
	if t == nil || !e.ownedPullType(t.Type()) || n.Assign.IsValid() {
		return ""
	}
	return "#[allow(non_camel_case_types)]\npub type " + name(n.Name.Name) + " = " + ordinaryOwnedPullRustType + ";\n"
}

func (e Emitter) ownedPullValue(x ast.Expr, want types.Type) string {
	q := e.ownedPullPlan()
	if q == nil || want == nil {
		return ""
	}
	asIter, asAny := q.typeIs(want), e.ordinaryAnyType(want)
	if !asIter && !asAny {
		return ""
	}
	if e.nilLiteral(x) {
		if asIter {
			return ordinaryOwnedPullRustType + "::default()"
		}
		return ""
	}
	x = ast.Unparen(x)
	source := e.p.Info.TypeOf(x)
	if asIter && q.typeIs(source) {
		return "" // typed transfer already clones the existing owned handle
	}
	b, known := q.sites[x]
	if !known || !types.Identical(want, b.want) {
		if asIter {
			e.reject(x, "unproved owned pull receiver")
		}
		return ""
	}
	result := ""
	if b.method == nil {
		result = e.eval(x, nil)
	} else {
		// Use the actual declaration's existing method ABI, including
		// flattened named slice methods. Capture the receiver once before
		// the first pull; subsequent calls clone the same Go owner slot.
		method := ""
		if flat := e.flatReceiver(b.source); flat != nil {
			method = "crate::" + packageName(flat.Obj().Pkg().Path()) + "::" + flatMethodName(flat, b.method.Name())
		} else {
			receiver := b.source
			if p := e.ptrElem(b.source); p != nil {
				receiver = p
			}
			method = e.receiverType(receiver, x) + "::" + name(b.method.Name())
		}
		result = ordinaryOwnedPullRustType + "::own(" + e.eval(x, b.source) + ", " + method + ")"
	}
	if asAny {
		if !e.ordinaryAnyCollections() {
			e.reject(x, "owned pull as any requires the exact shared recursive data role")
		}
		result = "(" + result + ").into_any()"
	}
	return result
}

func (e Emitter) ownedPullCall(call *ast.CallExpr, selector *ast.SelectorExpr) string {
	q := e.ownedPullPlan()
	if q == nil || !q.typeIs(e.p.Info.TypeOf(selector.X)) {
		return ""
	}
	if !q.calls[call] {
		e.reject(call, "owned pull only supports a checked direct zero-argument invocation")
	}
	return "(" + e.eval(selector.X, nil) + ").next()"
}

func (e Emitter) ownedPullNilComparison(n *ast.BinaryExpr) string {
	q := e.ownedPullPlan()
	if q == nil {
		return ""
	}
	x, y := n.X, n.Y
	if !q.typeIs(e.p.Info.TypeOf(x)) {
		x, y = y, x
	}
	if !q.typeIs(e.p.Info.TypeOf(x)) {
		if (n.Op == token.EQL || n.Op == token.NEQ) &&
			(q.recordCarriesPull(e.p.Info.TypeOf(x)) || q.recordCarriesPull(e.p.Info.TypeOf(y))) {
			e.reject(n, "owned pull values inside comparable Go records are not generally comparable")
		}
		return ""
	}
	if !e.nilLiteral(y) || n.Op != token.EQL && n.Op != token.NEQ {
		e.reject(n, "owned pull interface comparisons are only admitted against nil")
	}
	sign := ""
	if n.Op == token.NEQ {
		sign = "!"
	}
	return sign + "(" + e.eval(x, nil) + ").is_nil()"
}

func (q *ordinaryOwnedPullProtocol) recordCarriesPull(t types.Type) bool {
	if q == nil || t == nil {
		return false
	}
	if q.typeIs(t) {
		return true
	}
	switch t := t.Underlying().(type) {
	case *types.Array:
		return q.recordCarriesPull(t.Elem())
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if q.recordCarriesPull(t.Field(i).Type()) {
				return true
			}
		}
	}
	return false
}

//go:embed runtime/owned_pull_interface.rs
var ordinaryOwnedPullRuntime []byte

func (c *Compiler) emitOrdinaryOwnedPull(top *strings.Builder) {
	if c.ordinaryOwnedPull == nil {
		return
	}
	if len(c.ordinaryAnyCollectionPackages) == 0 || c.recursiveScalarAny || c.sealedNominal != nil {
		fail("closed-pull", "owned iterators require the admitted shared recursive data carrier")
	}
	top.WriteString("pub mod go_owned_pull;\n")
	c.files["src/go_owned_pull.rs"] = ordinaryOwnedPullRuntime
}
