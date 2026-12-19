package compiler

import (
	"go/ast"
	"go/types"
)

// Recognize an ordinary []byte spread append whose first operand is a
// conversion of the predeclared nil. Match the typed emitter's direct
// builtin syntax; a named slice or shadowing nil/append is not this case.
func typedNilByteAppend(p *Package, n *ast.CallExpr) bool {
	if len(n.Args) != 2 || !n.Ellipsis.IsValid() || !goBytes(p.Info.TypeOf(n)) {
		return false
	}
	id, ok := n.Fun.(*ast.Ident)
	if !ok || p.Info.Uses[id] != types.Universe.Lookup("append") {
		return false
	}
	cv, ok := ast.Unparen(n.Args[0]).(*ast.CallExpr)
	if !ok || len(cv.Args) != 1 || !p.Info.Types[cv.Fun].IsType() ||
		!goBytes(p.Info.TypeOf(cv)) {
		return false
	}
	nilID, ok := ast.Unparen(cv.Args[0]).(*ast.Ident)
	return ok && p.Info.ObjectOf(nilID) == types.Universe.Lookup("nil")
}

func (c *Compiler) collectTypedNilByteAppendOrder() {
	if c.heapClasses == "" {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				// Folded syntax never reaches runtime emission. A dead
				// logical operand can still need emitted Rust.
				if x, ok := n.(ast.Expr); ok {
					if tv := p.Info.Types[x]; tv.Value != nil || tv.IsType() {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok && typedNilByteAppend(p, call) {
					c.typedNilByteAppendOrder = true
				}
				return !c.typedNilByteAppendOrder
			})
			if c.typedNilByteAppendOrder {
				return
			}
		}
	}
}
