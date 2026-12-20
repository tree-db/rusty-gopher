package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCheckedPackageInitializationRetainsDependencyOrderAndTuple(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	for _, basename := range []string{"first.go.in", "second.go.in"} {
		name := filepath.Join("..", "..", "oracle", "package-init", basename)
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, name, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	info := &types.Info{
		Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	pkg, err := (&types.Config{}).Check("example.invalid/initfloor", fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	got, err := checkedPackageInitialization(pkg, info)
	if err != nil {
		t.Fatal(err)
	}
	var names [][]string
	var functions []string
	for _, row := range got {
		var one []string
		for _, dst := range row.destinations {
			one = append(one, dst.Name())
		}
		names = append(names, one)
		call, ok := row.expression.(*ast.CallExpr)
		if !ok {
			t.Fatalf("unexpected initializer expression %T", row.expression)
		}
		fun, ok := call.Fun.(*ast.Ident)
		if !ok {
			t.Fatalf("unexpected initializer callee %T", call.Fun)
		}
		functions = append(functions, fun.Name)
	}
	if want := [][]string{{"_", "Observed"}, {"late"}, {"Published"}}; !reflect.DeepEqual(names, want) {
		t.Fatalf("order: got %v want %v", names, want)
	}
	if want := []string{"makePair", "makeLate", "makeRecord"}; !reflect.DeepEqual(functions, want) {
		t.Fatalf("initializers: got %v want %v", functions, want)
	}
	if len(info.InitOrder) != 3 {
		t.Fatalf("planner edited the original type checker data: %v", info.InitOrder)
	}
	// Defensive control: the planner must not accept a forged row twice.
	info.InitOrder = append(info.InitOrder, info.InitOrder[2])
	if _, err := checkedPackageInitialization(pkg, info); err == nil {
		t.Fatal("duplicate initializer was accepted")
	}
}
