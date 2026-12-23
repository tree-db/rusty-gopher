package compiler

import "testing"

func TestStartupStockTextErrorKeepsPhysicalImportAndEffectsSeparate(t *testing.T) {
	const registry = `package main
type Row struct { N int }
var rows map[string]*Row
func init() { rows = map[string]*Row{"row": {N: 19}} }
func main() { println(rows["row"].N, report() != nil) }
`
	const constructor = `package main
import stock "errors"
func report() error { return stock.New("part " + "one") }
`
	t.Run("stock constant text constructor after startup", func(t *testing.T) {
		c, p := testExplicitInitPackage(t, registry, constructor)
		c.standardErrorQueries = true
		var first checkedStartupImportRefusal
		plan := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, &first)
		if plan == nil || len(plan.scalarInitTasks.registries) != 1 || first.pos.IsValid() || c.closedPackageInit != nil {
			t.Fatalf("the independently checked startup plan did not keep the exact text constructor: %#v %#v", plan, first)
		}
	})
	for name, extra := range map[string]string{
		"retained constructor": "func other() func(string) error { return stock.New }\n",
		"other provider call":  "func other(err error) bool { return stock.Is(err, report()) }\n",
		"dynamic argument":     "func other(s string) error { return stock.New(s) }\n",
	} {
		t.Run(name, func(t *testing.T) {
			c, p := testExplicitInitPackage(t, registry, constructor+extra)
			c.standardErrorQueries = true
			var first checkedStartupImportRefusal
			plan := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, &first)
			if plan != nil || first.pos != p.Files[1].Imports[0].Pos() || first.path != "errors" {
				t.Fatalf("incomplete physical errors binding did not fail closed: %#v %#v", plan, first)
			}
		})
	}
	t.Run("no stock provider metadata", func(t *testing.T) {
		c, p := testExplicitInitPackage(t, registry, constructor)
		if c.checkedStartupTextErrorImport(p, p.Files[1], p.Files[1].Imports[0]) {
			t.Fatal("unproved stock provider passed the startup binding proof")
		}
	})
	t.Run("same constructor is not a startup effect permit", func(t *testing.T) {
		const withCall = `package main
import stock "errors"
var notScalar = stock.New("not a proven scalar slot")
func report() error { return nil }
`
		c, p := testExplicitInitPackage(t, registry, withCall)
		c.standardErrorQueries = true
		if !c.checkedStartupTextErrorImport(p, p.Files[1], p.Files[1].Imports[0]) {
			t.Fatal("the exact stateless source binding was not recognized")
		}
		if plan := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, nil); plan != nil {
			t.Fatal("an import proof enabled an unsupported startup effect")
		}
	})
}
