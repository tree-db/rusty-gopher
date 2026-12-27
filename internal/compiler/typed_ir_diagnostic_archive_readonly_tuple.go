package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "slices"
)

// This optional private root-observation profile has no mutable pointer
// formal and no external runtime/stock authority. Its direct checked cut
// returns the same ordered tuple ABI; the cut body is not expanded.
type typedIRArchiveReadOnlyTupleSource struct {
    signature *types.Signature
    guard *ast.IfStmt
    logical,left,right *ast.BinaryExpr
    length *ast.CallExpr
    invalid,valid *ast.ReturnStmt
    call *ast.CallExpr
    view *ast.SliceExpr
    target *types.Func
    callerError *types.Var
}

func typedIRArchiveReadOnlyTupleSignature(sig *types.Signature)bool{
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=3||sig.Results().Len()!=3{return false}
    bytes:=types.NewSlice(types.Typ[types.Uint8])
    errorType:=types.Universe.Lookup("error").Type()
    return types.Identical(sig.Params().At(0).Type(),bytes)&&
        types.Identical(sig.Params().At(1).Type(),types.Typ[types.Int])&&
        types.Identical(sig.Params().At(2).Type(),types.Typ[types.Uint8])&&
        types.Identical(sig.Results().At(0).Type(),bytes)&&types.Identical(sig.Results().At(1).Type(),bytes)&&
        types.Identical(sig.Results().At(2).Type(),errorType)
}

