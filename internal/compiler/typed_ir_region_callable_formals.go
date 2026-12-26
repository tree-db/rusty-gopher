package compiler

import (
 "go/ast"
 "go/types"
)

// A direct generated helper can receive an original checked concrete
// method value without consulting the visible function signature for
// its origin. Keep the exact transfer/whole-formal ownership witnesses
// separate from its real method-effect edges. The independently
// complete ordinary cut must later retain every such witness.
type typedIRRegionCallableFormalEvidence struct{
 edges map[typedIRParentRegionSite]*IRFunction
 targets map[*IRFunction]bool
 required map[typedIRParentRegionSite]*IRFunction
 helpers map[*IRFunction]IRSymbolID
}
type typedIRRegionCallableFormalSample struct{
 formation,transfer typedIRParentRegionSite
 helper,target *IRFunction
 argument int
 sig *types.Signature
}
type typedIRRegionCallableFormalFamily struct{
 helper,target *IRFunction
 argument int
 sig *types.Signature
 incoming map[typedIRParentRegionSite]typedIRRegionCallableFormalSample
}
type typedIRRegionCallableFormalRole struct{
 owner *IRFunction
 params int
 prohibited bool
}

// This receipt accepts only a sole sampled concrete MethodRef used as
// the exact argument of a checked direct generated target. It records
// the actual argument position, not an inferred function-typed formal.
func proveTypedIRRegionCallableFormalSample(b *typedIRInstanceBindings,x *typedIRRetainedMethodFrame,ctor IRInstr,position typedIRStaticCallablePosition)(typedIRRegionCallableFormalSample,bool){
 fail:=func()(typedIRRegionCallableFormalSample,bool){return typedIRRegionCallableFormalSample{},false}
 if b==nil||x==nil||x.index==nil||!typedIRCheckedMethodInstructionShape(ctor)||len(ctor.SelectCases)!=0||ctor.SelectDefault{return fail()}
 p,index:=b.Program,x.index
 if !index.matches(b,index.f){return fail()}
 f:=index.f;v:=ctor.Results[0]
 if !index.instructionAt(position,ctor)||index.definitions[v]!=1||index.positions[v]!=position||
    x.nonInput[v]||len(x.inputUses[v])!=1||!index.base.uses[v].forbidden||index.base.uses[v].calls!=0{return fail()}
 transferPos:=x.inputUses[v][0]
 transfer,ok:=x.instruction(transferPos)
 if !ok||transfer.Op!=IRCall||transfer.Callee!=0||transfer.Symbol==0||transfer.Ellipsis||
    transfer.SelectDefault||!x.dominates(position,transferPos){return fail()}
 helper,ok:=typedIRRegionDirectTargetWithLookup(b,f,transfer,index.base.sourceLookup)
 if !ok||helper==nil||helper==f||helper.InitOwner||helper.Symbol==p.Entry||
    helper.Decl==nil||helper.Body==nil||helper.Receiver!=0||helper.Closure!=0||len(helper.Captures)+len(helper.CapturedCells)!=0{return fail()}
 argument:=-1
 for k,id:=range transfer.Inputs{if id==v{if argument>=0{return fail()};argument=k}}
 if argument<0||argument>=len(helper.Params){return fail()}
 call,source,parent,ok:=index.base.sourceLookup(transfer.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=index.base.source||parent==nil{return fail()}
 ce:=call.(*ast.CallExpr)
 if len(ce.Args)!=len(transfer.Inputs)||argument>=len(ce.Args){return fail()}
 sel,ok:=ast.Unparen(ce.Args[argument]).(*ast.SelectorExpr)
 if !ok||p.SpanNode(sel)!=ctor.Span{return fail()}
 ref,ok:=b.Graph.Resolve(f.Instance,sel)
 if !ok||ref.DynamicInterface||ref.Signature==nil{return fail()}
 target,sig,e:=typedIRWorkerLocalMethodWithLookups(b,f,ctor,index.base.sourceLookup,index.base.resultLookup)
 if e!=nil||target==nil||sig==nil||sig.Variadic()||target.Package!=f.Package||target.Receiver==0||
    int(target.Receiver)>=len(p.Symbols)||target.Closure!=0||len(target.Captures)+len(target.CapturedCells)!=0||
    !typedIRStaticCallableFamilyBody(b,target)||!types.Identical(ref.Signature,sig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig)||
    !typedIRRegionImmediateMethodData(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type))||
    !typedIRStaticCallableMethodFormation(b,f,target,source,parent,sel,ref,ctor,position,index.definitions,x.dominates,index){return fail()}
 for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{for j:=0;j<tuple.Len();j++{
  if !typedIRRegionImmediateMethodData(tuple.At(j).Type()){return fail()}
 }}
 sourceType:=source.Info.TypeOf(sel)
 if sourceType==nil{return fail()}
 actual,e:=b.Graph.ActualType(f.Instance,sourceType)
 if e!=nil||!typedIRMethodSiteIdentical(actual,sig){return fail()}
 // Other actual argument values must already exist, including any CFG
 // evaluation between the sampled receiver and this direct transfer.
 for _,id:=range transfer.Inputs{if index.definitions[id]!=1||!x.dominates(index.positions[id],transferPos){return fail()}}
 for _,id:=range transfer.Results{if index.definitions[id]!=1||index.positions[id]!=transferPos{return fail()}}
 return typedIRRegionCallableFormalSample{
  formation:typedIRParentRegionSite{f,position.block,position.index},
  transfer:typedIRParentRegionSite{f,transferPos.block,transferPos.index},helper:helper,target:target,argument:argument,sig:sig},true
}

