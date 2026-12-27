package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// First ordinary AppendUvarint scope: one actual checked immutable
// []byte formal, an exact no-growth capacity guard, one canonical
// direct true return, and the unchanged original false return. This
// does not grant arbitrary dynamic views or a growth/capacity policy.
type typedIRAppendUvarintGuardSource struct{
    branch *ast.IfStmt
    comparison,subtract *ast.BinaryExpr
    capacity,length *ast.CallExpr
    yes,no *ast.ReturnStmt
    capArg,lenArg,appendArg,falseArg *ast.Ident
    descriptor *types.Var
}

func typedIRAppendUvarintSource(owner *Package,f *IRFunction,source *ast.CallExpr)(typedIRAppendUvarintGuardSource,bool){
    var result typedIRAppendUvarintGuardSource
    if owner==nil||owner.Info==nil||f==nil||f.Body==nil||source==nil||
        len(source.Args)!=2||source.Ellipsis.IsValid()||len(f.Body.List)!=2{return result,false}
    info:=owner.Info
    appendArg,ok:=ast.Unparen(source.Args[0]).(*ast.Ident)
    if !ok{return result,false}
    descriptor,ok:=info.Uses[appendArg].(*types.Var)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||descriptor==nil||!types.Identical(descriptor.Type(),byts)||!types.Identical(info.TypeOf(source),byts){
        return result,false
    }
    branch,ok:=f.Body.List[0].(*ast.IfStmt)
    no,yes:=f.Body.List[1].(*ast.ReturnStmt)
    if !ok||!yes||branch.Init!=nil||branch.Else!=nil||branch.Body==nil||len(branch.Body.List)!=1||
        len(no.Results)!=1{return result,false}
    trueReturn,ok:=branch.Body.List[0].(*ast.ReturnStmt)
    falseArg,yes:=ast.Unparen(no.Results[0]).(*ast.Ident)
    if !ok||!yes||len(trueReturn.Results)!=1||ast.Unparen(trueReturn.Results[0])!=source||
        info.Uses[falseArg]!=descriptor{return result,false}
    comparison,ok:=ast.Unparen(branch.Cond).(*ast.BinaryExpr)
    if !ok||comparison.Op!=token.GEQ||!typedIRPutUvarintSuffixConstant(info,comparison.Y,10){return result,false}
    subtract,ok:=ast.Unparen(comparison.X).(*ast.BinaryExpr)
    if !ok||subtract.Op!=token.SUB||!types.Identical(info.TypeOf(subtract),types.Typ[types.Int]){return result,false}
    builtin:=func(expr ast.Expr,name string)(*ast.CallExpr,*ast.Ident,bool){
        call,ok:=ast.Unparen(expr).(*ast.CallExpr)
        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(info.TypeOf(call),types.Typ[types.Int]){
            return nil,nil,false
        }
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        arg,yes:=ast.Unparen(call.Args[0]).(*ast.Ident)
        if !ok||!yes||info.Uses[id]!=types.Universe.Lookup(name)||info.Uses[arg]!=descriptor{return nil,nil,false}
        return call,arg,true
    }
    capacity,capArg,ok:=builtin(subtract.X,"cap")
    length,lenArg,yes:=builtin(subtract.Y,"len")
    if !ok||!yes{return result,false}
    count:=0
    wrong:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==descriptor{
            count++
            if id!=capArg&&id!=lenArg&&id!=appendArg&&id!=falseArg{wrong=true}
        }
        return true
    })
    if wrong||count!=4{return result,false}
    return typedIRAppendUvarintGuardSource{branch:branch,comparison:comparison,subtract:subtract,
        capacity:capacity,length:length,yes:trueReturn,no:no,capArg:capArg,lenArg:lenArg,
        appendArg:appendArg,falseArg:falseArg,descriptor:descriptor},true
}

