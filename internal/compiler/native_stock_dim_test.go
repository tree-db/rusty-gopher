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
