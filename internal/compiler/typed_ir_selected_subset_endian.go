package compiler

// Exact explicit generated-subset manual initializer source ABI profile.
// An ordinary manual initializer retains its existing behavior. In the
// first generated subset every manually represented initializer must
// independently prove the narrow original target-endian source operation
// and the existing safe handwritten Rust expression. No name-specific
// recognition, implicit unsafe grant, or omitted native action.
import "fmt"

type typedIRSelectedSubsetEndianProof struct{
    program *IRProgram
    capsule *typedIRDependencyCapsulePlan
    manual *typedIRManualPlan
    rows []*typedIRManualTargetEndianInitializerReceipt
}

type typedIRSelectedSubsetEndianRow struct{
    ID string `json:"id"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    RustSHA256 string `json:"rust_sha256"`
    Declaration IRSpan `json:"declaration"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RHS IRSpan `json:"rhs"`
    RHSSHA256 string `json:"rhs_sha256"`
    OriginalOrdinal int `json:"original_ordinal"`
    ProofSHA256 string `json:"proof_sha256"`
}

func prepareTypedIRSelectedSubsetEndian(p *IRProgram)(*typedIRSelectedSubsetEndianProof,error){
    if p==nil{return nil,fmt.Errorf("missing actual selected subset manual initializer program")}
    if p.localSourceDisposition==nil||!p.localSourceDisposition.subsetSchema{return nil,nil}
    input:=p.dependencyCapsuleInput
    if input==nil||input.plan==nil||!input.plan.localV4()||input.plan.localDisposition!=p.localSourceDisposition||
        input.native==nil||input.native.linked==nil||p.manualPlan==nil||p.manualPlan.program!=p||
        p.StockProfile==nil||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        p.StockProfile.GoVersion!="go1.26.3"||input.native.linked.GoVersion!=p.StockProfile.GoVersion||
        p.IntBits!=64||p.GoSizes==nil{
        return nil,fmt.Errorf("different actual selected subset fixed target and manual source ownership")
    }
    q:=&typedIRSelectedSubsetEndianProof{program:p,capsule:input.plan,manual:p.manualPlan,
        rows:[]*typedIRManualTargetEndianInitializerReceipt{}}
    selected:=q.capsule.localSubsetSpecs()
    if len(selected)==0{return nil,fmt.Errorf("missing actual generated subset source owner")}
    used:=map[string]bool{}
    for _,d:=range q.manual.initializers{
        if d==nil||d.program!=p||d.pkg==nil||d.pkg.Type==nil{return nil,fmt.Errorf("different actual manual initializer source")}
        owner:=selected[d.pkg.Type.Path()]
        if owner==nil{continue}
        if !p.localSourceDisposition.generated(d.pkg)||owner.Disposition!=typedIRDependencyCapsuleGeneratedSubset||
            p.privateInitializerPartition!=nil&&p.privateInitializerPartition.omitsInitializer(d.pkg,d.init,d.ordinal){
            return nil,fmt.Errorf("different actual represented subset manual initializer owner")
        }
        r,err:=proveTypedIRManualTargetEndianInitializer(d);if err!=nil{return nil,err}
        if r==nil||r.decl!=d||r.initializer!=d.init||r.variable!=d.variable||r.ordinal!=d.ordinal||
            r.identity==""||used[r.identity]||!typedIRManualCanonicalDigest(r.proofSHA){
            return nil,fmt.Errorf("different actual selected subset target-endian initializer receipt")
        }
        used[r.identity]=true;q.rows=append(q.rows,r)
    }
    return q,nil
}

func(q *typedIRSelectedSubsetEndianProof) revalidate()error{
    if q==nil||q.program==nil||q.program.selectedSubsetEndian!=q{
        return fmt.Errorf("missing bound actual selected subset target-endian source proof")
    }
    now,err:=prepareTypedIRSelectedSubsetEndian(q.program);if err!=nil{return err}
    if now==nil||now.program!=q.program||now.capsule!=q.capsule||now.manual!=q.manual||len(now.rows)!=len(q.rows){
        return fmt.Errorf("different actual selected subset target-endian initializer census")
    }
    for j,r:=range q.rows{
        if r==nil||now.rows[j]==nil||*now.rows[j]!=*r{return fmt.Errorf("different actual selected subset target-endian initializer")}
    }
    return nil
}

func(q *typedIRSelectedSubsetEndianProof) receipt()(any,error){
    if err:=q.revalidate();err!=nil{return nil,err}
    rows:=[]typedIRSelectedSubsetEndianRow{}
    for _,r:=range q.rows{
        rows=append(rows,typedIRSelectedSubsetEndianRow{r.identity,r.goFile,r.goSHA,r.rustSHA,
            r.declaration,r.declSHA,r.rhs,r.rhsSHA,r.ordinal,r.proofSHA})
    }
    return struct{
        Schema string `json:"schema"`
        GoOS string `json:"go_os"`
        GoArch string `json:"go_arch"`
        RequiredRustTarget string `json:"required_rust_target"`
        RequiredRustEndian string `json:"required_rust_endian"`
        Initializers []typedIRSelectedSubsetEndianRow `json:"initializers"`
    }{"go2rust-selected-subset-target-endian/source-receipt-v1",q.program.StockProfile.GoOS,q.program.StockProfile.GoArch,
        "x86_64-unknown-linux-gnu","little",rows},nil
}
