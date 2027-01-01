package compiler

import(
 "bytes"
 "encoding/json"
 "crypto/sha256"
 "reflect"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "fmt"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRProcessNoFmtNeutral=`package main
import "os"
func deferred(){println("deferred")}
func main(){defer deferred();println("before");os.Exit(3)}
`
const typedIRProcessNoFmtVariableNeutral=`package main
import "os"
func main(){status:=4;println("variable");os.Exit(status)}
`
const typedIRProcessMixedStreamNeutral=`package main
import("fmt";"os")
func main(){fmt.Printf("before:%d\n",7);fmt.Fprintf(os.Stderr,"problem:%s\n","message");os.Exit(3)}
`
const typedIRProcessBothStreamsNeutral=`package main
import("fmt";"os")
func main(){fmt.Fprintf(os.Stdout,"left:%d",7);fmt.Fprintf(os.Stderr,"right:%s","λ");fmt.Fprintf(os.Stdout,"!\n");os.Exit(5)}
`
const typedIRProcessStreamReturnNeutral=`package main
import("fmt";"os")
func main(){fmt.Fprintf(os.Stderr,"%s","without newline");fmt.Fprintf(os.Stdout,"%d",9)}
`

func typedIRProcessProductControls(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,s *preparedTypedIRStock){
 t.Helper();u:=s.processExit
 if u==nil{t.Fatal("missing actual process owner")}
 refuse:=func(name string,check func()error,mutate func()func()){
  t.Helper();restore:=mutate();err:=check();restore()
  if err==nil{t.Fatal("accepted copied process owner",name)}
  if err=check();err!=nil{t.Fatal("did not restore actual process owner",name,err)}
 }
 if u.independent!=nil{
  r:=u.independent
  check:=func()error{fresh,e:=u.prepareIndependentStartup();if e!=nil{return e};if !u.independent.same(fresh){return fmt.Errorf("different copied independent process receipt")};return nil}
  if len(r.sites)!=1{t.Fatal("different actual independent direct process site",len(r.sites))}
  x:=r.sites[0]
  if x.selector==nil||x.qualifier==nil{t.Fatal("missing actual independent lexical source")}
  refuse("copied independent startup",check,func()func(){old:=u.independent;copy:=*old;u.independent=&copy;return func(){u.independent=old}})
  refuse("copied independent original qualifier",check,func()func(){
   old:=x.selector.X;id:=old.(*ast.Ident);copy:=*id;x.selector.X=&copy
   x.source.Info.Uses[&copy]=x.source.Info.Uses[id]
   return func(){x.selector.X=old;delete(x.source.Info.Uses,&copy)}
  })
  refuse("missing independent original identifier",check,func()func(){old:=x.source.Info.Uses[x.id];delete(x.source.Info.Uses,x.id);return func(){x.source.Info.Uses[x.id]=old}})
  refuse("copied independent physical instance",check,func()func(){i:=&x.fn.Blocks[x.block].Instrs[x.index];old:=i.Instance;i.Instance=0;return func(){i.Instance=old}})
  refuse("copied original exit argument",check,func()func(){
   old:=x.call.Args[0];var copied ast.Expr
   switch arg:=old.(type){case *ast.BasicLit:copy:=*arg;copied=&copy;case *ast.Ident:copy:=*arg;copied=&copy;x.source.Info.Uses[&copy]=x.source.Info.Uses[arg];default:t.Fatal("unexpected direct exit argument")}
   x.call.Args[0]=copied;x.source.Info.Types[copied]=x.source.Info.Types[old]
   return func(){x.call.Args[0]=old;delete(x.source.Info.Types,copied);if id,ok:=copied.(*ast.Ident);ok{delete(x.source.Info.Uses,id)}}
  })
  refuse("different physical exit integer status",check,func()func(){
   producer:=&x.fn.Blocks[x.statusBlock].Instrs[x.statusIndex]
   if producer.Op==IRConst{old:=producer.Constant;producer.Constant=constant.MakeInt64(99);return func(){producer.Constant=old}}
   if producer.Op==IRLoad&&len(producer.Places)==1{place:=&x.fn.Places[producer.Places[0]];old:=place.Symbol;place.Symbol=0;return func(){place.Symbol=old}}
   t.Fatal("unexpected direct exit producer");return func(){}
  })
  refuse("typed nil exit physical argument type",check,func()func(){
   i:=x.fn.Blocks[x.block].Instrs[x.index];tid:=x.fn.Values[i.Inputs[0]].Type;old:=p.Types[tid].Go;p.Types[tid].Go=(*types.Basic)(nil)
   return func(){p.Types[tid].Go=old}
  })
  t.Log("PROCESS_INDEPENDENT_COPIED restored=7")
 }
 if r:=q.processStreams;r!=nil{
  check:=func()error{return q.processStreams.revalidateGeometry()}
  if len(r.sites)==0{t.Fatal("missing actual stream sites")}
  x:=r.sites[0];src:=x.source
  refuse("copied stream receipt",check,func()func(){old:=q.processStreams;copy:=*old;q.processStreams=&copy;u.streams=&copy;return func(){q.processStreams=old;u.streams=old}})
  refuse("copied original lexical qualifier",check,func()func(){
   old:=src.stream.X;id:=old.(*ast.Ident);copy:=*id;src.stream.X=&copy
   src.source.Info.Uses[&copy]=src.source.Info.Uses[id]
   return func(){src.stream.X=old;delete(src.source.Info.Uses,&copy)}
  })
  refuse("retargeted original stream",check,func()func(){id:=src.stream.Sel;old:=src.source.Info.Uses[id];other:="Stdout";if src.variable.Name()=="Stdout"{other="Stderr"};src.source.Info.Uses[id]=r.os.Scope().Lookup(other);return func(){src.source.Info.Uses[id]=old}})
  refuse("deleted original source stream",check,func()func(){id:=src.stream.Sel;old:=src.source.Info.Uses[id];delete(src.source.Info.Uses,id);return func(){src.source.Info.Uses[id]=old}})
  refuse("physical wrong writer",check,func()func(){i:=&x.fn.Blocks[x.block].Instrs[x.callIndex];old:=i.Inputs;i.Inputs=append([]IRValueID(nil),old...);i.Inputs[0]=old[1];return func(){i.Inputs=old}})
  refuse("hidden writer terminator use",check,func()func(){term:=&x.fn.Blocks[x.block].Term;old:=term.Inputs;term.Inputs=append(append([]IRValueID(nil),old...),x.writer);return func(){term.Inputs=old}})
  refuse("typed nil stream physical type",check,func()func(){tid:=x.fn.Values[x.sampled].Type;old:=p.Types[tid].Go;p.Types[tid].Go=(*types.Pointer)(nil);return func(){p.Types[tid].Go=old}})
  refuse("copied stream bound invocation",check,func()func(){i:=&x.fn.Blocks[x.block].Instrs[x.callIndex];old:=i.Instance;i.Instance=0;return func(){i.Instance=old}})
  refuse("copied canonical transitive io owner",check,func()func(){old:=r.io;r.io=types.NewPackage("io","io");return func(){r.io=old}})
  refuse("missing actual selected fmt-to-io edge",check,func()func(){
   old:=p.StockProfile.packages["fmt"];copy:=old;copy.Imports=nil
   for _,name:=range old.Imports{if name!="io"{copy.Imports=append(copy.Imports,name)}}
   p.StockProfile.packages["fmt"]=copy
   return func(){p.StockProfile.packages["fmt"]=old}
  })
  t.Log("PROCESS_STREAM_COPIED restored=10")
 }
 if err:=u.revalidate(s);err!=nil{t.Fatal("different actual restored complete process owner",err)}
}

func TestTypedIRInheritedProcessSourceQualification(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,fixture:=range []struct{name,source string;streams int;exit,independent bool}{
  {"no-fmt",typedIRProcessNoFmtNeutral,0,true,true},
  {"no-fmt-variable",typedIRProcessNoFmtVariableNeutral,0,true,true},
  {"stderr-exit",typedIRProcessMixedStreamNeutral,1,true,false},
  {"both-streams",typedIRProcessBothStreamsNeutral,3,true,false},
  {"stream-return",typedIRProcessStreamReturnNeutral,2,false,false},
 }{t.Run(fixture.name,func(t *testing.T){
  for _,readable:=range []bool{false,true}{
   layout:="default";if readable{layout="readable"}
   t.Run(layout,func(t *testing.T){
    p:=readableStraightActualSource(t,fixture.source)
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||s.processExit==nil{t.Fatal("actual prepared ordinary inherited process",err)}
    u:=s.processExit
    if u.exit!=fixture.exit||(u.independent!=nil)!=fixture.independent||(q.processStreams!=nil)!=(fixture.streams!=0)||u.streams!=q.processStreams{t.Fatal("different actual process operation ownership")}
    if fixture.independent&&p.StockPaths["fmt"]{t.Fatal("independent process fabricated fmt dependency")}
    if fixture.streams>0{
     if len(q.processStreams.sites)!=fixture.streams||q.processStreams.io==nil||!p.StockPaths["io"]{t.Fatal("different actual inherited stream sites/transitive type owner")}
     for _,row:=range p.Packages{if row.Source!=nil&&row.Source.Type!=nil{for _,dep:=range row.Source.Type.Imports(){if dep==q.processStreams.io{t.Fatal("fabricated direct io source edge")}}}}
    }
    typedIRProcessProductControls(t,p,q,s)
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual inherited process source emission",err)}
    out:=p.Compiler.files
    var receipt struct{Schema,Startup string;Operations []string;Independent []string `json:"independent_os_owners"`;Inherited []string `json:"inherited_stream_owners"`;Sites int `json:"stream_sites"`;Scope string `json:"supported_process_scope"`;Pins []string `json:"pinned_operation_source"`;Descriptors []string `json:"stream_descriptor_source_pins"`}
    if err=json.Unmarshal(out["go2rust-stock-process-exit.json"],&receipt);err!=nil||receipt.Schema!="go2rust-ordinary-process/v3"||receipt.Scope==""||receipt.Sites!=fixture.streams{t.Fatal("missing actual inherited process receipt",err)}
    if fixture.independent!=(len(receipt.Independent)==1)||fixture.independent!=strings.HasPrefix(receipt.Startup,"checked_direct_os_process_owner"){t.Fatal("different independent startup receipt")}
    if (fixture.streams>0)!=(len(receipt.Inherited)==1){t.Fatal("different actual inherited stream import owner")}
    typedIRCheckInheritedDescriptorReceiptPins(t,receipt.Pins,receipt.Descriptors,fixture.streams>0)
    want:=0;if fixture.exit{want++};if fixture.streams>0{want++};if len(receipt.Operations)!=want{t.Fatal("different actual process operations",receipt.Operations)}
    rs:=out["src/go/main.rs"];if len(rs)==0||!bytes.HasPrefix(rs,[]byte("// Typed Go source counterpart: main.go\n")){t.Fatal("missing original caller Rust counterpart")}
    if fixture.exit!=bytes.Contains(rs,[]byte("::std::process::exit(__rg_exit_status)")){t.Fatal("different actual direct process exit renderer")}
    if fixture.streams>0{
     if len(out["src/go_process_stream.rs"])==0||!bytes.Contains(out["src/main.rs"],[]byte("mod go_process_stream;"))||
        bytes.Count(rs,[]byte("crate::go_process_stream::write_discard("))!=fixture.streams{t.Fatal("missing actual inherited stream renderer")}
    }else if len(out["src/go_process_stream.rs"])!=0{t.Fatal("independent no-fmt Exit emitted unrelated stream runtime")}
    if len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"{t.Fatal("different original caller source roster")}
    t.Logf("PROCESS_PRODUCT_SOURCE case=%s layout=%s streams=%d exit=%t independent=%t",fixture.name,layout,fixture.streams,fixture.exit,fixture.independent)
   })
  }
 })}
}

func TestTypedIRInheritedProcessRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,fixture:=range []struct{name,source string}{
  {"stored-stream",`package main;import("fmt";"os");func main(){w:=os.Stderr;fmt.Fprintf(w,"x")}`},
  {"observed-count",`package main;import("fmt";"os");func main(){n,_:=fmt.Fprintf(os.Stderr,"x");println(n)}`},
  {"other-file-observation",`package main;import("fmt";"os");func main(){fmt.Fprintf(os.Stdout,"x");println(os.Stdout.Name())}`},
  {"other-os",`package main;import"os";func main(){println(os.Getpid());os.Exit(4)}`},
  {"retained-exit",`package main;import"os";func main(){f:=os.Exit;f(3)}`},
  {"blank-fmt",`package main;import(_"fmt";"os");func main(){os.Exit(5)}`},
  {"arbitrary-writer",`package main;import("bytes";"fmt");func main(){var b bytes.Buffer;fmt.Fprintf(&b,"x")}`},
 }{t.Run(fixture.name,func(t *testing.T){
  p:=readableStraightActualSource(t,fixture.source)
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil{err=emitTypedIR(p,q)}
  if err==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("unsupported process source acquired output",fixture.name,err)}
  t.Logf("PROCESS_PRODUCT_STOP case=%s",fixture.name)
 })}
}

