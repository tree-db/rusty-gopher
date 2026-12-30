package compiler

import (
    _ "embed"
    "fmt"
    "go/token"
    "go/types"
)

//go:embed runtime/go_shared_memory.rs
var typedIRSharedMemoryRuntime string

//go:embed runtime/go_shared_memory_compat.rs
var typedIRSharedMemoryCompatRuntime string

//go:embed runtime/go_shared_memory_channel_compat.rs
var typedIRSharedMemoryChannelCompatRuntime string

//go:embed runtime/go_shared_empty_interface.rs
var typedIRSharedEmptyInterfaceRuntime string

// One coherent entered ordinary program carrier; never a per-call copy or
// a permission inferred from a source name. The proof is renderer-local,
// and the legacy local Rc carrier remains the default for other programs.
type typedIRSharedPointerPlan struct {
    program *IRProgram
    values map[IRTypeID]bool
    emptyInterface bool
    pointerLiteral bool // exact stable pointer capture, not finite empty-interface authority
    workerGlobals *typedIRWorkerGlobals
    equal *typedIRSharedEqualPlan
    parentMaps *typedIRParentMaps
    parentCalls *typedIRParentCalls
    region *typedIRParentRegion
    spawned map[IRSymbolID]*IRFunction
    interfaceSites map[typedIRSharedInterfaceSite]typedIRSharedInterfaceBinding
    selectSites map[typedIRSharedInterfaceSite]typedIRSharedSelectBinding
}

func typedIRContainsPointer(t types.Type, seen map[types.Type]bool) bool {
    if t==nil || seen[t] { return false }
    seen[t]=true
    switch x:=t.Underlying().(type) {
    case *types.Pointer: return true
    case *types.Array: return typedIRContainsPointer(x.Elem(),seen)
    case *types.Chan: return typedIRContainsPointer(x.Elem(),seen)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++ { if typedIRContainsPointer(x.Field(j).Type(),seen) { return true } }
    }
    return false
}

func typedIRSharedPointerValue(t types.Type, sizes types.Sizes, active map[types.Type]bool, storage bool) bool {
    return typedIRSharedCarrierValue(t,sizes,active,storage,false)
}

func typedIRSharedCarrierValue(t types.Type, sizes types.Sizes, active map[types.Type]bool, storage, empty bool) bool {
    if t==nil || active[t] || sizes==nil { return false }
    active[t]=true
    defer delete(active,t)
    switch x:=t.Underlying().(type) {
    case *types.Basic:
        if x.Kind()==types.UntypedNil { return empty&&!storage }
        if x.Kind()==types.UnsafePointer || x.Kind()==types.Uintptr { return false }
        if storage && x.Info()&types.IsUntyped!=0 { return false }
        return x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
    case *types.Array:
        return typedIRSharedCarrierValue(x.Elem(),sizes,active,true,empty)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++ { if !typedIRSharedCarrierValue(x.Field(j).Type(),sizes,active,true,empty) { return false } }
        return true
    case *types.Pointer:
        if !typedIRSharedCarrierValue(x.Elem(),sizes,active,true,empty) { return false }
        layout,concrete:=concreteGoMemoryLayout(x.Elem(),sizes)
        return concrete && layout.Width>0
    case *types.Chan:
        return typedIRSharedCarrierValue(x.Elem(),sizes,active,true,empty)
    case *types.Interface:
        return empty&&typedIRSharedEmptyInterface(t)
    case *types.Tuple:
        if storage { return false }
        for j:=0;j<x.Len();j++ { if !typedIRSharedCarrierValue(x.At(j).Type(),sizes,active,false,empty) { return false } }
        return true
    }
    return false
}

