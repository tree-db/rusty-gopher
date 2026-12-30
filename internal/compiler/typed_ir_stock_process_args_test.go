package compiler

import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "reflect"
 "runtime"
 "go/types"
 "strings"
 "testing"
 "time"
)

const typedIRProcessArgsSource=`package main
import("fmt";"os")
func inspect(args []string){
 fmt.Printf("%d/%d\n",len(args),cap(args))
 for i,a:=range args{fmt.Printf("%d:%d:%s\n",i,len(a),a)}
}
func main(){
 inspect(os.Args)
 tail:=os.Args[1:]
 fmt.Printf("%d/%d\n",len(tail),cap(tail))
 if len(tail)>0{tail[0]="changed";fmt.Printf("%s/%s\n",tail[0],os.Args[1])}
}
`

func TestTypedIRProcessArgsActualCopiedProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRProcessArgsSource)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||s.processExit==nil||s.processExit.args==nil||s.processExit.exit||verifyTypedIR(p)!=nil{t.Fatal("actual Args-only ordinary source",err)}
 args:=s.processExit.args
 if len(args.source)!=3||len(args.physical)!=1||s.processExit.revalidate(s)!=nil{t.Fatal("different actual Args-only checked receipt")}
 owner:=p.Function(p.Entry)
 var loads []*IRInstr
 for _,b:=range owner.Blocks[1:]{for j:=range b.Instrs{
  i:=&b.Instrs[j]
  if len(i.Places)==1&&args.physical[owner][i.Places[0]].expr!=nil{loads=append(loads,i)}
 }}
 if len(loads)!=3{t.Fatal("different actual Args-only load roster",len(loads))}
 second:=loads[1]
 original:=*second
 *second=IRInstr{Op:IRZero,Results:original.Results,Type:original.Type,Span:original.Span}
 ordinary:=verifyTypedIR(p)
 bad:=s.processExit.revalidate(s)
 *second=original
 if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||s.processExit.revalidate(s)!=nil{t.Fatal("missing actual Args sampling not refused/restored",ordinary,bad)}
 oldPlace:=second.Places
 second.Places=append([]IRPlaceID(nil),loads[0].Places...)
 ordinary=verifyTypedIR(p)
 bad=s.processExit.revalidate(s)
 second.Places=oldPlace
 if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||s.processExit.revalidate(s)!=nil{t.Fatal("copied actual Args place not refused/restored",ordinary,bad)}
 // Args-only cannot acquire an alternate prepared Exit role merely
 // because the same stock package was independently admitted.
 s.processExit.exit=true
 stale:=s.processExit.revalidate(s)
 s.processExit.exit=false
 if stale==nil||s.processExit.revalidate(s)!=nil{t.Fatal("stale Args-only Exit role not refused/restored",stale)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("restored actual Args-only emission",err)}
 mixed:=""
 // Insert at the final command function return without altering other source.
 mixed=strings.TrimSuffix(typedIRProcessArgsSource,"}\n")+" os.Exit(7)\n}\n"
 if mixed==typedIRProcessArgsSource{t.Fatal("missing mixed process source")}
 m:=readableStraightActualSource(t,mixed)
 mq,ms,err:=typedIRErrorsJoinPrepareOrdinary(m)
 if err!=nil||mq==nil||ms==nil||ms.processExit==nil||ms.processExit.args==nil||!ms.processExit.exit{t.Fatal("actual Args+Exit ordinary source",err)}
 // Copy just the independent readiness bit, keeping the genuine
 // canonical checked source call and physical Exit row unchanged.
 // Both final revalidation and direct dispatch must refuse; there
 // must be no silent fallback to another native/ordinary provider.
 var exitRow *IRInstr
 var exitOwner *IRFunction
 for _,fn:=range m.Functions{for _,block:=range fn.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if ms.processExit.matches(i.Symbol){
   if exitRow!=nil{t.Fatal("different actual mixed Exit call roster")}
   exitRow,exitOwner=i,fn
  }
 }}}
 if exitRow==nil||exitOwner==nil{t.Fatal("missing actual mixed Exit physical row")}
 e:=irRustEmitter{p:m,fn:exitOwner,interfaces:mq}
 ms.processExit.exit=false
 stale=ms.processExit.revalidate(ms)
 code,handled,dispatchErr:=ms.processExit.instruction(e,*exitRow)
 ms.processExit.exit=true
 restoredCode,restoredHandled,restoredErr:=ms.processExit.instruction(e,*exitRow)
 if stale==nil||!handled||dispatchErr==nil||code!=""||!restoredHandled||restoredErr!=nil||restoredCode==""||ms.processExit.revalidate(ms)!=nil{
  t.Fatal("stale mixed Exit role not refused/restored",stale,handled,dispatchErr,restoredHandled,restoredErr)
 }
}

func TestTypedIRProcessArgsAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"header-write",`package main;import("fmt";"os");func main(){os.Args=[]string{"x"};fmt.Println(len(os.Args))}`},
  {"header-address",`package main;import("fmt";"os");func main(){p:=&os.Args;fmt.Println(len(*p))}`},
  {"initializer",`package main;import("fmt";"os");var n=len(os.Args);func main(){fmt.Println(n)}`},
  {"spawn",`package main;import("fmt";"os");func main(){go func(){fmt.Println(len(os.Args))}();fmt.Println(len(os.Args))}`},
  {"other-variable",`package main;import("fmt";"os");func main(){fmt.Println(len(os.Args),os.Stdout)}`},
  {"other-call",`package main;import("fmt";"os");func main(){fmt.Println(len(os.Args),os.Getpid())}`},
  {"unowned-startup",`package main;import "os";func main(){println(len(os.Args))}`},
 }{t.Run(row.name,func(t *testing.T){
  dir:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":"module example.test/process_args_refusal\n\ngo 1.26.0\n","main.go":row.source}{
   if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err==nil&&p!=nil{
   q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
   if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  }
  if err==nil{t.Fatal("unproved adjacent os.Args operation obtained ordinary ownership")}
 })}
}

func TestTypedIRProcessArgsNativeBothLayouts(t *testing.T){
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"||runtime.Version()!="go1.26.3"{t.Skip("pinned ordinary process target required")}
 for k,v:=range map[string]string{
  "GOTOOLCHAIN":"local","GOENV":"off","GOWORK":"off","GOFLAGS":"","GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1",
  "CGO_ENABLED":"0","GOEXPERIMENT":"","GOCOMPILEDEBUG":"","GODEBUG":"","GOFIPS140":"off","GOCACHEPROG":"",
  "GOMAXPROCS":"2","GOTELEMETRY":"off","GOPROXY":"off","GOSUMDB":"off","RUSTUP_TOOLCHAIN":"1.93.1",
 }{t.Setenv(k,v)}
 need:=func(name string)string{t.Helper();p,err:=exec.LookPath(name);if err!=nil{
  if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("missing mandatory pinned CI tool",name,err)}
  t.Skip("optional local tool unavailable",name,err)
 };p,err=filepath.Abs(p);if err!=nil{t.Fatal(err)};return p}
 command:=func(path string,args ...string)string{t.Helper();data,err:=exec.Command(path,args...).CombinedOutput();if err!=nil{t.Fatal(path,args,err,string(data))};return strings.TrimSpace(string(data))}
 goTool:=need("go")
 if command(goTool,"env","GOVERSION","GOOS","GOARCH","GOAMD64")!="go1.26.3\nlinux\namd64\nv1"{t.Fatal("different actual native Go profile")}
 rustup:=need("rustup")
 installed:=false
 for _,line:=range strings.Split(command(rustup,"toolchain","list"),"\n"){f:=strings.Fields(line);if len(f)>0&&f[0]=="1.93.1-x86_64-unknown-linux-gnu"{installed=true}}
 if !installed{if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("mandatory Rust 1.93.1 absent")};t.Skip("optional local pinned Rust absent")}
 rustc:=command(rustup,"which","rustc")
 if !filepath.IsAbs(rustc)||!strings.HasPrefix(command(rustc,"--version"),"rustc 1.93.1 "){t.Fatal("different actual Rust tool")}
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 linkers:=filepath.Join(root,"linkers");empty:=filepath.Join(root,"empty-runtime");home:=filepath.Join(root,"home");tmp:=filepath.Join(root,"tmp")
 for _,d:=range []string{linkers,empty,home,tmp}{if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)}}
 for _,tool:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
  if err=os.Symlink(need(tool),filepath.Join(linkers,tool));err!=nil{t.Fatal(err)}
 }
 for _,d:=range []string{linkers,empty}{if _,err=os.Stat(filepath.Join(d,"go"));!os.IsNotExist(err){t.Fatal("runtime/build unexpectedly contains Go",d,err)}}
 type observation struct{out,stderr string;status int}
 runRaw:=func(binary string,args []string)observation{
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,binary,args...)
  // Execute the actual binary using exactly the same genuine argv0 in
  // native and Rust; generated code has no special argv0 rewrite.
  cmd.Args[0]="actual-argv0"
  cmd.Env=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
  var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
  err:=cmd.Run();got:=0;if e,ok:=err.(*exec.ExitError);ok{got=e.ExitCode()}else if err!=nil{got=-1}
  if ctx.Err()!=nil||got<0{t.Fatal("actual command invocation failed",binary,got,err,stderr.String())}
  return observation{out.String(),stderr.String(),got}
 }
 run:=func(binary string,args []string,status int)observation{
  t.Helper()
  got:=runRaw(binary,args)
  if got.status!=status||got.stderr!=""{t.Fatal("actual command failed",binary,got,status)}
  return got
 }
 cases:=[][]string{nil,{""},{"a","b"},{"a","","\xff\x80"},{"--","-2","-v=false"},{"-h","--",""}}
 for _,n:=range []int{7,15,31,32,33,63,64,65,127,128,129,511,512,513,2047,2048}{
  args:=make([]string,n);for i:=range args{args[i]=fmt.Sprintf("%d",i)};cases=append(cases,args)
 }
 for _,mixed:=range []bool{false,true}{t.Run(fmt.Sprintf("exit-%v",mixed),func(t *testing.T){
  source:=typedIRProcessArgsSource
  status:=0
  if mixed{
   // Exact independently source-admitted combined neutral (both
   // layouts). This adds Version to the same process parity runs
   // without adding another Rust build or changing Args-only controls.
   source=strings.TrimSuffix(source,"}\n")+" os.Exit(7)\n}\n"
   source=strings.Replace(source,`import("fmt";"os")`,`import("fmt";"os"; rt "runtime")`,1)
   source=strings.Replace(source,"func main(){","func main(){\n fmt.Printf(\"%s/%s/%s\\n\",rt.Version(),rt.GOOS,rt.GOARCH)",1)
   status=7
  }
  name:=fmt.Sprintf("exit-%v",mixed);fixture:=filepath.Join(root,name);if err=os.Mkdir(fixture,0700);err!=nil{t.Fatal(err)}
  mod:="module example.test/process_args_parity\n\ngo 1.23\n"
  for n,b:=range map[string]string{"go.mod":mod,"main.go":source}{if err=os.WriteFile(filepath.Join(fixture,n),[]byte(b),0600);err!=nil{t.Fatal(err)}}
  native:=filepath.Join(root,name+"-native")
  // Actual production source admission for both layouts precedes any native execution.
  outputs:=map[bool]string{}
  for _,readable:=range []bool{false,true}{
   generated:=filepath.Join(root,fmt.Sprintf("%s-readable-%v",name,readable))
   if status:=runTypedIRWithOrdinaryResourcesLayout(fixture,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("actual process Args source refusal",status)}
   outputs[readable]=generated
  }
  cmd:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".");cmd.Dir=fixture
  if out,err:=cmd.CombinedOutput();err!=nil{t.Fatal("actual native Args build",err,string(out))}
  expected:=make([]observation,len(cases))
  for i,args:=range cases{
   expected[i]=run(native,args,status)
   // Independent byte and alias witness, with native actual capacity as
   // oracle (not a second copy of the allocator rounding algorithm).
   if !strings.Contains(expected[i].out,"0:12:actual-argv0\n")||len(args)>0&&!strings.HasSuffix(expected[i].out,"changed/changed\n"){t.Fatal("native byte/alias observation differs",i,expected[i])}
   if i==3&&!strings.Contains(expected[i].out,"3:2:\xff\x80\n"){t.Fatal("native non-UTF8 bytes differ",expected[i])}
   if mixed&&!strings.HasPrefix(expected[i].out,runtime.Version()+"/"+runtime.GOOS+"/"+runtime.GOARCH+"\n"){t.Fatal("native actual combined version/target differs",expected[i])}
   if i==4&&!strings.Contains(expected[i].out,"1:2:--\n2:2:-2\n3:8:-v=false\n"){t.Fatal("native actual raw argument tokens differ",expected[i])}
  }
  for _,readable:=range []bool{false,true}{
   generated:=outputs[readable]
   for _,release:=range []bool{false,true}{
    binary:=filepath.Join(root,fmt.Sprintf("%s-%v-%v",name,readable,release))
    dep:=binary+".d"
    main:=filepath.Join(generated,"src","main.rs")
    argv:=[]string{"--edition=2021","--crate-name","go2rust_args_parity","--emit=link,dep-info="+dep,"-o",binary,main}
    if release{argv=append(argv,"-C","opt-level=3")}
    c:=exec.Command(rustc,argv...);c.Dir=generated
    c.Env=[]string{"PATH="+linkers,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
    if out,err:=c.CombinedOutput();err!=nil{t.Fatal("actual generated Rust Args build",readable,release,err,string(out))}
    raw,err:=os.ReadFile(dep);if err!=nil{t.Fatal(err)}
    selected,err:=typedIRBitsDepInfoSelectedPrerequisites(raw,generated,binary);if err!=nil{t.Fatal(err)}
    seenMain,seenMemory,seenArgs:=false,false,false
    for _,p:=range selected{if p==main{seenMain=true};if p==filepath.Join(generated,"src","go_memory.rs"){seenMemory=true};if p==filepath.Join(generated,"src","go_process_args.rs"){seenArgs=true}}
    if !seenMain||!seenMemory||!seenArgs{t.Fatal("actual Rust linkage lacks emitted command, original memory or optional process args asset",selected)}
    for i,args:=range cases{if got:=run(binary,args,status);got!=expected[i]{t.Fatal("actual generated Args native mismatch",readable,release,i,got,expected[i])}}
   }
  }
  for n,want:=range map[string]string{"go.mod":mod,"main.go":source}{got,err:=os.ReadFile(filepath.Join(fixture,n));if err!=nil||string(got)!=want{t.Fatal("original neutral source changed",n,err)}}
 })}
 t.Run("range-evaluation",func(t *testing.T){
  source:=typedIRProcessArgsRangeNativeSource
  name:="range-evaluation";fixture:=filepath.Join(root,name)
  if err=os.Mkdir(fixture,0700);err!=nil{t.Fatal(err)}
  mod:="module example.test/range-native-witness\n\ngo 1.23\n"
  for n,b:=range map[string]string{"go.mod":mod,"main.go":source}{if err=os.WriteFile(filepath.Join(fixture,n),[]byte(b),0600);err!=nil{t.Fatal(err)}}
  outputs:=map[bool]string{}
  for _,readable:=range []bool{false,true}{
   generated:=filepath.Join(root,fmt.Sprintf("%s-readable-%v",name,readable))
   if status:=runTypedIRWithOrdinaryResourcesLayout(fixture,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("actual range native witness source refusal",readable,status)}
   outputs[readable]=generated
  }
  native:=filepath.Join(root,name+"-native")
  cmd:=exec.Command(goTool,"build","-p=2","-mod=readonly","-trimpath","-buildvcs=false","-o",native,".");cmd.Dir=fixture
  if out,err:=cmd.CombinedOutput();err!=nil{t.Fatal("actual native range build",err,string(out))}
  // Exact 14-mode independently observed native witness. Fatal
  // diagnostics differ by language; compare observable order/output,
  // successful completion vs trap, and the actual trap category.
  rows:=[]struct{mode,out,goTrap,rustTrap string}{
   {"map-generic","","index out of range","slice index out of range"},
   {"map-concrete","body\n","",""},
   {"literal-generic","","slice bounds out of range","slice bounds out of range"},
   {"literal-concrete","body\n","",""},
   {"map-generic-blank","","index out of range","slice index out of range"},
   {"literal-generic-blank","","slice bounds out of range","slice bounds out of range"},
   {"map-generic-call","operand\nbody\n","",""},
   {"map-concrete-call","operand\nbody\n","",""},
   {"literal-generic-call","operand\nbody\n","",""},
   {"literal-concrete-call","operand\nbody\n","",""},
   {"nil-owner-single","body 0\n","",""},
   {"nil-owner-blank","","nil pointer dereference","nil Go pointer"},
   {"harmless-blank","body 0\n","",""},
   {"folded-closure","size 8\nafter\n","",""},
  }
  for _,row:=range rows{
   observed:=runRaw(native,[]string{row.mode})
   if observed.out!=row.out||row.goTrap==""&&(observed.status!=0||observed.stderr!="")||
    row.goTrap!=""&&(observed.status!=2||!strings.Contains(observed.stderr,row.goTrap)){t.Fatal("native range oracle differs",row.mode,observed)}
  }
  for _,readable:=range []bool{false,true}{for _,release:=range []bool{false,true}{
   generated:=outputs[readable];binary:=filepath.Join(root,fmt.Sprintf("%s-%v-%v",name,readable,release));dep:=binary+".d"
   main:=filepath.Join(generated,"src","main.rs")
   argv:=[]string{"--edition=2021","--crate-name","go2rust_range_parity","--emit=link,dep-info="+dep,"-o",binary,main}
   if release{argv=append(argv,"-C","opt-level=3")}
   c:=exec.Command(rustc,argv...);c.Dir=generated;c.Env=[]string{"PATH="+linkers,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
   if out,err:=c.CombinedOutput();err!=nil{t.Fatal("actual generated Rust range build",readable,release,err,string(out))}
   raw,err:=os.ReadFile(dep);if err!=nil{t.Fatal(err)}
   selected,err:=typedIRBitsDepInfoSelectedPrerequisites(raw,generated,binary);if err!=nil{t.Fatal(err)}
   seenMain,seenMemory,seenArgs:=false,false,false
   for _,path:=range selected{if path==main{seenMain=true};if path==filepath.Join(generated,"src","go_memory.rs"){seenMemory=true};if path==filepath.Join(generated,"src","go_process_args.rs"){seenArgs=true}}
   if !seenMain||!seenMemory||!seenArgs{t.Fatal("actual Rust range linkage lacks expected assets",selected)}
   for _,row:=range rows{
    observed:=runRaw(binary,[]string{row.mode})
    if observed.out!=row.out||row.rustTrap==""&&(observed.status!=0||observed.stderr!="")||
     row.rustTrap!=""&&(observed.status<=0||!strings.Contains(observed.stderr,row.rustTrap)){t.Fatal("generated range semantics differ",readable,release,row.mode,observed)}
   }
  }}
  for n,want:=range map[string]string{"go.mod":mod,"main.go":source}{got,err:=os.ReadFile(filepath.Join(fixture,n));if err!=nil||string(got)!=want{t.Fatal("original range witness changed",n,err)}}
 })
}

