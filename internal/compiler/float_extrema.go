package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Go folds constant builtin calls before emission. Only exact, checked
// builtin binary32/binary64 values go through the runtime lowering.
func floatExtremumType(p *Package, n *ast.CallExpr) *types.Basic {
	if extremumBuiltin(p, n) == "" || n.Ellipsis.IsValid() || len(n.Args) == 0 ||
		p.Info.Types[n].Value != nil {
		return nil
	}
	t, _ := types.Unalias(p.Info.TypeOf(n)).(*types.Basic)
	if t == nil || t.Kind() != types.Float32 && t.Kind() != types.Float64 {
		return nil
	}
	for _, x := range n.Args {
		v := p.Info.Types[x]
		if types.Identical(v.Type, t) {
			continue
		}
		b, _ := v.Type.(*types.Basic)
		if b == nil || b.Info()&types.IsUntyped == 0 || v.Value == nil ||
			(v.Value.Kind() != constant.Int && v.Value.Kind() != constant.Float) {
			return nil
		}
	}
	return t
}

// A helper carrying either operation may be called in a different file.
func (c *Compiler) collectFloatExtremumOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if c.floatExtremumOrder {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					c.floatExtremumOrder = floatExtremumType(p, call) != nil || e.stockFloat64BitCast(call) != ""
				}
				return !c.floatExtremumOrder
			})
			if c.floatExtremumOrder {
				return
			}
		}
	}
}

func (e Emitter) floatExtremum(n *ast.CallExpr, builtin string, t *types.Basic) string {
	e.checkSiblingTrapOrder(n.Args, "floating min/max operands mix calls with potentially trapping operands")
	kind := e.basic(t, n)
	e.c.usesFloatExtrema = true
	op, sign, inf := "<", "0x8000_0000_0000_0000u64", "0x7ff0_0000_0000_0000u64"
	if t.Kind() == types.Float32 {
		sign, inf = "0x8000_0000u32", "0x7f80_0000u32"
	}
	special := "_g_fmm_a | _g_fmm_b"
	if builtin == "max" {
		op = ">"
		special = "((_g_fmm_a | _g_fmm_b) & !_g_fmm_sign) | ((_g_fmm_a & _g_fmm_b) & _g_fmm_sign)"
	}
	var out strings.Builder
	out.WriteString("{ ")
	// Stage only the original operand expressions, once in source order,
	// before any pure binary reduction. Nested source checks still apply.
	for i, x := range n.Args {
		fmt.Fprintf(&out, "let _g_fmm_arg%d: %s = %s; ", i, kind, e.eval(x, t))
	}
	if len(n.Args) == 1 {
		out.WriteString("_g_fmm_arg0 }")
		return out.String()
	}
	// gc AMD64 uses the OR of two opposing MINSD/MINSS choices;
	// max negates both inputs and the result. In their unordered and
	// two-zero cases this separates magnitude OR from sign OR/AND.
	// Rust's native min/max drop a single NaN and are not equivalent.
	fmt.Fprintf(&out, "let _g_fmm_pair = |_g_fmm_left: %s, _g_fmm_right: %s| -> %s { "+
		"let _g_fmm_sign = %s; let _g_fmm_inf = %s; "+
		"let _g_fmm_a = _g_fmm_left.to_bits(); let _g_fmm_b = _g_fmm_right.to_bits(); "+
		"let _g_fmm_x = _g_fmm_a & !_g_fmm_sign; let _g_fmm_y = _g_fmm_b & !_g_fmm_sign; "+
		"if _g_fmm_x > _g_fmm_inf || _g_fmm_y > _g_fmm_inf || (_g_fmm_x == 0 && _g_fmm_y == 0) { "+
		"%s::from_bits(%s) } else if _g_fmm_left %s _g_fmm_right { _g_fmm_left } else { _g_fmm_right } }; ",
		kind, kind, kind, sign, inf, kind, special, op)
	out.WriteString("let _g_fmm_best = _g_fmm_arg0; ")
	for i := 1; i < len(n.Args); i++ {
		fmt.Fprintf(&out, "let _g_fmm_best = _g_fmm_pair(_g_fmm_best, _g_fmm_arg%d); ", i)
	}
	out.WriteString("_g_fmm_best }")
	return out.String()
}

// Unknown bits can all be set; bitwise AND and OR refine that conservative
// bound without evaluating an operand. Only an exact runtime uint64 (or a
// representable checked constant) reaches this view.
func float64BitsPossibleOnes(p *Package, x ast.Expr, depth int) uint64 {
	x = ast.Unparen(x)
	if v := p.Info.Types[x].Value; v != nil {
		if bits, ok := constant.Uint64Val(constant.ToInt(v)); ok {
			return bits
		}
	}
	if depth == 0 {
		return ^uint64(0)
	}
	b, _ := x.(*ast.BinaryExpr)
	if b == nil || !types.Identical(p.Info.TypeOf(b), types.Typ[types.Uint64]) {
		return ^uint64(0)
	}
	switch b.Op {
	case token.AND:
		return float64BitsPossibleOnes(p, b.X, depth-1) & float64BitsPossibleOnes(p, b.Y, depth-1)
	case token.OR:
		return float64BitsPossibleOnes(p, b.X, depth-1) | float64BitsPossibleOnes(p, b.Y, depth-1)
	}
	return ^uint64(0)
}

func (e Emitter) stockFloat64BitCast(n *ast.CallExpr) string {
	if !e.c.standardMathPredicates || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return ""
	}
	fn := e.c.standardImportedFunc(e.p, n)
	if fn == nil || fn.Pkg().Path() != "math" || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	var in, out types.BasicKind
	switch fn.Name() {
	case "Float64bits":
		if !e.proveFloat64BitObservation(n) {
			return ""
		}
		in, out = types.Float64, types.Uint64
	case "Float64frombits":
		// Do not newly admit creation of an arbitrary NaN payload. An
		// exponent bit must be provably clear for all admitted inputs.
		const exponent = uint64(0x7ff0_0000_0000_0000)
		if float64BitsPossibleOnes(e.p, n.Args[0], 8)&exponent == exponent {
			return ""
		}
		in, out = types.Uint64, types.Float64
	default:
		return ""
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[in]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[out]) {
		return ""
	}
	return fn.Name()
}

func (e Emitter) emitStockFloat64BitCast(n *ast.CallExpr, name string) string {
	e.checkSiblingTrapOrder(n.Args, "math."+name+" arguments mix calls with potentially trapping operands")
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = map[string]bool{}
	}
	e.c.exactFloatMath[name] = true
	if name == "Float64frombits" {
		return "f64::from_bits(" + e.eval(n.Args[0], types.Typ[types.Uint64]) + ")"
	}
	return "(" + e.eval(n.Args[0], types.Typ[types.Float64]) + ").to_bits()"
}
