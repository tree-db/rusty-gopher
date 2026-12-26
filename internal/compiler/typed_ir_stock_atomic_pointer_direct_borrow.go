package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// Sealed direct local borrow of a fixed nonrecursive owner-slice
// record. The direct source/IR edge census is provisional until every
// caller root independently passes the original local field proof.
// Only then can the corresponding incoming formal be a borrowed
// field root. This token never authorizes a by-value owner transfer,
// an ordinary unknown call, or a new stock method/renderer.
type typedIRAtomicPointerDirectBorrowFormal struct {
    frame *IRFunction
    instance *typedIRInstance
    object *types.Var
    slot IRSymbolID
    shape *typedIRAtomicPointerFieldSliceShape
    minLength int64
    edges int
    sealed bool
}
type typedIRAtomicPointerDirectBorrowEdge struct {
    caller *IRFunction
    formal *typedIRAtomicPointerDirectBorrowFormal
    call *ast.CallExpr
    argument *ast.Ident
    object *types.Var
    slot IRSymbolID
    block IRBlockID
    index int
    value IRValueID
}
type typedIRAtomicPointerDirectBorrowFrame struct {
    frame *IRFunction
    formal *typedIRAtomicPointerDirectBorrowFormal
    calls map[*ast.Ident]*typedIRAtomicPointerDirectBorrowEdge
}
type typedIRAtomicPointerDirectBorrowSite struct{
    block IRBlockID
    index int
}
type typedIRAtomicPointerDirectBorrowPlan struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    frames map[*IRFunction]*typedIRAtomicPointerDirectBorrowFrame
    targets map[IRInstanceID]*typedIRAtomicPointerDirectBorrowFormal
    sites map[*IRFunction]map[typedIRAtomicPointerDirectBorrowSite]*typedIRAtomicPointerDirectBorrowEdge
}
func(p *typedIRAtomicPointerDirectBorrowPlan) frame(f *IRFunction)*typedIRAtomicPointerDirectBorrowFrame{
    if p==nil{return nil}
    return p.frames[f]
}
func(p *typedIRAtomicPointerDirectBorrowPlan) formal(f *IRFunction)*typedIRAtomicPointerDirectBorrowFormal{
    if p==nil||f==nil{return nil}
    return p.targets[f.Instance]
}
func(p *typedIRAtomicPointerDirectBorrowPlan) admitsCall(f *IRFunction,block IRBlockID,index int,i IRInstr,v IRValueID)bool{
    if p==nil||f==nil{return false}
    edge:=p.sites[f][typedIRAtomicPointerDirectBorrowSite{block,index}]
    return edge!=nil&&edge.formal!=nil&&edge.formal.sealed&&edge.caller==f&&
        i.Op==IRCall&&i.Callee==0&&i.Instance==edge.formal.frame.Instance&&i.Symbol==edge.formal.frame.Symbol&&
        len(i.Inputs)==1&&i.Inputs[0]==v&&edge.value==v&&i.Span==p.program.SpanNode(edge.call)
}

func(q *typedIRAtomicUint64Provider) directBorrowFormal(f *IRFunction,sig *types.Signature)*typedIRAtomicPointerDirectBorrowFormal{
    if q==nil||f==nil||sig==nil||q.program==nil||q.bindings==nil||q.bindings.Graph==nil||
        sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=1||sig.Results().Len()!=1||f.Receiver!=0||len(f.Params)!=1||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||
        f.localResource!=nil||f.Decl==nil||f.Body!=f.Decl.Body{return nil}
    p,b:=q.program,q.bindings
    target:=b.Graph.Instance(f.Instance)
    if f.Symbol==p.Entry||p.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol||
        target==nil||target.External||target.InitOwner||target.Manual!=nil||target.LocalResource!=nil||
        target.Origin==nil||target.Origin.Origin()!=target.Origin||target.Decl!=f.Decl||
        target.Package==nil||target.Package.Info==nil||target.Package.Type!=target.Origin.Pkg()||
        target.Package.Info.Defs[f.Decl.Name]!=target.Origin||target.Signature==nil||!types.Identical(target.Signature,sig)||
        len(b.Graph.byOrigin[target.Origin])!=1||b.Graph.byOrigin[target.Origin][0]!=f.Instance{return nil}
    formal:=target.Signature.Params().At(0)
    shape:=q.pointerOwnerFieldPointer(formal.Type())
    if shape==nil||len(shape.siblings)!=0||types.Identical(shape.owner.elem,shape.named)||
        !types.Identical(target.Signature.Results().At(0).Type(),types.NewPointer(shape.owner.elem))||
        !q.pointerAllowedType(shape.owner.elem,false,map[types.Type]bool{})||
        f.Decl.Type.Params==nil||len(f.Decl.Type.Params.List)!=1||len(f.Decl.Type.Params.List[0].Names)!=1||
        target.Package.Info.Defs[f.Decl.Type.Params.List[0].Names[0]]!=formal{return nil}
    slot:=f.Params[0]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=formal||
        p.Symbols[slot].Global||p.Symbols[slot].External||b.locals[f.Instance][formal]!=slot{return nil}
    return &typedIRAtomicPointerDirectBorrowFormal{frame:f,instance:target,object:formal,slot:slot,shape:shape}
}

