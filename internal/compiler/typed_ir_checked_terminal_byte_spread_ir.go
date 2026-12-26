package compiler

// This is an ordinary checked semantic proof, not an append-capacity
// implementation or a new ordinary emission policy. It recognizes the
// complete source/IR of a method which evaluates a three-result bound
// method call, discards only the selected middle result, returns the
// original error on failure, and otherwise returns one byte-slice spread.
// The nil destination is a separate caller premise. No heap/default
// allocation claim, provider substitution or source omission follows.
import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

type typedIRCheckedTerminalByteSpreadSource struct {
 Status string
 DestinationParameter int
 SourceAuthority bool
 info *types.Info
 declaration *ast.FuncDecl
 origin,lower *types.Func
 receiver,forwarded,destination,value,originalError *types.Var
 assignment *ast.AssignStmt
 lowerCall,spread *ast.CallExpr
 errorGuard *ast.IfStmt
 errorReturn,successReturn *ast.ReturnStmt
}

func typedIRCheckedTerminalByteSpreadSourceFor(info *types.Info,decl *ast.FuncDecl,origin,lower *types.Func)(*typedIRCheckedTerminalByteSpreadSource,error){
 fail:=func(reason string)(*typedIRCheckedTerminalByteSpreadSource,error){return nil,fmt.Errorf("unproved checked terminal byte-spread source: %s",reason)}
 if info==nil||decl==nil||decl.Name==nil||decl.Body==nil||origin==nil||lower==nil||origin==lower||origin.Origin()!=origin||lower.Origin()!=lower||
 info.Defs[decl.Name]!=origin||len(decl.Body.List)!=3{return fail("exact actual original three-statement method and distinct lower")}
 sig,ok:=origin.Type().(*types.Signature);ls,ok2:=lower.Type().(*types.Signature)
 bytes:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
 if !ok||!ok2||sig.Recv()==nil||ls.Recv()==nil||sig.Variadic()||ls.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
 typedIRParamLen(ls.TypeParams())!=0||typedIRParamLen(ls.RecvTypeParams())!=0||sig.Params().Len()!=2||sig.Results().Len()!=2||ls.Params().Len()!=3||ls.Results().Len()!=3||
 !types.Identical(sig.Recv().Type(),ls.Recv().Type())||!types.Identical(sig.Params().At(0).Type(),ls.Params().At(0).Type())||
 !types.Identical(sig.Params().At(1).Type(),bytes)||!types.Identical(ls.Params().At(1).Type(),bytes)||!types.Identical(ls.Params().At(2).Type(),types.Typ[types.Bool])||
 !types.Identical(sig.Results().At(0).Type(),bytes)||!types.Identical(sig.Results().At(1).Type(),errType)||
 !types.Identical(ls.Results().At(0).Type(),bytes)||!types.Identical(ls.Results().At(1).Type(),types.Typ[types.Bool])||!types.Identical(ls.Results().At(2).Type(),errType)||
 sig.Results().At(0).Name()!=""||sig.Results().At(1).Name()!=""{return fail("actual receiver, forwarded value, byte destination, boolean and original result types")}
 receiver,forwarded,dst:=sig.Recv(),sig.Params().At(0),sig.Params().At(1)
 use:=func(expr ast.Expr,obj types.Object)*ast.Ident{id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok||info.Uses[id]!=obj{return nil};return id}
 nilExpr:=func(e ast.Expr)bool{return typedIROwnedLifecycleNil(info,e)}
 define:=func(e ast.Expr)*types.Var{id,ok:=ast.Unparen(e).(*ast.Ident);if !ok||id.Name=="_"{return nil};v,_:=info.Defs[id].(*types.Var);return v}
 a,ok:=decl.Body.List[0].(*ast.AssignStmt)
 if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=3||len(a.Rhs)!=1{return fail("actual evaluated three-result fresh short assignment")}
 val,originalError:=define(a.Lhs[0]),define(a.Lhs[2])
 blank,bok:=ast.Unparen(a.Lhs[1]).(*ast.Ident)
 if val==nil||originalError==nil||val==originalError||!bok||blank.Name!="_"||!types.Identical(val.Type(),bytes)||!types.Identical(originalError.Type(),errType){return fail("actual value, blank middle bool, and original error locals")}
 call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||len(call.Args)!=3{return fail("actual direct checked three-argument method call")}
 forwardedUse:=use(call.Args[0],forwarded)
 if forwardedUse==nil||!nilExpr(call.Args[1])||use(call.Args[2],types.Universe.Lookup("false"))==nil{return fail("actual forwarded input, literal nil byte destination and canonical false")}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok{return fail("actual bound method selection")}
 recvUse:=use(sel.X,receiver);selection:=info.Selections[sel]
 if recvUse==nil||selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=lower||len(selection.Index())!=1||!types.Identical(selection.Recv(),receiver.Type()){return fail("actual same original direct receiver method")}
 tuple,ok:=info.TypeOf(call).(*types.Tuple)
 if !ok||tuple.Len()!=3{return fail("actual checked three-result tuple")}
 for j:=0;j<3;j++{if !types.Identical(tuple.At(j).Type(),ls.Results().At(j).Type()){return fail("actual ordered checked tuple result identities")}}
 guard,ok:=decl.Body.List[1].(*ast.IfStmt)
 if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("actual single original error guard")}
 cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
 if !ok||cond.Op!=token.NEQ||!nilExpr(cond.Y){return fail("actual original nonnil error comparison")}
 errTestUse:=use(cond.X,originalError);if errTestUse==nil{return fail("actual checked original error guard local")}
 errorRet,ok:=guard.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(errorRet.Results)!=2||!nilExpr(errorRet.Results[0]){return fail("actual explicit nil-byte error return")}
 errRetUse:=use(errorRet.Results[1],originalError);if errRetUse==nil{return fail("actual unchanged original error return")}
 success,ok:=decl.Body.List[2].(*ast.ReturnStmt)
 if !ok||len(success.Results)!=2||!nilExpr(success.Results[1]){return fail("actual explicit successful nil-error return")}
 spread,ok:=ast.Unparen(success.Results[0]).(*ast.CallExpr)
 if !ok||!spread.Ellipsis.IsValid()||len(spread.Args)!=2||use(spread.Fun,types.Universe.Lookup("append"))==nil||
 !types.Identical(info.TypeOf(spread),bytes)||!types.Identical(info.TypeOf(spread.Args[1]),bytes){return fail("actual canonical terminal []byte spread")}
 dstUse,valUse:=use(spread.Args[0],dst),use(spread.Args[1],val)
 if dstUse==nil||valUse==nil{return fail("actual same original destination and returned lower bytes")}
 wanted:=map[types.Object]map[*ast.Ident]bool{receiver:{recvUse:true},forwarded:{forwardedUse:true},dst:{dstUse:true},val:{valUse:true},originalError:{errTestUse:true,errRetUse:true}}
 count:=0;invalid:=false
 ast.Inspect(decl.Body,func(n ast.Node)bool{
  if invalid{return false}
  if id,ok:=n.(*ast.Ident);ok&&wanted[info.Uses[id]]!=nil{
   if !wanted[info.Uses[id]][id]{invalid=true;return false};count++
  }
  return true
 })
 if invalid||count!=6{return fail("complete actual receiver, forwarded input, destination and returned tuple-local use census")}
 return &typedIRCheckedTerminalByteSpreadSource{Status:"checked_actual_terminal_byte_spread_source_only_no_capacity_authority",DestinationParameter:1,info:info,declaration:decl,origin:origin,lower:lower,receiver:receiver,forwarded:forwarded,destination:dst,value:val,originalError:originalError,assignment:a,lowerCall:call,spread:spread,errorGuard:guard,errorReturn:errorRet,successReturn:success},nil
}

