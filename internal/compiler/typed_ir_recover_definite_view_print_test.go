package compiler

import(
 "go/constant"
 "strings"
 "testing"
)

const typedIRRecoverDefiniteViewCommon=`package main
import "strings"
func observed(s string){
 v:=recover()
 if v==nil{panic("expected panic")}
 if e:=v.(error).Error();strings.Index(e,s)<0{panic("want: "+s+"; have: "+e)}
}
`
const typedIRRecoverDefiniteViewPositive=`var data=make([]int,4)
func upper(){defer observed("[:5] with capacity 4");println(data[1:5])}
func reversed(){defer observed("[3:2]");var lo=3;var hi=2;println(data[lo:hi])}
func main(){upper();println("after upper");reversed();println("after reversed")}
`
func TestTypedIRRecoverDefinitelyFaultingViewPrintSource(t *testing.T){
 for _,tc:=range []struct{name,code string;admit bool}{
  {"two_distinct_faults",typedIRRecoverDefiniteViewPositive,true},
  {"in_range",`var data=make([]int,4)
func f(){defer observed("slice");println(data[1:3])}
func main(){f()}
`,false},
  {"dynamic",`var data=make([]int,4)
func f(lo,hi int){defer observed("slice");println(data[lo:hi])}
func main(){f(1,5)}
`,false},
  {"mutable",`var data=make([]int,4)
func f(){defer observed("slice");var lo=3;lo=4;var hi=2;println(data[lo:hi])}
func main(){f()}
`,false},
  {"three_argument_initializer",`var data=make([]int,4,7)
func f(){defer observed("slice");println(data[1:8])}
func main(){f()}
`,false},
  {"multiple_print_operands",`var data=make([]int,4)
func f(){defer observed("slice");println("not a slice formatter",data[1:5])}
func main(){f()}
`,false},
 }{t.Run(tc.name,func(t *testing.T){
  p:=typedIRStringIndexTestProgram(t,typedIRRecoverDefiniteViewCommon+tc.code)
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual typed ordinary stock graph",err)}
  plan:=prepareTypedIRRecover(p,q)
  if !tc.admit{if plan!=nil{t.Fatal("unqualified direct slice-print source admitted")};return}
  if plan==nil||plan.sliceIndexes==nil||len(plan.sliceIndexes.views)!=2||len(plan.sliceIndexes.trapPrints)!=2||
      len(plan.sliceIndexes.observations)!=0||len(plan.sliceIndexes.sites)!=0{t.Fatal("different exact checked faulting-view receipt")}
  var view,print typedIRRecoverSite
  for k:=range plan.sliceIndexes.views{if k.owner.Decl!=nil&&k.owner.Decl.Name.Name=="reversed"{view=k}}
  for k:=range plan.sliceIndexes.trapPrints{if k.owner==view.owner{print=k}}
  if view.owner==nil||print.owner!=view.owner||print.block!=view.block||print.index!=view.index+1{t.Fatal("different sole immediate checked print")}
  f:=view.owner;physical:=&f.Blocks[view.block].Instrs[view.index];original:=*physical
  printOp:=f.Blocks[print.block].Instrs[print.index]
  if len(original.Inputs)!=3||f.Values[original.Inputs[1]].Type!=f.Values[original.Inputs[2]].Type{t.Fatal("different actual two same-type sampled local bounds")}
  emitPrint:=func()(string,bool,error){e:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:print.block,instructionIndex:print.index};return e.recoverInstruction(printOp)}
  alter:=typedIRRecoverCopiedInstruction(original);alter.Inputs[1],alter.Inputs[2]=alter.Inputs[2],alter.Inputs[1]
  *physical=alter;ordinary:=verifyTypedIR(p);fresh:=prepareTypedIRRecover(p,q);raw,handled,atUse:=emitPrint();*physical=original
  if ordinary!=nil||fresh!=nil||!handled||atUse==nil||raw!=""{t.Fatal("verifier-valid swapped original bound producer not refused",ordinary,atUse)}
  lowLoad:=f.Blocks[view.block].Instrs[view.index-2]
  if lowLoad.Op!=IRLoad||len(lowLoad.Places)!=1||len(lowLoad.Results)!=1||lowLoad.Results[0]!=original.Inputs[1]{t.Fatal("different actual checked local bound load")}
  lowSlot:=f.Places[lowLoad.Places[0]].Symbol
  storeIndex:=-1
  for j,op:=range f.Blocks[view.block].Instrs{
   if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&f.Places[op.Places[0]].Symbol==lowSlot{storeIndex=j}
  }
  if storeIndex<2{t.Fatal("different actual checked local bound initializer")}
  producer:=&f.Blocks[view.block].Instrs[storeIndex-2];old:=*producer
  if old.Op!=IRConst||old.Constant==nil||old.Constant.ExactString()!="3"{t.Fatal("different actual original local initializer")}
  changed:=old;changed.Constant=constant.MakeInt64(1);*producer=changed
  ordinary=verifyTypedIR(p);fresh=prepareTypedIRRecover(p,q);raw,handled,atUse=emitPrint();*producer=old
  if ordinary!=nil||fresh!=nil||!handled||atUse==nil||raw!=""{t.Fatal("verifier-valid changed local initializer not refused",ordinary,atUse)}
  if verifyTypedIR(p)!=nil||prepareTypedIRRecover(p,q)==nil{t.Fatal("restored original checked faulting view no longer admitted")}
  raw,handled,atUse=emitPrint()
  if !handled||atUse!=nil||!strings.Contains(raw,`unreachable!("verified Go slice view did not trap");`){t.Fatal("restored exact unreachable print marker missing",raw,atUse)}
 })}
}

func TestTypedIRRecoverDefinitelyFaultingViewPrintFreshNative(t *testing.T){
 source:=typedIRRecoverDefiniteViewCommon+typedIRRecoverDefiniteViewPositive
 p:=typedIRStringIndexTestProgram(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual neutral source graph before native",err)}
 proof:=prepareTypedIRRecover(p,q)
 if proof==nil||proof.sliceIndexes==nil||len(proof.sliceIndexes.trapPrints)!=2{t.Fatal("neutral actual source proof refused before native execution")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual neutral checked source emission refused before native execution",err)}
 typedIRNumericProductionParityExactStreams(t,"example.invalid/recover-definitely-faulting-view-print-native",
  source,"","after upper\nafter reversed\n")
}
