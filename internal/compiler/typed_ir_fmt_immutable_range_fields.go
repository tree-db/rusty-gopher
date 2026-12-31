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
    if !types.Identical(record.Field(ordinal).Type(),anyType){return refuse("different selected checked interface field")}
    regularScalar:=func(t types.Type)bool{
        basic,ok:=types.Unalias(t).(*types.Basic)
        return ok&&basic.Info()&types.IsUntyped==0&&basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString|types.IsFloat)!=0&&
            types.Identical(t,types.Typ[basic.Kind()])
    }
    mixed:=false
    for i:=0;i<record.NumFields();i++{
        field:=record.Field(i)
        if field.Embedded()||field.Name()=="_"{return refuse("record is not a complete direct interface-field row")}
        if !types.Identical(field.Type(),anyType){
            if !regularScalar(field.Type()){return refuse("record has a non-scalar regular field")}
            mixed=true
        }
    }
    var loop *ast.RangeStmt
    var selected *ast.SelectorExpr
    fields:=map[*ast.Ident]*ast.SelectorExpr{}
    type selectorKey struct{span IRSpan;ordinal int}
    selectorCounts:=map[selectorKey]int{}
    physicalSelectorCounts:=map[selectorKey]int{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.RangeStmt:
            if id,ok:=x.Value.(*ast.Ident);ok&&info.Defs[id]==local{loop=x}
        case *ast.SelectorExpr:
            if id,ok:=x.X.(*ast.Ident);ok&&info.Uses[id]==local{
                sel:=info.Selections[x]
                if sel!=nil&&sel.Kind()==types.FieldVal&&!sel.Indirect()&&len(sel.Index())==1&&
                    sel.Index()[0]>=0&&sel.Index()[0]<record.NumFields()&&sel.Obj()==record.Field(sel.Index()[0])&&
                    info.Uses[x.Sel]==sel.Obj()&&(!mixed||types.Identical(sel.Type(),sel.Obj().Type())&&info.TypeOf(x)!=nil&&types.Identical(info.TypeOf(x),sel.Obj().Type())){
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
        len(initializer.Elts)==0||len(initializer.Elts)>64{return refuse("different bounded checked initializer")}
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
                        if col<0||col>=record.NumFields(){return refuse("different range field type")}
                        checked:=record.Field(col).Type()
                        if !same(place.Type,checked)||!valueType(f,i.Results[0],checked)||mixed&&!same(i.Type,checked){return refuse("different range field type")}
                        key:=selectorKey{i.Span,col}
                        if place.Span!=i.Span||selectorCounts[key]!=1{return refuse("unbound selected range field read")}
                        if mixed{physicalSelectorCounts[key]++}
                    default:return refuse("range record storage has another operation")}
                }
            }
        }}
    }
    if mixed{
        if len(physicalSelectorCounts)!=len(selectorCounts){return refuse("different complete mixed range field read census")}
        for key,n:=range selectorCounts{if n!=1||physicalSelectorCounts[key]!=1{return refuse("different complete mixed range field read census")}}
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
    reachable:=func(start []IRBlockID,skipFrom,skipTo,skipBlock IRBlockID,exit IRBlockID,exitEdges map[IRBlockID]bool)map[IRBlockID]bool{
        seen:=map[IRBlockID]bool{}
        pending:=append([]IRBlockID(nil),start...)
        for len(pending)>0{
            at:=pending[len(pending)-1];pending=pending[:len(pending)-1]
            if at==skipBlock||at==0||int(at)>=len(f.Blocks)||seen[at]{continue}
            seen[at]=true
            for _,to:=range f.Blocks[at].Term.Targets{if (at!=skipFrom||to!=skipTo)&&!(to==exit&&exitEdges[at]){pending=append(pending,to)}}
        }
        return seen
    }
    entry:=[]IRBlockID{f.Entry}
    all:=reachable(entry,0,0,0,0,nil)
    withoutTrue:=reachable(entry,rangeNext.block,binding.block,0,0,nil)
    withoutBinding:=reachable(entry,0,0,binding.block,0,nil)
    // Entry-rooted dominance alone only establishes the first visit.
    // Every reachable predecessor of each binding must be the matching
    // successful step edge, and initialization must never be revisited.
    if rangeInit.block==rangeNext.block||rangeInit.block==binding.block||!all[rangeInit.block]||!all[rangeNext.block]{return refuse("different actual range initialization/step roles")}
    for _,block:=range f.Blocks[1:]{if all[block.ID]{for j,target:=range block.Term.Targets{if target==binding.block&&
        (block.ID!=rangeNext.block||j!=0){return refuse("range binding has a reachable non-step predecessor")}
    }}}
    done:=term.Targets[1]
    // The actual ordinary range lowers init -> next, and allocates the
    // next/body/done roles together before lowering nested body control.
    initTerm:=f.Blocks[rangeInit.block].Term
    if done==0||int(done)>=len(f.Blocks)||done==rangeInit.block||
        binding.block!=rangeNext.block+1||done!=rangeNext.block+2||
        initTerm.Kind!=IRJump||initTerm.Span!=loopSpan||len(initTerm.Inputs)!=0||
        len(initTerm.Targets)!=1||initTerm.Targets[0]!=rangeNext.block{return refuse("different exact range init/step/body/exit control")}
    // An inner continuation must not reset its live iterator. Unlike
    // global cycle absence, this permits a new iterator after the exact
    // checked inner exit and a proved enclosing counted-loop true edge.
    exitEdges,provedExit:=typedIRFmtRangeExitEdges(p,f,loop,rangeNext.block,done,all)
    if !provedExit{return refuse("different source-verified range exit predecessor")}
    if reachable(initTerm.Targets,0,0,0,done,exitEdges)[rangeInit.block]{return refuse("range initializer lies on a reachable cycle before the inner exit")}
    if reachable(initTerm.Targets,0,0,0,0,nil)[rangeInit.block]&&
        !typedIRFmtRangeCountedOuterReentry(p,f,info,loop,rangeInit.block,rangeNext.block,binding.block,done,all){
        return refuse("range initializer lies on an unproved enclosing cycle")
    }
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
            checked:=record.Field(col).Type()
            if !types.Identical(checked,anyType){
                // Ordinary scalar fields are not dynamically boxed. The
                // exact contextual checked constant and physical producer
                // must rejoin the complete ordered row before any dynamic
                // column obtains evidence.
                from:=item.op.Inputs[col];concrete:=id[from]
                if col==ordinal||!regularScalar(checked)||!types.Identical(tv.Type,checked)||tv.Value==nil||
                    !direct(concrete,item,IRConst,checked,p.SpanNode(ast.Unparen(expr)),from)||
                    len(concrete.op.Inputs)!=0||!constantEqual(concrete.op.Constant,tv.Value){
                    return refuse("different checked regular scalar constant producer")
                }
                continue
            }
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

// Only the actual successful iterator's false edge or a checked source
// break targeting this exact range may exit the inner iteration. Merely
// reaching the same physical done block does not establish source exit.
func typedIRFmtRangeExitEdges(p *IRProgram,f *IRFunction,loop *ast.RangeStmt,step,done IRBlockID,all map[IRBlockID]bool)(map[IRBlockID]bool,bool){
    if p==nil||f==nil||f.Body==nil||loop==nil||loop.Body==nil||step==0||done==0||step==done||
        int(step)>=len(f.Blocks)||int(done)>=len(f.Blocks)||!all[step]||!all[done]||f.Entry==done{return nil,false}
    term:=f.Blocks[step].Term
    if term.Kind!=IRBranch||term.Span!=p.SpanNode(loop)||len(term.Targets)!=2||term.Targets[1]!=done||term.Targets[0]==done{return nil,false}
    parents:=parentNodes(f.Body)
    sourceBreaks:=map[IRSpan]bool{}
    bad:=false
    ast.Inspect(loop.Body,func(n ast.Node)bool{
        if bad{return false}
        if _,nested:=n.(*ast.FuncLit);nested{return false}
        branch,ok:=n.(*ast.BranchStmt)
        if !ok||branch.Tok!=token.BREAK{return true}
        // The bounded range owner does not infer a labeled destination.
        if branch.Label!=nil{bad=true;return false}
        var target ast.Node
        for node:=parents[branch];node!=nil;node=parents[node]{
            switch node.(type){
            case *ast.ForStmt,*ast.RangeStmt,*ast.SwitchStmt,*ast.TypeSwitchStmt,*ast.SelectStmt:
                target=node
            }
            if target!=nil{break}
        }
        if target==nil{bad=true;return false}
        if target!=loop{return true}
        span:=p.SpanNode(branch)
        if span.File!=f.File||span.End<=span.Start||sourceBreaks[span]{bad=true;return false}
        sourceBreaks[span]=true
        return true
    })
    if bad{return nil,false}
    exits:=map[IRBlockID]bool{step:true}
    seen:=map[IRSpan]bool{}
    for _,b:=range f.Blocks[1:]{if all[b.ID]{
        x:=b.Term
        for j,to:=range x.Targets{
            if to!=done{continue}
            if b.ID==step{
                if j!=1{return nil,false};continue
            }
            if x.Kind!=IRJump||len(x.Targets)!=1||len(x.Inputs)!=0||!sourceBreaks[x.Span]||
                seen[x.Span]||exits[b.ID]{return nil,false}
            seen[x.Span]=true;exits[b.ID]=true
        }
    }}
    // Each actual selected-range break has one exact physical exit.
    if len(seen)!=len(sourceBreaks){return nil,false}
    return exits,true
}

// A bounded checked backward goto may restart the entire counted
// source loop, but only after the actual false header edge. This is
// separate from the outer post and never authenticates a body reset.
// Ordinary lowering preallocates checked label blocks before source
// statements, then emits distinct label-entry and goto-span jumps.
func typedIRFmtRangeCheckedPostExitRestart(p *IRProgram,f *IRFunction,info *types.Info,outer *ast.ForStmt,
    entry,header,outerDone,post IRBlockID,all map[IRBlockID]bool)IRBlockID{
    if p==nil||f==nil||f.Body==nil||info==nil||outer==nil||f.Entry!=1{return 0}
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id&&all[id]}
    if !valid(entry)||!valid(header)||!valid(outerDone)||!valid(post){return 0}
    var label *ast.LabeledStmt
    var branch *ast.BranchStmt
    bad:=false;nodes:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil||bad{return false}
        nodes++;if nodes>4096{bad=true;return false}
        if _,nested:=n.(*ast.FuncLit);nested{bad=true;return false}
        switch x:=n.(type){
        case *ast.LabeledStmt:if label!=nil{bad=true;return false};label=x
        case *ast.BranchStmt:
            if x.Tok==token.GOTO{if branch!=nil{bad=true;return false};branch=x}
        }
        return true
    })
    if bad||label==nil||branch==nil||branch.Label==nil{return 0}
    object,ok:=info.Defs[label.Label].(*types.Label)
    if !ok||object==nil||info.Uses[branch.Label]!=object{return 0}
    // The actual checked label must precede the counted loop, and the
    // unique checked goto must belong to a source statement after it.
    // Its authorization is not a particular spelling of a condition:
    // normal early-return guards and direct jumps after them are legal.
    labelAt,outerAt,gotoAt:=-1,-1,-1
    var restart *ast.IfStmt
    for j,stmt:=range f.Body.List{
        if stmt==label{labelAt=j};if stmt==outer{outerAt=j}
        contains:=false
        ast.Inspect(stmt,func(n ast.Node)bool{if n==branch{contains=true;return false};return !contains})
        if !contains{continue}
        if gotoAt!=-1{return 0};gotoAt=j
        if x,ok:=stmt.(*ast.IfStmt);ok&&x.Init==nil&&x.Body!=nil&&
            len(x.Body.List)==1&&x.Body.List[0]==branch{restart=x}
    }
    if labelAt<0||outerAt<=labelAt||gotoAt<=outerAt{return 0}
    // Ordinary checked label blocks are preallocated independently of
    // a later counted-loop initializer. Join the original entry jump
    // to the one actual preallocated label, even when intervening
    // ordinary control flow puts the initializer in a different block.
    var labelBlock,labelIncoming IRBlockID
    for _,b:=range f.Blocks[1:]{if all[b.ID]&&b.Term.Span==p.SpanNode(label)&&b.Term.Kind==IRJump{
        if labelBlock!=0||len(b.Term.Targets)!=1||len(b.Term.Inputs)!=0||b.Term.UseResultSlots{return 0}
        labelBlock,labelIncoming=b.Term.Targets[0],b.ID
    }}
    if !valid(labelBlock)||labelBlock!=f.Entry+1||labelBlock==header||labelBlock==post||labelBlock==outerDone||
        !valid(labelIncoming)||labelIncoming==labelBlock{return 0}
    // First join the actual source goto terminator, independently of
    // which ordinary post-loop statements control the path to it.
    var to IRBlockID
    for _,b:=range f.Blocks[1:]{if all[b.ID]&&b.Term.Span==p.SpanNode(branch)&&b.Term.Kind==IRJump{
        if to!=0{return 0};to=b.ID
    }}
    if !valid(to)||to==entry||to==labelBlock||to==post||to==header||to==f.Entry{return 0}
    jump:=f.Blocks[to].Term
    if len(jump.Inputs)!=0||len(jump.Targets)!=1||jump.Targets[0]!=labelBlock||jump.UseResultSlots{return 0}
    // Retain the additional exact source condition and true-edge join
    // for the prior simple If form. This is a custody check when that
    // source geometry exists, not a prerequisite for general goto safety.
    var gate IRBlockID
    if restart!=nil{
        condition:=ast.Unparen(restart.Cond)
        conditionType:=info.TypeOf(condition)
        if conditionType==nil{return 0}
        boolean,ok:=types.Unalias(conditionType).Underlying().(*types.Basic)
        if !ok||boolean.Info()&types.IsBoolean==0{return 0}
        for _,b:=range f.Blocks[1:]{if all[b.ID]&&b.Term.Span==p.SpanNode(restart)&&b.Term.Kind==IRBranch{
            if gate!=0{return 0};gate=b.ID
        }}
        if !valid(gate)||gate==entry||gate==header||gate==post||gate==to||to==outerDone||len(f.Blocks[to].Instrs)!=0{return 0}
        term:=f.Blocks[gate].Term
        if len(term.Inputs)!=1||len(term.Targets)!=2||term.UseResultSlots||
            !valid(term.Targets[0])||!valid(term.Targets[1])||term.Targets[0]==term.Targets[1]||term.Targets[0]!=to{return 0}
        defs:=typedIRFmtRangeDefs(f);if defs==nil{return 0}
        pred:=term.Inputs[0];span:=p.SpanNode(condition)
        if pred==0||int(pred)>=len(f.Values)||span.File!=f.File||span.End<=span.Start{return 0}
        c:=defs[pred];value:=f.Values[pred]
        if value.ID!=pred||value.Type==0||int(value.Type)>=len(p.Types)||p.Types[value.Type].Go==nil||
            !types.Identical(p.Types[value.Type].Go,conditionType)||value.Span!=span||
            c.block!=gate||c.op.Span!=span||len(c.op.Results)!=1||c.op.Results[0]!=pred{return 0}
    }
    // Complete incoming edges: the initial label jump and the sole
    // checked goto enter the label. For the simple If form its
    // goto arm has only the actual final checked If true edge. Collect
    // every reachable predecessor for the actual post-exit goto region.
    initial,exits,restarts,gateTrue:=0,0,0,0
    predecessors:=map[IRBlockID][]IRBlockID{}
    for _,b:=range f.Blocks[1:]{if all[b.ID]{
        for j,target:=range b.Term.Targets{
            if !valid(target){return 0}
            predecessors[target]=append(predecessors[target],b.ID)
            switch target{
            case labelBlock:
                if b.ID==to&&j==0{restarts++;continue}
                if b.ID!=labelIncoming||j!=0{return 0}
                initial++
            case outerDone:if b.ID!=header||j!=1{return 0};exits++
            case to:if gate!=0{if b.ID!=gate||j!=0{return 0};gateTrue++}
            }
        }
    }}
    if initial!=1||exits!=1||restarts!=1||gate!=0&&gateTrue!=1{return 0}
    // If the checked label precedes a separate initializer, every
    // reachable predecessor path into that initializer must pass
    // through the label. The live-loop reset walk below independently
    // disallows direct reentry through any of this pre-init region.
    if entry!=labelBlock{
        before:=map[IRBlockID]bool{}
        pending:=[]IRBlockID{entry}
        for len(pending)>0{
            id:=pending[len(pending)-1];pending=pending[:len(pending)-1]
            if !valid(id)||id==f.Entry||id==header||id==post||id==outerDone||id==to{return 0}
            if before[id]{continue};before[id]=true
            if id==labelBlock{continue}
            if len(predecessors[id])==0{return 0}
            pending=append(pending,predecessors[id]...)
        }
        if !before[labelBlock]{return 0}
    }
    // Reverse predecessor closure from the checked goto to the unique
    // outerDone boundary proves edge domination: every reachable route
    // to the goto passes through the counted header's false edge. Stop
    // only at that boundary, not at a guessed condition syntax node.
    // Neither a copied interior edge from the live loop nor an entry
    // directly into a short-circuit join can borrow restart authority.
    region:=map[IRBlockID]bool{}
    pending:=[]IRBlockID{to}
    for len(pending)>0{
        id:=pending[len(pending)-1];pending=pending[:len(pending)-1]
        if !valid(id)||id==f.Entry||id==entry||id==labelBlock||id==header||id==post{return 0}
        if region[id]{continue};region[id]=true
        if id==outerDone{continue}
        if len(predecessors[id])==0{return 0}
        pending=append(pending,predecessors[id]...)
    }
    if !region[outerDone]{return 0}
    return to
}

