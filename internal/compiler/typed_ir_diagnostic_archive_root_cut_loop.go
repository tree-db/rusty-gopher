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
    branches []*ast.IfStmt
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
type typedIRArchiveRootCutLoopBranchRow struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Condition typedIRArchiveLocalIRSpan `json:"condition"`
    Block IRBlockID `json:"block"`
    Predicate IRValueID `json:"predicate"`
    True IRBlockID `json:"true_target"`
    False IRBlockID `json:"false_target"`
    Join IRBlockID `json:"join"`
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
    InnerBranches []typedIRArchiveRootCutLoopBranchRow `json:"inner_branches,omitempty"`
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
    ast.Inspect(loop.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.IfStmt);ok{if x.Init!=nil||x.Cond==nil||x.Body==nil{bad=true;return false};result.branches=append(result.branches,x)};return !bad})
    if len(result.branches)>32{bad=true}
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
    // Every later verified control write supplies a physical floor to
    // source-ordered condition sampling in that same block. A copied
    // store may remain verifier-valid but may not move past a checked
    // condition whose source follows that store.
    writes:=map[IRSpan]typedIRArchiveRootCutLoopWrite{}
    for node,row:=range s.writes{sp:=p.SpanNode(node);if writes[sp].object!=nil{return fail()};writes[sp]=row}
    conditionFloor:=func(sp IRSpan,block IRBlockID)int{
        floor:=-1
        for at,op:=range f.Blocks[block].Instrs{
            if op.Op==IRStore&&writes[op.Span].object!=nil&&op.Span.File==sp.File&&op.Span.End<=sp.Start{floor=at}
        }
        return floor
    }
    type branchPath struct{row typedIRArchiveRootCutLoopBranchRow;yes,no map[IRBlockID]bool}
    sourcePaths:=map[*ast.IfStmt]branchPath{}
    checkedBranches:=map[IRSpan]bool{}
    for _,source:=range s.branches{
        if source==nil||source.Body==nil||source.Cond==nil{return fail()}
        ifSpan,condSpan:=p.SpanNode(source),p.SpanNode(ast.Unparen(source.Cond))
        if checkedBranches[ifSpan]{return fail()};checkedBranches[ifSpan]=true
        row:=typedIRArchiveRootCutLoopBranchRow{Source:sourceSpan(ifSpan),Condition:sourceSpan(condSpan)}
        for _,b:=range f.Blocks[1:]{
            if b.Term.Kind==IRBranch&&b.Term.Span==ifSpan{
                if row.Block!=0||!bodyRegion[b.ID]||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]==b.Term.Targets[1]{return fail()}
                row.Block,row.Predicate,row.True,row.False=b.ID,b.Term.Inputs[0],b.Term.Targets[0],b.Term.Targets[1]
            }
            if b.Term.Kind==IRJump&&b.Term.Span==ifSpan{
                if len(b.Term.Targets)!=1||len(b.Term.Inputs)!=0||!bodyRegion[b.ID]||row.Join!=0&&row.Join!=b.Term.Targets[0]{return fail()}
                row.Join=b.Term.Targets[0]
            }
        }
        if !valid(row.Block)||!valid(row.True)||!valid(row.False)||!valid(row.Join)||!bodyRegion[row.Join]||
            row.Join==row.True||row.Join==row.False||row.Join==row.Block||!bodyRegion[row.True]||!bodyRegion[row.False]{
            return fail()
        }
        for _,arm:=range []IRBlockID{row.True,row.False}{if len(targets[arm])!=1||targets[arm][0]!=row.Block{return fail()}}
        if !typedIRArchiveRootCutLoopCondition(p,f,info,source.Cond,row.Predicate,row.Block,len(f.Blocks[row.Block].Instrs),0,points,fields,targets,conditionFloor){return fail()}
        // Independently read each ordered arm's actual physical source
        // region. Stop only at the exact same If join or loop post. Every
        // nonempty arm statement belongs to that arm's original extent.
        // The absent Else is the exact empty source jump. This prevents
        // a target swap, even when all global stores/continues survive.
        checkArm:=func(entry IRBlockID,arm ast.Stmt)(map[IRBlockID]bool,bool){
            seen:=map[IRBlockID]bool{}
            // The ordinary lowerer uses the same exact empty jump
            // for absent and explicitly empty source arms.
            empty:=arm==nil
            if x,ok:=arm.(*ast.BlockStmt);ok&&len(x.List)==0{empty=true}
            if empty{
                b:=f.Blocks[entry]
                if len(b.Instrs)!=0||b.Term.Kind!=IRJump||b.Term.Span!=ifSpan||len(b.Term.Inputs)!=0||
                    len(b.Term.Targets)!=1||b.Term.Targets[0]!=row.Join{return nil,false}
                return map[IRBlockID]bool{entry:true},true
            }
            armSpan:=p.SpanNode(arm)
            contained:=func(sp IRSpan)bool{return sp.File==armSpan.File&&sp.End>sp.Start&&sp.Start>=armSpan.Start&&sp.End<=armSpan.End}
            todo:=[]IRBlockID{entry};witness:=false
            for len(todo)>0{
                id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
                if id==row.Join||id==out.Post{continue}
                if !valid(id)||!bodyRegion[id]||id==row.Block{return nil,false};if seen[id]{continue};seen[id]=true
                b:=f.Blocks[id]
                for _,op:=range b.Instrs{if !contained(op.Span){return nil,false};witness=true}
                term:=b.Term
                if term.Span==ifSpan{
                    if term.Kind!=IRJump||len(term.Inputs)!=0||len(term.Targets)!=1||term.Targets[0]!=row.Join{return nil,false}
                }else if !contained(term.Span){return nil,false}else{witness=true}
                todo=append(todo,term.Targets...)
            }
            if !witness{return nil,false}
            // Each entered arm may have internal predecessors, but its
            // only incoming edge from outside is its own source branch.
            for id:=range seen{for _,from:=range targets[id]{if !seen[from]&&(id!=entry||from!=row.Block){return nil,false}}}
            return seen,true
        }
        yes,ok:=checkArm(row.True,source.Body);if !ok{return fail()}
        no,ok:=checkArm(row.False,source.Else);if !ok{return fail()}
        for id:=range yes{if no[id]{return fail()}}
        sourcePaths[source]=branchPath{row:row,yes:yes,no:no}
        out.InnerBranches=append(out.InnerBranches,row)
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
    // Bind each control update to its original lexical linear source
    // region: an arm entry or the exact most recent preceding If join.
    // The bounded profile admits ordinary straight-line statements
    // between these anchors, not an unproved extra CFG within them.
    // A post-join source write cannot execute in the predicate block
    // or on a continue path merely because it remains in bodyRegion.
    parents:=typedIRArchiveRootCutParents(s.loop.Body)
    updateBlock:=func(stmt *ast.AssignStmt)(IRBlockID,bool){
        body,ok:=parents[stmt].(*ast.BlockStmt);if !ok||body==nil{return 0,false}
        anchor:=out.Body
        var region map[IRBlockID]bool
        if body!=s.loop.Body{
            owner,ok:=parents[body].(*ast.IfStmt);if !ok||owner==nil{return 0,false}
            path,ok:=sourcePaths[owner];if !ok{return 0,false}
            switch{case owner.Body==body:anchor,region=path.row.True,path.yes
            case owner.Else==body:anchor,region=path.row.False,path.no
            default:return 0,false}
        }
        found:=0
        for _,sibling:=range body.List{
            if sibling==stmt{found++;break}
            if prior,ok:=sibling.(*ast.IfStmt);ok{
                path,ok:=sourcePaths[prior];if !ok{return 0,false};anchor=path.row.Join
            }
        }
        if found!=1||!valid(anchor)||!bodyRegion[anchor]||region!=nil&&!region[anchor]{return 0,false}
        return anchor,true
    }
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
    for _,b:=range f.Blocks[1:]{
        lastSourceEnd,lastStore:=-1,-1
        for at,op:=range b.Instrs{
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
            if !row.initialize{anchor,ok:=updateBlock(row.stmt);if !ok||b.ID!=anchor{return fail()}}
            pl:=f.Places[target.Place]
            if pl.Kind!=IRPlaceSymbol||pl.Span!=p.SpanNode(row.lhs)||pl.Symbol!=target.Symbol{return fail()}
            if op.Span.Start<lastSourceEnd{return fail()}
            if _,e=typedIRArchiveRootCutArgument(p,f,info,row.rhs,op.Inputs[0],points,fields,b.ID,lastStore,at);e!=nil{return fail()}
            lastSourceEnd,lastStore=op.Span.End,at
            seenWrites[op.Span]=true
            out.Stores=append(out.Stores,typedIRArchiveRootCutLoopStoreRow{sourceSpan(op.Span),b.ID,at,pl.ID,op.Inputs[0],pl.Symbol,row.initialize})
        }
    }}
    if len(seenWrites)!=len(writes)||len(seenDeclare)!=2{return fail()}
    if e=budget.spendReceipt(len(out.Stores)*5+len(out.ContinueRows)*2+len(out.Operands)+len(out.InnerBranches)*7);e!=nil{return nil,e}
    return out,nil
}


 // Rejoin the actual checked boolean producer for each source inner If.
 // Short-circuit conditions are bounded to the ordinary sampled
 // temporary, polarity, RHS region and exact merge-load geometry.
 func typedIRArchiveRootCutLoopCondition(p *IRProgram,f *IRFunction,info *types.Info,expr ast.Expr,id IRValueID,block IRBlockID,before,depth int,
    points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,preds map[IRBlockID][]IRBlockID,
    conditionFloor func(IRSpan,IRBlockID)int)bool{
    if p==nil||f==nil||info==nil||expr==nil||conditionFloor==nil||depth>16||id==0||int(id)>=len(f.Values){return false}
    valid:=func(b IRBlockID)bool{return b!=0&&int(b)<len(f.Blocks)&&f.Blocks[b].ID==b}
    if !valid(block){return false}
    expr=ast.Unparen(expr);span:=p.SpanNode(expr);pt,ok:=points[id];actual:=f.Values[id]
    checked:=info.TypeOf(expr);floor:=conditionFloor(span,block)
    if !ok||pt.block!=block||pt.index<=floor||pt.index>=before||pt.op.Span!=span||actual.Span!=span||len(pt.op.Results)!=1||pt.op.Results[0]!=id||
        actual.Type==0||int(actual.Type)>=len(p.Types)||pt.op.Type!=actual.Type||!types.Identical(p.Types[actual.Type].Go,checked)||
        !(types.Identical(checked,types.Typ[types.Bool])||types.Identical(checked,types.Typ[types.UntypedBool])){return false}
    prove:=func(x ast.Expr,v IRValueID,b IRBlockID,end int)bool{return typedIRArchiveRootCutLoopCondition(p,f,info,x,v,b,end,depth+1,points,fields,preds,conditionFloor)}
    // When there is a concrete preceding source write, every actual
    // same-block sampled SSA dependency must occur after that write.
    // The recursive source short-circuit proof supplies its own floor
    // for each actual predecessor and merge block independently.
    if floor>=0&&!typedIRArchiveRootCutLoopProducerFloor(f,points,id,block,floor,before){return false}
    x,binary:=expr.(*ast.BinaryExpr)
    if !binary{
        if _,ok:=expr.(*ast.Ident);!ok{return false}
        _,e:=typedIRArchiveRootCutArgument(p,f,info,expr,id,points,fields,block,floor,before)
        return e==nil
    }
    if x.Op!=token.LAND&&x.Op!=token.LOR{
        switch x.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
        if pt.op.Op!=IRBinary||pt.op.Token!=x.Op||len(pt.op.Inputs)!=2||len(pt.op.Places)!=0{return false}
        after:=floor
        for j,operand:=range []ast.Expr{x.X,x.Y}{
            operand=ast.Unparen(operand);v:=pt.op.Inputs[j];q,ok:=points[v]
            if !ok||q.block!=block||q.index<=after||q.index>=pt.index||q.op.Span!=p.SpanNode(operand)||len(q.op.Results)!=1||q.op.Results[0]!=v{return false}
            if call,ok:=operand.(*ast.CallExpr);ok{
                if info.Types[call.Fun].IsType(){
                    if _,e:=typedIRArchiveRootCutArgument(p,f,info,operand,v,points,fields,block,after,pt.index);e!=nil{return false}
                }else if name,ok:=ast.Unparen(call.Fun).(*ast.Ident);ok&&info.Uses[name]==types.Universe.Lookup("len"){
                    if q.op.Op!=IRLen||q.op.Symbol==0||int(q.op.Symbol)>=len(p.Symbols)||p.Symbols[q.op.Symbol].Object!=types.Universe.Lookup("len")||
                        len(call.Args)!=1||len(q.op.Inputs)!=1||len(q.op.Places)!=0{return false}
                    if _,e:=typedIRArchiveRootCutArgument(p,f,info,call.Args[0],q.op.Inputs[0],points,fields,block,after,q.index);e!=nil{return false}
                }else{
                    // Every ordinary actual root direct call/argument
                    // has already been independently source-rejoined by
                    // the enclosing root-cut verifier. Bind that unique
                    // sampled call result to this comparison.
                    if q.op.Op!=IRCall||len(q.op.Places)!=0{return false}
                }
            }else if _,e:=typedIRArchiveRootCutArgument(p,f,info,operand,v,points,fields,block,after,pt.index);e!=nil{return false}
            after=q.index
        }
        return true
    }
    if pt.op.Op!=IRLoad||len(pt.op.Places)!=1||len(pt.op.Inputs)!=0||pt.op.Places[0]==0||int(pt.op.Places[0])>=len(f.Places){return false}
    place:=f.Places[pt.op.Places[0]]
    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Base!=0||place.Index!=0||
        len(place.Field)!=0||place.Span!=span||place.Type!=actual.Type||p.Symbols[place.Symbol].Type!=place.Type||p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External||
        p.Symbols[place.Symbol].Object!=nil||p.Symbols[place.Symbol].Kind!=IRSymbolVar||p.Symbols[place.Symbol].Package!=f.Package||
        p.Symbols[place.Symbol].ID!=place.Symbol||p.Symbols[place.Symbol].Span!=span||pt.index!=0{return false}
    owned:=0;for _,symbol:=range f.Locals{if symbol==place.Symbol{owned++}};if owned!=1{return false}
    sourceBranch:=IRBlockID(0)
    for _,b:=range f.Blocks[1:]{if b.Term.Kind==IRBranch&&b.Term.Span==span{
        if sourceBranch!=0||b.ID==block||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]==b.Term.Targets[1]||
            !valid(b.Term.Targets[0])||!valid(b.Term.Targets[1]){return false};sourceBranch=b.ID
    }}
    if !valid(sourceBranch){return false}
    term:=f.Blocks[sourceBranch].Term
    left:=term.Inputs[0]
    if !prove(x.X,left,sourceBranch,len(f.Blocks[sourceBranch].Instrs)){return false}
    rhs,skip:=term.Targets[0],term.Targets[1]
    if x.Op==token.LOR{rhs,skip=skip,rhs}
    if len(preds[rhs])!=1||preds[rhs][0]!=sourceBranch||len(preds[skip])!=1||preds[skip][0]!=sourceBranch{return false}
    if len(f.Blocks[skip].Instrs)!=1{return false}
    for _,pl:=range f.Places[1:]{if pl.Parent!=0&&int(pl.Parent)<len(f.Places)&&f.Places[pl.Parent].Symbol==place.Symbol{return false}}
    var right IRValueID;var rightBlock IRBlockID;rightAt:=-1
    declares,stores,skips,inits,loads:=0,0,0,0,0;declareAt:=-1
    uses:=typedIRArchiveRootCutValueUses(f)
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
        direct:=op.Symbol==place.Symbol;via:=false
        for _,pid:=range op.Places{if pid!=0&&int(pid)<len(f.Places)&&f.Places[pid].Symbol==place.Symbol{via=true}}
        if !direct&&!via{continue}
        switch op.Op{
        case IRDeclare:
            if !direct||via||b.ID!=sourceBranch||op.Span!=span||op.Type!=place.Type||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0||declares!=0{return false}
            declares++;declareAt=j
        case IRStore:
            if direct||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=span{return false}
            if b.ID==sourceBranch{
                pid:=op.Places[0];if pid==0||int(pid)>=len(f.Places)||pid==place.ID||declares!=1||j!=declareAt+2||inits!=0{return false}
                initial:=f.Places[pid];z:=op.Inputs[0];zero,ok:=points[z]
                if initial.Kind!=IRPlaceSymbol||initial.Symbol!=place.Symbol||initial.Type!=place.Type||initial.Span!=span||
                    initial.Parent!=0||initial.Base!=0||initial.Index!=0||len(initial.Field)!=0||!ok||zero.block!=b.ID||zero.index!=declareAt+1||
                    zero.op.Op!=IRZero||zero.op.Span!=span||zero.op.Symbol!=0||zero.op.Callee!=0||len(zero.op.Places)!=0||len(zero.op.Inputs)!=0||
                    len(zero.op.Results)!=1||zero.op.Results[0]!=z||z==0||int(z)>=len(f.Values)||f.Values[z].Type!=place.Type||uses[z]!=1{return false}
                inits++;continue
            }
            if op.Places[0]!=place.ID{return false};stores++
            if b.ID==skip{if op.Inputs[0]!=left{return false};skips++}else{
                if right!=0{return false};right=op.Inputs[0];rightBlock=b.ID;rightAt=j
            }
        case IRLoad:
            if b.ID!=block||j!=pt.index||!via||direct||len(op.Places)!=1||op.Places[0]!=place.ID{return false};loads++
        default:return false
        }
    }}
    if declares!=1||declareAt<=points[left].index||inits!=1||stores!=2||skips!=1||loads!=1||right==0||rightBlock==skip||!valid(rightBlock)||rightAt<0||
        !prove(x.Y,right,rightBlock,rightAt){return false}
    jumpTo:=func(id IRBlockID)bool{t:=f.Blocks[id].Term;return t.Kind==IRJump&&t.Span==span&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==block}
    if !jumpTo(skip)||!jumpTo(rightBlock)||len(preds[block])!=2{return false}
    for _,from:=range preds[block]{if from!=skip&&from!=rightBlock{return false}}
    // Bounded RHS region, never across the merge or back through the
    // enclosing loop. Only the independently sampled right store exits
    // to the merge; no alternate incoming edge may bypass evaluation.
    rhsSpan:=p.SpanNode(ast.Unparen(x.Y))
    contained:=func(sp IRSpan)bool{return sp.File==rhsSpan.File&&sp.End>sp.Start&&sp.Start>=rhsSpan.Start&&sp.End<=rhsSpan.End}
    region:=map[IRBlockID]bool{};todo:=[]IRBlockID{rhs}
    for len(todo)>0{
        j:=todo[len(todo)-1];todo=todo[:len(todo)-1]
        if j==block{continue}
        if !valid(j)||j==skip||j==sourceBranch{return false};if region[j]{continue};region[j]=true
        body:=f.Blocks[j]
        for index,op:=range body.Instrs{if j==rightBlock&&index==rightAt{if op.Span!=span{return false}}else if !contained(op.Span){return false}}
        if j!=rightBlock&&!contained(body.Term.Span){return false}
        targets:=body.Term.Targets
        if len(targets)==0{return false}
        for _,to:=range targets{if to==block&&j!=rightBlock{return false};todo=append(todo,to)}
    }
    if !region[rightBlock]{return false}
    degree:=map[IRBlockID]int{};var ready []IRBlockID
    for j:=range region{for _,from:=range preds[j]{if region[from]{degree[j]++}else if j!=rhs||from!=sourceBranch{return false}};if degree[j]==0{ready=append(ready,j)}}
    visited:=0
    for len(ready)>0{j:=ready[len(ready)-1];ready=ready[:len(ready)-1];visited++;for _,to:=range f.Blocks[j].Term.Targets{if region[to]{degree[to]--;if degree[to]==0{ready=append(ready,to)}}}}
    return visited==len(region)
 }
