package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// The first dynamic suffix proof is deliberately exact: a nested
// nonnegative signed int formal guard dominates a remaining-length
// guard, and its true edge directly returns one canonical Put call
// on the same immutable original slice formal's implicit-high view.
// No general branch inference, unchecked suffix, or fault path is
// admitted.
type typedIRPutUvarintSuffixSource struct{
    outer,inner *ast.IfStmt
    nonnegative,remaining,subtract *ast.BinaryExpr
    length *ast.CallExpr
    ret *ast.ReturnStmt
    view *ast.SliceExpr
    viewBase,lengthBase,viewPos,outerPos,subtractPos *ast.Ident
    dst,pos *types.Var
    widthCall *ast.CallExpr
    widthFn *types.Func
    widthArg,putArg *ast.Ident
    scalar *types.Var
    falseRet *ast.ReturnStmt
}

func typedIRPutUvarintSuffixConstant(info *types.Info,expr ast.Expr,expected int64)bool{
    checked:=info.Types[ast.Unparen(expr)]
    if checked.Value==nil||checked.Value.Kind()!=constant.Int||checked.Type==nil||
        !types.Identical(types.Default(checked.Type),types.Typ[types.Int]){return false}
    value,ok:=constant.Int64Val(checked.Value)
    return ok&&value==expected
}

