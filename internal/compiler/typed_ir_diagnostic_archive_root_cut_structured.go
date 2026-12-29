package compiler

// Bounded structured root-cut statements. Source eligibility and
// checked physical frame custody are independent of application names.
// The existing ordinary lowerer and renderer remain the executable
// owners; this proves only the exact local statement/CFG and explicit
// direct cut/stock/error boundaries they must preserve.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)
func typedIRRootStructuredScalar(t types.Type)bool{
    return typedIRRootBooleanScalar(t)&&t!=nil&&!irIsUntyped(t)
}
func typedIRRootStructuredLocalType(t types.Type)bool{
    return typedIRRootStructuredScalar(t)||t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
// Read-only direct byte comparison operands in the explicit
// structured continue-only root. This is a narrow source role, not
// permission to write elements, address them, or admit a new container.
func typedIRRootStructuredByteIndexSource(info *types.Info,expr *ast.IndexExpr,parents map[ast.Node]ast.Node)bool{
    if info==nil||expr==nil||!types.Identical(info.TypeOf(expr),types.Typ[types.Uint8])||!types.Identical(info.TypeOf(expr.X),types.NewSlice(types.Typ[types.Uint8]))||
        !typedIRArchiveRootCutInteger(info.TypeOf(expr.Index))||!typedIRRootStructuredScalar(info.TypeOf(expr.Index)){return false}
    lexical:=func(raw ast.Expr)bool{
        id,ok:=ast.Unparen(raw).(*ast.Ident);if !ok{return false}
        obj,ok:=info.Uses[id].(*types.Var)
        return ok&&obj!=nil&&obj.Pkg()!=nil&&!obj.IsField()&&obj.Parent()!=obj.Pkg().Scope()&&types.Identical(info.TypeOf(id),obj.Type())
    }
    if !lexical(expr.X)||!lexical(expr.Index){return false}
    var child ast.Node=expr
    unparenParent:=func(){
        for{p,ok:=parents[child].(*ast.ParenExpr);if !ok||p.X!=child{break};child=p}
    }
    unparenParent()
    cmp,ok:=parents[child].(*ast.BinaryExpr)
    if !ok||(cmp.X!=child&&cmp.Y!=child){return false}
    switch cmp.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return false}
    if !types.Identical(info.TypeOf(cmp.X),types.Typ[types.Uint8])||!types.Identical(info.TypeOf(cmp.Y),types.Typ[types.Uint8])||!typedIRRootBooleanBool(info.TypeOf(cmp)){return false}
    child=cmp;unparenParent()
    for{outer,ok:=parents[child].(*ast.BinaryExpr);if !ok{break}
        if outer.Op!=token.LAND&&outer.Op!=token.LOR||outer.X!=child&&outer.Y!=child||!typedIRRootBooleanBool(info.TypeOf(outer)){return false}
        child=outer;unparenParent()
    }
    guard,ok:=parents[child].(*ast.IfStmt)
    return ok&&guard.Cond==child&&guard.Init==nil&&guard.Else==nil
}
func typedIRRootStructuredContinueIntent(decl *ast.FuncDecl)bool{
    if decl==nil||decl.Body==nil{return false}
    continues,breaks:=0,0
    ast.Inspect(decl.Body,func(n ast.Node)bool{if br,ok:=n.(*ast.BranchStmt);ok{
        if br.Tok==token.CONTINUE&&br.Label==nil{continues++}else if br.Tok==token.BREAK{breaks++}
    };return true})
    return continues>0&&breaks==0
}
func typedIRRootStructuredSource(decl *ast.FuncDecl,info *types.Info,sig *types.Signature,continuationProfile ...bool)error{
    fail:=func(why string)error{return fmt.Errorf("unproved checked structured counted tuple source: %s",why)}
    if decl==nil||decl.Body==nil||info==nil||!typedIRFocusedRootCutCountedTupleSignature(sig){return fail("exact checked unnamed tuple method root")}
    continuation:=len(continuationProfile)==1&&continuationProfile[0]
    if len(continuationProfile)>1||continuation&&!typedIRRootStructuredContinueIntent(decl){return fail("exact separate structured continue-only source")}
    for j:=0;j<sig.Params().Len();j++{if !typedIRRootStructuredLocalType(sig.Params().At(j).Type()){return fail("only checked scalar and byte descriptor parameters")}}
    count,loops:=0,0
    var list func([]ast.Stmt,int,bool)error
    list=func(stmts []ast.Stmt,depth int,inLoop bool)error{
        if depth>16||len(stmts)==0{return fail("bounded nonempty lexical statements")}
        for _,stmt:=range stmts{
            count++;if count>128{return fail("bounded source statement count")}
            switch x:=stmt.(type){
            case *ast.AssignStmt:
                if len(x.Lhs)!=1||len(x.Rhs)!=1||(x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN&&x.Tok!=token.ADD_ASSIGN){return fail("exact checked single lexical assignment")}
                id,ok:=x.Lhs[0].(*ast.Ident)
                if !ok||id.Name=="_"{return fail("only lexical storage destinations")}
                obj,ok:=info.ObjectOf(id).(*types.Var)
                if !ok||obj==sig.Recv()||obj.IsField()||obj.Pkg()==nil||obj.Parent()==obj.Pkg().Scope()||!typedIRRootStructuredLocalType(obj.Type())||
                    x.Tok==token.ADD_ASSIGN&&(!typedIRRootStructuredScalar(obj.Type())||!typedIRArchiveRootCutInteger(obj.Type())){return fail("exact checked scalar/descriptor local storage")}
            case *ast.IfStmt:
                if x.Init!=nil||x.Else!=nil||x.Body==nil||!typedIRRootBooleanBool(info.TypeOf(x.Cond)){return fail("only exact no-init no-else checked scalar guard")}
                if e:=list(x.Body.List,depth+1,inLoop);e!=nil{return e}
            case *ast.ForStmt:
                loops++;if inLoop||loops!=1||x.Init==nil||x.Cond==nil||x.Post==nil||x.Body==nil{return fail("one independently checked counted loop")}
                if e:=list(x.Body.List,depth+1,true);e!=nil{return e}
            case *ast.BranchStmt:
                if !inLoop||x.Label!=nil||(!continuation&&x.Tok!=token.BREAK)||(continuation&&x.Tok!=token.CONTINUE){return fail("only exact checked unlabeled loop branch in declared profile")}
            case *ast.ReturnStmt:
                if len(x.Results)==1{if _,ok:=ast.Unparen(x.Results[0]).(*ast.CallExpr);!ok{return fail("one checked expanded direct tuple cut result")}}else if len(x.Results)!=3{return fail("exact checked explicit tuple result")}
            default:return fail("unproved checked structured statement")
            }
        }
        return nil
    }
    if e:=list(decl.Body.List,0,false);e!=nil{return e}
    if loops!=1{return fail("one exact checked counted loop")}
    return nil
}
type typedIRRootStructuredReceipt struct{
    Guards []typedIRRootBooleanGuardRow `json:"guards"`
    Statements int `json:"statements"`
    Instructions int `json:"instructions"`
    Terminators int `json:"terminators"`
    DirectCuts int `json:"direct_cuts"`
    StockCalls int `json:"stock_calls"`
    ByteIndexes int `json:"byte_indexes,omitempty"`
    LiveErrorReads int `json:"live_error_reads"`
    ReturnBlocks []IRBlockID `json:"return_blocks"`
    ExecutionAuthority bool `json:"execution_authority"`
    ProviderAuthority bool `json:"provider_authority"`
}
type typedIRRootStructuredProof struct{
    q *typedIRRootBooleanProof
    plan *typedIRArchiveFocusRootCutPlan
    local *typedIRArchiveRootCutIRReport
    sig *types.Signature
    calls map[IRSpan]typedIRArchiveRootCutIRCallRow
    sourceCalls map[IRSpan]*ast.CallExpr
    stock map[IRSpan]typedIRArchiveRootCutBytesEqualRow
    reads map[IRSpan]typedIRArchiveRootCutErrorReadRow
    consumedCalls map[IRSpan]bool
    consumedStock map[IRSpan]bool
    consumedReads map[IRSpan]bool
    terms map[IRBlockID]bool
    placeUses map[IRPlaceID]bool
    receipt typedIRRootStructuredReceipt
    loop *typedIRArchiveRootCutLoopRow
    loopSource *typedIRArchiveRootCutLoopSource
    loopActive bool
}
func typedIRRootStructuredPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,
    local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRRootStructuredReceipt,error){
    fail:=func(why string)(*typedIRRootStructuredReceipt,error){return nil,fmt.Errorf("unproved checked structured counted tuple frame: %s",why)}
    if p==nil||b==nil||b.Program!=p||f==nil||f.Decl==nil||f.Body==nil||plan==nil||!plan.structured||plan.root==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
        local==nil||len(local.Loops)!=1||len(plan.loops)!=1||budget==nil||len(f.Results)!=3{return fail("exact bounded checked root receipts")}
    wantStock:=1;if plan.structuredContinue{wantStock=0}
    if len(local.BytesEqualCalls)!=wantStock||len(plan.bytesEqual)!=wantStock{return fail("exact declared structured stock occurrence roster")}
    info:=plan.root.owner.Info;sig,ok:=plan.root.origin.Type().(*types.Signature);if !ok{return fail("checked actual root signature")}
    if e:=typedIRRootStructuredSource(f.Decl,info,sig,plan.structuredContinue);e!=nil{return nil,e}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{for _,id:=range op.Results{
        if id==0||int(id)>=len(f.Values)||points[id].block!=0{return fail("unique actual typed producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}
    }}}
    r:=&typedIRRootStructuredProof{plan:plan,local:local,sig:sig,calls:map[IRSpan]typedIRArchiveRootCutIRCallRow{},sourceCalls:map[IRSpan]*ast.CallExpr{},
        stock:map[IRSpan]typedIRArchiveRootCutBytesEqualRow{},reads:map[IRSpan]typedIRArchiveRootCutErrorReadRow{},
        consumedCalls:map[IRSpan]bool{},consumedStock:map[IRSpan]bool{},consumedReads:map[IRSpan]bool{},terms:map[IRBlockID]bool{},placeUses:map[IRPlaceID]bool{},
        loop:&local.Loops[0]}
    for _,src:=range plan.loops{r.loopSource=src}
    for call,src:=range plan.calls{if src.target!=nil{sp:=p.SpanNode(call);if r.sourceCalls[sp]!=nil{return fail("unique checked direct source call")};r.sourceCalls[sp]=call}}
    for _,row:=range local.Calls{
        if !validTypedIRRootBooleanBlock(f,row.Block)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("actual direct cut coordinate")}
        sp:=f.Blocks[row.Block].Instrs[row.Instruction].Span
        if r.sourceCalls[sp]==nil||r.calls[sp].Block!=0{return fail("exact direct cut source and physical census")};r.calls[sp]=row
    }
    for _,row:=range local.BytesEqualCalls{
        if !validTypedIRRootBooleanBlock(f,row.Block)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("actual canonical stock call coordinate")}
        sp:=f.Blocks[row.Block].Instrs[row.Instruction].Span;if r.stock[sp].Block!=0{return fail("unique exact canonical stock call")};r.stock[sp]=row
    }
    for _,row:=range local.SameOwnerErrorReads{
        if !validTypedIRRootBooleanBlock(f,row.Block)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("actual live error coordinate")}
        sp:=f.Blocks[row.Block].Instrs[row.Instruction].Span;if r.reads[sp].Block!=0{return fail("unique live returned error occurrence")};r.reads[sp]=row
    }
    q,e:=typedIRNewRootBooleanProof(p,b,f,info,points,func(expr ast.Expr,id IRValueID)(typedIRRootBooleanExtent,bool){return r.scalarCut(expr,id)})
    if e!=nil{return nil,e};r.q=q
    if len(plan.readIndexes)!=0||len(local.ReadIndexes)!=0{
        if !plan.structuredContinue||len(plan.readIndexes)!=len(local.ReadIndexes){return fail("exact declared structured continue readonly index roster")}
        parents:=typedIRArchiveRootCutParents(f.Body)
        source:=map[IRSpan]bool{}
        for expr:=range plan.readIndexes{
            if !typedIRRootStructuredByteIndexSource(info,expr,parents){return fail("exact checked byte index comparison source")}
            sp:=p.SpanNode(expr);if source[sp]{return fail("unique checked byte index source occurrence")};source[sp]=true
        }
        q.indexRows=map[IRSpan]typedIRArchiveRootCutReadIndexRow{}
        for _,row:=range local.ReadIndexes{
            if !q.block(row.Block)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("actual structured readonly byte index coordinate")}
            sp:=f.Blocks[row.Block].Instrs[row.Instruction].Span
            if !source[sp]||q.indexRows[sp].Block!=0{return fail("exact checked byte index source/physical correspondence")};q.indexRows[sp]=row
        }
    }
    for j,id:=range f.Results{
        if id==0||int(id)>=len(p.Symbols){return fail("canonical unnamed result slot")}
        sym:=p.Symbols[id];obj:=sig.Results().At(j)
        if b.locals[f.Instance][obj]!=id||sym.ID!=id||sym.Object!=obj||sym.Package!=f.Package||sym.Kind!=IRSymbolVar||sym.Global||sym.External||q.typ(sym.Type)==nil||!types.Identical(q.typ(sym.Type),obj.Type()){return fail("exact checked unnamed tuple result")}
    }
    end,e:=r.list(f.Body.List,typedIRRootBooleanPoint{f.Entry,0},0);if e!=nil{return nil,e}
    if end.block!=0{return fail("terminal complete root source continuation")}
    if len(r.consumedCalls)!=len(r.calls)||len(r.consumedCalls)!=len(r.sourceCalls)||len(r.consumedStock)!=len(r.stock)||len(r.consumedReads)!=len(r.reads){return fail("complete actual direct/stock/live-error occurrence census")}
    if len(q.seenIndexes)!=len(q.indexRows){return fail("complete exact ordered structured byte index comparison census")}
    if len(q.marked)!=local.Instructions||len(r.terms)!=local.Blocks{return fail("complete actual operation and terminator inverse census")}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if !q.marked[typedIRRootBooleanPoint{block.ID,j}]{return fail("unowned actual structured operation")}
        for _,pl:=range op.Places{if pl==0||int(pl)>=len(f.Places){return fail("actual structured storage place")};r.placeUses[pl]=true}
    };if !r.terms[block.ID]{return fail("unowned actual structured terminator")}}
    for _,pl:=range f.Places[1:]{if !r.placeUses[pl.ID]{return fail("complete actual structured place inverse census")}}
    r.receipt.Instructions=len(q.marked);r.receipt.Terminators=len(r.terms);r.receipt.DirectCuts=len(r.calls);r.receipt.StockCalls=len(r.stock);r.receipt.LiveErrorReads=len(r.reads);r.receipt.ByteIndexes=len(q.seenIndexes)
    if e=budget.spendReceipt(r.receipt.Statements+r.receipt.Instructions+r.receipt.Terminators,"checked_structured_counted_tuple");e!=nil{return nil,e}
    return &r.receipt,nil
}

