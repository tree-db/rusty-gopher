package compiler

// Additional ordinary positional Reader capability. The existing Reader
// owner and method binder still own the record, source inventory and
// runtime. Nothing here changes the selected source or startup profile.
import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

func typedIRStringReaderAtOrdinary(p *IRProgram) bool {
    return typedIRNativeReturnedOrdinaryProfile(p) && p.Entry!=0 && len(p.TestRoots)==0 &&
        p.pureSDKDiagnostic==nil && p.archiveSource==nil && p.ownedV7==nil
}

// The new receipt admits only these finite checked type shapes. A
// copied typed-nil Go types pointer (including a tuple member) is not
// a legitimate source/IR observation and must not reach Identical.
func typedIRReaderAtTypeOK(t types.Type,depth int) bool {
    if depth>4{return false}
    switch x:=t.(type){
    case *types.Basic:return x!=nil
    case *types.Named:return x!=nil&&x.Obj()!=nil&&typedIRParamLen(x.TypeParams())==0&&x.TypeArgs().Len()==0
    case *types.Pointer:return x!=nil&&typedIRReaderAtTypeOK(x.Elem(),depth+1)
    case *types.Slice:return x!=nil&&typedIRReaderAtTypeOK(x.Elem(),depth+1)
    case *types.Signature:
        if x==nil||typedIRParamLen(x.TypeParams())!=0||typedIRParamLen(x.RecvTypeParams())!=0{return false}
        if x.Recv()!=nil&&!typedIRReaderAtTypeOK(x.Recv().Type(),depth+1){return false}
        for _,tuple:=range []*types.Tuple{x.Params(),x.Results()}{
            for j:=0;j<tuple.Len();j++{
                v:=tuple.At(j)
                if v==nil||!typedIRReaderAtTypeOK(v.Type(),depth+1){return false}
            }
        }
        return true
    default:return false
    }
}
func typedIRReaderAtIdentical(a,b types.Type) bool {
    return typedIRReaderAtTypeOK(a,0)&&typedIRReaderAtTypeOK(b,0)&&types.Identical(a,b)
}

