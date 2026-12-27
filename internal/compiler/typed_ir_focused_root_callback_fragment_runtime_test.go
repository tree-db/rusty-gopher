package compiler

import(
 "encoding/json"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRNeutralCallbackDeclarations=`
import "errors"
type Value struct{ID uint32;Offset uint64}
type Walker struct{Values []Value;Mode uint8}
type State struct{Items []Value;IDs []uint32}
type Fault struct{}
func (*Fault) Error()string{return "stop"}
var Stop=errors.New("stop")
var Calls int
func (w *Walker) Each(fn func(Value)error)error{
 if w.Mode==1{return Stop}
 if w.Mode==3{
  for i:=len(w.Values);i>0;i--{
   Calls++
   if err:=fn(w.Values[i-1]);err!=nil{return err}
  }
  return nil
 }
 for _,v:=range w.Values{
  Calls++
  if err:=fn(v);err!=nil{return err}
  if w.Mode==2{return Stop}
 }
 if w.Mode==4{var fault *Fault;return fault}
 return nil
}
func Gather(w Walker,dst *State)error{
 var items []Value
 var ids []uint32
 err:=w.Each(func(v Value)error{
  if v.ID==0{return nil}
  items=append(items,v)
  ids=append(ids,v.ID)
  return nil
 })
 if err!=nil{return err}
 dst.Items=items
 dst.IDs=ids
 return nil
}
`
const typedIRNeutralCallbackGoDriver=`package main
import("fmt";"strings";"example.test/base")
type spec struct{label string;mode uint8;input []uint32}
var cases=[]spec{
 {"nil",0,nil},{"empty",0,[]uint32{}},{"filtered",0,[]uint32{0}},{"single",0,[]uint32{1}},
 {"growth",0,[]uint32{1,0,2,3,4,5}},{"reverse",3,[]uint32{1,0,2,3}},
 {"before",1,[]uint32{1,2}},{"after",2,[]uint32{1,2}},{"typed",4,[]uint32{1}},
}
func val(x uint32)base.Value{return base.Value{ID:x,Offset:uint64(x)*10}}
func values(s []base.Value)string{if len(s)==0{return "-"};out:=[]string{};for _,x:=range s{out=append(out,fmt.Sprintf("%d:%d",x.ID,x.Offset))};return strings.Join(out,",")}
func ids(s []uint32)string{if len(s)==0{return "-"};out:=[]string{};for _,x:=range s{out=append(out,fmt.Sprint(x))};return strings.Join(out,",")}
func hv(s []base.Value)string{return fmt.Sprintf("%t,%d,%d,%s",s==nil,len(s),cap(s),values(s))}
func hi(s []uint32)string{return fmt.Sprintf("%t,%d,%d,%s",s==nil,len(s),cap(s),ids(s))}
func main(){
 for _,c:=range cases{
  var input []base.Value
  if c.input!=nil{input=make([]base.Value,len(c.input));for i,x:=range c.input{input[i]=val(x)}}
  oldV:=[]base.Value{val(90),val(91),val(92)};oldI:=[]uint32{90,91,92}
  state:=base.State{Items:oldV[:2:3],IDs:oldI[:2:3]}
  base.Calls=0
  err:=base.Gather(base.Walker{Values:input,Mode:c.mode},&state)
  status:="foreign";if err==nil{status="nil"}else if err==base.Stop{status="stop"}else if err==(*base.Fault)(nil){status="typed"}
  a,b:=hv(state.Items),hi(state.IDs);allV,allI:=values(state.Items[:cap(state.Items)]),ids(state.IDs[:cap(state.IDs)])
  oldV[0]=val(70);oldI[0]=70
  oldA,oldB:=hv(state.Items),hi(state.IDs)
  if len(state.Items)>0{state.Items[0]=val(80)};if len(state.IDs)>0{state.IDs[0]=80}
  fmt.Printf("%s|%s|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s|%s\n",c.label,status,base.Calls,a,b,allV,allI,oldA,oldB,values(oldV),ids(oldI),hv(state.Items),hi(state.IDs))
 }
}
`
const typedIRNeutralCallbackExpected=`nil|nil|0|true,0,0,-|true,0,0,-|-|-|true,0,0,-|true,0,0,-|70:700,91:910,92:920|70,91,92|true,0,0,-|true,0,0,-
empty|nil|0|true,0,0,-|true,0,0,-|-|-|true,0,0,-|true,0,0,-|70:700,91:910,92:920|70,91,92|true,0,0,-|true,0,0,-
filtered|nil|1|true,0,0,-|true,0,0,-|-|-|true,0,0,-|true,0,0,-|70:700,91:910,92:920|70,91,92|true,0,0,-|true,0,0,-
single|nil|1|false,1,1,1:10|false,1,2,1|1:10|1,0|false,1,1,1:10|false,1,2,1|70:700,91:910,92:920|70,91,92|false,1,1,80:800|false,1,2,80
growth|nil|6|false,5,8,1:10,2:20,3:30,4:40,5:50|false,5,8,1,2,3,4,5|1:10,2:20,3:30,4:40,5:50,0:0,0:0,0:0|1,2,3,4,5,0,0,0|false,5,8,1:10,2:20,3:30,4:40,5:50|false,5,8,1,2,3,4,5|70:700,91:910,92:920|70,91,92|false,5,8,80:800,2:20,3:30,4:40,5:50|false,5,8,80,2,3,4,5
reverse|nil|4|false,3,4,3:30,2:20,1:10|false,3,4,3,2,1|3:30,2:20,1:10,0:0|3,2,1,0|false,3,4,3:30,2:20,1:10|false,3,4,3,2,1|70:700,91:910,92:920|70,91,92|false,3,4,80:800,2:20,1:10|false,3,4,80,2,1
before|stop|0|false,2,3,90:900,91:910|false,2,3,90,91|90:900,91:910,92:920|90,91,92|false,2,3,70:700,91:910|false,2,3,70,91|80:800,91:910,92:920|80,91,92|false,2,3,80:800,91:910|false,2,3,80,91
after|stop|1|false,2,3,90:900,91:910|false,2,3,90,91|90:900,91:910,92:920|90,91,92|false,2,3,70:700,91:910|false,2,3,70,91|80:800,91:910,92:920|80,91,92|false,2,3,80:800,91:910|false,2,3,80,91
typed|typed|1|false,2,3,90:900,91:910|false,2,3,90,91|90:900,91:910,92:920|90,91,92|false,2,3,70:700,91:910|false,2,3,70,91|80:800,91:910,92:920|80,91,92|false,2,3,80:800,91:910|false,2,3,80,91
`
const typedIRNeutralCallbackRustDriver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
mod go_interface;
mod go_interface_std;
mod go_fmt_scalar;
mod go_root_observation_abi;
@RUNTIME@
mod @MODULE@{include!("root.rs");include!("closure.rs");}
use go_memory::{Slice,Ptr};
use go_memory_types::{@VALUE@ as Value,@WALKER@ as Walker,@STATE@ as State};
use go_callable::Func;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use std::{cell::Cell,rc::Rc};
type Marker=Option<Rc<u8>>;
const STOP_INFO:TypeInfo=TypeInfo{key:TypeKey(0x55110001),name:"*errors.errorString",comparable:true};
const FAULT_INFO:TypeInfo=TypeInfo{key:TypeKey(0x55110002),name:"*base.Fault",comparable:true};
const ERROR:MethodKey=MethodKey(0x55110003);
fn marker(info:TypeInfo,value:Marker)->InterfaceValue{
 BoxBuilder::new(info,value,&[ERROR]).method(ERROR,|_:&Marker,():()|b"stop".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static STOP:InterfaceValue=marker(STOP_INFO,Some(Rc::new(1)));
 static FAULT:InterfaceValue=marker(FAULT_INFO,None);
 static CALLS:Cell<usize>=Cell::new(0);
}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @CUT@(receiver:Ptr<Walker>,callback:Func<(Value,),InterfaceValue>)->InterfaceValue{
  let w=receiver.deref_place().load();
  if w.@MODE@==1{return STOP.with(Clone::clone)}
  let invoke=|v:Value|{CALLS.with(|n|n.set(n.get()+1));callback.call_or((v,),go_callable::nil_call)};
  if w.@MODE@==3{
   for i in (0..w.@VALUES@.len()).rev(){let err=invoke(w.@VALUES@.get(i));if !err.is_nil(){return err}}
   return InterfaceValue::nil()
  }
  for i in 0..w.@VALUES@.len(){
   let err=invoke(w.@VALUES@.get(i));if !err.is_nil(){return err}
   if w.@MODE@==2{return STOP.with(Clone::clone)}
  }
  if w.@MODE@==4{return FAULT.with(Clone::clone)}
  InterfaceValue::nil()
 }
}
type GatherABI=fn(Walker,Ptr<State>)->InterfaceValue;
const GATHER:GatherABI=@MODULE@::@ROOT@::<Cut>;
fn val(x:u32)->Value{Value{@ID@:x,@OFFSET@:(x as u64)*10}}
fn values(s:&Slice<Value>)->String{if s.len()==0{return "-".to_string()}(0..s.len()).map(|i|{let x=s.get(i);format!("{}:{}",x.@ID@,x.@OFFSET@)}).collect::<Vec<_>>().join(",")}
fn ids(s:&Slice<u32>)->String{if s.len()==0{return "-".to_string()}(0..s.len()).map(|i|s.get(i).to_string()).collect::<Vec<_>>().join(",")}
fn hv(s:&Slice<Value>)->String{format!("{},{},{},{}",s.is_nil(),s.len(),s.cap(),values(s))}
fn hi(s:&Slice<u32>)->String{format!("{},{},{},{}",s.is_nil(),s.len(),s.cap(),ids(s))}
fn main(){
 let cases:[(&str,u8,Option<&[u32]>);9]=[
 ("nil",0,None),("empty",0,Some(&[])),("filtered",0,Some(&[0])),("single",0,Some(&[1])),
 ("growth",0,Some(&[1,0,2,3,4,5])),("reverse",3,Some(&[1,0,2,3])),
 ("before",1,Some(&[1,2])),("after",2,Some(&[1,2])),("typed",4,Some(&[1]))];
 for (label,mode,src) in cases{
  let input=match src{None=>Slice::default(),Some(v)=>Slice::literal(v.iter().map(|x|val(*x)).collect())};
  let old_v=Slice::literal(vec![val(90),val(91),val(92)]);let old_i=Slice::literal(vec![90u32,91,92]);
  let state=Ptr::new(State{@ITEMS@:old_v.view(None,Some(2),Some(3)),@IDS@:old_i.view(None,Some(2),Some(3))});
  CALLS.with(|n|n.set(0));
  let err=GATHER(Walker{@VALUES@:input,@MODE@:mode},state.clone());
  let status=if err.is_nil(){"nil"}else if STOP.with(|e|err.go_equal(e).unwrap()){"stop"}else if FAULT.with(|e|err.go_equal(e).unwrap()){"typed"}else{"foreign"};
  let out=state.deref_place().load();let v=out.@ITEMS@;let ids_out=out.@IDS@;
  let a=hv(&v);let b=hi(&ids_out);let all_v=values(&v.view(None,Some(v.cap()),None));let all_i=ids(&ids_out.view(None,Some(ids_out.cap()),None));
  old_v.set(0,val(70));old_i.set(0,70);
  let old_a=hv(&v);let old_b=hi(&ids_out);
  if v.len()>0{v.set(0,val(80))}if ids_out.len()>0{ids_out.set(0,80)}
  println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{}",label,status,CALLS.with(Cell::get),a,b,all_v,all_i,old_a,old_b,values(&old_v),ids(&old_i),hv(&v),hi(&ids_out));
 }
}
`
func TestTypedIRArchiveCapturedCallbackFragmentFreshNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 source:="package base\n"+typedIRNeutralCallbackDeclarations
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,
  middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var state base.State;_ = base.Gather(base.Walker{},&state)}\n",
  main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 rootID:="go.func/v1:example.test/base#Gather"
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
 os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only","--archive-admission-focus",rootID,
 "--archive-admission-focus-root-observation","--archive-admission-focus-cut-fragment","--archive-admission-local-fragment-append-profile",heapMode}
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0
 func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
 if e=log.Close();e!=nil{t.Fatal(e)}
 if got!=2{t.Fatal("different explicit root callback fragment report stop",got)}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("callback fragment emitted a project")}
 raw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticLocalFragmentAppendProfile!=heapMode||a.DiagnosticCheckedSource==nil||
  a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.GraphState!="not_built"||report.Emission!=nil||len(report.Functions)!=0{t.Fatal("different callback fragment source boundary")}
 focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
 if len(focus.Bodies)!=1||len(focus.Sites)!=3{t.Fatal("different exact checked callback source roster")}
 for j,text:=range []string{"append(items,v)","append(ids,v.ID)"}{
  start:=strings.Index(source,text)
  site:=focus.Sites[j+1].Site
  if start<0||strings.Count(source,text)!=1||site.Owner!=rootID||site.GoFile!=focus.Bodies[0].GoFile||
   site.GoSHA256!=externalSHA([]byte(source))||site.Start!=start||site.End!=start+len(text)||site.SHA256!=externalSHA([]byte(text))||
   site.ClosureDepth!=1||site.Name!="append"||focus.Sites[j+1].Boundary!="nested_closure"{t.Fatalf("different independent checked nested append source span: %+v",site)}
 }
 typedIRNeutralCallbackOrdinaryRangeArgument(t)
 ir:=focus.RootObservation
 if ir==nil||ir.Status!="local_callback_ir_observed"||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Callback==nil{t.Fatalf("different actual private callback fragment: %+v",ir)}
 r:=ir.Fragment.Callback
 if r.Schema!="go2rust-focused-root-callback-fragment/v1"||r.Root.ID!=rootID||r.Callback.SourceTerminals!=2||r.StartupAuthority||r.ApplicationAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||
  r.RootSHA256!=externalSHA([]byte(r.RootRust))||r.ClosureSHA256!=externalSHA([]byte(r.ClosureRust))||
  r.TypesSHA256!=externalSHA([]byte(r.TypesRust))||r.TraitSHA256!=externalSHA([]byte(r.TraitRust))||
  r.HeapProfile!=heapMode||r.HeapSHA256!=externalSHA([]byte(r.HeapReceipt)){t.Fatal("different complete callback source and heap receipt")}
 named:=map[string]typedIRFocusedMethodFragmentRecord{}
 for _,row:=range r.Records{for _,n:=range []string{"Value","Walker","State"}{if row.GoType=="example.test/base."+n{
  if named[n].Type!=0||row.GoOwner!="example.test/base"||row.RustName!=fmt.Sprintf("Record_%d",row.Type){t.Fatal("different checked nominal record",row)};named[n]=row
 }}}
 if len(named)!=3{t.Fatal("missing checked callback nominal record roster",named)}
 field:=func(n string,j int,goName,rustType string)string{
  row:=named[n];if len(row.Fields)!=2||j>=len(row.Fields){t.Fatal("different bounded neutral record",row)}
  f:=row.Fields[j];if f.Ordinal!=j||f.GoName!=goName||f.RustType!=rustType{t.Fatal("different actual checked field ABI",f)}
  return f.RustName
 }
 v,w,s:=named["Value"].RustName,named["Walker"].RustName,named["State"].RustName
 nominal:=func(n string)string{return "crate::go_memory_types::"+n}
 slice:=func(n string)string{return "crate::go_memory::Slice<"+n+">"}
 ptr:=func(n string)string{return "crate::go_memory::Ptr<"+nominal(n)+">"}
 want:= "crate::go_callable::Func<("+nominal(v)+",), crate::go_interface::InterfaceValue>"
 if len(r.Params)!=2||r.Params[0].RustType!=nominal(w)||r.Params[1].RustType!=ptr(s)||len(r.Results)!=1||r.Results[0].RustType!="crate::go_interface::InterfaceValue"||
  r.Cut.Receiver==nil||r.Cut.Receiver.RustType!=ptr(w)||len(r.Cut.Params)!=1||r.Cut.Params[0].RustType!=want||len(r.Cut.Results)!=1||r.Cut.Results[0]!=r.Results[0]||
  r.Cut.Calls!=1||!r.Cut.NeedsIndependentImplementation{t.Fatalf("different actual root/cut typed callback ABI: %+v",r.Cut)}
 trait:="pub trait RootCuts: 'static {\n    fn "+r.Cut.RustName+"(receiver: "+ptr(w)+", arg0: "+want+") -> crate::go_interface::InterfaceValue;\n}\n"
 if r.TraitRust!=trait{t.Fatal("different actual typed callback trait source")}
 // Reconstruct all nominal and underlying records, not just the three
 // transient record names consumed by the driver.
 type fieldWant struct{name,goType,rustType string}
 expectedFields:=map[string][]fieldWant{
  "ID":{{"ID","uint32","u32"},{"Offset","uint64","u64"}},
  "Values":{{"Values","[]example.test/base.Value",slice(nominal(v))},{"Mode","uint8","u8"}},
  "Items":{{"Items","[]example.test/base.Value",slice(nominal(v))},{"IDs","[]uint32",slice("u32")}},
 }
 var reconstructed strings.Builder
 seen:=map[string]bool{}
 if len(r.Records)<3||len(r.Records)>6{t.Fatal("different complete bounded record roster")}
 for _,row:=range r.Records{
  if row.RustName!=fmt.Sprintf("Record_%d",row.Type)||seen[row.RustName]||len(row.Fields)!=2{t.Fatal("different complete actual record identity",row)}
  seen[row.RustName]=true
  if row.GoOwner!=""&&row.GoOwner!="example.test/base"{t.Fatal("unexpected record owner",row)}
  if row.GoOwner==""&&!strings.HasPrefix(row.GoType,"struct{"){t.Fatal("unexpected underlying record",row)}
  if row.GoOwner!=""&&named[strings.TrimPrefix(row.GoType,"example.test/base.")].RustName!=row.RustName{t.Fatal("unexpected nominal record",row)}
  want:=expectedFields[row.Fields[0].GoName];if len(want)!=2{t.Fatal("different actual record field layout",row)}
  var text strings.Builder
  fmt.Fprintf(&text,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
  for j,f:=range want{
   got:=row.Fields[j];name:=fmt.Sprintf("f_%d_g_%s",j,f.name)
   if got.Ordinal!=j||got.GoName!=f.name||got.GoType!=f.goType||got.RustName!=name||got.RustType!=f.rustType{t.Fatal("different independent complete record field ABI",got)}
   fmt.Fprintf(&text,"    pub %s: %s,\n",name,f.rustType)
  }
  text.WriteString("}\n");if externalSHA([]byte(text.String()))!=row.RustSHA256{t.Fatal("different exact generated record source")}
  reconstructed.WriteString(text.String());reconstructed.WriteByte('\n')
 }
 if reconstructed.String()!=r.TypesRust{t.Fatal("different complete generated record type module")}

 replacements:=[]string{"@MODULE@",r.PackageModule,"@ROOT@",r.RootSymbol,"@CUT@",r.Cut.RustName,"@VALUE@",v,"@WALKER@",w,"@STATE@",s,
  "@ID@",field("Value",0,"ID","u32"),"@OFFSET@",field("Value",1,"Offset","u64"),
  "@VALUES@",field("Walker",0,"Values",slice(nominal(v))),"@MODE@",field("Walker",1,"Mode","u8"),
  "@ITEMS@",field("State",0,"Items",slice(nominal(v))),"@IDS@",field("State",1,"IDs",slice("u32"))}
 files:=map[string][]byte{"root.rs":[]byte(r.RootRust),"closure.rs":[]byte(r.ClosureRust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_observation_abi.rs":[]byte(r.TraitRust)}
 runtimeModule:="";known:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),
  "go_interface.rs":typedIRInterfaceRuntime,"go_interface_std.rs":typedIRInterfaceStdRuntime,"typed_ir_runtime.rs":[]byte(typedIRRustRuntime)}
 for _,asset:=range r.RuntimeSources{
  if _,exists:=files[asset.Path];exists||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different exact generated runtime source",asset.Path)}
  if expected,ok:=known[asset.Path];ok{if string(expected)!=asset.Source{t.Fatal("different actual tracked runtime",asset.Path)}}else if asset.Path!="go_fmt_scalar.rs"{t.Fatal("unexpected runtime source",asset.Path)}
  if asset.Path=="typed_ir_runtime.rs"{runtimeModule="mod typed_ir_runtime;"}
  files[asset.Path]=[]byte(asset.Source)
 }
 for _,name:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[name])==0{t.Fatal("missing exact runtime asset",name)}}
 replacements=append(replacements,"@RUNTIME@",runtimeModule)
 driver:=strings.NewReplacer(replacements...).Replace(typedIRNeutralCallbackRustDriver)
 if strings.Contains(driver,"@"){t.Fatal("different unresolved neutral compiler ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-callback-runtime");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"fragment.go":[]byte(source),"cmd/neutral/main.go":[]byte(typedIRNeutralCallbackGoDriver)},
   []string{heapBuildFlag},[]string{"callback"},map[string]string{"callback":typedIRNeutralCallbackExpected})
 q.runFragment(t,"callback",files)
}

 // Independently verify the ordinary body of a distinct small neutral
 // callee. The separately emitted caller fragment intentionally leaves
 // its own actual cut body unexpanded; this is not a cut implementation
 // receipt.
func typedIRNeutralCallbackOrdinaryRangeArgument(t *testing.T){
 t.Helper()
 const source=`package main
type Value struct{ID uint32;Offset uint64}
type Walker struct{Values []Value}
func(w *Walker) Each(fn func(Value)error)error{
 for _,v:=range w.Values{if err:=fn(v);err!=nil{return err}}
 return nil
}
func main(){w:=Walker{Values:[]Value{{1,2},{3,4}}};_ = w.Each(func(v Value)error{return nil})}
`
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,source)
 if p==nil||b==nil||verifyTypedIR(p)!=nil{t.Fatal("missing actual checked ordinary callback graph")}
 var f *IRFunction
 for _,candidate:=range p.Functions{if candidate!=nil&&candidate.Decl!=nil&&candidate.Decl.Name.Name=="Each"{if f!=nil{t.Fatal("duplicate actual ordinary helper")};f=candidate}}
 if f==nil||len(f.Params)!=1{t.Fatal("missing exact ordinary callback helper")}
 info:=p.SourcePackage(f.Package).Info
 var rangeNode *ast.RangeStmt;var callNode *ast.CallExpr
 ast.Inspect(f.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.RangeStmt:if rangeNode!=nil{t.Fatal("duplicate source range")};rangeNode=x
  case *ast.CallExpr:
   id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if ok&&info.Uses[id]==p.Symbols[f.Params[0]].Object{
    if callNode!=nil{t.Fatal("duplicate source callback call")};callNode=x
   }
  };return true
 })
 if rangeNode==nil||callNode==nil||len(callNode.Args)!=1{t.Fatal("missing exact source range callback site")}
 loopID,ok:=rangeNode.Value.(*ast.Ident);arg,yes:=ast.Unparen(callNode.Args[0]).(*ast.Ident)
 if !ok||!yes{t.Fatal("different range value source argument")}
 loopObj,ok:=info.Defs[loopID].(*types.Var)
 if !ok||info.Uses[arg]!=loopObj{t.Fatal("different exact checked current range variable")}
 count:=0
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRCall||op.Callee==0||op.Span!=p.SpanNode(callNode){continue}
  count++
  if len(op.Inputs)!=1||len(op.Results)!=1{t.Fatal("different exact ordinary terminal ABI")}
  matched:=0
  for k,producer:=range block.Instrs[:j]{
   if producer.Op!=IRLoad||len(producer.Results)!=1||producer.Results[0]!=op.Inputs[0]||len(producer.Places)!=1{continue}
   loadPlace:=f.Places[producer.Places[0]]
   if loadPlace.Kind!=IRPlaceSymbol||loadPlace.Symbol==0||p.Symbols[loadPlace.Symbol].Object!=loopObj||producer.Span!=p.SpanNode(arg){t.Fatal("different ordinary current range argument load")}
   stores:=0
   for _,prior:=range block.Instrs[:k]{if prior.Op==IRStore&&len(prior.Places)==1&&len(prior.Inputs)==1{
    dest:=f.Places[prior.Places[0]]
    if dest.Kind==IRPlaceSymbol&&dest.Symbol==loadPlace.Symbol{
     stores++
     nextRows:=0
     for _,head:=range f.Blocks[1:]{for _,next:=range head.Instrs{
      if next.Op==IRRangeNext&&len(next.Results)==3&&next.Results[2]==prior.Inputs[0]{
       if next.Span!=p.SpanNode(rangeNode)||head.Term.Kind!=IRBranch||len(head.Term.Targets)!=2||head.Term.Targets[0]!=block.ID||
        len(head.Term.Inputs)!=1||head.Term.Inputs[0]!=next.Results[0]{t.Fatal("different actual current iteration producer edge")}
       nextRows++
      }
     }}
     if nextRows!=1{t.Fatal("missing exact current range-value result input") }
    }
   }}
   if stores!=1{t.Fatal("different actual per-iteration range variable store before callback load",stores)}
   matched++
  }
  if matched!=1{t.Fatal("different exact ordinary callback ranged argument producer")}
 }}
 if count!=1{t.Fatal("different actual ordinary callback terminal census")}
}