// A single-use source-local pointer argument. Matching the checked
// callable target is necessary but is not a pointer custody receipt.
func(q *typedIRAtomicUint64Provider) directBorrowEdge(caller *IRFunction,formal *typedIRAtomicPointerDirectBorrowFormal,expr ast.Expr,ref typedIRCallableRef)(*typedIRAtomicPointerDirectBorrowEdge,error){
    fail:=func()(*typedIRAtomicPointerDirectBorrowEdge,error){return nil,fmt.Errorf("stock Pointer direct borrow actual source/IR edge differs")}
    p,b:=q.program,q.bindings
    if caller==nil||formal==nil||caller==formal.frame||caller.Decl==nil||caller.Body!=caller.Decl.Body||
        caller.Closure!=0||caller.InitOwner||caller.ManualAdapter!=0||caller.localResource!=nil||
        p.Function(caller.Symbol)!=caller||b.functions[caller.Instance]!=caller.Symbol{return fail()}
    owner:=b.Graph.Instance(caller.Instance)
    if owner==nil||owner.Decl!=caller.Decl||owner.Package==nil||owner.Package.Info==nil{return fail()}
    ident,ok:=expr.(*ast.Ident)
    if !ok||owner.Package.Info.Uses[ident]!=formal.instance.Origin||ref.Kind!=typedIRDirectFunction||
        ref.Origin!=formal.instance.Origin||ref.Instance!=formal.frame.Instance||ref.Indirect||ref.DynamicInterface||
        ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||
        ref.Signature==nil||!types.Identical(ref.Signature,formal.instance.Signature){
        return nil,q.pointerFieldSliceReject(expr)
    }
    var call *ast.CallExpr
    count:=0
    ast.Inspect(caller.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.CallExpr);ok&&x.Fun==expr{call=x;count++}
        return true
    })
    if count!=1||call==nil{return nil,q.pointerFieldSliceReject(expr)}
    if len(call.Args)!=1||call.Ellipsis.IsValid(){return nil,q.pointerFieldSliceReject(call)}
    arg,ok:=call.Args[0].(*ast.Ident)
    if !ok{return nil,q.pointerFieldSliceReject(call.Args[0])}
    obj,ok:=owner.Package.Info.Uses[arg].(*types.Var)
    if !ok||!types.Identical(obj.Type(),formal.object.Type()){return nil,q.pointerFieldSliceReject(arg)}
    slot:=b.locals[caller.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=obj||p.Symbols[slot].Global||p.Symbols[slot].External{return fail()}
    slots:=0
    for _,id:=range caller.Locals{if id==slot{slots++}}
    if slots!=1||caller.Receiver==slot{return nil,q.pointerFieldSliceReject(arg)}
    for _,group:=range [][]IRSymbolID{caller.Params,caller.Results,caller.Captures,caller.CapturedCells}{
        for _,id:=range group{if id==slot{return nil,q.pointerFieldSliceReject(arg)}}
    }
    var edge *typedIRAtomicPointerDirectBorrowEdge
    count=0
    for _,block:=range caller.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRCall||i.Span!=p.SpanNode(call){continue}
        if i.Symbol!=formal.frame.Symbol||i.Instance!=formal.frame.Instance||i.Callee!=0||len(i.Inputs)!=1||
            len(i.Results)!=1||i.Closure!=0||i.Receiver!=IRReceiverNone||i.Ellipsis||i.Spread||
            !q.valueMatches(caller,i.Inputs[0],formal.object.Type())||
            !q.valueMatches(caller,i.Results[0],formal.instance.Signature.Results().At(0).Type()){return fail()}
        edge=&typedIRAtomicPointerDirectBorrowEdge{caller:caller,formal:formal,call:call,argument:arg,
            object:obj,slot:slot,block:block.ID,index:j,value:i.Inputs[0]}
        count++
    }}
    if count!=1||edge==nil{return fail()}
    producers,uses:=0,0
    for _,bb:=range caller.Blocks[1:]{for j,i:=range bb.Instrs{
        for _,v:=range i.Results{if v==edge.value{
            if bb.ID!=edge.block||j>=edge.index||i.Op!=IRLoad||i.Span!=p.SpanNode(arg)||
                len(i.Results)!=1||len(i.Inputs)!=0||len(i.Places)!=1||i.Places[0]==0||
                int(i.Places[0])>=len(caller.Places){return fail()}
            pl:=caller.Places[i.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
                pl.Span!=i.Span||pl.Type!=i.Type{return fail()}
            producers++
        }}
        for _,v:=range i.Inputs{if v==edge.value{
            if bb.ID!=edge.block||j!=edge.index{return fail()}
            uses++
        }}
        if i.Callee==edge.value{return fail()}
        for _,c:=range i.SelectCases{if c.Channel==edge.value||c.Send==edge.value{return fail()}}
    }
        for _,v:=range bb.Term.Inputs{if v==edge.value{return fail()}}
    }
    for _,pl:=range caller.Places[1:]{if pl.Base==edge.value||pl.Index==edge.value{return fail()}}
    if producers!=1||uses!=1{return fail()}
    return edge,nil
}

