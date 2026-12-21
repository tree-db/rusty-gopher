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

func TestOrdinaryStringSliceSprintf(t *testing.T) {
	const source = `package sample
import format "fmt"
type Words []string
type Alias = []string
type box struct { words []string }
var global []string
func use(a, b []string, named Words, alias Alias, record box, scalar string) {
	_ = format.Sprintf("left=%s %% right=%s", a, (b))
	_ = format.Sprintf("%s", a)
	_ = format.Sprintf("%s %s", a, scalar)
	_ = format.Sprintf("%2s", a)
	_ = format.Sprintf("%[1]s", a)
	_ = format.Sprintf("%s", global)
	_ = format.Sprintf("%s", named)
	_ = format.Sprintf("%s", alias)
	_ = format.Sprintf("%s", record.words)
	_ = format.Sprintf("%s", []string{"a"})
	_ = format.Sprint("%s", a)
}
func fmtPair(a, b []string) string { return format.Sprintf("%s/%s", a, b) }
func viaPair(a, b []string) string { return fmtPair(a, b) }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "sample.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("sample", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	c.collectOrdinaryStringSliceSprintf()
	if c.concreteIntDeepEqual != nil || len(c.stringSliceSprintfCalls) != 3 {
		t.Fatal("expected three exact formatter sites without any DeepEqual graph")
	}
	fn := file.Decls[len(file.Decls)-3].(*ast.FuncDecl)
	if got := len(fn.Body.List); got != 11 {
		t.Fatalf("got %d typed calls, want 11", got)
	}
	for i, stmt := range fn.Body.List {
		call := stmt.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
		if got, want := c.stringSliceSprintfCalls[call], i < 2; got != want {
			t.Errorf("call %d: admitted=%t, want %t", i+1, got, want)
		}
	}

	e := Emitter{c: c, p: p}
	fallback := c.plannedFrontendFeatureFor(plannedBuiltinFallback, p)
	if !e.needsNativeOrderFence() || fallback == nil || fallback.label != stringSliceSprintfFeature {
		t.Fatal("typed formatter sites did not independently activate both frontend order guards")
	}
	if c.plannedFrontendFeatureFor(plannedByteCapacity, nil) != nil {
		t.Fatal("planning alone must not activate the emission-time capacity guard")
	}
	pair := file.Decls[len(file.Decls)-2].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	forward := file.Decls[len(file.Decls)-1].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	for _, call := range []*ast.CallExpr{pair, forward} {
		if lex, effect := e.orderCallKind(call); !lex || !effect {
			t.Fatal("the stock formatter and an ordinary wrapper must both be checked call operands")
		}
	}
	if got := e.formatBytes(pair, false); strings.Count(got, ".extend_from_slice(item.bytes())") != 2 {
		t.Fatal("the exact typed pair was not emitted as two raw-byte slice conversions")
	}
	capacity := c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
	if capacity == nil || capacity.label != stringSliceSprintfFeature || !c.usesStringSliceSprintf {
		t.Fatal("emitting the formatter did not independently activate the capacity check")
	}
}
