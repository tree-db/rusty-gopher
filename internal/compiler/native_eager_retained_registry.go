package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type nativeEagerRetainedRegistry struct {
	pkg        *Package
	graph      *ordinaryRetainedOptionGraph
	slot       *types.Var
	decl       *ast.ValueSpec
	init       *ast.FuncDecl
	assign     *ast.AssignStmt
	literal    *ast.CompositeLit
	rows       []ast.Expr
	reads      *eagerRegistryReaders
}

// A private original zero map is established by its one real explicit
// init assignment. Entries are still evaluated by the normal callback
// emitter in source order. Actual numerical operations and arity leaves
// must already be ready; this is not an alternate map of simulated values.
func prepareNativeEagerRetainedRegistry(p *Package, graph *ordinaryRetainedOptionGraph,
	slot *types.Var,
) *nativeEagerRetainedRegistry {
	if p == nil || p.Type == nil || p.Info == nil || graph == nil || graph.pkg != p ||
		graph.arity == nil || graph.numeric == nil || graph.numeric.source == nil ||
		graph.numeric.source.pkg != p || graph.record == nil || graph.callback == nil ||
		slot == nil || slot.Pkg() != p.Type || slot.Exported() || slot.Parent() != p.Type.Scope() {
		return nil
	}
	mapType, _ := types.Unalias(slot.Type()).(*types.Map)
	if mapType == nil || !types.Identical(mapType.Key(), types.Typ[types.String]) ||
		!types.Identical(mapType.Elem(), graph.record) {
		return nil
	}
	q := &nativeEagerRetainedRegistry{pkg: p, graph: graph, slot: slot}
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			switch d := raw.(type) {
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, rr := range d.Specs {
					v, _ := rr.(*ast.ValueSpec)
					if v == nil {
						return nil
					}
					for _, id := range v.Names {
						if p.Info.Defs[id] != slot {
							continue
						}
						if q.decl != nil || len(v.Names) != 1 || len(v.Values) != 0 || v.Type == nil {
							return nil
						}
						q.decl = v
					}
				}
			case *ast.FuncDecl:
				if d.Recv != nil || d.Name.Name != "init" || d.Body == nil || len(d.Body.List) != 1 {
					continue
				}
				write := nativeCallAddressSingleAssign(d.Body.List[0], token.ASSIGN)
				if write == nil || !nativeCallAddressRef(p, write.Lhs[0], slot) {
					continue
				}
				shape, _ := ast.Unparen(write.Rhs[0]).(*ast.CompositeLit)
				if q.assign != nil || shape == nil || !types.Identical(p.Info.TypeOf(shape), mapType) ||
					len(shape.Elts) == 0 {
					return nil
				}
				q.literal, q.assign, q.init = shape, write, d
			}
		}
	}
	if q.decl == nil || q.assign == nil {
		return nil
	}
	seen := make(map[string]bool)
	for _, x := range q.literal.Elts {
		keyed, _ := x.(*ast.KeyValueExpr)
		if keyed == nil {
			return nil
		}
		v := p.Info.Types[keyed.Key].Value
		if v == nil || v.Kind() != constant.String || seen[constant.StringVal(v)] ||
			!types.Identical(p.Info.TypeOf(keyed.Value), graph.record) || !q.retainedValue(keyed.Value) {
			return nil
		}
		seen[constant.StringVal(v)] = true
		q.rows = append(q.rows, keyed.Value)
	}
	q.reads = checkedPrivateRegistryReads(p, q.init, slot, q.assign.Rhs[0])
	if q.reads == nil {
		return nil
	}
	return q
}

