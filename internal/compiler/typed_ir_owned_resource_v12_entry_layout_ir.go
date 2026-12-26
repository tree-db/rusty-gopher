package compiler

// Actual lowered disposable-entry IR layout fence. This checks only
// storage and value layouts in genuinely lowered generated frames, not
// every type interned by the source registry. No escape/alias, concrete
// dynamic dispatch, startup, hand implementation or emission authority.
import(
 "fmt"
 "go/ast"
 "go/types"
 "sort"
)

type typedIROwnedV11EntryIRLayoutReport struct{
 Status string `json:"status"`
 CheckedFrames []IRInstanceID `json:"checked_frames"`
 CheckedValues int `json:"checked_values"`
 CheckedPlaces int `json:"checked_places"`
 CheckedOperations int `json:"checked_operations"`
}

func typedIROwnedV11EntryIRLayoutFence(p *IRProgram,m typedIROwnedV11Manifest,observation *typedIROwnedV11EntryIRReport)(*typedIROwnedV11EntryIRLayoutReport,error){
 fail:=func(reason string)(*typedIROwnedV11EntryIRLayoutReport,error){return nil,fmt.Errorf("unproved actual entry-only IR opaque layout fence: %s",reason)}
 if p==nil||observation==nil||
 observation.scratch==nil||observation.bindings==nil||observation.bindings.Program!=observation.scratch||
 observation.bindings.Graph==nil||observation.bindings.Graph.selectedSourceProgram!=p||
 observation.bindings.Graph.archiveCutObservation==nil{
  return fail("actual complete disposable lowered generated entry IR")
 }
 scratch:=observation.scratch;q:=observation.bindings.Graph
 combined:=typedIROwnedArchivedCombinedIRScope(scratch,observation.bindings,p)
 if combined{if observation.Status!="complete_combined_cfg_observation_not_execution"{return fail("actual complete combined IR candidate")}}else if observation.Status!="complete_entry_cfg_observation_not_execution"||!q.archiveCutObservation.entryOnly{return fail("actual complete disposable entry IR candidate")}
 if scratch.Compiler!=p.Compiler||scratch.ownedV7!=nil||scratch.manualPlan!=nil||scratch.archiveSource!=nil{return fail("disposable nonterminal source/IR proof owner")}
 owner,err:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type);if err!=nil{return nil,err}
 child,err:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type);if err!=nil{return nil,err}
 var projected *typedIRArchivedProjectedMethodsPlan
 var guard *typedIRArchivedGuardedOwnerProjectionIR
 var field *typedIRArchivedProjectedResultFieldIR
 var childReceiverPlace IRPlaceID
 var childReceiverBlock IRBlockID
 var childReceiverInstruction int
 var getGuard *typedIRArchivedGuardedOwnerProjectionIR
 var getChild *typedIRArchivedNilAppendGetIR
 var getReceiverPlace IRPlaceID
 var getReceiverBlock IRBlockID
 var getReceiverInstruction int
 var getAppend *typedIRArchivedGetAppendProjectedIR
 var pointerIR *typedIRArchivedProjectedPointerAppendIR
 var pointerPlan *typedIRArchivedProjectedPointerAppendPlan
 type appendPoint struct{block IRBlockID;instruction int}
 appendReceiverPlaces:=map[IRPlaceID]bool{}
 appendReceiverPoints:=map[appendPoint]bool{}
 appendReceiverValues:=map[IRValueID]bool{}
 pointerReceiverPlaces:=map[IRPlaceID]bool{}
 pointerReceiverPoints:=map[appendPoint]bool{}
 pointerReceiverValues:=map[IRValueID]bool{}
 if combined{
  c:=q.archiveCutObservation.combinedStartup;projected=c.projected
  if projected!=nil{
   guard,field=c.projectedGuardIR,c.projectedResultIR
   if guard==nil||field==nil||guard.frame==nil||field.frame==nil||guard.source!=p||field.source!=p||
    guard.program!=scratch||field.program!=scratch||guard.bindings!=observation.bindings||field.bindings!=observation.bindings||
    guard.Delegate==nil||guard.Delegate.Target!=field.Caller||field.ReceiverValue==0{return fail("actual complete projected owner/result IR proof")}
   for _,block:=range field.frame.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{if v==field.ReceiverValue{
    if childReceiverPlace!=0||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Places[0]==0||int(i.Places[0])>=len(field.frame.Places){return fail("actual sole projected child receiver sample")}
    place:=field.frame.Places[i.Places[0]]
    if place.Kind!=IRPlaceSymbol||place.Symbol!=field.frame.Receiver||place.Parent!=0||place.Base!=0||place.Index!=0{return fail("actual projected child receiver local place")}
    childReceiverPlace,childReceiverBlock,childReceiverInstruction=place.ID,block.ID,j
   }}}}
   if childReceiverPlace==0{return fail("actual projected receiver load place")}
   if projected.Get!=nil{
    getGuard,getChild=c.getGuardIR,c.getChildIR
    if getGuard==nil||getChild==nil||getGuard.frame==nil||getChild.frame==nil||getGuard.source!=p||getChild.source!=p||getGuard.program!=scratch||getChild.program!=scratch||
     getGuard.bindings!=observation.bindings||getChild.bindings!=observation.bindings||getGuard.Delegate==nil||getGuard.Delegate.Target!=getChild.Caller||getChild.Receiver==0{return fail("actual complete projected bytes owner/child IR proof")}
    for _,block:=range getChild.frame.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{if v==getChild.Receiver{
     if getReceiverPlace!=0||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Places[0]==0||int(i.Places[0])>=len(getChild.frame.Places){return fail("actual sole projected bytes child receiver sample")}
     place:=getChild.frame.Places[i.Places[0]];if place.Kind!=IRPlaceSymbol||place.Symbol!=getChild.frame.Receiver||place.Parent!=0||place.Base!=0||place.Index!=0{return fail("actual projected bytes child receiver local place")}
     getReceiverPlace,getReceiverBlock,getReceiverInstruction=place.ID,block.ID,j
    }}}}
    if getReceiverPlace==0{return fail("actual projected bytes receiver load place")}
    if projected.Get.GetAppend!=nil{
     getAppend=c.getAppendIR
     if getAppend==nil||getAppend.SourceAuthority||getAppend.source!=p||getAppend.p!=scratch||getAppend.bindings!=observation.bindings||getAppend.frame==nil||getAppend.Caller!=getChild.Lower||getAppend.LookupTuple==nil||getAppend.PointerTail==nil{return fail("actual complete generated GetAppend frame and tuple proofs")}
     for _,site:=range []*typedIRCheckedTupleMethodSite{&getAppend.LookupTuple.Method,&getAppend.PointerTail.Method}{
      if site.frame!=getAppend.frame||site.Receiver==0||appendReceiverValues[site.Receiver]{return fail("distinct exact GetAppend receiver sample")};appendReceiverValues[site.Receiver]=true
      found:=0
      for _,block:=range getAppend.frame.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{if v==site.Receiver{
       if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Places[0]==0||int(i.Places[0])>=len(getAppend.frame.Places){return fail("actual GetAppend receiver load")}
       place:=getAppend.frame.Places[i.Places[0]];if place.Kind!=IRPlaceSymbol||place.Symbol!=getAppend.frame.Receiver||place.Parent!=0||place.Base!=0||place.Index!=0{return fail("actual GetAppend receiver local place")}
       pt:=appendPoint{block.ID,j};if appendReceiverPoints[pt]{return fail("distinct actual GetAppend receiver load point")};appendReceiverPoints[pt]=true;appendReceiverPlaces[place.ID]=true;found++
      }}}}
      if found!=1{return fail("unique actual GetAppend receiver producer")}
     }
     if projected.Get.GetAppend.PointerAppend!=nil{
      pointerPlan=projected.Get.GetAppend.PointerAppend;pointerIR=c.pointerAppendIR
      if pointerIR==nil||pointerIR.SourceAuthority||pointerIR.frame==nil||pointerIR.source!=p||pointerIR.p!=scratch||pointerIR.bindings!=observation.bindings||
       c.pointerAppendActive==nil||c.pointerAppendActive.proof!=pointerIR||c.pointerAppendActive.plan!=pointerPlan||
       getAppend.PointerTail.Method.Target!=pointerIR.Caller||pointerIR.frame.Instance!=pointerIR.Caller{return fail("actual complete pointer conditional CFG and source field proof")}
      f:=pointerIR.frame;inst:=q.Instance(f.Instance)
      if inst==nil||inst.Origin!=pointerPlan.generated.origin||inst.Decl!=pointerPlan.generated.decl||inst.Package==nil||inst.Package.Info==nil||inst.Signature==nil||inst.Signature.Recv()==nil{return fail("actual checked pointer helper source frame")}
      rec,ok:=projected.child.Underlying().(*types.Struct);if !ok{return fail("actual projected child checked field layout")}
      typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(scratch.Types){return nil};return scratch.Types[id].Go}
      producers:=map[IRValueID]appendPoint{}
      for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{for _,v:=range i.Results{if v==0||producers[v].block!=0{return fail("actual unique original pointer helper SSA producer")};producers[v]=appendPoint{bb.ID,j}}}}
      parentUse:=map[IRPlaceID]int{};fieldLoad:=map[IRPlaceID]int{};receiverDeref:=map[IRValueID]int{}
      for _,pl:=range f.Places[1:]{if pl.Parent!=0{parentUse[pl.Parent]++};if pl.Kind==IRPlaceDeref{receiverDeref[pl.Base]++}}
      for _,pl:=range f.Places[1:]{
       if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places){continue}
       d:=f.Places[pl.Parent];if d.Kind!=IRPlaceDeref||!types.Identical(typeAt(d.Type),projected.child){continue}
       if d.Parent!=0||d.Base==0||int(d.Base)>=len(f.Values)||d.Index!=0||d.Symbol!=0||len(d.Field)!=0||parentUse[d.ID]!=1||
        pl.Base!=0||pl.Index!=0||pl.Symbol!=0||len(pl.Field)!=1||pl.Field[0]<0||pl.Field[0]>=rec.NumFields()||d.Span!=pl.Span{return fail("actual direct pointer helper checked field and dereference place")}
       v:=f.Values[d.Base];if !types.Identical(typeAt(v.Type),inst.Signature.Recv().Type())||receiverDeref[d.Base]!=1||pointerReceiverValues[d.Base]{return fail("actual unique original pointer receiver dereference")}
       field:=rec.Field(pl.Field[0]);if field!=pointerPlan.appender&&field!=pointerPlan.keyAppender&&field!=pointerPlan.keyReader&&field!=pointerPlan.reader||!types.Identical(typeAt(pl.Type),field.Type()){return fail("actual exact one of four original interface field places")}
       pt:=producers[d.Base];if pt.block==0||int(pt.block)>=len(f.Blocks)||pt.instruction<0||pt.instruction>=len(f.Blocks[pt.block].Instrs){return fail("actual pointer receiver load SSA origin")}
       load:=f.Blocks[pt.block].Instrs[pt.instruction]
       if load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=d.Base||len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places){return fail("actual direct pointer receiver load")}
       slot:=f.Places[load.Places[0]]
       if slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Receiver||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||slot.Span!=load.Span||!types.Identical(typeAt(slot.Type),inst.Signature.Recv().Type()){return fail("actual exact pointer receiver slot")}
       matched:=0
       ast.Inspect(f.Decl.Body,func(n ast.Node)bool{sel,ok:=n.(*ast.SelectorExpr);if !ok||p.SpanNode(sel)!=pl.Span{return true};id,ok:=ast.Unparen(sel.X).(*ast.Ident);selection:=inst.Package.Info.Selections[sel];if ok&&inst.Package.Info.Uses[id]==inst.Signature.Recv()&&selection!=nil&&selection.Kind()==types.FieldVal&&selection.Obj()==field&&len(selection.Index())==1&&selection.Index()[0]==pl.Field[0]&&load.Span==p.SpanNode(sel.X){matched++};return true})
       if matched!=1{return fail("unique exact actual source receiver field selector")}
       pointerReceiverPlaces[slot.ID]=true;pointerReceiverPlaces[d.ID]=true;pointerReceiverPlaces[pl.ID]=true
       pointerReceiverValues[d.Base]=true;pointerReceiverPoints[pt]=true
       for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{for _,place:=range i.Places{if place==pl.ID{if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1{return fail("actual pointer interface field place is read-only")};fieldLoad[pl.ID]++}}}}
       if fieldLoad[pl.ID]!=1{return fail("actual sole original pointer helper interface field load")}
      }
      if len(pointerReceiverValues)==0{return fail("actual nonempty pointer receiver field census")}
      for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
       for _,v:=range i.Inputs{if pointerReceiverValues[v]{return fail("actual opaque pointer receiver sample does not escape into runtime operands")}}
       if pointerReceiverValues[i.Callee]{return fail("actual opaque pointer receiver sample is not callable")}
       for _,pl:=range i.Places{if pl!=0&&int(pl)<len(f.Places)&&f.Places[pl].Kind==IRPlaceDeref&&pointerReceiverPlaces[pl]{return fail("actual projected pointer receiver dereference has no direct by-value use")}}
      };for _,v:=range bb.Term.Inputs{if pointerReceiverValues[v]{return fail("actual opaque pointer receiver sample not returned")}}}
     }
    }
   }
  }
 }
 projectedHandle:=func(t types.Type)bool{return projected!=nil&&t!=nil&&types.Identical(t,types.NewPointer(projected.child))}
 valueType:=func(t types.Type)bool{return t!=nil&&(types.Identical(t,owner)||types.Identical(t,child)||projected!=nil&&types.Identical(t,projected.child))}
 handleType:=func(t types.Type)bool{if t==nil{return false};ptr,ok:=types.Unalias(t).(*types.Pointer);return ok&&valueType(ptr.Elem())}
 cache:=map[types.Type]bool{}
 containsLayout:=func(t types.Type)bool{
  seen:=map[types.Type]bool{};var visit func(types.Type)bool
  visit=func(t types.Type)bool{
   if t==nil{return false}
   switch x:=t.(type){case *types.Tuple:if x==nil{return false};case *types.Signature:if x==nil{return false}}
   t=types.Unalias(t)
   if valueType(t)||projectedHandle(t){return true};if handleType(t)||seen[t]{return false};seen[t]=true
   switch x:=t.(type){
   case *types.Named:for j:=0;j<typedIRArgLen(x.TypeArgs());j++{if visit(x.TypeArgs().At(j)){return true}};return visit(x.Underlying())
   case *types.Pointer:return visit(x.Elem())
   case *types.Array:return visit(x.Elem())
   case *types.Slice:return visit(x.Elem())
   case *types.Map:return visit(x.Key())||visit(x.Elem())
   case *types.Chan:return visit(x.Elem())
   case *types.Struct:for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
   case *types.Tuple:for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
   case *types.Signature:return visit(x.Params())||visit(x.Results())
   case *types.Interface:x.Complete();for j:=0;j<x.NumMethods();j++{if visit(x.Method(j).Type()){return true}};for j:=0;j<x.NumEmbeddeds();j++{if visit(x.EmbeddedType(j)){return true}}
   case *types.TypeParam:return visit(x.Constraint())
   case *types.Union:for j:=0;j<x.Len();j++{if visit(x.Term(j).Type()){return true}}
   }
   return false
  }
  if a,ok:=cache[t];ok{return a};a:=visit(t);cache[t]=a;return a
 }
 typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(scratch.Types){return nil};return scratch.Types[id].Go}
 // Some IR-only range state types have no standalone Go type. Their
 // actual source/key/value constituent types are checked recursively.
 var checkType func(IRTypeID)bool
 checkType=func(id IRTypeID)bool{
  if id==0||int(id)>=len(scratch.Types){return false}
  row:=scratch.Types[id]
  if row.Go!=nil{return !containsLayout(row.Go)}
  if row.Kind==IRTypeRangeState{return checkType(row.RangeSource)&&checkType(row.RangeKey)&&checkType(row.RangeValue)}
  return false
 }
 out:=&typedIROwnedV11EntryIRLayoutReport{Status:"checked_disposable_entry_ir_layout_only",CheckedFrames:[]IRInstanceID{}}
 if combined{out.Status="checked_disposable_combined_ir_layout_only"}
 seen:=map[IRInstanceID]bool{}
 for _,f:=range scratch.Functions{
  if f==nil||f.InitOwner&&!combined||f.Instance==0{return fail("actual disposable entry function")}
  if q.archiveCutObservation.seen[f.Instance]!=""{continue}
  if f.Closure!=0{return fail("closure frame requires its own actual layout and capture proof")}
  if seen[f.Instance]{return fail("duplicate actual lowered generated instance")};seen[f.Instance]=true
  if f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail("actual CFG frame")}
  for _,symbol:=range append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Locals...){
   if symbol==0||int(symbol)>=len(scratch.Symbols)||!checkType(scratch.Symbols[symbol].Type){return fail("generated local/formal by-value resource layout")}
  }
  if f.Receiver!=0{
   if int(f.Receiver)>=len(scratch.Symbols){return fail("generated receiver symbol")}
   id:=scratch.Symbols[f.Receiver].Type
   if !checkType(id)&&!(projected!=nil&&(f==field.frame||getChild!=nil&&f==getChild.frame||getAppend!=nil&&f==getAppend.frame||pointerIR!=nil&&f==pointerIR.frame)&&projectedHandle(typeAt(id))){return fail("generated receiver resource layout")}
  }
  for _,v:=range f.Values[1:]{
   if !checkType(v.Type)&&!(projected!=nil&&projectedHandle(typeAt(v.Type))&&
    (f==guard.frame&&v.ID==guard.Delegate.FieldValue||f==field.frame&&v.ID==field.ReceiverValue||getGuard!=nil&&(f==getGuard.frame&&v.ID==getGuard.Delegate.FieldValue||f==getChild.frame&&v.ID==getChild.Receiver)||getAppend!=nil&&f==getAppend.frame&&appendReceiverValues[v.ID]||pointerIR!=nil&&f==pointerIR.frame&&pointerReceiverValues[v.ID])){
    return fail(fmt.Sprintf("actual generated value %d contains opaque by-value layout",v.ID))}

   out.CheckedValues++
  }
  valueAt:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};return typeAt(f.Values[id].Type)}
  for _,place:=range f.Places[1:]{
   if place.Kind==IRPlaceBlank&&place.Type==0{out.CheckedPlaces++;continue} // discarded result has no storage or invented layout
   if projected!=nil{
    if f==guard.frame&&(place.ID==guard.Load.DerefPlace||place.ID==guard.Load.FieldPlace||place.ID==guard.Delegate.DerefPlace||place.ID==guard.Delegate.FieldPlace){
     // These four concrete places are checked by the same actual
     // full guarded owner CFG proof. No ordinary place renderer is
     // ever used for them in the projected emitted frame.
     out.CheckedPlaces++;continue
    }
    if f==field.frame&&place.ID==childReceiverPlace&&projectedHandle(typeAt(place.Type)){out.CheckedPlaces++;continue}
    if getGuard!=nil&&f==getGuard.frame&&(place.ID==getGuard.Load.DerefPlace||place.ID==getGuard.Load.FieldPlace||place.ID==getGuard.Delegate.DerefPlace||place.ID==getGuard.Delegate.FieldPlace){out.CheckedPlaces++;continue}
    if getChild!=nil&&f==getChild.frame&&place.ID==getReceiverPlace&&projectedHandle(typeAt(place.Type)){out.CheckedPlaces++;continue}
    if getAppend!=nil&&f==getAppend.frame&&appendReceiverPlaces[place.ID]&&projectedHandle(typeAt(place.Type)){out.CheckedPlaces++;continue}
    if pointerIR!=nil&&f==pointerIR.frame&&pointerReceiverPlaces[place.ID]{out.CheckedPlaces++;continue}
   }
   if !checkType(place.Type){return fail(fmt.Sprintf("actual generated place %d contains opaque by-value layout",place.ID))}
   if place.Kind==IRPlaceDeref&&handleType(valueAt(place.Base)){return fail("actual generated dereference of opaque handle")}
   if place.Kind==IRPlaceField||len(place.Field)!=0{
    if handleType(valueAt(place.Base))||valueType(valueAt(place.Base)){return fail("actual generated direct opaque field place")}
    for parent,childID:=place.Parent,place.ID;parent!=0;{
     if int(parent)>=len(f.Places){return fail("actual field parent place identity")}
     prior:=f.Places[parent]
     if prior.ID!=parent||prior.ID>=childID{return fail("invalid actual field parent order")}
     if handleType(typeAt(prior.Type))||valueType(typeAt(prior.Type)){return fail("actual generated opaque parent field place")}
     childID,parent=prior.ID,prior.Parent
    }
   }
   out.CheckedPlaces++
  }
  for _,block:=range f.Blocks[1:]{
   if block.Term.Kind==IRTermInvalid{return fail("actual complete lowered CFG terminator")}
   for j,i:=range block.Instrs{
    allowedProjection:=projected!=nil&&(
     f==guard.frame&&block.ID==guard.Delegate.FieldSample.Block&&j==guard.Delegate.FieldSample.Instruction||
     f==field.frame&&block.ID==childReceiverBlock&&j==childReceiverInstruction||
     getGuard!=nil&&f==getGuard.frame&&block.ID==getGuard.Delegate.FieldSample.Block&&j==getGuard.Delegate.FieldSample.Instruction||
     getChild!=nil&&f==getChild.frame&&block.ID==getReceiverBlock&&j==getReceiverInstruction||getAppend!=nil&&f==getAppend.frame&&appendReceiverPoints[appendPoint{block.ID,j}]||pointerIR!=nil&&f==pointerIR.frame&&pointerReceiverPoints[appendPoint{block.ID,j}])
    if i.Type!=0&&!checkType(i.Type)&&!(allowedProjection&&projectedHandle(typeAt(i.Type))){return fail("actual generated operation type contains opaque by-value layout")}
    if i.Op==IRNew{for _,v:=range i.Results{if handleType(valueAt(v)){return fail("actual generated allocation of opaque owner")}}}
    if len(i.FieldPath)!=0{for _,v:=range i.Inputs{if handleType(valueAt(v))||valueType(valueAt(v)){return fail("actual generated opaque receiver field projection")}}}
    out.CheckedOperations++
   }
  }
  out.CheckedFrames=append(out.CheckedFrames,f.Instance)
 }
 if len(out.CheckedFrames)==0{return fail("actual nonempty lowered generated entry frame roster")}
 sort.Slice(out.CheckedFrames,func(i,j int)bool{return out.CheckedFrames[i]<out.CheckedFrames[j]})
 return out,nil
}
