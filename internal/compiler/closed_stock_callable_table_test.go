package compiler

import (
	"encoding/json"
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
			if !control.pure {
				defer func() {
					r, ok := recover().(Reject)
					if !ok || r.Code != closedPackageInitFeature || !strings.Contains(r.Detail, "read-only nonrecursive callbacks") || len(c.files) != 0 {
						t.Fatalf("wrong callback refusal: %#v, files=%v", r, c.files)
					}
				}()
				c.planClosedStockCallableTable(p)
				return
			}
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

func TestClosedStockCallableTableReceiptCountsRetainedSites(t *testing.T) {
	c, p := closedStockWitness(t, `
type Payload struct { Count int }
var Seed = &Payload{Count:1}
func convert(s string) string { return s }
`, `
type row struct { Value *Payload; Convert func(string) string }
var rows = []row{{Seed, convert}}
func TestNamed(t *testing.T) {
    for _, item := range rows { _ = item.Convert("active") }
}
func dead() {
    for _, item := range rows { _ = item.Convert("unreachable") }
}
`)
	c.pkgs = map[string]*Package{p.Type.Path(): p}
	c.stockCallableTable = c.planClosedStockCallableTable(p)
	q := c.stockCallableTable
	if q == nil || len(q.calls) != 2 || len(q.ranges) != 2 {
		t.Fatalf("negative control did not contain two sites before reachability: %#v", q)
	}
	key := "go2rust-closed-stock-callable-table.json"
	if c.files[key] != nil {
		t.Fatal("eligibility pass published a premature receipt")
	}
	c.retainClosedStockTestGraph(p)
	if len(q.calls) != 1 || len(q.ranges) != 1 {
		t.Fatalf("unreachable sites remained in the lowering plan: calls=%d ranges=%d", len(q.calls), len(q.ranges))
	}
	var ledger struct {
		Ranges int `json:"range_sites"`
		Calls  int `json:"direct_field_calls"`
		Rows   int `json:"rows_in_go_init_order"`
	}
	if err := json.Unmarshal(c.files[key], &ledger); err != nil || ledger.Ranges != 1 || ledger.Calls != 1 || ledger.Rows != 1 {
		t.Fatalf("wrong retained callable receipt: %v, %s", err, c.files[key])
	}
}

func TestClosedStockCallableTableRejectsBlankFields(t *testing.T) {
	for _, tc := range []struct{ label, pointer, callback string }{
		{"both blank", "_", "_"},
		{"pointer blank", "_", "Convert"},
		{"callback blank", "Pointer", "_"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			c, p := closedStockWitness(t, `
type Payload struct { Count int }
var Seed = &Payload{Count:1}
func convert(s string) string { return s }
`, `
type pair struct {`+tc.pointer+` *Payload; `+tc.callback+` func(string) string }
var rows = []pair{{Seed, convert}}
func TestNamed(t *testing.T) {}
`)
			c.pkgs = map[string]*Package{p.Type.Path(): p}
			defer func() {
				r, ok := recover().(Reject)
				if !ok || r.Code != closedPackageInitFeature || !strings.Contains(r.Detail, "nonblank field names") || len(c.files) != 0 {
					t.Fatalf("blank field was not refused before emission: %#v, files=%v", r, c.files)
				}
			}()
			c.planClosedStockCallableTable(p)
		})
	}
}