// Only the actual direct counted for body containing one selected range
// is a new reentry authority. An inner backedge may never target init;
// a checked outer iteration reaches it only from the actual outer true
// branch after the independently sampled post and condition operations.
func typedIRFmtRangeCountedOuterReentry(p *IRProgram,f *IRFunction,info *types.Info,loop *ast.RangeStmt,init,step,body,done IRBlockID,all map[IRBlockID]bool)bool{
    if p==nil||f==nil||f.Body==nil||info==nil||loop==nil{return false}
    var outer *ast.ForStmt
    for _,stmt:=range f.Body.List{if x,ok:=stmt.(*ast.ForStmt);ok&&x.Body!=nil&&len(x.Body.List)==1&&x.Body.List[0]==loop{
        if outer!=nil{return false};outer=x
    }}
    if outer==nil{return false}
    initial,ok:=outer.Init.(*ast.AssignStmt)
    cond,ok2:=ast.Unparen(outer.Cond).(*ast.BinaryExpr)
    post,ok3:=outer.Post.(*ast.IncDecStmt)
    if !ok||!ok2||!ok3||initial.Tok!=token.DEFINE||len(initial.Lhs)!=1||len(initial.Rhs)!=1||
        (cond.Op!=token.LSS&&cond.Op!=token.LEQ)||post.Tok!=token.INC{return false}
    declared,ok:=initial.Lhs[0].(*ast.Ident)
    testID,ok2:=ast.Unparen(cond.X).(*ast.Ident)
    postID,ok3:=ast.Unparen(post.X).(*ast.Ident)
    if !ok||!ok2||!ok3{return false}
    counter,ok:=info.Defs[declared].(*types.Var)
    if !ok||!types.Identical(counter.Type(),types.Typ[types.Int])||info.Uses[testID]!=counter||info.Uses[postID]!=counter{return false}
    // Each use of the counted source variable is the actual checked
    // condition or post; this first route does not admit aliases.
    for id,obj:=range info.Uses{if obj==counter&&id!=testID&&id!=postID{return false}}
    initialValue,limitValue:=info.Types[initial.Rhs[0]].Value,info.Types[cond.Y].Value
    if initialValue==nil||limitValue==nil||initialValue.Kind()!=constant.Int||limitValue.Kind()!=constant.Int{return false}
    var slot IRSymbolID
    for _,id:=range f.Locals{if id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==counter{
        if slot!=0||p.Symbols[id].Global||p.Symbols[id].External||p.Symbols[id].Package!=f.Package{return false};slot=id
    }}
    if slot==0{return false}
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{for _,id:=range group{
        if id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==counter{return false}
    }}
    s:=p.SpanNode(outer)
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id&&all[id]}
    jump:=func(id,to IRBlockID)bool{
        if !valid(id)||!valid(to){return false};t:=f.Blocks[id].Term
        return t.Kind==IRJump&&t.Span==s&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==to
    }
    var header,outerDone IRBlockID
    for _,b:=range f.Blocks[1:]{if b.Term.Kind==IRBranch&&b.Term.Span==s{
        if header!=0||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]!=init{return false}
        header,outerDone=b.ID,b.Term.Targets[1]
    }}
    if !valid(header)||!valid(outerDone)||!valid(init)||!valid(step)||!valid(body)||!valid(done)||
        header==init||outerDone==init||header==outerDone{return false}
    end:=f.Blocks[done].Term
    if end.Kind!=IRJump||end.Span!=s||len(end.Targets)!=1||len(end.Inputs)!=0{return false}
    outerPost:=end.Targets[0]
    // These roles are the actual checked ordinary lowerer's four block
    // allocations. Join their source branch/jumps independently too.
    if !valid(outerPost)||init!=header+1||outerPost!=header+2||outerDone!=header+3||
        !jump(outerPost,header)||done==outerPost||done==outerDone{return false}
    roles:=map[IRBlockID]bool{}
    for _,id:=range []IRBlockID{header,init,outerPost,outerDone,step,body,done}{if roles[id]{return false};roles[id]=true}
    var outerEntry IRBlockID
    for _,b:=range f.Blocks[1:]{if all[b.ID]{
        for j,to:=range b.Term.Targets{
            if to==init&&(b.ID!=header||j!=0){return false}
            // The exact counted body is the one checked range.
            // Only its checked completion can reach the outer post.
            // In particular the outer false continuation must not
            // re-enter the counter increment after the loop has exited.
            if to==outerPost&&(b.ID!=done||j!=0){return false}
            if to==header&&b.ID!=outerPost{
                if outerEntry!=0||!jump(b.ID,header)||roles[b.ID]{return false};outerEntry=b.ID
            }
        }
    }}
    if !valid(outerEntry){return false}
    // The outer post may revisit the header. Only one independently
    // authenticated checked goto after the outer false exit may restart
    // the initializer; all other reachable reset edges remain forbidden.
    // Cross inner exits and the outer false edge, not merely inner done.
    visited:=map[IRBlockID]bool{}
    pending:=append([]IRBlockID(nil),f.Blocks[outerEntry].Term.Targets...)
    restart:=typedIRFmtRangeCheckedPostExitRestart(p,f,info,outer,outerEntry,header,outerDone,outerPost,all)
    for len(pending)>0{
        id:=pending[len(pending)-1];pending=pending[:len(pending)-1]
        if id==outerEntry||!valid(id){return false}
        if visited[id]{continue};visited[id]=true
        for _,to:=range f.Blocks[id].Term.Targets{
            // Only the exact authenticated source goto edge is exempt.
            // Its checked target may be the initializer itself, or an
            // independently proved label before that initializer.
            if restart!=0&&id==restart&&to==f.Blocks[restart].Term.Targets[0]{continue}
            if to==outerEntry{return false}
            pending=append(pending,to)
        }
    }
    defs:=typedIRFmtRangeDefs(f);if defs==nil{return false}
    valueType:=func(id IRValueID,want types.Type)bool{
        if id==0||int(id)>=len(f.Values){return false};t:=f.Values[id].Type
        return t!=0&&int(t)<len(p.Types)&&p.Types[t].Go!=nil&&types.Identical(p.Types[t].Go,want)
    }
    whole:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places){return false};x:=f.Places[id]
        return x.ID==id&&x.Kind==IRPlaceSymbol&&x.Symbol==slot&&x.Type==p.Symbols[slot].Type&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
    }
    load:=func(id IRValueID,b IRBlockID,before int,span,placeSpan IRSpan)bool{
        x:=defs[id];return x.block==b&&x.row<before&&x.op.Op==IRLoad&&x.op.Span==span&&
            len(x.op.Results)==1&&x.op.Results[0]==id&&len(x.op.Inputs)==0&&len(x.op.Places)==1&&whole(x.op.Places[0])&&
            f.Places[x.op.Places[0]].Span==placeSpan&&valueType(id,counter.Type())
    }
    constAt:=func(id IRValueID,b IRBlockID,before int,span IRSpan,want constant.Value)bool{
        x:=defs[id];return x.block==b&&x.row<before&&x.op.Op==IRConst&&x.op.Span==span&&len(x.op.Results)==1&&x.op.Results[0]==id&&len(x.op.Inputs)==0&&len(x.op.Places)==0&&
            x.op.Constant!=nil&&x.op.Constant.Kind()==want.Kind()&&constant.Compare(x.op.Constant,token.EQL,want)&&valueType(id,counter.Type())
    }
    pred:=f.Blocks[header].Term.Inputs[0];c:=defs[pred]
    // The ordinary binary lowerer retains the checked expression type,
    // including an untyped boolean in a branch context. Match that
    // exact canonical boolean identity, never an arbitrary coercion.
    condType:=info.TypeOf(cond)
    if condType==nil||!types.Identical(condType,types.Typ[types.Bool])&&!types.Identical(condType,types.Typ[types.UntypedBool]){return false}
    if c.block!=header||c.op.Op!=IRBinary||c.op.Span!=p.SpanNode(cond)||c.op.Token!=cond.Op||
        len(c.op.Inputs)!=2||len(c.op.Results)!=1||c.op.Results[0]!=pred||!valueType(pred,condType)||
        !load(c.op.Inputs[0],header,c.row,p.SpanNode(testID),p.SpanNode(testID))||
        !constAt(c.op.Inputs[1],header,c.row,p.SpanNode(ast.Unparen(cond.Y)),limitValue)||
        defs[c.op.Inputs[0]].row>=defs[c.op.Inputs[1]].row{return false}
    sourceOwner:=p.SourcePackage(f.Package)
    if sourceOwner==nil{return false}
    fresh,err:=typedIRLoopFresh(sourceOwner,outer);if err!=nil{return false}
    initialStore,postStore:=typedIRFmtRangePoint{},typedIRFmtRangePoint{}
    initialDecl,copyLoad,copyDecl,copyStore:=typedIRFmtRangePoint{},typedIRFmtRangePoint{},typedIRFmtRangePoint{},typedIRFmtRangePoint{}
    condLoads,postLoads:=0,0
    initialSpan,postSpan:=p.SpanNode(initial),p.SpanNode(post)
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
        pt:=typedIRFmtRangePoint{b.ID,j,op}
        if op.Symbol==slot{
            if op.Op!=IRDeclare||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||op.Type!=p.Symbols[slot].Type{return false}
            if b.ID==outerEntry&&op.Span==initialSpan&&initialDecl.block==0{initialDecl=pt
            }else if fresh&&b.ID==outerPost&&op.Span==s&&copyDecl.block==0{copyDecl=pt
            }else{return false}
        }
        for _,id:=range op.Places{
            if typedIRFmtRangeRoot(f,id)!=slot{continue}
            if len(op.Places)!=1||!whole(id){return false}
            switch op.Op{
            case IRLoad:
                if len(op.Inputs)!=0||len(op.Results)!=1{return false}
                if b.ID==header&&op.Span==p.SpanNode(testID)&&op.Results[0]==c.op.Inputs[0]{condLoads++
                }else if b.ID==outerPost&&op.Span==postSpan{postLoads++
                }else if fresh&&b.ID==outerPost&&op.Span==s&&copyLoad.block==0&&f.Places[id].Span==s{copyLoad=pt
                }else{return false}
            case IRStore:
                if len(op.Inputs)!=1||len(op.Results)!=0{return false}
                if b.ID==outerEntry&&op.Span==initialSpan&&initialStore.block==0{initialStore=pt
                }else if b.ID==outerPost&&op.Span==postSpan&&postStore.block==0{postStore=pt
                }else if fresh&&b.ID==outerPost&&op.Span==s&&copyStore.block==0&&f.Places[id].Span==s{copyStore=pt
                }else{return false}
            default:return false
            }
        }
    }}
    if initialStore.block==0||postStore.block==0||initialDecl.block==0||initialDecl.row>=initialStore.row||
        condLoads!=1||postLoads!=1||
        !constAt(initialStore.op.Inputs[0],outerEntry,initialStore.row,p.SpanNode(ast.Unparen(initial.Rhs[0])),initialValue){return false}
    increment:=defs[postStore.op.Inputs[0]]
    if fresh{
        if copyLoad.block==0||copyDecl.block==0||copyStore.block==0||copyLoad.row>=copyDecl.row||copyDecl.row>=copyStore.row||
            len(copyLoad.op.Results)!=1||copyStore.op.Inputs[0]!=copyLoad.op.Results[0]||
            !valueType(copyLoad.op.Results[0],counter.Type())||len(increment.op.Inputs)!=2||
            defs[increment.op.Inputs[0]].row<=copyStore.row{return false}
    }else if copyLoad.block!=0||copyDecl.block!=0||copyStore.block!=0{return false}
    if increment.block!=outerPost||increment.row>=postStore.row||increment.op.Op!=IRBinary||increment.op.Span!=postSpan||
        increment.op.Token!=token.ADD||len(increment.op.Inputs)!=2||len(increment.op.Results)!=1||increment.op.Results[0]!=postStore.op.Inputs[0]||
        !load(increment.op.Inputs[0],outerPost,increment.row,postSpan,p.SpanNode(postID))||
        !constAt(increment.op.Inputs[1],outerPost,increment.row,postSpan,constant.MakeInt64(1))||
        defs[increment.op.Inputs[0]].row>=defs[increment.op.Inputs[1]].row{return false}
    return true
}
