package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// A Go []byte formal is a by-value descriptor. Its backing locations
// can outlive a call, but its private header slot cannot acquire a
// location identity unless that slot is addressed, projected, or
// captured. This plan only changes the header carrier, not an element
// place, slice backing, descriptor clone, fault, or call ABI.
type typedIRPlainByteHeaderSlots struct {
    program *IRProgram
    owner *IRFunction
    slots map[IRSymbolID]bool
}

func (s *typedIRPlainByteHeaderSlots) owns(p *IRProgram,f *IRFunction,id IRSymbolID) bool {
    return s!=nil&&s.program==p&&s.owner==f&&s.slots[id]
}

func typedIRPlainByteHeaderScope(e irRustEmitter) bool {
    p,f:=e.p,e.fn
    // Reuse the existing final whole-command, serial, stock-free
    // capability. This separate plan cannot expand its type domain or
    // activate a scalar, immediate-load, range, or runtime variant.
    if !e.plainScalarEnabled||p==nil||p.Compiler==nil||p.Entry==0||f==nil||
        len(p.Packages)<2||p.IntBits!=64||p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||
        p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||
        p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||
        p.readableModulePlan!=nil||p.archiveSource!=nil||p.pureSDKDiagnostic!=nil||
        p.TestingPackage!=nil||p.TestingType!=nil||len(p.TestRoots)!=0||
        p.TestingGoVersion!=""||p.TestingGoRoot!=""||len(p.TestingProfile)!=0||
        p.manualPlan!=nil||p.externalPlan!=nil||p.externalManualProvider!=nil||
        p.externalValueStartup!=nil||p.externalValueEmission!=nil||len(p.externalManualEmissions)!=0||
        p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.capsuleProgress!=nil||
        p.ownedV7!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
        p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||
        p.manualLocalResourceSource!=nil||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||
        p.manualUnsafeRegions!=nil||p.selectedSourceDispositions!=nil||p.selectedSourceModules!=nil||
        p.selectedSourceUse!=nil||p.localSourceDisposition!=nil||p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||
        p.privateInitializerPartition!=nil||p.constantEarlyReturnExplicitAppend||
        p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||
        e.readableLocals||e.localTemplate!=nil||e.readableSSA!=nil||e.readableSlots!=nil||
        e.sharedPointers!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||e.ordinaryRegion||
        e.parentHeader||e.compoundChannelBox||e.regionProof!=nil||e.recoverPlan!=nil||e.negativeShift!=nil||
        e.fmtRecovery!=nil||e.recursiveSlices!=nil||e.recursiveCallables!=nil||e.complexScalars||
        e.ordinaryResource!=nil||e.privateAppend!=nil||e.privateAppendPhases!=nil||
        e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.focusedLocalFragment!=nil||
        e.focusedMethodBinarySearch!=nil||e.focusedEndianAppend!=nil||e.focusedEndianRead!=nil||
        e.focusedScalarStock!=nil||e.focusedFunctionClosure!=nil||e.focusedClosureNilPredicate!=nil||
        e.focusedRootCutFragment!=nil||e.functionHasDefer()||!e.memoryUsesPlaces()||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Blocks)<2||len(f.Values)<1||len(f.Places)<1||f.InitOwner||f.Closure!=0||f.Receiver!=0||f.RangeDeferOwner!=0||
        f.ManualAdapter!=0||f.localResource!=nil||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        f.Decl==nil||f.Body==nil||f.Instance==0||p.Function(f.Symbol)!=f||
        len(f.Params)>32||len(f.Blocks)>256||len(f.Values)>32768||len(f.Places)>32768{
        return false
    }
    // A copied frame certificate cannot select an external stock
    // dependency or another ordinary command's main object.
    entry:=p.Function(p.Entry)
    if entry==nil||int(p.Entry)>=len(p.Symbols){return false}
    src:=p.SourcePackage(entry.Package)
    if src==nil||src.Type==nil||src.Type.Name()!="main"||
        p.Symbols[p.Entry].Object!=src.Type.Scope().Lookup("main"){return false}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return false}
        for _,dep:=range pkg.Source.Type.Imports(){if p.packageIDs[dep]==0{return false}}
    }
    return true
}

