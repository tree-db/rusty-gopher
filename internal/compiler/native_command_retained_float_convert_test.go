package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestNativeRetainedFloatConversionRequiresSameDecimalAndCarrier(t *testing.T) {
	p := startupStrconvTestPackage(t, `package ordinary
import (
	num "math/big"
	sc "strconv"
	m "math"
)
func value(v any) (float64, bool) {
	switch v := v.(type) {
	case int:
		return float64(v), true
	case float64:
		return v, true
	case *num.Int:
		return huge(v), true
	default:
		return 0.0, false
	}
}
func huge(v *num.Int) float64 {
	if v.IsInt64() {
		return float64(v.Int64())
	}
	if f, e := sc.ParseFloat(v.String(), 64); e == nil {
		return f
	}
	return m.Inf(v.Sign())
}
`)
	p.ImportPath = p.Type.Path()
	c := &Compiler{
		pkgs: map[string]*Package{p.ImportPath: p}, stockBigInt: true, standardLiteralStrconv: true,
		heapProfileName: heapMode, heapGoRoot: t.TempDir(), heapClasses: "test typed metadata",
	}
	var intPtr types.Type
	for _, pkg := range p.Type.Imports() {
		if ptr := stockBigIntPointer(pkg); ptr != nil {
			intPtr = ptr
		}
	}
	fn, _ := p.Type.Scope().Lookup("value").(*types.Func)
	facts := map[*ast.CallExpr]nativeBigIntCallProof{}
	var sign *ast.CallExpr
	for n := range ast.Preorder(p.Files[0]) {
		call, _ := n.(*ast.CallExpr)
		if call == nil {
			continue
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		s := p.Info.Selections[sel]
		if s == nil || !types.Identical(s.Recv(), intPtr) {
			continue
		}
		m, _ := s.Obj().(*types.Func)
		if m == nil || stockBigIntPointer(m.Pkg()) == nil {
			t.Fatal("test source lost its canonical receiver")
		}
		facts[call] = nativeBigIntCallProof{pkg: p, provider: m.Pkg(), target: m}
		if m.Name() == "Sign" {
			sign = call
		}
	}
	program := checkNativeBigIntProgram(c, []*Package{p}, facts)
	if program == nil || sign == nil || len(program.calls) != 4 {
		t.Fatal("missing the expected typed native Int reads")
	}
	native := &preparedNativeBigIntProgram{program: program, goRoot: c.heapGoRoot}
	numbers := &preparedNativeCommandNumbers{compiler: c, corePkg: p, native: native}
	payload := c.prepareOrdinaryAnyPayloads(p, intPtr, false)
	direct := func(pkg *Package, call *ast.CallExpr, stock *types.Func) bool {
		return pkg == p && stock == retainedSignStockCall(p, call, "math", "Inf", 1) &&
			externalMathGoSignature(stock, []types.BasicKind{types.Int}, types.Float64)
	}
	q := c.prepareNativeCommandRetainedFloatConversion(numbers, fn, payload, direct)
	if !q.ownsConvert(p, fn) || len(q.decimal.sites()) != 1 || c.nativeBigInt != nil ||
		c.ordinaryBigIntDecimalParse != nil || c.closedPackageInit != nil {
		t.Fatal("expected one exact prospective converter without installation")
	}
	if c.prepareNativeCommandRetainedFloatConversion(numbers, fn, payload,
		func(*Package, *ast.CallExpr, *types.Func) bool { return false }) != nil {
		t.Fatal("unowned original overflow fallback must refuse")
	}
	if c.prepareNativeCommandRetainedFloatConversion(numbers, fn, nil, direct) != nil {
		t.Fatal("the converter never supplies a production Any role")
	}
	delete(program.calls, sign)
	if c.prepareNativeCommandRetainedFloatConversion(numbers, fn, payload, direct) != nil {
		t.Fatal("missing exact Sign call must not borrow the independent ParseFloat proof")
	}
}
