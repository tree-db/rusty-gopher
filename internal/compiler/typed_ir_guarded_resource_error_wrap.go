package compiler

// A bounded source/typed-IR receipt for one explicit selected resource
// returned-error wrapping shape. The existing ordinary error formatter
// must not infer that an arbitrary returned error is nonnil, or that a
// local interface contains the native text-error family merely from its
// static error type. Only the exact original selected resource Get
// outcome, sole local assignment, actual true nil-guard path, sampled
// returned Errorf argument and final source-owned canonical root bind.
//
// The early proof is provisional: no provider, method key, source-use,
// startup/effect or dynamic family is registered by this file.

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

const typedIRGuardedResourceErrorWrapMode = "direct_guarded_selected_resource_error"

type typedIRGuardedResourceErrorWrapSite struct {
    function *IRFunction
    caller *Package
    get *typedIRManualResourceSite
    slot typedIRManualResourceSlot
    assign *ast.AssignStmt
    guard *ast.IfStmt
    returned *ast.ReturnStmt
    errorf *ast.CallExpr
    condition *ast.BinaryExpr
    guardName,wrapName *ast.Ident
    declare,store int
    storePlace,guardPlace,wrapPlace IRPlaceID
    guardLoad,guardTest,wrapLoad typedIRStaticCallablePosition
    errorBlock IRBlockID
    callBlock IRBlockID
    callIndex int
    call IRInstr
    pack typedIRStaticCallablePosition
    wrapIndex int
    boxed,loaded IRValueID
    forwards []IRValueID // exact immutable interface-only SSA chain from pack to load
    format string
    pieces []typedIRFmtPiece // original parse, with actual single %w
}

type typedIRGuardedResourceErrorWrapProof struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    resource *typedIRManualResourcePlan
    mode string
    errorf *types.Func
    rootSpec typedIRManualResourceErrorRootSpec
    root *types.Var
    sites []*typedIRGuardedResourceErrorWrapSite
}

// Actual direct normalized variadic Errorf source site. This is not the
// nonvariadic external-function receipt, not a new wrapping renderer,
// and not a substitute for the final existing q/stock Errorf proof.
func typedIRGuardedResourceErrorfExpression(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    block IRBlockID,index int,origin *types.Func)(*Package,*ast.CallExpr,error){
    fail:=func()(*Package,*ast.CallExpr,error){return nil,nil,fmt.Errorf("different actual guarded resource Errorf call source")}
    if !typedIRDirectDependencyCallContext(b,f,block,index,origin)||p!=b.Program||
        !p.StockPaths[origin.Pkg().Path()]||p.packageIDs[origin.Pkg()]!=0||b.Graph.packages[origin.Pkg()]!=nil{return fail()}
    i:=f.Blocks[block].Instrs[index]
    if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||i.Callee!=0||
        i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
        len(i.Places)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||
        i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||
        len(i.Inputs)!=2||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types)||
        i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
    symbol:=p.Symbols[i.Symbol]
    inst:=b.Graph.Instance(i.Instance)
    actual,ok:=b.Graph.concreteOrigin(origin,nil)
    declared,_:=origin.Type().(*types.Signature)
    if symbol.ID!=i.Symbol||symbol.Object!=origin||symbol.Kind!=IRSymbolFunc||symbol.Package!=0||
        !symbol.External||!symbol.Global||p.symbolIDs[origin]!=i.Symbol||p.Function(i.Symbol)!=nil||
        !ok||actual!=i.Instance||inst==nil||inst.ID!=i.Instance||inst.Origin!=origin||
        !inst.External||inst.InitOwner||inst.Package!=nil||inst.Decl!=nil||inst.Manual!=nil||
        len(inst.Args)!=0||inst.Signature==nil||declared==nil||!types.Identical(inst.Signature,declared)||
        b.functions[inst.ID]!=i.Symbol||
        !irStdSignature(declared,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},
            []types.Type{types.Universe.Lookup("error").Type()}){return fail()}
    sig:=typedIRStockCallableSignature(p.Types[i.Type].Go)
    if sig==nil||!typedIRStockBoundSignatureMatches(declared,sig)||sig.Params().Len()!=2||sig.Results().Len()!=1{return fail()}
    for j,id:=range i.Inputs{
        t,err:=irInterfaceValueType(p,f,id);if err!=nil{return nil,nil,err}
        if !types.Identical(t,sig.Params().At(j).Type()){return fail()}
    }
    t,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,nil,err}
    if !types.Identical(t,sig.Results().At(0).Type()){return fail()}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.AST==nil||file.Source==nil||file.Package!=f.Package||
        p.fileIDs[file.AST]!=i.Span.File{return fail()}
    var found *ast.CallExpr
    var caller *Package
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        x,ok:=n.(*ast.CallExpr);if !ok||p.SpanNode(x)!=i.Span{return true}
        source,owner:=typedIRMethodSiteSourceOwner(b,f,x)
        if source!=nil&&owner==b.Graph.Instance(f.Instance){found=x;caller=source;count++}
        return true
    })
    if count!=1||caller==nil||caller.Info==nil||found==nil||found.Ellipsis.IsValid()||
        len(found.Args)<1||caller!=p.SourcePackage(f.Package)||
        typedIRStockRootExprObject(found.Fun,caller.Info)!=origin{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,found.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance!=inst.ID||
        ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
        ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||ref.Indirect||
        ref.DynamicInterface||ref.Signature==nil||!types.Identical(ref.Signature,declared){return fail()}
    imports:=0
    for _,dep:=range caller.Type.Imports(){if dep==origin.Pkg(){imports++}}
    if imports!=1{return fail()}
    return caller,found,nil
}

