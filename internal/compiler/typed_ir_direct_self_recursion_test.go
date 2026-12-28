package compiler

import (
 "go/token"
 "strings"
 "testing"
)

func TestTypedIRDirectSelfRecursionOrdinaryContinuationActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
type Cell *Cell
var ticks int
func mark(v int) int { ticks=ticks*10+v; return v }
func sampled(n,a,b int) int {
 if n==0 {return a+b}
 return sampled(n-1,mark(1),mark(2))
}
func tail(n,a int) int {
 if n==0 {return a}
 return tail(n-1,a+1)
}
func plus(n int) int {
 if n==0 {return 0}
 return plus(n-1)+3
}
func link(p *Cell) *Cell { x:=new(Cell); *x=p; return x }
func prev(p *Cell) *Cell {return *p}
func seek(p *Cell,n int) *Cell {
 if n==0 {return p}
 return seek(prev(p),n-1)
}
func count(p *Cell) int {
 if p==nil {return 0}
 return count(prev(p))+1
}
func main(){
 println(sampled(2,0,0),ticks)
 println(tail(120000,0),plus(120000))
 var p *Cell
 for i:=0;i<120000;i++{p=link(p)}
 println(count(p),seek(p,120000)==nil)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil||q.familyBindings==nil{t.Fatal("actual checked recursive source",err)}
 for _,row:=range []struct{name string;post bool}{{"sampled",false},{"tail",false},{"plus",true},{"seek",false},{"count",true}}{
  f:=readableStraightActualFunction(t,p,row.name)
  plan:=prepareTypedIRSelfRecursion(p,q.familyBindings,f)
  if plan==nil||plan.post!=row.post{
   for _,block:=range f.Blocks[1:]{for index,op:=range block.Instrs{if op.Symbol==f.Symbol&&op.Op==IRCall{
    start:=index-8;if start<0{start=0};t.Logf("actual direct self block=%d index=%d sampled preceding rows=%+v term=%+v",block.ID,index,block.Instrs[start:],block.Term)
   }}}
   t.Fatalf("different actual checked direct self-return receipt %s",row.name)
  }
  b:=&f.Blocks[plan.block]
  i:=&b.Instrs[plan.index]
  if row.name=="sampled"{
   original:=append([]IRValueID(nil),i.Inputs...)
   i.Inputs=append([]IRValueID(nil),original...)
   i.Inputs[1],i.Inputs[2]=i.Inputs[2],i.Inputs[1]
   if e:=verifyTypedIR(p);e!=nil{t.Fatal("copied argument order ordinary verifier",e)}
   if prepareTypedIRSelfRecursion(p,q.familyBindings,f)!=nil{t.Fatal("copied same-typed argument order retained self-recursive receipt")}
   i.Inputs=original
  }
  if row.post{
   a:=&b.Instrs[plan.index+2];old:=a.Token;a.Token=token.SUB
   if e:=verifyTypedIR(p);e!=nil{t.Fatal("copied scalar operator ordinary verifier",e)}
   if prepareTypedIRSelfRecursion(p,q.familyBindings,f)!=nil{t.Fatal("copied post-call subtraction retained addition receipt")}
   a.Token=old
  }
  if verifyTypedIR(p)!=nil||prepareTypedIRSelfRecursion(p,q.familyBindings,f)==nil{t.Fatal("restored actual recursive receipt")}
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked recursive source emission",err)}
 for _,name:=range []string{"sampled","tail","plus","seek","count"}{
  text:=readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,name))
  if !strings.Contains(text,"enum GoRecursiveStep")||!strings.Contains(text,"fn go_recursive_step(")||
      !strings.Contains(text,"GoRecursiveStep::Next(")||!strings.Contains(text,"GoRecursiveStep::Done(")||
      strings.Contains(text,"stack_size(")||strings.Contains(text,"unsafe {"){t.Fatalf("different ordinary continuation emission %s",name)}
  if (name=="plus"||name=="count")!=strings.Contains(text,"go_recursive_pending.pop()"){t.Fatalf("different actual post-call continuation ownership %s",name)}
 }
 // Only after actual ordinary source and physical markers, one fresh
 // native command and Go-free default Rust debug/release compare.
 typedIRNumericProductionParityExactStreams(t,"example.test/direct-self-recursion-continuation",source,"","3 1212\n120000 360000\n120000 true\n")

 // Legal but not within the deliberately bounded stack receipt.
 for _,row:=range []struct{name,source string}{
  {"named-context-conversion",`package main
 type Cell *Cell
 func f(p *Cell,n int) *Cell {if n==0{return p};return f(*p,n-1)}
 func main(){println(f(nil,0)==nil)}
 `},
  {"post-effect",`package main
func mark(n int) int {println(n);return n}
func f(n int) int {if n==0{return 0};return f(n-1)+mark(n)}
func main(){println(f(2))}
`},
  {"reenter-helper",`package main
func bounce(n int) int {return f(n)}
func f(n int) int {if n<0{return bounce(0)};if n==0{return 0};return f(n-1)}
func main(){println(f(2))}
`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent ordinary checked source",e)}
  if prepareTypedIRSelfRecursion(p,q.familyBindings,readableStraightActualFunction(t,p,"f"))!=nil{t.Fatal("unsupported recursive source acquired step receipt")}
 })}
}