func(r *typedIRRootStructuredProof)fail(why string)error{return fmt.Errorf("unproved checked structured counted tuple frame: %s",why)}
func(r *typedIRRootStructuredProof)scalarCut(expr ast.Expr,id IRValueID)(typedIRRootBooleanExtent,bool){
    fail:=func()(typedIRRootBooleanExtent,bool){return typedIRRootBooleanExtent{},false}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return fail()};sp:=r.q.p.SpanNode(call)
    if row:=r.stock[sp];row.Block!=0{
        if r.consumedStock[sp]||row.Result!=id{return fail()}
        ext,ok:=r.q.precheckedLeafInputs(id);if !ok{return fail()}
        r.consumedStock[sp]=true;return ext,true
    }
    row:=r.calls[sp]
    if row.Block==0||len(row.Results)!=1||row.Results[0]!=id{return fail()}
    return r.directCut(call,row,true)
}
func(r *typedIRRootStructuredProof)directCut(call *ast.CallExpr,row typedIRArchiveRootCutIRCallRow,marked bool)(typedIRRootBooleanExtent,bool){
    fail:=func()(typedIRRootBooleanExtent,bool){return typedIRRootBooleanExtent{},false}
    q:=r.q;p,f,info:=q.p,q.f,q.info
    if call==nil||!q.block(row.Block)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail()}
    sp:=p.SpanNode(call);site:=typedIRRootBooleanPoint{row.Block,row.Instruction}
    if r.sourceCalls[sp]!=call||r.consumedCalls[sp]||len(row.Results)==0{return fail()}
    src:=r.plan.calls[call]
    op:=f.Blocks[row.Block].Instrs[row.Instruction]
    if src.target==nil||op.Op!=IRCall||op.Span!=sp||!reflect.DeepEqual(op.Results,row.Results)||!reflect.DeepEqual(op.Inputs,row.Inputs)||len(call.Args)!=len(row.Inputs){return fail()}
    if !marked{
        if !q.mark(site.block,site.index){return fail()}
        for _,v:=range row.Results{if v==0||int(v)>=len(f.Values)||q.seen[v]||q.uses[v]!=1{return fail()};q.seen[v]=true}
    }else if !q.marked[site]{return fail()}
    first:=site;last:=typedIRRootBooleanPoint{}
    appendExtent:=func(ext typedIRRootBooleanExtent)bool{
        if ext.first.block!=row.Block||ext.last.block!=row.Block||ext.first.index<0||ext.last.index<ext.first.index||ext.last.index>=site.index{return false}
        if last.block==0{first=ext.first}else if last.index+1!=ext.first.index{return false}
        last=ext.last;return true
    }
    if row.MethodValue!=0{
        selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail()}
        sel:=info.Selections[selector];base,ok:=ast.Unparen(selector.X).(*ast.Ident)
        if sel==nil||!ok||sel.Kind()!=types.MethodVal||sel.Obj()!=src.target.origin||op.Callee!=row.MethodValue||row.ReceiverValue==0{return fail()}
        obj,ok:=info.Uses[base].(*types.Var)
        if !ok||obj!=r.sig.Recv(){return fail()}
        recv,ok:=q.point(row.ReceiverValue,1)
        if !ok||recv.block!=row.Block||recv.op.Op!=IRLoad||!typedIRRootBooleanPlain(recv.op)||recv.op.Token!=token.ILLEGAL||recv.op.Constant!=nil||
            len(recv.op.Inputs)!=0||len(recv.op.Places)!=1||recv.op.Span!=p.SpanNode(selector)||!q.slot(obj,recv.op.Places[0],p.SpanNode(base))||
            !q.value(row.ReceiverValue,obj.Type(),recv.op.Span){return fail()}
        method,ok:=q.point(row.MethodValue,1)
        if !ok||method.block!=row.Block||method.index!=recv.index+1||method.op.Op!=IRMethodRef||method.op.Symbol!=row.Symbol||method.op.Instance!=row.Instance||
            method.op.Span!=p.SpanNode(selector)||len(method.op.Inputs)!=1||method.op.Inputs[0]!=row.ReceiverValue||len(method.op.Places)!=0||method.op.Callee!=0{return fail()}
        if !appendExtent(typedIRRootBooleanExtent{typedIRRootBooleanPoint{recv.block,recv.index},typedIRRootBooleanPoint{method.block,method.index}}){return fail()}
    }else if op.Callee!=0||op.Symbol!=row.Symbol||op.Instance!=row.Instance||row.ReceiverValue!=0{return fail()}
    for j,arg:=range call.Args{
        ext,ok:=q.expression(arg,row.Inputs[j],1,0);if !ok||!appendExtent(ext){return fail()}
    }
    if last.block!=0&&last.index+1!=site.index{return fail()}
    r.consumedCalls[sp]=true
    return typedIRRootBooleanExtent{first,site},true
}
func(r *typedIRRootStructuredProof)instruction(pt typedIRRootBooleanPoint)(IRInstr,bool){
    if !r.q.block(pt.block)||pt.index<0||pt.index>=len(r.q.f.Blocks[pt.block].Instrs){return IRInstr{},false}
    return r.q.f.Blocks[pt.block].Instrs[pt.index],true
}
func(r *typedIRRootStructuredProof)markTerm(block IRBlockID)bool{
    if !r.q.block(block)||r.terms[block]{return false};r.terms[block]=true;return true
}
func(r *typedIRRootStructuredProof)jump(block,to IRBlockID,sp IRSpan)bool{
    return r.q.jump(block,to,sp)&&r.markTerm(block)
}
func(r *typedIRRootStructuredProof)list(stmts []ast.Stmt,start typedIRRootBooleanPoint,depth int)(typedIRRootBooleanPoint,error){
    end:=start
    if depth>16{return typedIRRootBooleanPoint{},r.fail("bounded physical lexical nesting")}
    for _,stmt:=range stmts{
        if end.block==0{return typedIRRootBooleanPoint{},r.fail("unentered lexical statement after terminal continuation")}
        r.receipt.Statements++
        var e error
        switch x:=stmt.(type){
        case *ast.AssignStmt:end,e=r.assignment(x,end)
        case *ast.IfStmt:end,e=r.guard(x,end,depth+1)
        case *ast.ForStmt:end,e=r.countedLoop(x,end,depth+1)
        case *ast.ReturnStmt:end,e=r.returnTuple(x,end)
        case *ast.BranchStmt:
            if !r.loopActive||x.Label!=nil||r.loop==nil||r.loopSource==nil||!r.q.block(end.block)||end.index!=len(r.q.f.Blocks[end.block].Instrs){return typedIRRootBooleanPoint{},r.fail("exact checked lexical loop branch entry")}
            var target IRBlockID;var roster []IRBlockID
            if x.Tok==token.CONTINUE&&r.loopSource.structuredContinue{target,roster=r.loop.Latch,r.loop.ContinueBlocks
            }else if x.Tok==token.BREAK&&!r.loopSource.structuredContinue{target,roster=r.loop.Exit,r.loop.BreakBlocks
            }else{return typedIRRootBooleanPoint{},r.fail("exact checked loop branch profile")}
            found:=false;for _,id:=range roster{if id==end.block{found=true}}
            if !found||!r.jump(end.block,target,r.q.p.SpanNode(x)){return typedIRRootBooleanPoint{},r.fail("exact checked loop branch terminator and destination")}
            end=typedIRRootBooleanPoint{}
        default:return typedIRRootBooleanPoint{},r.fail("unproved checked structured source statement")
        }
        if e!=nil{return typedIRRootBooleanPoint{},e}
    }
    return end,nil
}

