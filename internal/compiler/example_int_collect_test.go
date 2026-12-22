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

// These inputs are only type-checked. The stock Example proof is separate
// and uses the unchanged upstream source rather than this unit control.
func TestExampleIntCollectTypedScope(t *testing.T) {
	const base = `package proof
import (
	"fmt"
	stock "slices"
)

func observe() {
	stepper := func(send func(int) bool) {
		for n := -3; n < 6; n += 3 {
			if !send(n) {
				return
			}
		}
	}
	values := stock.Collect(stepper)
	fmt.Println(values)
}

func ordinary() {
	add := func(v int) int { return v + 1 }
	fmt.Println(add(2))
}
`
	for _, tc := range []struct {
		name, old, new    string
		want              bool
		start, stop, step int64
	}{
		{name: "signed-stride", want: true, start: -3, stop: 6, step: 3},
		{name: "empty", old: "n < 6", new: "n < -4", want: true, start: -3, stop: -4, step: 3},
		{name: "increment", old: "n += 3", new: "n++", want: true, start: -3, stop: 6, step: 1},
		{name: "capacity-use", old: "fmt.Println(values)", new: "fmt.Println(cap(values))"},
		{name: "extra-producer-use", old: "fmt.Println(values)", new: "_ = stepper; fmt.Println(values)"},
		{name: "second-result-use", old: "fmt.Println(values)", new: "fmt.Println(values); _ = values"},
		{name: "step-budget", old: "n < 6", new: "n < 20000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := base
			if tc.old != "" {
				src = strings.Replace(src, tc.old, tc.new, 1)
			}
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, tc.name+"_test.go", src, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
				Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
			pkg, err := cfg.Check("example.invalid/collect-admission", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, standardOrderedSlices: true}
			d := file.Decls[len(file.Decls)-2].(*ast.FuncDecl)
			ordinary := file.Decls[len(file.Decls)-1].(*ast.FuncDecl)
			plan := c.checkedExampleIntCollect(p, d)
			if (plan != nil) != tc.want {
				t.Fatalf("typed scope admitted=%v, want %v", plan != nil, tc.want)
			}
			if plan == nil {
				return
			}
			if plan.start != tc.start || plan.stop != tc.stop || plan.step != tc.step ||
				plan.selector.Name != "Collect" || plan.producer != d.Body.List[0] || plan.result != d.Body.List[1] {
				t.Fatalf("unexpected collection plan: %#v", plan)
			}
			c.exampleIntCollectBindings = map[*ast.AssignStmt]*exampleIntCollectPlan{plan.producer: plan, plan.result: plan}
			e := Emitter{c: c, p: p, example: true}
			if got := len(e.findClosures(d)); got != 0 {
				t.Fatalf("a consumed literal must not enter ordinary closure planning: got %d", got)
			}
			if got := len(e.findClosures(ordinary)); got != 1 {
				t.Fatalf("an unrelated direct inline closure must still be planned: got %d", got)
			}
			if got := e.emitExampleIntCollect(plan.producer); !strings.HasPrefix(got, "// Closed local") {
				t.Fatal("producer reified instead of removed at its known binding")
			}
			got := e.emitExampleIntCollect(plan.result)
			if !c.usesSlice || !strings.Contains(got, "while i < ") ||
				!strings.Contains(got, "values.is_empty() { crate::go_slice::Slice::<i64>::default() }") {
				t.Fatal("result must use a finite compiled loop and a zero-yield nil result")
			}
		})
	}
}

func TestExampleIntCollectEffectiveGOFLAGS(t *testing.T) {
	// These are token-parser controls only: no files, environment
	// configuration, Go driver invocation, or supplied overlay are used.
	for _, tc := range []struct {
		name, flags string
		allow       bool
	}{
		{name: "empty", allow: true},
		{name: "unrelated flags", flags: " \t-mod=readonly --trimpath\n", allow: true},
		{name: "unrelated quoted value", flags: "'-tags=literal-overlay static'", allow: true},
		{name: "flag name only", flags: "-overlay"},
		{name: "empty value", flags: "-overlay="},
		{name: "single dash", flags: "-overlay=placeholder"},
		{name: "double dash", flags: "--overlay=placeholder"},
		{name: "single quoted flag", flags: "  '-overlay=placeholder'  "},
		{name: "double quoted flag", flags: "-mod=readonly\t\"--overlay=placeholder with spaces\"\n"},
		{name: "unterminated quoted field", flags: "'-mod=readonly"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := exampleIntCollectAllowsGOFLAGS(tc.flags); got != tc.allow {
				t.Fatalf("effective GOFLAGS stock admission = %v, want %v", got, tc.allow)
			}
		})
	}
}
