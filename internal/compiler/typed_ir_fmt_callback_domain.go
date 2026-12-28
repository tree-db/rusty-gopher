package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
)

// Go fmt catches panics from implicit Error and Stringer calls and
// formats a diagnostic instead of propagating the failure. Keep the
// existing total-return path, or register a provisional scalar value
// callback for the separate final marker/effect proof, or a checked total
// local helper closure without any catcher. Aggregate child
// callbacks and ordinary explicit dispatch retain their prior contract.
func(d *typedIRFmtDomain) proveFormatterCallback(actual *typedIRDynamicType,recovery ...bool)error{
    if actual==nil{return fmt.Errorf("missing native fmt callback type")}
    var selected *typedIRMethodBinding
    for j:=range actual.Methods{
        method:=&actual.Methods[j]
        if method.ID==d.plan.errorMethod{selected=method;break}
        if method.ID==d.plan.stringer{selected=method}
    }
    if selected==nil||selected.Method==nil{return fmt.Errorf("missing selected native fmt callback")}
    // Outer pointer nonnil is checked by the caller, but does not prove
    // a pointer or interface embedded along a promoted receiver path.
    // No promoted implicit fmt callback is authorized by this proof.
    if selected.Selection==nil||len(selected.Index)!=1||len(selected.Selection.Index())!=1{
        return fmt.Errorf("typed-ir native fmt promoted callback receiver %s is not yet proved",actual.Go)
    }
    if selected.Signature==nil||selected.Signature.Params().Len()!=0||
        selected.Signature.Results().Len()!=1||
        !types.Identical(selected.Signature.Results().At(0).Type(),types.Typ[types.String]){
        return fmt.Errorf("typed-ir native fmt callback has different checked signature")
    }
    // A possibly nil direct pointer cannot borrow the ordinary total
    // callback path. Invoke it only under the separate checked recovery
    // proof, preserving the previously sealed direct method identity.
    requirePointer:=len(recovery)==2&&recovery[0]&&recovery[1]
    if requirePointer{
        if _,_,pointer:=typedIRFmtPointerReceiver(actual.Go);pointer&&!typedIRTotalStringMethod(d.q.program,selected.Method)&&d.recordFormatterRecovery(actual,selected){return nil}
        return fmt.Errorf("typed-ir native fmt possibly nil dynamic pointer method receiver %s is not yet proved",actual.Go)
    }
    if !typedIRTotalStringMethod(d.q.program,selected.Method){
        if len(recovery)==1&&recovery[0]&&(d.recordFormatterTotal(actual,selected)||d.recordFormatterRecovery(actual,selected)){return nil}
        return fmt.Errorf("typed-ir native fmt implicit callback %s may need the unimplemented Go fmt recovery boundary",selected.Method.FullName())
    }
    return nil
}

// A compile-time string constant or a conversion of the exact copied
// string receiver has no user callback, nil dereference, checked index,
// division, dynamic assertion, defer or control-flow effect. Resolve
// the actual method declaration with go/types identity, not method,
// fixture or source-package spelling. Other bodies remain ordinary Go
// code but are outside this conservative implicit-formatter scope.
func typedIRTotalStringMethod(p *IRProgram,method *types.Func)bool{
    if p==nil||method==nil||method.Pkg()==nil{return false}
    origin:=method.Origin()
    id:=p.packageIDs[origin.Pkg()]
    if id==0||int(id)>=len(p.Packages){return false}
    source:=p.Packages[id].Source
    if source==nil||source.Type!=origin.Pkg()||source.Info==nil{return false}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||sig.Params().Len()!=0||sig.Results().Len()!=1||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){
        return false
    }
    var decl *ast.FuncDecl
    for _,file:=range source.Files{
        for _,node:=range file.Decls{
            f,ok:=node.(*ast.FuncDecl)
            if !ok||source.Info.Defs[f.Name]!=origin{continue}
            if decl!=nil{return false};decl=f
        }
    }
    if decl==nil||decl.Body==nil||len(decl.Body.List)!=1{return false}
    ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    expr:=ret.Results[0]
    tv:=source.Info.Types[expr]
    if tv.Type!=nil&&tv.Value!=nil&&tv.Value.Kind()==constant.String&&
        types.AssignableTo(tv.Type,types.Typ[types.String]){return true}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
    convert:=source.Info.Types[call.Fun]
    if !convert.IsType()||convert.Type==nil||
        !types.Identical(convert.Type,types.Typ[types.String]){return false}
    receiver,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok||source.Info.Uses[receiver]!=sig.Recv(){return false}
    basic,ok:=types.Unalias(sig.Recv().Type()).Underlying().(*types.Basic)
    return ok&&basic.Kind()==types.String
}
