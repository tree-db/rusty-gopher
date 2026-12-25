package compiler

// Explicit local resource hand ABI. The user owns the private State
// and exact Rust source. Generated operation bridges mediate only the
// checked pointer/scalar ABI, selected callback roots, and retirement.
// A hand fault is an unsupported qualification condition, never an
// invented canonical Go error. The first profile proves successful
// finite owner lifetimes; it claims neither host-error nor concurrency
// parity, and crate visibility is not a sandbox for user Rust.

import (
    "bytes"
    _ "embed"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "sort"
    "strings"
)

//go:embed runtime/go_native_local_resource.rs
var typedIRManualLocalResourceRuntime []byte

//go:embed runtime/go_native_local_inventory.rs
var typedIRManualLocalInventoryRuntime []byte

//go:embed runtime/go_native_readonly_snapshot.rs
var typedIRManualReadonlySnapshotRuntime []byte

const typedIRManualLocalResourceABIAsset = `#![forbid(unsafe_code)]
use crate::go_native_local_resource::LocalResourceFault;

// Explicit qualification failure, not a Go error value. User hand
// implementations may label an unsupported host/source condition,
// but cannot silently return a nil or fake checked Go error.
#[derive(Debug)]
pub(crate) enum Fault {
    State(LocalResourceFault),
    Unsupported(&'static str),
}
impl From<LocalResourceFault> for Fault {
    fn from(fault: LocalResourceFault) -> Self { Self::State(fault) }
}
`

func typedIRManualLocalResourceModule(r *typedIRManualLocalResourcePlan,m *typedIRManualLocalResourceMember)string{
    if r.ordinary==nil{return typedIRManualCapsuleLocalResourceModuleName(m.Role)}
    return typedIRManualOrdinaryResourceModuleName(r.id,m.Role)
}
func(e irRustEmitter) manualLocalResourceType(id IRTypeID)(string,bool,error){
    if e.p!=nil&&e.p.manualOrdinaryResources==nil{return e.capsuleLocalResourceType(id)}
    if e.p==nil||e.p.manualOrdinaryResources==nil||id==0||int(id)>=len(e.p.Types){return "",false,nil}
    input:=e.p.manualOrdinaryResources
    row:=e.p.Types[id]
    var r *typedIRManualLocalResourcePlan
    for _,source:=range input.sources{if row.Go==source.named{r=input.plans[source];break}}
    if r==nil{return "",false,nil}
    if input.program!=e.p||input.use==nil||input.use.planner!=e.interfaces||input.host==nil||
        r.program!=e.p||r.use==nil||input.use.resources[r.source]==nil||input.use.resources[r.source].base!=r.use||
        r.use.namedType!=id||row.ID!=id||row.Kind!=IRTypeNamed||row.Underlying!=0||
        !e.p.manualLocalResourceNominalTerminal(r.source.named)||r.source.construct==nil{
        return "",true,fmt.Errorf("unproved actual selected ordinary local opaque resource type terminal")
    }
    return "crate::go_native_local_resource::LocalResourceHeader<crate::"+
        typedIRManualLocalResourceModule(r,r.source.construct)+"::State>",true,nil
}

func typedIRManualLocalResourceRustScalar(p *IRProgram,e irRustEmitter,id IRTypeID,typ types.Type)(string,error){
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil||!types.Identical(p.Types[id].Go,typ){
        return "",fmt.Errorf("different actual selected local resource scalar ABI")
    }
    if _,ok:=typedIRManualLocalResourceScalar(typ);!ok{return "",fmt.Errorf("unsupported actual selected local resource scalar ABI")}
    return e.rustType(id)
}

type typedIRManualLocalResourceCallbackAsset struct{
    Role string `json:"role"`
    ID string `json:"id"`
    ABISHA256 string `json:"abi_sha256"`
    TargetSymbol IRSymbolID `json:"target_symbol"`
    TargetInstance IRInstanceID `json:"target_instance"`
    TargetRust string `json:"target_rust"`
}

type typedIRManualLocalResourceOperationAsset struct{
    Owner string `json:"owner"`
    Role string `json:"role"`
    Mode string `json:"mode"`
    ID string `json:"id"`
    ABISHA256 string `json:"abi_sha256"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    DeclarationStart int `json:"declaration_start"`
    DeclarationEnd int `json:"declaration_end"`
    BodyStart int `json:"body_start"`
    BodyEnd int `json:"body_end"`
    FunctionSymbol IRSymbolID `json:"function_symbol"`
    FunctionRust string `json:"function_rust"`
    Instance IRInstanceID `json:"instance"`
    Wrapper string `json:"wrapper"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    HandInput string `json:"hand_input"`
    HandSnapshot string `json:"hand_snapshot"`
    HandSHA256 string `json:"hand_sha256"`
    ResultContract string `json:"result_contract"`
    SourceRootRoles []string `json:"source_root_roles"`
    Callbacks []typedIRManualLocalResourceCallbackAsset `json:"callbacks"`
}

