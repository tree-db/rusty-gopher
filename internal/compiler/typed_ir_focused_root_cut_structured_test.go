package compiler

import(
 "encoding/json"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)
const typedIRStructuredNeutralSource=`package base
import("errors";"fmt";by "bytes")
var Bad=errors.New("bad")
type Fault struct{}
func(*Fault)Error()string{return "typed"}
var Typed *Fault
var Trace []string
type Probe struct{mode uint16}
func New(mode uint16)*Probe{return &Probe{mode:mode}}
func(p *Probe)sample(a []byte,i uint16,off int)uint64{
 Trace=append(Trace,fmt.Sprintf("S%d:%d:%d",i,off,len(a)))
 if p.mode==1||p.mode==2{return 0}
 return uint64(i)*2+10
}
func(p *Probe)fallback(a,b []byte,start,end uint16,off int)(uint16,bool,error){
 Trace=append(Trace,fmt.Sprintf("F%d:%d:%d",off,len(a),len(b)))
 if p.mode==2{return start,false,Typed}
 return end-1,true,nil
}
func(p *Probe)Seek(a,b []byte,start,end uint16,limit int,target uint64)(uint16,bool,error){
 if start==end{return end,false,nil}
 size:=len(a)
 offset:=int(start)
 if offset>size{offset=0}
 common:=len(b)-1
 if common<0||common>len(a){return 0,false,Bad}
 prefix:=a[:common]
 if common>=0&&len(a)>=common&&by.Equal(prefix[:common],b[:common]){
  fast:=true
  cursor:=0
  for idx:=start+1;idx<end;idx++{
   off:=cursor
   if idx+1<end{off+=1;cursor=off}
   if off<0||off>limit{return 0,false,Bad}
   val:=p.sample(a,idx,off)
   if val==0||off>size{fast=false;break}
   if val>=target{return idx,val==target,nil}
  }
  if fast{return end,false,nil}
 }
 return p.fallback(a,b,start,end,offset)
}
func Run(){var p Probe;_,_,_=p.Seek(nil,nil,0,0,0,0)}
`
const typedIRStructuredNeutralNative=`package main
import("example.test/base";"fmt";"strings")
func main(){
 a:=[]byte{1,2,3,4};b:=[]byte{1,9}
 for _,c:=range []struct{label string;mode,start,end uint16;limit int;target uint64;a,b []byte}{
 {"empty",0,1,1,9,99,a,b},{"bad-negative",0,0,4,9,99,a,nil},{"bad-prefix",0,0,4,9,99,[]byte{1},[]byte{1,2,3}},
 {"fallback",0,0,4,9,99,a,[]byte{8,9}},{"found",0,0,4,9,14,a,b},{"before",0,0,4,9,13,a,b},
 {"miss",0,0,4,9,99,a,b},{"loop-error",0,0,4,1,99,a,b},{"break",1,0,4,9,99,a,b},
 {"typed",2,0,4,9,99,a,b},{"size-break",0,0,4,9,99,[]byte{1},b},{"wrap",0,65535,3,9,99,a,b},
 }{
 base.Trace=nil
 i,found,e:=base.New(c.mode).Seek(c.a,c.b,c.start,c.end,c.limit,c.target)
 k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad";case base.Typed:k="typed"}
 fmt.Printf("%s|%d|%t|%s|%s\n",c.label,i,found,k,strings.Join(base.Trace,","))
 }
}
`
const typedIRStructuredNeutralExpected=`empty|1|false|nil|
bad-negative|0|false|bad|
bad-prefix|0|false|bad|
fallback|3|true|nil|F0:4:2
found|2|true|nil|S1:1:4,S2:2:4
before|2|false|nil|S1:1:4,S2:2:4
miss|4|false|nil|S1:1:4,S2:2:4,S3:2:4
loop-error|0|false|bad|S1:1:4
break|3|true|nil|S1:1:4,F0:4:2
typed|0|false|typed|S1:1:4,F0:4:2
size-break|3|true|nil|S1:1:1,S2:2:1,F0:1:2
wrap|3|false|nil|S0:1:4,S1:2:4,S2:2:4
`
const typedIRStructuredNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_cut_abi;
@RUNTIME@
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@PROBE@ as Probe;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::RefCell,rc::Rc};
type Marker=Option<Rc<u8>>;
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55124421),name:"neutral structured error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55124422);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"typed".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static BAD:InterfaceValue=marker(Some(Rc::new(1)));
 static TYPED:InterfaceValue=marker(None);
 static TRACE:RefCell<Vec<String>>=RefCell::new(Vec::new());
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @BAD@()->InterfaceValue{BAD.with(Clone::clone)}
 fn @SAMPLE@(receiver:Ptr<Probe>,a:Slice<u8>,i:u16,off:i64)->u64{
 TRACE.with(|x|x.borrow_mut().push(format!("S{}:{}:{}",i,off,a.len())));
 match receiver.deref_place().load().@MODE@{1|2=>0,_=>i as u64*2+10}
 }
 fn @FALLBACK@(receiver:Ptr<Probe>,a:Slice<u8>,b:Slice<u8>,start:u16,end:u16,off:i64)->(u16,bool,InterfaceValue){
 TRACE.with(|x|x.borrow_mut().push(format!("F{}:{}:{}",off,a.len(),b.len())));
 if receiver.deref_place().load().@MODE@==2{(start,false,TYPED.with(Clone::clone))}else{(end-1,true,InterfaceValue::nil())}
 }
}
fn main(){
 let arr=|v:Vec<u8>|Slice::literal(v);
 let a=arr(vec![1,2,3,4]);let b=arr(vec![1,9]);
 for(label,mode,start,end,limit,target,data,key) in [
 ("empty",0,1,1,9,99,a.clone(),b.clone()),("bad-negative",0,0,4,9,99,a.clone(),Slice::default()),("bad-prefix",0,0,4,9,99,arr(vec![1]),arr(vec![1,2,3])),
 ("fallback",0,0,4,9,99,a.clone(),arr(vec![8,9])),("found",0,0,4,9,14,a.clone(),b.clone()),("before",0,0,4,9,13,a.clone(),b.clone()),
 ("miss",0,0,4,9,99,a.clone(),b.clone()),("loop-error",0,0,4,1,99,a.clone(),b.clone()),("break",1,0,4,9,99,a.clone(),b.clone()),
 ("typed",2,0,4,9,99,a.clone(),b.clone()),("size-break",0,0,4,9,99,arr(vec![1]),b.clone()),("wrap",0,65535,3,9,99,a.clone(),b.clone())]{
 TRACE.with(|x|x.borrow_mut().clear());let probe=Ptr::new(Probe{@MODE@:mode});
 let(i,found,e)=root::@ROOT@::<Cuts>(probe,data,key,start,end,limit,target);
 let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else if TYPED.with(|x|e.go_equal(x).unwrap()){"typed"}else{"unknown"};
 println!("{}|{}|{}|{}|{}",label,i,found,k,TRACE.with(|x|x.borrow().join(",")));
 }
}
`
const typedIRStructuredNeutralRoot="go.method/v1:example.test/base#Probe.Seek"
func TestTypedIRPrivateRootCutStructuredNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRStructuredNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRStructuredNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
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
 if ir.Status!="local_ir_checked"||ir.Root!=typedIRStructuredNeutralRoot{t.Fatalf("structured local IR: status=%q failure=%q",ir.Status,ir.Failure)}
 if ir.Fragment==nil{t.Fatal("missing neutral structured fragment receipt")}
 if ir.Fragment.Status!="fragment_rendered"{t.Fatalf("structured fragment: status=%q failure=%q",ir.Fragment.Status,ir.Fragment.Failure)}
 r:=ir.Fragment
 if r.Structured==nil||ir.Structured==nil||r.Structured.DirectCuts!=2||r.Structured.StockCalls!=1||r.Structured.LiveErrorReads!=2||len(r.Structured.ReturnBlocks)!=6||r.Structured.Instructions!=ir.Instructions||r.Structured.Terminators!=ir.Blocks||
 r.Structured.ProviderAuthority||r.Structured.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact structured counted tuple fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if row.GoType=="example.test/base.Probe"{byName[row.GoType]=row}}
 rec:=byName["example.test/base.Probe"];if len(byName)!=1||len(rec.Fields)!=1||rec.Fields[0].Ordinal!=0||rec.Fields[0].RustType!="u16"||rec.Fields[0].RustName==""{t.Fatal("exact complete Probe field",rec)}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||!abi(r.Params,"crate::go_memory::Slice<u8>","crate::go_memory::Slice<u8>","u16","u16","i64","u64")||!abi(r.Results,"u16","bool",errType){t.Fatal("exact structured counted tuple ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[0].RustName}
 seen:=map[string]bool{}
 for _,cut:=range r.Cuts{
  n:=cut.Declaration.Function;if seen[n]||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr{t.Fatal("exact checked structured counted tuple cut",cut)};seen[n]=true
  switch n{
  case "sample":if cut.Calls!=1||!abi(cut.Params,"crate::go_memory::Slice<u8>","u16","i64")||!abi(cut.Results,"u64"){t.Fatal("exact sample ABI",cut)};subs=append(subs,"@SAMPLE@",cut.RustName)
  case "fallback":if cut.Calls!=1||!abi(cut.Params,"crate::go_memory::Slice<u8>","crate::go_memory::Slice<u8>","u16","u16","i64")||!abi(cut.Results,"u16","bool",errType){t.Fatal("exact fallback ABI",cut)};subs=append(subs,"@FALLBACK@",cut.RustName)
  default:t.Fatal("unknown structured counted tuple cut",cut)
  }
 }
 if len(seen)!=2||len(r.ErrorReadCuts)!=1{t.Fatal("complete structured counted tuple cuts")}
 read:=r.ErrorReadCuts[0];if read.Calls!=2||read.Result.RustType!=errType||!read.NeedsIndependentImplementation||read.Declaration.Name!="Bad"{t.Fatal("exact live error ABI",read)};subs=append(subs,"@BAD@",read.RustName)
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRStructuredNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact structured-counted-tuple driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-structured-counted-tuple");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRStructuredNeutralSource),"cmd/neutral/main.go":[]byte(typedIRStructuredNeutralNative)},nil,[]string{"structured-counted-tuple"},map[string]string{"structured-counted-tuple":typedIRStructuredNeutralExpected})
 q.runFragment(t,"structured-counted-tuple",files)
}



func TestTypedIRPrivateStructuredTupleStatementCopies(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 p:=diagnosticCheckedCommand(t,`package main
type Probe struct{}
func(p *Probe) Root(n int)(uint16,bool,error){
 x:=n
 x+=2
 if x<0||x>10{x=1}
 return uint16(x),x==1,nil
}
func main(){var p Probe;_,_,_=p.Root(3)}
`)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Root"{if f!=nil{t.Fatal("ambiguous ordinary statement root")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("missing checked ordinary statement frame")}
 info:=p.SourcePackage(f.Package).Info;origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("exact checked ordinary method")}
 sig:=origin.Type().(*types.Signature)
 prove:=func()error{
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
  q,e:=typedIRNewRootBooleanProof(p,b,f,info,points,nil);if e!=nil{return e}
  r:=&typedIRRootStructuredProof{q:q,sig:sig,terms:map[IRBlockID]bool{},placeUses:map[IRPlaceID]bool{},consumedReads:map[IRSpan]bool{},reads:map[IRSpan]typedIRArchiveRootCutErrorReadRow{}}
  end,e:=r.list(f.Body.List,typedIRRootBooleanPoint{f.Entry,0},0)
  if e!=nil{return e};n:=0;for _,block:=range f.Blocks[1:]{n+=len(block.Instrs)}
  if end.block!=0||len(q.marked)!=n||len(r.terms)!=len(f.Blocks)-1{return r.fail("complete independent ordinary statement frame")}
  return nil
 }
 if e:=prove();e!=nil{t.Fatal("actual ordinary structured statement proof",e)}
 check:=func(label string,change,restore func(),why string){
  change();ordinary:=verifyTypedIRFunction(p,f);rejected:=prove();restore();again:=prove()
  if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("%s ordinary-valid copied structured contradiction: %v / %v / %v",label,ordinary,rejected,again)}
 }
 compound:=f.Body.List[1].(*ast.AssignStmt);guard:=f.Body.List[2].(*ast.IfStmt)
 var add *IRInstr;var branch *IRTerminator;var destination *IRPlace
 for j:=1;j<len(f.Blocks);j++{
  block:=&f.Blocks[j]
  for i:=range block.Instrs{op:=&block.Instrs[i]
   if op.Op==IRBinary&&op.Token==token.ADD&&op.Span==p.SpanNode(compound){if add!=nil{t.Fatal("ambiguous actual compound operation")};add=op}
   if op.Op==IRStore&&op.Span==p.SpanNode(guard.Body.List[0]){if destination!=nil||len(op.Places)!=1{t.Fatal("exact true-arm store place")};destination=&f.Places[op.Places[0]]}
  }
  if block.Term.Kind==IRBranch&&block.Term.Span==p.SpanNode(guard){if branch!=nil{t.Fatal("ambiguous actual guard branch")};branch=&block.Term}
 }
 if add==nil||branch==nil||destination==nil{t.Fatal("actual original compound, branch and store")}
 savedToken:=add.Token
 check("changed scalar compound operator",func(){add.Token=token.SUB},func(){add.Token=savedToken},"exact RHS-before-read compound assignment and original store")
 targets:=append([]IRBlockID(nil),branch.Targets...)
 check("swapped nonterminal true and false continuations",func(){branch.Targets=[]IRBlockID{targets[1],targets[0]}},func(){branch.Targets=targets},"exact empty false arm")
 var other IRSymbolID
 for _,id:=range f.Params{if p.Symbols[id].Name=="n"&&p.Symbols[id].Type==destination.Type{other=id}}
 if other==0||other==destination.Symbol{t.Fatal("exact independent same-type parameter storage")}
 saved:=destination.Symbol
 check("different same-typed assignment destination",func(){destination.Symbol=other},func(){destination.Symbol=saved},"exact lexical destination and scalar store")
}

func TestTypedIRStructuredCountedInitializationCursorCopies(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 source:="package main\nvar Bad error\ntype Probe struct{}\nfunc(p *Probe)sample(i uint16)uint64{return uint64(i)}\nfunc(p *Probe)fallback(start,end uint16,target uint64)(uint16,bool,error){return end,false,nil}\n"+typedIRCountedTupleNeutralSource[strings.Index(typedIRCountedTupleNeutralSource,"func(p *Probe)Seek"):strings.Index(typedIRCountedTupleNeutralSource,"func Run")]+ "func main(){var p Probe;_,_,_=p.Seek(0,0,0)}"
 p:=diagnosticCheckedCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Seek"{if f!=nil{t.Fatal("ambiguous checked method")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("missing checked ordinary loop")}
 info:=p.SourcePackage(f.Package).Info
 sources,e:=typedIRArchiveRootCutLoopSources(f.Decl,info);if e!=nil||len(sources)!=1{t.Fatal("exact checked loop source",e)}
 points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
  out:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
  return out
 }
 proof:=func()(*typedIRArchiveRootCutLoopPhysical,error){return typedIRArchiveRootCutLoopsPhysical(p,b,f,info,sources,points(),&typedIRArchiveFocusBudget{})}
 physical,e:=proof();if e!=nil||len(physical.rows)!=1{t.Fatal("actual ordinary loop receipt",e)}
 row:=physical.rows[0];calc:=points()[row.InitialValue]
 if calc.op.Op!=IRBinary||len(calc.op.Inputs)!=2{t.Fatal("exact old independently proved counted initialization")}
 lhs:=points()[calc.op.Inputs[0]];start:=typedIRRootBooleanPoint{lhs.block,lhs.index}
 if !typedIRRootStructuredCountedInitializationStart(points(),&row,start){t.Fatal("original exact lexical cursor")}
 var unrelated IRSymbolID
 for _,id:=range f.Params{if p.Symbols[id].Name=="target"{unrelated=id}}
 if unrelated==0||unrelated==row.StartSymbol||unrelated==row.Key{t.Fatal("independent ordinary mutable formal")}
 var src *typedIRArchiveRootCutLoopSource;for _,x:=range sources{src=x}
 if src==nil||src.init==nil{t.Fatal("exact actual loop source extent")}
 span:=p.SpanNode(src.init);ty:=p.Symbols[unrelated].Type
 priorV,priorP:=len(f.Values),len(f.Places);v,place:=IRValueID(priorV),IRPlaceID(priorP)
 f.Values=append(f.Values,IRValue{ID:v,Type:ty,Span:span})
 f.Places=append(f.Places,IRPlace{ID:place,Type:ty,Kind:IRPlaceSymbol,Symbol:unrelated,Span:span})
 frame:=&f.Blocks[start.block];old:=append([]IRInstr(nil),frame.Instrs...)
 extra:=[]IRInstr{{Op:IRConst,Type:ty,Span:span,Constant:constant.MakeUint64(0),Results:[]IRValueID{v}},
  {Op:IRStore,Span:span,Inputs:[]IRValueID{v},Places:[]IRPlaceID{place}}}
 frame.Instrs=append(append(append([]IRInstr{},old[:start.index]...),extra...),old[start.index:]...)
 ordinary:=verifyTypedIRFunction(p,f);legacy,oldErr:=proof()
 accepted:=false;if oldErr==nil&&len(legacy.rows)==1{accepted=typedIRRootStructuredCountedInitializationStart(points(),&legacy.rows[0],start)}
 frame.Instrs=old;f.Values=f.Values[:priorV];f.Places=f.Places[:priorP];again,e:=proof()
 if ordinary!=nil||oldErr!=nil||accepted||e!=nil||len(again.rows)!=1||!typedIRRootStructuredCountedInitializationStart(points(),&again.rows[0],start)||verifyTypedIRFunction(p,f)!=nil{
  t.Fatalf("ordinary-valid hidden preheader effect must be outside exact lexical initialization cursor: ordinary=%v old=%v accepted=%t restored=%v",ordinary,oldErr,accepted,e)
 }
}
