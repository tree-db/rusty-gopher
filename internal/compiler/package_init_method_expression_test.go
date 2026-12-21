package compiler

import (
	"go/ast"
	"testing"
)

func TestClosedMethodInitializersKeepGoDependencyOrder(t *testing.T) {
	const source = `package main

type marker interface {
	record() int
}

type amber struct{}
type cobalt struct{}

var trace int
var firstCarrier amber
var secondCarrier cobalt

func (amber) record() int {
	trace = trace*10 + 1
	return trace
}

func (cobalt) record() int {
	trace = trace*10 + 2
	return trace
}

// This declaration has to wait until both dependent methods have run.
var total = first + second
var first = marker.record(firstCarrier)
var second = cobalt.record(secondCarrier)

func main() {
	println(first, second, total, trace)
}
`
	p, fs := checkedMethodFixture(t, source)
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	c.planClosedPackageInitialization("omit")
	plan := c.closedPackageInit
	if plan == nil || len(plan.units) != 1 || len(plan.methodInitializers) != 2 {
		t.Fatal("the exact selected methods were not planned")
	}
	rows := plan.units[0].initializers
	order := []string{"first", "second", "total"}
	if len(rows) != len(order) {
		t.Fatalf("initializer count = %d", len(rows))
	}
	for i, row := range rows {
		if got := row.destinations[0].Name(); got != order[i] {
			t.Fatalf("row %d = %s, want %s", i, got, order[i])
		}
		if i < 2 {
			call, _ := ast.Unparen(row.expression).(*ast.CallExpr)
			method := plan.methodInitializers[call]
			if method == nil || method.call != call {
				t.Fatalf("%s lost its exact Go RHS", order[i])
			}
		}
	}
}
