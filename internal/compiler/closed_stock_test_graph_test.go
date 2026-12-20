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

func TestClosedStockRetainsOnlyTotalTaggedIntError(t *testing.T) {
	c, p := closedStockWitness(t, `
type active int64
type idle int64
type effectful int64
var counter int
func (active) Error() string { return "active renderer" }
func (idle) Error() string { return "unused renderer" }
func (effectful) Error() string { counter++; return "effectful renderer" }
func first() (int, error) { return 1, active(7) }
func second() error { return effectful(9) }
`, "func TestNamed(t *testing.T) { _, _ = first(); _ = second() }")
	c.retainClosedStockTestGraph(p)
	got := map[string]bool{}
	for _, raw := range p.Files[0].Decls {
		d, ok := raw.(*ast.FuncDecl)
		if !ok || d.Recv == nil {
			continue
		}
		fn := p.Info.Defs[d.Name].(*types.Func)
		named := fn.Type().(*types.Signature).Recv().Type().(*types.Named)
		got[named.Obj().Name()] = true
	}
	if !got["active"] || got["idle"] || got["effectful"] {
		t.Fatalf("wrong implicit error renderers retained: %v", got)
	}
}
