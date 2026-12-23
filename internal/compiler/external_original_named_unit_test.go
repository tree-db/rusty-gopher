package compiler

import (
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"
)

func TestSelectedExternalUnitRetainsCompleteCheckAndOriginalFiles(t *testing.T) {
	root := t.TempDir()
	fs := token.NewFileSet()
	check := func(importPath, sourceName, source string) *Package {
		t.Helper()
		f, err := parser.ParseFile(fs, filepath.Join(root, sourceName), source, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Scopes: map[ast.Node]*types.Scope{},
			Implicits: map[ast.Node]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		p, err := (&types.Config{Importer: importer.Default()}).Check(importPath, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: importPath, Name: p.Name()},
			Type: p, Info: info, Files: []*ast.File{f}}
	}
	primary := check("example.invalid/library", "library.go", "package library; const Value = 1")
	external := check("example.invalid/library_test", "library_test.go", `package library_test
import "testing"
func helper() int { return 7 }
func TestKeep(t *testing.T) { if helper() != 7 { t.Error("value") } }
func TestOther(t *testing.T) { if helper() < 0 { t.Error("value") } }
`)
	full := external.Files[0]
	fullInfo := external.Info
	other := full.Decls[len(full.Decls)-1].(*ast.FuncDecl)
	obj := fullInfo.Defs[other.Name]
	c := &Compiler{fs: fs, root: root, externalOriginalUnitRequest: "TestKeep",
		pkgs: map[string]*Package{primary.ImportPath: primary, external.ImportPath: external}, files: map[string][]byte{}}
	c.selectTestRoots(primary, external, unitExamplesMode, nil, nil, nil, nil)
	got := c.externalOriginalUnit
	if got == nil || got.decl.Name.Name != "TestKeep" || got.primary != primary || got.external != external {
		t.Fatalf("wrong external unit selection: %#v", got)
	}
	if original := got.typedGraphs[external]; original.files[0] != full || original.info != fullInfo ||
		len(original.files[0].Decls) != 4 || original.info.Defs[other.Name] != obj {
		t.Fatal("the external original source and full checked declarations must survive selection")
	}
	if len(external.Files[0].Decls) != 3 || external.Files[0].Decls[1] != full.Decls[1] ||
		external.Info.Defs[other.Name] != nil || external.Type.Scope().Lookup("TestOther") != obj {
		t.Fatal("only the excluded harness root may disappear in the Rust emission view")
	}
	var manifest struct {
		Mode         string
		ExternalUnit string `json:"external_unit"`
		RootOnly     bool   `json:"root_only"`
		Roots        []testRootSelection
	}
	if err := json.Unmarshal(c.files["go2rust-test-selection.json"], &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Mode != "external-unit" || manifest.ExternalUnit != "TestKeep" || !manifest.RootOnly ||
		len(manifest.Roots) != 2 || !manifest.Roots[0].Selected || manifest.Roots[1].Selected {
		t.Fatalf("dishonest selected root receipt: %#v", manifest)
	}
}
