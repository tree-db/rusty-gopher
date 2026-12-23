package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestRetainedCopysignSourceFollowsTheOriginalSecondConversion(t *testing.T) {
	const fixture = `package sample
import (
	"math"
	"math/big"
	"strconv"
)
type function struct { argc int; iter bool; callback func(any, []any) any }
type func0TypeError struct { name string; datum any }
func (e *func0TypeError) Error() string { return e.name }
func argFunc2(f func(any,any,any)any) function {
	return function{4,false,func(v any,xs []any)any{return f(v,xs[0],xs[1])}}
}
func mathFunc2(name string, f func(_, _ float64) float64) function {
	return argFunc2(func(_, x, y any) any {
		l, ok := toFloat(x)
		if !ok {
			return &func0TypeError{name, x}
		}
		r, ok := toFloat(y)
		if !ok {
			return &func0TypeError{name, y}
		}
		return f(l, r)
	})
}


func toFloat(x any) (float64, bool) {
	switch x := x.(type) {
	case int:
		return float64(x), true
	case float64:
		return x, true
	case *big.Int:
		return bigToFloat(x), true
	default:
		return 0.0, false
	}
}

func bigToFloat(x *big.Int) float64 {
	if x.IsInt64() {
		return float64(x.Int64())
	}
	if f, err := strconv.ParseFloat(x.String(), 64); err == nil {
		return f
	}
	return math.Inf(x.Sign())
}

var rows = map[string]function{"copy": mathFunc2("copy", math.Copysign)}
`
	check := func(t *testing.T, src string) *retainedCopysignSource {
		t.Helper()
		const path = "example.invalid/retained-copy-sign"
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "numeric.go", src, parser.SkipObjectResolution)
		if err != nil { t.Fatal(err) }
		info := &types.Info{
			Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Implicits: map[ast.Node]types.Object{},
		}
		pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
		if err != nil { t.Fatal(err) }
		p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
		st := pkg.Scope()
		imported := checkedInitImport(p, file.Imports[0])
		q := prepareOrdinaryRetainedNumeric(p, st.Lookup("function").Type().(*types.Named),
			st.Lookup("toFloat").(*types.Func), st.Lookup("func0TypeError").Type().(*types.Named), imported.Imported())
		shape := q.inspectRetainedCopysignSource(p, file, file.Imports[0])
		if shape != nil {
			if shape.file != file || shape.spec != file.Imports[0] || shape.pkg != p ||
				shape.convert == nil || shape.big == nil || shape.f64copy == nil ||
				!retainedSignBinding(info, shape.project.Args[0], shape.right) ||
				!retainedSignBinding(info, shape.wrapper.invoke.Args[1], shape.converted) {
				t.Fatal("the actual second raw operand and copy case were not retained")
			}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardMathPredicates: true,
				heapProfileName: heapMode, heapGoRoot: "/verified-test-shape"}
			stock := &preparedNativeStockIEEE{compiler: c, stock: imported.Imported(), goRoot: c.heapGoRoot}
			describe := shape.describeStockCopysignKernel(c, stock, p, file, shape.spec, shape.selector,
				shape.stock, "left", "right")
			if describe != "crate::go_ieee_scalar::copysign(left, right)" ||
				c.nativeStockIEEE != nil || stock.used || len(c.exactFloatMath) != 0 ||
				shape.describeStockCopysignKernel(c, stock, p, file, shape.spec, &ast.SelectorExpr{},
					shape.stock, "left", "right") != "" {
				t.Fatal("the pure signed kernel description must be exact, unmapped for peers, and not mark usage")
			}
			if q.inspectRetainedCopysignSource(p, file, &ast.ImportSpec{Path: file.Imports[0].Path}) != nil ||
				q.withVerifiedNumericalProviders(nil, nil, nil) != nil {
				t.Fatal("copysign source contour must not be mistaken for imported identity or runtime permission")
			}
		}
		return shape
	}
	if check(t, fixture) == nil {
		t.Fatal("the original-shaped typed conversion corridor must be recognized")
	}
	for _, row := range []struct{ name, before, after string }{
		{"different native function", "math.Copysign", "math.Nextafter"},
		{"inverts the observed NaN sign", "case float64:\n\t\treturn x, true", "case float64:\n\t\treturn -x, true"},
		{"wrong converted operand", "return f(l, r)", "return f(r, l)"},
		{"narrows the BigInt conversion", "ParseFloat(x.String(), 64)", "ParseFloat(x.String(), 32)"},
		{"wrong infinity sign", "math.Inf(x.Sign())", "math.Inf(1)"},
	} {
		t.Run(row.name, func(t *testing.T) {
			modified := strings.Replace(fixture, row.before, row.after, 1)
			if modified == fixture || check(t, modified) != nil {
				t.Fatal("changed producer or right operand crossed the typed transfer boundary")
			}
		})
	}
}
