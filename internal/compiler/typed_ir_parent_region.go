package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "slices"
)

// An ordinary representation region is a property of actual checked
// storage/SSA lifetime and effects, not the spelling of a Go type. Keep
// instructions in their existing CFG order; only select a renderer. Actual
// worker reachability and transport/opaque effects, not an instruction's
// time before or after a launch, determine which reference components need
// the shared representation. Entry-local components may remain ordinary
// throughout the actual command.
type typedIRParentRegion struct{
 p *IRProgram
 entry *IRFunction
 functions map[*IRFunction]bool
 mixed map[*IRFunction]bool
 values map[IRValueID]bool // entry aliases for existing source certificates
 slots map[IRSymbolID]bool
 slotOwners map[IRSymbolID]*IRFunction // nil owner only checked package roots
 places map[IRPlaceID]bool // entry aliases for existing source certificates
 frameValues map[*IRFunction]map[IRValueID]bool
 framePlaces map[*IRFunction]map[IRPlaceID]bool
 globals,blankGlobals,sharedStartup map[IRSymbolID]bool
 census *typedIRRegionGlobalCensus
 sites map[typedIRParentRegionSite]IRInstr
 methodSites map[typedIRParentRegionSite]*IRFunction
 closureSites map[typedIRParentRegionSite]*IRFunction
 closureCaptures map[*IRFunction]typedIRRegionImmediateCaptureReceipt
 captureOwners map[IRSymbolID]*IRFunction
 captureOwnerCounts map[*IRFunction]int
 startupLiterals map[typedIRParentRegionSite]typedIRRegionStartupLiteralSite
 startupWalk *typedIRRegionStartupWalkCensus
 dynamicSites map[typedIRParentRegionSite][]*IRFunction
 ordinaryRecords map[IRTypeID]bool
}
type typedIRParentRegionSite struct{f *IRFunction;b IRBlockID;j int}
func(r *typedIRParentRegion) owns(f *IRFunction)bool{return r!=nil&&r.functions[f]}
func(r *typedIRParentRegion) value(f *IRFunction,id IRValueID)bool{return r!=nil&&r.mixed[f]&&r.frameValues[f][id]}
func(r *typedIRParentRegion) slot(f *IRFunction,id IRSymbolID)bool{return r!=nil&&r.mixed[f]&&r.slots[id]&&(r.slotOwners[id]==f||r.globals[id])}
func(r *typedIRParentRegion) ordinaryCaptureSlot(f *IRFunction,id IRSymbolID)bool{return r!=nil&&f!=nil&&r.captureOwners[id]==f&&r.slot(f,id)}
func(r *typedIRParentRegion) ordinaryCaptureCount(f *IRFunction)int{if r==nil{return 0};return r.captureOwnerCounts[f]}
func(r *typedIRParentRegion) place(f *IRFunction,id IRPlaceID)bool{return r!=nil&&r.mixed[f]&&r.framePlaces[f][id]}
func(r *typedIRParentRegion) globalSlot(id IRSymbolID)bool{return r!=nil&&r.globals[id]}
func(r *typedIRParentRegion) blankGlobal(id IRSymbolID)bool{return r!=nil&&r.blankGlobals[id]}
func(r *typedIRParentRegion) startupShared(id IRSymbolID)bool{return r!=nil&&r.sharedStartup[id]}
func(r *typedIRParentRegion) globalScope()bool{return r!=nil&&r.census!=nil}
func(r *typedIRParentRegion) record(id IRTypeID)bool{return r!=nil&&r.ordinaryRecords[id]}
func(r *typedIRParentRegion) at(f *IRFunction,b IRBlockID,j int,i IRInstr)bool{
 if r==nil||r.p==nil||!r.mixed[f]||r.p.Function(f.Symbol)!=f{return false}
 a,ok:=r.sites[typedIRParentRegionSite{f,b,j}]
 if !ok||a.Op!=i.Op||a.Span!=i.Span||a.Type!=i.Type||a.Symbol!=i.Symbol||a.Callee!=i.Callee||a.Instance!=i.Instance||
 a.Closure!=i.Closure||a.Receiver!=i.Receiver||a.DeclaringReceiver!=i.DeclaringReceiver||a.Spread!=i.Spread||
 a.Ellipsis!=i.Ellipsis||a.Token!=i.Token||a.Index!=i.Index||a.BoundMask!=i.BoundMask||a.SelectDefault!=i.SelectDefault||
 !slices.Equal(a.Inputs,i.Inputs)||!slices.Equal(a.Results,i.Results)||!slices.Equal(a.Places,i.Places)||
 !slices.Equal(a.FieldPath,i.FieldPath)||!slices.Equal(a.SelectCases,i.SelectCases)||!slices.EqualFunc(a.CompositeKeys,i.CompositeKeys,func(x,y []int)bool{return slices.Equal(x,y)}){return false}
 if a.Constant==nil||i.Constant==nil{return a.Constant==i.Constant}
 return a.Constant.Kind()==i.Constant.Kind()&&a.Constant.ExactString()==i.Constant.ExactString()
}
// The independent frozen-global validator may reuse only an exact
// ordinary site, bound to the same actual ordinary method frame. It
// must still prove its own complete root-use/write and worker rosters.
func(r *typedIRParentRegion) immediateMethodTarget(f *IRFunction,b IRBlockID,j int,i IRInstr)*IRFunction{
 if !r.at(f,b,j,i)||i.Op!=IRMethodRef&&(i.Op!=IRCall||i.Callee==0){return nil}
 target:=r.methodSites[typedIRParentRegionSite{f,b,j}]
 if target==nil||!r.owns(target)||r.p.Function(target.Symbol)!=target||target.Receiver==0{return nil}
 return target
}
// The frozen-global validator may recognize only this exact ordinary
// immediate literal site and its completely owned lexical cell roster,
// never an arbitrary closure.
func(r *typedIRParentRegion) immediateClosureTarget(f *IRFunction,b IRBlockID,j int,i IRInstr)*IRFunction{
 if !r.at(f,b,j,i)||i.Op!=IRMakeClosure&&(i.Op!=IRCall||i.Callee==0){return nil}
 target:=r.closureSites[typedIRParentRegionSite{f,b,j}]
 if target==nil||!r.owns(target)||r.p.Function(target.Symbol)!=target||target.Closure==0||target.Receiver!=0||
    len(target.CapturedCells)!=0{return nil}
 capture:=r.closureCaptures[target]
 if len(target.Captures)==0{if capture.owner!=nil{return nil};return target}
 if capture.owner!=f||!slices.Equal(capture.slots,target.Captures)||len(capture.set)!=len(capture.slots){return nil}
 for _,slot:=range capture.slots{if !capture.set[slot]||!r.slot(f,slot){return nil}}
 return target
}
// Dynamic method effects are a complete target set, not a single
// guessed concrete method. Reuse the exact independently ordinary call
// certificate in the frozen-global validator without widening it.
func(r *typedIRParentRegion) dynamicCall(f *IRFunction,b IRBlockID,j int,i IRInstr)bool{
 if i.Op!=IRCallInterface||!r.at(f,b,j,i){return false}
 targets:=r.dynamicSites[typedIRParentRegionSite{f,b,j}]
 if len(targets)==0{return false}
 for _,target:=range targets{if target==nil||!r.owns(target)||r.p.Function(target.Symbol)!=target||target.Receiver==0{return false}}
 return true
}
func typedIRRegionCloneInstruction(i IRInstr)IRInstr{
 i.Inputs=slices.Clone(i.Inputs);i.Results=slices.Clone(i.Results);i.Places=slices.Clone(i.Places)
 i.FieldPath=slices.Clone(i.FieldPath);i.SelectCases=slices.Clone(i.SelectCases)
 keys:=make([][]int,len(i.CompositeKeys));for j,k:=range i.CompositeKeys{keys[j]=slices.Clone(k)};i.CompositeKeys=keys
 return i
}

// Boundary values must have the ordinary and shared value representation
// in common, with no retained alias to storage. Use the actual shared
// value proof and recursively require a value-only shape. Any new shared
// runtime kind still needs an explicit value-shape proof here.
func typedIRRegionCommonValue(t types.Type,sizes types.Sizes,active map[types.Type]bool)bool{
 if t==nil||active[t]||!typedIRSharedCarrierValue(t,sizes,map[types.Type]bool{},false,false){return false}
 active[t]=true;defer delete(active,t)
 switch x:=types.Unalias(t).Underlying().(type){
 case *types.Basic:return true
 case *types.Array:return typedIRRegionCommonValue(x.Elem(),sizes,active)
 case *types.Struct:for j:=0;j<x.NumFields();j++{if !typedIRRegionCommonValue(x.Field(j).Type(),sizes,active){return false}};return true
 case *types.Tuple:for j:=0;j<x.Len();j++{if !typedIRRegionCommonValue(x.At(j).Type(),sizes,active){return false}};return true
 }
 return false
}

// A true actual direct call uses the normalized IR argument signature.
// Variadic packing/spread has already been lowered by the checked common
// frontend to its exact final slice formal, so an ordinary call region
// need not replace or reinterpret that behavior.
func typedIRRegionDirectTarget(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*IRFunction,bool){
 if b==nil||i.Op!=IRCall||i.Callee!=0||i.Symbol==0||i.Instance==0||i.Closure!=0||i.Receiver!=IRReceiverNone||
 i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||len(i.SelectCases)!=0{return nil,false}
 expr,src,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
 if !ok||src==nil||src.Info==nil{return nil,false}
 call:=expr.(*ast.CallExpr)
 if call.Ellipsis.IsValid()!=i.Ellipsis{return nil,false}
 var fn ast.Expr=ast.Unparen(call.Fun)
 switch x:=fn.(type){case *ast.IndexExpr:fn=ast.Unparen(x.X);case *ast.IndexListExpr:fn=ast.Unparen(x.X)}
 ident,ok:=fn.(*ast.Ident);if !ok{return nil,false}
 origin,ok:=src.Info.Uses[ident].(*types.Func);if !ok||origin.Pkg()!=src.Type||origin.Parent()!=src.Type.Scope(){return nil,false}
 ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance!=i.Instance||ref.Closure!=0||ref.DynamicInterface{return nil,false}
 target,inst,ok:=typedIRWorkerLocalGeneratedTarget(b,i,origin)
 if !ok||target.Receiver!=0||target.Package!=f.Package||!typedIRStaticCallableFamilyBody(b,target)||inst.Signature.Recv()!=nil||
 !types.Identical(ref.Signature,inst.Signature)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(b.Program,i.Type),inst.Signature){return nil,false}
 sig:=inst.Signature
 if i.Ellipsis&&!sig.Variadic()||len(i.Inputs)!=sig.Params().Len()||len(i.Results)!=0&&len(i.Results)!=sig.Results().Len(){return nil,false}
 for j,v:=range i.Inputs{t,err:=irInterfaceValueType(b.Program,f,v);if err!=nil||!types.Identical(t,sig.Params().At(j).Type()){return nil,false}}
 for j,v:=range i.Results{t,err:=irInterfaceValueType(b.Program,f,v);if err!=nil||!types.Identical(t,sig.Results().At(j).Type()){return nil,false}}
 return target,true
}

