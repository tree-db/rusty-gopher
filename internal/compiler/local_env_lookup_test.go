package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func typerLocalEnvFixture(t *testing.T, text string) (*Package, *ast.File, *ast.FuncDecl) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "env-local.go", text, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("example.invalid/env-local", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			return &Package{Type: pkg, Info: info, Files: []*ast.File{file}}, file, fn
		}
	}
	t.Fatal("missing root")
	return nil, nil, nil
}

func TestLocalEnvLookupPlanTypedCalls(t *testing.T) {
	const source = `package main
import (
  host "os"
  "fmt"
)
func main() {
  show := func(k string) {
    value, found := host.LookupEnv(k)
    if found {
      fmt.Printf("%s=%s\n", k, value)
    } else {
      fmt.Printf("missing %s\n", k)
    }
  }
  host.Setenv("RG_ENV_TEST_A", "")
  host.Setenv("RG_ENV_TEST_B", "present")
  show("RG_ENV_TEST_A")
  show("RG_ENV_TEST_B")
  show("RG_ENV_TEST_MISSING")
  fmt.Println(host.Getenv("RG_ENV_TEST_A"))
}
`
	p, f, root := typerLocalEnvFixture(t, source)
	c := &Compiler{}
	got := c.proveLocalEnvLookup(p, f, root)
	if got == nil || got.root != root || len(got.imports) != 1 {
		t.Fatalf("missing exact root/import admission: %#v", got)
	}
	ops := map[localEnvLookupOp]int{}
	for call, op := range got.calls {
		obj := c.standardImportedFunc(p, call)
		if obj == nil || obj.Pkg().Path() != "os" {
			t.Fatal("nonstock call in certificate")
		}
		ops[op]++
	}
	if len(got.calls) != 4 || ops[localEnvSet] != 2 || ops[localEnvGet] != 1 || ops[localEnvLookup] != 1 {
		t.Fatalf("wrong typed call identities: %v", ops)
	}
	// Recheck the actual planner against the exact same ordinary source and
	// types, withholding only the package-dispatch fact for that one method.
	for call, op := range got.calls {
		if op != localEnvLookup {
			continue
		}
		sel := call.Fun.(*ast.SelectorExpr)
		delete(p.Info.Uses, sel.Sel)
		if c.proveLocalEnvLookup(p, f, root) != nil {
			t.Fatal("recovered a non-certified LookupEnv operation")
		}
	}
}
