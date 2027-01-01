package compiler

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "go/constant"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "runtime"
 "strings"
 "testing"
 "time"
)

const typedIRFlagOrdinaryMod = "module example.invalid/typed-flag-command\n\ngo 1.26.0\n"
const typedIRFlagOrdinaryValue = `package value

import "fmt"

func Label(x bool) string { return fmt.Sprintf("%v", x) }
func Rewrite(s string) string { if s=="rewrite" { return "-q=false" }; return s }
`
const typedIRFlagOrdinaryMain = `package main

import (
    "flag"
    "fmt"
    "os"

    "example.invalid/typed-flag-command/value"
)

func main() {
    option := flag.Bool("switch", false, "toggle")
    alias := option
    args := os.Args
    args[0] = "after"
    flag.Parse()
    fmt.Println(value.Label(*alias), alias == option, len(os.Args))
    if len(args) > 1 {
        fmt.Println(args[1])
    }
    os.Exit(0)
}
`
const typedIRFlagOrdinaryAlias = `package main

import (
    "flag"
    "fmt"
    "os"

    "example.invalid/typed-flag-command/value"
)

func main() {
    option := flag.Bool("q", true, "toggle")
    alias := option
    args := os.Args
    args[0] = "after"
    args[1] = value.Rewrite(args[1])
    flag.Parse()
    fmt.Println(value.Label(*alias), alias == option, args[1], os.Args[1])
    os.Exit(0)
}
`

