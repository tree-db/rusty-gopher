package compiler

// Dormant sort import startup is not a sort operation. Keep the original
// archive source edge and native startup order, with the existing private
// iter allocation. The independently checked dormant source/graph proof
// supplies no owner for Ints, Strings, Sort, or any sort.Interface value.
import (
    "bytes"
    "fmt"
    "go/types"
    "path/filepath"
    "reflect"
    "slices"
)

type typedIRDormantSortEffects struct {
    stock *preparedTypedIRStock
    archive *typedIROrdinaryArchivedSource
    graph *typedIRArchivedGraph
    main, dep, iter *types.Package
    archiveDigest string
    source *typedIRDormantSortSource
    inventories []*typedIRStockInventoryReceipt
    startup *typedIRIterStartup
    due []IRPackageID
    owners []IRPackageID
    nativeOrder []string
    iterIndex,sortIndex int
}

// Only this new dormant startup tier uses this archived command profile.
// In particular the existing MathPureOrdinaryCommand remains unchanged,
// and a nonnil historical compatibility receipt is neither discarded nor
// authenticated here as a supported historical runtime.
func typedIRDormantSortArchiveProfile(s *preparedTypedIRStock) bool {
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||
        s.profile==nil||s.program.StockProfile!=s.profile||s.bindings==nil||
        s.bindings.Program!=s.program||s.bindings.Graph==nil||
        (s.owner.stock!=nil&&s.owner.stock!=s){return false}
    p,b:=s.program,s.bindings
    a,g:=p.archiveSource,b.Graph
    if a==nil||p.Compiler==nil||!typedIRFmtRecoveryOrdinaryCommand(p)||
        !typedIRProcessExitOrdinary(p)||p.IntBits!=64||p.GoSizes==nil||
        p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||
        p.pureSDKDiagnostic!=nil||p.exampleSourceProofMode||
        p.exampleSourceRoot!=nil||p.exampleCapture!=nil||p.selectedSourceModules!=nil||
        p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||p.readableModulePlan!=nil||
        p.constantEarlyReturnExplicitAppend||p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||
        p.Compiler.heapProfileName!=""||p.Compiler.heapClasses!=""||
        a.ownedAuthor||a.resourceForeignUse!=nil||a.graph==nil||a.graph.checker==nil||
        a.graph.checker.c!=p.Compiler||a.graph.ownedSource!=nil||a.graph.resourceForeign!=nil||
        a.moduleLimit!=0||a.graph.moduleLimit!=0||a.probe==nil||a.graph.runtimeRoots==nil||
        len(a.pin.Modules)==0||len(a.origins)==0||a.root!=p.Compiler.root||a.cache!=a.env.GOMODCACHE||
        !typedIROrdinaryArchiveEligible(a.root,a.probe,a.env)||
        a.env.GOROOT!=s.profile.GoRoot||a.env.GOVERSION!=s.profile.GoVersion||
        a.env.GOOS!=s.profile.GoOS||a.env.GOARCH!=s.profile.GoArch||
        a.env.GOAMD64!=s.profile.GoAMD64||a.env.GOFLAGS!=s.profile.GoFlags||
        a.env.GOEXPERIMENT!=s.profile.GoExperiment||
        s.profile.GoVersion!="go1.26.3"||s.profile.GoOS!="linux"||s.profile.GoArch!="amd64"||
        s.profile.GoAMD64!="v1"||s.profile.GoFlags!=""||s.profile.GoExperiment!=""||
        !p.StockPaths["runtime"]||!p.StockPaths["sort"]||!p.StockPaths["iter"]||
        g.manualPlan!=nil||g.selectedSourceProgram!=nil||g.archiveCutObservation!=nil||
        g.constantEarlyReturnProgram!=nil||len(g.order)!=len(p.InitPackages)||
        len(g.localResourceCallbacks)!=0||g.expanded!=len(g.instances){return false}
    for j,id:=range p.InitPackages {
        if p.SourcePackage(id)==nil||g.order[j]!=p.SourcePackage(id){return false}
    }
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Symbol!=p.Entry||entry.Instance==0||entry.Entry==0||
        entry.InitOwner||entry.Receiver!=0||entry.Closure!=0||len(entry.Params)!=0||len(entry.Results)!=0||
        entry.Decl==nil||entry.Decl.Name==nil||entry.File==0||int(entry.File)>=len(p.Files)||
        b.functions[entry.Instance]!=p.Entry{return false}
    src:=p.SourcePackage(entry.Package)
    origin,ok:=p.Symbols[p.Entry].Object.(*types.Func)
    instance:=g.Instance(entry.Instance)
    if src==nil||src.Type==nil||src.Info==nil||!ok||origin==nil||origin.Origin()!=origin||
        src.Info.Defs[entry.Decl.Name]!=origin||instance==nil||instance.External||instance.InitOwner||
        instance.Origin!=origin||instance.Package!=src||instance.Decl!=entry.Decl||
        instance.Signature==nil||len(instance.Args)!=0||!types.Identical(instance.Signature,origin.Type())||
        p.packageIDs[src.Type]!=entry.Package||p.Compiler.pkgs[a.graph.main]!=src||
        g.packages[src.Type]!=src||src.Type.Path()!=a.graph.main||
        a.graph.runtimeRoots.MainRoot!=a.graph.main||a.graph.runtimeRoots.RuntimeRoot!="runtime"{return false}
    f:=p.Files[entry.File]
    if f.AST==nil||f.Package!=entry.Package||f.ID!=entry.File||p.fileIDs[f.AST]!=entry.File||
        src.Module==nil||!src.Module.Main||src.Module.Dir!=a.root||src.ImportPath!=a.graph.main{return false}
    if _,archived:=a.origins[f.AST];archived{return false}
    name:=p.Compiler.fs.PositionFor(f.AST.Pos(),false).Filename
    rel,err:=filepath.Rel(a.root,name)
    return err==nil&&in(a.root,name)&&f.Physical==name&&f.Path==filepath.ToSlash(rel)&&
        bytes.Equal(f.Source,a.graph.checker.captured[f.AST])
}

