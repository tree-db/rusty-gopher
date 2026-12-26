package compiler

import (
 "go/ast"
 "strings"
 "testing"
)

func TestTypedIRParentDynamicLocalNonnilReceiver(t *testing.T){
 rows:=[]struct{name,source string;positive,top bool;concrete int}{
  {"assigned-in-both-branches-private-local-interface",`package main
type Strategy interface{ Eval(int)int }
type Ledger struct{ Values map[int]int }
func(l Ledger) Eval(k int)int{l.Values[k]++;return l.Values[k]}
type Queue struct{ Values []int }
func(q Queue) Eval(k int)int{q.Values[1]+=k;return q.Values[1]}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));var v Strategy;if n%2==0{v=Ledger{Values:map[int]int{n:3}}}else{v=Queue{Values:[]int{1,4}}};println(v.Eval(n))}
`,true,false,2},
  {"declaration-reentry-both-loop-branches-assign",`package main
type Strategy interface{ Eval(int)int }
type Left int
func(l Left) Eval(k int)int{return int(l)+k}
type Right struct{ Values []int }
func(r Right) Eval(k int)int{return r.Values[0]+k}
func worker(out chan any){out<-uint16(5)}
func main(){out:=make(chan any,1);go worker(out);total:=0;for i:=0;i<2;i++{var v Strategy;if i%2==0{v=Left(3)}else{v=Right{Values:[]int{7}}};total+=v.Eval(i)};println(total,(<-out).(uint16))}
`,true,false,2},
  {"missing-else-keeps-possible-nil",`package main
type Strategy interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));var v Strategy;if n>0{v=Mark(3)};println(v.Eval(n))}
`,false,false,1},
  {"loop-declaration-resets-on-unassigned-path",`package main
type Strategy interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);total:=0;for i:=0;i<2;i++{var v Strategy;if i==0{v=Mark(3)};total+=v.Eval(i)};println(total,(<-out).(uint16))}
`,false,false,1},
  {"nil-overwrite-after-definite-local-assignment-held",`package main
type Strategy interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));var v Strategy=Mark(3);if n>0{v=nil};println(v.Eval(n))}
`,false,false,1},
  {"actual-address-alias-of-local-interface-slot-held",`package main
type Strategy interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func worker(out chan any){out<-uint16(6)}
func main(){out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16));var v Strategy=Mark(3);alias:=&v;if n>0{*alias=Mark(7)};println(v.Eval(n))}
`,false,true,1},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  entry:=p.Function(p.Entry)
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("actual may-tag graph missing")}
  local:=newTypedIRRegionLocalNonnil(b,o);if local==nil{t.Fatal("actual local receiver must-proof missing")}
  keys:=map[typedIRMethodID]typedIRMethodIdentity{};for _,key:=range q.methods{keys[key.ID]=key}
  calls:=0
  r:=prepareTypedIRParentRegion(p,q,true)
  for _,block:=range entry.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Op!=IRCallInterface{continue}
   calls++
   node:=o.node(entry,i.Inputs[0]);origin:=o.rows[node]
   if origin==nil||origin.top!=row.top{t.Fatal("actual original may-tag row top differs")}
   possible:=o.possible(node)
   if possible==nil||!possible[0]||len(possible)!=row.concrete+1{t.Fatal("actual original may-tag set must include nil and all expected concrete tags",possible)}
   prod:=o.producer[node]
   if prod.Op!=IRLoad||len(prod.Places)!=1||entry.Places[prod.Places[0]].Kind!=IRPlaceSymbol{t.Fatal("actual receiver not a local whole-slot load")}
   expr,src,_,ok:=typedIRWorkerLocalSource(b,entry,i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
   if !ok||src==nil{t.Fatal("missing actual source call")}
   call:=expr.(*ast.CallExpr);sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{t.Fatal("missing actual source selector")}
   if row.name=="nil-overwrite-after-definite-local-assignment-held"{
    slot:=entry.Places[prod.Places[0]].Symbol
    loads,ok:=local.slotLoads(entry,slot)
    if !ok||loads[i.Inputs[0]]{t.Fatal("valid local slot must not certify post-nil-overwrite load")}
    reachable,ok:=typedIRStaticCallableReach(entry,0);if !ok{t.Fatal("actual CFG reachability missing")}
    var nonnil,nilStores []typedIRStaticCallablePosition
    var loadSite typedIRStaticCallablePosition
    for _,bb:=range entry.Blocks[1:]{for pos,op:=range bb.Instrs{
     if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==i.Inputs[0]{loadSite=typedIRStaticCallablePosition{bb.ID,pos}}
     if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1||!reachable[bb.ID]{continue}
     place:=entry.Places[op.Places[0]]
     if place.Kind!=IRPlaceSymbol||place.Symbol!=slot{continue}
     value:=o.rows[o.node(entry,op.Inputs[0])]
     if value==nil||value.top||len(value.tags)!=1{continue}
     site:=typedIRStaticCallablePosition{bb.ID,pos}
     if value.tags[0]{nilStores=append(nilStores,site)}else{nonnil=append(nonnil,site)}
    }}
    if loadSite.block==0||!reachable[loadSite.block]||len(nonnil)==0||len(nilStores)==0{t.Fatal("actual reachable concrete/nil stores and receiver load missing")}
    // Distinguish a later may-nil store from any declaration's initial
    // zero: the exact concrete store dominates the nil overwrite, and
    // the overwrite has a real CFG path to the sampled receiver load.
    reachesLoad:=func(site typedIRStaticCallablePosition)bool{
     if site.block==loadSite.block&&site.index<loadSite.index{return true}
     todo:=append([]IRBlockID(nil),entry.Blocks[site.block].Term.Targets...)
     seen:=map[IRBlockID]bool{}
     for len(todo)>0{
      id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
      if id==loadSite.block{return true}
      if seen[id]{continue};seen[id]=true
      if id==0||int(id)>=len(entry.Blocks){return false}
      todo=append(todo,entry.Blocks[id].Term.Targets...)
     }
     return false
    }
    overwrite:=false
    for _,initial:=range nonnil{for _,late:=range nilStores{
     if typedIRStaticCallableDominates(entry,initial,late)&&reachesLoad(late){overwrite=true}
    }}
    if !overwrite{t.Fatal("actual reachable nil overwrite after prior concrete assignment not exercised")}
   }
   if local.receiver(entry,src,sel.X,i.Inputs[0],prod)!=row.positive{t.Fatal("actual local must-nonnil path proof differs")}
   key,tags,ok:=typedIRRegionDynamicCall(b,q,o,local,entry,i,keys)
   if ok!=row.positive{t.Fatal("actual dynamic receiver grant differs after must-proof",ok)}
   if row.positive{
    if key==0||tags[0]||len(tags)!=row.concrete||!origin.tags[0]{t.Fatal("must proof removed concrete tags or mutated original may-tag row")}
    for tag:=range origin.tags{if tag!=0&&!tags[tag]{t.Fatal("must proof dropped actual possible concrete tag",tag)}}
    if r==nil||!r.dynamicCall(entry,block.ID,j,i)||!r.value(entry,i.Inputs[0])||
       !r.slot(entry,entry.Places[prod.Places[0]].Symbol)||!r.place(entry,prod.Places[0]){
     t.Fatal("actual checked local receiver storage not independently ordinary")
    }
   }
  }}
  if calls!=1{t.Fatal("actual direct local receiver call count differs",calls)}
  methods,ok:=prepareTypedIRRegionDynamicEffects(b,q)
  if ok!=row.positive{t.Fatal("actual complete dynamic target effect proof differs")}
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if !row.positive{
   if r!=nil||err==nil||plan!=nil{t.Fatal("nil/alias local interface crossed ordinary cut")}
   if err=emitTypedIR(p,q);err==nil{t.Fatal("held dynamic receiver emitted")}
   return
  }
  if methods==nil||len(methods.targets)!=row.concrete||r==nil||err!=nil||plan==nil||plan.region==nil{t.Fatal("actual finite local dynamic strategies plus independent worker lost",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  rs:=string(p.Compiler.files["src/go/program.rs"])
  if strings.Count(rs,".method::<")<row.concrete||!strings.Contains(rs,".bind_method::<")||!strings.Contains(rs,"std::thread::spawn(move ||"){
   t.Fatal("actual dynamic local receiver and independent worker emission missing")
  }
 })}
}
