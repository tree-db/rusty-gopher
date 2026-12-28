package compiler

import(
 "encoding/json"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRIterationNeutralSource=`package base
import "errors"
var Bad=errors.New("bad")
var Other=errors.New("other")
var CutFail=errors.New("cut")
type Fault struct{n int}
func(*Fault)Error()string{return "same"}
var Stop=&Fault{1}
var Typed *Fault
type Item struct{Offset uint64;Length uint32}
type Probe struct{data []byte;count uint16;mode uint32}
func New(data []byte,count uint16,mode uint32)*Probe{return &Probe{data:data,count:count,mode:mode}}
func(p *Probe) check()error{if p.mode==3{return CutFail};return nil}
func(p *Probe) item(i uint16,flag byte)(Item,byte,error){if p.mode==4&&i==2{return Item{},0,CutFail};return Item{uint64(i),uint32(flag)},flag,nil}
func(p *Probe) Walk(fn func(Item)error)error{
 if p.mode==1{return Bad}
 if p.mode==2{return Other}
 if err:=p.check();err!=nil{return err}
 data:=p.data
 for i,flag:=range data{
  if flag&1==0{continue}
  ptr,_,err:=p.item(uint16(i),flag)
  if err!=nil{return err}
  if err:=fn(ptr);err!=nil{return err}
 }
 count:=p.count
 for i:=uint16(0);i<count;i++{
  if i==1{continue}
  ptr,_,err:=p.item(i,byte(i))
  if err!=nil{return err}
  if err:=fn(ptr);err!=nil{return err}
 }
 return nil
}
func Run(){var p Probe;_ = p.Walk(nil)}
`
const typedIRIterationNeutralNative=`package main
import("example.test/base";"fmt";"strings")
func main(){
 for _,c:=range []struct{label string;data []byte;count uint16;mode uint32;cb int}{
 {"nil",nil,0,0,0},{"empty",[]byte{},0,0,0},{"range",[]byte{1,2,3},0,0,1},{"count",nil,4,0,1},
 {"both",[]byte{1,2,3},4,0,1},{"bad",[]byte{1},4,1,1},{"bad-live",[]byte{1},4,1,1},{"other",[]byte{1},4,2,1},{"check",[]byte{1},4,3,1},
 {"range-cut",[]byte{1,2,3},4,4,1},{"count-cut",nil,4,4,1},{"stop",[]byte{1,2,3},4,0,2},
 {"typed",nil,4,0,3},{"mutate",[]byte{1,2,0},0,0,4},
 }{
  hits:=[]string{};var fn func(base.Item)error
  if c.cb!=0{fn=func(x base.Item)error{
    hits=append(hits,fmt.Sprintf("%d:%d",x.Offset,x.Length))
    switch c.cb{case 2:return base.Stop;case 3:return base.Typed;case 4:if x.Offset==0{c.data[2]=5}}
    return nil
  }}
  saved:=base.Bad;if c.label=="bad-live"{base.Bad=base.Other}
  e:=base.New(c.data,c.count,c.mode).Walk(fn);base.Bad=saved
  k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad";case base.Other:k="other";case base.CutFail:k="cut";case base.Stop:k="stop";case base.Typed:k="typed"}
  fmt.Printf("%s|%s|%s\n",c.label,k,strings.Join(hits,","))
 }
}
`
const typedIRIterationNeutralExpected=`nil|nil|
empty|nil|
range|nil|0:1,2:3
count|nil|0:0,2:2,3:3
both|nil|0:1,2:3,0:0,2:2,3:3
bad|bad|
bad-live|other|
other|other|
check|cut|
range-cut|cut|0:1
count-cut|cut|0:0
stop|stop|0:1
typed|typed|0:0
mutate|nil|0:1,2:5
`
const typedIRIterationNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_cut_abi;
@RUNTIME@
mod root;
use go_memory::{Slice,Ptr};
use go_memory_types::{@PROBE@ as Probe,@ITEM@ as Item};
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::{Cell,RefCell},rc::Rc};
type Marker=Option<Rc<u8>>;
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55124401),name:"neutral error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55124402);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"same".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static BAD:InterfaceValue=marker(Some(Rc::new(1)));
 static BAD_LIVE:Cell<bool>=Cell::new(false);
 static OTHER:InterfaceValue=marker(Some(Rc::new(2)));
 static CUT:InterfaceValue=marker(Some(Rc::new(3)));
 static STOP:InterfaceValue=marker(Some(Rc::new(4)));
 static TYPED:InterfaceValue=marker(None);
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @BAD@()->InterfaceValue{if BAD_LIVE.with(Cell::get){OTHER.with(Clone::clone)}else{BAD.with(Clone::clone)}}
 fn @OTHER@()->InterfaceValue{OTHER.with(Clone::clone)}
 fn @CHECK@(receiver:Ptr<Probe>)->InterfaceValue{
  if receiver.deref_place().load().@MODE@==3{CUT.with(Clone::clone)}else{InterfaceValue::nil()}
 }
 fn @ITEMCUT@(receiver:Ptr<Probe>,i:u16,flag:u8)->(Item,u8,InterfaceValue){
  if receiver.deref_place().load().@MODE@==4&&i==2{return(Item::default(),0,CUT.with(Clone::clone))}
  (Item{@OFFSET@:i as u64,@LENGTH@:flag as u32},flag,InterfaceValue::nil())
 }
}
fn main(){
 for(label,data,count,mode,cb) in [
 ("nil",None,0,0,0),("empty",Some(vec![]),0,0,0),("range",Some(vec![1,2,3]),0,0,1),("count",None,4,0,1),
 ("both",Some(vec![1,2,3]),4,0,1),("bad",Some(vec![1]),4,1,1),("bad-live",Some(vec![1]),4,1,1),("other",Some(vec![1]),4,2,1),("check",Some(vec![1]),4,3,1),
 ("range-cut",Some(vec![1,2,3]),4,4,1),("count-cut",None,4,4,1),("stop",Some(vec![1,2,3]),4,0,2),("typed",None,4,0,3),("mutate",Some(vec![1,2,0]),0,0,4)]{
 let data=data.map(Slice::literal).unwrap_or_default();
 let probe=Ptr::new(Probe{@DATA@:data.clone(),@COUNT@:count,@MODE@:mode});
 let hits=Rc::new(RefCell::new(Vec::<String>::new()));
 let (h,d)=(hits.clone(),data.clone());
 let f=if cb==0{go_callable::Func::default()}else{go_callable::Func::new(move |(x,):(Item,)|{
 h.borrow_mut().push(format!("{}:{}",x.@OFFSET@,x.@LENGTH@));
 match cb{2=>STOP.with(Clone::clone),3=>TYPED.with(Clone::clone),4=>{if x.@OFFSET@==0{d.set(2,5)}InterfaceValue::nil()},_=>InterfaceValue::nil()}
 })};
 BAD_LIVE.with(|x|x.set(label=="bad-live"));
 let e=root::@ROOT@::<Cuts>(probe,f);
 let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else if OTHER.with(|x|e.go_equal(x).unwrap()){"other"}else if CUT.with(|x|e.go_equal(x).unwrap()){"cut"}else if STOP.with(|x|e.go_equal(x).unwrap()){"stop"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{"unknown"};
 println!("{}|{}|{}",label,k,hits.borrow().join(","));
 }
}
`
const typedIRIterationNeutralRoot="go.method/v1:example.test/base#Probe.Walk"
func TestTypedIRPrivateRootCutIterationNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRIterationNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRIterationNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact iteration source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private iteration emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different exact actual private route")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
 if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=typedIRIterationNeutralRoot||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"{t.Fatalf("iteration source/emission refused: %+v",ir)}
 r:=ir.Fragment
 if r.Iteration==nil||len(r.Iteration.Loops)!=2||len(r.Iteration.Callbacks)!=2||len(r.Iteration.SameOwnerErrorReads)!=2||len(r.Iteration.CutErrorGuards)!=3||
 !r.Iteration.CallerOwnsCallbacks||!r.Iteration.CallerOwnsLiveErrors||r.Iteration.ProviderAuthority||r.Iteration.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact iteration fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if strings.HasPrefix(row.GoType,"example.test/base."){byName[strings.TrimPrefix(row.GoType,"example.test/base.")]=row}}
 if len(byName)!=2{t.Fatal("exact projected iteration records",byName)}
 field:=func(n string,j int,want string)string{rec:=byName[n];if j>=len(rec.Fields)||rec.Fields[j].RustType!=want||rec.Fields[j].Ordinal!=j||rec.Fields[j].RustName==""{t.Fatal("different actual projected field",rec)};return rec.Fields[j].RustName}
 nominal:=func(n string)string{return "crate::go_memory_types::"+byName[n].RustName}
 ptr:="crate::go_memory::Ptr<"+nominal("Probe")+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||len(r.Params)!=1||!strings.Contains(r.Params[0].RustType,"go_callable::Func<")||!abi(r.Results,errType){t.Fatal("exact iteration ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",byName["Probe"].RustName,"@ITEM@",byName["Item"].RustName,"@DATA@",field("Probe",0,"crate::go_memory::Slice<u8>"),"@COUNT@",field("Probe",1,"u16"),"@MODE@",field("Probe",2,"u32"),"@OFFSET@",field("Item",0,"u64"),"@LENGTH@",field("Item",1,"u32")}
 seen:=map[string]bool{}
 for _,cut:=range r.Cuts{
  n:=cut.Declaration.Function;if seen[n]||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr{t.Fatal("exact checked iteration cut",cut)};seen[n]=true
  switch n{
  case "check":if cut.Calls!=1||!abi(cut.Params)||!abi(cut.Results,errType){t.Fatal("exact check ABI",cut)};subs=append(subs,"@CHECK@",cut.RustName)
  case "item":if cut.Calls!=2||!abi(cut.Params,"u16","u8")||!abi(cut.Results,nominal("Item"),"u8",errType){t.Fatal("exact tuple ABI",cut)};subs=append(subs,"@ITEMCUT@",cut.RustName)
  default:t.Fatal("unknown iteration cut",cut)
  }
 }
 if len(seen)!=2||len(r.ErrorReadCuts)!=2{t.Fatal("complete iteration cuts")}
 for _,read:=range r.ErrorReadCuts{if read.Calls!=1||read.Result.RustType!=errType||!read.NeedsIndependentImplementation{t.Fatal("exact live error ABI",read)};switch read.Declaration.Name{case "Bad":subs=append(subs,"@BAD@",read.RustName);case "Other":subs=append(subs,"@OTHER@",read.RustName);default:t.Fatal("unknown live error",read)}}
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRIterationNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact iteration driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-iteration");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRIterationNeutralSource),"cmd/neutral/main.go":[]byte(typedIRIterationNeutralNative)},nil,[]string{"iteration"},map[string]string{"iteration":typedIRIterationNeutralExpected})
 q.runFragment(t,"iteration",files)
}

func TestTypedIRPrivateRootCutIterationDirectErrorCopies(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 p:=diagnosticCheckedCommand(t,`package main
type Probe struct{}
func(p *Probe) cut()(uint16,uint16,error){return 2,3,nil}
func(p *Probe) Walk()error{v,_,err:=p.cut();if err!=nil{return err};_ = v;return nil}
func main(){var p Probe;_ = p.Walk()}
`)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Walk"{if f!=nil{t.Fatal("ambiguous ordinary iteration root")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("missing ordinary iteration root")}
 info:=p.SourcePackage(f.Package).Info
 var call *ast.CallExpr;var target *types.Func
 ast.Inspect(f.Body,func(n ast.Node)bool{c,ok:=n.(*ast.CallExpr);if !ok{return true};sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok||sel.Sel.Name!="cut"{return true};if call!=nil{t.Fatal("ambiguous actual cut")};call=c;target,_=info.Uses[sel.Sel].(*types.Func);return true})
 if call==nil||target==nil{t.Fatal("missing exact checked ordinary direct cut")}
 var row typedIRArchiveRootCutIRCallRow
 for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{if op.Op==IRCall&&op.Span==p.SpanNode(call){if row.Block!=0{t.Fatal("ambiguous ordinary call")};row=typedIRArchiveRootCutIRCallRow{Block:block.ID,Instruction:at,Results:op.Results}}}}
 if row.Block==0||len(row.Results)!=3{t.Fatal("exact physical ordinary tuple",row)}
 parents:=typedIRArchiveRootCutParents(f.Body)
 prove:=func()(typedIRFocusedRootCutIterationErrorGuard,error){return typedIRFocusedRootCutIterationCutError(p,binding,f,info,parents,call,target.Type().(*types.Signature),row,typedIRArchiveRootCutCallbackValueUses(f))}
 proof,e:=prove();if e!=nil{t.Fatal("actual direct-cut tuple/guard proof",e)}
 check:=func(label string,change,restore func(),reason string){
  change();ordinary:=verifyTypedIR(p);_,reject:=prove();restore();_,again:=prove()
  if ordinary!=nil||reject==nil||!strings.Contains(reject.Error(),reason)||again!=nil||verifyTypedIR(p)!=nil{t.Fatalf("%s copied ordinary-valid contradiction not denied/restored: %v / %v / %v",label,ordinary,reject,again)}
 }
 frame:=&f.Blocks[row.Block]
 valueStore:=&frame.Instrs[proof.ErrorStoreInstruction-1];prior:=*valueStore
 check("discarded same-typed tuple value substituted",func(){copy:=typedIRRecoverCopiedInstruction(prior);copy.Inputs[0]=row.Results[1];*valueStore=copy},func(){*valueStore=prior},"exact checked tuple destination object/result")
 pred:=&frame.Instrs[proof.GuardInstruction];oldToken:=pred.Token
 if oldToken!=token.NEQ{t.Fatal("exact canonical original error predicate")}
 check("changed nil predicate",func(){pred.Token=token.EQL},func(){pred.Token=oldToken},"exact direct-cut nil predicate and branch")
 targets:=append([]IRBlockID(nil),frame.Term.Targets...)
 check("changed early return branch",func(){frame.Term.Targets=[]IRBlockID{targets[1],targets[0]}},func(){frame.Term.Targets=targets},"exact direct-cut false continuation")
}
