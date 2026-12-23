package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestMixedExampleFatalKeepsExactAliasAndTestRoot(t *testing.T) {
	const source = `package examples

import (
	"errors"
	"fmt"
	logger "log"
	"testing"
)

func TestExisting(t *testing.T) {
	if len(" ordinary ") != 10 {
		t.Fatal("not ordinary")
	}
}

func Example() {
	err := errors.New("ordinary error value")
	if err == nil {
		logger.Fatal(err)
	}
	fmt.Println("ready")
	// Output: ready
}
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "example_test.go", source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.test/mixed-log"
	cfg := &types.Config{Importer: importer.Default()}
	pkg, err := cfg.Check(path, fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	example := pkg.Scope().Lookup("Example").(*types.Func)
	c := &Compiler{
		fs: fset, pkgs: map[string]*Package{path: p}, stockClassicLog: true, unitExamplesSelection: true,
		testExamples: map[*types.Func]testExample{example: {wanted: "ready"}},
	}
	e := Emitter{c: c, p: p, test: true}
	imp := f.Imports[2]
	c.collectExampleFatalCalls()
	if len(c.exampleFatalCalls) != 1 || !e.stdoutExampleImport(f, imp, "log") {
		t.Fatal("mixed example lost its exact same-file fatal statement")
	}
	extra := ast.NewIdent("logger")
	info.Uses[extra] = testImportObject(p, imp)
	if e.stdoutExampleImport(f, imp, "log") {
		t.Fatal("an untouched typed package use must not be hidden by the Example")
	}
	delete(info.Uses, extra)
	c.unitExamplesSelection = false
	if e.stdoutExampleImport(f, imp, "log") {
		t.Fatal("ordinary mode must remain unchanged")
	}
}
