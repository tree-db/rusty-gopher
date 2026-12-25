package compiler

// Deterministic actual source/physical IR receipt for the already
// revalidated selected returned-resource error-wrap proof. A receipt
// is not itself a source/effect or dynamic wrapping provider grant.

import (
    "fmt"
    "go/ast"
    "go/types"
)

type typedIRGuardedResourceWrapRegionReceipt struct {
    File string `json:"file"`
    FileID IRFileID `json:"file_id"`
    FileSHA256 string `json:"file_sha256"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
}

type typedIRGuardedResourceWrapSourceRow struct {
    Role string `json:"role"`
    Region typedIRGuardedResourceWrapRegionReceipt `json:"region"`
}

type typedIRGuardedResourceWrapIRRow struct {
    Role string `json:"role"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Op IROp `json:"op"`
    Type IRTypeID `json:"type"`
    Symbol IRSymbolID `json:"symbol"`
    Instance IRInstanceID `json:"instance"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
    Places []IRPlaceID `json:"places"`
    Region typedIRGuardedResourceWrapRegionReceipt `json:"region"`
}

type typedIRGuardedResourceWrapTermRow struct {
    Role string `json:"role"`
    Block IRBlockID `json:"block"`
    Kind IRTermKind `json:"kind"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    Region typedIRGuardedResourceWrapRegionReceipt `json:"region"`
}

