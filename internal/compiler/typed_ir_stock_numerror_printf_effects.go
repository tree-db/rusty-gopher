package compiler

// Exact ordinary ParseUint returned-tuple and direct Printf source receipts.
// Source-only nomination grants no runtime or startup ownership; the retained
// effect extension must rejoin the same actual native and formatter providers.
import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "strings"
)

type typedIRNumErrorTupleSite struct {
 block IRBlockID
 row int
 op IRInstr
}
type typedIRNumErrorTupleSourceReceipt struct {
 caller,callee *IRFunction
 source,calleeSource *Package
 stock *types.Package
 local,parse *types.Func
 slot IRSymbolID
 load,outer,inner typedIRNumErrorTupleSite
 write typedIRLocalErrorWriteObservation
 retBlock IRBlockID
 returned IRTerminator
 base,bitSize int64
}
func typedIRNumErrorTupleResult(f *IRFunction,v IRValueID)(typedIRNumErrorTupleSite,bool){
 var out typedIRNumErrorTupleSite
 if f==nil||v==0||int(v)>=len(f.Values){return out,false}
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   for _,id:=range op.Results{if id==v{
    if out.block!=0{return typedIRNumErrorTupleSite{},false}
    out=typedIRNumErrorTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}
   }}
  }
 }
 return out,out.block!=0
}
func typedIRNumErrorTupleType(p *IRProgram,f *IRFunction,v IRValueID,want types.Type)bool{
 got,err:=irInterfaceValueType(p,f,v)
 return err==nil&&got!=nil&&types.Identical(got,want)
}
func typedIRNumErrorTupleDirectCall(i IRInstr)bool{
 return i.Op==IRCall&&i.Symbol!=0&&i.Instance!=0&&i.Callee==0&&i.Closure==0&&
  i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.Places)==0&&len(i.FieldPath)==0&&!i.Ellipsis&&!i.Spread&&
  len(i.SelectCases)==0&&!i.SelectDefault
}
func typedIRNumErrorTupleSourceSelector(s *Package,call *ast.CallExpr,want *types.Func)bool{
 if s==nil||s.Info==nil||s.Type==nil||call==nil||want==nil||want.Pkg()==nil||call.Ellipsis.IsValid(){return false}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||s.Info.Selections[sel]!=nil||s.Info.Uses[sel.Sel]!=want{return false}
 id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return false}
 qualifier,_:=s.Info.Uses[id].(*types.PkgName)
 if qualifier==nil||qualifier.Pkg()!=s.Type||qualifier.Imported()!=want.Pkg()||!types.Identical(s.Info.TypeOf(call.Fun),want.Type()){return false}
 count:=0;for _,dep:=range s.Type.Imports(){if dep==want.Pkg(){count++}}
 return count==1&&want.Origin()==want&&want.Pkg().Scope().Lookup(want.Name())==want
}
func typedIRNumErrorTupleSampledIdent(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,s *Package,x ast.Expr,v IRValueID,obj *types.Var)bool{
 id,ok:=ast.Unparen(x).(*ast.Ident);if !ok||obj==nil||s.Info.Uses[id]!=obj{return false}
 got,yes:=typedIRNumErrorTupleResult(f,v)
 if !yes||got.op.Op!=IRLoad||len(got.op.Places)!=1||len(got.op.Results)!=1||got.op.Span!=p.SpanNode(x)||!typedIRNumErrorTupleType(p,f,v,obj.Type()){return false}
 pid:=got.op.Places[0]
 if pid==0||int(pid)>=len(f.Places){return false}
 place:=f.Places[pid]
 return place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&
  p.Symbols[place.Symbol].Object==obj&&b.locals[f.Instance][obj]==place.Symbol&&place.Span==p.SpanNode(x)
}
func typedIRNumErrorTupleSampledInt(p *IRProgram,f *IRFunction,s *Package,x ast.Expr,v IRValueID)(int64,bool){
 tv:=s.Info.Types[x]
 if tv.Value==nil||tv.Value.Kind()!=constant.Int||!typedIRNumErrorTupleType(p,f,v,types.Typ[types.Int]){return 0,false}
 n,ok:=constant.Int64Val(tv.Value);if !ok{return 0,false}
 for steps:=0;steps<2;steps++{
  got,ok:=typedIRNumErrorTupleResult(f,v)
  if !ok||got.op.Span!=p.SpanNode(x)||len(got.op.Results)!=1{return 0,false}
  if got.op.Op==IRConst&&got.op.Constant!=nil&&got.op.Constant.Kind()==constant.Int&&
   constant.Compare(got.op.Constant,token.EQL,tv.Value){return n,true}
  if got.op.Op!=IRConvert||len(got.op.Inputs)!=1{return 0,false}
  v=got.op.Inputs[0]
 }
 return 0,false
}

