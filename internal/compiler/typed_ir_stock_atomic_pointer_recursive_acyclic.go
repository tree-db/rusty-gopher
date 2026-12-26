package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A recursive local node carrier contains strong runtime pointers. Go
// can collect cycles; this ordinary private carrier cannot. Admit only
// exact proved finite local allocations whose union of possible nonnil
// slot writes is acyclic. This is deliberately conservative even if an
// intermediate edge would have been cleared before exit.
func(q *typedIRAtomicUint64Provider) pointerRecursiveAcyclic(f *IRFunction,field *typedIRAtomicPointerFieldFrame,
    slice *typedIRAtomicPointerSliceFrame)error{
    fail:=func()error{return fmt.Errorf("stock Pointer recursive allocation graph differs from actual checked source/IR")}
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Graph==nil||f==nil||field==nil||
        field.recursive==nil||field.recursive.frame!=f||slice==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks){return fail()}
    p,b,r:=q.program,q.bindings,field.recursive
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{return fail()}
    info:=caller.Package.Info
    entry:=f.Blocks[f.Entry]
    sites:=map[IRValueID]typedIRAtomicPointerSliceSite{}
    for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
        for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values)||sites[v].block!=0{return fail()}
            sites[v]=typedIRAtomicPointerSliceSite{bb.ID,j,i}
        }
    }}
    place:=func(id IRPlaceID)*IRPlace{
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return nil}
        return &f.Places[id]
    }
    loadSymbol:=func(v IRValueID)(IRSymbolID,bool){
        s:=sites[v];i:=s.instr
        if s.block!=f.Entry||i.Op!=IRLoad||len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=1||len(i.Inputs)!=0{return 0,false}
        pl:=place(i.Places[0])
        if pl==nil||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||pl.Parent!=0||pl.Base!=0||pl.Index!=0{return 0,false}
        return pl.Symbol,true
    }
    var allocation func(*typedIRAtomicPointerFieldLocal,map[IRSymbolID]bool)*typedIRAtomicPointerFieldLocal
    allocation=func(local *typedIRAtomicPointerFieldLocal,seen map[IRSymbolID]bool)*typedIRAtomicPointerFieldLocal{
        if local==nil||local.shape==nil||local.shape.owner!=r.owner||field.locals[local.symbol]!=local||seen[local.symbol]||
            local.storeIndex<0||local.storeIndex>=len(entry.Instrs){return nil}
        seen[local.symbol]=true
        st:=entry.Instrs[local.storeIndex]
        if st.Op!=IRStore||len(st.Inputs)!=1||len(st.Places)!=1{return nil}
        pl:=place(st.Places[0])
        if pl==nil||pl.Kind!=IRPlaceSymbol||pl.Symbol!=local.symbol{return nil}
        if local.literal!=nil{
            s:=sites[st.Inputs[0]]
            if s.block!=f.Entry||s.instr.Op!=IRComposite||s.instr.Span!=p.SpanNode(local.literal)||s.index>=local.storeIndex{return nil}
            return local
        }
        if local.alias==nil{return nil}
        id,ok:=loadSymbol(st.Inputs[0])
        if !ok||sites[st.Inputs[0]].instr.Span!=p.SpanNode(local.alias){return nil}
        other:=field.locals[id]
        if other==nil||other.storeIndex>=local.storeIndex{return nil}
        return allocation(other,seen)
    }
    var backing func(IRValueID,map[IRSymbolID]bool)*typedIRAtomicPointerFieldLocal
    backing=func(v IRValueID,seen map[IRSymbolID]bool)*typedIRAtomicPointerFieldLocal{
        if !slice.values[v]{return nil}
        if h:=field.headerValues[v];h!=nil{return allocation(h.parent,map[IRSymbolID]bool{})}
        sym,ok:=loadSymbol(v)
        local:=slice.locals[sym]
        if !ok||local==nil||local.owner!=r.owner||local.alias==nil||seen[sym]||
            local.storeIndex<0||local.storeIndex>=len(entry.Instrs)||local.storeIndex>=sites[v].index{return nil}
        seen[sym]=true
        st:=entry.Instrs[local.storeIndex]
        if st.Op!=IRStore||len(st.Inputs)!=1||len(st.Places)!=1{return nil}
        pl:=place(st.Places[0])
        if pl==nil||pl.Kind!=IRPlaceSymbol||pl.Symbol!=sym{return nil}
        return backing(st.Inputs[0],seen)
    }
    addressOrigin:=func(v IRValueID,want *ast.IndexExpr)*typedIRAtomicPointerFieldLocal{
        s:=sites[v];i:=s.instr
        if s.block!=f.Entry||i.Op!=IRAddress||len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=1||len(i.Inputs)!=0{return nil}
        pl:=place(i.Places[0])
        if pl==nil||pl.Kind!=IRPlaceIndex||pl.Type!=r.owner.id||slice.indices[pl.ID]!=want||want==nil||
            pl.Base==0||pl.Index==0||pl.Span!=p.SpanNode(want){return nil}
        return backing(pl.Base,map[IRSymbolID]bool{})
    }
    // An explicitly sampled local indexed pointer may be invoked
    // after the index variable changes. Authenticate the actual sole
    // initializer, never re-evaluate the index at the invocation.
    savedOrigin:=func(v IRValueID,id *ast.Ident)*typedIRAtomicPointerFieldLocal{
        sym,ok:=loadSymbol(v)
        obj,_:=info.Uses[id].(*types.Var)
        if !ok||obj==nil||sym==0||int(sym)>=len(p.Symbols)||p.Symbols[sym].Object!=obj||
            b.locals[f.Instance][obj]!=sym||!types.Identical(obj.Type(),r.owner.pointer){return nil}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,s:=range group{if s==sym{return nil}}
        }
        locals:=0;for _,s:=range f.Locals{if s==sym{locals++}}
        if locals!=1||f.Receiver==sym{return nil}
        var initializer *ast.AssignStmt
        var unary *ast.UnaryExpr
        var index *ast.IndexExpr
        count:=0
        ast.Inspect(f.Body,func(n ast.Node)bool{
            a,ok:=n.(*ast.AssignStmt)
            if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return true}
            name,ok:=a.Lhs[0].(*ast.Ident)
            if !ok||info.Defs[name]!=obj{return true}
            count++;initializer=a
            unary,_=a.Rhs[0].(*ast.UnaryExpr)
            if unary!=nil&&unary.Op==token.AND{index,_=unary.X.(*ast.IndexExpr)}
            return true
        })
        if count!=1||initializer==nil||unary==nil||index==nil{return nil}
        stores,declares:=0,0;var sampled IRValueID;storeIndex:=-1
        for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
            if op.Symbol==sym{
                if op.Op!=IRDeclare||bb.ID!=f.Entry||op.Span!=p.SpanNode(initializer){return nil}
                declares++
            }
            for _,pid:=range op.Places{
                pl:=place(pid)
                if pl==nil{return nil}
                root:=pl
                for root.Parent!=0{
                    if root.Parent>=root.ID{return nil}
                    root=place(root.Parent)
                    if root==nil{return nil}
                }
                if root.Symbol!=sym{continue}
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=sym||pl.Parent!=0||pl.Base!=0||pl.Index!=0||bb.ID!=f.Entry||len(op.Places)!=1{return nil}
                if op.Op==IRLoad{continue}
                if op.Op!=IRStore||len(op.Inputs)!=1||op.Span!=p.SpanNode(initializer){return nil}
                stores++;sampled=op.Inputs[0];storeIndex=j
            }
        }}
        if stores!=1||declares!=1||storeIndex>=sites[v].index||sites[sampled].index>=storeIndex||
            sites[sampled].instr.Span!=p.SpanNode(unary){return nil}
        return addressOrigin(sampled,index)
    }
    // Complete actual callable census. The checked recursive source
    // proof authenticates each argument; this graph proof must not
    // silently omit an additional real or malformed IR invocation.
    callSpans:=map[IRSpan]bool{}
    methodSpans:=map[IRSpan]bool{}
    for _,call:=range r.calls{
        cs,ms:=p.SpanNode(call.call),p.SpanNode(call.method.selector)
        if callSpans[cs]||cs.File==0||ms.File==0{return fail()}
        callSpans[cs]=true;methodSpans[ms]=true
    }
    actualCalls,actualMethods:=map[IRSpan]bool{},map[IRSpan]bool{}
    for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
        if i.Op==IRCall&&r.callableValues[i.Callee]{
            if !callSpans[i.Span]||actualCalls[i.Span]{return fail()}
            actualCalls[i.Span]=true
        }
        if i.Op!=IRCall&&i.Op!=IRMethodRef{continue}
        instance:=b.Graph.Instance(i.Instance)
        if instance==nil||!instance.External||instance.Signature==nil||instance.Signature.Recv()==nil||
            !types.Identical(instance.Signature.Recv().Type(),r.owner.pointer){continue}
        if i.Op!=IRMethodRef||!methodSpans[i.Span]||actualMethods[i.Span]||len(i.Results)!=1||
            !r.callableValues[i.Results[0]]{return fail()}
        actualMethods[i.Span]=true
    }}
    if len(actualCalls)!=len(callSpans)||len(actualMethods)!=len(methodSpans){return fail()}
    type edge struct{from,to *typedIRAtomicPointerFieldLocal;source ast.Node}
    var edges []edge
    for _,call:=range r.calls{
        arg:=-1
        switch call.method.op{case "Store","Swap":arg=0;case "CompareAndSwap":arg=1}
        if arg<0{continue}
        if arg>=len(call.locals)||arg>=len(call.args){return fail()}
        if call.locals[arg]==nil{
            if call.args[arg]==nil||info.Uses[call.args[arg]]!=types.Universe.Lookup("nil"){return fail()}
            continue
        }
        to:=allocation(call.locals[arg],map[IRSymbolID]bool{})
        if to==nil{return fail()}
        var m IRInstr;methodCount:=0
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Op==IRMethodRef&&i.Span==p.SpanNode(call.method.selector){
                if bb.ID!=f.Entry{return fail()}
                m=i;methodCount++
            }
        }}
        if methodCount!=1||len(m.Inputs)!=1||len(m.Results)!=1{return fail()}
        var from *typedIRAtomicPointerFieldLocal
        switch x:=ast.Unparen(call.method.selector.X).(type){
        case *ast.IndexExpr:from=addressOrigin(m.Inputs[0],x)
        case *ast.Ident:from=savedOrigin(m.Inputs[0],x)
        }
        if from==nil{return fail()}
        edges=append(edges,edge{from,to,call.args[arg]})
    }
    // Every possible nonnil write is accounted, including conditional
    // CAS success. A union graph cycle is a deliberate source refusal,
    // not an assertion that every execution necessarily leaks.
    graph:=map[*typedIRAtomicPointerFieldLocal][]*typedIRAtomicPointerFieldLocal{}
    var reaches func(*typedIRAtomicPointerFieldLocal,*typedIRAtomicPointerFieldLocal,map[*typedIRAtomicPointerFieldLocal]bool)bool
    reaches=func(from,to *typedIRAtomicPointerFieldLocal,seen map[*typedIRAtomicPointerFieldLocal]bool)bool{
        if from==to{return true}
        if seen[from]{return false};seen[from]=true
        for _,next:=range graph[from]{if reaches(next,to,seen){return true}}
        return false
    }
    for _,e:=range edges{
        if reaches(e.to,e.from,map[*typedIRAtomicPointerFieldLocal]bool{}){return q.pointerRecursiveSourceReject(e.source)}
        graph[e.from]=append(graph[e.from],e.to)
    }
    return nil
}
