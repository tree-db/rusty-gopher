package compiler

// A structured renderer of the complete checked narrow guard CFG. This
// never admits a field layout for the opaque owner or projected child.
// Only the verified nil/closed short circuit and exact same-owner
// forwarded result tuple are collapsed. The original global error
// remains an ordinary checked IR load, not a manufactured error value.
// The explicit final profile must separately bind the hand owner,
// constructor/retire carrier, projected child and all active effects.
import (
 "fmt"
 "reflect"
 "strings"
)

type typedIRProjectedGuardedOwnerRustReceipt struct{
 Function IRInstanceID `json:"actual_generated_owner_instance"`
 Delegate IRInstanceID `json:"actual_generated_projected_child_instance"`
 GuardReturn IRBlockID `json:"actual_original_closed_return_block"`
 ClosedRoot IRSymbolID `json:"actual_original_closed_root_symbol"`
 RustSHA256 string `json:"actual_emitted_rust_sha256"`
}

func typedIRProjectedGuardedOwnerRustFor(e irRustEmitter,proof *typedIRArchivedGuardedOwnerProjectionIR,
 stateModule,stateType string,neutral bool)(string,*typedIRProjectedGuardedOwnerRustReceipt,error){
 fail:=func(reason string)(string,*typedIRProjectedGuardedOwnerRustReceipt,error){return "",nil,fmt.Errorf("unproved actual projected guarded owner Rust: %s",reason)}
 if proof==nil||proof.source==nil||proof.program==nil||proof.bindings==nil||proof.frame==nil||
 e.p!=proof.program||e.interfaces==nil||proof.frame.Receiver==0||proof.RendererAuthority||
 !typedIROwnedLifecycleRustIdent(stateModule)||!typedIROwnedLifecycleRustIdent(stateType){return fail("exact checked actual frame and explicit owner state type")}
 fresh,err:=typedIRArchivedGuardedOwnerProjectionIRCore(proof.source,proof.program,proof.bindings,proof.checked,proof.nonnil,neutral)
 if err!=nil{return "",nil,err}
 if !reflect.DeepEqual(fresh,proof){return fail("recomputed actual complete guarded CFG")}
 f:=proof.frame;e.fn=f
 if e.p.Function(f.Symbol)!=f||proof.Delegate==nil||proof.Delegate.TargetSymbol==0||proof.bindings.functions[proof.Delegate.Target]!=proof.Delegate.TargetSymbol{return fail("actual same-owner generated method target symbol")}
 child:=e.p.Function(proof.Delegate.TargetSymbol)
 if child==nil||child.Instance!=proof.Delegate.Target||child.Receiver==0||len(child.Params)!=len(f.Params)||len(f.Results)!=2||len(child.Results)!=2{return fail("actual original forwarded parameter/result roster")}
 state:="crate::"+stateModule+"::"+stateType
 owner:=e.local(f.Receiver)
 params:=[]string{owner+": crate::go_native_local_resource::LocalResourceHandle<"+state+">"}
 args:=[]string{"projected_owner"}
 for j,id:=range f.Params{
  row,er:=e.symbolRow(id);if er!=nil{return "",nil,er}
  other,er:=e.symbolRow(child.Params[j]);if er!=nil{return "",nil,er}
  if row.Type!=other.Type{return fail("same actual forwarded IR parameter type")}
  rt,er:=e.rustType(row.Type);if er!=nil{return "",nil,er}
  local:=e.local(id);params=append(params,local+": "+rt);args=append(args,local)
 }
 returns:=[]string{}
 for j,id:=range f.Results{
  row,er:=e.symbolRow(id);if er!=nil{return "",nil,er}
  other,er:=e.symbolRow(child.Results[j]);if er!=nil{return "",nil,er}
  if row.Type!=other.Type{return fail("same actual forwarded IR result type")}
  rt,er:=e.rustType(row.Type);if er!=nil{return "",nil,er};returns=append(returns,rt)
 }
 if returns[0]!="bool"{return fail("actual original bool/error result")}
 // The actual original false/error return and its exact global load
 // were proved by the full source/IR census. Locate the one original
 // producer instead of making an error from its name or text.
 if proof.GuardReturn==0||int(proof.GuardReturn)>=len(f.Blocks){return fail("actual original guard-return block")}
 block:=f.Blocks[proof.GuardReturn]
 if block.Term.Kind!=IRReturn||len(block.Term.Inputs)!=2{return fail("actual original guard-return operands")}
 var place IRPlaceID
 for _,op:=range block.Instrs{
  if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==block.Term.Inputs[1]&&len(op.Places)==1{
   if place!=0{return fail("unique actual closed error load")};place=op.Places[0]
  }
 }
 row,er:=e.place(place);if er!=nil{return "",nil,er}
 if row.Kind!=IRPlaceSymbol||row.Symbol==0||int(row.Symbol)>=len(e.p.Symbols)||!e.p.Symbols[row.Symbol].Global||e.p.Symbols[row.Symbol].Object!=proof.checked.SourceGuard.errorRoot{return fail("same actual original closed global error symbol")}
 errorExpr,er:=e.load(place);if er!=nil{return "",nil,er}
 // Rust short-circuits exactly the actual original nil test. A busy
 // local owner is an unsupported experiment state, never a Go closed
 // result. No raw state borrow is held across the direct generated
 // child invocation and the HRTB projected receiver cannot escape.
 code:=fmt.Sprintf("pub fn %s(%s) -> %s {\n",e.unqualified(f.Symbol),strings.Join(params,", "),irResultType(returns))
 code+="    if "+owner+".is_nil() || crate::go_native_local_resource::local_resource_is_retired(&"+owner+").expect(\"unsupported projected owner state observation\") {\n"
 code+="        return (false, "+errorExpr+");\n    }\n"
 code+="    crate::go_native_local_resource::with_local_resource_projected_ref(&"+owner+", |projected_owner| "+e.symbol(child.Symbol)+"("+strings.Join(args,", ")+")).expect(\"unsupported projected owner delegation\")\n}\n"
 return code,&typedIRProjectedGuardedOwnerRustReceipt{Function:f.Instance,Delegate:child.Instance,GuardReturn:proof.GuardReturn,ClosedRoot:row.Symbol,RustSHA256:typedIRManualDigest([]byte(code))},nil
}
