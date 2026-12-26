package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

// Isolated frozen source measurement: a concrete method expression
// carries no sampled receiver in the constructor. Its actual checked
// direct invocation supplies an explicit receiver as the first normal
// operand. The receiver-less callable header and actual method body
// remain distinct. This is never a proposed permanent refusal test.
func TestTypedIRDirectConcreteMethodExpressionBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Counter struct{ Rows map[int]int }
func(c Counter) Step(n int)int{c.Rows[1]+=n;return c.Rows[1]}
type Buffer struct{ Items []int }
func(b *Buffer) Shift(n int)int{b.Items[0]+=n;return b.Items[0]}
func worker(out chan any){out<-uint16(6)}
func main(){
 c:=Counter{Rows:map[int]int{1:4}}
 buf:=Buffer{Items:[]int{5,7}}
 out:=make(chan any,1);go worker(out)
 a:=Counter.Step(c,2)
 d:=(*Buffer).Shift(&buf,3)
 println(a,d,c.Rows[1],buf.Items[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry frame missing")}
 index:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
 frame:=newTypedIRRetainedMethodFrame(index,newTypedIRRetainedMethodCensus(p))
 if index==nil||frame==nil{t.Fatal("actual checked source/physical method-expression frame missing")}
 source:=index.base.source
 objects:=map[string]*types.Var{}
 slots:=map[string]IRSymbolID{}
 for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&(obj.Name()=="c"||obj.Name()=="buf"){
  if slots[obj.Name()]!=0{t.Fatal("actual duplicate explicitly passed receiver source object")}
  objects[obj.Name()]=obj;slots[obj.Name()]=id
 }}
 if len(slots)!=2{t.Fatal("actual exact two independently explicit receivers missing")}
 checked:=map[string]bool{}
 uses:=map[IRValueID]bool{}
 spawns:=0
 for _,block:=range entry.Blocks[1:]{for j,ctor:=range block.Instrs{
  position:=typedIRStaticCallablePosition{block.ID,j}
  if ctor.Op==IRGo{
   spawns++;worker:=p.Function(ctor.Symbol)
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||len(ctor.Inputs)!=1||
      !typedIRContainsSharedInterface(typedIRMethodSiteValueType(p,entry,ctor.Inputs[0]),map[types.Type]bool{}){
    t.Fatal("actual independent shared worker missing")
   }
  }
  if ctor.Op!=IRMethodRef{continue}
  if ctor.Receiver!=IRReceiverExplicit||ctor.DeclaringReceiver!=0||ctor.Instance==0||ctor.Callee!=0||ctor.Closure!=0||
     len(ctor.Inputs)!=0||len(ctor.Results)!=1||len(ctor.Places)!=0||len(ctor.FieldPath)!=0||
     len(ctor.SelectCases)!=0||ctor.SelectDefault{
   t.Fatal("actual method-expression constructor incorrectly has a sampled hidden receiver")
  }
  v:=ctor.Results[0]
  if index.definitions[v]!=1||index.positions[v]!=position||uses[v]{t.Fatal("actual unique method-expression constructor producer differs")}
  uses[v]=true
  use:=index.base.uses[v];call:=use.consumer;callPos:=typedIRStaticCallablePosition{use.block,use.index}
  if use.forbidden||use.calls!=1||call.Op!=IRCall||call.Callee!=v||call.Symbol!=0||call.Instance!=0||call.Receiver!=IRReceiverNone||
     len(call.Inputs)!=2||len(call.Results)!=1||len(call.Places)!=0||len(call.FieldPath)!=0||call.Ellipsis||
     !frame.dominates(position,callPos)||!index.instructionAt(callPos,call){
   t.Fatal("actual immediately invoked expression is not a unique sole checked direct call")
  }
  ce,owner,parent,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{
   x,yes:=e.(*ast.CallExpr);return yes&&p.SpanNode(x.Fun)==ctor.Span
  })
  if !ok||owner!=source||parent==nil{t.Fatal("actual checked method-expression source call missing")}
  sourceCall:=ce.(*ast.CallExpr);sel,ok:=ast.Unparen(sourceCall.Fun).(*ast.SelectorExpr)
  if !ok||len(sourceCall.Args)!=2{t.Fatal("actual explicit receiver call source shape differs")}
  selection:=source.Info.Selections[sel]
  ref,ok:=b.Graph.Resolve(entry.Instance,sel)
  if !ok||selection==nil||selection.Kind()!=types.MethodExpr||ref.Selection!=selection||
     ref.Kind!=typedIRMethodExpression||ref.ReceiverMode!=typedIRExplicitReceiver||ref.ReceiverBase!=nil||
     ref.DynamicInterface||ref.Closure!=0||ref.Origin==nil||ref.Signature==nil||ref.Signature.Recv()!=nil||
     ref.Signature.Variadic()||len(ref.ReceiverPath)!=0||!types.Identical(ref.ReceiverType,ref.DeclaredReceiver)||
     ref.Instance!=ctor.Instance||!types.Identical(ref.Signature,source.Info.TypeOf(sel)){
   t.Fatal("actual checked concrete source MethodExpr/explicit receiver identity differs")
  }
  target:=p.Function(ctor.Symbol)
  if target==nil||target.Decl==nil||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||
     target.Instance!=ref.Instance||!typedIRStaticCallableFamilyBody(b,target){
   t.Fatal("actual original concrete method-expression target missing")
  }
  inst:=b.Graph.Instance(target.Instance)
  chosen,method,actual,e:=typedIRConcreteMethodSelection(parent,selection)
  if e!=nil||chosen!=selection||method==nil||method.Origin()!=ref.Origin||inst==nil||inst.Origin!=ref.Origin||
     inst.Signature==nil||inst.Signature.Recv()==nil||!types.Identical(actual,ref.ReceiverType)||
     !types.Identical(inst.Signature.Recv().Type(),ref.DeclaredReceiver)||
     !types.Identical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),ref.DeclaredReceiver){
   t.Fatal("actual checked method target instance/declared receiver differs",e)
  }
  root,declaring,fields,dynamic,e:=typedIRRootForConcreteSelection(chosen,actual)
  if e!=nil||dynamic||root.Func!=inst.Origin||!typedIRSameArgs(root.TypeArgs,inst.Args)||len(fields)!=0||
     !types.Identical(declaring,ref.DeclaredReceiver){t.Fatal("actual nonpromoted concrete method-expression source target differs",e)}
  // Exact call signature includes the explicit receiver first; the
  // original generated method body's visible parameter list does not.
  sig:=ref.Signature;body:=inst.Signature
  if sig.Params().Len()!=body.Params().Len()+1||sig.Results().Len()!=body.Results().Len()||
     !types.Identical(sig.Params().At(0).Type(),ref.ReceiverType)||
     !types.Identical(typedIRMethodSiteValueType(p,entry,v),sig)||
     !types.Identical(typedIRMethodSiteType(p,call.Type),sig){
   t.Fatal("actual explicit call signature and method body receiver distinction missing")
  }
  for k:=0;k<body.Params().Len();k++{if !types.Identical(body.Params().At(k).Type(),sig.Params().At(k+1).Type()){t.Fatal("actual explicit call visible argument differs")}}
  for k:=0;k<body.Results().Len();k++{if !types.Identical(body.Results().At(k).Type(),sig.Results().At(k).Type()){t.Fatal("actual result signature differs")}}
  for k,arg:=range call.Inputs{if index.definitions[arg]!=1||!frame.dominates(index.positions[arg],callPos)||
     !types.Identical(typedIRMethodSiteValueType(p,entry,arg),sig.Params().At(k).Type()){
   t.Fatal("actual ordered explicit receiver and visible argument types/SSA differ")
  }}
  for k,res:=range call.Results{if index.definitions[res]!=1||index.positions[res]!=callPos||
     !types.Identical(typedIRMethodSiteValueType(p,entry,res),sig.Results().At(k).Type()){
   t.Fatal("actual result producer/type differs")
  }}
  name:=target.Decl.Name.Name
  if checked[name]{t.Fatal("actual duplicate concrete method-expression target")}
  checked[name]=true
  expected:="c";kind:=IRLoad
  receiverExpr:=ast.Unparen(sourceCall.Args[0]);id,ident:=receiverExpr.(*ast.Ident)
  switch name{
  case "Step":
   if !ident{t.Fatal("actual explicit value receiver source identity differs")}
   if _,isPointer:=types.Unalias(ref.ReceiverType).(*types.Pointer);isPointer{t.Fatal("value method expression pointer mismatch")}
  case "Shift":
   expected="buf";kind=IRAddress
   unary,ok:=receiverExpr.(*ast.UnaryExpr)
   if !ok||unary.Op!=token.AND{t.Fatal("actual explicitly passed pointer source missing")}
   id,ident=ast.Unparen(unary.X).(*ast.Ident)
   if _,isPointer:=types.Unalias(ref.ReceiverType).(*types.Pointer);!ident||!isPointer{t.Fatal("pointer method expression receiver differs")}
  default:t.Fatal("unexpected concrete method-expression target",name)
  }
  if source.Info.Uses[id]!=objects[expected]{t.Fatal("actual explicit argument selected a different checked receiver object")}
  receiver:=call.Inputs[0];arg,ok:=index.producer(receiver);argPos:=index.positions[receiver]
  if !ok||arg.Op!=kind||len(arg.Places)!=1||arg.Span!=p.SpanNode(receiverExpr)||
     !frame.dominates(position,argPos)||!frame.dominates(argPos,callPos){
   t.Fatal("actual receiver must be evaluated as first explicit call operand after receiver-less constructor")
  }
  place:=entry.Places[arg.Places[0]]
  if place.Kind!=IRPlaceSymbol||place.Symbol!=slots[expected]||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
   t.Fatal("actual explicit receiver's original checked whole place differs")
  }
  if !reflect.DeepEqual(index.base.uses[v].consumer,call){t.Fatal("actual constructor/call identity differs")}
  // The existing immediate receipt only recognizes a bound concrete
  // method sample with a hidden receiver. The explicit receiver mode
  // is a checked distinct source/IR shape, not a matching-signature
  // substitution.
  if typedIRStaticCallableMethodFormation(b,entry,target,source,parent,sel,ref,ctor,position,index.definitions,frame.dominates,index){
   t.Fatal("existing bound method formation unexpectedly accepts explicit receiver expression")
  }
  if edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,index);edge!=nil||e==nil||
     !strings.Contains(e.Error(),"unproved actual static callable result edge"){
   t.Fatal("actual older bound/direct receipt unexpectedly accepts method expression",e)
  }
 }}
 if len(checked)!=2||!checked["Step"]||!checked["Shift"]||spawns!=1{t.Fatal("actual value/pointer method-expression and independent worker roster differs")}
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{
  t.Fatal("actual existing ordinary region unexpectedly certifies direct explicit method expressions")
 }
 if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("actual explicit method-expression carrier unexpectedly region-owned")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage:"){
  t.Fatal("actual downstream shared carrier boundary differs",e)
 }
 t.Log("observed downstream shared carrier diagnostic, not independent causal proof:",e)
}
