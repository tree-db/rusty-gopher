package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// Structural checked external receiverless function VALUE reference.
// This receipt selects no provider, implementation, external startup,
// effect, or callable use authority. An independently authenticated
// canonical owner must explicitly opt in and consume the same site.
type typedIRCheckedExternalFunctionReferenceSite struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    caller *IRFunction
    source *Package
    expression ast.Expr
    use *ast.Ident
    origin *types.Func
    instance *typedIRInstance
    symbol IRSymbolID
    block IRBlockID
    index int
    signature *types.Signature
    typ IRTypeID
    params,results []IRTypeID
    instruction IRInstr
}

func typedIRCheckedDirectDependencyFunctionReference(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,
    index int,origin *types.Func)(*typedIRCheckedExternalFunctionReferenceSite,error){
    if !typedIRDirectDependencyCallContext(b,f,block,index,origin)||f.InitOwner{
        return nil,fmt.Errorf("missing actual checked external function reference owner")
    }
    p,g:=b.Program,b.Graph
    i:=f.Blocks[block].Instrs[index]
    fail:=func()(*typedIRCheckedExternalFunctionReferenceSite,error){
        return nil,irUnsupported(i.Span,"unproved actual direct ordinary external dependency function reference")
    }
    dep:=origin.Pkg()
    if p.Compiler==nil||p.Compiler.fs==nil||!dep.Complete()||dep.Path()==""||
        p.packageIDs[dep]!=0||g.packages[dep]!=nil||
        i.Op!=IRFuncRef||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||len(i.Inputs)!=0||len(i.Results)!=1||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||
        i.Constant!=nil||i.Index!=0||len(i.SelectCases)!=0||i.SelectDefault||
        i.Span.File==0||int(i.Span.File)>=len(p.Files)||i.Span.End<=i.Span.Start{return fail()}
    declared,_:=origin.Type().(*types.Signature)
    if declared==nil||declared.Recv()!=nil||declared.Variadic()||
        typedIRParamLen(declared.TypeParams())!=0||typedIRParamLen(declared.RecvTypeParams())!=0{return fail()}
    canonical:=typedIRSignatureWithoutReceiver(declared)
    if canonical==nil{return fail()}
    sym:=p.Symbols[i.Symbol]
    if sym.ID!=i.Symbol||sym.Object!=origin||sym.Kind!=IRSymbolFunc||
        sym.Package!=0||!sym.External||!sym.Global||sym.Name!=origin.Name()||
        p.symbolIDs[origin]!=i.Symbol||p.Function(i.Symbol)!=nil{return fail()}
    inst:=g.Instance(i.Instance)
    actual,ok:=g.concreteOrigin(origin,nil)
    if !ok||actual!=i.Instance||inst==nil||inst.ID!=i.Instance||inst.Origin!=origin||
        !inst.External||inst.InitOwner||inst.Package!=nil||inst.Decl!=nil||inst.Manual!=nil||
        len(inst.Args)!=0||inst.Signature==nil||inst.Signature.Recv()!=nil||
        !types.Identical(inst.Signature,declared)||b.functions[inst.ID]!=i.Symbol{return fail()}
    symbolSignature,ok:=typedIRExternalFunctionSignature(p,sym.Type,canonical)
    valueSignature,valueOK:=typedIRExternalFunctionSignature(p,i.Type,canonical)
    if !ok||!valueOK||sym.Type!=i.Type||
        !typedIRManualSameTypeIDs(symbolSignature.Params,valueSignature.Params)||
        !typedIRManualSameTypeIDs(symbolSignature.Results,valueSignature.Results){return fail()}

    // Find precisely the lexical value occurrence, never the callee
    // of a direct source CallExpr masquerading as a function value.
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||
        p.fileIDs[file.AST]!=i.Span.File{return fail()}
    var expression ast.Expr
    directFunctions:=map[ast.Expr]bool{}
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        if call,ok:=n.(*ast.CallExpr);ok{directFunctions[ast.Unparen(call.Fun)]=true}
        x,ok:=n.(ast.Expr);if !ok||p.SpanNode(x)!=i.Span{return true}
        switch x.(type){case *ast.Ident,*ast.SelectorExpr:default:return true}
        source,_:=typedIRMethodSiteSourceOwner(b,f,x)
        if source!=nil{count++;expression=x}
        return true
    })
    if count!=1||expression==nil||directFunctions[expression]{return fail()}
    source,parent:=typedIRMethodSiteSourceOwner(b,f,expression)
    if source==nil||source.Info==nil||source.Type==nil||parent==nil||
        source.Type==dep||p.SourcePackage(f.Package)!=source||
        !types.Identical(source.Info.TypeOf(expression),canonical){return fail()}
    imports:=0
    for _,actual:=range source.Type.Imports(){if actual==dep{imports++}}
    if imports!=1{return fail()}
    var use *ast.Ident
    switch x:=expression.(type){
    case *ast.Ident:use=x
    case *ast.SelectorExpr:
        qualifier,_:=ast.Unparen(x.X).(*ast.Ident)
        if qualifier==nil||source.Info.Selections[x]!=nil{return fail()}
        pkgname,_:=source.Info.Uses[qualifier].(*types.PkgName)
        if pkgname==nil||pkgname.Imported()!=dep{return fail()}
        use=x.Sel
    default:return fail()
    }
    if use==nil||source.Info.Uses[use]!=origin{return fail()}
    if _,generic:=source.Info.Instances[use];generic{return fail()}
    ref,ok:=g.Resolve(f.Instance,expression)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||
        ref.Instance!=inst.ID||ref.Closure!=0||ref.Selection!=nil||
        ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
        ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||
        ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
        !types.Identical(ref.Signature,canonical){return fail()}

    id:=i.Results[0]
    if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Type!=i.Type||
        f.Values[id].Span!=i.Span{return fail()}
    definitions,occurrences:=0,0
    for j:=1;j<len(f.Blocks);j++{
        body:=f.Blocks[j]
        if body.ID!=IRBlockID(j){return fail()}
        for k,op:=range body.Instrs{
            if op.Op==IRFuncRef&&op.Span==i.Span&&op.Symbol==i.Symbol&&op.Instance==i.Instance{occurrences++}
            for _,v:=range op.Results{
                if v!=id{continue}
                if body.ID!=block||k!=index{return fail()}
                definitions++
            }
        }
    }
    if definitions!=1||occurrences!=1{return fail()}
    return &typedIRCheckedExternalFunctionReferenceSite{
        program:p,bindings:b,caller:f,source:source,expression:expression,use:use,
        origin:origin,instance:inst,symbol:i.Symbol,block:block,index:index,
        signature:canonical,typ:i.Type,params:append([]IRTypeID(nil),valueSignature.Params...),
        results:append([]IRTypeID(nil),valueSignature.Results...),
        instruction:typedIRMethodSiteCloneInstruction(i),
    },nil
}

func(a *typedIRCheckedExternalFunctionReferenceSite) same(b *typedIRCheckedExternalFunctionReferenceSite)bool{
    return a!=nil&&b!=nil&&a.program==b.program&&a.bindings==b.bindings&&
        a.caller==b.caller&&a.source==b.source&&a.expression==b.expression&&a.use==b.use&&
        a.origin==b.origin&&a.instance==b.instance&&a.symbol==b.symbol&&a.typ==b.typ&&
        a.block==b.block&&a.index==b.index&&a.signature!=nil&&b.signature!=nil&&
        types.Identical(a.signature,b.signature)&&typedIRManualSameTypeIDs(a.params,b.params)&&
        typedIRManualSameTypeIDs(a.results,b.results)&&reflect.DeepEqual(a.instruction,b.instruction)
}
