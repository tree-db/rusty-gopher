package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestClosedEntrySliceSumTypedCalls(t *testing.T) {
	const source = `package main

func Fold[N interface{ float64 | int }](input []N) N {
	var total N
	for _, element := range input {
		total = total + element
	}
	return total
}

func main() {
	numbers := []int{3, 4}
	decimals := []float64{5.8, 9.6}
	_ = Fold[int](numbers)
	_ = Fold(numbers)
	_ = Fold[float64](decimals)
	_ = Fold(decimals)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "ordinary.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:     map[ast.Expr]types.TypeAndValue{},
		Defs:      map[*ast.Ident]types.Object{},
		Uses:      map[*ast.Ident]types.Object{},
		Instances: map[*ast.Ident]types.Instance{},
	}
	pkg, err := new(types.Config).Check("command-line-arguments", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: "main", ImportPath: "command-line-arguments"}, Type: pkg, Info: info}
	c := &Compiler{entryFile: &entryFileSelection{}}
	f := file.Decls[0].(*ast.FuncDecl)
	fn := info.Defs[f.Name].(*types.Func)
	if !c.closedEntrySliceSumDecl(p, f, fn.Type().(*types.Signature)) {
		t.Fatal("renamed ordinary fold did not qualify")
	}
	counts := map[types.Type]int{}
	for _, stmt := range file.Decls[1].(*ast.FuncDecl).Body.List[2:] {
		call := stmt.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		id := genericCallee(call.Fun)
		ins := info.Instances[id]
		if info.Uses[id] != fn || !closedEntrySliceSumCall(p, call, ins, ins.Type.(*types.Signature)) {
			t.Fatal("ordinary concrete fold call did not qualify")
		}
		counts[ins.TypeArgs.At(0)]++
	}
	if len(counts) != 2 || counts[types.Typ[types.Int]] != 2 || counts[types.Typ[types.Float64]] != 2 {
		t.Fatalf("unexpected inferred/explicit specialization census: %v", counts)
	}
}

func TestClosedEntrySliceSumGuardPhases(t *testing.T) {
	c := &Compiler{}
	for _, check := range []plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder, plannedByteCapacity} {
		if c.plannedFrontendFeatureFor(check, nil) != nil {
			t.Fatalf("empty graph activated guard %v", check)
		}
	}
	c.plannedClosedSliceSum = true
	for _, check := range []plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder} {
		f := c.plannedFrontendFeatureFor(check, nil)
		if f == nil || f.label != closedSliceSumFeature {
			t.Fatalf("planned typed call lacks front-end guard %v", check)
		}
	}
	if c.plannedFrontendFeatureFor(plannedByteCapacity, nil) != nil {
		t.Fatal("preflight activated the byte capacity guard before specialization emission")
	}
	c.emittedClosedSliceSum = true
	f := c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
	if f == nil || f.label != closedSliceSumFeature {
		t.Fatal("emitted specialization did not activate the byte capacity guard")
	}
}


// Check the compiler's admission passes on typed ordinary source without
// invoking the translator, emitting code, or executing any input function.
func closedSliceSumGateFixture(t *testing.T, extra string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	const fold = `package main

func Fold[T interface{ int | float64 }](values []T) T {
	var total T
	for _, item := range values {
		total = total + item
	}
	return total
}

func through(values []int) int { return Fold(values) }
func main() {}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "slice_sum_gates.go", fold+extra, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Instances:  make(map[*ast.Ident]types.Instance),
	}
	files := []*ast.File{file}
	typ, err := new(types.Config).Check("command-line-arguments", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()}, Type: typ, Info: info, Files: files}
	c := &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{typ.Path(): p},
		entryFile: &entryFileSelection{}, genericContext: types.NewContext()}
	return c, p, file
}

func requireClosedSliceSumGuardRejection(t *testing.T, detail string, check func()) {
	t.Helper()
	defer func() {
		got, ok := recover().(Reject)
		if !ok || got.Code != "unsupported" || got.Line <= 0 || !strings.Contains(got.Detail, detail) {
			t.Fatalf("expected compiler-owned guard %q, got %#v", detail, got)
		}
	}()
	check()
}

func TestClosedEntrySliceSumChecksEnclosingOrder(t *testing.T) {
	// The index is in range: only the conservative enclosing sibling
	// checker is exercised. The helper hides the selected fold call.
	c, p, file := closedSliceSumGateFixture(t, `
func receive(b byte, total int) {}
func inRange() {
	text := "sample"
	index := 0
	values := []int{4, 9}
	receive(text[index], through(values))
}
`)
	caller := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
	check := func() { (Emitter{c: c, p: p}).checkMapOrder(caller.Body) }
	check()
	c.collectGenericCalls()
	if !c.plannedClosedSliceSum || len(c.genericCalls) != 1 {
		t.Fatalf("expected one installed fold site; got %d", len(c.genericCalls))
	}
	requireClosedSliceSumGuardRejection(t, closedSliceSumFeature+" graph mixes calls with potentially trapping operands", check)
}

func TestClosedEntrySliceSumChecksEmittedCapacity(t *testing.T) {
	// A local copy whose length is read has valid Go behavior. No
	// capacity observation, output, or Go/Rust program execution occurs.
	c, _, _ := closedSliceSumGateFixture(t, `
func bytesLength(s string) int {
	copyOfText := []byte(s)
	return len(copyOfText)
}
`)
	c.collectGenericCalls()
	c.checkDynamicByteCapacity()
	// Stand in for the post-emission marker without generating Rust.
	c.emittedClosedSliceSum = true
	requireClosedSliceSumGuardRejection(t,
		"dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using "+closedSliceSumFeature,
		c.checkDynamicByteCapacity)

	// Existing contents-only direct length remains admitted by the same gate.
	c, _, _ = closedSliceSumGateFixture(t, `
func bytesLength(s string) int { return len([]byte(s)) }
`)
	c.collectGenericCalls()
	c.emittedClosedSliceSum = true
	c.checkDynamicByteCapacity()
}
