package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// A complete checked demanded adapter registration remains an
// ownership edge even when no invocation can dispatch to its concrete
// tag. The actual invocation-only recursion fence distinguishes that
// case from a real dynamic callback, without changing target/worker
// ownership or the checked ordinary source graph.
func TestTypedIRRetainedMultiFormalInvocationVersusOwnership(t *testing.T){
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
   sites:=map[typedIRParentRegionSite][]*IRFunction{}
   callback,transfers,worker:=0,0,0
   for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
    site:=typedIRParentRegionSite{f,block.ID,j}
    if targets:=dynamic.edges[site];len(targets)!=0{
     if len(targets)!=1{t.Fatal("actual distinct finite demanded/dispatch target is not unique")}
     target:=targets[0]
     sites[site]=targets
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
     sites[site]=[]*IRFunction{target}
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
     sites[site]=[]*IRFunction{target}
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
   if typedIRRetainedMultiFormalInvocationsNonrecursive(p,sites,closures)==dispatchA{
    t.Fatal("actual checked site-roster invocation recursion fence differs from independently constructed graph")
   }
   // Observe the actual region planner separately from the outer
   // shared-carrier validation, whose own failure is not evidence
   // for this source recursion boundary.
   region:=prepareTypedIRParentRegion(p,q,true)
   plan,e:=prepareTypedIRSharedPointers(p,q)
   if dispatchA{
    if region!=nil||plan!=nil&&plan.region!=nil{t.Fatal("actual true dynamic invocation recursion unexpectedly admitted by region planner")}
    return // genuine adjacent recursive source is never executed
   }
   if region==nil||e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(wrapper)||
      !plan.region.owns(helper)||!plan.region.owns(group.target)||!plan.region.owns(adapterA)||!plan.region.owns(adapterB){
    t.Fatal("actual ordinary owner graph and both demanded adapters must survive the invocation-only recursion fence",e)
   }
   for site,targets:=range dynamic.edges{
    op:=site.f.Blocks[site.b].Instrs[site.j]
    if op.Op==IRBox{
     // Whole ordinary owners use the ordinary emitter directly;
     // only mixed frames carry individual ordinary site receipts.
     if len(targets)!=1||!plan.region.owns(targets[0])||
        !(site.f==wrapper&&plan.region.owns(wrapper)&&!plan.region.mixed[wrapper]||
          site.f==entry&&plan.region.mixed[entry]&&plan.region.at(entry,site.b,site.j,op)){
      t.Fatal("actual demanded box whole-owner/mixed-site ownership was lost")
     }
    }
    if op.Op==IRCallInterface&&(len(targets)!=1||targets[0]!=adapterB||!plan.region.dynamicCall(site.f,site.b,site.j,op)){
     t.Fatal("actual finite ordinary invocation target changed")
    }
   }
   if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
   rs:=string(p.Compiler.files["src/go/program.rs"])
   if !strings.Contains(rs,"crate::go_interface::BoxBuilder::<")||!strings.Contains(rs,".bind_method::<")||
      !strings.Contains(rs,"crate::go_callable::Func<")||!strings.Contains(rs,"crate::go_shared_empty_interface::SharedInterface"){
    t.Fatal("actual ordinary demanded adapter registration, dynamic dispatch and separate callable/worker emission missing")
   }
  })
 }
}