func prepareTypedIRDormantSortEffects(s *preparedTypedIRStock,dep *types.Package,imported map[*types.Package]bool)(*typedIRDormantSortEffects,error){
    bad:=func(s string)(*typedIRDormantSortEffects,error){return nil,fmt.Errorf("unproved archived dormant sort startup: %s",s)}
    if !typedIRDormantSortArchiveProfile(s)||dep==nil||dep.Path()!="sort"||dep.Name()!="sort"||!dep.Complete()||
        len(imported)==0{return bad("actual archived command and canonical sort import")}
    p,q,a:=s.program,s.owner,s.program.archiveSource
    if p.packageIDs[dep]!=0{return bad("actual external sort")}
    canonical,err:=q.actualStockPackage("sort")
    if err!=nil{return nil,err}
    if canonical!=dep{return bad("actual canonical sort export")}
    // Reopen the complete authenticated source graph, including native
    // runtime roots, selected manifests and physical source. This is not
    // a call to final archive startup or compatibility admission.
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    receipt,err:=a.sourceReceipt(p)
    if err!=nil{return nil,err}
    order,err:=typedIRArchivedStartupSchedule(a.rows)
    if err!=nil||!slices.Equal(order,a.graph.runtimeRoots.EffectiveOrder){return bad("original native stock startup order")}
    rank:=map[string]int{}
    for j,path:=range order{if path==""||rank[path]!=0{return bad("unique native stock node")};rank[path]=j+1}
    iterIndex,sortIndex:=rank["iter"],rank["sort"]
    if iterIndex==0||sortIndex<=iterIndex{return bad("actual iter before sort")}
    if s.iterStartup==nil||s.iterStartup.stock!=s||s.iterStartup.facts==nil||
        s.iterStartup.box==nil||s.iterStartup.facts.program!=p||s.iterStartup.facts.planner!=q||
        s.iterStartup.facts.profile!=s.profile{return bad("real existing iter startup action")}
    iter,err:=typedIRStockPushIteratorPackage(q)
    if err!=nil{return nil,err}
    if iter!=s.iterStartup.facts.stock{return bad("canonical real iter action")}
    due,err:=typedIRIterDuePackages(p)
    if err!=nil{return nil,err}
    if len(due)==0||!slices.Equal(due,s.iterStartup.due){return bad("actual original iter due package roster")}
    for _,id:=range due{
        src:=p.SourcePackage(id)
        if src==nil||src.Type==nil||rank[src.Type.Path()]<=iterIndex||!s.iterStartup.dueFor(id){return bad("actual native iter before source")}
    }
    var owners []IRPackageID
    for _,row:=range p.Packages[1:]{
        if row.Source==nil||row.Source.Type==nil{return bad("actual checked source owner")}
        src:=row.Source.Type
        // No contact is fabricated in the physical native operation ledger.
        if q.standardUses[src][dep]{return bad("actual active sort operation ledger")}
        n:=0
        for _,x:=range src.Imports(){if x==dep{n++}else if x==nil||x.Path()=="sort"{return bad("different checked sort import")}}
        if imported[src]!=(n==1)||n>1{return bad("complete actual sort import roster")}
        if n==0{continue}
        if row.ID==0||p.packageIDs[src]!=row.ID||rank[src.Path()]<=sortIndex||
            !s.iterStartup.dueFor(row.ID){return bad("actual original sort importer after its startup")}
        owners=append(owners,row.ID)
    }
    if len(owners)!=len(imported){return bad("different exact sort importer count")}
    // Exact existing six-package sort delta, including only the pinned
    // zero-only reflectlite declaration and actual iter allocation; this
    // grants no sort method/interface/body operation. Independently join
    // each selected archive row to the very same ordinary stock profile.
    inventories,err:=typedIRStockSortIntsStartup(s)
    if err!=nil{return nil,err}
    specs:=typedIRStockSortIntsSpecs()
    if len(inventories)!=len(specs){return bad("complete existing stock sort closure")}
    for _,spec:=range specs{
        n:=0
        for _,row:=range a.rows{
            if row.ImportPath!=spec.path{continue}
            if !row.Standard||!row.Goroot||!row.DepOnly||row.ForTest!=""||
                row.Module!=nil||!reflect.DeepEqual(row.GoPackage,s.profile.packages[spec.path])||
                rank[spec.path]==0||rank[spec.path]>sortIndex{return bad("same selected stock sort dependency")}
            n++
        }
        if n!=1{return bad("unique selected stock sort dependency")}
    }
    source,err:=prepareTypedIRDormantSortSource(s,dep,imported)
    if err!=nil{return nil,err}
    if source==nil{return bad("actual checked dormant sort source and graph absence")}
    return &typedIRDormantSortEffects{stock:s,archive:a,graph:a.graph,main:p.SourcePackage(p.Function(p.Entry).Package).Type,
        dep:dep,iter:iter,archiveDigest:externalSHA(receipt),source:source,inventories:inventories,
        startup:s.iterStartup,due:append([]IRPackageID(nil),due...),owners:owners,nativeOrder:append([]string(nil),order...),
        iterIndex:iterIndex-1,sortIndex:sortIndex-1},nil
}

