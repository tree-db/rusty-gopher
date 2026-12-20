package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

type closedStockWitnessImporter struct {
	testing *types.Package
}

func (i closedStockWitnessImporter) Import(path string) (*types.Package, error) {
	if path != "testing" {
		panic("unexpected witness import " + path)
	}
	return i.testing, nil
}

func closedStockWitness(t *testing.T, production, unit string) (*Compiler, *Package) {
	t.Helper()
	root := t.TempDir()
	fs := token.NewFileSet()
	prod, err := parser.ParseFile(fs, filepath.Join(root, "prod.go"), "package sample\n"+production, 0)
	if err != nil {
		t.Fatal(err)
	}
	test, err := parser.ParseFile(fs, filepath.Join(root, "prod_test.go"),
		"package sample\nimport \"testing\"\n"+unit, 0)
	if err != nil {
		t.Fatal(err)
	}
	opaque := types.NewPackage("testing", "testing")
	handle := types.NewTypeName(token.NoPos, opaque, "T", nil)
	named := types.NewNamed(handle, types.NewStruct(nil, nil), nil)
	opaque.Scope().Insert(handle)
	recv := types.NewVar(token.NoPos, opaque, "", types.NewPointer(named))
	args := types.NewVar(token.NoPos, opaque, "args", types.NewSlice(types.Universe.Lookup("any").Type()))
	named.AddMethod(types.NewFunc(token.NoPos, opaque, "Fatal",
		types.NewSignatureType(recv, nil, nil, types.NewTuple(args), nil, true)))
	opaque.MarkComplete()
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Scopes: map[ast.Node]*types.Scope{}, Implicits: map[ast.Node]types.Object{},
	}
	files := []*ast.File{prod, test}
	config := types.Config{Importer: closedStockWitnessImporter{opaque}}
	typed, err := config.Check("example.invalid/sample", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: typed, Info: info, Files: files}
	return &Compiler{fs: fs, root: root, files: map[string][]byte{}}, p
}

func TestClosedStockGraphRetainsInitializerCalls(t *testing.T) {
	c, p := closedStockWitness(t, `
var writes int
var Started = start()
func start() int { writes++; return writes }
func unrelated() {}
`, "func TestNamed(t *testing.T) { _ = Started }")
	c.retainClosedStockTestGraph(p)
	funcs := map[string]bool{}
	for _, d := range p.Files[0].Decls {
		if f, _ := d.(*ast.FuncDecl); f != nil {
			funcs[f.Name.Name] = true
		}
	}
	if !funcs["start"] || funcs["unrelated"] ||
		!strings.Contains(string(c.files["go2rust-closed-stock-test-graph.json"]), "example.invalid/sample.unrelated") {
		t.Fatalf("wrong reachable initializer functions: %v, %s", funcs, c.files["go2rust-closed-stock-test-graph.json"])
	}
}

func TestClosedStockGraphRefusesInitAndIndirectWriters(t *testing.T) {
	cases := []struct{ label, prod, unit, cause string }{
		{"init", "var target int\nfunc init(){ target++ }", "func TestNamed(t *testing.T) {}",
			"explicit init functions are not yet modeled"},
		{"escaping initializer", "var target int\nfunc writer(){ target++ }\nvar escaped = writer",
			"func TestNamed(t *testing.T) {}", "function values and method escapes"},
		{"implicit diagnostic method", "type Message struct{}\nfunc (Message) String() string { return \"effect\" }",
			"func TestNamed(t *testing.T) { t.Fatal(Message{}) }", "opaque test diagnostics require plain values"},
		{"indirect interface writer", "type Writer interface{ Write([]byte)(int,error) }\nvar sink Writer",
			"func TestNamed(t *testing.T) { if sink != nil { _,_ = sink.Write(nil) } }", "interface method dispatch"},
	}
	for _, row := range cases {
		t.Run(row.label, func(t *testing.T) {
			c, p := closedStockWitness(t, row.prod, row.unit)
			defer func() {
				r, ok := recover().(Reject)
				if !ok || r.Code != closedPackageInitFeature || !strings.Contains(r.Detail, row.cause) || len(c.files) != 0 {
					t.Fatalf("wrong closed stock graph refusal: %#v, files=%v", r, c.files)
				}
			}()
			c.retainClosedStockTestGraph(p)
		})
	}
}

func TestClosedStockFixturePrivateRecordRows(t *testing.T) {
	for _, tc := range []struct {
		name, fixtures, use string
		wantRow, wantTable  bool
	}{
		{"literal row copy", `var one = row{"a"+"b"}; var rows = []row{one,{ "z" }}`, "", true, true},
		{"later row mutation", `var one = row{"a"}; var rows = []row{one}`, `one.text = "z";`, false, true},
		{"row address escape", `var one = row{"a"}; var rows = []row{one}`, `_ = &one;`, false, true},
		{"literal table escape", `var one = row{"a"}; var rows = []row{one}`, `_ = &rows;`, true, false},
		{"nonliteral row", `var one = row{"a"}; var rows = []row{fromCall()}`, "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, p := closedStockWitness(t, `
type row struct { text string }
func fromCall() row { return row{"call"} }
`, tc.fixtures+"; func TestNamed(t *testing.T) { "+tc.use+" for _, r := range rows { _ = r } }")
			c.pkgs = map[string]*Package{p.Type.Path(): p}
			e := Emitter{c: c, p: p}
			rows := e.closedStockLiteralFixtureRows()
			got := map[string]bool{}
			for _, raw := range p.Files[1].Decls {
				d, _ := raw.(*ast.GenDecl)
				if d == nil || d.Tok != token.VAR {
					continue
				}
				for _, item := range d.Specs {
					s := item.(*ast.ValueSpec)
					got[s.Names[0].Name] = e.closedInitReadOnlyTestFixture(s, rows) != nil
				}
			}
			if len(got) != 2 || got["one"] != tc.wantRow || got["rows"] != tc.wantTable {
				t.Fatalf("fixture authorization = %v; want one=%v rows=%v", got, tc.wantRow, tc.wantTable)
			}
		})
	}
}
