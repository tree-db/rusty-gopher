package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestReadableLiteralMathClosesQualifierUses(t *testing.T) {
	// The test only type-checks and walks ordinary Go, not the profile
	// driver or compiled candidates. The original CLI verifies the profile.
	for _, test := range []struct {
		name, source string
		want         int
	}{
		{"implicit", "package p; import \"math\"; func f() { _ = math.Sin(0.125) }", 1},
		{"alias", "package p; import m \"math\"; func f() { _ = m.Sin(1); _ = m.Sin(2) }", 2},
		{"mixed", "package p; import m \"math\"; func f() { _ = m.Sin(1); _ = m.Pi }", 0},
		{"runtime", "package p; import \"math\"; func f(x int) { _ = math.Sin(float64(x)) }", 0},
		{"value", "package p; import \"math\"; func f() { _ = math.Sin(1); _ = math.Sin }", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "constant.go", test.source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:     map[ast.Expr]types.TypeAndValue{},
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Implicits: map[ast.Node]types.Object{},
			}
			files := []*ast.File{file}
			pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check("probe", fs, files, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: files}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{"probe": p}, standardLiteralMath: true}
			plan := c.planReadableLiteralMath(p, file)
			if len(plan.calls) != test.want || (len(plan.imports) != 0) != (test.want != 0) {
				t.Fatalf("got %d calls and %d imports; want %d calls or no proof", len(plan.calls), len(plan.imports), test.want)
			}
			c.allowHostTrig = true
			host := c.planReadableLiteralMath(p, file)
			if len(host.calls) != 0 || len(host.imports) != 0 {
				t.Fatal("the readable fold plan must not admit host trigonometry")
			}
		})
	}
}