// This lookup only follows the independently verified original field
// initializer/alias census. Earlier immutable stores must lead to the
// exact matched fresh keyed composite and fixed make.
func(q *typedIRAtomicUint64Provider) directBorrowRootLength(proof *typedIRAtomicPointerFieldFrame,edge *typedIRAtomicPointerDirectBorrowEdge)(int64,bool){
    if proof==nil||edge==nil{return 0,false}
    b:=q.bindings
    caller:=b.Graph.Instance(edge.caller.Instance)
    if caller==nil||caller.Package==nil||caller.Package.Info==nil{return 0,false}
    local:=proof.locals[edge.slot]
    if local==nil||local.object!=edge.object{return 0,false}
    for local!=nil{
        if proof.locals[local.symbol]!=local||local.storeIndex<2||local.borrowed!=nil||
            local.shape.owner!=edge.formal.shape.owner||local.shape.field!=edge.formal.shape.field{return 0,false}
        if local.literal!=nil{
            if local.alias!=nil||local.makeCall==nil||local.length<0||local.length>65536{return 0,false}
            return local.length,true
        }
        if local.alias==nil{return 0,false}
        obj,ok:=caller.Package.Info.Uses[local.alias].(*types.Var)
        if !ok{return 0,false}
        prior:=proof.locals[b.locals[edge.caller.Instance][obj]]
        if prior==nil||prior.object!=obj||prior.tid!=local.tid||prior.storeIndex>=local.storeIndex{return 0,false}
        local=prior
    }
    return 0,false
}