// The independently planned fresh positive command has two distinct
// ordinary sampled callers, an actual demanded but never invoked
// map-owning adapter callback, a different actual finite dispatch and
// a separate worker. This verifies source/ownership/emission only.
func TestTypedIRRetainedNoninvokingAdapterPlannedParitySource(t *testing.T){
 raw,e:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/parent-immutable-callable-noninvoking-adapter-parity","main.go"))
 if e!=nil||len(raw)!=1526||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="56c8d38e35e8abb41182deeb492ed9e24e272f20"{
  t.Fatal("different planned fresh noninvoking adapter source",e)
 }
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 entry:=p.Function(p.Entry)
 var wrapper,helper *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{
  switch f.Decl.Name.Name{case "fromOrdinary":wrapper=f;case "apply":helper=f}
 }}
 if entry==nil||wrapper==nil||helper==nil{t.Fatal("actual independent ordinary caller/helper frames missing")}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{t.Fatal("actual closure source inventory missing")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 if !ok||len(edges)!=4||len(targets)!=1||len(closures.retainedMethodCopies)!=2{
  t.Fatal("actual distinct sampled roots/common helper terminal edges missing",ok,len(edges),len(targets))
 }
 callers:=map[*IRFunction]bool{}
 var group *typedIRRetainedFormalTransferGroup
 for _,receipt:=range closures.retainedMethodCopies{
  if receipt==nil||receipt.owner!=entry&&receipt.owner!=wrapper||callers[receipt.owner]||
     receipt.transfer==nil||receipt.transfer.group==nil||receipt.transfer.helper!=helper||
     receipt.transfer.argument!=1||receipt.transfer.group.graph==nil||len(receipt.transfer.group.graph.calls)!=2{t.Fatal("actual sampled caller or common helper graph differs")}
  if group!=nil&&group!=receipt.transfer.group{t.Fatal("actual distinct samples no longer share one exact helper graph")}
  group=receipt.transfer.group;callers[receipt.owner]=true
 }
 if group==nil||len(group.incoming)!=2||!callers[entry]||!callers[wrapper]{t.Fatal("actual complete incoming roster differs")}
 dynamic,ok:=prepareTypedIRRegionDynamicEffects(b,q)
 origins:=prepareTypedIRParentDynamicOrigins(p,q)
 if !ok||dynamic==nil||origins==nil||len(dynamic.targets)!=2{t.Fatal("actual demanded/finite adapter origins missing")}
 var dormant,active *IRFunction
 scope:=p.SourcePackage(1).Type.Scope()
 for f:=range dynamic.targets{
  if f==nil||f.Receiver==0||f.Decl==nil||f.Decl.Name.Name!="Current"{t.Fatal("actual checked Current adapter identity differs")}
  actual:=typedIRMethodSiteType(p,p.Symbols[f.Receiver].Type)
  if types.Identical(actual,scope.Lookup("Dormant").Type()){dormant=f}else if types.Identical(actual,scope.Lookup("Active").Type()){active=f}
 }
 if dormant==nil||active==nil||dormant==active{t.Fatal("actual demanded/active concrete adapters differ")}
 plan,e:=prepareTypedIRSharedPointers(p,q)
 if e!=nil||plan==nil||plan.region==nil||!plan.emptyInterface||!plan.region.owns(wrapper)||
    !plan.region.owns(helper)||!plan.region.owns(group.target)||!plan.region.owns(dormant)||!plan.region.owns(active){
  t.Fatal("actual independently ordinary owners/adapter targets and shared worker split missing",e)
 }
 registrations,dispatches,callback:=0,0,0
 for site,targets:=range dynamic.edges{
  i:=site.f.Blocks[site.b].Instrs[site.j]
  if len(targets)!=1{t.Fatal("actual exact demanded/invoked adapter target not singleton")}
  if i.Op==IRBox{
   if !(site.f==wrapper&&targets[0]==dormant&&plan.region.owns(wrapper)&&!plan.region.mixed[wrapper]||
        site.f==entry&&targets[0]==active&&plan.region.mixed[entry]&&plan.region.at(entry,site.b,site.j,i)){
    t.Fatal("actual independent adapter registration whole-owner/mixed-site ownership differs")
   }
   registrations++
  }else if i.Op==IRCallInterface{
   if site.f!=entry||targets[0]!=active||!plan.region.dynamicCall(site.f,site.b,site.j,i){
    t.Fatal("dormant registration borrowed an actual invocation or active finite dispatch differs")
   };dispatches++
  }else{t.Fatal("unknown actual dynamic effect site")}
 }
 for _,block:=range dormant.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCall||i.Symbol==0||i.Callee!=0{continue}
  target,ok:=typedIRRegionDirectTarget(b,dormant,i)
  if ok&&target==wrapper{callback++}
 }}
 if registrations!=2||dispatches!=1||callback!=1{t.Fatal("actual demanded callback vs finite invocation source roster differs")}
 if e:=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
 rs:=string(p.Compiler.files["src/go/program.rs"])
 for _,marker:=range []string{"crate::go_interface::BoxBuilder::<",".bind_method::<","crate::go_callable::Func<",
  "crate::go_map::Map<i64, i64>","crate::go_memory::Slice<i64>","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
  if !strings.Contains(rs,marker){t.Fatal("actual independent planned ordinary dynamic/callable/shared source marker missing",marker)}
 }
}