func typedIRPutUvarintSuffixShape(owner *Package,f *IRFunction,call *ast.CallExpr)(typedIRPutUvarintSuffixSource,bool){
    var result typedIRPutUvarintSuffixSource
    if owner==nil||owner.Info==nil||f==nil||f.Body==nil||call==nil||len(call.Args)!=2||call.Ellipsis.IsValid(){return result,false}
    info:=owner.Info
    byts:=types.NewSlice(types.Typ[types.Uint8])
    view,ok:=ast.Unparen(call.Args[0]).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Low==nil||view.High!=nil||view.Max!=nil||
        !types.Identical(info.TypeOf(view),byts){return result,false}
    base,ok:=ast.Unparen(view.X).(*ast.Ident)
    low,yes:=ast.Unparen(view.Low).(*ast.Ident)
    if !ok||!yes{return result,false}
    dst,ok:=info.Uses[base].(*types.Var)
    pos,yes:=info.Uses[low].(*types.Var)
    if !ok||!yes||dst==nil||pos==nil||dst==pos||
        !types.Identical(dst.Type(),byts)||!types.Identical(pos.Type(),types.Typ[types.Int]){return result,false}

    matches:=0
    for _,stmt:=range f.Body.List{
        outer,ok:=stmt.(*ast.IfStmt)
        if !ok||outer.Init!=nil||outer.Else!=nil||outer.Body==nil||len(outer.Body.List)!=1{continue}
        inner,ok:=outer.Body.List[0].(*ast.IfStmt)
        if !ok||inner.Init!=nil||inner.Else!=nil||inner.Body==nil||len(inner.Body.List)!=1{continue}
        ret,ok:=inner.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||ast.Unparen(ret.Results[0])!=call{continue}
        nonnegative,ok:=ast.Unparen(outer.Cond).(*ast.BinaryExpr)
        if !ok||nonnegative.Op!=token.GEQ||!typedIRPutUvarintSuffixConstant(info,nonnegative.Y,0){continue}
        outerPos,ok:=ast.Unparen(nonnegative.X).(*ast.Ident)
        if !ok||info.Uses[outerPos]!=pos{continue}
        remaining,ok:=ast.Unparen(inner.Cond).(*ast.BinaryExpr)
        if !ok||remaining.Op!=token.GEQ{continue}
        var widthCall *ast.CallExpr
        var widthFn *types.Func
        var widthArg,putArg *ast.Ident
        var scalar *types.Var
        var falseRet *ast.ReturnStmt
        if !typedIRPutUvarintSuffixConstant(info,remaining.Y,10){
            // The separate exact value-width scope has precisely the
            // nested guards and one unchanged source false return.
            if len(f.Body.List)!=2||f.Body.List[0]!=outer{continue}
            no,ok:=f.Body.List[1].(*ast.ReturnStmt)
            if !ok||len(no.Results)!=1||!typedIRPutUvarintSuffixConstant(info,no.Results[0],-1){continue}
            candidate,ok:=ast.Unparen(remaining.Y).(*ast.CallExpr)
            if !ok||len(candidate.Args)!=1||candidate.Ellipsis.IsValid()||
                !types.Identical(info.TypeOf(candidate),types.Typ[types.Int]){continue}
            name,ok:=ast.Unparen(candidate.Fun).(*ast.Ident)
            if !ok{continue}
            target,ok:=info.Uses[name].(*types.Func)
            arg,yes:=ast.Unparen(candidate.Args[0]).(*ast.Ident)
            put,valid:=ast.Unparen(call.Args[1]).(*ast.Ident)
            if !ok||target==nil||target.Pkg()!=owner.Type||target.Origin()!=target||
                !yes||!valid{continue}
            actual,ok:=info.Uses[arg].(*types.Var)
            if !ok||actual==nil||actual==dst||actual==pos||info.Uses[put]!=actual||
                !types.Identical(actual.Type(),types.Typ[types.Uint64]){continue}
            widthCall,widthFn,widthArg,putArg,scalar,falseRet=candidate,target,arg,put,actual,no
        }
        subtract,ok:=ast.Unparen(remaining.X).(*ast.BinaryExpr)
        if !ok||subtract.Op!=token.SUB||!types.Identical(info.TypeOf(subtract),types.Typ[types.Int]){continue}
        subtractPos,ok:=ast.Unparen(subtract.Y).(*ast.Ident)
        if !ok||info.Uses[subtractPos]!=pos{continue}
        length,ok:=ast.Unparen(subtract.X).(*ast.CallExpr)
        if !ok||len(length.Args)!=1||length.Ellipsis.IsValid()||
            !types.Identical(info.TypeOf(length),types.Typ[types.Int]){continue}
        builtin,ok:=ast.Unparen(length.Fun).(*ast.Ident)
        if !ok||info.Uses[builtin]!=types.Universe.Lookup("len"){continue}
        lengthBase,ok:=ast.Unparen(length.Args[0]).(*ast.Ident)
        if !ok||info.Uses[lengthBase]!=dst{continue}
        result=typedIRPutUvarintSuffixSource{outer:outer,inner:inner,nonnegative:nonnegative,
            remaining:remaining,subtract:subtract,length:length,ret:ret,view:view,
            viewBase:base,lengthBase:lengthBase,viewPos:low,outerPos:outerPos,
            subtractPos:subtractPos,dst:dst,pos:pos,widthCall:widthCall,widthFn:widthFn,
            widthArg:widthArg,putArg:putArg,scalar:scalar,falseRet:falseRet}
        matches++
    }
    if matches!=1{return result,false}
    dstUses,posUses,scalarUses:=0,0,0
    wrong:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if !ok{return true}
        checked:=info.Uses[id]
        switch checked{
        case dst:
            dstUses++
            if id!=result.viewBase&&id!=result.lengthBase{wrong=true}
        case pos:
            posUses++
            if id!=result.viewPos&&id!=result.outerPos&&id!=result.subtractPos{wrong=true}
        }
        if result.scalar!=nil&&checked==result.scalar{
            scalarUses++
            if id!=result.widthArg&&id!=result.putArg{wrong=true}
        }
        return true
    })
    return result,!wrong&&dstUses==2&&posUses==3&&(result.scalar==nil||scalarUses==2)
}

type typedIRPutUvarintSuffixSlot struct{
    id IRSymbolID
    original *types.Var
}

func(s typedIRPutUvarintSuffixSlot) valid(p *IRProgram,f *IRFunction)bool{
    if p==nil||f==nil||s.original==nil||s.id==0||int(s.id)>=len(p.Symbols){return false}
    row:=p.Symbols[s.id]
    return row.ID==s.id&&row.Object==s.original&&row.Kind==IRSymbolVar&&!row.Global&&!row.External&&
        row.Package==f.Package&&row.Type!=0&&int(row.Type)<len(p.Types)&&p.Types[row.Type].Go!=nil&&
        types.Identical(p.Types[row.Type].Go,s.original.Type())
}

