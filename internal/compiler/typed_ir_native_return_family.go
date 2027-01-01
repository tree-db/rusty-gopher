package compiler

import (
    "fmt"
    "go/types"
    "reflect"
)

// Native function outputs may join the ordinary direct-return family
// lattice only through a retained, exact checked producer. This is a
// provisional interface proof, not an operation or startup grant. Each
// provider must match the final stock owner before emission.
type typedIRNativeReturnedFamilyProvider interface {
    dynamicID() IRTypeID
    mayReturnNil() bool
    checkProducer(*IRFunction,IRInstr,int) error
    revalidate(*preparedTypedIRStock) error
    revalidateProducer(*preparedTypedIRStock,*types.Package,*IRFunction,IRInstr,int) error
    proveFormatter(*typedIRFmtDomain) error
}
// This registry chooses a provider to check; its package/name/ordinal
// candidate predicate conveys no native authority by itself. A provider
// is admitted only after the actual checked declaration+call+source proof.
type typedIRNativeReturnedFamilyFactory func(*typedIRInterfacePlanner,*types.Func)(typedIRNativeReturnedFamilyProvider,error)
func typedIRNativeReturnedFamilyFactoryFor(fn *types.Func,ordinal int)typedIRNativeReturnedFamilyFactory{
    if typedIRNumErrorReturnFamilyCandidate(fn,ordinal){
        return func(q *typedIRInterfacePlanner,fn *types.Func)(typedIRNativeReturnedFamilyProvider,error){
            return prepareTypedIRNumErrorReturnFamily(q,fn)
        }
    }
    return nil
}
type typedIRNativeReturnedFamilyContract struct{
    provider typedIRNativeReturnedFamilyProvider
}
type typedIRNativeReturnSite struct{
    function *IRFunction
    result IRValueID
}
type typedIRNativeReturnReceipt struct{
    site typedIRNativeReturnSite
    actual IRInstr
    ordinal int
    source *types.Package
    contract *typedIRNativeReturnedFamilyContract
}
type typedIRNativeReturnDeclaration struct{
    fn *types.Func
    ordinal int
}
type typedIRNativeReturnProof struct{
    q *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    contracts []*typedIRNativeReturnedFamilyContract // exact discovery order
    byDeclaration map[typedIRNativeReturnDeclaration]*typedIRNativeReturnedFamilyContract
    sites map[typedIRNativeReturnSite]*typedIRNativeReturnReceipt
    receipts []*typedIRNativeReturnReceipt // deterministic actual source traversal
}

// This proof has no authority in any manually/externally owned or
// fixed dependency-capsule profile. Test this before even interning
// a provisional native dynamic type or allocating a family receipt.
func typedIRNativeReturnedOrdinaryProfile(p *IRProgram)bool{
    return p!=nil&&p.manualPlan==nil&&p.externalPlan==nil&&p.externalManualProvider==nil&&
        p.externalValueStartup==nil&&p.externalValueEmission==nil&&len(p.externalManualEmissions)==0&&
        p.dependencyCapsuleInput==nil&&p.dependencyCapsuleProgram==nil&&p.capsuleProgress==nil&&
        p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&p.boundedSpreadAppend==nil&&
        p.manualResourcePlan==nil&&p.manualOrdinaryResources==nil&&p.manualLocalResourcePlan==nil&&p.manualLocalResourceSource==nil&&
        len(p.manualBodies)==0&&len(p.manualInitializers)==0&&p.manualUnsafeRegions==nil&&
        p.selectedSourceDispositions==nil&&p.selectedSourceUse==nil&&p.localSourceDisposition==nil&&
        p.selectedSubsetUse==nil&&p.selectedSubsetEndian==nil&&p.privateInitializerPartition==nil
}