// Ordinary Rust type expansion follows the physical IR type rows. A
// concrete record or interface header has a nominal Rust name, so that
// expansion terminates there; the independently complete reached-type
// walk below also checks every record field as its own root. A named
// map/pointer/slice/array does not itself introduce a Rust nominal shell.
// The recursive-slice provider is separate and excludes shared programs.
func typedIRRegionFiniteRustType(p *IRProgram,id IRTypeID,active,done map[IRTypeID]bool)bool{
 if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return false}
 if done[id]{return true}
 if active[id]{return false}
 active[id]=true;defer delete(active,id)
 t:=p.Types[id]
 check:=func(id IRTypeID)bool{return typedIRRegionFiniteRustType(p,id,active,done)}
 optional:=func(id IRTypeID)bool{return id==0||check(id)}
 ok:=true
 switch t.Kind{
 case IRTypeNamed:ok=check(t.Underlying)
 case IRTypePointer,IRTypeSlice,IRTypeArray,IRTypeChan:ok=check(t.Elem)
 case IRTypeMap:ok=check(t.Key)&&check(t.Elem)
 case IRTypeTuple:
  for _,f:=range t.Fields{if !check(f.Type){ok=false;break}}
 case IRTypeSignature:
  ok=optional(t.Receiver)
  for _,ids:=range [][]IRTypeID{t.Params,t.Results}{for _,id:=range ids{if !check(id){ok=false}}}
 case IRTypeRangeState:ok=check(t.RangeSource)&&optional(t.RangeKey)&&optional(t.RangeValue)
 case IRTypeStruct,IRTypeInterface,IRTypeBasic:
  // Nominal record/header (or leaf scalar) does not expand its payload.
 default:ok=false
 }
 if ok{done[id]=true}
 return ok
}

// Direct channel identity has an ordinary value carrier too. It is not
// a grant to send/receive/close with that representation. The same alias
// component is seeded shared by every actual transport/capture/opaque
// effect and by any worker-visible root. Compound channel-bearing
// pointers/aggregates remain outside this first identity-only profile.
func typedIRRegionChannelShape(t types.Type)(found,valid bool){
 // Track each physical type and ancestry class once. A tuple does
 // not create an aggregate carrier around its direct members, while
 // any record/array/slice/map/pointer ancestor is compound. A reached
 // channel is a header here: its element is not accessed by identity.
 type step struct{typ types.Type;compound bool}
 todo:=[]step{{t,false}};seen:=map[step]bool{}
 for len(todo)>0{
  x:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if x.typ==nil{continue}
  x.typ=types.Unalias(x.typ)
  if seen[x]{continue};seen[x]=true
  switch k:=x.typ.Underlying().(type){
  case *types.Chan:
   found=true
   if x.compound{return true,false}
  case *types.Pointer:todo=append(todo,step{k.Elem(),true})
  case *types.Array:todo=append(todo,step{k.Elem(),true})
  case *types.Slice:todo=append(todo,step{k.Elem(),true})
  case *types.Map:todo=append(todo,step{k.Key(),true},step{k.Elem(),true})
  case *types.Struct:for j:=0;j<k.NumFields();j++{todo=append(todo,step{k.Field(j).Type(),true})}
  case *types.Tuple:for j:=0;j<k.Len();j++{todo=append(todo,step{k.At(j).Type(),x.compound})}
  }
 }
 return found,true
}
// A compound-only comparable array/record of existing channel headers
// has ordinary Go equality semantics if the entire actual component was
// independently proved ordinary. The direct/compound effect fence and
// downstream shared-carrier checks still own every transport.
func typedIRRegionCompoundChannelComparable(t types.Type,active map[types.Type]bool)bool{
 if t==nil||!types.Comparable(t){return false}
 if active==nil{active=map[types.Type]bool{}}
 completed:=map[types.Type]bool{}
 var visit func(types.Type)(bool,bool)
 visit=func(actual types.Type)(bool,bool){
  if actual==nil{return false,true}
  actual=types.Unalias(actual)
  // A partial active-path cycle result must not be cached as a
  // completed property of this nominal type.
  if active[actual]{return false,false}
  if result,ok:=completed[actual];ok{return result,true}
  active[actual]=true;defer delete(active,actual)
  result,complete:=false,true
  switch x:=actual.Underlying().(type){
  case *types.Chan:result=true
  case *types.Array:result,complete=visit(x.Elem())
  case *types.Struct:
   result=true
   for j:=0;j<x.NumFields();j++{
    ok,done:=visit(x.Field(j).Type())
    if !done{complete=false}
    if !ok{result=false;break}
   }
  case *types.Basic:
   switch x.Kind(){case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64,types.String:result=true}
  }
  if complete{completed[actual]=result}
  return result,complete
 }
 result,complete:=visit(t)
 return complete&&result
}
// Channel aggregate BoxBuilder callbacks expand record fields inline.
// Count actual emitted occurrences, not distinct type nodes or runtime
// array lengths. One array emits one loop body; a repeated record field
// expands another callback expression. Both callbacks share this bound.
func typedIRRegionChannelCallbackBudget(t types.Type)bool{
 const combinedLimit=2048
 const depthLimit=64
 type cost struct{nodes,depth int}
 completed:=map[types.Type]cost{}
 active:=map[types.Type]bool{}
 var visit func(types.Type)(cost,bool)
 visit=func(actual types.Type)(cost,bool){
  if actual==nil{return cost{},false};actual=types.Unalias(actual)
  if active[actual]{return cost{},false}
  if row,ok:=completed[actual];ok{return row,true}
  active[actual]=true;defer delete(active,actual)
  row:=cost{1,1}
  add:=func(child types.Type)bool{
   sub,ok:=visit(child)
   if !ok||sub.nodes>combinedLimit/2-row.nodes||sub.depth>=depthLimit{return false}
   row.nodes+=sub.nodes
   if sub.depth+1>row.depth{row.depth=sub.depth+1}
   return true
  }
  switch x:=actual.Underlying().(type){
  case *types.Basic,*types.Chan:
  case *types.Array:if !add(x.Elem()){return cost{},false}
  case *types.Struct:
   for j:=0;j<x.NumFields();j++{f:=x.Field(j);if f.Name()=="_"{continue};if !add(f.Type()){return cost{},false}}
  default:return cost{},false
  }
  completed[actual]=row
  return row,true
 }
 if !typedIRRegionCompoundChannelComparable(t,map[types.Type]bool{}){return false}
 row,ok:=visit(t)
 return ok&&row.nodes<=combinedLimit/2&&row.depth<=depthLimit
}

