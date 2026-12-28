package compiler

// Bounded condition-only loop observation for the private root-cut
// source profile. This is source/CFG custody, not execution or an
// iteration, termination, error, or provider guarantee.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)
type typedIRArchiveRootCutLoopWrite struct{
    stmt *ast.AssignStmt
    lhs *ast.Ident
    rhs ast.Expr
    object *types.Var
    initialize bool
}
type typedIRArchiveRootCutLoopSource struct{
    loop *ast.ForStmt
    compare *ast.BinaryExpr
    variables map[*types.Var]bool
    continues map[*ast.BranchStmt]bool
    writes map[*ast.AssignStmt]typedIRArchiveRootCutLoopWrite
}
type typedIRArchiveRootCutLoopStoreRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Place IRPlaceID `json:"place"`
    Value IRValueID `json:"value"`
    Symbol IRSymbolID `json:"symbol"`
    Initial bool `json:"initial"`
}
type typedIRArchiveRootCutLoopContinueRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Block IRBlockID `json:"block"`
    Target IRBlockID `json:"target"`
}
type typedIRArchiveRootCutLoopReceipt struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Entry IRBlockID `json:"entry"`
    Header IRBlockID `json:"header"`
    Body IRBlockID `json:"body"`
    Post IRBlockID `json:"post"`
    Done IRBlockID `json:"done"`
    NormalExit IRBlockID `json:"normal_body_exit"`
    Predicate IRValueID `json:"predicate"`
    Operands []IRValueID `json:"operands"`
    Comparison string `json:"comparison"`
    ContinueRows []typedIRArchiveRootCutLoopContinueRow `json:"continues"`
    Stores []typedIRArchiveRootCutLoopStoreRow `json:"stores"`
}
func typedIRArchiveRootCutLoopSourceFor(root *ast.BlockStmt,info *types.Info,locals map[*types.Var]bool)(*typedIRArchiveRootCutLoopSource,error){
    fail:=func()(*typedIRArchiveRootCutLoopSource,error){return nil,fmt.Errorf("unproved bounded condition-only root loop source")}
    if root==nil||info==nil{return fail()}
    var loop *ast.ForStmt
    bad:=false
    ast.Inspect(root,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.ForStmt:if loop!=nil||x.Init!=nil||x.Post!=nil||x.Cond==nil||x.Body==nil{bad=true;return false};loop=x
        case *ast.LabeledStmt:bad=true;return false
        }
        return !bad
    })
    if bad{return fail()}
    if loop==nil{
        ast.Inspect(root,func(n ast.Node)bool{if _,ok:=n.(*ast.BranchStmt);ok{bad=true;return false};return !bad})
        if bad{return fail()};return nil,nil
    }
    compare,ok:=ast.Unparen(loop.Cond).(*ast.BinaryExpr);if !ok{return fail()}
    switch compare.Op{case token.LSS,token.LEQ,token.GTR,token.GEQ,token.EQL,token.NEQ:default:return fail()}
    variables:=map[*types.Var]bool{}
    for _,expr:=range []ast.Expr{compare.X,compare.Y}{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return fail()}
        obj,ok:=info.Uses[id].(*types.Var)
        if !ok||!locals[obj]||variables[obj]||!typedIRArchiveRootCutInteger(obj.Type())||!types.Identical(info.TypeOf(id),obj.Type()){return fail()}
        variables[obj]=true
    }
    if !types.Identical(info.TypeOf(compare.X),info.TypeOf(compare.Y))||len(variables)!=2{return fail()}
    result:=&typedIRArchiveRootCutLoopSource{loop:loop,compare:compare,variables:variables,
        continues:map[*ast.BranchStmt]bool{},writes:map[*ast.AssignStmt]typedIRArchiveRootCutLoopWrite{}}
    parents:=typedIRArchiveRootCutParents(root)
    initial:=map[*types.Var]bool{}
    updates:=0
    ast.Inspect(root,func(n ast.Node)bool{
        if bad{return false}
        switch x:=n.(type){
        case *ast.BranchStmt:
            var enclosing *ast.ForStmt
            for node:=ast.Node(x);node!=nil;node=parents[node]{if f,ok:=node.(*ast.ForStmt);ok{enclosing=f;break}}
            if enclosing!=loop||x.Label!=nil||x.Tok!=token.CONTINUE{bad=true;return false}
            result.continues[x]=true
        case *ast.IncDecStmt:
            if id,ok:=ast.Unparen(x.X).(*ast.Ident);ok{if v,ok:=info.Uses[id].(*types.Var);ok&&variables[v]{bad=true;return false}}
        case *ast.AssignStmt:
            for _,expr:=range x.Lhs{
                id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{continue}
                v,_:=info.Uses[id].(*types.Var);if v==nil{v,_=info.Defs[id].(*types.Var)}
                if !variables[v]{continue}
                if len(x.Lhs)!=1||len(x.Rhs)!=1||x.Tok!=token.ASSIGN&&x.Tok!=token.DEFINE{bad=true;return false}
                first:=x.End()<loop.Pos()
                if first{
                    if initial[v]||x.Tok!=token.DEFINE||info.Defs[id]!=v{bad=true;return false}
                    initial[v]=true
                }else{
                    if x.Pos()<=loop.Body.Pos()||x.End()>=loop.Body.End()||x.Tok!=token.ASSIGN||info.Uses[id]!=v{bad=true;return false}
                    updates++
                }
                result.writes[x]=typedIRArchiveRootCutLoopWrite{x,id,x.Rhs[0],v,first}
            }
        }
        return !bad
    })
    if bad||len(initial)!=len(variables)||updates==0||len(result.continues)==0||len(result.continues)>16||len(result.writes)>32{return fail()}
    return result,nil
}
func(s *typedIRArchiveRootCutLoopSource)physical(p *IRProgram,f *IRFunction,info *types.Info,
    points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootCutLoopReceipt,error){
    fail:=func()(*typedIRArchiveRootCutLoopReceipt,error){return nil,fmt.Errorf("different actual checked root loop CFG or sampled storage")}
    if s==nil||p==nil||f==nil||info==nil||budget==nil||f.Entry==0||len(f.Blocks)>4096{return fail()}
    span:=p.SpanNode(s.loop)
    sourceSpan:=func(x IRSpan)typedIRArchiveLocalIRSpan{return typedIRArchiveLocalIRSpan{Known:true,Start:x.Start,End:x.End}}
    valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    out:=&typedIRArchiveRootCutLoopReceipt{Span:sourceSpan(span),Comparison:s.compare.Op.String()}
    for _,b:=range f.Blocks[1:]{
        if b.Term.Kind==IRBranch&&b.Term.Span==span{
            if out.Header!=0||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2{return fail()}
            out.Header,out.Body,out.Done=b.ID,b.Term.Targets[0],b.Term.Targets[1];out.Predicate=b.Term.Inputs[0]
        }
    }
    if !valid(out.Header)||!valid(out.Body)||!valid(out.Done)||out.Header==out.Body||out.Header==out.Done||out.Body==out.Done{return fail()}
    header:=f.Blocks[out.Header];predicate,ok:=points[out.Predicate]
    if !ok||predicate.block!=out.Header||predicate.op.Op!=IRBinary||predicate.op.Token!=s.compare.Op||
        predicate.op.Span!=p.SpanNode(s.compare)||len(predicate.op.Inputs)!=2||len(predicate.op.Results)!=1||
        len(predicate.op.Places)!=0||predicate.op.Results[0]!=out.Predicate||predicate.index>=len(header.Instrs){return fail()}
    after,e:=typedIRArchiveRootCutArgument(p,f,info,s.compare.X,predicate.op.Inputs[0],points,fields,out.Header,-1,predicate.index)
    if e!=nil{return fail()}
    if _,e=typedIRArchiveRootCutArgument(p,f,info,s.compare.Y,predicate.op.Inputs[1],points,fields,out.Header,after,predicate.index);e!=nil{return fail()}
    out.Operands=append([]IRValueID(nil),predicate.op.Inputs...)
    // Both source-span jumps to the condition header must be exact:
    // the entry block carries initial source stores; the empty post
    // block is the only actual condition backedge.
    targets:=map[IRBlockID][]IRBlockID{}
    for _,b:=range f.Blocks[1:]{
        for _,to:=range b.Term.Targets{if !valid(to){return fail()};targets[to]=append(targets[to],b.ID)}
        if b.Term.Kind==IRJump&&b.Term.Span==span&&len(b.Term.Targets)==1&&b.Term.Targets[0]==out.Header{
            if len(b.Instrs)==0{if out.Post!=0{return fail()};out.Post=b.ID}else{if out.Entry!=0{return fail()};out.Entry=b.ID}
        }
    }
    if !valid(out.Entry)||!valid(out.Post)||out.Entry==out.Post||out.Entry==out.Header||out.Entry==out.Body||out.Entry==out.Done||
        out.Post==out.Header||out.Post==out.Body||out.Post==out.Done||len(targets[out.Header])!=2||
        len(targets[out.Done])!=1||targets[out.Done][0]!=out.Header{return fail()}
    for _,id:=range targets[out.Header]{if id!=out.Entry&&id!=out.Post{return fail()}}
    // Verify branch orientation via actual source roles, not numeric
    // block order. The body entry has an instruction or terminator
    // from within the original checked body; done has a later role.
    bodySpan:=p.SpanNode(s.loop.Body)
    role:=func(block IRBlockID,inside bool)bool{
        b:=f.Blocks[block]
        rows:=[]IRSpan{b.Term.Span};for _,op:=range b.Instrs{rows=append(rows,op.Span)}
        for _,x:=range rows{
            if x.File!=span.File||x.End<=x.Start{continue}
            if inside&&x.Start>=bodySpan.Start&&x.End<=bodySpan.End{return true}
            if !inside&&x.Start>=span.End{return true}
        }
        return false
    }
    if !role(out.Body,true)||!role(out.Done,false){return fail()}
    bodyRegion:=map[IRBlockID]bool{}
    queue:=[]IRBlockID{out.Body}
    for len(queue)>0{
        id:=queue[0];queue=queue[1:]
        if id==out.Post{continue}
        if !valid(id)||id==out.Header||id==out.Entry||id==out.Done{return fail()}
        if bodyRegion[id]{continue};bodyRegion[id]=true
        queue=append(queue,f.Blocks[id].Term.Targets...)
    }
    continues:=map[IRSpan]*ast.BranchStmt{}
    for node:=range s.continues{sp:=p.SpanNode(node);if continues[sp]!=nil{return fail()};continues[sp]=node}
    seenContinue:=map[IRSpan]bool{}
    for _,b:=range f.Blocks[1:]{
        if b.Term.Kind!=IRJump||len(b.Term.Targets)!=1{continue}
        if continues[b.Term.Span]!=nil{
            if seenContinue[b.Term.Span]||!bodyRegion[b.ID]||b.Term.Targets[0]!=out.Post{return fail()}
            seenContinue[b.Term.Span]=true
            out.ContinueRows=append(out.ContinueRows,typedIRArchiveRootCutLoopContinueRow{sourceSpan(b.Term.Span),b.ID,out.Post})
        }else if b.Term.Span==span&&b.Term.Targets[0]==out.Post{
            if out.NormalExit!=0||!bodyRegion[b.ID]{return fail()};out.NormalExit=b.ID
        }
    }
    if !valid(out.NormalExit)||len(seenContinue)!=len(continues)||len(targets[out.Post])!=len(continues)+1{return fail()}
    for _,id:=range targets[out.Post]{if !bodyRegion[id]{return fail()}}
    writes:=map[IRSpan]typedIRArchiveRootCutLoopWrite{}
    for node,row:=range s.writes{sp:=p.SpanNode(node);if writes[sp].object!=nil{return fail()};writes[sp]=row}
    seenWrites,seenDeclare:=map[IRSpan]bool{},map[IRSpan]bool{}
    symbols:=map[IRSymbolID]*types.Var{}
    owned:=map[IRSymbolID]bool{}
    for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols)||owned[id]{return fail()};owned[id]=true}
    sourceObjects:=map[*types.Var]bool{}
    for _,symbol:=range p.Symbols[1:]{if v,ok:=symbol.Object.(*types.Var);ok&&s.variables[v]{
        if symbol.Global||symbol.External||symbol.Package!=f.Package||!owned[symbol.ID]||symbols[symbol.ID]!=nil||sourceObjects[v]{return fail()}
        symbols[symbol.ID]=v;sourceObjects[v]=true
    }}
    if len(symbols)!=2||len(sourceObjects)!=len(s.variables){return fail()}
    for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
        // Control locals are scalar checked storage. Their address may
        // not escape into another place or cut; source closures and
        // callbacks are already excluded by the surrounding root proof.
        if op.Op==IRAddress{for _,id:=range op.Places{
            if id==0||int(id)>=len(f.Places)||symbols[f.Places[id].Symbol]!=nil{return fail()}
        }}
        storage,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail()}
        for _,target:=range storage{
            object:=symbols[target.Symbol];if object==nil{continue}
            row,ok:=writes[op.Span]
            if !ok||row.object!=object{return fail()}
            if op.Op==IRDeclare{
                if !row.initialize||seenDeclare[op.Span]||b.ID!=out.Entry||target.Place!=0||len(storage)!=1{return fail()}
                seenDeclare[op.Span]=true;continue
            }
            if op.Op!=IRStore||target.Place==0||seenWrites[op.Span]||len(storage)!=1||len(op.Places)!=1||len(op.Inputs)!=1||
                (row.initialize&&(!seenDeclare[op.Span]||b.ID!=out.Entry))||(!row.initialize&&!bodyRegion[b.ID]){return fail()}
            pl:=f.Places[target.Place]
            if pl.Kind!=IRPlaceSymbol||pl.Span!=p.SpanNode(row.lhs)||pl.Symbol!=target.Symbol{return fail()}
            if _,e=typedIRArchiveRootCutArgument(p,f,info,row.rhs,op.Inputs[0],points,fields,b.ID,-1,at);e!=nil{return fail()}
            seenWrites[op.Span]=true
            out.Stores=append(out.Stores,typedIRArchiveRootCutLoopStoreRow{sourceSpan(op.Span),b.ID,at,pl.ID,op.Inputs[0],pl.Symbol,row.initialize})
        }
    }}
    if len(seenWrites)!=len(writes)||len(seenDeclare)!=2{return fail()}
    if e=budget.spendReceipt(len(out.Stores)*5+len(out.ContinueRows)*2+len(out.Operands));e!=nil{return nil,e}
    return out,nil
}

