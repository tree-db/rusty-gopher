package compiler

// One preparation transaction for the actually selected native stock
// providers. The typed Go frontend and its concrete instance graph own
// identity; this registry does not admit a source package by spelling,
// create synthetic Go declarations or grant a blanket import waiver.

import (
    "bytes"
    "fmt"
    "go/types"
    "sort"
    "strings"
)

// Captured by the same loader which freezes the effective GOFLAGS on
// its actual local go list invocation. All stock source providers use
// this profile and its selected package metadata rather than separately
// probing a possibly different toolchain.
type typedIRStockProfile struct {
    GoRoot,GoVersion,GoOS,GoArch,GoFlags string
    GoAMD64,GoExperiment string // effective Go env, including persisted GOENV
    packages map[string]GoPackage
    compiledGoFiles map[string][]string
}

// A canonical IR signature is interned by Go type identity, which
// deliberately ignores receivers. Its retained types.Signature can be
// the declaring method's metadata even for a sampled bound callable.
// The individual provider proves the actual selected method, instance,
// receiver mode and sampled receiver separately; compare only the real
// callable parameters, results and variadic identity here.
func typedIRStockCallableSignature(actual types.Type)*types.Signature{
    if actual==nil{return nil}
    return typedIRSignatureWithoutReceiver(actual.Underlying())
}
func typedIRStockBoundSignatureMatches(actual types.Type,declared *types.Signature)bool{
    a:=typedIRStockCallableSignature(actual)
    d:=typedIRSignatureWithoutReceiver(declared)
    return a!=nil&&d!=nil&&types.Identical(a,d)
}

// A stock function's actual package declaration must genuinely be a
// receiverless function (possibly generic). The canonical IR callable
// signature is a different object: TypeID may retain unrelated receiver
// metadata because Go signature identity ignores it. Do not infer the
// declaration's ownership from the interned signature, or its callable
// ABI from such metadata. The provider still checks exact instantiation,
// formals/results and the common external graph instance/origin.
func typedIRStockFunctionSignatures(fn *types.Func,actual types.Type)(*types.Signature,*types.Signature){
    if fn==nil||actual==nil||fn.Pkg()==nil||fn.Origin()!=fn||
        fn.Pkg().Scope().Lookup(fn.Name())!=fn{return nil,nil}
    declared,_:=fn.Type().(*types.Signature)
    if declared==nil||declared.Recv()!=nil||typedIRParamLen(declared.RecvTypeParams())!=0{return nil,nil}
    raw,_:=types.Unalias(actual).(*types.Signature)
    if raw==nil{return nil,nil}
    return declared,typedIRStockCallableSignature(raw)
}

type preparedTypedIRStock struct {
    program *IRProgram
    owner *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    profile *typedIRStockProfile
    ioStartup *typedIRStockIOStartup
    runtimeTarget *typedIRRuntimeTargetProvider
    errorWrapping *preparedTypedIRErrorWrapping
    noopStartup *typedIRStockNoopStartup
    iterStartup *typedIRIterStartup
    pushIter *preparedTypedIRPushIter
    sorts *preparedTypedIRSlicesSort
    sortInts *typedIRStockSortIntsProvider
    order *preparedTypedIRStockOrder
    bits *typedIRBitsProvider
    mathPure *typedIRMathPureProvider
    unicodePure *typedIRUnicodeProvider
    bytesProvider *typedIRBytesProvider
    stringIndex *typedIRStringIndexProvider
    pathJoin *typedIRPathJoinProvider
    stringBuilder *typedIRLocalStringBuilder
    scanner *typedIRLocalScanner
    varints *typedIRVarintProvider
    utf8 *typedIRUTF8Provider
    processExit *typedIRProcessExitProvider
    flagBool *typedIRFlagBoolProvider
    slices *preparedTypedIRSlicesEqual
    endianUsed bool
    randUsed bool
    atomics *typedIRAtomicUint64Provider
    waitGroup *typedIRWaitGroupProvider
    syncStartup *typedIRSyncStartup
}

