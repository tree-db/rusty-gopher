package compiler

import (
    "bytes"
    _ "embed"
    "encoding/json"
    "fmt"
    "strconv"
    "strings"
)

//go:embed runtime/go_native_readonly_resource.rs
var typedIRManualResourceRuntime []byte

const typedIRManualResourceHandleType="crate::go_memory::Ptr<crate::go_native_readonly_resource::ReadOnlyResourceHeader>"
const typedIRManualResourceErrorType="crate::go_interface::InterfaceValue"
const typedIRManualResourceSliceType="crate::go_memory::Slice<u8>"
const typedIRManualResourceModule="crate::go_native_readonly_resource"

type typedIRManualResourceABI struct {
    receiver bool
    params,results []string
    handValue string
}

func typedIRManualResourceABIForRole(role string)(typedIRManualResourceABI,error){
    switch role{
    case "open":return typedIRManualResourceABI{false,[]string{"Vec<u8>","i64"},[]string{typedIRManualResourceHandleType,typedIRManualResourceErrorType},typedIRManualResourceModule+"::ReadOnlyResourceHandle"},nil
    case "set_verify":return typedIRManualResourceABI{true,[]string{"bool"},nil,"()"},nil
    case "count":return typedIRManualResourceABI{true,nil,[]string{"u64"},"u64"},nil
    case "get":return typedIRManualResourceABI{true,[]string{"u64"},[]string{typedIRManualResourceSliceType,typedIRManualResourceErrorType},typedIRManualResourceSliceType},nil
    case "close":return typedIRManualResourceABI{true,nil,[]string{typedIRManualResourceErrorType},"()"},nil
    }
    return typedIRManualResourceABI{},fmt.Errorf("unknown explicit manual resource ABI")
}

func renderTypedIRManualResourceCall(e irRustEmitter,site *typedIRManualResourceSite,i IRInstr)(string,error){
    if e.p==nil||e.fn==nil||site==nil||site.member==nil||site.program!=e.p||site.function!=e.fn||
        e.p.manualResourcePlan==nil||site.source!=e.p.manualResourcePlan.source{return "",fmt.Errorf("different actual resource call emitter")}
    role:=site.member.Spec.Role
    abi,err:=typedIRManualResourceABIForRole(role);if err!=nil{return "",err}
    inputs:=append([]string(nil),abi.params...)
    if abi.receiver{inputs=append([]string{typedIRManualResourceHandleType},inputs...)}
    if len(inputs)!=len(i.Inputs)||len(i.Results)!=0&&len(i.Results)!=len(abi.results){return "",fmt.Errorf("different actual resource call result/argument count")}
    args:=make([]string,0,len(inputs))
    for j,v:=range i.Inputs{
        id,err:=e.valueType(v);if err!=nil{return "",err}
        actual,err:=e.rustType(id);if err!=nil{return "",err}
        if actual!=inputs[j]{return "",fmt.Errorf("different actual checked resource argument type")}
        args=append(args,e.value(v)+".clone()")
    }
    for j,v:=range i.Results{
        id,err:=e.valueType(v);if err!=nil{return "",err}
        actual,err:=e.rustType(id);if err!=nil{return "",err}
        if actual!=abi.results[j]{return "",fmt.Errorf("different actual checked resource result type")}
    }
    call:="crate::manual_resource_"+role+"::call("+strings.Join(args,", ")+")"
    if len(i.Results)==0{return "let _ = "+call+";\n",nil}
    if len(i.Results)==1{return e.value(i.Results[0])+" = "+call+";\n",nil}
    var out strings.Builder
    names:=make([]string,len(i.Results))
    for j:=range names{names[j]="resource_result_"+strconv.Itoa(j)}
    out.WriteString("{ let "+irTuple(names)+" = "+call+";\n")
    for j,v:=range i.Results{out.WriteString(e.value(v)+" = "+names[j]+";\n")}
    out.WriteString("}\n")
    return out.String(),nil
}

