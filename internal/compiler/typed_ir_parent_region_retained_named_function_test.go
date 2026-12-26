package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Fresh ordinary source controls reuse the immutable local callable
// storage and CFG proof for actual named functions, not a signature
// guess. No application execution or frozen old refusal test here.
func TestTypedIRParentRetainedNamedFunctionRegion(t *testing.T){
 rows:=[]struct{name,source string;positive bool;edges,targets,formations,calls int}{
  {"two-same-signature-named-targets-private-map",`package main
func add(rows map[int]int,n int)int{rows[1]+=n;return rows[1]}
func multiply(rows map[int]int,n int)int{rows[1]*=n;return rows[1]}
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};plus:=add;times:=multiply;out:=make(chan any,1);go worker(out);first:=plus(rows,4);second:=times(rows,2);third:=plus(rows,1);println(first,second,third,rows[1],(<-out).(uint16))}
`,true,5,2,2,3},
  {"ordinary-helper-explicit-generic-function-reference-bearing-result",`package main
func bump[T ~int](rows []T,n T)[]T{rows[1]+=n;return rows}
func compute(rows []int)int{apply:=(bump[int]);next:=apply(rows,3);next[0]=7;again:=apply(rows,1);return again[1]+next[0]}
func worker(out chan any){out<-uint16(6)}
func main(){rows:=[]int{2,5};out:=make(chan any,1);go worker(out);v:=compute(rows);println(v,rows[0],rows[1],(<-out).(uint16))}
`,true,3,1,1,2},
  {"named-target-parent-global-map-independent-frozen-worker",`package main
var seed int=11
var rows=map[int]int{2:4}
func touch(n int)int{rows[2]+=n;return rows[2]}
func worker(out chan any){out<-uint16(seed)}
func main(){apply:=touch;out:=make(chan any,1);go worker(out);first:=apply(3);second:=apply(4);println(first,second,rows[2],(<-out).(uint16))}
`,true,3,1,1,2},
  {"named-discarded-result-and-short-circuit-argument",`package main
func update(rows map[int]int,flag bool)int{if flag{rows[1]++};return rows[1]}
func worker(out chan any){out<-uint16(3)}
func main(){rows:=map[int]int{1:5};apply:=update;out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));a,b:=n>0,n<9;(apply)(rows,a&&b);println(rows[1])}
`,true,2,1,1,1},
  {"rebound-named-function-slot-held",`package main
func add(rows map[int]int,n int)int{rows[1]+=n;return rows[1]}
func multiply(rows map[int]int,n int)int{rows[1]*=n;return rows[1]}
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};op:=add;op=multiply;out:=make(chan any,1);go worker(out);println(op(rows,2),(<-out).(uint16))}
`,false,0,0,0,0},
  {"copied-named-function-slot-held",`package main
func add(rows map[int]int,n int)int{rows[1]+=n;return rows[1]}
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};op:=add;copyOp:=op;out:=make(chan any,1);go worker(out);println(copyOp(rows,2),(<-out).(uint16))}
`,false,0,0,0,0},
  {"named-function-argument-escape-held",`package main
func add(rows map[int]int,n int)int{rows[1]+=n;return rows[1]}
func invoke(op func(map[int]int,int)int,rows map[int]int)int{return op(rows,2)}
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};op:=add;out:=make(chan any,1);go worker(out);println(invoke(op,rows),(<-out).(uint16))}
`,false,0,0,0,0},
  {"same-visible-scalar-abi-target-also-reached-by-worker-held",`package main
func bump(n int)int{return n+3}
func worker(out chan any){out<-uint16(bump(4))}
func main(){rows:=map[int]int{1:3};op:=bump;out:=make(chan any,1);go worker(out);println(op(rows[1]),(<-out).(uint16))}
`,false,2,1,1,1},
  {"opaque-local-closure-remains-separate",`package main
func worker(out chan any){out<-uint16(8)}
func main(){rows:=map[int]int{1:3};op:=func(n int)int{rows[1]+=n;return rows[1]};out:=make(chan any,1);go worker(out);println(op(2),(<-out).(uint16))}
`,false,0,0,0,0},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  edges,targets,ok:=typedIRRegionImmediateMethods(b)
  if ok!=(row.edges!=0)||len(edges)!=row.edges||len(targets)!=row.targets{
   t.Fatal("actual complete named static callable effect/target roster differs",ok,len(edges),len(targets))
  }
  region:=prepareTypedIRParentRegion(p,q,true)
  files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
  formations,calls,physicalNamed,closures,generic,discardCross:=0,0,0,0,0,0
  names:=map[string]bool{}
  var namedSig *types.Signature
  for _,f:=range p.Functions{
   index:=newTypedIRStaticCallableIndex(b,f,files);frame:=newTypedIRRetainedMethodFrame(index,census)
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    site:=typedIRParentRegionSite{f,block.ID,j}
    if i.Op==IRMakeClosure{closures++}
    if i.Op==IRFuncRef{
     physicalNamed++
     if frame==nil||len(i.Results)!=1||!index.base.uses[i.Results[0]].forbidden{
      t.Fatal("actual stored named function constructor/source/SSA index differs")
     }
     target,actual,pass:=frame.prove(i,typedIRStaticCallablePosition{block.ID,j})
     if row.edges==0{
      if pass{t.Fatal("actual copied/rebound/escaped named callable unexpectedly yielded closed local receipt")}
      continue
     }
     if !pass||target==nil||target.Decl==nil||target.Decl.Name==nil||target.Receiver!=0||
        len(target.Captures)+len(target.CapturedCells)!=0||target.Closure!=0||edges[site]!=target||!targets[target]||len(actual)<2{
      t.Fatal("actual closed named callable did not bind exact original no-receiver target")
     }
     formations++;name:=target.Decl.Name.Name
     names[name]=true
     sig:=directFamilySignature(p,target.Signature)
     if sig==nil{t.Fatal("actual concrete named function signature missing")}
     if row.name=="two-same-signature-named-targets-private-map"{
      if namedSig==nil{namedSig=sig}else if !types.Identical(namedSig,sig){t.Fatal("distinct actual named targets must share the same visible signature")}
     }
     if row.name=="ordinary-helper-explicit-generic-function-reference-bearing-result"{
      inst:=b.Graph.Instance(target.Instance)
      expr,_,_,ok:=index.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.IndexExpr);return yes})
      if !ok||expr==nil||inst==nil||len(inst.Args)!=1||!types.Identical(inst.Args[0],types.Typ[types.Int])||
         target.Decl.Name.Name!="bump"||f.Decl==nil||f.Decl.Name.Name!="compute"||region==nil||!region.owns(f){
       t.Fatal("actual checked generic named target/ordinary helper ownership missing")
      }
      generic++
     }
     if row.positive{
      if !region.owns(target)||!region.owns(f)&&(!region.at(f,block.ID,j,i)||!region.value(f,i.Results[0])||region.staticFunctionTarget(f,block.ID,j,i)!=target||region.immediateMethodTarget(f,block.ID,j,i)!=nil){
       t.Fatal("actual named function formation or ordinary target ownership differs")
      }
     }else if region.owns(target)||region.staticFunctionTarget(f,block.ID,j,i)!=nil{t.Fatal("named target reached by actual worker gained ordinary callable authority")}
     for _,callSite:=range actual[1:]{
      call:=f.Blocks[callSite.b].Instrs[callSite.j]
      callee,yes:=index.producer(call.Callee)
      if callSite.f!=f||edges[callSite]!=target||call.Op!=IRCall||!yes||callee.Op!=IRLoad||len(callee.Places)!=1{
       t.Fatal("actual retained named call does not use its exact private local observed load")
      }
      use:=index.base.uses[call.Callee]
      if use.forbidden||use.calls!=1||!frame.dominates(index.positions[call.Callee],typedIRStaticCallablePosition{callSite.b,callSite.j}){
       t.Fatal("actual named local load is not unique sole dominating call use")
      }
      if direct,e:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,index);direct!=nil||e==nil{t.Fatal("old immediate-only receipt unexpectedly accepts retained load")}
      if row.positive&&!region.owns(f)&&(!region.value(f,call.Callee)||!region.at(f,callSite.b,callSite.j,call)||region.staticFunctionTarget(f,callSite.b,callSite.j,call)!=target||region.immediateMethodTarget(f,callSite.b,callSite.j,call)!=nil){
       t.Fatal("actual named local invocation did not retain exact ordinary target/storage cut")
      }
      if row.name=="two-same-signature-named-targets-private-map"{
       if len(call.Inputs)!=2{t.Fatal("actual private map formal missing")}
       actualType:=typedIRMethodSiteValueType(p,f,call.Inputs[0])
       if actualType==nil||!types.Identical(actualType,sig.Params().At(0).Type())||!region.value(f,call.Inputs[0]){
        t.Fatal("actual reference-bearing named call map argument escaped ordinary representation")
       }
       if _,ok:=actualType.Underlying().(*types.Map);!ok{t.Fatal("actual map formal required")}
      }
      if row.name=="named-discarded-result-and-short-circuit-argument"{
       if len(call.Results)!=0||sig.Results().Len()!=1||index.positions[call.Callee].block==callSite.b{
        t.Fatal("actual named discarded-result and cross-block callee load missing")
       }
       expr,src,_,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
       if !ok||src==nil{t.Fatal("actual named short-circuit source missing")}
       original:=expr.(*ast.CallExpr)
       if _,ok:=original.Fun.(*ast.ParenExpr);!ok||len(original.Args)!=2{t.Fatal("actual parenthesized named local invocation differs")}
       bin,ok:=original.Args[1].(*ast.BinaryExpr)
       if !ok||bin.Op!=token.LAND||src.Info.Types[bin.X].Value!=nil||src.Info.Types[bin.Y].Value!=nil{
        t.Fatal("actual named argument short-circuit operands not dynamic")
       }
       discardCross++
      }
      calls++
     }
    }
    if (i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv)&&(region.owns(f)||region.at(f,block.ID,j,i)){
     t.Fatal("ordinary named callable proof captured actual worker transport")
    }
   }}
  }
  if formations!=row.formations||calls!=row.calls{t.Fatal("actual retained named sampled-origin and call-site roster differs",formations,calls)}
  if row.name=="opaque-local-closure-remains-separate"{
   if closures==0{t.Fatal("actual separate local closure absent")}
  }else if physicalNamed==0{t.Fatal("actual named function formation absent")}
  if row.name=="two-same-signature-named-targets-private-map"&&(!names["add"]||!names["multiply"]||len(names)!=2){t.Fatal("same signature inferred wrong named target")}
  if row.name=="ordinary-helper-explicit-generic-function-reference-bearing-result"&&generic!=1{t.Fatal("actual generic named target evidence missing")}
  if row.name=="named-discarded-result-and-short-circuit-argument"&&discardCross!=1{t.Fatal("actual reused discarded/cross-block named proof missing")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if err==nil||plan!=nil||emitTypedIR(p,q)==nil{t.Fatal("unsupported or worker-visible named callable gained mixed carrier")}
   return
  }
  if region==nil||err!=nil||plan==nil||plan.region==nil||!plan.emptyInterface{t.Fatal("actual private named callable and independent shared worker plan missing",err)}
  if row.name=="named-target-parent-global-map-independent-frozen-worker"{
   var seed,rows IRSymbolID
   for _,sy:=range p.Symbols[1:]{if !sy.Global||sy.Object==nil{continue};switch sy.Object.Name(){case "seed":seed=sy.ID;case "rows":rows=sy.ID}}
   if seed==0||rows==0||!plan.region.globalSlot(rows)||plan.region.globalSlot(seed)||plan.workerGlobals==nil||
      !plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(rows){
    t.Fatal("actual named callable global map and independent frozen worker root partition differs")
   }
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary named function/shared worker emission missing "+marker)}
  }
 })}
}
