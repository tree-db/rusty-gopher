package compiler

import(
 "encoding/json"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)
const typedIRLexicalRuntimeBase=`package base
const Marker="base"`
const typedIRLexicalRuntimeMiddle=`package middle
import("path/filepath";"strings")
var calls int
func checked(id uint32)bool{calls++;return id!=0}
func Reset(){calls=0}
func Calls()int{return calls}
func Probe(id uint32,name string)bool{
 if name==""||!checked(id){return false}
 if name[0]=='/'{
  if pos:=strings.LastIndexByte(name,'/');pos>=0&&strings.HasSuffix(name[:pos],"/stage"){name=name[pos+1:]}
 }
 if vol:=filepath.VolumeName(name);vol!=""{name=name[len(vol):]}
 return filepath.Base(filepath.Dir(name))=="hold"
}
func UnsafeIndex(id uint32,name string)bool{return checked(id)&&name[0]=='x'}
func UnsafeView(id uint32,name string)bool{return checked(id)&&name[:1]=="x"}
`
const typedIRLexicalRuntimeNative=`package main
import("fmt";"example.test/middle")
func main(){
 for _,x:=range []struct{label string;id uint32;raw string}{
 {"empty",1,""},
{"id_zero",0,"/hold/x"},
{"relative",1,"hold/x"},
{"absolute",1,"/hold/x"},
{"dots",2,"/hold/./x"},
{"dotdot",3,"/hold/../x"},
{"double",4,"//hold//x"},
{"trailing",1,"/hold/x/"},
{"only",1,"hold"},
{"root",1,"////"},
{"stage",1,"/stage/file"},
{"nested_stage",1,"/hold/stage/x"},
{"drive",1,"C:/hold/x"},
{"uncish",1,"\\\\hold\\x"},
{"nul",1,"/hold/\x00x"},
{"rawff",1,"/hold/\xff"},
{"raw80",1,"\x80/hold/x"},
{"nonutf",1,"/h\xffld/x"},
{"stage_dot",1,"/stage/."},
{"relative_tail",1,"stage/hold/x"},
 }{middle.Reset();result:=middle.Probe(x.id,x.raw);fmt.Printf("%s|%t|%d\n",x.label,result,middle.Calls())}
}
`
const typedIRLexicalRuntimeExpected=`empty|false|0
id_zero|false|1
relative|true|1
absolute|true|1
dots|true|1
dotdot|false|1
double|true|1
trailing|false|1
only|false|1
root|false|1
stage|false|1
nested_stage|false|1
drive|true|1
uncish|false|1
nul|true|1
rawff|true|1
raw80|true|1
nonutf|false|1
stage_dot|false|1
relative_tail|true|1
`
const typedIRLexicalRuntimeRust=`#![allow(dead_code,non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments)]
mod root;mod go_root_observation_abi;mod byte_lexical; @RUNTIME@
use std::cell::Cell;
thread_local!{static COUNT:Cell<usize>=const{Cell::new(0)};}
struct Cut;
impl go_root_observation_abi::RootCuts for Cut{
 fn @CHECKED@(id:u32)->bool{COUNT.with(|c|c.set(c.get()+1));id!=0}
 fn @LAST@(raw:Vec<u8>,v:u8)->i64{raw.iter().rposition(|&b|b==v).map_or(-1,|i|i as i64)}
 fn @SUFFIX@(raw:Vec<u8>,suffix:Vec<u8>)->bool{byte_lexical::has_suffix(&raw,&suffix)}
 fn @VOLUME@(_raw:Vec<u8>)->Vec<u8>{Vec::new()}
 fn @BASE@(raw:Vec<u8>)->Vec<u8>{byte_lexical::base(&raw)}
 fn @DIR@(raw:Vec<u8>)->Vec<u8>{byte_lexical::dir(&raw)}
}
fn main(){
 for (label,id,raw) in [
 ("empty",1u32,b"".as_slice()),
("id_zero",0u32,b"/hold/x".as_slice()),
("relative",1u32,b"hold/x".as_slice()),
("absolute",1u32,b"/hold/x".as_slice()),
("dots",2u32,b"/hold/./x".as_slice()),
("dotdot",3u32,b"/hold/../x".as_slice()),
("double",4u32,b"//hold//x".as_slice()),
("trailing",1u32,b"/hold/x/".as_slice()),
("only",1u32,b"hold".as_slice()),
("root",1u32,b"////".as_slice()),
("stage",1u32,b"/stage/file".as_slice()),
("nested_stage",1u32,b"/hold/stage/x".as_slice()),
("drive",1u32,b"C:/hold/x".as_slice()),
("uncish",1u32,b"\\\\hold\\x".as_slice()),
("nul",1u32,b"/hold/\x00x".as_slice()),
("rawff",1u32,b"/hold/\xff".as_slice()),
("raw80",1u32,b"\x80/hold/x".as_slice()),
("nonutf",1u32,b"/h\xffld/x".as_slice()),
("stage_dot",1u32,b"/stage/.".as_slice()),
("relative_tail",1u32,b"stage/hold/x".as_slice()),
 ]{COUNT.with(|c|c.set(0));let result=root::@ROOT@::<Cut>(id,raw.to_vec());COUNT.with(|c|println!("{}|{}|{}",label,result,c.get()));}
}
`
func TestTypedIRFocusedReadOnlyLexicalFragmentFreshNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRLexicalRuntimeBase,middle:typedIRLexicalRuntimeMiddle,
  main:`package main
import "example.test/middle"
func main(){_ = middle.Probe(0,"")}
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
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private lexical source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private lexical fragment emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||!a.DiagnosticCensusOnly||!a.DiagnosticFocusRootObservation||!a.DiagnosticFocusCutFragment||
  a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different actual lexical source-only emission scope")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootObservation
 if ir==nil||ir.Root!=root||ir.Status!="local_ir_observed"||ir.ReadOnlyLexical==nil||ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.Receipt==nil{t.Fatal("actual neutral checked source did not emit lexical fragment",ir)}
 r:=ir.Fragment.Receipt
 if r.ReadOnlyLexical==nil||len(r.LexicalBounds)!=4||len(r.LexicalContracts)!=2||len(r.Cuts)!=6||len(r.Params)!=2||
  r.Params[0].RustType!="u32"||r.Params[1].RustType!="Vec<u8>"||len(r.Results)!=1||r.Results[0].RustType!="bool"||
  len(r.Records)!=0||r.TypesRust!=""||r.MutableFormalIndex!=-1||r.CallerErrorParameter!=""||r.CallerErrorLoads!=0||
  r.RustSHA256!=externalSHA([]byte(r.Rust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust))||
  r.StartupAuthority||r.ApplicationAuthority||r.ProviderAuthority||r.CutImplementationAuthority||r.ExecutionAuthority{t.Fatal("different exact lexical fragment receipt",r)}
 replacements:=[]string{"@ROOT@",r.RustSymbol};seen:=map[string]bool{}
 markers:=map[string]string{"go.func/v1:example.test/middle#checked":"@CHECKED@","go.func/v1:strings#LastIndexByte":"@LAST@","go.func/v1:strings#HasSuffix":"@SUFFIX@","go.func/v1:path/filepath#VolumeName":"@VOLUME@","go.func/v1:path/filepath#Base":"@BASE@","go.func/v1:path/filepath#Dir":"@DIR@"}
 for _,cut:=range r.Cuts{
  marker:=markers[cut.Key];if marker==""||seen[marker]||cut.Calls!=1||!cut.NeedsIndependentImplementation{t.Fatal("different actual lexical caller cut",cut)}
  seen[marker]=true;replacements=append(replacements,marker,cut.RustName)
 }
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_root_observation_abi.rs":[]byte(r.CutTraitRust),"byte_lexical.rs":[]byte(typedIRByteLexicalRust)}
 rt:="";for _,item:=range r.RuntimeSources{
  if files[item.Path]!=nil||item.SHA256!=externalSHA([]byte(item.Source)){t.Fatal("different exact lexical runtime source",item.Path)}
  switch item.Path{case "go_memory.rs":rt+="mod go_memory; ";case "typed_ir_runtime.rs":rt+="mod typed_ir_runtime; ";default:t.Fatal("unexpected lexical runtime asset",item.Path)}
  files[item.Path]=[]byte(item.Source)
 }
 replacements=append(replacements,"@RUNTIME@",rt)
 driver:=strings.NewReplacer(replacements...).Replace(typedIRLexicalRuntimeRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact lexical ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-readonly-lexical-runtime");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRLexicalRuntimeBase),
  "middle/middle.go":[]byte(typedIRLexicalRuntimeMiddle),"cmd/neutral/main.go":[]byte(typedIRLexicalRuntimeNative)},nil,[]string{"lexical"},map[string]string{"lexical":typedIRLexicalRuntimeExpected})
 q.runFragment(t,"lexical",files)
}

func TestTypedIRReadOnlyLexicalIndependentAccessEffects(t *testing.T){
 for _,kind:=range []string{"index","view"}{t.Run(kind,func(t *testing.T){
  left:="a[0]!=0";if kind=="view"{left="a[:1]!=\"\""}
  src:="package main\nfunc helper(s string)bool{return len(s)>0}\nfunc probe(a,b string)bool{return ("+left+")== (helper(b)==false)}\nfunc main(){_=probe(\"a\",\"b\")}\n"
  p,f,_,_,prove:=typedIRArchiveLexicalControlFrame(t,src)
  actual,e:=prove();if e!=nil||actual==nil||len(actual.ShortCircuit)!=0{t.Fatal("actual independent nonlogical access proof",actual,e)}
  sites:=actual.StringIndexes;if kind=="view"{sites=actual.StringViews}
  if len(sites)!=1{t.Fatal("different exact single faultable access",sites)}
  site:=sites[0];block:=&f.Blocks[site.Block];old:=append([]IRInstr(nil),block.Instrs...)
  callAt:=-1
  for j,op:=range old{if op.Op==IRCall{if callAt!=-1{t.Fatal("multiple direct calls")};callAt=j}}
  if callAt<=site.Instruction+1{t.Fatal("different actual later direct call order")}
  call,arg:=old[callAt],old[callAt-1]
  if len(call.Inputs)!=1||arg.Op!=IRLoad||len(arg.Results)!=1||arg.Results[0]!=call.Inputs[0]{t.Fatal("different actual complete later argument/call")}
  copied:=append([]IRInstr(nil),old[:site.Instruction]...)
  copied=append(copied,old[callAt-1:callAt+1]...)
  copied=append(copied,old[site.Instruction:callAt-1]...)
  copied=append(copied,old[callAt+1:]...)
  block.Instrs=copied
  ordinary:=verifyTypedIR(p);_,refused:=prove();block.Instrs=old
  if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"exact lexical sibling nested effect execution chronology"){t.Fatal("different independent ordinary-valid access effect refusal",ordinary,refused)}
  if verifyTypedIR(p)!=nil{t.Fatal("restored actual source")}
  if final,e:=prove();final==nil||e!=nil{t.Fatal("restored independent access effects",e)}
 })}
}
