package compiler

import (
    "go/ast"
    "go/types"
)

// Source ownership of a canonical native pointer exposed by a checked
// translated factory result is distinct from authorization of the
// caller's actual bound method. The future consumer must first hold
// the original immutable E checked method-site receipt and the
// provider's exact operation/instance proof. This helper only traces
// its sampled direct factory result to the real source import edge.
type typedIRFactoryMethodExposure struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    caller *IRFunction
    methodResult,receiver IRValueID
    methodInstance IRInstanceID
    selector *ast.SelectorExpr
    call *ast.CallExpr
    factory *typedIRInstance
    factorySymbol IRSymbolID
    owner *Package
    ownerID IRPackageID
    ownerFile IRFileID
    result *ast.Field
    stockType *types.TypeName
    typeUse *ast.Ident
}

func typedIRFactoryDirectImport(source,dep *types.Package) bool {
    if source==nil||dep==nil{return false}
    for _,actual:=range source.Imports(){if actual==dep{return true}}
    return false
}

// A qualified (or checked dot-imported) original type/function
// identifier must designate the exact canonical object and package.
// Source spelling and a reachable stock package alone are not proof.
func typedIRFactoryImportUse(info *types.Info,expr ast.Expr,object types.Object) (*ast.Ident,bool) {
    if info==nil||expr==nil||object==nil||object.Pkg()==nil{return nil,false}
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident:
        return x,info.Uses[x]==object
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(x.X).(*ast.Ident)
        if id==nil||info.Uses[x.Sel]!=object||info.Selections[x]!=nil{return nil,false}
        name,_:=info.Uses[id].(*types.PkgName)
        return x.Sel,name!=nil&&name.Imported()==object.Pkg()
    }
    return nil,false
}

