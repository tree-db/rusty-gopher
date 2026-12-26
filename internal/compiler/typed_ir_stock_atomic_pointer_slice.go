package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// Exact ordinary sequential fixed slice backing for the existing
// checked canonical instantiated Pointer[T] owner. This is a local
// header/address proof, not a general by-value owner or slice grant.
// Never permit append/copy/clear/reslice, header rebind, escape, or
// element value transfer; the existing Slice backing gives indexed
// Places their original stable identity.
type typedIRAtomicPointerSliceLocal struct {
    symbol IRSymbolID
    object *types.Var
    tid IRTypeID
    owner *typedIRAtomicPointerOwner
    decl *ast.AssignStmt
    lhs *ast.Ident
    makeCall *ast.CallExpr
    alias ast.Expr
    length int64
    storeIndex int
}
type typedIRAtomicPointerSliceUse struct {
    ident *ast.Ident
    local *typedIRAtomicPointerSliceLocal
    header *typedIRAtomicPointerFieldHeader
    alias *typedIRAtomicPointerSliceLocal
    shape *ast.CallExpr
    index *ast.IndexExpr
    address ast.Node
}
func(u *typedIRAtomicPointerSliceUse) source()ast.Expr{
    if u==nil{return nil}
    if u.header!=nil{return u.header.selector}
    return u.ident
}
func(u *typedIRAtomicPointerSliceUse) owner()*typedIRAtomicPointerOwner{
    if u==nil{return nil}
    if u.header!=nil{return u.header.parent.shape.owner}
    if u.local!=nil{return u.local.owner}
    return nil
}
func(u *typedIRAtomicPointerSliceUse) initializedAt()int{
    if u==nil{return -1}
    if u.header!=nil{return u.header.parent.storeIndex}
    if u.local!=nil{return u.local.storeIndex}
    return -1
}
type typedIRAtomicPointerSliceSite struct {
    block IRBlockID
    index int
    instr IRInstr
}
type typedIRAtomicPointerSliceFrame struct {
    locals map[IRSymbolID]*typedIRAtomicPointerSliceLocal
    values map[IRValueID]bool
    places map[IRPlaceID]bool
    indices map[IRPlaceID]*ast.IndexExpr
}

func(q *typedIRAtomicUint64Provider) pointerOwnerSlice(t types.Type)*typedIRAtomicPointerOwner{
    // No named slice or recursive type admission. The selected local
    // shape is exactly []canonical instantiated Pointer[T].
    if q==nil||t==nil{return nil}
    slice,ok:=t.(*types.Slice)
    if !ok{return nil}
    return q.pointerOwnerType(slice.Elem())
}

