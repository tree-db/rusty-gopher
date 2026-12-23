package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type encoderFallbackVerb uint8

const (
	encoderFallbackType encoderFallbackVerb = iota + 1
	encoderFallbackValue
)

type encoderFallbackFormat struct {
	// Only two indexed operations on the same captured original argument.
	// The byte spans preserve original text and %% without going through a
	// second general formatter.
	text [3]string
	verb [2]encoderFallbackVerb
}

func planEncoderFallbackFormat(text string) *encoderFallbackFormat {
	out := &encoderFallbackFormat{}
	spans := 0
	seen := map[encoderFallbackVerb]bool{}
	var chunk strings.Builder
	for i := 0; i < len(text); i++ {
		if text[i] != '%' {
			chunk.WriteByte(text[i])
			continue
		}
		if i+1 < len(text) && text[i+1] == '%' {
			chunk.WriteByte('%')
			i++
			continue
		}
		if i+5 > len(text) || text[i:i+4] != "%[1]" || spans == len(out.verb) {
			return nil
		}
		var kind encoderFallbackVerb
		switch text[i+4] {
		case 'T':
			kind = encoderFallbackType
		case 'v':
			kind = encoderFallbackValue
		default:
			return nil
		}
		if seen[kind] {
			return nil
		}
		seen[kind] = true
		out.text[spans], out.verb[spans] = chunk.String(), kind
		chunk.Reset()
		spans++
		i += 4
	}
	if spans != len(out.verb) || !seen[encoderFallbackType] || !seen[encoderFallbackValue] {
		return nil
	}
	out.text[2] = chunk.String()
	return out
}

type encoderFallbackValueKind uint8

const (
	encoderFallbackUnproved encoderFallbackValueKind = iota
	encoderFallbackBuiltinSigned
	encoderFallbackBuiltinUnsigned
	encoderFallbackStockJSONNumber
	encoderFallbackStockJSONDelim
	encoderFallbackBinary32
	encoderFallbackBinary64
	encoderFallbackOrdinaryString
	encoderFallbackOrdinaryBool
)

type encoderFallbackRow struct {
	input    types.Type  // sole canonical dynamic type on this row
	goName   string      // Go's actual %T spelling, not a Rust debug type
	value    encoderFallbackValueKind
	stringer *types.Func // canonical nominal String method, if required
}

// A partition of a supplied possible-type set. This never certifies that set
// itself: the actual application owner has to close reachable producers, all
// recursively encountered collection elements, and interface/error aliases.
type closedEncoderFallback struct {
	switchSite   *ast.TypeSwitchStmt
	argument     *types.Var // exact dynamic source before the type switch
	status       *types.Var // original default-arm alias of that argument
	dynamic      []types.Type
	mayNil       bool
	formatCall   *ast.CallExpr
	panicCall    *ast.CallExpr
	format       *encoderFallbackFormat
	cases        map[types.Type]bool
	coversNil    bool
	residualNil  bool
	requiredRows []encoderFallbackRow
}

func encoderFallbackStockStringer(t types.Type, path, name string) *types.Func {
	n := logicalNominal(t, path, name)
	if n == nil {
		return nil
	}
	m := types.NewMethodSet(n).Lookup(nil, "String")
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
		return nil
	}
	fn, _ := m.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != n.Obj().Pkg() {
		return nil
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() == nil || !types.Identical(s.Recv().Type(), n) || s.Variadic() ||
		s.Params().Len() != 0 || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	return fn
}

func encoderFallbackValueRow(t types.Type) encoderFallbackRow {
	out := encoderFallbackRow{input: t}
	if t == nil {
		return out
	}
	t = types.Unalias(t)
	if s := encoderFallbackStockStringer(t, "encoding/json", "Number"); s != nil {
		out.goName, out.value, out.stringer = "json.Number", encoderFallbackStockJSONNumber, s
		return out
	}
	if s := encoderFallbackStockStringer(t, "encoding/json", "Delim"); s != nil {
		out.goName, out.value, out.stringer = "json.Delim", encoderFallbackStockJSONDelim, s
		return out
	}
	b, _ := t.(*types.Basic)
	if b == nil || b.Info()&types.IsUntyped != 0 || b.Kind() == types.Invalid {
		return out // no arbitrary Stringer, Error, composite, or function rendering
	}
	out.goName = types.Typ[b.Kind()].Name() // aliases byte/rune have canonical dynamic uint8/int32 names
	switch {
	case b.Info()&types.IsInteger != 0 && b.Info()&types.IsUnsigned == 0:
		out.value = encoderFallbackBuiltinSigned
	case b.Info()&types.IsInteger != 0:
		out.value = encoderFallbackBuiltinUnsigned
	case b.Kind() == types.Float32:
		out.value = encoderFallbackBinary32
	case b.Kind() == types.Float64:
		out.value = encoderFallbackBinary64
	case b.Kind() == types.String:
		out.value = encoderFallbackOrdinaryString
	case b.Kind() == types.Bool:
		out.value = encoderFallbackOrdinaryBool
	}
	return out
}