func(r *typedIRRootStructuredProof)assignment(a *ast.AssignStmt,start typedIRRootBooleanPoint)(typedIRRootBooleanPoint,error){
    fail:=func(why string)(typedIRRootBooleanPoint,error){return typedIRRootBooleanPoint{},r.fail(why)}
    q:=r.q;p,f:=q.p,q.f
    if a==nil||len(a.Lhs)!=1||len(a.Rhs)!=1||!q.block(start.block){return fail("exact bounded actual lexical assignment")}
    lhs,ok:=a.Lhs[0].(*ast.Ident);if !ok{return fail("exact lexical assignment destination")}
    obj,ok:=q.info.ObjectOf(lhs).(*types.Var);if !ok||obj==r.sig.Recv(){return fail("exact source-owned lexical local")}
    sid:=q.b.locals[f.Instance][obj]
    if sid==0||int(sid)>=len(p.Symbols){return fail("exact canonical assigned local symbol")}
    sym:=p.Symbols[sid];span:=p.SpanNode(a);frame:=f.Blocks[start.block]
    at:=-1;var st IRInstr
    for i:=start.index;i<len(frame.Instrs);i++{
        op:=frame.Instrs[i]
        if op.Op==IRStore&&op.Span==span{if at>=0{return fail("unique exact source assignment store")};at=i;st=op}
    }
    if at<0||!typedIRRootBooleanPlain(st)||st.Token!=token.ILLEGAL||st.Constant!=nil||st.Type!=0||len(st.Inputs)!=1||len(st.Results)!=0||len(st.Places)!=1||
        !q.slot(obj,st.Places[0],p.SpanNode(lhs)){return fail("exact lexical destination and scalar store")}
    var rhs IRValueID;before:=at
    switch a.Tok{
    case token.DEFINE:
        if at==0{return fail("source short declaration physical chronology")}
        d:=frame.Instrs[at-1];plain:=d;plain.Symbol=0
        if d.Op!=IRDeclare||d.Symbol!=sid||d.Type!=sym.Type||d.Span!=span||d.Token!=token.ILLEGAL||d.Constant!=nil||
            !typedIRRootBooleanPlain(plain)||len(d.Inputs)+len(d.Results)+len(d.Places)!=0||!q.mark(start.block,at-1){return fail("exact checked local short declaration")}
        rhs=st.Inputs[0];before=at-1
    case token.ASSIGN:rhs=st.Inputs[0]
    case token.ADD_ASSIGN:
        if at<2||!typedIRArchiveRootCutInteger(obj.Type()){return fail("exact bounded scalar compound assignment")}
        calc,load:=frame.Instrs[at-1],frame.Instrs[at-2]
        if calc.Op!=IRBinary||!typedIRRootBooleanPlain(calc)||calc.Token!=token.ADD||calc.Constant!=nil||calc.Type!=sym.Type||calc.Span!=span||len(calc.Inputs)!=2||len(calc.Results)!=1||calc.Results[0]!=st.Inputs[0]||len(calc.Places)!=0||
            load.Op!=IRLoad||!typedIRRootBooleanPlain(load)||load.Token!=token.ILLEGAL||load.Constant!=nil||load.Type!=sym.Type||load.Span!=span||len(load.Inputs)!=0||len(load.Places)!=1||load.Places[0]!=st.Places[0]||len(load.Results)!=1||load.Results[0]!=calc.Inputs[0]||
            !q.value(calc.Results[0],obj.Type(),span)||!q.value(load.Results[0],obj.Type(),span)||q.uses[calc.Results[0]]!=1||q.uses[load.Results[0]]!=1||
            q.seen[calc.Results[0]]||q.seen[load.Results[0]]||!q.mark(start.block,at-2)||!q.mark(start.block,at-1){return fail("exact RHS-before-read compound assignment and original store")}
        q.seen[calc.Results[0]]=true;q.seen[load.Results[0]]=true
        rhs=calc.Inputs[1];before=at-2
    default:return fail("bounded lexical assignment token")
    }
    rhsSpan:=p.SpanNode(ast.Unparen(a.Rhs[0]))
    if !q.value(rhs,obj.Type(),rhsSpan){return fail("exact checked assigned value type")}
    ext,ok:=q.expression(a.Rhs[0],rhs,1,0)
    if !ok||ext.first!=start||ext.last.block!=start.block||ext.last.index+1!=before||!q.mark(start.block,at){return fail("exact source RHS evaluation and assignment chronology")}
    r.placeUses[st.Places[0]]=true
    return typedIRRootBooleanPoint{start.block,at+1},nil
}
func(r *typedIRRootStructuredProof)guard(a *ast.IfStmt,start typedIRRootBooleanPoint,depth int)(typedIRRootBooleanPoint,error){
    fail:=func(why string)(typedIRRootBooleanPoint,error){return typedIRRootBooleanPoint{},r.fail(why)}
    q:=r.q;p,f:=q.p,q.f
    row,ext,e:=q.conditionGuard(a);if e!=nil{return typedIRRootBooleanPoint{},e}
    if ext.first!=start||!r.markTerm(row.Branch){return fail("exact guard condition starts at lexical continuation")}
    for _,logical:=range row.Logical{
        if !r.markTerm(logical.Head)||!r.markTerm(logical.Skip)||!r.markTerm(logical.RightExit){return fail("complete exact nested logical branch/arm terminators")}
    }
    span:=p.SpanNode(a);no:=f.Blocks[row.False]
    if len(no.Instrs)!=0||no.Term.Kind!=IRJump||len(no.Term.Targets)!=1{return fail("exact empty false arm")}
    join:=no.Term.Targets[0];if !q.block(join)||join==row.True||join==row.False||join==row.Branch||!r.jump(row.False,join,span){return fail("exact false-arm lexical join")}
    yes,e:=r.list(a.Body.List,typedIRRootBooleanPoint{row.True,0},depth);if e!=nil{return typedIRRootBooleanPoint{},e}
    if yes.block==0{
        if !q.exactPred(join,row.False){return fail("exact sole false continuation after terminal true arm")}
    }else{
        if yes.index!=len(f.Blocks[yes.block].Instrs)||!r.jump(yes.block,join,span)||!q.exactPred(join,row.False,yes.block){return fail("exact source-open true arm and shared continuation")}
    }
    row.Join=join
    for _,stock:=range r.stock{if stock.CompoundGuard!=nil&&stock.CompoundGuard.Branch==row.Branch{
        if stock.ResultUse!="compound_structured_guard"||stock.CompoundGuard.Join!=0||stock.CompoundGuard.True!=row.True||stock.CompoundGuard.False!=row.False||
            stock.CompoundGuard.Span!=row.Span||!reflect.DeepEqual(stock.CompoundGuard.Logical,row.Logical){return fail("exact independently rejoined canonical stock compound region")}
        stock.CompoundGuard.Join=join
    }}
    r.receipt.Guards=append(r.receipt.Guards,row)
    return typedIRRootBooleanPoint{join,0},nil
}
func(r *typedIRRootStructuredProof)returnTuple(ret *ast.ReturnStmt,start typedIRRootBooleanPoint)(typedIRRootBooleanPoint,error){
    fail:=func(why string)(typedIRRootBooleanPoint,error){return typedIRRootBooleanPoint{},r.fail(why)}
    q:=r.q;p,f:=q.p,q.f
    if !q.block(start.block){return fail("actual return block")}
    frame:=f.Blocks[start.block];term:=frame.Term
    if term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=3||len(term.Targets)!=0||term.Span!=p.SpanNode(ret){return fail("exact actual source tuple return terminator")}
    for j,v:=range term.Inputs{if v==0||int(v)>=len(f.Values)||q.typ(f.Values[v].Type)==nil||!types.Identical(q.typ(f.Values[v].Type),r.sig.Results().At(j).Type())||q.uses[v]!=1{return fail("exact returned tuple ordinal types and uses")}}
    end:=start
    if len(ret.Results)==1{
        call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);if !ok{return fail("one exact direct expanded tuple source")}
        row:=r.calls[p.SpanNode(call)]
        if row.Block==0||!reflect.DeepEqual(row.Results,term.Inputs){return fail("exact direct expanded tuple order")}
        ext,ok:=r.directCut(call,row,false)
        if !ok||ext.first!=start||ext.last.block!=start.block{return fail("exact direct expanded tuple effect and evaluation order")}
        end.index=ext.last.index+1
    }else{
        if len(ret.Results)!=3{return fail("exact explicit tuple source")}
        for j:=0;j<2;j++{
            ext,ok:=q.expression(ret.Results[j],term.Inputs[j],1,0)
            if !ok||ext.first!=end||ext.last.block!=start.block{return fail("exact scalar tuple returned operand chronology")}
            end.index=ext.last.index+1
        }
        id,ok:=ast.Unparen(ret.Results[2]).(*ast.Ident);if !ok{return fail("exact direct canonical error source")}
        v:=term.Inputs[2];pt,ok:=q.point(v,1);sp:=p.SpanNode(id)
        if !ok||pt.block!=end.block||pt.index!=end.index||!q.value(v,types.Universe.Lookup("error").Type(),sp){return fail("exact final error sample and return chronology")}
        op:=pt.op
        if q.info.Uses[id]==types.Universe.Lookup("nil"){
            if op.Op!=IRZero||!typedIRRootBooleanPlain(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Inputs)+len(op.Places)!=0{return fail("exact canonical nil error return")}
        }else{
            row:=r.reads[sp]
            if r.consumedReads[sp]||row.Block!=pt.block||row.Instruction!=pt.index||row.Value!=v||op.Op!=IRLoad||len(op.Places)!=1||op.Places[0]!=row.Place{return fail("exact independently checked live owner error read")}
            r.consumedReads[sp]=true
        }
        end.index++
    }
    if end.index!=len(frame.Instrs)||!r.markTerm(frame.ID){return fail("complete exact terminal tuple operation and source return")}
    r.receipt.ReturnBlocks=append(r.receipt.ReturnBlocks,frame.ID);return typedIRRootBooleanPoint{},nil
}