// Only the actual single source %w from a local variable declared by
// an immediately preceding direct selected Get tuple is a candidate.
// Other source Errorf calls retain the existing ordinary proof; no
// inference from static type or from a source identifier spelling.
func typedIRGuardedResourceSourcePair(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    caller *Package,call *ast.CallExpr,wrapped int,member *typedIRManualResourceMember)(
    *ast.AssignStmt,*ast.IfStmt,*ast.ReturnStmt,*ast.CallExpr,*ast.Ident,*ast.Ident,*ast.Ident,*ast.BinaryExpr,*types.Var,bool,error){
    none:=func()(*ast.AssignStmt,*ast.IfStmt,*ast.ReturnStmt,*ast.CallExpr,*ast.Ident,*ast.Ident,*ast.Ident,*ast.BinaryExpr,*types.Var,bool,error){
        return nil,nil,nil,nil,nil,nil,nil,nil,nil,false,nil
    }
    fail:=func()(*ast.AssignStmt,*ast.IfStmt,*ast.ReturnStmt,*ast.CallExpr,*ast.Ident,*ast.Ident,*ast.Ident,*ast.BinaryExpr,*types.Var,bool,error){
        return nil,nil,nil,nil,nil,nil,nil,nil,nil,false,fmt.Errorf("unproved actual guarded selected resource error source pair")
    }
    if p==nil||b==nil||f==nil||f.Body==nil||f.Decl==nil||f.Body!=f.Decl.Body||f.Closure!=0||
        caller==nil||caller.Info==nil||call==nil||member==nil||wrapped<0||wrapped+1>=len(call.Args){return none()}
    wrapName,_:=ast.Unparen(call.Args[wrapped+1]).(*ast.Ident)
    if wrapName==nil{return none()}
    variable,_:=caller.Info.Uses[wrapName].(*types.Var)
    if variable==nil||variable.Pkg()!=caller.Type||variable.Parent()==caller.Type.Scope()||
        !types.Identical(variable.Type(),types.Universe.Lookup("error").Type()){return none()}
    var assign *ast.AssignStmt
    var getCall *ast.CallExpr
    var guard *ast.IfStmt
    var returned *ast.ReturnStmt
    var assignedName,guardName *ast.Ident
    var condition *ast.BinaryExpr
    candidates:=0
    bad:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if bad{return false}
        if _,lit:=n.(*ast.FuncLit);lit{return false}
        body,ok:=n.(*ast.BlockStmt);if !ok{return true}
        for j,stmt:=range body.List{
            a,ok:=stmt.(*ast.AssignStmt)
            if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=2||len(a.Rhs)!=1{continue}
            errName,_:=ast.Unparen(a.Lhs[1]).(*ast.Ident)
            x,_:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
            if errName==nil||caller.Info.Defs[errName]!=variable||x==nil{continue}
            ref,ok:=b.Graph.Resolve(f.Instance,x.Fun)
            if !ok||ref.Origin!=member.Origin{continue}
            candidates++
            if candidates!=1||j+1>=len(body.List){bad=true;return false}
            branch,_:=body.List[j+1].(*ast.IfStmt)
            if branch==nil||branch.Init!=nil||branch.Else!=nil||branch.Body==nil||len(branch.Body.List)!=1{
                bad=true;return false
            }
            r,_:=branch.Body.List[0].(*ast.ReturnStmt)
            c,_:=ast.Unparen(branch.Cond).(*ast.BinaryExpr)
            if r==nil||len(r.Results)!=1||ast.Unparen(r.Results[0])!=call||c==nil||c.Op!=token.NEQ{
                bad=true;return false
            }
            var name *ast.Ident
            if caller.Info.Types[ast.Unparen(c.Y)].IsNil(){name,_=ast.Unparen(c.X).(*ast.Ident)}
            if caller.Info.Types[ast.Unparen(c.X)].IsNil(){name,_=ast.Unparen(c.Y).(*ast.Ident)}
            if name==nil||caller.Info.Uses[name]!=variable{bad=true;return false}
            assign,getCall,guard,returned,assignedName,guardName,condition=a,x,branch,r,errName,name,c
        }
        return true
    })
    if candidates==0{return none()}
    if bad||candidates!=1||assign==nil||getCall==nil||guard==nil||returned==nil{return fail()}
    // Whole checked local lexical object use census, not the textual
    // name err. Exactly the two actual source samples; no address,
    // closure capture, reset, extra store or other interface observer.
    uses:=0
    for id,obj:=range caller.Info.Uses{if obj==variable{
        if id!=guardName&&id!=wrapName{return fail()};uses++
    }}
    if uses!=2{return fail()}
    return assign,guard,returned,getCall,assignedName,guardName,wrapName,condition,variable,true,nil
}

