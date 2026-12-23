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

func TestOrdinaryJSONNumberStringLengthAndCompoundKeepWrapper(t *testing.T) {
	const input = `package number
import "encoding/json"
func activate(v any) bool {
	switch v.(type) { case json.Number: return true; default: return false }
}
func consume(n, tail json.Number) int {
	n += "0"
	n += tail
	return len(n)
}
`
	fs := token.NewFileSet()
	p := typedOrdinaryAnyFormatPackage(t, fs, "example.org/number", input)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectOrdinaryAnyPackages()
	e := Emitter{c: c, p: p}
	body := p.Files[0].Decls[2].(*ast.FuncDecl).Body.List
	for i, want := range []string{".concat_number(crate::go_closed_any::JsonNumber(", ".concat_number((g_tail).clone())"} {
		got := e.stmt(body[i], nil)
		if !strings.Contains(got, "g_n = g_n.clone()") || !strings.Contains(got, want) {
			t.Fatalf("compound %d did not retain JsonNumber: %s", i, got)
		}
	}
	got := e.eval(body[2].(*ast.ReturnStmt).Results[0], types.Typ[types.Int])
	if !strings.Contains(got, ".into_text().len() as i64") || strings.Count(got, "g_n") != 1 {
		t.Fatal("byte length must read the underlying value once: ", got)
	}
}

func typedOrdinaryAnyFormatPackage(t *testing.T, fs *token.FileSet, path, input string) *Package {
	t.Helper()
	f, err := parser.ParseFile(fs, path+"/source.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits: map[ast.Node]types.Object{},
	}
	p, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{GoPackage: GoPackage{ImportPath: path, Name: p.Name()}, Type: p, Info: info, Files: []*ast.File{f}}
}

func TestOrdinaryAnyScalarFormattingSurvivesSeparateCollectionPackage(t *testing.T) {
	fs := token.NewFileSet()
	collection := typedOrdinaryAnyFormatPackage(t, fs, "example.org/collection", `package collection
func enabled(v any) bool {
	switch v.(type) { case []any: return true; default: return false }
}
`)
	scalar := typedOrdinaryAnyFormatPackage(t, fs, "example.org/scalar", `package scalar
import "fmt"
func guarded(v any) string {
	switch v.(type) { case int: return fmt.Sprint(v.(int)); default: return "" }
}
func local(n int) string {
	var v any = n
	return fmt.Sprint(v)
}
func open(v any) string { return fmt.Sprint(v) }
`)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{scalar.ImportPath: scalar, collection.ImportPath: collection}}
	c.collectOrdinaryAnyPackages()
	if !c.ordinaryAnyCollectionPackages[collection.Type] || c.ordinaryAnyCollectionPackages[scalar.Type] {
		t.Fatal("the independent collection must add variants without changing the scalar package opt-in")
	}
	e := Emitter{c: c, p: scalar}
	f := scalar.Files[0]
	guard := f.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt)
	got := e.ordinaryAnyTypeSwitch(guard, types.Typ[types.String])
	if !strings.Contains(got, "::Int(_g_case_value)") || !strings.Contains(got, "checked scalar formatting value") {
		t.Fatal("same-object scalar switch did not retain guarded formatting: ", got)
	}
	calls := func(fn, stmt int) *ast.CallExpr {
		return f.Decls[fn].(*ast.FuncDecl).Body.List[stmt].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	}
	local := calls(2, 1)
	if got := e.ordinaryAnyFmt(local, "Sprint"); !strings.Contains(got, "checked scalar formatting value") {
		t.Fatal("proven local scalar any did not retain exhaustive mixed-graph formatting: ", got)
	}
	if got := e.ordinaryAnyFmt(calls(3, 0), "Sprint"); got != "" {
		t.Fatal("unproved any crossing from another package must not gain a scalar format path: ", got)
	}
}

// Exercise the actual typed expression dispatch, rather than checking
// a spelling or executing a candidate that the compiler should refuse.
func TestOrdinaryJSONNumberUnderlyingReadsAndReboxing(t *testing.T) {
	const input = `package number
import "encoding/json"
func activate(v any) bool {
	switch v.(type) { case json.Number: return true; default: return false }
}
func consume(n, m json.Number) {
	a := n[0]
	b := n[1:]
	c := n + "0"
	d := n < m
	e := any(n)
	_, _, _, _, _ = a, b, c, d, e
}
`
	fs := token.NewFileSet()
	p := typedOrdinaryAnyFormatPackage(t, fs, "example.org/number", input)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.collectOrdinaryAnyPackages()
	e := Emitter{c: c, p: p}
	body := p.Files[0].Decls[2].(*ast.FuncDecl).Body.List
	for i, want := range []string{".into_text().get(", ".into_text()", ".concat_number(", ".bytes() < ", "::JsonNumber("} {
		expr := body[i].(*ast.AssignStmt).Rhs[0]
		got := e.eval(expr, p.Info.TypeOf(expr))
		if !strings.Contains(got, want) || strings.Count(got, "g_n") != 1 {
			t.Fatalf("typed Number operation %d must read once and use %q: %s", i, want, got)
		}
		if i == 1 && (!strings.Contains(got, ".view(") ||
			strings.HasPrefix(got, ordinaryJSONNumberRustType+"(") != e.ordinaryJSONNumber(p.Info.TypeOf(expr))) {
			t.Fatal("slice must keep exactly its checked Go result type: ", got)
		}
	}
}

func TestOrdinaryJSONNumberByteSpreadReadsTailOnce(t *testing.T) {
	const src = `package number
import "encoding/json"
func keep(v any) bool {
	switch v.(type) { case json.Number: return true; default: return false }
}
func addBytes(dst []byte, n json.Number) []byte {
	return append(dst, n...)
}
`
	fs := token.NewFileSet()
	p := typedOrdinaryAnyFormatPackage(t, fs, "example.org/number-spread", src)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}, heapClasses: "go1.26.3-linux-amd64-v1-heap"}
	c.collectOrdinaryAnyPackages()
	e := Emitter{p: p, c: c}
	f := p.Files[0].Decls[2].(*ast.FuncDecl)
	want := p.Info.Defs[f.Name].Type().(*types.Signature).Results().At(0).Type()
	r := f.Body.List[0].(*ast.ReturnStmt)
	got := e.eval(r.Results[0], want)
	if !c.usesStringAppend || !strings.Contains(got, ".append_borrowed_values(") ||
		!strings.Contains(got, ".into_text()).bytes()") || strings.Count(got, "g_n") != 1 ||
		strings.Count(got, "g_dst") != 1 || strings.Index(got, "g_dst") > strings.Index(got, "g_n") {
		t.Fatal("spread must evaluate the original destination then the retained Number's bytes exactly once: ", got)
	}
}
