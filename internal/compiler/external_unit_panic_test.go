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

const externalUnitPanicTestSource = `package pilot_test
import "testing"
func TestPilot(t *testing.T) {
	rows := []func(uint64, uint64) uint64{
		func(a, b uint64) uint64 {
			if a == 0 { panic("zero") }
			return b
		},
		func(a, b uint64) uint64 { return a+b },
	}
	for _, op := range rows {
		check := func(f func()) {
			defer func() {
				if got := recover(); got == nil { t.Fatalf("want a panic") }
			}()
			f()
		}
		check(func(){ op(0, 7) })
		_ = op(1, 2)
	}
}
`

func checkedExternalUnitPanicSource(t *testing.T, fs *token.FileSet, path, src string) (*ast.File, *types.Info, *types.Package) {
	t.Helper()
	file, err := parser.ParseFile(fs, path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}
	pkg, err := cfg.Check(file.Name.Name, fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	return file, info, pkg
}

func TestExternalUnitPanicProof(t *testing.T) {
	const invoke = "check(func(){ op(0, 7) })"
	const guard = "got == nil"
	const operation = "_ = op(1, 2)"
	for _, tc := range []struct {
		name, before, after string
		want                bool
	}{
		{name: "checked table", want: true},
		{name: "callback nil", before: invoke, after: "check(nil)"},
		{name: "escaped observer", before: invoke, after: "saved := check; saved(func(){ op(0, 7) })"},
		{name: "mutated observer", before: operation, after: "check = nil; " + operation},
		{name: "deferred observer", before: invoke, after: "defer " + invoke},
		{name: "asynchronous observer", before: invoke, after: "go " + invoke},
		{name: "nested observer", before: invoke, after: "check(func(){ " + invoke + " })"},
		{name: "escaped row", before: operation, after: "saved := op; _ = saved(1, 2)"},
		{name: "mutated row", before: operation, after: "op = nil; " + operation},
		{name: "asynchronous row", before: operation, after: "go op(1, 2)"},
		{name: "mutated table", before: operation, after: "rows[0] = nil; " + operation},
		{name: "test termination", before: invoke, after: "check(func(){ t.Fatalf(\"callback failed\") })"},
		{name: "literal nil panic", before: `panic("zero")`, after: "panic(nil)"},
		{name: "non-string panic", before: `panic("zero")`, after: "panic(7)"},
		{name: "extra defer", before: operation, after: "defer func(){}(); " + operation},
		{name: "different expectation", before: guard, after: "got != nil"},
		{name: "shadowed recover", before: "rows :=", after: "recover := func() any { return nil }; rows :="},
		{name: "optional dispatch", before: "f()\n", after: "if f != nil { f() }\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := externalUnitPanicTestSource
			if tc.before != "" {
				src = strings.Replace(src, tc.before, tc.after, 1)
				if src == externalUnitPanicTestSource {
					t.Fatal("test case did not change the checked source")
				}
			}
			file, info, _ := checkedExternalUnitPanicSource(t, token.NewFileSet(), "pilot_test.go", src)
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			got := proveExternalUnitPanicRoot(info, file, root, nil, nil)
			if (got != nil) != tc.want {
				t.Fatalf("closed panic proof = %t, want %t", got != nil, tc.want)
			}
			if got != nil && (len(got.table.rows) != 2 || len(got.callbacks) != 1 || len(got.ranged) != 2 || len(got.panics) != 1) {
				t.Fatal("proof lost a source-bound row, callback, invocation, or panic")
			}
		})
	}
}

