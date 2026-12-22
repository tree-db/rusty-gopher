package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"testing"
)

func TestRegexpRuneDeleteClassOrdinaryReturn(t *testing.T) {
	const source = `package proof
import "regexp"
func filter(input string) string {
	r, _ := regexp.Compile("[^\\p{L}\\p{N} ]+")
	return r.ReplaceAllString(input, "")
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "filter.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	tp, err := cfg.Check("example.invalid/regexp-rune-delete", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: tp, Info: info, Files: []*ast.File{file}}
	f := file.Decls[1].(*ast.FuncDecl)
	binding := f.Body.List[0].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	pattern, ok := regexString(p, binding.Args[0], maxRegexpPattern)
	if !ok {
		t.Fatal("missing typed constant regexp pattern")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatal(err)
	}
	ret := f.Body.List[1].(*ast.ReturnStmt)
	call := ret.Results[0].(*ast.CallExpr)
	_, method := rxExactMethod(p, call)
	got, ok := (Emitter{p: p}).planRegexpRuneClassDelete(ret, call, re, method)
	if !ok || len(got.runeDelete) == 0 {
		t.Fatal("ordinary direct local string class deletion was not admitted")
	}
	for _, tc := range []struct{ input, want string }{
		{"AbÇ ٢?猫!", "AbÇ ٢猫"},
		{"!? ", " "},
		{"ΝΙΨΟΝ", "ΝΙΨΟΝ"},
		{"", ""},
	} {
		out := []rune{}
		for _, r := range tc.input {
			match := false
			for i := 0; i < len(got.runeDelete); i += 2 {
				match = match || got.runeDelete[i] <= r && r <= got.runeDelete[i+1]
			}
			if !match {
				out = append(out, r)
			}
		}
		if string(out) != tc.want || re.ReplaceAllString(tc.input, "") != tc.want {
			t.Fatalf("class deletion of %q = %q, want %q", tc.input, string(out), tc.want)
		}
	}
}
