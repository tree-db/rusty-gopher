package compiler

// Actual explicit fixed dependency capsule coordinator. Source/foreign
// custody, user-declared supported observers, real effect units and
// actual linked order are separate authorities. None of the existing
// default/closed-source stock ownership rules is relaxed.

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strconv"
    "strings"
)

type typedIRDependencyCapsuleInput struct {
    plan *typedIRDependencyCapsulePlan
    selection *typedIRDependencyCapsuleSelection
    native *typedIRDependencyCapsuleNativeInput
    sourceSHA string
}

// The effect planner binds these real concrete emitters to represented
// units. The manifest supplies neither Rust code nor function symbols.
type typedIRDependencyCapsuleActionBinding struct {
    local []IRSymbolID
    iter *typedIRIterStartup
    crcStock *typedIRCRC32RootAction
    crcExternal *typedIRSelectedCRC32AliasAction
    resourceRoot *typedIRManualResourceErrorRoot
}

type preparedTypedIRDependencyCapsules struct {
    input *typedIRDependencyCapsuleInput
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    stockGraph *typedIRStockDependencyGraph
    crc *typedIRSelectedCRC32ExternalProvider
    textErrors *typedIRSelectedTextErrorCalls
    endian *typedIRSelectedLittleEndianCalls
    values *typedIRSelectedCapsuleValueOperations
    lexical *typedIRSelectedByteLexicalCalls
    parseUint *typedIRSelectedParseUintCalls
    resource *typedIRManualResourcePlan
    final *typedIRDependencyCapsuleFinalEffects
    projection *typedIRFixedInitProjection
    sites map[typedIRDependencyCapsuleSiteKey]*typedIRDependencyCapsuleExpectedSite
    emitted map[typedIRDependencyCapsuleSiteKey]typedIRDependencyCapsuleEmittedSite
    carrierPhysical *typedIRManualResourceCarrierPhysicalState
    startup []typedIRDependencyCapsuleEmittedAction
    started,finished bool
    sidecarSHA string
}

// Preliminary stock preparation may need the real iter root and box
// before dynamic root binding. Determine only actual local dependency
// membership, using the same already source-checked explicit selected
// owner closure. Do not use this list as a capsule startup schedule.
func typedIRDependencyCapsuleIterDuePackages(p *IRProgram)([]IRPackageID,error){
    if p==nil||p.dependencyCapsuleInput==nil{return nil,fmt.Errorf("missing actual selected dependency capsule membership")}
    in:=p.dependencyCapsuleInput
    sel,plan:=in.selection,in.plan
    if sel==nil||plan==nil||plan.selection!=sel||p.StockProfile==nil{return nil,fmt.Errorf("different actual selected dependency capsule membership")}
    if err:=sel.revalidate();err!=nil{return nil,err}
    done,active,memo:=map[string]bool{},map[string]bool{},map[string]bool{}
    var reaches func(string)(bool,error)
    reaches=func(path string)(bool,error){
        if done[path]{return memo[path],nil}
        if active[path]{return false,fmt.Errorf("cyclic actual selected dependency capsule source edges")}
        row:=sel.byPath[path]
        if row==nil{return false,fmt.Errorf("missing actual selected dependency capsule edge")}
        if !typedIRDependencyCapsuleLocal(row)||p.localSourceDisposition!=nil&&p.localSourceDisposition.sourceOnly(path){
            owner:=plan.owner(path)
            if owner==nil||owner.plan!=plan||owner.row!=row{return false,fmt.Errorf("missing actual selected dependency capsule owner")}
        }
        if path=="iter"{
            if !row.Standard||!row.Goroot||!p.StockPaths[path]{return false,fmt.Errorf("different actual selected iter owner")}
            done[path],memo[path]=true,true;return true,nil
        }
        active[path]=true
        defer delete(active,path)
        var due bool
        for _,raw:=range row.Imports{
            path:=raw;if mapped:=row.ImportMap[raw];mapped!=""{path=mapped}
            v,err:=reaches(path);if err!=nil{return false,err}
            due=due||v
        }
        done[path],memo[path]=true,due
        return due,nil
    }
    var out []IRPackageID
    for _,pkg:=range p.Packages[1:]{
        source:=p.SourcePackage(pkg.ID)
        row:=sel.byPath[pkg.Path]
        if source==nil||source.Type==nil||pkg.Source!=source||row==nil||!typedIRDependencyCapsuleLocal(row)||
            source.Type.Path()!=pkg.Path||p.packageIDs[source.Type]!=pkg.ID{return nil,fmt.Errorf("different actual local selected dependency capsule source")}
        imports:=map[string]bool{}
        for _,raw:=range row.Imports{
            path:=raw;if mapped:=row.ImportMap[raw];mapped!=""{path=mapped}
            imports[path]=true
        }
        if len(imports)!=len(source.Type.Imports()){return nil,fmt.Errorf("different actual local source dependency membership")}
        for _,dep:=range source.Type.Imports(){
            if dep==nil||!imports[dep.Path()]{return nil,fmt.Errorf("different actual local selected dependency import")}
            delete(imports,dep.Path())
            if id:=p.packageIDs[dep];id!=0{
                checked:=p.SourcePackage(id)
                if checked==nil||checked.Type!=dep{return nil,fmt.Errorf("different actual local import owner")}
            }else{
                owner:=plan.owner(dep.Path())
                if owner==nil||owner.Package==nil||owner.Package.Type!=dep{return nil,fmt.Errorf("different actual selected nonlocal import owner")}
            }
        }
        due,err:=reaches(pkg.Path);if err!=nil{return nil,err}
        if due{out=append(out,pkg.ID)}
    }
    return out,nil
}

