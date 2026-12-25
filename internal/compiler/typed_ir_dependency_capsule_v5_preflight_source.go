package compiler

import "fmt"

// This diagnostic-only closure is available only for the explicit empty
// observer v5 preflight. Every component is still a checked original
// source/IR receipt. In particular, neither native startup nor a wrapped
// error identity is authorized by these witnesses, and no Rust is emitted.
func(f *typedIRDependencyCapsuleFinalEffects) v5PreflightSourceEvidence()(any,error){
    if f==nil||f.plan==nil||!f.plan.localV5()||len(f.plan.manifest.ProviderObservers)!=0||
        f.prepared==nil||f.prepared.program==nil||f.prepared.planner==nil||
        f.prepared.resource==nil||f.prepared.resource.use==nil||
        f.lexicalScope==nil||!f.lexicalScope.matches(f.plan,f.prepared){
        return nil,fmt.Errorf("different actual v5 no-grant source evidence transaction")
    }
    r:=f.prepared;p:=r.program;local:=p.manualLocalResourcePlan;guard:=r.planner.guardedResourceWrap
    if local==nil||local.input!=r.input||local.source==nil||local.source.capsuleOwnedTypes==nil||
        local.use==nil||local.dual==nil||local.dual.local!=local.use||local.dual.outer!=r.resource.use||
        local.dual.planner!=r.planner||guard==nil||guard.program!=p||guard.bindings!=r.bindings||
        guard.planner!=r.planner||guard.resource!=r.resource||p.boundedSpreadAppend==nil||
        r.lexical==nil||r.parseUint==nil{
        return nil,fmt.Errorf("missing actual complete v5 no-grant source evidence")
    }
    owned,err:=local.source.capsuleOwnedTypes.receipt();if err!=nil{return nil,err}
    localUse,err:=local.use.receipt();if err!=nil{return nil,err}
    dualUse,err:=local.dual.receipt();if err!=nil{return nil,err}
    spread,err:=p.boundedSpreadAppend.receipt();if err!=nil{return nil,err}
    if r.resource.use.views==nil{return nil,fmt.Errorf("missing actual v5 no-grant outer readonly view proof")}
    copyOut:=r.resource.use.views.copyOut
    if copyOut==nil||copyOut.proof!=p.boundedSpreadAppend||
        copyOut.receipt.Mode!=typedIRManualResourceBoundedSpreadCopyOutMode||len(copyOut.receipt.Sites)==0{
        return nil,fmt.Errorf("missing actual v5 no-grant bounded copy-out source proof")
    }
    wrapped,err:=guard.preflightSourceReceipt();if err!=nil{return nil,err}
    lexical,err:=r.lexical.sourceReceipt();if err!=nil{return nil,err}
    numeric,err:=r.parseUint.receipt();if err!=nil{return nil,err}
    evidence:=map[string]any{"schema":"go2rust-v5-checked-source-preflight/v1",
        "provider_grant":false,"source_effect_authority":false,"rust_emitted":false}
    for _,row:=range []struct{name string;value any}{
        {"actual_local_use",localUse},{"actual_dual_use",dualUse},{"local_owned_types",owned},
        {"bounded_spread_append",spread},{"copyout_receipt",copyOut.receipt},{"guarded_resource_wrap",wrapped},
        {"lexical_source",lexical},{"parse_uint_source",numeric},
    }{
        digest,err:=typedIRDependencyCapsuleJSONDigest(row.value);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(digest){return nil,fmt.Errorf("missing actual v5 no-grant source evidence digest: %s",row.name)}
        evidence[row.name]=row.value;evidence[row.name+"_sha256"]=digest
    }
    return evidence,nil
}
