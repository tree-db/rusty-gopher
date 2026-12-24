package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// A checked direct invocation of an actual external source dependency
// function. This receipt describes only the real caller,
// external graph instance and ordinary evaluated ABI. It is not a
// manual provider, a source/module-selection proof, an import receipt,
// or authority to omit any external initializer. A separately explicit
// canonical source-check-only dependency owner must supply origin.
type typedIRCheckedExternalFunctionSite struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    caller *IRFunction
    source *Package
    expression *ast.CallExpr
    origin *types.Func
    instance *typedIRInstance
    symbol IRSymbolID
    block IRBlockID
    index int
    signature *types.Signature
    params,results []IRTypeID
    instruction IRInstr
}

// Use the actual canonical typed parameter/result slots; go/types
// callable identity ignores receiver metadata that may be retained
// on an otherwise identical interned signature. That does not
// authorize a receiver adaptation or generic source declaration.
func typedIRExternalFunctionSignature(p *IRProgram,id IRTypeID,want *types.Signature)(IRType,bool){
    if p==nil||id==0||int(id)>=len(p.Types)||want==nil{return IRType{},false}
    row:=p.Types[id]
    if row.ID!=id||row.Kind!=IRTypeSignature||row.Variadic||row.Go==nil||
        len(row.Params)!=want.Params().Len()||len(row.Results)!=want.Results().Len(){return IRType{},false}
    normalized:=typedIRSignatureWithoutReceiver(row.Go.Underlying())
    if normalized==nil||!types.Identical(normalized,want){return IRType{},false}
    for _,group:=range []struct{ids []IRTypeID;tuple *types.Tuple}{{row.Params,want.Params()},{row.Results,want.Results()}}{
        for j,tid:=range group.ids{
            if tid==0||int(tid)>=len(p.Types)||p.Types[tid].ID!=tid||p.Types[tid].Go==nil||
                !types.Identical(p.Types[tid].Go,group.tuple.At(j).Type()){return IRType{},false}
        }
    }
    return row,true
}

// The original explicit external-v1 (and private owned-state v2)
// caller route remains non-stock, exactly as before. Source-only
// package ownership and real startup/effect authorization are
// separate from this per-call structural receipt.
func typedIRCheckedExternalFunctionCall(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,
    index int,origin *types.Func)(*typedIRCheckedExternalFunctionSite,error){
    if !typedIRDirectDependencyCallContext(b,f,block,index,origin){
        return nil,fmt.Errorf("missing actual checked external function call owner")
    }
    if b.Program.StockPaths[origin.Pkg().Path()]{
        return nil,irUnsupported(f.Blocks[block].Instrs[index].Span,"unproved actual direct ordinary external dependency function call")
    }
    return typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,origin)
}

func typedIRDirectDependencyCallContext(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,index int,origin *types.Func)bool{
    return b!=nil&&b.Program!=nil&&b.Graph!=nil&&f!=nil&&f.Instance!=0&&f.ManualAdapter==0&&
        b.Program.Function(f.Symbol)==f&&block!=0&&int(block)<len(f.Blocks)&&
        f.Blocks[block].ID==block&&index>=0&&index<len(f.Blocks[block].Instrs)&&
        origin!=nil&&origin.Origin()==origin&&origin.Pkg()!=nil&&origin.Exported()&&
        origin.Parent()==origin.Pkg().Scope()&&origin.Pkg().Scope().Lookup(origin.Name())==origin
}

