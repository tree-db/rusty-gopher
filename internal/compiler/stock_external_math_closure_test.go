package compiler

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"runtime"
	"strings"
	"testing"
)

func TestStockExternalMathRetainsActualTableOwnersAndNoOtherEffects(t *testing.T) {
	const original = `package math_test
import (
	. "math"
	"testing"
)
var bases = [][2]float64{{1, 2}, {Copysign(0,-1), 3}, {Nextafter(1, 2), Inf(-1)}}
var expected = []float64{1, Copysign(0,-1), NaN()}
var unused = append(expected, 3)
var omittedFloatBits = Float64frombits(0xfff8000000000000)
var omittedPairs = [][2]float64{{omittedFloatBits, NaN()}}
var unusedItem = Pow
func alike(x, y float64) bool {
	switch {
	case IsNaN(x) && IsNaN(y):
		return true
	case x == y:
		return Signbit(x) == Signbit(y)
	}
	return false
}
func TestRoot(t *testing.T) {
	for i:=0; i<len(bases); i++ {
		if got:=Pow(bases[i][0], bases[i][1]); !alike(got, expected[i]) {
			t.Errorf("got %g, want %g",got,expected[i])
		}
	}
}
`
	check := func(t *testing.T, source string, positive, rangeRows bool) {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "all_test.go", source, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
			Implicits: map[ast.Node]types.Object{},
		}
		id := "math_test [math.test]"
		pkg, err := (&types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}).Check(id, fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{GoPackage: GoPackage{ForTest:"math", ImportPath:id}, Type: pkg, Info: info, Files: []*ast.File{file}}
		var stock *types.Package
		for _, dep := range pkg.Imports() {
			if dep.Path() == "math" {
				stock = dep
			}
		}
		var root *ast.FuncDecl
		for _, decl := range file.Decls {
			if d, ok := decl.(*ast.FuncDecl); ok && d.Name.Name == "TestRoot" {
				root = d
			}
		}
		c := &Compiler{fs: fs, pkgs: map[string]*Package{id: p}}
		ready, err := c.planStockExternalMath(p, stock, root)
		if !positive {
			if err == nil || ready != nil {
				t.Fatal("unsupported source crossed the original typed-unit boundary")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		powers, indexes, ranges := 1, 4, 0
		if rangeRows {
			powers, indexes, ranges = 2, 4, 1
		}
		if len(ready.functions) != 2 || len(ready.tables) != 2 || len(ready.order) != 2 ||
			len(ready.powers) != powers || len(ready.signbits) != 2 || len(ready.indexes) != indexes ||
			len(ready.lengths) != 1 || len(ready.ranges) != ranges {
			t.Fatalf("wrong selected graph sizes: functions=%d tables=%d order=%d power=%d sign=%d read=%d len=%d range=%d",
				len(ready.functions), len(ready.tables), len(ready.order), len(ready.powers), len(ready.signbits), len(ready.indexes), len(ready.lengths), len(ready.ranges))
		}
		if ready.order[0].variable.Name() != "bases" || ready.order[1].variable.Name() != "expected" {
			t.Fatal("retained table initialization did not use Go's checked order")
		}
	}
	check(t, original, true, false)
	rowSource := strings.TrimSuffix(original, "}\n") + `	for _, row := range bases {
		if got := Pow(row[0], row[1]); !alike(got, row[0]) {
			t.Errorf("got %g, want %g", got, row[0])
		}
	}
}
`
	t.Run("immutable fixed rows", func(t *testing.T) {
		check(t, rowSource, true, true)
	})
	t.Run("unowned range destination", func(t *testing.T) {
		check(t, strings.Replace(rowSource, "for _, row := range bases", "var row [2]float64; for _, row = range bases", 1), false, false)
	})

	for _, change := range []struct {
		name, before, after string
	}{
		{"write", "for i:=0;", "bases[0][0]=5; for i:=0;"},
		{"row-alias", "for i:=0;", "_=bases[0][:]; for i:=0;"},
		{"unproved-sign", "return false", "return Signbit(x)"},
		{"unproved-gamma-startup", "Pow(bases[i][0], bases[i][1])", "Gamma(bases[i][0])"},
		{"unprepared-logarithm", "Pow(bases[i][0], bases[i][1])", "Log2(bases[i][0])"},
		{"orphan-logarithm-peer", "if got:=Pow", "x := Ldexp(1, 2); _=x; if got:=Pow"},
		{"unprepared-bessel", "Pow(bases[i][0], bases[i][1])", "J0(bases[i][0])"},
		{"unprepared-hyperbolic", "Pow(bases[i][0], bases[i][1])", "Cosh(bases[i][0])"},
		{"live-bitcast-global-read", "bases = [][2]float64{{1, 2}", "bases = [][2]float64{{omittedFloatBits, 2}"},
		{"unproved-global-read", "var omittedFloatBits = Float64frombits(0xfff8000000000000)", "var omittedFloatBits = warm()\nfunc warm() float64 { return 1 }"},
		{"fallthrough", "return true", "fallthrough"},
		{"eager-external-call", "var unusedItem = Pow", "var unusedItem = hidden()\nfunc hidden() int { return 1 }"},
	} {
		t.Run(change.name, func(t *testing.T) {
			check(t, strings.Replace(original, change.before, change.after, 1), false, false)
		})
	}
}

func TestStockExternalMathErfUsesTypedRootInsteadOfItsName(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("exact portable source pins require Go 1.26.3 linux/amd64")
	}
	const unit = `package math_test
import (
	. "math"
	"testing"
)
func helper(x float64) float64 { return Erf(x) }
func TestNeutral(t *testing.T) {
	%s
}
`
	const path = "math_test [math.test]"
	for _, tc := range []struct {
		name, statements, operation, refusal string
		unpinned                              bool
	}{
		{name: "erf", statements: "_ = Erf(-0.75); _ = Erf(1.5)", operation: "erf_with_exp"},
		{name: "erfc", statements: "_ = Erfc(-0.75); _ = Erfc(1.5)", operation: "erfc_with_exp"},
		{name: "mixed", statements: "_ = Erf(0.5); _ = Erfc(1.5)", refusal: "mixes distinct stock Erf and Erfc"},
		{name: "counterfeit", statements: "var Erf func(float64) float64; _ = Erf(0.5)", refusal: "unproved testing, helper or builtin call"},
		{name: "outside-root", statements: "_ = Erf(0.5); _ = helper(1.5)", refusal: "exact selected root and pinned portable source"},
		{name: "unpinned", statements: "_ = Erf(0.5)", refusal: "exact selected root and pinned portable source", unpinned: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "ordinary_test.go", fmt.Sprintf(unit, tc.statements), parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			info := &types.Info{
				Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
				Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
				Implicits: map[ast.Node]types.Object{},
			}
			pkg, err := (&types.Config{Importer: importer.Default(), Sizes: types.SizesFor("gc", "amd64")}).Check(path, fs, []*ast.File{file}, info)
			if err != nil {
				t.Fatal(err)
			}
			p := &Package{GoPackage: GoPackage{ForTest: "math", ImportPath: path}, Type: pkg, Info: info, Files: []*ast.File{file}}
			var stock *types.Package
			for _, dep := range pkg.Imports() {
				if dep.Path() == "math" {
					stock = dep
				}
			}
			var root *ast.FuncDecl
			for _, decl := range file.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok && d.Name.Name == "TestNeutral" {
					root = d
				}
			}
			goRoot := runtime.GOROOT()
			if tc.unpinned {
				goRoot = t.TempDir()
			}
			c := &Compiler{fs: fs, heapGoRoot: goRoot}
			plan, err := c.planStockExternalMath(p, stock, root)
			if tc.refusal != "" {
				if plan != nil || err == nil || !strings.Contains(err.Error(), tc.refusal) {
					t.Fatalf("expected %q, got plan=%v err=%v", tc.refusal, plan != nil, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if plan == nil || plan.root != root || len(plan.functions) != 1 || len(plan.erfs) != 2 || len(plan.mathCalls) != 2 {
				t.Fatal("two canonical sites must belong to the selected declaration")
			}
			for call, operation := range plan.erfs {
				fn := externalCanonicalMathCall(p, stock, call)
				if operation != tc.operation || fn == nil || plan.mathCalls[call] != fn || nativeStockErfOperation(stock, fn) != operation {
					t.Fatal("retained site does not own the requested canonical stock operation")
				}
			}
		})
	}
}

func TestStockExternalMathRecordProjectionDoesNotShareBacking(t *testing.T) {
	const source = `package fixture
type row struct { f float64; s int }
var rows = []row{{1.25, -1}, {0, 2}}
func show(i int) {
	_, _ = rows[i].f, (rows)[i].s
	_ = len(rows)
	rows[i].s = i
	rows[i].s++
	_ = &rows[i].s
	_ = rows[i]
	for _, got := range rows { _ = got }
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "rows.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	checked, err := (&types.Config{}).Check("fixture", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: checked, Info: info, Files: []*ast.File{file}}
	row := file.Decls[0].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	named := externalMathScalarRecord(p, row)
	if named == nil {
		t.Fatal("private ordinary scalar result row did not type-check")
	}
	spec := file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
	v := info.Defs[spec.Names[0]].(*types.Var)
	q := &stockExternalMathPlan{pkg: p, scalarRecords: map[*types.Named]*ast.TypeSpec{named: row},
		indexes: map[*ast.IndexExpr]*externalMathTable{}, lengths: map[*ast.CallExpr]*externalMathTable{},
		ranges: map[*ast.RangeStmt]*externalMathTable{}}
	tab := q.scalarTable(v, spec, map[*types.Var]*ast.ValueSpec{v: spec})
	if tab == nil || tab.record != row {
		t.Fatal("checked table did not retain the physical row declaration")
	}
	sp := buildNativeIEEESignProof(Emitter{c: &Compiler{fs: fs}, p: p})
	if sp == nil {
		t.Fatal("could not build lexical typed-use index")
	}
	want := []bool{true, true, true, false, false, false, false, false}
	reads := 0
	ast.Inspect(file.Decls[2], func(node ast.Node) bool {
		if id, ok := node.(*ast.Ident); ok && info.Uses[id] == v {
			got := q.noteTableRead(sp, id, tab)
			if reads >= len(want) || got != want[reads] {
				t.Fatalf("closed record table use %d at %s certified=%t", reads, fs.Position(id.Pos()), got)
			}
			reads++
		}
		return true
	})
	if reads != len(want) || len(q.indexes) != 2 || len(q.lengths) != 1 || len(q.ranges) != 0 {
		t.Fatalf("wrong retained table projection: uses=%d fields=%d lengths=%d ranges=%d",
			reads, len(q.indexes), len(q.lengths), len(q.ranges))
	}
}
