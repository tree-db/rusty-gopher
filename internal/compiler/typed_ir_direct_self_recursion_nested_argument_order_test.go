package compiler

import(
 "strings"
 "testing"
)

// The same exact ordinary continuation proof must retain lexical order
// over helper calls nested across recursive sibling argument trees. The
// previous root-only chronology admits an inversion with unchanged roots.
func TestTypedIRDirectSelfRecursionNestedArgumentOrderActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
var trace int
func mark(v int) int {trace=trace*10+v;return v}
func f(n,a,b int)int{
 if n==0{return a+b}
 return f(n-1,mark(1),mark(2)+1)
}
func nested(n,a,b int)int{
 if n==0{return a+b}
 return nested(n-1,mark(mark(3)),mark(4)+mark(5))
}
func main(){
 println(f(2,0,0),trace)
 trace=0
 println(nested(1,0,0),trace)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked nested recursive source",e)}
 f:=readableStraightActualFunction(t,p,"f")
 nested:=readableStraightActualFunction(t,p,"nested")
 mark:=readableStraightActualFunction(t,p,"mark")
 plan:=prepareTypedIRSelfRecursion(p,q.familyBindings,f)
 if plan==nil||plan.post||len(plan.inputs)!=3||prepareTypedIRSelfRecursion(p,q.familyBindings,nested)==nil{t.Fatal("actual source nested call proof")}
 block:=&f.Blocks[plan.block]
 rows:=append([]IRInstr(nil),block.Instrs...)
 locate:=func(ops []IRInstr,id IRValueID)(int,IRInstr){
  found:=-1;var op IRInstr
  for j,x:=range ops{for _,v:=range x.Results{if v==id{if found!=-1{t.Fatal("different unique actual producer")};found=j;op=x}}}
  if found<0{t.Fatal("missing actual producer",id)}
  return found,op
 }
 firstAt,first:=locate(rows,plan.inputs[1])
 rootAt,root:=locate(rows,plan.inputs[2])
 if first.Op!=IRCall||first.Symbol!=mark.Symbol||root.Op!=IRBinary||len(root.Inputs)!=2||len(first.Inputs)!=1{t.Fatal("different actual recursive sibling roots")}
 secondAt,second:=locate(rows,root.Inputs[0])
 if second.Op!=IRCall||second.Symbol!=mark.Symbol||len(second.Inputs)!=1{t.Fatal("different actual later nested mark")}
 argAt,arg:=locate(rows,second.Inputs[0])
 if arg.Op!=IRConst||firstAt>=argAt||argAt+1!=secondAt||secondAt>=rootAt||rootAt>=plan.index{t.Fatal("different actual two-row nested mark geometry")}
 // Move the actual later sibling nested call and its independent
 // sampled constant before the first sibling call, leaving root SSA
 // identities, parent binary, and the self-call inputs untouched.
 changed:=append([]IRInstr(nil),rows[:firstAt]...)
 changed=append(changed,rows[argAt:secondAt+1]...)
 changed=append(changed,rows[firstAt:argAt]...)
 changed=append(changed,rows[secondAt+1:]...)
 block.Instrs=changed
 if e=verifyTypedIR(p);e!=nil{t.Fatal("copied nested-call inversion ordinary verifier",e)}
 prev:=-1
 for _,v:=range plan.inputs{at,_:=locate(changed,v);if at<=prev||at>=plan.index{t.Fatal("copied example no longer preserves old root ordering")};prev=at}
 newFirst,_:=locate(changed,first.Results[0]);newSecond,_:=locate(changed,second.Results[0])
 if newSecond>=newFirst||block.Instrs[plan.index].Symbol!=f.Symbol||len(block.Instrs)!=len(rows){t.Fatal("copied example did not invert only nested effect chronology")}
 if prepareTypedIRSelfRecursion(p,q.familyBindings,f)!=nil{t.Fatal("copied nested helper order retained recursive continuation authority")}
 block.Instrs=rows
 if verifyTypedIR(p)!=nil||prepareTypedIRSelfRecursion(p,q.familyBindings,f)==nil{t.Fatal("restored actual checked nested calls")}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual original nested-call emission",e)}
 for _,fn:=range []*IRFunction{f,nested}{
  text:=readableStraightFunctionText(t,p,fn)
  if !strings.Contains(text,"enum GoRecursiveStep")||!strings.Contains(text,"GoRecursiveStep::Next(")||!strings.Contains(text,"GoRecursiveStep::Done("){t.Fatal("actual ordinary nested-call continuation missing")}
 }
 const module="example.test/nested_argument_call_order"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":source},
  aliases:map[string]string{module:"nested_argument_call_order"},packages:map[string]string{"main.go":module},expectedStderr:"4 1212\n12 3345\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    text:=string(readFile(dir,"src/go/main.rs"))
    if strings.Count(text,"enum GoRecursiveStep")!=2||strings.Count(text,"fn go_recursive_step(")!=2||strings.Count(text,"GoRecursiveStep::Next(")<2||strings.Contains(text,"stack_size("){t.Fatal("actual fresh nested-call layout missing continuation",dir)}
   }
  },
 })
}
