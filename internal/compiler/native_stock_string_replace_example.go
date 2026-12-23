package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Keep selected external stdout roots distinct from ordinary production and
// named test scopes. Their whole effect shape consists of the original typed
// printer over a native replace call on small scalar constants. No other
// import, callable, initializer, or escape gets authority from this ledger.
func (c *Compiler) planStockStringReplaceExample(p *Package, root *ast.FuncDecl, stock, output *types.PkgName) map[*ast.CallExpr]stringTransform {
	calls := make(map[*ast.CallExpr]stringTransform)
	for _, stmt := range root.Body.List {
		out, _ := stmt.(*ast.ExprStmt)
		if out == nil {
			return nil
		}
		print, _ := ast.Unparen(out.X).(*ast.CallExpr)
		if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
			c.checkedStockByteReplacerFunction(p, print, output, "Println") == nil {
			return nil
		}
		call, _ := ast.Unparen(print.Args[0]).(*ast.CallExpr)
		if call == nil {
			return nil
		}
		op := c.stringTransformCall(p, call)
		name := "ReplaceAll"
		switch op {
		case stringReplace:
			name = "Replace"
		case stringReplaceAll:
		default:
			return nil
		}
		if c.checkedStockByteReplacerFunction(p, call, stock, name) == nil {
			return nil
		}
		for i, operand := range call.Args {
			v := p.Info.Types[ast.Unparen(operand)].Value
			if i == 3 {
				if v == nil || v.Kind() != constant.Int {
					return nil
				}
				if _, ok := constant.Int64Val(v); !ok {
					return nil
				}
				continue
			}
			limit := 64
			if i == 0 {
				limit = 4096
			}
			if v == nil || v.Kind() != constant.String || len(constant.StringVal(v)) > limit {
				return nil
			}
		}
		// A zero-length needle can contribute at most one replacement per
		// input byte plus one. These bounded constants never reach Grow's
		// size panic, independently of how the raw bytes decode.
		calls[call] = op
	}
	return calls
}
