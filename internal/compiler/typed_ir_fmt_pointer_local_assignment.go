package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// The ordinary formatter's same-block load proof remains the first route.
// This bounded fallback proves the actual private local pointer slot, each
// checked allocation store and definite assignment along every physical
// path to this one load. It gives no callback or other pointer authority.
func(d *typedIRFmtDomain) checkedPointerLocalAssignment(value IRValueID,slot IRSymbolID)bool{
    if d==nil||d.q==nil||d.q.program==nil||d.fn==nil||d.q.familyBindings==nil{return false}
    p,f,b:=d.q.program,d.fn,d.q.familyBindings
    if b.Program!=p||b.Graph==nil||f.Instance==0||b.functions[f.Instance]!=f.Symbol||
        p.Function(f.Symbol)!=f||f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body||
        f.InitOwner||f.ManualAdapter!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(f.Blocks)==0||len(f.Blocks)>257||len(f.Places)>4097||len(f.Values)>4097||
        slot==0||int(slot)>=len(p.Symbols)||value==0||int(value)>=len(f.Values)||
        !d.locals[slot]||d.escaped[slot]{return false}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return false}
    info:=owner.Info
    sym:=p.Symbols[slot];obj,ok:=sym.Object.(*types.Var)
    if !ok||obj==nil||obj.Pkg()!=owner.Type||obj.Parent()==owner.Type.Scope()||
        sym.ID!=slot||sym.Package!=f.Package||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,obj.Type())||
        b.locals[f.Instance][obj]!=slot{return false}
    ptr,ok:=types.Unalias(obj.Type()).(*types.Pointer)
    if !ok{return false};record,ok:=ptr.Elem().Underlying().(*types.Struct);if !ok{return false}
    count:=0
    for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,id:=range ids{
            if id==0||int(id)>=len(p.Symbols){return false}
            if p.Symbols[id].Object!=obj{continue}
            if group!=0||id!=slot{return false};count++
        }
    }
    if count!=1||f.Receiver==slot{return false}
    // Exact source roles in the original checked lexical body. The
    // first scope is all plain single local declarations/assignments,
    // each with a directly checked struct-pointer literal or new(T).
    // The new nonempty route is only finite direct scalar literal/Var
    // field samples on the actual instantiated record, not a general
    // aggregate evaluation or callback proof.
    type sourceField struct{ordinal int;expr ast.Expr;typ types.Type}
    type sourceWrite struct{lhs *ast.Ident;rhs ast.Expr;define,composite bool;fields []sourceField}
    scalar:=func(t types.Type)bool{
        if t==nil{return false}
        basic,ok:=types.Unalias(t).(*types.Basic)
        return ok&&basic.Kind()!=types.Uintptr&&basic.Info()&types.IsUntyped==0&&
            basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)!=0
    }
    writes:=map[IRSpan]sourceWrite{}
    sourceIDs:=map[IRSpan]*ast.Ident{}
    writeIDs:=map[IRSpan]bool{}
    bad:=false;nodes:=0;definitions:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil||bad{return false}
        nodes++;if nodes>4096{bad=true;return false}
        if _,nested:=n.(*ast.FuncLit);nested{bad=true;return false}
        if id,ok:=n.(*ast.Ident);ok&&info.ObjectOf(id)==obj{
            s:=p.SpanNode(id)
            if s.File!=f.File||s.End<=s.Start||sourceIDs[s]!=nil{bad=true;return false}
            sourceIDs[s]=id
        }
        a,ok:=n.(*ast.AssignStmt);if !ok{return true}
        for _,expr:=range a.Lhs{
            id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok||info.ObjectOf(id)!=obj{continue}
            if len(a.Lhs)!=1||len(a.Rhs)!=1||a.Tok!=token.DEFINE&&a.Tok!=token.ASSIGN{
                bad=true;return false
            }
            define:=a.Tok==token.DEFINE
            if define{
                if a.Lhs[0]!=id||info.Defs[id]!=obj{bad=true;return false};definitions++
            }else if info.Uses[id]!=obj{bad=true;return false}
            rhs:=ast.Unparen(a.Rhs[0])
            if !types.Identical(info.TypeOf(rhs),obj.Type()){bad=true;return false}
            composite:=false
            var fields []sourceField
            switch x:=rhs.(type){
            case *ast.UnaryExpr:
                literal,ok:=ast.Unparen(x.X).(*ast.CompositeLit)
                if x.Op!=token.AND||!ok||len(literal.Elts)>64||
                    !types.Identical(info.TypeOf(literal),ptr.Elem()){bad=true;return false}
                composite=true
                seenFields:=map[int]bool{}
                for position,element:=range literal.Elts{
                    ordinal,expr:=position,element
                    if kv,ok:=element.(*ast.KeyValueExpr);ok{
                        key,ok:=ast.Unparen(kv.Key).(*ast.Ident);if !ok{bad=true;return false}
                        field,ok:=info.Uses[key].(*types.Var);if !ok||!field.IsField(){bad=true;return false}
                        ordinal=-1
                        for j:=0;j<record.NumFields();j++{
                            actual:=record.Field(j)
                            if actual==field||actual.Origin()==field.Origin(){if ordinal>=0{bad=true;return false};ordinal=j}
                        }
                        expr=kv.Value
                    }
                    if ordinal<0||ordinal>=record.NumFields()||seenFields[ordinal]{bad=true;return false}
                    seenFields[ordinal]=true
                    field:=record.Field(ordinal);typ:=field.Type();sample:=ast.Unparen(expr)
                    tv,yes:=info.Types[sample]
                    if field.Embedded()||field.Name()=="_"||!scalar(typ)||!yes||tv.Type==nil||
                        (!types.Identical(tv.Type,typ)&&(tv.Value==nil||!types.AssignableTo(tv.Type,typ))){bad=true;return false}
                    if tv.Value==nil{
                        id,ok:=sample.(*ast.Ident);if !ok{bad=true;return false}
                        variable,ok:=info.Uses[id].(*types.Var)
                        if !ok||variable.Pkg()!=owner.Type||!types.Identical(variable.Type(),typ){bad=true;return false}
                    }
                    fields=append(fields,sourceField{ordinal,expr,typ})
                }
            case *ast.CallExpr:
                fun,ok:=ast.Unparen(x.Fun).(*ast.Ident)
                if !ok||info.Uses[fun]!=types.Universe.Lookup("new")||x.Ellipsis.IsValid()||len(x.Args)!=1||
                    !info.Types[x.Args[0]].IsType()||!types.Identical(info.TypeOf(x.Args[0]),ptr.Elem()){
                    bad=true;return false
                }
            default:bad=true;return false
            }
            span,lhsSpan:=p.SpanNode(a),p.SpanNode(id)
            if span.File!=f.File||span.End<=span.Start||writes[span].lhs!=nil||writeIDs[lhsSpan]{bad=true;return false}
            writes[span]=sourceWrite{id,rhs,define,composite,fields};writeIDs[lhsSpan]=true
        }
        return true
    })
    if bad||definitions!=1||len(writes)==0||len(writes)>64{return false}
    // Every physical slot place is the canonical whole pointer local at
    // one exact checked identifier occurrence. No hidden alias or place
    // may substitute an alternate checked object or storage slot.
    places:=map[IRPlaceID]IRSpan{}
    bySpan:=map[IRSpan]IRPlaceID{}
    for index,pl:=range f.Places[1:]{
        if pl.Symbol!=0&&int(pl.Symbol)<len(p.Symbols)&&p.Symbols[pl.Symbol].Object==obj&&pl.Symbol!=slot{return false}
        if pl.Symbol!=slot{continue}
        if pl.ID!=IRPlaceID(index+1)||pl.Kind!=IRPlaceSymbol||pl.Type!=sym.Type||
            pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
            sourceIDs[pl.Span]==nil||bySpan[pl.Span]!=0{return false}
        places[pl.ID]=pl.Span;bySpan[pl.Span]=pl.ID
    }
    if len(places)==0{return false}
    for _,pl:=range f.Places[1:]{if _,ok:=places[pl.Parent];ok{return false}}
    type point struct{block IRBlockID;row int}
    actualDefs:=map[IRValueID]point{}
    total:=0
    valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    for _,block:=range f.Blocks[1:]{
        if !valid(block.ID){return false}
        for _,target:=range block.Term.Targets{if !valid(target){return false}}
        for j,op:=range block.Instrs{
            total++;if total>4096{return false}
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values)||actualDefs[id].block!=0{return false}
                actualDefs[id]=point{block.ID,j}
            }
        }
    }
    if !valid(f.Entry){return false}
    plain:=func(op IRInstr)bool{
        return op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
            len(op.FieldPath)==0&&op.Token==token.ILLEGAL&&op.Constant==nil&&op.Index==0&&op.BoundMask==0&&
            !op.Spread&&!op.Ellipsis&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    // A variable field sample is only a private whole scalar local
    // whose checked assignments have a complete physical write census.
    // Source spans alone do not establish what value a moved Load
    // observes. Rejoin each source assignment and its precise relative
    // position in the same actual block. No address/capture/global
    // authority (including calls that could mutate such storage).
    // The assignment census also authenticates each direct checked
    // scalar RHS. A same-type earlier sample cannot replace a later
    // source assignment. The mutually recursive proof is finite,
    // refuses cycles and gives no new computed-expression authority.
    var checkedField func(IRValueID,sourceField,point,int)(int,bool)
    activeVariables:=map[*types.Var]bool{}
    remainingVariableChecks:=256
    checkedVariableChronology:=func(variable *types.Var,actualSlot IRSymbolID,sample point,sampleSpan IRSpan)bool{
        if activeVariables[variable]||len(activeVariables)>=16||remainingVariableChecks<=0{return false}
        remainingVariableChecks--
        activeVariables[variable]=true
        defer delete(activeVariables,variable)
        if variable==nil||variable.Pkg()!=owner.Type||variable.Parent()==owner.Type.Scope()||
            !d.locals[actualSlot]||d.escaped[actualSlot]||f.Receiver==actualSlot{return false}
        locals:=0
        for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,id:=range ids{
                if id==0||int(id)>=len(p.Symbols){return false}
                if p.Symbols[id].Object==variable{
                    if group!=0||id!=actualSlot{return false}
                    locals++
                }
            }
        }
        if locals!=1{return false}
        type write struct{stmt,lhs IRSpan;define bool;rhs ast.Expr}
        var writes []write
        ids:=map[IRSpan]bool{}
        bad:=false;definitions:=0
        identOf:=func(e ast.Expr)*ast.Ident{
            if e==nil{return nil}
            id,ok:=ast.Unparen(e).(*ast.Ident)
            if ok&&info.ObjectOf(id)==variable{return id};return nil
        }
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if n==nil||bad{return false}
            if id,ok:=n.(*ast.Ident);ok&&info.ObjectOf(id)==variable{
                span:=p.SpanNode(id)
                if span.File!=f.File||span.End<=span.Start||ids[span]{bad=true;return false}
                ids[span]=true
            }
            switch x:=n.(type){
            case *ast.UnaryExpr:
                if x.Op==token.AND&&identOf(x.X)!=nil{bad=true;return false}
            case *ast.IncDecStmt:
                if identOf(x.X)!=nil{bad=true;return false}
            case *ast.RangeStmt:
                if identOf(x.Key)!=nil||identOf(x.Value)!=nil{bad=true;return false}
            case *ast.ValueSpec:
                for _,id:=range x.Names{if info.Defs[id]==variable{bad=true;return false}}
            case *ast.AssignStmt:
                for position,left:=range x.Lhs{
                    id:=identOf(left);if id==nil{continue}
                    if len(x.Lhs)!=len(x.Rhs)||x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN{bad=true;return false}
                    define:=info.Defs[id]==variable
                    if define{
                        if x.Tok!=token.DEFINE{bad=true;return false}
                        definitions++
                    }else if info.Uses[id]!=variable{bad=true;return false}
                    stmt,lhs:=p.SpanNode(x),p.SpanNode(id)
                    if stmt.File!=f.File||stmt.End<=stmt.Start||lhs.File!=stmt.File||
                        lhs.Start<stmt.Start||lhs.End>stmt.End||lhs.End<=lhs.Start||
                        (len(writes)>0&&writes[len(writes)-1].stmt.End>stmt.Start){bad=true;return false}
                    if !(stmt.End<=sampleSpan.Start||stmt.Start>=sampleSpan.End){bad=true;return false}
                    rhs:=x.Rhs[position]
                    tv,ok:=info.Types[ast.Unparen(rhs)]
                    if !ok||tv.Type==nil||!scalar(variable.Type())||
                        (!types.Identical(tv.Type,variable.Type())&&(tv.Value==nil||!types.AssignableTo(tv.Type,variable.Type()))){bad=true;return false}
                    switch expr:=ast.Unparen(rhs).(type){
                    case *ast.BasicLit:
                        if tv.Value==nil{bad=true;return false}
                    case *ast.Ident:
                        if tv.Value!=nil{
                            if _,ok:=info.Uses[expr].(*types.Const);!ok{bad=true;return false}
                        }else{
                            sourceVar,ok:=info.Uses[expr].(*types.Var)
                            if !ok||sourceVar==variable||!types.Identical(sourceVar.Type(),variable.Type()){bad=true;return false}
                        }
                    default:bad=true;return false
                    }
                    writes=append(writes,write{stmt,lhs,define,rhs})
                }
            }
            return true
        })
        if bad||definitions!=1||len(writes)==0||len(writes)>64||!ids[sampleSpan]{return false}
        rowByLHS:=map[IRSpan]int{}
        for i,w:=range writes{rowByLHS[w.lhs]=i+1}
        physicalPlaces:=map[IRPlaceID]IRSpan{}
        spans:=map[IRSpan]bool{}
        sym:=p.Symbols[actualSlot]
        for pi,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Object==variable&&place.Symbol!=actualSlot{return false}
            if place.Symbol!=actualSlot{continue}
            if place.ID!=IRPlaceID(pi+1)||place.Kind!=IRPlaceSymbol||place.Type!=sym.Type||
                place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||!ids[place.Span]||spans[place.Span]{return false}
            physicalPlaces[place.ID]=place.Span;spans[place.Span]=true
        }
        if !spans[sampleSpan]{return false}
        for _,place:=range f.Places[1:]{if _,ok:=physicalPlaces[place.Parent];ok{return false}}
        // Store coordinates are exact, unique and source-ordered; a
        // checked short declaration additionally owns its one Declare.
        // All source writes in this bounded profile must occur in the
        // same physical block as this particular field sample.
        seen:=make([]bool,len(writes))
        declaration:=-1;lastWrite:=-1;previousSource:=0
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            if op.Symbol==actualSlot{
                if op.Op!=IRDeclare||!plain(op)||op.Type!=sym.Type||len(op.Inputs)!=0||len(op.Results)!=0||
                    len(op.Places)!=0||declaration>=0||block.ID!=sample.block||op.Span!=writes[0].stmt||
                    !writes[0].define||j>=sample.row{return false}
                declaration=j
            }
            for _,placeID:=range op.Places{
                lhs,ok:=physicalPlaces[placeID];if !ok{continue}
                switch op.Op{
                case IRLoad:
                    if rowByLHS[lhs]!=0{return false}
                case IRStore:
                    i:=rowByLHS[lhs]
                    if i==0||seen[i-1]||i<=previousSource||block.ID!=sample.block||
                        op.Span!=writes[i-1].stmt||!plain(op)||op.Symbol!=0||op.Type!=0||
                        len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||
                        op.Inputs[0]==0||int(op.Inputs[0])>=len(f.Values)||
                        f.Values[op.Inputs[0]].Type!=sym.Type||
                        j<=lastWrite||declaration<0||j<=declaration||
                        (j<sample.row)!=(writes[i-1].stmt.End<=sampleSpan.Start){return false}
                    if _,ok:=checkedField(op.Inputs[0],sourceField{expr:writes[i-1].rhs,typ:variable.Type()},point{block.ID,j},lastWrite);!ok{return false}
                    seen[i-1]=true;previousSource=i;lastWrite=j
                default:return false
                }
            }
        }}
        if declaration<0{return false}
        for _,yes:=range seen{if !yes{return false}}
        return true
    }
    checkedField=func(id IRValueID,w sourceField,before point,last int)(int,bool){
        fail:=func()(int,bool){return 0,false}
        if id==0||int(id)>=len(f.Values)||d.uses[id]!=1{return fail()}
        pt:=actualDefs[id]
        if pt.block!=before.block||pt.row<=last||pt.row>=before.row{return fail()}
        op:=f.Blocks[pt.block].Instrs[pt.row]
        actual,e:=irInterfaceValueType(p,f,id)
        if e!=nil||!types.Identical(actual,w.typ)||op.Type!=f.Values[id].Type||f.Values[id].ID!=id||
            f.Values[id].Span!=op.Span||len(op.Results)!=1||op.Results[0]!=id{return fail()}
        lastRow:=pt.row
        expr:=ast.Unparen(w.expr);span:=p.SpanNode(expr);tv:=info.Types[expr]
        if tv.Value!=nil{
            if op.Op==IRConvert{
                if !irIsUntyped(tv.Type)||!plain(op)||op.Symbol!=0||len(op.Inputs)!=1||len(op.Places)!=0||
                    (op.Span!=span&&op.Span!=p.SpanNode(w.expr)){return fail()}
                inner:=op.Inputs[0]
                if inner==0||int(inner)>=len(f.Values)||d.uses[inner]!=1{return fail()}
                innerPoint:=actualDefs[inner]
                if innerPoint.block!=pt.block||innerPoint.row<=last||innerPoint.row>=pt.row{return fail()}
                innerType,e:=irInterfaceValueType(p,f,inner)
                if e!=nil||!types.Identical(innerType,tv.Type){return fail()}
                op=f.Blocks[innerPoint.block].Instrs[innerPoint.row];id=inner
            }
            shape:=op;shape.Constant=nil
            if op.Op!=IRConst||!plain(shape)||op.Symbol!=0||op.Span!=span||len(op.Inputs)!=0||len(op.Places)!=0||
                len(op.Results)!=1||op.Results[0]!=id||f.Values[id].Type!=op.Type||f.Values[id].Span!=span||
                op.Constant==nil||op.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(op.Constant,token.EQL,tv.Value){return fail()}
            return lastRow,true
        }
        ident,ok:=expr.(*ast.Ident)
        if !ok||op.Op!=IRLoad||!plain(op)||op.Symbol!=0||op.Span!=span||len(op.Places)!=1||len(op.Inputs)!=0{return fail()}
        variable,ok:=info.Uses[ident].(*types.Var)
        if !ok||variable.Pkg()!=owner.Type{return fail()}
        global:=variable.Parent()==owner.Type.Scope()
        actualSlot:=b.locals[f.Instance][variable];if global{actualSlot=p.symbolIDs[variable]}
        pl:=op.Places[0]
        if actualSlot==0||int(actualSlot)>=len(p.Symbols)||pl==0||int(pl)>=len(f.Places){return fail()}
        sy,place:=p.Symbols[actualSlot],f.Places[pl]
        if sy.ID!=actualSlot||sy.Object!=variable||sy.Kind!=IRSymbolVar||sy.Global!=global||sy.External||sy.Package!=f.Package||sy.Type!=op.Type||
            place.ID!=pl||place.Kind!=IRPlaceSymbol||place.Symbol!=actualSlot||place.Type!=sy.Type||place.Parent!=0||place.Base!=0||
            place.Index!=0||len(place.Field)!=0||place.Span!=span{return fail()}
        if !checkedVariableChronology(variable,actualSlot,pt,span){return fail()}
        return lastRow,true
    }
    checkedProducer:=func(id IRValueID,w sourceWrite,at point)bool{
        pp:=actualDefs[id]
        if pp.block!=at.block||pp.row>=at.row||id==0||int(id)>=len(f.Values){return false}
        op:=f.Blocks[pp.block].Instrs[pp.row]
        span:=p.SpanNode(w.rhs)
        shape:=op
        if w.composite{shape.CompositeKeys=nil}
        if !plain(shape)||op.Type!=sym.Type||f.Values[id].Type!=sym.Type||f.Values[id].Span!=span||op.Span!=span||
            len(op.Results)!=1||op.Results[0]!=id||len(op.Places)!=0{return false}
        if w.composite{
            // The ordinary composite lowerer emits a checked pointer
            // result with concrete field ordinals and sampled inputs.
            // Its existing emitter allocates a fresh pointer on success.
            if op.Op!=IRComposite||op.Symbol!=0||len(op.Inputs)!=len(w.fields)||len(op.CompositeKeys)!=len(w.fields){return false}
            last:=-1
            for j,field:=range w.fields{
                if len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=field.ordinal{return false}
                row,ok:=checkedField(op.Inputs[j],field,pp,last);if !ok{return false};last=row
            }
            return true
        }
        return op.Op==IRNew&&len(op.Inputs)==0&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("new")
    }
    usedPlaces:=map[IRPlaceID]bool{}
    storePoints:=map[point]bool{}
    seenWrites:=map[IRSpan]bool{}
    seenRead:=map[IRSpan]bool{}
    resets:=map[point]bool{}
    var declare point
    var target point
    storeCount:=0
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        at:=point{block.ID,j}
        if op.Symbol==slot{
            w:=writes[op.Span]
            if op.Op!=IRDeclare||w.lhs==nil||!w.define||declare.block!=0||!plain(op)||op.Type!=sym.Type||
                len(op.Results)!=0||len(op.Inputs)!=0||len(op.Places)!=0{return false}
            declare=at;resets[at]=true
        }
        for _,id:=range op.Places{
            span,owned:=places[id];if !owned{continue}
            if usedPlaces[id]||len(op.Places)!=1||!plain(op)||op.Symbol!=0{return false};usedPlaces[id]=true
            switch op.Op{
            case IRStore:
                w:=writes[op.Span]
                if w.lhs==nil||span!=p.SpanNode(w.lhs)||seenWrites[op.Span]||op.Type!=0||
                    len(op.Inputs)!=1||len(op.Results)!=0||!checkedProducer(op.Inputs[0],w,at){return false}
                if w.define&&(declare.block!=at.block||declare.row+1!=at.row){return false}
                seenWrites[op.Span]=true;storePoints[at]=true;storeCount++
            case IRLoad:
                if writeIDs[span]||seenRead[span]||info.Uses[sourceIDs[span]]!=obj||op.Span!=span||
                    op.Type!=sym.Type||len(op.Inputs)!=0||len(op.Results)!=1{return false}
                id:=op.Results[0]
                if id==0||int(id)>=len(f.Values)||f.Values[id].Type!=sym.Type||f.Values[id].Span!=span{return false}
                seenRead[span]=true
                if id==value{if target.block!=0{return false};target=at}
            default:return false
            }
        }
    }}
    if declare.block==0||target.block==0||len(usedPlaces)!=len(places)||len(seenWrites)!=len(writes)||
        storeCount!=len(d.writes[slot])||len(seenRead)+len(writeIDs)!=len(sourceIDs){return false}
    // Exact finite two-state reachability, not a may-assignment
    // approximation. A reset before initialization can flow across
    // arbitrary branches/loops; every reachable visit to this load must
    // have passed an authenticated allocation store since the last reset.
    type state struct{block IRBlockID;assigned bool}
    visited:=map[state]bool{}
    pending:=[]state{{f.Entry,false}}
    reached:=false
    for len(pending)>0{
        x:=pending[len(pending)-1];pending=pending[:len(pending)-1]
        if !valid(x.block){return false};if visited[x]{continue};visited[x]=true
        assigned:=x.assigned
        block:=f.Blocks[x.block]
        for j:=range block.Instrs{
            at:=point{x.block,j}
            if resets[at]{assigned=false}
            if storePoints[at]{assigned=true}
            if at==target{if !assigned{return false};reached=true}
        }
        for _,to:=range block.Term.Targets{pending=append(pending,state{to,assigned})}
    }
    return reached
}
