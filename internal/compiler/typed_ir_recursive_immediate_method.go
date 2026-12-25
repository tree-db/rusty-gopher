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

func typedIRRecursiveImmediateMethods(b *typedIRInstanceBindings,p *IRProgram,f *IRFunction,related map[IRTypeID]bool)(map[IRValueID]typedIRRecursiveImmediateMethodSite,error){
    sites:=map[IRValueID]typedIRRecursiveImmediateMethodSite{}
    fail:=func()error{return fmt.Errorf("recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile")}
    if p==nil||f==nil{return nil,fail()}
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
                !related[p.Symbols[target.Receiver].Type]||
                i.Symbol==0||i.Instance==0||i.Callee!=0||i.Closure!=0||i.DeclaringReceiver!=0||
                len(i.FieldPath)!=0||len(i.Places)!=0||len(i.Results)!=1||!validValue(i.Results[0])||
                i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return nil,fail()}
            result:=i.Results[0]
            if _,exists:=sites[result];exists{return nil,fail()}
            expr,source,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(x ast.Expr)bool{
                selector,yes:=ast.Unparen(x).(*ast.SelectorExpr);if !yes{return false}
                ref,valid:=b.Graph.Resolve(f.Instance,selector)
                return valid&&(ref.Kind==typedIRBoundMethod||ref.Kind==typedIRMethodExpression)&&ref.Instance==i.Instance
            })
            if !ok||expr==nil||source==nil||source.Info==nil{return nil,fail()}
            selector,okSelector:=ast.Unparen(expr).(*ast.SelectorExpr)
            if !okSelector{return nil,fail()}
            ref,ok:=b.Graph.Resolve(f.Instance,selector)
            if !ok||ref.Origin==nil||ref.DynamicInterface||ref.Signature==nil||ref.Selection==nil||
                ref.Selection!=source.Info.Selections[selector]||ref.Instance!=i.Instance||len(ref.ReceiverPath)!=0||
                irCallableReceiverMode(ref.ReceiverMode)!=i.Receiver{return nil,fail()}
            actualReceiver:=source.Info.TypeOf(selector.X)
            if actualReceiver==nil{return nil,fail()}
            expanded,err:=b.Graph.ActualType(f.Instance,actualReceiver)
            if err!=nil||!typedIRMethodSiteIdentical(expanded,ref.ReceiverType){return nil,fail()}
            var signature *types.Signature
            switch ref.Kind{
            case typedIRBoundMethod:
                if ref.Selection.Kind()!=types.MethodVal||ref.ReceiverBase!=selector.X||
                    !typedIRRecursiveSimpleReceiver(source,selector.X,expanded)||
                    (i.Receiver!=IRReceiverCopy&&i.Receiver!=IRReceiverPointer)||len(i.Inputs)!=1{return nil,fail()}
                actual,sig,err:=typedIRWorkerLocalMethod(b,f,i)
                if err!=nil||actual!=target||sig==nil{return nil,fail()}
                signature=sig
            case typedIRMethodExpression:
                if ref.Selection.Kind()!=types.MethodExpr||ref.ReceiverBase!=nil||i.Receiver!=IRReceiverExplicit||len(i.Inputs)!=0{return nil,fail()}
                actual,inst,ok:=typedIRWorkerLocalGeneratedTarget(b,i,ref.Origin)
                if !ok||actual!=target||!typedIRRecursiveExpressionSignature(inst.Signature,ref)||
                    !typedIRWorkerLocalResult(p,f,i,ref.Signature){return nil,fail()}
                signature=ref.Signature
            default:return nil,fail()
            }
            if signature==nil||signature.Recv()!=nil{return nil,fail()}
            uses:=0
            var consumer *IRInstr
            var callBlock IRBlockID
            callIndex:=-1
            for _,pl:=range f.Places{
                if pl.Base==result||pl.Index==result{return nil,fail()}
            }
            for _,otherBlock:=range f.Blocks{
                for _,v:=range otherBlock.Term.Inputs{if v==result{return nil,fail()}}
                for j,op:=range otherBlock.Instrs{
                    for _,v:=range op.Inputs{if v==result{return nil,fail()}}
                    for _,choice:=range op.SelectCases{if choice.Channel==result||choice.Send==result{return nil,fail()}}
                    if op.Callee==result{
                        uses++;actual:=op;consumer=&actual;callBlock=otherBlock.ID;callIndex=j
                    }
                }
            }
            if uses!=1||consumer==nil||callBlock!=block.ID||callIndex<=index{return nil,fail()}
            call:=*consumer
            if call.Op!=IRCall||call.Callee!=result||call.Symbol!=0||call.Instance!=0||call.Closure!=0||
                call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||
                len(call.Places)!=0||call.Spread||call.BoundMask!=0||len(call.CompositeKeys)!=0||call.Token!=0||
                call.Constant!=nil||call.Index!=0||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,call.Type),signature)||
                len(call.Inputs)!=signature.Params().Len()||len(call.Results)!=0&&len(call.Results)!=signature.Results().Len(){return nil,fail()}
            callExpr,owner,_,ok:=typedIRWorkerLocalSource(b,f,call.Span,func(x ast.Expr)bool{
                c,yes:=ast.Unparen(x).(*ast.CallExpr);return yes&&ast.Unparen(c.Fun)==selector
            })
            if !ok||callExpr==nil||owner!=source{return nil,fail()}
            actualCall,okCall:=ast.Unparen(callExpr).(*ast.CallExpr)
            if !okCall||actualCall.Ellipsis.IsValid()!=call.Ellipsis{return nil,fail()}
            for _,arg:=range actualCall.Args{if !typedIRRecursiveSimpleMethodArg(arg){return nil,fail()}}
            for j,v:=range call.Inputs{
                if !validValue(v)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),signature.Params().At(j).Type()){return nil,fail()}
            }
            for j,v:=range call.Results{
                if !validValue(v)||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),signature.Results().At(j).Type()){return nil,fail()}
            }
            sites[result]=typedIRRecursiveImmediateMethodSite{block.ID,callBlock,index,callIndex,target}
        }
    }
    return sites,nil
}
