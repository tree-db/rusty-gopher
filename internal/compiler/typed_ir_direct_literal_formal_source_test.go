package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Actual first direct no-environment literal operand, distinct from
// the independently supported retained local root/copy route. The
// fresh planned whole command is source-checked, not executed here.
func TestTypedIRDirectLiteralFormalParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-direct-capturefree-literal-formal-parity","main.go"))
 if e!=nil||len(raw)!=421||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="af4247c658bf77963568f49d2bed441b9f930a03"{
  t.Fatal("different planned direct literal operand source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual ordinary caller source frame missing")}
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,s:=range f.Locals{if ob,ok:=p.Symbols[s].Object.(*types.Var);ok&&ob.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=s
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 number:=func(i IRInstr,want int64)bool{
  if i.Op!=IRConst||i.Constant==nil{return false}
  n,ok:=constant.Int64Val(i.Constant);return ok&&n==want
 }
 var ctor,direct IRInstr
 var formation,invoke typedIRStaticCallablePosition
 var helper,worker *IRFunction
 ctors,calls,workers:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMakeClosure{ctors++;ctor=i;formation=at}
  if i.Op==IRCall&&i.Callee==0&&i.Symbol!=0{
   target,ok:=typedIRRegionDirectTarget(b,entry,i)
   if ok&&target!=nil&&target.Decl!=nil&&target.Decl.Name.Name=="apply"{calls++;helper=target;direct=i;invoke=at}
  }
  if i.Op==IRGo{
   workers++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual disjoint worker launch differs")}
   ch,ok:=ix.producer(i.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual distinct worker channel differs")}
  }
 }}
 if ctors!=1||calls!=1||workers!=1||helper==nil||worker==nil||helper==worker||
    len(ctor.Results)!=1||len(ctor.Inputs)+len(ctor.Places)!=0||
    len(direct.Results)!=2||len(direct.Inputs)!=4||formation.block!=invoke.block||
    !frame.once(formation.block)||!frame.dominates(formation,invoke){
  t.Fatal("actual unique no-environment literal/direct helper/worker roster differs")
 }
 v:=ctor.Results[0]
 if direct.Inputs[0]!=v||ix.positions[v]!=formation||ix.definitions[v]!=1||
    len(frame.inputUses[v])!=1||frame.inputUses[v][0]!=invoke||frame.nonInput[v]||
    ix.base.uses[v].calls!=0||!ix.base.uses[v].forbidden{
  t.Fatal("actual original literal is not the sole direct first operand")
 }
 if root,ok:=frame.initializeSlot(ctor,formation);ok||root!=nil{t.Fatal("actual direct literal operand was mistaken for a short-local store")}
 expr,source,_,ok:=ix.base.sourceLookup(direct.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source{t.Fatal("actual direct private helper checked source missing")}
 ce:=expr.(*ast.CallExpr)
 helperID,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
 literal,yes:=ast.Unparen(ce.Args[0]).(*ast.FuncLit)
 if !ok||!yes||source.Info.Uses[helperID]!=source.Info.Defs[helper.Decl.Name]||
    len(ce.Args)!=4||ctor.Span!=p.SpanNode(literal){
  t.Fatal("actual source literal is not real checked direct helper operand")
 }
 literalType,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[literal].Type)
 if err!=nil||literalType==nil{t.Fatal("actual checked original literal type missing",err)}
 target,sig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,ctor,formation,literal,literalType)
 closure:=b.Graph.Closure(ctor.Closure)
 if !ok||target==nil||sig==nil||closure==nil||closure.Literal!=literal||target.Body!=literal.Body||
    target.Closure!=ctor.Closure||target.Receiver!=0||len(target.Captures)+len(target.CapturedCells)+len(closure.Captures)!=0||
    sig.Params().Len()!=2||sig.Results().Len()!=1{
  t.Fatal("actual independent no-environment constructor/Graph target and declared data signature differ")
 }
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil{t.Fatal("actual independent helper source frame missing")}
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b,frame:func(f *IRFunction)*typedIRRetainedMethodFrame{
  if f==entry{return frame};if f==helper{return hf};return nil
 }}
 if !tx.actualReference(helper,typedIRParentRegionSite{entry,invoke.block,invoke.index})||
    len(tx.references[helper.Symbol])!=1||len(census.checkedUses(source,source.Info.Uses[helperID]))!=1{
  t.Fatal("actual complete private direct source/physical incoming census differs")
 }
 helperSig:=directFamilySignature(p,helper.Signature)
 if helperSig==nil||!types.Identical(helperSig.Params().At(0).Type(),sig){t.Fatal("actual exact helper formal signature missing")}
 previous:=formation
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(direct.Inputs);k++{
  proof.after=previous;proof.operandBlock=formation.block
  original,ok:=proof.assignedValue(ce.Args[k],direct.Span,direct.Inputs[k],helperSig.Params().At(k).Type(),invoke,0,true)
  if !ok||original!=direct.Inputs[k]||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,ce.Args[k],original,previous,invoke){
   t.Fatal("actual exact direct source data argument producer/order differs",k)
  }
  previous=ix.positions[original]
 }
 if !typedIRCheckedSameBlockInvocationConversionTail(ix,previous,invoke,nil,direct){t.Fatal("actual complete direct invocation tail differs")}
 data,ok:=ix.producer(direct.Inputs[1]);a,aOK:=ix.producer(direct.Inputs[2]);d,dOK:=ix.producer(direct.Inputs[3])
 if !ok||data.Op!=IRLoad||len(data.Places)!=1||!whole(entry,data.Places[0],local(entry,"rows"))||
    !aOK||!dOK||!number(a,3)||!number(d,7){t.Fatal("actual original data alias/discriminating scalar inputs differ")}
 formal,ok:=tx.formalRoot(hf,sig,0)
 if !ok||formal==nil||!formal.formal||formal.slot!=helper.Params[0]{t.Fatal("actual independent checked formal source/ABI missing")}
 graph,ok:=hf.walkCallableStorage(formal,target,sig,typedIRRetainedCapturefreeLiteralInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=2||
    graph.storage[0].slot!=formal.slot||!graph.storage[0].formal||
    graph.storage[1].slot!=local(helper,"alias")||graph.storage[1].from!=formal.slot||graph.storage[1].formal{
  t.Fatal("actual separate complete helper formal/immutable copy/materialized terminal roster differs")
 }
 terminal:=map[string]typedIRStaticCallablePosition{}
 for _,at:=range graph.calls{
  call,ok:=hf.instruction(at)
  if !ok||call.Op!=IRCall||call.Callee==0||len(call.Inputs)!=2||len(call.Results)!=1{t.Fatal("actual checked direct helper terminal missing")}
  f,ok:=hi.producer(call.Callee);row,rowOK:=hi.producer(call.Inputs[0]);delta,deltaOK:=hi.producer(call.Inputs[1])
  if !ok||f.Op!=IRLoad||len(f.Places)!=1||!rowOK||row.Op!=IRLoad||len(row.Places)!=1||
     !whole(helper,row.Places[0],helper.Params[1])||!deltaOK||delta.Op!=IRLoad||len(delta.Places)!=1{t.Fatal("actual terminal callable/data source producers differ")}
  name:="first";k:=2
  if whole(helper,f.Places[0],formal.slot){name="second";k=3}else if !whole(helper,f.Places[0],local(helper,"alias")){t.Fatal("actual different helper callable slot")}
  uses:=hf.inputUses[call.Results[0]]
  if !whole(helper,delta.Places[0],helper.Params[k])||len(uses)!=1||hf.nonInput[call.Results[0]]||terminal[name].block!=0{t.Fatal("actual unique terminal data/output custody differs")}
  store,ok:=hf.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(helper,store.Places[0],local(helper,name))||!hi.dominates(at,uses[0]){
   t.Fatal("actual original materialized helper alias store differs")
  }
  terminal[name]=uses[0]
 }
 if len(terminal)!=2||!hi.dominates(terminal["first"],terminal["second"]){t.Fatal("actual independent helper terminal chronology differs")}
 helperReturns:=0
 for _,block:=range helper.Blocks[1:]{if block.Term.Kind==IRReturn{
  helperReturns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=2{t.Fatal("actual helper two ordered alias results missing")}
  for k,name:=range []string{"first","second"}{
   i,ok:=hi.producer(block.Term.Inputs[k]);pos:=hi.positions[block.Term.Inputs[k]]
   if !ok||i.Op!=IRLoad||len(i.Places)!=1||!whole(helper,i.Places[0],local(helper,name))||
      !hi.dominates(terminal[name],pos)||!hi.dominates(pos,typedIRStaticCallablePosition{block.ID,len(block.Instrs)}){
    t.Fatal("actual helper returned different original alias",name)
   }
  }
 }}
 if helperReturns!=1{t.Fatal("actual complete helper return roster differs")}
 callerStores:=map[string]typedIRStaticCallablePosition{}
 for k,name:=range []string{"first","second"}{
  uses:=frame.inputUses[direct.Results[k]]
  if len(uses)!=1||frame.nonInput[direct.Results[k]]{t.Fatal("actual caller materialized result use differs")}
  store,ok:=frame.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(entry,store.Places[0],local(entry,name))||!ix.dominates(invoke,uses[0]){
   t.Fatal("actual caller returned alias store differs")
  }
  callerStores[name]=uses[0]
 }
 // Independently check actual same-place update and returned input
 // data header inside the selected literal. This does not assign
 // effect authority to a guessed signature or an arbitrary target.
 defs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{
  if _,dup:=defs[v];dup{t.Fatal("actual duplicate literal producer")};defs[v]=i
 }}}
 writes,returns:=0,0
 for _,block:=range target.Blocks[1:]{
  for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   pl:=target.Places[i.Places[0]];base:=defs[pl.Base]
   if !number(defs[pl.Index],0)||base.Op!=IRLoad||len(base.Places)!=1||!whole(target,base.Places[0],target.Params[0])||
      len(i.Inputs)!=1{t.Fatal("actual literal original data parameter indexed place differs")}
   sum:=defs[i.Inputs[0]]
   if sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2{t.Fatal("actual literal ADD missing")}
   left,right:=defs[sum.Inputs[0]],defs[sum.Inputs[1]]
   if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=i.Places[0]||
      right.Op!=IRLoad||len(right.Places)!=1||!whole(target,right.Places[0],target.Params[1]){
    t.Fatal("actual literal effect selected different old value/parameter")
   }
   writes++
  }}
  if block.Term.Kind==IRReturn{
   returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual materialized literal return missing")}
   ret:=defs[block.Term.Inputs[0]]
   if ret.Op!=IRLoad||len(ret.Places)!=1||!whole(target,ret.Places[0],target.Params[0]){t.Fatal("actual returned original data header differs")}
  }
 }
 if writes!=1||returns!=1{t.Fatal("actual complete literal effect/return roster differs")}
 // Caller observes original argument and both result aliases after
 // a distinct same-place returned alias mutation.
 indexed:=func(id IRPlaceID,slot IRSymbolID,key int64)bool{
  if id==0||int(id)>=len(entry.Places){return false};pl:=entry.Places[id]
  a,ok:=ix.producer(pl.Base);k,yes:=ix.producer(pl.Index)
  return pl.Kind==IRPlaceIndex&&ok&&yes&&a.Op==IRLoad&&len(a.Places)==1&&whole(entry,a.Places[0],slot)&&number(k,key)
 }
 var mutation,observe typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1&&indexed(i.Places[0],local(entry,"first"),1){
   sum,ok:=ix.producer(i.Inputs[0])
   if !ok||sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2||mutation.block!=0{t.Fatal("actual caller returned-alias ADD missing")}
   old,ok:=ix.producer(sum.Inputs[0]);delta,yes:=ix.producer(sum.Inputs[1])
   if !ok||!yes||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||!number(delta,4){t.Fatal("actual same-place returned alias mutation differs")}
   mutation=at
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   if observe.block!=0||len(i.Inputs)!=5{t.Fatal("actual final alias and independent worker observation roster differs")}
   for k,row:=range []struct{name string;key int64}{{"rows",0},{"rows",1},{"first",0},{"second",1}}{
    v,ok:=ix.producer(i.Inputs[k])
    if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(v.Places[0],local(entry,row.name),row.key)||
       !ix.dominates(mutation,ix.positions[i.Inputs[k]]){t.Fatal("actual ordered caller post-transfer alias observation differs",row.name)}
   }
   v,ok:=ix.producer(i.Inputs[4])
   if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1{t.Fatal("actual independent worker result differs")}
   recv,ok:=ix.producer(v.Inputs[0])
   if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual independent worker receive missing")}
   ch,ok:=ix.producer(recv.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual different worker channel")}
   observe=at
  }
 }}
 if mutation.block==0||observe.block==0||!ix.dominates(callerStores["first"],mutation)||
    !ix.dominates(callerStores["second"],mutation)||!ix.dominates(mutation,observe){t.Fatal("actual caller returned alias mutation/observation chronology differs")}
 inspect:=func(){
  t.Helper()
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.retained)!=0||len(closures.directLiteralFormals)!=1||
     len(closures.targets)!=1||!closures.targets[target]||len(closures.edges)!=3||len(closures.invocations)!=2{
   t.Fatal("actual independent direct literal source receipt missing or confused with local storage")
  }
  receipt:=closures.directLiteralFormals[target]
  if receipt==nil||receipt.owner!=entry||receipt.target!=target||receipt.formation!=formation||
     receipt.transfer==nil||!receipt.transfer.directLiteral||len(receipt.sites)!=3{t.Fatal("actual distinct no-slot direct origin receipt differs")}
  edge:=receipt.transfer
  formSite:=typedIRParentRegionSite{entry,formation.block,formation.index}
  callSite:=typedIRParentRegionSite{entry,invoke.block,invoke.index}
  if edge.caller!=entry||edge.helper!=helper||edge.load!=formation||edge.call!=invoke||edge.argument!=0||
     edge.formal!=formal.slot||edge.graph==nil||len(edge.graph.storage)!=2||len(edge.graph.calls)!=2||
     edge.group==nil||len(edge.group.incoming)!=1||edge.group.incoming[callSite]!=edge||
     receipt.sites[0]!=formSite||closures.edges[formSite]!=target||closures.invocations[formSite]!=nil||
     closures.edges[callSite]!=nil||closures.invocations[callSite]!=nil{t.Fatal("actual real direct helper edge/independent literal formation differs")}
  for k,pos:=range edge.graph.calls{
   site:=typedIRParentRegionSite{helper,pos.block,pos.index}
   if receipt.sites[k+1]!=site||closures.edges[site]!=target||closures.invocations[site]!=target{t.Fatal("actual selected helper terminal effect missing")}
  }
  methods,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !good||len(methods)+len(targets)!=0{t.Fatal("actual literal source borrowed method effects")}
  region:=prepareTypedIRParentRegion(p,q,true)
  if region==nil||!region.mixed[entry]||!region.owns(target)||!region.owns(helper)||region.owns(worker)||
     !region.value(entry,direct.Inputs[0])||!region.at(entry,formation.block,formation.index,ctor)||
     !region.at(entry,invoke.block,invoke.index,direct)||region.immediateClosureTarget(entry,formation.block,formation.index,ctor)!=target{
   t.Fatal("actual independent ordinary direct origin/real helper and worker isolation differs")
  }
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary/shared representation missing",e)}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual direct ordinary literal/shared worker emission missing",marker)}
  }
 }
 inspect()
 // Two distinct already-defined scalar inputs have the same checked
 // type. Swap their actual input IDs while preserving physical
 // producer rows and the original source call. The IR verifier must
 // accept; the exact source argument receipt must not.
 original:=entry.Blocks[invoke.block].Instrs[invoke.index]
 wrong:=original;wrong.Inputs=append([]IRValueID(nil),original.Inputs...)
 if typedIRMethodSiteValueType(p,entry,wrong.Inputs[2])==nil||
    !types.Identical(typedIRMethodSiteValueType(p,entry,wrong.Inputs[2]),typedIRMethodSiteValueType(p,entry,wrong.Inputs[3]))||
    wrong.Inputs[2]==wrong.Inputs[3]{t.Fatal("actual same typed independent original data producers missing")}
 wrong.Inputs[2],wrong.Inputs[3]=wrong.Inputs[3],wrong.Inputs[2]
 entry.Blocks[invoke.block].Instrs[invoke.index]=wrong
 restore:=func(){entry.Blocks[invoke.block].Instrs[invoke.index]=original};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual wrong same-type direct arguments must be verifier-valid",e)}
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("actual wrong original direct argument origins gained literal authority")}
 restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original source did not restore",e)}
 inspect()
}

