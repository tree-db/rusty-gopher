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
	selector := func(decls, value string) string {
		body := strings.Replace(source, "var operand machineWord", "var operand wrapper", 1)
		return strings.Replace(body, "((operand))", "("+value+")", 1) + "\n" + decls
	}
	for _, tc := range []struct {
		name, source, arch string
		selected, admitted bool
	}{
		{"checked", source, "amd64", true, true},
		{"separate-alias", source, "amd64", true, true},
		{"explicit-field", selector("type wrapper struct{ Word uint }", "operand.Word"), "amd64", true, true},
		{"embedded-field", selector("type word struct{ Word uint }; type wrapper struct{ word }", "operand.Word"), "amd64", true, true},
		{"embedded-pointer-field", selector("type word struct{ Word uint }; type wrapper struct{ *word }", "operand.Word"), "amd64", true, false},
		{"value-receiver", selector("type wrapper struct{}; func(wrapper) Value() uint{return 0}", "operand.Value()"), "amd64", true, true},
		{"implicit-address", selector("type wrapper struct{}; func(*wrapper) Value() uint{return 0}", "operand.Value()"), "amd64", true, false},
		{"embedded-pointer-method", selector("type word struct{}; func(word) Value() uint{return 0}; type wrapper struct{ *word }", "operand.Value()"), "amd64", true, false},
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
			const aliasPath = "alias_test.go"
			const alias = "type machineWord = uint"
			const aliasSource = "package sample_test\n" + alias
			split := tc.name == "separate-alias"
			if split {
				tc.source = strings.Replace(tc.source, alias, "", 1)
				tc.source = strings.Replace(tc.source, "var operand machineWord", "var operand uint", 1)
				tc.source = strings.Replace(tc.source, "((operand))", "(machineWord(operand))", 1)
			}
			file, err := parser.ParseFile(fs, path, tc.source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Implicits:  map[ast.Node]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", tc.arch)}
			files := []*ast.File{file}
			inputs := map[string][]byte{path: []byte(tc.source)}
			if split {
				decl, err := parser.ParseFile(fs, aliasPath, aliasSource, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, decl)
				inputs[aliasPath] = []byte(aliasSource)
			}
			pkg, err := cfg.Check("sample_test", fs, files, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Package{Type: types.NewPackage("sample", "sample")}
			p := &Package{Type: pkg, Info: info, Files: files, externalOwner: owner}
			c := &Compiler{fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, externalUnitSizeofInputs: inputs}
			originalUses := c.externalUnitSizeofUses(p)
			c.externalUnitSizeofInputs["unused_test.go"] = []byte("package sample_test")
			if !tc.selected {
				end := len(file.Decls) - 1
				dropTestRootFacts(info, file.Decls[end])
				file.Decls = file.Decls[:end]
			}
			c.planExternalUnitSizeof(p, originalUses)
			if split && (len(p.externalUnitSizeofAliases) != 1 || string(c.externalUnitSizeofInputs[aliasPath]) != aliasSource) {
				t.Fatal("separate alias declaration lost its checked bytes")
			}
			if _, kept := c.externalUnitSizeofInputs["unused_test.go"]; kept {
				t.Fatal("unrelated file retained as a layout proof")
			}
			if _, kept := c.externalUnitSizeofInputs[path]; kept != tc.admitted {
				t.Fatalf("layout proof retained %t, want %t", kept, tc.admitted)
			}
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

func TestExternalUnitSizeofRechecksAtRename(t *testing.T) {
	root := t.TempDir()
	input := filepath.Join(root, "layout_test.go")
	raw := []byte("package layout_test\n")
	if err := os.WriteFile(input, raw, 0600); err != nil {
		t.Fatal(err)
	}
	c := &Compiler{
		root:                     root,
		files:                    map[string][]byte{"Cargo.toml": []byte("[workspace]\n")},
		externalUnitSizeofInputs: map[string][]byte{input: raw},
	}
	// Make the edit synchronously during formatting, after writes to the stage.
	tool := `#!/bin/sh
set -eu
if [ "$1" = fmt ]; then
  test -f "$4"
  echo 'package revised_test' > "$LAYOUT_INPUT"
else
  test "$1" = --version
  echo test-tool
fi
`
	for _, name := range []string{"cargo", "rustfmt"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(tool), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", root)
	t.Setenv("LAYOUT_INPUT", input)
	out := filepath.Join(root, "rust")
	err := c.publish(out, "fmt")
	if edited, readErr := os.ReadFile(input); readErr != nil || string(edited) != "package revised_test\n" {
		t.Fatalf("postprocess edit did not occur: %s, %v, publish %v", edited, readErr, err)
	}
	if err == nil || err.Error() != "external unit layout input changed after capture: layout_test.go" {
		t.Fatalf("missing publication refusal: %v", err)
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Fatalf("published stale output: %v", err)
	}
}
