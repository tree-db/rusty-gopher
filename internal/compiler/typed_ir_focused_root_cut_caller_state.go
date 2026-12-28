package compiler

import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "slices"
)

// Explicit private method caller-state receipt. No ordinary startup,
// global storage, crypto, or provider implementation is admitted.
type typedIRFocusedRootCutCallerErrorBinding struct{
    CutSymbol IRSymbolID `json:"cut_symbol"`
    CutBlock IRBlockID `json:"cut_block"`
    CutInstruction int `json:"cut_instruction"`
    CutValue IRValueID `json:"cut_error_value"`
    StoreInstruction int `json:"cut_error_store"`
    StorePlace IRPlaceID `json:"cut_error_store_place"`
    GuardLoadInstruction int `json:"guard_load"`
    GuardLoadPlace IRPlaceID `json:"guard_load_place"`
    GuardValue IRValueID `json:"guard_error_value"`
    GuardInstruction int `json:"guard_predicate"`
    GuardPredicate IRValueID `json:"guard_predicate_value"`
    ReturnBlock IRBlockID `json:"return_block"`
    ReturnLoadInstruction int `json:"return_load"`
    ReturnLoadPlace IRPlaceID `json:"return_load_place"`
    ReturnValue IRValueID `json:"return_error_value"`
    resultSymbol IRSymbolID
    assign *ast.AssignStmt
    guard *ast.BinaryExpr
    returned *ast.Ident
    allowed map[*ast.Ident]bool
    outer *ast.IfStmt
    outerBlock IRBlockID
    continuationBlock IRBlockID
    continuationSource ast.Stmt
}
type typedIRFocusedRootCutScalarABI struct{
    Declaration typedIRRootCutImportedScalarReceipt `json:"declaration_and_first_read"`
    Symbol IRSymbolID `json:"symbol"`
    RustName string `json:"rust_name"`
    Result typedIRFocusedMethodFragmentABI `json:"result"`
    Calls int `json:"calls"`
    NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
}
type typedIRFocusedRootCutOpaqueNilPointer struct{
    Field typedIRArchiveRootCutFieldRow `json:"field"`
    Type IRTypeID `json:"pointer_type_id"`
    Pointee IRTypeID `json:"opaque_pointee_type_id"`
    Value IRValueID `json:"value"`
    Block IRBlockID `json:"block"`
    Load int `json:"load"`
    Predicate int `json:"predicate"`
}
type typedIRFocusedRootCutCallerStateProof struct{
    Error *typedIRFocusedRootCutCallerErrorBinding `json:"caller_cut_error"`
    Scalars []typedIRFocusedRootCutScalarABI `json:"scalar_read_cuts"`
    ScalarSites []typedIRRootCutImportedScalarReceipt `json:"scalar_read_sites"`
    OpaquePointers []typedIRFocusedRootCutOpaqueNilPointer `json:"opaque_nil_pointers"`
    SliceWrites int `json:"checked_slice_descriptor_writes"`
    NamedLengthReads []typedIRFocusedRootCutNamedLengthRead `json:"named_length_reads,omitempty"`
}
func typedIRFocusedRootCutWholeSymbol(p *IRProgram,f *IRFunction,id IRPlaceID,symbol IRSymbolID)bool{
    if id==0||int(id)>=len(f.Places)||symbol==0||int(symbol)>=len(p.Symbols){return false}
    pl:=f.Places[id]
    return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Type==p.Symbols[symbol].Type&&
        pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
}
func typedIRFocusedRootCutCallerSourceBinding(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,
    local *typedIRArchiveRootCutIRReport)(*typedIRFocusedRootCutCallerErrorBinding,error){
    fail:=func(reason string)(*typedIRFocusedRootCutCallerErrorBinding,error){return nil,fmt.Errorf("unproved private caller cut error identity: %s",reason)}
    if p==nil||f==nil||plan==nil||plan.root==nil||plan.root.owner==nil||plan.root.owner.Info==nil||local==nil||len(f.Results)==0||
        len(local.ErrorReads)!=0||f.Body==nil||len(f.Blocks)>128||len(f.Values)>1024||len(f.Places)>1024||len(local.Calls)>128{return fail("exact checked named-result caller state")}
    work:=0;for _,block:=range f.Blocks[1:]{work+=len(block.Instrs);if work>1024{return fail("bounded actual caller state")}}
    sig,ok:=plan.root.origin.Type().(*types.Signature);if !ok||sig.Results().Len()!=len(f.Results){return fail("exact checked named result signature")}
    last:=len(f.Results)-1;object:=sig.Results().At(last);symbol:=f.Results[last]
    if object.Name()==""||!types.Identical(object.Type(),types.Universe.Lookup("error").Type())||symbol==0||int(symbol)>=len(p.Symbols)||
        p.Symbols[symbol].Object!=object{return fail("exact final named canonical error slot")}
    info:=plan.root.owner.Info;parents:=typedIRArchiveRootCutParents(f.Body)
    result:=&typedIRFocusedRootCutCallerErrorBinding{resultSymbol:symbol,allowed:map[*ast.Ident]bool{}}
    var call *ast.CallExpr;var guardIf *ast.IfStmt;var returnStmt *ast.ReturnStmt
    var assignID,guardID *ast.Ident
    problem:=false
    sourceNodes:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n!=nil{sourceNodes++};if sourceNodes>8192{problem=true}
        if problem{return false}
        id,ok:=n.(*ast.Ident);if !ok||info.Uses[id]!=object{return true}
        if result.allowed[id]{problem=true;return false}
        switch parent:=parents[id].(type){
        case *ast.AssignStmt:
            if result.assign!=nil||parent.Tok!=token.ASSIGN||len(parent.Lhs)<1||len(parent.Rhs)!=1||parent.Lhs[len(parent.Lhs)-1]!=id{problem=true;return false}
            x,ok:=ast.Unparen(parent.Rhs[0]).(*ast.CallExpr);row:=plan.calls[x]
            if !ok||row.target==nil||row.target.origin==nil{problem=true;return false}
            cs,ok:=row.target.origin.Type().(*types.Signature)
            if !ok||cs.Results().Len()!=len(parent.Lhs)||!types.Identical(cs.Results().At(cs.Results().Len()-1).Type(),object.Type()){problem=true;return false}
            result.assign=parent;call=x;assignID=id
        case *ast.BinaryExpr:
            nilID,ok:=ast.Unparen(parent.Y).(*ast.Ident);owner,yes:=parents[parent].(*ast.IfStmt)
            if result.guard!=nil||parent.Op!=token.NEQ||parent.X!=id||!ok||info.Uses[nilID]!=types.Universe.Lookup("nil")||
                !yes||owner.Cond!=parent||owner.Else!=nil||owner.Body==nil||len(owner.Body.List)!=1{problem=true;return false}
            result.guard=parent;guardIf=owner;guardID=id
        case *ast.ReturnStmt:
            if result.returned!=nil||len(parent.Results)!=len(f.Results)||parent.Results[last]!=id{problem=true;return false}
            result.returned=id;returnStmt=parent
        default:problem=true;return false
        }
        result.allowed[id]=true;return true
    })
    if problem||len(result.allowed)!=3||result.assign==nil||result.guard==nil||result.returned==nil||
        call==nil||guardIf==nil||returnStmt==nil||guardIf.Body.List[0]!=returnStmt{return fail("one checked cut assignment, nil guard and exact returned source error")}
    container,ok:=parents[result.assign].(*ast.BlockStmt)
    if !ok||parents[guardIf]!=container{return fail("checked cut assignment and guard same lexical block")}
    next:=-1;for j,stmt:=range container.List{if stmt==result.assign{next=j+1}}
    if next<0||next>=len(container.List)||container.List[next]!=guardIf{return fail("original cut assignment immediately followed by nil guard")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{};uses:=typedIRArchiveRootCutValueUses(f)
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{
        if _,exists:=points[id];exists{return fail("unique actual error producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
    }}}
    var cut *typedIRArchiveRootCutIRCallRow
    callSpan:=p.SpanNode(call)
    for _,row:=range local.Calls{if row.Site.Start==callSpan.Start&&row.Site.End==callSpan.End{
        if cut!=nil{return fail("unique actual direct checked caller error cut")};c:=row;cut=&c
    }}
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    if cut==nil||!valid(cut.Block)||cut.Instruction<0||cut.Instruction>=len(f.Blocks[cut.Block].Instrs)||len(cut.Results)!=len(result.assign.Lhs){return fail("actual typed caller error cut coordinate")}
    ops:=f.Blocks[cut.Block].Instrs;callOp:=ops[cut.Instruction]
    target:=plan.calls[call].target.origin
    if cut.Symbol==0||int(cut.Symbol)>=len(p.Symbols)||p.Symbols[cut.Symbol].Object!=target{return fail("exact checked caller cut target identity")}
    targetSig:=target.Type().(*types.Signature)
    if targetSig.Recv()!=nil{
        sampled,ok:=points[callOp.Callee]
        if !ok||sampled.block!=cut.Block||sampled.index>=cut.Instruction||sampled.op.Op!=IRMethodRef||sampled.op.Symbol!=cut.Symbol||sampled.op.Instance!=cut.Instance||
            len(sampled.op.Results)!=1||sampled.op.Results[0]!=cut.MethodValue||cut.MethodValue!=callOp.Callee||len(sampled.op.Inputs)!=1||sampled.op.Inputs[0]!=cut.ReceiverValue||uses[cut.MethodValue]!=1{return fail("exact actual caller method sample")}
    }else if callOp.Symbol!=cut.Symbol||callOp.Instance!=cut.Instance||callOp.Callee!=0{return fail("exact actual direct caller cut")}
    value:=cut.Results[len(cut.Results)-1]
    if callOp.Op!=IRCall||!slices.Equal(callOp.Results,cut.Results)||callOp.Span!=callSpan||value==0||int(value)>=len(f.Values)||
        f.Values[value].Type!=p.Symbols[symbol].Type||uses[value]!=1{return fail("exact caller error result and sole slot transfer")}
    storeAt,loadAt,guardAt:=-1,-1,-1
    var storePlace,loadPlace IRPlaceID;var sampled,predicate IRValueID
    for j,op:=range ops{
        if op.Op==IRStore&&op.Span==p.SpanNode(result.assign)&&len(op.Places)==1&&typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],symbol){
            if storeAt>=0||j<=cut.Instruction||len(op.Inputs)!=1||op.Inputs[0]!=value||len(op.Results)!=0||op.Symbol!=0||op.Callee!=0||
                f.Places[op.Places[0]].Span!=p.SpanNode(assignID){return fail("exact actual caller cut error assignment to named slot")}
            storeAt=j;storePlace=op.Places[0]
        }
        if op.Op==IRLoad&&op.Span==p.SpanNode(guardID){
            if loadAt>=0||len(op.Places)!=1||!typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],symbol)||len(op.Inputs)!=0||len(op.Results)!=1||
                op.Type!=p.Symbols[symbol].Type||f.Places[op.Places[0]].Span!=op.Span{return fail("actual named caller error guard sample")}
            loadAt=j;loadPlace=op.Places[0];sampled=op.Results[0]
        }
        if op.Op==IRIsNil&&op.Span==p.SpanNode(result.guard){
            if guardAt>=0||op.Token!=token.NEQ||len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||op.Symbol!=0||op.Callee!=0||!typedIRFocusedRootCutCallerPredicate(p,f,info,result.guard,op){return fail("actual canonical error nonnil predicate")}
            guardAt=j;predicate=op.Results[0]
        }
    }
    term:=f.Blocks[cut.Block].Term
    if storeAt!=cut.Instruction+len(cut.Results)||loadAt!=storeAt+1||guardAt!=loadAt+1||guardAt+1!=len(ops)||ops[guardAt].Inputs[0]!=sampled||uses[sampled]!=1||uses[predicate]!=1||
        term.Kind!=IRBranch||term.Span!=p.SpanNode(guardIf)||len(term.Inputs)!=1||term.Inputs[0]!=predicate||len(term.Targets)!=2||
        !valid(term.Targets[0])||!valid(term.Targets[1])||term.Targets[0]==term.Targets[1]{return fail("exact cut/store/load/non-nil branch chronology")}
    predecessors:=func(target IRBlockID,want ...IRBlockID)bool{
        actual:=map[IRBlockID]bool{}
        for _,b:=range f.Blocks[1:]{for _,to:=range b.Term.Targets{if !valid(to){return false};if to==target{actual[b.ID]=true}}}
        if len(actual)!=len(want){return false};for _,id:=range want{if !actual[id]{return false}};return true
    }
    yes,no:=term.Targets[0],term.Targets[1];y,n:=f.Blocks[yes],f.Blocks[no]
    if !predecessors(yes,cut.Block)||!predecessors(no,cut.Block)||y.Term.Kind!=IRReturn||y.Term.Span!=p.SpanNode(returnStmt)||
        !y.Term.UseResultSlots||len(y.Term.Inputs)!=0||len(n.Instrs)!=0||n.Term.Kind!=IRJump||n.Term.Span!=p.SpanNode(guardIf)||
        len(n.Term.Inputs)!=0||len(n.Term.Targets)!=1||!valid(n.Term.Targets[0])||!predecessors(n.Term.Targets[0],no){return fail("actual nonnil return and false join")}
    continuation:=n.Term.Targets[0]
    if next+1<len(container.List){
        if !typedIRFocusedRootCutLexicalContinuation(p,f,continuation,container.List[next+1]){return fail("exact lexical continuation after error guard")}
        result.continuationBlock=continuation;result.continuationSource=container.List[next+1]
    }else{
        // A guard at the end of an enclosing direct-if true body
        // rejoins that checked parent's empty false path. No guessed
        // enclosing loop/goto/else or arbitrary continuation.
        outer,ok:=parents[container].(*ast.IfStmt)
        if !ok||outer.Body!=container||outer.Else!=nil{return fail("checked enclosing direct true-body continuation")}
        result.outer=outer
        var outerBlock IRBlockID
        for _,b:=range f.Blocks[1:]{if b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(outer){
            if outerBlock!=0{return fail("unique enclosing source branch")};outerBlock=b.ID
        }}
        if !valid(outerBlock){return fail("missing actual enclosing branch")}
        result.outerBlock=outerBlock
        outerTerm:=f.Blocks[outerBlock].Term
        if len(outerTerm.Targets)!=2||outerTerm.Targets[0]!=cut.Block||!valid(outerTerm.Targets[1])||
            !predecessors(cut.Block,outerBlock)||!predecessors(outerTerm.Targets[1],outerBlock){return fail("actual checked enclosing true and false edges")}
        other:=f.Blocks[outerTerm.Targets[1]];join:=f.Blocks[continuation]
        jump:=func(b IRBlock)(IRBlockID,bool){t:=b.Term;if len(b.Instrs)!=0||t.Kind!=IRJump||t.Span!=p.SpanNode(outer)||len(t.Inputs)!=0||len(t.Targets)!=1||!valid(t.Targets[0]){return 0,false};return t.Targets[0],true}
        out,a:=jump(other);same,c:=jump(join)
        if !a||!c||out!=same||!predecessors(out,other.ID,join.ID){return fail("actual enclosing false/inner false join")}
        outerParent,ok:=parents[outer].(*ast.BlockStmt);if !ok{return fail("enclosing source lexical block")}
        following:=-1;for j,stmt:=range outerParent.List{if stmt==outer{following=j+1}}
        if following<0||following>=len(outerParent.List)||!typedIRFocusedRootCutLexicalContinuation(p,f,out,outerParent.List[following]){return fail("exact lexical continuation after enclosing guard")}
        result.continuationBlock=out;result.continuationSource=outerParent.List[following]
    }
    returnAt:=-1;var returnPlace IRPlaceID;var returnValue IRValueID
    for j,op:=range y.Instrs{
        if op.Op!=IRLoad||op.Span!=p.SpanNode(result.returned){continue}
        if returnAt>=0||len(op.Places)!=1||!typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],symbol)||len(op.Inputs)!=0||len(op.Results)!=1||
            op.Type!=p.Symbols[symbol].Type||f.Places[op.Places[0]].Span!=op.Span{return fail("exact returned named caller error source load")}
        returnAt=j;returnPlace=op.Places[0];returnValue=op.Results[0]
    }
    if returnAt<0||uses[returnValue]!=1{return fail("sole actual returned caller error sample")}
    result.CutSymbol=cut.Symbol;result.CutBlock=cut.Block;result.CutInstruction=cut.Instruction;result.CutValue=value
    result.StoreInstruction=storeAt;result.StorePlace=storePlace;result.GuardLoadInstruction=loadAt;result.GuardLoadPlace=loadPlace
    result.GuardValue=sampled;result.GuardInstruction=guardAt;result.GuardPredicate=predicate
    result.ReturnBlock=yes;result.ReturnLoadInstruction=returnAt;result.ReturnLoadPlace=returnPlace;result.ReturnValue=returnValue
    return result,nil
}
func typedIRFocusedRootCutLexicalContinuation(p *IRProgram,f *IRFunction,block IRBlockID,next ast.Stmt)bool{
    if p==nil||f==nil||next==nil||block==0||int(block)>=len(f.Blocks){return false}
    b:=f.Blocks[block];sp:=b.Term.Span;if len(b.Instrs)>0{sp=b.Instrs[0].Span}
    within:=func(n ast.Node)bool{if n==nil{return false};x:=p.SpanNode(n);return sp.File==x.File&&sp.Start>=x.Start&&sp.End<=x.End&&sp.End>sp.Start}
    switch x:=next.(type){
    case *ast.IfStmt:return within(x.Cond)||within(x.Init)
    case *ast.AssignStmt,*ast.ReturnStmt,*ast.DeclStmt:return within(next)
    }
    return false
}