// Noncomparable slices of direct channel headers only need ordinary
// header-copy boxing and checked comma-ok extraction, never a
// comparable/key callback or a channel transport/projection grant.
func typedIRRegionCompoundChannelSlice(t types.Type)bool{
 if t==nil||types.Comparable(t){return false}
 slice,ok:=types.Unalias(t).Underlying().(*types.Slice);if !ok{return false}
 _,ok=types.Unalias(slice.Elem()).Underlying().(*types.Chan)
 return ok
}
func typedIRRegionCompoundChannelValue(t types.Type)bool{
 hit,valid:=typedIRRegionChannelShape(t)
 return hit&&!valid&&(typedIRRegionCompoundChannelComparable(t,map[types.Type]bool{})||typedIRRegionCompoundChannelSlice(t))
}
func typedIRRegionCompoundChannelInterfaceEffect(p *IRProgram,f *IRFunction,i IRInstr)bool{
 if len(i.Inputs)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].ID!=i.Type{return false}
 src,e:=irInterfaceValueType(p,f,i.Inputs[0]);if e!=nil||src==nil{return false}
 switch i.Op{
 case IRBox:
  if len(i.Results)!=1||!typedIRRegionCompoundChannelValue(src){return false}
  dst,e:=irInterfaceValueType(p,f,i.Results[0]);if e!=nil||dst==nil||!types.Identical(dst,p.Types[i.Type].Go)||!types.AssignableTo(src,dst){return false}
  _,ok:=typedIRRuntimeInterface(dst);return ok
 case IRTypeAssert:
  if len(i.Results)!=2{return false}
  iface,ok:=typedIRRuntimeInterface(src);if !ok{return false}
  dst,e:=irInterfaceValueType(p,f,i.Results[0]);flag,e2:=irInterfaceValueType(p,f,i.Results[1])
  return e==nil&&e2==nil&&dst!=nil&&types.Identical(dst,p.Types[i.Type].Go)&&types.Identical(flag,types.Typ[types.Bool])&&
   typedIRRegionCompoundChannelValue(dst)&&types.AssertableTo(iface,dst)
 }
 return false
}
// A fully ordinary channel box can require the ordinary interface
// representation even when its concrete channel and static interface
// types could individually be carried by the shared runtime. This
// decision only preserves a previously proved region; it never creates
// new ordinary sites or changes shared-carrier eligibility.
func typedIRRegionChannelBoxMaterial(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)bool{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRBox||
    len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].ID!=i.Type{return false}
 src,e:=irInterfaceValueType(p,f,i.Inputs[0]);dst,e2:=irInterfaceValueType(p,f,i.Results[0])
 if e!=nil||e2!=nil||src==nil||dst==nil||!types.Identical(dst,p.Types[i.Type].Go)||!types.AssignableTo(src,dst){return false}
 if _,ok:=types.Unalias(src).Underlying().(*types.Chan);!ok&&!typedIRRegionCompoundChannelInterfaceEffect(p,f,i){return false}
 if _,ok:=typedIRRuntimeInterface(dst);!ok{return false}
 var id IRTypeID
 for j,row:=range p.Types[1:]{if row.Go==nil||!types.Identical(row.Go,src){continue};if id!=0||row.ID!=IRTypeID(j+1){return false};id=row.ID}
 if id==0||!q.boxed[id]{return false}
 count:=0
 for _,d:=range q.dynamic{
  if d==nil{return false}
  if d.ID==id||types.Identical(d.Go,src){
   if d.ID!=id||!types.Identical(d.Go,src)||d.Comparable!=types.Comparable(src)||!d.Comparable&&!typedIRRegionCompoundChannelSlice(src){return false};count++
  }
 }
 return count==1
}
// Taking an address of a local channel-header place observes both the
// compound containing storage and the direct header type. Only this
// exact checked place/pointer operation may remain eligible; it does
// not admit projected channel reads, opaque roots or worker transport.
func typedIRRegionOrdinaryChannelAddress(p *IRProgram,f *IRFunction,i IRInstr)bool{
 if p==nil||f==nil||p.Function(f.Symbol)!=f||i.Op!=IRAddress||len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||i.Symbol!=0||i.Callee!=0||
  i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].ID!=i.Type{return false}
 v,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil||v==nil||!types.Identical(v,p.Types[i.Type].Go){return false}
 ptr,ok:=types.Unalias(v).Underlying().(*types.Pointer);if !ok{return false}
 if _,ok:=types.Unalias(ptr.Elem()).Underlying().(*types.Chan);!ok{return false}
 id:=i.Places[0]
 seen:=map[IRPlaceID]bool{}
 typ:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
 }
 for id!=0{
  if int(id)>=len(f.Places)||seen[id]{return false};seen[id]=true
  pl:=f.Places[id];actual:=typ(pl.Type)
  if pl.ID!=id||actual==nil||pl.Base!=0||pl.Index!=0{return false}
  if id==i.Places[0]&&!types.Identical(actual,ptr.Elem()){return false}
  switch pl.Kind{
  case IRPlaceSymbol:
   if pl.Parent!=0||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||len(pl.Field)!=0{return false}
   row:=p.Symbols[pl.Symbol]
   if row.ID!=pl.Symbol||row.Kind!=IRSymbolVar||row.Type!=pl.Type||row.Global||row.External{return false}
   count:=0
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,slot:=range ids{if slot==pl.Symbol{count++}}}
   return count==1
  case IRPlaceField:
   if pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Symbol!=0||len(pl.Field)!=1{return false}
   parent:=typ(f.Places[pl.Parent].Type);if parent==nil{return false}
   record,ok:=types.Unalias(parent).Underlying().(*types.Struct)
   j:=pl.Field[0]
   if !ok||j<0||j>=record.NumFields()||record.Field(j).Name()=="_"||!types.Identical(record.Field(j).Type(),actual){return false}
   id=pl.Parent
  default:return false
  }
 }
 return false
}
func typedIRRegionOrdinaryEffect(p *IRProgram,f *IRFunction,i IRInstr)bool{
 channel,compound:=false,false
 observe:=func(id IRTypeID)bool{
  if id==0||int(id)>=len(p.Types){return false}
  hit,valid:=typedIRRegionChannelShape(p.Types[id].Go)
  if !valid{compound=true}else{channel=channel||hit}
  return true
 }
 for _,ids:=range [][]IRValueID{i.Inputs,i.Results}{for _,id:=range ids{
  if id==0||int(id)>=len(f.Values)||!observe(f.Values[id].Type){return false}
 }}
 for _,id:=range i.Places{
  if id==0||int(id)>=len(f.Places){return false}
  seen:=map[IRPlaceID]bool{}
  for id!=0{
   if int(id)>=len(f.Places)||seen[id]{return false};seen[id]=true
   pl:=f.Places[id];if pl.Kind!=IRPlaceBlank&&!observe(pl.Type){return false}
   for _,v:=range []IRValueID{pl.Base,pl.Index}{if v!=0&&(int(v)>=len(f.Values)||!observe(f.Values[v].Type)){return false}}
   id=pl.Parent
  }
 }
 if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Kind==IRSymbolVar&&!observe(p.Symbols[i.Symbol].Type){return false}
 // Compound-only values may still use the original ordinary memory
 // carrier (for example a parent-owned slice of channel headers). The
 // new direct identity path does not authorize mixed direct/compound
 // operations. A wholly compound checked box/comma-ok assertion may
 // remain eligible, but the complete component cut still owns it.
 channelAddress:=compound&&channel&&typedIRRegionOrdinaryChannelAddress(p,f,i)
 if compound&&channel&&!channelAddress{return false}
 if compound&&(i.Op==IRBox||i.Op==IRTypeAssert)&&!typedIRRegionCompoundChannelInterfaceEffect(p,f,i){return false}
 if channel{
  switch i.Op{
  case IRDeclare,IRZero,IRLoad,IRStore,IRTuple,IRExtract,IRConvert,IRMake,IRBox,IRTypeAssert,IRIsNil,IRLen,IRCap:
  case IRAddress:if !channelAddress{return false}
  case IRBinary:if i.Token!=token.EQL&&i.Token!=token.NEQ{return false}
  case IRCall:
   if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return false}
   row:=p.Symbols[i.Symbol]
   if row.Kind==IRSymbolBuiltin&&row.Object!=types.Universe.Lookup("len")&&row.Object!=types.Universe.Lookup("cap"){return false}
  default:return false
  }
 }
 switch i.Op{
 case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,IRAddress,
  IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,IRBox,IRRangeInit,IRRangeNext,IRComposite,IRMapLookup,IRDelete,IRClear,IRIsNil:return true
 case IRTypeAssert:return len(i.Results)==2
 case IRCall:
  if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return false}
  row:=p.Symbols[i.Symbol]
  if row.Kind==IRSymbolFunc{return true} // exact target is separately rejoined
  if row.Kind!=IRSymbolBuiltin||row.Object==nil||types.Universe.Lookup(row.Object.Name())!=row.Object{return false}
  switch row.Object.Name(){case "print","println","panic","len","cap","min","max","real","imag","complex":return true}
 }
 return false
}

// Two-state CFG reachability: a loop/reentry seen after any launch is
// never classified as a uniquely pre-launch path. No motion, speculation,
// source line ordering or assumption that one block has one execution.
func typedIRRegionBeforeLaunch(f *IRFunction)(map[typedIRParentRegionSite]bool,bool){
 if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
 type step struct{b IRBlockID;after bool}
 todo:=[]step{{f.Entry,false}};seen:=map[step]bool{};before,after:=map[typedIRParentRegionSite]bool{},map[typedIRParentRegionSite]bool{}
 launches:=0
 for len(todo)>0{
  st:=todo[len(todo)-1];todo=todo[:len(todo)-1];if seen[st]{continue};seen[st]=true
  if st.b==0||int(st.b)>=len(f.Blocks)||f.Blocks[st.b].ID!=st.b{return nil,false}
  block:=f.Blocks[st.b];post:=st.after
  for j,i:=range block.Instrs{
   key:=typedIRParentRegionSite{f,block.ID,j}
   if i.Op==IRGo||i.Op==IRGoClosure{
    launches++;post=true
   }
   if post{after[key]=true}else{before[key]=true}
  }
  switch block.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil,false}
  for _,dst:=range block.Term.Targets{todo=append(todo,step{dst,post})}
 }
 if launches==0{return nil,false}
 for k:=range after{delete(before,k)}
 return before,true
}

// Reach only actual entry control-flow. Revisit of a loop after a launch
// does not itself create a transport edge; reference components below are
// conservatively joined across all reachable and unreachable physical uses.
func typedIRRegionReachable(f *IRFunction)(map[typedIRParentRegionSite]bool,bool){
 if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil,false}
 todo:=[]IRBlockID{f.Entry};seen:=map[IRBlockID]bool{};sites:=map[typedIRParentRegionSite]bool{}
 for len(todo)>0{
  id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
  if seen[id]{continue};seen[id]=true
  if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil,false}
  b:=f.Blocks[id]
  for j:=range b.Instrs{sites[typedIRParentRegionSite{f,id,j}]=true}
  switch b.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil,false}
  todo=append(todo,b.Term.Targets...)
 }
 return sites,true
}

