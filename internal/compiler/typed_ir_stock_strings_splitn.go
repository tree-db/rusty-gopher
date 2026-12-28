package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "strings"
)

// Canonical SplitN returns a mutable ordinary Go slice of raw strings.
// Stock source identity authenticates the actual API and dependency
// graph, not a user program, particular argument values or startup grant.
func typedIRStringSplitNSignature(fn *types.Func)bool{
    if fn==nil||fn.Origin()!=fn||fn.Name()!="SplitN"||fn.Pkg()==nil||fn.Pkg().Scope().Lookup("SplitN")!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    return ok&&sig.Recv()==nil&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        irStdSignature(sig,false,[]types.Type{types.Typ[types.String],types.Typ[types.String],types.Typ[types.Int]},[]types.Type{types.NewSlice(types.Typ[types.String])})
}

func typedIRStringSplitNSourceBodies(pkg *types.Package,info *types.Info,public,gen,explode,count,index *types.Func,
    declarations [4]*ast.FuncDecl,utf8,bytealg *types.Package)bool{
    if pkg==nil||info==nil||!typedIRStringSplitNSignature(public)||!typedIRStringIndexSignature(index)||
        utf8==nil||utf8.Path()!="unicode/utf8"||bytealg==nil||bytealg.Path()!="internal/bytealg"{return false}
    str,num:=types.Typ[types.String],types.Typ[types.Int]
    slice:=types.NewSlice(str)
    for _,row:=range []struct{fn *types.Func;params,results []types.Type}{
        {gen,[]types.Type{str,str,num,num},[]types.Type{slice}},
        {explode,[]types.Type{str,num},[]types.Type{slice}},
        {count,[]types.Type{str,str},[]types.Type{num}},
    }{
        if row.fn==nil||row.fn.Pkg()!=pkg||row.fn.Origin()!=row.fn||pkg.Scope().Lookup(row.fn.Name())!=row.fn{return false}
        sig,ok:=row.fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
            !irStdSignature(sig,false,row.params,row.results){return false}
    }
    if public.Pkg()!=pkg||index.Pkg()!=pkg{return false}
    for j,fn:=range []*types.Func{public,gen,explode,count}{
        if declarations[j]==nil||declarations[j].Body==nil||info.Defs[declarations[j].Name]!=fn{return false}
    }
    wrapper:=declarations[0]
    if len(wrapper.Body.List)!=1{return false}
    ret,ok:=wrapper.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=4{return false}
    exactID:=func(x ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&info.Uses[id]==obj}
    sig:=public.Type().(*types.Signature)
    if !exactID(call.Fun,gen)||!exactID(call.Args[0],sig.Params().At(0))||!exactID(call.Args[1],sig.Params().At(1))||
        !exactID(call.Args[3],sig.Params().At(2))||!types.Identical(info.TypeOf(call),slice){return false}
    z:=info.Types[ast.Unparen(call.Args[2])].Value
    if z==nil||z.Kind()!=constant.Int||constant.Sign(z)!=0{return false}
    runeCount,_:=utf8.Scope().Lookup("RuneCountInString").(*types.Func)
    runeDecode,_:=utf8.Scope().Lookup("DecodeRuneInString").(*types.Func)
    countByte,_:=bytealg.Scope().Lookup("CountString").(*types.Func)
    for _,row:=range []struct{fn *types.Func;owner *types.Package;params,results []types.Type}{
        {runeCount,utf8,[]types.Type{str},[]types.Type{num}},
        {runeDecode,utf8,[]types.Type{str},[]types.Type{types.Typ[types.Int32],num}},
        {countByte,bytealg,[]types.Type{str,types.Typ[types.Uint8]},[]types.Type{num}},
    }{
        if row.fn==nil||row.fn.Pkg()!=row.owner||row.fn.Origin()!=row.fn||row.owner.Scope().Lookup(row.fn.Name())!=row.fn||
            !irStdSignature(typedIRStockCallableSignature(row.fn.Type()),false,row.params,row.results){return false}
    }
    // The full selected SDK source is physically pinned and checked by
    // the parent owner. Rejoin each exact internal source dependency and
    // occurrence count; no extra package-state or callback is admitted.
    length,makeSlice:=types.Universe.Lookup("len"),types.Universe.Lookup("make")
    for _,row:=range []struct{decl *ast.FuncDecl;statements int;calls map[types.Object]int}{
        {declarations[1],10,map[types.Object]int{explode:1,count:1,length:3,makeSlice:1,index:1}},
        {declarations[2],6,map[types.Object]int{runeCount:1,runeDecode:1,makeSlice:1}},
        {declarations[3],4,map[types.Object]int{length:3,runeCount:1,countByte:1,index:1}},
    }{
        if len(row.decl.Body.List)!=row.statements{return false}
        seen:=map[types.Object]int{}
        valid:=true
        ast.Inspect(row.decl.Body,func(n ast.Node)bool{
            if !valid{return false}
            switch x:=n.(type){
            case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false
            case *ast.CallExpr:
                var id *ast.Ident
                switch fun:=ast.Unparen(x.Fun).(type){case *ast.Ident:id=fun;case *ast.SelectorExpr:id=fun.Sel}
                if id==nil||x.Ellipsis.IsValid()||row.calls[info.Uses[id]]==0{valid=false;return false}
                seen[info.Uses[id]]++
            case *ast.Ident:
                obj:=info.Uses[x]
                if obj==nil||obj.Pkg()==nil{return true}
                if _,ok:=obj.(*types.PkgName);ok{return true}
                if obj.Pkg()==pkg&&obj.Parent()!=pkg.Scope(){return true}
                if row.calls[obj]==0{valid=false;return false}
            }
            return true
        })
        if !valid||len(seen)!=len(row.calls){return false}
        for obj,n:=range row.calls{if seen[obj]!=n{return false}}
    }
    return true
}