// Closed same-block producer dependencies used by a sampled
// condition. Place base/index and indirect callable values are sampled
// too; the existing independent source argument checker still owns
// their exact identities. This helper adds only a chronological floor.
func typedIRArchiveRootCutLoopProducerFloor(f *IRFunction,points map[IRValueID]typedIRArchiveRootCutProducer,
    value IRValueID,block IRBlockID,floor,before int)bool{
    if f==nil||floor<0||before<=floor{return false}
    valueActive:=map[IRValueID]bool{}
    placeActive:=map[IRPlaceID]bool{}
    budget:=4096
    var visitValue func(IRValueID,int,int)bool
    var visitPlace func(IRPlaceID,int,int)bool
    visitPlace=func(id IRPlaceID,end,depth int)bool{
        budget--;if budget<0||depth>64||id==0||int(id)>=len(f.Places)||placeActive[id]{return false}
        placeActive[id]=true;defer delete(placeActive,id)
        q:=f.Places[id]
        if q.Parent!=0&&!visitPlace(q.Parent,end,depth+1){return false}
        if q.Base!=0&&!visitValue(q.Base,end,depth+1){return false}
        if q.Index!=0&&!visitValue(q.Index,end,depth+1){return false}
        return true
    }
    visitValue=func(id IRValueID,end,depth int)bool{
        budget--;if budget<0||depth>64||id==0||valueActive[id]{return false}
        pt,ok:=points[id]
        if !ok||pt.block!=block||pt.index<=floor||pt.index>=end{return false}
        valueActive[id]=true;defer delete(valueActive,id)
        for _,v:=range pt.op.Inputs{if !visitValue(v,pt.index,depth+1){return false}}
        if pt.op.Callee!=0&&!visitValue(pt.op.Callee,pt.index,depth+1){return false}
        for _,place:=range pt.op.Places{if !visitPlace(place,pt.index,depth+1){return false}}
        return true
    }
    return visitValue(value,before,0)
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
