package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type eagerRegistryReaders struct {
	binding *types.Var
	lookup  map[*ast.IndexExpr]bool
	ranges  map[*ast.RangeStmt]bool
}

// Check all references to this one private map header. The slice/record
// values still carry their real Go handles; this is not a transitive
// immutability proof and does not authorize cross-thread initialization.
func checkedEagerRegistryReaders(p *Package, init *ast.FuncDecl, plan *eagerLiteralAssignment) *eagerRegistryReaders {
	if p == nil || p.Info == nil || plan == nil || init == nil || init.Body == nil ||
		len(init.Body.List) != 1 || plan.destination.Pkg() != p.Type || plan.destination.Exported() {
		return nil
	}
	a, _ := init.Body.List[0].(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Rhs[0] != plan.root.source {
		return nil
	}
	owner, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	if owner == nil || p.Info.ObjectOf(owner) != plan.destination {
		return nil
	}
	return checkedEagerRegistryUses(p, plan, owner, true)
}

// A declaration owns its slot through Defs, not a later assignment Uses
// entry. Permit only typed lookup sites in that producer's initial scalar
// map tranche; legacy explicit-init maps keep their existing range route.
func checkedEagerRegistryUses(p *Package, plan *eagerLiteralAssignment, owner *ast.Ident, ranges bool) *eagerRegistryReaders {
	if plan == nil {
		return nil
	}
	return checkedPrivateRegistryUses(p, plan.destination, owner, ranges)
}

// The retained registry's original assignment supplies the same header
// ownership without inventing an eager literal-value declaration.
func checkedPrivateRegistryReads(p *Package, init *ast.FuncDecl, slot *types.Var, rhs ast.Expr) *eagerRegistryReaders {
	if p == nil || p.Info == nil || slot == nil || init == nil || init.Body == nil ||
		len(init.Body.List) != 1 || slot.Pkg() != p.Type || slot.Exported() {
		return nil
	}
	a, _ := init.Body.List[0].(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || a.Rhs[0] != rhs {
		return nil
	}
	owner, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	if owner == nil || p.Info.ObjectOf(owner) != slot {
		return nil
	}
	return checkedPrivateRegistryUses(p, slot, owner, true)
}

func checkedPrivateRegistryUses(p *Package, slot *types.Var, owner *ast.Ident, ranges bool) *eagerRegistryReaders {
	out := &eagerRegistryReaders{binding: slot, lookup: map[*ast.IndexExpr]bool{}, ranges: map[*ast.RangeStmt]bool{}}
	uses := map[*ast.Ident]bool{}
	if owner != nil {
		uses[owner] = true
	}
	ref := func(x ast.Expr) *ast.Ident {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id != nil && p.Info.ObjectOf(id) == slot {
			return id
		}
		return nil
	}
	for _, file := range p.Files {
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch x := n.(type) {
			case *ast.IndexExpr:
				if id := ref(x.X); id != nil && eagerRegistryIndexRead(x, stack) {
					uses[id], out.lookup[x] = true, true
				}
			case *ast.RangeStmt:
				if id := ref(x.X); ranges && id != nil && eagerRegistryRangeBindings(x) {
					uses[id], out.ranges[x] = true, true
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	for id, o := range p.Info.Uses {
		if o == slot && !uses[id] {
			return nil
		}
	}
	if len(out.lookup)+len(out.ranges) == 0 {
		return nil
	}
	return out
}

func eagerRegistryIndexRead(x *ast.IndexExpr, parents []ast.Node) bool {
	var expr ast.Expr = x
	for i := len(parents)-1; i >= 0; i-- {
		switch parent := parents[i].(type) {
		case *ast.ParenExpr:
			expr = parent
			continue
		case *ast.AssignStmt:
			for _, lhs := range parent.Lhs {
				if lhs == expr {
					return false
				}
			}
		case *ast.RangeStmt:
			if parent.Key == expr || parent.Value == expr {
				return false
			}
		case *ast.IncDecStmt:
			return parent.X != expr
		case *ast.UnaryExpr:
			return parent.Op != token.AND
		}
		break
	}
	// Taking or assigning through an independently loaded pointer/slice
	// value is not a write of the map header or the map entry itself.
	return true
}

func eagerRegistryRangeBindings(loop *ast.RangeStmt) bool {
	if loop.Key == nil && loop.Value == nil {
		return true
	}
	if loop.Tok != token.DEFINE {
		return false
	}
	for _, arg := range []ast.Expr{loop.Key, loop.Value} {
		if arg == nil {
			continue
		}
		if _, ok := arg.(*ast.Ident); !ok {
			return false
		}
	}
	return true
}

func (e Emitter) emitEagerRegistryLookup(r *eagerRegistryReaders, x *ast.IndexExpr) string {
	if r == nil || !r.lookup[x] {
		return ""
	}
	if e.c.closedPackageInit == nil || !e.c.closedInitGlobal(r.binding) {
		e.reject(x, "eager registry lookup requires its checked startup slot")
	}
	e.c.usesMap = true
	method := "get"
	if t, _ := e.p.Info.TypeOf(x).(*types.Tuple); t != nil && t.Len() == 2 && e.p.Info.Types[x].HasOk() {
		method = "get_ok"
	}
	// The header copy and short map borrow preserve retained slice/pointer
	// identity and close before a consuming Go expression executes.
	return "(" + e.globalRead(r.binding) + ")." + method + "(&(" + e.eval(x.Index, types.Typ[types.String]) + "))"
}

func (e Emitter) emitEagerRegistryRangeHead(r *eagerRegistryReaders, loop *ast.RangeStmt, label string) string {
	if r == nil || !r.ranges[loop] {
		return ""
	}
	if e.c.closedPackageInit == nil || !e.c.closedInitGlobal(r.binding) {
		e.reject(loop, "eager registry range requires its checked startup slot")
	}
	e.c.usesMap, e.c.usesMapRange = true, true
	// Share the existing documented Go-permitted map iteration ABI. Each
	// value lookup returns a copied header, and all borrows end before the
	// original fixture's body and binding operations.
	return fmt.Sprintf("let _grange = %s;\n%s: for _gri in _grange.keys_at_range_start() {\n"+
		"let (_grvalue, _g_present) = _grange.get_ok(&_gri);\nif !_g_present { continue; }\n",
		e.globalRead(r.binding), label)
}
