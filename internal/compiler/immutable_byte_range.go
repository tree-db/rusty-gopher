package compiler

import (
	"go/ast"
	"go/types"
)

// A direct range over []byte(s) never gives its body the conversion's slice
// header or mutable backing. Capture the immutable string value once, even
// if the body rebinds s, and traverse raw bytes, not Unicode runes.
func (e Emitter) immutableByteRangeSource(x ast.Expr) ast.Expr {
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || !dynamicStringBytes(e.p.Info, c) {
		return nil
	}
	id, ok := ast.Unparen(c.Args[0]).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() ||
		!types.Identical(v.Type(), types.Typ[types.String]) ||
		!types.Identical(e.p.Info.TypeOf(c), types.NewSlice(types.Typ[types.Byte])) {
		return nil
	}
	return id
}
