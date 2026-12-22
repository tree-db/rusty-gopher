package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const boundedSignalFieldTestSource = `package main

type SignalBox struct {
	pending chan struct{}
}

func (owner *SignalBox) Try() {
	select {
	default:
		println("full")
	case owner.pending <- struct{}{}:
		println("accepted")
	}
}

func main() {
	first := &SignalBox{pending: make(chan struct{}, 1)}
	second := &SignalBox{pending: make(chan struct{}, 2)}
	first.Try()
	first.Try()
	second.Try()
	second.Try()
	second.Try()
	<-first.pending
	first.Try()
	println("done")
}
`

func proveSignalFieldTestSource(t *testing.T, source string) *boundedSignalField {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "signal.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	typ, err := new(types.Config).Check("command-line-arguments", fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: "main", ImportPath: "command-line-arguments"}, Type: typ, Info: info}
	a := boundedChannels{e: Emitter{p: p}}
	return a.proveBoundedSignalField(f)
}

func TestBoundedSignalFieldKeepsConcreteOwners(t *testing.T) {
	plan := proveSignalFieldTestSource(t, boundedSignalFieldTestSource)
	if plan == nil || len(plan.steps) != 10 || len(plan.sent) != 1 || len(plan.unavailable) != 1 {
		t.Fatalf("ordinary completed signal-field plan missing: %v", plan)
	}
	first, second := plan.steps[0].owner, plan.steps[1].owner
	if first == nil || second == nil || first == second {
		t.Fatal("distinct typed owners collapsed")
	}
	want := []boundedSignalFieldStep{
		{kind: boundedSignalFieldMake, owner: first, capacity: 1},
		{kind: boundedSignalFieldMake, owner: second, capacity: 2},
		{kind: boundedSignalFieldTry, owner: first},
		{kind: boundedSignalFieldTry, owner: first},
		{kind: boundedSignalFieldTry, owner: second},
		{kind: boundedSignalFieldTry, owner: second},
		{kind: boundedSignalFieldTry, owner: second},
		{kind: boundedSignalFieldTake, owner: first},
		{kind: boundedSignalFieldTry, owner: first},
	}
	for i, expected := range want {
		if plan.steps[i] != expected {
			t.Fatalf("step %d: got %+v, want %+v", i, plan.steps[i], expected)
		}
	}
	if step := plan.steps[len(want)]; step.kind != boundedSignalFieldPrint || step.print == nil {
		t.Fatal("final source-order statement not retained")
	}
}

func TestBoundedSignalFieldRefusesUnprovenOperations(t *testing.T) {
	const receive = "\t<-first.pending\n"
	const finalTry = "\tfirst.Try()\n\tprintln(\"done\")\n"
	for _, tc := range []struct {
		name, original, replacement string
	}{
		{
			name:        "empty-after-drain",
			original:    receive,
			replacement: receive + receive,
		},
		{
			name:        "owner-alias",
			original:    finalTry,
			replacement: "\talias := first\n\talias.Try()\n\tprintln(\"done\")\n",
		},
		{
			name:        "channel-field-reassignment",
			original:    receive,
			replacement: receive + "\tfirst.pending = make(chan struct{}, 1)\n",
		},
		{
			name:        "goroutine-call",
			original:    finalTry,
			replacement: "\tgo first.Try()\n\tprintln(\"done\")\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if n := strings.Count(boundedSignalFieldTestSource, tc.original); n != 1 {
				t.Fatalf("expected one source edit site, found %d", n)
			}
			source := strings.Replace(boundedSignalFieldTestSource, tc.original, tc.replacement, 1)
			if plan := proveSignalFieldTestSource(t, source); plan != nil {
				t.Fatalf("unproven signal-field operations produced a plan: %+v", plan)
			}
		})
	}
}