func typedIRArchiveCheckReadOnlyTupleSource(plan *typedIRArchiveFocusRootObservationPlan,sig *types.Signature)(*typedIRArchiveReadOnlyTupleSource,error){
    fail:=func(reason string)(*typedIRArchiveReadOnlyTupleSource,error){return nil,fmt.Errorf("unproved read-only slice tuple source: %s",reason)}
    if plan==nil||plan.root==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
        plan.formal!=nil||plan.formalIndex!=-1||!typedIRArchiveReadOnlyTupleSignature(sig)||
        len(plan.targets)!=1||len(plan.calls)!=2||len(plan.globals)!=1||len(plan.stockReceivers)!=0{return fail("exact receiverless tuple ABI and root source census")}
    // This is an explicitly bounded structural profile of checked source,
    // independent of package, declaration, identifier, or source spelling.
    // The actual short-circuit CFG and both returned paths are separately
    // joined to ordinary lowered IR below, before any renderer authority.
    info:=plan.root.owner.Info
    body:=plan.root.decl.Body
    use:=func(e ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==obj}
    if body==nil||len(body.List)!=2{return fail("bounded guard and returned direct tuple")}
    guard,ok:=body.List[0].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("bounded read-only conditional")}
    logical,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||logical.Op!=token.LOR{return fail("checked short-circuit guard")}
    left,ok:=ast.Unparen(logical.X).(*ast.BinaryExpr)
    if !ok||left.Op!=token.LSS||!use(left.X,sig.Params().At(1)){return fail("checked lower bound comparison")}
    zero:=info.Types[ast.Unparen(left.Y)].Value
    if zero==nil||zero.Kind()!=constant.Int||zero.ExactString()!="0"{return fail("checked zero lower bound")}
    right,ok:=ast.Unparen(logical.Y).(*ast.BinaryExpr)
    if !ok||right.Op!=token.GTR||!use(right.X,sig.Params().At(1)){return fail("checked upper bound comparison")}
    length,ok:=ast.Unparen(right.Y).(*ast.CallExpr)
    if !ok||len(length.Args)!=1||!use(length.Args[0],sig.Params().At(0)){return fail("checked source slice length")}
    lenObject,selection,generic,kind:=typedIRArchiveDiagnosticCallObject(info,length.Fun)
    if lenObject!=types.Universe.Lookup("len")||selection!=nil||generic||kind!="builtin"||!types.Identical(info.TypeOf(length),types.Typ[types.Int]){
        return fail("canonical checked slice length")
    }
    if row,ok:=plan.calls[length];!ok||row.edge.Site.Kind!="builtin"||row.origin!=nil{return fail("exact selected builtin source")}
    invalid,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(invalid.Results)!=3||!use(invalid.Results[0],types.Universe.Lookup("nil"))||!use(invalid.Results[1],types.Universe.Lookup("nil")){
        return fail("checked typed nil descriptors in invalid return")
    }
    errorID,ok:=ast.Unparen(invalid.Results[2]).(*ast.Ident)
    if !ok{return fail("exact caller-owned error source")}
    errObj,ok:=info.Uses[errorID].(*types.Var)
    if !ok||!types.Identical(errObj.Type(),types.Universe.Lookup("error").Type())||
        plan.globals[errObj].object!=errObj||plan.globals[errObj].kind!="caller_owned_error_source_cut"{return fail("exact checked caller-owned error source")}
    valid,ok:=body.List[1].(*ast.ReturnStmt)
    if !ok||len(valid.Results)!=1{return fail("direct checked tuple return")}
    call,ok:=ast.Unparen(valid.Results[0]).(*ast.CallExpr)
    if !ok||len(call.Args)!=2||call.Ellipsis.IsValid()||!use(call.Args[1],sig.Params().At(2)){return fail("direct ordered tuple call arguments")}
    view,ok:=ast.Unparen(call.Args[0]).(*ast.SliceExpr)
    if !ok||view.Low==nil||view.High!=nil||view.Max!=nil||view.Slice3||
        !use(view.X,sig.Params().At(0))||!use(view.Low,sig.Params().At(1))||
        !types.Identical(info.TypeOf(view),sig.Params().At(0).Type()){return fail("checked read-only sampled slice descriptor and lower bound")}
    row,ok:=plan.calls[call]
    if !ok||row.origin==nil||row.selection!=nil||row.edge.Site.Kind!="direct_function"||row.edge.Boundary!="explicit_root_cut"||
        row.origin.Pkg()!=plan.root.owner.Type||row.origin.Origin()!=row.origin||plan.targets[row.origin]==nil{return fail("exact checked same-owner direct tuple cut")}
    cutSig,ok:=row.origin.Type().(*types.Signature)
    if !ok||cutSig.Recv()!=nil||cutSig.Variadic()||cutSig.Params().Len()!=2||cutSig.Results().Len()!=3||
        !types.Identical(cutSig.Params().At(0).Type(),sig.Params().At(0).Type())||
        !types.Identical(cutSig.Params().At(1).Type(),sig.Params().At(2).Type()){return fail("exact checked direct cut argument ABI")}
    for j:=0;j<3;j++{if !types.Identical(cutSig.Results().At(j).Type(),sig.Results().At(j).Type()){return fail("exact checked direct cut ordered result ABI")}}
    return &typedIRArchiveReadOnlyTupleSource{signature:sig,guard:guard,logical:logical,left:left,right:right,length:length,
        invalid:invalid,valid:valid,call:call,view:view,target:row.origin,callerError:errObj},nil
}

type typedIRArchiveReadOnlyTupleReceipt struct {
    LowerBranch IRBlockID `json:"lower_branch"`
    UpperBlock IRBlockID `json:"upper_block"`
    ShortCircuitBlock IRBlockID `json:"short_circuit_block"`
    JoinBranch IRBlockID `json:"join_branch"`
    InvalidReturn IRBlockID `json:"invalid_return"`
    ValidReturn IRBlockID `json:"valid_return"`
    LogicalSlot IRSymbolID `json:"logical_slot"`
    LowerValue IRValueID `json:"lower_value"`
    UpperValue IRValueID `json:"upper_value"`
    LengthValue IRValueID `json:"length_value"`
    ViewValue IRValueID `json:"view_value"`
    FlagValue IRValueID `json:"flag_value"`
    InvalidValues []IRValueID `json:"invalid_values"`
    ReturnedValues []IRValueID `json:"returned_values"`
    ResultSlots []IRSymbolID `json:"result_slots"`
    NamedResults bool `json:"named_results"`
}

