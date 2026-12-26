package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

const typedIRAtomicPointerRecursiveSourceRefusal = "stock Pointer recursive local node has unproved source/IR use"

type typedIRAtomicPointerRecursiveMethod struct {
    selector *ast.SelectorExpr
    fn *types.Func
    sig *types.Signature
    op string
}
type typedIRAtomicPointerRecursiveCall struct {
    call *ast.CallExpr
    method *typedIRAtomicPointerRecursiveMethod
    bound *ast.Ident
    args []*ast.Ident
    locals []*typedIRAtomicPointerFieldLocal
    compare *ast.BinaryExpr
    other *ast.Ident
    otherLocal *typedIRAtomicPointerFieldLocal
}
type typedIRAtomicPointerRecursiveUse struct {
    call *typedIRAtomicPointerRecursiveCall
    arg int // nonnegative actual call argument; -1 exact comparison operand
}
type typedIRAtomicPointerRecursiveCallInput struct {
    site typedIRAtomicPointerSliceSite
    index int
}
type typedIRAtomicPointerRecursiveFrame struct {
    frame *IRFunction
    owner *typedIRAtomicPointerOwner
    calls []*typedIRAtomicPointerRecursiveCall
    sourceUses map[*ast.Ident]*typedIRAtomicPointerRecursiveUse
    allowedCallInputs map[IRValueID]typedIRAtomicPointerRecursiveCallInput
    callableValues map[IRValueID]bool
    callableLocals map[IRSymbolID]bool
    callablePlaces map[IRPlaceID]bool
}

// Exact finite recursive carrier only: the original named local T
// is itself the checked record with exactly one owner-slice field
// []Pointer[T] of this very same canonical owner. Other admitted
// fields, if any, are the independently proved ordinary scalars. Both recursive edges are
// indirect existing runtime carriers (Slice backing and typed Ptr).
// No general recursive named type or unsafe.Pointer storage grant.
func(q *typedIRAtomicUint64Provider) pointerRecursiveLocalOwner(o *typedIRAtomicPointerOwner)bool{
    if q==nil||o==nil||q.program==nil||q.pointerOwnerID(o.id)!=o{return false}
    shape:=q.pointerOwnerFieldShape(o.elem)
    if shape==nil||shape.owner!=o||!types.Identical(shape.named,o.elem){return false}
    facts,ok:=concreteGoMemoryLayout(o.elem,q.program.GoSizes)
    return ok&&facts.Width>0
}
func(q *typedIRAtomicUint64Provider) pointerRecursiveSourceReject(node ast.Node)error{
    if q!=nil&&q.program!=nil&&node!=nil{
        span:=q.program.SpanNode(node)
        if span.File!=0&&span.End>span.Start{return irUnsupported(span,typedIRAtomicPointerRecursiveSourceRefusal)}
    }
    return fmt.Errorf("stock Pointer recursive local node lacks actual checked source location")
}

