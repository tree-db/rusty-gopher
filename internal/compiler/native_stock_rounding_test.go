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

func TestNativeStockRoundingExactTypedDirectSites(t *testing.T) {
	const src = `package scalarround
import stock "math"
func a(x float64) float64 { return stock.Ceil(x) }
func b(x float64) float64 { return (stock.Round)(x) }
func c(x float64) float64 { return stock.RoundToEven(x) }
func d(x float64) float64 { return stock.Trunc(x) }
func follow(x float64) float64 { return a(x) }
func unrelated(x float64) float64 { return stock.Floor(x) }
func escaped(x float64) float64 { leaf := stock.Round; return leaf(x) }
`
	const path = "example.invalid/native-round"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "round.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardMathPredicates: true,
		heapGoRoot: runtime.GOROOT()}
	c.collectNativeStockRounding()
	if c.nativeStockRound != nil {
		t.Fatal("ordinary graph gained the optional native rounding provider")
	}
	c.heapProfileName = heapMode
	if runtime.Version() == "go1.26.3" && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		c.collectNativeStockRounding()
		if c.nativeStockRound == nil || len(c.nativeStockRound.calls) != 4 {
			t.Fatal("the stock source or the four checked direct sites changed")
		}
	}
	want := map[string]string{"a": "ceil", "b": "round", "c": "round_to_even", "d": "trunc"}
	all := 0
	for _, node := range file.Decls {
		decl, ok := node.(*ast.FuncDecl)
		if !ok {
			continue
		}
		all++
		ret := decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
		call := ret.Results[0].(*ast.CallExpr)
		fn := c.standardImportedFunc(p, call)
		op := nativeStockRoundSignature(fn)
		if op != want[decl.Name.Name] {
			t.Fatalf("%s classified as %q, want %q", decl.Name.Name, op, want[decl.Name.Name])
		}
		if op != "" {
			fake := types.NewFunc(fn.Pos(), fn.Pkg(), fn.Name(), fn.Type().(*types.Signature))
			if nativeStockRoundSignature(fake) != "" {
				t.Fatal("noncanonical declaration gained a stock runtime")
			}
		}
		q := c.nativeStockRound
		if q == nil {
			continue
		}
		own, which := q.direct(c, p, call)
		if which != op || op != "" && own != fn {
			t.Fatal("rendering lost the physical typed site")
		}
		copyOfPackage := *p
		if _, which := q.direct(c, &copyOfPackage, call); which != "" {
			t.Fatal("rendering took an unrelated package owner")
		}
		if op != "" {
			e := Emitter{c: c, p: p}
			out := e.emitNativeStockRounding(call)
			prefix := "crate::go_native_rounding::" + op + "("
			if !strings.HasPrefix(out, prefix) || strings.Count(out, prefix) != 1 ||
				!c.exactFloatMath[fn.Name()] {
				t.Fatalf("%s current Rust staging: %s", decl.Name.Name, out)
			}
		}
	}
	if all != 7 {
		t.Fatalf("checked %d direct and indirect contours, want 7", all)
	}
}
