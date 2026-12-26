package compiler

import (
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Fresh source-only controls for actual direct method-value transfer.
// No function signature substitutes for a concrete sampled origin and
// no whole private formal proof can authorize worker or opaque effects.
func TestTypedIRParentComputedCallableFormalRegion(t *testing.T){
 rows:=[]struct{name,source string;formal,positive bool;samples,calls,physicalConstructors int}{
  {"two-distinct-receiver-samples-same-concrete-target",`package main
type Counter struct{ Cells map[int]int; Bias int }
func(c Counter) Step(n int)int{ c.Cells[1]+=n+c.Bias;return c.Cells[1] }
func apply(action func(int)int,x,y int)int{first:=action(x);second:=action(y);return first+second}
func worker(out chan any){out<-uint16(9)}
func main(){left:=Counter{Cells:map[int]int{1:2},Bias:1};right:=Counter{Cells:map[int]int{1:5},Bias:3};out:=make(chan any,1);go worker(out);a:=apply(left.Step,2,4);b:=apply(right.Step,3,1);println(a,b,left.Cells[1],right.Cells[1],(<-out).(uint16))}
`,true,true,2,2,2},
  {"ordinary-whole-helper-reference-result-and-formal-calls",`package main
type Buffer struct{ Values []int }
func(b Buffer) Change(n int)[]int{b.Values[1]+=n;return b.Values}
func apply(action func(int)[]int,n int)[]int{first:=action(n);first[0]=8;second:=action(2);return second}
func drive(b Buffer,n int)[]int{return apply(b.Change,n)}
func worker(out chan any){out<-uint16(7)}
func main(){rows:=[]int{1,4};out:=make(chan any,1);go worker(out);next:=drive(Buffer{Values:rows},3);next[0]++;println(rows[0],rows[1],next[0],(<-out).(uint16))}
`,true,true,1,2,1},
  {"different-concrete-target-despite-identical-signature-held",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func(c Counter) Scale(n int)int{c.Cells[1]*=n;return c.Cells[1]}
func apply(action func(int)int,n int)int{return action(n)}
func worker(out chan any){out<-uint16(8)}
func main(){c:=Counter{Cells:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(c.Add,2),apply(c.Scale,3),(<-out).(uint16))}
`,false,false,0,0,2},
  {"unknown-incoming-stored-callable-remains-held",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func apply(action func(int)int,n int)int{return action(n)}
func worker(out chan any){out<-uint16(8)}
func main(){c:=Counter{Cells:map[int]int{1:2}};saved:=c.Add;out:=make(chan any,1);go worker(out);println(apply(c.Add,2),apply(saved,3),(<-out).(uint16))}
`,false,false,0,0,2},
  {"rebound-formal-even-same-value-remains-held",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func apply(action func(int)int,n int)int{action=action;return action(n)}
func worker(out chan any){out<-uint16(8)}
func main(){c:=Counter{Cells:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(c.Add,2),(<-out).(uint16))}
`,false,false,0,0,1},
  {"callable-formal-forwarded-to-another-frame-held",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func relay(action func(int)int,n int)int{return action(n)}
func apply(action func(int)int,n int)int{return relay(action,n)}
func worker(out chan any){out<-uint16(8)}
func main(){c:=Counter{Cells:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(c.Add,2),(<-out).(uint16))}
`,false,false,0,0,1},
  {"same-target-incoming-worker-helper-must-not-gain-ordinary-abi",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func apply(action func(int)int,n int)int{ first:=action(n);second:=action(1);return first+second }
func worker(out chan any){c:=Counter{Cells:map[int]int{1:3}};out<-uint16(apply(c.Add,2))}
func main(){c:=Counter{Cells:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(c.Add,2),(<-out).(uint16))}
`,true,false,2,2,2},
  {"two-function-formals-remain-held",`package main
type Counter struct{ Cells map[int]int }
func(c Counter) Add(n int)int{c.Cells[1]+=n;return c.Cells[1]}
func apply(left,right func(int)int,n int)int{return left(n)+right(n)}
func worker(out chan any){out<-uint16(8)}
func main(){c:=Counter{Cells:map[int]int{1:2}};out:=make(chan any,1);go worker(out);println(apply(c.Add,c.Add,2),(<-out).(uint16))}
`,false,false,0,0,2},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry)
  if entry==nil{t.Fatal("actual entry missing")}
  evidence:=&typedIRRegionMethodEvidence{}
  edges,targets,ok:=evidence.resolve(b)
  again,other,pass:=evidence.resolve(b)
  if ok!=pass||len(again)!=len(edges)||len(other)!=len(targets){t.Fatal("same immutable transaction evidence differs")}
  for site,target:=range edges{if again[site]!=target||!other[target]{t.Fatal("same transaction actual method effect differs")}}
  if ok!=row.formal{t.Fatal("actual computed callable source proof outcome differs",ok)}
  formal:=evidence.formal
  if row.formal{
   if formal==nil||len(formal.helpers)!=1||len(formal.targets)!=1||len(targets)!=1||
      len(edges)!=row.samples+row.calls||len(formal.edges)!=len(edges)||len(formal.required)!=2*(row.samples+row.calls){
    t.Fatal("actual complete independent constructor/transfer/formal-load/call effect roster differs")
   }
  }else if formal!=nil||edges!=nil||targets!=nil{t.Fatal("failed computed formal proof leaked partial authority")}
  r:=prepareTypedIRParentRegion(p,q,true)
  files:=newTypedIRRecursiveMethodFileIndex(p);census:=newTypedIRRetainedMethodCensus(p)
  indices:=map[*IRFunction]*typedIRStaticCallableIndex{}
  frames:=map[*IRFunction]*typedIRRetainedMethodFrame{}
  for _,f:=range p.Functions{ix:=newTypedIRStaticCallableIndex(b,f,files);indices[f]=ix;frames[f]=newTypedIRRetainedMethodFrame(ix,census)}
  constructors,transferred,indirect,loads,transport:=0,0,0,0,0
  methodTargets:=map[*IRFunction]bool{}
  actualCallers:=map[*IRFunction]bool{}
  receiverSamples:=map[types.Object]bool{}
  var methodSig *types.Signature
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
   site:=typedIRParentRegionSite{f,block.ID,j}
   if i.Op==IRMethodRef{
    constructors++
    ix,frame:=indices[f],frames[f]
    if ix==nil||frame==nil{t.Fatal("actual source/physical method frame missing")}
    target,sig,e:=typedIRWorkerLocalMethodWithLookups(b,f,i,ix.base.sourceLookup,ix.base.resultLookup)
    if e!=nil||target==nil||sig==nil{t.Fatal("actual distinct concrete method receipt missing",e)}
    methodTargets[target]=true
    if methodSig==nil{methodSig=sig}else if !types.Identical(methodSig,sig){t.Fatal("actual chosen test constructors must share visible signature")}
    if row.formal{
     sample,ok:=proveTypedIRRegionCallableFormalSample(b,frame,i,typedIRStaticCallablePosition{block.ID,j})
     if !ok||sample.target!=target||formal.edges[site]!=target||edges[site]!=target||
        formal.required[site]!=target||formal.required[sample.transfer]!=sample.helper||
        formal.helpers[sample.helper]==0||edges[sample.transfer]!=nil{
      t.Fatal("actual method argument transfer is not the checked original target; direct helper must remain real separate call")
     }
     expr,src,_,ok:=ix.base.sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.SelectorExpr);return yes})
     if !ok||src==nil{t.Fatal("actual checked original source sample missing")}
     sel:=expr.(*ast.SelectorExpr)
     if ident,yes:=ast.Unparen(sel.X).(*ast.Ident);yes{ob:=src.Info.Uses[ident];if ob!=nil{receiverSamples[ob]=true}}
     if row.positive&&(!r.owns(target)||!r.owns(f)&&(!r.at(f,block.ID,j,i)||
        !r.value(f,i.Results[0])||r.immediateMethodTarget(f,block.ID,j,i)!=target)){
      t.Fatal("actual original concrete receiver sample escaped ordinary cut")
     }
    }
   }
   if row.formal&&formal.required[site]!=nil{
    target:=formal.required[site]
    if row.positive&&(!r.owns(target)||!r.owns(f)&&!r.at(f,block.ID,j,i)){t.Fatal("required actual formal site lost independently ordinary carrier")}
    switch i.Op{
    case IRMethodRef: // counted above
    case IRCall:
     if i.Callee==0{
      if p.Function(i.Symbol)!=target||formal.helpers[target]==0||edges[site]!=nil{t.Fatal("actual direct transfer target/effect mismatch")}
      transferred++;actualCallers[f]=true
     }else{
      if formal.edges[site]!=target||edges[site]!=target||target.Receiver==0||formal.helpers[f]==0{
       t.Fatal("actual formal indirect invocation did not resolve the concrete original target")
      }
      indirect++
     }
    case IRLoad:
     if formal.helpers[f]==0||formal.helpers[f]!=f.Places[i.Places[0]].Symbol||target!=f||edges[site]!=nil{
      t.Fatal("actual whole formal read must not be a fake method effect")
     }
     loads++
    default:t.Fatal("unexpected required actual formal effect")
    }
   }
   if i.Op==IRGo||i.Op==IRChanSend||i.Op==IRChanRecv{
    transport++
    if r.owns(f)||r.at(f,block.ID,j,i){t.Fatal("actual formal proof acquired independent worker transport")}
   }
  }}}
  if constructors!=row.physicalConstructors||transport==0{t.Fatal("actual source constructor/worker roster mismatch")}
  if row.formal&&(transferred!=row.samples||indirect!=row.calls||loads!=row.calls||len(methodTargets)!=1){t.Fatal("actual complete formal transfer/load/call proof mismatch")}
  if row.name=="two-distinct-receiver-samples-same-concrete-target"&&len(receiverSamples)!=2{t.Fatal("actual independently sampled receivers not distinguished")}
  if row.name=="ordinary-whole-helper-reference-result-and-formal-calls"{
   if len(actualCallers)!=1||actualCallers[entry]{t.Fatal("actual transfer must be inside independently ordinary helper")}
   for f:=range actualCallers{if !r.owns(f){t.Fatal("actual nested caller not ordinary")}}
  }
  if row.name=="different-concrete-target-despite-identical-signature-held"&&len(methodTargets)!=2{t.Fatal("actual different concrete targets with same signature missing")}
  if row.name=="same-target-incoming-worker-helper-must-not-gain-ordinary-abi"&&len(actualCallers)!=2{t.Fatal("actual independent worker incoming edge missing")}
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if e==nil||plan!=nil||r!=nil||emitTypedIR(p,q)==nil{t.Fatal("unproved or worker-visible callable formal gained mixed ordinary carrier")}
   return
  }
  if r==nil||plan==nil||plan.region==nil||e!=nil||!plan.emptyInterface{t.Fatal("actual independent ordinary helper and shared worker split missing",e)}
  for helper,slot:=range formal.helpers{
   if !plan.region.owns(helper)||slot==0||!r.owns(helper){t.Fatal("actual independently ordinary whole helper formal ABI missing")}
  }
  if e=emitTypedIR(p,q);e!=nil{t.Fatal(e)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  for _,marker:=range []string{"crate::go_callable::Func<","crate::go_shared_empty_interface::SharedInterface","std::thread::spawn(move ||"}{
   if !strings.Contains(rs,marker){t.Fatal("actual ordinary callable formal/shared transport emission missing "+marker)}
  }
 })}
}