// Source-only selection of recursive pointer value uses inside the
// already positively checked local field owner frame. A known local
// node/nil may be supplied only to exact canonical bound stock
// Pointer[T] Store/Swap/CAS. Load/Swap node results and another known
// local node/nil may be observed only in a checked equality expression.
// No result is dereferenced/stored/returned or given to unknown calls.
func(q *typedIRAtomicUint64Provider) pointerRecursiveFrameSource(f *IRFunction,parents map[ast.Node]ast.Node,
    byObject map[*types.Var]*typedIRAtomicPointerFieldLocal,info *types.Info)(*typedIRAtomicPointerRecursiveFrame,error){
    fail:=func(n ast.Node)(*typedIRAtomicPointerRecursiveFrame,error){return nil,q.pointerRecursiveSourceReject(n)}
    if q==nil||q.program==nil||f==nil||info==nil{return nil,fmt.Errorf("missing actual recursive local owner source")}
    var owner *typedIRAtomicPointerOwner
    for _,local:=range byObject{
        if local==nil||local.shape==nil||local.shape.owner==nil{continue}
        if q.pointerRecursiveLocalOwner(local.shape.owner){
            if owner!=nil&&owner!=local.shape.owner{return fail(f.Decl)}
            owner=local.shape.owner
        }
    }
    if owner==nil{return nil,nil}
    for _,local:=range byObject{
        if local==nil||local.shape==nil||local.shape.owner!=owner||!types.Identical(local.shape.named,owner.elem){return fail(f.Decl)}
    }
    result:=&typedIRAtomicPointerRecursiveFrame{frame:f,owner:owner,
        sourceUses:map[*ast.Ident]*typedIRAtomicPointerRecursiveUse{},
        allowedCallInputs:map[IRValueID]typedIRAtomicPointerRecursiveCallInput{},
        callableValues:map[IRValueID]bool{},callableLocals:map[IRSymbolID]bool{},callablePlaces:map[IRPlaceID]bool{}}
    nodePointer:=types.NewPointer(owner.elem)
    method:=func(selector *ast.SelectorExpr)*typedIRAtomicPointerRecursiveMethod{
        if selector==nil{return nil}
        sel:=info.Selections[selector]
        if sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1{return nil}
        fn,ok:=sel.Obj().(*types.Func)
        if !ok||fn==nil||!q.pointerMethodCandidate(fn){return nil}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),owner.pointer){return nil}
        bound:=typedIRSignatureWithoutReceiver(sig)
        var args,rets []types.Type
        switch fn.Name(){
        case "Load":rets=[]types.Type{nodePointer}
        case "Store":args=[]types.Type{nodePointer}
        case "Swap":args,rets=[]types.Type{nodePointer},[]types.Type{nodePointer}
        case "CompareAndSwap":args,rets=[]types.Type{nodePointer,nodePointer},[]types.Type{types.Typ[types.Bool]}
        default:return nil
        }
        if !irStdSignature(bound,false,args,rets)||!typedIRStockBoundSignatureMatches(info.TypeOf(selector),bound){return nil}
        return &typedIRAtomicPointerRecursiveMethod{selector,fn.Origin(),bound,fn.Name()}
    }
    retained:=map[*types.Var]*typedIRAtomicPointerRecursiveMethod{}
    for n:=range parents{
        a,ok:=n.(*ast.AssignStmt)
        if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
        sel,ok:=a.Rhs[0].(*ast.SelectorExpr)
        if !ok{continue}
        m:=method(sel)
        if m==nil{continue}
        lhs,ok:=a.Lhs[0].(*ast.Ident)
        if !ok{return fail(a)}
        obj,ok:=info.Defs[lhs].(*types.Var)
        if !ok||obj==nil||retained[obj]!=nil||!typedIRStockBoundSignatureMatches(obj.Type(),m.sig){return fail(a)}
        retained[obj]=m
    }
    for n,parent:=range parents{
        ident,ok:=n.(*ast.Ident)
        if !ok{continue}
        obj,_:=info.Uses[ident].(*types.Var)
        if retained[obj]==nil{continue}
        c,ok:=parent.(*ast.CallExpr)
        if !ok||c.Fun!=ident{return fail(ident)}
    }
    isNil:=func(id *ast.Ident)bool{return id!=nil&&id.Name=="nil"&&info.Uses[id]==types.Universe.Lookup("nil")}
    for n:=range parents{
        c,ok:=n.(*ast.CallExpr)
        if !ok{continue}
        var m *typedIRAtomicPointerRecursiveMethod
        var bound *ast.Ident
        switch x:=c.Fun.(type){
        case *ast.SelectorExpr:m=method(x)
        case *ast.Ident:
            obj,_:=info.Uses[x].(*types.Var)
            m=retained[obj]
            if m!=nil{bound=x}
        }
        if m==nil{continue}
        if c.Ellipsis.IsValid()||len(c.Args)!=m.sig.Params().Len(){return fail(c)}
        call:=&typedIRAtomicPointerRecursiveCall{call:c,method:m,bound:bound}
        for j,arg:=range c.Args{
            id,ok:=arg.(*ast.Ident)
            if !ok{return fail(arg)}
            call.args=append(call.args,id)
            if isNil(id){call.locals=append(call.locals,nil);continue}
            obj,_:=info.Uses[id].(*types.Var)
            local:=byObject[obj]
            if local==nil||local.shape.owner!=owner||!types.Identical(obj.Type(),nodePointer)||result.sourceUses[id]!=nil{return fail(id)}
            call.locals=append(call.locals,local)
            result.sourceUses[id]=&typedIRAtomicPointerRecursiveUse{call,j}
        }
        if m.op=="Load"||m.op=="Swap"{
            compare,ok:=parents[c].(*ast.BinaryExpr)
            // The selected ordinary observation is a call on the left
            // followed by its checked known local pointer/nil. No
            // arbitrary pointer-return dataflow or loaded dereference.
            if !ok||compare.X!=c||(compare.Op!=token.EQL&&compare.Op!=token.NEQ){return fail(c)}
            other,ok:=compare.Y.(*ast.Ident)
            if !ok{return fail(compare)}
            call.compare=compare;call.other=other
            if !isNil(other){
                obj,_:=info.Uses[other].(*types.Var)
                local:=byObject[obj]
                if local==nil||local.shape.owner!=owner||!types.Identical(obj.Type(),nodePointer)||result.sourceUses[other]!=nil{return fail(other)}
                call.otherLocal=local
                result.sourceUses[other]=&typedIRAtomicPointerRecursiveUse{call,-1}
            }
        }
        result.calls=append(result.calls,call)
    }
    if len(result.calls)==0{return fail(f.Decl)}
    return result,nil
}

