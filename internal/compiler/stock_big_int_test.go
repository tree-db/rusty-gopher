package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockBigIntDirectExamplePlan(t *testing.T) {
	fs := token.NewFileSet()
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	cases := []struct {
		name, body string
		want       int
	}{
		{"plain", "x := new(integers.Int); x.SetString(\"644\", 8); fmt.Println(x)", 3},
		{"native signed boundary", "x := integers.NewInt(-9223372036854775808); fmt.Println(x)", 2},
		{"same slot", "x := new(integers.Int); y := x; y.SetString(\"-184467440737095516160\", 10); n := x.Cmp(y); fmt.Println(x); fmt.Println(n)", 6},
		{"other method", "x := new(integers.Int); x.SetInt64(9); fmt.Println(x)", 0},
		{"nonconstant", "x := new(integers.Int); s := \"10\"; x.SetString(s, 10); fmt.Println(x)", 0},
		{"base outside scope", "x := new(integers.Int); x.SetString(\"101\", 2); fmt.Println(x)", 0},
		{"nested body", "x := new(integers.Int); if true { x.SetString(\"3\", 10) }; fmt.Println(x)", 0},
		{"escaping use", "x := new(integers.Int); fmt.Println([]*integers.Int{x})", 0},
		{"method value", "x := new(integers.Int); setter := x.SetString; setter(\"3\", 10); fmt.Println(x)", 0},
		{"observer not a new owner", "var x *integers.Int; x = new(integers.Int); fmt.Println(x)", 0},
	}
	for _, row := range cases {
		t.Run(row.name, func(t *testing.T) {
			// This unit checks Go type/ownership facts only; the original
			// Example and ordinary alias replay carry execution evidence.
			src := "package sample_test\nimport integers \"math/big\"\nimport \"fmt\"\nfunc Example() { " + row.body + " }\n"
			f, err := parser.ParseFile(fs, "sample_test.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				Implicits: map[ast.Node]types.Object{},
			}
			pkg, err := conf.Check("example.invalid/big-int-plan_test", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info}
			c := &Compiler{pkgs: map[string]*Package{}, standardFmtErrors: true}
			o := testImportObject(p, f.Imports[0])
			plan := planStockBigIntExample(c, p, f.Decls[len(f.Decls)-1].(*ast.FuncDecl), o.Imported())
			if row.want == 0 && plan != nil || row.want > 0 && (plan == nil || len(plan.body) != row.want) {
				t.Fatalf("unexpected closed Int plan %#v, wanted %d operations", plan, row.want)
			}
		})
	}
}
