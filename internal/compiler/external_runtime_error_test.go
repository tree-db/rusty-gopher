package compiler

import (
	"crypto/sha256"
	"fmt"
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

func TestExternalRuntimeErrorManifestSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "example_test.go")
	const original = "package api_test\n"
	c := &Compiler{fs: token.NewFileSet(), externalUnitCandidates: map[string][]byte{path: []byte(original)}}
	file, err := c.parseGoFile(path)
	if err != nil || file.Name.Name != "api_test" {
		t.Fatalf("missing parser snapshot: %v", err)
	}
	if err := os.WriteFile(path, []byte("package changed_test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if raw, ok := c.arithmeticParserSource(path); !ok || string(raw) != original || len(c.externalUnitInputs) != 0 {
		t.Fatalf("manifest lost the independent parser snapshot: %q", raw)
	}
}

func TestExternalRuntimeErrorSDKPublication(t *testing.T) {
	for _, edit := range []string{"", "runtime/error.go", "runtime/panic.go", "math/bits/export_test.go", "runtime/cgo/abi_amd64.h", "../pkg/include/asm.h"} {
		t.Run(edit, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "src")
			const original = "original\n"
			for _, rel := range []string{"runtime/error.go", "runtime/panic.go", "math/bits/export_test.go", "runtime/cgo/abi_amd64.h", "../pkg/include/asm.h", "x_test.go"} {
				path := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(original), 0600); err != nil {
					t.Fatal(err)
				}
			}
			ordinary := map[string]GoPackage{"runtime": {Goroot: true, Standard: true, Dir: filepath.Join(root, "runtime"), GoFiles: []string{"error.go", "panic.go"}}}
			digest, ok := fmtStockInputsDigest(root, ordinary)
			if !ok {
				t.Fatal("invalid synthetic SDK")
			}
			c := &Compiler{root: root, files: map[string][]byte{"Cargo.toml": []byte("[workspace]\n")},
				externalUnitInputs: map[string][]byte{filepath.Join(root, "x_test.go"): []byte(original)},
				externalUnitSDK: &rebuiltTestSources{ordinary: ordinary, digest: digest,
					exportFile: filepath.Join(root, "math/bits/export_test.go"), exportDigest: fmt.Sprintf("%x", sha256.Sum256([]byte(original)))},
			}
			if edit != "" {
				if err := os.WriteFile(filepath.Join(root, edit), []byte("changed\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			out := filepath.Join(root, "output")
			err := c.publish(out, "none")
			if edit == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "rebuilt test source changed") {
				t.Fatalf("missed %s change: %v", edit, err)
			}
			if _, err := os.Lstat(out); !os.IsNotExist(err) {
				t.Fatalf("published stale recovery: %v", err)
			}
		})
	}
}

func TestExternalRuntimeErrorImportAndRootProof(t *testing.T) {
	const original = `package sample_test
import (
	sys "runtime"
	"testing"
)
func TestCompute(t *testing.T) {
	defer func() {
		if payload := recover(); payload == nil {
			t.Error("missing panic")
		} else if cause, matches := payload.(sys.Error); !matches || cause.Error() != "expected" {
			t.Errorf("wrong error %q", cause.Error())
		}
	}()
	panic("expected")
}
`
	for _, tc := range []struct {
		name          string
		source        string
		authenticated bool
		admitted      bool
	}{
		{"checked", original, true, true},
		{"no-rebuilt-export", original, false, false},
		{"mixed-runtime-use", original + "\nvar _ = sys.GOMAXPROCS", true, false},
		{"function-prologue", strings.Replace(original, "defer func()", `t.Error("prologue"); defer func()`, 1), true, false},
		{"indirect-recover", strings.Replace(original, "payload := recover()", "payload := indirect()", 1) + "\nfunc indirect() any { return recover() }", true, false},
		{"escaping-error", strings.Replace(original, `t.Errorf("wrong error %q", cause.Error())`, `t.Errorf("wrong error %v", cause)`, 1), true, false},
		{"other-defer", strings.Replace(original, `panic("expected")`, `defer func() {}(); panic("expected")`, 1), true, false},
		{"assertion-lookalike", strings.Replace(original, "payload.(sys.Error)", "payload.(Error)", 1) + "\ntype Error interface { Error() string; RuntimeError() }; var _ sys.Error", true, false},
		{"non-string-panic", strings.Replace(original, `panic("expected")`, "panic(1)", 1), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "sample_test.go", tc.source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
				Implicits:  map[ast.Node]types.Object{},
			}
			cfg := types.Config{Importer: importer.Default()}
			pkg, err := cfg.Check("sample_test", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Package{Type: types.NewPackage("sample", "sample")}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}, externalOwner: owner}
			if tc.authenticated {
				// The real export proof is exercised through the public
				// CLI. Here isolate the AST and object-identity checks.
				p.rebuiltRuntimeTesting = map[string]rebuiltTestExport{"runtime": {id: "fixture"}}
			}
			c := &Compiler{fs: fs, externalUnitCandidates: map[string][]byte{"sample_test.go": []byte(tc.source)}, stockArithmetic: &stockArithmeticPlan{pkg: owner}}
			c.planExternalRuntimeErrors(p)
			if (len(p.runtimeErrorImports) == 1 && len(p.runtimeErrorRoots) == 1) != tc.admitted {
				t.Fatalf("admitted imports %d and roots %d; expected admission %t",
					len(p.runtimeErrorImports), len(p.runtimeErrorRoots), tc.admitted)
			}
		})
	}
}