// The registry supplies actual prepared stock actions in dependency
// order. Unlike a no-work receipt these have real generated execution.
// Each action authenticates its own source and exact dependent local
// packages; the common command/test initializer emits it only once.
type typedIRStockStartupAction interface {
    // Exact checked stock owner of the prepared runtime action. The
    // implementation authenticates its own canonical package identity.
    startupOwner(*IRProgram,*typedIRInterfacePlanner)(*types.Package,error)
    dueFor(IRPackageID)bool
    startupCode(irRustEmitter)(string,error)
    revalidate()error
}
func(s *preparedTypedIRStock) initializationActions()[]typedIRStockStartupAction{
    if s==nil{return nil}
    var actions []typedIRStockStartupAction
    if s.iterStartup!=nil{actions=append(actions,s.iterStartup)}
    if s.owner!=nil&&s.owner.ordinaryLog!=nil&&s.owner.ordinaryLog.plan!=nil&&s.owner.ordinaryLog.plan.mixed!=nil{
        log:=s.owner.ordinaryLog
        if s.flagBool==nil||s.syncStartup!=nil||s.owner.inheritedFile!=nil{return nil}
        if !log.ready&&!s.flagBool.ready{return actions}
        if !log.ready||!s.flagBool.ready||log.stock!=s||s.iterStartup==nil||log.actionOrder.nomination!=log.plan.mixed||len(log.actionOrder.actions)!=3||log.actionOrder.actions[0]!="iter"{return nil}
        for _,path:=range log.actionOrder.actions[1:]{switch path{case "flag":actions=append(actions,s.flagBool);case "log":actions=append(actions,log);default:return nil}}
        return actions
    }
    if s.owner!=nil&&s.owner.ordinaryLog!=nil&&s.owner.ordinaryLog.ready&&s.owner.ordinaryLog.stock==s{actions=append(actions,s.owner.ordinaryLog)}
    if s.owner!=nil&&s.owner.inheritedFile!=nil&&s.owner.inheritedFile.stock==s{actions=append(actions,s.owner.inheritedFile)}
    if s.flagBool!=nil&&s.flagBool.ready{actions=append(actions,s.flagBool)}
    if s.syncStartup!=nil{actions=append(actions,s.syncStartup)}
    return actions
}

// The represented sync caller owns a closed sole-importer profile.
// Flag's separately authenticated startup requires exactly iter then flag;
// neither proof authorizes a simultaneous independently prepared caller.
func(s *preparedTypedIRStock) checkIndependentSyncFlagStartup()error{
    if s!=nil&&s.flagBool!=nil&&s.syncStartup!=nil{return fmt.Errorf("combined represented sync and flag startup callers are outside the checked ordinary profiles")}
    return nil
}

// Several actual native providers can use the same selected stock
// source dependency. Merge only independently identical canonical
// owner/inventory receipts; a conflict is never a startup waiver.
func mergeTypedIRStockIterDependencies(groups ...[]typedIRStockIterDependency)([]typedIRStockIterDependency,error){
    byPath:=map[string]int{}
    var out []typedIRStockIterDependency
    for _,group:=range groups{
        for _,dep:=range group{
            if dep.owner==nil||dep.inventory==nil||dep.spec.path==""||dep.owner.Path()!=dep.spec.path{
                return nil,fmt.Errorf("missing actual stock iterator dependency receipt")
            }
            if j,exists:=byPath[dep.spec.path];exists{
                if !typedIRSameIterDependencies([]typedIRStockIterDependency{out[j]},[]typedIRStockIterDependency{dep}){
                    return nil,fmt.Errorf("different selected stock iterator dependency: %s",dep.spec.path)
                }
                continue
            }
            byPath[dep.spec.path]=len(out)
            out=append(out,dep)
        }
    }
    sort.Slice(out,func(i,j int)bool{return out[i].spec.path<out[j].spec.path})
    return out,nil
}

func prepareTypedIRStock(q *typedIRInterfacePlanner,b *typedIRInstanceBindings)(*preparedTypedIRStock,error){
    return prepareTypedIRStockWithStringIndexDiscovery(q,b,false)
}

