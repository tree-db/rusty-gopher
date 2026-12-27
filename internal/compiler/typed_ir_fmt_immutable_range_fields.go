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
                    if p.SpanNode(x)==op.Span&&sel.Index()[0]==ordinal{selected=x}
                }
            }
        }
        return true
    })
    if loop==nil||selected==nil||loop.Tok!=token.DEFINE||p.SpanNode(selected)!=pl.Span||
        parent.Span!=p.SpanNode(selected.X)||selected.Pos()<loop.Body.Pos()||selected.End()>loop.Body.End(){return refuse("different selected range source field")}
    key,ok:=loop.Key.(*ast.Ident);if !ok||key.Name!="_"{return refuse("range must discard its index")}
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
    var globalStore,header,binding,decl,rangeInit,rangeNext,load typedIRFmtRangePoint
    loopSpan:=p.SpanNode(loop)
    for _,fn:=range p.Functions{
        if fn==nil{continue}
        for _,id:=range append(append([]IRSymbolID{},fn.Captures...),fn.CapturedCells...){
            if id==globalID||id==parent.Symbol{return refuse("aggregate storage escapes through a capture")}
        }
        for _,b:=range fn.Blocks[1:]{for j,i:=range b.Instrs{
            at:=typedIRFmtRangePoint{b.ID,j,i}
            if fn==f{
                if i.Op==IRRangeInit&&i.Span==loopSpan{if rangeInit.block!=0{return refuse("duplicate range initialization")};rangeInit=at}
                if i.Op==IRRangeNext&&i.Span==loopSpan{if rangeNext.block!=0{return refuse("duplicate range step")};rangeNext=at}
                for _,r:=range i.Results{if r==v{if load.block!=0{return refuse("duplicate field producer")};load=at}}
            }
            if i.Symbol==globalID{return refuse("global storage has a direct operation")}
            if i.Symbol==parent.Symbol{
                if fn!=f||i.Op!=IRDeclare||decl.block!=0||i.Span!=loopSpan||!same(i.Type,local.Type())||
                    len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return refuse("different range record declaration")}
                decl=at
            }
            for _,id:=range i.Places{
                root:=typedIRFmtRangeRoot(fn,id)
                if root!=globalID&&root!=parent.Symbol{continue}
                place:=fn.Places[id]
                if root==globalID{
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
                        count:=0
                        for _,sel:=range fields{if p.SpanNode(sel)==i.Span&&p.SpanNode(sel)==place.Span&&info.Selections[sel].Index()[0]==col{count++}}
                        if count!=1{return refuse("unbound selected range field read")}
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
    // The actual value binding must dominate the selected load. No
    // path may reach the binding block without the successful row edge.
    reachable:=func(target,skipFrom,skipTo,skipBlock IRBlockID)bool{
        seen:=map[IRBlockID]bool{}
        pending:=[]IRBlockID{f.Entry}
        for len(pending)>0{
            at:=pending[len(pending)-1];pending=pending[:len(pending)-1]
            if at==skipBlock||at==0||int(at)>=len(f.Blocks)||seen[at]{continue}
            if at==target{return true}
            seen[at]=true
            for _,to:=range f.Blocks[at].Term.Targets{if at!=skipFrom||to!=skipTo{pending=append(pending,to)}}
        }
        return false
    }
    if !reachable(binding.block,0,0,0)||reachable(binding.block,rangeNext.block,binding.block,0)||
        !reachable(load.block,0,0,0)||reachable(load.block,0,0,binding.block)||
        (load.block==binding.block&&load.row<=binding.row){return refuse("successful range binding does not dominate the field")}
    id:=typedIRFmtRangeDefs(owner)
    proof,err:=d.q.nativeFmtDomainCensus(owner);if err!=nil{return err}
    proof.plan=d.plan;proof.spec=d.spec
    if id==nil||globalStore.block!=owner.Entry{return refuse("different straight-line initializer owner")}
    root:=id[globalStore.op.Inputs[0]]
    direct:=func(point,after typedIRFmtRangePoint,kind IROp,t types.Type,span IRSpan,result IRValueID)bool{
        return point.block!=0&&point.block==after.block&&point.row<after.row&&point.op.Op==kind&&
            point.op.Span==span&&len(point.op.Results)==1&&point.op.Results[0]==result&&proof.uses[result]==1&&
            same(point.op.Type,t)&&valueType(owner,result,t)&&len(point.op.Places)==0&&point.op.Symbol==0&&point.op.Callee==0&&point.op.Instance==0&&point.op.Closure==0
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
            if tv.Type==nil||tv.Value==nil{return refuse("interface initializer is not a checked scalar constant")}
            actual:=types.Default(tv.Type)
            basic,ok:=actual.(*types.Basic)
            if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString|types.IsFloat)==0{return refuse("initializer is not a predeclared scalar")}
            boxed:=item.op.Inputs[col];box:=id[boxed]
            if !direct(box,item,IRBox,anyType,p.SpanNode(expr),boxed)||len(box.op.Inputs)!=1{return refuse("different checked field box")}
            scalar:=id[box.op.Inputs[0]]
            if !direct(scalar,box,IRConst,tv.Type,p.SpanNode(ast.Unparen(expr)),box.op.Inputs[0])||scalar.op.Constant==nil||
                !constant.Compare(scalar.op.Constant,token.EQL,tv.Value){return refuse("different checked scalar constant producer")}
            if col==ordinal{if err:=proof.value(boxed);err!=nil{return err}}
        }
    }
    return nil
}
