package compiler

// Conditional product tests, only after source-only checked proof roots
// actually qualify. No hand source replacement is used to emit these.
import(
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
const typedIRByteSkipActualFullSelectedHost="package main\n\nfunc helperFindEmphChar(data []byte, c byte) int {\n\ti := 0\n\n\tfor i < len(data) {\n\t\tfor i < len(data) && data[i] != c && data[i] != '`' && data[i] != '[' {\n\t\t\ti++\n\t\t}\n\t\tif i >= len(data) {\n\t\t\treturn 0\n\t\t}\n\t\t// do not count escaped chars\n\t\tif i != 0 && data[i-1] == '\\\\' {\n\t\t\ti++\n\t\t\tcontinue\n\t\t}\n\t\tif data[i] == c {\n\t\t\treturn i\n\t\t}\n\n\t\tif data[i] == '`' {\n\t\t\t// skip a code span\n\t\t\ttmpI := 0\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != '`' {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\ttmpI = i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\ti++\n\t\t} else if data[i] == '[' {\n\t\t\t// skip a link\n\t\t\ttmpI := 0\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != ']' {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\ttmpI = i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\ti++\n\t\t\tfor i < len(data) && (data[i] == ' ' || data[i] == '\\n') {\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\tif data[i] != '[' && data[i] != '(' { // not a link\n\t\t\t\tif tmpI > 0 {\n\t\t\t\t\treturn tmpI\n\t\t\t\t}\n\t\t\t\tcontinue\n\t\t\t}\n\t\t\tcc := data[i]\n\t\t\ti++\n\t\t\tfor i < len(data) && data[i] != cc {\n\t\t\t\tif tmpI == 0 && data[i] == c {\n\t\t\t\t\treturn i\n\t\t\t\t}\n\t\t\t\ti++\n\t\t\t}\n\t\t\tif i >= len(data) {\n\t\t\t\treturn tmpI\n\t\t\t}\n\t\t\ti++\n\t\t}\n\t}\n\treturn 0\n}\n\nfunc emit(label string, backing []byte, lo, hi, max int, marker byte) {\n    before := make([]byte, len(backing))\n    for i := 0; i < len(backing); i++ { before[i] = backing[i] }\n    data := backing[lo:hi:max]\n    got := helperFindEmphChar(data, marker)\n    changed := 0\n    for i := 0; i < len(backing); i++ { if backing[i] != before[i] { changed++ } }\n    println(label, got, changed, len(data), cap(data), data == nil, len(backing))\n}\nfunc makeLong(late bool) []byte {\n    b := make([]byte, 4100)\n    for i := 0; i < len(b); i++ { b[i] = 97 }\n    b[0] = 161; b[1] = 178; b[2] = 195; b[4099] = 212\n    if late { b[4098] = 42 }\n    return b\n}\nfunc main() {\n    emit(\"nil\", nil, 0, 0, 0, 42)\n    emit(\"empty\", []byte{}, 0, 0, 0, 42)\n    emit(\"early\", []byte{97,42,116,97,105,108}, 0, 6, 6, 42)\n    emit(\"first\", []byte{42,116,97,105,108}, 0, 5, 5, 42)\n    emit(\"escaped\", []byte{97,92,42,120,42}, 0, 5, 5, 42)\n    emit(\"code-closed\", []byte{97,96,120,42,121,96,122,42}, 0, 8, 8, 42)\n    emit(\"code-open\", []byte{97,96,120,42,121}, 0, 5, 5, 42)\n    emit(\"bracket-open\", []byte{97,91,120,42,121}, 0, 5, 5, 42)\n    emit(\"bracket-not-link\", []byte{97,91,120,42,121,93,122}, 0, 7, 7, 42)\n    emit(\"bracket-space\", []byte{97,91,120,121,93,32,10,113,42}, 0, 9, 9, 42)\n    emit(\"link-body\", []byte{97,91,120,121,93,40,122,42,119,41}, 0, 10, 10, 42)\n    emit(\"link-carry\", []byte{97,91,120,42,121,93,40,122,41}, 0, 9, 9, 42)\n    emit(\"target-tick\", []byte{97,98,99,96,120}, 0, 5, 5, 96)\n    emit(\"target-bracket\", []byte{97,98,99,91,120}, 0, 5, 5, 91)\n    emit(\"nul-byte\", []byte{128,255,0,127}, 0, 4, 4, 0)\n    emit(\"high-byte\", []byte{0,128,254,255,127}, 0, 5, 5, 255)\n    emit(\"offset-capped\", []byte{161,178,97,98,99,42,100,204,221}, 2, 7, 8, 42)\n    emit(\"long-miss\", makeLong(false), 3, 4099, 4100, 42)\n    emit(\"long-late\", makeLong(true), 3, 4099, 4100, 42)\n    array := [5]byte{161,128,42,255,212}\n    emit(\"array-fallback\", array[:], 1, 4, 5, 42)\n}\n"
const typedIRByteSkipActualFullSelectedTape="nil 0 0 0 0 true 0\nempty 0 0 0 0 false 0\nearly 1 0 6 6 false 6\nfirst 0 0 5 5 false 5\nescaped 4 0 5 5 false 5\ncode-closed 7 0 8 8 false 8\ncode-open 3 0 5 5 false 5\nbracket-open 3 0 5 5 false 5\nbracket-not-link 3 0 7 7 false 7\nbracket-space 8 0 9 9 false 9\nlink-body 7 0 10 10 false 10\nlink-carry 3 0 9 9 false 9\ntarget-tick 3 0 5 5 false 5\ntarget-bracket 3 0 5 5 false 5\nnul-byte 2 0 4 4 false 4\nhigh-byte 3 0 5 5 false 5\noffset-capped 3 0 5 6 false 9\nlong-miss 0 0 4096 4097 false 4100\nlong-late 4095 0 4096 4097 false 4100\narray-fallback 1 0 3 4 false 5\n"

func TestTypedIRCheckedByteSkipProductMappedAndFallback(t *testing.T){
 for _,tc:=range []struct{name,source,fn,condition string}{
  {"source-a",typedIRByteSkipNeutralA,"locate","data[index] != marker_0 && data[index] != 96u8"},
  {"source-b",typedIRByteSkipNeutralB,"seek","data[index] != 0u8 && data[index] != marker_0 && data[index] != 91u8"},
  {"authentic-selected",typedIRByteSkipActualFullSelectedHost,"helperFindEmphChar","data[index] != marker_0 && data[index] != 96u8 && data[index] != 91u8"},
 }{
  t.Run(tc.name,func(t *testing.T){
   render:=func(mapped bool)map[string][]byte{
    p,q,e:=typedIRByteSkipTestFrame(t,tc.source,tc.fn)
    proof:=typedIRByteSkipTestSelect(t,e);if proof==nil{t.Fatal("missing actual checked skip proof")}
    captures:=typedIRByteCaptureTestSelect(e)
    helper:=fmt.Sprintf("checked_byte_skip_s%d_i%d",e.fn.Symbol,e.fn.Instance)
    expected,_,ok:=typedIRByteSkipRender(proof,helper)
    if !ok||!strings.Contains(expected,tc.condition)||strings.Contains(expected,"unsafe"){t.Fatal("different exact checked predicate render")}
    owner,err:=typedIRDiagnosticInstanceForFunction(q.familyBindings,e.fn)
    if err!=nil||owner.DeclarationID==""||owner.ManualOwned{t.Fatal("missing exact actual source owner",err)}
    if mapped{
     capture,err:=newTypedIRRustSourceMapCapture(p,q.familyBindings);if err!=nil{t.Fatal(err)}
     if err=emitTypedIR(p,q,capture);err!=nil{t.Fatal(err)}
    }else if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
    memory:=string(p.Compiler.files["src/go_memory.rs"])
    // A separately checked later capture owner may append exactly its
    // two source/IR-bound helpers after the old skip extension on the
    // authentic selected source only. Preserve the original strict skip
    // predecessor assertion after peeling precisely these known bytes.
    suffix:=""
    if tc.name=="authentic-selected"{
     if len(captures)!=2{t.Fatal("missing actual two independent checked captures")}
     for _,capture:=range captures{
      name:=fmt.Sprintf("checked_byte_capture_s%d_i%d_b%d",capture.frame.Symbol,capture.frame.Instance,capture.preheader)
      text,_,ok:=typedIRByteCaptureRender(capture,name)
      if !ok||strings.Count(memory,"pub(crate) fn "+name+"(")!=1{t.Fatal("different actual separate capture helper")}
      suffix+=text
     }
    }else if len(captures)!=0{t.Fatal("neutral skip source acquired capture proof")}
    if !strings.HasSuffix(memory,expected+suffix)||strings.Count(memory,"pub(crate) fn "+helper+"(")!=1||
     !strings.Contains(memory,"let lease = cell.try_borrow().ok()?;")||!strings.Contains(memory,"let data = &lease[view.offset..end];"){t.Fatal("missing actual used-only private Root/Vec helper")}
    prior:=strings.TrimSuffix(memory,expected+suffix)
    direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime);if !ok{t.Fatal("missing ordinary memory derivation")}
    matches:=0
    for _,old:=range []string{genericMemoryRuntime,direct}{if x,ok:=typedIRByteRegionExtendMemory(old);ok&&x==prior{matches++}}
    if matches!=1{t.Fatal("different exact original runtime predecessor")}
    body:=p.Compiler.files["src/go/main.rs"]
    call:="crate::go_memory::"+helper+"("
    tail:=fmt.Sprintf("pc = %d;\ncontinue;\n}\n}\npc = %d;\n",proof.done,proof.header)
    if bytes.Count(body,[]byte(call))!=1||bytes.Count(body,[]byte(tail))!=1||
     !bytes.Contains(body,[]byte("let rg_skip_start = "+e.local(proof.index)+".clone();"))||
     !bytes.Contains(body,[]byte(e.local(proof.index)+" = rg_skip_end;\n")){t.Fatal("missing actual selected preheader/ordinary fallback")}
    a:=strings.Index(memory,"    let lease = cell.try_borrow().ok()?;")
    guard:=strings.Index(memory,"    if view.len > view.cap ||")
    if a<0||guard<0||guard>=a{t.Fatal("private helper guard must precede backing lease")}
    if mapped{
     m,err:=typedIRRustSourceMapDecode(p.Compiler.files[typedIRRustSourceMapPath]);if err!=nil||m.Scope!="emitted"{t.Fatal("different actual source map",err)}
     count:=0
     for _,f:=range m.Files{raw:=p.Compiler.files[f.Path];if f.SHA256!=typedIRManualDigest(raw){t.Fatal("changed actual mapped bytes")}
      for _,row:=range f.Ranges{if row.DeclarationID==owner.DeclarationID{
       count++;if row.Ownership!=typedIRRustDiagnosticGeneratedBody||row.Start<0||row.End>len(raw)||row.End<=row.Start||
        bytes.Count(raw[row.Start:row.End],[]byte(call))!=1||bytes.Count(raw[row.Start:row.End],[]byte(tail))!=1{t.Fatal("different actual mapped preheader/body contact")}
      }}
     }
     if count!=1{t.Fatal("different actual source owner count")}
    }
    return p.Compiler.files
   }
   plain,mapped:=render(false),render(true)
   if len(mapped)!=len(plain)+1||len(mapped[typedIRRustSourceMapPath])==0{t.Fatal("different map-only roster")}
   for path,raw:=range plain{if !bytes.Equal(raw,mapped[path]){t.Fatal("map changed linked source",path)}}
  })
 }
}
func TestTypedIRCheckedByteSkipProductOrdinaryRefusal(t *testing.T){
 for _,s:=range []string{
  strings.Replace(typedIRByteSkipNeutralA,"d[i]!=96","other[i]!=96",1),
  strings.Replace(typedIRByteSkipNeutralA,"d[i]!=96","d[i+1]!=96",1),
  strings.Replace(typedIRByteSkipNeutralA,"i:=start","i:=start; addr:=&i; if *addr<0{return -3}",1),
 }{
  p,q,e:=typedIRByteSkipTestFrame(t,s,"locate")
  if typedIRByteSkipTestSelect(t,e)!=nil{t.Fatal("outside checked source acquired skip proof")}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary fallback emission",err)}
  for path,b:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&(bytes.Contains(b,[]byte("checked_byte_skip_s"))||bytes.Contains(b,[]byte("rg_skip_start"))){t.Fatal("outside proof activated private runtime",path)}}
 }
}
func TestTypedIRCheckedByteSkipProductNativeSelectedParity(t *testing.T){
 for _,x:=range []struct{name,source,fn,tape string}{
  {"source-a",typedIRByteSkipNeutralA,"locate","1\n"},
  {"source-b",typedIRByteSkipNeutralB,"seek","1\n"},
  {"authentic-selected",typedIRByteSkipActualFullSelectedHost,"helperFindEmphChar",typedIRByteSkipActualFullSelectedTape},
 }{
  t.Run(x.name,func(t *testing.T){
   p,q,e:=typedIRByteSkipTestFrame(t,x.source,x.fn)
   proof:=typedIRByteSkipTestSelect(t,e);if proof==nil{t.Fatal("missing actual linked proof")}
   helper:=fmt.Sprintf("checked_byte_skip_s%d_i%d",e.fn.Symbol,e.fn.Instance)
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual linked predecessor emission",err)}
   want:=map[string][]byte{}
   for _,path:=range []string{"src/go/main.rs","src/go_memory.rs"}{want[path]=append([]byte(nil),p.Compiler.files[path]...);if len(want[path])==0{t.Fatal("missing actual linked source",path)}}
   if bytes.Count(want["src/go/main.rs"],[]byte("crate::go_memory::"+helper+"("))!=1||bytes.Count(want["src/go_memory.rs"],[]byte("pub(crate) fn "+helper+"("))!=1{t.Fatal("linked product activation absent")}
   checks:=0
   const module="example.invalid/ordinary-raw-string-index"
   expected:=x.tape
   typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(expected,"\n"),"",&expected,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical linked skip fixture",err)}
    inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.23\n"),filepath.Join(root,"main.go"):[]byte(x.source)}
    for path,raw:=range inputs{if err:=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:[]string{"src/go/main.rs"},verifyEmission:func(t *testing.T,generated string){
     raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
     var m struct{Schema,Backend string;Files []Entry}
     if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=1{t.Fatal("different actual linked skip manifest",err)}
     row:=m.Files[0]
     if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Package!=module||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(x.source)){t.Fatal("different actual linked selected source owner",row)}
     for rel,b:=range want{
      file:=filepath.Join(generated,filepath.FromSlash(rel));info,err:=os.Lstat(file)
      if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual linked product output",rel,err)}
      got,err:=os.ReadFile(file)
      if err!=nil||!bytes.Equal(got,b){t.Fatal("changed actual linked product output",rel,err)}
     }
     checks++
    }}
   })
   if checks!=2{t.Fatal("actual linked product activation not rechecked before and after parity")}
  })
 }
}

