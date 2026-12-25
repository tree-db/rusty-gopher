package compiler

// The first ordinary local-resource host profile may retain the
// compiler's existing canonical iter private initializer, reachable
// only through the actual selected stock import closure. This is not
// an inert descriptor: preserve the real allocation and its existing
// startup emission. This separate receipt grants no push/sort/iter
// operation, imported type, additional startup action or host effect.

import (
    "fmt"
    "reflect"
    "strings"
)

type typedIRManualOrdinaryIterPackage struct {
    ID IRPackageID `json:"id"`
    Path string `json:"path"`
}

type typedIRManualOrdinaryIterInitPackage struct {
    ID IRPackageID `json:"id"`
    Path string `json:"path"`
    Initializer IRSymbolID `json:"initializer_symbol"`
}

type typedIRManualOrdinaryIterStartupReceipt struct {
    Schema string `json:"schema"`
    Owner string `json:"owner"`
    Action string `json:"action"`
    PrivateVar string `json:"private_var"`
    Initializer string `json:"initializer"`
    ActionSymbol string `json:"action_symbol"`
    PayloadType IRTypeID `json:"payload_type"`
    PayloadName string `json:"payload_name"`
    PayloadComparable bool `json:"payload_comparable"`
    PayloadMethodCount int `json:"payload_method_count"`
    InterfaceType IRTypeID `json:"interface_type"`
    DuePackages []typedIRManualOrdinaryIterPackage `json:"due_packages"`
    InitPackages []typedIRManualOrdinaryIterInitPackage `json:"init_packages"`
    FirstDuePackage typedIRManualOrdinaryIterPackage `json:"first_due_package"`
    BeforeInitializerCount int `json:"before_initializer_count"`
    SelectedProviderDependencies []string `json:"selected_provider_dependencies"`
    DirectTypeUseCount int `json:"direct_type_use_count"`
    PushOperationCount int `json:"push_operation_count"`
    SortOperationCount int `json:"sort_operation_count"`
    Consumers []string `json:"consumers"`
    PrivateUseCount int `json:"private_use_count"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    IgnoredGoFiles []string `json:"ignored_go_files"`
    SourcePins map[string]string `json:"source_pins"`
    NonraceSourcePins map[string]string `json:"nonrace_source_pins"`
    RuntimeBaseline string `json:"runtime_baseline"`
    RuntimeBaselineSHA256 string `json:"runtime_baseline_sha256"`
}

type typedIRManualOrdinaryIterStartup struct {
    action *typedIRIterStartup
    beforeInitializerCount int
    witness typedIRManualOrdinaryIterStartupReceipt
}

func prepareTypedIRManualOrdinaryIterStartup(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    input *typedIRManualOrdinaryResourceInput)(*typedIRManualOrdinaryIterStartup,error){
    fail:=func(reason string)(*typedIRManualOrdinaryIterStartup,error){
        return nil,fmt.Errorf("unproved ordinary resource stock startup action: %s",reason)
    }
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||q==nil||q.program!=p||q.familyBindings!=b||
        q.inventoryPending||q.stock==nil||!q.stock.matches(p,q)||q.stock.bindings!=b||
        p.StockProfile==nil||input==nil||p.manualOrdinaryResources!=input||input.program!=p||
        input.use==nil||p.dependencyCapsuleInput!=nil{return fail("actual ordinary host transaction")}
    s:=q.stock
    actions:=s.initializationActions()
    if len(actions)==0{
        if s.iterStartup!=nil{return fail("empty action roster with actual iter provider")}
        return nil,nil
    }
    r:=s.iterStartup
    if len(actions)!=1||r==nil||actions[0]!=r||r.stock!=s{
        return fail(fmt.Sprintf("action_count=%d iter_present=%t first_action_type=%T",len(actions),r!=nil,actions[0]))
    }
    if r.facts==nil||r.facts.program!=p||r.facts.planner!=q||r.facts.profile!=p.StockProfile||
        r.facts.stock==nil||r.facts.stock.Path()!="iter"||!r.facts.stock.Complete()||
        p.packageIDs[r.facts.stock]!=0||!p.StockPaths["iter"]||
        r.facts.inventory==nil||r.facts.nonrace==nil||r.facts.runtimeFile==""||
        r.facts.privateName!="goexitPanicValue"||r.facts.privateUseCount<=0||
        !typedIRStockInventorySameSet(r.facts.consumers,[]string{"Pull","Pull2"})||
        r.box==nil||r.pointer==0||r.interfaceType==0||p.IntBits!=64{
        return fail("actual canonical iter private allocation/source/box")
    }
    if len(r.dependencies)!=0||len(r.facts.typeUses)!=0{
        return fail(fmt.Sprintf("iter selected_provider_dependencies=%d direct_type_uses=%d",len(r.dependencies),len(r.facts.typeUses)))
    }
    for _,used:=range q.standardUses{
        if used[r.facts.stock]{return fail("actual generated direct iter operation/type observer")}
    }
    push,sorts:=s.pushIter,s.sorts
    if push==nil||push.stock!=s||push.iter!=nil||len(push.source)!=0||push.used()||len(push.iterDependencies())!=0{
        count:=0;if push!=nil{count=len(push.sites)}
        return fail(fmt.Sprintf("actual push descriptor not empty: operation_count=%d",count))
    }
    if sorts==nil||sorts.stock!=s||sorts.owner!=nil||sorts.inventory!=nil||sorts.used()||
        len(sorts.usedBy)!=0||len(sorts.iterDependencies())!=0||
        !reflect.DeepEqual(sorts.sourceSpec,typedIRStockInventorySpec{}){
        count:=0;if sorts!=nil{count=len(sorts.calls)}
        return fail(fmt.Sprintf("actual sort descriptor not empty: operation_count=%d",count))
    }
    // The original provider owns the exact physical source inventory,
    // sole checked new(int) into any InitOrder, canonical type-only
    // source uses, private consumer census and actual due roster.
    // Revalidate this same real action rather than dropping it as
    // supposedly inert or providing an additional startup operation.
    if err:=r.revalidate();err!=nil{return fail("actual iter startup source revalidation: "+err.Error())}
    if r.box.Dynamic==nil{return fail("missing actual iter private boxed dynamic value")}
    name,named:=typedIRFmtTypeSpelling(r.box.Dynamic.Go)
    if !named||name!="*int"||r.box.Dynamic.Name!=name||r.box.Dynamic.ID!=r.pointer||
        !r.box.Dynamic.Comparable||len(r.box.Dynamic.Methods)!=0||
        typedIRFmtOrdinaryAggregateSupported(r.box.Dynamic.Go)||typedIRFmtSyntaxAggregateSupported(r.box.Dynamic.Go)||
        typedIRFmtByteElement(r.box.Dynamic.Go)!=nil||q.fmtNestedRoots[r.pointer]||q.fmtNestedMethods[r.pointer]!=0{
        return fail("different actual canonical iter private payload name/key/methods/formatter")
    }
    actualDue,err:=typedIRIterDuePackages(p);if err!=nil{return nil,err}
    if len(actualDue)==0||!reflect.DeepEqual(actualDue,r.due)||
        len(p.InitPackages)!=len(p.Packages)-1{
        return fail(fmt.Sprintf("actual iter due=%d init_packages=%d",len(actualDue),len(p.InitPackages)))
    }
    out:=typedIRManualOrdinaryIterStartupReceipt{
        Schema:"go2rust-ordinary-resource-stock-iter-startup/v1",
        Owner:"iter",Action:"private_init",PrivateVar:r.facts.privateName,
        Initializer:"new(int) boxed into any",ActionSymbol:"crate::go_iter_startup::initialize",
        PayloadType:r.pointer,PayloadName:name,PayloadComparable:r.box.Dynamic.Comparable,
        PayloadMethodCount:len(r.box.Dynamic.Methods),InterfaceType:r.interfaceType,
        DuePackages:[]typedIRManualOrdinaryIterPackage{},InitPackages:[]typedIRManualOrdinaryIterInitPackage{},
        SelectedProviderDependencies:[]string{},DirectTypeUseCount:len(r.facts.typeUses),
        PushOperationCount:len(push.sites),SortOperationCount:len(sorts.calls),
        Consumers:append([]string(nil),r.facts.consumers...),PrivateUseCount:r.facts.privateUseCount,
        GoFiles:strings.Split(r.facts.inventory.goOrder,"\x00"),
        CompiledGoFiles:strings.Split(r.facts.inventory.compiledOrder,"\x00"),
        IgnoredGoFiles:strings.Split(r.facts.inventory.ignoredOrder,"\x00"),
        SourcePins:typedIRStockIterPrivateSourceSpec().sources,
        NonraceSourcePins:typedIRStockNonraceSourceSpec().sources,
        RuntimeBaseline:"runtime/proc.go",
        RuntimeBaselineSHA256:"b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6",
    }
    seen:=map[IRPackageID]bool{}
    dueIndex:=0
    for _,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||seen[id]{return fail("different actual local initializer order")}
        seen[id]=true
        row:=&p.Packages[id]
        source:=p.SourcePackage(id)
        if row.ID!=id||source==nil||row.Source!=source||source.Type==nil||
            p.packageIDs[source.Type]!=id||row.Path==""||source.Type.Path()!=row.Path||
            len(row.InitFuncs)!=0{return fail("different actual local initializer owner or explicit callback")}
        if row.InitFunction!=0{
            f:=p.Function(row.InitFunction)
            if f==nil||f.Symbol!=row.InitFunction||f.Package!=id||!f.InitOwner{
                return fail("different actual original initializer function")
            }
        }
        item:=typedIRManualOrdinaryIterPackage{ID:id,Path:row.Path}
        out.InitPackages=append(out.InitPackages,typedIRManualOrdinaryIterInitPackage{id,row.Path,row.InitFunction})
        if r.dueFor(id){
            if dueIndex>=len(actualDue)||actualDue[dueIndex]!=id{return fail("different actual ordered iter due package")}
            out.DuePackages=append(out.DuePackages,item)
            dueIndex++
            if out.FirstDuePackage.ID==0{out.FirstDuePackage=item}
        }else if out.FirstDuePackage.ID==0&&row.InitFunction!=0{
            out.BeforeInitializerCount++
        }
    }
    if dueIndex!=len(actualDue)||out.FirstDuePackage.ID==0{return fail("missing actual earliest iter initialization boundary")}
    return &typedIRManualOrdinaryIterStartup{action:r,beforeInitializerCount:out.BeforeInitializerCount,witness:out},nil
}

func(r *typedIRManualOrdinaryIterStartup) receipt()any{
    if r==nil{return nil}
    out:=r.witness
    out.DuePackages=append([]typedIRManualOrdinaryIterPackage{},out.DuePackages...)
    out.InitPackages=append([]typedIRManualOrdinaryIterInitPackage{},out.InitPackages...)
    out.SelectedProviderDependencies=append([]string{},out.SelectedProviderDependencies...)
    out.Consumers=append([]string{},out.Consumers...)
    out.GoFiles=append([]string{},out.GoFiles...)
    out.CompiledGoFiles=append([]string{},out.CompiledGoFiles...)
    out.IgnoredGoFiles=append([]string{},out.IgnoredGoFiles...)
    clone:=func(in map[string]string)map[string]string{
        out:=map[string]string{};for k,v:=range in{out[k]=v};return out
    }
    out.SourcePins=clone(out.SourcePins)
    out.NonraceSourcePins=clone(out.NonraceSourcePins)
    return out
}

func(r *typedIRManualOrdinaryIterStartup) revalidate(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    input *typedIRManualOrdinaryResourceInput)error{
    now,err:=prepareTypedIRManualOrdinaryIterStartup(p,b,q,input);if err!=nil{return err}
    if (r==nil)!=(now==nil){return fmt.Errorf("different actual ordinary iter startup action presence")}
    if r==nil{return nil}
    if r.action!=now.action||r.beforeInitializerCount!=now.beforeInitializerCount||
        !reflect.DeepEqual(r.witness,now.witness){return fmt.Errorf("different actual ordinary iter startup action receipt")}
    return nil
}
