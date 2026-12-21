package compiler

import (
	"go/ast"
	"go/types"
)

func (c *Compiler) standardMapsClone(p *Package, call *ast.CallExpr) *ast.Ident {
	if c.pkgs["maps"] != nil {
		return nil
	}
	x := ast.Unparen(call.Fun)
	switch f := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(f.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(f.X)
	}
	sel, ok := x.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Clone" {
		return nil
	}
	qual, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := p.Info.Uses[qual].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "maps" {
		return nil
	}
	f, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || f.Pkg() != pkg.Imported() || f != f.Pkg().Scope().Lookup("Clone") {
		return nil
	}
	return sel.Sel
}
func (e Emitter) mapsCloneCall(call *ast.CallExpr) string {
	id := e.c.standardMapsClone(e.p, call)
	if id == nil {
		return ""
	}
	inst, ok := e.p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 3 || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		e.reject(call, "maps.Clone requires one exactly instantiated map argument")
	}
	t := types.Unalias(inst.TypeArgs.At(0))
	m, ok := t.(*types.Map)
	if !ok || !types.Identical(t, e.p.Info.TypeOf(call)) {
		e.reject(call, "maps.Clone requires an unnamed map in the lowered subset")
	}
	if plainBinary64Map(m) != nil {
		e.reject(call, "binary64 map keys are not lowered for maps.Clone")
	}
	e.mapType(m, call)
	e.c.usesMapClone = true
	return "(" + e.eval(call.Args[0], m) + ").clone_shallow()"
}

// Clone the container, but retain ordinary assignment semantics for its
// values. A nested map's Clone duplicates only its shared handle.
const goMapCloneRuntime = `
impl<K:Ord+Clone,V:Clone> Map<K,V> {
 pub fn clone_shallow(&self)->Self {
  Self(self.0.as_ref().map(|m| Rc::new(RefCell::new(m.borrow().clone()))))
 }
}
`
