package compiler

// A checked, selected-only local public method consumer. This is not a
// general interface carrier, dynamic dispatch, escape, or owner admission.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
)

type typedIROwnedSelectedPublicCallerRoles struct {
    Valid, Copy, Advance, Error string
}

type typedIROwnedSelectedPublicCallerSource struct {
    Declaration string `json:"declaration"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    GoSHA256 string `json:"go_sha256"`
    PublicInterface string `json:"public_interface"`
    SelectedConcrete string `json:"selected_concrete"`
    Members []typedIROwnedV11InterfaceMember `json:"members"`
    Samples int `json:"samples"`
    ErrorField string `json:"error_field"`
    ErrorOrdinal int `json:"error_ordinal"`
    ErrorNilSnapshotABI string `json:"error_nil_snapshot_abi"`
    CallerABI string `json:"caller_abi"`
    NeedsIndependentLiveSelectedClass bool `json:"needs_independent_live_selected_class"`
    NeedsIndependentMemberImplementations bool `json:"needs_independent_member_implementations"`
    NeedsIndependentErrorNilObservation bool `json:"needs_independent_error_nil_observation"`
    GeneralInterfaceBox bool `json:"general_interface_box"`
}

func typedIROwnedSelectedPublicCallerFor(p *IRProgram,manifest typedIROwnedV11Manifest,origin *types.Func,
    roles typedIROwnedSelectedPublicCallerRoles)(*typedIROwnedSelectedPublicCallerSource,error){
    fail:=func(reason string)(*typedIROwnedSelectedPublicCallerSource,error){return nil,fmt.Errorf("unproved checked selected public caller: %s",reason)}
    if p==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||p.ownedV7!=nil||p.Entry!=0||len(p.Functions)!=0{return fail("exact nonemitting actual source author")}
    roster,err:=typedIROwnedV11CheckedInterfaceRoster(p,manifest);if err!=nil{return nil,err}
    if roster==nil||roster.target==nil||roster.child==nil{return fail("actual checked complete public interface roster")}
    names:=[]string{roles.Valid,roles.Copy,roles.Advance,roles.Error}
    modes:=[]string{"observe_scalar","generated_method","operate_void","observe_error"}
    selected:=map[string]*types.Func{}
    source:=[]typedIROwnedV11InterfaceMember{}
    for i,name:=range names{
        if name==""||selected[name]!=nil{return fail("distinct exact selected public member roles")}
        var im *types.Func
        for m:=range roster.byMethod{if m.Name()==name{if im!=nil{return fail("ambiguous actual public member")};im=m}}
        if im==nil{return fail("missing actual public method")}
        count:=0
        for _,r:=range roster.Members{
            if r.Name!=name{continue};count++
            if r.Mode!=modes[i]||r.Source.origin!=roster.byMethod[im]||r.ConcreteID!=r.Source.ID||r.ABISHA256==""{return fail("different exact selected public member source mode")}
            source=append(source,r)
        }
        if count!=1{return fail("unique actual selected public member row")}
        selected[name]=im
    }
    pkg,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return nil,err}
    row,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return nil,err}
    sig,ok:=origin.Type().(*types.Signature)
    bs:=types.NewSlice(types.Typ[types.Uint8]);boolean:=types.Typ[types.Bool]
    if row.origin!=origin||row.Generic||!ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),roster.target){return fail("exact local checked public caller signature")}
    samples:=(sig.Results().Len()-2)/2
    if (samples!=1&&samples!=2)||sig.Results().Len()!=2*samples+2||len(decl.Body.List)!=3*samples+1||
        !types.Identical(sig.Results().At(2*samples).Type(),boolean)||!types.Identical(sig.Results().At(2*samples+1).Type(),boolean){
        return fail("exact bounded one or two local public caller sample signature and body")
    }
    for j:=0;j<samples;j++{if !types.Identical(sig.Results().At(2*j).Type(),boolean)||!types.Identical(sig.Results().At(2*j+1).Type(),bs){return fail("exact checked sampled bool/owned bytes result pair")}}
    recv:=sig.Params().At(0)
    callFor:=func(expr ast.Expr,role string,args int)(*ast.CallExpr,bool){
        call,ok:=ast.Unparen(expr).(*ast.CallExpr)
        if !ok||call.Ellipsis.IsValid()||len(call.Args)!=args{return nil,false}
        fn,sel:=typedIROwnedFactoryTarget(pkg.Info,call)
        if fn!=selected[role]||sel==nil||!typedIROwnedLifecycleLocal(pkg.Info,sel.X,recv){return nil,false}
        s:=pkg.Info.Selections[sel]
        return call,s!=nil&&s.Kind()==types.MethodVal&&s.Obj()==fn&&len(s.Index())==1&&types.Identical(s.Recv(),roster.target)
    }
    isNil:=func(expr ast.Expr)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&pkg.Info.Uses[id]==types.Universe.Lookup("nil")}
    bind:=func(stmt ast.Stmt,role string,result types.Type,args int)(*types.Var,*ast.CallExpr,bool){
        a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return nil,nil,false}
        id,ok:=a.Lhs[0].(*ast.Ident);if !ok{return nil,nil,false}
        v,ok:=pkg.Info.Defs[id].(*types.Var)
        if !ok||v==recv||!types.Identical(v.Type(),result){return nil,nil,false}
        c,ok:=callFor(a.Rhs[0],role,args)
        return v,c,ok&&types.Identical(pkg.Info.TypeOf(c),result)
    }
    saved:=[]*types.Var{}
    used:=map[*types.Var]bool{}
    for j:=0;j<samples;j++{
        initial,_,ok:=bind(decl.Body.List[3*j],roles.Valid,boolean,0)
        if !ok||used[initial]{return fail("actual ordered validity sample")}
        used[initial]=true
        owned,copyCall,ok:=bind(decl.Body.List[3*j+1],roles.Copy,bs,1)
        if !ok||used[owned]||!isNil(copyCall.Args[0]){return fail("actual ordered nil destination owned copy")}
        used[owned]=true
        advance,ok:=decl.Body.List[3*j+2].(*ast.ExprStmt);if !ok{return fail("actual direct discarded advance")}
        if _,ok=callFor(advance.X,roles.Advance,0);!ok{return fail("actual direct discarded advance")}
        saved=append(saved,initial,owned)
    }
    ret,ok:=decl.Body.List[3*samples].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=len(saved)+2{return fail("actual original saved local return roster")}
    for j,v:=range saved{if !typedIROwnedLifecycleLocal(pkg.Info,ret.Results[j],v){return fail("actual original saved local return order")}}
    after,ok:=callFor(ret.Results[len(saved)],roles.Valid,0);if !ok||!types.Identical(pkg.Info.TypeOf(after),boolean){return fail("actual post-advance validity")}
    cmp,ok:=ast.Unparen(ret.Results[len(saved)+1]).(*ast.BinaryExpr)
    if !ok||cmp.Op!=token.EQL||!isNil(cmp.Y){return fail("actual error-interface nil-only comparison")}
    ecall,ok:=callFor(cmp.X,roles.Error,0);if !ok||!types.Identical(pkg.Info.TypeOf(ecall),types.Universe.Lookup("error").Type()){return fail("actual error member")}
    // A nil-only observation is tied to the selected concrete Error
    // source returning one exact checked receiver field, not a text
    // comparison, arbitrary callback, or all error identities.
    errorOrigin:=roster.byMethod[selected[roles.Error]]
    ep,_,ed,err:=typedIROwnedLifecycleSource(p,errorOrigin);if err!=nil{return nil,err}
    es:=errorOrigin.Type().(*types.Signature)
    if len(ed.Body.List)!=1{return fail("exact original error observer field")}
    er,ok:=ed.Body.List[0].(*ast.ReturnStmt);if !ok||len(er.Results)!=1{return fail("exact original error observer field")}
    fieldExpr,ok:=ast.Unparen(er.Results[0]).(*ast.SelectorExpr)
    if !ok||!typedIROwnedLifecycleLocal(ep.Info,fieldExpr.X,es.Recv()){return fail("exact original error receiver")}
    fieldSelection:=ep.Info.Selections[fieldExpr]
    if fieldSelection==nil||fieldSelection.Kind()!=types.FieldVal||len(fieldSelection.Index())!=1||
        !types.Identical(fieldSelection.Recv(),es.Recv().Type()){return fail("exact direct original error field")}
    field,ok:=fieldSelection.Obj().(*types.Var);record,recOK:=roster.child.Underlying().(*types.Struct)
    ordinal:=fieldSelection.Index()[0]
    if !ok||!recOK||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=field||
        !types.Identical(field.Type(),types.Universe.Lookup("error").Type()){return fail("exact selected concrete error field object")}
    out:=&typedIROwnedSelectedPublicCallerSource{Declaration:row.ID,DeclarationSHA256:row.DeclarationSHA256,BodySHA256:row.BodySHA256,
        GoSHA256:row.GoSHA256,PublicInterface:roster.Target.ID,SelectedConcrete:roster.Child.ID,Members:source,Samples:samples,ErrorField:field.Name(),ErrorOrdinal:ordinal,
        NeedsIndependentLiveSelectedClass:true,NeedsIndependentMemberImplementations:true,NeedsIndependentErrorNilObservation:true}
    observer,err:=json.Marshal([]any{"go2rust-private-error-interface-nil-observation/v1",out.SelectedConcrete,
        source[3].ConcreteID,source[3].ABISHA256,source[3].Source.BodySHA256,out.ErrorField,out.ErrorOrdinal,"checked_read->Outcome<bool>"})
    if err!=nil{return nil,err};out.ErrorNilSnapshotABI=typedIRManualDigest(observer)
    parts:=[]any{"go2rust-checked-selected-public-caller/v2",out.Declaration,out.DeclarationSHA256,out.BodySHA256,
        out.PublicInterface,out.SelectedConcrete,out.Members,out.ErrorField,out.ErrorOrdinal,out.ErrorNilSnapshotABI}
    if samples==2{parts[0]="go2rust-checked-selected-public-caller/v3";parts=append(parts,samples)}
    raw,err:=json.Marshal(parts)
    if err!=nil{return nil,err};out.CallerABI=typedIRManualDigest(raw)
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return out,nil
}

// An independently authorized private observer role is separate from the
// source comparison ABI and later physical provider/effect admission.
type typedIROwnedSelectedPublicErrorNilBinding struct {
    SourceABI string
    QualifiedSymbol string
}

func typedIROwnedSelectedPublicErrorNilBindingSHA(b typedIROwnedSelectedPublicErrorNilBinding)(string,error){
    raw,err:=json.Marshal([]any{"go2rust-private-error-nil-observer-binding/v1",b.SourceABI,b.QualifiedSymbol})
    if err!=nil{return "",err};return typedIRManualDigest(raw),nil
}

type typedIROwnedSelectedPublicRenderNames struct {
    ChildModule, IteratorModule, HandModule string
    ValidWrapper, CopyWrapper, AdvanceHand, ErrorNilObserver string
}

// This rendering is only a private selected-successful-child carrier;
// it has no nil/dynamic equality/type assertion/escape or general method
// table. The caller and selected child must be independently admitted.
func typedIROwnedSelectedPublicCallerRust(s *typedIROwnedSelectedPublicCallerSource,n typedIROwnedSelectedPublicRenderNames,binding typedIROwnedSelectedPublicErrorNilBinding,authorizedBindingSHA string)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("unproved private selected public caller rendering")}
    if s==nil||s.GeneralInterfaceBox||!s.NeedsIndependentLiveSelectedClass||!s.NeedsIndependentMemberImplementations||
        !s.NeedsIndependentErrorNilObservation||!typedIRManualCanonicalDigest(binding.SourceABI)||binding.SourceABI!=s.ErrorNilSnapshotABI||!typedIRManualCanonicalDigest(authorizedBindingSHA)||len(s.Members)!=4||(s.Samples!=1&&s.Samples!=2){return fail()}
    for _,v:=range []string{n.ChildModule,n.IteratorModule,n.HandModule,n.ValidWrapper,n.CopyWrapper,n.AdvanceHand,n.ErrorNilObserver}{
        if !typedIROwnedLifecycleRustIdent(v){return fail()}
    }
    if n.ChildModule==n.IteratorModule||n.ChildModule==n.HandModule||n.IteratorModule==n.HandModule||
        n.ValidWrapper==n.CopyWrapper||n.AdvanceHand==n.ErrorNilObserver{return fail()}
    // The expected binding digest must come from the independently
    // authorized source/provider receipt, not proposed replacement names.
    actualBindingSHA,err:=typedIROwnedSelectedPublicErrorNilBindingSHA(binding)
    if err!=nil{return "",err}
    if actualBindingSHA!=authorizedBindingSHA||binding.QualifiedSymbol!="crate::"+n.HandModule+"::"+n.ErrorNilObserver{return fail()}
    var resultTypes []string
    for j:=0;j<s.Samples;j++{resultTypes=append(resultTypes,"bool","Slice<u8>")}
    resultTypes=append(resultTypes,"bool","bool")
    var out strings.Builder
    fmt.Fprintf(&out,`use crate::%s::Child;
use crate::generated_resource::RootRole;
use crate::go_memory::Slice;
use crate::go_native_owned_resource_lifecycle::{Outcome,ReceiverErrorPolicy,checked_derived_read,checked_derived_write};
use crate::go_native_readonly_snapshot::LocalResourceOperationFault;

// Private selected-success-only carrier, never a general Go interface.
pub(crate) struct SelectedPublic { child: Child }
pub(crate) fn selected(child: Child) -> SelectedPublic { SelectedPublic { child } }
fn policy() -> ReceiverErrorPolicy<RootRole> { ReceiverErrorPolicy { nil: None, retired: None } }
fn unproved<T>() -> Outcome<T, RootRole> {
    Outcome::Unsupported(LocalResourceOperationFault::Unsupported("unselected source error role in selected public caller"))
}
pub(crate) fn observe_public(it: &SelectedPublic, classes: &[usize]) -> Outcome<(%s), RootRole> {
`,n.ChildModule,strings.Join(resultTypes,", "))
    locals:=[]string{}
    for j:=0;j<s.Samples;j++{
        initial,key:="initial","key"
        if s.Samples==2{initial=fmt.Sprintf("initial%d",j);key=fmt.Sprintf("key%d",j)}
        locals=append(locals,initial,key)
        fmt.Fprintf(&out,`    let %s = match crate::%s::%s(&it.child) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => return unproved(),
        Outcome::Unsupported(fault) => return Outcome::Unsupported(fault),
    };
    let %s = match crate::%s::%s(&it.child, Slice::default(), classes) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => return unproved(),
        Outcome::Unsupported(fault) => return Outcome::Unsupported(fault),
    };
    match checked_derived_write(&it.child, policy(), policy(), crate::%s::%s) {
        Outcome::Success(()) => {},
        Outcome::SourceError(_) => return unproved(),
        Outcome::Unsupported(fault) => return Outcome::Unsupported(fault),
    }
`,initial,n.IteratorModule,n.ValidWrapper,key,n.IteratorModule,n.CopyWrapper,n.HandModule,n.AdvanceHand)
    }
    fmt.Fprintf(&out,`    let after = match crate::%s::%s(&it.child) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => return unproved(),
        Outcome::Unsupported(fault) => return Outcome::Unsupported(fault),
    };
    let error_nil = match checked_derived_read(&it.child, policy(), policy(), crate::%s::%s) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => return unproved(),
        Outcome::Unsupported(fault) => return Outcome::Unsupported(fault),
    };
    Outcome::Success((%s, after, error_nil))
}
`,n.IteratorModule,n.ValidWrapper,n.HandModule,n.ErrorNilObserver,strings.Join(locals,", "))
    return out.String(),nil
}
