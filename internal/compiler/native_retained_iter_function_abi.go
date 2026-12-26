package compiler

import (
	"go/ast"
	"go/types"
)

const nativeRetainedIterRustType = "crate::go_retained_callback::IterLeaf"

type nativeRetainedIterArgument struct {
	pkg     *Package
	expr    ast.Expr
	call    *ast.CallExpr
	literal *ordinaryRetainedLiteral
}

type nativeRetainedIterSources struct {
	owner   *nativeRetainedIterFunction
	builtin *nativeBuiltinIterPlan
	graph   map[*Package]bool
	args    map[ast.Expr]nativeRetainedIterArgument
	box     []ordinaryOwnedPullSite
}

type nativeRetainedIterABI struct {
	source *nativeRetainedIterSources
	pull   *ordinaryOwnedPullProtocol
}

func nativeRetainedIterFunctionObject(info *types.Info, x ast.Expr) (*ast.Ident, *types.Func) {
	var id *ast.Ident
	switch x := ast.Unparen(x).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		pkg, _ := ast.Unparen(x.X).(*ast.Ident)
		if pkg == nil || info.Selections[x] != nil {
			return nil, nil
		}
		if alias, _ := info.Uses[pkg].(*types.PkgName); alias == nil {
			return nil, nil
		}
		id = x.Sel
	}
	if id == nil {
		return nil, nil
	}
	f, _ := info.Uses[id].(*types.Func)
	return id, f
}

// Before the same Pull graph is sealed, collect only original directly
// consumed option arguments. A true nil function is admitted and stays
// nil until invocation. The other form is a checked retained literal;
// function-returned values, promoted methods or arbitrary dynamic calls
// need a distinct producer proof instead of this ticket.
func prepareNativeRetainedIterSources(graph []*Package, owner *nativeRetainedIterFunction,
	builtin *nativeBuiltinIterPlan,
) *nativeRetainedIterSources {
	if owner == nil || builtin == nil || builtin.owner == nil || builtin.owner.owner == nil ||
		builtin.owner.owner.pkg != owner.pkg || builtin.bind.protocol != owner.iterator {
		return nil
	}
	q := &nativeRetainedIterSources{owner: owner, builtin: builtin,
		graph: map[*Package]bool{}, args: map[ast.Expr]nativeRetainedIterArgument{}}
	for _, p := range graph {
		if p == nil || p.Type == nil || p.Info == nil || q.graph[p] {
			return nil
		}
		q.graph[p] = true
		found := make(map[*ast.Ident]bool)
		for _, file := range p.Files {
			parents := parentNodes(file)
			for n := range ast.Preorder(file) {
				call, _ := n.(*ast.CallExpr)
				if call == nil {
					continue
				}
				id, fn := nativeRetainedIterFunctionObject(p.Info, call.Fun)
				if fn != owner.owner {
					continue
				}
				outer := ordinaryIteratorEnclosingDecl(parents, call)
				if outer == nil || call.Ellipsis.IsValid() || len(call.Args) != 4 ||
					!types.Identical(p.Info.TypeOf(call), owner.op) {
					return nil
				}
				x := ast.Unparen(call.Args[3])
				arg := nativeRetainedIterArgument{pkg: p, expr: x, call: call}
				if !nativeBuiltinIterUniversal(p, x, "nil") {
					lit, _ := x.(*ast.FuncLit)
					if lit == nil {
						return nil
					}
					arg.literal = planOrdinaryRetainedLiteral(p, outer, lit, nil)
					if arg.literal == nil || !types.Identical(arg.literal.sig, owner.operand.Type()) ||
						!q.iterResults(p, lit) {
						return nil
					}
				}
				q.args[x], found[id] = arg, true
			}
		}
		for id, obj := range p.Info.Uses {
			if obj == owner.owner && !found[id] {
				return nil // an unowned first-class option factory use
			}
		}
	}
	if !q.graph[owner.pkg] {
		return nil
	}
	box, ok := owner.returnedPullOffer()
	if !ok {
		return nil
	}
	q.box = append(q.box, box)
	return q
}

func (q *nativeRetainedIterSources) iterResults(p *Package, lit *ast.FuncLit) bool {
	seen := false
	for n := range ast.Preorder(lit.Body) {
		switch r := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(r.Results) != 1 {
				return false
			}
			seen = true
			x := ast.Unparen(r.Results[0])
			if nativeBuiltinIterUniversal(p, x, "nil") {
				continue
			}
			raw := p.Info.TypeOf(x)
			if raw == nil || !types.AssignableTo(raw, q.owner.iterator) {
				return false
			}
			if types.Identical(raw, q.owner.iterator) {
				call, _ := x.(*ast.CallExpr)
				if call == nil {
					return false
				}
				_, fn := nativeRetainedIterFunctionObject(p.Info, call.Fun)
				if fn != q.builtin.bind.factory {
					return false
				}
				continue // existing true NewIter interface result, not a new box
			}
			q.box = append(q.box, ordinaryOwnedPullSite{pkg: p, expr: x, want:q.owner.iterator})
		}
	}
	return seen
}

