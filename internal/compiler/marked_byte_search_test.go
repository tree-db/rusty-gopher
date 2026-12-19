package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestMarkedByteSearchShape(t *testing.T) {
	const prefix = "package p; func effect() int {return 0}; func probe(a,b string, i,lo,hi int) int {marks:=make([]bool,len(b)); answer:=-1;"
	examples := []struct {
		loop string
		want bool
	}{
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;break}}", true},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{marks[j]=true;answer=j;break}}", true},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{j++;break}}", false},
		{"for lo:=lo; lo<=hi; lo++ {if marks[lo]{continue}; if a[i]==b[lo]{answer=lo;break}}", false},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=effect();break}}", false},
		{"for j:=lo; j<=hi+effect(); j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;break}}", false},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i+effect()]==b[j]{answer=j;break}}", false},
		{"for j:=lo; j<hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;break}}", false},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]!=b[j]{answer=j;break}}", false},
		{"for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;continue}}", false},
		{"loop: for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;break loop}}", false},
		{"shared:=marks; shared[0]=true; for j:=lo; j<=hi; j++ {if marks[j]{continue}; if a[i]==b[j]{answer=j;break}}", false},
	}
	for _, x := range examples {
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "p.go", prefix+x.loop+";return answer}", 0)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
		cfg := types.Config{}
		pkg, err := cfg.Check("fixture.test/p", fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		fn := file.Decls[1].(*ast.FuncDecl)
		e := Emitter{p: &Package{Info: info, Type: pkg, GoPackage: GoPackage{ImportPath: pkg.Path()}}, c: &Compiler{}}
		e.localMarks = e.planLocalBoolMarks(fn)
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if loop, ok := n.(*ast.ForStmt); ok {
				if got := e.planMarkedByteSearch(loop) != nil; got != x.want {
					t.Errorf("%v: got %v, want %v", x.loop, got, x.want)
				}
			}
			return true
		})
	}
}
