package compiler

import (
 "go/types"
 "go/constant"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

const typedIRStablePointerDirectSource=`package main
type State struct{ Value int; C chan int }
func worker(p *State){p.C<-p.Value+3}
func main(){
 p:=&State{Value:7,C:make(chan int,1)}
 go worker(p)
 println(<-p.C)
}
`
const typedIRStablePointerLiteralSource=`package main
type State struct{ Value int; C chan int }
func main(){
 p:=&State{Value:7,C:make(chan int,1)}
 go func(){p.C<-p.Value+3}()
 println(<-p.C)
}
`
const typedIRStablePointerDistinctSource=`package main
type State struct{ A int; B int; C chan int }
func main(){
 p:=&State{A:12,B:5,C:make(chan int,1)}
 before:=p.B
 go func(){p.C<-p.A-p.B}()
 println(before,<-p.C)
}
`

func TestTypedIRStablePointerLiteralSourceAndPhysical(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRStablePointerDistinctSource)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual stable pointer source/ordinary graph",err)}
 shared,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||shared==nil||!shared.pointerLiteral||shared.emptyInterface||len(shared.spawned)!=1{t.Fatal("different actual stable pointer carrier",err)}
 owner:=p.Function(p.Entry)
 var spawn *IRInstr
 var launchBlock IRBlockID
 var launchAt int
 for i:=range owner.Blocks[1:]{
  block:=&owner.Blocks[i+1]
  for j:=range block.Instrs{if block.Instrs[j].Op==IRGoClosure{
   if spawn!=nil{t.Fatal("different actual one-literal roster")}
   spawn=&block.Instrs[j];launchBlock=block.ID;launchAt=j
  }}
 }
 if spawn==nil||spawn.Index!=1||len(spawn.Places)!=1||len(spawn.Inputs)!=1{t.Fatal("missing exact stable pointer sample")}
 worker:=p.Function(spawn.Symbol)
 if !shared.ownsSpawnedLiteral(worker)||len(worker.Captures)!=1||len(owner.CapturedCells)!=1||worker.Captures[0]!=owner.CapturedCells[0]||
  verifyTypedIRGoClosureBinding(stock.bindings,owner,*spawn,true)!=nil{
  t.Fatal("different actual lexical captured pointer owner")
 }
 slot:=worker.Captures[0]
 pointer:=p.Symbols[slot].Type
 if !shared.values[pointer]||typedIRThreadValue(p.Types[pointer].Go,map[types.Type]bool{}){t.Fatal("pointer acquired generic Send instead of actual shared carrier")}
 refuse:=func(label string,restore func(),ordinaryValid bool){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  _,failure:=prepareTypedIRSharedPointers(p,q)
  restore()
  again,err:=prepareTypedIRSharedPointers(p,q)
  if ordinaryValid&&ordinary!=nil||failure==nil||verifyTypedIR(p)!=nil||err!=nil||again==nil||!again.ownsSpawnedLiteral(worker){
   t.Fatal(label,"actual copied stable-pointer authority not refused/restored",ordinary,failure,err)
  }
 }
 // Reuse an earlier same-root source Place and recertify the actual
 // sample load's Place descriptor (“ordinary-valid”), but not its
 // original literal-span occurrence. The new proof must refuse it.
 parentFrame:=typedIRSharedDynamicFrameFor(owner)
 sample:=parentFrame.defs[spawn.Inputs[0]]
 if sample.block!=launchBlock||sample.at>=launchAt||sample.op.Op!=IRLoad{t.Fatal("different exact root sample")}
 earlier:=IRPlaceID(0)
 for _,block:=range owner.Blocks[1:]{for at,op:=range block.Instrs{
  if op.Op!=IRLoad||len(op.Places)!=1||op.Places[0]==spawn.Places[0]||
   owner.Places[op.Places[0]].Symbol!=slot||!parentFrame.pointBefore(typedIRSharedDynamicPoint{block:block.ID,at:at},sample){continue}
  if earlier!=0{t.Fatal("different prior actual pointer operand roster")};earlier=op.Places[0]
 }}
 if earlier==0{t.Fatal("actual earlier pointer read unavailable")}
 load:=&owner.Blocks[sample.block].Instrs[sample.at]
 oldLoad:=*load;oldLaunch:=*spawn
 copyLoad:=typedIRRecoverCopiedInstruction(oldLoad);copyLoad.Places[0]=earlier;*load=copyLoad
 copyLaunch:=typedIRRecoverCopiedInstruction(oldLaunch);copyLaunch.Places[0]=earlier;*spawn=copyLaunch
 refuse("copied earlier same-root Place with matching capture producer",func(){*load=oldLoad;*spawn=oldLaunch},true)
 // Actual same-typed scalar field A versus B. Ordinary pointer carrier
 // could legally project either, but the original checked source lens
 // is exact and must not let them substitute for one another.
 var fieldA,fieldB *IRPlace
 for j:=range worker.Places[1:]{
  place:=&worker.Places[j+1]
  if place.Kind!=IRPlaceField||len(place.Field)!=1{continue}
  switch place.Field[0]{case 0:fieldA=place;case 1:fieldB=place}
 }
 if fieldA==nil||fieldB==nil||fieldA.Type!=fieldB.Type||fieldA.Parent==0||fieldB.Parent==0{t.Fatal("different actual same-typed field lenses")}
 oldField:=*fieldA;fieldA.Field=append([]int(nil),fieldB.Field...)
 refuse("copied different same-typed checked field",func(){*fieldA=oldField},true)
 derefA,derefB:=&worker.Places[fieldA.Parent],&worker.Places[fieldB.Parent]
 frame:=typedIRSharedDynamicFrameFor(worker)
 a,b:=frame.defs[derefA.Base],frame.defs[derefB.Base]
 if derefA.Kind!=IRPlaceDeref||derefB.Kind!=IRPlaceDeref||derefA.Base==derefB.Base||
  !frame.pointBefore(a,b){t.Fatal("different actual ordered stable pointer reads")}
 oldDeref:=*derefB;derefB.Base=derefA.Base
 refuse("copied earlier pointer sample for later dereference",func(){*derefB=oldDeref},true)
 // Exact ordinary-valid copied chronology from the measured old proof:
 // retain the declaration/span and initializer, but execute the
 // declaration after its same-block store. The root must not be reset.
 var declBlock,storeBlock IRBlockID
 declAt,storeAt:=-1,-1
 for _,bb:=range owner.Blocks[1:]{for j,op:=range bb.Instrs{
  if op.Op==IRDeclare&&op.Symbol==slot{
   if declAt!=-1{t.Fatal("duplicate actual captured-root declaration")}
   declBlock,declAt=bb.ID,j
  }
  if op.Op==IRStore&&len(op.Places)==1{
   place:=owner.Places[op.Places[0]]
   if place.Kind==IRPlaceSymbol&&place.Symbol==slot{
    if storeAt!=-1{t.Fatal("duplicate actual captured-root store")}
    storeBlock,storeAt=bb.ID,j
   }
  }
 }}
 if declBlock==0||declBlock!=storeBlock||declAt<0||storeAt<=declAt{t.Fatal("different actual declaration/store chronology")}
 declOwner:=&owner.Blocks[declBlock]
 originalRows:=declOwner.Instrs
 copiedRows:=append([]IRInstr(nil),originalRows...)
 copy(copiedRows[declAt:storeAt],originalRows[declAt+1:storeAt+1])
 copiedRows[storeAt]=originalRows[declAt]
 declOwner.Instrs=copiedRows
 refuse("copied declaration after its initializer store",func(){declOwner.Instrs=originalRows},true)
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual stable pointer literal emission",err)}
 body:=readableStraightFunctionText(t,p,owner)
 targetBody:=readableStraightFunctionText(t,p,worker)
 if strings.Count(body,"std::thread::spawn(move ||")!=1||!strings.Contains(body,"crate::go_shared_memory::SharedPtr")||
  !strings.Contains(body,"crate::go_shared_memory::SharedPlace::new(__rg_thread_arg_0)")||
  !strings.Contains(targetBody,"crate::go_shared_memory::SharedPtr")||strings.Count(targetBody,".deref_place()")!=3||
  strings.Contains(body,"crate::go_memory::Ptr")||strings.Contains(targetBody,"crate::go_memory::Ptr"){
  t.Fatal("different actual shared pointer identity/fresh worker cell emission")
 }
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/stable-pointer-direct",func(*testing.T)string{return typedIRStablePointerDirectSource},"","10\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/stable-pointer-literal",func(*testing.T)string{return typedIRStablePointerLiteralSource},"","10\n")
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/stable-pointer-distinct",func(*testing.T)string{return typedIRStablePointerDistinctSource},"","5 7\n")
}

