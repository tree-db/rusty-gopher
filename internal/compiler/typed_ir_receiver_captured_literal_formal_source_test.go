package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Actual direct captured literal with one private concrete receiver
// helper and independently owned entry cells. Check the distinct
// planned runtime command's original source; no command is executed
// by this source-only test.
func TestTypedIRReceiverCapturedLiteralFormalParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-receiver-captured-literal-formal-parity","main.go"))
 if e!=nil||len(raw)!=590||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="dd366d89765aa5674d78e97e711426df1cafa628"{
  t.Fatal("different planned captured concrete receiver formal source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p);ix:=newTypedIRStaticCallableIndex(b,entry,files)
 frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual independent checked ordinary owner frame missing")}
 whole:=func(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
  return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,s:=range f.Locals{if o,ok:=p.Symbols[s].Object.(*types.Var);ok&&o.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=s
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 var method,literal,call IRInstr
 var methodAt,literalAt,invoke typedIRStaticCallablePosition
 methods,literals,calls,workers:=0,0,0,0
 var worker *IRFunction
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMethodRef{methods++;method=i;methodAt=at}
  if i.Op==IRMakeClosure{literals++;literal=i;literalAt=at}
  if i.Op==IRCall&&i.Callee!=0{calls++;call=i;invoke=at}
  if i.Op==IRGo{
   workers++;worker=p.Function(i.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||verifyTypedIRGoInstruction(p,entry,i)!=nil||len(i.Inputs)!=1{t.Fatal("actual independent worker launch differs")}
   ch,ok:=ix.producer(i.Inputs[0])
   if !ok||ch.Op!=IRLoad||len(ch.Places)!=1||!whole(entry,ch.Places[0],local(entry,"out")){t.Fatal("actual independent worker channel differs")}
  }
 }}
 if methods!=1||literals!=1||calls!=1||workers!=1||len(method.Inputs)!=1||len(method.Results)!=1||
    len(literal.Inputs)!=0||len(literal.Places)!=2||len(literal.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=2||
    call.Callee!=method.Results[0]||call.Inputs[0]!=literal.Results[0]||call.Symbol!=0||
    methodAt.block!=literalAt.block||methodAt.index+1!=literalAt.index||literalAt.block!=invoke.block||!frame.once(invoke.block)||
    !frame.dominates(methodAt,literalAt)||!frame.dominates(literalAt,invoke){
  t.Fatal("actual distinct sampled receiver and visible callback constructor roles differ")
 }
 // Existing static callable proof authenticates the actual concrete
 // helper receiver formation and full original signature; the
 // callback remains a separate actual input, never its callee.
 methodEdge,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if err!=nil||methodEdge==nil||methodEdge.target==nil||methodEdge.ref.Kind!=typedIRBoundMethod||
    methodEdge.constructorBlock!=methodAt.block||methodEdge.constructorIndex!=methodAt.index||
    methodEdge.callBlock!=invoke.block||methodEdge.callIndex!=invoke.index{
  t.Fatal("actual independently checked concrete helper method edge missing",err)
 }
 helper:=methodEdge.target
 sig:=methodEdge.ref.Signature
 if helper==worker||helper.Receiver==0||helper.Closure!=0||helper.Decl==nil||helper.Decl.Name.Name!="apply"||
    len(helper.Params)!=3||len(helper.Results)!=2||sig==nil||sig.Params().Len()!=3||sig.Results().Len()!=2{
  t.Fatal("actual method receiver and visible ABI formals differ")
 }
 receiver,ok:=ix.producer(method.Inputs[0])
 if !ok||receiver.Op!=IRLoad||len(receiver.Places)!=1||!whole(entry,receiver.Places[0],local(entry,"r"))||
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt)||
    !typedIRBoundSampledReceiverSourceStorage(ix,methodEdge.ref,method,methodAt){
  t.Fatal("actual source receiver is not the independently sampled original pointer")
 }
 ce:=methodEdge.sourceCall;source:=ix.base.source
 selector,ok:=ast.Unparen(ce.Fun).(*ast.SelectorExpr)
 if !ok||source==nil||source.Info==nil{t.Fatal("actual concrete method source selector missing")}
 selection:=source.Info.Selections[selector]
 recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
 origin,yes:=source.Info.Uses[selector.Sel].(*types.Func)
 if selection==nil||selection.Kind()!=types.MethodVal||!ok||!yes||origin==nil||
    selection.Obj()!=origin||methodEdge.ref.Origin!=origin||source.Info.Defs[helper.Decl.Name]!=origin||
    source.Info.Uses[recv]!=p.Symbols[local(entry,"r")].Object{
  t.Fatal("actual checked method selection/source receiver identity differs")
 }
 sourceLiteral,ok:=ast.Unparen(ce.Args[0]).(*ast.FuncLit)
 if !ok||p.SpanNode(sourceLiteral)!=literal.Span||
    ix.positions[literal.Results[0]]!=literalAt||ix.definitions[literal.Results[0]]!=1||
    frame.nonInput[literal.Results[0]]||len(frame.inputUses[literal.Results[0]])!=1||
    frame.inputUses[literal.Results[0]][0]!=invoke||ix.base.uses[literal.Results[0]].calls!=0||
    !ix.base.uses[literal.Results[0]].forbidden{
  t.Fatal("actual visible callback is not the sole method input from the checked literal")
 }

 actual,err:=b.Graph.ActualType(entry.Instance,source.Info.Types[sourceLiteral].Type)
 ref,found:=b.Graph.Resolve(entry.Instance,sourceLiteral)
 closure:=b.Graph.Closure(literal.Closure);target:=p.Function(literal.Symbol)
 if err!=nil||!found||ref.Kind!=typedIRClosureValue||ref.Closure!=literal.Closure||ref.DynamicInterface||ref.Signature==nil||
    closure==nil||closure.Literal!=sourceLiteral||closure.Range!=nil||closure.Parent!=0||closure.Instance!=entry.Instance||
    closure.Package!=source||target==nil||target.Package!=entry.Package||target.Closure!=literal.Closure||
    target.Receiver!=0||target.InitOwner||b.closures[closure.ID]!=target.Symbol||target.Body!=sourceLiteral.Body||
    !typedIRStaticCallableFamilyBody(b,target)||len(target.Captures)!=2||len(closure.Captures)!=2||
    len(target.CapturedCells)!=0||len(entry.CapturedCells)!=2||!typedIRWorkerLocalCells(b,entry){
  t.Fatal("actual checked captured callback source/Graph/body/owner differs",err)
 }
 callbackSig:=directFamilySignature(p,target.Signature)
 if callbackSig==nil||callbackSig.Results().Len()!=1||!types.Identical(actual,callbackSig)||
    !types.Identical(ref.Signature,callbackSig)||!types.Identical(closure.Signature,callbackSig)||
    !types.Identical(sig.Params().At(0).Type(),callbackSig)||!types.Identical(directFamilySignature(p,literal.Type),callbackSig)||
    !types.Identical(typedIRSignatureWithoutReceiver(typedIRMethodSiteValueType(p,entry,literal.Results[0])),callbackSig){
  t.Fatal("actual checked callback signature and visible formal types differ")
 }
 // Independently measure original lexical cell ownership at the
 // actual constructor. This subset is formation-only: it does not
 // certify helper terminal invocations or any full new capture route.
 count,scratch,old:=local(entry,"count"),local(entry,"scratch"),local(entry,"old")
 ownerSlots:=map[IRSymbolID]bool{count:true,scratch:true};seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if !ownerSlots[slot]||seen[slot]||!whole(entry,literal.Places[k],slot)||
     p.Symbols[slot].Object!=closure.Captures[k].Var{t.Fatal("actual capture is not the exact original whole mutable lexical cell")}
  seen[slot]=true
 }
 formationSite:=typedIRParentRegionSite{entry,literalAt.block,literalAt.index}
 capture:=&typedIRRegionImmediateClosureEffects{
  bindings:b,edges:map[typedIRParentRegionSite]*IRFunction{formationSite:target},targets:map[*IRFunction]bool{target:true},
  indices:map[*IRFunction]*typedIRStaticCallableIndex{entry:ix},captures:map[*IRFunction]typedIRRegionImmediateCaptureReceipt{},
  captureOwners:map[IRSymbolID]*IRFunction{},captureLocals:map[*IRFunction]map[IRSymbolID]bool{},
 }
 if !capture.addCaptureReceipt(entry,target,closure,literal)||!capture.completeCaptureCensus()||
    !capture.capturesTarget(target)||!capture.capturedBy(target,count)||!capture.capturedBy(target,scratch)||
    capture.captureOwners[old]!=nil||capture.captureOwners[helper.Receiver]!=nil||capture.captureOwners[count]!=entry||
    capture.captureOwners[scratch]!=entry{t.Fatal("actual selected capture formation-only whole owner/cell census differs")}
 // Exact ordered evaluated arguments after the already sampled
 // checked method receiver and callback formation, no general
 // signature-based method helper grant.
 previous:=literalAt
 proof:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 for k:=1;k<len(call.Inputs);k++{
  proof.after=previous;proof.operandBlock=invoke.block
  original,ok:=proof.assignedValue(ce.Args[k],call.Span,call.Inputs[k],sig.Params().At(k).Type(),invoke,0,true)
  if !ok||original!=call.Inputs[k]||!ix.dominates(previous,ix.positions[original])||
     !typedIRExplicitSameBlockArgumentEvents(ix,ce.Args[k],original,previous,invoke){t.Fatal("actual original method scalar argument receipt differs",k)}
  op,ok:=ix.producer(original);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual method scalar producer differs")}
  n,ok:=constant.Int64Val(op.Constant);if !ok||n!=[]int64{3,7}[k-1]{t.Fatal("actual method scalar discriminator differs")}
  previous=ix.positions[original]
 }
 if !typedIRExplicitSameBlockArgumentTail(ix,previous,invoke,nil){t.Fatal("actual original receiver-method invocation tail differs")}
 // The concrete method has a separate real receiver symbol; its
 // first visible parameter is the checked callback formal, not a
 // guessed receiver/data offset or newly initialized local.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||helper.Decl.Type==nil||helper.Decl.Type.Params==nil||
    len(helper.Decl.Type.Params.List)==0||len(helper.Decl.Type.Params.List[0].Names)!=1{
  t.Fatal("actual concrete method formal source/physical frame missing")
 }
 def:=helper.Decl.Type.Params.List[0].Names[0]
 id:=helper.Params[0];sym:=p.Symbols[id];row:=census.rows[id]
 object,ok:=sym.Object.(*types.Var)
 if !ok||object==nil{t.Fatal("actual method first visible formal object missing")}
 actualFormal,err:=b.Graph.ActualType(helper.Instance,object.Type())
 if def.Name!="op"||hi.base.source.Info.Defs[def]!=object||
    b.locals[helper.Instance][object]!=id||helper.Receiver==id||sym.ID!=id||sym.Kind!=IRSymbolVar||
    sym.Global||sym.External||len(hf.symbolEffects[id])!=0||!row.prohibited||row.locals!=0||row.owner!=nil||
    row.physical!=helper||row.foreign||err!=nil||!types.Identical(actualFormal,callbackSig)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,sym.Type),callbackSig){
  t.Fatal("actual method first visible callback formal ABI/source object differs",err)
 }
 formalTx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 formal,ok:=formalTx.formalRootWithReceiver(hf,callbackSig,0,true)
 if !ok||formal==nil||formal.slot!=id||formal.object!=object||!formal.formal{
  t.Fatal("actual independently checked concrete method formal receipt missing")
 }
 if other,ok:=formalTx.formalRoot(hf,callbackSig,0);ok||other!=nil{t.Fatal("receiver formal borrowed ordinary receiverless signature authority")}
 graph,ok:=hf.walkCallableStorage(formal,target,callbackSig,typedIRRetainedMaterializedInvocation,nil)
 if !ok||graph==nil||graph.transfer!=nil||len(graph.storage)!=2||len(graph.calls)!=2||
    graph.storage[0].slot!=id||!graph.storage[0].formal||graph.storage[1].slot!=local(helper,"alias")||
    graph.storage[1].from!=id||graph.storage[1].formal{
  t.Fatal("actual independent concrete method formal/copy/materialized terminal graph differs")
 }
 // Both real materialized terminal sites take the independently
 // checked method receiver field, not a guessed same-typed data alias.
 // A method receiver remains a separate ABI symbol.
 helperReceiver:=p.Symbols[helper.Receiver].Object
 if helperReceiver==nil{t.Fatal("actual checked concrete helper receiver object missing")}
 terminals:=map[IRSymbolID]typedIRStaticCallablePosition{}
 results:=map[IRSymbolID]IRValueID{}
 for _,at:=range graph.calls{
  i,ok:=hf.instruction(at)
  if !ok||i.Op!=IRCall||i.Callee==0||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual receiver helper terminal call differs")}
  expr,owner,_,ok:=hi.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual checked receiver helper terminal source missing")}
  ce:=expr.(*ast.CallExpr)
  sel,ok:=ast.Unparen(ce.Args[0]).(*ast.SelectorExpr)
  if !ok||sel.Sel.Name!="rows"{t.Fatal("actual terminal data expression is not the receiver field")}
  recv,ok:=ast.Unparen(sel.X).(*ast.Ident)
  field:=owner.Info.Selections[sel]
  value,yes:=hi.producer(i.Inputs[0])
  if !ok||owner.Info.Uses[recv]!=helperReceiver||field==nil||field.Kind()!=types.FieldVal||
     len(field.Index())!=1||field.Index()[0]!=0||!yes||value.Op!=IRLoad||len(value.Places)!=1{
   t.Fatal("actual terminal checked receiver field producer differs")
  }
  pl:=helper.Places[value.Places[0]]
  if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=0||pl.Parent==0||int(pl.Parent)>=len(helper.Places){
   t.Fatal("actual terminal physical pointer receiver projection differs")
  }
  parent:=helper.Places[pl.Parent];base,ok:=hi.producer(parent.Base)
  if parent.Kind!=IRPlaceDeref||!ok||base.Op!=IRLoad||len(base.Places)!=1||!whole(helper,base.Places[0],helper.Receiver){
   t.Fatal("actual terminal receiver field does not derive from original method receiver ABI")
  }
  delta,ok:=hi.producer(i.Inputs[1])
  if !ok||delta.Op!=IRLoad||len(delta.Places)!=1{t.Fatal("actual terminal scalar input differs")}
  param:=helper.Places[delta.Places[0]].Symbol
  if param!=helper.Params[1]&&param!=helper.Params[2]||!whole(helper,delta.Places[0],param)||terminals[param].block!=0{
   t.Fatal("actual independent terminal scalar formal differs")
  }
  terminals[param]=at;results[param]=i.Results[0]
 }
 if len(terminals)!=2||!hi.dominates(terminals[helper.Params[1]],terminals[helper.Params[2]]){
  t.Fatal("actual receiver helper terminal order differs")
 }
 // The two materialized helper results are separately bound to the
 // original scalar-formal sites, then to their exact independent local
 // stores, loads and actual return operand positions. A shared backing
 // slice observation alone could not distinguish a swapped/duplicated
 // helper return, so check direct source result forwarding explicitly.
 firstResult,secondResult:=results[helper.Params[1]],results[helper.Params[2]]
 firstLocal,secondLocal:=local(helper,"first"),local(helper,"second")
 if firstResult==0||secondResult==0||firstResult==secondResult{t.Fatal("actual helper separate materialized result IDs missing")}
 resultSlots:=[]IRSymbolID{firstLocal,secondLocal}
 resultIDs:=[]IRValueID{firstResult,secondResult}
 resultCalls:=[]typedIRStaticCallablePosition{terminals[helper.Params[1]],terminals[helper.Params[2]]}
 stores:=map[IRSymbolID]typedIRStaticCallablePosition{}
 var helperReturn *IRBlock
 for j:=range helper.Blocks[1:]{
  block:=&helper.Blocks[j+1]
  for k,op:=range block.Instrs{
   if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
   at:=typedIRStaticCallablePosition{block.ID,k}
   for l,slot:=range resultSlots{if whole(helper,op.Places[0],slot){
    if stores[slot].block!=0||op.Inputs[0]!=resultIDs[l]||!hi.dominates(resultCalls[l],at){
     t.Fatal("actual helper terminal result storage permutation differs")
    };stores[slot]=at
   }}
  }
  if block.Term.Kind==IRReturn{if helperReturn!=nil{t.Fatal("duplicate actual helper return")};helperReturn=block}
 }
 if helperReturn==nil||len(stores)!=2||!hi.dominates(stores[firstLocal],resultCalls[1]){
  t.Fatal("actual materialized first result store must precede independent second call")
 }
 returnedInSourceOrder:=func()bool{
  term:=helperReturn.Term
  if term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=2||term.Inputs[0]==term.Inputs[1]{return false}
  end:=typedIRStaticCallablePosition{helperReturn.ID,len(helperReturn.Instrs)}
  for k,value:=range term.Inputs{
   load,ok:=hi.producer(value);at:=hi.positions[value]
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(helper,load.Places[0],resultSlots[k])||
      !hi.dominates(stores[resultSlots[k]],at)||!hi.dominates(at,end){return false}
  }
  return true
 }
 if !returnedInSourceOrder(){t.Fatal("actual helper result loads do not occupy their corresponding return positions")}
 // Verify the independent source return oracle actually distinguishes
 // the legal same-typed SSA substitution even though the runtime alias
 // observation would not. Not a claim that generic IR rejects every
 // possible semantically wrong but type-correct data return.
 savedReturn:=helperReturn.Term;swapped:=savedReturn
 swapped.Inputs=[]IRValueID{savedReturn.Inputs[1],savedReturn.Inputs[0]};helperReturn.Term=swapped
 restoreReturn:=func(){helperReturn.Term=savedReturn};defer restoreReturn()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-typed returned-result permutation should remain verifier-valid",err)}
 if returnedInSourceOrder(){t.Fatal("independent helper source return oracle failed to distinguish swapped aliases")}
 restoreReturn();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 if !returnedInSourceOrder(){t.Fatal("actual helper source return order did not restore")}
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 site:=typedIRParentRegionSite{entry,methodAt.block,methodAt.index}
 if !tx.actualReference(helper,site)||len(tx.references[helper.Symbol])!=1||
    len(census.checkedUses(source,origin))!=1{
  t.Fatal("actual complete private receiver helper reference roster differs")
 }

 // Independently inspect actual callback body effects and caller's old
 // alias/new header observations. The helper writes its receiver slice via
 // each terminal, while the callback's captured cells remain lexical
 // entry Places and the worker is not a cell owner.
 type observed struct{pos typedIRStaticCallablePosition;value IRValueID;place IRPlaceID}
 countStore,scratchStore,scratchIndex,dataIndex:=observed{},observed{},observed{},observed{}
 // Use actual captured target producers independently of the
 // retained caller and helper source indices.
 defs:=map[IRValueID]IRInstr{};positions:=map[IRValueID]typedIRStaticCallablePosition{}
 for _,block:=range target.Blocks[1:]{for j,i:=range block.Instrs{for _,v:=range i.Results{
  if _,exists:=defs[v];exists{t.Fatal("duplicate actual captured target SSA")};defs[v]=i;positions[v]=typedIRStaticCallablePosition{block.ID,j}
 }}}
 var ret IRValueID
 returns:=0
 for _,block:=range target.Blocks[1:]{
  for j,i:=range block.Instrs{
   if i.Op!=IRStore||len(i.Places)!=1||len(i.Inputs)!=1{continue}
   pl:=target.Places[i.Places[0]];current:=observed{typedIRStaticCallablePosition{block.ID,j},i.Inputs[0],i.Places[0]}
   if whole(target,i.Places[0],count){if countStore.pos.block!=0{t.Fatal("unexpected extra count store")};countStore=current}
   if whole(target,i.Places[0],scratch){if scratchStore.pos.block!=0{t.Fatal("unexpected extra scratch header store")};scratchStore=current}
   if pl.Kind==IRPlaceIndex{
    base,index:=defs[pl.Base],defs[pl.Index]
    if base.Op!=IRLoad||len(base.Places)!=1||index.Op!=IRConst||index.Constant==nil{t.Fatal("actual captured indexed place producer differs")}
    n,ok:=constant.Int64Val(index.Constant);if !ok||n!=0{t.Fatal("actual captured indexed key differs")}
    switch {
    case whole(target,base.Places[0],scratch):if scratchIndex.pos.block!=0{t.Fatal("unexpected extra scratch index store")};scratchIndex=current
    case whole(target,base.Places[0],target.Params[0]):if dataIndex.pos.block!=0{t.Fatal("unexpected extra receiver data index store")};dataIndex=current
    default:t.Fatal("actual captured callback indexed store used unrelated place")
    }
   }
  }
  if block.Term.Kind==IRReturn{
   if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual captured callback alias return differs")}
   returns++;ret=block.Term.Inputs[0]
  }
 }
 rows:=[]observed{countStore,scratchIndex,dataIndex,scratchStore}
 for k,row:=range rows{
  if row.pos.block==0||k>0&&(row.pos.block!=rows[k-1].pos.block||rows[k-1].pos.index>=row.pos.index){
   t.Fatal("actual ordered count, old scratch element, receiver field data and header rebind stores differ",k)
  }
 }
 add:=func(row observed)(IRInstr,IRInstr){
  t.Helper();sum:=defs[row.value]
  if sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2{t.Fatal("actual original effect addition missing")}
  return defs[sum.Inputs[0]],defs[sum.Inputs[1]]
 }
 loaded:=func(i IRInstr,id IRSymbolID)bool{return i.Op==IRLoad&&len(i.Places)==1&&whole(target,i.Places[0],id)}
 left,right:=add(countStore);if !loaded(left,count)||!loaded(right,target.Params[1]){t.Fatal("actual scalar cell mutation body differs")}
 left,right=add(scratchIndex);if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=scratchIndex.place||!loaded(right,count){t.Fatal("actual old slice element updated by captured scalar differs")}
 left,right=add(dataIndex)
 if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=dataIndex.place||right.Op!=IRLoad||len(right.Places)!=1{
  t.Fatal("actual receiver field data mutation differs")
 }
 sampledScratch:=target.Places[right.Places[0]];sampleBase:=defs[sampledScratch.Base]
 zeroIndex:=func(pl IRPlace)bool{
  key:=defs[pl.Index]
  if key.Op!=IRConst||key.Constant==nil{return false}
  n,ok:=constant.Int64Val(key.Constant);return ok&&n==0
 }
 if sampledScratch.Kind!=IRPlaceIndex||!zeroIndex(sampledScratch)||!loaded(sampleBase,scratch){t.Fatal("actual data mutation did not read original captured scratch cell")}
 rebind:=defs[scratchStore.value]
 if rebind.Op!=IRComposite||len(rebind.Inputs)!=1{t.Fatal("actual captured slice header rebinding expression differs")}
 newElem:=defs[rebind.Inputs[0]]
 if newElem.Op!=IRBinary||newElem.Token!=token.ADD||len(newElem.Inputs)!=2{t.Fatal("actual new header data expression differs")}
 oldElem,next:=defs[newElem.Inputs[0]],defs[newElem.Inputs[1]]
 if oldElem.Op!=IRLoad||len(oldElem.Places)!=1||next.Op!=IRConst||next.Constant==nil{
  t.Fatal("actual new scratch header does not depend on old captured data")
 }
 n,nok:=constant.Int64Val(next.Constant);oldPlace:=target.Places[oldElem.Places[0]]
 if !nok||n!=2||oldPlace.Kind!=IRPlaceIndex||!zeroIndex(oldPlace)||!loaded(defs[oldPlace.Base],scratch)||
    returns!=1||!loaded(defs[ret],target.Params[0])||positions[ret].block!=scratchStore.pos.block||positions[ret].index<=scratchStore.pos.index{
  t.Fatal("actual rebound scratch/returned original receiver slice order differs")
 }
 oldStore:=typedIRStaticCallablePosition{};observeOld,observeNew,observeCount:=false,false,false
 firstSlot,secondSlot:=local(entry,"first"),local(entry,"second")
 returned:=map[IRSymbolID]typedIRStaticCallablePosition{}
 aliasWrite,aliasRead:=typedIRStaticCallablePosition{},typedIRStaticCallablePosition{}
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRStore&&len(i.Places)==1&&whole(entry,i.Places[0],old){
   h,ok:=ix.producer(i.Inputs[0]);if !ok||h.Op!=IRLoad||len(h.Places)!=1||!whole(entry,h.Places[0],scratch)||oldStore.block!=0||!ix.dominates(at,literalAt){
    t.Fatal("actual caller old scratch copy is not sampled before closure creation")
   };oldStore=at
  }
  if i.Op==IRStore&&len(i.Places)==1&&len(i.Inputs)==1{
   for k,slot:=range []IRSymbolID{firstSlot,secondSlot}{if whole(entry,i.Places[0],slot){
    if returned[slot].block!=0||i.Inputs[0]!=call.Results[k]||!ix.dominates(invoke,at){t.Fatal("actual caller returned slice store differs",k)}
    returned[slot]=at
   }}
  }
  if len(i.Places)==1&&ix.dominates(invoke,at){
   pl:=entry.Places[i.Places[0]]
   if pl.Kind==IRPlaceIndex{
    base,ok:=ix.producer(pl.Base);key,ky:=ix.producer(pl.Index)
    if ok&&ky&&base.Op==IRLoad&&len(base.Places)==1&&key.Op==IRConst&&key.Constant!=nil{
     k,kok:=constant.Int64Val(key.Constant)
     if kok&&k==1&&i.Op==IRStore&&whole(entry,base.Places[0],firstSlot){
      if aliasWrite.block!=0||!ix.dominates(returned[firstSlot],at){t.Fatal("actual caller returned first alias element write differs")};aliasWrite=at
     }
     if kok&&k==1&&i.Op==IRLoad&&whole(entry,base.Places[0],secondSlot){
      if aliasRead.block!=0||!ix.dominates(returned[secondSlot],at)||!ix.dominates(aliasWrite,at){t.Fatal("actual later second alias element observation differs")};aliasRead=at
     }
    }
   }
  }
  if i.Op!=IRLoad||len(i.Places)!=1||!ix.dominates(invoke,at){continue}
  if whole(entry,i.Places[0],count){observeCount=true}
  pl:=entry.Places[i.Places[0]]
  if pl.Kind!=IRPlaceIndex{continue}
  base,ok:=ix.producer(pl.Base)
  if !ok||base.Op!=IRLoad||len(base.Places)!=1{continue}
  if whole(entry,base.Places[0],old){observeOld=true}
  if whole(entry,base.Places[0],scratch){observeNew=true}
 }}
 if oldStore.block==0||!observeOld||!observeNew||!observeCount||len(returned)!=2||aliasWrite.block==0||aliasRead.block==0||len(worker.Captures)+len(worker.CapturedCells)!=0{
  t.Fatal("actual independent caller old/new alias and captured scalar observations differ")
 }
 // Rejoin the actual source-certified direct captured helper receipt
 // and separately validate its final ordinary/shared ownership cut.
 inspect:=func(){
  t.Helper()
  got,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||got==nil||!got.capturesTarget(target)||len(got.captureOwners)!=2||
     got.captureOwners[count]!=entry||got.captureOwners[scratch]!=entry||
     got.captureOwners[old]!=nil||got.retained[target]!=nil{
   t.Fatal("actual private direct captured literal source receipt missing")
  }
  receipt:=got.directLiteralFormals[target]
  if receipt==nil||!receipt.captured||receipt.owner!=entry||receipt.target!=target||receipt.formation!=literalAt||
     receipt.transfer==nil||!receipt.transfer.capturedLiteral||!receipt.transfer.directLiteral||!receipt.transfer.helperMethod||
     receipt.transfer.helper!=helper||receipt.transfer.reference!=methodAt||receipt.transfer.load!=literalAt||
     receipt.transfer.call!=invoke||receipt.transfer.argument!=0||receipt.transfer.formal!=helper.Params[0]||
     len(receipt.sites)!=3||got.edges[formationSite]!=target||got.invocations[formationSite]!=nil||
     got.edges[typedIRParentRegionSite{entry,invoke.block,invoke.index}]!=nil{
   t.Fatal("actual captured callback and real receiver-helper effect rosters differ")
  }
  for _,pos:=range []typedIRStaticCallablePosition{terminals[helper.Params[1]],terminals[helper.Params[2]]}{
   site:=typedIRParentRegionSite{helper,pos.block,pos.index}
   if !got.exactCapturedFormalTerminal(site,target)||got.edges[site]!=target||got.invocations[site]!=target{
    t.Fatal("actual independent ordinary helper terminal captured receipt missing")
   }
  }
  r:=prepareTypedIRParentRegion(p,q,true)
  if r==nil||!r.owns(helper)||r.mixed[helper]||!r.owns(target)||r.owns(worker)||
     r.ordinaryCaptureCount(entry)!=2||!r.ordinaryCaptureSlot(entry,count)||!r.ordinaryCaptureSlot(entry,scratch)||
     r.ordinaryCaptureSlot(entry,old)||!r.value(entry,literal.Results[0])||
     r.immediateClosureTarget(entry,literalAt.block,literalAt.index,literal)!=target||
     r.immediateMethodTarget(entry,methodAt.block,methodAt.index,method)!=helper||
     r.immediateMethodTarget(entry,invoke.block,invoke.index,call)!=helper{
   t.Fatal("actual captured caller cells/formal helper/receiver did not survive whole ordinary cut")
  }
  for _,place:=range literal.Places{
   if !r.place(entry,place){t.Fatal("actual selected original captured constructor Place is not ordinary")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  // The literal-only spawned registry is deliberately separate from
  // this actual declared direct IRGo worker, already checked above
  // against its exact source target and channel SSA value.
  if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||plan.spawned[worker.Symbol]!=nil||
     !plan.region.ordinaryCaptureSlot(entry,count)||!plan.region.ordinaryCaptureSlot(entry,scratch)||
     plan.region.owns(worker){t.Fatal("actual independent direct worker and private captured receipt not composed",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
 }
 inspect()
 // A different live same-typed slice header was already sampled and
 // initialized, but it is not the original captured lexical cell.
 // Change only the actual constructor's Place; this must remain
 // verifier-valid and fail the selected source/cell receipt.
 replacement:=IRPlaceID(0);which:=-1
 for _,pl:=range entry.Places{if whole(entry,pl.ID,old)&&pl.Type==p.Symbols[scratch].Type{replacement=pl.ID;break}}
 for k,place:=range literal.Places{if whole(entry,place,scratch){which=k}}
 if replacement==0||which<0{t.Fatal("actual same-type independent old slice header Place missing")}
 block:=&entry.Blocks[literalAt.block]
 wrong:=literal;wrong.Places=slices.Clone(literal.Places);wrong.Places[which]=replacement
 block.Instrs[literalAt.index]=wrong;restoreCapture:=func(){block.Instrs[literalAt.index]=literal};defer restoreCapture()
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type actual captured Place substitution must remain verifier-valid",err)}
 if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{t.Fatal("different same-type old alias gained original private cell authority")}
 restoreCapture();if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)};inspect()
}

func TestTypedIRReceiverCapturedLiteralFormalAdjacentBoundaries(t *testing.T){
 const prefix=`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a int)[]int{return op(r.rows,a)}
func worker(out chan any){out<-uint16(21)}
`
 rows:=[]struct{name,source string}{
  {"stored-captured-value",prefix+`func main(){
 r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1);go worker(out)
 f:=func(v []int,d int)[]int{count+=d;v[0]+=count;return v}
 a:=r.apply(f,3);println(a[0],count,(<-out).(uint16))
}
`},
  {"shared-worker-selected-cell",prefix+`func main(){
 r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1)
 go func(ch chan any){ch<-uint16(count)}(out)
 seen:=(<-out).(uint16)
 a:=r.apply(func(v []int,d int)[]int{count+=d;v[0]+=count;return v},3)
 println(a[0],count,seen)
}
`},
  {"additional-concrete-helper-reference",prefix+`func main(){
 r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1);go worker(out)
 other:=r.apply;_ = other
 a:=r.apply(func(v []int,d int)[]int{count+=d;v[0]+=count;return v},3)
 println(a[0],count,(<-out).(uint16))
}
`},
  {"receiverless-direct-helper",`package main
func apply(op func(int)int,d int)int{return op(d)}
func worker(out chan any){out<-uint16(21)}
func main(){count:=1;out:=make(chan any,1);go worker(out)
 a:=apply(func(d int)int{count+=d;return count},3)
 println(a,count,(<-out).(uint16))}
`},
  {"reentered-caller-formation",prefix+`func main(){
 r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1);go worker(out)
 var a []int
 for i:=0;i<2;i++{a=r.apply(func(v []int,d int)[]int{count+=d;v[0]+=count;return v},i)}
 println(a[0],count,(<-out).(uint16))}
`},
  {"rebound-helper-formal-copy",`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a int)[]int{
 alias:=op;result:=r.rows
 for i:=0;i<a;i++{alias=op;result=alias(result,i)}
 return result
}
func worker(out chan any){out<-uint16(21)}
func main(){r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1);go worker(out)
 a:=r.apply(func(v []int,d int)[]int{count+=d;v[0]+=count;return v},3)
 println(a[0],count,(<-out).(uint16))}
`},
  {"reentered-helper-terminal",`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a int)[]int{
 result:=r.rows
 for i:=0;i<a;i++{result=op(result,i)}
 return result
}
func worker(out chan any){out<-uint16(21)}
func main(){r:=&Runner{rows:[]int{5}};count:=1;out:=make(chan any,1);go worker(out)
 a:=r.apply(func(v []int,d int)[]int{count+=d;v[0]+=count;return v},3)
 println(a[0],count,(<-out).(uint16))}
`},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  if row.name=="shared-worker-selected-cell"{
   // This legal Go source has an actual shared mutable checked
   // lexical cell in both literals. Its original worker Send gate
   // already refuses before the downstream ordinary capture planner;
   // measure that exact real lowerer result without bypassing it.
   p:=frozenArrayCheckedPhysicalCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p)
   entry:=p.Function(p.Entry)
   if err!=nil||b==nil||entry==nil{t.Fatal("actual checked shared worker source graph missing",err)}
   var goStmt *ast.GoStmt
   var workerLiteral,callbackLiteral *ast.FuncLit
   ast.Inspect(entry.Body,func(n ast.Node)bool{
    switch q:=n.(type){
    case *ast.GoStmt:
     if lit,ok:=ast.Unparen(q.Call.Fun).(*ast.FuncLit);ok{
      if goStmt!=nil{t.Fatal("duplicate original spawned worker literal")};goStmt=q;workerLiteral=lit
     }
    case *ast.CallExpr:
     if selector,ok:=ast.Unparen(q.Fun).(*ast.SelectorExpr);ok&&selector.Sel.Name=="apply"&&len(q.Args)>0{
      if lit,ok:=ast.Unparen(q.Args[0]).(*ast.FuncLit);ok{
       if callbackLiteral!=nil{t.Fatal("duplicate original captured receiver callback")};callbackLiteral=lit
      }
     }
    }
    return true
   })
   if goStmt==nil||workerLiteral==nil||callbackLiteral==nil||workerLiteral==callbackLiteral{t.Fatal("actual original shared worker and callback source literals missing")}
   worker:=b.Graph.Closure(b.Graph.closureIDs[entry.Instance][workerLiteral])
   callback:=b.Graph.Closure(b.Graph.closureIDs[entry.Instance][callbackLiteral])
   if worker==nil||callback==nil||len(worker.Captures)!=1||len(callback.Captures)!=1||
      worker.Captures[0].Var==nil||worker.Captures[0].Var!=callback.Captures[0].Var||worker.Captures[0].Var.Name()!="count"||
      worker.Captures[0].Owner!=entry.Decl||callback.Captures[0].Owner!=entry.Decl||
      !worker.Captures[0].SharedCell||!callback.Captures[0].SharedCell{
    t.Fatal("actual checked shared mutable lexical cell identity differs")
   }
   err=lowerTypedIRInstances(p,b)
   failure,ok:=err.(irLowerFailure)
   if !ok||failure.reason!=typedIRGoClosureCaptureRefusal||failure.span!=p.SpanNode(goStmt){
    t.Fatal("actual immutable worker Send source refusal differs",err)
   }
   return
  }
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual checked adjacent source owner missing")}
  captured:=0
  for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRMakeClosure&&len(op.Places)!=0{captured++}}}
  if captured!=1{t.Fatal("actual adjacent captured source constructor missing")}
  if row.name=="reentered-helper-terminal"{
   // This exact original legal control is now supported only
   // through the independently stable repeated terminal route.
   // Leave the original source and all other refusals unchanged.
   got,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||got==nil||len(got.directLiteralFormals)!=1{t.Fatal("actual original repeated captured source receipt missing")}
   for target,receipt:=range got.directLiteralFormals{
    if target==nil||receipt==nil||!receipt.captured||receipt.owner!=entry||receipt.transfer==nil||
       len(receipt.transfer.repeatedCapturedTerminals)!=1||receipt.transfer.group==nil||
       receipt.transfer.group.frame==nil||receipt.transfer.helper==nil||!got.capturesTarget(target){
     t.Fatal("actual original repeated captured owner/helper/terminal roster differs")
    }
    for pos:=range receipt.transfer.repeatedCapturedTerminals{
     frame:=receipt.transfer.group.frame
     if frame.once(pos.block)||!frame.graph().reachable(pos.block)||
        !got.exactCapturedFormalTerminal(typedIRParentRegionSite{receipt.transfer.helper,pos.block,pos.index},target){
      t.Fatal("actual original reentered terminal not independently stable")
     }
    }
   }
   plan,err:=prepareTypedIRSharedPointers(p,q)
   if err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||plan.region.ordinaryCaptureCount(entry)!=1{
    t.Fatal("actual original repeated terminal whole ordinary capture cut missing",err)
   }
   if err:=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   return
  }
  if got,ok:=prepareTypedIRRegionImmediateClosures(b);ok||got!=nil{
   t.Fatal("adjacent unproved captured transfer gained source authority")
  }
  if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("adjacent unproved capture transfer gained ordinary carrier")}
 })}
}
