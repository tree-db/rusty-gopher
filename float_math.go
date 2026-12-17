package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Emit only the exact stdlib operations whose binary64 behavior the pinned
// profile qualifies. Rust's f64::min/max ignore a NaN operand and need not
// agree with Go at signed zero, so do not substitute those primitives.
func (e Emitter) exactFloatMath(call *ast.CallExpr, fn *types.Func) string {
	sig := fn.Type().(*types.Signature)
	if len(call.Args) != sig.Params().Len() || call.Ellipsis.IsValid() {
		e.reject(call, "math adapter requires individual fixed arguments")
	}
	// Left-to-right Rust staging is not Go's order for a
	// potentially trapping computation and an ordinary sibling call.
	// Also inspect sibling expressions nested inside a unary adapter.
	e.checkSiblingTrapOrder(call.Args, "math."+fn.Name()+" arguments mix calls with potentially trapping operands")
	e.markFloat()
	e.c.exactFloatMath[fn.Name()] = true
	a := e.eval(call.Args[0], sig.Params().At(0).Type())
	switch fn.Name() {
	case "Abs":
		// Clear the sign bit even for NaN and negative zero.
		return "(" + a + ").abs()"
	case "Inf":
		return "{ let _g_inf_sign = " + a + "; if _g_inf_sign < 0 { f64::NEG_INFINITY } else { f64::INFINITY } }"
	case "Min", "Max":
		b := e.eval(call.Args[1], sig.Params().At(1).Type())
		inf, cmp, signedZero := "f64::INFINITY", ">", "0.0f64"
		zeroCond := "!_g_l.is_sign_negative() || !_g_r.is_sign_negative()"
		if fn.Name() == "Min" {
			inf, cmp, signedZero = "f64::NEG_INFINITY", "<", "-0.0f64"
			zeroCond = "_g_l.is_sign_negative() || _g_r.is_sign_negative()"
		}
		// Capture each admitted argument once before branching.
		return fmt.Sprintf("{ let _g_l: f64 = %s; let _g_r: f64 = %s; if _g_l == %s || _g_r == %s { %s } else if _g_l.is_nan() || _g_r.is_nan() { f64::NAN } else if _g_l == 0.0 && _g_r == 0.0 && (%s) { %s } else if _g_l %s _g_r { _g_l } else { _g_r } }",
			a, b, inf, inf, inf, zeroCond, signedZero, cmp)
	}
	e.reject(call, "unsupported exact binary64 math call")
	return ""
}
