package compiler

// Held import-only dependency observation proof. This is deliberately
// not an import/operation/startup provider, a scheduler, or proof that the
// original package had no initialization. The first permitted scope has
// an explicitly empty observable API and explicit disposition of every
// selected local source effect/directive of the dependency. An actual
// future manual-capsule owner must independently authenticate the complete
// selected dependency/effect closure and all retained provider observers.
// There is no default authority implementation or caller in this leaf.

import (
    "encoding/hex"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

// The owner is the actual prepared manual dependency/effect transaction,
// not a caller-supplied permission bit. Its implementation belongs to the
// future combined source/effect and provider observer plan. It must recheck
// its selected complete dependency/effect closure and every actual provider
// scope (including manually owned Rust and provider-to-provider observers)
// on every call. These explicit trusted scope contracts are not a Rust
// sandbox or proof of arbitrary upstream implementation equivalence.
type typedIRImportOnlyScopeAuthority interface {
    checkedImportOnlyScope(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,
        *typedIRStockDependencyGraph,*typedIRStockStartupSourceNode) (*typedIRImportOnlyScopeEvidence,error)
}

type typedIRImportOnlyProviderOwner struct {
    role string
    owner any // actual nonnil pointer, not a name/hash surrogate
}

type typedIRImportOnlyProviderObserver struct {
    key typedIRImportOnlyProviderOwner
    proofSHA256 string // actual source/effect/observer contract rechecked by authority
    observed []*types.Package // explicit complete actual observer package objects, including empty
}

type typedIRImportOnlyScopeEvidence struct {
    authority typedIRImportOnlyScopeAuthority
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    sourceGraph *typedIRStockDependencyGraph
    sourceNode *typedIRStockStartupSourceNode
    sourceInventory *typedIRStockInventoryReceipt
    dependency *types.Package
    effectOwner any // actual independently checked combined effect owner
    manifestSHA256,effectSHA256,observerSHA256 string
    // The versioned explicit manifest must have all three empty lists,
    // not omit them or derive permission from a missing callable.
    supportedOperations,supportedTypes,supportedRoots []types.Object
    // Exact selected source-level declaration/directive census, not an
    // assertion of absent local work or a fabricated InitOrder report.
    unrepresentedLocal,unrepresentedBlockers []typedIRStockStartupLocalSite
    // Additional actual dependency capsule owners, authenticated by the
    // authority in its complete combined provider/effect transaction.
    // Existing compiler owners are independently enumerated below.
    additionalOwners []typedIRImportOnlyProviderOwner
    providers []typedIRImportOnlyProviderObserver
}

type typedIRImportOnlyCounts struct {
    packages,files,sourceRegions,instances,closures,refs,types,symbols,functions,instructions,dynamicMethods,providerOwners int
    inactiveTypeMetadata int
}

type typedIRImportOnlyZeroCrossingReceipt struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    graph *typedIRStockDependencyGraph
    node *typedIRStockStartupSourceNode
    authority typedIRImportOnlyScopeAuthority
    scope *typedIRImportOnlyScopeEvidence
    imports []typedIRStockStartupRoot // actual physical direct local ImportSpecs
    counts typedIRImportOnlyCounts
}

func typedIRImportOnlyPointer(v any) bool {
    if v==nil{return false}
    x:=reflect.ValueOf(v)
    return x.Kind()==reflect.Ptr&&!x.IsNil()
}
// go/types metadata uses pointer implementations of Object and Type.
// Synthetic initializer owners and indirect/closure refs legitimately
// carry absent optional typed pointers; an interface holding such a
// nil pointer must not be dereferenced. Required identities are still
// checked at their actual graph/provider source boundary, below.
func typedIRImportOnlyAbsent(v any) bool {
    if v==nil{return true}
    x:=reflect.ValueOf(v)
    return x.Kind()==reflect.Ptr&&x.IsNil()
}
func typedIRImportOnlySHA(s string) bool {
    if len(s)!=64||strings.ToLower(s)!=s{return false}
    _,err:=hex.DecodeString(s);return err==nil
}
func typedIRImportOnlySameSites(a,b []typedIRStockStartupLocalSite) bool {
    if len(a)!=len(b){return false}
    for j,x:=range a{if x!=b[j]{return false}}
    return true
}

