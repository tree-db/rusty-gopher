package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "strings"
)

// A finite indirect-Go family is initially limited to an actual
// receiverless original function's named immutable function parameter.
// The parameter is used solely as a GoStmt callee. Its complete source
// caller roster must pass literal generated receiverless function refs.
type typedIRGoIndirectParam struct {
    owner *types.Func
    source *Package
    parameter *types.Var
    slot IRSymbolID
    index int
    signature *types.Signature
}

func typedIRGoIndirectParameter(p *IRProgram,f *IRFunction,call *ast.CallExpr)(typedIRGoIndirectParam,bool){
    var bad typedIRGoIndirectParam
    if p==nil||f==nil||call==nil||call.Ellipsis.IsValid()||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
        f.Decl==nil||f.Decl.Recv!=nil||f.Body==nil||f.Receiver!=0||f.Closure!=0||f.InitOwner||
        f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST==nil||p.Files[f.File].Package!=f.Package{return bad,false}
    source:=p.SourcePackage(f.Package)
    origin,ok:=p.Symbols[f.Symbol].Object.(*types.Func)
    if !ok||origin==nil||source==nil||source.Info==nil||origin.Pkg()!=source.Type||
        source.Info.Defs[f.Decl.Name]!=origin||origin.Parent()!=source.Type.Scope(){return bad,false}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||(sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0)||
        sig.Params().Len()!=len(f.Params){return bad,false}
    ident,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok{return bad,false}
    parameter,ok:=source.Info.Uses[ident].(*types.Var)
    if !ok||parameter==nil{return bad,false}
    index:=-1
    for k:=0;k<sig.Params().Len();k++{if sig.Params().At(k)==parameter{index=k}}
    if index<0{return bad,false}
    slot:=f.Params[index]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=parameter||
        p.Symbols[slot].Global||p.Symbols[slot].External{return bad,false}
    callable,ok:=parameter.Type().(*types.Signature)
    if !ok||callable.Recv()!=nil||callable.Variadic(){return bad,false}
    parents:=parentNodes(p.Files[f.File].AST)
    for use,obj:=range source.Info.Uses{
        if obj!=parameter{continue}
        if typedIRNearestOwner(parents,use)!=f.Decl{return bad,false}
        n:=ast.Node(use)
        for {
            paren,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
            if paren.X!=n{return bad,false};n=paren
        }
        invocation,ok:=parents[n].(*ast.CallExpr)
        if !ok||invocation.Fun!=n||invocation.Ellipsis.IsValid(){return bad,false}
        goStmt,ok:=parents[invocation].(*ast.GoStmt)
        if !ok||goStmt.Call!=invocation{return bad,false}
    }
    if typedIRNearestOwner(parents,ident)!=f.Decl{return bad,false}
    return typedIRGoIndirectParam{owner:origin,source:source,parameter:parameter,slot:slot,index:index,signature:callable},true
}

func typedIRGoIndirectSource(p *IRProgram,f *IRFunction,i IRInstr)*ast.CallExpr{
    if f==nil||f.Body==nil||i.Span.File==0{return nil}
    var result *ast.CallExpr
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,nested:=n.(*ast.FuncLit);nested{return false}
        if g,ok:=n.(*ast.GoStmt);ok&&g.Call!=nil&&p.SpanNode(g.Call)==i.Span{result=g.Call;count++}
        return true
    })
    if count!=1{return nil}
    return result
}

func typedIRGoIndirectDefinition(f *IRFunction,v IRValueID)(IRInstr,typedIRStaticCallablePosition,bool){
    var found IRInstr
    var position typedIRStaticCallablePosition
    count:=0
    if f==nil||v==0||int(v)>=len(f.Values){return found,position,false}
    for _,block:=range f.Blocks[1:]{for k,i:=range block.Instrs{
        for _,r:=range i.Results{if r==v{found=i;position=typedIRStaticCallablePosition{block.ID,k};count++}}
    }}
    return found,position,count==1
}