func typedIRPutUvarintSuffixFormals(p *IRProgram,f *IRFunction,owner *Package,source typedIRPutUvarintSuffixSource)(typedIRPutUvarintSuffixSlot,typedIRPutUvarintSuffixSlot,bool){
    var dst,pos typedIRPutUvarintSuffixSlot
    sourceFn,ok:=owner.Info.Defs[f.Decl.Name].(*types.Func)
    if !ok||sourceFn==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=sourceFn{
        return dst,pos,false
    }
    signature,ok:=sourceFn.Type().(*types.Signature)
    if !ok||signature.Recv()!=nil||signature.Variadic()||signature.TypeParams()!=nil&&signature.TypeParams().Len()!=0||
        signature.Params().Len()!=len(f.Params)||signature.Results().Len()!=1||signature.Results().At(0).Name()!=""||
        !types.Identical(signature.Results().At(0).Type(),types.Typ[types.Int]){
        return dst,pos,false
    }
    for j,id:=range f.Params{
        switch signature.Params().At(j){
        case source.dst:
            if dst.id!=0{return dst,pos,false}
            dst=typedIRPutUvarintSuffixSlot{id:id,original:source.dst}
        case source.pos:
            if pos.id!=0{return dst,pos,false}
            pos=typedIRPutUvarintSuffixSlot{id:id,original:source.pos}
        }
    }
    return dst,pos,dst.id!=pos.id&&dst.valid(p,f)&&pos.valid(p,f)
}

func typedIRPutUvarintSuffixScalarFormal(p *IRProgram,f *IRFunction,owner *Package,source typedIRPutUvarintSuffixSource)(typedIRPutUvarintSuffixSlot,bool){
    var result typedIRPutUvarintSuffixSlot
    if source.scalar==nil{return result,false}
    original,ok:=owner.Info.Defs[f.Decl.Name].(*types.Func)
    if !ok||original==nil{return result,false}
    sig,ok:=original.Type().(*types.Signature)
    if !ok||sig.Params().Len()!=len(f.Params){return result,false}
    for j,id:=range f.Params{
        if sig.Params().At(j)==source.scalar{
            if result.id!=0{return result,false}
            result=typedIRPutUvarintSuffixSlot{id:id,original:source.scalar}
        }
    }
    return result,result.valid(p,f)
}

// The width-specific caller's checked source contains only the
// matched guard and direct return expressions on these paths. Seal
// the entire physical instruction sequence, not just its relevant
// SSA uses, before an initial receipt can admit the call.
func typedIRPutUvarintExactWidthSequence(frame *typedIRPutUvarintFrameIndex,block IRBlockID,points ...typedIRPutUvarintPoint)bool{
    if frame==nil||frame.function==nil||block==0||int(block)>=len(frame.function.Blocks)||int(block)>=len(frame.actual.Blocks)||
        len(frame.function.Blocks[block].Instrs)!=len(points)||len(frame.actual.Blocks[block].Instrs)!=len(points){return false}
    for j,point:=range points{
        if point.block!=block||point.index!=j||!frame.physical(point){return false}
    }
    return true
}

