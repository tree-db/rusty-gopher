package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestExactUnusedExampleLogScope(t *testing.T) {
	for _, r := range []struct {
		binding string
		body    string
		dormant bool
	}{
		{`"log"`, "", true},
		{`logger "log"`, "", true},
		{`"log"`, `log.Println("ordinary")`, false},
		{`_ "log"`, "", false},
		{`. "log"`, "", false},
	} {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "example_test.go",
			"package example\nimport "+r.binding+"\nfunc Example(){"+r.body+"}\n", parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}}
		conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), DisableUnusedImportCheck: true}
		pkg, err := conf.Check("example.invalid/dormant-log", fset, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
		if got := exactUnusedExampleLog(p, f.Imports[0]); got != r.dormant {
			t.Errorf("%s with %q: dormant=%v, want %v", r.binding, r.body, got, r.dormant)
		}
	}
}