// An actual native/hand implementation owner is separate from a source
// symbol call census. Enumerate current prepared compiler owners, and
// fail closed if the stock/interface provider layout is expanded without
// extending this census. Each must have a separate actual scope receipt,
// even if its observer list is empty. Future combined capsule owners are
// added through the independently authenticated complete owner contract.
func typedIRImportOnlyKnownProviders(p *IRProgram,q *typedIRInterfacePlanner) ([]typedIRImportOnlyProviderOwner,error) {
    if p==nil||q==nil||q.program!=p||q.stock==nil{return nil,fmt.Errorf("missing actual complete prepared provider owner")}
    s:=q.stock
    // The ordinary sort.Ints projection has no observer role in the
    // fixed capsule. Only the exact inactive prepared descriptor is
    // permitted, never a source/operation/startup receipt.
    if r:=s.sortInts;r!=nil&&(r.stock!=s||r.origin!=nil||len(r.owners)!=0||len(r.sites)!=0||len(r.operands)!=0||len(r.references)!=0||r.searchOrigin!=nil||len(r.searchSites)!=0||r.interfaceOrigin!=nil||len(r.interfaceSites)!=0||r.sliceOrigin!=nil||len(r.sliceSites)!=0||len(r.receipts)!=0){
        return nil,fmt.Errorf("actual stock sort.Ints provider is outside dependency capsule scope")
    }
    // The ordinary UTF-8 provider is not an admitted provider in this
    // fixed command profile. An inactive descriptor has no observer role;
    // actual activation must refuse rather than expanding the census.
    if s.utf8!=nil{return nil,fmt.Errorf("actual unicode/utf8 provider is outside dependency capsule scope")}
    // Ordinary Unicode scalar predicates have no role in this fixed capsule.
    // Preparation must leave the provider absent, not merely unobserved.
    if s.unicodePure!=nil{return nil,fmt.Errorf("actual stock Unicode provider is outside dependency capsule scope")}
    // The canonical strings.Index provider belongs only to ordinary
    // direct commands. An inactive descriptor has no capsule role.
    if s.stringIndex!=nil{return nil,fmt.Errorf("actual strings.Index provider is outside dependency capsule scope")}
    if s.pathJoin!=nil{return nil,fmt.Errorf("actual lexical path.Join provider is outside dependency capsule scope")}
    if s.stringBuilder!=nil{return nil,fmt.Errorf("actual local strings.Builder provider is outside dependency capsule scope")}
    if s.scanner!=nil{return nil,fmt.Errorf("actual finite local Scanner provider is outside dependency capsule scope")}
    // Global WaitGroup is ordinary worker ownership only. The new
    // registry field must be absent for every dependency capsule.
    if s.atomics!=nil&&s.atomics.int32Plan!=nil{return nil,fmt.Errorf("actual direct int32 atomic provider is outside dependency capsule scope")}
    if s.atomics!=nil&&s.atomics.namedInt32Owner!=nil{return nil,fmt.Errorf("actual ordinary named Int32 atomic provider is outside dependency capsule scope")}
    if s.waitGroup!=nil{return nil,fmt.Errorf("actual sync.WaitGroup provider is outside dependency capsule scope")}
    if s.syncStartup!=nil{return nil,fmt.Errorf("actual represented sync startup action is outside dependency capsule scope")}
    // Direct process termination belongs only to the ordinary command
    // provider; this fixed capsule cannot observe or authorize it.
    if s.processExit!=nil{return nil,fmt.Errorf("actual os.Exit provider is outside dependency capsule scope")}
    // The ordinary flag command action is not a fixed-capsule owner.
    // Recognize the field only when absent, including during preparation:
    // a provisional descriptor has no authority to add a capsule role.
    if s.flagBool!=nil{return nil,fmt.Errorf("actual flag.Bool/Parse provider is outside dependency capsule scope")}
    // The ordinary pure Math projection contributes no observer role
    // in a fixed dependency capsule. Only an actually inert descriptor
    // belonging to this exact program may be present.
    if m:=s.mathPure;m!=nil&&(m.program!=p||m.stock!=nil||m.receipt!=nil||len(m.owners)!=0){
        return nil,fmt.Errorf("actual stock math provider is outside dependency capsule scope")
    }
    // The fixed dependency capsule is an ordinary command scope. The
    // two newly retained testing-only proof fields must be actually
    // inert, not silently classified as additional provider authority.
    if q.testingShort!=nil||len(q.deferredTesting)!=0{return nil,fmt.Errorf("actual testing provider is outside dependency capsule scope")}
    // Ordinary inherited stream ownership is a completed planner role
    // outside this fixed capsule. A provisional or active stream descriptor
    // must not be admitted as an inactive observer.
    if q.processStreams!=nil||q.inheritedFile!=nil{return nil,fmt.Errorf("actual ordinary inherited stream provider is outside dependency capsule scope")}
    if q.ordinaryLog!=nil{return nil,fmt.Errorf("actual ordinary canonical logger provider is outside dependency capsule scope")}
    // Ordinary immutable-error wrapping is a separate ordinary source
    // receipt, not an additional fixed-capsule observer. Even provisional
    // allocated-empty or copied nested receipts must remain absent.
    if q.ordinaryErrorWraps!=nil{return nil,fmt.Errorf("actual ordinary immutable error wrap proof is outside dependency capsule scope")}
    if w:=s.errorWrapping;w!=nil{
        if w.ordinaryConstructors!=nil{return nil,fmt.Errorf("actual ordinary immutable error wrap proof is outside dependency capsule scope")}
        for _,site:=range w.sites{
            if site.ordinaryWrap!=nil{return nil,fmt.Errorf("actual ordinary immutable error wrap proof is outside dependency capsule scope")}
        }
    }
    // Ordinary pointer formatting is explicitly outside the capsule.
    // Recognize its three planner fields only when all remain inert.
    if q.fmtPlainPointerScanned||q.fmtPlainPointerOrdinary||len(q.fmtPlainPointerRoots)!=0{
        return nil,fmt.Errorf("actual ordinary pointer formatting proof is outside dependency capsule scope")
    }
    var out []typedIRImportOnlyProviderOwner
    add:=func(role string,owner any){
        if typedIRImportOnlyPointer(owner){out=append(out,typedIRImportOnlyProviderOwner{role,owner})}
    }
    add("stock",s)
    add("stock.ioStartup",s.ioStartup)
    add("stock.runtimeTarget",s.runtimeTarget)
    add("stock.errorWrapping",s.errorWrapping)
    add("stock.noopStartup",s.noopStartup)
    add("stock.iterStartup",s.iterStartup)
    add("stock.pushIter",s.pushIter)
    add("stock.sorts",s.sorts)
    add("stock.order",s.order)
    add("stock.bits",s.bits)
    if s.bytesProvider!=nil&&s.bytesProvider.trimSpace!=nil{return nil,fmt.Errorf("actual stock bytes.TrimSpace provider is outside dependency capsule scope")}
    add("stock.bytesProvider",s.bytesProvider)
    add("stock.varints",s.varints)
    add("stock.slices",s.slices)
    add("stock.atomics",s.atomics)
    if s.endianUsed{add("stock.endianUsed",s)}
    if s.randUsed{add("stock.randUsed",s)}
    // These are actual identity/analysis fields, not further providers.
    knownStock:=map[string]bool{"program":true,"owner":true,"bindings":true,"profile":true,
        "ioStartup":true,"runtimeTarget":true,"errorWrapping":true,"noopStartup":true,"iterStartup":true,
        "pushIter":true,"sorts":true,"sortInts":true,"order":true,"bits":true,"mathPure":true,"unicodePure":true,"bytesProvider":true,"stringIndex":true,"pathJoin":true,"stringBuilder":true,"scanner":true,"varints":true,
        "slices":true,"endianUsed":true,"randUsed":true,"atomics":true,"utf8":true,"processExit":true,"flagBool":true,"waitGroup":true,"syncStartup":true}
    stockType:=reflect.TypeOf(*s)
    if stockType.NumField()!=len(knownStock){return nil,fmt.Errorf("unclassified prepared stock provider component")}
    for j:=0;j<stockType.NumField();j++{if !knownStock[stockType.Field(j).Name]{return nil,fmt.Errorf("unclassified prepared stock provider field")}}
    // The actual completed interface planner owns structural dispatch
    // and these particular private native values/formatting scopes.
    add("interface",q)
    add("interface.nativeStringReader",q.nativeStringReader)
    add("interface.nativeNumError",q.nativeNumError)
    if len(q.fmtPieces)!=0||len(q.errorfWraps)!=0||len(q.fmtNestedMethods)!=0||
        len(q.fmtNestedRoots)!=0||len(q.deferredFmt)!=0{add("interface.fmt",q)}
    // The guarded-wrap component is a source/SSA proof on the same
    // fmt and outer resource owners, never a second native provider.
    v5:=p.dependencyCapsuleInput!=nil&&p.dependencyCapsuleInput.plan!=nil&&p.dependencyCapsuleInput.plan.localV5()
    guard:=q.guardedResourceWrap
    if v5!=(guard!=nil)||guard!=nil&&(guard.program!=p||guard.bindings!=q.familyBindings||guard.planner!=q||
        p.manualResourcePlan==nil||guard.resource!=p.manualResourcePlan){
        return nil,fmt.Errorf("different actual guarded-wrap source proof owner")
    }
    // Ordinary native-return facts are analysis only and never an
    // admitted observer/provider in this fixed dependency capsule.
    // No provisional or active receipt may cross this boundary.
    if q.nativeReturned!=nil||q.nativeReturnBuilding{
        return nil,fmt.Errorf("actual native returned family proof is outside dependency capsule scope")
    }
    // The ordinary implicit fmt marker plan is deliberately unavailable
    // to an import-only dependency capsule. Even an empty allocated
    // provisional registry is not an inert capsule proof.
    if q.fmtRecoveryCandidates!=nil||q.fmtRecoverySealed{
        return nil,fmt.Errorf("actual implicit fmt recovery is outside dependency capsule scope")
    }
    knownInterface:=map[string]bool{"program":true,"inventoryPending":true,"dynamic":true,"methods":true,
        "standardUses":true,"boxed":true,"demanded":true,"methodSymbols":true,"nativeStringReader":true,
        "nativeStringReaderError":true,"nativeStringReaderMethods":true,"nativeNumError":true,
        "nativeNumErrorMethods":true,"stock":true,"processStreams":true,"inheritedFile":true,"ordinaryLog":true,"nativeReturned":true,"nativeReturnBuilding":true,"directFamilies":true,"familyBindings":true,"fmtPieces":true,
        "errorfWraps":true,"ordinaryErrorWraps":true,"fmtRecoveryCandidates":true,"fmtRecoverySealed":true,"fmtNestedMethods":true,"fmtNestedRoots":true,"fmtPlainPointerScanned":true,"fmtPlainPointerOrdinary":true,"fmtPlainPointerRoots":true,"deferredFmt":true,
        "testingShort":true,"deferredTesting":true,"guardedResourceWrap":true}
    interfaceType:=reflect.TypeOf(*q)
    if interfaceType.NumField()!=len(knownInterface){return nil,fmt.Errorf("unclassified completed interface provider component")}
    for j:=0;j<interfaceType.NumField();j++{if !knownInterface[interfaceType.Field(j).Name]{return nil,fmt.Errorf("unclassified completed interface provider field")}}
    // Existing local/external hand owners require explicit observer
    // scope too; Rust types/source digests alone cannot prove no hidden
    // hand implementation observer. Never infer their absence of effects.
    add("manual.plan",p.manualPlan)
    // Observer declarations are authored before translation: use the
    // explicit physical manifest entry ID, not an allocation-order
    // dependent IR symbol. Still bind the same actual graph/body/entry
    // and require exactly one pointer owner for each role.
    for symbol,body:=range p.manualBodies{
        if body==nil||body.decl==nil||body.decl.id<=0||body.decl.program!=p||
            p.manualPlan==nil||p.manualPlan.byOrigin[body.decl.origin]!=body.decl||
            body.bindings==nil||body.bindings.Program!=p||body.function==nil||
            body.function.Symbol!=symbol||p.Function(symbol)!=body.function||
            body.function.ManualAdapter!=body.decl.id{
            return nil,fmt.Errorf("different actual manually owned local body entry")
        }
        add(fmt.Sprintf("manual.body.%d",body.decl.id),body)
    }
    for id,init:=range p.manualInitializers{
        if init==nil||init.decl==nil||init.decl.id!=id||id<=0||init.decl.program!=p||
            p.manualPlan==nil||p.manualPlan.byInitializer[init.decl.init]!=init.decl||
            init.bindings==nil||init.bindings.Program!=p||init.function==nil||
            p.Function(init.function.Symbol)!=init.function{
            return nil,fmt.Errorf("different actual manually owned local initializer entry")
        }
        add(fmt.Sprintf("manual.init.%d",id),init)
    }
    add("external.provider",p.externalManualProvider)
    sort.Slice(out,func(i,j int)bool{return out[i].role<out[j].role})
    for j,x:=range out {
        if x.role==""||!typedIRImportOnlyPointer(x.owner)||(j>0&&out[j-1].role==x.role){
            return nil,fmt.Errorf("different actual complete provider owner census")
        }
    }
    return out,nil
}

