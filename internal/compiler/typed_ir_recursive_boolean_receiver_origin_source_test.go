package compiler

import(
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

// Independently verify all original checked negated and recursively
// nested Boolean receiver forms in bound, stored, and explicit call
// contexts. The physical source proof is separate from the product
// receipt and ordinary region/emitter, including adverse actual
// source branch orientation and wrong same-type RHS sample mutations.
func TestTypedIRRecursiveBooleanReceiverOriginSource(t *testing.T){
 prefix:=`package main
type Flag bool
func(f Flag)Read(k int)int{if f{return k+10};return k}
func tick(trace []int,n int,v Flag)Flag{trace[0]=trace[0]*10+n;return v}
func worker(out chan any){out<-uint16(21)}
`
 shapes:=[]struct{name,init,receiver string;effects,diamonds,nots int}{
  {"simple","a,b,c:=Flag(true),Flag(false),Flag(true)","a&&tick(trace,1,b)",1,1,0},
  {"negated","a,b,c:=Flag(false),Flag(true),Flag(false)","!(a&&tick(trace,2,b))",1,1,1},
  {"nested-right","a,b,c:=Flag(true),Flag(false),Flag(true)","a&&(b||tick(trace,3,c))",1,2,0},
  {"nested-left","a,b,c:=Flag(true),Flag(false),Flag(true)","(a&&tick(trace,4,b))||tick(trace,5,c)",2,2,0},
 }
 for _,shape:=range shapes{for _,mode:=range []string{"bound","stored","explicit"}{t.Run(shape.name+"/"+mode,func(t *testing.T){
  expression:="("+shape.receiver+")"
  var use string
  switch mode{
  case "bound":use="result:="+expression+".Read(1);bound:=trace[0]"
  case "stored":use="keep:="+expression+".Read;bound:=trace[0];a=!a;result:=keep(1)"
  case "explicit":use="result:=Flag.Read("+expression+",1);bound:=trace[0]"
  }
  sourceText:=prefix+"func main(){trace:=[]int{0};"+shape.init+";"+use+
   ";out:=make(chan any,1);go worker(out);println(result,bound,trace[0],bool(a),bool(b),bool(c),(<-out).(uint16))}\n"
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,sourceText)
  entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
  ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
  if entry==nil||ix==nil||frame==nil{t.Fatal("actual original checked source frame missing")}
  source:=ix.base.source
  flag:=source.Type.Scope().Lookup("Flag");if flag==nil{t.Fatal("actual named checked Boolean missing")}
  typ:=flag.Type()
  slot:=func(name string)IRSymbolID{
   t.Helper();var found IRSymbolID
   for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()==name{
    if found!=0{t.Fatal("ambiguous actual source variable",name)};found=id
   }}
   if found==0{t.Fatal("actual source variable missing",name)};return found
  }
  whole:=func(id IRPlaceID,want IRSymbolID)bool{
   if id==0||int(id)>=len(entry.Places){return false};pl:=entry.Places[id]
   return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==want&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
  }
  checkedSpan:=func(expr ast.Expr,span IRSpan)bool{return span==p.SpanNode(expr)||span==p.SpanNode(ast.Unparen(expr))}
  var ctor,invoke IRInstr;var formation,callAt typedIRStaticCallablePosition
  constructors,indirectCalls,workers:=0,0,0
  for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if op.Op==IRMethodRef{constructors++;ctor=op;formation=at}
   if op.Op==IRCall&&op.Callee!=0{indirectCalls++;invoke=op;callAt=at}
   if op.Op==IRGo{workers++;worker:=p.Function(op.Symbol);if worker==nil||worker.Decl==nil||
      worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,op)!=nil{t.Fatal("actual independent worker differs")}}
  }}
  if constructors!=1||indirectCalls!=1||workers!=1||len(ctor.Results)!=1||!ix.dominates(formation,callAt){
   t.Fatal("actual method formation/invocation/worker roster differs")
  }
  selected,owner,_,ok:=ix.base.sourceLookup(ctor.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
  if !ok||owner!=source{t.Fatal("actual checked original method selection missing")}
  selector:=selected.(*ast.SelectorExpr);ref,ok:=b.Graph.Resolve(entry.Instance,selector)
  method:=p.Function(ctor.Symbol);selection:=source.Info.Selections[selector]
  if !ok||ref.DynamicInterface||ref.Selection!=selection||ref.Instance!=ctor.Instance||method==nil||
     method.Instance!=ref.Instance||method.Receiver==0||method.Decl==nil||method.Decl.Name.Name!="Read"||
     source.Info.Defs[method.Decl.Name]!=ref.Origin||!types.Identical(ref.DeclaredReceiver,typ){
   t.Fatal("actual concrete named Boolean method source/ABI differs")
  }
  var expr ast.Expr;var sampled IRValueID
  if mode=="explicit"{
   if ref.Kind!=typedIRMethodExpression||selection.Kind()!=types.MethodExpr||ctor.Receiver!=IRReceiverExplicit||len(ctor.Inputs)!=0||
      invoke.Callee!=ctor.Results[0]||len(invoke.Inputs)!=2{t.Fatal("actual explicit original MethodExpr receiver/call shape differs")}
   c,owner,_,ok:=ix.base.sourceLookup(invoke.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
   if !ok||owner!=source{t.Fatal("actual explicit call source missing")};ce:=c.(*ast.CallExpr)
   if ce.Fun!=selector||len(ce.Args)!=2{t.Fatal("actual explicit original receiver operand missing")};expr=ce.Args[0];sampled=invoke.Inputs[0]
  }else{
   if ref.Kind!=typedIRBoundMethod||selection.Kind()!=types.MethodVal||len(ctor.Inputs)!=1||len(invoke.Inputs)!=1{
    t.Fatal("actual bound original MethodVal receiver differs")
   }
   expr=selector.X;sampled=ctor.Inputs[0]
   if mode=="bound"&&invoke.Callee!=ctor.Results[0]{t.Fatal("actual immediate bound receiver invocation differs")}
   if mode=="stored"{
    if len(frame.inputUses[ctor.Results[0]])!=1||frame.nonInput[ctor.Results[0]]{t.Fatal("actual retained bound formation store census differs")}
    store,ok:=frame.instruction(frame.inputUses[ctor.Results[0]][0])
    use,yes:=ix.producer(invoke.Callee)
    if !ok||store.Op!=IRStore||len(store.Places)!=1||!whole(store.Places[0],slot("keep"))||!yes||use.Op!=IRLoad||
       len(use.Places)!=1||!whole(use.Places[0],slot("keep"))||!frame.dominates(frame.inputUses[ctor.Results[0]][0],ix.positions[invoke.Callee]){
     t.Fatal("actual retained source callable storage and later invocation differs")
    }
   }
  }
  sampledAt:=ix.positions[sampled]
  if !types.Identical(typedIRMethodSiteValueType(p,entry,sampled),typ)||sampledAt.block==0||
     mode!="explicit"&&(sampledAt.block!=formation.block||sampledAt.index+1!=formation.index)||
     mode=="explicit"&&(!frame.dominates(formation,sampledAt)||!frame.dominates(sampledAt,callAt)){
   t.Fatal("actual sampled named Boolean receiver type/chronology differs")
  }
  // Independent original physical expression proof. Derive each
  // nested short-circuit's actual temporary and branch, distinguish
  // RHS *entry* from its final result-store exit when it nests, and
  // recursively authenticate the NOT wrapper and every original
  // source read/direct effect. This is test-local, no new authority.
  receipt:=newTypedIRReceiverOriginCorridor()
  flow:=ix.explicitOriginFlow(census,frame)
  if flow==nil{t.Fatal("actual source CFG predecessor census missing")}
  effectCount,diamondCount,notCount:=0,0,0
  branchOf:=map[*ast.BinaryExpr]IRBlockID{}
  declOf:=map[*ast.BinaryExpr]typedIRStaticCallablePosition{}
  rightStores:=map[*ast.BinaryExpr]typedIRStaticCallablePosition{}
  var prove func(ast.Expr,IRValueID,typedIRStaticCallablePosition,int)
  prove=func(raw ast.Expr,id IRValueID,before typedIRStaticCallablePosition,depth int){
   t.Helper()
   if depth>32{t.Fatal("unexpected original expression nesting")}
   x:=ast.Unparen(raw);op,ok:=ix.producer(id);at:=ix.positions[id]
   sourceType:=source.Info.TypeOf(x)
   if basic,ok:=sourceType.(*types.Basic);ok&&basic.Info()&types.IsUntyped!=0&&source.Info.Types[x].Value!=nil{sourceType=types.Default(sourceType)}
   if !ok||!ix.dominates(at,before)||len(op.Results)!=1||op.Results[0]!=id||!checkedSpan(raw,op.Span)||
      sourceType==nil||!types.Identical(typedIRMethodSiteValueType(p,entry,id),sourceType){t.Fatal("actual original Boolean producer/source/type differs")}
   receipt.rows[at]=true
   switch e:=x.(type){
   case *ast.Ident:
    if op.Op!=IRLoad||len(op.Places)!=1||!whole(op.Places[0],slot(e.Name))||source.Info.Uses[e]!=p.Symbols[slot(e.Name)].Object{
     t.Fatal("actual checked Boolean/source identifier load differs")}
   case *ast.BasicLit:
    value:=source.Info.Types[e].Value
    if op.Op!=IRConst||value==nil||op.Constant==nil||!constant.Compare(value,token.EQL,op.Constant){t.Fatal("actual checked trace digit constant differs")}
   case *ast.CallExpr:
    target,ok:=typedIRRegionDirectTarget(b,entry,op)
    if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="tick"||len(op.Inputs)!=3||len(e.Args)!=3||op.Callee!=0{
     t.Fatal("actual original conditional RHS direct effect differs")}
    for j,arg:=range e.Args{
     prove(arg,op.Inputs[j],at,depth+1)
     if j>0&&!ix.dominates(ix.positions[op.Inputs[j-1]],ix.positions[op.Inputs[j]]){t.Fatal("actual conditional RHS argument source order differs")}
    }
    // Independently establish that the actual target has the
    // observable noncommuting decimal trace mutation, not merely
    // a same-signature Boolean return.
    tx:=newTypedIRStaticCallableIndex(b,target,files)
    tf:=newTypedIRRetainedMethodFrame(tx,census)
    if tx==nil||tf==nil||len(target.Params)!=3||len(target.Results)!=1{t.Fatal("actual conditional RHS target body/ABI missing")}
    wholeTarget:=func(id IRPlaceID,slot IRSymbolID)bool{
     if id==0||int(id)>=len(target.Places){return false};pl:=target.Places[id]
     return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
    }
    stores,returns:=0,0
    for _,tb:=range target.Blocks[1:]{
     for j,ti:=range tb.Instrs{if ti.Op==IRStore&&len(ti.Places)==1&&len(ti.Inputs)==1{
      pl:=target.Places[ti.Places[0]]
      base,bok:=tx.producer(pl.Base);key,kok:=tx.producer(pl.Index)
      if pl.Kind!=IRPlaceIndex||!bok||!kok||base.Op!=IRLoad||len(base.Places)!=1||!wholeTarget(base.Places[0],target.Params[0])||
         key.Op!=IRConst||key.Constant==nil{t.Fatal("actual conditional RHS trace store projected root differs")}
      zero,ok:=constant.Int64Val(key.Constant);if !ok||zero!=0{t.Fatal("actual trace index differs")}
      addition,ok:=tx.producer(ti.Inputs[0]);if !ok||addition.Op!=IRBinary||addition.Token!=token.ADD||len(addition.Inputs)!=2||
         !tf.dominates(tx.positions[ti.Inputs[0]],typedIRStaticCallablePosition{tb.ID,j}){t.Fatal("actual trace addition producer differs")}
      mul,mok:=tx.producer(addition.Inputs[0]);digit,dok:=tx.producer(addition.Inputs[1])
      if !mok||!dok||mul.Op!=IRBinary||mul.Token!=token.MUL||len(mul.Inputs)!=2||digit.Op!=IRLoad||
         len(digit.Places)!=1||!wholeTarget(digit.Places[0],target.Params[1]){t.Fatal("actual decimal effect operands differ")}
      prior,pok:=tx.producer(mul.Inputs[0]);ten,tok:=tx.producer(mul.Inputs[1])
      if !pok||!tok||prior.Op!=IRLoad||len(prior.Places)!=1||ten.Op!=IRConst||ten.Constant==nil{t.Fatal("actual old trace and multiplier differ")}
      n,ok:=constant.Int64Val(ten.Constant);oldPlace:=target.Places[prior.Places[0]]
      oldBase,ob:=tx.producer(oldPlace.Base);oldIndex,oi:=tx.producer(oldPlace.Index)
      if !ok||n!=10||oldPlace.Kind!=IRPlaceIndex||!ob||!oi||oldBase.Op!=IRLoad||len(oldBase.Places)!=1||
         !wholeTarget(oldBase.Places[0],target.Params[0])||oldIndex.Op!=IRConst||oldIndex.Constant==nil{
       t.Fatal("actual conditional RHS trace old backing/multiplier differs")}
      oldZero,ok:=constant.Int64Val(oldIndex.Constant);if !ok||oldZero!=0{t.Fatal("actual prior trace key differs")}
      stores++
     }}
     if tb.Term.Kind==IRReturn&&len(tb.Term.Inputs)==1{
      op,ok:=tx.producer(tb.Term.Inputs[0])
      if !ok||op.Op!=IRLoad||len(op.Places)!=1||!wholeTarget(op.Places[0],target.Params[2]){t.Fatal("actual conditional RHS Boolean value return differs")}
      returns++
     }
    }
    if stores!=1||returns!=1{t.Fatal("actual RHS trace effect/body return census differs")}
    effectCount++
   case *ast.UnaryExpr:
    if e.Op!=token.NOT||op.Op!=IRUnary||op.Token!=token.NOT||len(op.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,entry,op.Inputs[0]),typ){t.Fatal("actual exact typed logical NOT receiver wrapper differs")}
    notCount++;prove(e.X,op.Inputs[0],at,depth+1)
   case *ast.BinaryExpr:
    if e.Op!=token.LAND&&e.Op!=token.LOR||op.Op!=IRLoad||len(op.Places)!=1||at.index!=0{t.Fatal("actual checked original Boolean short-circuit result load differs")}
    pl:=entry.Places[op.Places[0]];temp:=pl.Symbol
    if temp==0||!whole(op.Places[0],temp)||p.Symbols[temp].Object!=nil||!checkedSpan(e,p.Symbols[temp].Span)||len(frame.symbolEffects[temp])!=1{
     t.Fatal("actual checked private Boolean temporary differs")}
    declAt:=frame.symbolEffects[temp][0];decl,ok:=frame.instruction(declAt)
    if !ok||decl.Op!=IRDeclare||decl.Symbol!=temp||!checkedSpan(e,decl.Span)||!frame.dominates(declAt,at){t.Fatal("actual Boolean temp declaration differs")}
    stores:=map[IRBlockID]typedIRStaticCallablePosition{};loads:=0
    for _,id:=range frame.roots[temp]{
     if !whole(id,temp)||frame.projected[id]{t.Fatal("actual Boolean temp root differs")}
     for _,pos:=range frame.placeUses[id]{
      ins,ok:=frame.instruction(pos)
      if !ok||!checkedSpan(e,ins.Span)||len(ins.Places)!=1||ins.Places[0]!=id{t.Fatal("actual Boolean temp occurrence differs")}
      switch ins.Op{
      case IRLoad:
       if pos!=at{t.Fatal("unexpected Boolean temp reload")};loads++
      case IRStore:
       if len(ins.Inputs)!=1||stores[pos.block].block!=0{t.Fatal("actual Boolean temp store differs")};stores[pos.block]=pos
      default:t.Fatal("actual unsupported Boolean temp use")
      }
     }
    }
    if loads!=1||len(stores)!=3{t.Fatal("actual complete Boolean temp store/use census differs")}
    branch:=entry.Blocks[declAt.block];term:=branch.Term
    if term.Kind!=IRBranch||len(term.Inputs)!=1||len(term.Targets)!=2||!checkedSpan(e,term.Span){
     t.Fatal("actual Boolean condition branch differs")}
    rhsEntry,skip:=term.Targets[0],term.Targets[1]
    if e.Op==token.LOR{rhsEntry,skip=skip,rhsEntry}
    initAt,skipAt:=stores[declAt.block],stores[skip]
    var rhsAt typedIRStaticCallablePosition
    for id,s:=range stores{if id!=declAt.block&&id!=skip{rhsAt=s}}
    if initAt.block==0||skipAt.block==0||rhsAt.block==0||rhsEntry==skip||!flow.incoming(rhsEntry,declAt.block)||
       !flow.incoming(skip,declAt.block)||!flow.incoming(at.block,skip,rhsAt.block)||
       !frame.dominates(typedIRStaticCallablePosition{rhsEntry,-1},rhsAt)||!frame.dominates(declAt,at){
     t.Fatal("actual Boolean separate RHS entry/exit and join predecessor census differs")}
    branchOf[e]=declAt.block;declOf[e]=declAt;rightStores[e]=rhsAt
    init,_:=frame.instruction(initAt);skipStore,_:=frame.instruction(skipAt);rhsStore,_:=frame.instruction(rhsAt)
    zero,ok:=ix.producer(init.Inputs[0]);zeroAt:=ix.positions[init.Inputs[0]]
    if !ok||zero.Op!=IRZero||!checkedSpan(e,zero.Span)||zeroAt.block!=declAt.block||zeroAt.index!=declAt.index+1||
       initAt.index!=zeroAt.index+1||initAt.index!=len(branch.Instrs)-1||skipAt.index!=0||
       len(entry.Blocks[skip].Instrs)!=1||rhsAt.index!=len(entry.Blocks[rhsAt.block].Instrs)-1||
       skipStore.Inputs[0]!=term.Inputs[0]{t.Fatal("actual branch temporary init/skip/RHS result stores differ")}
    prove(e.X,term.Inputs[0],declAt,depth+1)
    // Every independently proved RHS row, including recursively
    // nested condition/setup/call-argument rows, belongs to the actual
    // selected RHS arm. A producer merely dominating its later use
    // in that arm is insufficient if it ran on the skip path too.
    beforeRight:=map[typedIRStaticCallablePosition]bool{}
    for pos:=range receipt.rows{beforeRight[pos]=true}
    prove(e.Y,rhsStore.Inputs[0],rhsAt,depth+1)
    rhsRows:=0
    for pos:=range receipt.rows{if !beforeRight[pos]{
     if !frame.dominates(typedIRStaticCallablePosition{rhsEntry,-1},pos){t.Fatal("actual original RHS row outside its selected source arm")}
     rhsRows++
    }}
    if rhsRows==0{t.Fatal("actual original RHS producer roster absent")}
    for _,id:=range []IRBlockID{skip,rhsAt.block}{
     jump:=entry.Blocks[id].Term
     if jump.Kind!=IRJump||len(jump.Targets)!=1||jump.Targets[0]!=at.block||!checkedSpan(e,jump.Span){
      t.Fatal("actual Boolean arm exit does not rejoin exact result load")}
    }
    for _,pos:=range []typedIRStaticCallablePosition{declAt,zeroAt,initAt,skipAt,rhsAt}{receipt.rows[pos]=true;receipt.structural[pos]=true}
    for _,id:=range []IRBlockID{declAt.block,skip,rhsAt.block}{if !receipt.recordEdge(entry,id){t.Fatal("actual Boolean authenticated structured edge missing")}}
    diamondCount++
   default:t.Fatal("unexpected actual original source operand",x)
   }
  }
  end:=typedIRStaticCallablePosition{sampledAt.block,sampledAt.index+1}
  prove(expr,sampled,end,0)
  first,ok:=typedIRRetainedFirstCrossBlockOperand(frame,receipt)
  if !ok{t.Fatal("actual complete Boolean original first physical producer missing")}
  boundary:=typedIRStaticCallablePosition{first.block,first.index-1}
  if !receipt.completeFromBoundary(ix,frame,boundary,end,boundary.index==-1)||
     !receipt.checkedReceiverEvents(ix,expr)||effectCount!=shape.effects||diamondCount!=shape.diamonds||notCount!=shape.nots{
   t.Fatal("actual complete nested original Boolean physical/source event and structural corridor differs",effectCount,diamondCount,notCount)}
  // The shared product receiver proof remains independent of the
  // test-local original source/physical construction above.
  accepted:=false
  if mode=="explicit"{
   edge,ok:=typedIRRegionImmediateExplicitMethod(b,entry,invoke,ix);accepted=ok&&edge!=nil
  }else{
   if !typedIRCheckedLoweredReceiverChronology(ix,selector,ref,ctor,formation){t.Fatal("actual original bound receiver source chronology missing")}
   accepted=typedIRBoundSampledReceiverSourceStorage(ix,ref,ctor,formation)
  }
  if !accepted{t.Fatal("actual recursively checked Boolean receiver refused",shape.name,mode)}
  if mode=="explicit"{
   // Exercise the generic physical expression receipt directly,
   // not just the immutable bound-receiver chronology (which would
   // independently refuse any changed frame). The actual selected
   // branch may be an inner diamond rather than the outer one.
   check:=func()bool{
    current:=newTypedIRStaticCallableIndex(b,entry,files)
    if current==nil{return false}
    currentFrame:=newTypedIRRetainedMethodFrame(current,census)
    if currentFrame==nil{return false}
    proved:=newTypedIRReceiverOriginCorridor()
    x:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:current,source:source,after:boundary,
     activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},authenticated:proved.rows,corridor:proved}
    return x.value(expr,sampled,typ,end,0,true)&&proved.completeFromBoundary(current,currentFrame,boundary,end,boundary.index==-1)&&proved.checkedReceiverEvents(current,expr)
   }
   if !check(){t.Fatal("actual independently checked original operand corridor refused")}
   var selectedBranch *ast.BinaryExpr
   ast.Inspect(expr,func(n ast.Node)bool{
    if binary,ok:=n.(*ast.BinaryExpr);ok&&(binary.Op==token.LAND||binary.Op==token.LOR){selectedBranch=binary}
    return true
   })
   if selectedBranch==nil||branchOf[selectedBranch]==0{t.Fatal("actual last original logical branch source missing")}
   term:=&entry.Blocks[branchOf[selectedBranch]].Term
   if len(term.Targets)!=2{t.Fatal("actual selected original logical branch targets missing")}
   term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("logical branch orientation mutation should remain ordinary-verifier-valid",err)}
   if check(){t.Fatal("swapped logical branch orientation acquired exact source effect corridor")}
   term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
   if err:=verifyTypedIR(p);err!=nil||!check(){t.Fatal("actual restored logical branch corridor missing",err)}
   if shape.diamonds==2{
    // The actual LHS sample dominates the selected RHS exit and is
    // the same named Boolean type. Reusing it at the RHS store is
    // legal typed SSA but is not the checked original RHS operand.
    pos:=rightStores[selectedBranch]
    if pos.block==0||pos.index<0||int(pos.block)>=len(entry.Blocks)||pos.index>=len(entry.Blocks[pos.block].Instrs){t.Fatal("actual right store position missing")}
    rhs:=&entry.Blocks[pos.block].Instrs[pos.index]
    if len(rhs.Inputs)!=1||len(term.Inputs)!=1||rhs.Inputs[0]==term.Inputs[0]||
       !types.Identical(typedIRMethodSiteValueType(p,entry,rhs.Inputs[0]),typedIRMethodSiteValueType(p,entry,term.Inputs[0])){
     t.Fatal("actual distinct same-type original left/right samples missing")
    }
    saved:=rhs.Inputs[0];rhs.Inputs[0]=term.Inputs[0]
    if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type RHS sample mutation should remain verifier-valid",err)}
    if check(){t.Fatal("wrong same-typed left sample acquired original logical RHS authority")}
    rhs.Inputs[0]=saved
    if err:=verifyTypedIR(p);err!=nil||!check(){t.Fatal("actual original receiver RHS restore missing",err)}
   }
   if shape.name=="nested-right"{
    // Real nested short-circuit arm: hoist all original contiguous
    // tick argument/effect producers into the inner condition block,
    // after its original LHS and before its private temp declaration.
    // The existing RHS store still consumes the same actual SSA ID,
    // ordinary dominance/verification remains legal, but the checked
    // source would now execute tick on the skipped path.
    decl,rhsAt:=declOf[selectedBranch],rightStores[selectedBranch]
    if decl.block==0||rhsAt.block==0||decl.block==rhsAt.block||
       decl.index<1||rhsAt.index<1||rhsAt.index!=len(entry.Blocks[rhsAt.block].Instrs)-1{
     t.Fatal("actual selected nested RHS hoist geometry missing")
    }
    condition,right:=&entry.Blocks[decl.block],&entry.Blocks[rhsAt.block]
    originalCondition,originalRight:=condition.Instrs,right.Instrs
    rhsProducers:=originalRight[:rhsAt.index]
    effectCount:=0
    for _,op:=range rhsProducers{if op.Op==IRCall{
     target,ok:=typedIRRegionDirectTarget(b,entry,op)
     if !ok||target==nil||target.Decl==nil||target.Decl.Name.Name!="tick"{t.Fatal("actual independent RHS effect target differs")}
     effectCount++
    }}
    if effectCount!=1||len(rhsProducers)<2{t.Fatal("actual RHS effect and independent argument producers missing")}
    changed:=append([]IRInstr(nil),originalCondition[:decl.index]...)
    changed=append(changed,rhsProducers...);changed=append(changed,originalCondition[decl.index:]...)
    condition.Instrs=changed;right.Instrs=append([]IRInstr(nil),originalRight[rhsAt.index:]...)
    if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual nested RHS producer hoist should remain ordinary-verifier-valid",err)}
    if check(){t.Fatal("hoisted RHS side effect gained selected original logical arm custody")}
    condition.Instrs,right.Instrs=originalCondition,originalRight
    if err:=verifyTypedIR(p);err!=nil||!check(){t.Fatal("actual restored nested RHS producer corridor missing",err)}
   }
  }
  region:=prepareTypedIRParentRegion(p,q,true)
  if region==nil{t.Fatal("actual recursive Boolean ordinary-region receipt missing",shape.name,mode)}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual recursive Boolean ordinary emitter refused",shape.name,mode,err)}
 })}}
}