// All new concrete occurrences use the actual current source selector,
// graph Instance and physical occurrence. Do not select by spelling,
// signature alone or an arbitrary external symbol of the same type.
func (q *typedIRInterfacePlanner) checkedStringReaderAtOccurrence(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,m *typedIRStringReaderMethod) error {
    fail:=func()error{return fmt.Errorf("unproved actual ordinary strings.Reader.ReadAt occurrence")}
    if q==nil||!typedIRStringReaderAtOrdinary(q.program)||b==nil||b.Program!=q.program||b.Graph==nil||
        f==nil||f.Instance==0||m==nil||m.owner==nil||m.method==nil||m.sig==nil||
        m.operation!="read_at"||!typedIRReaderAtTypeOK(m.sig,0)||!typedIRReaderAtTypeOK(m.owner.ptr,0)||i.Instance==0||i.Symbol==0||
        i.Op!=IRCall&&i.Op!=IRMethodRef||i.Span.File==0||int(i.Span.File)>=len(q.program.Files)||
        i.Callee!=0||i.Closure!=0||len(i.Places)!=0||i.Spread||i.Ellipsis{return fail()}
    p:=q.program
    if p.Function(f.Symbol)!=f||int(i.Symbol)>=len(p.Symbols)||b.functions[i.Instance]!=i.Symbol{return fail()}
    sym:=p.Symbols[i.Symbol]
    origin,_:=sym.Object.(*types.Func)
    inst:=b.Graph.Instance(i.Instance)
    if origin==nil||origin.Origin()!=m.method.Origin()||sym.ID!=i.Symbol||!sym.External||
        inst==nil||!inst.External||inst.Origin!=m.method.Origin()||!typedIRReaderAtTypeOK(inst.Signature,0)||
        inst.Signature.Recv()==nil||!typedIRReaderAtIdentical(inst.Signature.Recv().Type(),m.owner.ptr)||
        !typedIRReaderAtIdentical(typedIRSignatureWithoutReceiver(inst.Signature),m.sig){return fail()}
    // Only the exact non-promoted pointer route is within this new
    // operation. Existing other Reader methods keep their full gates.
    if i.Receiver!=IRReceiverPointer||i.DeclaringReceiver!=0||len(i.FieldPath)!=0{return fail()}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID{return fail()}
    var sel *ast.SelectorExpr
    var call *ast.CallExpr
    var source *Package
    matches:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        expr,ok:=n.(ast.Expr)
        if !ok||p.SpanNode(expr)!=i.Span{return true}
        var found *ast.SelectorExpr
        var c *ast.CallExpr
        if i.Op==IRCall{
            c,_=expr.(*ast.CallExpr);if c==nil{return true}
            found,_=ast.Unparen(c.Fun).(*ast.SelectorExpr)
        }else{found,_=expr.(*ast.SelectorExpr)}
        if found==nil{return true}
        owner,_:=typedIRMethodSiteSourceOwner(b,f,expr)
        if owner==nil{return true}
        matches++;sel,call,source=found,c,owner
        return true
    })
    if matches!=1||sel==nil||source==nil||source.Info==nil||source!=p.SourcePackage(f.Package){return fail()}
    selection:=source.Info.Selections[sel]
    if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=m.method||
        source.Info.Uses[sel.Sel]!=m.method||sel.Sel.Name!=m.method.Name()||
        !typedIRReaderAtIdentical(selection.Recv(),m.owner.ptr)||len(selection.Index())!=1{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,sel)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.ReceiverMode!=typedIRPointerReceiver||
        ref.Selection!=selection||ref.Origin!=m.method.Origin()||ref.Instance!=i.Instance||
        ref.ReceiverBase!=sel.X||len(ref.ReceiverPath)!=0||
        !typedIRReaderAtIdentical(ref.ReceiverType,m.owner.ptr)||
        !typedIRReaderAtIdentical(ref.DeclaredReceiver,m.owner.ptr)||
        !typedIRReaderAtIdentical(ref.Signature,m.sig){return fail()}
    // Exact direct receiver/current checked operand type. A copied or
    // deleted type receipt is not repaired through the graph cache.
    tv,known:=source.Info.Types[ast.Unparen(sel.X)]
    rv,nonnull:=tv.Type.(*types.Pointer)
    if !known||!nonnull||rv==nil||!tv.IsValue()||!typedIRReaderAtIdentical(rv,m.owner.ptr){return fail()}
    var loc typedIRStaticCallablePosition
    count:=0
    defs:=map[IRValueID]int{}
    positions:=map[IRValueID]typedIRStaticCallablePosition{}
    producers:=map[IRValueID]IRInstr{}
    for j:=1;j<len(f.Blocks);j++{
        block:=f.Blocks[j];if block.ID!=IRBlockID(j){return fail()}
        for k,op:=range block.Instrs{
            pos:=typedIRStaticCallablePosition{block.ID,k}
            if reflect.DeepEqual(op,i){count++;loc=pos}
            for _,id:=range op.Results{defs[id]++;positions[id]=pos;producers[id]=op}
        }
    }
    if count!=1||len(i.Inputs)==0{return fail()}
    first:=i.Inputs[0]
    sample:=producers[first]
    if defs[first]!=1||!typedIRStaticCallableDominates(f,positions[first],loc)||
        !typedIRReaderAtIdentical(typedIRMethodSiteValueType(p,f,first),m.owner.ptr){return fail()}
    span,inner:=p.SpanNode(sel.X),p.SpanNode(ast.Unparen(sel.X))
    // Only an addressable current checked local identifier is admitted.
    // A copied non-addressable receiver with the same span/type does not
    // establish a checked source-to-physical occurrence.
    if !tv.Addressable()||sample.Op!=IRLoad||len(sample.Places)!=1{return fail()}
    id:=sample.Places[0];if id==0||int(id)>=len(f.Places){return fail()}
    place:=f.Places[id]
    if place.ID!=id||(place.Span!=span&&place.Span!=inner)||
        !typedIRReaderAtIdentical(typedIRMethodSiteType(p,place.Type),m.owner.ptr){return fail()}
    ident,_:=ast.Unparen(sel.X).(*ast.Ident)
    if !typedIRReaderAtLocalSample(b,f,source,ident,first,m.owner.ptr,i.Span){return fmt.Errorf("unproved ordinary strings.Reader.ReadAt lexical/occurrence receiver sample")}
    if i.Op==IRMethodRef{
        if len(i.Inputs)!=1||len(i.Results)!=1||defs[i.Results[0]]!=1{return fail()}
    }else{
        if call==nil||len(call.Args)!=2||call.Ellipsis.IsValid()||len(i.Inputs)!=3||
            len(i.Results)!=0&&len(i.Results)!=2{return fail()}
        previous:=positions[first]
        for j,arg:=range call.Args{
            id:=i.Inputs[j+1];v:=producers[id];a:=p.SpanNode(arg);a0:=p.SpanNode(ast.Unparen(arg))
            if defs[id]!=1||!typedIRStaticCallableDominates(f,previous,positions[id])||
                !typedIRStaticCallableDominates(f,positions[id],loc)||
                (v.Span!=a&&v.Span!=a0)||
                !typedIRReaderAtIdentical(typedIRMethodSiteValueType(p,f,id),m.sig.Params().At(j).Type()){return fail()}
            previous=positions[id]
        }
        for j,id:=range i.Results{
            if defs[id]!=1||!typedIRReaderAtIdentical(typedIRMethodSiteValueType(p,f,id),m.sig.Results().At(j).Type()){return fail()}
        }
    }
    return nil
}