// Only the ordinary dynamic-root loop may defer the final Index source census.
func prepareTypedIRStockWithStringIndexDiscovery(q *typedIRInterfacePlanner,b *typedIRInstanceBindings,discovery bool)(*preparedTypedIRStock,error){
    if q==nil||q.program==nil||q.inventoryPending||b==nil||b.Program!=q.program||b.Graph==nil||
        q.program.StockProfile==nil||len(q.program.Packages)==0||q.stock!=nil{
        return nil,fmt.Errorf("missing or repeated typed stock preparation for the actual concrete graph")
    }
    p:=q.program
    profile:=p.StockProfile
    s:=&preparedTypedIRStock{program:p,owner:q,bindings:b,profile:profile}
    var startupErr error
    s.runtimeTarget,startupErr=prepareTypedIRRuntimeTargetProvider(p,profile,b)
    if startupErr!=nil{return nil,startupErr}
    s.noopStartup,startupErr=prepareTypedIRStockNoopStartup(q,profile,typedIRStockOrdinaryNoopSpecs(q)...)
    if startupErr!=nil{return nil,startupErr}
    s.order,startupErr=prepareTypedIRStockOrder(q,b)
    if startupErr!=nil{return nil,startupErr}
    s.pushIter,startupErr=prepareTypedIRPushIter(s)
    if startupErr!=nil{return nil,startupErr}
    // Both uses of the same canonical selected slices package must
    // authenticate the same physical source inventory, never replace it.
    slicesSpec,ok:=typedIRPushIterSpec("slices")
    if !ok{return nil,fmt.Errorf("missing actual selected slices source spec")}
    s.sorts,startupErr=prepareTypedIRSlicesSortProvider(s,slicesSpec)
    if startupErr!=nil{return nil,startupErr}
    deps,startupErr:=mergeTypedIRStockIterDependencies(s.pushIter.iterDependencies(),s.sorts.iterDependencies())
    if startupErr!=nil{return nil,startupErr}
    // The actual private iter allocation action is independent of
    // native call ownership. The provider plans lend only authenticated
    // selected physical dependency edges from their own actual sites.
    s.iterStartup,startupErr=prepareTypedIRIterStartup(s,deps)
    if startupErr!=nil{return nil,startupErr}
    s.sortInts,startupErr=prepareTypedIRStockSortInts(s)
    if startupErr!=nil{return nil,startupErr}
    if s.pushIter.used()||s.sorts.used(){
        if s.iterStartup==nil{return nil,fmt.Errorf("missing actual stock iterator startup action")}
        uses:=append(s.pushIter.directUses(),s.sorts.directUses()...)
        for _,use:=range uses{
            if !s.iterStartup.dueFor(use.pkg){
                return nil,fmt.Errorf("stock provider source lacks its actual iter initialization boundary")
            }
            if err:=q.recordStandardUse(use.pkg,use.symbol);err!=nil{return nil,err}
        }
    }
    // Existing checked provider APIs, prepared once for this q after
    // lowering all currently reachable concrete bodies. If the dynamic
    // root pass adds bodies the loader creates a new q and transaction.
    if err:=q.prepareStandardEndian(profile,b);err!=nil{return nil,err}
    if err:=q.prepareNativeStringReader(b);err!=nil{return nil,err}
    s.stringIndex,startupErr=prepareTypedIRStringIndexProvider(q,b,discovery)
    if startupErr!=nil{return nil,startupErr}
    s.pathJoin,startupErr=prepareTypedIRPathJoinProvider(q,b)
    if startupErr!=nil{return nil,startupErr}
    s.stringBuilder,startupErr=prepareTypedIRLocalStringBuilder(s)
    if startupErr!=nil{return nil,startupErr}
    s.scanner,startupErr=prepareTypedIRLocalScanner(s)
    if startupErr!=nil{return nil,startupErr}
    var err error
    q.nativeNumError,err=s.prepareNumErrors();if err!=nil{return nil,err}
    var bitsProfile *typedIRBitsSourceProfile
    var bytesProfile *typedIRBytesSourceProfile
    directBits,directBytes:=false,false
    for _,pkg:=range p.Packages[1:] {
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual source package in stock preparation")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if p.StockPaths[dep.Path()]&&p.packageIDs[dep]==0{
                switch dep.Path(){case "math/bits":directBits=true;case "bytes":directBytes=true}
            }
        }
    }
    if directBits{
        metadata,ok:=profile.packages["math/bits"]
        if !ok{return nil,fmt.Errorf("missing selected math/bits metadata")}
        var err error
        bitsProfile,err=authenticateTypedIRBitsSource(profile.GoVersion,profile.GoRoot,metadata)
        if err!=nil{return nil,err}
    }
    s.atomics,err=prepareTypedIRAtomicUint64Provider(p,profile,b);if err!=nil{return nil,err}
    s.waitGroup,err=prepareTypedIRWaitGroup(s);if err!=nil{return nil,err}
    s.syncStartup,err=prepareTypedIRSyncStartup(s);if err!=nil{return nil,err}
    s.bits,err=prepareTypedIRBitsProvider(p,bitsProfile);if err!=nil{return nil,err}
    s.mathPure,err=prepareTypedIRMathPureProvider(p,profile);if err!=nil{return nil,err}
    s.unicodePure,err=prepareTypedIRUnicodeProvider(s);if err!=nil{return nil,err}
    if directBytes{
        bytesProfile,err=authenticateTypedIRBytesSource(profile);if err!=nil{return nil,err}
    }
    s.bytesProvider,err=prepareTypedIRBytesProviderWithBuffer(p,bytesProfile,b);if err!=nil{return nil,err}
    // The two actual binary varint free functions have their own
    // direct-site proof. Endian methods retain their existing owner.
    s.varints,err=prepareTypedIRVarintProvider(p,profile);if err!=nil{return nil,err}
    s.slices,err=q.prepareStandardSlices(profile.GoRoot,profile.GoVersion);if err!=nil{return nil,err}
    s.utf8,err=prepareTypedIRUTF8Provider(s);if err!=nil{return nil,err}
    // Bind every claimed native function or method use to the very same
    // checked external instance. The providers still own their precise
    // operation-specific receiver/signature/operand checks.
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks[1:]{
            for index,i:=range block.Instrs{
                if err=s.bindDeferredFmt(f,i);err!=nil{return nil,err}
                if origin,_:=s.sortInts.operation(s.sortInts.symbol(i.Symbol));origin!=nil{
                    switch i.Op{
                    case IRCall:
                        if _,err=s.sortInts.checkSite(f,block.ID,index);err!=nil{return nil,err}
                    case IRFuncRef:
                        if _,err=s.sortInts.checkReference(f,block.ID,index);err!=nil{return nil,err}
                    default:return nil,irUnsupported(i.Span,"different actual stock ordered sort operation kind")
                    }
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.sortInts.sliceOrigin!=nil&&s.sortInts.symbol(i.Symbol)==s.sortInts.sliceOrigin{
                    if _,err=typedIRStockSortSliceSite(s,f,block.ID,index,s.sortInts.sliceOrigin);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if origin:=s.sortInts.interfaceCallOrigin(s.sortInts.symbol(i.Symbol));origin!=nil{
                    if _,err=typedIRStockSortInterfaceSite(s,f,block.ID,index,origin);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.sortInts.searchOrigin!=nil&&s.sortInts.symbol(i.Symbol)==s.sortInts.searchOrigin{
                    if _,err=typedIRStockSearchSite(s.bindings,f,block.ID,index,s.sortInts.searchOrigin);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.runtimeTarget!=nil&&s.runtimeTarget.schedulerSymbol(i.Symbol){
                    if err=s.runtimeTarget.checkSchedulerCall(f,i);err!=nil{return nil,err}
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.waitGroup!=nil&&i.Op==IRMethodRef{
                    site,ok:=s.waitGroup.sites[typedIRRecoverSite{owner:f,block:block.ID,index:index}]
                    if ok&&(site.kind=="Add"||site.kind=="Done"||site.kind=="Wait"){
                        if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
                if s.atomics!=nil&&s.atomics.usedBy[f][i.Symbol]{
                    obj:=s.atomics.symbol(i.Symbol)
                    source:=p.SourcePackage(f.Package)
                    if obj==nil||source==nil||!s.atomics.ownsStandardImport(source.Type,obj.Pkg()){
                        return nil,irUnsupported(i.Span,"missing prepared canonical sequential atomic import owner")
                    }
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                endian,err:=typedIREndianPlanSite(p,b,f,i);if err!=nil{return nil,err}
                if endian!=nil{
                    s.endianUsed=true
                    if endian.method!=nil{if err=s.checkExternalInstance(i);err!=nil{return nil,err}}
                }
                reader,err:=q.stringReaderSite(b,f,i);if err!=nil{return nil,err}
                if reader!=nil{if err=s.checkExternalInstance(i);err!=nil{return nil,err}}
                if (i.Op==IRCall||i.Op==IRFuncRef)&&s.slices!=nil&&s.slices.usedBy[f][i.Symbol]{
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                }
                if handled,err:=seededRandNativePlan(q,f,i);err!=nil{return nil,err}else if handled{
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    s.randUsed=true
                }
                if s.bytesProvider!=nil&&s.bytesProvider.stock!=nil{
                    obj:=s.bytesProvider.symbol(i.Symbol)
                    if obj!=nil&&obj.Pkg()==s.bytesProvider.stock{
                        source:=p.SourcePackage(f.Package)
                        if source==nil||!s.bytesProvider.ownsStandardImport(source.Type,obj.Pkg()){
                            return nil,irUnsupported(i.Span,"missing prepared canonical bytes comparison import owner")
                        }
                        if s.bytesProvider.buffer.method(obj){
                            if _,err=s.bytesProvider.buffer.checkedMethod(f,i);err!=nil{return nil,err}
                        }else if s.bytesProvider.trimSpace!=nil&&obj==s.bytesProvider.trimSpace.origin{
                            if err=s.bytesProvider.trimSpace.checkCall(f,i);err!=nil{return nil,err}
                        }else if _,err=s.bytesProvider.checkCall(f,i);err!=nil{return nil,err}
                        if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
                if s.stringBuilder!=nil&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&s.stringBuilder.method(p.Symbols[i.Symbol].Object){
                    if i.Op!=IRMethodRef{return nil,irUnsupported(i.Span,"different actual local strings.Builder method reference")}
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.scanner!=nil&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&s.scanner.matches(p.Symbols[i.Symbol].Object){
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.pathJoin!=nil&&s.pathJoin.matchesSymbol(i.Symbol){
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.stringIndex!=nil&&s.stringIndex.matchesSymbol(i.Symbol){
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.varints!=nil&&s.varints.matchesSymbol(i.Symbol){
                    obj:=s.varints.symbol(i.Symbol)
                    source:=p.SourcePackage(f.Package)
                    if obj==nil||source==nil||!s.varints.ownsStandardImport(source.Type,obj.Pkg()){
                        return nil,irUnsupported(i.Span,"missing prepared canonical binary varint import owner")
                    }
                    if _,err=s.varints.checkCall(f,block.ID,index,i);err!=nil{return nil,err}
                    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                    if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                }
                if s.bits!=nil&&s.bits.stock!=nil{
                    obj:=s.bits.symbol(i.Symbol)
                    if obj!=nil&&obj.Pkg()==s.bits.stock{
                        source:=p.SourcePackage(f.Package)
                        if source==nil||!s.bits.ownsStandardImport(source.Type,obj.Pkg()){
                            return nil,irUnsupported(i.Span,"missing prepared canonical math/bits import owner")
                        }
                        if _,err=s.bits.checkCall(f,i);err!=nil{return nil,err}
                        if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                        // The complete stock source and actual call were
                        // checked by the bits owner above. Merge that one
                        // actual import into the common q startup ledger.
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
                if s.unicodePure!=nil{
                    obj:=s.unicodePure.symbol(p,i.Symbol)
                    if obj!=nil&&obj.Pkg()==s.unicodePure.stock{
                        source:=p.SourcePackage(f.Package)
                        if source==nil||!s.unicodePure.owns(source.Type,obj.Pkg()){return nil,irUnsupported(i.Span,"missing prepared canonical Unicode scalar owner")}
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
                if s.mathPure!=nil&&s.mathPure.stock!=nil{
                    obj:=s.mathPure.symbol(i.Symbol)
                    if obj!=nil&&obj.Pkg()==s.mathPure.stock{
                        source:=p.SourcePackage(f.Package)
                        if source==nil||!s.mathPure.ownsStandardImport(source.Type,obj.Pkg()){
                            return nil,irUnsupported(i.Span,"missing prepared canonical pure math source/effect owner")
                        }
                        if _,err=s.mathPure.checkCall(f,i);err!=nil{return nil,err}
                        if err=s.checkExternalInstance(i);err!=nil{return nil,err}
                        if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                }
            }
        }
    }
    if err=s.finishDeferredFmt();err!=nil{return nil,err}
    if s.randUsed{
        if !seededRandRuntimeNeeded(q){return nil,fmt.Errorf("seeded rand lacks its prepared import owner")}
        if err:=authenticateTypedIRSeededRandStartup(profile);err!=nil{return nil,err}
    }
    s.ioStartup,err=prepareTypedIRStockIOStartup(q,profile)
    if err!=nil{return nil,err}
    // The earlier typed formatter prepass owns directive and wrap
    // selection. Bind exactly those actual canonical sites to this
    // same selected stock graph and physical production inventory.
    s.errorWrapping,err=prepareTypedIRErrorWrapping(s)
    if err!=nil{return nil,err}
    s.flagBool,err=prepareTypedIRFlagBoolProvider(s)
    if err!=nil{return nil,err}
    if err=s.checkIndependentSyncFlagStartup();err!=nil{return nil,err}
    s.processExit,err=prepareTypedIRProcessExit(s)
    if err!=nil{return nil,err}
    if err=q.inheritedFile.sealStartup(s);err!=nil{return nil,err}
    if err=q.nativeReturned.revalidate(s);err!=nil{return nil,err}
    q.stock=s
    if err=s.errorWrapping.sealOrdinaryImmutableErrorWraps(s);err!=nil{q.stock=nil;return nil,err}
    if q.ordinaryLog!=nil&&q.ordinaryLog.plan!=nil&&q.ordinaryLog.plan.mixed!=nil{
        if err=finalizeTypedIRFlagLogPair(s);err!=nil{q.stock=nil;return nil,err}
    }else{
        if s.flagBool!=nil{if err=s.flagBool.finalize(s);err!=nil{q.stock=nil;return nil,err}}
        if q.ordinaryLog!=nil{if err=q.ordinaryLog.finalize(s);err!=nil{q.stock=nil;return nil,err}}
    }
    return s,nil
}

func(s *preparedTypedIRStock) checkExternalInstance(i IRInstr)error{
    return checkTypedIRStockExternalInstance(s.program,s.bindings,i)
}
func checkTypedIRStockExternalInstance(p *IRProgram,b *typedIRInstanceBindings,i IRInstr)error{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||b.functions[i.Instance]!=i.Symbol{
        return irUnsupported(i.Span,"native stock operation lacks its actual bound graph instance")
    }
    row:=p.Symbols[i.Symbol]
    fn,_:=row.Object.(*types.Func)
    instance:=b.Graph.Instance(i.Instance)
    if fn==nil||instance==nil||instance.Signature==nil||!instance.External||!row.External||instance.Origin!=fn.Origin()||
        row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||
        !types.Identical(instance.Signature,p.Types[row.Type].Go){
        return irUnsupported(i.Span,"native stock operation differs from the checked graph identity")
    }
    return nil
}

func(s *preparedTypedIRStock) matches(p *IRProgram,q *typedIRInterfacePlanner)bool{
    return s!=nil&&p!=nil&&q!=nil&&s.program==p&&s.owner==q&&q.program==p&&q.stock==s&&
        s.profile!=nil&&p.StockProfile==s.profile&&s.bindings!=nil&&s.bindings.Program==p&&s.bindings.Graph!=nil
}

// Native calls and first-class refs that are actually owned by a provider
// use the same final q transaction as preparation. A selected provider's
// rejection is a hard diagnostic, not a fallback to another renderer.
func(e irRustEmitter) stockInstruction(i IRInstr)(string,bool,error){
    if e.interfaces==nil||e.interfaces.stock==nil{return "",false,nil}
    s:=e.interfaces.stock
    if !s.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different prepared stock provider graph")}
    if code,handled,err:=s.owner.inheritedFile.instruction(e,i);handled||err!=nil{return code,handled,err}
    if s.runtimeTarget!=nil{
        if code,handled,err:=s.runtimeTarget.schedulerInstruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.order!=nil{if code,handled,err:=s.order.instruction(e,i);handled||err!=nil{return code,handled,err}}
    if s.pushIter!=nil&&s.pushIter.used(){
        if s.iterStartup==nil{return "",true,fmt.Errorf("missing prepared push iterator startup action")}
        if code,handled,err:=s.pushIter.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.sorts!=nil&&s.sorts.used(){
        if s.iterStartup==nil{return "",true,fmt.Errorf("missing prepared SortFunc startup action")}
        if code,handled,err:=s.sorts.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.sortInts!=nil{
        if code,handled,err:=s.sortInts.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.waitGroup!=nil{
        if code,handled,err:=s.waitGroup.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.atomics!=nil{
        if code,handled,err:=s.atomics.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    for _,lower:=range []func(IRInstr)(string,bool,error){
        // Native Rand storage guards also run on non-call instructions
        // before generic memory can materialize an opaque private value.
        e.seededRandInstruction,e.standardEndianInstruction,e.stringReaderInstruction,e.numErrorInstruction,
    }{
        if code,handled,err:=lower(i);handled||err!=nil{return code,handled,err}
    }
    if s.bits!=nil{
        if code,handled,err:=s.bits.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.mathPure!=nil{
        if code,handled,err:=s.mathPure.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.unicodePure!=nil{
        if code,handled,err:=s.unicodePure.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.bytesProvider!=nil{
        if code,handled,err:=s.bytesProvider.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.stringBuilder!=nil&&i.Symbol!=0&&int(i.Symbol)<len(e.p.Symbols)&&s.stringBuilder.method(e.p.Symbols[i.Symbol].Object){
        if i.Op!=IRMethodRef{return "",true,irUnsupported(i.Span,"different actual local strings.Builder method reference")}
        code,err:=s.stringBuilder.instruction(e,i);return code,true,err
    }
    if s.scanner!=nil&&i.Symbol!=0&&int(i.Symbol)<len(e.p.Symbols)&&s.scanner.matches(e.p.Symbols[i.Symbol].Object){
        code,err:=s.scanner.instruction(e,i);return code,true,err
    }
    if s.pathJoin!=nil{
        if code,handled,err:=s.pathJoin.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.stringIndex!=nil{
        if code,handled,err:=s.stringIndex.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.varints!=nil{
        if code,handled,err:=s.varints.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.slices!=nil{
        if code,handled,err:=s.slices.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.utf8!=nil{
        if code,handled,err:=s.utf8.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if s.flagBool!=nil{
        if code,handled,err:=s.flagBool.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    if code,handled,err:=s.owner.ordinaryLog.instruction(e,i);handled||err!=nil{return code,handled,err}
    if s.processExit!=nil{
        if code,handled,err:=s.processExit.instruction(e,i);handled||err!=nil{return code,handled,err}
    }
    return "",false,nil
}

// Materialize only modules actually owned by the final checked provider
// transaction. Each output is a fixed native module path; never overwrite
// another module or a translated Go counterpart. Endian and bits are
// inline Rust primitives and require no generated runtime module. The
// bytes comparison and binary varint providers are also inline, with
// their own exact selected-source rechecks.
func(s *preparedTypedIRStock) appendAssets(p *IRProgram,q *typedIRInterfacePlanner,root *strings.Builder,out map[string][]byte)error{
    if !s.matches(p,q){return fmt.Errorf("stock runtime assets have different prepared owner")}
    if err:=s.checkIndependentSyncFlagStartup();err!=nil{return err}
    if err:=q.inheritedFile.appendAssets(irRustEmitter{p:p,interfaces:q},root,out);err!=nil{return err}
    // Recheck any indexed PutUvarint frames once at the final actual
    // stock emission boundary, not by scanning once per call site.
    if s.varints!=nil{if err:=s.varints.recheckPutIndexes();err!=nil{return err}}
    if err:=q.nativeReturned.revalidate(s);err!=nil{return err}
    if s.runtimeTarget==nil{return fmt.Errorf("missing actual runtime target constant receipt")}
    if err:=s.runtimeTarget.revalidate(p,s.profile);err!=nil{return err}
    if err:=s.atomics.revalidateInt32Plan();err!=nil{return err}
    if err:=s.waitGroup.revalidate(s);err!=nil{return err}
    if s.errorWrapping==nil{return fmt.Errorf("missing actual error wrapping receipt")}
    if err:=s.errorWrapping.revalidate(s);err!=nil{return err}
    if s.processExit!=nil{
        receipt,err:=s.processExit.receipt(s);if err!=nil{return err}
        path:="go2rust-stock-process-exit.json"
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate ordinary process-exit receipt")}
        out[path]=receipt
        if err:=s.processExit.appendArgsAsset(s,root,out);err!=nil{return err}
        if s.processExit.streams!=nil{
            if !s.processExit.streams.prepared(s){return fmt.Errorf("different prepared inherited stream asset owner")}
            path:="src/go_process_stream.rs";if _,exists:=out[path];exists{return fmt.Errorf("duplicate inherited stream runtime asset")}
            root.WriteString("mod go_process_stream;\n");out[path]=[]byte(typedIRProcessStreamRuntime)
        }
    }
    if s.flagBool!=nil{if err:=s.flagBool.appendAssets(s,root,out);err!=nil{return err}}
    if err:=q.ordinaryLog.appendAssets(p,q,root,out);err!=nil{return err}
    noopReceipt,err:=s.noopStartup.finalReceipt(p,q);if err!=nil{return err}
    if len(noopReceipt)!=0{
        path:="go2rust-stock-noop-init.json"
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate stock no-work startup receipt")}
        out[path]=noopReceipt
    }
    if s.order!=nil{if err:=s.order.recheck();err!=nil{return err}}
    if err:=s.sortInts.revalidate(s);err!=nil{return err}
    if s.iterStartup!=nil{
        if err:=s.iterStartup.revalidate();err!=nil{return err}
        if err:=s.iterStartup.appendAssets(irRustEmitter{p:p,interfaces:q},root,out);err!=nil{return err}
    }
    ioNow,err:=prepareTypedIRStockIOStartup(q,s.profile)
    if err!=nil{return err}
    if !s.ioStartup.same(ioNow){return fmt.Errorf("different final prepared io startup inventory")}
    add:=func(module string,body []byte)error{
        path:="src/"+module+".rs"
        if len(body)==0{return fmt.Errorf("empty prepared native module %s",module)}
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate prepared native module %s",path)}
        fmt.Fprintf(root,"mod %s;\n",module);out[path]=body
        return nil
    }
    if s.waitGroup!=nil{
        if s.syncStartup==nil{return fmt.Errorf("missing represented sync startup action")}
        if err:=s.syncStartup.revalidate();err!=nil{return err}
        if err:=add("go_sync_startup",typedIRSyncStartupRust);err!=nil{return err}
    }else if s.syncStartup!=nil{return fmt.Errorf("unowned represented sync startup action")}
    if s.utf8!=nil{
        body,err:=s.utf8.asset();if err!=nil{return err}
        if err=add("go_native_utf8_string",body);err!=nil{return err}
    }
    if s.pushIter!=nil&&s.pushIter.used(){
        if s.iterStartup==nil{return fmt.Errorf("missing final push iterator startup action")}
        body,err:=s.pushIter.runtimeAsset(s);if err!=nil{return err}
        if err:=add("go_push_iter",body);err!=nil{return err}
    }
    var sliceSortBody []byte
    if s.sorts!=nil&&s.sorts.used(){
        if s.iterStartup==nil{return fmt.Errorf("missing final SortFunc startup action")}
        body,err:=s.sorts.assets(s,out["LICENSE-Go"]);if err!=nil{return err}
        sliceSortBody=body
    }
    if s.sortInts.needsFloat64Kernel(){
        if s.iterStartup==nil||!bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){
            return fmt.Errorf("missing final Float64s startup or shared Go license")
        }
        if len(sliceSortBody)!=0&&!bytes.Equal(sliceSortBody,typedIRSlicesSortRuntime){return fmt.Errorf("different shared ordered sort runtime")}
        sliceSortBody=typedIRSlicesSortRuntime
    }
    if len(sliceSortBody)!=0{if err:=add("go_slices_sort",sliceSortBody);err!=nil{return err}}
    if s.sortInts!=nil&&(s.sortInts.needsUnstableInterface()||len(s.sortInts.sliceSites)!=0){
        if s.iterStartup==nil||!bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){return fmt.Errorf("missing final Sort interface startup or shared Go license")}
        if err:=add("go_sort_interface",typedIRStockSortInterfaceRuntime);err!=nil{return err}
    }
    if s.sortInts!=nil&&s.sortInts.needsStableInterface(){
        if s.iterStartup==nil||!bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){return fmt.Errorf("missing final Stable interface startup or shared Go license")}
        if err:=add("go_sort_stable_interface",typedIRStockSortStableRuntime);err!=nil{return err}
    }
    if q.nativeNumError!=nil{
        if err:=q.nativeNumError.revalidate();err!=nil{return err}
        if q.nativeNumError.usesQuoteASCII(){
            if err:=add("go_strconv_quote_ascii",typedIRQuoteASCIIRust);err!=nil{return err}
        }
        if q.nativeNumError.box!=nil{
            if err:=add("go_parse_uint_core",typedIRParseUintCoreRust);err!=nil{return err}
        }
        if len(q.nativeNumError.parseFloatSites)!=0{
            if q.nativeNumError.box==nil||!bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){return fmt.Errorf("different ParseFloat runtime carrier or Go license")}
            if err:=add("go_parse_float_core",typedIRParseFloatCoreRust);err!=nil{return err}
        }
        if q.nativeNumError.radixUsed{
            if err:=add("go_format_radix_core",typedIRFormatRadixCoreRust);err!=nil{return err}
        }
    }
    if s.atomics!=nil{
        if err:=s.atomics.recheckSource();err!=nil{return err}
    }
    if s.endianUsed{
        if err:=typedIREndianStockProfile(s.profile);err!=nil{return err}
    }
    if s.bits!=nil&&len(s.bits.owners)!=0{
        metadata,ok:=s.profile.packages["math/bits"]
        if !ok{return fmt.Errorf("missing prepared math/bits metadata")}
        current,err:=authenticateTypedIRBitsSource(s.profile.GoVersion,s.profile.GoRoot,metadata)
        if err!=nil{return err}
        if s.bits.profile==nil||current.dir!=s.bits.profile.dir{return fmt.Errorf("different prepared math/bits stock root")}
    }
    if s.mathPure!=nil{
        if err:=s.mathPure.revalidate();err!=nil{return err}
    }
    if s.unicodePure!=nil{
        if err:=s.unicodePure.revalidate(s);err!=nil{return err}
        if err:=add("go_unicode_classify",s.unicodePure.receipt.asset());err!=nil{return err}
    }
    if s.bytesProvider!=nil&&len(s.bytesProvider.owners)!=0{
        current,err:=authenticateTypedIRBytesSource(s.profile)
        if err!=nil{return err}
        previous:=s.bytesProvider.profile
        if previous==nil||current.root!=previous.root||current.dir!=previous.dir||current.bytealgDir!=previous.bytealgDir{
            return fmt.Errorf("different prepared bytes/bytealg source owner")
        }
        if s.bytesProvider.trimSpace!=nil{if err:=s.bytesProvider.trimSpace.revalidate(s.bytesProvider);err!=nil{return err}}
    }
    if s.stringBuilder!=nil{if err:=s.stringBuilder.recheckStartup();err!=nil{return err}}
    if s.scanner!=nil{if err:=s.scanner.recheckStartup();err!=nil{return err}}
    if s.pathJoin!=nil{if err:=s.pathJoin.revalidate();err!=nil{return err}}
    if s.stringIndex!=nil{
        if err:=s.stringIndex.revalidate();err!=nil{return err}
        if s.stringIndex.equalFold!=nil||s.stringIndex.toLower!=nil{
            body,err:=s.stringIndex.caseAsset();if err!=nil{return err}
            if err:=add("go_native_string_case",body);err!=nil{return err}
        }
    }
    if s.varints!=nil&&len(s.varints.owners)!=0{
        current,err:=authenticateTypedIRVarintSource(s.profile)
        if err!=nil{return err}
        previous:=s.varints.profile
        if previous==nil||current.root!=previous.root||current.dir!=previous.dir{
            return fmt.Errorf("different prepared binary varint source owner")
        }
    }
    if q.nativeStringReaderRuntimeNeeded(){
        body,err:=q.nativeStringReaderRuntimeAssets(s.profile);if err!=nil{return err}
        if err=add("go_native_string_reader",body);err!=nil{return err}
    }
    if s.randUsed{
        if !seededRandRuntimeNeeded(q){return fmt.Errorf("different final seeded rand provider owner")}
        if err:=authenticateTypedIRSeededRandStartup(s.profile);err!=nil{return err}
        runtime,receipt,err:=typedIRSeededRandAssets(s.profile.GoVersion,s.profile.GoRoot,s.profile.GoOS,s.profile.GoArch)
        if err!=nil{return err}
        if err=add("go_seeded_rand",runtime);err!=nil{return err}
        path:="go2rust-seeded-rand-profile.json"
        if len(receipt)==0{return fmt.Errorf("empty actual seeded rand source profile")}
        if _,exists:=out[path];exists{return fmt.Errorf("duplicate seeded rand source profile")}
        out[path]=receipt
    }
    if s.slices!=nil&&s.slices.used(){
        if err:=typedIRPinSlicesEqualSource(s.profile.GoRoot,s.profile.GoVersion);err!=nil{return err}
        // Both providers use the exact canonical Go license; retain the
        // existing one copy from the shared compiler emission.
        if !bytes.Equal(out["LICENSE-Go"],typedIRSlicesEqualLicense){return fmt.Errorf("different shared Go license for native slices equality")}
        if err:=add("go_slices_equal",typedIRSlicesEqualRuntime);err!=nil{return err}
    }
    return nil
}
