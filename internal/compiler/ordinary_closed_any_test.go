package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPlanOrdinaryAnySwitch(t *testing.T) {
	const source = `package p
type named int
func split(x any) int {
	switch y := x.(type) {
	case int64: return int(y)
	case int, uint: return 2
	case nil: return 3
	default: return 4
	}
}
func outside(x any) int {
	switch x.(type) { case named: return 5; default: return 6 }
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "typed.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{}}
	pkg, err := (&types.Config{}).Check("p", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	if e.needsNativeOrderFence() {
		t.Fatal("empty compiler must not activate the native operand-order fence")
	}
	c.collectOrdinaryAnyPackages()
	if !e.ordinaryAnyType(types.Universe.Lookup("any").Type()) || !e.needsNativeOrderFence() {
		t.Fatal("typed ordinary any must activate the native operand-order fence before emission")
	}
	plan := planOrdinaryAnySwitch(info, file.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt))
	if plan == nil || len(plan.arms) != 4 {
		t.Fatalf("unexpected plan: %v", plan)
	}
	single, group, nilArm, fallback := plan.arms[0], plan.arms[1], plan.arms[2], plan.arms[3]
	if !single.unbox || single.binding.Type() != types.Typ[types.Int64] || len(single.patterns) != 1 || single.patterns[0] != ordinaryAnyRustType+"::Int64(_g_case_value)" {
		t.Fatal(single)
	}
	if group.unbox || len(group.patterns) != 2 || !exactRecursiveEmptyInterface(group.binding.Type()) {
		t.Fatal(group)
	}
	if nilArm.unbox || len(nilArm.patterns) != 1 || nilArm.patterns[0] != ordinaryAnyRustType+"::Nil" || !exactRecursiveEmptyInterface(nilArm.binding.Type()) {
		t.Fatal(nilArm)
	}
	if fallback.unbox || len(fallback.patterns) != 0 || !exactRecursiveEmptyInterface(fallback.binding.Type()) {
		t.Fatal(fallback)
	}
	if got := planOrdinaryAnySwitch(info, file.Decls[2].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt)); got != nil {
		t.Fatal("nominal scalar case must not use its underlying builtin identity")
	}
}


// Reach the dedicated destination check without the earlier package-variable
// or global-write guards of full command emission. Only the Go type checker
// and the Rust RHS planner run; no fixture program is executed.
func TestOrdinaryAnyRangeRejectsUnsupportedAssignment(t *testing.T) {
	const prefix = `package control
func inspect(v any) int {
	switch v.(type) { case int: return 1; default: return 0 }
}
`
	cases := []struct {
		name   string
		source string
		want   string
	}{
		{"unnamed unsupported scalar", `func witness() {
	var value any
	for _, value = range []float32{1} { _ = inspect(value) }
}`, "ordinary closed any range assignment requires an exact supported builtin scalar"},
		{"package destination", `var value any
func witness() {
	for _, value = range []int{1} { _ = inspect(value) }
}`, "ordinary closed any range assignment requires a predeclared local identifier"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "range-control.go", prefix+tc.source, 0)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types:      make(map[ast.Expr]types.TypeAndValue),
				Defs:       make(map[*ast.Ident]types.Object),
				Uses:       make(map[*ast.Ident]types.Object),
				Implicits:  make(map[ast.Node]types.Object),
				Selections: make(map[*ast.SelectorExpr]*types.Selection),
			}
			cfg := types.Config{GoVersion: "go1.26"}
			pkg, err := cfg.Check("example.org/range-control", fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatalf("control must type-check: %v", err)
			}
			p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
			c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
			c.collectOrdinaryAnyPackages()
			var loop *ast.RangeStmt
			ast.Inspect(file, func(n ast.Node) bool {
				if candidate, ok := n.(*ast.RangeStmt); ok {
					loop = candidate
				}
				return true
			})
			e := Emitter{c: c, p: p}
			if loop == nil || loop.Tok != token.ASSIGN || !e.ordinaryAnyType(info.TypeOf(loop.Value)) {
				t.Fatal("control must reach typed ordinary-any assignment")
			}
			source, ok := info.TypeOf(loop.X).Underlying().(*types.Slice)
			if !ok {
				t.Fatal("control must range a real typed slice")
			}
			pos := fs.Position(loop.Value.Pos())
			defer func() {
				got, ok := recover().(Reject)
				if !ok || got.Code != "unsupported" || got.Detail != tc.want ||
					got.Path != "range-control.go" || got.Line != pos.Line || got.Column != pos.Column {
					t.Fatalf("range assignment rejection = %#v; want unsupported at %s: %s", got, pos, tc.want)
				}
			}()
			e.rangeAssignmentRHS(loop.Value, source.Elem(), "_grvalue")
		})
	}
}
