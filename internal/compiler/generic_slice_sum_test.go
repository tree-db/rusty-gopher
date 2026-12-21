package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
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