// The complete, actual inventory must already have been validated by
// the caller. A diagnostic caller uses its own private validated q;
// it cannot turn these provisional facts into real provider ownership.
func(q *typedIRInterfacePlanner) withNativeReturnFamilyProof(prove func()error)error{
    if q==nil||!q.inventoryPending||q.nativeReturnBuilding||q.stock!=nil||prove==nil{
        return fmt.Errorf("missing final checked interface proof phase")
    }
    if q.familyBindings==nil||!typedIRNativeReturnedOrdinaryProfile(q.program){return prove()} // no new native grant
    q.nativeReturnBuilding=true
    defer func(){q.nativeReturnBuilding=false}()
    return prove()
}

func(q *typedIRInterfacePlanner) checkedNativeReturnProducer(f *IRFunction,i IRInstr,ordinal int)(*types.Package,*types.Func,error){
    p,b:=q.program,q.familyBindings
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||p.Function(f.Symbol)!=f||
        f.Instance==0||b.functions[f.Instance]!=f.Symbol||i.Op!=IRCall||ordinal<0||ordinal>=len(i.Results)||i.Results[ordinal]==0||
        !directFamilyValueInterface(p,f,i.Results[ordinal]) {
        return nil,nil,irUnsupported(i.Span,"native returned family lacks actual checked producer")
    }
    if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{return nil,nil,err}
    fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
    src:=p.SourcePackage(f.Package)
    if fn==nil||fn.Pkg()==nil||src==nil||src.Type==nil||!p.StockPaths[fn.Pkg().Path()]||
        p.packageIDs[fn.Pkg()]!=0||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
        return nil,nil,irUnsupported(i.Span,"native returned family lacks canonical source declaration")
    }
    actual,err:=q.actualStockPackage(fn.Pkg().Path());if err!=nil{return nil,nil,err}
    if actual!=fn.Pkg(){return nil,nil,irUnsupported(i.Span,"different canonical native result package")}
    for _,dep:=range src.Type.Imports(){if dep==actual{return src.Type,fn,nil}}
    return nil,nil,irUnsupported(i.Span,"native returned family lacks actual source import")
}

func(q *typedIRInterfacePlanner) nativeReturnedFamily(f *IRFunction,i IRInstr,ordinal int)(typedIRDirectFamily,bool,error){
    if q==nil||!typedIRNativeReturnedOrdinaryProfile(q.program)||!q.nativeReturnBuilding||q.familyBindings==nil||
        i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||!q.program.Symbols[i.Symbol].External{return nil,false,nil}
    candidate,_:=q.program.Symbols[i.Symbol].Object.(*types.Func)
    factory:=typedIRNativeReturnedFamilyFactoryFor(candidate,ordinal)
    if factory==nil{return nil,false,nil}
    src,fn,err:=q.checkedNativeReturnProducer(f,i,ordinal)
    if err!=nil{return nil,true,err}
    p:=q.nativeReturned
    if p==nil{
        p=&typedIRNativeReturnProof{q:q,bindings:q.familyBindings,
            byDeclaration:map[typedIRNativeReturnDeclaration]*typedIRNativeReturnedFamilyContract{},
            sites:map[typedIRNativeReturnSite]*typedIRNativeReturnReceipt{}}
    }
    declaration:=typedIRNativeReturnDeclaration{fn:fn,ordinal:ordinal}
    contract:=p.byDeclaration[declaration]
    newContract:=contract==nil
    if newContract{
        provider,err:=factory(q,fn);if err!=nil{return nil,true,err}
        if provider==nil||provider.dynamicID()==0{return nil,true,fmt.Errorf("native return provider lacks checked concrete type")}
        contract=&typedIRNativeReturnedFamilyContract{provider:provider}
    }
    if err:=contract.provider.checkProducer(f,i,ordinal);err!=nil{return nil,true,err}
    site:=typedIRNativeReturnSite{function:f,result:i.Results[ordinal]}
    if old:=p.sites[site];old!=nil{
        if old.contract!=contract||old.ordinal!=ordinal||old.source!=src||!reflect.DeepEqual(old.actual,i){
            return nil,true,irUnsupported(i.Span,"different native returned family producer")
        }
    }else{
        receipt:=&typedIRNativeReturnReceipt{site:site,ordinal:ordinal,source:src,contract:contract,
            actual:typedIRInterfaceInventoryCloneInstruction(i)}
        p.sites[site]=receipt;p.receipts=append(p.receipts,receipt)
    }
    if newContract{p.byDeclaration[declaration]=contract;p.contracts=append(p.contracts,contract)}
    q.nativeReturned=p
    // Deliberately distinguish a provider-proved fresh nonnil payload
    // from an arbitrary concrete pointer box sharing the same type.
    family:=typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyNativeReturned,typ:contract.provider.dynamicID(),native:contract}:true}
    if contract.provider.mayReturnNil(){family[typedIRDirectAtom{kind:directFamilyNil}]=true}
    return family,true,nil
}