func TestTypedIRInheritedProcessCrossPackage(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   root:=t.TempDir();if e:=os.Mkdir(filepath.Join(root,"dep"),0700);e!=nil{t.Fatal(e)}
   inputs:=map[string]string{"go.mod":"module example.invalid/other-console\n\ngo 1.26.3\n","main.go":`package main
import("os";"example.invalid/other-console/dep")
func main(){dep.Say();os.Exit(6)}
`,"dep/dep.go":`package dep
import"fmt"
func Say(){fmt.Println("other")}
`}
   for name,raw:=range inputs{if e:=os.WriteFile(filepath.Join(root,name),[]byte(raw),0600);e!=nil{t.Fatal(e)}}
   p,e:=loadTypedIR(root,".","omit");if e!=nil{t.Fatal(e)}
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,s,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||s==nil||s.processExit==nil||s.processExit.independent==nil{t.Fatal("missing independent process owner with another package fmt",e)}
   u:=s.processExit;owners:=u.independent.ownerNames()
   if len(owners)!=1||owners[0]!="example.invalid/other-console"||u.console==nil||u.legacySourceOwner(p.SourcePackage(p.Symbols[p.Entry].Package)){t.Fatal("other package fmt edge incorrectly owned direct process",owners)}
   if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual independent cross package process source",e)}
   if len(p.Compiler.manifest)!=2||len(p.Compiler.files["go2rust-stock-process-exit.json"])==0{t.Fatal("different actual two-package source roster")}
   for name,raw:=range inputs{b,e:=os.ReadFile(filepath.Join(root,name));if e!=nil||string(b)!=raw{t.Fatal("changed actual cross package source",name,e)}}
   t.Logf("PROCESS_CROSS_PACKAGE_SOURCE layout=%s owners=1 files=2",layout)
  })
 }
}

func TestTypedIRInheritedProcessLinkedParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const crossMain=`package main
import("os";"example.invalid/other-console/dep")
func main(){dep.Say();os.Exit(6)}
`
 const crossDep=`package dep
import"fmt"
func Say(){fmt.Println("other")}
`
 for _,fixture:=range []struct{
  name,main,dep,out,errStream string
  status,streams int
  independent bool
 }{
  {"no-fmt",typedIRProcessNoFmtNeutral,"","","before\n",3,0,true},
  {"no-fmt-variable",typedIRProcessNoFmtVariableNeutral,"","","variable\n",4,0,true},
  {"stderr-exit",typedIRProcessMixedStreamNeutral,"","before:7\n","problem:message\n",3,1,false},
  {"both-streams",typedIRProcessBothStreamsNeutral,"","left:7!\n","right:λ",5,3,false},
  {"stream-return",typedIRProcessStreamReturnNeutral,"","9","without newline",0,2,false},
  {"cross-package",crossMain,crossDep,"other\n","",6,0,true},
 }{
  t.Run(fixture.name,func(t *testing.T){
   for _,readable:=range []bool{false,true}{
    layout:="default";if readable{layout="readable"}
    t.Run(layout,func(t *testing.T){
     typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,strings.Count(fixture.errStream,"\n"),fixture.out,&fixture.errStream,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
      root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical ordinary process source root",root,e)}
      module,version:="example.test/readable_straight","1.26.0"
      source:=map[string]string{"main.go":fixture.main}
      if fixture.dep!=""{module,version="example.invalid/other-console","1.26.3";source["dep/dep.go"]=fixture.dep;if e=os.Mkdir(filepath.Join(root,"dep"),0700);e!=nil{t.Fatal(e)}}
      inputs:=map[string][]byte{filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo "+version+"\n")}
      linked:=[]string{}
      for name,raw:=range source{inputs[filepath.Join(root,name)]=[]byte(raw);linked=append(linked,"src/go/"+strings.TrimSuffix(name,".go")+".rs")}
      for name,raw:=range inputs{if e=os.WriteFile(name,raw,0600);e!=nil{t.Fatal(e)}}
      status:=fixture.status
      return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",linkedRust:linked,ordinaryProcessStatus:&status,verifyEmission:func(t *testing.T,generated string){
       raw,e:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
       var m struct{Schema,Backend string;Files []Entry}
       if e!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||len(m.Files)!=len(source){t.Fatal("different inherited process source manifest",e)}
       seen:=map[string]bool{}
       for _,row:=range m.Files{
        src,ok:=source[row.Go];pkg:=module;if row.Go=="dep/dep.go"{pkg+="/dep"}
        rust:="src/go/"+strings.TrimSuffix(row.Go,".go")+".rs"
        if !ok||seen[row.Go]||row.Rust!=rust||row.Package!=pkg||row.Role!="production"||row.SHA256!=fmt.Sprintf("%x",sha256.Sum256([]byte(src))){t.Fatal("different inherited process source counterpart",row)}
        seen[row.Go]=true
        if info,e:=os.Lstat(filepath.Join(generated,rust));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing regular inherited process counterpart",rust,e)}
       }
       raw,e=os.ReadFile(filepath.Join(generated,"go2rust-stock-process-exit.json"))
       var receipt struct{
        Schema,Startup string
        Operations,Owners []string
        Independent []string `json:"independent_os_owners"`
        Inherited []string `json:"inherited_stream_owners"`
        Sites *int `json:"stream_sites"`
        Scope string `json:"supported_process_scope"`
        Exit *string `json:"exit_status"`
        Hooks string `json:"test_coverage_and_race_hooks"`
        Pins []string `json:"pinned_operation_source"`
        Descriptors []string `json:"stream_descriptor_source_pins"`
       }
       if e!=nil||json.Unmarshal(raw,&receipt)!=nil{t.Fatal("missing actual inherited process receipt",e)}
       operations:=[]string{}
       if fixture.status!=0{operations=append(operations,"os.Exit(int)")}
       if fixture.streams!=0{operations=append(operations,"fmt.Fprintf(inherited standard stream)")}
       startup:="existing_admitted_direct_fmt_to_os_edge_redundant"
       if fixture.independent{startup="checked_direct_os_process_owner_with_existing_iter_due_and_bounded_observable_startup"}
       if receipt.Schema!="go2rust-ordinary-process/v3"||receipt.Startup!=startup||!reflect.DeepEqual(receipt.Operations,operations)||!reflect.DeepEqual(receipt.Owners,[]string{module})||receipt.Scope!="ordinary inherited valid blocking standard descriptors; no observable descriptor manipulation, resource-limit or poller interactions, subprocess or runtime hook observation; not universal OS startup equivalence"||receipt.Hooks!="absent_in_selected_ordinary_profile"{t.Fatal("different actual inherited process receipt",receipt)}
       if fixture.independent{if !reflect.DeepEqual(receipt.Independent,[]string{module}){t.Fatal("different independent process owner",receipt.Independent)}}else if len(receipt.Independent)!=0{t.Fatal("unexpected independent process owner",receipt.Independent)}
       if fixture.streams!=0{if receipt.Sites==nil||*receipt.Sites!=fixture.streams||!reflect.DeepEqual(receipt.Inherited,[]string{module}){t.Fatal("different inherited stream owner",receipt)}}else if receipt.Sites!=nil||len(receipt.Inherited)!=0{t.Fatal("unexpected inherited stream owner",receipt)}
       if fixture.status!=0{if receipt.Exit==nil||*receipt.Exit!="linux_amd64_int32_process_exit"{t.Fatal("different actual exit ABI",receipt.Exit)}}else if receipt.Exit!=nil{t.Fatal("unexpected actual exit ABI",receipt.Exit)}
       typedIRCheckInheritedDescriptorReceiptPins(t,receipt.Pins,receipt.Descriptors,fixture.streams>0)
      }}
     },"",readable)
    })
   }
  })
 }
}

