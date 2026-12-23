package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestRetainedEnvironmentOptionHasOnlyItsExactDelayedSlot(t *testing.T) {
	const source = `package local
type owner struct{ source, other func() []string }
type option func(*owner)
func WithEnvironLoader(f func() []string) option {
	return func(c *owner) { c.source = f }
}
func sample(c *owner) []string {
	if c.source == nil { return nil }
	return c.source()
}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "env-options.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const path = "example.invalid/retained-env-selector"
	pkg, err := new(types.Config).Check(path, fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}}
	reg := pkg.Scope().Lookup("owner").Type().Underlying().(*types.Struct)
	opt := pkg.Scope().Lookup("option").Type().(*types.Named)
	fn := pkg.Scope().Lookup("WithEnvironLoader").(*types.Func)
	got := c.prepareOrdinaryRetainedEnvOption(p, opt, reg.Field(0), fn)
	if got == nil || len(got.calls) != 1 || len(got.nilTests) != 1 ||
		got.wrapper.captures[0].object != fn.Type().(*types.Signature).Params().At(0) {
		t.Fatal("delayed exact immutable callable and receiver slot were not retained")
	}
	if c.prepareOrdinaryRetainedEnvOption(p, opt, reg.Field(1), fn) != nil {
		t.Fatal("identically typed different field must not receive the delayed provider role")
	}
	if len(c.ordinaryRetainedEnvOptions) != 0 {
		t.Fatal("preparation must not publish a header/function ABI")
	}
}