type typedIRImportOnlyScan struct {
    p *IRProgram
    b *typedIRInstanceBindings
    q *typedIRInterfacePlanner
    dep *types.Package
    seen map[types.Type]bool
    // A separately prepared closed supported-member scope may use this
    // same complete observer traversal. Nil preserves the original
    // import-only rejection exactly.
    supported func(types.Object) error
    counts typedIRImportOnlyCounts
    // Exact checked opaque nominal identity; the actual demand type
    // registry has a terminal row, never recursively interned private
    // implementation layout. All other active types remain scanned.
    opaqueNamed *types.Named
    opaqueType IRTypeID
    localOpaqueNamed *types.Named
    localOpaqueType IRTypeID
    localOpaqueSource *typedIRManualLocalResourceSource
    localOpaqueUse *typedIRManualLocalResourceUseProof
    typeMetadata map[*ast.TypeSpec]bool // current exact physical TypeSpec -> actual retained
    inactiveTypeMetadataSHA string
    // The v4 subset source scan uses an already checked actual E
    // transaction only within this final bind. A standalone scan
    // independently revalidates the same proof before any skip.
    subsetUse *typedIRSelectedSubsetUseProof
    subsetUseSHA string
    subsetOmittedSpecs map[*ast.ValueSpec]*typedIRSelectedPrivateInitializerReceipt
    subsetOmittedInits map[*types.Initializer]*typedIRSelectedPrivateInitializerReceipt
    subsetOmittedOwners map[*Package]bool
}

func(c *typedIRImportOnlyScan) prepareOpaqueResource()error{
    p:=c.p
    if p==nil{return fmt.Errorf("missing actual import-only observer program")}
    r:=p.manualResourcePlan
    if r==nil{
        if p.localSourceDisposition!=nil{return fmt.Errorf("missing actual opaque local resource observer proof")}
        return nil
    }
    if p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV3()||
        r.program!=p||r.input!=p.dependencyCapsuleInput||r.local!=p.localSourceDisposition||
        r.owner==nil||r.source==nil||r.source.named==nil||r.use==nil||r.use.namedType==0||
        int(r.use.namedType)>=len(p.Types)||r.owner.Package==nil||
        r.owner.Package.Type!=r.source.named.Obj().Pkg(){
        return fmt.Errorf("different actual checked opaque resource observer transaction")
    }
    if err:=r.revalidateInputs();err!=nil{return err}
    if err:=r.use.revalidate();err!=nil{return err}
    if err:=r.use.interfaceScope(c.q);err!=nil{return err}
    n:=p.Types[r.use.namedType]
    if n.ID!=r.use.namedType||n.Go!=r.source.named||n.Kind!=IRTypeNamed||
        n.Underlying!=0||n.Elem!=0||n.Key!=0||n.Len!=0||n.Basic!=0||n.Receiver!=0||
        n.RangeSource!=0||n.RangeKey!=0||n.RangeValue!=0||n.Variadic||
        len(n.Fields)!=0||len(n.Params)!=0||len(n.Results)!=0{
        return fmt.Errorf("different actual checked opaque resource terminal nominal IR identity")
    }
    // The original Go source/checker type remains complete; only the
    // canonical demand registry terminal lacks a private layout.
    // There is no inactive private registry exemption for any other
    // actual retained type or a stock atomic implementation member.
    c.opaqueNamed=r.source.named;c.opaqueType=n.ID
    if p.dependencyCapsuleInput.plan.localV5(){
        local:=p.manualLocalResourcePlan
        if local==nil||local.program!=p||local.input!=p.dependencyCapsuleInput||local.source==nil||
            local.source!=p.manualLocalResourceSource||local.source.named==nil||local.source.named==r.source.named||
            local.source.capsuleOwnedTypes==nil||local.use==nil||local.dual==nil||local.dual.outer!=r.use||
            local.dual.local!=local.use||local.use.namedType==0||int(local.use.namedType)>=len(p.Types)||
            !local.source.matchesProgram(p){return fmt.Errorf("different actual explicit local nominal resource observer transaction")}
        if err:=local.source.capsuleOwnedTypes.verifyProgram(p,c.b,c.q,local.use,local.dual);err!=nil{return err}
        v:=p.Types[local.use.namedType]
        if v.ID==n.ID||v.ID!=local.use.namedType||v.Go!=local.source.named||v.Kind!=IRTypeNamed||
            v.Underlying!=0||v.Elem!=0||v.Key!=0||v.Len!=0||v.Basic!=0||v.Receiver!=0||
            v.RangeSource!=0||v.RangeKey!=0||v.RangeValue!=0||v.Variadic||
            len(v.Fields)!=0||len(v.Params)!=0||len(v.Results)!=0{return fmt.Errorf("different actual second opaque resource terminal nominal identity")}
        c.localOpaqueNamed,c.localOpaqueType,c.localOpaqueSource,c.localOpaqueUse=local.source.named,v.ID,local.source,local.use
    }else if p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{return fmt.Errorf("unowned actual local nominal resource observer")}
    return nil
}

// Exactly selected resource original source is already source-owned,
// typed, and replaced by one verified local shell. Its checked
// signature remains an observer root, its original hand-owned AST
// body and separately closed private source layout do not.
func(c *typedIRImportOnlyScan) selectedLocalResourceShell(x *typedIRInstance)(bool,error){
    if x==nil||x.LocalResource==nil{return false,nil}
    s,use:=c.localOpaqueSource,c.localOpaqueUse
    if s==nil||use==nil||c.p==nil||c.b==nil||c.b.Graph.Instance(x.ID)!=x||
        x.Package!=s.owner||x.Origin==nil||s.members[x.Origin]!=x.LocalResource||
        x.Decl!=x.LocalResource.Decl||x.Decl==nil||x.Decl.Body==nil||x.External||x.InitOwner{
        return false,fmt.Errorf("different actual selected local resource original source shell")
    }
    f:=c.p.Function(c.b.functions[x.ID])
    if f==nil||f.Instance!=x.ID||f.Decl!=x.Decl||f.localResource!=x.LocalResource||
        use.shells[f]!=x.LocalResource{return false,fmt.Errorf("different actual selected local resource lowered shell observer")}
    return true,nil
}

// Only the exact complete checked E no-live transaction can classify
// an original C private singleton row as source metadata rather than
// active source/type/operation evidence. All original source and
// effect identities remain in their separate checked census.
func(c *typedIRImportOnlyScan) prepareSubsetMetadata()error{
    p:=c.p
    if p==nil||c.b==nil||c.q==nil{return fmt.Errorf("missing actual selected subset source observer")}
    input:=p.dependencyCapsuleInput
    if input==nil||input.plan==nil||!input.plan.localV4(){
        if c.subsetUse!=nil||c.subsetUseSHA!=""||p.selectedSubsetUse!=nil||p.privateInitializerPartition!=nil{
            return fmt.Errorf("unexpected selected subset metadata on ordinary source observer")
        }
        return nil
    }
    use:=p.selectedSubsetUse
    if use==nil||use.program!=p||use.bindings!=c.b||use.planner!=c.q||
        use.partition!=p.privateInitializerPartition||use.foreign!=p.selectedSourceDispositions{
        return fmt.Errorf("missing actual final selected subset no-live source observer")
    }
    if c.subsetUse==nil{
        if c.subsetUseSHA!=""{return fmt.Errorf("unexpected generated subset observer digest without actual proof")}
        // receipt() fully revalidates the actual E no-live
        // transaction and returns the same checked census.
        receipt,err:=use.receipt();if err!=nil{return err}
        sha,err:=typedIRDependencyCapsuleJSONDigest(receipt);if err!=nil{return err}
        c.subsetUse,c.subsetUseSHA=use,sha
    }else if c.subsetUse!=use||!typedIRManualCanonicalDigest(c.subsetUseSHA){
        return fmt.Errorf("different actual final selected subset observer transaction")
    }
    c.subsetOmittedSpecs=map[*ast.ValueSpec]*typedIRSelectedPrivateInitializerReceipt{}
    c.subsetOmittedInits=map[*types.Initializer]*typedIRSelectedPrivateInitializerReceipt{}
    c.subsetOmittedOwners=map[*Package]bool{}
    partition:=use.partition
    if partition==nil{
        if len(input.plan.localSubsetPrivateSpecs())!=0{return fmt.Errorf("missing actual selected private initializer source partition")}
        return nil
    }
    if partition.capsule!=input.plan||partition.disposition!=p.localSourceDisposition||partition.compiler!=p.Compiler||
        len(partition.byVar)!=len(partition.byInitializer)||!typedIRManualCanonicalDigest(partition.sourceSHA){
        return fmt.Errorf("different actual selected private initializer source partition")
    }
    for v,receipt:=range partition.byVar{
        if v==nil||receipt==nil||receipt.variable!=v||receipt.pkg==nil||receipt.pkg.Type!=v.Pkg()||
            receipt.pkg.Info==nil||receipt.valueSpec==nil||receipt.initializer==nil||receipt.ordinal<0||
            receipt.ordinal>=len(receipt.pkg.Info.InitOrder)||receipt.pkg.Info.InitOrder[receipt.ordinal]!=receipt.initializer||
            partition.byInitializer[receipt.initializer]!=receipt||
            c.subsetOmittedSpecs[receipt.valueSpec]!=nil||c.subsetOmittedInits[receipt.initializer]!=nil||
            !use.coversOwner(receipt.pkg)||!use.omitsVar(receipt.pkg,v)||
            !use.omitsInitializer(receipt.pkg,receipt.initializer,receipt.ordinal){
            return fmt.Errorf("different actual checked unobserved private singleton source row")
        }
        c.subsetOmittedSpecs[receipt.valueSpec]=receipt
        c.subsetOmittedInits[receipt.initializer]=receipt
        c.subsetOmittedOwners[receipt.pkg]=true
    }
    return nil
}

