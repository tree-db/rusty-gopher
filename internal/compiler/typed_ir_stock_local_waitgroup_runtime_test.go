package compiler

import (
 "bytes"
 "context"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
 "time"
)

const typedIRLocalWaitGroupFreshSource=`package main
import "sync"
func first(group *sync.WaitGroup,gate chan int,out chan int,n int){
 k:=<-gate
 if k>0{n+=k}
 out<-n
 group.Done()
}
func second(group *sync.WaitGroup,gate chan int,out chan int,n int){
 k:=<-gate
 if k>0{n+=k}
 out<-n
 group.Done()
}
func main(){
 var group sync.WaitGroup
 gate:=make(chan int,2)
 out:=make(chan int,2)
 group.Add(2)
 go first(&group,gate,out,3)
 go second(&group,gate,out,7)
 gate<-2
 gate<-2
 group.Wait()
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`

func TestTypedIRLocalWaitGroupCheckedOwnerAndWorkers(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRLocalWaitGroupFreshSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked local WaitGroup source",err)}
 owner:=stock.waitGroup
 if owner==nil||!owner.local||len(owner.workers)!=2||len(owner.localFormals)!=2||len(owner.spawns)!=2||len(owner.localSpawnArgs)!=2||
  len(owner.localInit)!=3||owner.revalidate(stock)!=nil{t.Fatal("different actual local WaitGroup owner census")}
 action:=stock.syncStartup
 if action==nil||len(stock.initializationActions())!=1||stock.initializationActions()[0]!=action||
  action.caller!=owner||!action.dueFor(owner.entry.Package)||action.revalidate()!=nil{
  t.Fatal("missing represented sync startup action")
 }
 if selected,err:=action.startupOwner(p,q);err!=nil||selected!=owner.stock{t.Fatal("different represented sync startup owner",err)}
 oldDue:=action.due;action.due=0;refusal:=action.revalidate();action.due=oldDue
 if refusal==nil||action.revalidate()!=nil{t.Fatal("copied missing sync startup due boundary")}
 oldSize:=action.runtimeSize;action.runtimeSize++
 refusal=action.revalidate();action.runtimeSize=oldSize
 if refusal==nil||action.revalidate()!=nil{t.Fatal("copied runtime notifyList size")}
 first:=readableStraightActualFunction(t,p,"first")
 second:=readableStraightActualFunction(t,p,"second")
 if !owner.workers[first]||!owner.workers[second]||owner.localFormals[first]==owner.localFormals[second]||
  owner.localFormals[first]!=first.Params[0]||owner.localFormals[second]!=second.Params[0]{t.Fatal("different exact worker pointer formal roster")}
 refuse:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p);refusal:=owner.revalidate(stock);restore()
  if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||owner.revalidate(stock)!=nil{
   t.Fatal(label,"ordinary-valid copied local ownership not refused/restored",ordinary,refusal)
  }
 }
 var launches []typedIRRecoverSite
 for site:=range owner.spawns{launches=append(launches,site)}
 if len(launches)!=2{t.Fatal("different actual launch census")}
 if launches[0].index>launches[1].index{launches[0],launches[1]=launches[1],launches[0]}
 a,b:=launches[0],launches[1]
 if a.owner!=owner.entry||b.owner!=owner.entry||a.block!=b.block{t.Fatal("different actual direct launch geometry")}
 left:=&a.owner.Blocks[a.block].Instrs[a.index];right:=&b.owner.Blocks[b.block].Instrs[b.index]
 old:=*right;copied:=typedIRRecoverCopiedInstruction(old)
 copied.Symbol,copied.Instance=left.Symbol,left.Instance
 *right=copied
 refuse("alternate actual same-signature worker target",func(){*right=old})
 // Reuse the earlier source pointer sample at the later call. Both
 // pointers designate the same local root but the checked source
 // occurrence and its unique actual producer are no longer preserved.
 copied=typedIRRecoverCopiedInstruction(old)
 copied.Inputs[owner.localSpawnArgs[b]]=left.Inputs[owner.localSpawnArgs[a]]
 *right=copied
 refuse("alternate actual earlier pointer sample",func(){*right=old})
 // Exact canonical root Place and exact source formal Place both
 // checked independently; altered physical spans keep ordinary shape.
 roots,formals:=0,0
 for site,row:=range owner.sites{
  if row.kind=="address"&&roots==0{
   place:=&site.owner.Places[row.rootPlace.ID];prev:=place.Span
   place.Span=old.Span
   refuse("copied stale actual local root place",func(){place.Span=prev});roots++
  }
  if row.kind=="receiverLoad"&&formals==0{
   place:=&site.owner.Places[row.rootPlace.ID];prev:=place.Span
   place.Span=old.Span
   refuse("copied stale actual worker formal place",func(){place.Span=prev});formals++
  }
 }
 if roots!=1||formals!=1{t.Fatal("missing exact root/formal adverse census")}
 // A normal early worker return bypassing Done cannot be admitted.
 tested:=false
 for _,block:=range first.Blocks[1:]{
  if block.Term.Kind!=IRBranch{continue}
  oldTerm:=first.Blocks[block.ID].Term;term:=oldTerm
  term.Kind=IRReturn;term.Targets=nil;term.Inputs=nil;term.UseResultSlots=false
  first.Blocks[block.ID].Term=term
  refuse("copied early worker return skips Done",func(){first.Blocks[block.ID].Term=oldTerm})
  tested=true;break
 }
 if !tested{t.Fatal("missing actual worker branch")}
 // Exact actual Wait invocation, independently of its callable
 // construction (the two channel receives themselves could hide a
 // dropped Wait in a transcript-only test).
 var waitMethod,waitCall typedIRRecoverSite
 var waitValue IRValueID
 for site,row:=range owner.sites{
  if site.owner==owner.entry&&row.kind=="Wait"{
   if waitMethod.owner!=nil||len(row.op.Results)!=1{t.Fatal("different actual Wait method census")}
   waitMethod=site;waitValue=row.op.Results[0]
  }
 }
 for site,row:=range owner.sites{
  if site.owner==owner.entry&&row.kind=="call"&&row.op.Callee==waitValue{
   if waitCall.owner!=nil||len(row.op.Inputs)!=0||len(row.op.Results)!=0{t.Fatal("different actual Wait invocation census")}
   waitCall=site
  }
 }
 if waitMethod.owner!=owner.entry||waitCall.owner!=owner.entry||waitValue==0||
  waitMethod.block!=waitCall.block||waitMethod.index>=waitCall.index{t.Fatal("missing exact actual Wait invocation")}
 var receiveValues []IRValueID
 for _,block:=range owner.entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op!=IRChanRecv{continue}
  if block.ID!=waitCall.block||j<=waitCall.index||len(op.Inputs)!=1||len(op.Results)!=1{
   t.Fatal("different actual Wait/receive order")
  }
  receiveValues=append(receiveValues,op.Inputs[0])
 }}
 if len(receiveValues)!=2{t.Fatal("different actual two parent receives")}
 // Ordinary-valid removal of the direct Wait invocation while
 // leaving the callable formation present cannot borrow the receipt.
 waitBlock:=&owner.entry.Blocks[waitCall.block]
 originalRows:=waitBlock.Instrs
 missingRows:=append([]IRInstr(nil),originalRows[:waitCall.index]...)
 missingRows=append(missingRows,originalRows[waitCall.index+1:]...)
 waitBlock.Instrs=missingRows
 refuse("copied missing actual Wait invocation",func(){waitBlock.Instrs=originalRows})
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked local WaitGroup source emission",err)}
 marker:="crate::go_sync_startup::ordinary_sync_startup().start(32, 32)"
 count:=0
 for path,raw:=range p.Compiler.files{
  if strings.HasSuffix(path,".rs")&&path!="src/go_sync_startup.rs"{count+=strings.Count(string(raw),marker)}
 }
 if count!=1||string(p.Compiler.files["src/go_sync_startup.rs"])!=string(typedIRSyncStartupRust){
  t.Fatal("exact represented sync startup must emit one actual action and runtime module")
 }
 entry:=readableStraightFunctionText(t,p,owner.entry)
 t.Run("emitted-startup-primitive",func(t *testing.T){
  typedIRRepresentedSyncStartupPrimitive(t,p.Compiler.files["src/go_sync_startup.rs"])
 })
 const ready="crate::go_sync_startup::ordinary_sync_startup().require_ready()"
 if strings.Count(entry,ready)!=2{t.Fatal("actual parent Add and Wait must observe completed startup")}
 if strings.Count(entry,"std::thread::spawn(move ||")!=2||!strings.Contains(entry,"std::sync::Arc<")||
  strings.Count(entry,"checked WaitGroup receiver")!=2{t.Fatal("missing exact local carrier/launch/wait emitter markers")}
 emitter:=irRustEmitter{}
 invokeWait:="let _ = "+emitter.value(waitValue)+".call_or((), crate::go_callable::nil_call);"
 checkWaitEmission:=func(body string)bool{
  if strings.Count(body,invokeWait)!=1{return false}
  position:=strings.Index(body,invokeWait)
  for _,v:=range receiveValues{
   marker:="("+emitter.value(v)+").recv_with("
   at:=strings.Index(body,marker)
   if strings.Count(body,marker)!=1||at<=position{return false}
   position=at
  }
  return true
 }
 if !checkWaitEmission(entry)||checkWaitEmission(strings.Replace(entry,invokeWait,"",1)){
  t.Fatal("actual generated Wait invocation must occur before both receives; copied omission must fail")
 }
 for _,worker:=range []*IRFunction{first,second}{
  body:=readableStraightFunctionText(t,p,worker)
  if strings.Count(body,ready)!=1{t.Fatal("actual worker Done must observe completed startup")}
  if strings.Count(body,"checked WaitGroup receiver")!=1||strings.Count(body,"notify_all()")!=1{
   t.Fatal("missing exact local worker Done body")
  }
 }
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-local-waitgroup-workers",func(*testing.T)string{return typedIRLocalWaitGroupFreshSource},"","14 45\n")
 t.Run("readable-startup-parity",func(t *testing.T){
  want:="14 45\n"
  typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.test/checked-local-waitgroup-workers","",
   func(*testing.T)string{return typedIRLocalWaitGroupFreshSource},1,"",&want,true,nil,"",true)
 })
 // Distinct legal source forms outside this first owner profile.
 for _,row:=range []struct{name,source string}{
  {"copied group",strings.Replace(typedIRLocalWaitGroupFreshSource,"group.Add(2)","copy:=group; _ = copy; group.Add(2)",1)},
  {"retained pointer",strings.Replace(typedIRLocalWaitGroupFreshSource,"go first(&group,gate,out,3)","p:=&group; go first(p,gate,out,3)",1)},
  {"duplicate Done",strings.Replace(typedIRLocalWaitGroupFreshSource,"group.Done()","group.Done();group.Done()",1)},
  {"early return",strings.Replace(typedIRLocalWaitGroupFreshSource,"if k>0{n+=k}","if k>0{return}",1)},
  {"different batch count",strings.Replace(typedIRLocalWaitGroupFreshSource,"group.Add(2)","group.Add(3)",1)},
 }{t.Run(row.name,func(t *testing.T){
  fresh:=readableStraightActualSource(t,row.source)
  next,_,err:=typedIRErrorsJoinPrepareOrdinary(fresh)
  if err==nil&&next!=nil{err=emitTypedIR(fresh,next)}
  if err==nil{t.Fatal("unproved adjacent local WaitGroup source acquired authority")}
 })}
}

 // Exercise the exact actual emitted module (not an authored replacement)
 // as an independently bounded Rust unit test. The Go application parity
 // test still separately executes the generated ordinary program.
