package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// A private source/physical cell custody receipt for the actual
// directly transferred ordinary FuncLiteral, not a deferred recovery
// literal or new panic grant. The public recovery plan does not select
// this receipt until its distinct owner/queue integration is checked.
type typedIRRecoverCapturedFormalReceipt struct{
 owner,target,helper *IRFunction
 slot IRSymbolID
 object *types.Var
 literal *ast.FuncLit
 formation,transfer typedIRRecoverSite
 effects map[typedIRRecoverSite]IRInstr
 places map[typedIRRecoverSite]IRPlace
 carrier *typedIRRecoverCapturedInterfaceReceipt
 nonempty *typedIRRecoverNonemptyIdentityReceipt
}
type typedIRRecoverCapturedFormalWrite struct{
 frame *IRFunction
 source *ast.AssignStmt
 lhs *ast.Ident
 rhs ast.Expr
 declaration bool
}
type typedIRRecoverCapturedFormalRead struct{
 frame *IRFunction
 source *ast.CallExpr
 arg *ast.Ident
 ordinal int
}
func typedIRRecoverCapturedFormalFrame(f *IRFunction)bool{
 return f!=nil&&!f.InitOwner&&f.Receiver==0&&f.RangeDeferOwner==0&&f.ManualAdapter==0&&f.localResource==nil&&
  f.Body!=nil&&len(f.Params)==0&&len(f.Results)==0&&len(f.Blocks)==2&&f.Entry==1&&f.Blocks[1].ID==1&&
  f.Blocks[1].Term.Kind==IRReturn&&!f.Blocks[1].Term.UseResultSlots&&len(f.Blocks[1].Term.Inputs)+len(f.Blocks[1].Term.Targets)==0
}
func typedIRRecoverCapturedFormalProof(p *IRProgram,q *typedIRInterfacePlanner,f,helper *IRFunction,
 literal *ast.FuncLit,formation,transfer typedIRRecoverSite)(*typedIRRecoverCapturedFormalReceipt,bool){
 return typedIRRecoverCapturedFormalCellProof(p,q,f,helper,literal,formation,transfer,false,false)
}
func typedIRRecoverCapturedFormalCellProof(p *IRProgram,q *typedIRInterfacePlanner,f,helper *IRFunction,
 literal *ast.FuncLit,formation,transfer typedIRRecoverSite,multi,mixed bool)(*typedIRRecoverCapturedFormalReceipt,bool){
 fail:=func()(*typedIRRecoverCapturedFormalReceipt,bool){return nil,false}
 if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    !typedIRRecoverCapturedFormalFrame(f)||!typedIRRecoverFormalFrame(helper)||p.Function(f.Symbol)!=f||
    p.Function(helper.Symbol)!=helper||f.Symbol!=p.Entry||f.Closure!=0||f.Decl==nil||f.Decl.Body!=f.Body||
    len(f.Captures)!=0||(!multi&&len(f.CapturedCells)!=1)||(multi&&(len(f.CapturedCells)<2||len(f.CapturedCells)>16))||f.Package!=helper.Package||literal==nil||
    formation.owner!=f||transfer.owner!=f||formation.block!=1||transfer.block!=1||
    formation.index<0||transfer.index!=formation.index+1||transfer.index>=len(f.Blocks[1].Instrs){return fail()}
 b:=q.familyBindings
 pkg:=p.SourcePackage(f.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||!typedIRWorkerLocalCells(b,f){return fail()}
 ctor,call:=typedIRRecoverFormalAt(f,formation),typedIRRecoverFormalAt(f,transfer)
 if ctor.Op!=IRMakeClosure||ctor.Span!=p.SpanNode(literal)||len(ctor.Results)!=1||len(ctor.Places)!=1||
    call.Op!=IRCall||len(call.Inputs)!=1||len(call.Results)!=0||call.Inputs[0]!=ctor.Results[0]||
    typedIRRecoverDirect(p,q,f,call)!=helper||!typedIRRecoverFormalSoleUse(f,ctor.Results[0],transfer){return fail()}
 direct:=typedIRRecoverSourceCall(p,f,call,false)
 if direct==nil||len(direct.Args)!=1||ast.Unparen(direct.Args[0])!=literal||!typedIRRecoverFormalStandalone(f,direct)||
    !typedIRRecoverFormalOrder(transfer,call){return fail()}
 target,sig,err:=typedIRWorkerLocalClosure(b,f,ctor)
 if err!=nil||!typedIRRecoverCapturedFormalFrame(target)||!typedIRRecoverCallable(sig)||target.Closure==0||
    target.Decl!=nil||target.Body!=literal.Body||target.Package!=f.Package||len(target.Captures)!=1||
    len(target.CapturedCells)!=0||!typedIRWorkerLocalCells(b,target){return fail()}
 closure:=b.Graph.Closure(target.Closure)
 if closure==nil||closure.Literal!=literal||closure.Range!=nil||closure.Parent!=0||len(closure.Captures)!=1||
    !typedIRRecoverCurrentZeroCallbackSource(p,pkg,literal,sig){return fail()}
 capture:=closure.Captures[0]
 declaration,ok:=capture.Declaration.(*ast.Ident)
 slot:=target.Captures[0]
 owned:=0
 for _,cell:=range f.CapturedCells{if cell==slot{owned++}}
 if owned!=1||multi&&!typedIRRecoveryObservationType(capture.Type)||mixed&&!multi{return fail()}
 if mixed&&(declaration==nil||capture.Var==nil||capture.Type==nil||declaration.Name!=capture.Var.Name()||declaration.Pos()!=capture.Var.Pos()){return fail()}
 if !ok||declaration==nil||capture.Var==nil||capture.Iteration!=typedIRCaptureOrdinary||
    capture.Owner!=f.Decl||!capture.SharedCell||b.Graph.captureFrame(f.Instance,capture)!=f.Decl||
    target.Captures[0]!=slot||slot==0||int(slot)>=len(p.Symbols)||pkg.Info.Defs[declaration]!=capture.Var||
    b.locals[f.Instance][capture.Var]!=slot{return fail()}
 obj:=capture.Var
 row:=p.Symbols[slot]
 if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||
    !types.Identical(typedIRRecoverFormalType(p,row.Type),capture.Type)||mixed&&row.Package!=f.Package{return fail()}
 var nonempty *typedIRRecoverNonemptyIdentityReceipt
 if !types.Identical(capture.Type,types.Typ[types.Int])&&!typedIRRecoveryObservationType(capture.Type){
  witness,ok:=typedIRRecoverNonemptyIdentity(p,q)
  if !ok||witness==nil||witness.owner!=f||witness.target!=target||witness.cell!=slot||witness.interfaceID!=row.Type||
     !typedIRRecoverTransparentSame(witness.carrier,capture.Type)||!typedIRRecoverTransparentSame(obj.Type(),witness.carrier){return fail()}
  nonempty=witness
 }
 localCount:=0
 for _,id:=range f.Locals{if id==slot{localCount++}}
 if localCount!=1{return fail()}
 // Exactly one checked lexical capture, not a borrowed cell from an
 // unentered/nested/other retained literal.
 captures:=0
 for _,other:=range b.Graph.closures{
  if other==nil{return fail()}
  for _,v:=range other.Captures{
   if v.Var==obj{
    if other!=closure||v.Owner!=f.Decl||!v.SharedCell{return fail()}
    captures++
   }
  }
 }
 if captures!=1{return fail()}
 receipt:=&typedIRRecoverCapturedFormalReceipt{f,target,helper,slot,obj,literal,formation,transfer,
  map[typedIRRecoverSite]IRInstr{},map[typedIRRecoverSite]IRPlace{},nil,nonempty}
 mark:=func(at typedIRRecoverSite)bool{
  i:=typedIRRecoverFormalAt(at.owner,at)
  if !typedIRRecoverExactInstruction(p,at,i){return false}
  if prior,ok:=receipt.effects[at];ok{return reflect.DeepEqual(prior,i)}
  receipt.effects[at]=typedIRRecoverCopiedInstruction(i)
  return true
 }
 whole:=func(owner *IRFunction,id IRPlaceID)(IRPlace,bool){
  if id==0||int(id)>=len(owner.Places){return IRPlace{},false}
  pl:=owner.Places[id]
  return pl,pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&pl.Type==row.Type
 }
 capturedPlace,ok:=whole(f,ctor.Places[0])
 if !ok||capturedPlace.Span!=p.SpanNode(literal)||!mark(formation)||!mark(transfer){return fail()}
 receipt.places[formation]=capturedPlace
 if typedIRRecoveryObservationType(capture.Type)||nonempty!=nil{
  if !typedIRRecoverCapturedInterfaceCarrierMode(p,q,receipt,mark,multi,mixed)||!typedIRRecoverCapturedFormalObserver(p,q,helper,mark){return fail()}
  return receipt,true
 }
 writes:=map[IRSpan]typedIRRecoverCapturedFormalWrite{}
 reads:=map[IRSpan]typedIRRecoverCapturedFormalRead{}
 sourceSeen:=map[*ast.Ident]bool{}
 sourcePanics:=map[IRSpan]*ast.CallExpr{}
 sourcePrints:=map[IRSpan]*ast.CallExpr{}
 declarations:=0
 // First source domain: the exact declared private scalar is read
 // directly by ordinary print/println, written by original constant
 // assign or += constant, and captured by the actual literal. No
 // arbitrary computed input/address/alias or hidden lexical use.
 for _,owner:=range []*IRFunction{f,target}{
  valid:=true
  ast.Inspect(owner.Body,func(n ast.Node)bool{
   if !valid{return false}
   switch x:=n.(type){
   case *ast.FuncLit:
    if owner!=f||x!=literal{valid=false}
    return false
   case *ast.GoStmt,*ast.DeferStmt:
    valid=false;return false
   case *ast.CallExpr:
    if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[id]==types.Universe.Lookup("panic"){
      span:=p.SpanNode(x)
      if owner!=target||span.File==0||span.End<=span.Start||sourcePanics[span]!=nil||len(sourcePanics)!=0||len(x.Args)!=1||x.Ellipsis.IsValid()||!typedIRRecoverFormalStandalone(owner,x){valid=false;return false}
      sourcePanics[span]=x
     }
     if id,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[id]==types.Universe.Lookup("recover"){
     valid=false;return false
    }
   }
   return true
  })
  if !valid{return fail()}
  for _,stmt:=range owner.Body.List{
   switch x:=stmt.(type){
   case *ast.AssignStmt:
    if len(x.Lhs)!=1{continue}
    id,ok:=ast.Unparen(x.Lhs[0]).(*ast.Ident)
    if !ok||pkg.Info.Uses[id]!=obj&&pkg.Info.Defs[id]!=obj{continue}
    isDecl:=pkg.Info.Defs[id]==obj
    if len(x.Rhs)!=1||isDecl!=(x.Tok==token.DEFINE)||
       !isDecl&&x.Tok!=token.ASSIGN&&x.Tok!=token.ADD_ASSIGN{return fail()}
    if isDecl{if owner!=f||id!=declaration||x.End()>direct.Pos(){return fail()};declarations++}
    rhs:=x.Rhs[0];tv,ok:=pkg.Info.Types[rhs]
    span:=p.SpanNode(x)
    if !ok||tv.Value==nil||!typedIRRecoverCapturedCurrentType(tv.Type)||!typedIRRecoverCapturedCurrentType(obj.Type())||!types.AssignableTo(tv.Type,obj.Type())||span.File==0||
       writes[span].source!=nil||sourceSeen[id]{return fail()}
    writes[span]=typedIRRecoverCapturedFormalWrite{owner,x,id,rhs,isDecl}
    if !isDecl{sourceSeen[id]=true}
   case *ast.ExprStmt:
    c,ok:=ast.Unparen(x.X).(*ast.CallExpr);if !ok{continue}
    id,ok:=ast.Unparen(c.Fun).(*ast.Ident);if !ok{continue}
    builtin:=pkg.Info.Uses[id]
    if builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"){continue}
    printSpan:=p.SpanNode(c)
    if printSpan.File==0||printSpan.End<=printSpan.Start||sourcePrints[printSpan]!=nil{return fail()}
    for _,arg:=range c.Args{
     if id,ok:=ast.Unparen(arg).(*ast.Ident);ok&&pkg.Info.Uses[id]==obj{continue}
     tv,ok:=pkg.Info.Types[arg];if !ok||tv.Value==nil{return fail()}
    }
    sourcePrints[printSpan]=c
    for j,arg:=range c.Args{
     aid,ok:=ast.Unparen(arg).(*ast.Ident);if !ok||pkg.Info.Uses[aid]!=obj{continue}
     span:=p.SpanNode(aid)
     if span.File==0||reads[span].source!=nil||sourceSeen[aid]{return fail()}
     reads[span]=typedIRRecoverCapturedFormalRead{owner,c,aid,j};sourceSeen[aid]=true
    }
   }
  }
 }
 if declarations!=1||len(reads)==0||len(writes)<2{return fail()}
 for id,actual:=range pkg.Info.Uses{if actual==obj&&!sourceSeen[id]{return fail()}}
 sourceCount:=0
 for id:=range sourceSeen{if pkg.Info.Uses[id]!=obj{return fail()};sourceCount++}
 if sourceCount!=len(sourceSeen){return fail()}
 seenWrites:=map[IRSpan]bool{}
 seenReads:=map[IRSpan]bool{}
 seenPanics:=map[IRSpan]bool{}
 seenPrints:=map[IRSpan]bool{}
 seenPlace:=map[*IRFunction]map[IRPlaceID]bool{}
 declareAt:=-1
 seenCompound:=map[typedIRRecoverSite]bool{}
 for _,owner:=range p.Functions{
  if owner==nil||p.Function(owner.Symbol)!=owner{return fail()}
  allowed:=owner==f||owner==target
  for _,ids:=range [][]IRSymbolID{owner.Params,owner.Results,owner.Locals,owner.CapturedCells,owner.Captures}{
   for _,id:=range ids{if id==slot&&!allowed{return fail()}}
  }
  seenPlace[owner]=map[IRPlaceID]bool{}
  previous:=-1
  if allowed{
   for _,i:=range owner.Blocks[1].Instrs{
    match:=-1
    for k,stmt:=range owner.Body.List{
     span:=p.SpanNode(stmt)
     if span.File!=0&&i.Span.File==span.File&&i.Span.Start>=span.Start&&i.Span.End<=span.End&&i.Span.End>i.Span.Start{
      if match!=-1{return fail()};match=k
     }
    }
    if match<0||match<previous{return fail()};previous=match
   }
  }
  for _,block:=range owner.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRRecoverSite{owner,block.ID,j}
   if i.Symbol==target.Symbol&&at!=formation{return fail()}
    if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("panic"){
     source:=sourcePanics[i.Span]
     if owner!=target||source==nil||seenPanics[i.Span]||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin||len(i.Inputs)!=1||len(i.Results)+len(i.Places)!=0||typedIRRecoverSourceCall(p,owner,i,false)!=source||!typedIRRecoverBuiltinSource(p,owner,i,types.Universe.Lookup("panic"))||!mark(at){return fail()}
     tv,ok:=pkg.Info.Types[source.Args[0]]
     value:=i.Inputs[0]
     actual:=typedIRRecoverFormalValue(p,owner,value)
     if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String||
        !types.Identical(actual,types.Typ[types.String])&&!types.Identical(actual,types.Typ[types.UntypedString])||
        !typedIRRecoverSampledScalarValues(p,owner,at,i.Inputs,source.Args,[]types.Type{actual})||
        !typedIRRecoverFormalSoleUse(owner,value,at){return fail()}
     producer,ok:=typedIRRecoverFormalUniqueDef(owner,value)
     if !ok||producer.block!=at.block||producer.index!=at.index-1||!mark(producer){return fail()}
     seenPanics[i.Span]=true
    }
   if allowed&&i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
    builtin:=p.Symbols[i.Symbol].Object
    if builtin==types.Universe.Lookup("print")||builtin==types.Universe.Lookup("println"){
     source:=sourcePrints[i.Span]
     if source==nil||seenPrints[i.Span]||p.Symbols[i.Symbol].Kind!=IRSymbolBuiltin||len(i.Results)+len(i.Places)!=0||
        !typedIRRecoverFormalStandalone(owner,source)||typedIRRecoverSourceCall(p,owner,i,false)!=source||!typedIRRecoverBuiltinSource(p,owner,i,builtin){return fail()}
     expected:=make([]types.Type,len(i.Inputs))
     for k,v:=range i.Inputs{expected[k]=typedIRRecoverFormalValue(p,owner,v)}
     if !typedIRRecoverSampledScalarValues(p,owner,at,i.Inputs,source.Args,expected)||!mark(at){return fail()}
     for k,v:=range i.Inputs{
      def,ok:=typedIRRecoverFormalUniqueDef(owner,v)
      if !ok||def.block!=at.block||def.index!=at.index-len(i.Inputs)+k||!typedIRRecoverFormalSoleUse(owner,v,at)||!mark(def){return fail()}
     }
     seenPrints[i.Span]=true
    }
   }
   if i.Symbol==slot{
    w:=writes[i.Span]
    if owner!=f||!w.declaration||i.Op!=IRDeclare||i.Type!=row.Type||len(i.Inputs)+len(i.Results)+len(i.Places)!=0||
       declareAt!=-1||!typedIRRetainedPlainLocalEffect(i)||j>=formation.index||!mark(at){return fail()}
    declareAt=j
   }
   for _,pid:=range i.Places{
    if pid==0||int(pid)>=len(owner.Places){return fail()}
    pl:=owner.Places[pid]
    if pl.Symbol!=slot{continue}
    if !allowed||len(i.Places)!=1{return fail()}
    exact,ok:=whole(owner,pid);if !ok{return fail()}
    seenPlace[owner][pid]=true
    if prior,ok:=receipt.places[at];ok&&!reflect.DeepEqual(prior,exact){return fail()}
    receipt.places[at]=exact
    switch i.Op{
    case IRMakeClosure:
     if at!=formation{return fail()}
    case IRLoad:
     if w,ok:=writes[i.Span];ok&&w.source.Tok==token.ADD_ASSIGN{
      if w.frame!=owner||pl.Span!=p.SpanNode(w.lhs)||len(i.Inputs)!=0||len(i.Results)!=1||i.Type!=row.Type||
         i.Symbol!=0||!typedIRRetainedPlainLocalEffect(i)||!mark(at){return fail()}
      seenCompound[at]=true
      continue
     }
     read:=reads[i.Span]
     if read.source==nil||read.frame!=owner||seenReads[i.Span]||pl.Span!=i.Span||len(i.Inputs)!=0||
        len(i.Results)!=1||i.Symbol!=0||i.Type!=row.Type||!typedIRRetainedPlainLocalEffect(i){return fail()}
     count:=0
     for k,op:=range block.Instrs{
      if op.Op!=IRCall||op.Span!=p.SpanNode(read.source){continue}
      site:=typedIRRecoverSite{owner,block.ID,k}
      if read.ordinal>=len(op.Inputs)||op.Inputs[read.ordinal]!=i.Results[0]||k<=j||
         !typedIRRecoverFormalSoleUse(owner,i.Results[0],site)||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){return fail()}
      builtin:=p.Symbols[op.Symbol].Object
      if builtin!=types.Universe.Lookup("print")&&builtin!=types.Universe.Lookup("println"){return fail()}
      expected:=make([]types.Type,len(op.Inputs))
      for m,v:=range op.Inputs{expected[m]=typedIRRecoverFormalValue(p,owner,v)}
      if !typedIRRecoverBuiltinSource(p,owner,op,builtin)||
         !typedIRRecoverSampledScalarValues(p,owner,site,op.Inputs,read.source.Args,expected)||!mark(site){return fail()}
      count++
     }
     if count!=1||!mark(at){return fail()}
     seenReads[i.Span]=true
    case IRStore:
     w:=writes[i.Span]
     if w.source==nil||w.frame!=owner||seenWrites[i.Span]||pl.Span!=p.SpanNode(w.lhs)||
        len(i.Inputs)!=1||len(i.Results)!=0||i.Symbol!=0||!typedIRRetainedPlainLocalEffect(i){return fail()}
     if w.declaration&&(owner!=f||declareAt<0||declareAt>=j||j>=formation.index){return fail()}
     v:=i.Inputs[0]
     def,ok:=typedIRRecoverFormalUniqueDef(owner,v)
     if !ok||def.block!=block.ID||def.index>=j||!typedIRRecoverFormalSoleUse(owner,v,at){return fail()}
     constantAt:=def
     if w.source.Tok==token.ADD_ASSIGN{
      binary:=typedIRRecoverFormalAt(owner,def)
      if def.index!=j-1||def.index<2||binary.Op!=IRBinary||binary.Token!=token.ADD||binary.Span!=i.Span||binary.Type!=row.Type||
         len(binary.Inputs)!=2||len(binary.Results)!=1||binary.Results[0]!=v{return fail()}
      left,leftOK:=typedIRRecoverFormalUniqueDef(owner,binary.Inputs[0])
      right,rightOK:=typedIRRecoverFormalUniqueDef(owner,binary.Inputs[1])
      if !leftOK||!rightOK||left.block!=block.ID||right.block!=block.ID||
         left.index!=def.index-1||right.index!=def.index-2||!seenCompound[left]||
         !typedIRRecoverFormalSoleUse(owner,binary.Inputs[0],def)||!typedIRRecoverFormalSoleUse(owner,binary.Inputs[1],def)||
         !mark(def){return fail()}
      delete(seenCompound,left);constantAt=right
     }
     c:=typedIRRecoverFormalAt(owner,constantAt);tv:=pkg.Info.Types[w.rhs]
     if c.Op!=IRConst||c.Span!=p.SpanNode(ast.Unparen(w.rhs))||len(c.Results)!=1||c.Constant==nil||c.Constant.Kind()!=tv.Value.Kind()||
        !constant.Compare(c.Constant,token.EQL,tv.Value)||!types.Identical(typedIRRecoverFormalValue(p,owner,c.Results[0]),obj.Type())||
        !mark(constantAt)||!mark(at){return fail()}
     seenWrites[i.Span]=true
    default:return fail()
    }
   }
  }}
  for _,pl:=range owner.Places[1:]{if pl.Symbol==slot&&!seenPlace[owner][pl.ID]{return fail()}}
 }
 if declareAt<0||len(seenWrites)!=len(writes)||len(seenReads)!=len(reads)||len(seenPanics)!=len(sourcePanics)||len(seenPrints)!=len(sourcePrints)||len(seenCompound)!=0{return fail()}
 // Seal the one actual directly deferred observer before any selected
 // captured transaction, including its source spans and physical output.
 if !typedIRRecoverCapturedFormalObserver(p,q,helper,mark){return fail()}
 return receipt,true
}