func typedIRGuardedResourceTermUse(f *IRFunction,value IRValueID,block IRBlockID)bool{
    if f==nil||value==0||block==0||int(block)>=len(f.Blocks){return false}
    count:=0
    for _,row:=range f.Blocks[1:]{
        for _,op:=range row.Instrs{
            if op.Callee==value{return false}
            for _,id:=range op.Inputs{if id==value{return false}}
        }
        for _,id:=range row.Term.Inputs{if id==value{
            if row.ID!=block{return false};count++
        }}
    }
    for _,place:=range f.Places[1:]{if place.Base==value||place.Index==value{return false}}
    return count==1
}

// One actual original nonescaping local error cell and its exact
// declaration/store/two sampled loads. The source-side census alone
// is not authorization to omit other physical places or writes.
func typedIRGuardedResourceCellCensus(f *IRFunction,slot typedIRManualResourceSlot,
    getBlock IRBlockID,declare,store int,storePlace,guardPlace,wrapPlace IRPlaceID,
    guardLoad,wrapLoad typedIRStaticCallablePosition)bool{
    if f==nil||slot.function!=f||slot.symbol==0||storePlace==0||guardPlace==0||wrapPlace==0||
        storePlace==guardPlace||storePlace==wrapPlace||guardPlace==wrapPlace{return false}
    for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,id:=range ids{if id==slot.symbol{return false}}
    }
    if f.Receiver==slot.symbol{return false}
    expected:=map[IRPlaceID]typedIRStaticCallablePosition{
        storePlace:{block:getBlock,index:store},guardPlace:guardLoad,wrapPlace:wrapLoad,
    }
    for _,place:=range f.Places[1:]{
        if place.Symbol==slot.symbol{
            if place.Kind!=IRPlaceSymbol{return false}
            if _,ok:=expected[place.ID];!ok{return false}
        }
        if _,ok:=expected[place.Parent];ok{return false}
    }
    declCount:=0
    seen:=map[IRPlaceID]int{}
    for _,row:=range f.Blocks[1:]{for index,i:=range row.Instrs{
        at:=typedIRStaticCallablePosition{block:row.ID,index:index}
        if i.Symbol==slot.symbol{
            if i.Op!=IRDeclare||row.ID!=getBlock||index!=declare{return false}
            declCount++
        }
        for _,id:=range i.Places{
            want,ok:=expected[id];if !ok{continue}
            op:=IRLoad;if id==storePlace{op=IRStore}
            if at!=want||i.Op!=op||len(i.Places)!=1{return false}
            seen[id]++
        }
    }}
    if declCount!=1||len(seen)!=3{return false}
    for id:=range expected{if seen[id]!=1{return false}}
    return true
}

