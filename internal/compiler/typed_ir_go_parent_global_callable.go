package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A separate finite parent-sampled callable source family. The initial
// scope owns a single package-global zero-declared callable, one static
// direct entry assignment of the same target, and entry GoStmt reads
// (optionally via an exact
// sole-return direct helper). It does not grant global callable effects
// to the worker or allow an Rc function value to cross that boundary.
type typedIRGoGlobalCallable struct{
    source *Package
    entry *IRFunction
    entryOrigin *types.Func
    global *types.Var
    slot IRSymbolID
    signature *types.Signature
    assignment *ast.AssignStmt
    target *types.Func
    targetExpr ast.Expr
    helper *types.Func
    helperDecl *ast.FuncDecl
    helperReturn *ast.ReturnStmt
    direct map[*ast.CallExpr]*ast.Ident
    returned map[*ast.CallExpr]*ast.CallExpr
}

func typedIRGoGlobalHelper(source *Package,obj *types.Func)(*ast.FuncDecl,*ast.ReturnStmt,*types.Var,bool){
    if source==nil||source.Type==nil||source.Info==nil||obj==nil||obj.Origin()!=obj||
        obj.Pkg()!=source.Type||obj.Parent()!=source.Type.Scope(){return nil,nil,nil,false}
    sig,ok:=obj.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||
        sig.Params().Len()!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""{return nil,nil,nil,false}
    var decl *ast.FuncDecl
    for _,file:=range source.Files{
        if file==nil{return nil,nil,nil,false}
        for _,d:=range file.Decls{
            f,ok:=d.(*ast.FuncDecl);if !ok||f.Name==nil||source.Info.Defs[f.Name]!=obj{continue}
            if decl!=nil{return nil,nil,nil,false};decl=f
        }
    }
    if decl==nil||decl.Recv!=nil||decl.Type==nil||decl.Type.TypeParams!=nil||
        decl.Body==nil||len(decl.Body.List)!=1{return nil,nil,nil,false}
    ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return nil,nil,nil,false}
    id,ok:=ast.Unparen(ret.Results[0]).(*ast.Ident)
    if !ok{return nil,nil,nil,false}
    global,ok:=source.Info.Uses[id].(*types.Var)
    if !ok||global==nil||global.Pkg()!=source.Type||global.Parent()!=source.Type.Scope()||
        !types.Identical(sig.Results().At(0).Type(),global.Type()){return nil,nil,nil,false}
    return decl,ret,global,true
}