func(c *typedIRImportOnlyScan) subsetOmitsSpec(pkg *Package,spec *ast.ValueSpec)(bool,error){
    receipt:=c.subsetOmittedSpecs[spec]
    if receipt==nil{return false,nil}
    if receipt.pkg!=pkg||receipt.valueSpec!=spec||c.subsetUse==nil||!c.subsetOmittedOwners[pkg]||
        !c.subsetUse.omitsVar(pkg,receipt.variable){
        return false,fmt.Errorf("different actual original inactive singleton declaration")
    }
    return true,nil
}
func(c *typedIRImportOnlyScan) subsetOmitsInit(pkg *Package,init *types.Initializer,ordinal int)(bool,error){
    receipt:=c.subsetOmittedInits[init]
    if receipt==nil{return false,nil}
    if receipt.pkg!=pkg||receipt.initializer!=init||receipt.ordinal!=ordinal||c.subsetUse==nil||
        !c.subsetOmittedOwners[pkg]||!c.subsetUse.omitsInitializer(pkg,init,ordinal){
        return false,fmt.Errorf("different actual original inactive initializer row")
    }
    return true,nil
}

// The demand registry has been rebuilt from the generated global
// roster and concrete actual reached functions. Original checked dead
// TypeSpecs do not thereby become Rust types or implementation imports.
// For v3 only, classify their physical source as inactive declaration
// metadata using exact rebuilt registry objects plus retained original
// AST Uses and recursive active TypeSpec references. All initializers,
// global/constant declarations, original reached bodies and active
// type declarations remain separately and completely scanned.
func(c *typedIRImportOnlyScan) prepareTypeMetadata()error{
    p:=c.p
    if p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV3(){return nil}
    d:=p.localSourceDisposition
    if d==nil||d!=p.dependencyCapsuleInput.plan.localDisposition{return fmt.Errorf("missing actual checked local type metadata transaction")}
    type sourceType struct{pkg *Package;spec *ast.TypeSpec;obj *types.TypeName;span IRSpan}
    ordered:=[]sourceType{}
    byObject:=map[*types.TypeName]int{}
    c.typeMetadata=map[*ast.TypeSpec]bool{}
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||!d.generated(pkg)||d.checked(row.Path)!=pkg{return fmt.Errorf("different actual selected generated type metadata owner")}
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files)||p.Files[fid].Package!=row.ID||p.Files[fid].AST==nil{return fmt.Errorf("different actual selected generated type metadata file")}
            file:=p.Files[fid]
            for _,decl:=range file.AST.Decls{
                gd,ok:=decl.(*ast.GenDecl);if !ok||gd.Tok!=token.TYPE{continue}
                for _,spec:=range gd.Specs{
                    ts,ok:=spec.(*ast.TypeSpec);if !ok||ts.Name==nil||ts.Type==nil{return fmt.Errorf("different actual checked original TypeSpec")}
                    obj,_:=pkg.Info.Defs[ts.Name].(*types.TypeName)
                    span:=p.SpanNode(ts)
                    if obj==nil||obj.Pkg()!=pkg.Type||obj.Parent()!=pkg.Type.Scope()||
                        pkg.Type.Scope().Lookup(obj.Name())!=obj||typedIRImportOnlyAbsent(obj.Type())||
                        span.File!=fid||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
                        return fmt.Errorf("different actual checked physical TypeSpec identity")
                    }
                    if _,seen:=byObject[obj];seen{return fmt.Errorf("duplicate actual checked TypeSpec identity")}
                    byObject[obj]=len(ordered);ordered=append(ordered,sourceType{pkg,ts,obj,span})
                    c.typeMetadata[ts]=false
                }
            }
        }
    }
    active:=map[*types.TypeName]bool{}
    queue:=[]int{}
    mark:=func(obj *types.TypeName){
        if j,ok:=byObject[obj];ok&&!active[obj]{active[obj]=true;queue=append(queue,j)}
    }
    markType:=func(t types.Type){
        switch v:=t.(type){
        case *types.Named:mark(v.Obj());mark(v.Origin().Obj())
        case *types.Alias:mark(v.Obj());mark(v.Origin().Obj())
        }
    }
    // The exact opaque resource terminal does not intern its private
    // layout. Every actual rebuilt registry type is a metadata root.
    for _,row:=range p.Types[1:]{markType(row.Go)}
    for _,row:=range p.Symbols[1:]{if obj,ok:=row.Object.(*types.TypeName);ok{mark(obj)}}
    refs:=func(pkg *Package,n ast.Node)error{
        if pkg==nil||pkg.Info==nil||n==nil{return fmt.Errorf("missing actual retained type metadata root")}
        ast.Inspect(n,func(node ast.Node)bool{
            if id,ok:=node.(*ast.Ident);ok{if tn,ok:=pkg.Info.Uses[id].(*types.TypeName);ok{mark(tn)}}
            return true
        })
        return nil
    }
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        for _,fid:=range row.Files{
            for _,decl:=range p.Files[fid].AST.Decls{
                if gd,ok:=decl.(*ast.GenDecl);ok&&(gd.Tok==token.CONST||gd.Tok==token.VAR){
                    if gd.Tok==token.VAR&&c.subsetOmittedOwners[pkg]{
                        for _,raw:=range gd.Specs{
                            spec,ok:=raw.(*ast.ValueSpec);if !ok{return fmt.Errorf("different actual original generated subset VarSpec")}
                            omitted,err:=c.subsetOmitsSpec(pkg,spec);if err!=nil{return err}
                            if !omitted{if err:=refs(pkg,spec);err!=nil{return err}}
                        }
                    }else if err:=refs(pkg,gd);err!=nil{return err}
                }
            }
        }
        for ordinal,init:=range pkg.Info.InitOrder{
            if init==nil{return fmt.Errorf("missing actual original type metadata initializer root")}
            omitted,err:=c.subsetOmitsInit(pkg,init,ordinal);if err!=nil{return err}
            if !omitted{if err:=refs(pkg,init.Rhs);err!=nil{return err}}
        }
    }
    for _,inst:=range c.b.Graph.instances{
        if inst==nil{return fmt.Errorf("missing actual type metadata instance")}
        if inst.External||inst.InitOwner{continue}
        if inst.Decl==nil{return fmt.Errorf("missing actual retained type metadata declaration")}
        selected,err:=c.selectedLocalResourceShell(inst);if err!=nil{return err}
        if selected{
            if err:=refs(inst.Package,inst.Decl.Type);err!=nil{return err}
            if inst.Decl.Recv!=nil{if err:=refs(inst.Package,inst.Decl.Recv);err!=nil{return err}}
        }else if err:=refs(inst.Package,inst.Decl);err!=nil{return err}
    }
    for _,cl:=range c.b.Graph.closures{
        if cl==nil||(cl.Literal==nil)==(cl.Range==nil){return fmt.Errorf("missing actual type metadata closure")}
        var node ast.Node=cl.Literal;if cl.Range!=nil{node=cl.Range}
        if err:=refs(cl.Package,node);err!=nil{return err}
    }
    for j:=0;j<len(queue);j++{
        row:=ordered[queue[j]]
        if c.localOpaqueSource!=nil&&c.localOpaqueSource.ownedTypeSpec(row.spec){
            return fmt.Errorf("actual retained source metadata observes selected local private layout")
        }
        if c.localOpaqueSource==nil||row.spec!=c.localOpaqueSource.typeSpec{
            if err:=refs(row.pkg,row.spec);err!=nil{return err}
        }
        c.typeMetadata[row.spec]=true
    }
    parts:=[]string{"actual inactive checked original v3 type declaration metadata only"}
    if c.subsetUse!=nil{
        parts=[]string{"actual inactive checked original v4 type and explicit private initializer declaration metadata only",c.subsetUseSHA}
    }
    for _,row:=range ordered{
        if active[row.obj]{if !c.typeMetadata[row.spec]{return fmt.Errorf("unclosed actual retained TypeSpec")};continue}
        if c.typeMetadata[row.spec]{return fmt.Errorf("different actual TypeSpec metadata classification")}
        file:=p.Files[row.span.File]
        parts=append(parts,row.pkg.Type.Path(),file.Path,row.obj.Name(),strconv.Itoa(row.span.Start),strconv.Itoa(row.span.End),
            typedIRManualDigest(file.Source[row.span.Start:row.span.End]))
    }
    c.inactiveTypeMetadataSHA=typedIRDependencyCapsuleDigest(parts...)
    return nil
}

