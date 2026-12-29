package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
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
			c := &Compiler{fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, heapProfileName: heapMode, externalUnitCandidates: inputs}
			originalUses := c.externalUnitSizeofUses(p)
			c.externalUnitCandidates["unused_test.go"] = []byte("package sample_test")
			if !tc.selected {
				end := len(file.Decls) - 1
				dropTestRootFacts(info, file.Decls[end])
				file.Decls = file.Decls[:end]
			}
			c.planExternalUnitSizeof(p, originalUses)
			if split && (len(p.externalUnitSizeofAliases) != 1 || string(c.externalUnitInputs[aliasPath]) != aliasSource) {
				t.Fatal("separate alias declaration lost its checked bytes")
			}
			if _, kept := c.externalUnitInputs["unused_test.go"]; kept {
				t.Fatal("unrelated file retained as a layout proof")
			}
			if _, kept := c.externalUnitInputs[path]; kept != tc.admitted {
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
	c := &Compiler{root: root, externalUnitInputs: map[string][]byte{name: original}}
	if err := os.WriteFile(name, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.checkExternalUnitInputs(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte("package stale_test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "rust")
	if err := c.publish(out, "none"); err == nil || err.Error() != "external unit input changed after capture: layout_test.go" {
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
		root:               root,
		files:              map[string][]byte{"Cargo.toml": []byte("[workspace]\n")},
		externalUnitInputs: map[string][]byte{input: raw},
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
	if err == nil || err.Error() != "external unit input changed after capture: layout_test.go" {
		t.Fatalf("missing publication refusal: %v", err)
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Fatalf("published stale output: %v", err)
	}
}

func checkedExternalUnitProofPackage(t *testing.T, fs *token.FileSet, sources map[string]string) *Package {
	t.Helper()
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	p := &Package{Info: info}
	for path, source := range sources {
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fs, path, source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		p.Files = append(p.Files, file)
	}
	cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}
	var err error
	p.Type, err = cfg.Check(p.Files[0].Name.Name, fs, p.Files, info)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func checkExternalUnitProofPublication(t *testing.T, c *Compiler, path, revised, phase string) {
	t.Helper()
	checkExternalPublication(t, c, path, revised, phase, "external unit input changed after capture: "+filepath.Base(path))
}

func checkExternalPublication(t *testing.T, c *Compiler, path, revised, phase, want string) {
	t.Helper()
	out := filepath.Join(c.root, "published")
	mode := "none"
	if phase == "before-stage" {
		if err := os.WriteFile(path, []byte(revised), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if phase == "before-rename" {
		mode = "fmt"
		tools := filepath.Join(c.root, "tools")
		if err := os.Mkdir(tools, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"cargo", "rustfmt"} {
			const tool = `#!/bin/sh
set -eu
case "$1" in
  fmt) test -f "$4"; printf %s "$PROOF_REVISED" > "$PROOF_INPUT" ;;
  --version) echo test-tool ;;
  *) exit 1 ;;
esac
`
			if err := os.WriteFile(filepath.Join(tools, name), []byte(tool), 0o700); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("PATH", tools)
		t.Setenv("PROOF_INPUT", path)
		t.Setenv("PROOF_REVISED", revised)
	}
	c.files = map[string][]byte{"Cargo.toml": []byte("[workspace]\n")}
	err := c.publish(out, mode)
	if phase == "unchanged" {
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(out, "Cargo.toml")); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != revised {
		t.Fatalf("source edit did not occur: %s, %v (publish: %v)", got, readErr, err)
	}
	_, outputErr := os.Lstat(out)
	stages, globErr := filepath.Glob(filepath.Join(c.root, ".go2rust-stage-*"))
	if err == nil || err.Error() != want || !os.IsNotExist(outputErr) || len(stages) != 0 || globErr != nil {
		t.Fatalf("wanted %q, no stage and no output, got publish %v, output %v, stages %v (%v)", want, err, outputErr, stages, globErr)
	}
}

// A declaration in a formerly unrelated sibling can change the meaning of
// uint without modifying any file in the original type dependency chain.
func TestExternalUnitSizeofSiblingPublication(t *testing.T) {
	for _, phase := range []string{"unchanged", "before-stage", "before-rename"} {
		t.Run(phase, func(t *testing.T) {
			sdk := t.TempDir()
			bin := filepath.Join(sdk, "bin")
			if err := os.Mkdir(bin, 0700); err != nil {
				t.Fatal(err)
			}
			// Publication lists sources with the captured SDK even when the
			// formatting probe temporarily replaces PATH.
			if err := os.Symlink(filepath.Join(runtime.GOROOT(), "bin", "go"), filepath.Join(bin, "go")); err != nil {
				t.Fatal(err)
			}
			root := filepath.Join(sdk, "src")
			dir := filepath.Join(root, "math", "bits")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			production := filepath.Join(dir, "bits.go")
			raw := []byte("package bits\n")
			if err := os.WriteFile(production, raw, 0600); err != nil {
				t.Fatal(err)
			}
			sibling := filepath.Join(dir, "other_test.go")
			width := filepath.Join(dir, "width_test.go")
			fs := token.NewFileSet()
			p := checkedExternalUnitProofPackage(t, fs, map[string]string{
				sibling: "package bits_test\n",
				width: `package bits_test
import ("testing"; "unsafe")
func TestWidth(t *testing.T) {
	var operand uint
	const size uintptr = unsafe.Sizeof(operand)
	t.Log(size)
}
`,
			})
			owner := &Package{Type: types.NewPackage("math/bits", "bits"), GoPackage: GoPackage{
				Name: "bits", ImportPath: "math/bits", Goroot: true, Standard: true, Dir: dir,
				GoFiles: []string{"bits.go"}, XTestGoFiles: []string{"other_test.go", "width_test.go"},
			}}
			p.externalOwner = owner
			c := &Compiler{root: root, fs: fs, heapProfileName: heapMode, stockArithmetic: &stockArithmeticPlan{
				pkg: owner, packageSource: map[string][]byte{production: raw},
			}}
			c.captureExternalUnitInputs(owner)
			c.planExternalUnitSizeof(p, c.externalUnitSizeofUses(p))
			if len(p.externalUnitSizeofImports) != 1 || c.externalUnitInputs[width] == nil || c.externalUnitInputs[sibling] != nil {
				t.Fatal("expected an admitted layout and an initially unrelated sibling")
			}
			checkExternalUnitProofPublication(t, c, sibling, "package bits_test\ntype uint = uint32\n", phase)
		})
	}
}

func TestExternalUnitSizeofDeclarationPublication(t *testing.T) {
	for _, phase := range []string{"before-stage", "before-rename", "unchanged", "required-uncaptured"} {
		t.Run(phase, func(t *testing.T) {
			root := t.TempDir()
			testPath := filepath.Join(root, "size_test.go")
			helperPath := filepath.Join(root, "helper_test.go")
			sparePath := filepath.Join(root, "spare_test.go")
			sources := map[string]string{
				testPath: `package pilot_test
import ("testing"; "unsafe")
func TestWidth(t *testing.T) {
	n := number()
	const width uintptr = unsafe.Sizeof(n)
	t.Log(width)
}
`,
				helperPath: "package pilot_test\nfunc number() uint { return spare() }\n",
				sparePath:  "package pilot_test\nfunc spare() uint { return 4 }\n",
			}
			fs := token.NewFileSet()
			p := checkedExternalUnitProofPackage(t, fs, sources)
			owner := &Package{Type: types.NewPackage("pilot", "pilot")}
			p.externalOwner = owner
			inputs := map[string][]byte{testPath: []byte(sources[testPath])}
			if phase != "required-uncaptured" {
				inputs[helperPath] = []byte(sources[helperPath])
			}
			if phase != "unchanged" {
				inputs[sparePath] = []byte(sources[sparePath])
			}
			c := &Compiler{root: root, fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, heapProfileName: heapMode, externalUnitCandidates: inputs}
			c.planExternalUnitSizeof(p, c.externalUnitSizeofUses(p))
			if phase == "required-uncaptured" {
				if len(p.externalUnitSizeofImports) != 0 {
					t.Fatal("admitted a layout proof without capturing its operand declaration")
				}
				return
			}
			if len(p.externalUnitSizeofImports) != 1 || c.externalUnitInputs[sparePath] != nil {
				t.Fatal("expected the layout proof to exclude the explicitly typed function's body dependencies")
			}
			checkExternalUnitProofPublication(t, c, helperPath, "package pilot_test\nfunc number() uint32 { return 4 }\n", phase)
		})
	}
}

func TestExternalUnitSizeofTypeOrigins(t *testing.T) {
	for _, tc := range []struct {
		name, setup, operand string
		declarations         map[string]string
	}{
		{
			"implicit tuple result", "_, operand := pair()", "operand",
			map[string]string{
				"pair_test.go":  "func pair() (int, outer) { return 0, 4 }",
				"outer_test.go": "type outer = inner",
				"inner_test.go": "type inner = uint",
			},
		},
		{
			"embedded field", "var operand box", "operand.word",
			map[string]string{
				"box_test.go":    "type box struct{ cell }",
				"cell_test.go":   "type cell struct{ word scalar }",
				"scalar_test.go": "type scalar = uint",
			},
		},
		{
			"explicit field on inferred constructor", "operand := value()", "operand.word",
			map[string]string{
				"value_test.go":  "func value() cell { return cell{} }",
				"cell_test.go":   "type cell struct{ word scalar }",
				"scalar_test.go": "type scalar = uint",
			},
		},
		{
			"implicit package initializer", "", "operand",
			map[string]string{
				"operand_test.go":  "var operand = supplied",
				"supplied_test.go": "const supplied scalar = 1",
				"scalar_test.go":   "type scalar = uint",
			},
		},
		{
			"inherited constant type", "", "operand",
			map[string]string{
				"operand_test.go": "const ( _, operandType scalar = iota, iota; _, operand )",
				"scalar_test.go":  "type scalar = uint",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for missing := range tc.declarations {
				t.Run("uncaptured "+missing, func(t *testing.T) {
					root := t.TempDir()
					path := filepath.Join(root, "size_test.go")
					sources := map[string]string{
						path: "package pilot_test\nimport (\"testing\"; \"unsafe\")\nfunc TestWidth(t *testing.T) {\n" +
							tc.setup + "\nconst width uintptr = unsafe.Sizeof(" + tc.operand + ")\nt.Log(width)\n}\n",
					}
					for file, decl := range tc.declarations {
						sources[filepath.Join(root, file)] = "package pilot_test\n" + decl + "\n"
					}
					fs := token.NewFileSet()
					p := checkedExternalUnitProofPackage(t, fs, sources)
					owner := &Package{Type: types.NewPackage("pilot", "pilot")}
					p.externalOwner = owner
					for _, complete := range []bool{false, true} {
						inputs := map[string][]byte{}
						for file, source := range sources {
							if filepath.Base(file) != missing || complete {
								inputs[file] = []byte(source)
							}
						}
						c := &Compiler{root: root, fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}, heapProfileName: heapMode, externalUnitCandidates: inputs}
						c.planExternalUnitSizeof(p, c.externalUnitSizeofUses(p))
						want := 0
						if complete {
							want = 1
						}
						if got := len(p.externalUnitSizeofImports); got != want {
							t.Fatalf("complete captures = %v, admitted imports %d, want %d", complete, got, want)
						}
					}
				})
			}
		})
	}
}
