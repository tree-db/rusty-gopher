package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestTypedIRRangeFunctionCallbackOwnsActualLexicalSlots(t *testing.T) {
	p:=typedIRInstanceTestPackageVersion(t,`package main
func seq(yield func(int)bool){for i:=0;i<3;i++{if !yield(i){return}}}
func main(){
 var fs []func()int
 n:=0
 for x:=range seq{
  y:=x+1
  fs=append(fs,func()int{return x+y+n})
  n++
  if x==1 {break}
 }
 println(fs[0](),n)
}
`,"go1.23")
	main:=typedIRNamedFunction(t,p,"main")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:main}})
	if err!=nil{t.Fatal(err)}
	inst:=typedIRInstanceByArgs(t,q,main)
	var loop *ast.RangeStmt
	for n:=range ast.Preorder(inst.Decl.Body){if r,ok:=n.(*ast.RangeStmt);ok{loop=r;break}}
	if loop==nil{t.Fatal("actual function range missing")}
	c:=q.RangeClosure(inst.ID,loop)
	if c==nil||c.Literal!=nil||c.Signature.Params().Len()!=1||
		!types.Identical(c.Signature.Params().At(0).Type(),types.Typ[types.Int])||
		c.Signature.Results().Len()!=1||!types.Identical(c.Signature.Results().At(0).Type(),types.Typ[types.Bool]){
		t.Fatal("synthetic callback does not match actual yield")
	}
	capNames:=map[string]bool{}
	for _,x:=range c.Captures {capNames[x.Var.Name()]=true}
	if len(capNames)!=2||!capNames["fs"]||!capNames["n"]{
		t.Fatalf("callback captured fresh body locals or omitted outer cell: %v",capNames)
	}
	fresh:=map[string]bool{}
	for _,nested:=range q.Closures(){
		if nested.Parent!=c.ID||nested.Literal==nil{continue}
		for _,v:=range nested.Captures{
			frame:=q.captureFrame(inst.ID,v)
			switch v.Var.Name(){
			case "x","y":
				if frame!=loop{t.Fatal("fresh range local owned by outer shared frame")}
				fresh[v.Var.Name()]=true
			case "n":
				if frame!=inst.Decl{t.Fatal("outer mutable cell rebound by range callback")}
				fresh["n"]=true
			}
		}
	}
	if len(fresh)!=3{t.Fatalf("transitive capture frame incomplete: %v",fresh)}
}

func TestTypedIRRangeFunctionRefusesUnimplementedNonlocalReturn(t *testing.T) {
	p:=typedIRInstanceTestPackageVersion(t,`package main
func seq(yield func(int)bool){yield(5)}
func first()int{for x:=range seq{return x};return 0}
func main(){println(first())}
`,"go1.23")
	_,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err==nil{t.Fatal("nonlocal enclosing function return became a yield return")}
}
