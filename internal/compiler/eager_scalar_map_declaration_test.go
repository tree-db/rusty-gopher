package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestEagerScalarMapDeclarationUsesDirectCheckerSchedule(t *testing.T) {
	c, p, _ := checkEagerLiteralTest(t, `package registry
const first = 73
var prior = 9
var table = map[string]int{"word": first, "zero": 0}
var later = prior
func init() { prior = 11 }
func lookup(key string) (int, bool) { v, ok := table[key]; return v, ok }
`)
	plan := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true })
	if plan == nil || len(plan.units) != 1 || plan.scalarInitTasks == nil {
		t.Fatal("missing checked declaration startup")
	}
	slot, _ := p.Type.Scope().Lookup("table").(*types.Var)
	q := plan.scalarInitTasks
	owned := q.declarationRegistries[slot]
	if owned == nil || q.registries[slot] != owned || len(owned.root.entries) != 2 ||
		len(q.lookups) != 1 || len(q.ranges) != 0 || len(plan.units[0].initializers) != 3 {
		t.Fatalf("literal declaration lost its actual ordered map and lookup: %#v", owned)
	}
	row := plan.units[0].initializers[1]
	if row.destinations[0] != slot || row.expression != owned.root.source {
		t.Fatal("the actual go/types.InitOrder row was not retained")
	}
	if got := plan.units[0].initializers[2].destinations[0].Name(); got != "later" {
		t.Fatalf("declaration reordered later original initializer: %s", got)
	}
	c.closedPackageInit = plan
	e := Emitter{c: c, p: p}
	var rust strings.Builder
	e.emitClosedPackageInitializer(&rust, row)
	if got := rust.String(); !strings.Contains(got, ">::literal(vec![") ||
		!strings.Contains(got, "_rg_pkg_rhs") || strings.Count(got, ".borrow_mut()") != 1 {
		t.Fatalf("missing original once-eager allocation and map header store: %s", got)
	}
	for site, reads := range q.lookups {
		if got := e.emitEagerRegistryLookup(reads, site); !strings.Contains(got, ".get_ok(") {
			t.Fatalf("comma-ok lookup changed: %s", got)
		}
	}
}

func TestEagerScalarMapDeclarationRefusesOtherUsesAndEffects(t *testing.T) {
	for _, variant := range []string{
		`var table = map[string]int{"x": 1}
func use() { table["x"] = 3 }`,
		`var table = map[string]int{"x": 1}
func use() { delete(table, "x") }`,
		`var table = map[string]int{"x": 1}
func use() { other := table; _ = other }`,
		`var table = map[string]int{"x": 1}
func use() { for k := range table { _ = k } }`,
		`var table = map[string]int{"x": number()}
func number() int { return 1 }
func use() int { return table["x"] }`,
		`var table = map[string]int{"x": 1}
func use() int { return table["x"] }
var another = table["x"]`,
	} {
		c, p, _ := checkEagerLiteralTest(t, "package registry\n"+variant+"\nfunc init() {}\n")
		if q := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); q != nil {
			t.Fatalf("admitted an unproved header use or startup expression:\n%s", variant)
		}
	}
}

func TestEagerScalarMapDeclarationRejectsUnownedShape(t *testing.T) {
	_, p, _ := checkEagerLiteralTest(t, `package registry
var Exported = map[string]int{"x": 1}
var pairA, pairB = map[string]int{"x": 1}, map[string]int{"x": 2}
var different = map[string]bool{"x": true}
func init() {}
`)
	for _, raw := range p.Files[0].Decls {
		if decl, ok := raw.(*ast.GenDecl); ok && decl.Tok == token.VAR {
			for _, s := range decl.Specs {
				if got := planEagerScalarMapDeclaration(p, s.(*ast.ValueSpec)); got != nil {
					t.Fatal("admitted an unsupported declaration shape")
				}
			}
		}
	}
}
