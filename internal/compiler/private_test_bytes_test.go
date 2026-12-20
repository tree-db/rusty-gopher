package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivateTestByteDiagnosticTracksOperand(t *testing.T) {
	fs := token.NewFileSet()
	testingFile, err := parser.ParseFile(fs, "testing.go", `package testing
type T struct{}
func (*T) Errorf(format string, args ...any) {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	testingPkg, err := (&types.Config{}).Check("testing", fs, []*ast.File{testingFile}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		use  string
		want bool
	}{
		{"quoted after padded hex", `t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, true},
		{"escaped percent and UTF-8", `t.Errorf("%% code=%#04x, bytes=%s", rune(65), b)`, true},
		{"quoted another operand", `t.Errorf("code=%q, bytes=%#04x", rune(65), b)`, false},
		{"malformed count", `t.Errorf("code=%#04x, bytes=%q/%q", rune(65), b)`, false},
		{"capacity observed", `_ = cap(b); t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, false},
		{"backing mutation", `b[0] = 'x'; t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, false},
		{"wrong test object", `other := new(testing.T); other.Errorf("%q", b)`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "package fixture\nimport \"testing\"\nfunc source() string { return \"abc\" }\n" +
				"func TestFixture(t *testing.T) { b := []byte(source()); " + tc.use + " }"
			file, err := parser.ParseFile(fs, "fixture_test.go", src, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			cfg := types.Config{Importer: closedStockWitnessImporter{testingPkg}}
			pkg, err := cfg.Check("example.invalid/fixture", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
			fn := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			sig := info.Defs[fn.Name].Type().(*types.Signature)
			c.planPrivateReadOnlyTestBytes(p, fn.Body, sig.Params().At(0))
			assignment := fn.Body.List[0].(*ast.AssignStmt)
			site := assignment.Rhs[0].(*ast.CallExpr)
			if got := c.privateReadOnlyTestBytes[site]; got != tc.want {
				t.Fatalf("contents-only authorization = %v, want %v", got, tc.want)
			}
		})
	}
}