// Exactly one checked original formal and the complete direct lexical
// storage use roster. An uncertified slot stays an ordinary Place.
func typedIRProvePlainByteHeaderSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    src *Package,obj *types.Var,id IRSymbolID) bool {
    if obj==nil||obj.Name()=="_"||obj.Pkg()!=src.Type||obj.Parent()==src.Type.Scope()||
        id==0||int(id)>=len(p.Symbols)||b.locals[f.Instance][obj]!=id{return false}
    sym:=p.Symbols[id]
    if sym.ID!=id||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||
        sym.Global||sym.External||sym.Type==0||int(sym.Type)>=len(p.Types){return false}
    typ:=p.Types[sym.Type]
    slice,ok:=types.Unalias(obj.Type()).(*types.Slice)
    if !ok||!types.Identical(slice.Elem(),types.Typ[types.Uint8])||
        typ.ID!=sym.Type||typ.Kind!=IRTypeSlice||typ.Go==nil||!types.Identical(typ.Go,obj.Type())||
        typ.Elem==0||int(typ.Elem)>=len(p.Types)||
        p.Types[typ.Elem].Kind!=IRTypeBasic||p.Types[typ.Elem].Go==nil||!types.Identical(p.Types[typ.Elem].Go,types.Typ[types.Uint8]){
        return false
    }
    // The declaration's real checked identifier owns this exact
    // parameter, not a receiver, result, synthesized or copied symbol.
    definitions:=0
    if f.Decl.Type.Params==nil{return false}
    for _,parameter:=range f.Decl.Type.Params.List{
        for _,name:=range parameter.Names{if src.Info.Defs[name]==obj{definitions++}}
    }
    if definitions!=1{return false}
    owned:=0
    for _,s:=range f.Params{if s==id{owned++}}
    if owned!=1{return false}
    for _,other:=range p.Functions{
        if other==nil{return false}
        if other.Receiver==id{return false}
        groups:=[][]IRSymbolID{other.Results,other.Locals,other.Captures,other.CapturedCells}
        if other!=f{groups=append(groups,other.Params)}
        for _,group:=range groups{for _,s:=range group{if s==id{return false}}}
    }
    // Every selected symbol Place must join one actual source Use of
    // the same checked formal. A direct single ordinary assignment
    // may rebind that formal, preserving the sampled RHS value.
    uses:=map[IRSpan]int{}
    stores:=map[IRSpan]IRSpan{}
    unsafe:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if unsafe{return false}
        switch x:=n.(type){
        case *ast.FuncLit:unsafe=true;return false
        case *ast.UnaryExpr:
            if x.Op==token.AND{
                if name,ok:=ast.Unparen(x.X).(*ast.Ident);ok&&src.Info.Uses[name]==obj{
                    unsafe=true;return false
                }
            }
        case *ast.Ident:
            if src.Info.Uses[x]==obj{
                span:=p.SpanNode(x)
                if span.File==0||span.File!=f.File||span.Start>=span.End{unsafe=true;return false}
                uses[span]++
            }
        case *ast.AssignStmt:
            if x.Tok==token.ASSIGN&&len(x.Lhs)==1&&len(x.Rhs)==1{
                if name,ok:=x.Lhs[0].(*ast.Ident);ok&&src.Info.Uses[name]==obj{
                    span,lhs:=p.SpanNode(x),p.SpanNode(name)
                    if span.File==0||span.File!=lhs.File||span.Start>lhs.Start||span.End<lhs.End||
                        stores[span].File!=0{unsafe=true;return false}
                    stores[span]=lhs
                }
            }
        }
        return true
    })
    if unsafe||len(uses)==0||len(uses)>4096{return false}
    for _,n:=range uses{if n!=1{return false}}
    places:=map[IRPlaceID]IRSpan{}
    seenSpans:=map[IRSpan]bool{}
    for k,place:=range f.Places[1:]{
        if place.ID!=IRPlaceID(k+1){return false}
        if place.Symbol!=id{continue}
        if place.Kind!=IRPlaceSymbol||place.Type!=sym.Type||place.Parent!=0||
            place.Base!=0||place.Index!=0||len(place.Field)!=0||
            uses[place.Span]!=1||seenSpans[place.Span]{return false}
        places[place.ID]=place.Span
        seenSpans[place.Span]=true
    }
    if len(places)!=len(uses){return false}
    for _,place:=range f.Places[1:]{if _,ok:=places[place.Parent];ok{return false}}
    validValue:=func(v IRValueID)bool{
        return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v&&f.Values[v].Type==sym.Type
    }
    used:=map[IRPlaceID]bool{}
    usedStores:=map[IRSpan]bool{}
    for k,block:=range f.Blocks[1:]{
        if block.ID!=IRBlockID(k+1){return false}
        for _,i:=range block.Instrs{
            // All location uses are explicit in the existing typed
            // representation. Never accept an implicit symbol owner,
            // a storage address or a projection, even in a copied IR.
            if i.Symbol==id||len(i.SelectCases)!=0{return false}
            switch i.Op{
            case IRMakeClosure,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRChanSend,IRChanRecv,
                IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit:return false
            }
            for _,place:=range i.Places{
                span,ok:=places[place]
                if !ok{continue}
                if used[place]||i.Symbol!=0||i.Callee!=0||i.Closure!=0||i.Instance!=0||
                    len(i.Places)!=1||len(i.FieldPath)!=0||i.Receiver!=IRReceiverNone||
                    i.DeclaringReceiver!=0||i.Spread||i.Ellipsis||i.SelectDefault||i.BoundMask!=0||
                    len(i.CompositeKeys)!=0{return false}
                switch i.Op{
                case IRLoad:
                    if i.Type!=sym.Type||i.Span!=span||len(i.Inputs)!=0||len(i.Results)!=1||
                        !validValue(i.Results[0])||f.Values[i.Results[0]].Span!=span{return false}
                case IRStore:
                    if i.Type!=0||len(i.Results)!=0||len(i.Inputs)!=1||!validValue(i.Inputs[0])||
                        stores[i.Span]!=span||usedStores[i.Span]{return false}
                    usedStores[i.Span]=true
                default:return false
                }
                used[place]=true
            }
        }
    }
    return len(used)==len(places)&&len(usedStores)==len(stores)
}

