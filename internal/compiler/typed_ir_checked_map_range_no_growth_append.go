package compiler

import(
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// Independent ordinary no-growth proof for preallocated map collection.
// It authorizes only the existing impossible-growth append closure, not
// an allocator model, a frozen map, or a capacity-blind result.
type typedIRMapRangeNoGrowth struct{
    p *IRProgram
    f *IRFunction
    b *typedIRInstanceBindings
    src *Package
    places map[IRPlaceID]bool
    values map[IRValueID]bool
}
type typedIRMapRangeDescriptor struct{
    variable *types.Var
    slot IRSymbolID
    projected bool
    field int
    actual types.Type
    baseType types.Type
}
func(d *typedIRMapRangeNoGrowth) actual(t types.Type)types.Type{
    if t==nil{return nil}
    result,err:=d.b.Graph.ActualType(d.f.Instance,t)
    if err!=nil{return nil}
    return result
}
func(d *typedIRMapRangeNoGrowth) slot(v *types.Var)IRSymbolID{
    if v==nil||v.Pkg()!=d.src.Type||v.Parent()==d.src.Type.Scope(){return 0}
    slot:=d.b.locals[d.f.Instance][v]
    if slot==0||int(slot)>=len(d.p.Symbols){return 0}
    s:=d.p.Symbols[slot]
    actual:=d.actual(v.Type())
    if actual==nil||s.ID!=slot||s.Object!=v||s.External||s.Global||s.Package!=d.f.Package||
        s.Kind!=IRSymbolVar||s.Type==0||int(s.Type)>=len(d.p.Types)||d.p.Types[s.Type].Go==nil||
        !types.Identical(d.p.Types[s.Type].Go,actual){return 0}
    return slot
}
func(d *typedIRMapRangeNoGrowth) sameValue(id IRValueID,typ types.Type,span IRSpan)bool{
    return id!=0&&int(id)<len(d.f.Values)&&d.f.Values[id].ID==id&&
        d.f.Values[id].Span==span&&typ!=nil&&types.Identical(typedIRNoGrowthValueType(d.p,d.f,id),typ)
}
func(d *typedIRMapRangeNoGrowth) result(id IRValueID,typ types.Type,span IRSpan)bool{
    if d.values[id]||!d.sameValue(id,typ,span){return false}
    d.values[id]=true
    return true
}
func(d *typedIRMapRangeNoGrowth) place(id IRPlaceID,slot IRSymbolID,span IRSpan)bool{
    if id==0||int(id)>=len(d.f.Places)||d.places[id]||slot==0||int(slot)>=len(d.p.Symbols){return false}
    row:=d.f.Places[id]
    if !reflect.DeepEqual(row,IRPlace{ID:id,Kind:IRPlaceSymbol,Symbol:slot,Type:d.p.Symbols[slot].Type,Span:span}){return false}
    d.places[id]=true
    return true
}
func(d *typedIRMapRangeNoGrowth) descriptor(expr ast.Expr,sig *types.Signature) (typedIRMapRangeDescriptor,bool){
    var out typedIRMapRangeDescriptor
    if expr==nil||sig==nil{return out,false}
    source:=ast.Unparen(expr)
    actual:=d.actual(d.src.Info.TypeOf(source))
    if actual==nil{return out,false}
    if _,ok:=types.Unalias(actual).(*types.Map);!ok{return out,false}
    out.actual=actual
    switch x:=source.(type){
    case *ast.Ident:
        v:=typedIRNoGrowthObject(d.src.Info,x)
        slot:=d.slot(v)
        if slot==0||!types.Identical(d.actual(v.Type()),actual){return out,false}
        found:=false
        for j,formal:=range d.f.Params{
            if j>=sig.Params().Len(){return out,false}
            if formal==slot&&sig.Params().At(j)==v{found=true}
        }
        if !found{return out,false}
        out.variable,out.slot=v,slot
    case *ast.SelectorExpr:
        id,ok:=ast.Unparen(x.X).(*ast.Ident)
        if !ok{return out,false}
        v:=typedIRNoGrowthObject(d.src.Info,id)
        slot:=d.slot(v)
        if slot==0||sig.Recv()!=v||d.f.Receiver!=slot{return out,false}
        baseType:=d.actual(v.Type())
        if baseType==nil{return out,false}
        rec,ok:=baseType.Underlying().(*types.Struct)
        sel:=d.src.Info.Selections[x]
        if !ok||sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect()||len(sel.Index())!=1{return out,false}
        field:=sel.Index()[0]
        member,ok:=sel.Obj().(*types.Var)
        if !ok||field<0||field>=rec.NumFields()||rec.Field(field).Origin()!=member.Origin()||
            !types.Identical(rec.Field(field).Type(),actual){return out,false}
        out.variable,out.slot,out.projected,out.field,out.baseType=v,slot,true,field,baseType
    default:return out,false
    }
    return out,true
}
func(d *typedIRMapRangeNoGrowth) mapLoad(op IRInstr,expr ast.Expr,desc typedIRMapRangeDescriptor)(IRValueID,bool){
    span:=d.p.SpanNode(expr)
    if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||
        !d.result(op.Results[0],desc.actual,span){return 0,false}
    id,pid:=op.Results[0],op.Places[0]
    typ:=d.f.Values[id].Type
    if !reflect.DeepEqual(op,IRInstr{Op:IRLoad,Type:typ,Span:span,Results:[]IRValueID{id},Places:[]IRPlaceID{pid}}){return 0,false}
    if !desc.projected{
        return id,d.place(pid,desc.slot,span)
    }
    if pid==0||int(pid)>=len(d.f.Places)||d.places[pid]{return 0,false}
    sel,ok:=ast.Unparen(expr).(*ast.SelectorExpr)
    if !ok{return 0,false}
    place:=d.f.Places[pid]
    parent:=place.Parent
    if !reflect.DeepEqual(place,IRPlace{ID:pid,Kind:IRPlaceField,Parent:parent,Type:typ,Span:span,Field:[]int{desc.field}})||
        !d.place(parent,desc.slot,d.p.SpanNode(sel.X)){return 0,false}
    d.places[pid]=true
    return id,true
}
func(d *typedIRMapRangeNoGrowth) load(op IRInstr,expr ast.Expr,slot IRSymbolID,actual types.Type)(IRValueID,bool){
    span:=d.p.SpanNode(expr)
    if op.Op!=IRLoad||len(op.Results)!=1||len(op.Places)!=1||!d.result(op.Results[0],actual,span){return 0,false}
    id,pid:=op.Results[0],op.Places[0]
    if !reflect.DeepEqual(op,IRInstr{Op:IRLoad,Type:d.f.Values[id].Type,Span:span,Results:[]IRValueID{id},Places:[]IRPlaceID{pid}})||
        !d.place(pid,slot,span){return 0,false}
    return id,true
}
func(d *typedIRMapRangeNoGrowth) store(op IRInstr,n ast.Node,placeNode ast.Node,slot IRSymbolID,value IRValueID)bool{
    if op.Op!=IRStore||len(op.Places)!=1{return false}
    pid:=op.Places[0]
    return reflect.DeepEqual(op,IRInstr{Op:IRStore,Span:d.p.SpanNode(n),Inputs:[]IRValueID{value},Places:[]IRPlaceID{pid}})&&
        d.place(pid,slot,d.p.SpanNode(placeNode))
}
func(d *typedIRMapRangeNoGrowth) declaration(op IRInstr,n ast.Node,slot IRSymbolID)bool{
    return reflect.DeepEqual(op,IRInstr{Op:IRDeclare,Symbol:slot,Type:d.p.Symbols[slot].Type,Span:d.p.SpanNode(n)})
}
func typedIRMapRangeScalar(t types.Type)bool{
    basic,ok:=types.Unalias(t).(*types.Basic)
    return ok&&basic.Info()&types.IsUntyped==0&&basic.Kind()!=types.Uintptr&&
        basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)!=0
}

