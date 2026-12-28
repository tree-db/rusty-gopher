package compiler

import(
 "fmt"
 "strings"
 "testing"
)

// Every newly admitted nonnil edge is from a fresh, still-private cell
// to an older reachable value. Existing cells can only be cleared to nil.
// The neutral runtime uses the ordinary ownership carrier, not a cycle GC.
func TestTypedIRRecursivePointerAcyclicProofAndDeepParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const valid=`package main
type Link *Link
type Other *Link
type A *B
type B *A
func push(old *Link)*Link{ next:=new(Link); *next=old; return next }
func pop(cell *Link)*Link{return *cell}
func deep(n int)int{
 var head *Link
 for i:=0;i<n;i++{head=push(head)}
 count:=0
 for p:=head;p!=nil;p=pop(p){count++}
 return count
}
func main(){
 var empty *Link
 first:=push(empty)
 second:=push(first)
 var o Other=second
 println(o==second,o!=first,first!=second,pop(second)==first)
 *second=empty
 println(pop(second)==nil,pop(first)==nil,o==second)
 x:=new(A);y:=new(B);*x=y
 println(*x==y,*y==nil)
 *x=nil
 println(*x==nil)
 println(deep(32768))
 println("after deep")
}
`
 p:=readableStraightActualSource(t,valid)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual acyclic ordinary pointer source",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("actual verified acyclic pointer IR",err)}
 // A copied same-type operand in the actual fresh helper can turn its
 // first edge into a self-cycle even though ordinary typed IR remains
 // valid. The fresh allocation proof must detect this second use of the
 // previously private sampled target, then accept the restored original.
 push:=readableStraightActualFunction(t,p,"push")
 plan:=&typedIRRecursivePointerPlan{p,typedIRRecursivePointerMembers(p)}
 relevant:=map[IRTypeID]bool{}
 for _,row:=range p.Types[1:]{if row.Go!=nil&&plan.related(row.Go){relevant[row.ID]=true}}
 if !plan.acyclicStores(push,relevant){t.Fatal("actual fresh helper proof refused before copied control")}
 var base,stored IRValueID;var block IRBlockID
 for _,b:=range push.Blocks[1:]{for _,op:=range b.Instrs{
  if op.Op==IRStore&&len(op.Places)==1&&push.Places[op.Places[0]].Kind==IRPlaceDeref{
   if block!=0||len(op.Inputs)!=1{t.Fatal("different actual helper dereference store")}
   block,base,stored=b.ID,push.Places[op.Places[0]].Base,op.Inputs[0]
  }
 }}
 at:=-1
 if block==0||base==0||stored==0{t.Fatal("missing actual helper fresh store")}
 for j,op:=range push.Blocks[block].Instrs{if op.Op==IRConvert&&len(op.Results)==1&&op.Results[0]==stored{at=j}}
 if at<0{t.Fatal("missing actual named header conversion")}
 old:=push.Blocks[block].Instrs[at]
 if len(old.Inputs)!=1||push.Values[old.Inputs[0]].Type!=push.Values[base].Type||old.Inputs[0]==base{t.Fatal("different actual same-type self-cycle copied control")}
 // The actual sampled dereference base must dominate the conversion.
 copied:=typedIRRecoverCopiedInstruction(old);copied.Inputs[0]=base
 push.Blocks[block].Instrs[at]=copied
 ordinary:=verifyTypedIR(p);accepted:=plan.acyclicStores(push,relevant)
 push.Blocks[block].Instrs[at]=old
 if ordinary!=nil||accepted||verifyTypedIR(p)!=nil||!plan.acyclicStores(push,relevant){t.Fatalf("different actual verifier-valid self-cycle copied control: ordinary=%v admitted=%t",ordinary,accepted)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual acyclic pointer emission",err)}
 raw:=string(p.Compiler.files["src/go_memory_types.rs"])
 for id:=range typedIRRecursivePointerMembers(p){
  if strings.Count(raw,fmt.Sprintf("impl Drop for RecursivePointer_%d {",id))!=1||id==0{t.Fatal("missing iterative generated nominal shell drop")}
 }
 const expected="true true true true\ntrue true true\ntrue true\ntrue\n32768\nafter deep\n"
 typedIRNumericProductionParityExactStreams(t,"example.test/recursive-pointer-acyclic-deep",valid,"",expected)

 for _,row:=range []struct{name,body string}{
  {"self-cycle","p:=new(Link); *p=p; println(p==nil)"},
  {"mutual-cycle","p:=new(Link); q:=new(Link); *p=q; *q=p; println(p==q)"},
  {"escaped-first-cell","p:=new(Link); q:=p; n:=new(Link); *p=n; println(p==q)"},
  {"older-nonnil-store","p:=new(Link); n:=new(Link); *p=n; *p=new(Link); println(p==nil)"},
  {"address-of-local","var p Link; p=&p; println(p==nil)"},
 }{t.Run(row.name,func(t *testing.T){
  source:="package main\ntype Link *Link\nfunc main(){"+row.body+"}\n"
  p:=readableStraightActualSource(t,source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("adjacent legal prepared checked Go IR invalid",e)}
  if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  if err==nil||!strings.Contains(err.Error(),"recursive named pointers require"){t.Fatal("unproved cyclic or escaped pointer stores acquired authority",err)}
 })}
}