func(p *typedIRNativeReturnProof) revalidate(s *preparedTypedIRStock)error{
    if p==nil{return nil}
    if s==nil||p.q!=s.owner||p.bindings!=s.bindings||p.q.nativeReturnBuilding||
        p.q.inventoryPending||p.q.nativeReturned!=p||len(p.sites)!=len(p.receipts){
        return fmt.Errorf("different final native returned family transaction")
    }
    for _,contract:=range p.contracts{
        if contract==nil||contract.provider==nil{return fmt.Errorf("missing actual native return provider")}
        if err:=contract.provider.revalidate(s);err!=nil{return err}
    }
    for _,r:=range p.receipts{
        if r==nil||p.sites[r.site]!=r||r.site.function==nil||r.ordinal<0{return fmt.Errorf("missing native return producer receipt")}
        f:=r.site.function
        matched:=0
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            found:=-1
            for j,id:=range op.Results{if id==r.site.result{
                if found>=0{return irUnsupported(op.Span,"duplicate actual returned family result")};found=j
            }}
            if found<0{continue}
            if found!=r.ordinal{return irUnsupported(op.Span,"different final native return result ordinal")}
            matched++
            if !reflect.DeepEqual(r.actual,op){return irUnsupported(op.Span,"different final native return producer operation")}
            src,fn,err:=p.q.checkedNativeReturnProducer(f,op,r.ordinal);if err!=nil{return err}
            if r.source!=src||p.byDeclaration[typedIRNativeReturnDeclaration{fn:fn,ordinal:r.ordinal}]!=r.contract{
                return irUnsupported(op.Span,"different final native return declaration owner")
            }
            if err:=r.contract.provider.revalidateProducer(s,src,f,op,r.ordinal);err!=nil{return err}
        }}
        if matched!=1{return fmt.Errorf("missing or duplicate actual native return producer")}
    }
    // Ordinary Sprintln can independently admit dynamic formatter
    // arguments. Rejoin the complete closed-effects proof after the
    // native return transaction is finalized, not just its producer.
    return typedIRRevalidateNativeReturnedClosedEffects(p,s)
}

// The provider's nonnil result is only safe to format implicitly
// while its concrete payload cannot escape into an unproved opaque
// effect. A source-level absence of a concrete type mention is not
// enough: opaque operations can act on an interface by reflection.
// This deliberately narrow initial generic closed-effect receipt uses
// the actual selected checked IR. Further providers require their own
// effect evidence, not the static error or any type.
func typedIRNativeReturnedClosedEffects(q *typedIRInterfacePlanner)error{
    return typedIRNativeReturnedClosedEffectsWithNumErrorPrintf(q,nil)
}

