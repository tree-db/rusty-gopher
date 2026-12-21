package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestDormantSamePackageBenchmarkRepeatUses(t *testing.T) {
	for _, tc := range []struct {
		name, extra string
		omit, want bool
	}{
		{"only skipped fixture", "func observed() {}", true, true},
		{"selected read", "func observed() string { return repeated }", true, false},
		{"selected alias", "func observed() *string { return &repeated }", true, false},
		{"retained init read", "var observed = repeated", true, false},
		{"not omitted", "func observed() {}", false, false},
		{"shadowing not a read", "func observed() string { repeated := \"local\"; return repeated }", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "repeat_test.go", `package fixture
import "strings"
var repeated = strings.Repeat("é", 2)
func benchmarkFixture() { _ = repeated }
`+tc.extra, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.test/repeat", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
			v := pkg.Scope().Lookup("repeated").(*types.Var)
			bench := f.Decls[2].(*ast.FuncDecl)
			got := dormantSamePackageBenchmarkUses(p, v,
				map[*ast.FuncDecl]bool{bench: true}, map[*ast.FuncDecl]bool{bench: tc.omit})
			if got != tc.want {
				t.Fatalf("typed pruned benchmark uses = %v, want %v", got, tc.want)
			}
		})
	}
}