func typedIRAppendUvarintFormal(p *IRProgram,f *IRFunction,owner *Package,descriptor *types.Var)(typedIRPutUvarintSuffixSlot,bool){
    var selected typedIRPutUvarintSuffixSlot
    sourceFn,ok:=owner.Info.Defs[f.Decl.Name].(*types.Func)
    if !ok||sourceFn==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=sourceFn{
        return selected,false
    }
    signature,ok:=sourceFn.Type().(*types.Signature)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||signature.Recv()!=nil||signature.Variadic()||signature.TypeParams()!=nil&&signature.TypeParams().Len()!=0||
        signature.Params().Len()!=len(f.Params)||signature.Results().Len()!=1||signature.Results().At(0).Name()!=""||
        !types.Identical(signature.Results().At(0).Type(),byts){return selected,false}
    for j,id:=range f.Params{
        if signature.Params().At(j)==descriptor{
            if selected.id!=0{return selected,false}
            selected=typedIRPutUvarintSuffixSlot{id:id,original:descriptor}
        }
    }
    return selected,selected.valid(p,f)
}

type typedIRAppendUvarintGuardProof struct{
    source *ast.CallExpr
    slot typedIRPutUvarintSuffixSlot
    entry,falseBlock,falseReturn IRBlockID
    points []typedIRPutUvarintPoint
    places []IRPlaceID
}

func(a *typedIRAppendUvarintGuardProof) physical(q *typedIRVarintProvider,frame *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint)bool{
    if a==nil||q==nil||q.program==nil||frame==nil||!frame.physical(at)||a.source==nil||
        frame.sourceCalls[at.op.Span]!=a.source||a.entry!=frame.function.Entry{return false}
    f,p:=frame.function,q.program
    if !a.slot.valid(p,f){return false}
    owner,ok:=q.putGuardOwners[a.slot.id]
    if !ok||owner.frame!=f||owner.multiple{return false}
    for _,id:=range []IRBlockID{a.entry,at.block,a.falseBlock,a.falseReturn}{
        if id==0||int(id)>=len(f.Blocks)||int(id)>=len(frame.actual.Blocks)||
            !reflect.DeepEqual(f.Blocks[id].Term,frame.actual.Blocks[id].Term){return false}
    }
    for _,id:=range a.places{
        if id==0||int(id)>=len(f.Places)||int(id)>=len(frame.actual.Places)||
            !reflect.DeepEqual(f.Places[id],frame.actual.Places[id]){return false}
    }
    for _,point:=range a.points{
        if !frame.physical(point){return false}
        for _,ids:=range [][]IRValueID{point.op.Inputs,point.op.Results}{
            for _,id:=range ids{
                if id==0||int(id)>=len(f.Values)||int(id)>=len(frame.actual.Values)||
                    !reflect.DeepEqual(f.Values[id],frame.actual.Values[id]){return false}
            }
        }
    }
    return true
}

func(q *typedIRVarintProvider) appendSufficientGuard(f *IRFunction,block IRBlockID,index int,call IRInstr,fn *types.Func)bool{
    if q==nil||q.program==nil||f==nil||fn==nil{return false}
    frame:=q.putIndexes[f]
    at:=typedIRPutUvarintPoint{block,index,call}
    if !frame.matches(q,f)||frame.canonical!=fn||len(frame.sites)!=1||
        !frame.sites[typedIRPutUvarintSite{block,index}]||!frame.physical(at){return false}
    if !frame.appendGuardChecked{
        frame.appendGuardChecked=true
        receipt:=&typedIRAppendUvarintGuardProof{}
        if q.proveAppendSufficientGuard(frame,at,fn,receipt){frame.appendGuard=receipt}
    }
    return frame.appendGuard!=nil&&frame.appendGuard.physical(q,frame,at)
}