// The caller's already sampled operand must be exactly the result of
// this original checked direct source call, not a similar pointer SSA
// value or another call of the same function. No mutable local/capture,
// promoted path, type assertion, indirect call or generic source
// substitution is admitted in this first small source-exposure class.
func prepareTypedIRFactoryMethodExposure(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,
    selector *ast.SelectorExpr,method typedIRCallableRef,stockType *types.TypeName)(*typedIRFactoryMethodExposure,error){
    bad:=func()(*typedIRFactoryMethodExposure,error){
        return nil,irUnsupported(i.Span,"unproved canonical native method factory-result source owner")
    }
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.Instance==0||f.Closure!=0||f.InitOwner||
        selector==nil||stockType==nil||stockType.Pkg()==nil||stockType.IsAlias()||
        i.Op!=IRMethodRef||i.Receiver!=IRReceiverPointer||i.Callee!=0||len(i.Inputs)!=1||
        len(i.Results)!=1||len(i.FieldPath)!=0||len(i.Places)!=0{return bad()}
    p:=b.Program
    source:=p.SourcePackage(f.Package)
    if p.Function(f.Symbol)!=f||source==nil||source.Type==nil||source.Info==nil{return bad()}
    stock:=stockType.Pkg()
    if !stock.Complete()||stock.Scope().Lookup(stockType.Name())!=stockType||!p.StockPaths[stock.Path()]||
        p.packageIDs[stock]!=0{return bad()}
    named,_:=stockType.Type().(*types.Named)
    if named==nil||named.Obj()!=stockType||named.TypeParams().Len()!=0{return bad()}
    pointer:=types.NewPointer(named)
    actual,found:=b.Graph.Resolve(f.Instance,selector)
    if !found||actual.Kind!=typedIRBoundMethod||actual.DynamicInterface||
        actual.Selection==nil||actual.Selection!=source.Info.Selections[selector]||
        actual.Selection.Kind()!=types.MethodVal||actual.ReceiverMode!=typedIRPointerReceiver||
        actual.ReceiverBase!=selector.X||len(actual.ReceiverPath)!=0||actual.Origin==nil||
        actual.Origin.Pkg()!=stock||actual.Instance!=i.Instance||b.functions[i.Instance]!=i.Symbol||
        actual.ReceiverType==nil||actual.DeclaredReceiver==nil||
        !types.Identical(actual.ReceiverType,pointer)||!types.Identical(actual.DeclaredReceiver,pointer)||
        actual.Signature==nil{return bad()}
    if method.Kind!=actual.Kind||method.Selection!=actual.Selection||method.ReceiverMode!=actual.ReceiverMode||
        method.ReceiverBase!=actual.ReceiverBase||method.Instance!=actual.Instance||method.Origin!=actual.Origin||
        len(method.ReceiverPath)!=0||method.Signature==nil||method.ReceiverType==nil||method.DeclaredReceiver==nil||
        !types.Identical(method.Signature,actual.Signature)||
        !types.Identical(method.ReceiverType,pointer)||!types.Identical(method.DeclaredReceiver,pointer){return bad()}
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return bad()}
    member:=b.Graph.Instance(i.Instance)
    row:=p.Symbols[i.Symbol]
    if member==nil||!member.External||member.Origin!=actual.Origin||!row.External||
        row.Object!=actual.Origin||member.Signature==nil||member.Signature.Recv()==nil||
        !types.Identical(member.Signature.Recv().Type(),pointer)||
        !typedIRStockBoundSignatureMatches(actual.Signature,member.Signature){return bad()}
    recv,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil||!types.Identical(recv,pointer){return bad()}
    resultType,err:=irInterfaceValueType(p,f,i.Results[0])
    if err!=nil||!typedIRStockBoundSignatureMatches(resultType,member.Signature){return bad()}
    if p.Compiler==nil||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Package!=f.Package||
        p.Files[f.File].AST==nil||p.Files[f.File].Source==nil{return bad()}

    call,_:=ast.Unparen(selector.X).(*ast.CallExpr)
    if call==nil||call.Fun==nil||call.Ellipsis.IsValid(){return bad()}
    factoryRef,found:=b.Graph.Resolve(f.Instance,call.Fun)
    if !found||factoryRef.Kind!=typedIRDirectFunction||factoryRef.Instance==0||
        factoryRef.Origin==nil||factoryRef.Signature==nil||factoryRef.Signature.Recv()!=nil||
        factoryRef.Signature.Variadic()||factoryRef.Signature.TypeParams().Len()!=0||
        factoryRef.Signature.Results().Len()!=1||
        !types.Identical(factoryRef.Signature.Results().At(0).Type(),pointer){return bad()}
    factory:=b.Graph.Instance(factoryRef.Instance)
    if factory==nil||factory.External||factory.InitOwner||len(factory.Args)!=0||
        factory.Origin!=factoryRef.Origin||factory.Package==nil||factory.Package==source||
        factory.Package.Type==nil||factory.Package.Info==nil||factory.Decl==nil||factory.Decl.Recv!=nil||
        factory.Signature==nil||!types.Identical(factory.Signature,factoryRef.Signature){return bad()}
    owner:=factory.Package
    ownerID:=p.packageIDs[owner.Type]
    if ownerID==0||p.SourcePackage(ownerID)!=owner||
        !typedIRFactoryDirectImport(source.Type,owner.Type)||!typedIRFactoryDirectImport(owner.Type,stock){return bad()}
    if factory.Origin.Pkg()!=owner.Type||owner.Type.Scope().Lookup(factory.Origin.Name())!=factory.Origin||
        owner.Info.Defs[factory.Decl.Name]!=factory.Origin{return bad()}
    if _,ok:=typedIRFactoryImportUse(source.Info,call.Fun,factory.Origin);!ok{return bad()}

    factorySymbol:=b.functions[factory.ID]
    factoryFn:=p.Function(factorySymbol)
    if factorySymbol==0||int(factorySymbol)>=len(p.Symbols)||factoryFn==nil||factoryFn.Instance!=factory.ID||
        factoryFn.Package!=ownerID||factoryFn.Decl!=factory.Decl||factoryFn.Closure!=0||factoryFn.InitOwner||
        p.Symbols[factorySymbol].External||p.Symbols[factorySymbol].Object!=factory.Origin{return bad()}
    // C has already evaluated this receiver expression once. Bind that
    // unique actual sampled result to the direct factory IRCall.
    var birth *IRInstr
    for _,block:=range f.Blocks[1:]{for index:=range block.Instrs{
        op:=&block.Instrs[index]
        for _,v:=range op.Results{if v==i.Inputs[0]{
            if birth!=nil{return bad()};birth=op
        }}
    }}
    if birth==nil||birth.Op!=IRCall||birth.Callee!=0||birth.Receiver!=IRReceiverNone||
        len(birth.FieldPath)!=0||len(birth.Places)!=0||birth.Symbol!=factorySymbol||
        birth.Instance!=factory.ID||len(birth.Results)!=1||birth.Type==0||
        int(birth.Type)>=len(p.Types)||p.Types[birth.Type].Go==nil||
        !types.Identical(p.Types[birth.Type].Go,factory.Signature)||
        birth.Span!=p.Span(f.File,call){return bad()}
    if len(birth.Inputs)!=factory.Signature.Params().Len(){return bad()}
    for n,v:=range birth.Inputs{
        t,err:=irInterfaceValueType(p,f,v)
        if err!=nil||!types.Identical(t,factory.Signature.Params().At(n).Type()){return bad()}
    }

    // The actual source factory signature itself must expose the
    // canonical pointer through a physical explicit result type.
    // Generic result parameters, alias chains, inferred/local values
    // and unowned external sources do not qualify in this first slice.
    declared,_:=factory.Origin.Type().(*types.Signature)
    if declared==nil||declared.Recv()!=nil||declared.TypeParams().Len()!=0||
        declared.Results().Len()!=1||!types.Identical(declared.Results().At(0).Type(),pointer)||
        factory.Decl.Type==nil||factory.Decl.Type.Results==nil||
        len(factory.Decl.Type.Results.List)!=1{return bad()}
    field:=factory.Decl.Type.Results.List[0]
    if field==nil||len(field.Names)>1||field.Type==nil{return bad()}
    actualFieldType:=owner.Info.TypeOf(field.Type)
    if actualFieldType==nil||!types.Identical(actualFieldType,pointer){return bad()}
    star,_:=ast.Unparen(field.Type).(*ast.StarExpr)
    if star==nil{return bad()}
    use,ok:=typedIRFactoryImportUse(owner.Info,star.X,stockType)
    if !ok{return bad()}
    var ownerFile IRFileID
    for _,file:=range owner.Files{
        for _,node:=range file.Decls{if node==factory.Decl{
            if ownerFile!=0{return bad()}
            ownerFile=p.fileIDs[file]
            if ownerFile==0||int(ownerFile)>=len(p.Files)||p.Files[ownerFile].AST!=file||
                p.Files[ownerFile].Package!=ownerID||p.Files[ownerFile].Source==nil{return bad()}
        }}
    }
    if ownerFile==0||factoryFn.File!=ownerFile{return bad()}
    return &typedIRFactoryMethodExposure{program:p,bindings:b,caller:f,methodResult:i.Results[0],
        receiver:i.Inputs[0],methodInstance:i.Instance,selector:selector,call:call,factory:factory,
        factorySymbol:factorySymbol,owner:owner,ownerID:ownerID,ownerFile:ownerFile,result:field,
        stockType:stockType,typeUse:use},nil
}

func(a *typedIRFactoryMethodExposure) same(b *typedIRFactoryMethodExposure) bool {
    return a!=nil&&b!=nil&&*a==*b
}

// The receipt intentionally has no registration or runtime operation
// method yet. Its future consumer must recheck the exact immutable E
// checked method-site receipt and the provider's actual operation and
// selected stock startup source, prepare this exposure again, compare
// same, then record only ownerID's canonical stockType import edge.
// Do not register an inferred import in the caller or use this helper
// to authorize a native method on its own.
