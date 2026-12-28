package compiler

// Exact private root-cut iteration emission joins the independently
// checked ordinary source/IR loop, callback and live error observations.
// No function body, package initializer, callback implementation or
// general Go layout acquires authority here.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)
type typedIRFocusedRootCutIterationErrorGuard struct{
    CutSymbol IRSymbolID `json:"cut_symbol"`
    CutBlock IRBlockID `json:"cut_block"`
    CutInstruction int `json:"cut_instruction"`
    ErrorOrdinal int `json:"error_ordinal"`
    ErrorValue IRValueID `json:"error_value"`
    ErrorSlot IRSymbolID `json:"error_slot"`
    ErrorStorePlace IRPlaceID `json:"error_store_place"`
    ErrorStoreInstruction int `json:"error_store_instruction"`
    GuardValue IRValueID `json:"guard_value"`
    GuardInstruction int `json:"guard_instruction"`
    ReturnValue IRValueID `json:"return_value"`
    TrueBlock IRBlockID `json:"true_block"`
    FalseBlock IRBlockID `json:"false_block"`
    JoinBlock IRBlockID `json:"join_block"`
}
type typedIRFocusedRootCutIterationReceipt struct{
    Loops []typedIRArchiveRootCutLoopRow `json:"loops"`
    Callbacks []typedIRArchiveRootCutCallbackRow `json:"callbacks"`
    SameOwnerErrorReads []typedIRArchiveRootCutErrorReadRow `json:"same_owner_error_reads"`
    CutErrorGuards []typedIRFocusedRootCutIterationErrorGuard `json:"cut_error_guards"`
    ErrorReturns int `json:"error_returns"`
    CallerOwnsCallbacks bool `json:"caller_owns_callbacks"`
    CallerOwnsLiveErrors bool `json:"caller_owns_live_errors"`
    ProviderAuthority bool `json:"provider_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedRootCutIterationProof struct{
    receipt typedIRFocusedRootCutIterationReceipt
    callbacks map[typedIRFocusedRootCutSite]typedIRArchiveRootCutCallbackRow
    rangeStates map[IRTypeID]bool
    produces,consumes map[typedIRFocusedRootCutSite]IRValueID
    returns map[IRBlockID]IRValueID
}

func typedIRFocusedRootCutIterationCandidate(plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)bool{
    return plan!=nil&&local!=nil&&len(plan.loops)!=0&&len(plan.callbacks)!=0&&len(plan.sameOwnerErrorReads)!=0&&len(local.Loops)!=0&&len(local.CallbackCalls)!=0&&len(local.SameOwnerErrorReads)!=0
}
func typedIRFocusedRootCutIterationRejoin(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutIterationProof,error){
    fail:=func(why string)(*typedIRFocusedRootCutIterationProof,error){return nil,fmt.Errorf("unproved checked private iteration emission: %s",why)}
    if l==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!typedIRFocusedRootCutIterationCandidate(plan,local)||plan.root==nil||plan.root.owner==nil||
        plan.root.owner.Info==nil||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||len(f.Results)!=1||local.Fragment!=nil||
        len(plan.bytesEqual)!=0||len(plan.errorReads)!=0||len(plan.readIndexes)!=0||len(plan.scalarReads)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.metadata!=nil{
        return fail("exact isolated callback iteration root")
    }
    sig,ok:=plan.root.origin.Type().(*types.Signature);errorType:=types.Universe.Lookup("error").Type()
    if !ok||sig==nil||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),errorType){return fail("exact unnamed canonical error result")}
    resultID:=f.Results[0]
    if resultID==0||int(resultID)>=len(p.Symbols){return fail("actual canonical error result slot")}
    result:=p.Symbols[resultID]
    if b.locals[f.Instance][sig.Results().At(0)]!=resultID||result.ID!=resultID||result.Kind!=IRSymbolVar||result.Package!=f.Package||result.Global||result.External||
        result.Type==0||int(result.Type)>=len(p.Types)||!types.Identical(p.Types[result.Type].Go,errorType)||result.Object!=sig.Results().At(0){return fail("exact actual ordinary canonical error result slot")}
    info:=plan.root.owner.Info;parents:=typedIRArchiveRootCutParents(f.Decl.Body)
    callbacks,e:=typedIRArchiveRootCutCallbackSources(f.Decl,info,sig)
    if e!=nil||!reflect.DeepEqual(callbacks,plan.callbacks){return fail("fresh exact checked caller callback source")}
    loops,e:=typedIRArchiveRootCutLoopSources(f.Decl,info)
    if e!=nil||!reflect.DeepEqual(loops,plan.loops){return fail("fresh exact checked loop source")}
    cached:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{}
    for expr,old:=range plan.sameOwnerErrorReads{
        now,e:=typedIRArchiveRootCutSameOwnerErrorSourceFor(l,entries,physical,plan.root,expr,parents,budget,cached)
        if e!=nil||now!=old{return fail("fresh exact selected caller-owned error declaration/source")}
    }
    exact,e:=plan.verifiedIR(p,b,f,budget)
    if e!=nil{return nil,e}
    if exact==nil||!reflect.DeepEqual(exact,local){return fail("exact freshly verified ordinary iteration frame")}
    q:=&typedIRFocusedRootCutIterationProof{callbacks:map[typedIRFocusedRootCutSite]typedIRArchiveRootCutCallbackRow{},rangeStates:map[IRTypeID]bool{},
        produces:map[typedIRFocusedRootCutSite]IRValueID{},consumes:map[typedIRFocusedRootCutSite]IRValueID{},returns:map[IRBlockID]IRValueID{},
        receipt:typedIRFocusedRootCutIterationReceipt{Loops:local.Loops,Callbacks:local.CallbackCalls,SameOwnerErrorReads:local.SameOwnerErrorReads,CutErrorGuards:[]typedIRFocusedRootCutIterationErrorGuard{},
            CallerOwnsCallbacks:true,CallerOwnsLiveErrors:true}}
    uses:=typedIRArchiveRootCutCallbackValueUses(f)
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{
        if _,exists:=points[v];exists{return fail("unique exact value producers")}
        points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}
    }}}
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
    isError:=func(id IRValueID)bool{return id!=0&&int(id)<len(f.Values)&&same(f.Values[id].Type,errorType)}
    vrow:=func(id IRValueID,t types.Type,sp IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==sp&&same(f.Values[id].Type,t)}
    validSite:=func(s typedIRFocusedRootCutSite)bool{return s.block!=0&&int(s.block)<len(f.Blocks)&&s.index>=0&&s.index<len(f.Blocks[s.block].Instrs)}
    mark:=func(m map[typedIRFocusedRootCutSite]IRValueID,s typedIRFocusedRootCutSite,v IRValueID)bool{
        if !validSite(s)||!isError(v)||m[s]!=0{return false};m[s]=v;return true
    }
    give:=func(block IRBlockID,v IRValueID)bool{
        if block==0||int(block)>=len(f.Blocks)||q.returns[block]!=0||!isError(v){return false}
        term:=f.Blocks[block].Term
        if term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=v||len(term.Targets)!=0||uses[v]!=1{return false}
        q.returns[block]=v;return true
    }
    for _,loop:=range local.Loops{
        if loop.Kind=="slice_pair"{
            if loop.State==0||int(loop.State)>=len(f.Values){return fail("actual checked synthetic range value")}
            id:=f.Values[loop.State].Type
            if id==0||int(id)>=len(p.Types)||p.Types[id].Kind!=IRTypeRangeState||p.Types[id].Go!=nil{return fail("actual verified slice range state")}
            q.rangeStates[id]=true
        }else if loop.Kind!="unsigned_count"||loop.State!=0{return fail("exact proved counted loop")}
    }
    for _,row:=range local.CallbackCalls{
        site:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
        if !row.CallerOwned||row.ExecutionAuthority||!mark(q.produces,site,row.Result){return fail("exact caller-owned callback result")}
        q.callbacks[site]=row
        if row.ResultUse=="direct_error_return"{
            if !give(row.Block,row.Result){return fail("exact direct returned callback error")}
        }else if row.ResultUse=="guarded_error_return"{
            if row.TrueBlock==0||int(row.TrueBlock)>=len(f.Blocks)||len(f.Blocks[row.TrueBlock].Instrs)!=1||len(f.Blocks[row.TrueBlock].Instrs[0].Results)!=1{return fail("exact guarded callback return")}
            returned:=f.Blocks[row.TrueBlock].Instrs[0].Results[0]
            if !mark(q.consumes,typedIRFocusedRootCutSite{row.Block,row.Instruction+2},row.Result)||
                !mark(q.produces,typedIRFocusedRootCutSite{row.Block,row.Instruction+3},row.GuardValue)||
                !mark(q.consumes,typedIRFocusedRootCutSite{row.Block,row.Instruction+4},row.GuardValue)||
                !mark(q.produces,typedIRFocusedRootCutSite{row.TrueBlock,0},returned)||!give(row.TrueBlock,returned){return fail("exact guarded callback error producer/use roster")}
        }else{return fail("unproved caller callback error use")}
    }
    if len(q.callbacks)!=len(plan.callbacks){return fail("complete verified caller callback sites")}
    for _,row:=range local.SameOwnerErrorReads{
        if !mark(q.produces,typedIRFocusedRootCutSite{row.Block,row.Instruction},row.Value)||!give(row.Block,row.Value){return fail("exact live same-owner returned read")}
    }
    if len(local.SameOwnerErrorReads)!=len(plan.sameOwnerErrorReads){return fail("complete live same-owner reads")}
    sourceCalls:=map[IRSpan]*ast.CallExpr{}
    for call,row:=range plan.calls{if row.target!=nil{sourceCalls[p.SpanNode(call)]=call}}
    for _,row:=range local.Calls{
        if row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||!validSite(typedIRFocusedRootCutSite{row.Block,row.Instruction}){return fail("actual direct cut result owner")}
        target,ok:=p.Symbols[row.Symbol].Object.(*types.Func);if !ok{return fail("actual checked cut function")}
        targetSig,ok:=target.Type().(*types.Signature);if !ok||targetSig.Results().Len()!=len(row.Results){return fail("actual checked cut result arity")}
        errOrdinal:=-1
        for j,v:=range row.Results{
            if isError(v){
                if errOrdinal!=-1||!types.Identical(targetSig.Results().At(j).Type(),errorType){return fail("one exact canonical error cut result")}
                errOrdinal=j
            }
        }
        if errOrdinal<0{continue}
        if errOrdinal!=len(row.Results)-1{return fail("exact final canonical error cut result")}
        op:=f.Blocks[row.Block].Instrs[row.Instruction];call:=sourceCalls[op.Span]
        if call==nil||plan.calls[call].target==nil||plan.calls[call].target.origin!=target{return fail("exact original error-producing cut call")}
        guard,e:=typedIRFocusedRootCutIterationCutError(p,b,f,info,parents,call,targetSig,row,uses)
        if e!=nil{return nil,e}
        q.receipt.CutErrorGuards=append(q.receipt.CutErrorGuards,guard)
        if !mark(q.produces,typedIRFocusedRootCutSite{row.Block,row.Instruction},guard.ErrorValue)||
            !mark(q.consumes,typedIRFocusedRootCutSite{row.Block,guard.ErrorStoreInstruction},guard.ErrorValue)||
            !mark(q.produces,typedIRFocusedRootCutSite{row.Block,guard.GuardInstruction-1},guard.GuardValue)||
            !mark(q.consumes,typedIRFocusedRootCutSite{row.Block,guard.GuardInstruction},guard.GuardValue)||
            !mark(q.produces,typedIRFocusedRootCutSite{guard.TrueBlock,0},guard.ReturnValue)||!give(guard.TrueBlock,guard.ReturnValue){
            return fail("exact cut error producer/consumer/return roster")
        }
    }
    returnSources:=map[IRSpan]*ast.ReturnStmt{}
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{if ret,ok:=n.(*ast.ReturnStmt);ok{returnSources[p.SpanNode(ret)]=ret};return true})
    seenReturns:=map[IRSpan]bool{}
    for _,block:=range f.Blocks[1:]{if block.Term.Kind!=IRReturn{continue}
        term:=block.Term;ret:=returnSources[term.Span]
        if ret==nil||seenReturns[term.Span]||len(ret.Results)!=1||term.UseResultSlots||len(term.Inputs)!=1{return fail("complete exact original error return source")}
        seenReturns[term.Span]=true
        if q.returns[block.ID]!=0{if q.returns[block.ID]!=term.Inputs[0]{return fail("different checked error return value")};continue}
        id,ok:=ast.Unparen(ret.Results[0]).(*ast.Ident);if !ok||info.Uses[id]!=types.Universe.Lookup("nil"){return fail("only canonical nil or checked error receipt returns")}
        v:=term.Inputs[0];pt,ok:=points[v];i:=pt.op
        if !ok||pt.block!=block.ID||pt.index!=len(block.Instrs)-1||!isError(v)||!vrow(v,errorType,p.SpanNode(id))||
            i.Op!=IRZero||i.Type!=f.Values[v].Type||i.Span!=p.SpanNode(id)||!typedIRArchiveRootCutCallbackNeutralMetadata(i)||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Receiver!=0||
            i.Token!=token.ILLEGAL||i.Constant!=nil||i.BoundMask!=0||i.Spread||i.Ellipsis||len(i.FieldPath)!=0||len(i.Inputs)+len(i.Places)!=0||len(i.Results)!=1||i.Results[0]!=v||
            !mark(q.produces,typedIRFocusedRootCutSite{block.ID,pt.index},v)||!give(block.ID,v){return fail("exact canonical nil source return")}
    }
    if len(seenReturns)!=len(returnSources){return fail("complete original checked error return roster")}
    // Inverse census of every actual error-valued input/result, not
    // merely the sites reached by the selected neutral execution.
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
        site:=typedIRFocusedRootCutSite{block.ID,at};gotIn,gotOut:=IRValueID(0),IRValueID(0)
        for _,v:=range op.Inputs{if isError(v){if gotIn!=0{return fail("one exact checked error operand")};gotIn=v}}
        for _,v:=range op.Results{if isError(v){if gotOut!=0{return fail("one exact checked error producer")};gotOut=v}}
        if q.consumes[site]!=gotIn||q.produces[site]!=gotOut{return fail("complete exact private error producer and consumer census")}
    }}
    q.receipt.ErrorReturns=len(q.returns)
    if e=budget.spendReceipt(len(q.receipt.CutErrorGuards)*16+len(q.returns)+len(q.callbacks)*12);e!=nil{return nil,e}
    return q,nil
}


// A direct checked cut can return multiple fields plus one final
// canonical error. Join its complete sampled result tuple to the
// precise ordinary short declaration and immediate nil-guarded early
// return. No arbitrary error locals or error conversions are granted.
func typedIRFocusedRootCutIterationCutError(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    parents map[ast.Node]ast.Node,call *ast.CallExpr,sig *types.Signature,row typedIRArchiveRootCutIRCallRow,uses map[IRValueID]int)(typedIRFocusedRootCutIterationErrorGuard,error){
    fail:=func(why string)(typedIRFocusedRootCutIterationErrorGuard,error){return typedIRFocusedRootCutIterationErrorGuard{},fmt.Errorf("unproved checked iteration direct-cut error: %s",why)}
    errorType:=types.Universe.Lookup("error").Type()
    if p==nil||b==nil||b.Program!=p||f==nil||info==nil||call==nil||sig==nil||sig.Results().Len()==0||len(row.Results)!=sig.Results().Len()||
        row.Block==0||int(row.Block)>=len(f.Blocks)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("exact actual source cut result owner")}
    assign,ok:=parents[call].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.DEFINE||len(assign.Rhs)!=1||assign.Rhs[0]!=call||len(assign.Lhs)!=sig.Results().Len(){return fail("exact ordinary direct-cut tuple short declaration")}
    var guard *ast.IfStmt
    switch parent:=parents[assign].(type){
    case *ast.IfStmt:if parent.Init==assign{guard=parent}
    case *ast.BlockStmt:
        for j,stmt:=range parent.List{if stmt==assign&&j+1<len(parent.List){guard,_=parent.List[j+1].(*ast.IfStmt)}}
        if guard!=nil&&guard.Init!=nil{guard=nil}
    }
    if guard==nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("exact immediate original cut error guard")}
    cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.NEQ{return fail("canonical cut error nil predicate")}
    cid,cOK:=ast.Unparen(cond.X).(*ast.Ident);nilID,nOK:=ast.Unparen(cond.Y).(*ast.Ident)
    ret,rOK:=guard.Body.List[0].(*ast.ReturnStmt)
    if !cOK||!nOK||info.Uses[nilID]!=types.Universe.Lookup("nil")||!rOK||len(ret.Results)!=1{return fail("exact cut error guard and early return source")}
    rid,ok:=ast.Unparen(ret.Results[0]).(*ast.Ident);if !ok{return fail("exact source returned error local")}
    errOrdinal:=len(assign.Lhs)-1;errID,ok:=ast.Unparen(assign.Lhs[errOrdinal]).(*ast.Ident)
    errObject,objOK:=info.Defs[errID].(*types.Var)
    if !ok||!objOK||errID.Name=="_"||!types.Identical(errObject.Type(),errorType)||!types.Identical(sig.Results().At(errOrdinal).Type(),errorType)||
        info.Uses[cid]!=errObject||info.Uses[rid]!=errObject{return fail("same exact checked final cut error object")}
    sourceUses:=0
    ast.Inspect(f.Decl.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==errObject{if id!=cid&&id!=rid{sourceUses+=1000}else{sourceUses++}};return true})
    if sourceUses!=2{return fail("exact closed cut error local source uses")}
    var next ast.Stmt
    if block,ok:=parents[guard].(*ast.BlockStmt);ok{for i,stmt:=range block.List{if stmt==guard&&i+1<len(block.List){next=block.List[i+1]}}}
    if next==nil{return fail("exact original false lexical continuation")}
    plain:=func(i IRInstr)bool{return typedIRArchiveRootCutCallbackNeutralMetadata(i)&&i.Callee==0&&i.Instance==0&&i.Receiver==0&&!i.Ellipsis&&!i.Spread&&len(i.FieldPath)==0&&i.Constant==nil&&i.BoundMask==0}
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
    value:=func(id IRValueID,t types.Type,sp IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==sp&&same(f.Values[id].Type,t)}
    frame:=f.Blocks[row.Block];op:=frame.Instrs[row.Instruction]
    if op.Op!=IRCall||op.Span!=p.SpanNode(call)||len(op.Results)!=len(row.Results){return fail("exact physical ordinary direct cut call")}
    type destination struct{symbol IRSymbolID;source *ast.Ident;value IRValueID}
    dst:=[]destination{}
    for ordinal,left:=range assign.Lhs{
        if op.Results[ordinal]!=row.Results[ordinal]||!value(row.Results[ordinal],sig.Results().At(ordinal).Type(),p.SpanNode(call)){return fail("exact sampled checked cut tuple result")}
        id,ok:=ast.Unparen(left).(*ast.Ident);if !ok||id!=left{return fail("ordinary exact tuple destination identifier")}
        if id.Name=="_"{if uses[row.Results[ordinal]]!=0{return fail("discarded cut tuple result has use")};continue}
        obj,ok:=info.Defs[id].(*types.Var);if !ok||!types.Identical(obj.Type(),sig.Results().At(ordinal).Type())||uses[row.Results[ordinal]]!=1{return fail("exact checked tuple destination object/result")}
        symbol,ok:=typedIRArchiveRootCutCallbackOwnedSlot(p,b,f,obj,f.Locals);if !ok{return fail("exact canonical cut tuple destination slot")}
        dst=append(dst,destination{symbol,id,row.Results[ordinal]})
    }
    if len(dst)==0||dst[len(dst)-1].source!=errID||len(frame.Instrs)!=row.Instruction+1+2*len(dst)+2{return fail("exact cut tuple declaration/store and guard chronology")}
    assignSpan:=p.SpanNode(assign);at:=row.Instruction+1
    for j,item:=range dst{
        d:=frame.Instrs[at+j]
        if !plain(d)||d.Token!=token.ILLEGAL||d.Op!=IRDeclare||d.Symbol!=item.symbol||d.Type!=p.Symbols[item.symbol].Type||d.Span!=assignSpan||len(d.Inputs)+len(d.Results)+len(d.Places)!=0{return fail("exact ordered checked tuple declarations")}
    }
    at+=len(dst)
    errStore:=IRPlaceID(0);storeAt:=-1
    for j,item:=range dst{
        st:=frame.Instrs[at+j]
        if !plain(st)||st.Token!=token.ILLEGAL||st.Op!=IRStore||st.Symbol!=0||st.Type!=0||st.Span!=assignSpan||len(st.Results)!=0||len(st.Inputs)!=1||st.Inputs[0]!=item.value||len(st.Places)!=1||
            !typedIRArchiveRootCutCallbackSlotPlace(p,f,st.Places[0],item.symbol,p.SpanNode(item.source)){return fail("exact ordered checked tuple sampled stores")}
        if item.source==errID{errStore=st.Places[0];storeAt=at+j}
    }
    at+=len(dst);errSlot:=dst[len(dst)-1].symbol
    if errStore==0||storeAt<0{return fail("exact initialized cut error store")}
    load,predicate:=frame.Instrs[at],frame.Instrs[at+1]
    if !plain(load)||load.Token!=token.ILLEGAL||load.Op!=IRLoad||load.Symbol!=0||load.Type!=p.Symbols[errSlot].Type||load.Span!=p.SpanNode(cid)||len(load.Inputs)!=0||len(load.Places)!=1||len(load.Results)!=1||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,load.Places[0],errSlot,p.SpanNode(cid))||!value(load.Results[0],errorType,p.SpanNode(cid))||uses[load.Results[0]]!=1{return fail("exact sampled initialized direct-cut error load")}
    checkedBool:=info.TypeOf(cond);term:=frame.Term
    if !(types.Identical(checkedBool,types.Typ[types.Bool])||types.Identical(checkedBool,types.Typ[types.UntypedBool]))||
        !plain(predicate)||predicate.Symbol!=0||predicate.Op!=IRIsNil||predicate.Token!=token.NEQ||predicate.Span!=p.SpanNode(cond)||len(predicate.Inputs)!=1||predicate.Inputs[0]!=load.Results[0]||len(predicate.Places)!=0||len(predicate.Results)!=1||
        !same(predicate.Type,checkedBool)||!value(predicate.Results[0],checkedBool,p.SpanNode(cond))||uses[predicate.Results[0]]!=1||
        term.Kind!=IRBranch||term.UseResultSlots||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||term.Inputs[0]!=predicate.Results[0]||len(term.Targets)!=2{return fail("exact direct-cut nil predicate and branch")}
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    yes,no:=term.Targets[0],term.Targets[1]
    if !valid(yes)||!valid(no)||yes==no||yes==row.Block||no==row.Block{return fail("exact direct-cut early-return arms")}
    y,n:=f.Blocks[yes],f.Blocks[no]
    if len(y.Instrs)!=1||len(n.Instrs)!=0||n.Term.Kind!=IRJump||n.Term.UseResultSlots||n.Term.Span!=p.SpanNode(guard)||len(n.Term.Inputs)!=0||len(n.Term.Targets)!=1{return fail("exact direct-cut false continuation")}
    returned:=y.Instrs[0]
    if !plain(returned)||returned.Token!=token.ILLEGAL||returned.Op!=IRLoad||returned.Symbol!=0||returned.Type!=p.Symbols[errSlot].Type||returned.Span!=p.SpanNode(rid)||len(returned.Inputs)!=0||len(returned.Places)!=1||len(returned.Results)!=1||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,returned.Places[0],errSlot,p.SpanNode(rid))||!value(returned.Results[0],errorType,p.SpanNode(rid))||uses[returned.Results[0]]!=1||
        y.Term.Kind!=IRReturn||y.Term.UseResultSlots||y.Term.Span!=p.SpanNode(ret)||len(y.Term.Inputs)!=1||y.Term.Inputs[0]!=returned.Results[0]||len(y.Term.Targets)!=0{return fail("exact returned sampled direct-cut error")}
    join:=n.Term.Targets[0];if !valid(join)||join==yes||join==no||join==row.Block{return fail("exact direct-cut false join")}
    pred:=func(target,from IRBlockID)bool{count:=0;for _,candidate:=range f.Blocks[1:]{for _,to:=range candidate.Term.Targets{if to==target{if candidate.ID!=from{return false};count++}}};return count==1}
    nextSpan:=p.SpanNode(next);first:=f.Blocks[join].Term.Span;if len(f.Blocks[join].Instrs)!=0{first=f.Blocks[join].Instrs[0].Span}
    if first.File==0||first.File!=nextSpan.File||first.Start<nextSpan.Start||first.End>nextSpan.End||!pred(yes,row.Block)||!pred(no,row.Block)||!pred(join,no){return fail("exact direct-cut false lexical continuation/CFG")}
    // Complete original local error slot storage and reads.
    type location struct{block IRBlockID;at int}
    expected:=map[location]bool{{row.Block,row.Instruction+len(dst)}:true,{row.Block,storeAt}:true,{row.Block,at}:true,{yes,0}:true}
    places:=map[IRPlaceID]bool{errStore:true,load.Places[0]:true,returned.Places[0]:true}
    if len(places)!=3{return fail("distinct exact direct-cut error places")}
    for _,pl:=range f.Places[1:]{if pl.Symbol==errSlot&&(!places[pl.ID]||pl.Kind!=IRPlaceSymbol){return fail("complete direct-cut error place census")}}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        seen:=i.Symbol==errSlot
        for _,id:=range i.Places{if id==0||int(id)>=len(f.Places){return fail("actual error place")};seen=seen||f.Places[id].Symbol==errSlot}
        if seen&&!expected[location{block.ID,j}]{return fail("complete direct-cut error declaration/store/load census")}
    }}
    return typedIRFocusedRootCutIterationErrorGuard{CutSymbol:row.Symbol,CutBlock:row.Block,CutInstruction:row.Instruction,ErrorOrdinal:errOrdinal,ErrorValue:row.Results[errOrdinal],
        ErrorSlot:errSlot,ErrorStorePlace:errStore,ErrorStoreInstruction:storeAt,GuardValue:load.Results[0],GuardInstruction:at+1,ReturnValue:returned.Results[0],TrueBlock:yes,FalseBlock:no,JoinBlock:join},nil
}
