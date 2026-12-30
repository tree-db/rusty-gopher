package compiler

// Direct-only additions to the existing ordinary raw strings owner.
// The selected SDK source, physical argument samples, and existing
// SplitN/raw byte kernels remain the authority. No retained callable,
// additional stock state, package owner, or new runtime is provided.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
)

func typedIRStringSplitAffixSignature(fn *types.Func,name string)bool{
    if fn==nil||fn.Name()!=name||fn.Origin()!=fn||fn.Pkg()==nil||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(name)!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return false}
    var result types.Type
    switch name{
    case "Split":result=types.NewSlice(types.Typ[types.String])
    case "HasPrefix","HasSuffix":result=types.Typ[types.Bool]
    default:return false
    }
    return irStdSignature(sig,false,[]types.Type{types.Typ[types.String],types.Typ[types.String]},[]types.Type{result})
}
func typedIRStringSplitAffixReturn(d *ast.FuncDecl,info *types.Info,fn *types.Func)ast.Expr{
    if d==nil||d.Body==nil||d.Recv!=nil||len(d.Body.List)!=1||info==nil||info.Defs[d.Name]!=fn{return nil}
    ret,ok:=d.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return nil}
    return ast.Unparen(ret.Results[0])
}
func typedIRStringSplitAffixID(info *types.Info,e ast.Expr,obj types.Object)bool{
    if e==nil||obj==nil{return false}
    id,ok:=ast.Unparen(e).(*ast.Ident)
    return ok&&info.Uses[id]==obj
}
func typedIRStringSplitAffixConst(info *types.Info,e ast.Expr,want int64)bool{
    if e==nil{return false}
    v:=info.Types[ast.Unparen(e)].Value
    if v==nil||v.Kind()!=constant.Int{return false}
    n,ok:=constant.Int64Val(v)
    return ok&&n==want
}
func typedIRStringSplitPublicSource(d *ast.FuncDecl,info *types.Info,public,gen *types.Func)bool{
    if !typedIRStringSplitAffixSignature(public,"Split")||gen==nil||gen.Pkg()!=public.Pkg()||
        gen.Parent()!=public.Pkg().Scope()||gen.Name()!="genSplit"||public.Pkg().Scope().Lookup("genSplit")!=gen{return false}
    call,ok:=typedIRStringSplitAffixReturn(d,info,public).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=4||!typedIRStringSplitAffixID(info,call.Fun,gen){return false}
    sig:=public.Type().(*types.Signature)
    return typedIRStringSplitAffixID(info,call.Args[0],sig.Params().At(0))&&
        typedIRStringSplitAffixID(info,call.Args[1],sig.Params().At(1))&&
        typedIRStringSplitAffixConst(info,call.Args[2],0)&&typedIRStringSplitAffixConst(info,call.Args[3],-1)&&
        types.Identical(info.TypeOf(call),sig.Results().At(0).Type())
}
func typedIRStringAffixPublicSource(d *ast.FuncDecl,info *types.Info,public,target *types.Func,name string)bool{
    if !typedIRStringSplitAffixSignature(public,name)||!typedIRStringSplitAffixSignature(target,name)||
        public.Pkg().Path()!="strings"||target.Pkg().Path()!="internal/stringslite"||
        !types.Identical(public.Type(),target.Type()){return false}
    call,ok:=typedIRStringSplitAffixReturn(d,info,public).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2{return false}
    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||info.Selections[sel]!=nil||info.Uses[sel.Sel]!=target{return false}
    q,ok:=ast.Unparen(sel.X).(*ast.Ident)
    if !ok{return false}
    owner,ok:=info.Uses[q].(*types.PkgName)
    sig:=public.Type().(*types.Signature)
    return ok&&owner.Imported()==target.Pkg()&&typedIRStringSplitAffixID(info,call.Args[0],sig.Params().At(0))&&
        typedIRStringSplitAffixID(info,call.Args[1],sig.Params().At(1))&&types.Identical(info.TypeOf(call),types.Typ[types.Bool])
}
func typedIRStringAffixInternalSource(d *ast.FuncDecl,info *types.Info,fn *types.Func,name string)bool{
    if !typedIRStringSplitAffixSignature(fn,name)||fn.Pkg().Path()!="internal/stringslite"{return false}
    sig:=fn.Type().(*types.Signature)
    s,affix:=sig.Params().At(0),sig.Params().At(1)
    length:=func(e ast.Expr,obj types.Object)bool{
        if e==nil{return false}
        c,ok:=ast.Unparen(e).(*ast.CallExpr)
        return ok&&!c.Ellipsis.IsValid()&&len(c.Args)==1&&typedIRStringSplitAffixID(info,c.Fun,types.Universe.Lookup("len"))&&
            typedIRStringSplitAffixID(info,c.Args[0],obj)&&types.Identical(info.TypeOf(c),types.Typ[types.Int])
    }
    both,ok:=typedIRStringSplitAffixReturn(d,info,fn).(*ast.BinaryExpr)
    if !ok||both.Op!=token.LAND{return false}
    guard,ok:=ast.Unparen(both.X).(*ast.BinaryExpr)
    if !ok||guard.Op!=token.GEQ||!length(guard.X,s)||!length(guard.Y,affix){return false}
    eq,ok:=ast.Unparen(both.Y).(*ast.BinaryExpr)
    if !ok||eq.Op!=token.EQL||!typedIRStringSplitAffixID(info,eq.Y,affix){return false}
    view,ok:=ast.Unparen(eq.X).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Max!=nil||!typedIRStringSplitAffixID(info,view.X,s)||
        !types.Identical(info.TypeOf(view),types.Typ[types.String])||!types.Identical(info.TypeOf(both),types.Typ[types.Bool]){return false}
    switch name{
    case "HasPrefix":return view.Low==nil&&length(view.High,affix)
    case "HasSuffix":
        if view.High!=nil||view.Low==nil{return false}
        low,ok:=ast.Unparen(view.Low).(*ast.BinaryExpr)
        return ok&&low.Op==token.SUB&&length(low.X,s)&&length(low.Y,affix)
    default:return false
    }
}

