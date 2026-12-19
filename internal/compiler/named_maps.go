package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Admit defined package-scope value maps with a checked scalar shape.
func (e Emitter) nominalMap(t types.Type) *types.Named {
	n, ok := t.(*types.Named)
	if !ok || n.TypeParams().Len() != 0 {
		return nil
	}
	o := n.Obj()
	if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || e.c.pkgs[o.Pkg().Path()] == nil {
		return nil
	}
	m, ok := n.Underlying().(*types.Map)
	if !ok {
		return nil
	}
	plain := genericScalar(m.Key()) && !goFloat64(m.Key()) && genericScalar(m.Elem())
	if !plain && e.sliceMapValue(m) == nil {
		return nil
	}
	return n
}

// Explicit casts between identical supported map shapes copy only the
// header, just like assignments. Go's typed receiver identity is fixed
// before its runtime representation is chosen, even for identical shapes.
func (e Emitter) identicalNamedMapCast(src, dst types.Type, at ast.Node) bool {
	if e.nominalMap(src) == nil && e.nominalMap(dst) == nil {
		return false
	}
	a, b := e.loweredMapShape(src), e.loweredMapShape(dst)
	return a != nil && b != nil && types.Identical(a, b) &&
		e.mapType(src, at) != nil && e.mapType(dst, at) != nil
}

func (e Emitter) loweredMapShape(t types.Type) *types.Map {
	if n := e.nominalMap(t); n != nil {
		return n.Underlying().(*types.Map)
	}
	m, _ := t.(*types.Map)
	return m
}

func (c *Compiler) collectNamedMapOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.TYPE {
					continue
				}
				for _, raw := range g.Specs {
					t := raw.(*ast.TypeSpec)
					if t.Name.Name != "_" && !t.Assign.IsValid() && e.nominalMap(p.Info.Defs[t.Name].Type()) != nil {
						c.namedMapOrder = true
						return
					}
				}
			}
		}
	}
}
