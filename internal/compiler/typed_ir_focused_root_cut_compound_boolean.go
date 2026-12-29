package compiler

// Bounded executable compound-guard root proof. It reuses the actual
// canonical bytes.Equal source/IR observation and the ordinary renderer.
// Only the checked direct scalar cut and root-local bool storage in the
// source arm are admitted; no arbitrary stock owner or layout is claimed.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)
type typedIRFocusedRootCutCompoundBooleanReceipt struct{
    Guard typedIRRootBooleanGuardRow `json:"guard"`
    Stock typedIRArchiveRootCutBytesEqualRow `json:"stock"`
    Local IRSymbolID `json:"local_symbol"`
    InitialBlock IRBlockID `json:"initial_block"`
    InitialStore int `json:"initial_store"`
    TrueStore int `json:"true_store"`
    ReturnBlock IRBlockID `json:"return_block"`
    CallerOwnsCutResults bool `json:"caller_owns_cut_results"`
    ProviderAuthority bool `json:"provider_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedRootCutCompoundBooleanProof struct{
    receipt typedIRFocusedRootCutCompoundBooleanReceipt
    source *typedIRArchiveRootCutBytesEqualSource
}
func typedIRFocusedRootCutCompoundBooleanCandidate(plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)bool{
    if plan==nil||local==nil||len(plan.bytesEqual)!=1||len(local.BytesEqualCalls)!=1||local.BytesEqualCalls[0].CompoundGuard==nil||
        local.BytesEqualCalls[0].ResultUse!="compound_nonterminal_guard"||len(plan.loops)!=0||len(plan.callbacks)!=0||len(plan.targets)!=2||len(local.Calls)!=1{return false}
    // The existing checked graph roster includes the canonical opaque
    // stock edge (nil source declaration) separately from the one
    // selected actual ordinary direct-cut declaration.
    var stock *types.Func
    for _,row:=range plan.bytesEqual{if row==nil||row.fn==nil{return false};stock=row.fn}
    target,found:=plan.targets[stock];if !found||target!=nil{return false}
    direct:=0
    for fn,target:=range plan.targets{if fn!=stock{if fn==nil||target==nil||target.origin!=fn{return false};direct++}}
    return direct==1
}
func typedIRFocusedRootCutCompoundBooleanRejoin(l *typedIRLoader,selectedRows []map[string]typedIRSelectedListPackage,
    entries map[string]*typedIRArchiveDiagnosticSourcePackage,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutCompoundBooleanProof,error){
    fail:=func(why string)(*typedIRFocusedRootCutCompoundBooleanProof,error){return nil,fmt.Errorf("unproved private compound boolean Rust fragment: %s",why)}
    if l==nil||len(selectedRows)!=1||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!typedIRFocusedRootCutCompoundBooleanCandidate(plan,local)||plan.root==nil||plan.root.owner==nil||
        plan.root.owner.Info==nil||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||len(f.Results)!=1||local.Fragment!=nil||
        len(plan.errorReads)+len(plan.sameOwnerErrorReads)+len(plan.readIndexes)+len(plan.scalarReads)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.metadata!=nil||
        typedIRArchiveRootCutSliceArgumentCount(plan)!=0{return fail("exact isolated checked compound boolean root")}
    sig,ok:=plan.root.origin.Type().(*types.Signature)
    if !ok||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("canonical unnamed boolean root return")}
    fresh,e:=typedIRArchiveRootCutBytesEqualSourceFor(l,selectedRows[0],entries,plan.root,plan.focus,sig,budget)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(fresh,plan.bytesEqual){return fail("exact reauthenticated canonical stock source")}
    exact,e:=plan.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
    if !reflect.DeepEqual(exact,local){return fail("exact independently verified compound boolean local frame")}
    var src *typedIRArchiveRootCutBytesEqualSource;for _,row:=range fresh{src=row}
    if src==nil||src.guard==nil||src.next==nil{return fail("exact source guard and continuation")}
    receipt,e:=typedIRFocusedRootCutCompoundBooleanFrame(p,b,f,plan.root.owner.Info,sig,src,plan,local,budget)
    if e!=nil{return nil,e}
    return &typedIRFocusedRootCutCompoundBooleanProof{receipt:receipt,source:src},nil
}
func typedIRFocusedRootCutCompoundBooleanFrame(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,sig *types.Signature,
    src *typedIRArchiveRootCutBytesEqualSource,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(typedIRFocusedRootCutCompoundBooleanReceipt,error){
    fail:=func(why string)(typedIRFocusedRootCutCompoundBooleanReceipt,error){return typedIRFocusedRootCutCompoundBooleanReceipt{},fmt.Errorf("unproved checked compound boolean local frame: %s",why)}
    if p==nil||b==nil||b.Program!=p||f==nil||f.Body==nil||info==nil||sig==nil||len(f.Results)!=1||sig.Results().Len()!=1||src==nil||src.guard==nil||src.guard.Body==nil||len(src.guard.Body.List)!=1||plan==nil||
        local==nil||len(local.BytesEqualCalls)!=1||local.BytesEqualCalls[0].CompoundGuard==nil||len(local.Calls)!=1||budget==nil||len(f.Body.List)!=3{return fail("exact bounded local boolean source frame")}
    row:=local.BytesEqualCalls[0];guard:=row.CompoundGuard
    init,ok:=f.Body.List[0].(*ast.AssignStmt);if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||f.Body.List[1]!=src.guard||f.Body.List[2]!=src.next{return fail("exact source ordered bool initialization and condition")}
    assign,ok:=src.guard.Body.List[0].(*ast.AssignStmt)
    if !ok||len(src.guard.Body.List)!=1||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("exact source scalar assignment in nonterminal true arm")}
    ret,ok:=src.next.(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("exact source direct bool continuation return")}
    a,ok:=init.Lhs[0].(*ast.Ident);if !ok{return fail("exact checked local initialization destination")}
    c,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail("exact checked local assignment destination")}
    d,ok:=ast.Unparen(ret.Results[0]).(*ast.Ident);if !ok{return fail("exact returned local sample")}
    obj,ok:=info.Defs[a].(*types.Var);if !ok||info.Uses[c]!=obj||info.Uses[d]!=obj||!types.Identical(obj.Type(),types.Typ[types.Bool]){return fail("exact single checked bool local identity")}
    tv,ok:=info.Types[ast.Unparen(init.Rhs[0])];if !ok||tv.Value==nil||!typedIRRootBooleanBool(tv.Type)||(tv.Value.ExactString()!="true"&&tv.Value.ExactString()!="false"){return fail("exact checked bool initial constant")}
    call,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    cutSource,found:=plan.calls[call]
    if !ok||!found||cutSource.target==nil||cutSource.call!=call||!types.Identical(info.TypeOf(call),types.Typ[types.Bool]){return fail("exact checked direct scalar cut result")}
    sid:=b.locals[f.Instance][obj]
    result:=f.Results[0];res:=sig.Results().At(0)
    if sid==0||int(sid)>=len(p.Symbols)||result==0||int(result)>=len(p.Symbols)||b.locals[f.Instance][res]!=result||p.Symbols[result].Object!=res||p.Symbols[result].Kind!=IRSymbolVar||
        p.Symbols[result].ID!=result||p.Symbols[result].Package!=f.Package||p.Symbols[result].Global||p.Symbols[result].External||p.Symbols[result].Type==0||int(p.Symbols[result].Type)>=len(p.Types)||!types.Identical(p.Types[p.Symbols[result].Type].Go,res.Type()){return fail("exact canonical checked root storage")}
    symbol:=p.Symbols[sid]
    if symbol.ID!=sid||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.Package!=f.Package||symbol.Global||symbol.External||symbol.Type==0||int(symbol.Type)>=len(p.Types)||!types.Identical(p.Types[symbol.Type].Go,obj.Type()){return fail("exact canonical bool local slot")}
    value:=func(id IRValueID,sp IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==sp&&f.Values[id].Type==symbol.Type}
    uses:=typedIRArchiveRootCutCallbackValueUses(f)
    slot:=func(id IRPlaceID,sp IRSpan)bool{return typedIRArchiveRootCutCallbackSlotPlace(p,f,id,sid,sp)}
    store:=func(op IRInstr,v IRValueID,stmt ast.Stmt,id ast.Expr)bool{return op.Op==IRStore&&typedIRRootBooleanPlain(op)&&op.Token==token.ILLEGAL&&op.Constant==nil&&op.Type==0&&
        op.Span==p.SpanNode(stmt)&&len(op.Inputs)==1&&op.Inputs[0]==v&&len(op.Results)==0&&len(op.Places)==1&&slot(op.Places[0],p.SpanNode(id))}
    var initial typedIRRootBooleanPoint;var declaration typedIRRootBooleanPoint;var initPlace IRPlaceID
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if op.Op!=IRDeclare||op.Symbol!=sid{continue}
        if declaration.block!=0||i==0||i+1>=len(block.Instrs)||op.Span!=p.SpanNode(init)||op.Type!=symbol.Type||len(op.Inputs)+len(op.Results)+len(op.Places)!=0||op.Token!=token.ILLEGAL||op.Constant!=nil{return fail("exact original local declaration")}
        plain:=op;plain.Symbol=0
        if !typedIRRootBooleanPlain(plain){return fail("exact original local declaration metadata")}
        k:=block.Instrs[i-1];st:=block.Instrs[i+1]
        if k.Op!=IRConst||!typedIRRootBooleanPlain(k)||k.Span!=p.SpanNode(init.Rhs[0])||k.Type!=symbol.Type||k.Token!=token.ILLEGAL||k.Constant==nil||
            k.Constant.Kind()!=tv.Value.Kind()||k.Constant.ExactString()!=tv.Value.ExactString()||len(k.Inputs)+len(k.Places)!=0||len(k.Results)!=1||!value(k.Results[0],k.Span)||uses[k.Results[0]]!=1||
            !store(st,k.Results[0],init,a){return fail("exact original canonical bool initializer store")}
        declaration=typedIRRootBooleanPoint{block.ID,i};initial=typedIRRootBooleanPoint{block.ID,i+1};initPlace=st.Places[0]
    }}
    if initial.block==0||initial.block!=f.Entry||declaration.index!=1||initial.index!=2||len(f.Blocks[f.Entry].Instrs)<=3{return fail("exact initial bool storage in actual root entry")}
    entryNext:=f.Blocks[f.Entry].Instrs[3].Span;conditionSpan:=p.SpanNode(src.guard.Cond)
    if entryNext.File!=conditionSpan.File||entryNext.Start<conditionSpan.Start||entryNext.End>conditionSpan.End{return fail("exact first condition operation follows original initializer")}
    cut:=local.Calls[0]
    if cut.Block!=guard.True||cut.Instruction<0||!validTypedIRRootBooleanBlock(f,guard.True)||cut.Instruction+2!=len(f.Blocks[guard.True].Instrs)||len(cut.Results)!=1{return fail("exact direct scalar cut in true arm")}
    body:=f.Blocks[guard.True];op:=body.Instrs[cut.Instruction];st:=body.Instrs[cut.Instruction+1];v:=cut.Results[0]
    if op.Op!=IRCall||op.Span!=p.SpanNode(call)||len(op.Results)!=1||op.Results[0]!=v||!value(v,op.Span)||uses[v]!=1||
        !store(st,v,assign,c){return fail("exact true arm scalar cut result to canonical bool local")}
    if !validTypedIRRootBooleanBlock(f,guard.Join){return fail("exact actual joined continuation")}
    exit:=f.Blocks[guard.Join];term:=exit.Term
    if len(exit.Instrs)!=1||term.Kind!=IRReturn||term.UseResultSlots||term.Span!=p.SpanNode(ret)||len(term.Targets)!=0||len(term.Inputs)!=1{return fail("exact joined scalar function return")}
    load:=exit.Instrs[0]
    if load.Op!=IRLoad||!typedIRRootBooleanPlain(load)||load.Token!=token.ILLEGAL||load.Constant!=nil||load.Type!=symbol.Type||load.Span!=p.SpanNode(d)||
        len(load.Inputs)!=0||len(load.Places)!=1||!slot(load.Places[0],load.Span)||len(load.Results)!=1||load.Results[0]!=term.Inputs[0]||!value(load.Results[0],load.Span)||uses[load.Results[0]]!=1{return fail("exact joined scalar local return sample")}
    // The independently sampled direct cut must own every instruction
    // before the exact true-arm final Store, not merely its output.
    // No hidden extra eager or unused operation may occupy this arm.
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{
        if v==0||int(v)>=len(f.Values)||points[v].block!=0{return fail("exact unique physical compound frame producer")}
        points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}
    }}}
    sampled:=map[int]bool{cut.Instruction:true,cut.Instruction+1:true};seen:=map[IRValueID]bool{}
    var own func(IRValueID,int)bool
    own=func(id IRValueID,depth int)bool{
        if depth>16||id==0||int(id)>=len(f.Values)||seen[id]||uses[id]!=1{return false}
        pt,ok:=points[id];if !ok||pt.block!=guard.True||pt.index<0||pt.index>=cut.Instruction||sampled[pt.index]||len(pt.op.Results)!=1||pt.op.Results[0]!=id{return false}
        sampled[pt.index]=true;seen[id]=true
        switch pt.op.Op{
        case IRMethodRef,IRLoad,IRConst,IRConvert,IRBinary:
        default:return false
        }
        if pt.op.Callee!=0{return false}
        for _,place:=range pt.op.Places{
            if place==0||int(place)>=len(f.Places){return false};pl:=f.Places[place]
            if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
        }
        for _,child:=range pt.op.Inputs{if !own(child,depth+1){return false}}
        return true
    }
    if op.Callee!=0&&!own(op.Callee,0){return fail("exact true arm direct cut callee evaluation")}
    for _,id:=range op.Inputs{if !own(id,0){return fail("exact true arm direct cut argument evaluation")}}
    if len(sampled)!=len(body.Instrs){return fail("complete exact true arm cut evaluation operation census")}
    // All three lexical groups and exact guard proof were rejoined.
    // Check canonical local's complete operation/place census and the
    // initialization ordering relative to every reached condition op.
    expected:=map[typedIRRootBooleanPoint]bool{declaration:true,initial:true,{guard.True,cut.Instruction+1}:true,{guard.Join,0}:true}
    expectedPlaces:=map[IRPlaceID]bool{initPlace:true,st.Places[0]:true,load.Places[0]:true}
    if len(expectedPlaces)!=3{return fail("distinct bool local sampled storage sites")}
    logicalSlots:=map[IRSymbolID]bool{};logicalZeros:=map[typedIRRootBooleanPoint]bool{}
    for _,logical:=range guard.Logical{
        if logical.Slot==0||logicalSlots[logical.Slot]||!validTypedIRRootBooleanBlock(f,logical.Head)||len(f.Blocks[logical.Head].Instrs)<3{return fail("exact independently proved logical storage roster")}
        logicalSlots[logical.Slot]=true;logicalZeros[typedIRRootBooleanPoint{logical.Head,len(f.Blocks[logical.Head].Instrs)-2}]=true
    }
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        pt:=typedIRRootBooleanPoint{block.ID,i};touch:=op.Symbol==sid
        switch op.Op{
        case IRDeclare:
            if op.Symbol!=sid&&!logicalSlots[op.Symbol]{return fail("no hidden local or formal declaration")}
        case IRStore:
            if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail("actual bounded scalar storage destination")}
            pl:=f.Places[op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=sid&&!logicalSlots[pl.Symbol]{return fail("no hidden local or formal store")}
        case IRZero:
            if !logicalZeros[pt]{return fail("no hidden zero operation")}
        }
        sp:=op.Span;gs:=p.SpanNode(src.guard.Cond)
        inCond:=sp.File==gs.File&&sp.Start>=gs.Start&&sp.End<=gs.End
        if !inCond&&!(block.ID==initial.block&&i<=initial.index)&&block.ID!=guard.True&&block.ID!=guard.Join{return fail("complete exact compound root operation group census")}
        for _,pl:=range op.Places{if pl==0||int(pl)>=len(f.Places){return fail("actual physical place")};if f.Places[pl].Symbol==sid{if !expectedPlaces[pl]{return fail("complete bool local place census")};touch=true}}
        if touch&&!expected[pt]{return fail("complete exact bool local operation census")}
        if sp.File==gs.File&&sp.Start>=gs.Start&&sp.End<=gs.End&&
            !typedIRRootObservationProducerDominates(f,typedIRArchiveRootCutProducer{block:initial.block,index:initial.index,op:f.Blocks[initial.block].Instrs[initial.index]},block.ID,i){return fail("original initializer store precedes every condition sample")}
    }}
    for _,pl:=range f.Places[1:]{if pl.Symbol==sid&&!expectedPlaces[pl.ID]{return fail("complete bool local place inverse census")}}
    if e:=budget.spendReceipt(10,"compound_boolean_local_frame");e!=nil{return typedIRFocusedRootCutCompoundBooleanReceipt{},e}
    return typedIRFocusedRootCutCompoundBooleanReceipt{Guard:*guard,Stock:row,Local:sid,InitialBlock:initial.block,InitialStore:initial.index,
        TrueStore:cut.Instruction+1,ReturnBlock:guard.Join,CallerOwnsCutResults:true},nil
}
func validTypedIRRootBooleanBlock(f *IRFunction,id IRBlockID)bool{return f!=nil&&id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