func typedIRFocusedRootCutCallerNamedStores(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,binding *typedIRFocusedRootCutCallerErrorBinding,lengths *[]typedIRFocusedRootCutNamedLengthRead)error{
    fail:=func(reason string)error{return fmt.Errorf("unproved private caller named result storage: %s",reason)}
    if binding==nil||lengths==nil||len(*lengths)!=0||len(f.Results)==0||len(f.Results)>16||len(local.Fields)>128||len(plan.fields)>128{return fail("exact named result roster")}
    info:=plan.root.owner.Info;sig:=plan.root.origin.Type().(*types.Signature);parents:=typedIRArchiveRootCutParents(f.Body)
    byObject:=map[types.Object]IRSymbolID{};owned:=map[IRSymbolID]bool{}
    for j,id:=range f.Results{
        object:=sig.Results().At(j)
        if id==0||int(id)>=len(p.Symbols)||owned[id]||byObject[object]!=0||p.Symbols[id].Object!=object||object.Name()==""||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||!types.Identical(p.Types[p.Symbols[id].Type].Go,object.Type()){return fail("canonical checked named slot")}
        owned[id]=true;byObject[object]=id
    }
    for _,id:=range append(append(append(slices.Clone(f.Params),f.Locals...),f.Captures...),f.CapturedCells...){
        if id!=0&&int(id)<len(p.Symbols){if want:=byObject[p.Symbols[id].Object];want!=0&&want!=id{return fail("unique owned named source object")}}
    }
    points:=map[IRValueID]typedIRArchiveRootCutProducer{};uses:=typedIRArchiveRootCutValueUses(f)
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,id:=range op.Results{
        if _,ok:=points[id];ok{return fail("unique result producers")};points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:j}
    }}}
    fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    for _,row:=range local.Fields{for expr,source:=range plan.fields{sp:=p.SpanNode(expr);if sp.Start==row.Span.Start&&sp.End==row.Span.End{fields[row.Place]=source}}}
    type sourceWrite struct{stmt ast.Stmt;symbol IRSymbolID;lhs ast.Expr;expr ast.Expr;tuple *ast.CallExpr;ordinal int}
    type key struct{span IRSpan;symbol IRSymbolID}
    wanted:=map[key]sourceWrite{};allowed:=map[*ast.Ident]bool{};returns:=map[IRSpan]*ast.ReturnStmt{}
    problem:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if problem{return false}
        switch x:=n.(type){
        case *ast.FuncLit:problem=true;return false
        case *ast.ReturnStmt:
            sp:=p.SpanNode(x);if len(x.Results)!=len(f.Results)||returns[sp]!=nil{problem=true;return false};returns[sp]=x
            for j,id:=range f.Results{wanted[key{sp,id}]=sourceWrite{stmt:x,symbol:id,expr:x.Results[j],ordinal:j}}
        case *ast.AssignStmt:
            for j,lhs:=range x.Lhs{
                id,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok{continue}
                symbol:=byObject[info.Uses[id]];if symbol==0{continue};allowed[id]=true
                sp:=p.SpanNode(x);k:=key{sp,symbol};if x.Tok!=token.ASSIGN||wanted[k].stmt!=nil{problem=true;return false}
                row:=sourceWrite{stmt:x,symbol:symbol,lhs:lhs,ordinal:j}
                if len(x.Rhs)==len(x.Lhs){row.expr=x.Rhs[j]}else if len(x.Rhs)==1{
                    call,ok:=ast.Unparen(x.Rhs[0]).(*ast.CallExpr);if !ok||plan.calls[call].target==nil{problem=true;return false};row.tuple=call
                }else{problem=true;return false}
                wanted[k]=row
            }
        }
        return true
    })
    if problem||len(returns)==0{return fail("complete explicit source assignment/return roster")}
    for id:=range binding.allowed{allowed[id]=true}
    // Named result loads must be exact original value reads, never addresses.
    lengthSources:=map[*ast.Ident]*ast.CallExpr{};lengthRows:=[]typedIRFocusedRootCutNamedLengthRead{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident);if !ok||byObject[info.Uses[id]]==0{return true}
        if allowed[id]{return true}
        switch x:=parents[id].(type){
        case *ast.ReturnStmt:for _,v:=range x.Results{if ast.Unparen(v)==id{allowed[id]=true}}
        case *ast.CallExpr:
            edge:=plan.calls[x]
            if len(lengthSources)<16&&edge.call==x&&edge.target==nil&&edge.site.Site.Kind=="builtin"&&edge.site.Site.Name=="len"&&typedIRFocusedRootCutNamedLengthSource(info,id,x,p.Symbols[byObject[info.Uses[id]]].Object){
                allowed[id]=true;lengthSources[id]=x
            }
        }
        if !allowed[id]{problem=true};return true
    })
    if problem{return fail("named result source load outside checked guard/return")}
    seen:=map[key]bool{};init:=map[IRSymbolID]bool{};declared:=map[IRSymbolID]bool{};loadSeen:=map[*ast.Ident]bool{};declSpan:=p.SpanNode(f.Decl)
    returnBlocks:=map[IRSpan]bool{}
    for _,b:=range f.Blocks[1:]{
        if b.Term.Kind==IRReturn{
            if returns[b.Term.Span]==nil||returnBlocks[b.Term.Span]||!b.Term.UseResultSlots||len(b.Term.Inputs)!=0{return fail("exact actual source return")}
            returnBlocks[b.Term.Span]=true
        }
        firstStore:=map[IRSpan]int{};previous:=map[IRSpan]int{};ordinals:=map[IRSpan]int{}
        for at,op:=range b.Instrs{
            targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return e}
            for _,target:=range targets{if owned[target.Symbol]&&target.Place==0{
                if op.Op!=IRDeclare||b.ID!=f.Entry||op.Span!=declSpan||declared[target.Symbol]||op.Symbol!=target.Symbol||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0||at+2>=len(b.Instrs){return fail("exact actual named declaration")}
                z,st:=b.Instrs[at+1],b.Instrs[at+2]
                if z.Op!=IRZero||z.Span!=declSpan||z.Type!=p.Symbols[target.Symbol].Type||len(z.Results)!=1||len(z.Places)!=0||len(z.Inputs)!=0||
                    st.Op!=IRStore||st.Span!=declSpan||len(st.Places)!=1||!typedIRFocusedRootCutWholeSymbol(p,f,st.Places[0],target.Symbol)||len(st.Inputs)!=1||st.Inputs[0]!=z.Results[0]||uses[z.Results[0]]!=1{return fail("exact initial typed nil/zero store")}
                declared[target.Symbol]=true
            }}
            for _,plID:=range op.Places{
                if plID==0||int(plID)>=len(f.Places){return fail("actual named place")}
                pl:=f.Places[plID];if !owned[pl.Symbol]{continue};symbol:=pl.Symbol
                if !typedIRFocusedRootCutWholeSymbol(p,f,plID,symbol)||len(op.Places)!=1{return fail("exact whole named storage only")}
                switch op.Op{
                case IRLoad:
                    var source *ast.Ident
                    for id:=range allowed{if p.SpanNode(id)==op.Span&&byObject[info.Uses[id]]==symbol{source=id}}
                    if source==nil||loadSeen[source]||pl.Span!=op.Span||len(op.Inputs)!=0||len(op.Results)!=1||op.Type!=pl.Type||uses[op.Results[0]]!=1{return fail("exact sole checked named result source read")}
                    if call:=lengthSources[source];call!=nil{
                        row,e:=typedIRFocusedRootCutNamedLengthSample(p,f,info,source,call,symbol,b.ID,at,uses)
                        if e!=nil{return e}
                        if e=typedIRFocusedRootCutNamedLengthPlacement(p,f,info,call,row,binding);e!=nil{return e}
                        lengthRows=append(lengthRows,row)
                    }
                    loadSeen[source]=true
                case IRStore:
                    if len(op.Inputs)!=1||len(op.Results)!=0||op.Symbol!=0||op.Callee!=0{return fail("exact whole result store")}
                    value:=op.Inputs[0];point,ok:=points[value];if !ok||point.block!=b.ID||point.index>=at||value==0||int(value)>=len(f.Values)||f.Values[value].Type!=pl.Type||uses[value]!=1{return fail("exact independently sampled result producer")}
                    if op.Span==declSpan{
                        if b.ID!=f.Entry||init[symbol]||!declared[symbol]||point.op.Op!=IRZero||point.index!=at-1{return fail("exact named initial store")}
                        init[symbol]=true;continue
                    }
                    k:=key{op.Span,symbol};w,ok:=wanted[k];if !ok||seen[k]{return fail("unregistered or duplicate named slot store")}
                    seen[k]=true
                    if w.lhs!=nil&&pl.Span!=p.SpanNode(w.lhs)||w.lhs==nil&&pl.Span!=op.Span{return fail("exact checked original named destination span")}
                    if _,ok:=firstStore[op.Span];!ok{firstStore[op.Span]=at;previous[op.Span]=-1;ordinals[op.Span]=-1}
                    if w.ordinal<=ordinals[op.Span]||point.index>=firstStore[op.Span]{return fail("ordered result stores after all original samples")}
                    ordinals[op.Span]=w.ordinal
                    if w.tuple!=nil{
                        sp:=p.SpanNode(w.tuple);found:=false
                        for _,row:=range local.Calls{if row.Block==b.ID&&row.Instruction==point.index&&row.Site.Start==sp.Start&&row.Site.End==sp.End&&w.ordinal<len(row.Results)&&row.Results[w.ordinal]==value{found=true}}
                        if !found||point.op.Op!=IRCall{return fail("ordered tuple cut result ordinal")}
                    }else{
                        x:=ast.Unparen(w.expr);sp:=p.SpanNode(x)
                        if point.op.Span!=sp||f.Values[value].Span!=sp{return fail("exact checked return/assignment sample span")}
                        if id,ok:=x.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){
                            if point.op.Op!=IRZero||len(point.op.Inputs)!=0||len(point.op.Places)!=0||point.index<=previous[op.Span]{return fail("exact contextual nil source sample")}
                            previous[op.Span]=point.index
                        }else{
                            last,e:=typedIRArchiveRootCutArgument(p,f,info,x,value,points,fields,b.ID,previous[op.Span],firstStore[op.Span]);if e!=nil{return fail(e.Error())};previous[op.Span]=last
                        }
                    }
                default:return fail("unproved named result storage operation")
                }
            }
        }
    }
    if len(seen)!=len(wanted)||len(init)!=len(owned)||len(declared)!=len(owned)||len(returnBlocks)!=len(returns){return fail("complete actual named storage and return roster")}
    for _,pl:=range f.Places[1:]{if owned[pl.Symbol]&&!typedIRFocusedRootCutWholeSymbol(p,f,pl.ID,pl.Symbol){return fail("projected named result place")}}
    if len(lengthRows)!=len(lengthSources){return fail("complete actual named-result length read roster")}
    for id:=range lengthSources{if !loadSeen[id]{return fail("missing actual named-result length source load")}}
    *lengths=lengthRows
    return nil
}


