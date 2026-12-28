package compiler

import("strings";"testing")

// Source-only: actual checked ordinary Builder receiver/call geometry.
// No startup ownership, native command, Rust generation, or application.
func TestTypedIRStockBuilderLocalSourceReceiptActual(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const src=`package main
import "strings"
func assemble(a,b string)string{
 var sb strings.Builder
 before:=sb.String()
 sb.WriteString(a)
 first:=sb.String()
 sb.WriteString(b)
 return before+"/"+first+"/"+sb.String()
}
func main(){println(assemble("oak","elm"))}
`
 prepare:=func(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*IRFunction){
  t.Helper()
  p:=readableStraightActualSource(t,source)
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||q.familyBindings==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary Builder source preparation",e)}
  return p,q,readableStraightActualFunction(t,p,"assemble")
 }
 p,q,f:=prepare(t,src)
 receipt,e:=prepareTypedIRBuilderSourceReceipt(p,q,f)
 if e!=nil||receipt==nil||receipt.slot==0||receipt.frame!=f||receipt.source==nil||len(receipt.sites)!=5{t.Fatal("actual selected Builder source/physical geometry",e)}
 kinds:=[]string{"String","WriteString","String","WriteString","String"}
 for i,row:=range receipt.sites{
  if row.kind!=kinds[i]||row.block!=f.Entry||row.address>=row.method||row.method>=row.call{t.Fatalf("different actual selected local Builder call %d: %+v",i,row)}
 }
 // The selected receiver must remain the original source place, even
 // if another whole place of the same actual typed local exists.
 first:=receipt.sites[0];op:=&f.Blocks[first.block].Instrs[first.address]
 original:=op.Places[0];initPlace:=f.Blocks[receipt.entryBlock].Instrs[receipt.store].Places[0]
 if original==initPlace{t.Fatal("missing independently checked original source receiver place")}
 op.Places=append([]IRPlaceID(nil),op.Places...);op.Places[0]=initPlace
 if e=verifyTypedIR(p);e!=nil{t.Fatal("copied type-correct Builder source place verifier",e)}
 if _,e=prepareTypedIRBuilderSourceReceipt(p,q,f);e==nil||!strings.Contains(e.Error(),"different exact sampled Builder receiver/call")&&!strings.Contains(e.Error(),"different actual checked Builder method formation"){t.Fatal("copied different same-local receiver place did not reach exact source custody refusal",e)}
 op.Places[0]=original
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual Builder place")}
 if _,e=prepareTypedIRBuilderSourceReceipt(p,q,f);e!=nil{t.Fatal("restored actual Builder receipt",e)}
 // Two real checked String method values share a callable signature.
 // Retarget the later call to the earlier sample without changing that
 // signature; its extra consumer and omitted later method must refuse.
 second:=receipt.sites[2]
 earlier:=f.Blocks[first.block].Instrs[first.method].Results[0]
 laterCall:=&f.Blocks[second.block].Instrs[second.call]
 saved:=laterCall.Callee;laterCall.Callee=earlier
 if e=verifyTypedIR(p);e!=nil{t.Fatal("copied earlier same-signature method consumer ordinary verifier",e)}
 if _,e=prepareTypedIRBuilderSourceReceipt(p,q,f);e==nil||!strings.Contains(e.Error(),"duplicate physical callable use"){t.Fatal("copied extra method consumer did not reach exact source custody refusal",e)}
 laterCall.Callee=saved
 if verifyTypedIR(p)!=nil{t.Fatal("restored actual Builder callable")}
 if _,e=prepareTypedIRBuilderSourceReceipt(p,q,f);e!=nil{t.Fatal("restored actual Builder receipt",e)}
 // Even a successful source diagnostic never lends ordinary startup or
 // native method authority to the canonical package.
 owner:=p.SourcePackage(f.Package).Type
 if q.ownsStandardImport(owner,receipt.source.stock){t.Fatal("source-only Builder receipt acquired import/startup authority")}
 for _,tc:=range []struct{name,line,reason string}{
  {"copy","clone:=sb;_=clone.String()","Builder copy, escape, or nonreceiver source use"},
  {"address_escape","ptr:=&sb;_=ptr.String()","Builder copy, escape, or nonreceiver source use"},
  {"retained_method","saved:=sb.String;_=saved()","Builder not an immediate direct source method"},
  {"other_method","sb.Grow(3)","unproved canonical Builder method"},
  {"retained_write_results","n,err:=sb.WriteString(a);_,_=n,err","only discarded direct WriteString with checked string argument"},
 }{t.Run(tc.name,func(t *testing.T){
  bad:=strings.Replace(src,"first:=sb.String()",tc.line+";first:=sb.String()",1)
  p,q,f:=prepare(t,bad)
  if _,err:=prepareTypedIRBuilderSourceReceipt(p,q,f);err==nil||!strings.Contains(err.Error(),tc.reason){t.Fatal("adjacent checked Builder source did not reach exact bounded local refusal",err)}
 })}
 t.Log("actual canonical Builder zero local, three String and two discarded WriteString source/receiver/method-value/call rows; copied source-slot and callable-consumer refusals; no startup/emission/runtime")
}