func typedIRDependencyCapsuleCRCTypeAlias(plan *typedIRDependencyCapsulePlan,
    owner *typedIRDependencyCapsuleOwner)(*typedIRReadOnlyArrayAliasCorroboration,error){
    if plan==nil||owner==nil||owner.plan!=plan||owner.Package==nil||owner.Source!=owner.Package||
        owner.Package.Type==nil||owner.Export==nil||plan.independent==nil{return nil,fmt.Errorf("missing actual selected external CRC alias source/export owner")}
    source,other:=owner.Package.Type,owner.Export
    sourceAlias,_:=source.Scope().Lookup("Table").(*types.TypeName)
    exportAlias,_:=other.Scope().Lookup("Table").(*types.TypeName)
    if sourceAlias==nil||exportAlias==nil{return nil,fmt.Errorf("missing actual selected CRC Table alias")}
    canonical,_:=types.Unalias(sourceAlias.Type()).(*types.Named)
    corroborating,_:=types.Unalias(exportAlias.Type()).(*types.Named)
    if canonical==nil||corroborating==nil||canonical.Obj()==nil||corroborating.Obj()==nil||
        canonical.Obj().Pkg()==nil||corroborating.Obj().Pkg()==nil{return nil,fmt.Errorf("different actual selected CRC Table owner")}
    stock:=plan.owner(canonical.Obj().Pkg().Path())
    if stock==nil||stock.row==nil||!stock.row.Standard||stock.Package==nil||stock.Package.Type!=canonical.Obj().Pkg(){
        return nil,fmt.Errorf("different actual selected canonical CRC stock alias owner")
    }
    if err:=stock.revalidate();err!=nil{return nil,err}
    // Complete the actual separate archive importer object; never use
    // the original source-side nominal object as its corroboration.
    independentStock,err:=plan.corroboratingOwner(stock.row.ImportPath)
    if err!=nil{return nil,err}
    if independentStock==nil||!independentStock.Complete()||independentStock!=corroborating.Obj().Pkg()||
        independentStock==stock.Package.Type{return nil,fmt.Errorf("different actual independent CRC stock alias owner")}
    return typedIRCheckedReadOnlyArrayAliasCorroboration(source,other,sourceAlias,exportAlias,canonical,corroborating)
}