func typedIRFocusedRootCutCallerStateSource(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)(*typedIRFocusedRootCutCallerStateProof,error){
    deny:=func(reason string)(*typedIRFocusedRootCutCallerStateProof,error){return nil,fmt.Errorf("unproved private caller state: %s",reason)}
    binding,e:=typedIRFocusedRootCutCallerSourceBinding(p,f,plan,local);if e!=nil{return nil,e}
    var namedLengths []typedIRFocusedRootCutNamedLengthRead
    if e=typedIRFocusedRootCutCallerNamedStores(p,f,plan,local,binding,&namedLengths);e!=nil{return nil,e}
    if len(local.Fields)>128||len(plan.fields)>128||binding.outer==nil||len(local.ScalarReads)==0||len(plan.scalarReads)!=len(local.ScalarReads)||local.SliceArgumentViews==0{return deny("exact caller-controlled outer pointer, live scalar and slice sites")}
    info:=plan.root.owner.Info;cond,ok:=ast.Unparen(binding.outer.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.NEQ{return deny("exact original nil-only outer pointer guard")}
    selector,ok:=ast.Unparen(cond.X).(*ast.SelectorExpr);nilID,other:=ast.Unparen(cond.Y).(*ast.Ident)
    if !ok||!other||info.Uses[nilID]!=types.Universe.Lookup("nil"){return deny("exact checked receiver pointer and canonical nil")}
    field,ok:=plan.fields[selector];if !ok||field.receiver==nil{return deny("actual checked receiver field")}
    sourcePointer,ok:=types.Unalias(info.TypeOf(selector)).Underlying().(*types.Pointer);if !ok{return deny("checked pointer pointee")}
    if _,ok:=types.Unalias(sourcePointer.Elem()).(*types.Named);!ok{return deny("named opaque pointer pointee")}
    var physical *typedIRArchiveRootCutFieldRow
    sp:=p.SpanNode(selector)
    for _,row:=range local.Fields{if row.Span.Start==sp.Start&&row.Span.End==sp.End{
        if physical!=nil{return deny("unique actual nil-only field")};r:=row;physical=&r
    }}
    if physical==nil||!physical.DirectReceiver||physical.Place==0||int(physical.Place)>=len(f.Places){return deny("exact physical nil-only field")}
    id:=f.Places[physical.Place].Type
    emitter:=irRustEmitter{p:p,fn:f};shape,ok:=emitter.memoryShape(id)
    if !ok||shape.Kind!=IRTypePointer||shape.Elem==0||int(shape.Elem)>=len(p.Types)||!types.Identical(p.Types[id].Go,info.TypeOf(selector))||!types.Identical(p.Types[shape.Elem].Go,sourcePointer.Elem()){return deny("actual checked opaque pointer identities")}
    uses:=typedIRArchiveRootCutValueUses(f);var outer typedIRFocusedRootCutOpaqueNilPointer
    outer.Field=*physical;outer.Type=id;outer.Pointee=shape.Elem
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
        for _,pl:=range op.Places{
            if pl==0||int(pl)>=len(f.Places){return deny("actual pointer place")}
            if f.Places[pl].Type!=id{continue}
            if pl!=physical.Place||outer.Value!=0||op.Op!=IRLoad||op.Type!=id||op.Span!=sp||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=1{return deny("unique actual nil-only projected pointer load")}
            outer.Block=b.ID;outer.Load=j;outer.Value=op.Results[0]
        }
    }}
    if outer.Value==0||uses[outer.Value]!=1{return deny("sole actual nil-only pointer sample")}
    sameType:=func(actual,want IRTypeID)bool{return actual!=0&&int(actual)<len(p.Types)&&p.Types[actual].Go!=nil&&types.Identical(p.Types[actual].Go,p.Types[want].Go)}
    for _,value:=range f.Values[1:]{if sameType(value.Type,id)&&value.ID!=outer.Value{return deny("opaque pointer not used as data")};if sameType(value.Type,shape.Elem){return deny("opaque pointee not materialized")}}
    for _,pl:=range f.Places[1:]{if sameType(pl.Type,id)&&pl.ID!=physical.Place||sameType(pl.Type,shape.Elem){return deny("opaque pointer not accessed as storage")}}
    b:=f.Blocks[outer.Block];outer.Predicate=outer.Load+1
    if outer.Predicate>=len(b.Instrs){return deny("exact actual nil predicate position")}
    op:=b.Instrs[outer.Predicate]
    if op.Op!=IRIsNil||op.Token!=token.NEQ||op.Span!=p.SpanNode(cond)||len(op.Inputs)!=1||op.Inputs[0]!=outer.Value||len(op.Results)!=1||len(op.Places)!=0||!typedIRFocusedRootCutCallerPredicate(p,f,info,cond,op)||
        uses[op.Results[0]]!=1||outer.Predicate+1!=len(b.Instrs)||b.Term.Kind!=IRBranch||b.Term.Span!=p.SpanNode(binding.outer)||len(b.Term.Inputs)!=1||b.Term.Inputs[0]!=op.Results[0]||len(b.Term.Targets)!=2||b.Term.Targets[0]!=binding.CutBlock{return deny("actual guarded opaque pointer branch")}
    // Each source selector is independently joined by verifiedIR. Retain
    // the exact per-site rows; the runtime never snapshots the variable.
    proof:=&typedIRFocusedRootCutCallerStateProof{Error:binding,ScalarSites:slices.Clone(local.ScalarReads),OpaquePointers:[]typedIRFocusedRootCutOpaqueNilPointer{outer},NamedLengthReads:namedLengths}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{};fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,v:=range i.Results{points[v]=typedIRArchiveRootCutProducer{op:i,block:b.ID,index:j}}}}
    for _,row:=range local.Fields{for expr,source:=range plan.fields{sp:=p.SpanNode(expr);if sp.Start==row.Span.Start&&sp.End==row.Span.End{fields[row.Place]=source}}}
    parents:=typedIRArchiveRootCutParents(f.Body)
    for place,source:=range fields{
        assign,ok:=parents[source.expr].(*ast.AssignStmt);if !ok||len(assign.Lhs)!=1||assign.Lhs[0]!=source.expr||len(assign.Rhs)!=1{continue}
        rhs,ok:=ast.Unparen(assign.Rhs[0]).(*ast.SliceExpr);if !ok{continue}
        found:=false
        for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
            if op.Op!=IRStore||!slices.Equal(op.Places,[]IRPlaceID{place}){continue}
            if found||op.Span!=p.SpanNode(assign)||len(op.Inputs)!=1{return deny("exact projected slice assignment")}
            parent:=f.Places[place].Parent
            if parent==0||int(parent)>=len(f.Places)||f.Places[parent].Base==0{return deny("sampled left receiver before right descriptor")}
            sample,ok:=points[f.Places[parent].Base];if !ok||sample.block!=b.ID||sample.index>=j{return deny("actual left receiver evaluation")}
            if _,e:=typedIRArchiveRootCutArgument(p,f,info,rhs,op.Inputs[0],points,fields,b.ID,sample.index,j);e!=nil{return deny(e.Error())}
            found=true
        }}
        if !found{return deny("missing actual projected slice write")};proof.SliceWrites++
    }
    if proof.SliceWrites==0{return deny("actual checked slice descriptor store")}
    return proof,nil
}