const typedIRProcessArgsRangeNativeSource=`package main

import (
 "fmt"
 "os"
 "unsafe"
)

type holder struct{ A [1]int }

func mapGeneric[T ~[1]int](m map[string]T) {
 for range m[os.Args[999]] { fmt.Println("body") }
}
func mapConcrete(m map[string][1]int) {
 for range m[os.Args[999]] { fmt.Println("body") }
}
func literalGeneric[T ~[1][]string]() {
 for range (T{os.Args[:999]}) { fmt.Println("body") }
}
func literalConcrete() {
 for range [1][]string{os.Args[:999]} { fmt.Println("body") }
}
func mapGenericBlank[T ~[1]int](m map[string]T) {
 for i,_:=range m[os.Args[999]] { fmt.Println("body",i) }
}
func literalGenericBlank[T ~[1][]string]() {
 for i,_:=range (T{os.Args[:999]}) { fmt.Println("body",i) }
}
func keyCall() string {
 fmt.Println("operand")
 return "x"
}
func argCall() []string {
 fmt.Println("operand")
 return nil
}
func mapGenericCall[T ~[1]int](m map[string]T) {
 for range m[keyCall()] { fmt.Println("body") }
}
func mapConcreteCall(m map[string][1]int) {
 for range m[keyCall()] { fmt.Println("body") }
}
func literalGenericCall[T ~[1][]string]() {
 for range (T{argCall()}) { fmt.Println("body") }
}
func literalConcreteCall() {
 for range [1][]string{argCall()} { fmt.Println("body") }
}
func nilOwnerSingle() {
 var p *holder
 for i:=range p.A { fmt.Println("body",i) }
}
func nilOwnerBlank() {
 var p *holder
 for i,_:=range p.A { fmt.Println("body",i) }
}
func harmlessBlank() {
 for i,_:=range [1][]string{os.Args} { fmt.Println("body",i) }
}
func main() {
 switch os.Args[1] {
 case "map-generic": mapGeneric[[1]int](nil)
 case "map-concrete": mapConcrete(nil)
 case "literal-generic": literalGeneric[[1][]string]()
 case "literal-concrete": literalConcrete()
 case "map-generic-blank": mapGenericBlank[[1]int](nil)
 case "literal-generic-blank": literalGenericBlank[[1][]string]()
 case "map-generic-call": mapGenericCall[[1]int](nil)
 case "map-concrete-call": mapConcreteCall(nil)
 case "literal-generic-call": literalGenericCall[[1][]string]()
 case "literal-concrete-call": literalConcreteCall()
 case "nil-owner-single": nilOwnerSingle()
 case "nil-owner-blank": nilOwnerBlank()
 case "harmless-blank": harmlessBlank()
 case "folded-closure":
  fmt.Println("size",unsafe.Sizeof(func(){fmt.Println("closure",os.Args[999])}))
  fmt.Println("after")
 }
}
`

