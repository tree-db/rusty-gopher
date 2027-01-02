package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
)

// Exact ordinary receiverless stock operations. The selected source
// and startup receipt is independent of this signature predicate.
func typedIRStringReplaceSignature(fn *types.Func,name string)bool{
    if fn==nil||fn.Origin()!=fn||fn.Name()!=name||fn.Pkg()==nil||fn.Pkg().Scope().Lookup(name)!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return false}
    str,num:=types.Typ[types.String],types.Typ[types.Int]
    params:=[]types.Type{str,str,str}
    if name=="Replace"{params=append(params,num)}else if name!="ReplaceAll"{return false}
    return irStdSignature(sig,false,params,[]types.Type{str})
}

// The parent owner has already authenticated all selected strings
// and stringslite source bytes, their private initializer census,
// actual dependency headers and canonical byte search implementation.
// Rejoin the checked Replace/All/Count declarations and the exact
// local Builder receiver/method and UTF-8 dependency call roster.
// This does not authorize Builder, Count, or utf8 in user source.
func typedIRStringReplaceSourceBodies(pkg *types.Package,info *types.Info,replace,all,count,index *types.Func,
    declarations [3]*ast.FuncDecl,utf8,bytealg *types.Package)bool{
    if pkg==nil||info==nil||!typedIRStringReplaceSignature(replace,"Replace")||!typedIRStringReplaceSignature(all,"ReplaceAll")||
        !typedIRStringIndexSignature(index)||replace.Pkg()!=pkg||all.Pkg()!=pkg||index.Pkg()!=pkg||
        utf8==nil||utf8.Path()!="unicode/utf8"||bytealg==nil||bytealg.Path()!="internal/bytealg"{return false}
    str,num:=types.Typ[types.String],types.Typ[types.Int]
    runeCount,_:=utf8.Scope().Lookup("RuneCountInString").(*types.Func)
    runeDecode,_:=utf8.Scope().Lookup("DecodeRuneInString").(*types.Func)
    countByte,_:=bytealg.Scope().Lookup("CountString").(*types.Func)
    for _,row:=range []struct{fn *types.Func;owner *types.Package;params,results []types.Type}{
        {count,pkg,[]types.Type{str,str},[]types.Type{num}},
        {runeCount,utf8,[]types.Type{str},[]types.Type{num}},
        {runeDecode,utf8,[]types.Type{str},[]types.Type{types.Typ[types.Int32],num}},
        {countByte,bytealg,[]types.Type{str,types.Typ[types.Uint8]},[]types.Type{num}},
    }{
        if row.fn==nil||row.fn.Pkg()!=row.owner||row.fn.Origin()!=row.fn||row.owner.Scope().Lookup(row.fn.Name())!=row.fn||
            !irStdSignature(typedIRStockCallableSignature(row.fn.Type()),false,row.params,row.results){return false}
    }
    for j,fn:=range []*types.Func{replace,all,count}{
        if declarations[j]==nil||declarations[j].Body==nil||info.Defs[declarations[j].Name]!=fn{return false}
    }
    // ReplaceAll's actual body returns the same arguments, once and
    // in source order, to Replace with its checked negative count.
    wrapper:=declarations[1]
    if len(wrapper.Body.List)!=1{return false}
    ret,ok:=wrapper.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=4{return false}
    exactID:=func(x ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==obj}
    sig:=all.Type().(*types.Signature)
    if !exactID(call.Fun,replace)||!types.Identical(info.TypeOf(call),str){return false}
    for j:=0;j<3;j++{if !exactID(call.Args[j],sig.Params().At(j)){return false}}
    n:=info.Types[ast.Unparen(call.Args[3])].Value
    if n==nil||n.Kind()!=constant.Int||!constant.Compare(n,token.EQL,constant.MakeInt64(-1)){return false}

    builderObj,ok:=pkg.Scope().Lookup("Builder").(*types.TypeName)
    if !ok||builderObj.Pkg()!=pkg{return false}
    builder,ok:=builderObj.Type().(*types.Named)
    if !ok||builder.Obj()!=builderObj{return false}
    ptr:=types.NewPointer(builder)
    methods:=types.NewMethodSet(ptr)
    method:=func(name string,params,results []types.Type)*types.Func{
        selected:=methods.Lookup(pkg,name)
        if selected==nil{return nil}
        fn,ok:=selected.Obj().(*types.Func)
        if !ok||fn.Pkg()!=pkg||fn.Origin()!=fn{return nil}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||
            !irStdSignature(typedIRStockCallableSignature(sig),false,params,results){return nil}
        return fn
    }
    grow:=method("Grow",[]types.Type{num},nil)
    write:=method("WriteString",[]types.Type{str},[]types.Type{num,types.Universe.Lookup("error").Type()})
    finish:=method("String",nil,[]types.Type{str})
    if grow==nil||write==nil||finish==nil{return false}

    // The selected Builder is a single zero-valued local and every
    // use of that object is the actual receiver of one checked method
    // invocation. It is never copied, exported or stored elsewhere.
    rb:=declarations[0].Body
    if len(rb.List)!=8{return false}
    statement,ok:=rb.List[2].(*ast.DeclStmt)
    if !ok{return false}
    decl,ok:=statement.Decl.(*ast.GenDecl)
    if !ok||decl.Tok!=token.VAR||len(decl.Specs)!=1{return false}
    spec,ok:=decl.Specs[0].(*ast.ValueSpec)
    if !ok||len(spec.Names)!=1||len(spec.Values)!=0||!exactID(spec.Type,builderObj){return false}
    local,ok:=info.Defs[spec.Names[0]].(*types.Var)
    if !ok||local.Pkg()!=pkg||!types.Identical(local.Type(),builder){return false}
    length:=types.Universe.Lookup("len")
    for _,row:=range []struct{decl *ast.FuncDecl;statements int;calls map[types.Object]int;localBuilder bool}{
        {declarations[0],8,map[types.Object]int{count:1,index:1,length:5,runeDecode:1,grow:1,write:6,finish:1},true},
        {declarations[2],4,map[types.Object]int{length:3,runeCount:1,countByte:1,index:1},false},
    }{
        if len(row.decl.Body.List)!=row.statements{return false}
        seen:=map[types.Object]int{}
        receivers:=map[*ast.Ident]bool{}
        valid:=true
        ast.Inspect(row.decl.Body,func(node ast.Node)bool{
            if !valid{return false}
            switch x:=node.(type){
            case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false
            case *ast.CallExpr:
                var id *ast.Ident
                switch target:=ast.Unparen(x.Fun).(type){
                case *ast.Ident:id=target
                case *ast.SelectorExpr:
                    id=target.Sel
                    obj:=info.Uses[id]
                    if obj==grow||obj==write||obj==finish{
                        receiver,ok:=ast.Unparen(target.X).(*ast.Ident)
                        selection:=info.Selections[target]
                        if !row.localBuilder||!ok||info.Uses[receiver]!=local||selection==nil||selection.Obj()!=obj||
                            selection.Kind()!=types.MethodVal||!types.Identical(selection.Recv(),builder){valid=false;return false}
                        receivers[receiver]=true
                    }else if info.Selections[target]!=nil{valid=false;return false}
                }
                if id==nil||x.Ellipsis.IsValid()||row.calls[info.Uses[id]]==0{valid=false;return false}
                seen[info.Uses[id]]++
            case *ast.Ident:
                obj:=info.Uses[x]
                if obj==nil||obj.Pkg()==nil{return true}
                if _,ok:=obj.(*types.PkgName);ok{return true}
                if obj==local{if !row.localBuilder||!receivers[x]{valid=false;return false};return true}
                if obj==builderObj&&row.localBuilder{return true}
                if obj.Pkg()==pkg&&obj.Parent()!=pkg.Scope(){return true}
                if row.calls[obj]==0{valid=false;return false}
            }
            return true
        })
        if !valid||len(seen)!=len(row.calls)||row.localBuilder&&len(receivers)!=8{return false}
        for obj,n:=range row.calls{if seen[obj]!=n{return false}}
    }
    return true
}