// The helper has exactly one callable formal, no other callable/interface/
// channel ABI, no capture or rebind of that formal, and each complete
// whole formal load is used solely by its own checked indirect call.
// The actual original target is established separately by every
// incoming transfer; this census cannot create one from a signature.
func typedIRRegionCallableFormalCalls(b *typedIRInstanceBindings,x *typedIRRetainedMethodFrame,family *typedIRRegionCallableFormalFamily,roles map[IRSymbolID]typedIRRegionCallableFormalRole)(IRSymbolID,[]typedIRParentRegionSite,[]typedIRParentRegionSite,bool){
 fail:=func()(IRSymbolID,[]typedIRParentRegionSite,[]typedIRParentRegionSite,bool){return 0,nil,nil,false}
 if b==nil||x==nil||x.index==nil||family==nil||family.sig==nil||family.helper!=x.index.f||family.target==nil{return fail()}
 index,p,f:=x.index,b.Program,family.helper
 if !index.matches(b,f)||f.Decl==nil||f.Decl.Type==nil||f.Decl.Type.Params==nil||
    f.Receiver!=0||f.Closure!=0||f.InitOwner||len(f.Captures)+len(f.CapturedCells)!=0{return fail()}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Signature==nil||inst.Signature.Recv()!=nil||inst.Signature.Variadic()||
    len(f.Params)!=inst.Signature.Params().Len()||len(f.Results)!=inst.Signature.Results().Len()||
    family.argument<0||family.argument>=len(f.Params){return fail()}
 sig:=inst.Signature
 for j:=0;j<sig.Params().Len();j++{
  if j==family.argument{if !typedIRMethodSiteIdentical(sig.Params().At(j).Type(),family.sig){return fail()}
  }else if !typedIRRegionImmediateMethodData(sig.Params().At(j).Type()){return fail()}
 }
 for j:=0;j<sig.Results().Len();j++{if !typedIRRegionImmediateMethodData(sig.Results().At(j).Type()){return fail()}}
 slot:=f.Params[family.argument]
 if slot==0||int(slot)>=len(p.Symbols){return fail()}
 sy:=p.Symbols[slot];role,row:=roles[slot],x.census.rows[slot]
 if sy.ID!=slot||sy.Kind!=IRSymbolVar||sy.Global||sy.External||role.owner!=f||role.params!=1||role.prohibited||
    !row.prohibited||row.locals!=0||row.physical!=f||row.foreign||
    len(x.symbolEffects[slot])!=0||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sy.Type),family.sig){return fail()}
 object,ok:=sy.Object.(*types.Var)
 if !ok||object==nil||b.locals[f.Instance][object]!=slot||len(x.declarations[object])!=0{return fail()}
 source:=index.base.source
 actual,e:=b.Graph.ActualType(f.Instance,object.Type())
 if e!=nil||!typedIRMethodSiteIdentical(actual,family.sig){return fail()}
 formalDecls,paramIndex:=0,0
 for _,field:=range f.Decl.Type.Params.List{
  if len(field.Names)==0{if paramIndex==family.argument{return fail()};paramIndex++;continue}
  for _,id:=range field.Names{
   if source.Info.Defs[id]==object{if paramIndex!=family.argument{return fail()};formalDecls++
   }else if paramIndex==family.argument{return fail()}
   paramIndex++
  }
 }
 if formalDecls!=1||paramIndex!=len(f.Params){return fail()}
 seen:=map[*ast.Ident]bool{}
 calls,loads:=[]typedIRParentRegionSite{},[]typedIRParentRegionSite{}
 for _,id:=range x.roots[slot]{
  if id==0||int(id)>=len(f.Places)||x.projected[id]||len(x.placeUses[id])!=1{return fail()}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=sy.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail()}
  at:=x.placeUses[id][0];op,ok:=x.instruction(at)
  if !ok||op.Op!=IRLoad||op.Type!=sy.Type||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||
     len(op.Places)!=1||op.Places[0]!=id||len(op.Inputs)!=0||len(op.Results)!=1{return fail()}
  v:=op.Results[0]
  if index.definitions[v]!=1||index.positions[v]!=at||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),family.sig){return fail()}
  use:=index.base.uses[v];call:=use.consumer;invocation:=typedIRStaticCallablePosition{use.block,use.index}
  if use.forbidden||use.calls!=1||call.Op!=IRCall||call.Callee!=v||len(call.SelectCases)!=0||call.SelectDefault||
     !x.dominates(at,invocation)||!index.instructionAt(invocation,call)||call.Ellipsis||
     len(call.Inputs)!=family.sig.Params().Len()||(len(call.Results)!=0&&len(call.Results)!=family.sig.Results().Len()){return fail()}
  callSig,e:=typedIRWorkerLocalIndirectWithLookups(b,f,call,index.base.sourceLookup,index.producer)
  if e!=nil||callSig==nil||!types.Identical(callSig,family.sig){return fail()}
  for _,arg:=range call.Inputs{if index.definitions[arg]!=1||!x.dominates(index.positions[arg],invocation){return fail()}}
  for _,res:=range call.Results{if index.definitions[res]!=1||index.positions[res]!=invocation{return fail()}}
  expr,owner,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=source{return fail()}
  ident,ok:=ast.Unparen(expr.(*ast.CallExpr).Fun).(*ast.Ident)
  if !ok||seen[ident]||source.Info.Uses[ident]!=object||p.SpanNode(ident)!=op.Span||pl.Span!=op.Span{return fail()}
  seen[ident]=true
  loads=append(loads,typedIRParentRegionSite{f,at.block,at.index})
  calls=append(calls,typedIRParentRegionSite{f,invocation.block,invocation.index})
 }
 uses:=x.census.checkedUses(source,object)
 if len(calls)==0||len(uses)!=len(seen){return fail()}
 for _,id:=range uses{if !seen[id]{return fail()}}
 return slot,calls,loads,true
}

