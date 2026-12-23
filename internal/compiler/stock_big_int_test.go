package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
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
		{"words", "x := new(integers.Int).SetUint64(18446744073709551615); alias := x; fit := alias.IsInt64(); fmt.Println(fit); x.SetUint64(11); if alias.IsInt64() { i := alias.Int64(); fmt.Println(i) }; sign := x.Sign(); fmt.Println(sign); s := x.String(); fmt.Println(s)", 10},
		{"unguarded conversion", "x := integers.NewInt(10); n := x.Int64(); fmt.Println(n)", 0},
		{"receiver differs", "x := integers.NewInt(10); y := integers.NewInt(20); if x.IsInt64() { i := y.Int64(); fmt.Println(i) }", 0},
		{"possible intervening write", "x := integers.NewInt(10); if x.IsInt64() { x.SetUint64(12); i := x.Int64(); fmt.Println(i) }", 0},
		{"fresh decimal", "s := \"123.4\"; if x, ok := new(integers.Int).SetString(s, 10); ok { fmt.Println(x) } else { fmt.Println(ok) }", 2},
		{"not a fresh decimal receiver", "s := \"7\"; x := new(integers.Int); if y, ok := x.SetString(s, 10); ok { fmt.Println(y) } else { fmt.Println(ok) }", 0},
		{"raw Go string", "x := new(integers.Int); raw := \"\\xff\"; fmt.Println(raw); fmt.Println(x)", 4},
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
			d := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			plan := planStockBigIntExample(c, p, d, o.Imported())
			if row.want == 0 && plan != nil || row.want > 0 && (plan == nil || len(plan.body) != row.want) {
				t.Fatalf("unexpected closed Int plan %#v, wanted %d operations", plan, row.want)
			}
			if row.name == "raw Go string" {
				fn := info.Defs[d.Name].(*types.Func)
				c.stockBigIntExample, c.stockBigIntRoot = plan, fn
				rust := (Emitter{c: c, p: p, test: true}).emitStockBigIntExample(d, fn)
				if !strings.Contains(rust, "crate::go_example::append(g_raw.bytes())") || strings.Contains(rust, "g_raw.to_string()") {
					t.Fatal("builtin string must emit raw Go stdout bytes, not a Rust Display conversion")
				}
			}
		})
	}
}