// Addressable receiver samples are confined to a current local checked
// identifier, rather than a same-typed copied Place with a reused span.
func typedIRReaderAtLocalSample(b *typedIRInstanceBindings,f *IRFunction,source *Package,ident *ast.Ident,id IRValueID,want types.Type,occurrence IRSpan) bool {
    if b==nil||b.Program==nil||f==nil||source==nil||source.Info==nil||source.Type==nil||
        ident==nil||id==0||int(id)>=len(f.Values){return false}
    p:=b.Program
    obj,_:=source.Info.Uses[ident].(*types.Var)
    if obj==nil||obj.Name()!=ident.Name||obj.Pkg()!=source.Type||!typedIRReaderAtIdentical(obj.Type(),want){return false}
    tv,ok:=source.Info.Types[ident]
    if !ok||!tv.Addressable()||!typedIRReaderAtIdentical(tv.Type,want){return false}
    scope:=source.Type.Scope().Innermost(ident.Pos())
    if scope==nil{return false}
    _,actual:=scope.LookupParent(ident.Name,ident.Pos())
    if actual!=obj{return false}
    // selectedReceiver forms the lexical Place from expr, but the
    // actual sampled Load is emitted at n (selector or whole call).
    // Bind both exact current spans, never substitute one for the other.
    lexical:=p.SpanNode(ident)
    if lexical.File==0||occurrence.File!=lexical.File||occurrence==lexical||
        occurrence.Start>lexical.Start||occurrence.End<lexical.End{return false}
    v:=f.Values[id]
    if v.ID!=id||v.Span!=occurrence||!typedIRReaderAtIdentical(typedIRMethodSiteType(p,v.Type),want){return false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return false}
    sym:=p.Symbols[slot]
    if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||sym.Type!=v.Type{return false}
    count:=0
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
        n:=0;for _,s:=range group{if s==slot{n++}}
        if n>1{return false};count+=n
    }
    if count==0{return false}
    var producer IRInstr
    producers:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,result:=range op.Results{
        if result==id{producer=op;producers++}
    }}}
    if producers!=1||producer.Op!=IRLoad||len(producer.Places)!=1||producer.Places[0]==0||int(producer.Places[0])>=len(f.Places){return false}
    pl:=f.Places[producer.Places[0]]
    return reflect.DeepEqual(pl,IRPlace{ID:producer.Places[0],Kind:IRPlaceSymbol,Symbol:slot,Type:v.Type,Span:lexical})&&
        reflect.DeepEqual(producer,IRInstr{Op:IRLoad,Type:v.Type,Span:occurrence,Places:[]IRPlaceID{pl.ID},Results:[]IRValueID{id}})
}

