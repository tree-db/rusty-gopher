package compiler

import (
 "go/ast"
 "go/constant"
 "reflect"
 "strings"
 "testing"
)

const typedIRByteSkipNeutralA=`package main

func locate(d,other []byte,mark,alt byte,start int)int{
 i:=start
 for i<len(d)&&d[i]!=mark&&d[i]!=96 {i++}
 if len(other)==int(alt){return -2}
 if i==len(d){return -1}
 return i
}
func main(){println(locate([]byte{97,42,98},[]byte{1,2,3},42,255,0))}
`
const typedIRByteSkipNeutralB=`package main

func seek(mark byte,d []byte,start int)int{
 j:=start
 for j<len(d)&&d[j]!=0&&d[j]!=mark&&d[j]!=91 {j++}
 return j
}
func main(){println(seek(42,[]byte{97,91,98},0))}
`
const typedIRByteSkipOriginal="package main\n\nfunc helperFindEmphChar(data []byte, c byte) int {\n\ti := 0\n\n\tfor i < len(data) {\n\t\tfor i < len(data) && data[i] != c && data[i] != '`' && data[i] != '[' {\n\t\t\ti++\n\t\t}\n\t\tif i >= len(data) {\n\t\t\treturn 0\n\t\t}\n\t\t// do not count escaped chars\n\t\tif i != 0 && data[i-1] == '\\\\' {\n\t\t\ti++\n\t\t\tcontinue\n\t\t}\n\t\tif data[i] == c {\n\t\t\treturn i\n\t\t}\n\n\t\tif data[i] == '`' {\n\t\t\t// skip a code span\n\t\t\ttmpI := 0\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != '`' {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\ttmpI = i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\ti++\n\t\t} else if data[i] == '[' {\n\t\t\t// skip a link\n\t\t\ttmpI := 0\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != ']' {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\ttmpI = i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\ti++\n\t\t\tfor i < len(data) && (data[i] == ' ' || data[i] == '\\n') {\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\tif data[i] != '[' && data[i] != '(' { // not a link\n\t\t\t\tif tmpI > 0 {\n\t\t\t\t\treturn tmpI\n\t\t\t\t}\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tcc := data[i]\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != cc {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\treturn i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn 0\n}\n\nfunc main(){ println(helperFindEmphChar([]byte{97,42,98},42)) }\n"

func typedIRByteSkipTestFrame(t *testing.T,source,name string)(*IRProgram,*typedIRInterfacePlanner,irRustEmitter){
 t.Helper()
 p:=typedIRStringIndexTestProgram(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||!typedIRByteRegionScope(p,q){t.Fatal("different actual ordinary scope",err)}
 e:=irRustEmitter{p:p,interfaces:q}
 e.plainScalarEnabled=typedIRPlainScalarCommand(e)
 e.plainScalarBoolTemps=prepareTypedIRPlainScalarBoolTemps(e)
 for _,f:=range p.Functions{
  if f.Decl!=nil&&f.Decl.Name!=nil&&f.Decl.Name.Name==name{
   if e.fn!=nil{t.Fatal("duplicate actual test declaration")};e.fn=f
  }
 }
 if e.fn==nil||!e.plainScalarEnabled{t.Fatal("missing actual ordinary frame")}
 e.plainScalarSlots=prepareTypedIRPlainScalarSlots(e)
 e.plainByteHeaderSlots=prepareTypedIRPlainByteHeaderSlots(e)
 return p,q,e
}
func typedIRByteSkipTestSelect(t *testing.T,e irRustEmitter)*typedIRByteSkipProof{
 t.Helper();var result *typedIRByteSkipProof
 ast.Inspect(e.fn.Body,func(n ast.Node)bool{
  if loop,ok:=n.(*ast.ForStmt);ok{
   p,_:=typedIRByteSkipProofFor(e,loop)
   if p!=nil{if result!=nil{t.Fatal("duplicate actual qualifying region")};result=p}
  }
  return true
 })
 return result
}
func TestTypedIRCheckedByteSkipLoopSourceAndPhysicalProof(t *testing.T){
 for _,tc:=range []struct{name,source,fn string; atoms,blocks int}{
  {"source-a",typedIRByteSkipNeutralA,"locate",2,9},
  {"source-b",typedIRByteSkipNeutralB,"seek",3,12},
  {"authentic-selected-helper",typedIRByteSkipOriginal,"helperFindEmphChar",3,12},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,_,e:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
   z:=typedIRByteSkipTestSelect(t,e)
   if z==nil||z.emissionAuthority||len(z.atoms)!=tc.atoms||len(z.region)!=tc.blocks||
    z.header==z.preheader||z.header==z.latch||z.done==z.header||!z.recheck(e){t.Fatal("different actual checked typed loop witness")}
   if len(p.Compiler.files)!=0{t.Fatal("unhooked proof emitted target source")}
  })
 }
}
func TestTypedIRCheckedByteSkipLoopSourceRefusals(t *testing.T){
 original:=typedIRByteSkipNeutralA
 for _,tc:=range []struct{name,old,new string}{
  {"other-same-type-slice","d[i]!=96","other[i]!=96"},
  {"shifted-index","d[i]!=96","d[i+1]!=96"},
  {"different-boolean-order","i<len(d)&&d[i]!=mark","i<len(d)||d[i]!=mark"},
  {"additional-backing-store","{i++}","{i++;d[0]=mark}"},
  {"addressable-induction","i:=start","i:=start; addr:=&i; if *addr<0{return -3}"},
  {"different-latch","for i<len(d)&&d[i]!=mark&&d[i]!=96 {i++}","for ;i<len(d)&&d[i]!=mark&&d[i]!=96;i++ {}"},
 }{
  t.Run(tc.name,func(t *testing.T){
   if strings.Count(original,tc.old)!=1{t.Fatal("different exact authored adverse source")}
   s:=strings.Replace(original,tc.old,tc.new,1)
   p,_,e:=typedIRByteSkipTestFrame(t,s,"locate")
   if typedIRByteSkipTestSelect(t,e)!=nil||len(p.Compiler.files)!=0{t.Fatal("outside source acquired proof or emitted target")}
  })
 }
}
func TestTypedIRCheckedByteSkipLoopCopiedPhysicalRefusals(t *testing.T){
 p,_,e:=typedIRByteSkipTestFrame(t,typedIRByteSkipNeutralA,"locate")
 old:=typedIRByteSkipTestSelect(t,e);if old==nil{t.Fatal("missing actual neutral source proof")}
 check:=func(name string,mutate,restore func()){
  t.Helper();t.Run(name,func(t *testing.T){
   mutate();defer restore()
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("different generic-valid copied control",err)}
   q,_:=typedIRByteSkipProofFor(e,old.loop)
   if q!=nil||old.recheck(e){t.Fatal("copied physical data obtained source authority")}
  })
  if err:=verifyTypedIR(p);err!=nil||!old.recheck(e){t.Fatal("exact physical restore failed",err)}
 }
 f:=e.fn
 data:=&f.Places[old.dataPlace];dataSymbol:=data.Symbol
 check("retarget-same-type-slice",func(){data.Symbol=f.Params[1]},func(){data.Symbol=dataSymbol})
 marker:=&f.Places[old.markerPlaces[f.Params[2]]];markerSymbol:=marker.Symbol
 check("retarget-same-type-byte",func(){marker.Symbol=f.Params[3]},func(){marker.Symbol=markerSymbol})
 var lit *IRInstr
 span:=p.Span(f.File,old.atoms[1].rhs)
 for _,b:=range old.region{for j:=range f.Blocks[b].Instrs{
  r:=&f.Blocks[b].Instrs[j];if r.Op==IRConst&&r.Span==span{if lit!=nil{t.Fatal("duplicate actual literal row")};lit=r}
 }}
 if lit==nil{t.Fatal("missing actual literal producer")}
 save:=lit.Constant
 check("retarget-same-type-literal",func(){lit.Constant=constant.MakeInt64(97)},func(){lit.Constant=save})
 var branch *IRTerminator
 for _,b:=range old.region{
  x:=&f.Blocks[b].Term
  if x.Kind==IRBranch&&len(x.Targets)==2&&x.Targets[0]==old.body&&x.Targets[1]==old.done{if branch!=nil{t.Fatal("duplicate actual final branch")};branch=x}
 }
 if branch==nil{t.Fatal("missing actual final branch")}
 targets:=append([]IRBlockID(nil),branch.Targets...)
 check("swap-actual-terminal-edge",func(){branch.Targets=[]IRBlockID{targets[1],targets[0]}},func(){branch.Targets=targets})
 restored:=typedIRByteSkipTestSelect(t,e)
 if !reflect.DeepEqual(old,restored)||len(p.Compiler.files)!=0{t.Fatal("restored source/IR proof or no-target invariant")}
}

