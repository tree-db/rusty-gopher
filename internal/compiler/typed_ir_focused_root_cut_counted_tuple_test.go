package compiler

import(
 "encoding/json"
 "go/ast"
 "go/constant"
 "go/types"
 "go/token"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRCountedTupleNeutralSource=`package base
import "errors"
var Bad=errors.New("bad")
type Fault struct{}
func(*Fault)Error()string{return "typed"}
var Typed *Fault
var Trace []uint16
var Fallbacks int
type Probe struct{mode uint16}
func New(mode uint16)*Probe{return &Probe{mode:mode}}
func(p *Probe)sample(i uint16)uint64{
 Trace=append(Trace,i)
 if p.mode==1{return 0}
 if p.mode==2||p.mode==3{return 1}
 return uint64(i)*2+10
}
func(p *Probe)fallback(start,end uint16,target uint64)(uint16,bool,error){
 Fallbacks++
 if p.mode==3{return start,false,Typed}
 return end-1,true,nil
}
func(p *Probe)Seek(start,end uint16,target uint64)(uint16,bool,error){
 fastOK:=true
 for idx:=start+1;idx<end;idx++{
  current:=p.sample(idx)
  if current==0{return 0,false,Bad}
  if current==1{fastOK=false;break}
  if current>=target{return idx,current==target,nil}
 }
 if fastOK{return end,false,nil}
 return p.fallback(start,end,target)
}
func Run(){var p Probe;_,_,_=p.Seek(0,0,0)}
`
const typedIRCountedTupleNeutralNative=`package main
import("example.test/base";"fmt";"strings")
func main(){
 for _,c:=range []struct{label string;mode,start,end uint16;target uint64}{
 {"empty",0,5,6,99},{"found",0,0,4,14},{"before",0,0,4,13},{"miss",0,0,4,99},
 {"bad",1,0,4,99},{"break",2,0,4,99},{"typed",3,0,4,99},{"wrap",0,65535,3,99},
 }{
 base.Trace=nil;base.Fallbacks=0
 i,found,e:=base.New(c.mode).Seek(c.start,c.end,c.target)
 k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad";case base.Typed:k="typed"}
 var trace []string;for _,x:=range base.Trace{trace=append(trace,fmt.Sprint(x))}
 fmt.Printf("%s|%d|%t|%s|%s|%d\n",c.label,i,found,k,strings.Join(trace,","),base.Fallbacks)
 }
}
`
const typedIRCountedTupleNeutralExpected=`empty|6|false|nil||0
found|2|true|nil|1,2|0
before|2|false|nil|1,2|0
miss|4|false|nil|1,2,3|0
bad|0|false|bad|1|0
break|3|true|nil|1|1
typed|0|false|typed|1|1
wrap|3|false|nil|0,1,2|0
`
const typedIRCountedTupleNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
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
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55124411),name:"neutral error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55124412);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"typed".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static BAD:InterfaceValue=marker(Some(Rc::new(1)));
 static TYPED:InterfaceValue=marker(None);
 static TRACE:RefCell<Vec<String>>=RefCell::new(Vec::new());
 static FALLBACKS:Cell<u32>=Cell::new(0);
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @BAD@()->InterfaceValue{BAD.with(Clone::clone)}
 fn @SAMPLE@(receiver:Ptr<Probe>,i:u16)->u64{
 TRACE.with(|x|x.borrow_mut().push(i.to_string()));
 match receiver.deref_place().load().@MODE@{1=>0,2|3=>1,_=>i as u64*2+10}
 }
 fn @FALLBACK@(receiver:Ptr<Probe>,start:u16,end:u16,_target:u64)->(u16,bool,InterfaceValue){
 FALLBACKS.with(|x|x.set(x.get()+1));
 if receiver.deref_place().load().@MODE@==3{(start,false,TYPED.with(Clone::clone))}else{(end-1,true,InterfaceValue::nil())}
 }
}
fn main(){
 for(label,mode,start,end,target) in [
 ("empty",0,5,6,99),("found",0,0,4,14),("before",0,0,4,13),("miss",0,0,4,99),
 ("bad",1,0,4,99),("break",2,0,4,99),("typed",3,0,4,99),("wrap",0,65535,3,99)]{
 TRACE.with(|x|x.borrow_mut().clear());FALLBACKS.with(|x|x.set(0));
 let probe=Ptr::new(Probe{@MODE@:mode});
 let(i,found,e)=root::@ROOT@::<Cuts>(probe,start,end,target);
 let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{"unknown"};
 println!("{}|{}|{}|{}|{}|{}",label,i,found,k,TRACE.with(|x|x.borrow().join(",")),FALLBACKS.with(Cell::get));
 }
}
`
const typedIRCountedTupleNeutralRoot="go.method/v1:example.test/base#Probe.Seek"
func TestTypedIRPrivateRootCutCountedTupleNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRCountedTupleNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRCountedTupleNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact counted tuple source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private counted tuple emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different exact actual private route")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
 if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=typedIRCountedTupleNeutralRoot||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"{t.Fatalf("counted tuple source/emission refused: %+v",ir)}
 r:=ir.Fragment
 if r.CountedTuple==nil||len(r.CountedTuple.Loops)!=1||r.CountedTuple.Loops[0].Kind!="unsigned_count_tuple"||len(r.CountedTuple.Loops[0].BreakBlocks)!=1||len(r.CountedTuple.SameOwnerErrorReads)!=1||len(r.CountedTuple.Returns)!=4||
 !r.CountedTuple.CallerOwnsCutResults||!r.CountedTuple.CallerOwnsLiveErrors||r.CountedTuple.ProviderAuthority||r.CountedTuple.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact counted tuple fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if row.GoType=="example.test/base.Probe"{byName[row.GoType]=row}}
 rec:=byName["example.test/base.Probe"];if len(byName)!=1||len(rec.Fields)!=1||rec.Fields[0].Ordinal!=0||rec.Fields[0].RustType!="u16"||rec.Fields[0].RustName==""{t.Fatal("exact complete Probe field",rec)}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||!abi(r.Params,"u16","u16","u64")||!abi(r.Results,"u16","bool",errType){t.Fatal("exact counted tuple ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[0].RustName}
 seen:=map[string]bool{}
 for _,cut:=range r.Cuts{
  n:=cut.Declaration.Function;if seen[n]||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr{t.Fatal("exact checked counted tuple cut",cut)};seen[n]=true
  switch n{
  case "sample":if cut.Calls!=1||!abi(cut.Params,"u16")||!abi(cut.Results,"u64"){t.Fatal("exact sample ABI",cut)};subs=append(subs,"@SAMPLE@",cut.RustName)
  case "fallback":if cut.Calls!=1||!abi(cut.Params,"u16","u16","u64")||!abi(cut.Results,"u16","bool",errType){t.Fatal("exact fallback ABI",cut)};subs=append(subs,"@FALLBACK@",cut.RustName)
  default:t.Fatal("unknown counted tuple cut",cut)
  }
 }
 if len(seen)!=2||len(r.ErrorReadCuts)!=1{t.Fatal("complete counted tuple cuts")}
 read:=r.ErrorReadCuts[0];if read.Calls!=1||read.Result.RustType!=errType||!read.NeedsIndependentImplementation||read.Declaration.Name!="Bad"{t.Fatal("exact live error ABI",read)};subs=append(subs,"@BAD@",read.RustName)
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRCountedTupleNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact counted-tuple driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-counted-tuple");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRCountedTupleNeutralSource),"cmd/neutral/main.go":[]byte(typedIRCountedTupleNeutralNative)},nil,[]string{"counted-tuple"},map[string]string{"counted-tuple":typedIRCountedTupleNeutralExpected})
 q.runFragment(t,"counted-tuple",files)
}


func TestTypedIRPrivateRootCutCountedTupleCopiedPhysical(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 // Independent ordinary physical fixture retains the identical loop
 // source while making both explicit cut bodies inert and importing nothing.
 source:="package main\nvar Bad error\ntype Probe struct{}\nfunc(p *Probe)sample(i uint16)uint64{return uint64(i)}\nfunc(p *Probe)fallback(start,end uint16,target uint64)(uint16,bool,error){return end,false,nil}\n"+typedIRCountedTupleNeutralSource[strings.Index(typedIRCountedTupleNeutralSource,"func(p *Probe)Seek"):strings.Index(typedIRCountedTupleNeutralSource,"func Run")]+ "func main(){var p Probe;_,_,_=p.Seek(0,0,0)}"
 p:=diagnosticCheckedCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Seek"{if f!=nil{t.Fatal("ambiguous checked root")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("missing actual counted tuple method")}
 info:=p.SourcePackage(f.Package).Info
 sources,e:=typedIRArchiveRootCutLoopSources(f.Decl,info);if e!=nil||len(sources)!=1{t.Fatal("exact checked tuple loop source",e)}
 points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
  out:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
  return out
 }
 prove:=func()(*typedIRArchiveRootCutLoopPhysical,error){return typedIRArchiveRootCutLoopsPhysical(p,b,f,info,sources,points(),&typedIRArchiveFocusBudget{})}
 physical,e:=prove();if e!=nil||len(physical.rows)!=1{t.Fatal("actual ordinary counted tuple loop receipt",e)}
 row:=physical.rows[0];if row.InitialValue==0||row.StartSymbol==0||row.BreakFlagSymbol==0||len(row.BreakBlocks)!=1{t.Fatal("exact counted tuple physical receipt",row)}
 check:=func(label string,change,restore func(),why string){
  change();ordinary:=verifyTypedIRFunction(p,f);_,rejected:=prove();restore();_,again:=prove()
  if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("%s copied ordinary-valid tuple contradiction not refused/restored: %v / %v / %v",label,ordinary,rejected,again)}
 }
 initial:=points()[row.InitialValue];if initial.op.Op!=IRBinary||initial.op.Token!=token.ADD||initial.block!=row.Preheader{t.Fatal("exact actual initial addition")}
 add:=&f.Blocks[initial.block].Instrs[initial.index];tok:=add.Token
 check("changed wrapping initial operator",func(){add.Token=token.SUB},func(){add.Token=tok},"exact checked wrapping uint16 counted start addition")
 guard:=&f.Blocks[row.BreakBlocks[0]];if len(guard.Instrs)!=2||guard.Instrs[0].Op!=IRConst||guard.Instrs[0].Constant==nil{t.Fatal("exact actual break flag assignment")}
 flag:=&guard.Instrs[0];saved:=flag.Constant
 check("changed break flag",func(){flag.Constant=constant.MakeBool(true)},func(){flag.Constant=saved},"exact source continue and natural loop tail/closed region")
 // Independent actual ordinary frame, not an archive source authority.
 // Rebuild only the physical call/read records that the return verifier
 // consumes, from checked source objects and actual verifier-valid rows.
 origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("actual checked method origin")}
 sig,ok:=origin.Type().(*types.Signature);if !ok{t.Fatal("checked method signature")}
 plan:=&typedIRArchiveFocusRootCutPlan{calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{}}
 local:=&typedIRArchiveRootCutIRReport{Loops:physical.rows}
 var bad *ast.Ident
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&id.Name=="Bad"{if bad!=nil{t.Fatal("ambiguous exact error source")};bad=id}
  call,ok:=n.(*ast.CallExpr);if !ok{return true}
  selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
  obj,ok:=info.Uses[selector.Sel].(*types.Func);if !ok{t.Fatal("exact checked cut source")}
  var target *IRFunction
  for _,x:=range p.Functions{if p.Symbols[x.Symbol].Object==obj{if target!=nil{t.Fatal("ambiguous checked cut target")};target=x}}
  if target==nil||target.Decl==nil{t.Fatal("missing ordinary checked cut declaration")}
  plan.calls[call]=typedIRArchiveRootCutCall{call:call,target:&typedIRArchiveFocusDecl{origin:obj,decl:target.Decl}}
  found:=false
  for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
   if op.Op==IRCall&&op.Span==p.SpanNode(call){
    if found||op.Callee==0||op.Symbol!=0||op.Instance!=0{t.Fatal("exact ordinary sampled method call coordinates")}
    method:=points()[op.Callee]
    sid:=method.op.Symbol
    if method.block!=block.ID||method.index>=at||method.op.Op!=IRMethodRef||sid==0||int(sid)>=len(p.Symbols)||p.Symbols[sid].Object!=obj||method.op.Instance==0||method.op.Instance!=target.Instance{t.Fatal("exact actual canonical method reference")}
    found=true;local.Calls=append(local.Calls,typedIRArchiveRootCutIRCallRow{Block:block.ID,Instruction:at,Symbol:sid,Instance:method.op.Instance,Results:op.Results})
   }
  }}
  if !found{t.Fatal("ordinary actual direct cut missing")};return true
 })
 if bad==nil||len(local.Calls)!=2{t.Fatal("actual exact error and direct cut rows")}
 obj,ok:=info.Uses[bad].(*types.Var);if !ok{t.Fatal("canonical checked live error object")}
 for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{if op.Op==IRLoad&&op.Span==p.SpanNode(bad){
  place,value,e:=typedIRArchiveRootCutSameOwnerErrorLoad(p,f,sig,typedIRArchiveRootCutSameOwnerErrorSource{expr:bad,object:obj},block.ID,at,typedIRArchiveRootCutCallbackValueUses(f),typedIRArchiveRootCutParents(f.Body))
  if e!=nil{t.Fatal("actual checked returned error load",e)}
  local.SameOwnerErrorReads=append(local.SameOwnerErrorReads,typedIRArchiveRootCutErrorReadRow{Block:block.ID,Instruction:at,Value:value,Place:place,Symbol:f.Places[place].Symbol})
 }}}
 if len(local.SameOwnerErrorReads)!=1{t.Fatal("unique actual live returned error")}
 proveReturns:=func()(*typedIRFocusedRootCutCountedTupleProof,error){return typedIRFocusedRootCutCountedTupleReturns(p,b,f,info,sig,plan,local,&typedIRArchiveFocusBudget{})}
 exact,e:=proveReturns();if e!=nil||len(exact.receipt.Returns)!=4{t.Fatal("actual independently joined tuple returns and guards",e)}
 var stored *IRPlace
 for _,row:=range local.Calls{if len(row.Results)==1{
  st:=f.Blocks[row.Block].Instrs[row.Instruction+2]
  if st.Op!=IRStore||len(st.Places)!=1{t.Fatal("missing actual sampled cut store")};stored=&f.Places[st.Places[0]]
 }}
 if stored==nil{t.Fatal("exact actual sampled cut local storage")}
 var other IRSymbolID
 for _,id:=range f.Params{if p.Symbols[id].Name=="target"&&p.Symbols[id].Type==stored.Type{other=id}}
 if other==0||other==stored.Symbol{t.Fatal("exact same-typed alternate parameter slot")}
 savedSlot:=stored.Symbol;stored.Symbol=other
 ordinaryStore:=verifyTypedIRFunction(p,f);_,rejectStore:=proveReturns();stored.Symbol=savedSlot;_,againStore:=proveReturns()
 if ordinaryStore!=nil||rejectStore==nil||!strings.Contains(rejectStore.Error(),"exact scalar sample initializer declaration and store")||againStore!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied same-type scalar sample store: %v / %v / %v",ordinaryStore,rejectStore,againStore)}
 var scalarGuard *IRInstr
 for _,block:=range f.Blocks[1:]{if block.Term.Kind==IRBranch&&len(block.Term.Inputs)==1{
  pt:=points()[block.Term.Inputs[0]]
  if pt.op.Op==IRBinary&&pt.op.Token==token.GEQ{if scalarGuard!=nil{t.Fatal("ambiguous exact early tuple guard")};scalarGuard=&f.Blocks[pt.block].Instrs[pt.index]}
 }}
 if scalarGuard==nil{t.Fatal("missing exact early scalar guard")}
 saveToken:=scalarGuard.Token;scalarGuard.Token=token.LEQ
 ordinary:=verifyTypedIRFunction(p,f);_,reject:=proveReturns();scalarGuard.Token=saveToken;_,again:=proveReturns()
 if ordinary!=nil||reject==nil||!strings.Contains(reject.Error(),"exact scalar guard operator and sampled operands")||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied scalar guard token: %v / %v / %v",ordinary,reject,again)}

}