type typedIRCheckedTerminalByteSpreadIR struct {
 Status string
 Caller,Lower IRInstanceID
 Tuple *typedIRCheckedTupleBlankAssignmentIR
 DestinationSlot,ValueSlot,ErrorSlot IRSymbolID
 ErrorGuard,ErrorReturn,SuccessReturn IRBlockID
 Append typedIRArchivedNilAppendGetIRPoint
 AppendValue IRValueID
 ConditionalNilDestination bool
 SourceAuthority,CapacityAuthority bool
 source,p *IRProgram
 bindings *typedIRInstanceBindings
 frame *IRFunction
 checked *typedIRCheckedTerminalByteSpreadSource
}

// All actual operations and values of the original frame are accounted
// once, including a real evaluated-but-unused middle result. This takes
// the ordinary graph only. The proof describes source semantics even for
// nonnil destinations; an exact nil caller premise is still required to
// apply the old-capacity-zero specialization, if independently qualified.
func typedIRCheckedTerminalByteSpreadIRFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,checked *typedIRCheckedTerminalByteSpreadSource)(*typedIRCheckedTerminalByteSpreadIR,error){
 fail:=func(reason string)(*typedIRCheckedTerminalByteSpreadIR,error){return nil,fmt.Errorf("unproved actual checked terminal byte-spread IR: %s",reason)}
 if source==nil||p==nil||source!=p||b==nil||b.Program!=p||b.Graph==nil||f==nil||checked==nil||checked.SourceAuthority||
 b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
 f.Decl!=checked.declaration||f.Body!=f.Decl.Body||f.Receiver==0||len(f.Params)!=2||len(f.Results)!=2{return fail("exact ordinary expanded source/IR method frame")}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Origin!=checked.origin||inst.Decl!=f.Decl||inst.Package==nil||inst.Package.Info!=checked.info||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return fail("same actual checked source method identity")}
 again,e:=typedIRCheckedTerminalByteSpreadSourceFor(checked.info,f.Decl,checked.origin,checked.lower);if e!=nil{return nil,e};if !reflect.DeepEqual(again,checked){return fail("same rederived original checked source shape")}
 tuple,e:=typedIRCheckedTupleBlankAssignmentIRFor(source,p,b,f,checked.assignment,checked.lower,1,true);if e!=nil{return nil,e}
 if tuple==nil||tuple.SourceAuthority||len(tuple.Slots)!=3||len(tuple.Method.Results)!=3||tuple.BlankIndex!=1||tuple.Slots[1]!=0||tuple.BlankValue!=tuple.Method.Results[1]{return fail("actual complete three-result tuple and checked middle blank")}
 site,c,e:=typedIRCheckedTupleCallFor(source,p,b,f,checked.lowerCall,checked.lower,true);if e!=nil{return nil,e}
 if !reflect.DeepEqual(site,&tuple.Method){return fail("same actual independently rederived evaluated method call")}
 destination:=typedIRCheckedTupleSymbolFor(p,f,checked.destination,f.Params)
 val,errSlot:=tuple.Slots[0],tuple.Slots[2]
 if destination==0||destination!=f.Params[1]||val==0||errSlot==0||val==errSlot||typedIRCheckedTupleSymbolFor(p,f,checked.value,f.Locals)!=val||typedIRCheckedTupleSymbolFor(p,f,checked.originalError,f.Locals)!=errSlot{return fail("same exact original destination and result locals")}
 for _,j:=range []int{0,2}{if !c.declareStore(checked.assignment,checked.assignment.Lhs[j],tuple.Slots[j],site.Results[j],site.Call.Block,site.Call.Instruction){return fail("actual complete tuple local declaration/store")}}
 if len(f.Locals)!=2||len(c.stores)!=2{return fail("only actual two nonblank local slots")}
 cond:=ast.Unparen(checked.errorGuard.Cond).(*ast.BinaryExpr)
 test,ok:=c.find(cond,IRIsNil)
 if !ok||test.point.Block!=site.Call.Block||test.op.Token!=token.NEQ||len(test.op.Inputs)!=1||len(test.op.Results)!=1||
 !typedIRArchivedProjectedCheckedBooleanType(checked.info.TypeOf(cond),c.typeOf(test.op.Results[0]))||!c.mark(test)||
 !c.load(test.op.Inputs[0],cond.X,errSlot,test.point.Block){return fail("actual original checked nonnil error test")}
 yes,no,ok:=c.branch(checked.errorGuard,test);if !ok{return fail("actual original error branch edges")}
 bytes:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
 errorValues,ok:=c.returnAt(checked.errorReturn,yes)
 if !ok||!c.zero(errorValues[0],checked.errorReturn.Results[0],bytes,yes)||!c.load(errorValues[1],checked.errorReturn.Results[1],errSlot,yes){return fail("actual error return nil bytes and same original error")}
 appendOp,ok:=c.find(checked.spread,IRAppend)
 if !ok||!c.falseContinuation(checked.errorGuard,no,appendOp.point.Block)||appendOp.op.Symbol==0||int(appendOp.op.Symbol)>=len(p.Symbols)||
 p.Symbols[appendOp.op.Symbol].Object!=types.Universe.Lookup("append")||!appendOp.op.Spread||appendOp.op.Ellipsis||len(appendOp.op.Inputs)!=2||
 len(appendOp.op.Results)!=1||len(appendOp.op.Places)!=0||!types.Identical(c.typeOf(appendOp.op.Results[0]),bytes)||!c.mark(appendOp)||
 !c.load(appendOp.op.Inputs[0],checked.spread.Args[0],destination,appendOp.point.Block)||!c.load(appendOp.op.Inputs[1],checked.spread.Args[1],val,appendOp.point.Block){return fail("actual final canonical one-spread byte append on same formal and returned local")}
 success,ok:=c.returnAt(checked.successReturn,appendOp.point.Block)
 if !ok||success[0]!=appendOp.op.Results[0]||!c.zero(success[1],checked.successReturn.Results[1],errType,appendOp.point.Block){return fail("actual direct original append result and nil error return")}
 uses:=typedIRCheckedTupleUseCounts(f)
 n:=0
 for _,bb:=range f.Blocks[1:]{
  if !c.blocks[bb.ID]{return fail("complete actual original CFG block census")}
  for j,i:=range bb.Instrs{
   n++;pt:=typedIRStaticCallablePosition{bb.ID,j}
   if !c.consumed[pt]||len(i.SelectCases)!=0||i.SelectDefault||i.Closure!=0||i.Ellipsis||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
   i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Index!=0||i.Spread!=(i.Op==IRAppend&&bb.ID==appendOp.point.Block&&j==appendOp.point.Instruction)||
   i.Op!=IRMethodRef&&(i.Receiver!=IRReceiverNone||i.Instance!=0){return fail("complete actual original instruction census")}
   if i.Op==IRLoad&&len(i.Places)==1{pl:=f.Places[i.Places[0]];if origin,ok:=c.stores[pl.Symbol];ok&&!typedIRStaticCallableDominates(f,origin,pt){return fail("actual fresh tuple local sole store dominates loads")}}
  }
 }
 if n!=len(c.consumed)||len(c.blocks)!=len(f.Blocks)-1||len(c.places)!=len(f.Places)-1||len(c.producers)!=len(f.Values)-1{return fail("complete actual original place, block, value and instruction census")}
 for id:=range c.producers{want:=1;if id==tuple.BlankValue{want=0};if uses[id]!=want{return fail("actual complete SSA use census, evaluated blank alone unused")}}
 for id:=range uses{if _,ok:=c.producers[id];!ok{return fail("no unbound actual SSA use")}}
 return &typedIRCheckedTerminalByteSpreadIR{Status:"checked_actual_terminal_byte_spread_ir_only_no_capacity_authority",Caller:f.Instance,Lower:site.Target,Tuple:tuple,DestinationSlot:destination,ValueSlot:val,ErrorSlot:errSlot,ErrorGuard:test.point.Block,ErrorReturn:yes,SuccessReturn:appendOp.point.Block,Append:appendOp.point,AppendValue:appendOp.op.Results[0],ConditionalNilDestination:true,source:source,p:p,bindings:b,frame:f,checked:checked},nil
}


