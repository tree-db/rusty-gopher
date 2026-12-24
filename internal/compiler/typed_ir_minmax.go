package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// min/max are language builtins, not stock package calls. The actual
// checked result type controls every operand, including named types
// and constants specialized from a concrete generic instance.
func typedIRMinMaxKind(t types.Type) (types.BasicKind, bool) {
	if t == nil {
		return types.Invalid, false
	}
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsUntyped != 0 {
		return types.Invalid, false
	}
	switch b.Kind() {
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64,
		types.Uintptr, types.Float32, types.Float64, types.String:
		return b.Kind(), true
	default:
		return types.Invalid, false
	}
}

// Preserve the ordinary Go checker expression-list semantics. The
// existing constant path consumes all-constant calls before this
// runtime path; a sole tuple-producing expression is sampled once.
func (l *irASTLower) minMaxBuiltin(n *ast.CallExpr, b *types.Builtin, want int, op IROp) []IRValueID {
	if b == nil || (b.Name() != "min" && b.Name() != "max") ||
		b != types.Universe.Lookup(b.Name()) ||
		op != IRCall || want != 1 || n.Ellipsis.IsValid() || len(n.Args) == 0 {
		l.bad(n, "invalid checked min/max operation")
	}
	result := l.goType(n)
	if _, ok := typedIRMinMaxKind(result); !ok {
		l.bad(n, "min/max requires its concrete checked ordered result type")
	}
	var values []IRValueID
	tupleArg := false
	if len(n.Args) == 1 {
		if tuple, ok := l.goType(n.Args[0]).(*types.Tuple); ok {
			tupleArg = true
			values = l.expr(n.Args[0], tuple.Len())
			if len(values) != tuple.Len() {
				l.bad(n, "checked min/max tuple arity changed")
			}
		}
	}
	if !tupleArg {
		for _, a := range n.Args {
			values = append(values, l.contextualValue(a, result))
		}
	}
	if len(values) == 0 {
		l.bad(n, "min/max has no checked runtime operands")
	}
	for j, v := range values {
		// Every operand has the final common checker type. If a
		// contextual constant needs the existing assignment conversion,
		// convert its sampled value; never evaluate its AST again.
		values[j] = l.coerce(n, v, result)
	}
	return l.emit(n, IRInstr{
		Op: IRCall, Symbol: l.symbol(b, n.Fun),
		Inputs: values, Type: l.typeID(result, n),
	}, result)
}

// Reduce already sampled values without short-circuiting original
// argument evaluation. Raw Go strings compare lexically as bytes.
// Floating ordering follows the Go language: propagate NaN as a
// NaN, and choose the correct sign for two zeros. The language
// does not specify the payload of a NaN resulting from min/max.
func (e irRustEmitter) minMaxCall(i IRInstr) (string, error) {
	fail := func(reason string) (string, error) {
		return "", irUnsupported(i.Span, "%s", reason)
	}
	if e.p == nil || e.fn == nil || i.Op != IRCall ||
		i.Symbol == 0 || int(i.Symbol) >= len(e.p.Symbols) ||
		i.Callee != 0 || i.Instance != 0 || i.Closure != 0 ||
		i.Receiver != IRReceiverNone || len(i.FieldPath) != 0 ||
		len(i.Places) != 0 || i.Spread || i.Ellipsis ||
		len(i.Inputs) == 0 || len(i.Results) != 1 {
		return fail("invalid typed min/max operation")
	}
	s := e.p.Symbols[i.Symbol]
	minimum := s.Object == types.Universe.Lookup("min")
	maximum := s.Object == types.Universe.Lookup("max")
	if s.Kind != IRSymbolBuiltin || (!minimum && !maximum) {
		return fail("min/max lacks its canonical checked builtin identity")
	}
	resultID, err := e.valueType(i.Results[0])
	if err != nil || resultID == 0 || int(resultID) >= len(e.p.Types) ||
		i.Type == 0 || int(i.Type) >= len(e.p.Types) {
		return fail("min/max lacks its checked result value")
	}
	actual := e.p.Types[resultID].Go
	kind, ok := typedIRMinMaxKind(actual)
	if !ok || e.p.Types[i.Type].Go == nil || !types.Identical(actual, e.p.Types[i.Type].Go) {
		return fail("min/max result is not its checked ordered type")
	}
	for _, arg := range i.Inputs {
		id, err := e.valueType(arg)
		if err != nil || id == 0 || int(id) >= len(e.p.Types) ||
			e.p.Types[id].Go == nil || !types.Identical(e.p.Types[id].Go, actual) {
			return fail("min/max operand differs from the checked result type")
		}
	}
	rt, err := e.rustType(resultID)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s = { let mut __rg_extreme: %s = (%s).clone();\n",
		e.value(i.Results[0]), rt, e.value(i.Inputs[0]))
	comparison := ">"
	if minimum {
		comparison = "<"
	}
	for _, arg := range i.Inputs[1:] {
		if kind == types.Float32 || kind == types.Float64 {
			// Do not use Rust's min/max, whose NaN policy differs.
			// An existing NaN can retain its payload; other NaNs
			// must be selected before any numeric comparison.
			zeroOrder := "!__rg_candidate.is_sign_negative() && __rg_extreme.is_sign_negative()"
			if minimum {
				zeroOrder = "__rg_candidate.is_sign_negative() && !__rg_extreme.is_sign_negative()"
			}
			fmt.Fprintf(&out,
				"{ let __rg_candidate = %s; if !__rg_extreme.is_nan() && (__rg_candidate.is_nan() || __rg_candidate %s __rg_extreme || (__rg_candidate == 0.0 && __rg_extreme == 0.0 && (%s))) { __rg_extreme = __rg_candidate; } }\n",
				e.value(arg), comparison, zeroOrder)
		} else {
			// Keep the first equal value. Borrow the candidate for
			// comparison; clone only a selected string or scalar.
			fmt.Fprintf(&out,
				"{ let __rg_candidate = &(%s); if __rg_candidate %s &__rg_extreme { __rg_extreme = (*__rg_candidate).clone(); } }\n",
				e.value(arg), comparison)
		}
	}
	out.WriteString("__rg_extreme };\n")
	return out.String(), nil
}
