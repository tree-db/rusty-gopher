package compiler

import(
 "encoding/json"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRScalarRuntimeBase=`package base
var Limit int64=100
`
const typedIRScalarRuntimeMiddle=`package middle
import "example.test/base"
const Fee=7
func Probe(n uint32)bool{
 if base.Limit<=0{return false}
 widened:=int64(n)+int64(Fee)
 return widened>base.Limit
}
`
const typedIRScalarRuntimeNative=`package main
import("fmt";"example.test/base";"example.test/middle")
func main(){
 for _,x:=range []struct{label string;n uint32;limit int64}{
  {"negative",0,-1},{"min",0,-9223372036854775808},{"zero",0,0},
  {"below",0,6},{"equal",0,7},{"above",0,8},{"one_below",1,7},{"one_equal",1,8},
  {"max_below",4294967295,4294967301},{"max_equal",4294967295,4294967302},{"max_above",4294967295,4294967303},{"huge_limit",4294967295,9223372036854775807},
 }{base.Limit=x.limit;fmt.Printf("%s|%t\n",x.label,middle.Probe(x.n))}
}
`
const typedIRScalarRuntimeExpected=`negative|false
min|false
zero|false
below|true
equal|false
above|false
one_below|true
one_equal|false
max_below|true
max_equal|false
max_above|false
huge_limit|false
`
const typedIRScalarRuntimeRust=`#![allow(dead_code,non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments)]
mod root; mod go_root_observation_abi; @RUNTIME@
use std::cell::Cell;
thread_local!{static VALUES:Cell<[i64;2]>=const{Cell::new([0,0])}; static COUNT:Cell<usize>=const{Cell::new(0)};}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @READ@()->i64{COUNT.with(|count|{let i=count.get();assert!(i<2);count.set(i+1);VALUES.with(|v|v.get()[i])})}
}
fn observe(n:u32,first:i64,second:i64,want_reads:usize)->bool{
 VALUES.with(|x|x.set([first,second]));COUNT.with(|x|x.set(0));
 let result=root::@ROOT@::<Cut>(n);
 COUNT.with(|x|assert_eq!(x.get(),want_reads));result
}
fn main(){
 for (label,n,v) in [
  ("negative",0u32,-1i64),("min",0,i64::MIN),("zero",0,0),("below",0,6),("equal",0,7),("above",0,8),
  ("one_below",1,7),("one_equal",1,8),("max_below",u32::MAX,4294967301),("max_equal",u32::MAX,4294967302),
  ("max_above",u32::MAX,4294967303),("huge_limit",u32::MAX,i64::MAX),
 ]{println!("{}|{}",label,observe(n,v,v,if v<=0{1}else{2}));}
 // Rust-only scripted caller ABI controls: no stdout and no Go
 // concurrent/racy-mutability equivalence claim. Each reached
 // original scalar read must independently call the adapter.
 assert!(observe(0,8,1,2));assert!(!observe(0,1,100,2));assert!(!observe(0,0,1,1));assert!(!observe(0,-1,1,1));
}
`
func TestTypedIRFocusedReadOnlyScalarFragmentFreshNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRScalarRuntimeBase,middle:typedIRScalarRuntimeMiddle,
  main:`package main
import "example.test/middle"
func main(){_ = middle.Probe(0)}
`})
 root:="go.func/v1:example.test/middle#Probe"
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
  "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
  "--archive-admission-focus",root,"--archive-admission-focus-root-observation","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private scalar source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private scalar fragment emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusRootObservation||!a.DiagnosticFocusCutFragment||
  a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different actual scalar source-only emission scope")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootObservation
 if ir==nil||ir.Root!=root||ir.Status!="local_ir_observed"||ir.ReadOnlyScalar==nil||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Receipt==nil{t.Fatal("actual neutral checked source did not emit scalar fragment",ir)}
 r:=ir.Fragment.Receipt
 if r.ReadOnlyScalar==nil||len(r.ReadOnlyScalar.ScalarReads)!=2||len(r.ScalarMethods)!=1||r.ScalarMethods[0].Calls!=2||!r.ScalarMethods[0].NeedsIndependentImplementation||
  len(r.Params)!=1||r.Params[0].GoType!="uint32"||r.Params[0].RustType!="u32"||len(r.Results)!=1||r.Results[0].GoType!="bool"||r.Results[0].RustType!="bool"||
  len(r.Cuts)!=0||len(r.Records)!=0||len(r.StockSourceSHA256)!=0||len(r.StockSelectedGoFiles)!=0||len(r.StockCompiledGoFiles)!=0||r.MutableFormalIndex!=-1||
  r.CallerErrorParameter!=""||r.CallerErrorLoads!=0||r.TypesRust!=""||r.TypesRustSHA256!=externalSHA(nil)||
  r.RustSHA256!=externalSHA([]byte(r.Rust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust))||
  r.StartupAuthority||r.ApplicationAuthority||r.ProviderAuthority||r.CutImplementationAuthority||r.ExecutionAuthority{t.Fatal("different exact actual scalar fragment ABI/receipt",r)}
 first,last:=r.ReadOnlyScalar.ScalarReads[0],r.ReadOnlyScalar.ScalarReads[1];method:=r.ScalarMethods[0]
 if first.Symbol!=last.Symbol||first.Place==last.Place||first.Value==last.Value||first.Block==last.Block||
  first.CompareOperand!=0||last.CompareOperand!=1||first.Variable!="Limit"||last.Variable!="Limit"||first.GoOwner!="example.test/base"||last.GoOwner!=first.GoOwner||
  !first.CallerOwnedRead||!last.CallerOwnedRead||method.Symbol!=first.Symbol||method.Result.GoType!="int64"||method.Result.RustType!="i64"||method.RustName==""{t.Fatal("different actual repeated caller scalar identities",r)}
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_root_observation_abi.rs":[]byte(r.CutTraitRust)}
 rt:="";for _,item:=range r.RuntimeSources{
  if files[item.Path]!=nil||item.SHA256!=externalSHA([]byte(item.Source)){t.Fatal("different exact scalar runtime source",item.Path)}
  switch item.Path{case "go_memory.rs":rt+="mod go_memory; ";case "typed_ir_runtime.rs":rt+="mod typed_ir_runtime; ";default:t.Fatal("unexpected scalar runtime asset",item.Path)}
  files[item.Path]=[]byte(item.Source)
 }
 driver:=strings.NewReplacer("@ROOT@",r.RustSymbol,"@READ@",method.RustName,"@RUNTIME@",rt).Replace(typedIRScalarRuntimeRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved actual generated scalar ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-readonly-scalar-runtime");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRScalarRuntimeBase),
  "middle/middle.go":[]byte(typedIRScalarRuntimeMiddle),"cmd/neutral/main.go":[]byte(typedIRScalarRuntimeNative)},nil,[]string{"scalar"},map[string]string{"scalar":typedIRScalarRuntimeExpected})
 q.runFragment(t,"scalar",files)
}