// The actual pin source constant and normalized variadic pack remain
// subject to the independent existing q format proof. Here bind the
// same physical immutable producer and exact actual wrapped argument.
func typedIRGuardedResourceFormat(p *IRProgram,f *IRFunction,caller *Package,call *ast.CallExpr,
    value IRValueID,use,pack typedIRStaticCallablePosition,text string)bool{
    if caller==nil||caller.Info==nil||call==nil||len(call.Args)==0{return false}
    expr:=ast.Unparen(call.Args[0])
    cv:=caller.Info.Types[expr].Value
    if cv==nil||cv.Kind()!=constant.String||constant.StringVal(cv)!=text{return false}
    seen:=map[IRValueID]bool{}
    for{
        if value==0||seen[value]{return false};seen[value]=true
        op,pos,ok:=typedIRSelectedValueProducer(f,value)
        if !ok||len(op.Results)!=1||op.Results[0]!=value||
            !typedIRSelectedStockOnlyValueUse(f,value,use.block,use.index,false)||
            !typedIRStaticCallableDominates(f,pos,use)||!typedIRStaticCallableDominates(f,pos,pack){return false}
        t:=typedIRMethodSiteValueType(p,f,value)
        if t==nil{return false}
        scalar,_:=t.Underlying().(*types.Basic)
        if scalar==nil||scalar.Info()&types.IsString==0{return false}
        switch op.Op{
        case IRConst:
            return len(op.Inputs)==0&&op.Constant!=nil&&op.Constant.Kind()==constant.String&&
                constant.StringVal(op.Constant)==text&&op.Span==p.SpanNode(expr)
        case IRConvert:
            if len(op.Inputs)!=1{return false}
            value,use=op.Inputs[0],pos
        default:return false
        }
    }
}

