package compiler

import (
 "go/types"
 "testing"
)

// The complete ordinary ownership graph includes demanded adapter
// registration even when no dynamic invocation chooses that concrete
// tag. Observe the existing conservative multi-incoming recursion
// boundary independently from the actual checked invocation graph.
// This source-only diagnostic is not a permanent refusal test or a
// new region/adapter authority.
func TestTypedIRRetainedMultiFormalInvocationVersusOwnershipBaseline(t *testing.T){
 for _,dispatchA:=range []bool{false,true}{
  name,boxedUse:="adapter-registration-only","_ = Strategy(A{N:7})"
  if dispatchA{name,boxedUse="actual-dispatch-cycle","extra = Strategy(A{N:7}).Current()"}
  t.Run(name,func(t *testing.T){
   p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Strategy interface { Current() int }
type A struct{ N int }
type B struct{ N int }
type Ledger struct{ Rows []int }
func (l Ledger) Add(n int) int { l.Rows[0]+=n;return l.Rows[0] }
func apply(n int, f func(int) int) int{return f(n)}
func (a A) Current() int {
 return fromOrdinary(Ledger{Rows:[]int{a.N}}, 2)
}
func (b B) Current() int{return b.N}
func fromOrdinary(owner Ledger, n int) int {
 extra:=0
 `+boxedUse+`
 root:=owner.Add
 copied:=root
 return apply(n,copied)+extra
}
func worker(out chan any){out<-uint16(5)}
func main(){
 out:=make(chan any,1);go worker(out)
 first:=fromOrdinary(Ledger{Rows:[]int{3}},4)
 owner:=Ledger{Rows:[]int{8}}
 root:=owner.Add
 copied:=root
 second:=apply(6,copied)
 println(first,second,Strategy(B{N:9}).Current(),(<-out).(uint16))
}
`)
   entry:=p.Function(p.Entry)
   var wrapper,helper *IRFunction
   for _,f:=range p.Functions{
    if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
    switch f.Decl.Name.Name{case "fromOrdinary":wrapper=f;case "apply":helper=f}
   }
   if entry==nil||wrapper==nil||helper==nil{t.Fatal("actual distinct main/wrapper/private helper frames differ")}
   closures,ok:=prepareTypedIRRegionImmediateClosures(b)
   if !ok||closures==nil||len(closures.targets)!=0{t.Fatal("actual no-literal source roster differs")}
   methods,methodTargets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
   if !ok||len(methods)!=3||len(methodTargets)!=1||len(closures.retainedMethodCopies)!=2{
    t.Fatal("actual independently checked multi-incoming method and terminal source receipts differ",ok,len(methods),len(methodTargets))
   }
   var group *typedIRRetainedFormalTransferGroup
   callers:=map[*IRFunction]bool{}
   for _,receipt:=range closures.retainedMethodCopies{
    if receipt==nil||receipt.target==nil||!methodTargets[receipt.target]||!receipt.method||len(receipt.storage)!=2||
       receipt.transfer==nil||receipt.transfer.helper!=helper||receipt.transfer.argument!=1||
       receipt.transfer.group==nil||receipt.transfer.group.graph==nil||len(receipt.transfer.group.graph.calls)!=1||
       receipt.owner!=entry&&receipt.owner!=wrapper||callers[receipt.owner]{
     t.Fatal("actual distinct independently sampled root and common helper/formal target differ")
    }
    if group!=nil&&group!=receipt.transfer.group{t.Fatal("actual common multi-incoming group differs")}
    group=receipt.transfer.group;callers[receipt.owner]=true
   }
   if group==nil||len(group.incoming)!=2||len(callers)!=2||!callers[entry]||!callers[wrapper]{
    t.Fatal("actual complete distinct incoming source census differs")
   }
   // Resolve actual demanded adapter metadata separately from the
   // concrete finite tags at every real interface invocation.
   origins:=prepareTypedIRParentDynamicOrigins(p,q)
   if origins==nil{t.Fatal("actual dynamic origin planner unavailable before adapter target proof")}
   dynamic,ok:=prepareTypedIRRegionDynamicEffects(b,q)
   if !ok||dynamic==nil{
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
     if op.Op==IRCallInterface&&len(op.Inputs)>0{
      node:=origins.node(f,op.Inputs[0]);row:=origins.rows[node]
      t.Log("actual pre-effect interface receiver origins",f.Symbol,op.Inputs[0],origins.possible(node),"has row",row!=nil)
     }
    }}}
    t.Fatal("actual existing dynamic adapter/effect planner unavailable after origins")
   }
   if len(dynamic.targets)!=2{t.Fatal("actual demanded adapter target roster count differs",len(dynamic.targets))}
   src:=p.SourcePackage(1)
   a,bType:=src.Type.Scope().Lookup("A"),src.Type.Scope().Lookup("B")
   if a==nil||bType==nil{t.Fatal("actual distinct checked concrete types missing")}
   var adapterA,adapterB *IRFunction
   for f:=range dynamic.targets{
    if f==nil||f.Decl==nil||f.Decl.Name==nil||f.Decl.Name.Name!="Current"||f.Receiver==0{
     t.Fatal("actual demanded adapter method identity differs")
    }
    want:=typedIRMethodSiteType(p,p.Symbols[f.Receiver].Type)
    if types.Identical(want,a.Type()){adapterA=f}else if types.Identical(want,bType.Type()){adapterB=f}else{t.Fatal("actual unexpected concrete adapter receiver type")}
   }
   if adapterA==nil||adapterB==nil||adapterA==adapterB{t.Fatal("actual demanded concrete adapter alternatives missing")}
   keys:=map[typedIRMethodID]typedIRMethodIdentity{}
   var demanded typedIRMethodID
   for _,key:=range q.methods{
    keys[key.ID]=key
    if q.demanded[key.ID]{
     if demanded!=0||key.IDName!="Current"{t.Fatal("actual exact interface demand differs")};demanded=key.ID
    }
   }
   if demanded==0{t.Fatal("actual checked Current method demand missing")}
   boxA,boxB,invokeA,invokeB:=0,0,0,0
   ownership:=map[*IRFunction][]*IRFunction{}
   invocation:=map[*IRFunction][]*IRFunction{}
   callback,transfers,worker:=0,0,0
   for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
    site:=typedIRParentRegionSite{f,block.ID,j}
    if targets:=dynamic.edges[site];len(targets)!=0{
     if len(targets)!=1{t.Fatal("actual distinct finite demanded/dispatch target is not unique")}
     target:=targets[0]
     ownership[f]=append(ownership[f],target)
     switch op.Op{
     case IRBox:
      if len(op.Results)!=1||len(op.Inputs)!=1{t.Fatal("actual concrete box shape differs")}
      tag:=origins.concreteBoxes[origins.node(f,op.Results[0])]
      descriptor:=origins.boxed[tag]
      if descriptor==nil{t.Fatal("actual canonical concrete box origin missing")}
      if f==wrapper&&target==adapterA&&types.Identical(descriptor.Go,a.Type()){boxA++}else if f==entry&&target==adapterB&&types.Identical(descriptor.Go,bType.Type()){boxB++}else{t.Fatal("actual different concrete demanded box target")}
     case IRCallInterface:
      key,tags,ok:=typedIRRegionDynamicCall(b,q,origins,f,op,keys)
      if !ok||key!=demanded||len(tags)!=1||tags[0]{t.Fatal("actual checked singleton invocation target tags differ")}
      for tag:=range tags{
       descriptor:=origins.boxed[tag]
       if descriptor==nil{t.Fatal("actual canonical receiver tag missing")}
       if f==wrapper&&target==adapterA&&types.Identical(descriptor.Go,a.Type()){invokeA++}else if f==entry&&target==adapterB&&types.Identical(descriptor.Go,bType.Type()){invokeB++}else{t.Fatal("actual unexpected real dispatch receiver/target")}
      }
      invocation[f]=append(invocation[f],target)
     default:t.Fatal("unknown actual ordinary dynamic effect site")
     }
     continue
    }
    if target:=methods[site];target!=nil{
     if target!=group.target{t.Fatal("actual retained target changed across site")}
     ownership[f]=append(ownership[f],target)
     if op.Op==IRCall{invocation[f]=append(invocation[f],target)}else if op.Op!=IRMethodRef{t.Fatal("unknown checked retained site")}
     continue
    }
    switch op.Op{
    case IRGo:
     if f!=entry||op.Symbol==0||p.Function(op.Symbol)==nil||p.Function(op.Symbol).Decl==nil||p.Function(op.Symbol).Decl.Name.Name!="worker"{
      t.Fatal("actual independent shared worker differs")
     };worker++
    case IRCall:
     if op.Callee!=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){t.Fatal("unowned actual invocation")}
     if p.Symbols[op.Symbol].Kind==IRSymbolBuiltin{continue}
     target,ok:=typedIRRegionDirectTarget(b,f,op)
     if !ok||target==nil{t.Fatal("actual checked direct generated target missing")}
     ownership[f]=append(ownership[f],target);invocation[f]=append(invocation[f],target)
     if f==adapterA&&target==wrapper{callback++}
     if target==helper{if !callers[f]{t.Fatal("unowned actual direct incoming helper")};transfers++}
    case IRCallInterface,IRMethodRef,IRMakeClosure,IRFuncRef,IRGoIndirect,IRGoMethod,IRGoClosure,IRDefer:
     t.Fatal("unowned actual callable site")
    }
   }}}
   actualA:=0;if dispatchA{actualA=1}
   if boxA!=1||boxB!=1||invokeB!=1||invokeA!=actualA||callback!=1||transfers!=2||worker!=1{
    t.Fatal("actual independent checked ownership/invocation/worker roster differs",boxA,boxB,invokeA,invokeB,callback,transfers,worker)
   }
   if typedIRRetainedMultiFormalNonrecursive(p,ownership,closures){t.Fatal("actual old checked ownership graph did not retain adapter callback cycle")}
   if typedIRRetainedMultiFormalNonrecursive(p,invocation,closures)==dispatchA{
    t.Fatal("actual checked invocation-only SCC does not discriminate real dynamic recursion from registration")
   }
   plan,_:=prepareTypedIRSharedPointers(p,q)
   if plan!=nil&&plan.region!=nil{t.Fatal("actual existing ordinary multi-incoming boundary unexpectedly admitted ownership cycle")}
   // Observe existing refusal and two exact checked graph rosters
   // separately; no execution, alternative region or unique proof
   // of downstream reason is claimed here.
  })
 }
}