// Common structural part only. This does NOT select or authorize a
// dependency, stock package, source region, function, effect, startup,
// output ABI or native/manual implementation. A future explicit
// capsule caller must first establish the actual canonical supplied
// origin in its independently authenticated selected owner and after
// this proof establish the same exact retained source/import site.
// No allow-stock switch or package-path substitution exists. The
// only current caller is the strict non-stock route above.
func typedIRCheckedDirectDependencyFunctionCall(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,
    index int,origin *types.Func)(*typedIRCheckedExternalFunctionSite,error){
    if !typedIRDirectDependencyCallContext(b,f,block,index,origin){
        return nil,fmt.Errorf("missing actual checked external function call owner")
    }
    p,g:=b.Program,b.Graph
    i:=f.Blocks[block].Instrs[index]
    fail:=func()(*typedIRCheckedExternalFunctionSite,error){
        return nil,irUnsupported(i.Span,"unproved actual direct ordinary external dependency function call")
    }
    // Only a real external graph declaration: never a local source
    // shell or a manufactured body. The selected owner policy is
    // deliberately outside this structural proof.
    dep:=origin.Pkg()
    if p.Compiler==nil||p.Compiler.fs==nil||!dep.Complete()||dep.Path()==""||
        p.packageIDs[dep]!=0||g.packages[dep]!=nil||
        i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||
        i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||
        i.Constant!=nil||i.Index!=0||i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
    declared,_:=origin.Type().(*types.Signature)
    if declared==nil||declared.Recv()!=nil||declared.Variadic()||
        typedIRParamLen(declared.TypeParams())!=0||typedIRParamLen(declared.RecvTypeParams())!=0{
        return fail()
    }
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
    callSignature,callOK:=typedIRExternalFunctionSignature(p,i.Type,canonical)
    if !ok||!callOK||sym.Type!=i.Type||
        !typedIRManualSameTypeIDs(symbolSignature.Params,callSignature.Params)||
        !typedIRManualSameTypeIDs(symbolSignature.Results,callSignature.Results)||
        len(i.Inputs)!=len(callSignature.Params)||
        len(i.Results)!=0&&len(i.Results)!=len(callSignature.Results){return fail()}

    // The original local checked source must really name this
    // canonical external object and directly import its actual
    // package. This does not itself own that import's initialization.
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||
        p.fileIDs[file.AST]!=i.Span.File{return fail()}
    var expression *ast.CallExpr
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        x,ok:=n.(*ast.CallExpr)
        if !ok||p.SpanNode(x)!=i.Span{return true}
        source,_:=typedIRMethodSiteSourceOwner(b,f,x)
        if source!=nil{count++;expression=x}
        return true
    })
    if count!=1||expression==nil||expression.Ellipsis.IsValid(){return fail()}
    source,parent:=typedIRMethodSiteSourceOwner(b,f,expression)
    if source==nil||source.Info==nil||source.Type==nil||parent==nil||
        source.Type==dep||p.SourcePackage(f.Package)!=source{return fail()}
    imports:=0
    for _,actual:=range source.Type.Imports(){if actual==dep{imports++}}
    if imports!=1{return fail()}
    var use *ast.Ident
    switch x:=ast.Unparen(expression.Fun).(type){
    case *ast.Ident:use=x // actual dot-imported canonical object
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
    ref,ok:=g.Resolve(f.Instance,expression.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||
        ref.Instance!=inst.ID||ref.Closure!=0||ref.Selection!=nil||
        ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
        ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||
        ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
        !types.Identical(ref.Signature,canonical){return fail()}

    // C's existing normalized arguments have already been evaluated
    // in their actual source order (including sole multi-result
    // forwarding where Go permits it). Check the real physical SSA
    // definitions, ordinary tuple types and dominance; no hidden
    // callee/receiver/capture/variadic environment is supplied.
    definitions:=map[IRValueID]int{}
    positions:=map[IRValueID]typedIRStaticCallablePosition{}
    calls:=0
    for j:=1;j<len(f.Blocks);j++{
        body:=f.Blocks[j]
        if body.ID!=IRBlockID(j){return fail()}
        for k,op:=range body.Instrs{
            if op.Op==IRCall&&reflect.DeepEqual(op,i){calls++}
            for _,id:=range op.Results{
                definitions[id]++;positions[id]=typedIRStaticCallablePosition{body.ID,k}
            }
        }
    }
    if calls!=1{return fail()}
    callPos:=typedIRStaticCallablePosition{block,index}
    for j,id:=range i.Inputs{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||
            f.Values[id].Type!=callSignature.Params[j]||definitions[id]!=1||
            !typedIRStaticCallableDominates(f,positions[id],callPos){return fail()}
    }
    for j,id:=range i.Results{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||
            f.Values[id].Type!=callSignature.Results[j]||f.Values[id].Span!=i.Span||
            definitions[id]!=1||positions[id]!=callPos{return fail()}
    }
    return &typedIRCheckedExternalFunctionSite{
        program:p,bindings:b,caller:f,source:source,expression:expression,
        origin:origin,instance:inst,symbol:i.Symbol,block:block,index:index,
        signature:canonical,params:append([]IRTypeID(nil),callSignature.Params...),
        results:append([]IRTypeID(nil),callSignature.Results...),
        instruction:typedIRMethodSiteCloneInstruction(i),
    },nil
}

// A final provider can recheck the exact same original source site
// against the same graph/physical instruction. Neither a copied
// signature nor another call to the same external function suffices.
func(a *typedIRCheckedExternalFunctionSite) same(b *typedIRCheckedExternalFunctionSite)bool{
    return a!=nil&&b!=nil&&a.program==b.program&&a.bindings==b.bindings&&
        a.caller==b.caller&&a.source==b.source&&a.expression==b.expression&&
        a.origin==b.origin&&a.instance==b.instance&&a.symbol==b.symbol&&
        a.block==b.block&&a.index==b.index&&a.signature!=nil&&b.signature!=nil&&
        types.Identical(a.signature,b.signature)&&typedIRManualSameTypeIDs(a.params,b.params)&&
        typedIRManualSameTypeIDs(a.results,b.results)&&reflect.DeepEqual(a.instruction,b.instruction)
}