func typedIRGuardedResourceWrapSite(p *IRProgram,b *typedIRInstanceBindings,resource *typedIRManualResourcePlan,
    f *IRFunction,block IRBlockID,index int,caller *Package,call *ast.CallExpr,
    text string,pieces []typedIRFmtPiece,wrapped int)(*typedIRGuardedResourceErrorWrapSite,bool,error){
    fail:=func(detail string)(*typedIRGuardedResourceErrorWrapSite,bool,error){
        return nil,false,irUnsupported(p.SpanNode(call),"unproved actual guarded selected resource error: "+detail)
    }
    member:=resource.source.byRole["get"]
    assign,guard,returned,getCall,assignedName,guardName,wrapName,condition,variable,found,err:=
        typedIRGuardedResourceSourcePair(p,b,f,caller,call,wrapped,member)
    if err!=nil{return nil,false,err}
    if !found{return nil,false,nil}
    if assign==nil||guard==nil||returned==nil||member==nil||member.Origin==nil{return fail("source")}
    // Find the one actual original selected Get physical invocation in
    // this function. Its checked source/receiver/argument receipt is
    // already shared with the final existing resource lifetime proof.
    var get *typedIRManualResourceSite
    for _,row:=range f.Blocks[1:]{for j,op:=range row.Instrs{
        if op.Span!=p.SpanNode(getCall)||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||
            p.Symbols[op.Symbol].Object!=member.Origin{continue}
        if get!=nil{return fail("duplicate Get")}
        get,err=typedIRManualResourceSiteForCall(p,b,resource.source,f,row.ID,j,member)
        if err!=nil{return nil,false,err}
    }}
    if get==nil||get.expression!=getCall||get.caller!=caller||get.function!=f||
        len(get.instruction.Results)!=2||get.block==block{return fail("source Get")}
    slot,ok:=typedIRManualResourceSlotFor(p,f,variable,f.Locals)
    if !ok{return fail("local slot")}
    decl,store,storePlace,ok:=typedIRManualResourceAssignment(p,get,assign,slot,assignedName,get.instruction.Results[1])
    if !ok{return fail("sole returned tuple store")}
    // The immediate source if is the actual Get block's terminator.
    // The selected Errorf is only on its true (not nil) edge.
    term:=f.Blocks[get.block].Term
    if term.Kind!=IRBranch||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||len(term.Targets)!=2||
        term.Targets[0]!=block||term.Targets[1]==block{return fail("true nil-guard edge")}
    test,testAt,ok:=typedIRSelectedValueProducer(f,term.Inputs[0])
    if !ok||testAt.block!=get.block||testAt.index<=store||test.Op!=IRIsNil||test.Token!=token.NEQ||
        test.Span!=p.SpanNode(condition)||len(test.Inputs)!=1||len(test.Results)!=1||
        test.Results[0]!=term.Inputs[0]||!typedIRGuardedResourceTermUse(f,term.Inputs[0],get.block){return fail("nil test")}
    guardAt,_,guardPlace,ok:=typedIRManualResourceLoad(p,f,test.Inputs[0],get.block,testAt.index,slot,guardName)
    if !ok||guardAt.index<=store||!typedIRSelectedStockOnlyValueUse(f,test.Inputs[0],get.block,testAt.index,false){return fail("guard error sample")}
    // No incoming edge from another block can enter the nonnil-return
    // body, even if source labels/loops otherwise exist in the caller.
    preds:=0
    for _,row:=range f.Blocks[1:]{for _,target:=range row.Term.Targets{if target==block{
        if row.ID!=get.block{return fail("other predecessor")};preds++
    }}}
    if preds!=1||block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block{return fail("error block")}
    if index<0||index>=len(f.Blocks[block].Instrs){return fail("returning Errorf position")}
    i:=f.Blocks[block].Instrs[index]
    if i.Op!=IRCall||len(i.Inputs)!=2||len(i.Results)!=1||
        index!=len(f.Blocks[block].Instrs)-1{return fail("returning Errorf")}
    result:=i.Results[0]
    resultOp,resultAt,ok:=typedIRSelectedValueProducer(f,result)
    if !ok||resultAt!=(typedIRStaticCallablePosition{block:block,index:index})||!reflect.DeepEqual(resultOp,i){return fail("unique actual Errorf result")}
    exit:=f.Blocks[block].Term
    if exit.Kind!=IRReturn||exit.UseResultSlots||exit.Span!=p.SpanNode(returned)||len(exit.Inputs)!=1||exit.Inputs[0]!=result||
        len(exit.Targets)!=0||!typedIRGuardedResourceTermUse(f,result,block){return fail("sole Errorf return")}
    // The first scope accepts only the actual ordinary side-effect-free
    // argument/pack preparation in the selected returning guard block;
    // every scalar callback/fmt domain is checked again by q.
    for j,op:=range f.Blocks[block].Instrs{
        if j==index{break}
        switch op.Op{
        case IRConst,IRLoad,IRBox,IRConvert,IRComposite:
        default:return fail("other guarded error block operation")
        }
    }
    pack,packAt,ok:=typedIRSelectedValueProducer(f,i.Inputs[1])
    if !ok||packAt.block!=block||packAt.index>=index||pack.Op!=IRComposite||len(pack.Results)!=1||
        pack.Results[0]!=i.Inputs[1]||pack.Index!=len(pack.Inputs)||len(pack.CompositeKeys)!=len(pack.Inputs)||
        len(pack.Inputs)!=len(call.Args)-1||wrapped<0||wrapped>=len(pack.Inputs)||
        !types.Identical(typedIRMethodSiteValueType(p,f,i.Inputs[1]),types.NewSlice(types.Universe.Lookup("any").Type()))||
        !typedIRSelectedStockOnlyValueUse(f,i.Inputs[1],block,index,false)||
        !typedIRStaticCallableDominates(f,packAt,typedIRStaticCallablePosition{block:block,index:index}){return fail("fresh physical variadic pack")}
    for j,id:=range pack.Inputs{
        if len(pack.CompositeKeys[j])!=1||pack.CompositeKeys[j][0]!=j||
            !types.Identical(typedIRMethodSiteValueType(p,f,id),types.Universe.Lookup("any").Type()){return fail("actual pack element type")}
        _,at,ok:=typedIRSelectedValueProducer(f,id)
        if !ok||!typedIRStaticCallableDominates(f,at,packAt){return fail("actual argument producer")}
    }
    if !typedIRGuardedResourceFormat(p,f,caller,call,i.Inputs[0],
        typedIRStaticCallablePosition{block:block,index:index},packAt,text){return fail("actual format constant")}
    // Follow only the sampled interface header through ordinary
    // interface-to-interface boxing/conversion into this exact pack.
    // No re-evaluation, dynamic cast, possibly nil other alias or
    // alternate reaching definition is introduced.
    boxed:=pack.Inputs[wrapped]
    value,use:=boxed,packAt
    var chain []IRValueID
    seen:=map[IRValueID]bool{}
    var loadAt typedIRStaticCallablePosition
    var loadPlace IRPlaceID
    for{
        if value==0||seen[value]{return fail("interface forwarding cycle")};seen[value]=true
        chain=append(chain,value)
        op,at,ok:=typedIRSelectedValueProducer(f,value)
        if !ok||at.block!=block||len(op.Results)!=1||op.Results[0]!=value||
            !typedIRSelectedStockOnlyValueUse(f,value,use.block,use.index,false)||
            !typedIRStaticCallableDominates(f,at,use){return fail("interface forwarding producer")}
        if op.Op==IRLoad{
            loc,_,place,ok:=typedIRManualResourceLoad(p,f,value,block,use.index,slot,wrapName)
            if !ok||loc.index!=at.index||
                !types.Identical(typedIRMethodSiteValueType(p,f,value),types.Universe.Lookup("error").Type()){
                return fail("sampled actual guarded error slot")
            }
            loadAt=at;loadPlace=place
            break
        }
        if (op.Op!=IRBox&&op.Op!=IRConvert)||len(op.Inputs)!=1||len(op.Places)!=0{return fail("actual identity-only interface conversion")}
        source,err:=irInterfaceValueType(p,f,op.Inputs[0]);if err!=nil{return nil,false,err}
        target,err:=irInterfaceValueType(p,f,value);if err!=nil{return nil,false,err}
        iface,targetOK:=typedIRRuntimeInterface(target)
        if _,sourceOK:=typedIRRuntimeInterface(source);!sourceOK||!targetOK||!types.Implements(source,iface){
            return fail("actual interface-only identity")
        }
        value,use=op.Inputs[0],at
    }
    guardPos:=typedIRStaticCallablePosition{block:get.block,index:guardAt.index}
    if !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{block:get.block,index:store},guardPos)||
        !typedIRStaticCallableDominates(f,testAt,loadAt)||
        !typedIRGuardedResourceCellCensus(f,slot,get.block,decl,store,storePlace,guardPlace,loadPlace,guardPos,loadAt){
        return fail("single nonescaping guarded local cell")
    }
    return &typedIRGuardedResourceErrorWrapSite{function:f,caller:caller,get:get,slot:slot,
        assign:assign,guard:guard,returned:returned,errorf:call,condition:condition,guardName:guardName,wrapName:wrapName,
        declare:decl,store:store,storePlace:storePlace,guardPlace:guardPlace,wrapPlace:loadPlace,
        guardLoad:guardPos,guardTest:testAt,wrapLoad:loadAt,errorBlock:block,callBlock:block,callIndex:index,
        call:typedIRMethodSiteCloneInstruction(i),pack:packAt,wrapIndex:wrapped,boxed:boxed,loaded:value,
        forwards:chain,format:text,pieces:append([]typedIRFmtPiece(nil),pieces...)},true,nil
}

