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
	c.collectOrdinarySliceSprintf()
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

func TestOrdinaryIntSliceSprintfSiblingOrder(t *testing.T) {
	// The dynamic byte index is in bounds for every position. A string read
	// avoids the older mutable-storage sibling guard. Only inspect typed
	// syntax here; neither function is translated or executed.
	const source = `package sample
import "fmt"
func decimal(values []int) string {
	return fmt.Sprintf("%d", values)
}
func pair(values []int, position int) (string, byte) {
	index := position & 1
	return decimal(values), "ab"[index]
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "int-slice-order.go", source, parser.SkipObjectResolution)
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
	unplanned := &Compiler{fs: fs, pkgs: map[string]*Package{pkg.Path(): p}}
	planned := &Compiler{fs: fs, pkgs: unplanned.pkgs}
	planned.collectOrdinarySliceSprintf()
	decimal := file.Decls[1].(*ast.FuncDecl).Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
	if len(planned.intSliceSprintfCalls) != 1 || !planned.intSliceSprintfCalls[decimal] || len(planned.stringSliceSprintfCalls) != 0 {
		t.Fatal("expected exactly the integer formatter plan")
	}

	pair := file.Decls[2].(*ast.FuncDecl)
	siblings := pair.Body.List[1].(*ast.ReturnStmt).Results
	e := Emitter{c: planned, p: p}
	if call := e.goOperandOrder(siblings[0]); !call.call || call.trap != nil {
		t.Fatal("expected one ordinary lexical wrapper call")
	}
	if index := e.goOperandOrder(siblings[1]); index.call || index.trap != siblings[1] {
		t.Fatal("expected the conservative dynamic-index order classification")
	}
	probe := func(e Emitter) (failure any) {
		defer func() { failure = recover() }()
		e.checkMapOrder(pair.Body)
		return nil
	}
	if got := probe(Emitter{c: unplanned, p: p}); got != nil {
		t.Fatalf("unexpected unrelated sibling-order guard: %v", got)
	}
	got, ok := probe(e).(Reject)
	pos := fs.Position(siblings[1].Pos())
	if !ok || got.Code != "unsupported" ||
		got.Detail != intSliceSprintfFeature+" graph mixes calls with potentially trapping operands" ||
		got.Line != pos.Line || got.Column != pos.Column {
		t.Fatalf("expected the integer formatter guard at the index, got %#v", got)
	}
}
