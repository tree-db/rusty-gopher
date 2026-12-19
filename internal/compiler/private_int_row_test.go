package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

// Inject the preexisting counted-index certificate here to exercise the *second*
// requirement independently. End-to-end tests use the real certificate finder.
func TestPrivateIntRowBoundary(t *testing.T) {
	cases := []struct {
		name, setup, extra string
		want               bool
	}{
		{"scalar", "x:=make([]int,n+1)", "", true},
		{"shadow", "x:=make([]int,n+1)", "{x:=make([]int,4); q:=x[:]; _=q}", true},
		{"cap", "x:=make([]int,n+1)", "_=cap(x)", false},
		{"backing-alias", "x:=make([]int,n+1)", "y:=x; y[j]=9", false},
		{"window", "x:=make([]int,n+1)", "_ = x[:j]", false},
		{"pointer", "x:=make([]int,n+1)", "_= &( (x[j]) )", false},
		{"capture", "x:=make([]int,n+1)", "f:=func(){_=x[j]};f()", false},
		{"defer", "x:=make([]int,n+1)", "defer sink(x)", false},
		{"go", "x:=make([]int,n+1)", "go sink(x)", false},
		{"range", "x:=make([]int,n+1)", "for range x{}", false},
		{"reassign", "x:=make([]int,n+1)", "x=nil", false},
		{"append", "x:=make([]int,n+1)", "x=append(x,j)", false},
		{"copy", "x:=make([]int,n+1)", "copy(x,x)", false},
		{"grow-capacity", "x:=make([]int,n+1,n+3)", "", false},
		{"header-arg", "x:=make([]int,n+1)", "sink(x)", false},
		{"inc", "x:=make([]int,n+1)", "x[j]++", false},
		{"compound", "x:=make([]int,n+1)", "x[j]+=j", false},
		{"mixed-lvalues", "x:=make([]int,n+1)", "x[j],j=j,j", false},
		{"side-effect-index", "x:=make([]int,n+1)", "_=x[side()]", false},
		{"different-offset", "x:=make([]int,n+1)", "_=x[j-2]", false},
		{"rhs-effect", "x:=make([]int,n+1)", "x[j]=side()", false},
		{"without proof", "x:=make([]int,n+1)", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src := "package p; func sink([]int){}; func side()int{return 0}; func f(n,j int)int{" + c.setup + "; " + c.extra + "; x[j]=j; v:=x[j-1];_=len(x); return v+x[j]}"
			fs := token.NewFileSet()
			f, err := parser.ParseFile(fs, "p.go", strings.ReplaceAll(src, "; ;", ";"), 0)
			if err != nil {
				t.Fatal(err)
			}
			infos := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
			co := types.Config{}
			pkg, err := co.Check("p", fs, []*ast.File{f}, infos)
			if err != nil {
				t.Fatal(err)
			}
			fn := f.Decls[2].(*ast.FuncDecl)
			cc := &Compiler{countedIntSliceReads: map[*ast.IndexExpr]bool{}}
			if c.name != "without proof" {
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if ix, ok := n.(*ast.IndexExpr); ok {
						cc.countedIntSliceReads[ix] = true
					}
					return true
				})
			}
			e := Emitter{c: cc, p: &Package{Info: infos, Type: pkg}}
			p := e.planPrivateIntRows(fn)
			if (p != nil) != c.want {
				t.Errorf("admitted=%v want=%v", p != nil, c.want)
			}
		})
	}
}
