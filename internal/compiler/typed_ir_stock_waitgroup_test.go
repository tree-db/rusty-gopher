package compiler

import(
    "bytes"
    "context"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "time"
    "go/constant"
    "strings"
    "testing"
)

// An inactive ordinary stock transaction must not classify unrelated
// synthetic/archived package shells or a transitive-only sync package
// as a new WaitGroup source owner.
func TestTypedIRWaitGroupInactiveUnrelatedPackageShells(t *testing.T){
    for _,directStock:=range []map[string]bool{nil,{"sync":true}}{
        p:=&IRProgram{StockPaths:directStock,Packages:make([]IRPackage,2)}
        s:=&preparedTypedIRStock{program:p}
        owner,err:=prepareTypedIRWaitGroup(s)
        if err!=nil||owner!=nil{t.Fatal("inactive WaitGroup changed unrelated package-shell preparation",err)}
    }
}

// A real shared counter: each distinct worker sends its result before
// Done. Parent Wait must have observed completion of both tasks; a
// per-thread counter, copied receiver or premature Wait cannot establish
// the buffered result count. No deterministic worker ordering assumed.
const typedIRWaitGroupFreshSource=`package main
import "sync"
var group sync.WaitGroup
func left(out chan int,n int){out<-n;group.Done()}
func right(out chan int,n int){out<-n;group.Done()}
func main(){
 out:=make(chan int,2)
 group.Add(2)
 go left(out,3)
 go right(out,7)
 group.Wait()
 println(len(out))
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`
func TestTypedIRCheckedGlobalWaitGroupFreshParity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-global-waitgroup",func(*testing.T)string{return typedIRWaitGroupFreshSource},"","2\n10 21\n")
}
func TestTypedIRCheckedGlobalWaitGroupSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRWaitGroupFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked global WaitGroup source",err)}
    plan:=stock.waitGroup
    if plan==nil||len(plan.workers)!=2||len(plan.spawns)!=2||len(plan.sites)!=12||plan.revalidate(stock)!=nil{
        t.Fatal("different exact actual WaitGroup batch roster")
    }
    if _,err=typedIRImportOnlyKnownProviders(p,q);err==nil||!strings.Contains(err.Error(),"actual sync.WaitGroup provider is outside dependency capsule scope"){
        t.Fatal("active ordinary WaitGroup obtained a capsule owner",err)
    }
    // Transitive-only sync/atomic and the remaining checked incremental
    // closure must not borrow the direct source import provider's
    // absence. Copy only selected metadata, keeping the same source
    // checker and physical ordinary IR; revalidate and restore.
    profile:=stock.profile
    for _,target:=range []string{"sync/atomic","internal/sync","internal/synctest"}{
        old,ok:=profile.packages[target];if !ok{t.Fatal("missing actual selected dependency",target)}
        compiled:=profile.compiledGoFiles[target]
        copied:=old
        copied.GoFiles=append(append([]string(nil),old.GoFiles...),"extra_initializer.go")
        profile.packages[target]=copied
        profile.compiledGoFiles[target]=append(append([]string(nil),compiled...),"extra_initializer.go")
        refusal:=plan.revalidate(stock)
        profile.packages[target]=old;profile.compiledGoFiles[target]=compiled
        if refusal==nil||plan.revalidate(stock)!=nil{t.Fatal("copied extra selected transitive init not refused/restored",target,refusal)}
        copied=old;copied.Imports=append(append([]string(nil),old.Imports...),"unexpected.example/startup")
        profile.packages[target]=copied
        refusal=plan.revalidate(stock);profile.packages[target]=old
        if refusal==nil||plan.revalidate(stock)!=nil{t.Fatal("copied transitive import edge not refused/restored",target,refusal)}
    }
    var add,wait typedIRRecoverSite
    for site,row:=range plan.sites{
        switch row.kind{case "Add":add=site;case "Wait":wait=site}
    }
    if add.owner!=plan.entry||wait.owner!=plan.entry||add.block!=wait.block||add.index==0||wait.index==0{t.Fatal("missing actual parent Add and Wait")}
    rows:=plan.entry.Blocks[add.block].Instrs
    old:=rows[add.index+1]
    if old.Op!=IRConst||old.Constant==nil||old.Constant.Kind()!=constant.Int{t.Fatal("missing actual sampled Add count")}
    copyOp:=typedIRRecoverCopiedInstruction(old);copyOp.Constant=constant.MakeInt64(3);rows[add.index+1]=copyOp
    ordinary:=verifyTypedIR(p);refusal:=plan.revalidate(stock)
    rows[add.index+1]=old
    if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||plan.revalidate(stock)!=nil{
        t.Fatal("copied same-type independent Add count mutation not refused/restored",ordinary,refusal)
    }
    // Retarget only the actual physical receiver sample and place stamp
    // to the distinct Wait source occurrence with the same pointer type.
    // The ordinary verifier is still satisfied; exact source ownership
    // must refuse, rather than silently grant a different receiver site.
    address:=rows[add.index-1]
    other:=rows[wait.index-1]
    if address.Op!=IRAddress||other.Op!=IRAddress||address.Type!=other.Type||address.Span==other.Span||
        len(address.Places)!=1||len(other.Places)!=1||len(address.Results)!=1{
        t.Fatal("different actual same-type receiver samples")
    }
    place:=address.Places[0];value:=address.Results[0]
    priorPlace,priorValue:=plan.entry.Places[place],plan.entry.Values[value]
    copied:=typedIRRecoverCopiedInstruction(address);copied.Span=other.Span
    rows[add.index-1]=copied
    plan.entry.Places[place].Span=plan.entry.Places[other.Places[0]].Span
    plan.entry.Values[value].Span=other.Span
    ordinary=verifyTypedIR(p);refusal=plan.revalidate(stock)
    rows[add.index-1]=address;plan.entry.Places[place]=priorPlace;plan.entry.Values[value]=priorValue
    if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||plan.revalidate(stock)!=nil{
        t.Fatal("copied same-type receiver source retarget not refused/restored",ordinary,refusal)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual global WaitGroup source emission",err)}
    var static,addresses,waiters,done,spawns int
    for path,raw:=range p.Compiler.files{
        if !strings.HasSuffix(path,".rs"){continue}
        static+=bytes.Count(raw,[]byte("(std::sync::Mutex::new(0),std::sync::Condvar::new())"))
        addresses+=bytes.Count(raw,[]byte("checked WaitGroup receiver"))
        waiters+=bytes.Count(raw,[]byte("receiver.1.wait(count)"))
        done+=bytes.Count(raw,[]byte("receiver.1.notify_all()"))
        spawns+=bytes.Count(raw,[]byte("std::thread::spawn(move ||"))
    }
    if static!=1||addresses!=4||waiters!=1||done!=2||spawns!=2{t.Fatal("different exact checked WaitGroup Rust site roster",static,addresses,waiters,done,spawns)}
    t.Run("blocking",func(t *testing.T){typedIRWaitGroupBlockingBodies(t,p.Compiler.files)})
    for _,row:=range []struct{name,old,replacement string}{
        {"count","group.Add(2)","group.Add(3)"},
        {"double-done","out<-n;group.Done()","out<-n;group.Done();group.Done()"},
        {"escape","out<-n;group.Done()","out<-n;ptr:=&group;ptr.Done()"},
        {"copy","out<-n;group.Done()","out<-n;copy:=group;copy.Done()"},
        {"defer","out<-n;group.Done()","defer group.Done();out<-n"},
        {"early-wait","group.Add(2)","group.Add(2);group.Wait()"},
        {"entry-reentry","func left(out chan int,n int){","func left(out chan int,n int){main();"},
    }{
        t.Run(row.name,func(t *testing.T){
            actual:=strings.Replace(typedIRWaitGroupFreshSource,row.old,row.replacement,1)
            if actual==typedIRWaitGroupFreshSource{t.Fatal("missing checked adjacent source edit")}
            p:=readableStraightActualSource(t,actual)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent unsupported WaitGroup source borrowed the global batch proof")}
        })
    }
}

 // Exercise the exact emitted Wait and Done bodies, not a mock of
 // their state machine. The test-only Condvar wrapper records its
 // entry while the real mutex is held, then calls the real Condvar.
 // The fresh whole Go command parity above is a separate witness;
 // neither its scheduling nor a wall-clock delay proves blocking.