func typedIRGoGlobalSource(p *IRProgram,f *IRFunction,call *ast.CallExpr)(*typedIRGoGlobalCallable,bool){
    if p==nil||f==nil||call==nil||call.Ellipsis.IsValid()||p.Entry==0||p.Function(p.Entry)!=f||
        f.Symbol!=p.Entry||f.Instance==0||f.Decl==nil||f.Decl.Name==nil||f.Decl.Recv!=nil||
        f.Body==nil||f.Body!=f.Decl.Body||f.Closure!=0||f.Receiver!=0||f.InitOwner||f.RangeDeferOwner!=0||
        len(p.Packages)!=2||f.Package!=1||!typedIRChannelOrdinaryOwnership(p)||p.ownedV7!=nil{return nil,false}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||!source.Type.Complete()||source.Info==nil||len(source.Type.Imports())!=0||
        f.Symbol==0||int(f.Symbol)>=len(p.Symbols){return nil,false}
    root,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
    if !ok||root==nil||root.Origin()!=root||root.Pkg()!=source.Type||root.Parent()!=source.Type.Scope()||
        source.Info.Defs[f.Decl.Name]!=root{return nil,false}
    g:=&typedIRGoGlobalCallable{source:source,entry:f,entryOrigin:root,
        direct:map[*ast.CallExpr]*ast.Ident{},returned:map[*ast.CallExpr]*ast.CallExpr{}}
    switch actual:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:
        g.global,_=source.Info.Uses[actual].(*types.Var)
    case *ast.CallExpr:
        helper,ok:=ast.Unparen(actual.Fun).(*ast.Ident)
        if !ok||len(actual.Args)!=0||actual.Ellipsis.IsValid(){return nil,false}
        g.helper,_=source.Info.Uses[helper].(*types.Func)
        decl,ret,global,ok:=typedIRGoGlobalHelper(source,g.helper)
        if !ok{return nil,false}
        g.helperDecl,g.helperReturn,g.global=decl,ret,global
    default:return nil,false
    }
    v:=g.global
    if v==nil||v.Pkg()!=source.Type||v.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(v.Name())!=v{return nil,false}
    g.signature,ok=v.Type().(*types.Signature)
    if !ok||g.signature.Recv()!=nil||g.signature.Variadic()||g.signature.TypeParams().Len()!=0{return nil,false}
    g.slot=p.symbolIDs[v]
    if g.slot==0||int(g.slot)>=len(p.Symbols){return nil,false}
    row:=p.Symbols[g.slot]
    if row.ID!=g.slot||row.Kind!=IRSymbolVar||row.Object!=v||!row.Global||row.External||row.Package!=1||!typedIRGoGlobalIdentical(typedIRGoGlobalType(p,row.Type),g.signature){return nil,false}
    count:=0
    for _,id:=range p.Packages[1].Globals{if id==g.slot{count++}}
    if count!=1{return nil,false}

    parentsByFile:=map[*ast.File]map[ast.Node]ast.Node{}
    for _,file:=range source.Files{
        if file==nil{return nil,false}
        id:=p.fileIDs[file]
        if id==0||int(id)>=len(p.Files)||p.Files[id].AST!=file||p.Files[id].Package!=1{return nil,false}
        parentsByFile[file]=parentNodes(file)
    }
    parentsFor:=func(node ast.Node)map[ast.Node]ast.Node{
        var found map[ast.Node]ast.Node
        for file,parents:=range parentsByFile{
            if file.Pos()<=node.Pos()&&node.End()<=file.End(){if found!=nil{return nil};found=parents}
        }
        return found
    }
    climb:=func(parents map[ast.Node]ast.Node,n ast.Node)ast.Node{
        for{par,ok:=parents[n].(*ast.ParenExpr);if !ok{return n};if par.X!=n{return nil};n=par}
    }
    declarations:=0
    for id,obj:=range source.Info.Defs{
        if obj!=v{continue}
        parents:=parentsFor(id);if parents==nil{return nil,false}
        spec,ok:=parents[id].(*ast.ValueSpec)
        if !ok||len(spec.Names)!=1||spec.Names[0]!=id||len(spec.Values)!=0||spec.Type==nil{return nil,false}
        d,ok:=parents[spec].(*ast.GenDecl)
        if !ok||d.Tok!=token.VAR{return nil,false}
        if _,ok:=parents[d].(*ast.File);!ok{return nil,false}
        declarations++
    }
    if declarations!=1{return nil,false}
    helperRead:=0
    for use,obj:=range source.Info.Uses{
        if obj==root{return nil,false} // exact entry cannot re-enter
        if obj!=v{continue}
        parents:=parentsFor(use);if parents==nil{return nil,false}
        n:=climb(parents,use);if n==nil{return nil,false}
        lexical:=typedIRNearestOwner(parents,use)
        switch x:=parents[n].(type){
        case *ast.AssignStmt:
            if g.assignment!=nil||lexical!=f.Decl||parents[x]!=f.Body||x.Tok!=token.ASSIGN||
                len(x.Lhs)!=1||x.Lhs[0]!=n||len(x.Rhs)!=1{return nil,false}
            expr:=ast.Unparen(x.Rhs[0])
            id,ok:=expr.(*ast.Ident);if !ok{return nil,false}
            target,ok:=source.Info.Uses[id].(*types.Func)
            if !ok||target==nil||target.Origin()!=target||target.Pkg()!=source.Type||target.Parent()!=source.Type.Scope(){return nil,false}
            sig,ok:=target.Type().(*types.Signature)
            if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||!types.Identical(sig,g.signature){return nil,false}
            g.assignment,g.target,g.targetExpr=x,target,expr
        case *ast.CallExpr:
            goStmt,ok:=parents[x].(*ast.GoStmt)
            if !ok||goStmt.Call!=x||x.Fun!=n||x.Ellipsis.IsValid()||lexical!=f.Decl||g.direct[x]!=nil{return nil,false}
            g.direct[x]=use
        case *ast.ReturnStmt:
            decl,ok:=lexical.(*ast.FuncDecl)
            if !ok||decl.Name==nil{return nil,false}
            helper,_:=source.Info.Defs[decl.Name].(*types.Func)
            actual,ret,global,ok:=typedIRGoGlobalHelper(source,helper)
            if !ok||actual!=decl||ret!=x||global!=v||len(x.Results)!=1||x.Results[0]!=n||
                g.helper!=nil&&g.helper!=helper{return nil,false}
            g.helper,g.helperDecl,g.helperReturn=helper,decl,ret
            helperRead++
        default:return nil,false
        }
    }
    if g.assignment==nil||g.target==nil{return nil,false}
    if g.helper!=nil{
        if helperRead!=1{return nil,false}
        for use,obj:=range source.Info.Uses{
            if obj!=g.helper{continue}
            parents:=parentsFor(use);if parents==nil||typedIRNearestOwner(parents,use)!=f.Decl{return nil,false}
            n:=climb(parents,use)
            inner,ok:=parents[n].(*ast.CallExpr)
            if !ok||inner.Fun!=n||len(inner.Args)!=0||inner.Ellipsis.IsValid(){return nil,false}
            n=climb(parents,inner)
            outer,ok:=parents[n].(*ast.CallExpr)
            if !ok||outer.Fun!=n||outer.Ellipsis.IsValid(){return nil,false}
            goStmt,ok:=parents[outer].(*ast.GoStmt)
            if !ok||goStmt.Call!=outer||g.returned[outer]!=nil{return nil,false}
            g.returned[outer]=inner
        }
        if len(g.returned)==0{return nil,false}
    }else if helperRead!=0{return nil,false}
    if g.direct[call]==nil&&g.returned[call]==nil{return nil,false}
    return g,true
}

