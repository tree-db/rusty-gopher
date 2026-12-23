package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestRegexpASCIIRunPattern(t *testing.T) {
	for _, tc := range []struct {
		pattern string
		want    regexpRunMask
	}{
		{`(\d+|\D+)`, regexpRunMask{0x3ff000000000000, 0}},
		{`(?:[^0-9]+|[0-9]+)`, regexpRunMask{0x3ff000000000000, 0}},
		{`([a-z]+|[^a-z]+)`, regexpRunMask{0, 0x7fffffe00000000}},
	} {
		mask, ok := parseRegexpASCIIRuns(tc.pattern)
		if !ok || mask != tc.want {
			t.Errorf("exact pattern %q: got %x, %v, want %x", tc.pattern, mask, ok, tc.want)
		}
	}
	for _, pattern := range []string{
		`([0-4]+|[4-9]+)`,          // overlap and not exhaustive
		`(\d+?|\D+)`,               // not maximal
		`(\p{Nd}+|\P{Nd}+)`,        // classification is not ASCII-only
		`(\d+|\D*)`,                // an empty match is possible
		`(\d+|\D+)$`,               // extra context requirement
	} {
		if _, ok := parseRegexpASCIIRuns(pattern); ok {
			t.Errorf("unexpected exhaustive greedy ASCII partition: %q", pattern)
		}
	}
}

func TestRegexpASCIIRunsClosedTypedOwner(t *testing.T) {
	const src = `package example
import regex "regexp"
var pieces = regex.MustCompile("([0-9]+|[^0-9]+)")
func tokenize(raw string) []string {
	return pieces.FindAllString(raw, -1)
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "ordinary.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check(
		"example.invalid/ascii-runs", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
		Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, stockLiteralRegexp: true}
	got := c.planRegexpASCIIRuns(p)
	if got == nil || !got.decls[f.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)] ||
		!got.imports[f.Imports[0]] || len(got.calls) != 1 {
		t.Fatalf("wrong typed producer/call/import graph: %+v", got)
	}
	r := f.Decls[2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	site, admitted := got.calls[r]
	if !admitted || site.limit != -1 || site.mask != (regexpRunMask{0x3ff000000000000, 0}) {
		t.Fatalf("wrong exact identity or limit: %+v", site)
	}
	c.regexpASCIIRuns = got
	e := Emitter{c: c, p: p}
	rust := e.emitRegexpASCIIRunCall(r)
	if !c.usesSlice || !got.used || strings.Count(rust, "g_raw") != 1 ||
		!strings.HasPrefix(rust, "crate::go_regexp_ascii_runs::find_all_string(") {
		t.Fatalf("the emitted call must evaluate the ordinary live string once: %s", rust)
	}
	// Another credible reference to the same package owner is not an
	// admitted call. Check bookkeeping only, not translation of a refusal.
	extra := ast.NewIdent("pieces")
	info.Uses[extra] = pkg.Scope().Lookup("pieces")
	after := c.planRegexpASCIIRuns(p)
	delete(info.Uses, extra)
	if after != nil {
		t.Fatal("an uncensused private regexp reference was accepted")
	}

	// The same physical aliased import also feeds an actual literal
	// MatchString fold and an ordinary local compiled-literal method.
	mixed := src + `
func constant() (bool, error) { return regex.MatchString("go+", "goo") }
func local() bool { r := regex.MustCompile("go+"); return r.MatchString("goo") }
`
	g, err := parser.ParseFile(fs, "mixed.go", mixed, parser.SkipObjectResolution)
	if err != nil { t.Fatal(err) }
	mi := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}}
	mp, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check(
		"example.invalid/ascii-runs-mixed", fs, []*ast.File{g}, mi)
	if err != nil { t.Fatal(err) }
	pp := &Package{GoPackage: GoPackage{ImportPath: mp.Path(), Name: mp.Name()}, Type: mp, Info: mi, Files: []*ast.File{g}}
	cc := &Compiler{fs: fs, pkgs: map[string]*Package{mp.Path(): pp}, stockLiteralRegexp: true}
	ee := Emitter{c: cc, p: pp}
	plan := &literalRegexpPlan{bindings: make(map[*ast.AssignStmt]regexBinding), values: make(map[*ast.CallExpr]regexLiteral),
		prints: make(map[*ast.ExprStmt]map[*ast.Ident]*types.Var)}
	for _, decl := range g.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			ee.collectRegexFunction(fn, plan)
		}
	}
	cc.literalRegexp = plan
	if len(plan.values) != 2 || len(plan.bindings) != 1 {
		t.Fatalf("expected actual typed literal folds (direct and local) and one native binding: %+v", plan)
	}
	constant := g.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	live := g.Decls[2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	if fold := ee.emitLiteralRegexCall(constant); !strings.HasPrefix(fold, "(true, <") {
		t.Fatalf("ordinary same-file literal MatchString was not folded: %s",fold)
	}
	cc.regexpASCIIRuns = cc.planRegexpASCIIRuns(pp)
	if cc.regexpASCIIRuns == nil || !cc.regexpASCIIRuns.imports[g.Imports[0]] || !cc.regexpASCIIRuns.decls[g.Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)] {
		t.Fatal("exact covered literal uses must not evict the real ASCII-run producer")
	}
	if out := ee.emitRegexpASCIIRunCall(live); !strings.HasPrefix(out, "crate::go_regexp_ascii_runs::find_all_string(") || strings.Count(out, "g_raw") != 1 {
		t.Fatalf("ordinary same-file ASCII-run read did not lower once: %s",out)
	}
	// A third import token not consumed by either exact plan remains
	// outside this aperture. Test typed bookkeeping only.
	extraImport := ast.NewIdent("regex")
	mi.Uses[extraImport] = mi.PkgNameOf(g.Imports[0])
	if cc.planRegexpASCIIRuns(pp) != nil {
		t.Fatal("an unrelated import use was incorrectly counted as covered")
	}
}

func TestRegexpASCIIRunNativeReference(t *testing.T) {
	// Same RE2 class partition as the unchanged Facette source. These
	// nominal values pin the ordinary Go reference, not generated Rust.
	reg := regexp.MustCompile(`(\d+|\D+)`)
	raw := "\xffé12\x00雪01"
	want := []string{"\xffé", "12", "\x00雪", "01"}
	if got := reg.FindAllString(raw, -1); !reflect.DeepEqual(got, want) || cap(got) != 10 {
		t.Fatalf("reference runs: %q cap=%d", got, cap(got))
	}
	if got := reg.FindAllString(raw, 2); !reflect.DeepEqual(got, want[:2]) || cap(got) != 10 {
		t.Fatalf("reference bounded runs: %q cap=%d", got, cap(got))
	}
	if reg.FindAllString(raw, 0) != nil || reg.FindAllString("", -1) != nil {
		t.Fatal("no-match reference should preserve nil")
	}
}
