package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

const typedIRByteCaptureHost = "package main\n\nfunc captureBytes(w, shape int) []byte {\n    backing := make([]byte, w+2)\n    for i := 0; i < len(backing); i++ { backing[i] = 120 }\n    backing[0] = 161\n    backing[w+1] = 212\n    data := backing[1:w+1:w+2]\n    if shape == 1 || shape == 3 || shape == 5 { data[0] = 91 } else { data[0] = 96 }\n    if shape == 0 || shape == 1 { data[2] = 42; data[w-2] = 42 }\n    if shape == 2 { data[2] = 42; data[w-4] = 42; data[w-3] = 96; data[w-1] = 42 }\n    if shape == 3 { data[2] = 42; data[w-4] = 42; data[w-3] = 93; data[w-2] = 32 }\n    return backing\n}\nfunc emitCapture(label string, width int, backing, data []byte) {\n    before := make([]byte,len(backing))\n    for i := 0; i < len(backing); i++ { before[i] = backing[i] }\n    got := helperFindEmphChar(data,42)\n    changed,sum := 0,0\n    for i := 0; i < len(backing); i++ {\n        if before[i] != backing[i] { changed++ }\n        sum += int(backing[i])\n    }\n    println(label,width,got,changed,len(data),cap(data),data==nil,len(backing),sum)\n}\nfunc captureRows(w int) {\n    b:=captureBytes(w,0); emitCapture(\"code-open-multi\",w,b,b[1:w+1:w+2])\n    b=captureBytes(w,1); emitCapture(\"label-open-multi\",w,b,b[1:w+1:w+2])\n    b=captureBytes(w,2); emitCapture(\"code-closed-outside\",w,b,b[1:w+1:w+2])\n    b=captureBytes(w,3); emitCapture(\"label-closed-nonlink\",w,b,b[1:w+1:w+2])\n    b=captureBytes(w,4); emitCapture(\"code-open-miss\",w,b,b[1:w+1:w+2])\n    b=captureBytes(w,5); emitCapture(\"label-open-miss\",w,b,b[1:w+1:w+2])\n}\nfunc main() {\n    captureRows(8)\n    captureRows(4096)\n    var nilData []byte\n    emitCapture(\"nil\",0,nilData,nilData)\n    empty:=[]byte{}\n    emitCapture(\"empty\",0,empty,empty)\n    code:=[10]byte{161,96,120,42,120,120,120,42,120,212}\n    emitCapture(\"array-code\",8,code[:],code[1:9:10])\n    label:=[10]byte{161,91,120,42,120,120,120,42,120,212}\n    emitCapture(\"array-label\",8,label[:],label[1:9:10])\n}\n"
const typedIRByteCaptureTape = "code-open-multi 8 2 0 8 9 false 10 1153\nlabel-open-multi 8 2 0 8 9 false 10 1148\ncode-closed-outside 8 7 0 8 9 false 10 1051\nlabel-closed-nonlink 8 2 0 8 9 false 10 1033\ncode-open-miss 8 0 0 8 9 false 10 1309\nlabel-open-miss 8 0 0 8 9 false 10 1304\ncode-open-multi 4096 2 0 4096 4097 false 4098 491713\nlabel-open-multi 4096 2 0 4096 4097 false 4098 491708\ncode-closed-outside 4096 4095 0 4096 4097 false 4098 491611\nlabel-closed-nonlink 4096 2 0 4096 4097 false 4098 491593\ncode-open-miss 4096 0 0 4096 4097 false 4098 491869\nlabel-open-miss 4096 0 0 4096 4097 false 4098 491864\nnil 0 0 0 0 0 true 0 0\nempty 0 0 0 0 0 false 0 0\narray-code 8 2 0 8 9 false 10 1153\narray-label 8 2 0 8 9 false 10 1148\n"
func typedIRByteCaptureActualHost()string{
 const tail="func main(){ println(helperFindEmphChar([]byte{97,42,98},42)) }\n"
 if !strings.HasSuffix(typedIRByteSkipOriginal,tail)||!strings.HasPrefix(typedIRByteCaptureHost,"package main\n\n"){panic("different exact selected original fixture")}
 return strings.TrimSuffix(typedIRByteSkipOriginal,tail)+strings.TrimPrefix(typedIRByteCaptureHost,"package main\n\n")
}
func typedIRByteCaptureTestWhole(e irRustEmitter)irRustEmitter{
 whole:=e;whole.fn=nil;whole.plainScalarSlots=nil;whole.plainByteHeaderSlots=nil
 whole.immediateSliceReads=newTypedIRImmediateSliceReadPlan(whole)
 whole.immediateFieldReads=newTypedIRImmediateFieldReadPlan(whole)
 whole.immediateFieldStores=newTypedIRImmediateFieldStorePlan(whole)
 whole.readonlyPointerFormals=prepareTypedIRReadonlyPointerFormals(whole)
 whole.privatePointerLocals=prepareTypedIRPrivatePointerLocals(whole)
 whole.privateCallableLocals=prepareTypedIRPrivateCallableLocals(whole)
 whole.identityPaths=newTypedIRIdentityPathPlan(whole)
 whole.projectedArrayReads=prepareTypedIRProjectedArrayEmission(whole)
 whole.byteSkip=prepareTypedIRByteSkipEmission(whole)
 return whole
}
func TestTypedIRCheckedByteCaptureMappedAndExactFallback(t *testing.T){
 for _,tc:=range []struct{name,source,fn string;n int}{
  {"neutral",typedIRByteCaptureNeutralA,"locate",1},
  {"authentic-selected",typedIRByteCaptureActualHost(),"helperFindEmphChar",2},
 }{
  t.Run(tc.name,func(t *testing.T){
   render:=func(mapped bool)map[string][]byte{
    p,q,e:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
    proofs:=typedIRByteCaptureTestSelect(e);if len(proofs)!=tc.n{t.Fatal("missing actual checked capture proofs")}
    old:=typedIRByteSkipTestSelect(t,e)
    owner,err:=typedIRDiagnosticInstanceForFunction(q.familyBindings,e.fn)
    if err!=nil||owner.DeclarationID==""||owner.ManualOwned{t.Fatal("missing actual capture source owner",err)}
    if mapped{
     capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings);if err!=nil{t.Fatal(err)}
     if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
    }else if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    memory:=string(p.Compiler.files["src/go_memory.rs"]);body:=p.Compiler.files["src/go/main.rs"]
    var suffix string;var names []string
    if old!=nil{n:=fmt.Sprintf("checked_byte_skip_s%d_i%d",old.frame.Symbol,old.frame.Instance);h,_,ok:=typedIRByteSkipRender(old,n);if !ok||bytes.Count(body,[]byte("crate::go_memory::"+n+"("))!=1{t.Fatal("old skip not preserved")};suffix=h}
    for _,proof:=range proofs{
     helper:=fmt.Sprintf("checked_byte_capture_s%d_i%d_b%d",proof.frame.Symbol,proof.frame.Instance,proof.preheader)
     expected,_,ok:=typedIRByteCaptureRender(proof,helper)
     if !ok||strings.Contains(expected,"unsafe")||strings.Count(expected,"data[index]")!=2||!strings.Contains(expected,"if captured == 0 &&")||strings.Count(expected,"let lease = cell.try_borrow().ok()?;")!=1{t.Fatal("different exact checked capture render")}
     suffix+=expected;names=append(names,helper)
     tail:=fmt.Sprintf("pc = %d;\ncontinue;\n}\n}\npc = %d;\n",proof.done,proof.header)
     if bytes.Count(body,[]byte("crate::go_memory::"+helper+"("))!=1||bytes.Count(body,[]byte(tail))!=1||
      !bytes.Contains(body,[]byte(e.local(proof.capture)+" = rg_capture_value;\n"))||!bytes.Contains(body,[]byte(e.local(proof.index)+" = rg_capture_end;\n")){t.Fatal("different actual capture contact/fallback")}
     if strings.Count(memory,"pub(crate) fn "+helper+"(")!=1{t.Fatal("missing actual unique helper")}
    }
    if !strings.HasSuffix(memory,suffix){t.Fatal("missing exact used-only capture extension")}
    prior:=strings.TrimSuffix(memory,suffix)
    direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime);if !ok{t.Fatal("missing direct memory derivation")}
    matches:=0
    for _,raw:=range []string{genericMemoryRuntime,direct}{if x,ok:=typedIRByteRegionExtendMemory(raw);ok&&x==prior{matches++}}
    if matches!=1{t.Fatal("different exact memory predecessor")}
    if mapped{
     m,err:=typedIRRustSourceMapDecode(p.Compiler.files[typedIRRustSourceMapPath]);if err!=nil||m.Scope!="emitted"{t.Fatal("different actual capture source map",err)}
     count:=0
     for _,f:=range m.Files{raw:=p.Compiler.files[f.Path];if f.SHA256!=typedIRManualDigest(raw){t.Fatal("changed actual map bytes")}
      for _,row:=range f.Ranges{if row.DeclarationID==owner.DeclarationID{
       count++;if row.Ownership!=typedIRRustDiagnosticGeneratedBody||row.Start<0||row.End<=row.Start||row.End>len(raw){t.Fatal("different mapped capture owner")}
       for _,name:=range names{if bytes.Count(raw[row.Start:row.End],[]byte("crate::go_memory::"+name+"("))!=1{t.Fatal("different mapped capture contact")}}
      }}
     }
     if count!=1{t.Fatal("different exact mapped source owner")}
    }
    return p.Compiler.files
   }
   plain,mapped:=render(false),render(true)
   if len(mapped)!=len(plain)+1||len(mapped[typedIRRustSourceMapPath])==0{t.Fatal("different map-only roster")}
   for path,raw:=range plain{if !bytes.Equal(raw,mapped[path]){t.Fatal("map changed capture source",path)}}
   _,_,e:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
   whole:=typedIRByteCaptureTestWhole(e)
   whole.byteCapture=prepareTypedIRByteCaptureEmission(whole)
   plan:=whole.byteCapture
   if plan==nil||len(plan.contacts)!=tc.n{t.Fatal("missing actual detached capture plan")}
   body,err:=whole.functionWithEmissions(e.fn,nil,nil);if err!=nil{t.Fatal(err)}
   inverse:=body
   for _,c:=range plan.contacts{
    if !c.used||strings.Count(inverse,c.prefix+c.oldTerm)!=1{t.Fatal("missing actual used capture contact")}
    inverse=strings.Replace(inverse,c.prefix+c.oldTerm,c.oldTerm,1)
   }
   _,_,z:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
   ordinary:=typedIRByteCaptureTestWhole(z)
   fallback,err:=ordinary.functionWithEmissions(z.fn,nil,nil)
   if err!=nil||fallback!=inverse{t.Fatal("capture prefix inverse differs from actual unprepared renderer",err)}
  })
 }
}
func TestTypedIRCheckedByteCaptureProductOrdinaryRefusal(t *testing.T){
 for _,s:=range []string{
  strings.Replace(typedIRByteCaptureNeutralA,"j==0","j==1",1),
  strings.Replace(typedIRByteCaptureNeutralA,"d[i]==mark","other[i]==mark",1),
  strings.Replace(typedIRByteCaptureNeutralA,"{j=i}","{j=i+1}",1),
 }{
  p,q,e:=typedIRByteSkipTestFrame(t,s,"locate")
  if len(typedIRByteCaptureTestSelect(e))!=0{t.Fatal("outside source acquired capture proof")}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary capture fallback emission",err)}
  for path,b:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&(bytes.Contains(b,[]byte("checked_byte_capture_s"))||bytes.Contains(b,[]byte("rg_capture_start"))){t.Fatal("outside proof activated private capture runtime",path)}}
 }
}
func TestTypedIRCheckedByteCaptureProductNativeSelectedParity(t *testing.T){
 for _,x:=range []struct{name,source,fn,tape string;n int}{
  {"neutral",typedIRByteCaptureNeutralA,"locate","302\n",1},
  {"authentic-selected",typedIRByteCaptureActualHost(),"helperFindEmphChar",typedIRByteCaptureTape,2},
 }{
  t.Run(x.name,func(t *testing.T){
   p,q,e:=typedIRByteSkipTestFrame(t,x.source,x.fn)
   proofs:=typedIRByteCaptureTestSelect(e);if len(proofs)!=x.n{t.Fatal("missing actual linked capture proof")}
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual linked capture emission",err)}
   want:=map[string][]byte{}
   for _,path:=range []string{"src/go/main.rs","src/go_memory.rs"}{want[path]=append([]byte(nil),p.Compiler.files[path]...);if len(want[path])==0{t.Fatal("missing actual linked source",path)}}
   for _,proof:=range proofs{
    helper:=fmt.Sprintf("checked_byte_capture_s%d_i%d_b%d",proof.frame.Symbol,proof.frame.Instance,proof.preheader)
    if bytes.Count(want["src/go/main.rs"],[]byte("crate::go_memory::"+helper+"("))!=1||bytes.Count(want["src/go_memory.rs"],[]byte("pub(crate) fn "+helper+"("))!=1{t.Fatal("linked capture activation absent")}
   }
   checks:=0;const module="example.invalid/ordinary-raw-string-index";expected:=x.tape
   typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(expected,"\n"),"",&expected,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical linked capture fixture",err)}
    inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.23\n"),filepath.Join(root,"main.go"):[]byte(x.source)}
    for path,raw:=range inputs{if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},verifyEmission:func(t *testing.T,generated string){
     raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
     var m struct{Schema,Backend string;Files []Entry}
     if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1{t.Fatal("different actual linked capture manifest",err)}
     row:=m.Files[0]
     if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!=module||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(x.source)){t.Fatal("different actual linked selected capture source owner",row)}
     for rel,b:=range want{file:=filepath.Join(generated,filepath.FromSlash(rel));info,err:=os.Lstat(file);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual linked capture output",rel,err)}
      got,err:=os.ReadFile(file);if err!=nil||!bytes.Equal(got,b){t.Fatal("changed actual linked capture output",rel,err)}}
     checks++
    }}
   })
   if checks!=2{t.Fatal("actual linked capture activation not rechecked before and after parity")}
  })
 }
}
func TestTypedIRCheckedByteCaptureProductUsedPriorRefusal(t *testing.T){
 p,_,e:=typedIRByteSkipTestFrame(t,typedIRByteCaptureActualHost(),"helperFindEmphChar")
 whole:=typedIRByteCaptureTestWhole(e);whole.byteCapture=prepareTypedIRByteCaptureEmission(whole)
 skip,cap:=whole.byteSkip,whole.byteCapture
 if skip==nil||cap==nil||len(cap.contacts)!=2{t.Fatal("missing actual independent skip/capture owners")}
 body,err:=whole.functionWithEmissions(e.fn,nil,nil);if err!=nil||!skip.used{t.Fatal("missing actual prior skip dispatch",err)}
 for _,c:=range cap.contacts{if !c.used{t.Fatal("missing actual capture dispatch")}}
 const path="src/go/main.rs"
 if err=skip.recordBody(e.fn,path,0,body);err!=nil{t.Fatal(err)}
 if err=cap.recordBody(e.fn,path,0,body);err!=nil{t.Fatal(err)}
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
 if !ok||whole.immediateSliceReads==nil||whole.immediateSliceReads.used==0{t.Fatal("different actual direct memory owner")}
 out:=map[string][]byte{path:[]byte(body),"src/go_memory.rs":[]byte(direct)}
 if err=skip.finish(whole,out);err!=nil{t.Fatal("actual prior skip finish",err)}
 prior:=append([]byte(nil),out["src/go_memory.rs"]...)
 bad:=append([]byte(nil),prior...);bad[0]^=1;out["src/go_memory.rs"]=bad
 if err=cap.finish(whole,out);err==nil||!bytes.Equal(out["src/go_memory.rs"],bad)||!bytes.Equal(out[path],[]byte(body))||len(out)!=2||len(p.Compiler.files)!=0{t.Fatal("different prior used capture runtime did not atomically refuse",err)}
 out["src/go_memory.rs"]=append([]byte(nil),prior...)
 if err=cap.finish(whole,out);err!=nil{t.Fatal("exact restored prior capture finish",err)}
 wanted:=string(prior)
 for _,c:=range cap.contacts{wanted+=c.helper}
 if string(out["src/go_memory.rs"])!=wanted||len(p.Compiler.files)!=0{t.Fatal("different exact capture extension")}
 final:=append([]byte(nil),out["src/go_memory.rs"]...)
 if err=cap.finish(whole,out);err==nil||!bytes.Equal(out["src/go_memory.rs"],final)||!bytes.Equal(out[path],[]byte(body))||len(p.Compiler.files)!=0{t.Fatal("duplicate capture runtime extension did not atomically refuse",err)}
}

