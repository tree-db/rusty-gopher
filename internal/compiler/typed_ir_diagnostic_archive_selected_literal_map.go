package compiler

// Selected lexical map rows are diagnostic-only. Rejoin the ordinary
// verified comma-ok producer to actual checked source, its caller-owned
// capture and formal slots, and each local result store/read. No map
// provider, captured storage materialization, or emitter authority.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "slices"
)

type typedIRSelectedLiteralMapRow struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Assignment typedIRArchiveLocalIRSpan `json:"assignment"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    FieldOrdinal int `json:"field_ordinal"`
    CaptureSymbol IRSymbolID `json:"capture_symbol"`
    KeySymbol IRSymbolID `json:"key_symbol"`
    MapPlace IRPlaceID `json:"map_place"`
    MapValue IRValueID `json:"map_value"`
    KeyValue IRValueID `json:"key_value"`
    Element IRValueID `json:"element"`
    OK IRValueID `json:"ok"`
    ElementSymbol IRSymbolID `json:"element_symbol"`
    OKSymbol IRSymbolID `json:"ok_symbol"`
    ElementStore int `json:"element_store"`
    OKStore int `json:"ok_store"`
}
type typedIRSelectedLiteralMapSource struct{
    index *ast.IndexExpr
    assign *ast.AssignStmt
    fieldExpr *ast.SelectorExpr
    captureExpr,keyExpr *ast.Ident
    capture,key,field,element,status *types.Var
    mapType *types.Map
    owner types.Type
    ordinal int
}
func typedIRSelectedLiteralMapPlain(op IRInstr)bool{
    return op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&len(op.FieldPath)==0&&
        !op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.SelectCases)==0&&!op.SelectDefault&&op.Index==0&&len(op.CompositeKeys)==0&&op.Constant==nil&&op.Token==token.ILLEGAL
}
func typedIRSelectedLiteralMapSources(p *IRProgram,f *IRFunction,root *typedIRArchiveFocusDecl)([]typedIRSelectedLiteralMapSource,map[*ast.Ident]ast.Node,error){
    fail:=func(reason string)([]typedIRSelectedLiteralMapSource,map[*ast.Ident]ast.Node,error){return nil,nil,fmt.Errorf("selected lexical map source: %s",reason)}
    if p==nil||f==nil||f.Body==nil||root==nil||root.owner==nil||root.owner.Info==nil||p.SourcePackage(f.Package)!=root.owner||f.Closure==0{return fail("different checked selected lexical body")}
    info:=root.owner.Info
    nodes:=0;bad:=""
    stack:=[]ast.Node{}
    plans:=[]typedIRSelectedLiteralMapSource{}
    identifiers:=map[*ast.Ident]ast.Node{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil{if len(stack)==0{bad="different selected map source ancestry";return false};stack=stack[:len(stack)-1];return true}
        if bad!=""{return false}
        nodes++;if nodes>typedIRArchiveFocusMaxNodes{bad="bounded selected map source nodes";return false}
        // Ordinary expression lowering returns a checked constant
        // before evaluating operands (for example len of an array-valued
        // map index). Its literal/source descendants aren't runtime reads.
        // Do not push an unevaluated subtree onto the Inspect stack.
        if expr,ok:=n.(ast.Expr);ok{if tv,known:=info.Types[expr];known&&tv.Value!=nil{return false}}
        var parent ast.Node;if len(stack)>0{parent=stack[len(stack)-1]}
        stack=append(stack,n)
        if id,ok:=n.(*ast.Ident);ok{identifiers[id]=parent}
        x,ok:=n.(*ast.IndexExpr);if !ok{return true}
        actual:=info.TypeOf(x.X);if actual==nil{return true}
        mt,ok:=actual.Underlying().(*types.Map);if !ok{return true}
        // Parentheses retain the exact inner checked index. Rejoin only
        // its own complete expression to an actual assignment operand;
        // indices nested in the destination map/key are still visited.
        var operand ast.Expr=x
        at:=len(stack)-2
        for at>=0{
            paren,yes:=stack[at].(*ast.ParenExpr)
            if !yes{break}
            if paren.X!=operand{bad="different exact parenthesized map index ancestry";return false}
            operand=paren;at--
        }
        ownerNode:=ast.Node(nil);if at>=0{ownerNode=stack[at]}
        switch stmt:=ownerNode.(type){
        case *ast.AssignStmt:
            if stmt.Tok==token.ASSIGN{
                for _,lhs:=range stmt.Lhs{if lhs==operand&&ast.Unparen(lhs)==x{return true}}
            }
        case *ast.RangeStmt:
            // Assignment-form range writes through either direct place;
            // do not confuse a map expression inside the place with it.
            if stmt.Tok==token.ASSIGN&&(stmt.Key==operand||stmt.Value==operand)&&ast.Unparen(operand)==x{return true}
        }
        stmt,ok:=ownerNode.(*ast.AssignStmt)
        if !ok||stmt.Tok!=token.DEFINE||len(stmt.Lhs)!=2||len(stmt.Rhs)!=1||stmt.Rhs[0]!=operand||ast.Unparen(stmt.Rhs[0])!=x{bad="requires actual comma-ok short declaration";return false}
        first,eok:=ast.Unparen(stmt.Lhs[0]).(*ast.Ident)
        second,sok:=ast.Unparen(stmt.Lhs[1]).(*ast.Ident)
        if !eok||!sok||first.Name=="_"||second.Name=="_"{bad="requires two actual new map result locals";return false}
        elem,eok:=info.Defs[first].(*types.Var);status,sok:=info.Defs[second].(*types.Var)
        if !eok||!sok||elem==nil||status==nil||elem==status||!types.Identical(elem.Type(),mt.Elem())||!types.Identical(status.Type(),types.Typ[types.Bool]){bad="different checked comma-ok result object/type";return false}
        fieldExpr,ok:=ast.Unparen(x.X).(*ast.SelectorExpr)
        keyExpr,kok:=ast.Unparen(x.Index).(*ast.Ident)
        if !ok||!kok{bad="requires direct captured pointer map field and formal key";return false}
        captureExpr,cok:=ast.Unparen(fieldExpr.X).(*ast.Ident)
        if !cok{bad="requires direct captured pointer map field";return false}
        capture,cok:=info.Uses[captureExpr].(*types.Var)
        key,kok:=info.Uses[keyExpr].(*types.Var)
        if !cok||!kok||capture==nil||key==nil||capture==key{bad="different actual checked capture/formal map objects";return false}
        ptr,pok:=types.Unalias(capture.Type()).(*types.Pointer)
        sel:=info.Selections[fieldExpr]
        if !pok||sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||!sel.Indirect()||!types.Identical(sel.Recv(),capture.Type())||
            !types.Identical(info.TypeOf(captureExpr),capture.Type())||!types.Identical(info.TypeOf(keyExpr),key.Type())||!types.Identical(key.Type(),mt.Key()){bad="different exact selected pointer field/key type";return false}
        owner:=ptr.Elem();record,rok:=owner.Underlying().(*types.Struct)
        field,fok:=sel.Obj().(*types.Var);ordinal:=sel.Index()[0]
        if !rok||!fok||field==nil||!field.IsField()||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=field||info.Uses[fieldExpr.Sel]!=field||!types.Identical(field.Type(),actual){bad="different exact checked map field object/ordinal";return false}
        tv,ok:=info.Types[captureExpr];if !ok{bad="missing actual map receiver checker source";return false}
        exact,idx,indirect:=types.LookupFieldOrMethod(capture.Type(),tv.Addressable(),field.Pkg(),field.Name())
        if exact!=field||!slices.Equal(idx,sel.Index())||indirect!=sel.Indirect(){bad="different independently checked map field selection";return false}
        scalar,ok:=mt.Key().Underlying().(*types.Basic)
        if !ok||scalar.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{bad="unproved selected scalar map key";return false}
        if len(plans)>=8{bad="bounded selected comma-ok source roster";return false}
        plans=append(plans,typedIRSelectedLiteralMapSource{x,stmt,fieldExpr,captureExpr,keyExpr,capture,key,field,elem,status,mt,owner,ordinal})
        return true
    })
    if bad!=""{return fail(bad)}
    if len(stack)!=0{return fail("different complete selected map source ancestry")}
    return plans,identifiers,nil
}

func typedIRSelectedLiteralMapProof(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)([]typedIRSelectedLiteralMapRow,error){
    fail:=func(reason string)([]typedIRSelectedLiteralMapRow,error){return nil,fmt.Errorf("selected lexical map physical: %s",reason)}
    if p==nil||b==nil||b.Program!=p||f==nil||budget==nil||typedIRFocusedLocalExtent(f)!=nil||p.Entry!=0||p.Function(f.Symbol)!=f||f.Closure==0{return fail("different bounded verified selected lexical frame")}
    plans,ids,err:=typedIRSelectedLiteralMapSources(p,f,root);if err!=nil{return nil,err}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    lookups:=map[IRSpan]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        pos:=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
        for _,v:=range op.Results{if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||points[v].block!=0{return fail("different unique ordinary SSA producer")};points[v]=pos}
        if op.Op==IRMapLookup{if lookups[op.Span].block!=0{return fail("different unique physical map lookup span")};lookups[op.Span]=pos}
    }}
    if len(plans)!=len(lookups){return fail("different complete selected source/physical map lookup roster")}
    if len(plans)==0{return nil,nil}
    gt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    same:=func(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
    vt:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return gt(f.Values[id].Type)}
    object:=func(id IRSymbolID)types.Object{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil};return p.Symbols[id].Object}
    canonical:=map[types.Object]IRSymbolID{}
    bind:=func(v *types.Var,owned []IRSymbolID)bool{
        if v==nil{return false};id:=b.locals[f.Instance][v]
        if id==0||int(id)>=len(p.Symbols)||!slices.Contains(owned,id)||object(id)!=v||p.Symbols[id].Package!=f.Package||p.Symbols[id].Kind!=IRSymbolVar||p.Symbols[id].Global||p.Symbols[id].External||!same(gt(p.Symbols[id].Type),v.Type()){return false}
        if prior:=canonical[v];prior!=0&&prior!=id{return false};canonical[v]=id;return true
    }
    for _,m:=range plans{if !bind(m.capture,f.Captures)||!bind(m.key,f.Params)||!bind(m.element,f.Locals)||!bind(m.status,f.Locals){return fail("different actual canonical capture/formal/map local slots")}}
    if err:=typedIRArchiveRootMapPlaceSlotCustody(p,f,canonical);err!=nil{return fail(err.Error())}
    place:=func(id IRPlaceID)(IRPlace,bool){if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return IRPlace{},false};return f.Places[id],true}
    slot:=func(id IRPlaceID,who *types.Var,span IRSpan)bool{
        pl,ok:=place(id)
        return ok&&pl.Kind==IRPlaceSymbol&&pl.Span==span&&pl.Symbol==canonical[who]&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&same(gt(pl.Type),who.Type())
    }
    load:=func(v IRValueID,node ast.Node,who *types.Var,block IRBlockID,after,before int)(typedIRArchiveRootCutProducer,bool){
        q,ok:=points[v];op:=q.op
        if !ok||q.block!=block||q.index<=after||q.index>=before||op.Op!=IRLoad||op.Span!=p.SpanNode(node)||!typedIRSelectedLiteralMapPlain(op)||
            len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]!=v||len(op.Places)!=1||op.Type!=f.Values[v].Type||!same(vt(v),who.Type())||!slot(op.Places[0],who,p.SpanNode(node)){return q,false}
        return q,true
    }
    // Count direct SSA uses independently in ordinary instruction,
    // terminator and address/pseudo-place inputs.
    uses:=map[IRValueID]int{}
    placeUses:=map[IRPlaceID]int{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Inputs{uses[v]++};for _,pl:=range op.Places{placeUses[pl]++}}
        for _,v:=range block.Term.Inputs{uses[v]++}}
    for _,pl:=range f.Places[1:]{if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++};if pl.Parent!=0{placeUses[pl.Parent]++}}
    result:=[]typedIRSelectedLiteralMapRow{}
    used:=map[IRSpan]bool{}
    for _,m:=range plans{
        span,assignment:=p.SpanNode(m.index),p.SpanNode(m.assign)
        q,ok:=lookups[span];op:=q.op
        if !ok||used[span]||span.File!=f.File||assignment.File!=f.File||op.Op!=IRMapLookup||op.Type!=0||!typedIRSelectedLiteralMapPlain(op)||len(op.Inputs)!=0||len(op.Places)!=1||len(op.Results)!=2||op.Results[0]==op.Results[1]||
            !same(vt(op.Results[0]),m.element.Type())||!same(vt(op.Results[1]),m.status.Type()){return fail("different actual typed comma-ok lookup")}
        pl,ok:=place(op.Places[0])
        if !ok||pl.Kind!=IRPlaceIndex||pl.Span!=span||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||pl.Base==0||pl.Index==0||!same(gt(pl.Type),m.mapType.Elem())||
            !same(vt(pl.Base),m.field.Type())||!same(vt(pl.Index),m.mapType.Key())||uses[pl.Base]!=1||uses[pl.Index]!=1||placeUses[pl.ID]!=1{return fail("different actual map descriptor/key pseudo-place")}
        mapLoad,ok:=points[pl.Base];ml:=mapLoad.op
        fieldSpan:=p.SpanNode(m.fieldExpr)
        if !ok||mapLoad.block!=q.block||mapLoad.index>=q.index||ml.Op!=IRLoad||ml.Span!=fieldSpan||!typedIRSelectedLiteralMapPlain(ml)||ml.Type!=f.Values[pl.Base].Type||
            len(ml.Inputs)!=0||len(ml.Results)!=1||ml.Results[0]!=pl.Base||len(ml.Places)!=1{return fail("different preceding checked map field load")}
        field,ok:=place(ml.Places[0])
        if !ok||field.Kind!=IRPlaceField||field.Span!=fieldSpan||field.Symbol!=0||field.Base!=0||field.Index!=0||len(field.Field)!=1||field.Field[0]!=m.ordinal||!same(gt(field.Type),m.field.Type())||placeUses[field.ID]!=1{return fail("different actual selected captured map field place")}
        deref,ok:=place(field.Parent)
        if !ok||deref.Kind!=IRPlaceDeref||deref.Span!=fieldSpan||deref.Parent!=0||deref.Symbol!=0||deref.Index!=0||len(deref.Field)!=0||deref.Base==0||!same(gt(deref.Type),m.owner)||uses[deref.Base]!=1||placeUses[deref.ID]!=1{return fail("different actual selected captured pointer ancestry")}
        if _,ok:=load(deref.Base,m.captureExpr,m.capture,q.block,-1,mapLoad.index);!ok{return fail("different actual captured pointer sample")}
        if _,ok:=load(pl.Index,m.keyExpr,m.key,q.block,mapLoad.index,q.index);!ok{return fail("different actual ordered formal key sample")}
        want:=[]*types.Var{m.element,m.status}
        lhs:=[]IRSpan{p.SpanNode(ast.Unparen(m.assign.Lhs[0])),p.SpanNode(ast.Unparen(m.assign.Lhs[1]))}
        decl,stores:=[2]int{-1,-1},[2]int{-1,-1}
        for _,block:=range f.Blocks[1:]{for j,o:=range block.Instrs{
            for k,v:=range want{
                switch o.Op{
                case IRDeclare:
                    if object(o.Symbol)!=v{continue};meta:=o;meta.Symbol=0
                    if block.ID!=q.block||j<=q.index||decl[k]>=0||o.Symbol!=canonical[v]||o.Span!=assignment||!same(gt(o.Type),v.Type())||len(o.Inputs)!=0||len(o.Results)!=0||len(o.Places)!=0||!typedIRSelectedLiteralMapPlain(meta){return fail("different exact comma-ok local declaration")}
                    decl[k]=j
                case IRStore:
                    if len(o.Places)!=1{continue};dst,yes:=place(o.Places[0]);if !yes||object(dst.Symbol)!=v{continue}
                    if block.ID!=q.block||stores[k]>=0||j<=decl[k]||decl[k]<0||o.Span!=assignment||!slot(o.Places[0],v,lhs[k])||len(o.Inputs)!=1||o.Inputs[0]!=op.Results[k]||
                        len(o.Results)!=0||o.Type!=0||!typedIRSelectedLiteralMapPlain(o){return fail("different exact ordered comma-ok result local store")}
                    stores[k]=j
                }
            }
        }}
        if decl[0]<=q.index||decl[1]<=decl[0]||stores[0]<=decl[1]||stores[1]<=stores[0]||uses[op.Results[0]]!=1||uses[op.Results[1]]!=1{return fail("different complete ordered comma-ok declarations/stores and sole result consumers")}
        // Each actual lexical use of both result variables must load
        // its canonical local after the two stores on every reached
        // path. A type-correct hoist or alternate local cannot pass.
        wantedUses:=map[IRSpan]*types.Var{}
        for id:=range ids{if v,ok:=root.owner.Info.Uses[id].(*types.Var);ok&&(v==m.element||v==m.status){
            s:=p.SpanNode(id);if s.File!=f.File||s.Start<assignment.End||wantedUses[s]!=nil||len(wantedUses)>=128{return fail("different bounded exact map-result lexical use roster")}
            wantedUses[s]=v
        }}
        observed:=map[IRSpan]bool{}
        for _,block:=range f.Blocks[1:]{for j,o:=range block.Instrs{
            if o.Op!=IRLoad||len(o.Places)!=1{continue}
            pl,ok:=place(o.Places[0]);if !ok||pl.Kind!=IRPlaceSymbol{continue}
            v,ok:=object(pl.Symbol).(*types.Var);if !ok||(v!=m.element&&v!=m.status){continue}
            if wantedUses[o.Span]!=v||observed[o.Span]||!slot(o.Places[0],v,o.Span)||!typedIRSelectedLiteralMapPlain(o)||len(o.Inputs)!=0||len(o.Results)!=1||!same(vt(o.Results[0]),v.Type())||o.Type!=f.Values[o.Results[0]].Type||
                !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{q.block,stores[1]},typedIRStaticCallablePosition{block.ID,j})||
                !typedIRArchiveRootMapStoresBeforeStatus(q.block,block.ID,q.index,stores[0]+1,stores[1]+1,j){return fail("different exact map-result local read after ordered stores")}
            observed[o.Span]=true
        }}
        if len(observed)!=len(wantedUses){return fail("different complete source/physical map-result read roster")}
        used[span]=true
        if err:=budget.spendReceipt(16,"selected lexical checked map lookup");err!=nil{return nil,err}
        result=append(result,typedIRSelectedLiteralMapRow{
            Source:typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End},Assignment:typedIRArchiveLocalIRSpan{Known:true,Start:assignment.Start,End:assignment.End},
            Block:q.block,Instruction:q.index,FieldOrdinal:m.ordinal,CaptureSymbol:canonical[m.capture],KeySymbol:canonical[m.key],MapPlace:pl.ID,MapValue:pl.Base,KeyValue:pl.Index,
            Element:op.Results[0],OK:op.Results[1],ElementSymbol:canonical[m.element],OKSymbol:canonical[m.status],ElementStore:stores[0],OKStore:stores[1]})
    }
    return result,nil
}