// One actual caller-side nil premise. This is deliberately not an
// all-callers reachability/escape theorem and does not permit changing
// the ordinary method renderer globally. A conditional component may
// rejoin this exact source/IR call, while ordinary emission still needs
// an independent complete call-site and allocator proof.
type typedIRCheckedTerminalByteSpreadNilCaller struct {
 Status string
 Caller,Target IRInstanceID
 Call,Method,NilArgument typedIRArchivedNilAppendGetIRPoint
 DestinationValue IRValueID
 SourceAuthority,CapacityAuthority bool
 source,p *IRProgram
 bindings *typedIRInstanceBindings
 frame *IRFunction
 proof *typedIRCheckedTerminalByteSpreadIR
 sourceCall *ast.CallExpr
}
// This proves only stable by-value parameter/receiver samples. A caller
// that assigns or takes the address of either source formal (or captures
// it in a nested closure) needs a genuine reaching-write proof, rather
// than a load span and slot identity. Writes to a source expression
// containing the formal are conservatively refused, including pointee
// field writes; no alias analysis or immutable object claim follows.
func typedIRCheckedTerminalStableOperandSource(info *types.Info,body ast.Node,v *types.Var)bool{
 if info==nil||body==nil||v==nil{return false}
 contains:=func(n ast.Node)bool{
  if n==nil{return false}
  found:=false
  ast.Inspect(n,func(x ast.Node)bool{
   if id,ok:=x.(*ast.Ident);ok&&info.Uses[id]==v{found=true}
   return !found
  })
  return found
 }
 valid:=true
 ast.Inspect(body,func(n ast.Node)bool{
  if !valid{return false}
  switch x:=n.(type){
  case *ast.AssignStmt:
   for _,lhs:=range x.Lhs{if contains(lhs){valid=false;break}}
  case *ast.RangeStmt:
   if contains(x.Key)||contains(x.Value){valid=false}
  case *ast.IncDecStmt:
   if contains(x.X){valid=false}
  case *ast.UnaryExpr:
   if x.Op==token.AND&&contains(x.X){valid=false}
  case *ast.FuncLit:
   if contains(x.Body){valid=false}
  }
  return valid
 })
 return valid
}

