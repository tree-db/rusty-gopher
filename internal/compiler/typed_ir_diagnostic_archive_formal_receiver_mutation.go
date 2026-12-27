package compiler

// A separate narrow private receiver mutation grammar: a nonnil
// actual ordinary pointer receiver, straight-line unique direct field
// assignments from independently sampled exact formals or a canonical
// boolean constant. Slice assignments retain the original descriptor
// alias; they neither copy bytes nor grant a general ownership model.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveFormalReceiverWriteSource struct{
    assignment *ast.AssignStmt
    destination *typedIRArchiveReceiverFieldSource
    rhs *ast.Ident
    formal *types.Var
    formalIndex int
    boolean *types.Const
}
type typedIRArchiveFocusFormalReceiverMutation struct{
    root *typedIRArchiveFocusDecl
    receiver *types.Var
    writes []typedIRArchiveFormalReceiverWriteSource
    sourceFields map[*ast.SelectorExpr]*typedIRArchiveReceiverFieldSource
}
type typedIRArchiveLocalFormalReceiverWrite struct{
    Kind string `json:"kind"`
    Field string `json:"field"`
    FieldOrdinal int `json:"field_ordinal"`
    GoType string `json:"go_type"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Destination typedIRArchiveLocalIRSpan `json:"destination"`
    RHS typedIRArchiveLocalIRSpan `json:"rhs"`
    DestinationPlace IRPlaceID `json:"destination_place"`
    ReceiverValue IRValueID `json:"receiver_value"`
    FormalIndex *int `json:"formal_index,omitempty"`
    FormalSymbol IRSymbolID `json:"formal_symbol,omitempty"`
    FormalPlace IRPlaceID `json:"formal_place,omitempty"`
    SampledValue IRValueID `json:"sampled_value"`
    StoredValue IRValueID `json:"stored_value"`
    Boolean *bool `json:"boolean,omitempty"`
    RetainsSampledSliceDescriptor bool `json:"retains_sampled_slice_descriptor"`
    StoreBlock IRBlockID `json:"store_block"`
    StoreIndex int `json:"store_index"`
}
type typedIRArchiveLocalFormalReceiverMutationReport struct{
    Schema string `json:"schema"`
    NonNilReceiverRequired bool `json:"nonnil_receiver_required"`
    FinalReturnBlock IRBlockID `json:"final_return_block"`
    Writes []typedIRArchiveLocalFormalReceiverWrite `json:"writes"`
    StartupAuthority bool `json:"startup_authority"`
    OwnershipAuthority bool `json:"ownership_authority"`
    EmissionAuthority bool `json:"emission_authority"`
}

func typedIRArchiveFormalReceiverDataType(t types.Type)bool{
    if t==nil{return false}
    primitive:=func(x types.Type)bool{
        b,ok:=types.Unalias(x).Underlying().(*types.Basic)
        return ok&&b.Info()&types.IsUntyped==0&&b.Info()&(types.IsBoolean|types.IsInteger)!=0
    }
    if s,ok:=types.Unalias(t).Underlying().(*types.Slice);ok{return primitive(s.Elem())}
    return primitive(t)
}
func typedIRArchiveFocusFormalReceiverMutationSource(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)*typedIRArchiveFocusFormalReceiverMutation{
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||owner==nil||sig==nil||sig.Recv()==nil||sig.Params().Len()==0||sig.Params().Len()>32||sig.Results().Len()!=0||sig.Variadic()||
        focus==nil||!focus.Complete||focus.Status!="complete_static_census"||!focus.LocalBodyRequested||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.Sites)!=0||
        root.decl.Body==nil||len(root.decl.Body.List)==0||len(root.decl.Body.List)>32{return nil}
    info:=root.owner.Info
    formals:=map[*types.Var]int{}
    for j:=0;j<sig.Params().Len();j++{
        formal:=sig.Params().At(j)
        if formal==nil||formal.Name()==""||formal.Name()=="_"||!typedIRArchiveFormalReceiverDataType(formal.Type()){return nil}
        formals[formal]=j
    }
    out:=&typedIRArchiveFocusFormalReceiverMutation{root:root,receiver:sig.Recv(),sourceFields:map[*ast.SelectorExpr]*typedIRArchiveReceiverFieldSource{}}
    fed:=map[*types.Var]bool{}
    destinations:=map[*types.Var]bool{}
    for _,stmt:=range root.decl.Body.List{
        assignment,ok:=stmt.(*ast.AssignStmt)
        if !ok||assignment.Tok!=token.ASSIGN||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{return nil}
        selector,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.SelectorExpr)
        rhs,ok2:=ast.Unparen(assignment.Rhs[0]).(*ast.Ident)
        if !ok||!ok2{return nil}
        dest,e:=typedIRArchiveCheckedDirectReceiverFieldSource(root,selector)
        if e!=nil||dest==nil||dest.receiver!=sig.Recv()||dest.owner!=owner||destinations[dest.field]||out.sourceFields[selector]!=nil||
            !typedIRArchiveFormalReceiverDataType(dest.field.Type()){return nil}
        item:=typedIRArchiveFormalReceiverWriteSource{assignment:assignment,destination:dest,rhs:rhs,formalIndex:-1}
        switch object:=info.Uses[rhs].(type){
        case *types.Var:
            j,ok:=formals[object]
            if !ok||fed[object]||!types.Identical(object.Type(),dest.field.Type())||!types.Identical(info.TypeOf(rhs),object.Type()){return nil}
            fed[object]=true;item.formal=object;item.formalIndex=j
        case *types.Const:
            base,ok:=types.Unalias(dest.field.Type()).Underlying().(*types.Basic)
            tv,exists:=info.Types[rhs]
            if !ok||base.Info()&types.IsBoolean==0||!exists||tv.Value==nil||tv.Value.Kind()!=constant.Bool||
                (object!=types.Universe.Lookup("true")&&object!=types.Universe.Lookup("false"))||
                object.Val()==nil||constant.BoolVal(tv.Value)!=constant.BoolVal(object.Val())||
                !types.AssignableTo(tv.Type,dest.field.Type()){return nil}
            item.boolean=object
        default:return nil
        }
        destinations[dest.field]=true;out.sourceFields[selector]=dest;out.writes=append(out.writes,item)
    }
    if len(fed)!=len(formals){return nil}
    return out
}
func(m *typedIRArchiveFocusFormalReceiverMutation) admitsField(selector *ast.SelectorExpr,field *types.Var,ordinal int)bool{
    if m==nil||selector==nil||field==nil{return false}
    source:=m.sourceFields[selector]
    return source!=nil&&source.root==m.root&&source.receiver==m.receiver&&source.field==field&&source.ordinal==ordinal
}

func typedIRArchiveVerifyFormalReceiverMutation(p *IRProgram,f *IRFunction,m *typedIRArchiveFocusFormalReceiverMutation,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveLocalFormalReceiverMutationReport,error){
    fail:=func(reason string)(*typedIRArchiveLocalFormalReceiverMutationReport,error){
        return nil,fmt.Errorf("focused sampled formal receiver mutation physical proof: %s",reason)
    }
    if p==nil||f==nil||m==nil||m.root==nil||m.receiver==nil||budget==nil||p.Entry!=0||p.Function(f.Symbol)!=f||
        f.Decl!=m.root.decl||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||p.Symbols[f.Receiver].Object!=m.receiver||
        len(f.Params)==0||len(f.Params)>32||len(f.Results)!=0||len(f.Locals)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        f.Closure!=0||f.InitOwner||f.RangeDeferOwner!=0||f.Entry!=1||len(f.Blocks)!=2||len(m.writes)==0||len(m.writes)>32{
        return fail("different complete straight-line checked private nonnil receiver frame")
    }
    sig,_,err:=typedIRArchiveFocusLocalSignature(m.root)
    if err!=nil||sig==nil||sig.Params().Len()!=len(f.Params){return fail("different checked formal roster")}
    typeAt:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
    }
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return typeAt(f.Values[id].Type)
    }
    same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
    if !same(typeAt(p.Symbols[f.Receiver].Type),m.receiver.Type()){return fail("different actual receiver type")}
    for j,id:=range f.Params{
        formal:=sig.Params().At(j)
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=formal||p.Symbols[id].Global||
            p.Symbols[id].Kind!=IRSymbolVar||!same(typeAt(p.Symbols[id].Type),formal.Type()){return fail("different actual sampled formal slot")}
    }
    block:=f.Blocks[f.Entry]
    if block.ID!=f.Entry||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0{
        return fail("different actual straight-line terminal void return")
    }
    positions:=map[IRValueID]typedIRArchiveMutationOp{}
    producers:=map[IRValueID]IRInstr{}
    uses:=map[IRValueID]int{}
    for j,op:=range block.Instrs{
        switch op.Op{case IRLoad,IRConst,IRConvert,IRStore:default:return fail("unproved ordinary mutation operation")}
        if op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
            len(op.FieldPath)!=0||op.Spread||op.Ellipsis||len(op.CompositeKeys)!=0||op.Index!=0||len(op.SelectCases)!=0||op.SelectDefault||
            op.Token!=token.ILLEGAL||op.BoundMask!=0{return fail("unproved actual mutation instruction metadata")}
        for _,v:=range op.Results{
            if valueType(v)==nil{return fail("different actual typed value producer")}
            if _,exists:=positions[v];exists{return fail("nonunique actual value producer")}
            positions[v]=typedIRArchiveMutationOp{block.ID,j,op};producers[v]=op
        }
        for _,v:=range op.Inputs{uses[v]++}
    }
    for _,place:=range f.Places[1:]{
        if place.Kind!=IRPlaceField&&place.Kind!=IRPlaceDeref&&place.Kind!=IRPlaceSymbol{return fail("unproved actual mutation place")}
        if place.Base!=0{uses[place.Base]++};if place.Index!=0{return fail("unproved mutation index place")}
    }
    if len(positions)!=len(f.Values)-1{return fail("incomplete actual produced value roster")}
    for id:=range positions{if uses[id]!=1{return fail("different actual sole sampled value use")}}
    usedOps:=map[int]bool{}
    usedPlaces:=map[IRPlaceID]bool{}
    useOp:=func(row typedIRArchiveMutationOp)bool{
        if row.block!=block.ID||row.index<0||row.index>=len(block.Instrs)||usedOps[row.index]{return false};usedOps[row.index]=true;return true
    }
    usePlace:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id||usedPlaces[id]{return false};usedPlaces[id]=true;return true
    }
    find:=func(kind IROp,node ast.Node)(typedIRArchiveMutationOp,bool){
        span:=p.SpanNode(node);count:=0;var found typedIRArchiveMutationOp
        if span.File!=f.File||span.End<=span.Start{return found,false}
        for j,op:=range block.Instrs{if op.Op==kind&&op.Span==span{found=typedIRArchiveMutationOp{block.ID,j,op};count++}}
        return found,count==1
    }
    out:=&typedIRArchiveLocalFormalReceiverMutationReport{Schema:"go2rust-archive-diagnostic-focused-formal-receiver-mutation/v1",
        NonNilReceiverRequired:true,FinalReturnBlock:block.ID,Writes:[]typedIRArchiveLocalFormalReceiverWrite{}}
    prior:=-1
    for _,write:=range m.writes{
        span:=p.SpanNode(write.destination.selector)
        var fieldID IRPlaceID
        for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceField&&pl.Span==span{if fieldID!=0{return fail("nonunique actual destination")};fieldID=pl.ID}}
        field,e:=typedIRArchiveCheckedDirectReceiverFieldPhysical(p,f,write.destination,fieldID,producers)
        if e!=nil{return nil,e}
        recv:=positions[field.ReceiverValue]
        store,ok:=find(IRStore,write.assignment)
        if !ok||recv.index<=prior||recv.index>=store.index||len(store.row.Places)!=1||store.row.Places[0]!=field.Field||
            len(store.row.Inputs)!=1||len(store.row.Results)!=0||store.row.Type!=0||store.row.Constant!=nil||
            !same(valueType(store.row.Inputs[0]),write.destination.field.Type())||!usePlace(field.Field)||!usePlace(field.Deref)||
            !usePlace(field.ReceiverPlace)||!useOp(recv)||!useOp(store){return fail("different exact ordered receiver destination store")}
        stored:=store.row.Inputs[0]
        item:=typedIRArchiveLocalFormalReceiverWrite{Field:write.destination.field.Name(),FieldOrdinal:write.destination.ordinal,
            Source:typedIRArchiveClosureRejoinSpan(f,store.row.Span),Destination:typedIRArchiveClosureRejoinSpan(f,field.Source),
            RHS:typedIRArchiveClosureRejoinSpan(f,p.SpanNode(write.rhs)),DestinationPlace:field.Field,ReceiverValue:field.ReceiverValue,
            StoredValue:stored,StoreBlock:block.ID,StoreIndex:store.index}
        if write.formal!=nil{
            j:=write.formalIndex
            if j<0||j>=len(f.Params)||sig.Params().At(j)!=write.formal{return fail("different exact checked sampled formal")}
            load:=positions[stored]
            if load.row.Op!=IRLoad||load.row.Span!=p.SpanNode(write.rhs)||load.index<=recv.index||load.index>=store.index||
                len(load.row.Results)!=1||load.row.Results[0]!=stored||len(load.row.Inputs)!=0||len(load.row.Places)!=1||
                load.row.Type!=f.Values[stored].Type||load.row.Constant!=nil||!same(valueType(stored),write.formal.Type())||
                !usePlace(load.row.Places[0])||!useOp(load){return fail("different exact sampled formal RHS load and order")}
            slot:=f.Places[load.row.Places[0]]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol!=f.Params[j]||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0||
                slot.Span!=p.SpanNode(write.rhs)||slot.Type!=p.Symbols[f.Params[j]].Type{return fail("different exact sampled formal source slot")}
            item.Kind="sampled_formal";index:=j;item.FormalIndex=&index;item.FormalSymbol=slot.Symbol;item.FormalPlace=slot.ID;item.SampledValue=stored
            _,item.RetainsSampledSliceDescriptor=types.Unalias(write.formal.Type()).Underlying().(*types.Slice)
        }else{
            if write.boolean==nil{return fail("missing checked actual boolean source")}
            c,ok:=find(IRConst,write.rhs)
            if !ok||c.index<=recv.index||c.index>=store.index||len(c.row.Results)!=1||len(c.row.Inputs)!=0||len(c.row.Places)!=0||
                c.row.Constant==nil||c.row.Constant.Kind()!=constant.Bool||constant.BoolVal(c.row.Constant)!=constant.BoolVal(write.boolean.Val())||
                valueType(c.row.Results[0])==nil||c.row.Type!=f.Values[c.row.Results[0]].Type||
                !same(valueType(c.row.Results[0]),m.root.owner.Info.TypeOf(write.rhs))||!useOp(c){return fail("different exact canonical boolean RHS constant and order")}
            sampled:=c.row.Results[0]
            if stored!=sampled{
                conv:=positions[stored]
                if conv.row.Op!=IRConvert||conv.row.Span!=store.row.Span||len(conv.row.Inputs)!=1||conv.row.Inputs[0]!=sampled||
                    len(conv.row.Results)!=1||conv.row.Results[0]!=stored||len(conv.row.Places)!=0||conv.row.Constant!=nil||
                    conv.row.Type!=f.Values[stored].Type||!same(typeAt(conv.row.Type),write.destination.field.Type())||
                    conv.index<=c.index||conv.index>=store.index||!useOp(conv){return fail("different exact canonical boolean assignment conversion")}
            }
            item.Kind="canonical_boolean_constant";v:=constant.BoolVal(write.boolean.Val());item.Boolean=&v;item.SampledValue=sampled
        }
        item.GoType,e=budget.typeText(write.destination.field.Type());if e!=nil{return nil,e}
        if e=budget.spendReceipt(8,item.Kind,item.Field,item.GoType);e!=nil{return nil,e}
        out.Writes=append(out.Writes,item);prior=store.index
    }
    if len(usedOps)!=len(block.Instrs)||len(usedPlaces)!=len(f.Places)-1{return fail("incomplete exact formal mutation instruction/place inventory")}
    return out,nil
}
