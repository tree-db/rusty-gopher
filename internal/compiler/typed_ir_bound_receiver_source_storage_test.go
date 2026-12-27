package compiler

import (
 "go/ast"
 "go/types"
 "go/token"
 "testing"
)

// Original immediate and retained method paths use the complete
// actual checked receiver root, not a same-type physical substitute.
// The wrong source-root mutation is verifier-valid but must refuse
// source custody at the common static/retained method proof.
func TestTypedIRBoundReceiverStorageRefusesWrongRoot(t *testing.T){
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
   ref,ok:=b.Graph.Resolve(entry.Instance,sel)
   if !ok||ref.Kind!=typedIRBoundMethod||ref.ReceiverBase!=sel.X{t.Fatal("actual checked receiver descriptor missing")}
   if got:=typedIRBoundSampledReceiverSourceStorage(ix,ref,form,formAt);got!=expectSourceRoot{
    t.Fatal("full receiver storage/window proof differs from actual source root",got,expectSourceRoot)
   }
   if row.retained{
    frame:=newTypedIRRetainedMethodFrame(ix,newTypedIRRetainedMethodCensus(p))
    if frame==nil{t.Fatal("actual retained method frame missing")}
    receipt,ok:=frame.proveMethod(form,formAt)
    if expectSourceRoot{
     if !ok||receipt==nil||receipt.target!=target||len(receipt.sites)!=row.edges{t.Fatal("actual retained source receipt differs")}
    }else if ok||receipt!=nil{t.Fatal("retained source route admitted wrong receiver root")}
   }else{
    at:=callSites[0];call:=entry.Blocks[at.block].Instrs[at.index]
    edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
    if expectSourceRoot{
     if e!=nil||edge==nil||edge.target!=target||edge.constructorBlock!=formAt.block||edge.constructorIndex!=formAt.index{t.Fatal("actual immediate standalone static receipt differs",e)}
    }else if e==nil||edge!=nil{t.Fatal("immediate source route admitted wrong receiver root")}
    // The actual already checked source frame can also use the old
    // unindexed static callable entry point without span-only fallback.
    unindexed,unindexedErr:=typedIRCheckedStaticCallableEdge(b,entry,call)
    if expectSourceRoot{
     if unindexedErr!=nil||unindexed==nil||unindexed.target!=target{t.Fatal("actual unindexed immediate source receiver proof differs",unindexedErr)}
    }else if unindexedErr==nil||unindexed!=nil{t.Fatal("unindexed static route admitted wrong receiver root")}
   }
   edges,targets,ok:=typedIRRegionImmediateMethods(b)
   region:=prepareTypedIRParentRegion(p,q,true)
   if !expectSourceRoot{
    if ok||edges!=nil||targets!=nil||region!=nil{t.Fatal("whole old method/ordinary receipt admitted wrong receiver root")}
    return
   }
   if !ok||len(edges)!=row.edges||len(targets)!=1||!targets[target]||
      edges[typedIRParentRegionSite{entry,formAt.block,formAt.index}]!=target{
    t.Fatal("actual whole method census differs")
   }
   for _,at:=range callSites{if edges[typedIRParentRegionSite{entry,at.block,at.index}]!=target{t.Fatal("actual terminal method target census differs")}}
   if region==nil||!region.mixed[entry]||!region.owns(target)||region.owns(worker){t.Fatal("actual ordinary region differs")}
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual original/restored source emittance differs",e)}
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


// A projected receiver may share its pointer type with another field,
// but the actual original checked field ordinal and root cannot be
// substituted, even when the final physical sample remains adjacent.
func TestTypedIRBoundReceiverStorageRefusesWrongField(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Bucket struct{cells []int}
type Pair struct{left,right *Bucket}
func(r *Bucket) Add(d int)int{r.cells[0]+=d;return r.cells[0]}
func worker(out chan any){out<-uint16(21)}
func main(){
 pair:=Pair{left:&Bucket{cells:[]int{6}},right:&Bucket{cells:[]int{80}}}
 out:=make(chan any,1);go worker(out)
 value:=pair.left.Add(3)
 println(value,pair.left.cells[0],pair.right.cells[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil{t.Fatal("actual projected receiver source frame missing")}
 var form,call IRInstr;var methodAt,invoke typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  if i.Op==IRMethodRef{if methodAt.block!=0{t.Fatal("extra method reference")};form,methodAt=i,at}
  if i.Op==IRCall&&i.Callee!=0{if invoke.block!=0{t.Fatal("extra indirect method invocation")};call,invoke=i,at}
 }}
 if methodAt.block==0||invoke.block==0||len(form.Inputs)!=1||len(form.Results)!=1||call.Callee!=form.Results[0]{
  t.Fatal("actual sole projected method target/consumer differs")
 }
 edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if e!=nil||edge==nil||edge.target==nil||edge.ref.ReceiverBase==nil||edge.constructorBlock!=methodAt.block||
    edge.constructorIndex!=methodAt.index||edge.callBlock!=invoke.block||edge.callIndex!=invoke.index{
  t.Fatal("actual original projected method static receipt missing",e)
 }
 recv,ok:=ast.Unparen(edge.ref.ReceiverBase).(*ast.SelectorExpr);source:=ix.base.source
 if !ok||recv.Sel.Name!="left"{t.Fatal("actual receiver expression is not the original projected field")}
 selection:=source.Info.Selections[recv]
 if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||selection.Index()[0]!=0{
  t.Fatal("actual checked source field ordinal differs")
 }
 record,ok:=types.Unalias(source.Info.TypeOf(recv.X)).Underlying().(*types.Struct)
 if !ok||record.NumFields()!=2||record.Field(1).Name()!="right"||!types.Identical(record.Field(0).Type(),record.Field(1).Type()){
  t.Fatal("actual independently distinct same-type source field control missing")
 }
 sample,ok:=ix.producer(form.Inputs[0]);at:=ix.positions[form.Inputs[0]]
 if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||at.block!=methodAt.block||at.index+1!=methodAt.index||
    sample.Span!=form.Span{t.Fatal("actual projected receiver sample metadata differs")}
 placeID:=sample.Places[0];place:=entry.Places[placeID]
 if place.Kind!=IRPlaceField||len(place.Field)!=1||place.Field[0]!=0||place.Parent==0||place.Base!=0{
  t.Fatal("actual physical original field/root differs")
 }
 parent:=entry.Places[place.Parent]
 pexpr,ok:=ast.Unparen(recv.X).(*ast.Ident)
 if !ok||parent.Kind!=IRPlaceSymbol||p.Symbols[parent.Symbol].Object!=source.Info.Uses[pexpr]{
  t.Fatal("actual independently bound projected parent symbol differs")
 }
 inspect:=func(){
  t.Helper()
  fresh:=newTypedIRStaticCallableIndex(b,entry,files)
  got,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,fresh)
  if e!=nil||got==nil||got.target!=edge.target||!typedIRBoundSampledReceiverSourceStorage(fresh,edge.ref,form,methodAt){
   t.Fatal("actual valid projected receiver source/window receipt missing",e)
  }
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if !ok||len(edges)!=2||len(targets)!=1||!targets[edge.target]||
     prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("actual valid projected receiver ordinary cut missing")}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 }
 inspect()
 wrong:=place;wrong.Field=[]int{1}
 entry.Places[placeID]=wrong
 restore:=func(){entry.Places[placeID]=place};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual wrong same-type physical projection must remain verifier-valid",e)}
 fresh:=newTypedIRStaticCallableIndex(b,entry,files)
 if fresh==nil||typedIRBoundSampledReceiverSourceStorage(fresh,edge.ref,form,methodAt){
  t.Fatal("actual wrong same-type projected field acquired checked source origin")
 }
 if got,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,fresh);e==nil||got!=nil{
  t.Fatal("actual wrong projected receiver acquired static method authority")
 }
 if edges,targets,ok:=typedIRRegionImmediateMethods(b);ok||edges!=nil||targets!=nil{
  t.Fatal("actual wrong projected receiver acquired whole method authority")
 }
 restore();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual field projection restore failed",e)}
 inspect()
}

