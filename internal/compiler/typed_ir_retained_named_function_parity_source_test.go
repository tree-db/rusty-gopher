package compiler

import (
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// Bind the distinct fresh maintained runtime witness to the actual
// named callable origins, complete ordinary partition and caller alias
// observations. Merely matching output via another path is insufficient.
func TestTypedIRRetainedNamedFunctionParitySource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling","ci","testdata","parent-retained-named-function-parity","main.go"))
 if err!=nil||len(raw)!=1059{t.Fatal("different fresh named function fixture",err)}
 git:=fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))
 if git!="5a3dd6a4b050e9aba5727238938f9eb54f7561bc"{t.Fatal("different actual named parity fixture")}
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,string(raw))
 edges,targets,ok:=typedIRRegionImmediateMethods(b)
 if !ok||len(edges)!=10||len(targets)!=4{t.Fatal("actual four named origins/six retained invocations missing",len(edges),len(targets))}
 plan,err:=prepareTypedIRSharedPointers(p,q)
 w:=requireTypedIRGlobalRegionRegression(t,p,q,plan,err,"audit")
 r:=w.r;entry:=p.Function(p.Entry);worker,helper:=w.fn("worker"),w.fn("helper")
 seed,audit:=w.globals["seed"],w.globals["audit"]
 if seed==0||audit==0||plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||r.globalSlot(seed)||
    !plan.workerGlobals.frozen.root(worker,seed)||r.owns(worker)||!r.owns(helper){
  t.Fatal("actual frozen worker seed and separate ordinary global/retained helper partition differs")
 }
 names:=map[*IRFunction]string{}
 sigs:=map[string]*types.Signature{}
 for target:=range targets{
  if target==nil||target.Decl==nil||target.Decl.Name==nil||target.Receiver!=0||target.Closure!=0||
     len(target.Captures)+len(target.CapturedCells)!=0||!r.owns(target){t.Fatal("actual named target not independently ordinary")}
  name:=target.Decl.Name.Name;sig:=directFamilySignature(p,target.Signature)
  if sig==nil||sigs[name]!=nil{t.Fatal("duplicate or missing actual named concrete signature",name)}
  names[target]=name;sigs[name]=sig
  if name=="add"||name=="multiply"||name=="conditional"{
   if !r.census.uses[target][audit]{t.Fatal("actual named target's ordinary global audit effect missing",name)}
  }
 }
 if sigs["add"]==nil||sigs["multiply"]==nil||sigs["conditional"]==nil||sigs["bump"]==nil||
    !types.Identical(sigs["add"],sigs["multiply"]){t.Fatal("actual distinct same-signature named target identities differ")}
 slotByName:=func(f *IRFunction,name string)IRSymbolID{
  t.Helper();var found IRSymbolID
  ids:=append(append([]IRSymbolID(nil),f.Params...),f.Locals...)
  for _,id:=range ids{if sy:=p.Symbols[id];sy.Object!=nil&&sy.Object.Name()==name{if found!=0{t.Fatal("duplicate actual checked local",name)};found=id}}
  if found==0{t.Fatal("actual checked local missing",name)}
  return found
 }
 rootOf:=func(f *IRFunction,id IRPlaceID)IRSymbolID{
  if id==0||int(id)>=len(f.Places){return 0}
  pl:=f.Places[id]
  if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return 0}
  return pl.Symbol
 }
 files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
 var entryIndex *typedIRStaticCallableIndex
 var entryFrame *typedIRRetainedMethodFrame
 expectedSlots:=map[string]string{"add":"plus","multiply":"times","conditional":"check","bump":"apply"}
 expectedCalls:=map[string]int{"add":2,"multiply":1,"conditional":1,"bump":2}
 actualCalls:=map[string]int{};formed:=map[string]bool{};discardAdd,conditionalCross,genericCalls:=0,0,0
 var mapCalls []typedIRStaticCallablePosition
 var helperCall typedIRStaticCallablePosition;helperCalls:=0
 callerMap:=slotByName(entry,"rows");callerData:=slotByName(entry,"data")
 for _,f:=range p.Functions{
  index:=newTypedIRStaticCallableIndex(b,f,files);frame:=newTypedIRRetainedMethodFrame(index,census)
  if f==entry{
   if index==nil||frame==nil{t.Fatal("actual entry retained source frame missing")}
   entryIndex=index;entryFrame=frame
  }
  for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   pos:=typedIRStaticCallablePosition{block.ID,j}
   if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&(r.owns(f)||r.at(f,block.ID,j,i)){t.Fatal("ordinary named callable captured actual worker transport")}
   if f==entry&&i.Op==IRCall&&i.Callee==0{
    if target,ok:=typedIRRegionDirectTarget(b,f,i);ok&&target==helper{
     helperCalls++;helperCall=pos
     if len(i.Inputs)!=1||!r.at(f,block.ID,j,i)||!r.value(f,i.Inputs[0]){t.Fatal("actual reference-bearing helper call lost ordinary carrier")}
     arg,yes:=index.producer(i.Inputs[0])
     if !yes||arg.Op!=IRLoad||len(arg.Places)!=1||rootOf(f,arg.Places[0])!=callerData{t.Fatal("actual helper did not receive caller slice")}
    }
   }
   if i.Op!=IRFuncRef{continue}
   if frame==nil||len(i.Results)!=1{t.Fatal("actual named source/SSA frame missing")}
   target,sites,pass:=frame.prove(i,pos)
   name:=names[target]
   site:=typedIRParentRegionSite{f,block.ID,j}
   if !pass||name==""||formed[name]||len(sites)!=1+expectedCalls[name]||edges[site]!=target{
    t.Fatal("actual separately certified named formation/call roster differs",name)
   }
   formed[name]=true
   slot:=slotByName(f,expectedSlots[name])
   use:=frame.inputUses[i.Results[0]]
   if len(use)!=1{t.Fatal("actual sole retained named storage missing")}
   store,yes:=frame.instruction(use[0])
   if !yes||store.Op!=IRStore||len(store.Places)!=1||rootOf(f,store.Places[0])!=slot{t.Fatal("actual retained named target stored to wrong local",name)}
   if name=="bump"{
    inst:=b.Graph.Instance(target.Instance)
    expr,_,_,yes:=index.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.IndexExpr);return ok})
    if !yes||expr==nil||f!=helper||inst==nil||len(inst.Args)!=1||!types.Identical(inst.Args[0],types.Typ[types.Int])||
       !r.owns(f){t.Fatal("actual explicit generic named instance/ordinary helper missing")}
   }else if f!=entry||!r.slot(f,slot)||!r.value(f,i.Results[0])||r.staticFunctionTarget(f,block.ID,j,i)!=target{
    t.Fatal("actual mixed named constructor/private slot not ordinary",name)
   }
   for _,callSite:=range sites[1:]{
    call:=f.Blocks[callSite.b].Instrs[callSite.j]
    cp:=typedIRStaticCallablePosition{callSite.b,callSite.j}
    callee,yes:=index.producer(call.Callee)
    if callSite.f!=f||edges[callSite]!=target||call.Op!=IRCall||!yes||callee.Op!=IRLoad||len(callee.Places)!=1||rootOf(f,callee.Places[0])!=slot||
       !frame.dominates(index.positions[call.Callee],cp){
     t.Fatal("actual retained named call differs from exact named slot/target",name)
    }
    actualCalls[name]++
    if f==entry{
     if r.staticFunctionTarget(f,callSite.b,callSite.j,call)!=target||r.immediateMethodTarget(f,callSite.b,callSite.j,call)!=nil||
        !r.value(f,call.Callee)||len(call.Inputs)!=2||!r.value(f,call.Inputs[0]){
      t.Fatal("actual retained named invocation/map argument lost ordinary representation",name)
     }
     arg,yes:=index.producer(call.Inputs[0])
     if !yes||arg.Op!=IRLoad||len(arg.Places)!=1||rootOf(f,arg.Places[0])!=callerMap{t.Fatal("actual retained named call does not sample caller map",name)}
     mapCalls=append(mapCalls,cp)
     if name=="add"&&len(call.Results)==0{discardAdd++}
     if name=="conditional"{
      expr,src,_,yes:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
      if !yes||src==nil||len(call.Results)!=0||index.positions[call.Callee].block==callSite.b{t.Fatal("actual discarded/cross-block named call missing")}
      c:=expr.(*ast.CallExpr)
      if _,ok:=c.Fun.(*ast.ParenExpr);!ok||len(c.Args)!=2{t.Fatal("actual parenthesized conditional call missing")}
      bin,ok:=c.Args[1].(*ast.BinaryExpr)
      if !ok||bin.Op!=token.LAND||src.Info.Types[bin.X].Value!=nil||src.Info.Types[bin.Y].Value!=nil{t.Fatal("actual conditional argument must be dynamic short circuit")}
      conditionalCross++
     }
    }else{
     if f!=helper||name!="bump"||len(call.Inputs)!=2||len(call.Results)!=1{t.Fatal("actual generic named helper reference argument/result missing")}
     arg,yes:=index.producer(call.Inputs[0])
     if !yes||arg.Op!=IRLoad||len(arg.Places)!=1||rootOf(f,arg.Places[0])!=slotByName(helper,"rows"){t.Fatal("generic retained call lost exact caller slice formal")}
     resultType:=typedIRMethodSiteValueType(p,f,call.Results[0])
     if resultType==nil||!types.Identical(resultType,sigs["bump"].Results().At(0).Type()){t.Fatal("actual generic retained returned slice type differs")}
     if _,ok:=resultType.Underlying().(*types.Slice);!ok{t.Fatal("actual reference-bearing returned slice missing")}
     genericCalls++
    }
   }
  }}
 }
 if entryIndex==nil||entryFrame==nil||len(formed)!=4||len(mapCalls)!=4||helperCalls!=1||discardAdd!=1||conditionalCross!=1||genericCalls!=2{
  t.Fatal("actual complete named source-call, discarded/cross-block, and helper roster differs")
 }
 for name,count:=range expectedCalls{if actualCalls[name]!=count{t.Fatal("actual named call count differs",name,actualCalls[name])}}
 // Each caller observation is an actual checked map/slice index read
 // after the calls that can mutate it, stored in its original local
 // and sampled by the exact println input.
 observations:=[]struct{name string;base IRSymbolID;kind IROp;index,printArg int;slice bool}{
  {"caller",callerMap,IRMapLookup,3,2,false},
  {"auditAfter",audit,IRMapLookup,1,3,false},
  {"first",callerData,IRLoad,0,5,true},
  {"second",callerData,IRLoad,1,6,true},
 }
 var print IRInstr;prints:=0
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("println"){prints++;print=i}}}
 if prints!=1||len(print.Inputs)!=8{t.Fatal("actual eight-observation println missing")}
 for _,obs:=range observations{
  slot:=slotByName(entry,obs.name);decls:=entryFrame.declarations[p.Symbols[slot].Object]
  if len(decls)!=1{t.Fatal("actual caller observation declaration missing",obs.name)}
  decl:=decls[0];expr,ok:=decl.Rhs[0].(*ast.IndexExpr)
  if !ok{t.Fatal("actual caller observation source is not index",obs.name)}
  id,ok:=expr.X.(*ast.Ident);lit,yes:=expr.Index.(*ast.BasicLit)
  if !ok||entryIndex.base.source.Info.Uses[id]!=p.Symbols[obs.base].Object||!yes||lit.Kind!=token.INT||lit.Value!=fmt.Sprint(obs.index){
   t.Fatal("actual caller observation base/index differs",obs.name)
  }
  var actual IRInstr;var storePos typedIRStaticCallablePosition;count:=0
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRStore||i.Span!=p.SpanNode(decl)||len(i.Places)!=1||len(i.Inputs)!=1||rootOf(entry,i.Places[0])!=slot{continue}
   count++;actual=i;storePos=typedIRStaticCallablePosition{block.ID,j}
  }}
  if count!=1||len(actual.Inputs)!=1{t.Fatal("actual caller observation initializing store missing",obs.name)}
  producer,ok:=entryIndex.producer(actual.Inputs[0])
  if !ok||producer.Op!=obs.kind||producer.Span!=p.SpanNode(expr)||len(producer.Places)!=1||!r.place(entry,producer.Places[0]){
   t.Fatal("actual ordinary caller map/slice observation producer differs",obs.name)
  }
  place:=entry.Places[producer.Places[0]];base,ok:=entryIndex.producer(place.Base)
  if place.Kind!=IRPlaceIndex||!ok||base.Op!=IRLoad||len(base.Places)!=1||rootOf(entry,base.Places[0])!=obs.base{
   t.Fatal("actual caller observation is not a load from its original map/slice",obs.name)
  }
  preceding:=mapCalls;if obs.slice{preceding=[]typedIRStaticCallablePosition{helperCall}}
  for _,cp:=range preceding{if !entryFrame.dominates(cp,storePos){t.Fatal("actual caller observation not after mutating calls",obs.name)}}
  printed,ok:=entryIndex.producer(print.Inputs[obs.printArg])
  if !ok||printed.Op!=IRLoad||len(printed.Places)!=1||rootOf(entry,printed.Places[0])!=slot{t.Fatal("actual println does not sample caller observation",obs.name)}
 }
 w.emit("crate::go_callable::Func<","crate::go_map::Map<","crate::go_memory::Slice<")
}
