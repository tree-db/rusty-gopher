package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNativeStockTrigRecognizesOnlyCanonicalExactStockFunction(t *testing.T) {
	stock, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{standardMathPredicates: true, heapProfileName: heapMode, heapGoRoot: "/pinned-go"}
	p := &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: stock}
	for _, name := range []string{"Sin", "Cos", "Tan", "Sincos", "Asin", "Acos", "Atan"} {
		f, _ := stock.Scope().Lookup(name).(*types.Func)
		if p.operation(c, f) == "" || p.expression(c, f, []string{"x"}) == "" ||
			p.expression(c, f, []string{"x", "y"}) != "" {
			t.Fatalf("wrong exact stock dispatch for %s", name)
		}
		// Even a same-spelling signed function in the canonical package
		// is not its lexical scope object's actual exported declaration.
		shadow := types.NewFunc(token.NoPos, stock, name, f.Type().(*types.Signature))
		if p.operation(c, shadow) != "" {
			t.Fatalf("same-spelling function is not the stock declaration: %s", name)
		}
	}
	a2 := stock.Scope().Lookup("Atan2").(*types.Func)
	if p.expression(c, a2, []string{"y", "x"}) == "" || p.expression(c, a2, []string{"x"}) != "" {
		t.Fatal("Atan2 must retain both original native arguments")
	}
	as := stock.Scope().Lookup("Asinh").(*types.Func)
	if p.operation(c, as) != "" {
		t.Fatal("trig receipt must not certify a related transcendental")
	}
	c.heapGoRoot = "/different-go"
	if p.operation(c, stock.Scope().Lookup("Sin").(*types.Func)) != "" {
		t.Fatal("stock provider must stay tied to one exact Go source root")
	}
}

func TestNativeStockTrigOrderPropagatesOnlyThroughTypedDirectRelays(t *testing.T) {
	const src = `package probe
import stock "math"
func leaf(x float64) float64 { return (stock.Sin)(x) }
func relay(x float64) float64 { return leaf(x) }
func again(x float64) float64 { return relay(x) }
func Floor(x float64) float64 { return x }
func unowned(x float64) float64 { return Floor(x) }
func indirect(x float64) float64 { op := stock.Sin; return op(x) }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "trig.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/trig"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, standardMathPredicates: true,
		heapProfileName: heapMode, heapGoRoot: "/pinned-go"}
	q := &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: pkg.Imports()[0]}
	q.collectDirectOrder(c)
	c.nativeStockTrig = q
	e := Emitter{c: c, p: p}
	want := map[string]bool{"leaf": true, "relay": true, "again": true, "unowned": false, "indirect": false}
	seen := 0
	for _, node := range file.Decls {
		decl, ok := node.(*ast.FuncDecl)
		if !ok {
			continue
		}
		expected, keep := want[decl.Name.Name]
		if !keep {
			continue
		}
		ret := decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
		call := ret.Results[0].(*ast.CallExpr)
		if q.orders(call) != expected || e.exactMathOrderCall(call) != expected {
			t.Fatalf("%s exact enclosing operand check = %t, want %t", decl.Name.Name, q.orders(call), expected)
		}
		seen++
	}
	if seen != len(want) || len(q.orderCalls) != 3 {
		t.Fatalf("checked %d declarations and %d live order sites", seen, len(q.orderCalls))
	}
}