// Match the actual memoryRecordModule declaration identity: a named
// record is emitted under its own original type ID, not the interned
// unnamed underlying struct. Follow its actual resolved fields directly.
// Other existing type dependencies keep their prior conservative walk.
func typedIRRegionTypeDependencies(p *IRProgram,id IRTypeID)([]IRTypeID,bool){
 if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil,false}
 t:=p.Types[id]
 if t.Kind==IRTypeNamed&&t.Go!=nil{
  if _,record:=types.Unalias(t.Go).Underlying().(*types.Struct);record{
   shape:=t
   for steps:=0;shape.Kind==IRTypeNamed;steps++{
    if steps>=len(p.Types)||shape.Underlying==0||int(shape.Underlying)>=len(p.Types)||p.Types[shape.Underlying].ID!=shape.Underlying{return nil,false}
    shape=p.Types[shape.Underlying]
   }
   if shape.Kind!=IRTypeStruct{return nil,false}
   deps:=make([]IRTypeID,0,len(shape.Fields))
   for _,f:=range shape.Fields{deps=append(deps,f.Type)}
   return deps,true
  }
 }
 deps:=[]IRTypeID{t.Underlying,t.Elem,t.Key,t.Receiver,t.RangeSource,t.RangeKey,t.RangeValue}
 deps=append(deps,t.Params...);deps=append(deps,t.Results...)
 for _,f:=range t.Fields{deps=append(deps,f.Type)}
 return deps,true
}
// A Rust record declaration has one representation across the entire
// generated command. Conflicting *shared-compatible* record types
// monotonically seed only their containing ordinary components shared.
// Re-run the complete existing cut; never union partial proof authority.
func typedIRRegionBlockedTypeClosure(p *IRProgram,records map[IRTypeID]bool)(map[IRTypeID]bool,bool){
 blocked:=map[IRTypeID]bool{}
 if len(records)==0{return blocked,true}
 if p==nil||len(p.Types)==0{return nil,false}
 reverse:=map[IRTypeID][]IRTypeID{}
 for j,t:=range p.Types[1:]{
  id:=IRTypeID(j+1);if t.ID!=id{return nil,false}
  deps,ok:=typedIRRegionTypeDependencies(p,id);if !ok{return nil,false}
  for _,d:=range deps{
   if d==0{continue}
   if int(d)>=len(p.Types)||p.Types[d].ID!=d{return nil,false}
   reverse[d]=append(reverse[d],id)
  }
 }
 queue:=[]IRTypeID{}
 for id:=range records{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil,false}
  blocked[id]=true;queue=append(queue,id)
 }
 for at:=0;at<len(queue);at++{for _,parent:=range reverse[queue[at]]{if !blocked[parent]{blocked[parent]=true;queue=append(queue,parent)}}}
 return blocked,true
}
func prepareTypedIRParentRegion(p *IRProgram,q *typedIRInterfacePlanner,empty bool)*typedIRParentRegion{
 records:=map[IRTypeID]bool{}
 evidence:=&typedIRRegionMethodEvidence{}
 for{
  before:=len(records)
  candidate:=prepareTypedIRParentRegionCandidateWithMethods(p,q,empty,records,evidence)
  if candidate!=nil||len(records)==before{return candidate}
 }
}
func prepareTypedIRParentRegionCandidate(p *IRProgram,q *typedIRInterfacePlanner,empty bool,records map[IRTypeID]bool)*typedIRParentRegion{
 return prepareTypedIRParentRegionCandidateWithMethods(p,q,empty,records,nil)
}
func prepareTypedIRParentRegionCandidateWithMethods(p *IRProgram,q *typedIRInterfacePlanner,empty bool,records map[IRTypeID]bool,evidence *typedIRRegionMethodEvidence)*typedIRParentRegion{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
 p.Entry==0||len(p.Packages)!=2||p.checkSourceSnapshot()!=nil||records==nil{return nil}
 blocked,ok:=typedIRRegionBlockedTypeClosure(p,records);if !ok{return nil}
 b:=q.familyBindings;entry:=p.Function(p.Entry)
 if entry==nil||entry.Package!=1||entry.InitOwner||entry.Receiver!=0||entry.Body==nil||!typedIRParentEqualityProof(p,q,entry){return nil}
 src:=p.SourcePackage(1);if src==nil||src.Type==nil||src.Info==nil||!src.Type.Complete()||len(src.Type.Imports())!=0{return nil}
 if evidence==nil{evidence=&typedIRRegionMethodEvidence{}}
 var globals *typedIRRegionGlobalCensus
 var startup *typedIRRegionStartupReceipt
 hasGlobal:=len(p.Packages[1].Globals)+len(p.Packages[1].InitOrder)+len(p.Packages[1].InitFuncs)!=0
 for _,s:=range p.Symbols[1:]{if s.Kind==IRSymbolVar&&(s.Global||s.External){hasGlobal=true}}
 if hasGlobal{
  var ok bool;startup,ok=evidence.resolveStartup(b);if !ok||!startup.matches(p,b){return nil}
  globals,ok=typedIRRegionGlobalRootsWithStartup(p,src,startup,b);if !ok{return nil}
 }
 mixed:=map[*IRFunction]bool{entry:true}
 if globals!=nil&&globals.init!=nil{
  if !typedIRParentEqualityProof(p,q,globals.init){return nil}
  mixed[globals.init]=true
 }
 reachable:=map[typedIRParentRegionSite]bool{}
 for f:=range mixed{actual,ok:=typedIRRegionReachable(f);if !ok{return nil};for k:=range actual{reachable[k]=true}}
 calls:=map[typedIRParentRegionSite][]*IRFunction{};out:=map[*IRFunction][]*IRFunction{}
 methodEdges,methodTargets,closures,ok:=evidence.resolveWithClosures(b)
 if !ok||closures==nil||closures.bindings!=b{return nil}
 dynamic,ok:=evidence.resolveDynamic(b,q)
 if !ok{return nil}
 ordinaryEffect:=func(site typedIRParentRegionSite,i IRInstr)bool{
  if methodEdges[site]!=nil||closures.edges[site]!=nil{return true}
  if i.Op==IRCallInterface&&len(dynamic.edges[site])!=0{return true}
  return typedIRRegionOrdinaryEffect(p,site.f,i)
 }
 recordEdges:=func(site typedIRParentRegionSite,targets []*IRFunction){
  calls[site]=targets;out[site.f]=append(out[site.f],targets...)
 }
 var parentRoots,workerRoots []*IRFunction
 if globals!=nil{for f:=range globals.explicit{parentRoots=append(parentRoots,f)}}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=1||f.InitOwner&&(!mixed[f]||globals==nil||globals.init!=f)||
     !f.InitOwner&&(f.Decl==nil&&f.Closure==0||f.Body==nil)||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0{return nil}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   site:=typedIRParentRegionSite{f,block.ID,j}
   if targets:=dynamic.edges[site];len(targets)!=0{
    if i.Op!=IRCallInterface&&i.Op!=IRBox{return nil}
    recordEdges(site,targets)
    if mixed[f]{parentRoots=append(parentRoots,targets...)}
    continue
   }
   switch i.Op{
   case IRGo,IRGoClosure:
    if f!=entry{return nil}
    if i.Op==IRGo&&verifyTypedIRGoInstruction(p,f,i)!=nil||i.Op==IRGoClosure&&verifyTypedIRGoClosureBinding(b,f,i,true)!=nil{return nil}
    target:=p.Function(i.Symbol);if target==nil||target==entry{return nil};workerRoots=append(workerRoots,target)
   case IRCall,IRMethodRef,IRMakeClosure:
    // A proved formation and actual invocation share the exact
    // callable SSA component, and both depend on the independently
    // ordinary target. A separate checked immediate closure certificate
    // is the only additional admitted closure origin.
    target:=methodEdges[site]
    if closureTarget:=closures.edges[site];closureTarget!=nil{
     if target!=nil{return nil};target=closureTarget
    }
    if target==nil{
     if i.Op!=IRCall||i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil}
     if p.Symbols[i.Symbol].Kind==IRSymbolBuiltin{continue}
     var ok bool;target,ok=typedIRRegionDirectTarget(b,f,i);if !ok{return nil}
    }
    recordEdges(site,[]*IRFunction{target})
    if mixed[f]{parentRoots=append(parentRoots,target)}
   // Unknown, retained, dynamic or deferred callable effects cannot
   // hide an alias to ordinary state across a worker boundary.
   case IRGoIndirect,IRGoMethod,IRCallInterface,IRFuncRef,IRRangeFuncCall,IRDefer,IRManualInvoke,IRManualInit,IRManualLocalResourceInvoke,IRNativeReceiverGuard:return nil
   }
  }}
 }
 if !typedIRRetainedMultiFormalInvocationsNonrecursive(p,calls,closures){return nil}
 reach:=func(roots []*IRFunction)map[*IRFunction]bool{
  seen:=map[*IRFunction]bool{};todo:=append([]*IRFunction(nil),roots...)
  for len(todo)>0{f:=todo[len(todo)-1];todo=todo[:len(todo)-1];if !seen[f]{seen[f]=true;todo=append(todo,out[f]...)}}
  return seen
 }
 if len(workerRoots)==0{return nil}
 parent,worker:=reach(parentRoots),reach(workerRoots)
 ordinary:=map[*IRFunction]bool{}
 frameBlocked:=func(f *IRFunction)bool{
  if blocked[f.Signature]{return true}
  if f.Receiver!=0{if int(f.Receiver)>=len(p.Symbols)||blocked[p.Symbols[f.Receiver].Type]{return true}}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if id==0||int(id)>=len(p.Symbols)||blocked[p.Symbols[id].Type]{return true}}}
  for _,v:=range f.Values[1:]{if blocked[v.Type]{return true}}
  for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceBlank&&blocked[pl.Type]{return true}}
  for _,body:=range f.Blocks[1:]{for _,i:=range body.Instrs{if blocked[i.Type]{return true}}}
  return false
 }
 for f:=range parent{
  // Only an independently certified immediate literal may acquire
  // ordinary lexical capture parameters, never another captured frame.
  if mixed[f]||worker[f]||f.Receiver!=0&&!methodTargets[f]&&!dynamic.targets[f]||f.Closure!=0&&!closures.targets[f]||
     !typedIRStaticCallableFamilyBody(b,f)||!closures.capturesTarget(f)||!typedIRParentEqualityProof(p,q,f)||frameBlocked(f){continue}
  good:=true;for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{if !ordinaryEffect(typedIRParentRegionSite{f,block.ID,j},i){good=false}}}
  if good{ordinary[f]=true}
 }
 // Actual direct-call global effects are conservatively joined at each
 // mixed-frame callsite, including every transitive resolved helper.
 funcGlobals:=map[*IRFunction]map[IRSymbolID]bool{}
 if globals!=nil{
  for _,f:=range p.Functions{funcGlobals[f]=map[IRSymbolID]bool{};for id:=range globals.uses[f]{funcGlobals[f][id]=true}}
  for changed:=true;changed;{
   changed=false
   for f,targets:=range out{for _,target:=range targets{for id:=range funcGlobals[target]{if !funcGlobals[f][id]{funcGlobals[f][id]=true;changed=true}}}}
  }
 }
 sameValue:=func(id IRTypeID)bool{
  return id!=0&&int(id)<len(p.Types)&&typedIRRegionCommonValue(p.Types[id].Go,p.GoSizes,map[types.Type]bool{})
 }
 // Reference-dependent SSA values and actual addressable roots form
 // representation components. Plain by-value SSA results are not a
 // storage edge: their checked physical type is identical in both paths.
 valueNodes:=map[*IRFunction]map[IRValueID]int{};slotNode:=map[IRSymbolID]int{};slotOwners:=map[IRSymbolID]*IRFunction{};placeNodes:=map[*IRFunction]map[IRPlaceID]int{};n:=0
 validValue:=func(f *IRFunction,id IRValueID)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&p.Types[f.Values[id].Type].ID==f.Values[id].Type}
 validPlace:=func(f *IRFunction,id IRPlaceID)bool{return id!=0&&int(id)<len(f.Places)&&f.Places[id].ID==id}
 if globals!=nil{for id:=range globals.roots{n++;slotNode[id]=n}}
 for f:=range mixed{
  valueNode:=map[IRValueID]int{};placeNode:=map[IRPlaceID]int{};valueNodes[f]=valueNode;placeNodes[f]=placeNode
  for j,v:=range f.Values[1:]{if v.ID!=IRValueID(j+1)||!validValue(f,v.ID){return nil};if !sameValue(v.Type){n++;valueNode[v.ID]=n}}
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range ids{
   if id==0||int(id)>=len(p.Symbols)||slotNode[id]!=0{return nil}
   sy:=p.Symbols[id];if sy.ID!=id||sy.Kind!=IRSymbolVar||sy.Global||sy.External||sy.Type==0||int(sy.Type)>=len(p.Types)||p.Types[sy.Type].ID!=sy.Type{return nil};n++;slotNode[id]=n;slotOwners[id]=f
  }}
  for j,pl:=range f.Places[1:]{if pl.ID!=IRPlaceID(j+1)||!validPlace(f,pl.ID){return nil};if pl.Kind!=IRPlaceBlank{if pl.Type==0||int(pl.Type)>=len(p.Types)||p.Types[pl.Type].ID!=pl.Type{return nil};n++;placeNode[pl.ID]=n}}
 }
 if n==0{return nil}
 slotInFrame:=func(f *IRFunction,id IRSymbolID)bool{
  if slotNode[id]==0{return false}
  if slotOwners[id]!=nil{return slotOwners[id]==f}
  return globals!=nil&&globals.roots[id]!=nil
 }
 par:=make([]int,n+1);rank:=make([]int,n+1);for j:=range par{par[j]=j}
 find:=func(x int)int{for par[x]!=x{par[x]=par[par[x]];x=par[x]};return x}
 join:=func(a,b int){if a==0||b==0{return};a=find(a);b=find(b);if a==b{return};if rank[a]<rank[b]{a,b=b,a};par[b]=a;if rank[a]==rank[b]{rank[a]++}}
 bySite:=map[typedIRParentRegionSite][]int{};ins:=map[typedIRParentRegionSite]IRInstr{}
 for f:=range mixed{
  valueNode,placeNode:=valueNodes[f],placeNodes[f]
  for _,pl:=range f.Places[1:]{
   a:=placeNode[pl.ID];if a==0{continue}
   if pl.Symbol!=0{if !slotInFrame(f,pl.Symbol){return nil};join(a,slotNode[pl.Symbol])}
   if pl.Parent!=0{if placeNode[pl.Parent]==0{return nil};join(a,placeNode[pl.Parent])}
   if pl.Base!=0&&!validValue(f,pl.Base)||pl.Index!=0&&!validValue(f,pl.Index){return nil}
   join(a,valueNode[pl.Base]);join(a,valueNode[pl.Index])
  }
  produced:=map[IRValueID]int{}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   site:=typedIRParentRegionSite{f,block.ID,j};ins[site]=i
   var ids []int;add:=func(x int){if x!=0{ids=append(ids,x)}}
   for _,v:=range i.Inputs{if !validValue(f,v){return nil};add(valueNode[v])}
   for _,v:=range i.Results{if !validValue(f,v){return nil};add(valueNode[v]);produced[v]++}
   for _,v:=range i.Places{if !validPlace(f,v){return nil};add(placeNode[v])}
   if i.Symbol!=0{
    if int(i.Symbol)>=len(p.Symbols){return nil}
    if p.Symbols[i.Symbol].Kind==IRSymbolVar&&!slotInFrame(f,i.Symbol){return nil}
    add(slotNode[i.Symbol])
   }
   if i.Callee!=0&&!validValue(f,i.Callee){return nil};add(valueNode[i.Callee])
   for _,caseRow:=range i.SelectCases{
    if !validValue(f,caseRow.Channel)||caseRow.ChannelType!=f.Values[caseRow.Channel].Type||caseRow.Send!=0&&!validValue(f,caseRow.Send){return nil}
    add(valueNode[caseRow.Channel]);add(valueNode[caseRow.Send])
   }
   for _,target:=range calls[site]{for id:=range funcGlobals[target]{add(slotNode[id])}}
   if len(ids)>0{for _,id:=range ids[1:]{join(ids[0],id)}}
   bySite[site]=ids
  }}
  for _,v:=range f.Values[1:]{if produced[v.ID]!=1{return nil}}
 }
 // Each ordinary parent-only direct helper call and its physical site must
 // agree on both sides of a reference ABI. Recompute shared component seeds
 // for actual transport/opaque effects and any target with a mixed callsite
 // or an excluded target; finite monotone cut, independent of launch time.
 var shared map[int]bool
 var ordinarySites map[typedIRParentRegionSite]bool
 for {
  changed:=false
  for site,targets:=range calls{for _,target:=range targets{
   if ordinary[site.f]&&!ordinary[target]{delete(ordinary,site.f);changed=true}
   // A demoted helper may have an incoming shared reference ABI to
   // an otherwise ordinary callee. Propagate that cut in the reverse
   // direction as well. Entry sites are checked against their actual
   // storage components below; other non-ordinary callers have only
   // the common-value ABI available for a local-carrier target.
   if !mixed[site.f]&&!ordinary[site.f]&&ordinary[target]{
    // A bound-method constructor or dynamic box/call uses the
    // ordinary callable/interface carrier and hidden receiver. Never
    // admit a shared caller merely for common visible argument values.
    common:=target.Receiver==0&&target.Closure==0
    for _,ids:=range [][]IRSymbolID{target.Params,target.Results}{for _,id:=range ids{
     if id==0||int(id)>=len(p.Symbols)||!sameValue(p.Symbols[id].Type){common=false}
    }}
    if !common{delete(ordinary,target);changed=true}
   }
  }}
  if changed{continue}
  shared=map[int]bool{};ordinarySites=map[typedIRParentRegionSite]bool{}
  mark:=func(i int){if i!=0{shared[find(i)]=true}}
  for id,node:=range slotNode{if blocked[p.Symbols[id].Type]{mark(node)}}
  for f:=range mixed{
   for id,node:=range valueNodes[f]{if blocked[f.Values[id].Type]{mark(node)}}
   for id,node:=range placeNodes[f]{if blocked[f.Places[id].Type]{mark(node)}}
  }
  for _,f:=range p.Functions{
   // The formation's actual captured Places already join the lexical
   // slots with the sole callable component. Only a completely
   // authenticated private roster may omit the old unconditional
   // shared seed; a demoted target re-marks its cells on every retry.
   for _,id:=range f.Captures{if !ordinary[f]||!closures.capturedBy(f,id){mark(slotNode[id])}}
   for _,id:=range f.CapturedCells{if closures.captureOwners[id]!=f{mark(slotNode[id])}}
  }
  for f:=range mixed{
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results}{for _,id:=range ids{mark(slotNode[id])}}
   for _,block:=range f.Blocks[1:]{for _,id:=range block.Term.Inputs{if !validValue(f,id){return nil};mark(valueNodes[f][id])}}
  }
  if globals!=nil{for _,f:=range p.Functions{if !mixed[f]&&!ordinary[f]{for id:=range globals.uses[f]{mark(slotNode[id])}}}}
  eligible:=func(site typedIRParentRegionSite,i IRInstr)bool{
   if !reachable[site]||blocked[i.Type]||!ordinaryEffect(site,i){return false}
   for _,target:=range calls[site]{if !ordinary[target]{return false}}
   return true
  }
  for site,i:=range ins{if !eligible(site,i){for _,id:=range bySite[site]{mark(id)}}}
  for site,i:=range ins{
   if !eligible(site,i){continue}
   good:=true;for _,id:=range bySite[site]{if shared[find(id)]{good=false;break}}
   if good{ordinarySites[site]=true}
  }
  for site,targets:=range calls{if mixed[site.f]&&!ordinarySites[site]{for _,target:=range targets{if ordinary[target]{delete(ordinary,target);changed=true}}}}
  if globals!=nil{for f:=range ordinary{for id:=range funcGlobals[f]{if shared[find(slotNode[id])]{delete(ordinary,f);changed=true;break}}}}
  if !changed{break}
 }
 // An explicit method-expression header has no hidden receiver.
 // The verified sole call supplies its real receiver and joins its
 // actual value/place component with the callable. Require both
 // exact expression and invocation to survive the ordinary cut and
 // the original method target to remain independently ordinary.
 // Do not grant this new receipt to a worker or shared carrier.
 explicit:=map[*IRFunction]map[IRValueID]*IRFunction{}
 ordinaryMethodSite:=func(site typedIRParentRegionSite,target *IRFunction)bool{
  if !ordinary[target]{return false}
  if mixed[site.f]{return ordinarySites[site]}
  return ordinary[site.f]
 }
 for site,target:=range methodEdges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if i.Op!=IRMethodRef||i.Receiver!=IRReceiverExplicit{continue}
  if !ordinaryMethodSite(site,target)||len(i.Results)!=1{return nil}
  if explicit[site.f]==nil{explicit[site.f]=map[IRValueID]*IRFunction{}}
  if explicit[site.f][i.Results[0]]!=nil{return nil}
  explicit[site.f][i.Results[0]]=target
 }
 for site,target:=range methodEdges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if i.Op!=IRCall||i.Callee==0{continue}
  row:=explicit[site.f]
  if selected:=row[i.Callee];selected!=nil{
   if selected!=target||!ordinaryMethodSite(site,target){return nil}
   delete(row,i.Callee)
  }
 }
 for _,row:=range explicit{if len(row)!=0{return nil}}
 // Each complete checked closure receipt has one formation and its
 // exact actual invocation(s). Every such site, the original lexical
 // body and each authenticated captured cell must independently
 // survive the ordinary cut; no common visible argument layout grants
 // callable authority. Retained no-environment slots have the separate
 // declaration/store/load ownership fence below.
 for site,target:=range closures.edges{
  if !ordinaryMethodSite(site,target)||target.Closure==0||!closures.capturesTarget(target){return nil}
  if capture:=closures.captures[target];capture.owner!=nil{
   // A foreign certified terminal is an invocation of this
   // actual private literal, not a capture storage owner. The mixed
   // original entry and its exact selected nonshared slots remain
   // independently fixed; no other foreign effect site gains access.
   if !mixed[capture.owner]||capture.owner!=site.f&&!closures.exactCapturedFormalTerminal(site,target){return nil}
   for _,id:=range capture.slots{if slotOwners[id]!=capture.owner||slotNode[id]==0||shared[find(slotNode[id])]{return nil}}
  }
 }
 // The independent early startup proof merely fences reachable worker
 // and opaque effects. Only now may its exact literal sites acquire
 // final ordinary ownership, including ordinary declared startup helpers.
 if startup!=nil{
  for site,receipt:=range startup.sites{
   target:=receipt.target
   if target==nil||closures.edges[site]!=target||!ordinaryMethodSite(site,target)||!ordinary[site.f]||mixed[site.f]||
      !typedIRRegionStartupSiteActual(p,site,receipt){return nil}
  }
 }
 // Independently consume immutable local storage custody, not just
 // constructor/call effect edges. Literal receipts are keyed by
 // actual closure target, and copied bound-method receipts by their
 // distinct formation so separate samples of one target cannot mix.
 var retainedStorage []*typedIRRetainedLocalCallableReceipt
 for target,receipt:=range closures.retained{
  if receipt==nil||receipt.method||receipt.target!=target{return nil}
  if receipt.transfer!=nil&&(target==nil||target.Closure==0||len(target.Captures)+len(target.CapturedCells)!=0){return nil}
  retainedStorage=append(retainedStorage,receipt)
 }
 for site,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||!receipt.method||receipt.owner!=site.f||receipt.formation!=(typedIRStaticCallablePosition{site.b,site.j})||
     (len(receipt.storage)<2&&receipt.transfer==nil)||methodEdges[site]!=receipt.target{return nil}
  retainedStorage=append(retainedStorage,receipt)
 }
 ownedCallableSlots:=map[IRSymbolID]bool{}
 formalGroups:=map[*typedIRRetainedFormalTransferGroup]map[typedIRParentRegionSite]bool{}
 physicalCallableSite:=func(f *IRFunction,pos typedIRStaticCallablePosition)(IRInstr,bool){
  if f==nil||pos.block==0||int(pos.block)>=len(f.Blocks)||f.Blocks[pos.block].ID!=pos.block||
     pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){return IRInstr{},false}
  return f.Blocks[pos.block].Instrs[pos.index],true
 }
 // Rejoin each independently checked real direct helper transfer and
 // its immutable formal graph once the actual ordinary cut is known.
 // A direct literal formation is an SSA operand, not a local load.
 consumeFormal:=func(owner,target *IRFunction,edge *typedIRRetainedFormalTransfer,method,fromLocal bool,sites []typedIRParentRegionSite)bool{
  if owner==nil||target==nil||edge==nil||edge.caller!=owner||edge.helper==nil||
     edge.helper==owner||edge.helper==target||edge.group==nil||edge.graph==nil||
     edge.group.helper!=edge.helper||edge.group.target!=target||edge.group.graph!=edge.graph||
     edge.group.formal!=edge.formal||edge.group.argument!=edge.argument||len(edge.group.incoming)==0||
     edge.graph.transfer!=nil||len(edge.graph.storage)==0||len(edge.graph.calls)==0||
     len(edge.graph.calls)!=len(edge.graph.loads)||len(sites)!=len(edge.graph.calls)||
     mixed[edge.helper]||!ordinary[edge.helper]||!ordinary[target]{return false}
  if !method&&(target.Closure==0||len(target.CapturedCells)!=0||
     len(edge.group.incoming)!=1||edge.argument!=0||edge.capturedLiteral!=(len(target.Captures)!=0)){return false}
  if edge.capturedLiteral{
   receipt:=closures.directLiteralFormals[target]
   capture:=closures.captures[target]
   if method||fromLocal||!edge.directLiteral||!edge.helperMethod||!mixed[owner]||
      receipt==nil||!receipt.captured||receipt.transfer!=edge||receipt.owner!=owner||capture.owner!=owner||
      !closures.capturesTarget(target)||len(capture.slots)==0{return false}
  }
   // This is the real direct helper edge, independently ordinary.
   // The transferred function value retains its original target only
   // at actual terminal invocations inside the private helper.
   helper:=edge.helper;graph:=edge.graph
   site:=typedIRParentRegionSite{owner,edge.call.block,edge.call.index}
   direct:=calls[site]
   load,loadOK:=physicalCallableSite(owner,edge.load);call,callOK:=physicalCallableSite(owner,edge.call)
   if !loadOK||!callOK||len(load.Results)!=1||call.Op!=IRCall||
      edge.argument<0||edge.argument>=len(call.Inputs)||call.Inputs[edge.argument]!=load.Results[0]||
      len(direct)!=1||direct[0]!=helper||closures.edges[site]!=nil||
      !ordinaryMethodSite(site,helper)||edge.formal==0||edge.argument>=len(helper.Params)||helper.Params[edge.argument]!=edge.formal{return false}
   reference:=typedIRParentRegionSite{owner,edge.reference.block,edge.reference.index}
   if edge.helperMethod{
    ctor,ok:=physicalCallableSite(owner,edge.reference)
    if method||fromLocal||!edge.directLiteral||!ok||helper.Receiver==0||
       ctor.Op!=IRMethodRef||ctor.Symbol!=helper.Symbol||len(ctor.Results)!=1||len(ctor.Inputs)!=1||
       call.Callee!=ctor.Results[0]||call.Symbol!=0||methodEdges[reference]!=helper||methodEdges[site]!=helper||
       closures.edges[reference]!=nil||!ordinaryMethodSite(reference,helper){return false}
   }else if reference!=site||call.Callee!=0||call.Symbol!=helper.Symbol||methodEdges[site]!=nil{return false}
   if edge.directLiteral{
    if method||fromLocal||load.Op!=IRMakeClosure||load.Symbol!=target.Symbol||load.Closure!=target.Closure||
       len(load.Inputs)!=0||len(load.Places)!=len(target.Captures)||closures.edges[typedIRParentRegionSite{owner,edge.load.block,edge.load.index}]!=target{return false}
    node:=valueNodes[owner][load.Results[0]]
    if mixed[owner]&&(node==0||shared[find(node)]){return false}
    if edge.capturedLiteral{
     capture:=closures.captures[target]
     for k,slot:=range capture.slots{
      place:=load.Places[k]
      if place==0||int(place)>=len(owner.Places)||slotNode[slot]==0||slotOwners[slot]!=owner||
         placeNodes[owner][place]==0||shared[find(slotNode[slot])]||shared[find(placeNodes[owner][place])]{return false}
      pl:=owner.Places[place]
      if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
         !closures.capturedBy(target,slot){return false}
     }
    }
   }else if edge.capturedLiteral||!fromLocal||load.Op!=IRLoad{return false}
   group:=edge.group
   if group.incoming[reference]!=edge||group.helperMethod!=edge.helperMethod{return false}
   incoming:=formalGroups[group]
   if incoming==nil{
    // Shared helper storage is one checked physical graph, even
    // when distinct sampled caller values reach that same formal.
    // Consume that graph exactly once and still rejoin every real
    // incoming call independently above and below.
    incoming=map[typedIRParentRegionSite]bool{}
    formalGroups[group]=incoming
    helperSeen:=map[IRSymbolID]map[typedIRStaticCallablePosition]bool{}
    for k,row:=range graph.storage{
     if row.slot==0||ownedCallableSlots[row.slot]||len(row.loads)==0{return false}
     if k==0{
      zero:=typedIRStaticCallablePosition{}
      if !row.formal||row.slot!=edge.formal||row.from!=0||row.sample!=zero||row.declaration!=zero||row.store!=zero{return false}
     }else{
      if row.formal||row.from==0||!helperSeen[row.from][row.sample]{return false}
      decl,ok:=physicalCallableSite(helper,row.declaration)
      store,storeOK:=physicalCallableSite(helper,row.store)
      if !ok||!storeOK||decl.Op!=IRDeclare||decl.Symbol!=row.slot||store.Op!=IRStore||len(store.Places)!=1||
         store.Places[0]==0||int(store.Places[0])>=len(helper.Places)||helper.Places[store.Places[0]].Symbol!=row.slot||
         !ordinaryMethodSite(typedIRParentRegionSite{helper,row.declaration.block,row.declaration.index},target)||
         !ordinaryMethodSite(typedIRParentRegionSite{helper,row.store.block,row.store.index},target){return false}
     }
     ownedCallableSlots[row.slot]=true
     loads:=map[typedIRStaticCallablePosition]bool{}
     for _,pos:=range row.loads{
      i,ok:=physicalCallableSite(helper,pos)
      if loads[pos]||!ok||i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1||i.Places[0]==0||
         int(i.Places[0])>=len(helper.Places)||helper.Places[i.Places[0]].Symbol!=row.slot||
         !ordinaryMethodSite(typedIRParentRegionSite{helper,pos.block,pos.index},target){return false}
      loads[pos]=true
     }
     helperSeen[row.slot]=loads
    }
   }
   if incoming[reference]{return false};incoming[reference]=true
   for k,pos:=range graph.calls{
    site:=typedIRParentRegionSite{helper,pos.block,pos.index}
    call,ok:=physicalCallableSite(helper,pos);load,loadOK:=physicalCallableSite(helper,graph.loads[k])
    if sites[k]!=site||!ordinaryMethodSite(site,target)||
       !ok||!loadOK||call.Op!=IRCall||call.Callee==0||load.Op!=IRLoad||len(load.Results)!=1||call.Callee!=load.Results[0]{return false}
    if method{
     if methodEdges[site]!=target||closures.invocations[site]!=nil{return false}
    }else if closures.invocations[site]!=target||closures.edges[site]!=target||methodEdges[site]!=nil||
      edge.capturedLiteral&&!closures.exactCapturedFormalTerminal(site,target){return false}
   }
  return true
 }
 for _,receipt:=range retainedStorage{
  owner,target:=receipt.owner,receipt.target
  if owner==nil||target==nil||!ordinary[target]||receipt.slot==0||
     len(receipt.loads)!=len(receipt.calls)||len(receipt.storage)==0{return nil}
  helperCalls:=0
  if edge:=receipt.transfer;edge!=nil{
   group:=edge.group
   if edge.caller!=owner||edge.helper==nil||edge.helper==owner||edge.helper==target||
      group==nil||group.graph==nil||group.helper!=edge.helper||group.target!=target||group.graph!=edge.graph||
      group.formal!=edge.formal||group.argument!=edge.argument||len(group.incoming)==0||
      edge.graph.transfer!=nil||len(edge.graph.storage)==0||len(edge.graph.calls)==0||
      len(edge.graph.calls)!=len(edge.graph.loads)||mixed[edge.helper]||!ordinary[edge.helper]{return nil}
   if !receipt.method&&(target.Closure==0||len(target.Captures)+len(target.CapturedCells)!=0||
      closures.retained[target]!=receipt||len(group.incoming)!=1||edge.argument!=0){return nil}
   helperCalls=len(edge.graph.calls)
  }
  if len(receipt.calls)+helperCalls==0||len(receipt.sites)!=len(receipt.calls)+helperCalls+1{return nil}
  formation:=typedIRParentRegionSite{owner,receipt.formation.block,receipt.formation.index}
  if receipt.sites[0]!=formation||!ordinaryMethodSite(formation,target){return nil}
  if receipt.method{if methodEdges[formation]!=target{return nil}}else if closures.edges[formation]!=target{return nil}
  seen:=map[IRSymbolID]map[typedIRStaticCallablePosition]bool{}
  for k,row:=range receipt.storage{
   if row.slot==0||row.formal||ownedCallableSlots[row.slot]||len(row.loads)==0{return nil}
   if k==0{
    if row.slot!=receipt.slot||row.from!=0||row.sample!=receipt.formation||row.declaration!=receipt.declaration||row.store!=receipt.store{return nil}
   }else if row.from==0||!seen[row.from][row.sample]{return nil}
   ownedCallableSlots[row.slot]=true
   if mixed[owner]&&(slotOwners[row.slot]!=owner||slotNode[row.slot]==0||shared[find(slotNode[row.slot])]){return nil}
   for _,pos:=range append([]typedIRStaticCallablePosition{row.declaration,row.store},row.loads...){
    if !ordinaryMethodSite(typedIRParentRegionSite{owner,pos.block,pos.index},target){return nil}
   }
   loads:=map[typedIRStaticCallablePosition]bool{}
   for _,pos:=range row.loads{if loads[pos]{return nil};loads[pos]=true}
   seen[row.slot]=loads
  }
  for k,pos:=range receipt.calls{
   site:=typedIRParentRegionSite{owner,pos.block,pos.index}
   if receipt.sites[k+1]!=site||!ordinaryMethodSite(site,target){return nil}
   if receipt.method{if methodEdges[site]!=target{return nil}}else if closures.invocations[site]!=target{return nil}
  }
  if edge:=receipt.transfer;edge!=nil{
   fromLocal:=false
   for _,loads:=range seen{if loads[edge.load]{fromLocal=true}}
   if edge.directLiteral||!consumeFormal(owner,target,edge,receipt.method,fromLocal,receipt.sites[1+len(receipt.calls):]){return nil}
  }
 }
 // The exact direct literal source receipt has no local storage row.
 // Its real checked constructor and direct operand must independently
 // survive the ordinary cut before the shared helper formal graph.
 for target,receipt:=range closures.directLiteralFormals{
  if receipt==nil||receipt.target!=target||receipt.owner==nil||target==nil||target.Closure==0||
     len(target.CapturedCells)!=0||receipt.captured!=(len(target.Captures)!=0)||closures.retained[target]!=nil||
     receipt.transfer==nil||!receipt.transfer.directLiteral||receipt.transfer.capturedLiteral!=receipt.captured||
     receipt.transfer.load!=receipt.formation||
     len(receipt.sites)==0{return nil}
  owner:=receipt.owner;formation:=typedIRParentRegionSite{owner,receipt.formation.block,receipt.formation.index}
  if receipt.sites[0]!=formation||closures.edges[formation]!=target||closures.invocations[formation]!=nil||
     methodEdges[formation]!=nil||!ordinaryMethodSite(formation,target){return nil}
  if !consumeFormal(owner,target,receipt.transfer,false,false,receipt.sites[1:]){return nil}
 }
 // Every certified formal group retains all actual independently
 // ordinary incoming sample sites, not just one surviving caller.
 for group,incoming:=range formalGroups{
  if group==nil||len(incoming)!=len(group.incoming){return nil}
  for site:=range group.incoming{if !incoming[site]{return nil}}
 }
 // The ordinary BoxBuilder emits every demanded adapter for a concrete
 // dynamic descriptor, not only targets seen at a later call. All
 // actual demand-bearing box/call sites and every attached target must
 // survive the same complete ownership fixed point. A shared-compatible
 // nominal tag cannot escape this proof via a shared header instead.
 for site,targets:=range dynamic.edges{
  if mixed[site.f]{if !ordinarySites[site]{return nil}}else if !ordinary[site.f]{return nil}
  for _,target:=range targets{if !ordinary[target]{return nil}}
 }
 r:=&typedIRParentRegion{p:p,entry:entry,functions:ordinary,mixed:mixed,slots:map[IRSymbolID]bool{},slotOwners:slotOwners,frameValues:map[*IRFunction]map[IRValueID]bool{},framePlaces:map[*IRFunction]map[IRPlaceID]bool{},
 globals:map[IRSymbolID]bool{},blankGlobals:map[IRSymbolID]bool{},sharedStartup:map[IRSymbolID]bool{},census:globals,
 sites:map[typedIRParentRegionSite]IRInstr{},methodSites:map[typedIRParentRegionSite]*IRFunction{},closureSites:map[typedIRParentRegionSite]*IRFunction{},
 closureCaptures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},captureOwners:map[IRSymbolID]*IRFunction{},captureOwnerCounts:map[*IRFunction]int{},startupLiterals:map[typedIRParentRegionSite]typedIRRegionStartupLiteralSite{},dynamicSites:map[typedIRParentRegionSite][]*IRFunction{},ordinaryRecords:map[IRTypeID]bool{}}
 // Local unused roots do not create a new grant. Package storage exists
 // even before its first load, so the independently complete package
 // census also seeds each root not connected to a shared effect.
 chosen:=map[int]bool{};for site:=range ordinarySites{for _,id:=range bySite[site]{chosen[find(id)]=true}}
 if globals!=nil{
  for id:=range globals.roots{chosen[find(slotNode[id])]=true}
  for id:=range globals.blank{r.blankGlobals[id]=true}
 }
 owns:=func(id int)bool{return id!=0&&chosen[find(id)]&&!shared[find(id)]}
 material:=false
 for f:=range mixed{
  r.frameValues[f]=map[IRValueID]bool{};r.framePlaces[f]=map[IRPlaceID]bool{}
  for id,node:=range valueNodes[f]{if owns(node){r.frameValues[f][id]=true;t:=p.Types[f.Values[id].Type].Go;if !typedIRSharedCarrierValue(t,p.GoSizes,map[types.Type]bool{},false,empty){material=true}}}
  for id,node:=range placeNodes[f]{if owns(node){r.framePlaces[f][id]=true}}
 }
 r.values=r.frameValues[entry];r.places=r.framePlaces[entry]
 for id,node:=range slotNode{
  if owns(node){
   r.slots[id]=true;t:=p.Types[p.Symbols[id].Type].Go
   if !sameValue(p.Symbols[id].Type)&&!typedIRSharedCarrierValue(t,p.GoSizes,map[types.Type]bool{},true,empty){material=true}
   if globals!=nil&&globals.roots[id]!=nil{r.globals[id]=true;material=true}
  }else if globals!=nil&&globals.roots[id]!=nil{
   // The existing frozen per-launch proof remains the only shared
   // global provider. Never turn a parent alias into shared mutable
   // package memory by widening its representation here.
   if _,_,ok:=typedIRWorkerPlainGlobal(p,globals.roots[id].Type());!ok{return nil}
   if globals.startupRoot[id]{r.sharedStartup[id]=true}
  }
 }
 for target,capture:=range closures.captures{
  if !r.owns(target)||capture.owner==nil||!closures.capturesTarget(target){return nil}
  set:=map[IRSymbolID]bool{}
  for _,id:=range capture.slots{
   if !r.slot(capture.owner,id)||r.captureOwners[id]!=nil&&r.captureOwners[id]!=capture.owner{return nil}
   if r.captureOwners[id]==nil{r.captureOwnerCounts[capture.owner]++}
   r.captureOwners[id]=capture.owner;set[id]=true
  }
  r.closureCaptures[target]=typedIRRegionImmediateCaptureReceipt{owner:capture.owner,slots:slices.Clone(capture.slots),set:set}
 }
 if startup!=nil{
  r.startupWalk=startup.walk
  for site,receipt:=range startup.sites{
   if !r.owns(site.f)||!r.owns(receipt.target)||!typedIRRegionStartupSiteActual(p,site,receipt){return nil}
   r.startupLiterals[site]=typedIRRegionStartupLiteralSite{instruction:typedIRRegionCloneInstruction(receipt.instruction),target:receipt.target}
  }
 }
 for site:=range ordinarySites{
  i:=ins[site];r.sites[site]=typedIRRegionCloneInstruction(i)
  if target:=methodEdges[site];target!=nil{if !r.owns(target){return nil};r.methodSites[site]=target}
  if target:=closures.edges[site];target!=nil{if !r.owns(target){return nil};r.closureSites[site]=target}
  if targets:=dynamic.edges[site];len(targets)!=0{r.dynamicSites[site]=slices.Clone(targets)}
  if typedIRRegionChannelBoxMaterial(p,q,site.f,i){material=true}
 }
 // Rejoin each actual ordinary storage row after the complete mixed
 // partition is fixed. A copy load/store stays a real data operation,
 // never a fabricated invocation of the shared original target.
 for _,receipt:=range retainedStorage{
  owner,target:=receipt.owner,receipt.target
  if !r.owns(target){return nil}
  // The helper, its formal and local storage must remain in the
  // wholly ordinary frame. A mixed caller additionally rejoins the
  // actual direct transfer and value after the representation cut.
  if edge:=receipt.transfer;edge!=nil{
   if !r.owns(edge.helper)||r.mixed[edge.helper]{return nil}
   if mixed[owner]{
    call,ok:=physicalCallableSite(owner,edge.call);load,loadOK:=physicalCallableSite(owner,edge.load)
    if !ok||!loadOK||!r.at(owner,edge.call.block,edge.call.index,call)||!r.at(owner,edge.load.block,edge.load.index,load)||
       edge.argument<0||edge.argument>=len(call.Inputs)||len(load.Results)!=1||
       call.Inputs[edge.argument]!=load.Results[0]||!r.value(owner,call.Inputs[edge.argument]){return nil}
   }
  }
  if !mixed[owner]{if !r.owns(owner){return nil};continue}
  actual:=func(pos typedIRStaticCallablePosition)(IRInstr,bool){
   i,ok:=ins[typedIRParentRegionSite{owner,pos.block,pos.index}]
   return i,ok&&r.at(owner,pos.block,pos.index,i)
  }
  exactTarget:=func(pos typedIRStaticCallablePosition,i IRInstr)bool{
   if receipt.method{return r.immediateMethodTarget(owner,pos.block,pos.index,i)==target}
   return r.immediateClosureTarget(owner,pos.block,pos.index,i)==target
  }
  form,ok:=actual(receipt.formation)
  if !ok||len(form.Results)!=1||!r.value(owner,form.Results[0])||!exactTarget(receipt.formation,form)||
     receipt.method&&form.Op!=IRMethodRef||!receipt.method&&form.Op!=IRMakeClosure{return nil}
  for _,row:=range receipt.storage{
   if !r.slot(owner,row.slot){return nil}
   declare,ok:=actual(row.declaration)
   if !ok||declare.Op!=IRDeclare||declare.Symbol!=row.slot{return nil}
   whole:=func(id IRPlaceID)bool{
    return id!=0&&int(id)<len(owner.Places)&&owner.Places[id].Kind==IRPlaceSymbol&&
     owner.Places[id].Symbol==row.slot&&r.place(owner,id)
   }
   store,ok:=actual(row.store)
   if !ok||store.Op!=IRStore||len(store.Inputs)!=1||len(store.Places)!=1||!r.value(owner,store.Inputs[0])||!whole(store.Places[0]){return nil}
   for _,pos:=range row.loads{
    i,ok:=actual(pos)
    if !ok||i.Op!=IRLoad||len(i.Results)!=1||!r.value(owner,i.Results[0])||len(i.Places)!=1||!whole(i.Places[0]){return nil}
   }
  }
  for _,pos:=range receipt.calls{
   i,ok:=actual(pos)
   if !ok||i.Op!=IRCall||i.Callee==0||!r.value(owner,i.Callee)||!exactTarget(pos,i){return nil}
  }
 }
 // The directly transferred literal has no slot to rejoin. Check
 // its actual formation value and distinct real direct helper call
 // against the final mixed representation, just as for local origins.
 for target,receipt:=range closures.directLiteralFormals{
  owner,edge:=receipt.owner,receipt.transfer
  if !r.owns(target)||edge==nil||!edge.directLiteral||edge.capturedLiteral!=receipt.captured||
     !r.owns(edge.helper)||r.mixed[edge.helper]{return nil}
  if !mixed[owner]{if receipt.captured||!r.owns(owner){return nil};continue}
  form,ok:=physicalCallableSite(owner,receipt.formation)
  call,callOK:=physicalCallableSite(owner,edge.call)
  if !ok||!callOK||form.Op!=IRMakeClosure||len(form.Results)!=1||
     !r.at(owner,receipt.formation.block,receipt.formation.index,form)||!r.value(owner,form.Results[0])||
     r.immediateClosureTarget(owner,receipt.formation.block,receipt.formation.index,form)!=target||
     call.Op!=IRCall||!r.at(owner,edge.call.block,edge.call.index,call)||edge.argument<0||edge.argument>=len(call.Inputs)||
     call.Inputs[edge.argument]!=form.Results[0]||!r.value(owner,call.Inputs[edge.argument]){return nil}
  if receipt.captured{
   capture:=r.closureCaptures[target]
   if capture.owner!=owner||len(form.Places)!=len(capture.slots)||len(capture.slots)==0{return nil}
   for k,slot:=range capture.slots{
    place:=form.Places[k]
    if !r.ordinaryCaptureSlot(owner,slot)||!r.place(owner,place)||place==0||int(place)>=len(owner.Places)||
       owner.Places[place].Symbol!=slot||!capture.set[slot]{return nil}
   }
  }
  if edge.helperMethod{
   method,ok:=physicalCallableSite(owner,edge.reference)
   if !ok||method.Op!=IRMethodRef||method.Symbol!=edge.helper.Symbol||len(method.Results)!=1||len(method.Inputs)!=1||
      call.Callee!=method.Results[0]||call.Symbol!=0||
      !r.at(owner,edge.reference.block,edge.reference.index,method)||
      !r.value(owner,method.Results[0])||!r.value(owner,method.Inputs[0])||
      r.immediateMethodTarget(owner,edge.reference.block,edge.reference.index,method)!=edge.helper||
      r.immediateMethodTarget(owner,edge.call.block,edge.call.index,call)!=edge.helper{return nil}
  }else if call.Callee!=0||call.Symbol!=edge.helper.Symbol{return nil}
 }
 for f:=range ordinary{
  for _,ids:=range [][]IRSymbolID{f.Params,f.Results}{for _,id:=range ids{if !sameValue(p.Symbols[id].Type){material=true}}}
  for _,id:=range f.Locals{if !typedIRSharedCarrierValue(p.Types[p.Symbols[id].Type].Go,p.GoSizes,map[types.Type]bool{},true,empty){material=true}}
  for _,v:=range f.Values[1:]{if !typedIRSharedCarrierValue(p.Types[v.Type].Go,p.GoSizes,map[types.Type]bool{},false,empty){material=true}}
  for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceBlank&&!typedIRSharedCarrierValue(p.Types[pl.Type].Go,p.GoSizes,map[types.Type]bool{},true,empty){material=true}}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if typedIRRegionChannelBoxMaterial(p,q,f,i){material=true}}}
 }
 if !material{return nil}
 // Record declarations are shared compiler artifacts. Follow the actual
 // reached type closure on each side. An ordinary-only record can use the
 // existing ordinary record definition. A conflicting shared-compatible
 // record is demoted by exact type ancestry and reruns the full solver;
 // an unshared conflicting record still refuses the whole candidate.
 typesUsed:=map[IRTypeID]uint8{}
 walkOK:=true
 var walk func(IRTypeID,uint8)
 walk=func(id IRTypeID,side uint8){
  if id==0||typesUsed[id]&side!=0{return}
  deps,ok:=typedIRRegionTypeDependencies(p,id);if !ok{walkOK=false;return}
  typesUsed[id]|=side
  for _,next:=range deps{walk(next,side)}
 }
 for _,f:=range p.Functions{
  side:=uint8(2);if ordinary[f]{side=1}
  if !mixed[f]{
   walk(f.Signature,side)
   if f.Receiver!=0{walk(p.Symbols[f.Receiver].Type,side)}
   for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{walk(p.Symbols[id].Type,side)}}
   for _,v:=range f.Values[1:]{walk(v.Type,side)};for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceBlank{walk(pl.Type,side)}}
   continue
  }
  for _,id:=range f.Locals{side:=uint8(2);if r.slot(f,id){side=1};walk(p.Symbols[id].Type,side)}
  for _,v:=range f.Values[1:]{side:=uint8(2);if r.value(f,v.ID){side=1}else if sameValue(v.Type){side=3};walk(v.Type,side)}
  for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceBlank{side:=uint8(2);if r.place(f,pl.ID){side=1};walk(pl.Type,side)}}
 }
 if globals!=nil{for id:=range globals.roots{side:=uint8(2);if r.globalSlot(id){side=1};walk(p.Symbols[id].Type,side)}}
 if !walkOK{return nil}
 finite:=map[IRTypeID]bool{}
 conflicts:=map[IRTypeID]bool{}
 for id,side:=range typesUsed{
  if side&1!=0&&!typedIRRegionFiniteRustType(p,id,map[IRTypeID]bool{},finite){return nil}
  t:=p.Types[id];shape:=t
  for steps:=0;shape.Kind==IRTypeNamed&&shape.Underlying!=0&&int(shape.Underlying)<len(p.Types);steps++{if steps>=len(p.Types){return nil};shape=p.Types[shape.Underlying]}
  if shape.Kind!=IRTypeStruct{continue}
  if side==1{r.ordinaryRecords[id]=true}else if side==3&&!sameValue(id){
   if records[id]||!typedIRSharedCarrierValue(t.Go,p.GoSizes,map[types.Type]bool{},true,empty){return nil}
   conflicts[id]=true
  }
 }
 if len(conflicts)!=0{for id:=range conflicts{records[id]=true};return nil}
 return r
}

// Reuse the ordinary emitter's type/effect rules, forcing addressable
// Place cells for this exact site inside the otherwise shared entry frame.
func(e irRustEmitter) parentOrdinaryRegion()irRustEmitter{
 if e.sharedPointers!=nil{e.regionProof=e.sharedPointers.region}
 e.sharedPointers=nil;e.frozenArrays=nil;e.parentHeader=false;e.ordinaryRegion=true;return e
}