// Do not infer absence of concurrent mutation just from this loop's
// source. Reuse the whole checked nonasync graph and independently
// sealed synchronous stock leaves; any other imported owner fails
// closed in this initial ordinary command profile. No new provider or
// panic/unwind permission is conferred here.
func typedIRMapRangeNoGrowthGraph(p *IRProgram,q *typedIRInterfacePlanner,src *Package,owner IRPackageID)bool{
    if src==nil||src.Type==nil||!typedIRPlainPanicCallbackFreeComposition(p,q){return false}
    imported:=map[*types.Package]bool{}
    for _,pkg:=range src.Type.Imports(){
        if pkg==nil{return false}
        var safe bool
        switch pkg.Path(){
        case "fmt":safe=typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,pkg)
        case "sort":safe=typedIRCallbackFreeOrderedSortLeaf(p,q,src.Type,pkg,true)
        case "math":safe=typedIRPlainPanicNaNLeaf(p,q,src.Type,pkg)
        }
        if !safe{return false}
        imported[pkg]=true
    }
    for _,f:=range p.Functions{
        if f==nil||f.Package!=owner{return false}
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Symbol==0{continue}
            if int(op.Symbol)>=len(p.Symbols){return false}
            obj:=p.Symbols[op.Symbol].Object
            if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg()!=src.Type&&!imported[obj.Pkg()]{return false}
        }}
        for _,place:=range f.Places[1:]{
            if place.Symbol==0{continue}
            if int(place.Symbol)>=len(p.Symbols){return false}
            obj:=p.Symbols[place.Symbol].Object
            if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg()!=src.Type&&!imported[obj.Pkg()]{return false}
        }
    }
    return true
}