func(c *typedIRImportOnlyScan) packageUse(p *types.Package) error {
    if p==nil{return nil}
    if p==c.dep{
        if c.supported!=nil{return nil}
        return fmt.Errorf("actual retained observer of explicit import-only package %s",c.dep.Path())
    }
    if p.Path()==c.dep.Path(){return fmt.Errorf("different retained object identity for explicit import-only package %s",c.dep.Path())}
    return nil
}
func(c *typedIRImportOnlyScan) object(o types.Object) error {
    if typedIRImportOnlyAbsent(o){return nil}
    if err:=c.packageUse(o.Pkg());err!=nil{return err}
    if c.supported!=nil&&o.Pkg()==c.dep{if err:=c.supported(o);err!=nil{return err}}
    if pn,ok:=o.(*types.PkgName);ok{return c.packageUse(pn.Imported())}
    if f,ok:=o.(*types.Func);ok{
        if err:=c.packageUse(f.Origin().Pkg());err!=nil{return err}
    }
    return c.goType(o.Type())
}

// Retain alias ownership before expanding the underlying type. Source
// constants and types can disappear in ordinary IR; this check also
// runs on original checked source uses/selections, not just Go runtime
// value carriers. A broader supported type ABI is a separate provider.
func(c *typedIRImportOnlyScan) goType(t types.Type) error {
    if typedIRImportOnlyAbsent(t)||c.seen[t]{return nil}
    c.seen[t]=true
    c.counts.types++
    list:=func(l *types.TypeList)error{
        if l!=nil{for j:=0;j<l.Len();j++{if err:=c.goType(l.At(j));err!=nil{return err}}}
        return nil
    }
    params:=func(l *types.TypeParamList)error{
        if l!=nil{for j:=0;j<l.Len();j++{if err:=c.goType(l.At(j));err!=nil{return err}}}
        return nil
    }
    switch x:=t.(type){
    case *types.Basic:return nil
    case *types.Alias:
        if err:=c.packageUse(x.Obj().Pkg());err!=nil{return err}
        if c.supported!=nil&&x.Obj().Pkg()==c.dep{if err:=c.supported(x.Obj());err!=nil{return err}}
        if err:=list(x.TypeArgs());err!=nil{return err}
        if err:=params(x.TypeParams());err!=nil{return err}
        return c.goType(x.Rhs())
    case *types.Named:
        if err:=c.packageUse(x.Obj().Pkg());err!=nil{return err}
        if c.supported!=nil&&x.Obj().Pkg()==c.dep{if err:=c.supported(x.Obj());err!=nil{return err}}
        if err:=list(x.TypeArgs());err!=nil{return err}
        if err:=params(x.TypeParams());err!=nil{return err}
        // The exact independently checked opaque nominal carrier
        // records its real owner/member above. Its private layout is
        // not a crossing; E separately proves every retained pointer
        // use and rejects whole-value/field/boxed/escaping access.
        if x==c.opaqueNamed||x==c.localOpaqueNamed{return nil}
        // Actual reached method declarations, selections and dynamic
        // method obligations are scanned separately. Do not expand an
        // arbitrary unused generic method set into infinitely many
        // hypothetical receiver instantiations.
        return c.goType(x.Underlying())
    case *types.Pointer:return c.goType(x.Elem())
    case *types.Array:return c.goType(x.Elem())
    case *types.Slice:return c.goType(x.Elem())
    case *types.Chan:return c.goType(x.Elem())
    case *types.Map:
        if err:=c.goType(x.Key());err!=nil{return err};return c.goType(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if err:=c.object(x.Field(j));err!=nil{return err}}
        return nil
    case *types.Tuple:
        if x==nil{return nil}
        for j:=0;j<x.Len();j++{if err:=c.object(x.At(j));err!=nil{return err}}
        return nil
    case *types.Signature:
        if x.Recv()!=nil{if err:=c.object(x.Recv());err!=nil{return err}}
        if err:=params(x.TypeParams());err!=nil{return err}
        if err:=params(x.RecvTypeParams());err!=nil{return err}
        if err:=c.goType(x.Params());err!=nil{return err}
        return c.goType(x.Results())
    case *types.Interface:
        for j:=0;j<x.NumEmbeddeds();j++{if err:=c.goType(x.EmbeddedType(j));err!=nil{return err}}
        for j:=0;j<x.NumMethods();j++{if err:=c.object(x.Method(j));err!=nil{return err}}
        return nil
    case *types.TypeParam:
        if err:=c.packageUse(x.Obj().Pkg());err!=nil{return err}
        return c.goType(x.Constraint())
    case *types.Union:
        for j:=0;j<x.Len();j++{if err:=c.goType(x.Term(j).Type());err!=nil{return err}}
        return nil
    default:return fmt.Errorf("unclassified actual retained Go type in import-only scope: %T",t)
    }
}
func(c *typedIRImportOnlyScan) selection(s *types.Selection) error {
    if s==nil{return nil}
    if err:=c.object(s.Obj());err!=nil{return err}
    if err:=c.goType(s.Recv());err!=nil{return err}
    return c.goType(s.Type())
}

func(c *typedIRImportOnlyScan) source(pkg *Package,root ast.Node) error {
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||root==nil||c.b.Graph.packages[pkg.Type]!=pkg{
        return fmt.Errorf("missing actual retained checked source owner")
    }
    physical:=c.p.SpanNode(root)
    if physical.File==0||int(physical.File)>=len(c.p.Files)||physical.End<=physical.Start||
        physical.Start<0||physical.End>len(c.p.Files[physical.File].Source)||
        c.p.SourcePackage(c.p.Files[physical.File].Package)!=pkg{
        return fmt.Errorf("different actual retained physical source owner")
    }
    c.counts.sourceRegions++
    var failed error
    ast.Inspect(root,func(n ast.Node)bool{
        if n==nil||failed!=nil{return false}
        // Physical import ownership is authenticated elsewhere. There
        // are no import declarations inside a reached source body.
        if _,ok:=n.(*ast.ImportSpec);ok{failed=fmt.Errorf("import declaration in retained observer region");return false}
        if id,ok:=n.(*ast.Ident);ok{
            if failed=c.object(pkg.Info.Uses[id]);failed!=nil{return false}
            if failed=c.object(pkg.Info.Defs[id]);failed!=nil{return false}
            if instance,ok:=pkg.Info.Instances[id];ok{
                if failed=c.goType(instance.Type);failed!=nil{return false}
                if instance.TypeArgs!=nil{for j:=0;j<instance.TypeArgs.Len();j++{
                    if failed=c.goType(instance.TypeArgs.At(j));failed!=nil{return false}
                }}
            }
        }
        if e,ok:=n.(ast.Expr);ok{
            if tv,yes:=pkg.Info.Types[e];yes{if failed=c.goType(tv.Type);failed!=nil{return false}}
        }
        if sel,ok:=n.(*ast.SelectorExpr);ok{
            if failed=c.selection(pkg.Info.Selections[sel]);failed!=nil{return false}
        }
        if obj:=pkg.Info.Implicits[n];obj!=nil{if failed=c.object(obj);failed!=nil{return false}}
        return true
    })
    return failed
}

