package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Two genuinely distinct checked direct source sites in different
// ordinary owners deliver their own samples of one exact method body
// to one private helper formal. Its formal/copy and terminal call
// receipts are common; the actual sampled callable values and caller
// effects are not. Nothing here runs the application.
func TestTypedIRRetainedFormalMultipleIncomingSource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-multiple-incoming-parity","main.go"))
 if e!=nil||len(raw)!=1120||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="da483794f99612512a00c88c808cba1f8f71b65e"{
  t.Fatal("different planned fresh multiple-incoming source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("actual main caller missing")}
 var wrapper,helper *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{
  switch f.Decl.Name.Name{case "fromOrdinary":wrapper=f;case "apply":helper=f}
 }}
 if wrapper==nil||helper==nil||wrapper==entry||helper==entry||wrapper==helper||len(wrapper.Params)!=2||len(helper.Params)!=3{
  t.Fatal("actual independent direct caller/helper frames differ")
 }
 fileIndex:=newTypedIRRecursiveMethodFileIndex(p)
 ix:=func(f *IRFunction)*typedIRStaticCallableIndex{t.Helper();index:=newTypedIRStaticCallableIndex(b,f,fileIndex)
  if index==nil{t.Fatal("actual checked source/physical frame missing")};return index}
 mainIndex,wrapperIndex:=ix(entry),ix(wrapper)
 slots:=func(f *IRFunction)map[string]IRSymbolID{
  t.Helper();out:=map[string]IRSymbolID{}
  for _,id:=range f.Locals{if o,ok:=p.Symbols[id].Object.(*types.Var);ok{
   if out[o.Name()]!=0{t.Fatal("duplicate actual local",o.Name())};out[o.Name()]=id
  }}
  return out
 }
 ms,ws:=slots(entry),slots(wrapper)
 for _,name:=range []string{"marks","rowsA","rowsB","ownerA","ownerB","root","copied","a","s1","pre","b","s2"}{
  if ms[name]==0{t.Fatal("actual independent main source local missing",name)}
 }
 if ws["root"]==0||ws["copied"]==0{t.Fatal("actual wrapper private callable locals missing")}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual independent no-literal roster differs")}
 methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(methods)!=4||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
  t.Fatal("actual distinct formation roots and once-only helper terminal effects differ",ok,len(methods),len(targets))
 }
 receipts:=map[*IRFunction]*typedIRRetainedLocalCallableReceipt{}
 for site,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||!receipt.method||receipt.owner==nil||receipt.target==nil||!targets[receipt.target]||
     receipt.formation!=(typedIRStaticCallablePosition{site.b,site.j})||methods[site]!=receipt.target||
     len(receipt.storage)!=2||len(receipt.calls)!=0||receipt.transfer==nil||receipt.transfer.group==nil||
     receipt.transfer.helper!=helper||receipt.transfer.argument!=1||receipt.transfer.formal!=helper.Params[1]||
     receipt.transfer.graph==nil||len(receipt.transfer.graph.storage)!=2||len(receipt.transfer.graph.calls)!=2||
     receipts[receipt.owner]!=nil{t.Fatal("actual original distinct callable origin and checked formal graph differ")}
  receipts[receipt.owner]=receipt
 }
 a,bReceipt:=receipts[wrapper],receipts[entry]
 if len(receipts)!=2||a==nil||bReceipt==nil||a.target!=bReceipt.target||a.slot==bReceipt.slot||
    a.transfer.group!=bReceipt.transfer.group||a.transfer.graph!=bReceipt.transfer.graph||
    a.transfer.sourceUse==bReceipt.transfer.sourceUse{
  t.Fatal("actual two samples must remain distinct but select one exact group and method target")
 }
 group:=a.transfer.group
 if group.helper!=helper||group.target!=a.target||group.argument!=1||group.formal!=helper.Params[1]||
    group.graph!=a.transfer.graph||len(group.incoming)!=2||len(group.lexical)!=2||
    group.graph.storage[0].slot!=group.formal||!group.graph.storage[0].formal||
    group.graph.storage[1].formal||group.graph.storage[1].from!=group.formal{
  t.Fatal("actual common independently checked formal and immutable local-copy group differs")
 }
 for k,pos:=range group.graph.calls{
  site:=typedIRParentRegionSite{helper,pos.block,pos.index}
  call:=helper.Blocks[pos.block].Instrs[pos.index]
  loadPos:=group.graph.loads[k];load:=helper.Blocks[loadPos.block].Instrs[loadPos.index]
  if methods[site]!=group.target||call.Op!=IRCall||call.Callee==0||
     load.Op!=IRLoad||len(load.Results)!=1||call.Callee!=load.Results[0]||len(call.Results)!=1{
   t.Fatal("actual helper terminal effect site missing or doubled")
  }
 }
 references:=0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Symbol!=helper.Symbol{continue}
  references++;site:=typedIRParentRegionSite{f,block.ID,j};edge:=group.incoming[site]
  if edge==nil||edge.caller!=f||edge.call!=(typedIRStaticCallablePosition{block.ID,j})||
     i.Op!=IRCall||i.Callee!=0||methods[site]!=nil{t.Fatal("unexpected or fabricated helper incoming effect")}
 }}}
 if references!=2{t.Fatal("actual complete physical helper reference count differs")}
 lexical:=group.frame.census.checkedUses(group.source,group.origin)
 if len(lexical)!=2{t.Fatal("actual exact original helper source use census differs")}
 for _,id:=range lexical{if !group.lexical[id]||group.source.Info.Uses[id]!=group.origin{t.Fatal("actual unowned lexical helper use")}}
 commonTick:=(*IRFunction)(nil)
 for _,row:=range []struct{
  receipt *typedIRRetainedLocalCallableReceipt
  index *typedIRStaticCallableIndex
  receiver,marks,root,copied IRSymbolID
  data [4]int64
 }{
  {a,wrapperIndex,wrapper.Params[0],wrapper.Params[1],ws["root"],ws["copied"],[4]int64{2,3,3,1}},
  {bReceipt,mainIndex,ms["ownerB"],ms["marks"],ms["root"],ms["copied"],[4]int64{4,2,2,5}},
 }{
  receipt,index:=row.receipt,row.index;edge:=receipt.transfer;owner:=receipt.owner
  if receipt.slot!=row.root||receipt.storage[1].slot!=row.copied||receipt.storage[1].from!=row.root{
   t.Fatal("actual independently copied sampled local differs")
  }
  form:=owner.Blocks[receipt.formation.block].Instrs[receipt.formation.index]
  if form.Op!=IRMethodRef||len(form.Inputs)!=1{t.Fatal("actual original bound receiver formation missing")}
  sampled,ok:=index.producer(form.Inputs[0])
  if !ok||sampled.Op!=IRLoad||len(sampled.Places)!=1||owner.Places[sampled.Places[0]].Symbol!=row.receiver{
   t.Fatal("actual distinct original sampled receiver object differs")
  }
  call:=owner.Blocks[edge.call.block].Instrs[edge.call.index];load:=owner.Blocks[edge.load.block].Instrs[edge.load.index]
  actual,ok:=typedIRRegionDirectTarget(b,owner,call)
  expr,source,yes:=func()(ast.Expr,*Package,bool){e,s,_,o:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,k:=e.(*ast.CallExpr);return k});return e,s,o}()
  if !ok||actual!=helper||!yes||source!=group.source||len(call.Inputs)!=3||len(call.Results)!=2||
     load.Op!=IRLoad||len(load.Results)!=1||len(load.Places)!=1||
     owner.Places[load.Places[0]].Symbol!=row.copied||call.Inputs[edge.argument]!=load.Results[0]||
     group.incoming[typedIRParentRegionSite{owner,edge.call.block,edge.call.index}]!=edge{
   t.Fatal("actual direct helper argument retains wrong copied sample/physical site")
  }
  ce:=expr.(*ast.CallExpr);id,ok:=ast.Unparen(ce.Fun).(*ast.Ident)
  if !ok||id!=edge.sourceUse||source.Info.Uses[id]!=group.origin{t.Fatal("actual distinct checked lexical call site differs")}
  for k,arg:=range []int{0,2}{
   tick,ok:=index.producer(call.Inputs[arg]);target,yes:=typedIRRegionDirectTarget(b,owner,tick)
   if !ok||!yes||target.Decl==nil||target.Decl.Name.Name!="tick"||len(tick.Inputs)!=3||len(tick.Results)!=1||
      tick.Span!=p.SpanNode(ce.Args[arg]){t.Fatal("actual noncommuting data operand differs")}
   if commonTick==nil{commonTick=target}else if commonTick!=target{t.Fatal("actual data effect target changed")}
   marks,ok:=index.producer(tick.Inputs[0])
   if !ok||marks.Op!=IRLoad||len(marks.Places)!=1||owner.Places[marks.Places[0]].Symbol!=row.marks{
    t.Fatal("actual original caller audit map differs")
   }
   for j:=0;j<2;j++{op,ok:=index.producer(tick.Inputs[j+1]);if !ok||op.Op!=IRConst||op.Constant==nil{t.Fatal("actual data effect constant missing")}
    n,ok:=constant.Int64Val(op.Constant);if !ok||n!=row.data[k*2+j]{t.Fatal("actual ordered data effect operand differs")}
   }
  }
  if !index.dominates(index.positions[call.Inputs[0]],edge.load)||!index.dominates(edge.load,index.positions[call.Inputs[2]])||
     !index.dominates(index.positions[call.Inputs[2]],edge.call){t.Fatal("actual argument effect order around distinct callable differs")}
 }
 // The ordinary wrapper receives the same actual caller map as the
 // second direct apply site; verify the real parent direct edge.
 wrapperCalls,workers,prints:=0,0,0
 for _,block:=range entry.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRCall&&op.Symbol==wrapper.Symbol{
   wrapperCalls++;target,ok:=typedIRRegionDirectTarget(b,entry,op)
   if !ok||target!=wrapper||len(op.Inputs)!=2||len(op.Results)!=2{t.Fatal("actual parent wrapper direct call differs")}
   marks,ok:=mainIndex.producer(op.Inputs[1]);if !ok||marks.Op!=IRLoad||len(marks.Places)!=1||
      entry.Places[marks.Places[0]].Symbol!=ms["marks"]{t.Fatal("actual same caller audit map not forwarded")}
  }
  if op.Op==IRGo{workers++;target:=p.Function(op.Symbol);if target==nil||target.Decl==nil||target.Decl.Name.Name!="worker"{t.Fatal("actual separate worker differs")}}
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("println"){prints++;if len(op.Inputs)!=14{t.Fatal("actual caller observation roster differs")}}
 }}
 if wrapperCalls!=1||workers!=1||prints!=1{t.Fatal("actual parent call/worker/observation roster differs")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(wrapper)||
    !plan.region.owns(helper)||!plan.region.owns(group.target)||plan.region.mixed[wrapper]||plan.region.mixed[helper]||
    !plan.region.mixed[entry]{t.Fatal("actual independent ordinary caller, common helper, target and mixed entry partition missing",e)}
 mainEdge:=bReceipt.transfer;call:=entry.Blocks[mainEdge.call.block].Instrs[mainEdge.call.index]
 if !plan.region.at(entry,mainEdge.call.block,mainEdge.call.index,call)||
    !plan.region.value(entry,call.Inputs[mainEdge.argument]){t.Fatal("actual mixed caller's own sampled value and direct transfer lost ordinary ownership")}
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_callable::Func<","crate::go_memory::Slice<i64>","crate::go_map::Map<i64, i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual ordinary multiple-incoming/shared-worker source emission missing",marker)}
 }
}

