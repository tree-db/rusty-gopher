package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
)

//go:embed runtime/go_shared_memory.rs
var typedIRSharedMemoryRuntime string

//go:embed runtime/go_shared_memory_compat.rs
var typedIRSharedMemoryCompatRuntime string

// One coherent entered ordinary program carrier; never a per-call copy or
// a permission inferred from a source name. The proof is renderer-local,
// and the legacy local Rc carrier remains the default for other programs.
type typedIRSharedPointerPlan struct {
    program *IRProgram
    values map[IRTypeID]bool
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
    if t==nil || active[t] || sizes==nil { return false }
    active[t]=true
    defer delete(active,t)
    switch x:=t.Underlying().(type) {
    case *types.Basic:
        if x.Kind()==types.UnsafePointer || x.Kind()==types.Uintptr || x.Kind()==types.UntypedNil { return false }
        if storage && x.Info()&types.IsUntyped!=0 { return false }
        return x.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
    case *types.Array:
        return typedIRSharedPointerValue(x.Elem(),sizes,active,true)
    case *types.Struct:
        for j:=0;j<x.NumFields();j++ { if !typedIRSharedPointerValue(x.Field(j).Type(),sizes,active,true) { return false } }
        return true
    case *types.Pointer:
        if !typedIRSharedPointerValue(x.Elem(),sizes,active,true) { return false }
        layout,concrete:=concreteGoMemoryLayout(x.Elem(),sizes)
        return concrete && layout.Width>0
    case *types.Chan:
        return typedIRSharedPointerValue(x.Elem(),sizes,active,true)
    case *types.Tuple:
        if storage { return false }
        for j:=0;j<x.Len();j++ { if !typedIRSharedPointerValue(x.At(j).Type(),sizes,active,false) { return false } }
        return true
    }
    return false
}

func prepareTypedIRSharedPointers(p *IRProgram) (*typedIRSharedPointerPlan,error) {
    if p==nil { return nil,nil }
    // Activate only when the actual sampled direct thread argument needs
    // a pointer carrier. Ordinary local pointers and local channels
    // remain on the current local Rc pathway.
    var trigger *IRInstr
    for _, f:=range p.Functions {
        if f==nil { continue }
        for _,block:=range f.Blocks {
            for j:=range block.Instrs {
                i:=&block.Instrs[j]
                if i.Op!=IRGo { continue }
                for _,v:=range i.Inputs {
                    if v==0 || int(v)>=len(f.Values) { continue }
                    id:=f.Values[v].Type
                    if id!=0 && int(id)<len(p.Types) && typedIRContainsPointer(p.Types[id].Go,map[types.Type]bool{}) {
                        hit:=*i;trigger=&hit;break
                    }
                }
                if trigger!=nil { break }
            }
            if trigger!=nil { break }
        }
        if trigger!=nil { break }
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
    // The ordinary profile has no global addressable storage at all;
    // even a presently unreferenced source slot must not be emitted as
    // an alternate Rc root for a selected SharedPtr type.
    for _,sym:=range p.Symbols[1:] { if sym.Kind==IRSymbolVar && (sym.Global||sym.External) { return fail("global or external variable storage") } }
    plan:=&typedIRSharedPointerPlan{program:p,values:map[IRTypeID]bool{}}
    checked:=func(id IRTypeID,storage bool)bool{
        if id==0 || int(id)>=len(p.Types) || p.Types[id].ID!=id ||
            !typedIRSharedPointerValue(p.Types[id].Go,p.GoSizes,map[types.Type]bool{},storage) { return false }
        plan.values[id]=true;return true
    }
    slot:=func(id IRSymbolID)bool{
        if id==0 || int(id)>=len(p.Symbols) { return false }
        s:=p.Symbols[id]
        return s.ID==id && s.Kind==IRSymbolVar && !s.Global && !s.External && checked(s.Type,true)
    }
    for _,f:=range p.Functions {
        if f==nil || f.Symbol==0 || p.Function(f.Symbol)!=f || len(f.Blocks)<2 || f.Entry==0 || len(f.Values)==0 || len(f.Places)==0 ||
            f.ManualAdapter!=0 || f.localResource!=nil || f.RangeDeferOwner!=0 || f.Receiver!=0 ||
            f.Closure!=0 || len(f.Captures)!=0 || len(f.CapturedCells)!=0 ||
            (!f.InitOwner && (f.Decl==nil || f.Body==nil)) {
            return fail("unproved function, capture, method, or defer owner")
        }
        owner:=p.SourcePackage(f.Package)
        if owner==nil||owner.Type==nil||!owners[owner.Type]||(!f.InitOwner&&f.Decl.Recv!=nil){return fail("different actual generated function owner")}
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals} { for _,id:=range ids { if !slot(id) { return fail("unproved local storage carrier") } } }
        for _,v:=range f.Values[1:] { if v.ID==0 || !checked(v.Type,false) { return fail("unproved evaluated value carrier") } }
        for _,place:=range f.Places[1:] {
            if place.Kind==IRPlaceBlank { continue }
            if !checked(place.Type,true) { return fail("unproved addressable root/projection carrier") }
            switch place.Kind {
            case IRPlaceSymbol: if !slot(place.Symbol) { return fail("global or unproved slot") }
            case IRPlaceIndex,IRPlaceField,IRPlaceDeref:
            default:return fail("unproved place operation")
            }
        }
        for _,block:=range f.Blocks[1:] {
            switch block.Term.Kind { case IRJump,IRBranch,IRReturn,IRUnreachable: default:return fail("unproved control flow") }
            for _,i:=range block.Instrs {
                if i.Symbol!=0 {
                    if int(i.Symbol)>=len(p.Symbols){return fail("unproved instruction symbol")}
                    ref:=p.Symbols[i.Symbol]
                    if ref.Kind==IRSymbolVar && !slot(i.Symbol){return fail("unproved instruction variable storage")}
                }
                switch i.Op {
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,
                    IRAddress,IRLen,IRCap,IRMake,IRNew,IRComposite,IRIsNil,IRChanSend,IRChanRecv:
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
    }
    return plan,nil
}

func (e irRustEmitter) placeCarrier()string{
    if e.sharedPointers!=nil && e.sharedPointers.program==e.p { return "crate::go_shared_memory::SharedPlace" }
    return "crate::go_memory::Place"
}
func (e irRustEmitter) pointerCarrier()string{
    if e.sharedPointers!=nil && e.sharedPointers.program==e.p { return "crate::go_shared_memory::SharedPtr" }
    return "crate::go_memory::Ptr"
}
