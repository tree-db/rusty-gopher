package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStockStringReplaceSelectedExampleRoutesSameNativeOperation(t *testing.T) {
	for _, tc := range []struct {
		name, effects string
		wants         []stringTransform
	}{
		{"limit and all", `fmt.Println(s.Replace("aaa","a","ab",1)); fmt.Println(s.ReplaceAll("xxx","x","y"))`, []stringTransform{stringReplace, stringReplaceAll}},
		{"malformed scalar bytes", `fmt.Println(s.ReplaceAll("\xff界","","\x00"))`, []stringTransform{stringReplaceAll}},
		{"dynamic source", `fmt.Println(s.ReplaceAll(source,"b","c"))`, nil},
		{"dynamic limit", `fmt.Println(s.Replace("abc","b","c",limit))`, nil},
		{"different stock operation", `fmt.Println(s.ToUpper("abc"))`, nil},
		{"extra effect", `fmt.Println(s.ReplaceAll("abc","b","c")); println("other")`, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			src := "package local\nimport (\"fmt\"; s \"strings\"; \"unsafe\")\n" +
				"var source = \"input\"\nvar limit = 1\nfunc chosen() { " + tc.effects + " }\n"
			file, err := parser.ParseFile(fs, "stock_test.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			check := types.Config{Importer: importer.ForCompiler(fs, "source", nil), DisableUnusedImportCheck: true}
			pkg, err := check.Check("example.invalid/byte-replace", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{stockStringByte: true}
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			q := c.planStockByteReplacerExample(p, file, root)
			if (q != nil) != (tc.wants != nil) {
				t.Fatalf("selected plan = %t; want %t", q != nil, tc.wants != nil)
			}
			if q == nil {
				return
			}
			if q.dormant == nil || q.decl != nil || len(q.transforms) != len(tc.wants) {
				t.Fatal("lost exact dormant binding or direct operation scope")
			}
			for i, stmt := range root.Body.List {
				call := stmt.(*ast.ExprStmt).X.(*ast.CallExpr).Args[0].(*ast.CallExpr)
				if q.transforms[call] != tc.wants[i] {
					t.Fatalf("call %d lost native operation", i)
				}
			}
		})
	}
}
