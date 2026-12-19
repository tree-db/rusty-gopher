package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// A pair of plain local string byte reads needs no transient owned string.
// Check the complete already emitted expression to retain all ordering,
// adapter and bounds validation. The copyable byte retains no borrow.
func (e Emitter) borrowComparedStringByte(node ast.Expr, emitted string) (string, bool) {
	x, ok := node.(*ast.IndexExpr)
	if !ok {
		return "", false
	}
	plain := func(expr ast.Expr, typ types.Type) (string, bool) {
		id, ok := expr.(*ast.Ident)
		if !ok {
			return "", false
		}
		v, ok := e.p.Info.ObjectOf(id).(*types.Var)
		if !ok || v.Pkg() == nil || v.Parent() == v.Pkg().Scope() || !types.Identical(v.Type(), typ) {
			return "", false
		}
		name := e.object(v, id.Name)
		return name, strings.HasPrefix(name, "g_")
	}
	host, ok := plain(x.X, types.Typ[types.String])
	if !ok {
		return "", false
	}
	idx, ok := plain(x.Index, types.Typ[types.Int])
	if !ok {
		return "", false
	}
	suffix := ".get(usize::try_from(" + idx + ").expect(\"slice bound out of range\"))"
	if emitted != "(("+host+").clone())"+suffix {
		return "", false
	}
	return host + suffix, true
}
