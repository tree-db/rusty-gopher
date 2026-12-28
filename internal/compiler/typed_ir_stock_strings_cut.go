package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// Exact selected public and private strings.Cut declarations are additional
// provenance for the existing raw-byte search provider, not authority for
// unrelated strings operations, startup or an arbitrary same-shaped API.
func typedIRStringCutSignature(fn *types.Func)bool{
    if fn==nil||fn.Origin()!=fn||fn.Name()!="Cut"||fn.Pkg()==nil||fn.Pkg().Scope().Lookup("Cut")!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    return ok&&sig.Recv()==nil&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        irStdSignature(sig,false,[]types.Type{types.Typ[types.String],types.Typ[types.String]},[]types.Type{types.Typ[types.String],types.Typ[types.String],types.Typ[types.Bool]})
}

// The independently checked pinned internal body searches its exact Index
// then returns the two raw slices, or the original and empty string. Refuse
// changed source objects, bounds, control or extra effects.
func typedIRStringCutInternalBody(d *ast.FuncDecl,info *types.Info,fn,index *types.Func)bool{
    if d==nil||d.Body==nil||info==nil||!typedIRStringCutSignature(fn)||!typedIRStringIndexSignature(index)||
        fn.Pkg()!=index.Pkg()||info.Defs[d.Name]!=fn||len(d.Body.List)!=2{return false}
    sig:=fn.Type().(*types.Signature)
    ident:=func(x ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==obj}
    iff,ok:=d.Body.List[0].(*ast.IfStmt)
    if !ok||iff.Else!=nil||iff.Body==nil||len(iff.Body.List)!=1{return false}
    init,ok:=iff.Init.(*ast.AssignStmt)
    if !ok||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1{return false}
    variable,ok:=init.Lhs[0].(*ast.Ident)
    if !ok{return false}
    pos,ok:=info.Defs[variable].(*types.Var)
    if !ok||pos.Pkg()!=fn.Pkg()||!types.Identical(pos.Type(),types.Typ[types.Int]){return false}
    call,ok:=ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2||!ident(call.Fun,index)||
        !ident(call.Args[0],sig.Params().At(0))||!ident(call.Args[1],sig.Params().At(1))||
        !types.Identical(info.TypeOf(call),types.Typ[types.Int]){return false}
    cond,ok:=ast.Unparen(iff.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.GEQ||!ident(cond.X,pos){return false}
    zero:=info.Types[ast.Unparen(cond.Y)].Value
    if zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0{return false}
    found,ok:=iff.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(found.Results)!=3||!ident(found.Results[2],types.Universe.Lookup("true")){return false}
    before,ok:=ast.Unparen(found.Results[0]).(*ast.SliceExpr)
    if !ok||before.Slice3||before.Low!=nil||before.High==nil||before.Max!=nil||
        !ident(before.X,sig.Params().At(0))||!ident(before.High,pos){return false}
    after,ok:=ast.Unparen(found.Results[1]).(*ast.SliceExpr)
    if !ok||after.Slice3||after.Low==nil||after.High!=nil||after.Max!=nil||!ident(after.X,sig.Params().At(0)){return false}
    sum,ok:=ast.Unparen(after.Low).(*ast.BinaryExpr)
    if !ok||sum.Op!=token.ADD||!ident(sum.X,pos){return false}
    length,ok:=ast.Unparen(sum.Y).(*ast.CallExpr)
    if !ok||length.Ellipsis.IsValid()||len(length.Args)!=1||!ident(length.Fun,types.Universe.Lookup("len"))||
        !ident(length.Args[0],sig.Params().At(1)){return false}
    missing,ok:=d.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(missing.Results)!=3||!ident(missing.Results[0],sig.Params().At(0))||
        !ident(missing.Results[2],types.Universe.Lookup("false")){return false}
    empty:=info.Types[ast.Unparen(missing.Results[1])].Value
    return empty!=nil&&empty.Kind()==constant.String&&constant.StringVal(empty)==""&&
        types.Identical(info.TypeOf(before),types.Typ[types.String])&&types.Identical(info.TypeOf(after),types.Typ[types.String])
}

// Both physical input SSA rows must be the original sampled raw-string
// operands, including nested direct calls and global/local identities.
// Typed result tuple already joined by the common external call checker.
func(s *typedIRStringIndexProvider) checkCutArguments(site *typedIRCheckedExternalFunctionSite)error{
    i:=site.instruction
    if !typedIRStringCutSignature(site.origin)||site.origin!=s.cut||len(site.expression.Args)!=2||
        len(i.Inputs)!=2||(len(i.Results)!=0&&len(i.Results)!=3)||
        !types.Identical(site.source.Info.TypeOf(site.expression),site.signature.Results()){
        return irUnsupported(i.Span,"different canonical ordinary strings.Cut tuple")
    }
    // Ordinary multi-result call lowering allocates the checked result
    // types consecutively in signature order, before any consumer. The
    // two string slots may not exchange IDs even in a newly prepared site.
    for j,id:=range i.Results{
        if id!=i.Results[0]+IRValueID(j){return irUnsupported(i.Span,"different actual strings.Cut ordered result producers")}
    }
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing checked strings.Cut sampled producer census")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,types.Typ[types.String],false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,types.Typ[types.String],0,&budget,&last){
            return irUnsupported(i.Span,"different checked strings.Cut sampled argument source/order")
        }
    }
    return nil
}

// Keep the original strings.Index byte search exact, shared as pure
// expression text for Cut. The bounds guard precedes subtraction.
const typedIRStringIndexRawScan = "if __rg_needle.is_empty() { 0i64 } else if __rg_hay.len() < __rg_needle.len() { -1i64 } else { let mut __rg_found = -1i64; for __rg_start in 0..=(__rg_hay.len()-__rg_needle.len()) { if &__rg_hay[__rg_start..__rg_start+__rg_needle.len()] == __rg_needle.as_slice() { __rg_found = __rg_start as i64; break; } } __rg_found }"

func typedIRStringCutInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if len(i.Inputs)!=2||(len(i.Results)!=0&&len(i.Results)!=3){return "",true,irUnsupported(i.Span,"different actual strings.Cut result arity")}
    for j,v:=range i.Results{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        want:="Vec<u8>";if j==2{want="bool"}
        if rust!=want{return "",true,irUnsupported(i.Span,"different actual strings.Cut Rust result carrier")}
    }
    expr:=fmt.Sprintf("{ let __rg_hay = &(%s); let __rg_needle = &(%s); let __rg_cut = %s; if __rg_cut < 0i64 { (__rg_hay.to_vec(), Vec::<u8>::new(), false) } else { let __rg_at = __rg_cut as usize; (__rg_hay[..__rg_at].to_vec(), __rg_hay[__rg_at+__rg_needle.len()..].to_vec(), true) } }",e.value(i.Inputs[0]),e.value(i.Inputs[1]),typedIRStringIndexRawScan)
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return fmt.Sprintf("{ let (__rg_before,__rg_after,__rg_found) = %s; %s = __rg_before; %s = __rg_after; %s = __rg_found; }\n",expr,e.value(i.Results[0]),e.value(i.Results[1]),e.value(i.Results[2])),true,nil
}
