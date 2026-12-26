package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

func TestEagerStartupArrayPreservesScheduleAndScalarReads(t *testing.T) {
	c, p, _ := checkEagerLiteralTest(t, `package registry
var numbers = [...]int16{4, -1, 9}
var words = [...]string{"first", "second"}
var empty = [...]string{}
func init() {}
func lookup(i int) (int16, string, int) {
	if len(empty) != 0 { return numbers[i], empty[i], 0 }
	return numbers[i], words[i], len(words)
}
`)
	plan := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true })
	if plan == nil || len(plan.units) != 1 || len(plan.units[0].initializers) != 3 ||
		plan.scalarInitTasks == nil || len(plan.scalarInitTasks.declarationArrays) != 3 ||
		len(plan.scalarInitTasks.arrayReads) != 4 {
		t.Fatal("lost private dense constant arrays and exact source read sites")
	}
	c.closedPackageInit = plan
	e := Emitter{c: c, p: p}
	for _, row := range plan.units[0].initializers {
		q := plan.scalarInitTasks.declarationArrays[row.destinations[0]]
		if q == nil || q.source != ast.Unparen(row.expression) {
			t.Fatal("array does not match the exact typed initializer row")
		}
		var rust strings.Builder
		e.emitClosedPackageInitializer(&rust, row)
		if got := rust.String(); !strings.Contains(got, "std::array::from_fn") ||
			!strings.Contains(got, ".borrow_mut()") {
			t.Fatalf("lost ordinary source array allocation/store: %s", got)
		}
	}
	for site, q := range plan.scalarInitTasks.arrayReads {
		if got := e.emitEagerStartupArrayRead(q, site); !strings.Contains(got, "usize::try_from(") ||
			!strings.Contains(got, ".borrow()[_rg_fixed_table_index].clone()") {
			t.Fatalf("source index not evaluated once before scalar borrow: %s", got)
		}
	}
}

func TestEagerStartupArrayRefusesUnprovedHeaderUses(t *testing.T) {
	for _, variant := range []string{
		`var table = [...]int8{1}
func use(i int) { table[i] = 3 }`,
		`var table = [...]int8{1}
func use() { other := table[:]; _ = other }`,
		`var table = [...]int8{1}
func use(i int) *int8 { return &table[i] }`,
		`var table = [...]int8{1}
func use() { for _, x := range table { _ = x } }`,
		`var table = [...]int8{number()}
func number() int8 { return 1 }
func use(i int) int8 { return table[i] }`,
		`var table = [3]int8{1: 2}
func use(i int) int8 { return table[i] }`,
		`var table = [...]int8{1}
func use() [1]int8 { return table }`,
	} {
		c, p, _ := checkEagerLiteralTest(t, "package registry\n"+variant+"\nfunc init() {}\n")
		if got := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); got != nil {
			t.Fatalf("admitted an unproved header or constructor:\n%s", variant)
		}
	}
}