// The exact width-specific false routes follow only empty jumps into
// the same checked original return -1, not into any guard or Put block.
func(q *typedIRVarintProvider) putWidthFalsePaths(frame *typedIRPutUvarintFrameIndex,shape typedIRPutUvarintSuffixSource,outer,inner,call IRBlockID,starts []IRBlockID)([]IRBlockID,typedIRPutUvarintPoint,bool){
    var value typedIRPutUvarintPoint
    if q==nil||q.program==nil||frame==nil||shape.falseRet==nil||len(starts)!=2{return nil,value,false}
    f,p:=frame.function,q.program
    all:=map[IRBlockID]bool{}
    var blocks []IRBlockID
    var final IRBlockID
    for _,start:=range starts{
        seen:=map[IRBlockID]bool{}
        for id:=start;;{
            if id==0||id==outer||id==inner||id==call||int(id)>=len(f.Blocks)||seen[id]||f.Blocks[id].ID!=id{return nil,value,false}
            seen[id]=true
            if !all[id]{all[id]=true;blocks=append(blocks,id)}
            b:=f.Blocks[id]
            term:=b.Term
            if term.Kind==IRJump{
                if len(b.Instrs)!=0||term.UseResultSlots||len(term.Inputs)!=0||len(term.Targets)!=1{return nil,value,false}
                id=term.Targets[0];continue
            }
            if term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=0||
                term.Span!=p.Span(f.File,shape.falseRet)||len(b.Instrs)!=1{return nil,value,false}
            point,ok:=frame.producer(term.Inputs[0])
            if !ok||point.block!=id||point.index!=0||
                !typedIRPutUvarintConst(p,f,point,term.Inputs[0],ast.Unparen(shape.falseRet.Results[0]))||
                !q.valueMatches(f,term.Inputs[0],types.Typ[types.Int]){return nil,value,false}
            n,ok:=constant.Int64Val(point.op.Constant)
            if !ok||n!=-1||final!=0&&final!=id{return nil,value,false}
            final=id;value=point
            break
        }
    }
    return blocks,value,final!=0
}

type typedIRPutUvarintSuffixProof struct{
    source *ast.CallExpr
    dst,pos,scalar typedIRPutUvarintSuffixSlot
    helper *typedIRPutUvarintWidthHelper
    entry,inner IRBlockID
    falseBlocks []IRBlockID
    points []typedIRPutUvarintPoint
    places []IRPlaceID
}

func(s *typedIRPutUvarintSuffixProof) physical(q *typedIRVarintProvider,frame *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint)bool{
    if s==nil||q==nil||q.program==nil||frame==nil||!frame.physical(at)||s.source==nil||
        frame.sourceCalls[at.op.Span]!=s.source||s.entry!=frame.function.Entry{return false}
    f,p:=frame.function,q.program
    slots:=[]typedIRPutUvarintSuffixSlot{s.dst,s.pos}
    if s.helper!=nil{
        if s.helper.frame==nil||q.putWidthHelpers[s.helper.frame.function]!=s.helper||
            !s.helper.matches(q,s.helper.frame.function,s.helper.original){return false}
        slots=append(slots,s.scalar)
    }
    for _,slot:=range slots{
        if !slot.valid(p,f){return false}
        owner,ok:=q.putGuardOwners[slot.id]
        if !ok||owner.frame!=f||owner.multiple{return false}
    }
    terms:=append([]IRBlockID{s.entry,s.inner,at.block},s.falseBlocks...)
    for _,id:=range terms{
        if id==0||int(id)>=len(f.Blocks)||int(id)>=len(frame.actual.Blocks)||
            !reflect.DeepEqual(f.Blocks[id].Term,frame.actual.Blocks[id].Term){return false}
    }
    for _,id:=range s.places{
        if id==0||int(id)>=len(f.Places)||int(id)>=len(frame.actual.Places)||
            !reflect.DeepEqual(f.Places[id],frame.actual.Places[id]){return false}
    }
    for _,point:=range s.points{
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

func typedIRPutUvarintSuffixCanonicalSelector(owner *Package,source *ast.CallExpr,fn *types.Func)bool{
    if owner==nil||owner.Info==nil||source==nil||fn==nil{return false}
    selector,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
    return ok&&owner.Info.Selections[selector]==nil&&owner.Info.Uses[selector.Sel]==fn
}

// Once at final publication, rejoin the actual checked Go binding
// observations used by the new width proof, not only its unchanged AST.
func(s *typedIRPutUvarintSuffixProof) recheckWidthSource(q *typedIRVarintProvider,frame *typedIRPutUvarintFrameIndex)bool{
    if s==nil||s.helper==nil||q==nil||q.program==nil||frame==nil{return false}
    f:=frame.function
    if !typedIRPutUvarintSuffixCanonicalSelector(frame.owner,s.source,frame.canonical){return false}
    shape,ok:=typedIRPutUvarintSuffixShape(frame.owner,f,s.source)
    if !ok||shape.widthCall==nil||shape.widthFn!=s.helper.original||shape.scalar!=s.scalar.original{return false}
    dst,pos,ok:=typedIRPutUvarintSuffixFormals(q.program,f,frame.owner,shape)
    scalar,yes:=typedIRPutUvarintSuffixScalarFormal(q.program,f,frame.owner,shape)
    return ok&&yes&&dst==s.dst&&pos==s.pos&&scalar==s.scalar
}

type typedIRPutUvarintSuffixUse struct{
    block IRBlockID
    index,input int
    term bool
}

// Check all actual physical uses of the critical sampled SSA chain.
// There are no inferred aliases or other uses of either guard result.
func typedIRPutUvarintSuffixUses(f *IRFunction,want map[IRValueID]typedIRPutUvarintSuffixUse)bool{
    seen:=map[IRValueID]bool{}
    use:=func(id IRValueID,actual typedIRPutUvarintSuffixUse)bool{
        expected,ok:=want[id]
        if !ok{return true}
        if seen[id]||actual!=expected{return false}
        seen[id]=true
        return true
    }
    for _,place:=range f.Places[1:]{
        if _,ok:=want[place.Base];ok{return false}
        if _,ok:=want[place.Index];ok{return false}
    }
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            if _,ok:=want[op.Callee];ok{return false}
            for _,row:=range op.SelectCases{
                if _,ok:=want[row.Channel];ok{return false}
                if _,ok:=want[row.Send];ok{return false}
            }
            for k,id:=range op.Inputs{
                if !use(id,typedIRPutUvarintSuffixUse{block:block.ID,index:j,input:k}){return false}
            }
        }
        for k,id:=range block.Term.Inputs{
            if !use(id,typedIRPutUvarintSuffixUse{block:block.ID,input:k,term:true}){return false}
        }
    }
    return len(seen)==len(want)
}