// verifiedReadOnlyTupleIR proves the actual ordinary CFG and descriptor
// operand sampling. No caller cut implementation or emitted code is used.
func verifiedReadOnlyTupleIR(p *IRProgram,f *IRFunction,s *typedIRArchiveReadOnlyTupleSource,proof *typedIRArchiveRootObservationIRReport)(*typedIRArchiveReadOnlyTupleReceipt,error){
    fail:=func(reason string)(*typedIRArchiveReadOnlyTupleReceipt,error){return nil,fmt.Errorf("unproved read-only slice tuple physical IR: %s",reason)}
    if p==nil||f==nil||s==nil||proof==nil||s.signature==nil||!typedIRArchiveReadOnlyTupleSignature(s.signature)||
        len(f.Params)!=3||len(f.Results)!=3||len(proof.Calls)!=1||f.Entry==0||proof.MutableFormal!=0{return fail("exact private tuple frame and direct call")}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil{return fail("checked source package")}
    span:=func(n ast.Node)IRSpan{return p.SpanNode(n)}
    equivalentSpan:=func(actual IRSpan,e ast.Expr)bool{return actual==span(e)||actual==span(ast.Unparen(e))}
    valueType:=func(id IRValueID)types.Type{return p.Types[f.Values[id].Type].Go}
    same:=func(id IRValueID,want types.Type)bool{return id!=0&&int(id)<len(f.Values)&&types.Identical(valueType(id),want)}
    isBool:=func(id IRValueID)bool{if id==0||int(id)>=len(f.Values){return false};b,ok:=valueType(id).Underlying().(*types.Basic);return ok&&b.Info()&types.IsBoolean!=0}
    placeSymbol:=func(id IRPlaceID)IRSymbolID{if id==0||int(id)>=len(f.Places)||f.Places[id].Kind!=IRPlaceSymbol{return 0};return f.Places[id].Symbol}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    branches:=map[IRBlockID]IRTerminator{}
    returnBlocks:=map[IRBlockID]bool{}
    for _,block:=range f.Blocks[1:]{
        for i,op:=range block.Instrs{
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRBinary,IRConvert,IRCall,IRSliceView,IRLen:
            default:return fail("different complete read-only operation census")
            }
            for _,place:=range op.Places{if placeSymbol(place)==0{return fail("projected or other non-symbol place in read-only tuple")}}
            for _,id:=range op.Results{if _,ok:=points[id];ok{return fail("duplicate physical value producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}
        }
        if block.Term.Kind==IRBranch{branches[block.ID]=block.Term}
        if block.Term.Kind==IRReturn{returnBlocks[block.ID]=true}
    }
    if len(branches)!=2||len(returnBlocks)!=2{return fail("exact two physical short-circuit/outer branches and two returns")}
    if len(f.Places)<2{return fail("missing physical symbol places")}
    for _,pl:=range f.Places[1:]{if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return fail("different complete read-only symbol place roster")}}
    actualLoad:=func(id IRValueID,expr ast.Expr,obj types.Object,symbol IRSymbolID,block IRBlockID,before int)(int,bool){
        point,ok:=points[id]
        if !ok||point.block!=block||point.index>=before||point.op.Op!=IRLoad||len(point.op.Inputs)!=0||len(point.op.Results)!=1||
            point.op.Results[0]!=id||len(point.op.Places)!=1||!equivalentSpan(point.op.Span,expr)||!same(id,obj.Type()){return 0,false}
        pl:=f.Places[point.op.Places[0]]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object!=obj||!equivalentSpan(pl.Span,expr)||
            (symbol!=0&&pl.Symbol!=symbol){return 0,false}
        return point.index,true
    }
    compare:=func(id IRValueID,expr *ast.BinaryExpr,block IRBlockID)(typedIRArchiveRootCutProducer,bool){
        point,ok:=points[id]
        return point,ok&&point.block==block&&point.op.Op==IRBinary&&point.op.Token==expr.Op&&len(point.op.Inputs)==2&&
            len(point.op.Results)==1&&point.op.Results[0]==id&&len(point.op.Places)==0&&equivalentSpan(point.op.Span,expr)&&isBool(id)
    }
    lower,ok:=branches[f.Entry]
    if !ok||lower.Span!=span(s.logical)||len(lower.Inputs)!=1||len(lower.Targets)!=2||lower.Targets[0]==lower.Targets[1]{return fail("actual lower-bound short-circuit branch")}
    left,ok:=compare(lower.Inputs[0],s.left,f.Entry)
    if !ok{return fail("actual lower bound comparison")}
    leftSample,ok:=actualLoad(left.op.Inputs[0],s.left.X,s.signature.Params().At(1),f.Params[1],f.Entry,left.index)
    if !ok{return fail("checked lower bound prefix slot")}
    zeroID:=left.op.Inputs[1];zero,ok:=points[zeroID];converted:=0
    if !ok||zero.block!=f.Entry||zero.index<=leftSample||zero.index>=left.index||!same(zeroID,types.Typ[types.Int]){return fail("actual physical lower bound integer operand")}
    if zero.op.Op==IRConvert{
        conversion:=zero
        if len(conversion.op.Inputs)!=1||len(conversion.op.Places)!=0||!equivalentSpan(conversion.op.Span,s.left.Y){return fail("different checked zero operand conversion")}
        zero,ok=points[conversion.op.Inputs[0]]
        if !ok||zero.block!=f.Entry||zero.index>=conversion.index||!same(conversion.op.Inputs[0],types.Typ[types.UntypedInt]){return fail("different actual untyped zero producer")}
        converted=1
    }
    if !ok||zero.block!=f.Entry||zero.index<=leftSample||zero.index>=left.index||zero.op.Op!=IRConst||
        len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||zero.op.Constant==nil||zero.op.Constant.Kind()!=constant.Int||
        zero.op.Constant.ExactString()!="0"||!equivalentSpan(zero.op.Span,s.left.Y){return fail("actual checked zero lower bound operand")}
    skip,rhs:=lower.Targets[0],lower.Targets[1]
    if skip==0||rhs==0||int(skip)>=len(f.Blocks)||int(rhs)>=len(f.Blocks){return fail("actual short-circuit block targets")}
    skipBlock,rhsBlock:=f.Blocks[skip],f.Blocks[rhs]
    if skipBlock.Term.Kind!=IRJump||rhsBlock.Term.Kind!=IRJump||len(skipBlock.Term.Targets)!=1||len(rhsBlock.Term.Targets)!=1||
        skipBlock.Term.Targets[0]!=rhsBlock.Term.Targets[0]||skipBlock.Term.Span!=span(s.logical)||rhsBlock.Term.Span!=span(s.logical){
        return fail("actual short-circuit skip/RHS join")
    }
    join:=skipBlock.Term.Targets[0]
    outer,ok:=branches[join]
    if !ok||join==f.Entry||outer.Span!=span(s.guard)||len(outer.Inputs)!=1||len(outer.Targets)!=2{return fail("actual joined conditional branch")}
    merged,ok:=points[outer.Inputs[0]]
    if !ok||merged.block!=join||merged.op.Op!=IRLoad||len(merged.op.Places)!=1||len(merged.op.Inputs)!=0||
        merged.op.Span!=span(s.logical)||!isBool(outer.Inputs[0]){return fail("actual short-circuit joined boolean load")}
    temp:=placeSymbol(merged.op.Places[0])
    if temp==0||p.Symbols[temp].Object!=nil||p.Symbols[temp].Global||p.Symbols[temp].External||!slices.Contains(f.Locals,temp){return fail("actual private short-circuit temporary")}
    singleStore:=func(block IRBlock,node ast.Node)(typedIRArchiveRootCutProducer,bool){
        var found typedIRArchiveRootCutProducer;count:=0
        for j,op:=range block.Instrs{if op.Op==IRStore&&len(op.Places)==1&&placeSymbol(op.Places[0])==temp{
            if len(op.Inputs)!=1||op.Span!=span(node){return found,false};found=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j};count++
        }}
        return found,count==1
    }
    skipStore,ok:=singleStore(skipBlock,s.logical)
    if !ok||len(skipBlock.Instrs)!=1||skipStore.op.Inputs[0]!=lower.Inputs[0]{return fail("short-circuit true path retains actual left value")}
    rhsStore,ok:=singleStore(rhsBlock,s.logical)
    if !ok{return fail("actual RHS logical store")}
    right,ok:=compare(rhsStore.op.Inputs[0],s.right,rhs)
    if !ok||right.index>=rhsStore.index{return fail("actual upper bound comparison")}
    rightSample,ok:=actualLoad(right.op.Inputs[0],s.right.X,s.signature.Params().At(1),f.Params[1],rhs,right.index)
    if !ok{return fail("checked upper bound prefix slot")}
    lengthID:=right.op.Inputs[1]
    length,ok:=points[lengthID]
    if !ok||length.block!=rhs||length.index<=rightSample||length.index>=right.index||length.op.Op!=IRLen||
        len(length.op.Inputs)!=1||len(length.op.Places)!=0||len(length.op.Results)!=1||!same(lengthID,types.Typ[types.Int])||
        !equivalentSpan(length.op.Span,s.length)||length.op.Symbol==0||p.Symbols[length.op.Symbol].Object!=types.Universe.Lookup("len"){
        return fail("actual canonical slice length")
    }
    lenSample,ok:=actualLoad(length.op.Inputs[0],s.length.Args[0],s.signature.Params().At(0),f.Params[0],rhs,length.index)
    if !ok||lenSample<=rightSample{return fail("actual ordered upper bound descriptor sample")}
    invalid:=outer.Targets[0]
    if !returnBlocks[invalid]||f.Blocks[invalid].Term.Span!=span(s.invalid){return fail("conditional true invalid return")}
    // A normal lowerer may retain empty unconditional join blocks. No
    // effect is permitted while following the false continuation to the
    // one direct call and its returned tuple.
    valid:=outer.Targets[1];seen:=map[IRBlockID]bool{}
    for !returnBlocks[valid]{
        if valid==0||int(valid)>=len(f.Blocks)||seen[valid]{return fail("different false continuation")}
        seen[valid]=true;b:=f.Blocks[valid]
        if len(b.Instrs)!=0||b.Term.Kind!=IRJump||len(b.Term.Targets)!=1{return fail("different false continuation")}
        valid=b.Term.Targets[0]
    }
    if valid==invalid||f.Blocks[valid].Term.Span!=span(s.valid){return fail("distinct conditional false tuple return")}
    receipt:=proof.Calls[0]
    if receipt.Block!=valid||receipt.Instruction<0||receipt.Instruction>=len(f.Blocks[valid].Instrs)||receipt.Cut==nil||receipt.MethodValue!=0||receipt.ReceiverValue!=0||
        len(receipt.Inputs)!=2||len(receipt.Results)!=3{return fail("exact direct tuple call receipt")}
    call:=f.Blocks[valid].Instrs[receipt.Instruction]
    if call.Op!=IRCall||call.Span!=span(s.call)||call.Symbol==0||p.Symbols[call.Symbol].Object!=s.target||
        call.Callee!=0||call.Instance!=receipt.Instance||!slices.Equal(call.Inputs,receipt.Inputs)||!slices.Equal(call.Results,receipt.Results){
        return fail("actual checked same-owner tuple call")
    }
    viewID,flagID:=call.Inputs[0],call.Inputs[1]
    view,ok:=points[viewID]
    if !ok||view.block!=valid||view.index>=receipt.Instruction||view.op.Op!=IRSliceView||view.op.BoundMask!=1||
        len(view.op.Places)!=0||len(view.op.Inputs)!=2||len(view.op.Results)!=1||!equivalentSpan(view.op.Span,s.view)||
        !same(viewID,s.signature.Params().At(0).Type()){return fail("actual lower-bound-only descriptor view")}
    baseIndex,ok:=actualLoad(view.op.Inputs[0],s.view.X,s.signature.Params().At(0),f.Params[0],valid,view.index)
    if !ok{return fail("checked descriptor view base formal")}
    lowIndex,ok:=actualLoad(view.op.Inputs[1],s.view.Low,s.signature.Params().At(1),f.Params[1],valid,view.index)
    if !ok||lowIndex<=baseIndex{return fail("checked ordered descriptor view lower bound")}
    flagIndex,ok:=actualLoad(flagID,s.call.Args[1],s.signature.Params().At(2),f.Params[2],valid,receipt.Instruction)
    if !ok||flagIndex<=view.index{return fail("checked flags formal sampled after descriptor")}
    badValues:=make([]IRValueID,3)
    preceding:=-1
    for j,expr:=range s.invalid.Results{
        var got typedIRArchiveRootCutProducer;var id IRValueID
        for _,op:=range f.Blocks[invalid].Instrs{if len(op.Results)==1&&equivalentSpan(op.Span,expr){
            candidate:=op.Results[0]
            if (j<2&&op.Op==IRZero)||(j==2&&op.Op==IRLoad){
                if id!=0{return fail("duplicated invalid return producer")};id=candidate;got=points[id]
            }
        }}
        if id==0||got.index<=preceding||!same(id,s.signature.Results().At(j).Type())||len(got.op.Inputs)!=0{
            return fail("actual ordered typed invalid return producer")
        }
        if j<2{if len(got.op.Places)!=0{return fail("invalid return nil descriptor is not typed zero")}}else{
            if _,ok:=actualLoad(id,expr,s.callerError,0,invalid,len(f.Blocks[invalid].Instrs));!ok{return fail("different actual caller-owned invalid error load")}
        }
        preceding=got.index;badValues[j]=id
    }
    named:=s.signature.Results().At(0).Name()!=""
    for j:=0;j<3;j++{
        id:=f.Results[j]
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=s.signature.Results().At(j)||
            (s.signature.Results().At(j).Name()!="")!=named{return fail("actual checked ordered result slot roster")}
    }
    if !typedIRReadOnlyTupleDeclarationCensus(p,f,temp,span(s.logical),span(f.Decl),named){return fail("different complete read-only declaration/zero storage census")}
    if !typedIRReadOnlyTupleReturnValues(f,invalid,span(s.invalid),badValues,named)||
        !typedIRReadOnlyTupleReturnValues(f,valid,span(s.valid),call.Results,named){
        return fail("different actual ordered tuple return values/slots")
    }
    // Every store is to compiler-created logical storage or an actual
    // result slot. No formal/header/backing/global state may be written.
    countTemp,countZero:=0,0;resultStores:=map[IRSymbolID]int{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op!=IRStore{continue}
        if len(op.Places)!=1||len(op.Inputs)!=1{return fail("different read-only store arity")}
        symbol:=placeSymbol(op.Places[0]);producer,ok:=points[op.Inputs[0]]
        if symbol==temp{
            countTemp++
            if block.ID==skip||block.ID==rhs{continue}
            if !ok||block.ID!=f.Entry||producer.block!=f.Entry||producer.index<=left.index||producer.index>=j||producer.op.Op!=IRZero||
                op.Span!=span(s.logical)||producer.op.Span!=span(s.logical){return fail("different logical temporary initialization")}
            countZero++;continue
        }
        if !named||!slices.Contains(f.Results,symbol){return fail("unexpected read-only root store")}
        resultStores[symbol]++
        if block.ID==invalid||block.ID==valid{continue}
        if !ok||block.ID!=f.Entry||producer.block!=f.Entry||producer.index>=j||j>=leftSample||producer.op.Op!=IRZero{
            return fail("different named result initialization")
        }
    }}
    if countTemp!=3||countZero!=1{return fail("different complete logical temporary store census")}
    if named{for _,id:=range f.Results{if resultStores[id]!=3{return fail("different complete result slot store census")}}}
    want:=map[IROp]int{IRConst:1,IRDeclare:1,IRZero:3,IRLoad:8,IRStore:3,IRBinary:2,IRConvert:converted,IRCall:1,IRSliceView:1,IRLen:1}
    if named{want[IRDeclare]+=3;want[IRZero]+=3;want[IRStore]+=9}
    actual:=map[IROp]int{};for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{actual[op.Op]++}}
    for op,n:=range want{if actual[op]!=n{return fail("different complete read-only physical opcode count")}}
    for op,n:=range actual{if want[op]!=n{return fail("unexpected complete read-only physical opcode count")}}
    return &typedIRArchiveReadOnlyTupleReceipt{LowerBranch:f.Entry,UpperBlock:rhs,ShortCircuitBlock:skip,JoinBranch:join,
        InvalidReturn:invalid,ValidReturn:valid,LogicalSlot:temp,LowerValue:lower.Inputs[0],UpperValue:rhsStore.op.Inputs[0],
        LengthValue:lengthID,ViewValue:viewID,FlagValue:flagID,InvalidValues:append([]IRValueID(nil),badValues...),
        ReturnedValues:append([]IRValueID(nil),call.Results...),ResultSlots:append([]IRSymbolID(nil),f.Results...),NamedResults:named},nil
}