func (q *nativeEagerRetainedRegistry) retainedValue(x ast.Expr) bool {
	p, g := q.pkg, q.graph
	switch n := ast.Unparen(x).(type) {
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			return false
		}
		id, _ := ast.Unparen(n.Fun).(*ast.Ident)
		fn, _ := p.Info.Uses[id].(*types.Func)
		if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() {
			return false
		}
		if len(n.Args) == 1 {
			// Only the original argument to a physically certified arity
			// factory is recorded, including its deliberate nil leaf.
			_, ok := g.arity.values[ast.Unparen(n.Args[0])]
			return ok
		}
		w := g.numeric.source.wrappers[fn]
		if len(n.Args) != 2 || w == nil || w.layout != g.record {
			return false
		}
		a, ok := g.numeric.source.arguments[ast.Unparen(n.Args[1])]
		return ok && a.fn != nil && a.arity == w.arity &&
			(!a.stock || g.numeric.native[a.fn] != nil)
	case *ast.CompositeLit:
		record, _ := g.record.Underlying().(*types.Struct)
		if record == nil || len(n.Elts) != record.NumFields() {
			return false
		}
		for i, item := range n.Elts {
			field := record.Field(i)
			if _, named := item.(*ast.KeyValueExpr); named {
				return false // this plan owns the original positional callback records
			}
			if field == g.callback {
				id, _ := ast.Unparen(item).(*ast.Ident)
				fn, _ := p.Info.Uses[id].(*types.Func)
				if fn == nil || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() ||
					nativeCallAddressDecl(p, fn) == nil || !types.Identical(fn.Type(), field.Type()) {
					return false
				}
			} else {
				val := p.Info.Types[item].Value
				if val == nil || (val.Kind() != constant.Int && val.Kind() != constant.Bool) {
					return false
				}
			}
		}
		return true
	}
	return false
}

func (q *nativeEagerRetainedRegistry) canEmit(e Emitter) bool {
	return q != nil && e.c != nil && e.p == q.pkg && e.c.closedPackageInit != nil &&
		!e.c.closedPackageInit.stockTestOnly && e.c.closedInitGlobal(q.slot) &&
		e.c.ordinaryRetainedOptions[e.p.Type] == q.graph && e.ordinaryAnyCollections()
}

// The caller places the original selected AST assignment in the verified
// package init task. The normal closed slot renderer evaluates the entire
// actual RHS, and only then borrows/publishes its private Go map header.
func (q *nativeEagerRetainedRegistry) emitStore(e Emitter, a *ast.AssignStmt) string {
	if !q.canEmit(e) || a != q.assign {
		return ""
	}
	return e.closedInitAssignment(a)
}

// This only attaches the exact offered private declaration and explicit
// task to this fresh scheduler state. Source installation and actual
// retained callback evaluation still require the same committed graph at
// emitStore, and every other startup and function effect remains fenced.
func (t *checkedScalarInitTasks) addRetainedRegistry(r *nativeEagerRetainedRegistry) bool {
	if t == nil || t.retainedRegistries == nil || t.retainedInits == nil || t.lookups == nil || t.ranges == nil ||
		r == nil || r.pkg == nil || r.pkg.Info == nil || r.pkg.Type == nil ||
		r.graph == nil || r.graph.pkg != r.pkg || r.graph.arity == nil || r.graph.numeric == nil ||
		r.graph.numeric.source == nil || r.graph.numeric.source.pkg != r.pkg || r.slot == nil ||
		r.slot.Pkg() != r.pkg.Type || r.slot.Parent() != r.pkg.Type.Scope() || r.slot.Exported() ||
		r.decl == nil || len(r.decl.Names) != 1 || len(r.decl.Values) != 0 || r.pkg.Info.Defs[r.decl.Names[0]] != r.slot ||
		r.init == nil || r.init.Body == nil || r.init.Recv != nil || r.init.Name.Name != "init" ||
		len(r.init.Body.List) != 1 || r.assign == nil || r.init.Body.List[0] != r.assign ||
		len(r.assign.Lhs) != 1 || len(r.assign.Rhs) != 1 || r.literal == nil ||
		ast.Unparen(r.assign.Rhs[0]) != r.literal || r.reads == nil || r.reads.binding != r.slot ||
		len(r.rows) == 0 || len(r.rows) != len(r.literal.Elts) || t.retainedRegistries[r.slot] != nil ||
		t.retainedInits[r.init] != nil || t.registries[r.slot] != nil {
		return false
	}
	for x := range r.reads.lookup {
		if t.lookups[x] != nil {
			return false
		}
	}
	for x := range r.reads.ranges {
		if t.ranges[x] != nil {
			return false
		}
	}
	t.retainedRegistries[r.slot], t.retainedInits[r.init] = r, r
	for x := range r.reads.lookup {
		t.lookups[x] = r.reads
	}
	for x := range r.reads.ranges {
		t.ranges[x] = r.reads
	}
	return true
}
