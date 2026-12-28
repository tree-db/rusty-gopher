package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRScalarStockCountedEdge struct{entry,header,body,post,done IRBlockID}
type typedIRArchiveScalarStockCountedRead struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Place IRPlaceID `json:"place"`
    Base IRValueID `json:"base"`
    Index IRValueID `json:"index"`
    Result IRValueID `json:"result"`
    Consumer IRValueID `json:"consumer"`
}
type typedIRArchiveScalarStockCountedReceipt struct{
    IndexSymbol IRSymbolID `json:"index_symbol"`
    Entry IRBlockID `json:"entry"`
    Header IRBlockID `json:"header"`
    Body IRBlockID `json:"body"`
    Post IRBlockID `json:"post"`
    Done IRBlockID `json:"done"`
    Fresh bool `json:"fresh_iteration_slot"`
    Reads []typedIRArchiveScalarStockCountedRead `json:"reads"`
}

// This preliminary shape only identifies the possible one backedge
// for the affine DAG check. Full source/slot/producer/CFG proof below
// is mandatory before any private receipt or emission is constructed.
func typedIRScalarStockCountedEdgeFor(p *IRProgram,f *IRFunction,s *typedIRScalarStockCountedSource)(*typedIRScalarStockCountedEdge,error){
    fail:=func()(*typedIRScalarStockCountedEdge,error){return nil,fmt.Errorf("different actual counted source loop edges")}
    if p==nil||f==nil||s==nil||s.node==nil{return fail()}
    span:=p.SpanNode(s.node)
    out:=&typedIRScalarStockCountedEdge{}
    for _,block:=range f.Blocks[1:]{
        if block.Term.Kind==IRBranch&&block.Term.Span==span{
            if out.header!=0||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2{return fail()}
            out.header,out.body,out.done=block.ID,block.Term.Targets[0],block.Term.Targets[1]
        }
    }
    if out.header==0||out.body==0||out.done==0{return fail()}
    for _,block:=range f.Blocks[1:]{
        for _,target:=range block.Term.Targets{if target==out.header{
            t:=block.Term
            if t.Kind!=IRJump||t.Span!=span||len(t.Inputs)!=0||len(t.Targets)!=1{return fail()}
            initial,post:=false,false
            for _,op:=range block.Instrs{
                if op.Op==IRStore&&op.Span==p.SpanNode(s.init){initial=true}
                if op.Op==IRStore&&op.Span==p.SpanNode(s.post){post=true}
            }
            if initial==post{return fail()}
            if initial{if out.entry!=0{return fail()};out.entry=block.ID}else{if out.post!=0{return fail()};out.post=block.ID}
        }}
    }
    ids:=map[IRBlockID]bool{}
    for _,id:=range []IRBlockID{out.entry,out.header,out.body,out.post,out.done}{
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||ids[id]{return fail()};ids[id]=true
    }
    return out,nil
}