func typedIRRepresentedSyncStartupPrimitive(t *testing.T,asset []byte){
 t.Helper()
 if len(asset)==0||!bytes.Equal(asset,typedIRSyncStartupRust){t.Fatal("different exact emitted sync startup primitive")}
 required:=os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"
 if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
  if required{t.Fatal("required primitive Rust profile is Linux/amd64")}
  t.Skip("optional primitive Rust profile requires Linux/amd64")
 }
 need:=func(name string)string{
  t.Helper()
  path,err:=exec.LookPath(name)
  if err!=nil{
   if required{t.Fatalf("required pinned CI tool %s: %v",name,err)}
   t.Skipf("optional local tool %s unavailable: %v",name,err)
  }
  path,err=filepath.Abs(path);if err!=nil{t.Fatal(err)}
  return path
 }
 // The canonical local Rust toolchain is selected without downloading.
 // The pinned toolchain must already be present, as in the existing parity test.
 rustup:=need("rustup")
 t.Setenv("RUSTUP_AUTO_INSTALL","0")
 const toolchain="1.93.1-x86_64-unknown-linux-gnu"
 query:=func(args ...string)string{
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,rustup,args...)
  out,err:=cmd.CombinedOutput();if err!=nil{t.Fatal("actual Rust tool query",args,err,string(out))}
  return strings.TrimSpace(string(out))
 }
 installed:=false
 for _,line:=range strings.Split(query("toolchain","list"),"\n"){
  fields:=strings.Fields(line);if len(fields)>0&&fields[0]==toolchain{installed=true}
 }
 if !installed{
  if required{t.Fatal("required pinned Rust 1.93.1 Linux/amd64 toolchain is absent")}
  t.Skip("optional local pinned Rust 1.93.1 toolchain is absent")
 }
 rustc:=query("which","--toolchain",toolchain,"rustc")
 if !filepath.IsAbs(rustc){t.Fatal("different actual pinned Rust path")}
 rustc,err:=filepath.EvalSymlinks(rustc);if err!=nil{t.Fatal(err)}
 root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil||!filepath.IsAbs(root){t.Fatal("noncanonical primitive root",root,err)}
 tools:=filepath.Join(root,"tools");home:=filepath.Join(root,"build-home");tmp:=filepath.Join(root,"build-tmp")
 runhome:=filepath.Join(root,"run-home");runtmp:=filepath.Join(root,"run-tmp");runcwd:=filepath.Join(root,"run-cwd");empty:=filepath.Join(root,"empty-path")
 for _,dir:=range []string{tools,home,tmp,runhome,runtmp,runcwd,empty}{if err:=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
 for _,name:=range []string{"cc","gcc","ld","as","ar","ranlib","strip","objcopy"}{
  if err:=os.Symlink(need(name),filepath.Join(tools,name));err!=nil{t.Fatal(err)}
 }
 for _,dir:=range []string{tools,empty}{
  if _,err:=os.Lstat(filepath.Join(dir,"go"));!os.IsNotExist(err){t.Fatal("Go present in primitive path",dir,err)}
 }
 env:=[]string{"PATH="+tools,"HOME="+home,"TMPDIR="+tmp,"LC_ALL=C"}
 runtimeEnv:=[]string{"PATH="+empty,"HOME="+runhome,"TMPDIR="+runtmp,"LC_ALL=C"}
 run:=func(path,dir string,env []string,seconds time.Duration,args ...string)([]byte,[]byte){
  t.Helper()
  ctx,cancel:=context.WithTimeout(context.Background(),seconds*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,path,args...);cmd.Dir=dir;cmd.Env=env
  var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
  if err:=cmd.Run();err!=nil{t.Fatal("actual emitted sync startup primitive",path,args,err,out.String(),stderr.String())}
  return out.Bytes(),stderr.Bytes()
 }
 version,versionErr:=run(rustc,root,env,15,"-vV")
 if len(versionErr)!=0||!bytes.Contains(version,[]byte("release: 1.93.1\n"))||
  !bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){t.Fatal("different actual pinned primitive Rust profile")}
 source:=filepath.Join(root,"go_sync_startup.rs");binary:=filepath.Join(root,"primitive-tests");dep:=binary+".d"
 if err:=os.WriteFile(source,asset,0600);err!=nil{t.Fatal(err)}
 run(rustc,root,env,120,"--test","--edition=2021","--crate-name","go_sync_startup_primitive","-C","opt-level=0","--emit=link,dep-info="+dep,"-o",binary,source)
 for _,p:=range []string{binary,dep}{
  info,err:=os.Lstat(p);if err!=nil||!info.Mode().IsRegular(){t.Fatal("missing physical emitted primitive artifact",p,err)}
  physical,err:=filepath.EvalSymlinks(p);if err!=nil||physical!=p{t.Fatal("different physical primitive artifact",p,err)}
 }
 data,err:=os.ReadFile(dep);if err!=nil{t.Fatal(err)}
 deps,err:=typedIRBitsDepInfoSelectedPrerequisites(data,root,binary)
 if err!=nil||len(deps)!=1||deps[0]!=source{t.Fatal("different exact standalone emitted runtime prerequisite",deps,err)}
 // Reuse the existing test-only platform ELF/no-Go verifier. This
 // does not select or qualify an SDK source profile.
 typedIRSDKSourceSpecNoGoELF(t,need("readelf"),binary)
 out,stderr:=run(binary,runcwd,runtimeEnv,30,"--test-threads=1")
 if len(stderr)!=0||bytes.Count(out,[]byte("test tests::"))!=2||
  !bytes.Contains(out,[]byte("test tests::source_runtime_size_and_once_are_independent ... ok"))||
  !bytes.Contains(out,[]byte("test tests::exact_owner_callbacks_execute_and_duplicate_is_refused ... ok"))||
  !bytes.Contains(out,[]byte("test result: ok. 2 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out")){
  t.Fatal("different exact emitted primitive test census",string(out),string(stderr))
 }
 for _,dir:=range []string{runhome,runtmp,runcwd,empty}{
  entries,err:=os.ReadDir(dir);if err!=nil||len(entries)!=0{t.Fatal("different empty primitive run directory",dir,err)}
 }
 final,err:=os.ReadFile(source);if err!=nil||!bytes.Equal(final,asset){t.Fatal("changed exact emitted primitive source",err)}
 t.Log("actual exact emitted sync startup primitive: both independent runtime tests passed")
}
