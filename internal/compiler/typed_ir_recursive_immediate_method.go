package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// Existing ordinary method lowering forms a sampled IRMethodRef callable
// and then invokes it. This private certificate permits only an ephemeral
// checked method result with one actual immediate CallExpr consumer. It
// grants neither storing/moving that callable nor dynamic interface calls.
type typedIRRecursiveImmediateMethodSite struct {
    formBlock,callBlock IRBlockID
    formIndex,callIndex int
    target *IRFunction
}

func typedIRRecursiveCheckedReceiver(b *typedIRInstanceBindings,f *IRFunction)bool{
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.Symbol==0||
        int(f.Symbol)>=len(b.Program.Symbols)||f.Instance==0||f.Receiver==0||
        int(f.Receiver)>=len(b.Program.Symbols)||f.Decl==nil||f.Decl.Recv==nil||
        len(f.Decl.Recv.List)!=1||f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil&&f.Decl.Type.TypeParams.NumFields()!=0||
        f.Body==nil||f.InitOwner||f.Closure!=0||len(f.Captures)!=0||f.ManualAdapter!=0||f.localResource!=nil{return false}
    p:=b.Program
    row:=p.Symbols[f.Symbol]
    origin,ok:=row.Object.(*types.Func)
    if !ok||origin==nil||origin.Origin()!=origin||row.ID!=f.Symbol||row.Kind!=IRSymbolFunc||row.External{return false}
    inst:=b.Graph.Instance(f.Instance)
    source:=p.SourcePackage(f.Package)
    if inst==nil||inst.External||inst.InitOwner||inst.Decl!=f.Decl||f.Body!=f.Decl.Body||inst.Origin!=origin||inst.Signature==nil||
        inst.Signature.Recv()==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||
        source==nil||source!=inst.Package||source.Info==nil||source.Type!=origin.Pkg()||
        b.sourceFile(source,f.Decl)!=f.File||f.Decl.Name==nil||source.Info.Defs[f.Decl.Name]!=origin{return false}
    declared,ok:=origin.Type().(*types.Signature)
    if !ok||declared.Recv()==nil||!types.Identical(declared.Recv().Type(),inst.Signature.Recv().Type()){return false}
    recv:=p.Symbols[f.Receiver]
    v,ok:=recv.Object.(*types.Var)
    if !ok||recv.ID!=f.Receiver||recv.Kind!=IRSymbolVar||recv.External||recv.Global||
        v!=declared.Recv()||b.locals[f.Instance][v]!=f.Receiver||recv.Package!=f.Package||v.Pkg()!=source.Type||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,recv.Type),inst.Signature.Recv().Type()){return false}
    names:=f.Decl.Recv.List[0].Names
    if len(names)==0{return declared.Recv().Name()==""}
    return len(names)==1&&source.Info.Defs[names[0]]==declared.Recv()
}

// Do not assume loads of receiver variables are universally ordered
// against later side-effecting expressions. The first immediate scope
// only permits simple already checked identifier/literal arguments,
// including the actual direct address of an identifier and signed literal.
func typedIRRecursiveSimpleMethodArg(expr ast.Expr)bool{
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident,*ast.BasicLit:return true
    case *ast.UnaryExpr:
        switch x.Op{
        case token.AND:_,ok:=ast.Unparen(x.X).(*ast.Ident);return ok
        case token.ADD,token.SUB:_,ok:=ast.Unparen(x.X).(*ast.BasicLit);return ok
        }
    }
    return false
}

// Keep ordinary receiver sampling independent from later simple argument
// loads. A call returning a receiver can mutate a later argument even
// when that argument is syntactically just an identifier. The only
// permitted call-shaped receiver here is an actual typed nil conversion.
func typedIRRecursiveSimpleReceiver(source *Package,expr ast.Expr,actual types.Type)bool{
    if source==nil||source.Info==nil||expr==nil||actual==nil{return false}
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident:return true
    case *ast.UnaryExpr:
        if x.Op!=token.AND{return false}
        _,ok:=ast.Unparen(x.X).(*ast.Ident);return ok
    }
    c,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok||c.Ellipsis.IsValid()||len(c.Args)!=1{return false}
    id,ok:=ast.Unparen(c.Args[0]).(*ast.Ident)
    if !ok||source.Info.Uses[id]!=types.Universe.Lookup("nil"){return false}
    tv,ok:=source.Info.Types[ast.Unparen(c.Fun)]
    if !ok||!tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,actual){return false}
    _,pointer:=types.Unalias(actual).Underlying().(*types.Pointer)
    return pointer
}