// Deliberately independent of all formatter pack roles. Given an actual
// checked lexical error load, seal the physical reaching Store and both
// checked call/return result ordinals, not the spelling of a wrapper.
// This observation must never make a closed-effects or provider grant.
func typedIRDirectNumErrorTupleSource(q *typedIRInterfacePlanner,caller *IRFunction,load IRInstr,value IRValueID)(*typedIRNumErrorTupleSourceReceipt,error){
 return typedIRDirectNumErrorTupleSourceInProfile(q,caller,load,value,false)
}
func typedIRDirectNumErrorUnitTupleSource(q *typedIRInterfacePlanner,caller *IRFunction,load IRInstr,value IRValueID)(*typedIRNumErrorTupleSourceReceipt,error){
 return typedIRDirectNumErrorTupleSourceInProfile(q,caller,load,value,true)
}
func typedIRDirectNumErrorTupleSourceInProfile(q *typedIRInterfacePlanner,caller *IRFunction,load IRInstr,value IRValueID,unit bool)(*typedIRNumErrorTupleSourceReceipt,error){
 fail:=func(s string)(*typedIRNumErrorTupleSourceReceipt,error){return nil,fmt.Errorf("returned NumError tuple %s",s)}
 if q==nil||q.program==nil||q.familyBindings==nil||caller==nil{return fail("actual planner/bindings")}
 p,b:=q.program,q.familyBindings
 if unit{
  if !typedIRNumErrorUnitRoot(q,caller){return fail("actual checked original unit caller")}
 }else if !typedIRLocalErrorOrdinaryProfile(p,b)||p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||b.Graph.constantEarlyReturnProgram!=p||!b.Graph.constantEarlyReturnOrdinaryGraph(){return fail("complete ordinary caller")}
 if b.Graph.expanded!=len(b.Graph.instances)||p.Function(caller.Symbol)!=caller||caller.Receiver!=0||caller.Closure!=0||caller.InitOwner{return fail("complete ordinary caller")}
 for j,f:=range b.Graph.instances{if f==nil||f.ID!=IRInstanceID(j+1)||f.constantEarlyReturn!=nil{return fail("actual unreduced instance graph")}}
 source:=p.SourcePackage(caller.Package)
 if source==nil||source.Info==nil||source.Type==nil||caller.Decl==nil||caller.Body!=caller.Decl.Body{return fail("actual caller source")}
 errType:=types.Universe.Lookup("error").Type()
 actualLoad,ok:=typedIRNumErrorTupleResult(caller,value)
 if !ok||!reflect.DeepEqual(actualLoad.op,load)||load.Op!=IRLoad||len(load.Places)!=1||
  len(load.Results)!=1||load.Results[0]!=value||!typedIRNumErrorTupleType(p,caller,value,errType){return fail("actual lexical error sample")}
 pid:=load.Places[0]
 if pid==0||int(pid)>=len(caller.Places){return fail("error place")}
 place:=caller.Places[pid]
 if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){return fail("error slot")}
 obj,_:=p.Symbols[place.Symbol].Object.(*types.Var)
 if obj==nil||b.locals[caller.Instance][obj]!=place.Symbol{return fail("actual error object")}
 var samples int
 ast.Inspect(caller.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&source.Info.Uses[id]==obj&&p.SpanNode(id)==load.Span&&place.Span==load.Span{samples++}
  return true
 })
 if samples!=1{return fail("exact checked lexical error use")}
 write,ok:=typedIRObserveLocalErrorWrite(p,b,caller,obj,value)
 if !ok||write.Block==0||int(write.Block)>=len(caller.Blocks)||write.Row<0||write.Row>=len(caller.Blocks[write.Block].Instrs){return fail("singleton actual reaching write")}
 store:=caller.Blocks[write.Block].Instrs[write.Row]
 if store.Op!=IRStore||write.Ordinal<0||write.Ordinal>=len(store.Inputs)||len(store.Places)!=len(store.Inputs)||
  store.Inputs[write.Ordinal]!=write.Value||store.Places[write.Ordinal]==0||int(store.Places[write.Ordinal])>=len(caller.Places)||
  caller.Places[store.Places[write.Ordinal]].Symbol!=place.Symbol{return fail("actual error store ordinal")}
 outer,ok:=typedIRNumErrorTupleResult(caller,write.Value)
 if !ok||!typedIRNumErrorTupleDirectCall(outer.op)||len(outer.op.Inputs)!=1||len(outer.op.Results)!=2||
  outer.op.Results[1]!=write.Value||outer.block!=write.Block||outer.row>=write.Row||
  !typedIRNumErrorTupleType(p,caller,outer.op.Results[0],types.Typ[types.Uint64])||!typedIRNumErrorTupleType(p,caller,outer.op.Results[1],errType)||
  int(outer.op.Symbol)>=len(p.Symbols)||p.Symbols[outer.op.Symbol].External||outer.op.Type==0||int(outer.op.Type)>=len(p.Types){return fail("actual local call ordinal 1")}
 local,_:=p.Symbols[outer.op.Symbol].Object.(*types.Func)
 if local==nil||local.Pkg()==nil||p.packageIDs[local.Pkg()]==0||(local.Pkg()==source.Type)!=unit||
  !irStdSignature(typedIRStockCallableSignature(local.Type()),false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.Uint64],errType})||
  !types.Identical(p.Types[outer.op.Type].Go,local.Type()){return fail("actual local receiverless tuple declaration")}
 var assigned *ast.AssignStmt
 var callerCall *ast.CallExpr
 matches:=0
 ast.Inspect(caller.Body,func(n ast.Node)bool{
  st,ok:=n.(*ast.AssignStmt);if !ok||st.Tok!=token.DEFINE||len(st.Lhs)!=2||len(st.Rhs)!=1||p.SpanNode(st)!=store.Span{return true}
  id,ok:=st.Lhs[1].(*ast.Ident);if !ok||source.Info.Defs[id]!=obj||p.SpanNode(id)!=caller.Places[store.Places[write.Ordinal]].Span{return true}
  call,ok:=ast.Unparen(st.Rhs[0]).(*ast.CallExpr);if !ok||len(call.Args)!=1||p.SpanNode(call)!=outer.op.Span{return true}
  if unit{
   id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
   if !ok||call.Ellipsis.IsValid()||source.Info.Uses[id]!=local||!typedIRPrivatePointerLocalLexical(source,id,local)||local.Pkg()!=source.Type||local.Origin()!=local||source.Type.Scope().Lookup(local.Name())!=local||!types.Identical(source.Info.TypeOf(call.Fun),local.Type()){return true}
  }else if !typedIRNumErrorTupleSourceSelector(source,call,local){return true}
  ref,ok:=b.Graph.Resolve(caller.Instance,call.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=local||ref.Instance!=outer.op.Instance||
   ref.Signature==nil||!types.Identical(ref.Signature,local.Type()){return true}
  matches++;assigned=st;callerCall=call
  return true
 })
 if matches!=1||assigned==nil||callerCall==nil{return fail("exact source assignment local result ordinal")}
 if unit{
  if !typedIRNumErrorUnitSample(q,caller,source,callerCall.Args[0],outer.op.Inputs[0],types.Typ[types.String]){return fail("actual sampled unit caller string")}
 }else{
  callerArg,ok:=ast.Unparen(callerCall.Args[0]).(*ast.Ident)
  if !ok{return fail("actual sampled caller string source")}
  argObj,_:=source.Info.Uses[callerArg].(*types.Var)
  if !typedIRNumErrorTupleSampledIdent(p,b,caller,source,callerArg,outer.op.Inputs[0],argObj){return fail("actual sampled caller string")}
 }
 callee:=p.Function(outer.op.Symbol)
 if callee==nil||callee.Instance!=outer.op.Instance||b.functions[callee.Instance]!=callee.Symbol||
  callee.Receiver!=0||callee.Closure!=0||len(callee.Captures)!=0||len(callee.CapturedCells)!=0||
  callee.InitOwner||callee.Decl==nil||callee.Body!=callee.Decl.Body||len(callee.Body.List)!=1||len(callee.Params)!=1{return fail("actual local forwarding body")}
 calleeSource:=p.SourcePackage(callee.Package)
 if calleeSource==nil||calleeSource.Type!=local.Pkg()||calleeSource.Info==nil||calleeSource.Info.Defs[callee.Decl.Name]!=local{return fail("actual checked callee owner")}
 ret,ok:=callee.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("single source returned tuple")}
 innerCall,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||len(innerCall.Args)!=3{return fail("single source returned stock call")}
 var inner typedIRNumErrorTupleSite
 var returned IRTerminator
 var retBlock IRBlockID
 for _,block:=range callee.Blocks[1:]{
  if block.Term.Kind==IRReturn{
   if retBlock!=0||block.Term.UseResultSlots||len(block.Term.Inputs)!=2||len(block.Term.Targets)!=0||block.Term.Span!=p.SpanNode(ret){return fail("actual direct return tuple")}
   retBlock=block.ID;returned=block.Term
  }
  for j,op:=range block.Instrs{if op.Op==IRCall{
   if inner.block!=0||!typedIRNumErrorTupleDirectCall(op)||op.Span!=p.SpanNode(innerCall)||len(op.Inputs)!=3||len(op.Results)!=2{return fail("sole actual direct stock call")}
   inner=typedIRNumErrorTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}
  }}
 }
 if retBlock==0||inner.block!=retBlock||!reflect.DeepEqual(returned.Inputs,inner.op.Results){return fail("same two actual returned result ordinals")}
 if !typedIRNumErrorTupleType(p,callee,inner.op.Results[0],types.Typ[types.Uint64])||!typedIRNumErrorTupleType(p,callee,inner.op.Results[1],errType){return fail("actual inner result types")}
 actualSource,parse,err:=q.checkedNativeReturnProducer(callee,inner.op,1)
 if err!=nil||actualSource!=calleeSource.Type||parse==nil||parse.Pkg()==nil||parse.Pkg().Path()!="strconv"||parse.Name()!="ParseUint"||
  !irStdSignature(typedIRStockCallableSignature(parse.Type()),false,[]types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},[]types.Type{types.Typ[types.Uint64],errType})||
  !typedIRNumErrorTupleSourceSelector(calleeSource,innerCall,parse){return fail("actual canonical stock ParseUint ordinal 1")}
 reference,ok:=b.Graph.Resolve(callee.Instance,innerCall.Fun)
 if !ok||reference.Kind!=typedIRDirectFunction||reference.Origin!=parse||reference.Instance!=inner.op.Instance||
  reference.Signature==nil||!types.Identical(reference.Signature,parse.Type()){return fail("actual checked stock call instance")}
 a,ok:=ast.Unparen(innerCall.Args[0]).(*ast.Ident)
 if !ok||callee.Params[0]==0||int(callee.Params[0])>=len(p.Symbols){return fail("actual inner forwarding formal")}
 formal,_:=p.Symbols[callee.Params[0]].Object.(*types.Var)
 if !typedIRNumErrorTupleSampledIdent(p,b,callee,calleeSource,a,inner.op.Inputs[0],formal){return fail("actual inner sampled string formal")}
 base,ok1:=typedIRNumErrorTupleSampledInt(p,callee,calleeSource,innerCall.Args[1],inner.op.Inputs[1])
 bits,ok2:=typedIRNumErrorTupleSampledInt(p,callee,calleeSource,innerCall.Args[2],inner.op.Inputs[2])
 if !ok1||!ok2||base<2||base>36||bits!=64{return fail("actual sampled admitted radix and bit size")}
 returned.Inputs=append([]IRValueID(nil),returned.Inputs...)
 returned.Targets=append([]IRBlockID(nil),returned.Targets...)
 return &typedIRNumErrorTupleSourceReceipt{caller:caller,callee:callee,source:source,calleeSource:calleeSource,stock:parse.Pkg(),local:local,parse:parse,
  slot:place.Symbol,load:actualLoad,outer:outer,inner:inner,write:write,retBlock:retBlock,returned:returned,base:base,bitSize:bits},nil
}