func(r *typedIRManualLocalResourcePlan) callbackAsset(e irRustEmitter,bound *typedIRManualLocalResourceBinding)(string,[]typedIRManualLocalResourceCallbackAsset,error){
    if r==nil||r.use==nil||bound==nil||bound.function==nil||bound.bindings!=r.use.bindings||
        bound.member==nil||r.use.shells[bound.function]!=bound.member{return "",nil,fmt.Errorf("different actual local resource callback asset owner")}
    found:=map[*typedIRManualLocalResourceMember]bool{}
    for _,row:=range r.use.callbackDemands{
        if row.owner!=bound.function.Instance{continue}
        target:=row.edge.Target
        if target==nil||target.Origin==nil||row.edge.Kind!="callback"||
            r.source.callbacks[target.Origin]!=target||r.use.callbackRoots[target]==nil||
            r.use.callbackRoots[target].Instance!=row.target{
            return "",nil,fmt.Errorf("different actual generated local resource callback demand")
        }
        found[target]=true
    }
    var out strings.Builder
    out.WriteString("pub(crate) struct Callbacks { _private: () }\nimpl Callbacks {\n")
    rows:=[]typedIRManualLocalResourceCallbackAsset{}
    for _,spec:=range r.source.spec.Callbacks{
        m:=r.source.byRole[spec.Role]
        if !found[m]{continue}
        delete(found,m)
        target:=r.use.callbackRoots[m]
        if target==nil||m==nil||!typedIRManualLocalResourceRole(m.Role)||target.Decl!=m.Decl||
            target.localResource!=nil||target.ManualAdapter!=0||target.Closure!=0||target.InitOwner||
            r.program.Function(target.Symbol)!=target||len(target.Params)!=m.Signature.Params().Len()||
            len(target.Results)!=m.Signature.Results().Len(){
            return "",nil,fmt.Errorf("different actual local resource generated callback shell")
        }
        args,names,results:=[]string{},[]string{},[]string{}
        for j,id:=range target.Params{
            if id==0||int(id)>=len(r.program.Symbols){return "",nil,fmt.Errorf("invalid actual callback formal")}
            ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,r.program.Symbols[id].Type,m.Signature.Params().At(j).Type())
            if err!=nil{return "",nil,err}
            name:=fmt.Sprintf("a%d",j);args=append(args,name+": "+ty);names=append(names,name)
        }
        for j,id:=range target.Results{
            if id==0||int(id)>=len(r.program.Symbols){return "",nil,fmt.Errorf("invalid actual callback result")}
            ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,r.program.Symbols[id].Type,m.Signature.Results().At(j).Type())
            if err!=nil{return "",nil,err}
            results=append(results,ty)
        }
        rust:=e.symbol(target.Symbol)
        fmt.Fprintf(&out,"    pub(crate) fn callback_%s(&self%s) -> %s { %s(%s) }\n",
            m.Role,typedIRManualLocalResourceComma(args),irResultType(results),rust,strings.Join(names,", "))
        rows=append(rows,typedIRManualLocalResourceCallbackAsset{m.Role,m.ID,m.ABI,target.Symbol,target.Instance,rust})
    }
    if len(found)!=0{return "",nil,fmt.Errorf("unowned actual local resource callback asset")}
    out.WriteString("}\n")
    return out.String(),rows,nil
}

func typedIRManualLocalResourceComma(xs []string)string{
    if len(xs)==0{return ""}
    return ", "+strings.Join(xs,", ")
}

