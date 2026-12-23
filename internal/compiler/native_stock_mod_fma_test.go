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
func floorOnly(values []int) int { return int(stock.Floor(float64(values[0]))) }
func floorIsolated(values []int, d int) int { return floorOnly(values) + 10/d }
func floorOverMod(values []int) int { return int(stock.Floor(stock.Mod(float64(values[0]), 2))) }
func floorConnected(values []int, d int) int { return floorOverMod(values) + 10/d }
func absOnly(values []int) int { return int(stock.Abs(float64(values[0]))) }
func absIsolated(values []int, d int) int { return absOnly(values) + 10/d }
func absOverFMA(values []int) int { return int(stock.Abs(stock.FMA(float64(values[0]), 2, 3))) }
func absConnected(values []int, d int) int { return absOverFMA(values) + 10/d }
func sqrtOnly(values []int) int { return int(stock.Sqrt(float64(values[0]))) }
func sqrtIsolated(values []int, d int) int { return sqrtOnly(values) + 10/d }
func sqrtOverMod(values []int) int { return int(stock.Sqrt(stock.Mod(float64(values[0]), 2))) }
func sqrtConnected(values []int, d int) int { return sqrtOverMod(values) + 10/d }
func otherNativeLeaves(values []int) int {
	v := float64(values[0])
	return int(stock.Inf(1) + stock.Min(v,v) + stock.Max(v,v) + stock.Hypot(v,v) + stock.Nextafter(v,v) + stock.Remainder(v,v))
}
func otherIsolated(values []int, d int) int { return otherNativeLeaves(values) + 10/d }
func unprovedHostMath(values []int) int { return int(stock.Sin(float64(values[0]))) }
func hostConnected(values []int, d int) int { return unprovedHostMath(values) + 10/d }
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
	if c.nativeStockModFMA == nil || len(c.nativeStockModFMA.calls) != 5 {
		t.Fatal("real collected FMA/Mod starting sites were not present")
	}
	e := Emitter{c: c, p: owner}
	q := c.nativeStockModFMA
	stock := pkg.Imports()[0]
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
		case "floorOnly", "absOnly", "sqrtOnly":
			name := map[string]string{"floorOnly": "Floor", "absOnly": "Abs", "sqrtOnly": "Sqrt"}[d.Name.Name]
			fn := stock.Scope().Lookup(name).(*types.Func)
			body := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
			call := body.Args[0].(*ast.CallExpr)
			if !q.exactStockFloatLeaf(e, call, fn) ||
				q.exactStockFloatLeaf(e, call, types.NewFunc(fn.Pos(), stock, name, fn.Type().(*types.Signature))) ||
				q.exactStockFloatLeaf(e, &ast.CallExpr{Fun: call.Fun, Args: call.Args, Ellipsis: call.Pos()}, fn) {
				t.Fatalf("wrong typed no-reentry proof for %s", name)
			}
		case "isolated", "floorIsolated", "absIsolated", "sqrtIsolated", "otherIsolated":
			// This old graph-wide gate used to reject even these inputs.
			expr := d.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
			_, effect := e.orderCallKind(expr.X.(*ast.CallExpr))
			if !effect || e.goOperandOrder(expr.Y).trap == nil {
				t.Fatal("isolated regression lacks a real effect/trap sibling")
			}
			if v := run(func() { e.checkMapOrder(d.Body) }); v != nil {
				t.Fatalf("disjoint sibling rejected: %#v", v)
			}
		case "connected", "floorConnected", "absConnected", "sqrtConnected", "hostConnected", "unresolved", "direct":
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

