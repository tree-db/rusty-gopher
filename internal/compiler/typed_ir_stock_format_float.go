package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// The exact source/physical marker selects only the existing Go shortest
// decimal kernel with a fixed checked layout. No append/slice state.
type typedIRFormatFloatMode struct{
 verb byte
 bits int
}
type typedIRFormatFloatPoint struct{block IRBlockID;row int}
type typedIRFormatFloatFrame struct{
 defs map[IRValueID]typedIRFormatFloatPoint
 calls map[IRSpan]typedIRFormatFloatPoint
 sourcePhase *typedIRDirectSprintPhase
 sourceFinal bool
}

// Index only actual selected frames, once. Store positions, not stale
// producer copies, and rejoin current rows at every admission/emission.
func(o *typedIRNumErrorOwner) formatFloatFrame(f *IRFunction)*typedIRFormatFloatFrame{
 if o==nil||o.q==nil||o.q.program==nil||f==nil||o.q.program.Function(f.Symbol)!=f{return nil}
 if o.formatFloatFrames==nil{o.formatFloatFrames=map[*IRFunction]*typedIRFormatFloatFrame{}}
 if cached,ok:=o.formatFloatFrames[f];ok{return cached}
 out:=&typedIRFormatFloatFrame{defs:map[IRValueID]typedIRFormatFloatPoint{},calls:map[IRSpan]typedIRFormatFloatPoint{}}
 for j,b:=range f.Blocks{
  if j==0{continue}
  if b.ID!=IRBlockID(j){return nil}
  for k,i:=range b.Instrs{
   at:=typedIRFormatFloatPoint{b.ID,k}
   for _,v:=range i.Results{
    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
    if _,ok:=out.defs[v];ok{return nil};out.defs[v]=at
   }
   if o.symbol(i.Symbol)==o.formatFloat{
    if _,ok:=out.calls[i.Span];ok{return nil}
    out.calls[i.Span]=at
   }
  }
 }
 o.formatFloatFrames[f]=out
 return out
}
func typedIRFormatFloatCurrent(f *IRFunction,at typedIRFormatFloatPoint)(IRInstr,bool){
 if f==nil||at.block==0||int(at.block)>=len(f.Blocks)||f.Blocks[at.block].ID!=at.block||
  at.row<0||at.row>=len(f.Blocks[at.block].Instrs){return IRInstr{},false}
 return f.Blocks[at.block].Instrs[at.row],true
}
func (x *typedIRFormatFloatFrame) producer(f *IRFunction,v IRValueID,before typedIRFormatFloatPoint)(IRInstr,typedIRFormatFloatPoint,bool){
 if x==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return IRInstr{},typedIRFormatFloatPoint{},false}
 at,ok:=x.defs[v]
 if !ok||at.block!=before.block||at.row>=before.row{return IRInstr{},typedIRFormatFloatPoint{},false}
 op,ok:=typedIRFormatFloatCurrent(f,at)
 return op,at,ok&&len(op.Results)==1&&op.Results[0]==v
}

// Rejoin a checked original scalar argument producer (or one exact
// enclosing-call contextual conversion of an untyped constant). The
// mode/precision/width require the same actual checker and IR integer
// constant, not an independently guessed immediate.
func(o *typedIRNumErrorOwner) formatFloatArgument(f *IRFunction,x *typedIRFormatFloatFrame,call IRInstr,at typedIRFormatFloatPoint,expr ast.Expr,v IRValueID,want types.Type,control bool)(int64,typedIRFormatFloatPoint,bool){
 p:=o.q.program
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil||expr==nil{return 0,typedIRFormatFloatPoint{},false}
 expr=ast.Unparen(expr)
 tv,ok:=src.Info.Types[expr]
 if !ok||tv.Type==nil{return 0,typedIRFormatFloatPoint{},false}
 op,point,ok:=x.producer(f,v,at)
 if !ok||!o.value(f,v,want){return 0,typedIRFormatFloatPoint{},false}
 root:=op
 if op.Span!=p.SpanNode(expr){
  // The normal lowerer emits an enclosing-call implicit assignment
  // conversion for an untyped source constant before direct invocation.
  if tv.Value==nil||!irIsUntyped(tv.Type)||op.Span!=call.Span||op.Op!=IRConvert||
   len(op.Inputs)!=1||len(op.Places)!=0{return 0,typedIRFormatFloatPoint{},false}
  inner,innerPoint,ok:=x.producer(f,op.Inputs[0],point)
  actual,e:=irInterfaceValueType(p,f,op.Inputs[0])
  if !ok||e!=nil||inner.Span!=p.SpanNode(expr)||inner.Op!=IRConst||
   !types.Identical(actual,tv.Type)||!types.AssignableTo(actual,want){return 0,typedIRFormatFloatPoint{},false}
  root=inner
  point=innerPoint
 }
 if tv.Value!=nil{
  if root.Op!=IRConst||root.Constant==nil||root.Constant.Kind()!=tv.Value.Kind()||
   !constant.Compare(root.Constant,token.EQL,tv.Value){return 0,typedIRFormatFloatPoint{},false}
 }
 if !control{return 0,point,true}
 if tv.Value==nil||tv.Value.Kind()!=constant.Int||root.Op!=IRConst||
  root.Constant==nil||root.Constant.Kind()!=constant.Int{return 0,typedIRFormatFloatPoint{},false}
 n,ok:=constant.Int64Val(tv.Value)
 return n,point,ok
}

