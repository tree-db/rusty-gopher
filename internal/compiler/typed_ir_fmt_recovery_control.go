package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "slices"
)

// Join the already admitted recovery body to its actual ordinary
// source control. This is a read-only receipt, not a renderer or an
// additional source grammar. Ordinary lowering allocates If and
// short-circuit successor blocks in source evaluation order; each
// actual condition value, ordered edge, arm exit and evaluated scalar
// producer must match its checked source occurrence. No copied IR
// branch can borrow another source arm or another earlier truth value.
type typedIRFmtRecoveryControl struct{
    p *IRProgram
    f *IRFunction
    pkg *Package
    b *typedIRInstanceBindings
    pointer *typedIRFmtPointerFrame
    current IRBlockID
    nextBlock IRBlockID
    cursor int
    entered map[IRBlockID]bool
    values map[IRValueID]bool
    places map[IRPlaceID]bool
    temporaryTargets map[IRSymbolID]IRPlaceID
    locals map[IRSymbolID]bool
    nodes int
}
func typedIRFmtRecoveryControlProof(p *IRProgram,f *IRFunction,pkg *Package,b *typedIRInstanceBindings,pointer *typedIRFmtPointerFrame)bool{
    if p==nil||f==nil||pkg==nil||pkg.Info==nil||b==nil||b.Program!=p||f.Decl==nil||f.Body!=f.Decl.Body||
        f.Entry!=1||len(f.Blocks)<2||len(f.Blocks)>64||len(f.Values)>256||len(f.Places)>256{return false}
    q:=&typedIRFmtRecoveryControl{p:p,f:f,pkg:pkg,b:b,pointer:pointer,nextBlock:2,
        entered:map[IRBlockID]bool{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},temporaryTargets:map[IRSymbolID]IRPlaceID{},locals:map[IRSymbolID]bool{}}
    for _,s:=range f.Locals{if s==0||q.locals[s]{return false};q.locals[s]=true}
    if !q.enter(1)||!q.stmt(f.Body){return false}
    // Ordinary non-void bodies leave only the exact final unchecked
    // continuation as unreachable (including an all-return or panic tail).
    if q.current!=0&&!q.term(f.Decl,IRUnreachable,nil,nil){return false}
    return int(q.nextBlock)==len(f.Blocks)&&len(q.entered)==len(f.Blocks)-1&&
        len(q.values)==len(f.Values)-1&&len(q.places)==len(f.Places)-1
}
func(q *typedIRFmtRecoveryControl) alloc()IRBlockID{
    id:=q.nextBlock
    if id==0||int(id)>=len(q.f.Blocks)||q.f.Blocks[id].ID!=id{return 0}
    q.nextBlock++;return id
}
func(q *typedIRFmtRecoveryControl) enter(id IRBlockID)bool{
    if q.current!=0||id==0||int(id)>=len(q.f.Blocks)||q.f.Blocks[id].ID!=id||q.entered[id]{return false}
    q.current=id;q.cursor=0;q.entered[id]=true;return true
}
func(q *typedIRFmtRecoveryControl) ensure()bool{
    if q.current!=0{return true}
    return q.enter(q.alloc())
}
func(q *typedIRFmtRecoveryControl) term(n ast.Node,kind IRTermKind,inputs []IRValueID,targets []IRBlockID)bool{
    if !q.ensure(){return false}
    block:=q.f.Blocks[q.current];t:=block.Term
    if q.cursor!=len(block.Instrs)||t.Kind!=kind||t.Span!=q.p.SpanNode(n)||
        t.UseResultSlots||!slices.Equal(t.Inputs,inputs)||!slices.Equal(t.Targets,targets){return false}
    q.current=0;q.cursor=0;return true
}
func(q *typedIRFmtRecoveryControl) exit(n ast.Node,to IRBlockID)bool{
    return q.current==0||q.term(n,IRJump,nil,[]IRBlockID{to})
}
func(q *typedIRFmtRecoveryControl) next(n ast.Node,op IROp)(IRInstr,typedIRRecoverSite,bool){
    if !q.ensure(){return IRInstr{},typedIRRecoverSite{},false}
    b:=q.f.Blocks[q.current]
    if q.cursor>=len(b.Instrs){return IRInstr{},typedIRRecoverSite{},false}
    i:=b.Instrs[q.cursor];site:=typedIRRecoverSite{owner:q.f,block:q.current,index:q.cursor}
    if i.Op!=op||i.Span!=q.p.SpanNode(n)||i.Span.File==0||
        i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.Index!=0||i.BoundMask!=0||len(i.CompositeKeys)!=0||
        len(i.SelectCases)!=0||i.SelectDefault{return IRInstr{},typedIRRecoverSite{},false}
    q.cursor++
    return i,site,true
}
func(q *typedIRFmtRecoveryControl) goType(id IRTypeID)types.Type{
    if id==0||int(id)>=len(q.p.Types){return nil};return q.p.Types[id].Go
}
func(q *typedIRFmtRecoveryControl) valueType(id IRValueID)types.Type{
    if id==0||int(id)>=len(q.f.Values)||q.f.Values[id].ID!=id{return nil}
    return q.goType(q.f.Values[id].Type)
}
func(q *typedIRFmtRecoveryControl) result(i IRInstr,want types.Type,inputs []IRValueID)(IRValueID,bool){
    if want==nil||len(i.Results)!=1||!slices.Equal(i.Inputs,inputs){return 0,false}
    v:=i.Results[0]
    if v==0||int(v)>=len(q.f.Values)||q.values[v]||q.valueType(v)==nil||!types.Identical(q.valueType(v),want)||
        q.f.Values[v].Type!=i.Type||q.f.Values[v].Span!=i.Span{return 0,false}
    q.values[v]=true;return v,true
}
func(q *typedIRFmtRecoveryControl) ordinaryValue(i IRInstr,want types.Type,inputs []IRValueID)(IRValueID,bool){
    if i.Symbol!=0||i.Constant!=nil||len(i.Places)!=0{return 0,false}
    return q.result(i,want,inputs)
}
func(q *typedIRFmtRecoveryControl) symbol(id IRSymbolID,want types.Type)bool{
    if id==0||int(id)>=len(q.p.Symbols)||want==nil{return false}
    row:=q.p.Symbols[id]
    return row.ID==id&&row.Kind==IRSymbolVar&&row.Package==q.f.Package&&!row.Global&&!row.External&&
        q.goType(row.Type)!=nil&&types.Identical(q.goType(row.Type),want)
}
func(q *typedIRFmtRecoveryControl) slot(obj *types.Var)IRSymbolID{
    if obj==nil{return 0}
    s:=q.b.locals[q.f.Instance][obj]
    if !q.symbol(s,obj.Type())||q.p.Symbols[s].Object!=obj||s!=q.f.Receiver&&!q.locals[s]{return 0}
    return s
}
func(q *typedIRFmtRecoveryControl) place(id IRPlaceID,slot IRSymbolID,n ast.Node)bool{
    if id==0||int(id)>=len(q.f.Places)||slot==0||int(slot)>=len(q.p.Symbols){return false}
    pl:=q.f.Places[id]
    if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=q.p.Symbols[slot].Type||
        pl.Span!=q.p.SpanNode(n)||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
    if prior,temporary:=q.temporaryTargets[slot];temporary{
        if prior!=0{return prior==id&&q.places[id]}
        if q.places[id]{return false};q.temporaryTargets[slot]=id
    }else if q.places[id]{return false}
    q.places[id]=true;return true
}
func(q *typedIRFmtRecoveryControl) load(n ast.Node,slot IRSymbolID,want types.Type)(IRValueID,bool){
    i,_,ok:=q.next(n,IRLoad)
    if !ok||i.Symbol!=0||i.Token!=0||i.Constant!=nil||len(i.Places)!=1||!q.place(i.Places[0],slot,n){return 0,false}
    return q.result(i,want,nil)
}
func(q *typedIRFmtRecoveryControl) identifier(id *ast.Ident)(IRValueID,bool){
    obj,_:=q.pkg.Info.Uses[id].(*types.Var);slot:=q.slot(obj)
    if slot==0{return 0,false};return q.load(id,slot,obj.Type())
}
func(q *typedIRFmtRecoveryControl) coerce(n ast.Node,v IRValueID,want types.Type)(IRValueID,bool){
    t:=q.valueType(v)
    if t==nil||want==nil{return 0,false}
    if types.Identical(t,want){return v,true}
    if !typedIRFmtRecoveryScalar(t)||!typedIRFmtRecoveryScalar(want)||!types.AssignableTo(t,want){return 0,false}
    i,_,ok:=q.next(n,IRConvert)
    if !ok||i.Token!=0{return 0,false}
    return q.ordinaryValue(i,want,[]IRValueID{v})
}
func(q *typedIRFmtRecoveryControl) store(n,placeNode ast.Node,slot IRSymbolID,v IRValueID)bool{
    i,_,ok:=q.next(n,IRStore)
    return ok&&i.Type==0&&i.Symbol==0&&i.Token==0&&i.Constant==nil&&len(i.Results)==0&&
        slices.Equal(i.Inputs,[]IRValueID{v})&&len(i.Places)==1&&q.place(i.Places[0],slot,placeNode)
}
func(q *typedIRFmtRecoveryControl) declare(n ast.Node,slot IRSymbolID,want types.Type)bool{
    i,_,ok:=q.next(n,IRDeclare)
    return ok&&q.symbol(slot,want)&&q.locals[slot]&&i.Symbol==slot&&i.Type==q.p.Symbols[slot].Type&&
        i.Token==0&&i.Constant==nil&&len(i.Inputs)==0&&len(i.Results)==0&&len(i.Places)==0
}
func(q *typedIRFmtRecoveryControl) projected(x ast.Expr,id *ast.Ident,want types.Type)(IRValueID,bool){
    if q.pointer==nil||id==nil{return 0,false}
    sampled,ok:=q.identifier(id);if !ok{return 0,false}
    i,site,ok:=q.next(x,IRLoad)
    trap,found:=q.pointer.traps[site]
    if !ok||!found||trap.source!=x||trap.ident!=id||trap.pointer!=sampled||
        !trap.current(q.p,q.f,site,i)||i.Symbol!=0||i.Token!=0||i.Constant!=nil{return 0,false}
    // The receiver sample place was consumed by identifier. The exact
    // field/dereference places are private inputs proved by the existing
    // full pointer frame receipt, with their sole physical use counted.
    for _,pl:=range []IRPlaceID{trap.place,trap.deref}{
        if pl==0||!q.pointer.places[pl]{return 0,false}
        if q.places[pl]{return 0,false}
        q.places[pl]=true
        if trap.place==trap.deref{break}
    }
    return q.result(i,want,nil)
}
func(q *typedIRFmtRecoveryControl) isNil(x ast.Expr)bool{
    id,ok:=ast.Unparen(x).(*ast.Ident)
    return ok&&q.pkg.Info.Uses[id]==types.Universe.Lookup("nil")
}
func(q *typedIRFmtRecoveryControl) expr(expr ast.Expr)(IRValueID,bool){
    q.nodes++;if expr==nil||q.nodes>512{return 0,false}
    expr=ast.Unparen(expr);tv,ok:=q.pkg.Info.Types[expr]
    if !ok||tv.Type==nil{return 0,false}
    want:=tv.Type
    if tv.Value!=nil{
        i,_,ok:=q.next(expr,IRConst)
        if !ok||i.Token!=0||i.Symbol!=0||i.Constant==nil||len(i.Places)!=0||
            i.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(i.Constant,token.EQL,tv.Value){return 0,false}
        return q.result(i,want,nil)
    }
    switch x:=expr.(type){
    case *ast.Ident:return q.identifier(x)
    case *ast.StarExpr:
        id,_:=ast.Unparen(x.X).(*ast.Ident);return q.projected(x,id,want)
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(x.X).(*ast.Ident);return q.projected(x,id,want)
    case *ast.UnaryExpr:
        a,ok:=q.expr(x.X);if !ok{return 0,false}
        i,_,ok:=q.next(x,IRUnary)
        if !ok||i.Token!=x.Op||!typedIRFmtRecoverySafeUnary(x.Op){return 0,false}
        return q.ordinaryValue(i,want,[]IRValueID{a})
    case *ast.BinaryExpr:
        if x.Op==token.LAND||x.Op==token.LOR{return q.logical(x,want)}
        if q.isNil(x.X)||q.isNil(x.Y){
            if q.pointer==nil||x.Op!=token.EQL&&x.Op!=token.NEQ{return 0,false}
            other:=x.X;if q.isNil(x.X){other=x.Y}
            id,ok:=ast.Unparen(other).(*ast.Ident);if !ok{return 0,false}
            a,ok:=q.identifier(id);if !ok{return 0,false}
            i,site,ok:=q.next(x,IRIsNil)
            if !ok||!q.pointer.nilChecks[site]||i.Token!=x.Op{return 0,false}
            return q.ordinaryValue(i,want,[]IRValueID{a})
        }
        a,ok:=q.expr(x.X);if !ok{return 0,false}
        b,ok:=q.expr(x.Y);if !ok{return 0,false}
        at,bt:=q.valueType(a),q.valueType(b)
        if at==nil||bt==nil{return 0,false}
        if irIsUntyped(at)&&!irIsUntyped(bt)&&types.AssignableTo(at,bt){
            a,ok=q.coerce(x.X,a,bt);if !ok{return 0,false}
        }else if irIsUntyped(bt)&&!irIsUntyped(at)&&types.AssignableTo(bt,at){
            b,ok=q.coerce(x.Y,b,at);if !ok{return 0,false}
        }
        i,_,ok:=q.next(x,IRBinary)
        if !ok||i.Token!=x.Op||!typedIRFmtRecoverySafeBinary(x.Op){return 0,false}
        return q.ordinaryValue(i,want,[]IRValueID{a,b})
    case *ast.CallExpr:
        if !q.pkg.Info.Types[x.Fun].IsType()||len(x.Args)!=1||x.Ellipsis.IsValid(){return 0,false}
        a,ok:=q.expr(x.Args[0]);if !ok{return 0,false}
        i,_,ok:=q.next(x,IRConvert)
        if !ok||i.Token!=0{return 0,false}
        return q.ordinaryValue(i,want,[]IRValueID{a})
    }
    return 0,false
}
func(q *typedIRFmtRecoveryControl) logical(x *ast.BinaryExpr,want types.Type)(IRValueID,bool){
    left,ok:=q.expr(x.X);if !ok{return 0,false}
    // Authenticate the exact temporary and zero initialization from
    // ordinary shortCircuit, including both explicitly selected stores.
    i,_,ok:=q.next(x,IRDeclare);slot:=i.Symbol
    if !ok||!q.symbol(slot,want)||!q.locals[slot]||q.p.Symbols[slot].Object!=nil||
        q.p.Symbols[slot].Span!=i.Span||i.Type!=q.p.Symbols[slot].Type||i.Token!=0||i.Constant!=nil||
        len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return 0,false}
    z,_,ok:=q.next(x,IRZero);if !ok||z.Token!=0{return 0,false}
    zero,ok:=q.ordinaryValue(z,want,nil);if !ok||!q.store(x,x,slot,zero){return 0,false}
    if _,seen:=q.temporaryTargets[slot];seen{return 0,false}
    // The zero initializer has its own place; skip, RHS and joined
    // load all reuse the distinct actual shortCircuit target place.
    q.temporaryTargets[slot]=0
    rhs,skip,done:=q.alloc(),q.alloc(),q.alloc()
    if rhs==0||skip==0||done==0{return 0,false}
    yes,no:=rhs,skip;if x.Op==token.LOR{yes,no=skip,rhs}
    if !q.term(x,IRBranch,[]IRValueID{left},[]IRBlockID{yes,no})||!q.enter(skip){return 0,false}
    v,ok:=q.coerce(x,left,want)
    if !ok||!q.store(x,x,slot,v)||!q.term(x,IRJump,nil,[]IRBlockID{done})||!q.enter(rhs){return 0,false}
    right,ok:=q.expr(x.Y);if !ok{return 0,false}
    v,ok=q.coerce(x,right,want)
    if !ok||!q.store(x,x,slot,v)||!q.term(x,IRJump,nil,[]IRBlockID{done})||!q.enter(done){return 0,false}
    return q.load(x,slot,want)
}
func(q *typedIRFmtRecoveryControl) stmt(stmt ast.Stmt)bool{
    q.nodes++;if q.nodes>512{return false}
    if stmt==nil{return true}
    switch x:=stmt.(type){
    case *ast.BlockStmt:
        for _,s:=range x.List{if !q.stmt(s){return false}};return true
    case *ast.IfStmt:
        if x.Init!=nil{return false}
        cond,ok:=q.expr(x.Cond);if !ok{return false}
        yes,no,done:=q.alloc(),q.alloc(),q.alloc()
        if yes==0||no==0||done==0||!q.term(x,IRBranch,[]IRValueID{cond},[]IRBlockID{yes,no})||
            !q.enter(yes)||!q.stmt(x.Body)||!q.exit(x,done)||!q.enter(no)||!q.stmt(x.Else)||!q.exit(x,done){return false}
        return q.enter(done)
    case *ast.ReturnStmt:
        if len(x.Results)!=1{return false}
        v,ok:=q.expr(x.Results[0]);if !ok{return false}
        v,ok=q.coerce(x,v,types.Typ[types.String])
        return ok&&q.term(x,IRReturn,[]IRValueID{v},nil)
    case *ast.AssignStmt:
        if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return false}
        id,ok:=ast.Unparen(x.Lhs[0]).(*ast.Ident);if !ok{return false}
        obj,_:=q.pkg.Info.Defs[id].(*types.Var);slot:=q.slot(obj)
        if slot==0||!q.locals[slot]{return false}
        v,ok:=q.expr(x.Rhs[0]);if !ok{return false}
        v,ok=q.coerce(x,v,obj.Type())
        return ok&&q.declare(x,slot,obj.Type())&&q.store(x,id,slot,v)
    case *ast.ExprStmt:
        call,ok:=ast.Unparen(x.X).(*ast.CallExpr)
        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
        v,ok:=q.expr(call.Args[0]);if !ok{return false}
        i,_,ok:=q.next(call,IRCall)
        // Ordinary go/types records a no-result builtin call as an
        // empty tuple; ordinary lowering interns that checked type
        // on the IRCall even though it produces no result values.
        sourceType:=q.pkg.Info.TypeOf(call)
        physicalType:=q.goType(i.Type)
        tuple,isTuple:=physicalType.(*types.Tuple)
        return ok&&i.Symbol!=0&&int(i.Symbol)<len(q.p.Symbols)&&q.p.Symbols[i.Symbol].Object==types.Universe.Lookup("panic")&&
            typedIRRecoverBuiltinSource(q.p,q.f,i,types.Universe.Lookup("panic"))&&isTuple&&tuple.Len()==0&&
            sourceType!=nil&&types.Identical(sourceType,physicalType)&&i.Token==0&&
            i.Constant==nil&&len(i.Results)==0&&len(i.Places)==0&&slices.Equal(i.Inputs,[]IRValueID{v})
    }
    return false
}