type typedIRNumErrorPrintfReceipt struct {
 q *typedIRInterfacePlanner
 f *IRFunction
 source *Package
 canonical *types.Func
 call,format,pack,box,sample typedIRNumErrorTupleSite
 samplePlace IRPlace
 sampleObject *types.Var
 sourceCall *ast.CallExpr
 verb byte
 pieces []typedIRFmtPiece
 tuple *typedIRNumErrorTupleSourceReceipt
}

// A producer receipt is not complete until every physical operand use
// has been counted, including select and saved-place operands.
func typedIRNumErrorPrintfUses(f *IRFunction,v IRValueID)int{
 if f==nil||v==0{return -1}
 count:=0
 add:=func(id IRValueID){if id==v{count++}}
 for _,p:=range f.Places{add(p.Base);add(p.Index)}
 for _,b:=range f.Blocks{
  for _,id:=range b.Term.Inputs{add(id)}
  for _,i:=range b.Instrs{
   for _,id:=range i.Inputs{add(id)}
   add(i.Callee)
   for _,sel:=range i.SelectCases{add(sel.Channel);add(sel.Send)}
  }
 }
 return count
}
func typedIRNumErrorPrintfPlain(i IRInstr)bool{
 return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&
  i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&
  !i.Spread&&!i.Ellipsis&&i.Token==0&&i.BoundMask==0&&
  len(i.SelectCases)==0&&!i.SelectDefault
}
func typedIRNumErrorPrintfSite(f *IRFunction,i IRInstr)(typedIRNumErrorTupleSite,bool){
 var r typedIRNumErrorTupleSite
 for _,b:=range f.Blocks[1:]{for j,x:=range b.Instrs{
  if x.Op!=IRCall||x.Span!=i.Span{continue}
  if r.block!=0||!reflect.DeepEqual(x,i){return typedIRNumErrorTupleSite{},false}
  r=typedIRNumErrorTupleSite{b.ID,j,typedIRInterfaceInventoryCloneInstruction(x)}
 }}
 return r,r.block!=0
}

