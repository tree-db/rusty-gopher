package compiler

// Explicit opt-in custody for one actual local nominal resource in an
// otherwise generated owner, independent of the original source-only
// resource plan. Parsing and hand-file pins are not caller, body,
// startup/effect, callback, resource lifetime or provider authority.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
)

func typedIRManualLocalResourceDecodeRows(raw json.RawMessage)error{
    var rows []json.RawMessage
    if err:=json.Unmarshal(raw,&rows);err!=nil||len(rows)!=1{
        return fmt.Errorf("explicit local nominal resource v1 requires exactly one selected resource")
    }
    fields,err:=typedIRDependencyCapsuleKeys(rows[0],"kind","package","type","go_file","go_sha256","type_sha256",
        "operations","owned_bodies","callbacks","callback_calls","owned_types")
    if err!=nil{return err}
    if err=typedIRDependencyCapsuleArray(fields["operations"],"role","mode","function","go_file","go_sha256",
        "declaration_sha256","body_sha256","rust_file","rust_sha256");err!=nil{return err}
    for _,name:=range []string{"owned_bodies","callbacks"}{
        if err=typedIRDependencyCapsuleArray(fields[name],"role","function","go_file","go_sha256",
            "declaration_sha256","body_sha256");err!=nil{return err}
    }
    if err=typedIRDependencyCapsuleArray(fields["callback_calls"],"caller_role","callback_role","go_file","go_sha256",
        "start","end","call_sha256","signature_sha256");err!=nil{return err}
    if err=typedIRDependencyCapsuleArray(fields["owned_types"],"type","go_file","go_sha256","type_sha256");err!=nil{return err}
    var specs []typedIRManualLocalResourceSpec
    if err=json.Unmarshal(raw,&specs);err!=nil{return err}
    if len(specs)!=1||specs[0].OwnedTypes==nil{return fmt.Errorf("missing explicit selected local capsule owned TypeSpec roster")}
    if err:=typedIRValidateManualLocalResourceSpecs(specs);err!=nil{return err}
    return typedIRManualCapsuleLocalResourceAssetNamespace(specs[0].Operations)
}

// Stable v5 local resource module stem. The standalone ordinary
// profile keeps its owner-qualified stem and its own complete namespace
// validation. Here the sole capsule owner still has two paths per role;
// a role ending in _source must not collide with another role's hand.
func typedIRManualCapsuleLocalResourceModuleName(role string)string{
    return "manual_local_resource_"+role
}
func typedIRManualCapsuleLocalResourceAssetNamespace(ops []typedIRManualLocalResourceOperationSpec)error{
    type binding struct{role,kind string}
    seen:=map[string]binding{}
    for _,op:=range ops{
        if !typedIRManualLocalResourceRole(op.Role){return fmt.Errorf("different capsule local resource asset role label")}
        stem:="src/"+typedIRManualCapsuleLocalResourceModuleName(op.Role)
        for _,asset:=range []struct{path,kind string}{{stem+".rs","wrapper"},{stem+"_source.rs","hand_snapshot"}}{
            if prior,ok:=seen[asset.path];ok{
                return fmt.Errorf("ambiguous capsule local resource output asset %q: %s (%s) and %s (%s)",
                    asset.path,prior.role,prior.kind,op.Role,asset.kind)
            }
            seen[asset.path]=binding{op.Role,asset.kind}
        }
    }
    return nil
}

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
    dual *typedIRManualDualResourceUseProof
    shells map[IRSymbolID]*typedIRManualLocalResourceBinding
}

func typedIRReadManualLocalResourceHandInputs(plan *typedIRDependencyCapsulePlan,
    source *typedIRManualLocalResourceSource)(map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceHandInput,error){
    if plan==nil||source==nil||!plan.localV5()||plan.path==""||plan.root==""||
        source.disposition!=plan.localDisposition||len(plan.manifest.LocalResources)!=1||
        !reflect.DeepEqual(source.spec,plan.manifest.LocalResources[0]){
        return nil,fmt.Errorf("different actual explicit local resource hand source scope")
    }
    dir:=filepath.Dir(plan.path)
    out:=map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceHandInput{}
    seen:=map[string]bool{}
    for _,op:=range source.spec.Operations{
        member:=source.byRole[op.Role]
        if member==nil||source.members[member.Origin]!=member||member.Operation!=op||out[member]!=nil{
            return nil,fmt.Errorf("different actual local resource hand declaration")
        }
        physical:=filepath.Join(dir,filepath.FromSlash(op.RustFile))
        actual,err:=filepath.EvalSymlinks(physical)
        if err!=nil||actual!=physical||!in(dir,actual)||!in(plan.root,actual)||seen[actual]{
            return nil,fmt.Errorf("noncanonical explicit local resource hand asset: %s",op.RustFile)
        }
        info,err:=os.Lstat(actual)
        if err!=nil||!info.Mode().IsRegular(){return nil,fmt.Errorf("nonregular explicit local resource hand asset: %s",op.RustFile)}
        raw,err:=os.ReadFile(actual);if err!=nil{return nil,err}
        if len(raw)==0||typedIRManualDigest(raw)!=op.RustSHA256{return nil,fmt.Errorf("changed explicit local resource hand asset: %s",op.RustFile)}
        out[member]=&typedIRManualLocalResourceHandInput{member:member,spec:op,physical:actual,raw:append([]byte(nil),raw...)}
        seen[actual]=true
    }
    if len(out)!=len(source.members){return nil,fmt.Errorf("incomplete actual local resource hand asset roster")}
    return out,nil
}

