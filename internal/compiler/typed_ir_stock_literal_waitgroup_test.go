package compiler

import (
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
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-literal-waitgroup-workers",func(*testing.T)string{return typedIRLiteralWaitGroupFreshSource},"","14 45\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/checked-literal-waitgroup-distinct",func(*testing.T)string{return typedIRLiteralWaitGroupOtherSource},"","31 1001\n")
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