// The initial three cases are one unmodified predeclared string (%s),
// uint64 (%d), or the exact local sampled forwarding-tuple error (%v).
// All arguments are evaluated before the real private sequential []any
// pack. No arbitrary interface, named method callback, or formatting
// operation that retains the pack is selected here.
func typedIRNumErrorPrintfSource(q *typedIRInterfacePlanner,f *IRFunction,call IRInstr)(*typedIRNumErrorPrintfReceipt,error){
 fail:=func(s string)(*typedIRNumErrorPrintfReceipt,error){return nil,fmt.Errorf("NumError Printf source %s",s)}
 if q==nil||q.program==nil||q.familyBindings==nil||f==nil{return fail("actual checked planner and binding")}
 p,b:=q.program,q.familyBindings
 if !typedIRLocalErrorOrdinaryProfile(p,b)||p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||b.Graph.constantEarlyReturnProgram!=p||
  !b.Graph.constantEarlyReturnOrdinaryGraph()||b.Graph.expanded!=len(b.Graph.instances)||
  f.Symbol!=p.Entry||p.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol||
  f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||f.InitOwner||
  f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return fail("ordinary checked entry")}
 for j,instance:=range b.Graph.instances{
  if instance==nil||instance.ID!=IRInstanceID(j+1)||instance.constantEarlyReturn!=nil{return fail("full unreduced graph")}
 }
 if !typedIRNumErrorTupleDirectCall(call)||len(call.Inputs)!=2||len(call.Results)!=0||
  call.Token!=0||call.BoundMask!=0||call.Index!=0||call.Constant!=nil||len(call.CompositeKeys)!=0||
  int(call.Symbol)>=len(p.Symbols)||!p.Symbols[call.Symbol].External||
  checkTypedIRStockExternalInstance(p,b,call)!=nil{return fail("actual direct discarded-result stock call")}
 actual,ok:=typedIRNumErrorPrintfSite(f,call);if !ok{return fail("unique actual physical call")}
 canonical,err:=q.actualStockPackage("fmt")
 fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
 anyType:=types.Universe.Lookup("any").Type()
 errType:=types.Universe.Lookup("error").Type()
 packType:=types.NewSlice(anyType)
 if err!=nil||canonical==nil||!canonical.Complete()||fn==nil||fn.Pkg()!=canonical||
  fn.Origin()!=fn||canonical.Scope().Lookup("Printf")!=fn||
  !irStdSignature(typedIRStockCallableSignature(fn.Type()),true,
    []types.Type{types.Typ[types.String],packType},[]types.Type{types.Typ[types.Int],errType})||
  call.Type==0||int(call.Type)>=len(p.Types)||!types.Identical(p.Types[call.Type].Go,fn.Type()){
  return fail("canonical selected fmt.Printf ABI")
 }
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil{return fail("actual checked source")}
 var sourceCall *ast.CallExpr
 matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  st,ok:=n.(*ast.ExprStmt);if !ok{return true}
  c,ok:=ast.Unparen(st.X).(*ast.CallExpr)
  if !ok||p.SpanNode(c)!=call.Span||len(c.Args)!=2||!typedIRNumErrorTupleSourceSelector(source,c,fn){return true}
  ref,ok:=b.Graph.Resolve(f.Instance,c.Fun)
  if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=call.Instance||ref.Origin!=fn||
   ref.Signature==nil||!types.Identical(ref.Signature,fn.Type()){return true}
  sourceCall=c;matches++
  return true
 })
 if matches!=1||sourceCall==nil{return fail("sole direct checked expression statement")}
 literal,ok:=ast.Unparen(sourceCall.Args[0]).(*ast.BasicLit)
 if !ok||literal.Kind!=token.STRING||source.Info.Types[literal].Value==nil||
  source.Info.Types[literal].Value.Kind()!=constant.String{return fail("checked literal format source")}
 formatText:=constant.StringVal(source.Info.Types[literal].Value)
 // No escaped, reindexed, flagged, multi-directive or width/precision
 // grammar is inferred from a successful parse.
 if strings.Count(formatText,"%")!=1{return fail("one plain format directive")}
 pieces,e:=parseTypedIRFmtMode(formatText,1,false)
 if e!=nil{return fail("actual supported literal format")}
 count:=0;var verb byte
 for _,piece:=range pieces{if piece.index>=0{
  if piece.index!=0||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return fail("ordinary one argument format")}
  count++;verb=piece.spec.verb
 }}
 if count!=1||!strings.ContainsRune("sdv",rune(verb))||
  !strings.Contains(formatText,"%"+string(verb)){return fail("plain scalar/error directive")}
 format,yes:=typedIRNumErrorTupleResult(f,call.Inputs[0])
 if !yes||format.op.Op!=IRConst||!typedIRNumErrorPrintfPlain(format.op)||
  len(format.op.Inputs)!=0||len(format.op.Places)!=0||format.op.Index!=0||len(format.op.CompositeKeys)!=0||
  len(format.op.Results)!=1||format.op.Span!=p.SpanNode(literal)||
  format.op.Constant==nil||format.op.Constant.Kind()!=constant.String||constant.StringVal(format.op.Constant)!=formatText||
  !typedIRNumErrorTupleType(p,f,call.Inputs[0],types.Typ[types.String])||typedIRNumErrorPrintfUses(f,call.Inputs[0])!=1{return fail("actual sole literal sample")}
 pack,yes:=typedIRNumErrorTupleResult(f,call.Inputs[1])
 if !yes||pack.op.Op!=IRComposite||!typedIRNumErrorPrintfPlain(pack.op)||pack.op.Constant!=nil||
  len(pack.op.Places)!=0||pack.op.Index!=1||len(pack.op.Results)!=1||
  len(pack.op.Inputs)!=1||len(pack.op.CompositeKeys)!=1||len(pack.op.CompositeKeys[0])!=1||pack.op.CompositeKeys[0][0]!=0||
  pack.op.Span!=call.Span||!typedIRNumErrorTupleType(p,f,call.Inputs[1],packType)||
  typedIRNumErrorPrintfUses(f,call.Inputs[1])!=1{return fail("fresh private sequential format pack")}
 boxID:=pack.op.Inputs[0]
 box,yes:=typedIRNumErrorTupleResult(f,boxID)
 if !yes||box.op.Op!=IRBox||!typedIRNumErrorPrintfPlain(box.op)||box.op.Constant!=nil||
  len(box.op.Places)!=0||box.op.Index!=0||len(box.op.CompositeKeys)!=0||len(box.op.Results)!=1||
  len(box.op.Inputs)!=1||box.op.Span!=call.Span||!typedIRNumErrorTupleType(p,f,boxID,anyType)||
  typedIRNumErrorPrintfUses(f,boxID)!=1{return fail("actual sole sampled operand box")}
 ident,yes:=ast.Unparen(sourceCall.Args[1]).(*ast.Ident)
 if !yes{return fail("checked sampled lexical object")}
 obj,_:=source.Info.Uses[ident].(*types.Var)
 var want types.Type
 switch verb{case 's':want=types.Typ[types.String];case 'd':want=types.Typ[types.Uint64];case 'v':want=errType}
 sampleID:=box.op.Inputs[0]
 sample,yes:=typedIRNumErrorTupleResult(f,sampleID)
 if !yes||obj==nil||!types.Identical(obj.Type(),want)||!types.Identical(source.Info.TypeOf(ident),want)||
  sample.op.Op!=IRLoad||!typedIRNumErrorPrintfPlain(sample.op)||sample.op.Constant!=nil||
  len(sample.op.Inputs)!=0||len(sample.op.Places)!=1||len(sample.op.Results)!=1||
  sample.op.Index!=0||len(sample.op.CompositeKeys)!=0||sample.op.Span!=p.SpanNode(ident)||
  !typedIRNumErrorTupleType(p,f,sampleID,want)||typedIRNumErrorPrintfUses(f,sampleID)!=1{return fail("actual sampled scalar/error load")}
 pid:=sample.op.Places[0]
 if pid==0||int(pid)>=len(f.Places){return fail("actual sampled symbol place")}
 place:=f.Places[pid]
 if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Span!=sample.op.Span||
  place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,want){return fail("checked symbol place type")}
 row:=p.Symbols[place.Symbol]
 if row.Object!=obj||row.ID!=place.Symbol||row.External||row.Package!=f.Package||row.Kind!=IRSymbolVar{return fail("exact checked source variable")}
 if row.Global{
  if verb=='v'||obj.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(obj.Name())!=obj{return fail("ordinary scalar package variable")}
 }else if b.locals[f.Instance][obj]!=place.Symbol{return fail("actual local sampled symbol")}
 // One literal, one load, one box, one pack, one direct discarded
 // result call. No hidden effect may pass between those sampled rows.
 if format.block!=actual.block||sample.block!=actual.block||box.block!=actual.block||pack.block!=actual.block||
  format.row+1!=sample.row||sample.row+1!=box.row||box.row+1!=pack.row||pack.row+1!=actual.row{return fail("exact argument chronology")}
 r:=&typedIRNumErrorPrintfReceipt{q:q,f:f,source:source,canonical:fn,sourceCall:sourceCall,
  call:actual,format:format,pack:pack,box:box,sample:sample,samplePlace:place,sampleObject:obj,
  verb:verb,pieces:append([]typedIRFmtPiece(nil),pieces...)}
 if verb=='v'{
  r.tuple,e=typedIRDirectNumErrorTupleSource(q,f,sample.op,sampleID)
  if e!=nil||r.tuple==nil{return fail("exact returned local NumError tuple source")}
 }
 return r,nil
}