func(r *typedIRManualLocalResourcePlan) wrapper(e irRustEmitter,bound *typedIRManualLocalResourceBinding)([]byte,[]typedIRManualLocalResourceCallbackAsset,string,[]string,error){
    if r!=nil&&r.ordinary==nil{
        raw,callbacks,contract,err:=r.capsuleWrapper(e,bound)
        return raw,callbacks,contract,[]string{},err
    }
    fail:=func(msg string)([]byte,[]typedIRManualLocalResourceCallbackAsset,string,[]string,error){return nil,nil,"",nil,fmt.Errorf("%s",msg)}
    if r==nil||r.ordinary==nil||r.ordinary.host==nil||bound==nil||bound.plan!=r||bound.function==nil||
        bound.member==nil||r.use==nil||r.use.shells[bound.function]!=bound.member||
        r.shells[bound.function.Symbol]!=bound{return fail("different actual ordinary local resource wrapper binding")}
    if err:=verifyTypedIRManualLocalResourceBody(r.program,bound.function);err!=nil{return nil,nil,"",nil,err}
    m:=bound.member
    if !typedIRManualLocalResourceRole(m.Role)||r.source.members[m.Origin]!=m||r.source.construct==nil{return fail("different selected ordinary resource wrapper owner")}
    callbackCode,callbacks,err:=r.callbackAsset(e,bound)
    if err!=nil{return nil,nil,"",nil,err}
    var out strings.Builder
    mod:=typedIRManualLocalResourceModule(r,m)
    fmt.Fprintf(&out,"#[path = \"%s_source.rs\"]\nmod source;\n",mod)
    readonly:=r.source.readonly!=nil
    if readonly{out.WriteString("pub(crate) use crate::go_native_readonly_snapshot::LocalResourceOperationFault as Fault;\n")}else{
        out.WriteString("pub(crate) use crate::go_manual_local_resource_abi::Fault;\n")
    }
    if typedIRManualLocalResourceConstructMode(m.Mode){out.WriteString("pub(crate) use source::State;\n")}else{
        fmt.Fprintf(&out,"pub(crate) type State = crate::%s::State;\n",typedIRManualLocalResourceModule(r,r.source.construct))
    }
    out.WriteString(callbackCode)
    params,names:=[]string{},[]string{}
    offset:=0
    if m.Signature.Recv()!=nil{
        if len(bound.formalTypes)==0||bound.formalTypes[0]!=r.use.pointerType{return fail("different actual local resource receiver ABI")}
        ty,err:=e.rustType(bound.formalTypes[0]);if err!=nil{return nil,nil,"",nil,err}
        params=append(params,"receiver: "+ty);offset=1
        if m.Mode!="retire"{out.WriteString("pub(crate) type Receiver<'a> = crate::go_native_local_resource::LocalResourceRef<'a, State>;\n")}
    }
    if len(bound.formalTypes)!=offset+m.Signature.Params().Len(){return fail("different actual local resource formal ABI")}
    for j:=0;j<m.Signature.Params().Len();j++{
        ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,bound.formalTypes[j+offset],m.Signature.Params().At(j).Type())
        if err!=nil{return nil,nil,"",nil,err}
        fmt.Fprintf(&out,"pub(crate) type Arg%d = %s;\n",j,ty)
        name:=fmt.Sprintf("a%d",j)
        params=append(params,fmt.Sprintf("%s: Arg%d",name,j));names=append(names,name)
    }
    results:=[]string{}
    for _,id:=range bound.results{
        ty,err:=e.rustType(id);if err!=nil{return nil,nil,"",nil,err};results=append(results,ty)
    }
    actual:=irResultType(results)
    errorResult:=len(bound.results)==1&&types.Identical(m.Signature.Results().At(0).Type(),types.Universe.Lookup("error").Type())
    contract:="owned_scalar"
    callbacksArg:="Callbacks { _private: () }"
    args:=append(append([]string{},names...),callbacksArg)
    panicFault:=".unwrap_or_else(|fault| panic!(\"unsupported explicit local resource operation: {:?}\", fault))"
    resultExpr:="value"
    rootRoles:=[]string{}
    roots:=r.ordinary.host.memberRoots[m]
    emitSourceRoots:=func()error{
        if !readonly||len(roots)==0{return fmt.Errorf("missing readonly operation-specific source error root roster")}
        out.WriteString("#[allow(non_camel_case_types)]\npub(crate) enum SourceRoot {\n")
        for _,root:=range roots{
            if root==nil||root.owner!=r.source||root.root==nil||!typedIRManualLocalResourceRole(root.spec.Role)||
                root.root.symbol==0||root.errorMethod==0{return fmt.Errorf("different canonical source error role")}
            rootRoles=append(rootRoles,root.spec.Role)
            fmt.Fprintf(&out,"    Role_%s,\n",root.spec.Role)
        }
        out.WriteString("}\npub(crate) type Outcome<T> = crate::go_native_readonly_snapshot::LocalResourceOutcome<T, SourceRoot>;\n")
        return nil
    }
    emitFailure:=func(first string){
        for _,root:=range roots{
            fmt.Fprintf(&out,"        Outcome::SourceError(SourceRoot::Role_%s) => (%s, %s.with(|slot| slot.load())),\n",
                root.spec.Role,first,e.symbol(root.root.symbol))
        }
        out.WriteString("        Outcome::Unsupported(fault) => panic!(\"unsupported explicit local resource operation: {:?}\", fault),\n    }\n}\n")
    }
    switch m.Mode{
    case "construct":
        if readonly||offset!=0||len(bound.results)!=1||bound.results[0]!=r.use.pointerType||m!=r.source.construct||len(roots)!=0{return fail("different actual local resource constructor ABI")}
        contract="fresh_resource_pointer"
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let state = source::invoke(%s)%s;\n",strings.Join(args,", "),panicFault)
        out.WriteString("    crate::go_native_local_resource::new_local_resource(state)\n}\n")
    case "construct_checked":
        if !readonly||m!=r.source.construct||offset!=0||len(bound.results)!=2||bound.results[0]!=r.use.pointerType||
            !typedIRImmutableTextErrorType(r.program,bound.results[1]){return fail("different actual guarded local resource constructor ABI")}
        if err:=emitSourceRoots();err!=nil{return nil,nil,"",nil,err}
        contract="fresh_resource_pointer_or_canonical_source_error"
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    match source::invoke(%s) {\n",strings.Join(args,", "))
        out.WriteString("        Outcome::Success(state) => (crate::go_native_local_resource::new_local_resource(state), crate::go_interface::InterfaceValue::nil()),\n")
        emitFailure("crate::go_memory::Ptr::default()")
    case "operation":
        if offset!=1||len(bound.results)!=1||len(roots)!=0{return fail("different actual local resource scalar operation receiver")}
        if errorResult{contract="successful_checked_nil_error_only";resultExpr="crate::go_interface::InterfaceValue::nil()";out.WriteString("pub(crate) type Result0 = ();\n")}else{
            ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,bound.results[0],m.Signature.Results().At(0).Type())
            if err!=nil{return nil,nil,"",nil,err}
            fmt.Fprintf(&out,"pub(crate) type Result0 = %s;\n",ty)
        }
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let value = crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(sample%s))%s;\n",
            typedIRManualLocalResourceComma(args),panicFault)
        fmt.Fprintf(&out,"    %s\n}\n",resultExpr)
    case "operation_void":
        if !readonly||offset!=1||len(bound.results)!=0||len(roots)!=0{return fail("different actual local resource void ABI")}
        contract="scoped_void"
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(sample%s))%s;\n}\n",typedIRManualLocalResourceComma(args),panicFault)
    case "read_view":
        if !readonly||m!=r.source.readonly.Read||offset!=1||len(bound.results)!=2||
            !typedIRImmutableTextErrorType(r.program,bound.results[1])||
            !types.Identical(r.program.Types[bound.results[0]].Go,types.NewSlice(types.Typ[types.Byte])){return fail("different actual readonly borrowed view ABI")}
        if err:=emitSourceRoots();err!=nil{return nil,nil,"",nil,err}
        contract="same_backing_readonly_view_or_canonical_source_error"
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    match crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(sample%s)) {\n",typedIRManualLocalResourceComma(args))
        out.WriteString("        Outcome::Success(view) => (crate::go_native_readonly_snapshot::materialize_readonly_view(view), crate::go_interface::InterfaceValue::nil()),\n")
        emitFailure("crate::go_memory::Slice::default()")
    case "retire":
        if offset!=1||len(names)!=0||!errorResult||m!=r.source.retire||len(roots)!=0{return fail("different actual local resource retirement ABI")}
        contract="consumed_state_successful_checked_nil_error_only"
        out.WriteString("pub(crate) type Result0 = ();\n")
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let state = crate::go_native_local_resource::take_local_resource_state(&receiver)%s.expect(\"unsupported repeated local resource retirement\");\n",panicFault)
        fmt.Fprintf(&out,"    source::invoke(state, %s)%s;\n",callbacksArg,panicFault)
        out.WriteString("    crate::go_interface::InterfaceValue::nil()\n}\n")
    default:return fail("unknown actual local resource wrapper mode")
    }
    return []byte(out.String()),callbacks,contract,rootRoles,nil
}