func typedIRManualResourceWrapper(role string)([]byte,error){
    abi,err:=typedIRManualResourceABIForRole(role);if err!=nil{return nil,err}
    var out strings.Builder
    fmt.Fprintf(&out,"// Generated stable checked resource ABI; handwritten operation stays separate.\n#[forbid(unsafe_code)]\n#[path = %s]\nmod source;\n",quote("manual_resource_"+role+"_source.rs"))
    fmt.Fprintf(&out,"use %s::{ResourceOutcome, ResourceSourceError};\n",typedIRManualResourceModule)
    var params,formals,args []string
    if abi.receiver{
        fmt.Fprintf(&out,"pub(crate) type Receiver<'a> = %s::ReadOnlyResourceRef<'a>;\n",typedIRManualResourceModule)
        formals=append(formals,"receiver: "+typedIRManualResourceHandleType)
        params=append(params,"Receiver<'a>")
        args=append(args,"view")
    }
    for j,ty:=range abi.params{
        name,arg:="Arg"+strconv.Itoa(j),"a"+strconv.Itoa(j)
        fmt.Fprintf(&out,"pub(crate) type %s = %s;\n",name,ty)
        params=append(params,name);formals=append(formals,arg+": "+ty);args=append(args,arg)
    }
    fmt.Fprintf(&out,"pub(crate) type Result = %s::ResourceOutcome<%s>;\n",typedIRManualResourceModule,abi.handValue)
    quantifier:=""
    if abi.receiver{quantifier="for<'a> "}
    fmt.Fprintf(&out,"const IMPLEMENTATION: %sfn(%s) -> Result = source::invoke;\n",quantifier,strings.Join(params,", "))
    fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(formals,", "),irResultType(abi.results))
    invoke:="IMPLEMENTATION("+strings.Join(args,", ")+")"
    if abi.receiver{invoke=typedIRManualResourceModule+"::with_resource_ref(&receiver, |view| "+invoke+")"}
    fmt.Fprintf(&out,"    match %s {\n",invoke)
    nilError:=typedIRManualResourceErrorType+"::nil()"
    switch role{
    case "open":
        fmt.Fprintf(&out,"        ResourceOutcome::Success(value) => (value, %s),\n",nilError)
        out.WriteString("        ResourceOutcome::SourceError(ResourceSourceError::FileSize) => (Default::default(), crate::go_manual_resource_errors::load_file_size()),\n")
    case "get":
        fmt.Fprintf(&out,"        ResourceOutcome::Success(value) => (value, %s),\n",nilError)
        out.WriteString("        ResourceOutcome::SourceError(ResourceSourceError::OutOfBounds) => (Default::default(), crate::go_manual_resource_errors::load_out_of_bounds()),\n")
    case "set_verify","count":
        out.WriteString("        ResourceOutcome::Success(value) => value,\n")
    case "close":
        fmt.Fprintf(&out,"        ResourceOutcome::Success(()) => %s,\n",nilError)
    }
    out.WriteString("        ResourceOutcome::SourceError(_) => panic!(\"manual resource returned a source error outside its explicit operation contract\"),\n")
    out.WriteString("        ResourceOutcome::Unsupported(error) => panic!(\"manual readonly resource outside qualified source scope: {:?}\", error),\n")
    out.WriteString("    }\n}\n")
    return []byte(out.String()),nil
}

type typedIRManualResourceAssetRow struct{
    Role string `json:"role"`
    DeclarationID string `json:"declaration_id"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    DeclarationStart int `json:"declaration_start"`
    DeclarationEnd int `json:"declaration_end"`
    BodyStart int `json:"body_start"`
    BodyEnd int `json:"body_end"`
    RustInput string `json:"rust_input"`
    WrapperPath string `json:"wrapper_path"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    HandPath string `json:"hand_path"`
    HandSHA256 string `json:"hand_sha256"`
}

type typedIRManualResourceRootRow struct{
    Role string `json:"role"`
    Variable string `json:"variable"`
    Unit string `json:"unit"`
    ProofSHA256 string `json:"proof_sha256"`
    TextSHA256 string `json:"text_sha256"`
}

func(r *preparedTypedIRDependencyCapsules) resourceErrorRootModule()([]byte,[]typedIRManualResourceRootRow,error){
    if r==nil||r.resource==nil||r.final==nil||r.textErrors==nil||r.textErrors.errorMethod==0||
        len(r.final.resourceRoots)!=2{return nil,nil,fmt.Errorf("missing actual selected resource error-root proof")}
    var out strings.Builder
    out.WriteString("// Generated original source-owned error identity slots.\nuse std::cell::RefCell;\nuse crate::go_interface::InterfaceValue;\n")
    rows:=[]typedIRManualResourceRootRow{}
    for _,role:=range []string{"file_size","out_of_bounds"}{
        var root *typedIRManualResourceErrorRoot
        for _,candidate:=range r.final.resourceRoots{
            if candidate!=nil&&candidate.role==role{
                if root!=nil{return nil,nil,fmt.Errorf("duplicate actual resource error-root role")}
                root=candidate
            }
        }
        if root==nil||root.sourceOwner!=r.resource.owner||root.variable==nil||root.variable.Pkg()!=r.resource.owner.Package.Type||
            !typedIRManualCanonicalDigest(root.proofSHA)||root.id==""{return nil,nil,fmt.Errorf("different actual source-owned resource error root")}
        values:=make([]string,len(root.text))
        for j,v:=range root.text{values[j]=strconv.Itoa(int(v))}
        slot:="ROOT_"+strings.ToUpper(role)
        fmt.Fprintf(&out,"thread_local! { static %s: RefCell<Option<InterfaceValue>> = RefCell::new(None); }\n",slot)
        fmt.Fprintf(&out,"pub(crate) fn init_%s() {\n    %s.with(|cell| {\n        let mut slot = cell.borrow_mut();\n        assert!(slot.is_none(), \"repeated original resource error initialization\");\n        *slot = Some(crate::go_interface_std::new_text_error(vec![%s], %s));\n    });\n}\n",
            role,slot,strings.Join(values,", "),irStdMethod(r.textErrors.errorMethod))
        fmt.Fprintf(&out,"pub(crate) fn load_%s() -> InterfaceValue {\n    %s.with(|cell| cell.borrow().as_ref().expect(\"original resource error not initialized\").clone())\n}\n",role,slot)
        rows=append(rows,typedIRManualResourceRootRow{role,root.variable.Name(),root.id,root.proofSHA,typedIRManualDigest(root.text)})
    }
    return []byte(out.String()),rows,nil
}

