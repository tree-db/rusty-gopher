package compiler

import(
 "go/ast"
 "go/constant"
 "go/types"
 "reflect"
)

// A distinct ordinary zero-capture callable, not a deferred recovery
// literal and not a fabricated capture cell. Its actual nested queue,
// source effects and direct versus ordinary observer roles are sealed.
type typedIRRecoverOrdinaryLiteralReceipt struct{
 owner,target,helper,callback,indirect *IRFunction
 literal *ast.FuncLit
 formation,transfer,registration,ordinaryCall typedIRRecoverSite
 effects map[typedIRRecoverSite]IRInstr
 places map[typedIRRecoverSite]IRPlace
}

func typedIRRecoverOrdinaryLiteralProof(p *IRProgram,q *typedIRInterfacePlanner,owner,helper *IRFunction,literal *ast.FuncLit,formation,transfer typedIRRecoverSite)(*typedIRRecoverOrdinaryLiteralReceipt,bool){
 fail:=func()(*typedIRRecoverOrdinaryLiteralReceipt,bool){return nil,false}
 if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    owner==nil||helper==nil||owner.Symbol!=p.Entry||!typedIRRecoverFormalFrame(owner)||!typedIRRecoverFormalFrame(helper)||
    !typedIRRecoverCapturedFormalFrame(owner)||owner.Package!=helper.Package||literal==nil||
    formation.owner!=owner||transfer.owner!=owner||formation.block!=1||transfer.block!=1||
    formation.index<0||transfer.index!=formation.index+1||transfer.index>=len(owner.Blocks[1].Instrs){return fail()}
 ctor,call:=typedIRRecoverFormalAt(owner,formation),typedIRRecoverFormalAt(owner,transfer)
 if ctor.Op!=IRMakeClosure||ctor.Span!=p.SpanNode(literal)||len(ctor.Results)!=1||len(ctor.Inputs)+len(ctor.Places)!=0||
    call.Op!=IRCall||len(call.Inputs)!=1||len(call.Results)!=0||call.Inputs[0]!=ctor.Results[0]||
    typedIRRecoverDirect(p,q,owner,call)!=helper||!typedIRRecoverFormalSoleUse(owner,ctor.Results[0],transfer){return fail()}
 source:=typedIRRecoverSourceCall(p,owner,call,false)
 if source==nil||len(source.Args)!=1||ast.Unparen(source.Args[0])!=literal||!typedIRRecoverFormalStandalone(owner,source)||
    !typedIRRecoverFormalOrder(transfer,call){return fail()}
 b:=q.familyBindings
 target,sig,err:=typedIRWorkerLocalClosure(b,owner,ctor)
 if err!=nil||!typedIRRecoverCallable(sig)||!typedIRRecoverCapturedFormalFrame(target)||target.Decl!=nil||target.Body!=literal.Body||
    target.Package!=owner.Package||target.Closure==0||len(target.Captures)+len(target.CapturedCells)!=0||
    !typedIRWorkerLocalCells(b,owner)||!typedIRWorkerLocalCells(b,target){return fail()}
 closure:=b.Graph.Closure(target.Closure)
 if closure==nil||closure.Literal!=literal||closure.Range!=nil||closure.Parent!=0||len(closure.Captures)!=0||
    !typedIRRecoverCurrentZeroCallbackSource(p,p.SourcePackage(owner.Package),literal,sig){return fail()}
 // The actual zero-capture expression is the sole formation and direct
 // transfer already independently checked by the formal census.
 count:=0
 for _,f:=range p.Functions{
  if f==nil{return fail()}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol!=target.Symbol{continue}
   if (typedIRRecoverSite{f,block.ID,j})!=formation{return fail()};count++
  }}
 }
 if count!=1{return fail()}
 proof:=&typedIRRecoverOrdinaryLiteralReceipt{owner:owner,target:target,helper:helper,literal:literal,formation:formation,transfer:transfer,
    effects:map[typedIRRecoverSite]IRInstr{},places:map[typedIRRecoverSite]IRPlace{}}
 mark:=func(site typedIRRecoverSite)bool{
  i:=typedIRRecoverFormalAt(site.owner,site)
  if !typedIRRecoverExactInstruction(p,site,i){return false}
  if prior,ok:=proof.effects[site];ok{return reflect.DeepEqual(prior,i)}
  proof.effects[site]=typedIRRecoverCopiedInstruction(i);return true
 }
 if !mark(formation)||!mark(transfer){return fail()}
 // Complete ordinary owner/target effects. The independently sealed
 // direct helper transfer is the only other owner operation.
 if !typedIRRecoverOrdinaryLiteralFrameEffects(p,q,proof,owner,source,false,mark)||
    !typedIRRecoverOrdinaryLiteralFrameEffects(p,q,proof,target,nil,true,mark)||proof.callback==nil{return fail()}
 if !typedIRRecoverOrdinaryLiteralFrameEffects(p,q,proof,proof.callback,nil,false,mark)||proof.indirect==nil{return fail()}
 if !typedIRRecoverFormalFrame(proof.indirect)||len(proof.indirect.Params)!=0||!typedIRRecoverObservationPrint(p,proof.indirect,mark){return fail()}
 // A directly deferred observer belongs only to the helper. Its exact
 // existing one-observation print proof is shared, not weakened.
 if !typedIRRecoverCapturedFormalObserver(p,q,helper,mark){return fail()}
 // Every actual source/physical incoming callback/ordinary use is
 // exhausted, not inferred from its spelling or ambient panic state.
 for _,edge:=range []struct{target *IRFunction;site typedIRRecoverSite;deferCall bool}{
  {proof.callback,proof.registration,true},{proof.indirect,proof.ordinaryCall,false},
 }{
  f:=edge.target
  pkg:=p.SourcePackage(f.Package)
  if pkg==nil||pkg.Info==nil||f.Decl==nil{return fail()}
  obj,ok:=pkg.Info.Defs[f.Decl.Name].(*types.Func)
  if !ok||obj==nil{return fail()}
  physical:=typedIRRecoverFormalAt(edge.site.owner,edge.site)
  call:=typedIRRecoverSourceCall(p,edge.site.owner,physical,edge.deferCall)
  if call==nil{return fail()}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
  if !ok||pkg.Info.Uses[id]!=obj{return fail()}
  uses:=0;for ident,actual:=range pkg.Info.Uses{if actual==obj{if ident!=id{return fail()};uses++}}
  if uses!=1{return fail()}
  seen:=0
  for _,caller:=range p.Functions{for _,block:=range caller.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol!=f.Symbol{continue}
   if (typedIRRecoverSite{caller,block.ID,j})!=edge.site||!reflect.DeepEqual(i,physical){return fail()};seen++
  }}}
  if seen!=1{return fail()}
 }
 return proof,true
}