// Actual projected receiver of the newly supported concrete helper
// with an independent earlier slice-header reassignment. Mutate only
// the original base load chronology: final receiver load stays exact
// and adjacent to MethodRef, but the sampled header predates its
// checked source reassignment. Exact root identity alone still holds.
func TestTypedIRReceiverLiteralFormalProjectedBaseWindow(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Runner struct{rows []int}
func(r *Runner) apply(op func([]int,int)[]int,a,b int)([]int,[]int){
 alias:=op;first:=alias(r.rows,a);second:=op(r.rows,b);return first,second
}
func worker(out chan any){out<-uint16(21)}
func main(){
 first:=&Runner{rows:[]int{6}}
 second:=&Runner{rows:[]int{80}}
 rs:=[]*Runner{first}
 rs=[]*Runner{second}
 out:=make(chan any,1);go worker(out)
 a,c:=rs[0].apply(func(v []int,d int)[]int{v[0]+=d;return v},3,7)
 println(a[0],c[0],first.rows[0],second.rows[0],(<-out).(uint16))
}
`)
 entry:=p.Function(p.Entry);files:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=newTypedIRStaticCallableIndex(b,entry,files)
 if entry==nil||ix==nil{t.Fatal("actual projected literal helper source frame missing")}
 var method,literal,call IRInstr
 var methodAt,literalAt,invoke typedIRStaticCallablePosition
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  at:=typedIRStaticCallablePosition{block.ID,j}
  switch i.Op{
  case IRMethodRef:if methodAt.block!=0{t.Fatal("extra method formation")};method,methodAt=i,at
  case IRMakeClosure:if literalAt.block!=0{t.Fatal("extra callback formation")};literal,literalAt=i,at
  case IRCall:if i.Callee!=0{if invoke.block!=0{t.Fatal("extra indirect method helper")};call,invoke=i,at}
  }
 }}
 if methodAt.block==0||literalAt.block==0||invoke.block==0||len(method.Inputs)!=1||len(method.Results)!=1||
    len(literal.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=2||call.Callee!=method.Results[0]||
    call.Inputs[0]!=literal.Results[0]||methodAt.block!=literalAt.block||methodAt.index+1!=literalAt.index{
  t.Fatal("actual projected concrete helper/first callback formation differs")
 }
 edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,ix)
 if e!=nil||edge==nil||edge.target==nil||edge.ref.ReceiverBase==nil{t.Fatal("actual original projected helper method receipt missing",e)}
 expr,ok:=ast.Unparen(edge.ref.ReceiverBase).(*ast.IndexExpr);source:=ix.base.source
 if !ok{t.Fatal("actual original receiver is not an indexed slice")}
 baseExpr,ok:=ast.Unparen(expr.X).(*ast.Ident)
 if !ok||baseExpr.Name!="rs"{t.Fatal("actual original receiver slice header source missing")}
 object,ok:=source.Info.Uses[baseExpr].(*types.Var)
 if !ok||object==nil{t.Fatal("actual original receiver slice source object missing")}
 slot:=b.locals[entry.Instance][object]
 if slot==0||p.Symbols[slot].Object!=object{t.Fatal("actual original receiver slice symbol differs")}
 whole:=func(id IRPlaceID)bool{
  if id==0||int(id)>=len(entry.Places){return false}
  p:=entry.Places[id];return p.Kind==IRPlaceSymbol&&p.Symbol==slot&&p.Parent==0&&p.Base==0&&p.Index==0&&len(p.Field)==0
 }
 sample,ok:=ix.producer(method.Inputs[0]);sampleAt:=ix.positions[method.Inputs[0]]
 if !ok||sample.Op!=IRLoad||len(sample.Places)!=1||sampleAt.block!=methodAt.block||
    sampleAt.index+1!=methodAt.index||sample.Span!=method.Span{t.Fatal("actual original final receiver load differs")}
 place:=entry.Places[sample.Places[0]]
 if place.Kind!=IRPlaceIndex||place.Base==0||place.Parent!=0||place.Index==0{t.Fatal("actual original sampled slice projection differs")}
 base,ok:=ix.producer(place.Base);baseAt:=ix.positions[place.Base]
 if !ok||base.Op!=IRLoad||len(base.Places)!=1||!whole(base.Places[0])||len(base.Results)!=1||
    base.Results[0]!=place.Base||base.Span!=p.SpanNode(baseExpr)||baseAt.block!=sampleAt.block||
    !ix.dominates(baseAt,sampleAt){t.Fatal("actual distinct sampled base header producer differs")}
 var reassignment *ast.AssignStmt
 ast.Inspect(entry.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  a,ok:=n.(*ast.AssignStmt)
  if ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==1{
   id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
   if ok&&source.Info.Uses[id]==object{
    if reassignment!=nil{t.Fatal("extra actual original slice header reassignment")};reassignment=a
   }
  }
  return true
 })
 if reassignment==nil{t.Fatal("actual checked original slice reassignment source missing")}
 var storeAt typedIRStaticCallablePosition;var store IRInstr
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore&&len(i.Places)==1&&whole(i.Places[0])&&i.Span==p.SpanNode(reassignment){
   if storeAt.block!=0{t.Fatal("extra actual receiver slice reassignment")};storeAt=typedIRStaticCallablePosition{block.ID,j};store=i
  }
 }}
 if storeAt.block==0||storeAt.block!=baseAt.block||!ix.dominates(storeAt,baseAt){
  t.Fatal("actual source reassignment does not physically precede original sampled base")
 }
 inspect:=func(){
  t.Helper()
  fresh:=newTypedIRStaticCallableIndex(b,entry,files)
  got,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,fresh)
  if e!=nil||got==nil||got.target!=edge.target||!typedIRBoundSampledReceiverSourceStorage(fresh,edge.ref,method,methodAt){
   t.Fatal("actual original projected helper common receiver receipt missing",e)
  }
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.directLiteralFormals)!=1{t.Fatal("actual original projected receiver literal helper receipt missing")}
  if prepareTypedIRParentRegion(p,q,true)==nil{t.Fatal("actual original projected ordinary mixed region missing")}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 }
 inspect()
 block:=&entry.Blocks[baseAt.block];original:=block.Instrs
 // Move only the actual base load to immediately before the earlier
 // reassignment. Its physical result still dominates the exact real
 // projected receiver and every use, no fake producer or type/span
 // mismatch. The final receiver sample and MethodRef stay adjacent.
 next:=append([]IRInstr(nil),original[:storeAt.index]...)
 next=append(next,base)
 next=append(next,original[storeAt.index:baseAt.index]...)
 next=append(next,original[baseAt.index+1:]...)
 block.Instrs=next;restore:=func(){block.Instrs=original};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual hoisted original slice header must remain verifier-valid",e)}
 fresh:=newTypedIRStaticCallableIndex(b,entry,files);if fresh==nil{t.Fatal("actual mutated physical index missing")}
 moved:=fresh.positions[place.Base];afterStore:=typedIRStaticCallablePosition{storeAt.block,storeAt.index+1}
 final:=fresh.positions[method.Inputs[0]];form:=fresh.positions[method.Results[0]]
 if moved!=(typedIRStaticCallablePosition{storeAt.block,storeAt.index})||!fresh.instructionAt(afterStore,store)||
    !fresh.instructionAt(final,sample)||!fresh.instructionAt(form,method)||final.block!=form.block||
    final.index+1!=form.index||!fresh.dominates(moved,afterStore)||!fresh.dominates(afterStore,final){
  t.Fatal("actual hoisted sampled origin/unchanged final receiver geometry differs")
 }
 prior:=&typedIRExplicitReceiverStorage{b:b,p:p,f:entry,index:fresh,source:source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:form.block}
 if !prior.place(expr,sample.Places[0],edge.ref.DeclaredReceiver,final,0){
  t.Fatal("prior source/value origin alone must still prove this exact wrong-side physical sample")
 }
 if typedIRBoundSampledReceiverSourceStorage(fresh,edge.ref,method,form){
  t.Fatal("complete projected receiver window admitted base sample hoisted across original reassignment")
 }
 if got,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,entry,call,fresh);e==nil||got!=nil{
  t.Fatal("static actual method route admitted early projected sample")
 }
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{
  t.Fatal("new literal helper route admitted early projected sample")
 }
 restore();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual receiver base chronology restore failed",e)}
 inspect()
}


// The legacy unindexed common static method receipt can belong to an
// actual checked literal frame. Rejoin that exact source frame rather
// than passing it through the ordinary declaration-only index.
func TestTypedIRBoundReceiverStorageUnindexedClosureFrame(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Bucket struct{cells []int}
func(r *Bucket) Add(d int)int{r.cells[0]+=d;return r.cells[0]}
func main(){n:=func()int{r:=&Bucket{cells:[]int{6}};other:=&Bucket{cells:[]int{80}};return r.Add(3)+other.cells[0]}();println(n)}
`)
 var owner *IRFunction;var method,call IRInstr;var methodAt typedIRStaticCallablePosition
 for _,f:=range p.Functions{
  if f==nil||f.Closure==0{continue}
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op==IRMethodRef{
    if owner!=nil{t.Fatal("extra actual nested method formation")};owner=f;method=i;methodAt=typedIRStaticCallablePosition{block.ID,j}
   }
  }}
 }
 if owner==nil||owner.Body==nil||owner.Decl!=nil||owner.Closure==0||len(method.Inputs)!=1||len(method.Results)!=1||
    newTypedIRStaticCallableIndex(b,owner,newTypedIRRecursiveMethodFileIndex(p))!=nil{
  t.Fatal("actual nested callable frame did not require the independent unindexed source path")
 }
 calls:=0
 for _,block:=range owner.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op==IRCall&&i.Callee==method.Results[0]{call=i;calls++}
 }}
 if calls!=1{t.Fatal("actual nested method constructor has no sole invocation")}
 edge,e:=typedIRCheckedStaticCallableEdge(b,owner,call)
 if e!=nil||edge==nil||edge.target==nil||edge.sourceCall==nil{t.Fatal("actual legitimate unindexed closure method receipt missing",e)}
 sel,ok:=ast.Unparen(edge.sourceCall.Fun).(*ast.SelectorExpr)
 if !ok{t.Fatal("actual nested method selector source missing")}
 source,parent:=typedIRMethodSiteSourceOwner(b,owner,sel)
 ix:=newTypedIRBoundReceiverStaticCallableIndex(b,owner,source,parent,sel)
 if ix==nil||!typedIRBoundSampledReceiverSourceStorage(ix,edge.ref,method,methodAt){
  t.Fatal("actual independent nested source-frame receiver window missing")
 }
 sample,ok:=ix.producer(method.Inputs[0]);if !ok||sample.Op!=IRLoad||len(sample.Places)!=1{t.Fatal("actual nested receiver sample differs")}
 place:=sample.Places[0];original:=owner.Places[place]
 r,ok:=ast.Unparen(sel.X).(*ast.Ident)
 if !ok||source.Info.Uses[r]!=p.Symbols[original.Symbol].Object{t.Fatal("actual nested selected receiver object differs")}
 var other IRSymbolID
 for _,id:=range owner.Locals{if obj,ok:=p.Symbols[id].Object.(*types.Var);ok&&obj.Name()=="other"{if other!=0{t.Fatal("duplicate actual alternate nested receiver")};other=id}}
 if other==0||other==original.Symbol||p.Symbols[other].Type!=original.Type||original.Kind!=IRPlaceSymbol||original.Parent!=0||original.Base!=0||original.Index!=0{
  t.Fatal("actual nested alternate receiver type/place differs")
 }
 wrong:=original;wrong.Symbol=other
 owner.Places[place]=wrong
 restore:=func(){owner.Places[place]=original};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual nested same-type receiver substitution must remain verifier-valid",e)}
 if got,e:=typedIRCheckedStaticCallableEdge(b,owner,call);e==nil||got!=nil{
  t.Fatal("legacy unindexed actual nested method accepted wrong receiver object")
 }
 restore();if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual nested receiver restore failed",e)}
 if got,e:=typedIRCheckedStaticCallableEdge(b,owner,call);e!=nil||got==nil||got.target!=edge.target{
  t.Fatal("actual nested source method receipt not restored",e)
 }
}
