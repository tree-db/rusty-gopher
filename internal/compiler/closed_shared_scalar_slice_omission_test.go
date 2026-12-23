package compiler

import (
	"bytes"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestClosedSharedValueOmittedDeclarationAndImportGuards(t *testing.T) {
	for _, external := range []bool{false, true} {
		owner := "same-package"
		path := "example.invalid/p"
		if external {
			owner = "external-test"
			path += "_test"
		}
		t.Run(owner, func(t *testing.T) {
			cases := []struct {
				name, source, detail string
				retainedImport bool
			}{
				{"plain", "const N = 1; func help() int { return N }", "", false},
				{"init", "func init() {}", "omitted test declaration could have an unproved effect", false},
				{"variable", "var counter int", "omitted test declaration may initialize a variable", false},
				{"outside-import", `import "strings"; func help() string { return strings.TrimSpace(" a ") }`, "omitted-only import may initialize an unselected package", false},
				{"retained-import", `import "strings"; func help() string { return strings.TrimSpace(" a ") }`, "", true},
			}
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					const physical = "/checked/omitted_test.go"
					fs := token.NewFileSet()
					f, err := parser.ParseFile(fs, physical, "package p\n"+tc.source+"\n", parser.SkipObjectResolution)
					if err != nil {
						t.Fatal(err)
					}
					info := &types.Info{
						Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
						Implicits: map[ast.Node]types.Object{},
					}
					pkg, err := (&types.Config{Importer: importer.Default()}).Check(path, fs, []*ast.File{f}, info)
					if err != nil {
						t.Fatal(err)
					}
					p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
					primary := p
					var ext *Package
					if external {
						primary = &Package{Type: types.NewPackage("example.invalid/p", "p")}
						ext = p
					}
					c := &Compiler{fs: fs, root: "/checked"}
					std := map[string]bool{"strings": tc.retainedImport}
					approved := map[*ast.ImportSpec]bool{}
					got := func() (value any) {
						defer func() { value = recover() }()
						c.checkSharedValueOmittedDeclarations(p, primary, ext, f, std, approved)
						return nil
					}()
					if tc.detail == "" {
						if got != nil || len(approved) != len(f.Imports) {
							t.Fatalf("proved omission should remain admitted: %#v", got)
						}
						return
					}
					r, ok := got.(Reject)
					if !ok || r.Code != closedSharedValueUnitLoadMode || r.Path != "omitted_test.go" ||
						r.Line != 2 || r.Detail != tc.detail || len(approved) != 0 {
						t.Fatalf("expected specific closed omission diagnostic, got %#v", got)
					}
				})
			}
		})
	}
}

func TestClosedSharedValueTestReceiptUsesCapturedBytes(t *testing.T) {
	const path = "/checked/selected_test.go"
	raw := []byte("package p\nfunc help() {}\n")
	c := &Compiler{parsedOriginalInputs: map[string][]byte{path: raw}}
	got, err := c.selectedOriginalTestBytes(path)
	if err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("receipt must read the already checked parser input: %q %v", got, err)
	}
	if _, err := c.selectedOriginalTestBytes("/checked/not-selected.go"); err == nil {
		t.Fatal("a different input must not be assigned the captured test's receipt")
	}
}
