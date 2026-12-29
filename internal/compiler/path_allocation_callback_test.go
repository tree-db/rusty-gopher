package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestPathAllocationRangeCallback(t *testing.T) {
	const src = `package sample

type renamedRecord struct { other, chosen string }
var stored = []renamedRecord{
	{"x", "prefix"},
	{chosen: "/a", other: "y"},
	{other: "z", chosen: "prefix"},
}
func keep(s string) string { return s }
func get() string { return "prefix" }
func observe(int, func()) {}
func root() {
	for _, entry := range stored {
		observe(100, func() { keep(entry.chosen) })
		_ = entry.other
	}
}
`
	cases := []struct {
		name, old, new string
		reject         bool
	}{
		{name: "identity with repeated and reordered fields"},
		{"mutation", "_ = entry.other", `(entry.chosen) = "changed"`, true},
		{"address taken", "_ = entry.other", "_ = &entry.chosen", true},
		{"row escape", "_ = entry.other", "_ = &entry", true},
		{"closure escape", "_ = entry.other", "_ = func() string { return entry.chosen }", true},
		{"table alias", "func root() {", "func root() { _ = stored", true},
		{"dynamic field", `other: "z", chosen: "prefix"`, `other: "z", chosen: get()`, true},
		{"wrong field type", "keep(entry.chosen)", "keep(string(len(entry.chosen)))", true},
		{"indirect callee", "observe(100,", "f := keep; observe(100,", true},
		{"slice result", "return s }", "return s[1:] }", true},
		{"other effects", "return s }", "println(s); return s }", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := src
			if tc.old != "" {
				input = strings.Replace(input, tc.old, tc.new, 1)
			}
			if tc.name == "indirect callee" {
				input = strings.Replace(input, "keep(entry.chosen)", "f(entry.chosen)", 1)
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "sample_test.go", input, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			owner, err := (&types.Config{}).Check("example.invalid/range", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: owner, Files: []*ast.File{file}, Info: info}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{owner.Path(): p}}
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			for n := range ast.Preorder(root.Body) {
				call, ok := n.(*ast.CallExpr)
				if !ok || allocationFunction(p, call.Fun) != owner.Scope().Lookup("observe") {
					continue
				}
				plan := c.planAllocationTestCall(p, call, true, false)
				if rejected := plan.refusal != ""; rejected != tc.reject {
					t.Fatalf("rejected=%t, wanted %t, diagnostic: %q", rejected, tc.reject, plan.refusal)
				}
				return
			}
			t.Fatal("missing checked observation site")
		})
	}
}
