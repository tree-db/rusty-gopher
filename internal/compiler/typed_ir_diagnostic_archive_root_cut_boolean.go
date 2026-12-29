package compiler

// Bounded ordinary checked boolean expression proof. The caller owns
// source selection, exact opaque leaf identity, and enclosing statement
// authority. This helper owns the physical expression evaluation and
// short-circuit storage/edge custody; no provider or startup is installed.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRRootBooleanPoint struct{ block IRBlockID; index int }
type typedIRRootBooleanExtent struct{ first,last typedIRRootBooleanPoint }
type typedIRRootBooleanLogicalRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Head IRBlockID `json:"head"`
    RHS IRBlockID `json:"rhs"`
    Skip IRBlockID `json:"skip"`
    Join IRBlockID `json:"join"`
    RightExit IRBlockID `json:"right_exit"`
    Slot IRSymbolID `json:"slot"`
    Left IRValueID `json:"left_value"`
    Right IRValueID `json:"right_value"`
    Result IRValueID `json:"result"`
}
type typedIRRootBooleanProof struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    info *types.Info
    points map[IRValueID]typedIRArchiveRootCutProducer
    uses map[IRValueID]int
    pred map[IRBlockID][]IRBlockID
    seen map[IRValueID]bool
    marked map[typedIRRootBooleanPoint]bool
    logical []typedIRRootBooleanLogicalRow
    indexRows map[IRSpan]typedIRArchiveRootCutReadIndexRow // exact prior structured continue readonly comparison rows only
    seenIndexes map[IRSpan]bool
    leaf func(ast.Expr,IRValueID)(typedIRRootBooleanExtent,bool)
}
func typedIRNewRootBooleanProof(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    points map[IRValueID]typedIRArchiveRootCutProducer,leaf func(ast.Expr,IRValueID)(typedIRRootBooleanExtent,bool))(*typedIRRootBooleanProof,error){
    if p==nil||b==nil||b.Program!=p||f==nil||info==nil||len(f.Blocks)==0||len(f.Blocks)>257||len(f.Values)>2049||len(f.Places)>2049{
        return nil,fmt.Errorf("unproved bounded ordinary boolean frame")
    }
    q:=&typedIRRootBooleanProof{p:p,b:b,f:f,info:info,points:points,uses:typedIRArchiveRootCutCallbackValueUses(f),pred:map[IRBlockID][]IRBlockID{},
        seen:map[IRValueID]bool{},marked:map[typedIRRootBooleanPoint]bool{},seenIndexes:map[IRSpan]bool{},leaf:leaf}
    for _,block:=range f.Blocks[1:]{for _,to:=range block.Term.Targets{q.pred[to]=append(q.pred[to],block.ID)}}
    return q,nil
}
func(q *typedIRRootBooleanProof)block(id IRBlockID)bool{return id!=0&&int(id)<len(q.f.Blocks)&&q.f.Blocks[id].ID==id}
func(q *typedIRRootBooleanProof)exactPred(id IRBlockID,want ...IRBlockID)bool{
    if !q.block(id)||len(q.pred[id])!=len(want){return false}
    expected:=map[IRBlockID]bool{};for _,x:=range want{if !q.block(x)||expected[x]{return false};expected[x]=true}
    for _,x:=range q.pred[id]{if !expected[x]{return false};delete(expected,x)}
    return len(expected)==0
}
func(q *typedIRRootBooleanProof)mark(block IRBlockID,index int)bool{
    if !q.block(block)||index<0||index>=len(q.f.Blocks[block].Instrs){return false}
    pt:=typedIRRootBooleanPoint{block,index};if q.marked[pt]{return false};q.marked[pt]=true;return true
}
func(q *typedIRRootBooleanProof)typ(id IRTypeID)types.Type{
    if id==0||int(id)>=len(q.p.Types)||q.p.Types[id].ID!=id{return nil};return q.p.Types[id].Go
}
func(q *typedIRRootBooleanProof)value(id IRValueID,t types.Type,sp IRSpan)bool{
    return id!=0&&int(id)<len(q.f.Values)&&q.f.Values[id].ID==id&&q.f.Values[id].Span==sp&&q.typ(q.f.Values[id].Type)!=nil&&t!=nil&&types.Identical(q.typ(q.f.Values[id].Type),t)
}
func typedIRRootBooleanPlain(op IRInstr)bool{
    return op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Receiver==0&&op.Closure==0&&op.DeclaringReceiver==0&&op.Index==0&&
        len(op.FieldPath)==0&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0
}
func typedIRRootBooleanScalar(t types.Type)bool{
    if t==nil{return false};b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&b.Kind()!=types.Uintptr&&(b.Info()&types.IsInteger!=0||b.Info()&types.IsBoolean!=0)
}
func typedIRRootBooleanBool(t types.Type)bool{return t!=nil&&(types.Identical(t,types.Typ[types.Bool])||types.Identical(t,types.Typ[types.UntypedBool]))}
func(q *typedIRRootBooleanProof)slot(obj *types.Var,id IRPlaceID,sp IRSpan)bool{
    if obj==nil||obj.Pkg()==nil||obj.IsField()||obj.Parent()==obj.Pkg().Scope()||id==0||int(id)>=len(q.f.Places){return false}
    sid:=q.b.locals[q.f.Instance][obj]
    if sid==0||int(sid)>=len(q.p.Symbols){return false}
    s:=q.p.Symbols[sid];pl:=q.f.Places[id]
    return s.ID==sid&&s.Kind==IRSymbolVar&&s.Object==obj&&s.Package==q.f.Package&&!s.Global&&!s.External&&q.typ(s.Type)!=nil&&types.Identical(q.typ(s.Type),obj.Type())&&
        pl.ID==id&&pl.Symbol==sid&&pl.Kind==IRPlaceSymbol&&pl.Type==s.Type&&pl.Span==sp&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
}
func(q *typedIRRootBooleanProof)point(id IRValueID,uses int)(typedIRArchiveRootCutProducer,bool){
    if id==0||int(id)>=len(q.f.Values)||q.seen[id]||q.uses[id]!=uses{return typedIRArchiveRootCutProducer{},false}
    x,ok:=q.points[id]
    if !ok||!q.block(x.block)||x.index<0||x.index>=len(q.f.Blocks[x.block].Instrs)||len(x.op.Results)!=1||x.op.Results[0]!=id||(x.op.Op!=IRCall&&x.op.Type!=q.f.Values[id].Type)||
        !q.mark(x.block,x.index){return typedIRArchiveRootCutProducer{},false}
    q.seen[id]=true;return x,true
}
func typedIRRootBooleanSingle(pt typedIRArchiveRootCutProducer)typedIRRootBooleanExtent{
    x:=typedIRRootBooleanPoint{pt.block,pt.index};return typedIRRootBooleanExtent{x,x}
}
func(q *typedIRRootBooleanProof)jump(block,to IRBlockID,span IRSpan)bool{
    if !q.block(block)||!q.block(to){return false};t:=q.f.Blocks[block].Term
    return t.Kind==IRJump&&!t.UseResultSlots&&t.Span==span&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==to
}
func(q *typedIRRootBooleanProof)expression(raw ast.Expr,id IRValueID,wantUses,depth int)(typedIRRootBooleanExtent,bool){
    fail:=func()(typedIRRootBooleanExtent,bool){return typedIRRootBooleanExtent{},false}
    if raw==nil||depth>24{return fail()}
    expr:=ast.Unparen(raw);sp:=q.p.SpanNode(expr);want:=q.info.TypeOf(expr)
    pt,ok:=q.point(id,wantUses)
    if !ok||want==nil||sp.File==0||sp.End<=sp.Start{return fail()}
    op:=pt.op;actual:=q.typ(q.f.Values[id].Type)
    if actual==nil||op.Span!=sp||q.f.Values[id].Span!=sp{return fail()}
    if !types.Identical(actual,want){
        tv,ok:=q.info.Types[expr]
        if !ok||tv.Value==nil||!irIsUntyped(want)||!types.AssignableTo(want,actual)||!typedIRRootBooleanScalar(actual)||
            op.Op!=IRConvert||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Inputs)!=1||len(op.Places)!=0{return fail()}
        x,ok:=q.expression(expr,op.Inputs[0],1,depth+1)
        if !ok||x.last.block!=pt.block||x.last.index+1!=pt.index{return fail()}
        return typedIRRootBooleanExtent{x.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
    }
    if tv,ok:=q.info.Types[expr];ok&&tv.Value!=nil{
        if !typedIRRootBooleanScalar(want)||op.Op!=IRConst||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant==nil||
            op.Constant.Kind()!=tv.Value.Kind()||op.Constant.ExactString()!=tv.Value.ExactString()||len(op.Inputs)+len(op.Places)!=0{return fail()}
        return typedIRRootBooleanSingle(pt),true
    }
    switch x:=expr.(type){
    case *ast.Ident:
        obj,ok:=q.info.Uses[x].(*types.Var)
        if !ok||op.Op!=IRLoad||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Inputs)!=0||len(op.Places)!=1||!q.slot(obj,op.Places[0],sp){return fail()}
        if !typedIRRootBooleanScalar(want)&&!types.Identical(want,types.NewSlice(types.Typ[types.Uint8])){return fail()}
        return typedIRRootBooleanSingle(pt),true
    case *ast.BinaryExpr:
        if x.Op==token.LAND||x.Op==token.LOR{return q.logicalExpression(x,pt,id,depth+1)}
        switch x.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.ADD,token.SUB,token.MUL:default:return fail()}
        if !typedIRRootBooleanScalar(want)||!typedIRRootBooleanScalar(q.info.TypeOf(x.X))||!typedIRRootBooleanScalar(q.info.TypeOf(x.Y))||
            op.Op!=IRBinary||op.Token!=x.Op||!typedIRRootBooleanPlain(op)||op.Constant!=nil||len(op.Places)!=0||len(op.Inputs)!=2{return fail()}
        a,ok:=q.expression(x.X,op.Inputs[0],1,depth+1);if !ok{return fail()}
        c,ok:=q.expression(x.Y,op.Inputs[1],1,depth+1)
        if !ok||a.last.block!=pt.block||c.first.block!=pt.block||c.last.block!=pt.block||a.last.index+1!=c.first.index||c.last.index+1!=pt.index{return fail()}
        return typedIRRootBooleanExtent{a.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
    case *ast.IndexExpr:
        // Explicit structured continue-only source comparison reads
        // must already have an exact ordinary checked physical read
        // receipt. The generic cursor joins the actual ordered lexical
        // descriptor/index samples and sole value use; no address,
        // write, map, or unproved slice/index provider is admitted.
        row:=q.indexRows[sp]
        if row.Block==0||q.seenIndexes[sp]||row.Block!=pt.block||row.Instruction!=pt.index||row.Value!=id||
            !types.Identical(want,types.Typ[types.Uint8])||op.Op!=IRLoad||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Inputs)!=0||
            len(op.Places)!=1||op.Places[0]!=row.Place||row.Place==0||int(row.Place)>=len(q.f.Places){return fail()}
        pl:=q.f.Places[row.Place]
        if pl.ID!=row.Place||pl.Kind!=IRPlaceIndex||pl.Symbol!=0||pl.Parent!=0||len(pl.Field)!=0||pl.Span!=sp||pl.Type!=op.Type||
            pl.Base!=row.Base||pl.Index!=row.Index||pl.Base==0||pl.Index==0{return fail()}
        base,ok:=q.expression(x.X,pl.Base,1,depth+1);if !ok{return fail()}
        idx,ok:=q.expression(x.Index,pl.Index,1,depth+1)
        if !ok||base.last.block!=pt.block||idx.first.block!=pt.block||idx.last.block!=pt.block||base.last.index+1!=idx.first.index||idx.last.index+1!=pt.index{return fail()}
        q.seenIndexes[sp]=true
        return typedIRRootBooleanExtent{base.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
    case *ast.SliceExpr:
        if x.Slice3||x.Max!=nil||!types.Identical(want,types.NewSlice(types.Typ[types.Uint8]))||!types.Identical(q.info.TypeOf(x.X),want)||
            op.Op!=IRSliceView||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Places)!=0||len(op.Inputs)==0{return fail()}
        mask:=uint8(0);n:=1
        bounds:=[]ast.Expr{}
        if x.Low!=nil{mask|=1;n++;bounds=append(bounds,x.Low)}
        if x.High!=nil{mask|=2;n++;bounds=append(bounds,x.High)}
        plain:=op;plain.BoundMask=0
        if !typedIRRootBooleanPlain(plain)||op.BoundMask!=mask||len(op.Inputs)!=n{return fail()}
        base,ok:=q.expression(x.X,op.Inputs[0],1,depth+1);if !ok||base.last.block!=pt.block{return fail()}
        end:=base.last
        for j,bound:=range bounds{
            if !typedIRArchiveRootCutInteger(q.info.TypeOf(bound)){return fail()}
            x,ok:=q.expression(bound,op.Inputs[j+1],1,depth+1)
            if !ok||x.first.block!=pt.block||x.last.block!=pt.block||x.first.index!=end.index+1{return fail()}
            end=x.last
        }
        if end.index+1!=pt.index{return fail()}
        return typedIRRootBooleanExtent{base.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
    case *ast.CallExpr:
        if x.Ellipsis.IsValid(){return fail()}
        if fun,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&q.info.Uses[fun]==types.Universe.Lookup("len"){
            sym:=op.Symbol
            if len(x.Args)!=1||!types.Identical(q.info.TypeOf(x.Args[0]),types.NewSlice(types.Typ[types.Uint8]))||!types.Identical(actual,types.Typ[types.Int])||
                op.Op!=IRLen||sym==0||int(sym)>=len(q.p.Symbols)||q.p.Symbols[sym].Object!=types.Universe.Lookup("len")||len(op.Inputs)!=1||len(op.Places)!=0||op.Token!=token.ILLEGAL||op.Constant!=nil{return fail()}
            plain:=op;plain.Symbol=0;if !typedIRRootBooleanPlain(plain){return fail()}
            a,ok:=q.expression(x.Args[0],op.Inputs[0],1,depth+1);if !ok||a.last.block!=pt.block||a.last.index+1!=pt.index{return fail()}
            return typedIRRootBooleanExtent{a.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
        }
        tv,ok:=q.info.Types[x.Fun]
        if ok&&tv.IsType()&&len(x.Args)==1&&typedIRRootBooleanScalar(tv.Type){
            if op.Op!=IRConvert||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Inputs)!=1||len(op.Places)!=0{return fail()}
            a,ok:=q.expression(x.Args[0],op.Inputs[0],1,depth+1);if !ok||a.last.block!=pt.block||a.last.index+1!=pt.index{return fail()}
            return typedIRRootBooleanExtent{a.first,typedIRRootBooleanPoint{pt.block,pt.index}},true
        }
        // Explicitly preauthenticated opaque/direct leaf supplied by the
        // caller. This expression proof does not authenticate its body,
        // supply a provider, or admit arbitrary direct calls.
        if q.leaf!=nil&&typedIRRootBooleanScalar(want){a,ok:=q.leaf(x,id);if ok&&a.last==(typedIRRootBooleanPoint{pt.block,pt.index}){return a,true}}
    }
    return fail()
}

