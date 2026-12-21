package compiler

import (
	"go/ast"
	"go/token"
)

// Inline ordinary callbacks run before this adapter returns. Disallow
// address formation, nested literals and deferred/asynchronous dispatch in
// this first surface. Each emitter retains its own typed capture proof.
func ordinaryInlineSliceCallback(lit *ast.FuncLit) bool {
	ordinary := true
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if !ordinary {
			return false
		}
		switch v := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			ordinary = false
		case *ast.UnaryExpr:
			if v.Op == token.AND {
				ordinary = false
			}
		}
		return ordinary
	})
	return ordinary
}
