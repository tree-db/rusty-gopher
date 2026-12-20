package compiler

import (
	"strings"
	"testing"
)

func TestClosedStockCallableTableInitializerAndUses(t *testing.T) {
	production := `
type ItemState struct { n int }
func (p *ItemState) Number() int { return p.n }
func (p ItemState) Snapshot() *ItemState { p.n = 42; return &p }
var source = &ItemState{n:42}
var writes int
func convert(s string) string { return s }
`
	unit := `
type pairData struct { state *ItemState; apply func(string) string }
var selectedRows=[]pairData{{source,convert},{source.Snapshot(),convert}}
func TestNamed(t *testing.T) {
    for _, row:=range selectedRows {
        if row.state.Number()!=42 || row.apply("x")!="x" { t.Fatal("unexpected state") }
    }
}
`
	check := func(body string, want bool) {
		c, p := closedStockWitness(t, production, body)
		c.pkgs = map[string]*Package{p.Type.Path(): p}
		plan := c.planClosedStockCallableTable(p)
		if want {
			if plan == nil || len(plan.rows) != 2 || len(plan.references) != 2 || len(plan.calls) != 1 || len(plan.ranges) != 1 || !plan.separatedReads || !plan.pureCallbacks {
				t.Fatalf("wrong finite table plan: %#v", plan)
			}
		} else if plan != nil {
			t.Fatal("unproved table or callback escaped the finite plan")
		}
	}
	check(unit, true)
	for _, control := range []struct {
		label, old, replacement string
		copy, pure              bool
	}{
		{"copy method mutates package state", "p.n = 42; return &p", "writes++; p.n = 42; return &p", false, true},
		{"callback mutates package state", "return s }", "writes++; return s }", true, false},
		{"callback re-enters itself", "return s }", "return convert(s) }", true, false},
	} {
		t.Run(control.label, func(t *testing.T) {
			mutant := strings.Replace(production, control.old, control.replacement, 1)
			if mutant == production {
				t.Fatal("control did not change code")
			}
			c, p := closedStockWitness(t, mutant, unit)
			c.pkgs = map[string]*Package{p.Type.Path(): p}
			plan := c.planClosedStockCallableTable(p)
			if plan == nil || plan.separatedReads != control.copy || plan.pureCallbacks != control.pure {
				t.Fatalf("incorrect side-effect proof: %#v", plan)
			}
		})
	}
	for _, test := range []struct{ name, find, replace string }{
		{"nil pointer to code", "source,convert", "source,nil"},
		{"closure", "source,convert", "source,func(x string) string { return x }"},
		{"table write", "for _, row:=range selectedRows {", "selectedRows[0].apply=convert; for _, row:=range selectedRows {"},
		{"row mutation", "if row.state.Number()", "row.apply=convert; if row.state.Number()"},
		{"row escape", "if row.state.Number()", "_ = row; if row.state.Number()"},
		{"function alias", "if row.state.Number()", "f:=row.apply; _=f; if row.state.Number()"},
		{"pointer alias", "if row.state.Number()", "ptr:=row.state; _=ptr; if row.state.Number()"},
	} {
		t.Run(test.name, func(t *testing.T) { check(strings.Replace(unit, test.find, test.replace, 1), false) })
	}
}
