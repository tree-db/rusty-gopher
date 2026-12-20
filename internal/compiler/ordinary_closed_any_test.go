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

