package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestSlicesRepeatFreshBindingSite(t *testing.T) {
	const input = `package proof
import seq "slices"

func identity(s []int) []int { return s }
func direct(s []int) []int { out := seq.Repeat(s, 2); return out }
func enclosing(s []int) []int { out := identity(seq.Repeat(s, 2)); return out }
func unbound(s []int) []int { return seq.Repeat(s, 2) }
type nominal []int
func named(s nominal) nominal { out := seq.Repeat(s, 2); return out }
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "repeat_control.go", input, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Instances: map[*ast.Ident]types.Instance{},
	}
	cfg := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := cfg.Check("example.invalid/slices-repeat-admission", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{}
	var controls int
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			id := standardExactSlices(p, call)
			if id == nil || id.Name != "Repeat" {
				return true
			}
			controls++
			if got, want := c.slicesRepeatLocalSite(p, call), fn.Name.Name == "direct"; got != want {
				t.Errorf("%s: Repeat scope=%v, want %v", fn.Name.Name, got, want)
			}
			return true
		})
	}
	if controls != 4 {
		t.Fatalf("expected four actual typed stock calls, saw %d", controls)
	}
}
