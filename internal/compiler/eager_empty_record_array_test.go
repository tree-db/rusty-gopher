package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestEmptyRecordArrayOriginalZeroRange(t *testing.T) {
	c, p, _ := checkEagerLiteralTest(t, `package registry
var table = [...]struct { code int; message string }{}
func init() {}
func lookup(code int) string {
	for _, row := range table { if row.code == code { return row.message } }
	return "ordinary"
}
`)
	plan := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true })
	if plan == nil || len(plan.units) != 1 || len(plan.units[0].initializers) != 1 ||
		plan.scalarInitTasks == nil || len(plan.scalarInitTasks.emptyRecordArrays) != 1 ||
		len(plan.scalarInitTasks.emptyArrayRanges) != 1 {
		t.Fatal("zero-record declaration lost its closed range or exact initializer")
	}
	c.closedPackageInit = plan
	e := Emitter{c: c, p: p}
	q := plan.scalarInitTasks.emptyRecordArrays[p.Type.Scope().Lookup("table").(*types.Var)]
	if q == nil || q.source != ast.Unparen(plan.units[0].initializers[0].expression) {
		t.Fatal("the original checker initializer was replaced")
	}
	for _, raw := range p.Files[0].Decls {
		if decl, ok := raw.(*ast.GenDecl); ok && decl.Tok == token.VAR {
			spec := decl.Specs[0].(*ast.ValueSpec)
			out, _ := e.eagerEmptyRecordArraySlot(q, spec)
			if !strings.Contains(out, "RefCell<[(); 0]>") { t.Fatalf("lost zero storage: %s", out) }
		}
	}
	var rust strings.Builder
	e.emitClosedPackageInitializer(&rust, plan.units[0].initializers[0])
	if out := rust.String(); !strings.Contains(out, "_rg_empty_array_rhs: [(); 0] = []") ||
		strings.Count(out, ".borrow_mut()") != 1 {
		t.Fatalf("missing scheduled empty declaration: %s", out)
	}
	for r := range q.ranges {
		code := e.eagerEmptyRecordArrayRange(q, r)
		if !strings.Contains(code, ".borrow().len()") || !strings.Contains(code, "for _ in 0.._rg_zero_range_len {}") ||
			strings.Contains(code, "message") || strings.Contains(code, "code") {
			t.Fatalf("generated nonexistent range result or lost source evaluation: %s", code)
		}
	}
}

func TestEmptyRecordArrayRefusesOtherObservableOperations(t *testing.T) {
	for _, variant := range []string{
		`var table = [...]struct { code int }{{1}}
func use() { for _, row := range table { _ = row.code } }`,
		`var table = [...]struct { code int }{}
func use() { other := table; _ = other }`,
		`var table = [...]struct { code int }{}
func use() { _ = &table }`,
		`var table = [...]struct { code int }{}
func use() { _ = len(table) }`,
		`var table = [...]struct { code int }{}
func use() { label: for _, row := range table { _ = row; break label } }`,
	} {
		c, p, _ := checkEagerLiteralTest(t, "package registry\n"+variant+"\nfunc init() {}\n")
		if plan := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); plan != nil {
			t.Fatalf("admitted a different array shape or observable use:\n%s", variant)
		}
	}
}