// These operations have no retained or dormant source-only authority.
func(s *typedIRStringIndexProvider) splitAffixOrigin(fn *types.Func)bool{
    return s!=nil&&fn!=nil&&(fn==s.split||fn==s.hasPrefix||fn==s.hasSuffix)
}
func(s *typedIRStringIndexProvider) checkSplitAffixArguments(site *typedIRCheckedExternalFunctionSite)error{
    if s==nil||site==nil||site.expression==nil||site.caller==nil{return fmt.Errorf("missing actual strings Split/affix site")}
    i:=site.instruction
    if !s.splitAffixOrigin(site.origin)||!typedIRStringSplitAffixSignature(site.origin,site.origin.Name())||
        len(site.expression.Args)!=2||len(i.Inputs)!=2||len(i.Results)>1{return irUnsupported(i.Span,"different canonical ordinary strings Split/affix operation")}
    result:=site.origin.Type().(*types.Signature).Results().At(0).Type()
    if !types.Identical(site.source.Info.TypeOf(site.expression),result){return irUnsupported(i.Span,"different actual strings Split/affix result")}
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing checked strings Split/affix sampled frame")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        want:=types.Typ[types.String]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,want,false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,want,0,&budget,&last){
            return irUnsupported(i.Span,"different actual strings Split/affix argument source/order")
        }
    }
    return nil
}
// Both emitted byte operands have already been sampled by ordinary SSA.
// Split uses the existing independently authenticated SplitN kernel
// with its actual canonical constant negative count, preserving exact
// raw rune boundaries and Go slice backing. Affixes compare raw bytes.
func typedIRStringSplitAffixInstruction(e irRustEmitter,i IRInstr,origin *types.Func)(string,bool,error){
    if origin==nil||!typedIRStringSplitAffixSignature(origin,origin.Name())||i.Op!=IRCall||
        len(i.Inputs)!=2||len(i.Results)>1{return "",true,irUnsupported(i.Span,"different actual strings Split/affix arity")}
    for _,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        raw,err:=e.rustType(t);if err!=nil{return "",true,err}
        if raw!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different strings Split/affix argument carrier")}
    }
    want:="bool"
    if origin.Name()=="Split"{want="crate::go_memory::Slice<Vec<u8>>"}
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        raw,err:=e.rustType(t);if err!=nil{return "",true,err}
        if raw!=want{return "",true,irUnsupported(i.Span,"different strings Split/affix result carrier")}
    }
    var expr string
    switch origin.Name(){
    case "Split":
        expr=fmt.Sprintf("{ let __rg_input = &(%s); let __rg_sep = &(%s); let __rg_n = -1i64; %s }",e.value(i.Inputs[0]),e.value(i.Inputs[1]),strings.Replace(typedIRStringSplitNBody,"RAW_SCAN",typedIRStringIndexRawScan,1))
    case "HasPrefix":
        expr=fmt.Sprintf("(%s).starts_with(&(%s))",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    case "HasSuffix":
        expr=fmt.Sprintf("(%s).ends_with(&(%s))",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    default:return "",true,irUnsupported(i.Span,"different actual selected strings Split/affix origin")
    }
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