func planClosedEncoderFallback(p *Package, d *closedEncoderGoPanicDomain, possibles []types.Type,
	possibleNil bool) *closedEncoderFallback {
	if d==nil { return nil }
	return planEncoderFallbackAt(p,d.fallback,d.statusSlot,possibles,possibleNil)
}

// Pure physical default-arm partition. The CLI encoder has no Preview
// frame; reuse this exact parser/type partition without constructing
// or inferring a recoverable core panic domain for it.
func planEncoderFallbackAt(p *Package,panicCall *ast.CallExpr,statusSlot *types.Var,
	possibles []types.Type,possibleNil bool) *closedEncoderFallback {
	if p==nil || p.Info==nil || panicCall==nil || statusSlot==nil ||
		!exactRecursiveEmptyInterface(statusSlot.Type()) { return nil }
	info := p.Info
	var parents map[ast.Node]ast.Node
	for _, f := range p.Files {
		candidate := parentNodes(f)
		if candidate[panicCall] != nil {
			parents = candidate
			break
		}
	}
	if parents == nil || encoderDefaultPanic(p, panicCall, parents) != statusSlot {
		return nil
	}
	expr, _ := parents[fixtureOuter(panicCall, parents)].(*ast.ExprStmt)
	if expr == nil {
		return nil
	}
	clause, _ := parents[expr].(*ast.CaseClause)
	if clause == nil || len(clause.List) != 0 {
		return nil
	}
	arms, _ := parents[clause].(*ast.BlockStmt)
	if arms == nil {
		return nil
	}
	sw, _ := parents[arms].(*ast.TypeSwitchStmt)
	if sw == nil || sw.Init != nil || sw.Body != arms {
		return nil
	}
	bind, _ := sw.Assign.(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
		return nil
	}
	assertion, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if assertion == nil || assertion.Type != nil {
		return nil
	}
	source, _ := logicalID(info, assertion.X, false).(*types.Var)
	if source == nil || !exactRecursiveEmptyInterface(source.Type()) {
		return nil
	}
	call := logicalCall(panicCall.Args[0])
	lit := info.Types[call.Args[0]].Value
	if lit == nil || lit.Kind() != constant.String {
		return nil
	}
	format := planEncoderFallbackFormat(constant.StringVal(lit))
	if format == nil {
		return nil
	}
	out := &closedEncoderFallback{switchSite: sw, argument: source, status: statusSlot, formatCall: call,
		panicCall: panicCall, format: format, cases: make(map[types.Type]bool), mayNil: possibleNil}
	for _, n := range sw.Body.List {
		cs, _ := n.(*ast.CaseClause)
		if cs == nil {
			return nil
		}
		for _, e := range cs.List {
			v := info.Types[e]
			if v.IsNil() {
				out.coversNil = true
				continue
			}
			if v.Type == nil || !v.IsType() {
				return nil
			}
			// Dynamic concrete-type partition only. A type case that
			// admits arbitrary implementing values needs a different proof.
			t := types.Unalias(v.Type)
			if _, it := t.Underlying().(*types.Interface); it {
				return nil
			}
			out.cases[t] = true
		}
	}
	out.residualNil = possibleNil && !out.coversNil
	for at, t := range possibles {
		if t == nil {
			return nil // nil interface is deliberately the separate bit
		}
		t = types.Unalias(t)
		if _, it := t.Underlying().(*types.Interface); it {
			return nil
		}
		for _, prior := range possibles[:at] {
			if types.Identical(t, types.Unalias(prior)) {
				return nil
			}
		}
		out.dynamic = append(out.dynamic, t)
		matched := false
		for direct := range out.cases {
			matched = matched || types.Identical(t, direct)
		}
		if !matched {
			out.requiredRows = append(out.requiredRows, encoderFallbackValueRow(t))
		}
	}
	return out
}

// Called only by a coordinator already holding the sealed dynamic owner graph.
// Require one real existing renderer per exact residual identity and kind;
// data precedence, dormant enum variants, and deadness are not inferred by
// this gate. Even an empty residual set must retain the original panic syntax
// and correctly install its terminal ABI under the separately proved phase.
func (p *closedEncoderFallback) readyToRender(
	covers func(*ast.TypeSwitchStmt, *types.Var, []types.Type, bool) bool,
	accepts func(encoderFallbackRow) bool) bool {
	if p == nil || p.residualNil || covers == nil || accepts == nil || p.format == nil ||
		!covers(p.switchSite, p.argument, append([]types.Type(nil), p.dynamic...), p.mayNil) {
		return false
	}
	for _, row := range p.requiredRows {
		if row.value == encoderFallbackUnproved || row.goName == "" || !accepts(row) {
			return false
		}
	}
	return true
}
