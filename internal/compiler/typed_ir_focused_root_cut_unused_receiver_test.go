package compiler

import(
 "encoding/json"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)
const typedIRUnusedReceiverNeutralSource=`package base
import("errors";"fmt")
var Bad=errors.New("bad")
type Fault struct{}
func(*Fault)Error()string{return "typed"}
var Typed *Fault
var Trace []string
type Payload struct{mark uint64;raw []byte}
type Probe struct{payload Payload;mode uint16}
func New(mode uint16)*Probe{return &Probe{payload:Payload{mark:uint64(mode)+100,raw:[]byte{byte(mode),7}},mode:mode}}
func(p *Probe)Snapshot()string{if p==nil{return "<nil>"};return fmt.Sprintf("%d/%d/%v",p.mode,p.payload.mark,p.payload.raw)}
func sample(i,mode uint16,state,matched uint64)uint64{
 Trace=append(Trace,fmt.Sprintf("%d:%d:%d",i,state,matched))
 if mode==1{return 0}
 return uint64(i)*2+10
}
func(p *Probe)Scan(mode,start,end uint16,target uint64)(uint16,bool,error){
 state:=uint64(0)
 matched:=uint64(0)
 for idx:=start+1;idx<end;idx++{
  v:=sample(idx,mode,state,matched)
  if v==0{return 0,false,Bad}
  if v<target{
   state+=1
   if v+1<target{
    matched+=2
    continue
   }
   matched+=1
   continue
  }
  if v==target{return idx,true,nil}
  return idx,false,nil
 }
 return end,false,nil
}
func Run(){var p Probe;_,_,_=p.Scan(0,0,0,0)}
`
const typedIRUnusedReceiverNeutralNative=`package main
import("example.test/base";"fmt";"strings")
func main(){
 for _,c:=range []struct{label string;mode,start,end uint16;target uint64}{
 {"empty",0,2,2,99},{"found",0,0,4,14},{"before",0,0,4,13},{"miss",0,0,4,99},
 {"bad",1,0,4,99},{"typed-live",1,0,4,99},{"wrap",0,65535,3,99},
 {"nil-receiver",0,0,4,14},{"distinct-receiver",0,0,4,14},
 }{
 base.Trace=nil;saved:=base.Bad
 if c.label=="typed-live"{base.Bad=base.Typed}
 p:=base.New(c.mode);if c.label=="nil-receiver"{p=nil};if c.label=="distinct-receiver"{p=base.New(65535)}
 before:=p.Snapshot();i,found,e:=p.Scan(c.mode,c.start,c.end,c.target);base.Bad=saved
 if p.Snapshot()!=before{panic("changed unused receiver state")}
 k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad";case base.Typed:k="typed"}
 fmt.Printf("%s|%d|%t|%s|%s\n",c.label,i,found,k,strings.Join(base.Trace,","))
 }
}
`
const typedIRUnusedReceiverNeutralExpected=`empty|2|false|nil|
found|2|true|nil|1:0:0,2:1:2
before|2|false|nil|1:0:0,2:1:1
miss|4|false|nil|1:0:0,2:1:2,3:2:4
bad|0|false|bad|1:0:0
typed-live|0|false|typed|1:0:0
wrap|3|false|nil|0:0:0,1:1:2,2:2:4
nil-receiver|2|true|nil|1:0:0,2:1:2
distinct-receiver|2|true|nil|1:0:0,2:1:2
`
const typedIRUnusedReceiverNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_cut_abi;
@RUNTIME@
mod root;
use go_memory::Ptr;
use go_memory_types::{@PROBE@ as Probe,@PAYLOAD@ as Payload};
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::{Cell,RefCell},rc::Rc};
type Marker=Option<Rc<u8>>;
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55124431),name:"neutral continue error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55124432);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"typed".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static BAD:InterfaceValue=marker(Some(Rc::new(1)));
 static TYPED:InterfaceValue=marker(None);
 static LIVE:Cell<bool>=Cell::new(false);
 static TRACE:RefCell<Vec<String>>=RefCell::new(Vec::new());
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @BAD@()->InterfaceValue{if LIVE.with(Cell::get){TYPED.with(Clone::clone)}else{BAD.with(Clone::clone)}}
 fn @SAMPLE@(i:u16,mode:u16,state:u64,matched:u64)->u64{
 TRACE.with(|x|x.borrow_mut().push(format!("{}:{}:{}",i,state,matched)));
 if mode==1{0}else{i as u64*2+10}
 }
}
fn main(){
 for(label,mode,start,end,target) in [
 ("empty",0,2,2,99),("found",0,0,4,14),("before",0,0,4,13),("miss",0,0,4,99),
 ("bad",1,0,4,99),("typed-live",1,0,4,99),("wrap",0,65535,3,99),
 ("nil-receiver",0,0,4,14),("distinct-receiver",0,0,4,14)]{
 TRACE.with(|x|x.borrow_mut().clear());LIVE.with(|x|x.set(label=="typed-live"));
 let tag=if label=="distinct-receiver"{65535}else{mode};
 let probe=if label=="nil-receiver"{Ptr::default()}else{Ptr::new(Probe{@OUTER@:Payload{@MARK@:tag as u64+100,@RAW@:go_memory::Slice::<u8>::literal(vec![tag as u8,7])},@MODE@:tag})};
 let snapshot=|p:&Ptr<Probe>| {if p.is_nil(){None}else{let x=p.deref_place().load();Some((x.@MODE@,x.@OUTER@.@MARK@,x.@OUTER@.@RAW@.to_vec()))}};
 let before=snapshot(&probe);let(i,found,e)=root::@ROOT@::<Cuts>(probe.clone(),mode,start,end,target);
 assert_eq!(before,snapshot(&probe));
 let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{"unknown"};
 println!("{}|{}|{}|{}|{}",label,i,found,k,TRACE.with(|x|x.borrow().join(",")));
 }
}
`
const typedIRUnusedReceiverNeutralRoot="go.method/v1:example.test/base#Probe.Scan"
func TestTypedIRPrivateRootCutUnusedReceiverNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRUnusedReceiverNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRUnusedReceiverNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact structured counted tuple source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private structured counted tuple emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different exact actual private route")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
 if ir==nil{t.Fatal("missing neutral structured source/IR receipt")}
 if ir.Status!="local_ir_checked"||ir.Root!=typedIRUnusedReceiverNeutralRoot{t.Fatalf("structured local IR: status=%q failure=%q",ir.Status,ir.Failure)}
 if ir.Fragment==nil{t.Fatal("missing neutral structured fragment receipt")}
 if ir.Fragment.Status!="fragment_rendered"{t.Fatalf("structured fragment: status=%q failure=%q",ir.Fragment.Status,ir.Fragment.Failure)}
 r:=ir.Fragment
 if r.Structured==nil||ir.Structured==nil||r.Structured.DirectCuts!=1||r.Structured.StockCalls!=0||r.Structured.LiveErrorReads!=1||len(r.Structured.ReturnBlocks)!=4||len(ir.Loops)!=1||ir.Loops[0].NaturalTail!=0||len(ir.Loops[0].ContinueBlocks)!=2||len(ir.Loops[0].BreakBlocks)!=0||ir.Loops[0].BreakFlagSymbol!=0||len(ir.BytesEqualCalls)!=0||r.Structured.Instructions!=ir.Instructions||r.Structured.Terminators!=ir.Blocks||
 r.Structured.ProviderAuthority||r.Structured.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact structured counted tuple fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{byName[row.GoType]=row}
 rec,payload:=byName["example.test/base.Probe"],byName["example.test/base.Payload"]
 if len(byName)!=2||rec.Disposition!="complete_checked_data_record"||payload.Disposition!="complete_checked_data_record"||len(rec.Fields)!=2||len(payload.Fields)!=2||rec.Fields[0].GoName!="payload"||rec.Fields[1].RustType!="u16"||payload.Fields[0].RustType!="u64"||payload.Fields[1].RustType!="crate::go_memory::Slice<u8>"{t.Fatal("exact complete unused receiver logical records",rec,payload)}
 for _,v:=range []typedIRFocusedRootCutRecord{rec,payload}{for j,field:=range v.Fields{if field.Ordinal!=j||field.Disposition!="complete_checked_data"||field.RustName==""{t.Fatal("exact complete field row",field)}}}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||!abi(r.Params,"u16","u16","u16","u64")||!abi(r.Results,"u16","bool",errType){t.Fatal("exact structured counted tuple ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[1].RustName,"@OUTER@",rec.Fields[0].RustName,"@PAYLOAD@",payload.RustName,"@MARK@",payload.Fields[0].RustName,"@RAW@",payload.Fields[1].RustName}
 if len(r.Cuts)!=1||len(r.ErrorReadCuts)!=1{t.Fatal("exact continue-only caller cuts and live error")}
 cut:=r.Cuts[0]
 if cut.Declaration.Function!="sample"||cut.Calls!=1||!cut.NeedsIndependentImplementation||cut.Receiver!=nil||!abi(cut.Params,"u16","u16","u64","u64")||!abi(cut.Results,"u64"){t.Fatal("exact checked scalar sample cut",cut)}
 subs=append(subs,"@SAMPLE@",cut.RustName)
 read:=r.ErrorReadCuts[0];if read.Calls!=1||read.Result.RustType!=errType||!read.NeedsIndependentImplementation||read.Declaration.Name!="Bad"{t.Fatal("exact live Error ABI",read)};subs=append(subs,"@BAD@",read.RustName)
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 // A receiverless traced cut does not manufacture a callable asset.
 // The existing receiverful structured fixture independently retains
 // its mandatory actual callable module and native/D/R proof.
 lexical,e:=typedIRRustCodeOnly(r.Rust+r.TypesRust+r.CutTraitRust);if e!=nil||strings.Contains(lexical,"go_callable")||files["go_callable.rs"]!=nil{t.Fatal("unexpected actual callable authority in receiverless root",e)}
 seenAssets:=map[string]bool{}
 for _,asset:=range r.RuntimeAssets{
  data:=files[asset.Path];if data==nil||seenAssets[asset.Path]||asset.SHA256!=externalSHA(data)||strings.Contains(string(data),"go_callable"){t.Fatal("different exact receiverless caller runtime asset",asset.Path)}
  seenAssets[asset.Path]=true
 }
 if len(seenAssets)!=len(r.CallerRuntimeSources){t.Fatal("different caller runtime source/asset roster")}
 for _,asset:=range r.CallerRuntimeSources{if !seenAssets[asset.Path]{t.Fatal("unjoined caller runtime source",asset.Path)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRUnusedReceiverNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact structured-continue-tuple driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-unused-receiver");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRUnusedReceiverNeutralSource),"cmd/neutral/main.go":[]byte(typedIRUnusedReceiverNeutralNative)},nil,[]string{"unused-receiver"},map[string]string{"unused-receiver":typedIRUnusedReceiverNeutralExpected})
 q.runFragment(t,"unused-receiver",files)
}





func TestTypedIRUnusedReceiverCopiedPhysical(t *testing.T){
 // Independently reconstruct an ordinary checked method before copying
 // its physical storage/use metadata. No private fragment test stub.
 for _,used:=range []bool{false,true}{
  body:="return x"
  if used{body="return x+p.mode"}
  source:="package main\ntype Payload struct{mark uint64;raw []byte}\ntype Probe struct{payload Payload;mode uint16}\nfunc(p *Probe)Scan(x uint16)uint16{"+body+"}\nfunc main(){var p Probe;println(p.Scan(1))}"
  p:=diagnosticCheckedCommand(t,source)
  b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
  if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
  if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
  var f *IRFunction
  for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Scan"{if f!=nil{t.Fatal("ambiguous checked method")};f=candidate}}
  if f==nil||f.Decl==nil{t.Fatal("missing exact ordinary checked method")}
  info:=p.SourcePackage(f.Package).Info
  prove:=func()IRTypeID{return typedIRFocusedRootCutUnusedReceiver(p,b,f,info)}
  actual:=prove()
  if used{if actual!=0{t.Fatal("source receiver use obtained unused receiver eligibility")};continue}
  if actual==0{t.Fatal("exact unused ordinary receiver not eligible")}
  sym:=p.Symbols[f.Receiver]
  origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("actual method origin")}
  recv:=origin.Type().(*types.Signature).Recv()
  // An ordinary-valid extra receiver place is not part of the original
  // unused source/physical receipt.
  oldPlaces:=append([]IRPlace(nil),f.Places...)
  f.Places=append(f.Places,IRPlace{ID:IRPlaceID(len(f.Places)),Kind:IRPlaceSymbol,Symbol:f.Receiver,Type:sym.Type,Span:sym.Span})
  ordinary:=verifyTypedIRFunction(p,f);rejected:=prove()
  f.Places=oldPlaces
  if ordinary!=nil||rejected!=0||prove()!=actual||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied receiver storage: %v / %d",ordinary,rejected)}
  // Keep the actual physical frame unchanged while copying stale
  // checked-local custody. A same-object alternate interner slot
  // cannot substitute for the canonical receiver binding.
  oldSymbols:=append([]IRSymbol(nil),p.Symbols...)
  copied:=sym;copied.ID=IRSymbolID(len(p.Symbols));p.Symbols=append(p.Symbols,copied)
  b.locals[f.Instance][recv]=copied.ID
  ordinary=verifyTypedIRFunction(p,f);rejected=prove()
  b.locals[f.Instance][recv]=sym.ID;p.Symbols=oldSymbols
  if ordinary!=nil||rejected!=0||prove()!=actual||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied receiver binding: %v / %d",ordinary,rejected)}
 }
}
