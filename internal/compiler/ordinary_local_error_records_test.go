package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryLocalErrorRecordsKeepTypedConstructorsAndActualMethods(t *testing.T) {
	const src = `package p
type message struct { name string; data any }
type wrapper struct { name string; data any; cause error }
func preview(x any) string { return "" }
func (e *message) Error() string { return e.name + ": " + preview(e.data) }
func (e *wrapper) Error() string { return e.name + ": " + preview(e.data) + ": " + e.cause.Error() }
func report(v any, bad error) (any,error) {
	return &message{"m",v}, &wrapper{"w",v,bad}
}
`
	prepare := func(source string, renderOK bool) *ordinaryLocalErrorRecords {
		t.Helper()
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "value.go", source, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
			Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		pkg, err := (&types.Config{}).Check("example.invalid/p", fset, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
		ds := []*ast.FuncDecl{file.Decls[3].(*ast.FuncDecl), file.Decls[4].(*ast.FuncDecl)}
		return prepareOrdinaryLocalErrorRecords(p, ds,
			func(p *Package, _ *ast.FuncDecl, call *ast.CallExpr) bool {
				id, _ := call.Fun.(*ast.Ident)
				return renderOK && id != nil && p.Info.Uses[id] == pkg.Scope().Lookup("preview")
			},
			func(p *Package, s *ordinaryLocalErrorSite) bool {
				return s.owner.layout.NumFields() != 3 || goError(p.Info.TypeOf(s.value.Elts[2]))
			})
	}
	q := prepare(src, true)
	if q == nil || len(q.sites) != 2 || len(q.records) != 2 {
		t.Fatalf("expected two exact error tags and actual constructor nodes: %#v", q)
	}
	for addr, site := range q.sites {
		if !q.ownsReturn(q.pkg, site.ret, addr, site.owner.method, site.owner.named) ||
			q.ownsReturn(q.pkg, new(ast.ReturnStmt), addr, site.owner.method, site.owner.named) {
			t.Fatal("a source receipt did not bind its identical return, pointer, method and type")
		}
	}
	for _, s := range []string{
		src + "\nvar outside *message\n",
		src + "\nfunc (e *message) Unwrap() error {return nil}\n",
		strings.Replace(src, "&wrapper{\"w\",v,bad}", "&wrapper{\"w\",v,nil}", 1),
	} {
		if prepare(s, true) != nil {
			t.Fatal("an exposed record type, custom hook or unproved cause was accepted")
		}
	}
	if prepare(src, false) != nil {
		t.Fatal("type identity must not stand in for the actual renderer proof")
	}
}
