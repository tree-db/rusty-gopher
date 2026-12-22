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

func TestFiniteValueRecordBareDiagnosticStringer(t *testing.T) {
	const base = "example.com/finite_format"
	fset := token.NewFileSet()
	imp := importer.ForCompiler(fset, "source", nil)
	// Use authentic stock fmt type bindings but an independent, authored
	// generic record. This is a typed policy test, not an upstream replay.
	generic := strings.Replace(finiteValueRecordExample, "func (r Ticket[U]) Text()", "func (r Ticket[U]) String()", 1)
	for _, test := range []struct {
		label, extra string
		want         bool
	}{
		{"certified", "", true},
		{"error-precedence", `
func (r Ticket[U]) Error() string {
	if r.ready { return label.Sprint(r.payload) }
	return label.Sprintf("other(%T)", r.payload)
}
`, false},
	} {
		t.Run(test.label, func(t *testing.T) {
			f, err := parser.ParseFile(fset, "carrier.go", generic+test.extra, parser.SkipObjectResolution|parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
				Defs: map[*ast.Ident]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			config := types.Config{Importer: imp, Sizes: types.SizesFor("gc", "amd64")}
			owner, err := config.Check(base, fset, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: base, Name: "testpkg"}, Type: owner, Files: []*ast.File{f}, Info: info}
			c := Compiler{fs: fset, pkgs: map[string]*Package{base: p}, genericContext: types.NewContext()}
			c.collectMutableRecords()
			origin := owner.Scope().Lookup("Ticket").Type().(*types.Named)
			if m := c.mutableRecordNames[origin]; m == nil || m.value == nil {
				t.Fatal("fixture should have a complete finite value-record plan")
			}
			n, err := types.Instantiate(c.genericContext, origin, []types.Type{types.Typ[types.String]}, true)
			if err != nil {
				t.Fatal(err)
			}
			e := Emitter{p: p, c: &c, test: true}
			diag, issue := readFormatDirective("%v", 1, true)
			if issue != "" || !diag.bareValue {
				t.Fatalf("bare diagnostic %%v not recognized: %v %q", diag, issue)
			}
			kind, fn := e.formatExtension(diag, n, true)
			if got := kind == stringerFormat && fn != nil; got != test.want {
				t.Fatalf("concrete Stringer admission %t; want %t", got, test.want)
			}
			if fn != nil {
				s := e.emitStaticTestStringer(f.Name, n, fn, "_record_snapshot")
				if !strings.Contains(s, "_record_g_Ticket_string::g_String(_record_snapshot)") {
					t.Fatalf("does not route the saved concrete receiver through its generated method: %s", s)
				}
			}
			for _, alt := range []string{"%+v", "%#v", "%s", "%q"} {
				d, issue := readFormatDirective(alt, 1, true)
				if issue != "" || d.bareValue {
					t.Fatalf("wrong distinction for %q: %v %q", alt, d, issue)
				}
				if _, other := e.formatExtension(d, n, true); other != nil {
					t.Fatalf("%q gained unintended Stringer support", alt)
				}
			}
			for _, other := range []types.Type{
				types.NewPointer(n), types.NewArray(n, 2), types.NewSlice(n), types.Universe.Lookup("any").Type(),
			} {
				if _, fn := e.formatExtension(diag, other, true); fn != nil {
					t.Fatalf("non-concrete diagnostic operand %s was admitted", other)
				}
			}
			asExample := e
			asExample.example = true
			if _, other := asExample.formatExtension(diag, n, true); other != nil {
				t.Fatal("stdout example gained unintended Stringer support")
			}
			if _, other := e.formatExtension(diag, n, false); other != nil {
				t.Fatal("non-diagnostic output gained unintended Stringer support")
			}
		})
	}
}
