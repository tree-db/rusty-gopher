package compiler

import(
 "encoding/json"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRCallerStateScalarPackage=`package base
var Limit int64=10
`
const typedIRCallerStateMethod=`package middle
import "example.test/base"
type Record struct{RID uint64; Value []byte}
type Opaque struct{Hidden map[int]int}
type State struct{Scratch []byte; Cipher *Opaque}
type Fault struct{n int}
func(*Fault)Error()string{return "same"}
var Stop=&Fault{1}
var Other=&Fault{2}
func(s *State) Allow()bool{return true}
func Encode(dst []byte,records []Record)([]byte,bool){
 if len(records)==0{return nil,false}
 if cap(dst)<2{dst=make([]byte,2)}else{dst=dst[:2]}
 dst[0]=byte(records[0].RID);dst[1]=records[0].Value[0]
 return dst,true
}
func(s *State) Seal(raw []byte,start uint64)([]byte,error){
 if start==1{return nil,Stop}
 if start==2{return nil,Other}
 if start==4{var e *Fault;return nil,e}
 return raw,nil
}
func(s *State) Bump(start int64){if start==3{base.Limit=2}else{base.Limit=100}}
func(s *State) Prepare(records []Record,start int64,body int64)(trailer []byte,ok bool,err error){
 if !s.Allow(){return nil,false,nil}
 raw,has:=Encode(s.Scratch[:0],records)
 if !has{return nil,false,nil}
 s.Scratch=raw[:0]
 trailer=raw
 if s.Cipher!=nil{
  trailer,err=s.Seal(raw,uint64(start))
  if err!=nil{return nil,false,err}
 }
 extra:=len(trailer)
 if base.Limit>0{
  s.Bump(start)
  if body+int64(extra)>base.Limit{return nil,false,nil}
 }
 return trailer,true,nil
}
func New()*State{return &State{}}
`
const typedIRCallerStateNative=`package main
import("fmt";"example.test/base";"example.test/middle")
func dump(s []byte)string{return fmt.Sprintf("%t/%d/%d/%x",s==nil,len(s),cap(s),s)}
func main(){
 for _,c:=range []struct{label string;capacity int;cipher bool;start,body int64;has bool}{
 {"nil-grow",-1,false,0,8,true},{"reuse",4,false,0,8,true},{"cut-stop",4,true,1,8,true},{"cut-other",4,true,2,8,true},{"live-reject",4,false,3,8,true},{"live-accept",4,true,0,50,true},{"len-limit",4,false,0,99,true},{"skip-live",4,false,3,8,true},{"typed-nil",4,true,4,8,true},{"empty",4,false,0,8,false},
 }{
  var arena []byte
  if c.capacity>=0{arena=make([]byte,c.capacity);for i:=range arena{arena[i]=0xaa}}
  s:=middle.New();if arena!=nil{s.Scratch=arena[:1]};if c.cipher{s.Cipher=&middle.Opaque{}}
  var records []middle.Record;if c.has{records=[]middle.Record{{RID:0x12,Value:[]byte{0x34}}}}
  base.Limit=10;if c.label=="skip-live"{base.Limit=0}
  out,ok,err:=s.Prepare(records,c.start,c.body)
  klass:="nil";if err==middle.Stop{klass="stop"}else if err==middle.Other{klass="other"}else if err!=nil{if e,yes:=err.(*middle.Fault);yes&&e==nil{klass="typed-nil"}else{klass="unknown"}}
  before,old:=dump(out),dump(arena);if arena!=nil{arena[0]=0x55};after:=dump(out)
  if len(out)>0{out[1]=0x77}
  tail:=s.Scratch[:cap(s.Scratch)];if len(tail)>0{tail[0]=0x66}
  fmt.Printf("%s|%t|%s|%s|%s|%s|%s|%s|%s|%s|%d\n",c.label,ok,klass,before,old,after,dump(out),dump(arena),dump(s.Scratch),dump(tail),base.Limit)
 }
}
`
const typedIRCallerStateExpected=`nil-grow|true|nil|false/2/2/1234|true/0/0/|false/2/2/1234|false/2/2/6677|true/0/0/|false/0/2/|false/2/2/6677|100
reuse|true|nil|false/2/4/1234|false/4/4/1234aaaa|false/2/4/5534|false/2/4/6677|false/4/4/6677aaaa|false/0/4/|false/4/4/6677aaaa|100
cut-stop|false|stop|true/0/0/|false/4/4/1234aaaa|true/0/0/|true/0/0/|false/4/4/6634aaaa|false/0/4/|false/4/4/6634aaaa|10
cut-other|false|other|true/0/0/|false/4/4/1234aaaa|true/0/0/|true/0/0/|false/4/4/6634aaaa|false/0/4/|false/4/4/6634aaaa|10
live-reject|false|nil|true/0/0/|false/4/4/1234aaaa|true/0/0/|true/0/0/|false/4/4/6634aaaa|false/0/4/|false/4/4/6634aaaa|2
live-accept|true|nil|false/2/4/1234|false/4/4/1234aaaa|false/2/4/5534|false/2/4/6677|false/4/4/6677aaaa|false/0/4/|false/4/4/6677aaaa|100
len-limit|false|nil|true/0/0/|false/4/4/1234aaaa|true/0/0/|true/0/0/|false/4/4/6634aaaa|false/0/4/|false/4/4/6634aaaa|100
skip-live|true|nil|false/2/4/1234|false/4/4/1234aaaa|false/2/4/5534|false/2/4/6677|false/4/4/6677aaaa|false/0/4/|false/4/4/6677aaaa|0
typed-nil|false|typed-nil|true/0/0/|false/4/4/1234aaaa|true/0/0/|true/0/0/|false/4/4/6634aaaa|false/0/4/|false/4/4/6634aaaa|10
empty|false|nil|true/0/0/|false/4/4/aaaaaaaa|true/0/0/|true/0/0/|false/4/4/66aaaaaa|false/1/4/66|false/4/4/66aaaaaa|10
`
const typedIRCallerStateRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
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
use go_memory_types::{@STATE@ as State,@RECORD@ as Record,@OPAQUE@ as Opaque};
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::Cell,rc::Rc};
type Marker=Option<Rc<u8>>;
const FAULT:TypeInfo=TypeInfo{key:TypeKey(0x55123301),name:"*middle.Fault",comparable:true};
const ERROR:MethodKey=MethodKey(0x55123302);
fn marker(v:Marker)->InterfaceValue{
 BoxBuilder::new(FAULT,v,&[ERROR]).method(ERROR,|_:&Marker,():()|b"same".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static STOP:InterfaceValue=marker(Some(Rc::new(1)));
 static OTHER:InterfaceValue=marker(Some(Rc::new(2)));
 static TYPED:InterfaceValue=marker(None);
 static LIMIT:Cell<i64>=Cell::new(10);
}
struct Cut;
impl go_root_cut_abi::RootCuts for Cut{
 fn @ALLOW@(receiver:Ptr<State>)->bool{true}
 fn @ENCODE@(dst:Slice<u8>,records:Slice<Record>)->(Slice<u8>,bool){
  if records.len()==0{return(Slice::default(),false)}
  let out=if dst.cap()<2{Slice::literal(vec![0u8;2])}else{dst.view(None,Some(2),None)};
  let first=records.get(0);out.set(0,first.@RID@ as u8);out.set(1,first.@VALUE@.get(0));(out,true)
 }
 fn @SEAL@(receiver:Ptr<State>,raw:Slice<u8>,start:u64)->(Slice<u8>,InterfaceValue){
  match start{1=>(Slice::default(),STOP.with(Clone::clone)),2=>(Slice::default(),OTHER.with(Clone::clone)),4=>(Slice::default(),TYPED.with(Clone::clone)),_=>(raw,InterfaceValue::nil())}
 }
 fn @BUMP@(receiver:Ptr<State>,start:i64){LIMIT.with(|x|x.set(if start==3{2}else{100}))}
 fn @LIMIT@()->i64{LIMIT.with(Cell::get)}
}
fn dump(s:&Slice<u8>)->String{
 let bytes=(0..s.len()).map(|i|format!("{:02x}",s.get(i))).collect::<Vec<_>>().join("");
 format!("{}/{}/{}/{}",s.is_nil(),s.len(),s.cap(),bytes)
}
fn main(){
 for(label,capacity,cipher,start,body,has) in [
 ("nil-grow",-1,false,0,8,true),("reuse",4,false,0,8,true),("cut-stop",4,true,1,8,true),("cut-other",4,true,2,8,true),
 ("live-reject",4,false,3,8,true),("live-accept",4,true,0,50,true),("len-limit",4,false,0,99,true),("skip-live",4,false,3,8,true),("typed-nil",4,true,4,8,true),("empty",4,false,0,8,false)]{
 let arena=if capacity<0{Slice::default()}else{Slice::literal(vec![0xaau8;capacity as usize])};
 let state=Ptr::new(State{@SCRATCH@:if arena.is_nil(){Slice::default()}else{arena.view(None,Some(1),None)},@CIPHER@:if cipher{Ptr::new(Opaque::default())}else{Ptr::default()}});
 let records=if has{Slice::literal(vec![Record{@RID@:0x12,@VALUE@:Slice::literal(vec![0x34u8])}])}else{Slice::default()};
 LIMIT.with(|x|x.set(if label=="skip-live"{0}else{10}));
 let(out,ok,err)=root::@ROOT@::<Cut>(state.clone(),records,start,body);
 let klass=if err.is_nil(){"nil"}else if STOP.with(|x|err.go_equal(x).unwrap()){"stop"}else if OTHER.with(|x|err.go_equal(x).unwrap()){"other"}else if TYPED.with(|x|err.go_equal(x).unwrap()){"typed-nil"}else{"unknown"};
 let before=dump(&out);let old=dump(&arena);if !arena.is_nil(){arena.set(0,0x55)}let after=dump(&out);
 if out.len()>0{out.set(1,0x77)}
 let current=state.deref_place().load().@SCRATCH@;let tail=current.view(None,Some(current.cap()),None);if tail.len()>0{tail.set(0,0x66)}
 println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}",label,ok,klass,before,old,after,dump(&out),dump(&arena),dump(&current),dump(&tail),LIMIT.with(Cell::get));
 }
}
`
const typedIRCallerStateRoot="go.method/v1:example.test/middle#State.Prepare"
func typedIRPrivateCallerStateArchive(t *testing.T,source string)(string,*typedIRArchiveRootCutIRReport){
 t.Helper()
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRCallerStateScalarPackage,middle:source,main:`package main
import "example.test/middle"
func main(){middle.New().Prepare(nil,0,0)}
`})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRCallerStateRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different actual source-only stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private caller state emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different exact actual private route")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
 return work,ir
}
func TestTypedIRPrivateCallerStateNamedLengthAdjacent(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 // Actual valid adjacent named result cap is a different builtin.
 // It must retain source/local IR custody but not acquire this len
 // observation's rendering authority.
 source:=strings.Replace(typedIRCallerStateMethod,"extra:=len(trailer)","extra:=cap(trailer)",1)
 if source==typedIRCallerStateMethod{t.Fatal("different neutral adjacent source replacement")}
 _,ir:=typedIRPrivateCallerStateArchive(t,source)
 if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=typedIRCallerStateRoot||ir.Fragment==nil||ir.Fragment.Status!="refused"||
    !strings.Contains(ir.Fragment.Failure,"named result source load outside checked guard/return")||ir.Fragment.Rust!=""||ir.Fragment.TypesRust!=""||ir.Fragment.CutTraitRust!=""{t.Fatalf("adjacent named cap acquired len authority: %+v",ir)}
}
func TestTypedIRPrivateCallerStateMethodNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 work,ir:=typedIRPrivateCallerStateArchive(t,typedIRCallerStateMethod)
 if ir==nil||ir.Status!="local_ir_checked"||ir.Root!=typedIRCallerStateRoot||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"{t.Fatalf("private caller state source not admitted: %+v",ir)}
 r:=ir.Fragment
 if r.CallerState==nil||r.CallerState.Error==nil||len(r.CallerState.ScalarSites)!=2||len(r.CallerState.Scalars)!=1||r.CallerState.Scalars[0].Calls!=2||r.CallerState.SliceWrites!=1||len(r.CallerState.NamedLengthReads)!=1||len(r.CallerState.OpaquePointers)!=1||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact caller-state fragment receipt",r)}
 length:=r.CallerState.NamedLengthReads[0]
 sourceAt:=strings.Index(typedIRCallerStateMethod,"len(trailer)")
 if sourceAt<0||!length.Source.Known||length.Source.Start!=sourceAt||length.Source.End!=sourceAt+len("len(trailer)")||
    !length.Operand.Known||length.Operand.Start!=sourceAt+4||length.Operand.End!=sourceAt+11||length.LengthInstruction!=length.Load+1{t.Fatal("different actual named length source receipt",length)}
 loads,calls:=0,0
 for _,op:=range ir.InstructionRows{if op.Block==length.Block{
    if op.Index==length.Load&&op.Op=="load"&&len(op.Places)==1&&op.Places[0]==length.Place&&len(op.Results)==1&&op.Results[0]==length.Value{loads++}
    if op.Index==length.LengthInstruction&&op.Op=="len"&&len(op.Inputs)==1&&op.Inputs[0]==length.Value&&len(op.Results)==1&&op.Results[0]==length.Result{calls++}
 }}
 if loads!=1||calls!=1{t.Fatal("different actual named length physical receipt",length)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if strings.HasPrefix(row.GoType,"example.test/middle."){byName[strings.TrimPrefix(row.GoType,"example.test/middle.")]=row}}
 if len(byName)!=3{t.Fatal("exact named caller records",byName)}
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 nominal:=func(n string)string{return "crate::go_memory_types::"+byName[n].RustName}
 slice:=func(n string)string{return "crate::go_memory::Slice<"+n+">"}
 ptr:=func(n string)string{return "crate::go_memory::Ptr<"+nominal(n)+">"}
 if r.Receiver.RustType!=ptr("State")||!abi(r.Params,slice(nominal("Record")),"i64","i64")||!abi(r.Results,slice("u8"),"bool","crate::go_interface::InterfaceValue"){t.Fatal("exact caller ABI",r.Params,r.Results)}
 field:=func(n string,j int,want string)string{
  rec:=byName[n];if j>=len(rec.Fields)||rec.Fields[j].RustType!=want||rec.Fields[j].Ordinal!=j||rec.Fields[j].RustName==""{t.Fatal("different actual projected field",rec)}
  return rec.Fields[j].RustName
 }
 substitutes:=[]string{"@ROOT@",r.RustSymbol,"@STATE@",byName["State"].RustName,"@RECORD@",byName["Record"].RustName,"@OPAQUE@",byName["Opaque"].RustName,
 "@SCRATCH@",field("State",0,slice("u8")),"@CIPHER@",field("State",1,ptr("Opaque")),"@RID@",field("Record",0,"u64"),"@VALUE@",field("Record",1,slice("u8")),
 "@LIMIT@",r.CallerState.Scalars[0].RustName}
 seen:=map[string]bool{}
 for _,cut:=range r.Cuts{
  name:=cut.Declaration.Function;if seen[name]||cut.Calls!=1||!cut.NeedsIndependentImplementation{t.Fatal("exact one call per cut",cut)};seen[name]=true
  good:=false;switch name{
  case "Allow":good=cut.Receiver!=nil&&cut.Receiver.RustType==ptr("State")&&abi(cut.Params)&&abi(cut.Results,"bool")
  case "Encode":good=cut.Receiver==nil&&abi(cut.Params,slice("u8"),slice(nominal("Record")))&&abi(cut.Results,slice("u8"),"bool")
  case "Seal":good=cut.Receiver!=nil&&cut.Receiver.RustType==ptr("State")&&abi(cut.Params,slice("u8"),"u64")&&abi(cut.Results,slice("u8"),"crate::go_interface::InterfaceValue")
  case "Bump":good=cut.Receiver!=nil&&cut.Receiver.RustType==ptr("State")&&abi(cut.Params,"i64")&&abi(cut.Results)
  }
  if !good{t.Fatal("different exact caller cut ABI",cut)}
  substitutes=append(substitutes,"@"+strings.ToUpper(name)+"@",cut.RustName)
 }
 if len(seen)!=4{t.Fatal("incomplete caller cut roster")}
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,asset:=range r.CallerRuntimeSources{
  if files[asset.Path]!=nil||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different actual caller runtime asset",asset.Path)}
  files[asset.Path]=[]byte(asset.Source);if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"}
 }
 for _,required:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[required])==0{t.Fatal("missing actual caller runtime",required)}}
 substitutes=append(substitutes,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(substitutes...).Replace(typedIRCallerStateRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved actual caller-state ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-caller-state-method");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRCallerStateScalarPackage),"middle/middle.go":[]byte(typedIRCallerStateMethod),"cmd/neutral/main.go":[]byte(typedIRCallerStateNative)},nil,[]string{"caller"},map[string]string{"caller":typedIRCallerStateExpected})
 q.runFragment(t,"caller",files)
}

func TestTypedIRPrivateCallerErrorPhysicalCopies(t *testing.T){
    dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    if e=os.Mkdir(filepath.Join(dir,"base"),0700);e!=nil{t.Fatal(e)}
    original:=strings.Replace(typedIRCallerStateMethod,"package middle","package main",1)+"\nfunc main(){New().Prepare(nil,0,0)}\n"
    for name,data:=range map[string]string{"go.mod":"module example.test\n\ngo 1.26\n","main.go":original,"base/base.go":typedIRCallerStateScalarPackage}{if e=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);e!=nil{t.Fatal(e)}}
    p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual ordinary caller state",e)}
    instances,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,instances);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="Prepare"{f=fn}}
    if f==nil{t.Fatal("missing actual ordinary caller method")}
    pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{t.Fatal("missing checked source")}
    root,ok:=pkg.Info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual checked root method")}
    var call *ast.CallExpr;var target *types.Func
    ast.Inspect(f.Body,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true};sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok||sel.Sel.Name!="Seal"{return true}
        if call!=nil{t.Fatal("duplicate actual caller Seal")}
        call=c;target,_=pkg.Info.Uses[sel.Sel].(*types.Func);return true
    })
    if call==nil||target==nil{t.Fatal("missing actual checked caller cut")}
    var targetDecl *ast.FuncDecl
    for _,fn:=range p.Functions{if fn.Decl!=nil&&pkg.Info.Defs[fn.Decl.Name]==target{targetDecl=fn.Decl}}
    if targetDecl==nil{t.Fatal("missing actual direct source cut declaration")}
    plan:=&typedIRArchiveFocusRootCutPlan{root:&typedIRArchiveFocusDecl{owner:pkg,origin:root,decl:f.Decl},calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{
        call:{call:call,target:&typedIRArchiveFocusDecl{owner:pkg,origin:target,decl:targetDecl}},
    }}
    local:=&typedIRArchiveRootCutIRReport{}
    span:=p.SpanNode(call);count:=0
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRCall&&op.Span==span{
        row:=typedIRArchiveRootCutIRCallRow{Block:b.ID,Instruction:j,Results:op.Results,Site:typedIRArchiveDiagnosticSourceCall{Start:span.Start,End:span.End}}
        for at,method:=range b.Instrs{if at<j&&method.Op==IRMethodRef&&len(method.Results)==1&&method.Results[0]==op.Callee&&len(method.Inputs)==1{row.Symbol=method.Symbol;row.Instance=method.Instance;row.MethodValue=op.Callee;row.ReceiverValue=method.Inputs[0]}}
        if row.Symbol==0{t.Fatal("exact actual ordinary caller method")}
        count++;local.Calls=append(local.Calls,row)
    }}}
    if count!=1{t.Fatal("one actual physical caller call")}
    proof,e:=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);if e!=nil{t.Fatal("actual caller error binding",e)}
    var nilValue IRValueID
    for _,op:=range f.Blocks[f.Entry].Instrs{if op.Op==IRZero&&len(op.Results)==1&&f.Values[op.Results[0]].Type==p.Symbols[proof.resultSymbol].Type{nilValue=op.Results[0]}}
    if nilValue==0||nilValue==proof.CutValue{t.Fatal("missing distinct earlier same-typed error")}
    // Same destination, same checked source span and verifier-valid
    // typed value, but not the actual caller cut's identity.
    op:=&f.Blocks[proof.CutBlock].Instrs[proof.StoreInstruction];saved:=*op
    copy:=typedIRRecoverCopiedInstruction(saved);copy.Inputs[0]=nilValue;*op=copy
    ordinary:=verifyTypedIR(p);bad,e:=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);*op=saved
    if ordinary!=nil||bad!=nil||e==nil{t.Fatal("different ordinary-valid copied competing error store",ordinary,bad,e)}
    if _,e=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);e!=nil{t.Fatal("restored actual caller error",e)}
    predicate:=&f.Blocks[proof.CutBlock].Instrs[proof.GuardInstruction];oldPred:=*predicate
    predicate.Type=p.Symbols[f.Params[1]].Type
    ordinary=verifyTypedIR(p);bad,e=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);*predicate=oldPred
    if ordinary!=nil||bad!=nil||e==nil{t.Fatal("different ordinary-valid copied predicate type",ordinary,bad,e)}
    term:=&f.Blocks[proof.CutBlock].Term;old:=*term
    term.Targets=append([]IRBlockID{},old.Targets...);term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
    ordinary=verifyTypedIR(p);bad,e=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);*term=old
    if ordinary!=nil||bad!=nil||e==nil{t.Fatal("different ordinary-valid copied caller error branch",ordinary,bad,e)}
    if verifyTypedIR(p)!=nil{t.Fatal("restored checked ordinary caller")}
    // Independently rejoin the actual ordinary checked named byte-slice
    // result and the only canonical direct len call at its source site.
    var lenCall *ast.CallExpr;var named *ast.Ident
    ast.Inspect(f.Body,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr);if !ok{return true};fun,ok:=ast.Unparen(c.Fun).(*ast.Ident)
        if !ok||pkg.Info.Uses[fun]!=types.Universe.Lookup("len"){return true}
        if lenCall!=nil||len(c.Args)!=1{t.Fatal("different actual canonical named len")}
        lenCall=c;named,_=c.Args[0].(*ast.Ident);return true
    })
    if lenCall==nil||named==nil||len(f.Results)!=3||!typedIRFocusedRootCutNamedLengthSource(pkg.Info,named,lenCall,p.Symbols[f.Results[0]].Object){t.Fatal("different actual source named-result length")}
    // Source-only adjacent refusal for a different builtin of the same
    // byte-slice operand; no general named result read or cap grant.
    oldFun:=lenCall.Fun;fakeFun:=ast.NewIdent("cap")
    pkg.Info.Uses[fakeFun]=types.Universe.Lookup("cap");lenCall.Fun=fakeFun
    if typedIRFocusedRootCutNamedLengthSource(pkg.Info,named,lenCall,p.Symbols[f.Results[0]].Object){t.Fatal("different canonical builtin acquired len authority")}
    lenCall.Fun=oldFun;delete(pkg.Info.Uses,fakeFun)
    var block IRBlockID;position:=-1
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{if op.Op==IRLen&&op.Span==p.SpanNode(lenCall){if block!=0{t.Fatal("duplicate actual named len")};block=b.ID;position=j-1}}}
    if block==0||position<0{t.Fatal("different actual length instruction")}
    prove:=func()(typedIRFocusedRootCutNamedLengthRead,error){return typedIRFocusedRootCutNamedLengthSample(p,f,pkg.Info,named,lenCall,f.Results[0],block,position,typedIRArchiveRootCutValueUses(f))}
    length,e:=prove();if e!=nil{t.Fatal("actual checked named length sample",e)}
    if e=typedIRFocusedRootCutNamedLengthPlacement(p,f,pkg.Info,lenCall,length,proof);e!=nil{t.Fatal("actual named length after conditional caller state",e)}
    // Move the exact adjacent source-bearing load/len pair to the
    // earlier enclosing-guard block before the original unconditional
    // trailer store. Its result still dominates the original use, but
    // samples the wrong descriptor state. Restore the actual ordinary
    // physical frame after both independent refusals.
    if proof.outerBlock==0||proof.outerBlock==length.Block{t.Fatal("different actual outer/continuation blocks")}
    earlier:=&f.Blocks[proof.outerBlock];later:=&f.Blocks[length.Block]
    beforeStore:=-1
    for at,op:=range earlier.Instrs{if op.Op==IRStore&&len(op.Places)==1&&typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],length.Symbol){if beforeStore>=0{t.Fatal("duplicate original named slot store")};beforeStore=at}}
    if beforeStore<0{t.Fatal("missing actual preceding named slot write")}
    oldEarlier,oldLater:=earlier.Instrs,later.Instrs
    pair:=append([]IRInstr{},oldLater[length.Load:length.LengthInstruction+1]...)
    earlier.Instrs=append(append(append([]IRInstr{},oldEarlier[:beforeStore]...),pair...),oldEarlier[beforeStore:]...)
    later.Instrs=append(append([]IRInstr{},oldLater[:length.Load]...),oldLater[length.LengthInstruction+1:]...)
    ordinary=verifyTypedIR(p);moved:=length;moved.Block=proof.outerBlock;moved.Load=beforeStore;moved.LengthInstruction=beforeStore+1
    _,badFloor:=typedIRFocusedRootCutNamedLengthSample(p,f,pkg.Info,named,lenCall,f.Results[0],moved.Block,moved.Load,typedIRArchiveRootCutValueUses(f))
    badPlacement:=typedIRFocusedRootCutNamedLengthPlacement(p,f,pkg.Info,lenCall,moved,proof)
    earlier.Instrs,later.Instrs=oldEarlier,oldLater
    if ordinary!=nil||badFloor==nil||badPlacement==nil{t.Fatal("different ordinary-verifier-valid early named length pair",ordinary,badFloor,badPlacement)}
    if verifyTypedIR(p)!=nil{t.Fatal("restored actual continuation")}
    if _,e=prove();e!=nil{t.Fatal("restored actual named length",e)}
    var other IRValueID
    for _,op:=range f.Blocks[f.Entry].Instrs{if op.Op==IRZero&&len(op.Results)==1&&f.Values[op.Results[0]].Type==p.Symbols[length.Symbol].Type{other=op.Results[0]}}
    if other==0||other==length.Value{t.Fatal("missing earlier same-typed descriptor for copied len input")}
    lenOp:=&f.Blocks[block].Instrs[length.LengthInstruction];originalLen:=*lenOp
    copyLen:=typedIRRecoverCopiedInstruction(originalLen);copyLen.Inputs[0]=other;*lenOp=copyLen
    ordinary=verifyTypedIR(p);_,e=prove();*lenOp=originalLen
    if ordinary!=nil||e==nil{t.Fatal("different ordinary-verifier-valid earlier descriptor length sample",ordinary,e)}
    if _,e=prove();e!=nil{t.Fatal("restored actual named length",e)}
    var rawSlot IRSymbolID
    for _,id:=range f.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok&&o.Name()=="raw"&&p.Symbols[id].Type==p.Symbols[length.Symbol].Type{rawSlot=id}}
    if rawSlot==0||rawSlot==length.Symbol{t.Fatal("missing actual same-typed local raw slot")}
    place:=&f.Places[length.Place];oldPlace:=*place;place.Symbol=rawSlot
    ordinary=verifyTypedIR(p);_,e=prove();*place=oldPlace
    if ordinary!=nil||e==nil{t.Fatal("different ordinary-verifier-valid same-typed result slot substitution",ordinary,e)}
    if _,e=prove();e!=nil{t.Fatal("restored actual named slot length",e)}
    lenOp.Type=p.Symbols[f.Params[1]].Type
    ordinary=verifyTypedIR(p);_,e=prove();*lenOp=originalLen
    if e==nil{t.Fatal("different instruction length result type acquired proof",ordinary)}
    if verifyTypedIR(p)!=nil{t.Fatal("restored actual checked ordinary named result length")}
    if _,e=prove();e!=nil{t.Fatal("restored actual length producer",e)}
}
