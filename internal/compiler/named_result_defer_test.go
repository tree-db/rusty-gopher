package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestNamedResultDeferTotalFrames(t *testing.T) {
	// Type and admission tests only. Do not execute any of these functions.
	const input = `package proof

func pair() (int, bool) { return 4, false }
func withEffect() (int, bool) { println("not a closed producer"); return 4, false }

func explicit() (a int, b bool) {
	defer func() { a++ }()
	defer func() { a = 7 }()
	return pair()
}
func bare() (a int, b bool) {
	defer func() { a++ }()
	a, b = pair()
	return
}
func observe() (x int) {
	defer func() {
		if x != 42 { println("unexpected", x) }
	}()
	return 42
}
func localNotSlot(p int) (x int) {
	defer func() { p++ }()
	return p
}
func producerEffect() (a int, b bool) {
	defer func() { a++ }()
	return withEffect()
}
func conditionalRegistration(run bool) (x int) {
	if run { defer func() { x++ }() }
	return 4
}
func lateRegistration() (x int) {
	defer func() { x++ }()
	x = 2
	defer func() { x++ }()
	return
}
func returnedFactory() (x int) {
	defer func() func() {
		return func() { println(x) }
	}()()
	return 42
}
func earlyRegistration(run bool) (x int) {
	defer func() { x++ }()
	if run {
		defer func() { x = 7 }()
		return 11
	}
	x = 3
	{
		defer func() { x++ }()
	}
	return
}
func effectfulFactory() (x int) {
	defer func() func() {
		x = 9
		return func() { x++ }
	}()()
	return 4
}
func opaqueFactory(p func() func()) (x int) {
	defer p()()
	return 4
}
func localFactory() (x int) {
	defer func() func() {
		y := 5
		return func() { println(y) }
	}()()
	return 6
}
func panickingCleanup() (x int) {
	defer func() func() {
		return func() { panic("not total") }
	}()()
	return 4
}
func producerOperator(p int) (x int) {
	defer func() { x++ }()
	return p + 1
}
func outsideWrite() (x int) {
	defer func() { x++ }()
	println("not a total return body")
	return 4
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "named_result_defer.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	packageID := "example.invalid/named-result-defer"
	pkg, err := (&types.Config{}).Check(packageID, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: packageID}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{packageID: p}}
	c.collectStaticDeferOrder()
	e := Emitter{c: c, p: p}
	admitted := map[string]int{"explicit": 2, "bare": 1, "observe": 1}
	dynamic := map[string]int{"conditionalRegistration": 1, "lateRegistration": 2, "returnedFactory": 1, "earlyRegistration": 3}
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		sig := info.Defs[f.Name].(*types.Func).Type().(*types.Signature)
		plan := e.planNamedResultDefer(f, sig)
		if count := dynamic[f.Name.Name]; count != 0 {
			if plan == nil || plan.ordinary == nil || len(plan.cleanup) != 0 ||
				len(plan.ordinary.actions) != count || len(plan.ordinary.at) != count ||
				len(plan.results) != sig.Results().Len() {
				t.Errorf("%s: missing ordinary function-owned registrations", f.Name.Name)
			}
			continue
		}
		want := admitted[f.Name.Name]
		if want == 0 {
			if plan != nil {
				t.Errorf("%s: admitted outside a closed named-result frame", f.Name.Name)
			}
			continue
		}
		if plan == nil || plan.ordinary != nil || len(plan.cleanup) != want || len(plan.results) != sig.Results().Len() {
			t.Errorf("%s: missing exact closed defer frame with %d cleanups", f.Name.Name, want)
		}
	}
}
