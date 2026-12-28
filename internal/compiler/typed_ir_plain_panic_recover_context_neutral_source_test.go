package compiler

import (
 "go/types"
 "testing"
)

// Source-only observation of a deliberately small direct entered graph.
// An actual defer/recover in a completed helper is not a defer in its
// caller. This test grants no unwind, recovery, or fatal process behavior.
func TestTypedIRPlainPanicRecoverContextNeutralSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const prefix=`package main
func observe(){ _=recover() }
`
 for _,row:=range []struct{name,body,owner string;active bool}{
  {"completed-helper",`func completed(){defer observe()}
func outside(){panic("outside")}
func main(){completed(); outside()}`,"outside",false},
  {"entered-helper",`func entered(){defer observe(); outside()}
func outside(){panic("entered")}
func main(){entered()}`,"outside",true},
  {"own-defer",`func outside(){defer observe(); panic("own")}
func main(){outside()}`,"outside",true},
  {"entry-panic",`func completed(){defer observe()}
func main(){completed(); panic("entry")}`,"main",false},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,prefix+row.body+"\n")
  // The ordinary source loader only creates declaration shells.
  // Reachability expansion and physical lowering belong to the existing
  // preparation transaction. Observe a first real refusal separately;
  // never mistake unlowered shells for verified physical IR.
  q,stock,prep:=typedIRErrorsJoinPrepareOrdinary(p)
  if e:=verifyTypedIR(p);e!=nil{
   if prep==nil{t.Fatal("prepared actual neutral checked direct IR invalid",e)}
   t.Logf("actual neutral ordinary prepare refused: %v; incomplete physical IR: %v; no context authority",prep,e)
   return
  }
  bySymbol:=map[IRSymbolID]*IRFunction{}
  seeds:=map[*IRFunction]bool{};edges:=map[*IRFunction]map[*IRFunction]bool{}
  var owner *IRFunction
  for _,f:=range p.Functions{
   if f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||f.Receiver!=0||f.Closure!=0||f.RangeDeferOwner!=0||f.ManualAdapter!=0{t.Fatal("unproved actual direct neutral source frame")}
   if bySymbol[f.Symbol]!=nil{t.Fatal("duplicate actual neutral symbol")}
   bySymbol[f.Symbol]=f
   if f.Decl!=nil&&f.Decl.Name.Name==row.owner{owner=f}
  }
  if owner==nil{t.Fatal("missing exact actual panic owner")}
  countRecover,countPanic,countDefer:=0,0,0
  for _,f:=range p.Functions{
   edges[f]=map[*IRFunction]bool{}
   for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op!=IRCall&&op.Op!=IRDefer{continue}
    if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0||op.Receiver!=IRReceiverNone{t.Fatal("unexpected indirect neutral call")}
    symbol:=p.Symbols[op.Symbol]
    if symbol.Object==types.Universe.Lookup("recover"){
     if op.Op!=IRCall||f.Decl==nil||f.Decl.Name.Name!="observe"||len(op.Inputs)!=0||len(op.Results)!=1{t.Fatal("different exact original recover call")}
     countRecover++;continue
    }
    if symbol.Object==types.Universe.Lookup("panic"){
     if op.Op!=IRCall||f!=owner||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different actual panic owner")}
     countPanic++;continue
    }
    target:=bySymbol[op.Symbol]
    if target==nil||target.Decl==nil||op.Instance!=target.Instance{t.Fatal("different actual neutral generated direct call")}
    sp:=p.SourcePackage(f.Package)
    if sp==nil||sp.Info==nil||target.Decl.Name==nil||sp.Info.Defs[target.Decl.Name]!=symbol.Object{t.Fatal("different exact checked neutral direct target")}
    edges[f][target]=true
    if op.Op==IRDefer{
     if target.Decl.Name.Name!="observe"{t.Fatal("different actual deferred observer")}
     seeds[f]=true;countDefer++
    }
   }}
  }
  if countRecover!=1||countPanic!=1||countDefer!=1||len(seeds)!=1{t.Fatal("different actual source defer/recover/panic roster",countRecover,countPanic,countDefer)}
  work:=[]*IRFunction{};reached:=map[*IRFunction]bool{}
  for seed:=range seeds{work=append(work,seed)}
  for len(work)>0{f:=work[len(work)-1];work=work[:len(work)-1];if reached[f]{continue};reached[f]=true;for child:=range edges[f]{work=append(work,child)}}
  if reached[owner]!=row.active{t.Fatal("different exact entered neutral defer-owner reachability",row.active)}
  if prep!=nil{t.Logf("actual ordinary neutral prepare refusal: %v",prep);return}
  if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different actual ordinary neutral context")}
  existing:=typedIRPlainPanicNoActiveDefer(p,q,owner,nil)
  scope:=typedIRPlainStringPanicScopeWithTransaction(p,q,nil,owner)
  t.Logf("actual neutral owner=%s independent-active=%t current-context-no-active=%t current-panic-scope=%v; source only",row.owner,row.active,existing,scope)
  if row.active&&existing{t.Fatal("active callee obtained no-active defer context")}
 })}
}
