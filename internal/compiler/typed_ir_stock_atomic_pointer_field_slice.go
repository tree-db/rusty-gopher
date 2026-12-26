package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

const typedIRAtomicPointerFieldSliceSourceRefusal = "stock Pointer fixed owner field slice has unproved source/IR use"

type typedIRAtomicPointerFieldSliceShape struct {
    named *types.Named
    field *types.Var
    slice *types.Slice
    owner *typedIRAtomicPointerOwner
    ordinal int
    siblings map[int]*types.Var
}
type typedIRAtomicPointerFieldLocal struct {
    symbol IRSymbolID
    object *types.Var
    tid,record,slice IRTypeID
    shape *typedIRAtomicPointerFieldSliceShape
    decl *ast.AssignStmt
    lhs *ast.Ident
    literal *ast.UnaryExpr
    initializers []typedIRAtomicPointerFieldInitializer
    makeCall *ast.CallExpr
    length int64
    alias *ast.Ident
    storeIndex int
    borrowed *typedIRAtomicPointerDirectBorrowFormal
}
type typedIRAtomicPointerFieldHeader struct {
    selector *ast.SelectorExpr
    parent *typedIRAtomicPointerFieldLocal
    place IRPlaceID
    value IRValueID
}
type typedIRAtomicPointerFieldUse struct {
    ident *ast.Ident
    local *typedIRAtomicPointerFieldLocal
    alias *typedIRAtomicPointerFieldLocal
    header *typedIRAtomicPointerFieldHeader
    sibling *typedIRAtomicPointerFieldSibling
    recursive *typedIRAtomicPointerRecursiveUse
    borrowCall *typedIRAtomicPointerDirectBorrowEdge
}
type typedIRAtomicPointerFieldFrame struct {
    locals map[IRSymbolID]*typedIRAtomicPointerFieldLocal
    values map[IRValueID]bool
    places map[IRPlaceID]bool
    headers map[*ast.SelectorExpr]*typedIRAtomicPointerFieldHeader
    siblings map[*ast.SelectorExpr]*typedIRAtomicPointerFieldSibling
    headerValues map[IRValueID]*typedIRAtomicPointerFieldHeader
    headerPlaces map[IRPlaceID]*typedIRAtomicPointerFieldHeader
    makeValues map[IRValueID]bool
    recursive *typedIRAtomicPointerRecursiveFrame
}

// A deliberately bounded ordinary record shape, not an admission
// rule: one actual local nongeneric named record with exactly one
// checked owner-slice field and only explicitly admitted ordinary
// scalar siblings. Actual checked field ordinals, never names.
func(q *typedIRAtomicUint64Provider) pointerOwnerFieldShape(t types.Type)*typedIRAtomicPointerFieldSliceShape{
    if q==nil||t==nil{return nil}
    n,ok:=t.(*types.Named)
    if !ok||n==nil||n.Origin()!=n||n.Obj()==nil||n.Obj().Pkg()==nil||n.Obj().Pkg()==q.stock||
        typedIRParamLen(n.TypeParams())!=0||n.TypeArgs().Len()!=0{return nil}
    record,ok:=n.Underlying().(*types.Struct)
    if !ok||record.NumFields()==0{return nil}
    shape:=&typedIRAtomicPointerFieldSliceShape{named:n,ordinal:-1,siblings:map[int]*types.Var{}}
    for j:=0;j<record.NumFields();j++{
        field:=record.Field(j)
        if field==nil||!field.IsField()||field.Embedded()||field.Pkg()!=n.Obj().Pkg()||record.Tag(j)!=""{return nil}
        if owner:=q.pointerOwnerSlice(field.Type());owner!=nil{
            if shape.owner!=nil{return nil}
            slice,ok:=field.Type().(*types.Slice)
            if !ok{return nil}
            shape.field=field;shape.slice=slice;shape.owner=owner;shape.ordinal=j
        }else{
            if !typedIRAtomicPointerSiblingType(field.Type()){return nil}
            shape.siblings[j]=field
        }
    }
    if shape.owner==nil||shape.ordinal<0||len(shape.siblings)>0&&!types.Identical(shape.owner.elem,n){return nil}
    return shape
}
func(q *typedIRAtomicUint64Provider) pointerOwnerFieldPointer(t types.Type)*typedIRAtomicPointerFieldSliceShape{
    ptr,ok:=t.(*types.Pointer)
    if !ok{return nil}
    return q.pointerOwnerFieldShape(ptr.Elem())
}
func(q *typedIRAtomicUint64Provider) pointerOwnerFieldSignature(t types.Type)bool{
    sig,ok:=t.(*types.Signature)
    if !ok{return false}
    check:=func(t types.Type)bool{return q.pointerOwnerFieldShape(t)!=nil||q.pointerOwnerFieldPointer(t)!=nil}
    if sig.Recv()!=nil&&check(sig.Recv().Type()){return true}
    for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{
        for j:=0;j<tuple.Len();j++{if check(tuple.At(j).Type()){return true}}
    }
    return false
}

