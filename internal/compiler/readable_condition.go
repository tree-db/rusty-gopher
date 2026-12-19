package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Rust binding powers for the admitted condition fragment, weak to strong.
// An empty context means use the legacy renderer unconditionally.
type rustConditionPower uint8

const (
	rustWholeCondition rustConditionPower = iota + 1
	rustLogicalOr
	rustLogicalAnd
	rustComparison
	rustCast
	rustPrefix
	rustPostfix
)

type rustConditionStyle struct {
	minimum  rustConditionPower
	inferInt bool
}

func (s rustConditionStyle) enclose(result string, power rustConditionPower) string {
	if s.minimum > power {
		return "(" + result + ")"
	}
	return result
}

func readableConditionBasic(t types.Type, mask types.BasicInfo) bool {
	b, _ := types.Unalias(t).(*types.Basic)
	return b != nil && b.Kind() != types.Uintptr && b.Info()&mask != 0
}

func (e Emitter) readableConditionPower(n *ast.BinaryExpr) rustConditionPower {
	left, right := e.p.Info.TypeOf(n.X), e.p.Info.TypeOf(n.Y)
	ints := readableConditionBasic(left, types.IsInteger) && readableConditionBasic(right, types.IsInteger)
	bools := readableConditionBasic(left, types.IsBoolean) && readableConditionBasic(right, types.IsBoolean)
	switch n.Op {
	case token.LOR:
		if bools {
			return rustLogicalOr
		}
	case token.LAND:
		if bools {
			return rustLogicalAnd
		}
	case token.EQL, token.NEQ:
		if ints || bools {
			return rustComparison
		}
	case token.LSS, token.LEQ, token.GTR, token.GEQ:
		if ints {
			return rustComparison
		}
	case token.ADD, token.SUB, token.MUL, token.QUO, token.REM:
		if ints {
			return rustPostfix
		}
	}
	return 0
}

func (e Emitter) readableConditionLocal(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Parent() == e.p.Type.Scope() || e.c.rustLayout.objects[v] == "" ||
		!readableConditionBasic(v.Type(), types.IsInteger|types.IsBoolean) {
		return nil
	}
	return v
}

// Rust can infer an unsuffixed Go int literal from a peer whose emitted
// value has a definite i64 type, not from a pair of unconstrained literals
// or an opaque lowering. A wrapping result inherits its receiver's type.
func (e Emitter) readableConditionIntAnchor(x ast.Expr) bool {
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		v := e.readableConditionLocal(n)
		return v != nil && v.Type() == types.Typ[types.Int]
	case *ast.BinaryExpr:
		return e.p.Info.TypeOf(n) == types.Typ[types.Int] &&
			e.readableConditionPower(n) == rustPostfix && e.readableConditionIntAnchor(n.X)
	}
	return false
}

// A regular translated function yields an ordinary Rust call expression.
// Special receiver/adapter/test-helper calls are opaque to this renderer.
func (e Emitter) readableConditionCall(n *ast.CallExpr) bool {
	if n.Ellipsis.IsValid() {
		return false
	}
	info := e.p.Info
	var fn *types.Func
	switch f := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		fn, _ = info.ObjectOf(f).(*types.Func)
	case *ast.SelectorExpr:
		if info.Selections[f] == nil {
			fn, _ = info.ObjectOf(f.Sel).(*types.Func)
		}
	}
	if fn == nil || fn.Pkg() == nil || e.c.pkgs[fn.Pkg().Path()] == nil ||
		e.c.testHelpers[fn] != nil || e.c.testRoots[fn] {
		return false
	}
	sig := fn.Type().(*types.Signature)
	return sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == len(n.Args) && sig.Results().Len() == 1 &&
		readableConditionBasic(sig.Results().At(0).Type(), types.IsInteger|types.IsBoolean)
}

func (e Emitter) readableConditionOperand(x ast.Expr, want types.Type, s rustConditionStyle) string {
	inner := ast.Unparen(x)
	info := e.p.Info
	if v := info.Types[inner].Value; v != nil && (v.Kind() == constant.Int || v.Kind() == constant.Bool) ||
		e.readableConditionLocal(inner) != nil {
		return e.evalAt(inner, want, s)
	}
	switch n := inner.(type) {
	case *ast.BinaryExpr:
		if e.readableConditionPower(n) != 0 {
			return e.evalAt(n, want, s)
		}
	case *ast.CallExpr:
		if e.readableConditionCall(n) || (len(n.Args) == 1 && info.Types[n.Fun].IsType() &&
			readableConditionBasic(info.TypeOf(n), types.IsInteger) &&
			readableConditionBasic(info.TypeOf(n.Args[0]), types.IsInteger)) {
			return e.evalAt(n, want, s)
		}
	case *ast.UnaryExpr:
		t := info.TypeOf(n)
		if n.Op == token.NOT && readableConditionBasic(t, types.IsBoolean) ||
			(n.Op == token.ADD || n.Op == token.SUB || n.Op == token.XOR) && readableConditionBasic(t, types.IsInteger) {
			return e.evalAt(n, want, s)
		}
	}
	// No guessed precedence for the thousands of other Rust templates.
	// A whole condition/method argument consumes the entire expression.
	return s.enclose(e.eval(x, want), rustWholeCondition)
}

func (e Emitter) evalReadableCondition(x ast.Expr) string {
	if e.c.rustLayout != nil {
		return e.readableConditionOperand(x, nil, rustConditionStyle{minimum: rustWholeCondition})
	}
	return e.eval(x, nil)
}