func prepareTypedIRManualLocalResourcePlan(p *IRProgram,in *typedIRDependencyCapsuleInput,
    d *typedIRDependencyCapsuleLocalDisposition)(*typedIRManualLocalResourcePlan,error){
    if p==nil||in==nil||in.plan==nil||in.selection==nil||in.native==nil||d==nil||
        p.dependencyCapsuleInput!=in||p.localSourceDisposition!=d||d.selection!=in.selection||
        in.plan.selection!=in.selection||in.plan.localDisposition!=d||!in.plan.localV5()||
        p.manualResourcePlan==nil||p.manualResourcePlan.source==nil||p.manualResourcePlan.program!=p||
        p.manualLocalResourceSource==nil||!p.manualLocalResourceSource.matchesProgram(p){
        return nil,fmt.Errorf("different explicit selected local resource input owner")
    }
    if err:=typedIRValidateManualLocalResourceSpecs(in.plan.manifest.LocalResources);err!=nil{return nil,err}
    spec:=in.plan.manifest.LocalResources[0]
    if err:=typedIRManualCapsuleLocalResourceAssetNamespace(spec.Operations);err!=nil{return nil,err}
    source:=p.manualLocalResourceSource
    if spec.OwnedTypes==nil||source.capsuleOwnedTypes==nil{return nil,fmt.Errorf("missing actual explicit selected local capsule owned TypeSpec source proof")}
    owner:=d.checked(spec.Package)
    localRow:=in.plan.localSpecs[spec.Package]
    if owner==nil||!d.generated(owner)||localRow==nil||localRow.Disposition!=typedIRLocalGenerated||
        owner!=source.owner||owner.Type==nil||p.packageIDs[owner.Type]==0||
        source.disposition!=d||!reflect.DeepEqual(source.spec,spec)||
        owner==p.manualResourcePlan.source.owner||source.named==p.manualResourcePlan.source.named||
        p.StockPaths[spec.Package]{
        return nil,fmt.Errorf("different actual explicit generated-local nominal resource owner")
    }
    if err:=source.revalidate();err!=nil{return nil,err}
    hand,err:=typedIRReadManualLocalResourceHandInputs(in.plan,source);if err!=nil{return nil,err}
    return &typedIRManualLocalResourcePlan{program:p,input:in,local:d,owner:owner,source:source,spec:source.spec,hand:hand},nil
}

func(r *typedIRManualLocalResourcePlan) revalidateInputs()error{
    if r!=nil&&r.ordinary!=nil{return r.ordinary.revalidatePlan(r)}
    if r==nil||r.program==nil||r.program.manualLocalResourcePlan!=r||r.source==nil||
        r.program.manualLocalResourceSource!=r.source||r.input==nil||r.local==nil||
        r.owner==nil||r.owner!=r.source.owner||!r.source.matchesProgram(r.program)||
        !reflect.DeepEqual(r.spec,r.source.spec){
        return fmt.Errorf("different retained actual local nominal resource input")
    }
    now,err:=prepareTypedIRManualLocalResourcePlan(r.program,r.input,r.local);if err!=nil{return err}
    if now.source!=r.source||now.owner!=r.owner||now.local!=r.local||now.input!=r.input||
        !reflect.DeepEqual(now.spec,r.spec)||len(now.hand)!=len(r.hand){
        return fmt.Errorf("different actual explicit local hand source plan")
    }
    for member,hand:=range r.hand{
        next:=now.hand[member]
        if hand==nil||next==nil||hand.member!=member||next.member!=member||
            hand.spec!=next.spec||hand.physical!=next.physical||!bytes.Equal(hand.raw,next.raw){
            return fmt.Errorf("changed actual explicit local resource handwritten input")
        }
    }
    return nil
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
    if p==nil||named==nil||p.manualLocalResourceSource==nil{return false}
    s:=p.manualLocalResourceSource
    return s.compiler==p.Compiler&&s.disposition!=nil&&p.localSourceDisposition==s.disposition&&
        s.disposition.compiler==s.compiler&&s.owner!=nil&&s.owner.Type!=nil&&s.disposition.generated(s.owner)&&
        s.named==named&&named.Obj()!=nil&&named.Obj().Pkg()==s.owner.Type&&
        s.disposition.checked(s.spec.Package)==s.owner&&
        (s.program==nil||s.matchesProgram(p))
}