// Rejoin a direct field receiver on an actual current addressable local
// value of a nongeneric named record. This is the same lexical/occurrence
// split as the identifier receipt, with an independently checked field
// path and exact parent Place. No arbitrary expression, pointer/deref,
// promoted field, global or nonlocal base is admitted here.
func typedIRReaderAtFieldSample(b *typedIRInstanceBindings,f *IRFunction,source *Package,field *ast.SelectorExpr,id IRValueID,want types.Type,occurrence IRSpan) bool {
    if b==nil||b.Program==nil||f==nil||source==nil||source.Info==nil||source.Type==nil||
        field==nil||id==0||int(id)>=len(f.Values){return false}
    p:=b.Program
    ident,_:=ast.Unparen(field.X).(*ast.Ident)
    if ident==nil{return false}
    obj,_:=source.Info.Uses[ident].(*types.Var)
    if obj==nil||obj.Name()!=ident.Name||obj.Pkg()!=source.Type{return false}
    named,_:=obj.Type().(*types.Named)
    if !typedIRReaderAtTypeOK(named,0)||named.Obj().Pkg()!=source.Type{return false}
    baseTV,ok:=source.Info.Types[ident]
    if !ok||!baseTV.Addressable()||!typedIRReaderAtIdentical(baseTV.Type,named){return false}
    scope:=source.Type.Scope().Innermost(ident.Pos())
    if scope==nil{return false}
    _,actual:=scope.LookupParent(ident.Name,ident.Pos())
    if actual!=obj{return false}
    record,_:=named.Underlying().(*types.Struct)
    selected:=source.Info.Selections[field]
    if record==nil||selected==nil||selected.Kind()!=types.FieldVal||selected.Indirect()||
        len(selected.Index())!=1||!typedIRReaderAtIdentical(selected.Recv(),named){return false}
    index:=selected.Index()[0]
    if index<0||index>=record.NumFields(){return false}
    member:=record.Field(index)
    if member==nil||!member.IsField()||member.Embedded()||member.Pkg()!=source.Type||member.Name()!=field.Sel.Name||
        selected.Obj()!=member||source.Info.Uses[field.Sel]!=member||
        !typedIRReaderAtIdentical(member.Type(),want)||!typedIRReaderAtIdentical(selected.Type(),want){return false}
    fieldTV,ok:=source.Info.Types[field]
    if !ok||!fieldTV.Addressable()||!typedIRReaderAtIdentical(fieldTV.Type,want){return false}
    lexical:=p.SpanNode(field)
    baseLexical:=p.SpanNode(ident)
    if lexical.File==0||baseLexical.File!=lexical.File||baseLexical==lexical||
        lexical.Start>baseLexical.Start||lexical.End<baseLexical.End||
        occurrence.File!=lexical.File||occurrence==lexical||
        occurrence.Start>lexical.Start||occurrence.End<lexical.End{return false}
    v:=f.Values[id]
    if v.ID!=id||v.Span!=occurrence||!typedIRReaderAtIdentical(typedIRMethodSiteType(p,v.Type),want){return false}
    var producer IRInstr
    producers:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,result:=range op.Results{
        if result==id{producer=op;producers++}
    }}}
    if producers!=1||producer.Op!=IRLoad||len(producer.Places)!=1||producer.Places[0]==0||int(producer.Places[0])>=len(f.Places){return false}
    pl:=f.Places[producer.Places[0]]
    if pl.Parent==0||int(pl.Parent)>=len(f.Places)||pl.Parent==pl.ID||
        !reflect.DeepEqual(pl,IRPlace{ID:producer.Places[0],Kind:IRPlaceField,Parent:pl.Parent,Type:v.Type,Field:[]int{index},Span:lexical})||
        !reflect.DeepEqual(producer,IRInstr{Op:IRLoad,Type:v.Type,Span:occurrence,Places:[]IRPlaceID{pl.ID},Results:[]IRValueID{id}}){return false}
    parent:=f.Places[pl.Parent]
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols)||!typedIRReaderAtIdentical(typedIRMethodSiteType(p,parent.Type),named){return false}
    sym:=p.Symbols[slot]
    if sym.ID!=slot||sym.Object!=obj||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||sym.Type!=parent.Type{return false}
    // The ordinary value receiver is its own physical formal slot;
    // reuse the existing generic checked-symbol Place proof after
    // the exact current checked type domain and lexical object guards.
    owned:=f.Receiver==slot
    for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{
        n:=0;for _,s:=range group{if s==slot{n++}}
        if n>1{return false};owned=owned||n==1
    }
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{
        for _,s:=range group{if s==slot{return false}}
    }
    if !owned||!typedIRRecursivePromotedSymbolPlace(p,f,source,pl.Parent,ident,named){return false}
    return reflect.DeepEqual(parent,IRPlace{ID:pl.Parent,Kind:IRPlaceSymbol,Type:parent.Type,Symbol:slot,Span:baseLexical})
}

