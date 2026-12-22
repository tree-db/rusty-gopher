package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestExampleSignedWidthSlicePrintSite(t *testing.T) {
	// Type and admission proof only; these declarations are not executed.
	const input = `package proof_test
import "fmt"
type Nominal int8
func (Nominal) String() string { return "number" }
type NominalSlice []int8
type Alias = int8
var shared []int8
func helper(s []int8) { fmt.Println(s) }
func Example_scope() {
	var a []Alias
	var b []int16
	var c []int32
	var d []int64
	var ordinary []int
	var unsigned []uint16
	var nominal []Nominal
	var namedSlice NominalSlice
	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
	fmt.Println(d)
	fmt.Println(ordinary)
	fmt.Println(unsigned)
	fmt.Println(nominal)
	fmt.Println(namedSlice)
	fmt.Println(a, "sibling")
	fmt.Println([]int8{1})
	fmt.Println(shared)
	if len(a) == 0 { fmt.Println(a) }
	func() { fmt.Println(a) }()
	helper(a)
	// Output:
}
func Example_withoutOutput() {
	var a []int8
	fmt.Println(a)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "signed_example_test.go", input, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{},
	}
	const owner = "example.invalid/signed-example"
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := conf.Check(owner+"_test", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), ForTest: owner}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stdoutExampleSelection: true}
	c.collectTestExamples()
	if len(c.testExamples) != 1 {
		t.Fatal("expected one selected Example")
	}
	want := map[string][]types.BasicKind{
		"helper":                {types.Invalid},
		"Example_scope":         {types.Int8, types.Int16, types.Int32, types.Int64, types.Invalid, types.Invalid, types.Invalid, types.Invalid, types.Invalid, types.Invalid, types.Invalid, types.Invalid, types.Invalid},
		"Example_withoutOutput": {types.Invalid},
	}
	for _, raw := range file.Decls {
		f, ok := raw.(*ast.FuncDecl)
		if !ok {
			continue
		}
		expected := want[f.Name.Name]
		seen := 0
		ast.Inspect(f.Body, func(node ast.Node) bool {
			stmt, ok := node.(*ast.ExprStmt)
			if !ok {
				return true
			}
			n, _ := stmt.X.(*ast.CallExpr)
			if n == nil || !plainPrintlnIdentity(c.standardImportedFunc(p, n)) {
				return true
			}
			if seen >= len(expected) {
				t.Fatalf("%s: unexpected Println site", f.Name.Name)
			}
			got := types.Invalid
			if _, seq := c.exampleSignedWidthSliceSite(p, stmt); seq != nil {
				got = types.Unalias(seq.Elem()).(*types.Basic).Kind()
			}
			if got != expected[seen] {
				t.Errorf("%s site %d: got %v, want %v", f.Name.Name, seen, got, expected[seen])
			}
			seen++
			return true
		})
		if seen != len(expected) {
			t.Fatalf("%s: saw %d Println sites, want %d", f.Name.Name, seen, len(expected))
		}
	}
}
