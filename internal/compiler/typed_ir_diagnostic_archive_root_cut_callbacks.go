package compiler

// Explicit caller-owned function formal only. The ordinary checked call
// is an observation of a source effect, never a provider, closure body,
// function-pointer escape, or executable callback grant.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchiveRootCutCallbackSource struct{
    call *ast.CallExpr
    fn,arg *ast.Ident
    formal,operand *types.Var
    ordinal int
    signature *types.Signature
    guard *ast.IfStmt
    assign *ast.AssignStmt
    local *types.Var
    def,condition,returned *ast.Ident
    conditionExpr *ast.BinaryExpr
    ret *ast.ReturnStmt
    next ast.Stmt
    loop ast.Stmt // direct lexical loop-tail guard only
}

func typedIRArchiveRootCutCallbackSignature(t types.Type)*types.Signature{
    if t==nil{return nil}
    sig,ok:=types.Unalias(t).(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=1||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type()){return nil}
    named,ok:=types.Unalias(sig.Params().At(0).Type()).(*types.Named)
    if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Parent()!=named.Obj().Pkg().Scope()||
        named.Obj().Pkg().Scope().Lookup(named.Obj().Name())!=named.Obj()||typedIRParamLen(named.TypeParams())!=0{return nil}
    rec,ok:=named.Underlying().(*types.Struct);if !ok||rec.NumFields()==0||rec.NumFields()>16{return nil}
    for i:=0;i<rec.NumFields();i++{
        f:=rec.Field(i);basic,ok:=types.Unalias(f.Type()).(*types.Basic)
        if !ok||f.Embedded()||f.Name()=="_"||basic.Info()&types.IsInteger==0{return nil}
    }
    return sig
}