// One actual SSA use, at this checked instruction's callee slot or
// exact argument index. A stored/carried/returned alternative fails.
func typedIRGoIndirectSingleUse(f *IRFunction,v IRValueID,use typedIRStaticCallablePosition,callee bool,arg int)(IRInstr,typedIRStaticCallablePosition,bool){
    def,pos,ok:=typedIRGoIndirectDefinition(f,v)
    if !ok||!typedIRStaticCallableDominates(f,pos,use){return def,pos,false}
    count:=0
    for _,block:=range f.Blocks[1:]{
        for _,x:=range block.Term.Inputs{if x==v{return def,pos,false}}
        for k,i:=range block.Instrs{
            here:=typedIRStaticCallablePosition{block.ID,k}
            if i.Callee==v{
                if !callee||here!=use{return def,pos,false};count++
            }
            for j,x:=range i.Inputs{if x==v{
                if callee||here!=use||j!=arg{return def,pos,false};count++
            }}
        }
    }
    for _,pl:=range f.Places{if pl.Base==v||pl.Index==v{return def,pos,false}}
    return def,pos,count==1
}

func verifyTypedIRGoIndirectInstruction(p *IRProgram,f *IRFunction,i IRInstr)error{
    bad:=func()error{return fmt.Errorf("go indirect invocation differs from its actual immutable function parameter")}
    if p==nil||f==nil||i.Op!=IRGoIndirect||i.Callee==0||int(i.Callee)>=len(f.Values)||i.Symbol!=0||
        i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Results)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return bad()}
    call:=typedIRGoIndirectSource(p,f,i)
    param,ok:=typedIRGoIndirectParameter(p,f,call)
    if !ok{
        global,ok:=typedIRGoGlobalSource(p,f,call)
        if !ok{return bad()}
        if _,ok=typedIRGoGlobalSite(p,f,i,global);!ok{return bad()}
        return nil
    }
    if len(i.Inputs)!=param.signature.Params().Len(){return bad()}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
    valueType:=func(v IRValueID)types.Type{if v==0||int(v)>=len(f.Values){return nil};return typ(f.Values[v].Type)}
    if typ(i.Type)==nil||valueType(i.Callee)==nil||!types.Identical(typ(i.Type),param.signature)||!types.Identical(valueType(i.Callee),param.signature){return bad()}
    count:=0
    var position typedIRStaticCallablePosition
    for _,block:=range f.Blocks[1:]{for k,op:=range block.Instrs{
        if op.Op==IRGoIndirect&&op.Callee==i.Callee&&op.Span==i.Span{position=typedIRStaticCallablePosition{block.ID,k};count++}
    }}
    if count!=1{return bad()}
    def,producer,ok:=typedIRGoIndirectSingleUse(f,i.Callee,position,true,0)
    if !ok||def.Op!=IRLoad||len(def.Results)!=1||len(def.Places)!=1||len(def.Inputs)!=0||
        def.Span!=p.SpanNode(ast.Unparen(call.Fun))||def.Places[0]==0||int(def.Places[0])>=len(f.Places){return bad()}
    place:=f.Places[def.Places[0]]
    if place.Kind!=IRPlaceSymbol||place.Symbol!=param.slot||place.Parent!=0||place.Base!=0||place.Index!=0{return bad()}
    for k,v:=range i.Inputs{
        _,pos,ok:=typedIRGoIndirectDefinition(f,v)
        if !ok||!typedIRStaticCallableDominates(f,producer,pos)||
            !types.Identical(valueType(v),param.signature.Params().At(k).Type()){return bad()}
    }
    return nil
}

