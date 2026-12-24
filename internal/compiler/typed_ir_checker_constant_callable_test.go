package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestTypedIRCheckerConstantDoesNotRootOrCaptureUnevaluatedCallables(t *testing.T) {
	p:=typedIRInstanceTestPackageVersion(t,`package main
func dormant[T any](x T)T{return x}
func effect(p *int)[4]int{(*p)++;return [4]int{}}
func seq(yield func(int)bool){yield(2)}
func main(){
 latent:=9
 live:=4
 calls:=0
 f:=func()int{
  return live+len([2]func(int)int{dormant[int],func(x int)int{return x+latent}})
 }
 total:=0
 for x:=range seq{
  total+=x+cap(&[3]func(int)int{dormant[int],func(x int)int{return x+latent}})
 }
 size:=len(effect(&calls))
 println(f(),total,size,calls)
}
`,"go1.23")
	main:=typedIRNamedFunction(t,p,"main")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:main}})
	if err!=nil{t.Fatal(err)}
	inst:=typedIRInstanceByArgs(t,q,main)
	constant,dynamic:=0,0
	var latent,live,total *types.Var
	for n:=range ast.Preorder(inst.Decl.Body) {
		switch x:=n.(type) {
		case *ast.CallExpr:
			id,_:=ast.Unparen(x.Fun).(*ast.Ident)
			if id==nil{continue}
			b:=p.Info.Uses[id]
			if b!=types.Universe.Lookup("len")&&b!=types.Universe.Lookup("cap"){continue}
			if p.Info.Types[x].Value!=nil{constant++}else{dynamic++}
		case *ast.Ident:
			v,_:=p.Info.Defs[x].(*types.Var)
			if v==nil{continue}
			switch v.Name(){
			case "latent":latent=v
			case "live":live=v
			case "total":total=v
			}
		}
	}
	if constant!=2||dynamic!=1||latent==nil||live==nil||total==nil{
		t.Fatalf("fixture checker metadata: constant=%d dynamic=%d",constant,dynamic)
	}
	if len(q.byOrigin[typedIRNamedFunction(t,p,"dormant")])!=0||
		len(q.byOrigin[typedIRNamedFunction(t,p,"effect")])!=1||
		len(q.byOrigin[typedIRNamedFunction(t,p,"seq")])!=1{
		t.Fatal("constant operands retained a phantom instance or pruned an actually evaluated call")
	}
	if q.CapturedCell(inst.ID,latent)||!q.CapturedCell(inst.ID,live)||!q.CapturedCell(inst.ID,total){
		t.Fatal("constant operand marked a phantom capture or lost a live cell")
	}
	closures:=q.Closures()
	if len(closures)!=2{t.Fatalf("unevaluated function literal created a callable: %d",len(closures))}
	var sawLiteral,sawRange bool
	for _,c:=range closures{
		if c.Instance!=inst.ID||len(c.Captures)!=1{t.Fatal("different actual lexical closure capture geometry")}
		if c.Literal!=nil&&c.Range==nil&&c.Captures[0].Var==live{sawLiteral=true}
		if c.Range!=nil&&c.Literal==nil&&c.Captures[0].Var==total{sawRange=true}
	}
	if !sawLiteral||!sawRange{t.Fatal("ordinary or range callback lost actual capture owner")}
}
