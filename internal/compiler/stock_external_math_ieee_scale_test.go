package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
)

func TestStockExternalScaleDoesNotStealLog2Peer(t *testing.T) {
	stock := types.NewPackage("math", "math")
	frexp := types.NewFunc(token.NoPos, stock, "Frexp", nil)
	ldexp := types.NewFunc(token.NoPos, stock, "Ldexp", nil)
	call1, call2 := &ast.CallExpr{}, &ast.CallExpr{}
	for _, tt := range []struct {
		name, log, operation string
		calls                map[*ast.CallExpr]*types.Func
		want, peer           bool
	}{
		{"fraction and exponent", "", "Frexp", map[*ast.CallExpr]*types.Func{call1: frexp}, true, false},
		{"ldexp alone", "", "Ldexp", map[*ast.CallExpr]*types.Func{call1: ldexp}, true, false},
		{"incompatible scales", "", "", map[*ast.CallExpr]*types.Func{call1: frexp, call2: ldexp}, false, false},
		{"original log2 peer", "Log2", "", map[*ast.CallExpr]*types.Func{call1: ldexp}, true, true},
		{"frexp cannot become log peer", "Log2", "Frexp", map[*ast.CallExpr]*types.Func{call1: frexp}, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			plan := &stockExternalMathPlan{logVariant: tt.log, scaleCalls: tt.calls,
				logCalls: map[*ast.CallExpr]*types.Func{}, logPeers: map[*ast.CallExpr]*types.Func{}}
			if tt.log != "" {
				plan.logCalls[call2] = types.NewFunc(token.NoPos, stock, tt.log, nil)
			}
			got := plan.classifyStockExternalScale() && plan.completeStockExternalMathFamily()
			if got != tt.want || plan.scaleOperation != tt.operation || (plan.logPeers[call1] == ldexp) != tt.peer {
				t.Fatal("scale and native log call ownership were not kept distinct")
			}
		})
	}
}
