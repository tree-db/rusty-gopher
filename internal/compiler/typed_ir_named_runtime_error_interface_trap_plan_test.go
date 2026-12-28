package compiler

import(
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// The distinct source in TestTypedIRRuntimeErrorTrapSourceGeometry
// already qualified its independently checked finite original box,
// local, map and trap/control geometry. This gate rejoins that actual
// source through the new reusable closed runtime-marker planner before
// the first normal whole-command native/Rust parity hook may execute.
func TestTypedIRNamedRuntimeErrorInterfaceTrapPlan(t *testing.T){
 original,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/ordinary-finite-interface-trap-recovery-parity","main.go"))
 if err!=nil||len(original)!=914||string(original)!=typedIRRuntimeErrorTrapSource{t.Fatal("different exact previously checked neutral runtime source",err)}
 p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,string(original))
 prepare:=func()*typedIRRecoverPlan{
  t.Helper();var stage string
  plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
  if plan==nil{t.Fatalf("actual finite named runtime-error plan refused: %s",stage)}
  return plan
 }
 plan:=prepare()
 if len(plan.interfaceFrames)!=4||len(plan.interfaceTrapSites)!=3||len(plan.errorProjections)!=1||len(plan.namedRegistrations)!=3||
    len(plan.literals)!=0||len(plan.nilCalls)!=0||len(plan.divisions)!=0||len(plan.shifts)!=0||plan.sliceIndexes!=nil{
  t.Fatal("different actual finite interface trap/ordinary data/observer roster")
 }
 expected:=map[typedIRRecoverInterfaceTrapKind]struct{name,dynamic,asserted,marker string;opcode IROp}{
  typedIRRecoverInterfaceAssertion:{"badAssert","int","float32","recover_interface_assertion(",IRTypeAssert},
  typedIRRecoverInterfaceEquality:{"badCompare","main.Packet","","recover_uncomparable_equality(",IRBinary},
  typedIRRecoverInterfaceMapKey:{"badMap","main.Packet","","recover_unhashable_map_key(",IRStore},
 }
 seen:=map[typedIRRecoverInterfaceTrapKind]bool{}
 var comparison typedIRRecoverSite;var safe *IRFunction
 for f,receipt:=range plan.interfaceFrames{
  if f==nil||f.Decl==nil||receipt==nil||receipt.owner!=f{t.Fatal("different actual finite data owner")}
  if f.Decl.Name.Name=="safe"{
   if safe!=nil||len(receipt.traps)!=0{t.Fatal("adjacent valid ordinary data acquired trap marker")}
   safe=f
  }
 }
 for site,receipt:=range plan.interfaceTrapSites{
  if receipt==nil||receipt.site!=site||site.owner==nil||site.owner.Decl==nil||seen[receipt.kind]{t.Fatal("different actual exact trap receipt")}
  want,ok:=expected[receipt.kind];if !ok||site.owner.Decl.Name.Name!=want.name||
     receipt.dynamicName!=want.dynamic||receipt.assertedName!=want.asserted||receipt.instruction.Op!=want.opcode||
     plan.interfaceFrames[site.owner].traps[site]!=receipt{t.Fatal("different actual exact checked runtime fault class")}
  if receipt.kind==typedIRRecoverInterfaceAssertion{
   if !types.Identical(receipt.dynamic,types.Typ[types.Int])||!types.Identical(receipt.asserted,types.Typ[types.Float32]){t.Fatal("different concrete assertion dynamic/target")}
  }else if types.Comparable(receipt.dynamic)||receipt.asserted!=nil{t.Fatal("different actual uncomparable dynamic type")}
  if receipt.kind==typedIRRecoverInterfaceEquality{comparison=site}
  e:=irRustEmitter{p:p,fn:site.owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
  op:=site.owner.Blocks[site.block].Instrs[site.index]
  code,handled,err:=e.recoverInstruction(op)
  if err!=nil||!handled||!strings.Contains(code,want.marker){t.Fatal("actual checked language marker did not render",site,err)}
  different:=typedIRRecoverCopiedInstruction(op);different.Span.Start++
  if _,handled,err=e.recoverInstruction(different);!handled||err==nil{t.Fatal("different actual physical trap operation borrowed prepared marker")}
  seen[receipt.kind]=true
 }
 if safe==nil||comparison.owner==nil||len(seen)!=len(expected){t.Fatal("missing distinct positive/control source roster")}
 // The restored whole source candidate must requalify after each
 // verifier-valid wrong-source physical edit.
 restoreCheck:=func(){
  t.Helper();if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual restored ordinary graph invalid",err)}
  if got:=prepareTypedIRRecover(p,q);got==nil||len(got.interfaceTrapSites)!=3{t.Fatal("actual restored finite trap proof differs")}
 }
 equality:=&comparison.owner.Blocks[comparison.block].Instrs[comparison.index]
 savedToken:=equality.Token
 if savedToken==token.EQL{equality.Token=token.NEQ}else if savedToken==token.NEQ{equality.Token=token.EQL}else{t.Fatal("different original equality")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("same-type opposite equality token must remain actual verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("different original checked equality token acquired trap authority")}
 equality.Token=savedToken;restoreCheck()
 // The original trap row remains byte-identical if an earlier box's
 // checked origin is changed. A prepared marker must rejoin the whole
 // current finite data receipt, not only the final typed operation.
 var boxSite typedIRRecoverSite
 for _,block:=range comparison.owner.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Op==IRBox{if boxSite.owner!=nil{t.Fatal("multiple original finite box sites")};boxSite=typedIRRecoverSite{comparison.owner,block.ID,j}}
 }}
 if boxSite.owner==nil{t.Fatal("actual original finite box missing")}
 priorBox:=&boxSite.owner.Blocks[boxSite.block].Instrs[boxSite.index]
 oldSpan:=priorBox.Span;priorBox.Span.Start++
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("different still-physical box origin must remain verifier-valid",err)}
 oldEmitter:=irRustEmitter{p:p,fn:comparison.owner,interfaces:q,recoverPlan:plan,block:comparison.block,instructionIndex:comparison.index}
 if _,handled,err:=oldEmitter.recoverInstruction(*equality);!handled||err==nil{t.Fatal("unchanged trap row borrowed stale checked box origin")}
 priorBox.Span=oldSpan;restoreCheck()
 // In an adjacent valid ordinary frame, a dominating earlier load of
 // the exact same interface local/type is not the selected source
 // operand. Neither equality nor map-key metadata can borrow it.
 var assertion,compare,store typedIRRecoverSite
 for _,block:=range safe.Blocks[1:]{for j,op:=range block.Instrs{
  at:=typedIRRecoverSite{safe,block.ID,j}
  if op.Op==IRTypeAssert{assertion=at}
  if op.Op==IRBinary&&(op.Token==token.EQL||op.Token==token.NEQ){compare=at}
  if op.Op==IRStore&&len(op.Places)==1&&safe.Places[op.Places[0]].Kind==IRPlaceIndex{store=at}
 }}
 if assertion.owner==nil||compare.owner==nil||store.owner==nil||
    !typedIRRecoverDominates(safe,assertion,compare)||!typedIRRecoverDominates(safe,assertion,store){t.Fatal("actual adjacent ordinary data mutation positions differ")}
 earlier:=safe.Blocks[assertion.block].Instrs[assertion.index].Inputs[0]
 op:=&safe.Blocks[compare.block].Instrs[compare.index]
 old:=op.Inputs[0]
 if earlier==old{t.Fatal("actual valid equality source sample not distinct")}
 op.Inputs[0]=earlier
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("dominant same-type source sample substitution must be verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("wrong finite ordinary equality sample acquired receipt")}
 op.Inputs[0]=old;restoreCheck()
 write:=safe.Blocks[store.block].Instrs[store.index]
 place:=&safe.Places[write.Places[0]]
 oldKey:=place.Index
 if earlier==oldKey{t.Fatal("actual map key source sample not distinct")}
 place.Index=earlier
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("dominant same-type map place key substitution must remain verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("wrong finite ordinary map key metadata acquired receipt")}
 place.Index=oldKey;restoreCheck()
 if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual complete original checked finite runtime-error program emission refused",err)}
 code:=string(p.Compiler.files["src/go/program.rs"])
 for _,needle:=range []string{"recover_interface_assertion(","recover_uncomparable_equality(","recover_unhashable_map_key(",".assert_error()",".error_text()","observe_recovery(go_recovery)","crate::go_recover::RecoveryError"}{
  if !strings.Contains(code,needle){t.Fatal("actual generated complete runtime-error marker/observer missing",needle)}
 }
 if string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{t.Fatal("actual closed shared recovery runtime missing")}
}

func TestTypedIRNamedRuntimeErrorInterfaceTrapAdjacentSource(t *testing.T){
 // The same product receipt must accept a real contextual variable
 // binding as well as an explicit any conversion. This is source-only
 // secondary coverage; only the previously measured distinct original
 // explicit source receives the first actual native/Rust run.
 contextual:=strings.ReplaceAll(typedIRRuntimeErrorTrapSource,"v:=any(item)","var v interface{}=item")
 constantContext:=strings.Replace(contextual,"var item int=17\n var v interface{}=item","var v interface{}=17",1)
 for _,row:=range []struct{name,source string}{{"contextual-interface-variable",contextual},{"contextual-constant",constantContext}}{t.Run(row.name,func(t *testing.T){
  if row.source==typedIRRuntimeErrorTrapSource{t.Fatal("different actual contextual source missing")}
  p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,row.source)
  var stage string;plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
  if plan==nil||len(plan.interfaceTrapSites)!=3||len(plan.interfaceFrames)!=4{t.Fatal("actual checked contextual finite data scope refused",stage)}
 })}
 // Adjacent legal source beyond the bounded one original immutable
 // finite interface slot/fresh map/single-result assertion is not
 // granted by nominal type alone.
 rows:=[]struct{name,source string}{
  {"interface-alias",strings.Replace(typedIRRuntimeErrorTrapSource,"v:=any(item)\n println(v!=v)","v:=any(item); alias:=v\n println(alias!=alias)",1)},
  {"nil-map",strings.Replace(typedIRRuntimeErrorTrapSource,"m:=make(map[any]int)\n m[v]=1","var m map[any]int\n m[v]=1",1)},
  {"comma-ok",strings.Replace(typedIRRuntimeErrorTrapSource,"println(v.(float32))","_,ok:=v.(float32); println(ok)",1)},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  if row.source==typedIRRuntimeErrorTrapSource{t.Fatal("different adjacent legal source missing")}
  p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,row.source)
  if prepareTypedIRRecover(p,q)!=nil{t.Fatal("adjacent unsupported interface flow acquired exact private runtime-error permission")}
 })}
}
