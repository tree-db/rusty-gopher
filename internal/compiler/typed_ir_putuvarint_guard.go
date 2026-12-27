package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// The first whole-formal guard scope permits exactly one canonical Put
// site in a concrete frame, proved once on its already sealed index.
// It neither infers a dynamic subview length nor grants a short write.
type typedIRPutUvarintGuardOwner struct{
    frame *IRFunction
    multiple bool
}

// Build the cross-frame symbol ownership/reference census once per
// actual provider transaction. Unrelated slots may have many owners;
// the selected local descriptor must have exactly its own frame.
func typedIRPutUvarintGuardOwners(p *IRProgram)map[IRSymbolID]typedIRPutUvarintGuardOwner{
    if p==nil{return nil}
    rows:=map[IRSymbolID]typedIRPutUvarintGuardOwner{}
    add:=func(f *IRFunction,id IRSymbolID)bool{
        if id==0{return true}
        if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
        row,ok:=rows[id]
        if !ok{row.frame=f}else if row.frame!=f{row.multiple=true}
        rows[id]=row
        return true
    }
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0||!add(f,f.Receiver){return nil}
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
            for _,id:=range ids{if !add(f,id){return nil}}
        }
        for _,place:=range f.Places{if !add(f,place.Symbol){return nil}}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if !add(f,i.Symbol){return nil}}}
    }
    return rows
}

func(q *typedIRVarintProvider) recheckPutGuardOwners()bool{
    if q.putGuardOwners==nil{return true}
    live:=typedIRPutUvarintGuardOwners(q.program)
    if live==nil||len(live)!=len(q.putGuardOwners){return false}
    for id,saved:=range q.putGuardOwners{
        actual,ok:=live[id]
        if !ok||actual!=saved{return false}
    }
    return true
}

type typedIRPutUvarintGuardProof struct{
    source *ast.CallExpr
    descriptor *types.Var
    slot IRSymbolID
    points []typedIRPutUvarintPoint
    entry IRBlockID
    guardLoad,putLoad IRPlaceID
}

// Rejoin the stored physical site, its actual related producers,
// terminators and two whole places. The complete lexical/physical
// census was done once; final stock publication still requires the
// independent full frame/source and transaction ownership recheck.
func(g *typedIRPutUvarintGuardProof) physical(q *typedIRVarintProvider,x *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint)bool{
    if g==nil||q==nil||x==nil||!x.physical(at)||g.source==nil||
        x.sourceCalls[at.op.Span]!=g.source||g.slot==0||int(g.slot)>=len(q.program.Symbols)||
        g.entry==0||int(g.entry)>=len(x.function.Blocks)||int(g.entry)>=len(x.actual.Blocks)||
        g.entry!=x.function.Entry{return false}
    f,p:=x.function,q.program
    row:=p.Symbols[g.slot]
    if row.ID!=g.slot||row.Object!=g.descriptor||row.Kind!=IRSymbolVar||row.Global||row.External||
        row.Package!=f.Package||row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||
        !types.Identical(p.Types[row.Type].Go,types.NewSlice(types.Typ[types.Uint8])){return false}
    owner,ok:=q.putGuardOwners[g.slot]
    if !ok||owner.frame!=f||owner.multiple{return false}
    if !reflect.DeepEqual(f.Blocks[g.entry].Term,x.actual.Blocks[g.entry].Term)||
        !reflect.DeepEqual(f.Blocks[at.block].Term,x.actual.Blocks[at.block].Term){return false}
    for _,id:=range []IRPlaceID{g.guardLoad,g.putLoad}{
        if id==0||int(id)>=len(f.Places)||int(id)>=len(x.actual.Places)||
            !reflect.DeepEqual(f.Places[id],x.actual.Places[id]){return false}
    }
    for _,point:=range g.points{
        if !x.physical(point){return false}
        for _,ids:=range [][]IRValueID{point.op.Inputs,point.op.Results}{
            for _,id:=range ids{
                if id==0||int(id)>=len(f.Values)||int(id)>=len(x.actual.Values)||
                    !reflect.DeepEqual(f.Values[id],x.actual.Values[id]){return false}
            }
        }
    }
    return true
}

func(q *typedIRVarintProvider) putSufficientGuard(f *IRFunction,block IRBlockID,index int,call IRInstr,fn *types.Func)bool{
    if q==nil||q.program==nil||f==nil||fn==nil{return false}
    frame:=q.putIndexes[f]
    at:=typedIRPutUvarintPoint{block,index,call}
    if !frame.matches(q,f)||frame.canonical!=fn||len(frame.sites)!=1||
        !frame.sites[typedIRPutUvarintSite{block,index}]||!frame.physical(at){return false}
    if !frame.guardChecked{
        frame.guardChecked=true
        receipt:=&typedIRPutUvarintGuardProof{}
        if q.provePutSufficientGuard(frame,at,fn,receipt){
            frame.guard=receipt
        }else{
            suffix:=&typedIRPutUvarintSuffixProof{}
            if q.provePutSufficientSuffix(frame,at,fn,suffix){frame.suffix=suffix}
        }
    }
    return frame.guard!=nil&&frame.guard.physical(q,frame,at)||
        frame.suffix!=nil&&frame.suffix.physical(q,frame,at)
}

