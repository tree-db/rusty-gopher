package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Distinct provisional pointer-literal proof. Do not change the normal
// immutable value Send predicate or the checked shared empty-interface
// mode. First scope is a freshly formed, stable local pointer to a
// concrete nonrecursive record of scalar and fresh buffered channels.
type typedIRStablePointerCaptureProof struct{
 declaration *ast.AssignStmt
 initial *ast.UnaryExpr
 literal *ast.CompositeLit
 owner *ast.FuncDecl
 worker *ast.FuncLit
 spawn *ast.GoStmt
 record *types.Named
 fields []typedIRStablePointerField
 reads map[*ast.SelectorExpr]typedIRStablePointerRead
}
type typedIRStablePointerField struct{
 index int
 value ast.Expr
 channel *ast.CallExpr
}
type typedIRStablePointerRead struct{
 ident *ast.Ident
 index int
 worker bool
 channelConsumer ast.Node
}
func typedIRStablePointerScalar(t types.Type)bool{
 if t==nil{return false}
 b,ok:=types.Unalias(t).Underlying().(*types.Basic)
 return ok&&b.Kind()!=types.Uintptr&&b.Info()&types.IsUntyped==0&&b.Info()&(types.IsInteger|types.IsBoolean)!=0
}
func typedIRStablePointerRecord(t types.Type)*types.Named{
 if t==nil{return nil}
 ptr,ok:=types.Unalias(t).(*types.Pointer);if !ok{return nil}
 n,ok:=types.Unalias(ptr.Elem()).(*types.Named)
 if !ok||n.Obj()==nil||n.Obj().Pkg()==nil||!n.Obj().Pkg().Complete()||
  n.Obj().Parent()!=n.Obj().Pkg().Scope()||n.Obj().Pkg().Scope().Lookup(n.Obj().Name())!=n.Obj()||n.TypeParams().Len()!=0{return nil}
 row,ok:=n.Underlying().(*types.Struct);if !ok||row.NumFields()<2||row.NumFields()>8{return nil}
 scalar,channels:=0,0
 for j:=0;j<row.NumFields();j++{
  f:=row.Field(j)
  if f.Embedded()||f.Name()=="_"||f.Pkg()!=n.Obj().Pkg(){return nil}
  if typedIRStablePointerScalar(f.Type()){scalar++;continue}
  ch,ok:=types.Unalias(f.Type()).Underlying().(*types.Chan)
  if !ok||ch.Dir()!=types.SendRecv||!typedIRStablePointerScalar(ch.Elem()){return nil}
  channels++
 }
 if scalar==0||channels==0{return nil};return n
}
func typedIRStablePointerFieldRead(pkg *Package,parents map[ast.Node]ast.Node,x *ast.SelectorExpr,channel bool)bool{
 var node ast.Node=x
 for {
  if par,ok:=parents[node].(*ast.ParenExpr);ok&&par.X==node{node=par;continue}
  if channel{
   switch p:=parents[node].(type){
   case *ast.SendStmt:return p.Chan==node
   case *ast.UnaryExpr:return p.X==node&&p.Op==token.ARROW
   default:return false
   }
  }
  switch p:=parents[node].(type){
  case *ast.BinaryExpr:if p.X!=node&&p.Y!=node{return false};node=p
  case *ast.UnaryExpr:
   if p.X!=node{return false}
   switch p.Op{case token.ADD,token.SUB,token.XOR,token.NOT:node=p;default:return false}
  case *ast.AssignStmt:return !irGoExprIn(p.Lhs,node)&&irGoExprIn(p.Rhs,node)
  case *ast.ValueSpec:return irGoExprIn(p.Values,node)
  case *ast.SendStmt:return p.Value==node
  case *ast.IfStmt:return p.Cond==node
  case *ast.CallExpr:
   id,_:=ast.Unparen(p.Fun).(*ast.Ident);if id==nil||!irGoExprIn(p.Args,node){return false}
   obj:=pkg.Info.Uses[id]
   return obj==types.Universe.Lookup("print")||obj==types.Universe.Lookup("println")
  default:return false
  }
 }
}
func typedIRStablePointerCapture(pkg *Package,capture typedIRCapture,literal *ast.FuncLit)(*typedIRStablePointerCaptureProof,bool){
 if pkg==nil||pkg.Info==nil||pkg.Type==nil||pkg.Type.Name()!="main"||len(pkg.Type.Imports())!=0||
  capture.Var==nil||capture.Var.Pkg()!=pkg.Type||capture.Var.IsField()||!capture.SharedCell||capture.Iteration!=typedIRCaptureOrdinary||
  literal==nil||literal.Body==nil||literal.Type==nil||literal.Type.Params==nil||len(literal.Type.Params.List)!=0||
  literal.Type.Results!=nil&&len(literal.Type.Results.List)!=0{return nil,false}
 record:=typedIRStablePointerRecord(capture.Type)
 if record==nil||record.Obj().Pkg()!=pkg.Type||!types.Identical(capture.Var.Type(),capture.Type){return nil,false}
 owner,ok:=capture.Owner.(*ast.FuncDecl)
 if !ok||owner.Recv!=nil||owner.Body==nil||owner.Name.Name!="main"||pkg.Info.Defs[owner.Name]!=pkg.Type.Scope().Lookup("main"){return nil,false}
 id,ok:=capture.Declaration.(*ast.Ident);if !ok||pkg.Info.Defs[id]!=capture.Var{return nil,false}
 var parents map[ast.Node]ast.Node
 for _,file:=range pkg.Files{if file.Pos()<=id.Pos()&&id.End()<=file.End(){
  if parents!=nil{return nil,false};parents=parentNodes(file)
 }}
 if parents==nil||typedIRNearestOwner(parents,id)!=owner{return nil,false}
 var fun ast.Node=literal
 for {par,ok:=parents[fun].(*ast.ParenExpr);if !ok{break};fun=par}
 call,ok:=parents[fun].(*ast.CallExpr)
 if !ok||call.Fun!=fun||len(call.Args)!=0||call.Ellipsis.IsValid(){return nil,false}
 spawn,ok:=parents[call].(*ast.GoStmt);if !ok||spawn.Call!=call{return nil,false}
 decl,ok:=parents[id].(*ast.AssignStmt)
 if !ok||decl.Tok!=token.DEFINE||len(decl.Lhs)!=1||decl.Lhs[0]!=id||len(decl.Rhs)!=1||
  parents[decl]!=owner.Body||parents[spawn]!=owner.Body||decl.End()>=spawn.Pos(){return nil,false}
 initial,ok:=ast.Unparen(decl.Rhs[0]).(*ast.UnaryExpr)
 if !ok||initial.Op!=token.AND||!types.Identical(pkg.Info.TypeOf(initial),capture.Type){return nil,false}
 comp,ok:=ast.Unparen(initial.X).(*ast.CompositeLit)
 row:=record.Underlying().(*types.Struct)
 if !ok||comp.Type==nil||!types.Identical(pkg.Info.TypeOf(comp.Type),record)||len(comp.Elts)!=row.NumFields(){return nil,false}
 result:=&typedIRStablePointerCaptureProof{declaration:decl,initial:initial,literal:comp,owner:owner,worker:literal,spawn:spawn,record:record,reads:map[*ast.SelectorExpr]typedIRStablePointerRead{}}
 seen:=map[int]bool{}
 for _,element:=range comp.Elts{
  kv,ok:=element.(*ast.KeyValueExpr);if !ok{return nil,false}
  key,ok:=ast.Unparen(kv.Key).(*ast.Ident);if !ok{return nil,false}
  field,ok:=pkg.Info.Uses[key].(*types.Var);if !ok{return nil,false}
  index:=-1
  for j:=0;j<row.NumFields();j++{if row.Field(j)==field{index=j}}
  if index<0||seen[index]{return nil,false};seen[index]=true
  f:=typedIRStablePointerField{index:index,value:kv.Value}
  if typedIRStablePointerScalar(field.Type()){
   tv:=pkg.Info.Types[kv.Value]
   if tv.Value==nil{return nil,false}
  }else{
   makeCall,ok:=ast.Unparen(kv.Value).(*ast.CallExpr)
   if !ok||len(makeCall.Args)!=2||makeCall.Ellipsis.IsValid()||!types.Identical(pkg.Info.TypeOf(makeCall),field.Type())||
    !types.Identical(pkg.Info.TypeOf(makeCall.Args[0]),field.Type()){return nil,false}
   builtin,ok:=ast.Unparen(makeCall.Fun).(*ast.Ident)
   if !ok||pkg.Info.Uses[builtin]!=types.Universe.Lookup("make"){return nil,false}
   cap:=pkg.Info.Types[makeCall.Args[1]].Value
   if cap==nil||cap.Kind()!=constant.Int{return nil,false}
   n,exact:=constant.Int64Val(cap);if !exact||n<1||n>64{return nil,false}
   f.channel=makeCall
  }
  result.fields=append(result.fields,f)
 }
 defs,parentReads,workerReads:=0,0,0
 for n,obj:=range pkg.Info.Defs{if obj==capture.Var{if n!=id{return nil,false};defs++}}
 for n,obj:=range pkg.Info.Uses{
  if obj!=capture.Var{continue}
  sel,ok:=parents[n].(*ast.SelectorExpr)
  if !ok||sel.X!=n{return nil,false}
  selection:=pkg.Info.Selections[sel]
  if selection==nil||selection.Kind()!=types.FieldVal||!selection.Indirect()||len(selection.Index())!=1||
   !types.Identical(selection.Recv(),capture.Type){return nil,false}
  index:=selection.Index()[0]
  if index<0||index>=row.NumFields()||selection.Obj()!=row.Field(index)||pkg.Info.Uses[sel.Sel]!=selection.Obj()||
   !typedIRStablePointerFieldRead(pkg,parents,sel,!typedIRStablePointerScalar(row.Field(index).Type())){return nil,false}
  worker:=false
  switch actual:=typedIRNearestOwner(parents,n);actual{
  case owner:parentReads++
  case literal:worker=true;workerReads++
  default:return nil,false
  }
  if _,duplicate:=result.reads[sel];duplicate{return nil,false}
  read:=typedIRStablePointerRead{ident:n,index:index,worker:worker}
  if !typedIRStablePointerScalar(row.Field(index).Type()){
   var node ast.Node=sel
   for {par,ok:=parents[node].(*ast.ParenExpr);if !ok{break};node=par}
   read.channelConsumer=parents[node]
  }
  result.reads[sel]=read
 }
 if defs!=1||parentReads==0||workerReads==0{return nil,false}
 // First scope one literal worker, no second closure, escape or
 // cross-owner source body. Actual complete IR owner inverse follows.
 clean:=true;goCount,literalCount:=0,0
 ast.Inspect(owner.Body,func(n ast.Node)bool{
  if n==nil||!clean{return false}
  switch x:=n.(type){
  case *ast.GoStmt:goCount++;if x!=spawn{clean=false}
  case *ast.FuncLit:literalCount++;if x!=literal{clean=false}
  }
  return clean
 })
 if !clean||goCount!=1||literalCount!=1{return nil,false}
 return result,true
}

