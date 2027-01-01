package compiler

import (
 "context"
 "os/exec"
 "time"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "testing"
)

const typedIRLiteralWaitGroupFreshSource=`package main
import "sync"
func main(){
 var group sync.WaitGroup
 gate:=make(chan int,2)
 out:=make(chan int,2)
 group.Add(2)
 go func(n int){
  k:=<-gate
  if k>0{n+=k}
  out<-n
  group.Done()
 }(3)
 go func(n int){
  k:=<-gate
  if k>0{n+=k}
  out<-n
  group.Done()
 }(7)
 gate<-2
 gate<-2
 group.Wait()
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`

const typedIRLiteralWaitGroupOtherSource=`package main
import "sync"
func main(){
 var group sync.WaitGroup
 out:=make(chan int,3)
 v:=7
 group.Add(3)
 go func(){out<-v;group.Done()}()
 go func(){out<-11;group.Done()}()
 go func(){out<-13;group.Done()}()
 group.Wait()
 a,b,c:=<-out,<-out,<-out
 println(a+b+c,a*b*c)
}
`

func TestTypedIRLiteralWaitGroupCheckedCaptureAndWorkers(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRLiteralWaitGroupFreshSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked literal WaitGroup source",err)}
 owner:=stock.waitGroup
 if owner==nil||!owner.local||!owner.literal||len(owner.workers)!=2||len(owner.localFormals)!=0||len(owner.spawns)!=2||
  len(owner.localSpawnArgs)!=2||len(owner.localInit)!=3||owner.revalidate(stock)!=nil{t.Fatal("different exact literal WaitGroup owner census")}
 if !typedIRLiteralWaitGroupFrame(owner.entry,true,owner.root){t.Fatal("missing exact caller capture cell")}
 for w:=range owner.workers{
  if !typedIRLiteralWaitGroupFrame(w,false,owner.root){t.Fatal("different exact worker root slot")}
 }
 refuse:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p);refusal:=owner.revalidate(stock);restore()
  if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||owner.revalidate(stock)!=nil{
   t.Fatal(label,"ordinary-valid copied literal ownership not refused/restored",ordinary,refusal)
  }
 }
 var launches []typedIRRecoverSite
 for site:=range owner.spawns{launches=append(launches,site)}
 sort.Slice(launches,func(i,j int)bool{return launches[i].index<launches[j].index})
 a,b:=launches[0],launches[1]
 if a.owner!=owner.entry||b.owner!=owner.entry||a.block!=b.block{t.Fatal("different actual literal launch geometry")}
 left:=&a.owner.Blocks[a.block].Instrs[a.index];right:=&b.owner.Blocks[b.block].Instrs[b.index]
 x,y:=owner.localSpawnArgs[a],owner.localSpawnArgs[b]
 if left.Op!=IRGoClosure||right.Op!=IRGoClosure||x>=left.Index||y>=right.Index||left.Places[x]==right.Places[y]||left.Inputs[x]==right.Inputs[y]{
  t.Fatal("different exact capture sample occurrence")
 }
 old:=*right
 copied:=typedIRRecoverCopiedInstruction(old)
 copied.Inputs[y]=left.Inputs[x];*right=copied
 // The existing ordinary capture-sampling verifier itself must reject
 // an earlier SSA; it is not an independent stock-only discriminator.
 ordinary:=verifyTypedIR(p);stockRefusal:=owner.revalidate(stock);*right=old
 if ordinary==nil||stockRefusal==nil||verifyTypedIR(p)!=nil||owner.revalidate(stock)!=nil{
  t.Fatal("copied earlier same-root capture SSA not refused/restored",ordinary,stockRefusal)
 }
 var leftLoad,rightLoad *IRInstr
 for _,site:=range []typedIRRecoverSite{a,b}{
  wanted:=left.Inputs[x];if site==b{wanted=right.Inputs[y]}
  for j:=range site.owner.Blocks[site.block].Instrs{
   op:=&site.owner.Blocks[site.block].Instrs[j]
   if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=wanted{continue}
   if site==a{leftLoad=op}else{rightLoad=op}
  }
 }
 if leftLoad==nil||rightLoad==nil||leftLoad==rightLoad{t.Fatal("missing actual ordered capture producer")}
 // Preserve ordinary Place/producer consistency but resample the
 // later occurrence from the earlier same-root Place. This is valid
 // ordinary IR and must independently fail stock source custody.
 oldLoad:=*rightLoad
 copiedLoad:=typedIRRecoverCopiedInstruction(oldLoad)
 copiedLoad.Places[0]=left.Places[x];*rightLoad=copiedLoad
 copied=typedIRRecoverCopiedInstruction(old);copied.Places[y]=left.Places[x];*right=copied
 refuse("copied earlier same-root capture Place with matched producer",func(){*rightLoad=oldLoad;*right=old})
 // Keep ordered producer/value/Place identity and alter only source
 // producer span. The ordinary descriptor is unchanged.
 oldValueSpan:=owner.entry.Values[old.Inputs[y]].Span
 rightLoad.Span=leftLoad.Span;owner.entry.Values[old.Inputs[y]].Span=leftLoad.Span
 refuse("copied earlier capture producer span",func(){*rightLoad=oldLoad;owner.entry.Values[old.Inputs[y]].Span=oldValueSpan})
 rc:=0;wc:=0
 for site,row:=range owner.sites{
  if row.kind=="capture"&&rc==0{
   pl:=&site.owner.Places[row.rootPlace.ID];oldSpan:=pl.Span;pl.Span=right.Span
   refuse("copied actual capture source span",func(){pl.Span=oldSpan});rc++
  }
  if row.kind=="address"&&owner.workers[site.owner]&&wc==0{
   pl:=&site.owner.Places[row.rootPlace.ID];oldSpan:=pl.Span;pl.Span=right.Span
   refuse("copied actual worker receiver span",func(){pl.Span=oldSpan});wc++
  }
 }
 if rc!=1||wc!=1{t.Fatal("missing exact capture/worker adverse sites")}
 // A copied ordinary-valid early normal return bypasses completion.
 worker:=p.Function(left.Symbol)
 tested:=false
 for _,block:=range worker.Blocks[1:]{
  if block.Term.Kind!=IRBranch{continue}
  original:=worker.Blocks[block.ID].Term;term:=original
  term.Kind=IRReturn;term.Targets=nil;term.Inputs=nil;term.UseResultSlots=false
  worker.Blocks[block.ID].Term=term
  refuse("copied early worker return skips Done",func(){worker.Blocks[block.ID].Term=original});tested=true;break
 }
 if !tested{t.Fatal("missing actual worker control-flow branch")}
 var waitValue IRValueID
 var waitSite typedIRRecoverSite
 for site,row:=range owner.sites{if site.owner==owner.entry&&row.kind=="Wait"{
  if waitValue!=0||len(row.op.Results)!=1{t.Fatal("different Wait method census")}
  waitValue=row.op.Results[0]
 }}
 for site,row:=range owner.sites{if site.owner==owner.entry&&row.kind=="call"&&row.op.Callee==waitValue{
  if waitSite.owner!=nil{t.Fatal("different Wait call census")};waitSite=site
 }}
 if waitValue==0||waitSite.owner!=owner.entry{t.Fatal("missing exact Wait invocation")}
 waitBlock:=&owner.entry.Blocks[waitSite.block];oldRows:=waitBlock.Instrs
 newRows:=append([]IRInstr(nil),oldRows[:waitSite.index]...);newRows=append(newRows,oldRows[waitSite.index+1:]...);waitBlock.Instrs=newRows
 refuse("copied missing actual Wait invocation",func(){waitBlock.Instrs=oldRows})
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked literal WaitGroup emission",err)}
 entry:=readableStraightFunctionText(t,p,owner.entry)
 if strings.Count(entry,"std::thread::spawn(move ||")!=2||!strings.Contains(entry,"std::sync::Arc<")||
  strings.Count(entry,"checked WaitGroup receiver")!=2{t.Fatal("missing exact local Arc launch and Wait emitter markers")}
 emitter:=irRustEmitter{}
 waitMarker:="let _ = "+emitter.value(waitValue)+".call_or((), crate::go_callable::nil_call);"
 if strings.Count(entry,waitMarker)!=1{t.Fatal("missing exact generated Wait call")}
 receives:=0
 for _,block:=range owner.entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op!=IRChanRecv{continue}
  receives++
  if len(op.Inputs)!=1||strings.Index(entry,"("+emitter.value(op.Inputs[0])+").recv_with(")<=strings.Index(entry,waitMarker){
   t.Fatal("actual parent receive before or without Wait")
  }
 }}
 if receives!=2{t.Fatal("different actual parent receive census")}
 for w:=range owner.workers{
  body:=readableStraightFunctionText(t,p,w)
  if strings.Count(body,"checked WaitGroup receiver")!=1||strings.Count(body,"notify_all()")!=1{
   t.Fatal("different exact captured Arc worker Done")
  }
 }
 t.Run("actual blocking Wait callable",func(t *testing.T){typedIRLiteralWaitGroupBlockingRuntime(t,p,owner,entry,waitValue,worker)})
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-literal-waitgroup-workers",func(*testing.T)string{return typedIRLiteralWaitGroupFreshSource},"","14 45\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-literal-waitgroup-distinct",func(*testing.T)string{return typedIRLiteralWaitGroupOtherSource},"","31 1001\n")
}

