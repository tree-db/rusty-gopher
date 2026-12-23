package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

type stockFloatCast uint8

const (
	signed64ToFloat stockFloatCast = 1 << iota
	unsigned64ToFloat
	floatToSigned64
	floatToSigned32
	testSigned32ToFloat
	floatToUnsigned32
	float32ToInt
	plainSigned32ToFloat
)

// This is an exact, intentionally closed profile. No dynamic float-to-
// unsigned except uint32, narrow signed, defined numeric or unresolved type-parameter
// conversions gain admission here. Constants retain Go's exact checker.
func typedStockFloatCast(p *Package, call *ast.CallExpr) stockFloatCast {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!p.Info.Types[call.Fun].IsType() || p.Info.Types[call].Value != nil {
		return 0
	}
	from, _ := types.Unalias(p.Info.TypeOf(call.Args[0])).(*types.Basic)
	to, _ := types.Unalias(p.Info.TypeOf(call)).(*types.Basic)
	if from == nil || to == nil {
		return 0
	}
	switch to.Kind() {
	case types.Float64:
		switch from.Kind() {
		case types.Int, types.Int64:
			return signed64ToFloat
		case types.Int32:
			return plainSigned32ToFloat
		case types.Uint, types.Uint64:
			return unsigned64ToFloat
		}
	case types.Int, types.Int64:
		if to.Kind() == types.Int && from.Kind() == types.Float32 {
			return float32ToInt
		}
		if from.Kind() == types.Float64 {
			return floatToSigned64
		}
	case types.Int32:
		if from.Kind() == types.Float64 {
			return floatToSigned32
		}
	case types.Uint32:
		if from.Kind() == types.Float64 {
			return floatToUnsigned32
		}
	}
	return 0
}

// A local, declared signed-width integer already has one checked Rust
// representation. Test conversions to/from exact binary64 can use the
// same stock conversion contract as its underlying type. This does not
// extend the production or input alias conversion boundary.
func (e Emitter) typedTestNominalFloatCast(call *ast.CallExpr) stockFloatCast {
	if !e.test || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!e.p.Info.Types[call.Fun].IsType() || e.p.Info.Types[call].Value != nil {
		return 0
	}
	from, to := types.Unalias(e.p.Info.TypeOf(call.Args[0])), types.Unalias(e.p.Info.TypeOf(call))
	if from == nil || to == nil {
		return 0
	}
	if n := e.nominalScalar(to); n != nil && n.Obj().Pkg() == e.p.Type && n.Underlying() == types.Typ[types.Float64] {
		if from == types.Typ[types.Int] || from == types.Typ[types.Int64] {
			return signed64ToFloat
		}
	}
	if to == types.Typ[types.Float64] {
		if n := e.nominalScalar(from); n != nil && n.Obj().Pkg() == e.p.Type {
			switch n.Underlying().(*types.Basic).Kind() {
			case types.Int32:
				return testSigned32ToFloat
			case types.Int64:
				return signed64ToFloat
			}
		}
	}
	if from == types.Typ[types.Float64] {
		if n := e.nominalScalar(to); n != nil && n.Obj().Pkg() == e.p.Type {
			switch n.Underlying().(*types.Basic).Kind() {
			case types.Int32:
				return floatToSigned32
			case types.Int64:
				return floatToSigned64
			}
		}
	}
	return 0
}

// Find the new graph mode before lowering functions in file order. A
// translated ordinary call may hide a cast and side effects in another
// file. Retain all existing sibling-order refusals in such a graph.
func (c *Compiler) collectStockFloatCasts() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			e.test = physical != nil && strings.HasSuffix(physical.Name(), "_test.go")
			ast.Inspect(f, func(n ast.Node) bool {
				if d, ok := n.(*ast.FuncDecl); ok && d.Type.TypeParams != nil {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					kind := typedStockFloatCast(p, call)
					if kind == 0 {
						kind = e.typedTestNominalFloatCast(call)
					}
					if kind != 0 {
						if c.stockFloatCastSites == nil {
							c.stockFloatCastSites = map[*ast.CallExpr]stockFloatCast{}
						}
						c.stockFloatCastSites[call] = kind
					}
				}
				return true
			})
		}
	}
}