// A located unsupported-source diagnostic is granted only by the
// actual source node/object for a deliberately refused source
// form. A mismatched IR/ownership invariant remains unlocated and
// is not relabeled as a source refusal by the qualification host.
func(q *typedIRAtomicUint64Provider) pointerFieldSliceReject(node ast.Node)error{
    if q!=nil&&q.program!=nil&&node!=nil{
        span:=q.program.SpanNode(node)
        if span.File!=0&&span.End>span.Start{return irUnsupported(span,typedIRAtomicPointerFieldSliceSourceRefusal)}
    }
    return fmt.Errorf("stock Pointer fixed owner field slice lacks actual checked source location")
}
func(q *typedIRAtomicUint64Provider) pointerFieldSliceSymbolReject(id IRSymbolID)error{
    if q!=nil&&q.program!=nil&&id!=0&&int(id)<len(q.program.Symbols){
        p:=q.program;row:=p.Symbols[id];pkg:=p.SourcePackage(row.Package)
        if pkg!=nil&&pkg.Info!=nil&&row.Object!=nil{
            var node ast.Node
            count:=0
            for ident,obj:=range pkg.Info.Defs{if obj==row.Object{node=ident;count++}}
            if count==1{return q.pointerFieldSliceReject(node)}
        }
    }
    return fmt.Errorf("stock Pointer fixed owner field slice lacks actual checked source symbol location")
}