func renderTypedIRManualLocalResourceInvoke(e irRustEmitter,i IRInstr)(string,error){
    if e.p!=nil&&e.p.manualOrdinaryResources==nil{return renderTypedIRCapsuleLocalResourceInvoke(e,i)}
    if e.p==nil||e.p.manualOrdinaryResources==nil||e.fn==nil||i.Op!=IRManualLocalResourceInvoke||
        e.interfaces==nil||e.interfaces.program!=e.p{return "",irUnsupported(i.Span,"missing actual ordinary resource invocation renderer")}
    r:=e.p.localResourcePlanForMember(e.fn.localResource)
    input:=e.p.manualOrdinaryResources
    if r==nil||input.use==nil||input.host==nil||r.use==nil||input.use.resources[r.source]==nil||
        input.use.resources[r.source].base!=r.use||r.use.planner!=e.interfaces{return "",irUnsupported(i.Span,"different actual ordinary resource invocation owner")}
    bound:=r.shells[e.fn.Symbol]
    if bound==nil||r.use.shells[e.fn]!=bound.member{return "",irUnsupported(i.Span,"different actual ordinary resource operation owner")}
    if err:=verifyTypedIRManualLocalResourceBody(e.p,e.fn);err!=nil{return "",err}
    if !typedIRSameManualInstruction(i,e.fn.Blocks[e.fn.Entry].Instrs[len(bound.formals)]){
        return "",irUnsupported(i.Span,"different actual local resource invocation and verified shell")
    }
    args:=[]string{}
    for _,v:=range i.Inputs{args=append(args,"("+e.value(v)+").clone()")}
    return e.callableAssign(i,"crate::"+typedIRManualLocalResourceModule(r,bound.member)+"::call("+strings.Join(args,", ")+")")
}

// Explicit v5 selected capsule-only resource rendering. Ordinary wrapper
// ownership, source roots and physical receipt are independently unchanged.
func(e irRustEmitter) capsuleLocalResourceType(id IRTypeID)(string,bool,error){
    if e.p==nil||e.p.manualLocalResourcePlan==nil||id==0||int(id)>=len(e.p.Types){return "",false,nil}
    r:=e.p.manualLocalResourcePlan
    row:=e.p.Types[id]
    if r.source==nil||row.Go!=r.source.named{return "",false,nil}
    if r.program!=e.p||r.use==nil||r.dual==nil||r.use.program!=e.p||r.use.planner!=e.interfaces||
        r.dual.local!=r.use||r.dual.planner!=e.interfaces||r.use.namedType!=id||
        row.ID!=id||row.Kind!=IRTypeNamed||row.Underlying!=0||!e.p.manualLocalResourceNominalTerminal(r.source.named)||
        r.source.construct==nil||!typedIRManualLocalResourceRole(r.source.construct.Role){
        return "",true,fmt.Errorf("unproved actual selected local opaque resource type terminal")
    }
    // Preserve the ordinary Go pointer root and cloneable private
    // header only. No raw private record fields/default State are emitted.
    return "crate::go_native_local_resource::LocalResourceHeader<crate::"+
        typedIRManualLocalResourceModule(r,r.source.construct)+"::State>",true,nil
}

