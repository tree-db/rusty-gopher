package compiler

import(
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// One distinct ordinary source joins both contextual concrete boxing and
// the actual ordinary interface ABI's canonical byte/rune aliases. All
// other finite data, source, lifetime and named callback gates stay the
// same. The normal fresh native/Rust hook additionally checks exact
// canonical error messages and ordinary successful assertions.
func TestTypedIRContextualConcreteAndCanonicalAliasRecovery(t *testing.T){
 source,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/ordinary-contextual-canonical-interface-recovery-parity","main.go"))
 if err!=nil{t.Fatal(err)}
 p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,string(source))
 prepare:=func()*typedIRRecoverPlan{
  t.Helper()
  var stage string
  plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
  if plan==nil{t.Fatalf("actual contextual/alias recovery refused: %s",stage)}
  return plan
 }
 plan:=prepare()
 if len(plan.interfaceFrames)!=5||len(plan.interfaceTrapSites)!=3||len(plan.errorProjections)!=1||len(plan.namedRegistrations)!=3||
    len(plan.divisions)+len(plan.shifts)+len(plan.nilCalls)+len(plan.literals)!=0||plan.sliceIndexes!=nil{
  t.Fatal("different actual contextual/alias/owner roster")
 }
 want:=map[string]struct{dynamic,asserted types.Type;dyn,ass string}{
  "contextual":{types.Typ[types.Int],types.Typ[types.Float32],"int","float32"},
  "badByte":{types.Universe.Lookup("byte").Type(),types.Universe.Lookup("rune").Type(),"uint8","int32"},
  "badRune":{types.Universe.Lookup("rune").Type(),types.Universe.Lookup("byte").Type(),"int32","uint8"},
 }
 var stale typedIRRecoverSite
 seen:=map[string]bool{}
 for site,receipt:=range plan.interfaceTrapSites{
  if site.owner==nil||site.owner.Decl==nil||receipt==nil||receipt.site!=site||receipt.kind!=typedIRRecoverInterfaceAssertion||
     receipt.instruction.Op!=IRTypeAssert||plan.interfaceFrames[site.owner].traps[site]!=receipt{t.Fatal("different actual assertion receipt",site)}
  name:=site.owner.Decl.Name.Name
  row,ok:=want[name]
  if !ok||seen[name]||!types.Identical(receipt.dynamic,row.dynamic)||!types.Identical(receipt.asserted,row.asserted)||
     receipt.dynamicName!=row.dyn||receipt.assertedName!=row.ass{t.Fatal("different actual checked canonical assertion identities",name)}
  seen[name]=true
  e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
  code,handled,err:=e.recoverInstruction(site.owner.Blocks[site.block].Instrs[site.index])
  if err!=nil||!handled||!strings.Contains(code,"recover_interface_assertion(\""+row.dyn+"\", \""+row.ass+"\")"){
   t.Fatal("actual canonical typed marker did not render",name,code,err)
  }
  if name=="contextual"{stale=site}
 }
 if len(seen)!=len(want)||stale.owner==nil{t.Fatal("missing exact distinct checked canonical assertions")}
 ordinary:=0
 for f,receipt:=range plan.interfaceFrames{
  if f==nil||f.Decl==nil||receipt==nil||receipt.owner!=f{t.Fatal("different actual checked data owner")}
  name:=f.Decl.Name.Name
  if name=="safeByte"||name=="safeRune"{
   if len(receipt.traps)!=0{t.Fatal("successful same-type alias assertion acquired a trap")}
   count:=0
   for at,op:=range receipt.operations{
    if op.Op==IRTypeAssert{if at.owner!=f||len(op.Results)!=1||op.Type==0||int(op.Type)>=len(p.Types){t.Fatal("different successful actual asserted type")}
     wantType:=types.Typ[types.Uint8];if name=="safeRune"{wantType=types.Typ[types.Int32]}
     if !types.Identical(p.Types[op.Type].Go,wantType){t.Fatal("different ordinary successful alias identity")};count++
    }
   }
   if count!=1{t.Fatal("missing actual ordinary successful assertion")}
   ordinary++
  }
 }
 if ordinary!=2{t.Fatal("missing both ordinary successful alias controls")}
 // A verifier-valid edit of the actual checked constant conversion
 // sample keeps the final trap row and types unchanged. The whole
 // source data proof and the prepared emitter must both refuse it.
 var boxAt typedIRRecoverSite
 var sample *IRInstr
 f:=stale.owner
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{if op.Op==IRBox{
  if boxAt.owner!=nil||j==0||len(op.Inputs)!=1{t.Fatal("different contextual box source")}
  boxAt=typedIRRecoverSite{f,block.ID,j}
  prev:=&f.Blocks[block.ID].Instrs[j-1]
  if prev.Op!=IRConst||len(prev.Results)!=1||prev.Results[0]!=op.Inputs[0]||prev.Constant==nil||prev.Constant.Kind()!=constant.Int||prev.Constant.ExactString()!="17"{t.Fatal("different actual contextual concrete constant")}
  sample=prev
 }}}
 if sample==nil||boxAt.owner!=f{t.Fatal("actual contextual conversion sample missing")}
 saved:=sample.Constant;sample.Constant=constant.MakeInt64(18)
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type contextual constant edit should remain physical verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("different actual contextual initializer borrowed source proof")}
 staleOp:=stale.owner.Blocks[stale.block].Instrs[stale.index]
 e:=irRustEmitter{p:p,fn:stale.owner,interfaces:q,recoverPlan:plan,block:stale.block,instructionIndex:stale.index}
 if _,handled,err:=e.recoverInstruction(staleOp);!handled||err==nil{t.Fatal("unchanged final trap borrowed stale original contextual constant")}
 sample.Constant=saved
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("restored actual source invalid",err)}
 if got:=prepare();len(got.interfaceTrapSites)!=3{t.Fatal("restored exact named traps missing")}
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual complete contextual/canonical alias Rust source refused",err)}
}
