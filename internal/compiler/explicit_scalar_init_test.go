package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func testExplicitInitPackage(t *testing.T, inputs ...string) (*Compiler, *Package) {
	t.Helper()
	fs := token.NewFileSet()
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}, Scopes: map[ast.Node]*types.Scope{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Implicits: map[ast.Node]types.Object{},
	}
	p := &Package{GoPackage: GoPackage{ImportPath: "main", Name: "main"}, Info: info}
	for i, s := range inputs {
		name := []string{"first.go", "second.go"}[i]
		f, err := parser.ParseFile(fs, name, s, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		p.Files = append(p.Files, f)
		p.GoFiles = append(p.GoFiles, name)
	}
	var err error
	p.Type, err = (&types.Config{Importer: importer.Default()}).Check(p.ImportPath, fs, p.Files, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}, p
}

func TestExplicitScalarInitRetainsVariablesAndFileOrder(t *testing.T) {
	c, p := testExplicitInitPackage(t, "package main\nvar y = x\nvar x = 91\nvar z int\n"+
		"func init() { z = y; y = 7 }\nfunc init() { x = z }\n",
		"package main\nvar final int\nfunc init() { final = y }\nfunc main() {}")
	plan := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true })
	if plan == nil || len(plan.units) != 1 || len(plan.units[0].initializers) != 2 {
		t.Fatalf("no real typed startup order: %#v", plan)
	}
	row := plan.units[0].initializers
	if row[0].destinations[0].Name() != "x" || row[1].destinations[0].Name() != "y" {
		t.Fatalf("startup lost go/types initialization dependencies: %#v", row)
	}
	c.closedPackageInit = plan
	var b strings.Builder
	c.emitClosedPackageInitialization(&b)
	contents := b.String()
	markers := []string{"g_x.with(", "g_y.with(", "__rg_scalar_init_0();", "__rg_scalar_init_1();", "__rg_scalar_init_2();"}
	for _, selected := range markers {
		i := strings.Index(contents, selected)
		if i < 0 {
			t.Fatalf("missing ordered startup marker %s: %s", selected, contents)
		}
		contents = contents[i+len(selected):]
	}
	units := plan.scalarInitTasks
	if n := len(units.bodies); n != 3 {
		t.Fatalf("wanted three physical source bodies, got %d", n)
	}
	first, second := p.Files[0].Decls, p.Files[1].Decls
	for i, d := range []*ast.FuncDecl{first[3].(*ast.FuncDecl), first[4].(*ast.FuncDecl), second[1].(*ast.FuncDecl)} {
		e := Emitter{c: c, p: p}
		code, symbol := e.explicitScalarInitBody(d)
		if symbol != units.packageFns[p][i] || !strings.Contains(code, "let _rg_pkg_rhs = ") ||
			!strings.Contains(code, "borrow_mut()") {
			t.Fatalf("wrong mapped init body %d: %q %s", i, symbol, code)
		}
	}
	p.GoFiles[0], p.GoFiles[1] = p.GoFiles[1], p.GoFiles[0]
	if c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }) != nil {
		t.Fatal("unproven file order selected explicit init")
	}
}

func TestExplicitScalarInitDoesNotAssumeCallOrWriteOrder(t *testing.T) {
	for _, s := range []string{
		"package main\nvar x int\nfunc local() int { return 1 }\nfunc init() { x = local() }\nfunc main() {}",
		"package main\nvar x,y int\nfunc init() { x,y = y,x }\nfunc main() {}",
	} {
		c, p := testExplicitInitPackage(t, s)
		if got := c.planExplicitScalarInit([]*Package{p}, "omit", func() bool { return true }); got != nil {
			t.Fatal("explicit scalar startup accepted an unproved RHS or simultaneous destination")
		}
	}
}