func(q *typedIRAtomicUint64Provider) pointerSliceFrame(f *IRFunction)(*typedIRAtomicPointerSliceFrame,error){
    field,err:=q.pointerFieldSliceFrame(f)
    if err!=nil{return nil,err}
    return q.pointerSliceFrameWithField(f,field)
}
func(q *typedIRAtomicUint64Provider) pointerSliceFrameWithField(f *IRFunction,field *typedIRAtomicPointerFieldFrame)(*typedIRAtomicPointerSliceFrame,error){
    fail:=func()( *typedIRAtomicPointerSliceFrame,error){
        return nil,fmt.Errorf("stock Pointer fixed owner slice has unproved source/IR use")
    }
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil||f==nil{return fail()}
    p,b:=q.program,q.bindings
    // Preserve the former direct-slice diagnostic domain. Only the
    // checked record-field successor has located source-form refusal;
    // IR invariant failures remain the old unlocated proof error.
    sourceFail:=func(n ast.Node)(*typedIRAtomicPointerSliceFrame,error){
        if field!=nil{return nil,q.pointerFieldSliceReject(n)}
        return fail()
    }
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    symbol:=func(id IRSymbolID)*IRSymbol{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil}
        return &p.Symbols[id]
    }
    result:=&typedIRAtomicPointerSliceFrame{
        locals:map[IRSymbolID]*typedIRAtomicPointerSliceLocal{},
        values:map[IRValueID]bool{},
        places:map[IRPlaceID]bool{},
        indices:map[IRPlaceID]*ast.IndexExpr{},
    }
    byObject:=map[*types.Var]*typedIRAtomicPointerSliceLocal{}
    for _,id:=range f.Locals{
        row:=symbol(id)
        if row==nil{continue}
        owner:=q.pointerOwnerSlice(goType(row.Type))
        if owner==nil{continue}
        obj,ok:=row.Object.(*types.Var)
        if !ok||obj==nil||row.Global||row.External||!types.Identical(obj.Type(),goType(row.Type))||
            b.locals[f.Instance][obj]!=id||result.locals[id]!=nil||byObject[obj]!=nil{return fail()}
        local:=&typedIRAtomicPointerSliceLocal{symbol:id,object:obj,tid:row.Type,owner:owner,storeIndex:-1}
        result.locals[id]=local;byObject[obj]=local
    }
    for _,v:=range f.Values[1:]{if q.pointerOwnerSlice(goType(v.Type))!=nil{result.values[v.ID]=true}}
    for _,pl:=range f.Places[1:]{if q.pointerOwnerSlice(goType(pl.Type))!=nil{result.places[pl.ID]=true}}
    if len(result.locals)+len(result.values)+len(result.places)==0{return nil,nil}
    if len(result.locals)==0&&field==nil||f.Decl==nil||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||f.Entry==0||
        int(f.Entry)>=len(f.Blocks)||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return fail()}
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{return fail()}
    info:=caller.Package.Info
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,s:=range group{if result.locals[s]!=nil{return fail()}}
    }
    if result.locals[f.Receiver]!=nil{return fail()}

    // Exact source parents and checked local short declarations. A
    // header originally allocated by make, or copied solely as its
    // immutable local declaration alias, is the only selected source.
    parents:=map[ast.Node]ast.Node{}
    stack:=[]ast.Node{}
    bad:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil{stack=stack[:len(stack)-1];return true}
        if len(stack)>0{parents[n]=stack[len(stack)-1]}
        stack=append(stack,n)
        if _,ok:=n.(*ast.FuncLit);ok{bad=true}
        return true
    })
    if bad{return sourceFail(f.Decl)}
    for node:=range parents{
        a,ok:=node.(*ast.AssignStmt)
        if !ok||a.Tok!=token.DEFINE{continue}
        for _,left:=range a.Lhs{
            id,ok:=left.(*ast.Ident)
            if !ok{continue}
            object,_:=info.Defs[id].(*types.Var)
            local:=byObject[object]
            if local==nil{continue}
            if local.decl!=nil||len(a.Lhs)!=1||len(a.Rhs)!=1||!types.Identical(info.TypeOf(a.Rhs[0]),object.Type()){
                return sourceFail(a)
            }
            local.decl=a;local.lhs=id
            switch rhs:=a.Rhs[0].(type){
            case *ast.CallExpr:
                fun,ok:=rhs.Fun.(*ast.Ident)
                if !ok||info.Uses[fun]!=types.Universe.Lookup("make")||len(rhs.Args)!=2||
                    !info.Types[rhs.Args[0]].IsType()||!types.Identical(info.TypeOf(rhs.Args[0]),object.Type())||
                    rhs.Ellipsis.IsValid(){return fail()}
                lit,ok:=rhs.Args[1].(*ast.BasicLit)
                if !ok||lit.Kind!=token.INT{return fail()}
                cv:=info.Types[lit].Value
                if cv==nil{return fail()}
                n,ok:=constant.Int64Val(cv)
                if !ok||n<0||n>65536{return fail()}
                local.makeCall=rhs;local.length=n
            case *ast.Ident:
                other,_:=info.Uses[rhs].(*types.Var)
                source:=byObject[other]
                if source==nil||source==local||source.tid!=local.tid||source.owner!=local.owner{return fail()}
                local.alias=rhs
            case *ast.SelectorExpr:
                if field==nil{return fail()}
                header:=field.headers[rhs]
                if header==nil||header.parent.slice!=local.tid||header.parent.shape.owner!=local.owner{return sourceFail(rhs)}
                local.alias=rhs
            default:return sourceFail(a.Rhs[0])
            }
        }
    }
    for _,local:=range result.locals{if local.decl==nil||local.lhs==nil{return sourceFail(f.Decl)}}

    // The field-scoped source proof knows its admitted index syntax.
    // Locate deliberate unsupported source forms here, while the
    // later actual producer/order/place proof remains an invariant
    // check and cannot relabel mismatched IR as source refusal.
    indexSource:=func(expr ast.Expr)bool{
        t:=info.TypeOf(expr)
        if t==nil{return false}
        basic,ok:=t.Underlying().(*types.Basic)
        if !ok||basic.Info()&types.IsInteger==0{return false}
        switch x:=expr.(type){
        case *ast.BasicLit:
            if x.Kind!=token.INT{return false}
            cv:=info.Types[x].Value
            if cv==nil{return false}
            _,ok:=constant.Int64Val(cv)
            return ok
        case *ast.Ident:
            obj,ok:=info.Uses[x].(*types.Var)
            if !ok||obj==nil||!types.Identical(obj.Type(),t){return false}
            id:=b.locals[f.Instance][obj]
            row:=symbol(id)
            if row==nil||row.Object!=obj||row.Global||row.External{return false}
            for _,local:=range f.Locals{if local==id{return true}}
        }
        return false
    }
    uses:=map[IRSpan]*typedIRAtomicPointerSliceUse{}
    for node,parent:=range parents{
        id,ok:=node.(*ast.Ident)
        if !ok{continue}
        object,_:=info.Uses[id].(*types.Var)
        local:=byObject[object]
        if local==nil{continue}
        use:=&typedIRAtomicPointerSliceUse{ident:id,local:local}
        switch x:=parent.(type){
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1||x.Rhs[0]!=id||x.Tok!=token.DEFINE{return sourceFail(node)}
            lhs,ok:=x.Lhs[0].(*ast.Ident)
            if !ok{return sourceFail(node)}
            target,_:=info.Defs[lhs].(*types.Var)
            alias:=byObject[target]
            if alias==nil||alias.alias!=id||alias.decl!=x{return sourceFail(node)}
            use.alias=alias
        case *ast.CallExpr:
            fn,ok:=x.Fun.(*ast.Ident)
            if !ok||len(x.Args)!=1||x.Args[0]!=id||
                (info.Uses[fn]!=types.Universe.Lookup("len")&&info.Uses[fn]!=types.Universe.Lookup("cap")){return sourceFail(node)}
            use.shape=x
        case *ast.IndexExpr:
            if x.X!=id||!types.Identical(info.TypeOf(x),local.owner.named){return sourceFail(node)}
            if field!=nil&&!indexSource(x.Index){return sourceFail(x.Index)}
            // Only a checked address of an indexed owner or the direct
            // sampled canonical pointer method at that original index.
            switch a:=parents[x].(type){
            case *ast.UnaryExpr:
                if a.Op!=token.AND||a.X!=x||!types.Identical(info.TypeOf(a),local.owner.pointer){return sourceFail(node)}
                use.address=a
            case *ast.SelectorExpr:
                selection:=info.Selections[a]
                if a.X!=x||selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
                    !q.pointerMethodCandidate(selection.Obj()){return sourceFail(node)}
                use.address=a
            default:return sourceFail(node)
            }
            use.index=x
        default:return sourceFail(node)
        }
        span:=p.SpanNode(id)
        if uses[span]!=nil{return fail()}
        uses[span]=use
    }
    if field!=nil{
        for selector,header:=range field.headers{
            use:=&typedIRAtomicPointerSliceUse{header:header}
            parent:=parents[selector]
            switch x:=parent.(type){
            case *ast.AssignStmt:
                if len(x.Lhs)!=1||len(x.Rhs)!=1||x.Rhs[0]!=selector||x.Tok!=token.DEFINE{return sourceFail(selector)}
                lhs,ok:=x.Lhs[0].(*ast.Ident)
                if !ok{return sourceFail(x)}
                target,_:=info.Defs[lhs].(*types.Var)
                alias:=byObject[target]
                if alias==nil||alias.alias!=selector||alias.decl!=x{return sourceFail(x)}
                use.alias=alias
            case *ast.CallExpr:
                fn,ok:=x.Fun.(*ast.Ident)
                if !ok||len(x.Args)!=1||x.Args[0]!=selector||
                    (info.Uses[fn]!=types.Universe.Lookup("len")&&info.Uses[fn]!=types.Universe.Lookup("cap")){return sourceFail(x)}
                use.shape=x
            case *ast.IndexExpr:
                if x.X!=selector||!types.Identical(info.TypeOf(x),header.parent.shape.owner.named){return sourceFail(x)}
                if !indexSource(x.Index){return sourceFail(x.Index)}
                switch a:=parents[x].(type){
                case *ast.UnaryExpr:
                    if a.Op!=token.AND||a.X!=x||!types.Identical(info.TypeOf(a),header.parent.shape.owner.pointer){return sourceFail(a)}
                    use.address=a
                case *ast.SelectorExpr:
                    selection:=info.Selections[a]
                    if a.X!=x||selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
                        !q.pointerMethodCandidate(selection.Obj()){return sourceFail(a)}
                    use.address=a
                default:return sourceFail(x)
                }
                use.index=x
            default:return sourceFail(selector)
            }
            span:=p.SpanNode(selector)
            if uses[span]!=nil{return fail()}
            uses[span]=use
        }
    }
    // Every slice Place is the original checked local header slot
    // or the separate exact fresh record-field header load token.
    // No arbitrary field/aggregate/header pointer or opaque result enters.
    for id:=range result.places{
        if id==0||int(id)>=len(f.Places){return fail()}
        place:=f.Places[id]
        if field!=nil&&field.headerPlaces[id]!=nil{
            header:=field.headerPlaces[id]
            if place.ID!=id||place.Kind!=IRPlaceField||place.Type!=header.parent.slice||place.Span!=p.SpanNode(header.selector){return fail()}
            continue
        }
        local:=result.locals[place.Symbol]
        if place.ID!=id||local==nil||place.Kind!=IRPlaceSymbol||place.Type!=local.tid||
            place.Parent!=0||place.Base!=0||place.Index!=0{return fail()}
    }
    valueSites:=map[IRValueID]typedIRAtomicPointerSliceSite{}
    allSites:=map[IRValueID]typedIRAtomicPointerSliceSite{}
    usesCount:=map[IRValueID]int{}
    loaded:=map[IRValueID]*typedIRAtomicPointerSliceUse{}
    matchedSource:=map[*typedIRAtomicPointerSliceUse]bool{}
    declarations:=map[IRSymbolID]int{}
    stores:=map[IRSymbolID]int{}
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            site:=typedIRAtomicPointerSliceSite{block.ID,j,i}
            for _,v:=range i.Results{
                if _,exists:=allSites[v];exists{return fail()}
                allSites[v]=site
                if result.values[v]{
                    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||i.Type!=f.Values[v].Type||
                        len(i.Results)!=1||valueSites[v].block!=0||block.ID!=f.Entry{return fail()}
                    valueSites[v]=site
                }
            }
            for _,v:=range i.Inputs{if result.values[v]{usesCount[v]++}}
            if result.values[i.Callee]||len(i.SelectCases)!=0{return fail()}
            if local:=result.locals[i.Symbol];local!=nil{
                if i.Op!=IRDeclare||block.ID!=f.Entry||i.Type!=local.tid||i.Span!=p.SpanNode(local.decl)||
                    len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return fail()}
                declarations[i.Symbol]++
            }
            for _,id:=range i.Places{
                if !result.places[id]{continue}
                place:=f.Places[id]
                if field!=nil&&field.headerPlaces[id]!=nil{
                    header:=field.headerPlaces[id]
                    use:=uses[i.Span]
                    if i.Op!=IRLoad||block.ID!=f.Entry||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||
                        i.Results[0]!=header.value||!result.values[header.value]||i.Type!=header.parent.slice||
                        place.Span!=i.Span||use==nil||use.header!=header||matchedSource[use]{return fail()}
                    loaded[header.value]=use;matchedSource[use]=true
                    continue
                }
                local:=result.locals[place.Symbol]
                switch i.Op{
                case IRLoad:
                    if block.ID!=f.Entry||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||
                        !result.values[i.Results[0]]||i.Type!=local.tid{return fail()}
                    use:=uses[i.Span]
                    if use==nil||use.local!=local||place.Span!=i.Span||matchedSource[use]{return fail()}
                    loaded[i.Results[0]]=use;matchedSource[use]=true
                case IRStore:
                    if block.ID!=f.Entry||j<2||len(i.Places)!=1||len(i.Inputs)!=1||
                        !result.values[i.Inputs[0]]||i.Span!=p.SpanNode(local.decl)||place.Span!=p.SpanNode(local.lhs){return fail()}
                    d:=block.Instrs[j-1]
                    prior:=block.Instrs[j-2]
                    if d.Op!=IRDeclare||d.Symbol!=local.symbol||d.Type!=local.tid||d.Span!=i.Span||
                        len(prior.Results)!=1||prior.Results[0]!=i.Inputs[0]{return fail()}
                    stores[local.symbol]++;local.storeIndex=j
                default:return fail()
                }
            }
        }
        for _,v:=range block.Term.Inputs{if result.values[v]{return fail()}}
    }
    for _,local:=range result.locals{if declarations[local.symbol]!=1||stores[local.symbol]!=1||local.storeIndex<2{return fail()}}
    if len(matchedSource)!=len(uses)||len(valueSites)!=len(result.values){return fail()}
    entry:=f.Blocks[f.Entry]
    // Match every immutable header declaration to the original make
    // or checked earlier local header read. No other SSA producer or
    // use can gain the owner slice carrier.
    accepted:=map[IRValueID]bool{}
    if field!=nil{
        for value:=range field.makeValues{
            site:=valueSites[value]
            if !result.values[value]||site.block!=f.Entry||site.instr.Op!=IRMake||accepted[value]{return fail()}
            accepted[value]=true
        }
    }
    for _,local:=range result.locals{
        value:=entry.Instrs[local.storeIndex].Inputs[0]
        site:=valueSites[value]
        if site.block!=f.Entry||site.index!=local.storeIndex-2||accepted[value]{return fail()}
        if local.makeCall!=nil{
            i:=site.instr
            if i.Op!=IRMake||q.symbol(i.Symbol)!=types.Universe.Lookup("make")||i.Span!=p.SpanNode(local.makeCall)||
                i.Type!=local.tid||len(i.Inputs)!=1||len(i.Places)!=0||i.Spread{return fail()}
            length:=allSites[i.Inputs[0]]
            if length.block!=f.Entry||length.index!=site.index-1||length.instr.Op!=IRConst||
                length.instr.Span!=p.SpanNode(local.makeCall.Args[1])||length.instr.Constant==nil{return fail()}
            n,ok:=constant.Int64Val(length.instr.Constant)
            if !ok||n!=local.length{return fail()}
        }else{
            use:=loaded[value]
            if use==nil||use.alias!=local||use.source()!=local.alias||use.initializedAt()>=site.index{return fail()}
        }
        accepted[value]=true
    }

    // Exact source-tied constant or direct ordinary local integer
    // index sampled immediately after its header and immediately
    // before the actual owner address. No moved-load across a write.
    indexMatches:=func(site typedIRAtomicPointerSliceSite,expr ast.Expr,value IRValueID)bool{
        if site.block!=f.Entry||site.instr.Span!=p.SpanNode(expr)||len(site.instr.Results)!=1||
            site.instr.Results[0]!=value||value==0||int(value)>=len(f.Values){return false}
        actual:=goType(f.Values[value].Type)
        if actual==nil{return false}
        basic,ok:=actual.Underlying().(*types.Basic)
        if !ok||basic.Info()&types.IsInteger==0{return false}
        switch x:=expr.(type){
        case *ast.BasicLit:
            if x.Kind!=token.INT||site.instr.Op!=IRConst||site.instr.Constant==nil{return false}
            cv:=info.Types[x].Value
            if cv==nil{return false}
            n,ok:=constant.Int64Val(cv);m,ok2:=constant.Int64Val(site.instr.Constant)
            return ok&&ok2&&n==m
        case *ast.Ident:
            obj,ok:=info.Uses[x].(*types.Var)
            if !ok||obj==nil||!types.Identical(obj.Type(),actual)||site.instr.Op!=IRLoad||len(site.instr.Places)!=1{return false}
            pid:=site.instr.Places[0]
            if pid==0||int(pid)>=len(f.Places){return false}
            place:=f.Places[pid];sym:=symbol(place.Symbol)
            if sym==nil||sym.Object!=obj||sym.Global||sym.External||b.locals[f.Instance][obj]!=place.Symbol||
                place.Kind!=IRPlaceSymbol||place.Span!=p.SpanNode(x)||place.Parent!=0||place.Base!=0{return false}
            for _,s:=range f.Locals{if s==place.Symbol{return true}}
        }
        return false
    }
    for _,place:=range f.Places[1:]{
        if result.values[place.Index]{return fail()}
        if !result.values[place.Base]{continue}
        usesCount[place.Base]++
        use:=loaded[place.Base]
        if use==nil||use.index==nil||use.address==nil||place.Kind!=IRPlaceIndex||place.Parent!=0||
            place.Span!=p.SpanNode(use.index)||place.Type!=use.owner().id||
            place.Index==0||accepted[place.Base]{return fail()}
        base,index:=valueSites[place.Base],allSites[place.Index]
        if base.block!=f.Entry||use.initializedAt()>=base.index||
            index.index!=base.index+1||!indexMatches(index,use.index.Index,place.Index){return fail()}
        count:=0
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{for _,id:=range i.Places{
            if id!=place.ID{continue}
            if bb.ID!=f.Entry||j!=index.index+1||i.Op!=IRAddress||i.Span!=p.SpanNode(use.address)||
                len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||
                !types.Identical(goType(f.Values[i.Results[0]].Type),use.owner().pointer){return fail()}
            count++
        }}}
        if count!=1{return fail()}
        accepted[place.Base]=true;result.indices[place.ID]=use.index
    }
    for value,use:=range loaded{
        site:=valueSites[value]
        if use.initializedAt()>=site.index{return fail()}
        if use.shape==nil{continue}
        if accepted[value]||site.index+1>=len(entry.Instrs){return fail()}
        i:=entry.Instrs[site.index+1]
        fun:=use.shape.Fun.(*ast.Ident)
        want:=IRLen
        if info.Uses[fun]==types.Universe.Lookup("cap"){want=IRCap}
        if i.Op!=want||q.symbol(i.Symbol)!=info.Uses[fun]||i.Span!=p.SpanNode(use.shape)||
            len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||
            !types.Identical(goType(f.Values[i.Results[0]].Type),types.Typ[types.Int]){return fail()}
        accepted[value]=true
    }
    for value:=range result.values{if !accepted[value]||usesCount[value]!=1{return fail()}}
    return result,nil
}