func typedIRWaitGroupBlockingBodies(t *testing.T,files map[string][]byte){
    t.Helper()
    const start="let mut count = receiver.0.lock().expect(\"WaitGroup lock\"); "
    const end=" }) }"
    var waitBody,doneBody string
    waitCount,doneCount:=0,0
    for path,raw:=range files{
        if !strings.HasSuffix(path,".rs"){continue}
        remaining:=string(raw)
        for{
            at:=strings.Index(remaining,start);if at<0{break}
            rest:=remaining[at:]
            stop:=strings.Index(rest,end);if stop<0{t.Fatal("missing exact emitted WaitGroup body terminator")}
            body:=rest[:stop]
            switch{
            case strings.Contains(body,"receiver.1.wait(count)"):
                waitCount++
                if waitBody!=""&&waitBody!=body{t.Fatal("different Wait bodies")};waitBody=body
            case strings.Contains(body,"receiver.1.notify_all()"):
                doneCount++
                if doneBody!=""&&doneBody!=body{t.Fatal("different Done bodies")};doneBody=body
            }
            remaining=rest[stop+len(end):]
        }
    }
    if waitCount!=1||doneCount!=2||waitBody==""||doneBody==""{t.Fatal("different actual emitted Wait/Done body census",waitCount,doneCount)}
    // The observed wait method calls the same std::sync::Condvar
    // with the same lock guard. Notification cannot be lost: the
    // final Done must acquire the same mutex.
    source:=`use std::sync::{Arc, Condvar, LockResult, Mutex, MutexGuard, mpsc};
struct ObservedCondvar { inner: Condvar, entered: mpsc::Sender<()> }
impl ObservedCondvar {
    fn wait<'a>(&self, guard: MutexGuard<'a, i64>) -> LockResult<MutexGuard<'a, i64>> {
        assert_eq!(*guard, 1);
        self.entered.send(()).unwrap();
        self.inner.wait(guard)
    }
    fn notify_all(&self) { self.inner.notify_all(); }
}
type Carrier = (Mutex<i64>, ObservedCondvar);
fn wait(receiver: &Carrier) { `+waitBody+` }
fn done(receiver: &Carrier) { `+doneBody+` }
fn main() {
    let (entered_tx, entered_rx) = mpsc::channel();
    let (complete_tx, complete_rx) = mpsc::channel();
    let receiver = Arc::new((Mutex::new(2), ObservedCondvar {
        inner: Condvar::new(), entered: entered_tx,
    }));
    done(&receiver);
    let waiter = Arc::clone(&receiver);
    let thread = std::thread::spawn(move || {
        wait(&waiter);
        complete_tx.send(()).unwrap();
    });
    entered_rx.recv().unwrap();
    assert_eq!(*receiver.0.lock().unwrap(), 1);
    assert!(matches!(complete_rx.try_recv(), Err(mpsc::TryRecvError::Empty)));
    done(&receiver);
    complete_rx.recv().unwrap();
    thread.join().unwrap();
    assert_eq!(*receiver.0.lock().unwrap(), 0);
    println!("wait entered with one outstanding; final Done released it");
}
`
    t.Setenv("RUSTUP_TOOLCHAIN","1.93.1")
    need:=func(name string)string{
        t.Helper()
        path,err:=exec.LookPath(name)
        if err!=nil{
            if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatalf("required pinned CI tool %s: %v",name,err)}
            t.Skipf("optional local tool %s unavailable: %v",name,err)
        }
        abs,err:=filepath.Abs(path);if err!=nil{t.Fatal(err)}
        return abs
    }
    rustup:=need("rustup")
    run:=func(label,cwd string,env []string,bin string,args ...string)([]byte,[]byte){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),60*time.Second);defer cancel()
        cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        if err:=cmd.Run();err!=nil||ctx.Err()!=nil{t.Fatal(label,err,ctx.Err(),stderr.String())}
        return stdout.Bytes(),stderr.Bytes()
    }
    work:=t.TempDir()
    // Same installed-toolchain prerequisite and explicit pinned lookup
    // as the sibling production parity harness. A different local
    // default is not a reason to fail or skip an installed pinned tool.
    installed,_:=run("list installed Rust toolchains",work,os.Environ(),rustup,"toolchain","list")
    pinned:=false
    for _,line:=range strings.Split(string(installed),"\n"){
        fields:=strings.Fields(line)
        if len(fields)!=0&&fields[0]=="1.93.1-x86_64-unknown-linux-gnu"{pinned=true}
    }
    if !pinned{
        if os.Getenv("CI")=="true"||os.Getenv("GITHUB_ACTIONS")=="true"{t.Fatal("required pinned Rust 1.93.1 Linux/amd64 toolchain is absent")}
        t.Skip("optional local pinned Rust 1.93.1 Linux/amd64 toolchain is absent")
    }
    selected,_:=run("resolve pinned Rust compiler",work,os.Environ(),rustup,"which","rustc")
    rustc,err:=filepath.EvalSymlinks(strings.TrimSpace(string(selected)))
    if err!=nil||!filepath.IsAbs(rustc){t.Fatal("missing selected Rust compiler",err)}
    tools,home,empty:=filepath.Join(work,"tools"),filepath.Join(work,"home"),filepath.Join(work,"empty")
    for _,dir:=range []string{tools,home,empty}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
    for _,name:=range []string{"cc","gcc","ld","as","ar"}{
        path,err:=filepath.EvalSymlinks(need(name));if err!=nil||!filepath.IsAbs(path){t.Fatal("missing selected linker tool",name,err)}
        if err=os.Symlink(path,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
    }
    env:=[]string{"PATH="+tools,"HOME="+home,"LC_ALL=C"}
    version,_:=run("selected Rust version",work,env,rustc,"-vV")
    if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){t.Fatal("different ordinary Rust compiler")}
    src:=filepath.Join(work,"observed_wait.rs")
    if err=os.WriteFile(src,[]byte(source),0600);err!=nil{t.Fatal(err)}
    for _,opt:=range []string{"0","3"}{
        binary:=filepath.Join(work,fmt.Sprintf("observed-wait-%s",opt))
        run("fresh exact emitted Wait/Done body build",work,env,rustc,"--edition=2021","--crate-type","bin","-C","opt-level="+opt,src,"-o",binary)
        stdout,stderr:=run("observed outstanding Done / final release",empty,[]string{"PATH=","HOME="+empty,"LC_ALL=C"},binary)
        if string(stdout)!="wait entered with one outstanding; final Done released it\n"||len(stderr)!=0{t.Fatalf("different synchronized actual-body observation %q %q",stdout,stderr)}
    }
}

 // The lifetime proof is independent of the atomic source profile:
 // actual receiverless helper launches and a worker loop retain the
 // original shared group, with each completing path crossing Done.