func prepareTypedIRSharedPointers(p *IRProgram, q *typedIRInterfacePlanner) (*typedIRSharedPointerPlan,error) {
    if p==nil { return nil,nil }
    // Activate only when the actual sampled direct thread argument needs
    // a pointer carrier. Ordinary local pointers and local channels
    // remain on the current local Rc pathway.
    var trigger *IRInstr
    empty:=false
    for _, f:=range p.Functions {
        if f==nil { continue }
        for _,block:=range f.Blocks {
            for j:=range block.Instrs {
                i:=&block.Instrs[j]
                if i.Op!=IRGo&&i.Op!=IRGoClosure { continue }
                for n,v:=range i.Inputs {
                    // Only the complete finalized local WaitGroup
                    // receipt owns this exact sampled Arc launch input.
                    // Every other pointer still activates the ordinary
                    // shared-pointer proof with its opaque-import fence.
                    if q!=nil&&q.stock!=nil&&q.stock.matches(p,q)&&q.stock.waitGroup.localSpawnInput(p,f,block.ID,j,n,*i){continue}
                    if v==0 || int(v)>=len(f.Values) { continue }
                    id:=f.Values[v].Type
                    if id==0||int(id)>=len(p.Types){continue}
                    t:=p.Types[id].Go
                    hasEmpty:=typedIRContainsSharedInterface(t,map[types.Type]bool{})
                    stableLiteral:=i.Op==IRGoClosure&&n<i.Index&&typedIRStablePointerRecord(t)!=nil
                    if hasEmpty || stableLiteral || (i.Op==IRGo&&typedIRContainsPointer(t,map[types.Type]bool{})) {
                        if trigger==nil{hit:=*i;trigger=&hit}
                        empty=empty||hasEmpty
                    }
                }
            }
        }
    }
    if trigger==nil { return nil,nil }
    fail:=func(detail string)(*typedIRSharedPointerPlan,error){return nil,irUnsupported(trigger.Span,"shared pointer worker requires closed ordinary generated storage: %s",detail)}
    if !typedIRChannelOrdinaryOwnership(p) || p.Entry==0 || p.Function(p.Entry)==nil || p.IntBits!=64 || p.GoSizes==nil ||
        p.StockProfile==nil || p.StockProfile.GoOS!="linux" || p.StockProfile.GoArch!="amd64" ||
        p.StockProfile.GoVersion!="go1.26.3" || p.StockProfile.GoFlags!="" || p.StockProfile.GoAMD64!="v1" || p.StockProfile.GoExperiment!="" || len(p.TestRoots)!=0 || p.TestingPackage!=nil || p.TestingType!=nil ||
        p.archiveSource!=nil || p.manualPlan!=nil || p.ownedV7!=nil || p.manualOrdinaryResources!=nil ||
        p.manualResourcePlan!=nil || p.manualUnsafeRegions!=nil || p.manualLocalResourcePlan!=nil ||
        p.manualLocalResourceSource!=nil || len(p.manualBodies)!=0 || len(p.manualInitializers)!=0 || len(p.manualInitializerOwners)!=0 ||
        p.externalPlan!=nil || p.externalValueStartup!=nil || p.externalValueEmission!=nil ||
        p.externalManualProvider!=nil || len(p.externalManualEmissions)!=0 ||
        p.dependencyCapsuleInput!=nil || p.dependencyCapsuleProgram!=nil ||
        p.localSourceDisposition!=nil || p.selectedSourceDispositions!=nil || p.selectedSourceUse!=nil ||
        p.privateInitializerPartition!=nil || p.selectedSubsetUse!=nil || p.selectedSubsetEndian!=nil ||
        p.privateBoundedValueAppend!=nil || p.privateBoundedValueAppendPhases!=nil || p.boundedSpreadAppend!=nil {
        return fail("unsupported source/effect profile")
    }
    if len(p.Packages)<2 { return fail("missing checked source owners") }
    owners:=map[*types.Package]bool{}
    for _,owner:=range p.Packages[1:] {
        if owner.Source==nil || owner.Source.Type==nil || !owner.Source.Type.Complete() || owners[owner.Source.Type] {
            return fail("incomplete checked source owner")
        }
        owners[owner.Source.Type]=true
    }
    for owner:=range owners {
        for _,imp:=range owner.Imports() { if !owners[imp] { return fail("opaque import") } }
    }
    // Prove each alternative end to end. A legacy numeric snapshot
    // certifies only its globals, not the rest of the carrier. Its
    // complete valid result remains the first preference. A failed
    // alternative cannot donate ownership to the separately validated
    // unified region and its independently checked snapshot plan.
    region:=prepareTypedIRParentRegion(p,q,empty)
    if empty {
        calls:=prepareTypedIRParentCalls(p,q)
        maps:=prepareTypedIRParentMapsWithCalls(p,q,calls)
        globals,ok:=prepareTypedIRWorkerGlobalsWithCalls(p,q,maps,calls)
        if ok {
            legacyRegion:=region
            if region.globalScope()&&len(region.census.roots)!=0{legacyRegion=nil}
            plan,err:=validateTypedIRSharedCarrier(p,q,empty,globals,maps,calls,legacyRegion,owners,fail)
            if err==nil||legacyRegion==region{return plan,err}
            if g,ok:=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,region);ok{
                if alternative,altErr:=validateTypedIRSharedCarrier(p,q,empty,g,nil,nil,region,owners,fail);altErr==nil{return alternative,nil}
            }
            return nil,err
        }
        if !region.globalScope(){return fail("global or external variable storage")}
        globals,ok=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,region)
        if !ok{return fail("global or external variable storage")}
        return validateTypedIRSharedCarrier(p,q,empty,globals,nil,nil,region,owners,fail)
    }
    var globals *typedIRWorkerGlobals
    if region.globalScope(){
        var ok bool
        globals,ok=prepareTypedIRWorkerGlobalsWithRegion(p,q,nil,nil,region)
        if !ok{return fail("global or external variable storage")}
    }else{
        for _,sym:=range p.Symbols[1:] { if sym.Kind==IRSymbolVar && (sym.Global||sym.External) { return fail("global or external variable storage") } }
    }
    return validateTypedIRSharedCarrier(p,q,empty,globals,nil,nil,region,owners,fail)
}

