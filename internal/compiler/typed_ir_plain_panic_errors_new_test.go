package compiler

import(
    "bytes"
    "go/constant"
    "strings"
    "testing"
)

// An independent generic value producer returns two fresh native
// error objects. The ordinary program observes text and identity before
// an optionally selected plain-string panic; no fmt or error wrapper.
const typedIRPlainPanicErrorsNewProgram=`package main
import "errors"
func faults[T any](value T)(error,error){
 return errors.New("same"),errors.New("other")
}
func main(){
 a,z:=faults(5)
 b,w:=faults("x")
 println(a!=nil,a!=b,z!=w,a.Error(),z.Error(),b.Error(),w.Error())
 if a==nil{panic("selected failure")}
}
`
func TestTypedIRPlainPanicErrorsNewBothLayouts(t *testing.T){
 const module="example.test/plain-panic-errors-new"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicErrorsNewProgram,"true true true same other same other\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicErrorsNewProgram,"a==nil","a!=nil",1),"true true true same other same other\npanic: selected failure\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_errors_new"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{
      if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=1{t.Fatal("different actual error-constructor panic marker",dir)}
     }
    },
   })
  })
 }
}
func TestTypedIRPlainPanicErrorsNewCopiedReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicErrorsNewProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual literal error source",err)}
 imported,e:=q.actualStockPackage("errors")
 if e!=nil||imported==nil{t.Fatal("different actual errors import",e)}
 origin:=imported.Scope().Lookup("New")
 var f *IRFunction
 var block IRBlockID
 var one,two int
 for _,owner:=range p.Functions{
  for _,b:=range owner.Blocks[1:]{
   first:=-1
   for j,i:=range b.Instrs{
    if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=origin{continue}
    if first<0{first=j;continue}
    if f==nil{f,block,one,two=owner,b.ID,first,j}
   }
  }
 }
 if f==nil||one>=two||one<1||two<1{t.Fatal("missing actual two independent constructor samples")}
 src:=p.SourcePackage(f.Package)
 if src==nil||!typedIRPlainPanicErrorsNewLeaf(p,q,src.Type,imported){t.Fatal("missing actual canonical literal errors.New leaf")}
 rows:=f.Blocks[block].Instrs
 first,second:=rows[one],rows[two]
 if len(first.Inputs)!=1||len(second.Inputs)!=1||first.Inputs[0]==second.Inputs[0]||
  f.Values[first.Inputs[0]].Type!=f.Values[second.Inputs[0]].Type||rows[two-1].Op!=IRConst{
  t.Fatal("different actual same-typed literal constructor producers")
 }
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicErrorsNewLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicErrorsNewLeaf(p,q,src.Type,imported){t.Fatal(label,ordinary,fresh)}
 }
 changedCall:=typedIRRecoverCopiedInstruction(second)
 changedCall.Inputs[0]=first.Inputs[0]
 rows[two]=changedCall
 check("copied constructor uses earlier same-typed literal",func(){rows[two]=second})
 producer:=rows[two-1]
 changedProducer:=typedIRRecoverCopiedInstruction(producer)
 changedProducer.Constant=constant.MakeString("different")
 rows[two-1]=changedProducer
 check("copied constructor keeps span but changes literal",func(){rows[two-1]=producer})
}
func TestTypedIRPlainPanicErrorsNewAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,old,new string}{
  {"nonliteral","return errors.New(\"same\")","text:=\"same\";return errors.New(text)"},
  {"join","if a==nil{","_ = errors.Join(a,b);if a==nil{"},
  {"defer","if a==nil{","defer func(){}();if a==nil{"},
 }{
  t.Run(row.name,func(t *testing.T){
   input:=strings.Replace(typedIRPlainPanicErrorsNewProgram,row.old,row.new,1)
   if input==typedIRPlainPanicErrorsNewProgram{t.Fatal("different adjacent constructor input")}
   p:=readableStraightActualSource(t,input)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{return} // independent ordinary proof may already refuse
   f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
   imported,e:=q.actualStockPackage("errors")
   if e!=nil||src==nil||imported==nil{t.Fatal("different adjacent errors owner",e)}
   if typedIRPlainPanicErrorsNewLeaf(p,q,src.Type,imported){t.Fatal("adjacent source obtained literal constructor-only authority")}
  })
 }
}