// F calls this only for the explicit new selected source scope, before
// the ordinary q format-domain pass. This source-owned fixed readonly
// Get contract admits exactly nil or the same original semantic
// out_of_bounds root in normal returned results; unsupported host
// outcomes remain explicit contract failures, not fabricated Go errors.
// Final source/native/static root/use/renderer proof is mandatory.
func prepareTypedIRGuardedResourceErrorWrap(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    resource *typedIRManualResourcePlan,mode string)(*typedIRGuardedResourceErrorWrapProof,error){
    fail:=func()(*typedIRGuardedResourceErrorWrapProof,error){return nil,fmt.Errorf("missing actual explicit guarded selected resource error-wrap transaction")}
    if mode==""{return nil,nil}
    if mode!=typedIRGuardedResourceErrorWrapMode||p==nil||b==nil||b.Program!=p||b.Graph==nil||
        q==nil||q.program!=p||q.familyBindings!=b||resource==nil||resource.program!=p||
        p.manualResourcePlan!=resource||p.dependencyCapsuleInput==nil||resource.input!=p.dependencyCapsuleInput||
        resource.input.plan==nil||resource.source==nil||resource.owner==nil||resource.source.owner!=resource.owner.Package||
        !resource.input.plan.selectedValueScope(){return fail()}
    if err:=resource.revalidateInputs();err!=nil{return nil,err}
    member:=resource.source.byRole["get"]
    if member==nil||member.Spec.Role!="get"||member.Origin==nil||member.Signature==nil||
        resource.source.members[member.Origin]!=member||
        typedIRManualResourceSignature("get",member.Origin,resource.source.named)!=nil{return fail()}
    var rootSpec typedIRManualResourceErrorRootSpec
    for _,root:=range resource.spec.ErrorRoots{if root.Role=="out_of_bounds"{
        if rootSpec.Role!=""{return fail()};rootSpec=root
    }}
    if rootSpec.Role==""||rootSpec.Variable==""||resource.source.owner==nil||resource.source.owner.Type==nil{return fail()}
    root,_:=resource.source.owner.Type.Scope().Lookup(rootSpec.Variable).(*types.Var)
    if root==nil||root.Pkg()!=resource.source.owner.Type||root.Parent()!=root.Pkg().Scope()||
        !types.Identical(root.Type(),types.Universe.Lookup("error").Type()){return fail()}
    fmtOwner,err:=q.actualStockPackage("fmt");if err!=nil{return nil,err}
    if fmtOwner==nil||!fmtOwner.Complete(){return fail()}
    errorf,_:=fmtOwner.Scope().Lookup("Errorf").(*types.Func)
    if errorf==nil||errorf.Pkg()!=fmtOwner||errorf.Origin()!=errorf||errorf.Parent()!=fmtOwner.Scope(){return fail()}
    r:=&typedIRGuardedResourceErrorWrapProof{program:p,bindings:b,planner:q,resource:resource,mode:mode,errorf:errorf,rootSpec:rootSpec,root:root}
    for _,f:=range p.Functions{
        if f==nil{return fail()}
        for _,row:=range f.Blocks[1:]{for j,i:=range row.Instrs{
            if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=errorf{
                continue
            }
            // This new scope never replaces existing unrelated Errorf
            // qualification. Discarded/multiwrap/dynamic-format shapes
            // continue through the original q proof only.
            if len(i.Results)!=1||len(i.Inputs)!=2{continue}
            caller,expr,err:=typedIRGuardedResourceErrorfExpression(p,b,f,row.ID,j,errorf)
            if err!=nil{return nil,err}
            value:=caller.Info.Types[ast.Unparen(expr.Args[0])].Value
            if value==nil||value.Kind()!=constant.String{continue}
            text:=constant.StringVal(value)
            pieces,err:=parseTypedIRFmtMode(text,len(expr.Args)-1,true)
            if err!=nil{continue}
            wrapped:=-1
            valid:=true
            for _,piece:=range pieces{if piece.index>=0&&piece.spec.verb=='w'{
                if wrapped>=0||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{
                    valid=false;break
                }
                wrapped=piece.index
            }}
            if !valid||wrapped<0{continue}
            site,found,err:=typedIRGuardedResourceWrapSite(p,b,resource,f,row.ID,j,caller,expr,text,pieces,wrapped)
            if err!=nil{return nil,err}
            if found{
                if site==nil{return fail()}
                r.sites=append(r.sites,site)
            }
        }}
    }
    if len(r.sites)==0{return nil,fmt.Errorf("explicit guarded resource error scope has no actual retained returning wrap")}
    return r,nil
}