func TestOfficialRundirBug191UsesRealTypedScalarInitializers(t *testing.T) {
	goVersion, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(goVersion)) != "go version go1.26.3 linux/amd64" {
		t.Skip("requires the pinned Go 1.26.3 linux/amd64 toolchain")
	}
	goRoot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(strings.TrimSpace(string(goRoot)), "test", "fixedbugs")
	if _, err := os.Stat(filepath.Join(root, "bug191.go")); os.IsNotExist(err) {
		t.Skip("requires the pinned Go source/test tree")
	}
	c := loadOfficialRundir(root, "bug191")
	p := c.closedPackageInit
	main := c.pkgs["main"]
	if p == nil || p.scalarInitTasks == nil || main == nil || len(p.units) != 3 || len(p.globals) != 2 ||
		len(p.scalarInitTasks.bodies) != 2 || len(p.scalarInitTasks.dotImports) != 2 {
		t.Fatalf("untouched Bug191 has a different canonical startup plan: %v", c.keys())
	}
	for i, name := range []string{"test/a", "test/b"} {
		pkg := c.pkgs[name]
		field := []string{"A", "B"}[i]
		v, _ := pkg.Type.Scope().Lookup(field).(*types.Var)
		if p.units[i].pkg != pkg || v == nil || !p.globals[v] {
			t.Fatalf("missing the physical original startup slot %s.%s", name, field)
		}
		n := 0
		for id, obj := range main.Info.Uses {
			if id.Name == field && obj == v {
				n++
			}
		}
		if n != 1 {
			t.Fatalf("main did not use the canonical dot-import %s.%s", name, field)
		}
	}
}

func TestExplicitEagerStartupReportsFirstActualTypedOpaqueImport(t *testing.T) {
	c, p := testExplicitInitPackage(t, `package main
type Node struct { N int }
var registry map[string]*Node
func init() { registry = map[string]*Node{"node": {N: 19}} }
func main() { println(registry["node"].N) }
`, `package main
import (
	realMath "math"
	"strconv"
)
func finite(f float64) bool { return !realMath.IsNaN(f) }
func format(x int) string { return strconv.Itoa(x) }
`)
	var first checkedStartupImportRefusal
	if got := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, &first); got != nil {
		t.Fatal("unproved external initialization was admitted")
	}
	firstImport := p.Files[1].Imports[0]
	binding := checkedInitImport(p, firstImport)
	if binding == nil || first.pkg != p.ImportPath || first.path != binding.Imported().Path() ||
		first.path != "math" || first.pos != firstImport.Pos() || c.closedPackageInit != nil {
		t.Fatalf("the real typed first importer was lost or the graph was activated: %#v", first)
	}
}

func TestStartupStockFloatPredicatesKeepCompleteTypedImportScope(t *testing.T) {
	const registry = `package main
type Row struct { N int }
var rows map[string]*Row
func init() { rows = map[string]*Row{"row": {N: 19}} }
func main() { println(rows["row"].N, predicate(0)) }
`
	const supported = `package main
import stock "math"
func predicate(x float64) bool { return stock.IsNaN(x) || stock.IsInf(x, -1) || stock.IsNaN(stock.NaN()) }
func clip(x float64) float64 { return min(max(stock.Abs(x), -stock.MaxFloat64), stock.MaxFloat64) }
func finiteMantissa(x float64) float64 {
	if stock.IsNaN(x) { return x }
	return stock.Float64frombits((stock.Float64bits(x) & 0x800fffffffffffff) | 0x3ff0000000000000)
}
func signedRange(n int64) float64 {
	if stock.MinInt <= n && n <= stock.MaxInt { return 0 }
	return stock.Inf(-1)
}
`
	t.Run("pinned exact typed scalar math", func(t *testing.T) {
		c, p := testExplicitInitPackage(t, registry, supported)
		c.standardMathPredicates = true // Real Go importer above; mirror the pinned loader's stock metadata.
		var first checkedStartupImportRefusal
		got := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, &first)
		if got == nil || len(got.scalarInitTasks.registries) != 1 || first.pos.IsValid() {
			t.Fatalf("stateless actual stock predicates prevented ordinary initialization: %#v %#v", got, first)
		}
	})
	for name, extra := range map[string]string{
		"unproved direct math":       "func other(x float64) float64 { return stock.Pow(x, 2) }\n",
		"retained math function":     "func other() func(float64) float64 { return stock.Abs }\n",
		"unproved bitcast exponent": "func other(x uint64) float64 { return stock.Float64frombits(x) }\n",
		"unproved NaN payload":      "func other(x float64) float64 { return stock.Float64frombits((stock.Float64bits(x) & 0x800fffffffffffff) | 0x3ff0000000000000) }\n",
		"other stock constant":      "func other() float64 { return stock.Pi }\n",
	} {
		t.Run(name, func(t *testing.T) {
			c, p := testExplicitInitPackage(t, registry, supported+extra)
			c.standardMathPredicates = true
			var first checkedStartupImportRefusal
			got := c.planExplicitScalarInitObserving([]*Package{p}, "omit", func() bool { return true }, &first)
			if got != nil || first.pos != p.Files[1].Imports[0].Pos() || first.path != "math" {
				t.Fatalf("incomplete typed import was mislabeled: %#v %#v", got, first)
			}
		})
	}
}
