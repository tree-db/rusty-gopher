package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"runtime"
	"strings"
	"testing"
)

func TestNativeStockIEEEDirectCallsKeepExactTypedOwnersAndOrder(t *testing.T) {
	const src = `package probe
import stock "math"
func a(x float64) (float64, int) { return stock.Frexp(x) }
func b(x float64) (float64, float64) { return (stock.Modf)(x) }
func c(x float64, e int) float64 { return stock.Ldexp(x, e) }
func d(x, y float64) float64 {
	if stock.IsNaN(y) { return x }
	return stock.Copysign(x, y)
}
func fromRemainder(x, y float64) float64 {
	z := stock.Remainder(x, y)
	if z == 0 { return stock.Copysign(z, x) }
	return z
}
func wrongRemainder(x, y float64) float64 {
	z := stock.Remainder(y, 1)
	if z == 0 { return stock.Copysign(z, x) }
	return z
}
func unownedNaNSign(x, y float64) float64 { return stock.Copysign(x, y/y) }
func unaryNaN(x float64) float64 {
	y := stock.NaN()
	return stock.Copysign(x, -y)
}
func nestedSignedZero(x float64) float64 {
	z := stock.Copysign(0, -1)
	return stock.Copysign(x, z)
}
func unaryArithmetic(x, y float64) float64 { return stock.Copysign(x, -(y/y)) }
func nestedUnknown(x, y float64) float64 { return stock.Copysign(x, stock.Copysign(stock.NaN(), y)) }
func gotoSign(x, y float64) float64 {
	if x == 0 { goto use }
	if stock.IsNaN(y) { return x }
use:
	return stock.Copysign(x, y)
}
func relay(x float64) (float64, int) { return a(x) }
func logarithm(x float64) float64 { return stock.Log(x) }
func unrelated(x float64) float64 { return stock.Floor(x) }
func indirect(x float64) (float64, int) { op := stock.Frexp; return op(x) }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "native.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/ieee"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardMathPredicates: true,
		heapProfileName: heapMode, heapGoRoot: runtime.GOROOT()}
	stock := pkg.Imports()[0]
	checked := &preparedNativeStockIEEE{compiler: c, goRoot: c.heapGoRoot, stock: stock, logReady: true}
	if runtime.Version() == "go1.26.3" && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		c.collectNativeStockIEEE()
		if c.nativeStockIEEE == nil || len(c.nativeStockIEEE.orderCalls) != 10 {
			t.Fatal("stock proof or exact per-site/direct-relay order closure lost")
		}
		checked = c.nativeStockIEEE
	}
	initialIndex := checked.signProofs[p]
	expected := map[string]string{
		"a": "frexp", "b": "modf", "c": "ldexp", "d": "copysign", "fromRemainder": "copysign",
		"unaryNaN": "copysign", "nestedSignedZero": "copysign", "logarithm": "log_amd64",
	}
	seen := 0
	for _, node := range file.Decls {
		d, ok := node.(*ast.FuncDecl)
		if !ok {
			continue
		}
		var call *ast.CallExpr
		ast.Inspect(d.Body, func(n ast.Node) bool {
			if ret, ok := n.(*ast.ReturnStmt); ok {
				if a, ok := ret.Results[0].(*ast.CallExpr); ok && call == nil {
					call = a
				}
			}
			return true
		})
		if call == nil {
			t.Fatalf("missing test call: %s", d.Name.Name)
		}
		fn, got := checked.direct(c, p, call)
		if want := expected[d.Name.Name]; got != want {
			t.Fatalf("%s classified as %q, want %q", d.Name.Name, got, want)
		}
		if c.nativeStockIEEE != nil && checked.orders(call) != (got != "" || d.Name.Name == "relay") {
			t.Fatalf("%s has incorrect order tracking", d.Name.Name)
		}
		if got != "" {
			if fn.Pkg() != stock || checked.operation(c, fn) != got {
				t.Fatal("direct calls and retained-value owners diverged")
			}
			fake := types.NewFunc(fn.Pos(), stock, fn.Name(), fn.Type().(*types.Signature))
			if checked.operation(c, fake) != "" {
				t.Fatal("noncanonical object received native math")
			}
			if got == "copysign" && checked.renderFunction(Emitter{c: c, p: p}, fn) != "" {
				t.Fatal("a direct sign proof must not authorize separately retained Copysign")
			}
			module := "go_ieee_scalar"
			if got == "log_amd64" {
				module = "go_native_log"
			}
			want := "crate::" + module + "::" + got + "(_g_ieee_first"
			made := checked.renderDirect(Emitter{c: c, p: p}, call)
			if !strings.Contains(made, want) || strings.Count(made, "let _g_ieee_first") != 1 {
				t.Fatalf("%s native Rust staging: %s", d.Name.Name, made)
			}
		}
		seen++
	}
	if seen != 16 {
		t.Fatalf("checked %d functions or indirect cases, want 16", seen)
	}
	if len(checked.signProofs) != 1 || checked.signProofs[p] == nil ||
		initialIndex != nil && initialIndex != checked.signProofs[p] {
		t.Fatal("typed discovery and repeated emission did not reuse the same package sign index")
	}
}
