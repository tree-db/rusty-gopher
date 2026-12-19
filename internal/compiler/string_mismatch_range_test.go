package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestStringMismatchRangeProof(t *testing.T) {
	const source = `package p
type Named string
var global int
func Count(a,b string,n int) int { for i:=range a {if a[i]!=b[i]{n=n+1}};return n }
func Increment(a,b string,n int) int { for i:=range a {if a[i]!=b[i]{n++}};return n }
func AddAssign(a,b string,n int) int { for i:=range a {if a[i]!=b[i]{n+=1}};return n }
func NamedSource(a,b Named,n int) int {for i:=range a {if a[i]!=b[i]{n++}};return n}
func Equal(a,b string,n int) int {for i:=range a {if a[i]==b[i]{n++}};return n}
func DifferentIndex(a,b string,n int) int {for i:=range a {if a[i]!=b[i+0]{n++}};return n}
func BoundRune(a,b string,n int) int {for i,r:=range a {if a[i]!=b[i]{n++};_=r};return n}
func HostView(a,b string,n int) int {for i:=range a[:] {if a[i]!=b[i]{n++}};return n}
func OperandAlias(a,b string,n int) int {c:=b;for i:=range a {if a[i]!=c[i]{n++}};return n}
func AddressCounter(a,b string,n int) int {p:=&n;for i:=range a {if a[i]!=b[i]{n++}};return *p}
func ChangedHeader(a,b string,n int) int {for i:=range a {if a[i]!=b[i]{n++;b=a}};return n}
func ChangedIndex(a,b string,n int) int {for i:=range a {i++;if a[i]!=b[i]{n++}};return n}
func GlobalCounter(a,b string) {for i:=range a {if a[i]!=b[i]{global++}}}
func MoreThanOne(a,b string,n int) int {for i:=range a {if a[i]!=b[i]{n+=2}};return n}
func CompareOther(a,b string,n int) int {for i:=range a {if b[i]!=a[i]{n++}};return n}
func SameOperand(a,b string,n int) int {for i:=range a {if a[i]!=a[i]{n++}};return n}
func AssignedIndex(a,b string,n int) int {var i int;for i=range a {if a[i]!=b[i]{n++}};return n}
func RangeIndexCounter(a,b string) {for i:=range a {if a[i]!=b[i]{i++}}}
func RangeIndexShadowsOuter(a,b string,seed int) int {i:=seed;{for i:=range a {if a[i]!=b[i]{i++}}};return i}
func CounterShadowsOuter(a,b string,seed int) (int,int) {n:=seed;var after int;{n:=seed+10;for i:=range a {if a[i]!=b[i]{n++}};after=n};return n,after}
func Else(a,b string,n int) int {for i:=range a {if a[i]!=b[i]{n++} else {n--}};return n}
func Capture(a,b string,n int) int {f:=func()int{return n};for i:=range a {if a[i]!=b[i]{n++}};return f()}
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "mismatch.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Uses:  map[*ast.Ident]types.Object{},
		Defs:  map[*ast.Ident]types.Object{},
	}
	conf := types.Config{}
	pkg, err := conf.Check("proof.example/mismatch", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Info: info, Type: pkg}
	wants := map[string]bool{"Count": true, "Increment": true, "AddAssign": true, "CounterShadowsOuter": true}
	e := Emitter{p: p, c: &Compiler{}}
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		sig := info.Defs[fn.Name].Type().(*types.Signature)
		got := e.planStringMismatchRanges(fn, sig)
		if (len(got) == 1) != wants[fn.Name.Name] {
			t.Errorf("%s: got %d admitted loops, want admission %v", fn.Name, len(got), wants[fn.Name.Name])
		}
	}
	fn := f.Decls[2].(*ast.FuncDecl)
	sig := info.Defs[fn.Name].Type().(*types.Signature)
	e.test = true
	if e.planStringMismatchRanges(fn, sig) != nil {
		t.Fatal("test-only lowering enabled")
	}
	e.test, e.genericName = false, "explicit-instantiation"
	if e.planStringMismatchRanges(fn, sig) != nil {
		t.Fatal("generic emitter lowering enabled")
	}
}