// The captured route grants only the actual one-shot defer/observer
// shape. Its existing recovery plan still owns the unwind semantics.
func typedIRRecoverCapturedFormalObserver(p *IRProgram,q *typedIRInterfacePlanner,helper *IRFunction,mark func(typedIRRecoverSite)bool)bool{
 if helper==nil||helper.Body==nil||len(helper.Body.List)!=2||len(helper.Blocks)!=2||helper.Entry!=1{return false}
 deferred,ok:=helper.Body.List[0].(*ast.DeferStmt)
 if !ok||deferred.Call==nil{return false}
 literal,ok:=ast.Unparen(deferred.Call.Fun).(*ast.FuncLit)
 if !ok||len(literal.Body.List)!=1{return false}
 instrs:=helper.Blocks[1].Instrs
 var binding typedIRRecoverLiteral
 count:=0
 for j,i:=range instrs{
  if i.Op!=IRMakeClosure||i.Span!=p.SpanNode(deferred.Call.Fun)||j+1>=len(instrs){continue}
  form,reg:=typedIRRecoverSite{helper,1,j},typedIRRecoverSite{helper,1,j+1}
  actual,ok:=typedIRRecoverLiteralBinding(p,q,helper,form,reg,i,instrs[j+1])
  if !ok||!mark(form)||!mark(reg){return false}
  binding=actual;count++
 }
 if count!=1||!typedIRRecoverCapturedFormalFrame(binding.target)||binding.target.Body!=literal.Body{return false}
 return typedIRRecoverObservationPrint(p,binding.target,mark)
}