func typedIRRecursiveExpressionSignature(actual *types.Signature,ref typedIRCallableRef)bool{
    if actual==nil||actual.Recv()==nil||ref.Signature==nil||ref.Signature.Recv()!=nil||
        ref.Kind!=typedIRMethodExpression||ref.ReceiverMode!=typedIRExplicitReceiver||
        !typedIRMethodSiteIdentical(actual.Recv().Type(),ref.DeclaredReceiver)||
        !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver)||
        actual.Variadic()!=ref.Signature.Variadic()||
        ref.Signature.Params().Len()!=actual.Params().Len()+1||
        ref.Signature.Results().Len()!=actual.Results().Len()||
        !typedIRMethodSiteIdentical(ref.Signature.Params().At(0).Type(),ref.ReceiverType){return false}
    for j:=0;j<actual.Params().Len();j++{
        if !types.Identical(actual.Params().At(j).Type(),ref.Signature.Params().At(j+1).Type()){return false}
    }
    for j:=0;j<actual.Results().Len();j++{
        if !types.Identical(actual.Results().At(j).Type(),ref.Signature.Results().At(j).Type()){return false}
    }
    return true
}

// Related aggregate types identify candidate uses, but only an actual
// nominal SCC member (or its direct pointer receiver) can declare an
// immediate method in this profile.
func typedIRRecursiveDeclaringReceiver(p *IRProgram,members map[IRTypeID]typedIRRecursiveSliceMember,id IRTypeID)bool{
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Go==nil{return false}
    row:=p.Types[id]
    actual:=types.Unalias(row.Go)
    if ptr,ok:=actual.(*types.Pointer);ok{
        if row.Kind!=IRTypePointer||row.Elem==0||int(row.Elem)>=len(p.Types)||
            p.Types[row.Elem].ID!=row.Elem||!typedIRMethodSiteIdentical(ptr.Elem(),p.Types[row.Elem].Go){return false}
        id=row.Elem;actual=types.Unalias(ptr.Elem())
    }
    member,ok:=members[id]
    return ok&&member.id==id&&member.named!=nil&&types.Identical(actual,member.named)
}

// Physical expression spans belong to the immutable ordinary preparation
// transaction only. Each file is traversed once, and duplicate matching
// expressions remain separate entries, never silently coalesced.
type typedIRRecursiveMethodFileIndex struct{
    program *IRProgram
    files map[IRFileID]map[IRSpan][]ast.Expr
}

func newTypedIRRecursiveMethodFileIndex(p *IRProgram)*typedIRRecursiveMethodFileIndex{
    return &typedIRRecursiveMethodFileIndex{program:p,files:map[IRFileID]map[IRSpan][]ast.Expr{}}
}

func(x *typedIRRecursiveMethodFileIndex) expressions(p *IRProgram,id IRFileID)map[IRSpan][]ast.Expr{
    if x==nil||p==nil||x.program!=p||x.files==nil||id==0||int(id)>=len(p.Files){return nil}
    file:=p.Files[id]
    if file.ID!=id||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=id{return nil}
    if indexed,ok:=x.files[id];ok{return indexed}
    indexed:=map[IRSpan][]ast.Expr{}
    ast.Inspect(file.AST,func(n ast.Node)bool{
        if e,ok:=n.(ast.Expr);ok{
            span:=p.SpanNode(e)
            if span.File==id{indexed[span]=append(indexed[span],e)}
        }
        return true
    })
    x.files[id]=indexed
    return indexed
}

