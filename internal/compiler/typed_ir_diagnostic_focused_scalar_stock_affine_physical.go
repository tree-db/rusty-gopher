package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
)

type typedIRArchiveScalarStockAffineViewRow struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Result IRValueID `json:"result"`
    Base IRValueID `json:"base"`
    Inputs []IRValueID `json:"inputs"`
    BoundMask uint8 `json:"bound_mask"`
    RequiredMin int `json:"required_min"`
    GuardBranch IRBlockID `json:"guard_branch"`
    GuardEdge int `json:"guard_edge"`
    GuardTarget IRBlockID `json:"guard_target"`
}
type typedIRArchiveScalarStockAffineReceipt struct{
    LengthSymbols [2]IRSymbolID `json:"length_symbols"`
    MinSymbol IRSymbolID `json:"min_symbol"`
    MinBranch IRBlockID `json:"min_branch"`
    MinTrue IRBlockID `json:"min_true"`
    MinJoin IRBlockID `json:"min_join"`
    Views []typedIRArchiveScalarStockAffineViewRow `json:"views"`
}
type typedIRScalarStockAffinePhysical struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    info *types.Info
    source *typedIRScalarStockAffineSource
    points map[IRValueID]typedIRArchiveRootCutProducer
    uses map[IRValueID]int
    slots map[*types.Var]IRSymbolID
    receipt *typedIRArchiveScalarStockAffineReceipt
}
func(a *typedIRScalarStockAffinePhysical) valid(id IRBlockID)bool{
    return id>0&&int(id)<len(a.f.Blocks)&&a.f.Blocks[id].ID==id
}
func(a *typedIRScalarStockAffinePhysical) reachable(start,target,avoid,omit IRBlockID,edge int)bool{
    seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{start}
    for len(todo)>0{
        id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
        if !a.valid(id)||id==avoid||seen[id]{continue}
        if id==target{return true};seen[id]=true
        for j,next:=range a.f.Blocks[id].Term.Targets{if id!=omit||j!=edge{todo=append(todo,next)}}
    }
    return false
}
func(a *typedIRScalarStockAffinePhysical) dominates(from,to IRBlockID)bool{
    return a.valid(from)&&a.valid(to)&&a.reachable(a.f.Entry,to,0,0,-1)&&
        (from==to||!a.reachable(a.f.Entry,to,from,0,-1))
}
func(a *typedIRScalarStockAffinePhysical) dominatesEdge(from IRBlockID,edge int,to IRBlockID)bool{
    if !a.valid(from)||!a.valid(to)||edge<0||edge>=len(a.f.Blocks[from].Term.Targets){return false}
    next:=a.f.Blocks[from].Term.Targets[edge]
    return a.valid(next)&&a.reachable(a.f.Entry,from,0,0,-1)&&a.reachable(next,to,0,0,-1)&&!a.reachable(a.f.Entry,to,0,from,edge)
}
func(a *typedIRScalarStockAffinePhysical) branch(node *ast.IfStmt)(IRBlockID,error){
    fail:=func()(IRBlockID,error){return 0,fmt.Errorf("different actual affine source branch")}
    if node==nil{return fail()}
    found:=IRBlockID(0)
    for _,block:=range a.f.Blocks[1:]{
        if block.Term.Kind!=IRBranch||block.Term.Span!=a.p.SpanNode(node){continue}
        t:=block.Term
        if found!=0||len(t.Inputs)!=1||len(t.Targets)!=2||t.Targets[0]==t.Targets[1]||!a.valid(t.Targets[0])||!a.valid(t.Targets[1]){return fail()}
        found=block.ID
    }
    if found==0{return fail()};return found,nil
}
func(a *typedIRScalarStockAffinePhysical) sample(expr ast.Expr,id IRValueID,block IRBlockID,after,before int)(int,error){
    fail:=func()(int,error){return -1,fmt.Errorf("different actual canonical affine sampled source")}
    index,e:=typedIRArchiveRootCutArgument(a.p,a.f,a.info,expr,id,a.points,nil,block,after,before)
    if e!=nil{return fail()}
    x:=ast.Unparen(expr);point:=a.points[id]
    if point.op.Type!=a.f.Values[id].Type{return fail()}
    switch y:=x.(type){
    case *ast.Ident:
        object,_:=a.info.Uses[y].(*types.Var);want:=a.slots[object]
        if want==0||point.op.Op!=IRLoad||len(point.op.Places)!=1||point.op.Places[0]==0||int(point.op.Places[0])>=len(a.f.Places){return fail()}
        pl:=a.f.Places[point.op.Places[0]]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol!=want||pl.Span!=a.p.SpanNode(y){return fail()}
    case *ast.BasicLit:
        if _,ok:=typedIRScalarStockAffineLiteral(a.info,y);!ok{return fail()}
    case *ast.BinaryExpr:
        if len(point.op.Inputs)!=2{return fail()}
        left,e:=a.sample(y.X,point.op.Inputs[0],block,after,point.index);if e!=nil{return fail()}
        if _,e=a.sample(y.Y,point.op.Inputs[1],block,left,point.index);e!=nil{return fail()}
    default:return fail()
    }
    return index,nil
}
func(a *typedIRScalarStockAffinePhysical) condition(node *ast.IfStmt,block IRBlockID,after int)error{
    fail:=func()error{return fmt.Errorf("different actual affine checked condition samples")}
    if !a.valid(block){return fail()}
    term:=a.f.Blocks[block].Term
    x,ok:=ast.Unparen(node.Cond).(*ast.BinaryExpr)
    if !ok||len(term.Inputs)!=1{return fail()}
    point,ok:=a.points[term.Inputs[0]]
    if !ok||point.block!=block||point.index<=after||point.op.Op!=IRBinary||point.op.Token!=x.Op||
        point.op.Span!=a.p.SpanNode(x)||len(point.op.Results)!=1||point.op.Results[0]!=term.Inputs[0]||
        len(point.op.Inputs)!=2||len(point.op.Places)!=0||term.Inputs[0]==0||int(term.Inputs[0])>=len(a.f.Values){return fail()}
    result:=a.f.Values[term.Inputs[0]]
    if result.Type==0||int(result.Type)>=len(a.p.Types)||point.op.Type!=result.Type||result.Span!=a.p.SpanNode(x){return fail()}
    actual:=a.p.Types[result.Type].Go
    if !types.Identical(actual,a.info.TypeOf(x))||
        !types.Identical(actual,types.Typ[types.Bool])&&!types.Identical(actual,types.Typ[types.UntypedBool]){return fail()}
    left,e:=a.sample(x.X,point.op.Inputs[0],block,after,point.index);if e!=nil{return fail()}
    if _,e=a.sample(x.Y,point.op.Inputs[1],block,left,point.index);e!=nil{return fail()}
    return nil
}
type typedIRScalarStockAffineWrite struct{
    block IRBlockID
    index int
    op IRInstr
}
func newTypedIRScalarStockAffinePhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    source *typedIRScalarStockAffineSource,points map[IRValueID]typedIRArchiveRootCutProducer,uses map[IRValueID]int,backedge *typedIRScalarStockCountedEdge)(*typedIRScalarStockAffinePhysical,error){
    fail:=func()(*typedIRScalarStockAffinePhysical,error){return nil,fmt.Errorf("different actual checked affine minimum length custody")}
    if p==nil||b==nil||b.Program!=p||f==nil||info==nil||source==nil||b.Graph==nil||f.Instance==0||
        b.functions[f.Instance]!=f.Symbol||len(f.Blocks)>257{return fail()}
    a:=&typedIRScalarStockAffinePhysical{p:p,b:b,f:f,info:info,source:source,points:points,uses:uses,slots:map[*types.Var]IRSymbolID{},
        receipt:&typedIRArchiveScalarStockAffineReceipt{}}
    if !a.valid(f.Entry){return fail()}
    // The original affine profile is acyclic. The separate counted
    // proof must independently authenticate the single ordinary post
    // jump before passing its exact edge; no other cycle is admitted.
    if backedge!=nil{
        if !a.valid(backedge.post)||!a.valid(backedge.header)||backedge.post==backedge.header{return fail()}
        term:=f.Blocks[backedge.post].Term
        if term.Kind!=IRJump||len(term.Targets)!=1||term.Targets[0]!=backedge.header{return fail()}
    }
    colors:=map[IRBlockID]uint8{}
    var visit func(IRBlockID)bool
    visit=func(id IRBlockID)bool{
        if !a.valid(id)||colors[id]==1{return false};if colors[id]==2{return true};colors[id]=1
        for _,next:=range f.Blocks[id].Term.Targets{
            if backedge!=nil&&id==backedge.post&&next==backedge.header{continue}
            if !visit(next){return false}
        };colors[id]=2;return true
    }
    for _,block:=range f.Blocks[1:]{if !visit(block.ID){return fail()}}
    owned:=map[IRSymbolID]bool{}
    objects:=[]*types.Var{source.bases[0],source.bases[1],source.lengthVars[0],source.lengthVars[1],source.min}
    for i,obj:=range objects{
        if obj==nil{return fail()}
        id:=b.locals[f.Instance][obj]
        if id==0||int(id)>=len(p.Symbols)||owned[id]{return fail()}
        row:=p.Symbols[id]
        if row.ID!=id||row.Object!=obj||row.Kind!=IRSymbolVar||row.Package!=f.Package||row.Global||row.External||row.Type==0||
            int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,obj.Type()){return fail()}
        count:=0
        for group,ids:=range [][]IRSymbolID{f.Params,f.Locals,f.Results,f.Captures,f.CapturedCells}{
            for _,member:=range ids{
                if member==0||int(member)>=len(p.Symbols){return fail()}
                if p.Symbols[member].Object!=obj{continue}
                if member!=id||group!=0&&i<2||group!=1&&i>=2{return fail()}
                count++
            }
        }
        if count!=1{return fail()}
        owned[id]=true;a.slots[obj]=id
    }
    // Exact physical declaration/store census for all proof-bearing
    // locals, including direct-symbol and place-target writer forms.
    declarations:=map[IRSymbolID]typedIRScalarStockAffineWrite{}
    stores:=map[IRSymbolID][]typedIRScalarStockAffineWrite{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op!=IRDeclare&&op.Op!=IRStore&&op.Op!=IRZero{continue}
        if owned[op.Symbol]{
            if op.Op!=IRDeclare||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0||
                op.Type!=p.Symbols[op.Symbol].Type||declarations[op.Symbol].block!=0{return fail()}
            declarations[op.Symbol]=typedIRScalarStockAffineWrite{block.ID,j,op}
        }
        for _,placeID:=range op.Places{
            if placeID==0||int(placeID)>=len(f.Places){return fail()}
            pl:=f.Places[placeID];if !owned[pl.Symbol]{continue}
            if op.Op!=IRStore||op.Symbol!=0||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||
                pl.Kind!=IRPlaceSymbol||pl.ID!=placeID||pl.Type!=p.Symbols[pl.Symbol].Type{return fail()}
            stores[pl.Symbol]=append(stores[pl.Symbol],typedIRScalarStockAffineWrite{block.ID,j,op})
        }
    }}
    if len(declarations)!=3||len(stores)!=3{return fail()}
    declAt:=func(id IRSymbolID,stmt ast.Stmt,block IRBlockID)int{
        d:=declarations[id];if d.block!=block||d.op.Span!=p.SpanNode(stmt){return -1};return d.index
    }
    storeAt:=func(w typedIRScalarStockAffineWrite,stmt ast.Stmt,lhs ast.Expr,block IRBlockID,after int)bool{
        return w.block==block&&w.index>after&&w.op.Span==p.SpanNode(stmt)&&f.Places[w.op.Places[0]].Span==p.SpanNode(lhs)
    }
    entry:=f.Entry
    var ls [2]typedIRScalarStockAffineWrite
    var ld [2]int
    lenAfter:=-1
    for i,obj:=range source.lengthVars{
        id:=a.slots[obj];a.receipt.LengthSymbols[i]=id
        if len(stores[id])!=1{return fail()};ls[i]=stores[id][0];ld[i]=declAt(id,source.lengths,entry)
        if ld[i]<0||!storeAt(ls[i],source.lengths,source.lengths.Lhs[i],entry,ld[i]){return fail()}
        value:=ls[i].op.Inputs[0];point,ok:=points[value]
        call,ok2:=ast.Unparen(source.lengths.Rhs[i]).(*ast.CallExpr)
        if !ok||!ok2||point.block!=entry||point.index<=lenAfter||point.index>=ld[i]||point.op.Op!=IRLen||
            point.op.Span!=p.SpanNode(call)||len(point.op.Inputs)!=1||len(point.op.Results)!=1||point.op.Results[0]!=value||
            len(point.op.Places)!=0||point.op.Symbol==0||int(point.op.Symbol)>=len(p.Symbols)||
            p.Symbols[point.op.Symbol].Object!=types.Universe.Lookup("len")||uses[value]!=1||value==0||int(value)>=len(f.Values)||
            f.Values[value].Type==0||int(f.Values[value].Type)>=len(p.Types)||point.op.Type!=f.Values[value].Type||
            f.Values[value].Span!=p.SpanNode(call)||!types.Identical(p.Types[f.Values[value].Type].Go,types.Typ[types.Int]){return fail()}
        if _,e:=a.sample(call.Args[0],point.op.Inputs[0],entry,lenAfter,point.index);e!=nil{return fail()}
        lenAfter=point.index
    }
    if lenAfter>=ld[0]||ld[0]>=ld[1]||ld[1]>=ls[0].index||ls[0].index>=ls[1].index{return fail()}
    min:=a.slots[source.min];a.receipt.MinSymbol=min
    if len(stores[min])!=2{return fail()}
    var init,update typedIRScalarStockAffineWrite
    for _,w:=range stores[min]{
        switch w.op.Span{
        case p.SpanNode(source.initial):if init.block!=0{return fail()};init=w
        case p.SpanNode(source.update):if update.block!=0{return fail()};update=w
        default:return fail()
        }
    }
    md:=declAt(min,source.initial,entry)
    if md<=ls[1].index||!storeAt(init,source.initial,source.initial.Lhs[0],entry,md){return fail()}
    if _,e:=a.sample(source.initial.Rhs[0],init.op.Inputs[0],entry,ls[1].index,md);e!=nil{return fail()}
    branch,e:=a.branch(source.choose)
    if e!=nil||branch!=entry||a.condition(source.choose,branch,init.index)!=nil{return fail()}
    term:=f.Blocks[branch].Term
    yes,no:=term.Targets[0],term.Targets[1]
    if !storeAt(update,source.update,source.update.Lhs[0],yes,-1)||len(f.Blocks[yes].Instrs)!=2||update.index!=1||len(f.Blocks[no].Instrs)!=0{return fail()}
    if _,e:=a.sample(source.update.Rhs[0],update.op.Inputs[0],yes,-1,update.index);e!=nil{return fail()}
    jump:=func(id IRBlockID)(IRBlockID,bool){
        t:=f.Blocks[id].Term
        if t.Kind!=IRJump||t.Span!=p.SpanNode(source.choose)||len(t.Inputs)!=0||len(t.Targets)!=1||!a.valid(t.Targets[0]){return 0,false}
        return t.Targets[0],true
    }
    join,ok:=jump(yes);other,ok2:=jump(no)
    if !ok||!ok2||join!=other||join==yes||join==no||join==entry{return fail()}
    pred:=map[IRBlockID][]IRBlockID{}
    for _,block:=range f.Blocks[1:]{for _,target:=range block.Term.Targets{pred[target]=append(pred[target],block.ID)}}
    if len(pred[yes])!=1||pred[yes][0]!=entry||len(pred[no])!=1||pred[no][0]!=entry||len(pred[join])!=2||
        !((pred[join][0]==yes&&pred[join][1]==no)||(pred[join][0]==no&&pred[join][1]==yes)){return fail()}
    a.receipt.MinBranch,a.receipt.MinTrue,a.receipt.MinJoin=entry,yes,join
    return a,nil
}
func(a *typedIRScalarStockAffinePhysical) view(source *typedIRScalarStockAffineView,value IRValueID,block IRBlockID,after,before int)(typedIRArchiveScalarStockAffineViewRow,int,error){
    fail:=func()(typedIRArchiveScalarStockAffineViewRow,int,error){return typedIRArchiveScalarStockAffineViewRow{},-1,fmt.Errorf("different actual checked affine slice view or guard custody")}
    if a==nil||source==nil||source.expr==nil||value==0||int(value)>=len(a.f.Values)||!a.dominates(a.receipt.MinJoin,block){return fail()}
    p,f:=a.p,a.f;x:=source.expr
    point,ok:=a.points[value]
    if !ok||point.block!=block||point.index<=after||point.index>=before||point.op.Op!=IRSliceView||
        point.op.Span!=p.SpanNode(x)||f.Values[value].Span!=p.SpanNode(x)||len(point.op.Results)!=1||point.op.Results[0]!=value||
        len(point.op.Places)!=0||a.uses[value]!=1||f.Values[value].Type==0||int(f.Values[value].Type)>=len(p.Types)||
        point.op.Type!=f.Values[value].Type||!types.Identical(p.Types[f.Values[value].Type].Go,types.NewSlice(types.Typ[types.Uint8])){return fail()}
    var mask uint8;inputs:=[]ast.Expr{x.X}
    for i,bound:=range []ast.Expr{x.Low,x.High}{if bound!=nil{mask|=1<<uint(i);inputs=append(inputs,bound)}}
    if point.op.BoundMask!=mask||len(point.op.Inputs)!=len(inputs){return fail()}
    last:=after
    for i,arg:=range inputs{
        var e error
        last,e=a.sample(arg,point.op.Inputs[i],block,last,point.index);if e!=nil{return fail()}
    }
    row:=typedIRArchiveScalarStockAffineViewRow{Source:typedIRArchiveLocalIRSpan{Known:true,Start:point.op.Span.Start,End:point.op.Span.End},
        Block:block,Instruction:point.index,Result:value,Base:point.op.Inputs[0],Inputs:append([]IRValueID(nil),point.op.Inputs...),BoundMask:mask,RequiredMin:source.required}
    for _,guard:=range source.guards{
        checked,ok:=a.source.guard(a.info,guard.node,guard.edge)
        if !ok||checked!=guard||checked.lower<source.required{continue}
        id,e:=a.branch(guard.node)
        if e!=nil||!a.dominates(a.receipt.MinJoin,id)||a.condition(guard.node,id,-1)!=nil||!a.dominatesEdge(id,guard.edge,block){continue}
        row.GuardBranch,row.GuardEdge,row.GuardTarget=id,guard.edge,f.Blocks[id].Term.Targets[guard.edge];break
    }
    if row.GuardBranch==0||row.GuardTarget==0{return fail()}
    return row,point.index,nil
}