func(r *typedIRNumErrorPrintfReceipt) revalidateSource()error{
 if r==nil{return fmt.Errorf("missing NumError Printf receipt")}
 now,err:=typedIRNumErrorPrintfSource(r.q,r.f,r.call.op)
 if err!=nil{return err}
 if !reflect.DeepEqual(now,r){return fmt.Errorf("different exact NumError Printf source/physical receipt")}
 return nil
}

// Final check requires independent actual existing formatter and native
// producer receipts. The protected stock registry calls native-return
// revalidation just BEFORE attaching q.stock; this method accepts only
// its exact prepared owner/bindings and, if attached, the same pointer.
// It never calls provider.revalidate (which itself revisits closed
// effects), nor d.value, a family factory, or any fmt plan constructor.
func(r *typedIRNumErrorPrintfReceipt) revalidatePrepared(s *preparedTypedIRStock)error{
 if e:=r.revalidateSource();e!=nil{return e}
 q:=r.q;p:=q.program
 if s==nil||s.program!=p||s.owner!=q||s.bindings!=q.familyBindings||
  s.profile==nil||s.profile!=p.StockProfile||q.inventoryPending||q.nativeReturnBuilding||
  q.stock!=nil&&q.stock!=s{return fmt.Errorf("different actual prepared Printf stock transaction")}
 c:=r.call.op
 key:=typedIRFmtSite{fn:r.f,format:c.Inputs[0],pack:c.Inputs[1],symbol:c.Symbol}
 pieces,ok:=q.fmtPieces[key]
 if !ok||!reflect.DeepEqual(pieces,r.pieces)||!q.standardUses[r.source.Type][r.canonical.Pkg()]{
  return fmt.Errorf("missing independently prepared exact Printf domain and direct owner")
 }
 if r.verb!='v'{return nil}
 t:=r.tuple
 if t==nil||q.nativeReturned==nil||q.nativeReturned.q!=q||q.nativeReturned.bindings!=s.bindings||
  q.nativeNumError==nil||q.directFamilies==nil||q.directFamilies.q!=q{return fmt.Errorf("missing actual prepared native returned NumError")}
 proof,o:=q.nativeReturned,q.nativeNumError
 site:=typedIRNativeReturnSite{function:t.callee,result:t.inner.op.Results[1]}
 receipt:=proof.sites[site]
 if receipt==nil||receipt.site!=site||receipt.ordinal!=1||receipt.source!=t.calleeSource.Type||
  !reflect.DeepEqual(receipt.actual,t.inner.op)||receipt.contract==nil||
  proof.byDeclaration[typedIRNativeReturnDeclaration{fn:t.parse,ordinal:1}]!=receipt.contract{
  return fmt.Errorf("different final native tuple producer receipt")
 }
 count:=0;for _,x:=range proof.receipts{if x==receipt{count++}}
 if count!=1{return fmt.Errorf("missing unique actual native tuple result receipt")}
 native,ok:=receipt.contract.provider.(*typedIRNumErrorReturnFamily)
 if !ok||native==nil||native.owner==nil||native.origin!=t.parse||
  native.owner.q!=q||native.owner.profile!=s.profile||native.owner.stock!=o.stock||
  native.owner.pointerID!=o.pointerID||native.owner.errorKey!=o.errorKey||native.owner.errorMethod!=o.errorMethod||
  !types.Identical(native.owner.ptr,o.ptr)||!native.owner.source.same(o.source)||
  o.q!=q||o.stockTxn!=s||o.stock!=t.stock||o.parse!=t.parse||
  o.box==nil||o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr)||
  o.box.Nil||o.box.ReuseDynamic||!types.Identical(o.box.Source,o.ptr)||
  !types.Identical(o.box.Target,types.Universe.Lookup("error").Type())||
  len(o.box.Required)!=1||o.box.Required[0]!=o.errorKey||!q.boxed[o.pointerID]||!q.demanded[o.errorKey]||
  !o.owns(p,t.calleeSource.Type,t.stock){return fmt.Errorf("different independently prepared actual NumError owner")}
 dynamicCount:=0
 for _,d:=range q.dynamic{if d!=nil&&d.ID==o.pointerID{
  if d!=o.box.Dynamic{return fmt.Errorf("different final NumError dynamic pointer")}
  dynamicCount++
 }}
 if dynamicCount!=1{return fmt.Errorf("missing unique final NumError dynamic pointer")}
 frame:=q.directFamilies.functions[r.f]
 if frame==nil||frame.f!=r.f{return fmt.Errorf("missing actual final caller family")}
 want:=typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyNil}:true,
  typedIRDirectAtom{kind:directFamilyNativeReturned,typ:o.pointerID,native:receipt.contract}:true}
 if !reflect.DeepEqual(frame.values[r.sample.op.Results[0]],want){
  return fmt.Errorf("different final sampled actual native-or-nil family")
 }
 return nil
}

