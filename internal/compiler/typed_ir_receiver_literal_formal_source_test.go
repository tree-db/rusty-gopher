package compiler

import (
 "crypto/sha1"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "testing"
)

// Actual ordinary concrete receiver helper with a separately checked
// no-environment first visible literal operand. The distinct planned
// runtime command is source checked here, not executed.
func TestTypedIRReceiverLiteralFormalParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-receiver-capturefree-literal-formal-parity","main.go"))
 if e!=nil||len(raw)!=525||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="77f0c5a1ee102356dd688a536ab24a59de59c015"{
  t.Fatal("different planned concrete receiver literal formal source",e)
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
    len(literal.Inputs)+len(literal.Places)!=0||len(literal.Results)!=1||len(call.Inputs)!=3||len(call.Results)!=2||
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
    !ix.dominates(ix.positions[method.Inputs[0]],methodAt){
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
 if err!=nil||actual==nil{t.Fatal("actual original callback type missing",err)}
 target,callbackSig,ok:=typedIRRetainedCapturefreeLiteralConstructor(frame,literal,literalAt,sourceLiteral,actual)
 if !ok||target==nil||callbackSig==nil||target.Receiver!=0||target.Closure!=literal.Closure||
    target.Body!=sourceLiteral.Body||len(target.Captures)+len(target.CapturedCells)!=0||
    !types.Identical(sig.Params().At(0).Type(),callbackSig){
  t.Fatal("actual independent no-environment callback constructor/body and visible formal type differ")
 }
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
 graph,ok:=hf.walkCallableStorage(formal,target,callbackSig,typedIRRetainedCapturefreeLiteralInvocation,nil)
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
  terminals[param]=at
 }
 if len(terminals)!=2||!hi.dominates(terminals[helper.Params[1]],terminals[helper.Params[2]]){
  t.Fatal("actual receiver helper terminal order differs")
 }
 tx:=&typedIRRetainedFormalTransferIndex{bindings:b}
 site:=typedIRParentRegionSite{entry,methodAt.block,methodAt.index}
 if !tx.actualReference(helper,site)||len(tx.references[helper.Symbol])!=1||
    len(census.checkedUses(source,origin))!=1{
  t.Fatal("actual complete private receiver helper reference roster differs")
 }
 // Actual terminal callback materializes and returns the original
 // slice input after its independently checked same-place update.
 defs:=map[IRValueID]IRInstr{}
 for _,block:=range target.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{
  if _,dup:=defs[v];dup{t.Fatal("actual duplicate original literal producer")};defs[v]=i
 }}}
 stores,returns:=0,0
 for _,block:=range target.Blocks[1:]{
  for _,i:=range block.Instrs{if i.Op==IRStore&&len(i.Places)==1&&target.Places[i.Places[0]].Kind==IRPlaceIndex{
   place:=target.Places[i.Places[0]];base:=defs[place.Base];index:=defs[place.Index]
   if base.Op!=IRLoad||len(base.Places)!=1||!whole(target,base.Places[0],target.Params[0])||
      index.Op!=IRConst||index.Constant==nil||len(i.Inputs)!=1{t.Fatal("actual callback original data parameter place differs")}
   n,ok:=constant.Int64Val(index.Constant);if !ok||n!=0{t.Fatal("actual callback index differs")}
   sum:=defs[i.Inputs[0]]
   if sum.Op!=IRBinary||sum.Token!=token.ADD||len(sum.Inputs)!=2{t.Fatal("actual callback original data addition missing")}
   left,right:=defs[sum.Inputs[0]],defs[sum.Inputs[1]]
   if left.Op!=IRLoad||len(left.Places)!=1||left.Places[0]!=i.Places[0]||right.Op!=IRLoad||
      len(right.Places)!=1||!whole(target,right.Places[0],target.Params[1]){t.Fatal("actual callback original same-place old value and scalar differ")}
   stores++
  }}
  if block.Term.Kind==IRReturn{
   returns++;if block.Term.UseResultSlots||len(block.Term.Inputs)!=1{t.Fatal("actual original callback alias return missing")}
   ret:=defs[block.Term.Inputs[0]]
   if ret.Op!=IRLoad||len(ret.Places)!=1||!whole(target,ret.Places[0],target.Params[0]){t.Fatal("actual callback returned different data header")}
  }
 }
 if stores!=1||returns!=1{t.Fatal("actual original callback effect/return roster differs")}
 // The true concrete receiver helper is an ordinary method effect,
 // distinct from the actual callback constructor and its terminals.
 inspect:=func(){
  t.Helper()
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil||len(closures.directLiteralFormals)!=1||len(closures.retained)!=0||
     len(closures.targets)!=1||!closures.targets[target]||len(closures.edges)!=3||len(closures.invocations)!=2{
   t.Fatal("actual separate receiver helper literal source receipt missing")
  }
  receipt:=closures.directLiteralFormals[target]
  if receipt==nil||receipt.owner!=entry||receipt.target!=target||receipt.formation!=literalAt||
     receipt.transfer==nil||len(receipt.sites)!=3{t.Fatal("actual separate literal formation source receipt differs")}
  edge:=receipt.transfer
  methodSite:=typedIRParentRegionSite{entry,methodAt.block,methodAt.index}
  literalSite:=typedIRParentRegionSite{entry,literalAt.block,literalAt.index}
  callSite:=typedIRParentRegionSite{entry,invoke.block,invoke.index}
  if !edge.directLiteral||!edge.helperMethod||edge.caller!=entry||edge.helper!=helper||
     edge.reference!=methodAt||edge.load!=literalAt||edge.call!=invoke||edge.argument!=0||edge.formal!=id||
     edge.group==nil||!edge.group.helperMethod||len(edge.group.incoming)!=1||
     edge.group.incoming[methodSite]!=edge||edge.group.incoming[callSite]!=nil||
     edge.graph==nil||len(edge.graph.storage)!=2||len(edge.graph.calls)!=2||
     receipt.sites[0]!=literalSite||closures.edges[literalSite]!=target||closures.invocations[literalSite]!=nil||
     closures.edges[methodSite]!=nil||closures.edges[callSite]!=nil{
   t.Fatal("actual helper formation reference/call and literal first operand were conflated")
  }
  for k,pos:=range edge.graph.calls{
   site:=typedIRParentRegionSite{helper,pos.block,pos.index}
   if receipt.sites[k+1]!=site||closures.edges[site]!=target||closures.invocations[site]!=target{t.Fatal("actual selected original callback terminal source effect differs")}
  }
  methods,targets,good:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !good||len(methods)!=2||len(targets)!=1||!targets[helper]||
     methods[methodSite]!=helper||methods[callSite]!=helper||methods[literalSite]!=nil{
   t.Fatal("actual independent concrete receiver helper source effect roster differs")
  }
  region:=prepareTypedIRParentRegion(p,q,true)
  if region==nil||!region.mixed[entry]||!region.owns(target)||!region.owns(helper)||region.owns(worker)||
     !region.at(entry,methodAt.block,methodAt.index,method)||!region.value(entry,method.Results[0])||
     !region.value(entry,method.Inputs[0])||region.immediateMethodTarget(entry,methodAt.block,methodAt.index,method)!=helper||
     !region.at(entry,invoke.block,invoke.index,call)||region.immediateMethodTarget(entry,invoke.block,invoke.index,call)!=helper||
     !region.at(entry,literalAt.block,literalAt.index,literal)||!region.value(entry,literal.Results[0])||
     region.immediateClosureTarget(entry,literalAt.block,literalAt.index,literal)!=target{
   t.Fatal("actual independent method receiver/callback/helper terminal ordinary region differs")
  }
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual independent ordinary/shared mixed representation missing",e)}
  if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary concrete receiver/literal and independent worker emission missing",marker)}
  }
 }
 inspect()
 // A distinct actually initialized same-type pointer is not the
 // original checked receiver source. Preserve the real receiver SSA
 // producer/type/span and subsequent literal/method call; change only
 // its physical whole storage identity, verify-valid refusal/restore.
 other:=local(entry,"other");root:=local(entry,"r")
 if p.Symbols[other].Type!=p.Symbols[root].Type||other==root{t.Fatal("actual same-type alternate receiver controls differ")}
 receiverAt:=ix.positions[method.Inputs[0]]
 initialized:=false
 for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op==IRStore&&len(i.Places)==1&&whole(entry,i.Places[0],other){
   if initialized||!ix.dominates(typedIRStaticCallablePosition{block.ID,j},receiverAt){t.Fatal("actual alternate receiver is not earlier initialized")}
   initialized=true
  }
 }}
 if !initialized||len(receiver.Places)!=1{t.Fatal("actual alternate receiver mutation controls missing")}
 place:=receiver.Places[0];old:=entry.Places[place];wrong:=old;wrong.Symbol=other
 entry.Places[place]=wrong
 restore:=func(){entry.Places[place]=old};defer restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual wrong same-type receiver must remain verifier-valid",e)}
 if closures,ok:=prepareTypedIRRegionImmediateClosures(b);ok||closures!=nil{t.Fatal("wrong actual receiver acquired checked literal formal method authority")}
 restore()
 if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual original receiver source did not restore",e)}
 inspect()
}

