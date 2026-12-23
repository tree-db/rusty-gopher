package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Match the compiler's admitted stdlib operations by typed package identity,
// not by an identifier such as a user function named Abs.
func (e Emitter) exactMathOrderCall(call *ast.CallExpr) bool {
	if e.c.nativeStockTrig.orders(call) {
		return true
	}
	if q := e.c.stockExternalMath; q != nil && q.pkg == e.p && q.mathCalls[call] != nil {
		return true
	}
	if e.c.floatPredicateOrder && e.floatPredicate(call) != "" {
		return true
	}
	if e.c.pkgs["math"] != nil {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
	if !ok || pkg.Imported().Path() != "math" {
		return false
	}
	fn, ok := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || fn.Pkg() != pkg.Imported() {
		return false
	}
	switch fn.Name() {
	case "Abs", "Floor", "Inf", "Min", "Max", "Hypot", "Sqrt", "Nextafter", "Remainder", "Sin", "Cos", "Tan", "Asin", "Atan":
		return true
	}
	return false
}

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
	case "Abs", "Sqrt":
		return exactStockUnaryFloatValue(fn.Name(), a)
	case "Hypot", "Min", "Max", "Nextafter", "Remainder":
		return exactStockBinaryFloatValue(fn.Name(), a, e.eval(call.Args[1], sig.Params().At(1).Type()))
	case "Sin", "Cos", "Tan", "Asin", "Atan":
		if !e.c.allowHostTrig {
			e.reject(call, "host math."+fn.Name()+" requires --allow-host-trig; it is not bit-identical to Go")
		}
		return "(" + a + ")." + strings.ToLower(fn.Name()) + "()"
	case "Inf":
		return "{ let _g_inf_sign = " + a + "; if _g_inf_sign < 0 { f64::NEG_INFINITY } else { f64::INFINITY } }"
	}
	e.reject(call, "unsupported exact binary64 math call")
	return ""
}

const canonicalGoNaNFloat64Expr = "f64::from_bits(0x7ff8000000000001u64)"

// Direct and already-proved retained sites use one binary64 kernel. Keep
// the pinned Go result for explicit NaN returns; this is not permission to
// observe arbitrary payloads of unrelated arithmetic.
func exactStockBinaryFloatValue(op, a, b string) string {
	if a == "" || b == "" {
		return ""
	}
	switch op {
	case "Hypot":
		// The Go amd64 leaf first handles infinities, then NaN. Its
		// ordinary path is separate divide, multiply, add, sqrt, multiply.
		return fmt.Sprintf("{ let _g_hp = (%s).abs(); let _g_hq = (%s).abs(); if _g_hp.is_infinite() || _g_hq.is_infinite() { f64::INFINITY } else if _g_hp.is_nan() || _g_hq.is_nan() { %s } else { let (_g_hi, _g_lo) = if _g_hp < _g_hq { (_g_hq, _g_hp) } else { (_g_hp, _g_hq) }; if _g_hi == 0.0 { 0.0f64 } else { let _g_ratio = _g_lo / _g_hi; _g_hi * (1.0f64 + _g_ratio * _g_ratio).sqrt() } } }",
			a, b, canonicalGoNaNFloat64Expr)
	case "Nextafter":
		// Compare equality first: when both inputs are zero Go returns
		// x itself, not the sign of the destination.
		return fmt.Sprintf("{let x:f64=%s; let y:f64=%s; if x.is_nan() || y.is_nan() { %s } else if x == y { x } else if x < y { x.next_up() } else { x.next_down() }}",
			a, b, canonicalGoNaNFloat64Expr)
	case "Remainder":
		// Truncated positive remainder is exact here. Compare twice the
		// remainder for tiny divisors to preserve subnormal half-ties.
		// For huge divisors |x| is already below 2*|y|.
		return fmt.Sprintf("{let x:f64=%s; let y:f64=(%s).abs(); if !x.is_finite() || y.is_nan() || y == 0.0 { %s } else if y.is_infinite() {x} else { let mut r=x.abs(); if y<=f64::MAX/2.0 {r=r%%(y+y);} if y<2.0*f64::MIN_POSITIVE {if r+r>y {r-=y; if r+r>=y {r-=y;}}} else {let h=0.5*y; if r>h {r-=y; if r>=h {r-=y;}}} if x.is_sign_negative() {-r} else {r} }}",
			a, b, canonicalGoNaNFloat64Expr)
	case "Min", "Max":
		inf, cmp, signedZero := "f64::INFINITY", ">", "0.0f64"
		zeroCond := "!_g_l.is_sign_negative() || !_g_r.is_sign_negative()"
		if op == "Min" {
			inf, cmp, signedZero = "f64::NEG_INFINITY", "<", "-0.0f64"
			zeroCond = "_g_l.is_sign_negative() || _g_r.is_sign_negative()"
		}
		return fmt.Sprintf("{ let _g_l: f64 = %s; let _g_r: f64 = %s; if _g_l == %s || _g_r == %s { %s } else if _g_l.is_nan() || _g_r.is_nan() { %s } else if _g_l == 0.0 && _g_r == 0.0 && (%s) { %s } else if _g_l %s _g_r { _g_l } else { _g_r } }",
			a, b, inf, inf, inf, canonicalGoNaNFloat64Expr, zeroCond, signedZero, cmp)
	}
	return ""
}

// Reuse exactly the checked direct scalar representation when an original
// retained typed stock value invokes the same operation. This contributes no
// authorization to observe arbitrary NaN payloads or to use host trig.
func exactStockUnaryFloatValue(op, arg string) string {
	switch op {
	case "Floor":
		return "{ let _g_floor = " + arg + "; if _g_floor == 0.0 || !_g_floor.is_finite() { _g_floor } else { _g_floor.floor() } }"
	case "Abs":
		// Clear the sign bit even for NaN and negative zero.
		return "(" + arg + ").abs()"
	case "Sqrt":
		return "(" + arg + ").sqrt()"
	}
	return ""
}