type typedIRRecursiveMethodUse struct{
    forbidden bool
    calls int
    block IRBlockID
    index int
    consumer IRInstr
}
type typedIRRecursiveMethodProducer struct{
    count int
    instruction IRInstr
}
type typedIRRecursiveMethodIndex struct{
    p *IRProgram
    f *IRFunction
    source *Package
    parent *typedIRInstance
    expressions map[IRSpan][]ast.Expr
    frame map[ast.Expr]bool
    uses map[IRValueID]typedIRRecursiveMethodUse
    producers map[IRValueID]typedIRRecursiveMethodProducer
}

func newTypedIRRecursiveMethodIndex(b *typedIRInstanceBindings,p *IRProgram,f *IRFunction,files *typedIRRecursiveMethodFileIndex)*typedIRRecursiveMethodIndex{
    if b==nil||p==nil||b.Program!=p||b.Graph==nil||f==nil||f.Instance==0||p.Function(f.Symbol)!=f||
        f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||f.File==0||int(f.File)>=len(p.Files){return nil}
    source:=p.SourcePackage(f.Package)
    inst:=b.Graph.Instance(f.Instance)
    file:=p.Files[f.File]
    if source==nil||source.Type==nil||source.Info==nil||p.packageIDs[source.Type]!=f.Package||
        inst==nil||inst.External||inst.InitOwner||inst.Package!=source||inst.Decl!=f.Decl||
        f.Body!=f.Decl.Body||b.functions[f.Instance]!=f.Symbol||file.Package!=f.Package||
        file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=f.File||b.sourceFile(source,f.Decl)!=f.File{return nil}
    declarations:=0
    for _,decl:=range file.AST.Decls{if decl==f.Decl{declarations++}}
    if declarations!=1{return nil}
    spans:=files.expressions(p,f.File)
    if spans==nil{return nil}
    x:=&typedIRRecursiveMethodIndex{p:p,f:f,source:source,parent:inst,expressions:spans,
        frame:map[ast.Expr]bool{},uses:map[IRValueID]typedIRRecursiveMethodUse{},producers:map[IRValueID]typedIRRecursiveMethodProducer{}}
    // Match typedIRMethodSiteInFrame for an actual ordinary declaration:
    // record the expression itself before skipping a nested closure;
    // a lifted range callback body belongs to its own frame.
    var frame func(ast.Node)
    frame=func(root ast.Node){
        ast.Inspect(root,func(n ast.Node)bool{
            if n==nil{return false}
            if e,ok:=n.(ast.Expr);ok{x.frame[e]=true}
            switch q:=n.(type){
            case *ast.FuncLit:return false
            case *ast.RangeStmt:
                if b.Graph.RangeClosure(f.Instance,q)!=nil{frame(q.X);return false}
            }
            return true
        })
    }
    frame(f.Body)
    forbid:=func(v IRValueID){
        if v==0{return}
        u:=x.uses[v];u.forbidden=true;x.uses[v]=u
    }
    for _,pl:=range f.Places{forbid(pl.Base);forbid(pl.Index)}
    for _,block:=range f.Blocks{
        for _,v:=range block.Term.Inputs{forbid(v)}
        for j,op:=range block.Instrs{
            for _,v:=range op.Inputs{forbid(v)}
            for _,choice:=range op.SelectCases{forbid(choice.Channel);forbid(choice.Send)}
            if op.Callee!=0{
                u:=x.uses[op.Callee];u.calls++;u.block=block.ID;u.index=j;u.consumer=op;x.uses[op.Callee]=u
            }
            for _,v:=range op.Results{
                if v==0{continue}
                r:=x.producers[v];r.count++;r.instruction=op;x.producers[v]=r
            }
        }
    }
    return x
}

func(x *typedIRRecursiveMethodIndex) sourceLookup(span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
    if x==nil||x.f==nil||accept==nil||span.File!=x.f.File{return nil,nil,nil,false}
    var found ast.Expr
    count:=0
    for _,e:=range x.expressions[span]{
        if accept(e)&&x.frame[e]{count++;found=e}
    }
    return found,x.source,x.parent,count==1
}

