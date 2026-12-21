package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func stringExtremumTestState(t *testing.T, source string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "extrema.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	files := []*ast.File{file}
	typ, err := new(types.Config).Check("example.invalid/extrema", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()}, Type: typ, Info: info, Files: files}
	return &Compiler{root: ".", fs: fs, pkgs: map[string]*Package{typ.Path(): p}}, p, file
}

func TestBuiltinStringExtremumPlanAndFences(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"typed local and rune", "func sample(s string, r rune) string { return max(string(r), (min)(s, \"z\")) }", 1},
		{"both admitted", "func sample(s string, r rune) string { a := (min)(s, \"z\"); return max(string(r), a) }", 2},
		{"one operand", "func sample(s string) string { return min(s) }", 1},
		{"constant remains folded", "func sample() string { return min(\"a\", \"z\") }", 0},
		{"integer unchanged", "func sample(x int) int { return min(x, 7) }", 0},
		{"named result", "type Text string; func sample(a Text) Text { return min(a, \"z\") }", 0},
		{"global not inert", "var global string; func sample(a string) string { return min(a, global) }", 0},
		{"shadowed", "func min(left, right string) string { return right }; func sample(a string) string { return min(a, \"z\") }", 0},
		{"other call not inert", "func text() string { return \"z\" }; func sample(a string) string { return min(a, text()) }", 0},
		{"closure outside scope", "func sample(a string) func() string { return func() string { return min(a, \"z\") } }", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, p, _ := stringExtremumTestState(t, "package extrema\n"+tc.body)
			c.collectBuiltinStringExtrema()
			if got := len(c.stringExtrema); got != tc.want {
				t.Fatalf("planned %d extrema; want %d", got, tc.want)
			}
			for _, check := range []plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder, plannedByteCapacity} {
				f := c.plannedFrontendFeatureFor(check, p)
				if tc.want == 0 && f != nil || tc.want != 0 && (f == nil || f.label != stringExtremumFeature) {
					t.Fatalf("unexpected guard %d: %#v", check, f)
				}
			}
		})
	}
}

func TestBuiltinStringExtremumChecksEnclosingSiblingOrder(t *testing.T) {
	// This source is only parsed and type checked. The ordinary input has
	// a valid index; the conservatively staged sibling proof still needs
	// to notice that an ordinary helper hides the string extremum.
	const source = `package extrema
func choose(s string) string { println(s); return min(s, "z") }
func consume(b byte, s string) {}
func safeExample() {
	s := "sample"
	i := 0
	consume(s[i], choose(s))
}
`
	c, p, file := stringExtremumTestState(t, source)
	c.collectBuiltinStringExtrema()
	if len(c.stringExtrema) != 1 {
		t.Fatal("expected the ordinary helper to enable the fence")
	}
	defer func() {
		got, ok := recover().(Reject)
		if !ok || got.Code != "unsupported" || got.Detail != stringExtremumOrderDiagnostic {
			t.Fatalf("expected enclosing typed sibling diagnostic, got %#v", got)
		}
	}()
	caller := file.Decls[2].(*ast.FuncDecl)
	(Emitter{c: c, p: p}).checkMapOrder(caller.Body)
}
