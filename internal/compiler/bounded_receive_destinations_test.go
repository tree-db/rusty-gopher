package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func boundedDestinationTestPlan(t *testing.T, source string) *boundedReceiveDestinations {
	t.Helper()
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "destination.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("command-line-arguments", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: "command-line-arguments", Name: "main"}, Type: pkg, Info: info}
	a := boundedChannels{e: Emitter{p: p}}
	return a.proveReceiveDestinations(f)
}

func TestBoundedReceiveDestinationLexicalLedger(t *testing.T) {
	const source = `package main

func target() *int {
	println("target")
	return new(int)
}

func main() {
	ready := make(chan int, 2)
	var cell struct {
		value int
	}
	later := make(chan int, 1)
	ready <- 7
	select {
	case cell.value = <-later:
		println("field", cell.value)
	case *target() = <-ready:
		println("received")
	}
	println("between")
	later <- 9
	select {
	case *target() = <-ready:
		println("pointer again")
	case cell.value = <-later:
		println("field", cell.value)
	}
}
`
	plan := boundedDestinationTestPlan(t, source)
	want := []boundedDestinationKind{boundedDestinationMake, boundedDestinationRecord, boundedDestinationMake,
		boundedDestinationSend, boundedDestinationSelect, boundedDestinationPrint, boundedDestinationSend, boundedDestinationSelect}
	if plan == nil || len(plan.steps) != len(want) {
		t.Fatalf("typed statement ledger was not retained: %v", plan)
	}
	for i, kind := range want {
		if plan.steps[i].kind != kind {
			t.Fatalf("step %d changed source order", i)
		}
	}
	first, second := plan.steps[0].queue, plan.steps[2].queue
	before, after := plan.steps[4].arms, plan.steps[7].arms
	if first == nil || second == nil || first == second ||
		before[0].queue != second || before[0].slot == nil || before[1].queue != first || before[1].factory == nil ||
		after[0].queue != first || after[0].factory != before[1].factory || after[1].queue != second ||
		after[1].slot != before[0].slot {
		t.Fatal("queue, destination, or field identity changed while planning")
	}

	emitted := strings.Split(plan.rust(), "let _g_dest_channel_0 = ")
	if len(emitted) != 3 {
		t.Fatal("both selects must retain their own operand evaluation block")
	}
	for n, block := range emitted[1:] {
		ch1 := strings.Index(block, "let _g_dest_channel_1 = ")
		if0 := strings.Index(block, "if _g_dest_channel_0.can_recv()")
		if !(ch1 >= 0 && if0 > ch1) {
			t.Fatalf("select %d evaluated its readiness before all channel operands", n)
		}
		guard := "let _g_selected_value = _g_dest_channel_1.recv();\n"
		if n == 1 {
			guard = "let _g_selected_value = _g_dest_channel_0.recv();\n"
		}
		if !strings.Contains(block, guard+"let _g_selected_place = g_target();") {
			t.Fatalf("select %d did not evaluate the pointer destination after communication", n)
		}
	}
}

func TestBoundedReceiveDestinationLeavesOrdinaryDiscardToExistingPlan(t *testing.T) {
	// This is an ordinary, complete positive command. Only its already
	// type-checked metadata is passed to the new matcher; nothing executes.
	const source = `package main
func main() {
	q := make(chan int, 1)
	q <- 3
	select {
	case _ = <-q:
	}
}
`
	if plan := boundedDestinationTestPlan(t, source); plan != nil {
		t.Fatal("ordinary discard belongs to the existing bounded channel matcher")
	}
}

func TestBoundedReceiveParenthesizedNewUsesOrdinaryTypedAllocator(t *testing.T) {
	// Both producers are ready and both results are consumed. Exercise
	// typed admission and normal Rust emission only; do not run a target.
	const source = `package main
func plain() *int { return new(int) }
func wrapped() *int { return ((new))(int) }
func main() {
	first := make(chan int, 1)
	second := make(chan int, 1)
	first <- 7
	second <- 9
	select {
	case *plain() = <-first:
	}
	select {
	case *wrapped() = <-second:
	}
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "parenthesized_factory.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := new(types.Config).Check("command-line-arguments", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	e := Emitter{c: c, p: p}
	check := boundedChannels{e: e}
	plan := check.proveReceiveDestinations(file)
	if plan == nil {
		t.Fatal("both normal type-argument destination factories must be admitted")
	}
	want := "<crate::go_ptr::Ptr<i64>>::new(Default::default())"
	for _, decl := range file.Decls[:2] {
		f := decl.(*ast.FuncDecl)
		ret := f.Body.List[0].(*ast.ReturnStmt)
		if got := e.eval(ret.Results[0], types.NewPointer(types.Typ[types.Int])); got != want {
			t.Fatalf("%s uses %q rather than ordinary typed Rust allocation %q", f.Name, got, want)
		}
	}
}

func TestBoundedReceiveDestinationFactoryPrintSpelling(t *testing.T) {
	// Both inputs are valid Go with one ready receive. Inspect only typed
	// admission: the ordinary factory path does not lower a parenthesized
	// builtin println, even though the select-arm emitter can.
	const direct = `package main
func target() *int {
	println("target")
	return new(int)
}
func main() {
	ready := make(chan int, 1)
	ready <- 7
	select {
	case *target() = <-ready:
	}
}
`
	parenthesized := strings.Replace(direct, "println(", "(println)(", 1)
	if plan := boundedDestinationTestPlan(t, direct); plan == nil {
		t.Fatal("ordinary direct factory output must remain eligible")
	}
	if plan := boundedDestinationTestPlan(t, parenthesized); plan != nil {
		t.Fatal("factory print spelling not supported by ordinary emission must stay outside this plan")
	}
}