// One physical parser producer and its exact selected source owner. A
// parser's ordinal is part of this receipt, not inferred from the static
// error type or a later interface proof.
type typedIRNumErrorPrintfProducerSite struct {
 f *IRFunction
 source *types.Package
 site typedIRNumErrorTupleSite
}
type typedIRNumErrorPrintfEffects struct {
 q *typedIRInterfacePlanner
 program *IRProgram
 bindings *typedIRInstanceBindings
 origin *types.Func
 producers []typedIRNumErrorPrintfProducerSite
 printf []*typedIRNumErrorPrintfReceipt
}

func typedIRNumErrorPrintfEffectsScope(q *typedIRInterfacePlanner,origin *types.Func)error{
 const bad="NumError Printf effects require one actual ordinary ParseUint owner"
 if q==nil||q.program==nil||q.familyBindings==nil||origin==nil{return fmt.Errorf(bad)}
 p,b:=q.program,q.familyBindings
 if !typedIRLocalErrorOrdinaryProfile(p,b)||p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||
  b.Graph.constantEarlyReturnProgram!=p||!b.Graph.constantEarlyReturnOrdinaryGraph()||
  b.Graph.expanded!=len(b.Graph.instances){return fmt.Errorf(bad)}
 for j,f:=range b.Graph.instances{if f==nil||f.ID!=IRInstanceID(j+1)||f.constantEarlyReturn!=nil{return fmt.Errorf(bad)}}
 actual,e:=q.actualStockPackage("strconv")
 if e!=nil||actual==nil||!actual.Complete()||origin.Pkg()!=actual||origin.Origin()!=origin||
  actual.Scope().Lookup("ParseUint")!=origin||
  !irStdSignature(typedIRStockCallableSignature(origin.Type()),false,
   []types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},
   []types.Type{types.Typ[types.Uint64],types.Universe.Lookup("error").Type()}){return fmt.Errorf(bad)}
 return nil
}

