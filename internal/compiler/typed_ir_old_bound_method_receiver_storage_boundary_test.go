package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// Isolated source/physical diagnostic for original immediate and
// retained concrete method paths, never a maintained acceptance
// assertion for the deliberately wrong source-root substitution.
func TestTypedIROldBoundMethodReceiverStorageBoundaryMeasurement(t *testing.T){
 for _,row:=range []struct{name,call string;retained bool;edges int}{
  {"immediate","first:=r.Add(3);second:=first",false,2},
  {"retained","op:=r.Add;first:=op(3);second:=op(7)",true,3},
 }{t.Run(row.name,func(t *testing.T){
  input:=`package main
type Bucket struct{cells []int}
func(r *Bucket) Add(d int)int{r.cells[0]+=d;return r.cells[0]}
func worker(out chan any){out<-uint16(21)}
func main(){
 r:=&Bucket{cells:[]int{6}}
 other:=&Bucket{cells:[]int{80}}
 out:=make(chan any,1);go worker(out)
 `+row.call+`
 println(first,second,r.cells[0],other.cells[0],(<-out).(uint16))
}
`
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,input)
  entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual original ordinary owner missing")}
  files:=newTypedIRRecursiveMethodFileIndex(p)
  slots:=map[string]IRSymbolID{}
  for _,id:=range entry.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok{if slots[obj.Name()]!=0{t.Fatal("duplicate actual local source object")};slots[obj.Name()]=id}}
  selected,other:=slots["r"],slots["other"]
  if selected==0||other==0||selected==other||p.Symbols[selected].Type!=p.Symbols[other].Type{
   t.Fatal("actual distinct same-type receiver local source controls differ")
  }
  whole:=func(id IRPlaceID,symbol IRSymbolID)bool{
   if id==0||int(id)>=len(entry.Places){return false}
   pl:=entry.Places[id];return pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
  }
  var form IRInstr;var formAt typedIRStaticCallablePosition;var worker *IRFunction
  callSites:=[]typedIRStaticCallablePosition{}
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if i.Op==IRMethodRef{
    if formAt.block!=0{t.Fatal("actual control has extra method reference")};form,formAt=i,at
   }
   if i.Op==IRCall&&i.Callee!=0{callSites=append(callSites,at)}
   if i.Op==IRGo{
    if worker!=nil||verifyTypedIRGoInstruction(p,entry,i)!=nil{t.Fatal("actual independent worker launch differs")}
    worker=p.Function(i.Symbol)
   }
  }}
  if formAt.block==0||worker==nil||len(form.Inputs)!=1||len(form.Results)!=1||len(callSites)!=row.edges-1{
   t.Fatal("actual separate old method constructor/actual invocation control differs")
  }
  target:=p.Function(form.Symbol)
  if target==nil||target==worker||target.Receiver==0||target.Decl==nil||target.Decl.Name.Name!="Add"{t.Fatal("actual method target differs")}
  original:=newTypedIRStaticCallableIndex(b,entry,files);if original==nil{t.Fatal("actual source/physical static index missing")}
  sample,ok:=original.producer(form.Inputs[0])
  if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||!whole(sample.Places[0],selected)||
     !original.dominates(original.positions[form.Inputs[0]],formAt){t.Fatal("actual uniquely sampled receiver source load differs")}
  selector,owner,_,ok:=original.base.sourceLookup(form.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.SelectorExpr);return ok})
  if !ok||owner!=original.base.source||owner==nil||owner.Info==nil{t.Fatal("actual original checked source receiver selector differs")}
  sel:=selector.(*ast.SelectorExpr);r,ok:=ast.Unparen(sel.X).(*ast.Ident)
  selection:=owner.Info.Selections[sel]
  if !ok||selection==nil||selection.Kind()!=types.MethodVal||owner.Info.Uses[r]!=p.Symbols[selected].Object||
     selection.Obj()!=owner.Info.Defs[target.Decl.Name]{t.Fatal("actual checked receiver binding and method target source differ")}
  initialized:=false
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRStore&&len(i.Places)==1&&whole(i.Places[0],other){
    if initialized||!original.dominates(typedIRStaticCallablePosition{block.ID,j},original.positions[form.Inputs[0]]){t.Fatal("actual alternate receiver must be earlier initialized once")}
    initialized=true
   }
  }}
  if !initialized{t.Fatal("actual alternate same-type receiver missing initialization")}
  proof:=func(expectSourceRoot bool){
   t.Helper()
   ix:=newTypedIRStaticCallableIndex(b,entry,files);if ix==nil{t.Fatal("actual fresh callable index missing")}
   currentSample,ok:=ix.producer(form.Inputs[0])
   if !ok||currentSample.Op!=IRLoad||len(currentSample.Places)!=1||currentSample.Places[0]!=sample.Places[0]{t.Fatal("actual sample producer changed unexpectedly")}
   s:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:ix,source:ix.base.source,
    activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:formAt.block}
   // Actual selectedReceiver lowers the addressable Place from the
   // receiver expression but emits its sampled IRLoad at the full
   // method selector node. Do not apply the unrelated ordinary
   // expression-load span predicate. Bind this real physical load
   // at the checked method selector, then prove the original Place.
   at:=ix.positions[form.Inputs[0]];want:=typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type)
   if !owner.Info.Types[ast.Unparen(sel.X)].Addressable()||currentSample.Span!=form.Span||
      !typedIRMethodSiteIdentical(s.actual(sel.X),want)||!typedIRRetainedPlainLocalEffect(currentSample)||
      currentSample.Symbol!=0||len(currentSample.Inputs)!=0||len(currentSample.Results)!=1||
      currentSample.Results[0]!=form.Inputs[0]||ix.definitions[form.Inputs[0]]!=1||
      at.block!=formAt.block||!ix.dominates(at,formAt)||
      !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,entry,form.Inputs[0]),want)||
      !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,currentSample.Type),want){
    t.Fatal("actual old addressable bound method sample metadata differs")
   }
   if got:=s.place(sel.X,currentSample.Places[0],want,at,0);got!=expectSourceRoot{
    t.Fatal("independent existing receiver source-root proof did not distinguish physical substitution",got,expectSourceRoot)
   }
   if row.retained{
    frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
    if frame==nil{t.Fatal("actual old retained method frame missing")}
    receipt,ok:=frame.proveMethod(form,formAt)
    if !ok||receipt==nil||receipt.target!=target||len(receipt.sites)!=row.edges{
     t.Fatal("observed old retained source receipt differs; report measured result, not presumed vulnerability")
    }
   }else{
    at:=callSites[0];call:=entry.Blocks[at.block].Instrs[at.index]
    edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
    if e!=nil||edge==nil||edge.target!=target||edge.constructorBlock!=formAt.block||edge.constructorIndex!=formAt.index{
     t.Fatal("observed old immediate standalone static receipt differs; report measured result, not presumed vulnerability",e)
    }
   }
   edges,targets,ok:=typedIRRegionImmediateMethods(b)
   if !ok||len(edges)!=row.edges||len(targets)!=1||!targets[target]||
      edges[typedIRParentRegionSite{entry,formAt.block,formAt.index}]!=target{
    t.Fatal("observed old whole method census differs")
   }
   for _,at:=range callSites{if edges[typedIRParentRegionSite{entry,at.block,at.index}]!=target{t.Fatal("actual old terminal method target census differs")}}
   region:=prepareTypedIRParentRegion(p,q,true)
   if region==nil||!region.mixed[entry]||!region.owns(target)||region.owns(worker){t.Fatal("observed old ordinary region differs")}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal("observed old source emittance differs",e)}
  }
  proof(true)
  place:=sample.Places[0];old:=entry.Places[place];wrong:=old;wrong.Symbol=other
  entry.Places[place]=wrong;restore:=func(){entry.Places[place]=old};defer restore()
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual same-type old wrong receiver mutation must remain verifier-valid",e)}
  proof(false)
  restore();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original old receiver restore failed",e)}
  proof(true)
 })}
}
