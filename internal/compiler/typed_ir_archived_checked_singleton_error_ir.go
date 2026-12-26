package compiler

// Source and actual same-combined-IR proof for an independently named
// original source error singleton. Historical source-role wrappers
// remain untouched. The proof joins the current generated InitOrder
// constructor/store and exact Go interface equality operands, never
// creates an error from text or grants a hand provider or emitter.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchivedCheckedSingletonErrorSpec struct{
    Package string `json:"package"`
    Variable string `json:"variable"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RHSSHA256 string `json:"rhs_sha256"`
}

type typedIRArchivedCheckedSingletonErrorIR struct{
    Status string
    GlobalID string
    Source typedIRArchiveDiagnosticGlobalDeclaration
    OriginalStore typedIROwnedArchivedRetainedStartupStore
    Constructor typedIROwnedArchivedCombinedErrorCall
    Caller IRInstanceID
    CompareBlock IRBlockID
    CompareInstruction int
    CompareSource IRSpan
    OriginalRootLoad IRValueID
    OriginalErrorLoad IRValueID
    OutsideSourceReferences int
    source *IRProgram
    program *IRProgram
    bindings *typedIRInstanceBindings
    checked *typedIRArchivedCheckedSingletonErrorSource
    projection *typedIRArchivedProjectedResultFieldIR
    constructor *typedIRStockTextErrorConstructor
}

// Root/store proof is independent of whether this exact role is later
// compared by the projected method or merely propagated as a distinct
// original nonmissing error. No other role can be inferred by text.
func typedIRArchivedCheckedSingletonErrorRootIRFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,spec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedCheckedSingletonErrorIR,error){
    return typedIRArchivedCheckedSingletonErrorRootIRCore(source,observed,spec,nil)
}

func typedIRArchivedCheckedSingletonErrorRootIRCore(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,spec typedIRArchivedCheckedSingletonErrorSpec,hand *typedIRArchivedProjectedHasHandRootScope)(*typedIRArchivedCheckedSingletonErrorIR,error){
    fail:=func(reason string)(*typedIRArchivedCheckedSingletonErrorIR,error){return nil,fmt.Errorf("unproved actual checked singleton error IR: %s",reason)}
    if source==nil||source.Compiler==nil||observed==nil||observed.Status!="checked_actual_material_combined_source_ir_candidate_no_execution_or_omission_authority"||
        len(observed.Failure)!=0||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.Dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||
        observed.Globals==nil||observed.Globals.Status!="checked_actual_combined_global_and_original_initializer_store_ir_no_execution_authority"||
        len(observed.Globals.MissingRootSlots)!=0||observed.Globals.Slots==nil||observed.Observers==nil||
        observed.Observers.Status!="checked_actual_combined_direct_global_source_and_ir_observation_no_effect_or_omission_authority"||
        observed.Errors==nil||
        observed.Errors.Status!="checked_actual_combined_error_operations_source_only_no_startup_authority"{return fail("complete actual original generated/retained source, projected caller and error provider candidates")}
    d:=observed.Dynamic
    p,b,q:=d.IR.scratch,d.IR.bindings,d.planner
    errorsPlan:=observed.Errors
    slots:=observed.Globals.Slots
    if p==nil||b==nil||b.Program!=p||q==nil||typedIROwnedArchivedCombinedIRPlanner(p,b,source)!=q||
        slots.source!=source||slots.scratch!=p||slots.bindings!=b||
        errorsPlan.source!=source||errorsPlan.program!=p||errorsPlan.bindings!=b||errorsPlan.planner!=q||
        errorsPlan.constructor==nil||errorsPlan.constructor.source==nil||errorsPlan.dependency==nil||
        errorsPlan.constructor.source.graph!=errorsPlan.dependency||errorsPlan.constructor.exportedNew==nil{return fail("same actual source/IR/stock constructor registry")}
    if err:=errorsPlan.dependency.revalidateSource();err!=nil{return nil,err}
    if !typedIRExternalPackagePath(spec.Package)||!token.IsIdentifier(spec.Variable)||spec.Variable=="_"||
        !typedIRManualRelative(spec.GoFile,".go")||!typedIRManualCanonicalDigest(spec.GoSHA256)||
        !typedIRManualCanonicalDigest(spec.DeclarationSHA256)||!typedIRManualCanonicalDigest(spec.RHSSHA256){return fail("explicit exact supplementary source singleton descriptor")}
    pkg:=source.Compiler.pkgs[spec.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=spec.Package||pkg.State!=2{return fail("exact original checked singleton owner package")}
    variable,ok:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
    if !ok{return fail("actual checked singleton variable")}
    checked,e:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,variable,errorsPlan.constructor.exportedNew)
    if e!=nil{return nil,e}
    declSpan,rhs:=source.SpanNode(checked.declaration),source.SpanNode(checked.call)
    if declSpan.File==0||declSpan.File!=rhs.File||int(declSpan.File)>=len(source.Files){return fail("actual original singleton declaration file")}
    file:=source.Files[declSpan.File]
    if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||
        declSpan.Start<0||declSpan.End<=declSpan.Start||declSpan.End>len(file.Source)||
        rhs.Start<declSpan.Start||rhs.End<=rhs.Start||rhs.End>declSpan.End||
        typedIRManualDigest(file.Source[declSpan.Start:declSpan.End])!=spec.DeclarationSHA256||
        typedIRManualDigest(file.Source[rhs.Start:rhs.End])!=spec.RHSSHA256{return fail("actual original source span and physical digests")}
    var slot *typedIROwnedArchiveLibraryGlobal
    for i:=range slots.Rows{r:=&slots.Rows[i];if r.Source.ID==checked.GlobalID{if slot!=nil{return fail("unique actual singleton global slot")};slot=r}}
    if slot==nil||slot.Startup==nil||slot.Source.Package!=spec.Package||slot.Source.Name!=spec.Variable||
        slot.Source.GoFile!=spec.GoFile||slot.Source.GoSHA256!=spec.GoSHA256||slot.Source.SHA256!=spec.DeclarationSHA256||
        slot.Source.Start!=declSpan.Start||slot.Source.End!=declSpan.End||slot.Startup.Index!=checked.Ordinal||
        slot.Startup.Start!=rhs.Start||slot.Startup.End!=rhs.End||slot.Startup.SHA256!=spec.RHSSHA256||
        !slot.Startup.RHSIsCheckedTextErrorConstructor||slot.Symbol==0||int(slot.Symbol)>=len(p.Symbols){return fail("exact original singleton declaration/InitOrder/global role")}
    sym:=p.Symbols[slot.Symbol]
    if sym.Object!=checked.variable||sym.External||!sym.Global||sym.Type!=slot.Type||sym.Type==0||int(sym.Type)>=len(p.Types)||
        !types.Identical(p.Types[sym.Type].Go,checked.variable.Type()){return fail("same checked original singleton slot, not substitute text")}
    cut:=b.Graph.archiveCutObservation
    if cut==nil||cut.retainedStartup==nil{return fail("actual selected original startup projection")}
    keep,e:=cut.checkedProjectedInitializer(pkg,checked.Ordinal,checked.initializer)
    if e!=nil{return nil,e};if !keep{return fail("actual original singleton root not selected")}
    var receipt typedIROwnedArchivedRetainedStartupStore
    for _,r:=range observed.Globals.Stores{
        if r.Global!=checked.GlobalID{continue}
        if receipt.Symbol!=0{return fail("unique actual singleton initializer store receipt")}
        receipt=r
    }
    if receipt.Symbol!=slot.Symbol||receipt.Owner!=slot.Startup.Owner||receipt.Ordinal!=checked.Ordinal||receipt.Source!=rhs||
        receipt.Instance!=b.Graph.Initializer(pkg.Type){return fail("same original root identity, actual selected startup frame")}
    frameFor:=func(id IRInstanceID)*IRFunction{
        var out *IRFunction
        for _,f:=range p.Functions{if f!=nil&&f.Instance==id{if out!=nil{return nil};out=f}}
        return out
    }
    initFrame:=frameFor(receipt.Instance)
    if initFrame==nil||!initFrame.InitOwner||receipt.Block==0||int(receipt.Block)>=len(initFrame.Blocks)||
        receipt.Instruction<0||receipt.Instruction>=len(initFrame.Blocks[receipt.Block].Instrs){return fail("actual original synthetic initializer location")}
    store:=initFrame.Blocks[receipt.Block].Instrs[receipt.Instruction]
    if store.Op!=IRStore||store.Span!=rhs||len(store.Places)!=1||len(store.Inputs)!=1||
        !typedIRArchivedSingletonDirectSymbolPlace(initFrame,store.Places[0],slot.Symbol){return fail("actual original direct singleton store")}
    var ctor typedIROwnedArchivedCombinedErrorCall
    for _,c:=range errorsPlan.Calls{
        if c.Caller!=receipt.Instance||c.Span!=rhs{continue}
        if ctor.Callee!=0||c.Operation!="New"{return fail("unique actual canonical New operation receipt")}
        ctor=c
    }
    if ctor.Callee==0||ctor.Block==0||int(ctor.Block)>=len(initFrame.Blocks)||ctor.Instruction<0||
        ctor.Instruction>=len(initFrame.Blocks[ctor.Block].Instrs){return fail("actual canonical New call site")}
    call:=initFrame.Blocks[ctor.Block].Instrs[ctor.Instruction]
    if call.Op!=IRCall||call.Instance!=ctor.Callee||call.Span!=rhs||call.Callee!=0||call.Receiver!=IRReceiverNone||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||
        p.Symbols[call.Symbol].Object!=checked.constructor||len(call.Results)!=1||len(call.Inputs)!=1||call.Results[0]!=store.Inputs[0]||
        !types.Identical(typedIRMethodSiteValueType(p,initFrame,call.Results[0]),checked.variable.Type())||
        !typedIRStaticCallableDominates(initFrame,typedIRStaticCallablePosition{ctor.Block,ctor.Instruction},typedIRStaticCallablePosition{receipt.Block,receipt.Instruction}){return fail("actual same canonical fresh error object enters original slot")}
    argSpan:=source.SpanNode(checked.call.Args[0])
    consts:=0
    constructorValueUses:=0
    for _,block:=range initFrame.Blocks[1:]{for j,i:=range block.Instrs{
        for _,r:=range i.Results{
            if r==call.Inputs[0]{
                if i.Op!=IRConst||i.Span!=argSpan||i.Constant==nil||i.Constant.Kind()!=constant.String||
                    constant.StringVal(i.Constant)!=checked.Text||!types.Identical(typedIRMethodSiteValueType(p,initFrame,r),types.Typ[types.String])||
                    !typedIRStaticCallableDominates(initFrame,typedIRStaticCallablePosition{block.ID,j},typedIRStaticCallablePosition{ctor.Block,ctor.Instruction}){return fail("actual canonical constructor constant string")}
                consts++
            }
            if r==call.Results[0]&&(block.ID!=ctor.Block||j!=ctor.Instruction){return fail("canonical singleton constructor has alternate producer")}
        }
        for _,v:=range i.Inputs{
            if v==call.Results[0]{constructorValueUses++;if block.ID!=receipt.Block||j!=receipt.Instruction{return fail("canonical singleton constructor has nonstore use")}}
        }
        if i.Callee==call.Results[0]||len(i.SelectCases)!=0{return fail("canonical singleton constructor callable/async escape")}
    };for _,v:=range block.Term.Inputs{if v==call.Results[0]{return fail("canonical singleton constructor escapes initializer store")}}}
    for _,place:=range initFrame.Places[1:]{if place.Base==call.Results[0]||place.Index==call.Results[0]{return fail("canonical singleton constructor escapes through place")}}
    if consts!=1||constructorValueUses!=1{return fail("actual sole original New object and constant argument")}
    var census *typedIROwnedArchivedCombinedGlobalObserver
    for i:=range observed.Observers.Globals{
        r:=&observed.Observers.Globals[i]
        if r.Source.ID==checked.GlobalID{if census!=nil{return fail("unique actual singleton direct observer row")};census=r}
    }
    if census==nil||census.Source!=slot.Source||!census.SelectedInitializer||census.InitializerOwner!=receipt.Owner{return fail("actual original singleton active direct observer scope")}
    if hand==nil{
        if len(census.HandSource)!=0{return fail("other hand-owned original global reads require separate ownership")}
    }else if !hand.matchesRoot(source,observed,variable,census){
        return fail("exact projected profile hand-replaced original singleton source observer and explicit operation assets")
    }
    type site struct{instance IRInstanceID;span IRSpan}
    reads:=map[site]bool{}
    for _,r:=range census.ActualSource{
        k:=site{r.Instance,r.Span}
        if r.Access!="read"||reads[k]{return fail("actual active source singleton variable mutation/address or duplicate read")}
        reads[k]=true
    }
    type loc struct{instance IRInstanceID;block IRBlockID;index int;place IRPlaceID}
    reported:=map[loc]typedIROwnedArchivedCombinedGlobalIRReference{}
    for _,r:=range census.ActualIR{
        k:=loc{r.Instance,r.Block,r.Instruction,r.Place}
        if r.Symbol!=slot.Symbol||r.Place==0||reported[k].Symbol!=0{return fail("actual unique direct singleton IR place report")}
        reported[k]=r
    }
    stores:=0
    for _,f:=range p.Functions{
        if f==nil{return fail("actual complete function roster")}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==slot.Symbol{return fail("direct original singleton symbol operation outside place use")}
            for _,place:=range i.Places{
                reaches,valid:=typedIRArchivedSingletonPlaceReaches(f,place,slot.Symbol)
                if !valid{return fail("actual valid complete original place parent graph")}
                if !reaches{continue}
                k:=loc{f.Instance,block.ID,j,place}
                r,ok:=reported[k]
                if !ok||r.Op!=i.Op||r.Span!=i.Span||!typedIRArchivedSingletonDirectSymbolPlace(f,place,slot.Symbol){return fail("actual direct original singleton place/observer join")}
                delete(reported,k)
                switch i.Op{
                case IRStore:
                    if f!=initFrame||block.ID!=receipt.Block||j!=receipt.Instruction{return fail("second actual original singleton store")}
                    stores++
                case IRLoad:
                    k:=site{f.Instance,i.Span}
                    if !reads[k]||len(i.Places)!=1||len(i.Results)!=1||!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),variable.Type()){return fail("actual exact singleton source read and interface slot load")}
                    delete(reads,k)
                default:return fail("actual singleton address or unsupported active place operation")
                }
            }
        }}
    }
    if stores!=1||len(reads)!=0||len(reported)!=0{return fail("complete actual selected singleton source/IR read and sole original store census")}

    return &typedIRArchivedCheckedSingletonErrorIR{Status:"checked_actual_original_singleton_store_ir_only_no_provider_authority",
        GlobalID:checked.GlobalID,Source:slot.Source,OriginalStore:receipt,Constructor:ctor,OutsideSourceReferences:len(census.OutsideSource),
        source:source,program:p,bindings:b,checked:checked,constructor:errorsPlan.constructor},nil
}

// Preserve the existing archive guard-specific API; a separate neutral
// root token can later rejoin the same original interface comparison.
func typedIRArchivedCheckedSingletonErrorIRFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,projection *typedIRArchivedProjectedResultFieldIR,spec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedCheckedSingletonErrorIR,error){
    root,e:=typedIRArchivedCheckedSingletonErrorRootIRFor(source,observed,spec)
    if e!=nil{return nil,e}
    return typedIRArchivedCheckedSingletonErrorIRComparisonFor(root,projection,false)
}

func typedIRNeutralCheckedSingletonErrorIRComparisonFor(root *typedIRArchivedCheckedSingletonErrorIR,projection *typedIRArchivedProjectedResultFieldIR)(*typedIRArchivedCheckedSingletonErrorIR,error){
    return typedIRArchivedCheckedSingletonErrorIRComparisonFor(root,projection,true)
}

func typedIRArchivedCheckedSingletonErrorIRComparisonFor(root *typedIRArchivedCheckedSingletonErrorIR,projection *typedIRArchivedProjectedResultFieldIR,neutral bool)(*typedIRArchivedCheckedSingletonErrorIR,error){
    fail:=func(reason string)(*typedIRArchivedCheckedSingletonErrorIR,error){return nil,fmt.Errorf("unproved actual checked singleton error comparison IR: %s",reason)}
    if root==nil||root.checked==nil||root.source==nil||root.program==nil||root.bindings==nil||root.bindings.Program!=root.program||
        projection==nil||projection.checked==nil||projection.frame==nil||projection.source!=root.source||projection.program!=root.program||
        projection.bindings!=root.bindings||root.OriginalStore.Symbol==0{return fail("same actual projected caller and root-store scope")}
    if neutral{
        if root.Status!="checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority"||
            projection.Status!="checked_actual_ordinary_neutral_projected_field_after_nil_edge_ir_only_no_provider_authority"{return fail("distinct ordinary neutral source/IR tokens")}
    }else if root.Status!="checked_actual_original_singleton_store_ir_only_no_provider_authority"||
        projection.Status!="checked_actual_combined_projected_field_after_nil_edge_ir_only_no_provider_authority"||root.constructor==nil{return fail("exact archived combined singleton and projected caller")}
    source,p,b:=root.source,root.program,root.bindings
    variable:=root.checked.variable
    // Rejoin this original singleton only to its exact source equality
    // guard in the same projected caller, without assuming other roles
    // or other error comparison operations have the same semantics.
    f:=projection.frame
    if f!=typedIRArchivedSingletonFrameFor(p,projection.Caller)||projection.ErrorSlot==0||int(projection.ErrorSlot)>=len(p.Symbols)||p.Symbols[projection.ErrorSlot].Object!=projection.checked.errorLocal{return fail("same actual projected caller and error slot")}
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.Package==nil||inst.Package.Info==nil{return fail("actual projected guard source owner")}
    info:=inst.Package.Info
    var guard *ast.IfStmt
    var cond *ast.BinaryExpr
    for _,candidate:=range projection.checked.singletonGuards{
        c,ok:=candidate.Cond.(*ast.BinaryExpr);if !ok||c.Op!=token.EQL{return fail("actual checked source interface equality guard")}
        var obj types.Object
        switch x:=c.Y.(type){case *ast.Ident:obj=info.Uses[x];case *ast.SelectorExpr:obj=info.Uses[x.Sel]}
        if obj!=variable{continue}
        if guard!=nil{return fail("unique exact source guard for this singleton")}
        guard,cond=candidate,c
    }
    if guard==nil{return fail("exact checked singleton guard operand is absent")}
    compareSpan:=source.SpanNode(cond)
    var comparison IRInstr
    var cb IRBlockID
    ci:=-1
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Span==compareSpan&&i.Op==IRBinary{
            if ci>=0{return fail("unique exact actual original singleton equality")}
            comparison,cb,ci=i,block.ID,j
        }
    }}
    if ci<0||comparison.Token!=token.EQL||len(comparison.Inputs)!=2||len(comparison.Results)!=1||comparison.Results[0]==0{return fail("actual original direct Go interface equality operands, not text/Is")}
    actualComparisonType:=typedIRMethodSiteValueType(p,f,comparison.Results[0])
    if !typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(cond),actualComparisonType){return fail(fmt.Sprintf("actual original direct Go interface equality same checked boolean type source=%v ir=%v",info.TypeOf(cond),actualComparisonType))}
    loadFor:=func(value IRValueID,symbol IRSymbolID,span IRSpan)bool{
        if value==0||!types.Identical(typedIRMethodSiteValueType(p,f,value),variable.Type()){return false}
        count:=0
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{for _,r:=range i.Results{
            if r!=value{continue}
            if i.Op!=IRLoad||i.Span!=span||len(i.Places)!=1||len(i.Results)!=1||
                !typedIRArchivedSingletonDirectSymbolPlace(f,i.Places[0],symbol)||
                !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{block.ID,j},typedIRStaticCallablePosition{cb,ci}){return false}
            count++
        }}}
        return count==1
    }
    if !loadFor(comparison.Inputs[0],projection.ErrorSlot,source.SpanNode(cond.X))||
        !loadFor(comparison.Inputs[1],root.OriginalStore.Symbol,source.SpanNode(cond.Y)){return fail("exact paired original error result and original initialized role identity operands")}
    term:=f.Blocks[cb].Term
    if term.Kind!=IRBranch||term.Span!=source.SpanNode(guard)||len(term.Inputs)!=1||term.Inputs[0]!=comparison.Results[0]||
        len(term.Targets)!=2||term.Targets[0]==0||int(term.Targets[0])>=len(f.Blocks)||f.Blocks[term.Targets[0]].Term.Kind!=IRReturn{return fail("actual original singleton equality returning branch")}
    out:=*root
    out.Status="checked_actual_original_singleton_store_and_comparison_identity_ir_only_no_provider_authority"
    if neutral{out.Status="checked_actual_ordinary_neutral_singleton_store_and_comparison_identity_ir_only_no_provider_authority"}
    out.Caller=f.Instance;out.CompareBlock=cb;out.CompareInstruction=ci;out.CompareSource=compareSpan
    out.OriginalRootLoad=comparison.Inputs[1];out.OriginalErrorLoad=comparison.Inputs[0];out.projection=projection
    return &out,nil
}

// Ordinary neutral root/store evidence joins the exact actual checker
// and actual full lowered startup registry. No archive, prepared stock
// provider or selected hand ownership is manufactured. This is the
// explicit compiler-side input to a later independent neutral emitter.
func typedIRNeutralCheckedSingletonErrorRootIRFor(p *IRProgram,b *typedIRInstanceBindings,checked *typedIRArchivedCheckedSingletonErrorSource,spec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedCheckedSingletonErrorIR,error){
    fail:=func(reason string)(*typedIRArchivedCheckedSingletonErrorIR,error){return nil,fmt.Errorf("unproved ordinary neutral singleton store IR: %s",reason)}
    if p==nil||p.Compiler==nil||p.archiveSource!=nil||p.ownedV7!=nil||p.manualPlan!=nil||p.manualOrdinaryResources!=nil||
        p.manualResourcePlan!=nil||p.manualLocalResourcePlan!=nil||p.selectedSourceDispositions!=nil||
        b==nil||b.Program!=p||b.Graph==nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil||
        b.Graph.manualPlan!=nil||b.Graph.expanded!=len(b.Graph.instances)||checked==nil||
        checked.Status!="checked_owner_local_singleton_constructor_source_only_no_runtime_identity_authority"||
        checked.variable==nil||checked.constructor==nil||checked.owner==nil||checked.Package!=spec.Package||
        checked.variable.Name()!=spec.Variable{return fail("distinct ordinary checked source/IR and explicit selected source root")}
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    pkg:=p.Compiler.pkgs[spec.Package]
    if pkg==nil||pkg.Type!=checked.owner||pkg.Info==nil||pkg.State!=2||pkg.Type.Scope().Lookup(spec.Variable)!=checked.variable||
        !p.StockPaths["errors"]||checked.constructor.Pkg()==nil||checked.constructor.Pkg().Path()!="errors"{return fail("exact original neutral owner and selected canonical stock import")}
    fresh,e:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,checked.variable,checked.constructor)
    if e!=nil{return nil,e}
    if fresh.variable!=checked.variable||fresh.initializer!=checked.initializer||fresh.declaration!=checked.declaration||
        fresh.call!=checked.call||fresh.Ordinal!=checked.Ordinal||fresh.GlobalID!=checked.GlobalID||fresh.Text!=checked.Text{return fail("same checked neutral source singleton token")}
    ds,rs:=p.SpanNode(checked.declaration),p.SpanNode(checked.call)
    if ds.File==0||ds.File!=rs.File||int(ds.File)>=len(p.Files){return fail("actual physical original neutral source file")}
    file:=p.Files[ds.File]
    if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||ds.Start<0||ds.End<=ds.Start||ds.End>len(file.Source)||
        rs.Start<ds.Start||rs.End<=rs.Start||rs.End>ds.End||typedIRManualDigest(file.Source[ds.Start:ds.End])!=spec.DeclarationSHA256||
        typedIRManualDigest(file.Source[rs.Start:rs.End])!=spec.RHSSHA256{return fail("exact original physical source root/constructor extent")}
    symbol:=p.symbolIDs[checked.variable]
    if symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=checked.variable||p.Symbols[symbol].External||
        !p.Symbols[symbol].Global||p.Symbols[symbol].Type==0||int(p.Symbols[symbol].Type)>=len(p.Types)||
        !types.Identical(p.Types[p.Symbols[symbol].Type].Go,checked.variable.Type()){return fail("actual original initialized neutral global slot")}
    q:=b.Graph
    iid:=q.Initializer(pkg.Type)
    f:=typedIRArchivedSingletonFrameFor(p,iid)
    if f==nil||!f.InitOwner||p.Function(b.functions[iid])!=f{return fail("actual original ordinary initializer owner frame")}
    ref,ok:=q.Resolve(iid,checked.call.Fun)
    if !ok||ref.Origin!=checked.constructor||ref.Instance==0||ref.DynamicInterface||ref.Signature==nil{return fail("actual checked canonical constructor graph reference")}
    var call,store IRInstr
    var cb,sb IRBlockID
    ci,si:=-1,-1
    stores:=0
    for _,frame:=range p.Functions{
        if frame==nil{return fail("actual complete ordinary function roster")}
        for _,block:=range frame.Blocks[1:]{for j,i:=range block.Instrs{
            if frame==f&&i.Op==IRCall&&i.Span==rs{
                if ci>=0{return fail("unique actual original canonical New site")}
                call,cb,ci=i,block.ID,j
            }
            if i.Symbol==symbol{return fail("unexpected direct singleton symbol operation")}
            for _,place:=range i.Places{
                reaches,valid:=typedIRArchivedSingletonPlaceReaches(frame,place,symbol)
                if !valid{return fail("actual ordinary place graph")}
                if !reaches{continue}
                if !typedIRArchivedSingletonDirectSymbolPlace(frame,place,symbol){return fail("derived original singleton place")}
                switch i.Op{
                case IRStore:
                    if frame!=f||i.Span!=rs||len(i.Places)!=1||len(i.Inputs)!=1||si>=0{return fail("extra actual singleton store")}
                    store,sb,si=i,block.ID,j;stores++
                case IRLoad:
                    if len(i.Places)!=1||len(i.Results)!=1||!types.Identical(typedIRMethodSiteValueType(p,frame,i.Results[0]),checked.variable.Type()){
                        return fail("actual direct original singleton interface load")
                    }
                default:return fail("actual singleton address/unknown place operation")
                }
            }
        }}
    }
    if ci<0||si<0||stores!=1||call.Instance!=ref.Instance||call.Callee!=0||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||
        p.Symbols[call.Symbol].Object!=checked.constructor||!p.Symbols[call.Symbol].External||len(call.Inputs)!=1||len(call.Results)!=1||
        len(store.Inputs)!=1||store.Inputs[0]!=call.Results[0]||!types.Identical(typedIRMethodSiteValueType(p,f,call.Results[0]),checked.variable.Type())||
        !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{cb,ci},typedIRStaticCallablePosition{sb,si}){return fail("actual canonical New result goes only to original checked role store")}
    argSpan:=p.SpanNode(checked.call.Args[0])
    args,uses:=0,0
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if len(i.SelectCases)!=0||i.Callee==call.Results[0]{return fail("unproved async/callable original singleton result use")}
        for _,v:=range i.Results{
            if v==call.Inputs[0]{
                if i.Op!=IRConst||i.Span!=argSpan||i.Constant==nil||i.Constant.Kind()!=constant.String||constant.StringVal(i.Constant)!=checked.Text||
                    !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{block.ID,j},typedIRStaticCallablePosition{cb,ci}){return fail("actual exact neutral constructor constant string")}
                args++
            }
            if v==call.Results[0]&&(block.ID!=cb||j!=ci){return fail("different actual constructor result producer")}
        }
        for _,v:=range i.Inputs{if v==call.Results[0]{uses++;if block.ID!=sb||j!=si{return fail("original constructor result observed outside sole store")}}}
    };for _,v:=range block.Term.Inputs{if v==call.Results[0]{return fail("original constructor result escapes via terminator")}}}
    for _,place:=range f.Places[1:]{if place.Base==call.Results[0]||place.Index==call.Results[0]{return fail("original constructor result escapes via place")}}
    if args!=1||uses!=1{return fail("unique actual original constructor and slot store")}
    // Stable source-neutral diagnostic owner is not an archive receipt.
    // Actual current pointers/physical source spans are retained instead.
    decl:=typedIRArchiveDiagnosticGlobalDeclaration{ID:checked.GlobalID,Package:spec.Package,Name:spec.Variable,
        Type:typedIRDiagnosticTypeDisplay(checked.variable.Type()),GoFile:spec.GoFile,GoSHA256:spec.GoSHA256,
        Start:ds.Start,End:ds.End,SHA256:spec.DeclarationSHA256}
    roleStore:=typedIROwnedArchivedRetainedStartupStore{Ordinal:checked.Ordinal,Global:checked.GlobalID,Source:rs,Instance:iid,Block:sb,Instruction:si,Symbol:symbol}
    roleCall:=typedIROwnedArchivedCombinedErrorCall{Caller:iid,Callee:ref.Instance,Block:cb,Instruction:ci,Span:rs,Operation:"New"}
    return &typedIRArchivedCheckedSingletonErrorIR{Status:"checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority",
        GlobalID:checked.GlobalID,Source:decl,OriginalStore:roleStore,Constructor:roleCall,source:p,program:p,bindings:b,checked:checked},nil
}

func typedIRArchivedSingletonFrameFor(p *IRProgram,id IRInstanceID)*IRFunction{
    var out *IRFunction
    if p==nil||id==0{return nil}
    for _,f:=range p.Functions{if f!=nil&&f.Instance==id{if out!=nil{return nil};out=f}}
    return out
}

func typedIRArchivedSingletonDirectSymbolPlace(f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
    if f==nil||id==0||int(id)>=len(f.Places)||symbol==0{return false}
    place:=f.Places[id]
    return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==symbol&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
}

// Trace original actual place identity, refusing malformed parent paths.
// A derived path that reaches the singleton is not a direct global load.
func typedIRArchivedSingletonPlaceReaches(f *IRFunction,id IRPlaceID,symbol IRSymbolID)(bool,bool){
    if f==nil||symbol==0||id==0{return false,false}
    for id!=0{
        if int(id)>=len(f.Places){return false,false}
        place:=f.Places[id]
        if place.ID!=id||place.Parent>=id{return false,false}
        if place.Kind==IRPlaceSymbol{return place.Symbol==symbol,place.Symbol!=0&&place.Parent==0}
        if place.Symbol!=0{return false,false}
        id=place.Parent
    }
    return false,true
}