// Rebuild the whole direct borrow certificate from the actual current
// program. No cache can outlive mutation of a checked caller or IR.
func(q *typedIRAtomicUint64Provider) pointerDirectBorrowPlan()(*typedIRAtomicPointerDirectBorrowPlan,error){
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil{
        return nil,fmt.Errorf("missing actual direct borrow checked graph")
    }
    p,b:=q.program,q.bindings
    plan:=&typedIRAtomicPointerDirectBorrowPlan{program:p,bindings:b,
        frames:map[*IRFunction]*typedIRAtomicPointerDirectBorrowFrame{},
        targets:map[IRInstanceID]*typedIRAtomicPointerDirectBorrowFormal{},
        sites:map[*IRFunction]map[typedIRAtomicPointerDirectBorrowSite]*typedIRAtomicPointerDirectBorrowEdge{}}
    byOrigin:=map[*types.Func]*typedIRAtomicPointerDirectBorrowFormal{}
    for _,f:=range p.Functions{
        if f==nil||f.Signature==0||int(f.Signature)>=len(p.Types){continue}
        t:=p.Types[f.Signature].Go
        if !q.pointerOwnerFieldSignature(t){continue}
        sig,ok:=t.(*types.Signature)
        if !ok{return nil,q.pointerFieldSliceReject(f.Decl)}
        formal:=q.directBorrowFormal(f,sig)
        if formal==nil||plan.targets[f.Instance]!=nil||byOrigin[formal.instance.Origin]!=nil{
            return nil,q.pointerFieldSliceReject(f.Decl)
        }
        plan.targets[f.Instance]=formal;byOrigin[formal.instance.Origin]=formal
        plan.frames[f]=&typedIRAtomicPointerDirectBorrowFrame{frame:f,formal:formal}
    }
    if len(plan.targets)==0{return nil,nil}
    if b.Graph.expanded!=len(b.Graph.instances){return nil,fmt.Errorf("direct borrow requires the complete current checked graph expansion")}
    for id,refs:=range b.Graph.refs{for expr,ref:=range refs{
        formal:=byOrigin[ref.Origin]
        byInstance:=plan.targets[ref.Instance]
        if formal==nil&&byInstance==nil{continue}
        if formal==nil||formal!=byInstance{return nil,q.pointerFieldSliceReject(expr)}
        caller:=p.Function(b.functions[id])
        if caller==nil||caller.Instance!=id||plan.targets[id]!=nil{return nil,q.pointerFieldSliceReject(expr)}
        edge,err:=q.directBorrowEdge(caller,formal,expr,ref)
        if err!=nil{return nil,err}
        frame:=plan.frames[caller]
        if frame==nil{
            frame=&typedIRAtomicPointerDirectBorrowFrame{frame:caller,calls:map[*ast.Ident]*typedIRAtomicPointerDirectBorrowEdge{}}
            plan.frames[caller]=frame
            plan.sites[caller]=map[typedIRAtomicPointerDirectBorrowSite]*typedIRAtomicPointerDirectBorrowEdge{}
        }
        site:=typedIRAtomicPointerDirectBorrowSite{edge.block,edge.index}
        if frame.formal!=nil||frame.calls[edge.argument]!=nil||plan.sites[caller][site]!=nil{
            return nil,fmt.Errorf("duplicate actual direct borrow edge")
        }
        frame.calls[edge.argument]=edge;plan.sites[caller][site]=edge
    }}
    // Independently join every original selected-frame source
    // reference to an authenticated direct edge; a graph binding or
    // type-compatible indirect route alone cannot complete the census.
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual direct borrow source frame")}
        if f.Body==nil{continue}
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.Package==nil||inst.Package.Info==nil{return nil,fmt.Errorf("missing actual direct borrow source owner")}
        var rejected ast.Node
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if rejected!=nil{return false}
            ident,ok:=n.(*ast.Ident)
            if !ok{return true}
            fn,ok:=inst.Package.Info.Uses[ident].(*types.Func)
            if !ok||byOrigin[fn]==nil{return true}
            matched:=0
            if frame:=plan.frames[f];frame!=nil{for _,edge:=range frame.calls{
                if edge.call.Fun==ident&&edge.formal==byOrigin[fn]{matched++}
            }}
            if matched!=1{rejected=ident;return false}
            return true
        })
        if rejected!=nil{return nil,q.pointerFieldSliceReject(rejected)}
    }
    // No other actual IR call/reference/escape to a selected target
    // may be inferred to be a direct caller.
    targetSymbols:=map[IRSymbolID]*typedIRAtomicPointerDirectBorrowFormal{}
    for _,formal:=range plan.targets{targetSymbols[formal.frame.Symbol]=formal}
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual direct borrow graph frame")}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        byID,bySymbol:=plan.targets[i.Instance],targetSymbols[i.Symbol]
        if byID==nil&&bySymbol==nil{continue}
        edge:=plan.sites[f][typedIRAtomicPointerDirectBorrowSite{block.ID,j}]
        if byID==nil||byID!=bySymbol||edge==nil||edge.formal!=byID||i.Op!=IRCall||
            i.Callee!=0||len(i.Inputs)!=1||i.Inputs[0]!=edge.value{
            return nil,fmt.Errorf("unproved actual direct borrow target route")
        }
    }}}
    for caller,frame:=range plan.frames{
        if len(frame.calls)==0{continue}
        fields,err:=q.pointerFieldSliceFrameWithDirectBorrow(caller,frame)
        if err!=nil{return nil,err}
        for _,edge:=range frame.calls{
            n,ok:=q.directBorrowRootLength(fields,edge)
            if !ok{return nil,fmt.Errorf("direct borrow caller lacks the original verified fixed backing")}
            if edge.formal.edges==0||n<edge.formal.minLength{edge.formal.minLength=n}
            edge.formal.edges++
        }
    }
    for _,formal:=range plan.targets{
        if formal.edges==0{return nil,q.pointerFieldSliceReject(formal.frame.Decl)}
        formal.sealed=true
        if err:=q.checkDirectBorrowedLoad(formal,plan.frames[formal.frame]);err!=nil{return nil,err}
    }
    return plan,nil
}

