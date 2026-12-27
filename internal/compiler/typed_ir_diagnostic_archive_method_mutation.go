package compiler

// A narrow reusable receiver mutation profile: actual non-generic
// void pointer method, exact nil early exit, then unique direct field
// zero assignments / same-field zero-length slice header stores.
// No general projected writes, backing element mutation, address,
// callback, cut, startup, or emitter authority.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveReceiverWriteSource struct{
    assignment *ast.AssignStmt
    destination *typedIRArchiveReceiverFieldSource
    previous *typedIRArchiveReceiverFieldSource // exact same slice field only
    zero *ast.BasicLit // actual typed zero or explicit zero high bound
    view *ast.SliceExpr
}
type typedIRArchiveFocusMethodMutation struct{
    root *typedIRArchiveFocusDecl
    receiver *types.Var
    guard *ast.IfStmt
    predicate *ast.BinaryExpr
    guardReceiver *ast.Ident
    nilReturn *ast.ReturnStmt
    writes []typedIRArchiveReceiverWriteSource
    sourceFields map[*ast.SelectorExpr]*typedIRArchiveReceiverFieldSource
}
type typedIRArchiveLocalReceiverMutationWrite struct{
    Kind string `json:"kind"`
    Field string `json:"field"`
    FieldOrdinal int `json:"field_ordinal"`
    GoType string `json:"go_type"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Destination typedIRArchiveLocalIRSpan `json:"destination"`
    PreviousSource typedIRArchiveLocalIRSpan `json:"previous_source,omitempty"`
    DestinationPlace IRPlaceID `json:"destination_place"`
    ReceiverValue IRValueID `json:"receiver_value"`
    PreviousPlace IRPlaceID `json:"previous_place,omitempty"`
    PreviousDescriptor IRValueID `json:"previous_descriptor,omitempty"`
    ZeroValue IRValueID `json:"zero_value"`
    StoredValue IRValueID `json:"stored_value"`
    StoreBlock IRBlockID `json:"store_block"`
    StoreIndex int `json:"store_index"`
    SameSliceHeaderBase bool `json:"same_slice_header_base"`
}
type typedIRArchiveLocalMethodMutationReport struct{
    Schema string `json:"schema"`
    NilGuard typedIRArchiveLocalIRSpan `json:"nil_guard"`
    NilPredicate IRValueID `json:"nil_predicate"`
    GuardBlock IRBlockID `json:"guard_block"`
    NilReturnBlock IRBlockID `json:"nil_return_block"`
    NonNilTarget IRBlockID `json:"nonnil_target"`
    FinalReturnBlock IRBlockID `json:"final_return_block"`
    Writes []typedIRArchiveLocalReceiverMutationWrite `json:"writes"`
    StartupAuthority bool `json:"startup_authority"`
    EmissionAuthority bool `json:"emission_authority"`
}

// A nonmatch leaves the existing read-only/receiverless local body
// proof unchanged, including its refusal of any projected stores.
func typedIRArchiveFocusMethodResetSource(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)*typedIRArchiveFocusMethodMutation{
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||owner==nil||sig==nil||sig.Recv()==nil||sig.Params().Len()!=0||sig.Results().Len()!=0||sig.Variadic()||
        focus==nil||!focus.Complete||focus.Status!="complete_static_census"||!focus.LocalBodyRequested||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.Sites)!=0||
        root.decl.Body==nil||len(root.decl.Body.List)<2||len(root.decl.Body.List)>33{return nil}
    info:=root.owner.Info
    body:=root.decl.Body.List
    guard,ok:=body[0].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return nil}
    predicate,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||predicate.Op!=token.EQL{return nil}
    id,ok:=ast.Unparen(predicate.X).(*ast.Ident)
    other,otherOK:=ast.Unparen(predicate.Y).(*ast.Ident)
    if !ok||!otherOK{return nil}
    if info.Uses[id]==types.Universe.Lookup("nil")&&info.Uses[other]==sig.Recv(){id,other=other,id}
    if info.Uses[id]!=sig.Recv()||info.Uses[other]!=types.Universe.Lookup("nil"){return nil}
    nilReturn,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(nilReturn.Results)!=0{return nil}
    out:=&typedIRArchiveFocusMethodMutation{root:root,receiver:sig.Recv(),guard:guard,predicate:predicate,
        guardReceiver:id,nilReturn:nilReturn,sourceFields:map[*ast.SelectorExpr]*typedIRArchiveReceiverFieldSource{}}
    seen:=map[*types.Var]bool{}
    zero:=func(expr ast.Expr)(*ast.BasicLit,bool){
        lit,ok:=ast.Unparen(expr).(*ast.BasicLit)
        if !ok||lit.Kind!=token.INT{return nil,false}
        value,ok:=info.Types[lit]
        if !ok||value.Value==nil||value.Value.Kind()!=constant.Int||constant.Sign(value.Value)!=0||value.Type==nil{return nil,false}
        basic,ok:=value.Type.Underlying().(*types.Basic)
        return lit,ok&&basic.Info()&types.IsInteger!=0
    }
    for _,stmt:=range body[1:]{
        assignment,ok:=stmt.(*ast.AssignStmt)
        if !ok||assignment.Tok!=token.ASSIGN||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{return nil}
        selector,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.SelectorExpr)
        if !ok{return nil}
        dest,e:=typedIRArchiveCheckedDirectReceiverFieldSource(root,selector)
        if e!=nil||dest==nil||seen[dest.field]||dest.receiver!=sig.Recv()||dest.owner!=owner||out.sourceFields[selector]!=nil{return nil}
        seen[dest.field]=true
        item:=typedIRArchiveReceiverWriteSource{assignment:assignment,destination:dest}
        switch typ:=dest.field.Type().Underlying().(type){
        case *types.Basic:
            if typ.Info()&types.IsInteger==0{return nil}
            lit,ok:=zero(assignment.Rhs[0])
            if !ok||!types.AssignableTo(info.TypeOf(lit),dest.field.Type()){return nil}
            item.zero=lit
        case *types.Slice:
            view,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.SliceExpr)
            if !ok||view.Low!=nil||view.High==nil||view.Max!=nil||view.Slice3||
                !types.Identical(info.TypeOf(view),dest.field.Type()){return nil}
            prev,ok:=ast.Unparen(view.X).(*ast.SelectorExpr)
            if !ok||prev==selector{return nil}
            field,e:=typedIRArchiveCheckedDirectReceiverFieldSource(root,prev)
            if e!=nil||field==nil||field.field!=dest.field||field.ordinal!=dest.ordinal||field.receiver!=dest.receiver||
                field.owner!=dest.owner||out.sourceFields[prev]!=nil{return nil}
            lit,ok:=zero(view.High);if !ok{return nil}
            item.previous,item.view,item.zero=field,view,lit
            out.sourceFields[prev]=field
        default:return nil
        }
        out.sourceFields[selector]=dest
        out.writes=append(out.writes,item)
    }
    return out
}
func(m *typedIRArchiveFocusMethodMutation) admitsField(selector *ast.SelectorExpr,field *types.Var,ordinal int)bool{
    if m==nil||selector==nil||field==nil{return false}
    source:=m.sourceFields[selector]
    return source!=nil&&source.root==m.root&&source.receiver==m.receiver&&source.field==field&&source.ordinal==ordinal
}

type typedIRArchiveMutationOp struct{
    block IRBlockID
    index int
    row IRInstr
}
type typedIRArchiveMutationSite struct{block IRBlockID;index int}

// Verify exactly this source profile against the existing lowered and
// structurally verified private root. No operation is admitted by name
// alone; every instruction, place, value use, and block is accounted.
func typedIRArchiveVerifyMethodResetMutation(p *IRProgram,f *IRFunction,m *typedIRArchiveFocusMethodMutation,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveLocalMethodMutationReport,error){
    fail:=func(reason string)(*typedIRArchiveLocalMethodMutationReport,error){
        return nil,fmt.Errorf("focused receiver mutation physical proof: %s",reason)
    }
    if p==nil||f==nil||m==nil||m.root==nil||m.receiver==nil||m.guard==nil||m.predicate==nil||m.nilReturn==nil||budget==nil||
        p.Entry!=0||p.Function(f.Symbol)!=f||f.Decl!=m.root.decl||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||
        p.Symbols[f.Receiver].Object!=m.receiver||len(f.Params)!=0||len(f.Results)!=0||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Closure!=0||f.InitOwner||f.RangeDeferOwner!=0||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(m.writes)==0||len(m.writes)>32{
        return fail("different exact checked private void receiver frame")
    }
    typeAt:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil}
        return typeAt(f.Values[id].Type)
    }
    same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
    if !same(typeAt(p.Symbols[f.Receiver].Type),m.receiver.Type()){return fail("different actual receiver type")}
    ordinaryMeta:=func(op IRInstr)bool{
        return op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
            len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&len(op.CompositeKeys)==0&&op.Index==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    byKind:=map[IROp][]typedIRArchiveMutationOp{}
    positions:=map[IRValueID]typedIRArchiveMutationOp{}
    producers:=map[IRValueID]IRInstr{}
    uses:=map[IRValueID]int{}
    totalOps:=0
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=f.Blocks[bi]
        if block.ID!=IRBlockID(bi){return fail("different actual block identity")}
        for index,op:=range block.Instrs{
            totalOps++
            switch op.Op{
            case IRLoad,IRConst,IRConvert,IRIsNil,IRSliceView,IRStore:
            default:return fail("different unproved receiver mutation operation")
            }
            if !ordinaryMeta(op){return fail("different unproved receiver mutation metadata")}
            row:=typedIRArchiveMutationOp{block.ID,index,op}
            byKind[op.Op]=append(byKind[op.Op],row)
            for _,v:=range op.Results{
                if v==0||valueType(v)==nil{return fail("different typed value producer")}
                if _,exists:=positions[v];exists{return fail("nonunique actual value producer")}
                positions[v]=row;producers[v]=op
            }
            for _,v:=range op.Inputs{uses[v]++}
        }
        for _,v:=range block.Term.Inputs{uses[v]++}
    }
    for _,place:=range f.Places[1:]{
        if place.Base!=0{uses[place.Base]++}
        if place.Index!=0{uses[place.Index]++}
        if place.Kind!=IRPlaceField&&place.Kind!=IRPlaceDeref&&place.Kind!=IRPlaceSymbol{return fail("unproved projected place")}
    }
    if len(positions)!=len(f.Values)-1{return fail("incomplete actual typed value producer inventory")}
    for id:=range positions{if uses[id]!=1{return fail("different exact sole value use")}}
    find:=func(kind IROp,node ast.Node)(typedIRArchiveMutationOp,bool){
        span:=p.SpanNode(node);var found typedIRArchiveMutationOp;count:=0
        if span.File!=f.File||span.End<=span.Start{return found,false}
        for _,op:=range byKind[kind]{if op.row.Span==span{found=op;count++}}
        return found,count==1
    }
    before:=func(a,b typedIRArchiveMutationOp)bool{return a.block!=0&&a.block==b.block&&a.index<b.index}
    usedOps:=map[typedIRArchiveMutationSite]bool{}
    usedPlaces:=map[IRPlaceID]bool{}
    useOp:=func(row typedIRArchiveMutationOp)bool{
        key:=typedIRArchiveMutationSite{row.block,row.index}
        if row.block==0||usedOps[key]{return false};usedOps[key]=true;return true
    }
    usePlace:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id||usedPlaces[id]{return false}
        usedPlaces[id]=true;return true
    }
    fieldPhysical:=func(source *typedIRArchiveReceiverFieldSource)(typedIRArchiveReceiverFieldPhysical,typedIRArchiveMutationOp,error){
        if source==nil{return typedIRArchiveReceiverFieldPhysical{},typedIRArchiveMutationOp{},fmt.Errorf("missing checked field source")}
        span:=p.SpanNode(source.selector)
        var id IRPlaceID
        for _,place:=range f.Places[1:]{if place.Kind==IRPlaceField&&place.Span==span{
            if id!=0{return typedIRArchiveReceiverFieldPhysical{},typedIRArchiveMutationOp{},fmt.Errorf("nonunique actual field place")}
            id=place.ID
        }}
        field,e:=typedIRArchiveCheckedDirectReceiverFieldPhysical(p,f,source,id,producers)
        if e!=nil{return field,typedIRArchiveMutationOp{},e}
        load:=positions[field.ReceiverValue]
        if !usePlace(field.Field)||!usePlace(field.Deref)||!usePlace(field.ReceiverPlace)||!useOp(load){
            return field,load,fmt.Errorf("different complete receiver field place/operand use")
        }
        return field,load,nil
    }
    predicate,ok:=find(IRIsNil,m.predicate)
    if !ok||predicate.block!=f.Entry||predicate.row.Token!=token.EQL||len(predicate.row.Inputs)!=1||len(predicate.row.Results)!=1||
        len(predicate.row.Places)!=0||predicate.row.Constant!=nil||predicate.row.BoundMask!=0||
        predicate.row.Results[0]==0||int(predicate.row.Results[0])>=len(f.Values)||predicate.row.Type!=f.Values[predicate.row.Results[0]].Type||
        !same(valueType(predicate.row.Inputs[0]),m.receiver.Type())||
        (!same(valueType(predicate.row.Results[0]),types.Typ[types.Bool])&&!same(valueType(predicate.row.Results[0]),types.Typ[types.UntypedBool]))||
        !useOp(predicate){return fail("different exact receiver nil predicate")}
    recvLoad:=positions[predicate.row.Inputs[0]]
    if !before(recvLoad,predicate)||recvLoad.row.Op!=IRLoad||recvLoad.row.Span!=p.SpanNode(m.guardReceiver)||
        len(recvLoad.row.Places)!=1||len(recvLoad.row.Inputs)!=0||len(recvLoad.row.Results)!=1||
        recvLoad.row.Token!=token.ILLEGAL||recvLoad.row.Constant!=nil||recvLoad.row.BoundMask!=0||
        recvLoad.row.Type!=f.Values[predicate.row.Inputs[0]].Type||
        !usePlace(recvLoad.row.Places[0])||!useOp(recvLoad){return fail("different actual nil guard receiver load")}
    recvSlot:=f.Places[recvLoad.row.Places[0]]
    if recvSlot.Kind!=IRPlaceSymbol||recvSlot.Symbol!=f.Receiver||recvSlot.Parent!=0||recvSlot.Base!=0||recvSlot.Index!=0||
        len(recvSlot.Field)!=0||recvSlot.Span!=p.SpanNode(m.guardReceiver)||recvSlot.Type!=p.Symbols[f.Receiver].Type{
        return fail("different actual nil guard receiver slot")
    }
    branch:=f.Blocks[f.Entry].Term
    if branch.Kind!=IRBranch||branch.UseResultSlots||branch.Span!=p.SpanNode(m.guard)||len(branch.Inputs)!=1||branch.Inputs[0]!=predicate.row.Results[0]||
        len(branch.Targets)!=2||branch.Targets[0]==branch.Targets[1]||branch.Targets[0]==0||branch.Targets[1]==0||
        int(branch.Targets[0])>=len(f.Blocks)||int(branch.Targets[1])>=len(f.Blocks){return fail("different actual ordered nil branch")}
    nilExit,nonNil:=branch.Targets[0],branch.Targets[1]
    noResultReturn:=func(term IRTerminator)bool{
        return term.Kind==IRReturn&&!term.UseResultSlots&&len(term.Inputs)==0&&len(term.Targets)==0
    }
    nilBlock:=f.Blocks[nilExit]
    if len(nilBlock.Instrs)!=0||!noResultReturn(nilBlock.Term)||nilBlock.Term.Span!=p.SpanNode(m.nilReturn){
        return fail("different actual nil early return")
    }
    // Only empty jumps can lead to the nonnil write block. No other
    // branch, instruction or callback executes before these writes.
    blocks:=map[IRBlockID]bool{f.Entry:true,nilExit:true}
    writeBlock:=nonNil
    for {
        if writeBlock==0||int(writeBlock)>=len(f.Blocks)||blocks[writeBlock]{return fail("different nonnil mutation path")}
        blocks[writeBlock]=true
        block:=f.Blocks[writeBlock]
        if len(block.Instrs)!=0{break}
        if block.Term.Kind!=IRJump||block.Term.UseResultSlots||block.Term.Span!=p.SpanNode(m.guard)||len(block.Term.Targets)!=1||len(block.Term.Inputs)!=0{return fail("different empty nonnil transition")}
        writeBlock=block.Term.Targets[0]
    }
    if len(blocks)!=len(f.Blocks)-1||!noResultReturn(f.Blocks[writeBlock].Term){return fail("different complete mutation CFG/terminal return")}
    out:=&typedIRArchiveLocalMethodMutationReport{Schema:"go2rust-archive-diagnostic-focused-receiver-mutation/v1",
        NilGuard:typedIRArchiveClosureRejoinSpan(f,predicate.row.Span),NilPredicate:predicate.row.Results[0],GuardBlock:predicate.block,
        NilReturnBlock:nilExit,NonNilTarget:nonNil,FinalReturnBlock:writeBlock,Writes:[]typedIRArchiveLocalReceiverMutationWrite{}}
    priorIndex:=-1
    exactZero:=func(row typedIRArchiveMutationOp,lit *ast.BasicLit)(IRValueID,bool){
        if row.row.Op!=IRConst||row.row.Span!=p.SpanNode(lit)||len(row.row.Inputs)!=0||len(row.row.Results)!=1||
            len(row.row.Places)!=0||row.row.Token!=token.ILLEGAL||row.row.BoundMask!=0||row.row.Constant==nil||
            row.row.Constant.Kind()!=constant.Int||constant.Sign(row.row.Constant)!=0||
            row.row.Results[0]==0||int(row.row.Results[0])>=len(f.Values)||row.row.Type!=f.Values[row.row.Results[0]].Type||
            !same(valueType(row.row.Results[0]),m.root.owner.Info.TypeOf(lit))||!useOp(row){return 0,false}
        return row.row.Results[0],true
    }
    for _,write:=range m.writes{
        dest,destLoad,e:=fieldPhysical(write.destination);if e!=nil{return nil,e}
        store,ok:=find(IRStore,write.assignment)
        if !ok||store.block!=writeBlock||destLoad.block!=writeBlock||destLoad.index<=priorIndex||!before(destLoad,store)||
            len(store.row.Places)!=1||store.row.Places[0]!=dest.Field||len(store.row.Inputs)!=1||len(store.row.Results)!=0||
            store.row.Type!=0||store.row.Token!=token.ILLEGAL||store.row.Constant!=nil||store.row.BoundMask!=0||
            !same(valueType(store.row.Inputs[0]),write.destination.field.Type())||!useOp(store){return fail("different exact ordered field destination store")}
        stored:=store.row.Inputs[0]
        zero,ok:=find(IRConst,write.zero)
        if !ok{return fail("missing actual checked zero source")}
        zeroID,ok:=exactZero(zero,write.zero)
        if !ok{return fail("different actual checked zero source constant")}
        item:=typedIRArchiveLocalReceiverMutationWrite{Kind:"scalar_zero",Field:write.destination.field.Name(),
            FieldOrdinal:write.destination.ordinal,Source:typedIRArchiveClosureRejoinSpan(f,store.row.Span),
            Destination:typedIRArchiveClosureRejoinSpan(f,dest.Source),DestinationPlace:dest.Field,ReceiverValue:dest.ReceiverValue,
            ZeroValue:zeroID,StoredValue:stored,StoreBlock:store.block,StoreIndex:store.index}
        if write.view==nil{
            if !before(destLoad,zero)||!before(zero,store){return fail("different actual typed zero evaluation order")}
            if stored!=zeroID{
                conversion:=positions[stored]
                if conversion.row.Op!=IRConvert||conversion.row.Span!=store.row.Span||len(conversion.row.Inputs)!=1||
                    conversion.row.Inputs[0]!=zeroID||len(conversion.row.Results)!=1||conversion.row.Results[0]!=stored||
                    len(conversion.row.Places)!=0||conversion.row.Token!=token.ILLEGAL||conversion.row.Constant!=nil||conversion.row.BoundMask!=0||
                    conversion.row.Type!=f.Values[stored].Type||!same(typeAt(conversion.row.Type),write.destination.field.Type())||!before(zero,conversion)||!before(conversion,store)||
                    !useOp(conversion){return fail("different actual sole typed zero assignment conversion")}
            }
        }else{
            prev,prevLoad,e:=fieldPhysical(write.previous);if e!=nil{return nil,e}
            descriptor,ok:=find(IRLoad,write.previous.selector)
            if !ok||len(descriptor.row.Results)!=1||len(descriptor.row.Inputs)!=0||len(descriptor.row.Places)!=1||
                descriptor.row.Places[0]!=prev.Field||descriptor.row.Token!=token.ILLEGAL||descriptor.row.Constant!=nil||descriptor.row.BoundMask!=0||
                descriptor.row.Results[0]==0||int(descriptor.row.Results[0])>=len(f.Values)||descriptor.row.Type!=f.Values[descriptor.row.Results[0]].Type||
                !same(valueType(descriptor.row.Results[0]),write.destination.field.Type())||!useOp(descriptor){
                return fail("different exact previous receiver slice descriptor load")
            }
            view,ok:=find(IRSliceView,write.view)
            if !ok||view.row.BoundMask!=2||len(view.row.Inputs)!=2||view.row.Inputs[0]!=descriptor.row.Results[0]||
                view.row.Inputs[1]!=zeroID||len(view.row.Places)!=0||len(view.row.Results)!=1||view.row.Results[0]!=stored||
                view.row.Type!=f.Values[stored].Type||!same(typeAt(view.row.Type),write.destination.field.Type())||view.row.Token!=token.ILLEGAL||view.row.Constant!=nil||
                !before(destLoad,prevLoad)||!before(prevLoad,descriptor)||!before(descriptor,zero)||!before(zero,view)||!before(view,store)||
                !useOp(view){return fail("different exact same-field high-zero slice view/store")}
            item.Kind="same_slice_zero_length";item.PreviousSource=typedIRArchiveClosureRejoinSpan(f,prev.Source)
            item.PreviousPlace=prev.Field;item.PreviousDescriptor=descriptor.row.Results[0];item.SameSliceHeaderBase=true
        }
        item.GoType,e=budget.typeText(write.destination.field.Type());if e!=nil{return nil,e}
        if e=budget.spendReceipt(6,item.Kind,item.Field,item.GoType);e!=nil{return nil,e}
        out.Writes=append(out.Writes,item);priorIndex=store.index
    }
    if len(usedOps)!=totalOps||len(usedPlaces)!=len(f.Places)-1{
        return fail("incomplete exact receiver mutation instruction/place inventory")
    }
    return out,nil
}
