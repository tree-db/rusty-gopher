package compiler

import (
    _ "embed"
    "fmt"
    "go/constant"
    "go/token"
    "go/types"
    "math"
)

//go:embed runtime/go_complex_scalar.rs
var typedIRComplexScalarRuntime string

func typedIRComplexKind(t types.Type) types.BasicKind {
    if t==nil{return types.Invalid}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    if !ok{return types.Invalid}
    switch b.Kind(){
    case types.Complex64,types.Complex128,types.UntypedComplex:return b.Kind()
    }
    return types.Invalid
}

// Containment is reachability, not a recursive layout calculation. Keep
// each type visited for this one search, including shared DAG subgraphs.
// Start a fresh visited set for each independent root; a false result
// reached through a cycle is not a globally reusable memo.
func typedIRContainsComplex(t types.Type,visited map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if visited[t]{return false}
    visited[t]=true
    if typedIRComplexKind(t)!=types.Invalid{return true}
    has:=func(x types.Type)bool{return typedIRContainsComplex(x,visited)}
    switch x:=t.Underlying().(type){
    case *types.Pointer:return has(x.Elem())
    case *types.Array:return has(x.Elem())
    case *types.Slice:return has(x.Elem())
    case *types.Chan:return has(x.Elem())
    case *types.Map:return has(x.Key())||has(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if has(x.Field(j).Type()){return true}}
    case *types.Tuple:
        for j:=0;j<x.Len();j++{if has(x.At(j).Type()){return true}}
    case *types.Signature:
        return (x.Recv()!=nil&&has(x.Recv().Type()))||has(x.Params())||has(x.Results())
    case *types.Interface:
        for j:=0;j<x.NumMethods();j++{if has(x.Method(j).Type()){return true}}
        for j:=0;j<x.NumEmbeddeds();j++{if has(x.EmbeddedType(j)){return true}}
    case *types.Union:
        for j:=0;j<x.Len();j++{if has(x.Term(j).Type()){return true}}
    }
    return false
}

// Only finite ordinary Go storage reaches the complex carrier. The existing
// memory emitter owns locations, value copies, slice headers and pointer
// identity; this proof admits no new map/channel/interface/callable ownership.
// Positive memo is per independent root; an active recursive storage path
// refuses even if another path is finite.
func typedIRComplexStorageType(t types.Type, sizes types.Sizes, active, complete map[types.Type]bool) bool {
    if t==nil{return false}
    t=types.Unalias(t)
    if active[t]{return false}
    if complete[t]{return true}
    if n,ok:=t.(*types.Named);ok {
        if n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return false}
    }
    active[t]=true
    defer delete(active,t)
    ok:=false
    check:=func(x types.Type)bool{return typedIRComplexStorageType(x,sizes,active,complete)}
    switch x:=t.Underlying().(type){
    case *types.Basic:
        switch x.Kind(){
        case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
            types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64,
            types.Complex64,types.Complex128:
            ok=true
        }
    case *types.Array:ok=check(x.Elem())
    case *types.Slice:ok=check(x.Elem())
    case *types.Pointer:
        // Do not extend implementation-dependent zero-sized pointer
        // identity through complex storage. Validate the finite child
        // first before asking the actual checked Go layout for its size.
        ok=check(x.Elem())&&sizes!=nil&&sizes.Sizeof(x.Elem())>0
    case *types.Struct:
        ok=true
        for j:=0;j<x.NumFields();j++{if !check(x.Field(j).Type()){ok=false;break}}
    }
    if ok{complete[t]=true}
    return ok
}

// Only a direct checked scalar map is added to the ordinary complex
// profile. The existing Go map emitter owns its copied header, sampled
// key/value pseudo-place and equality-driven KeyOps. Nested maps or
// aggregate keys/values are not established by this scalar proof.
func typedIRComplexScalarMap(t types.Type,sizes types.Sizes)(*types.Map,bool){
    if t==nil{return nil,false}
    t=types.Unalias(t)
    if n,ok:=t.(*types.Named);ok{
        if n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return nil,false}
    }
    m,ok:=t.Underlying().(*types.Map)
    if !ok||!types.Comparable(m.Key()){return nil,false}
    scalar:=func(v types.Type)bool{
        if _,ok:=types.Unalias(v).Underlying().(*types.Basic);!ok{return false}
        return typedIRComplexStorageType(v,sizes,map[types.Type]bool{},map[types.Type]bool{})
    }
    if !scalar(m.Key())||!scalar(m.Elem())||
        typedIRComplexKind(m.Key())==types.Invalid&&typedIRComplexKind(m.Elem())==types.Invalid{return nil,false}
    return m,true
}

// A direct checked channel of typed complex scalar values has a physical
// Send carrier (two primitive floating components). This is not the
// generic recursive Send predicate: nested/aggregate carriers receive no
// authority through this limited ordinary worker profile.
func typedIRDirectComplexChannel(t types.Type)(*types.Chan,bool){
    if t==nil{return nil,false}
    t=types.Unalias(t)
    nongeneric:=func(x types.Type)bool{
        if n,ok:=types.Unalias(x).(*types.Named);ok{return n.TypeParams().Len()==0&&n.TypeArgs().Len()==0}
        return true
    }
    c,ok:=t.Underlying().(*types.Chan)
    if !ok||!nongeneric(t)||!nongeneric(c.Elem()){return nil,false}
    k:=typedIRComplexKind(c.Elem())
    return c,k==types.Complex64||k==types.Complex128
}

