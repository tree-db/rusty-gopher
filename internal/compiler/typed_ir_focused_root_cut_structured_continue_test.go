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
const typedIRStructuredContinueNeutralSource=`package base
import("errors";"fmt")
var Bad=errors.New("bad")
type Fault struct{}
func(*Fault)Error()string{return "typed"}
var Typed *Fault
var Trace []string
type Probe struct{mode uint16}
func New(mode uint16)*Probe{return &Probe{mode:mode}}
func(p *Probe)sample(i uint16,state,matched uint64)uint64{
 Trace=append(Trace,fmt.Sprintf("%d:%d:%d",i,state,matched))
 if p.mode==1{return 0}
 return uint64(i)*2+10
}
func(p *Probe)Scan(start,end uint16,target uint64)(uint16,bool,error){
 state:=uint64(0)
 matched:=uint64(0)
 for idx:=start+1;idx<end;idx++{
  v:=p.sample(idx,state,matched)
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
func Run(){var p Probe;_,_,_=p.Scan(0,0,0)}
`
const typedIRStructuredContinueNeutralNative=`package main
import("example.test/base";"fmt";"strings")
func main(){
 for _,c:=range []struct{label string;mode,start,end uint16;target uint64}{
 {"empty",0,2,2,99},{"found",0,0,4,14},{"before",0,0,4,13},{"miss",0,0,4,99},
 {"bad",1,0,4,99},{"typed-live",1,0,4,99},{"wrap",0,65535,3,99},
 }{
 base.Trace=nil;saved:=base.Bad
 if c.label=="typed-live"{base.Bad=base.Typed}
 i,found,e:=base.New(c.mode).Scan(c.start,c.end,c.target);base.Bad=saved
 k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad";case base.Typed:k="typed"}
 fmt.Printf("%s|%d|%t|%s|%s\n",c.label,i,found,k,strings.Join(base.Trace,","))
 }
}
`
const typedIRStructuredContinueNeutralExpected=`empty|2|false|nil|
found|2|true|nil|1:0:0,2:1:2
before|2|false|nil|1:0:0,2:1:1
miss|4|false|nil|1:0:0,2:1:2,3:2:4
bad|0|false|bad|1:0:0
typed-live|0|false|typed|1:0:0
wrap|3|false|nil|0:0:0,1:1:2,2:2:4
`
const typedIRStructuredContinueNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_cut_abi;
@RUNTIME@
mod root;
use go_memory::Ptr;
use go_memory_types::@PROBE@ as Probe;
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
 fn @SAMPLE@(receiver:Ptr<Probe>,i:u16,state:u64,matched:u64)->u64{
 TRACE.with(|x|x.borrow_mut().push(format!("{}:{}:{}",i,state,matched)));
 if receiver.deref_place().load().@MODE@==1{0}else{i as u64*2+10}
 }
}
fn main(){
 for(label,mode,start,end,target) in [
 ("empty",0,2,2,99),("found",0,0,4,14),("before",0,0,4,13),("miss",0,0,4,99),
 ("bad",1,0,4,99),("typed-live",1,0,4,99),("wrap",0,65535,3,99)]{
 TRACE.with(|x|x.borrow_mut().clear());LIVE.with(|x|x.set(label=="typed-live"));
 let probe=Ptr::new(Probe{@MODE@:mode});
 let(i,found,e)=root::@ROOT@::<Cuts>(probe,start,end,target);
 let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{"unknown"};
 println!("{}|{}|{}|{}|{}",label,i,found,k,TRACE.with(|x|x.borrow().join(",")));
 }
}
`
const typedIRStructuredContinueNeutralRoot="go.method/v1:example.test/base#Probe.Scan"
func TestTypedIRPrivateRootCutStructuredContinueNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRStructuredContinueNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRStructuredContinueNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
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
 if ir.Status!="local_ir_checked"||ir.Root!=typedIRStructuredContinueNeutralRoot{t.Fatalf("structured local IR: status=%q failure=%q",ir.Status,ir.Failure)}
 if ir.Fragment==nil{t.Fatal("missing neutral structured fragment receipt")}
 if ir.Fragment.Status!="fragment_rendered"{t.Fatalf("structured fragment: status=%q failure=%q",ir.Fragment.Status,ir.Fragment.Failure)}
 r:=ir.Fragment
 if r.Structured==nil||ir.Structured==nil||r.Structured.DirectCuts!=1||r.Structured.StockCalls!=0||r.Structured.LiveErrorReads!=1||len(r.Structured.ReturnBlocks)!=4||len(ir.Loops)!=1||ir.Loops[0].NaturalTail!=0||len(ir.Loops[0].ContinueBlocks)!=2||len(ir.Loops[0].BreakBlocks)!=0||ir.Loops[0].BreakFlagSymbol!=0||len(ir.BytesEqualCalls)!=0||r.Structured.Instructions!=ir.Instructions||r.Structured.Terminators!=ir.Blocks||
 r.Structured.ProviderAuthority||r.Structured.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact structured counted tuple fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if row.GoType=="example.test/base.Probe"{byName[row.GoType]=row}}
 rec:=byName["example.test/base.Probe"];if len(byName)!=1||len(rec.Fields)!=1||rec.Fields[0].Ordinal!=0||rec.Fields[0].RustType!="u16"||rec.Fields[0].RustName==""{t.Fatal("exact complete Probe field",rec)}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||!abi(r.Params,"u16","u16","u64")||!abi(r.Results,"u16","bool",errType){t.Fatal("exact structured counted tuple ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[0].RustName}
 if len(r.Cuts)!=1||len(r.ErrorReadCuts)!=1{t.Fatal("exact continue-only caller cuts and live error")}
 cut:=r.Cuts[0]
 if cut.Declaration.Function!="sample"||cut.Calls!=1||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr||!abi(cut.Params,"u16","u64","u64")||!abi(cut.Results,"u64"){t.Fatal("exact checked scalar sample cut",cut)}
 subs=append(subs,"@SAMPLE@",cut.RustName)
 read:=r.ErrorReadCuts[0];if read.Calls!=1||read.Result.RustType!=errType||!read.NeedsIndependentImplementation||read.Declaration.Name!="Bad"{t.Fatal("exact live Error ABI",read)};subs=append(subs,"@BAD@",read.RustName)
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRStructuredContinueNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact structured-continue-tuple driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-structured-continue-tuple");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRStructuredContinueNeutralSource),"cmd/neutral/main.go":[]byte(typedIRStructuredContinueNeutralNative)},nil,[]string{"structured-continue-tuple"},map[string]string{"structured-continue-tuple":typedIRStructuredContinueNeutralExpected})
 q.runFragment(t,"structured-continue-tuple",files)
}




func TestTypedIRStructuredNestedContinueCopiedPhysical(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 // Independent ordinary graph, preserving the exact checked neutral
 // structured loop body while leaving the explicit sample body inert.
 source:="package main\nvar Bad error\ntype Probe struct{}\nfunc(p *Probe)sample(i uint16,state,matched uint64)uint64{return uint64(i)*2+10}\n"+typedIRStructuredContinueNeutralSource[strings.Index(typedIRStructuredContinueNeutralSource,"func(p *Probe)Scan"):strings.Index(typedIRStructuredContinueNeutralSource,"func Run")]+"func main(){var p Probe;_,_,_=p.Scan(0,0,0)}"
 p:=diagnosticCheckedCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Scan"{if f!=nil{t.Fatal("ambiguous checked ordinary root")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("exact actual ordinary checked method")}
 info:=p.SourcePackage(f.Package).Info;origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("exact actual checked method object")}
 sig:=origin.Type().(*types.Signature)
 sources,e:=typedIRArchiveRootCutLoopSources(f.Decl,info,true,true);if e!=nil||len(sources)!=1{t.Fatal("exact checked continuation source roster",e)}
 points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
  out:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
  return out
 }
 proveLoop:=func()(*typedIRArchiveRootCutLoopPhysical,error){return typedIRArchiveRootCutLoopsPhysical(p,b,f,info,sources,points(),&typedIRArchiveFocusBudget{})}
 physical,e:=proveLoop()
 if e!=nil||len(physical.rows)!=1{t.Fatal("actual ordinary structured continue loop receipt",e)}
 row:=physical.rows[0]
 if row.NaturalTail!=0||len(row.ContinueBlocks)!=2||len(row.BreakBlocks)!=0||row.BreakFlagSymbol!=0{t.Fatal("exact terminal continue-only physical loop",row)}
 // Retarget one actual source continue from the verified latch to
 // the independently meaningful loop exit. Ordinary IR still valid.
 ct:=&f.Blocks[row.ContinueBlocks[0]].Term;targets:=append([]IRBlockID(nil),ct.Targets...)
 ct.Targets=[]IRBlockID{row.Exit};ordinary:=verifyTypedIRFunction(p,f);_,rejected:=proveLoop();ct.Targets=targets;_,again:=proveLoop()
 if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact source continue and natural loop tail/closed region")||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied continue destination: %v / %v / %v",ordinary,rejected,again)}
 var state,matched *ast.AssignStmt
 ast.Inspect(f.Body,func(n ast.Node)bool{
  a,ok:=n.(*ast.AssignStmt);if !ok||a.Tok!=token.ADD_ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
  name,ok:=a.Lhs[0].(*ast.Ident);if !ok{return false}
  tv:=info.Types[a.Rhs[0]]
  if name.Name=="state"{if state!=nil{t.Fatal("ambiguous state source")};state=a}
  if name.Name=="matched"&&tv.Value!=nil&&tv.Value.ExactString()=="2"{if matched!=nil{t.Fatal("ambiguous nested state source")};matched=a}
  return true
 })
 if state==nil||matched==nil{t.Fatal("actual nested continue state updates")}
 var stateValue IRValueID;var storeBlock IRBlockID;storeAt:=-1
 for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
  if op.Op==IRBinary&&op.Token==token.ADD&&op.Span==p.SpanNode(state){if stateValue!=0||len(op.Results)!=1{t.Fatal("ambiguous earlier state result")};stateValue=op.Results[0]}
  if op.Op==IRStore&&op.Span==p.SpanNode(matched){if storeAt>=0{t.Fatal("ambiguous actual nested state store")};storeBlock,storeAt=block.ID,i}
 }}
 if stateValue==0||storeAt<3{t.Fatal("missing actual nested state store")}
 frame:=&f.Blocks[storeBlock];calc:=&frame.Instrs[storeAt-1];st:=&frame.Instrs[storeAt]
 if calc.Op!=IRBinary||len(calc.Inputs)!=2||len(st.Places)!=1||f.Values[calc.Inputs[0]].Type!=f.Values[stateValue].Type{t.Fatal("exact same-typed nested state producer")}
 // The exact ordinary RHS-start is verified separately by the new
 // statement cursor, not inferred from the source name.
 rhs:=points()[calc.Inputs[1]]
 if rhs.block!=storeBlock||rhs.index!=storeAt-3{t.Fatal("exact actual nested compound RHS coordinate")}
 start:=typedIRRootBooleanPoint{rhs.block,rhs.index}
 proveState:=func()error{
  q,e:=typedIRNewRootBooleanProof(p,b,f,info,points(),nil);if e!=nil{return e}
  r:=&typedIRRootStructuredProof{q:q,sig:sig,placeUses:map[IRPlaceID]bool{}}
  end,e:=r.assignment(matched,start)
  if e!=nil{return e};if end.block!=storeBlock||end.index!=storeAt+1{return r.fail("exact nested state updated continuation")};return nil
 }
 if e=proveState();e!=nil{t.Fatal("actual exact nested continue state assignment",e)}
 saved:=append([]IRValueID(nil),calc.Inputs...)
 // Earlier state computation dominates this nested true arm and has
 // the identical uint64 carrier. It is not the original matched load.
 calc.Inputs=[]IRValueID{stateValue,saved[1]}
 ordinary=verifyTypedIRFunction(p,f);rejected=proveState();calc.Inputs=saved;again=proveState()
 if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact RHS-before-read compound assignment and original store")||again!=nil||verifyTypedIRFunction(p,f)!=nil{
  t.Fatalf("ordinary-valid stale same-type state substituted before continue: %v / %v / %v",ordinary,rejected,again)
 }
}