// Runs after the actual dynamic graph is bound, before the ordinary
// whole IR/local manual verification. No source disposition, import
// authority or startup action is selected by these operation proofs.
func(p *IRProgram) prepareDependencyCapsuleOperations(b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if p==nil{return fmt.Errorf("missing fixed dependency capsule program")}
    if p.dependencyCapsuleInput==nil{
        if p.dependencyCapsuleProgram!=nil{return fmt.Errorf("unowned fixed dependency capsule operation receipt")}
        return nil
    }
    in:=p.dependencyCapsuleInput
    if in.plan==nil||in.selection==nil||in.native==nil||in.plan.selection!=in.selection||
        p.dependencyCapsuleProgram!=nil||p.externalPlan!=nil||p.externalValueStartup!=nil||p.Entry==0||
        len(p.TestRoots)!=0||p.manualPlan==nil||p.manualPlan.program!=p||len(p.manualPlan.omissions)==0||
        b==nil||b.Program!=p||b.Graph==nil||b.Graph.manualPlan!=p.manualPlan||b.Graph.expanded!=len(b.Graph.instances)||
        q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||q.methodSymbols==nil||
        q.stock==nil||!q.stock.matches(p,q)||q.stock.bindings!=b{
        return fmt.Errorf("different actual final fixed dependency capsule operation graph")
    }
    p.capsuleProgress.phase("capsule.operation_source")
    if err:=in.selection.revalidate();err!=nil{return err}
    if err:=in.native.revalidate(in.selection,in.sourceSHA);err!=nil{return err}
    g,crcOwner,err:=in.plan.prepareOperationSourceGraph(p,b,q)
    if err!=nil{return err}
    if g==nil||g.program!=p||g.planner!=q||crcOwner==nil||crcOwner.plan!=in.plan{
        return fmt.Errorf("missing actual selected capsule stock and external operation owners")
    }
    p.capsuleProgress.phase("capsule.operation_receipts")
    alias,err:=typedIRDependencyCapsuleCRCTypeAlias(in.plan,crcOwner)
    if err!=nil{return err}
    crc,err:=prepareTypedIRSelectedCRC32ExternalProvider(q.stock,crcOwner,alias)
    if err!=nil{return err}
    newCalls,err:=prepareTypedIRSelectedTextErrorCalls(q.stock,g)
    if err!=nil{return err}
    var endian *typedIRSelectedLittleEndianCalls
    if in.plan.selectedValueScope(){endian,err=prepareTypedIRSelectedLittleEndianReadWriteCalls(q.stock,g)
    }else{endian,err=prepareTypedIRSelectedLittleEndianCalls(q.stock,g)}
    if err!=nil{return err}
    r:=&preparedTypedIRDependencyCapsules{input:in,program:p,bindings:b,planner:q,stockGraph:g,
        crc:crc,textErrors:newCalls,endian:endian}
    // Only the explicit coherent extended stock provider set, validated
    // by the same source graph and actual selected owner identities,
    // may request the additional value-operation receipt. No command
    // name, local package or original input determines this choice.
    if in.plan.selectedValueScope(){
        selected:=func(path string)(*types.Package,error){
            owner:=in.plan.owner(path)
            if owner==nil||owner.plan!=in.plan||owner.row==nil||!owner.row.Standard||owner.spec==nil||owner.spec.Role!="stock_checked"||
                owner.Source==nil||owner.Source.Type==nil||owner.Source.Type.Path()!=path||owner.Source.Info==nil||
                owner.Package==nil||owner.Package.Type==nil||owner.Package.Type.Path()!=path||
                owner.Export!=owner.Package.Type{return nil,fmt.Errorf("different actual selected value-operation source owner: %s",path)}
            if err:=owner.revalidate();err!=nil{return nil,err}
            return owner.Package.Type,nil
        }
        bytesOwner,err:=selected("bytes");if err!=nil{return err}
        fmtOwner,err:=selected("fmt");if err!=nil{return err}
        errorOwner,err:=selected("errors");if err!=nil{return err}
        shaOwner,err:=selected("crypto/sha256");if err!=nil{return err}
        if in.plan.selectedValuePlainErrorf(){
            r.values,err=prepareTypedIRSelectedCapsuleValueOperationsWithPlainErrorf(q.stock,g,r.textErrors,bytesOwner,fmtOwner,errorOwner,shaOwner,in.plan.selectedValueErrorIs())
        }else if in.plan.selectedValueErrorIs(){r.values,err=prepareTypedIRSelectedCapsuleValueOperations(q.stock,g,r.textErrors,bytesOwner,fmtOwner,errorOwner,shaOwner)
        }else{r.values,err=prepareTypedIRSelectedCapsuleValueOperationsNewOnly(q.stock,g,r.textErrors,bytesOwner,fmtOwner,errorOwner,shaOwner)}
        if err!=nil{return err}
        if r.values==nil{return fmt.Errorf("missing actual selected value-operation receipt")}
        if in.plan.selectedLexicalScope(){
            filepathOwner,err:=selected("path/filepath");if err!=nil{return err}
            stringsOwner,err:=selected("strings");if err!=nil{return err}
            strconvOwner,err:=selected("strconv");if err!=nil{return err}
            r.lexical,err=prepareTypedIRSelectedByteLexicalCalls(q.stock,g,filepathOwner,stringsOwner)
            if err!=nil{return err}
            r.parseUint,err=prepareTypedIRSelectedParseUintCalls(q.stock,g,strconvOwner,r.textErrors,"nil_observed")
            if err!=nil{return err}
            if r.lexical==nil||r.parseUint==nil{return fmt.Errorf("missing actual selected lexical/numeric operation receipts")}
        }
    }
    if in.plan.selectedLexicalScope()!=(r.lexical!=nil&&r.parseUint!=nil){return fmt.Errorf("different actual selected lexical/numeric operation scope")}
    if in.plan.localV5(){
        if p.boundedSpreadAppend!=nil||in.plan.manifest.BoundedSpreadAppend!="checked_preallocated_no_growth"{
            return fmt.Errorf("different actual explicit v5 bounded spread append scope")
        }
        p.boundedSpreadAppend,err=prepareTypedIRBoundedSpreadAppend(p,b,q)
        if err!=nil{return err}
        if p.boundedSpreadAppend==nil||len(p.boundedSpreadAppend.sites)==0{return fmt.Errorf("missing actual bounded spread append sites")}
    }else if p.boundedSpreadAppend!=nil{return fmt.Errorf("unowned selected bounded spread append scope")}
    p.capsuleProgress.phase("capsule.resource_lifetime")
    if p.manualResourcePlan!=nil{
        if p.localSourceDisposition==nil||p.manualResourcePlan.program!=p||p.manualResourcePlan.input!=in||p.manualResourcePlan.use!=nil||r.values==nil{
            return fmt.Errorf("different actual explicit resource scope")
        }
        r.resource=p.manualResourcePlan
        if err:=r.resource.revalidateInputs();err!=nil{return err}
        use,err:=prepareTypedIRManualResourceUseProof(p,b,r.resource.source,r.manualResourceReadonlyBoundary)
        if err!=nil{return err}
        if use==nil{return fmt.Errorf("missing actual readonly resource lifetime/borrow proof")}
        if err:=use.interfaceScope(q);err!=nil{return err}
        r.resource.use=use
    }else if p.localSourceDisposition!=nil{return fmt.Errorf("missing actual explicit resource plan")}
    if in.plan.localV5(){
        local:=p.manualLocalResourcePlan
        if local==nil||local.program!=p||local.input!=in||local.source==nil||local.use!=nil||local.dual!=nil||
            r.resource==nil||r.resource.use==nil||p.boundedSpreadAppend==nil||
            in.plan.manifest.BoundedSpreadAppend!="checked_preallocated_no_growth"{
            return fmt.Errorf("missing actual explicit v5 dual resource source and bounded append scope")
        }
        local.use,err=prepareTypedIRManualLocalResourceUseProof(p,b,q,local.source,r.localResourceCallbackBoundary)
        if err!=nil{return err}
        if local.use==nil{return fmt.Errorf("missing actual selected local nominal resource use")}
        local.dual,err=prepareTypedIRManualDualResourceUseProof(p,b,q,r.resource.use,local.use)
        if err!=nil{return err}
        if local.dual==nil||local.source.capsuleOwnedTypes==nil{return fmt.Errorf("missing actual selected dual resource use/private source proof")}
        if err:=local.source.capsuleOwnedTypes.verifyProgram(p,b,q,local.use,local.dual);err!=nil{return err}
    }else if p.manualLocalResourcePlan!=nil||p.boundedSpreadAppend!=nil{return fmt.Errorf("unowned selected local/append scope")}
    p.capsuleProgress.phase("capsule.operation_sites")
    if err:=r.prepareSites();err!=nil{return err}
    p.dependencyCapsuleProgram=r
    return nil
}