// The ordinary lowerer returns evaluated values directly for unnamed
// results; named results are assigned in declaration order, then returned
// through the live ordered slots. Same-typed result swaps are not equivalent.
func typedIRReadOnlyTupleReturnValues(f *IRFunction,block IRBlockID,span IRSpan,expected []IRValueID,named bool)bool{
    if f==nil||block==0||int(block)>=len(f.Blocks)||len(expected)!=3||len(f.Results)!=3{return false}
    b:=f.Blocks[block]
    if b.Term.Kind!=IRReturn||b.Term.Span!=span||b.Term.UseResultSlots!=named{return false}
    if !named{return slices.Equal(b.Term.Inputs,expected)}
    if len(b.Term.Inputs)!=0{return false}
    index:=0
    lastProducer:=-1
    for j,op:=range b.Instrs{for _,v:=range op.Results{if slices.Contains(expected,v)&&j>lastProducer{lastProducer=j}}}
    for j,op:=range b.Instrs{
        if op.Op!=IRStore{continue}
        if index>=len(expected)||j<=lastProducer||op.Span!=span||len(op.Places)!=1||len(op.Inputs)!=1||op.Inputs[0]!=expected[index]||
            op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
        place:=f.Places[op.Places[0]]
        if place.Kind!=IRPlaceSymbol||place.Symbol!=f.Results[index]{return false}
        index++
    }
    return index==len(expected)
}