func(x *typedIRRecursiveMethodIndex) resultLookup(i IRInstr,sig *types.Signature)bool{
    if x==nil||sig==nil||len(i.Results)!=1||i.Results[0]==0||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(x.p,i.Type),sig){return false}
    resultSig:=typedIRWorkerLocalValueSignature(x.p,x.f,i.Results[0])
    if resultSig==nil||!types.Identical(resultSig,sig){return false}
    r:=x.producers[i.Results[0]]
    op:=r.instruction
    return r.count==1&&op.Op==i.Op&&op.Symbol==i.Symbol&&op.Instance==i.Instance&&op.Closure==i.Closure&&op.Span==i.Span
}

func typedIRRecursiveImmediateMethods(b *typedIRInstanceBindings,p *IRProgram,f *IRFunction,related map[IRTypeID]bool,members map[IRTypeID]typedIRRecursiveSliceMember,files *typedIRRecursiveMethodFileIndex)(map[IRValueID]typedIRRecursiveImmediateMethodSite,error){
    return typedIRRecursiveImmediateMethodsAudit(b,p,f,related,members,files,nil)
}

func typedIRRecursiveImmediateMethodsAudit(b *typedIRInstanceBindings,p *IRProgram,f *IRFunction,related map[IRTypeID]bool,members map[IRTypeID]typedIRRecursiveSliceMember,files *typedIRRecursiveMethodFileIndex,audit *string)(map[IRValueID]typedIRRecursiveImmediateMethodSite,error){
    sites:=map[IRValueID]typedIRRecursiveImmediateMethodSite{}
    fail:=func(reason string)error{if audit!=nil&&*audit==""{*audit=reason};return fmt.Errorf("recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile")}
    if p==nil||f==nil{return nil,fail("method program")}
    var lookup *typedIRRecursiveMethodIndex
    validValue:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v}
    for _,block:=range f.Blocks{
        for index,i:=range block.Instrs{
            if i.Op!=IRMethodRef{continue}
            used:=related[i.Type]||related[i.DeclaringReceiver]
            var target *IRFunction
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
                target=p.Function(i.Symbol)
                if target!=nil&&target.Receiver!=0&&int(target.Receiver)<len(p.Symbols){used=used||related[p.Symbols[target.Receiver].Type]}
            }
            for _,v:=range i.Inputs{if validValue(v){used=used||related[f.Values[v].Type]}}
            if !used{continue}
            if b==nil||b.Program!=p||b.Graph==nil||f.Closure!=0||f.Decl==nil||f.InitOwner||
                target==nil||!typedIRRecursiveCheckedReceiver(b,target)||
                !typedIRRecursiveDeclaringReceiver(p,members,p.Symbols[target.Receiver].Type)||
                i.Symbol==0||i.Instance==0||i.Callee!=0||i.Closure!=0||i.DeclaringReceiver!=0||
                len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Results)!=1||!validValue(i.Results[0])||
                i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return nil,fail("method formation shape")}
            result:=i.Results[0]
            if _,exists:=sites[result];exists{return nil,fail("duplicate ephemeral result")}
            if lookup==nil{lookup=newTypedIRRecursiveMethodIndex(b,p,f,files);if lookup==nil{return nil,fail("method frame lookup")}}
            expr,source,_,ok:=lookup.sourceLookup(i.Span,func(x ast.Expr)bool{
                selector,yes:=ast.Unparen(x).(*ast.SelectorExpr);if !yes{return false}
                ref,valid:=b.Graph.Resolve(f.Instance,selector)
                return valid&&(ref.Kind==typedIRBoundMethod||ref.Kind==typedIRMethodExpression)&&ref.Instance==i.Instance
            })
            if !ok||expr==nil||source==nil||source.Info==nil{return nil,fail("method source span")}
            selector,okSelector:=ast.Unparen(expr).(*ast.SelectorExpr)
            if !okSelector{return nil,fail("method source selector")}
            ref,ok:=b.Graph.Resolve(f.Instance,selector)
            if !ok||ref.Origin==nil||ref.DynamicInterface||ref.Signature==nil||ref.Selection==nil||
                ref.Selection!=source.Info.Selections[selector]||ref.Instance!=i.Instance||len(ref.ReceiverPath)!=0||
                irCallableReceiverMode(ref.ReceiverMode)!=i.Receiver{return nil,fail("method selection identity")}
            actualReceiver:=source.Info.TypeOf(selector.X)
            if actualReceiver==nil{return nil,fail("method receiver type")}
            expanded,err:=b.Graph.ActualType(f.Instance,actualReceiver)
            if err!=nil||!typedIRMethodSiteIdentical(expanded,ref.ReceiverType){return nil,fail("method actual receiver")}
            var signature *types.Signature
            switch ref.Kind{
            case typedIRBoundMethod:
                if ref.Selection.Kind()!=types.MethodVal||ref.ReceiverBase!=selector.X||
                    !typedIRRecursiveSimpleReceiver(source,selector.X,expanded)||
                    (i.Receiver!=IRReceiverCopy&&i.Receiver!=IRReceiverPointer)||len(i.Inputs)!=1{return nil,fail("bound method source shape")}
                actual,sig,err:=typedIRWorkerLocalMethodWithLookups(b,f,i,lookup.sourceLookup,lookup.resultLookup)
                if err!=nil||actual!=target||sig==nil{return nil,fail("bound method actual target")}
                signature=sig
            case typedIRMethodExpression:
                if ref.Selection.Kind()!=types.MethodExpr||ref.ReceiverBase!=nil||i.Receiver!=IRReceiverExplicit||len(i.Inputs)!=0{return nil,fail("method expression source shape")}
                actual,inst,ok:=typedIRWorkerLocalGeneratedTarget(b,i,ref.Origin)
                if !ok||actual!=target||!typedIRRecursiveExpressionSignature(inst.Signature,ref)||
                    !lookup.resultLookup(i,ref.Signature){return nil,fail("method expression signature")}
                signature=ref.Signature
            default:return nil,fail("method kind")
            }
            if signature==nil||signature.Recv()!=nil{return nil,fail("method runtime signature")}
            use:=lookup.uses[result]
            if use.forbidden||use.calls!=1||use.block!=block.ID||use.index<=index{return nil,fail("method sole consumer")}
            callBlock,callIndex,call:=use.block,use.index,use.consumer
            if call.Op!=IRCall||call.Callee!=result||call.Symbol!=0||call.Instance!=0||call.Closure!=0||
                call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||
                len(call.Places)!=0||call.Spread||call.BoundMask!=0||len(call.CompositeKeys)!=0||call.Token!=0||
                call.Constant!=nil||call.Index!=0||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,call.Type),signature)||
                len(call.Inputs)!=signature.Params().Len()||len(call.Results)!=0&&len(call.Results)!=signature.Results().Len(){return nil,fail("method immediate call shape")}
            callExpr,owner,_,ok:=lookup.sourceLookup(call.Span,func(x ast.Expr)bool{
                c,yes:=ast.Unparen(x).(*ast.CallExpr);return yes&&ast.Unparen(c.Fun)==selector
            })
            if !ok||callExpr==nil||owner!=source{return nil,fail("method call source")}
            actualCall,okCall:=ast.Unparen(callExpr).(*ast.CallExpr)
            if !okCall||actualCall.Ellipsis.IsValid()!=call.Ellipsis{return nil,fail("method call ellipsis")}
            for _,arg:=range actualCall.Args{if !typedIRRecursiveSimpleMethodArg(arg){return nil,fail("method call argument")}}
            for j,v:=range call.Inputs{
                if !validValue(v)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),signature.Params().At(j).Type()){return nil,fail("method actual argument type")}
            }
            for j,v:=range call.Results{
                if !validValue(v)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),signature.Results().At(j).Type()){return nil,fail("method actual result type")}
            }
            sites[result]=typedIRRecursiveImmediateMethodSite{block.ID,callBlock,index,callIndex,target}
        }
    }
    return sites,nil
}