func typedIRScalarStockCountedPhysical(a *typedIRScalarStockAffinePhysical,s *typedIRScalarStockCountedSource,edge *typedIRScalarStockCountedEdge)(
    *typedIRArchiveScalarStockCountedReceipt,map[typedIRFocusedScalarStockSite]IRInstr,error){
    fail:=func()(*typedIRArchiveScalarStockCountedReceipt,map[typedIRFocusedScalarStockSite]IRInstr,error){
        return nil,nil,fmt.Errorf("different actual checked counted byte prefix loop custody")
    }
    if a==nil||s==nil||edge==nil||!a.dominates(a.receipt.MinJoin,edge.entry){return fail()}
    p,b,f,info:=a.p,a.b,a.f,a.info
    if b.Graph==nil||b.functions[f.Instance]!=f.Symbol||b.Graph.Instance(f.Instance)==nil{return fail()}
    slot:=b.locals[f.Instance][s.index]
    if slot==0||int(slot)>=len(p.Symbols){return fail()}
    row:=p.Symbols[slot]
    if row.ID!=slot||row.Object!=s.index||row.Kind!=IRSymbolVar||row.Package!=f.Package||row.Global||row.External||
        row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,types.Typ[types.Int]){return fail()}
    count:=0
    for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,id:=range ids{
            if id==0||int(id)>=len(p.Symbols){return fail()}
            if p.Symbols[id].Object!=s.index{continue}
            if id!=slot||group!=0{return fail()};count++
        }
    }
    if count!=1||f.Receiver==slot{return fail()}
    local:=*a;local.slots=map[*types.Var]IRSymbolID{}
    for obj,id:=range a.slots{if obj==s.index||id==slot{return fail()};local.slots[obj]=id}
    local.slots[s.index]=slot
    out:=&typedIRArchiveScalarStockCountedReceipt{IndexSymbol:slot,Entry:edge.entry,Header:edge.header,Body:edge.body,Post:edge.post,Done:edge.done}
    indexes:=map[typedIRFocusedScalarStockSite]IRInstr{}
    marks:=map[typedIRFocusedScalarStockSite]bool{}
    reads:=map[*ast.IndexExpr]bool{}
    use:=map[IRValueID]int{}
    for id,n:=range a.uses{use[id]=n}
    placeUses:=map[IRPlaceID]int{}
    for _,pl:=range f.Places[1:]{if pl.Base!=0{use[pl.Base]++};if pl.Index!=0{use[pl.Index]++}}
    pred:=map[IRBlockID][]IRBlockID{}
    for _,block:=range f.Blocks[1:]{
        for _,target:=range block.Term.Targets{pred[target]=append(pred[target],block.ID)}
        for _,op:=range block.Instrs{for _,id:=range op.Places{placeUses[id]++}}
    }
    onlyPred:=func(to,from IRBlockID)bool{return len(pred[to])==1&&pred[to][0]==from}
    if len(pred[edge.header])!=2||!((pred[edge.header][0]==edge.entry&&pred[edge.header][1]==edge.post)||
        (pred[edge.header][1]==edge.entry&&pred[edge.header][0]==edge.post))||!onlyPred(edge.body,edge.header)||!onlyPred(edge.done,edge.header){return fail()}
    span:=p.SpanNode(s.node)
    jump:=func(from,to IRBlockID,sp IRSpan)bool{
        if !a.valid(from)||!a.valid(to){return false}
        t:=f.Blocks[from].Term
        return t.Kind==IRJump&&t.Span==sp&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==to&&!t.UseResultSlots
    }
    if !jump(edge.entry,edge.header,span)||!jump(edge.post,edge.header,span){return fail()}
    whole:=func(id IRPlaceID,sp IRSpan)bool{
        if id==0||int(id)>=len(f.Places){return false}
        pl:=f.Places[id]
        return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Type==row.Type&&pl.Span==sp&&
            pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
    }
    value:=func(id IRValueID,op IRInstr,sp IRSpan,typ types.Type)bool{
        if id==0||int(id)>=len(f.Values){return false};v:=f.Values[id]
        return v.ID==id&&v.Type!=0&&int(v.Type)<len(p.Types)&&v.Type==op.Type&&v.Span==sp&&op.Span==sp&&
            len(op.Results)==1&&op.Results[0]==id&&types.Identical(p.Types[v.Type].Go,typ)
    }
    decl:=func(op IRInstr,sp IRSpan)bool{return op.Op==IRDeclare&&op.Symbol==slot&&op.Type==row.Type&&op.Span==sp&&
        len(op.Inputs)==0&&len(op.Results)==0&&len(op.Places)==0}
    load:=func(op IRInstr,sp,pl IRSpan)bool{return op.Op==IRLoad&&op.Symbol==0&&len(op.Inputs)==0&&len(op.Results)==1&&
        len(op.Places)==1&&whole(op.Places[0],pl)&&value(op.Results[0],op,sp,s.index.Type())}
    store:=func(op IRInstr,sp,pl IRSpan,id IRValueID)bool{return op.Op==IRStore&&op.Symbol==0&&op.Type==0&&op.Span==sp&&len(op.Inputs)==1&&
        op.Inputs[0]==id&&len(op.Results)==0&&len(op.Places)==1&&whole(op.Places[0],pl)}
    constAt:=func(op IRInstr,sp IRSpan,want constant.Value,typ types.Type)bool{return op.Op==IRConst&&op.Symbol==0&&op.Constant!=nil&&want!=nil&&
        op.Constant.Kind()==want.Kind()&&constant.Compare(op.Constant,token.EQL,want)&&len(op.Inputs)==0&&len(op.Places)==0&&
        len(op.Results)==1&&value(op.Results[0],op,sp,typ)}
    mark:=func(block IRBlockID,at int){marks[typedIRFocusedScalarStockSite{block,at}]=true}
    entry:=f.Blocks[edge.entry].Instrs;n:=len(entry)
    if n<3{return fail()}
    initSpan,initPlace:=p.SpanNode(s.init),p.SpanNode(s.init.Lhs[0])
    if !constAt(entry[n-3],p.SpanNode(ast.Unparen(s.init.Rhs[0])),constant.MakeInt64(0),s.index.Type())||
        !decl(entry[n-2],initSpan)||!store(entry[n-1],initSpan,initPlace,entry[n-3].Results[0])||
        use[entry[n-3].Results[0]]!=1{return fail()}
    mark(edge.entry,n-2);mark(edge.entry,n-1)
    header:=f.Blocks[edge.header]
    if header.Term.Kind!=IRBranch||header.Term.Span!=span||len(header.Term.Inputs)!=1||len(header.Term.Targets)!=2||
        header.Term.Targets[0]!=edge.body||header.Term.Targets[1]!=edge.done||len(header.Instrs)!=3{return fail()}
    h:=header.Instrs
    if len(h[0].Results)!=1||len(h[1].Results)!=1||h[0].Symbol!=0||h[1].Symbol!=0||h[2].Op!=IRBinary||h[2].Token!=token.LSS||h[2].Symbol!=0||len(h[2].Places)!=0||
        len(h[2].Inputs)!=2||h[2].Inputs[0]!=h[0].Results[0]||h[2].Inputs[1]!=h[1].Results[0]||
        !value(header.Term.Inputs[0],h[2],p.SpanNode(s.cond),info.TypeOf(s.cond))||use[header.Term.Inputs[0]]!=1{return fail()}
    if at,e:=local.sample(s.cond.X,h[0].Results[0],edge.header,-1,2);e!=nil||at!=0||use[h[0].Results[0]]!=1{return fail()}
    if at,e:=local.sample(s.cond.Y,h[1].Results[0],edge.header,0,2);e!=nil||at!=1||use[h[1].Results[0]]!=1{return fail()}
    mark(edge.header,0)
    fresh,e:=typedIRLoopFresh(p.SourcePackage(f.Package),s.node);if e!=nil{return fail()};out.Fresh=fresh
    post:=f.Blocks[edge.post].Instrs;k:=0
    if fresh{
        if len(post)!=7||!load(post[0],span,span)||!decl(post[1],span)||!store(post[2],span,span,post[0].Results[0])||use[post[0].Results[0]]!=1{return fail()}
        mark(edge.post,0);mark(edge.post,1);mark(edge.post,2);k=3
    }else if len(post)!=4{return fail()}
    postSpan,postPlace:=p.SpanNode(s.post),p.SpanNode(ast.Unparen(s.post.X))
    if !load(post[k],postSpan,postPlace)||!constAt(post[k+1],postSpan,constant.MakeInt64(1),s.index.Type())||
        post[k+2].Op!=IRBinary||post[k+2].Token!=token.ADD||post[k+2].Symbol!=0||len(post[k+2].Places)!=0||len(post[k+2].Inputs)!=2||
        post[k+2].Inputs[0]!=post[k].Results[0]||post[k+2].Inputs[1]!=post[k+1].Results[0]||
        len(post[k+2].Results)!=1||!value(post[k+2].Results[0],post[k+2],postSpan,s.index.Type())||
        !store(post[k+3],postSpan,postPlace,post[k+2].Results[0])||
        use[post[k].Results[0]]!=1||use[post[k+1].Results[0]]!=1||use[post[k+2].Results[0]]!=1{return fail()}
    mark(edge.post,k);mark(edge.post,k+3)
    // Every body condition has exactly two ordered original index
    // samples and its sole comparison. The true arm must perform the
    // original returning statements; false takes the empty direct arm
    // to the unique join. No other body effect or transfer is admitted.
    members:=map[IRBlockID]bool{}
    own:=func(id IRBlockID)bool{
        if !a.valid(id)||members[id]||id==edge.entry||id==edge.header||id==edge.post||id==edge.done||
            !a.dominatesEdge(edge.header,0,id){return false}
        members[id]=true;return true
    }
    read:=func(x *ast.IndexExpr,block IRBlockID,at int,id,consumer IRValueID)bool{
        if x==nil||reads[x]||s.reads[x]==nil||id==0||int(id)>=len(f.Values){return false}
        point:=a.points[id];op:=point.op
        if point.block!=block||point.index!=at+2||op.Op!=IRLoad||op.Symbol!=0||len(op.Inputs)!=0||len(op.Places)!=1||
            !value(id,op,p.SpanNode(x),types.Typ[types.Uint8])||use[id]!=1{return false}
        placeID:=op.Places[0];if placeID==0||int(placeID)>=len(f.Places)||placeUses[placeID]!=1{return false}
        pl:=f.Places[placeID]
        if pl.ID!=placeID||pl.Kind!=IRPlaceIndex||pl.Type!=op.Type||pl.Span!=p.SpanNode(x)||pl.Symbol!=0||pl.Parent!=0||
            pl.Base==0||pl.Index==0||len(pl.Field)!=0||use[pl.Base]!=1||use[pl.Index]!=1{return false}
        if a.points[pl.Base].op.Symbol!=0||a.points[pl.Index].op.Symbol!=0{return false}
        if i,e:=local.sample(x.X,pl.Base,block,at-1,at+2);e!=nil||i!=at{return false}
        if i,e:=local.sample(x.Index,pl.Index,block,at,at+2);e!=nil||i!=at+1{return false}
        mark(block,at+1);reads[x]=true
        sp:=pl.Span
        indexes[typedIRFocusedScalarStockSite{block,point.index}]=typedIRScalarStockCopyOpExact(op)
        out.Reads=append(out.Reads,typedIRArchiveScalarStockCountedRead{Source:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},
            Block:block,Instruction:point.index,Place:placeID,Base:pl.Base,Index:pl.Index,Result:id,Consumer:consumer})
        return true
    }
    var walk func([]ast.Stmt,IRBlockID,bool)(IRBlockID,bool)
    walk=func(list []ast.Stmt,blockID IRBlockID,returning bool)(IRBlockID,bool){
        for _,stmt:=range list{
            if !own(blockID){return 0,false}
            block:=f.Blocks[blockID]
            switch x:=stmt.(type){
            case *ast.IfStmt:
                cond:=ast.Unparen(x.Cond).(*ast.BinaryExpr);t:=block.Term
                if len(block.Instrs)!=7||t.Kind!=IRBranch||t.Span!=p.SpanNode(x)||len(t.Inputs)!=1||len(t.Targets)!=2||
                    t.Targets[0]==t.Targets[1]||!onlyPred(t.Targets[0],blockID)||!onlyPred(t.Targets[1],blockID){return 0,false}
                c:=block.Instrs[6]
                if c.Op!=IRBinary||c.Token!=cond.Op||c.Symbol!=0||len(c.Places)!=0||len(c.Inputs)!=2||!value(t.Inputs[0],c,p.SpanNode(cond),info.TypeOf(cond))||
                    use[t.Inputs[0]]!=1||!read(ast.Unparen(cond.X).(*ast.IndexExpr),blockID,0,c.Inputs[0],t.Inputs[0])||
                    !read(ast.Unparen(cond.Y).(*ast.IndexExpr),blockID,3,c.Inputs[1],t.Inputs[0]){return 0,false}
                if next,ok:=walk(x.Body.List,t.Targets[0],true);!ok||next!=0{return 0,false}
                no:=t.Targets[1]
                if !own(no)||len(f.Blocks[no].Instrs)!=0||len(f.Blocks[no].Term.Targets)!=1{return 0,false}
                join:=f.Blocks[no].Term.Targets[0]
                if !jump(no,join,p.SpanNode(x))||!onlyPred(join,no){return 0,false}
                blockID=join
            case *ast.ReturnStmt:
                expr:=ast.Unparen(x.Results[0]);t:=block.Term
                if !returning||len(block.Instrs)!=1||t.Kind!=IRReturn||t.Span!=p.SpanNode(x)||t.UseResultSlots||
                    len(t.Inputs)!=1||!constAt(block.Instrs[0],p.SpanNode(expr),info.Types[expr].Value,types.Typ[types.Int])||
                    t.Inputs[0]!=block.Instrs[0].Results[0]||use[t.Inputs[0]]!=1{return 0,false}
                blockID=0
            default:return 0,false
            }
        }
        return blockID,true
    }
    end,ok:=walk(s.node.Body.List,edge.body,false)
    if !ok||!own(end)||len(f.Blocks[end].Instrs)!=0||!jump(end,edge.post,span)||!onlyPred(edge.post,end)||len(reads)!=len(s.reads){return fail()}
    // The exact induction storage operations and indexed places form
    // complete physical censuses over the entire private frame.
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        touched:=op.Symbol==slot
        for _,id:=range op.Places{
            if id==0||int(id)>=len(f.Places){return fail()}
            pl:=f.Places[id]
            if pl.Symbol==slot{touched=true}
            if pl.Kind==IRPlaceIndex{
                saved,ok:=indexes[typedIRFocusedScalarStockSite{block.ID,j}]
                if !ok||saved.Op!=IRLoad||len(saved.Places)!=1||saved.Places[0]!=id{return fail()}
            }
        }
        if touched!=marks[typedIRFocusedScalarStockSite{block.ID,j}]{return fail()}
    }}
    for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceIndex&&placeUses[pl.ID]!=1{return fail()}}
    return out,indexes,nil
}
