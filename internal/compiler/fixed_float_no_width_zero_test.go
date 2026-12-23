package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestFixedFloatWithNoWidthIgnoresZeroPaddingOnly(t *testing.T) {
	e := Emitter{}
	for _, item := range []struct {
		format    string
		precision int
	}{
		{"%.0f", 0},
		{"%0.0f", 0},
		{"%0.4f", 4},
		{"%0.32f", 32},
	} {
		d, issue := readFormatDirective(item.format, 1, false)
		end, ok := e.exampleFixedFloatPrecision(item.format, 1, types.Typ[types.Float64])
		if issue != "" || d.verb != 'f' || d.precision != item.precision ||
			d.end != len(item.format)-1 || !ok || end != d.end {
			t.Errorf("%s didn't use the existing exact fixed binary64 serializer: %+v %s", item.format, d, issue)
		}
		if _, ok := e.exampleFixedFloatPrecision(item.format, 1, types.Typ[types.Int32]); ok {
			t.Errorf("%s authorized mismatched builtin int32", item.format)
		}
	}
	for _, form := range []string{"%06.4f", "%+0.4f", "%0.*f", "%0.33f", "%0.4x", "%0."} {
		if _, ok := e.exampleFixedFloatPrecision(form, 1, types.Typ[types.Float64]); ok {
			t.Errorf("admitted width, other flags, unsupported precision, or verb %s", form)
		}
	}
}

func TestBuiltinInt32ToBinary64UsesExactSignedWidening(t *testing.T) {
	const src = "package numeric; func widen(v int32) float64 { return float64(v) }"
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "numeric.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := (&types.Config{}).Check("example.invalid/numeric", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	p := &Package{Info: info}
	call := f.Decls[0].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	if typedStockFloatCast(p, call) != plainSigned32ToFloat {
		t.Fatal("exact signed widening was not distinguished from defined-type diagnostic conversion")
	}
}