func(s *typedIRStringIndexProvider) replaceOrigin(fn *types.Func)bool{
    return s!=nil&&fn!=nil&&(fn==s.replace||fn==s.replaceAll)
}

func(s *typedIRStringIndexProvider) checkReplaceArguments(site *typedIRCheckedExternalFunctionSite)error{
    if site==nil{return fmt.Errorf("missing actual strings.Replace direct site")}
    i:=site.instruction
    str,num:=types.Typ[types.String],types.Typ[types.Int]
    want:=[]types.Type{str,str,str}
    if site.origin==s.replace{want=append(want,num)}
    if !s.replaceOrigin(site.origin)||!typedIRStringReplaceSignature(site.origin,site.origin.Name())||
        len(site.expression.Args)!=len(want)||len(i.Inputs)!=len(want)||len(i.Results)>1||
        !types.Identical(site.source.Info.TypeOf(site.expression),str){return irUnsupported(i.Span,"different canonical direct strings.Replace source arguments")}
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing checked strings.Replace sampled producer census")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,want[j],false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,want[j],0,&budget,&last){
            return irUnsupported(i.Span,"different checked strings.Replace sampled argument source/order")
        }
    }
    return nil
}

// Raw byte values, non-overlapping matches and Go rune boundaries.
// No source-specific input, no UTF-8 string conversion, no exposed
// backing or capacity. This represents ordinary successful allocation;
// it does not add allocation-failure or panic/recover ownership.
const typedIRStringReplaceBody = `if __rg_remaining == 0i64 || __rg_old == __rg_new {
    __rg_input.to_vec()
} else {
    let mut __rg_out = Vec::<u8>::new();
    let mut __rg_tail = __rg_input.as_slice();
    if __rg_old.is_empty() {
        loop {
            if __rg_remaining == 0 { break; }
            __rg_out.extend_from_slice(__rg_new);
            if __rg_remaining > 0 { __rg_remaining -= 1; }
            if __rg_tail.is_empty() { break; }
            let __rg_width = crate::go_string_range::raw_rune_width(__rg_tail);
            __rg_out.extend_from_slice(&__rg_tail[..__rg_width]);
            __rg_tail = &__rg_tail[__rg_width..];
        }
    } else {
        let __rg_find = |__rg_hay: &[u8], __rg_needle: &Vec<u8>| -> i64 { RAW_SCAN };
        while __rg_remaining != 0 {
            let __rg_match = __rg_find(__rg_tail, __rg_old);
            if __rg_match < 0 { break; }
            let __rg_match = __rg_match as usize;
            __rg_out.extend_from_slice(&__rg_tail[..__rg_match]);
            __rg_out.extend_from_slice(__rg_new);
            __rg_tail = &__rg_tail[__rg_match + __rg_old.len()..];
            if __rg_remaining > 0 { __rg_remaining -= 1; }
        }
    }
    __rg_out.extend_from_slice(__rg_tail);
    __rg_out
}`

func typedIRStringReplaceInstruction(e irRustEmitter,i IRInstr,origin *types.Func)(string,bool,error){
    if origin==nil||!typedIRStringReplaceSignature(origin,origin.Name()){return "",true,irUnsupported(i.Span,"different actual strings.Replace signature")}
    want:=3
    if origin.Name()=="Replace"{want=4}
    if len(i.Inputs)!=want||len(i.Results)>1{return "",true,irUnsupported(i.Span,"different actual strings.Replace arity")}
    for j,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        expected:="Vec<u8>";if j==3{expected="i64"}
        if rust!=expected{return "",true,irUnsupported(i.Span,"different actual strings.Replace argument carrier")}
    }
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        if rust!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different actual strings.Replace result carrier")}
    }
    count:="-1i64"
    if want==4{count=e.value(i.Inputs[3])}
    expr:=fmt.Sprintf("{ let __rg_input = &(%s); let __rg_old = &(%s); let __rg_new = &(%s); let mut __rg_remaining = %s; %s }",
        e.value(i.Inputs[0]),e.value(i.Inputs[1]),e.value(i.Inputs[2]),count,strings.Replace(typedIRStringReplaceBody,"RAW_SCAN",typedIRStringIndexRawScan,1))
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