func typedIRFlagOrdinaryFixture(t *testing.T,root,main string)map[string]string{
 t.Helper()
 if err:=os.Mkdir(root,0700);err!=nil{t.Fatal(err)}
 if err:=os.Mkdir(filepath.Join(root,"value"),0700);err!=nil{t.Fatal(err)}
 files:=map[string]string{"go.mod":typedIRFlagOrdinaryMod,"main.go":main,"value/value.go":typedIRFlagOrdinaryValue}
 for path,raw:=range files{if err:=os.WriteFile(filepath.Join(root,filepath.FromSlash(path)),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
 return files
}
func typedIRFlagOrdinaryRequireProfile(t *testing.T){
 t.Helper()
 strict:=os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"
 for k,v:=range map[string]string{
  "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
  "CGO_ENABLED":"0","GOEXPERIMENT":"","GOCOMPILEDEBUG":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
  "GOMAXPROCS":"2","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","RUSTUP_TOOLCHAIN":"1.93.1",
 }{t.Setenv(k,v)}
 typedIRErrorsJoinRequireOrdinaryProfile(t,strict)
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{
  if strict{t.Fatal("mandatory exact ordinary flag toolchain")};t.Skip("optional local exact flag toolchain")
 }
}
func typedIRFlagOrdinaryTree(t *testing.T,root string)map[string]string{
 t.Helper()
 out:=map[string]string{}
 err:=filepath.WalkDir(root,func(path string,d os.DirEntry,err error)error{
  if err!=nil{return err}
  if d.Type()&os.ModeSymlink!=0{return fmt.Errorf("unexpected source/output symlink")}
  if d.IsDir(){return nil}
  if !d.Type().IsRegular(){return fmt.Errorf("different source/output file kind")}
  rel,e:=filepath.Rel(root,path);if e!=nil{return e}
  raw,e:=os.ReadFile(path);if e!=nil{return e}
  out[filepath.ToSlash(rel)]=typedIRManualDigest(raw)
  return nil
 })
 if err!=nil{t.Fatal(err)}
 return out
}

func TestTypedIRFlagBoolOrdinaryActualSourceAndCopiedProof(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 root:=filepath.Join(t.TempDir(),"source")
 // An independent alternate local bool pointer makes the source-slot
 // mutation a genuine same-type physical IR operation in the verifier.
 main:=strings.Replace(typedIRFlagOrdinaryMain,"func main() {","var marker = \"ready\"\nfunc main() {",1)
 main=strings.Replace(main,"    alias := option","    other := new(bool)\n    alias := option",1)
 main=strings.Replace(main,"    fmt.Println(value.Label(*alias), alias == option, len(os.Args))",
  "    fmt.Println(value.Label(*alias), alias == option, len(os.Args), *other, marker)",1)
 typedIRFlagOrdinaryFixture(t,root,main)
 p,err:=loadTypedIR(root,".","omit");if err!=nil{t.Fatal(err)}
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||s.flagBool==nil||verifyTypedIR(p)!=nil{t.Fatal("unproved ordinary flag actual stock transaction",err)}
 flag:=s.flagBool;r:=flag.plan
 if r==nil||!flag.ready||r.revalidate()!=nil||flag.revalidate()!=nil||len(p.Packages)!=3||
  s.processExit==nil||s.processExit.args==nil||s.processExit.args.flagObserver!=flag||s.processExit.args.variable!=r.stock.osArgs||
  !q.ownsStandardImport(r.registration.source.Type,r.canonical)||r.registration.index>=r.storeIndex||r.storeIndex>=r.parse.index||
  r.stock.observerOffsets!=([4][2]int{{20195,20202},{39298,39305},{39730,39737},{39827,39834}}){
  t.Fatal("different actual combined flag source/IR/Args receipt")
 }
 actions:=s.initializationActions()
 if len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=flag||!flag.dueFor(r.entry.Package)||
    len(p.Packages[r.entry.Package].InitOrder)!=1||p.Packages[r.entry.Package].InitFunction==0{
  t.Fatal("different actual existing startup then flag action")
 }
 f:=r.entry
 input:=r.registration.instruction.Inputs[0]
 var sample *IRInstr
 for j:=range f.Blocks[f.Entry].Instrs{
  i:=&f.Blocks[f.Entry].Instrs[j]
  if len(i.Results)==1&&i.Results[0]==input&&i.Op==IRConvert&&len(i.Inputs)==1{input=i.Inputs[0]}
 }
 for j:=range f.Blocks[f.Entry].Instrs{
  i:=&f.Blocks[f.Entry].Instrs[j]
  if len(i.Results)==1&&i.Results[0]==input&&i.Op==IRConst{sample=i}
 }
 if sample==nil||sample.Constant==nil||constant.StringVal(sample.Constant)!="switch"{t.Fatal("missing actual sampled registration constant")}
 original:=sample.Constant;sample.Constant=constant.MakeString("wrong")
 ordinary:=verifyTypedIR(p);stale:=flag.revalidate();sample.Constant=original
 if ordinary!=nil||stale==nil||!strings.Contains(stale.Error(),"physical checked argument constant")||flag.revalidate()!=nil{
  t.Fatal("same typed changed actual argument accepted",ordinary,stale)
 }
 place:=&f.Places[r.slotPlace]
 var other IRSymbolID
 for _,id:=range f.Locals{if id!=0&&id!=r.slot&&p.Symbols[id].Name=="other"&&p.Symbols[id].Type==place.Type{other=id}}
 if other==0{t.Fatal("missing actual alternate pointer symbol")}
 old:=place.Symbol;place.Symbol=other
 ordinary=verifyTypedIR(p);stale=flag.revalidate();place.Symbol=old
 if ordinary!=nil||stale==nil||!strings.Contains(stale.Error(),"actual retained pointer slot")||flag.revalidate()!=nil{
  t.Fatal("same-type retargeted actual result accepted",ordinary,stale)
 }
 // The installed action must consume the exact same Args observer token,
 // and an independently nominated active provider may not disappear.
 s.processExit.args.flagObserver=nil
 stale=flag.revalidate()
 s.processExit.args.flagObserver=flag
 if stale==nil||flag.revalidate()!=nil{t.Fatal("same Args descriptor without exact observer action accepted")}
 flag.ready=false
 owned:=q.ownsStandardImport(r.registration.source.Type,r.canonical)
 _,actionErr:=flag.startupCode(irRustEmitter{p:p,interfaces:q})
 flag.ready=true
 if owned||actionErr==nil||flag.revalidate()!=nil{t.Fatal("stock call acquired import without actual ready action")}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("restored ordinary flag emission",err)}
 if !bytes.Equal(p.Compiler.files["src/go_typed_flag_bool.rs"],typedIRFlagBoolRuntime)||
    len(p.Compiler.files["src/go_process_args.rs"])==0||len(p.Compiler.files["go2rust-stock-flag-bool.json"])==0{
  t.Fatal("missing actual emitted flag/Args/receipt assets")
 }
 body:=p.Compiler.files["src/main.rs"]
 e:=irRustEmitter{p:p,interfaces:q}
 initCall:=[]byte(e.symbol(p.Packages[r.entry.Package].InitFunction)+"();")
 iterAt,flagAt,initAt:=bytes.Index(body,[]byte("crate::go_iter_startup::initialize();")),bytes.Index(body,[]byte("crate::go_typed_flag_bool::initialize_flag_command(")),bytes.Index(body,initCall)
 if iterAt<0||flagAt<=iterAt||initAt<=flagAt||bytes.Count(body,initCall)!=1{t.Fatal("actual iter -> flag -> local initializer chronology missing")}
}
type typedIRFlagOrdinaryObservation struct{out,err string;status int}
type typedIRFlagOrdinaryCase struct{name string;args []string;want typedIRFlagOrdinaryObservation}

func TestTypedIRFlagBoolOrdinaryNativeWritableStreams(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 strict:=os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"
 need:=func(name string)string{t.Helper();p,e:=exec.LookPath(name);if e!=nil{
  if strict{t.Fatal("mandatory exact flag tool missing",name,e)};t.Skip("optional local exact flag tool missing",name,e)
 };p,e=filepath.Abs(p);if e!=nil{t.Fatal(e)};return p}
 command:=func(path string,args ...string)string{t.Helper();raw,e:=exec.Command(path,args...).CombinedOutput();if e!=nil{t.Fatal(path,args,e,string(raw))};return strings.TrimSpace(string(raw))}
 goTool:=need("go")
 if command(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64")!="go1.26.3\nlinux\namd64\nv1"{t.Fatal("different exact ordinary flag SDK")}
 rustup:=need("rustup")
 installed:=false
 for _,line:=range strings.Split(command(rustup,"toolchain","list"),"\n"){fields:=strings.Fields(line);if len(fields)>0&&fields[0]=="1.93.1-x86_64-unknown-linux-gnu"{installed=true}}
 if !installed{if strict{t.Fatal("mandatory Rust1.93.1 missing")};t.Skip("optional local pinned Rust missing")}
 rustc:=command(rustup,"which","rustc")
 if !filepath.IsAbs(rustc)||!strings.HasPrefix(command(rustc,"--version"),"rustc 1.93.1 "){t.Fatal("different actual Rust tool")}
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 linkers,empty,home,tmp:=filepath.Join(root,"linkers"),filepath.Join(root,"empty-runtime"),filepath.Join(root,"home"),filepath.Join(root,"tmp")
 for _,d:=range []string{linkers,empty,home,tmp}{if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}}
 for _,tool:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
  if err=os.Symlink(need(tool),filepath.Join(linkers,tool));err!=nil{t.Fatal(err)}
 }
 for _,d:=range []string{linkers,empty}{if _,err=os.Stat(filepath.Join(d,"go"));!os.IsNotExist(err){t.Fatal("Go present in generated build/runtime PATH",err)}}
 runRaw:=func(binary string,args []string)typedIRFlagOrdinaryObservation{
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,binary,args...);cmd.Args[0]="before";cmd.Dir=empty
  cmd.Env=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
  var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
  err:=cmd.Run();status:=0
  if e,ok:=err.(*exec.ExitError);ok{status=e.ExitCode()}else if err!=nil{status=-1}
  if ctx.Err()!=nil||status<0{t.Fatal("actual flag binary invocation failed",err,status,stderr.String())}
  return typedIRFlagOrdinaryObservation{out.String(),stderr.String(),status}
 }
 usage:="Usage of after:\n  -switch\n    \ttoggle\n"
 cases:=[]typedIRFlagOrdinaryCase{
  {"default",nil,typedIRFlagOrdinaryObservation{"false true 1\n","",0}},
  {"true",[]string{"-switch"},typedIRFlagOrdinaryObservation{"true true 2\n-switch\n","",0}},
  {"false",[]string{"-switch=false"},typedIRFlagOrdinaryObservation{"false true 2\n-switch=false\n","",0}},
  {"separate-positional",[]string{"-switch","false"},typedIRFlagOrdinaryObservation{"true true 3\n-switch\n","",0}},
  {"terminator",[]string{"--","-switch"},typedIRFlagOrdinaryObservation{"false true 3\n--\n","",0}},
  {"first-positional",[]string{"10","-switch"},typedIRFlagOrdinaryObservation{"false true 3\n10\n","",0}},
  {"repeat",[]string{"-switch","-switch=0"},typedIRFlagOrdinaryObservation{"false true 3\n-switch\n","",0}},
  {"double-minus",[]string{"--switch=TRUE"},typedIRFlagOrdinaryObservation{"true true 2\n--switch=TRUE\n","",0}},
  {"help",[]string{"-help"},typedIRFlagOrdinaryObservation{"",usage,0}},
  {"unknown",[]string{"-other"},typedIRFlagOrdinaryObservation{"","flag provided but not defined: -other\n"+usage,2}},
  {"bad-syntax",[]string{"---switch"},typedIRFlagOrdinaryObservation{"","bad flag syntax: ---switch\n"+usage,2}},
  {"invalid",[]string{"-switch=wrong"},typedIRFlagOrdinaryObservation{"","invalid boolean value \"wrong\" for -switch: parse error\n"+usage,2}},
  {"raw-invalid",[]string{"-switch=\xff\n"},typedIRFlagOrdinaryObservation{"","invalid boolean value \"\\xff\\n\" for -switch: parse error\n"+usage,2}},
 }
 for _,fixture:=range []struct{name,source,value string;rows []typedIRFlagOrdinaryCase}{
  {"normal",typedIRFlagOrdinaryMain,"",cases},
  {"same-backing",typedIRFlagOrdinaryAlias,"",[]typedIRFlagOrdinaryCase{
   {"actual-element-rewrite",[]string{"rewrite"},typedIRFlagOrdinaryObservation{"false true -q=false -q=false\n","",0}},
   {"true-default",[]string{"positional"},typedIRFlagOrdinaryObservation{"true true positional positional\n","",0}},
   {"true-default-help",[]string{"-h"},typedIRFlagOrdinaryObservation{"","Usage of after:\n  -q\ttoggle (default true)\n",0}},
   {"true-default-invalid",[]string{"-q=wrong"},typedIRFlagOrdinaryObservation{"","invalid boolean value \"wrong\" for -q: parse error\nUsage of after:\n  -q\ttoggle (default true)\n",2}},
  }},
  {"dormant-fmt",typedIRDormantFmtProductMain,typedIRDormantFmtValueB,[]typedIRFlagOrdinaryCase{
   {"eleven",[]string{"10"},typedIRFlagOrdinaryObservation{"n:11\n","",0}},
   {"digit-A",[]string{"A"},typedIRFlagOrdinaryObservation{"n:10\n","",0}},
   {"invalid",[]string{"B"},typedIRFlagOrdinaryObservation{"bad:strconv.ParseUint: parsing \"B\": invalid syntax\n","",1}},
   {"overflow",[]string{"1000000000000000000000000000000"},typedIRFlagOrdinaryObservation{"bad:strconv.ParseUint: parsing \"1000000000000000000000000000000\": value out of range\n","",1}},
   {"raw-invalid",[]string{"\xff\n"},typedIRFlagOrdinaryObservation{"bad:strconv.ParseUint: parsing \"\\xff\\n\": invalid syntax\n","",1}},
   {"missing",nil,typedIRFlagOrdinaryObservation{"need input\n","",1}},
   {"flag",[]string{"-mode"},typedIRFlagOrdinaryObservation{"caption:ready\n","",0}},
   {"raw-false",[]string{"-mode=false"},typedIRFlagOrdinaryObservation{"bad:strconv.ParseUint: parsing \"-mode=false\": invalid syntax\n","",1}},
   {"help",[]string{"-help"},typedIRFlagOrdinaryObservation{"","Usage of before:\n  -mode\n    \tmode\n",0}},
   {"invalid-flag",[]string{"-mode=wrong"},typedIRFlagOrdinaryObservation{"","invalid boolean value \"wrong\" for -mode: parse error\nUsage of before:\n  -mode\n    \tmode\n",2}},
  }},
  {"relative-strconv",typedIRFlagRedundantMain,typedIRFlagRedundantValue,[]typedIRFlagOrdinaryCase{
   {"decimal",[]string{"255"},typedIRFlagOrdinaryObservation{"number:ff\n","",0}},
   {"max",[]string{"18446744073709551615"},typedIRFlagOrdinaryObservation{"number:ffffffffffffffff\n","",0}},
   {"invalid",[]string{"wrong"},typedIRFlagOrdinaryObservation{"invalid\n","",1}},
   {"overflow",[]string{"18446744073709551616"},typedIRFlagOrdinaryObservation{"invalid\n","",1}},
   {"missing",nil,typedIRFlagOrdinaryObservation{"need value\n","",1}},
   {"flag",[]string{"-show"},typedIRFlagOrdinaryObservation{"ready\n","",0}},
   {"raw-false",[]string{"-show=false"},typedIRFlagOrdinaryObservation{"invalid\n","",1}},
   {"help",[]string{"-help"},typedIRFlagOrdinaryObservation{"","Usage of before:\n  -show\n    \tshow marker\n",0}},
   {"invalid-flag",[]string{"-show=wrong"},typedIRFlagOrdinaryObservation{"","invalid boolean value \"wrong\" for -show: parse error\nUsage of before:\n  -show\n    \tshow marker\n",2}},
  }},
 }{t.Run(fixture.name,func(t *testing.T){
  source:=filepath.Join(root,fixture.name);typedIRFlagOrdinaryFixture(t,source,fixture.source)
  if fixture.value!=""{if err:=os.WriteFile(filepath.Join(source,"value","value.go"),[]byte(fixture.value),0600);err!=nil{t.Fatal(err)}}
  begin:=typedIRFlagOrdinaryTree(t,source)
  generated:=filepath.Join(root,fixture.name+"-rust")
  // Actual default ordinary command, not an analyzer or legacy backend.
  if rc:=runTypedIRWithOrdinaryResourcesLayout(source,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",false,false);rc!=0{
   t.Fatal("actual canonical flag source-first ordinary translation",rc)
  }
  frozen:=typedIRFlagOrdinaryTree(t,generated)
  raw,e:=os.ReadFile(filepath.Join(generated,"go2rust-stock-flag-bool.json"));if e!=nil{t.Fatal(e)}
  var receipt struct{Schema string;Stock string;Startup string;Writable bool `json:"writable_stdout_stderr_only"`;ClosedPipe bool `json:"closed_pipe_signal_parity"`;Allocation bool `json:"go_error_allocation_parity"`;Shared string `json:"shared_args_proof"`;Stream string `json:"writable_stream_source_census"`;Exit string `json:"process_exit_source_proof"`;Order []string `json:"startup_action_order"`;Operations []string}
  if e=json.Unmarshal(raw,&receipt);e!=nil||receipt.Schema!="go2rust-stock-flag-bool/v1"||receipt.Stock!="flag"||
    receipt.Startup!="actual_command_line_before_entry_source_init"||!receipt.Writable||receipt.ClosedPipe||receipt.Allocation||
    len(receipt.Shared)!=64||len(receipt.Stream)!=64||len(receipt.Exit)!=64||!reflect.DeepEqual(receipt.Order,[]string{"iter","flag"})||!reflect.DeepEqual(receipt.Operations,[]string{"flag.Bool(string,bool,string)*bool","flag.Parse()"}){t.Fatal("different actual bounded flag receipt",e,string(raw))}
  var relative struct{
   Edge *struct{Source,Stock,Via,Active string;Action bool `json:"stock_action_added"`;Emitted bool `json:"dormant_source_call_emitted"`} `json:"redundant_source_startup_edge"`
   Dormant *struct{Source,Stock,Active string;Closure int `json:"original_stock_closure_count"`;Retained bool `json:"source_import_retained"`;Action bool `json:"stock_action_added"`;Emitted bool `json:"dormant_source_call_emitted"`} `json:"dormant_source_startup_edge"`
  }
  if e=json.Unmarshal(raw,&relative);e!=nil{t.Fatal(e)}
  if fixture.name=="dormant-fmt"{
   edge:=relative.Dormant
   if relative.Edge!=nil||edge==nil||edge.Source!="example.invalid/typed-flag-command/value"||edge.Stock!="fmt"||
    edge.Active!="example.invalid/typed-flag-command"||edge.Closure!=61||!edge.Retained||edge.Action||edge.Emitted{
    t.Fatal("different actual retained nonredundant fmt startup receipt",string(raw))
   }
  }else if relative.Dormant!=nil{t.Fatal("unrelated ordinary flag control gained dormant fmt receipt")}else if fixture.value!=""{
   edge:=relative.Edge
   if edge==nil||edge.Source!="example.invalid/typed-flag-command/value"||edge.Stock!="strconv"||edge.Via!="fmt"||
    edge.Active!="example.invalid/typed-flag-command"||edge.Action||edge.Emitted{t.Fatal("missing exact relative source-only flag receipt",string(raw))}
  }else if relative.Edge!=nil{t.Fatal("unrelated ordinary flag control gained relative edge")}
  body,e:=os.ReadFile(filepath.Join(generated,"src","main.rs"));if e!=nil||bytes.Count(body,[]byte("go_typed_flag_bool::initialize_flag_command("))!=1{
   t.Fatal("missing exact once-only real stock flag startup statement",e)
  }
  native:=filepath.Join(root,fixture.name+"-native")
  cmd:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".");cmd.Dir=source
  if out,e:=cmd.CombinedOutput();e!=nil{t.Fatal("actual native flag build",e,string(out))}
  nativeSHA:=typedIRNeutralFragmentBinary(t,native)
  expected:=make([]typedIRFlagOrdinaryObservation,len(fixture.rows))
  for i,row:=range fixture.rows{
   expected[i]=runRaw(native,row.args)
   if expected[i]!=row.want{t.Fatal("different actual native stock flag observation",row.name,expected[i],row.want)}
  }
  for _,profile:=range []struct{name,opt,checks string}{{"debug","0","yes"},{"release","3","no"}}{
   binary:=filepath.Join(root,fixture.name+"-"+profile.name);dep:=binary+".d"
   main:=filepath.Join(generated,"src","main.rs")
   argv:=[]string{"--edition=2021","--crate-name","go2rust_flag_ordinary","--emit=link,dep-info="+dep,"-o",binary,main,
      "-C","opt-level="+profile.opt,"-C","debug-assertions="+profile.checks,"-C","overflow-checks="+profile.checks}
   c:=exec.Command(rustc,argv...);c.Dir=generated;c.Env=[]string{"PATH="+linkers,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
   if raw,e:=c.CombinedOutput();e!=nil{t.Fatal("actual generated Rust flag build",profile.name,e,string(raw))}
   depBytes,e:=os.ReadFile(dep);if e!=nil{t.Fatal(e)}
   selected,e:=typedIRBitsDepInfoSelectedPrerequisites(depBytes,generated,binary);if e!=nil{t.Fatal(e)}
   expectedFiles:=map[string]bool{}
   for path:=range frozen{if strings.HasSuffix(path,".rs"){if !strings.HasPrefix(path,"src/"){t.Fatal("unexpected generated Rust source path",path)};expectedFiles[filepath.Join(generated,filepath.FromSlash(path))]=true}}
   for _,n:=range []string{"main.rs","go_memory.rs","go_process_args.rs","go_fmt_scalar.rs","go_typed_flag_bool.rs"}{if !expectedFiles[filepath.Join(generated,"src",n)]{t.Fatal("missing actual flag dependency",n)}}
   for _,path:=range selected{if !expectedFiles[path]{t.Fatal("unexpected or duplicate actual dep-info source",path)};delete(expectedFiles,path)}
   if len(expectedFiles)!=0{t.Fatal("missing exact linked generated Rust source",expectedFiles)}
   digest:=typedIRNeutralFragmentBinary(t,binary)
   for i,row:=range fixture.rows{if got:=runRaw(binary,row.args);got!=expected[i]{t.Fatal("actual Go-free Rust flag parity",profile.name,row.name,got,expected[i])}}
   later,e:=os.ReadFile(dep);if e!=nil||!bytes.Equal(depBytes,later)||typedIRNeutralFragmentBinary(t,binary)!=digest||
    !reflect.DeepEqual(typedIRFlagOrdinaryTree(t,generated),frozen)||typedIRNeutralFragmentBinary(t,native)!=nativeSHA{
    t.Fatal("changed actual generated/native command or linked source",e)
   }
  }
  if !reflect.DeepEqual(typedIRFlagOrdinaryTree(t,source),begin){t.Fatal("changed exact authored Go source")}
 })}
}

