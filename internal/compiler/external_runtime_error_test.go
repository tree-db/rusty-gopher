package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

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
			c := &Compiler{fs: fs, stockArithmetic: &stockArithmeticPlan{pkg: owner}}
			c.planExternalRuntimeErrors(p)
			if (len(p.runtimeErrorImports) == 1 && len(p.runtimeErrorRoots) == 1) != tc.admitted {
				t.Fatalf("admitted imports %d and roots %d; expected admission %t",
					len(p.runtimeErrorImports), len(p.runtimeErrorRoots), tc.admitted)
			}
		})
	}
}