// Named results are ordinary checked local slots in a no-defer body.
// Bind the actual original ordered result declarations, not just their
// display names or a canonical interned signature row.
func typedIRComplexNamedResultReturn(p *IRProgram,f *IRFunction,t IRTerminator)bool{
    if p==nil||f==nil||p.Function(f.Symbol)!=f||f.InitOwner||f.Closure!=0||f.Receiver!=0||f.RangeDeferOwner!=0||
        f.Decl==nil||f.Decl.Name==nil||f.Decl.Type==nil||f.Decl.Type.Results==nil||f.Decl.Recv!=nil||
        f.Body==nil||f.Body!=f.Decl.Body||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
        t.Kind!=IRReturn||!t.UseResultSlots||len(t.Inputs)!=0||len(t.Targets)!=0||len(f.Results)==0{return false}
    source:=p.SourcePackage(f.Package)
    symbol:=p.Symbols[f.Symbol]
    origin,ok:=symbol.Object.(*types.Func)
    if !ok||origin==nil||origin.Origin()!=origin||source==nil||source.Type==nil||source.Info==nil||
        source.Info.Defs[f.Decl.Name]!=origin||origin.Pkg()!=source.Type||p.packageIDs[source.Type]!=f.Package||
        symbol.ID!=f.Symbol||symbol.Package!=f.Package||symbol.External||symbol.Kind!=IRSymbolFunc||
        f.File==0||int(f.File)>=len(p.Files){return false}
    file:=p.Files[f.File]
    if file.AST==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=f.File{return false}
    declarations:=0
    for _,decl:=range file.AST.Decls{if decl==f.Decl{declarations++}}
    if declarations!=1{return false}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.TypeParams().Len()!=0||sig.Results().Len()!=len(f.Results){return false}
    ordinal:=0
    seen:=map[IRSymbolID]bool{}
    for _,field:=range f.Decl.Type.Results.List{
        if len(field.Names)==0{return false}
        for _,name:=range field.Names{
            if name==nil||ordinal>=len(f.Results){return false}
            expected:=sig.Results().At(ordinal)
            id:=f.Results[ordinal];ordinal++
            if id==0||int(id)>=len(p.Symbols)||seen[id]||expected==nil||expected.Name()==""||
                source.Info.Defs[name]!=expected||expected.Name()!=name.Name{return false}
            seen[id]=true
            row:=p.Symbols[id]
            if row.ID!=id||row.Object!=expected||row.Name!=expected.Name()||row.Kind!=IRSymbolVar||
                row.Global||row.External||row.Package!=f.Package||row.Type==0||int(row.Type)>=len(p.Types)||
                p.Types[row.Type].ID!=row.Type||p.Types[row.Type].Go==nil||
                !types.Identical(p.Types[row.Type].Go,expected.Type()){return false}
        }
    }
    return ordinal==len(f.Results)
}

// A concrete complex scalar can be boxed into an ordinary interface
// without changing its checked two-float representation. No aggregate,
// concurrent transport, dynamic invocation or assertion-panic authority
// follows from this narrow actual inventory rejoin.
func typedIRComplexOrdinaryInterfaceSite(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,directFmt ...bool)bool{
    return typedIRComplexOrdinaryInterfaceSiteWithStock(p,q,f,i,nil,directFmt...)
}
func typedIRComplexOrdinaryInterfaceSiteWithStock(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,stock *typedIRComplexStockInterfaceReceipt,directFmt ...bool)bool{
    if len(directFmt)>1{return false}
    formatBox:=len(directFmt)==1&&directFmt[0]
    if formatBox&&i.Op!=IRBox{return false}
    if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
        f==nil||p.Function(f.Symbol)!=f||len(i.Inputs)!=1||len(i.Places)!=0||i.Symbol!=0||i.Callee!=0||
        i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].ID!=i.Type{return false}
    if stock!=nil&&(formatBox||stock.program!=p||stock.owner!=q||!typedIRComplexStockEmptyInterfaceSite(p,f,i)){return false}
    for key,needed:=range q.demanded{
        if needed&&!formatBox&&(stock==nil||!stock.demands[key]){return false}
    }
    source,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil||source==nil{return false}
    target:=p.Types[i.Type].Go;if target==nil{return false}
    scalar:=func(t types.Type)bool{
        k:=typedIRComplexKind(t);if k!=types.Complex64&&k!=types.Complex128{return false}
        return typedIRComplexStorageType(t,p.GoSizes,map[types.Type]bool{},map[types.Type]bool{})
    }
    known:=func(t types.Type,box bool)bool{
        var id IRTypeID
        for j,row:=range p.Types[1:]{
            if row.Go==nil||!types.Identical(row.Go,t){continue}
            if id!=0||row.ID!=IRTypeID(j+1){return false};id=row.ID
        }
        if id==0||box&&!q.boxed[id]{return false}
        var hit *typedIRDynamicType
        for _,d:=range q.dynamic{
            if d==nil{return false}
            if d.ID!=id&&!types.Identical(d.Go,t){continue}
            if hit!=nil||d.ID!=id||!types.Identical(d.Go,t)||!d.Comparable{return false}
            hit=d
        }
        return hit!=nil
    }
    switch i.Op{
    case IRBox:
        if len(i.Results)!=1{return false}
        out,e:=irInterfaceValueType(p,f,i.Results[0]);if e!=nil||!types.Identical(out,target){return false}
        if _,iface:=typedIRRuntimeInterface(target);!iface||!types.AssignableTo(source,target){return false}
        concrete:=types.Default(source)
        if formatBox&&(!typedIRPredeclaredComplex(source)||!types.Identical(target,types.Universe.Lookup("any").Type())){return false}
        return scalar(concrete)&&known(concrete,true)
    case IRTypeAssert:
        if len(i.Results)!=2||!scalar(target)||!known(target,false){return false}
        value,e:=irInterfaceValueType(p,f,i.Results[0]);status,e2:=irInterfaceValueType(p,f,i.Results[1])
        if e!=nil||e2!=nil||!types.Identical(value,target)||status==nil{return false}
        flag,ok:=types.Unalias(status).Underlying().(*types.Basic);if !ok||flag.Info()&types.IsBoolean==0{return false}
        iface,ok:=typedIRRuntimeInterface(source);return ok&&types.AssertableTo(iface,target)
    }
    return false
}