func(e irRustEmitter) checkedOrdinaryMapRangeNoGrowthAppend(i IRInstr)*typedIRCheckedNoGrowthAppendProof{
    p,f:=e.p,e.fn
    if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.Entry==0||len(p.TestRoots)!=0||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
        e.sharedPointers!=nil||e.interfaces==nil||e.interfaces.familyBindings==nil||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Decl==nil||f.Body!=f.Decl.Body||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||
        i.Op!=IRAppend||!typedIRNoGrowthPlainOp(i)||!typedIRNoGrowthIRBuiltin(p,i,"append")||
        len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||
        verifyTypedIRFunction(p,f)!=nil{return nil}
    b:=e.interfaces.familyBindings
    if b.Program!=p||b.Graph==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return nil}
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin==nil||inst.Decl!=f.Decl||inst.Package==nil||inst.Package!=p.SourcePackage(f.Package)||
        inst.Package.Type==nil||inst.Package.Type.Name()!="main"||inst.Package.Info==nil||inst.Signature==nil{return nil}
    src:=inst.Package
    signature,ok:=inst.Origin.Type().(*types.Signature)
    if !ok||signature.Variadic()||signature.Results().Len()!=1||signature.Results().At(0).Name()!=""||
        len(f.Params)!=signature.Params().Len()||inst.Signature.Results().Len()!=1||f.Decl.Body==nil||len(f.Decl.Body.List)!=3{return nil}
    d:=&typedIRMapRangeNoGrowth{p:p,f:f,b:b,src:src,places:map[IRPlaceID]bool{},values:map[IRValueID]bool{}}
    info:=src.Info
    init,dst:=typedIRPrivateAppendSingleShort(info,f.Decl.Body.List[0])
    loop,yes:=f.Decl.Body.List[1].(*ast.RangeStmt)
    ret,wantReturn:=f.Decl.Body.List[2].(*ast.ReturnStmt)
    if init==nil||dst==nil||!yes||!wantReturn||loop.Tok!=token.DEFINE||loop.Body==nil||
        len(loop.Body.List)!=1||len(ret.Results)!=1||typedIRNoGrowthObject(info,ret.Results[0])!=dst{return nil}
    fresh,err:=typedIRLoopFresh(src,loop)
    if err!=nil||!fresh{return nil}
    makeCall,ok:=ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
    if !ok||!typedIRNoGrowthBuiltin(info,makeCall,"make")||len(makeCall.Args)!=3{return nil}
    zero,ok:=typedIRNoGrowthLiteral(info,makeCall.Args[1])
    if !ok||zero!=0{return nil}
    capacity,ok:=ast.Unparen(makeCall.Args[2]).(*ast.CallExpr)
    if !ok||!typedIRNoGrowthBuiltin(info,capacity,"len")||len(capacity.Args)!=1{return nil}
    first,ok:=d.descriptor(capacity.Args[0],signature)
    second,yes:=d.descriptor(loop.X,signature)
    if !ok||!yes||first.variable!=second.variable||first.slot!=second.slot||
        first.projected!=second.projected||first.field!=second.field||
        !types.Identical(first.actual,second.actual){return nil}
    mapType:=types.Unalias(first.actual).(*types.Map)
    arity:=1
    selected:=loop.Key
    elem:=mapType.Key()
    if loop.Value!=nil{
        blank,ok:=ast.Unparen(loop.Key).(*ast.Ident)
        if !ok||blank.Name!="_"{return nil}
        arity=2
        selected=loop.Value
        elem=mapType.Elem()
    }
    id,ok:=ast.Unparen(selected).(*ast.Ident)
    if !ok||id.Name=="_"||!typedIRMapRangeScalar(elem){return nil}
    rangeVar,_:=info.Defs[id].(*types.Var)
    dstSlot,rangeSlot:=d.slot(dst),d.slot(rangeVar)
    slice:=d.actual(dst.Type())
    if slice==nil||dstSlot==0||rangeSlot==0||dstSlot==rangeSlot||
        !types.Identical(d.actual(rangeVar.Type()),elem){return nil}
    sl,ok:=types.Unalias(slice).(*types.Slice)
    if !ok||!types.Identical(sl.Elem(),elem)||!types.Identical(d.actual(info.TypeOf(makeCall)),slice)||
        !types.Identical(d.actual(info.TypeOf(makeCall.Args[0])),slice)||
        !types.Identical(inst.Signature.Results().At(0).Type(),slice){return nil}
    assign,ok:=loop.Body.List[0].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||
        typedIRNoGrowthObject(info,assign.Lhs[0])!=dst{return nil}
    appendCall,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    if !ok||!typedIRNoGrowthBuiltin(info,appendCall,"append")||len(appendCall.Args)!=2||
        typedIRNoGrowthObject(info,appendCall.Args[0])!=dst||typedIRNoGrowthObject(info,appendCall.Args[1])!=rangeVar||
        !types.Identical(d.actual(info.TypeOf(appendCall)),slice)||p.SpanNode(appendCall)!=i.Span{return nil}

    // Exact lowered source: preheader, iterator next, body, done.
    // The selected descriptor reads are separate actual loads of the
    // same checked formal/field, with no intervening map mutation.
    if len(f.Blocks)!=5||f.Entry==0||int(f.Entry)>=len(f.Blocks){return nil}
    entry:=f.Blocks[f.Entry]
    if len(entry.Instrs)!=8||entry.Term.Kind!=IRJump||len(entry.Term.Targets)!=1||len(entry.Term.Inputs)!=0||
        entry.Term.UseResultSlots||entry.Term.Span!=p.SpanNode(loop){return nil}
    nextID:=entry.Term.Targets[0]
    if nextID==0||nextID==f.Entry||int(nextID)>=len(f.Blocks){return nil}
    next:=f.Blocks[nextID]
    if len(next.Instrs)!=1||next.Term.Kind!=IRBranch||len(next.Term.Targets)!=2||len(next.Term.Inputs)!=1||
        next.Term.UseResultSlots||next.Term.Span!=p.SpanNode(loop){return nil}
    bodyID,doneID:=next.Term.Targets[0],next.Term.Targets[1]
    if bodyID==0||doneID==0||bodyID==doneID||bodyID==nextID||doneID==nextID||bodyID==f.Entry||doneID==f.Entry||
        int(bodyID)>=len(f.Blocks)||int(doneID)>=len(f.Blocks)||e.block!=bodyID||e.instructionIndex!=4{return nil}
    body,done:=f.Blocks[bodyID],f.Blocks[doneID]
    if len(body.Instrs)!=6||!reflect.DeepEqual(body.Instrs[4],i)||body.Term.Kind!=IRJump||
        len(body.Term.Inputs)!=0||len(body.Term.Targets)!=1||body.Term.Targets[0]!=nextID||
        body.Term.UseResultSlots||body.Term.Span!=p.SpanNode(loop)||len(done.Instrs)!=1||done.Term.Kind!=IRReturn||
        len(done.Term.Inputs)!=1||len(done.Term.Targets)!=0||done.Term.UseResultSlots||done.Term.Span!=p.SpanNode(ret){return nil}
    rows:=entry.Instrs
    intType:=types.Typ[types.Int]
    z:=rows[0]
    if len(z.Results)!=1||!d.result(z.Results[0],intType,p.SpanNode(makeCall.Args[1])){return nil}
    zrow,ok:=typedIRNoGrowthConst(p,f,z.Results[0],makeCall.Args[1],0)
    if !ok||zrow.block!=entry.ID||zrow.index!=0{return nil}
    mapForLen,ok:=d.mapLoad(rows[1],capacity.Args[0],first)
    if !ok{return nil}
    lenOp:=rows[2]
    if len(lenOp.Results)!=1||!d.result(lenOp.Results[0],intType,p.SpanNode(capacity))||
        !typedIRNoGrowthIRBuiltin(p,lenOp,"len")||
        !reflect.DeepEqual(lenOp,IRInstr{Op:IRLen,Symbol:lenOp.Symbol,Type:f.Values[lenOp.Results[0]].Type,
            Span:p.SpanNode(capacity),Inputs:[]IRValueID{mapForLen},Results:lenOp.Results}){return nil}
    makeOp:=rows[3]
    if len(makeOp.Results)!=1||!d.result(makeOp.Results[0],slice,p.SpanNode(makeCall))||!typedIRNoGrowthIRBuiltin(p,makeOp,"make")||
        !reflect.DeepEqual(makeOp,IRInstr{Op:IRMake,Symbol:makeOp.Symbol,Type:p.Symbols[dstSlot].Type,Span:p.SpanNode(makeCall),
            Inputs:[]IRValueID{z.Results[0],lenOp.Results[0]},Results:makeOp.Results})||
        !d.declaration(rows[4],init,dstSlot)||!d.store(rows[5],init,init.Lhs[0],dstSlot,makeOp.Results[0]){return nil}
    mapForRange,ok:=d.mapLoad(rows[6],loop.X,second)
    if !ok||mapForLen==mapForRange{return nil}
    start:=rows[7]
    if start.Type==0||int(start.Type)>=len(p.Types)||len(start.Results)!=1||
        start.Results[0]==0||int(start.Results[0])>=len(f.Values)||d.values[start.Results[0]]{return nil}
    state:=p.Types[start.Type]
    stateID:=start.Results[0]
    if state.Kind!=IRTypeRangeState||state.RangeSource!=f.Values[mapForRange].Type||
        f.Values[stateID].ID!=stateID||f.Values[stateID].Type!=start.Type||f.Values[stateID].Span!=p.SpanNode(loop)||
        !reflect.DeepEqual(start,IRInstr{Op:IRRangeInit,Type:start.Type,Span:p.SpanNode(loop),Index:arity,
            Inputs:[]IRValueID{mapForRange},Results:[]IRValueID{stateID}}){return nil}
    d.values[stateID]=true
    advance:=next.Instrs[0]
    if len(advance.Results)!=arity+1||
        !reflect.DeepEqual(advance,IRInstr{Op:IRRangeNext,Type:start.Type,Span:p.SpanNode(loop),Index:arity,
            Inputs:[]IRValueID{stateID},Results:advance.Results})||
        !d.result(advance.Results[0],types.Typ[types.Bool],p.SpanNode(loop))||
        !d.result(advance.Results[1],mapType.Key(),p.SpanNode(loop))||
        f.Values[advance.Results[1]].Type!=state.RangeKey||next.Term.Inputs[0]!=advance.Results[0]{return nil}
    if arity==2&&(!d.result(advance.Results[2],mapType.Elem(),p.SpanNode(loop))||
        f.Values[advance.Results[2]].Type!=state.RangeValue){return nil}
    if !d.declaration(body.Instrs[0],loop,rangeSlot)||
        !d.store(body.Instrs[1],loop,loop,rangeSlot,advance.Results[arity]){return nil}
    dstRead,ok:=d.load(body.Instrs[2],appendCall.Args[0],dstSlot,slice)
    elemRead,yes:=d.load(body.Instrs[3],appendCall.Args[1],rangeSlot,elem)
    if !ok||!yes||!d.result(i.Results[0],slice,p.SpanNode(appendCall))||
        !reflect.DeepEqual(i,IRInstr{Op:IRAppend,Symbol:i.Symbol,Type:p.Symbols[dstSlot].Type,Span:p.SpanNode(appendCall),
            Inputs:[]IRValueID{dstRead,elemRead},Results:i.Results})||
        !d.store(body.Instrs[5],assign,assign.Lhs[0],dstSlot,i.Results[0]){return nil}
    returned,ok:=d.load(done.Instrs[0],ret.Results[0],dstSlot,slice)
    if !ok||done.Term.Inputs[0]!=returned||len(d.places)!=len(f.Places)-1||len(d.values)!=len(f.Values)-1||
        !typedIRMapRangeNoGrowthGraph(p,e.interfaces,src,f.Package){return nil}
    return &typedIRCheckedNoGrowthAppendProof{Status:"checked_actual_preallocated_map_range_no_growth_append_no_allocator_authority",
        Frame:f.Instance,AppendBlock:bodyID,AppendInstruction:e.instructionIndex,SliceSlot:dstSlot,Added:1,
        MapRange:true,RangeMapSlot:first.slot,RangeProjected:first.projected,RangeFieldIndex:first.field,
        RangeInitBlock:entry.ID,RangeNextBlock:nextID,RangeSelectedValue:arity==2}
}
