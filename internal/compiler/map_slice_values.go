package compiler

import (
	"go/ast"
	"go/types"
)

func (e Emitter) mapScalar(t types.Type) bool {
	if n := e.nominalScalar(t); n != nil {
		t = n.Underlying()
	}
	return genericScalar(t)
}

// A map entry has a separate slice header and shares ordinary Slice backing.
// Named scalar keys/elements retain their Go identity through type checking.
// Named slices, deeper containers, pointers and float keys are not admitted.
func (e Emitter) sliceMapValue(m *types.Map) *types.Slice {
	if m == nil || !e.mapScalar(m.Key()) || goFloat64(m.Key()) {
		return nil
	}
	q, ok := m.Elem().(*types.Slice)
	if !ok || !e.mapScalar(q.Elem()) {
		return nil
	}
	return q
}

func (c *Compiler) collectSliceMapValueOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.sliceMapValueOrder {
					return false
				}
				if s, ok := n.(*ast.TypeSpec); ok && s.Name.Name == "_" {
					return false
				}
				// Skip only folded operands, not an emitted dead logical arm.
				if x, ok := n.(ast.Expr); ok && p.Info.Types[x].Value != nil {
					return false
				}
				if mt, ok := n.(*ast.MapType); ok {
					m, _ := p.Info.TypeOf(mt).(*types.Map)
					c.sliceMapValueOrder = e.sliceMapValue(m) != nil
				}
				return !c.sliceMapValueOrder
			})
			if c.sliceMapValueOrder {
				return
			}
		}
	}
}

func (e Emitter) constantMapSliceRow(x ast.Expr) bool {
	if e.nilLiteral(x) {
		return true
	}
	l, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, a := range l.Elts {
		if k, ok := a.(*ast.KeyValueExpr); ok {
			if e.p.Info.Types[k.Key].Value == nil {
				return false
			}
			a = k.Value
		}
		if e.p.Info.Types[a].Value == nil {
			return false
		}
	}
	return true
}