func(o *typedIRNumErrorOwner) checkFormatFloat(f *IRFunction,i IRInstr)(typedIRFormatFloatMode,error){
 bad:=func(detail string)(typedIRFormatFloatMode,error){return typedIRFormatFloatMode{},irUnsupported(i.Span,"direct stock FormatFloat: "+detail)}
 if o==nil||o.q==nil||o.q.program==nil||o.stockTxn==nil||o.stockTxn.program!=o.q.program||
  o.stockTxn.owner!=o.q||o.stockTxn.bindings==nil||o.stockTxn.bindings.Graph==nil||f==nil{return bad("missing actual owner")}
 p:=o.q.program;b:=o.stockTxn.bindings
 argTypes:=[]types.Type{types.Typ[types.Float64],types.Typ[types.Uint8],types.Typ[types.Int],types.Typ[types.Int]}
 if !typedIRChannelOrdinaryOwnership(p)||!typedIRMathPureOrdinaryCommand(p,o.profile)||p.IntBits!=64||
  o.symbol(i.Symbol)!=o.formatFloat||i.Op!=IRCall||i.Instance==0||i.Callee!=0||i.Receiver!=IRReceiverNone||
  i.Closure!=0||i.DeclaringReceiver!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||
  len(i.Inputs)!=4||len(i.Results)>1||i.Type==0||int(i.Type)>=len(p.Types)||
  (len(i.Results)==1&&!o.value(f,i.Results[0],types.Typ[types.String])){return bad("different actual checked direct call")}
 for j,v:=range i.Inputs{if !o.value(f,v,argTypes[j]){return bad("different actual typed argument")}}
 declared,callable:=typedIRStockFunctionSignatures(o.formatFloat,p.Types[i.Type].Go)
 if declared==nil||callable==nil||!types.Identical(declared,callable){return bad("different actual typed callable")}
 if err:=o.stockTxn.checkExternalInstance(i);err!=nil{return typedIRFormatFloatMode{},err}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Info==nil||source.Type==nil{return bad("missing actual checked source owner")}
 imported:=false
 for _,dep:=range source.Type.Imports(){if dep==o.stock{imported=true}}
 if !imported{return bad("missing actual canonical source import")}
 frame:=o.formatFloatFrame(f);if frame==nil{return bad("missing actual sampled producer census")}
 // Reuse the existing exact-one-root source membership census, not its
 // Sprint formatter/domain. Build once for each selected physical
 // frame in preparation and rejoin a fresh frame census after the
 // stock transaction is finalized. The existing file span index is
 // only a candidate lookup: current membership, span and checked
 // predicates still have to match at every source/physical use.
 final:=o.q.stock==o.stockTxn
 if frame.sourcePhase==nil||frame.sourceFinal!=final{
  phase:=newTypedIRDirectSprintPhase(o.q)
  if phase==nil||phase.bindings!=b{return bad("missing exact checked source frame membership")}
  if o.formatFloatFiles==nil{o.formatFloatFiles=newTypedIRRecursiveMethodFileIndex(p)}
  phase.files=o.formatFloatFiles
  frame.sourcePhase=phase
  frame.sourceFinal=final
 }
 expr,owner,_,ok:=frame.sourcePhase.sourceLookup(o.q,f,i.Span,func(x ast.Expr)bool{
  call,yes:=ast.Unparen(x).(*ast.CallExpr);if !yes||len(call.Args)!=4||call.Ellipsis.IsValid(){return false}
  var id *ast.Ident
  switch fn:=ast.Unparen(call.Fun).(type){case *ast.SelectorExpr:id=fn.Sel;case *ast.Ident:id=fn}
  if id==nil||source.Info.Uses[id]!=o.formatFloat{return false}
  ref,valid:=b.Graph.Resolve(f.Instance,call.Fun)
  return valid&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance&&ref.Origin==o.formatFloat&&
   ref.Signature!=nil&&types.Identical(ref.Signature,declared)
 })
 if !ok||expr==nil||owner!=source{return bad("different actual checked source occurrence")}
 call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return bad("different actual source call")}
 at,ok:=frame.calls[i.Span];if !ok{return bad("missing actual physical call position")}
 physical,ok:=typedIRFormatFloatCurrent(f,at);if !ok||!reflect.DeepEqual(physical,i){return bad("different actual physical call")}
 constants:=[3]int64{}
 previous:=-1
 for j,v:=range i.Inputs{
  n,point,ok:=o.formatFloatArgument(f,frame,i,at,call.Args[j],v,argTypes[j],j!=0)
  if !ok||point.row<=previous{return bad("different checked sampled argument source/constant order")}
  previous=point.row
  if j!=0{constants[j-1]=n}
 }
 verb,precision,bits:=constants[0],constants[1],constants[2]
 if (verb!='e'&&verb!='E'&&verb!='g')||precision!=-1||(bits!=32&&bits!=64){
  return bad("requires direct e/E/g, precision -1 and width 32 or 64")
 }
 return typedIRFormatFloatMode{verb:byte(verb),bits:int(bits)},nil
}