func(r *preparedTypedIRDependencyCapsules) verifyOperations()error{
    if r==nil||r.program==nil||r.program.dependencyCapsuleInput!=r.input||r.program.dependencyCapsuleProgram!=r||
        r.input==nil||r.input.plan==nil||r.input.selection==nil||r.input.native==nil||
        r.bindings==nil||r.bindings.Program!=r.program||r.bindings.Graph==nil||
        r.bindings.Graph.manualPlan!=r.program.manualPlan||r.bindings.Graph.expanded!=len(r.bindings.Graph.instances)||
        r.planner==nil||r.planner.program!=r.program||r.planner.familyBindings!=r.bindings||
        r.planner.inventoryPending||r.planner.stock==nil||!r.planner.stock.matches(r.program,r.planner)||
        r.stockGraph==nil||r.crc==nil||r.textErrors==nil||r.endian==nil{
        return fmt.Errorf("different actual fixed dependency capsule operation transaction")
    }
    r.program.capsuleProgress.phase("capsule.operations_revalidate")
    if err:=r.stockGraph.revalidateSource();err!=nil{return err}
    if err:=r.crc.revalidate(r.planner.stock);err!=nil{return err}
    if err:=r.textErrors.revalidate(r.planner.stock);err!=nil{return err}
    if err:=r.endian.revalidate(r.planner.stock);err!=nil{return err}
    if (r.values!=nil)!=r.input.plan.selectedValueScope(){return fmt.Errorf("different actual selected value-operation scope")}
    if r.values!=nil{
        if r.values.constructors!=r.textErrors||r.values.allowPlainErrorf!=r.input.plan.selectedValuePlainErrorf(){
            return fmt.Errorf("different actual selected original error constructor receipt or explicit plain Errorf scope")
        }
        if err:=r.values.revalidate(r.planner.stock);err!=nil{return err}
    }
    if r.input.plan.selectedLexicalScope()!=(r.lexical!=nil&&r.parseUint!=nil)||
        (r.lexical==nil)!=(r.parseUint==nil){return fmt.Errorf("different actual selected lexical/numeric scope")}
    if r.lexical!=nil{
        if r.lexical.stock!=r.planner.stock||r.lexical.graph!=r.stockGraph||
            r.parseUint.stock!=r.planner.stock||r.parseUint.graph!=r.stockGraph||r.parseUint.constructors!=r.textErrors{
            return fmt.Errorf("different actual selected lexical/numeric provider ownership")
        }
        if err:=r.lexical.revalidate(r.planner.stock);err!=nil{return err}
        if err:=r.parseUint.revalidate(r.planner.stock);err!=nil{return err}
    }
    if r.resource!=r.program.manualResourcePlan{return fmt.Errorf("different actual explicit resource operation source")}
    if r.resource!=nil{
        if r.resource.use==nil{return fmt.Errorf("missing actual readonly resource use proof")}
        if err:=r.resource.revalidateInputs();err!=nil{return err}
        if err:=r.resource.use.revalidate();err!=nil{return err}
        if err:=r.resource.use.interfaceScope(r.planner);err!=nil{return err}
    }
    if r.input.plan.localV5(){
        local,spread:=r.program.manualLocalResourcePlan,r.program.boundedSpreadAppend
        if local==nil||local.program!=r.program||local.input!=r.input||local.use==nil||local.dual==nil||
            r.resource==nil||local.dual.outer!=r.resource.use||local.dual.local!=local.use||
            spread==nil||spread.program!=r.program||spread.bindings!=r.bindings||spread.planner!=r.planner||len(spread.sites)==0{
            return fmt.Errorf("different actual selected v5 dual resource and bounded append scope")
        }
        if err:=local.revalidateInputs();err!=nil{return err}
        if err:=local.use.revalidate();err!=nil{return err}
        if err:=local.dual.revalidate();err!=nil{return err}
        if local.source==nil||local.source.capsuleOwnedTypes==nil{return fmt.Errorf("missing actual selected capsule owned private TypeSpec proof")}
        if err:=local.source.capsuleOwnedTypes.verifyProgram(r.program,r.bindings,r.planner,local.use,local.dual);err!=nil{return err}
        if err:=spread.revalidate();err!=nil{return err}
    }else if r.program.manualLocalResourcePlan!=nil||r.program.boundedSpreadAppend!=nil{return fmt.Errorf("unowned selected v5 operation receipt")}
    return r.revalidateSites()
}

