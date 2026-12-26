package compiler

import (
 "testing"
)

// Test-only exact previous whole-program query, kept independent of the
// indexed census. Each actual frame/symbol pair and deliberately
// malformed ownership row must agree before the CFG proof is consulted.
func typedIRRegionLocalNonnilLinearOwnership(p *IRProgram,f *IRFunction,id IRSymbolID)bool{
 if p==nil||f==nil||id==0{return false}
 localCount:=0
 for _,other:=range p.Functions{
  if other==nil{return false}
  if other.Receiver==id{return false}
  for _,ids:=range [][]IRSymbolID{other.Params,other.Results,other.Captures,other.CapturedCells}{for _,slot:=range ids{if slot==id{return false}}}
  for _,slot:=range other.Locals{if slot==id{if other!=f{return false};localCount++}}
  if other!=f{
   for _,pl:=range other.Places{if pl.Symbol==id{return false}}
   for _,block:=range other.Blocks{for _,i:=range block.Instrs{if i.Symbol==id{return false}}}
  }
 }
 return localCount==1
}

func TestTypedIRRegionLocalNonnilOwnershipCensusEquivalence(t *testing.T){
 p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,`package main
type Strategy interface{ Eval(int)int }
type Left int
func(l Left) Eval(k int)int{return int(l)+k}
type Right struct{ Items []int }
func(r Right) Eval(k int)int{return r.Items[0]+k}
func worker(out chan any){sample:=uint16(6);out<-sample}
func main(){
 out:=make(chan any,1);go worker(out);n:=int((<-out).(uint16))
 var first Strategy=Left(n)
 var second Strategy=Right{Items:[]int{n}}
 println(first.Eval(2),second.Eval(3))
}
`)
 o:=prepareTypedIRParentDynamicOrigins(p,q)
 local:=newTypedIRRegionLocalNonnil(b,o)
 if local==nil||local.ownershipBuilt||local.ownership!=nil{t.Fatal("ownership census unexpectedly global or eager")}
 entry:=p.Function(p.Entry)
 var worker *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil&&f.Decl.Name.Name=="worker"{worker=f}}
 if worker==nil{t.Fatal("actual other worker frame missing")}
 var first,second IRSymbolID
 for _,id:=range entry.Locals{sy:=p.Symbols[id];if sy.Object==nil{continue};switch sy.Object.Name(){case "first":first=id;case "second":second=id}}
 if first==0||second==0||first==second{t.Fatal("actual two distinct local receiver slots missing")}
 seen:=map[IRSymbolID]bool{}
 for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCallInterface{continue}
  prod:=o.producer[o.node(entry,i.Inputs[0])]
  if prod.Op!=IRLoad||len(prod.Places)!=1{t.Fatal("actual local receiver producer missing")}
  id:=entry.Places[prod.Places[0]].Symbol
  if (id!=first&&id!=second)||seen[id]{t.Fatal("actual two distinct receiver loads differ")}
  seen[id]=true
 }}
 if len(seen)!=2{t.Fatal("actual two local receiver calls missing")}
 l1,ok:=local.slotLoads(entry,first)
 if !ok||len(l1)==0||!local.ownershipBuilt||local.ownership==nil{t.Fatal("actual first slot proof/census missing")}
 census:=local.ownership
 l2,ok:=local.slotLoads(entry,second)
 if !ok||len(l2)==0||local.ownership!=census{t.Fatal("second slot did not reuse exact immutable census")}
 for _,f:=range p.Functions{for _,s:=range p.Symbols[1:]{
  if census.allows(p,f,s.ID)!=typedIRRegionLocalNonnilLinearOwnership(p,f,s.ID){t.Fatal("indexed ownership differs from old complete query",s.ID)}
 }}
 if census.allows(&IRProgram{},entry,first){t.Fatal("ownership index lent to unrelated program")}

 // A fresh census after each deliberately malformed ownership change
 // must reproduce the exact old rejection. Restore before any further
 // source/IR proof; the live transaction is never mutated/reused.
 reject:=func(label string){
  t.Helper()
  fresh:=newTypedIRRegionLocalNonnil(b,o)
  if fresh==nil{t.Fatal("missing fresh proof transaction")}
  result:=prepareTypedIRRegionLocalNonnilOwnership(p)
  if result==nil||result.allows(p,entry,first)||typedIRRegionLocalNonnilLinearOwnership(p,entry,first){
   t.Fatal("actual malformed ownership not rejected",label)
  }
  if loads,ok:=fresh.slotLoads(entry,first);ok||loads!=nil{t.Fatal("malformed ownership reached per-slot CFG",label)}
 }
 oldLocals:=worker.Locals
 worker.Locals=append(append([]IRSymbolID(nil),oldLocals...),first)
 reject("duplicate other-frame local")
 worker.Locals=oldLocals
 ownLocals:=entry.Locals
 entry.Locals=append(append([]IRSymbolID(nil),ownLocals...),first)
 reject("duplicate own-frame local")
 entry.Locals=ownLocals
 oldParams:=worker.Params
 worker.Params=append(append([]IRSymbolID(nil),oldParams...),first)
 reject("formal parameter is not local receiver storage")
 worker.Params=oldParams
 oldReceiver:=worker.Receiver
 worker.Receiver=first
 reject("other receiver is not local receiver storage")
 worker.Receiver=oldReceiver
 placeSeen:=false
 for j:=range worker.Places{
  if worker.Places[j].Symbol==0{continue}
  old:=worker.Places[j].Symbol
  worker.Places[j].Symbol=first
  reject("physical other-frame place")
  worker.Places[j].Symbol=old
  placeSeen=true;break
 }
 instrSeen:=false
 for block:=range worker.Blocks{
  for j:=range worker.Blocks[block].Instrs{
   i:=&worker.Blocks[block].Instrs[j]
   if i.Symbol==0{continue}
   old:=i.Symbol;i.Symbol=first
   reject("physical other-frame instruction")
   i.Symbol=old;instrSeen=true;break
  }
  if instrSeen{break}
 }
 if !placeSeen||!instrSeen{t.Fatal("actual other-frame places/instructions missing")}
 functions:=p.Functions
 p.Functions=append(append([]*IRFunction(nil),functions...),nil)
 if prepareTypedIRRegionLocalNonnilOwnership(p)!=nil||typedIRRegionLocalNonnilLinearOwnership(p,entry,first){
  t.Fatal("missing physical frame admitted")
 }
 p.Functions=functions
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("original checked program not restored",err)}
 restored:=newTypedIRRegionLocalNonnil(b,o)
 if _,ok:=restored.slotLoads(entry,first);!ok{t.Fatal("restored first local proof lost")}
 if _,ok:=restored.slotLoads(entry,second);!ok{t.Fatal("restored second local proof lost")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("restored ordinary local receiver emission lost",err)}
}
