package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// An independent total callback receipt, not language-panic marker
// authority. One returned scalar expression and an acyclic closure of
// exact local receiverless helper declarations. The initial canonical
// stock leaf is a callback-free integer Sprintf("%d", sample).
type typedIRFmtTotalSourcePlan struct{
    pkg *Package
    root *types.Func
    declarations map[*types.Func]*ast.FuncDecl
    bodies map[*types.Func]*ast.FuncDecl
    active map[*types.Func]bool
    edges map[*types.Func]map[*types.Func]bool
    nodes int
}
func typedIRFmtTotalBasic(t types.Type)*types.Basic{
    if t==nil||!typedIRFmtRecoveryScalar(t){return nil}
    b,_:=types.Unalias(t).Underlying().(*types.Basic)
    return b
}
// Only the value receiver's own flat scalar fields are sampled. Neither
// a promoted field nor an implicit pointer dereference belongs here.
func typedIRFmtTotalRecord(t types.Type)*types.Struct{
    if t==nil{return nil}
    named,ok:=types.Unalias(t).(*types.Named)
    if !ok||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0{return nil}
    record,ok:=named.Underlying().(*types.Struct)
    if !ok||record.NumFields()==0||record.NumFields()>16{return nil}
    for j:=0;j<record.NumFields();j++{
        field:=record.Field(j)
        if field==nil||field.Embedded()||field.Name()=="_"||typedIRFmtTotalBasic(field.Type())==nil{return nil}
    }
    return record
}
func typedIRFmtTotalRecordField(pkg *Package,owner *types.Func,x *ast.SelectorExpr)(*types.Var,*types.Var,int,bool){
    if pkg==nil||pkg.Info==nil||owner==nil||x==nil{return nil,nil,0,false}
    sig,ok:=owner.Type().(*types.Signature)
    if !ok||sig.Recv()==nil{return nil,nil,0,false}
    recv:=sig.Recv();record:=typedIRFmtTotalRecord(recv.Type())
    base,ok:=ast.Unparen(x.X).(*ast.Ident)
    if record==nil||!ok||pkg.Info.Uses[base]!=recv||!types.Identical(pkg.Info.TypeOf(base),recv.Type())||
        !pkg.Info.Types[base].Addressable(){return nil,nil,0,false}
    selected:=pkg.Info.Selections[x]
    if selected==nil||selected.Kind()!=types.FieldVal||selected.Indirect()||len(selected.Index())!=1||
        !types.Identical(selected.Recv(),recv.Type()){return nil,nil,0,false}
    ordinal:=selected.Index()[0]
    if ordinal<0||ordinal>=record.NumFields(){return nil,nil,0,false}
    field:=record.Field(ordinal)
    if selected.Obj()!=field||pkg.Info.Uses[x.Sel]!=field||!types.Identical(pkg.Info.TypeOf(x),field.Type()){return nil,nil,0,false}
    return recv,field,ordinal,true
}
func typedIRFmtTotalAssignable(t,want types.Type,c constant.Value)bool{
    return typedIRFmtTotalBasic(t)!=nil&&typedIRFmtTotalBasic(want)!=nil&&
        (types.Identical(t,want)||c!=nil&&types.AssignableTo(t,want))
}
func typedIRFmtTotalConversion(from,to types.Type)bool{
    a,b:=typedIRFmtTotalBasic(from),typedIRFmtTotalBasic(to)
    if a==nil||b==nil{return false}
    for _,kind:=range []types.BasicInfo{types.IsInteger,types.IsString,types.IsBoolean}{
        if a.Info()&kind!=0&&b.Info()&kind!=0{return true}
    }
    return false
}
func typedIRFmtTotalBinary(op token.Token,a,b,result types.Type)bool{
    x,y,z:=typedIRFmtTotalBasic(a),typedIRFmtTotalBasic(b),typedIRFmtTotalBasic(result)
    if x==nil||y==nil||z==nil{return false}
    if op==token.ADD&&x.Info()&types.IsString!=0&&y.Info()&types.IsString!=0&&z.Info()&types.IsString!=0{return true}
    if x.Info()&types.IsInteger==0||y.Info()&types.IsInteger==0||z.Info()&types.IsInteger==0{return false}
    switch op{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT:return true}
    return false
}
func typedIRFmtTotalUnary(op token.Token,t,result types.Type)bool{
    x,y:=typedIRFmtTotalBasic(t),typedIRFmtTotalBasic(result)
    if x==nil||y==nil{return false}
    if op==token.NOT{return x.Info()&types.IsBoolean!=0&&y.Info()&types.IsBoolean!=0}
    return (op==token.ADD||op==token.SUB||op==token.XOR)&&x.Info()&types.IsInteger!=0&&y.Info()&types.IsInteger!=0
}
func typedIRFmtTotalDirectObject(pkg *Package,call *ast.CallExpr)*types.Func{
    if pkg==nil||pkg.Info==nil||call==nil||call.Ellipsis.IsValid(){return nil}
    switch x:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:
        f,_:=pkg.Info.Uses[x].(*types.Func);return f
    case *ast.SelectorExpr:
        id,ok:=ast.Unparen(x.X).(*ast.Ident)
        if !ok||pkg.Info.Selections[x]!=nil{return nil}
        owner,_:=pkg.Info.Uses[id].(*types.PkgName)
        f,_:=pkg.Info.Uses[x.Sel].(*types.Func)
        if owner==nil||f==nil||owner.Imported()!=f.Pkg(){return nil}
        return f
    }
    return nil
}
func typedIRFmtTotalSprintfSource(pkg *Package,call *ast.CallExpr,fn *types.Func)bool{
    if pkg==nil||pkg.Type==nil||call==nil||fn==nil||fn.Origin()!=fn||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"||fn.Name()!="Sprintf"||
        fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup("Sprintf")!=fn||len(call.Args)<2||len(call.Args)>9{return false}
    imported:=false
    for _,dep:=range pkg.Type.Imports(){if dep==fn.Pkg(){imported=true}}
    if !imported{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||!sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=2||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
        !types.Identical(sig.Params().At(1).Type(),types.NewSlice(types.Universe.Lookup("any").Type()))||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return false}
    lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
    if !ok||lit.Kind!=token.STRING{return false}
    tv:=pkg.Info.Types[lit]
    if tv.Value==nil||tv.Value.Kind()!=constant.String{return false}
    format:=constant.StringVal(tv.Value)
    if len(format)>4096{return false}
    pieces,err:=parseTypedIRFmtMode(format,len(call.Args)-1,false)
    if err!=nil{return false}
    cursor:=0
    for _,piece:=range pieces{
        if piece.index<0{continue}
        if piece.index!=cursor||cursor>=len(call.Args)-1||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
        sampleType:=pkg.Info.TypeOf(call.Args[cursor+1])
        if sampleType==nil{return false}
        actual,ok:=types.Unalias(sampleType).(*types.Basic)
        if !ok||actual.Info()&types.IsUntyped!=0{return false}
        if actual.Info()&types.IsString!=0{
            if piece.spec.verb!='v'&&piece.spec.verb!='s'{return false}
        }else if actual.Info()&types.IsInteger!=0{
            if piece.spec.verb!='v'&&piece.spec.verb!='d'{return false}
        }else{return false}
        cursor++
    }
    return cursor==len(call.Args)-1
}
func typedIRFmtTotalSource(decl *ast.FuncDecl,pkg *Package)*typedIRFmtTotalSourcePlan{
    s:=typedIRFmtTotalSourceTree(decl,pkg)
    if s==nil{return nil}
    if _,ok:=s.longestCallPath();!ok{return nil}
    return s
}
func typedIRFmtTotalSourceTree(decl *ast.FuncDecl,pkg *Package)*typedIRFmtTotalSourcePlan{
    if decl==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil}
    root,_:=pkg.Info.Defs[decl.Name].(*types.Func)
    if root==nil{return nil}
    s:=&typedIRFmtTotalSourcePlan{pkg:pkg,root:root,declarations:map[*types.Func]*ast.FuncDecl{},bodies:map[*types.Func]*ast.FuncDecl{},active:map[*types.Func]bool{},edges:map[*types.Func]map[*types.Func]bool{}}
    for _,file:=range pkg.Files{for _,node:=range file.Decls{
        f,ok:=node.(*ast.FuncDecl)
        if !ok{continue}
        obj,_:=pkg.Info.Defs[f.Name].(*types.Func)
        if obj==nil{continue};if s.declarations[obj]!=nil{return nil}
        s.declarations[obj]=f
    }}
    if s.declarations[root]!=decl||!s.body(root){return nil}
    sig:=root.Type().(*types.Signature)
    if len(s.bodies)<2&&typedIRFmtTotalRecord(sig.Recv().Type())==nil{return nil}
    return s
}
// The checked helper DAG and per-body expression trees have distinct
// resource bounds. A previously checked shared helper contributes its
// entire longest suffix at every caller, independent of traversal order.
func(s *typedIRFmtTotalSourcePlan) longestCallPath()(int,bool){
    if s==nil||s.root==nil||s.bodies[s.root]==nil{return 0,false}
    active:=map[*types.Func]bool{}
    memo:=map[*types.Func]int{}
    var visit func(*types.Func)(int,bool)
    visit=func(fn *types.Func)(int,bool){
        if fn==nil||s.bodies[fn]==nil||active[fn]{return 0,false}
        if depth,ok:=memo[fn];ok{return depth,true}
        active[fn]=true
        longest:=0
        for callee:=range s.edges[fn]{
            depth,ok:=visit(callee);if !ok{return 0,false}
            if depth+1>longest{longest=depth+1}
        }
        delete(active,fn);memo[fn]=longest
        return longest,true
    }
    depth,ok:=visit(s.root)
    return depth,ok&&len(memo)==len(s.bodies)&&depth<=12
}
func(s *typedIRFmtTotalSourcePlan) body(fn *types.Func)bool{
    if fn==nil||s.active[fn]||fn.Origin()!=fn||fn.Pkg()!=s.pkg.Type{return false}
    if s.bodies[fn]!=nil{return true}
    if len(s.bodies)+len(s.active)>=16{return false}
    decl:=s.declarations[fn]
    sig,ok:=fn.Type().(*types.Signature)
    if decl==nil||decl.Body==nil||len(decl.Body.List)!=1||!ok||sig.Variadic()||
        sig.TypeParams().Len()!=0||sig.RecvTypeParams().Len()!=0||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""||typedIRFmtTotalBasic(sig.Results().At(0).Type())==nil||sig.Params().Len()>8{return false}
    formals:=map[*types.Var]bool{}
    if fn==s.root{
        if sig.Recv()==nil||sig.Params().Len()!=0||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return false}
        named,ok:=types.Unalias(sig.Recv().Type()).(*types.Named)
        if !ok||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0||(typedIRFmtTotalBasic(named)==nil&&typedIRFmtTotalRecord(named)==nil){return false}
        formals[sig.Recv()]=true
    }else if sig.Recv()!=nil||fn.Parent()!=s.pkg.Type.Scope()||s.pkg.Type.Scope().Lookup(fn.Name())!=fn{return false}
    for j:=0;j<sig.Params().Len();j++{
        v:=sig.Params().At(j)
        if v.Name()==""||v.Name()=="_"||typedIRFmtTotalBasic(v.Type())==nil{return false}
        formals[v]=true
    }
    ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    s.active[fn]=true
    good:=s.expr(fn,ret.Results[0],sig.Results().At(0).Type(),formals,0)
    delete(s.active,fn)
    if !good{return false}
    s.bodies[fn]=decl
    return true
}
func(s *typedIRFmtTotalSourcePlan) expr(owner *types.Func,expr ast.Expr,want types.Type,formals map[*types.Var]bool,depth int)bool{
    s.nodes++;if s.nodes>256||expr==nil||depth>32{return false}
    expr=ast.Unparen(expr);tv,ok:=s.pkg.Info.Types[expr]
    if !ok||!typedIRFmtTotalAssignable(tv.Type,want,tv.Value){return false}
    if tv.Value!=nil{return true} // actual checker-constant, no operands evaluated
    switch x:=expr.(type){
    case *ast.Ident:
        obj,_:=s.pkg.Info.Uses[x].(*types.Var);return obj!=nil&&formals[obj]
    case *ast.SelectorExpr:
        recv,_,_,ok:=typedIRFmtTotalRecordField(s.pkg,owner,x)
        return owner==s.root&&ok&&formals[recv]
    case *ast.BinaryExpr:
        a,b:=s.pkg.Info.TypeOf(x.X),s.pkg.Info.TypeOf(x.Y)
        if !typedIRFmtTotalBinary(x.Op,a,b,tv.Type){return false}
        return s.expr(owner,x.X,a,formals,depth+1)&&s.expr(owner,x.Y,b,formals,depth+1)
    case *ast.UnaryExpr:
        t:=s.pkg.Info.TypeOf(x.X)
        return typedIRFmtTotalUnary(x.Op,t,tv.Type)&&s.expr(owner,x.X,t,formals,depth+1)
    case *ast.CallExpr:
        if x.Ellipsis.IsValid(){return false}
        if s.pkg.Info.Types[x.Fun].IsType(){
            if len(x.Args)!=1{return false};from:=s.pkg.Info.TypeOf(x.Args[0])
            return typedIRFmtTotalConversion(from,tv.Type)&&s.expr(owner,x.Args[0],from,formals,depth+1)
        }
        obj:=typedIRFmtTotalDirectObject(s.pkg,x)
        if typedIRFmtTotalSprintfSource(s.pkg,x,obj){
            if !s.expr(owner,x.Args[0],types.Typ[types.String],formals,depth+1){return false}
            for _,arg:=range x.Args[1:]{if !s.expr(owner,arg,s.pkg.Info.TypeOf(arg),formals,depth+1){return false}}
            return true
        }
        if obj==nil||obj==s.root||obj.Pkg()!=s.pkg.Type||!s.body(obj){return false}
        if s.edges[owner]==nil{s.edges[owner]=map[*types.Func]bool{}}
        s.edges[owner][obj]=true
        sig:=obj.Type().(*types.Signature)
        if len(x.Args)!=sig.Params().Len()||!types.Identical(tv.Type,sig.Results().At(0).Type()){return false}
        for j,arg:=range x.Args{if !s.expr(owner,arg,sig.Params().At(j).Type(),formals,depth+1){return false}}
        return true
    }
    return false
}

