package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// The maintained distinct runtime witness binds the actual sampled
// receivers, exact direct formal transfer/ordinary effects and alias
// observations to the checked physical IR. Output alone is insufficient.
func TestTypedIRComputedCallableFormalParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-computed-callable-formal-parity","main.go"))
 if e!=nil||len(raw)!=1152{t.Fatal("different fresh concrete callable-formal fixture",e)}
 if fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="457b532535ea13e9f9aad9d5045a95704c5a3794"{
  t.Fatal("different actual source fixture identity")
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry missing")}
 ev:=&typedIRRegionMethodEvidence{}
 edges,targets,ok:=ev.resolve(b)
 formal:=ev.formal
 if !ok||formal==nil||len(formal.helpers)!=2||len(formal.targets)!=2||len(targets)!=2||len(edges)!=7||len(formal.edges)!=7||len(formal.required)!=14{
  t.Fatal("actual complete two-helper/three-transfer/four-call formal origin roster differs")
 }
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual ordinary callable formal/shared worker plan missing",e)}
 r:=plan.region
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 indices:=map[*IRFunction]*typedIRStaticCallableIndex{};frames:=map[*IRFunction]*typedIRRetainedMethodFrame{}
 for _,f:=range p.Functions{ix:=newTypedIRStaticCallableIndex(b,f,files);indices[f]=ix;frames[f]=newTypedIRRetainedMethodFrame(ix,census)}
 entryIndex,entryFrame:=indices[entry],frames[entry]
 if entryIndex==nil||entryFrame==nil{t.Fatal("actual checked entry frame unavailable")}
 slotByName:=func(f *IRFunction,name string)IRSymbolID{
  var slot IRSymbolID
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{
   if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()==name{
    if slot!=0{t.Fatal("ambiguous actual source slot",name)};slot=id
   }
  }}
  if slot==0{t.Fatal("missing actual source slot",name)}
  return slot
 }
 // Follow only checked physical storage origin, not a guessed field
 // source spelling. A field/index root may be represented by a parent
 // place or by its previously loaded/dereferenced base.
 var rootOfPlace func(*IRFunction,IRPlaceID,map[IRPlaceID]bool)IRSymbolID
 rootOfPlace=func(f *IRFunction,id IRPlaceID,seen map[IRPlaceID]bool)IRSymbolID{
  if id==0||int(id)>=len(f.Places)||seen[id]{return 0};seen[id]=true
  pl:=f.Places[id]
  if pl.ID!=id{return 0}
  if pl.Kind==IRPlaceSymbol{
   if pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0}
   return pl.Symbol
  }
  if pl.Kind!=IRPlaceIndex&&pl.Kind!=IRPlaceField&&pl.Kind!=IRPlaceDeref{return 0}
  var root IRSymbolID
  if pl.Parent!=0{root=rootOfPlace(f,pl.Parent,seen);if root==0{return 0}}
  if pl.Base!=0{
   ix:=indices[f];if ix==nil{return 0}
   load,ok:=ix.producer(pl.Base)
   if !ok||load.Op!=IRLoad&&load.Op!=IRAddress||len(load.Places)!=1{return 0}
   base:=rootOfPlace(f,load.Places[0],seen)
   if base==0||root!=0&&root!=base{return 0};root=base
  }
  return root
 }
 root:=func(f *IRFunction,id IRPlaceID)IRSymbolID{return rootOfPlace(f,id,map[IRPlaceID]bool{})}
 // Locate the unique actual initializing store of a given call result
 // into the original checked short local (x, y, alias, first, second).
 resultStore:=func(f *IRFunction,call IRInstr,pos typedIRStaticCallablePosition,slot IRSymbolID)typedIRStaticCallablePosition{
  frame:=frames[f];ix:=indices[f]
  if frame==nil||ix==nil||len(call.Results)!=1{t.Fatal("missing exact call result")}
  decls:=frame.declarations[p.Symbols[slot].Object]
  if len(decls)!=1{t.Fatal("actual call result slot declaration missing")}
  v:=call.Results[0];uses:=frame.inputUses[v]
  if ix.definitions[v]!=1||ix.positions[v]!=pos||frame.nonInput[v]||len(uses)!=1{t.Fatal("actual call result store use not unique")}
  store,ok:=frame.instruction(uses[0])
  if !ok||store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=v||len(store.Places)!=1||
     root(f,store.Places[0])!=slot||store.Span!=p.SpanNode(decls[0])||!frame.dominates(pos,uses[0]){
   t.Fatal("actual call result did not initialize the claimed source slot")
  }
  return uses[0]
 }
 names:=map[string]*IRFunction{}
 for h,slot:=range formal.helpers{
  if h.Decl==nil||slot!=slotByName(h,"action")||!r.owns(h){t.Fatal("actual private formal helper or ordinary ABI differs")}
  names[h.Decl.Name.Name]=h
 }
 useHelper,collectHelper:=names["use"],names["collect"]
 if useHelper==nil||collectHelper==nil||useHelper==collectHelper{t.Fatal("actual two distinct formal helpers missing")}
 owners:=map[IRSymbolID]string{slotByName(entry,"left"):"x",slotByName(entry,"right"):"y",slotByName(entry,"shelf"):"alias"}
 transferred:=map[IRSymbolID]typedIRStaticCallablePosition{}
 ctorCount:=0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRMethodRef{continue};ctorCount++
  pos:=typedIRStaticCallablePosition{block.ID,j}
  site:=typedIRParentRegionSite{entry,block.ID,j}
  sample,ok:=proveTypedIRRegionCallableFormalSample(b,entryFrame,i,pos)
  if !ok||sample.argument!=0||sample.target==nil||sample.target.Decl==nil||edges[site]!=sample.target||formal.required[sample.transfer]!=sample.helper||
     formal.edges[sample.transfer]!=nil||!r.at(entry,block.ID,j,i)||!r.value(entry,i.Results[0])||
     r.immediateMethodTarget(entry,block.ID,j,i)!=sample.target||!r.owns(sample.target){
   t.Fatal("actual original sampled method and ordinary direct helper transfer missing")
  }
  expr,src,_,ok:=entryIndex.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
  if !ok||src!=entryIndex.base.source{t.Fatal("actual selected method source missing")}
  sel:=expr.(*ast.SelectorExpr);id,ok:=ast.Unparen(sel.X).(*ast.Ident)
  if !ok{t.Fatal("actual distinct receiver source object missing")}
  var owner IRSymbolID
  for slot:=range owners{if src.Info.Uses[id]==p.Symbols[slot].Object{owner=slot}}
  if owner==0||transferred[owner].block!=0{t.Fatal("actual distinct same-target samples merged")}
  transferPos:=typedIRStaticCallablePosition{sample.transfer.b,sample.transfer.j}
  call,ok:=entryFrame.instruction(transferPos)
  if !ok||p.Function(call.Symbol)!=sample.helper||call.Inputs[0]!=i.Results[0]||
     !r.at(entry,sample.transfer.b,sample.transfer.j,call)||r.immediateMethodTarget(entry,sample.transfer.b,sample.transfer.j,call)!=nil{
   t.Fatal("actual transfer must be an independently ordinary direct call, not a fake method effect")
  }
  if owners[owner]=="alias"{
   if sample.helper!=collectHelper||sample.target.Decl.Name.Name!="Shift"||len(call.Inputs)!=2{t.Fatal("actual reference-return helper/target differs")}
  }else{
   if sample.helper!=useHelper||sample.target.Decl.Name.Name!="Adjust"||len(call.Inputs)!=4||i.Receiver!=IRReceiverCopy{t.Fatal("actual same concrete sampled value-method target differs")}
   address,ok:=entryIndex.producer(call.Inputs[1])
   if !ok||address.Op!=IRAddress||len(address.Places)!=1||root(entry,address.Places[0])!=owner||
      !r.place(entry,address.Places[0])||!entryFrame.dominates(pos,transferPos){
    t.Fatal("actual owner pointer must address the very same sampled receiver variable")
   }
   callExpr,ownerSource,_,ok:=entryIndex.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||ownerSource!=src{t.Fatal("actual direct transfer source missing")}
   addr,ok:=ast.Unparen(callExpr.(*ast.CallExpr).Args[1]).(*ast.UnaryExpr)
   if !ok||addr.Op!=token.AND{t.Fatal("actual original receiver owner address expression missing")}
   ownerIdent,ok:=ast.Unparen(addr.X).(*ast.Ident)
   if !ok||src.Info.Uses[ownerIdent]!=p.Symbols[owner].Object||p.SpanNode(addr)!=address.Span{
    t.Fatal("actual transferred pointer must designate same checked receiver source object")
   }
  }
  transferred[owner]=resultStore(entry,call,transferPos,slotByName(entry,owners[owner]))
 }}
 if ctorCount!=3||len(transferred)!=3{t.Fatal("actual three direct sampled transfers missing")}
 // Physical helper owner field stores must be before both actual
 // callable invocations. This makes the runtime distinguish sampling
 // the original value+map header from incorrectly resampling the owner.
 usedOwner:=slotByName(useHelper,"owner")
 hIndex,hFrame:=indices[useHelper],frames[useHelper]
 if hIndex==nil||hFrame==nil{t.Fatal("actual helper physical frame missing")}
 src:=hIndex.base.source
 fields:=map[string]typedIRStaticCallablePosition{}
 ast.Inspect(useHelper.Body,func(n ast.Node)bool{
  a,ok:=n.(*ast.AssignStmt);if !ok||len(a.Lhs)!=1{return true}
  sel,ok:=a.Lhs[0].(*ast.SelectorExpr);if !ok{return true}
  id,ok:=ast.Unparen(sel.X).(*ast.Ident)
  if !ok||src.Info.Uses[id]!=p.Symbols[usedOwner].Object{return true}
  if sel.Sel.Name!="Bias"&&sel.Sel.Name!="Rows"{t.Fatal("unexpected checked owner mutation")}
  count:=0
  for _,block:=range useHelper.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&i.Span==p.SpanNode(a)&&len(i.Places)==1&&len(i.Inputs)==1&&
      useHelper.Places[i.Places[0]].Kind==IRPlaceField&&root(useHelper,i.Places[0])==usedOwner{
    field:=useHelper.Places[i.Places[0]].Field
    expect:=0;if sel.Sel.Name=="Bias"{expect=1}
    if len(field)!=1||field[0]!=expect{t.Fatal("actual owner replacement field identity differs")}
    count++;fields[sel.Sel.Name]=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
  if count!=1{t.Fatal("actual owner replacement field store missing",sel.Sel.Name)}
  return true
 })
 if len(fields)!=2{t.Fatal("actual before-call owner replacements missing")}
 useCalls:=0;collectCalls:=map[string]typedIRStaticCallablePosition{};collectInvocations:=map[string]typedIRStaticCallablePosition{}
 for site,target:=range formal.edges{
  if site.f==entry{continue}
  f:=site.f;frame:=frames[f]
  if frame==nil{t.Fatal("actual formal invocation frame missing")}
  pos:=typedIRStaticCallablePosition{site.b,site.j};i,ok:=frame.instruction(pos)
  if !ok||i.Op!=IRCall||i.Callee==0||!r.owns(f)||!r.owns(target){t.Fatal("actual whole helper/target ordinary indirect call missing")}
  switch f{
  case useHelper:
   useCalls++
   for _,store:=range fields{if !frame.dominates(store,pos){t.Fatal("actual owner replacement does not precede sampled formal call")}}
   if target.Decl.Name.Name!="Adjust"{t.Fatal("actual distinct target identity lost")}
  case collectHelper:
   if target.Decl.Name.Name!="Shift"{t.Fatal("actual reference-return target differs")}
   var name string
   for _,n:=range []string{"first","second"}{
    slot:=slotByName(f,n)
    uses:=frame.inputUses[i.Results[0]]
    if len(uses)==1{store,_:=frame.instruction(uses[0]);if len(store.Places)==1&&root(f,store.Places[0])==slot{name=n}}
   }
   if name==""||collectCalls[name].block!=0{t.Fatal("actual reference-return alias identity differs")}
   collectCalls[name]=resultStore(f,i,pos,slotByName(f,name));collectInvocations[name]=pos
  default:t.Fatal("unexpected actual formal invocation")
  }
 }
 if useCalls!=2||len(collectCalls)!=2{t.Fatal("actual two calls per formal helper differ")}
 // In the improved fresh fixture the second call's arithmetic reads
 // the previously mutated element zero, not merely the final aliased
 // backing. Rejoin that actual checked source read through both IR
 // additions into the actual index-one store in the exact Shift target.
 var shift *IRFunction
 for f:=range formal.targets{if f.Decl!=nil&&f.Decl.Name.Name=="Shift"{if shift!=nil{t.Fatal("ambiguous actual Shift target")};shift=f}}
 if shift==nil||shift.Receiver==0||!r.owns(shift){t.Fatal("actual ordinary Shift target missing")}
 sx,sf:=indices[shift],frames[shift]
 if sx==nil||sf==nil{t.Fatal("actual Shift source/physical frame missing")}
 checkedSource:=sx.base.source
 receiverObject:=p.Symbols[shift.Receiver].Object
 nSlot:=slotByName(shift,"n")
 var update *ast.AssignStmt;updates:=0
 ast.Inspect(shift.Body,func(node ast.Node)bool{
  a,ok:=node.(*ast.AssignStmt)
  if ok&&a.Tok==token.ADD_ASSIGN{updates++;update=a}
  return true
 })
 if updates!=1||update==nil||len(update.Lhs)!=1||len(update.Rhs)!=1{t.Fatal("actual checked Shift compound update missing")}
 rhs,ok:=ast.Unparen(update.Rhs[0]).(*ast.BinaryExpr)
 if !ok||rhs.Op!=token.ADD{t.Fatal("actual Shift RHS must read element zero as an arithmetic operand")}
 nIdent,ok:=ast.Unparen(rhs.X).(*ast.Ident)
 if !ok||checkedSource.Info.Uses[nIdent]!=p.Symbols[nSlot].Object{t.Fatal("actual Shift arithmetic parameter identity differs")}
 checkSourceIndex:=func(e ast.Expr,want string){
  at,ok:=ast.Unparen(e).(*ast.IndexExpr)
  if !ok{t.Fatal("actual Shift source index missing")}
  lit,ok:=ast.Unparen(at.Index).(*ast.BasicLit)
  if !ok||lit.Kind!=token.INT||lit.Value!=want{t.Fatal("actual Shift source index differs")}
  sel,ok:=ast.Unparen(at.X).(*ast.SelectorExpr)
  if !ok||sel.Sel.Name!="Values"{t.Fatal("actual Shift source Values field missing")}
  pick:=checkedSource.Info.Selections[sel]
  id,ok:=ast.Unparen(sel.X).(*ast.Ident)
  if !ok||checkedSource.Info.Uses[id]!=receiverObject||pick==nil||pick.Kind()!=types.FieldVal||
     len(pick.Index())!=1||pick.Index()[0]!=0{t.Fatal("actual Shift original receiver slice field differs")}
 }
 checkSourceIndex(update.Lhs[0],"1")
 checkSourceIndex(rhs.Y,"0")
 checkIndexPlace:=func(id IRPlaceID,want int64){
  if id==0||int(id)>=len(shift.Places){t.Fatal("actual Shift index place missing")}
  pl:=shift.Places[id]
  if pl.Kind!=IRPlaceIndex||root(shift,id)!=shift.Receiver{t.Fatal("actual Shift index is not original receiver slice")}
  index,ok:=sx.producer(pl.Index)
  if !ok||index.Op!=IRConst||index.Constant==nil{t.Fatal("actual Shift constant index producer missing")}
  n,ok:=constant.Int64Val(index.Constant)
  if !ok||n!=want{t.Fatal("actual Shift physical index differs",want)}
 }
 var store IRInstr;var storeAt typedIRStaticCallablePosition;storesIntoOne:=0
 for _,block:=range shift.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore&&i.Span==p.SpanNode(update)&&len(i.Places)==1&&len(i.Inputs)==1{
   storesIntoOne++;store=i;storeAt=typedIRStaticCallablePosition{block.ID,j}
  }
 }}
 if storesIntoOne!=1{t.Fatal("actual Shift unique index-one store missing")}
 checkIndexPlace(store.Places[0],1)
 outerValue:=store.Inputs[0];outer,ok:=sx.producer(outerValue)
 if !ok||outer.Op!=IRBinary||outer.Token!=token.ADD||len(outer.Inputs)!=2||outer.Span!=p.SpanNode(update)||
    !sf.dominates(sx.positions[outerValue],storeAt){t.Fatal("actual Shift compound store does not consume its checked arithmetic result")}
 old,ok:=sx.producer(outer.Inputs[0])
 if !ok||old.Op!=IRLoad||len(old.Places)!=1||old.Places[0]!=store.Places[0]||
    !sf.dominates(sx.positions[outer.Inputs[0]],sx.positions[outerValue]){
  t.Fatal("actual Shift compound arithmetic lacks its original index-one load")
 }
 innerValue:=outer.Inputs[1];inner,ok:=sx.producer(innerValue)
 if !ok||inner.Op!=IRBinary||inner.Token!=token.ADD||len(inner.Inputs)!=2||inner.Span!=p.SpanNode(rhs)||
    !sf.dominates(sx.positions[innerValue],sx.positions[outerValue]){t.Fatal("actual Shift update does not depend on the explicit RHS sum")}
 param,ok:=sx.producer(inner.Inputs[0])
 if !ok||param.Op!=IRLoad||len(param.Places)!=1||root(shift,param.Places[0])!=nSlot||
    !sf.dominates(sx.positions[inner.Inputs[0]],sx.positions[innerValue]){
  t.Fatal("actual Shift RHS arithmetic missing exact parameter load")
 }
 zero,ok:=sx.producer(inner.Inputs[1])
 if !ok||zero.Op!=IRLoad||len(zero.Places)!=1||zero.Span!=p.SpanNode(rhs.Y)||
    !sf.dominates(sx.positions[inner.Inputs[1]],sx.positions[innerValue]){
  t.Fatal("actual Shift index-zero read must contribute to its index-one update")
 }
 checkIndexPlace(zero.Places[0],0)
 // The first returned slice is actually mutated before the second
 // invocation result is stored. The caller then mutates the returned
 // slice alias and observes both that alias and the original backing.
 var firstMutation typedIRStaticCallablePosition;count:=0
 for _,block:=range collectHelper.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore&&len(i.Places)==1&&collectHelper.Places[i.Places[0]].Kind==IRPlaceIndex&&root(collectHelper,i.Places[0])==slotByName(collectHelper,"first"){
   count++;firstMutation=typedIRStaticCallablePosition{block.ID,j}
  }
 }}
 if count!=1||!frames[collectHelper].dominates(collectCalls["first"],firstMutation)||
    !frames[collectHelper].dominates(firstMutation,collectInvocations["second"]){t.Fatal("actual returned-slice mutation ordering differs")}
 // Actual returned value must read the second helper result, not an
 // unrelated newly allocated slice.
 returns:=0
 for _,block:=range collectHelper.Blocks[1:]{if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1{
  v:=block.Term.Inputs[0];op,ok:=indices[collectHelper].producer(v)
  if !ok||op.Op!=IRLoad||len(op.Places)!=1||root(collectHelper,op.Places[0])!=slotByName(collectHelper,"second"){
   t.Fatal("actual reference-return helper returns different source slot")
  }
  returns++
 }}
 if returns!=1{t.Fatal("actual single reference-return helper return missing")}
 alias:=slotByName(entry,"alias")
 var aliasMutation,printPos typedIRStaticCallablePosition;var print IRInstr
 stores,prints,spawns:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&entry.Places[i.Places[0]].Kind==IRPlaceIndex&&root(entry,i.Places[0])==alias{stores++;aliasMutation=pos}
  if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){prints++;print=i;printPos=pos}
  if i.Op==IRGo{
   spawns++;worker:=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||r.owns(worker)||r.at(entry,block.ID,j,i){t.Fatal("actual independent shared worker proof lost")}
  }
 }}
 if stores!=1||prints!=1||spawns!=1||len(print.Inputs)!=13||!entryFrame.dominates(transferred[slotByName(entry,"shelf")],aliasMutation)||
    !entryFrame.dominates(aliasMutation,printPos){t.Fatal("actual caller slice alias mutation or observation order differs")}
 for _,pos:=range transferred{if !entryFrame.dominates(pos,printPos){t.Fatal("actual printed observations not after transfer")}}
 // Each numeric observation is an actual sampled value rooted in
 // the exact original caller local (old map, replaced owner record,
 // original slice, returned alias, or direct call result).
 observations:=[]struct{name string;kind IROp;place IRPlaceKind;index,field int}{
  {"x",IRLoad,IRPlaceSymbol,-1,-1},{"y",IRLoad,IRPlaceSymbol,-1,-1},
  {"oldLeft",IRMapLookup,IRPlaceIndex,1,-1},{"left",IRMapLookup,IRPlaceIndex,1,0},{"left",IRLoad,IRPlaceField,-1,1},
  {"oldRight",IRMapLookup,IRPlaceIndex,1,-1},{"right",IRMapLookup,IRPlaceIndex,1,0},{"right",IRLoad,IRPlaceField,-1,1},
  {"data",IRLoad,IRPlaceIndex,0,-1},{"data",IRLoad,IRPlaceIndex,1,-1},
  {"alias",IRLoad,IRPlaceIndex,0,-1},{"alias",IRLoad,IRPlaceIndex,1,-1},
 }
 expr,owner,_,ok:=entryIndex.base.sourceLookup(print.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||owner!=entryIndex.base.source||len(expr.(*ast.CallExpr).Args)!=13{t.Fatal("actual printed source expressions missing")}
 printed:=expr.(*ast.CallExpr)
 for j,row:=range observations{
  op,ok:=entryIndex.producer(print.Inputs[j])
  if !ok||op.Op!=row.kind||len(op.Places)!=1||op.Span!=p.SpanNode(printed.Args[j])||entry.Places[op.Places[0]].Kind!=row.place||
     root(entry,op.Places[0])!=slotByName(entry,row.name)||!r.place(entry,op.Places[0]){
   t.Fatal("actual println observation does not read its checked original caller storage",j,row.name)
  }
  pl:=entry.Places[op.Places[0]]
  if row.index>=0{
   at,ok:=entryIndex.producer(pl.Index)
   if !ok||at.Op!=IRConst||at.Constant==nil{t.Fatal("actual observed constant index producer missing",j)}
   n,ok:=constant.Int64Val(at.Constant)
   if !ok||n!=int64(row.index){t.Fatal("actual observed constant index differs",j)}
  }
  if row.field>=0{
   if row.place==IRPlaceIndex{
    load,ok:=entryIndex.producer(pl.Base)
    if !ok||load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("actual sampled replacement map field missing",j)}
    pl=entry.Places[load.Places[0]]
   }
   if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=row.field{t.Fatal("actual printed owner field differs",j)}
  }
 }
 // The final observation really uses the independent shared worker
 // channel, not an ordinary callable result or a substituted constant.
 assertion,ok:=entryIndex.producer(print.Inputs[12])
 if !ok||assertion.Op!=IRTypeAssert||len(assertion.Inputs)!=1||
    !types.Identical(typedIRMethodSiteValueType(p,entry,print.Inputs[12]),types.Typ[types.Uint16]){
  t.Fatal("actual checked shared receive observation missing")
 }
 recv,ok:=entryIndex.producer(assertion.Inputs[0])
 if !ok||recv.Op!=IRChanRecv||r.value(entry,assertion.Inputs[0]){t.Fatal("actual shared channel receive not independently retained")}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
}