type typedIRManualCapsuleLocalResourceOperationAsset struct{
    Role string `json:"role"`
    Mode string `json:"mode"`
    ID string `json:"id"`
    ABISHA256 string `json:"abi_sha256"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    DeclarationStart int `json:"declaration_start"`
    DeclarationEnd int `json:"declaration_end"`
    BodyStart int `json:"body_start"`
    BodyEnd int `json:"body_end"`
    FunctionSymbol IRSymbolID `json:"function_symbol"`
    Instance IRInstanceID `json:"instance"`
    Wrapper string `json:"wrapper"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    HandInput string `json:"hand_input"`
    HandSnapshot string `json:"hand_snapshot"`
    HandSHA256 string `json:"hand_sha256"`
    ResultContract string `json:"result_contract"`
    Callbacks []typedIRManualLocalResourceCallbackAsset `json:"callbacks"`
}

func(r *typedIRManualLocalResourcePlan) capsuleWrapper(e irRustEmitter,bound *typedIRManualLocalResourceBinding)([]byte,[]typedIRManualLocalResourceCallbackAsset,string,error){
    if r==nil||r.ordinary!=nil||r.source==nil||r.source.readonly!=nil||bound==nil||bound.plan!=r||bound.function==nil||bound.member==nil||r.use==nil||
        r.use.shells[bound.function]!=bound.member||r.shells[bound.function.Symbol]!=bound||
        len(bound.results)!=1{return nil,nil,"",fmt.Errorf("different actual checked local resource wrapper binding")}
    if err:=verifyTypedIRManualLocalResourceBody(r.program,bound.function);err!=nil{return nil,nil,"",err}
    m:=bound.member
    if !typedIRManualLocalResourceRole(m.Role)||r.source.members[m.Origin]!=m||r.source.construct==nil{
        return nil,nil,"",fmt.Errorf("different actual selected local resource wrapper owner")
    }
    callbackCode,callbacks,err:=r.callbackAsset(e,bound)
    if err!=nil{return nil,nil,"",err}
    var out strings.Builder
    mod:=typedIRManualLocalResourceModule(r,m)
    fmt.Fprintf(&out,"#[path = \"%s_source.rs\"]\nmod source;\n",mod)
    out.WriteString("pub(crate) use crate::go_manual_local_resource_abi::Fault;\n")
    if m.Mode=="construct"{
        out.WriteString("pub(crate) use source::State;\n")
    }else{
        fmt.Fprintf(&out,"pub(crate) type State = crate::%s::State;\n",typedIRManualLocalResourceModule(r,r.source.construct))
    }
    out.WriteString(callbackCode)
    params,names:=[]string{},[]string{}
    offset:=0
    if m.Signature.Recv()!=nil{
        if len(bound.formalTypes)==0||bound.formalTypes[0]!=r.use.pointerType{return nil,nil,"",fmt.Errorf("different actual local resource receiver ABI")}
        ty,err:=e.rustType(bound.formalTypes[0]);if err!=nil{return nil,nil,"",err}
        params=append(params,"receiver: "+ty);offset=1
        if m.Mode=="operation"{
            out.WriteString("pub(crate) type Receiver<'a> = crate::go_native_local_resource::LocalResourceRef<'a, State>;\n")
        }
    }
    if len(bound.formalTypes)!=offset+m.Signature.Params().Len(){return nil,nil,"",fmt.Errorf("different actual local resource formal ABI")}
    for j:=0;j<m.Signature.Params().Len();j++{
        ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,bound.formalTypes[j+offset],m.Signature.Params().At(j).Type())
        if err!=nil{return nil,nil,"",err}
        fmt.Fprintf(&out,"pub(crate) type Arg%d = %s;\n",j,ty)
        name:=fmt.Sprintf("a%d",j)
        params=append(params,fmt.Sprintf("%s: Arg%d",name,j));names=append(names,name)
    }
    actual,err:=e.rustType(bound.results[0])
    if err!=nil{return nil,nil,"",err}
    errorResult:=types.Identical(m.Signature.Results().At(0).Type(),types.Universe.Lookup("error").Type())
    contract:="owned_scalar"
    callbacksArg:="Callbacks { _private: () }"
    args:=append(append([]string{},names...),callbacksArg)
    panicFault:=".unwrap_or_else(|fault| panic!(\"unsupported explicit local resource operation: {:?}\", fault))"
    resultExpr:="value"
    switch m.Mode{
    case "construct":
        if offset!=0||bound.results[0]!=r.use.pointerType||m!=r.source.construct{return nil,nil,"",fmt.Errorf("different actual local resource constructor ABI")}
        contract="fresh_resource_pointer"
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let state = source::invoke(%s)%s;\n",strings.Join(args,", "),panicFault)
        out.WriteString("    crate::go_native_local_resource::new_local_resource(state)\n}\n")
    case "operation":
        if offset!=1{return nil,nil,"",fmt.Errorf("different actual local resource operation receiver")}
        if errorResult{
            contract="successful_checked_nil_error_only";resultExpr="crate::go_interface::InterfaceValue::nil()"
            out.WriteString("pub(crate) type Result0 = ();\n")
        }else{
            ty,err:=typedIRManualLocalResourceRustScalar(r.program,e,bound.results[0],m.Signature.Results().At(0).Type())
            if err!=nil{return nil,nil,"",err}
            fmt.Fprintf(&out,"pub(crate) type Result0 = %s;\n",ty)
        }
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let value = crate::go_native_local_resource::with_local_resource_ref(&receiver, |sample| source::invoke(sample%s))%s;\n",
            typedIRManualLocalResourceComma(args),panicFault)
        fmt.Fprintf(&out,"    %s\n}\n",resultExpr)
    case "retire":
        if offset!=1||len(names)!=0||!errorResult||m!=r.source.retire{return nil,nil,"",fmt.Errorf("different actual local resource retirement ABI")}
        contract="consumed_state_successful_checked_nil_error_only"
        out.WriteString("pub(crate) type Result0 = ();\n")
        fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n",strings.Join(params,", "),actual)
        fmt.Fprintf(&out,"    let state = crate::go_native_local_resource::take_local_resource_state(&receiver)%s.expect(\"unsupported repeated local resource retirement\");\n",panicFault)
        fmt.Fprintf(&out,"    source::invoke(state, %s)%s;\n",callbacksArg,panicFault)
        out.WriteString("    crate::go_interface::InterfaceValue::nil()\n}\n")
    default:return nil,nil,"",fmt.Errorf("unknown actual local resource wrapper mode")
    }
    return []byte(out.String()),callbacks,contract,nil
}