type typedIRGuardedResourceWrapSiteRow struct {
    CallerPackage string `json:"caller_package"`
    CallerFunction string `json:"caller_function"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    GetDeclarationID string `json:"get_declaration_id"`
    GetGoFile string `json:"get_go_file"`
    GetBodySHA256 string `json:"get_body_sha256"`
    ErrorLocal IRSymbolID `json:"error_local"`
    WrappedIndex int `json:"wrapped_index"`
    Loaded IRValueID `json:"loaded"`
    Boxed IRValueID `json:"boxed"`
    FormatSHA256 string `json:"format_sha256"`
    Source []typedIRGuardedResourceWrapSourceRow `json:"source"`
    IR []typedIRGuardedResourceWrapIRRow `json:"ir"`
    Terminators []typedIRGuardedResourceWrapTermRow `json:"terminators"`
}

type typedIRGuardedResourceWrapReceipt struct {
    Schema string `json:"schema"`
    Mode string `json:"mode"`
    RootRole string `json:"root_role"`
    RootID string `json:"root_id"`
    RootVariable string `json:"root_variable"`
    RootGoFile string `json:"root_go_file"`
    RootGoSHA256 string `json:"root_go_sha256"`
    RootDeclarationSHA256 string `json:"root_declaration_sha256"`
    RootRHSSHA256 string `json:"root_rhs_sha256"`
    RootProofSHA256 string `json:"root_proof_sha256"`
    NativeBinarySHA256 string `json:"native_binary_sha256"`
    ErrorMethod typedIRMethodID `json:"error_method"`
    Sites []typedIRGuardedResourceWrapSiteRow `json:"sites"`
}

func typedIRGuardedResourceWrapRegion(p *IRProgram,caller *Package,span IRSpan)(typedIRGuardedResourceWrapRegionReceipt,error){
    var out typedIRGuardedResourceWrapRegionReceipt
    if p==nil||caller==nil||caller.Type==nil||span.File==0||int(span.File)>=len(p.Files){
        return out,fmt.Errorf("missing actual guarded resource wrap physical region")
    }
    file:=p.Files[span.File]
    if file.ID!=span.File||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID||
        p.SourcePackage(file.Package)!=caller||file.Path==""||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
        return out,fmt.Errorf("different actual guarded resource wrap physical region")
    }
    return typedIRGuardedResourceWrapRegionReceipt{
        File:file.Path,FileID:file.ID,FileSHA256:typedIRManualDigest(file.Source),
        Start:span.Start,End:span.End,SHA256:typedIRManualDigest(file.Source[span.Start:span.End]),
    },nil
}

func(r *typedIRGuardedResourceErrorWrapProof) receipt(capsule *preparedTypedIRDependencyCapsules,roots []*typedIRManualResourceErrorRoot)(any,error){
    if err:=r.revalidateFinal(capsule,roots);err!=nil{return nil,err}
    var root *typedIRManualResourceErrorRoot
    for _,candidate:=range roots{if candidate!=nil&&candidate.role=="out_of_bounds"{
        if root!=nil{return nil,fmt.Errorf("duplicate actual guarded resource cause receipt")};root=candidate
    }}
    if root==nil||root.variable!=r.root||root.id==""||root.proofSHA==""||root.native.BinarySHA==""{
        return nil,fmt.Errorf("missing actual guarded resource cause receipt")
    }
    out:=typedIRGuardedResourceWrapReceipt{
        Schema:"go2rust-guarded-selected-resource-error-wrap/v1",Mode:r.mode,
        RootRole:root.role,RootID:root.id,RootVariable:root.variable.Name(),
        RootGoFile:root.spec.GoFile,RootGoSHA256:root.spec.GoSHA256,
        RootDeclarationSHA256:root.spec.DeclarationSHA256,RootRHSSHA256:root.spec.RHSSHA256,
        RootProofSHA256:root.proofSHA,NativeBinarySHA256:root.native.BinarySHA,
        ErrorMethod:capsule.textErrors.errorMethod,
    }
    rows,err:=r.siteRows();if err!=nil{return nil,err}
    out.Sites=rows
    return out,nil
}

// Source spans and SSA positions are the same underlying evidence
// for the no-grant preflight and the final native-root receipt. Neither
// path changes the source or interprets the value of an error.
func(r *typedIRGuardedResourceErrorWrapProof) siteRows()([]typedIRGuardedResourceWrapSiteRow,error){
    if r==nil{return nil,fmt.Errorf("missing actual guarded resource wrapping receipt")}
    var rows []typedIRGuardedResourceWrapSiteRow
    for _,site:=range r.sites{
        f,caller:=site.function,site.caller
        if f==nil||f.Decl==nil||caller==nil||caller.Type==nil||caller.Info==nil||
            site.get==nil||site.get.member==nil{return nil,fmt.Errorf("missing actual guarded resource wrap receipt owner")}
        original,_:=caller.Info.Defs[f.Decl.Name].(*types.Func)
        instance:=r.bindings.Graph.Instance(f.Instance)
        if original==nil||instance==nil||instance.Origin!=original||original.Pkg()!=caller.Type||
            r.program.Function(f.Symbol)!=f{return nil,fmt.Errorf("different actual guarded resource wrap receipt caller")}
        row:=typedIRGuardedResourceWrapSiteRow{
            CallerPackage:caller.Type.Path(),CallerFunction:original.FullName(),
            Function:f.Symbol,Instance:f.Instance,GetDeclarationID:site.get.member.ID,
            GetGoFile:site.get.member.GoFile,GetBodySHA256:site.get.member.Spec.BodySHA256,
            ErrorLocal:site.slot.symbol,WrappedIndex:site.wrapIndex,Loaded:site.loaded,Boxed:site.boxed,
            FormatSHA256:typedIRManualDigest([]byte(site.format)),
        }
        for _,item:=range []struct{role string;node ast.Node}{
            {"caller",f.Decl},{"get",site.get.expression},{"assignment",site.assign},
            {"guard",site.guard},{"condition",site.condition},{"guard_sample",site.guardName},
            {"wrapped_sample",site.wrapName},{"errorf",site.errorf},{"return",site.returned},
        }{
            _,span,sha,err:=typedIRSelectedSourceUseRegion(r.program,caller,item.node);if err!=nil{return nil,err}
            region,err:=typedIRGuardedResourceWrapRegion(r.program,caller,span);if err!=nil{return nil,err}
            if region.SHA256!=sha{return nil,fmt.Errorf("different actual guarded resource wrap source digest")}
            row.Source=append(row.Source,typedIRGuardedResourceWrapSourceRow{item.role,region})
        }
        appendIR:=func(role string,at typedIRStaticCallablePosition)error{
            if at.block==0||int(at.block)>=len(f.Blocks)||f.Blocks[at.block].ID!=at.block||
                at.index<0||at.index>=len(f.Blocks[at.block].Instrs){
                return fmt.Errorf("different actual guarded resource wrap instruction position")
            }
            i:=f.Blocks[at.block].Instrs[at.index]
            region,err:=typedIRGuardedResourceWrapRegion(r.program,caller,i.Span);if err!=nil{return err}
            row.IR=append(row.IR,typedIRGuardedResourceWrapIRRow{
                Role:role,Block:at.block,Index:at.index,Op:i.Op,Type:i.Type,Symbol:i.Symbol,Instance:i.Instance,
                Inputs:append([]IRValueID{},i.Inputs...),Results:append([]IRValueID{},i.Results...),
                Places:append([]IRPlaceID{},i.Places...),Region:region,
            })
            return nil
        }
        for _,item:=range []struct{role string;at typedIRStaticCallablePosition}{
            {"get",typedIRStaticCallablePosition{block:site.get.block,index:site.get.index}},
            {"declare",typedIRStaticCallablePosition{block:site.get.block,index:site.declare}},
            {"store",typedIRStaticCallablePosition{block:site.get.block,index:site.store}},
            {"guard_load",site.guardLoad},{"guard_test",site.guardTest},{"wrap_load",site.wrapLoad},
        }{if err:=appendIR(item.role,item.at);err!=nil{return nil,err}}
        // Interface forwarding chain is stored consumer-to-source.
        // Record actual source-to-consumer order and omit the already
        // recorded terminal original local load.
        for j:=len(site.forwards)-2;j>=0;j--{
            op,at,ok:=typedIRSelectedValueProducer(f,site.forwards[j])
            if !ok||(op.Op!=IRBox&&op.Op!=IRConvert){return nil,fmt.Errorf("different actual guarded resource interface forwarding receipt")}
            if err:=appendIR("interface_forward",at);err!=nil{return nil,err}
        }
        // Immutable format producer chain, separately from the real
        // sampled error chain. All nodes are the actual typed SSA.
        var format []typedIRStaticCallablePosition
        value:=site.call.Inputs[0]
        seen:=map[IRValueID]bool{}
        for{
            if value==0||seen[value]{return nil,fmt.Errorf("different actual guarded resource format receipt")};seen[value]=true
            op,at,ok:=typedIRSelectedValueProducer(f,value);if !ok{return nil,fmt.Errorf("missing actual guarded format producer")}
            format=append(format,at)
            if op.Op==IRConst{break}
            if op.Op!=IRConvert||len(op.Inputs)!=1{return nil,fmt.Errorf("different actual guarded format producer")}
            value=op.Inputs[0]
        }
        for j:=len(format)-1;j>=0;j--{if err:=appendIR("format_producer",format[j]);err!=nil{return nil,err}}
        if err:=appendIR("variadic_pack",site.pack);err!=nil{return nil,err}
        if err:=appendIR("errorf",typedIRStaticCallablePosition{block:site.callBlock,index:site.callIndex});err!=nil{return nil,err}
        for _,item:=range []struct{role string;block IRBlockID;kind IRTermKind}{
            {"guard_branch",site.get.block,IRBranch},{"guarded_return",site.errorBlock,IRReturn},
        }{
            if item.block==0||int(item.block)>=len(f.Blocks)||f.Blocks[item.block].ID!=item.block{
                return nil,fmt.Errorf("different actual guarded resource wrap terminator position")
            }
            term:=f.Blocks[item.block].Term
            if term.Kind!=item.kind{return nil,fmt.Errorf("different actual guarded resource wrap terminator")}
            region,err:=typedIRGuardedResourceWrapRegion(r.program,caller,term.Span);if err!=nil{return nil,err}
            row.Terminators=append(row.Terminators,typedIRGuardedResourceWrapTermRow{
                Role:item.role,Block:item.block,Kind:term.Kind,
                Inputs:append([]IRValueID{},term.Inputs...),Targets:append([]IRBlockID{},term.Targets...),Region:region,
            })
        }
        rows=append(rows,row)
    }
    if len(rows)==0{return nil,fmt.Errorf("missing actual guarded resource wrapping receipt sites")}
    return rows,nil
}

// Only the explicit empty-observer preflight may emit this separate
// source/SSA receipt. It never supplies the final native/static error
// root, runtime MethodKey or source-effect authority; final receipt
// above still requires its original independent revalidateFinal.
type typedIRGuardedResourceWrapPreflightSourceReceipt struct {
    Schema string `json:"schema"`
    Mode string `json:"mode"`
    RequestedRootRole string `json:"requested_root_role"`
    CheckedSourceAndSSA bool `json:"checked_source_and_ssa"`
    NativeRootBound bool `json:"native_root_bound"`
    SourceEffectAuthority bool `json:"source_effect_authority"`
    ObserverGrant bool `json:"observer_grant"`
    ExecutedFailureBranch bool `json:"executed_failure_branch"`
    Sites []typedIRGuardedResourceWrapSiteRow `json:"sites"`
}

func(r *typedIRGuardedResourceErrorWrapProof) preflightSourceReceipt()(typedIRGuardedResourceWrapPreflightSourceReceipt,error){
    var out typedIRGuardedResourceWrapPreflightSourceReceipt
    fail:=func()(typedIRGuardedResourceWrapPreflightSourceReceipt,error){
        return out,fmt.Errorf("different actual guarded resource wrap no-grant source transaction")
    }
    if r==nil||r.program==nil||r.bindings==nil||r.planner==nil||r.resource==nil||
        r.resource.input==nil||r.resource.input!=r.program.dependencyCapsuleInput||
        r.resource.input.plan==nil||!r.resource.input.plan.localV5()||
        len(r.resource.input.plan.manifest.ProviderObservers)!=0||
        r.resource.use==nil||r.resource.use.program!=r.program||
        r.resource.use.bindings!=r.bindings||r.resource.use.source!=r.resource.source||
        r.mode!=typedIRGuardedResourceErrorWrapMode||r.rootSpec.Role!="out_of_bounds"{
        return fail()
    }
    fresh,err:=prepareTypedIRGuardedResourceErrorWrap(r.program,r.bindings,r.planner,r.resource,r.mode)
    if err!=nil{return out,err}
    if fresh==nil||fresh.errorf!=r.errorf||fresh.root!=r.root||
        fresh.rootSpec!=r.rootSpec||len(fresh.sites)!=len(r.sites){return fail()}
    for j,site:=range r.sites{
        if !site.same(fresh.sites[j]){return fail()}
        count:=0
        for _,get:=range r.resource.use.sites{if site.get.same(get){count++}}
        if count!=1{return fail()}
    }
    rows,err:=r.siteRows();if err!=nil{return out,err}
    out=typedIRGuardedResourceWrapPreflightSourceReceipt{
        Schema:"go2rust-guarded-selected-resource-error-wrap-preflight-source/v1",
        Mode:r.mode,RequestedRootRole:r.rootSpec.Role,CheckedSourceAndSSA:true,
        NativeRootBound:false,SourceEffectAuthority:false,ObserverGrant:false,ExecutedFailureBranch:false,
        Sites:rows,
    }
    return out,nil
}
