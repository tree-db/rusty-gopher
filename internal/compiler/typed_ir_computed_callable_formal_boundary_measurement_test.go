package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
 "strings"
 "testing"
)

// Isolated source diagnostic: a directly resolved private helper receives
// an actually sampled concrete method value as its argument. This test
// is not a proposed permanent refusal contract or a new calling ABI.
func TestTypedIRComputedCallableFormalBoundaryMeasurement(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Ledger struct{ Cells map[int]int; Bias int }
func(l Ledger) Add(n int)int{l.Cells[1]+=n+l.Bias;return l.Cells[1]}
func combine(call func(int)int,a,b int)int{
 first:=call(a)
 second:=call(b)
 return first*10+second
}
func worker(out chan any){out<-uint16(4)}
func main(){
 book:=Ledger{Cells:map[int]int{1:3}, Bias:2}
 out:=make(chan any,1);go worker(out)
 result:=combine(book.Add,1,3)
 println(result,book.Cells[1],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry)
 if entry==nil{t.Fatal("actual entry missing")}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 index:=newTypedIRStaticCallableIndex(b,entry,files)
 census:=newTypedIRRetainedMethodCensus(p)
 frame:=newTypedIRRetainedMethodFrame(index,census)
 if index==nil||frame==nil{t.Fatal("actual checked source/physical entry frame missing")}
 var ctor,transfer IRInstr
 var ctorPos,transferPos typedIRStaticCallablePosition
 var helper *IRFunction
 constructors,transfers,spawns:=0,0,0
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  pos:=typedIRStaticCallablePosition{block.ID,j}
  switch i.Op{
  case IRMethodRef:constructors++;ctor,ctorPos=i,pos
  case IRCall:
   f:=p.Function(i.Symbol)
   if f==nil||f.Decl==nil||f.Decl.Name.Name!="combine"{continue}
   transfers++;transfer,transferPos=i,pos;helper=f
  case IRGo:
   worker:=p.Function(i.Symbol);spawns++
   if worker==nil||worker.Decl==nil||worker.Decl.Name.Name!="worker"||len(i.Inputs)!=1||
      !typedIRContainsSharedInterface(typedIRMethodSiteValueType(p,entry,i.Inputs[0]),map[types.Type]bool{}){
    t.Fatal("actual independent shared worker missing")
   }
  }
 }}
 if constructors!=1||transfers!=1||spawns!=1||helper==nil||len(ctor.Results)!=1||
    len(ctor.Inputs)!=1||len(transfer.Inputs)!=3||len(transfer.Results)!=1{
  t.Fatal("actual concrete method formation and exact direct private helper transfer absent")
 }
 sampled:=ctor.Results[0]
 if transfer.Inputs[0]!=sampled||index.definitions[sampled]!=1||index.positions[sampled]!=ctorPos||
    !frame.dominates(ctorPos,transferPos)||frame.nonInput[sampled]||len(frame.inputUses[sampled])!=1||
    frame.inputUses[sampled][0]!=transferPos{
  t.Fatal("actual callable constructor is not solely consumed as exact helper argument")
 }
 use:=index.base.uses[sampled]
 if !use.forbidden||use.calls!=0{t.Fatal("old immediate-use boundary must see the actual non-call-callee argument")}
 target,sig,e:=typedIRWorkerLocalMethodWithLookups(b,entry,ctor,index.base.sourceLookup,index.base.resultLookup)
 if e!=nil||target==nil||target.Decl==nil||target.Decl.Name.Name!="Add"||target.Receiver==0||sig==nil||
    sig.Params().Len()!=1||sig.Results().Len()!=1||!typedIRStaticCallableFamilyBody(b,target){
  t.Fatal("actual independently checked concrete method target/signature missing",e)
 }
 expr,src,parent,ok:=index.base.sourceLookup(transfer.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
 if !ok||src!=index.base.source||parent==nil{t.Fatal("actual direct helper transfer checked source missing")}
 call:=expr.(*ast.CallExpr)
 if len(call.Args)!=3{t.Fatal("actual checked helper source argument count differs")}
 sel,ok:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
 if !ok||p.SpanNode(sel)!=ctor.Span||!types.Identical(src.Info.TypeOf(sel),sig){
  t.Fatal("actual checked source method argument differs")
 }
 ref,ok:=b.Graph.Resolve(entry.Instance,sel)
 if !ok||!typedIRStaticCallableMethodFormation(b,entry,target,src,parent,sel,ref,ctor,ctorPos,index.definitions,frame.dominates,index){
  t.Fatal("actual exact original method sample receipt differs")
 }
 if got,ok:=typedIRRegionDirectTarget(b,entry,transfer);!ok||got!=helper{
  t.Fatal("actual direct helper edge independently unproved")
 }
 if len(helper.Params)!=3||helper.Receiver!=0||helper.Closure!=0||len(helper.Captures)+len(helper.CapturedCells)!=0{
  t.Fatal("actual direct receiverless helper parameter layout differs")
 }
 actual:=b.Graph.Instance(helper.Instance)
 if actual==nil||actual.Signature==nil||actual.Signature.Params().Len()!=3||
    !types.Identical(actual.Signature.Params().At(0).Type(),sig)||
    !types.Identical(typedIRMethodSiteValueType(p,entry,sampled),sig){
  t.Fatal("actual concrete transfer argument and helper formal signature differ")
 }
 formal:=helper.Params[0]
 if formal==0||int(formal)>=len(p.Symbols){t.Fatal("actual callable helper formal slot missing")}
 sy:=p.Symbols[formal]
 obj,ok:=sy.Object.(*types.Var)
 if !ok||obj==nil||obj.Name()!="call"||b.locals[helper.Instance][obj]!=formal||
    !types.Identical(typedIRMethodSiteType(p,sy.Type),sig)||!types.Identical(obj.Type(),sig)||
    sy.Global||sy.External{
  t.Fatal("actual checked callable formal object/type differs")
 }
 hIndex:=newTypedIRStaticCallableIndex(b,helper,files)
 hFrame:=newTypedIRRetainedMethodFrame(hIndex,census)
 if hIndex==nil||hFrame==nil||hIndex.base.source!=src{t.Fatal("actual private helper physical/source owner index missing")}
 field:=helper.Decl.Type.Params.List[0]
 if len(field.Names)!=1||src.Info.Defs[field.Names[0]]!=obj{t.Fatal("actual checked formal declaration object differs")}
 row:=census.rows[formal]
 if !row.prohibited||row.physical!=helper||row.foreign||row.locals!=0||census.owns(helper,formal)||
    len(hFrame.symbolEffects[formal])!=0||len(hFrame.declarations[obj])!=0{
  t.Fatal("actual parameter must be a separate formal ABI slot, not a retained short local or a mutated root")
 }
 calls:=map[typedIRStaticCallablePosition]bool{}
 lexical:=map[*ast.Ident]bool{}
 for _,id:=range hFrame.roots[formal]{
  if id==0||int(id)>=len(helper.Places)||hFrame.projected[id]||len(hFrame.placeUses[id])!=1{
   t.Fatal("actual callable formal projected/aliased/multiple physical use")
  }
  pl:=helper.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=formal||pl.Type!=sy.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{
   t.Fatal("actual exact whole helper formal place differs")
  }
  at:=hFrame.placeUses[id][0];op,ok:=hFrame.instruction(at)
  if !ok||op.Op!=IRLoad||op.Type!=sy.Type||op.Symbol!=0||!typedIRRetainedPlainLocalEffect(op)||len(op.Inputs)!=0||
     len(op.Places)!=1||op.Places[0]!=id||len(op.Results)!=1{
   t.Fatal("actual callable formal effect is not a whole read")
  }
  v:=op.Results[0]
  if hIndex.definitions[v]!=1||hIndex.positions[v]!=at||!types.Identical(typedIRMethodSiteValueType(p,helper,v),sig){
   t.Fatal("actual unique callable formal load producer differs")
  }
  use:=hIndex.base.uses[v]
  invocation:=typedIRStaticCallablePosition{use.block,use.index};indirect:=use.consumer
  if use.forbidden||use.calls!=1||calls[invocation]||indirect.Op!=IRCall||indirect.Callee!=v||
     !hFrame.dominates(at,invocation)||!hIndex.instructionAt(invocation,indirect)||
     len(indirect.Inputs)!=1||len(indirect.Results)!=1{
   t.Fatal("actual formal load does not have its own distinct sole checked indirect invocation")
  }
  checkedType,e:=typedIRWorkerLocalIndirectWithLookups(b,helper,indirect,hIndex.base.sourceLookup,hIndex.producer)
  if e!=nil||checkedType==nil||!types.Identical(checkedType,sig){t.Fatal("actual helper indirect invocation checked signature differs",e)}
  expr,owner,_,yes:=hIndex.base.sourceLookup(indirect.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
  if !yes||owner!=src{t.Fatal("actual helper checked call source missing")}
  id,ok:=ast.Unparen(expr.(*ast.CallExpr).Fun).(*ast.Ident)
  if !ok||src.Info.Uses[id]!=obj||lexical[id]||p.SpanNode(id)!=op.Span||pl.Span!=op.Span{
   t.Fatal("actual selected formal use differs")
  }
  lexical[id]=true;calls[invocation]=true
  if edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,helper,indirect,hIndex);edge!=nil||e==nil||
     !strings.Contains(e.Error(),"unproved actual static callable result edge"){
   t.Fatal("existing constructor-local proof unexpectedly knows transferred formal origin",e)
  }
 }
 uses:=census.checkedUses(src,obj)
 if len(uses)!=2||len(lexical)!=2||len(calls)!=2{t.Fatal("actual complete two distinct private helper formal use roster differs")}
 for _,id:=range uses{if !lexical[id]{t.Fatal("actual unaccounted formal lexical use")}}
 // Check every physical caller of combine, not an inferred formal or a
 // source-name shortcut. This frozen source has a single exact incoming
 // direct transfer with its already verified concrete sampled origin.
 incoming:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Symbol!=helper.Symbol{continue}
  if f!=entry||(typedIRStaticCallablePosition{block.ID,j})!=transferPos||!reflect.DeepEqual(i,transfer){
   t.Fatal("unexpected physical incoming helper edge")
  }
  incoming++
 }}}
 if incoming!=1{t.Fatal("actual direct helper incoming roster differs")}
 if got,sites,pass:=frame.prove(ctor,ctorPos);pass||got!=nil||sites!=nil{
  t.Fatal("existing retained local receipt unexpectedly covers a direct argument transfer")
 }
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{
  t.Fatal("existing ordinary method proof unexpectedly knows cross-frame callable origin")
 }
 if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("actual cross-frame callable ABI unexpectedly ordinary proved")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if plan!=nil||e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage:"){
  t.Fatal("actual downstream shared planner boundary differs",e)
 }
 t.Log("observed separate downstream shared carrier diagnostic, not independent causal proof:",e)
}
