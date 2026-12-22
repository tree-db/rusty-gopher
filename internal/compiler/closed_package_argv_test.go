package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestCrossPackageArgvHasOnlyLengthRangeAndClosedForwarding(t *testing.T) {
	fs := token.NewFileSet()
	stock := importer.ForCompiler(fs, "source", nil)
	const depPath = "example.invalid/inspect/internal/cli"
	parse := func(path, content string) *ast.File {
		t.Helper()
		file, err := parser.ParseFile(fs, path, content, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return file
	}
	check := func(path string, file *ast.File, from types.Importer) *Package {
		t.Helper()
		info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{},
			Selections: map[*ast.SelectorExpr]*types.Selection{}}
		cfg := types.Config{Importer: from, Sizes: types.SizesFor("gc", "amd64")}
		pkg, err := cfg.Check(path, fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	}

	file := parse("internal/cli/run.go", `package cli
import stock "os"
func Run() int { return forward(stock.Args[1:]) }
func forward(words []string) int { return count(words) }
func count(args []string) int {
	n := len(args)
	for _, word := range args {
		n += len(word)
	}
	return n
}
`)
	dependency := check(depPath, file, stock)
	entry := check("example.invalid/inspect/cmd/inspect", parse("cmd/inspect/main.go", `package main
import (
  "os"
  cli "example.invalid/inspect/internal/cli"
)
func main() { os.Exit(cli.Run()) }
`), terminalExitTestImporter{dependency: dependency.Type, stock: stock})
	c := &Compiler{fs: fs, stockProcessOS: true, pkgs: map[string]*Package{depPath: dependency, entry.ImportPath: entry}}
	c.terminalExit = c.planCrossPackageTerminalExit()
	proof := c.planCrossPackageArgv()
	if proof == nil || len(proof.args) != 1 || len(proof.imports) != 1 || !proof.imports[file.Imports[0]] {
		t.Fatalf("did not find the typed closed argv suffix transfer: %+v", proof)
	}

	// Replace only typed metadata on the already valid AST. The stock
	// argument is no longer recognizable as the len-only observation.
	var lengthBuiltin *ast.Ident
	for id, obj := range dependency.Info.Uses {
		if obj == types.Universe.Lookup("len") && id.Pos() < file.Decls[3].(*ast.FuncDecl).Body.List[1].Pos() {
			lengthBuiltin = id
			break
		}
	}
	if lengthBuiltin == nil {
		t.Fatal("missing original header length use")
	}
	dependency.Info.Uses[lengthBuiltin] = types.Universe.Lookup("cap")
	if c.planCrossPackageArgv() != nil {
		t.Fatal("an argv-derived allocation capacity entered the admitted plan")
	}
}
