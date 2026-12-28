package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// The ordinary formatter's same-block load proof remains the first route.
// This bounded fallback proves the actual private local pointer slot, each
// checked allocation store and definite assignment along every physical
// path to this one load. It gives no callback or other pointer authority.
func(d *typedIRFmtDomain) checkedPointerLocalAssignment(value IRValueID,slot IRSymbolID)bool{
    if d==nil||d.q==nil||d.q.program==nil||d.fn==nil||d.q.familyBindings==nil{return false}
    p,f,b:=d.q.program,d.fn,d.q.familyBindings
    if b.Program!=p||b.Graph==nil||f.Instance==0||b.functions[f.Instance]!=f.Symbol||
        p.Function(f.Symbol)!=f||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
        f.InitOwner||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(f.Blocks)==0||len(f.Blocks)>257||len(f.Places)>4097||len(f.Values)>4097||
        slot==0||int(slot)>=len(p.Symbols)||value==0||int(value)>=len(f.Values)||
        !d.locals[slot]||d.escaped[slot]{return false}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return false}
    info:=owner.Info
    sym:=p.Symbols[slot];obj,ok:=sym.Object.(*types.Var)
    if !ok||obj==nil||obj.Pkg()!=owner.Type||obj.Parent()==owner.Type.Scope()||
        sym.ID!=slot||sym.Package!=f.Package||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,obj.Type())||
        b.locals[f.Instance][obj]!=slot{return false}
    ptr,ok:=types.Unalias(obj.Type()).(*types.Pointer)
    if !ok{return false};if _,ok:=ptr.Elem().Underlying().(*types.Struct);!ok{return false}
    count:=0
    for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,id:=range ids{
            if id==0||int(id)>=len(p.Symbols){return false}
            if p.Symbols[id].Object!=obj{continue}
            if group!=0||id!=slot{return false};count++
        }
    }
    if count!=1||f.Receiver==slot{return false}
    // Exact source roles in the original checked lexical body. The
    // first scope is all plain single local declarations/assignments,
    // each with a directly checked empty struct-pointer literal or new(T).
    type sourceWrite struct{lhs *ast.Ident;rhs ast.Expr;define,composite bool}
    writes:=map[IRSpan]sourceWrite{}
    sourceIDs:=map[IRSpan]*ast.Ident{}
    writeIDs:=map[IRSpan]bool{}
    directMethods:=map[IRSpan]*ast.CallExpr{}
    bad:=false;nodes:=0;definitions:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil||bad{return false}
        nodes++;if nodes>4096{bad=true;return false}
        if _,nested:=n.(*ast.FuncLit);nested{bad=true;return false}
        if id,ok:=n.(*ast.Ident);ok&&info.ObjectOf(id)==obj{
            s:=p.SpanNode(id)
            if s.File!=f.File||s.End<=s.Start||sourceIDs[s]!=nil{bad=true;return false}
            sourceIDs[s]=id
        }
        // Only a directly invoked ordinary local pointer MethodVal
        // statement may use the lowerer's selector-wide receiver load.
        // Retained method values, defer/go and nested callback contexts
        // do not enter this source-role roster.
        if stmt,ok:=n.(*ast.ExprStmt);ok{
            if call,ok:=stmt.X.(*ast.CallExpr);ok&&!call.Ellipsis.IsValid(){
                if selector,ok:=call.Fun.(*ast.SelectorExpr);ok{
                    if id,ok:=selector.X.(*ast.Ident);ok&&info.Uses[id]==obj{
                        sel:=info.Selections[selector]
                        if sel==nil{bad=true;return false}
                        // A function-valued field call is an ordinary
                        // checked field selection; its receiver load
                        // retains the identifier span, not MethodVal
                        // formation authority.
                        if sel.Kind()==types.FieldVal{return true}
                        if sel.Kind()!=types.MethodVal||directMethods[p.SpanNode(id)]!=nil{
                            bad=true;return false
                        }
                        directMethods[p.SpanNode(id)]=call
                    }
                }
            }
        }
        a,ok:=n.(*ast.AssignStmt);if !ok{return true}
        for _,expr:=range a.Lhs{
            id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok||info.ObjectOf(id)!=obj{continue}
            if len(a.Lhs)!=1||len(a.Rhs)!=1||a.Tok!=token.DEFINE&&a.Tok!=token.ASSIGN{
                bad=true;return false
            }
            define:=a.Tok==token.DEFINE
            if define{
                if a.Lhs[0]!=id||info.Defs[id]!=obj{bad=true;return false};definitions++
            }else if info.Uses[id]!=obj{bad=true;return false}
            rhs:=ast.Unparen(a.Rhs[0])
            if !types.Identical(info.TypeOf(rhs),obj.Type()){bad=true;return false}
            composite:=false
            switch x:=rhs.(type){
            case *ast.UnaryExpr:
                literal,ok:=ast.Unparen(x.X).(*ast.CompositeLit)
                if x.Op!=token.AND||!ok||len(literal.Elts)!=0||
                    !types.Identical(info.TypeOf(literal),ptr.Elem()){bad=true;return false}
                composite=true
            case *ast.CallExpr:
                fun,ok:=ast.Unparen(x.Fun).(*ast.Ident)
                if !ok||info.Uses[fun]!=types.Universe.Lookup("new")||x.Ellipsis.IsValid()||len(x.Args)!=1||
                    !info.Types[x.Args[0]].IsType()||!types.Identical(info.TypeOf(x.Args[0]),ptr.Elem()){
                    bad=true;return false
                }
            default:bad=true;return false
            }
            span,lhsSpan:=p.SpanNode(a),p.SpanNode(id)
            if span.File!=f.File||span.End<=span.Start||writes[span].lhs!=nil||writeIDs[lhsSpan]{bad=true;return false}
            writes[span]=sourceWrite{id,rhs,define,composite};writeIDs[lhsSpan]=true
        }
        return true
    })
    if bad||definitions!=1||len(writes)==0||len(writes)>64{return false}
    // Every physical slot place is the canonical whole pointer local at
    // one exact checked identifier occurrence. No hidden alias or place
    // may substitute an alternate checked object or storage slot.
    places:=map[IRPlaceID]IRSpan{}
    bySpan:=map[IRSpan]IRPlaceID{}
    for index,pl:=range f.Places[1:]{
        if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==obj&&pl.Symbol!=slot{return false}
        if pl.Symbol!=slot{continue}
        if pl.ID!=IRPlaceID(index+1)||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||
            pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
            sourceIDs[pl.Span]==nil||bySpan[pl.Span]!=0{return false}
        places[pl.ID]=pl.Span;bySpan[pl.Span]=pl.ID
    }
    if len(places)==0{return false}
    for _,pl:=range f.Places[1:]{if _,ok:=places[pl.Parent];ok{return false}}
    type point struct{block IRBlockID;row int}
    actualDefs:=map[IRValueID]point{}
    total:=0
    valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    for _,block:=range f.Blocks[1:]{
        if !valid(block.ID){return false}
        for _,target:=range block.Term.Targets{if !valid(target){return false}}
        for j,op:=range block.Instrs{
            total++;if total>4096{return false}
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values)||actualDefs[id].block!=0{return false}
                actualDefs[id]=point{block.ID,j}
            }
        }
    }
    if !valid(f.Entry){return false}
    plain:=func(op IRInstr)bool{
        return op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
            len(op.FieldPath)==0&&op.Token==token.ILLEGAL&&op.Constant==nil&&op.Index==0&&op.BoundMask==0&&
            !op.Spread&&!op.Ellipsis&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    // The existing local-method source receipt is intentionally distinct
    // from external-native receipts. Reuse only its source/IR rejoin,
    // not worker or callback execution admission.
    checkedMethodLoad:=func(span IRSpan,op IRInstr,id IRValueID,at point)bool{
        call:=directMethods[span]
        if call==nil{return op.Span==span&&f.Values[id].Span==span}
        selector,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok||selector.X!=sourceIDs[span]||op.Span!=p.SpanNode(selector)||
            f.Values[id].Span!=op.Span||d.uses[id]!=1{return false}
        body:=f.Blocks[at.block].Instrs
        if at.row+1>=len(body){return false}
        method:=body[at.row+1]
        if !typedIRCheckedMethodInstructionShape(method)||method.Span!=op.Span||
            method.Receiver!=IRReceiverPointer||len(method.FieldPath)!=0||len(method.SelectCases)!=0||method.SelectDefault||
            method.Inputs[0]!=id||d.uses[method.Results[0]]!=1{return false}
        // The domain's normal SSA census includes direct inputs,
        // callees, places and terminators. Select descriptors have
        // separately serialized operand slots; none may borrow these
        // two private samples.
        for _,block:=range f.Blocks[1:]{for _,other:=range block.Instrs{for _,row:=range other.SelectCases{
            if row.Channel==id||row.Send==id||row.Channel==method.Results[0]||row.Send==method.Results[0]{return false}
        }}}
        receipt:=b.workerLocalMethodSites[f][method.Results[0]]
        if receipt==nil||receipt.selector!=selector||receipt.expression!=selector||
            receipt.block!=at.block||receipt.instructionIndex!=at.row+1{return false}
        target,sig,err:=typedIRWorkerLocalMethod(b,f,method)
        if err!=nil||target==nil||sig==nil||sig.Variadic()||sig.Results().Len()!=0||
            sig.Params().Len()!=len(call.Args)||len(target.Captures)!=0||len(target.CapturedCells)!=0||
            target.InitOwner||target.ManualAdapter!=0{return false}
        for j:=at.row+2;j<len(body);j++{
            invoke:=body[j]
            if invoke.Callee!=method.Results[0]{continue}
            if invoke.Span!=p.SpanNode(call)||invoke.Op!=IRCall||len(invoke.Results)!=0||len(invoke.SelectCases)!=0||invoke.SelectDefault{return false}
            actual,err:=typedIRWorkerLocalIndirect(b,f,invoke)
            return err==nil&&actual!=nil&&types.Identical(actual,sig)
        }
        return false
    }
    checkedProducer:=func(id IRValueID,w sourceWrite,at point)bool{
        pp:=actualDefs[id]
        if pp.block!=at.block||pp.row>=at.row||id==0||int(id)>=len(f.Values){return false}
        op:=f.Blocks[pp.block].Instrs[pp.row]
        span:=p.SpanNode(w.rhs)
        if !plain(op)||op.Type!=sym.Type||f.Values[id].Type!=sym.Type||f.Values[id].Span!=span||op.Span!=span||
            len(op.Results)!=1||op.Results[0]!=id||len(op.Inputs)!=0||len(op.Places)!=0{return false}
        if w.composite{
            // The ordinary composite lowerer gives an address-of
            // struct literal its checked pointer result. Empty only.
            return op.Op==IRComposite&&op.Symbol==0
        }
        return op.Op==IRNew&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("new")
    }
    usedPlaces:=map[IRPlaceID]bool{}
    storePoints:=map[point]bool{}
    seenWrites:=map[IRSpan]bool{}
    seenRead:=map[IRSpan]bool{}
    resets:=map[point]bool{}
    var declare point
    var target point
    storeCount:=0
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        at:=point{block.ID,j}
        if op.Symbol==slot{
            w:=writes[op.Span]
            if op.Op!=IRDeclare||w.lhs==nil||!w.define||declare.block!=0||!plain(op)||op.Type!=sym.Type||
                len(op.Results)!=0||len(op.Inputs)!=0||len(op.Places)!=0{return false}
            declare=at;resets[at]=true
        }
        for _,id:=range op.Places{
            span,owned:=places[id];if !owned{continue}
            if usedPlaces[id]||len(op.Places)!=1||!plain(op)||op.Symbol!=0{return false};usedPlaces[id]=true
            switch op.Op{
            case IRStore:
                w:=writes[op.Span]
                if w.lhs==nil||span!=p.SpanNode(w.lhs)||seenWrites[op.Span]||op.Type!=0||
                    len(op.Inputs)!=1||len(op.Results)!=0||!checkedProducer(op.Inputs[0],w,at){return false}
                if w.define&&(declare.block!=at.block||declare.row+1!=at.row){return false}
                seenWrites[op.Span]=true;storePoints[at]=true;storeCount++
            case IRLoad:
                if writeIDs[span]||seenRead[span]||info.Uses[sourceIDs[span]]!=obj||
                    op.Type!=sym.Type||len(op.Inputs)!=0||len(op.Results)!=1{return false}
                id:=op.Results[0]
                if id==0||int(id)>=len(f.Values)||f.Values[id].Type!=sym.Type||!checkedMethodLoad(span,op,id,at){return false}
                seenRead[span]=true
                if id==value{if target.block!=0{return false};target=at}
            default:return false
            }
        }
    }}
    if declare.block==0||target.block==0||len(usedPlaces)!=len(places)||len(seenWrites)!=len(writes)||
        storeCount!=len(d.writes[slot])||len(seenRead)+len(writeIDs)!=len(sourceIDs){return false}
    // Exact finite two-state reachability, not a may-assignment
    // approximation. A reset before initialization can flow across
    // arbitrary branches/loops; every reachable visit to this load must
    // have passed an authenticated allocation store since the last reset.
    type state struct{block IRBlockID;assigned bool}
    visited:=map[state]bool{}
    pending:=[]state{{f.Entry,false}}
    reached:=false
    for len(pending)>0{
        x:=pending[len(pending)-1];pending=pending[:len(pending)-1]
        if !valid(x.block){return false};if visited[x]{continue};visited[x]=true
        assigned:=x.assigned
        block:=f.Blocks[x.block]
        for j:=range block.Instrs{
            at:=point{x.block,j}
            if resets[at]{assigned=false}
            if storePoints[at]{assigned=true}
            if at==target{if !assigned{return false};reached=true}
        }
        for _,to:=range block.Term.Targets{pending=append(pending,state{to,assigned})}
    }
    return reached
}