func prepareTypedIRPlainByteHeaderSlots(e irRustEmitter) *typedIRPlainByteHeaderSlots {
    if !typedIRPlainByteHeaderScope(e){return nil}
    p,f,q:=e.p,e.fn,e.interfaces
    if q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
        q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return nil}
    b:=q.familyBindings
    if b.Graph.archiveCutObservation!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.manualPlan!=nil{return nil}
    inst:=b.Graph.Instance(f.Instance)
    src:=p.SourcePackage(f.Package)
    if src==nil||src.Type==nil||src.Info==nil||inst==nil||inst.ID!=f.Instance||inst.External||inst.InitOwner||
        inst.Origin==nil||inst.Signature==nil||inst.Decl!=f.Decl||inst.Package!=src||
        f.Decl.Name==nil||src.Info.Defs[f.Decl.Name]!=inst.Origin||
        b.functions[f.Instance]!=f.Symbol||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
        p.Symbols[f.Symbol].Object!=inst.Origin||len(inst.Args)!=0{return nil}
    sig,ok:=inst.Origin.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.TypeParams().Len()!=0||sig.RecvTypeParams().Len()!=0||
        sig.Variadic()||inst.Signature.Variadic()||sig.Params().Len()!=len(f.Params)||
        inst.Signature.Params().Len()!=len(f.Params){return nil}
    slots:=map[IRSymbolID]bool{}
    for j,id:=range f.Params{
        obj:=sig.Params().At(j)
        if inst.Signature.Params().At(j)!=obj{continue}
        if typedIRProvePlainByteHeaderSlot(p,b,f,src,obj,id){slots[id]=true}
    }
    if len(slots)==0{return nil}
    return &typedIRPlainByteHeaderSlots{program:p,owner:f,slots:slots}
}