func renderTypedIRCapsuleLocalResourceInvoke(e irRustEmitter,i IRInstr)(string,error){
    if e.p==nil||e.p.manualLocalResourcePlan==nil||e.fn==nil||i.Op!=IRManualLocalResourceInvoke||
        e.interfaces==nil||e.interfaces.program!=e.p{return "",irUnsupported(i.Span,"missing actual local resource invocation renderer")}
    r:=e.p.manualLocalResourcePlan
    bound:=r.shells[e.fn.Symbol]
    if bound==nil||r.use==nil||r.dual==nil||r.use.planner!=e.interfaces||r.dual.local!=r.use||
        r.dual.planner!=e.interfaces||r.use.shells[e.fn]!=bound.member{
        return "",irUnsupported(i.Span,"different actual final dual resource operation owner")
    }
    if err:=verifyTypedIRManualLocalResourceBody(e.p,e.fn);err!=nil{return "",err}
    if !typedIRSameManualInstruction(i,e.fn.Blocks[e.fn.Entry].Instrs[len(bound.formals)]){
        return "",irUnsupported(i.Span,"different actual local resource invocation and verified shell")
    }
    args:=[]string{}
    for _,v:=range i.Inputs{args=append(args,"("+e.value(v)+").clone()")}
    return e.callableAssign(i,"crate::"+typedIRManualLocalResourceModule(r,bound.member)+"::call("+strings.Join(args,", ")+")")
}