func typedIRArchiveRootCutCallbackSources(decl *ast.FuncDecl,info *types.Info,root *types.Signature)(map[*ast.CallExpr]*typedIRArchiveRootCutCallbackSource,error){
    fail:=func(why string)(map[*ast.CallExpr]*typedIRArchiveRootCutCallbackSource,error){return nil,fmt.Errorf("unproved root caller callback: %s",why)}
    if decl==nil||decl.Body==nil||decl.Type==nil||decl.Type.Params==nil||info==nil||root==nil||root.Recv()==nil||root.Recv().Pkg()==nil||
        root.Results().Len()!=1||root.Results().At(0).Name()!=""||!types.Identical(root.Results().At(0).Type(),types.Universe.Lookup("error").Type()){return fail("exact unnamed canonical error root result")}
    formals:=map[*types.Var]int{}
    owned:=map[*types.Var]bool{}
    paramAt:=0
    for _,field:=range decl.Type.Params.List{
        for _,name:=range field.Names{
            v,ok:=info.Defs[name].(*types.Var)
            if !ok||v==nil||paramAt>=root.Params().Len()||root.Params().At(paramAt)!=v||!types.Identical(info.TypeOf(field.Type),v.Type()){return fail("different exact checked root formal declaration")}
            owned[v]=true
            if _,isFunction:=types.Unalias(v.Type()).Underlying().(*types.Signature);isFunction{
                if len(formals)>=4||typedIRArchiveRootCutCallbackSignature(v.Type())==nil{return fail("one concrete record to canonical error callback signature")}
                formals[v]=paramAt
            }
            paramAt++
        }
    }
    if paramAt!=root.Params().Len()||len(formals)==0{return fail("missing exact caller-owned function formal")}
    parents:=typedIRArchiveRootCutParents(decl.Body)
    nodes:=0;var problem string
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        if u,ok:=n.(*ast.UnaryExpr);ok&&u.Op==token.ARROW{problem="caller callback channel receive is not admitted";return false}
        nodes++;if nodes>4096{problem="bounded checked source node extent";return false}
        if id,ok:=n.(*ast.Ident);ok{
            if v,ok:=info.Defs[id].(*types.Var);ok&&v!=nil&&!v.IsField()&&v.Pkg()==root.Recv().Pkg()&&v.Parent()!=v.Pkg().Scope(){owned[v]=true}
        }
        return true
    })
    if problem!=""{return fail(problem)}
    callbacks:=map[*ast.CallExpr]*typedIRArchiveRootCutCallbackSource{}
    uses:=map[*ast.Ident]bool{}
    errorUses:=map[*types.Var]map[*ast.Ident]bool{}
    usedFormals:=map[*types.Var]bool{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        obj,selection,generic,kind:=typedIRArchiveDiagnosticCallObject(info,call.Fun)
        if kind!="indirect"{return true}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        v,vOK:=obj.(*types.Var);ordinal,formalOK:=formals[v]
        if !ok||!vOK||!formalOK||id!=call.Fun||info.Uses[id]!=v||selection!=nil||generic||call.Ellipsis.IsValid()||
            uses[id]||len(callbacks)>=16||len(call.Args)!=1{problem="exact checked indirect caller formal only";return false}
        sig:=typedIRArchiveRootCutCallbackSignature(v.Type())
        if sig==nil||!types.Identical(info.TypeOf(call.Fun),v.Type())||!types.Identical(info.TypeOf(call),sig.Results().At(0).Type()){
            problem="different source callback call signature/result";return false
        }
        arg,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
        av,avOK:=info.Uses[arg].(*types.Var)
        if !ok||arg!=call.Args[0]||!avOK||!owned[av]||!types.Identical(av.Type(),sig.Params().At(0).Type())||!types.Identical(info.TypeOf(arg),av.Type()){
            problem="exact checked callback record operand slot";return false
        }
        row:=&typedIRArchiveRootCutCallbackSource{call:call,fn:id,arg:arg,formal:v,operand:av,ordinal:ordinal,signature:sig}
        switch par:=parents[call].(type){
        case *ast.ReturnStmt:
            if len(par.Results)!=1||par.Results[0]!=call{problem="exact callback error result return";return false}
            row.ret=par
        case *ast.AssignStmt:
            if par.Tok!=token.DEFINE||len(par.Lhs)!=1||len(par.Rhs)!=1||par.Rhs[0]!=call{problem="exact callback guarded error definition";return false}
            def,ok:=par.Lhs[0].(*ast.Ident);local,localOK:=info.Defs[def].(*types.Var)
            guard,guardOK:=parents[par].(*ast.IfStmt)
            if !ok||!localOK||local==nil||!owned[local]||!types.Identical(local.Type(),types.Universe.Lookup("error").Type())||
                !guardOK||guard.Init!=par||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{problem="exact callback guarded canonical error result";return false}
            cond,ok:=guard.Cond.(*ast.BinaryExpr)
            if !ok||cond.Op!=token.NEQ{problem="exact callback nil error guard";return false}
            lhs,lOK:=cond.X.(*ast.Ident);rhs,rOK:=cond.Y.(*ast.Ident)
            ret,retOK:=guard.Body.List[0].(*ast.ReturnStmt)
            if !lOK||!rOK||info.Uses[lhs]!=local||info.Uses[rhs]!=types.Universe.Lookup("nil")||!retOK||len(ret.Results)!=1{
                problem="exact callback nil guard and return source";return false
            }
            rid,ok:=ret.Results[0].(*ast.Ident)
            if !ok||info.Uses[rid]!=local||errorUses[local]!=nil{problem="exact callback returned guarded error identity";return false}
            row.guard,row.assign,row.local,row.def,row.condition,row.returned,row.conditionExpr,row.ret=guard,par,local,def,lhs,rid,cond,ret
            if block,ok:=parents[guard].(*ast.BlockStmt);ok{for i,stmt:=range block.List{if stmt==guard{
                if i+1<len(block.List){row.next=block.List[i+1]}else{switch parent:=parents[block].(type){case *ast.RangeStmt:if parent.Body==block{row.loop=parent};case *ast.ForStmt:if parent.Body==block{row.loop=parent}}}
            }}}
            errorUses[local]=map[*ast.Ident]bool{lhs:true,rid:true}
        default:problem="callback error result must be directly returned or exactly nil-guarded";return false
        }
        uses[id]=true;usedFormals[v]=true;callbacks[call]=row
        return true
    })
    if problem!=""{return fail(problem)}
    if len(callbacks)==0||len(usedFormals)!=len(formals){return fail("complete used caller-owned callback formal roster")}
    errorCount:=map[*types.Var]int{}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        id,ok:=n.(*ast.Ident);if !ok{return true}
        v,ok:=info.Uses[id].(*types.Var);if !ok{return true}
        if _,ok:=formals[v];ok&&!uses[id]{problem="caller callback formal reassignment, alias or escape";return false}
        if allow:=errorUses[v];allow!=nil{if !allow[id]{problem="callback local error escapes exact guard/return";return false};errorCount[v]++}
        return true
    })
    if problem!=""{return fail(problem)}
    for local:=range errorUses{if errorCount[local]!=2{return fail("complete callback guarded error source uses")}}
    return callbacks,nil
}