// The source prelude proves only transaction-wide facts. Its three checks
// do not depend on the particular external dependency or its member
// policy. Keep it local to one synchronous final bind: the next final
// revalidation recomputes all three from the actual current program.
func(c *typedIRImportOnlyScan) prepareSourcePrelude()error{
    if err:=c.prepareOpaqueResource();err!=nil{return err}
    if err:=c.prepareSubsetMetadata();err!=nil{return err}
    return c.prepareTypeMetadata()
}

type typedIRImportOnlyScanPrelude struct{
    common typedIRImportOnlyScan
}

func prepareTypedIRImportOnlyScanPrelude(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    subset *typedIRSelectedSubsetUseProof,subsetSHA string)(*typedIRImportOnlyScanPrelude,error){
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||q==nil||q.program!=p{
        return nil,fmt.Errorf("different actual import-only shared observer transaction")
    }
    common:=typedIRImportOnlyScan{p:p,b:b,q:q,subsetUse:subset,subsetUseSHA:subsetSHA}
    if err:=common.prepareSourcePrelude();err!=nil{return nil,err}
    return &typedIRImportOnlyScanPrelude{common:common},nil
}

// Copy the source-prelude identities/read-only metadata only. No owner
// observation, visited type, supported-member policy or count survives a
// fork. In particular, a successful scan for one dependency cannot
// establish the absence of a crossing for any other dependency.
func(p *typedIRImportOnlyScanPrelude) forDependency(dep *types.Package,
    supported func(types.Object)error)(*typedIRImportOnlyScan,error){
    if p==nil||dep==nil||p.common.p==nil||p.common.b==nil||p.common.b.Program!=p.common.p||
        p.common.b.Graph==nil||p.common.q==nil||p.common.q.program!=p.common.p||
        p.common.dep!=nil||p.common.seen!=nil||p.common.supported!=nil||
        p.common.counts!=(typedIRImportOnlyCounts{}){
        return nil,fmt.Errorf("different actual common import-only observer prelude")
    }
    c:=p.common
    c.dep=dep
    c.supported=supported
    c.seen=map[types.Type]bool{}
    return &c,nil
}

func(c *typedIRImportOnlyScan) sourceAndGraph() error {
    if err:=c.prepareSourcePrelude();err!=nil{return err}
    return c.sourceAndGraphPrepared()
}

func(c *typedIRImportOnlyScan) sourceAndGraphPrepared() error {
    if c==nil||c.p==nil||c.b==nil||c.b.Graph==nil||c.dep==nil||c.seen==nil{
        return fmt.Errorf("missing actual prepared import-only observer")
    }
    p,g:=c.p,c.b.Graph
    if g.expanded!=len(g.instances)||len(g.order)!=len(p.Packages)-1||len(g.packages)!=len(g.order)||
        g.packages[c.dep]!=nil||p.packageIDs[c.dep]!=0{
        return fmt.Errorf("actual outer instance graph not saturated or wrong dependency owner")
    }
    for j,row:=range p.Packages[1:]{
        pkg:=row.Source
        if row.ID!=IRPackageID(j+1)||pkg==nil||pkg.Type==nil||pkg.Info==nil||g.packages[pkg.Type]!=pkg||
            p.packageIDs[pkg.Type]!=row.ID||len(pkg.Files)!=len(row.Files){
            return fmt.Errorf("different actual local source package graph")
        }
        if err:=c.packageUse(pkg.Type);err!=nil{return err}
        c.counts.packages++
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files){return fmt.Errorf("missing actual local source file")}
            file:=p.Files[fid]
            if file.ID!=fid||file.Package!=row.ID||file.AST==nil||p.fileIDs[file.AST]!=fid{
                return fmt.Errorf("different actual checked local source file")
            }
            c.counts.files++
            // All top-level non-import declarations with type/value
            // initialization semantics, even if ordinary lowering folds
            // a source constant or a manually owned RHS. This first
            // strict class conservatively scans selected manual bodies
            // too; no source omission authority is inferred here.
            for _,d:=range file.AST.Decls{
                if gd,ok:=d.(*ast.GenDecl);ok&&gd.Tok!=token.IMPORT{
                    if gd.Tok==token.TYPE&&c.typeMetadata!=nil{
                        for _,raw:=range gd.Specs{
                            spec,ok:=raw.(*ast.TypeSpec);if !ok{return fmt.Errorf("different actual checked type metadata declaration")}
                            retained,found:=c.typeMetadata[spec];if !found{return fmt.Errorf("unclassified actual checked type metadata source")}
                            if retained{
                                if c.localOpaqueSource==nil||spec!=c.localOpaqueSource.typeSpec{
                                    if err:=c.source(pkg,spec);err!=nil{return err}
                                }
                            }else{c.counts.inactiveTypeMetadata++}
                        }
                    }else if gd.Tok==token.VAR&&c.subsetOmittedOwners[pkg]{
                        for _,raw:=range gd.Specs{
                            spec,ok:=raw.(*ast.ValueSpec);if !ok{return fmt.Errorf("different actual checked generated subset Var source")}
                            omitted,err:=c.subsetOmitsSpec(pkg,spec);if err!=nil{return err}
                            if !omitted{if err:=c.source(pkg,spec);err!=nil{return err}}
                        }
                    }else if err:=c.source(pkg,gd);err!=nil{return err}
                }
                if fn,ok:=d.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name!=nil&&fn.Name.Name=="init"{
                    if err:=c.source(pkg,fn);err!=nil{return err}
                    found:=false
                    for _,symbol:=range row.InitFuncs{
                        f:=p.Function(symbol)
                        if f!=nil&&f.Decl==fn{found=true;break}
                    }
                    if !found{return fmt.Errorf("missing actual lowered explicit source initializer")}
                }
            }
        }
        if len(pkg.Info.InitOrder)!=0{
            symbol:=c.b.functions[g.Initializer(pkg.Type)]
            f:=p.Function(symbol)
            if symbol==0||symbol!=row.InitFunction||f==nil||!f.InitOwner{return fmt.Errorf("missing actual reached package initializer")}
        }
        for ordinal,init:=range pkg.Info.InitOrder{
            if init==nil||init.Rhs==nil{return fmt.Errorf("missing actual retained InitOrder source")}
            omitted,err:=c.subsetOmitsInit(pkg,init,ordinal);if err!=nil{return err}
            if omitted{continue}
            for _,v:=range init.Lhs{if v==nil{return fmt.Errorf("missing actual initializer destination identity")};if err:=c.object(v);err!=nil{return err}}
            if err:=c.source(pkg,init.Rhs);err!=nil{return err}
        }
    }
    for j,x:=range g.instances{
        if x==nil||x.ID!=IRInstanceID(j+1)||g.Instance(x.ID)!=x{return fmt.Errorf("different actual reached instance")}
        c.counts.instances++
        if x.InitOwner{
            if x.Origin!=nil||x.Signature!=nil||x.External{return fmt.Errorf("different actual synthetic initializer instance metadata")}
        }else{
            if x.Origin==nil||x.Signature==nil{return fmt.Errorf("missing actual reached callable origin/signature")}
            if err:=c.object(x.Origin);err!=nil{return err}
            if err:=c.goType(x.Signature);err!=nil{return err}
        }
        for _,a:=range x.Args{if err:=c.goType(a);err!=nil{return err}}
        if !x.External{
            if x.Package==nil||g.packages[x.Package.Type]!=x.Package{return fmt.Errorf("missing actual local instance source")}
            if x.InitOwner{
                if g.Initializer(x.Package.Type)!=x.ID{return fmt.Errorf("different actual source initializer instance")}
            }else{
                if x.Decl==nil||x.Decl.Body==nil||x.Origin==nil{return fmt.Errorf("missing actual reached source declaration")}
                selected,err:=c.selectedLocalResourceShell(x);if err!=nil{return err}
                if selected{
                    if err:=c.source(x.Package,x.Decl.Type);err!=nil{return err}
                    if x.Decl.Recv!=nil{if err:=c.source(x.Package,x.Decl.Recv);err!=nil{return err}}
                }else if err:=c.source(x.Package,x.Decl);err!=nil{return err}
            }
            symbol:=c.b.functions[x.ID]
            fn:=p.Function(symbol)
            if symbol==0||fn==nil||fn.Instance!=x.ID||fn.Closure!=0||fn.InitOwner!=x.InitOwner||
                (!x.InitOwner&&fn.Decl!=x.Decl){return fmt.Errorf("reached local instance lacks actual lowered owner")}
        }
        for _,ref:=range g.refs[x.ID]{
            if err:=c.ref(ref);err!=nil{return err}
        }
        for obj,id:=range c.b.locals[x.ID]{
            if err:=c.object(obj);err!=nil{return err}
            if err:=c.symbol(id);err!=nil{return err}
        }
    }
    for j,cl:=range g.closures{
        if cl==nil||cl.ID!=IRClosureID(j+1)||g.Instance(cl.Instance)==nil||cl.Package==nil||cl.Signature==nil||
            (cl.Literal==nil)==(cl.Range==nil){return fmt.Errorf("different actual retained closure frame")}
        c.counts.closures++
        if err:=c.goType(cl.Signature);err!=nil{return err}
        for _,capture:=range cl.Captures{
            if capture.Var==nil||typedIRImportOnlyAbsent(capture.Type){return fmt.Errorf("missing actual retained capture identity")}
            if err:=c.object(capture.Var);err!=nil{return err}
            if err:=c.goType(capture.Type);err!=nil{return err}
        }
        var n ast.Node=cl.Literal
        if cl.Range!=nil{n=cl.Range}
        if err:=c.source(cl.Package,n);err!=nil{return err}
        symbol:=c.b.closures[cl.ID]
        fn:=p.Function(symbol)
        if symbol==0||fn==nil||fn.Closure!=cl.ID{return fmt.Errorf("reached closure lacks actual lowered owner")}
    }
    return nil
}