// Census every selected actual physical canonical factory candidate, even
// when its returned value is discarded or no direct-family contract is
// ever requested. In this extension every parser site is itself the
// inner returned tuple of an independently proved local error sink.
// No call to the family factory, dynamic lattice or formatter domain.
func typedIRNumErrorPrintfProducerSites(q *typedIRInterfacePlanner,origin *types.Func)([]typedIRNumErrorPrintfProducerSite,error){
 if e:=typedIRNumErrorPrintfEffectsScope(q,origin);e!=nil{return nil,e}
 p:=q.program
 var sites []typedIRNumErrorPrintfProducerSite
 seen:=map[typedIRNativeReturnSite]bool{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return nil,fmt.Errorf("invalid actual NumError Printf producer function")}
  for _,block:=range f.Blocks{for j,op:=range block.Instrs{
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
   fn,_:=p.Symbols[op.Symbol].Object.(*types.Func)
   if !typedIRNumErrorReturnFamilyCandidate(fn,1){continue}
   if fn!=origin||!p.Symbols[op.Symbol].External||block.ID==0||
    !typedIRNumErrorTupleDirectCall(op)||len(op.Results)!=2||op.Results[1]==0{
    return nil,irUnsupported(op.Span,"NumError Printf effects require one actual direct ParseUint producer declaration")
   }
   src,actual,e:=q.checkedNativeReturnProducer(f,op,1)
   if e!=nil||src==nil||actual!=origin{return nil,irUnsupported(op.Span,"different actual NumError Printf ParseUint producer")}
   key:=typedIRNativeReturnSite{function:f,result:op.Results[1]}
   if seen[key]{return nil,irUnsupported(op.Span,"duplicate actual NumError Printf parser result")}
   seen[key]=true
   sites=append(sites,typedIRNumErrorPrintfProducerSite{f,src,typedIRNumErrorTupleSite{block.ID,j,typedIRInterfaceInventoryCloneInstruction(op)}})
  }}
 }
 if len(sites)==0{return nil,fmt.Errorf("missing actual NumError Printf parser producer")}
 return sites,nil
}

func(r *typedIRNumErrorPrintfEffects) matchTupleOwners()error{
 if r==nil||len(r.producers)==0||len(r.printf)==0{return fmt.Errorf("missing actual NumError Printf effects")}
 // Source tuple sinks can observe several dynamic local forwarding calls
 // to the same one physical parser site. Keep all sinks; all producer sites
 // must be witnessed, not just one selected representative.
 seen:=map[typedIRNativeReturnSite]bool{}
 count:=0
 for _,receipt:=range r.printf{
  if receipt==nil||receipt.q!=r.q{return fmt.Errorf("different NumError Printf source receipt")}
  if receipt.verb!='v'{if receipt.tuple!=nil{return fmt.Errorf("scalar Printf is not a native error receipt")};continue}
  t:=receipt.tuple
  if t==nil||t.parse!=r.origin||t.callee==nil||t.calleeSource==nil||
   len(t.inner.op.Results)!=2{return fmt.Errorf("missing actual returned NumError Printf tuple")}
  matched:=0
  for _,p:=range r.producers{
   if p.f==t.callee&&p.source==t.calleeSource.Type&&reflect.DeepEqual(p.site,t.inner){matched++}
  }
  if matched!=1{return fmt.Errorf("different actual NumError Printf tuple producer")}
  seen[typedIRNativeReturnSite{function:t.callee,result:t.inner.op.Results[1]}]=true
  count++
 }
 if count==0||len(seen)!=len(r.producers){return fmt.Errorf("NumError Printf effects require each producer and at least one actual returned error format")}
 return nil
}

