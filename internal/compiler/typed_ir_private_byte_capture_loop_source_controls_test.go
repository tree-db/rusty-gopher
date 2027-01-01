package compiler

import (
 "go/ast"
 "go/constant"
 "reflect"
 "strings"
 "testing"
)

const typedIRByteCaptureNeutralA=`package main
func locate(d,other []byte,mark,alt byte,start,prior int)int{
 i:=start
 j:=prior
 for i<len(d)&&d[i]!=96{
  if j==0&&d[i]==mark{j=i}
  i++
 }
 if len(other)==int(alt){return -2}
 return i*100+j
}
func main(){println(locate([]byte{42,97,42,96},[]byte{1},42,255,0,0))}
`
func typedIRByteCaptureTestSelect(e irRustEmitter)[]*typedIRByteCaptureProof{
 var result []*typedIRByteCaptureProof
 ast.Inspect(e.fn.Body,func(n ast.Node)bool{
  if loop,ok:=n.(*ast.ForStmt);ok{if p,_:=typedIRByteCaptureProofFor(e,loop);p!=nil{result=append(result,p)}}
  return true
 })
 return result
}
func TestTypedIRCheckedByteCaptureSourceAndPhysicalProof(t *testing.T){
 for _,tc:=range []struct{name,source,fn string; regions int}{
  {"neutral",typedIRByteCaptureNeutralA,"locate",1},
  {"authentic-selected-helper",typedIRByteSkipOriginal,"helperFindEmphChar",2},
 }{
  t.Run(tc.name,func(t *testing.T){
   p,_,e:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
   zs:=typedIRByteCaptureTestSelect(e)
   if len(zs)!=tc.regions{t.Fatalf("different actual checked capture count: %d",len(zs))}
   for _,z:=range zs{if z.emissionAuthority||len(z.region)!=12||z.capture==z.index||z.capturePlace==0||z.captureStore==0||z.indexStore==0||!z.recheck(e){t.Fatal("different actual checked capture witness")}}
   if tc.regions==2{
    old:=typedIRByteSkipTestSelect(t,e)
    if old==nil||old.emissionAuthority||!old.recheck(e){t.Fatal("different original independent skip proof")}
    seen:=map[IRBlockID]bool{}
    for _,id:=range old.region{seen[id]=true}
    for _,z:=range zs{for _,id:=range z.region{if seen[id]{t.Fatal("overlapping actual physical region")};seen[id]=true}}
   }
   if len(p.Compiler.files)!=0{t.Fatal("unhooked capture proof emitted target source")}
  })
 }
}
func TestTypedIRCheckedByteCaptureSourceRefusals(t *testing.T){
 for _,tc:=range []struct{name,old,new string}{
  {"other-same-type-slice","d[i]==mark","other[i]==mark"},
  {"other-same-type-index","d[i]==mark","d[j]==mark"},
  {"different-capture-check","j==0","j==1"},
  {"different-condition-order","j==0&&d[i]==mark","d[i]==mark&&j==0"},
  {"different-disjunction","j==0&&d[i]==mark","j==0||d[i]==mark"},
  {"different-assignment","{j=i}","{j=i+1}"},
  {"extra-same-type-store","{j=i}","{j=i; i=j}"},
  {"different-store-target","{j=i}","{i=j}"},
  {"extra-effect","  i++","  i++;d[i-1]=alt"},
  {"addressable-capture","j:=prior","j:=prior; addr:=&j; if *addr<0{return -3}"},
 }{
  t.Run(tc.name,func(t *testing.T){
   if strings.Count(typedIRByteCaptureNeutralA,tc.old)!=1{t.Fatal("different exact authored capture adverse source")}
   source:=strings.Replace(typedIRByteCaptureNeutralA,tc.old,tc.new,1)
   p,_,e:=typedIRByteSkipTestFrame(t,source,"locate")
   if len(typedIRByteCaptureTestSelect(e))!=0||len(p.Compiler.files)!=0{t.Fatal("outside capture source obtained proof")}
  })
 }
}
func TestTypedIRCheckedByteCaptureCopiedPhysicalRefusals(t *testing.T){
 p,_,e:=typedIRByteSkipTestFrame(t,typedIRByteCaptureNeutralA,"locate")
 zs:=typedIRByteCaptureTestSelect(e);if len(zs)!=1{t.Fatal("missing actual neutral capture proof")}
 old:=zs[0];f:=e.fn
 check:=func(name string,mutate,restore func()){
  t.Helper();t.Run(name,func(t *testing.T){
   mutate();defer restore()
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("different generic-valid copied capture control",err)}
   z,_:=typedIRByteCaptureProofFor(e,old.loop)
   if z!=nil||old.recheck(e){t.Fatal("copied capture data obtained proof")}
  })
  if err:=verifyTypedIR(p);err!=nil||!old.recheck(e){t.Fatal("exact capture physical restore failed",err)}
 }
 marker:=&f.Places[old.markerPlaces[f.Params[2]]];ms:=marker.Symbol
 check("retarget-same-type-marker",func(){marker.Symbol=f.Params[3]},func(){marker.Symbol=ms})
 dst:=&f.Places[old.captureStore];ds:=dst.Symbol
 check("retarget-same-type-capture-store",func(){dst.Symbol=old.index},func(){dst.Symbol=ds})
 var lit *IRInstr
 span:=p.Span(f.File,old.atoms[0].rhs)
 for _,b:=range old.region{for j:=range f.Blocks[b].Instrs{
  r:=&f.Blocks[b].Instrs[j];if r.Op==IRConst&&r.Span==span{if lit!=nil{t.Fatal("duplicate actual delimiter row")};lit=r}
 }}
 if lit==nil{t.Fatal("missing actual delimiter producer")}
 save:=lit.Constant
 check("retarget-same-type-delimiter",func(){lit.Constant=constant.MakeInt64(97)},func(){lit.Constant=save})
 var branch *IRTerminator
 for _,b:=range old.region{
  x:=&f.Blocks[b].Term
  if x.Kind==IRBranch&&len(x.Targets)==2&&x.Targets[0]==old.body&&x.Targets[1]==old.done{if branch!=nil{t.Fatal("duplicate actual capture exit branch")};branch=x}
 }
 if branch==nil{t.Fatal("missing actual capture exit branch")}
 targets:=append([]IRBlockID(nil),branch.Targets...)
 check("swap-actual-capture-exit",func(){branch.Targets=[]IRBlockID{targets[1],targets[0]}},func(){branch.Targets=targets})
 restored:=typedIRByteCaptureTestSelect(e)
 if len(restored)!=1||!reflect.DeepEqual(old,restored[0])||len(p.Compiler.files)!=0{t.Fatal("restored capture proof or no-target invariant")}
}
func TestTypedIRCheckedByteCaptureForgedCarrierRefusals(t *testing.T){
 source:=strings.Replace(typedIRByteCaptureNeutralA,"j:=prior","j:=prior; addr:=&j; if *addr<0{return -3}",1)
 _,_,e:=typedIRByteSkipTestFrame(t,source,"locate")
 var loop *ast.ForStmt
 ast.Inspect(e.fn.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.ForStmt);ok{loop=x};return true})
 var id IRSymbolID
 for _,s:=range e.fn.Locals{if e.p.Symbols[s].Object!=nil&&e.p.Symbols[s].Object.Name()=="j"{if id!=0{t.Fatal("duplicate actual capture scalar")};id=s}}
 if id==0||loop==nil||e.plainScalarSlots==nil||e.plainScalarSlots.owns(e.p,e.fn,id){t.Fatal("missing actual non-direct capture")}
 copied:=*e.plainScalarSlots;copied.slots=map[IRSymbolID]bool{}
 for s,v:=range e.plainScalarSlots.slots{copied.slots[s]=v};copied.slots[id]=true
 forged:=e;forged.plainScalarSlots=&copied
 if p,why:=typedIRByteCaptureProofFor(forged,loop);p!=nil||why!="different actual private scalar/header owner proof"{t.Fatal("forged capture owner obtained proof",why)}
}
