package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "sort"
)

type typedIRArchiveEndianReadSourceRow struct{
    Name string `json:"name"`
    Type string `json:"go_type"`
    Value string `json:"value,omitempty"`
    File string `json:"go_file"`
    FileSHA string `json:"go_sha256"`
    DeclStart int `json:"declaration_start"`
    DeclEnd int `json:"declaration_end"`
    DeclSHA string `json:"declaration_sha256"`
}
type typedIRArchiveEndianReadPhysicalSite struct{
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Value IRValueID `json:"value"`
    Place IRPlaceID `json:"place,omitempty"`
}
type typedIRArchiveEndianReadReturn struct{
    Block IRBlockID `json:"block"`
    Values []IRValueID `json:"values"`
    ResultSlots []IRSymbolID `json:"result_slots,omitempty"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
    InputAlias []bool `json:"input_alias"`
    ErrorCut bool `json:"caller_error_cut"`
}
type typedIRArchiveEndianReadGuard struct{
    Block IRBlockID `json:"block"`
    Predicate IRValueID `json:"predicate"`
    TrueReturn IRBlockID `json:"true_return"`
    FalseTarget IRBlockID `json:"false_target"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
}
type typedIRArchiveLocalEndianReadReceipt struct{
    Schema string `json:"schema"`
    DataFormal IRSymbolID `json:"data_formal"`
    ScalarFormal IRSymbolID `json:"scalar_formal"`
    Constants []typedIRArchiveEndianReadSourceRow `json:"constants"`
    CallerError typedIRArchiveEndianReadSourceRow `json:"caller_error"`
    CallerErrorSymbol IRSymbolID `json:"caller_error_symbol"`
    CallerErrorLoads []typedIRArchiveEndianReadPhysicalSite `json:"caller_error_loads"`
    StockOwner string `json:"stock_owner"`
    StockMethod string `json:"stock_method"`
    StockSelection []int `json:"stock_selection"`
    StockWidth int `json:"stock_width"`
    StockReceiver typedIRArchiveEndianReadPhysicalSite `json:"stock_receiver"`
    StockCallable typedIRArchiveEndianReadPhysicalSite `json:"stock_callable"`
    StockCall typedIRArchiveEndianReadPhysicalSite `json:"stock_call"`
    StockInstance IRInstanceID `json:"stock_instance"`
    StockDescriptor IRValueID `json:"stock_descriptor"`
    Guards []typedIRArchiveEndianReadGuard `json:"guards"`
    Returns []typedIRArchiveEndianReadReturn `json:"returns"`
    StartupAuthority bool `json:"startup_authority"`
    EmissionAuthority bool `json:"emission_authority"`
}

