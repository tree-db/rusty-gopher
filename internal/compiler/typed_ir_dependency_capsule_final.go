package compiler

// Fixed command dependency-capsule final source/effect authority.
// Selected source, original checked object identities, actual linked tasks,
// operation receipts and explicit scope of unrepresented implementation
// effects remain distinct. This is not a general Go runtime initializer
// or a claim about upstream private implementation equivalence.

import (
    "encoding/json"
    "fmt"
    "go/types"
    "path/filepath"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

func typedIRDependencyCapsuleDigest(parts ...string) string {
    raw,err:=json.Marshal(parts)
    if err!=nil{panic(err)}
    return typedIRManualDigest(raw)
}
func typedIRDependencyCapsuleJSONDigest(v any)(string,error){
    raw,err:=json.Marshal(v);if err!=nil{return "",err}
    return typedIRManualDigest(raw),nil
}

func(plan *typedIRDependencyCapsulePlan) prepareOperationSourceGraph(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRStockDependencyGraph,*typedIRDependencyCapsuleOwner,error){
    if plan==nil||p==nil||b==nil||b.Program!=p||q==nil||q.program!=p||p.StockProfile==nil||
        q.inventoryPending||q.familyBindings!=b{return nil,nil,fmt.Errorf("missing actual capsule operation source graph")}
    if _,err:=plan.sourceSnapshot();err!=nil{return nil,nil,err}
    var specs []typedIRStockInventorySpec
    var crc *typedIRDependencyCapsuleOwner
    for _,row:=range plan.selection.rows{
        owner:=plan.owner(row.ImportPath)
        if owner==nil{continue}
        switch owner.spec.Provider{
        case "external_crc32":
            if crc!=nil||owner.Source==nil||owner.Source!=owner.Package{return nil,nil,fmt.Errorf("different actual selected external CRC source owner")}
            crc=owner
        case "implementation_private","stock_filepath_base_checked","stock_filepath_base_dir_fromslash_checked",typedIRByteLexicalExtendedPathRuntimeRole,"stock_strings_byte_lexical","stock_strconv_parse_uint":
            selected,err:=plan.selectedLexicalPlainSourceOwner(owner);if err!=nil{return nil,nil,err}
            if !selected{
                if owner.spec.Provider!="implementation_private"{return nil,nil,fmt.Errorf("unowned actual selected lexical source role")}
                continue
            }
            fallthrough
        case "stock_text_error","stock_little_endian","import_only",
             "stock_text_error_is","stock_little_endian_read_write","stock_bytes_equal",
             "stock_fmt_errorf_single_wrap","stock_fmt_errorf_scalar_and_single_wrap","stock_sha256_sum256":
            if !row.Standard{return nil,nil,fmt.Errorf("different actual stock operation source owner")}
            spec:=typedIRStockInventorySpec{path:row.ImportPath,name:row.Name,selected:append([]string(nil),owner.physical.GoFiles...),sources:map[string]string{}}
            for _,file:=range owner.files{
                switch file.role{case "go","ignored_go":spec.sources[file.name]=file.sha256
                case "ignored_other": // not a compiled/selected source file
                default:return nil,nil,fmt.Errorf("selected plain-Go operation source has foreign file: %s/%s",row.ImportPath,file.name)}
            }
            specs=append(specs,spec)
        }
    }
    if crc==nil{return nil,nil,fmt.Errorf("missing explicit selected external CRC provider owner")}
    g,err:=prepareTypedIRStockDependencyGraph(q,p.StockProfile,specs...);if err!=nil{return nil,nil,err}
    for _,spec:=range specs{
        o,n:=plan.owner(spec.path),g.nodes[spec.path]
        if o==nil||n==nil||o.Package.Type!=n.owner||!typedIRImportOnlySameSites(o.local,n.local)||!typedIRImportOnlySameSites(o.blockers,n.blockers){
            return nil,nil,fmt.Errorf("different actual selected stock source/effect node: %s",spec.path)
        }
    }
    for path,actual:=range g.owners{
        o:=plan.owner(path);if o==nil||o.Package.Type!=actual{return nil,nil,fmt.Errorf("different canonical operation dependency owner")}
    }
    return g,crc,nil
}

type typedIRDependencyCapsuleFinalEffects struct {
    plan *typedIRDependencyCapsulePlan
    prepared *preparedTypedIRDependencyCapsules
    graph *typedIRFixedInitGraph
    effects []typedIRFixedInitOwnerEffects
    staticOrder []typedIRFixedInitRef
    actions map[typedIRFixedInitRef]typedIRDependencyCapsuleActionBinding
    licenses map[string][]byte
    owners map[string]*typedIRFixedInitOwner
    localCoverage map[typedIRFixedInitOwnerID]*typedIRFixedLocalInitCoverage
    observers []typedIRImportOnlyProviderObserver
    additional []typedIRImportOnlyProviderOwner
    observerSHA string
    sourceSHA string
    zero map[string]*typedIRImportOnlyZeroCrossingReceipt
    scanCounts map[string]typedIRImportOnlyCounts
    inactiveTypeMetadataSHA string
    subsetUse *typedIRSelectedSubsetUseProof
    subsetUseSHA string
    lexicalScope *typedIRSelectedLexicalFinalScope
    taskByOwner map[typedIRFixedInitOwnerID]typedIRNativeELFTask
    usedNativeTaskGroupOmissions map[string]bool
    immutableRootStartupSHA string
    resourceRoots []*typedIRManualResourceErrorRoot
    guardedResourceWrapSHA string
    guardedResourceWrap any
    boundedSpreadAppendSHA,copyOutSHA,lexicalSourceSHA,parseUintSourceSHA string
    boundedSpreadAppend,copyOut,lexicalSource,parseUintSource any
    localOwnedTypesSHA string
    localOwnedTypes any
    scopeSHA string
}

func(f *typedIRDependencyCapsuleFinalEffects) ready(r *preparedTypedIRDependencyCapsules)error{
    if f==nil||f.plan==nil||r==nil||f.prepared!=r||r.input==nil||r.input.plan!=f.plan||
        r.input.selection==nil||f.plan.selection!=r.input.selection||r.input.native==nil||r.input.native.linked==nil||
        r.program==nil||r.program.dependencyCapsuleInput!=r.input||r.program.dependencyCapsuleProgram!=r||r.bindings==nil||r.bindings.Program!=r.program||r.bindings.Graph==nil||
        r.planner==nil||r.planner.program!=r.program||r.planner.familyBindings!=r.bindings||r.planner.inventoryPending||
        r.planner.stock==nil||!r.planner.stock.matches(r.program,r.planner)||r.planner.stock.bindings!=r.bindings||
        r.stockGraph==nil||r.stockGraph.program!=r.program||r.stockGraph.planner!=r.planner||
        r.crc==nil||r.textErrors==nil||r.endian==nil{
        return fmt.Errorf("different actual final dependency capsule transaction")
    }
    if err:=f.plan.recheckManifest();err!=nil{return err}
    if f.plan.selectedValueScope()!=(r.values!=nil){return fmt.Errorf("different actual explicit selected value operation scope")}
    if f.plan.localV3(){
        if r.resource==nil||r.resource!=r.program.manualResourcePlan||r.resource.program!=r.program||
            r.resource.input!=r.input||r.resource.local!=r.program.localSourceDisposition||
            r.resource.local!=f.plan.localDisposition||r.resource.owner==nil||r.resource.source==nil||
            r.resource.use==nil||!f.plan.selectedValueScope()||f.plan.selectedValueErrorIs(){
            return fmt.Errorf("missing actual explicit checked resource transaction")
        }
        if err:=r.resource.revalidateInputs();err!=nil{return err}
        if err:=r.resource.use.revalidate();err!=nil{return err}
        if err:=r.resource.use.interfaceScope(r.planner);err!=nil{return err}
    }else if r.resource!=nil||r.program.localSourceDisposition!=nil{return fmt.Errorf("unexpected actual local source-only resource transaction")}
    if f.plan.localV4(){
        p:=r.program
        use:=p.selectedSubsetUse
        if use==nil||use.program!=p||use.bindings!=r.bindings||use.planner!=r.planner||
            use.partition!=p.privateInitializerPartition||use.foreign!=p.selectedSourceDispositions||
            use.foreign==nil||use.foreign.manifestSHA!=f.plan.digest{
            return fmt.Errorf("missing actual final generated local subset no-live proof")
        }
        // receipt() itself recomputes and compares the complete
        // actual E proof. Consume that same checked value rather than
        // performing an identical adjacent second no-live census.
        receipt,err:=use.receipt();if err!=nil{return err}
        for path:=range f.plan.localSubsetSpecs(){
            pkg:=f.plan.localDisposition.checked(path)
            if pkg==nil||!use.coversOwner(pkg){return fmt.Errorf("missing actual final generated subset source/no-live owner")}
        }
        sha,err:=typedIRDependencyCapsuleJSONDigest(receipt);if err!=nil{return err}
        if !typedIRManualCanonicalDigest(sha){return fmt.Errorf("different actual final generated subset no-live digest")}
        f.subsetUse,f.subsetUseSHA=use,sha
    }else if r.program.selectedSubsetUse!=nil||r.program.privateInitializerPartition!=nil{
        return fmt.Errorf("unexpected generated local subset proof in legacy capsule")
    }
    if err:=r.input.selection.revalidate();err!=nil{return err}
    if err:=r.stockGraph.revalidateSource();err!=nil{return err}
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) operationProofs()error{
    r:=f.prepared;s:=r.planner.stock
    if r.crc.owner==nil||r.crc.owner.spec==nil||r.crc.stockOwner==nil||r.crc.stockOwner.spec==nil||
        r.textErrors.owner==nil||r.endian.owner==nil||
        f.plan.owner(r.crc.owner.spec.Path)!=r.crc.owner||
        r.crc.owner.spec.Provider!="external_crc32"||r.crc.stockOwner==nil||
        f.plan.owner(r.crc.stockOwner.spec.Path)!=r.crc.stockOwner||r.crc.stockOwner.spec.Provider!="stock_crc32"||
        f.plan.owner(r.textErrors.owner.Path())==nil||f.plan.owner(r.endian.owner.Path())==nil{
        return fmt.Errorf("different actual capsule operation provider owner")
    }
    if err:=r.crc.revalidate(s);err!=nil{return err}
    if err:=r.textErrors.revalidate(s);err!=nil{return err}
    if err:=r.endian.revalidate(s);err!=nil{return err}
    eo,bo:=f.plan.owner(r.textErrors.owner.Path()),f.plan.owner(r.endian.owner.Path())
    errorRole,endianRole:="stock_text_error","stock_little_endian"
    if f.plan.selectedValueScope(){
        endianRole="stock_little_endian_read_write"
        if f.plan.selectedValueErrorIs(){errorRole="stock_text_error_is"}
        v:=r.values
        if v==nil||v.errorOwner!=r.textErrors.owner||v.constructors!=r.textErrors||
            v.requiresIs!=f.plan.selectedValueErrorIs()||(v.errorIs!=nil)!=v.requiresIs||
            v.allowPlainErrorf!=f.plan.selectedValuePlainErrorf(){return fmt.Errorf("different actual selected text error/value owner")}
        if err:=v.revalidate(s);err!=nil{return err}
        fmtRole:="stock_fmt_errorf_single_wrap"
        if v.allowPlainErrorf{fmtRole="stock_fmt_errorf_scalar_and_single_wrap"}
        type valuePair struct{owner *types.Package;function *types.Func;role,name string}
        pairs:=[]valuePair{
            {v.bytesOwner,v.bytesEqual,"stock_bytes_equal","Equal"},
            {v.fmtOwner,v.errorf,fmtRole,"Errorf"},
            {v.shaOwner,v.shaSum256,"stock_sha256_sum256","Sum256"},
        }
        if v.requiresIs{pairs=append(pairs,valuePair{v.errorOwner,v.errorIs,"stock_text_error_is","Is"})}
        for _,pair:=range pairs{
            if pair.owner==nil||pair.function==nil||pair.function.Pkg()!=pair.owner||
                pair.owner.Scope().Lookup(pair.name)!=pair.function{
                return fmt.Errorf("different actual selected value function")
            }
            o:=f.plan.owner(pair.owner.Path())
            if o==nil||o.Package.Type!=pair.owner||o.spec.Provider!=pair.role||o.member(pair.function)==nil{
                return fmt.Errorf("different actual selected value source role: %s",pair.role)
            }
        }
    }
    if eo.Package.Type!=r.textErrors.owner||eo.spec.Provider!=errorRole||
        bo.Package.Type!=r.endian.owner||bo.spec.Provider!=endianRole||
        r.textErrors.graph!=r.stockGraph||r.endian.graph!=r.stockGraph||r.endian.readWrite!=f.plan.selectedValueScope()||
        len(r.textErrors.sites)==0||len(r.endian.sites)==0{return fmt.Errorf("different actual selected New/endian operation source")
    }
    // Preserve the previous initializer-only boundary. Version three
    // admits only independently checked ordinary generated New sites,
    // not an unproved nested or explicit initializer observing state.
    for _,site:=range r.textErrors.sites{
        if site.initializer==nil{
            if !f.plan.localV3()||site.site==nil||site.site.caller==nil||
                site.site.caller.InitOwner||site.site.caller.Closure!=0||site.site.caller.Decl==nil||
                (site.site.caller.Decl.Recv==nil&&site.site.caller.Decl.Name.Name=="init"){
                return fmt.Errorf("selected New operation is not an original local initializer store or checked ordinary caller")
            }
        }
    }
    if s.runtimeTarget!=nil&&s.runtimeTarget.stock!=nil{
        if err:=s.runtimeTarget.revalidate(r.program,r.program.StockProfile);err!=nil{return err}
        o:=f.plan.owner(s.runtimeTarget.stock.Path());if o==nil||o.Package.Type!=s.runtimeTarget.stock||o.spec.Provider!="runtime_target"{return fmt.Errorf("different actual runtime target source role")}
    }
    for _,a:=range s.initializationActions(){
        if s.iterStartup==nil||a!=s.iterStartup{return fmt.Errorf("unclassified actual represented stock initialization action")}
    }
    if s.iterStartup!=nil{
        if err:=s.iterStartup.revalidate();err!=nil{return err}
        o:=f.plan.owner(s.iterStartup.facts.stock.Path());if o==nil||o.Package.Type!=s.iterStartup.facts.stock||o.spec.Provider!="stock_iter"{return fmt.Errorf("different actual selected private iter root role")}
    }
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) buildSourceGraph(snapshot typedIRDependencyCapsuleSourceSnapshot)error{
    r:=f.prepared;p:=r.program;plan:=f.plan
    if len(snapshot.Packages)!=len(plan.selection.rows)||len(snapshot.Packages)==0{return fmt.Errorf("different actual selected source census")}
    g:=&typedIRFixedInitGraph{receiptSHA:typedIRDependencyCapsuleDigest(plan.digest,r.input.selection.receiptSHA,f.sourceSHA),
        owners:make([]typedIRFixedInitOwner,len(snapshot.Packages)),localDisposition:p.localSourceDisposition,subsetUse:f.subsetUse}
    f.graph=g;f.owners=map[string]*typedIRFixedInitOwner{}
    local:=map[string]IRPackageID{}
    for _,pkg:=range p.Packages[1:]{if local[pkg.Path]!=0{return fmt.Errorf("duplicate actual local source owner")};local[pkg.Path]=pkg.ID}
    for j,row:=range snapshot.Packages{
        selected:=&plan.selection.rows[j]
        if row.Path!=selected.ImportPath||f.owners[row.Path]!=nil{return fmt.Errorf("different current selected source owner order")}
        sha,err:=typedIRDependencyCapsuleJSONDigest(row);if err!=nil{return err}
        owner:=&g.owners[j]
        *owner=typedIRFixedInitOwner{id:typedIRFixedInitOwnerID(j+1),path:row.Path,local:local[row.Path],sourceSHA:sha,censusSHA:sha,
            imports:[]typedIRFixedInitOwnerID{},effectUnits:[]string{}}
        if typedIRDependencyCapsuleLocal(selected){
            if plan.localV3()&&plan.localDisposition.sourceOnly(row.Path){
                actual:=plan.localDisposition.checked(row.Path);selectedOwner:=plan.owner(row.Path)
                if owner.local!=0||actual==nil||actual.Type==nil||selectedOwner==nil||
                    selectedOwner.Package!=actual||selectedOwner.Source!=actual{return fmt.Errorf("different actual checked local source-only dependency owner")}
                owner.sourceOnly=true;owner.checker=actual.Type
            }else{
                if owner.local==0||p.SourcePackage(owner.local)==nil||p.SourcePackage(owner.local).Type==nil{return fmt.Errorf("missing actual generated local dependency owner")}
                owner.checker=p.SourcePackage(owner.local).Type
            }
        }else{
            o:=plan.owner(row.Path);if owner.local!=0||o==nil||o.Package==nil||o.Package.Type==nil{return fmt.Errorf("missing actual selected dependency owner")}
            owner.checker=o.Package.Type
        }
        f.owners[row.Path]=owner
        if row.Path==snapshot.Main{g.main=owner.id}
        if row.Path=="runtime"{g.runtime=owner.id}
    }
    for j,row:=range snapshot.Packages{
        o:=&g.owners[j]
        for _,path:=range row.Imports{
            dep:=f.owners[path];if dep==nil{return fmt.Errorf("unowned actual selected source import")};o.imports=append(o.imports,dep.id)
        }
        if o.local==0{
            actual:=plan.owner(o.path)
            if len(actual.imports)!=len(o.imports){return fmt.Errorf("different canonical selected direct source edge census")}
            for k,id:=range o.imports{if actual.imports[k]!=g.owners[int(id)-1].checker{return fmt.Errorf("different canonical selected source dependency")}}
        }
    }
    var checked *typedIRFixedInitCheckedGraph
    var err error
    if plan.localV4(){
        // This preliminary graph must still have all effect units
        // unbound. The final projection independently uses the strict
        // complete checked graph after actual source/observer binding.
        checked,err=typedIRCheckFixedInitSourceGraph(p,g)
    }else{checked,err=typedIRCheckFixedInitGraph(p,g)}
    if err!=nil{return err}
    _,tasks,err:=typedIRFixedInitLinkedTasks(g,checked,r.input.native.linked);if err!=nil{return err}
    f.taskByOwner=tasks
    return nil
}

// The linked task supplies actual function ownership and order, not
// an independent proof of the meaning of each function. The explicit
// trusted selected source effect scope and D/C original source receipts
// supply the latter claim. Nothing calls an omitted task in Rust.
func(f *typedIRDependencyCapsuleFinalEffects) taskDigest(o *typedIRFixedInitOwner,task *typedIRNativeELFTask,unitIDs []string)(string,error){
    if task==nil{return "",nil}
    expected:=typedIRNativeInitExpectedSymbol(o.path,f.graph.owners[int(f.graph.main)-1].path)
    if task.Symbol!=expected||task.Nfns==0||int(task.Nfns)!=len(task.Functions){return "",fmt.Errorf("different actual linked capsule task")}
    prefix:=strings.TrimSuffix(task.Symbol,"..inittask")
    if prefix==task.Symbol{prefix=strings.TrimSuffix(task.Symbol,".inittask")}
    if prefix==task.Symbol||prefix==""{return "",fmt.Errorf("different actual linked task package symbol")}
    for _,fn:=range task.Functions{
        if (fn.Symbol!=prefix+".init"&&!strings.HasPrefix(fn.Symbol,prefix+".init."))||
            fn.Code.Size==0||!typedIRManualCanonicalDigest(fn.Code.SHA256){return "",fmt.Errorf("unowned actual native linked task function: %s",fn.Symbol)}
    }
    sha,err:=typedIRDependencyCapsuleJSONDigest(task);if err!=nil{return "",err}
    return typedIRDependencyCapsuleDigest(append([]string{f.sourceSHA,o.sourceSHA,o.censusSHA,o.path,sha,f.plan.digest},unitIDs...)...),nil
}

func(f *typedIRDependencyCapsuleFinalEffects) prepareLocal(o *typedIRFixedInitOwner,task *typedIRNativeELFTask)error{
    r:=f.prepared
    source,groups,err:=typedIRFixedLocalInitGroups(r.program,r.bindings,o);if err!=nil{return err}
    // An unlinked source group is not no work. Only v3's separately
    // proven pure-value materialization may precede linked tasks.
    staticGroup:=task==nil&&len(groups)!=0
    if (task!=nil&&len(groups)==0)||(staticGroup&&(!f.plan.localV3()||len(groups)!=1||groups[0].decl!=nil)){
        return fmt.Errorf("unproved local static materialization or linked task grouping: %s",o.path)
    }
    c:=&typedIRFixedLocalInitCoverage{program:r.program,bindings:r.bindings,owner:o,source:source,task:task,sourceSHA:o.sourceSHA,
        groups:[]typedIRFixedLocalInitGroupCoverage{},units:[]typedIRFixedInitUnit{}}
    prefix:=""
    if task!=nil{
        if len(task.Functions)!=len(groups){return fmt.Errorf("different actual ordered native local initializer groups")}
        prefix=strings.TrimSuffix(task.Symbol,"..inittask")
        if prefix==task.Symbol{prefix=strings.TrimSuffix(task.Symbol,".inittask")}
    }
    explicit:=0
    census:=[]string{o.sourceSHA,"actual local source groups"}
    for j,group:=range groups{
        name:=prefix+".init"
        if group.decl!=nil{name+="."+strconv.Itoa(explicit);explicit++}
        phase,pure:=typedIRFixedInitTask,""
        if staticGroup{
            phase=typedIRFixedInitStatic
            pure,err=f.pureLocalStatic(group,o);if err!=nil{return err}
            name="actual-source-pure-static"
        }else if task==nil||task.Functions[j].Symbol!=name{return fmt.Errorf("different actual ordered native local init group: %s",name)}
        id:="local-group-"+strconv.Itoa(int(group.symbol))
        data:=[]string{o.sourceSHA,id,strconv.Itoa(int(group.instance.ID)),name}
        if pure!=""{data=append(data,pure)}
        for _,span:=range group.spans{
            if span.File==0||int(span.File)>=len(r.program.Files)||span.Start<0||span.End<=span.Start||span.End>len(r.program.Files[span.File].Source){return fmt.Errorf("different actual local effect source span")}
            file:=r.program.Files[span.File]
            data=append(data,strconv.Itoa(int(span.File)),strconv.Itoa(span.Start),strconv.Itoa(span.End),typedIRManualDigest(file.Source[span.Start:span.End]))
        }
        unit:=typedIRFixedInitUnit{id:id,phase:phase,disposition:typedIRFixedInitRepresented,proofSHA:typedIRDependencyCapsuleDigest(data...),pureSHA:pure}
        if len(c.units)>0{unit.after=[]typedIRFixedInitRef{{o.id,c.units[len(c.units)-1].id}}}
        c.groups=append(c.groups,typedIRFixedLocalInitGroupCoverage{group:typedIRFixedLocalInitGroupCopy(group),unit:id})
        c.units=append(c.units,unit);o.effectUnits=append(o.effectUnits,id);census=append(census,unit.proofSHA)
    }
    if f.plan.localV4()&&f.plan.localSubsetSpecs()[o.path]!=nil{
        if f.subsetUse==nil||f.subsetUse!=r.program.selectedSubsetUse||
            f.graph.subsetUse!=f.subsetUse||!f.subsetUse.coversOwner(source)||
            !typedIRManualCanonicalDigest(f.subsetUseSHA)||!typedIRManualCanonicalDigest(f.observerSHA)||
            len(o.subsetSourceOnly)!=0||task==nil||staticGroup{
            return fmt.Errorf("missing actual complete generated local subset observer/task transaction")
        }
        subset,err:=f.generatedSubsetSourceEffects(o,source,groups,task,f.subsetUse.partition,f.subsetUse.foreign)
        if err!=nil{return err}
        if subset==nil||subset.owner!=o||subset.source!=source||subset.spec!=f.plan.localSubsetSpecs()[o.path]||
            !typedIRManualCanonicalDigest(subset.sourceSHA)||len(subset.omitted)==0{
            return fmt.Errorf("missing checked original generated subset source-effect partition")
        }
        // Preserve the genuine represented local task group action.
        // Source-only effects are extra original source receipts only:
        // no additional native phase, call, action, or native omission.
        census=append(census,"actual generated local subset complete source and no-live proof",subset.sourceSHA,f.subsetUseSHA)
        for _,e:=range subset.omitted{
            if e.Disposition!="unrepresented"||e.Phase!="source_only"||e.Reason==""{
                return fmt.Errorf("different actual generated subset original source-only effect")
            }
            id:=typedIRDependencyCapsuleSiteID(o.path,e)
            proof:=typedIRDependencyCapsuleDigest(f.effectProof(o,e),subset.sourceSHA,f.subsetUseSHA,
                "actual checked generated subset unrepresented original source effect")
            observer:=typedIRDependencyCapsuleDigest(f.observerSHA,proof,o.path,e.Reason)
            unit:=typedIRFixedInitUnit{id:id,phase:typedIRFixedInitSourceOnly,disposition:typedIRFixedInitExplicitlyUnrepresented,
                proofSHA:proof,observerSHA:observer,reason:e.Reason}
            c.units=append(c.units,unit);o.effectUnits=append(o.effectUnits,id)
            o.subsetSourceOnly=append(o.subsetSourceOnly,typedIRFixedInitSubsetUnit{unit:id,proofSHA:proof,observerSHA:observer})
            census=append(census,proof)
        }
    }
    c.censusSHA=typedIRDependencyCapsuleDigest(census...);o.censusSHA=c.censusSHA
    if len(groups)==0{c.noEffectsSHA=typedIRDependencyCapsuleDigest(o.sourceSHA,c.censusSHA,"actual empty local InitOrder and explicit init census")}
    c.taskCoverageSHA,err=f.taskDigest(o,task,o.effectUnits);if err!=nil{return err}
    f.localCoverage[o.id]=c
    return nil
}
func(f *typedIRDependencyCapsuleFinalEffects) checkedFixedLocalInit(p *IRProgram,b *typedIRInstanceBindings,o *typedIRFixedInitOwner,task *typedIRNativeELFTask,groups []typedIRFixedLocalInitGroup)(*typedIRFixedLocalInitCoverage,error){
    if f==nil||f.prepared==nil||p!=f.prepared.program||b!=f.prepared.bindings||o==nil||f.owners[o.path]!=o{return nil,fmt.Errorf("different actual local effect authority")}
    c:=f.localCoverage[o.id]
    if c==nil||c.owner!=o||!reflect.DeepEqual(c.task,task)||len(c.groups)!=len(groups)||c.source!=p.SourcePackage(o.local){return nil,fmt.Errorf("different actual local source/task coverage")}
    for j,g:=range groups{if !c.groups[j].group.same(g){return nil,fmt.Errorf("different actual ordered local initializer source group")}}
    return c,nil
}

func typedIRDependencyCapsulePhaseValue(phase string)(typedIRFixedInitPhase,error){
    switch phase{case "task":return typedIRFixedInitTask,nil;case "static":return typedIRFixedInitStatic,nil;case "static_read":return typedIRFixedInitStaticRead,nil;case "lazy":return typedIRFixedInitLazy,nil;case "source_only":return typedIRFixedInitSourceOnly,nil}
    return typedIRFixedInitUnknownPhase,fmt.Errorf("different actual selected effect phase")
}
func typedIRDependencyCapsuleSiteID(path string,e typedIRDependencyCapsuleEffectSpec)string{
    return path+":"+e.File+":"+strconv.Itoa(e.Offset)+":"+e.Kind+":"+e.Name
}
func(f *typedIRDependencyCapsuleFinalEffects) effectProof(o *typedIRFixedInitOwner,e typedIRDependencyCapsuleEffectSpec)string{
    return typedIRDependencyCapsuleDigest(f.sourceSHA,f.plan.digest,o.sourceSHA,o.path,e.File,strconv.Itoa(e.Offset),e.Kind,e.Name,e.Disposition,e.Phase,e.Reason)
}

// Selected support roles are bound to actual concrete providers here,
// not to arbitrary export spelling. Ordinary extra interface type
// references are exact type members only; no operation provider is
// inferred from their package/type signature.
func(f *typedIRDependencyCapsuleFinalEffects) memberPolicy(o *typedIRDependencyCapsuleOwner)(func(types.Object)error,error){
    r:=f.prepared;s:=r.planner.stock
    actual:=o.Package.Type;allowed:=map[types.Object]bool{}
    add:=func(obj types.Object)error{
        if typedIRImportOnlyAbsent(obj)||obj.Pkg()!=actual{return fmt.Errorf("different actual capsule supported member owner")}
        if obj.Parent()==actual.Scope()&&obj.Exported()&&o.member(obj)==nil{return fmt.Errorf("provider operation/type not explicitly supported: %s.%s",actual.Path(),obj.Name())}
        allowed[obj]=true;return nil
    }
    addNames:=func(names ...string)error{for _,name:=range names{if err:=add(actual.Scope().Lookup(name));err!=nil{return err}};return nil}
    switch o.spec.Provider{
    case "external_crc32":
        if o!=r.crc.owner{return nil,fmt.Errorf("different selected external CRC owner")}
        if err:=addNames("Table","IEEE","Castagnoli","MakeTable","Checksum","Update");err!=nil{return nil,err}
    case "stock_crc32":
        if o!=r.crc.stockOwner{return nil,fmt.Errorf("different actual stock CRC root owner")}
        if err:=addNames("Table","IEEE","Castagnoli","IEEETable","MakeTable");err!=nil{return nil,err}
    case "stock_text_error","stock_text_error_is":
        if actual!=r.textErrors.owner{return nil,fmt.Errorf("different actual New source owner")}
        if err:=add(r.textErrors.constructor);err!=nil{return nil,err}
        if o.spec.Provider=="stock_text_error_is"{
            if r.values==nil||r.values.errorOwner!=actual{return nil,fmt.Errorf("different actual selected Is source owner")}
            if err:=add(r.values.errorIs);err!=nil{return nil,err}
        }
    case "stock_filepath_base_checked","stock_filepath_base_dir_fromslash_checked",typedIRByteLexicalExtendedPathRuntimeRole,"stock_strings_byte_lexical","stock_strconv_parse_uint":
        if f.lexicalScope==nil{return nil,fmt.Errorf("missing actual selected lexical/numeric member scope")}
        supported,metadata,matched,err:=f.lexicalScope.memberObjects(o)
        if err!=nil{return nil,err}
        if !matched{return nil,fmt.Errorf("different actual selected lexical/numeric member scope")}
        for _,obj:=range supported{if err:=add(obj);err!=nil{return nil,err}}
        for _,obj:=range metadata{
            if typedIRImportOnlyAbsent(obj)||obj.Pkg()!=actual||allowed[obj]||o.member(obj)!=nil{
                return nil,fmt.Errorf("different actual lexical/numeric metadata-only object")
            }
            allowed[obj]=true
        }
    case "stock_bytes_equal":
        if r.values==nil||r.values.bytesOwner!=actual{return nil,fmt.Errorf("different actual selected Equal source owner")}
        if err:=add(r.values.bytesEqual);err!=nil{return nil,err}
    case "stock_fmt_errorf_single_wrap","stock_fmt_errorf_scalar_and_single_wrap":
        if r.values==nil||r.values.fmtOwner!=actual||
            r.values.allowPlainErrorf!=f.plan.selectedValuePlainErrorf()||
            (o.spec.Provider=="stock_fmt_errorf_scalar_and_single_wrap")!=r.values.allowPlainErrorf{
            return nil,fmt.Errorf("different actual selected Errorf source owner")
        }
        if err:=add(r.values.errorf);err!=nil{return nil,err}
        // The native formatting family registers the structural
        // signature of fmt.State. This is not a package API grant:
        // D independently proves these exact canonical objects are
        // metadata only, never an original source/retained value call.
        metadata:=map[types.Object]bool{}
        state,_:=actual.Scope().Lookup("State").(*types.TypeName)
        if state==nil||o.unsupported[state]==nil{return nil,fmt.Errorf("different explicit unsupported fmt.State metadata owner")}
        iface,_:=types.Unalias(state.Type()).Underlying().(*types.Interface)
        if iface==nil{return nil,fmt.Errorf("different actual formatter state structural declaration")}
        iface.Complete()
        if iface.NumMethods()!=4{return nil,fmt.Errorf("different actual formatter state method metadata")}
        metadata[state]=true
        for j:=0;j<iface.NumMethods();j++{
            m:=iface.Method(j).Origin()
            if m==nil||m.Pkg()!=actual{return nil,fmt.Errorf("different actual formatter state method owner")}
            switch m.Name(){case "Write","Width","Precision","Flag":default:return nil,fmt.Errorf("different actual formatter state method")}
            metadata[m]=true
        }
        for _,obj:=range r.values.formatMetadata{
            if !metadata[obj]||allowed[obj]{return nil,fmt.Errorf("different actual metadata-only selected format object")}
            delete(metadata,obj);allowed[obj]=true
        }
        if len(metadata)!=0{return nil,fmt.Errorf("missing complete actual format structural metadata")}
    case "stock_sha256_sum256":
        if r.values==nil||r.values.shaOwner!=actual{return nil,fmt.Errorf("different actual selected Sum256 source owner")}
        if err:=add(r.values.shaSum256);err!=nil{return nil,err}
    case "stock_little_endian","stock_little_endian_read_write":
        if actual!=r.endian.owner{return nil,fmt.Errorf("different actual little-endian source owner")}
        if err:=add(r.endian.variable);err!=nil{return nil,err}
        named,_:=types.Unalias(r.endian.variable.Type()).(*types.Named)
        if named==nil{return nil,fmt.Errorf("missing actual little-endian nominal receiver")}
        allowed[named.Obj()]=true
        // Original explicitly manually owned bodies can contain the
        // other verified readonly widths. This source member census
        // does not count those as generated sites: D's separate actual
        // instruction/use receipt admits only the emitted samples.
        source,err:=prepareTypedIRSelectedLittleEndianSource(s,r.stockGraph);if err!=nil{return nil,err}
        if source.source.owner!=actual||source.actual.variable!=r.endian.variable{return nil,fmt.Errorf("different actual source readonly endian member set")}
        for method:=range source.methods{if err:=add(method);err!=nil{return nil,err}}
        if o.spec.Provider=="stock_little_endian_read_write"{
            expanded,err:=prepareTypedIRSelectedLittleEndianReadWriteSource(s,r.stockGraph);if err!=nil{return nil,err}
            if expanded.source.owner!=actual||expanded.actual.variable!=r.endian.variable{return nil,fmt.Errorf("different actual read-write endian source owner")}
            // Put metadata is admitted only from D's separately
            // checked original exact method definitions and every
            // actual retained sampled write has its physical receipt.
            for method:=range expanded.puts{if err:=add(method);err!=nil{return nil,err}}
        }
        for _,site:=range r.endian.sites{if site.site==nil||site.site.ref.Origin==nil{return nil,fmt.Errorf("missing actual selected endian method")};if err:=add(site.site.ref.Origin);err!=nil{return nil,err}}
    case "runtime_target":
        if s.runtimeTarget==nil||s.runtimeTarget.stock!=actual{return nil,fmt.Errorf("different actual target-definition owner")}
        for _,site:=range s.runtimeTarget.owners{
            if site.goarch>0{if err:=addNames("GOARCH");err!=nil{return nil,err}}
            if site.goos>0{if err:=addNames("GOOS");err!=nil{return nil,err}}
        }
    case "type_only":
        for obj:=range o.supported{
            tn,ok:=obj.(*types.TypeName);if !ok{return nil,fmt.Errorf("non-type in explicit type-only ABI")}
            allowed[obj]=true
            if iface,ok:=types.Unalias(tn.Type()).Underlying().(*types.Interface);ok{
                iface.Complete()
                for j:=0;j<iface.NumMethods();j++{
                    m:=iface.Method(j);if m.Pkg()==actual{allowed[m.Origin()]=true}
                }
            }
        }
    case "unsafe_local_layout":
        if actual!=types.Unsafe{return nil,fmt.Errorf("different canonical unsafe source owner")}
        // Actual raw-region proof and safe compile-time layout lowering
        // remain separate. This scope never permits an IR unsafe value.
        regions:=r.program.manualUnsafeRegions
        if regions==nil||regions.program!=r.program||regions.bindings!=r.bindings||regions.planner!=r.planner{return nil,fmt.Errorf("missing actual explicit local unsafe-region proof")}
        if err:=regions.revalidate();err!=nil{return nil,err}
        for _,use:=range regions.uses{
            if strings.HasPrefix(use.Member,"qualifier:"){continue}
            obj:=actual.Scope().Lookup(use.Member)
            if obj==nil||obj.Pkg()!=actual{return nil,fmt.Errorf("different actual classified unsafe source occurrence")}
            if use.Role=="checked_layout_query"{
                if use.Member!="Sizeof"&&use.Member!="Alignof"&&use.Member!="Offsetof"{return nil,fmt.Errorf("different actual checked layout query")}
                if o.member(obj)==nil{return nil,fmt.Errorf("actual layout query not explicitly supported")}
            }
            // Exact original syntax disposition only; the independently
            // revalidated v3 proof excludes active raw unsafe values.
            allowed[obj]=true
        }
        for obj:=range o.supported{
            if obj.Name()!="Sizeof"&&obj.Name()!="Alignof"&&obj.Name()!="Offsetof"{return nil,fmt.Errorf("raw unsafe member cannot be a declared supported runtime API")}
        }
    case "manual_readonly_resource":
        resource:=r.resource
        if !f.plan.localV3()||resource==nil||resource.owner!=o||resource.source==nil||resource.source.named==nil||
            resource.source.named.Obj().Pkg()!=actual||resource.use==nil{return nil,fmt.Errorf("different actual selected opaque resource source owner")}
        if err:=resource.use.revalidate();err!=nil{return nil,err}
        if err:=add(resource.source.named.Obj());err!=nil{return nil,err}
        for fn,member:=range resource.source.members{
            if member==nil||member.Origin!=fn{return nil,fmt.Errorf("different actual selected resource member")}
            if err:=add(fn);err!=nil{return nil,err}
        }
        if len(resource.source.members)!=5||len(o.supported)!=2{return nil,fmt.Errorf("different exact selected resource operation census")}
    case "import_only","implementation_private","launch_baseline","stock_iter","omitted_local":
        if len(o.supported)!=0{return nil,fmt.Errorf("different explicit supported-empty source owner")}
        return nil,nil
    default:return nil,fmt.Errorf("unclassified actual dependency provider")
    }
    for obj:=range o.supported{if !allowed[obj]{return nil,fmt.Errorf("unsupported declared capsule member: %s.%s",actual.Path(),obj.Name())}}
    return func(obj types.Object)error{
        if typedIRImportOnlyAbsent(obj)||obj.Pkg()!=actual{return fmt.Errorf("different actual retained source member")}
        if fn,ok:=obj.(*types.Func);ok{obj=fn.Origin()}
        if allowed[obj]{return nil}
        // Parameter/result/receiver symbols in Go signatures are
        // metadata, never package storage/member declarations. Field
        // and callable selection still require exact declared ownership.
        if v,ok:=obj.(*types.Var);ok&&!v.IsField()&&v.Parent()!=actual.Scope(){return nil}
        return fmt.Errorf("retained source/IR crosses undeclared capsule member: %s.%s",actual.Path(),obj.Name())
    },nil
}

// First explicit fixed command capsule: every allocated but inactive
// stock descriptor is bound to this actual planner/source transaction
// and must be genuinely empty of operation/ownership sites. Presence
// in the provider role census is never an operation or startup grant.
func(f *typedIRDependencyCapsuleFinalEffects) verifyV2PreparedObserverScope()error{
    if f.plan.manifest.Schema!="go2rust-dependency-capsules/v2"&&!f.plan.localV3(){return nil}
    r:=f.prepared;p,q:=r.program,r.planner;s:=q.stock
    expanded:=f.plan.selectedValueScope()
    if expanded!=(r.values!=nil){return fmt.Errorf("different actual selected value observer scope")}
    if f.plan.selectedLexicalScope()!=(f.lexicalScope!=nil)||
        f.lexicalScope!=nil&&!f.lexicalScope.matches(f.plan,r){return fmt.Errorf("different actual selected lexical/numeric observer scope")}
    numErrorUnexpected:=f.lexicalScope==nil&&(q.nativeNumError!=nil||len(q.nativeNumErrorMethods)!=0)
    if !s.matches(p,q)||s.bindings!=r.bindings||s.runtimeTarget==nil||s.iterStartup==nil||!s.endianUsed||
        s.ioStartup!=nil||s.randUsed||p.externalManualProvider!=nil||
        q.inheritedFile!=nil||q.ordinaryLog!=nil||q.nativeStringReader!=nil||len(q.nativeStringReaderMethods)!=0||numErrorUnexpected||
        len(q.fmtNestedMethods)!=0||len(q.fmtNestedRoots)!=0||len(q.deferredFmt)!=0||
        (!expanded&&(len(q.fmtPieces)!=0||len(q.errorfWraps)!=0))||
        (expanded&&(len(q.fmtPieces)==0||len(q.errorfWraps)==0))||
        q.testingShort!=nil||len(q.deferredTesting)!=0{
        // The original complete aggregate gate remains authoritative.
        // An explicit v3 refusal names its actual failed predicates so
        // the next source/effect review can distinguish an inactive
        // descriptor from a real operation. No predicate grants scope.
        if f.plan.localV3(){
            if s==nil{return fmt.Errorf("actual prepared provider is outside the fixed capsule observer scope: stock_missing")}
            failed:=[]string{}
            add:=func(name string,bad bool){if bad{failed=append(failed,name)}}
            add("stock.matches",!s.matches(p,q))
            add("stock.bindings",s.bindings!=r.bindings)
            add("stock.runtimeTarget_missing",s.runtimeTarget==nil)
            add("stock.iterStartup_missing",s.iterStartup==nil)
            add("stock.endianUsed_missing",!s.endianUsed)
            add("stock.ioStartup_present",s.ioStartup!=nil)
            add("stock.randUsed",s.randUsed)
            add("program.externalManualProvider_present",p.externalManualProvider!=nil)
            add("interface.nativeStringReader_present",q.nativeStringReader!=nil)
            add("interface.nativeStringReaderMethods_present",len(q.nativeStringReaderMethods)!=0)
            add("interface.nativeNumError_present",f.lexicalScope==nil&&q.nativeNumError!=nil)
            add("interface.nativeNumErrorMethods_present",f.lexicalScope==nil&&len(q.nativeNumErrorMethods)!=0)
            add("interface.fmtNestedMethods_present",len(q.fmtNestedMethods)!=0)
            add("interface.fmtNestedRoots_present",len(q.fmtNestedRoots)!=0)
            add("interface.deferredFmt_present",len(q.deferredFmt)!=0)
            add("interface.fmtPieces_unexpected",!expanded&&len(q.fmtPieces)!=0)
            add("interface.errorfWraps_unexpected",!expanded&&len(q.errorfWraps)!=0)
            add("interface.fmtPieces_missing",expanded&&len(q.fmtPieces)==0)
            add("interface.errorfWraps_missing",expanded&&len(q.errorfWraps)==0)
            add("interface.testingShort_present",q.testingShort!=nil)
            add("interface.deferredTesting_present",len(q.deferredTesting)!=0)
            if len(failed)==0{return fmt.Errorf("actual prepared provider is outside the fixed capsule observer scope: predicate state changed during refusal")}
            return fmt.Errorf("actual prepared provider is outside the fixed capsule observer scope: %s",strings.Join(failed,","))
        }
        return fmt.Errorf("actual prepared provider is outside the fixed capsule observer scope")
    }
    noop:=s.noopStartup
    if noop==nil||noop.program!=p||noop.planner!=q||noop.profile!=s.profile||
        len(noop.specs)!=1||!noop.registered("cmp")||!reflect.DeepEqual(noop.specs["cmp"],typedIRStockCmpSourceSpec())||
        len(noop.nodes)!=0||len(noop.edges)!=0{return fmt.Errorf("actual no-work descriptor not empty in fixed capsule scope")}
    order:=s.order
    if order==nil||order.program!=p||order.owner!=q||order.bindings!=r.bindings||order.profile!=s.profile||
        order.stock!=nil||order.inventory!=nil||len(order.calls)!=0||len(order.usedBy)!=0{return fmt.Errorf("actual order descriptor not empty in fixed capsule scope")}
    push:=s.pushIter
    if push==nil||push.stock!=s||push.iter!=nil||len(push.source)!=0||len(push.sites)!=0{return fmt.Errorf("actual push iterator descriptor not empty in fixed capsule scope")}
    sorts:=s.sorts
    if sorts==nil||sorts.stock!=s||sorts.owner!=nil||sorts.inventory!=nil||len(sorts.calls)!=0||len(sorts.usedBy)!=0||
        !reflect.DeepEqual(sorts.sourceSpec,typedIRStockInventorySpec{}){return fmt.Errorf("actual sort descriptor not empty in fixed capsule scope")}
    atomics,bits:=s.atomics,s.bits
    if !f.plan.localV3(){
        if atomics==nil||atomics.program!=p||atomics.bindings!=r.bindings||atomics.profile!=s.profile||
            atomics.stock!=nil||atomics.source!=nil||atomics.int64Owner!=nil||atomics.boolOwner!=nil||
            len(atomics.owners)!=0||len(atomics.usedBy)!=0{return fmt.Errorf("actual atomic descriptor not empty in fixed capsule scope")}
        if bits==nil||bits.program!=p||bits.stock!=nil||bits.profile!=nil||len(bits.owners)!=0{return fmt.Errorf("actual bits descriptor not empty in fixed capsule scope")}
    }else{
        if atomics==nil||atomics.program!=p||atomics.bindings!=r.bindings||atomics.profile!=s.profile||
            atomics.source!=nil||len(atomics.owners)!=0||len(atomics.usedBy)!=0{return fmt.Errorf("actual atomic descriptor not empty in fixed capsule scope")}
        if bits==nil||bits.program!=p||len(bits.owners)!=0{return fmt.Errorf("actual bits descriptor not empty in fixed capsule scope")}
        // Actual generated packages can directly import stock source
        // used only by non-retained original declarations. Keep the
        // exact canonical metadata descriptor and physical inventory,
        // never an active operation or implicit observer permission.
        inactiveDirect:=func(path string,actual *types.Package)error{
            var want *types.Package
            for _,row:=range p.Packages[1:]{
                if row.Source==nil||row.Source.Type==nil{return fmt.Errorf("missing actual generated stock metadata source")}
                for _,dep:=range row.Source.Type.Imports(){
                    if dep==nil{return fmt.Errorf("missing actual checked direct import")}
                    if dep.Path()!=path{continue}
                    if want!=nil&&want!=dep{return fmt.Errorf("different canonical direct stock metadata owners")}
                    want=dep
                }
            }
            if actual!=want{return fmt.Errorf("different actual inert direct stock metadata owner: %s",path)}
            if actual!=nil{
                owner:=f.plan.owner(path)
                if owner==nil||owner.row==nil||!owner.row.Standard||owner.spec==nil||
                    owner.spec.Role!="stock_inventory"||owner.spec.Provider!="implementation_private"||
                    owner.Package==nil||owner.Package.Type!=actual||len(owner.supported)!=0{
                    return fmt.Errorf("different explicit supported-empty stock metadata owner: %s",path)
                }
                if err:=owner.revalidate();err!=nil{return err}
            }
            return nil
        }
        if err:=inactiveDirect("sync/atomic",atomics.stock);err!=nil{return err}
        if atomics.stock==nil{
            if atomics.int64Owner!=nil||atomics.boolOwner!=nil{return fmt.Errorf("unowned actual inert atomic nominal metadata")}
        }else{
            i,err:=typedIRAtomicInt64CheckedOwner(atomics.stock);if err!=nil{return err}
            b,err:=typedIRAtomicBoolCheckedOwner(atomics.stock,i);if err!=nil{return err}
            ai,ab:=atomics.int64Owner,atomics.boolOwner
            if i==nil||b==nil||ai==nil||ab==nil||ai.value!=i.value||ai.field!=i.field||ai.markers!=i.markers||
                ai.ptr==nil||i.ptr==nil||!types.Identical(ai.ptr,i.ptr)||
                ab.value!=b.value||ab.field!=b.field||ab.ptr==nil||b.ptr==nil||!types.Identical(ab.ptr,b.ptr){
                return fmt.Errorf("different actual inert atomic checked nominal metadata")
            }
        }
        if err:=inactiveDirect("math/bits",bits.stock);err!=nil{return err}
        if bits.stock==nil{
            if bits.profile!=nil{return fmt.Errorf("unowned actual inert bits source metadata")}
        }else{
            metadata,ok:=s.profile.packages["math/bits"]
            if !ok||bits.profile==nil{return fmt.Errorf("missing actual inert bits physical source profile")}
            source,err:=authenticateTypedIRBitsSource(s.profile.GoVersion,s.profile.GoRoot,metadata);if err!=nil{return err}
            if source==nil||*source!=*bits.profile{return fmt.Errorf("different actual inert bits source metadata")}
        }
    }
    byteOwner,err:=q.actualStockPackage("bytes");if err!=nil{return err}
    bytePlan:=s.bytesProvider
    if byteOwner==nil||bytePlan==nil||bytePlan.program!=p||bytePlan.stock!=byteOwner||bytePlan.profile==nil||
        (!expanded&&len(bytePlan.owners)!=0)||(expanded&&len(bytePlan.owners)==0){
        return fmt.Errorf("different actual prepared bytes descriptor")
    }
    actualBytes,err:=authenticateTypedIRBytesSource(s.profile);if err!=nil{return err}
    byteCapsule:=f.plan.owner(byteOwner.Path())
    if actualBytes==nil||*actualBytes!=*bytePlan.profile||byteCapsule==nil||byteCapsule.Package==nil||
        byteCapsule.Package.Type!=byteOwner||byteCapsule.spec==nil{return fmt.Errorf("different actual bytes source owner")}
    if !expanded{
        if byteCapsule.spec.Provider!="import_only"||len(byteCapsule.supported)!=0{return fmt.Errorf("different actual bytes source-only owner")}
    }else{
        if byteCapsule.spec.Provider!="stock_bytes_equal"||r.values.bytesOwner!=byteOwner||
            len(byteCapsule.supported)!=1||byteCapsule.member(r.values.bytesEqual)==nil{return fmt.Errorf("different actual selected bytes Equal source owner")}
    }
    varints:=s.varints
    binaryOwner,err:=q.actualStockPackage("encoding/binary");if err!=nil{return err}
    if binaryOwner==nil||binaryOwner!=r.endian.owner||varints==nil||varints.program!=p||varints.stock!=binaryOwner||
        varints.profile!=nil||len(varints.owners)!=0{return fmt.Errorf("actual varint descriptor not empty in fixed capsule scope")}
    slices:=s.slices
    if slices==nil||slices.program!=p||len(slices.calls)!=0||len(slices.usedBy)!=0||slices.used(){return fmt.Errorf("actual slices descriptor not empty in fixed capsule scope")}
    wraps:=s.errorWrapping
    if wraps==nil||wraps.stock!=s||
        (!expanded&&(len(wraps.sites)!=0||len(wraps.inventory)!=0))||
        (expanded&&(len(wraps.sites)==0||len(wraps.inventory)==0)){
        return fmt.Errorf("different actual error wrapping descriptor in fixed capsule scope")
    }
    allowed:=map[*types.Package]bool{r.textErrors.owner:true,binaryOwner:true,s.runtimeTarget.stock:true}
    expectedOwners:=3
    if expanded{
        // The selected value receipt rechecks exact complete physical
        // operation/formatter/wrapping/immutable-load inventories.
        // An allocated or nonempty legacy descriptor alone grants none.
        if err:=r.values.revalidate(s);err!=nil{return err}
        allowed[r.values.bytesOwner]=true;allowed[r.values.fmtOwner]=true;allowed[r.values.shaOwner]=true
        expectedOwners=6
    }
    if f.lexicalScope!=nil{
        for _,owner:=range f.lexicalScope.standardOwners(){
            if owner==nil||allowed[owner]{return fmt.Errorf("different actual selected lexical/numeric standard observer owner")}
            allowed[owner]=true
            expectedOwners++
        }
    }
    if allowed[nil]||len(allowed)!=expectedOwners{return fmt.Errorf("different actual fixed capsule standard observer owners")}
    for source,used:=range q.standardUses{
        if source==nil||p.packageIDs[source]==0{return fmt.Errorf("different actual standard observer source owner")}
        for dep,yes:=range used{if yes&&!allowed[dep]{return fmt.Errorf("actual standard observer outside fixed capsule operation scope")}}
    }
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) prepareObservers()error{
    r:=f.prepared;q:=r.planner;s:=q.stock
    if err:=f.verifyV2PreparedObserverScope();err!=nil{return err}
    known,err:=typedIRImportOnlyKnownProviders(r.program,q);if err!=nil{return err}
    f.additional=[]typedIRImportOnlyProviderOwner{{"capsule.crc",r.crc},{"capsule.text_errors",r.textErrors},{"capsule.endian",r.endian}}
    if f.plan.selectedValueScope(){f.additional=append(f.additional,typedIRImportOnlyProviderOwner{"capsule.values",r.values})}
    if f.plan.localV3(){f.additional=append(f.additional,typedIRImportOnlyProviderOwner{"capsule.resource",r.resource})}
    if f.plan.localV5(){
        local:=r.program.manualLocalResourcePlan
        if local==nil||local.input!=r.input||local.source==nil||local.use==nil||local.dual==nil||local.source.capsuleOwnedTypes==nil{
            return fmt.Errorf("missing actual selected local handwritten resource observer owner")
        }
        // This is an explicit actual local hand owner, not a claim about
        // unrepresented host effects or any transitive stock package.
        f.additional=append(f.additional,typedIRImportOnlyProviderOwner{"capsule.local_resource",local})
    }
    required:=map[string]map[*types.Package]bool{}
    add:=func(role string,dep *types.Package){if dep==nil{return};if required[role]==nil{required[role]=map[*types.Package]bool{}};required[role][dep]=true}
    for _,used:=range q.standardUses{for dep,yes:=range used{if yes{add("stock",dep);add("interface",dep)}}}
    add("capsule.crc",r.crc.owner.Package.Type);add("capsule.crc",r.crc.stockOwner.Package.Type)
    add("capsule.text_errors",r.textErrors.owner);add("capsule.endian",r.endian.owner)
    if f.plan.localV3(){
        if r.resource==nil||r.resource.owner==nil||r.resource.owner.Package==nil{return fmt.Errorf("missing actual selected resource observer")}
        add("capsule.resource",r.resource.owner.Package.Type)
        add("capsule.resource",r.textErrors.owner)
    }
    if f.plan.selectedValueScope(){
        v:=r.values
        for _,owner:=range []*types.Package{v.bytesOwner,v.fmtOwner,v.errorOwner,v.shaOwner}{ add("capsule.values",owner) }
        add("stock.bytesProvider",v.bytesOwner)
        add("stock.errorWrapping",v.fmtOwner);add("stock.errorWrapping",v.errorOwner)
        add("interface.fmt",v.fmtOwner);add("interface.fmt",v.errorOwner)
    }
    if f.lexicalScope!=nil{
        extra,err:=f.lexicalScope.observerOwners(add);if err!=nil{return err}
        f.additional=append(f.additional,extra...)
    }
    all:=append(append([]typedIRImportOnlyProviderOwner{},known...),f.additional...)
    sort.Slice(all,func(i,j int)bool{return all[i].role<all[j].role})
    if s.endianUsed{add("stock.endianUsed",r.endian.owner)}
    if s.runtimeTarget!=nil&&s.runtimeTarget.stock!=nil{add("stock.runtimeTarget",s.runtimeTarget.stock)}
    if s.iterStartup!=nil{add("stock.iterStartup",s.iterStartup.facts.stock)}
    // An explicitly empty version-two scope asks only for the actual
    // pre-emission provider census. It always stops. The resulting
    // diagnostic is source/operation metadata, never a grant or a
    // manifest synthesized by this compiler.
    if (f.plan.manifest.Schema=="go2rust-dependency-capsules/v2"||f.plan.localV3())&&len(f.plan.manifest.ProviderObservers)==0{
        type censusRole struct{
            Role string `json:"role"`
            ObservedPackages []string `json:"observed_packages"`
        }
        type census struct{
            Schema string `json:"schema"`
            ProgramScope string `json:"program_scope"`
            SourceSHA256 string `json:"source_sha256"`
            NativeBinarySHA256 string `json:"native_binary_sha256"`
            ManifestSHA256 string `json:"manifest_sha256"`
            Roles []censusRole `json:"roles"`
            V5SourceEvidence any `json:"v5_source_evidence,omitempty"`
        }
        actual:=census{Schema:"typed-ir-dependency-capsule-observer-census/v1",ProgramScope:"fixed_command_pre_emission_no_grant",
            SourceSHA256:f.sourceSHA,NativeBinarySHA256:r.input.native.spec.BinarySHA256,ManifestSHA256:f.plan.digest,Roles:[]censusRole{}}
        if f.plan.localV5(){
            evidence,err:=f.v5PreflightSourceEvidence();if err!=nil{return err};actual.V5SourceEvidence=evidence
        }
        seen:=map[string]bool{}
        for _,key:=range all{
            if key.role==""||seen[key.role]||!typedIRImportOnlyPointer(key.owner){return fmt.Errorf("different actual pre-emission provider role census")}
            seen[key.role]=true
            row:=censusRole{key.role,[]string{}}
            for dep:=range required[key.role]{
                if dep==nil{return fmt.Errorf("missing actual pre-emission provider observer owner")}
                owner:=f.plan.owner(dep.Path())
                if owner==nil||owner.Package==nil||owner.Package.Type!=dep{return fmt.Errorf("different actual pre-emission provider observer owner")}
                row.ObservedPackages=append(row.ObservedPackages,dep.Path())
            }
            sort.Strings(row.ObservedPackages)
            for j:=1;j<len(row.ObservedPackages);j++{if row.ObservedPackages[j-1]==row.ObservedPackages[j]{return fmt.Errorf("duplicate actual pre-emission provider observer owner")}}
            actual.Roles=append(actual.Roles,row)
        }
        for role:=range required{if !seen[role]{return fmt.Errorf("missing actual pre-emission required provider role")}}
        raw,err:=json.Marshal(actual);if err!=nil{return err}
        return fmt.Errorf("GO2RUST_DEPENDENCY_CAPSULE_OBSERVER_CENSUS:%s",raw)
    }
    byRole:=map[string]typedIRDependencyCapsuleProviderSpec{}
    for _,spec:=range f.plan.manifest.ProviderObservers{byRole[spec.Role]=spec}
    if len(all)!=len(byRole){return fmt.Errorf("different complete actual provider observer declaration census")}
    f.observers=[]typedIRImportOnlyProviderObserver{}
    parts:=[]string{f.plan.digest,f.sourceSHA,"actual selected provider observer contract"}
    for _,key:=range all{
        spec,ok:=byRole[key.role];if !ok{return fmt.Errorf("missing explicit actual provider observer scope: %s",key.role)}
        actual:=[]*types.Package{}
        names:=append([]string(nil),spec.ObservedPackages...);sort.Strings(names)
        for _,path:=range names{
            owner:=f.plan.owner(path)
            if owner==nil||owner.Package==nil||owner.Package.Type==nil||!required[key.role][owner.Package.Type]{
                return fmt.Errorf("unbound declared provider observer: %s/%s",key.role,path)
            }
            actual=append(actual,owner.Package.Type)
        }
        if len(actual)!=len(required[key.role]){return fmt.Errorf("incomplete actual provider observer scope: %s",key.role)}
        raw,err:=typedIRDependencyCapsuleJSONDigest(spec);if err!=nil{return err}
        proof:=typedIRDependencyCapsuleDigest(f.plan.digest,f.sourceSHA,key.role,raw)
        f.observers=append(f.observers,typedIRImportOnlyProviderObserver{key,proof,actual});parts=append(parts,proof)
    }
    f.observerSHA=typedIRDependencyCapsuleDigest(parts...)
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) scanOuter()error{
    r:=f.prepared
    f.scanCounts=map[string]typedIRImportOnlyCounts{}
    f.zero=map[string]*typedIRImportOnlyZeroCrossingReceipt{}
    // Fresh within this exact final bind only; subsequent binder
    // revalidations must repeat the common source prelude.
    var prelude *typedIRImportOnlyScanPrelude
    profile:=r.program.capsuleProgress.outerScanProfile()
    defer profile.finish()
    for _,o:=range f.graph.owners{
        if o.local!=0{continue}
        ownerStarted:=profile.mark()
        started:=profile.mark()
        owner:=f.plan.owner(o.path)
        policy,err:=f.memberPolicy(owner)
        profile.record("member_policy",started)
        if err!=nil{return err}
        if owner.spec.Provider=="type_only"{
            // Matching a type does not admit an external function or
            // a retained ordinary method call on that package.
            for _,refs:=range r.bindings.Graph.refs{for _,ref:=range refs{
                if ref.Origin!=nil&&ref.Origin.Pkg()==o.checker{return fmt.Errorf("type-only dependency has an actual retained callable reference")}
            }}
            for _,dynamic:=range r.planner.dynamic{
                if dynamic==nil{return fmt.Errorf("missing actual dynamic family in capsule scope")}
                for _,method:=range dynamic.Methods{
                    if method.Method!=nil&&method.Method.Pkg()==o.checker{return fmt.Errorf("type-only dependency owns an actual retained dynamic method")}
                }
            }
        }
        if prelude==nil{
            started=profile.mark()
            prelude,err=prepareTypedIRImportOnlyScanPrelude(r.program,r.bindings,r.planner,f.subsetUse,f.subsetUseSHA)
            profile.record("common_prelude",started)
            if err!=nil{return fmt.Errorf("capsule source observer %s: %w",o.path,err)}
        }
        c,err:=prelude.forDependency(o.checker,policy)
        if err!=nil{return fmt.Errorf("capsule source observer %s: %w",o.path,err)}
        started=profile.mark()
        err=c.sourceAndGraphPrepared()
        profile.record("source_and_graph",started)
        if err!=nil{return fmt.Errorf("capsule source observer %s: %w",o.path,err)}
        started=profile.mark()
        err=c.ir()
        profile.record("ir",started)
        if err!=nil{return fmt.Errorf("capsule IR observer %s: %w",o.path,err)}
        started=profile.mark()
        err=c.dynamic()
        profile.record("dynamic",started)
        if err!=nil{return fmt.Errorf("capsule dynamic observer %s: %w",o.path,err)}
        if f.plan.localV3(){
            if !typedIRManualCanonicalDigest(c.inactiveTypeMetadataSHA){return fmt.Errorf("missing actual inactive checked type metadata proof")}
            if f.inactiveTypeMetadataSHA!=""&&f.inactiveTypeMetadataSHA!=c.inactiveTypeMetadataSHA{return fmt.Errorf("different actual inactive type metadata scope")}
            f.inactiveTypeMetadataSHA=c.inactiveTypeMetadataSHA
        }
        f.scanCounts[o.path]=c.counts
        if policy==nil{
            for _,row:=range f.observers{for _,dep:=range row.observed{
                // Real iter private startup is a represented action,
                // not an operation/type crossing from generated Go.
                if dep==o.checker&&!(owner.spec.Provider=="stock_iter"&&row.key.role=="stock.iterStartup"){
                    return fmt.Errorf("actual provider observes supported-empty dependency: %s",o.path)
                }
            }}
        }
        if owner.spec.Provider=="import_only"{
            node:=r.stockGraph.nodes[o.path]
            if node==nil||node.owner!=o.checker{return fmt.Errorf("missing actual direct import-only source node")}
            started=profile.mark()
            receipt,err:=prepareTypedIRImportOnlyZeroCrossing(r.stockGraph,node,r.bindings,r.planner,f)
            profile.record("standalone_zero_crossing",started)
            if err!=nil{return err}
            f.zero[o.path]=receipt
        }
        profile.ownerDone(o.path,ownerStarted)
    }
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) checkedImportOnlyScope(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,g *typedIRStockDependencyGraph,n *typedIRStockStartupSourceNode)(*typedIRImportOnlyScopeEvidence,error){
    if f==nil||f.prepared==nil||n==nil||n.owner==nil||p!=f.prepared.program||b!=f.prepared.bindings||q!=f.prepared.planner||g!=f.prepared.stockGraph||
        g.nodes[n.owner.Path()]!=n||!typedIRManualCanonicalDigest(f.observerSHA){return nil,fmt.Errorf("different actual import-only capsule effect authority")}
    o:=f.plan.owner(n.owner.Path());graphOwner:=f.owners[n.owner.Path()]
    if o==nil||graphOwner==nil||o.Package.Type!=n.owner||o.spec.Provider!="import_only"||len(o.supported)!=0||
        !typedIRImportOnlySameSites(o.local,n.local)||!typedIRImportOnlySameSites(o.blockers,n.blockers){return nil,fmt.Errorf("different actual supported-empty import-only selected owner")}
    if err:=o.revalidate();err!=nil{return nil,err}
    // Every original local source effect and directive has an explicit
    // outside-observation disposition. This is not an empty startup.
    for _,e:=range o.effects{if e.Disposition!="unrepresented"{return nil,fmt.Errorf("import-only owner contains an unbound represented effect")}}
    sha,err:=typedIRDependencyCapsuleJSONDigest(o.effects);if err!=nil{return nil,err}
    return &typedIRImportOnlyScopeEvidence{authority:f,program:p,bindings:b,planner:q,sourceGraph:g,sourceNode:n,sourceInventory:n.inventory,dependency:n.owner,effectOwner:f,
        manifestSHA256:f.plan.digest,effectSHA256:typedIRDependencyCapsuleDigest(graphOwner.sourceSHA,sha,f.sourceSHA),observerSHA256:f.observerSHA,
        supportedOperations:[]types.Object{},supportedTypes:[]types.Object{},supportedRoots:[]types.Object{},
        unrepresentedLocal:append([]typedIRStockStartupLocalSite{},o.local...),unrepresentedBlockers:append([]typedIRStockStartupLocalSite{},o.blockers...),
        additionalOwners:append([]typedIRImportOnlyProviderOwner{},f.additional...),providers:append([]typedIRImportOnlyProviderObserver{},f.observers...)},nil
}

// Bind one explicit reviewed native linked group, separate from all
// original source-only rows. No automatic omission arises merely
// because no represented action is available.
func(f *typedIRDependencyCapsuleFinalEffects) bindNativeTaskGroupOmission(o *typedIRFixedInitOwner,owner *typedIRDependencyCapsuleOwner,task *typedIRNativeELFTask,result *typedIRFixedInitOwnerEffects)error{
    if f.plan.manifest.Schema!="go2rust-dependency-capsules/v2"&&!f.plan.localV3(){return nil}
    hasTask:=false
    for _,u:=range result.units{if u.phase==typedIRFixedInitTask{hasTask=true}}
    group:=f.plan.nativeTaskGroupOmissions[o.path]
    if group==nil{
        if task!=nil&&!hasTask{return fmt.Errorf("missing explicit actual native task-group omission declaration: %s",o.path)}
        return nil
    }
    if o.local!=0||owner==nil||owner.spec==nil||owner.spec.Path!=o.path||group.Package!=o.path||
        task==nil||hasTask||group.TaskSymbol!=task.Symbol||f.usedNativeTaskGroupOmissions[o.path]{
        return fmt.Errorf("different actual explicitly omitted native task-group owner: %s",o.path)
    }
    measured,err:=typedIRDependencyCapsuleJSONDigest(task);if err!=nil{return err}
    if measured!=group.NativeTaskSHA256{return fmt.Errorf("different actual native task-group omission record: %s",o.path)}
    native:=f.prepared.input.native
    nativeGroup,err:=typedIRFixedInitNativeTaskGroupSHA(o,task,native.receiptSHA,native.spec.BinarySHA256)
    if err!=nil{return err}
    sourceCensus,err:=typedIRDependencyCapsuleJSONDigest(owner.effects);if err!=nil{return err}
    groupSpec,err:=typedIRDependencyCapsuleJSONDigest(group);if err!=nil{return err}
    proof:=typedIRDependencyCapsuleDigest(f.sourceSHA,f.plan.digest,o.sourceSHA,sourceCensus,groupSpec,nativeGroup,f.observerSHA,
        "actual native linked task-group explicitly omitted under complete fixed observer scope")
    result.units=append(result.units,typedIRFixedInitUnit{id:"native-linked-task-group:"+nativeGroup,phase:typedIRFixedInitTask,
        disposition:typedIRFixedInitExplicitlyUnrepresented,proofSHA:proof,
        observerSHA:typedIRDependencyCapsuleDigest(f.observerSHA,proof,o.path,group.Reason),reason:group.Reason,nativeTaskGroupSHA:nativeGroup})
    f.usedNativeTaskGroupOmissions[o.path]=true
    return nil
}

func(f *typedIRDependencyCapsuleFinalEffects) effectUnits(o *typedIRFixedInitOwner,owner *typedIRDependencyCapsuleOwner,task *typedIRNativeELFTask)(typedIRFixedInitOwnerEffects,error){
    r:=f.prepared
    result:=typedIRFixedInitOwnerEffects{owner:o.id,sourceSHA:o.sourceSHA,task:task,units:[]typedIRFixedInitUnit{}}
    sourceUnits:=map[typedIRDependencyCapsuleEffectSpec]typedIRFixedInitUnit{}
    orderedActions:=[]typedIRFixedInitRef{}
    // The concrete stock action and external alias receipts preserve
    // the actual original checked InitOrder ordinals. Both actual
    // original lazy state transitions stay operation effects.
    add:=func(e typedIRDependencyCapsuleEffectSpec,u typedIRFixedInitUnit,binding typedIRDependencyCapsuleActionBinding)error{
        if sourceUnits[e].id!=""||u.id==""||!typedIRManualCanonicalDigest(u.proofSHA){return fmt.Errorf("duplicate or missing actual represented capsule source effect")}
        found:=false;for _,x:=range owner.effects{if x==e{found=true;break}}
        if !found{return fmt.Errorf("represented action lacks original source effect row")}
        sourceUnits[e]=u
        if u.action!=""{
            ref:=typedIRFixedInitRef{o.id,u.id};if _,seen:=f.actions[ref];seen{return fmt.Errorf("duplicate actual represented capsule action")}
            f.actions[ref]=binding;orderedActions=append(orderedActions,ref)
        }
        return nil
    }
    var prior []typedIRFixedInitRef
    if owner==r.crc.stockOwner{
        ordinal:=-1
        for j:=range r.crc.stockActions{
            a:=&r.crc.stockActions[j]
            if a.owner!=owner||a.initIndex<=ordinal||a.effect.Disposition!="represented"||a.effect.Phase!="task"{return result,fmt.Errorf("different actual stock CRC root action order")}
            ordinal=a.initIndex
            u:=typedIRFixedInitUnit{id:a.id,phase:typedIRFixedInitTask,disposition:typedIRFixedInitRepresented,proofSHA:a.proofSHA,action:"stock-crc32-init-"+strconv.Itoa(a.initIndex),after:append([]typedIRFixedInitRef(nil),prior...)}
            if err:=add(a.effect,u,typedIRDependencyCapsuleActionBinding{crcStock:&a.action});err!=nil{return result,err}
            prior=append(prior,typedIRFixedInitRef{o.id,a.id})
        }
        for _,a:=range r.crc.lazySites{
            if a.owner!=owner||a.effect.Disposition!="lazy"||a.effect.Phase!="lazy"{return result,fmt.Errorf("different actual stock CRC lazy source effect")}
            u:=typedIRFixedInitUnit{id:a.id,phase:typedIRFixedInitLazy,disposition:typedIRFixedInitRepresented,proofSHA:a.proofSHA}
            if err:=add(a.effect,u,typedIRDependencyCapsuleActionBinding{});err!=nil{return result,err}
        }
        if len(r.crc.stockActions)!=3||len(r.crc.lazySites)!=2{return result,fmt.Errorf("different complete actual CRC source root/lazy census")}
    }
    if owner==r.crc.owner{
        ord:=-1
        stockOwner:=f.owners[r.crc.stockOwner.spec.Path]
        if stockOwner==nil{return result,fmt.Errorf("missing actual stock CRC dependency effect owner")}
        for _,a:=range r.crc.stockActions{prior=append(prior,typedIRFixedInitRef{stockOwner.id,a.id})}
        for j:=range r.crc.aliases.actions{
            a:=&r.crc.aliases.actions[j]
            if a.initIndex<=ord||a.effect.Disposition!="represented"||a.effect.Phase!="task"{return result,fmt.Errorf("different actual external CRC alias initializer order")}
            ord=a.initIndex
            u:=typedIRFixedInitUnit{id:a.id,phase:typedIRFixedInitTask,disposition:typedIRFixedInitRepresented,proofSHA:a.proofSHA,action:"external-crc32-init-"+strconv.Itoa(a.initIndex),after:append([]typedIRFixedInitRef(nil),prior...)}
            if err:=add(a.effect,u,typedIRDependencyCapsuleActionBinding{crcExternal:a});err!=nil{return result,err}
            prior=append(prior,typedIRFixedInitRef{o.id,a.id})
        }
        if len(r.crc.aliases.actions)!=2{return result,fmt.Errorf("different actual external CRC alias root census")}
    }
    if owner.spec.Provider=="manual_readonly_resource"{
        if !f.plan.localV3()||!o.sourceOnly||r.resource==nil||r.resource.owner!=owner||task!=nil||
            len(f.resourceRoots)!=2{return result,fmt.Errorf("different actual resource static source effect owner")}
        var earlier []typedIRFixedInitRef
        ordinal:=-1
        for _,root:=range f.resourceRoots{
            if root==nil||root.sourceOwner!=owner||root.variable==nil||root.variable.Pkg()!=o.checker||
                root.ordinal<=ordinal||root.effect.Disposition!="represented"||root.effect.Phase!="static"||
                !typedIRManualCanonicalDigest(root.pureSHA){return result,fmt.Errorf("different actual original resource root order")}
            ordinal=root.ordinal
            u:=typedIRFixedInitUnit{id:root.id,phase:typedIRFixedInitStatic,disposition:typedIRFixedInitRepresented,
                proofSHA:root.proofSHA,pureSHA:root.pureSHA,action:"resource-error-root-"+root.role,
                after:append([]typedIRFixedInitRef(nil),earlier...)}
            if err:=add(root.effect,u,typedIRDependencyCapsuleActionBinding{resourceRoot:root});err!=nil{return result,err}
            earlier=append(earlier,typedIRFixedInitRef{o.id,root.id})
        }
    }
    s:=r.planner.stock
    if owner.spec.Provider=="stock_iter"&&s.iterStartup!=nil&&owner.Package.Type==s.iterStartup.facts.stock{
        count:=0
        for _,e:=range owner.effects{
            if e.Kind!="variable"||e.Name!=s.iterStartup.facts.privateName{continue}
            if e.Disposition!="represented"||e.Phase!="task"{return result,fmt.Errorf("different actual iter private source effect")}
            count++
            id:=typedIRDependencyCapsuleSiteID(o.path,e)
            u:=typedIRFixedInitUnit{id:id,phase:typedIRFixedInitTask,disposition:typedIRFixedInitRepresented,
                proofSHA:f.effectProof(o,e),action:"stock-iter-init"}
            if err:=add(e,u,typedIRDependencyCapsuleActionBinding{iter:s.iterStartup});err!=nil{return result,err}
        }
        if count!=1{return result,fmt.Errorf("missing unique actual private iter initializer source effect")}
    }
    if owner.spec.Provider=="stock_little_endian"||owner.spec.Provider=="stock_little_endian_read_write"{
        checked,err:=prepareTypedIRSelectedLittleEndianSource(s,r.stockGraph);if err!=nil{return result,err}
        site,ok:=checked.source.variableSite(checked.sourceVariable)
        if !ok||checked.source.owner!=owner.Package.Type||checked.actual.variable!=r.endian.variable{return result,fmt.Errorf("different actual original endian source root cell")}
        count:=0
        for _,e:=range owner.effects{
            if e.Kind!="variable"||e.Name!=r.endian.variable.Name(){continue}
            if e.File!=site.file||e.Offset!=site.offset||e.Kind!=site.kind||e.Name!=site.name||
                e.Disposition!="represented_static_read"||e.Phase!="static_read"{return result,fmt.Errorf("different actual stateless endian root effect")}
            count++
            id:=typedIRDependencyCapsuleSiteID(o.path,e)
            proof:=f.effectProof(o,e)
            u:=typedIRFixedInitUnit{id:id,phase:typedIRFixedInitStaticRead,disposition:typedIRFixedInitRepresented,proofSHA:proof,pureSHA:typedIRDependencyCapsuleDigest(proof,"actual selected zero stateless root and typed value read")}
            if err:=add(e,u,typedIRDependencyCapsuleActionBinding{});err!=nil{return result,err}
        }
        if count!=1{return result,fmt.Errorf("missing actual little-endian static source root")}
    }
    ordered:=map[string]typedIRFixedInitUnit{}
    // Non-action effects remain explicit original source census. Real
    // represented executable roots are subsequently emitted in their
    // actual checked InitOrder, not lexical source declaration order.
    for _,e:=range owner.effects{
        if u,ok:=sourceUnits[e];ok{
            if u.action!=""{ordered[u.id]=u;continue}
            result.units=append(result.units,u);continue
        }
        if e.Disposition!="unrepresented"&&e.Disposition!="launch_baseline"{return result,fmt.Errorf("unbound represented actual selected source effect: %s/%s",o.path,e.Name)}
        if e.Disposition=="launch_baseline"&&owner.spec.Role!="stock_launch"&&owner.spec.Provider!="runtime_target"{return result,fmt.Errorf("unowned explicit original launch implementation effect")}
        phase,err:=typedIRDependencyCapsulePhaseValue(e.Phase);if err!=nil{return result,err}
        if phase==typedIRFixedInitStaticRead{return result,fmt.Errorf("omitted original source effect cannot be a represented static read")}
        proof:=f.effectProof(o,e)
        u:=typedIRFixedInitUnit{id:typedIRDependencyCapsuleSiteID(o.path,e),phase:phase,disposition:typedIRFixedInitExplicitlyUnrepresented,
            proofSHA:proof,observerSHA:typedIRDependencyCapsuleDigest(f.observerSHA,proof,o.path,e.Reason),reason:e.Reason}
        result.units=append(result.units,u)
    }
    for _,ref:=range orderedActions{
        u:=ordered[ref.unit];if u.id==""{return result,fmt.Errorf("unmatched actual source-root effect order")};result.units=append(result.units,u)
    }
    if owner.spec.Provider=="runtime_target"{
        for _,name:=range []string{"GOARCH","GOOS"}{
            obj:=owner.Package.Type.Scope().Lookup(name);if owner.member(obj)==nil{continue}
            c,err:=s.runtimeTarget.checkedConstant(obj);if err!=nil{return result,err}
            proof:=typedIRDependencyCapsuleDigest(f.sourceSHA,o.sourceSHA,name,c.Val().ExactString())
            result.units=append(result.units,typedIRFixedInitUnit{id:"target-constant-"+name,phase:typedIRFixedInitStaticRead,disposition:typedIRFixedInitRepresented,proofSHA:proof,pureSHA:proof})
        }
    }
    if err:=f.bindNativeTaskGroupOmission(o,owner,task,&result);err!=nil{return result,err}
    data:=[]string{o.sourceSHA,"complete source effect units"}
    for _,u:=range result.units{
        o.effectUnits=append(o.effectUnits,u.id)
        data=append(data,u.id,u.proofSHA,strconv.Itoa(int(u.phase)),strconv.Itoa(int(u.disposition)),u.action,u.observerSHA,u.pureSHA)
        if u.nativeTaskGroupSHA!=""{data=append(data,u.nativeTaskGroupSHA)}
    }
    o.censusSHA=typedIRDependencyCapsuleDigest(data...);result.censusSHA=o.censusSHA
    if len(result.units)==0{result.noEffectsSHA=typedIRDependencyCapsuleDigest(o.sourceSHA,o.censusSHA,"actual empty selected declaration and linkage census")}
    var err error
    result.taskCoverageSHA,err=f.taskDigest(o,task,o.effectUnits);if err!=nil{return result,err}
    return result,nil
}

func(f *typedIRDependencyCapsuleFinalEffects) bindEffects()error{
    r:=f.prepared
    f.actions=map[typedIRFixedInitRef]typedIRDependencyCapsuleActionBinding{}
    f.effects=[]typedIRFixedInitOwnerEffects{}
    f.staticOrder=[]typedIRFixedInitRef{}
    f.localCoverage=map[typedIRFixedInitOwnerID]*typedIRFixedLocalInitCoverage{}
    f.licenses=map[string][]byte{}
    f.usedNativeTaskGroupOmissions=map[string]bool{}
    if f.plan.localV3(){
        roots,err:=prepareTypedIRManualResourceErrorRoots(r);if err!=nil{return err}
        f.resourceRoots=roots
    }
    for j:=range f.graph.owners{
        o:=&f.graph.owners[j]
        var task *typedIRNativeELFTask
        if actual,ok:=f.taskByOwner[o.id];ok{x:=actual;task=&x}
        if o.local!=0{
            if err:=f.prepareLocal(o,task);err!=nil{return err}
            eff,bound,err:=prepareTypedIRFixedLocalInitEffects(r.program,r.bindings,o,task,f);if err!=nil{return err}
            f.effects=append(f.effects,*eff)
            if f.plan.localV3(){for _,u:=range eff.units{if u.phase==typedIRFixedInitStatic{f.staticOrder=append(f.staticOrder,typedIRFixedInitRef{o.id,u.id})}}}
            for ref,ids:=range bound{
                if _,seen:=f.actions[ref];seen{return fmt.Errorf("duplicate actual local initializer action")}
                f.actions[ref]=typedIRDependencyCapsuleActionBinding{local:append([]IRSymbolID(nil),ids...)}
            }
            continue
        }
        owner:=f.plan.owner(o.path);if owner==nil{return fmt.Errorf("missing current capsule effect owner")}
        eff,err:=f.effectUnits(o,owner,task);if err!=nil{return err}
        f.effects=append(f.effects,eff)
        if f.plan.localV3(){for _,u:=range eff.units{if u.phase==typedIRFixedInitStatic{f.staticOrder=append(f.staticOrder,typedIRFixedInitRef{o.id,u.id})}}}
        if owner==r.crc.owner{
            if owner.spec.Module==nil||len(owner.licenses)==0{return fmt.Errorf("missing actual external CRC source-derived implementation notice")}
            for _,license:=range owner.licenses{
                path:="licenses/"+owner.spec.Module.Path+"@"+owner.spec.Module.Version+"/"+license.name
                if !typedIRDependencyCapsuleRelative(path)||filepath.ToSlash(path)!=path||typedIRManualDigest(license.raw)!=license.sha256{return fmt.Errorf("different actual selected CRC license bytes")}
                if prior,exists:=f.licenses[path];exists&&!reflect.DeepEqual(prior,license.raw){return fmt.Errorf("conflicting actual module notice")}
                f.licenses[path]=append([]byte(nil),license.raw...)
            }
        }
    }
    if len(f.usedNativeTaskGroupOmissions)!=len(f.plan.nativeTaskGroupOmissions){return fmt.Errorf("unconsumed explicit native task-group omission declaration")}
    // Hash actual complete ordered source/effect census (including
    // explicit omissions) before structurally projecting native order.
    data:=[]string{f.plan.digest,f.sourceSHA,r.input.selection.receiptSHA,f.observerSHA,r.input.native.receiptSHA}
    for _,o:=range f.graph.owners{data=append(data,o.path,o.sourceSHA,o.censusSHA)}
    f.graph.receiptSHA=typedIRDependencyCapsuleDigest(data...)
    return nil
}

// The early immutable error-load proof is provisional: scalar input
// alone never establishes that an arbitrary native initializer cannot
// read or change local package state. Bind every actual pending startup
// edge to the selected constructor, verified CRC root or explicitly
// reviewed manual initializer and the same actual C startup projection.
// The explicitly reviewed hand-provider observer scope remains part
// of the trust boundary, not a general Rust-effect analysis.
func(f *typedIRDependencyCapsuleFinalEffects) bindImmutableRootStartup(projection *typedIRFixedInitProjection)error{
    r:=f.prepared
    if !f.plan.selectedValueScope(){if r.values!=nil{return fmt.Errorf("unexpected immutable error root authority")};return nil}
    p,s:=r.program,r.planner.stock
    if r.values==nil||r.values.constructors!=r.textErrors||len(r.values.roots)==0||
        projection==nil||projection.graphSHA!=f.graph.receiptSHA||projection.binarySHA!=r.input.native.spec.BinarySHA256||
        !typedIRManualCanonicalDigest(f.observerSHA)||p.manualPlan==nil||p.manualUnsafeRegions==nil{
        return fmt.Errorf("missing actual final immutable error root startup transaction")
    }
    if err:=p.manualPlan.recheckSources();err!=nil{return err}
    if err:=p.manualUnsafeRegions.revalidate();err!=nil{return err}
    // Every explicitly reviewed hand owner must be in the complete
    // already bound observer declaration, with just its local typed
    // source/ABI disposition. No native dependency observation is
    // admitted by a manual body/initializer in this narrow scope.
    handObserver:=func(role string,owner any)bool{
        count:=0
        for _,row:=range f.observers{
            if row.key.role==role&&row.key.owner==owner&&len(row.observed)==0&&typedIRManualCanonicalDigest(row.proofSHA256){count++}
        }
        return count==1
    }
    if !handObserver("manual.plan",p.manualPlan){return fmt.Errorf("missing explicit reviewed local hand plan observer")}
    for _,body:=range p.manualBodies{
        if body==nil||body.decl==nil||!handObserver(fmt.Sprintf("manual.body.%d",body.decl.id),body){
            return fmt.Errorf("missing explicit reviewed hand body observer for immutable root scope")
        }
    }
    for id,init:=range p.manualInitializers{
        if init==nil||init.decl==nil||init.decl.id!=id||!handObserver(fmt.Sprintf("manual.init.%d",id),init){
            return fmt.Errorf("missing explicit reviewed hand initializer observer for immutable root scope")
        }
    }
    // A local source owner's projected executable initialization must
    // actually contain the same one root-producing synthetic function.
    // Calls to it are not fabricated stock or independent native tasks.
    localActions:=map[IRSymbolID]int{}
    for _,ref:=range projection.actions{
        binding,ok:=f.actions[ref];if !ok{return fmt.Errorf("missing actual immutable-root startup action binding")}
        for _,symbol:=range binding.local{localActions[symbol]++}
    }
    seen:=map[*types.Var]bool{}
    data:=[]string{f.sourceSHA,f.plan.digest,f.observerSHA,projection.graphSHA,projection.nativeReceiptSHA,
        projection.binarySHA,typedIRManualDigest(p.manualPlan.manifest),"actual immutable original local error root startup"}
    for _,root:=range r.values.roots{
        if root==nil||root.program!=p||root.bindings!=r.bindings||root.planner!=r.planner||
            root.source==nil||root.variable==nil||seen[root.variable]||root.site==nil||root.site.caller==nil||
            root.init.symbol!=root.symbol||!root.site.caller.InitOwner||localActions[root.site.caller.Symbol]!=1{
            return fmt.Errorf("different actual immutable global Store startup group")
        }
        seen[root.variable]=true
        if err:=root.revalidateSelected(s,r.textErrors);err!=nil{return err}
        data=append(data,root.source.Type.Path(),root.variable.Name(),strconv.Itoa(int(root.symbol)),
            strconv.Itoa(root.init.ordinal),strconv.Itoa(int(root.site.caller.Symbol)))
        // Every actual pending external startup site must correspond
        // to exactly one retained selected scalar root operation.
        // Other external calls, even with only scalar arguments, refuse.
        constructors:=map[int]bool{}
        crcRoots:=map[int]bool{}
        for _,site:=range root.externalStartup{
            if site==nil{return fmt.Errorf("missing actual pending immutable-root external startup site")}
            count:=0
            for j,call:=range r.textErrors.sites{
                if call.initializer!=nil&&site.same(call.site){
                    if constructors[j]{return fmt.Errorf("duplicate immutable-root text initializer site")}
                    constructors[j]=true;count++
                }
            }
            for j,call:=range r.crc.calls.sites{
                if call.site!=nil&&site.same(call.site){
                    if crcRoots[j]||call.root==nil||call.readonly!=nil||call.site.origin!=r.crc.calls.makeTable||
                        !call.site.same(call.root.site){
                        return fmt.Errorf("unproved immutable-root CRC startup site")
                    }
                    crcRoots[j]=true;count++
                }
            }
            if count!=1{return fmt.Errorf("unbound actual immutable-root external startup observer")}
            data=append(data,site.origin.Pkg().Path(),site.origin.Name(),strconv.Itoa(int(site.caller.Symbol)),
                strconv.Itoa(int(site.block)),strconv.Itoa(site.index))
        }
        expectedConstructors:=len(r.textErrors.sites)
        if f.plan.localV3(){expectedConstructors=0;for _,site:=range r.textErrors.sites{if site.initializer!=nil{expectedConstructors++}}}
        if len(constructors)!=expectedConstructors||len(crcRoots)!=len(r.crc.calls.localRoots){
            return fmt.Errorf("incomplete actual selected constructor/CRC startup census")
        }
        manualSeen:=map[int]bool{}
        for _,site:=range root.manualStartup{
            if site.function==nil||site.instruction.Op!=IRManualInit||site.block!=site.function.Entry||
                localActions[site.function.Symbol]!=1{return fmt.Errorf("different actual pending manual root startup site")}
            owner:=p.manualInitializerOwners[site.function.Symbol]
            if owner==nil||owner.function!=site.function||owner.bindings!=r.bindings{
                return fmt.Errorf("missing actual mixed original local initializer owner")
            }
            matched:=0
            for _,row:=range owner.rows{
                if site.index<row.begin||site.index>=row.end{continue}
                init:=p.manualInitializers[row.manualID]
                if row.manualID<=0||manualSeen[row.manualID]||init==nil||init.decl==nil||
                    init.decl.id!=row.manualID||init.decl.init!=row.init||init.function!=site.function||
                    init.bindings!=r.bindings||!handObserver(fmt.Sprintf("manual.init.%d",row.manualID),init){
                    return fmt.Errorf("unbound actual manual immutable-root startup observer")
                }
                manualSeen[row.manualID]=true;matched++
                data=append(data,"manual",strconv.Itoa(row.manualID),strconv.Itoa(row.ordinal),
                    strconv.Itoa(int(site.function.Symbol)),strconv.Itoa(site.index))
            }
            if matched!=1{return fmt.Errorf("missing unique original manual initializer row")}
        }
        if len(manualSeen)!=len(p.manualInitializers){return fmt.Errorf("incomplete actual manual immutable-root startup census")}
    }
    f.immutableRootStartupSHA=typedIRDependencyCapsuleDigest(data...)
    return nil
}

func(plan *typedIRDependencyCapsulePlan) bindFinal(r *preparedTypedIRDependencyCapsules)(*typedIRDependencyCapsuleFinalEffects,error){
    f:=&typedIRDependencyCapsuleFinalEffects{plan:plan,prepared:r}
    var progress *typedIRCapsulePhaseProgress
    if r!=nil&&r.program!=nil{progress=r.program.capsuleProgress}
    progress.phase("capsule.final.ready")
    if err:=f.ready(r);err!=nil{return nil,err}
    progress.phase("capsule.final.operations")
    if err:=f.operationProofs();err!=nil{return nil,err}
    var scopeErr error
    f.lexicalScope,scopeErr=prepareTypedIRSelectedLexicalFinalScope(plan,r)
    if scopeErr!=nil{return nil,scopeErr}
    progress.phase("capsule.final.selected_source_snapshot")
    snapshot,sha,err:=plan.checkedNativeSourceSnapshot(r.input.native.sourceSnapshot);if err!=nil{return nil,err}
    if sha!=r.input.sourceSHA{return nil,fmt.Errorf("different native/translation actual source snapshot")}
    if err=r.input.native.revalidate(r.input.selection,sha);err!=nil{return nil,err}
    f.sourceSHA=sha
    // The immediately preceding physical source comparison returned this
    // exact checked snapshot. Native revalidation does not change it; every
    // later transaction independently repeats the physical comparison.
    progress.phase("capsule.final.source_graph")
    if err=f.buildSourceGraph(snapshot);err!=nil{return nil,err}
    progress.phase("capsule.final.observers")
    if err=f.prepareObservers();err!=nil{return nil,err}
    progress.phase("capsule.final.scan_outer")
    if err=f.scanOuter();err!=nil{return nil,err}
    progress.phase("capsule.final.effects")
    if err=f.bindEffects();err!=nil{return nil,err}
    progress.phase("capsule.final.projection")
    projection,err:=typedIRPlanFixedLinkedInit(r.program,f.graph,r.input.native.linked,r.input.native.receiptSHA,r.input.native.spec.BinarySHA256,f.effects,f.staticOrder)
    if err!=nil{return nil,err}
    if len(projection.actions)!=len(f.actions){return nil,fmt.Errorf("different actual projected represented source actions")}
    for _,ref:=range projection.actions{if _,ok:=f.actions[ref];!ok{return nil,fmt.Errorf("unbound actual projected startup action")}}
    progress.phase("capsule.final.immutable_roots")
    if err:=f.bindImmutableRootStartup(projection);err!=nil{return nil,err}
    progress.phase("capsule.final.scope")
    f.scopeSHA=typedIRDependencyCapsuleDigest(f.graph.receiptSHA,f.observerSHA,f.sourceSHA,strconv.Itoa(len(f.actions)),strconv.Itoa(len(f.zero)))
    if f.immutableRootStartupSHA!=""{f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,f.immutableRootStartupSHA)}
    if plan.localV3(){
        if !typedIRManualCanonicalDigest(f.inactiveTypeMetadataSHA){return nil,fmt.Errorf("missing actual explicit inactive TypeSpec source disposition")}
        f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,f.inactiveTypeMetadataSHA)
        if err:=typedIRRevalidateManualResourceErrorRoots(r,f.resourceRoots);err!=nil{return nil,err}
        for _,root:=range f.resourceRoots{f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,root.id,root.proofSHA,root.pureSHA)}
    }
    if plan.localV4(){
        if f.subsetUse==nil||f.graph.subsetUse!=f.subsetUse||!typedIRManualCanonicalDigest(f.subsetUseSHA){
            return nil,fmt.Errorf("missing final checked generated local subset observer/source scope")
        }
        f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,f.subsetUseSHA)
    }
    if plan.localV5(){
        guard:=r.planner.guardedResourceWrap
        if guard==nil||guard.program!=r.program||guard.planner!=r.planner||guard.bindings!=r.bindings||
            guard.resource!=r.resource||guard.mode!=plan.manifest.GuardedResourceErrorWrap{
            return nil,fmt.Errorf("missing actual final selected guarded resource wrap scope")
        }
        receipt,err:=guard.receipt(r,f.resourceRoots);if err!=nil{return nil,err}
        digest,err:=typedIRDependencyCapsuleJSONDigest(receipt);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(digest){return nil,fmt.Errorf("missing actual final selected guarded resource wrap digest")}
        f.guardedResourceWrapSHA,f.guardedResourceWrap=digest,receipt
        f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,digest)
        if r.program.manualLocalResourcePlan==nil||r.program.manualLocalResourcePlan.use==nil||
            r.program.manualLocalResourcePlan.dual==nil||r.program.boundedSpreadAppend==nil{
            return nil,fmt.Errorf("missing actual final selected local dual/bounded append scope")
        }
        local:=r.program.manualLocalResourcePlan
        if local.dual.local!=local.use||local.dual.outer!=r.resource.use||local.dual.planner!=r.planner{
            return nil,fmt.Errorf("different actual final selected dual resource scope")
        }
        localUse,err:=local.use.receipt();if err!=nil{return nil,err}
        dualUse,err:=local.dual.receipt();if err!=nil{return nil,err}
        if local.source==nil||local.source.capsuleOwnedTypes==nil{return nil,fmt.Errorf("missing actual final local owned types source proof")}
        ownedTypes,err:=local.source.capsuleOwnedTypes.receipt();if err!=nil{return nil,err}
        ownedSHA,err:=typedIRDependencyCapsuleJSONDigest(ownedTypes);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(ownedSHA){return nil,fmt.Errorf("missing actual final local owned types digest")}
        f.localOwnedTypesSHA,f.localOwnedTypes=ownedSHA,ownedTypes
        localSHA,err:=typedIRDependencyCapsuleJSONDigest(localUse);if err!=nil{return nil,err}
        dualSHA,err:=typedIRDependencyCapsuleJSONDigest(dualUse);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(localSHA)||!typedIRManualCanonicalDigest(dualSHA){return nil,fmt.Errorf("missing actual selected local/dual use digest")}
        spread,err:=r.program.boundedSpreadAppend.receipt();if err!=nil{return nil,err}
        spreadSHA,err:=typedIRDependencyCapsuleJSONDigest(spread);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(spreadSHA){return nil,fmt.Errorf("missing actual selected bounded spread append digest")}
        f.boundedSpreadAppendSHA,f.boundedSpreadAppend=spreadSHA,spread
        if r.resource.use.views==nil{return nil,fmt.Errorf("missing actual selected outer readonly view proof")}
        copyOut:=r.resource.use.views.copyOut
        if copyOut==nil||copyOut.proof!=r.program.boundedSpreadAppend||
            copyOut.receipt.Mode!=typedIRManualResourceBoundedSpreadCopyOutMode||len(copyOut.receipt.Sites)==0{
            return nil,fmt.Errorf("missing actual selected outer readonly bounded spread copy-out receipt")
        }
        copySHA,err:=typedIRDependencyCapsuleJSONDigest(copyOut.receipt);if err!=nil{return nil,err}
        if !typedIRManualCanonicalDigest(copySHA){return nil,fmt.Errorf("missing actual selected readonly copy-out digest")}
        f.copyOutSHA,f.copyOut=copySHA,copyOut.receipt
        f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,localSHA,dualSHA,spreadSHA,copySHA,ownedSHA)
        if plan.selectedLexicalScope(){
            if r.lexical==nil||r.parseUint==nil{return nil,fmt.Errorf("missing actual selected lexical/numeric source proof")}
            lexical,err:=r.lexical.sourceReceipt();if err!=nil{return nil,err}
            numeric,err:=r.parseUint.receipt();if err!=nil{return nil,err}
            lexicalSHA,err:=typedIRDependencyCapsuleJSONDigest(lexical);if err!=nil{return nil,err}
            numericSHA,err:=typedIRDependencyCapsuleJSONDigest(numeric);if err!=nil{return nil,err}
            if !typedIRManualCanonicalDigest(lexicalSHA)||!typedIRManualCanonicalDigest(numericSHA){return nil,fmt.Errorf("missing actual selected lexical/numeric source digest")}
            f.lexicalSourceSHA,f.lexicalSource=lexicalSHA,lexical
            f.parseUintSourceSHA,f.parseUintSource=numericSHA,numeric
            f.scopeSHA=typedIRDependencyCapsuleDigest(f.scopeSHA,lexicalSHA,numericSHA)
        }
    }else if r.planner.guardedResourceWrap!=nil||r.program.manualLocalResourcePlan!=nil||r.program.boundedSpreadAppend!=nil{
        return nil,fmt.Errorf("unowned actual guarded resource/selected v5 scope")
    }
    return f,nil
}