func (e Emitter) emitStockFloatCast(call *ast.CallExpr) string {
	kind := e.c.stockFloatCastSites[call]
	live := kind != 0
	if !live && e.skipPanicOrder && e.genericName == "" {
		// The constant short-circuit proof prunes this RHS during the
		// live scan, but Rust still type-checks its emitted expression.
		// Admit the same checked cast here without arming live guards.
		// Generic specializations remain outside this cast profile.
		kind = typedStockFloatCast(e.p, call)
		if kind == 0 {
			kind = e.typedTestNominalFloatCast(call)
		}
	}
	if kind == 0 {
		return ""
	}
	e.markFloat()
	if live {
		e.c.usedStockFloatCasts |= kind
	}
	arg := e.eval(call.Args[0], nil)
	switch kind {
	case signed64ToFloat, unsigned64ToFloat, plainSigned32ToFloat, testSigned32ToFloat:
		// Exact integer conversion under both implementations' default
		// binary64 round-to-nearest, ties-to-even mode.
		return "(" + arg + " as f64)"
	case floatToSigned64:
		// Go1.26.3/amd64 v1 uses CVTTSD2SQ in its stock profile. For
		// non-representable results it gets integer-indefinite (MIN),
		// not Rust's saturating integer conversion. MIN itself is
		// also the correct numeric result just beyond the lower
		// boundary whenever truncation would still yield MIN.
		return "{ let _g_cast_f64: f64 = " + arg +
			"; if _g_cast_f64 >= -9223372036854775808.0f64 && _g_cast_f64 < 9223372036854775808.0f64" +
			" { _g_cast_f64 as i64 } else { i64::MIN } }"
	case float32ToInt:
		// Stock gc linux/amd64 v1 lowers int(float32) with CVTTSS2SQ.
		// NaN and out-of-range operands yield signed integer indefinite,
		// not Rust's saturating cast. A typed temporary evaluates once.
		return "{ let _g_cast_f32: f32 = " + arg +
			"; if _g_cast_f32 >= -9223372036854775808.0f32 && _g_cast_f32 < 9223372036854775808.0f32" +
			" { _g_cast_f32 as i64 } else { i64::MIN } }"
	case floatToUnsigned32:
		// Pinned Go amd64 lowers uint32(f64) via CVTTSD2SIQ and
		// consumes the low 32 bits. On invalid input the 64-bit
		// indefinite (MIN) contributes 32 zero bits, not saturation.
		return "{ let _g_cast_f64: f64 = " + arg +
			"; if _g_cast_f64 >= -9223372036854775808.0f64 && _g_cast_f64 < 9223372036854775808.0f64" +
			" { _g_cast_f64 as i64 as u32 } else { 0u32 } }"
	case floatToSigned32:
		// The 32-bit instruction CVTTSD2SL has its own threshold,
		// not an i64 conversion followed by truncating low bits.
		return "{ let _g_cast_f64: f64 = " + arg +
			"; if _g_cast_f64 >= -2147483648.0f64 && _g_cast_f64 < 2147483648.0f64" +
			" { _g_cast_f64 as i32 } else { i32::MIN } }"
	}
	panic("unreachable stock float cast")
}

func (c *Compiler) stockFloatCastReceipt() []string {
	var kinds []string
	for _, op := range []struct {
		kind stockFloatCast
		name string
	}{
		{signed64ToFloat, "int/int64 to float64"},
		{unsigned64ToFloat, "uint/uint64 to float64"},
		{floatToSigned64, "float64 to int/int64"},
		{float32ToInt, "float32 to int"},
		{floatToSigned32, "float64 to int32"},
		{floatToUnsigned32, "float64 to uint32"},
		{testSigned32ToFloat, "locally declared int32 to float64 in tests"},
		{plainSigned32ToFloat, "builtin int32 to float64"},
	} {
		if c.usedStockFloatCasts&op.kind != 0 {
			kinds = append(kinds, op.name)
		}
	}
	return kinds
}
