package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// The snippets below are parsed and type-checked, never executed. The
// byte-only row must activate the capacity guard without a rune or slice
// header emitter happening to activate it.
func TestNamedTextElementSnapshotPlan(t *testing.T) {
	const prelude = "package proof\n" +
		"type Octet byte\n" +
		"type Rune rune\n" +
		"type Int int\n" +
		"type Header []Octet\n" +
		"var global []Octet\n"
	for _, tc := range []struct {
		name, body string
		want       types.BasicKind
	}{
		{"named byte", "func run() { var x []Octet; _ = string(x) }", types.Uint8},
		{"named rune", "func run() { var x []Rune; _ = (string)(x) }", types.Int32},
		{"named parameter", "func run(x []Octet) { s := string(x); _ = s }", types.Uint8},
		{"ordinary bytes unchanged", "func run() { var x []byte; _ = string(x) }", types.Invalid},
		{"ordinary runes unchanged", "func run() { var x []rune; _ = string(x) }", types.Invalid},
		{"named header distinct", "func run() { var x Header; _ = string(x) }", types.Invalid},
		{"package storage distinct", "func run() { _ = string(global) }", types.Invalid},
		{"nested expression", "func run() { var x []Octet; println(string(x)) }", types.Invalid},
		{"parallel assignment", "func run() { var x []Octet; _, _ = string(x), true }", types.Invalid},
		{"nonlocal expression", "func run() { _ = string([]Octet{65}) }", types.Invalid},
		{"closure body", "func run() { f := func() { var x []Octet; _ = string(x) }; _ = f }", types.Invalid},
		{"shadowed function", "func string(x []Octet) int { return len(x) }; func run() { var x []Octet; _ = string(x) }", types.Invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "proof.go", prelude+tc.body+"\n", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs:  map[*ast.Ident]types.Object{},
				Uses:  map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{},
			}
			pkg, err := new(types.Config).Check("proof", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: "proof"}, Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{"proof": p}}
			c.collectNamedTextElementSnapshots()
			wantPlan := tc.want != types.Invalid
			if got := len(c.namedTextElementSnapshots); got > 1 || (got == 1) != wantPlan {
				t.Fatalf("planned %d sites, want one = %t", got, wantPlan)
			}
			for _, kind := range c.namedTextElementSnapshots {
				if kind != tc.want {
					t.Fatalf("planned kind %v, want %v", kind, tc.want)
				}
			}
			for _, guard := range []plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder, plannedByteCapacity} {
				plan := c.plannedFrontendFeatureFor(guard, p)
				if (plan != nil && plan.label == namedTextElementSnapshotFeature) != wantPlan {
					t.Fatalf("policy check %d disagrees with typed plan", guard)
				}
			}
			if (Emitter{c: c, p: p}).needsNativeOrderFence() != wantPlan {
				t.Fatal("callers do not inherit the native operand-order guard")
			}
			if c.namedSliceCastOrder || c.usesSliceHeaderCast || c.usesRuneSliceText {
				t.Fatal("planning activated an unrelated slice-header or rune emitter")
			}
		})
	}
}