func TestTypedIRProcessArgsRangeWitnessSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRProcessArgsRangeNativeSource)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||s.processExit==nil||s.processExit.args==nil||verifyTypedIR(p)!=nil{t.Fatal("actual native range witness source",err)}
 proof:=s.processExit.args
 if len(proof.source)!=5||len(proof.folded)!=4||s.processExit.revalidate(s)!=nil{t.Fatal("different actual native range witness source roster",len(proof.source),len(proof.folded))}
 count:=0
 for _,rows:=range proof.physical{count+=len(rows)}
 if count!=5{t.Fatal("different actual native range witness evaluated load census",count)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual native range witness source emission",err)}
 dir:=t.TempDir()
 for n,b:=range map[string]string{"go.mod":"module example.test/range-native-witness\n\ngo 1.23\n","main.go":typedIRProcessArgsRangeNativeSource}{if err=os.WriteFile(filepath.Join(dir,n),[]byte(b),0600);err!=nil{t.Fatal(err)}}
 for _,readable:=range []bool{false,true}{
  generated:=filepath.Join(t.TempDir(),"out")
  if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("actual native range witness both-layout source",readable,status)}
 }
}

func TestTypedIRProcessArgsFoldedSourceAndAsset(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string;evaluated,folded int}{
  {"plain-exit",`package main
import("fmt";"os")
func main(){fmt.Println(7);os.Exit(7)}
`,0,0},
  {"folded-exit",`package main
import("fmt";"os";"unsafe")
const size=unsafe.Sizeof(os.Args)
const count=len([1][]string{os.Args})
func main(){fmt.Println(int(size),int(unsafe.Sizeof(os.Args)),count);os.Exit(7)}
`,0,3},
  {"mixed",`package main
import("fmt";"os";"unsafe")
func main(){fmt.Println(len(os.Args),int(unsafe.Sizeof(os.Args)));os.Exit(7)}
`,1,1},
  {"generic-folded-exit",`package main
import("fmt";"os";"unsafe")
func size[T any]() uintptr{return unsafe.Sizeof(struct{x T;s []string}{s:os.Args})}
func main(){fmt.Println(int(size[int8]()),int(size[[32]byte]()));os.Exit(7)}
`,0,1},
  {"generic-mixed",`package main
import("fmt";"os";"unsafe")
func size[T any]() uintptr{return unsafe.Sizeof(struct{x T;s []string}{s:os.Args})}
func main(){fmt.Println(len(os.Args),int(size[int8]()),int(size[[32]byte]()));os.Exit(7)}
`,1,1},
  {"range-zero-variable",`package main
import("fmt";"os")
func main(){for range [1][]string{os.Args}{fmt.Println(1)};os.Exit(7)}
`,0,1},
  {"range-index-and-blank",`package main
import("fmt";"os")
func main(){for i,_:=range [1][]string{os.Args}{fmt.Println(i)};os.Exit(7)}
`,0,1},
  {"range-two-value",`package main
import("fmt";"os")
func main(){for i,a:=range [1][]string{os.Args}{fmt.Println(i,len(a))};os.Exit(7)}
`,1,0},
  {"range-nonconstant-call",`package main
import("fmt";"os")
func other()[]string{return nil}
func main(){for range [2][]string{os.Args,other()}{fmt.Println(1)};os.Exit(7)}
`,1,0},
  {"range-receive",`package main
import("fmt";"os")
func main(){c:=make(chan []string,1);c<-nil;for range [2][]string{os.Args,<-c}{fmt.Println(1)};os.Exit(7)}
`,1,0},
  {"range-active-body",`package main
import("fmt";"os")
func main(){for range [1]int{0}{fmt.Println(len(os.Args))};os.Exit(7)}
`,1,0},
  {"range-mixed",`package main
import("fmt";"os")
func main(){for range [1][]string{os.Args}{fmt.Println(len(os.Args))};os.Exit(7)}
`,1,1},
  {"range-generic-map",`package main
import("fmt";"os")
func walk[T ~[1]int](m map[string]T){for range m[os.Args[0]]{fmt.Println(1)}}
func main(){walk[[1]int](nil);os.Exit(7)}
`,1,0},
  {"range-generic-literal",`package main
import("fmt";"os")
func walk[T ~[1][]string](){for range (T{os.Args}){fmt.Println(1)}}
func main(){walk[[1][]string]();os.Exit(7)}
`,1,0},
  {"range-blank-trap-source",`package main
import("fmt";"os")
type owner struct{Array [1]int}
func main(){var owners [256]*owner;for i,_:=range owners[os.Args[0][0]].Array{fmt.Println(i)};os.Exit(7)}
`,1,0},
  {"range-key-trap-source-omitted",`package main
import("fmt";"os")
type owner struct{Array [1]int}
func main(){var owners [256]*owner;for i:=range owners[os.Args[0][0]].Array{fmt.Println(i)};os.Exit(7)}
`,0,1},
  {"folded-closure",`package main
import("fmt";"os";"unsafe")
func main(){fmt.Println(int(unsafe.Sizeof(func(){_ = os.Args})));os.Exit(7)}
`,0,1},
  {"folded-closure-mixed",`package main
import("fmt";"os";"unsafe")
func main(){fmt.Println(len(os.Args),int(unsafe.Sizeof(func(){_ = os.Args})));os.Exit(7)}
`,1,1},
  {"nested-folded-closure",`package main
import("fmt";"os";"unsafe")
func main(){fmt.Println(int(unsafe.Sizeof(func(){_ = func(){_ = os.Args}})));os.Exit(7)}
`,0,1},
  {"nested-folded-closure-mixed",`package main
import("fmt";"os";"unsafe")
func main(){fmt.Println(len(os.Args),int(unsafe.Sizeof(func(){_ = func(){_ = os.Args}})));os.Exit(7)}
`,1,1},
  {"range-folded-literal",`package main
import("fmt";"os")
func main(){for range [1]func(){func(){fmt.Println(len(os.Args))}}{fmt.Println(1)};os.Exit(7)}
`,0,1},
  {"range-evaluated-literal",`package main
import("fmt";"os")
func main(){for _,f:=range [1]func(){func(){fmt.Println(len(os.Args))}}{f()};os.Exit(7)}
`,1,0},
  {"range-active-literal-body",`package main
import("fmt";"os")
func main(){for range [1]int{0}{func(){fmt.Println(len(os.Args))}()};os.Exit(7)}
`,1,0},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||s.processExit==nil||!s.processExit.exit||verifyTypedIR(p)!=nil{t.Fatal("actual checker-folded os.Args/Exit source",err)}
  owner:=s.processExit
  typedIRStockTestRequireFoldedClosureGraph(t,p,s.bindings,row.name)
  if row.evaluated==0{
   if owner.args!=nil||row.folded==0&&owner.foldedArgs!=nil||row.folded!=0&&(owner.foldedArgs==nil||len(owner.foldedArgs.source)!=0||len(owner.foldedArgs.folded)!=row.folded){t.Fatal("different folded-only Args source receipt")}
  }else{
   args:=owner.args
   if args==nil||owner.foldedArgs!=nil||len(args.source)!=row.evaluated||len(args.folded)!=row.folded{t.Fatal("different mixed evaluated/folded Args source receipt")}
   // Actual otherwise ordinary canonical Args load cannot be copied to
   // a checker-folded source occurrence. Recertify the source spans and
   // ordinary validity, then require the independent Args proof refusal.
   var foldedSpan IRSpan
   for expr:=range args.folded{foldedSpan=p.SpanNode(expr)}
   found:=0
   for f,rows:=range args.physical{for pid,site:=range rows{
    i:=&f.Blocks[site.block].Instrs[site.index]
    place:=&f.Places[pid];value:=&f.Values[site.result]
    if row.folded>0{
     old,oldPlace,oldValue:=i.Span,place.Span,value.Span
     i.Span,place.Span,value.Span=foldedSpan,foldedSpan,foldedSpan
     ordinary,bad:=verifyTypedIR(p),owner.revalidate(s)
     i.Span,place.Span,value.Span=old,oldPlace,oldValue
     if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||owner.revalidate(s)!=nil{t.Fatal("copied Args load at folded source site not refused/restored",ordinary,bad)}
    }
    found++
   }}
   if found!=row.evaluated{t.Fatal("different evaluated Args load roster",found)}
  }
  if strings.HasPrefix(row.name,"generic-"){
   proof:=owner.args;if proof==nil{proof=owner.foldedArgs}
   for _,site:=range proof.folded{typedIRStockTestRequireGenericFoldedLayout(t,p,s.bindings,site.constant,32,56)}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checker-folded Args emission",err)}
  // Preserve the exact protected ordinary memory bytes. The older
  // archive class/memory pin already differed from these bytes before
  // this process provider. Do not change that historical pin or claim
  // that its inherited refusal is repaired by the optional module.
  const protectedMemorySHA="5257aadd85c53147559d9b7577afa280a0b8da36c96d17300e4ae3cd87154523"
  if typedIRManualDigest([]byte(genericMemoryRuntime))!=protectedMemorySHA{t.Fatal("changed exact protected memory asset")}
  if _,err=typedIROwnedArchiveLibraryStockClasses(&typedIROwnedArchiveLibraryBinding{source:p});err!=nil{
   if protectedMemorySHA==typedIROwnedArchiveNilCopyMemorySHA||!strings.Contains(err.Error(),"same exact previously qualified stock default class and memory bytes"){t.Fatal("unexpected actual archive stock class/memory guard",err)}
   t.Logf("inherited protected/archive memory pin mismatch (protected %s, historical %s): %v",protectedMemorySHA,typedIROwnedArchiveNilCopyMemorySHA,err)
  }
  dir:=t.TempDir();src:=filepath.Join(dir,"source");out:=filepath.Join(dir,"generated")
  if err=os.Mkdir(src,0700);err!=nil{t.Fatal(err)}
  for name,body:=range map[string]string{"go.mod":"module example.test/process_args_folded\n\ngo 1.23\n","main.go":row.source}{
   if err=os.WriteFile(filepath.Join(src,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  if status:=runTypedIR(src,".",out,"none","","omit");status!=0{t.Fatal("actual folded Args CLI source",status)}
  memory,err:=os.ReadFile(filepath.Join(out,"src","go_memory.rs"))
  if err!=nil||typedIRManualDigest(memory)!=protectedMemorySHA{t.Fatal("actual emitted original protected memory asset",err)}
  root,err:=os.ReadFile(filepath.Join(out,"src","main.rs"));if err!=nil{t.Fatal(err)}
  asset,err:=os.ReadFile(filepath.Join(out,"src","go_process_args.rs"))
  if row.evaluated==0{
   if !os.IsNotExist(err)||bytes.Contains(root,[]byte("mod go_process_args;")){t.Fatal("folded-only/absent Args acquired runtime asset",err)}
  }else if err!=nil||!bytes.Equal(asset,typedIRProcessArgsRuntime)||bytes.Count(root,[]byte("mod go_process_args;"))!=1{t.Fatal("missing actual unique optional Args runtime asset",err)}
 })}
}

func TestTypedIRProcessArgsFoldedImportOwners(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const module="example.test/folded-import-owner"
 const helperFolded=`package helper
import("fmt";"os")
func Value() int{fmt.Println("helper");return len([1][]string{os.Args})}
`
 const mainExit=`package main
import("fmt";"os";"example.test/folded-import-owner/helper")
func main(){fmt.Println(helper.Value());os.Exit(7)}
`
 for _,row:=range []struct{name,main,helper,foldedPath string;args,exit,reject bool}{
  {"source-only",`package main
import("fmt";"os")
func main(){fmt.Println(len([1][]string{os.Args}))}
`,"",module,false,false,false},
  {"mixed-exit",mainExit,helperFolded,module+"/helper",false,true,false},
  {"mixed-args",`package main
import("fmt";"os";"example.test/folded-import-owner/helper")
func main(){fmt.Println(len(os.Args),helper.Value())}
`,helperFolded,module+"/helper",true,false,false},
  {"missing-helper-fmt",mainExit,`package helper
import "os"
func Value()int{return len([1][]string{os.Args})}
`,"",false,true,true},
  {"other-unentered-os-source",mainExit,`package helper
import("fmt";"os")
func dormant(){_ = os.Stdout}
func Value()int{fmt.Println("helper");return len([1][]string{os.Args})}
`,"",false,true,true},
  {"blank-helper-os-import",mainExit,`package helper
import("fmt";_ "os")
func Value()int{fmt.Println("helper");return 1}
`,"",false,true,true},
 }{t.Run(row.name,func(t *testing.T){
  dir:=t.TempDir()
  mod:="module "+module+"\n\ngo 1.23\n"
  for n,body:=range map[string]string{"go.mod":mod,"main.go":row.main}{if err:=os.WriteFile(filepath.Join(dir,n),[]byte(body),0600);err!=nil{t.Fatal(err)}}
  if row.helper!=""{
   sub:=filepath.Join(dir,"helper");if err:=os.Mkdir(sub,0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(filepath.Join(sub,"helper.go"),[]byte(row.helper),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if row.reject{
   if err==nil&&p!=nil{
    q,_,prepareErr:=typedIRErrorsJoinPrepareOrdinary(p);err=prepareErr
    if err==nil&&q!=nil{err=emitTypedIR(p,q)}
   }
   if err==nil{t.Fatal("unproved os source-only importer admitted")}
   return
  }
  if err!=nil||p==nil{t.Fatal("actual folded-only os source",err)}
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||s.processExit==nil||verifyTypedIR(p)!=nil{t.Fatal("actual prepared folded-only os import",err)}
  owner:=s.processExit
  if (owner.args!=nil)!=row.args||owner.exit!=row.exit||len(owner.foldedOwners)!=1{t.Fatal("different actual operation roles/source-only import census")}
  var source *types.Package
  for src,count:=range owner.foldedOwners{if src.Path()==row.foldedPath&&count==1{source=src}}
  if source==nil||q.standardUses[source][owner.os]||!q.ownsStandardImport(source,owner.os)||owner.revalidate(s)!=nil{t.Fatal("source-only os importer incorrectly needs or lacks physical role")}
  old:=owner.foldedOwners[source];delete(owner.foldedOwners,source)
  bad:=owner.revalidate(s);accepted:=q.ownsStandardImport(source,owner.os)
  owner.foldedOwners[source]=old
  if bad==nil||accepted||owner.revalidate(s)!=nil||!q.ownsStandardImport(source,owner.os){t.Fatal("missing final folded-only os import owner not refused/restored",bad,accepted)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual folded-only os importer emission",err)}
  for _,readable:=range []bool{false,true}{
   generated:=filepath.Join(t.TempDir(),"out")
   if status:=runTypedIRWithOrdinaryResourcesLayout(dir,".",generated,"none","","omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",readable,readable);status!=0{t.Fatal("actual folded-only os import source",readable,status)}
   raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-stock-process-exit.json"));if err!=nil{t.Fatal(err)}
   var receipt struct{Operations []string `json:"operations"`;FoldedOwners []string `json:"args_folded_only_startup_owners"`}
   if err=json.Unmarshal(raw,&receipt);err!=nil{t.Fatal(err)}
   want:=[]string{};if row.args{want=append(want,"os.Args")};if row.exit{want=append(want,"os.Exit(int)")}
   if !reflect.DeepEqual(receipt.Operations,want)||len(receipt.FoldedOwners)!=1||receipt.FoldedOwners[0]!=row.foldedPath{t.Fatal("different actual source-only startup receipt",string(raw))}
   asset,err:=os.ReadFile(filepath.Join(generated,"src","go_process_args.rs"))
   if row.args{if err!=nil||!bytes.Equal(asset,typedIRProcessArgsRuntime){t.Fatal("missing evaluated Args runtime asset",err)}}else if !os.IsNotExist(err){t.Fatal("source-only importer acquired Args runtime asset",err)}
  }
 })}
}

func TestTypedIRProcessArgsLexicalInitializationBoundary(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string;reject,closure bool;evaluated,folded int}{
  {"init-literal",`package main
import("fmt";"os")
func init(){func(){fmt.Println(len(os.Args))}()}
func main(){fmt.Println(1);os.Exit(7)}
`,true,true,1,0},
  {"package-variable-literal",`package main
import("fmt";"os")
var n=func()int{return len(os.Args)}()
func main(){fmt.Println(n);os.Exit(7)}
`,true,true,1,0},
  {"ordinary-nested-literals",`package main
import("fmt";"os")
func main(){func(){func(){fmt.Println(len(os.Args))}()}();os.Exit(7)}
`,false,true,1,0},
  {"ordinary-method-init",`package main
import("fmt";"os")
type meter struct{v int}
func(m meter)init(){fmt.Println(m.v,len(os.Args))}
func main(){m:=meter{v:3};m.init();os.Exit(7)}
`,false,false,1,0},
  {"folded-startup",`package main
import("fmt";"os";"unsafe")
var n=len([1][]string{os.Args})
func init(){fmt.Println(int(unsafe.Sizeof(func(){_ = os.Args})))}
func main(){fmt.Println(n);os.Exit(7)}
`,false,false,0,2},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  var variable *types.Var
  for _,pkg:=range p.Packages[1:]{for _,dep:=range pkg.Source.Type.Imports(){if dep.Path()=="os"{
   actual:=typedIRProcessArgsVariable(dep)
   if actual==nil||variable!=nil&&variable!=actual{t.Fatal("different actual canonical Args startup source")}
   variable=actual
  }}}
  if variable==nil{t.Fatal("missing actual canonical Args startup source")}
  observed,closure:=0,false
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRLoad||len(i.Places)!=1{continue}
   pid:=i.Places[0];if pid==0||int(pid)>=len(f.Places){continue}
   if typedIRProcessArgsSymbol(p,f.Places[pid].Symbol,variable){observed++;closure=closure||f.Closure!=0}
  }}}
  if observed!=row.evaluated||closure!=row.closure{t.Fatal("different actual checked physical Args startup control",observed,closure)}
  if row.reject{
   if err==nil||!strings.Contains(err.Error(),"ordinary os.Args does not own an initializer or package initialization"){t.Fatal("evaluated initializer literal not specifically refused",err)}
   return
  }
  if err!=nil||q==nil||s==nil||s.processExit==nil||verifyTypedIR(p)!=nil{t.Fatal("ordinary/folded lexical Args control",err)}
  owner:=s.processExit;proof:=owner.args
  if row.evaluated==0{if proof!=nil{t.Fatal("folded startup acquired actual Args role")};proof=owner.foldedArgs}
  if proof==nil||len(proof.source)!=row.evaluated||len(proof.folded)!=row.folded||owner.revalidate(s)!=nil{t.Fatal("different ordinary/folded Args source roster")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual lexical Args control emission",err)}
 })}
}