func(q *typedIRVarintProvider) provePutSufficientSuffix(frame *typedIRPutUvarintFrameIndex,at typedIRPutUvarintPoint,fn *types.Func,receipt *typedIRPutUvarintSuffixProof)bool{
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
    if !typedIRPutUvarintSuffixCanonicalSelector(owner,source,fn){return false}
    shape,ok:=typedIRPutUvarintSuffixShape(owner,f,source)
    if !ok{return false}
    dst,pos,ok:=typedIRPutUvarintSuffixFormals(p,f,owner,shape)
    if !ok||!typedIRPutUvarintGuardPlaceAncestry(f.Places,dst.id)||!typedIRPutUvarintGuardPlaceAncestry(f.Places,pos.id){return false}
    var scalarSlot typedIRPutUvarintSuffixSlot
    if shape.widthCall!=nil{
        selected,yes:=typedIRPutUvarintSuffixScalarFormal(p,f,owner,shape)
        if !yes||selected.id==dst.id||selected.id==pos.id||!typedIRPutUvarintGuardPlaceAncestry(f.Places,selected.id){return false}
        scalarSlot=selected
    }
    // Actual nested true-edge chain: nonnegative first, then actual
    // remaining-length comparison, then the exact direct return.
    outerBlock:=f.Blocks[f.Entry]
    outer:=outerBlock.Term
    if outer.Kind!=IRBranch||len(outer.Inputs)!=1||len(outer.Targets)!=2||
        outer.Span!=p.Span(f.File,shape.outer){return false}
    innerID:=outer.Targets[0]
    if innerID==0||innerID==f.Entry||innerID==at.block||int(innerID)>=len(f.Blocks)||outer.Targets[1]==innerID{return false}
    innerBlock:=f.Blocks[innerID]
    inner:=innerBlock.Term
    if inner.Kind!=IRBranch||len(inner.Inputs)!=1||len(inner.Targets)!=2||
        inner.Targets[0]!=at.block||inner.Targets[1]==at.block||
        inner.Span!=p.Span(f.File,shape.inner){return false}
    inInner,inCall:=0,0
    for _,block:=range f.Blocks[1:]{
        for j,target:=range block.Term.Targets{
            if target==innerID{
                if block.ID!=f.Entry||j!=0{return false};inInner++
            }
            if target==at.block{
                if block.ID!=innerID||j!=0{return false};inCall++
            }
        }
    }
    if inInner!=1||inCall!=1{return false}
    var falseBlocks []IRBlockID
    var falseValue typedIRPutUvarintPoint
    if shape.widthCall!=nil{
        paths,point,yes:=q.putWidthFalsePaths(frame,shape,f.Entry,innerID,at.block,[]IRBlockID{outer.Targets[1],inner.Targets[1]})
        if !yes{return false}
        falseBlocks,falseValue=paths,point
    }
    ret:=f.Blocks[at.block]
    if at.index!=len(ret.Instrs)-1||ret.Term.Kind!=IRReturn||ret.Term.UseResultSlots||
        len(ret.Term.Inputs)!=1||ret.Term.Inputs[0]!=call.Results[0]||len(ret.Term.Targets)!=0||
        ret.Term.Span!=p.Span(f.File,shape.ret){return false}

    checkCompare:=func(block IRBlockID,term IRTerminator,expr *ast.BinaryExpr)(typedIRPutUvarintPoint,bool){
        point,ok:=frame.producer(term.Inputs[0])
        i:=point.op
        plain:=i;plain.Token=token.ILLEGAL
        checked:=owner.Info.TypeOf(expr)
        if !ok||checked==nil||(!types.Identical(checked,types.Typ[types.Bool])&&!types.Identical(checked,types.Typ[types.UntypedBool]))||
            point.block!=block||i.Op!=IRBinary||i.Token!=token.GEQ||!typedIRPutUvarintPlain(plain)||
            i.Constant!=nil||i.BoundMask!=0||len(i.Places)!=0||len(i.Inputs)!=2||len(i.Results)!=1||
            i.Results[0]!=term.Inputs[0]||i.Span!=p.Span(f.File,expr)||!q.valueMatches(f,i.Results[0],checked)||
            i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||
            !types.Identical(p.Types[i.Type].Go,checked)||f.Values[i.Results[0]].Type!=i.Type{return point,false}
        return point,true
    }
    wholeLoad:=func(value IRValueID,expr *ast.Ident,slot typedIRPutUvarintSuffixSlot)(typedIRPutUvarintPoint,bool){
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
    outerCmp,ok:=checkCompare(f.Entry,outer,shape.nonnegative)
    if !ok{return false}
    outerPos,ok:=wholeLoad(outerCmp.op.Inputs[0],shape.outerPos,pos)
    zero,yes:=frame.producer(outerCmp.op.Inputs[1])
    if !ok||!yes||outerPos.block!=f.Entry||zero.block!=f.Entry||outerPos.index>=zero.index||zero.index>=outerCmp.index||
        !typedIRPutUvarintConst(p,f,zero,outerCmp.op.Inputs[1],ast.Unparen(shape.nonnegative.Y))||
        !q.valueMatches(f,outerCmp.op.Inputs[1],types.Typ[types.Int]){return false}
    z,ok:=constant.Int64Val(zero.op.Constant)
    if !ok||z!=0{return false}

    innerCmp,ok:=checkCompare(innerID,inner,shape.remaining)
    if !ok{return false}
    subtract,ok:=frame.producer(innerCmp.op.Inputs[0])
    sub:=subtract.op
    subPlain:=sub;subPlain.Token=token.ILLEGAL
    if !ok||subtract.block!=innerID||subtract.index>=innerCmp.index||sub.Op!=IRBinary||
        sub.Token!=token.SUB||!typedIRPutUvarintPlain(subPlain)||sub.Constant!=nil||sub.BoundMask!=0||
        len(sub.Places)!=0||len(sub.Inputs)!=2||len(sub.Results)!=1||sub.Results[0]!=innerCmp.op.Inputs[0]||
        sub.Span!=p.Span(f.File,shape.subtract)||!q.valueMatches(f,sub.Results[0],types.Typ[types.Int])||
        sub.Type!=f.Values[sub.Results[0]].Type{return false}
    length,ok:=frame.producer(sub.Inputs[0])
    ln:=length.op
    lnPlain:=ln;lnPlain.Symbol=0
    if !ok||length.block!=innerID||length.index>=subtract.index||ln.Op!=IRLen||
        ln.Symbol==0||int(ln.Symbol)>=len(p.Symbols)||p.Symbols[ln.Symbol].Object!=types.Universe.Lookup("len")||
        !typedIRPutUvarintPlain(lnPlain)||ln.Constant!=nil||ln.BoundMask!=0||
        len(ln.Inputs)!=1||len(ln.Results)!=1||ln.Results[0]!=sub.Inputs[0]||len(ln.Places)!=0||
        ln.Span!=p.Span(f.File,shape.length)||!q.valueMatches(f,ln.Results[0],types.Typ[types.Int])||
        ln.Type!=f.Values[ln.Results[0]].Type{return false}
    lengthBase,ok:=wholeLoad(ln.Inputs[0],shape.lengthBase,dst)
    subtractPos,yes:=wholeLoad(sub.Inputs[1],shape.subtractPos,pos)
    if !ok||!yes||lengthBase.block!=innerID||subtractPos.block!=innerID||
        lengthBase.index>=length.index||length.index>=subtractPos.index||subtractPos.index>=subtract.index{return false}
    bound,ok:=frame.producer(innerCmp.op.Inputs[1])
    if !ok||bound.block!=innerID||bound.index<=subtract.index||bound.index>=innerCmp.index||
        !q.valueMatches(f,innerCmp.op.Inputs[1],types.Typ[types.Int]){return false}
    var helper *typedIRPutUvarintWidthHelper
    var widthValue typedIRPutUvarintPoint
    if shape.widthCall==nil{
        if !typedIRPutUvarintConst(p,f,bound,innerCmp.op.Inputs[1],ast.Unparen(shape.remaining.Y)){return false}
        n,ok:=constant.Int64Val(bound.op.Constant)
        if !ok||n!=10{return false}
    }else{
        bi:=bound.op
        if bi.Span!=p.Span(f.File,shape.widthCall)||len(bi.Inputs)!=1||len(bi.Results)!=1||
            bi.Results[0]!=innerCmp.op.Inputs[1]{return false}
        load,yes:=wholeLoad(bi.Inputs[0],shape.widthArg,scalarSlot)
        if !yes||load.block!=innerID||load.index<=subtract.index||load.index>=bound.index{return false}
        proof,yes:=q.putWidthHelper(f,bi,shape.widthFn)
        if !yes{return false}
        helper,widthValue=proof,load
    }

    // len and pos are both nonnegative signed Go int (64 bits here),
    // so len-pos cannot overflow. The true edge proves the remaining
    // length is at least ten or the checked exact width of the same
    // immutable uint64 formal (always 1..10). Thus pos<=len-width and
    // the actual omitted-high sampled view has sufficient length.
    view,ok:=frame.producer(call.Inputs[0])
    vi:=view.op
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||view.block!=at.block||view.index>=at.index||vi.Op!=IRSliceView||
        !typedIRPutUvarintPlain(vi)||vi.BoundMask!=1||vi.Constant!=nil||len(vi.Places)!=0||
        len(vi.Inputs)!=2||len(vi.Results)!=1||vi.Results[0]!=call.Inputs[0]||
        vi.Span!=p.Span(f.File,shape.view)||!q.valueMatches(f,vi.Results[0],byts)||
        vi.Type!=f.Values[vi.Results[0]].Type{return false}
    viewBase,ok:=wholeLoad(vi.Inputs[0],shape.viewBase,dst)
    viewPos,yes:=wholeLoad(vi.Inputs[1],shape.viewPos,pos)
    if !ok||!yes||viewBase.block!=at.block||viewPos.block!=at.block||
        viewBase.index>=viewPos.index||viewPos.index>=view.index{return false}
    scalar,ok:=frame.producer(call.Inputs[1])
    if !ok||scalar.block!=at.block||scalar.index<=view.index||scalar.index>=at.index||
        scalar.op.Span!=p.Span(f.File,ast.Unparen(source.Args[1])){return false}

    if helper!=nil{
        exact,yes:=wholeLoad(call.Inputs[1],shape.putArg,scalarSlot)
        if !yes||exact.block!=scalar.block||exact.index!=scalar.index{return false}
        if !typedIRPutUvarintExactWidthSequence(frame,f.Entry,outerPos,zero,outerCmp)||
            !typedIRPutUvarintExactWidthSequence(frame,innerID,lengthBase,length,subtractPos,subtract,widthValue,bound,innerCmp)||
            !typedIRPutUvarintExactWidthSequence(frame,at.block,viewBase,viewPos,view,scalar,at){return false}
    }
    // Complete actual slot use census: two descriptor loads, three
    // position loads and, in the width scope, two scalar loads alone.
    loads:=[]typedIRPutUvarintPoint{outerPos,lengthBase,subtractPos,viewBase,viewPos}
    if helper!=nil{loads=append(loads,widthValue,scalar)}
    placeUses:=map[typedIRPutUvarintSite]IRPlaceID{}
    var places []IRPlaceID
    for _,load:=range loads{
        site:=typedIRPutUvarintSite{load.block,load.index}
        if _,exists:=placeUses[site];exists{return false}
        id:=load.op.Places[0]
        placeUses[site]=id;places=append(places,id)
    }
    used:=0
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Symbol==dst.id||i.Symbol==pos.id||scalarSlot.id!=0&&i.Symbol==scalarSlot.id{return false}
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return false}
                symbol:=f.Places[id].Symbol
                if symbol!=dst.id&&symbol!=pos.id&&(scalarSlot.id==0||symbol!=scalarSlot.id){continue}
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
    if !input(outerPos,outerCmp,0)||!input(zero,outerCmp,1)||
        !expect(outerCmp.op.Results[0],typedIRPutUvarintSuffixUse{block:f.Entry,term:true})||
        !input(lengthBase,length,0)||!input(length,subtract,0)||!input(subtractPos,subtract,1)||
        !input(subtract,innerCmp,0)||!input(bound,innerCmp,1)||
        !expect(innerCmp.op.Results[0],typedIRPutUvarintSuffixUse{block:innerID,term:true})||
        !input(viewBase,view,0)||!input(viewPos,view,1)||!input(view,at,0)||
        len(scalar.op.Results)!=1||scalar.op.Results[0]!=call.Inputs[1]||!input(scalar,at,1)||
        !expect(call.Results[0],typedIRPutUvarintSuffixUse{block:at.block,term:true}){return false}
    if helper!=nil{
        if !input(widthValue,bound,0)||len(falseValue.op.Results)!=1||
            !expect(falseValue.op.Results[0],typedIRPutUvarintSuffixUse{block:falseValue.block,term:true}){return false}
    }
    if !typedIRPutUvarintSuffixUses(f,want){return false}

    if q.putGuardOwners==nil{q.putGuardOwners=typedIRPutUvarintGuardOwners(p)}
    slots:=[]typedIRPutUvarintSuffixSlot{dst,pos}
    if helper!=nil{slots=append(slots,scalarSlot)}
    for _,slot:=range slots{
        row,ok:=q.putGuardOwners[slot.id]
        if !ok||row.frame!=f||row.multiple{return false}
    }
    points:=[]typedIRPutUvarintPoint{outerPos,zero,outerCmp,lengthBase,length,subtractPos,subtract,bound,innerCmp,viewBase,viewPos,view,scalar}
    if helper!=nil{points=append(points,widthValue,falseValue)}
    *receipt=typedIRPutUvarintSuffixProof{source:source,dst:dst,pos:pos,scalar:scalarSlot,helper:helper,entry:f.Entry,inner:innerID,
        falseBlocks:falseBlocks,points:points,places:places}
    return true
}