func (q *nativeRetainedIterSources) pullOffers() []ordinaryOwnedPullSite {
	if q == nil {
		return nil
	}
	return append([]ordinaryOwnedPullSite(nil), q.box...)
}

func (q *nativeRetainedIterSources) finish(pull *ordinaryOwnedPullProtocol) *nativeRetainedIterABI {
	if q == nil || pull == nil || pull.iface != q.owner.iterator || len(pull.pkgs) != len(q.graph) {
		return nil
	}
	for p := range q.graph {
		if !pull.pkgs[p] {
			return nil
		}
	}
	for _, s := range q.box {
		b, ok := pull.sites[ast.Unparen(s.expr)]
		if !ok || !types.Identical(b.want, s.want) ||
			!types.Identical(b.source, s.pkg.Info.TypeOf(s.expr)) {
			return nil
		}
	}
	return &nativeRetainedIterABI{source:q, pull:pull}
}

func (q *nativeRetainedIterABI) matches(g *ordinaryRetainedOptionGraph) bool {
	if q == nil || q.source == nil || q.source.owner == nil || q.pull == nil ||
		g == nil || g.table == nil || g.table.setup == nil {
		return false
	}
	o := q.source.owner
	if o.pkg != g.pkg || o.op != g.option || q.pull.iface != o.iterator {
		return false
	}
	_, f := nativeRetainedIterFunctionObject(o.pkg.Info, o.delegate.Fun)
	d := nativeCallAddressDecl(o.pkg, f)
	if d == nil || len(d.Body.List) == 0 {
		return false
	}
	r := nativeBuiltinIterReturn(d.Body.List[len(d.Body.List)-1], 1)
	return r != nil && ast.Unparen(r.Results[0]) == g.table.setup.lit
}

func (q *nativeRetainedIterABI) usable(e Emitter) bool {
	return q != nil && q.source != nil && e.c != nil && e.c.closedPackageInit != nil &&
		e.genericName == "" && e.ownedPullPlan() == q.pull && e.ordinaryAnyCollections()
}

func (e Emitter) retainedIterDeclaredParam(t types.Type, n ast.Node) string {
	if e.c == nil || e.p == nil || t == nil {
		return ""
	}
	g := e.c.ordinaryRetainedOptions[e.p.Type]
	if g == nil || !g.iter.usable(e) {
		return ""
	}
	o := g.iter.source.owner
	if n != o.factory || !types.Identical(t, o.operand.Type()) {
		return ""
	}
	return nativeRetainedIterRustType
}

func (e Emitter) retainedIterArgument(x ast.Expr, want types.Type) string {
	if want == nil || e.c == nil || e.c.closedPackageInit == nil {
		return ""
	}
	x = ast.Unparen(x)
	for _, g := range e.c.ordinaryRetainedOptions {
		q := g.iter
		if q == nil {
			continue
		}
		a, ok := q.source.args[x]
		if !ok {
			continue
		}
		if a.pkg != e.p || !types.Identical(want, q.source.owner.operand.Type()) || !q.usable(e) {
			e.reject(x, "iterator option callback requires its same typed callable and installed Pull owners")
		}
		if a.literal == nil {
			return "None"
		}
		return e.emitOrdinaryRetainedLiteralAs(a.literal, nativeRetainedIterRustType, "Some(std::rc::Rc::new", "))")
	}
	return ""
}

func (q *nativeRetainedIterABI) wrapperRust(e Emitter, lit *ast.FuncLit) string {
	if q == nil || lit != q.source.owner.inner {
		return ""
	}
	o := q.source.owner
	if e.p != o.pkg || !q.usable(e) || e.slots[o.operand] || e.arraySlots[o.operand] {
		e.reject(lit, "iterator option wrapper requires its same typed callable and installed Pull owners")
	}
	f := e.object(o.operand, o.operand.Name())
	// Argument evaluation belongs to the original invocation of this stored
	// wrapper; only the actual returned Pull is converted to ordinary Any.
	// In particular None remains a nil function until invocation and a nil
	// returned Iter converts to a nil interface, not a nonnil iterator.
	return "{ let _g_iter_callback = " + f + ".clone(); " +
		"crate::go_retained_callback::callback(move |v, args| { " +
		"let result = _g_iter_callback.as_ref().expect(\"call of nil Go function\")(v, args); " +
		"result.into_any() }) }"
}
