package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// A provisional nested total value method, not a recovery candidate.
// Its actual final physical frame must consume the complete source
// transaction before the nested renderer may invoke it without a catcher.
type typedIRFmtNestedLookupPlan struct{
    decl *ast.FuncDecl
    pkg *Package
    receiver,table,value,ok *types.Var
    tableAssign,lookupAssign *ast.AssignStmt
    literal *ast.CompositeLit
    entries []*ast.KeyValueExpr
    index *ast.IndexExpr
    branch *ast.IfStmt
    success,fallback *ast.ReturnStmt
    call *ast.CallExpr
    format *ast.BasicLit
    text string
    origin *types.Func
}
func typedIRFmtNestedLookupBareDecimal(s string)bool{
    if len(s)>1024{return false}
    count:=0
    for j:=0;j<len(s);j++{
        if s[j]!='%'{continue}
        j++;if j>=len(s){return false}
        if s[j]=='%'{continue}
        if s[j]!='d'{return false}
        count++
    }
    return count==1
}
func typedIRFmtNestedLookupSource(p *IRProgram,q *typedIRInterfacePlanner,actual *typedIRDynamicType,m *typedIRMethodBinding)*typedIRFmtNestedLookupPlan{
    if p==nil||q==nil||q.program!=p||actual==nil||m==nil{return nil}
    decl,pkg,ok:=typedIRFmtRecoveryDecl(p,actual,m,true)
    if !ok||decl==nil||pkg==nil||pkg.Info==nil||len(decl.Body.List)!=3{return nil}
    named,ok:=types.Unalias(actual.Go).(*types.Named)
    if !ok||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0{return nil}
    basic,ok:=named.Underlying().(*types.Basic)
    if !ok||basic.Kind()==types.Uintptr||basic.Info()&types.IsInteger==0{return nil}
    sig,ok:=m.Method.Type().(*types.Signature)
    if !ok||sig.Recv()==nil{return nil}
    s:=&typedIRFmtNestedLookupPlan{decl:decl,pkg:pkg,receiver:sig.Recv()}
    info:=pkg.Info
    def:=func(e ast.Expr)*types.Var{
        id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil}
        v,_:=info.Defs[id].(*types.Var)
        if v==nil||v.Pkg()!=pkg.Type||v.Parent()==pkg.Type.Scope()||v.IsField(){return nil}
        return v
    }
    use:=func(e ast.Expr,v *types.Var)bool{
        id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&v!=nil&&info.Uses[id]==v
    }
    s.tableAssign,ok=decl.Body.List[0].(*ast.AssignStmt)
    if !ok||s.tableAssign.Tok!=token.DEFINE||len(s.tableAssign.Lhs)!=1||len(s.tableAssign.Rhs)!=1{return nil}
    s.table=def(s.tableAssign.Lhs[0]);if s.table==nil{return nil}
    mt,ok:=types.Unalias(s.table.Type()).(*types.Map)
    if !ok||!types.Identical(mt.Key(),named)||!types.Identical(mt.Elem(),types.Typ[types.String]){return nil}
    s.literal,ok=ast.Unparen(s.tableAssign.Rhs[0]).(*ast.CompositeLit)
    if !ok||!types.Identical(info.TypeOf(s.literal),s.table.Type())||len(s.literal.Elts)==0||len(s.literal.Elts)>32{return nil}
    for _,el:=range s.literal.Elts{
        entry,ok:=el.(*ast.KeyValueExpr)
        if !ok{return nil}
        kt,vt:=info.Types[ast.Unparen(entry.Key)],info.Types[ast.Unparen(entry.Value)]
        if kt.Type==nil||vt.Type==nil||kt.Value==nil||vt.Value==nil||
            kt.Value.Kind()!=constant.Int||vt.Value.Kind()!=constant.String||
            !types.AssignableTo(kt.Type,mt.Key())||!types.AssignableTo(vt.Type,mt.Elem()){return nil}
        s.entries=append(s.entries,entry)
    }
    s.branch,ok=decl.Body.List[1].(*ast.IfStmt)
    if !ok||s.branch.Else!=nil||s.branch.Body==nil||len(s.branch.Body.List)!=1{return nil}
    s.lookupAssign,ok=s.branch.Init.(*ast.AssignStmt)
    if !ok||s.lookupAssign.Tok!=token.DEFINE||len(s.lookupAssign.Lhs)!=2||len(s.lookupAssign.Rhs)!=1{return nil}
    s.value,s.ok=def(s.lookupAssign.Lhs[0]),def(s.lookupAssign.Lhs[1])
    if s.value==nil||s.ok==nil||s.table==s.value||s.table==s.ok||s.value==s.ok||
        s.receiver==s.table||s.receiver==s.value||s.receiver==s.ok||
        !types.Identical(s.value.Type(),types.Typ[types.String])||
        !types.Identical(s.ok.Type(),types.Typ[types.Bool])||!use(s.branch.Cond,s.ok){return nil}
    s.index,ok=ast.Unparen(s.lookupAssign.Rhs[0]).(*ast.IndexExpr)
    if !ok||!use(s.index.X,s.table)||!use(s.index.Index,s.receiver){return nil}
    tv:=info.Types[s.index];tuple,ok:=tv.Type.(*types.Tuple)
    if !ok||!tv.HasOk()||tuple.Len()!=2||!types.Identical(tuple.At(0).Type(),s.value.Type())||
        !types.Identical(tuple.At(1).Type(),s.ok.Type()){return nil}
    s.success,ok=s.branch.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(s.success.Results)!=1||!use(s.success.Results[0],s.value){return nil}
    s.fallback,ok=decl.Body.List[2].(*ast.ReturnStmt)
    if !ok||len(s.fallback.Results)!=1{return nil}
    s.call,ok=ast.Unparen(s.fallback.Results[0]).(*ast.CallExpr)
    if !ok||s.call.Ellipsis.IsValid()||len(s.call.Args)!=2||!use(s.call.Args[1],s.receiver)||
        !types.Identical(info.TypeOf(s.call),types.Typ[types.String]){return nil}
    sel,ok:=ast.Unparen(s.call.Fun).(*ast.SelectorExpr)
    if !ok||info.Selections[sel]!=nil{return nil}
    s.origin,ok=info.Uses[sel.Sel].(*types.Func)
    if !ok||s.origin.Pkg()==nil||s.origin.Origin()!=s.origin{return nil}
    imported,err:=q.actualStockPackage("fmt")
    if err!=nil||imported==nil||s.origin.Pkg()!=imported||imported.Scope().Lookup("Sprintf")!=s.origin{return nil}
    directImport:=false
    for _,im:=range pkg.Type.Imports(){if im==imported{directImport=true}}
    if !directImport{return nil}
    fmtSig,_:=s.origin.Type().(*types.Signature)
    if !irStdSignature(fmtSig,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{types.Typ[types.String]}){return nil}
    s.format,ok=ast.Unparen(s.call.Args[0]).(*ast.BasicLit)
    if !ok{return nil}
    ft:=info.Types[s.format]
    if ft.Value==nil||ft.Value.Kind()!=constant.String{return nil}
    s.text=constant.StringVal(ft.Value)
    if !typedIRFmtNestedLookupBareDecimal(s.text){return nil}
    // The checked grammar has exactly these four variables and no unknown
    // effects. Count every occurrence, including within source constants:
    // constant subexpressions may not borrow another lexical variable.
    expected:=map[*types.Var]int{s.receiver:2,s.table:1,s.value:1,s.ok:1}
    used:=map[*types.Var]int{}
    nodes:=0;valid:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||!valid{return false}
        nodes++;if nodes>512{valid=false;return false}
        if id,ok:=n.(*ast.Ident);ok{
            if v,ok:=info.Uses[id].(*types.Var);ok{if expected[v]==0{valid=false;return false};used[v]++}
        }
        return true
    })
    if !valid{return nil}
    for v,n:=range expected{if used[v]!=n{return nil}}
    return s
}
func typedIRFmtNestedLookupPhysical(p *IRProgram,q *typedIRInterfacePlanner,actual *typedIRDynamicType,m *typedIRMethodBinding,f *IRFunction)bool{
    s:=typedIRFmtNestedLookupSource(p,q,actual,m)
    if s==nil||f==nil||f.Decl!=s.decl||f.Body!=s.decl.Body||p.SourcePackage(f.Package)!=s.pkg||
        q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
        q.stock==nil||!q.stock.matches(p,q)||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
        f.Instance==0||p.Function(f.Symbol)!=f||q.methodSymbols[m.Selection]!=f.Symbol||
        q.familyBindings.functions[f.Instance]!=f.Symbol||f.Receiver==0||len(f.Params)!=0||len(f.Results)!=1||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||
        f.localResource!=nil||f.RangeDeferOwner!=0||len(f.Locals)!=3||
        f.Entry!=1||len(f.Blocks)!=5||len(f.Values)>256||len(f.Places)>256{return false}
    sig,_:=m.Method.Type().(*types.Signature)
    b:=q.familyBindings
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.Origin!=m.Method||inst.Decl!=s.decl||inst.Package!=s.pkg||inst.External||inst.InitOwner||
        inst.Manual!=nil||inst.LocalResource!=nil||len(inst.Args)!=0||!types.Identical(inst.Signature,sig)||
        f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,sig){return false}
    sym:=p.Symbols[f.Symbol]
    if sym.ID!=f.Symbol||sym.Object!=m.Method||sym.Kind!=IRSymbolFunc||sym.Package!=f.Package||sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,sig){return false}
    for _,id:=range p.Packages[f.Package].InitFuncs{if id==f.Symbol{return false}}
    c:=&typedIRFmtRecoveryControl{p:p,f:f,pkg:s.pkg,b:b,nextBlock:2,
        entered:map[IRBlockID]bool{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},
        temporaryTargets:map[IRSymbolID]IRPlaceID{},locals:map[IRSymbolID]bool{}}
    for _,id:=range f.Locals{if id==0||c.locals[id]{return false};c.locals[id]=true}
    rs,table,sv,okslot:=c.slot(s.receiver),c.slot(s.table),c.slot(s.value),c.slot(s.ok)
    if rs!=f.Receiver||table==0||sv==0||okslot==0||!c.locals[table]||!c.locals[sv]||!c.locals[okslot]||
        table==sv||table==okslot||sv==okslot||c.locals[rs]||!c.symbol(f.Results[0],types.Typ[types.String])||
        b.locals[f.Instance][sig.Results().At(0)]!=f.Results[0]||
        p.Symbols[f.Results[0]].Object!=sig.Results().At(0)||c.locals[f.Results[0]]||!c.enter(1){return false}
    mt:=types.Unalias(s.table.Type()).(*types.Map)
    inputs:=make([]IRValueID,0,len(s.entries)*2)
    for _,entry:=range s.entries{
        key,ok:=c.expr(entry.Key);if !ok{return false}
        key,ok=c.coerce(entry.Key,key,mt.Key());if !ok{return false}
        val,ok:=c.expr(entry.Value);if !ok{return false}
        val,ok=c.coerce(entry.Value,val,mt.Elem());if !ok{return false}
        inputs=append(inputs,key,val)
    }
    composite,_,ok:=c.next(s.literal,IRComposite)
    if !ok||composite.Token!=0{return false}
    tableValue,ok:=c.ordinaryValue(composite,s.table.Type(),inputs)
    if !ok||!c.declare(s.tableAssign,table,s.table.Type())||
        !c.store(s.tableAssign,s.tableAssign.Lhs[0],table,tableValue){return false}
    base,ok:=c.identifier(ast.Unparen(s.index.X).(*ast.Ident));if !ok{return false}
    key,ok:=c.identifier(ast.Unparen(s.index.Index).(*ast.Ident));if !ok{return false}
    lookup,_,ok:=c.next(s.index,IRMapLookup)
    if !ok||lookup.Type!=0||lookup.Symbol!=0||lookup.Token!=0||lookup.Constant!=nil||
        len(lookup.Inputs)!=0||len(lookup.Results)!=2||len(lookup.Places)!=1{return false}
    pid:=lookup.Places[0]
    if pid==0||int(pid)>=len(f.Places)||c.places[pid]{return false}
    pl:=f.Places[pid]
    if pl.ID!=pid||pl.Kind!=IRPlaceIndex||pl.Symbol!=0||pl.Parent!=0||len(pl.Field)!=0||
        pl.Base!=base||pl.Index!=key||pl.Span!=p.SpanNode(s.index)||c.goType(pl.Type)==nil||
        !types.Identical(c.goType(pl.Type),s.value.Type()){return false}
    c.places[pid]=true
    for j,want:=range []types.Type{s.value.Type(),s.ok.Type()}{
        id:=lookup.Results[j]
        if id==0||int(id)>=len(f.Values)||c.values[id]||c.valueType(id)==nil||
            !types.Identical(c.valueType(id),want)||f.Values[id].Span!=lookup.Span{return false}
        c.values[id]=true
    }
    if !c.declare(s.lookupAssign,sv,s.value.Type())||!c.declare(s.lookupAssign,okslot,s.ok.Type())||
        !c.store(s.lookupAssign,s.lookupAssign.Lhs[0],sv,lookup.Results[0])||
        !c.store(s.lookupAssign,s.lookupAssign.Lhs[1],okslot,lookup.Results[1]){return false}
    cond,ok:=c.identifier(ast.Unparen(s.branch.Cond).(*ast.Ident));if !ok{return false}
    yes,no,done:=c.alloc(),c.alloc(),c.alloc()
    if yes==0||no==0||done==0||!c.term(s.branch,IRBranch,[]IRValueID{cond},[]IRBlockID{yes,no})||
        !c.enter(yes){return false}
    found,ok:=c.identifier(ast.Unparen(s.success.Results[0]).(*ast.Ident))
    if !ok||!c.term(s.success,IRReturn,[]IRValueID{found},nil)||!c.enter(no)||
        !c.term(s.branch,IRJump,nil,[]IRBlockID{done})||!c.enter(done){return false}

    // The fallback has the existing ordinary direct formatter lowering:
    // literal, exact receiver load, contextual box, one-element pack,
    // canonical direct call. A separate exact row check is necessary for
    // the nonzero instance and pack metadata; do not weaken c.next.
    fmtValue,ok:=c.expr(s.format);if !ok{return false}
    sample,ok:=c.identifier(ast.Unparen(s.call.Args[1]).(*ast.Ident));if !ok{return false}
    fmtValue,ok=c.coerce(s.call,fmtValue,types.Typ[types.String]);if !ok{return false}
    anyType:=types.Universe.Lookup("any").Type()
    box,_,ok:=c.next(s.call,IRBox)
    if !ok||box.Token!=0{return false}
    boxed,ok:=c.ordinaryValue(box,anyType,[]IRValueID{sample})
    if !ok{return false}
    // This is the actual fallback numeric operand, not a synthetic
    // box made merely to authorize the outer aggregate's child.
    if !q.boxed[actual.ID]{return false}
    actualBox,err:=q.Box(s.receiver.Type(),anyType)
    if err!=nil||actualBox==nil||actualBox.Nil||actualBox.Dynamic==nil||actualBox.Dynamic.ID!=actual.ID{return false}
    take:=func()(IRInstr,bool){
        if c.current==0||int(c.current)>=len(f.Blocks)||c.cursor>=len(f.Blocks[c.current].Instrs){return IRInstr{},false}
        row:=f.Blocks[c.current].Instrs[c.cursor];c.cursor++;return row,true
    }
    pack,ok:=take()
    if !ok||len(pack.Results)!=1||
        !reflect.DeepEqual(pack,IRInstr{Op:IRComposite,Type:pack.Type,Span:p.SpanNode(s.call),Inputs:[]IRValueID{boxed},
            Results:pack.Results,CompositeKeys:[][]int{{0}},Index:1}){return false}
    packed,ok:=c.ordinaryValue(pack,types.NewSlice(anyType),[]IRValueID{boxed})
    if !ok{return false}
    call,ok:=take()
    if !ok||len(call.Results)!=1||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||
        p.Symbols[call.Symbol].Object!=s.origin||call.Instance==0||call.Type==0||int(call.Type)>=len(p.Types)||
        !reflect.DeepEqual(call,IRInstr{Op:IRCall,Symbol:call.Symbol,Instance:call.Instance,Type:call.Type,
            Span:p.SpanNode(s.call),Inputs:[]IRValueID{fmtValue,packed},Results:call.Results}){return false}
    ref,ok:=b.Graph.Resolve(f.Instance,s.call.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=s.origin||ref.Instance!=call.Instance||
        b.functions[ref.Instance]!=call.Symbol||ref.Signature==nil||
        !types.Identical(ref.Signature,p.Types[call.Type].Go)||q.stock.checkExternalInstance(call)!=nil{return false}
    plan,err:=q.standardInterfaceCall(call.Symbol)
    if err!=nil||plan==nil||plan.kind!=typedIRStdSprintf||!q.ownsStandardImport(s.pkg.Type,s.origin.Pkg()){return false}
    d,err:=q.nativeFmtDomainCensus(f)
    if err!=nil||d==nil{return false}
    d.plan=plan
    format,err:=d.formatLiteral(fmtValue,map[IRValueID]bool{})
    if err!=nil||format!=s.text{return false}
    vals,err:=d.packedValues(packed)
    if err!=nil||len(vals)!=1||vals[0]!=boxed{return false}
    pieces,err:=parseTypedIRFmtMode(format,1,false)
    saved,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:fmtValue,pack:packed,symbol:call.Symbol}]
    if err!=nil||!ok||!reflect.DeepEqual(pieces,saved){return false}
    count:=0
    for _,piece:=range pieces{
        if piece.index<0{continue}
        if piece.index!=0||piece.spec.verb!='d'||piece.spec.flags!=0||
            piece.spec.width!=-1||piece.spec.precision!=-1{return false}
        spec:=piece.spec;d.spec=&spec
        if d.methodTextFmt()||d.value(boxed)!=nil{return false}
        count++
    }
    result:=call.Results[0]
    if count!=1||result==0||int(result)>=len(f.Values)||c.values[result]||c.valueType(result)==nil||
        !types.Identical(c.valueType(result),types.Typ[types.String])||f.Values[result].Span!=call.Span{return false}
    c.values[result]=true
    return c.term(s.fallback,IRReturn,[]IRValueID{result},nil)&&int(c.nextBlock)==len(f.Blocks)&&
        len(c.entered)==len(f.Blocks)-1&&len(c.values)==len(f.Values)-1&&len(c.places)==len(f.Places)-1
}