// This fixture independently rechecks the actual unrelated source/IR
// caller frame receipt and legacy/emitted body with the candidate
// capture plan present. The whole ordinary emitter can conservatively
// refuse that relay for its other preexisting owner/profile predicates;
// the final whole emission only establishes capture activation, not
// integrated both-active caller/capture lowering.
func TestTypedIRCheckedByteCaptureUnrelatedCallerFrameReceiptAndBody(t *testing.T){
 const tail="func main(){println(locate([]byte{42,97,42,96},[]byte{1},42,255,0,0))}\n"
 if !strings.HasSuffix(typedIRByteCaptureNeutralA,tail){t.Fatal("different exact neutral fixture")}
 source:=strings.TrimSuffix(typedIRByteCaptureNeutralA,tail)+`func Carry(raw string)string{return raw}
func RelayOther(xs []string)string{
 {x:=xs[1];_ = x}
 x:=xs[0]
 return Carry(x)
}
func main(){
 println(locate([]byte{42,97,42,96},[]byte{1},42,255,0,0))
 println(RelayOther([]string{"abc","tail"}))
}
`
 p,q,e:=typedIRByteSkipTestFrame(t,source,"locate")
 whole:=typedIRByteCaptureTestWhole(e)
 whole.callerStringRelayStage=typedIRCallerStringRelayBoth
 if whole.byteSkip!=nil{t.Fatal("independent capture test must not have prior global skip owner")}
 plan:=prepareTypedIRByteCaptureEmission(whole)
 if plan==nil||plan.owner!=e.fn||len(plan.contacts)!=1||!typedIRByteCaptureOtherOwnerFree(whole,e.fn){t.Fatal("missing actual independent selected capture")}
 relay:=readableStraightActualFunction(t,p,"RelayOther")
 beforeE:=rgCallerRelayEmitter(p,q,relay,typedIRCallerStringRelayBoth)
 before:=prepareTypedIRCallerStringRelayEmission(beforeE,nil)
 if before==nil||before.site==nil||before.site.relay==nil||typedIRByteCaptureOtherOwnerFree(beforeE,relay){t.Fatal("missing actual prior caller source/physical relay")}
 oldBody,err:=beforeE.function(relay)
 if err!=nil||strings.Count(oldBody,rgCallerRelayMarker)!=1||strings.Count(oldBody,"std::mem::take(&mut ")!=2{t.Fatal("missing actual prior caller emitted transaction",err)}
 other:=beforeE;other.byteCapture=plan
 after:=prepareTypedIRCallerStringRelayEmission(other,nil)
 if after==nil||!reflect.DeepEqual(before,after){t.Fatal("capture suppressed unrelated actual caller relay")}
 newBody,err:=other.function(relay)
 if err!=nil||newBody!=oldBody{t.Fatal("capture changed unrelated actual caller relay body",err)}
 forged:=*plan;forged.owner=relay
 same:=beforeE;same.byteCapture=&forged
 if prepareTypedIRCallerStringRelayEmission(same,nil)!=nil{t.Fatal("same-frame capture/relay owner conflict admitted")}
 if err:=verifyTypedIR(p);err!=nil||len(p.Compiler.files)!=0{t.Fatal("changed source-only owner transaction",err)}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary capture/relay fixture emission",err)}
 body:=p.Compiler.files["src/go/main.rs"]
 if bytes.Count(body,[]byte("crate::go_memory::"+plan.contacts[0].helperName+"("))!=1{t.Fatal("missing actual capture in neutral unrelated caller fixture")}
}