// Sample the actual emitted callable, not a reimplementation of its body.
func typedIRLiteralWaitGroupCallable(t *testing.T,body string,op IRInstr)(string,string){
 t.Helper()
 if len(op.Results)!=1||len(op.Inputs)!=1{t.Fatal("different exact WaitGroup callable geometry")}
 e:=irRustEmitter{}
 prefix:=e.value(op.Results[0])+" = "
 expr:=""
 for _,line:=range strings.Split(body,"\n"){
  line=strings.TrimSpace(line)
  if !strings.HasPrefix(line,prefix){continue}
  if expr!=""||!strings.HasSuffix(line,";"){t.Fatal("different exact emitted WaitGroup assignment")}
  expr=strings.TrimSuffix(strings.TrimPrefix(line,prefix),";")
 }
 receiver:=e.value(op.Inputs[0])
 if expr==""||!strings.HasPrefix(expr,"{ let receiver = "+receiver+".expect(\"checked WaitGroup receiver\"); crate::go_callable::Func::<(),()>::new("){
  t.Fatal("different actual emitted WaitGroup receiver/callable")
 }
 return receiver,expr
}

// The two ordinary parity programs intentionally keep the outputs race
// independent. In isolation exercise the actual emitted Wait and Done on
// the same Arc, with a test-only observation immediately before the real
// Condvar wait. The final Done is withheld through a deliberate wakeup
// while the count is still positive. No scheduler delay establishes order.
func typedIRLiteralWaitGroupBlockingRuntime(t *testing.T,p *IRProgram,owner *typedIRWaitGroupProvider,entry string,waitValue IRValueID,worker *IRFunction){
 t.Helper()
 var wait,done IRInstr
 waitCount,doneCount:=0,0
 for site,row:=range owner.sites{
  if row.kind=="Wait"&&site.owner==owner.entry&&len(row.op.Results)==1&&row.op.Results[0]==waitValue{
   wait=row.op;waitCount++
  }
  if row.kind=="Done"&&site.owner==worker{
   done=row.op;doneCount++
  }
 }
 if waitCount!=1||doneCount!=1{t.Fatal("different exact blocking callable sites")}
 waitInput,waitExpr:=typedIRLiteralWaitGroupCallable(t,entry,wait)
 doneInput,doneExpr:=typedIRLiteralWaitGroupCallable(t,readableStraightFunctionText(t,p,worker),done)
 // The copied callables retain the real ordinary startup readiness check.
 // Use the exact actual emitted owner asset and its sole emitted action,
 // not a replacement function or a test-only ready-state bypass.
 const ready="crate::go_sync_startup::ordinary_sync_startup().require_ready()"
 const startupLine="crate::go_sync_startup::ordinary_sync_startup().start(32, 32).expect(\"invalid checked sync startup\");"
 if strings.Count(waitExpr,ready)!=1||strings.Count(doneExpr,ready)!=1{t.Fatal("different actual emitted WaitGroup startup readiness")}
 startup:=p.Compiler.files["src/go_sync_startup.rs"]
 if len(startup)==0||string(startup)!=string(typedIRSyncStartupRust){t.Fatal("different actual emitted sync startup runtime")}
 actualStartup:="";startupCount:=0
 for path,raw:=range p.Compiler.files{
  if !strings.HasSuffix(path,".rs")||path=="src/go_sync_startup.rs"{continue}
  for _,line:=range strings.Split(string(raw),"\n"){
   if strings.TrimSpace(line)==startupLine{actualStartup=strings.TrimSpace(line);startupCount++}
  }
 }
 if startupCount!=1||actualStartup!=startupLine{t.Fatal("missing sole actual emitted sync startup action")}
 const loop="while *count != 0 { count = receiver.1.wait(count).expect(\"WaitGroup wait\"); }"
 const call="count = receiver.1.wait(count).expect(\"WaitGroup wait\");"
 const hook="hook.send(Event::Entered(*count)).unwrap(); "
 if strings.Count(waitExpr,loop)!=1||strings.Count(waitExpr,call)!=1||strings.Contains(waitExpr,hook){
  t.Fatal("different exact emitted positive-count Condvar path")
 }
 observed:=strings.Replace(waitExpr,call,hook+call,1)
 if strings.Replace(observed,hook,"",1)!=waitExpr{t.Fatal("different exact observation-only inverse")}
 // An independently copied missing Wait body must be caught by the same
 // runtime observation, not just by an exact-source marker assertion.
 copied:=strings.Replace(waitExpr,loop,"",1)
 if copied==waitExpr||strings.Contains(copied,call)||strings.Count(copied,ready)!=1||strings.Count(observed,ready)!=1{t.Fatal("missing independent no-op Wait control or changed emitted startup readiness")}
 driver:=strings.NewReplacer(
  "@WAIT_INPUT@",waitInput,"@WAIT@",observed,"@COPIED@",copied,
  "@DONE_INPUT@",doneInput,"@DONE@",doneExpr,"@STARTUP@",actualStartup,
 ).Replace(`#![allow(dead_code,unused_variables,unused_mut)]
mod go_callable;
mod go_sync_startup;
use std::sync::{Arc,Mutex,Condvar,mpsc};
use std::time::Duration;

#[derive(Debug,PartialEq,Eq)]
enum Event { Entered(i64), Returned(i64) }

fn observe(copied: bool) -> bool {
    let group = Arc::new((Mutex::new(1_i64),Condvar::new()));
    let worker_group = group.clone();
    let (tx,rx) = mpsc::channel();
    let worker = std::thread::spawn(move || {
        let hook = tx.clone();
        let @WAIT_INPUT@ = Some(worker_group.clone());
        let wait = if copied { @COPIED@ } else { @WAIT@ };
        wait.call_or((),go_callable::nil_call);
        let count = *worker_group.0.lock().unwrap();
        tx.send(Event::Returned(count)).unwrap();
    });
    let next = || rx.recv_timeout(Duration::from_secs(10)).expect("blocking Wait observation watchdog");
    match next() {
        Event::Returned(1) => {
            worker.join().unwrap();
            assert_eq!(*group.0.lock().unwrap(),1);
            return false;
        }
        Event::Entered(1) => {}
        other => panic!("different initial Wait observation: {:?}",other),
    }
    {
        // Acquiring this mutex after Entered requires the original Wait
        // call to release its guard. Do not decrement the count yet.
        let count = group.0.lock().unwrap();
        assert_eq!(*count,1);
        for event in rx.try_iter() { assert_eq!(event,Event::Entered(1)); }
        group.1.notify_all();
    }
    // A wakeup alone must not return while count remains positive.
    assert_eq!(next(),Event::Entered(1));
    {
        let count = group.0.lock().unwrap();
        assert_eq!(*count,1);
        for event in rx.try_iter() { assert_eq!(event,Event::Entered(1)); }
    }
    let @DONE_INPUT@ = Some(group.clone());
    let done = @DONE@;
    done.call_or((),go_callable::nil_call);
    loop {
        match next() {
            Event::Entered(1) => {}, // permitted spurious wakeups before Done
            Event::Returned(0) => break,
            other => panic!("different final Wait observation: {:?}",other),
        }
    }
    worker.join().unwrap();
    assert_eq!(*group.0.lock().unwrap(),0);
    true
}
fn main() {
    @STARTUP@
    assert!(observe(false),"actual Wait returned before final Done");
    assert!(!observe(true),"copied no-op Wait passed the same observation");
    println!("wait blocked, wakeup rechecked, final done, no-op refused");
}
`)
 if strings.Contains(driver,"@")||strings.Count(driver,actualStartup)!=1||strings.Count(driver,ready)!=3{t.Fatal("unresolved blocking runtime markers or changed startup execution")}
 callable:=p.Compiler.files["src/go_callable.rs"]
 if len(callable)==0||string(callable)!=string(typedIRCallableRuntime()){t.Fatal("different actual emitted callable runtime")}
 work:=t.TempDir()
 rt:=typedIRPrepareNeutralFragmentRuntime(t,work,"blocking-wait")
 if rt==nil{
  if os.Getenv("CI")=="true"{t.Fatal("missing exact Rust runtime qualification")}
  t.Skip("exact Rust runtime qualification unavailable outside CI")
 }
 probe:=filepath.Join(rt.root,"probe")
 if err:=os.Mkdir(probe,0700);err!=nil{t.Fatal(err)}
 files:=map[string][]byte{"main.rs":[]byte(driver),"go_callable.rs":callable,"go_sync_startup.rs":startup}
 typedIRNeutralFragmentWrite(t,probe,files)
 for _,profile:=range []struct{name,opt string}{{"debug","0"},{"release","3"}}{
  binary:=filepath.Join(probe,profile.name)
  out,stderr,err:=typedIRNeutralFragmentTool(t,probe,rt.rustEnv,rt.rustc,"--edition=2021","-C","opt-level="+profile.opt,"-C","linker="+rt.cc,"-o",binary,filepath.Join(probe,"main.rs"))
  if err!=nil{t.Fatalf("actual emitted %s Wait blocking probe build: %v\n%s\n%s",profile.name,err,out,stderr)}
  pin:=typedIRNeutralFragmentBinary(t,binary)
  ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
  cmd:=exec.CommandContext(ctx,binary);cmd.Dir=probe;cmd.Env=[]string{"PATH=","HOME="+probe,"LC_ALL=C"}
  raw,err:=cmd.CombinedOutput();timedOut:=ctx.Err()!=nil;cancel()
  if err!=nil||timedOut||string(raw)!="wait blocked, wakeup rechecked, final done, no-op refused\n"{
   t.Fatalf("actual emitted %s Wait blocking observation: %v (watchdog %t)\n%s",profile.name,err,timedOut,raw)
  }
  typedIRNeutralFragmentCustody(t,probe,files)
  if typedIRNeutralFragmentBinary(t,binary)!=pin{t.Fatal("different actual blocking runtime executable")}
  t.Logf("actual emitted %s Wait blocked until final Done; no-op control refused",profile.name)
 }
}