func typedIRFocusedRootCutCallerPredicate(p *IRProgram,f *IRFunction,info *types.Info,expr ast.Expr,op IRInstr)bool{
    if len(op.Results)!=1||op.Results[0]==0||int(op.Results[0])>=len(f.Values)||op.Type==0||int(op.Type)>=len(p.Types){return false}
    row:=f.Values[op.Results[0]];want:=info.TypeOf(expr);actual:=p.Types[op.Type].Go
    return row.ID==op.Results[0]&&row.Type==op.Type&&row.Span==p.SpanNode(expr)&&
        (types.Identical(want,types.Typ[types.Bool])||types.Identical(want,types.Typ[types.UntypedBool]))&&
        (types.Identical(actual,types.Typ[types.Bool])||types.Identical(actual,types.Typ[types.UntypedBool]))&&types.AssignableTo(want,actual)
}

 // A named-result descriptor may be read only by one exact checked
 // direct len call at a time. This does not admit indexing, cap,
 // descriptor escape, arbitrary named-slot reads, or external storage.
 type typedIRFocusedRootCutNamedLengthRead struct{
    Source typedIRArchiveLocalIRSpan `json:"source_span"`
    Operand typedIRArchiveLocalIRSpan `json:"operand_span"`
    Symbol IRSymbolID `json:"symbol"`
    Place IRPlaceID `json:"place"`
    Block IRBlockID `json:"block"`
    Load int `json:"load"`
    Value IRValueID `json:"value"`
    LengthInstruction int `json:"length_instruction"`
    Result IRValueID `json:"result_value"`
 }
 func typedIRFocusedRootCutNamedLengthSource(info *types.Info,id *ast.Ident,call *ast.CallExpr,object types.Object)bool{
    if info==nil||id==nil||call==nil||object==nil||info.Uses[id]!=object||len(call.Args)!=1||call.Args[0]!=id||call.Ellipsis.IsValid(){return false}
    v,ok:=object.(*types.Var);if !ok{return false}
    slice,ok:=types.Unalias(v.Type()).(*types.Slice);if !ok||!types.Identical(slice.Elem(),types.Typ[types.Uint8])||!types.Identical(info.TypeOf(id),v.Type()){return false}
    fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    return ok&&info.Uses[fun]==types.Universe.Lookup("len")&&types.Identical(info.TypeOf(call),types.Typ[types.Int])
 }
 func typedIRFocusedRootCutNamedLengthSample(p *IRProgram,f *IRFunction,info *types.Info,id *ast.Ident,call *ast.CallExpr,symbol IRSymbolID,block IRBlockID,at int,uses map[IRValueID]int)(typedIRFocusedRootCutNamedLengthRead,error){
    fail:=func()(typedIRFocusedRootCutNamedLengthRead,error){return typedIRFocusedRootCutNamedLengthRead{},fmt.Errorf("different exact private named-result byte-slice len sample")}
    if p==nil||f==nil||symbol==0||int(symbol)>=len(p.Symbols)||!slices.Contains(f.Results,symbol)||p.Symbols[symbol].Global||p.Symbols[symbol].External||
        !typedIRFocusedRootCutNamedLengthSource(info,id,call,p.Symbols[symbol].Object)||block==0||int(block)>=len(f.Blocks)||at<0||at+1>=len(f.Blocks[block].Instrs){return fail()}
    load,length:=f.Blocks[block].Instrs[at],f.Blocks[block].Instrs[at+1]
    operand,source:=p.SpanNode(id),p.SpanNode(call)
    typ:=p.Symbols[symbol].Type
    if typ==0||int(typ)>=len(p.Types)||!types.Identical(p.Types[typ].Go,info.TypeOf(id))||
        load.Op!=IRLoad||load.Span!=operand||load.Type!=typ||len(load.Places)!=1||len(load.Inputs)!=0||len(load.Results)!=1||load.Symbol!=0||load.Callee!=0||
        !typedIRFocusedRootCutWholeSymbol(p,f,load.Places[0],symbol)||f.Places[load.Places[0]].Span!=operand{return fail()}
    value:=load.Results[0]
    if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||f.Values[value].Type!=typ||f.Values[value].Span!=operand||uses[value]!=1{return fail()}
    if length.Op!=IRLen||length.Span!=source||length.Symbol==0||int(length.Symbol)>=len(p.Symbols)||p.Symbols[length.Symbol].Object!=types.Universe.Lookup("len")||
        len(length.Inputs)!=1||length.Inputs[0]!=value||len(length.Places)!=0||len(length.Results)!=1||length.Callee!=0||length.Instance!=0||
        length.Type==0||int(length.Type)>=len(p.Types)||!types.Identical(p.Types[length.Type].Go,types.Typ[types.Int]){return fail()}
    result:=length.Results[0]
    if result==0||int(result)>=len(f.Values)||f.Values[result].ID!=result||f.Values[result].Type!=length.Type||f.Values[result].Span!=source||uses[result]!=1{return fail()}
    // No copied same-block named target write can cross the source
    // length sample while preserving the pair and its use counts.
    for j,op:=range f.Blocks[block].Instrs{
        if op.Op!=IRStore||len(op.Places)!=1||!typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],symbol){continue}
        if block==f.Entry&&op.Span==p.SpanNode(f.Decl){if j>=at{return fail()};continue}
        if op.Span.File!=source.File||op.Span.End<=op.Span.Start{return fail()}
        if op.Span.End<=source.Start{if j>=at{return fail()}}else if op.Span.Start>=source.End{if j<=at+1{return fail()}}else{return fail()}
    }
    return typedIRFocusedRootCutNamedLengthRead{
        Source:typedIRArchiveLocalIRSpan{Known:true,Start:source.Start,End:source.End},Operand:typedIRArchiveLocalIRSpan{Known:true,Start:operand.Start,End:operand.End},
        Symbol:symbol,Place:load.Places[0],Block:block,Load:at,Value:value,LengthInstruction:at+1,Result:result},nil
 }

 // Bind the new observation to the exact checked continuation of the
 // existing conditional caller state, after the unconditional named
 // slot sample and optional exact tuple-cut replacement. An adjacent
 // moved load/len pair is not enough to authorize an earlier sample.
 func typedIRFocusedRootCutNamedLengthPlacement(p *IRProgram,f *IRFunction,info *types.Info,call *ast.CallExpr,row typedIRFocusedRootCutNamedLengthRead,binding *typedIRFocusedRootCutCallerErrorBinding)error{
    fail:=func()error{return fmt.Errorf("different exact named-result length after original caller state continuation")}
    if p==nil||f==nil||info==nil||call==nil||binding==nil||binding.outer==nil||binding.assign==nil||binding.outerBlock==0||
        int(binding.outerBlock)>=len(f.Blocks)||binding.continuationBlock==0||row.Block!=binding.continuationBlock||
        int(row.Block)>=len(f.Blocks)||binding.continuationSource==nil||row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||!row.Source.Known||row.Source.Start!=p.SpanNode(call).Start||row.Source.End!=p.SpanNode(call).End{return fail()}
    parents:=typedIRArchiveRootCutParents(f.Body)
    // Initial scope: a length sampled inside the first non-control
    // statement after the verified enclosing guard, not an arbitrary
    // nested expression or a separate branch.
    switch binding.continuationSource.(type){case *ast.AssignStmt,*ast.DeclStmt:default:return fail()}
    contained:=false;for n:=ast.Node(call);n!=nil;n=parents[n]{if n==binding.continuationSource{contained=true;break}}
    if !contained{return fail()}
    owner,ok:=parents[binding.outer].(*ast.BlockStmt);if !ok{return fail()}
    prior:=-1;for j,stmt:=range owner.List{if stmt==binding.outer{prior=j-1}}
    if prior<0{return fail()}
    assign,ok:=owner.List[prior].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail()}
    id,ok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
    object:=p.Symbols[row.Symbol].Object
    if !ok||info.Uses[id]!=object{return fail()}
    // The before-guard assignment and the conditional tuple assignment
    // are the exact selected named result slot. Both were separately
    // source/physical-censused with all named stores.
    inCut:=false
    for _,lhs:=range binding.assign.Lhs{if id,ok:=ast.Unparen(lhs).(*ast.Ident);ok&&info.Uses[id]==object{inCut=true}}
    if !inCut{return fail()}
    before:=f.Blocks[binding.outerBlock];original:=p.SpanNode(assign)
    if before.Term.Kind!=IRBranch||before.Term.Span!=p.SpanNode(binding.outer)||len(before.Term.Inputs)!=1||len(before.Term.Targets)!=2||before.Term.Targets[0]!=binding.CutBlock{return fail()}
    storeAt:=-1;guardAt:=-1
    for j,op:=range before.Instrs{
        if op.Op==IRStore&&op.Span==original&&len(op.Places)==1&&typedIRFocusedRootCutWholeSymbol(p,f,op.Places[0],row.Symbol){
            if storeAt>=0||len(op.Inputs)!=1||len(op.Results)!=0||op.Symbol!=0||op.Callee!=0||f.Places[op.Places[0]].Span!=p.SpanNode(id){return fail()};storeAt=j
        }
        if len(op.Results)==1&&op.Results[0]==before.Term.Inputs[0]{if guardAt>=0{return fail()};guardAt=j}
    }
    if storeAt<0||guardAt<=storeAt{return fail()}
    return nil
 }
