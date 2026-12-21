package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestConcreteIntDeepEqualPlan(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       types.BasicKind
	}{
		{"two reads", "a, b := []int{}, []int{}; _ = r.DeepEqual(a, b)", types.Int},
		{"string reads", "a, b := []string{}, []string{}; _ = r.DeepEqual(a, b)", types.String},
		{"string alias is not an admitted representation", "type Words = []string; a, b := Words{}, Words{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"named string slice", "type Words []string; a, b := Words{}, Words{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"named string element", "type Word string; a, b := []Word{}, []Word{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"other element kind", "a, b := []int{}, []string{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"field is not a local holding", "a := []string{}; b := struct{ Words []string }{}; _ = r.DeepEqual(a, b.Words)", types.Invalid},
		{"all string uses must match", "a := []string{}; _ = r.DeepEqual(a, a); _ = r.TypeOf(a)", types.Invalid},
		{"named slice", "type Named []int; a, b := Named{}, Named{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"other builtin", "a, b := []byte{}, []byte{}; _ = r.DeepEqual(a, b)", types.Invalid},
		{"literal", "a := []int{}; _ = r.DeepEqual(a, []int{})", types.Invalid},
		{"global", "a := []int{}; _ = r.DeepEqual(a, shared)", types.Invalid},
		{"function value", "a := []int{}; _ = r.DeepEqual(a, a); _ = r.DeepEqual", types.Invalid},
		{"different reflect call", "a := []int{}; _ = r.DeepEqual(a, a); _ = r.TypeOf(a)", types.Invalid},
	} {
		t.Run(test.name, func(t *testing.T) {
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "proof.go", "package proof; import r \"reflect\"; var shared []int; func run(){"+test.body+"}", parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{}}
			typed, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check("proof", fs, []*ast.File{f}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: typed, Info: info, Files: []*ast.File{f}}
			c := &Compiler{pkgs: map[string]*Package{"proof": p}}
			c.collectConcreteIntDeepEqual()
			plan := c.concreteIntDeepEqual
			want := test.want != types.Invalid
			if (plan != nil && len(plan.calls) == 1 && plan.imports[f.Imports[0]]) != want {
				t.Fatalf("unexpected plan: %#v", plan)
			}
			if c.usesConcreteIntDeepEqual || plan != nil && plan.stringEmitted {
				t.Fatal("planning alone must not activate the emission guard")
			}
			e := Emitter{c: c, p: p}
			if e.needsNativeOrderFence() != want {
				t.Fatal("whole-call order preflight must follow the typed plan before emission")
			}
			if want {
				for call, kind := range plan.calls {
					if kind != test.want {
						t.Fatalf("planned element kind %d, want %d", kind, test.want)
					}
					got := e.emitConcreteIntDeepEqual(call)
					if got == "" || c.usesConcreteIntDeepEqual != (kind == types.Int) ||
						plan.stringEmitted != (kind == types.String) {
						t.Fatalf("emitted equality must activate the capacity guard: %q", got)
					}
				}
			}
		})
	}
}
