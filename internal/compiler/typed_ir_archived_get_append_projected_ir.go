package compiler

// The original append control body consumes genuine checked typed IR and
// two explicit provider boundary calls. This receipt has no renderer,
// provider, allocation, source-ownership or execution authority.
import(
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRArchivedGetAppendProjectedIR struct{
    Status string
    Caller,Stats IRInstanceID
    LookupTuple *typedIRCheckedTupleBlankAssignmentIR
    PointerTail *typedIRCheckedTupleDirectReturnIR
    ForwardedRecord *typedIRCheckedTupleForwardedRecordIR
    ValueSlot,PointerSlot,FlagsSlot,DirectSlot,ErrorSlot,DestinationSlot,MissingSlot IRSymbolID
    Guards [5]IRBlockID
    Returns [6]IRBlockID
    StatsCalls [3]typedIRArchivedNilAppendGetIRPoint
    StatsReturn *typedIRCheckedConstantEarlyReturnIRReceipt `json:"actual_archived_stats_return,omitempty"`
    FinalAppend typedIRArchivedNilAppendGetIRPoint
    FinalValue IRValueID
    TombstoneFlag,PointerFlag int
    SourceAuthority bool
    source,p *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    lookup,pointer,stats *types.Func
    missing *types.Var
    statsGuard *types.Const
    neutral bool
    generatedPointer *typedIRArchivedProjectedPointerAppendPlan
}

func typedIRArchivedGetAppendMergeCensus(c,other *typedIRArchivedNilAppendGetCensus)bool{
    if c==nil||other==nil||c.p!=other.p||c.source!=other.source||c.f!=other.f||
        !reflect.DeepEqual(c.producers,other.producers){return false}
    for key:=range other.consumed{if c.consumed[key]{return false};c.consumed[key]=true}
    for place:=range other.places{if c.places[place]{return false};c.places[place]=true}
    return true
}

func typedIRArchivedGetAppendConstant(c *typedIRArchivedNilAppendGetCensus,info *types.Info,v IRValueID,node ast.Expr,
    want types.Type,block IRBlockID,n int64)bool{
    tv:=info.Types[node]
    if tv.Value==nil||tv.Value.Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,constant.MakeInt64(n)){return false}
    a,ok:=c.producer(v,node,IRConst,want)
    if ok{return a.point.Block==block&&len(a.op.Inputs)==0&&len(a.op.Places)==0&&
        a.op.Constant!=nil&&a.op.Constant.Kind()==constant.Int&&constant.Compare(a.op.Constant,token.EQL,tv.Value)&&c.mark(a)}
    a,ok=c.producer(v,node,IRConvert,want)
    if !ok||a.point.Block!=block||len(a.op.Inputs)!=1||!c.mark(a){return false}
    raw,ok:=c.producer(a.op.Inputs[0],node,IRConst,types.Typ[types.UntypedInt])
    return ok&&raw.point.Block==block&&raw.point.Instruction<a.point.Instruction&&len(raw.op.Inputs)==0&&
        raw.op.Constant!=nil&&raw.op.Constant.Kind()==constant.Int&&constant.Compare(raw.op.Constant,token.EQL,tv.Value)&&c.mark(raw)
}

func typedIRArchivedGetAppendMask(c *typedIRArchivedNilAppendGetCensus,info *types.Info,q *ast.IfStmt,
    flagSlot IRSymbolID,mask int)(typedIRArchivedNilAppendGetActualInstr,bool){
    outer,ok:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
    if !ok{return typedIRArchivedNilAppendGetActualInstr{},false}
    inner,ok:=ast.Unparen(outer.X).(*ast.BinaryExpr)
    if !ok{return typedIRArchivedNilAppendGetActualInstr{},false}
    a,ok:=c.find(outer,IRBinary)
    if !ok||a.op.Token!=token.NEQ||len(a.op.Inputs)!=2||len(a.op.Results)!=1||
        !typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(outer),c.typeOf(a.op.Results[0]))||!c.mark(a){return a,false}
    b,ok:=c.producer(a.op.Inputs[0],inner,IRBinary,types.Typ[types.Uint8])
    if !ok||b.point.Block!=a.point.Block||b.point.Instruction>=a.point.Instruction||b.op.Token!=token.AND||
        len(b.op.Inputs)!=2||!c.mark(b)||!c.load(b.op.Inputs[0],inner.X,flagSlot,a.point.Block)||
        !typedIRArchivedGetAppendConstant(c,info,b.op.Inputs[1],inner.Y,types.Typ[types.Uint8],a.point.Block,int64(mask))||
        !typedIRArchivedGetAppendConstant(c,info,a.op.Inputs[1],outer.Y,types.Typ[types.Uint8],a.point.Block,0){return a,false}
    return a,true
}

