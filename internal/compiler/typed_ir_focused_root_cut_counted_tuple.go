package compiler

// Generic bounded counted-loop tuple return proof. The existing ordinary
// typed Rust renderer owns execution; this joins the exact checked
// root source, canonical result slots and actual physical returned
// scalar/boolean/error values. No application identity or arbitrary
// error/interface operations are admitted.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRFocusedRootCutCountedTupleReturn struct{
    Block IRBlockID `json:"block"`
    Source typedIRArchiveLocalIRSpan `json:"source_span"`
    Values []IRValueID `json:"values"`
    ErrorKind string `json:"error_kind"`
    CutSymbol IRSymbolID `json:"cut_symbol,omitempty"`
    CutInstruction int `json:"cut_instruction,omitempty"`
}
type typedIRFocusedRootCutCountedTupleReceipt struct{
    Loops []typedIRArchiveRootCutLoopRow `json:"loops"`
    SameOwnerErrorReads []typedIRArchiveRootCutErrorReadRow `json:"same_owner_error_reads"`
    Returns []typedIRFocusedRootCutCountedTupleReturn `json:"returns"`
    CallerOwnsLiveErrors bool `json:"caller_owns_live_errors"`
    CallerOwnsCutResults bool `json:"caller_owns_cut_results"`
    ProviderAuthority bool `json:"provider_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedRootCutCountedTupleProof struct{
    receipt typedIRFocusedRootCutCountedTupleReceipt
    produces map[typedIRFocusedRootCutSite]IRValueID
    returns map[IRBlockID]IRValueID
}
func typedIRFocusedRootCutCountedTupleSignature(sig *types.Signature)bool{
    if sig==nil||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Results().Len()!=3{return false}
    want:=[]types.Type{types.Typ[types.Uint16],types.Typ[types.Bool],types.Universe.Lookup("error").Type()}
    for j,t:=range want{if sig.Results().At(j).Name()!=""||!types.Identical(sig.Results().At(j).Type(),t){return false}}
    return true
}
func typedIRFocusedRootCutCountedTupleCandidate(plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)bool{
    if plan==nil||local==nil||len(plan.loops)!=1||len(local.Loops)!=1||len(plan.callbacks)!=0||len(local.CallbackCalls)!=0||len(plan.sameOwnerErrorReads)==0||len(local.SameOwnerErrorReads)==0{return false}
    for _,row:=range plan.loops{if row.kind!="unsigned_count_tuple"{return false}}
    return local.Loops[0].Kind=="unsigned_count_tuple"
}
func typedIRFocusedRootCutCountedTupleRejoin(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutCountedTupleProof,error){
    fail:=func(why string)(*typedIRFocusedRootCutCountedTupleProof,error){return nil,fmt.Errorf("unproved checked private counted tuple emission: %s",why)}
    if l==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!typedIRFocusedRootCutCountedTupleCandidate(plan,local)||plan.root==nil||plan.root.owner==nil||
        plan.root.owner.Info==nil||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||len(f.Results)!=3||local.Fragment!=nil||
        len(plan.bytesEqual)!=0||len(plan.errorReads)!=0||len(plan.readIndexes)!=0||len(plan.scalarReads)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.metadata!=nil{
        return fail("exact isolated counted tuple root")
    }
    sig,ok:=plan.root.origin.Type().(*types.Signature)
    if !ok||!typedIRFocusedRootCutCountedTupleSignature(sig){return fail("exact canonical unnamed counted tuple result signature")}
    info:=plan.root.owner.Info;parents:=typedIRArchiveRootCutParents(f.Decl.Body)
    fresh,e:=typedIRArchiveRootCutLoopSources(f.Decl,info)
    if e!=nil||!reflect.DeepEqual(fresh,plan.loops){return fail("fresh exact counted tuple loop source")}
    cached:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{}
    for expr,old:=range plan.sameOwnerErrorReads{
        now,e:=typedIRArchiveRootCutSameOwnerErrorSourceFor(l,entries,physical,plan.root,expr,parents,budget,cached)
        if e!=nil||now!=old{return fail("fresh exact live same-owner error declaration")}
    }
    exact,e:=plan.verifiedIR(p,b,f,budget)
    if e!=nil{return nil,e}
    if exact==nil||!reflect.DeepEqual(exact,local){return fail("exact freshly verified ordinary counted tuple frame")}
    return typedIRFocusedRootCutCountedTupleReturns(p,b,f,info,sig,plan,local,budget)
}

// The physical return proof is independently reusable for copied
// ordinary-verifier-valid return operand contradictions.
func typedIRFocusedRootCutCountedTupleReturns(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    sig *types.Signature,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutCountedTupleProof,error){
    fail:=func(why string)(*typedIRFocusedRootCutCountedTupleProof,error){return nil,fmt.Errorf("unproved physical counted tuple return: %s",why)}
    if p==nil||b==nil||b.Program!=p||f==nil||f.Decl==nil||f.Body==nil||info==nil||!typedIRFocusedRootCutCountedTupleSignature(sig)||
        len(f.Results)!=3||plan==nil||local==nil||budget==nil{return fail("exact checked counted tuple return frame")}
    errorType:=types.Universe.Lookup("error").Type()
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,t)}
    val:=func(id IRValueID,t types.Type,sp IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==sp&&same(f.Values[id].Type,t)}
    valueType:=func(id IRValueID,t types.Type)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&same(f.Values[id].Type,t)}
    for j,id:=range f.Results{
        if id==0||int(id)>=len(p.Symbols){return fail("actual canonical counted tuple result slot")}
        row:=p.Symbols[id];obj:=sig.Results().At(j)
        if b.locals[f.Instance][obj]!=id||row.ID!=id||row.Object!=obj||row.Kind!=IRSymbolVar||row.Package!=f.Package||row.Global||row.External||!same(row.Type,obj.Type()){return fail("exact checked unnamed result slot")}
    }
    uses:=typedIRArchiveRootCutCallbackValueUses(f)
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{
        if id==0||int(id)>=len(f.Values)||points[id].block!=0{return fail("exact unique counted tuple producers")}
        points[id]=typedIRArchiveRootCutProducer{block:block.ID,index:j,op:op}
    }}}
    q:=&typedIRFocusedRootCutCountedTupleProof{produces:map[typedIRFocusedRootCutSite]IRValueID{},returns:map[IRBlockID]IRValueID{},
        receipt:typedIRFocusedRootCutCountedTupleReceipt{Loops:local.Loops,SameOwnerErrorReads:local.SameOwnerErrorReads,Returns:[]typedIRFocusedRootCutCountedTupleReturn{},
            CallerOwnsLiveErrors:true,CallerOwnsCutResults:true}}
    parents:=typedIRArchiveRootCutParents(f.Body)
    retSources:=map[IRSpan]*ast.ReturnStmt{}
    ast.Inspect(f.Body,func(n ast.Node)bool{if ret,ok:=n.(*ast.ReturnStmt);ok{retSources[p.SpanNode(ret)]=ret};return true})
    sourceCalls:=map[IRSpan]*ast.CallExpr{}
    for call,src:=range plan.calls{if src.target!=nil{sourceCalls[p.SpanNode(call)]=call}}
    reads:=map[IRValueID]typedIRArchiveRootCutErrorReadRow{}
    for _,row:=range local.SameOwnerErrorReads{if reads[row.Value].Value!=0{return fail("exact unique live same-owner error value")};reads[row.Value]=row}
    cuts:=map[typedIRFocusedRootCutSite]typedIRArchiveRootCutIRCallRow{}
    for _,row:=range local.Calls{site:=typedIRFocusedRootCutSite{row.Block,row.Instruction};if cuts[site].Block!=0{return fail("exact unique direct cut row")};cuts[site]=row}
    plain:=func(op IRInstr)bool{return typedIRArchiveRootCutCallbackNeutralMetadata(op)&&op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Receiver==0&&
        op.Token==token.ILLEGAL&&op.Constant==nil&&op.BoundMask==0&&!op.Spread&&!op.Ellipsis&&len(op.FieldPath)==0}
    // Source-specific scalar argument proof is reused, then all physical
    // lexical reads are joined to exact canonical b.locals, not merely
    // another verifier-valid slot with the same checked source object.
    unique:=map[IRValueID]bool{}
    var canonical func(ast.Expr,IRValueID,int)bool
    canonical=func(expr ast.Expr,id IRValueID,depth int)bool{
        if depth>16||expr==nil||id==0||int(id)>=len(f.Values)||unique[id]||uses[id]!=1{return false}
        pt,ok:=points[id];if !ok{return false}
        unique[id]=true;op:=pt.op;x:=ast.Unparen(expr)
        if f.Values[id].Type==0||int(f.Values[id].Type)>=len(p.Types){return false}
        actual:=p.Types[f.Values[id].Type].Go;want:=info.TypeOf(x)
        if actual==nil||want==nil{return false}
        if !types.Identical(actual,want){
            return op.Op==IRConvert&&len(op.Inputs)==1&&canonical(x,op.Inputs[0],depth+1)
        }
        switch n:=x.(type){
        case *ast.Ident:
            if obj,ok:=info.Uses[n].(*types.Var);ok{
                sid:=b.locals[f.Instance][obj]
                if sid==0||int(sid)>=len(p.Symbols)||len(op.Places)!=1||!typedIRArchiveRootCutCallbackSlotPlace(p,f,op.Places[0],sid,p.SpanNode(n)){return false}
            }
        case *ast.CallExpr:
            if len(op.Inputs)!=1||len(n.Args)!=1||!canonical(n.Args[0],op.Inputs[0],depth+1){return false}
        case *ast.BinaryExpr:
            if len(op.Inputs)!=2||!canonical(n.X,op.Inputs[0],depth+1)||!canonical(n.Y,op.Inputs[1],depth+1){return false}
        }
        return true
    }
    integer:=func(expr ast.Expr,id IRValueID,block IRBlockID,after,before int)(int,bool){
        next,e:=typedIRArchiveRootCutArgument(p,f,info,expr,id,points,nil,block,after,before)
        if e!=nil||!canonical(expr,id,0){return -1,false};return next,true
    }
    boolValue:=func(expr ast.Expr,id IRValueID,block IRBlockID,after,before int,want types.Type)(int,bool){
        x:=ast.Unparen(expr);pt,ok:=points[id]
        if !ok||pt.block!=block||pt.index<=after||pt.index>=before||!valueType(id,want)||uses[id]!=1||unique[id]{return -1,false}
        sp:=p.SpanNode(x);op:=pt.op
        if cmp,ok:=x.(*ast.BinaryExpr);ok{
            switch cmp.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return -1,false}
            if op.Op!=IRBinary||op.Token!=cmp.Op||op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Constant!=nil||!typedIRArchiveRootCutCallbackNeutralMetadata(op)||
                op.Span!=sp||f.Values[id].Span!=sp||op.Type!=f.Values[id].Type||len(op.Inputs)!=2||len(op.Results)!=1||op.Results[0]!=id||len(op.Places)!=0||
                !typedIRArchiveRootCutInteger(info.TypeOf(cmp.X))||!typedIRArchiveRootCutInteger(info.TypeOf(cmp.Y)){return -1,false}
            a,ok:=integer(cmp.X,op.Inputs[0],block,after,pt.index);if !ok{return -1,false}
            if _,ok=integer(cmp.Y,op.Inputs[1],block,a,pt.index);!ok{return -1,false}
            unique[id]=true;return pt.index,true
        }
        // Canonical bool identifier or constant via the exact existing
        // ordinary sampled argument proof.
        return integer(expr,id,block,after,before)
    }
    // The bounded scalar sample cut must be assigned to its exact
    // checked local once, before any tested or returned sample. A
    // canonical later Load is insufficient if its original initializer
    // could be substituted with another same-typed SSA value.
    if len(sourceCalls)!=2||len(cuts)!=2{return fail("exact one scalar sample and one direct tuple fallback call")}
    var sampleSlot IRSymbolID
    var sampleStore typedIRFocusedRootCutSite
    var sampleDeclare typedIRFocusedRootCutSite
    var samplePlace IRPlaceID
    for site,c:=range cuts{
        if len(c.Results)==3{continue}
        if len(c.Results)!=1||sampleSlot!=0||site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index+2>=len(f.Blocks[site.block].Instrs){return fail("exact single scalar cut sample")}
        block:=f.Blocks[site.block];op:=block.Instrs[site.index]
        call:=sourceCalls[op.Span];assign,ok:=parents[call].(*ast.AssignStmt)
        if call==nil||!ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1||assign.Rhs[0]!=call||op.Op!=IRCall||len(op.Results)!=1||op.Results[0]!=c.Results[0]||!valueType(c.Results[0],types.Typ[types.Uint64])||uses[c.Results[0]]!=1{return fail("exact checked scalar cut short declaration result")}
        ident,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail("exact scalar sample lexical destination")}
        obj,ok:=info.Defs[ident].(*types.Var);if !ok||obj.Pkg()==nil||obj.IsField()||obj.Parent()==obj.Pkg().Scope()||!types.Identical(obj.Type(),types.Typ[types.Uint64]){return fail("exact checked scalar sample object")}
        sid:=b.locals[f.Instance][obj]
        if sid==0||int(sid)>=len(p.Symbols){return fail("actual scalar sample local slot")}
        sym:=p.Symbols[sid];if sym.ID!=sid||sym.Kind!=IRSymbolVar||sym.Object!=obj||sym.Package!=f.Package||sym.Global||sym.External||!same(sym.Type,obj.Type()){return fail("exact canonical scalar sample local slot")}
        decl,st:=block.Instrs[site.index+1],block.Instrs[site.index+2]
        span:=p.SpanNode(assign)
        if decl.Op!=IRDeclare||decl.Symbol!=sid||decl.Span!=span||decl.Type!=sym.Type||decl.Callee!=0||decl.Instance!=0||decl.Receiver!=0||decl.Token!=token.ILLEGAL||decl.Constant!=nil||decl.BoundMask!=0||decl.Spread||decl.Ellipsis||len(decl.FieldPath)!=0||len(decl.Inputs)+len(decl.Results)+len(decl.Places)!=0||!typedIRArchiveRootCutCallbackNeutralMetadata(decl)||
            st.Op!=IRStore||st.Span!=span||st.Type!=0||!plain(st)||len(st.Inputs)!=1||st.Inputs[0]!=c.Results[0]||len(st.Results)!=0||len(st.Places)!=1||!typedIRArchiveRootCutCallbackSlotPlace(p,f,st.Places[0],sid,p.SpanNode(ident)){return fail("exact scalar sample initializer declaration and store")}
        sampleSlot=sid;sampleDeclare=typedIRFocusedRootCutSite{site.block,site.index+1};sampleStore=typedIRFocusedRootCutSite{site.block,site.index+2};samplePlace=st.Places[0]
    }
    if sampleSlot==0{return fail("complete actual scalar sample cut")}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        site:=typedIRFocusedRootCutSite{block.ID,i}
        if op.Symbol==sampleSlot&&site!=sampleDeclare{return fail("complete scalar sample declaration census")}
        for _,pl:=range op.Places{
            if pl==0||int(pl)>=len(f.Places){return fail("actual scalar sample place")}
            if f.Places[pl].Symbol==sampleSlot{
                if op.Op!=IRLoad&&(site!=sampleStore||pl!=samplePlace)||op.Op==IRLoad&&len(op.Results)!=1{return fail("complete scalar sample write census")}
                if op.Op==IRLoad&&!typedIRRootObservationProducerDominates(f,typedIRArchiveRootCutProducer{block:sampleStore.block,index:sampleStore.index,op:f.Blocks[sampleStore.block].Instrs[sampleStore.index]},block.ID,i){return fail("exact scalar sample store dominates every load")}
            }
        }
    }}
    // Independently bind every other branch to its actual source guard.
    // The loop proof owns the induction/guarded break and post-loop flag;
    // only direct single-return comparison guards remain in this mode.
    loops,e:=typedIRArchiveRootCutLoopSources(f.Decl,info);if e!=nil||len(loops)!=1||len(local.Loops)!=1{return fail("exact checked counted tuple guarded source")}
    loop:=local.Loops[0];var src *typedIRArchiveRootCutLoopSource;for _,x:=range loops{src=x}
    if src==nil||src.breakGuard==nil{return fail("exact counted tuple guard source")}
    pred:=map[IRBlockID][]IRBlockID{}
    for _,block:=range f.Blocks[1:]{for _,target:=range block.Term.Targets{pred[target]=append(pred[target],block.ID)}}
    validBlock:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    onePred:=func(id,from IRBlockID)bool{return len(pred[id])==1&&pred[id][0]==from}
    guards:=map[IRSpan]*ast.IfStmt{};guardBad:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        x,ok:=n.(*ast.IfStmt);if !ok{return true}
        if x==src.breakGuard{return true}
        for br:=range src.breaks{if parents[parents[br]]==x{return true}}
        for br:=range src.continues{if parents[parents[br]]==x{return true}}
        if x.Init!=nil||x.Else!=nil||len(x.Body.List)!=1{guardBad=true;return false}
        if _,ok:=x.Body.List[0].(*ast.ReturnStmt);!ok{guardBad=true;return false}
        if _,ok:=ast.Unparen(x.Cond).(*ast.BinaryExpr);!ok{guardBad=true;return false}
        if _,ok:=parents[x].(*ast.BlockStmt);!ok{guardBad=true;return false}
        if guards[p.SpanNode(x)]!=nil{guardBad=true;return false};guards[p.SpanNode(x)]=x;return true
    })
    if guardBad{return fail("only exact directly returning scalar comparison guards")}
    seenGuard:=map[IRSpan]bool{}
    for _,block:=range f.Blocks[1:]{
        term:=block.Term;if term.Kind!=IRBranch{continue}
        if block.ID==loop.Header||block.ID==loop.Exit{continue}
        sealed:=false
        for _,arm:=range append(append([]IRBlockID{},loop.BreakBlocks...),loop.ContinueBlocks...){if len(term.Targets)==2&&term.Targets[0]==arm{sealed=true;break}}
        if sealed{continue}
        x:=guards[term.Span]
        if x==nil||seenGuard[term.Span]||term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{return fail("complete exact counted tuple scalar guard branch roster")}
        want:=info.TypeOf(x.Cond);if want==nil||(!types.Identical(want,types.Typ[types.Bool])&&!types.Identical(want,types.Typ[types.UntypedBool])){return fail("exact checked bool guard type")}
        v:=term.Inputs[0];last,ok:=boolValue(x.Cond,v,block.ID,-1,len(block.Instrs),want)
        if !ok||last!=len(block.Instrs)-1{return fail("exact scalar guard operator and sampled operands")}
        yes,no:=term.Targets[0],term.Targets[1]
        if !validBlock(yes)||!validBlock(no)||!onePred(yes,block.ID)||!onePred(no,block.ID)||f.Blocks[yes].Term.Kind!=IRReturn||f.Blocks[yes].Term.Span!=p.SpanNode(x.Body.List[0]){return fail("exact counted tuple true return arm")}
        noBlock:=f.Blocks[no]
        if len(noBlock.Instrs)!=0||noBlock.Term.Kind!=IRJump||noBlock.Term.UseResultSlots||noBlock.Term.Span!=term.Span||len(noBlock.Term.Targets)!=1||len(noBlock.Term.Inputs)!=0{return fail("exact counted tuple false continuation")}
        join:=noBlock.Term.Targets[0];if !validBlock(join)||!onePred(join,no){return fail("exact counted tuple false join predecessor")}
        parent:=parents[x].(*ast.BlockStmt);var next ast.Stmt
        for j,y:=range parent.List{if y==x&&j+1<len(parent.List){next=parent.List[j+1]}}
        target:=f.Blocks[join];first:=target.Term.Span;if len(target.Instrs)>0{first=target.Instrs[0].Span}
        if next==nil{
            if parent!=src.body||join!=loop.NaturalTail||target.Term.Kind!=IRJump||len(target.Term.Targets)!=1||target.Term.Targets[0]!=loop.Latch{return fail("exact terminal loop guard continuation")}
        }else if sp:=p.SpanNode(next);first.File!=sp.File||first.Start<sp.Start||first.End>sp.End{return fail("exact lexical counted tuple guard continuation")}
        seenGuard[term.Span]=true
    }
    if len(seenGuard)!=len(guards){return fail("complete exact source counted tuple scalar guard census")}
    seenRet:=map[IRSpan]bool{};seenReads:=map[IRValueID]bool{};seenFallback:=map[typedIRFocusedRootCutSite]bool{}
    for _,block:=range f.Blocks[1:]{
        term:=block.Term;if term.Kind!=IRReturn{continue}
        ret:=retSources[term.Span]
        if ret==nil||seenRet[term.Span]||term.UseResultSlots||len(term.Inputs)!=3||len(term.Targets)!=0{return fail("exact source counted tuple return")}
        seenRet[term.Span]=true
        for j,id:=range term.Inputs{if !valueType(id,sig.Results().At(j).Type())||uses[id]!=1{return fail("exact returned tuple value type and sole use")}}
        v:=term.Inputs[2];pt,ok:=points[v]
        if !ok||pt.block!=block.ID||pt.index!=len(block.Instrs)-1||q.returns[block.ID]!=0{return fail("exact final canonical error return producer")}
        site:=typedIRFocusedRootCutSite{block.ID,pt.index}
        row:=typedIRFocusedRootCutCountedTupleReturn{Block:block.ID,Source:typedIRArchiveLocalIRSpan{Known:true,Start:term.Span.Start,End:term.Span.End},Values:append([]IRValueID{},term.Inputs...)}
        switch len(ret.Results){
        case 3:
            // Result expressions are evaluated in the source order.
            first,ok:=integer(ret.Results[0],term.Inputs[0],block.ID,-1,pt.index)
            if !ok{return fail("exact original scalar returned operand")}
            if _,ok=boolValue(ret.Results[1],term.Inputs[1],block.ID,first,pt.index,types.Typ[types.Bool]);!ok{return fail("exact original boolean returned operand/order")}
            id,ok:=ast.Unparen(ret.Results[2]).(*ast.Ident)
            if !ok{return fail("exact direct error return source")}
            if info.Uses[id]==types.Universe.Lookup("nil"){
                op:=pt.op;sp:=p.SpanNode(id)
                if op.Op!=IRZero||!plain(op)||op.Type!=f.Values[v].Type||op.Span!=sp||!val(v,errorType,sp)||len(op.Inputs)+len(op.Places)!=0||len(op.Results)!=1||op.Results[0]!=v{return fail("exact canonical nil tuple return")}
                row.ErrorKind="canonical_nil"
            }else{
                r:=reads[v];if r.Value==0||seenReads[v]||r.Block!=block.ID||r.Instruction!=pt.index||pt.op.Op!=IRLoad||pt.op.Span!=p.SpanNode(id)||
                    parents[id]!=ret||!val(v,errorType,p.SpanNode(id)){return fail("exact live same-owner returned error tuple ordinal")}
                seenReads[v]=true;row.ErrorKind="caller_owned_live_error"
            }
        case 1:
            // Original return expands one ordinary direct checked cut
            // tuple in declaration order. No result reconstruction.
            call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr);c:=cuts[site]
            if !ok||sourceCalls[pt.op.Span]!=call||c.Symbol==0||seenFallback[site]||pt.op.Op!=IRCall||len(c.Results)!=3||len(pt.op.Results)!=3||
                !reflect.DeepEqual(c.Results,term.Inputs)||!reflect.DeepEqual(pt.op.Results,term.Inputs)||pt.op.Span!=p.SpanNode(call){return fail("exact expanded direct cut tuple return order")}
            if c.Symbol==0||int(c.Symbol)>=len(p.Symbols){return fail("exact direct tuple cut symbol")}
            fn,ok:=p.Symbols[c.Symbol].Object.(*types.Func);if !ok{return fail("exact direct tuple cut function")}
            ts,ok:=fn.Type().(*types.Signature);if !ok||ts.Results().Len()!=3{return fail("exact checked expanded cut signature")}
            for j:=0;j<3;j++{if !types.Identical(ts.Results().At(j).Type(),sig.Results().At(j).Type()){return fail("exact expanded cut returned ordinal types")}}
            seenFallback[site]=true;row.ErrorKind="caller_owned_direct_tuple_cut";row.CutSymbol=c.Symbol;row.CutInstruction=c.Instruction
        default:return fail("only exact explicit tuple or expanded direct cut return")
        }
        if q.produces[site]!=0{return fail("unique returned error producer")}
        q.produces[site]=v;q.returns[block.ID]=v;q.receipt.Returns=append(q.receipt.Returns,row)
    }
    if len(seenRet)!=len(retSources)||len(seenReads)!=len(reads)||len(seenFallback)!=1{return fail("complete source tuple returns and live/cut error census")}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        site:=typedIRFocusedRootCutSite{block.ID,j};found:=IRValueID(0)
        for _,id:=range op.Inputs{if valueType(id,errorType){return fail("no counted tuple error-valued operation input")}}
        for _,id:=range op.Results{if valueType(id,errorType){if found!=0{return fail("one exact returned error producer per site")};found=id}}
        if found!=q.produces[site]{return fail("complete physical canonical error source census")}
    }}
    if e:=budget.spendReceipt(len(q.receipt.Returns)*8+len(seenReads)*4,"checked_counted_tuple_returns");e!=nil{return nil,e}
    return q,nil
}
