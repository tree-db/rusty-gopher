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
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestExternalRuntimeErrorBoundedDigest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input")
	var buf [1024]byte
	for _, size := range []int{0, len(buf), 2<<20 + 1} {
		body := []byte(strings.Repeat("s", size))
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
		st, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got, ok := rebuiltFileDigest(path, st, buf[:]); !ok || got != sha256.Sum256(body) {
			t.Fatalf("digest differs for %d bytes", size)
		}
		if err := os.Truncate(path, st.Size()+1); err != nil {
			t.Fatal(err)
		}
		if _, ok := rebuiltFileDigest(path, st, buf[:]); ok {
			t.Fatal("hashed a grown file")
		}
		if err := os.Rename(path, path+".old"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, body, 0600); err != nil {
			t.Fatal(err)
		}
		if _, ok := rebuiltFileDigest(path, st, buf[:]); ok {
			t.Fatal("hashed a replacement with the same length")
		}
	}
}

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

func TestExternalRuntimeErrorOrdinaryManifestSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example_test.go")
	original := "package bits_test\nfunc Example() {}\n//" + strings.Repeat("x", 1<<20)
	owner := &Package{GoPackage: GoPackage{Dir: dir, Goroot: true, Standard: true, XTestGoFiles: []string{"example_test.go"}}}
	for _, mode := range []string{"plain", "ordinary", "capacity", "strict"} {
		t.Run(mode, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			c := &Compiler{root: dir, fs: token.NewFileSet(), stockArithmetic: &stockArithmeticPlan{pkg: owner, packageSource: map[string][]byte{filepath.Join(dir, "bits.go"): []byte("package bits\n")}}}
			switch mode {
			case "strict":
				c.parsedOriginalInputs = map[string][]byte{}
			case "ordinary":
				c.parsedOrdinaryOriginalInputs = map[string][]byte{}
			case "capacity":
				c.parsedByteCapInputs = map[string][]byte{}
			}
			c.captureExternalUnitInputs(owner)
			file, err := c.parseGoFile(path)
			if mode == "strict" {
				if err == nil || file != nil {
					t.Fatal("bypassed strict reader")
				}
				return
			}
			if err != nil || file.Name.Name != "bits_test" {
				t.Fatalf("ordinary parser: %v", err)
			}
			if err := os.WriteFile(path, []byte("package changed_test\n"), 0600); err != nil {
				t.Fatal(err)
			}
			raw, ok := c.arithmeticParserSource(path)
			if mode == "ordinary" {
				raw, ok = c.capturedOriginalSource(path)
			}
			if mode == "capacity" {
				raw, ok = c.parsedByteCapInputs[path]
			}
			digest, err := c.manifestSourceDigest(path, raw, ok)
			if err != nil || digest != sha256.Sum256([]byte(original)) {
				t.Fatal("manifest lost the bytes of the large example")
			}
			if mode == "plain" && c.externalUnitSelection.parsed[path].size != int64(len(original)) {
				t.Fatal("lost ordinary sibling length")
			}
			if _, ok := c.externalUnitCandidates[path]; ok || len(c.externalUnitInputs) != 0 {
				t.Fatal("gave ordinary bytes strict proof authority")
			}
		})
	}
}

