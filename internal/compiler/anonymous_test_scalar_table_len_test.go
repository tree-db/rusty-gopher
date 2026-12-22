package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestAnonymousScalarTestTableLengthProof(t *testing.T) {
	// These are typed compiler fixtures only. The hosted proof independently
	// reaches the unchanged make/len, fill and sort in the original module.
	const source = `package proof

var rows = []struct{ text string }{{"left"}, {"right"}}
var notAConstTable = []struct{ text string }{{computed()}}
func computed() string { return "computed" }

func allocate() []string { return make([]string, len(rows)) }
func measureCapacity() int { return cap(rows) }
func measureDynamic() int { return len(notAConstTable) }
func measureShadow() int {
	rows := []struct{ text string }{{"one"}}
	return len(rows)
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "proof_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/anonymous-scalar-test-table"
	pkg, err := (&types.Config{}).Check(path, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, heapProfileName: heapMode}
	c.collectAnonymousTestScalarTableOrder()
	rows := pkg.Scope().Lookup("rows").(*types.Var)
	if !c.anonScalarTestTableLen[rows] || len(c.anonScalarTestTableLen) != 1 {
		t.Fatalf("only the exact private constant table should be admitted: %v", c.anonScalarTestTableLen)
	}
	e := Emitter{c: c, p: p, test: true}
	calls := map[string]*ast.CallExpr{}
	for _, raw := range file.Decls {
		fn, _ := raw.(*ast.FuncDecl)
		if fn == nil || fn.Name.Name == "computed" {
			continue
		}
		last := fn.Body.List[len(fn.Body.List)-1].(*ast.ReturnStmt)
		calls[fn.Name.Name] = last.Results[0].(*ast.CallExpr)
	}
	makeCall := calls["allocate"]
	length := makeCall.Args[1].(*ast.CallExpr)
	want := e.object(rows, rows.Name()) + ".with(|_g_table| _g_table.len())"
	if got := e.anonymousScalarTestTableLength(length); got != want {
		t.Fatalf("live length projection = %q; want %q", got, want)
	}
	if lowered := e.eval(makeCall, nil); !strings.Contains(lowered, "usize::try_from("+want+")") ||
		!strings.Contains(lowered, "::make(") || strings.Contains(lowered, ".clone()") {
		t.Fatalf("original metadata did not feed a fresh own backing: %s", lowered)
	}
	for _, name := range []string{"measureCapacity", "measureDynamic", "measureShadow"} {
		if got := e.anonymousScalarTestTableLength(calls[name]); got != "" {
			t.Fatalf("%s gained a table length admission: %s", name, got)
		}
	}
	withoutTest := e
	withoutTest.test = false
	if withoutTest.anonymousScalarTestTableLength(length) != "" {
		t.Fatal("production gained a test table admission")
	}
	c.heapProfileName = ""
	if e.anonymousScalarTestTableLength(length) != "" {
		t.Fatal("default lowering must remain unchanged")
	}
}