// This profile admits actual selected ordinary scalar computations and
// finite array/slice/record/pointer storage and direct scalar maps under
// the existing Go memory emitter. No nested map, map range/order, boxing,
// dispatch or cross-thread ownership follows from the local proof. A
// separate narrow direct complex channel worker profile below is explicit.
// Compose only independently prepared pure scalar stock owners with the
// already checked ordinary complex region. Imported packages do not
// acquire complex storage, method, boxing or callback authority.
func typedIRComplexOrdinaryStockImports(p *IRProgram,q *typedIRInterfacePlanner,threaded bool)bool{
    if p==nil{return false}
    owners:=map[string]*types.Package{}
    for i,pkg:=range p.Packages{
        if i==0{continue}
        if pkg.Source==nil||pkg.Source.Type==nil{return false}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep==nil||threaded||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
                q.familyBindings.Program!=p||q.stock==nil||!q.stock.matches(p,q)||
                q.stock.bindings!=q.familyBindings||!typedIRChannelOrdinaryOwnership(p){return false}
            path:=dep.Path()
            switch path{case "fmt","math","strconv":default:return false}
            if old,exists:=owners[path];exists{
                if old!=dep{return false}
            }else{
                actual,err:=q.actualStockPackage(path)
                if err!=nil||actual!=dep||!dep.Complete(){return false}
                owners[path]=dep
            }
            if !q.ownsStandardImport(pkg.Source.Type,dep){return false}
        }
    }
    // Preserve the import-free ordinary/worker path without requiring
    // any new stock transaction or formatting census.
    if len(owners)==0{return true}
    if owners["math"]!=nil&&(q.stock.mathPure==nil||q.stock.mathPure.revalidate()!=nil){return false}
    if owners["strconv"]!=nil&&(q.nativeNumError==nil||q.nativeNumError.revalidate()!=nil){return false}
    // Exactly this planner's selected concrete methods, not spelling or
    // method existence by itself, define a potential dynamic callback.
    // No such callback is introduced in this first composition profile.
    for _,d:=range q.dynamic{
        if d==nil{return false}
        for _,m:=range d.Methods{
            if q.boxed[d.ID]&&q.demanded[m.ID]||q.fmtNestedMethods[d.ID]==m.ID&&m.ID!=0{return false}
        }
    }
    for _,method:=range q.fmtNestedMethods{if method!=0{return false}}
    return true
}

