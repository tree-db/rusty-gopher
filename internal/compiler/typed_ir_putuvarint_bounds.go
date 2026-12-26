package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// The first PutUvarint provider owns only a checked direct ordinary
// call on an explicitly bounded sampled byte-slice view. If either
// source bound is unknown, or the value needs more bytes than the
// proved length, this is not an admitted call. In particular no short
// write or Go bounds-panic behavior is inferred or replaced.
type typedIRPutUvarintPoint struct{
    block IRBlockID
    index int
    op IRInstr
}

func typedIRPutUvarintPlain(i IRInstr)bool{
    return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&
        i.DeclaringReceiver==0&&len(i.FieldPath)==0&&len(i.SelectCases)==0&&!i.SelectDefault&&
        !i.Spread&&!i.Ellipsis&&len(i.CompositeKeys)==0&&i.Index==0&&i.Token==token.ILLEGAL
}

func typedIRPutUvarintConst(p *IRProgram,f *IRFunction,point typedIRPutUvarintPoint,value IRValueID,source ast.Expr)bool{
    i:=point.op
    return value!=0&&int(value)<len(f.Values)&&f.Values[value].ID==value&&i.Type!=0&&
        int(i.Type)<len(p.Types)&&f.Values[value].Type==i.Type&&i.Op==IRConst&&typedIRPutUvarintPlain(i)&&
        i.BoundMask==0&&len(i.Places)==0&&len(i.Inputs)==0&&len(i.Results)==1&&i.Results[0]==value&&
        i.Constant!=nil&&i.Constant.Kind()==constant.Int&&source!=nil&&i.Span==p.SpanNode(source)
}

func(q *typedIRVarintProvider) putSufficientView(f *IRFunction,call IRInstr,fn *types.Func)bool{
    if q==nil||q.program==nil||f==nil||fn==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||len(f.Blocks)<2||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(call.Inputs)!=2{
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
    // The original directly selected stock declaration and physical
    // call/view spans must match the actual lowered call and producers.
    var source *ast.CallExpr
    count:=0
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if c,ok:=node.(*ast.CallExpr);ok&&p.SpanNode(c)==call.Span{
            source=c;count++
        }
        return true
    })
    if count!=1||source==nil||len(source.Args)!=2||source.Ellipsis.IsValid(){return false}
    selection,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
    if !ok||owner.Info.Selections[selection]!=nil||owner.Info.Uses[selection.Sel]!=fn{return false}
    view,ok:=ast.Unparen(source.Args[0]).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Low==nil||view.High==nil||view.Max!=nil||
        !types.Identical(owner.Info.TypeOf(view),byts)||!types.Identical(owner.Info.TypeOf(view.X),byts){
        return false
    }
    // Prove the actual unique SSA producers in the same concrete block,
    // in checked evaluation order. No reaching-definition, alias/header
    // identity, capacity, or implicit upper-bound inference is needed.
    producers:=map[IRValueID]typedIRPutUvarintPoint{}
    var at typedIRPutUvarintPoint
    actualCalls:=0
    for j,b:=range f.Blocks[1:]{
        if b.ID!=IRBlockID(j+1){return false}
        for index,i:=range b.Instrs{
            point:=typedIRPutUvarintPoint{b.ID,index,i}
            if reflect.DeepEqual(i,call){at=point;actualCalls++}
            for _,v:=range i.Results{
                if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return false}
                if _,exists:=producers[v];exists{return false}
                producers[v]=point
            }
        }
    }
    if actualCalls!=1{return false}
    vp,ok:=producers[call.Inputs[0]]
    vi:=vp.op
    if !ok||vp.block!=at.block||vp.index>=at.index||vi.Op!=IRSliceView||
        !typedIRPutUvarintPlain(vi)||vi.BoundMask!=3||vi.Constant!=nil||len(vi.Places)!=0||
        len(vi.Inputs)!=3||len(vi.Results)!=1||vi.Results[0]!=call.Inputs[0]||vi.Span!=p.SpanNode(view)||
        vi.Type!=f.Values[call.Inputs[0]].Type||!q.valueMatches(f,vi.Inputs[0],byts){
        return false
    }
    base,ok:=producers[vi.Inputs[0]]
    if !ok||base.block!=at.block||base.index>=vp.index||base.op.Span!=p.SpanNode(view.X){return false}
    // Numeric literal or compile-time constant bound; the actual IR
    // constant and its exact checked source value must agree.
    bound:=func(value IRValueID,expr ast.Expr,previous int)(int64,int,bool){
        point,ok:=producers[value]
        info:=owner.Info.Types[expr]
        if !ok||point.block!=at.block||point.index<=previous||point.index>=vp.index||
            info.Value==nil||info.Value.Kind()!=constant.Int||info.Type==nil||
            !types.Identical(types.Default(info.Type),types.Typ[types.Int])||
            !typedIRPutUvarintConst(p,f,point,value,expr)||
            p.Types[point.op.Type].Go==nil||
            !types.Identical(types.Default(p.Types[point.op.Type].Go),types.Typ[types.Int]){
            return 0,0,false
        }
        n,ok:=constant.Int64Val(point.op.Constant)
        expected,yes:=constant.Int64Val(info.Value)
        return n,point.index,ok&&yes&&n>=0&&n==expected
    }
    low,lowAt,ok:=bound(vi.Inputs[1],view.Low,base.index)
    high,_,yes:=bound(vi.Inputs[2],view.High,lowAt)
    if !ok||!yes||high<low{return false}
    length:=high-low // both nonnegative and ordered; cannot overflow int64
    scalar,ok:=producers[call.Inputs[1]]
    if !ok||scalar.block!=at.block||scalar.index<=vp.index||scalar.index>=at.index||
        scalar.op.Span!=p.SpanNode(source.Args[1]){
        return false
    }
    // On a successfully formed checked view, len is exactly high-low,
    // independent of its backing alias or capacity. uint64 needs at most
    // ten bytes. A smaller view is admitted only for an actual constant
    // value whose exact canonical encoding needs no more than len.
    if length>=10{return true}
    value:=owner.Info.Types[source.Args[1]].Value
    if value==nil||value.Kind()!=constant.Int||
        !typedIRPutUvarintConst(p,f,scalar,call.Inputs[1],source.Args[1]){
        return false
    }
    x,ok:=constant.Uint64Val(scalar.op.Constant)
    expected,yes:=constant.Uint64Val(value)
    if !ok||!yes||x!=expected{return false}
    needed:=int64(1)
    for x>=0x80{x>>=7;needed++}
    return length>=needed
}