// Only after the completed whole common verifier and actual v3 source
// disposition may the finite selected effect/observer authority bind
// startup. The actual native artifact fixes only this ordinary order;
// no general Go linker/runtime or private implementation parity claim.
func(p *IRProgram) finishDependencyCapsuleProgram(b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if p==nil{return fmt.Errorf("missing actual dependency capsule program")}
    if p.dependencyCapsuleInput==nil{
        if p.dependencyCapsuleProgram!=nil{return fmt.Errorf("unowned fixed dependency capsule program")}
        return nil
    }
    r:=p.dependencyCapsuleProgram
    if r==nil||r.bindings!=b||r.planner!=q||r.final!=nil||r.projection!=nil||
        p.manualUnsafeRegions==nil||p.manualUnsafeRegions.program!=p||p.manualUnsafeRegions.planner!=q{
        return fmt.Errorf("missing actual final common/local-v3 dependency capsule graph")
    }
    p.capsuleProgress.phase("capsule.manual_regions_revalidate")
    if err:=p.manualUnsafeRegions.revalidate();err!=nil{return err}
    if err:=r.verifyOperations();err!=nil{return err}
    final,err:=r.input.plan.bindFinal(r)
    if err!=nil{return err}
    if final==nil||final.graph==nil||final.effects==nil||final.actions==nil{
        return fmt.Errorf("missing complete actual fixed dependency capsule source/effect proof")
    }
    p.capsuleProgress.phase("capsule.startup_projection")
    n:=r.input.native
    projection,err:=typedIRPlanFixedLinkedInit(p,final.graph,n.linked,n.receiptSHA,n.spec.BinarySHA256,final.effects,final.staticOrder)
    if err!=nil{return err}
    r.final,r.projection=final,projection
    return r.verifyActionBindings()
}

func(r *preparedTypedIRDependencyCapsules) owner(id typedIRFixedInitOwnerID)*typedIRFixedInitOwner{
    if r==nil||r.final==nil||r.final.graph==nil{return nil}
    for j:=range r.final.graph.owners{owner:=&r.final.graph.owners[j];if owner.id==id{return owner}}
    return nil
}
func(r *preparedTypedIRDependencyCapsules) unit(ref typedIRFixedInitRef)*typedIRFixedInitUnit{
    if r==nil||r.final==nil{return nil}
    for j:=range r.final.effects{
        owner:=&r.final.effects[j];if owner.owner!=ref.owner{continue}
        for k:=range owner.units{unit:=&owner.units[k];if unit.id==ref.unit{return unit}}
    }
    return nil
}

// Require a typed emitter action for the exact represented source
// effect. A declared action string alone cannot supply executable code.
func(r *preparedTypedIRDependencyCapsules) actionID(ref typedIRFixedInitRef,a typedIRDependencyCapsuleActionBinding)(string,error){
    owner,unit:=r.owner(ref.owner),r.unit(ref)
    if owner==nil||unit==nil||unit.disposition!=typedIRFixedInitRepresented||
        (unit.phase!=typedIRFixedInitStatic&&unit.phase!=typedIRFixedInitTask){
        return "",fmt.Errorf("unowned actual represented fixed dependency action")
    }
    count:=0
    if len(a.local)!=0{count++}
    if a.iter!=nil{count++}
    if a.crcStock!=nil{count++}
    if a.crcExternal!=nil{count++}
    if a.resourceRoot!=nil{count++}
    if count!=1{return "",fmt.Errorf("different actual fixed dependency action kind")}
    p:=r.program
    if len(a.local)!=0{
        if len(a.local)!=1||owner.local==0||int(owner.local)>=len(p.Packages)||p.SourcePackage(owner.local)==nil||
            p.SourcePackage(owner.local).Type!=owner.checker{return "",fmt.Errorf("different actual fixed local initialization action")}
        sym:=a.local[0]
        pkg:=p.Packages[owner.local]
        found:=0;if pkg.InitFunction!=0&&pkg.InitFunction==sym{found++}
        for _,id:=range pkg.InitFuncs{if id==sym{found++}}
        fn:=p.Function(sym)
        if found!=1||fn==nil||fn.Package!=owner.local||len(fn.Params)!=0||len(fn.Results)!=0||fn.Receiver!=0{
            return "",fmt.Errorf("different actual fixed local initializer symbol")
        }
        return "local-init-symbol-"+strconv.Itoa(int(sym)),nil
    }
    if a.resourceRoot!=nil{
        root:=a.resourceRoot
        if r.resource==nil||r.final==nil||!owner.sourceOnly||owner.local!=0||unit.phase!=typedIRFixedInitStatic||
            root.sourceOwner!=r.resource.owner||root.variable==nil||root.variable.Pkg()!=owner.checker||
            root.id!=ref.unit||root.proofSHA!=unit.proofSHA||!typedIRManualCanonicalDigest(root.proofSHA)||
            (root.role!="file_size"&&root.role!="out_of_bounds"){
            return "",fmt.Errorf("different actual source-owned resource static error root")
        }
        found:=0;for _,actual:=range r.final.resourceRoots{if actual==root{found++}}
        if found!=1{return "",fmt.Errorf("missing unique actual source-owned resource static root")}
        return "resource-error-root-"+root.role,nil
    }
    if owner.local!=0||owner.checker==nil{return "",fmt.Errorf("different actual nonlocal fixed initialization owner")}
    if a.iter!=nil{
        if unit.phase!=typedIRFixedInitTask{return "",fmt.Errorf("iter allocation requires its actual native task")}
        if a.iter!=r.planner.stock.iterStartup||a.iter.facts==nil||a.iter.facts.stock!=owner.checker{
            return "",fmt.Errorf("different actual fixed iter initialization action")
        }
        return "stock-iter-init",nil
    }
    if a.crcStock!=nil{
        if unit.phase!=typedIRFixedInitTask{return "",fmt.Errorf("CRC stock construction requires its actual native task")}
        if r.crc.stockOwner==nil||r.crc.stockOwner.Package==nil||r.crc.stockOwner.Package.Type!=owner.checker{
            return "",fmt.Errorf("different actual fixed CRC stock root owner")
        }
        for _,evidence:=range r.crc.stockActions{
            if evidence.action!=*a.crcStock{continue}
            if evidence.id!=ref.unit||evidence.proofSHA!=unit.proofSHA||
                evidence.initIndex!=a.crcStock.initIndex{
                return "",fmt.Errorf("different actual fixed CRC stock root effect receipt")
            }
            return "stock-crc32-init-"+strconv.Itoa(evidence.initIndex),nil
        }
        return "",fmt.Errorf("missing actual fixed CRC stock action")
    }
    if unit.phase!=typedIRFixedInitTask{return "",fmt.Errorf("CRC external alias construction requires its actual native task")}
    if r.crc.owner==nil||r.crc.owner.Package==nil||r.crc.owner.Package.Type!=owner.checker{
        return "",fmt.Errorf("different actual fixed CRC alias root owner")
    }
    for _,evidence:=range r.crc.aliases.actions{
        if evidence!=*a.crcExternal{continue}
        if evidence.id!=ref.unit||evidence.proofSHA!=unit.proofSHA{return "",fmt.Errorf("different actual fixed CRC alias effect receipt")}
        return "external-crc32-init-"+strconv.Itoa(evidence.initIndex),nil
    }
    return "",fmt.Errorf("missing actual fixed CRC alias action")
}

