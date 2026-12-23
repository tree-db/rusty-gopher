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

func TestNativeStockModFMAExactTypedDirectSites(t *testing.T) {
	const src = `package mix
import stock "math"
func m(x, y float64) float64 { return stock.Mod(x, y) }
func f(x, y, z float64) float64 { return (stock.FMA)(x, y, z) }
func unrelated(x, y float64) float64 { return stock.Remainder(x, y) }
func retained(x, y, z float64) float64 { leaf := stock.FMA; return leaf(x, y, z) }
`
	const path = "example.invalid/native-mod-fma"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "mix.go", src, parser.SkipObjectResolution)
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
	c.collectNativeStockModFMA()
	if c.nativeStockModFMA != nil {
		t.Fatal("default graph gained the optional Mod/FMA provider")
	}
	c.heapProfileName = heapMode
	if runtime.Version() == "go1.26.3" && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		c.collectNativeStockModFMA()
		if c.nativeStockModFMA == nil || len(c.nativeStockModFMA.calls) != 2 {
			t.Fatal("the installed stock source or two typed direct sites changed")
		}
	}
	want := map[string]string{"m": "modulo", "f": "fma"}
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
		op, known := nativeModFMASignature(fn)
		if known != (want[decl.Name.Name] != "") || op.rustName != want[decl.Name.Name] {
			t.Fatalf("%s classified as %q", decl.Name.Name, op.rustName)
		}
		if known {
			fake := types.NewFunc(fn.Pos(), fn.Pkg(), fn.Name(), fn.Type().(*types.Signature))
			if _, ok := nativeModFMASignature(fake); ok {
				t.Fatal("noncanonical declaration gained the stock math provider")
			}
		}
		q := c.nativeStockModFMA
		if q == nil {
			continue
		}
		if claimed, ok := q.direct(c, p, call); ok != known || claimed != op {
			t.Fatal("lowering lost the checked physical use")
		}
		copyOfPackage := *p
		if _, ok := q.direct(c, &copyOfPackage, call); ok {
			t.Fatal("lowering accepted an unrelated checked package")
		}
		if known {
			e := Emitter{c: c, p: p}
			out := e.emitNativeStockModFMA(call)
			prefix := "crate::go_native_mod_fma::" + op.rustName + "("
			if !strings.HasPrefix(out, prefix) || strings.Count(out, prefix) != 1 ||
				strings.Count(out, ", ") != op.arity-1 || !c.exactFloatMath[fn.Name()] {
				t.Fatalf("%s wrong lowering: %s", decl.Name.Name, out)
			}
		}
	}
	if all != 4 {
		t.Fatalf("checked %d contours, want 4", all)
	}
}

func TestNativeStockModFMAOrderChecksOnlyReachableOperandGroups(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("uses the pinned stock binary64 backend")
	}
	const src = `package mix
import stock "math"
func ordinary(values []int) int { return values[0] }
func selected(values []int) int { return int(stock.FMA(float64(values[0]), 2, 3)) }
func relay(values []int) int { return selected(values) }
func isolated(values []int, d int) int { return ordinary(values) + 10/d }
func connected(values []int, d int) int { return relay(values) + 10/d }
func unresolved(callback func() int, d int) int { return callback() + 10/d }
func direct(values []int, d int) float64 {
	return stock.Mod(float64(10/d), float64(ordinary(values)))
}
`
	const path = "example.invalid/native-mod-fma-order"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "order.go", src, parser.SkipObjectResolution)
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
	owner := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: owner}, standardMathPredicates: true,
		heapProfileName: heapMode, heapGoRoot: runtime.GOROOT()}
	c.collectNativeStockModFMA()
	if c.nativeStockModFMA == nil || len(c.nativeStockModFMA.calls) != 2 {
		t.Fatal("real collected FMA/Mod starting sites were not present")
	}
	e := Emitter{c: c, p: owner}
	run := func(f func()) (detail any) {
		defer func() { detail = recover() }()
		f()
		return nil
	}
	for _, decl := range file.Decls {
		d, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		switch d.Name.Name {
		case "isolated":
			// This old graph-wide gate used to reject even these inputs.
			expr := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
			_, effect := e.orderCallKind(expr.X.(*ast.CallExpr))
			if !effect || e.goOperandOrder(expr.Y).trap == nil {
				t.Fatal("isolated regression lacks a real effect/trap sibling")
			}
			if v := run(func() { e.checkMapOrder(d.Body) }); v != nil {
				t.Fatalf("disjoint sibling rejected: %#v", v)
			}
		case "connected", "unresolved", "direct":
			reject, ok := run(func() {
				if d.Name.Name == "direct" {
					call := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
					if out := e.emitNativeStockModFMA(call); out == "" {
						t.Fatal("direct test did not call the physical Mod lowering")
					}
				} else {
					e.checkMapOrder(d.Body)
				}
			}).(Reject)
			if !ok || reject.Detail != nativeStockModFMAOrder {
				t.Fatalf("%s lost its Mod/FMA guard: %#v", d.Name.Name, reject)
			}
		}
	}
}
