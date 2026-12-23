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

func TestClosedStartupLexicalSortUsesOnlyEmittedOwners(t *testing.T) {
	for _, tc := range []struct {
		name, old, next string
		want            bool
	}{
		{"actual-emitter-path", "", "", true},
		{"renamed-package-binding", `"sort";`, `stock "sort";`, true},
		{"extra-sibling-use", "out := make", "sort.Ints([]int{1}); out := make", false},
		{"retained-sort-function", "out := make", "alias := sort.Slice; _ = alias; out := make", false},
		{"dot-import", `"sort";`, `. "sort";`, false},
		{"nonmatching-comparator", "return xs[i].name", "return xs[i+0].name", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := closedLexicalPointerSortControl
			if tc.old != "" {
				src = strings.Replace(src, tc.old, tc.next, 1)
			}
			switch tc.name {
			case "renamed-package-binding":
				src = strings.ReplaceAll(src, "sort.Slice", "stock.Slice")
			case "dot-import":
				src = strings.ReplaceAll(src, "sort.Slice", "Slice")
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "lexical.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{},
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := cfg.Check("example.invalid/lexical-sort-startup", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()},
				Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{pkgs: map[string]*Package{p.ImportPath: p}}
			im := file.Imports[0]
			if got := c.closedLexicalSortBinding(p, file, im); got != tc.want {
				t.Fatalf("physical sort binding = %t, want %t", got, tc.want)
			}
			if c.checkedStartupLexicalSortImport(p, file, im) {
				t.Fatal("startup provider selected without the pinned heap profile")
			}
		})
	}
}
