package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "strings"
 "testing"
)

func typedIRRecoverEmissionMultiplicitySource(n int,withMap bool)string{
 source:=`package main
type Packet struct{ Code int; Spare []int }
func observe(){
 v:=recover()
 if v==nil{panic("missing runtime panic")}
 got:=v.(error).Error()
 if got!="runtime error: comparing uncomparable type main.Packet"{panic("want compare; have: "+got)}
}
func bad(){
 defer observe()
 var item Packet
 v:=any(item)
`+strings.Repeat(" println(v!=v)\n",n)
 if withMap{source+=" m:=make(map[any]int)\n m[v]=1\n"}
 return source+"}\nfunc main(){bad()}\n"
}

func typedIRRecoverEmissionMultiplicityPlan(t *testing.T,n int,withMap bool)(*IRProgram,*typedIRInterfacePlanner,*typedIRRecoverPlan,*IRFunction){
 t.Helper()
 p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,typedIRRecoverEmissionMultiplicitySource(n,withMap))
 var stage string
 plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
 if plan==nil{t.Fatalf("actual repeated typed trap source refused: %s",stage)}
 var owner *IRFunction
 for f,data:=range plan.interfaceFrames{
  if f==nil||data==nil||len(data.traps)==0{continue}
  if owner!=nil||f.Decl==nil||f.Decl.Name.Name!="bad"{t.Fatal("different actual trap-bearing function")}
  owner=f
 }
 want:=n;if withMap{want++}
 if owner==nil||len(plan.interfaceFrames[owner].traps)!=want||len(plan.interfaceTrapSites)!=want{t.Fatal("different actual repeated trap census",want)}
 return p,q,plan,owner
}

