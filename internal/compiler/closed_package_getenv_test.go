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

func TestCrossPackageArgvScopedGetenvIsAnExactCall(t *testing.T) {
	fs := token.NewFileSet()
	stock := importer.ForCompiler(fs, "source", nil)
	check := func(path, file, literal string, from types.Importer) *Package {
		t.Helper()
		a, err := parser.ParseFile(fs, file, literal, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}}
		var cfg = types.Config{Importer: from, Sizes: types.SizesFor("gc", "amd64")}
		pkg, err := cfg.Check(path, fs, []*ast.File{a}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{a}}
	}
	const depPath = "example.invalid/option/internal/worker"
	dep := check(depPath, "internal/worker/worker.go", `package worker
import "os"
func Run() int {
	n := len(os.Args[1:])
	var term any = os.Getenv("TERM")
	dumb := false
	switch value := term.(type) {
	case string:
		dumb = value == "dumb"
	}
	if dumb || os.Getenv("NO_COLOR") != "" {
		return n + 1
	}
	return n
}
`, stock)
	entry := check("example.invalid/option/cmd/option", "cmd/option/main.go", `package main
import (
	"os"
	"example.invalid/option/internal/worker"
)
func main() { os.Exit(worker.Run()) }
`, terminalExitTestImporter{dependency: dep.Type, stock: stock})
	c := &Compiler{fs: fs, stockProcessOS: true, pkgs: map[string]*Package{entry.ImportPath: entry, depPath: dep}}
	c.terminalExit = c.planCrossPackageTerminalExit()
	q := c.planCrossPackageArgv()
	if q == nil || len(q.args) != 1 || len(q.getenv) != 2 || len(q.imports) != 1 || !q.imports[dep.Files[0].Imports[0]] {
		t.Fatalf("the loader lost a typed closed environment or argv site: %#v", q)
	}
	c.processInput = q
	c.collectOrdinaryAnyPackages()
	e := Emitter{c: c, p: dep}
	var changed *ast.Ident
	for call := range q.getenv {
		raw := e.eval(call, types.Typ[types.String])
		if !strings.HasPrefix(raw, "crate::go_process_input::getenv(") {
			t.Fatal("did not emit a real runtime environment lookup")
		}
		s := call.Fun.(*ast.SelectorExpr)
		if call.Args[0].(*ast.BasicLit).Value == "\"TERM\"" {
			changed = s.Sel
			want := types.Universe.Lookup("any").Type()
			if got := e.eval(call, want); got != ordinaryAnyRustType+"::Str("+raw+")" {
				t.Fatalf("ordinary any lost its dynamic string: %s", got)
			}
			c.recursiveScalarAny = true
			got := e.eval(call, want)
			c.recursiveScalarAny = false
			if got != recursiveScalarAnyRustType+"::Str("+raw+")" {
				t.Fatalf("recursive any lost its dynamic string: %s", got)
			}
		}
	}
	if changed == nil || !strings.Contains(q.runtime(), "::var_os(") ||
		(&processInputPlan{}).runtime() != processInputRuntime {
		t.Fatal("runtime selection, independent typed occurrence, or original argv-only bytes changed")
	}
	// In-memory metadata only. An unproven stock selector must not be
	// consumed by the same os import even though the other two sites fit.
	old := dep.Info.Uses[changed]
	dep.Info.Uses[changed] = old.Pkg().Scope().Lookup("LookupEnv")
	defer func() { dep.Info.Uses[changed] = old }()
	if c.planCrossPackageArgv() != nil {
		t.Fatal("unproven environment method consumed an os binding")
	}
}