func TestTypedIRCheckedByteSkipLoopForgedCarrierRefusals(t *testing.T){
 // A real local-address source retains its ordinary Place. A copied
 // direct-slot map is not authority to reinterpret it as a private scalar.
 source:=strings.Replace(typedIRByteSkipNeutralA,"i:=start","i:=start; addr:=&i; if *addr<0{return -3}",1)
 _,_,e:=typedIRByteSkipTestFrame(t,source,"locate")
 var loop *ast.ForStmt
 ast.Inspect(e.fn.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.ForStmt);ok{loop=x};return true})
 var id IRSymbolID
 for _,s:=range e.fn.Locals{if e.p.Symbols[s].Object!=nil&&e.p.Symbols[s].Object.Name()=="i"{if id!=0{t.Fatal("duplicate actual induction")};id=s}}
 if id==0||loop==nil||e.plainScalarSlots==nil||e.plainScalarSlots.owns(e.p,e.fn,id){t.Fatal("missing actual non-direct induction")}
 copied:=*e.plainScalarSlots;copied.slots=map[IRSymbolID]bool{}
 for s,v:=range e.plainScalarSlots.slots{copied.slots[s]=v};copied.slots[id]=true
 forged:=e;forged.plainScalarSlots=&copied
 if p,why:=typedIRByteSkipProofFor(forged,loop);p!=nil||why!="different actual private scalar/header owner proof"{t.Fatal("forged scalar owner acquired proof",why)}
 // The same actual positive with a copied stale header owner is refused
 // independently of the otherwise unchanged checked source/physical row.
 p,_,actual:=typedIRByteSkipTestFrame(t,typedIRByteSkipNeutralA,"locate")
 old:=typedIRByteSkipTestSelect(t,actual);if old==nil||actual.plainByteHeaderSlots==nil{t.Fatal("missing actual positive header")}
 header:=*actual.plainByteHeaderSlots;header.slots=map[IRSymbolID]bool{}
 for s,v:=range actual.plainByteHeaderSlots.slots{if s!=old.data{header.slots[s]=v}}
 forged=actual;forged.plainByteHeaderSlots=&header
 if v,why:=typedIRByteSkipProofFor(forged,old.loop);v!=nil||why!="different actual private scalar/header owner proof"{t.Fatal("stale header owner acquired proof",why)}
 if !old.recheck(actual)||len(p.Compiler.files)!=0{t.Fatal("changed actual positive owner or emitted target")}
}