func(q *typedIRVarintProvider) proveAppendSufficientGuard(frame *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint,fn *types.Func,receipt *typedIRAppendUvarintGuardProof)bool{
    if q==nil||q.program==nil||frame==nil||receipt==nil||fn==nil{return false}
    f,p,call:=frame.function,q.program,at.op
    if f==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(call.Inputs)!=2||len(call.Results)!=1||f.Entry==0||int(f.Entry)>=len(f.Blocks)||
        at.block==f.Entry||int(at.block)>=len(f.Blocks){return false}
    if p.IntBits!=64||p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||
        p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{return false}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return false}
    source:=frame.sourceCalls[call.Span]
    if source==nil||p.Span(f.File,source)!=call.Span{return false}
    selection,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
    if !ok||owner.Info.Selections[selection]!=nil||owner.Info.Uses[selection.Sel]!=fn{return false}
    shape,ok:=typedIRAppendUvarintSource(owner,f,source)
    if !ok{return false}
    slot,ok:=typedIRAppendUvarintFormal(p,f,owner,shape.descriptor)
    if !ok||!typedIRPutUvarintGuardPlaceAncestry(f.Places,slot.id){return false}

    entry:=f.Blocks[f.Entry].Term
    if entry.Kind!=IRBranch||len(entry.Inputs)!=1||len(entry.Targets)!=2||
        entry.Targets[0]!=at.block||entry.Targets[1]==at.block||
        entry.Span!=p.Span(f.File,shape.branch){return false}
    falseID:=entry.Targets[1]
    if falseID==0||falseID==f.Entry||falseID==at.block||int(falseID)>=len(f.Blocks){return false}
    falseBlock:=f.Blocks[falseID]
    if len(falseBlock.Instrs)!=0||falseBlock.Term.Kind!=IRJump||len(falseBlock.Term.Inputs)!=0||
        len(falseBlock.Term.Targets)!=1{return false}
    doneID:=falseBlock.Term.Targets[0]
    if doneID==0||doneID==f.Entry||doneID==at.block||doneID==falseID||int(doneID)>=len(f.Blocks){return false}
    inYes,inFalse,inDone:=0,0,0
    for _,block:=range f.Blocks[1:]{
        for j,target:=range block.Term.Targets{
            switch target{
            case at.block:
                if block.ID!=f.Entry||j!=0{return false};inYes++
            case falseID:
                if block.ID!=f.Entry||j!=1{return false};inFalse++
            case doneID:
                if block.ID!=falseID||j!=0{return false};inDone++
            }
        }
    }
    if inYes!=1||inFalse!=1||inDone!=1{return false}
    ret:=f.Blocks[at.block]
    if at.index!=len(ret.Instrs)-1||ret.Term.Kind!=IRReturn||ret.Term.UseResultSlots||
        len(ret.Term.Inputs)!=1||ret.Term.Inputs[0]!=call.Results[0]||len(ret.Term.Targets)!=0||
        ret.Term.Span!=p.Span(f.File,shape.yes){return false}
    done:=f.Blocks[doneID]
    if len(done.Instrs)!=1||done.Term.Kind!=IRReturn||done.Term.UseResultSlots||
        len(done.Term.Inputs)!=1||len(done.Term.Targets)!=0||done.Term.Span!=p.Span(f.File,shape.no){return false}

    wholeLoad:=func(value IRValueID,expr *ast.Ident)(typedIRPutUvarintPoint,bool){
        point,ok:=frame.producer(value)
        op:=point.op
        if !ok||op.Op!=IRLoad||!typedIRPutUvarintPlain(op)||op.Constant!=nil||op.BoundMask!=0||
            len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=value||len(op.Places)!=1||
            op.Places[0]==0||int(op.Places[0])>=len(f.Places)||op.Span!=p.Span(f.File,expr)||
            !q.valueMatches(f,value,slot.original.Type())||op.Type!=f.Values[value].Type{return point,false}
        place:=f.Places[op.Places[0]]
        return point,place.ID==op.Places[0]&&place.Kind==IRPlaceSymbol&&place.Symbol==slot.id&&
            place.Type==p.Symbols[slot.id].Type&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    comparison,ok:=frame.producer(entry.Inputs[0])
    cmp:=comparison.op
    cmpPlain:=cmp;cmpPlain.Token=token.ILLEGAL
    checked:=owner.Info.TypeOf(shape.comparison)
    if !ok||checked==nil||(!types.Identical(checked,types.Typ[types.Bool])&&!types.Identical(checked,types.Typ[types.UntypedBool]))||
        comparison.block!=f.Entry||cmp.Op!=IRBinary||cmp.Token!=token.GEQ||
        !typedIRPutUvarintPlain(cmpPlain)||cmp.Constant!=nil||cmp.BoundMask!=0||len(cmp.Places)!=0||
        len(cmp.Inputs)!=2||len(cmp.Results)!=1||cmp.Results[0]!=entry.Inputs[0]||
        cmp.Span!=p.Span(f.File,shape.comparison)||!q.valueMatches(f,cmp.Results[0],checked)||
        cmp.Type==0||int(cmp.Type)>=len(p.Types)||p.Types[cmp.Type].Go==nil||
        !types.Identical(p.Types[cmp.Type].Go,checked)||f.Values[cmp.Results[0]].Type!=cmp.Type{return false}
    subtract,ok:=frame.producer(cmp.Inputs[0])
    sub:=subtract.op
    subPlain:=sub;subPlain.Token=token.ILLEGAL
    if !ok||subtract.block!=f.Entry||subtract.index>=comparison.index||sub.Op!=IRBinary||
        sub.Token!=token.SUB||!typedIRPutUvarintPlain(subPlain)||sub.Constant!=nil||sub.BoundMask!=0||
        len(sub.Places)!=0||len(sub.Inputs)!=2||len(sub.Results)!=1||sub.Results[0]!=cmp.Inputs[0]||
        sub.Span!=p.Span(f.File,shape.subtract)||!q.valueMatches(f,sub.Results[0],types.Typ[types.Int])||
        sub.Type!=f.Values[sub.Results[0]].Type{return false}
    checkBuiltin:=func(value IRValueID,node *ast.CallExpr,op IROp,name string)(typedIRPutUvarintPoint,bool){
        point,ok:=frame.producer(value)
        i:=point.op
        plain:=i;plain.Symbol=0
        if !ok||point.block!=f.Entry||i.Op!=op||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
            p.Symbols[i.Symbol].Object!=types.Universe.Lookup(name)||!typedIRPutUvarintPlain(plain)||
            i.Constant!=nil||i.BoundMask!=0||len(i.Inputs)!=1||len(i.Results)!=1||i.Results[0]!=value||
            len(i.Places)!=0||i.Span!=p.Span(f.File,node)||!q.valueMatches(f,value,types.Typ[types.Int])||
            i.Type!=f.Values[value].Type{return point,false}
        return point,true
    }
    capacity,ok:=checkBuiltin(sub.Inputs[0],shape.capacity,IRCap,"cap")
    length,yes:=checkBuiltin(sub.Inputs[1],shape.length,IRLen,"len")
    if !ok||!yes||capacity.index>=length.index||length.index>=subtract.index{return false}
    capLoad,ok:=wholeLoad(capacity.op.Inputs[0],shape.capArg)
    lenLoad,yes:=wholeLoad(length.op.Inputs[0],shape.lenArg)
    if !ok||!yes||capLoad.block!=f.Entry||lenLoad.block!=f.Entry||
        capLoad.index>=capacity.index||capacity.index>=lenLoad.index||lenLoad.index>=length.index{return false}
    ten,ok:=frame.producer(cmp.Inputs[1])
    if !ok||ten.block!=f.Entry||ten.index<=subtract.index||ten.index>=comparison.index||
        !typedIRPutUvarintConst(p,f,ten,cmp.Inputs[1],ast.Unparen(shape.comparison.Y))||
        !q.valueMatches(f,cmp.Inputs[1],types.Typ[types.Int]){return false}
    n,ok:=constant.Int64Val(ten.op.Constant)
    if !ok||n!=10{return false}

    // A valid Go slice has 0<=len<=cap<=MaxInt. Thus the sampled
    // cap-len is nonnegative with no signed overflow. Its true edge
    // proves room for all at most ten original uint64 varint appends.
    appendLoad,ok:=wholeLoad(call.Inputs[0],shape.appendArg)
    falseLoad,yes:=wholeLoad(done.Term.Inputs[0],shape.falseArg)
    if !ok||!yes||appendLoad.block!=at.block||appendLoad.index>=at.index||
        falseLoad.block!=doneID||falseLoad.index!=0{return false}
    scalar,ok:=frame.producer(call.Inputs[1])
    if !ok||scalar.block!=at.block||scalar.index<=appendLoad.index||scalar.index>=at.index||
        scalar.op.Span!=p.Span(f.File,ast.Unparen(source.Args[1]))||
        len(scalar.op.Results)!=1||scalar.op.Results[0]!=call.Inputs[1]{return false}

    // All accesses of the checked original local descriptor are these
    // four exact whole loads. The false path returns its unchanged
    // original header; no rebind, derived place, capture or alias is
    // granted to the local slot itself.
    loads:=[]typedIRPutUvarintPoint{capLoad,lenLoad,appendLoad,falseLoad}
    placeUses:=map[typedIRPutUvarintSite]IRPlaceID{}
    var places []IRPlaceID
    for _,load:=range loads{
        site:=typedIRPutUvarintSite{load.block,load.index}
        if _,exists:=placeUses[site];exists{return false}
        id:=load.op.Places[0];placeUses[site]=id;places=append(places,id)
    }
    used:=0
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Symbol==slot.id{return false}
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return false}
                if f.Places[id].Symbol!=slot.id{continue}
                if i.Op!=IRLoad||len(i.Places)!=1||placeUses[typedIRPutUvarintSite{block.ID,j}]!=id{return false}
                used++
            }
        }
    }
    if used!=len(loads){return false}
    want:=map[IRValueID]typedIRPutUvarintSuffixUse{}
    expect:=func(v IRValueID,use typedIRPutUvarintSuffixUse)bool{
        if v==0{return false};if _,exists:=want[v];exists{return false};want[v]=use;return true
    }
    input:=func(from,to typedIRPutUvarintPoint,k int)bool{
        return expect(from.op.Results[0],typedIRPutUvarintSuffixUse{block:to.block,index:to.index,input:k})
    }
    if !input(capLoad,capacity,0)||!input(lenLoad,length,0)||!input(capacity,subtract,0)||
        !input(length,subtract,1)||!input(subtract,comparison,0)||!input(ten,comparison,1)||
        !expect(cmp.Results[0],typedIRPutUvarintSuffixUse{block:f.Entry,term:true})||
        !input(appendLoad,at,0)||!input(scalar,at,1)||
        !expect(call.Results[0],typedIRPutUvarintSuffixUse{block:at.block,term:true})||
        !expect(falseLoad.op.Results[0],typedIRPutUvarintSuffixUse{block:doneID,term:true})||
        !typedIRPutUvarintSuffixUses(f,want){return false}

    if q.putGuardOwners==nil{q.putGuardOwners=typedIRPutUvarintGuardOwners(p)}
    ownerRow,ok:=q.putGuardOwners[slot.id]
    if !ok||ownerRow.frame!=f||ownerRow.multiple{return false}
    *receipt=typedIRAppendUvarintGuardProof{source:source,slot:slot,entry:f.Entry,falseBlock:falseID,falseReturn:doneID,
        points:[]typedIRPutUvarintPoint{capLoad,capacity,lenLoad,length,subtract,ten,comparison,appendLoad,scalar,falseLoad},
        places:places}
    return true
}