// Rejoin every physical use of the owning original function to a
// direct ordinary source call whose corresponding parameter argument
// is a literal receiverless same-package generated function reference.
func typedIRGoIndirectSourceCalls(p *IRProgram,param typedIRGoIndirectParam)(map[*ast.CallExpr]*types.Func,bool){
    out:=map[*ast.CallExpr]*types.Func{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return nil,false}
        for use,obj:=range pkg.Source.Info.Uses{
            if obj!=param.owner{continue}
            if pkg.Source!=param.source{return nil,false}
            var parents map[ast.Node]ast.Node
            for _,file:=range param.source.Files{
                if file.Pos()<=use.Pos()&&use.End()<=file.End(){
                    if parents!=nil{return nil,false};parents=parentNodes(file)
                }
            }
            if parents==nil{return nil,false}
            n:=ast.Node(use)
            for{par,ok:=parents[n].(*ast.ParenExpr);if !ok{break};if par.X!=n{return nil,false};n=par}
            call,ok:=parents[n].(*ast.CallExpr)
            if !ok||call.Fun!=n||call.Ellipsis.IsValid()||param.index<0||param.index>=len(call.Args){return nil,false}
            switch parents[call].(type){case *ast.GoStmt,*ast.DeferStmt:return nil,false}
            arg,ok:=ast.Unparen(call.Args[param.index]).(*ast.Ident)
            if !ok{return nil,false}
            target,ok:=param.source.Info.Uses[arg].(*types.Func)
            if !ok||target==nil||target.Pkg()!=param.source.Type||target.Parent()!=param.source.Type.Scope(){return nil,false}
            sig,ok:=target.Type().(*types.Signature)
            if !ok||sig.Recv()!=nil||sig.Variadic()||(sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0)||
                !types.Identical(sig,param.signature){return nil,false}
            if out[call]!=nil{return nil,false};out[call]=target
        }
    }
    return out,len(out)!=0
}

// Final source/IR authority for each actual entered owner call. The
// complete literal family is checked before a bare fn pointer can be
// extracted; local Rc callable values remain non-Send.
func typedIRGoIndirectFamily(b *typedIRInstanceBindings,scheduler *typedIRRuntimeTargetProvider,f *IRFunction,i IRInstr)([]*IRFunction,error){
    fail:=func()([]*IRFunction,error){return nil,fmt.Errorf("go indirect invocation requires a complete direct generated function parameter family")}
    if b==nil||b.Program==nil||b.Graph==nil||!typedIRConcurrentSelectScopeWithRuntime(b.Program,scheduler){return fail()}
    p:=b.Program
    if err:=verifyTypedIRGoIndirectInstruction(p,f,i);err!=nil{return nil,err}
    sourceCall:=typedIRGoIndirectSource(p,f,i)
    param,ok:=typedIRGoIndirectParameter(p,f,sourceCall)
    if !ok{return typedIRGoGlobalFamily(b,scheduler,f,i)}
    if !typedIRStaticCallableFamilyBody(b,f){return fail()}
    if !typedIRGoArgumentsSend(p,f,i){return nil,fmt.Errorf("go indirect invocation argument is not a Send-compatible generated value")}
    actualParam:=b.Graph.Instance(f.Instance)
    if actualParam==nil||len(actualParam.Args)!=0||actualParam.Origin!=param.owner||
        actualParam.Signature==nil||param.index>=actualParam.Signature.Params().Len()||actualParam.Signature.Params().At(param.index)!=param.parameter||
        b.locals[f.Instance][param.parameter]!=param.slot{return fail()}
    // Every actual root access to the callable formal must itself be
    // the direct sampled load of an authenticated indirect GoStmt.
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Symbol==param.slot{return fail()}
        for _,pl:=range op.Places{
            if !irGoCaptureRoot(f,pl,param.slot){continue}
            if op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1||f.Places[pl].Kind!=IRPlaceSymbol{return fail()}
            count:=0
            for _,candidateBlock:=range f.Blocks[1:]{for _,use:=range candidateBlock.Instrs{
                if use.Callee!=op.Results[0]{continue}
                if err:=verifyTypedIRGoIndirectInstruction(p,f,use);err!=nil{return fail()}
                count++
            }}
            if count!=1{return fail()}
        }
    }}
    sites,ok:=typedIRGoIndirectSourceCalls(p,param)
    if !ok{return fail()}
    seen:=map[*ast.CallExpr]bool{}
    targets:=map[IRSymbolID]bool{}
    var result []*IRFunction
    for _,caller:=range p.Functions{
        if caller==nil||len(caller.Blocks)<2{return fail()}
        for _,block:=range caller.Blocks[1:]{for k,op:=range block.Instrs{
            if op.Symbol!=f.Symbol{continue}
            if op.Op!=IRCall||op.Instance!=f.Instance||op.Callee!=0||op.Closure!=0||
                op.Receiver!=IRReceiverNone||op.Ellipsis||len(op.Inputs)!=len(f.Params){return fail()}
            var site *ast.CallExpr
            for candidate:=range sites{if p.SpanNode(candidate)==op.Span{if site!=nil{return fail()};site=candidate}}
            if site==nil||seen[site]{return fail()};seen[site]=true
            source,instance:=typedIRMethodSiteSourceOwner(b,caller,site)
            if source!=param.source||instance==nil||len(instance.Args)!=0{return fail()}
            ownerRef,ok:=b.Graph.Resolve(caller.Instance,site.Fun)
            if !ok||ownerRef.Kind!=typedIRDirectFunction||ownerRef.Origin!=param.owner||ownerRef.Instance!=f.Instance{return fail()}
            value:=op.Inputs[param.index]
            ctor,_,ok:=typedIRGoIndirectSingleUse(caller,value,typedIRStaticCallablePosition{block.ID,k},false,param.index)
            arg:=ast.Unparen(site.Args[param.index])
            if !ok||ctor.Op!=IRFuncRef||ctor.Span!=p.SpanNode(arg)||ctor.Symbol==0||ctor.Instance==0||
                ctor.Callee!=0||ctor.Closure!=0||ctor.Receiver!=IRReceiverNone||len(ctor.Inputs)!=0||
                len(ctor.Places)!=0||len(ctor.Results)!=1{return fail()}
            ref,ok:=b.Graph.Resolve(caller.Instance,arg)
            target:=p.Function(ctor.Symbol)
            if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=sites[site]||ref.Instance!=ctor.Instance||
                ref.Signature==nil||!types.Identical(ref.Signature,param.signature)||
                target==nil||target.Instance!=ctor.Instance||target.Receiver!=0||target.Closure!=0||
                len(target.Captures)!=0||!typedIRStaticCallableFamilyBody(b,target){return fail()}
            actual:=b.Graph.Instance(target.Instance)
            if actual==nil||len(actual.Args)!=0||actual.Origin!=ref.Origin||actual.Signature==nil||
                actual.Signature.Recv()!=nil||!types.Identical(actual.Signature,param.signature){return fail()}
            if !targets[target.Symbol]{targets[target.Symbol]=true;result=append(result,target)}
        }}
    }
    if len(seen)!=len(sites)||len(result)==0{return fail()}
    for _,target:=range result{if err:=typedIRGoWorkerGraph(p,target,false,false,b,scheduler);err!=nil{return nil,err}}
    return result,nil
}