type typedIRGoGlobalSample struct{
    call *ast.CallExpr
    use,producer typedIRStaticCallablePosition
    def IRInstr
}

func typedIRGoGlobalIdentical(a,b types.Type)bool{return a!=nil&&b!=nil&&types.Identical(a,b)}
func typedIRGoGlobalType(p *IRProgram,id IRTypeID)types.Type{
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
    return p.Types[id].Go
}
func typedIRGoGlobalValue(p *IRProgram,f *IRFunction,v IRValueID)types.Type{
    if f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
    return typedIRGoGlobalType(p,f.Values[v].Type)
}
func typedIRGoGlobalPlace(p *IRProgram,f *IRFunction,id IRPlaceID,g *typedIRGoGlobalCallable)bool{
    if p==nil||f==nil||g==nil||id==0||int(id)>=len(f.Places){return false}
    pl:=f.Places[id]
    return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==g.slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&
        typedIRGoGlobalIdentical(typedIRGoGlobalType(p,pl.Type),g.signature)
}
func typedIRGoGlobalSingleUse(f *IRFunction,v IRValueID,use typedIRStaticCallablePosition,callee bool,arg int)(IRInstr,typedIRStaticCallablePosition,bool){
    def,pos,ok:=typedIRGoIndirectSingleUse(f,v,use,callee,arg)
    if !ok{return def,pos,false}
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{for _,c:=range i.SelectCases{
        if c.Channel==v||c.Send==v{return def,pos,false}
    }}}
    return def,pos,true
}

