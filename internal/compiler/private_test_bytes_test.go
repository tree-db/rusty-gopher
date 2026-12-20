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
	const stockTesting = `type common struct{}
type T struct{ common }
func (*common) Errorf(format string, args ...any) {}
func (*common) Fatalf(format string, args ...any) {}
`
	for _, tc := range []struct {
		name string
		use  string
		want bool
		mock string
	}{
		{"quoted after padded hex", `t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, true, ""},
		{"escaped percent and UTF-8", `t.Errorf("%% code=%#04x, bytes=%s", rune(65), b)`, true, ""},
		{"quoted another operand", `t.Errorf("code=%q, bytes=%#04x", rune(65), b)`, false, ""},
		{"malformed count", `t.Errorf("code=%#04x, bytes=%q/%q", rune(65), b)`, false, ""},
		{"capacity observed", `_ = cap(b); t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, false, ""},
		{"backing mutation", `b[0] = 'x'; t.Errorf("code=%#04x, bytes=%q", rune(65), b)`, false, ""},
		{"bounded view and byte quote", `v := b[0:len(b)-1]; t.Errorf("%q", v)`, true, ""},
		{"bounded view and string copy", `v := b[:len(b)-1]; _ = string(v)`, true, ""},
		{"view cap", `v := b[:len(b)-1]; _ = cap(v); t.Errorf("%q", v)`, false, ""},
		{"three-index window", `v := b[:len(b)-1:len(b)]; t.Errorf("%q", v)`, false, ""},
		{"wrong header", `other := []byte("longer"); v := b[:len(other)-1]; t.Errorf("%q", v)`, false, ""},
		{"potential growth", `v := b[:len(b)-(-1)]; t.Errorf("%q", v)`, false, ""},
		{"shadowed len", `len := func(x []byte) int { return 4 }; v := b[:len(b)-1]; t.Errorf("%q", v)`, false, ""},
		{"opaque consumer", `v := b[:len(b)-1]; _ = struct{ bytes []byte }{v}; t.Errorf("%q", v)`, false, ""},
		{"view backing write", `v := b[:len(b)-1]; v[0] = 'x'; t.Errorf("%q", v)`, false, ""},
		{"view rebinding", `v := b[:len(b)-1]; v = nil; t.Errorf("%q", v)`, false, ""},
		{"source address", `v := b[:len(b)-1]; _ = &b; t.Errorf("%q", v)`, false, ""},
		{"source rebinding", `v := b[:len(b)-1]; b = nil; t.Errorf("%q", v)`, false, ""},
		{"wrong test object", `other := new(testing.T); other.Errorf("%q", b)`, false, ""},
		{"stock Fatalf promotion", `t.Fatalf("%q", b)`, true, ""},
		{"direct lookalike", `t.Errorf("%q", b)`, false, `type T struct{}; func (*T) Errorf(format string, args ...any) {}`},
		{"wrong embedding", `t.Errorf("%q", b)`, false, `type other struct{}; type T struct{ other }; func (*other) Errorf(format string, args ...any) {}`},
		{"embedded pointer", `t.Errorf("%q", b)`, false, `type common struct{}; type T struct{ *common }; func (*common) Errorf(format string, args ...any) {}`},
		{"extra promotion hop", `t.Errorf("%q", b)`, false, `type common struct{}; type middle struct{common}; type T struct{middle}; func (*common) Errorf(format string, args ...any) {}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mock := tc.mock
			if mock == "" {
				mock = stockTesting
			}
			testingFile, err := parser.ParseFile(fs, "testing.go", "package testing\n"+mock, 0)
			if err != nil {
				t.Fatal(err)
			}
			testingPkg, err := (&types.Config{}).Check("testing", fs, []*ast.File{testingFile}, nil)
			if err != nil {
				t.Fatal(err)
			}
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
