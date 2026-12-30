package compiler

import(
 "bytes"
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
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
 run:=func(binary string,args []string,status int)observation{
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,binary,args...)
  // Execute the actual binary using exactly the same genuine argv0 in
  // native and Rust; generated code has no special argv0 rewrite.
  cmd.Args[0]="actual-argv0"
  cmd.Env=[]string{"PATH="+empty,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C","LANG=C"}
  var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
  err:=cmd.Run();got:=0;if e,ok:=err.(*exec.ExitError);ok{got=e.ExitCode()}else if err!=nil{got=-1}
  if ctx.Err()!=nil||got!=status||stderr.Len()!=0{t.Fatal("actual command failed",binary,got,status,err,stderr.String())}
  return observation{out.String(),stderr.String(),got}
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
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||s.processExit==nil||!s.processExit.exit||verifyTypedIR(p)!=nil{t.Fatal("actual checker-folded os.Args/Exit source",err)}
  owner:=s.processExit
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