func TestTypedIRLiteralWaitGroupAdjacentSourceRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 src:=typedIRLiteralWaitGroupFreshSource
 for _,row:=range []struct{name,old,new string}{
  {"ordinary group copy","group.Add(2)","c:=group; _=c; group.Add(2)"},
  {"escaped root address","group.Add(2)","p:=&group; _=p; group.Add(2)"},
  {"group reassignment","group.Add(2)","group=sync.WaitGroup{}; group.Add(2)"},
  {"second group","group.Add(2)","var other sync.WaitGroup; _=&other; group.Add(2)"},
  {"duplicate Done","group.Done()","group.Done(); group.Done()"},
  {"missing Done","group.Done()","println(n)"},
  {"worker early return","if k>0{n+=k}","if k>0{return}"},
  {"wrong Add batch","group.Add(2)","group.Add(3)"},
  {"deferred completion separate","group.Done()","defer group.Done()"},
  {"unknown mutable capture","group.Add(2)","p:=new(int); group.Add(2)"},
 }{t.Run(row.name,func(t *testing.T){
  candidate:=strings.Replace(src,row.old,row.new,1)
  if row.name=="unknown mutable capture"{candidate=strings.Replace(candidate,"k:=<-gate","*p=1; k:=<-gate",1)}
  if candidate==src{t.Fatal("unchanged actual adverse source")}
  dir:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":"module example.test/literal_waitgroup_refusal\n\ngo 1.26.0\n","main.go":candidate}{
   if e:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);e!=nil{t.Fatal(e)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err==nil&&p!=nil{
   q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
   if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  }
  if err==nil{t.Fatal("unproved adjacent literal WaitGroup source acquired authority")}
 })}
}