func(a *typedIRDormantSortEffects) same(b *typedIRDormantSortEffects)bool{
    if a==nil||b==nil{return a==b}
    if a.stock!=b.stock||a.archive!=b.archive||a.graph!=b.graph||a.main!=b.main||a.dep!=b.dep||a.iter!=b.iter||
        a.archiveDigest!=b.archiveDigest||a.startup!=b.startup||a.iterIndex!=b.iterIndex||a.sortIndex!=b.sortIndex||
        !slices.Equal(a.due,b.due)||!slices.Equal(a.owners,b.owners)||!slices.Equal(a.nativeOrder,b.nativeOrder)||
        len(a.inventories)!=len(b.inventories)||a.source==nil||b.source==nil||!a.source.same(b.source){return false}
    for j,x:=range a.inventories{if !x.same(b.inventories[j]){return false}}
    return true
}

// The final registry independently creates the actual native action
// projection. Require the already retained iter action to occur at its
// original stock node exactly once; other action owners remain governed
// by their own unchanged proofs. No addition/removal/reordering.
func(a *typedIRDormantSortEffects) finalProjection()error{
    if a==nil||a.stock==nil||a.archive==nil||a.source==nil||
        !a.stock.matches(a.stock.program,a.stock.owner)||a.stock.iterStartup!=a.startup{
        return fmt.Errorf("missing retained archived dormant sort startup")
    }
    s:=a.stock
    order,steps,err:=a.archive.preparedStockActionProjection(s.program,s.owner,s.initializationActions())
    if err!=nil{return err}
    if !slices.Equal(order,a.nativeOrder){return fmt.Errorf("different archived dormant sort startup order")}
    n:=0
    for _,step:=range steps{
        if step.Kind=="stock-action"&&step.Owner=="iter"{
            actions:=s.initializationActions()
            if step.NativeIndex!=a.iterIndex||step.ActionIndex<0||step.ActionIndex>=len(actions)||actions[step.ActionIndex]!=a.startup{
                return fmt.Errorf("different retained dormant sort iter startup action")
            }
            n++
        }
        if step.Kind=="source"&&slices.Contains(a.owners,step.Source)&&step.NativeIndex<=a.sortIndex{
            return fmt.Errorf("different original dormant sort importer startup order")
        }
    }
    if n!=1{return fmt.Errorf("different original dormant sort iter action count")}
    return nil
}

func(q *typedIRStockSortIntsProvider) ownsDormant(source,dep *types.Package)bool{
    if q==nil||q.origin!=nil||q.dormant==nil||q.stock==nil||q.dormant.stock!=q.stock||
        q.dormant.dep!=dep||source==nil||!q.stock.matches(q.stock.program,q.stock.owner)||
        q.stock.owner.standardUses[source][dep]||!slices.Contains(q.dormant.owners,q.stock.program.packageIDs[source]){
        return false
    }
    return q.revalidate(q.stock)==nil
}