// Every physical place parent edge is examined at most once. Because
// the census covers the entire frame, a transitive descendant of the
// guarded slot necessarily has an immediate guarded-slot child edge;
// rejecting that edge suffices without rescanning any ancestor chain.
func typedIRPutUvarintGuardPlaceAncestry(places []IRPlace,slot IRSymbolID)bool{
    if slot==0||len(places)<2{return false}
    zero:=places[0]
    if zero.ID!=0||zero.Kind!=IRPlaceInvalid||zero.Type!=0||zero.Symbol!=0||
        zero.Parent!=0||zero.Base!=0||zero.Index!=0||len(zero.Field)!=0{return false}
    const visiting,done=1,2
    state:=make([]uint8,len(places))
    stack:=make([]IRPlaceID,0)
    for start:=1;start<len(places);start++{
        if state[start]==done{continue}
        stack=stack[:0]
        for id:=IRPlaceID(start);id!=0;{
            if int(id)>=len(places){return false}
            if state[id]==visiting{return false}
            if state[id]==done{break}
            place:=places[id]
            if place.ID!=id||place.Kind<IRPlaceSymbol||place.Kind>IRPlaceDeref{return false}
            if place.Symbol==slot&&(place.Kind!=IRPlaceSymbol||place.Parent!=0||
                place.Base!=0||place.Index!=0||len(place.Field)!=0){return false}
            parent:=place.Parent
            if parent!=0&&(int(parent)>=len(places)||places[parent].Symbol==slot){return false}
            state[id]=visiting
            stack=append(stack,id)
            id=parent
        }
        for _,id:=range stack{state[id]=done}
    }
    return true
}

