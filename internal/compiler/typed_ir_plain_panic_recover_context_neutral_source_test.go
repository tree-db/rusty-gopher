package compiler

import (
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Source-only observation of a deliberately small direct entered graph.
// An actual defer/recover in a completed helper is not a defer in its
// caller. This source proof grants no independent recovery emission.
func TestTypedIRPlainPanicRecoverContextNeutralSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,withRecover:=range []bool{true,false}{
  prefix:="package main\nfunc observe(){}\n"
  variant:="without-recover"
  wantRecover:=0
  if withRecover{prefix="package main\nfunc observe(){ _=recover() }\n";variant="with-recover";wantRecover=1}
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
 }{t.Run(variant+"/"+row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,prefix+row.body+"\n")
  // The ordinary source loader only creates declaration shells.
  // Reachability expansion and physical lowering belong to the existing
  // preparation transaction. Observe a first real refusal separately;
  // never mistake unlowered shells for verified physical IR.
  q,stock,prep:=typedIRErrorsJoinPrepareOrdinary(p)
  if prep!=nil{t.Fatal("actual ordinary neutral source preparation",prep)}
  if e:=verifyTypedIR(p);e!=nil{t.Fatal("prepared actual neutral checked direct IR invalid",e)}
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
  if countRecover!=wantRecover||countPanic!=1||countDefer!=1||len(seeds)!=1{t.Fatal("different actual source defer/recover/panic roster",countRecover,countPanic,countDefer)}
  work:=[]*IRFunction{};reached:=map[*IRFunction]bool{}
  for seed:=range seeds{work=append(work,seed)}
  for len(work)>0{f:=work[len(work)-1];work=work[:len(work)-1];if reached[f]{continue};reached[f]=true;for child:=range edges[f]{work=append(work,child)}}
  if reached[owner]!=row.active{t.Fatal("different exact entered neutral defer-owner reachability",row.active)}
  if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different actual ordinary neutral context")}
  existing:=typedIRPlainPanicNoActiveDefer(p,q,owner,nil)
  scope:=typedIRPlainStringPanicScopeWithTransaction(p,q,nil,owner)
  t.Logf("actual neutral owner=%s independent-active=%t current-context-no-active=%t current-panic-scope=%v; source only",row.owner,row.active,existing,scope)
  if existing==row.active||(scope==nil)==row.active{
   t.Fatal("different exact guarded active defer source scope",row.name,row.active,existing,scope)
  }
  if row.active&&(scope==nil||scope.Error()!="builtin panic with an actual deferred registration requires the unwind owner"){t.Fatal("different exact active defer refusal",scope)}
  if withRecover&&row.name=="completed-helper"{
   var observer *IRFunction
   for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="observe"{observer=f}}
   if observer==nil{t.Fatal("missing actual ordinary observation owner")}
   var recoverOp *IRInstr
   for j:=range observer.Blocks[1:]{block:=&observer.Blocks[j+1];for at:=range block.Instrs{
    op:=&block.Instrs[at]
    if op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("recover"){if recoverOp!=nil{t.Fatal("duplicate actual recovery op")};recoverOp=op}
   }}
   if recoverOp==nil{t.Fatal("missing actual recovery op")}
   original:=*recoverOp
   copied:=typedIRRecoverCopiedInstruction(original);copied.Span=p.SpanNode(observer.Body)
   if copied.Span==original.Span{t.Fatal("same actual copied source span")}
   *recoverOp=copied
   ordinary:=verifyTypedIR(p)
   stale:=typedIRPlainPanicNoActiveDefer(p,q,owner,nil)
   *recoverOp=original
   if ordinary!=nil||stale{t.Fatal("different verifier-valid copied recovery source span",ordinary,stale)}
   pkg:=p.SourcePackage(observer.Package)
   var id *ast.Ident
   ast.Inspect(observer.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[x]==types.Universe.Lookup("recover"){id=x};return true})
   if id==nil{t.Fatal("missing actual checked recovery builtin identity")}
   old:=pkg.Info.Uses[id];pkg.Info.Uses[id]=types.Universe.Lookup("len")
   stale=typedIRPlainPanicNoActiveDefer(p,q,owner,nil)
   pkg.Info.Uses[id]=old
   if stale||verifyTypedIR(p)!=nil||!typedIRPlainPanicNoActiveDefer(p,q,owner,nil){t.Fatal("stale actual source recover identity or restored context",stale)}
  }
 })}
 }
 t.Run("recover-only-no-defer",func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nfunc main(){println(recover()==nil);panic(\"outside\")}\n")
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked recover-only source",err)}
  owner:=readableStraightActualFunction(t,p,"main")
  scope:=typedIRPlainStringPanicScopeWithTransaction(p,q,nil,owner)
  if scope==nil||scope.Error()!="builtin panic with recover requires the unwind owner"{t.Fatal("recover-only source acquired plain fatal grant",scope)}
 })
}

// Distinct physical recover counts and an intentionally duplicated source
// coordinate belonging to a non-recover call. The old full-body span
// census rejected that ambiguity; the single walk must reject it too.
func TestTypedIRPlainPanicRecoverContextSingleSourceRoster(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,count:=range []int{1,8,32,64}{
  p:=readableStraightActualSource(t,"package main\nfunc observe(){\n"+strings.Repeat("_=recover()\n",count)+"}\nfunc helper(){defer observe()}\nfunc main(){helper()}")
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("actual repeated recover source",count,err)}
  observer:=readableStraightActualFunction(t,p,"observe")
  owner:=readableStraightActualFunction(t,p,"main")
  actual:=0
  for _,block:=range observer.Blocks[1:]{for _,op:=range block.Instrs{
   if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("recover"){actual++}
  }}
  proof,ok:=prepareTypedIRPanicDeferContexts(p,q.familyBindings)
  if actual!=count||!ok||proof==nil||proof.active[owner]{t.Fatal("different repeated recover source census",count,actual,ok)}
  source:=p.SourcePackage(observer.Package)
  var selected *ast.CallExpr
  ast.Inspect(observer.Body,func(n ast.Node)bool{
   if c,ok:=n.(*ast.CallExpr);ok&&selected==nil{selected=c};return true
  })
  if selected==nil{t.Fatal("missing actual recover source")}
  id,ok:=selected.Fun.(*ast.Ident)
  if !ok||source.Info.Uses[id]!=types.Universe.Lookup("recover"){t.Fatal("different actual recover identity")}
  old:=observer.Body.List
  duplicate:=*selected; different:=*id;different.Name="len";duplicate.Fun=&different
  source.Info.Uses[&different]=types.Universe.Lookup("len")
  if p.SpanNode(selected)!=p.SpanNode(&duplicate){t.Fatal("different copied source coordinate")}
  observer.Body.List=append(append([]ast.Stmt(nil),old...),&ast.ExprStmt{X:&duplicate})
  _,stale:=prepareTypedIRPanicDeferContexts(p,q.familyBindings)
  observer.Body.List=old;delete(source.Info.Uses,&different)
  restored,ok:=prepareTypedIRPanicDeferContexts(p,q.familyBindings)
  if stale||!ok||restored==nil||restored.active[owner]||verifyTypedIR(p)!=nil{t.Fatal("ambiguous copied source or restored roster",count,stale,ok)}
 }
}