// All physical incoming helper edges must rejoin exact independently
// sampled constructors of the very same concrete method target. Never
// merge by signature, transport the header, accept a forwarded local,
// or create a fake effect edge for a formal load. One transaction reuses
// the existing immutable frame/producer/source/CFG census.
func prepareTypedIRRegionCallableFormals(b *typedIRInstanceBindings,getIndex func(*IRFunction)*typedIRStaticCallableIndex,getFrame func(*IRFunction)*typedIRRetainedMethodFrame)(*typedIRRegionCallableFormalEvidence,bool){
 if b==nil||b.Program==nil||b.Graph==nil||getIndex==nil||getFrame==nil{return nil,false}
 p:=b.Program
 out:=&typedIRRegionCallableFormalEvidence{edges:map[typedIRParentRegionSite]*IRFunction{},targets:map[*IRFunction]bool{},required:map[typedIRParentRegionSite]*IRFunction{},helpers:map[*IRFunction]IRSymbolID{}}
 families:=map[*IRFunction]*typedIRRegionCallableFormalFamily{}
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,ctor:=range block.Instrs{
  if ctor.Op!=IRMethodRef||len(ctor.Results)!=1{continue}
  index:=getIndex(f)
  if index==nil||!index.base.uses[ctor.Results[0]].forbidden{continue}
  frame:=getFrame(f)
  if frame==nil{return nil,false}
  v:=ctor.Results[0]
  if frame.nonInput[v]||len(frame.inputUses[v])!=1{continue}
  transfer,ok:=frame.instruction(frame.inputUses[v][0])
  if !ok||transfer.Op!=IRCall||transfer.Callee!=0||transfer.Symbol==0||p.Function(transfer.Symbol)==nil{continue}
  sample,ok:=proveTypedIRRegionCallableFormalSample(b,frame,ctor,typedIRStaticCallablePosition{block.ID,j})
  if !ok{return nil,false}
  family:=families[sample.helper]
  if family==nil{
   family=&typedIRRegionCallableFormalFamily{helper:sample.helper,target:sample.target,argument:sample.argument,sig:sample.sig,incoming:map[typedIRParentRegionSite]typedIRRegionCallableFormalSample{}}
   families[sample.helper]=family
  }
  if family.target!=sample.target||family.argument!=sample.argument||!types.Identical(family.sig,sample.sig)||family.incoming[sample.transfer].target!=nil{return nil,false}
  family.incoming[sample.transfer]=sample
 }}}
 if len(families)==0{return out,true}
 roles:=map[IRSymbolID]typedIRRegionCallableFormalRole{}
 incoming:=map[*IRFunction]int{}
 for _,f:=range p.Functions{
  for _,slot:=range f.Params{
   row:=roles[slot];row.params++;row.owner=f;roles[slot]=row
  }
  prohibit:=func(slot IRSymbolID){if slot!=0{row:=roles[slot];row.prohibited=true;roles[slot]=row}}
  prohibit(f.Receiver)
  for _,ids:=range [][]IRSymbolID{f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,slot:=range ids{prohibit(slot)}}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol==0{continue}
   family:=families[p.Function(i.Symbol)]
   if family==nil{continue}
   site:=typedIRParentRegionSite{f,block.ID,j}
   if i.Op!=IRCall||i.Callee!=0||family.incoming[site].target!=family.target{return nil,false}
   incoming[family.helper]++
  }}
 }
 add:=func(rows map[typedIRParentRegionSite]*IRFunction,site typedIRParentRegionSite,target *IRFunction)bool{
  if target==nil||rows[site]!=nil{return false}
  rows[site]=target;return true
 }
 for helper,family:=range families{
  if incoming[helper]==0||incoming[helper]!=len(family.incoming){return nil,false}
  slot,calls,loads,ok:=typedIRRegionCallableFormalCalls(b,getFrame(helper),family,roles)
  if !ok{return nil,false}
  out.helpers[helper]=slot;out.targets[family.target]=true
  for _,sample:=range family.incoming{
   if !add(out.edges,sample.formation,family.target)||!add(out.required,sample.formation,family.target)||
      !add(out.required,sample.transfer,helper){return nil,false}
  }
  for _,site:=range calls{
   if !add(out.edges,site,family.target)||!add(out.required,site,family.target){return nil,false}
  }
  for _,site:=range loads{if !add(out.required,site,helper){return nil,false}}
 }
 return out,true
}