func(r *preparedTypedIRDependencyCapsules) verifyActionBindings()error{
    if r==nil||r.final==nil||r.projection==nil||len(r.final.actions)!=len(r.projection.actions){
        return fmt.Errorf("incomplete actual fixed dependency action census")
    }
    seen:=map[typedIRFixedInitRef]bool{}
    local:=map[IRSymbolID]bool{}
    stockCRC:=map[typedIRCRC32RootAction]bool{}
    externalCRC:=map[typedIRSelectedCRC32AliasAction]bool{}
    iter:=false
    resourceRoots:=map[*typedIRManualResourceErrorRoot]bool{}
    for _,ref:=range r.projection.actions{
        action,ok:=r.final.actions[ref]
        if !ok||seen[ref]{return fmt.Errorf("missing or repeated fixed dependency action binding")}
        seen[ref]=true
        id,err:=r.actionID(ref,action);if err!=nil{return err}
        if id!=r.unit(ref).action{return fmt.Errorf("different actual projected emitter action identity")}
        if len(action.local)!=0{
            sym:=action.local[0];if local[sym]{return fmt.Errorf("duplicate actual local fixed dependency action")};local[sym]=true
        }else if action.iter!=nil{
            if iter{return fmt.Errorf("duplicate actual iter action")};iter=true
        }else if action.crcStock!=nil{
            if stockCRC[*action.crcStock]{return fmt.Errorf("duplicate actual CRC stock root action")};stockCRC[*action.crcStock]=true
        }else if action.resourceRoot!=nil{
            if resourceRoots[action.resourceRoot]{return fmt.Errorf("duplicate actual resource static root action")};resourceRoots[action.resourceRoot]=true
        }else{
            if externalCRC[*action.crcExternal]{return fmt.Errorf("duplicate actual CRC external alias action")};externalCRC[*action.crcExternal]=true
        }
    }
    for _,pkg:=range r.program.Packages[1:]{
        if pkg.InitFunction!=0&&!local[pkg.InitFunction]{return fmt.Errorf("missing actual local InitOrder action")}
        for _,sym:=range pkg.InitFuncs{if !local[sym]{return fmt.Errorf("missing actual original explicit local init action")}}
    }
    if iter!=(r.planner.stock.iterStartup!=nil)||len(stockCRC)!=len(r.crc.roots.actions)||
        len(externalCRC)!=len(r.crc.aliases.actions){
        return fmt.Errorf("incomplete actual represented stock and external root actions")
    }
    if r.resource!=nil{
        if len(resourceRoots)!=2||len(r.final.resourceRoots)!=2{return fmt.Errorf("incomplete actual source-owned resource static roots")}
        for _,root:=range r.final.resourceRoots{if !resourceRoots[root]{return fmt.Errorf("missing actual source-owned resource static root action")}}
    }else if len(resourceRoots)!=0||len(r.final.resourceRoots)!=0{return fmt.Errorf("unowned resource static root action")}
    return r.verifyCRCLazyAndRootOrder()
}

