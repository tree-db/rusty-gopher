package compiler

// Checked nonescaping observation of two retained original slice fields.
// This is not the original slice-return ABI, a general borrowed view, or
// an executable owner/provider/lifetime admission.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIROwnedRetainedBoundsField struct {
    Name string `json:"name"`
    Ordinal int `json:"ordinal"`
}

type typedIROwnedRetainedBoundsSource struct {
    SelectedConcrete string `json:"selected_concrete"`
    Method, Caller typedIRDiagnosticDeclaration
    Fields []typedIROwnedRetainedBoundsField `json:"fields"`
    SourceABI string `json:"source_abi"`
    ObserverABI string `json:"observer_abi"`
    NeedsIndependentLiveOwner bool `json:"needs_independent_live_owner"`
    NeedsIndependentRetainedDescriptorObservation bool `json:"needs_independent_retained_descriptor_observation"`
    NeedsIndependentSourceBoundInputReceipt bool `json:"needs_independent_source_bound_input_receipt"`
    NeedsIndependentRawStringBytes bool `json:"needs_independent_raw_string_bytes"`
    FullSliceReturnAdmission bool `json:"full_slice_return_admission"`
}

func typedIROwnedRetainedBoundsSourceFor(p *IRProgram,selected *types.Named,method,caller *types.Func,fields [2]*types.Var)(*typedIROwnedRetainedBoundsSource,error){
    fail:=func(reason string)(*typedIROwnedRetainedBoundsSource,error){return nil,fmt.Errorf("unproved nonescaping retained bounds source: %s",reason)}
    if p==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||p.ownedV7!=nil||p.Entry!=0||len(p.Functions)!=0||
        selected==nil||method==nil||caller==nil||method==caller||fields[0]==nil||fields[1]==nil||fields[0]==fields[1]{
        return fail("exact nonemitting selected source and distinct original fields")
    }
    nominal,ok:=typedIROwnedLifecycleNominal(selected);if !ok{return fail("exact selected concrete nominal")}
    record,ok:=selected.Underlying().(*types.Struct);if !ok{return fail("exact selected concrete struct")}
    bs:=types.NewSlice(types.Typ[types.Uint8]);boolean:=types.Typ[types.Bool];integer:=types.Typ[types.Int];str:=types.Typ[types.String]
    receiverType:=types.NewPointer(selected)
    mp,mf,md,err:=typedIROwnedLifecycleSource(p,method);if err!=nil{return nil,err}
    original,err:=typedIRDiagnosticDeclarationFor(p,mf,md);if err!=nil{return nil,err}
    ms,ok:=method.Type().(*types.Signature)
    if !ok||original.origin!=method||original.Generic||ms.Recv()==nil||!types.Identical(ms.Recv().Type(),receiverType)||
        ms.Variadic()||ms.Params().Len()!=0||ms.Results().Len()!=2||len(md.Body.List)!=1||
        !types.Identical(ms.Results().At(0).Type(),bs)||!types.Identical(ms.Results().At(1).Type(),bs){return fail("exact direct two-slice original method")}
    ret,ok:=md.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=2{return fail("exact direct original return pair")}
    fieldRows:=[]typedIROwnedRetainedBoundsField{}
    for j,e:=range ret.Results{
        sel,ok:=ast.Unparen(e).(*ast.SelectorExpr)
        if !ok||!typedIROwnedLifecycleLocal(mp.Info,sel.X,ms.Recv()){return fail("actual original method receiver")}
        checked:=mp.Info.Selections[sel]
        if checked==nil||checked.Kind()!=types.FieldVal||checked.Obj()!=fields[j]||!types.Identical(checked.Recv(),receiverType)||len(checked.Index())!=1{
            return fail("exact original direct retained slice field identity")
        }
        ordinal:=checked.Index()[0]
        if ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=fields[j]||fields[j].Embedded()||
            !types.Identical(fields[j].Type(),bs)||!types.Identical(mp.Info.TypeOf(e),bs){return fail("exact checked original field ordinal and slice type")}
        fieldRows=append(fieldRows,typedIROwnedRetainedBoundsField{fields[j].Name(),ordinal})
    }
    cp,cf,cd,err:=typedIROwnedLifecycleSource(p,caller);if err!=nil{return nil,err}
    callerRow,err:=typedIRDiagnosticDeclarationFor(p,cf,cd);if err!=nil{return nil,err}
    cs,ok:=caller.Type().(*types.Signature)
    if !ok||callerRow.origin!=caller||callerRow.Generic||cs.Recv()!=nil||cs.Variadic()||cs.Params().Len()!=1||
        !types.Identical(cs.Params().At(0).Type(),receiverType)||cs.Results().Len()!=8||len(cd.Body.List)!=2{return fail("exact concrete-only local descriptor observer")}
    for j,t:=range []types.Type{boolean,integer,integer,str,boolean,integer,integer,str}{if !types.Identical(cs.Results().At(j).Type(),t){return fail("exact observed nil/length/capacity/raw string result types")}}
    bind,ok:=cd.Body.List[0].(*ast.AssignStmt)
    if !ok||bind.Tok!=token.DEFINE||len(bind.Lhs)!=2||len(bind.Rhs)!=1{return fail("exact two local descriptors")}
    call,ok:=ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=0{return fail("exact original selected method call")}
    target,sel:=typedIROwnedFactoryTarget(cp.Info,call)
    if target!=method||sel==nil||!typedIROwnedLifecycleLocal(cp.Info,sel.X,cs.Params().At(0)){return fail("exact selected caller receiver and original Domain method")}
    selection:=cp.Info.Selections[sel]
    if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||len(selection.Index())!=1||
        !types.Identical(selection.Recv(),receiverType){return fail("exact actual direct selected method selection")}
    locals:=[]*types.Var{}
    for _,lhs:=range bind.Lhs{
        id,ok:=lhs.(*ast.Ident);if !ok{return fail("exact original local descriptor variable")}
        v,ok:=cp.Info.Defs[id].(*types.Var)
        if !ok||v==cs.Params().At(0)||!types.Identical(v.Type(),bs){return fail("actual checked new local descriptor")}
        locals=append(locals,v)
    }
    if locals[0]==locals[1]{return fail("distinct original local descriptors")}
    observed,ok:=cd.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(observed.Results)!=8{return fail("actual exact local observation return roster")}
    isNil:=func(e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&cp.Info.Uses[id]==types.Universe.Lookup("nil")}
    builtin:=func(e ast.Expr,name string,v *types.Var,t types.Type)bool{
        c,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||c.Ellipsis.IsValid()||len(c.Args)!=1{return false}
        fn,ok:=ast.Unparen(c.Fun).(*ast.Ident)
        return ok&&cp.Info.Uses[fn]==types.Universe.Lookup(name)&&typedIROwnedLifecycleLocal(cp.Info,c.Args[0],v)&&types.Identical(cp.Info.TypeOf(e),t)
    }
    uses:=map[*types.Var]int{}
    for j,v:=range locals{
        slot:=4*j
        cmp,ok:=ast.Unparen(observed.Results[slot]).(*ast.BinaryExpr)
        if !ok||cmp.Op!=token.EQL||!typedIROwnedLifecycleLocal(cp.Info,cmp.X,v)||!isNil(cmp.Y)||
            !types.Identical(cp.Info.TypeOf(cmp),boolean)||
            !builtin(observed.Results[slot+1],"len",v,integer)||!builtin(observed.Results[slot+2],"cap",v,integer)||
            !builtin(observed.Results[slot+3],"string",v,str){return fail("actual ordered nil/len/cap/string observations of exact local")}
    }
    for _,obj:=range cp.Info.Uses{for _,v:=range locals{if obj==v{uses[v]++}}}
    for _,v:=range locals{if uses[v]!=4{return fail("local descriptors do not escape or change")}}
    raw,err:=json.Marshal([]any{"go2rust-checked-original-retained-bound-fields/v1",nominal,original.ID,original.DeclarationSHA256,original.BodySHA256,
        callerRow.ID,callerRow.DeclarationSHA256,callerRow.BodySHA256,fieldRows})
    if err!=nil{return nil,err};sourceABI:=typedIRManualDigest(raw)
    raw,err=json.Marshal([]any{"go2rust-private-retained-bound-observation/v2",sourceABI,fieldRows,
        "checked_derived_read+independent_source_bound_input_receipt->Outcome<(Option<(owned_bytes,source_cap)>,Option<(owned_bytes,source_cap)>)>"})
    if err!=nil{return nil,err}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return &typedIROwnedRetainedBoundsSource{SelectedConcrete:nominal,Method:original,Caller:callerRow,Fields:fieldRows,SourceABI:sourceABI,
        ObserverABI:typedIRManualDigest(raw),NeedsIndependentLiveOwner:true,NeedsIndependentRetainedDescriptorObservation:true,NeedsIndependentSourceBoundInputReceipt:true,NeedsIndependentRawStringBytes:true},nil
}
