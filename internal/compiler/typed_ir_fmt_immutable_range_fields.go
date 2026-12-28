package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// A bounded dynamic-format domain for a copied range record. The
// dynamic values originate in the actual immutable initializer, not
// in the record's static interface field type.
type typedIRFmtRangePoint struct {
    block IRBlockID
    row int
    op IRInstr
}

func typedIRFmtRangeDefs(f *IRFunction) map[IRValueID]typedIRFmtRangePoint {
    out:=map[IRValueID]typedIRFmtRangePoint{}
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{
        if v==0||out[v].block!=0{return nil}
        out[v]=typedIRFmtRangePoint{b.ID,j,op}
    }}}
    return out
}

// Return the actual symbol at the root of a physical place. Unknown
// nonstorage roots contribute no authority; every use of a selected
// whole slot or its projections is subsequently accounted for.
func typedIRFmtRangeRoot(f *IRFunction,id IRPlaceID) IRSymbolID {
    for steps:=0;id!=0&&int(id)<len(f.Places)&&steps<len(f.Places);steps++{
        p:=f.Places[id]
        if p.Kind==IRPlaceSymbol{return p.Symbol}
        id=p.Parent
    }
    return 0
}

func (d *typedIRFmtDomain) immutableRangeInterfaceField(v IRValueID,op IRInstr) error {
    refuse:=func(why string)error{return fmt.Errorf("native fmt dynamic nonlocal storage is not yet proved: native fmt immutable range field: %s",why)}
    p,f:=d.q.program,d.fn
    if p==nil||f==nil||p.Function(f.Symbol)!=f||f.Body==nil||f.InitOwner||f.Closure!=0||
        f.Symbol!=p.Entry||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||len(op.Results)!=1||op.Results[0]!=v{return refuse("different original ordinary command field load")}
    sp:=p.SourcePackage(f.Package)
    if sp==nil||sp.Type==nil||sp.Type.Name()!="main"||sp.Info==nil{return refuse("missing original command source")}
    info:=sp.Info
    anyType:=types.Universe.Lookup("any").Type()
    same:=func(t IRTypeID,want types.Type)bool{return t!=0&&int(t)<len(p.Types)&&p.Types[t].Go!=nil&&types.Identical(p.Types[t].Go,want)}
    valueType:=func(fn *IRFunction,id IRValueID,want types.Type)bool{return id!=0&&int(id)<len(fn.Values)&&same(fn.Values[id].Type,want)}
    object:=func(id IRSymbolID)types.Object{if id==0||int(id)>=len(p.Symbols){return nil};return p.Symbols[id].Object}
    pl:=f.Places[op.Places[0]]
    if pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Base!=0||pl.Index!=0||
        len(pl.Field)!=1||!same(pl.Type,anyType)||!valueType(f,v,anyType)||!same(op.Type,anyType){return refuse("different selected interface place")}
    parent:=f.Places[pl.Parent]
    local,ok:=object(parent.Symbol).(*types.Var)
    if !ok||parent.Kind!=IRPlaceSymbol||parent.Parent!=0||parent.Base!=0||parent.Index!=0||
        !d.locals[parent.Symbol]||d.escaped[parent.Symbol]||p.Symbols[parent.Symbol].Global||
        !same(parent.Type,local.Type()){return refuse("not a private copied record")}
    record,ok:=local.Type().Underlying().(*types.Struct)
    ordinal:=pl.Field[0]
    if !ok||record.NumFields()==0||record.NumFields()>8||ordinal<0||ordinal>=record.NumFields(){return refuse("different bounded record")}
    for i:=0;i<record.NumFields();i++{field:=record.Field(i);if field.Embedded()||field.Name()=="_"||!types.Identical(field.Type(),anyType){return refuse("record is not a complete direct interface-field row")}}
    var loop *ast.RangeStmt
    var selected *ast.SelectorExpr
    fields:=map[*ast.Ident]*ast.SelectorExpr{}
    type selectorKey struct{span IRSpan;ordinal int}
    selectorCounts:=map[selectorKey]int{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.RangeStmt:
            if id,ok:=x.Value.(*ast.Ident);ok&&info.Defs[id]==local{loop=x}
        case *ast.SelectorExpr:
            if id,ok:=x.X.(*ast.Ident);ok&&info.Uses[id]==local{
                sel:=info.Selections[x]
                if sel!=nil&&sel.Kind()==types.FieldVal&&!sel.Indirect()&&len(sel.Index())==1&&
                    sel.Index()[0]>=0&&sel.Index()[0]<record.NumFields()&&sel.Obj()==record.Field(sel.Index()[0])&&
                    info.Uses[x.Sel]==sel.Obj(){
                    fields[id]=x
                    key:=selectorKey{p.SpanNode(x),sel.Index()[0]}
                    selectorCounts[key]++
                    if key.span==op.Span&&key.ordinal==ordinal{selected=x}
                }
            }
        }
        return true
    })
    if loop==nil||selected==nil||selectorCounts[selectorKey{op.Span,ordinal}]!=1||loop.Tok!=token.DEFINE||p.SpanNode(selected)!=pl.Span||
        parent.Span!=p.SpanNode(selected.X)||selected.Pos()<loop.Body.Pos()||selected.End()>loop.Body.End(){return refuse("different selected range source field")}
    key,ok:=loop.Key.(*ast.Ident);if !ok{return refuse("range index is not an original identifier")}
    var keyObject *types.Var
    var keyID IRSymbolID
    keyUses:=map[IRSpan]bool{}
    if key.Name!="_"{
        keyObject,_=info.Defs[key].(*types.Var)
        if keyObject==nil||!types.Identical(keyObject.Type(),types.Typ[types.Int]){return refuse("different checked range index binding")}
        for _,s:=range p.Symbols{if s.Object==keyObject{
            if keyID!=0||s.Global||s.External||s.Package!=f.Package||!same(s.Type,keyObject.Type()){return refuse("different range index slot identity")}
            keyID=s.ID
        }}
        if keyID==0||!d.locals[keyID]||d.escaped[keyID]{return refuse("range index is not private local storage")}
        for id,obj:=range info.Uses{if obj==keyObject{
            span:=p.SpanNode(id)
            if id.Pos()<loop.Body.Pos()||id.End()>loop.Body.End()||span.File==0||keyUses[span]{return refuse("different checked range index use")}
            keyUses[span]=true
        }}
    }
    source,ok:=loop.X.(*ast.Ident);if !ok{return refuse("range source is not an unaliased global identifier")}
    global,ok:=info.Uses[source].(*types.Var)
    if !ok||global.Exported()||global.Pkg()!=sp.Type||global.Parent()!=sp.Type.Scope(){return refuse("different private package global")}
    slice,ok:=global.Type().(*types.Slice)
    if !ok||!types.Identical(slice.Elem(),local.Type()){return refuse("different checked global slice element")}
    for id,obj:=range info.Uses{
        if obj==global&&id!=source{return refuse("global descriptor has another checked source use")}
        if obj==local{
            sel:=fields[id]
            if sel==nil||sel.Pos()<loop.Body.Pos()||sel.End()>loop.Body.End(){return refuse("record is observed or escapes outside direct range fields")}
        }
    }
    var initializer *ast.CompositeLit
    for _,row:=range info.InitOrder{
        for _,lhs:=range row.Lhs{if lhs==global{
            if initializer!=nil||len(row.Lhs)!=1{return refuse("different checked initializer destination")}
            initializer,_=row.Rhs.(*ast.CompositeLit)
            if initializer==nil{return refuse("global initializer is not a complete composite")}
        }}
    }
    if initializer==nil||!types.Identical(info.TypeOf(initializer),global.Type())||
        len(initializer.Elts)==0||len(initializer.Elts)>32{return refuse("different bounded checked initializer")}
    var globalID IRSymbolID
    for _,s:=range p.Symbols{if s.Object==global{
        if globalID!=0||!s.Global||s.Package!=f.Package||!same(s.Type,global.Type()){return refuse("different global storage identity")}
        globalID=s.ID
    }}
    if globalID==0{return refuse("missing actual global storage identity")}
    var owner *IRFunction
    var globalStore,header,binding,decl,keyDecl,keyBinding,rangeInit,rangeNext,load typedIRFmtRangePoint
    physicalKeyUses:=map[IRSpan]typedIRFmtRangePoint{}
    loopSpan:=p.SpanNode(loop)
    for _,fn:=range p.Functions{
        if fn==nil{continue}
        for _,id:=range append(append([]IRSymbolID{},fn.Captures...),fn.CapturedCells...){
            if id==globalID||id==parent.Symbol||keyID!=0&&id==keyID{return refuse("aggregate storage escapes through a capture")}
        }
        for _,b:=range fn.Blocks[1:]{for j,i:=range b.Instrs{
            at:=typedIRFmtRangePoint{b.ID,j,i}
            if fn==f{
                if i.Op==IRRangeInit&&i.Span==loopSpan{if rangeInit.block!=0{return refuse("duplicate range initialization")};rangeInit=at}
                if i.Op==IRRangeNext&&i.Span==loopSpan{if rangeNext.block!=0{return refuse("duplicate range step")};rangeNext=at}
                for _,r:=range i.Results{if r==v{if load.block!=0{return refuse("duplicate field producer")};load=at}}
            }
            if i.Symbol==globalID{return refuse("global storage has a direct operation")}
            if keyID!=0&&i.Symbol==keyID{
                if fn!=f||i.Op!=IRDeclare||keyDecl.block!=0||i.Span!=loopSpan||!same(i.Type,keyObject.Type())||
                    len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return refuse("different checked range index declaration")}
                keyDecl=at
            }
            if i.Symbol==parent.Symbol{
                if fn!=f||i.Op!=IRDeclare||decl.block!=0||i.Span!=loopSpan||!same(i.Type,local.Type())||
                    len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return refuse("different range record declaration")}
                decl=at
            }
            for _,id:=range i.Places{
                root:=typedIRFmtRangeRoot(fn,id)
                if root!=globalID&&root!=parent.Symbol&&(keyID==0||root!=keyID){continue}
                place:=fn.Places[id]
                if keyID!=0&&root==keyID{
                    if fn!=f||len(i.Places)!=1||place.Kind!=IRPlaceSymbol||place.Symbol!=keyID||place.Parent!=0||place.Base!=0||place.Index!=0||
                        !same(place.Type,keyObject.Type()){return refuse("range index has projected or escaped storage")}
                    switch i.Op{
                    case IRStore:
                        if keyBinding.block!=0||i.Span!=loopSpan||len(i.Inputs)!=1{return refuse("different actual range index writer")}
                        keyBinding=at
                    case IRLoad:
                        if !keyUses[i.Span]||physicalKeyUses[i.Span].block!=0||place.Span!=i.Span||len(i.Inputs)!=0||
                            len(i.Results)!=1||!valueType(f,i.Results[0],keyObject.Type()){return refuse("different exact range index read")}
                        physicalKeyUses[i.Span]=at
                    default:return refuse("range index has another physical operation")
                    }
                }else if root==globalID{
                    if place.Kind!=IRPlaceSymbol||place.Symbol!=globalID||place.Parent!=0||place.Base!=0||place.Index!=0||
                        !same(place.Type,global.Type())||len(i.Places)!=1{return refuse("aliased or projected global storage")}
                    switch i.Op{
                    case IRStore:
                        if owner!=nil||!fn.InitOwner||fn.Package!=f.Package||i.Span!=p.SpanNode(initializer)||len(i.Inputs)!=1{return refuse("different global writer")}
                        owner=fn;globalStore=at
                    case IRLoad:
                        if fn!=f||header.block!=0||i.Span!=p.SpanNode(source)||len(i.Results)!=1||len(i.Inputs)!=0{return refuse("different global reader")}
                        header=at
                    default:return refuse("global storage is addressed or written outside initialization")
                    }
                }else{
                    if fn!=f||len(i.Places)!=1{return refuse("range record storage is used outside the selected frame")}
                    switch i.Op{
                    case IRStore:
                        if binding.block!=0||place.Kind!=IRPlaceSymbol||place.Symbol!=parent.Symbol||place.Parent!=0||place.Base!=0||place.Index!=0||
                            !same(place.Type,local.Type())||i.Span!=loopSpan||len(i.Inputs)!=1{return refuse("different range record writer")}
                        binding=at
                    case IRLoad:
                        if place.Kind!=IRPlaceField||place.Parent==0||int(place.Parent)>=len(f.Places)||f.Places[place.Parent].Symbol!=parent.Symbol||
                            f.Places[place.Parent].Kind!=IRPlaceSymbol||place.Base!=0||place.Index!=0||len(place.Field)!=1||
                            len(i.Inputs)!=0||len(i.Results)!=1{return refuse("range record is sampled as an aggregate or escape")}
                        col:=place.Field[0]
                        if col<0||col>=record.NumFields()||!same(place.Type,anyType)||!valueType(f,i.Results[0],anyType){return refuse("different range field type")}
                        if place.Span!=i.Span||selectorCounts[selectorKey{i.Span,col}]!=1{return refuse("unbound selected range field read")}
                    default:return refuse("range record storage has another operation")}
                }
            }
        }}
    }
    if owner==nil||p.Packages[f.Package].InitFunction!=owner.Symbol||header.block==0||decl.block==0||binding.block==0||load.block==0||
        rangeInit.block==0||rangeNext.block==0||len(rangeInit.op.Inputs)!=1||len(rangeInit.op.Results)!=1||
        rangeInit.op.Index!=2||rangeNext.op.Index!=2||len(rangeNext.op.Inputs)!=1||len(rangeNext.op.Results)!=3||
        rangeInit.op.Type==0||int(rangeInit.op.Type)>=len(p.Types)||rangeInit.op.Type!=rangeNext.op.Type||
        p.Types[rangeInit.op.Type].RangeSource==0||!same(p.Types[rangeInit.op.Type].RangeSource,global.Type())||
        !same(p.Types[rangeInit.op.Type].RangeKey,types.Typ[types.Int])||!same(p.Types[rangeInit.op.Type].RangeValue,local.Type())||rangeInit.op.Inputs[0]!=header.op.Results[0]||
        !valueType(f,header.op.Results[0],global.Type())||d.uses[header.op.Results[0]]!=1||
        rangeNext.op.Inputs[0]!=rangeInit.op.Results[0]||d.uses[rangeInit.op.Results[0]]!=1||
        header.block!=rangeInit.block||header.row>=rangeInit.row||
        !valueType(f,rangeNext.op.Results[0],types.Typ[types.Bool])||
        !valueType(f,rangeNext.op.Results[1],types.Typ[types.Int])||
        !valueType(f,rangeNext.op.Results[2],local.Type())||binding.op.Inputs[0]!=rangeNext.op.Results[2]||
        d.uses[rangeNext.op.Results[2]]!=1{return refuse("different physical range header or record SSA")}
    term:=f.Blocks[rangeNext.block].Term
    if term.Kind!=IRBranch||term.Span!=loopSpan||len(term.Inputs)!=1||term.Inputs[0]!=rangeNext.op.Results[0]||
        d.uses[rangeNext.op.Results[0]]!=1||len(term.Targets)!=2||term.Targets[0]!=binding.block||
        term.Targets[0]==term.Targets[1]||decl.block!=binding.block||decl.row>=binding.row{return refuse("different successful range row edge")}
    if keyID==0{
        if d.uses[rangeNext.op.Results[1]]!=0{return refuse("discarded range index was observed")}
    }else if keyBinding.block!=binding.block||keyDecl.block!=binding.block||keyDecl.row>=keyBinding.row||keyBinding.row>=binding.row||
        keyBinding.op.Inputs[0]!=rangeNext.op.Results[1]||d.uses[rangeNext.op.Results[1]]!=1||len(physicalKeyUses)!=len(keyUses){
        return refuse("different actual successful index binding before copied record")
    }
    // The actual value binding must dominate the selected load. No
    // path may reach the binding block without the successful row edge.
    reachable:=func(start []IRBlockID,skipFrom,skipTo,skipBlock IRBlockID)map[IRBlockID]bool{
        seen:=map[IRBlockID]bool{}
        pending:=append([]IRBlockID(nil),start...)
        for len(pending)>0{
            at:=pending[len(pending)-1];pending=pending[:len(pending)-1]
            if at==skipBlock||at==0||int(at)>=len(f.Blocks)||seen[at]{continue}
            seen[at]=true
            for _,to:=range f.Blocks[at].Term.Targets{if at!=skipFrom||to!=skipTo{pending=append(pending,to)}}
        }
        return seen
    }
    entry:=[]IRBlockID{f.Entry}
    all:=reachable(entry,0,0,0)
    withoutTrue:=reachable(entry,rangeNext.block,binding.block,0)
    withoutBinding:=reachable(entry,0,0,binding.block)
    // Entry-rooted dominance alone only establishes the first visit.
    // Every reachable predecessor of each binding must be the matching
    // successful step edge, and initialization must never be revisited.
    if rangeInit.block==rangeNext.block||rangeInit.block==binding.block||!all[rangeInit.block]||!all[rangeNext.block]{return refuse("different actual range initialization/step roles")}
    for _,block:=range f.Blocks[1:]{if all[block.ID]{for j,target:=range block.Term.Targets{if target==binding.block&&
        (block.ID!=rangeNext.block||j!=0){return refuse("range binding has a reachable non-step predecessor")}
    }}}
    if reachable(f.Blocks[rangeInit.block].Term.Targets,0,0,0)[rangeInit.block]{return refuse("range initializer lies on a reachable cycle")}
    if !all[binding.block]||withoutTrue[binding.block]||!all[load.block]||withoutBinding[load.block]||
        (load.block==binding.block&&load.row<=binding.row){return refuse("successful range binding does not dominate the field")}
    for _,at:=range physicalKeyUses{
        if !all[at.block]||withoutBinding[at.block]||at.block==keyBinding.block&&at.row<=keyBinding.row{
            return refuse("successful range index binding does not dominate the actual source read")
        }
    }
    id:=typedIRFmtRangeDefs(owner)
    proof,err:=d.q.nativeFmtDomainCensus(owner);if err!=nil{return err}
    proof.plan=d.plan;proof.spec=d.spec
    if id==nil||globalStore.block!=owner.Entry{return refuse("different straight-line initializer owner")}
    root:=id[globalStore.op.Inputs[0]]
    direct:=func(point,after typedIRFmtRangePoint,kind IROp,t types.Type,span IRSpan,result IRValueID)bool{
        return point.block!=0&&point.block==after.block&&point.row<after.row&&point.op.Op==kind&&
            point.op.Span==span&&len(point.op.Results)==1&&point.op.Results[0]==result&&proof.uses[result]==1&&
            same(point.op.Type,t)&&valueType(owner,result,t)&&(kind==IRLoad||len(point.op.Places)==0)&&point.op.Symbol==0&&point.op.Callee==0&&point.op.Instance==0&&point.op.Closure==0
    }
    // Go constants are independently checked by kind as well as value.
    // constant.Compare panics for incompatible kinds even if IR type
    // metadata is unchanged, so both scalar paths use one safe predicate.
    constantEqual:=func(actual,want constant.Value)bool{
        return actual!=nil&&want!=nil&&actual.Kind()==want.Kind()&&constant.Compare(actual,token.EQL,want)
    }
    ordered:=func(i IRInstr,n int)bool{
        if len(i.Inputs)!=n||len(i.CompositeKeys)!=n{return false}
        for j,k:=range i.CompositeKeys{if len(k)!=1||k[0]!=j{return false}}
        return true
    }
    if !direct(root,globalStore,IRComposite,global.Type(),p.SpanNode(initializer),globalStore.op.Inputs[0])||
        root.op.Index!=len(initializer.Elts)||!ordered(root.op,len(initializer.Elts)){return refuse("different actual ordered initializer rows")}
    for row,expr:=range initializer.Elts{
        lit,ok:=expr.(*ast.CompositeLit)
        if !ok||!types.Identical(info.TypeOf(lit),local.Type())||len(lit.Elts)!=record.NumFields(){return refuse("incomplete positional record initializer")}
        item:=id[root.op.Inputs[row]]
        if !direct(item,root,IRComposite,local.Type(),p.SpanNode(lit),root.op.Inputs[row])||
            !ordered(item.op,record.NumFields()){return refuse("different actual ordered field initializer")}
        for col,field:=range lit.Elts{
            expr:=field
            tv:=info.Types[expr]
            if tv.Type==nil{return refuse("missing checked concrete initializer operand")}
            actual:=types.Default(tv.Type)
            if actual==nil{return refuse("missing default concrete initializer type")}
            if _,iface:=typedIRRuntimeInterface(actual);iface{return refuse("initializer operand is not a direct concrete value")}
            boxed:=item.op.Inputs[col];box:=id[boxed]
            if !direct(box,item,IRBox,anyType,p.SpanNode(expr),boxed)||len(box.op.Inputs)!=1{return refuse("different checked field box")}
            from:=box.op.Inputs[0]
            concrete:=id[from]
            if tv.Value!=nil{
                basic,ok:=actual.(*types.Basic)
                if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString|types.IsFloat)==0{return refuse("initializer is not a predeclared scalar")}
                if !direct(concrete,box,IRConst,tv.Type,p.SpanNode(ast.Unparen(expr)),from)||!constantEqual(concrete.op.Constant,tv.Value){return refuse("different checked scalar constant producer")}
            }else{
                // These are concrete already-evaluated Go values. Their
                // dynamic box identity is independent of the contents of
                // another source global or of a scalar comparison result.
                // Keep the original typed source and physical producer
                // point exact; existing formatter support remains final.
                switch x:=ast.Unparen(expr).(type){
                case *ast.Ident:
                    variable,ok:=info.Uses[x].(*types.Var)
                    if !ok||variable.Pkg()!=sp.Type||variable.Parent()!=sp.Type.Scope()||
                        !types.Identical(variable.Type(),actual)||!direct(concrete,box,IRLoad,tv.Type,p.SpanNode(x),from)||
                        len(concrete.op.Inputs)!=0||len(concrete.op.Places)!=1{return refuse("different checked sampled concrete global")}
                    placeID:=concrete.op.Places[0]
                    if placeID==0||int(placeID)>=len(owner.Places){return refuse("missing actual initializer sample place")}
                    place:=owner.Places[placeID]
                    if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||object(place.Symbol)!=variable||
                        !p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External||!same(place.Type,variable.Type())||
                        place.Span!=p.SpanNode(x){return refuse("different actual concrete global source identity")}
                case *ast.BinaryExpr:
                    switch x.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:default:return refuse("unproved concrete initializer expression")}
                    if !types.Identical(actual,types.Typ[types.Bool])||!direct(concrete,box,IRBinary,tv.Type,p.SpanNode(x),from)||
                        concrete.op.Token!=x.Op||len(concrete.op.Inputs)!=2||len(concrete.op.Places)!=0{return refuse("different actual checked comparison initializer")}
                    prior:=-1
                    for j,operand:=range []ast.Expr{x.X,x.Y}{
                        node:=ast.Unparen(operand)
                        checked:=info.TypeOf(node)
                        f:=concrete.op.Inputs[j]
                        producer:=id[f]
                        if checked==nil||producer.block!=concrete.block||producer.row<=prior||producer.row>=concrete.row||
                            producer.op.Span!=p.SpanNode(node)||!valueType(owner,f,checked)||proof.uses[f]!=1||len(producer.op.Results)!=1||producer.op.Results[0]!=f||
                            producer.op.Symbol!=0||producer.op.Callee!=0||len(producer.op.Inputs)!=0||!same(producer.op.Type,checked){return refuse("different checked comparison operand samples")}
                        constantFact:=info.Types[node].Value
                        if constantFact!=nil{
                            if producer.op.Op!=IRConst||len(producer.op.Places)!=0||!constantEqual(producer.op.Constant,constantFact){return refuse("different exact checked comparison literal")}
                        }else{
                            ident,ok:=node.(*ast.Ident);if !ok||producer.op.Op!=IRLoad||len(producer.op.Places)!=1{return refuse("unproved checked comparison sampled source")}
                            variable,ok:=info.Uses[ident].(*types.Var)
                            placeID:=producer.op.Places[0]
                            if !ok||variable.Pkg()!=sp.Type||variable.Parent()!=sp.Type.Scope()||placeID==0||int(placeID)>=len(owner.Places){return refuse("different checked comparison sampled global")}
                            place:=owner.Places[placeID]
                            if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||object(place.Symbol)!=variable||
                                !p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External||!same(place.Type,variable.Type())||place.Span!=p.SpanNode(ident){return refuse("different exact checked comparison source identity")}
                        }
                        prior=producer.row
                    }
                default:return refuse("unproved concrete initializer source operation")
                }
            }
            if col==ordinal{if err:=proof.value(boxed);err!=nil{return err}}
        }
    }
    return nil
}