func(r *typedIRGuardedResourceErrorWrapProof) siteFor(f *IRFunction,i IRInstr,wrapped int,boxed IRValueID)(*typedIRGuardedResourceErrorWrapSite,bool,error){
    if r==nil{return nil,false,nil}
    if r.program==nil||r.bindings==nil||r.planner==nil||r.mode!=typedIRGuardedResourceErrorWrapMode||f==nil{
        return nil,false,fmt.Errorf("different actual guarded resource error-wrap query")
    }
    var found *typedIRGuardedResourceErrorWrapSite
    for _,site:=range r.sites{
        if site==nil{return nil,false,fmt.Errorf("missing actual guarded resource error-wrap site")}
        if site.function!=f||!reflect.DeepEqual(site.call,i){continue}
        if found!=nil||site.wrapIndex!=wrapped||site.boxed!=boxed{
            return nil,false,fmt.Errorf("different actual guarded resource error-wrap operand")
        }
        found=site
    }
    return found,found!=nil,nil
}

func(a *typedIRGuardedResourceErrorWrapSite) same(b *typedIRGuardedResourceErrorWrapSite)bool{
    if a==nil||b==nil||a.get==nil||!a.get.same(b.get){return false}
    left,right:=*a,*b
    left.get,right.get=nil,nil
    return reflect.DeepEqual(left,right)
}

