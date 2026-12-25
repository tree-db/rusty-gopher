package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// A bare local address cannot observe or mutate the binding when its
// only use is an actual direct generated function's unused parameter.
// This is a deliberately narrow source-and-IR proof, not permission to
// send Go pointer cells or arbitrary captured addresses to Rust threads.
type typedIRIgnoredCaptureAddress struct {
    address *ast.UnaryExpr
    call *ast.CallExpr
    function *types.Func
    declaration *ast.FuncDecl
    parameter *types.Var
    index int
}

func typedIRGoIgnoredCaptureAddress(pkg *Package,parents map[ast.Node]ast.Node,capture typedIRCapture,id *ast.Ident)(typedIRIgnoredCaptureAddress,bool){
    var bad typedIRIgnoredCaptureAddress
    if pkg==nil||pkg.Info==nil||capture.Var==nil||id==nil||pkg.Info.Uses[id]!=capture.Var||
        !types.Identical(capture.Var.Type(),capture.Type){return bad,false}
    n:=ast.Node(id)
    for {
        x,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
        if x.X!=n{return bad,false};n=x
    }
    addr,ok:=parents[n].(*ast.UnaryExpr)
    if !ok||addr.Op!=token.AND||addr.X!=n||typedIRNearestOwner(parents,addr)!=capture.Owner{return bad,false}
    outer:=ast.Node(addr)
    for {
        x,ok:=parents[outer].(*ast.ParenExpr);if !ok{break}
        if x.X!=outer{return bad,false};outer=x
    }
    call,ok:=parents[outer].(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid(){return bad,false}
    index:=-1
    for k,arg:=range call.Args{if arg==outer{if index!=-1{return bad,false};index=k}}
    ident,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||index<0{return bad,false}
    function,ok:=pkg.Info.Uses[ident].(*types.Func)
    if !ok||function.Pkg()!=pkg.Type||function.Parent()!=pkg.Type.Scope(){return bad,false}
    signature,ok:=function.Type().(*types.Signature)
    if !ok||signature.Recv()!=nil||signature.Variadic()||
        (signature.TypeParams()!=nil&&signature.TypeParams().Len()!=0)||
        signature.Params().Len()!=len(call.Args)||index>=signature.Params().Len(){return bad,false}
    parameter:=signature.Params().At(index)
    pointer,ok:=parameter.Type().(*types.Pointer)
    if !ok||!types.Identical(pointer.Elem(),capture.Type){return bad,false}
    actual,ok:=pkg.Info.Types[addr]
    if !ok||actual.Type==nil||!types.Identical(actual.Type,parameter.Type()){return bad,false}
    var decl *ast.FuncDecl
    for _,file:=range pkg.Files{
        for _,d:=range file.Decls{
            f,ok:=d.(*ast.FuncDecl)
            if !ok||pkg.Info.Defs[f.Name]!=function{continue}
            if decl!=nil||f.Body==nil||f.Recv!=nil||f.Type.Params==nil{return bad,false}
            decl=f
        }
    }
    if decl==nil{return bad,false}
    // Match the flattened original parameter position, including a
    // physically unnamed field: such a parameter has a real checked
    // signature Var but cannot have a defining identifier or source use.
    position,definitions:=0,0
    for _,field:=range decl.Type.Params.List{
        fieldType,known:=pkg.Info.Types[field.Type]
        if !known||fieldType.Type==nil{return bad,false}
        if len(field.Names)==0{
            if position==index{
                if parameter.Name()!=""||!types.Identical(fieldType.Type,parameter.Type()){return bad,false}
                definitions++
            }
            position++
            continue
        }
        for _,name:=range field.Names{
            if position==index{
                if name.Name=="_"||pkg.Info.Defs[name]!=parameter||!types.Identical(fieldType.Type,parameter.Type()){return bad,false}
                definitions++
            }
            position++
        }
    }
    if position!=signature.Params().Len()||definitions!=1{return bad,false}
    for _,obj:=range pkg.Info.Uses{if obj==parameter{return bad,false}}
    return typedIRIgnoredCaptureAddress{address:addr,call:call,function:function,declaration:decl,parameter:parameter,index:index},true
}

func typedIRVerifyIgnoredCaptureAddress(b *typedIRInstanceBindings,p *IRProgram,owner *IRFunction,slot IRSymbolID,address IRInstr,proof typedIRIgnoredCaptureAddress)bool{
    if b==nil||b.Program!=p||b.Graph==nil||proof.address==nil||proof.call==nil||proof.function==nil||proof.declaration==nil||proof.parameter==nil||
        address.Op!=IRAddress||address.Span!=p.SpanNode(proof.address)||
        len(address.Places)!=1||len(address.Results)!=1||len(address.Inputs)!=0||address.Callee!=0||address.Symbol!=0{return false}
    place:=address.Places[0]
    value:=address.Results[0]
    if place==0||int(place)>=len(owner.Places)||owner.Places[place].Kind!=IRPlaceSymbol||
        owner.Places[place].Symbol!=slot||value==0||int(value)>=len(owner.Values){return false}
    id:=owner.Values[value].Type
    if owner.Values[value].Span!=address.Span||id==0||int(id)>=len(p.Types)||!types.Identical(p.Types[id].Go,proof.parameter.Type()){return false}
    for _,pl:=range owner.Places{if pl.Base==value||pl.Index==value{return false}}
    var call *IRInstr
    definitions:=0
    for _,block:=range owner.Blocks[1:]{
        for _,v:=range block.Term.Inputs{if v==value{return false}}
        for n:=range block.Instrs{
            op:=&block.Instrs[n]
            if op.Callee==value{return false}
            for _,v:=range op.Results{
                if v==value{
                    if op.Op!=IRAddress||op.Span!=address.Span{return false}
                    definitions++
                }
            }
            for k,v:=range op.Inputs{
                if v!=value{continue}
                if call!=nil||op.Op!=IRCall||op.Span!=p.SpanNode(proof.call)||k!=proof.index||op.Callee!=0||
                    op.Closure!=0||op.Receiver!=IRReceiverNone||op.Spread||op.Ellipsis||
                    op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Instance==0{return false}
                call=op
            }
        }
    }
    if definitions!=1||call==nil{return false}
    ref,ok:=b.Graph.Resolve(owner.Instance,proof.call.Fun)
    actual:=b.Graph.Instance(call.Instance)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=proof.function||ref.Instance!=call.Instance||
        actual==nil||actual.Origin!=proof.function||actual.Decl!=proof.declaration||actual.Package!=p.SourcePackage(owner.Package)||
        actual.External||actual.Signature==nil||actual.Signature.Recv()!=nil||actual.Signature.Variadic()||
        proof.index<0||proof.index>=actual.Signature.Params().Len()||actual.Signature.Params().At(proof.index)!=proof.parameter{return false}
    symbol:=p.Symbols[call.Symbol]
    target:=p.Function(call.Symbol)
    if symbol.External||symbol.Object!=proof.function||target==nil||target.Symbol!=call.Symbol||
        target.Instance!=call.Instance||target.Package!=owner.Package||target.Decl!=proof.declaration||target.Body!=proof.declaration.Body||
        target.Receiver!=0||target.Closure!=0||target.InitOwner||target.ManualAdapter!=0||target.localResource!=nil||
        len(target.Blocks)<2||proof.index<0||proof.index>=len(target.Params)||len(call.Inputs)!=len(target.Params){return false}
    parameter:=target.Params[proof.index]
    if parameter==0||int(parameter)>=len(p.Symbols)||p.Symbols[parameter].Object!=proof.parameter||b.locals[target.Instance][proof.parameter]!=parameter{return false}
    parameterType:=p.Symbols[parameter].Type
    if parameterType==0||int(parameterType)>=len(p.Types)||!types.Identical(p.Types[parameterType].Go,proof.parameter.Type()){return false}
    for _,ids:=range [][]IRSymbolID{target.Captures,target.CapturedCells,target.Results}{for _,s:=range ids{if s==parameter{return false}}}
    for _,pl:=range target.Places{if pl.Kind==IRPlaceSymbol&&pl.Symbol==parameter{return false}}
    for _,block:=range target.Blocks[1:]{
        for _,op:=range block.Instrs{
            if op.Symbol==parameter{return false}
            for _,pl:=range op.Places{if irGoCaptureRoot(target,pl,parameter){return false}}
        }
    }
    return true
}