func typedIRArchivedGetAppendStatsTarget(source,p *IRProgram,b *typedIRInstanceBindings,caller *IRFunction,stats *types.Func,
    guard *types.Const)(IRInstanceID,bool){
    if stats==nil||guard==nil{return 0,false}
    q:=b.Graph
    ids:=q.byOrigin[stats]
    if len(ids)!=1{return 0,false}
    id:=ids[0]
    inst:=q.Instance(id)
    f:=p.Function(b.functions[id])
    if inst==nil||inst.External||inst.Origin!=stats||inst.Package==nil||inst.Package.Info==nil||inst.Decl==nil||f==nil||
        f.Decl!=inst.Decl||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(f.Params)!=1||f.Receiver!=0||len(f.Results)!=0||len(f.Locals)!=0||f.Instance!=id||f.Package!=caller.Package||
        q.archiveCutObservation!=nil&&q.archiveCutObservation.seen[id]!=""||
        !typedIRArchivedNilAppendCheckStatsDisabled(inst.Package,inst.Decl,guard)||len(f.Blocks)!=2||f.Entry!=f.Blocks[1].ID||
        len(f.Values)!=1||len(f.Places)!=1||len(f.Blocks[1].Instrs)!=0{return 0,false}
    if q.archiveCutObservation!=nil{
        receipt,e:=typedIRArchivedProjectedGetAppendStatsIRFor(p,b,f)
        if e!=nil||receipt==nil||receipt.Status!="checked_actual_archived_projected_get_append_stats_source_graph_ir_unreachable_tail"||
            !receipt.TailUnreachable||receipt.TailOperationsEmitted{return 0,false}
    }
    original:=inst.Decl.Body.List[0].(*ast.IfStmt).Body.List[0].(*ast.ReturnStmt)
    term:=f.Blocks[1].Term
    if term.Kind!=IRReturn||term.Span!=source.SpanNode(original)||term.UseResultSlots||len(term.Inputs)!=0||len(term.Targets)!=0||
        verifyTypedIRFunction(p,f)!=nil{return 0,false}
    return id,true
}

func typedIRArchivedGetAppendStatsCall(c *typedIRArchivedNilAppendGetCensus,b *typedIRInstanceBindings,
    stmt ast.Stmt,stats *types.Func,target IRInstanceID,block IRBlockID)(typedIRArchivedNilAppendGetActualInstr,*ast.CallExpr,bool){
    expr,ok:=stmt.(*ast.ExprStmt)
    if !ok{return typedIRArchivedNilAppendGetActualInstr{},nil,false}
    call,ok:=ast.Unparen(expr.X).(*ast.CallExpr)
    if !ok||len(call.Args)!=1{return typedIRArchivedNilAppendGetActualInstr{},nil,false}
    ref,ok:=b.Graph.Resolve(c.f.Instance,call.Fun)
    a,found:=c.find(call,IRCall)
    if !ok||!found||ref.Kind!=typedIRDirectFunction||ref.Origin!=stats||ref.Instance!=target||a.point.Block!=block||
        a.op.Instance!=target||a.op.Symbol!=b.functions[target]||a.op.Callee!=0||a.op.Receiver!=IRReceiverNone||
        len(a.op.Inputs)!=1||len(a.op.Results)!=0||len(a.op.Places)!=0||a.op.Spread||a.op.Ellipsis||!c.mark(a){return a,call,false}
    return a,call,true
}

func typedIRArchivedGetAppendComplete(c *typedIRArchivedNilAppendGetCensus,blank IRValueID,allowedCalls map[typedIRStaticCallablePosition]bool,
    appendPoint typedIRArchivedNilAppendGetIRPoint)bool{
    uses:=typedIRCheckedTupleUseCounts(c.f)
    n:=0
    for _,block:=range c.f.Blocks[1:]{
        if !c.blocks[block.ID]{return false}
        for j,i:=range block.Instrs{
            n++
            point:=typedIRStaticCallablePosition{block.ID,j}
            if !c.consumed[point]||len(i.SelectCases)!=0||i.SelectDefault||i.Closure!=0||
                i.Ellipsis||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Index!=0||
                i.Spread!=(i.Op==IRAppend&&block.ID==appendPoint.Block&&j==appendPoint.Instruction)||
                i.Op!=IRMethodRef&&i.Receiver!=IRReceiverNone||i.Instance!=0&&i.Op!=IRMethodRef&&!allowedCalls[point]{return false}
            if i.Op==IRLoad&&len(i.Places)==1{
                place:=c.f.Places[i.Places[0]]
                if store,ok:=c.stores[place.Symbol];ok&&!typedIRStaticCallableDominates(c.f,store,point){return false}
            }
        }
    }
    if n!=len(c.consumed)||len(c.blocks)!=len(c.f.Blocks)-1||len(c.places)!=len(c.f.Places)-1||
        len(c.producers)!=len(c.f.Values)-1||len(c.stores)!=5{return false}
    for id:=range c.producers{
        expected:=1;if id==blank{expected=0}
        if uses[id]!=expected{return false}
    }
    for id:=range uses{if _,ok:=c.producers[id];!ok{return false}}
    return true
}