func TestTypedIRGlobalWaitGroupHelperLifetimeSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const source=`package main
import "sync"
var group sync.WaitGroup
func worker(out chan int,n int){for n<3{n++};out<-n;group.Done()}
func dispatch(out chan int,n int){if n<0{n++};go worker(out,n)}
func main(){out:=make(chan int,1);group.Add(1);dispatch(out,1);group.Wait();println(<-out)}
`
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual helper lifecycle source",err)}
    plan:=stock.waitGroup
    if plan==nil||len(plan.workers)!=1||len(plan.spawns)!=1||plan.revalidate(stock)!=nil{t.Fatal("different actual WaitGroup helper lifetime")}
    tested:=0
    checkFrame:=func(f *IRFunction){
        for _,block:=range f.Blocks[1:]{
            if block.Term.Kind!=IRBranch{continue}
            prior:=f.Blocks[block.ID].Term
            copied:=prior;copied.Kind=IRReturn;copied.Targets=nil;copied.Inputs=nil;copied.UseResultSlots=false
            f.Blocks[block.ID].Term=copied
            ordinary:=verifyTypedIR(p);refusal:=plan.revalidate(stock);f.Blocks[block.ID].Term=prior
            if ordinary!=nil||refusal==nil||verifyTypedIR(p)!=nil||plan.revalidate(stock)!=nil{
                t.Fatal("copied ordinary-valid early completion bypass not refused/restored",ordinary,refusal)
            }
            tested++;return
        }
        t.Fatal("actual CFG lacks branch for completion bypass")
    }
    for worker:=range plan.workers{checkFrame(worker)}
    for site:=range plan.spawns{if site.owner==plan.entry{t.Fatal("helper launch absent")};checkFrame(site.owner)}
    if tested!=2{t.Fatal("different copied helper/Done lifetime census",tested)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked helper lifecycle source emission",err)}
}