// Ordinary straight-line effects admitted by the zero-capture transfer
// role are drawn from independently checked scalar print/panic and
// canonical direct void call/registration witnesses. Each source
// statement has a unique physical extent; no arbitrary callback or
// unowned scalar effects may enter this receipt.
func typedIRRecoverOrdinaryLiteralFrameEffects(p *IRProgram,q *typedIRInterfacePlanner,proof *typedIRRecoverOrdinaryLiteralReceipt,f *IRFunction,transfer *ast.CallExpr,queueOwner bool,mark func(typedIRRecoverSite)bool)bool{
 if f==nil||f.Body==nil||len(f.Blocks)!=2||f.Entry!=1||len(f.Results)!=0||len(f.Captures)+len(f.CapturedCells)!=0||
    f.Blocks[1].Term.Kind!=IRReturn||f.Blocks[1].Term.UseResultSlots||len(f.Blocks[1].Term.Inputs)+len(f.Blocks[1].Term.Targets)!=0{return false}
 pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Type==nil||pkg.Info==nil{return false}
 ops:=f.Blocks[1].Instrs
 previous:=-1
 for _,i:=range ops{
  matched:=-1
  for j,stmt:=range f.Body.List{
   span:=p.SpanNode(stmt)
   if span.File!=0&&i.Span.File==span.File&&i.Span.Start>=span.Start&&i.Span.End<=span.End&&i.Span.End>i.Span.Start{
    if matched!=-1{return false};matched=j
   }
  }
  if matched<0||matched<previous{return false};previous=matched
 }
 seen:=map[typedIRRecoverSite]bool{}
 var transferCount,deferCount,callCount,panicCount int
 for _,stmt:=range f.Body.List{
  var c *ast.CallExpr
  deferCall:=false
  switch x:=stmt.(type){
  case *ast.ExprStmt:var ok bool;c,ok=ast.Unparen(x.X).(*ast.CallExpr);if !ok{return false}
  case *ast.DeferStmt:
   c=x.Call;deferCall=true
  default:return false
  }
  if c==nil||c.Ellipsis.IsValid(){return false}
  if c==transfer{if queueOwner||deferCall||f!=proof.owner{return false};transferCount++;seen[proof.formation]=true;seen[proof.transfer]=true;continue}
  id,ok:=ast.Unparen(c.Fun).(*ast.Ident);if !ok{return false}
  obj:=pkg.Info.Uses[id];span:=p.SpanNode(c)
  atIndex:=-1
  for j,i:=range ops{
   want:=IRCall;if deferCall{want=IRDefer}
   if i.Op==want&&i.Span==span{if atIndex!=-1{return false};atIndex=j}
  }
  if atIndex<0{return false}
  at:=typedIRRecoverSite{f,1,atIndex};i:=ops[atIndex]
  if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Callee!=0||len(i.Results)+len(i.Places)!=0||
     seen[at]||typedIRRecoverSourceCall(p,f,i,deferCall)!=c{return false}
  expected:=[]types.Type{}
  if obj==types.Universe.Lookup("print")||obj==types.Universe.Lookup("println")||obj==types.Universe.Lookup("panic"){
   if deferCall||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin||!typedIRRecoverBuiltinSource(p,f,i,obj){return false}
   if obj==types.Universe.Lookup("panic"){
    if !queueOwner||len(c.Args)!=1||panicCount!=0{return false}
    tv:=pkg.Info.Types[c.Args[0]]
    if tv.Value==nil||tv.Value.Kind()!=constant.String{return false}
    panicCount++
   }
   for _,v:=range i.Inputs{expected=append(expected,typedIRRecoverFormalValue(p,f,v))}
  }else{
   callee:=typedIRRecoverDirect(p,q,f,i)
   origin,ok:=obj.(*types.Func)
   if !ok||callee==nil||!typedIRRecoverFormalFrame(callee)||callee.Package!=f.Package||
      p.Symbols[callee.Symbol].Object!=origin||pkg.Info.Defs[callee.Decl.Name]!=origin{return false}
   sig,ok:=origin.Type().(*types.Signature)
   if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Results().Len()!=0||sig.Params().Len()!=len(callee.Params)||
      !typedIRRecoverNamedArguments(p,f,at,i,c,sig){return false}
   for j,v:=range callee.Params{
    if v==0||int(v)>=len(p.Symbols)||p.Symbols[v].Object!=sig.Params().At(j)||q.familyBindings.locals[callee.Instance][sig.Params().At(j)]!=v{return false}
    expected=append(expected,sig.Params().At(j).Type())
   }
   if deferCall{
    if !queueOwner||deferCount!=0||proof.callback!=nil{return false}
    proof.callback=callee;proof.registration=at;deferCount++
   }else{
    if f!=proof.callback||callCount!=0||proof.indirect!=nil||len(i.Inputs)!=0{return false}
    proof.indirect=callee;proof.ordinaryCall=at;callCount++
   }
  }
  if !typedIRRecoverSampledScalarValues(p,f,at,i.Inputs,c.Args,expected)||!mark(at){return false}
  seen[at]=true
  for j,v:=range i.Inputs{
   def,ok:=typedIRRecoverFormalUniqueDef(f,v)
   if !ok||def.block!=1||def.index!=atIndex-len(i.Inputs)+j||seen[def]||!typedIRRecoverFormalSoleUse(f,v,at)||!mark(def){return false}
   op:=ops[def.index]
   if op.Op==IRLoad{
    if len(op.Places)!=1{return false}
    pid:=op.Places[0]
    if pid==0||int(pid)>=len(f.Places){return false}
    pl:=f.Places[pid]
    ident,ok:=ast.Unparen(c.Args[j]).(*ast.Ident)
    if !ok{return false}
    variable,ok:=pkg.Info.Uses[ident].(*types.Var)
    if !ok||variable==nil||q.familyBindings.locals[f.Instance][variable]!=pl.Symbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||
       p.Symbols[pl.Symbol].Object!=variable||p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].External{return false}
    formal:=false;for _,slot:=range f.Params{if slot==pl.Symbol{formal=true}}
    if !formal{return false}
    proof.places[def]=pl
   }else if op.Op!=IRConst{return false}
   seen[def]=true
  }
 }
 if f==proof.owner&&transferCount!=1||f!=proof.owner&&transferCount!=0||queueOwner&&deferCount!=1||!queueOwner&&deferCount!=0||
    f==proof.callback&&callCount!=1||f!=proof.callback&&callCount!=0{return false}
 if queueOwner&&panicCount!=0{
  for at:=range seen{if at.owner==f&&ops[at.index].Op==IRCall&&ops[at.index].Symbol!=0&&p.Symbols[ops[at.index].Symbol].Object==types.Universe.Lookup("panic")&&at.index<=proof.registration.index{return false}}
 }
 for j:=range ops{if !seen[typedIRRecoverSite{f,1,j}]{return false}}
 for _,pl:=range f.Places[1:]{
  count:=0;for at,want:=range proof.places{if at.owner==f&&reflect.DeepEqual(want,pl){count++}}
  if count!=1{return false}
 }
 return true
}
func(s *typedIRRecoverFormalPlan) ordinaryLiteralFormation(p *IRProgram,k typedIRRecoverSite,i IRInstr)bool{
 if s==nil{return false}
 proof:=s.ordinaryLiterals[k]
 return proof!=nil&&proof.formation==k&&proof.owner==k.owner&&proof.target!=nil&&i.Op==IRMakeClosure&&
    reflect.DeepEqual(s.formations[k],i)&&typedIRRecoverExactInstruction(p,k,i)
}
func(s *typedIRRecoverFormalPlan) ordinaryLiteralTarget(f *IRFunction)bool{
 if s==nil||f==nil{return false}
 for _,proof:=range s.ordinaryLiterals{if proof!=nil&&proof.target==f{return true}}
 return false
}
func(s *typedIRRecoverFormalPlan) ordinaryLiteralClosed(plan *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
 if s==nil||len(s.ordinaryLiterals)==0{return true}
 if plan==nil||plan.program!=s.program||plan.formals!=s||len(s.ordinaryLiterals)!=1||len(s.captured)!=0||plan.transparent!=nil||
    plan.combinedInit!=nil||plan.sliceIndexes!=nil||len(plan.interfaceFrames)+len(plan.interfaceTrapSites)+len(plan.errorProjections)+len(pending)+
    len(plan.constantReceivers)+len(plan.named)+len(plan.namedRegistrations)+len(plan.nilCalls)+len(plan.divisions)+len(plan.shifts)!=0||
    len(plan.literals)!=1||len(plan.formations)!=1||len(plan.registrations)!=1||len(plan.defers)!=2||len(plan.recoverCalls)!=2||len(plan.panicCalls)>1{return false}
 for _,proof:=range s.ordinaryLiterals{
  if proof==nil||proof.owner==nil||proof.target==nil||proof.helper==nil||proof.callback==nil||proof.indirect==nil{return false}
  owner,target,helper,callback,indirect:=frames[proof.owner],frames[proof.target],frames[proof.helper],frames[proof.callback],frames[proof.indirect]
  if owner==nil||target==nil||helper==nil||callback==nil||indirect==nil||
     len(owner.calls)!=1||owner.calls[0]!=proof.helper||len(target.calls)!=0||len(target.callbacks)!=1||target.callbacks[0]!=proof.callback||target.defers!=1||
     len(helper.calls)!=1||helper.calls[0]!=proof.target||helper.defers!=1||len(helper.literals)!=1||
     len(callback.calls)!=1||callback.calls[0]!=proof.indirect||len(indirect.calls)!=0||len(indirect.recoverSites)!=1||
     plan.directContext(proof.indirect)||plan.directContext(proof.callback)||!reflect.DeepEqual(plan.defers[proof.registration],proof.effects[proof.registration]){return false}
  literal:=helper.literals[0];observer:=frames[literal];binding,ok:=plan.literals[literal]
  if !ok||binding.target!=literal||binding.registration.owner!=proof.helper||observer==nil||len(observer.recoverSites)!=1||
     !plan.directContext(literal)||len(frames)!=6{return false}
  for f,frame:=range frames{
   if frame==nil||len(frame.nilSites)+len(frame.callNilSites)+len(frame.funcTargets)+len(frame.divisionSites)+len(frame.shiftSites)+
      len(frame.sliceIndexSites)+len(frame.sliceViewSites)+len(frame.interfaceTrapSites)!=0||frame.transparentTrap||
      f!=proof.target&&len(frame.callbacks)!=0||f!=proof.helper&&len(frame.literals)!=0||
      f!=proof.helper&&f!=proof.target&&frame.defers!=0||
      f!=literal&&f!=proof.indirect&&len(frame.recoverSites)!=0||f!=proof.target&&len(frame.panicSites)!=0{return false}
  }
  if len(observer.calls)+len(observer.callbacks)+len(observer.literals)!=0{return false}
  for site:=range plan.panicCalls{if site.owner!=proof.target{return false}}
  for site:=range plan.recoverCalls{if site.owner!=literal&&site.owner!=proof.indirect{return false}}
 }
 return true
}
