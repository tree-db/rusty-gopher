package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestByteCapacityReadOnlyFormal(t *testing.T) {
	const src = `package proof
func leaf(p []byte) int { q:=string(p[0:]); return len(q) }
func chain(p []byte) int { if len(p)==0 {return 0}; return leaf(p[1:]) }
func preCap(p []byte) int { return cap(p) }
func writes(p []byte) int { p[0]=0; return len(p) }
func high(p []byte) int { return leaf(p[:cap(p)]) }
func cycle(p []byte) int { if len(p)==0 {return 0}; return cycle(p[1:]) }
func leaks(p []byte) int { saved:=p; return cap(saved) }
func returns(p []byte) []byte { return p }
func Good(s string) int { return chain([]byte(s)) }
func Cap(s string) int { return preCap([]byte(s)) }
func Mutation(s string) int { return writes([]byte(s)) }
func High(s string) int { return high([]byte(s)) }
func Cycle(s string) int { return cycle([]byte(s)) }
func Alias(s string) int { return leaks([]byte(s)) }
func Returns(s string) []byte { return returns([]byte(s)) }
`
	fs:=token.NewFileSet()
	file,err:=parser.ParseFile(fs,"control.go",src,0); if err!=nil {t.Fatal(err)}
	info:=&types.Info{
		Types:map[ast.Expr]types.TypeAndValue{},
		Uses:map[*ast.Ident]types.Object{},
		Defs:map[*ast.Ident]types.Object{},
		Selections:map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg,err:=(&types.Config{}).Check("proof",fs,[]*ast.File{file},info)
	if err!=nil {t.Fatal(err)}
	p:=&Package{Type:pkg,Info:info,Files:[]*ast.File{file}}
	c:=&Compiler{pkgs:map[string]*Package{"proof":p}}
	cases:=0
	for _, raw:=range file.Decls {
		fn:=raw.(*ast.FuncDecl)
		if !ast.IsExported(fn.Name.Name) {continue}
		x:=fn.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.CallExpr)
		conv:=x.Args[0].(*ast.CallExpr)
		if got,want:=c.byteCapacityReadOnlyConversion(p,conv,[]ast.Node{x}),fn.Name.Name=="Good"; got!=want {
			t.Errorf("%s: readonly conversion proof %v, want %v",fn.Name.Name,got,want)
		}
		cases++
	}
	if cases!=7 {t.Fatalf("checked %d cases; want 7",cases)}
}