func typedIRReaderAtReceiverSample(b *typedIRInstanceBindings,f *IRFunction,source *Package,expr ast.Expr,id IRValueID,want types.Type,occurrence IRSpan) bool {
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident:return typedIRReaderAtLocalSample(b,f,source,x,id,want,occurrence)
    case *ast.SelectorExpr:return typedIRReaderAtFieldSample(b,f,source,x,id,want,occurrence)
    default:return false
    }
}

// Prevalidate the exact new dynamic source edge and its current local
// sample before entering the shared dynamic-family routine. That older
// routine is unchanged and is safe only on live checked type rows.
// A sole tuple-expanded argument can own the same ordinary interface
// call only when its actual checked direct producer creates both physical
// results in the exact lowered order. The shared invocation proof still
// checks unique definitions and receiver-before-argument/call dominance.
func typedIRReaderAtTupleArgument(b *typedIRInstanceBindings,f *IRFunction,source *Package,call *ast.CallExpr,i IRInstr,sig *types.Signature)bool{
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||source==nil||source.Info==nil||call==nil||len(call.Args)!=1||
        len(i.Inputs)!=3||sig==nil||sig.Params().Len()!=2||call.Ellipsis.IsValid(){return false}
    arg,_:=ast.Unparen(call.Args[0]).(*ast.CallExpr)
    if arg==nil||arg.Ellipsis.IsValid(){return false}
    owner,_:=typedIRMethodSiteSourceOwner(b,f,arg)
    if owner!=source{return false}
    tv,ok:=source.Info.Types[arg]
    tuple,typed:=tv.Type.(*types.Tuple)
    if !ok||!typed||tuple==nil||!tv.IsValue()||tuple.Len()!=2{return false}
    for j:=0;j<2;j++{
        v:=tuple.At(j)
        if v==nil||!typedIRReaderAtIdentical(v.Type(),sig.Params().At(j).Type()){return false}
    }
    ref,ok:=b.Graph.Resolve(f.Instance,arg.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance==0||ref.Origin==nil||
        !typedIRReaderAtTypeOK(ref.Signature,0)||ref.Signature.Recv()!=nil||ref.Signature.Results().Len()!=2{return false}
    target:=b.Graph.Instance(ref.Instance)
    symbol:=b.functions[ref.Instance]
    if target==nil||target.External||target.Origin!=ref.Origin.Origin()||symbol==0||b.Program.Function(symbol)==nil{return false}
    for j:=0;j<2;j++{if !typedIRReaderAtIdentical(ref.Signature.Results().At(j).Type(),tuple.At(j).Type()){return false}}
    count:=0
    for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Op!=IRCall||op.Span!=b.Program.SpanNode(arg){continue}
        if op.Symbol!=symbol||op.Instance!=ref.Instance||op.Callee!=0||op.Ellipsis||
            len(op.Results)!=2||op.Results[0]!=i.Inputs[1]||op.Results[1]!=i.Inputs[2]||
            !typedIRReaderAtIdentical(typedIRMethodSiteType(b.Program,op.Type),ref.Signature){return false}
        count++
    }}
    return count==1
}

