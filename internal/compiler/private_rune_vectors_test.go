package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestOwnedRuneVectorFailClosed(t *testing.T) {
	const source = `package proof
	var Global []rune
	var I int
	func index(i int) int { return i }
	func consume(v []rune) int {return len(v)}
	func leaf(s string,i int) rune {r:=[]rune(s);return r[i]}
	func sub(s string,i int) rune {r:=[]rune(s);return (r)[(i-1)]}
	func exch(s,t string,i int) rune {a:=[]rune(s);b:=[]rune(t);if len(a)>len(b){a,b=b,a};return a[i]+b[i-1]}
	func copyHeader(s string,i int) rune {r:=[]rune(s);q:=r;return r[i]+q[i]}
	func duplicate(s,t string,i int) rune {a:=[]rune(s);b:=[]rune(t);a,b=b,b;return a[i]+b[i]}
	func assign(s,t string,i int) rune {a:=[]rune(s);b:=[]rune(t);a=b;return a[i]+b[i]}
	func withArg(s string,b []rune,i int) rune {a:=[]rune(s);a,b=b,a;return a[i]+b[i]}
	func withGlobal(s string,i int) rune {a:=[]rune(s);a,Global=Global,a;return a[i]}
	func three(s,t,u string,i int) rune {a:=[]rune(s);b:=[]rune(t);c:=[]rune(u);a,b,c=b,c,a;return a[i]+b[i]+c[i]}
	func capacity(s string,i int) int {r:=[]rune(s);return cap(r)+int(r[i])}
	func nilObs(s string,i int) bool {r:=[]rune(s);return r==nil||r[i]==0}
	func view(s string,i int) rune {r:=[]rune(s);q:=r[1:];return r[i]+q[i]}
	func write(s string,i int) rune {r:=[]rune(s);r[i]='t';return r[i]}
	func address(s string,i int) *rune {r:=[]rune(s);return &((r[i]))}
	func returns(s string,i int) ([]rune,rune) {r:=[]rune(s);return r,r[i]}
	func escapes(s string,i int) int {r:=[]rune(s);return consume(r)+int(r[i])}
	func effect(s string,i int) rune {r:=[]rune(s);return r[index(i)]}
	func globalIndex(s string) rune {r:=[]rune(s);return r[I]}
	func dynamic(s string,i,j int) rune {r:=[]rune(s);return r[i-j]}
	func capture(s string,i int) rune {r:=[]rune(s);f:=func()rune{return r[i]};return f()}
	func deferred(s string,i int) rune {r:=[]rune(s);defer index(i);return r[i]}
	func goroutine(s string,i int) rune {r:=[]rune(s);go index(i);return r[i]}
	func gotoCase(s string,i int) rune {r:=[]rune(s);goto done;done:return r[i]}
	func nested(s string,i int) rune {if i>=0 {r:=[]rune(s);return r[i]};return 0}
	func rangeAll(s string,i int) rune {r:=[]rune(s);for _,b:=range r{if b==0{return 0}};return r[i]}
	func writesMulti(s string,i int) rune {r:=[]rune(s);var b rune; r[i],b=3,4;return b+r[i]}
	func conversion(s string,i int) int {r:=[]rune(s);return len(string(r))+int(r[i])}
	func suppressed(s,t string,i int) rune {a:=[]rune(s);b:=[]rune(t);c:=b;a,b=b,a;return a[i]+b[i]+c[i]}
	func lengthOnly(s string) int {r:=[]rune(s);return len(r)}
	`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "rune.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Types: map[ast.Expr]types.TypeAndValue{}}
	var cfg types.Config
	p, err := cfg.Check("check", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	pkg := &Package{Type: p, Info: info}
	want := map[string][4]int{"leaf": {1, 0, 1, 0}, "sub": {1, 0, 1, 0}, "exch": {2, 2, 2, 1}}
	for _, n := range f.Decls {
		if fd, ok := n.(*ast.FuncDecl); ok {
			c := &Compiler{}
			c.collectLocalRuneBody(pkg, fd.Body)
			e := Emitter{p: pkg, c: c}
			r := e.planPrivateRuneVectors(fd)
			var got [4]int
			if r != nil {
				got = [4]int{len(r.seeds), len(r.lengths), len(r.reads), len(r.swaps)}
			}
			if got != want[fd.Name.Name] {
				t.Errorf("%s: seeds/lengths/reads/swaps = %v, wanted %v", fd.Name.Name, got, want[fd.Name.Name])
			}
		}
	}
}