func typedIRArchivedGetAppendProjectedIRFor(source,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    lookup,pointer,stats *types.Func,missing *types.Var,statsGuard *types.Const,record *types.Named,revision types.Type,
    flagSpec *typedIRArchivedNilAppendCapacitySpec,neutral bool,generated ...*typedIRArchivedProjectedPointerAppendPlan)(*typedIRArchivedGetAppendProjectedIR,error){
    fail:=func(detail string)(*typedIRArchivedGetAppendProjectedIR,error){return nil,fmt.Errorf("unproved actual projected GetAppend source/IR: %s",detail)}
    if source==nil||p==nil||b==nil||b.Graph==nil||f==nil||f.Decl==nil||f.Decl.Body==nil||lookup==nil||pointer==nil||stats==nil||
        missing==nil||statsGuard==nil||record==nil||revision==nil||flagSpec==nil||flagSpec.PointerFlag<=0||flagSpec.PointerFlag>255||
        flagSpec.TombstoneFlag<=0||flagSpec.TombstoneFlag>255||flagSpec.PointerFlag&flagSpec.TombstoneFlag!=0{return fail("actual checked source and distinct flag roles")}
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.Origin==nil||inst.Package==nil||inst.Package.Info==nil||inst.Signature==nil||len(f.Params)!=2||
        inst.Decl!=f.Decl||f.Body!=f.Decl.Body{return fail("actual same generated source frame")}
    if e:=typedIRArchivedNilAppendCheckLowerShape(inst.Package,f.Decl,inst.Origin,lookup,pointer,stats,missing,flagSpec);e!=nil{return nil,e}
    body:=f.Decl.Body.List
    assign:=body[0].(*ast.AssignStmt)
    tuple,e:=typedIRCheckedTupleBlankAssignmentIRFor(source,p,b,f,assign,lookup,3,neutral)
    if e!=nil{return nil,e}
    if len(tuple.Method.Results)!=6||len(tuple.Slots)!=6||tuple.BlankIndex!=3||tuple.Slots[3]!=0{return fail("actual ordered six-result leaf tuple")}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    errType:=types.Universe.Lookup("error").Type()
    actualTypes:=[]types.Type{byteSlice,record,types.Typ[types.Uint8],revision,types.Typ[types.Bool],errType}
    for i,t:=range actualTypes{if !types.Identical(p.Types[tuple.Method.ResultTypes[i]].Go,t){return fail("actual original checked leaf result type order")}}
    if !types.Identical(revision.Underlying(),types.Typ[types.Uint64])||!types.Identical(missing.Type(),errType)||
        !types.Identical(p.Symbols[f.Params[0]].Object.Type(),byteSlice)||!types.Identical(p.Symbols[f.Params[1]].Object.Type(),byteSlice)||
        inst.Signature.Results().Len()!=2||!types.Identical(inst.Signature.Results().At(0).Type(),byteSlice)||
        !types.Identical(inst.Signature.Results().At(1).Type(),errType){return fail("exact checked byte/error destination, revision and return types")}
    pointerRet:=body[4].(*ast.IfStmt).Body.List[0].(*ast.ReturnStmt)
    tail,e:=typedIRCheckedTupleDirectReturnIRFor(source,p,b,f,pointerRet,pointer,neutral,generated...)
    if e!=nil{return nil,e}
    forwarded,e:=typedIRCheckedTupleForwardedRecordIRFor(tuple,tail,1,1,record,[]types.BasicKind{types.Uint64,types.Uint32,types.Uint32})
    if e!=nil{return nil,e}
    statsID,ok:=typedIRArchivedGetAppendStatsTarget(source,p,b,f,stats,statsGuard)
    if !ok{return fail("actual original disabled source statistics generated single-return frame")}
    _,c,e:=typedIRCheckedTupleCallFor(source,p,b,f,ast.Unparen(assign.Rhs[0]).(*ast.CallExpr),lookup,neutral)
    if e!=nil{return nil,e}
    for i,slot:=range tuple.Slots{if slot!=0&&!c.declareStore(assign,assign.Lhs[i],slot,tuple.Method.Results[i],tuple.Method.Call.Block,tuple.Method.Call.Instruction){return fail("rejoin exact leaf tuple local stores")}}
    _,tailC,e:=typedIRCheckedTupleCallFor(source,p,b,f,ast.Unparen(pointerRet.Results[0]).(*ast.CallExpr),pointer,neutral,generated...)
    if e!=nil||!typedIRArchivedGetAppendMergeCensus(c,tailC){return fail("same actual pointer tail evaluation census")}
    out:=&typedIRArchivedGetAppendProjectedIR{Status:"checked_actual_projected_get_append_source_ir_no_provider_authority",Caller:f.Instance,Stats:statsID,
        LookupTuple:tuple,PointerTail:tail,ForwardedRecord:forwarded,ValueSlot:tuple.Slots[0],PointerSlot:tuple.Slots[1],FlagsSlot:tuple.Slots[2],
        DirectSlot:tuple.Slots[4],ErrorSlot:tuple.Slots[5],DestinationSlot:f.Params[1],TombstoneFlag:flagSpec.TombstoneFlag,PointerFlag:flagSpec.PointerFlag,
        source:source,p:p,bindings:b,frame:f,lookup:lookup,pointer:pointer,stats:stats,missing:missing,statsGuard:statsGuard,neutral:neutral,generatedPointer:tail.Method.generatedPointer}
    if !neutral{
        receipt,e:=typedIRArchivedProjectedGetAppendStatsIRFor(p,b,p.Function(b.functions[statsID]))
        if e!=nil||receipt==nil||receipt.Status!="checked_actual_archived_projected_get_append_stats_source_graph_ir_unreachable_tail"||
            !receipt.TailUnreachable||receipt.TailOperationsEmitted{return fail("actual archived stats unreachable original source receipt")}
        out.StatsReturn=receipt
    }
    for i:=1;i<len(p.Symbols);i++{s:=p.Symbols[i];if s.Object==missing{
        if out.MissingSlot!=0||!s.Global||s.External{return fail("actual unique original missing source global")}
        out.MissingSlot=IRSymbolID(i)
    }}
    if out.MissingSlot==0{return fail("actual missing source global slot")}
    info:=inst.Package.Info
    var previous *ast.IfStmt
    var previousNo IRBlockID
    allowedCalls:=map[typedIRStaticCallablePosition]bool{}
    for index:=0;index<5;index++{
        q:=body[index+1].(*ast.IfStmt)
        var guard typedIRArchivedNilAppendGetActualInstr
        switch index{
        case 0,4:
            cond:=ast.Unparen(q.Cond).(*ast.BinaryExpr)
            guard,ok=c.find(cond,IRIsNil)
            slot,op:=out.ErrorSlot,token.NEQ
            if index==4{slot,op=out.ValueSlot,token.EQL}
            ok=ok&&guard.op.Token==op&&len(guard.op.Inputs)==1&&len(guard.op.Results)==1&&
                typedIRArchivedProjectedCheckedBooleanType(info.TypeOf(cond),c.typeOf(guard.op.Results[0]))&&c.mark(guard)&&
                c.load(guard.op.Inputs[0],cond.X,slot,guard.point.Block)
        case 1:
            guard,ok=c.find(q.Cond,IRLoad)
            ok=ok&&len(guard.op.Results)==1&&types.Identical(c.typeOf(guard.op.Results[0]),types.Typ[types.Bool])&&
                c.load(guard.op.Results[0],q.Cond,out.DirectSlot,guard.point.Block)
        case 2:
            guard,ok=typedIRArchivedGetAppendMask(c,info,q,out.FlagsSlot,out.TombstoneFlag)
        case 3:
            guard,ok=typedIRArchivedGetAppendMask(c,info,q,out.FlagsSlot,out.PointerFlag)
        }
        if !ok{return fail(fmt.Sprintf("actual checked guard %d",index))}
        if index==0{
            if guard.point.Block!=tuple.Method.Call.Block{return fail("actual entry tuple/error edge")}
        }else if !c.falseContinuation(previous,previousNo,guard.point.Block){return fail(fmt.Sprintf("actual guard false edge %d",index))}
        yes,no,ok:=c.branch(q,guard)
        if !ok{return fail(fmt.Sprintf("actual checked guard edge %d",index))}
        out.Guards[index],out.Returns[index]=guard.point.Block,yes
        previous,previousNo=q,no
        r:=q.Body.List[len(q.Body.List)-1].(*ast.ReturnStmt)
        values,ok:=c.returnAt(r,yes)
        if !ok{return fail(fmt.Sprintf("actual original returning edge %d",index))}
        switch index{
        case 0:
            ok=c.load(values[0],r.Results[0],out.DestinationSlot,yes)&&c.load(values[1],r.Results[1],out.ErrorSlot,yes)
        case 1,4:
            call,arg,ok:=typedIRArchivedGetAppendStatsCall(c,b,q.Body.List[0],stats,statsID,yes)
            if !ok{return fail("actual original disabled statistics call")}
            allowedCalls[typedIRStaticCallablePosition{call.point.Block,call.point.Instruction}]=true
            if index==1{
                out.StatsCalls[0]=call.point
                sub:=ast.Unparen(arg.Args[0]).(*ast.BinaryExpr)
                actual,ok:=c.producer(call.op.Inputs[0],sub,IRBinary,types.Typ[types.Int])
                if !ok||actual.op.Token!=token.SUB||len(actual.op.Inputs)!=2||actual.point.Block!=yes||!c.mark(actual)||
                    !c.length(actual.op.Inputs[0],ast.Unparen(sub.X).(*ast.CallExpr),"len",IRLen,out.ValueSlot,yes)||
                    !c.length(actual.op.Inputs[1],ast.Unparen(sub.Y).(*ast.CallExpr),"len",IRLen,out.DestinationSlot,yes){return fail("actual evaluated direct len subtraction statistics")}
            }else{
                out.StatsCalls[1]=call.point
                if !typedIRArchivedGetAppendConstant(c,info,call.op.Inputs[0],arg.Args[0],types.Typ[types.Int],yes,0){return fail("actual evaluated nil inline zero statistics")}
            }
            slot:=out.ValueSlot;if index==4{slot=out.DestinationSlot}
            if !c.load(values[0],r.Results[0],slot,yes)||!c.zero(values[1],r.Results[1],errType,yes){return fail("actual original statistics branch return")}
        case 2:
            ok=c.load(values[0],r.Results[0],out.DestinationSlot,yes)&&c.load(values[1],r.Results[1],out.MissingSlot,yes)
        case 3:
            ok=tail.Return==yes&&len(values)==2&&values[0]==tail.Method.Results[0]&&values[1]==tail.Method.Results[1]
        }
        if !ok{return fail(fmt.Sprintf("actual original return values %d",index))}
    }
    r:=body[7].(*ast.ReturnStmt)
    appendCall:=ast.Unparen(r.Results[0]).(*ast.CallExpr)
    final,ok:=c.find(appendCall,IRAppend)
    if !ok||!c.falseContinuation(previous,previousNo,final.point.Block)||final.op.Symbol==0||int(final.op.Symbol)>=len(p.Symbols)||
        p.Symbols[final.op.Symbol].Object!=types.Universe.Lookup("append")||!final.op.Spread||final.op.Ellipsis||len(final.op.Inputs)!=2||
        len(final.op.Results)!=1||len(final.op.Places)!=0||!types.Identical(c.typeOf(final.op.Results[0]),byteSlice)||!c.mark(final)||
        !c.load(final.op.Inputs[0],appendCall.Args[0],out.DestinationSlot,final.point.Block)||
        !c.load(final.op.Inputs[1],appendCall.Args[1],out.ValueSlot,final.point.Block){return fail("actual final one-spread append path")}
    call,expr,ok:=typedIRArchivedGetAppendStatsCall(c,b,body[6],stats,statsID,final.point.Block)
    if !ok||call.point.Instruction>=final.point.Instruction||
        !c.length(call.op.Inputs[0],ast.Unparen(expr.Args[0]).(*ast.CallExpr),"len",IRLen,out.ValueSlot,final.point.Block){return fail("actual evaluated final len statistics")}
    out.StatsCalls[2]=call.point
    allowedCalls[typedIRStaticCallablePosition{call.point.Block,call.point.Instruction}]=true
    values,ok:=c.returnAt(r,final.point.Block)
    if !ok||values[0]!=final.op.Results[0]||!c.zero(values[1],r.Results[1],errType,final.point.Block){return fail("actual final appended slice and nil error return")}
    out.Returns[5],out.FinalAppend,out.FinalValue=final.point.Block,final.point,final.op.Results[0]
    if !typedIRArchivedGetAppendComplete(c,tuple.BlankValue,allowedCalls,final.point){return fail("complete actual source operation/CFG/SSA census")}
    return out,nil
}