type typedIRArchiveRootCutTupleReturnReceipt struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    CallSpan typedIRArchiveLocalIRSpan `json:"call_span"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Results []IRValueID `json:"results"`
}
// A direct tuple-expanded source return retains exactly the sampled
// cut results. This belongs only to the new structural loop route;
// no result adapter or provider implementation is granted.
func typedIRArchiveRootCutTupleReturns(p *IRProgram,f *IRFunction,s *typedIRArchiveFocusRootCutPlan,
    calls []typedIRArchiveRootCutIRCallRow,budget *typedIRArchiveFocusBudget)([]typedIRArchiveRootCutTupleReturnReceipt,error){
    fail:=func()([]typedIRArchiveRootCutTupleReturnReceipt,error){return nil,fmt.Errorf("different actual direct root-cut tuple return")}
    if p==nil||f==nil||s==nil||s.root==nil||budget==nil{return fail()}
    sig,ok:=s.root.origin.Type().(*types.Signature);if !ok||sig.Results().Len()!=len(f.Results){return fail()}
    parents:=typedIRArchiveRootCutParents(s.root.decl.Body)
    bySpan:=map[IRSpan]typedIRArchiveRootCutIRCallRow{}
    for _,row:=range calls{sp:=IRSpan{File:f.File,Start:row.Site.Start,End:row.Site.End};if bySpan[sp].Symbol!=0{return fail()};bySpan[sp]=row}
    uses:=typedIRArchiveRootCutValueUses(f)
    out:=[]typedIRArchiveRootCutTupleReturnReceipt{}
    seen:=map[IRBlockID]bool{}
    for node,source:=range s.calls{
        if source.target==nil{continue}
        target,ok:=source.target.origin.Type().(*types.Signature);if !ok{return fail()}
        if target.Results().Len()<2{continue}
        var expr ast.Node=node
        for {paren,ok:=parents[expr].(*ast.ParenExpr);if !ok{break};if paren.X!=expr{return fail()};expr=paren}
        stmt,ok:=parents[expr].(*ast.ReturnStmt);if !ok{continue}
        if len(stmt.Results)!=1||stmt.Results[0]!=expr||target.Results().Len()!=sig.Results().Len(){return fail()}
        for i:=0;i<sig.Results().Len();i++{if sig.Results().At(i).Name()!=""||!types.Identical(sig.Results().At(i).Type(),target.Results().At(i).Type()){return fail()}}
        sp,retSpan:=p.SpanNode(node),p.SpanNode(stmt)
        row,ok:=bySpan[sp]
        if !ok||row.Symbol==0||row.Block==0||int(row.Block)>=len(f.Blocks)||seen[row.Block]||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs)||
            len(row.Results)!=target.Results().Len(){return fail()}
        block:=f.Blocks[row.Block];op:=block.Instrs[row.Instruction]
        if op.Op!=IRCall||op.Span!=sp||len(op.Results)!=len(row.Results)||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
            block.Term.Span!=retSpan||len(block.Term.Inputs)!=len(row.Results){return fail()}
        for j,id:=range row.Results{if id==0||op.Results[j]!=id||block.Term.Inputs[j]!=id||uses[id]!=1{return fail()}}
        if e:=budget.spendReceipt(len(row.Results)+2);e!=nil{return nil,e}
        seen[row.Block]=true
        out=append(out,typedIRArchiveRootCutTupleReturnReceipt{typedIRArchiveLocalIRSpan{Known:true,Start:retSpan.Start,End:retSpan.End},
            typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},row.Block,row.Instruction,append([]IRValueID(nil),row.Results...)})
    }
    // The source map order is not serialized; return lexical source
    // order and stable original physical coordinates.
    for i:=1;i<len(out);i++{for j:=i;j>0&&out[j].Span.Start<out[j-1].Span.Start;j--{out[j],out[j-1]=out[j-1],out[j]}}
    return out,nil
}