func TestExternalUnitPanicOrdinaryClosureUses(t *testing.T) {
	const captured = "m := map[int]int{1: 1}\n"
	const read = "read := func() int { return len(m) }\n"
	const recurse = `var visit func(int)
	visit = func(limit int) {
		if limit > len(m) { visit(limit-1) }
	}
	`
	const otherRead = "other := 1\nread := func() int { return other }\n"
	for _, tc := range []struct {
		name, prefix, loop, detail string
		recursive                  bool
	}{
		{name: "direct call", prefix: captured + read, loop: "_ = (read)()"},
		{name: "escaping reference", prefix: captured + read, loop: "_ = read", detail: "local inline closure can only be called directly"},
		{name: "shared capture in one range", prefix: captured + read + recurse, loop: "_ = read(); visit(2)", recursive: true,
			detail: "ordinary closure may overlap an exclusive recursive capture borrow"},
		{name: "disjoint captures in one range", prefix: captured + otherRead + recurse, loop: "_ = read(); visit(2)", recursive: true},
		{name: "earlier use of a shared capture", prefix: captured + read + recurse + "_ = read()\n", loop: "visit(2)", recursive: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Retain just the row which panics for the observer's input.
			source := strings.Replace(externalUnitPanicTestSource, "\t\tfunc(a, b uint64) uint64 { return a+b },\n", "", 1)
			source = strings.Replace(source, "rows :=", tc.prefix+"rows :=", 1)
			source = strings.Replace(source, "_ = op(1, 2)", "_ = op(1, 2)\n"+tc.loop, 1)
			fs := token.NewFileSet()
			file, info, pkg := checkedExternalUnitPanicSource(t, fs, "pilot_test.go", source)
			root := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			panicPlan := proveExternalUnitPanicRoot(info, file, root, nil, nil)
			if panicPlan == nil || panicPlan.table == nil {
				t.Fatal("expected a certified panic table")
			}
			e := Emitter{c: &Compiler{fs: fs}, p: &Package{Type: pkg, Info: info}, externalUnitPanic: panicPlan}
			if tc.recursive {
				// Exercise the shared borrow analysis directly. The public
				// test entry point still refuses recursive local declarations.
				e.recursiveLocal = e.planRecursiveLocal(root)
				if e.recursiveLocal == nil || len(e.recursiveLocal.captures) != 1 || e.recursiveLocal.sharedCaptures[e.recursiveLocal.captures[0]] {
					t.Fatal("expected one exclusive recursive capture")
				}
			}
			e.test = true
			if tc.detail != "" {
				needle, offset := "_ = read", len("_ = ")
				if tc.recursive {
					needle, offset = "len(m)", len("len(")
				}
				at := fs.File(root.Pos()).Position(fs.File(root.Pos()).Pos(strings.Index(source, needle) + offset))
				want := Reject{"unsupported", at.Filename, at.Line, at.Column, tc.detail}
				defer func() {
					if got := recover(); got != want {
						t.Fatalf("closure validation: got %#v, want %#v", got, want)
					}
				}()
			}
			found := e.findClosures(root)
			if len(found) != 1 {
				t.Fatalf("expected only the ordinary closure, found %d", len(found))
			}
		})
	}
}