// Initial sealed callee domain: a checked receiverless local helper
// returns the ordinary pointee from one direct canonical Load at a
// source literal index. Existing field and fixed slice proofs own the
// actual memory places and sampled receiver. The additional complete
// invocation/return census prevents merely binding a method from
// satisfying this read-only borrow certificate.
func(q *typedIRAtomicUint64Provider) checkDirectBorrowedLoad(formal *typedIRAtomicPointerDirectBorrowFormal,frame *typedIRAtomicPointerDirectBorrowFrame)error{
    fail:=func()error{return fmt.Errorf("stock Pointer direct borrowed formal source/IR differs")}
    if formal==nil||!formal.sealed||formal.edges<=0||frame==nil||frame.formal!=formal||frame.frame!=formal.frame{
        return fail()
    }
    p,b,f:=q.program,q.bindings,formal.frame
    if f==nil||f.Body==nil||formal.instance==nil||formal.instance.Package==nil||formal.instance.Package.Info==nil{return fail()}
    info:=formal.instance.Package.Info
    if len(f.Body.List)!=1{return q.pointerFieldSliceReject(f.Decl)}
    ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return q.pointerFieldSliceReject(f.Body.List[0])}
    call,ok:=ret.Results[0].(*ast.CallExpr)
    if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){return q.pointerFieldSliceReject(ret)}
    selector,ok:=call.Fun.(*ast.SelectorExpr)
    if !ok{return q.pointerFieldSliceReject(call)}
    sel:=info.Selections[selector]
    if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||!q.pointerMethodCandidate(sel.Obj())||
        sel.Obj().Name()!="Load"{return q.pointerFieldSliceReject(selector)}
    index,ok:=selector.X.(*ast.IndexExpr)
    if !ok||!types.Identical(info.TypeOf(index),formal.shape.owner.named){return q.pointerFieldSliceReject(selector)}
    field,ok:=index.X.(*ast.SelectorExpr)
    if !ok{return q.pointerFieldSliceReject(index)}
    base,ok:=field.X.(*ast.Ident)
    selection:=info.Selections[field]
    if !ok||info.Uses[base]!=formal.object||selection==nil||selection.Kind()!=types.FieldVal||
        len(selection.Index())!=1||selection.Index()[0]!=formal.shape.ordinal||
        selection.Obj()!=formal.shape.field||!types.Identical(info.TypeOf(field),formal.shape.slice){
        return q.pointerFieldSliceReject(field)
    }
    literal,ok:=index.Index.(*ast.BasicLit)
    if !ok||literal.Kind!=token.INT{return q.pointerFieldSliceReject(index.Index)}
    constantValue:=info.Types[literal].Value
    if constantValue==nil||constantValue.Kind()!=constant.Int{return fail()}
    n,ok:=constant.Int64Val(constantValue)
    if !ok||n<0||n>=formal.minLength{return q.pointerFieldSliceReject(index.Index)}
    ref,ok:=b.Graph.Resolve(f.Instance,selector)
    selected,selectedOK:=sel.Obj().(*types.Func)
    if !ok||!selectedOK||ref.Kind!=typedIRBoundMethod||ref.Origin!=selected.Origin()||ref.DynamicInterface||
        ref.Indirect||ref.Closure!=0||ref.Selection!=sel||ref.ReceiverBase!=index||
        ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||
        !types.Identical(ref.DeclaredReceiver,formal.shape.owner.pointer)||ref.Signature==nil{
        return fail()
    }
    methodInstance:=b.Graph.Instance(ref.Instance)
    if methodInstance==nil||!methodInstance.External||methodInstance.Origin!=ref.Origin||
        methodInstance.Signature==nil||methodInstance.Signature.Recv()==nil||len(methodInstance.Args)!=1||
        !types.Identical(methodInstance.Args[0],formal.shape.owner.elem)||
        !types.Identical(methodInstance.Signature.Recv().Type(),formal.shape.owner.pointer){return fail()}
    signature:=typedIRSignatureWithoutReceiver(methodInstance.Signature)
    if !irStdSignature(signature,false,nil,[]types.Type{formal.instance.Signature.Results().At(0).Type()})||
        !typedIRStockBoundSignatureMatches(ref.Signature,signature){return fail()}
    fields,err:=q.pointerFieldSliceFrameWithDirectBorrow(f,frame)
    if err!=nil{return err}
    if fields==nil||fields.locals[formal.slot]==nil||fields.locals[formal.slot].borrowed!=formal||
        len(fields.headers)!=1||fields.headers[field]==nil{return fail()}
    slices,err:=q.pointerSliceFrameWithField(f,fields)
    if err!=nil{return err}
    if slices==nil||len(slices.indices)!=1{return fail()}
    var indexed IRPlaceID
    for place,x:=range slices.indices{if x!=index{return fail()};indexed=place}
    if indexed==0||int(indexed)>=len(f.Places)||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail()}
    pl:=f.Places[indexed]
    header:=fields.headers[field]
    if pl.Base!=header.value||header.place==0||int(header.place)>=len(f.Places){return fail()}
    fieldPlace:=f.Places[header.place]
    if fieldPlace.Parent==0||int(fieldPlace.Parent)>=len(f.Places){return fail()}
    rootValue:=f.Places[fieldPlace.Parent].Base
    // The sealed one-load helper has no other actual evaluated
    // operations. The checked common field/index proofs above own
    // their actual spans, operands and ordered allocation-free use.
    block:=f.Blocks[f.Entry]
    if len(block.Instrs)!=6{return fail()}
    root,read,idx,address,method,invoke:=block.Instrs[0],block.Instrs[1],block.Instrs[2],
        block.Instrs[3],block.Instrs[4],block.Instrs[5]
    if root.Op!=IRLoad||len(root.Results)!=1||root.Results[0]!=rootValue||
        read.Op!=IRLoad||len(read.Results)!=1||read.Results[0]!=header.value||
        idx.Op!=IRConst||len(idx.Results)!=1||idx.Results[0]!=pl.Index||
        idx.Span!=p.SpanNode(literal)||idx.Constant==nil||idx.Constant.Kind()!=constant.Int||
        !constant.Compare(idx.Constant,token.EQL,constantValue)||
        address.Op!=IRAddress||address.Span!=p.SpanNode(selector)||len(address.Places)!=1||address.Places[0]!=indexed||
        len(address.Results)!=1||method.Op!=IRMethodRef||method.Span!=address.Span||method.Instance!=ref.Instance||
        q.symbol(method.Symbol)!=ref.Origin||method.Receiver!=IRReceiverPointer||len(method.Inputs)!=1||
        method.Inputs[0]!=address.Results[0]||len(method.Results)!=1||
        invoke.Op!=IRCall||invoke.Span!=p.SpanNode(call)||invoke.Callee!=method.Results[0]||
        invoke.Symbol!=0||invoke.Instance!=0||len(invoke.Inputs)!=0||len(invoke.Results)!=1||
        !q.valueMatches(f,invoke.Results[0],formal.instance.Signature.Results().At(0).Type())||
        block.Term.Kind!=IRReturn||block.Term.Span!=p.SpanNode(ret)||block.Term.UseResultSlots||
        len(block.Term.Inputs)!=1||block.Term.Inputs[0]!=invoke.Results[0]{return fail()}
    for _,other:=range f.Blocks[1:]{if other.ID!=f.Entry&&(len(other.Instrs)!=0||other.Term.Kind!=IRUnreachable){return fail()}}
    return nil
}