func prepareTypedIRComplexScalars(p *IRProgram,shared *typedIRSharedPointerPlan)(bool,error){
    return prepareTypedIRComplexScalarsWithFrozenArrays(p,shared,nil)
}
func prepareTypedIRComplexScalarsWithFrozenArrays(p *IRProgram,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan)(bool,error){
    return prepareTypedIRComplexScalarsWithInterfaces(p,shared,frozen,nil)
}
func prepareTypedIRComplexScalarsWithInterfaces(p *IRProgram,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan,interfaces *typedIRInterfacePlanner)(bool,error){
    return prepareTypedIRComplexScalarsWithFmtBoxes(p,shared,frozen,interfaces,nil)
}
func prepareTypedIRComplexScalarsWithFmtBoxes(p *IRProgram,shared *typedIRSharedPointerPlan,frozen *typedIRFrozenArrayPlan,interfaces *typedIRInterfacePlanner,fmtReceipt *typedIRComplexFmtBoxes,plainReceipt ...*typedIRComplexFmtBoxes)(bool,error){
    if fmtReceipt!=nil{*fmtReceipt=nil}
    if len(plainReceipt)>1{return false,fmt.Errorf("unexpected ordinary default complex fmt receipt")}
    if len(plainReceipt)==1&&plainReceipt[0]!=nil{*plainReceipt[0]=nil}
    if frozen!=nil&&frozen.program!=p{return false,fmt.Errorf("different checked frozen-array complex program")}
    if p==nil{return false,fmt.Errorf("missing actual typed complex program")}
    // No ordinary non-complex program pays for the recursive ownership
    // census. Actual scalar type rows are interned before rendering.
    selected:=false
    for _,t:=range p.Types{if typedIRComplexKind(t.Go)!=types.Invalid{selected=true;break}}
    if !selected{return false,nil}
    if shared!=nil{return typedIRRegionComplexScalars(p,shared,interfaces)}
    // A threaded complex channel profile must prove an actual sampled
    // direct complex channel. A checked frozen-array profile may instead
    // keep all complex values in the parent when no complex channel or
    // worker complex runtime storage is selected.
    threaded:=false
    for _,f:=range p.Functions{if f!=nil{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Op==IRGo{threaded=true}
    }}}}
    complexTransport,complexChannelSelected,workerComplex:=false,false,false
    for _,t:=range p.Types{if _,ok:=typedIRDirectComplexChannel(t.Go);ok{complexChannelSelected=true}}
    has:=func(t types.Type)bool{return typedIRContainsComplex(t,map[types.Type]bool{})}
    simple:=func(t types.Type)bool{
        if !has(t){return true}
        if typedIRComplexKind(t)==types.Invalid{return false}
        if n,ok:=types.Unalias(t).(*types.Named);ok{
            if n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{return false}
        }
        return true
    }
    mapType:=func(t types.Type)(*types.Map,bool){return typedIRComplexScalarMap(t,p.GoSizes)}
    storage:=func(t types.Type)bool{
        if simple(t){return true}
        if threaded{
            if _,ok:=typedIRDirectComplexChannel(t);ok{return true}
            // Only a complete checked frozen-array plan can coexist with
            // parent-only ordinary complex aggregate/map storage. Worker
            // runtime values remain individually restricted below.
            if frozen==nil{return false}
        }
        if typedIRComplexStorageType(t,p.GoSizes,map[types.Type]bool{},map[types.Type]bool{}){return true}
        // Only a concrete finite by-value record in the existing ordinary
        // profile; all existing pointer/container/threaded checks remain.
        if !threaded&&typedIRProvedInstantiatedValueRecord(t,p.GoSizes){return true}
        _,ok:=mapType(t);return ok
    }
    tuple:=func(t *types.Tuple)bool{
        for j:=0;j<t.Len();j++{if !storage(t.At(j).Type()){return false}}
        return true
    }
    bad:=func()error{return fmt.Errorf("typed complex values require the checked ordinary finite-storage and scalar-map ownership profile")}
    for _,t:=range p.Types{
        if !has(t.Go){continue}
        if storage(t.Go){continue}
        switch x:=types.Unalias(t.Go).Underlying().(type){
        case *types.Tuple:
            if t.Kind!=IRTypeTuple||!tuple(x){return false,bad()}
        case *types.Signature:
            // Receiver identity is deliberately not inferred from a
            // canonical interned signature. The actual functions below
            // prove receiver absence.
            if t.Kind!=IRTypeSignature||x.Variadic()||x.TypeParams().Len()!=0||!tuple(x.Params())||!tuple(x.Results()){return false,bad()}
        default:return false,bad()
        }
    }
    if !typedIRAMD64SignedFloatProfile(p)||shared!=nil||p.Entry==0||len(p.TestRoots)!=0||
        p.archiveSource!=nil||p.manualPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||
        p.manualLocalResourcePlan!=nil||p.externalPlan!=nil||p.externalManualProvider!=nil||
        p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.ownedV7!=nil||
        p.selectedSourceUse!=nil||p.selectedSubsetUse!=nil||p.privateBoundedValueAppend!=nil||
        p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil{
        return false,bad()
    }
    if threaded&&(!typedIRChannelOrdinaryOwnership(p)||p.Function(p.Entry)==nil||p.TestingPackage!=nil||p.TestingType!=nil){return false,bad()}
    if !typedIRComplexOrdinaryStockImports(p,interfaces,threaded){return false,bad()}
    var fmtBoxes,plainBoxes typedIRComplexFmtBoxes
    if !threaded{
        fmtBoxes=typedIRComplexDirectFmtBoxes(p,interfaces)
        plainBoxes=typedIRComplexPlainPrintBoxes(p,interfaces)
        if len(plainBoxes)!=0{
            if fmtBoxes==nil{fmtBoxes=typedIRComplexFmtBoxes{}}
            for f,boxes:=range plainBoxes{
                if fmtBoxes[f]==nil{fmtBoxes[f]=map[IRValueID]bool{}}
                for v:=range boxes{
                    if fmtBoxes[f][v]{return false,bad()}
                    fmtBoxes[f][v]=true
                }
            }
        }
    }
    // An ordinary non-format empty-interface complex scalar may
    // coexist with stock calls only under the separate closed native
    // use proof. Existing direct format and import-free paths remain.
    stockComposed:=false
    for j,pkg:=range p.Packages{if j!=0&&len(pkg.Source.Type.Imports())!=0{stockComposed=true}}
    var stockInterfaceCrossing *typedIRComplexStockInterfaceReceipt
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types){return nil}
        return p.Types[id].Go
    }
    for _,s:=range p.Symbols{
        if threaded&&s.Kind==IRSymbolVar&&(s.External||s.Global&&frozen==nil){return false,bad()}
        if s.Kind!=IRSymbolVar||!s.Global||!has(typ(s.Type)){continue}
        v,ok:=s.Object.(*types.Var)
        owner:=p.SourcePackage(s.Package)
        if !ok||s.External||owner==nil||owner.Type==nil||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope()||!types.Identical(v.Type(),typ(s.Type))||!storage(typ(s.Type)){return false,bad()}
    }
    // Newly admitted concrete generic value-method frames are owned by
    // exact immediate source calls, not by merely having a valid body.
    // Dynamic concrete method roots are bound independently of MethodRef
    // rows; include their actual incoming edges in this same census even
    // when their receiver and individual interface op contain no complex.
    // Keep the original interface planner and unrelated profiles unchanged.
    if !threaded&&interfaces!=nil{
        for _,sym:=range interfaces.methodSymbols{
            target:=p.Function(sym)
            if target!=nil&&target.Receiver!=0&&typedIRProvedConcreteValueFrame(interfaces.familyBindings,target){
                return false,bad()
            }
        }
    }
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||
            (threaded&&(f.Symbol==0||p.Function(f.Symbol)!=f||f.RangeDeferOwner!=0))||
            f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
            (!f.InitOwner&&(f.Decl==nil||f.Decl.Type==nil||f.Body==nil)){return false,bad()}
        var binding *typedIRInstanceBindings
        if !threaded&&interfaces!=nil{binding=interfaces.familyBindings}
        if f.Receiver!=0||!f.InitOwner&&(f.Decl.Recv!=nil||f.Decl.Type.TypeParams!=nil&&f.Decl.Type.TypeParams.NumFields()!=0){
            if !typedIRProvedConcreteValueFrame(binding,f){return false,bad()}
        }
        methodRows,ok:=typedIRProvedValueRecordMethodRows(binding,f)
        if !ok{return false,bad()}
        // The exact proved sole-consumer MethodRef SSA is a callable
        // transient, not admitted general callable storage. Preserve the
        // existing finite value and tuple census for every other SSA.
        methodValues:=map[IRValueID]bool{}
        for at:=range methodRows{
            if at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return false,bad()}
            op:=f.Blocks[at.block].Instrs[at.index]
            if op.Op==IRMethodRef{
                if len(op.Results)!=1||methodValues[op.Results[0]]{return false,bad()}
                methodValues[op.Results[0]]=true
            }else if op.Op!=IRCall{return false,bad()}
        }
        worker:=frozen.worker(f)
        storageForFrame:=func(t types.Type)bool{
            if !worker{return storage(t)}
            if simple(t){return true}
            _,ok:=typedIRDirectComplexChannel(t);return ok
        }
        tupleForFrame:=func(t *types.Tuple)bool{
            for j:=0;j<t.Len();j++{if !storageForFrame(t.At(j).Type()){return false}}
            return true
        }
        valueOK:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v&&f.Values[v].Type!=0&&int(f.Values[v].Type)<len(p.Types)}
        valueHas:=func(v IRValueID)bool{return valueOK(v)&&has(typ(f.Values[v].Type))}
        for index,v:=range f.Values{
            if index==0{continue}
            if v.ID!=IRValueID(index)||!valueOK(v.ID){return false,bad()}
            t:=typ(v.Type)
            if worker&&has(t){workerComplex=true}
            if !has(t)||storageForFrame(t){continue}
            if methodValues[v.ID]{
                if threaded||p.Types[v.Type].Kind!=IRTypeSignature{return false,bad()}
                continue
            }
            if x,ok:=types.Unalias(t).Underlying().(*types.Tuple);!ok||!tupleForFrame(x){return false,bad()}
        }
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
            for _,id:=range group{
                if id==0||int(id)>=len(p.Symbols){return false,bad()}
                if worker&&has(typ(p.Symbols[id].Type)){workerComplex=true}
                if has(typ(p.Symbols[id].Type))&&!storageForFrame(typ(p.Symbols[id].Type)){return false,bad()}
            }
        }
        for index,pl:=range f.Places{
            if index==0{continue}
            if pl.ID!=IRPlaceID(index)||pl.Type==0||int(pl.Type)>=len(p.Types){return false,bad()}
            if has(typ(pl.Type)){
                if worker{workerComplex=true}
                if !storageForFrame(typ(pl.Type))&&!(worker&&pl.Kind==IRPlaceSymbol&&frozen.root(f,pl.Symbol)){return false,bad()}
                switch pl.Kind{case IRPlaceSymbol,IRPlaceBlank,IRPlaceField,IRPlaceIndex,IRPlaceDeref:default:return false,bad()}
            }
            if pl.Index!=0&&!valueOK(pl.Index){return false,bad()}
            mapIndex:=false
            if pl.Base!=0{
                if !valueOK(pl.Base){return false,bad()}
                if valueHas(pl.Base){
                    t:=typ(f.Values[pl.Base].Type)
                    if m,ok:=mapType(t);ok{
                        // A map element is not an addressable projection.
                        // Rejoin the actual checked sampled descriptor,
                        // exact key, value type and pseudo-place shape.
                        if pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Index==0||
                            !types.Identical(m.Key(),typ(f.Values[pl.Index].Type))||
                            !types.Identical(m.Elem(),typ(pl.Type)){return false,bad()}
                        mapIndex=true
                    }else if simple(t)||!storage(t){return false,bad()}
                }
            }
            if pl.Index!=0&&valueHas(pl.Index)&&!mapIndex{return false,bad()}
            if pl.Parent!=0{
                if int(pl.Parent)>=len(f.Places){return false,bad()}
                t:=typ(f.Places[pl.Parent].Type)
                if has(t){
                    _,mapParent:=mapType(t)
                    if simple(t)||!storage(t)||mapParent{return false,bad()}
                }
            }
        }
        // Recheck the exact sampled direct scalar map pseudo-place at
        // each map-specific instruction, independently of the census.
        mapPlace:=func(id IRPlaceID)(*types.Map,bool){
            if id==0||int(id)>=len(f.Places){return nil,false}
            pl:=f.Places[id]
            if pl.ID!=id||pl.Kind!=IRPlaceIndex||pl.Parent!=0||!valueOK(pl.Base)||!valueOK(pl.Index){return nil,false}
            m,ok:=mapType(typ(f.Values[pl.Base].Type))
            if !ok||!types.Identical(m.Key(),typ(f.Values[pl.Index].Type))||
                !types.Identical(m.Elem(),typ(pl.Type)){return nil,false}
            return m,true
        }
        // A noncomplex field may still be part of a complex-bearing
        // place. Rejoin every exact parent and sampled base before deciding
        // whether an instruction is covered by the complex op whitelist.
        placeHas:=func(id IRPlaceID)(bool,bool){
            used:=false
            seen:=map[IRPlaceID]bool{}
            for id!=0{
                if int(id)>=len(f.Places)||seen[id]{return false,false}
                seen[id]=true
                pl:=f.Places[id]
                if pl.ID!=id||pl.Type==0||int(pl.Type)>=len(p.Types){return false,false}
                used=used||has(typ(pl.Type))
                if pl.Base!=0{
                    if !valueOK(pl.Base){return false,false}
                    used=used||valueHas(pl.Base)
                }
                id=pl.Parent
            }
            return used,true
        }
        for _,block:=range f.Blocks{
            if block.Term.UseResultSlots&&!typedIRComplexNamedResultReturn(p,f,block.Term){return false,bad()}
            for _,v:=range block.Term.Inputs{
                if !valueOK(v)||valueHas(v)&&block.Term.Kind!=IRReturn{return false,bad()}
            }
            for row,i:=range block.Instrs{
                provedMethod:=methodRows[typedIRStaticCallablePosition{block.ID,row}]
                if binding!=nil&&i.Op==IRCall&&i.Callee==0&&i.Symbol!=0{
                    target:=p.Function(i.Symbol)
                    if target!=nil&&typedIRProvedConcreteValueFrame(binding,target)&&!typedIRProvedConcreteValueDirectCall(binding,f,i){return false,bad()}
                }
                switch i.Op{
                case IRGoClosure,IRGoMethod,IRGoIndirect,IRDefer:return false,bad()
                case IRGo:
                    if !threaded||f.InitOwner||verifyTypedIRGoInstruction(p,f,i)!=nil{return false,bad()}
                    for _,v:=range i.Inputs{
                        if !valueOK(v){return false,bad()}
                        t:=typ(f.Values[v].Type)
                        if _,ok:=typedIRDirectComplexChannel(t);ok{complexTransport=true;continue}
                        if !typedIRThreadValue(t,map[types.Type]bool{}){return false,bad()}
                    }
                }
                if threaded{
                    // No borrowed dynamic authority or select/defer/panic
                    // extension is obtained merely by using a complex channel.
                    switch i.Op{
                    case IRFuncRef,IRMethodRef,IRMakeClosure,IRBox,IRTypeAssert,IRSelectCommit,IRSelectReady,IRSelectChoose,IRSelectDeadlock:return false,bad()
                    case IRCall:
                        if i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return false,bad()}
                        sym:=p.Symbols[i.Symbol]
                        if sym.Kind==IRSymbolBuiltin&&(sym.Object==types.Universe.Lookup("recover")||sym.Object==types.Universe.Lookup("panic")&&(frozen==nil||worker)){return false,bad()}
                    }
                }
                if i.Type!=0&&int(i.Type)>=len(p.Types)||i.DeclaringReceiver!=0&&int(i.DeclaringReceiver)>=len(p.Types){return false,bad()}
                used:=has(typ(i.Type))||has(typ(i.DeclaringReceiver))
                for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){
                    if !valueOK(v){return false,bad()}
                    used=used||valueHas(v)
                }
                if i.Callee!=0{
                    if !valueOK(i.Callee){return false,bad()}
                    used=used||valueHas(i.Callee)
                }
                for _,choice:=range i.SelectCases{
                    if !valueOK(choice.Channel)||choice.ChannelType==0||int(choice.ChannelType)>=len(p.Types){return false,bad()}
                    used=used||valueHas(choice.Channel)||has(typ(choice.ChannelType))
                    if choice.Send!=0{
                        if !valueOK(choice.Send){return false,bad()}
                        used=used||valueHas(choice.Send)
                    }
                }
                for _,pl:=range i.Places{
                    if pl==0||int(pl)>=len(f.Places)||f.Places[pl].ID!=pl{return false,bad()}
                    related,valid:=placeHas(pl)
                    if !valid{return false,bad()}
                    used=used||related
                }
                if i.Symbol!=0{
                    if int(i.Symbol)>=len(p.Symbols){return false,bad()}
                    used=used||has(typ(p.Symbols[i.Symbol].Type))
                }
                if !used{continue}
                switch i.Op{
                case IRBox,IRTypeAssert:
                    formatBox:=i.Op==IRBox&&len(i.Results)==1&&fmtBoxes[f][i.Results[0]]
                    if threaded||shared!=nil{return false,bad()}
                    if stockComposed&&!formatBox{
                        if !typedIRComplexStockEmptyInterfaceSite(p,f,i){return false,bad()}
                        if stockInterfaceCrossing==nil{
                            stockInterfaceCrossing=typedIRComplexStockInterfaceCrossings(p,interfaces,fmtBoxes)
                            if stockInterfaceCrossing==nil{return false,bad()}
                        }
                        if !typedIRComplexOrdinaryInterfaceSiteWithStock(p,interfaces,f,i,stockInterfaceCrossing){return false,bad()}
                    }else if !typedIRComplexOrdinaryInterfaceSite(p,interfaces,f,i,formatBox){return false,bad()}
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRTuple,IRExtract,
                    IRSliceView,IRLen,IRCap,IRMake,IRNew,IRComposite,IRCopy,IRClear,IRIsNil:
                case IRGo:
                    // Exact direct spawn descriptor and every sampled
                    // argument already joined above, even absent complex.
                    if !threaded{return false,bad()}
                case IRChanSend,IRChanRecv:
                    if !threaded||len(i.Inputs)==0||i.Type!=f.Values[i.Inputs[0]].Type{return false,bad()}
                    c,ok:=typedIRDirectComplexChannel(typ(i.Type));if !ok{return false,bad()}
                    elem:=func(v IRValueID)bool{return valueOK(v)&&types.Identical(typ(f.Values[v].Type),c.Elem())}
                    if i.Op==IRChanSend{
                        if c.Dir()==types.RecvOnly||len(i.Inputs)!=2||len(i.Results)!=0||!elem(i.Inputs[1]){return false,bad()}
                    }else{
                        if c.Dir()==types.SendOnly||len(i.Inputs)!=1||len(i.Results)>2||len(i.Results)>0&&!elem(i.Results[0]){return false,bad()}
                        if len(i.Results)==2{
                            status:=typ(f.Values[i.Results[1]].Type);if status==nil{return false,bad()}
                            b,ok:=status.Underlying().(*types.Basic);if !ok||b.Kind()!=types.Bool{return false,bad()}
                        }
                    }
                case IRAddress:
                    for _,id:=range i.Places{
                        if _,ok:=mapPlace(id);ok{return false,bad()}
                    }
                case IRMapLookup:
                    if len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)<1||len(i.Results)>2{return false,bad()}
                    m,ok:=mapPlace(i.Places[0])
                    if !ok||!types.Identical(m.Elem(),typ(f.Values[i.Results[0]].Type)){return false,bad()}
                    if len(i.Results)==1{
                        if i.Type!=f.Values[i.Results[0]].Type{return false,bad()}
                    }else{
                        status:=typ(f.Values[i.Results[1]].Type)
                        if status==nil{return false,bad()}
                        b,ok:=types.Unalias(status).Underlying().(*types.Basic)
                        if i.Type!=0||!ok||(b.Kind()!=types.Bool&&b.Kind()!=types.UntypedBool){return false,bad()}
                    }
                case IRDelete:
                    if len(i.Inputs)!=2||len(i.Results)!=0||len(i.Places)!=0||i.Symbol==0||
                        p.Symbols[i.Symbol].Object!=types.Universe.Lookup("delete"){return false,bad()}
                    m,ok:=mapType(typ(f.Values[i.Inputs[0]].Type))
                    if !ok||!types.Identical(m.Key(),typ(f.Values[i.Inputs[1]].Type)){return false,bad()}
                case IRMethodRef:
                    if !provedMethod{return false,bad()}
                case IRCall:
                    if provedMethod{break}
                    if i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return false,bad()}
                    s:=p.Symbols[i.Symbol]
                    if s.Kind==IRSymbolBuiltin{
                        switch s.Name{
                        case "complex","real","imag","print","println":
                        case "panic":
                            if worker||len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0{return false,bad()}
                            t:=typ(f.Values[i.Inputs[0]].Type)
                            if !types.Identical(t,types.Typ[types.Complex64])&&!types.Identical(t,types.Typ[types.Complex128]){return false,bad()}
                        case "close":
                            if !threaded||len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0{return false,bad()}
                            c,ok:=typedIRDirectComplexChannel(typ(f.Values[i.Inputs[0]].Type));if !ok||c.Dir()==types.RecvOnly{return false,bad()}
                        default:return false,bad()
                        }
                        if s.Object!=types.Universe.Lookup(s.Name){return false,bad()}
                    }else if s.Kind!=IRSymbolFunc||s.External||p.Function(s.ID)==nil{return false,bad()}
                default:return false,bad()
                }
            }
        }
    }
    if threaded&&!complexTransport&&(frozen==nil||complexChannelSelected||workerComplex){return false,bad()}
    if fmtReceipt!=nil{*fmtReceipt=fmtBoxes}
    if len(plainReceipt)==1&&plainReceipt[0]!=nil{*plainReceipt[0]=plainBoxes}
    return true,nil
}