// This extension is tried only after the old unchanged strict scanner
// refused the actual canonical ParseUint factory. All other callers use
// that old scanner. The provisional result does not record fmt pieces,
// native family, standard use, stock owner or any startup action.
func prepareTypedIRNumErrorPrintfEffects(q *typedIRInterfacePlanner,origin *types.Func)(*typedIRNumErrorPrintfEffects,error){
 if e:=typedIRNumErrorPrintfEffectsScope(q,origin);e!=nil{return nil,e}
 if !q.inventoryPending||!q.nativeReturnBuilding||q.stock!=nil{return nil,fmt.Errorf("missing actual provisional NumError Printf phase")}
 producers,e:=typedIRNumErrorPrintfProducerSites(q,origin)
 if e!=nil{return nil,e}
 r:=&typedIRNumErrorPrintfEffects{q:q,program:q.program,bindings:q.familyBindings,origin:origin,producers:producers}
 if e=typedIRNativeReturnedClosedEffectsWithNumErrorPrintf(q,func(f *IRFunction,op IRInstr)error{
  receipt,e:=typedIRNumErrorPrintfSource(q,f,op)
  if e!=nil{return e}
  if receipt==nil{return fmt.Errorf("missing actual NumError Printf source receipt")}
  r.printf=append(r.printf,receipt)
  return nil
 });e!=nil{return nil,e}
 if e=r.matchTupleOwners();e!=nil{return nil,e}
 return r,nil
}

// Revisit the complete old effects scanner with only the exact ordered
// retained Printf receipts. Source validation does not acquire another
// receipt, invoke a native family factory, call d.value, delegate to
// provider.revalidate or attach q.stock. The existing stock transaction
// is checked even before its final pointer is installed on q.
func(r *typedIRNumErrorPrintfEffects) revalidate(s *preparedTypedIRStock,owner *typedIRNumErrorReturnFamily)error{
 const bad="different final NumError Printf effects transaction"
 if r==nil||r.q==nil||s==nil||owner==nil||owner.owner==nil||owner.printf!=r||
  s.owner!=r.q||s.program!=r.program||s.bindings!=r.bindings||r.q.program!=r.program||
  r.q.familyBindings!=r.bindings||r.q.inventoryPending||r.q.nativeReturnBuilding||
  s.profile==nil||s.profile!=r.program.StockProfile||r.q.stock!=nil&&r.q.stock!=s||
  owner.origin!=r.origin||owner.owner.q!=r.q||owner.owner.parse!=r.origin{return fmt.Errorf(bad)}
 if e:=typedIRNumErrorPrintfEffectsScope(r.q,r.origin);e!=nil{return e}
 actual,e:=typedIRNumErrorPrintfProducerSites(r.q,r.origin)
 if e!=nil{return e}
 if !reflect.DeepEqual(actual,r.producers){return fmt.Errorf("different final ordered NumError Printf parser roster")}
 if e=r.matchTupleOwners();e!=nil{return e}
 proof:=r.q.nativeReturned
 if proof==nil||proof.q!=r.q||proof.bindings!=r.bindings||len(proof.contracts)!=1||
  len(proof.byDeclaration)!=1||len(proof.sites)!=len(r.producers)||len(proof.receipts)!=len(r.producers){
  return fmt.Errorf("different final sole NumError Printf native contract roster")
 }
 contract:=proof.contracts[0]
 if contract==nil||contract.provider!=owner||
  proof.byDeclaration[typedIRNativeReturnDeclaration{fn:r.origin,ordinal:1}]!=contract{return fmt.Errorf(bad)}
 for _,p:=range r.producers{
  key:=typedIRNativeReturnSite{function:p.f,result:p.site.op.Results[1]}
  receipt:=proof.sites[key]
  if receipt==nil||receipt.site!=key||receipt.ordinal!=1||receipt.source!=p.source||
   receipt.contract!=contract||!reflect.DeepEqual(receipt.actual,p.site.op){
   return fmt.Errorf("different final retained NumError Printf producer receipt")
  }
  count:=0;for _,x:=range proof.receipts{if x==receipt{count++}}
  if count!=1{return fmt.Errorf("missing unique final NumError Printf producer receipt")}
 }
 next:=0
 if e=typedIRNativeReturnedClosedEffectsWithNumErrorPrintf(r.q,func(f *IRFunction,op IRInstr)error{
  if next>=len(r.printf){return fmt.Errorf("unexpected final NumError Printf site")}
  receipt:=r.printf[next];next++
  if receipt==nil||receipt.f!=f||!reflect.DeepEqual(receipt.call.op,op){
   return fmt.Errorf("different final ordered NumError Printf source receipt")
  }
  return receipt.revalidatePrepared(s)
 });e!=nil{return e}
 if next!=len(r.printf){return fmt.Errorf("missing final retained NumError Printf source site")}
 return nil
}