func(r *typedIRRootStructuredProof)countedLoop(x *ast.ForStmt,start typedIRRootBooleanPoint,depth int)(typedIRRootBooleanPoint,error){
    fail:=func(why string)(typedIRRootBooleanPoint,error){return typedIRRootBooleanPoint{},r.fail(why)}
    q:=r.q;p,f:=q.p,q.f;row:=r.loop;src:=r.loopSource
    if r.loopActive||row==nil||src==nil||src.stmt!=x||row.Kind!="unsigned_count_tuple"||row.Preheader!=start.block||!q.block(row.Preheader)||!q.block(row.Header)||!q.block(row.Body)||!q.block(row.Latch)||!q.block(row.Exit){
        return fail("exact independently proved single counted loop regions")
    }
    span:=p.SpanNode(x);init:=p.SpanNode(x.Init);cond:=p.SpanNode(x.Cond);post:=p.SpanNode(x.Post)
    within:=func(a,b IRSpan)bool{return a.File!=0&&a.File==b.File&&a.Start>=b.Start&&a.End<=b.End&&a.End>a.Start}
    pre:=f.Blocks[row.Preheader]
    if start.index<0||start.index>=len(pre.Instrs){return fail("exact lexical loop initialization entry")}
    // Existing independent counted-loop proof authenticates the
    // contiguous trailing start sample/one/add/Declare/Store sequence.
    // Join its first actual sampled source value to the lexical cursor,
    // so no extra same-init-span operation can precede that sequence.
    if !typedIRRootStructuredCountedInitializationStart(q.points,row,start){return fail("exact lexical cursor begins at checked counted initialization sample")}
    for j:=start.index;j<len(pre.Instrs);j++{
        if !within(pre.Instrs[j].Span,init)||!q.mark(row.Preheader,j){return fail("exact counted loop initialization operation group")}
    }
    if !r.jump(row.Preheader,row.Header,span){return fail("exact counted preheader jump")}
    header:=f.Blocks[row.Header]
    for j,op:=range header.Instrs{if !within(op.Span,cond)||!q.mark(row.Header,j){return fail("exact independently checked induction condition group")}}
    if header.Term.Kind!=IRBranch||header.Term.UseResultSlots||header.Term.Span!=span||len(header.Term.Inputs)!=1||header.Term.Inputs[0]!=row.Test||
        len(header.Term.Targets)!=2||header.Term.Targets[0]!=row.Body||header.Term.Targets[1]!=row.Exit||!r.markTerm(row.Header){return fail("exact ordinary counted header branch")}
    latch:=f.Blocks[row.Latch]
    for j,op:=range latch.Instrs{if op.Span!=span&&!within(op.Span,post)||!q.mark(row.Latch,j){return fail("exact independently checked counted fresh-slot latch operation group")}}
    if !r.jump(row.Latch,row.Header,span){return fail("exact counted latch backedge")}
    r.loopActive=true
    body,e:=r.list(x.Body.List,typedIRRootBooleanPoint{row.Body,0},depth)
    r.loopActive=false
    if e!=nil{return typedIRRootBooleanPoint{},e}
    if body.block==0{
        if !src.structuredContinue||row.NaturalTail!=0{return fail("exact independently proved terminal counted continue body")}
    }else if body.block!=row.NaturalTail||body.index!=len(f.Blocks[body.block].Instrs)||!r.jump(body.block,row.Latch,span){return fail("exact actual natural loop body continuation")}
    return typedIRRootBooleanPoint{row.Exit,0},nil
}

func typedIRRootStructuredCountedInitializationStart(points map[IRValueID]typedIRArchiveRootCutProducer,row *typedIRArchiveRootCutLoopRow,start typedIRRootBooleanPoint)bool{
    if row==nil||row.Preheader!=start.block||start.index<0{return false}
    calc,ok:=points[row.InitialValue]
    if !ok||calc.block!=row.Preheader||calc.op.Op!=IRBinary||calc.op.Token!=token.ADD||len(calc.op.Inputs)!=2{return false}
    lhs,ok:=points[calc.op.Inputs[0]]
    return ok&&lhs.block==row.Preheader&&lhs.index==start.index
}
