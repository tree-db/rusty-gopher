package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Isolated source measurement on the already qualified immutable
// local-copy graph compiler. The actual transfer is a local callable
// load into an ordinary direct private helper formal, not an immediate
// constructor input, a runtime worker or an escaping callable. Never
// promote the measured conservative refusal as a product regression.
func TestTypedIRCallableFormalCopyTransferBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Counter struct{ Rows []int }
func(c Counter) Add(d int)[]int{c.Rows[0]+=d;return c.Rows}
func invoke(op func(int)[]int,a,b int)([]int,[]int){
 alias:=op
 first:=alias(a)
 second:=op(b)
 return first,second
}
func worker(out chan any){out<-uint16(7)}
func main(){
 rows:=[]int{4,7};owner:=Counter{Rows:rows}
 out:=make(chan any,1);go worker(out)
 root:=owner.Add;copied:=root
 owner.Rows=[]int{50,60}
 before:=copied(2);report:=before[0]
 first,second:=invoke(copied,3,5)
 first[1]+=4
 println(report,rows[0],rows[1],before[0],first[0],second[1],owner.Rows[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);if entry==nil||len(entry.CapturedCells)!=0||!typedIRWorkerLocalCells(b,entry){t.Fatal("actual ordinary caller missing")}
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 index:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(index,census)
 if frame==nil{t.Fatal("actual original complete local source/physical census missing")}
 locals:=func(f *IRFunction)map[string]IRSymbolID{
  t.Helper();out:=map[string]IRSymbolID{}
  for _,id:=range f.Locals{if ob,ok:=p.Symbols[id].Object.(*types.Var);ok{
   if out[ob.Name()]!=0{t.Fatal("duplicate actual declaration",ob.Name())};out[ob.Name()]=id
  }}
  return out
 }
 slots:=locals(entry)
 for _,n:=range []string{"rows","owner","out","root","copied","before","report","first","second"}{if slots[n]==0{t.Fatal("actual caller local missing",n)}}
 asConst:=func(i IRInstr,want int64)bool{if i.Op!=IRConst||i.Constant==nil{return false};n,ok:=constant.Int64Val(i.Constant);return ok&&n==want}
 whole:=func(f *IRFunction,id IRPlaceID,want IRSymbolID,field bool)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  if !field{return pl.Kind==IRPlaceSymbol&&pl.Symbol==want&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0}
  if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Base!=0||len(pl.Field)!=1||pl.Field[0]!=0{return false}
  parent:=f.Places[pl.Parent];return parent.Kind==IRPlaceSymbol&&parent.Symbol==want
 }
 indexed:=func(f *IRFunction,id IRPlaceID,produce func(IRValueID)(IRInstr,bool),want IRSymbolID,field bool,key int64)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  if pl.Kind!=IRPlaceIndex||pl.Base==0{return false}
  base,ok:=produce(pl.Base);ix,k:=produce(pl.Index)
  return ok&&k&&base.Op==IRLoad&&len(base.Places)==1&&whole(f,base.Places[0],want,field)&&asConst(ix,key)
 }
 var form,directAt,spawn typedIRStaticCallablePosition
 var ctor,direct IRInstr;var helper,worker *IRFunction
 forms,transfers,workers:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMethodRef{forms++;ctor=i;form=at}
  if i.Op==IRCall&&i.Callee==0&&i.Symbol!=0{
   selected:=p.Function(i.Symbol)
   if selected!=nil&&selected.Decl!=nil&&selected.Decl.Name.Name=="invoke"{
    transfers++;helper=selected;direct=i;directAt=at
   }
  }
  if i.Op==IRGo{
   workers++;spawn=at;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{
    t.Fatal("actual disjoint worker launch differs")
   }
   ch,ok:=index.producer(i.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){
    t.Fatal("actual independent worker channel differs")
   }
  }
 }}
 if forms!=1||transfers!=1||workers!=1||helper==nil||helper==worker||!index.dominates(spawn,form)||
    len(helper.Params)!=3||len(helper.Results)!=2||helper.Receiver!=0||helper.Closure!=0||
    len(helper.Captures)+len(helper.CapturedCells)!=0||len(direct.Inputs)!=3||len(direct.Results)!=2{
  t.Fatal("actual direct private helper/one original constructor/independent worker roster differs")
 }
 selected,ok:=typedIRRegionDirectTarget(b,entry,direct)
 if !ok||selected!=helper{t.Fatal("actual direct ordinary generated helper target missing")}
 root,ok:=frame.initializeSlot(ctor,form)
 if !ok||root==nil||root.slot!=slots["root"]||!census.owns(entry,root.slot){t.Fatal("actual root constructor short slot missing")}
 target,sig,ok:=typedIRRetainedBoundMethodConstructor(frame,ctor,form,root.rhs,root.actual)
 if !ok||target==nil||sig==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||target.Receiver==0||
    target.Decl==nil||target.Decl.Name.Name!="Add"||len(target.Params)!=1||len(ctor.Inputs)!=1{t.Fatal("actual independently sampled bound target differs")}
 receiver,ok:=index.producer(ctor.Inputs[0])
 if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||!whole(entry,receiver.Places[0],slots["owner"],false){t.Fatal("actual root method sample selected different receiver")}
 var copied *typedIRRetainedSlotInitialization;var copyUse *ast.Ident
 count:=0
 for _,place:=range frame.roots[root.slot]{
  if frame.projected[place]||len(frame.placeUses[place])!=1||!whole(entry,place,root.slot,false){t.Fatal("actual root whole-place census differs")}
  at:=frame.placeUses[place][0];load,ok:=frame.instruction(at)
  if !ok{t.Fatal("actual root physical use missing")}
  if load.Op==IRStore{if at!=root.store{t.Fatal("unexpected root rebind")};continue}
  if load.Op!=IRLoad||load.Type!=p.Symbols[root.slot].Type||!typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||
     len(load.Inputs)!=0||len(load.Places)!=1||load.Places[0]!=place||len(load.Results)!=1||
     !frame.dominates(root.store,at)||!index.base.uses[load.Results[0]].forbidden{
   t.Fatal("actual root should have a copy-only load")
  }
  count++;child,ok:=frame.initializeSlot(load,at)
  if !ok||child==nil||child.slot!=slots["copied"]||!types.Identical(child.actual,root.actual)||!census.owns(entry,child.slot){
   t.Fatal("actual independently valid private local copy initialization missing")
  }
  ident,ok:=child.rhs.(*ast.Ident)
  if !ok||index.base.source.Info.Uses[ident]!=root.object||p.SpanNode(ident)!=load.Span||!frame.dominates(at,child.store){
   t.Fatal("actual copy source object/store chronology differs")
  }
  copied,copyUse=child,ident
 }
 rootUses:=census.checkedUses(index.base.source,root.object)
 if count!=1||copied==nil||len(rootUses)!=1||rootUses[0]!=copyUse{t.Fatal("actual complete original root use differs")}
 expr,src,_,ok:=index.base.sourceLookup(direct.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||src!=index.base.source{t.Fatal("actual checked private helper call source missing")}
 sourceCall:=expr.(*ast.CallExpr)
 ident,ok:=ast.Unparen(sourceCall.Fun).(*ast.Ident)
 helperObject:=src.Info.Defs[helper.Decl.Name]
 if !ok||helperObject==nil||src.Info.Uses[ident]!=helperObject||len(sourceCall.Args)!=3{t.Fatal("actual checked private helper declaration identity differs")}
 incomingSource:=census.checkedUses(src,helperObject)
 incomingPhysical:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Symbol!=helper.Symbol{continue};incomingPhysical++
  if f!=entry||(typedIRStaticCallablePosition{block.ID,j})!=directAt||i.Op!=IRCall||i.Callee!=0{
   t.Fatal("actual private helper has a different incoming physical reference")
  }
 }}}
 if len(incomingSource)!=1||incomingSource[0]!=ident||incomingPhysical!=1{t.Fatal("actual complete private helper incoming source/physical roster differs")}
 var localCall,localSave,transferLoad typedIRStaticCallablePosition
 var copiedUses=map[*ast.Ident]bool{}
 for _,place:=range frame.roots[copied.slot]{
  if frame.projected[place]||len(frame.placeUses[place])!=1||!whole(entry,place,copied.slot,false){t.Fatal("actual copied local whole-place census differs")}
  at:=frame.placeUses[place][0];load,ok:=frame.instruction(at);if !ok{t.Fatal("actual copied local physical use missing")}
  if load.Op==IRStore{if at!=copied.store{t.Fatal("unexpected copied callable rebind")};continue}
  if load.Op!=IRLoad||load.Type!=p.Symbols[copied.slot].Type||!typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||
     len(load.Inputs)!=0||len(load.Places)!=1||load.Places[0]!=place||len(load.Results)!=1||!frame.dominates(copied.store,at){
   t.Fatal("actual copied local load missing")
  }
  v:=load.Results[0];use:=index.base.uses[v]
  if index.definitions[v]!=1||index.positions[v]!=at||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,entry,v),sig){t.Fatal("actual copied callable producer/type differs")}
  if use.forbidden{
   ids:=frame.inputUses[v]
   if use.calls!=0||frame.nonInput[v]||len(ids)!=1||ids[0]!=directAt||direct.Inputs[0]!=v||
      transferLoad.block!=0||!index.dominates(at,directAt){t.Fatal("actual copied callable is not the sole transferred direct helper operand")}
   actual,yes:=ast.Unparen(sourceCall.Args[0]).(*ast.Ident)
   if !yes||copiedUses[actual]||src.Info.Uses[actual]!=copied.object||p.SpanNode(actual)!=load.Span{t.Fatal("actual transferred checked source local differs")}
   if other,yes:=frame.initializeSlot(load,at);yes||other!=nil{t.Fatal("actual IRCall operand was mistaken for an initializing copy store")}
   copiedUses[actual]=true;transferLoad=at;continue
  }
  atCall:=typedIRStaticCallablePosition{use.block,use.index};call:=use.consumer
  if use.calls!=1||call.Op!=IRCall||call.Callee!=v||len(call.Inputs)!=1||len(call.Results)!=1||localCall.block!=0||!index.dominates(at,atCall){
   t.Fatal("actual independently existing local terminal invocation differs")
  }
  expr,owner,_,yes:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
  if !yes||owner!=src{t.Fatal("actual local terminal checked source missing")}
  ce:=expr.(*ast.CallExpr);id,yes:=ast.Unparen(ce.Fun).(*ast.Ident)
  got,err:=typedIRWorkerLocalIndirectWithLookups(b,entry,call,index.base.sourceLookup,index.producer)
  arg,has:=index.producer(call.Inputs[0])
  if !yes||copiedUses[id]||src.Info.Uses[id]!=copied.object||p.SpanNode(id)!=load.Span||err!=nil||got==nil||
     !types.Identical(got,sig)||!has||!asConst(arg,2)||
     !typedIRRetainedMaterializedInvocation(frame,target,sig,ce,call,at,atCall){t.Fatal("actual already supported materialized local call differs",err)}
  save:=frame.inputUses[call.Results[0]]
  if len(save)!=1||frame.nonInput[call.Results[0]]{t.Fatal("actual local returned alias storage missing")}
  store,yes:=frame.instruction(save[0])
  if !yes||store.Op!=IRStore||len(store.Places)!=1||!whole(entry,store.Places[0],slots["before"],false)||!index.dominates(atCall,save[0]){
   t.Fatal("actual local result did not store original caller alias")
  }
  copiedUses[id]=true;localCall,localSave=atCall,save[0]
 }
 checked:=census.checkedUses(src,copied.object)
 if len(copiedUses)!=2||len(checked)!=2||localCall.block==0||transferLoad.block==0||!index.dominates(localSave,transferLoad){
  t.Fatal("actual complete copied call/transfer chronology differs")
 }
 for _,id:=range checked{if !copiedUses[id]{t.Fatal("unaccounted actual copied local source use")}}
 for k,want:=range []int64{3,5}{
  id:=direct.Inputs[k+1];v,ok:=index.producer(id);value:=src.Info.Types[sourceCall.Args[k+1]].Value
  if !ok||!asConst(v,want)||value==nil||!index.dominates(index.positions[id],directAt){t.Fatal("actual helper scalar operand differs")}
  n,ok:=constant.Int64Val(value);if !ok||n!=want{t.Fatal("actual checked helper scalar source differs")}
 }

 // The formal is not a newly owned local slot. Its actual checked
 // whole uses comprise one exact copy into an independent private
 // local and one terminal direct callable invocation.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 hs:=locals(helper)
 if hf==nil||hs["alias"]==0||hs["first"]==0||hs["second"]==0{t.Fatal("actual helper local source census missing")}
 formal:=helper.Params[0];formalObj,ok:=p.Symbols[formal].Object.(*types.Var)
 if !ok||formalObj==nil||formalObj.Name()!="op"||census.owns(helper,formal)||len(hf.symbolEffects[formal])!=0||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[formal].Type),sig)||!types.Identical(sig,typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p,entry,direct.Inputs[0]))){
  t.Fatal("actual formal is not the exact independent checked callable parameter")
 }
 var alias *typedIRRetainedSlotInitialization;formalUses:=map[*ast.Ident]bool{}
 invocations:=map[string]typedIRStaticCallablePosition{};resultStores:=map[string]typedIRStaticCallablePosition{}
 checkCall:=func(load IRInstr,at typedIRStaticCallablePosition,object types.Object,formalArg IRSymbolID,result string,uses map[*ast.Ident]bool){
  t.Helper();if load.Op!=IRLoad||len(load.Results)!=1{t.Fatal("actual independent helper callable load missing")}
  v:=load.Results[0];use:=hi.base.uses[v];call:=use.consumer;invocation:=typedIRStaticCallablePosition{use.block,use.index}
  if use.forbidden||use.calls!=1||call.Op!=IRCall||call.Callee!=v||len(call.Inputs)!=1||len(call.Results)!=1||
     !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,helper,v),sig)||hi.definitions[v]!=1||hi.positions[v]!=at||!hi.dominates(at,invocation)||!hi.instructionAt(invocation,call)||
     invocations[result].block!=0{t.Fatal("actual helper sole materialized callable call differs",result)}
  expr,owner,_,ok:=hi.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual checked helper call source missing")}
  ce:=expr.(*ast.CallExpr);id,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
  actual,err:=typedIRWorkerLocalIndirectWithLookups(b,helper,call,hi.base.sourceLookup,hi.producer)
  arg,yes:=hi.producer(call.Inputs[0])
  if !ok||uses[id]||owner.Info.Uses[id]!=object||p.SpanNode(id)!=load.Span||err!=nil||actual==nil||!types.Identical(actual,sig)||
     !yes||arg.Op!=IRLoad||len(arg.Places)!=1||!whole(helper,arg.Places[0],formalArg,false)||
     !typedIRRetainedMaterializedInvocation(hf,target,sig,ce,call,at,invocation){t.Fatal("actual original typed scalar helper call differs",err)}
  useResult:=hf.inputUses[call.Results[0]]
  if len(useResult)!=1||hf.nonInput[call.Results[0]]{t.Fatal("actual helper materialized returned alias missing")}
  store,ok:=hf.instruction(useResult[0])
  if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(helper,store.Places[0],hs[result],false)||!hi.dominates(invocation,useResult[0]){
   t.Fatal("actual helper alias result store differs",result)
  }
  uses[id]=true;invocations[result]=invocation;resultStores[result]=useResult[0]
 }
 for _,place:=range hf.roots[formal]{
  if hf.projected[place]||len(hf.placeUses[place])!=1||!whole(helper,place,formal,false){t.Fatal("actual formal whole-use custody differs")}
  at:=hf.placeUses[place][0];load,ok:=hf.instruction(at)
  if !ok||load.Op!=IRLoad||load.Type!=p.Symbols[formal].Type||!typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||
     len(load.Inputs)!=0||len(load.Places)!=1||load.Places[0]!=place||len(load.Results)!=1{
   t.Fatal("actual only whole formal loads supported by measured shape")
  }
  v:=load.Results[0];use:=hi.base.uses[v]
  if use.forbidden{
   if use.calls!=0||hf.nonInput[v]||len(hf.inputUses[v])!=1||alias!=nil{t.Fatal("actual formal copy operand has additional use")}
   child,ok:=hf.initializeSlot(load,at)
   if !ok||child==nil||child.slot!=hs["alias"]||!census.owns(helper,child.slot)||!types.Identical(child.actual,sig){
    t.Fatal("actual otherwise valid whole local initialization from formal missing")
   }
   rhs,ok:=child.rhs.(*ast.Ident)
   if !ok||formalUses[rhs]||hi.base.source.Info.Uses[rhs]!=formalObj||p.SpanNode(rhs)!=load.Span||!hi.dominates(at,child.store){
    t.Fatal("actual formal-origin copy source identity differs")
   }
   alias=child;formalUses[rhs]=true;continue
  }
  checkCall(load,at,formalObj,helper.Params[2],"second",formalUses)
 }
 if alias==nil||len(formalUses)!=2{t.Fatal("actual complete formal copy and direct-call roster missing")}
 uses:=census.checkedUses(hi.base.source,formalObj);if len(uses)!=2{t.Fatal("actual checked formal lexical use count differs")}
 for _,id:=range uses{if !formalUses[id]{t.Fatal("unaccounted actual formal lexical use")}}
 aliasUses:=map[*ast.Ident]bool{}
 for _,place:=range hf.roots[alias.slot]{
  if hf.projected[place]||len(hf.placeUses[place])!=1||!whole(helper,place,alias.slot,false){t.Fatal("actual helper private copy whole-place custody differs")}
  at:=hf.placeUses[place][0];load,ok:=hf.instruction(at);if !ok{t.Fatal("actual helper copy physical use missing")}
  if load.Op==IRStore{if at!=alias.store{t.Fatal("unexpected helper copy rebind")};continue}
  if load.Op!=IRLoad||load.Type!=p.Symbols[alias.slot].Type||!typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||
     len(load.Inputs)!=0||len(load.Places)!=1||load.Places[0]!=place||len(load.Results)!=1||!hf.dominates(alias.store,at){
   t.Fatal("actual copied formal definition must dominate exact whole terminal load")
  }
  checkCall(load,at,alias.object,helper.Params[1],"first",aliasUses)
 }
 uses=census.checkedUses(hi.base.source,alias.object)
 if len(aliasUses)!=1||len(uses)!=1||!aliasUses[uses[0]]||len(invocations)!=2||!hi.dominates(resultStores["first"],invocations["second"]){
  t.Fatal("actual helper private copy/direct call and mutation order differs")
 }
 returns:=0
 for _,block:=range helper.Blocks[1:]{if block.Term.Kind==IRReturn{
  returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=2{t.Fatal("actual helper two materialized returned aliases missing")}
  at:=typedIRStaticCallablePosition{block.ID,len(block.Instrs)}
  for k,name:=range []string{"first","second"}{
   value,ok:=hi.producer(block.Term.Inputs[k]);pos:=hi.positions[block.Term.Inputs[k]]
   if !ok||value.Op!=IRLoad||len(value.Places)!=1||!whole(helper,value.Places[0],hs[name],false)||
      !hi.dominates(resultStores[name],pos)||!hi.dominates(pos,at){t.Fatal("actual ordered helper returned alias differs",name)}
  }
 }}
 if returns!=1{t.Fatal("actual helper return roster differs")}

 // The actual selected original target mutates the old same sampled
 // indexed slice element with its scalar parameter and returns that
 // exact header. The caller then receives and observes both aliases.
 defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
 for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
  if positions[v].block!=0{t.Fatal("actual target duplicate producer")}
  defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
 }}}
 produce:=func(v IRValueID)(IRInstr,bool){i,ok:=defs[v];return i,ok}
 writes,targetReturns:=0,0
 for _,block:=range target.Blocks[1:]{
  for j,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if len(i.Inputs)!=1||!indexed(target,i.Places[0],produce,target.Receiver,true,0){t.Fatal("actual target mutation index differs")}
   v,ok:=produce(i.Inputs[0]);if !ok||v.Op!=IRBinary||v.Token!=token.ADD||len(v.Inputs)!=2{t.Fatal("actual target ADD missing")}
   old,ok:=produce(v.Inputs[0]);d,dok:=produce(v.Inputs[1])
   if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||
      d.Op!=IRLoad||len(d.Places)!=1||!whole(target,d.Places[0],target.Params[0],false)||
      !typedIRStaticCallableDominates(target,positions[v.Inputs[0]],positions[i.Inputs[0]])||
      !typedIRStaticCallableDominates(target,positions[v.Inputs[1]],positions[i.Inputs[0]])||
      !typedIRStaticCallableDominates(target,positions[i.Inputs[0]],at){t.Fatal("actual target old same-place value and scalar producer differ")}
   writes++
  }}
  if block.Term.Kind==IRReturn{
   targetReturns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual target materialized returned alias missing")}
   v,ok:=produce(block.Term.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(target,v.Places[0],target.Receiver,true){
    t.Fatal("actual target returned different receiver slice header")
   }
  }
 }
 if writes!=1||targetReturns!=1{t.Fatal("actual target old-element mutation/returned alias roster differs")}
 callerStores:=map[string]typedIRStaticCallablePosition{}
 for k,name:=range []string{"first","second"}{
  use:=frame.inputUses[direct.Results[k]]
  if len(use)!=1||frame.nonInput[direct.Results[k]]{t.Fatal("actual direct helper materialized result use differs")}
  store,ok:=frame.instruction(use[0]);if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(entry,store.Places[0],slots[name],false)||!index.dominates(directAt,use[0]){
   t.Fatal("actual direct helper caller returned alias storage differs",name)
  }
  callerStores[name]=use[0]
 }
 var rebind,snapshot,mutate,printAt typedIRStaticCallablePosition;prints:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   if whole(entry,i.Places[0],slots["owner"],true){
    v,ok:=index.producer(i.Inputs[0]);if !ok||v.Op!=IRComposite||rebind.block!=0{t.Fatal("actual independent owner rebind differs")};rebind=at
   }
   if whole(entry,i.Places[0],slots["report"],false){
    v,ok:=index.producer(i.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],index.producer,slots["before"],false,0)||
       snapshot.block!=0||!index.dominates(localSave,index.positions[i.Inputs[0]])||!index.dominates(index.positions[i.Inputs[0]],at){t.Fatal("actual caller pre-transfer snapshot differs")}
    snapshot=at
   }
   if indexed(entry,i.Places[0],index.producer,slots["first"],false,1){
    v,ok:=index.producer(i.Inputs[0]);if !ok||v.Op!=IRBinary||v.Token!=token.ADD||len(v.Inputs)!=2{t.Fatal("actual caller alias ADD missing")}
    old,ok:=index.producer(v.Inputs[0]);d,dok:=index.producer(v.Inputs[1])
    if !ok||!dok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=i.Places[0]||!asConst(d,4)||
       mutate.block!=0||!index.dominates(index.positions[v.Inputs[0]],index.positions[i.Inputs[0]])||
       !index.dominates(index.positions[i.Inputs[0]],at){t.Fatal("actual caller returned alias mutation differs")}
    mutate=at
   }
  }
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){
   prints++;printAt=at;if len(i.Inputs)!=8{t.Fatal("actual independent caller alias/worker observation count differs")}
   v,ok:=index.producer(i.Inputs[0]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!whole(entry,v.Places[0],slots["report"],false){t.Fatal("actual caller pre-transfer snapshot not observed")}
   for k,row:=range []struct{name string;field bool;key int64}{
    {"rows",false,0},{"rows",false,1},{"before",false,0},{"first",false,0},{"second",false,1},{"owner",true,0},
   }{
    v,ok:=index.producer(i.Inputs[k+1]);if !ok||v.Op!=IRLoad||len(v.Places)!=1||!indexed(entry,v.Places[0],index.producer,slots[row.name],row.field,row.key)||
       !index.dominates(mutate,index.positions[i.Inputs[k+1]]){t.Fatal("actual caller post-transfer alias source differs",row.name)}
   }
   v,ok=index.producer(i.Inputs[7]);if !ok||v.Op!=IRTypeAssert||len(v.Inputs)!=1{t.Fatal("actual independent worker observation missing")}
   recv,ok:=index.producer(v.Inputs[0]);if !ok||recv.Op!=IRChanRecv||len(recv.Inputs)!=1{t.Fatal("actual independent worker receive missing")}
   ch,ok:=index.producer(recv.Inputs[0]);if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],slots["out"],false){t.Fatal("actual worker observation different channel")}
  }
 }}
 if prints!=1||rebind.block==0||snapshot.block==0||mutate.block==0||!index.dominates(form,rebind)||
    !index.dominates(rebind,localCall)||!index.dominates(snapshot,transferLoad)||
    !index.dominates(callerStores["first"],mutate)||!index.dominates(callerStores["second"],mutate)||!index.dominates(mutate,printAt){
  t.Fatal("actual sampled owner/caller local→formal transfer/returned alias observation order differs")
 }
 // Existing complete local-copy proof cannot assign this actual direct
 // helper argument to a local copy store or direct local terminal call.
 // Measure downstream mixed planning and emission separately; do not
 // attribute all potential future limitations to this one refusal.
 if graph,ok:=frame.proveMethod(ctor,form);ok||graph!=nil{t.Fatal("current local copy origin graph unexpectedly certifies direct formal transfer")}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual independent no-literal closure roster differs")}
 methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if ok||methods!=nil||targets!=nil{t.Fatal("current method source boundary unexpectedly certifies copied formal transfer")}
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("current direct formal transfer unexpectedly obtains ordinary parent region")}
 if plan,e:=prepareTypedIRSharedPointers(p,q);plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage"){
  t.Fatal("actual downstream separately observed mixed carrier refusal differs",e)
 }
 if e:=emitTypedIR(p,q);e==nil{t.Fatal("current copied formal transfer unexpectedly emits")}
}