func TestNativeStockModFMAKeepsClosedProductionLocalCallable(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("uses the pinned stock Mod/FMA backend")
	}
	const production = `package store
func isolated(v []int, d int) int {
	f := func() int { return v[0] }
	_ = f()
	return ((f))() + 10/d
}
func nested(v []int, d int) int {
	{
		f := func() int { return v[0] }
		return ((f))() + 10/d
	}
}
func nestedRebound(v []int, callback func() int, d int) int {
	{
		f := func() int { return v[0] }
		f = callback
		return f() + 10/d
	}
}
func nestedEscaped(v []int, d int) int {
	{
		f := func() int { return v[0] }
		alias := f
		return alias() + 10/d
	}
}
func nestedLiteral(v []int, d int) func() int {
	return func() int {
		f := func() int { return v[0] }
		return f() + 10/d
	}
}
func captured(v []int, d int) int {
	f := func() int { return v[0] }
	_ = func() int { return f() }
	return f() + 10/d
}
func rebound(v []int, callback func() int, d int) int {
	f := func() int { return v[0] }
	f = callback
	return f() + 10/d
}
func opaque(callback func() int, d int) int {
	return callback() + 10/d
}
func escaped(v []int, d int) int {
	f := func() int { return v[0] }
	alias := (f)
	return alias() + 10/d
}
`
	const testBody = `
import stock "math"
//line misleading_production.go:45
func first(v float64) float64 { return stock.Mod(v, 2) }
func second(v float64) float64 { return stock.FMA(2, v, 3) }
func unresolved(callback func() int, d int) int { return callback() + 10/d }
`
	for _, scope := range []struct {
		name string
		samePackage, productionSite bool
	}{
		{"external/test-only", false, false}, {"internal/test-only", true, false},
		{"external/mixed", false, true}, {"internal/mixed", true, true},
	} {
		testPackage := "store_test"
		if scope.samePackage {
			testPackage = "store"
		}
		t.Run(scope.name, func(t *testing.T) {
			fs := token.NewFileSet()
			parse := func(name, src string) *ast.File {
				t.Helper()
				f, err := parser.ParseFile(fs, name, src, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				return f
			}
			stockImports := importer.Default()
			check := func(path string, files ...*ast.File) *Package {
				t.Helper()
				info := &types.Info{
					Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
					Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				}
				tc := types.Config{Importer: stockImports}
				p, err := tc.Check(path, fs, files, info)
				if err != nil {
					t.Fatal(err)
				}
				return &Package{GoPackage: GoPackage{ImportPath: path, Name: p.Name()},
					Type: p, Info: info, Files: files}
			}
			const pkg = "example.invalid/store"
			prodCode := production
			wantSites := 2
			if scope.productionSite {
				prodCode = strings.Replace(prodCode, "package store\n", "package store\nimport stock \"math\"\n", 1)
				prodCode += "func unrelatedProductionSite(x float64) float64 { return stock.Mod(x, 2) }\n"
				wantSites++
			}
			prodFile := parse("store.go", prodCode)
			testFile := parse("store_test.go", "package "+testPackage+"\n"+testBody)
			var prod, tests *Package
			c := &Compiler{fs: fs, heapProfileName: heapMode, heapGoRoot: runtime.GOROOT(),
				standardMathPredicates: true, testOnly: map[string]bool{}, pkgs: map[string]*Package{}}
			if scope.samePackage {
				prod = check(pkg, prodFile, testFile)
				tests = prod
			} else {
				prod, tests = check(pkg, prodFile), check(pkg+"_test", testFile)
				tests.ForTest = pkg
				c.testOnly[tests.ImportPath] = true
			}
			c.pkgs[prod.ImportPath], c.pkgs[tests.ImportPath] = prod, tests
			c.collectNativeStockModFMA()
			q := c.nativeStockModFMA
			if q == nil || len(q.calls) != wantSites || len(q.closedProductionLocals) != 3 ||
				!nativeDimTestOnlyFile(c, tests, testFile) || nativeDimTestOnlyFile(c, prod, prodFile) {
				t.Fatal("expected exact physical Mod/FMA sites and three immutable production calls")
			}
			run := func(f func()) (detail any) {
				defer func() { detail = recover() }()
				f()
				return nil
			}
			expectModFMAReject := func(detail any) {
				t.Helper()
				reject, ok := detail.(Reject)
				if !ok || reject.Detail != nativeStockModFMAOrder {
					t.Fatalf("expected the Mod/FMA order refusal; got %#v", detail)
				}
			}
			bodyOf := func(p *Package, file *ast.File, name string) *ast.BlockStmt {
				t.Helper()
				for _, decl := range file.Decls {
					d, ok := decl.(*ast.FuncDecl)
					if !ok || d.Name.Name != name {
						continue
					}
					if f, ok := p.Info.Defs[d.Name].(*types.Func); ok && f.Pkg() == p.Type && d.Body != nil {
						return d.Body
					}
				}
				t.Fatalf("missing checked fixture declaration %s", name)
				return nil
			}
			e := Emitter{c: c, p: prod}
			isolated := bodyOf(prod, prodFile, "isolated")
			plain := isolated.List[1].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			binary := isolated.List[2].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
			call := binary.X.(*ast.CallExpr)
			_, effect := e.orderCallKind(call)
			if !effect || e.goOperandOrder(binary.Y).trap == nil ||
				q.closedProductionLocals[plain] != prod || q.closedProductionLocals[call] != prod {
				t.Fatal("both plain and parenthesized local invocations and the division trap must be found")
			}
			nested := bodyOf(prod, prodFile, "nested")
			block := nested.List[0].(*ast.BlockStmt)
			nestedBinary := block.List[1].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
			nestedCall := nestedBinary.X.(*ast.CallExpr)
			if q.closedProductionLocals[nestedCall] != prod || e.goOperandOrder(nestedBinary.Y).trap == nil {
				t.Fatal("nested lexical call and exact division trap must both be retained")
			}
			literal := bodyOf(prod, prodFile, "nestedLiteral").List[0].(*ast.ReturnStmt).Results[0].(*ast.FuncLit)
			literalCall := literal.Body.List[1].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr).X.(*ast.CallExpr)
			if q.closedProductionLocals[literalCall] != nil {
				t.Fatal("a nested callable must not inherit the enclosing function's proof")
			}
			leaves := q.closedProductionLocals
			q.closedProductionLocals = nil
			expectModFMAReject(run(func() { e.checkMapOrder(isolated) }))
			expectModFMAReject(run(func() { e.checkMapOrder(nested) }))
			q.closedProductionLocals = leaves
			for _, owner := range []*ast.BlockStmt{isolated, nested} {
				if detail := run(func() { e.checkMapOrder(owner) }); detail != nil {
					t.Fatalf("disconnected Mod/FMA changed an immutable production local call: %#v", detail)
				}
			}
			for _, name := range []string{"rebound", "opaque", "escaped", "nestedRebound", "nestedEscaped", "captured"} {
				body := bodyOf(prod, prodFile, name)
				expectModFMAReject(run(func() { e.checkMapOrder(body) }))
			}
			e = Emitter{c: c, p: tests, test: true}
			body := bodyOf(tests, testFile, "unresolved")
			expectModFMAReject(run(func() { e.checkMapOrder(body) }))
		})
	}
}