func typedIRReaderAtDynamicPrecheck(q *typedIRInterfacePlanner,b *typedIRInstanceBindings,f *IRFunction,i IRInstr,method *types.Func,named *types.Named,sig *types.Signature)(*ast.CallExpr,error){
    fail:=func()(*ast.CallExpr,error){return nil,fmt.Errorf("unproved current ordinary io.ReaderAt dynamic source edge")}
    if q==nil||!typedIRStringReaderAtOrdinary(q.program)||b==nil||b.Program!=q.program||b.Graph==nil||
        q.familyBindings!=b||f==nil||f.Instance==0||method==nil||named==nil||!typedIRReaderAtTypeOK(sig,0)||sig.Params().Len()!=2||sig.Results().Len()!=2||
        i.Op!=IRCallInterface||len(i.Inputs)!=3||(len(i.Results)!=0&&len(i.Results)!=2)||i.Receiver!=IRReceiverInterface||
        i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||i.Span.File==0||int(i.Span.File)>=len(q.program.Files){return fail()}
    p:=q.program
    if p.Function(f.Symbol)!=f||p.Symbols[i.Symbol].ID!=i.Symbol{return fail()}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID{return fail()}
    var call *ast.CallExpr
    var source *Package
    n:=0
    ast.Inspect(file.AST,func(x ast.Node)bool{
        c,ok:=x.(*ast.CallExpr)
        if !ok||p.SpanNode(c)!=i.Span{return true}
        owner,_:=typedIRMethodSiteSourceOwner(b,f,c)
        if owner!=nil{call,source=c,owner;n++}
        return true
    })
    if n!=1||call==nil||source==nil||source.Info==nil||source!=p.SourcePackage(f.Package){return fail()}
    selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if selector==nil||call.Ellipsis.IsValid()||
        (len(call.Args)!=2&&!typedIRReaderAtTupleArgument(b,f,source,call,i,sig)){return fail()}
    selection:=source.Info.Selections[selector]
    if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||
        source.Info.Uses[selector.Sel]!=method||selector.Sel.Name!=method.Name()||
        !typedIRReaderAtIdentical(selection.Recv(),named){return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Origin==nil||ref.Origin.Origin()!=method.Origin()||
        ref.Kind!=typedIRBoundMethod||!ref.DynamicInterface||ref.Instance!=0||ref.Closure!=0||
        ref.Selection!=selection||ref.ReceiverBase!=selector.X||ref.ReceiverMode!=typedIRInterfaceReceiver||
        len(ref.ReceiverPath)!=0||!typedIRReaderAtIdentical(ref.ReceiverType,named)||
        !typedIRReaderAtIdentical(ref.DeclaredReceiver,named)||!typedIRReaderAtIdentical(ref.Signature,sig){return fail()}
    if !typedIRReaderAtReceiverSample(b,f,source,selector.X,i.Inputs[0],named,i.Span){return nil,fmt.Errorf("unproved ordinary io.ReaderAt lexical/occurrence receiver sample")}
    if !typedIRReaderAtIdentical(typedIRMethodSiteType(p,i.Type),sig)||
        !typedIRReaderAtIdentical(typedIRMethodSiteType(p,p.Symbols[i.Symbol].Type),sig){return fail()}
    for j,id:=range i.Inputs[1:]{
        if !typedIRReaderAtIdentical(typedIRMethodSiteValueType(p,f,id),sig.Params().At(j).Type()){return fail()}
    }
    for j,id:=range i.Results{
        if !typedIRReaderAtIdentical(typedIRMethodSiteValueType(p,f,id),sig.Results().At(j).Type()){return fail()}
    }
    bound:=0
    for _,m:=range b.interfaceMethods{
        if m.symbol!=i.Symbol{continue}
        if m.origin!=method||!typedIRReaderAtIdentical(m.receiver,named)||!typedIRReaderAtIdentical(m.signature,sig){return fail()}
        bound++
    }
    if bound!=1{return fail()}
    if typedIRReaderAtDemandedKey(q,i,method,sig)==0{return fail()}
    // Zero physical results are permitted only for the actual standalone
    // call statement. A copied omission from a value-consuming expression
    // cannot become a new io import-owner receipt.
    if len(i.Results)==0 {
        statements:=0
        ast.Inspect(file.AST,func(n ast.Node)bool{
            if stmt,ok:=n.(*ast.ExprStmt);ok&&ast.Unparen(stmt.X)==call{statements++}
            return true
        })
        if statements!=1{return fail()}
    }
    return call,nil
}

// Method identity is the existing structural (name, interned signature)
// key, not exported spelling alone. Validate only its exact current row;
// unrelated same-spelling signatures do not enter this narrow type domain.
func typedIRReaderAtDemandedKey(q *typedIRInterfacePlanner,i IRInstr,method *types.Func,sig *types.Signature) typedIRMethodID {
    if q==nil||q.program==nil||method==nil||!typedIRReaderAtIdentical(typedIRMethodSiteType(q.program,i.Type),sig){return 0}
    identity:=types.Id(method.Pkg(),method.Name())
    key:=typedIRMethodID(0)
    for _,m:=range q.methods{
        if m.IDName!=identity||m.SignatureID!=i.Type{continue}
        if key!=0||m.ID==0||!typedIRReaderAtIdentical(m.Signature,sig){return 0}
        key=m.ID
    }
    if key==0||!q.demanded[key]{return 0}
    return key
}

// Only an unresolved per-package witness may be provisional during the
// ordinary discovery loop. Malformed package/type ownership is still fatal.
type typedIRReaderAtUnprovedImport struct{ refusal error }
func(e *typedIRReaderAtUnprovedImport) Error()string{return e.refusal.Error()}

// A directly imported io.ReaderAt is accepted for an actual reached
// canonical interface invocation, not for an import or type mention.
// Existing Reader, source-order and pinned io inventory gates remain.
func (q *typedIRInterfacePlanner) prepareStockIOReaderAtContract(b *typedIRInstanceBindings) error {
    if q==nil||!typedIRStringReaderAtOrdinary(q.program){return nil}
    p:=q.program
    pkg,err:=q.actualStockPackage("io");if err!=nil||pkg==nil{return err}
    hasDirect:=false
    // This new proof is an import-owner receipt, not a replacement
    // for the existing shared interface dispatcher. Preserve source
    // packages that already have an independently recorded actual io
    // operation (for example the checked canonical EOF load), and
    // snapshot that roster before any new ownership is recorded here.
    priorIO:=map[*types.Package]bool{}
    for _,source:=range p.Packages[1:]{
        if source.Source==nil||source.Source.Type==nil{continue}
        for _,dep:=range source.Source.Type.Imports(){
            if dep==pkg{
                hasDirect=true
                if q.standardUses[source.Source.Type][pkg]{priorIO[source.Source.Type]=true}
                break
            }
        }
    }
    if !hasDirect{return nil}
    if b==nil||b.Program!=p||b.Graph==nil||q.familyBindings!=b{return fmt.Errorf("missing actual ordinary ReaderAt graph")}
    obj,_:=pkg.Scope().Lookup("ReaderAt").(*types.TypeName)
    if obj==nil||obj.Pkg()!=pkg{return fmt.Errorf("different actual canonical io.ReaderAt")}
    named,ok:=obj.Type().(*types.Named)
    if !ok||named==nil||named.Obj()!=obj||typedIRParamLen(named.TypeParams())!=0{return fmt.Errorf("different nominal io.ReaderAt")}
    set:=types.NewMethodSet(named)
    if set.Len()!=1{return fmt.Errorf("different io.ReaderAt method set")}
    method,_:=set.At(0).Obj().(*types.Func)
    sig:=typedIRSignatureWithoutReceiver(set.At(0).Type())
    if method==nil||method.Pkg()!=pkg||method.Name()!="ReadAt"||!typedIRReaderAtTypeOK(sig,0)||
        !irStdSignature(sig,false,[]types.Type{types.NewSlice(types.Typ[types.Uint8]),types.Typ[types.Int64]},
            []types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){
        return fmt.Errorf("different canonical io.ReaderAt signature")
    }
    // Ownership is per importing package, not per candidate call. An
    // embedded, captured or otherwise noncanonical receiver may precede the
    // actual canonical witness in function order. Keep its refusal unless
    // another independently checked occurrence in that same package proves
    // ownership; never substitute a receiver shape for the shared dispatcher.
    verified:=map[*types.Package]bool{}
    firstRefusal:=map[*types.Package]error{}
    refusalOrder:=[]*types.Package{}
    reject:=func(owner *types.Package,err error){
        if firstRefusal[owner]==nil{firstRefusal[owner]=err;refusalOrder=append(refusalOrder,owner)}
    }
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil||priorIO[source.Type]||verified[source.Type]{continue}
        direct:=false
        for _,dep:=range source.Type.Imports(){if dep==pkg{direct=true;break}}
        if !direct{continue}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                if i.Op!=IRCallInterface||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                selected,_:=p.Symbols[i.Symbol].Object.(*types.Func)
                if selected==nil||selected.Origin()!=method.Origin(){continue}
                if verified[source.Type]{continue}
                call,err:=typedIRReaderAtDynamicPrecheck(q,b,f,i,method,named,sig)
                if err!=nil{reject(source.Type,irUnsupported(i.Span,"%s",err));continue}
                key:=typedIRReaderAtDemandedKey(q,i,method,sig)
                if key==0{reject(source.Type,irUnsupported(i.Span,"different actual canonical io.ReaderAt demanded key"));continue}
                proof,err:=typedIRCheckedDynamicFamilyInvocation(q,f,i,key,true)
                if err!=nil{reject(source.Type,irUnsupported(i.Span,"unproved ordinary canonical io.ReaderAt invocation: %s",err));continue}
                if proof==nil||proof.source!=call||proof.method!=key||!typedIRReaderAtIdentical(proof.receiverType,named)||!typedIRReaderAtIdentical(proof.signature,sig){
                    reject(source.Type,irUnsupported(i.Span,"different actual canonical io.ReaderAt invocation"));continue
                }
                verified[source.Type]=true
                if err=q.recordStandardUse(f.Package,p.SymbolID(obj));err!=nil{return err}
            }
        }
    }
    for _,owner:=range refusalOrder{
        if !verified[owner]{return &typedIRReaderAtUnprovedImport{refusal:firstRefusal[owner]}}
    }
    return nil
}
