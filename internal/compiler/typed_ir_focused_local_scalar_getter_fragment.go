package compiler

// Private, report-only direct scalar pointer-receiver getter. The
// ordinary checked local body and existing ordinary method renderer
// own lowering and emission; this profile only reauthenticates the
// exact checked receiver, named field and returned scalar value.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
)

type typedIRFocusedScalarGetterPlan struct{
    sig *types.Signature
    owner *types.Named
    receiver *ast.Ident
    selector *ast.SelectorExpr
    field *types.Var
    ordinal int
    returned *ast.ReturnStmt
}
type typedIRFocusedScalarGetterProof struct{
    ReceiverSymbol IRSymbolID `json:"receiver_symbol"`
    ReceiverValue IRValueID `json:"receiver_value"`
    ReceiverPlace IRPlaceID `json:"receiver_place"`
    DerefPlace IRPlaceID `json:"deref_place"`
    FieldPlace IRPlaceID `json:"field_place"`
    FieldValue IRValueID `json:"field_value"`
    FieldOrdinal int `json:"field_ordinal"`
    FieldName string `json:"field_name"`
    FieldType string `json:"field_type"`
    FieldSource typedIRArchiveLocalIRSpan `json:"field_source"`
    ReturnValue IRValueID `json:"return_value"`
}
type typedIRFocusedLocalScalarGetterReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    Render typedIRFocusedMethodFragmentRenderData `json:"render"`
    Proof typedIRFocusedScalarGetterProof `json:"scalar_getter_proof"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
    PanicIdentityAuthority bool `json:"panic_identity_authority"`
    GoLayoutAuthority bool `json:"go_layout_authority"`
}
func typedIRFocusedScalarGetterAST(info *types.Info,sig *types.Signature,owner *types.Named,body *ast.BlockStmt)*typedIRFocusedScalarGetterPlan{
    if info==nil||sig==nil||owner==nil||body==nil||sig.Recv()==nil||sig.Variadic()||sig.Params().Len()!=0||
        sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||len(body.List)!=1||
        typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil}
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
    if !ok||!types.Identical(ptr.Elem(),owner)||owner.Origin()!=owner||owner.Obj()==nil||owner.Obj().Pkg()==nil||
        owner.Obj().Parent()!=owner.Obj().Pkg().Scope()||owner.Obj().Parent().Lookup(owner.Obj().Name())!=owner.Obj(){return nil}
    record,ok:=owner.Underlying().(*types.Struct)
    if !ok||record.NumFields()==0||record.NumFields()>128{return nil}
    ret,ok:=body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return nil}
    selector,ok:=ast.Unparen(ret.Results[0]).(*ast.SelectorExpr);if !ok{return nil}
    recv,ok:=ast.Unparen(selector.X).(*ast.Ident)
    if !ok||info.Uses[recv]!=sig.Recv()||!types.Identical(info.TypeOf(recv),sig.Recv().Type()){return nil}
    selected:=info.Selections[selector]
    if selected==nil||selected.Kind()!=types.FieldVal||len(selected.Index())!=1||
        !types.Identical(selected.Recv(),sig.Recv().Type()){return nil}
    ordinal:=selected.Index()[0]
    field,ok:=selected.Obj().(*types.Var)
    if !ok||!field.IsField()||field.Embedded()||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=field||
        info.Uses[selector.Sel]!=field||!types.Identical(info.TypeOf(selector),field.Type())||
        !types.Identical(field.Type(),sig.Results().At(0).Type()){return nil}
    basic,ok:=field.Type().Underlying().(*types.Basic)
    if !ok||basic.Info()&(types.IsBoolean|types.IsInteger)==0||irIsUntyped(field.Type()){return nil}
    return &typedIRFocusedScalarGetterPlan{sig:sig,owner:owner,receiver:recv,selector:selector,field:field,ordinal:ordinal,returned:ret}
}
func typedIRFocusedScalarGetterSource(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)*typedIRFocusedScalarGetterPlan{
    if root==nil||focus==nil||!focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root.row.ID||
        len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.Sites)!=0||len(focus.CutDeclarations)!=0{return nil}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||owner==nil{return nil}
    return typedIRFocusedScalarGetterAST(root.owner.Info,sig,owner,root.decl.Body)
}
func typedIRFocusedScalarGetterPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,plan *typedIRFocusedScalarGetterPlan)(*typedIRFocusedScalarGetterProof,error){
    fail:=func(reason string)(*typedIRFocusedScalarGetterProof,error){return nil,fmt.Errorf("unproved private scalar getter physical source: %s",reason)}
    if p==nil||b==nil||b.Program!=p||f==nil||info==nil||plan==nil||plan.sig==nil||plan.owner==nil||f.Decl==nil||f.Body==nil||
        f.Receiver==0||f.Entry!=1||len(f.Blocks)!=2||len(f.Params)!=0||len(f.Results)!=1||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
        len(f.Values)!=3||len(f.Places)!=4{return fail("exact private single getter frame")}
    actual,ok:=info.Defs[f.Decl.Name].(*types.Func)
    if !ok||actual.Type()!=plan.sig{return fail("exact checked getter method signature")}
    fresh:=typedIRFocusedScalarGetterAST(info,plan.sig,plan.owner,f.Body)
    if fresh==nil||*fresh!=*plan{return fail("same actual direct checked source getter")}
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    same:=func(id IRTypeID,want types.Type)bool{actual:=typ(id);return actual!=nil&&want!=nil&&types.Identical(actual,want)}
    symbol:=func(id IRSymbolID)bool{return id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id}
    recv:=plan.sig.Recv()
    if !symbol(f.Receiver)||b.locals[f.Instance][recv]!=f.Receiver{return fail("canonical per-instance receiver slot")}
    row:=p.Symbols[f.Receiver]
    if row.Object!=recv||row.Kind!=IRSymbolVar||row.Package!=f.Package||row.Global||row.External||!same(row.Type,recv.Type()){
        return fail("exact checked receiver storage type")}
    }
    if !symbol(f.Results[0]){return fail("exact checked scalar result ABI")}
    result:=p.Symbols[f.Results[0]]
    if b.locals[f.Instance][plan.sig.Results().At(0)]!=f.Results[0]||result.Object!=plan.sig.Results().At(0)||result.Kind!=IRSymbolVar||result.Package!=f.Package||result.Global||result.External||
        !same(result.Type,plan.field.Type()){return fail("exact checked scalar result ABI")}
    block:=f.Blocks[1]
    if block.ID!=1||len(block.Instrs)!=2||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
        len(block.Term.Inputs)!=1||len(block.Term.Targets)!=0||block.Term.Span!=p.SpanNode(plan.returned){return fail("exact direct getter return control")}
    recvOp,fieldOp:=block.Instrs[0],block.Instrs[1]
    load:=func(op IRInstr,sp IRSpan,goType types.Type)(IRValueID,IRPlaceID,bool){
        if op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Results)!=1||len(op.Places)!=1||op.Span!=sp||
            op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
            len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.BoundMask!=0||len(op.CompositeKeys)!=0||op.Token!=token.ILLEGAL||
            op.Constant!=nil||op.Index!=0||len(op.SelectCases)!=0||op.SelectDefault{return 0,0,false}
        v,pl:=op.Results[0],op.Places[0]
        if v==0||int(v)>=len(f.Values)||pl==0||int(pl)>=len(f.Places)||
            f.Values[v].ID!=v||f.Values[v].Span!=sp||f.Values[v].Type!=op.Type||
            f.Places[pl].ID!=pl||f.Places[pl].Type!=op.Type||!same(op.Type,goType){return 0,0,false}
        return v,pl,true
    }
    recvSpan,fieldSpan:=p.SpanNode(plan.receiver),p.SpanNode(plan.selector)
    rv,rp,ok:=load(recvOp,recvSpan,recv.Type())
    if !ok{return fail("exact sampled canonical receiver load")}
    fv,fp,ok:=load(fieldOp,fieldSpan,plan.field.Type())
    if !ok||rv==fv||rp==fp{return fail("exact sampled scalar field load")}
    slot,field:=f.Places[rp],f.Places[fp]
    if slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Receiver||slot.Span!=recvSpan||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||
        field.Kind!=IRPlaceField||field.Parent==0||int(field.Parent)>=len(f.Places)||field.Parent==rp||field.Parent==fp||
        field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=plan.ordinal||field.Span!=fieldSpan{
        return fail("exact sampled receiver and checked direct named field place")
    }
    deref:=f.Places[field.Parent]
    if deref.ID!=field.Parent||deref.Kind!=IRPlaceDeref||deref.Base!=rv||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||
        len(deref.Field)!=0||deref.Span!=fieldSpan||!same(deref.Type,plan.owner)||
        block.Term.Inputs[0]!=fv{return fail("exact direct receiver dereference and scalar return identity")}
    }
    return &typedIRFocusedScalarGetterProof{ReceiverSymbol:f.Receiver,ReceiverValue:rv,ReceiverPlace:rp,DerefPlace:deref.ID,
        FieldPlace:fp,FieldValue:fv,FieldOrdinal:plan.ordinal,FieldName:plan.field.Name(),
        FieldType:types.TypeString(plan.field.Type(),func(pkg *types.Package)string{return pkg.Path()}),
        FieldSource:typedIRArchiveLocalIRSpan{Known:true,Start:fieldSpan.Start,End:fieldSpan.End},ReturnValue:fv},nil
}

// Independently reconstruct the complete ordinary one-arm source
// custody from the already rechecked physical function. This is not
// an independent semantic oracle or alternative code generator.
func typedIRFocusedScalarGetterRendered(p *IRProgram,f *IRFunction,raw,digest string)error{
    fail:=func()error{return fmt.Errorf("different exact rendered private scalar getter")}
    if p==nil||f==nil||f.Entry!=1||len(f.Blocks)!=2||f.Receiver==0||len(f.Params)!=0||len(f.Results)!=1||len(f.Locals)!=0||
        len(f.Captures)!=0||len(raw)==0||len(raw)>64<<10||externalSHA([]byte(raw))!=digest{return fail()}
    e:=irRustEmitter{p:p,fn:f}
    trim:=func(s string)[]string{var out []string;for _,line:=range strings.Split(s,"\n"){if line=strings.TrimSpace(line);line!=""{out=append(out,line)}};return out}
    params,seen,err:=e.callableCaptureParams(f)
    if err!=nil||len(params)!=0||len(seen)!=0{return fail()}
    recv,err:=e.symbolRow(f.Receiver);if err!=nil{return err}
    rt,err:=e.rustType(recv.Type);if err!=nil{return err}
    result,err:=e.symbolRow(f.Results[0]);if err!=nil{return err}
    resultType,err:=e.rustType(result.Type);if err!=nil{return err}
    var pre strings.Builder
    fmt.Fprintf(&pre,"pub fn %s(mut %s: %s) -> %s {\n",e.unqualified(f.Symbol),e.local(f.Receiver),rt,irResultType([]string{resultType}))
    init,handled,err:=e.memorySlotInit(f.Receiver,e.local(f.Receiver))
    if err!=nil||!handled{return fail()}
    fmt.Fprintf(&pre,"let mut %s = %s;\n",e.local(f.Receiver),init)
    zero,err:=e.zero(result.Type);if err!=nil{return err}
    init,handled,err=e.memorySlotInit(f.Results[0],zero);if err!=nil||!handled{return fail()}
    fmt.Fprintf(&pre,"let mut %s: %s<%s> = %s;\n",e.local(f.Results[0]),e.slotCarrier(f.Results[0]),resultType,init)
    for _,v:=range f.Values[1:]{rt,e1:=e.rustType(v.Type);if e1!=nil{return e1};z,e1:=e.zero(v.Type);if e1!=nil{return e1}
        fmt.Fprintf(&pre,"let mut %s: %s = %s;\n",e.value(v.ID),rt,z)}
    fmt.Fprintf(&pre,"let mut pc: u32 = %d;\nloop {\n",f.Entry)
    pre.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n}\n")
    var arm strings.Builder
    block:=f.Blocks[1];e.block=block.ID
    for at,op:=range block.Instrs{e.instructionIndex=at;code,e1:=e.instruction(op);if e1!=nil{return e1};arm.WriteString(code)}
    code,err:=e.terminator(block.Term);if err!=nil{return err};arm.WriteString(code)
    return typedIRFocusedRootCutVerifyWholeDispatch(raw,digest,f.Entry,map[IRBlockID][]string{block.ID:trim(arm.String())},trim(pre.String()))
}

func typedIRObserveFocusedScalarGetterFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    local *typedIRArchiveDiagnosticLocalBodyReport,focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,
    plan *typedIRFocusedScalarGetterPlan)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private scalar getter renderer interrupted")}}()
    fresh:=typedIRFocusedScalarGetterSource(root,focus)
    if fresh==nil||plan==nil||*fresh!=*plan||budget==nil||p==nil||p.Compiler==nil||l==nil||l.c!=p.Compiler||
        b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||scope==nil||scope.program!=p||scope.root!=root||!scope.matchesBoundMethod(p,b,root.origin)||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Decl!=root.decl||f.Body!=root.decl.Body||len(b.Graph.Instances())!=1||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        local==nil||local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=0||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=1||local.Instructions!=2||local.Values!=2||local.Places!=3{
        return refuse("exact private checked no-call scalar getter root")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        !typedIRDiagnosticConcreteReceiver(p,f,inst)||p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||
        len(root.raw.raw)>8<<20||externalSHA(root.raw.raw)!=root.fileSHA{return refuse("exact checked getter instance/receiver/source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return refuse("same actual complete checked getter declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return refuse(err.Error())}
    if err=verifyTypedIRFunction(p,f);err!=nil{return refuse(err.Error())}
    proof,err:=typedIRFocusedScalarGetterPhysical(p,b,f,root.owner.Info,fresh)
    if err!=nil{return refuse(err.Error())}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodFragmentDataTypes(l,entries,p,f,root,fresh.sig.Recv().Type(),f.Signature,&metadata);err!=nil{return refuse(err.Error())}
    if len(metadata)!=0{return refuse("unexpected private scalar getter metadata scope")}
    rendered,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,nil,metadata,budget)
    if err!=nil{return refuse(err.Error())}
    if rendered==nil||len(rendered.Params)!=0||len(rendered.Results)!=1||len(rendered.RuntimeAssets)!=1||
        rendered.RuntimeAssets[0].Path!="go_memory.rs"||rendered.RuntimeAssets[0].SHA256!=externalSHA([]byte(genericMemoryRuntime)){
        return refuse("exact scalar getter ordinary ABI and private runtime assets")
    }
    if err=typedIRFocusedScalarGetterRendered(p,f,rendered.Rust,rendered.RustSHA256);err!=nil{return refuse(err.Error())}
    if err=budget.spendReceipt(1,proof.FieldName,proof.FieldType);err!=nil{return refuse(err.Error())}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",ScalarGetterReceipt:&typedIRFocusedLocalScalarGetterReceipt{
        Declaration:row,Render:*rendered,Proof:*proof}}
}