func(e irRustEmitter) memoryGoIndirect(i IRInstr)(string,bool,error){
    var bindings *typedIRInstanceBindings
    if e.interfaces!=nil&&e.interfaces.stock!=nil&&e.interfaces.stock.program==e.p{bindings=e.interfaces.stock.bindings}
    if _,err:=typedIRGoIndirectFamily(bindings,e.concurrencyRuntimeLeaf(),e.fn,i);err!=nil{return "",true,err}
    var out strings.Builder
    out.WriteString("{\n")
    fmt.Fprintf(&out,"let __rg_direct_target = %s.direct_target().expect(\"certified direct Go target\");\n",e.value(i.Callee))
    var args []string
    for n,v:=range i.Inputs{
        id,ok:=e.memoryValueType(v)
        if !ok{return "",true,fmt.Errorf("go indirect invocation missing actual argument representation")}
        if _,err:=e.rustType(id);err!=nil{return "",true,err}
        name:=fmt.Sprintf("__rg_thread_arg_%d",n)
        fmt.Fprintf(&out,"let %s = (%s).clone();\n",name,e.value(v))
        args=append(args,name)
    }
    out.WriteString("let _ = std::thread::spawn(move || {\n")
    out.WriteString("if std::panic::catch_unwind(std::panic::AssertUnwindSafe(move || {\n")
    fmt.Fprintf(&out,"let _ = __rg_direct_target(%s);\n",irTuple(args))
    out.WriteString("})).is_err() { std::process::exit(2); }\n")
    out.WriteString("});\n}\n")
    return out.String(),true,nil
}