// Rejoin the source selection to the actual evaluated bound callable,
// concrete canonical method instance, ordered args, and direct result
// observation. The ordinary pointer method proof independently
// rechecks its exact sampled local/indexed owner address afterwards;
// this helper does not recursively ask it to rerun the field proof.
func(q *typedIRAtomicUint64Provider) pointerRecursiveFrameActual(r *typedIRAtomicPointerRecursiveFrame,
    info *types.Info,allSites,valueSites map[IRValueID]typedIRAtomicPointerSliceSite,
    loaded map[IRValueID]*typedIRAtomicPointerFieldUse,accepted map[IRValueID]bool,counts map[IRValueID]int)error{
    fail:=func()error{return fmt.Errorf("stock Pointer recursive local node proof differs from actual checked source/IR")}
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Graph==nil||r==nil||r.owner==nil||r.frame==nil||
        info==nil||!q.pointerRecursiveLocalOwner(r.owner)||len(r.allowedCallInputs)!=0{return fail()}
    p,b,f:=q.program,q.bindings,r.frame
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    nodePointer:=types.NewPointer(r.owner.elem)
    isNodeValue:=func(v IRValueID)bool{
        return v!=0&&int(v)<len(f.Values)&&types.Identical(goType(f.Values[v].Type),nodePointer)
    }
    boolResult:=func(i IRInstr,expected types.Type)bool{
        if expected==nil{return false}
        basic,ok:=expected.Underlying().(*types.Basic)
        return ok&&basic.Info()&types.IsBoolean!=0&&len(i.Results)==1&&i.Results[0]!=0&&int(i.Results[0])<len(f.Values)&&
            types.Identical(goType(f.Values[i.Results[0]].Type),expected)
    }
    unique:=func(span IRSpan,op IROp)(typedIRAtomicPointerSliceSite,bool){
        var site typedIRAtomicPointerSliceSite
        count:=0
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Span==span&&i.Op==op{site=typedIRAtomicPointerSliceSite{bb.ID,j,i};count++}
        }}
        return site,count==1&&site.block==f.Entry
    }
    for _,call:=range r.calls{
        cs,ok:=unique(p.SpanNode(call.call),IRCall)
        if !ok{return fail()}
        i:=cs.instr
        if i.Callee==0||i.Symbol!=0||i.Instance!=0||i.Receiver!=IRReceiverNone||len(i.Places)!=0||
            len(i.Inputs)!=len(call.args)||i.Ellipsis||i.Spread||!typedIRStockBoundSignatureMatches(goType(i.Type),call.method.sig){return fail()}
        methodSite,ok:=unique(p.SpanNode(call.method.selector),IRMethodRef)
        if !ok{return fail()}
        m:=methodSite.instr
        fn,ok:=q.symbol(m.Symbol).(*types.Func)
        instance:=b.Graph.Instance(m.Instance)
        if !ok||fn!=call.method.fn||!q.pointerMethodCandidate(fn)||instance==nil||!instance.External||
            instance.Origin!=fn||instance.Signature==nil||instance.Signature.Recv()==nil||
            !types.Identical(instance.Signature.Recv().Type(),r.owner.pointer)||
            !typedIRStockBoundSignatureMatches(typedIRSignatureWithoutReceiver(instance.Signature),call.method.sig)||
            len(m.Results)!=1||m.Results[0]==0||len(m.Inputs)!=1||m.Callee!=0||
            !typedIRStockBoundSignatureMatches(goType(m.Type),call.method.sig)||q.checkPointerLocalCallable(f,m)!=nil{return fail()}
        r.callableValues[m.Results[0]]=true
        calleeSite:=allSites[i.Callee]
        if calleeSite.block!=f.Entry||calleeSite.index>=cs.index{return fail()}
        if call.bound==nil{
            if i.Callee!=m.Results[0]||calleeSite.index!=methodSite.index{return fail()}
        }else{
            obj,ok:=info.Uses[call.bound].(*types.Var)
            l:=calleeSite.instr
            if !ok||obj==nil||l.Op!=IRLoad||l.Span!=p.SpanNode(call.bound)||len(l.Places)!=1||
                len(l.Results)!=1||l.Results[0]!=i.Callee||q.checkPointerLocalCallable(f,m)!=nil{return fail()}
            placeID:=l.Places[0]
            if placeID==0||int(placeID)>=len(f.Places){return fail()}
            place:=f.Places[placeID]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
                p.Symbols[place.Symbol].Object!=obj||b.locals[f.Instance][obj]!=place.Symbol{return fail()}
            stores:=0
            for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
                if op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==m.Results[0]&&len(op.Places)==1{
                    id:=op.Places[0]
                    if id==0||int(id)>=len(f.Places)||f.Places[id].Symbol!=place.Symbol||
                        bb.ID!=f.Entry||j<=methodSite.index||j>=calleeSite.index{return fail()}
                    stores++
                }
            }}
            if stores!=1{return fail()}
            r.callableLocals[place.Symbol]=true
            r.callableValues[i.Callee]=true
            for _,pl:=range f.Places[1:]{
                if pl.Symbol!=place.Symbol{continue}
                if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
                    !typedIRStockBoundSignatureMatches(goType(pl.Type),call.method.sig){return fail()}
                r.callablePlaces[pl.ID]=true
            }
        }
        if cs.index!=calleeSite.index+len(call.args)+1{return fail()}
        for j,id:=range call.args{
            value:=i.Inputs[j]
            site:=valueSites[value]
            if !isNodeValue(value)||site.block!=f.Entry||site.index!=calleeSite.index+j+1||site.instr.Span!=p.SpanNode(id)||
                accepted[value]||counts[value]!=1||len(site.instr.Results)!=1||site.instr.Results[0]!=value{return fail()}
            if call.locals[j]!=nil{
                use:=loaded[value]
                role:=r.sourceUses[id]
                if use==nil||use.local!=call.locals[j]||use.ident!=id||use.recursive!=role||role==nil||
                    role.call!=call||role.arg!=j||site.instr.Op!=IRLoad||use.local.storeIndex>=site.index{return fail()}
            }else{
                if site.instr.Op!=IRZero||len(site.instr.Inputs)!=0||len(site.instr.Places)!=0||
                    info.Uses[id]!=types.Universe.Lookup("nil"){return fail()}
            }
            accepted[value]=true
            r.allowedCallInputs[value]=typedIRAtomicPointerRecursiveCallInput{cs,j}
        }
        if call.method.op=="Store"{
            if len(i.Results)!=0{return fail()}
            continue
        }
        if call.method.op=="CompareAndSwap"{
            if !boolResult(i,types.Typ[types.Bool]){return fail()}
            continue
        }
        if len(i.Results)!=1||!isNodeValue(i.Results[0])||call.compare==nil||call.other==nil{return fail()}
        rv:=i.Results[0]
        if accepted[rv]||counts[rv]!=1||valueSites[rv].block!=f.Entry||valueSites[rv].index!=cs.index{return fail()}
        if call.otherLocal==nil{
            compare,ok:=unique(p.SpanNode(call.compare),IRIsNil)
            x:=compare.instr
            if !ok||compare.index!=cs.index+1||x.Token!=call.compare.Op||len(x.Inputs)!=1||x.Inputs[0]!=rv||!boolResult(x,info.TypeOf(call.compare))||
                info.Uses[call.other]!=types.Universe.Lookup("nil"){return fail()}
        }else{
            compare,ok:=unique(p.SpanNode(call.compare),IRBinary)
            x:=compare.instr
            if !ok||compare.index!=cs.index+2||x.Token!=call.compare.Op||len(x.Inputs)!=2||x.Inputs[0]!=rv||!boolResult(x,info.TypeOf(call.compare)){return fail()}
            value:=x.Inputs[1]
            site:=valueSites[value]
            use:=loaded[value]
            role:=r.sourceUses[call.other]
            if !isNodeValue(value)||site.block!=f.Entry||site.index!=cs.index+1||site.instr.Op!=IRLoad||
                site.instr.Span!=p.SpanNode(call.other)||use==nil||use.local!=call.otherLocal||use.ident!=call.other||
                use.recursive!=role||role==nil||role.call!=call||role.arg!=-1||use.local.storeIndex>=site.index||
                accepted[value]||counts[value]!=1{return fail()}
            accepted[value]=true
        }
        accepted[rv]=true
    }
    return nil
}

func(r *typedIRAtomicPointerRecursiveFrame) allowsCallInput(f *IRFunction,block IRBlockID,index int,i IRInstr,v IRValueID)bool{
    if r==nil||r.frame!=f||i.Op!=IRCall{return false}
    input,ok:=r.allowedCallInputs[v]
    if !ok||input.site.block!=block||input.site.index!=index||input.site.instr.Span!=i.Span||
        input.site.instr.Callee!=i.Callee||input.site.instr.Type!=i.Type||input.index<0||input.index>=len(i.Inputs)||
        i.Inputs[input.index]!=v{return false}
    return true
}
