package compiler

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRLiteralDeferredDoneBranchSource=`package main
import "sync"
func main(){
 var group sync.WaitGroup
 out:=make(chan int,2)
 group.Add(2)
 go func(n int){
  if n>0{n+=1}
  defer group.Done()
  if n<0{out<- -n;return}
  out<-n+2
 }(-7)
 go func(n int){
  defer group.Done()
  if n==3{out<-n+3;return}
  out<-n
 }(3)
 group.Wait()
 a,b:=<-out,<-out
 println(a+b,a*b)
}
`
const typedIRLiteralDeferredDoneDistinctSource=`package main
import "sync"
func main(){
 var group sync.WaitGroup
 out:=make(chan int,3)
 group.Add(3)
 go func(){defer group.Done();out<-5}()
 go func(n int){defer group.Done();out<-n*2}(4)
 go func(){defer group.Done();out<-11}()
 group.Wait()
 a,b,c:=<-out,<-out,<-out
 println(a+b+c,a*b*c)
}
`

func TestTypedIRLiteralDeferredDoneSourceAndPhysical(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRLiteralDeferredDoneBranchSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual deferred literal worker source",err)}
 owner:=stock.waitGroup
 if owner==nil||!owner.local||!owner.literal||!owner.deferredLiteral||len(owner.workers)!=2||owner.revalidate(stock)!=nil{
  t.Fatal("different actual deferred WaitGroup transaction")
 }
 registrations:=map[*IRFunction]typedIRRecoverSite{}
 for site,row:=range owner.sites{
  if row.kind!="defer"{continue}
  if !owner.workers[site.owner]||registrations[site.owner].owner!=nil||row.op.Op!=IRDefer||row.use==nil||
   row.use.deferred==nil||row.use.deferred.Call!=row.use.source||row.op.Callee==0||!owner.ownsInstruction(site.owner,site.block,site.index,row.op){
   t.Fatal("different exact deferred source/registration geometry")
  }
  registrations[site.owner]=site
 }
 if len(registrations)!=2{t.Fatal("missing actual per-worker exact registration")}
 refuse:=func(label string,restore func(),ordinaryValid bool){
  t.Helper()
  ordinary:=verifyTypedIR(p);failure:=owner.revalidate(stock);restore()
  if (ordinaryValid&&ordinary!=nil)||failure==nil||verifyTypedIR(p)!=nil||owner.revalidate(stock)!=nil{
   t.Fatal(label,"actual copied deferred proof not refused/restored",ordinary,failure)
  }
 }
 var selected typedIRRecoverSite
 var branchBlock *IRBlock
 for f,site:=range registrations{
  frame:=typedIRSharedDynamicFrameFor(f)
  for i:=range f.Blocks[1:]{
   block:=&f.Blocks[i+1]
   if block.Term.Kind==IRBranch&&frame.pointBefore(typedIRSharedDynamicPoint{block:block.ID,at:len(block.Instrs)},typedIRSharedDynamicPoint{block:site.block,at:site.index}){
    if selected.owner!=nil{t.Fatal("different exact pre-registration branch census")}
    selected=site;branchBlock=block
   }
  }
 }
 if selected.owner==nil||branchBlock==nil{t.Fatal("missing actual pre-registration branch")}
 f:=selected.owner
 block:=&f.Blocks[selected.block]
 original:=block.Instrs[selected.index]
 normalized:=typedIRRecoverCopiedInstruction(original);normalized.Op=IRCall
 block.Instrs[selected.index]=normalized
 refuse("copied immediate call cannot impersonate deferred registration",func(){block.Instrs[selected.index]=original},true)
 // Even an exact normalized invocation is not a general stock receipt.
 emitter:=irRustEmitter{p:p,fn:f,interfaces:q,block:selected.block,instructionIndex:selected.index}
 if _,handled,err:=owner.instruction(emitter,normalized);!handled||err==nil{
  t.Fatal("ordinary stock dispatcher granted a synthetic normalized call",handled,err)
 }
 oldRows:=block.Instrs
 duplicate:=append([]IRInstr(nil),oldRows[:selected.index+1]...)
 duplicate=append(duplicate,typedIRRecoverCopiedInstruction(original))
 duplicate=append(duplicate,oldRows[selected.index+1:]...)
 block.Instrs=duplicate
 refuse("copied second registration of same callable",func(){block.Instrs=oldRows},true)
 // A copied normal return before the actual registration must not
 // retain the proof that every worker completes exactly once.
 oldTerm:=branchBlock.Term
 term:=oldTerm;term.Kind=IRReturn;term.Targets=nil;term.Inputs=nil;term.UseResultSlots=false
 branchBlock.Term=term
 refuse("copied normal return bypasses registration",func(){branchBlock.Term=oldTerm},true)
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual deferred literal worker emission",err)}
 for f,site:=range registrations{
  body:=readableStraightFunctionText(t,p,f)
  deferRow:=f.Blocks[site.block].Instrs[site.index]
  marker:="let _ = "+(irRustEmitter{}).value(deferRow.Callee)+".call_or((), crate::go_callable::nil_call);"
  queue:="go_deferred.push(Box::new(move || {"
  if strings.Count(body,"crate::typed_ir_goexit::with_defers(|go_deferred| {")!=1||
   strings.Count(body,queue)!=1||strings.Count(body,marker)!=1||
   !strings.Contains(body,queue+"\n"+marker)||strings.Count(body,"notify_all()")!=1||
   strings.Contains(body,"with_recover_defers")||strings.Contains(body,"with_owned_defers"){
   t.Fatal("different actual normal LIFO completion emission")
  }
 }
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/literal-deferred-done-branch",func(*testing.T)string{return typedIRLiteralDeferredDoneBranchSource},"","13 42\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/literal-deferred-done-distinct",func(*testing.T)string{return typedIRLiteralDeferredDoneDistinctSource},"","24 440\n")
}

func TestTypedIRLiteralDeferredDoneAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,old,new string}{
  {"mixed immediate and deferred","defer group.Done()","group.Done()"},
  {"return before registration","if n>0{n+=1}","if n<0{return}"},
  {"duplicate deferred completion","defer group.Done()","defer group.Done();defer group.Done()"},
  {"other defer","defer group.Done()","defer println(n);defer group.Done()"},
  {"missing deferred completion","defer group.Done()","println(n)"},
  {"other group/copy","group.Add(2)","copyGroup:=group;_=copyGroup;group.Add(2)"},
  {"worker explicit panic","if n>0{n+=1}","if n>0{panic(n)}"},
  {"unsupported worker arithmetic trap","if n>0{n+=1}","if n>0{n/=n}"},
  {"close captured channel","group.Wait()","close(out);group.Wait()"},
  {"unsupported other worker callable","if n>0{n+=1}","if n>0{println(n)}"},
 }{t.Run(row.name,func(t *testing.T){
  candidate:=strings.Replace(typedIRLiteralDeferredDoneBranchSource,row.old,row.new,1)
  if candidate==typedIRLiteralDeferredDoneBranchSource{t.Fatal("unchanged actual adverse deferred source")}
  dir:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":"module example.test/literal_deferred_done_refusal\n\ngo 1.26.0\n","main.go":candidate}{
   if e:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);e!=nil{t.Fatal(e)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err==nil&&p!=nil{
   q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
   if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  }
  if err==nil{t.Fatal("unproved adjacent literal deferred source acquired authority")}
 })}
}
