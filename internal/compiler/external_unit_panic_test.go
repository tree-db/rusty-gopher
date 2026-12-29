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

func TestExternalUnitPanicPublicationSource(t *testing.T) {
	dir := t.TempDir()
	testPath := filepath.Join(dir, "pilot_test.go")
	prodPath := filepath.Join(dir, "pilot.go")
	const prodSource = "package pilot\nfunc Other(x, y, c uint64) (uint64, uint64) { return x + y + c, 0 }\n"
	for path, src := range map[string]string{testPath: externalUnitPanicTestSource, prodPath: prodSource} {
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
		stockArithmetic:          &stockArithmeticPlan{pkg: prod, packageSource: map[string][]byte{prodPath: []byte(prodSource)}},
		externalUnitSizeofInputs: map[string][]byte{testPath: []byte(externalUnitPanicTestSource)},
	}
	c.planExternalUnitProofs(tests, c.externalUnitSizeofUses(tests))
	plan := tests.externalUnitCallables
	if plan == nil || len(plan.panicRoots) != 1 || len(plan.formals) != 0 {
		t.Fatal("the unit panic proof did not register its own publication sources")
	}
	for path, original := range map[string]string{testPath: externalUnitPanicTestSource, prodPath: prodSource} {
		if err := os.WriteFile(path, []byte(original+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "generated")
		if err := c.publish(out, "none"); err == nil || !strings.Contains(err.Error(), filepath.Base(path)) {
			t.Fatalf("stale checked panic source %s was not diagnosed: %v", path, err)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Fatalf("output from stale source %s: %v", path, err)
		}
		if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