// Source qualification of the distinct complete next native/D/R
// command. It combines taken and skipped noncommuting RHS effects,
// stored binding-time sampling and explicit call syntax, and the
// separately existing independent worker. This does not run it.
func TestTypedIRRecursiveBooleanReceiverParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-recursive-boolean-receiver-parity","main.go"))
 if err!=nil||len(raw)!=937||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="bafe5c1651b9ce5d94742818bd57f1f376a9955f"{
  t.Fatal("different planned original recursive Boolean parity source",err)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 if ix==nil{t.Fatal("actual planned source frame missing")}
 forms,calls,workers:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRMethodRef{forms++
   selected,owner,_,ok:=ix.base.sourceLookup(op.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
   if !ok||owner!=ix.base.source{t.Fatal("actual original fixture method source missing")}
   ref,ok:=b.Graph.Resolve(entry.Instance,selected)
   if !ok||ref.Kind!=typedIRBoundMethod&&ref.Kind!=typedIRMethodExpression{t.Fatal("actual original planned concrete method kind differs")}
   if ref.Kind==typedIRBoundMethod&&!typedIRBoundSampledReceiverSourceStorage(ix,ref,op,typedIRStaticCallablePosition{block.ID,j}){t.Fatal("actual planned bound recursive method receiver refused")}
  }
  if op.Op==IRCall&&op.Callee!=0{calls++}
  if op.Op==IRGo{workers++;if verifyTypedIRGoInstruction(p,entry,op)!=nil{t.Fatal("actual independent planned worker differs")}}
 }}
 if forms!=5||calls!=5||workers!=1{t.Fatal("actual planned five method forms/calls and independent worker differ",forms,calls,workers)}
 region:=prepareTypedIRParentRegion(p,q,true)
 if region==nil{t.Fatal("actual planned recursive Boolean ordinary region missing")}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual planned ordinary/independent shared worker cut missing",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual complete planned recursive Boolean source emission refused",err)}
}
