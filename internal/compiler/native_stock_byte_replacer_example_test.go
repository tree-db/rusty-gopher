package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockByteReplacerClosedExampleRole(t *testing.T) {
	for _, c := range []struct {
		name, extraImports, parameters, output string
		want, wantDormant bool
	}{
		{"byte rules", "", `"<","&lt;","<","ignored","\xff","Z","\x00",""`, `fmt.Println(r.Replace("<\xff\x00"))`, true, false},
		{"dormant canonical unsafe", `; "unsafe"`, `"<","&lt;"`, `fmt.Println(r.Replace("<"))`, true, true},
		{"live unsafe", `; "unsafe"`, `"<","&lt;"`, `fmt.Println(r.Replace("<")); fmt.Println(unsafe.Sizeof(0))`, false, false},
		{"ambiguous unsafe alias", `; _ "unsafe"`, `"<","&lt;"`, `fmt.Println(r.Replace("<"))`, false, false},
		{"trie keys", "", `"ab","c"`, `fmt.Println(r.Replace("ab"))`, false, false},
		{"odd constructor", "", `"<"`, `fmt.Println(r.Replace("<"))`, false, false},
		{"dynamic old key", "", `dynamic,"x"`, `fmt.Println(r.Replace("<"))`, false, false},
		{"unbounded source", "", `"<","x"`, `fmt.Println(r.Replace(dynamic))`, false, false},
		{"receiver escapes", "", `"<","x"`, `fmt.Println(r.Replace("<")); fmt.Println(r)`, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			fs := token.NewFileSet()
			src := "package local\nimport (\"fmt\"; \"strings\"" + c.extraImports + ")\n" +
				"var dynamic = \"input\"\nfunc selected() { r := strings.NewReplacer(" + c.parameters + "); " + c.output + "}\n"
			file, err := parser.ParseFile(fs, "stock_test.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			check := types.Config{Importer: importer.ForCompiler(fs, "source", nil), DisableUnusedImportCheck: true}
			pkg, err := check.Check("example.invalid/typed-replacer-role", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			compiler := &Compiler{}
			q := compiler.planStockByteReplacerExample(p, file, file.Decls[len(file.Decls)-1].(*ast.FuncDecl))
			if (q != nil) != c.want || c.want && (q.dormant != nil) != c.wantDormant {
				t.Fatalf("selected exact plan = %t; want %t with dormant import %t", q != nil, c.want, c.wantDormant)
			}
			if q != nil && (len(q.reads) != 1 || len(q.rules) == 0 || q.rules[0].old != '<' || q.rules[0].new != "&lt;") {
				t.Fatal("selected root lost the typed receiver or original first byte rule")
			}
		})
	}
}