// An independent ordinary whole-formal proof: a checked direct call
// in the sole true successor of len(dst)>=10 may write a uint64
// varint into that same immutable descriptor. The backing bytes remain
// live and mutable; the proof is only about the sampled header length.
func(q *typedIRVarintProvider) provePutSufficientGuard(frame *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint,fn *types.Func,receipt *typedIRPutUvarintGuardProof)bool{
    f,call:=frame.function,at.op
    if q==nil||q.program==nil||f==nil||fn==nil||receipt==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(call.Inputs)!=2||f.Entry==0||int(f.Entry)>=len(f.Blocks){
        return false
    }
    p:=q.program
    if p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||
        p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{
        return false
    }
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return false}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    source:=frame.sourceCalls[call.Span]
    if source==nil||p.Span(f.File,source)!=call.Span||len(source.Args)!=2||source.Ellipsis.IsValid(){return false}
    selection,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
    if !ok||owner.Info.Selections[selection]!=nil||owner.Info.Uses[selection.Sel]!=fn{return false}
    putArg,ok:=ast.Unparen(source.Args[0]).(*ast.Ident)
    if !ok{return false}
    descriptor,ok:=owner.Info.Uses[putArg].(*types.Var)
    if !ok||descriptor==nil||!types.Identical(descriptor.Type(),byts){return false}
    // The actual source caller's checked named formal, not an inferred
    // same-type local, owns the immutable descriptor slot.
    sourceFn,ok:=owner.Info.Defs[f.Decl.Name].(*types.Func)
    if !ok||sourceFn==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=sourceFn{
        return false
    }
    signature,ok:=sourceFn.Type().(*types.Signature)
    if !ok||signature.Recv()!=nil||signature.Variadic()||signature.TypeParams()!=nil&&signature.TypeParams().Len()!=0||
        signature.Params().Len()!=len(f.Params)||signature.Results().Len()!=1||signature.Results().At(0).Name()!=""||
        !types.Identical(signature.Results().At(0).Type(),types.Typ[types.Int]){return false}
    formalIndex:=-1
    var slot IRSymbolID
    for j,parameter:=range f.Params{
        if signature.Params().At(j)==descriptor{
            if formalIndex!=-1{return false}
            formalIndex=j;slot=parameter
        }
    }
    if formalIndex<0||slot==0||int(slot)>=len(p.Symbols){return false}
    row:=p.Symbols[slot]
    if row.ID!=slot||row.Object!=descriptor||row.Kind!=IRSymbolVar||row.Global||row.External||
        row.Package!=f.Package||row.Type==0||int(row.Type)>=len(p.Types)||
        !types.Identical(p.Types[row.Type].Go,byts){
        return false
    }
    // First source scope is one direct top-level condition, one direct
    // return in its true body. No nested loop/join/else inference.
    var condition *ast.BinaryExpr
    var lengthCall *ast.CallExpr
    var lengthArg *ast.Ident
    var resultStmt *ast.ReturnStmt
    matching:=0
    for _,stmt:=range f.Body.List{
        guard,ok:=stmt.(*ast.IfStmt)
        if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{continue}
        ret,ok:=guard.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||ast.Unparen(ret.Results[0])!=source{continue}
        cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
        if !ok||cond.Op!=token.GEQ{continue}
        length,ok:=ast.Unparen(cond.X).(*ast.CallExpr)
        if !ok||len(length.Args)!=1||length.Ellipsis.IsValid(){continue}
        builtin,ok:=ast.Unparen(length.Fun).(*ast.Ident)
        if !ok||owner.Info.Uses[builtin]!=types.Universe.Lookup("len"){continue}
        named,ok:=ast.Unparen(length.Args[0]).(*ast.Ident)
        if !ok||owner.Info.Uses[named]!=descriptor{continue}
        ten:=owner.Info.Types[ast.Unparen(cond.Y)]
        if ten.Value==nil||ten.Value.Kind()!=constant.Int||ten.Type==nil||
            !types.Identical(types.Default(ten.Type),types.Typ[types.Int]){continue}
        value,ok:=constant.Int64Val(ten.Value)
        if !ok||value!=10{continue}
        matching++;condition=cond;lengthCall=length;lengthArg=named;resultStmt=ret
    }
    if matching!=1||condition==nil||lengthCall==nil||lengthArg==nil||resultStmt==nil{return false}
    // Complete checked lexical descriptor census: only the guard and
    // the admitted direct use. No address, rebind, capture or hidden
    // descriptor alias is allowed in this initial proof.
    uses:=0
    invalidUse:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&owner.Info.Uses[id]==descriptor{
            uses++;if id!=putArg&&id!=lengthArg{invalidUse=true}
        }
        return true
    })
    if uses!=2||invalidUse{return false}

    if at.block==f.Entry||int(at.block)>=len(f.Blocks)||len(call.Results)!=1{return false}
    callerReturn:=f.Blocks[at.block]
    if at.index!=len(callerReturn.Instrs)-1||callerReturn.Term.Kind!=IRReturn||callerReturn.Term.UseResultSlots||
        len(callerReturn.Term.Inputs)!=1||callerReturn.Term.Inputs[0]!=call.Results[0]||len(callerReturn.Term.Targets)!=0||
        callerReturn.Term.Span!=p.SpanNode(resultStmt){return false}
    guard:=f.Blocks[f.Entry]
    if guard.Term.Kind!=IRBranch||len(guard.Term.Inputs)!=1||len(guard.Term.Targets)!=2||
        guard.Term.Targets[0]!=at.block||guard.Term.Targets[1]==at.block{
        return false
    }
    incoming:=0
    for _,block:=range f.Blocks[1:]{
        for j,target:=range block.Term.Targets{
            if target==at.block{
                if block.ID!=f.Entry||j!=0{return false}
                incoming++
            }
        }
    }
    if incoming!=1{return false}
    comparison,ok:=frame.producer(guard.Term.Inputs[0])
    cmp:=comparison.op
    cmpPlain:=cmp;cmpPlain.Token=token.ILLEGAL
    conditionType:=owner.Info.TypeOf(condition)
    // The actual checked comparison may be an untyped bool. This
    // exception is only its unique branch condition, not a general
    // untyped value representation or inferred type conversion.
    if conditionType==nil||(!types.Identical(conditionType,types.Typ[types.Bool])&&
        !types.Identical(conditionType,types.Typ[types.UntypedBool])){return false}
    if !ok||comparison.block!=f.Entry||cmp.Op!=IRBinary||cmp.Token!=token.GEQ||
        !typedIRPutUvarintPlain(cmpPlain)||cmp.Constant!=nil||cmp.BoundMask!=0||
        len(cmp.Inputs)!=2||len(cmp.Results)!=1||cmp.Results[0]!=guard.Term.Inputs[0]||len(cmp.Places)!=0||
        cmp.Span!=p.SpanNode(condition)||!q.valueMatches(f,cmp.Results[0],conditionType)||
        cmp.Type==0||int(cmp.Type)>=len(p.Types)||p.Types[cmp.Type].Go==nil||
        !types.Identical(p.Types[cmp.Type].Go,conditionType)||f.Values[cmp.Results[0]].Type!=cmp.Type{
        return false
    }
    // The exact checked compare SSA result is consumed only by the
    // one branch terminator. There is no untyped result use elsewhere.
    tested:=cmp.Results[0]
    branchUses:=0
    for _,place:=range f.Places[1:]{
        if place.Base==tested||place.Index==tested{return false}
    }
    for _,block:=range f.Blocks[1:]{
        for _,op:=range block.Instrs{
            if op.Callee==tested{return false}
            for _,id:=range op.Inputs{if id==tested{return false}}
            for _,row:=range op.SelectCases{if row.Channel==tested||row.Send==tested{return false}}
        }
        for _,id:=range block.Term.Inputs{
            if id==tested{
                if block.ID!=f.Entry||block.Term.Kind!=IRBranch{return false}
                branchUses++
            }
        }
    }
    if branchUses!=1{return false}
    length,ok:=frame.producer(cmp.Inputs[0])
    ln:=length.op
    lnPlain:=ln;lnPlain.Symbol=0
    if !ok||length.block!=f.Entry||length.index>=comparison.index||ln.Op!=IRLen||
        ln.Symbol==0||int(ln.Symbol)>=len(p.Symbols)||p.Symbols[ln.Symbol].Object!=types.Universe.Lookup("len")||
        !typedIRPutUvarintPlain(lnPlain)||ln.Constant!=nil||ln.BoundMask!=0||
        len(ln.Inputs)!=1||len(ln.Results)!=1||ln.Results[0]!=cmp.Inputs[0]||len(ln.Places)!=0||
        ln.Span!=p.SpanNode(lengthCall)||!q.valueMatches(f,ln.Results[0],types.Typ[types.Int]){
        return false
    }
    ten,ok:=frame.producer(cmp.Inputs[1])
    if !ok||ten.block!=f.Entry||ten.index<=length.index||ten.index>=comparison.index||
        !typedIRPutUvarintConst(p,f,ten,cmp.Inputs[1],ast.Unparen(condition.Y))||
        !q.valueMatches(f,cmp.Inputs[1],types.Typ[types.Int]){return false}
    value,ok:=constant.Int64Val(ten.op.Constant)
    if !ok||value!=10{return false}

    // Independently rejoin the actual two whole formal loads to the
    // same checked slot and source identities, not just a slice type.
    wholeLoad:=func(value IRValueID,expr ast.Expr)(typedIRPutUvarintPoint,bool){
        point,ok:=frame.producer(value)
        op:=point.op
        if !ok||op.Op!=IRLoad||!typedIRPutUvarintPlain(op)||op.Constant!=nil||op.BoundMask!=0||
            len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=value||len(op.Places)!=1||
            op.Places[0]==0||int(op.Places[0])>=len(f.Places)||op.Span!=p.SpanNode(expr)||
            !q.valueMatches(f,value,byts){return point,false}
        place:=f.Places[op.Places[0]]
        return point,place.ID==op.Places[0]&&place.Kind==IRPlaceSymbol&&place.Symbol==slot&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    guardLoad,ok:=wholeLoad(ln.Inputs[0],lengthArg)
    putLoad,yes:=wholeLoad(call.Inputs[0],putArg)
    if !ok||!yes||guardLoad.block!=f.Entry||guardLoad.index>=length.index||
        putLoad.block!=at.block||putLoad.index>=at.index{return false}
    scalar,ok:=frame.producer(call.Inputs[1])
    if !ok||scalar.block!=at.block||scalar.index<=putLoad.index||scalar.index>=at.index||
        scalar.op.Span!=p.Span(f.File,ast.Unparen(source.Args[1])){return false}

    // Check all physical places and every operation in this concrete
    // frame. Any whole-slot store, address, derived place or additional
    // slot use is outside the initial proof. The two exact loads alone
    // sample the header, so backing mutation cannot invalidate length.
    usesOfSlot:=0
    if !typedIRPutUvarintGuardPlaceAncestry(f.Places,slot){return false}
    for _,block:=range f.Blocks[1:]{
        for index,i:=range block.Instrs{
            if i.Symbol==slot{return false}
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return false}
                if f.Places[id].Symbol!=slot{continue}
                if i.Op!=IRLoad||len(i.Places)!=1||
                    !(block.ID==guardLoad.block&&index==guardLoad.index||block.ID==putLoad.block&&index==putLoad.index){
                    return false
                }
                usesOfSlot++
            }
        }
    }
    if usesOfSlot!=2{return false}
    if q.putGuardOwners==nil{q.putGuardOwners=typedIRPutUvarintGuardOwners(p)}
    ownerRow,exists:=q.putGuardOwners[slot]
    if !exists||ownerRow.frame!=f||ownerRow.multiple{return false}
    *receipt=typedIRPutUvarintGuardProof{source:source,descriptor:descriptor,slot:slot,
        points:[]typedIRPutUvarintPoint{comparison,length,ten,guardLoad,putLoad,scalar},
        entry:f.Entry,guardLoad:guardLoad.op.Places[0],putLoad:putLoad.op.Places[0]}
    return true
}
