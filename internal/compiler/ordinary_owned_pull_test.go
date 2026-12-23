package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOrdinaryOwnedPullAdmitsOnlyActualMethodAndSites(t *testing.T) {
	const source = `package cursor
type Pull interface { Next() (any, bool) }
type counter struct { n int }
func (r *counter) Next() (any, bool) { r.n++; return r.n, true }
type lookalike struct {}
func (*lookalike) Next() (any, bool) { return nil, false }
func start() Pull { return &counter{} }
func pack(v Pull) any { return v }
func take(x any) (any, bool) {
	switch v := x.(type) {
	case Pull:
		return v.Next()
	}
	return nil, false
}
func absent(v Pull) bool { return v == nil }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "cursor.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Implicits: map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	checked, err := (&types.Config{}).Check("example.invalid/cursor", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: checked.Path(), Name: checked.Name()},
		Type: checked, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{p.ImportPath: p}}
	named, _ := checked.Scope().Lookup("Pull").Type().(*types.Named)
	var start, pack ast.Expr
	var next, unrelated *ast.FuncDecl
	var call *ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			switch n.Name.Name {
			case "Next":
				fn := info.Defs[n.Name].(*types.Func)
				if types.Identical(fn.Type().(*types.Signature).Recv().Type(),
					types.NewPointer(checked.Scope().Lookup("counter").Type())) {
					next = n
				} else {
					unrelated = n
				}
			case "start":
				start = n.Body.List[0].(*ast.ReturnStmt).Results[0]
			case "pack":
				pack = n.Body.List[0].(*ast.ReturnStmt).Results[0]
			}
		case *ast.CallExpr:
			call = n
		}
		return true
	})
	if next == nil || unrelated == nil || start == nil || pack == nil || call == nil {
		t.Fatal("incomplete authentic typed control")
	}
	candidates := []ordinaryOwnedPullSite{{p, start, named}, {p, pack, types.Universe.Lookup("any").Type()}}
	g, calls := []*Package{p}, []*ast.CallExpr{call}
	plan := c.prepareOrdinaryOwnedPull(g, named, []ordinaryOwnedPullOwner{{p, next}}, candidates, calls)
	if plan == nil || plan.sites[start].method != info.Defs[next.Name] || plan.sites[pack].method != nil ||
		!plan.calls[call] || len(plan.cases) != 1 || c.ordinaryOwnedPull != nil {
		t.Fatalf("missing exact pull edges, or preparation installed the role: %#v", plan)
	}
	if wrong := c.prepareOrdinaryOwnedPull(g, named, []ordinaryOwnedPullOwner{{p, unrelated}}, candidates, calls); wrong != nil {
		t.Fatal("another checked method with the same name and signature was accepted as the live owner")
	}
	c.commitOrdinaryOwnedPull(plan)
	c.ordinaryAnyPackages = map[*types.Package]bool{p.Type: true}
	c.ordinaryAnyCollectionPackages = map[*types.Package]bool{p.Type: true}
	c.files = map[string][]byte{}
	e := Emitter{c: c, p: p}
	if got := e.ownedPullValue(pack, types.Universe.Lookup("any").Type()); got == "" {
		t.Fatal("checked retained interface-to-any edge must emit the real shared payload")
	}
}