// The real original sequential Castagnoli lazy state is represented at
// the verified external alias trigger, not emitted as startup work.
// Check its exact source/effect proof and source action prerequisites.
func(r *preparedTypedIRDependencyCapsules) verifyCRCLazyAndRootOrder()error{
    if r.crc==nil||r.crc.stockOwner==nil||r.crc.owner==nil||r.crc.stockOwner.Package==nil||r.crc.owner.Package==nil{
        return fmt.Errorf("missing actual selected CRC fixed effect owner")
    }
    var stockID,externalID typedIRFixedInitOwnerID
    for _,owner:=range r.final.graph.owners{
        if owner.checker==r.crc.stockOwner.Package.Type{stockID=owner.id}
        if owner.checker==r.crc.owner.Package.Type{externalID=owner.id}
    }
    if stockID==0||externalID==0||stockID==externalID{return fmt.Errorf("different actual CRC fixed effect owner identity")}
    positions:=map[typedIRFixedInitRef]int{}
    for j,ref:=range r.projection.actions{positions[ref]=j+1}
    var ieeeRoot,castConstructor typedIRFixedInitRef
    last:=0
    for _,evidence:=range r.crc.stockActions{
        ref:=typedIRFixedInitRef{stockID,evidence.id}
        pos:=positions[ref]
        if pos<=last{return fmt.Errorf("different actual original CRC stock root initialization order")}
        last=pos
        switch evidence.action.kind{
        case crc32RootIEEETable:ieeeRoot=ref
        case crc32RootCastagnoliOnce:castConstructor=ref
        }
    }
    if ieeeRoot.owner==0||castConstructor.owner==0{return fmt.Errorf("missing actual source CRC root prerequisites")}
    var castTrigger typedIRFixedInitRef
    for _,alias:=range r.crc.aliases.actions{
        ref:=typedIRFixedInitRef{externalID,alias.id}
        pos:=positions[ref]
        if pos<=last{return fmt.Errorf("different actual original CRC external root initialization order")}
        last=pos
        prerequisite:=ieeeRoot
        if alias.kind==selectedCRC32CastagnoliAlias{prerequisite=castConstructor;castTrigger=ref}
        unit:=r.unit(ref)
        found:=false
        for _,after:=range unit.after{if after==prerequisite{found=true}}
        if !found||positions[prerequisite]>=pos{return fmt.Errorf("missing actual CRC source root dependency action")}
    }
    if castTrigger.owner==0||len(r.crc.lazySites)!=2||len(r.projection.lazy)!=len(r.crc.lazySites){
        return fmt.Errorf("different actual represented CRC lazy state census")
    }
    for _,lazy:=range r.crc.lazySites{
        ref:=typedIRFixedInitRef{stockID,lazy.id}
        unit:=r.unit(ref)
        if lazy.owner!=r.crc.stockOwner||unit==nil||unit.phase!=typedIRFixedInitLazy||
            unit.disposition!=typedIRFixedInitRepresented||unit.proofSHA!=lazy.proofSHA||unit.action!=""||
            len(unit.after)!=0||positions[ref]!=0||
            lazy.constructor.id!=castConstructor.unit||lazy.trigger.id!=castTrigger.unit{
            return fmt.Errorf("different actual selected CRC lazy source/trigger proof")
        }
        found:=false
        for _,actual:=range r.projection.lazy{if actual==ref{found=true}}
        if !found{return fmt.Errorf("missing actual represented CRC lazy state unit")}
    }
    return nil
}

func(r *preparedTypedIRDependencyCapsules) revalidate()error{
    if err:=r.verifyOperations();err!=nil{return err}
    if r.final==nil||r.projection==nil||r.input.plan!=r.crc.owner.plan{return fmt.Errorf("missing actual final fixed dependency effect owner")}
    r.program.capsuleProgress.phase("capsule.native_revalidate")
    if err:=r.input.native.revalidate(r.input.selection,r.input.sourceSHA);err!=nil{return err}
    if err:=r.final.revalidate(r);err!=nil{return err}
    n:=r.input.native
    actual,err:=typedIRPlanFixedLinkedInit(r.program,r.final.graph,n.linked,n.receiptSHA,n.spec.BinarySHA256,r.final.effects,r.final.staticOrder)
    if err!=nil{return err}
    if !reflect.DeepEqual(actual,r.projection){return fmt.Errorf("different actual fixed linked dependency effect projection")}
    return r.verifyActionBindings()
}

func(p *IRProgram) verifyDependencyCapsuleProgram()error{
    if p==nil{return fmt.Errorf("missing fixed dependency capsule program")}
    if p.dependencyCapsuleInput==nil{
        if p.dependencyCapsuleProgram!=nil{return fmt.Errorf("unowned fixed dependency capsule output")}
        return nil
    }
    r:=p.dependencyCapsuleProgram
    if r==nil||!r.finished||p.Compiler==nil||!typedIRManualCanonicalDigest(r.sidecarSHA)||
        typedIRManualDigest(p.Compiler.files["go2rust-dependency-capsules.json"])!=r.sidecarSHA{
        return fmt.Errorf("missing actual fixed dependency capsule output receipt")
    }
    if err:=r.revalidate();err!=nil{return err}
    p.capsuleProgress.phase("capsule.emitted_physical_verify")
    if err:=p.verifyDependencyCapsulePhysicalSites(p.Compiler.files);err!=nil{return err}
    if err:=r.verifyManualResourceAssets(p.Compiler.files);err!=nil{return err}
    if err:=r.verifyEmittedStartup(irRustEmitter{p:p,interfaces:r.planner},"src/main.rs",p.Compiler.files);err!=nil{return err}
    fresh,err:=r.makeReceipt("src/main.rs",p.Compiler.files)
    if err!=nil{return err}
    if !bytes.Equal(fresh,p.Compiler.files["go2rust-dependency-capsules.json"]){return fmt.Errorf("different actual final fixed dependency capsule receipt")}
    return nil
}

