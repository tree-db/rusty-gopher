package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestSealProcessOSBindingRequiresAllExactOwners(t *testing.T) {
	fs := token.NewFileSet()
	parse := func(name, src string) *ast.File {
		t.Helper()
		f, err := parser.ParseFile(fs, name, src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	run := parse("run.go", `package probe
import stock "os"
func run() int {
	_, _, _ = stock.Stdin, stock.Stdout, stock.Stderr
	return len(stock.Args) + len(stock.Getenv("MODE"))
}
`)
	exit := parse("exit.go", `package probe
import "os"
func terminate(status int) { os.Exit(status) }
`)
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Uses:       map[*ast.Ident]types.Object{},
		Defs:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil), Sizes: types.SizesFor("gc", "amd64")}
	files := []*ast.File{run, exit}
	const path = "example.invalid/probe"
	tp, err := conf.Check(path, fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: "probe"}, Files: files, Type: tp, Info: info}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, stockProcessOS: true}
	claims := func(f *ast.File) []processOSClaim {
		var found []processOSClaim
		ast.Inspect(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.SelectorExpr); ok {
				found = append(found, processOSClaim{selector: s, role: processOSRole(s.Sel.Name)})
			}
			return true
		})
		return found
	}
	mixed, separate := claims(run), claims(exit)
	if len(mixed) != 5 || len(separate) != 1 {
		t.Fatal("did not inspect the intended original role occurrences")
	}
	runSpec, exitSpec := run.Imports[0], exit.Imports[0]
	a := c.sealProcessOSBinding(p, run, runSpec, mixed)
	b := c.sealProcessOSBinding(p, exit, exitSpec, separate)
	if a == nil || b == nil || a.spec != runSpec || b.spec != exitSpec ||
		a.binding == b.binding || a.binding.Imported() != b.binding.Imported() ||
		len(a.sites) != 5 || len(b.sites) != 1 {
		t.Fatal("did not seal only the typed claims of each physical import")
	}
	for _, cl := range mixed {
		if a.sites[cl.selector] != cl.role {
			t.Fatal("sealed site lost its owner role")
		}
	}

	// The Go source stays valid and is never executed. Vary only the prospective
	// owners' claims to exercise the whole-binding boundary.
	if c.sealProcessOSBinding(p, run, runSpec, mixed[1:]) != nil {
		t.Fatal("a provisional argument or stream owner consumed the whole binding")
	}
	duplicate := append(append([]processOSClaim(nil), mixed...), mixed[0])
	if c.sealProcessOSBinding(p, run, runSpec, duplicate) != nil {
		t.Fatal("the same source use was counted twice")
	}
	wrong := append([]processOSClaim(nil), mixed...)
	wrong[0].role = processOSArgs
	if c.sealProcessOSBinding(p, run, runSpec, wrong) != nil {
		t.Fatal("the expected stock object is not the claimed role")
	}
	wrong[0] = separate[0]
	if c.sealProcessOSBinding(p, run, runSpec, wrong) != nil ||
		c.sealProcessOSBinding(p, run, exitSpec, mixed) != nil {
		t.Fatal("a claim or import spec from a different file leaked into a binding")
	}
	detached := *mixed[0].selector
	wrong[0] = processOSClaim{selector: &detached, role: mixed[0].role}
	if c.sealProcessOSBinding(p, run, runSpec, wrong) != nil {
		t.Fatal("a stock selector outside the physical file was counted")
	}
}
