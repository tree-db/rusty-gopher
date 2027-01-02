package compiler

import (
 "bytes"
 "fmt"
 "go/token"
 "go/constant"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRPrivateLocalByteNeutral = `package main
import "unicode/utf8"
var four=[4]byte{0xf0,0x9f,0x99,0x82}
func build(pattern string)(string,string){
 a:=make([]byte,0,len(pattern))
 b:=make([]byte,0,len(pattern))
 for i:=0;i<len(pattern);i++{
  if pattern[i]=='?' {a=append(a,0); b=append(b,four[:]...)} else {a=append(a,pattern[i]); b=append(b,pattern[i])}
 }
 if len(b)!=0 {
  r,n:=utf8.DecodeLastRune(b)
  if r!=utf8.RuneError && r<utf8.MaxRune {
   r++
   if r>0x7f {t:=make([]byte,4);nn:=utf8.EncodeRune(t,r);b=append(b[:len(b)-n],t[:nn]...)} else {b=append(b[:len(b)-n],byte(r))}
  }
 }
 return string(a),string(b)
}
func main(){a,b:=build("a?b");println(a,b)}
`
func typedIRPrivateLocalByteFiles(t *testing.T,files map[string]string)string{
 t.Helper();dir:=t.TempDir()
 for n,s:=range files{p:=filepath.Join(dir,n);if e:=os.MkdirAll(filepath.Dir(p),0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(p,[]byte(s),0600);e!=nil{t.Fatal(e)}}
 return dir
}
func typedIRPrivateLocalBytePrepare(t *testing.T,dir,entry string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
 t.Helper();p,e:=loadTypedIR(dir,entry,"omit");if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.Compiler.heapClasses!=""{t.Fatal("actual ordinary default-profile source",e)}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual ordinary graph",e)}
 var q *typedIRInterfacePlanner
 for{
  if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
  inv,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{t.Fatal(e)}
  roots,e:=inv.localRoots();if e!=nil{t.Fatal(e)}
  beforeInstances,beforeClosures:=len(b.Graph.instances),len(b.Graph.closures)
  if b.Graph.expanded!=beforeInstances{t.Fatal("incomplete actual local graph")}
  if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
  n,c:=len(b.Graph.instances),len(b.Graph.closures)
  if n<beforeInstances||c<beforeClosures||b.Graph.expanded!=n{t.Fatal("nonmonotone local graph")}
  if n!=beforeInstances||c!=beforeClosures{if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)};continue}
  q,e=inv.finish();if e!=nil{t.Fatal(e)}
  if _,e=prepareTypedIRStock(q,b);e!=nil{t.Fatal(e)}
  roots,e=q.dynamicMethodRoots();if e!=nil{t.Fatal(e)}
  n,c=len(b.Graph.Instances()),len(b.Graph.Closures())
  if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)};if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
  if len(b.Graph.Instances())==n&&len(b.Graph.Closures())==c{if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)};break}
 }
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 return p,b,q
}
func TestTypedIRPrivateLocalByteAppendProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,world:=range []struct{name,entry string;files map[string]string}{
  {"original","./cmd/probe",map[string]string{"go.mod":typedIREncodeRuneMatchModule,"match.go":typedIREncodeRuneMatch,"cmd/probe/main.go":typedIREncodeRuneMatchDriver}},
  {"neutral",".",map[string]string{"go.mod":"module example.invalid/private-local-byte-append\n\ngo 1.26.3\n","main.go":typedIRPrivateLocalByteNeutral}},
 }{t.Run(world.name,func(t *testing.T){
  p,_,q:=typedIRPrivateLocalBytePrepare(t,typedIRPrivateLocalByteFiles(t,world.files),world.entry)
  found,copied:=0,0;memo:=&typedIRDefaultGlobalAppendTransaction{program:p}
  for _,f:=range p.Functions{if f==nil{continue};for bi:=1;bi<len(f.Blocks);bi++{bb:=&f.Blocks[bi];for ri:=range bb.Instrs{
   i:=bb.Instrs[ri];if i.Op!=IRAppend{continue}
   e:=irRustEmitter{p:p,fn:f,interfaces:q,block:bb.ID,instructionIndex:ri,defaultGlobalAppend:memo}
   if !e.privateLocalByteAppendSite(i)||e.privateLocalByteAppendClasses(i)==""{t.Fatalf("actual exact closed private byte descriptor proof failed frame=%d block=%d row=%d span=%v",f.Symbol,bb.ID,ri,i.Span)}
   found++
   // Changed copied current instruction, not a new valid source proof.
   bad:=i;bad.Inputs=append([]IRValueID(nil),i.Inputs...);bad.Inputs[0]=i.Inputs[1]
   if e.privateLocalByteAppendSite(bad){t.Fatal("copied argument retarget granted")};copied++
   bad=i;bad.Spread=!i.Spread
   if e.privateLocalByteAppendSite(bad){t.Fatal("copied spread granted")};copied++
   // Retarget the actual store to its same-typed base instead of result.
   if ri+1>=len(bb.Instrs){t.Fatal("missing actual self-store")};old:=bb.Instrs[ri+1];mut:=old;mut.Inputs=append([]IRValueID(nil),old.Inputs...);mut.Inputs[0]=i.Inputs[0];bb.Instrs[ri+1]=mut
   if e.privateLocalByteAppendSite(i){t.Fatal("copied store retarget granted")};bb.Instrs[ri+1]=old;copied++
   // Actual prefix subtraction is part of the view proof, not just
   // a typed integer accepted on trust.
   producer,pos,ok:=typedIRStockSearchProducer(f,i.Inputs[0]);if ok&&producer.Op==IRSliceView{
    if len(producer.Inputs)!=2{t.Fatal("different actual prefix view")}
    diff,dp,ok:=typedIRStockSearchProducer(f,producer.Inputs[1]);if !ok||diff.Op!=IRBinary||diff.Token!=token.SUB||pos.block!=bb.ID{t.Fatal("different actual prefix difference")}
    saved:=f.Blocks[dp.block].Instrs[dp.index];bad:=saved;bad.Token=token.ADD;f.Blocks[dp.block].Instrs[dp.index]=bad
    if e.privateLocalByteAppendSite(i){t.Fatal("copied prefix addition granted")};f.Blocks[dp.block].Instrs[dp.index]=saved;copied++
   }
   arg,ap,aok:=typedIRStockSearchProducer(f,i.Inputs[1]);if !aok{t.Fatal("missing exact other operand")}
   if arg.Op==IRConst{
    saved:=f.Blocks[ap.block].Instrs[ap.index];bad:=saved;bad.Constant=constant.MakeInt64(1)
    f.Blocks[ap.block].Instrs[ap.index]=bad
    if e.privateLocalByteAppendSite(i){t.Fatal("copied same-type constant value granted")}
    f.Blocks[ap.block].Instrs[ap.index]=saved;copied++
   }
   if arg.Op==IRSliceView&&len(arg.Inputs)==2{
    other,_,ok:=typedIRStockSearchProducer(f,arg.Inputs[0]);if !ok||other.Op!=IRLoad||len(other.Places)!=1{t.Fatal("different spread source")}
    base,_,ok:=typedIRStockSearchProducer(f,i.Inputs[0]);if !ok||base.Op!=IRSliceView||len(base.Inputs)!=2{t.Fatal("different destination prefix")}
    dest,_,ok:=typedIRStockSearchProducer(f,base.Inputs[0]);if !ok||dest.Op!=IRLoad||len(dest.Places)!=1{t.Fatal("different destination base")}
    pid:=other.Places[0];saved:=f.Places[pid];bad:=saved
    if saved.Type!=f.Places[dest.Places[0]].Type||saved.Symbol==f.Places[dest.Places[0]].Symbol{t.Fatal("different same-type copied control")}
    bad.Symbol=f.Places[dest.Places[0]].Symbol;f.Places[pid]=bad
    if e.privateLocalByteAppendSite(i){t.Fatal("copied same-type spread source retarget granted")}
    f.Places[pid]=saved;copied++
   }
   if !e.privateLocalByteAppendSite(i){t.Fatal("restored exact proof changed")}
  }}}
  if found!=6||copied!=22{t.Fatal("different exact append and copied refusal roster",found,copied)}
  t.Logf("ACTUAL_PRIVATE_LOCAL_BYTE_APPEND_PROOF case=%s sites=%d copied=%d no_capacity_identity_claim no_runtime",world.name,found,copied)
 })}
}
func TestTypedIRPrivateLocalByteAppendActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 dir:=typedIRPrivateLocalByteFiles(t,map[string]string{"go.mod":"module example.invalid/private-local-byte-append\n\ngo 1.26.3\n","main.go":typedIRPrivateLocalByteNeutral})
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  out:=filepath.Join(t.TempDir(),"generated");r:=layout=="readable"
  if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",out,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",r,r);status!=0{t.Fatal("ordinary source emission",status)}
  main,e:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if e!=nil||bytes.Count(main,[]byte("checked private unobservable byte capacity"))!=6{t.Fatal("different private growth source marker",e)}
  if _,e=os.Lstat(filepath.Join(out,"go2rust-append-profile.json"));!os.IsNotExist(e){t.Fatal("unexpected broad heap profile admission",e)}
  t.Logf("ACTUAL_PRIVATE_LOCAL_BYTE_APPEND_SOURCE layout=%s sites=6 private_only=true no_runtime",layout)
 })}
}
func TestTypedIRPrivateLocalByteAppendRefusesObservers(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 good:="package main\nfunc f(s string)string{b:=make([]byte,0,len(s));for i:=0;i<len(s);i++{b=append(b,s[i])};return string(b)};func main(){println(f(\"abc\"))}"
 cases:=[]struct{name,source string}{
  {"capacity",strings.Replace(good,"return string(b)","println(cap(b));return string(b)",1)},
  {"alias",strings.Replace(good,"return string(b)","alias:=b;return string(alias)",1)},
  {"address",strings.Replace(good,"return string(b)","p:=&b;return string(*p)",1)},
  {"rebind",strings.Replace(good,"return string(b)","b=make([]byte,1);return string(b)",1)},
  {"unproved-view",strings.Replace(good,"b=append(b,s[i])","b=append(b[:cap(b)],s[i])",1)},
  {"unknown-capacity",strings.Replace(good,"0,len(s)","0,8",1)},
 }
 for _,world:=range cases{t.Run(world.name,func(t *testing.T){
  dir:=typedIRPrivateLocalByteFiles(t,map[string]string{"go.mod":"module example.invalid/private-local-byte-refusal\n\ngo 1.26.3\n","main.go":world.source})
  p,_,q:=typedIRPrivateLocalBytePrepare(t,dir,".");count:=0;memo:=&typedIRDefaultGlobalAppendTransaction{program:p}
  for _,f:=range p.Functions{if f==nil{continue};for _,bb:=range f.Blocks[1:]{for row,i:=range bb.Instrs{if i.Op==IRAppend{
   count++;e:=irRustEmitter{p:p,fn:f,interfaces:q,block:bb.ID,instructionIndex:row,defaultGlobalAppend:memo}
   if e.privateLocalByteAppendSite(i){t.Fatal(fmt.Sprintf("unproved capacity/identity observer accepted %s",world.name))}
  }}}};if count!=1{t.Fatal("different refusal actual append roster",count)}
  t.Logf("ACTUAL_PRIVATE_LOCAL_BYTE_APPEND_REFUSAL case=%s no_runtime",world.name)
 })}
}
