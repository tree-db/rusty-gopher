package compiler

// Private report-only emission of the exact sampled formal receiver
// mutation profile. No general projected write/stock/ordinary authority.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
)

type typedIRFocusedLocalFormalMutationMethodFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    Mutation typedIRArchiveLocalFormalReceiverMutationReport `json:"formal_receiver_mutation"`
    ReceiverTypeDeclaration typedIRFocusedFormalReceiverTypeDeclaration `json:"receiver_type_declaration"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

type typedIRFocusedFormalReceiverTypeDeclaration struct{
    GoType string `json:"go_type"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoStart int `json:"go_start"`
    GoEnd int `json:"go_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
}

// The original selected receiver TypeSpec is the stable source identity
// for any later independent same-record ABI join. For this first profile
// it must be physically present in the already authenticated root file;
// no other source file or ordinary layout authority is inferred.
func typedIRFocusedFormalReceiverProof(l *typedIRLoader,root *typedIRArchiveFocusDecl,owner *types.Named,budget *typedIRArchiveFocusBudget)(typedIRFocusedFormalReceiverTypeDeclaration,error){
    fail:=func()(typedIRFocusedFormalReceiverTypeDeclaration,error){return typedIRFocusedFormalReceiverTypeDeclaration{},fmt.Errorf("different exact same-file checked receiver TypeSpec")}
    if l==nil||l.c==nil||root==nil||owner==nil||owner.Obj()==nil||owner.Obj().Pkg()!=root.owner.Type||budget==nil{return fail()}
    var selected *ast.TypeSpec
    for _,decl:=range root.file.Decls{
        gen,ok:=decl.(*ast.GenDecl);if !ok{continue}
        for _,spec:=range gen.Specs{
            if t,ok:=spec.(*ast.TypeSpec);ok&&root.owner.Info.Defs[t.Name]==owner.Obj(){if selected!=nil{return fail()};selected=t}
        }
    }
    if selected==nil||!types.Identical(root.owner.Info.TypeOf(selected.Name),owner){return fail()}
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw)||l.c.fs.File(selected.Pos())!=tf||l.c.fs.File(selected.End())!=tf{return fail()}
    start,end:=tf.Offset(selected.Pos()),tf.Offset(selected.End())
    if start<0||end<=start||end>len(root.raw.raw){return fail()}
    if e:=budget.spendHash(end-start);e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    shown,e:=budget.typeText(owner);if e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    row:=typedIRFocusedFormalReceiverTypeDeclaration{GoType:shown,GoFile:root.raw.logical,GoSHA256:root.fileSHA,
        GoStart:start,GoEnd:end,DeclarationSHA256:externalSHA(root.raw.raw[start:end])}
    if e=budget.spendReceipt(2,row.GoType,row.GoFile,row.GoSHA256,row.DeclarationSHA256);e!=nil{return typedIRFocusedFormalReceiverTypeDeclaration{},e}
    return row,nil
}

// This deliberately narrow ordinary emitted body receipt does not invoke
// the ordinary function/instruction/place renderer again. The verified
// straight-line physical formal-mutation credential determines the only
// admitted receiver samples, formal loads, canonical bool producer,
// field stores and return. Type/zero formatting and identifier spelling
// reuse the canonical representation helpers; operation lines are
// independently reconstructed here rather than accepted by raw digest.
func typedIRVerifyRenderedFormalMutationBody(p *IRProgram,f *IRFunction,proof *typedIRArchiveLocalFormalReceiverMutationReport,
    rust,rustSHA,symbol string,receiver typedIRFocusedMethodFragmentABI,params,results []typedIRFocusedMethodFragmentABI)error{
    fail:=func(reason string)error{return fmt.Errorf("different complete private formal mutation rendered body: %s",reason)}
    if p==nil||f==nil||proof==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||f.Receiver==0||len(f.Params)==0||
        len(f.Params)>32||len(params)!=len(f.Params)||len(f.Results)!=0||len(results)!=0||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.Blocks)!=2||f.Entry!=1||proof.FinalReturnBlock!=f.Entry||len(proof.Writes)==0||len(proof.Writes)>32||
        len(rust)==0||len(rust)>64<<10||externalSHA([]byte(rust))!=rustSHA{return fail("exact bounded verified frame and emitted bytes")}
    if symbol!=fmt.Sprintf("s_%d_%s",f.Symbol,name(p.Symbols[f.Symbol].Name)){return fail("exact actual Rust symbol")}
    emitter:=irRustEmitter{p:p,fn:f}
    slot:=func(id IRSymbolID)(string,error){
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Global{return "",fail("exact actual local slot")}
        return fmt.Sprintf("v_%d_%s",id,name(p.Symbols[id].Name)),nil
    }
    ids:=append([]IRSymbolID{f.Receiver},f.Params...)
    abis:=append([]typedIRFocusedMethodFragmentABI{receiver},params...)
    arguments:=[]string{}
    slotInitializers:=[]string{}
    for j,id:=range ids{
        v,e:=slot(id);if e!=nil{return e}
        typ,e:=emitter.rustType(p.Symbols[id].Type);if e!=nil{return e}
        if typ!=abis[j].RustType{return fail("exact actual typed argument")}
        arguments=append(arguments,"mut "+v+": "+typ)
        slotInitializers=append(slotInitializers,"let mut "+v+" = "+emitter.slotCarrier(id)+"::new("+v+");\n")
    }
    var expected strings.Builder
    fmt.Fprintf(&expected,"pub fn %s(%s) -> () {\n",symbol,strings.Join(arguments,", "))
    for _,row:=range slotInitializers{expected.WriteString(row)}
    for _,value:=range f.Values[1:]{
        typ,e:=emitter.rustType(value.Type);if e!=nil{return e}
        zero,e:=emitter.zero(value.Type);if e!=nil{return e}
        fmt.Fprintf(&expected,"let mut t_%d: %s = %s;\n",value.ID,typ,zero)
    }
    expected.WriteString("let mut pc: u32 = 1;\nloop {\nmatch pc {\n1 => {\n")
    recv,e:=slot(f.Receiver);if e!=nil{return e}
    prior:=-1
    for _,row:=range proof.Writes{
        if row.StoreBlock!=f.Entry||row.StoreIndex<=prior||row.StoreIndex>=len(f.Blocks[f.Entry].Instrs)||
            row.ReceiverValue==0||row.SampledValue==0||row.StoredValue==0||row.FieldOrdinal<0||
            int(row.ReceiverValue)>=len(f.Values)||int(row.SampledValue)>=len(f.Values)||int(row.StoredValue)>=len(f.Values){return fail("exact actual ordered verified store rows")}
        store:=f.Blocks[f.Entry].Instrs[row.StoreIndex]
        if store.Op!=IRStore||len(store.Places)!=1||store.Places[0]!=row.DestinationPlace||
            len(store.Inputs)!=1||store.Inputs[0]!=row.StoredValue{return fail("exact actual verified physical destination and sampled value")}
        prior=row.StoreIndex
        fmt.Fprintf(&expected,"t_%d = (%s).load();\n",row.ReceiverValue,recv)
        switch row.Kind{
        case "sampled_formal":
            if row.FormalIndex==nil||*row.FormalIndex<0||*row.FormalIndex>=len(f.Params)||row.FormalSymbol!=f.Params[*row.FormalIndex]||
                row.SampledValue!=row.StoredValue{return fail("exact actual sampled formal RHS")}
            formal,e:=slot(row.FormalSymbol);if e!=nil{return e}
            fmt.Fprintf(&expected,"t_%d = (%s).load();\n",row.SampledValue,formal)
        case "canonical_boolean_constant":
            if row.Boolean==nil{return fail("exact actual bool RHS")}
            fmt.Fprintf(&expected,"t_%d = %t;\n",row.SampledValue,*row.Boolean)
            if row.SampledValue!=row.StoredValue{fmt.Fprintf(&expected,"t_%d = t_%d.clone();\n",row.StoredValue,row.SampledValue)}
        default:return fail("exact checked source producer kind")
        }
        field:=fmt.Sprintf("f_%d_%s",row.FieldOrdinal,name(row.Field))
        fmt.Fprintf(&expected,"(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).store((t_%d).clone());\n",
            row.ReceiverValue,row.FieldOrdinal,field,field,row.StoredValue)
    }
    expected.WriteString("return ();\n}\n_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n}\n")
    // The ordinary memory hook adds one blank separator after each
    // handled instruction. Compare every meaningful line exactly;
    // only empty/whitespace-only separator lines are presentation.
    nonblank:=func(raw string)string{
        lines:=[]string{}
        for _,line:=range strings.Split(raw,"\n"){if strings.TrimSpace(line)!=""{lines=append(lines,line)}}
        return strings.Join(lines,"\n")
    }
    if nonblank(rust)!=nonblank(expected.String()){return fail("exact complete checked signature, sampled slots, ordered receiver stores and return")}
    return nil
}

func typedIREmitFocusedLocalFormalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalFormalMutationMethodFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalFormalMutationMethodFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused mutation method fragment: %s",reason)}
    if budget==nil||p==nil||p.Compiler==nil||l==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||scope==nil||
        scope.program!=p||scope.root!=root||!scope.matchesBoundMethod(p,b,root.origin)||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.file==nil||root.decl==nil||root.decl.Body==nil||
        root.origin==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Decl!=root.decl||f.Body!=root.decl.Body||f.Receiver==0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(b.Graph.Instances())!=1||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        local==nil||local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||len(local.ReturnedReceiverDescriptors)!=0||local.MethodMutation!=nil||local.FormalReceiverMutation==nil||local.MethodClosure!=nil||local.EndianAppend!=nil||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=len(f.Blocks)-1||local.Values!=len(f.Values)-1||
        local.Places!=len(f.Places)-1||len(f.Blocks)>257||len(f.Values)>8193||len(f.Places)>8193{
        return fail("exact private no-stock method and verified ordered receiver mutation")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        !typedIRDiagnosticConcreteReceiver(p,f,inst){return fail("exact actual checked method instance/receiver")}
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    if err!=nil||owner==nil||sig.Variadic()||sig.Params().Len()==0||sig.Params().Len()>32||sig.Results().Len()!=0||len(f.Params)!=sig.Params().Len()||len(f.Results)!=0{
        return fail("exact bounded checked method ABI")
    }
    if root.row.Role!="method"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||len(root.raw.raw)>8<<20{return fail("exact original physical method source")}
    if err=budget.spendHash(len(root.raw.raw));err!=nil{return nil,err}
    exactFileSHA:=externalSHA(root.raw.raw)
    if exactFileSHA!=root.fileSHA{return fail("same actual physical root file")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath,
        exactFileSHA,budget.spendHash,budget.typeText)
    if err!=nil||row!=root.row{return fail("same actual complete checked method declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodFragmentDataTypes(l,entries,p,f,root,sig.Recv().Type(),f.Signature,&metadata);err!=nil{return nil,err}
    // Re-authenticate the exact checked source and entire verified
    // physical mutation, rather than trusting a previous diagnostic row.
    mutation:=typedIRArchiveFocusFormalReceiverMutationSource(root,focus)
    if mutation==nil{return fail("different actual checked sampled formal mutation source")}
    actual,err:=typedIRArchiveVerifyFormalReceiverMutation(p,f,mutation,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,local.FormalReceiverMutation){return fail("different actual verified receiver mutation receipt")}
    total:=0
    for _,block:=range f.Blocks[1:]{total+=len(block.Instrs)}
    if total!=local.Instructions{return fail("different actual complete private mutation instruction census")}
    data,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,nil,metadata,budget)
    if err!=nil{return nil,err}
    if len(data.Params)!=sig.Params().Len()||len(data.Results)!=0{return fail("different exact generated sampled formal void pointer-method ABI")}
    if err=typedIRVerifyRenderedFormalMutationBody(p,f,actual,data.Rust,data.RustSHA256,data.RustSymbol,data.Receiver,data.Params,data.Results);err!=nil{return nil,err}
    receiverProof,err:=typedIRFocusedFormalReceiverProof(l,root,owner,budget);if err!=nil{return nil,err}
    return &typedIRFocusedLocalFormalMutationMethodFragmentReceipt{Declaration:row,RustSymbol:data.RustSymbol,Rust:data.Rust,
        RustSHA256:data.RustSHA256,TypesRust:data.TypesRust,TypesRustSHA256:data.TypesRustSHA256,
        Receiver:data.Receiver,Params:data.Params,Results:data.Results,Records:data.Records,RuntimeAssets:data.RuntimeAssets,
        MetadataOnlyTypes:metadata,Mutation:*actual,ReceiverTypeDeclaration:receiverProof},nil
}

func typedIRObserveFocusedLocalFormalMutationMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused receiver mutation renderer interrupted")}}()
    if budget==nil{return refuse("missing actual private mutation method receipt budget")}
    receipt,err:=typedIREmitFocusedLocalFormalMutationMethodFragment(l,entries,p,b,f,root,scope,focus,local,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private mutation method fragment receipt")}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",FormalMutationMethodReceipt:receipt}
}
