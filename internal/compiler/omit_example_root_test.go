package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

type exampleRootWitnessImports map[string]*types.Package

func (i exampleRootWitnessImports) Import(path string) (*types.Package, error) {
	p := i[path]
	if p == nil {
		return nil, fmt.Errorf("unexpected witness import %q", path)
	}
	return p, nil
}

func newExampleRootWitness(t *testing.T, retained string) (*Compiler, *Package, *ast.File) {
	t.Helper()
	root, fs := t.TempDir(), token.NewFileSet()
	raw := `package witness

import (
	"example.invalid/extra"
	"testing"
)

var initialized = seed()
func init() { _ = initialized }
func seed() int { return 7 }
func onlyExampleHelper() int { return 4 }

func TestKeep(t *testing.T) {}
func TestDrop(t *testing.T) {}
func ExampleDrop() {
	_ = onlyExampleHelper()
	_ = extra.Number
	// Output:
}
func ExampleKeep() {
	// Output:
}
func ExampleDocumentationOnly() {}
`
	f, err := parser.ParseFile(fs, filepath.Join(root, "original_test.go"), raw+retained, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	testingPkg := types.NewPackage("testing", "testing")
	handle := types.NewTypeName(token.NoPos, testingPkg, "T", nil)
	types.NewNamed(handle, types.NewStruct(nil, nil), nil)
	testingPkg.Scope().Insert(handle)
	testingPkg.MarkComplete()
	extra := types.NewPackage("example.invalid/extra", "extra")
	extra.Scope().Insert(types.NewVar(token.NoPos, extra, "Number", types.Typ[types.Int]))
	extra.MarkComplete()
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
	}
	conf := types.Config{Importer: exampleRootWitnessImports{"testing": testingPkg, extra.Path(): extra}}
	files := []*ast.File{f}
	typed, err := conf.Check("example.invalid/witness", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: typed.Path()}, Type: typed, Info: info, Files: files}
	c := &Compiler{fs: fs, root: root, files: map[string][]byte{}, pkgs: map[string]*Package{typed.Path(): p}}
	return c, p, f
}

func TestExplicitExampleOmissionKeepsOriginalNonRoots(t *testing.T) {
	c, p, f := newExampleRootWitness(t, "")
	before := append([]ast.Decl(nil), f.Decls...)
	imports := append([]*ast.ImportSpec(nil), f.Imports...)
	if len(p.Info.InitOrder) != 1 {
		t.Fatalf("witness lost initialization before selection: %v", p.Info.InitOrder)
	}
	init := p.Info.InitOrder[0]
	c.selectTestRoots(p, nil, unitExamplesMode, nil, []string{"TestDrop"}, []string{"ExampleDrop"}, nil)

	var kept []ast.Decl
	for _, d := range before {
		if fn, ok := d.(*ast.FuncDecl); ok && (fn.Name.Name == "ExampleDrop" || fn.Name.Name == "TestDrop") {
			continue
		}
		kept = append(kept, d)
	}
	if len(p.Files) != 1 || p.Files[0] != f || len(f.Decls) != len(kept) || len(f.Imports) != len(imports) {
		t.Fatal("selection changed a file, import, or non-root count")
	}
	for i, d := range kept {
		if f.Decls[i] != d {
			t.Fatal("selection changed or reordered a retained declaration")
		}
	}
	for i, im := range imports {
		if im != f.Imports[i] || p.Info.Implicits[im] == nil {
			t.Fatal("selection removed a retained import binding")
		}
	}
	if len(p.Info.InitOrder) != 1 || p.Info.InitOrder[0] != init {
		t.Fatal("selection changed package initialization facts")
	}
	var receipt struct {
		RootOnly bool                `json:"root_only"`
		Roots    []testRootSelection `json:"roots"`
	}
	if err := json.Unmarshal(c.files["go2rust-test-selection.json"], &receipt); err != nil {
		t.Fatal(err)
	}
	if !receipt.RootOnly || len(receipt.Roots) != 4 {
		t.Fatalf("incorrect selection receipt: %+v", receipt)
	}
	for i, name := range []string{"TestKeep", "TestDrop", "ExampleDrop", "ExampleKeep"} {
		row := receipt.Roots[i]
		wantReason := ""
		switch name {
		case "TestDrop":
			wantReason = "original unit explicitly omitted by --omit-unit-root"
		case "ExampleDrop":
			wantReason = "original stdout Example explicitly omitted by --omit-example-root"
		}
		if row.Go != "original_test.go" || row.Name != name || row.Package != p.ImportPath ||
			row.Reason != wantReason || row.Selected != (wantReason == "") {
			t.Fatalf("incorrect row for %s: %+v", name, row)
		}
	}
}

func TestExplicitExampleOmissionNeedsRegisteredUnreferencedRoot(t *testing.T) {
	for _, tc := range []struct {
		name, source, reason string
		omit                 []string
	}{
		{"unregistered", "", "not a runnable stdout Example", []string{"ExampleDocumentationOnly"}},
		{"duplicate", "", "invalid or duplicate requested omitted Example", []string{"ExampleDrop", "ExampleDrop"}},
		{"called", "func helper() { ExampleDrop() }
", "retained code references skipped test root", []string{"ExampleDrop"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, p, _ := newExampleRootWitness(t, tc.source)
			defer func() {
				rejected, ok := recover().(Reject)
				if !ok || rejected.Code != "test-selection" || !strings.Contains(rejected.Detail, tc.reason) {
					t.Fatalf("expected %q from root selection, got %+v", tc.reason, rejected)
				}
			}()
			c.selectTestRoots(p, nil, unitExamplesMode, nil, nil, tc.omit, nil)
		})
	}
}