// Keep adjacent real source shapes outside the first independently
// checked concrete receiver helper/first no-environment literal cut.
func TestTypedIRReceiverLiteralFormalBoundaries(t *testing.T){
 for _,row:=range []struct{name,source string;worker bool}{
  {"later-visible-literal",`package main
type Runner struct{rows []int}
func(r *Runner) apply(n int,f func([]int,int)[]int)[]int{return f(r.rows,n)}
func worker(out chan any){out<-uint16(1)}
func main(){r:=&Runner{rows:[]int{4}};out:=make(chan any,1);go worker(out);println(r.apply(3,func(v []int,d int)[]int{v[0]+=d;return v})[0],(<-out).(uint16))}
`,false},
  {"captured-direct-literal",`package main
type Runner struct{rows []int}
func(r *Runner) apply(f func([]int)[]int)[]int{return f(r.rows)}
func worker(out chan any){out<-uint16(1)}
func main(){r:=&Runner{rows:[]int{4}};delta:=2;out:=make(chan any,1);go worker(out);println(r.apply(func(v []int)[]int{v[0]+=delta;return v})[0],(<-out).(uint16))}
`,false},
  {"extra-method-helper-reference",`package main
type Runner struct{rows []int}
func(r *Runner) apply(f func([]int)[]int)[]int{return f(r.rows)}
func named(v []int)[]int{v[0]+=3;return v}
func worker(out chan any){out<-uint16(1)}
func main(){r:=&Runner{rows:[]int{4}};out:=make(chan any,1);go worker(out);a:=r.apply(func(v []int)[]int{v[0]++;return v});b:=r.apply(named);println(a[0],b[0],(<-out).(uint16))}
`,false},
  {"worker-method-callback-stays-independent",`package main
type Runner struct{rows []int}
func(r *Runner) apply(f func([]int)[]int)[]int{return f(r.rows)}
func worker(out chan any){r:=&Runner{rows:[]int{4}};out<-uint16(r.apply(func(v []int)[]int{v[0]++;return v})[0])}
func main(){m:=map[int]int{1:2};out:=make(chan any,1);go worker(out);m[1]++;println(m[1],(<-out).(uint16))}
`,true},
 }{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if row.name=="captured-direct-literal"{
   // This unchanged original case is now within the exact new
   // private direct captured MethodVal-helper scope. Prove its one
   // actual owner cell, genuine foreign terminal and final ordinary
   // cut, rather than weakening the adjacent refusals.
   entry:=p.Function(p.Entry)
   if !ok||closures==nil||entry==nil||len(closures.directLiteralFormals)!=1||len(closures.captureOwners)!=1{
    t.Fatal("actual newly supported private capture source receipt missing")
   }
   for target,receipt:=range closures.directLiteralFormals{
    if target==nil||receipt==nil||!receipt.captured||receipt.owner!=entry||receipt.target!=target||
       receipt.transfer==nil||!receipt.transfer.capturedLiteral||!receipt.transfer.helperMethod||
       len(receipt.sites)!=2||len(target.Captures)!=1||!closures.capturesTarget(target)||
       !closures.exactCapturedFormalTerminal(receipt.sites[1],target){
     t.Fatal("actual exact new captured receiver helper/formal terminal receipt differs")
    }
    slot:=target.Captures[0]
    object,ok:=p.Symbols[slot].Object.(*types.Var)
    if !ok||object==nil||object.Name()!="delta"||b.locals[entry.Instance][object]!=slot||
       closures.captureOwners[slot]!=entry{t.Fatal("actual selected original local capture cell differs")}
    r:=prepareTypedIRParentRegion(p,q,true)
    if r==nil||!r.owns(target)||!r.owns(receipt.transfer.helper)||r.mixed[receipt.transfer.helper]||
       r.ordinaryCaptureCount(entry)!=1||!r.ordinaryCaptureSlot(entry,slot){
     t.Fatal("actual new private captured receiver helper did not survive ordinary ownership")
    }
    plan,err:=prepareTypedIRSharedPointers(p,q)
    if err!=nil||plan==nil||plan.region==nil||!plan.region.ordinaryCaptureSlot(entry,slot){t.Fatal("actual new private captured receiver carrier missing",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   }
   return
  }
  if row.worker{
   if !ok||closures==nil||len(closures.directLiteralFormals)!=1{t.Fatal("actual independent worker method/literal source receipt missing")}
   for _,receipt:=range closures.directLiteralFormals{if receipt==nil||receipt.owner==p.Function(p.Entry)||receipt.transfer==nil||!receipt.transfer.helperMethod{t.Fatal("actual worker source helper/target differs")}}
   methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if !ok||len(methods)!=2||len(targets)!=1{t.Fatal("actual worker method source effect roster differs")}
  }else if ok||closures!=nil{t.Fatal("unproved adjacent receiver helper literal source unexpectedly certified")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved or worker receiver helper gained ordinary parent region")}
  if plan,_:=prepareTypedIRSharedPointers(p,q);plan!=nil&&plan.region!=nil{t.Fatal("unproved or worker receiver helper gained mixed ordinary carrier")}
 })}
}