func TestTypedIRImportOnlyProcessStreamsMustBeInactive(t *testing.T){
 p:=&IRProgram{}
 q:=&typedIRInterfacePlanner{program:p}
 s:=&preparedTypedIRStock{program:p,owner:q}
 q.stock=s
 inactive:=func(){
  t.Helper()
  rows,err:=typedIRImportOnlyKnownProviders(p,q)
  if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
    rows[1].role!="stock"||rows[1].owner!=s{
   t.Fatalf("different fixed capsule inactive inherited stream census: %v %v",rows,err)
  }
 }
 inactive()
 for _,provider:=range []*typedIRProcessStreams{{},{q:q}}{
  q.processStreams=provider
  if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
   !strings.Contains(err.Error(),"ordinary inherited stream provider is outside dependency capsule scope"){
   t.Fatalf("ordinary inherited stream provider entered fixed capsule: %v %v",rows,err)
  }
 }
 q.processStreams=nil
 inactive()
}

func typedIRCheckInheritedDescriptorReceiptPins(t *testing.T,pins,descriptors []string,active bool){
 t.Helper()
 if !active{if len(descriptors)!=0{t.Fatal("unexpected inherited stream descriptor source receipt",descriptors)};return}
 want:=[]string{
  "os/file.go=85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",
  "os/file_unix.go=877dd004355c475e8805b5700061604558422da057037556e0cf6edeb36ab7ec",
  "syscall/syscall_unix.go=31fd5823803feb47f4ea0f13d3e0db5bd3cc6e37467bbebd8abbba8467cb20a7",
 }
 if !reflect.DeepEqual(descriptors,want){t.Fatal("different exact inherited stream descriptor binding source receipt",descriptors)}
 for _,pin:=range want{
  if !typedIRProcessExitContainsOnce(pins,pin){t.Fatal("missing or duplicate exact inherited stream operation source binding",pin)}
 }
}