func(r *preparedTypedIRDependencyCapsules) manualResourceAssets()(map[string][]byte,error){
    if r==nil||r.resource==nil||r.resource!=r.program.manualResourcePlan||r.resource.use==nil||r.final==nil||
        len(typedIRManualResourceRuntime)==0{return nil,fmt.Errorf("missing final actual manual resource output authority")}
    source:=r.resource.source
    if source==nil||source.named==nil||len(source.byRole)!=len(typedIRManualResourceRoles){return nil,fmt.Errorf("different actual manual resource source owner")}
    errors,roots,err:=r.resourceErrorRootModule();if err!=nil{return nil,err}
    out:=map[string][]byte{"src/go_native_readonly_resource.rs":append([]byte(nil),typedIRManualResourceRuntime...),"src/go_manual_resource_errors.rs":errors}
    rows:=[]typedIRManualResourceAssetRow{}
    for _,role:=range typedIRManualResourceRoles{
        member,hand:=source.byRole[role],r.resource.hand[role]
        if member==nil||hand==nil||member.Spec!=hand.spec||typedIRManualDigest(hand.raw)!=member.Spec.RustSHA256{
            return nil,fmt.Errorf("different actual manual resource input body")
        }
        wrapper,err:=typedIRManualResourceWrapper(role);if err!=nil{return nil,err}
        wrapperPath,handPath:="src/manual_resource_"+role+".rs","src/manual_resource_"+role+"_source.rs"
        out[wrapperPath],out[handPath]=wrapper,append([]byte(nil),hand.raw...)
        rows=append(rows,typedIRManualResourceAssetRow{role,member.ID,member.GoFile,member.Spec.GoSHA256,
            member.Spec.DeclarationSHA256,member.Spec.BodySHA256,member.DeclarationStart,member.DeclarationEnd,
            member.BodyStart,member.BodyEnd,member.Spec.RustFile,wrapperPath,typedIRManualDigest(wrapper),
            handPath,typedIRManualDigest(hand.raw)})
    }
    schema:="go2rust-manual-resources/receipt-v1"
    var carrier *typedIRManualResourceCarrierReceipt
    var physical []typedIRManualResourceCarrierPhysicalSite
    if r.resource.spec.ViewCarrierMode!=""{
        if r.resource.spec.ViewCarrierMode!=typedIRManualResourceLocalRecordViewMode||
            r.resource.use.views==nil||r.resource.use.views.carriers==nil||r.carrierPhysical==nil{
            return nil,fmt.Errorf("missing actual readonly resource carrier emission proof")
        }
        schema="go2rust-manual-resources/receipt-v2"
        carrier=&r.resource.use.views.carriers.receipt
        physical,err=r.carrierPhysical.receipt();if err!=nil{return nil,err}
    }
    receipt,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        Package string `json:"go_package"`
        NominalType string `json:"nominal_type"`
        GoFile string `json:"go_file"`
        GoSHA256 string `json:"go_sha256"`
        TypeSHA256 string `json:"type_sha256"`
        TypeStart int `json:"type_start"`
        TypeEnd int `json:"type_end"`
        Operations []typedIRManualResourceAssetRow `json:"operations"`
        ErrorRoots []typedIRManualResourceRootRow `json:"error_roots"`
        KernelSHA256 string `json:"kernel_sha256"`
        ErrorBridgeSHA256 string `json:"error_bridge_sha256"`
        Scope string `json:"scope"`
        ViewCarrierMode string `json:"view_carrier_mode,omitempty"`
        ViewCarrier *typedIRManualResourceCarrierReceipt `json:"view_carrier,omitempty"`
        ViewCarrierPhysicalSites []typedIRManualResourceCarrierPhysicalSite `json:"view_carrier_physical_sites,omitempty"`
    }{schema,r.resource.spec.Package,r.resource.spec.Type,r.resource.spec.GoFile,
      r.resource.spec.GoSHA256,r.resource.spec.TypeSHA256,source.typeStart,source.typeEnd,rows,roots,
      typedIRManualDigest(typedIRManualResourceRuntime),typedIRManualDigest(errors),
      "explicit fixed-unit readonly snapshot; no general live mmap, fault or writer parity",
      r.resource.spec.ViewCarrierMode,carrier,physical},"","  ")
    if err!=nil{return nil,err}
    out["go2rust-manual-resources.json"]=append(receipt,'\n')
    return out,nil
}

