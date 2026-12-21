package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"
)

func TestDormantExampleBase64TypedUse(t *testing.T) {
	const source = `package sample
import b64 "encoding/base64"
func Example_kept() {}
func Example_skipped() { _ = b64.StdEncoding }
func Example_other() { b64 := 3; _ = b64 }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "source_test.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	// Only type metadata: the exact package qualifier, not the spelling of
	// the alias or any actual codec call, determines use identity.
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Implicits: map[ast.Node]types.Object{},
	}
	conf := types.Config{Importer: importer.Default()}
	checked, err := conf.Check("example.test/dormant", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: checked, Info: info}
	obj := testImportObject(p, f.Imports[0])
	skipped := f.Decls[2].(*ast.FuncDecl)
	shadow := f.Decls[3].(*ast.FuncDecl)
	if got := omittedExampleImportBodies(p, f, obj, map[*ast.FuncDecl]bool{skipped: true}); !slices.Equal(got, []string{"Example_skipped"}) {
		t.Fatalf("typed omitted binding = %v", got)
	}
	if got := omittedExampleImportBodies(p, f, obj, map[*ast.FuncDecl]bool{shadow: true}); got != nil {
		t.Fatalf("retained use incorrectly admitted = %v", got)
	}
	if got := omittedExampleImportBodies(p, f, obj, nil); got != nil {
		t.Fatalf("missing omission incorrectly admitted = %v", got)
	}
}