// Final check only after the same existing checked resource use,
// handwritten outcome ABI and source/native/static error roots are
// independently prepared by the containing transaction. No fake local
// global or new error constructor is installed; the selected wrapper
// returns the actual same original out_of_bounds singleton.
func(r *typedIRGuardedResourceErrorWrapProof) revalidateFinal(capsule *preparedTypedIRDependencyCapsules,roots []*typedIRManualResourceErrorRoot)error{
    fail:=func()error{return fmt.Errorf("different final actual guarded selected resource error-wrap proof")}
    if r==nil||capsule==nil||capsule.program!=r.program||capsule.bindings!=r.bindings||
        capsule.planner!=r.planner||capsule.resource!=r.resource||capsule.input!=r.resource.input||
        capsule.textErrors==nil||capsule.textErrors.errorMethod==0||capsule.planner.stock==nil||capsule.planner.stock.errorWrapping==nil||
        r.resource.use==nil||r.resource.use.program!=r.program||r.resource.use.bindings!=r.bindings||
        r.resource.use.source!=r.resource.source{return fail()}
    fresh,err:=prepareTypedIRGuardedResourceErrorWrap(r.program,r.bindings,r.planner,r.resource,r.mode);if err!=nil{return err}
    if fresh==nil||fresh.errorf!=r.errorf||fresh.root!=r.root||fresh.rootSpec!=r.rootSpec||len(fresh.sites)!=len(r.sites){return fail()}
    var root *typedIRManualResourceErrorRoot
    for _,candidate:=range roots{
        if candidate==nil{return fail()}
        if candidate.role!="out_of_bounds"{continue}
        if root!=nil||candidate.variable!=r.root||candidate.sourceOwner!=r.resource.owner||
            candidate.spec!=r.rootSpec||candidate.proofSHA==""||candidate.native.BinarySHA==""{return fail()}
        root=candidate
    }
    if root==nil{return fail()}
    if err:=typedIRRevalidateManualResourceErrorRoots(capsule,roots);err!=nil{return err}
    q:=capsule.planner
    for j,site:=range r.sites{
        if !site.same(fresh.sites[j]){return fail()}
        count:=0
        for _,get:=range r.resource.use.sites{if site.get.same(get){count++}}
        if count!=1{return fail()}
        i:=site.function.Blocks[site.callBlock].Instrs[site.callIndex]
        original:=typedIRFmtSite{fn:site.function,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
        wi,ok:=q.errorfWraps[original]
        parsed,found:=q.fmtPieces[original]
        expected:=append([]typedIRFmtPiece(nil),site.pieces...)
        for k:=range expected{if expected[k].index==site.wrapIndex&&expected[k].spec.verb=='w'{expected[k].spec.verb='v'}}
        if !ok||!found||wi!=site.wrapIndex||!reflect.DeepEqual(parsed,expected){return fail()}
        call,err:=q.stock.errorWrappingSite(site.function,site.callBlock,site.callIndex,i);if err!=nil{return err}
        if call.kind!=typedIRStdErrorf||call.wrapped!=site.wrapIndex||call.owner!=r.errorf.Pkg()||
            !q.stock.errorWrapping.owns(q.stock,site.function,i){return fail()}
        plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return err}
        if plan==nil||plan.kind!=typedIRStdErrorf||plan.errorMethod!=capsule.textErrors.errorMethod{return fail()}
    }
    return nil
}
