package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"runtime"
	"testing"
)

func TestNativeStockDimRequiresItsPhysicalTypeOwner(t *testing.T) {
	files := token.NewFileSet()
	f, err := parser.ParseFile(files, "dim_probe.go", `package probe
import m "math"
func call(x, y float64) float64 { return m.Dim(x, y) }
func wrong(x, y float64) float64 { return m.Max(x, y) }
func value() func(float64, float64) float64 { return m.Dim }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}}
	conf := types.Config{Importer: importer.Default()}
	const path = "example.invalid/dim-probe"
	pkg, err := conf.Check(path, files, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: files, heapProfileName: heapMode, heapGoRoot: "/physical-stock-probe", standardMathPredicates: true,
		pkgs: map[string]*Package{path: p}}
	dim := f.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	bad := f.Decls[2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	stock := pkg.Imports()[0]
	fn := stock.Scope().Lookup("Dim").(*types.Func)
	q := &preparedNativeStockDim{compiler: c, goRoot: c.heapGoRoot, stock: stock,
		calls: map[*ast.CallExpr]nativeDimSite{dim: {pkg: p, function: fn}}}
	if !q.direct(c, p, dim) || q.direct(c, p, bad) || q.direct(&Compiler{}, p, dim) ||
		q.direct(c, p, &ast.CallExpr{Fun: dim.Fun, Args: dim.Args}) ||
		q.ownsFunction(c, stock.Scope().Lookup("Max").(*types.Func)) ||
		q.ownsFunction(c, types.NewFunc(token.NoPos, stock, "Dim", fn.Type().(*types.Signature))) ||
		q.used || c.usesFloat {
		t.Fatal("Dim must bind the specific stock object and exact original call only")
	}
	if c.prepareNativeStockDim(stock) != nil {
		t.Fatal("an unpinned Go root gained a Dim provider")
	}
	if runtime.Version() == "go1.26.3" && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		c.heapGoRoot = runtime.GOROOT()
		c.collectNativeStockDim()
		if c.nativeStockDim == nil || len(c.nativeStockDim.calls) != 1 || !c.nativeStockDim.direct(c, p, dim) {
			t.Fatal("the actual Go release failed its Dim source pins or the exact call census")
		}
	}
}

func TestNativeStockDimOrderKeepsTestOnlyAdapterOutOfDisjointProduction(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("uses the pinned stock Dim backend")
	}
	const prodSrc = `package store
func ordinary(values []int) int { return values[0] }
func isolated(values []int, d int) int { return ordinary(values) + 10/d }
`
	const testSrc = `package store_test
import stock "math"
func selected(values []int) int { return int(stock.Dim(float64(values[0]), 2)) }
func relay(values []int) int { return selected(values) }
func connected(values []int, d int) int { return relay(values) + 10/d }
func unresolved(callback func() int, d int) int { return callback() + 10/d }
func ordinary(values []int) int { return values[0] }
func direct(values []int, d int) float64 {
	return stock.Dim(float64(10/d), float64(ordinary(values)))
}
`
	fs := token.NewFileSet()
	check := func(path, name, src string) *Package {
		t.Helper()
		f, err := parser.ParseFile(fs, name, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		conf := types.Config{Importer: importer.Default()}
		pkg, err := conf.Check(path, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg,
			Info: info, Files: []*ast.File{f}}
	}
	prod := check("example.invalid/store", "store.go", prodSrc)
	tests := check("example.invalid/store_test", "store_test.go", testSrc)
	tests.ForTest = prod.ImportPath
	c := &Compiler{fs: fs, heapProfileName: heapMode, heapGoRoot: runtime.GOROOT(), standardMathPredicates: true,
		pkgs: map[string]*Package{prod.ImportPath: prod, tests.ImportPath: tests},
		testOnly: map[string]bool{tests.ImportPath: true}}
	c.collectNativeStockDim()
	if c.nativeStockDim == nil || len(c.nativeStockDim.calls) != 2 {
		t.Fatal("expected exactly the two real test-only Dim sites")
	}
	run := func(f func()) (detail any) {
		defer func() { detail = recover() }()
		f()
		return nil
	}
	e := Emitter{c: c, p: prod}
	body := prod.Files[0].Decls[1].(*ast.FuncDecl).Body
	expr := body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
	_, effect := e.orderCallKind(expr.X.(*ast.CallExpr))
	if !effect || e.goOperandOrder(expr.Y).trap == nil {
		t.Fatal("disconnected production case lacks an actual effect and possible panic")
	}
	if v := run(func() { e.checkMapOrder(body) }); v != nil {
		t.Fatalf("test-only Dim changed unrelated production: %#v", v)
	}
	e = Emitter{c: c, p: tests, test: true}
	for _, decl := range tests.Files[0].Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		switch d.Name.Name {
		case "connected", "unresolved", "direct":
			result := run(func() {
				if d.Name.Name == "direct" {
					call := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
					if out := e.emitNativeStockDim(call); out == "" {
						t.Fatal("the direct control did not reach the native Dim lowering")
					}
				} else {
					e.checkMapOrder(d.Body)
				}
			})
			reject, ok := result.(Reject)
			if !ok || reject.Detail != nativeStockDimOrder {
				t.Fatalf("%s lost its Dim order check: %#v", d.Name.Name, result)
			}
		}
	}
}