// Import admission is after the common actual projection, never just
// source selection or an operation receipt. Only a real canonical
// generated-local direct import edge can be authorized.
func(f *typedIRDependencyCapsuleFinalEffects) ownsImport(source,dep *types.Package)bool{
    if f==nil||f.prepared==nil||f.prepared.final!=f||f.prepared.projection==nil||f.prepared.projection.graphSHA!=f.graph.receiptSHA||source==nil||dep==nil{return false}
    src,dst:=f.owners[source.Path()],f.owners[dep.Path()]
    if src==nil||dst==nil||src.local==0||dst.local!=0||src.checker!=source||dst.checker!=dep{return false}
    for _,id:=range src.imports{if id==dst.id{return true}}
    return false
}

func(f *typedIRDependencyCapsuleFinalEffects) revalidate(r *preparedTypedIRDependencyCapsules)error{
    if f==nil||r==nil||r.final!=f||r.projection==nil||r.projection.graphSHA!=f.graph.receiptSHA{return fmt.Errorf("missing actual final dependency/effect projection")}
    now,err:=f.plan.bindFinal(r);if err!=nil{return err}
    progress:=r.program.capsuleProgress
    progress.phase("capsule.final.revalidate_compare")
    if now.scopeSHA!=f.scopeSHA||now.sourceSHA!=f.sourceSHA||now.observerSHA!=f.observerSHA||
        now.immutableRootStartupSHA!=f.immutableRootStartupSHA||now.inactiveTypeMetadataSHA!=f.inactiveTypeMetadataSHA||
        now.subsetUse!=f.subsetUse||now.subsetUseSHA!=f.subsetUseSHA||
        now.guardedResourceWrapSHA!=f.guardedResourceWrapSHA||!reflect.DeepEqual(now.guardedResourceWrap,f.guardedResourceWrap)||
        now.boundedSpreadAppendSHA!=f.boundedSpreadAppendSHA||!reflect.DeepEqual(now.boundedSpreadAppend,f.boundedSpreadAppend)||
        now.copyOutSHA!=f.copyOutSHA||!reflect.DeepEqual(now.copyOut,f.copyOut)||
        now.localOwnedTypesSHA!=f.localOwnedTypesSHA||!reflect.DeepEqual(now.localOwnedTypes,f.localOwnedTypes)||
        now.lexicalSourceSHA!=f.lexicalSourceSHA||!reflect.DeepEqual(now.lexicalSource,f.lexicalSource)||
        now.parseUintSourceSHA!=f.parseUintSourceSHA||!reflect.DeepEqual(now.parseUintSource,f.parseUintSource)||
        !reflect.DeepEqual(now.graph,f.graph)||!reflect.DeepEqual(now.effects,f.effects)||!reflect.DeepEqual(now.staticOrder,f.staticOrder)||
        !reflect.DeepEqual(now.actions,f.actions)||!reflect.DeepEqual(now.licenses,f.licenses)||!reflect.DeepEqual(now.scanCounts,f.scanCounts)||
        !reflect.DeepEqual(now.observers,f.observers)||!reflect.DeepEqual(now.additional,f.additional)||
        !reflect.DeepEqual(now.lexicalScope,f.lexicalScope)||
        !reflect.DeepEqual(now.resourceRoots,f.resourceRoots)||
        !reflect.DeepEqual(now.usedNativeTaskGroupOmissions,f.usedNativeTaskGroupOmissions)||len(now.zero)!=len(f.zero){
        return fmt.Errorf("different final actual dependency effect/observer transaction")
    }
    progress.phase("capsule.final.revalidate_zero_crossing")
    for path,receipt:=range f.zero{
        if now.zero[path]==nil{return fmt.Errorf("missing actual final zero-crossing dependency receipt")}
        if err:=receipt.revalidate();err!=nil{return err}
    }
    progress.phase("capsule.final.revalidate_projection")
    projected,err:=typedIRPlanFixedLinkedInit(r.program,f.graph,r.input.native.linked,r.input.native.receiptSHA,r.input.native.spec.BinarySHA256,f.effects,f.staticOrder)
    if err!=nil{return err}
    if !reflect.DeepEqual(projected,r.projection){return fmt.Errorf("different final actual linked startup projection")}
    return nil
}