func TestExternalRuntimeErrorPublication(t *testing.T) {
	for _, phase := range []string{"before", "format", "unchanged", "missing-root", "missing-constant", "changed-constant"} {
		t.Run(phase, func(t *testing.T) {
			source := `package sample_test
import (
 "runtime"
 "testing"
)
func TestRecovery(t *testing.T) {
 defer func(){
  if x:=recover();x==nil{t.Error("no panic")}else if err,ok:=x.(runtime.Error); !ok||err.Error()!="division"{t.Error("wrong panic")}
 }()
 panic("division")
}`
			root := t.TempDir()
			name := filepath.Join(root, "only_test.go")
			fs := token.NewFileSet()
			inputs := map[string][]byte{}
			files := []*ast.File{}
			add := func(path, body string, captured bool) {
				raw := []byte(body)
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
				if captured {
					inputs[path] = raw
				}
				file, err := parser.ParseFile(fs, path, raw, parser.SkipObjectResolution)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, file)
			}
			constant := filepath.Join(root, "message_test.go")
			if strings.HasSuffix(phase, "constant") {
				source = strings.ReplaceAll(source, `"division"`, "expected")
				add(filepath.Join(root, "alias_test.go"), "package sample_test\nconst expected string = message", true)
				add(constant, "package sample_test\nconst message = \"division\"", phase != "missing-constant")
			}
			add(name, source, phase != "missing-root")
			add(filepath.Join(root, "irrelevant_test.go"), "package sample_test\nconst extra = 1", false)
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{}}
			cfg := types.Config{Importer: importer.Default()}
			pkg, err := cfg.Check("sample_test", fs, files, info)
			if err != nil {
				t.Fatal(err)
			}
			owner := &Package{Type: types.NewPackage("sample", "sample")}
			p := &Package{Type: pkg, Info: info, Files: files, externalOwner: owner, rebuiltRuntimeTesting: map[string]rebuiltTestExport{"runtime": {id: "fixture"}}}
			c := &Compiler{fs: fs, root: root, stockArithmetic: &stockArithmeticPlan{pkg: owner}, files: map[string][]byte{"Cargo.toml": []byte("[workspace]\n")}}
			c.externalUnitCandidates = inputs
			c.planExternalRuntimeErrors(p)
			if strings.HasPrefix(phase, "missing-") {
				if len(p.runtimeErrorRoots) != 0 || len(p.runtimeErrorImports) != 0 || len(c.externalUnitInputs) != 0 {
					t.Fatal("proof survived a missing required file")
				}
				return
			}
			if len(p.runtimeErrorRoots) != 1 {
				t.Fatal("no checked recovery plan")
			}
			mode := "none"
			switch phase {
			case "changed-constant":
				name = constant
				fallthrough
			case "before":
				if err := os.WriteFile(name, []byte("package changed_test\n"), 0600); err != nil {
					t.Fatal(err)
				}
			case "format":
				mode = "fmt"
				const edit = `#!/bin/sh
set -eu
if [ "$1" = fmt ]; then
 test -f "$4"
 echo 'package changed_test' > "$RECOVERY_INPUT"
else
 test "$1" = --version
 echo test-tool
fi
`
				for _, tool := range []string{"cargo", "rustfmt"} {
					if err := os.WriteFile(filepath.Join(root, tool), []byte(edit), 0700); err != nil {
						t.Fatal(err)
					}
				}
				t.Setenv("PATH", root)
				t.Setenv("RECOVERY_INPUT", name)
			}
			out := filepath.Join(root, "dest")
			err = c.publish(out, mode)
			if phase == "unchanged" {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(out, "Cargo.toml")); err != nil {
					t.Fatal(err)
				}
				return
			}
			if raw, e := os.ReadFile(name); e != nil || string(raw) != "package changed_test\n" {
				t.Fatalf("missing edit: %s %v", raw, e)
			}
			if err == nil || !strings.Contains(err.Error(), "input changed after capture: "+filepath.Base(name)) {
				t.Fatalf("stale recovery-only file reached publication: %v", err)
			}
			if _, err = os.Lstat(out); !os.IsNotExist(err) {
				t.Fatalf("unexpected published tree: %v", err)
			}
		})
	}
}