// Actual selected function rendering, local detached final asset transaction.
// A used proof may never publish a malformed predecessor or a partially
// updated memory file; the ordinary unselected path remains separate.
func TestTypedIRCheckedByteSkipProductUsedRuntimeRefusal(t *testing.T){
 p,q,e:=typedIRByteSkipTestFrame(t,typedIRByteSkipNeutralA,"locate")
 owner:=e.fn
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
 plan:=whole.byteSkip
 if plan==nil||plan.owner!=owner||plan.used{t.Fatal("missing exact actual initialized skip transaction")}
 body,err:=whole.functionWithEmissions(owner,nil,nil)
 if err!=nil||!plan.used||!strings.Contains(body,plan.prefix+plan.oldTerm){t.Fatal("missing actual used preheader",err)}
 const path="src/go/main.rs"
 if err=plan.recordBody(owner,path,0,body);err!=nil{t.Fatal("actual body contact",err)}
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
 if !ok||whole.immediateSliceReads==nil||whole.immediateSliceReads.used==0||plan.p!=p||plan.q!=q{t.Fatal("different actual prior direct slice owner")}
 raw:=[]byte(direct);bad:=append([]byte(nil),raw...);bad[0]^=1
 out:=map[string][]byte{path:[]byte(body),"src/go_memory.rs":bad}
 badBefore:=append([]byte(nil),bad...)
 if err=plan.finish(whole,out);err==nil||!bytes.Equal(out["src/go_memory.rs"],badBefore)||!bytes.Equal(out[path],[]byte(body))||len(out)!=2||len(p.Compiler.files)!=0{
  t.Fatal("different used runtime predecessor did not atomically refuse",err)
 }
 out["src/go_memory.rs"]=append([]byte(nil),raw...)
 if err=plan.finish(whole,out);err!=nil{t.Fatal("exact restored prior memory refusal",err)}
 wanted,ok:=typedIRByteRegionExtendMemory(direct);if !ok||string(out["src/go_memory.rs"])!=wanted+plan.helper||len(out)!=2||len(p.Compiler.files)!=0{t.Fatal("different exact runtime extension")}
 final:=append([]byte(nil),out["src/go_memory.rs"]...)
 if err=plan.finish(whole,out);err==nil||!bytes.Equal(out["src/go_memory.rs"],final)||!bytes.Equal(out[path],[]byte(body))||len(p.Compiler.files)!=0{
  t.Fatal("duplicate used runtime extension did not atomically refuse",err)
 }
}