func TestTypedIRStablePointerLiteralInitializerVariants(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,fields string}{
  {"scalar-parens","Value: (7),C:make(chan int,1)"},
  {"channel-and-cap-parens","Value:7,C:(make(chan int,(1)))"},
  {"typed-cap","Value:7,C:make(chan int,uint8(1))"},
 }{t.Run(row.name,func(t *testing.T){
  candidate:=strings.Replace(typedIRStablePointerLiteralSource,"Value:7,C:make(chan int,1)",row.fields,1)
  if candidate==typedIRStablePointerLiteralSource{t.Fatal("unchanged actual checked initializer variant")}
  if row.name=="typed-cap"{
   p:=readableStraightActualSource(t,candidate)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual typed capacity IR",err)}
   original,err:=prepareTypedIRSharedPointers(p,q)
   if err!=nil||original==nil||!original.pointerLiteral{t.Fatal("actual typed capacity shared proof",err)}
   owner:=p.Function(p.Entry)
   var makeOp *IRInstr
   for _,block:=range owner.Blocks[1:]{for j:=range block.Instrs{
    if block.Instrs[j].Op==IRMake{
     if makeOp!=nil{t.Fatal("different exact typed capacity make roster")}
     makeOp=&block.Instrs[j]
    }
   }}
   if makeOp==nil||len(makeOp.Inputs)!=1{t.Fatal("missing actual typed capacity sample")}
   capacity:=makeOp.Inputs[0]
   frame:=typedIRSharedDynamicFrameFor(owner)
   if frame==nil{t.Fatal("missing actual typed capacity frame")}
   def,ok:=frame.defs[capacity]
   if !ok||def.op.Op!=IRConst||def.op.Constant==nil||!types.Identical(p.Types[owner.Values[capacity].Type].Go,types.Typ[types.Uint8]){t.Fatal("different actual checked uint8 capacity producer")}
   actual:=&owner.Blocks[def.block].Instrs[def.at]
   old:=actual.Constant
   actual.Constant=constant.MakeInt64(2) // Same checked uint8 type and legal capacity; not the original sampled constant.
   ordinary:=verifyTypedIR(p)
   copied,failure:=prepareTypedIRSharedPointers(p,q)
   actual.Constant=old
   restored,restoreErr:=prepareTypedIRSharedPointers(p,q)
   if ordinary!=nil||copied!=nil||failure==nil||verifyTypedIR(p)!=nil||restoreErr!=nil||restored==nil||!restored.pointerLiteral{
    t.Fatal("copied typed capacity source constant not refused/restored",ordinary,failure,restoreErr)
   }
  }
  typedIRNumericProductionParityExactSourceFirst(t,"example.test/stable-pointer-initializer-variant",func(*testing.T)string{return candidate},"","10\n")
 })}
}

func TestTypedIRStablePointerLiteralAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,old,new string}{
  {"root rebind","println(<-p.C)","p=&State{Value:8,C:make(chan int,1)};println(<-p.C)"},
  {"root address","go func(){","slot:=&p;_=slot;go func(){"},
  {"pointer alias","go func(){","alias:=p;_=alias;go func(){"},
  {"nil initialization","p:=&State{Value:7,C:make(chan int,1)}","var p *State"},
  {"typed cap zero","make(chan int,1)","make(chan int,uint8(0))"},
  {"typed cap above bound","make(chan int,1)","make(chan int,uint8(65))"},
  {"uintptr cap remains held","make(chan int,1)","make(chan int,uintptr(1))"},
  {"worker pointee store","p.C<-p.Value+3","p.Value=4;p.C<-p.Value+3"},
  {"parent pointee store","println(<-p.C)","p.Value=8;println(<-p.C)"},
  {"second spawned owner","println(<-p.C)","go func(){p.C<-p.Value}();println(<-p.C)"},
  {"field address escape","p.C<-p.Value+3","x:=&p.Value;_=x;p.C<-p.Value+3"},
  {"channel alias","p.C<-p.Value+3","c:=p.C;c<-p.Value+3"},
  {"indirect method","type State struct{ Value int; C chan int }","type State struct{ Value int; C chan int };func(p *State) Read()int{return p.Value}"},
  {"recursive record","type State struct{ Value int; C chan int }","type State struct{ Value int; C chan int; Next *State }"},
  {"nested callable capture","go func(){p.C<-p.Value+3}()","go func(){func(){p.C<-p.Value+3}()}()"},
  {"explicit pointer argument","go func(){p.C<-p.Value+3}()","go func(q *State){p.C<-q.Value}(p)"},
 }{t.Run(row.name,func(t *testing.T){
  candidate:=strings.Replace(typedIRStablePointerLiteralSource,row.old,row.new,1)
  if row.name=="indirect method"{candidate=strings.Replace(candidate,"p.C<-p.Value+3","p.C<-p.Read()",1)}
  if candidate==typedIRStablePointerLiteralSource{t.Fatal("unchanged actual adverse source")}
  dir:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":"module example.test/stable_pointer_refusal\n\ngo 1.26.0\n","main.go":candidate}{
   if e:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);e!=nil{t.Fatal(e)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err==nil&&p!=nil{
   q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
   if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  }
  if err==nil{t.Fatal("unproved adjacent stable pointer capture acquired authority")}
 })}
}
