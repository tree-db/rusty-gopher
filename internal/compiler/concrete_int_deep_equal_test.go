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
		want       bool
	}{
		{"two reads", "a, b := []int{}, []int{}; _ = r.DeepEqual(a, b)", true},
		{"named slice", "type Named []int; a, b := Named{}, Named{}; _ = r.DeepEqual(a, b)", false},
		{"other builtin", "a, b := []byte{}, []byte{}; _ = r.DeepEqual(a, b)", false},
		{"literal", "a := []int{}; _ = r.DeepEqual(a, []int{})", false},
		{"global", "a := []int{}; _ = r.DeepEqual(a, shared)", false},
		{"function value", "a := []int{}; _ = r.DeepEqual(a, a); _ = r.DeepEqual", false},
		{"different reflect call", "a := []int{}; _ = r.DeepEqual(a, a); _ = r.TypeOf(a)", false},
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
			if (plan != nil && len(plan.calls) == 1 && plan.imports[f.Imports[0]]) != test.want {
				t.Fatalf("unexpected plan: %#v", plan)
			}
			if c.usesConcreteIntDeepEqual {
				t.Fatal("planning alone must not activate the emission guard")
			}
			e := Emitter{c: c, p: p}
			if e.needsNativeOrderFence() != test.want {
				t.Fatal("whole-call order preflight must follow the typed plan before emission")
			}
			if test.want {
				for call := range plan.calls {
					if got := e.emitConcreteIntDeepEqual(call); got == "" || !c.usesConcreteIntDeepEqual {
						t.Fatalf("emitted equality must activate the capacity guard: %q", got)
					}
				}
			}
		})
	}
}
