package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestSingleRootLiveStringFixtureTypedCensus(t *testing.T) {
	const input = `package fixture
import (
	"sort"
	"testing"
)
type words []string
func (w words) Len() int { return len(w) }
func (w words) Less(i,j int) bool { return w[i] < w[j] }
func (w words) Swap(i,j int) { w[i],w[j] = w[j],w[i] }
func reorder(w []string) { sort.Sort(words(w)) }

var sample = []string{"rain", "雪"}
func TestOne(t *testing.T) {
	first := sample[:]
	second := sample[:]
	reorder(first)
	if first[0] != second[0] || cap(first) != 2 { t.Fatal("different shared view") }
}
func TestTwo(t *testing.T) {
	sample := []string{"a"}
	if sample[0] != "a" { t.Fatal("not local") }
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "string_fixture_test.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check(
		"example.invalid/live-string-fixture", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, unitExamplesSelection: true}
	c.collectTestHelpers()
	c.collectLiveUnitStringFixtures()
	plan := c.liveUnitStringFixtures
	v, _ := pkg.Scope().Lookup("sample").(*types.Var)
	if plan == nil || !plan.holders[v] || len(plan.holders) != 1 || len(plan.views) != 2 {
		t.Fatalf("expected the shared holder only in one closed actual root: %+v", plan)
	}
	e := Emitter{c: c, p: p, test: true}
	for site := range plan.views {
		if actual := e.liveUnitStringFixtureRead(site); actual != e.globalRead(v) || !strings.Contains(actual, ".clone()") {
			t.Fatalf("view should clone the original header, not detach its backing: %s", actual)
		}
	}
	// A use not bound to the proved root or a preserved whole view must
	// leave the old route intact. Exercise metadata only, not a bad run.
	extra := ast.NewIdent("unknown")
	info.Uses[extra] = v
	c.liveUnitStringFixtures = nil
	c.collectLiveUnitStringFixtures()
	delete(info.Uses, extra)
	if c.liveUnitStringFixtures != nil {
		t.Fatal("admitted holder with an uncensused binding use")
	}
}