func(s *typedIRStringIndexProvider) checkSplitNArguments(site *typedIRCheckedExternalFunctionSite)error{
    i:=site.instruction
    want:=[]types.Type{types.Typ[types.String],types.Typ[types.String],types.Typ[types.Int]}
    if !typedIRStringSplitNSignature(site.origin)||site.origin!=s.splitN||len(site.expression.Args)!=3||
        len(i.Inputs)!=3||len(i.Results)>1||
        !types.Identical(site.source.Info.TypeOf(site.expression),types.NewSlice(types.Typ[types.String])){
        return irUnsupported(i.Span,"different canonical ordinary strings.SplitN slice")
    }
    frame:=typedIRStockScalarProducerFrame(s.program,site.caller,nil)
    if frame==nil{return irUnsupported(i.Span,"missing checked strings.SplitN sampled producer census")}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    budget,last:=256,-1
    for j,v:=range i.Inputs{
        expr:=site.expression.Args[j]
        _,sample,ok:=typedIRStockSampledScalarArgument(s.program,site.caller,frame,i,at,expr,v,want[j],false)
        if !ok||!typedIRStockSampledScalarDynamicArgument(s.program,s.bindings,site.caller,frame,at,sample,expr,v,want[j],0,&budget,&last){
            return irUnsupported(i.Span,"different checked strings.SplitN sampled argument source/order")
        }
    }
    return nil
}

// Allocate ordinary Go slice backing, not a Rust Vec pretending to carry
// Go nil/capacity. Unused slots are the ordinary zero string, final view
// retains the exact same backing and capacity for reslice and append.
const typedIRStringSplitNBody = `if __rg_n == 0i64 {
    crate::go_memory::Slice::<Vec<u8>>::default()
} else if __rg_sep.is_empty() {
    let (mut __rg_at, mut __rg_count) = (0usize, 0usize);
    while __rg_at < __rg_input.len() {
        __rg_at += crate::go_string_range::raw_rune_width(&__rg_input[__rg_at..]);
        __rg_count += 1;
    }
    let __rg_count = if __rg_n < 0 || __rg_n > __rg_count as i64 { __rg_count } else { __rg_n as usize };
    let __rg_out = crate::go_memory::Slice::<Vec<u8>>::make(__rg_count as i64, __rg_count as i64);
    let mut __rg_at = 0usize;
    for __rg_i in 0..__rg_count.saturating_sub(1) {
        let __rg_width = crate::go_string_range::raw_rune_width(&__rg_input[__rg_at..]);
        __rg_out.set(__rg_i as i64, __rg_input[__rg_at..__rg_at+__rg_width].to_vec());
        __rg_at += __rg_width;
    }
    if __rg_count > 0 {
        __rg_out.set((__rg_count-1) as i64, __rg_input[__rg_at..].to_vec());
    }
    __rg_out
} else {
    let __rg_find = |__rg_hay: &[u8], __rg_needle: &Vec<u8>| -> i64 { RAW_SCAN };
    let __rg_cap = if __rg_n < 0 {
        let (mut __rg_tail, mut __rg_count) = (__rg_input.as_slice(), 1usize);
        loop {
            let __rg_i = __rg_find(__rg_tail, __rg_sep);
            if __rg_i < 0 { break; }
            __rg_tail = &__rg_tail[__rg_i as usize+__rg_sep.len()..];
            __rg_count += 1;
        }
        __rg_count
    } else {
        (__rg_n as usize).min(__rg_input.len()+1)
    };
    let __rg_out = crate::go_memory::Slice::<Vec<u8>>::make(__rg_cap as i64, __rg_cap as i64);
    let (mut __rg_i, mut __rg_tail) = (0usize, __rg_input.as_slice());
    while __rg_i < __rg_cap-1 {
        let __rg_match = __rg_find(__rg_tail, __rg_sep);
        if __rg_match < 0 { break; }
        let __rg_match = __rg_match as usize;
        __rg_out.set(__rg_i as i64, __rg_tail[..__rg_match].to_vec());
        __rg_tail = &__rg_tail[__rg_match+__rg_sep.len()..];
        __rg_i += 1;
    }
    __rg_out.set(__rg_i as i64, __rg_tail.to_vec());
    __rg_out.view(None, Some((__rg_i+1) as i64), None)
}`

func typedIRStringSplitNInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if len(i.Inputs)!=3||len(i.Results)>1{return "",true,irUnsupported(i.Span,"different actual strings.SplitN arity")}
    for j,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        want:="Vec<u8>";if j==2{want="i64"}
        if rust!=want{return "",true,irUnsupported(i.Span,"different actual strings.SplitN argument carrier")}
    }
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        if rust!="crate::go_memory::Slice<Vec<u8>>"{return "",true,irUnsupported(i.Span,"different actual strings.SplitN slice carrier")}
    }
    // All operand effects were already sampled by the ordinary SSA
    // producers. The pure expression uses each evaluated value once.
    expr:=fmt.Sprintf("{ let __rg_input = &(%s); let __rg_sep = &(%s); let __rg_n = %s; %s }",e.value(i.Inputs[0]),e.value(i.Inputs[1]),e.value(i.Inputs[2]),strings.Replace(typedIRStringSplitNBody,"RAW_SCAN",typedIRStringIndexRawScan,1))
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
