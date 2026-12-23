package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

func TestEagerVarRegistryKeepsCheckedPackagePhase(t *testing.T) {
	t.Setenv("GOARCH", "amd64")
	t.Setenv("GOAMD64", "v1")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "")
	root, err := filepath.Abs("testdata/checked-var-registry")
	if err != nil {
		t.Fatal(err)
	}
	c := load(root, "", ".", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	c.planClosedPackageInitializationWithProfile("omit", func() bool { return true })
	const path = "example.invalid/checked-var-registry"
	plan := c.closedPackageInit
	owner := c.pkgs[path+"/owner"]
	if plan == nil || owner == nil || len(plan.units) != 2 ||
		plan.units[0].pkg != owner || plan.units[1].pkg != c.pkgs[path] || plan.scalarInitTasks == nil {
		t.Fatalf("lost the checked owner-before-consumer package order: %#v", plan)
	}
	wantRows := []string{"registry", "marker", "before"}
	rows := plan.units[0].initializers
	if len(rows) != len(wantRows) || len(owner.Info.InitOrder) != len(rows) {
		t.Fatalf("lost original typed initializer rows: %#v", rows)
	}
	for i, row := range rows {
		stock := owner.Info.InitOrder[i]
		if len(row.destinations) != 1 || row.destinations[0] != stock.Lhs[0] ||
			row.destinations[0].Name() != wantRows[i] || row.expression != stock.Rhs || row.destinations[0].Pkg() != owner.Type {
			t.Fatalf("initializer no longer refers to the ordered typed source row %d: %#v", i, row)
		}
		if (row.eagerLiteral != nil) != (i == 0) {
			t.Fatalf("aggregate plan attached to wrong physical row %d: %#v", i, row)
		}
	}
	registry := rows[0].destinations[0]
	tasks := plan.scalarInitTasks
	if !plan.globals[registry] || tasks.registries[registry] != rows[0].eagerLiteral ||
		len(tasks.registries) != 1 || len(tasks.lookups) != 5 ||
		len(tasks.packageFns[owner]) != 1 || len(tasks.bodies) != 2 {
		t.Fatalf("the map must be one slot with one variable store and retain both explicit bodies: %#v", tasks)
	}
	c.emit()
	ownerScope := "crate::" + packageName(owner.ImportPath) + "::"
	consumerScope := "crate::" + packageName(path) + "::"
	entry := string(c.files["src/main.rs"])
	left := entry
	for _, marker := range []string{
		ownerScope + "g_registry.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ",
		ownerScope + "g_marker.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ",
		ownerScope + "g_before.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ",
		ownerScope + "__rg_scalar_init_0();",
		consumerScope + "g_consumer.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ",
		consumerScope + "__rg_scalar_init_0();",
		"fn main() { __rg_init_closed_package();",
	} {
		at := strings.Index(left, marker)
		if at < 0 {
			t.Fatalf("lost startup phase %q: %s", marker, entry)
		}
		left = left[at+len(marker):]
	}
	leaf := string(c.files["src/ported/owner/owner.rs"])
	if strings.Count(entry, ownerScope+"g_registry.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ") != 1 ||
		strings.Count(leaf, "static _rg_init_global_g_registry:") != 1 ||
		strings.Contains(leaf, "g_registry.with(|_rg_pkg_slot| *_rg_pkg_slot.borrow_mut() = ") {
		t.Fatalf("the var event must commit exactly one shared header, never from the explicit body: %s\n%s", entry, leaf)
	}
}

func TestEagerVarRegistryRefusesUnprovedEventsAndHeaderUses(t *testing.T) {
	const input = `package main
type Record struct{ Value int }
var registry = map[string][]*Record{"live": {{Value: 19}}}
var phase = 1
func init() { phase = 2 }
func main() { println(registry["live"][0].Value, phase) }
`
	cases := map[string]string{
		"nonliteral": strings.Replace(input, `var registry = map[string][]*Record{"live": {{Value: 19}}}`,
			"var registry = newRegistry()\nfunc newRegistry() map[string][]*Record { return nil }", 1),
		"shared-declaration": strings.Replace(input, `var registry = map[string][]*Record{"live": {{Value: 19}}}`,
			`var registry, sibling = map[string][]*Record{"live": {{Value: 19}}}, 1`, 1),
		"exported":    strings.ReplaceAll(input, "registry", "Registry"),
		"named-key":   strings.ReplaceAll(input, "map[string]", "map[Key]") + "type Key string\n",
		"escape":      input + "func expose() map[string][]*Record { return registry }\n",
		"overwrite":   input + "func init() { registry = map[string][]*Record{} }\n",
		"entry-write": input + "func mutate() { registry[\"live\"] = nil }\n",
	}
	c, p := testExplicitInitPackage(t, input)
	binding, _ := p.Type.Scope().Lookup("registry").(*types.Var)
	if got := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); got == nil ||
		got.scalarInitTasks.registries[binding] == nil {
		t.Fatal("positive standalone declaration did not reach the typed eager plan")
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			probe, pkg := testExplicitInitPackage(t, src)
			if got := probe.planExplicitScalarInit([]*Package{pkg}, "omit", func() bool { return true }); got != nil {
				t.Fatal("unproved declaration or header joined the active startup plan")
			}
		})
	}
	// A checked row with an AST expression that is not the physical
	// declaration RHS is not an aggregate startup event.
	for _, row := range p.Info.InitOrder {
		if len(row.Lhs) == 1 && row.Lhs[0] == binding {
			short := *row.Rhs.(*ast.CompositeLit)
			row.Rhs = &short
		}
	}
	if got := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); got != nil {
		t.Fatal("detached RHS erroneously joined the startup plan")
	}
}