func typedIRStablePointerIRType(p *IRProgram,id IRTypeID,want types.Type)bool{
 return p!=nil&&id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,want)
}
func typedIRStablePointerIRValue(p *IRProgram,f *IRFunction,id IRValueID,want types.Type,span IRSpan)bool{
 return f!=nil&&id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==span&&typedIRStablePointerIRType(p,f.Values[id].Type,want)
}
func typedIRStablePointerIRRoot(p *IRProgram,f *IRFunction,place IRPlaceID,slot IRSymbolID,want types.Type,span IRSpan)bool{
 if f==nil||place==0||int(place)>=len(f.Places){return false}
 pl:=f.Places[place]
 return pl.ID==place&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&
  pl.Span==span&&typedIRStablePointerIRType(p,pl.Type,want)&&pl.Type==p.Symbols[slot].Type
}
func typedIRStablePointerPlainOp(i IRInstr)bool{
 return i.Symbol==0&&i.Instance==0&&i.Callee==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&
  len(i.FieldPath)==0&&!i.Spread&&!i.Ellipsis&&i.Token==0&&i.BoundMask==0&&i.Index==0&&i.Constant==nil&&len(i.SelectCases)==0
}

// Actual source-to-physical inverse: the sole fresh root initializer,
// ordered capture sample, and every original indirect field lens. A
// by-reference lexical cell can become an immutable sampled pointer
// only because neither root rebinding nor pointee write/escape exists.
func typedIRStablePointerCaptureIR(b *typedIRInstanceBindings,owner,target *IRFunction,launch IRInstr,capture typedIRCapture,slot IRSymbolID,proof *typedIRStablePointerCaptureProof)bool{
 if b==nil||b.Program==nil||b.Graph==nil||owner==nil||target==nil||proof==nil||owner==target{return false}
 p:=b.Program
 if p.Entry!=owner.Symbol||owner.Decl!=proof.owner||owner.Closure!=0||len(owner.Captures)!=0||
  target.Decl!=nil||target.Body!=proof.worker.Body||target.Closure!=launch.Closure||target.Symbol!=launch.Symbol||
  len(target.Captures)!=1||target.Captures[0]!=slot||len(target.CapturedCells)!=0||len(target.Params)!=0||len(target.Results)!=0||
  len(owner.CapturedCells)!=1||owner.CapturedCells[0]!=slot||slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=capture.Var||
  !typedIRStablePointerIRType(p,p.Symbols[slot].Type,capture.Type)||b.locals[owner.Instance][capture.Var]!=slot||
  launch.Op!=IRGoClosure||launch.Index!=1||len(launch.Inputs)!=1||len(launch.Places)!=1||launch.Span!=p.SpanNode(proof.spawn.Call)||
  !typedIRWorkerLocalCells(b,owner)||!typedIRWorkerLocalCells(b,target){return false}
 if len(p.Functions)!=2{return false}
 for _,f:=range p.Functions{if f!=owner&&f!=target{return false}}
 source:=p.SourcePackage(owner.Package)
 if source==nil||source.Info==nil||source!=p.SourcePackage(target.Package){return false}
 row:=proof.record.Underlying().(*types.Struct)
 for _,sym:=range p.Symbols[1:]{if sym.Kind==IRSymbolVar&&sym.ID!=slot&&typedIRStablePointerIRType(p,sym.Type,capture.Type){return false}}
 selectors:=map[IRSpan]*ast.SelectorExpr{}
 for sel,read:=range proof.reads{
  span:=p.SpanNode(read.ident)
  if span.File==0||selectors[span]!=nil||sel==nil{return false};selectors[span]=sel
 }
 used:=map[*ast.SelectorExpr]bool{}
 initialSpan:=p.SpanNode(proof.initial)
 declSpan:=p.SpanNode(proof.declaration)
 literalSpan:=p.SpanNode(proof.worker)
 initSeen,declareSeen,storeSeen,captureSeen,launchSeen:=0,0,0,0,0
 var declarePoint,initPoint,launchPoint typedIRSharedDynamicPoint
 for _,f:=range []*IRFunction{owner,target}{
  frame:=typedIRSharedDynamicFrameFor(f);if frame==nil{return false}
  values:=map[IRValueID]bool{}
  rootPlaces:=map[IRPlaceID]bool{}
  placeUses:=map[IRPlaceID]int{}
  valueUses:=map[IRValueID]int{}
  for _,block:=range f.Blocks[1:]{
   for _,v:=range block.Term.Inputs{valueUses[v]++}
   for _,i:=range block.Instrs{
    for _,v:=range i.Inputs{valueUses[v]++}
    if i.Callee!=0{valueUses[i.Callee]++}
    for _,pl:=range i.Places{placeUses[pl]++}
    for _,r:=range i.SelectCases{if r.Channel!=0{valueUses[r.Channel]++};if r.Send!=0{valueUses[r.Send]++}}
   }
  }
  for _,pl:=range f.Places[1:]{if pl.Parent!=0{placeUses[pl.Parent]++};if pl.Base!=0{valueUses[pl.Base]++};if pl.Index!=0{valueUses[pl.Index]++}}
  var parentReads []typedIRSharedDynamicPoint
  for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
   point:=typedIRSharedDynamicPoint{block:block.ID,at:at}
   if i.Symbol==slot{
    if f!=owner||i.Op!=IRDeclare||i.Span!=declSpan||i.Type!=p.Symbols[slot].Type||len(i.Results)+len(i.Inputs)+len(i.Places)!=0||declareSeen!=0{return false}
    declareSeen++;declarePoint=point
   }
   if i.Op==IRGoClosure{
    if f!=owner||launchSeen!=0||!typedIRRecoverExactInstruction(p,typedIRRecoverSite{owner:f,block:block.ID,index:at},launch){return false}
    launchSeen++;launchPoint=point
   }
   for _,place:=range i.Places{
    if place==0||int(place)>=len(f.Places){return false}
    pl:=f.Places[place]
    if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot{continue}
    switch i.Op{
    case IRStore:
     if f!=owner||storeSeen!=0||i.Span!=declSpan||len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0||
      !typedIRStablePointerIRRoot(p,f,place,slot,capture.Type,p.SpanNode(proof.declaration.Lhs[0]))||placeUses[place]!=1{return false}
     v:=i.Inputs[0];producer,ok:=frame.defs[v];op:=producer.op
     if !ok||initSeen!=0||!frame.pointBefore(producer,point)||op.Op!=IRComposite||!typedIRStablePointerPlainOp(op)||
      op.Span!=initialSpan||!typedIRStablePointerIRType(p,op.Type,capture.Type)||len(op.Results)!=1||op.Results[0]!=v||
      !typedIRStablePointerIRValue(p,f,v,capture.Type,initialSpan)||valueUses[v]!=1||len(op.Places)!=0||
      len(op.Inputs)!=len(proof.fields)||len(op.CompositeKeys)!=len(proof.fields){return false}
     for j,field:=range proof.fields{
      if len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=field.index{return false}
      want:=row.Field(field.index).Type()
      key:=op.Inputs[j];sample,ok:=frame.defs[key]
      fieldExpr:=ast.Unparen(field.value)
      if !ok||!frame.pointBefore(sample,producer)||!typedIRStablePointerIRValue(p,f,key,want,p.SpanNode(fieldExpr))||
       valueUses[key]!=1||len(sample.op.Results)!=1||sample.op.Results[0]!=key{return false}
      if field.channel==nil{
       tv:=source.Info.Types[fieldExpr]
       if sample.op.Op!=IRConst||sample.op.Constant==nil||tv.Value==nil||sample.op.Constant.Kind()!=tv.Value.Kind()||
        !constant.Compare(sample.op.Constant,token.EQL,tv.Value){return false}
      }else{
       m:=sample.op
       if m.Op!=IRMake||m.Symbol==0||int(m.Symbol)>=len(p.Symbols)||p.Symbols[m.Symbol].Object!=types.Universe.Lookup("make")||
        len(m.Inputs)!=1||len(m.Places)!=0||!typedIRStablePointerIRType(p,m.Type,want){return false}
       capExpr:=ast.Unparen(field.channel.Args[1])
       checked:=source.Info.Types[capExpr]
       if checked.Type==nil{return false}
       integer,ok:=types.Unalias(checked.Type).Underlying().(*types.Basic)
       if !ok||integer.Kind()==types.Uintptr||integer.Info()&types.IsUntyped!=0||integer.Info()&types.IsInteger==0{return false}
       capacity:=m.Inputs[0];capDef,ok:=frame.defs[capacity];cap:=checked.Value
       if !ok||!frame.pointBefore(capDef,sample)||valueUses[capacity]!=1||capDef.op.Op!=IRConst||capDef.op.Constant==nil||cap==nil||
        capDef.op.Constant.Kind()!=constant.Int||cap.Kind()!=constant.Int||!constant.Compare(capDef.op.Constant,token.EQL,cap)||
        !typedIRStablePointerIRValue(p,f,capacity,checked.Type,p.SpanNode(capExpr)){return false}
      }
     }
     values[v]=true;rootPlaces[place]=true;initSeen++;storeSeen++;initPoint=point
    case IRLoad:
     if len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||!typedIRStablePointerPlainOp(i){return false}
     v:=i.Results[0]
     if values[v]||!typedIRStablePointerIRValue(p,f,v,capture.Type,i.Span)||i.Type!=p.Symbols[slot].Type||valueUses[v]!=1{return false}
     values[v]=true;rootPlaces[place]=true
     if f==owner&&v==launch.Inputs[0]{
      if captureSeen!=0||place!=launch.Places[0]||i.Span!=literalSpan||
       !typedIRStablePointerIRRoot(p,f,place,slot,capture.Type,literalSpan)||placeUses[place]!=2{return false}
      captureSeen++;parentReads=append(parentReads,point);continue
     }
     sel:=selectors[i.Span];read,ok:=proof.reads[sel]
     if !ok||used[sel]||read.worker!=(f==target)||placeUses[place]!=1||
      !typedIRStablePointerIRRoot(p,f,place,slot,capture.Type,p.SpanNode(read.ident)){return false}
     if f==owner{parentReads=append(parentReads,point)}
     selectionSpan:=p.SpanNode(sel)
     var deref,field IRPlaceID
     for _,x:=range f.Places[1:]{if x.Base==v{
      if deref!=0||x.Kind!=IRPlaceDeref||x.Parent!=0||x.Index!=0||x.Symbol!=0||len(x.Field)!=0||x.Span!=selectionSpan||
       !typedIRStablePointerIRType(p,x.Type,proof.record){return false};deref=x.ID
     }}
     if deref==0||placeUses[deref]!=1{return false}
     want:=row.Field(read.index).Type()
     for _,x:=range f.Places[1:]{if x.Parent==deref{
      if field!=0||x.Kind!=IRPlaceField||x.Base!=0||x.Index!=0||x.Symbol!=0||len(x.Field)!=1||x.Field[0]!=read.index||
       x.Span!=selectionSpan||!typedIRStablePointerIRType(p,x.Type,want){return false};field=x.ID
     }}
     if field==0||placeUses[field]!=1{return false}
     loads:=0;var fieldValue IRValueID;var fieldPoint typedIRSharedDynamicPoint
     for _,bb:=range f.Blocks[1:]{for jj,x:=range bb.Instrs{for _,arg:=range x.Places{if arg==field{
      fp:=typedIRSharedDynamicPoint{block:bb.ID,at:jj}
      if loads!=0||x.Op!=IRLoad||!typedIRStablePointerPlainOp(x)||len(x.Places)!=1||len(x.Inputs)!=0||len(x.Results)!=1||x.Span!=selectionSpan||
       !typedIRStablePointerIRType(p,x.Type,want)||!typedIRStablePointerIRValue(p,f,x.Results[0],want,selectionSpan)||!frame.pointBefore(point,fp){return false}
      loads++;fieldValue=x.Results[0];fieldPoint=fp
     }}}}
     if loads!=1{return false}
     if read.channelConsumer!=nil{
      if valueUses[fieldValue]!=1{return false}
      consumers:=0
      for _,bb:=range f.Blocks[1:]{for jj,x:=range bb.Instrs{if len(x.Inputs)!=0&&x.Inputs[0]==fieldValue{
       if x.Span!=p.SpanNode(read.channelConsumer)||!frame.pointBefore(fieldPoint,typedIRSharedDynamicPoint{block:bb.ID,at:jj}){return false}
       switch read.channelConsumer.(type){case *ast.SendStmt:if x.Op!=IRChanSend{return false};case *ast.UnaryExpr:if x.Op!=IRChanRecv{return false};default:return false}
       consumers++
      }}}
      if consumers!=1{return false}
     }
     used[sel]=true
    case IRGoClosure:
     if f!=owner||place!=launch.Places[0]||!rootPlaces[place]{return false}
    default:return false
    }
   }
  }}
  unusedRoot:=0
  for _,pl:=range f.Places[1:]{
   if pl.Symbol!=slot&&!typedIRStablePointerIRType(p,pl.Type,capture.Type){continue}
   if rootPlaces[pl.ID]{continue}
   // Permit only the original unused lexical declaration placeholder.
   if f!=owner||unusedRoot!=0||placeUses[pl.ID]!=0||!typedIRStablePointerIRRoot(p,f,pl.ID,slot,capture.Type,p.SpanNode(proof.declaration.Lhs[0])){return false};unusedRoot++
  }
  for _,v:=range f.Values[1:]{if typedIRStablePointerIRType(p,v.Type,capture.Type)&&!values[v.ID]{return false}}
  for group,ids:=range [][]IRSymbolID{f.Params,f.Locals,f.Results,[]IRSymbolID{f.Receiver},f.Captures,f.CapturedCells}{for _,id:=range ids{
   if id!=slot{continue};if f==owner&&(group==1||group==5)||f==target&&group==4{continue};return false
  }}
  if f==owner{
   if storeSeen!=1||declareSeen!=1||initSeen!=1||launchSeen!=1||captureSeen!=1||
    declarePoint.block!=initPoint.block||declarePoint.at>=initPoint.at||!frame.pointBefore(initPoint,launchPoint)||
    !typedIRSharedDynamicNoRevisit(f,initPoint.block){return false}
   for _,pt:=range parentReads{if !frame.pointBefore(initPoint,pt){return false}}
  }
 }
 return len(used)==len(proof.reads)
}