// Scalar resources have no physical body-dependent sidecar and keep
// their original early asset phase. A local record carrier has a
// nonempty checked source site census which can only become physical
// after the ordinary function/terminator emission.
func typedIRManualResourceAssetPhase(carrier,afterBodies bool)bool{
    return carrier==afterBodies
}

func(r *preparedTypedIRDependencyCapsules) appendManualResourceAssetMap(out map[string][]byte)error{
    if out==nil{return fmt.Errorf("missing actual manual resource output map")}
    assets,err:=r.manualResourceAssets();if err!=nil{return err}
    for path:=range assets{
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate actual explicit resource asset")}
    }
    for path,raw:=range assets{out[path]=raw}
    return nil
}

func appendTypedIRManualResourceAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if e.p==nil||e.p.manualResourcePlan==nil{return nil}
    r:=e.p.dependencyCapsuleProgram
    if root==nil||out==nil||r==nil||r.planner!=e.interfaces||r.resource!=e.p.manualResourcePlan{
        return fmt.Errorf("different actual resource asset emitter")
    }
    carrier:=r.resource.spec.ViewCarrierMode!=""
    if carrier&&(r.resource.spec.ViewCarrierMode!=typedIRManualResourceLocalRecordViewMode||
        !r.started||r.finished||r.carrierPhysical==nil||r.carrierPhysical.program!=r||
        len(r.carrierPhysical.expected)==0||len(r.carrierPhysical.emitted)!=0){
        return fmt.Errorf("different actual pending resource carrier physical asset phase")
    }
    if typedIRManualResourceAssetPhase(carrier,false){
        if err:=r.appendManualResourceAssetMap(out);err!=nil{return err}
    }
    // These declarations need no physical Rust receipt and stay in
    // precisely the same root-module position for both resource modes.
    root.WriteString("mod go_native_readonly_resource;\nmod go_manual_resource_errors;\n")
    for _,role:=range typedIRManualResourceRoles{fmt.Fprintf(root,"mod manual_resource_%s;\n",role)}
    return nil
}

// Called only after the actual counterpart bytes and physical operation
// census exist, before the same final asset/sidecar verification. No
// incomplete carrier receipt or placeholder is emitted in the early phase.
func(r *preparedTypedIRDependencyCapsules) appendManualResourceAssetsAfterBodies(out map[string][]byte)error{
    if r==nil||r.resource==nil{return nil}
    carrier:=r.resource.spec.ViewCarrierMode!=""
    if !typedIRManualResourceAssetPhase(carrier,true){return nil}
    if !r.started||r.finished||r.program==nil||r.program.dependencyCapsuleProgram!=r||
        r.program.manualResourcePlan!=r.resource||r.resource.spec.ViewCarrierMode!=typedIRManualResourceLocalRecordViewMode||
        r.carrierPhysical==nil||r.carrierPhysical.program!=r{
        return fmt.Errorf("different actual completed resource carrier physical asset phase")
    }
    // Retain the full exact source census, physical ranges and receipt
    // guard. A missing or stale operation still refuses output.
    if err:=r.verifyCarrierPhysical(out);err!=nil{return err}
    return r.appendManualResourceAssetMap(out)
}

func(r *preparedTypedIRDependencyCapsules) verifyManualResourceAssets(out map[string][]byte)error{
    if r==nil||r.resource==nil{return nil}
    expected,err:=r.manualResourceAssets();if err!=nil{return err}
    for path,raw:=range expected{
        if !bytes.Equal(raw,out[path]){return fmt.Errorf("different actual manual resource output asset: %s",path)}
    }
    for path:=range out{
        if strings.HasPrefix(path,"src/manual_resource_")||path=="src/go_native_readonly_resource.rs"||
            path=="src/go_manual_resource_errors.rs"||path=="go2rust-manual-resources.json"{
            if expected[path]==nil{return fmt.Errorf("unowned actual manual resource output asset")}
        }
    }
    return nil
}
