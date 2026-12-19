package compiler

import (
	"go/ast"
	"go/types"
)

// Scope binary64 classifiers and the canonical NaN constructor to opaque Go math
// functions. A typed lookalike, selected source declaration, function
// value, method, or different signature does not reach this adapter.
func (e Emitter) floatPredicate(n *ast.CallExpr) string {
	if !e.c.standardMathPredicates {
		return ""
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "math" || n.Ellipsis.IsValid() {
		return ""
	}
	name := f.Name()
	if name != "IsNaN" && name != "IsInf" && name != "NaN" || f.Pkg().Scope().Lookup(name) != f {
		return ""
	}
	arity := 1
	if name == "IsInf" {
		arity = 2
	}
	s := f.Type().(*types.Signature)
	if name == "NaN" {
		if len(n.Args) == 0 && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
			s.Params().Len() == 0 && s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
			return name
		}
		return ""
	}
	if len(n.Args) != arity || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != arity || !types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Bool]) ||
		arity == 2 && !types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) {
		return ""
	}
	return name
}

func (c *Compiler) collectFloatPredicateOrder() {
	if !c.standardMathPredicates || c.pkgs["math"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		importsMath := false
		for _, dep := range p.Type.Imports() {
			if dep.Path() == "math" {
				importsMath = true
				break
			}
		}
		if !importsMath {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.floatPredicateOrder && c.canonicalNaNOrder {
					return false
				}
				// The emitter lowers even the dead arm of a constant
				// short circuit. That native site can admit the whole
				// graph, whose live operands still need the order proof.
				if call, ok := n.(*ast.CallExpr); ok {
					if name := e.floatPredicate(call); name != "" {
						c.floatPredicateOrder = true
						c.canonicalNaNOrder = c.canonicalNaNOrder || name == "NaN"
					}
				}
				return true
			})
			if c.floatPredicateOrder && c.canonicalNaNOrder {
				return
			}
		}
	}
}

func (e Emitter) emitFloatPredicate(n *ast.CallExpr, name string) string {
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, "math."+name+" arguments mix calls with potentially trapping operands")
	}
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = map[string]bool{}
	}
	e.c.exactFloatMath[name] = true
	if name == "NaN" {
		// The stock Go constructor specifies a payload, unlike Rust's
		// portable f64::NAN. Match pinned Go math/bits.go's uvnan.
		return "f64::from_bits(0x7ff8000000000001u64)"
	}
	f := e.eval(n.Args[0], types.Typ[types.Float64])
	if name == "IsNaN" {
		return "(" + f + ").is_nan()"
	}
	// Check the sign class, not +/-1 or the magnitude. In particular
	// int minimum is a negative choice, and zero selects either infinity.
	sign := e.eval(n.Args[1], types.Typ[types.Int])
	return "{ let _g_classify_value: f64 = " + f + "; let _g_classify_sign: i64 = " + sign +
		"; (_g_classify_sign >= 0 && _g_classify_value == f64::INFINITY) || (_g_classify_sign <= 0 && _g_classify_value == f64::NEG_INFINITY) }"
}
