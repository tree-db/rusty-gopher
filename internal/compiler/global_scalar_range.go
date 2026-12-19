package compiler

import (
	"go/ast"
	"go/types"
)

// Range copies the read-only table's header and each scalar row by value.
// It neither hands the body a mutable alias nor creates an external API.
func (e Emitter) scalarGlobalSliceRange(x ast.Expr) bool {
	v := e.globalVar(x)
	if v == nil || v.Pkg() != e.p.Type || v.Exported() {
		return false
	}
	s, ok := v.Type().(*types.Slice)
	if !ok {
		return false
	}
	b, ok := s.Elem().(*types.Basic)
	return ok && b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) != 0 && b.Kind() != types.Uintptr
}
func (c *Compiler) collectGlobalScalarRangeOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.scalarGlobalRangeOrder {
					return false
				}
				if r, ok := n.(*ast.RangeStmt); ok && e.scalarGlobalSliceRange(r.X) {
					c.scalarGlobalRangeOrder = true
					return false
				}
				return true
			})
			if c.scalarGlobalRangeOrder {
				return
			}
		}
	}
}