// The default scanner remains unchanged. Only the separately retained
// exact ParseUint Printf effects transaction supplies this site callback.
func typedIRNativeReturnedClosedEffectsWithNumErrorPrintf(q *typedIRInterfacePlanner,accept func(*IRFunction,IRInstr)error)error{
    return typedIRNativeReturnedClosedEffectsScan(q,accept,nil)
}
func typedIRNativeReturnedClosedEffectsWithNumErrorUnit(q *typedIRInterfacePlanner,accept func(*IRFunction,IRInstr)error)error{
    return typedIRNativeReturnedClosedEffectsScan(q,nil,accept)
}
func typedIRNativeReturnedClosedEffectsScan(q *typedIRInterfacePlanner,accept,unit func(*IRFunction,IRInstr)error)error{
    const unsupported="native returned family requires closed selected interface effects"
    if q==nil||q.program==nil||q.familyBindings==nil{return fmt.Errorf(unsupported)}
    p:=q.program
    // Test each root independently; a recursive type can contain an
    // interface along a second path after a back-edge. A function
    // value can hide a captured interface even if its signature
    // contains only scalars, so it is conservatively opaque here.
    var contains func(types.Type,map[types.Type]bool)bool
    contains=func(t types.Type,seen map[types.Type]bool)bool{
        if t==nil{return true}
        t=types.Unalias(t)
        if seen[t]{return false};seen[t]=true
        switch x:=t.(type){
        case *types.Named:return contains(x.Underlying(),seen)
        case *types.Interface,*types.Signature,*types.TypeParam,*types.Union:return true
        case *types.Pointer:return contains(x.Elem(),seen)
        case *types.Slice:return contains(x.Elem(),seen)
        case *types.Array:return contains(x.Elem(),seen)
        case *types.Chan:return contains(x.Elem(),seen)
        case *types.Map:return contains(x.Key(),seen)||contains(x.Elem(),seen)
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{if contains(x.Field(j).Type(),seen){return true}}
        case *types.Tuple:
            if x!=nil{for j:=0;j<x.Len();j++{if contains(x.At(j).Type(),seen){return true}}}
        }
        return false
    }
    known:=map[IRTypeID]bool{}
    checked:=map[IRTypeID]bool{}
    hasInterface:=func(id IRTypeID)bool{
        if id==0||int(id)>=len(p.Types){return true}
        if !checked[id]{known[id]=contains(p.Types[id].Go,map[types.Type]bool{});checked[id]=true}
        return known[id]
    }
    var sprintPhase *typedIRDirectSprintPhase
    for _,f:=range p.Functions{
        if f==nil{return fmt.Errorf(unsupported)}
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            hasInput:=false
            for _,id:=range op.Inputs{
                if id==0||int(id)>=len(f.Values){return irUnsupported(op.Span,unsupported)}
                if hasInterface(f.Values[id].Type){hasInput=true}
            }
            external:=op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].External
            switch op.Op{
            case IRCallInterface:
                return irUnsupported(op.Span,unsupported+": unproved dynamic invocation")
            case IRCall:
                if op.Callee!=0{
                    edge,err:=typedIRCheckedStaticCallableEdge(q.familyBindings,f,op)
                    if err!=nil||edge==nil||edge.target==nil{return irUnsupported(op.Span,unsupported+": unproved indirect invocation")}
                }
                if external&&hasInput{
                    if unit!=nil{
                        fn,_:=p.Symbols[op.Symbol].Object.(*types.Func)
                        if fn!=nil&&fn.Pkg()!=nil&&(fn.Pkg()==p.TestingPackage&&fn.Name()=="Errorf"||fn.Pkg().Path()=="fmt"&&fn.Name()=="Sprintf"){
                            // Only the separate unit source/effects transaction can
                            // authenticate these actual receiver/pack/producer sites.
                            if e:=unit(f,op);e!=nil{return e}
                            continue
                        }
                    }
                    plan,err:=q.standardInterfaceCall(op.Symbol)
                    if err!=nil||plan==nil||
                        op.Callee!=0||op.Receiver!=IRReceiverNone||checkTypedIRStockExternalInstance(p,q.familyBindings,op)!=nil{
                        return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                    }
                    switch plan.kind{
                    case typedIRStdPrint,typedIRStdPrintln:
                        // The existing direct formatter and stock
                        // transaction still validate its actual operands.
                    case typedIRStdPrintf:
                        if accept==nil{return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")}
                        if e:=accept(f,op);e!=nil{return e}
                    case typedIRStdSprint:
                        // Only the separately checked direct predeclared
                        // scalar pack is non-aliasing with any returned
                        // native interface. No formatter receipt or stock
                        // use is issued by this closed-effects check.
                        if sprintPhase==nil{sprintPhase=newTypedIRDirectSprintPhase(q)}
                        if sprintPhase==nil||!q.directSprintSiteWithPhase(f,op,sprintPhase){
                            return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                        }
                        proof,e:=sprintPhase.domain(q,f,plan)
                        if e!=nil||proof.directSprintPack(op)!=nil{
                            return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                        }
                    case typedIRStdSprintln:
                        // Unlike the general ordinary Sprintln domain,
                        // this closed-effects receipt cannot admit a
                        // dynamic callback or returned native interface.
                        // The early proof grants no fmtPieces/stock use.
                        source:=q.directStringPrintSite(f,op,nil,"Sprintln",false)
                        if source==nil{return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")}
                        proof,e:=q.nativeFmtDomainCensus(f)
                        if e!=nil||proof==nil{return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")}
                        proof.plan=plan
                        values,boxes,e:=proof.directStringPrintBoxes(op,"fmt.Sprintln")
                        if e!=nil||len(values)==0||len(values)!=len(boxes){
                            return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                        }
                        for _,box:=range boxes{
                            if box.Op!=IRBox||len(box.Inputs)!=1{return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")}
                            typ,e:=irInterfaceValueType(p,f,box.Inputs[0])
                            if e!=nil||typ==nil||
                                !types.Identical(typ,types.Typ[types.String])&&!types.Identical(typ,types.Typ[types.Int]){
                                return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                            }
                        }
                        if proof.directSprintlnPack(op,source)!=nil{
                            return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                        }
                    default:
                        return irUnsupported(op.Span,unsupported+": unproved opaque interface operation")
                    }
                }
            case IRMethodRef,IRDefer:
                if external&&hasInput||op.Op==IRDefer&&op.Callee!=0{
                    return irUnsupported(op.Span,unsupported+": unproved opaque receiver/defer")
                }
            case IRAddress:
                for _,id:=range op.Places{
                    if id==0||int(id)>=len(f.Places){return irUnsupported(op.Span,unsupported)}
                    place:=f.Places[id]
                    if place.Symbol!=0&&(int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].External){
                        return irUnsupported(op.Span,unsupported+": unproved opaque address")
                    }
                }
            case IRAppend,IRCopy,IRClear,IRDelete:
                if hasInput{return irUnsupported(op.Span,unsupported+": unproved interface container mutation")}
            case IRRangeFuncCall,IRNativeReceiverGuard,IRManualInvoke,IRManualInit,IRManualLocalResourceInvoke:
                return irUnsupported(op.Span,unsupported+": unproved callback/opaque effect")
            case IRStore:
                if !hasInput{continue}
                if len(op.Inputs)!=len(op.Places){return irUnsupported(op.Span,unsupported)}
                for j,id:=range op.Places{
                    if !hasInterface(f.Values[op.Inputs[j]].Type){continue}
                    if id==0||int(id)>=len(f.Places){return irUnsupported(op.Span,unsupported)}
                    place:=f.Places[id]
                    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
                        p.Symbols[place.Symbol].External{
                        return irUnsupported(op.Span,unsupported+": unproved interface storage escape")
                    }
                }
            case IRConst,IRDeclare,IRZero,IRLoad,IRFuncRef,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,
                IRSliceView,IRLen,IRCap,IRMake,IRNew,IRBox,IRTypeAssert,IRRangeInit,IRRangeNext,
                IRComposite,IRMakeClosure,IRMapLookup,IRIsNil:
                // Checked generated value operations, no unproved
                // native call or write into an existing opaque place.
            default:
                return irUnsupported(op.Span,unsupported+": unknown effect instruction")
            }
        }}
    }
    return nil
}