// The ordinary renderer can materialize IRDeclare and IRZero via
// direct symbol/place storage. This source-only profile admits exactly
// the compiler's logical temporary and actual named result declarations,
// and operand-free SSA zero values, never extra storage writes.
func typedIRReadOnlyTupleDeclarationCensus(p *IRProgram,f *IRFunction,temp IRSymbolID,logical,root IRSpan,named bool)bool{
    if p==nil||f==nil||temp==0||int(temp)>=len(p.Symbols){return false}
    expected:=map[IRSymbolID]IRSpan{temp:logical}
    if named{for _,id:=range f.Results{if id==0||int(id)>=len(p.Symbols)||id==temp{return false};expected[id]=root}}
    seen:=map[IRSymbolID]bool{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        switch op.Op{
        case IRDeclare:
            source,ok:=expected[op.Symbol]
            if !ok||seen[op.Symbol]||block.ID!=f.Entry||op.Span!=source||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0||
                op.Type!=p.Symbols[op.Symbol].Type||p.Symbols[op.Symbol].Global||p.Symbols[op.Symbol].External||
                op.Callee!=0||op.Instance!=0||len(op.FieldPath)!=0{return false}
            seen[op.Symbol]=true
        case IRZero:
            if op.Symbol!=0||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]==0||int(op.Results[0])>=len(f.Values)||
                op.Type!=f.Values[op.Results[0]].Type||op.Callee!=0||op.Instance!=0||len(op.FieldPath)!=0{return false}
        }
    }}
    return len(seen)==len(expected)
}
