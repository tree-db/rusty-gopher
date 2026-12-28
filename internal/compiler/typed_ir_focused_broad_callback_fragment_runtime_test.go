package compiler

import(
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

// A neutral ordinary caller with a per-iteration captured slice, an
// outer captured slice, checked direct/method caller cuts and selected
// canonical endian and scalar slices sites. All Rust statements in
// Pack and its lexical callback are returned by the real renderer.
const typedIRBroadCallbackNeutralDecls=`
import("encoding/binary";"slices";"errors")
type Value struct{ID uint32;Offset uint64}
type Batch struct{Values []Value;Mode uint8}
type Walker struct{Values []Value;Mode uint8}
type Fault struct{}
func (*Fault)Error()string{return "stop"}
var Stop=errors.New("stop")
var SelectCalls,WalkCalls,CallbackCalls,AllowCalls int
func Select(mode uint8,scratch []byte)([]byte,bool,bool,error){
 SelectCalls++
 if mode==3{return nil,false,false,Stop}
 if mode==4{var e *Fault;return nil,false,false,e}
 scratch[0]=mode
 return scratch,true,true,nil
}
func NewWalker(values []Value,mode uint8)Walker{return Walker{Values:values,Mode:mode}}
func (w *Walker)Each(fn func(Value)error)error{
 WalkCalls++
 for _,v:=range w.Values{
  CallbackCalls++
  if err:=fn(v);err!=nil{return err}
  if w.Mode==1{return Stop}
 }
 return nil
}
func Allow(id uint32)bool{AllowCalls++;return id!=0}
func Pack(dst []byte,batches []Batch)([]byte,bool){
 type Group struct{Items []Value}
 var groups []Group
 var ids []uint32
 var scratch [4]byte
 total:=0
 for _,batch:=range batches{
  view,_,ok,err:=Select(batch.Mode,scratch[:2])
  if err!=nil||!ok||len(view)!=2{return nil,false}
  mode:=view[0]
  w:=NewWalker(batch.Values,mode)
  var per []Value
  walkErr:=w.Each(func(v Value)error{
   if !Allow(v.ID){return nil}
   per=append(per,v)
   ids=append(ids,v.ID)
   return nil
  })
  if walkErr!=nil{return nil,false}
  if len(per)==0{continue}
  groups=append(groups,Group{Items:per})
  total+=len(per)
 }
 if len(ids)==0{return nil,false}
 slices.Sort(ids)
 ids=slices.Compact(ids)
 need:=4+total*10
 if cap(dst)<need{dst=make([]byte,need)}else{dst=dst[:need]}
 binary.LittleEndian.PutUint32(dst[:4],uint32(len(ids)))
 off:=4
 for _,group:=range groups{
  for _,v:=range group.Items{
   idx,ok:=slices.BinarySearch(ids,v.ID)
   if !ok{return nil,false}
   binary.BigEndian.PutUint16(dst[off:off+2],uint16(idx))
   binary.LittleEndian.PutUint64(dst[off+2:off+10],v.Offset)
   off+=10
  }
 }
 return dst,true
}
`
const typedIRBroadCallbackNeutralGo=`package main
import("fmt";"encoding/hex"; "example.test/base")
type spec struct{label string;batches []base.Batch;capacity,start,length int}
func b(mode uint8,values ...base.Value)base.Batch{return base.Batch{Values:values,Mode:mode}}
func v(id uint32,offset uint64)base.Value{return base.Value{ID:id,Offset:offset}}
func hx(s []byte)string{if len(s)==0{return "-"};return hex.EncodeToString(s)}
func main(){
 cases:=[]spec{
 {"nil",nil,-1,0,0},{"filtered",[]base.Batch{b(0,v(0,12))},7,1,2},{"one",[]base.Batch{b(0,v(2,20))},3,1,1},
 {"two",[]base.Batch{b(0,v(2,20),v(1,10)),b(0,v(2,21),v(3,30))},50,2,5},
 {"two_growth",[]base.Batch{b(0,v(2,20),v(1,10)),b(0,v(2,21),v(3,30))},9,1,2},
 {"maximum",[]base.Batch{b(0,v(4294967295,18446744073709551615))},14,0,0},
 {"callback_stop",[]base.Batch{b(1,v(1,10),v(2,20))},17,1,2},
 {"select_stop",[]base.Batch{b(3,v(1,10))},17,1,2},{"typed_nil",[]base.Batch{b(4,v(2,20))},17,1,2},
 }
 for _,c:=range cases{
  var arena,dst []byte
  if c.capacity>=0{arena=make([]byte,c.start+c.capacity+2);for i:=range arena{arena[i]=0xaa};dst=arena[c.start:c.start+c.length:c.start+c.capacity]}
  base.SelectCalls,base.WalkCalls,base.CallbackCalls,base.AllowCalls=0,0,0,0
  out,ok:=base.Pack(dst,c.batches)
  before,old:=hx(out),hx(arena);if arena!=nil{arena[c.start]=0x55};after:=hx(out)
  if len(out)>0{out[0]=0x77}
  fmt.Printf("%s|%t|%t|%d|%d|%s|%s|%s|%s|%s|%d,%d,%d,%d\n",c.label,ok,out==nil,len(out),cap(out),before,old,after,hx(arena),hx(out),base.SelectCalls,base.WalkCalls,base.CallbackCalls,base.AllowCalls)
 }
}
`
const typedIRBroadCallbackNeutralExpected=`nil|false|true|0|0|-|-|-|-|-|0,0,0,0
filtered|false|true|0|0|-|aaaaaaaaaaaaaaaaaaaa|-|aa55aaaaaaaaaaaaaaaa|-|1,1,1,1
one|true|false|14|14|0100000000001400000000000000|aaaaaaaaaaaa|0100000000001400000000000000|aa55aaaaaaaa|7700000000001400000000000000|1,1,1,1
two|true|false|44|50|030000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|aaaa030000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000aaaaaaaaaaaaaaaa|550000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|aaaa770000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000aaaaaaaaaaaaaaaa|770000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|2,2,4,4
two_growth|true|false|44|44|030000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|aaaaaaaaaaaaaaaaaaaaaaaa|030000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|aa55aaaaaaaaaaaaaaaaaaaa|770000000001140000000000000000000a000000000000000001150000000000000000021e00000000000000|2,2,4,4
maximum|true|false|14|14|010000000000ffffffffffffffff|010000000000ffffffffffffffffaaaa|550000000000ffffffffffffffff|770000000000ffffffffffffffffaaaa|770000000000ffffffffffffffff|1,1,1,1
callback_stop|false|true|0|0|-|aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|aa55aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|1,1,1,1
select_stop|false|true|0|0|-|aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|aa55aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|1,0,0,0
typed_nil|false|true|0|0|-|aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|aa55aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa|-|1,0,0,0
`
const typedIRBroadCallbackNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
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
use go_callable::Func;
use go_interface::{BoxBuilder,EqualityFault,InterfaceValue,TypeInfo,TypeKey,MethodKey};
use go_memory_types::{@VALUE@ as Value,@BATCH@ as Batch,@WALKER@ as Walker};
use std::{cell::Cell,rc::Rc};
type Marker=Option<Rc<u8>>;
const STOP_INFO:TypeInfo=TypeInfo{key:TypeKey(0x55120001),name:"*errors.errorString",comparable:true};
const FAULT_INFO:TypeInfo=TypeInfo{key:TypeKey(0x55120002),name:"*base.Fault",comparable:true};
const ERROR:MethodKey=MethodKey(0x55120003);
fn marker(info:TypeInfo,value:Marker)->InterfaceValue{
 BoxBuilder::new(info,value,&[ERROR]).method(ERROR,|_:&Marker,():()|b"stop".to_vec())
 .comparable(|a,b|Ok::<bool,EqualityFault>(match(a,b){(None,None)=>true,(Some(x),Some(y))=>Rc::ptr_eq(x,y),_=>false}))
 .key_validator(|_|Ok::<(),EqualityFault>(())).finish()
}
thread_local!{
 static STOP:InterfaceValue=marker(STOP_INFO,Some(Rc::new(1)));
 static FAULT:InterfaceValue=marker(FAULT_INFO,None);
 static COUNTS:Cell<(u32,u32,u32,u32)>=Cell::new((0,0,0,0));
}
fn count(which:usize){COUNTS.with(|c|{let(a,b,d,e)=c.get();let x=match which{0=>(a+1,b,d,e),1=>(a,b+1,d,e),2=>(a,b,d+1,e),_=>(a,b,d,e+1)};c.set(x)})}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @SELECT@(mode:u8,scratch:Slice<u8>)->(Slice<u8>,bool,bool,InterfaceValue){
  count(0);
  if mode==3{return(Slice::default(),false,false,STOP.with(Clone::clone))}
  if mode==4{return(Slice::default(),false,false,FAULT.with(Clone::clone))}
  scratch.set(0,mode);
  (scratch,true,true,InterfaceValue::nil())
 }
 fn @NEW@(values:Slice<Value>,mode:u8)->Walker{Walker{@VALUES@:values,@MODE@:mode}}
 fn @ALLOW@(id:u32)->bool{count(3);id!=0}
 fn @EACH@(receiver:Ptr<Walker>,callback:Func<(Value,),InterfaceValue>)->InterfaceValue{
  count(1);let w=receiver.deref_place().load();
  for i in 0..w.@VALUES@.len(){
   count(2);let err=callback.call_or((w.@VALUES@.get(i),),go_callable::nil_call);
   if !err.is_nil(){return err}
   if w.@MODE@==1{return STOP.with(Clone::clone)}
  }
  InterfaceValue::nil()
 }
}
type PackABI=fn(Slice<u8>,Slice<Batch>)->(Slice<u8>,bool);
const PACK:PackABI=@MODULE@::@ROOT@::<Cut>;
fn v(id:u32,offset:u64)->Value{Value{@ID@:id,@OFFSET@:offset}}
fn b(mode:u8,values:Vec<Value>)->Batch{Batch{@VALUES@:Slice::literal(values),@MODE@:mode}}
fn hx(s:&Slice<u8>)->String{if s.len()==0{return "-".to_string()}(0..s.len()).map(|i|format!("{:02x}",s.get(i))).collect::<Vec<_>>().concat()}
fn main(){
 let cases:Vec<(&str,Option<Vec<Batch>>,i64,i64,i64)>=vec![
 ("nil",None,-1,0,0),("filtered",Some(vec![b(0,vec![v(0,12)])]),7,1,2),("one",Some(vec![b(0,vec![v(2,20)])]),3,1,1),
 ("two",Some(vec![b(0,vec![v(2,20),v(1,10)]),b(0,vec![v(2,21),v(3,30)])]),50,2,5),
 ("two_growth",Some(vec![b(0,vec![v(2,20),v(1,10)]),b(0,vec![v(2,21),v(3,30)])]),9,1,2),
 ("maximum",Some(vec![b(0,vec![v(u32::MAX,u64::MAX)])]),14,0,0),
 ("callback_stop",Some(vec![b(1,vec![v(1,10),v(2,20)])]),17,1,2),
 ("select_stop",Some(vec![b(3,vec![v(1,10)])]),17,1,2),("typed_nil",Some(vec![b(4,vec![v(2,20)])]),17,1,2)];
 for(label,input,capacity,start,length) in cases{
  let batches=match input{None=>Slice::default(),Some(v)=>Slice::literal(v)};
  let arena:Slice<u8>=if capacity<0{Slice::default()}else{Slice::literal(vec![0xaau8;(start+capacity+2)as usize])};
  let dst=if capacity<0{Slice::default()}else{arena.view(Some(start),Some(start+length),Some(start+capacity))};
  COUNTS.with(|c|c.set((0,0,0,0)));
  let(out,ok)=PACK(dst,batches);
  let before=hx(&out);let old=hx(&arena);
  if !arena.is_nil(){arena.set(start,0x55)}let after=hx(&out);
  if out.len()>0{out.set(0,0x77)}
  let(a,b,c,d)=COUNTS.with(Cell::get);
  println!("{}|{}|{}|{}|{}|{}|{}|{}|{}|{}|{},{},{},{}",label,ok,out.is_nil(),out.len(),out.cap(),before,old,after,hx(&arena),hx(&out),a,b,c,d);
 }
}
`

func TestTypedIRArchiveBroadCallbackFragmentFreshNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 source:="package base\n"+typedIRBroadCallbackNeutralDecls
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){_,_=base.Pack(nil,nil)}\n",
  main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 rootID:="go.func/v1:example.test/base#Pack"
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
 if got!=2{t.Fatal("different explicit broad callback source fragment report stop",got)}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("broad callback emitted a project")}
 raw,e:=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticLocalFragmentAppendProfile!=heapMode||a.DiagnosticCheckedSource==nil||
  a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.GraphState!="not_built"||report.Emission!=nil||len(report.Functions)!=0{t.Fatal("different broad callback report boundary")}
 focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
 ir:=focus.RootObservation
 if ir==nil||ir.Status!="local_callback_broad_ir_observed"||ir.RootCallbackBroad==nil||ir.Fragment==nil||
  ir.Fragment.Status!="fragment_rendered"||ir.Fragment.BroadCallback==nil{t.Fatalf("different actual broad callback fragment: %+v",ir)}
 r:=ir.Fragment.BroadCallback
 if r.Schema!="go2rust-focused-broad-callback-fragment/v1"||r.Root.ID!=rootID||r.Root.GoSHA256!=externalSHA([]byte(source))||
  r.StartupAuthority||r.ApplicationAuthority||r.ProviderAuthority||r.CutImplementationAuthority||r.ExecutionAuthority||
  r.RootSHA256!=externalSHA([]byte(r.RootRust))||r.ClosureSHA256!=externalSHA([]byte(r.ClosureRust))||
  r.TypesSHA256!=externalSHA([]byte(r.TypesRust))||r.TraitSHA256!=externalSHA([]byte(r.TraitRust))||
  r.HeapProfile!=heapMode||r.HeapSHA256!=externalSHA([]byte(r.HeapReceipt)){t.Fatal("different actual generated source/ABI/heap receipt")}
 if len(r.Callback.Frames)!=2||len(r.Callback.Sites)!=len(focus.Sites)||len(r.Callback.Captures)!=2||r.Callback.SourceTerminals!=1||len(r.Cuts)!=4{t.Fatal("different full checked broad callback source/physical receipt")}
 rootFrame,child:=r.Callback.Frames[0],r.Callback.Frames[1]
 if rootFrame.Blocks<4||rootFrame.Closure!=0||child.Closure==0||child.Operations["append"]!=2||
  !r.Callback.Captures[0].LoopLocal||r.Callback.Captures[1].LoopLocal{t.Fatal("different exact actual loop/local callback frames",r.Callback)}
 nested:=map[string]bool{"Allow(v.ID)":false,"append(per,v)":false,"append(ids,v.ID)":false}
 for _,site:=range r.Callback.Sites{
  x:=site.Source
  if x.Start<0||x.End<=x.Start||x.End>len(source)||x.GoSHA256!=externalSHA([]byte(source))||
   externalSHA([]byte(source[x.Start:x.End]))!=x.SHA256||x.Owner!=rootID{t.Fatal("different independently checked source span",x)}
  if x.ClosureDepth==1{
   key:=source[x.Start:x.End];seen,ok:=nested[key]
   if !ok||seen||site.Frame!=child.Symbol{t.Fatal("different exact lexical callback source and frame",site)};nested[key]=true
  }
 }
 for _,seen:=range nested{if !seen{t.Fatal("missing original lexical callback source span")}}
 named:=map[string]typedIRFocusedMethodFragmentRecord{}
 for _,row:=range r.Records{
  for _,n:=range []string{"Value","Batch","Walker","Group"}{if row.GoType=="example.test/base."+n{
   if named[n].Type!=0||row.GoOwner!="example.test/base"{t.Fatal("different actual nominal record",row)};named[n]=row
  }}
 }
 if len(named)!=4{t.Fatal("incomplete named broad callback records",named)}
 nominal:=func(n string)string{return "crate::go_memory_types::"+named[n].RustName}
 slice:=func(n string)string{return "crate::go_memory::Slice<"+n+">"}
 ptr:=func(n string)string{return "crate::go_memory::Ptr<"+nominal(n)+">"}
 fields:=map[string][]struct{name,goType,rustType string}{
  "Value":{{"ID","uint32","u32"},{"Offset","uint64","u64"}},
  "Batch":{{"Values","[]example.test/base.Value",slice(nominal("Value"))},{"Mode","uint8","u8"}},
  "Walker":{{"Values","[]example.test/base.Value",slice(nominal("Value"))},{"Mode","uint8","u8"}},
  "Group":{{"Items","[]example.test/base.Value",slice(nominal("Value"))}},
 }
 var rebuilt strings.Builder
 seenRecords:=map[string]bool{}
 for _,row:=range r.Records{
  if row.RustName!=fmt.Sprintf("Record_%d",row.Type)||seenRecords[row.RustName]{t.Fatal("different physical generated record",row)}
  seenRecords[row.RustName]=true
  var want []struct{name,goType,rustType string}
  if row.GoOwner=="example.test/base"{
   key:=strings.TrimPrefix(row.GoType,"example.test/base.");want=fields[key]
   if len(want)==0||named[key].Type!=row.Type{t.Fatal("unexpected actual named source record",row)}
  }else if row.GoOwner=="encoding/binary"{
   if row.GoType!="encoding/binary.littleEndian"&&row.GoType!="encoding/binary.bigEndian"{t.Fatal("different actual stock receiver record",row)}
  }else if row.GoOwner==""{
   if !strings.HasPrefix(row.GoType,"struct{"){t.Fatal("unexpected actual underlying record",row)}
   if len(row.Fields)>0{switch row.Fields[0].GoName{case "ID":want=fields["Value"];case "Values":want=fields["Batch"];case "Items":want=fields["Group"];default:t.Fatal("unexpected actual underlying record field",row)}}
  }else{t.Fatal("unexpected actual record source owner",row)}
  if len(want)!=len(row.Fields){t.Fatal("different physical complete record field roster",row)}
  var text strings.Builder;fmt.Fprintf(&text,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",row.RustName)
  for j,x:=range want{
   y:=row.Fields[j];n:=fmt.Sprintf("f_%d_g_%s",j,x.name)
   if y.Ordinal!=j||y.GoName!=x.name||y.GoType!=x.goType||y.RustName!=n||y.RustType!=x.rustType{t.Fatal("different independent complete record field ABI",y)}
   fmt.Fprintf(&text,"    pub %s: %s,\n",n,x.rustType)
  }
  text.WriteString("}\n");if externalSHA([]byte(text.String()))!=row.RustSHA256{t.Fatal("different exact generated record source")}
  rebuilt.WriteString(text.String());rebuilt.WriteByte('\n')
 }
 if rebuilt.String()!=r.TypesRust{t.Fatal("different complete generated type module")}
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{
  if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true
 }
 if !abi(r.Params,slice("u8"),slice(nominal("Batch")))||!abi(r.Results,slice("u8"),"bool"){t.Fatal("different actual Pack ABI")}
 errABI:="crate::go_interface::InterfaceValue"
 callbackABI:="crate::go_callable::Func<("+nominal("Value")+",), "+errABI+">"
 replacements:=[]string{"@MODULE@",r.PackageModule,"@ROOT@",r.RootSymbol,"@VALUE@",named["Value"].RustName,"@BATCH@",named["Batch"].RustName,"@WALKER@",named["Walker"].RustName,
  "@ID@","f_0_g_ID","@OFFSET@","f_1_g_Offset","@VALUES@","f_0_g_Values","@MODE@","f_1_g_Mode"}
 cutNames:=map[string]bool{}
 for _,cut:=range r.Cuts{
  name:=cut.Declaration.Function
  if cutNames[name]||cut.Calls!=1||!cut.NeedsIndependentImplementation{t.Fatal("different exact caller-cut roster",cut)}
  cutNames[name]=true
  good:=false
  switch name{
  case "Select":good=cut.Receiver==nil&&abi(cut.Params,"u8",slice("u8"))&&abi(cut.Results,slice("u8"),"bool","bool",errABI);replacements=append(replacements,"@SELECT@",cut.RustName)
  case "NewWalker":good=cut.Receiver==nil&&abi(cut.Params,slice(nominal("Value")),"u8")&&abi(cut.Results,nominal("Walker"));replacements=append(replacements,"@NEW@",cut.RustName)
  case "Allow":good=cut.Receiver==nil&&abi(cut.Params,"u32")&&abi(cut.Results,"bool");replacements=append(replacements,"@ALLOW@",cut.RustName)
  case "Each":good=cut.Receiver!=nil&&cut.Receiver.RustType==ptr("Walker")&&abi(cut.Params,callbackABI)&&abi(cut.Results,errABI);replacements=append(replacements,"@EACH@",cut.RustName)
  }
  if !good{t.Fatal("different exact typed cut ABI",cut)}
 }
 if len(cutNames)!=4||len(r.StockSelected)!=3||len(r.StockCompiled)!=3||len(r.StockSources)!=10{t.Fatal("different exact source stock/cut roster",r.StockSelected,r.StockSources)}
 files:=map[string][]byte{"root.rs":[]byte(r.RootRust),"closure.rs":[]byte(r.ClosureRust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_observation_abi.rs":[]byte(r.TraitRust)}
 runtimeModule:="";known:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),
  "go_interface.rs":typedIRInterfaceRuntime,"go_interface_std.rs":typedIRInterfaceStdRuntime,"typed_ir_runtime.rs":[]byte(typedIRRustRuntime)}
 for _,asset:=range r.RuntimeSources{
  if _,exists:=files[asset.Path];exists||asset.SHA256!=externalSHA([]byte(asset.Source)){t.Fatal("different exact generated runtime",asset.Path)}
  if expected,ok:=known[asset.Path];ok{if string(expected)!=asset.Source{t.Fatal("different actual tracked runtime",asset.Path)}}else if asset.Path!="go_fmt_scalar.rs"{t.Fatal("unexpected runtime source",asset.Path)}
  if asset.Path=="typed_ir_runtime.rs"{runtimeModule="mod typed_ir_runtime;"}
  files[asset.Path]=[]byte(asset.Source)
 }
 for _,name:=range []string{"go_memory.rs","go_callable.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{if len(files[name])==0{t.Fatal("missing actual runtime asset",name)}}
 replacements=append(replacements,"@RUNTIME@",runtimeModule)
 driver:=strings.NewReplacer(replacements...).Replace(typedIRBroadCallbackNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved neutral actual source ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-broad-callback-runtime");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),"fragment.go":[]byte(source),"cmd/neutral/main.go":[]byte(typedIRBroadCallbackNeutralGo)},
  []string{heapBuildFlag},[]string{"broad"},map[string]string{"broad":typedIRBroadCallbackNeutralExpected})
 q.runFragment(t,"broad",files)
}
