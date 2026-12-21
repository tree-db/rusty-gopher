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
	p := &Package{GoPackage: GoPackage{Name: "main"}, Type: pkg, Info: info}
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