// Validate a complete isolated carrier candidate. No successful partial
// candidate may widen another candidate's slots, descriptors or sites.
func validateTypedIRSharedCarrier(p *IRProgram,q *typedIRInterfacePlanner,empty bool,workerGlobals *typedIRWorkerGlobals,parentMaps *typedIRParentMaps,parentCalls *typedIRParentCalls,region *typedIRParentRegion,owners map[*types.Package]bool,fail func(string)(*typedIRSharedPointerPlan,error))(*typedIRSharedPointerPlan,error){
    plan:=&typedIRSharedPointerPlan{program:p,values:map[IRTypeID]bool{},emptyInterface:empty,workerGlobals:workerGlobals,parentMaps:parentMaps,parentCalls:parentCalls,region:region,spawned:map[IRSymbolID]*IRFunction{},interfaceSites:map[typedIRSharedInterfaceSite]typedIRSharedInterfaceBinding{},selectSites:map[typedIRSharedInterfaceSite]typedIRSharedSelectBinding{}}
    plan.equal=prepareTypedIRSharedEqual(plan,q)
    boolTemps:=prepareTypedIRSharedBoolTemps(p,q)
    outer:=map[*IRFunction]map[IRSymbolID]bool{}
    // Pointer-only spawned literals have their own actual source/IR
    // mode. Never turn on the finite empty-interface permission to
    // carry a pointer. The sole stable captured pointer and entered
    // worker are independently proved before the whole carrier below.
    pointerLiterals:=0
    for _,f:=range p.Functions{
        if f==nil{return fail("missing actual generated body")}
        for _,block:=range f.Blocks{for _,i:=range block.Instrs{
            if i.Op!=IRGoClosure{continue}
            if i.Index<0||i.Index>len(i.Inputs){return fail("different actual literal capture census")}
            for n,v:=range i.Inputs[:i.Index]{
                if v==0||int(v)>=len(f.Values){return fail("unproved actual literal capture value")}
                id:=f.Values[v].Type
                if id==0||int(id)>=len(p.Types){return fail("unproved actual literal capture type")}
                if typedIRStablePointerRecord(p.Types[id].Go)==nil{continue}
                if empty||n!=0||i.Index!=1||len(i.Inputs)!=1||pointerLiterals!=0{return fail("mixed or unproved stable pointer literal")}
                pointerLiterals++
            }
        }}
    }
    plan.pointerLiteral=pointerLiterals==1
    if empty||plan.pointerLiteral {
        if q==nil||q.program!=p||q.stock==nil||q.stock.program!=p||q.stock.bindings==nil||q.inventoryPending{return fail("missing complete checked dynamic/closure owner")}
        for _, f:=range p.Functions {
            if f==nil {return fail("missing actual generated body")}
            for _,block:=range f.Blocks {
                for _,i:=range block.Instrs {
                    if i.Op!=IRGoClosure{continue}
                    if plan.pointerLiteral{
                        if i.Index!=1||len(i.Inputs)!=1||i.Inputs[0]==0||int(i.Inputs[0])>=len(f.Values){return fail("different stable pointer literal input")}
                        id:=f.Values[i.Inputs[0]].Type
                        if id==0||int(id)>=len(p.Types)||typedIRStablePointerRecord(p.Types[id].Go)==nil{return fail("unproved stable pointer literal input")}
                    }
                    if err:=verifyTypedIRGoClosureBinding(q.stock.bindings,f,i,true);err!=nil{return fail("unproved actual immutable Go closure: "+err.Error())}
                    target:=p.Function(i.Symbol)
                    if target==nil||target==f||target.Closure==0{return fail("different actual spawned literal owner")}
                    plan.spawned[target.Symbol]=target
                    if outer[f]==nil{outer[f]=map[IRSymbolID]bool{}}
                    for _,slot:=range target.Captures{outer[f][slot]=true}
                }
            }
        }
    }
    checked:=func(id IRTypeID,storage bool)bool{
        if id==0 || int(id)>=len(p.Types) || p.Types[id].ID!=id ||
            !plan.permits(p.Types[id].Go,storage) { return false }
        plan.values[id]=true;return true
    }
    slot:=func(f *IRFunction,id IRSymbolID)bool{
        if id==0 || int(id)>=len(p.Symbols) { return false }
        s:=p.Symbols[id]
        if parentMaps.slot(id)||plan.headers().slot(id)||region.slot(f,id){return true}
        if boolTemps.slots[f][id]{return checked(s.Type,false)}
        return s.ID==id && s.Kind==IRSymbolVar && !s.External && (!s.Global||workerGlobals.allows(id)) && checked(s.Type,true)
    }
    for _,f:=range p.Functions {
        if parentCalls.owns(f)||region.owns(f){continue} // independently verified ordinary-renderer frame and boundary
        // Pointer-only mode still has no shared closure environment.
        // Only an exact final ordinary private owner roster can proceed
        // to the complete disjoint per-slot census below.
        if f==nil || f.Symbol==0 || p.Function(f.Symbol)!=f || len(f.Blocks)<2 || f.Entry==0 || len(f.Values)==0 || len(f.Places)==0 ||
            f.ManualAdapter!=0 || f.localResource!=nil || f.RangeDeferOwner!=0 || f.Receiver!=0 ||
            (!empty&&!plan.pointerLiteral&&(f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=region.ordinaryCaptureCount(f))) || f.Body==nil&&!f.InitOwner {
            return fail("unproved function, capture, method, or defer owner")
        }
        owner:=p.SourcePackage(f.Package)
        literal:=plan.ownsSpawnedLiteral(f)
        if owner==nil||owner.Type==nil||!owners[owner.Type]||
            (literal&&(f.Decl!=nil||f.InitOwner||f.Closure==0))||
            (!literal&&!f.InitOwner&&(f.Decl==nil||f.Decl.Recv!=nil||f.Closure!=0||len(f.Captures)!=0)) {return fail("different actual generated function owner")}
        captured:=map[IRSymbolID]bool{};sharedCaptured,ordinaryCaptured:=0,0
        for _,id:=range f.CapturedCells{
            if captured[id]||!slot(f,id){return fail("different actual captured root")};captured[id]=true
            // The independently checked ordinary private capture roster
            // is disjoint from the existing immutable spawned roots.
            if region.ordinaryCaptureSlot(f,id){
                if outer[f][id]{return fail("captured root has both ordinary and spawned authority")}
                ordinaryCaptured++;continue
            }
            if !outer[f][id]{return fail("different actual immutable captured root")};sharedCaptured++
        }
        if sharedCaptured!=len(outer[f])||ordinaryCaptured!=region.ordinaryCaptureCount(f){return fail("incomplete actual captured root census")}
        for _,id:=range f.Captures{if !literal||!slot(f,id){return fail("unproved spawned lexical capture carrier")}}
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals} { for _,id:=range ids { if !slot(f,id) { return fail("unproved local storage carrier") } } }
        for _,v:=range f.Values[1:] { if v.ID==0 || (!parentMaps.value(f,v.ID)&&!plan.headers().value(f,v.ID)&&!region.value(f,v.ID)&&!checked(v.Type,false)) { return fail("unproved evaluated value carrier") } }
        for _,place:=range f.Places[1:] {
            if place.Kind==IRPlaceBlank { continue }
            if !parentMaps.place(f,place.ID)&&!region.place(f,place.ID)&&!(place.Kind==IRPlaceSymbol&&plan.headers().slot(place.Symbol))&&!boolTemps.places[f][place.ID]&&!checked(place.Type,true) { return fail("unproved addressable root/projection carrier") }
            switch place.Kind {
            case IRPlaceSymbol: if !slot(f,place.Symbol) { return fail("global or unproved slot") }
            case IRPlaceIndex,IRPlaceField,IRPlaceDeref:
            default:return fail("unproved place operation")
            }
        }
        for _,block:=range f.Blocks[1:] {
            switch block.Term.Kind { case IRJump,IRBranch,IRReturn,IRUnreachable: default:return fail("unproved control flow") }
            for j,i:=range block.Instrs {
                if region.at(f,block.ID,j,i){continue}
                if i.Symbol!=0 {
                    if int(i.Symbol)>=len(p.Symbols){return fail("unproved instruction symbol")}
                    ref:=p.Symbols[i.Symbol]
                    if ref.Kind==IRSymbolVar && !slot(f,i.Symbol){return fail("unproved instruction variable storage")}
                }
                if empty { for _,v:=range i.Inputs { if v==0||int(v)>=len(f.Values){return fail("unproved actual interface operand")};t:=p.Types[f.Values[v].Type].Go;if t!=nil&&types.Identical(t,types.Typ[types.UntypedNil])&&i.Op!=IRBox&&i.Op!=IRConvert{return fail("unproved untyped nil consumer")} } }
                switch i.Op {
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRTuple,IRExtract,
                    IRLen,IRCap,IRMake,IRNew,IRComposite,IRIsNil,IRChanSend,IRChanRecv:
                case IRMapLookup:
                    if len(i.Places)!=1||!parentMaps.lookup(f,i.Places[0]){return fail("map access outside checked local parent")}
                case IRAddress:
                    if empty&&!typedIRSharedAddressProjectionSafe(p,f,i){return fail("unproved address projection from interface-bearing shared storage")}
                case IRConvert:
                    if empty {
                        if len(i.Inputs)!=1||len(i.Results)!=1{return fail("unproved conversion operand")}
                        src,err:=irInterfaceValueType(p,f,i.Inputs[0]);dst,err2:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil||err2!=nil{return fail("unproved checked conversion type")}
                        _,si:=typedIRRuntimeInterface(src);_,di:=typedIRRuntimeInterface(dst)
                        // The only direct interface conversion may clone an
                        // already empty header, preserving its nominal tag.
                        // Concrete values and nil boxing use actual IRBox.
                        if (si||di)&&(!typedIRSharedEmptyInterface(src)||!typedIRSharedEmptyInterface(dst)||!types.ConvertibleTo(src,dst)){return fail("direct shared interface conversion requires checked boxing")}
                    }
                case IRBinary:
                    if plan.headers().site(f,block.ID,j,IRBinary){continue}
                    if _,ok:=plan.equal.at(f,block.ID,j,i);ok{continue}
                    if empty { for _,v:=range i.Inputs {
                        t,err:=irInterfaceValueType(p,f,v);if err!=nil{return fail("unproved dynamic interface comparison")}
                        dynamic:=false
                        if i.Token==token.EQL||i.Token==token.NEQ{
                            dynamic=typedIRSharedEqualityNeedsDynamic(t,map[types.Type]bool{})
                        }else{dynamic=typedIRContainsSharedInterface(t,map[types.Type]bool{})}
                        if dynamic{return fail("unproved dynamic interface comparison")}
                    } }
                case IRBox,IRTypeAssert:
                    if plan.headers().site(f,block.ID,j,i.Op){continue}
                    if !empty||!plan.bindInterfaceSite(q,f,i){return fail("unproved finite empty-interface box or assertion")}
                case IRSelectCommit:
                    if !plan.bindSelectSite(f,i){return fail("unproved finite shared empty-interface select")}
                case IRGoClosure:
                    if !plan.ownsSpawnedLiteral(p.Function(i.Symbol))||f.InitOwner{return fail("unproved actual spawned shared closure")}
                case IRCall,IRGo:
                    if i.Callee!=0 || i.Receiver!=IRReceiverNone || i.Closure!=0 ||
                        i.Symbol==0 || int(i.Symbol)>=len(p.Symbols) { return fail("unproved actual callable") }
                    s:=p.Symbols[i.Symbol]
                    if s.Kind==IRSymbolBuiltin {
                        if i.Op!=IRCall || (s.Object!=types.Universe.Lookup("print") && s.Object!=types.Universe.Lookup("println") && s.Object!=types.Universe.Lookup("close") && s.Object!=types.Universe.Lookup("len") && s.Object!=types.Universe.Lookup("cap") && s.Object!=types.Universe.Lookup("min") && s.Object!=types.Universe.Lookup("max")) {
                            return fail("unsupported actual builtin effect")
                        }
                    } else if s.Kind!=IRSymbolFunc || p.Function(i.Symbol)==nil || s.External ||
                        (i.Op==IRGo && f.InitOwner) { return fail("unproved direct generated target") }
                default:return fail(fmt.Sprintf("unproved typed operation %d",i.Op))
                }
            }
        }
        if !typedIRSharedTransientProjectionSafeWithRegion(p,f,region){return fail("unproved retained-root projection escape in shared storage")}
    }
    return plan,nil
}

func (e irRustEmitter) placeCarrier()string{
    if e.sharedPointers!=nil && e.sharedPointers.program==e.p { return "crate::go_shared_memory::SharedPlace" }
    return "crate::go_memory::Place"
}
func(q *typedIRSharedPointerPlan) ownsSpawnedLiteral(f *IRFunction)bool{
    return q!=nil&&f!=nil&&(q.emptyInterface||q.pointerLiteral)&&q.spawned[f.Symbol]==f
}
func (e irRustEmitter) pointerCarrier()string{
    if e.sharedPointers!=nil && e.sharedPointers.program==e.p { return "crate::go_shared_memory::SharedPtr" }
    return "crate::go_memory::Ptr"
}