// Exact observation print is independent of how this frame was entered.
// Its direct or ordinary/nonactive role is authenticated by the caller.
// Independent live source identity for ordinary lexical uses. Cached
// Uses alone does not prove the current spelling or innermost binding.
func typedIRRecoverCurrentLexicalObjectUse(pkg *Package,id *ast.Ident,object types.Object)bool{
 if pkg==nil||pkg.Type==nil||pkg.Info==nil||id==nil||!id.Pos().IsValid()||object==nil{return false}
 v:=reflect.ValueOf(object)
 if v.Kind()!=reflect.Ptr||v.IsNil()||id.Name!=object.Name()||pkg.Info.Uses[id]!=object||pkg.Info.Defs[id]!=nil{return false}
 scope:=pkg.Type.Scope().Innermost(id.Pos());if scope==nil{return false}
 _,live:=scope.LookupParent(id.Name,id.Pos())
 return live==object
}

func typedIRRecoverObservationPrint(p *IRProgram,f *IRFunction,mark func(typedIRRecoverSite)bool)bool{
 if !typedIRRecoverCapturedFormalFrame(f)||len(f.Body.List)!=1{return false}
 pkg:=p.SourcePackage(f.Package)
 stmt,ok:=f.Body.List[0].(*ast.ExprStmt)
 if !ok||pkg==nil||pkg.Info==nil{return false}
 print,ok:=ast.Unparen(stmt.X).(*ast.CallExpr)
 if !ok||len(print.Args)!=2||print.Ellipsis.IsValid(){return false}
 printID,ok:=ast.Unparen(print.Fun).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,printID,types.Universe.Lookup("println")){return false}
 label:=pkg.Info.Types[print.Args[0]]
 if label.Value==nil||label.Value.Kind()!=constant.String||!typedIRRecoverCurrentScalarConstant(p,pkg,print.Args[0]){return false}
 comparison,ok:=ast.Unparen(print.Args[1]).(*ast.BinaryExpr)
 if !ok||comparison.Op!=token.NEQ&&comparison.Op!=token.EQL{return false}
 sourceRecover,ok:=ast.Unparen(comparison.X).(*ast.CallExpr)
 nilID,nilOK:=ast.Unparen(comparison.Y).(*ast.Ident)
 if !ok||!nilOK||!typedIRRecoverCurrentLexicalObjectUse(pkg,nilID,types.Universe.Lookup("nil"))||len(sourceRecover.Args)!=0||sourceRecover.Ellipsis.IsValid(){return false}
 recoverID,ok:=ast.Unparen(sourceRecover.Fun).(*ast.Ident)
 if !ok||!typedIRRecoverCurrentLexicalObjectUse(pkg,recoverID,types.Universe.Lookup("recover")){return false}
 ops:=f.Blocks[1].Instrs
 if len(ops)!=4{return false}
 c,r,n,out:=ops[0],ops[1],ops[2],ops[3]
 if c.Op!=IRConst||c.Constant==nil||c.Constant.Kind()!=constant.String||!constant.Compare(c.Constant,token.EQL,label.Value)||
    c.Span!=p.SpanNode(ast.Unparen(print.Args[0]))||len(c.Results)!=1||len(c.Inputs)+len(c.Places)!=0||
    r.Op!=IRCall||r.Symbol==0||int(r.Symbol)>=len(p.Symbols)||p.Symbols[r.Symbol].Object!=types.Universe.Lookup("recover")||
    p.Symbols[r.Symbol].Kind!=IRSymbolBuiltin||typedIRRecoverSourceCall(p,f,r,false)!=sourceRecover||
    len(r.Inputs)+len(r.Places)!=0||len(r.Results)!=1||!typedIRRecoveryObservationType(typedIRRecoverFormalValue(p,f,r.Results[0]))||
    n.Op!=IRIsNil||n.Token!=comparison.Op||n.Span!=p.SpanNode(comparison)||len(n.Inputs)!=1||n.Inputs[0]!=r.Results[0]||
    len(n.Results)!=1||len(n.Places)!=0||!types.Identical(typedIRRecoverFormalValue(p,f,n.Results[0]),types.Typ[types.Bool])||
    out.Op!=IRCall||out.Symbol==0||int(out.Symbol)>=len(p.Symbols)||p.Symbols[out.Symbol].Object!=types.Universe.Lookup("println")||
    p.Symbols[out.Symbol].Kind!=IRSymbolBuiltin||typedIRRecoverSourceCall(p,f,out,false)!=print||
    len(out.Inputs)!=2||out.Inputs[0]!=c.Results[0]||out.Inputs[1]!=n.Results[0]||len(out.Results)+len(out.Places)!=0{return false}
 if !types.Identical(typedIRRecoverFormalValue(p,f,c.Results[0]),types.Typ[types.String])&&
    !types.Identical(typedIRRecoverFormalValue(p,f,c.Results[0]),types.Typ[types.UntypedString]){return false}
 for j,v:=range []IRValueID{c.Results[0],r.Results[0],n.Results[0]}{
  def,ok:=typedIRRecoverFormalUniqueDef(f,v)
  consumer:=3;if j==1{consumer=2}
  if !ok||def!=(typedIRRecoverSite{f,1,j})||!typedIRRecoverFormalSoleUse(f,v,typedIRRecoverSite{f,1,consumer}){return false}
 }
 for j:=range ops{if !mark(typedIRRecoverSite{f,1,j}){return false}}
 return true
}