func(c *typedIRImportOnlyScan) ref(r typedIRCallableRef) error {
    c.counts.refs++
    if r.Signature==nil{return fmt.Errorf("missing actual retained call signature")}
    switch r.Kind{
    case typedIRDirectFunction:
        if r.Origin==nil||r.Instance==0{return fmt.Errorf("missing actual retained direct origin")}
    case typedIRBoundMethod,typedIRMethodExpression:
        if r.Origin==nil||r.Selection==nil||typedIRImportOnlyAbsent(r.ReceiverType)||typedIRImportOnlyAbsent(r.DeclaredReceiver){
            return fmt.Errorf("missing actual retained method origin/selection")
        }
    case typedIRClosureValue:
        if r.Origin!=nil||r.Closure==0{return fmt.Errorf("different actual closure callable metadata")}
    case typedIRIndirectFunction:
        if r.Origin!=nil{return fmt.Errorf("different actual indirect callable metadata")}
    default:return fmt.Errorf("unclassified actual retained callable reference")
    }
    if err:=c.object(r.Origin);err!=nil{return err}
    if err:=c.selection(r.Selection);err!=nil{return err}
    if err:=c.goType(r.Signature);err!=nil{return err}
    if err:=c.goType(r.ReceiverType);err!=nil{return err}
    if err:=c.goType(r.DeclaredReceiver);err!=nil{return err}
    if r.Instance!=0&&c.b.Graph.Instance(r.Instance)==nil{return fmt.Errorf("missing actual retained callable instance")}
    return nil
}
func(c *typedIRImportOnlyScan) typeID(id IRTypeID) error {
    if id==0{return nil}
    if int(id)>=len(c.p.Types)||c.p.Types[id].ID!=id{return fmt.Errorf("different retained IR type identity")}
    return c.goType(c.p.Types[id].Go)
}
func(c *typedIRImportOnlyScan) symbol(id IRSymbolID) error {
    if id==0{return nil}
    if int(id)>=len(c.p.Symbols)||c.p.Symbols[id].ID!=id{return fmt.Errorf("different retained IR symbol identity")}
    row:=c.p.Symbols[id]
    if err:=c.object(row.Object);err!=nil{return err}
    return c.typeID(row.Type)
}
func(c *typedIRImportOnlyScan) ir() error {
    p:=c.p
    for j,row:=range p.Types[1:]{
        if row.ID!=IRTypeID(j+1){return fmt.Errorf("noncanonical actual IR type inventory")}
        if err:=c.goType(row.Go);err!=nil{return err}
        if row.ID==c.opaqueType||row.ID==c.localOpaqueType{continue}
        for _,field:=range row.Fields{if err:=c.object(field.Go);err!=nil{return err}}
    }
    for j:=range p.Symbols[1:]{c.counts.symbols++;if err:=c.symbol(IRSymbolID(j+1));err!=nil{return err}}
    for _,f:=range p.Functions{
        if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||p.SourcePackage(f.Package)==nil||
            len(f.Values)==0||len(f.Places)==0||len(f.Blocks)==0{
            return fmt.Errorf("different actual retained IR function")
        }
        c.counts.functions++
        for _,id:=range []IRSymbolID{f.Symbol,f.Receiver,f.RangeDeferOwner}{if err:=c.symbol(id);err!=nil{return err}}
        if err:=c.typeID(f.Signature);err!=nil{return err}
        for _,list:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
            for _,id:=range list{if err:=c.symbol(id);err!=nil{return err}}
        }
        for _,v:=range f.Values[1:]{if err:=c.typeID(v.Type);err!=nil{return err}}
        for _,place:=range f.Places[1:]{
            if err:=c.typeID(place.Type);err!=nil{return err}
            if err:=c.symbol(place.Symbol);err!=nil{return err}
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            c.counts.instructions++
            if err:=c.symbol(i.Symbol);err!=nil{return err}
            if err:=c.typeID(i.Type);err!=nil{return err}
            if err:=c.typeID(i.DeclaringReceiver);err!=nil{return err}
            if i.Instance!=0&&c.b.Graph.Instance(i.Instance)==nil{return fmt.Errorf("different actual retained call instance")}
            // All actual SSA values and Place rows, including the
            // already sampled base/index and captures, were censused.
        }}
    }
    for _,m:=range c.b.interfaceMethods{
        if m.origin==nil||m.signature==nil||typedIRImportOnlyAbsent(m.receiver){return fmt.Errorf("missing actual interface method identity")}
        if err:=c.object(m.origin);err!=nil{return err}
        if err:=c.goType(m.receiver);err!=nil{return err}
        if err:=c.goType(m.signature);err!=nil{return err}
        if err:=c.symbol(m.symbol);err!=nil{return err}
    }
    for f,sites:=range c.b.methodSites{
        if f==nil||p.Function(f.Symbol)!=f{return fmt.Errorf("different actual retained method-site owner")}
        for _,site:=range sites{
            if site==nil||site.program!=p||site.bindings!=c.b||site.function!=f{return fmt.Errorf("different actual checked method site")}
            if err:=c.ref(site.ref);err!=nil{return err}
        }
    }
    return nil
}

func(c *typedIRImportOnlyScan) dynamic() error {
    q:=c.q
    for _,d:=range q.dynamic{
        if d==nil||d.ID==0||typedIRImportOnlyAbsent(d.Go){return fmt.Errorf("missing actual dynamic type receipt")}
        if err:=c.typeID(d.ID);err!=nil{return err}
        if err:=c.goType(d.Go);err!=nil{return err}
        for _,m:=range d.Methods{
            c.counts.dynamicMethods++
            if m.Method==nil||m.Signature==nil||m.Selection==nil||typedIRImportOnlyAbsent(m.Receiver){
                return fmt.Errorf("missing actual dynamic method identity")
            }
            if err:=c.object(m.Method);err!=nil{return err}
            if err:=c.selection(m.Selection);err!=nil{return err}
            if err:=c.goType(m.Signature);err!=nil{return err}
            if err:=c.goType(m.Receiver);err!=nil{return err}
            if err:=c.typeID(m.SignatureID);err!=nil{return err}
        }
    }
    for _,m:=range q.methods{
        if m.Signature==nil{return fmt.Errorf("missing actual method signature")}
        if err:=c.goType(m.Signature);err!=nil{return err}
        if err:=c.typeID(m.SignatureID);err!=nil{return err}
    }
    for sel,sym:=range q.methodSymbols{
        if err:=c.selection(sel);err!=nil{return err}
        if err:=c.symbol(sym);err!=nil{return err}
    }
    for sel:=range q.nativeStringReaderMethods{if err:=c.selection(sel);err!=nil{return err}}
    for sel:=range q.nativeNumErrorMethods{if err:=c.selection(sel);err!=nil{return err}}
    for id:=range q.boxed{if err:=c.typeID(id);err!=nil{return err}}
    for id:=range q.fmtNestedMethods{if err:=c.typeID(id);err!=nil{return err}}
    for id:=range q.fmtNestedRoots{if err:=c.typeID(id);err!=nil{return err}}
    // This ledger can only reject an actual crossing. It cannot create
    // an operation use merely to satisfy an import/startup guard.
    for source,used:=range q.standardUses{
        if err:=c.packageUse(source);err!=nil{return err}
        for owner,yes:=range used{if yes{if err:=c.packageUse(owner);err!=nil{return err}}}
    }
    return nil
}

