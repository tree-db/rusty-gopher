package compiler

// Explicit opt-in custody for one actual local nominal resource in an
// otherwise generated owner, independent of the original source-only
// resource plan. Parsing and hand-file pins are not caller, body,
// startup/effect, callback, resource lifetime or provider authority.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

func typedIRValidateManualLocalResourceSpecs(specs []typedIRManualLocalResourceSpec)error{
    if len(specs)!=1{return fmt.Errorf("explicit local nominal resource v1 requires exactly one selected resource")}
    s:=specs[0]
    if s.Kind!=typedIRManualLocalResourceKind||!typedIRExternalPackagePath(s.Package)||
        !token.IsIdentifier(s.Type)||s.Type=="_"||ast.IsExported(s.Type)||
        !typedIRManualRelative(s.GoFile,".go")||!typedIRManualCanonicalDigest(s.GoSHA256)||
        !typedIRManualCanonicalDigest(s.TypeSHA256)||s.Operations==nil||s.OwnedBodies==nil||
        s.Callbacks==nil||s.CallbackCalls==nil{return fmt.Errorf("invalid explicit local nominal resource type source")}
    roles:=map[string]string{}
    assets:=map[string]bool{}
    add:=func(row typedIRManualLocalResourceSourceMemberSpec,mode string)error{
        if !typedIRManualLocalResourceRole(row.Role)||roles[row.Role]!=""||
            !token.IsIdentifier(row.Function)||row.Function=="_"||row.Function=="init"||
            !typedIRManualRelative(row.GoFile,".go")||!typedIRManualCanonicalDigest(row.GoSHA256)||
            !typedIRManualCanonicalDigest(row.DeclarationSHA256)||!typedIRManualCanonicalDigest(row.BodySHA256){
            return fmt.Errorf("invalid exact local nominal resource source member: %s",row.Role)
        }
        roles[row.Role]=mode
        return nil
    }
    counts:=map[string]int{}
    for _,op:=range s.Operations{
        switch op.Mode{case "construct","operation","retire":default:return fmt.Errorf("invalid explicit local resource operation mode")}
        if err:=add(typedIRManualLocalResourceOperationSource(op),op.Mode);err!=nil{return err}
        if assets[op.RustFile]||!typedIRManualRelative(op.RustFile,".rs")||
            !typedIRManualCanonicalDigest(op.RustSHA256){return fmt.Errorf("different exact local resource hand asset: %s",op.Role)}
        assets[op.RustFile]=true
        counts[op.Mode]++
    }
    if counts["construct"]!=1||counts["retire"]!=1||counts["operation"]==0{
        return fmt.Errorf("incomplete explicit construct/operate/retire source roster")
    }
    for _,group:=range []struct{rows []typedIRManualLocalResourceSourceMemberSpec;mode string}{
        {s.OwnedBodies,"owned_body"},{s.Callbacks,"callback"},
    }{
        for _,row:=range group.rows{if err:=add(row,group.mode);err!=nil{return err}}
    }
    type callKey struct{caller,file string;start,end int}
    seen:=map[callKey]bool{}
    for _,call:=range s.CallbackCalls{
        callerMode:=roles[call.CallerRole]
        key:=callKey{call.CallerRole,call.GoFile,call.Start,call.End}
        if callerMode==""||callerMode=="callback"||roles[call.CallbackRole]!="callback"||
            seen[key]||!typedIRManualRelative(call.GoFile,".go")||call.Start<0||call.End<=call.Start||
            !typedIRManualCanonicalDigest(call.GoSHA256)||!typedIRManualCanonicalDigest(call.CallSHA256)||
            !typedIRManualCanonicalDigest(call.SignatureSHA256){
            return fmt.Errorf("different explicit local resource callback call candidate")
        }
        seen[key]=true
    }
    return nil
}

type typedIRManualLocalResourceHandInput struct{
    member *typedIRManualLocalResourceMember
    spec typedIRManualLocalResourceOperationSpec
    physical string
    raw []byte
}

type typedIRManualLocalResourcePlan struct{
    program *IRProgram
    ordinary *typedIRManualOrdinaryResourceInput // distinct standalone ordinary selected owner; no capsule/native receipt
    id string // explicit stable ordinary owner label; empty in existing capsule
    input *typedIRDependencyCapsuleInput
    local *typedIRDependencyCapsuleLocalDisposition
    owner *Package
    source *typedIRManualLocalResourceSource
    spec typedIRManualLocalResourceSpec
    hand map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceHandInput
    // Future proof must bind the exact reached existing original source
    // shells, actual checked typed formals, lifetime and callback roots.
    use *typedIRManualLocalResourceUseProof
    shells map[IRSymbolID]*typedIRManualLocalResourceBinding
}

func(r *typedIRManualLocalResourcePlan) revalidateInputs()error{
    if r==nil||r.ordinary==nil{return fmt.Errorf("missing explicit standalone ordinary resource input")}
    return r.ordinary.revalidatePlan(r)
}

// Before original IR construction the canonical checked source owner
// is already bound. Only its exact actual Go nominal type is a terminal
// for runtime type closure. The original TypeSpec and Go identity stay
// checked; no runtime operation, task, body, or crossing is admitted here.
func(p *IRProgram) manualLocalResourceNominalTerminal(named *types.Named)bool{
    if p==nil||named==nil{return false}
    if ordinary:=p.manualOrdinaryResources;ordinary!=nil{
        source:=ordinary.sourceForNamed(named)
        return source!=nil&&ordinary.program==p&&ordinary.compiler==p.Compiler&&
            p.manualLocalResourceSource==nil&&p.manualLocalResourcePlan==nil&&p.localSourceDisposition==nil&&
            source.matchesProgram(p)
    }
    return false
}
