package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func typedDirectStructMetadata(t *testing.T, src string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "metadata.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	path := "example.invalid/metadata"
	pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: pkg.Name(), ImportPath: path}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, stockReflectMetadata: true}
	c.collectDirectStructMetadata()
	return c, p, f
}

func TestDirectStructMetadataOwnsConcreteTypeAndTagIdentity(t *testing.T) {
	const source = "package p\nimport r \"reflect\"\n" +
		"type first struct{}; type second struct{}\n" +
		"func (first) Field() string { type S struct{ left int }; return r.TypeOf(S{}).Field(0).Name }\n" +
		"func (second) Field() string { type S struct{ right bool }; return (r.TypeOf(S{}).Field(0)).Name }\n" +
		"func tags() { type Row struct { A string `present:\"\" word:\"line\\nβ\"` }; " +
		"v, present := r.TypeOf(Row{}).Field(0).Tag.Lookup(\"present\"); " +
		"other, missing := r.TypeOf(Row{}).Field(0).Tag.Lookup(\"missing\"); " +
		"word := r.TypeOf(Row{}).Field(0).Tag.Get(\"word\"); _, _, _, _, _ = v, present, other, missing, word }\n"
	c, p, f := typedDirectStructMetadata(t, source)
	q := c.directStructMetadata
	if q == nil || len(q.reads) != 5 || len(q.decls) != 3 || !q.imports[f.Imports[0]] {
		t.Fatal("typed proven reads, local declarations, or exact import not found")
	}
	type scalar struct {
		value  string
		withOK bool
		ok     bool
	}
	want := map[scalar]int{
		{value: "left"}: 1, {value: "right"}: 1, {value: "line\nβ", ok: true}: 1,
		{withOK: true, ok: true}: 1, {withOK: true}: 1,
	}
	e := Emitter{c: c, p: p}
	for x, v := range q.reads {
		w := scalar{v.value, v.withOK, v.ok}
		if want[w] != 1 || e.emitDirectStructMetadata(x) == "" {
			t.Fatalf("unproved reflected metadata result %#v", w)
		}
		want[w]--
	}
}

func TestDirectStructMetadataKeepsMixedUseAndEffectsOutOfAdmission(t *testing.T) {
	const source = `package p
import r "reflect"
func live() int { return 7 }
func current(i int) {
	type Row struct { A int }
	_ = r.TypeOf(Row{}).Field(0).Name
	_ = Row{A:1}
	_ = r.TypeOf(Row{A:live()}).Field(0).Name
	_ = r.TypeOf(Row{}).Field(i).Name
}
`
	c, _, f := typedDirectStructMetadata(t, source)
	q := c.directStructMetadata
	if q == nil || len(q.reads) != 1 || len(q.decls) != 0 || q.imports[f.Imports[0]] {
		t.Fatal("metadata-only declaration bypass or opaque reflect import accepted an incomplete use graph")
	}
}