// Same visible signature is not concrete target identity, and one
// proved sampled root cannot account for another unowned incoming
// helper operand. These are independent actual checked Go shapes.
func TestTypedIRRetainedFormalMultipleIncomingBoundaries(t *testing.T){
 for _,row:=range []struct{name,source string;methodRoots int}{
  {"different-concrete-targets-same-signature",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func(t T) Mul(n int)int{t.V[0]*=n;return t.V[0]}
func apply(n int,f func(int)int)int{return f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){a:=T{V:[]int{2}};b:=T{V:[]int{3}};f:=a.Add;g:=f;x:=b.Mul;y:=x;out:=make(chan any,1);go worker(out);v:=apply(3,g);w:=apply(4,y);println(v,w,(<-out).(uint16))}
`,2},
  {"additional-unowned-named-origin",`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func plain(n int)int{return n}
func apply(n int,f func(int)int)int{return f(n)}
func worker(out chan any){out<-uint16(1)}
func main(){a:=T{V:[]int{2}};f:=a.Add;g:=f;out:=make(chan any,1);go worker(out);v:=apply(3,g);w:=apply(4,plain);println(v,w,(<-out).(uint16))}
`,1},
 }{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry);ix:=newTypedIRStaticCallableIndex(b,entry,newTypedIRRecursiveMethodFileIndex(p))
  if ix==nil{t.Fatal("actual independent checked source index missing")}
  refs:=0;targets:=map[*IRFunction]bool{};var visible types.Type;named:=false
  for _,bb:=range entry.Blocks[1:]{for _,i:=range bb.Instrs{
   if i.Op==IRMethodRef{
    target:=p.Function(i.Symbol);if target==nil||len(i.Results)!=1{t.Fatal("actual selected bound method shape missing")}
    targets[target]=true;actual:=typedIRMethodSiteValueType(p,entry,i.Results[0])
    if visible==nil{visible=actual}else if !types.Identical(visible,actual){t.Fatal("actual competing visible signatures differ")}
   }
   if i.Op==IRCall&&i.Callee==0{
    target,ok:=typedIRRegionDirectTarget(b,entry,i)
    if !ok||target.Decl==nil||target.Decl.Name.Name!="apply"{continue}
    refs++;if len(i.Inputs)!=2{t.Fatal("actual direct apply input shape missing")}
    op,ok:=ix.producer(i.Inputs[1]);if !ok{t.Fatal("actual real incoming callable producer missing")}
    if op.Op==IRFuncRef{named=true}else if op.Op!=IRLoad{t.Fatal("actual different incoming shape")}
   }
  }}
  if refs!=2||len(targets)!=row.methodRoots||named!=(row.methodRoots==1){t.Fatal("actual distinct incoming/target source roster differs")}
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil{t.Fatal("unrelated source inventory changed")}
  edges,actualTargets,accepted:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if accepted||edges!=nil||actualTargets!=nil{t.Fatal("unowned incoming site or different target acquired formal group authority")}
  if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("unproved group acquired ordinary region")}
 })}
}

func TestTypedIRRetainedFormalMultiIncomingRecursiveCallerRefused(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type T struct{V []int}
func(t T) Add(n int)int{t.V[0]+=n;return t.V[0]}
func apply(n int,f func(int)int)int{return f(n)}
func recur(t T,n int)int{
 f:=t.Add;copied:=f
 v:=apply(1,copied)
 if n>0{return v+recur(t,n-1)}
 return v
}
func worker(out chan any){out<-uint16(1)}
func main(){a:=T{V:[]int{2}};z:=T{V:[]int{3}};out:=make(chan any,1);go worker(out);v:=recur(a,1);f:=z.Add;copied:=f;w:=apply(2,copied);println(v,w,(<-out).(uint16))}
`)
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("actual separate literal inventory missing")}
 methods,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(methods)!=3||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
  t.Fatal("actual independently checked source incoming group must precede final recursion fence")
 }
 out:=map[*IRFunction][]*IRFunction{}
 selfFound:=false
 for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
  site:=typedIRParentRegionSite{f,bb.ID,j}
  if target:=methods[site];target!=nil{out[f]=append(out[f],target);continue}
  if i.Op!=IRCall||i.Callee!=0||i.Symbol==0||p.Symbols[i.Symbol].Kind!=IRSymbolFunc{continue}
  target,ok:=typedIRRegionDirectTarget(b,f,i)
  if !ok||target==nil{t.Fatal("actual direct recursive source target missing")}
  out[f]=append(out[f],target)
  if target==f&&f.Decl!=nil&&f.Decl.Name.Name=="recur"{selfFound=true}
 }}}
 if !selfFound||typedIRRetainedMultiFormalNonrecursive(p,out,closures){t.Fatal("actual recursive multi-incoming caller acquired cross-frame authority")}
 if prepareTypedIRParentRegion(p,q,true)!=nil{t.Fatal("actual recursive caller acquired final ordinary group ownership")}
}