func plannedExternalUnitPanic(t *testing.T) (*Compiler, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	testPath := filepath.Join(dir, "pilot_test.go")
	prodPath := filepath.Join(dir, "pilot.go")
	const prodSource = "package pilot\nfunc Other(x, y, c uint64) (uint64, uint64) { return x + y + c, 0 }\n"
	inputs := map[string]string{testPath: externalUnitPanicTestSource, prodPath: prodSource}
	runtime := map[string][]byte{}
	for _, name := range []string{"error.go", "panic.go"} {
		path := filepath.Join(dir, name)
		inputs[path] = "package runtime\n// " + name + "\n"
		runtime[path] = []byte(inputs[path])
	}
	for path, src := range inputs {
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fs := token.NewFileSet()
	prodFile, prodInfo, prodType := checkedUnitCallableTest(t, fs, prodPath, prodSource)
	testFile, testInfo, testType := checkedExternalUnitPanicSource(t, fs, testPath, externalUnitPanicTestSource)
	prod := &Package{Type: prodType, Info: prodInfo, Files: []*ast.File{prodFile}}
	tests := &Package{Type: testType, Info: testInfo, Files: []*ast.File{testFile}, externalOwner: prod}
	c := &Compiler{
		root: dir, fs: fs,
		stockArithmetic: &stockArithmeticPlan{pkg: prod, packageSource: map[string][]byte{prodPath: []byte(prodSource)}, runtimeSource: runtime},
		heapProfileName: heapMode, externalUnitCandidates: map[string][]byte{testPath: []byte(externalUnitPanicTestSource)},
	}
	c.planExternalUnitProofs(tests, c.externalUnitSizeofUses(tests))
	plan := tests.externalUnitCallables
	if plan == nil || len(plan.panicRoots) != 1 || len(plan.formals) != 0 || c.externalUnitSDK != nil {
		t.Fatal("the unit panic proof did not register its own publication sources")
	}
	return c, inputs
}

func TestExternalUnitPanicPublicationSource(t *testing.T) {
	for _, name := range []string{"pilot_test.go", "pilot.go", "error.go", "panic.go"} {
		for _, phase := range []string{"before-stage", "before-rename", "unchanged"} {
			t.Run(name+"/"+phase, func(t *testing.T) {
				c, inputs := plannedExternalUnitPanic(t)
				path := filepath.Join(c.root, name)
				if _, ok := c.stockArithmetic.runtimeSource[path]; ok {
					if _, parsed := c.arithmeticParserSource(path); parsed {
						t.Fatal("runtime evidence leaked into translated source inputs")
					}
				}
				checkExternalUnitProofPublication(t, c, path, inputs[path]+"\n", phase)
			})
		}
	}
}

func TestExternalUnitPanicConstantInputs(t *testing.T) {
	for _, use := range []string{"divisor", "diagnostic"} {
		for _, phase := range []string{"before", "format", "missing", "unchanged"} {
			t.Run(use+"/"+phase, func(t *testing.T) {
				dir := t.TempDir()
				fs := token.NewFileSet()
				path := func(n string) string { return filepath.Join(dir, n+".go") }
				prodPath := path("pilot")
				const prodSource = "package pilot\nfunc Other(x, y, c uint64) (uint64, uint64) { return x + y + c, 0 }\n"
				if err := os.WriteFile(prodPath, []byte(prodSource), 0600); err != nil {
					t.Fatal(err)
				}
				prodFile, prodInfo, prodType := checkedUnitCallableTest(t, fs, prodPath, prodSource)
				prod := &Package{Type: prodType, Info: prodInfo, Files: []*ast.File{prodFile}}
				src := strings.Replace(externalUnitPanicTestSource, "return a+b", "return a+b/divisor", 1)
				decl := "const divisor uint64 = basis"
				value := "const basis = 2"
				changed := "const basis = 0"
				if use == "diagnostic" {
					src = strings.Replace(externalUnitPanicTestSource, `t.Fatalf("want a panic")`, "t.Fatalf(message)", 1)
					decl = "const message string = basis"
					value = `const basis = "want a panic"`
					changed = `const basis = "changed"`
				}
				inputs := map[string][]byte{}
				var files []*ast.File
				add := func(n, body string, required bool) {
					raw := []byte(body)
					if err := os.WriteFile(path(n), raw, 0600); err != nil {
						t.Fatal(err)
					}
					if required {
						inputs[path(n)] = raw
					}
					file, err := parser.ParseFile(fs, path(n), raw, parser.SkipObjectResolution)
					if err != nil {
						t.Fatal(err)
					}
					files = append(files, file)
				}
				const header = "package pilot_test\n"
				add("observer_test", src, true)
				add("value_test", header+value, phase != "missing")
				add("alias_test", header+decl, true)
				add("unrelated_test", header+"const extra=3", false)
				info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
				cfg := types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}
				checked, err := cfg.Check("pilot_test", fs, files, info)
				if err != nil {
					t.Fatal(err)
				}
				tests := &Package{Type: checked, Info: info, Files: files, externalOwner: prod}
				c := &Compiler{root: dir, fs: fs, heapProfileName: heapMode, files: map[string][]byte{"Cargo.toml": []byte("[workspace]\n")}, stockArithmetic: &stockArithmeticPlan{pkg: prod, packageSource: map[string][]byte{prodPath: []byte(prodSource)}}, externalUnitCandidates: inputs}
				c.planExternalUnitProofs(tests, c.externalUnitSizeofUses(tests))
				plan := tests.externalUnitCallables
				if phase == "missing" {
					if plan != nil && len(plan.panicRoots) > 0 {
						t.Fatal("missing transitive input was admitted")
					}
					return
				}
				if plan == nil || len(plan.panicRoots) != 1 {
					t.Fatal("expected independent observer proof")
				}
				mode := "none"
				const leaf = "value_test"
				if phase == "before" {
					if err := os.WriteFile(path(leaf), []byte(header+changed), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if phase == "format" {
					mode = "fmt"
					const tool = `#!/bin/sh
set -eu
if [ "$1" = fmt ]; then
 test -f "$4"
 printf '%s' "$NEW_BODY" > "$OBSERVER_INPUT"
else
 test "$1" = --version
 echo test-tool
fi
`
					for _, name := range []string{"cargo", "rustfmt"} {
						if err := os.WriteFile(filepath.Join(dir, name), []byte(tool), 0700); err != nil {
							t.Fatal(err)
						}
					}
					t.Setenv("PATH", dir)
					t.Setenv("NEW_BODY", header+changed)
					t.Setenv("OBSERVER_INPUT", path(leaf))
				}
				dst := filepath.Join(dir, "out")
				err = c.publish(dst, mode)
				if phase == "unchanged" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				if b, e := os.ReadFile(path(leaf)); e != nil || string(b) != header+changed {
					t.Fatalf("missing edit %v %v", string(b), e)
				}
				if err == nil || !strings.Contains(err.Error(), "input changed after capture: value_test.go") {
					t.Fatalf("missed stale declaration: %v", err)
				}
				if _, e := os.Lstat(dst); !os.IsNotExist(e) {
					t.Fatalf("published changed input: %v", e)
				}
			})
		}
	}
}
