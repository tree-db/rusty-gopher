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

type terminalExitTestImporter struct {
	dependency *types.Package
	stock      types.Importer
}

func (m terminalExitTestImporter) Import(path string) (*types.Package, error) {
	if path == m.dependency.Path() {
		return m.dependency, nil
	}
	return m.stock.Import(path)
}

func TestCrossPackageTerminalExitKeepsCheckedProducer(t *testing.T) {
	const depPath = "example.invalid/tool/internal/work"
	fs := token.NewFileSet()
	stock := importer.ForCompiler(fs, "source", nil)
	parse := func(path, src string) *ast.File {
		t.Helper()
		f, err := parser.ParseFile(fs, path, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	check := func(path string, file *ast.File, imports types.Importer) *Package {
		t.Helper()
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Implicits: map[ast.Node]types.Object{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}}
		cfg := types.Config{Importer: imports, Sizes: types.SizesFor("gc", "amd64")}
		pkg, err := cfg.Check(path, fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()},
			Type: pkg, Info: info, Files: []*ast.File{file}}
	}
	dep := check(depPath, parse("internal/work/work.go", "package work\nfunc Run() int { return 7 }\n"), stock)
	head := parse("cmd/tool/main.go", `package main
import (
	sys "os"
	cli "example.invalid/tool/internal/work"
)
func main() { sys.Exit(cli.Run()) }
`)
	command := check("example.invalid/tool/cmd/tool", head, terminalExitTestImporter{dependency: dep.Type, stock: stock})
	c := &Compiler{fs: fs, stockProcessOS: true,
		pkgs: map[string]*Package{command.ImportPath: command, dep.ImportPath: dep}}
	plan := c.planCrossPackageTerminalExit()
	if plan == nil {
		t.Fatal("no typed plan for the ordinary cross-package entry")
	}
	wanted := c.layoutPackageMember(depPath, dep.Type.Scope().Lookup("Run"), "Run") + "()"
	if len(plan.imports) != 1 || !plan.imports[head.Imports[0]] || plan.imports[head.Imports[1]] ||
		strings.Count(plan.body, wanted) != 1 || !strings.Contains(plan.body, "process::exit(_go_exit_status as i32)") ||
		strings.Index(plan.body, "process::exit") <= strings.Index(plan.body, wanted) {
		t.Fatalf("terminal plan lost exact import ownership, dynamic result or ordering: %#v", plan)
	}
	// Independently mutate typed compiler metadata; no extra program is emitted or run.
	c.testOnly = map[string]bool{dep.ImportPath: true}
	if c.planCrossPackageTerminalExit() != nil {
		t.Fatal("test-only producer entered an ordinary process")
	}
	c.testOnly = nil
	delete(c.pkgs, depPath)
	c.pkgs["example.invalid/tool/not-work"] = dep
	if c.planCrossPackageTerminalExit() != nil {
		t.Fatal("an unregistered typed package entered the translated graph")
	}
}
