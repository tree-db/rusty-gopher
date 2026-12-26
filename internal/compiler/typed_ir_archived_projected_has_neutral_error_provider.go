package compiler

// Exact neutral projected-method experiment's private canonical
// errors.New provider binding. The ordinary checked q/p remains the
// same actual complete source graph. Only the explicitly checked
// original singleton constructor/store sites are bound. Original
// atomic/lock, owner constructor, lower hand body and any other
// external source effects remain outside this provider. No archive
// startup permission, application execution, or general stock grant.
import (
    "fmt"
    "go/types"
    "reflect"
)

type typedIRProjectedHasNeutralErrorProvider struct{
    Status string
    Roots []string
    Calls []typedIROwnedArchivedCombinedErrorCall
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    stock *preparedTypedIRStock
    constructor *typedIRStockTextErrorConstructor
    dependency *typedIRStockDependencyGraph
    roots []*typedIRArchivedCheckedSingletonErrorIR
}

func typedIRProjectedHasNeutralErrorProviderFor(p *IRProgram,b *typedIRInstanceBindings,roots []*typedIRArchivedCheckedSingletonErrorIR)(*typedIRProjectedHasNeutralErrorProvider,error){
    fail:=func(reason string)(*typedIRProjectedHasNeutralErrorProvider,error){return nil,fmt.Errorf("unproved ordinary neutral projected canonical error provider: %s",reason)}
    if p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.ownedV7!=nil||p.manualPlan!=nil||
        p.manualOrdinaryResources!=nil||p.manualResourcePlan!=nil||p.manualLocalResourcePlan!=nil||p.selectedSourceDispositions!=nil||
        b==nil||b.Program!=p||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.selectedSourceProgram!=nil||
        b.Graph.manualPlan!=nil||b.Graph.expanded!=len(b.Graph.instances)||len(roots)==0||len(roots)>16{
        return fail("actual complete distinct ordinary neutral source and explicit selected roots")
    }
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    type site struct{frame *IRFunction;block IRBlockID;index int}
    selected:=map[site]*typedIRArchivedCheckedSingletonErrorIR{}
    globals:=map[string]bool{}
    symbols:=map[IRSymbolID]bool{}
    out:=&typedIRProjectedHasNeutralErrorProvider{Status:"checked_actual_ordinary_neutral_selected_canonical_error_constructor_sites_only_no_emitter_authority",
        program:p,bindings:b,roots:append([]*typedIRArchivedCheckedSingletonErrorIR{},roots...)}
    for _,root:=range roots{
        if root==nil||root.Status!="checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority"||
            root.source!=p||root.program!=p||root.bindings!=b||root.checked==nil||root.constructor!=nil||root.projection!=nil||
            root.GlobalID==""||globals[root.GlobalID]||root.OriginalStore.Symbol==0||symbols[root.OriginalStore.Symbol]{
            return fail("distinct exact ordinary singleton root identity and actual original store")
        }
        spec:=typedIRArchivedCheckedSingletonErrorSpec{Package:root.Source.Package,Variable:root.Source.Name,GoFile:root.Source.GoFile,
            GoSHA256:root.Source.GoSHA256,DeclarationSHA256:root.Source.SHA256}
        span:=p.SpanNode(root.checked.call)
        if span.File==0||int(span.File)>=len(p.Files)||span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){return fail("exact original root RHS extent")}
        spec.RHSSHA256=typedIRManualDigest(p.Files[span.File].Source[span.Start:span.End])
        again,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,root.checked,spec)
        if e!=nil||!reflect.DeepEqual(again,root){return fail("same actual original neutral root/store proof")}
        f:=typedIRArchivedSingletonFrameFor(p,root.Constructor.Caller)
        key:=site{f,root.Constructor.Block,root.Constructor.Instruction}
        if f==nil||!f.InitOwner||selected[key]!=nil||key.block==0||int(key.block)>=len(f.Blocks)||
            key.index<0||key.index>=len(f.Blocks[key.block].Instrs){return fail("actual selected root canonical constructor call position")}
        globals[root.GlobalID]=true;symbols[root.OriginalStore.Symbol]=true;selected[key]=root
        out.Roots=append(out.Roots,root.GlobalID)
        out.Calls=append(out.Calls,root.Constructor)
    }
    q:=newTypedIRInterfacePlanner(p)
    if q==nil{return fail("fresh actual same-program neutral interface planner")}
    q.familyBindings=b
    stock:=&preparedTypedIRStock{program:p,owner:q,bindings:b,profile:p.StockProfile}
    dependency,e:=prepareTypedIRStockDependencyGraph(q,p.StockProfile,typedIRStockErrorsSourceSpec());if e!=nil{return nil,e}
    owner:=dependency.owners["errors"]
    source,e:=checkTypedIRStockStartupSource(dependency,owner);if e!=nil{return nil,e}
    constructor,e:=proveTypedIRStockTextErrorConstructor(q,source);if e!=nil{return nil,e}
    out.planner,out.stock,out.constructor,out.dependency=q,stock,constructor,dependency
    for _,f:=range p.Functions{
        if f==nil{return fail("actual ordinary full source frame census")}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0{continue}
            if int(i.Symbol)>=len(p.Symbols){return fail("actual checked symbol roster")}
            fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
            if !ok||fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="errors"{continue}
            key:=site{f,block.ID,j}
            root,found:=selected[key]
            if !found||fn!=constructor.exportedNew||fn!=root.checked.constructor||fn.Pkg()!=owner||
                i.Op!=IRCall||i.Callee!=0||i.Instance!=root.Constructor.Callee||i.Span!=root.Constructor.Span||
                i.Receiver!=IRReceiverNone||i.Closure!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.SelectCases)!=0||
                i.Type==0||int(i.Type)>=len(p.Types)||len(i.Results)!=1||len(i.Inputs)!=1||
                !types.Identical(typedIRMethodSiteValueType(p,f,i.Inputs[0]),types.Typ[types.String])||
                !types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Universe.Lookup("error").Type()){
                return fail("only exact selected actual original errors.New singleton constructor")
            }
            sig,_:=fn.Type().(*types.Signature)
            if sig==nil||!typedIRStockBoundSignatureMatches(sig,typedIRStockCallableSignature(p.Types[i.Type].Go)){return fail("exact actual canonical constructor ABI")}
            if e=stock.checkExternalInstance(i);e!=nil{return nil,e}
            if e=q.recordStandardUse(f.Package,i.Symbol);e!=nil{return nil,e}
            op,e:=q.standardInterfaceCall(i.Symbol);if e!=nil{return nil,e}
            if op==nil||op.kind!=typedIRStdErrorNew||op.errorMethod!=constructor.method{return fail("actual canonical comparable fresh error constructor operation")}
            q.demanded[constructor.method]=true
            delete(selected,key)
        }}
    }
    if len(selected)!=0||len(stock.initializationActions())!=0||q.stock!=nil{return fail("complete exact selected constructor census and no unrelated stock startup action")}
    if e=dependency.revalidateSource();e!=nil{return nil,e}
    // Private neutral renderer receives this exact planner only. The
    // full ordinary prepared-stock pass and arbitrary startup effects
    // are deliberately not authorized by this candidate.
    q.stock=stock
    return out,nil
}