func(c *typedIRImportOnlyScan) validateScope(s *typedIRImportOnlyScopeEvidence,a typedIRImportOnlyScopeAuthority,
    g *typedIRStockDependencyGraph,n *typedIRStockStartupSourceNode)error{
    if s==nil||s.authority!=a||s.program!=c.p||s.bindings!=c.b||s.planner!=c.q||
        s.sourceGraph!=g||s.sourceNode!=n||s.sourceInventory!=n.inventory||s.dependency!=c.dep||
        !typedIRImportOnlyPointer(s.effectOwner)||!typedIRImportOnlySHA(s.manifestSHA256)||
        !typedIRImportOnlySHA(s.effectSHA256)||!typedIRImportOnlySHA(s.observerSHA256)||
        s.supportedOperations==nil||s.supportedTypes==nil||s.supportedRoots==nil||
        len(s.supportedOperations)!=0||len(s.supportedTypes)!=0||len(s.supportedRoots)!=0||
        s.unrepresentedLocal==nil||s.unrepresentedBlockers==nil||
        !typedIRImportOnlySameSites(s.unrepresentedLocal,n.local)||
        !typedIRImportOnlySameSites(s.unrepresentedBlockers,n.blockers)||
        s.additionalOwners==nil||s.providers==nil{
        return fmt.Errorf("different explicit supported-empty dependency scope/effect contract")
    }
    known,err:=typedIRImportOnlyKnownProviders(c.p,c.q);if err!=nil{return err}
    owners:=map[string]any{}
    for _,key:=range append(append([]typedIRImportOnlyProviderOwner(nil),known...),s.additionalOwners...){
        if key.role==""||!typedIRImportOnlyPointer(key.owner)||owners[key.role]!=nil{return fmt.Errorf("duplicate or missing actual provider observer owner")}
        owners[key.role]=key.owner
    }
    if len(owners)!=len(s.providers){return fmt.Errorf("incomplete explicit provider observer census")}
    seen:=map[string]bool{}
    for _,row:=range s.providers{
        if row.key.role==""||!typedIRImportOnlyPointer(row.key.owner)||owners[row.key.role]!=row.key.owner||
            seen[row.key.role]||!typedIRImportOnlySHA(row.proofSHA256)||row.observed==nil{
            return fmt.Errorf("different actual explicit provider observer receipt")
        }
        seen[row.key.role]=true
        for _,owner:=range row.observed{
            if owner==nil{return fmt.Errorf("missing actual provider-observed package")}
            if err:=c.packageUse(owner);err!=nil{return err}
        }
    }
    c.counts.providerOwners=len(owners)
    return nil
}

func prepareTypedIRImportOnlyZeroCrossing(g *typedIRStockDependencyGraph,n *typedIRStockStartupSourceNode,
    b *typedIRInstanceBindings,q *typedIRInterfacePlanner,a typedIRImportOnlyScopeAuthority) (*typedIRImportOnlyZeroCrossingReceipt,error) {
    if g==nil||n==nil||n.owner==nil||n.inventory==nil||b==nil||b.Program==nil||b.Graph==nil||
        q==nil||q.program!=b.Program||q.familyBindings!=b||q.inventoryPending||q.stock==nil||
        !q.stock.matches(b.Program,q)||q.stock.bindings!=b||g.program!=b.Program||g.planner!=q||
        g.profile!=b.Program.StockProfile||g.nodes[n.owner.Path()]!=n||g.owners[n.owner.Path()]!=n.owner||
        !typedIRImportOnlyPointer(a){
        return nil,fmt.Errorf("missing actual final explicit import-only source/effect owner")
    }
    if err:=g.revalidateSource();err!=nil{return nil,err}
    p:=b.Program
    if len(p.Packages)<2||len(p.Files)<2||len(p.Types)<2||len(p.Symbols)<2||
        p.Entry==0||p.Function(p.Entry)==nil||len(p.TestRoots)!=0{return nil,fmt.Errorf("missing actual ordinary command scope")}
    var imports []typedIRStockStartupRoot
    for _,root:=range g.roots{
        if root.dep!=n.owner{continue}
        if root.owner==nil||root.syntax==nil||root.source==0||root.file==0||int(root.file)>=len(p.Files)||
            p.SourcePackage(root.source)==nil||p.SourcePackage(root.source).Type!=root.owner||
            p.Files[root.file].Package!=root.source||p.Span(root.file,root.syntax)!=root.span{
            return nil,fmt.Errorf("different actual physical import-only source edge")
        }
        imports=append(imports,root)
    }
    if len(imports)==0{return nil,fmt.Errorf("explicit import-only owner has no actual direct local source import")}
    // A stock source graph may retain unresolved dependency nodes.
    // This helper never marks them satisfied. The actual capsule
    // authority must authenticate its complete selected effect closure.
    scope,err:=a.checkedImportOnlyScope(p,b,q,g,n);if err!=nil{return nil,err}
    c:=&typedIRImportOnlyScan{p:p,b:b,q:q,dep:n.owner,seen:map[types.Type]bool{}}
    if err:=c.validateScope(scope,a,g,n);err!=nil{return nil,err}
    if err:=c.sourceAndGraph();err!=nil{return nil,err}
    if err:=c.ir();err!=nil{return nil,err}
    if err:=c.dynamic();err!=nil{return nil,err}
    saved:=*scope
    saved.supportedOperations=append([]types.Object{},scope.supportedOperations...)
    saved.supportedTypes=append([]types.Object{},scope.supportedTypes...)
    saved.supportedRoots=append([]types.Object{},scope.supportedRoots...)
    saved.unrepresentedLocal=append([]typedIRStockStartupLocalSite{},scope.unrepresentedLocal...)
    saved.unrepresentedBlockers=append([]typedIRStockStartupLocalSite{},scope.unrepresentedBlockers...)
    saved.additionalOwners=append([]typedIRImportOnlyProviderOwner{},scope.additionalOwners...)
    saved.providers=append([]typedIRImportOnlyProviderObserver{},scope.providers...)
    for j:=range saved.providers{saved.providers[j].observed=append([]*types.Package{},scope.providers[j].observed...)}
    return &typedIRImportOnlyZeroCrossingReceipt{p,b,q,g,n,a,&saved,imports,c.counts},nil
}

func(r *typedIRImportOnlyZeroCrossingReceipt) revalidate() error {
    if r==nil||r.scope==nil{return fmt.Errorf("missing actual zero-crossing observer receipt")}
    now,err:=prepareTypedIRImportOnlyZeroCrossing(r.graph,r.node,r.bindings,r.planner,r.authority)
    if err!=nil{return err}
    if now.program!=r.program||now.bindings!=r.bindings||now.planner!=r.planner||
        now.graph!=r.graph||now.node!=r.node||now.authority!=r.authority||now.counts!=r.counts||
        len(now.imports)!=len(r.imports)||now.scope.effectOwner!=r.scope.effectOwner||
        now.scope.manifestSHA256!=r.scope.manifestSHA256||now.scope.effectSHA256!=r.scope.effectSHA256||
        now.scope.observerSHA256!=r.scope.observerSHA256||
        len(now.scope.additionalOwners)!=len(r.scope.additionalOwners)||len(now.scope.providers)!=len(r.scope.providers){
        return fmt.Errorf("different final explicit import-only observer/effect receipt")
    }
    for j,x:=range r.imports{if now.imports[j]!=x{return fmt.Errorf("different final actual import-only physical edge")}}
    for j,x:=range r.scope.additionalOwners{if now.scope.additionalOwners[j]!=x{return fmt.Errorf("different final actual additional provider owner")}}
    for j,x:=range r.scope.providers{
        y:=now.scope.providers[j]
        if x.key!=y.key||x.proofSHA256!=y.proofSHA256||len(x.observed)!=len(y.observed){
            return fmt.Errorf("different final actual provider observer scope")
        }
        for k,o:=range x.observed{if y.observed[k]!=o{return fmt.Errorf("different final provider observed package identity")}}
    }
    return nil
}