// Each frame has an independently reconstructed source tree and complete
// one-block SSA/place/instruction roster. The cursor commits actual
// source sample/effect order. Checked contextual constant conversion
// may be emitted after a later sample, but must have its own exact
// input/result/span and precede its actual consumer.
type typedIRFmtTotalFrame struct{
    p *IRProgram
    q *typedIRInterfacePlanner
    source *typedIRFmtTotalSourcePlan
    fn *IRFunction
    block *IRBlock
    formals map[*types.Var]IRSymbolID
    defs map[IRValueID]int
    taken map[int]bool
    places map[IRPlaceID]bool
    cursor int
    callees map[*types.Func]*IRFunction
}
func(t *typedIRFmtTotalFrame) value(v IRValueID)types.Type{
    if v==0||int(v)>=len(t.fn.Values){return nil}
    row:=t.fn.Values[v]
    if row.ID!=v||row.Type==0||int(row.Type)>=len(t.p.Types){return nil}
    return t.p.Types[row.Type].Go
}
func(t *typedIRFmtTotalFrame) take(v IRValueID,span IRSpan,want types.Type,limit int)(IRInstr,int,bool){
    j,ok:=t.defs[v]
    if !ok||t.taken[j]||j>=limit||span.File==0||span.End<=span.Start||
        t.value(v)==nil||!types.Identical(t.value(v),want){return IRInstr{},0,false}
    row:=t.fn.Values[v];i:=t.block.Instrs[j]
    if len(i.Results)!=1||i.Results[0]!=v||i.Span!=span||row.Span!=span||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.SelectCases)!=0||i.SelectDefault{return IRInstr{},0,false}
    t.taken[j]=true
    return i,j,true
}
func(t *typedIRFmtTotalFrame) plain(i IRInstr,v IRValueID)bool{
    return i.Symbol==0&&i.Instance==0&&i.Index==0&&len(i.CompositeKeys)==0&&i.Type==t.fn.Values[v].Type
}
func(t *typedIRFmtTotalFrame) commit(j int)bool{
    if j<=t.cursor{return false};t.cursor=j;return true
}
func(t *typedIRFmtTotalFrame) sample(expr ast.Expr,v IRValueID,want types.Type,context ast.Node,limit,depth int)bool{
    if depth>32||expr==nil{return false}
    expr=ast.Unparen(expr);tv,known:=t.source.pkg.Info.Types[expr]
    if !known||!typedIRFmtTotalAssignable(tv.Type,want,tv.Value){return false}
    span:=t.p.SpanNode(expr)
    if !types.Identical(tv.Type,want){
        if tv.Value==nil{return false}
        // Some checked constants are already concretely typed by the
        // lowerer; otherwise authenticate the sole contextual conversion.
        j,ok:=t.defs[v];if !ok{return false}
        current:=t.block.Instrs[j]
        if current.Op!=IRConvert{
            // Actual l.constValue uses the checked source type, so no
            // invented different type can stand in for this conversion.
            return false
        }
        coerceSpan:=span
        if _,binary:=context.(*ast.BinaryExpr);!binary{if context==nil{return false};coerceSpan=t.p.SpanNode(context)}
        if current.Span!=coerceSpan{return false}
        i,j,ok:=t.take(v,coerceSpan,want,limit)
        return ok&&t.plain(i,v)&&i.Op==IRConvert&&i.Token==0&&i.Constant==nil&&len(i.Places)==0&&len(i.Inputs)==1&&
            t.sample(expr,i.Inputs[0],tv.Type,context,j,depth+1)
    }
    i,j,ok:=t.take(v,span,want,limit)
    if !ok{return false}
    if tv.Value!=nil{
        return t.plain(i,v)&&i.Op==IRConst&&i.Token==0&&len(i.Places)==0&&len(i.Inputs)==0&&i.Constant!=nil&&
            i.Constant.Kind()==tv.Value.Kind()&&constant.Compare(i.Constant,token.EQL,tv.Value)&&t.commit(j)
    }
    if i.Constant!=nil{return false}
    switch x:=expr.(type){
    case *ast.Ident:
        obj,_:=t.source.pkg.Info.Uses[x].(*types.Var)
        if obj==nil||t.formals[obj]==0||!t.plain(i,v)||i.Op!=IRLoad||i.Token!=0||len(i.Inputs)!=0||len(i.Places)!=1{return false}
        id:=i.Places[0]
        if id==0||int(id)>=len(t.fn.Places)||t.places[id]{return false}
        pl:=t.fn.Places[id]
        if pl.ID!=id||pl.Kind!=IRPlaceSymbol||pl.Symbol!=t.formals[obj]||pl.Type!=i.Type||pl.Span!=span||
            pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
        t.places[id]=true
        return t.commit(j)
    case *ast.SelectorExpr:
        recv,field,ordinal,ok:=typedIRFmtTotalRecordField(t.source.pkg,t.source.root,x)
        if !ok||!types.Identical(field.Type(),want)||t.formals[recv]==0||!t.plain(i,v)||i.Op!=IRLoad||
            i.Token!=0||len(i.Inputs)!=0||len(i.Places)!=1{return false}
        id:=i.Places[0]
        if id==0||int(id)>=len(t.fn.Places)||t.places[id]{return false}
        pl:=t.fn.Places[id]
        if pl.ID!=id||pl.Kind!=IRPlaceField||pl.Type!=i.Type||pl.Span!=span||pl.Parent==0||
            int(pl.Parent)>=len(t.fn.Places)||pl.Parent==id||t.places[pl.Parent]||pl.Symbol!=0||pl.Base!=0||pl.Index!=0||
            len(pl.Field)!=1||pl.Field[0]!=ordinal{return false}
        parent:=t.fn.Places[pl.Parent]
        if parent.ID!=pl.Parent||parent.Kind!=IRPlaceSymbol||parent.Symbol!=t.formals[recv]||
            parent.Type==0||int(parent.Type)>=len(t.p.Types)||!types.Identical(t.p.Types[parent.Type].Go,recv.Type())||
            parent.Span!=t.p.SpanNode(ast.Unparen(x.X))||parent.Parent!=0||parent.Base!=0||parent.Index!=0||len(parent.Field)!=0{return false}
        t.places[id]=true;t.places[pl.Parent]=true
        return t.commit(j)
    case *ast.BinaryExpr:
        if !t.plain(i,v)||i.Op!=IRBinary||i.Token!=x.Op||len(i.Inputs)!=2||len(i.Places)!=0{return false}
        a,b:=t.source.pkg.Info.TypeOf(x.X),t.source.pkg.Info.TypeOf(x.Y)
        if a==nil||b==nil{return false}
        if irIsUntyped(a)&&!irIsUntyped(b)&&types.AssignableTo(a,b){a=b}else if irIsUntyped(b)&&!irIsUntyped(a)&&types.AssignableTo(b,a){b=a}
        return typedIRFmtTotalBinary(x.Op,a,b,want)&&t.sample(x.X,i.Inputs[0],a,x,j,depth+1)&&
            t.sample(x.Y,i.Inputs[1],b,x,j,depth+1)&&t.commit(j)
    case *ast.UnaryExpr:
        if !t.plain(i,v)||i.Op!=IRUnary||i.Token!=x.Op||len(i.Inputs)!=1||len(i.Places)!=0{return false}
        a:=t.source.pkg.Info.TypeOf(x.X)
        return typedIRFmtTotalUnary(x.Op,a,want)&&t.sample(x.X,i.Inputs[0],a,x,j,depth+1)&&t.commit(j)
    case *ast.CallExpr:
        if t.source.pkg.Info.Types[x.Fun].IsType(){
            if len(x.Args)!=1||!t.plain(i,v)||i.Op!=IRConvert||i.Token!=0||len(i.Inputs)!=1||len(i.Places)!=0{return false}
            a:=t.source.pkg.Info.TypeOf(x.Args[0])
            return typedIRFmtTotalConversion(a,want)&&t.sample(x.Args[0],i.Inputs[0],a,x,j,depth+1)&&t.commit(j)
        }
        return t.call(x,i,j,v,depth)
    }
    return false
}
func(t *typedIRFmtTotalFrame) call(call *ast.CallExpr,i IRInstr,j int,v IRValueID,depth int)bool{
    pkg:=t.source.pkg
    obj:=typedIRFmtTotalDirectObject(pkg,call)
    if obj==nil||i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(t.p.Symbols)||i.Instance==0||
        i.Type==0||int(i.Type)>=len(t.p.Types)||i.Token!=0||i.Index!=0||len(i.Places)!=0||len(i.CompositeKeys)!=0{return false}
    b:=t.q.familyBindings
    ref,ok:=b.Graph.Resolve(t.fn.Instance,call.Fun)
    sig,signature:=obj.Type().(*types.Signature)
    sym:=t.p.Symbols[i.Symbol]
    if !ok||!signature||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance!=i.Instance||
        ref.Signature==nil||!types.Identical(ref.Signature,sig)||!types.Identical(t.p.Types[i.Type].Go,sig)||
        sym.ID!=i.Symbol||sym.Object!=obj||sym.Kind!=IRSymbolFunc||sym.Type==0||int(sym.Type)>=len(t.p.Types)||
        !types.Identical(t.p.Types[sym.Type].Go,sig)||b.functions[i.Instance]!=i.Symbol||
        sig.Results().Len()!=1||!types.Identical(t.value(v),sig.Results().At(0).Type()){return false}
    if typedIRFmtTotalSprintfSource(pkg,call,obj){return t.sprintf(call,obj,i,j,depth)}
    if t.source.bodies[obj]==nil||obj==t.source.root||sym.External||len(i.Inputs)!=len(call.Args)||len(call.Args)!=sig.Params().Len(){return false}
    target:=t.p.Function(i.Symbol)
    if target==nil||target.Instance!=i.Instance||target.Decl!=t.source.bodies[obj]{return false}
    if old:=t.callees[obj];old!=nil&&old!=target{return false}
    t.callees[obj]=target
    for k,arg:=range call.Args{if !t.sample(arg,i.Inputs[k],sig.Params().At(k).Type(),call,j,depth+1){return false}}
    return t.commit(j)
}
func(t *typedIRFmtTotalFrame) sprintf(call *ast.CallExpr,obj *types.Func,i IRInstr,j,depth int)bool{
    p,q,f:=t.p,t.q,t.fn
    imported,err:=q.actualStockPackage("fmt")
    if err!=nil||imported!=obj.Pkg()||!q.ownsStandardImport(t.source.pkg.Type,imported)||!p.Symbols[i.Symbol].External||
        q.stock==nil||q.stock.checkExternalInstance(i)!=nil||len(i.Inputs)!=2{return false}
    plan,err:=q.standardInterfaceCall(i.Symbol)
    if err!=nil||plan==nil||plan.kind!=typedIRStdSprintf{return false}
    proof,err:=q.nativeFmtDomainCensus(f)
    if err!=nil{return false}
    pieces,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
    lit:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
    format:=constant.StringVal(t.source.pkg.Info.Types[lit].Value)
    argc:=len(call.Args)-1
    actual,err:=parseTypedIRFmtMode(format,argc,false)
    values,e:=proof.packedValues(i.Inputs[1])
    if !ok||err!=nil||e!=nil||!reflect.DeepEqual(actual,pieces)||len(values)!=argc{return false}
    if !t.sample(call.Args[0],i.Inputs[0],types.Typ[types.String],call,j,depth+1){return false}
    anyType:=types.Universe.Lookup("any").Type()
    pk,packIndex,ok:=t.take(i.Inputs[1],i.Span,types.NewSlice(anyType),j)
    if !ok||pk.Op!=IRComposite||pk.Symbol!=0||pk.Instance!=0||pk.Token!=0||pk.Constant!=nil||
        pk.Type!=f.Values[i.Inputs[1]].Type||pk.Index!=argc||len(pk.Places)!=0||
        len(pk.Inputs)!=argc||len(pk.CompositeKeys)!=argc||proof.uses[i.Inputs[1]]!=1{return false}
    firstBox,ok:=t.defs[values[0]]
    if !ok||firstBox>=packIndex{return false}
    boxes:=make([]int,argc)
    for k,packed:=range values{
        if pk.Inputs[k]!=packed||!reflect.DeepEqual(pk.CompositeKeys[k],[]int{k}){return false}
        box,boxIndex,ok:=t.take(packed,i.Span,anyType,packIndex)
        if !ok||!t.plain(box,packed)||box.Op!=IRBox||box.Token!=0||box.Constant!=nil||len(box.Places)!=0||len(box.Inputs)!=1||proof.uses[packed]!=1||
            k>0&&boxIndex<=boxes[k-1]{return false}
        sampleType:=t.source.pkg.Info.TypeOf(call.Args[k+1])
        target,err:=q.Box(sampleType,anyType)
        if err!=nil||target.Nil||target.Dynamic==nil||!types.Identical(target.Dynamic.Go,sampleType)||
            !t.sample(call.Args[k+1],box.Inputs[0],sampleType,call,firstBox,depth+1){return false}
        boxes[k]=boxIndex
    }
    for _,boxIndex:=range boxes{if !t.commit(boxIndex){return false}}
    return t.commit(packIndex)&&t.commit(j)
}
func typedIRFmtTotalPhysical(p *IRProgram,q *typedIRInterfacePlanner,root *IRFunction,source *typedIRFmtTotalSourcePlan)bool{
    if p==nil||q==nil||root==nil||source==nil||q.program!=p||q.familyBindings==nil||
        q.familyBindings.Program!=p||q.familyBindings.Graph==nil||q.stock==nil||!q.stock.matches(p,q){return false}
    if _,ok:=source.longestCallPath();!ok{return false}
    b:=q.familyBindings
    proved:=map[*types.Func]*IRFunction{}
    active:=map[*types.Func]bool{}
    var body func(*types.Func,*IRFunction)bool
    body=func(obj *types.Func,f *IRFunction)bool{
        if obj==nil||f==nil||active[obj]{return false}
        if old:=proved[obj];old!=nil{return old==f}
        decl:=source.bodies[obj];sig,ok:=obj.Type().(*types.Signature)
        if !ok||decl==nil||f.Decl!=decl||f.Body!=decl.Body||p.SourcePackage(f.Package)!=source.pkg||
            f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||f.Instance==0||b.functions[f.Instance]!=f.Symbol||
            f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
            len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Locals)!=0||
            len(f.Params)!=sig.Params().Len()||len(f.Results)!=1||f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=1||
            f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,sig){return false}
        inst:=b.Graph.Instance(f.Instance);sym:=p.Symbols[f.Symbol]
        if inst==nil||inst.Origin!=obj||inst.Decl!=decl||inst.Package!=source.pkg||inst.External||inst.InitOwner||
            inst.Manual!=nil||inst.LocalResource!=nil||len(inst.Args)!=0||!types.Identical(inst.Signature,sig)||
            sym.ID!=f.Symbol||sym.Object!=obj||sym.Kind!=IRSymbolFunc||sym.Package!=f.Package||sym.External||
            sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,sig){return false}
        for _,startup:=range p.Packages[f.Package].InitFuncs{if startup==f.Symbol{return false}}
        frame:=&typedIRFmtTotalFrame{p:p,q:q,source:source,fn:f,block:&f.Blocks[1],
            formals:map[*types.Var]IRSymbolID{},defs:map[IRValueID]int{},taken:map[int]bool{},places:map[IRPlaceID]bool{},cursor:-1,
            callees:map[*types.Func]*IRFunction{}}
        owned:=map[IRSymbolID]bool{}
        slot:=func(id IRSymbolID,v *types.Var)bool{
            if id==0||int(id)>=len(p.Symbols)||v==nil||owned[id]||b.locals[f.Instance][v]!=id{return false}
            row:=p.Symbols[id]
            if row.ID!=id||row.Object!=v||row.Kind!=IRSymbolVar||row.Package!=f.Package||row.Global||row.External||
                row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,v.Type()){return false}
            owned[id]=true;return true
        }
        if sig.Recv()!=nil{
            if obj!=source.root||!slot(f.Receiver,sig.Recv()){return false};frame.formals[sig.Recv()]=f.Receiver
        }else if f.Receiver!=0{return false}
        for k,id:=range f.Params{v:=sig.Params().At(k);if !slot(id,v){return false};frame.formals[v]=id}
        if !slot(f.Results[0],sig.Results().At(0)){return false}
        if len(frame.block.Instrs)>256||len(f.Values)>257||len(f.Places)>257{return false}
        for j,i:=range frame.block.Instrs{
            if len(i.Results)!=1{return false};v:=i.Results[0]
            if v==0||int(v)>=len(f.Values){return false}
            if _,seen:=frame.defs[v];seen{return false};frame.defs[v]=j
        }
        if len(frame.defs)!=len(f.Values)-1{return false}
        ret:=decl.Body.List[0].(*ast.ReturnStmt);term:=frame.block.Term
        if term.Kind!=IRReturn||term.UseResultSlots||len(term.Targets)!=0||len(term.Inputs)!=1||term.Span!=p.SpanNode(ret){return false}
        active[obj]=true
        good:=frame.sample(ret.Results[0],term.Inputs[0],sig.Results().At(0).Type(),ret,len(frame.block.Instrs),0)&&
            len(frame.taken)==len(frame.block.Instrs)&&len(frame.places)==len(f.Places)-1
        if good&&len(frame.callees)!=len(source.edges[obj]){good=false}
        if good{for call,target:=range frame.callees{if !source.edges[obj][call]||!body(call,target){good=false;break}}}
        delete(active,obj)
        if !good{return false}
        proved[obj]=f;return true
    }
    return body(source.root,root)&&len(proved)==len(source.bodies)
}