func(r *typedIRManualLocalResourcePlan) rustAssets(e irRustEmitter)(map[string][]byte,error){
    if r==nil||r.program!=e.p||r.program.manualLocalResourcePlan!=r||r.source==nil||r.use==nil||r.dual==nil||
        r.use.source!=r.source||r.use.planner!=e.interfaces||r.dual.local!=r.use||r.dual.planner!=e.interfaces||
        r.program.manualResourcePlan==nil||r.dual.outer!=r.program.manualResourcePlan.use||
        r.input==nil||r.input.plan==nil||!r.input.plan.localV5()||len(r.shells)!=len(r.source.members)||
        len(typedIRManualLocalResourceRuntime)==0||len(typedIRManualLocalInventoryRuntime)==0{
        return nil,fmt.Errorf("missing actual final explicit dual resource asset authority")
    }
    if err:=r.revalidateInputs();err!=nil{return nil,err}
    if err:=verifyTypedIRManualLocalResourceProgram(r.program);err!=nil{return nil,err}
    use,err:=r.use.receipt();if err!=nil{return nil,err}
    dual,err:=r.dual.receipt();if err!=nil{return nil,err}
    out:=map[string][]byte{
        "src/go_native_local_resource.rs":append([]byte(nil),typedIRManualLocalResourceRuntime...),
        "src/go_native_local_inventory.rs":append([]byte(nil),typedIRManualLocalInventoryRuntime...),
        "src/go_manual_local_resource_abi.rs":[]byte(typedIRManualLocalResourceABIAsset),
    }
    rows:=[]typedIRManualCapsuleLocalResourceOperationAsset{}
    for _,spec:=range r.source.spec.Operations{
        m:=r.source.byRole[spec.Role]
        if m==nil||m.Operation!=spec{return nil,fmt.Errorf("different actual local resource operation asset roster")}
        hand:=r.hand[m]
        if hand==nil||hand.member!=m||hand.spec!=spec||typedIRManualDigest(hand.raw)!=spec.RustSHA256{
            return nil,fmt.Errorf("different actual local resource hand source")
        }
        var bound *typedIRManualLocalResourceBinding
        for f,member:=range r.use.shells{
            if member!=m{continue}
            if bound!=nil||r.shells[f.Symbol]==nil{return nil,fmt.Errorf("duplicate or missing actual local resource shell asset")}
            bound=r.shells[f.Symbol]
        }
        if bound==nil{return nil,fmt.Errorf("missing actual entered local resource operation")}
        wrapper,callbacks,contract,err:=r.capsuleWrapper(e,bound);if err!=nil{return nil,err}
        base:="src/"+typedIRManualLocalResourceModule(r,m)
        w,h:=base+".rs",base+"_source.rs"
        if _,ok:=out[w];ok{return nil,fmt.Errorf("duplicate actual local resource wrapper")}
        if _,ok:=out[h];ok{return nil,fmt.Errorf("duplicate actual local resource hand snapshot")}
        out[w],out[h]=wrapper,append([]byte(nil),hand.raw...)
        rows=append(rows,typedIRManualCapsuleLocalResourceOperationAsset{m.Role,m.Mode,m.ID,m.ABI,m.GoFile,
            spec.GoSHA256,spec.DeclarationSHA256,spec.BodySHA256,m.DeclarationStart,m.DeclarationEnd,m.BodyStart,m.BodyEnd,
            bound.function.Symbol,bound.function.Instance,w,typedIRManualDigest(wrapper),spec.RustFile,h,typedIRManualDigest(hand.raw),contract,callbacks})
    }
    receipt,err:=json.MarshalIndent(struct{
        Schema string `json:"schema"`
        Kind string `json:"kind"`
        Package string `json:"go_package"`
        NominalType string `json:"nominal_type"`
        GoFile string `json:"go_file"`
        GoSHA256 string `json:"go_sha256"`
        TypeSHA256 string `json:"type_sha256"`
        TypeStart int `json:"type_start"`
        TypeEnd int `json:"type_end"`
        Operations []typedIRManualCapsuleLocalResourceOperationAsset `json:"operations"`
        StateRuntimeSHA256 string `json:"state_runtime_sha256"`
        InventoryRuntimeSHA256 string `json:"inventory_runtime_sha256"`
        FaultABISHA256 string `json:"fault_abi_sha256"`
        Use any `json:"actual_local_use"`
        Dual any `json:"actual_dual_use"`
    }{"go2rust-manual-local-resources/receipt-v1",r.spec.Kind,r.spec.Package,r.spec.Type,r.spec.GoFile,r.spec.GoSHA256,
        r.spec.TypeSHA256,r.source.typeStart,r.source.typeEnd,rows,typedIRManualDigest(typedIRManualLocalResourceRuntime),
        typedIRManualDigest(typedIRManualLocalInventoryRuntime),typedIRManualDigest([]byte(typedIRManualLocalResourceABIAsset)),use,dual},"","  ")
    if err!=nil{return nil,err}
    out["go2rust-manual-local-resources.json"]=append(receipt,'\n')
    return out,nil
}

func appendTypedIRManualLocalResourceAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if e.p==nil||e.p.manualLocalResourcePlan==nil{return nil}
    if root==nil||out==nil{return fmt.Errorf("missing actual local resource asset output")}
    r:=e.p.manualLocalResourcePlan
    assets,err:=r.rustAssets(e);if err!=nil{return err}
    for path:=range assets{if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual explicit local resource asset")}}
    for path,raw:=range assets{out[path]=raw}
    root.WriteString("mod go_native_local_resource;\nmod go_native_local_inventory;\nmod go_manual_local_resource_abi;\n")
    for _,spec:=range r.source.spec.Operations{fmt.Fprintf(root,"mod %s;\n",typedIRManualLocalResourceModule(r,r.source.byRole[spec.Role]))}
    return nil
}

func verifyTypedIRManualLocalResourceAssets(e irRustEmitter,out map[string][]byte)error{
    if e.p==nil||e.p.manualLocalResourcePlan==nil{return nil}
    assets,err:=e.p.manualLocalResourcePlan.rustAssets(e);if err!=nil{return err}
    for path,raw:=range assets{if !bytes.Equal(raw,out[path]){return fmt.Errorf("different actual local resource emitted asset: %s",path)}}
    for path:=range out{
        if strings.HasPrefix(path,"src/manual_local_resource_")||path=="src/go_native_local_resource.rs"||
            path=="src/go_native_local_inventory.rs"||path=="src/go_manual_local_resource_abi.rs"||
            path=="go2rust-manual-local-resources.json"{
            if assets[path]==nil{return fmt.Errorf("unowned actual local resource emitted asset")}
        }
    }
    return nil
}