type typedIRArchiveRootCutCallbackRow struct{
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    FormalIndex int `json:"formal_index"`
    FormalSymbol IRSymbolID `json:"formal_symbol"`
    CalleePlace IRPlaceID `json:"callee_place"`
    CalleeValue IRValueID `json:"callee_value"`
    ArgumentPlace IRPlaceID `json:"argument_place"`
    ArgumentValue IRValueID `json:"argument_value"`
    Result IRValueID `json:"result"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Signature string `json:"signature"`
    ResultUse string `json:"result_use"`
    ErrorSlot IRSymbolID `json:"error_slot,omitempty"`
    ErrorStorePlace IRPlaceID `json:"error_store_place,omitempty"`
    GuardPlace IRPlaceID `json:"guard_place,omitempty"`
    GuardValue IRValueID `json:"guard_value,omitempty"`
    ReturnPlace IRPlaceID `json:"return_place,omitempty"`
    TrueBlock IRBlockID `json:"true_block,omitempty"`
    FalseBlock IRBlockID `json:"false_block,omitempty"`
    JoinBlock IRBlockID `json:"join_block,omitempty"`
    CallerOwned bool `json:"caller_owned"`
    ExecutionAuthority bool `json:"execution_authority"`
}

func typedIRArchiveRootCutCallbackOwnedSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,object *types.Var,group []IRSymbolID)(IRSymbolID,bool){
    if p==nil||b==nil||b.Program!=p||f==nil||object==nil{return 0,false}
    id:=b.locals[f.Instance][object]
    if id==0||int(id)>=len(p.Symbols){return 0,false}
    s:=p.Symbols[id]
    if s.ID!=id||s.Object!=object||s.Kind!=IRSymbolVar||s.Package!=f.Package||s.Global||s.External||s.Type==0||int(s.Type)>=len(p.Types)||
        !types.Identical(p.Types[s.Type].Go,object.Type()){return 0,false}
    selected:=0;seen:=map[IRSymbolID]bool{}
    for _,row:=range group{if row==id{selected++}}
    for _,g:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
        for _,candidate:=range g{if candidate!=0{if int(candidate)>=len(p.Symbols){return 0,false};seen[candidate]=true}}
    }
    matches:=0;for candidate:=range seen{if p.Symbols[candidate].Object==object{matches++}}
    return id,selected==1&&matches==1
}
func typedIRArchiveRootCutCallbackSlotPlace(p *IRProgram,f *IRFunction,id IRPlaceID,symbol IRSymbolID,span IRSpan)bool{
    if id==0||int(id)>=len(f.Places)||symbol==0||int(symbol)>=len(p.Symbols){return false}
    pl:=f.Places[id]
    return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==symbol&&pl.Type==p.Symbols[symbol].Type&&pl.Span==span&&
        pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
}
func typedIRArchiveRootCutCallbackNeutralMetadata(op IRInstr)bool{
    return op.Closure==0&&op.DeclaringReceiver==0&&op.Index==0&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault
}
func typedIRArchiveRootCutCallbackValueUses(f *IRFunction)map[IRValueID]int{
    uses:=typedIRArchiveRootCutValueUses(f)
    if f==nil{return uses}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,c:=range op.SelectCases{
        if c.Channel!=0{uses[c.Channel]++};if c.Send!=0{uses[c.Send]++}
    }}}
    return uses
}
func typedIRArchiveRootCutCallbackPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,s *typedIRArchiveRootCutCallbackSource,
    block IRBlockID,index int,op IRInstr,points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,loops ...*typedIRArchiveRootCutLoopPhysical)(typedIRArchiveRootCutCallbackRow,error){
    fail:=func(why string)(typedIRArchiveRootCutCallbackRow,error){return typedIRArchiveRootCutCallbackRow{},fmt.Errorf("unproved physical caller callback: %s",why)}
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&types.Identical(p.Types[id].Go,t)}
    value:=func(id IRValueID,t types.Type,source IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==source&&same(f.Values[id].Type,t)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||info==nil||s==nil||s.signature==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs)||
        !typedIRArchiveRootCutCallbackNeutralMetadata(op)||op.Op!=IRCall||op.Span!=p.SpanNode(s.call)||op.Symbol!=0||op.Instance!=0||op.Callee==0||op.Receiver!=0||op.Ellipsis||op.Spread||len(op.FieldPath)!=0||len(op.Places)!=0||
        op.Constant!=nil||op.Token!=token.ILLEGAL||op.BoundMask!=0||!same(op.Type,s.signature)||len(op.Inputs)!=1||len(op.Results)!=1{
        return fail("exact ordinary indirect callback instruction/signature")
    }
    ref,ok:=b.Graph.Resolve(f.Instance,s.call.Fun)
    if !ok||ref.Kind!=typedIRIndirectFunction||ref.Origin!=nil||ref.Instance!=0||ref.Closure!=0||ref.Selection!=nil||ref.DynamicInterface||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||ref.Indirect||
        ref.Signature==nil||!types.Identical(ref.Signature,s.signature)||s.ordinal<0||s.ordinal>=len(f.Params){return fail("exact actual checked indirect graph binding")}
    sym,ok:=typedIRArchiveRootCutCallbackOwnedSlot(p,b,f,s.formal,f.Params)
    if !ok||f.Params[s.ordinal]!=sym{return fail("exact canonical caller callback formal slot")}
    callee,ok:=points[op.Callee]
    if !ok||!typedIRArchiveRootCutCallbackNeutralMetadata(callee.op)||callee.op.Token!=token.ILLEGAL||callee.op.Constant!=nil||callee.op.Receiver!=0||len(callee.op.FieldPath)!=0||callee.op.BoundMask!=0||callee.op.Spread||callee.op.Ellipsis||callee.block!=block||callee.index<0||callee.index>=index||callee.op.Op!=IRLoad||len(callee.op.Places)!=1||len(callee.op.Inputs)!=0||len(callee.op.Results)!=1||
        callee.op.Results[0]!=op.Callee||callee.op.Type!=p.Symbols[sym].Type||callee.op.Symbol!=0||callee.op.Callee!=0||callee.op.Instance!=0||
        callee.op.Span!=p.SpanNode(s.fn)||!value(op.Callee,s.formal.Type(),p.SpanNode(s.fn))||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,callee.op.Places[0],sym,p.SpanNode(s.fn)){return fail("exact sampled caller callback formal before arguments")}
    argSlot,argOwned:=typedIRArchiveRootCutCallbackOwnedSlot(p,b,f,s.operand,append(append([]IRSymbolID{},f.Params...),f.Locals...))
    if !argOwned{return fail("exact canonical callback argument local/formal slot")}
    arg:=op.Inputs[0];last,e:=typedIRArchiveRootCutArgument(p,f,info,s.arg,arg,points,fields,block,callee.index,index)
    at,ok:=points[arg]
    if e!=nil||!ok||!typedIRArchiveRootCutCallbackNeutralMetadata(at.op)||at.op.Token!=token.ILLEGAL||at.op.Constant!=nil||at.op.Symbol!=0||at.op.Callee!=0||at.op.Instance!=0||at.op.Receiver!=0||len(at.op.FieldPath)!=0||at.op.BoundMask!=0||at.op.Spread||at.op.Ellipsis||last!=at.index||at.op.Op!=IRLoad||len(at.op.Places)!=1||!same(at.op.Type,s.operand.Type())||!typedIRArchiveRootCutCallbackSlotPlace(p,f,at.op.Places[0],argSlot,p.SpanNode(s.arg))||!value(arg,s.operand.Type(),p.SpanNode(s.arg)){return fail("exact checked callback record operand sample/order")}
    result:=op.Results[0];errType:=types.Universe.Lookup("error").Type()
    uses:=typedIRArchiveRootCutCallbackValueUses(f)
    if !value(result,errType,p.SpanNode(s.call))||uses[result]!=1||uses[op.Callee]!=1||uses[arg]!=1{return fail("exact sole caller callback sample, operand and error result uses")}
    row:=typedIRArchiveRootCutCallbackRow{FormalIndex:s.ordinal,FormalSymbol:sym,CalleePlace:callee.op.Places[0],CalleeValue:op.Callee,
        ArgumentPlace:at.op.Places[0],ArgumentValue:arg,Result:result,Block:block,Instruction:index,CallerOwned:true}
    term:=f.Blocks[block].Term
    if s.guard==nil{
        if s.ret==nil||index+1!=len(f.Blocks[block].Instrs)||term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=result||len(term.Targets)!=0||
            term.Span!=p.SpanNode(s.ret){return fail("exact directly returned callback error")}
        row.ResultUse="direct_error_return";return row,nil
    }
    var loop typedIRArchiveRootCutLoopRow
    if s.next==nil{
        if s.loop==nil||len(loops)!=1||loops[0]==nil{return fail("unproved callback guard lexical continuation")}
        loop=loops[0].bySource[s.loop]
        if loop.NaturalTail==0{return fail("unproved callback loop-tail continuation")}
    }
    local,ok:=typedIRArchiveRootCutCallbackOwnedSlot(p,b,f,s.local,f.Locals)
    if !ok||index+5!=len(f.Blocks[block].Instrs){return fail("exact callback guarded local error slot/setup")}
    ops:=f.Blocks[block].Instrs
    decl,store,load,cond:=ops[index+1],ops[index+2],ops[index+3],ops[index+4]
    plain:=func(op IRInstr)bool{return typedIRArchiveRootCutCallbackNeutralMetadata(op)&&op.Callee==0&&op.Instance==0&&op.Receiver==0&&!op.Ellipsis&&!op.Spread&&len(op.FieldPath)==0&&op.Constant==nil&&op.BoundMask==0}
    assignSpan:=p.SpanNode(s.assign)
    if !plain(decl)||decl.Token!=token.ILLEGAL||!plain(store)||store.Token!=token.ILLEGAL||decl.Op!=IRDeclare||decl.Symbol!=local||decl.Type!=p.Symbols[local].Type||decl.Span!=assignSpan||len(decl.Inputs)!=0||len(decl.Results)!=0||len(decl.Places)!=0||
        store.Op!=IRStore||store.Type!=0||store.Symbol!=0||store.Span!=assignSpan||len(store.Inputs)!=1||store.Inputs[0]!=result||len(store.Results)!=0||len(store.Places)!=1||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,store.Places[0],local,p.SpanNode(s.def)){return fail("exact immediate callback error declaration and sole initialized store")}
    if !plain(load)||load.Symbol!=0||load.Token!=token.ILLEGAL||load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||len(load.Inputs)!=0||load.Type!=p.Symbols[local].Type||load.Span!=p.SpanNode(s.condition)||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,load.Places[0],local,p.SpanNode(s.condition))||!value(load.Results[0],errType,p.SpanNode(s.condition))||uses[load.Results[0]]!=1{
        return fail("exact sampled initialized callback guard error")}
    checkedBool:=info.TypeOf(s.conditionExpr)
    if checkedBool==nil||!(types.Identical(checkedBool,types.Typ[types.Bool])||types.Identical(checkedBool,types.Typ[types.UntypedBool]))||
        !plain(cond)||cond.Symbol!=0||cond.Op!=IRIsNil||cond.Token!=token.NEQ||cond.Span!=p.SpanNode(s.conditionExpr)||len(cond.Inputs)!=1||cond.Inputs[0]!=load.Results[0]||len(cond.Places)!=0||len(cond.Results)!=1||
        !same(cond.Type,checkedBool)||!value(cond.Results[0],checkedBool,p.SpanNode(s.conditionExpr))||uses[cond.Results[0]]!=1||
        term.Kind!=IRBranch||term.UseResultSlots||term.Span!=p.SpanNode(s.guard)||len(term.Inputs)!=1||term.Inputs[0]!=cond.Results[0]||len(term.Targets)!=2{return fail("exact nonnil callback guard predicate and branch")}
    yes,no:=term.Targets[0],term.Targets[1]
    if yes==0||no==0||yes==no||yes==block||no==block||int(yes)>=len(f.Blocks)||int(no)>=len(f.Blocks){return fail("exact callback guard arms")}
    y,n:=f.Blocks[yes],f.Blocks[no]
    if len(y.Instrs)!=1||len(n.Instrs)!=0||n.Term.Kind!=IRJump||n.Term.UseResultSlots||len(n.Term.Inputs)!=0||len(n.Term.Targets)!=1||n.Term.Span!=p.SpanNode(s.guard){return fail("exact callback false continuation and true return arm")}
    rl:=y.Instrs[0]
    if !plain(rl)||rl.Symbol!=0||rl.Token!=token.ILLEGAL||rl.Op!=IRLoad||len(rl.Inputs)!=0||len(rl.Places)!=1||len(rl.Results)!=1||rl.Type!=p.Symbols[local].Type||rl.Span!=p.SpanNode(s.returned)||
        !typedIRArchiveRootCutCallbackSlotPlace(p,f,rl.Places[0],local,p.SpanNode(s.returned))||!value(rl.Results[0],errType,p.SpanNode(s.returned))||uses[rl.Results[0]]!=1||
        y.Term.Kind!=IRReturn||y.Term.UseResultSlots||len(y.Term.Inputs)!=1||y.Term.Inputs[0]!=rl.Results[0]||len(y.Term.Targets)!=0||y.Term.Span!=p.SpanNode(s.ret){
        return fail("exact returned sampled guarded callback error")}
    join:=n.Term.Targets[0]
    if join==0||join==yes||join==no||join==block||int(join)>=len(f.Blocks){return fail("exact callback false join")}
    uniquePred:=func(target,from IRBlockID)bool{
        hits:=0;for _,b:=range f.Blocks[1:]{for _,t:=range b.Term.Targets{if t==target{if b.ID!=from{return false};hits++}}};return hits==1
    }
    j:=f.Blocks[join]
    continuation:=false
    if s.next!=nil{
        nextSpan:=p.SpanNode(s.next);first:=j.Term.Span
        if len(j.Instrs)>0{first=j.Instrs[0].Span}
        continuation=first.File==nextSpan.File&&first.File!=0&&first.Start>=nextSpan.Start&&first.End<=nextSpan.End
    }else{
        continuation=join==loop.NaturalTail&&len(j.Instrs)==0&&j.Term.Kind==IRJump&&!j.Term.UseResultSlots&&j.Term.Span==p.SpanNode(s.loop)&&len(j.Term.Inputs)==0&&len(j.Term.Targets)==1&&j.Term.Targets[0]==loop.Latch
    }
    if !continuation||!uniquePred(yes,block)||!uniquePred(no,block)||!uniquePred(join,no){
        return fail("exact callback false lexical continuation/CFG predecessors")}
    row.ResultUse="guarded_error_return";row.ErrorSlot=local;row.ErrorStorePlace=store.Places[0];row.GuardPlace=load.Places[0];row.GuardValue=load.Results[0];row.ReturnPlace=rl.Places[0];row.TrueBlock=yes;row.FalseBlock=no;row.JoinBlock=join
    return row,nil
}

func typedIRArchiveRootCutCallbackStorage(p *IRProgram,f *IRFunction,rows []typedIRArchiveRootCutCallbackRow,loops ...*typedIRArchiveRootCutLoopPhysical)error{
    fail:=func()error{return fmt.Errorf("unproved physical caller callback storage census")}
    if p==nil||f==nil||len(rows)==0{return fail()}
    formal,errors:=map[IRSymbolID]bool{},map[IRSymbolID]bool{}
    places:=map[IRPlaceID]IRSymbolID{};expectedLoads:=map[IRPlaceID]bool{};expectedStores:=map[IRPlaceID]bool{}
    add:=func(place IRPlaceID,symbol IRSymbolID,store bool)bool{
        if place==0||symbol==0||places[place]!=0{return false}
        places[place]=symbol;if store{expectedStores[place]=true}else{expectedLoads[place]=true};return true
    }
    for _,row:=range rows{
        formal[row.FormalSymbol]=true
        if !add(row.CalleePlace,row.FormalSymbol,false){return fail()}
        if row.ErrorSlot!=0{
            if errors[row.ErrorSlot]||formal[row.ErrorSlot]||!add(row.ErrorStorePlace,row.ErrorSlot,true)||!add(row.GuardPlace,row.ErrorSlot,false)||!add(row.ReturnPlace,row.ErrorSlot,false){return fail()}
            errors[row.ErrorSlot]=true
        }
    }
    for _,pl:=range f.Places[1:]{
        if formal[pl.Symbol]||errors[pl.Symbol]{if pl.Kind!=IRPlaceSymbol||places[pl.ID]!=pl.Symbol{return fail()}}
    }
    declared:=map[IRSymbolID]int{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if len(op.SelectCases)!=0||op.SelectDefault{return fail()}
        switch op.Op{
        case IRRangeInit,IRRangeNext:
            if len(loops)!=1||loops[0]==nil||!loops[0].rangeOps[typedIRRootCutLoopPoint{block.ID,i}]{return fail()}
        case IRChanSend,IRChanRecv,IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit,IRRangeFuncCall,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRMakeClosure,IRCallInterface,IRFuncRef:return fail()}
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return e}
        for _,target:=range targets{
            if formal[target.Symbol]{return fail()}
            if errors[target.Symbol]&&target.Place==0{if op.Op!=IRDeclare{return fail()};declared[target.Symbol]++}
        }
        for _,place:=range op.Places{
            if places[place]==0{continue}
            if len(op.Places)!=1{return fail()}
            if op.Op==IRLoad&&expectedLoads[place]{delete(expectedLoads,place)}else if op.Op==IRStore&&expectedStores[place]{delete(expectedStores,place)}else{return fail()}
        }
    }}
    if len(expectedLoads)!=0||len(expectedStores)!=0{return fail()}
    for symbol:=range errors{if declared[symbol]!=1{return fail()}}
    return nil
}