// The ordinary parent evaluates the actual callable before every
// spawned argument. Only an exact source-owned global load or the
// exact zero-argument source helper is an admitted sampled producer.
func typedIRGoGlobalSite(p *IRProgram,f *IRFunction,i IRInstr,g *typedIRGoGlobalCallable)(typedIRGoGlobalSample,bool){
    var bad typedIRGoGlobalSample
    if p==nil||f==nil||g==nil||g.entry!=f||p.Function(p.Entry)!=f||
        i.Op!=IRGoIndirect||i.Callee==0||i.Symbol!=0||i.Instance!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
        len(i.Places)!=0||len(i.Results)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||
        len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0||
        len(i.SelectCases)!=0||i.SelectDefault||
        len(i.Inputs)!=g.signature.Params().Len()||
        !typedIRGoGlobalIdentical(typedIRGoGlobalType(p,i.Type),g.signature)||
        !typedIRGoGlobalIdentical(typedIRGoGlobalValue(p,f,i.Callee),g.signature){return bad,false}
    call:=typedIRGoIndirectSource(p,f,i)
    if call==nil{return bad,false}
    count:=0
    var pos typedIRStaticCallablePosition
    for _,block:=range f.Blocks[1:]{for k,op:=range block.Instrs{
        if op.Op==IRGoIndirect&&op.Callee==i.Callee&&op.Span==i.Span{
            if len(op.Inputs)!=len(i.Inputs)||op.Type!=i.Type{return bad,false}
            for j,v:=range i.Inputs{if op.Inputs[j]!=v{return bad,false}}
            pos=typedIRStaticCallablePosition{block.ID,k};count++
        }
    }}
    if count!=1{return bad,false}
    def,producer,ok:=typedIRGoGlobalSingleUse(f,i.Callee,pos,true,0)
    if !ok||len(def.Results)!=1||def.Results[0]!=i.Callee||
        len(def.Inputs)!=0||def.Callee!=0||def.Closure!=0||def.Receiver!=IRReceiverNone||
        def.Ellipsis||def.Spread{return bad,false}
    if ident:=g.direct[call];ident!=nil{
        if def.Op!=IRLoad||len(def.Places)!=1||def.Symbol!=0||def.Instance!=0||
            def.Span!=p.SpanNode(ident)||!typedIRGoGlobalPlace(p,f,def.Places[0],g){return bad,false}
    }else if helperCall:=g.returned[call];helperCall!=nil{
        if g.helper==nil||def.Op!=IRCall||len(def.Places)!=0||def.Symbol==0||int(def.Symbol)>=len(p.Symbols)||
            def.Instance==0||def.Span!=p.SpanNode(helperCall){return bad,false}
        helper:=p.Function(def.Symbol)
        sym:=p.Symbols[def.Symbol]
        if helper==nil||helper.Instance!=def.Instance||helper.Decl!=g.helperDecl||
            sym.ID!=def.Symbol||sym.Kind!=IRSymbolFunc||sym.External||sym.Object!=g.helper||
            !typedIRGoGlobalIdentical(typedIRGoGlobalType(p,def.Type),g.helper.Type()){return bad,false}
    }else{return bad,false}
    for k,v:=range i.Inputs{
        _,argpos,ok:=typedIRGoIndirectDefinition(f,v)
        if !ok||v==i.Callee||!typedIRStaticCallableDominates(f,producer,argpos)||
            !typedIRGoGlobalIdentical(typedIRGoGlobalValue(p,f,v),g.signature.Params().At(k).Type()){return bad,false}
    }
    return typedIRGoGlobalSample{call:call,use:pos,producer:producer,def:def},true
}