func(r *typedIRManualLocalResourcePlan) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||r.use==nil||r.dual==nil||r.dual.local!=r.use||add==nil{return fmt.Errorf("missing actual local resource operation site proof")}
    for _,site:=range r.use.sites{
        if site==nil||site.member==nil||site.function==nil||site.expression==nil||site.target==nil||
            site.target.localResource!=site.member||r.use.shells[site.target]!=site.member{
            return fmt.Errorf("different actual local resource operation site")
        }
        role:="local-resource-"+site.member.Role
        if site.member.Mode!="construct"{
            if err:=add(site.function,site.block,site.receiverIndex,site.expression,role+"-receiver");err!=nil{return err}
        }
        if err:=add(site.function,site.block,site.index,site.expression,role);err!=nil{return err}
    }
    root:=r.use.root
    if root==nil||root.construct==nil||root.retire==nil||root.construct.expression==nil||root.retire.expression==nil{
        return fmt.Errorf("missing actual local resource owner storage")
    }
    if err:=add(root.construct.function,root.construct.block,root.store,root.construct.expression,"local-resource-construct-store");err!=nil{return err}
    if err:=add(root.retire.function,root.retire.block,root.retireStore,root.retire.expression,"local-resource-retire-store");err!=nil{return err}
    shared:=0
    for _,edge:=range r.use.forwards{
        if edge.location.function==nil||edge.expression==nil{return fmt.Errorf("missing actual local resource positional forwarding site")}
        if err:=add(edge.location.function,edge.location.block,edge.loadIndex,edge.expression,"local-resource-forward-receiver");err!=nil{return err}
        common:=false
        for _,pair:=range r.dual.shared{
            if pair.local.location!=edge.location{continue}
            if common||pair.local.argument!=edge.argument||pair.local.loadIndex!=edge.loadIndex||
                pair.local.sample!=edge.sample||pair.local.expression!=edge.expression||pair.outer.expression!=edge.expression||
                pair.outer.location!=edge.location||pair.outer.argument==edge.argument||pair.outer.loadIndex==edge.loadIndex{
                return fmt.Errorf("different actual common dual resource invoke capture")
            }
            common=true;shared++
        }
        // The same ordinary physical invocation is already captured
        // once by the legacy outer resource. Its two distinct samples
        // and positional roles remain in the exact dual use receipt.
        if !common{
            if err:=add(edge.location.function,edge.location.block,edge.location.index,edge.expression,"local-resource-forward-invoke");err!=nil{return err}
        }
    }
    if shared!=len(r.dual.shared){return fmt.Errorf("different actual common dual resource physical invoke census")}
    return nil
}

// The final capsule receipt binds the actual resource asset paths and
// bytes already checked by verifyTypedIRManualLocalResourceAssets.
// Keep an explicit local resource group separate from the old Pager
// assets; no inference from a filename creates operation authority.
func(r *typedIRManualLocalResourcePlan) receiptAssets(out map[string][]byte)([]typedIRDependencyCapsuleFileReceipt,string,error){
    if r==nil||r.source==nil||r.use==nil||r.dual==nil||r.dual.local!=r.use{return nil,"",fmt.Errorf("missing actual final local resource asset roster")}
    roles:=map[string]string{
        "src/go_native_local_resource.rs":"local_resource_state_runtime",
        "src/go_native_local_inventory.rs":"local_resource_inventory_runtime",
        "src/go_manual_local_resource_abi.rs":"local_resource_fault_abi",
        "go2rust-manual-local-resources.json":"local_resource_receipt",
    }
    for _,spec:=range r.source.spec.Operations{
        m:=r.source.byRole[spec.Role]
        if m==nil{return nil,"",fmt.Errorf("different actual local resource asset receipt member")}
        base:="src/"+typedIRManualLocalResourceModule(r,m)
        if roles[base+".rs"]!=""||roles[base+"_source.rs"]!=""{return nil,"",fmt.Errorf("duplicate actual local resource receipt path")}
        roles[base+".rs"]="local_resource_wrapper"
        roles[base+"_source.rs"]="local_resource_hand_snapshot"
    }
    paths:=make([]string,0,len(roles))
    for path:=range roles{paths=append(paths,path)}
    sort.Strings(paths)
    rows:=[]typedIRDependencyCapsuleFileReceipt{}
    for _,path:=range paths{
        raw,ok:=out[path]
        if !ok||len(raw)==0{return nil,"",fmt.Errorf("missing actual local resource output asset: %s",path)}
        rows=append(rows,typedIRDependencyCapsuleFileReceipt{path,typedIRManualDigest(raw),len(raw),roles[path]})
    }
    digest:=typedIRManualDigest(out["go2rust-manual-local-resources.json"])
    if !typedIRManualCanonicalDigest(digest){return nil,"",fmt.Errorf("missing actual local resource output receipt digest")}
    return rows,digest,nil
}