func(e irRustEmitter) complexKind(id IRTypeID)types.BasicKind{
    if !e.complexScalars||id==0||int(id)>=len(e.p.Types){return types.Invalid}
    k:=typedIRComplexKind(e.p.Types[id].Go)
    base,err:=e.base(id)
    if err!=nil||base.Kind!=IRTypeBasic||base.Basic!=k||typedIRComplexKind(base.Go)!=k{return types.Invalid}
    return k
}
func(e irRustEmitter) complexRustType(id IRTypeID)(string,bool){
    switch e.complexKind(id){
    case types.Complex64:return "crate::go_complex_scalar::C64",true
    case types.Complex128,types.UntypedComplex:return "crate::go_complex_scalar::C128",true
    }
    return "",false
}

func(e irRustEmitter) complexConstant(id IRTypeID,v constant.Value)(string,bool,error){
    rt,ok:=e.complexRustType(id);if !ok{return "",false,nil}
    if v==nil{return "",true,fmt.Errorf("missing actual checked complex constant")}
    switch v.Kind(){case constant.Int,constant.Float,constant.Complex:default:return "",true,fmt.Errorf("invalid checked complex constant")}
    re,im:=constant.Real(v),constant.Imag(v)
    if e.complexKind(id)==types.Complex64{
        a,_:=constant.Float32Val(re);b,_:=constant.Float32Val(im)
        if math.IsInf(float64(a),0)||math.IsInf(float64(b),0){return "",true,fmt.Errorf("complex64 constant not representable")}
        return fmt.Sprintf("%s::new(f32::from_bits(0x%08xu32), f32::from_bits(0x%08xu32))",rt,math.Float32bits(a),math.Float32bits(b)),true,nil
    }
    a,_:=constant.Float64Val(re);b,_:=constant.Float64Val(im)
    if math.IsInf(a,0)||math.IsInf(b,0){return "",true,fmt.Errorf("complex128 constant not representable")}
    return fmt.Sprintf("%s::new(f64::from_bits(0x%016xu64), f64::from_bits(0x%016xu64))",rt,math.Float64bits(a),math.Float64bits(b)),true,nil
}
func(e irRustEmitter) complexUnary(op token.Token,t IRTypeID,x string)(string,bool,error){
    if _,ok:=e.complexRustType(t);!ok{return "",false,nil}
    switch op{
    case token.ADD:return x+".clone()",true,nil
    case token.SUB:return x+".neg()",true,nil
    }
    return "",true,fmt.Errorf("unsupported checked complex unary operator")
}
func(e irRustEmitter) complexBinary(op token.Token,l,r IRTypeID,a,b string)(string,bool,error){
    lt,lok:=e.complexRustType(l);rt,rok:=e.complexRustType(r)
    if !lok&&!rok{return "",false,nil}
    if !lok||!rok||lt!=rt||!types.Identical(e.p.Types[l].Go,e.p.Types[r].Go){return "",true,fmt.Errorf("different checked complex operand types")}
    if op==token.EQL||op==token.NEQ{return "("+a+" "+op.String()+" "+b+")",true,nil}
    method:=map[token.Token]string{token.ADD:"add",token.SUB:"sub",token.MUL:"mul",token.QUO:"div"}[op]
    if method==""{return "",true,fmt.Errorf("unsupported checked complex binary operator")}
    return a+"."+method+"("+b+")",true,nil
}
func(e irRustEmitter) complexConvert(i IRInstr,from,to IRTypeID,x string)(string,bool,error){
    a,aok:=e.complexRustType(from);b,bok:=e.complexRustType(to)
    if !aok&&!bok{return "",false,nil}
    if from==0||int(from)>=len(e.p.Types)||to==0||int(to)>=len(e.p.Types){return "",true,fmt.Errorf("invalid checked complex conversion identity")}
    source,target:=e.p.Types[from].Go,e.p.Types[to].Go
    if bok{
        if value,proved,err:=e.complexGenericConstantConversion(i,from,to);proved||err!=nil{
            if err!=nil{return "",true,err}
            return e.complexConstant(to,value)
        }
    }
    if !bok||!types.ConvertibleTo(source,target)&&!types.AssignableTo(source,target){return "",true,fmt.Errorf("unproved checked complex conversion")}
    // Exact untyped numeric constants use the destination rounding once,
    // not a pre-rounded complex128 temporary when narrowing to complex64.
    if base,ok:=types.Unalias(source).Underlying().(*types.Basic);ok&&base.Info()&types.IsUntyped!=0{
        if e.fn==nil||len(i.Inputs)!=1{return "",true,fmt.Errorf("missing checked complex constant producer")}
        var found *IRInstr
        for _,block:=range e.fn.Blocks{
            for _,candidate:=range block.Instrs{
                for _,v:=range candidate.Results{
                    if v==i.Inputs[0]{
                        if found!=nil||candidate.Op!=IRConst||len(candidate.Results)!=1{return "",true,fmt.Errorf("different checked complex constant producer")}
                        exact:=candidate;found=&exact
                    }
                }
            }
        }
        if found==nil{return "",true,fmt.Errorf("missing checked complex constant producer")}
        return e.complexConstant(to,found.Constant)
    }
    if !aok{return "",true,fmt.Errorf("nonconstant real to complex conversion is outside checked scope")}
    if a==b{return x+".clone()",true,nil}
    if e.complexKind(from)==types.Complex64&&e.complexKind(to)==types.Complex128{return x+".widen()",true,nil}
    if e.complexKind(from)==types.Complex128&&e.complexKind(to)==types.Complex64{return x+".narrow()",true,nil}
    return "",true,fmt.Errorf("unsupported checked complex conversion width")
}
func(e irRustEmitter) complexBuiltin(i IRInstr,s IRSymbol)(string,error){
    bad:=func()error{return irUnsupported(i.Span,"complex builtin differs from checked scalar operands/results")}
    if !e.complexScalars||s.Object!=types.Universe.Lookup(s.Name)||len(i.Results)!=1||i.Spread||i.Callee!=0{return "",bad()}
    result,err:=e.valueType(i.Results[0]);if err!=nil{return "",bad()}
    to:=e.value(i.Results[0])
    switch s.Name{
    case "complex":
        if len(i.Inputs)!=2{return "",bad()}
        rt,ok:=e.complexRustType(result);if !ok||e.complexKind(result)==types.UntypedComplex{return "",bad()}
        width:=types.Float64
        if e.complexKind(result)==types.Complex64{width=types.Float32}
        for _,id:=range i.Inputs{
            t,err:=e.valueType(id);if err!=nil{return "",bad()}
            b,err:=e.base(t);if err!=nil||b.Kind!=IRTypeBasic||b.Basic!=width{return "",bad()}
        }
        return fmt.Sprintf("%s = %s::new(%s, %s);\n",to,rt,e.value(i.Inputs[0]),e.value(i.Inputs[1])),nil
    case "real","imag":
        if len(i.Inputs)!=1{return "",bad()}
        t,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",bad()}
        kind:=e.complexKind(t);if kind!=types.Complex64&&kind!=types.Complex128{return "",bad()}
        width:=types.Float64;if kind==types.Complex64{width=types.Float32}
        b,err:=e.base(result);if err!=nil||b.Kind!=IRTypeBasic||b.Basic!=width{return "",bad()}
        field:="re";if s.Name=="imag"{field="im"}
        return fmt.Sprintf("%s = %s.%s;\n",to,e.value(i.Inputs[0]),field),nil
    }
    return "",bad()
}