// This counts the actual complete frame joins in the ordinary shared
// function renderer. The second emission is independent; the count
// must grow by one per pass, not by the number of actual marker sites.
// No wall-clock threshold and no repeated source-program execution.
func TestTypedIRFiniteInterfaceRecoveryEmissionProofCount(t *testing.T){
 for _,n:=range []int{1,8,32,64}{t.Run(fmt.Sprint(n),func(t *testing.T){
  p,q,plan,owner:=typedIRRecoverEmissionMultiplicityPlan(t,n,false)
  count:=0
  emitter:=irRustEmitter{p:p,interfaces:q,recoverPlan:plan,recoverInterfaceBuilds:&count,
   sprintPhase:newTypedIRDirectSprintPhase(q),defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
  first,err:=emitter.function(owner)
  if err!=nil||count!=1||strings.Count(first,"recover_uncomparable_equality(")!=n{t.Fatal("one actual immutable function emission proof required",n,count,err)}
  again,err:=emitter.function(owner)
  if err!=nil||count!=2||again!=first{t.Fatal("separate actual function emission must rejoin exactly once",n,count,err)}
  t.Logf("%d actual trap markers, two distinct emissions, %d complete at-emission frame proofs",n,count)
 })}
}

func TestTypedIRFiniteInterfaceRecoveryEmissionSnapshotControls(t *testing.T){
 p,q,plan,owner:=typedIRRecoverEmissionMultiplicityPlan(t,1,true)
 count:=0
 var equality,mapKey typedIRRecoverSite
 for site,proof:=range plan.interfaceTrapSites{
  if proof.kind==typedIRRecoverInterfaceEquality{equality=site}
  if proof.kind==typedIRRecoverInterfaceMapKey{mapKey=site}
 }
 if equality.owner!=owner||mapKey.owner!=owner||!typedIRRecoverDominates(owner,equality,mapKey){t.Fatal("actual selected comparison/map chronology missing")}
 var box *IRInstr
 for _,block:=range owner.Blocks[1:]{for j,op:=range block.Instrs{if op.Op==IRBox{
  if box!=nil{t.Fatal("multiple actual box producers")};box=&owner.Blocks[block.ID].Instrs[j]
 }}}
 if box==nil{t.Fatal("missing actual boxed record producer")}
 renderer:=irRustEmitter{p:p,interfaces:q,recoverPlan:plan,recoverInterfaceBuilds:&count,
  sprintPhase:newTypedIRDirectSprintPhase(q),defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
 // Stale-before-entry remains a verifier-valid source mismatch. No
 // partial generated body can leave the ordinary function renderer.
 oldSpan:=box.Span;box.Span.Start++
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-shape box source edit must remain verifier-valid",err)}
 if raw,err:=renderer.function(owner);err==nil||raw!=""||count!=1{t.Fatal("stale pre-entry box borrowed prepared emission proof",count,err)}
 box.Span=oldSpan
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored physical box invalid",err)}
 begin:=func()*typedIRRecoverInterfaceEmission{
  t.Helper();before:=count
  tx,err:=beginTypedIRRecoverInterfaceEmission(p,q,plan,owner,&count)
  if err!=nil||tx==nil||count!=before+1{t.Fatal("fresh actual emission transaction/proof missing",err)}
  return tx
 }
 mark:=func(tx *typedIRRecoverInterfaceEmission,site typedIRRecoverSite)(string,bool,error){
  e:=renderer;e.fn=owner;e.block=site.block;e.instructionIndex=site.index;e.recoverInterfaceEmission=tx
  return e.recoverInstruction(owner.Blocks[site.block].Instrs[site.index])
 }
 // Mid-pass selected earlier box drift must reject the unchanged
 // exact trap site itself, without spending another complete proof.
 tx:=begin();before:=count;box.Span.Start++
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-shape mid-pass box edit invalid",err)}
 if _,handled,err:=mark(tx,equality);!handled||err==nil||count!=before{t.Fatal("different earlier box borrowed immutable transaction",err)}
 box.Span=oldSpan
 if tx.finish(p,q,plan,owner){t.Fatal("incomplete failed transaction must not publish")}
 // The selected map place is independently joined at use. A
 // verifier-valid earlier same-type source sample is not this key.
 compareOp:=owner.Blocks[equality.block].Instrs[equality.index]
 mapOp:=owner.Blocks[mapKey.block].Instrs[mapKey.index]
 if len(compareOp.Inputs)!=2||len(mapOp.Places)!=1{t.Fatal("different actual data sample roster")}
 place:=&owner.Places[mapOp.Places[0]]
 oldKey:=place.Index
 if oldKey==compareOp.Inputs[0]{t.Fatal("actual map key was not separately sampled")}
 tx=begin();before=count;place.Index=compareOp.Inputs[0]
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type earlier key sample must remain verifier-valid",err)}
 if _,handled,err:=mark(tx,mapKey);!handled||err==nil||count!=before{t.Fatal("changed map-key metadata borrowed immutable transaction",err)}
 place.Index=oldKey
 if tx.finish(p,q,plan,owner){t.Fatal("incomplete failed transaction must not publish")}
 // Complete every marker, then change only original source AST
 // syntax, preserving the entire physical body and checker objects.
 // Exact final source/physical custody prevents returning output.
 complete:=func()*typedIRRecoverInterfaceEmission{
  t.Helper();tx:=begin();before:=count
  for _,site:=range []typedIRRecoverSite{equality,mapKey}{
   code,handled,err:=mark(tx,site)
   if err!=nil||!handled||code==""||count!=before{t.Fatal("actual transaction marker missing or rejoined whole frame",err)}
  }
  return tx
 }
 tx=complete()
 var source *ast.BinaryExpr
 ast.Inspect(owner.Body,func(node ast.Node)bool{
  if a,ok:=node.(*ast.BinaryExpr);ok&&p.SpanNode(a)==compareOp.Span{source=a};return true
 })
 if source==nil||source.Op!=token.NEQ{t.Fatal("actual original checked comparison syntax missing")}
 source.Op=token.EQL
 if tx.finish(p,q,plan,owner){t.Fatal("different original source syntax borrowed completed private builder")}
 source.Op=token.NEQ
 // Change only the copied checker constant fact at the actual map
 // RHS occurrence (not syntax or IR). Final metadata rejoin must
 // independently reject that otherwise complete transaction.
 var rhs *ast.BasicLit
 if len(mapOp.Inputs)!=1{t.Fatal("different actual map RHS sample")}
 var rhsSpan IRSpan
 for _,block:=range owner.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRConst&&len(op.Results)==1&&op.Results[0]==mapOp.Inputs[0]{rhsSpan=op.Span}
 }}
 ast.Inspect(owner.Body,func(node ast.Node)bool{
  if a,ok:=node.(*ast.BasicLit);ok&&p.SpanNode(a)==rhsSpan{rhs=a};return true
 })
 if rhs==nil||rhs.Value!="1"{t.Fatal("actual original checked map RHS missing")}
 info:=p.SourcePackage(owner.Package).Info;fact,known:=info.Types[rhs]
 if !known||fact.Value==nil||fact.Value.ExactString()!="1"{t.Fatal("different actual checked map RHS constant")}
 tx=complete();changed:=fact;changed.Value=constant.MakeInt64(2);info.Types[rhs]=changed
 if tx.finish(p,q,plan,owner){t.Fatal("different checked metadata borrowed completed private builder")}
 info.Types[rhs]=fact
 // Every marker was complete, but a later physical row drift must
 // still prevent returning the body from the private builder.
 tx=complete();box.Span.Start++
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("post-marker box edit invalid",err)}
 if tx.finish(p,q,plan,owner){t.Fatal("different final physical snapshot borrowed completed private builder")}
 box.Span=oldSpan
 // A wholly unchanged separate pass may publish, and completion
 // closes that exact transaction against duplicate or cross-pass use.
 tx=begin();before=count
 for _,site:=range []typedIRRecoverSite{equality,mapKey}{
  if _,handled,err:=mark(tx,site);!handled||err!=nil{t.Fatal("restored actual marker refused",err)}
 }
 if !tx.finish(p,q,plan,owner)||count!=before{t.Fatal("restored exact immutable transaction refused or rebuilt")}
 if _,handled,err:=mark(tx,equality);!handled||err==nil{t.Fatal("completed transaction reused another marker")}
 if raw,err:=renderer.function(owner);err!=nil||raw==""||count!=before+1{t.Fatal("restored independent real function emission refused",err,count)}
}