func TestExternalRuntimeErrorFmtManifestHasNoObserverAuthority(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example_test.go")
	const original = "package bits_test\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	owner := &Package{GoPackage: GoPackage{Dir: dir, Goroot: true, Standard: true, XTestGoFiles: []string{"example_test.go"}}}
	c := &Compiler{root: dir, fs: token.NewFileSet(), stockArithmetic: &stockArithmeticPlan{packageSource: map[string][]byte{
		filepath.Join(dir, "bits.go"): []byte("package bits\n"),
	}}}
	c.captureExternalUnitSelection(owner, false)
	if _, err := c.parseGoFile(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("package changed_test\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.arithmeticParserSource(path); ok || len(c.externalUnitCandidates) != 0 {
		t.Fatal("gave the fmt parser manifest recovery proof authority")
	}
	if digest, err := c.manifestSourceDigest(path, nil, false); err != nil || digest != sha256.Sum256([]byte(original)) {
		t.Fatalf("fmt manifest lost the actual parser bytes: %v", err)
	}
}

// Exercise Go's actual file selection. A digest of the first list alone
// cannot see a new file or a changed build constraint in an ignored file.
func TestExternalRuntimeErrorSDKPublication(t *testing.T) {
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, edit, replacement, want string
		stage, observer, fmtOnly      bool
	}{
		{name: "unchanged", observer: true},
		{name: "runtime implementation", edit: "runtime/error.go", want: "rebuilt test source changed", observer: true},
		{name: "runtime panic", edit: "runtime/panic.go", want: "rebuilt test source changed", observer: true},
		{name: "test export", edit: "math/bits/export_test.go", want: "rebuilt test source changed", observer: true},
		{name: "cgo header", edit: "runtime/cgo/abi_amd64.h", want: "rebuilt test source changed", observer: true},
		{name: "header", edit: "../pkg/include/asm.h", want: "rebuilt test source changed", observer: true},
		{name: "SDK only", stage: true},
		{name: "fmt only", stage: true, fmtOnly: true},
		{name: "fmt new active file", stage: true, fmtOnly: true, edit: "fmt/new_linux.go", replacement: "package fmt\n", want: "fmt dependency closure"},
		{name: "fmt new ignored sibling", stage: true, fmtOnly: true, edit: "math/bits/new_windows_test.go", replacement: "package bits_test\n"},
		{name: "staged implementation", stage: true, edit: "runtime/error.go", want: "rebuilt test source changed"},
		{name: "staged export", stage: true, edit: "math/bits/export_test.go", want: "rebuilt test source changed"},
		{name: "new active SDK file", stage: true, edit: "testing/new.go", replacement: "package testing\nfunc init(){}\n", want: "runtime/testing dependency closure"},
		{name: "activated SDK file", stage: true, edit: "testing/other.go", replacement: "package testing\nfunc init(){}\n", want: "runtime/testing dependency closure"},
		{name: "new ignored SDK file", stage: true, edit: "testing/new_windows.go", replacement: "package testing\n"},
		{name: "new sibling", stage: true, edit: "math/bits/extra_test.go", replacement: "package bits_test\ntype uint = uint32\n", want: "external unit selection changed"},
		{name: "ordinary sibling shadows uint", stage: true, edit: "math/bits/big_test.go", replacement: "package bits_test\ntype uint = uint32\n", want: "external unit input changed"},
		{name: "strict sibling shadows uint", stage: true, edit: "math/bits/small_test.go", replacement: "package bits_test\ntype uint = uint32\n", want: "external unit input changed"},
		{name: "before stage sibling", edit: "math/bits/small_test.go", replacement: "package bits_test\ntype uint = uint32\n", want: "external unit input changed", observer: true},
		{name: "noncandidate", stage: true, edit: "math/bits/README.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sdk := t.TempDir()
			root := filepath.Join(sdk, "src")
			if err := os.Mkdir(filepath.Join(sdk, "bin"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(goPath, filepath.Join(sdk, "bin", filepath.Base(goPath))); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{
				"runtime/error.go": "package runtime\n", "runtime/panic.go": "package runtime\n",
				"runtime/cgo/abi_amd64.h": "original\n", "../pkg/include/asm.h": "original\n",
				"testing/testing.go": "package testing\nimport _ \"math/bits\"\n",
				"testing/other.go":   "//go:build windows\n\npackage testing\n",
				"fmt/doc.go":         "package fmt\nimport _ \"math/bits\"\n",
				"math/bits/bits.go":  "package bits\n", "math/bits/export_test.go": "package bits\n",
				"math/bits/big_test.go":   "package bits_test\n//" + strings.Repeat("x", 1<<20),
				"math/bits/small_test.go": "package bits_test\n",
			}
			for name, body := range files {
				file := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			paths, closure := []string{"runtime", "testing"}, "runtime/testing"
			if tc.fmtOnly {
				paths, closure = []string{"fmt"}, "fmt"
			}
			rows, err := readOrdinaryRebuiltInputs(externalUnitList(sdk, paths...), "synthetic SDK")
			if err != nil {
				t.Fatal(err)
			}
			digest, ok := fmtStockInputsDigest(root, rows)
			if !ok {
				t.Fatal("invalid synthetic SDK")
			}
			owner := rows["math/bits"]
			if len(owner.XTestGoFiles) != 2 {
				t.Fatalf("unexpected source selection: %v", owner.XTestGoFiles)
			}
			exportFile := "math/bits/export_test.go"
			production := filepath.Join(owner.Dir, "bits.go")
			c := &Compiler{root: root, fs: token.NewFileSet(), files: map[string][]byte{"Cargo.toml": []byte("[workspace]\n")},
				stockArithmetic: &stockArithmeticPlan{packageSource: map[string][]byte{production: []byte(files["math/bits/bits.go"])}},
				externalUnitSDK: &rebuiltTestSources{list: externalUnitList(sdk, paths...), digest: digest, closure: closure,
					exportFile: filepath.Join(root, exportFile), exportDigest: fmt.Sprintf("%x", sha256.Sum256([]byte(files[exportFile])))},
			}
			c.captureExternalUnitInputs(&Package{GoPackage: owner})
			for _, name := range owner.XTestGoFiles {
				if _, err := c.parseGoFile(filepath.Join(owner.Dir, name)); err != nil {
					t.Fatal(err)
				}
			}
			if tc.observer {
				c.retainExternalUnitInputs(nil)
			}
			mode := "none"
			path := ""
			if tc.edit != "" {
				path = filepath.Join(root, tc.edit)
			}
			replacement := tc.replacement
			if replacement == "" {
				replacement = "changed\n"
			}
			if tc.stage {
				stageExternalUnitEdit(t, path, replacement)
				mode = "fmt"
			} else if path != "" {
				if err := os.WriteFile(path, []byte(replacement), 0600); err != nil {
					t.Fatal(err)
				}
			}
			out := filepath.Join(root, "output")
			err = c.publish(out, mode)
			if path != "" {
				if current, readErr := os.ReadFile(path); readErr != nil || string(current) != replacement {
					t.Fatalf("edit did not occur: %v (%v)", readErr, err)
				}
			}
			if tc.want == "" {
				if err != nil {
					t.Fatal(err)
				}
				if _, err := os.Stat(filepath.Join(out, "Cargo.toml")); err != nil {
					t.Fatal(err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tc.want) {
					t.Fatalf("want %q, got %v", tc.want, err)
				}
				if _, err := os.Lstat(out); !os.IsNotExist(err) {
					t.Fatal("published stale recovery")
				}
			}
			if stages, err := filepath.Glob(filepath.Join(root, ".go2rust-stage-*")); err != nil || len(stages) != 0 {
				t.Fatal("left staged output")
			}
		})
	}
}

func stageExternalUnitEdit(t *testing.T, path, replacement string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell postprocessor")
	}
	bin := t.TempDir()
	script := `#!/bin/sh
if [ "$1" = fmt ] && [ -n "$LATE_EDIT" ]; then
  printf '%s' "$LATE_BODY" > "$LATE_EDIT" || exit 7
fi
exit 0
`
	for _, name := range []string{"cargo", "rustfmt"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	t.Setenv("LATE_EDIT", path)
	t.Setenv("LATE_BODY", replacement)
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