// The checked source restriction is independent of the actual IR
// census: no other instruction may directly use these slot places or
// their parent chains for mutation/addressing/capture. A load of a
// pointer's value does not grant an address of the formal pointer slot.
func typedIRCheckedTerminalStableOperandIR(f *IRFunction,slot IRSymbolID)bool{
 if f==nil||slot==0{return false}
 for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
  if i.Symbol==slot{return false}
  for _,id:=range i.Places{
   seen:=map[IRPlaceID]bool{}
   for id!=0{
    if int(id)>=len(f.Places)||seen[id]{return false}
    seen[id]=true
    place:=f.Places[id]
    if place.ID!=id{return false}
    if place.Symbol==slot&&i.Op!=IRLoad{return false}
    id=place.Parent
   }
  }
 }}
 return true
}

// Incoming Go arguments bind to the generated frame in source signature
// order. Symbol/object membership alone cannot establish that order:
// same-typed formals may be permuted while every load remains valid SSA.
func typedIRCheckedTerminalCallerFormals(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,x *typedIRInstance)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||x==nil||b.Graph.Instance(f.Instance)!=x||
 x.Origin==nil||x.Origin.Origin()!=x.Origin||x.External||x.Manual!=nil||x.LocalResource!=nil||
 x.Package==nil||x.Package.Info==nil||x.Decl!=f.Decl||f.Decl==nil||f.Decl.Type==nil||
 x.Package.Info.Defs[f.Decl.Name]!=x.Origin||len(x.Args)!=0||x.Signature==nil||
 f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||b.functions[f.Instance]!=f.Symbol||
 f.Signature==0||int(f.Signature)>=len(p.Types)||f.Package!=p.packageIDs[x.Package.Type]||
 p.SourcePackage(f.Package)!=x.Package{return false}
 original,ok:=x.Origin.Type().(*types.Signature)
 actual,ok2:=p.Types[f.Signature].Go.(*types.Signature)
 if !ok||!ok2||typedIRParamLen(original.TypeParams())!=0||typedIRParamLen(original.RecvTypeParams())!=0||
 original.Variadic()||!types.Identical(original,x.Signature)||!types.Identical(actual,x.Signature)||
 len(f.Params)!=original.Params().Len()||len(f.Results)!=original.Results().Len(){return false}
 function:=p.Symbols[f.Symbol]
 if function.ID!=f.Symbol||function.Object!=x.Origin||function.Kind!=IRSymbolFunc||function.Type!=f.Signature||
 function.External||function.Package!=f.Package{return false}
 sameRecv:=func(a,z *types.Signature)bool{
  if a.Recv()==nil||z.Recv()==nil{return a.Recv()==nil&&z.Recv()==nil}
  return types.Identical(a.Recv().Type(),z.Recv().Type())
 }
 // The canonical IR signature type intentionally ignores receivers.
 // Rejoin receiver identity through the exact instance and source
 // receiver slot instead of using a possibly interned receiver type.
 if !sameRecv(original,x.Signature){return false}
 slots:=b.locals[f.Instance]
 if slots==nil{return false}
 seen:=map[IRSymbolID]bool{}
 checkSlot:=func(v *types.Var,slot IRSymbolID)bool{
  if v==nil||slot==0||int(slot)>=len(p.Symbols)||seen[slot]||slots[v]!=slot{return false}
  symbol:=p.Symbols[slot]
  if symbol.ID!=slot||symbol.Object!=v||symbol.Kind!=IRSymbolVar||symbol.Global||symbol.External||
   symbol.Package!=f.Package||symbol.Type==0||int(symbol.Type)>=len(p.Types)||
   !types.Identical(p.Types[symbol.Type].Go,v.Type()){return false}
  seen[slot]=true
  return true
 }
 info:=x.Package.Info
 if original.Recv()==nil{
  if f.Receiver!=0||f.Decl.Recv!=nil{return false}
 }else{
  if f.Decl.Recv==nil||len(f.Decl.Recv.List)!=1||len(f.Decl.Recv.List[0].Names)!=1||
   info.Defs[f.Decl.Recv.List[0].Names[0]]!=original.Recv()||!checkSlot(original.Recv(),f.Receiver){return false}
 }
 // Only explicitly named ordinary source parameters are in scope.
 ordinal:=0
 if f.Decl.Type.Params==nil{return false}
 for _,field:=range f.Decl.Type.Params.List{
  if len(field.Names)==0{return false}
  for _,name:=range field.Names{
   if ordinal>=original.Params().Len()||name.Name=="_"||info.Defs[name]!=original.Params().At(ordinal)||
    !checkSlot(original.Params().At(ordinal),f.Params[ordinal]){return false}
   ordinal++
  }
 }
 if ordinal!=original.Params().Len(){return false}
 for i:=0;i<original.Results().Len();i++{
  if !checkSlot(original.Results().At(i),f.Results[i]){return false}
 }
 return true
}