func(p *IRProgram) ownsDependencyCapsuleImport(source,dep *types.Package)bool{
    if p==nil||p.dependencyCapsuleInput==nil||p.dependencyCapsuleProgram==nil{return false}
    r:=p.dependencyCapsuleProgram
    return r.program==p&&r.input==p.dependencyCapsuleInput&&r.final!=nil&&r.projection!=nil&&r.final.ownsImport(source,dep)
}
func(e irRustEmitter) dependencyCapsuleInstruction(i IRInstr)(string,bool,error){
    if e.p==nil||e.p.dependencyCapsuleInput==nil{return "",false,nil}
    r:=e.p.dependencyCapsuleProgram
    if r==nil||r.final==nil||r.projection==nil||r.crc==nil||r.planner!=e.interfaces{
        return "",true,fmt.Errorf("missing concrete fixed dependency capsule operation owner")
    }
    // Existing canonical stock operations retain their normal renderer
    // and actual source/site proofs. Only the explicitly selected value
    // receipt and exact external CRC operation use this dispatcher.
    if r.resource!=nil{
        if text,handled,err:=r.resource.instruction(e,i);handled||err!=nil{return text,handled,err}
    }
    if r.values!=nil{
        if text,handled,err:=r.values.instruction(e,i);handled||err!=nil{return text,handled,err}
    }
    if r.lexical!=nil{
        if text,handled,err:=r.lexical.instruction(e,i);handled||err!=nil{return text,handled,err}
    }
    return r.crc.instruction(e,i)
}

// The actual ordered projection is the sole root startup authority in
// this explicit mode. Ordinary local/stock dueFor writer is not called.
func(e irRustEmitter) writeDependencyCapsuleInitializers(root *strings.Builder)error{
    if e.p==nil||root==nil||e.p.dependencyCapsuleProgram==nil{return fmt.Errorf("missing fixed dependency capsule writer")}
    r:=e.p.dependencyCapsuleProgram
    if r.final==nil||r.projection==nil||r.planner!=e.interfaces||!r.started||r.finished||len(r.startup)!=0{
        return fmt.Errorf("different fixed dependency capsule root emission")
    }
    if err:=r.verifyActionBindings();err!=nil{return err}
    for _,ref:=range r.projection.actions{
        action:=r.final.actions[ref]
        id,err:=r.actionID(ref,action);if err!=nil{return err}
        var code string
        switch{
        case len(action.local)!=0:code=fmt.Sprintf("    %s();\n",e.symbol(action.local[0]))
        case action.iter!=nil:code,err=action.iter.startupCode(e)
        case action.crcStock!=nil:code,err=r.crc.stockActionCode(e,*action.crcStock)
        case action.crcExternal!=nil:code,err=r.crc.externalActionCode(e,*action.crcExternal)
        case action.resourceRoot!=nil:code=fmt.Sprintf("    crate::go_manual_resource_errors::init_%s();\n",action.resourceRoot.role)
        default:return fmt.Errorf("missing actual fixed dependency emitter action")
        }
        if err!=nil{return err}
        if strings.TrimSpace(code)==""||!strings.HasSuffix(code,"\n")||strings.Count(code,"\n")!=1{
            return fmt.Errorf("different actual represented fixed startup statement")
        }
        if !strings.HasPrefix(code,"    "){code="    "+code}
        start:=root.Len();root.WriteString(code)
        r.startup=append(r.startup,typedIRDependencyCapsuleEmittedAction{Owner:ref.owner,Unit:ref.unit,Action:id,
            Start:start,End:root.Len(),SHA256:typedIRManualDigest([]byte(code))})
    }
    return nil
}

// Hand-owned callbacks may enter exact generated functions, but an
// external direct dependency at those generated call sites only when it
// is the already selected, source-checked lexical/numeric operation.
func(r *preparedTypedIRDependencyCapsules) localResourceCallbackBoundary(f *IRFunction,call *ast.CallExpr,target *typedIRInstance)(bool,error){
    if r==nil||r.program==nil||r.bindings==nil||f==nil||call==nil||target==nil||
        r.program.Function(f.Symbol)!=f||r.bindings.Graph.Instance(target.ID)!=target||
        r.lexical==nil||r.parseUint==nil{return false,fmt.Errorf("different actual selected local resource generated callback boundary")}
    match:=func(site *typedIRCheckedExternalFunctionSite)(bool,error){
        if site==nil||site.caller!=f||site.expression!=call||site.instance!=target{return false,nil}
        if site.program!=r.program||site.bindings!=r.bindings||site.origin!=target.Origin{
            return false,fmt.Errorf("different actual selected local resource callback call identity")
        }
        now,err:=typedIRCheckedDirectDependencyFunctionCall(r.bindings,f,site.block,site.index,site.origin)
        if err!=nil{return false,err}
        if !now.same(site){return false,fmt.Errorf("changed actual selected local resource callback external site")}
        return true,nil
    }
    count:=0
    for _,row:=range r.lexical.sites{yes,err:=match(row.site);if err!=nil{return false,err};if yes{count++}}
    for _,row:=range r.parseUint.sites{yes,err:=match(row.site);if err!=nil{return false,err};if yes{count++}}
    if count>1{return false,fmt.Errorf("duplicate selected local resource callback boundary")}
    return count==1,nil
}