// Final complete actual entered function/slot census for the parent
// sampled global source family. No other global read/store, callable
// alias, startup producer, unresolved helper invocation or worker
// access exists in this finite proof.
func typedIRGoGlobalFamily(b *typedIRInstanceBindings,scheduler *typedIRRuntimeTargetProvider,f *IRFunction,i IRInstr)([]*IRFunction,error){
    fail:=func()([]*IRFunction,error){return nil,fmt.Errorf("go indirect global invocation requires a complete parent-sampled direct generated function family")}
    if b==nil||b.Program==nil||b.Graph==nil||scheduler!=nil||!typedIRConcurrentSelectScopeWithRuntime(b.Program,scheduler){return fail()}
    p:=b.Program
    call:=typedIRGoIndirectSource(p,f,i)
    g,ok:=typedIRGoGlobalSource(p,f,call)
    if !ok||!typedIRStaticCallableFamilyBody(b,f)||!typedIRGoArgumentsSend(p,f,i){return fail()}
    entryInstance:=b.Graph.Instance(f.Instance)
    if entryInstance==nil||entryInstance.Origin!=g.entryOrigin||entryInstance.Package!=g.source||
        len(entryInstance.Args)!=0||b.functions[f.Instance]!=p.Entry{return fail()}

    var helper *IRFunction
    if g.helper!=nil{
        for _,actual:=range p.Functions{
            if actual==nil||actual.Symbol==0||int(actual.Symbol)>=len(p.Symbols){return fail()}
            if p.Symbols[actual.Symbol].Object!=g.helper{continue}
            if helper!=nil||actual.Decl!=g.helperDecl||!typedIRStaticCallableFamilyBody(b,actual){return fail()}
            helper=actual
        }
        if helper==nil||helper.Body!=g.helperDecl.Body||len(helper.Params)!=0||
            len(helper.Blocks)!=2||helper.Entry!=1||len(helper.Blocks[1].Instrs)!=1||
            len(helper.Values)!=2||len(helper.Places)!=2{return fail()}
        instance:=b.Graph.Instance(helper.Instance)
        if instance==nil||instance.Origin!=g.helper||instance.Package!=g.source||len(instance.Args)!=0||
            b.functions[helper.Instance]!=helper.Symbol{return fail()}
        load:=helper.Blocks[1].Instrs[0]
        term:=helper.Blocks[1].Term
        ident:=ast.Unparen(g.helperReturn.Results[0])
        if load.Op!=IRLoad||len(load.Places)!=1||len(load.Inputs)!=0||len(load.Results)!=1||
            load.Callee!=0||load.Symbol!=0||load.Instance!=0||load.Closure!=0||
            load.Span!=p.SpanNode(ident)||!typedIRGoGlobalPlace(p,helper,load.Places[0],g)||
            !typedIRGoGlobalIdentical(typedIRGoGlobalValue(p,helper,load.Results[0]),g.signature)||
            term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||
            term.Inputs[0]!=load.Results[0]||len(term.Targets)!=0||term.Span!=p.SpanNode(g.helperReturn){return fail()}
    }
    samples:=map[*ast.CallExpr]typedIRGoGlobalSample{}
    byProducer:=map[typedIRStaticCallablePosition]typedIRGoGlobalSample{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRGoIndirect{continue}
        actual:=typedIRGoIndirectSource(p,f,op)
        if actual==nil{return fail()}
        if g.direct[actual]==nil&&g.returned[actual]==nil{continue}
        sample,ok:=typedIRGoGlobalSite(p,f,op,g)
        if !ok||!typedIRGoArgumentsSend(p,f,op){return fail()}
        if _,exists:=samples[actual];exists{return fail()}
        if _,exists:=byProducer[sample.producer];exists{return fail()}
        samples[actual]=sample;byProducer[sample.producer]=sample
        owner,inst:=typedIRMethodSiteSourceOwner(b,f,actual)
        if owner!=g.source||inst!=entryInstance{return fail()}
        if inner:=g.returned[actual];inner!=nil{
            ref,ok:=b.Graph.Resolve(f.Instance,inner.Fun)
            if !ok||helper==nil||ref.Kind!=typedIRDirectFunction||ref.Origin!=g.helper||
                ref.Instance!=helper.Instance||sample.def.Symbol!=helper.Symbol{return fail()}
        }
    }}
    if len(samples)!=len(g.direct)+len(g.returned)||samples[call].call!=call{return fail()}

    seenPlaces:=map[*IRFunction]map[IRPlaceID]bool{}
    var storePosition typedIRStaticCallablePosition
    var store IRInstr
    stores:=0
    for _,actual:=range p.Functions{
        if actual==nil||len(actual.Blocks)<2||len(actual.Places)==0{return fail()}
        seenPlaces[actual]=map[IRPlaceID]bool{}
        for _,block:=range actual.Blocks[1:]{for k,op:=range block.Instrs{
            pos:=typedIRStaticCallablePosition{block.ID,k}
            if op.Symbol==g.slot||op.Symbol==p.Entry{return fail()}
            if helper!=nil&&op.Symbol==helper.Symbol{
                sampled,ok:=byProducer[pos]
                if actual!=f||!ok||g.returned[sampled.call]==nil||op.Op!=IRCall||
                    op.Instance!=helper.Instance||op.Callee!=0{return fail()}
            }
            for _,id:=range op.Places{
                if id==0||int(id)>=len(actual.Places){return fail()}
                if !irGoCaptureRoot(actual,id,g.slot){continue}
                if len(op.Places)!=1||!typedIRGoGlobalPlace(p,actual,id,g)||seenPlaces[actual][id]{return fail()}
                seenPlaces[actual][id]=true
                if actual==f&&op.Op==IRStore{
                    if stores!=0||op.Span!=p.SpanNode(g.assignment)||len(op.Inputs)!=1||len(op.Results)!=0{return fail()}
                    stores++;storePosition=pos;store=op
                }else if actual==f&&op.Op==IRLoad{
                    sample,ok:=byProducer[pos]
                    if !ok||g.direct[sample.call]==nil||len(op.Results)!=1||sample.def.Results[0]!=op.Results[0]{return fail()}
                }else if actual!=helper||op.Op!=IRLoad{return fail()}
            }
        }}
        for _,pl:=range actual.Places[1:]{
            if irGoCaptureRoot(actual,pl.ID,g.slot)&&!seenPlaces[actual][pl.ID]{return fail()}
        }
    }
    if stores!=1{return fail()}
    for _,sample:=range samples{
        if !typedIRStaticCallableDominates(f,storePosition,sample.producer){return fail()}
    }
    ctor,_,ok:=typedIRGoGlobalSingleUse(f,store.Inputs[0],storePosition,false,0)
    if !ok||ctor.Op!=IRFuncRef||ctor.Span!=p.SpanNode(g.targetExpr)||
        ctor.Symbol==0||int(ctor.Symbol)>=len(p.Symbols)||ctor.Instance==0||ctor.Callee!=0||
        ctor.Closure!=0||ctor.Receiver!=IRReceiverNone||len(ctor.Inputs)!=0||len(ctor.Places)!=0||
        len(ctor.Results)!=1||!typedIRGoGlobalIdentical(typedIRGoGlobalValue(p,f,ctor.Results[0]),g.signature){return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,g.targetExpr)
    target:=p.Function(ctor.Symbol)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=g.target||ref.Instance!=ctor.Instance||
        ref.Signature==nil||!typedIRGoGlobalIdentical(ref.Signature,g.signature)||target==nil||
        target.Instance!=ctor.Instance||target.Receiver!=0||target.Closure!=0||len(target.Captures)!=0||
        !typedIRStaticCallableFamilyBody(b,target){return fail()}
    instance:=b.Graph.Instance(target.Instance)
    if instance==nil||instance.Origin!=g.target||instance.Signature==nil||instance.Signature.Recv()!=nil||
        len(instance.Args)!=0||!typedIRGoGlobalIdentical(instance.Signature,g.signature)||b.functions[target.Instance]!=target.Symbol{return fail()}
    if err:=typedIRGoWorkerGraph(p,target,false,false,b,scheduler);err!=nil{return nil,err}
    return []*IRFunction{target},nil
}