func typedIRCheckedTerminalByteSpreadNilCallerFor(source,p *IRProgram,b *typedIRInstanceBindings,caller *IRFunction,call *ast.CallExpr,proof *typedIRCheckedTerminalByteSpreadIR)(*typedIRCheckedTerminalByteSpreadNilCaller,error){
 fail:=func(reason string)(*typedIRCheckedTerminalByteSpreadNilCaller,error){return nil,fmt.Errorf("unproved actual selected terminal byte-spread nil caller: %s",reason)}
 if source==nil||p!=source||b==nil||b.Program!=p||b.Graph==nil||caller==nil||call==nil||proof==nil||proof.SourceAuthority||proof.CapacityAuthority||
 proof.source!=source||proof.p!=p||proof.bindings!=b||proof.frame==nil||proof.checked==nil||!proof.ConditionalNilDestination||
 b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
 caller.Decl==nil||caller.Body!=caller.Decl.Body||caller.InitOwner||caller.Closure!=0||caller.ManualAdapter!=0||len(caller.Captures)!=0||len(caller.CapturedCells)!=0||
 b.functions[caller.Instance]!=caller.Symbol||p.Function(caller.Symbol)!=caller||call.Ellipsis.IsValid()||len(call.Args)!=2{return fail("exact ordinary expanded source/IR caller and conditional method proof")}
 checked,e:=typedIRCheckedTerminalByteSpreadIRFor(source,p,b,proof.frame,proof.checked);if e!=nil{return nil,e};if !reflect.DeepEqual(checked,proof){return fail("same rederived actual original target shape")}
 inst:=b.Graph.Instance(caller.Instance)
 if inst==nil||inst.External||inst.Decl!=caller.Decl||inst.Package==nil||inst.Package.Info==nil{return fail("actual checked caller declaration")}
 if e:=verifyTypedIRFunction(p,caller);e!=nil{return nil,e}
 if !typedIRCheckedTerminalCallerFormals(p,b,caller,inst){return fail("exact checked ordered caller formals and separate receiver")}
 info:=inst.Package.Info
 found:=0;ast.Inspect(caller.Body,func(n ast.Node)bool{if n==call{found++};return true})
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if found!=1||!ok||!typedIROwnedLifecycleNil(info,call.Args[1]){return fail("actual unique immediate method source call with literal nil destination")}
 ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
 if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Instance!=proof.Caller||ref.Origin!=proof.checked.origin||ref.Selection!=info.Selections[sel]||ref.ReceiverBase!=sel.X||
 ref.Signature==nil||ref.Signature.Variadic()||ref.Signature.Params().Len()!=2||ref.Signature.Results().Len()!=2||len(ref.ReceiverPath)!=0||
 !types.Identical(ref.Signature,proof.checked.origin.Type()){return fail("actual exact nonpromoted bound method target and signature")}
 bytes:=types.NewSlice(types.Typ[types.Uint8])
 if !types.Identical(ref.Signature.Params().At(1).Type(),bytes){return fail("actual checked nil destination formal type")}
 targetSymbol:=b.functions[proof.Caller]
 if targetSymbol==0||int(targetSymbol)>=len(p.Symbols)||p.Symbols[targetSymbol].Object!=proof.checked.origin||p.Function(targetSymbol)!=proof.frame{return fail("same actual generated target symbol")}
 producers:=map[IRValueID]typedIRArchivedNilAppendGetActualInstr{}
 var actual typedIRArchivedNilAppendGetActualInstr;matches:=0
 for _,bb:=range caller.Blocks[1:]{for j,i:=range bb.Instrs{
  row:=typedIRArchivedNilAppendGetActualInstr{typedIRArchivedNilAppendGetIRPoint{bb.ID,j,i.Span},i}
  for _,v:=range i.Results{if v==0||int(v)>=len(caller.Values)||producers[v].point.Block!=0{return fail("actual unique caller SSA producer")};producers[v]=row}
  if i.Op==IRCall&&i.Span==source.SpanNode(call){actual=row;matches++}
 }}
 if matches!=1||actual.op.Callee==0||actual.op.Instance!=0||actual.op.Symbol!=0||actual.op.Receiver!=IRReceiverNone||len(actual.op.Inputs)!=2||
 len(actual.op.Results)!=2||len(actual.op.Places)!=0||actual.op.Ellipsis||actual.op.Spread{return fail("actual unique evaluated direct bound method IR call")}
 method,ok:=producers[actual.op.Callee]
 if !ok||method.point.Block!=actual.point.Block||method.point.Instruction>=actual.point.Instruction||method.op.Op!=IRMethodRef||
 method.op.Span!=source.SpanNode(call.Fun)||method.op.Instance!=proof.Caller||method.op.Symbol!=targetSymbol||method.op.Receiver!=irCallableReceiverMode(ref.ReceiverMode)||
 len(method.op.Results)!=1||method.op.Results[0]!=actual.op.Callee||len(method.op.Inputs)!=1||len(method.op.Places)!=0{return fail("actual immediate bound method reference and original receiver sample")}
 // Admit only direct local samples. Address/dereference/promoted receiver
 // forms and arbitrary forwarded expressions require their own checked proof.
 receiverIdent,ok:=sel.X.(*ast.Ident)
 if !ok{return fail("actual direct checked receiver identifier")}
 receiverVar,ok:=info.Uses[receiverIdent].(*types.Var)
 if !ok||receiverVar==nil||ref.DeclaredReceiver==nil||ref.ReceiverType==nil||
 !types.Identical(receiverVar.Type(),ref.DeclaredReceiver)||!types.Identical(ref.ReceiverType,ref.DeclaredReceiver){
 return fail("actual direct checked receiver type without implicit adaptation")}
 if _,ok:=ref.DeclaredReceiver.(*types.Pointer);!ok{return fail("actual direct checked pointer receiver")}
 forwardedIdent,ok:=call.Args[0].(*ast.Ident)
 if !ok{return fail("actual direct checked forwarded argument identifier")}
 forwardedVar,ok:=info.Uses[forwardedIdent].(*types.Var)
 if !ok||forwardedVar==nil||!types.Identical(forwardedVar.Type(),ref.Signature.Params().At(0).Type()){
 return fail("actual direct checked forwarded argument type")}
 slots:=append([]IRSymbolID{},caller.Params...)
 if caller.Receiver!=0{slots=append(slots,caller.Receiver)}
 receiverSlot:=typedIRCheckedTupleSymbolFor(p,caller,receiverVar,slots)
 forwardedSlot:=typedIRCheckedTupleSymbolFor(p,caller,forwardedVar,slots)
 if receiverSlot==0||forwardedSlot==0||
 !typedIRCheckedTerminalStableOperandSource(info,caller.Body,receiverVar)||
 !typedIRCheckedTerminalStableOperandSource(info,caller.Body,forwardedVar){
 return fail("actual immutable checked operand source formals")}
 if !typedIRCheckedTerminalStableOperandIR(caller,receiverSlot)||
 !typedIRCheckedTerminalStableOperandIR(caller,forwardedSlot){
 return fail("actual immutable checked operand slot IR census")}

 census:=typedIRArchivedNilAppendGetCensus{source:source,p:p,f:caller,producers:producers,consumed:map[typedIRStaticCallablePosition]bool{},places:map[IRPlaceID]bool{}}
 receiver,forwarded:=method.op.Inputs[0],actual.op.Inputs[0]
 if !census.loadAt(receiver,call.Fun,sel.X,receiverSlot,method.point.Block)||
 producers[receiver].point.Instruction>=method.point.Instruction{
 return fail("actual original checked receiver SSA sample")}
 if !census.load(forwarded,call.Args[0],forwardedSlot,actual.point.Block)||
 producers[forwarded].point.Instruction<=method.point.Instruction||producers[forwarded].point.Instruction>=actual.point.Instruction{
 return fail("actual original checked forwarded argument SSA sample")}
 v:=actual.op.Inputs[1];zero,ok:=producers[v]
 if !ok||zero.point.Block!=actual.point.Block||zero.point.Instruction>=actual.point.Instruction||zero.op.Op!=IRZero||zero.op.Span!=source.SpanNode(call.Args[1])||
 len(zero.op.Results)!=1||zero.op.Results[0]!=v||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||zero.op.Callee!=0||zero.op.Symbol!=0||zero.op.Instance!=0||
 !types.Identical(typedIRMethodSiteValueType(p,caller,v),bytes){return fail("actual exact typed nil byte-slice SSA argument")}
 uses:=typedIRCheckedTupleUseCounts(caller)
 if uses[v]!=1||uses[actual.op.Callee]!=1||uses[receiver]!=1||uses[forwarded]!=1{return fail("actual receiver, forwarded argument, literal nil argument and bound method reference each consumed once")}
 for j,v:=range actual.op.Inputs{if !types.Identical(typedIRMethodSiteValueType(p,caller,v),ref.Signature.Params().At(j).Type()){return fail("actual typed ordered caller arguments")}}
 for j,v:=range actual.op.Results{if !types.Identical(typedIRMethodSiteValueType(p,caller,v),ref.Signature.Results().At(j).Type()){return fail("actual typed ordered caller results")}}
 return &typedIRCheckedTerminalByteSpreadNilCaller{Status:"checked_actual_selected_literal_nil_byte_spread_caller_only_no_capacity_authority",Caller:caller.Instance,Target:proof.Caller,Call:actual.point,Method:method.point,NilArgument:zero.point,DestinationValue:v,source:source,p:p,bindings:b,frame:caller,proof:proof,sourceCall:call},nil
}
