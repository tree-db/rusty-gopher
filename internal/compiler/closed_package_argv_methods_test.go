package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestCrossPackageArgvConcretePointerMethodsAndIndexValues(t *testing.T) {
	fs := token.NewFileSet()
	stock := importer.ForCompiler(fs, "source", nil)
	check := func(path, filename, src string, from types.Importer) *Package {
		t.Helper()
		f, err := parser.ParseFile(fs, filename, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
			Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		conf := types.Config{Importer: from, Sizes: types.SizesFor("gc", "amd64")}
		tp, err := conf.Check(path, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: tp.Name()}, Type: tp, Info: info, Files: []*ast.File{f}}
	}
	const path = "example.invalid/inspect/internal/receiver"
	dep := check(path, "internal/receiver/run.go", `package receiver
import "os"
type worker struct { bias int }
func Run() int {
	w := &worker{bias: 2}
	n := w.run(os.Args[1:])
	return n + w.measure(os.Args[1:])
}
func (w *worker) run(args []string) int {
	var kept int
	args, kept = filter(args)
	return w.measure(args) + kept + cap(args)
}
func filter(args []string) ([]string, int) {
	rest := make([]string, 0, len(args))
	if len(args) > 0 {
		args[0] = "updated:" + args[0]
		rest = append(rest, args[0:]...)
	}
	return rest, len(rest)
}
func (w *worker) measure(args []string) int {
	if len(args) == 0 { return 0 }
	return w.bias + len(args[0])
}
func plain(args []string) int { return len(args) }
`, stock)
	main := check("example.invalid/inspect/cmd", "cmd/main.go", `package main
import (
	"os"
	"example.invalid/inspect/internal/receiver"
)
func main() { os.Exit(receiver.Run()) }
`, terminalExitTestImporter{dependency: dep.Type, stock: stock})
	c := &Compiler{fs: fs, stockProcessOS: true, pkgs: map[string]*Package{path: dep, main.ImportPath: main}}
	c.terminalExit = c.planCrossPackageTerminalExit()
	plan := c.planCrossPackageArgv()
	if plan == nil || len(plan.args) != 2 || len(plan.imports) != 1 {
		t.Fatal("lost exact pointer receiver forwarding and two reads of the same original argument storage")
	}

	// Keep ordinary parsed, fully typed Go intact. A method selector
	// claimed against another typed callable must not approve this origin.
	var invoked *ast.Ident
	for field, sel := range dep.Info.Selections {
		if sel.Kind() == types.MethodVal && field.Sel.Name == "run" {
			invoked = field.Sel
			break
		}
	}
	if invoked == nil {
		t.Fatal("missing direct pointer receiver call")
	}
	original := dep.Info.Uses[invoked]
	dep.Info.Uses[invoked] = dep.Type.Scope().Lookup("plain")
	if c.planCrossPackageArgv() != nil {
		t.Fatal("unrelated Go function received a method selector's argument")
	}
	dep.Info.Uses[invoked] = original
	if c.planCrossPackageArgv() == nil {
		t.Fatal("restored exact typed method did not recover closed argv proof")
	}

	// Model loss of the fresh allocation certificate without changing or
	// running the source. The caller now cannot observe the argument span's
	// capacity after this unproven rebinding.
	var makeSite *ast.Ident
	for site, object := range dep.Info.Uses {
		if object == types.Universe.Lookup("make") {
			makeSite = site
			break
		}
	}
	if makeSite == nil {
		t.Fatal("missing original fresh slice constructor")
	}
	dep.Info.Uses[makeSite] = types.Universe.Lookup("new")
	if c.planCrossPackageArgv() != nil {
		t.Fatal("unsealed return admitted observation of the original argument capacity")
	}
	dep.Info.Uses[makeSite] = types.Universe.Lookup("make")
	if c.planCrossPackageArgv() == nil {
		t.Fatal("restored fresh return did not recover the original ownership proof")
	}
}
