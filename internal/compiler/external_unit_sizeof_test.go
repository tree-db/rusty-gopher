package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExternalUnitSizeofImportProof(t *testing.T) {
	const source = `package sample_test
import (
	"testing"
	layout "unsafe"
)
type machineWord = uint
func TestWord(t *testing.T) {
	var operand machineWord
	const width uintptr = layout.Sizeof((operand))
	t.Log(width)
}
`
	for _, tc := range []struct {
		name, source, arch string
		selected, admitted bool
	}{
		{"checked", source, "amd64", true, true},
		{"wrong-checked-width", source, "386", true, false},
		{"no-selected-root", source, "amd64", false, false},
		{"mixed-builtin", source + "\nvar _ = layout.Alignof(uint(0))", "amd64", true, false},
		{"pointer-builtin", source + "\nvar _ = layout.Pointer(nil)", "amd64", true, false},
		{"pointer-operand", strings.ReplaceAll(strings.ReplaceAll(source, "operand machineWord", "operand *machineWord"), "((operand))", "((*operand))"), "amd64", true, false},
		{"other-type", strings.ReplaceAll(source, "machineWord = uint", "machineWord = uint64"), "amd64", true, false},
		{"nonconstant", source + "\nfunc width[T any](value T) uintptr { return layout.Sizeof(value) }", "amd64", true, false},
		{"unselected-helper", source + "\nfunc width() uintptr { return layout.Sizeof(uint(1)) }", "amd64", true, false},
		{"local-lookalike", strings.Replace(strings.Replace(source, "\n\tlayout \"unsafe\"", "", 1), "const width uintptr", "var width uintptr", 1) + "\nvar layout = struct{Sizeof func(uint) uintptr}{}\n", "amd64", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			const path = "sample_test.go"
			file, err := parser.ParseFile(fs, path, tc.source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:     map[ast.Expr]types.TypeAndValue{},
				Defs:      map[*ast.Ident]types.Object{},
				Uses:      map[*ast.Ident]types.Object{},
				Implicits: map[ast.Node]types.Object{},
			}
			cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", tc.arch)}
			pkg, err := cfg.Check("sample_test", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Package{Type: types.NewPackage("sample", "sample")}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}, externalOwner: owner}
			c := &Compiler{fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, externalUnitSizeofInputs: map[string][]byte{path: []byte(tc.source)}}
			originalUses := c.externalUnitSizeofUses(p)
			if !tc.selected {
				end := len(file.Decls) - 1
				dropTestRootFacts(info, file.Decls[end])
				file.Decls = file.Decls[:end]
			}
			c.planExternalUnitSizeof(p, originalUses)
			if got := len(p.externalUnitSizeofImports) == 1; got != tc.admitted {
				t.Fatalf("admitted %t, want %t", got, tc.admitted)
			}
		})
	}
}

func TestExternalUnitSizeofRefusesStaleCapturedSource(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "layout_test.go")
	original := []byte("package layout_test\n")
	c := &Compiler{root: root, externalUnitSizeofInputs: map[string][]byte{name: original}}
	if err := os.WriteFile(name, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.checkExternalUnitSizeofInputs(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte("package stale_test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "rust")
	if err := c.publish(out, "none"); err == nil || err.Error() != "external unit layout input changed after capture: layout_test.go" {
		t.Fatalf("stale source was not diagnosed: %v", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("output from stale proof: %v", err)
	}
}