func(q *typedIRRootBooleanProof)logicalExpression(x *ast.BinaryExpr,joined typedIRArchiveRootCutProducer,result IRValueID,depth int)(typedIRRootBooleanExtent,bool){
    fail:=func()(typedIRRootBooleanExtent,bool){return typedIRRootBooleanExtent{},false}
    if depth>24||!typedIRRootBooleanBool(q.info.TypeOf(x))||joined.op.Op!=IRLoad||!typedIRRootBooleanPlain(joined.op)||joined.op.Token!=token.ILLEGAL||
        joined.op.Constant!=nil||len(joined.op.Inputs)!=0||len(joined.op.Places)!=1||joined.index!=0{return fail()}
    span:=q.p.SpanNode(x);place:=joined.op.Places[0]
    if place==0||int(place)>=len(q.f.Places){return fail()}
    sid:=q.f.Places[place].Symbol
    if sid==0||int(sid)>=len(q.p.Symbols){return fail()}
    sym:=q.p.Symbols[sid];typ:=q.typ(sym.Type)
    owned:=0;for _,slot:=range q.f.Locals{if slot==sid{owned++}}
    if owned!=1||sym.ID!=sid||sym.Kind!=IRSymbolVar||sym.Object!=nil||sym.Global||sym.External||sym.Package!=q.f.Package||sym.Span!=span||
        typ==nil||!types.Identical(typ,q.info.TypeOf(x))||joined.op.Type!=sym.Type{return fail()}
    slot:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(q.f.Places){return false};pl:=q.f.Places[id]
        return pl.ID==id&&pl.Symbol==sid&&pl.Kind==IRPlaceSymbol&&pl.Type==sym.Type&&pl.Span==span&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
    }
    if !slot(place){return fail()}
    store:=func(op IRInstr,v IRValueID)bool{return op.Op==IRStore&&typedIRRootBooleanPlain(op)&&op.Token==token.ILLEGAL&&op.Constant==nil&&op.Type==0&&op.Span==span&&
        len(op.Inputs)==1&&op.Inputs[0]==v&&len(op.Results)==0&&len(op.Places)==1&&slot(op.Places[0])}
    var head IRBlockID
    for _,block:=range q.f.Blocks[1:]{if block.Term.Kind==IRBranch&&block.Term.Span==span{
        if head!=0{return fail()};head=block.ID
    }}
    if !q.block(head)||head==joined.block{return fail()}
    h:=q.f.Blocks[head];t:=h.Term;n:=len(h.Instrs)
    if n<4||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=2||t.Targets[0]==t.Targets[1]{return fail()}
    rhs,skip:=t.Targets[0],t.Targets[1];if x.Op==token.LOR{rhs,skip=skip,rhs}
    done:=joined.block
    if !q.block(rhs)||!q.block(skip)||rhs==head||skip==head||rhs==done||skip==done||!q.exactPred(rhs,head)||!q.exactPred(skip,head){return fail()}
    left:=t.Inputs[0];leftType:=q.info.TypeOf(x.X)
    if !typedIRRootBooleanBool(leftType){return fail()}
    a,ok:=q.expression(x.X,left,2,depth+1)
    if !ok||a.last.block!=head||a.last.index!=n-4{return fail()}
    declare,zero,init:=h.Instrs[n-3],h.Instrs[n-2],h.Instrs[n-1]
    dc:=declare;dc.Symbol=0
    if declare.Op!=IRDeclare||declare.Symbol!=sid||declare.Type!=sym.Type||declare.Span!=span||!typedIRRootBooleanPlain(dc)||declare.Token!=token.ILLEGAL||declare.Constant!=nil||
        len(declare.Inputs)+len(declare.Results)+len(declare.Places)!=0||
        zero.Op!=IRZero||!typedIRRootBooleanPlain(zero)||zero.Type!=sym.Type||zero.Span!=span||zero.Token!=token.ILLEGAL||zero.Constant!=nil||
        len(zero.Inputs)+len(zero.Places)!=0||len(zero.Results)!=1||!q.value(zero.Results[0],typ,span)||q.uses[zero.Results[0]]!=1||!store(init,zero.Results[0])||init.Places[0]==place||
        !q.mark(head,n-3)||!q.mark(head,n-2)||!q.mark(head,n-1){return fail()}
    // A contextual bool conversion executes solely on its original
    // chosen arm, not eagerly before the short-circuit branch.
    skipBlock:=q.f.Blocks[skip];leftValue:=left;storeAt:=0
    if !types.Identical(leftType,typ){
        if len(skipBlock.Instrs)!=2{return fail()}
        conv:=skipBlock.Instrs[0]
        if conv.Op!=IRConvert||!typedIRRootBooleanPlain(conv)||conv.Type!=sym.Type||conv.Span!=span||conv.Token!=token.ILLEGAL||conv.Constant!=nil||
            len(conv.Inputs)!=1||conv.Inputs[0]!=left||len(conv.Places)!=0||len(conv.Results)!=1||!q.value(conv.Results[0],typ,span)||q.uses[conv.Results[0]]!=1||!q.mark(skip,0){return fail()}
        leftValue=conv.Results[0];storeAt=1
    }
    if len(skipBlock.Instrs)!=storeAt+1||!store(skipBlock.Instrs[storeAt],leftValue)||skipBlock.Instrs[storeAt].Places[0]!=place||!q.mark(skip,storeAt)||!q.jump(skip,done,span){return fail()}
    // The RHS may itself contain a complete nested logical expression.
    // The unique non-skip predecessor of this join owns the final
    // actual RHS store. No reachability over a loop backedge is used.
    var rightExit IRBlockID
    if len(q.pred[done])!=2{return fail()}
    for _,from:=range q.pred[done]{if from!=skip{if rightExit!=0{return fail()};rightExit=from}}
    if !q.block(rightExit)||rightExit==head||rightExit==done||rightExit==skip||!q.exactPred(done,skip,rightExit)||!q.jump(rightExit,done,span){return fail()}
    tail:=q.f.Blocks[rightExit];nr:=len(tail.Instrs)
    if nr<2{return fail()}
    st:=tail.Instrs[nr-1];if len(st.Inputs)!=1||!store(st,st.Inputs[0])||st.Places[0]!=place||!q.mark(rightExit,nr-1){return fail()}
    rightValue:=st.Inputs[0];originalRight:=rightValue;rightType:=q.info.TypeOf(x.Y)
    if !typedIRRootBooleanBool(rightType){return fail()}
    end:=nr-2
    if !types.Identical(rightType,typ){
        conv:=tail.Instrs[end]
        if conv.Op!=IRConvert||!typedIRRootBooleanPlain(conv)||conv.Type!=sym.Type||conv.Span!=span||conv.Token!=token.ILLEGAL||conv.Constant!=nil||
            len(conv.Inputs)!=1||len(conv.Places)!=0||len(conv.Results)!=1||conv.Results[0]!=rightValue||!q.value(rightValue,typ,span)||q.uses[rightValue]!=1||!q.mark(rightExit,end){return fail()}
        originalRight=conv.Inputs[0];end--
    }
    c,ok:=q.expression(x.Y,originalRight,1,depth+1)
    if !ok||c.first.block!=rhs||c.first.index!=0||c.last.block!=rightExit||c.last.index!=end{return fail()}
    // Exact logical temporary operation and place census. A copied
    // other source slot or hidden mutable store is not another legal
    // implementation of the source logical expression.
    expected:=map[typedIRRootBooleanPoint]bool{{head,n-3}:true,{head,n-1}:true,{skip,storeAt}:true,{rightExit,nr-1}:true,{done,joined.index}:true}
    usedPlaces:=map[IRPlaceID]bool{}
    for _,block:=range q.f.Blocks[1:]{for i,op:=range block.Instrs{
        usesSlot:=op.Symbol==sid
        for _,p:=range op.Places{if p==0||int(p)>=len(q.f.Places){return fail()};if q.f.Places[p].Symbol==sid{if !slot(p){return fail()};usedPlaces[p]=true;usesSlot=true}}
        if usesSlot&&!expected[typedIRRootBooleanPoint{block.ID,i}]{return fail()}
    }}
    if len(usedPlaces)!=2{return fail()}
    for _,p:=range q.f.Places[1:]{if p.Symbol==sid&&!usedPlaces[p.ID]{return fail()}}
    q.logical=append(q.logical,typedIRRootBooleanLogicalRow{Span:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},Head:head,RHS:rhs,Skip:skip,Join:done,RightExit:rightExit,Slot:sid,Left:left,Right:originalRight,Result:result})
    return typedIRRootBooleanExtent{a.first,typedIRRootBooleanPoint{done,joined.index}},true
}

type typedIRRootBooleanGuardRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Branch IRBlockID `json:"branch"`
    True IRBlockID `json:"true"`
    False IRBlockID `json:"false"`
    Join IRBlockID `json:"join"`
    Condition IRValueID `json:"condition"`
    Logical []typedIRRootBooleanLogicalRow `json:"logical"`
}
func(q *typedIRRootBooleanProof)precheckedLeafInputs(id IRValueID)(typedIRRootBooleanExtent,bool){
    fail:=func()(typedIRRootBooleanExtent,bool){return typedIRRootBooleanExtent{},false}
    pt,ok:=q.points[id];if !ok||!q.block(pt.block)||pt.op.Op!=IRCall||len(pt.op.Inputs)!=2{return fail()}
    first:=pt.index
    var visit func(IRValueID,int)bool
    visit=func(v IRValueID,depth int)bool{
        if depth>20||v==0||int(v)>=len(q.f.Values)||q.seen[v]||q.uses[v]!=1{return false}
        x,ok:=q.points[v];if !ok||x.block!=pt.block||x.index<0||x.index>=pt.index||len(x.op.Results)!=1||x.op.Results[0]!=v||!q.mark(x.block,x.index){return false}
        q.seen[v]=true;if x.index<first{first=x.index}
        for _,child:=range x.op.Inputs{if !visit(child,depth+1){return false}}
        return true
    }
    for _,v:=range pt.op.Inputs{if !visit(v,0){return fail()}}
    for i:=first;i<pt.index;i++{if !q.marked[typedIRRootBooleanPoint{pt.block,i}]{return fail()}}
    return typedIRRootBooleanExtent{typedIRRootBooleanPoint{pt.block,first},typedIRRootBooleanPoint{pt.block,pt.index}},true
}
// Prove a nonterminal straight-line true arm and exact empty false arm
// with a shared continuation. The independent root source/cut proof
// still owns each operation in the arm; this proves its CFG placement
// and the complete source-relative arm closure, not arbitrary effects.
// Exact guard predicate/edge proof reusable by any independently
// checked enclosing statement region. It returns no arm/continuation
// authority until that region verifies both actual source arms.
func(q *typedIRRootBooleanProof)conditionGuard(guard *ast.IfStmt)(typedIRRootBooleanGuardRow,typedIRRootBooleanExtent,error){
    fail:=func(why string)(typedIRRootBooleanGuardRow,typedIRRootBooleanExtent,error){return typedIRRootBooleanGuardRow{},typedIRRootBooleanExtent{},fmt.Errorf("unproved checked boolean guard: %s",why)}
    if guard==nil||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)==0{return fail("bounded actual source guard")}
    span:=q.p.SpanNode(guard);var from IRBlockID
    for _,block:=range q.f.Blocks[1:]{if block.Term.Kind==IRBranch&&block.Term.Span==span{if from!=0{return fail("unique source guard branch")};from=block.ID}}
    if !q.block(from){return fail("exact actual source branch")}
    frame:=q.f.Blocks[from];term:=frame.Term
    if term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{return fail("exact checked condition and branch")}
    cond:=term.Inputs[0]
    before:=map[typedIRRootBooleanPoint]bool{};for pt:=range q.marked{before[pt]=true}
    logicalStart:=len(q.logical)
    ext,ok:=q.expression(guard.Cond,cond,1,0)
    if !ok||ext.last.block!=from||ext.last.index!=len(frame.Instrs)-1{return fail("exact recursively sampled condition and effect order")}
    conditionSpan:=q.p.SpanNode(guard.Cond)
    inside:=func(x,y IRSpan)bool{return x.File!=0&&x.File==y.File&&x.Start>=y.Start&&x.End<=y.End&&x.End>x.Start}
    for _,block:=range q.f.Blocks[1:]{for i,op:=range block.Instrs{
        pt:=typedIRRootBooleanPoint{block.ID,i}
        if inside(op.Span,conditionSpan)!=(q.marked[pt]&&!before[pt]){return fail("complete exact physical condition operation census")}
    }}
    yes,no:=term.Targets[0],term.Targets[1]
    if !q.block(yes)||!q.block(no)||!q.exactPred(yes,from)||!q.exactPred(no,from){return fail("exact true and false entry predecessors")}
    return typedIRRootBooleanGuardRow{Span:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},Branch:from,True:yes,False:no,Condition:cond,Logical:append([]typedIRRootBooleanLogicalRow{},q.logical[logicalStart:]...)},ext,nil
}
func(q *typedIRRootBooleanProof)nonterminalGuard(guard *ast.IfStmt,next ast.Stmt)(typedIRRootBooleanGuardRow,error){
    fail:=func(why string)(typedIRRootBooleanGuardRow,error){return typedIRRootBooleanGuardRow{},fmt.Errorf("unproved checked nonterminal boolean guard: %s",why)}
    if next==nil{return fail("bounded actual source guard continuation")}
    result,_,err:=q.conditionGuard(guard);if err!=nil{return typedIRRootBooleanGuardRow{},err}
    span:=q.p.SpanNode(guard);from,yes,no:=result.Branch,result.True,result.False
    y,n:=q.f.Blocks[yes],q.f.Blocks[no]
    if len(y.Instrs)==0||len(n.Instrs)!=0||y.Term.Kind!=IRJump||len(y.Term.Targets)!=1||n.Term.Kind!=IRJump||len(n.Term.Targets)!=1{return fail("straight-line nonterminal true arm and empty false arm")}
    join:=y.Term.Targets[0]
    if join==yes||join==no||join==from||!q.jump(yes,join,span)||!q.jump(no,join,span)||!q.exactPred(join,yes,no){return fail("exact shared nonterminal continuation predecessors")}
    // Every source statement owns a nonempty, chronologically ordered
    // contiguous group in its true arm; no copied eager operation or
    // alternate source span may execute in that arm.
    within:=func(x,y IRSpan)bool{return x.File!=0&&x.File==y.File&&x.Start>=y.Start&&x.End<=y.End&&x.End>x.Start}
    at:=0
    for _,stmt:=range guard.Body.List{
        sp:=q.p.SpanNode(stmt);start:=at
        for at<len(y.Instrs)&&within(y.Instrs[at].Span,sp){at++}
        if at==start{return fail("complete exact true arm source statement chronology")}
    }
    if at!=len(y.Instrs){return fail("complete exact true arm operation census")}
    target:=q.f.Blocks[join];first:=target.Term.Span;if len(target.Instrs)!=0{first=target.Instrs[0].Span}
    if !within(first,q.p.SpanNode(next)){return fail("exact next lexical source continuation")}
    result.Join=join;return result,nil
}
