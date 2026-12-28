package compiler

import(
    "bytes"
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
