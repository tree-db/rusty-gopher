package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

func (q *stockExternalMathPlan) fmaCallCount() int {
	if q.fma == nil {
		return 0
	}
	return 1
}

func (e Emitter) markStockExternalFMA(f *stockExternalOriginalFMAInputs) bool {
	if f == nil || !e.test || e.c.stockExternalMath == nil || e.c.stockExternalMath.pkg != e.p ||
		e.c.stockExternalMath.fma != f || e.c.nativeStockModFMA == nil {
		return false
	}
	q := e.c.nativeStockModFMA
	if op, ok := q.operation(e.c, f.callee); !ok || op.goName != "FMA" {
		return false
	}
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath["FMA"] = true
	q.used = true
	f.used = true
	return true
}

func (e Emitter) externalMathFMASlot(f *stockExternalOriginalFMAInputs) (string, string) {
	if !e.markStockExternalFMA(f) {
		e.reject(f.aliasSpec, "checked original portable FMA slot lost its numerical provider")
	}
	leaf := "_g_stock_external_portable_fma_" + name(f.alias.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: fn(f64, f64, f64) -> f64 = crate::go_stock_external_portable_fma::portable_for_alike; }\n", leaf),
		leaf + " as " + name(f.alias.Name())
}

func (e Emitter) externalMathFMACall(f *stockExternalOriginalFMAInputs, n *ast.CallExpr) string {
	if len(n.Args) != 3 || !e.markStockExternalFMA(f) {
		e.reject(n, "selected numerical FMA lost its original opaque provider")
	}
	e.checkSiblingTrapOrder(n.Args, nativeStockModFMAOrder)
	args := make([]string, 3)
	for i, a := range n.Args {
		args[i] = e.eval(a, types.Typ[types.Float64])
	}
	if n == f.direct {
		return "crate::go_native_mod_fma::fma(" + strings.Join(args, ", ") + ")"
	}
	// An immutable function value is read before the call operands; the
	// thread-local borrow must not be kept over their evaluation.
	return "{ let _g_portable_fma = " + e.object(f.alias, f.alias.Name()) +
		".with(|f| *f); _g_portable_fma(" + strings.Join(args, ", ") + ") }"
}

//go:embed runtime/go_stock_external_portable_fma.rs
var stockExternalPortableFMARuntime []byte

func (c *Compiler) emitStockExternalPortableFMA(top *strings.Builder) {
	if m := c.stockExternalMath; m != nil && m.fma != nil && m.fma.used {
		c.files["src/go_stock_external_portable_fma.rs"] = stockExternalPortableFMARuntime
		top.WriteString("#[cfg(test)] mod go_stock_external_portable_fma;\n")
	}
}