func (source *typedIRArchiveFocusEndianReadSource) checkedIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveLocalEndianReadReceipt,error){
    fail:=func(reason string)(*typedIRArchiveLocalEndianReadReceipt,error){return nil,fmt.Errorf("focused endian read IR: %s",reason)}
    if source==nil||source.root==nil||source.root.owner==nil||source.root.owner.Info==nil||source.sig==nil||source.call==nil||
        source.cut==nil||source.data==nil||source.flag==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||budget==nil||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Packages[1].Globals)!=0||p.Packages[1].InitFunction!=0||
        len(p.Packages[1].InitFuncs)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Decl!=source.root.decl||f.Body!=source.root.decl.Body||
        f.Receiver!=0||f.InitOwner||f.Instance==0||len(f.Params)!=2||len(f.Results)!=3||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail("different actual private checked byte descriptor/error frame")}
    info:=source.root.owner.Info
    byteSlice:=types.NewSlice(types.Typ[types.Uint8]);errType:=types.Universe.Lookup("error").Type()
    method,e:=typedIREndianMethodPlan(p,source.method)
    if e!=nil||method==nil||method.method!=source.method||method.owner.variable!=source.endian||method.put||
        method.width!=source.width||!typedIRStockBoundSignatureMatches(source.bound,method.signature)||
        info.Uses[source.endianValue.Sel]!=source.endian||info.Uses[source.methodSelector.Sel]!=source.method||
        info.Selections[source.methodSelector]!=source.selection||source.selection.Indirect(){
        return fail("different actual canonical checked endian read identity")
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
    localSymbol:=func(v *types.Var)IRSymbolID{
        id:=b.locals[f.Instance][v]
        if v==nil||id==0||int(id)>=len(p.Symbols){return 0}
        sym:=p.Symbols[id]
        if sym.Object!=v||sym.Kind!=IRSymbolVar||sym.Global||sym.External||!same(typeAt(sym.Type),v.Type()){return 0}
        return id
    }
    data,flag:=localSymbol(source.data),localSymbol(source.flag)
    if data==0||flag==0||data==flag||f.Params[0]!=data||f.Params[1]!=flag{return fail("different actual input formal slots")}
    slots:=map[IRSymbolID]bool{data:true,flag:true}
    for j,id:=range f.Results{
        v:=source.sig.Results().At(j)
        if id==0||int(id)>=len(p.Symbols)||slots[id]||p.Symbols[id].Kind!=IRSymbolVar||p.Symbols[id].Global||p.Symbols[id].External||
            !same(typeAt(p.Symbols[id].Type),v.Type())||(v.Name()!=""&&localSymbol(v)!=id){
            return fail("different actual distinct checked result slots")
        }
        slots[id]=true
    }
    for v:=range source.locals{
        id:=localSymbol(v);if id==0||slots[id]{return fail("different distinct checked private scalar slots")}
        slots[id]=true
    }
    named:=source.sig.Results().At(0).Name()!=""
    locals:=map[IRSymbolID]bool{}
    for _,id:=range f.Locals{
        if id==data||id==flag||!slots[id]||locals[id]{return fail("different exact private local slot inventory")}
        locals[id]=true
    }
    expectedLocals:=len(source.locals);if named{expectedLocals+=3}
    if len(locals)!=expectedLocals{return fail("different complete private local slot census")}
    if named{for _,id:=range f.Results{if !locals[id]{return fail("missing exact named result storage")}}}
    for v:=range source.locals{if !locals[localSymbol(v)]{return fail("missing private checked scalar storage")}}
    out:=&typedIRArchiveLocalEndianReadReceipt{Schema:"go2rust-archive-diagnostic-focused-endian-read/v1",
        DataFormal:data,ScalarFormal:flag,StockOwner:source.endian.Name(),StockMethod:source.method.Name(),
        StockWidth:source.width,StockSelection:append([]int(nil),source.selection.Index()...),Constants:[]typedIRArchiveEndianReadSourceRow{},
        CallerErrorLoads:[]typedIRArchiveEndianReadPhysicalSite{},Guards:[]typedIRArchiveEndianReadGuard{},Returns:[]typedIRArchiveEndianReadReturn{}}
    sourceRow:=func(obj types.Object,decl typedIRArchiveEndianReadDecl,value string)(typedIRArchiveEndianReadSourceRow,error){
        typ,e:=budget.typeText(obj.Type());if e!=nil{return typedIRArchiveEndianReadSourceRow{},e}
        row:=typedIRArchiveEndianReadSourceRow{Name:obj.Name(),Type:typ,Value:value,File:decl.path,FileSHA:decl.fileSHA,
            DeclStart:decl.span[0],DeclEnd:decl.span[1],DeclSHA:decl.declSHA}
        if e=budget.spendReceipt(1,row.Name,row.Type,row.Value,row.File,row.FileSHA,row.DeclSHA);e!=nil{return typedIRArchiveEndianReadSourceRow{},e}
        return row,nil
    }
    consts:=[]typedIRArchiveEndianReadConst{}
    for _,c:=range source.constants{consts=append(consts,c)}
    sort.Slice(consts,func(i,j int)bool{return consts[i].object.Name()<consts[j].object.Name()})
    for _,c:=range consts{
        row,e:=sourceRow(c.object,c.source,c.object.Val().ExactString());if e!=nil{return nil,e}
        out.Constants=append(out.Constants,row)
    }
    out.CallerError,e=sourceRow(source.cut,source.cutSource,"");if e!=nil{return nil,e}
    byKind:=map[IROp][]typedIRArchiveFocusEndianAppendOp{}
    producers:=map[IRValueID]typedIRArchiveFocusEndianAppendOp{}
    uses:=map[IRValueID]int{}
    total:=0
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=&f.Blocks[bi]
        if block.ID!=IRBlockID(bi){return fail("different exact private block identity")}
        for index:=range block.Instrs{
            op:=&block.Instrs[index];total++
            switch op.Op{
            case IRDeclare,IRZero,IRLoad,IRStore,IRLen,IRConst,IRBinary,IRConvert,IRSliceView,IRMethodRef,IRCall:
            default:return fail("unproved physical operation outside checked read-only descriptor profile")
            }
            if op.Closure!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault||op.Spread||op.Ellipsis||
                op.Index!=0||len(op.FieldPath)!=0||op.DeclaringReceiver!=0{return fail("unproved physical metadata")}
            if op.Op!=IRMethodRef&&(op.Receiver!=IRReceiverNone||op.Instance!=0)||
                op.Op!=IRCall&&op.Callee!=0||op.Op!=IRSliceView&&op.BoundMask!=0||
                op.Op!=IRConst&&op.Constant!=nil||op.Op!=IRBinary&&op.Token!=token.ILLEGAL||
                op.Op!=IRMethodRef&&op.Op!=IRLen&&op.Op!=IRDeclare&&op.Symbol!=0{return fail("unproved operation-specific metadata")}
            point:=typedIRArchiveFocusEndianAppendOp{block.ID,index,op}
            byKind[op.Op]=append(byKind[op.Op],point)
            if len(op.Results)>1{return fail("unproved tuple expression operation")}
            for _,id:=range op.Results{
                if id==0||valueType(id)==nil||producers[id].op!=nil{return fail("different unique actual typed value producer")}
                producers[id]=point
            }
            for _,id:=range op.Inputs{uses[id]++};if op.Callee!=0{uses[op.Callee]++}
        }
        for _,id:=range block.Term.Inputs{uses[id]++}
    }
    if len(producers)!=len(f.Values)-1{return fail("different complete typed value inventory")}
    for id:=range producers{if uses[id]!=1{return fail("different exact expression value use census")}}
    usedOps:=map[*IRInstr]bool{}
    usedPlaces:=map[IRPlaceID]bool{}
    usedBlocks:=map[IRBlockID]bool{}
    useOp:=func(q typedIRArchiveFocusEndianAppendOp)bool{
        if q.op==nil||usedOps[q.op]{return false};usedOps[q.op]=true;return true
    }
    place:=func(id IRPlaceID,node ast.Node,symbol IRSymbolID,global bool)bool{
        if id==0||int(id)>=len(f.Places)||symbol==0||int(symbol)>=len(p.Symbols)||usedPlaces[id]{return false}
        row:=f.Places[id];sym:=p.Symbols[symbol]
        if row.ID!=id||row.Kind!=IRPlaceSymbol||row.Symbol!=symbol||row.Type!=sym.Type||row.Parent!=0||row.Base!=0||row.Index!=0||
            len(row.Field)!=0||row.Span!=p.SpanNode(node)||sym.Global!=global{return false}
        usedPlaces[id]=true;return true
    }
    at:=func(kind IROp,node ast.Node,block IRBlockID,symbol IRSymbolID)typedIRArchiveFocusEndianAppendOp{
        var found typedIRArchiveFocusEndianAppendOp
        for _,q:=range byKind[kind]{
            if q.block!=block||q.op.Span!=p.SpanNode(node){continue}
            if symbol!=0{
                if kind==IRStore{
                    if len(q.op.Places)!=1||q.op.Places[0]==0||int(q.op.Places[0])>=len(f.Places)||f.Places[q.op.Places[0]].Symbol!=symbol{continue}
                }else if q.op.Symbol!=symbol{continue}
            }
            if found.op!=nil{return typedIRArchiveFocusEndianAppendOp{}}
            found=q
        }
        return found
    }
    single:=func(q typedIRArchiveFocusEndianAppendOp,id IRValueID)bool{
        if q.op==nil||len(q.op.Results)!=1||q.op.Results[0]!=id||id==0||int(id)>=len(f.Values){return false}
        if q.op.Op==IRCall{
            // Calls carry the actual bound callable signature in Type;
            // the one evaluated result has that signature's result type.
            signature,ok:=typeAt(q.op.Type).(*types.Signature)
            return ok&&types.Identical(signature,source.bound)&&signature.Results().Len()==1&&
                same(valueType(id),signature.Results().At(0).Type())
        }
        return q.op.Type==f.Values[id].Type
    }
    siteRow:=func(q typedIRArchiveFocusEndianAppendOp,value IRValueID,pid IRPlaceID)typedIRArchiveEndianReadPhysicalSite{
        return typedIRArchiveEndianReadPhysicalSite{Block:q.block,Index:q.index,Value:value,Place:pid}
    }
    var expression func(ast.Expr,IRValueID,IRBlockID,int,ast.Node)(int,bool)
    expression=func(node ast.Expr,id IRValueID,block IRBlockID,limit int,context ast.Node)(int,bool){
        no:=func()(int,bool){return -1,false}
        if node==nil{return no()}
        originalNode:=node
        node=ast.Unparen(node)
        q:=producers[id];op:=q.op
        if op==nil||q.block!=block||q.index>=limit||!single(q,id)||usedOps[op]{return no()}
        expected:=info.TypeOf(node);actual:=valueType(id)
        checkedConst:=info.Types[node].Value
        nilLiteral:=false
        if ident,ok:=node.(*ast.Ident);ok{nilLiteral=info.Uses[ident]==types.Universe.Lookup("nil")}
        if nilLiteral{
            if op.Op!=IRZero||op.Span!=p.SpanNode(originalNode)||len(op.Inputs)!=0||len(op.Places)!=0||
                (!same(actual,byteSlice)&&!same(actual,errType))||!useOp(q){return no()}
            return q.index,true
        }
        explicitConversion:=false
        if call,ok:=node.(*ast.CallExpr);ok{explicitConversion=info.Types[call.Fun].IsType()}
        if !explicitConversion&&!same(actual,expected){
            // Existing lowerer inserts only checked assignable implicit
            // conversions, at the operand or its assignment/return site.
            if op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0||
                (op.Span!=p.SpanNode(node)&&(context==nil||op.Span!=p.SpanNode(context)))||
                !same(valueType(op.Inputs[0]),expected)||!types.AssignableTo(expected,actual)||!useOp(q){return no()}
            return expression(node,op.Inputs[0],block,q.index,context)
        }
        if !same(actual,expected)||op.Span!=p.SpanNode(node)||!useOp(q){return no()}
        if checkedConst!=nil{
            if op.Op!=IRConst||len(op.Inputs)!=0||len(op.Places)!=0||op.Constant==nil||
                op.Constant.Kind()!=checkedConst.Kind()||!constant.Compare(op.Constant,token.EQL,checkedConst){return no()}
            return q.index,true
        }
        operands:=func(nodes []ast.Expr,values []IRValueID)(int,bool){
            if len(nodes)!=len(values)||len(nodes)==0{return no()}
            first,previous:=-1,-1
            for j,child:=range nodes{
                start,ok:=expression(child,values[j],block,q.index,node)
                if !ok||start<=previous{return no()}
                if first<0{first=start};previous=producers[values[j]].index
            }
            return first,true
        }
        switch x:=node.(type){
        case *ast.Ident:
            obj,ok:=info.Uses[x].(*types.Var)
            if !ok||op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0{return no()}
            if obj==source.cut{
                if !source.cutUses[x]{return no()}
                pid:=op.Places[0]
                if pid==0||int(pid)>=len(f.Places){return no()}
                symbol:=f.Places[pid].Symbol
                if symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=source.cut||p.Symbols[symbol].External||
                    p.Symbols[symbol].Kind!=IRSymbolVar||!same(typeAt(p.Symbols[symbol].Type),errType)||
                    !place(pid,x,symbol,true)||(out.CallerErrorSymbol!=0&&out.CallerErrorSymbol!=symbol){return no()}
                out.CallerErrorSymbol=symbol;out.CallerErrorLoads=append(out.CallerErrorLoads,siteRow(q,id,pid))
            }else{
                symbol:=localSymbol(obj)
                if (obj!=source.data&&obj!=source.flag&&source.locals[obj]==nil)||!place(op.Places[0],x,symbol,false){return no()}
            }
            return q.index,true
        case *ast.BinaryExpr:
            if op.Op!=IRBinary||op.Token!=x.Op||len(op.Places)!=0{return no()}
            return operands([]ast.Expr{x.X,x.Y},op.Inputs)
        case *ast.SliceExpr:
            mask:=uint8(0);xs:=[]ast.Expr{x.X}
            if x.Low!=nil{mask|=1;xs=append(xs,x.Low)}
            if x.High!=nil{mask|=2;xs=append(xs,x.High)}
            if x.Max!=nil||x.Slice3||op.Op!=IRSliceView||op.BoundMask!=mask||len(op.Places)!=0{return no()}
            return operands(xs,op.Inputs)
        case *ast.CallExpr:
            if x==source.call{
                if op.Op!=IRCall||len(op.Inputs)!=1||len(op.Places)!=0||op.Callee==0||out.StockCall.Value!=0{return no()}
                ref:=producers[op.Callee]
                if ref.op==nil||ref.block!=block||ref.index>=q.index||ref.op.Op!=IRMethodRef||ref.op.Receiver!=IRReceiverCopy||
                    ref.op.Span!=p.SpanNode(x.Fun)||len(ref.op.Inputs)!=1||len(ref.op.Places)!=0||
                    !single(ref,op.Callee)||!same(valueType(op.Callee),source.bound)||!useOp(ref){return no()}
                refPlan,e:=typedIREndianPlanSite(p,b,f,*ref.op)
                if e!=nil||refPlan==nil||refPlan.method==nil||refPlan.method.method!=source.method{return no()}
                recvID:=ref.op.Inputs[0];receiver:=producers[recvID]
                if receiver.op==nil||receiver.block!=block||receiver.index>=ref.index||receiver.op.Op!=IRLoad||
                    receiver.op.Span!=p.SpanNode(x.Fun)||len(receiver.op.Places)!=1||len(receiver.op.Inputs)!=0||
                    !single(receiver,recvID)||!same(valueType(recvID),source.endian.Type())||!useOp(receiver){return no()}
                recvPlan,e:=typedIREndianPlanSite(p,b,f,*receiver.op)
                if e!=nil||recvPlan==nil||recvPlan.global==nil||recvPlan.global.variable!=source.endian{return no()}
                pid:=receiver.op.Places[0]
                if !place(pid,source.endianValue,recvPlan.symbol,true){return no()}
                inst:=b.Graph.Instance(ref.op.Instance)
                if inst==nil||!inst.External||inst.Origin!=source.method||len(inst.Args)!=0||
                    b.functions[ref.op.Instance]!=ref.op.Symbol||!types.Identical(inst.Signature,method.signature){return no()}
                first,ok:=expression(x.Args[0],op.Inputs[0],block,q.index,x)
                if !ok||first<=ref.index{return no()}
                out.StockReceiver=siteRow(receiver,recvID,pid);out.StockCallable=siteRow(ref,op.Callee,0)
                out.StockCall=siteRow(q,id,0);out.StockInstance=ref.op.Instance;out.StockDescriptor=op.Inputs[0]
                return receiver.index,true
            }
            if info.Types[x.Fun].IsType(){
                if op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0||!types.ConvertibleTo(info.TypeOf(x.Args[0]),expected){return no()}
                return operands(x.Args,op.Inputs)
            }
            idName,ok:=ast.Unparen(x.Fun).(*ast.Ident)
            if !ok||info.Uses[idName]!=types.Universe.Lookup("len")||op.Op!=IRLen||len(op.Places)!=0||
                op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup("len"){return no()}
            return operands(x.Args,op.Inputs)
        }
        return no()
    }
    useBlock:=func(id IRBlockID)bool{
        if id==0||int(id)>=len(f.Blocks)||usedBlocks[id]{return false};usedBlocks[id]=true;return true
    }
    current:=f.Entry
    if !useBlock(current){return fail("different actual entry")}
    previous:=-1
    if named{
        // The existing lowerer initializes the actual named result
        // slots at entry from the original declaration, before the body.
        for _,symbol:=range f.Results{
            declaration:=at(IRDeclare,source.root.decl,current,symbol)
            store:=at(IRStore,source.root.decl,current,symbol)
            if declaration.op==nil||store.op==nil||declaration.index<=previous||store.index<=declaration.index||
                declaration.op.Type!=p.Symbols[symbol].Type||len(declaration.op.Inputs)!=0||len(declaration.op.Results)!=0||len(declaration.op.Places)!=0||
                len(store.op.Inputs)!=1||len(store.op.Results)!=0||len(store.op.Places)!=1||store.op.Type!=0||
                !useOp(declaration)||!useOp(store)||!place(store.op.Places[0],source.root.decl,symbol,false){return fail("different exact named result entry initialization")}
            zero:=producers[store.op.Inputs[0]]
            if zero.op==nil||zero.block!=current||zero.index<=declaration.index||zero.index>=store.index||zero.op.Op!=IRZero||
                zero.op.Span!=p.SpanNode(source.root.decl)||!single(zero,store.op.Inputs[0])||len(zero.op.Inputs)!=0||len(zero.op.Places)!=0||
                !same(valueType(store.op.Inputs[0]),typeAt(p.Symbols[symbol].Type))||!useOp(zero){return fail("different exact named result zero")}
            previous=store.index
        }
    }
    returned:=func(r *ast.ReturnStmt,block IRBlockID,after int)bool{
        term:=f.Blocks[block].Term
        if term.Kind!=IRReturn||term.Span!=p.SpanNode(r)||len(term.Targets)!=0||term.UseResultSlots!=named{return false}
        values:=[]IRValueID{}
        stores:=[]typedIRArchiveFocusEndianAppendOp{}
        if named{
            if len(term.Inputs)!=0{return false}
            for _,id:=range f.Results{
                save:=at(IRStore,r,block,id)
                if save.op==nil||len(save.op.Inputs)!=1||len(save.op.Places)!=1||len(save.op.Results)!=0||save.op.Type!=0||
                    !useOp(save)||!place(save.op.Places[0],r,id,false){return false}
                stores=append(stores,save);values=append(values,save.op.Inputs[0])
            }
        }else{
            if len(term.Inputs)!=3{return false}
            values=append(values,term.Inputs...)
        }
        prev:=after
        aliases:=[]bool{}
        cut:=false
        for j,node:=range r.Results{
            if !same(valueType(values[j]),source.sig.Results().At(j).Type()){return false}
            first,ok:=expression(node,values[j],block,len(f.Blocks[block].Instrs),r)
            if !ok||first<=prev{return false};prev=producers[values[j]].index
            id,ident:=ast.Unparen(node).(*ast.Ident)
            if j<2{aliases=append(aliases,!(ident&&info.Uses[id]==types.Universe.Lookup("nil")))}
            if j==2{cut=ident&&info.Uses[id]==source.cut}
        }
        for _,store:=range stores{if store.index<=prev{return false};prev=store.index}
        slots:=[]IRSymbolID{};if named{slots=append(slots,f.Results...)}
        out.Returns=append(out.Returns,typedIRArchiveEndianReadReturn{Block:block,Values:values,ResultSlots:slots,
            Source:typedIRArchiveClosureRejoinSpan(f,term.Span),InputAlias:aliases,ErrorCut:cut})
        return true
    }
    for _,node:=range source.root.decl.Body.List{
        switch stmt:=node.(type){
        case *ast.IfStmt:
            term:=f.Blocks[current].Term
            if term.Kind!=IRBranch||term.Span!=p.SpanNode(stmt)||term.UseResultSlots||len(term.Inputs)!=1||len(term.Targets)!=2||
                !typedIRArchiveEndianReadBool(valueType(term.Inputs[0])){return fail("different exact checked guard branch")}
            first,ok:=expression(stmt.Cond,term.Inputs[0],current,len(f.Blocks[current].Instrs),stmt)
            if !ok||first<=previous{return fail("different ordered checked guard predicate")}
            yes,no:=term.Targets[0],term.Targets[1]
            if !useBlock(yes)||!returned(stmt.Body.List[0].(*ast.ReturnStmt),yes,-1)||!useBlock(no){return fail("different ordered checked guard early return")}
            fall:=f.Blocks[no];if len(fall.Instrs)!=0||fall.Term.Kind!=IRJump||fall.Term.UseResultSlots||
                fall.Term.Span!=p.SpanNode(stmt)||len(fall.Term.Inputs)!=0||len(fall.Term.Targets)!=1{return fail("different exact checked false continuation")}
            out.Guards=append(out.Guards,typedIRArchiveEndianReadGuard{Block:current,Predicate:term.Inputs[0],
                TrueReturn:yes,FalseTarget:no,Source:typedIRArchiveClosureRejoinSpan(f,term.Span)})
            current=fall.Term.Targets[0]
            if !useBlock(current){return fail("different private straight-line continuation")}
            previous=-1
        case *ast.AssignStmt:
            id:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
            obj,_:=info.Defs[id].(*types.Var);symbol:=localSymbol(obj)
            decl:=at(IRDeclare,stmt,current,symbol);save:=at(IRStore,stmt,current,symbol)
            if symbol==0||decl.op==nil||save.op==nil||decl.op.Type!=p.Symbols[symbol].Type||len(decl.op.Inputs)!=0||
                len(decl.op.Results)!=0||len(decl.op.Places)!=0||len(save.op.Inputs)!=1||len(save.op.Results)!=0||len(save.op.Places)!=1||
                save.op.Type!=0||!same(valueType(save.op.Inputs[0]),obj.Type())||!useOp(decl)||!useOp(save)||
                !place(save.op.Places[0],id,symbol,false)||save.index<=decl.index{return fail("different exact checked private scalar declaration/store")}
            start,ok:=expression(stmt.Rhs[0],save.op.Inputs[0],current,decl.index,stmt)
            if !ok||start<=previous{return fail("different actual ordered checked scalar expression")}
            previous=save.index
        case *ast.ReturnStmt:
            if !returned(stmt,current,previous){return fail("different actual final live descriptor/error return")}
        default:return fail("different actual source control statement")
        }
    }
    if len(usedBlocks)!=len(f.Blocks)-1||len(usedPlaces)!=len(f.Places)-1||len(usedOps)!=total||out.StockCall.Value==0||
        len(out.CallerErrorLoads)!=len(source.cutUses)||out.CallerErrorSymbol==0||len(out.Guards)!=len(source.guards)||len(out.Returns)!=len(source.returns){
        return fail("incomplete exact checked expression/slot/branch/place/stock/error inventory")
    }
    if e=budget.spendReceipt(len(out.CallerErrorLoads)*3+len(out.Guards)*4+len(out.Returns)*8+len(out.StockSelection),
        out.Schema,out.StockOwner,out.StockMethod);e!=nil{return nil,e}
    return out,nil
}
