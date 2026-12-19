package compiler

import (
	"go/ast"
	"go/types"
)

func (c *Compiler) exactImportedGeneric(p *Package, x ast.Expr, path, name string) *ast.Ident {
	return c.exactImportedGenericArity(p, x, path, name, 1)
}

func (c *Compiler) exactImportedGenericArity(p *Package, x ast.Expr, path, name string, arity int) *ast.Ident {
	if c.pkgs[path] != nil {
		return nil
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(call.Args) != arity || call.Ellipsis.IsValid() {
		return nil
	}
	f := ast.Unparen(call.Fun)
	switch s := f.(type) {
	case *ast.IndexExpr:
		f = ast.Unparen(s.X)
	case *ast.IndexListExpr:
		f = ast.Unparen(s.X)
	}
	sel, ok := f.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != path {
		return nil
	}
	fun, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fun.Pkg() != pkg.Imported() || fun != fun.Pkg().Scope().Lookup(name) {
		return nil
	}
	if _, ok = p.Info.Instances[sel.Sel]; !ok {
		return nil
	}
	return sel.Sel
}
func (c *Compiler) sortedMapKeyIdents(p *Package, x ast.Expr) []*ast.Ident {
	sorted := c.exactImportedGeneric(p, x, "slices", "Sorted")
	if sorted == nil {
		return nil
	}
	keys := c.exactImportedGeneric(p, ast.Unparen(x).(*ast.CallExpr).Args[0], "maps", "Keys")
	if keys == nil {
		return nil
	}
	return []*ast.Ident{sorted, keys}
}
func sortedMapKeysArg(x ast.Expr) ast.Expr {
	return ast.Unparen(ast.Unparen(x).(*ast.CallExpr).Args[0]).(*ast.CallExpr).Args[0]
}
func (c *Compiler) sortedMapKeyRange(p *Package, x ast.Expr) (*types.Map, bool) {
	if c.sortedMapKeyIdents(p, x) == nil {
		return nil, false
	}
	m, ok := types.Unalias(p.Info.TypeOf(sortedMapKeysArg(x))).(*types.Map)
	if !ok {
		return nil, false
	}
	result, ok := types.Unalias(p.Info.TypeOf(x)).(*types.Slice)
	return m, ok && types.Identical(m.Key(), result.Elem())
}

// A newly supported range loop can contain ordinary effects, even when its
// caller does not mention a map or sorting. Activate caller ordering early.
func (c *Compiler) collectSortedMapOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.sortedMapOrder {
					return false
				}
				r, ok := n.(*ast.RangeStmt)
				if ok {
					_, c.sortedMapOrder = c.sortedMapKeyRange(p, r.X)
				}
				return !c.sortedMapOrder
			})
			if c.sortedMapOrder {
				return
			}
		}
	}
}