func(s *typedIRRecoverFormalPlan) capturedFrame(f *IRFunction)*typedIRRecoverCapturedFormalReceipt{
 if s==nil||f==nil{return nil}
 if proof:=s.capturedOwners[f];proof!=nil{return proof}
 for _,proof:=range s.captured{if proof!=nil&&proof.target==f{return proof}}
 return nil
}
func(s *typedIRRecoverFormalPlan) ordinaryCapturedFormation(p *IRProgram,k typedIRRecoverSite,i IRInstr)bool{
 if s==nil{return false}
 proof:=s.captured[k]
 return proof!=nil&&proof.formation==k&&proof.owner==k.owner&&proof.target!=nil&&i.Op==IRMakeClosure&&
    reflect.DeepEqual(s.formations[k],i)&&typedIRRecoverExactInstruction(p,k,i)
}

// This new ordinary capture route proves only its original one-shot
// helper and directly deferred recover observation. The generic outer
// frame/operation, queue and acyclic call census still owns all actual
// unrelated effects and does not borrow this cell receipt as authority.
func(s *typedIRRecoverFormalPlan) capturedClosed(plan *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
 if s==nil||len(s.captured)==0{return true}
 if len(s.captured)>1{return s.multiCapturedClosed(plan,frames,pending)}
 if plan==nil||plan.program!=s.program||plan.formals!=s||len(s.captured)!=1||len(s.capturedOwners)!=1||
    plan.combinedInit!=nil||plan.sliceIndexes!=nil||
    len(plan.constantReceivers)+len(plan.interfaceFrames)+len(plan.interfaceTrapSites)+len(plan.errorProjections)+len(pending)+
    len(plan.named)+len(plan.namedRegistrations)+len(plan.nilCalls)+len(plan.divisions)+len(plan.shifts)!=0||
    len(plan.literals)!=1||len(plan.formations)!=1||len(plan.registrations)!=1||len(plan.defers)!=1||
    len(plan.recoverCalls)!=1||len(plan.panicCalls)>1{return false}
 for _,proof:=range s.captured{
    if proof==nil||proof.owner==nil||proof.target==nil||proof.helper==nil||
       s.capturedOwners[proof.owner]!=proof{return false}
    carrier:=proof.carrier
    if carrier==nil&&plan.transparent!=nil||carrier!=nil&&(plan.transparent==nil||plan.transparent.carrier!=carrier||len(plan.panicCalls)!=0){return false}
    owner,helper,target:=frames[proof.owner],frames[proof.helper],frames[proof.target]
    if owner==nil||helper==nil||target==nil||len(helper.calls)!=1||helper.calls[0]!=proof.target||
       helper.defers!=1||len(helper.literals)!=1||len(helper.callbacks)!=0||
       len(target.callbacks)+len(target.funcTargets)+len(target.literals)+len(target.recoverSites)!=0||target.defers!=0{return false}
    if carrier==nil&&len(target.calls)!=0||carrier!=nil&&(len(target.calls)!=1||target.calls[0]!=carrier.leaf.owner){return false}
    outgoing:=0
    for _,callee:=range owner.calls{if callee==proof.helper{outgoing++}}
    if outgoing!=1{return false}
    literal:=helper.literals[0]
    binding,ok:=plan.literals[literal]
    if !ok||literal==proof.target||binding.target!=literal||binding.registration.owner!=proof.helper||
       plan.registrations[binding.registration]!=binding{return false}
    observer:=frames[literal]
    if observer==nil||observer.defers!=0||len(observer.recoverSites)!=1||
       len(observer.calls)+len(observer.callbacks)+len(observer.funcTargets)+len(observer.literals)+len(observer.panicSites)!=0{return false}
    for f,frame:=range frames{
       if frame==nil||len(frame.nilSites)+len(frame.callNilSites)!=0||frame.transparentTrap!=(carrier!=nil&&f==carrier.leaf.owner)||
          len(frame.divisionSites)+len(frame.shiftSites)+len(frame.sliceIndexSites)+len(frame.sliceViewSites)+len(frame.interfaceTrapSites)!=0{return false}
       if f!=proof.helper&&frame.defers!=0||f!=literal&&len(frame.recoverSites)!=0||
          f!=proof.target&&len(frame.panicSites)!=0{return false}
    }
    for site:=range plan.panicCalls{if site.owner!=proof.target{return false}}
    for site:=range plan.recoverCalls{if site.owner!=literal{return false}}
 }
 return true
}
