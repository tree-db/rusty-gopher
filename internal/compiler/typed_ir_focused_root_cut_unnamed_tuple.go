package compiler

// A bounded unnamed final canonical error tuple in the actual private
// root-cut frame. Every error SSA is either a direct source result,
// an explicit checked caller-owned read, a direct returned cut tuple,
// or a single exact cut-result local consumed by its nil guard and
// the guarded return. No general Go error identity or startup grant.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "sort"
)
type typedIRFocusedRootCutUnnamedTupleReturn struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Kind string `json:"error_kind"`
    Block IRBlockID `json:"block"`
    Values []IRValueID `json:"values"`
    ErrorSource typedIRArchiveLocalIRSpan `json:"error_source"`
    ErrorReadSymbol IRSymbolID `json:"error_read_symbol,omitempty"`
    LocalSymbol IRSymbolID `json:"error_local_symbol,omitempty"`
}
type typedIRFocusedRootCutLocalErrorReceipt struct{
    Symbol IRSymbolID `json:"symbol"`
    CutBlock IRBlockID `json:"cut_block"`
    CutInstruction int `json:"cut_instruction"`
    CutValue IRValueID `json:"cut_value"`
    DeclareInstruction int `json:"declare_instruction"`
    StoreInstruction int `json:"store_instruction"`
    StorePlace IRPlaceID `json:"store_place"`
    ConditionLoad int `json:"condition_load"`
    ConditionValue IRValueID `json:"condition_value"`
    PredicateInstruction int `json:"predicate_instruction"`
    Predicate IRValueID `json:"predicate"`
    TrueBlock IRBlockID `json:"true_block"`
    FalseBlock IRBlockID `json:"false_block"`
    ReturnBlock IRBlockID `json:"return_block"`
    ReturnLoad int `json:"return_load"`
    ReturnedValue IRValueID `json:"returned_value"`
}
type typedIRFocusedRootCutUnnamedTupleResult struct{
    Entry IRBlockID `json:"entry"`
    Types []IRTypeID `json:"type_ids"`
    Returns []typedIRFocusedRootCutUnnamedTupleReturn `json:"returns"`
    ErrorLocals []typedIRFocusedRootCutLocalErrorReceipt `json:"error_locals"`
}
type typedIRFocusedRootCutLocalErrorSource struct{
    owner *ast.IfStmt
    init *ast.AssignStmt
    call *ast.CallExpr
    lhs,condition,returned *ast.Ident
    predicate *ast.BinaryExpr
    ret *ast.ReturnStmt
    variable *types.Var
}
func typedIRFocusedRootCutUnnamedTupleProof(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,
    local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutUnnamedTupleResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutUnnamedTupleResult,error){return nil,fmt.Errorf("unproved private unnamed error tuple: %s",reason)}
    if p==nil||f==nil||plan==nil||plan.root==nil||plan.root.origin==nil||plan.root.owner==nil||plan.root.owner.Info==nil||plan.loop==nil||local==nil||local.LoopControl==nil||
        budget==nil||len(f.Results)<2||len(f.Results)>8||len(plan.sameOwnerErrors)==0||len(plan.errorReads)!=0||len(plan.readIndexes)!=0||
        f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||f.Entry==0||len(local.ErrorReads)!=len(plan.sameOwnerErrors)||len(local.TupleReturns)==0{
        return fail("exact independently checked structural tuple loop root")
    }
    sig,ok:=plan.root.origin.Type().(*types.Signature);errorName:=types.Universe.Lookup("error")
    if !ok||errorName==nil||sig.Results().Len()!=len(f.Results){return fail("exact checked unnamed tuple signature")}
    errType:=errorName.Type()
    last:=len(f.Results)-1
    proof:=&typedIRFocusedRootCutUnnamedTupleResult{Entry:f.Entry}
    resultSymbols:=map[IRSymbolID]bool{}
    for j,id:=range f.Results{
        object:=sig.Results().At(j)
        if id==0||int(id)>=len(p.Symbols)||resultSymbols[id]||object.Name()!=""||p.Symbols[id].Object!=object||
            p.Symbols[id].Global||p.Symbols[id].External||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[p.Symbols[id].Type].Go,object.Type())||types.Identical(object.Type(),errType)!=(j==last){
            return fail("exact unique final canonical error result")
        }
        if j!=last&&!typedIRArchiveRootCutInteger(object.Type())&&!types.Identical(object.Type(),types.Typ[types.Bool]){return fail("unproved non-scalar tuple result")}
        resultSymbols[id]=true;proof.Types=append(proof.Types,p.Symbols[id].Type)
    }
    info:=plan.root.owner.Info
    sources:=map[*types.Var]typedIRFocusedRootCutLocalErrorSource{}
    problem:=""
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if problem!=""{return false}
        if _,nested:=node.(*ast.FuncLit);nested{problem="unproved nested tuple return";return false}
        stmt,ok:=node.(*ast.IfStmt);if !ok||stmt.Init==nil{return true}
        init,ok:=stmt.Init.(*ast.AssignStmt);if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1{return true}
        lhs,ok:=ast.Unparen(init.Lhs[0]).(*ast.Ident);if !ok{return true}
        obj,ok:=info.Defs[lhs].(*types.Var);if !ok||!types.Identical(obj.Type(),errType){return true}
        call,ok:=ast.Unparen(init.Rhs[0]).(*ast.CallExpr);source:=plan.calls[call]
        if !ok||source.target==nil||sources[obj].variable!=nil||stmt.Else!=nil||stmt.Body==nil||len(stmt.Body.List)!=1{
            problem="unproved checked local error initialization";return false
        }
        cut,ok:=source.target.origin.Type().(*types.Signature)
        if !ok||cut.Results().Len()!=1||!types.Identical(cut.Results().At(0).Type(),errType){problem="unproved local error source cut signature";return false}
        predicate,ok:=ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
        if !ok||predicate.Op!=token.NEQ{problem="unproved checked local error nil test";return false}
        sampled,ok:=ast.Unparen(predicate.X).(*ast.Ident);nilID,ok2:=ast.Unparen(predicate.Y).(*ast.Ident)
        if !ok||!ok2||info.Uses[sampled]!=obj||info.Uses[nilID]!=types.Universe.Lookup("nil"){problem="different original sampled local error nil guard";return false}
        ret,ok:=stmt.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=len(f.Results){problem="unproved actual guarded error tuple return";return false}
        returned,ok:=ast.Unparen(ret.Results[last]).(*ast.Ident)
        if !ok||info.Uses[returned]!=obj{problem="different guarded local error source return";return false}
        sources[obj]=typedIRFocusedRootCutLocalErrorSource{stmt,init,call,lhs,sampled,returned,predicate,ret,obj}
        return true
    })
    if problem!=""||len(sources)==0||len(sources)>4{return fail("exact checked local source guard: "+problem)}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{if v,ok:=info.Uses[id].(*types.Var);ok&&sources[v].variable!=nil{
            source:=sources[v];if id!=source.condition&&id!=source.returned{problem="unproved original local error use";return false}
        }}
        return problem==""
    })
    if problem!=""{return fail(problem)}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail(e.Error())}
        for _,target:=range targets{if resultSymbols[target.Symbol]{return fail("unproved unnamed tuple result storage")}}
        for _,id:=range op.Results{if _,found:=points[id];found{return fail("different unique physical tuple value producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:at}}
    }}
    uses:=typedIRArchiveRootCutValueUses(f)
    callRows:=map[IRSpan]typedIRArchiveRootCutIRCallRow{}
    for _,row:=range local.Calls{sp:=IRSpan{File:f.File,Start:row.Site.Start,End:row.Site.End};if callRows[sp].Symbol!=0{return fail("different unique exact cut call")};callRows[sp]=row}
    fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    fieldSource:=map[IRSpan]typedIRArchiveRootCutField{}
    for expr,row:=range plan.fields{fieldSource[p.SpanNode(expr)]=row}
    for _,row:=range local.Fields{if row.Place==0||int(row.Place)>=len(f.Places)||fields[row.Place].field!=nil{return fail("different actual field place")};source:=fieldSource[f.Places[row.Place].Span];if source.field==nil{return fail("unproved actual field source")};fields[row.Place]=source}
    locals:=map[IRSymbolID]bool{}
    for _,id:=range f.Locals{if id==0||int(id)>=len(p.Symbols)||locals[id]{return fail("different actual local storage roster")};locals[id]=true}
    errorValues:=map[IRValueID]bool{}
    localByReturn:=map[IRSpan]typedIRFocusedRootCutLocalErrorReceipt{}
    for object,source:=range sources{
        symbol:=IRSymbolID(0)
        for id:=range locals{if p.Symbols[id].Object==object{if symbol!=0{return fail("different unique checked local error symbol")};symbol=id}}
        if symbol==0||p.Symbols[symbol].Global||p.Symbols[symbol].External||p.Symbols[symbol].Type!=proof.Types[last]{return fail("exact owned canonical local error symbol")}
        cut:=callRows[p.SpanNode(source.call)]
        if cut.Symbol==0||len(cut.Results)!=1||cut.Block==0||int(cut.Block)>=len(f.Blocks)||cut.Instruction<0||cut.Instruction>=len(f.Blocks[cut.Block].Instrs){
            return fail("exact actual local error cut")
        }
        cv:=cut.Results[0];if cv==0||int(cv)>=len(f.Values)||f.Values[cv].Type!=proof.Types[last]||uses[cv]!=1{return fail("sole exact cut error initialization")}
        rr:=typedIRFocusedRootCutLocalErrorReceipt{Symbol:symbol,CutBlock:cut.Block,CutInstruction:cut.Instruction,CutValue:cv,DeclareInstruction:-1,StoreInstruction:-1,ConditionLoad:-1,PredicateInstruction:-1,ReturnLoad:-1}
        for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
            targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail(e.Error())}
            for _,target:=range targets{if target.Symbol==symbol{
                if b.ID!=cut.Block||op.Span!=p.SpanNode(source.init){return fail("different local error storage source")}
                if op.Op==IRDeclare{
                    if rr.DeclareInstruction>=0||target.Place!=0||op.Symbol!=symbol||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=0||op.Type!=proof.Types[last]{return fail("exact local error declaration")}
                    rr.DeclareInstruction=at
                }else if op.Op==IRStore{
                    if rr.StoreInstruction>=0||target.Place==0||len(op.Places)!=1||len(op.Inputs)!=1||op.Inputs[0]!=cv||
                        f.Places[target.Place].Span!=p.SpanNode(source.lhs){return fail("exact sampled cut error storage")}
                    rr.StoreInstruction=at;rr.StorePlace=target.Place
                }else{return fail("unproved local error storage rewrite")}
            }}
            for _,plID:=range op.Places{
                if plID==0||int(plID)>=len(f.Places){return fail("different local error place")}
                pl:=f.Places[plID]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=symbol||op.Op==IRStore{continue}
                if op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||len(op.Results)!=1{return fail("unproved actual local error place use")}
                v:=op.Results[0]
                if v==0||int(v)>=len(f.Values)||uses[v]!=1||f.Values[v].Type!=proof.Types[last]||op.Span!=pl.Span{return fail("exact local error load source")}
                switch op.Span{
                case p.SpanNode(source.condition):
                    if rr.ConditionLoad>=0||b.ID!=cut.Block{return fail("exact source local error condition sample")};rr.ConditionLoad=at;rr.ConditionValue=v
                case p.SpanNode(source.returned):
                    if rr.ReturnLoad>=0{return fail("exact source local error return sample")};rr.ReturnLoad=at;rr.ReturnedValue=v;rr.ReturnBlock=b.ID
                default:return fail("unproved physical local error read")
                }
            }
        }}
        if rr.DeclareInstruction<=cut.Instruction||rr.StoreInstruction<=rr.DeclareInstruction||rr.ConditionLoad<=rr.StoreInstruction||
            rr.ReturnBlock==0||rr.ReturnLoad<0{return fail("exact cut/local error sampling chronology")}
        branch:=f.Blocks[rr.CutBlock].Term
        if branch.Kind!=IRBranch||branch.Span!=p.SpanNode(source.owner)||len(branch.Inputs)!=1||len(branch.Targets)!=2||branch.Targets[0]!=rr.ReturnBlock||branch.Targets[1]==rr.ReturnBlock{
            return fail("exact checked local error branch polarity")
        }
        incoming:=0
        for _,b:=range f.Blocks[1:]{for ordinal,target:=range b.Term.Targets{if target==rr.ReturnBlock{
            if b.ID!=rr.CutBlock||ordinal!=0||b.Term.Kind!=IRBranch{return fail("alternate incoming guarded local error return edge")};incoming++
        }}}
        if incoming!=1||f.Entry==rr.ReturnBlock{return fail("exact unique guarded local error return predecessor")}
        predicate:=branch.Inputs[0];point,ok:=points[predicate]
        if !ok||point.block!=rr.CutBlock||point.index<=rr.ConditionLoad||point.op.Op!=IRIsNil||point.op.Token!=token.NEQ||
            point.op.Span!=p.SpanNode(source.predicate)||len(point.op.Inputs)!=1||point.op.Inputs[0]!=rr.ConditionValue||
            len(point.op.Results)!=1||point.op.Results[0]!=predicate||uses[predicate]!=1{return fail("exact physical local error not-nil guard")}
        if predicate==0||int(predicate)>=len(f.Values)||f.Values[predicate].Type==0||int(f.Values[predicate].Type)>=len(p.Types)||
            point.op.Type!=f.Values[predicate].Type||!types.Identical(p.Types[f.Values[predicate].Type].Go,info.TypeOf(source.predicate))||
            !(types.Identical(info.TypeOf(source.predicate),types.Typ[types.Bool])||types.Identical(info.TypeOf(source.predicate),types.Typ[types.UntypedBool])){
            return fail("exact checked local error guard boolean type")
        }
        rr.PredicateInstruction=point.index;rr.Predicate=predicate;rr.TrueBlock=branch.Targets[0];rr.FalseBlock=branch.Targets[1]
        for _,v:=range []IRValueID{cv,rr.ConditionValue,rr.ReturnedValue}{if errorValues[v]{return fail("different unique local error SSA roster")};errorValues[v]=true}
        localByReturn[p.SpanNode(source.ret)]=rr;proof.ErrorLocals=append(proof.ErrorLocals,rr)
    }
    sort.Slice(proof.ErrorLocals,func(i,j int)bool{return proof.ErrorLocals[i].Symbol<proof.ErrorLocals[j].Symbol})
    reads:=map[IRSpan]typedIRArchiveRootCutErrorReadRow{}
    for _,row:=range local.ErrorReads{sp:=IRSpan{File:f.File,Start:row.Span.Start,End:row.Span.End};if reads[sp].Symbol!=0{return fail("duplicate same-owner return read")};reads[sp]=row}
    tuples:=map[IRSpan]typedIRArchiveRootCutTupleReturnReceipt{}
    for _,row:=range local.TupleReturns{sp:=IRSpan{File:f.File,Start:row.Span.Start,End:row.Span.End};if tuples[sp].Block!=0{return fail("duplicate checked tuple cut return")};tuples[sp]=row}
    returns:=map[IRSpan]*ast.ReturnStmt{}
    ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.ReturnStmt);ok{sp:=p.SpanNode(x);if returns[sp]!=nil{problem="duplicate original return"};returns[sp]=x};return problem==""})
    if problem!=""{return fail(problem)}
    seen:=map[IRSpan]bool{}
    usedReads,usedTuples,usedLocals:=0,0,0
    for _,b:=range f.Blocks[1:]{
        stmt:=returns[b.Term.Span]
        if b.Term.Kind!=IRReturn{if stmt!=nil{return fail("different actual source return terminator")};continue}
        if stmt==nil||seen[b.Term.Span]||b.Term.UseResultSlots||len(b.Term.Inputs)!=len(f.Results){return fail("exact original unnamed tuple return")};seen[b.Term.Span]=true
        rr:=typedIRFocusedRootCutUnnamedTupleReturn{Source:typedIRArchiveLocalIRSpan{Known:true,Start:b.Term.Span.Start,End:b.Term.Span.End},
            Block:b.ID,Values:append([]IRValueID(nil),b.Term.Inputs...)}
        for j,value:=range rr.Values{if value==0||int(value)>=len(f.Values)||!types.Identical(p.Types[f.Values[value].Type].Go,sig.Results().At(j).Type()){return fail("exact actual tuple result value types")}}
        value:=rr.Values[last]
        if tuple,ok:=tuples[b.Term.Span];ok{
            if tuple.Block!=b.ID||len(stmt.Results)!=1||len(tuple.Results)!=len(rr.Values){return fail("exact direct returned cut tuple")}
            for j,v:=range tuple.Results{if v!=rr.Values[j]||uses[v]!=1{return fail("different exact returned cut tuple value ordering")}}
            rr.Kind="direct_cut_tuple";rr.ErrorSource=tuple.CallSpan;usedTuples++
            if errorValues[value]{return fail("duplicate returned cut error value")};errorValues[value]=true
        }else{
            if len(stmt.Results)!=len(rr.Values){return fail("unproved explicit source tuple result")}
            errorExpr:=ast.Unparen(stmt.Results[last]);esp:=p.SpanNode(errorExpr)
            if id,ok:=errorExpr.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){esp=p.SpanNode(stmt.Results[last])}
            point,ok:=points[value]
            if !ok||point.block!=b.ID||point.op.Span!=esp||f.Values[value].Span!=esp||len(point.op.Results)!=1||point.op.Results[0]!=value||uses[value]!=1{return fail("exact terminal sampled error tuple expression")}
            after:=-1
            for j:=0;j<last;j++{var e error;after,e=typedIRArchiveRootCutArgument(p,f,info,stmt.Results[j],rr.Values[j],points,fields,b.ID,after,point.index);if e!=nil{return fail("different actual source scalar tuple result")}}
            rr.ErrorSource=typedIRArchiveLocalIRSpan{Known:true,Start:esp.Start,End:esp.End}
            id,ok:=errorExpr.(*ast.Ident);if !ok{return fail("unproved direct original error tuple expression")}
            switch {
            case info.Uses[id]==types.Universe.Lookup("nil"):
                if point.op.Op!=IRZero||point.op.Symbol!=0||point.op.Callee!=0||len(point.op.Inputs)!=0||len(point.op.Places)!=0||errorValues[value]{return fail("exact canonical nil tuple producer")}
                rr.Kind="canonical_nil";errorValues[value]=true
            case plan.sameOwnerErrors[id].object!=nil:
                read:=reads[esp]
                if read.Symbol==0||read.Value!=value||read.Block!=b.ID||read.Instruction!=point.index||read.Declaration!=plan.sameOwnerErrors[id].declaration||
                    point.op.Op!=IRLoad||len(point.op.Places)!=1||point.op.Places[0]!=read.Place||errorValues[value]{return fail("exact same-owner returned error tuple load")}
                rr.Kind="independent_error_read";rr.ErrorReadSymbol=read.Symbol;errorValues[value]=true;usedReads++
            default:
                entry,ok:=localByReturn[b.Term.Span]
                if !ok||entry.ReturnedValue!=value||entry.ReturnLoad!=point.index||entry.ReturnBlock!=b.ID||!errorValues[value]{return fail("unproved guarded sampled local error return")}
                rr.Kind="guarded_cut_local_error";rr.LocalSymbol=entry.Symbol;usedLocals++
            }
        }
        if e:=budget.spendReceipt(len(rr.Values)+4,rr.Kind);e!=nil{return nil,e};proof.Returns=append(proof.Returns,rr)
    }
    if len(seen)!=len(returns)||usedReads!=len(reads)||usedTuples!=len(tuples)||usedLocals!=len(sources){return fail("complete original actual tuple return census")}
    for _,v:=range f.Values[1:]{if v.Type!=0&&int(v.Type)<len(p.Types)&&types.Identical(p.Types[v.Type].Go,errType)&&!errorValues[v.ID]{return fail("unproved other canonical error SSA")}}
    return proof,nil
}

 