func(q *typedIRAtomicUint64Provider) pointerFieldSliceFrame(f *IRFunction)(*typedIRAtomicPointerFieldFrame,error){
    // Rejoin the entire actual direct caller plan, not a retained
    // signature waiver, on every ordinary renderer-facing proof.
    plan,err:=q.pointerDirectBorrowPlan()
    if err!=nil{return nil,err}
    return q.pointerFieldSliceFrameWithDirectBorrow(f,plan.frame(f))
}
func(q *typedIRAtomicUint64Provider) pointerFieldSliceFrameWithDirectBorrow(f *IRFunction,borrow *typedIRAtomicPointerDirectBorrowFrame)(*typedIRAtomicPointerFieldFrame,error){
    fail:=func()(*typedIRAtomicPointerFieldFrame,error){
        return nil,fmt.Errorf("stock Pointer fixed owner field slice proof differs from actual checked source/IR")
    }
    sourceFail:=func(n ast.Node)(*typedIRAtomicPointerFieldFrame,error){return nil,q.pointerFieldSliceReject(n)}
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Graph==nil||q.bindings.Program!=q.program||f==nil{return fail()}
    p,b:=q.program,q.bindings
    if borrow!=nil&&(borrow.frame!=f||borrow.formal!=nil&&(!borrow.formal.sealed||borrow.formal.frame!=f||len(borrow.calls)!=0)){return fail()}
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    symbol:=func(id IRSymbolID)*IRSymbol{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil}
        return &p.Symbols[id]
    }
    result:=&typedIRAtomicPointerFieldFrame{
        locals:map[IRSymbolID]*typedIRAtomicPointerFieldLocal{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},
        headers:map[*ast.SelectorExpr]*typedIRAtomicPointerFieldHeader{},
        siblings:map[*ast.SelectorExpr]*typedIRAtomicPointerFieldSibling{},
        headerValues:map[IRValueID]*typedIRAtomicPointerFieldHeader{},
        headerPlaces:map[IRPlaceID]*typedIRAtomicPointerFieldHeader{},makeValues:map[IRValueID]bool{},
    }
    byObject:=map[*types.Var]*typedIRAtomicPointerFieldLocal{}
    candidate:=false
    ids:=append([]IRSymbolID{},f.Locals...)
    if borrow!=nil&&borrow.formal!=nil{
        found:=false
        for _,id:=range ids{if id==borrow.formal.slot{found=true}}
        if !found{ids=append(ids,borrow.formal.slot)}
    }
    for _,id:=range ids{
        row:=symbol(id)
        if row==nil{continue}
        t:=goType(row.Type)
        if q.pointerOwnerFieldShape(t)!=nil{return nil,q.pointerFieldSliceSymbolReject(id)}
        shape:=q.pointerOwnerFieldPointer(t)
        if shape==nil{continue}
        candidate=true
        obj,ok:=row.Object.(*types.Var)
        if !ok||obj==nil||row.Global||row.External||!types.Identical(obj.Type(),t)||b.locals[f.Instance][obj]!=id||
            result.locals[id]!=nil||byObject[obj]!=nil{return fail()}
        record:=p.Types[row.Type].Elem
        if record==0||int(record)>=len(p.Types)||!types.Identical(p.Types[record].Go,shape.named){return fail()}
        var slice IRTypeID
        for _,r:=range p.Types[1:]{if r.Go!=nil&&types.Identical(r.Go,shape.slice){
            if slice!=0{return fail()};slice=r.ID
        }}
        if slice==0{return fail()}
        local:=&typedIRAtomicPointerFieldLocal{symbol:id,object:obj,tid:row.Type,record:record,slice:slice,shape:shape,storeIndex:-1}
        if borrow!=nil{
            if types.Identical(shape.owner.elem,shape.named){return sourceFail(f.Decl)}
            if borrow.formal!=nil&&id==borrow.formal.slot{
                if obj!=borrow.formal.object||shape.field!=borrow.formal.shape.field||shape.owner!=borrow.formal.shape.owner{return fail()}
                local.borrowed=borrow.formal
            }
        }
        result.locals[id]=local;byObject[obj]=local
    }
    for _,v:=range f.Values[1:]{if q.pointerOwnerFieldPointer(goType(v.Type))!=nil||q.pointerOwnerFieldShape(goType(v.Type))!=nil{candidate=true}}
    for _,pl:=range f.Places[1:]{if q.pointerOwnerFieldPointer(goType(pl.Type))!=nil||q.pointerOwnerFieldShape(goType(pl.Type))!=nil{candidate=true}}
    if !candidate{return nil,nil}
    if f.Decl==nil||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||f.Entry==0||int(f.Entry)>=len(f.Blocks)||
        b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return sourceFail(f.Decl)}
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{return fail()}
    if len(result.locals)==0{return sourceFail(f.Decl)}
    info:=caller.Package.Info
    for _,local:=range result.locals{
        if local.shape.named.Obj().Pkg()!=caller.Package.Type{return sourceFail(f.Decl)}
    }
    // Source parent census. The parent pointer can arise only at
    // its exact fresh checked keyed pointer composite or declaration
    // alias, and is used only as that original selected field base.
    parents:=map[ast.Node]ast.Node{}
    stack:=[]ast.Node{}
    var closure ast.Node
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil{stack=stack[:len(stack)-1];return true}
        if len(stack)>0{parents[n]=stack[len(stack)-1]}
        stack=append(stack,n)
        if _,ok:=n.(*ast.FuncLit);ok{closure=n}
        return true
    })
    if closure!=nil{return sourceFail(closure)}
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
            case *ast.UnaryExpr:
                literal,ok:=rhs.X.(*ast.CompositeLit)
                record,recordOK:=local.shape.named.Underlying().(*types.Struct)
                if rhs.Op!=token.AND||!ok||!recordOK||!types.Identical(info.TypeOf(literal),local.shape.named)||
                    len(literal.Elts)!=record.NumFields(){return sourceFail(rhs)}
                seen:=map[int]bool{}
                for _,element:=range literal.Elts{
                    kv,ok:=element.(*ast.KeyValueExpr)
                    if !ok{return sourceFail(literal)}
                    key,ok:=kv.Key.(*ast.Ident)
                    if !ok{return sourceFail(kv)}
                    ordinal:=-1
                    for j:=0;j<record.NumFields();j++{if info.Uses[key]==record.Field(j){ordinal=j;break}}
                    if ordinal<0||seen[ordinal]{return sourceFail(kv)}
                    seen[ordinal]=true
                    field:=record.Field(ordinal)
                    initializer:=typedIRAtomicPointerFieldInitializer{ordinal:ordinal,field:field,expr:kv.Value}
                    if ordinal==local.shape.ordinal{
                        if field!=local.shape.field{return fail()}
                        makeCall,ok:=kv.Value.(*ast.CallExpr)
                        if !ok{return sourceFail(kv.Value)}
                        fn,ok:=makeCall.Fun.(*ast.Ident)
                        if !ok||info.Uses[fn]!=types.Universe.Lookup("make")||len(makeCall.Args)!=2||
                            !info.Types[makeCall.Args[0]].IsType()||!types.Identical(info.TypeOf(makeCall.Args[0]),local.shape.slice)||
                            !types.Identical(info.TypeOf(makeCall),local.shape.slice)||makeCall.Ellipsis.IsValid(){return sourceFail(makeCall)}
                        lit,ok:=makeCall.Args[1].(*ast.BasicLit)
                        if !ok||lit.Kind!=token.INT{return sourceFail(makeCall)}
                        cv:=info.Types[lit].Value
                        if cv==nil{return fail()}
                        n,ok:=constant.Int64Val(cv)
                        if !ok||n<0||n>65536{return sourceFail(lit)}
                        local.makeCall=makeCall;local.length=n
                    }else{
                        if local.shape.siblings[ordinal]!=field{return fail()}
                        cv,ok:=typedIRAtomicPointerSiblingConstant(info,kv.Value,field)
                        if !ok{return sourceFail(kv.Value)}
                        initializer.scalar=cv
                    }
                    local.initializers=append(local.initializers,initializer)
                }
                if local.makeCall==nil||len(seen)!=record.NumFields(){return sourceFail(literal)}
                local.literal=rhs
            case *ast.Ident:
                object,_:=info.Uses[rhs].(*types.Var)
                original:=byObject[object]
                if original==nil||original==local||original.tid!=local.tid||original.shape.field!=local.shape.field{return sourceFail(rhs)}
                local.alias=rhs
            default:return sourceFail(rhs)
            }
        }
    }
    for _,local:=range result.locals{
        if local.borrowed!=nil{
            if local.decl!=nil||local.lhs!=nil||local.literal!=nil||local.alias!=nil{return fail()}
            continue
        }
        if local.decl==nil||local.lhs==nil{return nil,q.pointerFieldSliceSymbolReject(local.symbol)}
    }
    recursive,err:=q.pointerRecursiveFrameSource(f,parents,byObject,info)
    if err!=nil{return nil,err}
    result.recursive=recursive
    parentUses:=map[IRSpan]*typedIRAtomicPointerFieldUse{}
    for node,parent:=range parents{
        id,ok:=node.(*ast.Ident)
        if !ok{continue}
        obj,_:=info.Uses[id].(*types.Var)
        local:=byObject[obj]
        if local==nil{continue}
        use:=&typedIRAtomicPointerFieldUse{ident:id,local:local}
        if recursive!=nil&&recursive.sourceUses[id]!=nil{
            use.recursive=recursive.sourceUses[id]
            span:=p.SpanNode(id)
            if parentUses[span]!=nil{return fail()}
            parentUses[span]=use
            continue
        }
        if local.borrowed!=nil{
            if _,ok:=parent.(*ast.SelectorExpr);!ok{return sourceFail(id)}
        }
        switch x:=parent.(type){
        case *ast.CallExpr:
            if borrow==nil||local.borrowed!=nil{return sourceFail(id)}
            edge:=borrow.calls[id]
            if edge==nil||edge.caller!=f||edge.call!=x||edge.argument!=id||edge.object!=local.object||edge.slot!=local.symbol{return sourceFail(id)}
            use.borrowCall=edge
        case *ast.AssignStmt:
            if len(x.Lhs)!=1||len(x.Rhs)!=1||x.Rhs[0]!=id||x.Tok!=token.DEFINE{return sourceFail(id)}
            lhs,ok:=x.Lhs[0].(*ast.Ident)
            if !ok{return sourceFail(x)}
            object,_:=info.Defs[lhs].(*types.Var)
            alias:=byObject[object]
            if alias==nil||alias.alias!=id||alias.decl!=x{return sourceFail(x)}
            use.alias=alias
        case *ast.SelectorExpr:
            selection:=info.Selections[x]
            if x.X!=id||selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1{return sourceFail(x)}
            ordinal:=selection.Index()[0]
            if ordinal!=local.shape.ordinal{
                field:=local.shape.siblings[ordinal]
                if field==nil||selection.Obj()!=field||!types.Identical(info.TypeOf(x),field.Type()){return sourceFail(x)}
                sibling:=&typedIRAtomicPointerFieldSibling{selector:x,ordinal:ordinal,field:field}
                switch a:=parents[x].(type){
                case *ast.UnaryExpr:if a.Op==token.AND{return sourceFail(a)}
                case *ast.IncDecStmt:return sourceFail(a)
                case *ast.RangeStmt:if a.Key==x||a.Value==x{return sourceFail(a)}
                case *ast.AssignStmt:
                    for _,lhs:=range a.Lhs{if lhs==x{
                        if a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return sourceFail(a)}
                        scalar,ok:=typedIRAtomicPointerSiblingConstant(info,a.Rhs[0],field)
                        if !ok{return sourceFail(a)}
                        sibling.write=a;sibling.scalar=scalar
                    }}
                }
                if result.siblings[x]!=nil{return fail()}
                result.siblings[x]=sibling;use.sibling=sibling
                break
            }
            if selection.Obj()!=local.shape.field||!types.Identical(info.TypeOf(x),local.shape.slice){return sourceFail(x)}
            // The shared fixed-slice proof checks the actual selected
            // header use in detail. First reject all other source forms
            // rather than claiming a later unlocated IR invariant as
            // a source rejection.
            switch a:=parents[x].(type){
            case *ast.AssignStmt:
                if a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||a.Rhs[0]!=x{return sourceFail(a)}
                dst,ok:=a.Lhs[0].(*ast.Ident)
                if !ok{return sourceFail(a)}
                v,ok:=info.Defs[dst].(*types.Var)
                if !ok||v==nil||!types.Identical(v.Type(),local.shape.slice){return sourceFail(a)}
            case *ast.CallExpr:
                fn,ok:=a.Fun.(*ast.Ident)
                if !ok||len(a.Args)!=1||a.Args[0]!=x||
                    (info.Uses[fn]!=types.Universe.Lookup("len")&&info.Uses[fn]!=types.Universe.Lookup("cap")){return sourceFail(a)}
            case *ast.IndexExpr:
                if a.X!=x||!types.Identical(info.TypeOf(a),local.shape.owner.named){return sourceFail(a)}
                switch z:=parents[a].(type){
                case *ast.UnaryExpr:
                    if z.Op!=token.AND||z.X!=a||!types.Identical(info.TypeOf(z),local.shape.owner.pointer){return sourceFail(z)}
                case *ast.SelectorExpr:
                    sel:=info.Selections[z]
                    if z.X!=a||sel==nil||sel.Kind()!=types.MethodVal||len(sel.Index())!=1||!q.pointerMethodCandidate(sel.Obj()){return sourceFail(z)}
                default:return sourceFail(a)
                }
            default:return sourceFail(x)
            }
            header:=&typedIRAtomicPointerFieldHeader{selector:x,parent:local}
            if result.headers[x]!=nil{return fail()}
            result.headers[x]=header;use.header=header
        default:return sourceFail(id)
        }
        span:=p.SpanNode(id)
        if parentUses[span]!=nil{return fail()}
        parentUses[span]=use
    }

    // Actual IR type/place inventory, unique parent-pointer producers
    // and one-use header/owner aliases. A by-value record is never
    // admitted; its exact field-base dereference is a Place only.
    for _,v:=range f.Values[1:]{
        t:=goType(v.Type)
        if q.pointerOwnerFieldShape(t)!=nil{return fail()}
        if q.pointerOwnerFieldPointer(t)!=nil{result.values[v.ID]=true}
    }
    pointerSlots:=map[IRPlaceID]*typedIRAtomicPointerFieldLocal{}
    derefs:=map[IRPlaceID]bool{}
    for _,pl:=range f.Places[1:]{
        t:=goType(pl.Type)
        if q.pointerOwnerFieldPointer(t)!=nil{
            local:=result.locals[pl.Symbol]
            if local==nil||pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||pl.Type!=local.tid{return fail()}
            pointerSlots[pl.ID]=local;result.places[pl.ID]=true
        }else if q.pointerOwnerFieldShape(t)!=nil{
            if pl.Kind!=IRPlaceDeref||pl.Parent!=0||pl.Base==0||pl.Index!=0||!result.values[pl.Base]{return fail()}
            derefs[pl.ID]=true;result.places[pl.ID]=true
        }
    }
    valueSites:=map[IRValueID]typedIRAtomicPointerSliceSite{}
    loaded:=map[IRValueID]*typedIRAtomicPointerFieldUse{}
    allSites:=map[IRValueID]typedIRAtomicPointerSliceSite{}
    matched:=map[*typedIRAtomicPointerFieldUse]bool{}
    usesCount:=map[IRValueID]int{}
    declarations,stores:=map[IRSymbolID]int{},map[IRSymbolID]int{}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        site:=typedIRAtomicPointerSliceSite{block.ID,j,i}
        for _,v:=range i.Results{
            if _,exists:=allSites[v];exists{return fail()}
            allSites[v]=site
            if result.values[v]{
                if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||
                    i.Type!=f.Values[v].Type&&(recursive==nil||i.Op!=IRCall)||
                    len(i.Results)!=1||block.ID!=f.Entry||valueSites[v].block!=0{return fail()}
                valueSites[v]=site
            }
        }
        for _,v:=range i.Inputs{if result.values[v]{usesCount[v]++}}
        if result.values[i.Callee]||len(i.SelectCases)!=0{return fail()}
        if local:=result.locals[i.Symbol];local!=nil{
            if local.borrowed!=nil{return fail()}
            if i.Op!=IRDeclare||block.ID!=f.Entry||i.Type!=local.tid||i.Span!=p.SpanNode(local.decl)||
                len(i.Results)!=0||len(i.Inputs)!=0||len(i.Places)!=0{return fail()}
            declarations[local.symbol]++
        }
        for _,id:=range i.Places{
            if derefs[id]{return fail()}
            local:=pointerSlots[id]
            if local==nil{continue}
            place:=f.Places[id]
            switch i.Op{
            case IRLoad:
                if block.ID!=f.Entry||len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1||
                    !result.values[i.Results[0]]||i.Type!=local.tid{return fail()}
                use:=parentUses[i.Span]
                if use==nil||use.local!=local||place.Span!=i.Span||matched[use]{return fail()}
                loaded[i.Results[0]]=use;matched[use]=true
            case IRStore:
                if local.borrowed!=nil{return fail()}
                if block.ID!=f.Entry||j<2||len(i.Places)!=1||len(i.Inputs)!=1||
                    !result.values[i.Inputs[0]]||i.Span!=p.SpanNode(local.decl)||place.Span!=p.SpanNode(local.lhs){return fail()}
                d,prior:=block.Instrs[j-1],block.Instrs[j-2]
                if d.Op!=IRDeclare||d.Symbol!=local.symbol||d.Type!=local.tid||d.Span!=i.Span||
                    len(prior.Results)!=1||prior.Results[0]!=i.Inputs[0]{return fail()}
                stores[local.symbol]++;local.storeIndex=j
            default:return fail()
            }
        }
    }
        for _,v:=range block.Term.Inputs{if result.values[v]{return fail()}}
    }
    for _,local:=range result.locals{
        if local.borrowed!=nil{
            if declarations[local.symbol]!=0||stores[local.symbol]!=0||local.storeIndex!=-1{return fail()}
            continue
        }
        if declarations[local.symbol]!=1||stores[local.symbol]!=1||local.storeIndex<2{return fail()}
    }
    if len(valueSites)!=len(result.values)||len(matched)!=len(parentUses){return fail()}
    entry:=f.Blocks[f.Entry]
    accepted:=map[IRValueID]bool{}
    for _,local:=range result.locals{
        if local.borrowed!=nil{continue}
        value:=entry.Instrs[local.storeIndex].Inputs[0]
        site:=valueSites[value]
        if site.block!=f.Entry||site.index!=local.storeIndex-2||accepted[value]{return fail()}
        if local.literal!=nil{
            i:=site.instr
            if i.Op!=IRComposite||i.Span!=p.SpanNode(local.literal)||i.Type!=local.tid||
                len(i.Inputs)!=len(local.initializers)||len(i.CompositeKeys)!=len(local.initializers){return fail()}
            last:=-1
            for j,init:=range local.initializers{
                if len(i.CompositeKeys[j])!=1||i.CompositeKeys[j][0]!=init.ordinal{return fail()}
                header:=i.Inputs[j]
                var start,finish int
                if init.scalar!=nil{
                    var ok bool
                    start,ok=q.pointerSiblingActualConstant(f,allSites,header,init.expr,init.field,init.scalar,info)
                    if !ok{return fail()}
                    finish=allSites[header].index
                }else{
                    makeSite:=allSites[header];m:=makeSite.instr
                    if init.ordinal!=local.shape.ordinal||header==0||int(header)>=len(f.Values)||f.Values[header].Type!=local.slice||
                        makeSite.block!=f.Entry||m.Op!=IRMake||m.Type!=local.slice||
                        q.symbol(m.Symbol)!=types.Universe.Lookup("make")||m.Span!=p.SpanNode(local.makeCall)||
                        len(m.Inputs)!=1||len(m.Places)!=0||len(m.Results)!=1||m.Results[0]!=header||m.Spread||
                        result.makeValues[header]{return fail()}
                    length:=allSites[m.Inputs[0]]
                    if length.block!=f.Entry||length.index!=makeSite.index-1||length.instr.Op!=IRConst||length.instr.Constant==nil||
                        length.instr.Span!=p.SpanNode(local.makeCall.Args[1]){return fail()}
                    n,ok:=constant.Int64Val(length.instr.Constant)
                    if !ok||n!=local.length{return fail()}
                    start=length.index;finish=makeSite.index
                    result.makeValues[header]=true
                }
                if j>0&&start!=last+1{return fail()}
                last=finish
            }
            if last!=site.index-1{return fail()}
        }else{
            use:=loaded[value]
            if use==nil||use.alias!=local||use.ident!=local.alias||use.local.storeIndex>=site.index{return fail()}
        }
        accepted[value]=true
    }

    usedDerefs:=map[IRPlaceID]bool{}
    usedSiblings:=map[*typedIRAtomicPointerFieldSibling]bool{}
    for _,place:=range f.Places[1:]{
        if result.values[place.Index]{return fail()}
        if result.values[place.Base]{
            usesCount[place.Base]++
            if !derefs[place.ID]||accepted[place.Base]{return fail()}
        }
        if !derefs[place.Parent]{continue}
        parent:=f.Places[place.Parent]
        use:=loaded[parent.Base]
        if use==nil||(use.header==nil)==(use.sibling==nil)||usedDerefs[parent.ID]||
            place.Kind!=IRPlaceField||place.Base!=0||place.Index!=0||len(place.Field)!=1||
            parent.Type!=use.local.record{return fail()}
        var selector *ast.SelectorExpr
        if use.header!=nil{
            selector=use.header.selector
            if place.Field[0]!=use.local.shape.ordinal||place.Type!=use.local.slice||use.header.place!=0{return fail()}
        }else{
            sibling:=use.sibling;selector=sibling.selector
            if place.Field[0]!=sibling.ordinal||!types.Identical(goType(place.Type),sibling.field.Type())||usedSiblings[sibling]{return fail()}
        }
        if parent.Span!=p.SpanNode(selector)||place.Span!=parent.Span{return fail()}
        base:=valueSites[parent.Base]
        if base.block!=f.Entry||use.local.storeIndex>=base.index{return fail()}
        count:=0
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{for _,id:=range i.Places{
            if id!=place.ID{continue}
            if bb.ID!=f.Entry||len(i.Places)!=1{return fail()}
            if use.header!=nil||use.sibling.write==nil{
                if j!=base.index+1||i.Op!=IRLoad||i.Span!=place.Span||len(i.Inputs)!=0||
                    len(i.Results)!=1||i.Type!=place.Type||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||
                    f.Values[i.Results[0]].Type!=place.Type{return fail()}
                if use.header!=nil{use.header.place=place.ID;use.header.value=i.Results[0]}
            }else{
                sibling:=use.sibling
                if i.Op!=IRStore||i.Span!=p.SpanNode(sibling.write)||len(i.Inputs)!=1||len(i.Results)!=0{return fail()}
                start,ok:=q.pointerSiblingActualConstant(f,allSites,i.Inputs[0],sibling.write.Rhs[0],sibling.field,sibling.scalar,info)
                if !ok||start!=base.index+1||allSites[i.Inputs[0]].index!=j-1{return fail()}
            }
            count++
        }}}
        if count!=1{return fail()}
        if use.header!=nil{
            if result.headerValues[use.header.value]!=nil||result.headerPlaces[place.ID]!=nil{return fail()}
            result.headerValues[use.header.value]=use.header
            result.headerPlaces[place.ID]=use.header
        }else{usedSiblings[use.sibling]=true}
        usedDerefs[parent.ID]=true;accepted[parent.Base]=true
    }
    if len(usedDerefs)!=len(derefs)||len(result.headerValues)!=len(result.headers)||len(usedSiblings)!=len(result.siblings){return fail()}
    // Provisional direct-call roles cannot establish initial ownership.
    // Only the exact one-use sampled load of the already verified
    // caller local is consumed at that original direct call edge.
    for value,use:=range loaded{
        edge:=use.borrowCall
        if edge==nil{continue}
        site:=valueSites[value]
        if borrow==nil||borrow.calls[use.ident]!=edge||edge.caller!=f||edge.argument!=use.ident||edge.object!=use.local.object||
            edge.slot!=use.local.symbol||edge.value!=value||edge.block!=site.block||edge.index<=site.index||
            use.local.storeIndex>=site.index||accepted[value]||edge.block==0||int(edge.block)>=len(f.Blocks)||
            edge.index<0||edge.index>=len(f.Blocks[edge.block].Instrs){return fail()}
        call:=f.Blocks[edge.block].Instrs[edge.index]
        if edge.formal==nil||call.Op!=IRCall||call.Callee!=0||call.Instance!=edge.formal.frame.Instance||
            call.Symbol!=edge.formal.frame.Symbol||call.Span!=p.SpanNode(edge.call)||len(call.Inputs)!=1||call.Inputs[0]!=value{return fail()}
        accepted[value]=true
    }
    if recursive!=nil{
        if err:=q.pointerRecursiveFrameActual(recursive,info,allSites,valueSites,loaded,accepted,usesCount);err!=nil{return nil,err}
    }
    for value:=range result.values{if !accepted[value]||usesCount[value]!=1{return fail()}}
    return result,nil
}