func TestTypedIRFlagBoolOrdinaryAdjacentRefusals(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,row:=range []struct{name,main string;readable bool}{
  {"second-parse",strings.Replace(typedIRFlagOrdinaryMain,"    flag.Parse()","    flag.Parse()\n    flag.Parse()",1),false},
  {"second-bool",strings.Replace(typedIRFlagOrdinaryMain,"    alias := option","    extra := flag.Bool(\"extra\",false,\"extra\")\n    _ = extra\n    alias := option",1),false},
  {"external-observer",strings.Replace(typedIRFlagOrdinaryMain,"    flag.Parse()","    flag.Parse()\n    fmt.Println(flag.NArg())",1),false},
  {"conditional-parse",strings.Replace(typedIRFlagOrdinaryMain,"    flag.Parse()","    if len(args)>1 { flag.Parse() }",1),false},
  {"extra-stock-effect",strings.Replace(strings.Replace(typedIRFlagOrdinaryMain,"    \"os\"","    \"os\"\n    \"runtime\"",1),"    flag.Parse()","    flag.Parse()\n    fmt.Println(runtime.Version())",1),false},
  {"readable",typedIRFlagOrdinaryMain,true},
 }{t.Run(row.name,func(t *testing.T){
  root:=t.TempDir();source:=filepath.Join(root,"source");typedIRFlagOrdinaryFixture(t,source,row.main)
  // Genuine Go-valid authored controls, not malformed syntax/type errors.
  p,e:=loadTypedIR(source,".","omit");if e!=nil||p==nil{t.Fatal("actual adjacent ordinary source check",e)}
  generated:=filepath.Join(root,"refused")
  // The public Run boundary encodes a structured Reject as status 2.
  // This direct internal entry reports typed refusal by panicking with
  // precisely that value; never classify an arbitrary panic as refusal.
  var rejection *Reject
  func(){
   defer func(){if recovered:=recover();recovered!=nil{
    actual,ok:=recovered.(Reject);if !ok{panic(recovered)}
    rejection=&actual
   }}()
   rc:=runTypedIRWithOrdinaryResourcesLayout(source,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",row.readable,row.readable)
   t.Fatalf("unsupported flag route returned without structured Reject: %s (status %d)",row.name,rc)
  }()
  if rejection==nil||rejection.Code!="typed-ir-unsupported"||rejection.Detail==""{t.Fatal("different actual structured flag refusal",row.name,rejection)}
  // Failed nomination must not grant the Args observer. The final
  // ordinary stock observer gate remains authoritative on this route.
  if row.name=="second-parse"&&rejection.Detail!="unproved actual selected os.Args stock observation flag/flag.go"{
   t.Fatal("different actual second Parse refusal",rejection)
  }
  t.Logf("actual ordinary structured flag refusal %s: %s",row.name,rejection.Detail)
  if _,e:=os.Lstat(generated);!os.IsNotExist(e){t.Fatal("atomic unproved flag source emitted crate",row.name,e)}
 })}
}