// Direct literal formation does not grant later argument position,
// private captured environments or a second helper transfer.
func TestTypedIRDirectLiteralFormalBoundaries(t *testing.T){
 for _,row:=range []struct{name,source string}{
  {"later-direct-literal",`package main
func apply(v []int,f func([]int)[]int)[]int{return f(v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};out:=make(chan any,1);go worker(out);println(apply(v,func(a []int)[]int{a[0]++;return a})[0],(<-out).(uint16))}
`},
  {"direct-captured-literal",`package main
func apply(f func([]int)[]int,v []int)[]int{return f(v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};delta:=2;out:=make(chan any,1);go worker(out);println(apply(func(a []int)[]int{a[0]+=delta;return a},v)[0],(<-out).(uint16))}
`},
  {"direct-further-helper",`package main
func inner(f func([]int)[]int,v []int)[]int{return f(v)}
func apply(f func([]int)[]int,v []int)[]int{return inner(f,v)}
func worker(out chan any){out<-uint16(1)}
func main(){v:=[]int{4};out:=make(chan any,1);go worker(out);println(apply(func(a []int)[]int{a[0]++;return a},v)[0],(<-out).(uint16))}
`},
 }{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("unproved adjacent direct literal source unexpectedly certified")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved direct literal acquired ordinary parent region")}
  if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("unproved direct literal acquired mixed ordinary region")}
 })}
}
