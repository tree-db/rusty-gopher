package compiler

import (
 "encoding/json"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os/exec"
 "strings"
 "testing"
)

// Measure the existing ordinary callable route with the actual checked record
// passed by value, two captured slice-header appends, and both error paths.
// No worker or parent-region authority; source-only, no execution.
func TestTypedIRWorkerlessRepeatedCallerCapturedRecordAppendOrdinarySource(t *testing.T){
 originalSource:=`package main
type Datum struct{tag uint32;offset uint64;size uint32}
type Stop uint32
func(s Stop) Error()string{return "stop"}
type Walker struct{rows []Datum}
func(r *Walker) Each(fn func(Datum)error,reverse bool)error{
 if reverse{
  for i:=len(r.rows)-1;i>=0;i--{
   if err:=fn(r.rows[i]);err!=nil{return err}
  }
  return nil
 }
 for _,v:=range r.rows{
  if err:=fn(v);err!=nil{return err}
 }
 return nil
}
func main(){
 batches:=[][]Datum{{{0,100,1},{2,200,3},{3,300,4}},{{4,400,5},{9,900,6},{8,800,7}}}
 var tags []uint32
 var prior []uint32
 var saved [2][]Datum
 for pass,values:=range batches{
  r:=&Walker{rows:values}
  var local []Datum
  err:=r.Each(func(d Datum)error{
   if d.tag==0{return nil}
   local=append(local,d)
   tags=append(tags,d.tag)
   if d.tag==9{return Stop(d.tag)}
   return nil
  },pass!=0)
  saved[pass]=local
  if pass==0{prior=tags}
  last:=local[len(local)-1]
  println(len(local),local[0].tag,local[0].offset,local[0].size,last.tag,last.offset,last.size,len(tags),err!=nil)
 }
 println(saved[0][0].tag,saved[0][1].tag,saved[1][0].tag,saved[1][1].tag,len(prior),prior[0],prior[1],len(tags),tags[0],tags[1],tags[2],tags[3])
}
`
 inspect:=func(t *testing.T,explicit bool){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,originalSource)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 census:=newTypedIRRetainedMethodCensus(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files);frame:=newTypedIRRetainedMethodFrame(ix,census)
 if entry==nil||ix==nil||frame==nil{t.Fatal("actual workerless original source frame missing")}
 local:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var id IRSymbolID
  for _,slot:=range f.Locals{if o,ok:=p.Symbols[slot].Object.(*types.Var);ok&&o.Name()==name{
   if id!=0{t.Fatal("duplicate actual source local",name)};id=slot
  }}
  if id==0{t.Fatal("actual source local missing",name)};return id
 }
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places){return false}
  pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
 }
 tags,leaf,prior,saved:=local(entry,"tags"),local(entry,"local"),local(entry,"prior"),local(entry,"saved")
 var method,ctor,call IRInstr
 var methodAt,ctorAt,invoke,outerDecl,innerDecl typedIRStaticCallablePosition
 methods,ctors,calls:=0,0,0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRGo||op.Op==IRGoClosure||op.Op==IRGoIndirect||op.Op==IRGoMethod{t.Fatal("workerless actual source gained unrelated worker")}
  if f!=entry{continue}
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch {
  case op.Op==IRMethodRef:methods++;method=op;methodAt=at
  case op.Op==IRMakeClosure:ctors++;ctor=op;ctorAt=at
  case op.Op==IRCall&&op.Callee!=0:calls++;call=op;invoke=at
  case op.Op==IRDeclare&&op.Symbol==tags:
   if outerDecl.block!=0{t.Fatal("duplicate actual outer cell declaration")};outerDecl=at
  case op.Op==IRDeclare&&op.Symbol==leaf:
   if innerDecl.block!=0{t.Fatal("duplicate actual per-iteration header declaration")};innerDecl=at
  }
 }}}
 if methods!=1||ctors!=1||calls!=1||len(method.Inputs)!=1||len(method.Results)!=1||
    len(ctor.Inputs)!=0||len(ctor.Places)!=2||len(ctor.Results)!=1||len(call.Inputs)!=2||len(call.Results)!=1||
    call.Callee!=method.Results[0]||call.Inputs[0]!=ctor.Results[0]||methodAt.block!=ctorAt.block||
    methodAt.index+1!=ctorAt.index||!frame.dominates(ctorAt,invoke)||frame.once(ctorAt.block)||
    !frame.graph().reachable(ctorAt.block)||!frame.graph().cyclic[ctorAt.block]||
    outerDecl.block==0||innerDecl.block==0||!frame.once(outerDecl.block)||frame.once(innerDecl.block)||
    !frame.dominates(outerDecl,ctorAt)||!frame.dominates(innerDecl,ctorAt)||
    len(frame.inputUses[ctor.Results[0]])!=1||frame.inputUses[ctor.Results[0]][0]!=invoke||frame.nonInput[ctor.Results[0]]{
  t.Fatal("actual repeated workerless closure formation and outer/per-iteration declaration custody differs")
 }
 // Check the original actual source MethodVal and separate literal
 // operand against the concrete declared target and sampled receiver.
 expr,source,_,ok:=ix.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||source!=ix.base.source||source==nil||source.Info==nil{t.Fatal("actual workerless checked call source missing")}
 actualCall:=expr.(*ast.CallExpr)
 sel,ok:=ast.Unparen(actualCall.Fun).(*ast.SelectorExpr)
 if !ok||len(actualCall.Args)!=2{t.Fatal("actual workerless concrete method source differs")}
 ref,ok:=b.Graph.Resolve(entry.Instance,sel)
 helper:=p.Function(method.Symbol);target:=p.Function(ctor.Symbol)
 selection:=source.Info.Selections[sel]
 if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Instance!=method.Instance||ref.Selection!=selection||
    selection==nil||selection.Kind()!=types.MethodVal||helper==nil||helper.Instance!=ref.Instance||
    helper.Receiver==0||helper.Decl==nil||helper.Decl.Name.Name!="Each"||len(helper.Params)!=2||len(helper.Results)!=1||
    source.Info.Defs[helper.Decl.Name]!=ref.Origin||target==nil||target.Closure!=ctor.Closure{
  t.Fatal("actual workerless concrete method/Graph target differs")
 }
 recv,ok:=ast.Unparen(sel.X).(*ast.Ident)
 receiver,yes:=ix.producer(method.Inputs[0])
 if !ok||!yes||source.Info.Uses[recv]!=p.Symbols[local(entry,"r")].Object||receiver.Op!=IRLoad||
    len(receiver.Places)!=1||!whole(entry,receiver.Places[0],local(entry,"r"))||
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt){t.Fatal("actual sampled receiver source object differs")}
 literal,ok:=ast.Unparen(actualCall.Args[0]).(*ast.FuncLit)
 if !ok||literal==nil{t.Fatal("actual original first visible captured source missing")}
 closure:=b.Graph.Closure(ctor.Closure)
 litRef,yes:=b.Graph.Resolve(entry.Instance,literal)
 if !ok||!yes||litRef.Kind!=typedIRClosureValue||litRef.Closure!=ctor.Closure||closure==nil||
    closure.Literal!=literal||closure.Instance!=entry.Instance||closure.Parent!=0||closure.Range!=nil||
    closure.Package!=source||target.Body!=literal.Body||target.Receiver!=0||
    len(target.Captures)!=2||len(closure.Captures)!=2||len(entry.CapturedCells)!=2||len(target.CapturedCells)!=0{
  t.Fatal("actual workerless original direct captured literal source and concrete target differs")
 }
 var originalLoop *ast.RangeStmt
 ast.Inspect(entry.Body,func(node ast.Node)bool{
  if r,ok:=node.(*ast.RangeStmt);ok{if originalLoop!=nil{t.Fatal("unexpected second original caller range")};originalLoop=r}
  return true
 })
 if originalLoop==nil{t.Fatal("actual caller range source missing")}
 inLoop:=false;ast.Inspect(originalLoop.Body,func(node ast.Node)bool{if node==actualCall{inLoop=true};return true})
 if !inLoop{t.Fatal("actual callback formation not owned by original caller range")}
 slots:=map[IRSymbolID]bool{tags:true,leaf:true};seen:=map[IRSymbolID]bool{}
 for k,slot:=range target.Captures{
  if !slots[slot]||seen[slot]||!whole(entry,ctor.Places[k],slot)||p.Symbols[slot].Object!=closure.Captures[k].Var||
     !closure.Captures[k].SharedCell||closure.Captures[k].Owner!=entry.Decl{t.Fatal("actual original per-iteration/outer lexical cells differ")}
  seen[slot]=true
 }
 sig:=directFamilySignature(p,target.Signature)
 errorType:=types.Universe.Lookup("error").Type()
 datumObj:=source.Type.Scope().Lookup("Datum")
 if datumObj==nil{t.Fatal("actual named callback Datum missing")}
 if sig==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
    !types.Identical(sig.Params().At(0).Type(),datumObj.Type())||
    !types.Identical(sig.Results().At(0).Type(),errorType)||
    !types.Identical(typedIRMethodSiteValueType(p,entry,call.Results[0]),errorType)||
    !types.Identical(ref.Signature.Params().At(0).Type(),sig)||!types.Identical(ref.Signature.Results().At(0).Type(),errorType){
  t.Fatal("actual ordinary literal and helper checked error ABI differ")
 }
 // Measure the original helper formal independently of parent
 // region or receiver-formal transfer product authorization.
 hi:=newTypedIRStaticCallableIndex(b,helper,files);hf:=newTypedIRRetainedMethodFrame(hi,census)
 if hi==nil||hf==nil||helper.Decl.Type==nil||len(helper.Decl.Type.Params.List)==0||
    len(helper.Decl.Type.Params.List[0].Names)!=1{t.Fatal("actual checked private method visible formal source missing")}
 formal:=helper.Params[0];row:=census.rows[formal];obj,ok:=p.Symbols[formal].Object.(*types.Var)
 def:=helper.Decl.Type.Params.List[0].Names[0]
 if !ok||obj==nil||hi.base.source.Info.Defs[def]!=obj||b.locals[helper.Instance][obj]!=formal||
    formal==helper.Receiver||len(hf.symbolEffects[formal])!=0||!row.prohibited||row.locals!=0||
    row.owner!=nil||row.physical!=helper||row.foreign||!types.Identical(typedIRMethodSiteType(p,p.Symbols[formal].Type),sig){
  t.Fatal("actual independent original callback formal ABI/storage differs")
 }
 uses:=map[*ast.Ident]bool{};terminals:=map[IRBlockID]bool{}
 for _,id:=range hf.roots[formal]{
  if !whole(helper,id,formal)||hf.projected[id]||len(hf.placeUses[id])!=1{t.Fatal("actual original callback formal Place use differs")}
  loadAt:=hf.placeUses[id][0];load,ok:=hf.instruction(loadAt)
  if !ok||load.Op!=IRLoad||len(load.Results)!=1||len(load.Inputs)!=0||len(load.Places)!=1{t.Fatal("actual callback formal load differs")}
  v:=load.Results[0];use:=hi.base.uses[v]
  if use.forbidden||use.calls!=1||!hf.nonInput[v]||len(hf.inputUses[v])!=0{t.Fatal("actual callback formal escapes or differs from its sole callee use")}
  at:=typedIRStaticCallablePosition{use.block,use.index};terminal,ok:=hf.instruction(at)
  if !ok||terminal.Op!=IRCall||terminal.Callee!=v||len(terminal.Inputs)!=1||len(terminal.Results)!=1||
     !hf.dominates(loadAt,at)||hf.once(at.block)||!hf.graph().reachable(at.block)||!hf.graph().cyclic[at.block]||
     terminals[at.block]||!types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Results[0]),errorType){
   t.Fatal("actual repeated original callback terminal/error result differs")
  }
  actual,owner,_,ok:=hi.base.sourceLookup(terminal.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !ok||owner!=hi.base.source{t.Fatal("actual helper terminal source missing")}
  ce:=actual.(*ast.CallExpr);sourceID,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
  if !ok||uses[sourceID]||owner.Info.Uses[sourceID]!=obj||p.SpanNode(sourceID)!=load.Span{t.Fatal("actual original terminal source formal identity differs")}
  if len(ce.Args)!=1||!types.Identical(typedIRMethodSiteValueType(p,helper,terminal.Inputs[0]),datumObj.Type()){t.Fatal("actual terminal record ABI differs")}
  argument,ok:=hi.producer(terminal.Inputs[0])
  if !ok||argument.Op!=IRLoad||len(argument.Places)!=1||!hf.dominates(hi.positions[terminal.Inputs[0]],at)||argument.Span!=p.SpanNode(ce.Args[0]){t.Fatal("actual callback receives the checked original record argument value")}
  switch a:=ast.Unparen(ce.Args[0]).(type){
  case *ast.Ident:
   if owner.Info.Uses[a]!=p.Symbols[local(helper,"v")].Object||!whole(helper,argument.Places[0],local(helper,"v")){t.Fatal("actual range record value argument differs")}
  case *ast.IndexExpr:
   field,ok:=ast.Unparen(a.X).(*ast.SelectorExpr);index,yes:=ast.Unparen(a.Index).(*ast.Ident)
   pl:=helper.Places[argument.Places[0]]
   base,bok:=hi.producer(pl.Base);idx,iok:=hi.producer(pl.Index)
   if !ok||!yes||field.Sel.Name!="rows"||owner.Info.Uses[index]!=p.Symbols[local(helper,"i")].Object||pl.Kind!=IRPlaceIndex||pl.Parent!=0||
      !bok||base.Op!=IRLoad||len(base.Places)!=1||!iok||idx.Op!=IRLoad||len(idx.Places)!=1||!whole(helper,idx.Places[0],local(helper,"i")){t.Fatal("actual reverse indexed record argument differs")}
   selected:=owner.Info.Selections[field];bp:=helper.Places[base.Places[0]]
   if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1||bp.Kind!=IRPlaceField||len(bp.Field)!=1||bp.Field[0]!=selected.Index()[0]||bp.Parent==0||base.Span!=p.SpanNode(field){t.Fatal("actual reverse record slice source selection differs")}
  default:t.Fatal("actual original callback record argument form differs")
  }
  uses[sourceID]=true;terminals[at.block]=true
  // Independently trace each actual error SSA into its checked
  // short local store, nil comparison and early return load.
  var errorSlot IRSymbolID
  errorStore:=typedIRStaticCallablePosition{}
  for _,block:=range helper.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==terminal.Results[0]&&len(op.Places)==1{
    pl:=helper.Places[op.Places[0]]
    if pl.Kind!=IRPlaceSymbol||errorSlot!=0||!hf.dominates(at,typedIRStaticCallablePosition{block.ID,j}){t.Fatal("actual terminal error result store differs")}
    errorSlot=pl.Symbol;errorStore=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
  if errorSlot==0{t.Fatal("actual original terminal error short store missing")}
  // Rejoin the actual original IfStmt, its checked short error
  // declaration, non-nil comparison, and original returned source id.
  var guard *ast.IfStmt
  ast.Inspect(helper.Body,func(n ast.Node)bool{
   x,ok:=n.(*ast.IfStmt)
   if !ok{return true}
   init,ok:=x.Init.(*ast.AssignStmt)
   if !ok||len(init.Rhs)!=1||init.Rhs[0]!=ce{return true}
   if guard!=nil{t.Fatal("duplicate actual callback error guard")};guard=x;return true
  })
  if guard==nil||guard.Else!=nil||len(guard.Body.List)!=1{t.Fatal("actual original callback error guard source missing")}
  init,ok:=guard.Init.(*ast.AssignStmt);condition,yes:=guard.Cond.(*ast.BinaryExpr);returned,rk:=guard.Body.List[0].(*ast.ReturnStmt)
  if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||!yes||condition.Op!=token.NEQ||!rk||len(returned.Results)!=1{t.Fatal("actual original callback error guard source shape differs")}
  declared,ok:=ast.Unparen(init.Lhs[0]).(*ast.Ident);checked,yes:=ast.Unparen(condition.X).(*ast.Ident)
  nilID,nk:=ast.Unparen(condition.Y).(*ast.Ident);retID,rk:=ast.Unparen(returned.Results[0]).(*ast.Ident)
  errorObj:=p.Symbols[errorSlot].Object
  if !ok||!yes||!nk||!rk||owner.Info.Defs[declared]!=errorObj||owner.Info.Uses[checked]!=errorObj||
     owner.Info.Uses[nilID]!=types.Universe.Lookup("nil")||owner.Info.Uses[retID]!=errorObj{
   t.Fatal("actual original guard declaration/comparison/return error object differs")
  }
  // Source oracle only: independently rebuild actual physical producers,
  // exact comparison and branch result, true error return and false
  // continuation to the same callback terminal, never another exit.
  type errorFlowReceipt struct{comparison typedIRStaticCallablePosition;branch,yes,no IRBlockID}
  flow:=func()(errorFlowReceipt,bool){
   fail:=func()(errorFlowReceipt,bool){return errorFlowReceipt{},false}
   zi:=newTypedIRStaticCallableIndex(b,helper,files);zf:=newTypedIRRetainedMethodFrame(zi,census)
   if zi==nil||zf==nil{return fail()}
   var result errorFlowReceipt
   reads,returns:=0,0
   for _,block:=range helper.Blocks[1:]{
    for j,op:=range block.Instrs{
     if op.Op!=IRIsNil||len(op.Inputs)!=1{continue}
     pos:=typedIRStaticCallablePosition{block.ID,j}
     load,ok:=zi.producer(op.Inputs[0])
     if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(helper,load.Places[0],errorSlot){continue}
     reads++
     if op.Token!=token.NEQ||len(op.Results)!=1||op.Span!=p.SpanNode(condition)||
        load.Span!=p.SpanNode(checked)||!zf.dominates(errorStore,zi.positions[op.Inputs[0]])||
        !zf.dominates(zi.positions[op.Inputs[0]],pos){return fail()}
     term:=block.Term
     if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=op.Results[0]||
        len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||term.Span!=p.SpanNode(guard)||
        len(zf.inputUses[op.Results[0]])!=0||!zf.nonInput[op.Results[0]]{return fail()}
     result=errorFlowReceipt{pos,block.ID,term.Targets[0],term.Targets[1]}
    }
    if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1{
     load,ok:=zi.producer(block.Term.Inputs[0])
     if ok&&load.Op==IRLoad&&len(load.Places)==1&&whole(helper,load.Places[0],errorSlot){
      returns++
     }
    }
   }
   if reads!=1||returns!=1||result.yes==0||result.no==0||result.yes==at.block||result.no==at.block{return fail()}
   yesBlock:=helper.Blocks[result.yes];term:=yesBlock.Term
   if term.Kind!=IRReturn||len(term.Inputs)!=1||term.UseResultSlots||term.Span!=p.SpanNode(returned){return fail()}
   load,ok:=zi.producer(term.Inputs[0]);pos:=zi.positions[term.Inputs[0]]
   if !ok||load.Op!=IRLoad||len(load.Places)!=1||!whole(helper,load.Places[0],errorSlot)||
      load.Span!=p.SpanNode(retID)||pos.block!=result.yes||!zf.dominates(errorStore,pos)||
      !zf.dominates(pos,typedIRStaticCallablePosition{result.yes,len(yesBlock.Instrs)}){return fail()}
   // The false successor is a continuation, not the error return.
   // Require a genuine actual reentry path to this same terminal,
   // without passing the non-nil return or another early exit.
   visited:=map[IRBlockID]bool{}
   todo:=[]IRBlockID{result.no}
   reaches:=false
   for len(todo)>0{
    next:=todo[len(todo)-1];todo=todo[:len(todo)-1]
    if next==at.block{reaches=true;continue}
    if next==0||int(next)>=len(helper.Blocks)||visited[next]||next==result.yes{continue}
    visited[next]=true;nextBlock:=helper.Blocks[next]
    if nextBlock.Term.Kind==IRReturn||nextBlock.Term.Kind==IRUnreachable{continue}
    todo=append(todo,nextBlock.Term.Targets...)
   }
   if !reaches||helper.Blocks[result.no].Term.Kind!=IRJump{return fail()}
   return result,true
  }
  receipt,ok:=flow()
  if !ok{t.Fatal("actual physical non-nil branch returns stored callback error and false loop continuation differs")}
  // Two verifier-valid source-oracle controls; the existing source
  // and original data SSA are deliberately not rewritten. Both
  // changes would have passed the previous independent counts.
  comparison:=&helper.Blocks[receipt.comparison.block].Instrs[receipt.comparison.index]
  oldToken:=comparison.Token;comparison.Token=token.EQL
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("changed nil comparator polarity should remain verifier-valid",err)}
  if _,ok:=flow();ok{t.Fatal("actual error flow oracle accepted opposite nil comparison")}
  comparison.Token=oldToken
  if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  branch:=&helper.Blocks[receipt.branch].Term
  originalTargets:=branch.Targets
  branch.Targets=[]IRBlockID{receipt.no,receipt.yes}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("swapped nil/error branch targets should remain verifier-valid",err)}
  if _,ok:=flow();ok{t.Fatal("actual error flow oracle accepted swapped branch targets")}
  branch.Targets=originalTargets
  if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  if restored,ok:=flow();!ok||restored!=receipt{t.Fatal("actual original error flow receipt not restored")}
 }
 lexical:=census.checkedUses(hi.base.source,obj)
 if len(terminals)!=2||len(uses)!=2||len(lexical)!=2||!uses[lexical[0]]||!uses[lexical[1]]||lexical[0]==lexical[1]{
  t.Fatal("actual complete two repeated callback formal source/physical terminal roster differs")
 }
 // Actual captured callback appends the checked record value to the
 // per-iteration header and the selected tag to the independent outer
 // header. Verify whole captured slot loads and stores, not just opcode names.
 // The ordinary declaration index deliberately excludes closure frames.
 // Authenticate this actual captured target independently from its checked
 // literal and physical CFG, without assuming a retained-method receipt.
 if len(target.Params)!=1||target.Body!=literal.Body{t.Fatal("actual captured record target frame or formal missing")}
 reachable,ok:=typedIRStaticCallableReach(target,0)
 if !ok{t.Fatal("actual captured record target CFG missing")}
 dominates:=func(def,use typedIRStaticCallablePosition)bool{
  if def.block==0||use.block==0||!reachable[def.block]||!reachable[use.block]{return false}
  if def.block==use.block{return def.index<use.index}
  without,ok:=typedIRStaticCallableReach(target,def.block)
  return ok&&!without[use.block]
 }
 positions:=map[IRValueID]typedIRStaticCallablePosition{}
 inputUses:=map[IRValueID][]typedIRStaticCallablePosition{}
 nonInput:=map[IRValueID]bool{}
 for _,pl:=range target.Places{if pl.Base!=0{nonInput[pl.Base]=true};if pl.Index!=0{nonInput[pl.Index]=true}}
 for _,block:=range target.Blocks[1:]{
  for _,v:=range block.Term.Inputs{nonInput[v]=true}
  for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   for _,v:=range op.Results{if _,dup:=positions[v];dup{t.Fatal("duplicate actual callback producer position")};positions[v]=at}
   for _,v:=range op.Inputs{inputUses[v]=append(inputUses[v],at)}
   if op.Callee!=0{nonInput[op.Callee]=true}
   for _,c:=range op.SelectCases{if c.Channel!=0{nonInput[c.Channel]=true};if c.Send!=0{nonInput[c.Send]=true}}
  }
 }
 sourceCall:=func(span IRSpan)*ast.CallExpr{
  var found *ast.CallExpr
  ast.Inspect(literal.Body,func(n ast.Node)bool{
   if n==nil{return true}
   if inner,ok:=n.(*ast.FuncLit);ok&&inner!=literal{return false}
   if call,ok:=n.(*ast.CallExpr);ok&&p.SpanNode(call)==span{
    if found!=nil{t.Fatal("duplicate actual callback source span")}
    found=call
   }
   return true
  })
  return found
 }
 datum,ok:=types.Unalias(datumObj.Type()).(*types.Named)
 if !ok{t.Fatal("actual named Datum type differs")}
 record,ok:=datum.Underlying().(*types.Struct)
 if !ok||record.NumFields()!=3||record.Field(0).Name()!="tag"||
    !types.Identical(record.Field(0).Type(),types.Typ[types.Uint32])||
    !types.Identical(record.Field(1).Type(),types.Typ[types.Uint64])||
    !types.Identical(record.Field(2).Type(),types.Typ[types.Uint32]){t.Fatal("actual checked record field roster differs")}
 param:=target.Params[0]
 paramObj:=p.Symbols[param].Object
 if target.Body!=literal.Body||len(literal.Type.Params.List)!=1||len(literal.Type.Params.List[0].Names)!=1||
    source.Info.Defs[literal.Type.Params.List[0].Names[0]]!=paramObj||
    !types.Identical(typedIRMethodSiteType(p,p.Symbols[param].Type),datum){t.Fatal("actual record argument/formal source identity differs")}
 defs:=map[IRValueID]IRInstr{}
 appends:=map[IRSymbolID]typedIRStaticCallablePosition{}
 stores:=map[IRSymbolID]typedIRStaticCallablePosition{}
 boxedReturns,nilReturns:=0,0
 var stopReturn typedIRStaticCallablePosition
 nilBlocks:=map[IRBlockID]bool{}
 branchValues:=map[int64]IRBlockID{}
 for _,block:=range target.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
  if _,dup:=defs[v];dup{t.Fatal("duplicate actual captured callback producer")};defs[v]=op
 }}}
 for _,block:=range target.Blocks[1:]{
  for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Places)!=1{continue}
   var slot IRSymbolID
   for _,candidate:=range []IRSymbolID{leaf,tags}{if whole(target,op.Places[0],candidate){slot=candidate}}
   if slot==0{continue}
   prod:=defs[op.Inputs[0]]
   if prod.Op!=IRAppend||prod.Spread||len(prod.Inputs)!=2||len(prod.Results)!=1||
      stores[slot].block!=0||!dominates(positions[op.Inputs[0]],at)||
      len(inputUses[op.Inputs[0]])!=1||inputUses[op.Inputs[0]][0]!=at||nonInput[op.Inputs[0]]{
    t.Fatal("actual captured header store is not the sole custody of its own variadic append result",slot)
   }
   base:=defs[prod.Inputs[0]];element:=defs[prod.Inputs[1]]
   if base.Op!=IRLoad||len(base.Places)!=1||!whole(target,base.Places[0],slot)||
      !dominates(positions[prod.Inputs[0]],positions[prod.Inputs[1]])||
      !dominates(positions[prod.Inputs[1]],positions[op.Inputs[0]]){
    t.Fatal("actual captured append source header and evaluated element order differs",slot)
   }
   ce:=sourceCall(prod.Span)
   if ce==nil{t.Fatal("actual captured append checked source missing")}
   builtin,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
   if !ok||source.Info.Uses[builtin]!=types.Universe.Lookup("append")||len(ce.Args)!=2{
    t.Fatal("actual captured append source built-in or operands differ")
   }
   baseID,ok:=ast.Unparen(ce.Args[0]).(*ast.Ident)
   if !ok||source.Info.Uses[baseID]!=p.Symbols[slot].Object||p.SpanNode(baseID)!=base.Span{
    t.Fatal("actual captured append source header object differs")
   }
   if slot==leaf{
    elementID,ok:=ast.Unparen(ce.Args[1]).(*ast.Ident)
    if !ok||source.Info.Uses[elementID]!=paramObj||element.Op!=IRLoad||len(element.Places)!=1||
       !whole(target,element.Places[0],param)||p.SpanNode(elementID)!=element.Span||
       !types.Identical(typedIRMethodSiteValueType(p,target,prod.Inputs[1]),datum){
     t.Fatal("actual captured per-iteration append element is not the record passed by value")
    }
   }else{
    selector,ok:=ast.Unparen(ce.Args[1]).(*ast.SelectorExpr)
    if !ok||element.Op!=IRLoad||len(element.Places)!=1||p.SpanNode(selector)!=element.Span{
     t.Fatal("actual captured outer append element is not the checked record tag load")
    }
    selected:=source.Info.Selections[selector]
    root,ok:=ast.Unparen(selector.X).(*ast.Ident)
    field:=target.Places[element.Places[0]]
    if !ok||source.Info.Uses[root]!=paramObj||selected==nil||selected.Kind()!=types.FieldVal||
       selected.Obj()!=record.Field(0)||field.Kind!=IRPlaceField||field.Base!=0||
       len(field.Field)!=1||field.Field[0]!=0||!whole(target,field.Parent,param)||
       !types.Identical(typedIRMethodSiteValueType(p,target,prod.Inputs[1]),types.Typ[types.Uint32]){
     t.Fatal("actual captured outer append field selection and physical checked passed record root differ")
    }
   }
   stores[slot]=at;appends[slot]=positions[op.Inputs[0]]
  }
  if block.Term.Kind==IRBranch&&len(block.Term.Inputs)==1&&len(block.Term.Targets)==2{
   cond:=defs[block.Term.Inputs[0]]
   if cond.Op==IRBinary&&cond.Token==token.EQL&&len(cond.Inputs)==2{
    field:=defs[cond.Inputs[0]];constantOp:=defs[cond.Inputs[1]]
    if field.Op==IRLoad&&len(field.Places)==1&&constantOp.Op==IRConst&&constantOp.Constant!=nil{
     place:=target.Places[field.Places[0]]
     if place.Kind==IRPlaceField&&len(place.Field)==1&&place.Field[0]==0&&whole(target,place.Parent,param){
      value,exact:=constant.Int64Val(constantOp.Constant)
      if !exact||(value!=0&&value!=9)||branchValues[value]!=0{t.Fatal("actual checked callback filter/stop comparison differs")}
      branchValues[value]=block.Term.Targets[0]
     }
    }
   }
  }
  if block.Term.Kind==IRReturn&&len(block.Term.Inputs)==1{
   prod:=defs[block.Term.Inputs[0]]
   switch prod.Op{
   case IRZero:nilReturns++;nilBlocks[block.ID]=true
   case IRBox:
    if len(prod.Inputs)!=1||!types.Identical(typedIRMethodSiteValueType(p,target,block.Term.Inputs[0]),errorType){t.Fatal("actual callback boxed error return type differs")}
    concrete:=typedIRMethodSiteValueType(p,target,prod.Inputs[0]);if concrete==nil{t.Fatal("actual original boxed concrete error type missing")}
    named,ok:=types.Unalias(concrete).(*types.Named)
    if !ok||named.Obj().Name()!="Stop"||named.Obj().Pkg()!=source.Type{t.Fatal("actual callback concrete original Stop error source differs")}
    stopReturn=typedIRStaticCallablePosition{block.ID,len(block.Instrs)}
    boxedReturns++
   default:t.Fatal("actual callback error return producer not original nil/box")
   }
  }
 }
 if len(appends)!=2||len(stores)!=2||!dominates(stores[leaf],appends[tags])||
    boxedReturns!=1||nilReturns!=2||stopReturn.block==0||!dominates(stores[tags],stopReturn)||
    len(branchValues)!=2||!nilBlocks[branchValues[0]]||branchValues[9]!=stopReturn.block{t.Fatal("actual independent captured append/header stores and skip/nil/concrete error return roster differs",stores,boxedReturns,nilReturns)}
 // The original caller retains each per-iteration header in saved
 // and separately samples prior outer tags only on the first pass.
 // Trace both whole-header samples and later loads, after the actual
 // callback error-return site and outside the caller range as appropriate.
 var savedAt,priorAt typedIRStaticCallablePosition
 priorSeen,tagsSeen,savedSeen,localSeen:=false,false,false,false
 for _,block:=range entry.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1{
   pl:=entry.Places[op.Places[0]]
   if pl.Kind==IRPlaceIndex&&whole(entry,pl.Parent,saved){
    sample,ok:=ix.producer(op.Inputs[0])
    if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(entry,sample.Places[0],leaf)||savedAt.block!=0||!frame.dominates(invoke,at){t.Fatal("actual retained per-iteration record header sample differs")}
    savedAt=at
   }
   if whole(entry,op.Places[0],prior){
    sample,ok:=ix.producer(op.Inputs[0])
    if ok&&sample.Op==IRZero{if !frame.once(at.block){t.Fatal("actual prior header zero initialization reenters")};continue}
    if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(entry,sample.Places[0],tags)||priorAt.block!=0||!frame.dominates(invoke,at){t.Fatal("actual original prior outer header sample differs")}
    priorAt=at
   }
  }
  if op.Op!=IRLoad||len(op.Places)!=1{continue}
  pl:=entry.Places[op.Places[0]]
  // A record field can load directly through the checked index Place
  // parent rather than materializing an intermediate record SSA load.
  for pl.Kind==IRPlaceField&&pl.Parent!=0{pl=entry.Places[pl.Parent]}
  if pl.Kind!=IRPlaceIndex{continue}
  base,ok:=ix.producer(pl.Base)
  if !ok||base.Op!=IRLoad||len(base.Places)!=1{continue}
  bp:=base.Places[0]
  if frame.dominates(invoke,at)&&whole(entry,bp,leaf){localSeen=true}
  if frame.once(at.block)&&whole(entry,bp,prior){priorSeen=true}
  if frame.once(at.block)&&whole(entry,bp,tags){tagsSeen=true}
  sample:=entry.Places[bp]
  if frame.once(at.block)&&sample.Kind==IRPlaceIndex&&whole(entry,sample.Parent,saved){savedSeen=true}
 }}
 if savedAt.block==0||priorAt.block==0||!frame.dominates(savedAt,priorAt)||!priorSeen||!tagsSeen||!savedSeen||!localSeen{
  t.Fatal("actual original caller saved per-iteration and old/new outer header observations differ")
 }
 // This source measurement deliberately uses the existing workerless
 // ordinary route, never borrowed parent-region proof. The actual
 // original default failed specifically at generic captured nil-slice
 // growth, before any application. Preserve that expected refusal.
 plan,err:=prepareTypedIRSharedPointers(p,q)
 if err!=nil||plan!=nil&&plan.region!=nil{t.Fatal("actual workerless source did not remain outside shared parent region",err)}
 if p.Compiler==nil||p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{
  t.Fatal("actual source helper unexpectedly granted heap-profile authority")
 }
 if !explicit{
  err:=emitTypedIR(p,q)
  if err==nil||!strings.Contains(err.Error(),"typed memory: append needs the authenticated Go target heap-growth profile"){
   t.Fatal("actual default captured local/outer growing append boundary changed",err)
  }
  return
 }
 // Independently recheck the identical original source and physical
 // program (the default failed emitter is never reused), then load
 // the actual Go driver's environment and the native compiler's
 // established exact SDK-source/size-class receipt. No synthesized
 // allocator facts or default grant.
 command:=exec.Command("go","env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOEXPERIMENT","GOFLAGS","GOROOT","CGO_ENABLED")
 command.Dir=p.Compiler.root
 bytes,err:=command.Output()
 if err!=nil{t.Fatal("actual Go driver heap-profile environment",err)}
 var env map[string]string
 if err=json.Unmarshal(bytes,&env);err!=nil{t.Fatal(err)}
 classes,receipt,flag,root,err:=verifiedHeapProfileFromEnvironment(heapMode,env)
 if err!=nil||classes==""||len(receipt)==0||flag!=heapBuildFlag||root==""||root!=p.StockProfile.GoRoot{
  t.Fatal("actual explicit authenticated heap growth receipt failed",err)
 }
 p.Compiler.heapClasses=classes
 p.Compiler.heapGoRoot=root
 p.Compiler.heapProfileName=heapMode
 p.Compiler.heapNoInline=false
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual explicitly authenticated heap-profile captured record append ordinary source emission refused",err)}
 }
 t.Run("default-growing-append-refused",func(t *testing.T){inspect(t,false)})
 t.Run("actual-explicit-heap-profile-ordinary-source",func(t *testing.T){inspect(t,true)})
}
