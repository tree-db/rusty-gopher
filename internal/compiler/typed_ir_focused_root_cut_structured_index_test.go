package compiler

import(
 "encoding/json"
 "fmt"
 "go/ast"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)
const typedIRStructuredIndexNeutralSource=`package base
import "errors"
var Bad=errors.New("bad")
var Calls int
type Probe struct{mode uint16}
func New(mode uint16)*Probe{return &Probe{mode:mode}}
func(p *Probe)index(i uint16)int{
 Calls++
 if p.mode==1{return -1}
 if p.mode==2||p.mode==3{return 1}
 if p.mode==4{return -7}
 return 0
}
func(p *Probe)Compare(a,b []byte,start,end uint16,enabled bool)(uint16,bool,error){
 for idx:=start+1;idx<end;idx++{
  pos:=p.index(idx)
  if enabled==false{continue}
  if pos==-7{return 0,false,Bad}
  if a[pos]<b[pos]{return idx,true,nil}
  if a[pos]>b[pos]{return idx,false,nil}
  continue
 }
 return end,false,nil
}
func Run(){var p Probe;_,_,_=p.Compare(nil,nil,0,0,false)}
`
const typedIRStructuredIndexNeutralNative=`package main
import("example.test/base";"fmt")
func invoke(p *base.Probe,a,b []byte,start,end uint16,enabled bool)(i uint16,found bool,e error,trapped bool){
 defer func(){if recover()!=nil{trapped=true}}()
 i,found,e=p.Compare(a,b,start,end,enabled);return
}
func main(){
 spare:=[]byte{0,255}[:1]
 for _,c:=range []struct{label string;mode,start,end uint16;enabled bool;a,b []byte}{
 {"less",0,0,2,true,[]byte{0},[]byte{255}},{"greater",0,0,2,true,[]byte{255},[]byte{0}},{"equal",0,0,2,true,[]byte{128},[]byte{128}},
 {"raw2",3,0,2,true,[]byte{9,255},[]byte{9,128}},{"neg-reach",1,0,2,true,[]byte{1},[]byte{2}},
 {"left-len",2,0,2,true,[]byte{1},[]byte{1,2}},{"right-len",2,0,2,true,[]byte{1,2},[]byte{1}},{"spare-len",2,0,2,true,spare,[]byte{1,2}},
 {"neg-skip",1,0,2,false,[]byte{1},[]byte{2}},{"len-skip",2,0,2,false,[]byte{1},[]byte{2}},
 {"bad",4,0,2,true,[]byte{1},[]byte{2}},{"wrap",0,65535,1,true,[]byte{0},[]byte{255}},{"empty",0,1,1,true,nil,nil},
 }{
 base.Calls=0;i,found,e,trapped:=invoke(base.New(c.mode),c.a,c.b,c.start,c.end,c.enabled)
 if trapped{fmt.Printf("%s|trap|%d\n",c.label,base.Calls);continue}
 k:="unknown";switch e{case nil:k="nil";case base.Bad:k="bad"}
 fmt.Printf("%s|%d|%t|%s|%d\n",c.label,i,found,k,base.Calls)
 }
}
`
const typedIRStructuredIndexNeutralExpected=`less|1|true|nil|1
greater|1|false|nil|1
equal|2|false|nil|1
raw2|1|false|nil|1
neg-reach|trap|1
left-len|trap|1
right-len|trap|1
spare-len|trap|1
neg-skip|2|false|nil|1
len-skip|2|false|nil|1
bad|0|false|bad|1
wrap|0|true|nil|1
empty|1|false|nil|0
`
const typedIRStructuredIndexNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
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
use std::{cell::Cell,rc::Rc,panic::{catch_unwind,AssertUnwindSafe}};
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55124441),name:"neutral index error",comparable:true};
const ERROR:MethodKey=MethodKey(0x55124442);
fn marker(v:Rc<u8>)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Rc<u8>,():()|b"bad".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(Rc::ptr_eq(a,b)))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static BAD:InterfaceValue=marker(Rc::new(1));
 static CALLS:Cell<u32>=Cell::new(0);
}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @BAD@()->InterfaceValue{BAD.with(Clone::clone)}
 fn @INDEX@(receiver:Ptr<Probe>,_i:u16)->i64{
 CALLS.with(|x|x.set(x.get()+1));
 match receiver.deref_place().load().@MODE@{1=>-1,2|3=>1,4=>-7,_=>0}
 }
}
fn main(){
 // Catch only the ordinary memory trap at this test-driver boundary;
 // no Go recover semantics are asserted for the generated function.
 std::panic::set_hook(Box::new(|_|{}));
 let arr=|v:Vec<u8>|Slice::literal(v);
 let spare=arr(vec![0,255]).view(Some(0),Some(1),None);
 for(label,mode,start,end,enabled,a,b) in [
 ("less",0,0,2,true,arr(vec![0]),arr(vec![255])),("greater",0,0,2,true,arr(vec![255]),arr(vec![0])),("equal",0,0,2,true,arr(vec![128]),arr(vec![128])),
 ("raw2",3,0,2,true,arr(vec![9,255]),arr(vec![9,128])),("neg-reach",1,0,2,true,arr(vec![1]),arr(vec![2])),
 ("left-len",2,0,2,true,arr(vec![1]),arr(vec![1,2])),("right-len",2,0,2,true,arr(vec![1,2]),arr(vec![1])),("spare-len",2,0,2,true,spare,arr(vec![1,2])),
 ("neg-skip",1,0,2,false,arr(vec![1]),arr(vec![2])),("len-skip",2,0,2,false,arr(vec![1]),arr(vec![2])),
 ("bad",4,0,2,true,arr(vec![1]),arr(vec![2])),("wrap",0,65535,1,true,arr(vec![0]),arr(vec![255])),("empty",0,1,1,true,Slice::default(),Slice::default())]{
 CALLS.with(|x|x.set(0));
 let probe=Ptr::new(Probe{@MODE@:mode});
 let outcome=catch_unwind(AssertUnwindSafe(|| root::@ROOT@::<Cuts>(probe,a,b,start,end,enabled)));
 let calls=CALLS.with(Cell::get);
 match outcome{
 Err(_)=>println!("{}|trap|{}",label,calls),
 Ok((i,found,e))=>{let k=if e.is_nil(){"nil"}else if BAD.with(|x|e.go_equal(x).unwrap()){"bad"}else{"unknown"};
 println!("{}|{}|{}|{}|{}",label,i,found,k,calls);}
 }
 }
}
`
const typedIRStructuredIndexNeutralRoot="go.method/v1:example.test/base#Probe.Compare"
func TestTypedIRPrivateRootCutStructuredIndexNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRStructuredIndexNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRStructuredIndexNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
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
 if ir.Status!="local_ir_checked"||ir.Root!=typedIRStructuredIndexNeutralRoot{t.Fatalf("structured local IR: status=%q failure=%q",ir.Status,ir.Failure)}
 if ir.Fragment==nil{t.Fatal("missing neutral structured fragment receipt")}
 if ir.Fragment.Status!="fragment_rendered"{t.Fatalf("structured fragment: status=%q failure=%q",ir.Fragment.Status,ir.Fragment.Failure)}
 r:=ir.Fragment
 if r.Structured==nil||ir.Structured==nil||r.Structured.DirectCuts!=1||r.Structured.StockCalls!=0||r.Structured.LiveErrorReads!=1||len(r.Structured.ReturnBlocks)!=4||r.Structured.ByteIndexes!=4||len(ir.ReadIndexes)!=4||len(ir.Loops)!=1||ir.Loops[0].NaturalTail!=0||len(ir.Loops[0].ContinueBlocks)!=2||len(ir.Loops[0].BreakBlocks)!=0||ir.Loops[0].BreakFlagSymbol!=0||len(ir.BytesEqualCalls)!=0||r.Structured.Instructions!=ir.Instructions||r.Structured.Terminators!=ir.Blocks||
 r.Structured.ProviderAuthority||r.Structured.ExecutionAuthority||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact structured counted tuple fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if row.GoType=="example.test/base.Probe"{byName[row.GoType]=row}}
 rec:=byName["example.test/base.Probe"];if len(byName)!=1||len(rec.Fields)!=1||rec.Fields[0].Ordinal!=0||rec.Fields[0].RustType!="u16"||rec.Fields[0].RustName==""{t.Fatal("exact complete Probe field",rec)}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 errType:="crate::go_interface::InterfaceValue"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 if r.Receiver.RustType!=ptr||!abi(r.Params,"crate::go_memory::Slice<u8>","crate::go_memory::Slice<u8>","u16","u16","bool")||!abi(r.Results,"u16","bool",errType){t.Fatal("exact structured counted tuple ABI",r.Params,r.Results)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[0].RustName}
 if len(r.Cuts)!=1||len(r.ErrorReadCuts)!=1{t.Fatal("exact continue-only caller cuts and live error")}
 cut:=r.Cuts[0]
 if cut.Declaration.Function!="index"||cut.Calls!=1||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr||!abi(cut.Params,"u16")||!abi(cut.Results,"i64"){t.Fatal("exact checked scalar sample cut",cut)}
 subs=append(subs,"@INDEX@",cut.RustName)
 read:=r.ErrorReadCuts[0];if read.Calls!=1||read.Result.RustType!=errType||!read.NeedsIndependentImplementation||read.Declaration.Name!="Bad"{t.Fatal("exact live Error ABI",read)};subs=append(subs,"@BAD@",read.RustName)
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}}
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual runtime",required)}}
 subs=append(subs,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(subs...).Replace(typedIRStructuredIndexNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact structured-index-tuple driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-structured-index-tuple");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRStructuredIndexNeutralSource),"cmd/neutral/main.go":[]byte(typedIRStructuredIndexNeutralNative)},nil,[]string{"structured-index-tuple"},map[string]string{"structured-index-tuple":typedIRStructuredIndexNeutralExpected})
 q.runFragment(t,"structured-index-tuple",files)
}





func TestTypedIRStructuredByteIndexCopiedComparison(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 p:=diagnosticCheckedCommand(t,`package main
type Probe struct{}
func(p *Probe) Root(a,b []byte,i int)bool{
 if a[i]<b[i]{return true}
 return false
}
func main(){var p Probe;_=p.Root(nil,nil,0)}
`)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
 if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Root"{if f!=nil{t.Fatal("ambiguous actual root")};f=candidate}}
 if f==nil||f.Decl==nil{t.Fatal("missing actual checked ordinary method")}
 info:=p.SourcePackage(f.Package).Info
 guard:=f.Body.List[0].(*ast.IfStmt);cmp:=guard.Cond.(*ast.BinaryExpr);left,right:=cmp.X.(*ast.IndexExpr),cmp.Y.(*ast.IndexExpr)
 parents:=typedIRArchiveRootCutParents(f.Body)
 if !typedIRRootStructuredByteIndexSource(info,left,parents)||!typedIRRootStructuredByteIndexSource(info,right,parents){t.Fatal("actual direct byte comparison source roles")}
 points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
  out:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
  return out
 }
 rows:=map[IRSpan]typedIRArchiveRootCutReadIndexRow{}
 for _,expr:=range []*ast.IndexExpr{left,right}{
  sp:=p.SpanNode(expr);var row typedIRArchiveRootCutReadIndexRow
  for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
   if op.Op==IRLoad&&op.Span==sp{
    if row.Block!=0||len(op.Places)!=1||len(op.Results)!=1{t.Fatal("exact unique physical index read")}
    pl:=f.Places[op.Places[0]]
    if e:=typedIRArchiveRootCutReadIndexPhysical(p,f,info,expr,pl,op,block.ID,at,points(),nil);e!=nil{t.Fatal("actual prior ordinary read index shape",e)}
    row=typedIRArchiveRootCutReadIndexRow{Place:pl.ID,Base:pl.Base,Index:pl.Index,Value:op.Results[0],Block:block.ID,Instruction:at}
   }
  }}
  if row.Block==0{t.Fatal("missing actual physical readonly byte index occurrence")};rows[sp]=row
 }
 prove:=func()error{
  q,e:=typedIRNewRootBooleanProof(p,b,f,info,points(),nil);if e!=nil{return e}
  q.indexRows=rows
  _,_,e=q.conditionGuard(guard)
  if e==nil&&len(q.seenIndexes)!=2{return fmt.Errorf("missing actual independent index occurrence")}
  return e
 }
 if e:=prove();e!=nil{t.Fatal("actual independently checked ordered byte comparison",e)}
 l,r:=rows[p.SpanNode(left)],rows[p.SpanNode(right)]
 if l.Base==r.Base||l.Index==r.Index||f.Values[l.Base].Type!=f.Values[r.Base].Type||f.Values[l.Index].Type!=f.Values[r.Index].Type{t.Fatal("distinct same-typed base and same-object index samples")}
 place:=&f.Places[r.Place];sp:=p.SpanNode(right)
 check:=func(label string,change,restore func()){
  change();ordinary:=verifyTypedIRFunction(p,f);rejected:=prove();restore();again:=prove()
  if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact recursively sampled condition and effect order")||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("%s copied ordinary-valid index contradiction: %v / %v / %v",label,ordinary,rejected,again)}
 }
 // Rehash/rebind the copied row to the wrong actual physical place,
 // so the independent source/evaluation proof, not only row equality,
 // must reject use of a different earlier descriptor or index sample.
 savedBase,savedIndex:=place.Base,place.Index
 check("earlier same-type descriptor substituted",func(){place.Base=l.Base;copy:=r;copy.Base=l.Base;rows[sp]=copy},func(){place.Base=savedBase;rows[sp]=r})
 check("earlier same-object index sample substituted",func(){place.Index=l.Index;copy:=r;copy.Index=l.Index;rows[sp]=copy},func(){place.Index=savedIndex;rows[sp]=r})
}
