package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

type nativeASCIIRuneTable [128]byte

// Prove a captureless advanced scalar callback from the complete body.
// All admitted branches lie in ASCII; the fallback returns the original
// rune unchanged. The native table is a compile-time code representation,
// not a prediction of the caller's input, and Map still sees live bytes.
func nativeASCIIRuneMapTable(p *Package, f *ast.FuncLit) (nativeASCIIRuneTable, bool) {
	var table nativeASCIIRuneTable
	if f == nil || f.Body == nil || len(f.Body.List) != 2 {
		return table, false
	}
	sig, _ := p.Info.TypeOf(f).(*types.Signature)
	r := types.Typ[types.Int32]
	if sig == nil || !exactCallSignatureTypes(sig, []types.Type{r}, []types.Type{r}) {
		return table, false
	}
	formal := sig.Params().At(0)
	read := func(x ast.Expr) bool {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return id != nil && p.Info.Uses[id] == formal
	}
	plain, _ := f.Body.List[1].(*ast.ReturnStmt)
	if plain == nil || len(plain.Results) != 1 || !read(plain.Results[0]) {
		return table, false
	}
	type arm struct {
		when ast.Expr
		out  ast.Expr
	}
	var arms []arm
	caseArm := func(cond ast.Expr, list []ast.Stmt) bool {
		if len(list) != 1 || cond == nil {
			return false
		}
		ret, _ := list[0].(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 1 {
			return false
		}
		arms = append(arms, arm{cond, ret.Results[0]})
		return true
	}
	switch shape := f.Body.List[0].(type) {
	case *ast.IfStmt:
		if shape.Init != nil || shape.Else != nil || shape.Body == nil || !caseArm(shape.Cond, shape.Body.List) {
			return table, false
		}
	case *ast.SwitchStmt:
		if shape.Init != nil || shape.Tag != nil || shape.Body == nil ||
			len(shape.Body.List) == 0 || len(shape.Body.List) > 8 {
			return table, false
		}
		for _, st := range shape.Body.List {
			clause, _ := st.(*ast.CaseClause)
			if clause == nil || len(clause.List) != 1 || !caseArm(clause.List[0], clause.Body) {
				return table, false
			}
		}
	default:
		return table, false
	}
	for n := range table {
		table[n] = byte(n)
	}
	var seen [128]bool
	for _, a := range arms {
		lo, hi, ok := nativeASCIIRuneRange(p, a.when, read)
		if !ok {
			return table, false
		}
		for i := lo; i <= hi; i++ {
			value, good := nativeASCIIRuneExpr(p, a.out, read, i, 12)
			if !good || value < 0 || value >= 128 || seen[i] {
				return table, false
			}
			seen[i], table[i] = true, byte(value)
		}
	}
	return table, true
}

func nativeASCIIRuneRange(p *Package, expr ast.Expr, read func(ast.Expr) bool) (int64, int64, bool) {
	parts, _ := ast.Unparen(expr).(*ast.BinaryExpr)
	if parts == nil || parts.Op != token.LAND {
		return 0, 0, false
	}
	low, _ := ast.Unparen(parts.X).(*ast.BinaryExpr)
	high, _ := ast.Unparen(parts.Y).(*ast.BinaryExpr)
	if low == nil || high == nil {
		return 0, 0, false
	}
	var loSide, hiSide ast.Expr
	if low.Op == token.LEQ && read(low.Y) {
		loSide = low.X
	} else if low.Op == token.GEQ && read(low.X) {
		loSide = low.Y
	}
	if high.Op == token.LEQ && read(high.X) {
		hiSide = high.Y
	} else if high.Op == token.GEQ && read(high.Y) {
		hiSide = high.X
	}
	lo, a := nativeASCIIRuneConstant(p, loSide)
	hi, b := nativeASCIIRuneConstant(p, hiSide)
	return lo, hi, a && b && 0 <= lo && lo <= hi && hi < 128
}

// A tiny total checked evaluator for the callback body, not for Map's
// source string. Keep int32 overflow, variable denominators, external
// function calls and all effects out of this permission.
func nativeASCIIRuneExpr(p *Package, x ast.Expr, read func(ast.Expr) bool, input int64, budget int) (int64, bool) {
	if x == nil || budget <= 0 {
		return 0, false
	}
	if k, ok := nativeASCIIRuneConstant(p, x); ok {
		return k, true
	}
	if read(x) {
		return input, true
	}
	op, _ := ast.Unparen(x).(*ast.BinaryExpr)
	if op == nil || !types.Identical(p.Info.TypeOf(op), types.Typ[types.Int32]) {
		return 0, false
	}
	l, a := nativeASCIIRuneExpr(p, op.X, read, input, budget-1)
	r, b := nativeASCIIRuneExpr(p, op.Y, read, input, budget-1)
	if !a || !b {
		return 0, false
	}
	var z int64
	switch op.Op {
	case token.ADD:
		z = l + r
	case token.SUB:
		z = l - r
	case token.REM:
		if k, fixed := nativeASCIIRuneConstant(p, op.Y); !fixed || k <= 0 {
			return 0, false
		}
		z = l % r
	default:
		return 0, false
	}
	return z, -65536 <= z && z <= 65536
}

func nativeASCIIRuneConstant(p *Package, x ast.Expr) (int64, bool) {
	if x == nil {
		return 0, false
	}
	v := p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	k, ok := constant.Int64Val(v)
	return k, ok && -65536 <= k && k <= 65536
}

func renderNativeASCIIRuneMapCall(source, table string) string {
	return "crate::go_native_ascii_rune_map::map(" + source + ", " + table +
		").expect(\"outside the supported native string allocation envelope\")"
}

func pinnedNativeASCIIRuneMapUTF8(root string) bool {
	return filepath.IsAbs(root) && pinnedNativeStockMathFiles(filepath.Join(root, "src", "unicode", "utf8"),
		map[string]nativeStockMathSourcePin{"utf8.go": {17440, "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"}})
}

//go:embed runtime/go_native_ascii_rune_map.rs
var nativeASCIIRuneMapRuntime []byte

func (c *Compiler) emitNativeASCIIRuneMapModule(top *strings.Builder, testOnly bool) {
	if testOnly {
		top.WriteString("#[cfg(test)]\n")
	}
	top.WriteString("mod go_native_ascii_rune_map;\n")
	c.files["src/go_native_ascii_rune_map.rs"] = nativeASCIIRuneMapRuntime
	c.emitGo1263Licenses()
}
