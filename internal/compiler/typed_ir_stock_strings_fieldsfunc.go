package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// The selected stock body and the actual call are authenticated
// independently. No other callback or strings API inherits this route.
func typedIRFieldsFuncSignature(fn *types.Func)bool{
    if fn==nil||fn.Origin()!=fn||fn.Name()!="FieldsFunc"||fn.Pkg()==nil||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=2||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
        !types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.String])){return false}
    cb,ok:=sig.Params().At(1).Type().(*types.Signature)
    return ok&&typedIRFieldsFuncPredicateSignature(cb)
}
func typedIRFieldsFuncPredicateSignature(sig *types.Signature)bool{
    return sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        irStdSignature(sig,false,[]types.Type{types.Typ[types.Rune]},[]types.Type{types.Typ[types.Bool]})
}

// The prior exact selected strings.go byte pin is the authority for
// the span-building algorithm. Rejoin the checked function declaration,
// its language string range and actual callback parameter, all local
// source uses and the complete builtin/callback call census. No stock
// state or external helper invocation is admitted by this projection.
func typedIRFieldsFuncSelectedBody(pkg *types.Package,info *types.Info,fn *types.Func,decl *ast.FuncDecl)bool{
    if pkg==nil||info==nil||fn==nil||fn.Pkg()!=pkg||!typedIRFieldsFuncSignature(fn)||
        decl==nil||decl.Recv!=nil||decl.Body==nil||info.Defs[decl.Name]!=fn{return false}
    sig:=fn.Type().(*types.Signature)
    input,predicate:=sig.Params().At(0),sig.Params().At(1)
    makeObj,appendObj,lenObj:=types.Universe.Lookup("make"),types.Universe.Lookup("append"),types.Universe.Lookup("len")
    wants:=map[types.Object]int{makeObj:2,appendObj:2,lenObj:2,predicate:1}
    calls:=map[types.Object]int{}
    var runeVar *types.Var
    ranges,stringsRange,predUses:=0,0,0
    valid:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !valid{return false}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false
        case *ast.RangeStmt:
            ranges++
            if id,ok:=ast.Unparen(x.X).(*ast.Ident);ok&&info.Uses[id]==input{
                v,ok:=ast.Unparen(x.Value).(*ast.Ident)
                if !ok||x.Tok!=token.DEFINE||runeVar!=nil{valid=false;return false}
                actual,ok:=info.Defs[v].(*types.Var)
                if !ok||!types.Identical(actual.Type(),types.Typ[types.Rune]){valid=false;return false}
                runeVar=actual;stringsRange++
            }
        case *ast.CallExpr:
            id,ok:=ast.Unparen(x.Fun).(*ast.Ident)
            if !ok||x.Ellipsis.IsValid()||wants[info.Uses[id]]==0{valid=false;return false}
            obj:=info.Uses[id]
            calls[obj]++
            if obj==predicate{
                if len(x.Args)!=1||runeVar==nil{valid=false;return false}
                arg,ok:=ast.Unparen(x.Args[0]).(*ast.Ident)
                if !ok||info.Uses[arg]!=runeVar||!types.Identical(info.TypeOf(x),types.Typ[types.Bool]){valid=false;return false}
            }
        case *ast.Ident:
            obj:=info.Uses[x]
            if obj==nil{return true}
            if obj==predicate{predUses++}
            if obj.Pkg()!=nil&&(obj.Pkg()!=pkg||obj.Parent()==pkg.Scope()){valid=false;return false}
        }
        return true
    })
    if !valid||ranges!=2||stringsRange!=1||predUses!=1||len(calls)!=len(wants){return false}
    for obj,n:=range wants{if calls[obj]!=n{return false}}
    return true
}

// Initial deterministic ordinary named callback family: a single
// checked, predeclared-rune predicate result composed of constants,
// the rune formal, comparisons and boolean operators. It is independent
// of names, literal values, the invoking wrapper, and delimiter set.
// Mutating, trapping or retained callable families remain unproved.
func typedIRFieldsFuncPurePredicate(source *Package,pred *types.Func,target *IRFunction,p *IRProgram)bool{
    if source==nil||source.Info==nil||source.Type==nil||pred==nil||pred.Pkg()!=source.Type||pred.Origin()!=pred||
        pred.Parent()!=source.Type.Scope()||target==nil||target.Decl==nil||target.Decl.Body==nil||
        target.Body!=target.Decl.Body||source.Info.Defs[target.Decl.Name]!=pred||target.Receiver!=0||
        target.Closure!=0||target.InitOwner||target.ManualAdapter!=0||target.RangeDeferOwner!=0||
        len(target.Captures)!=0||len(target.CapturedCells)!=0{return false}
    sig,ok:=pred.Type().(*types.Signature)
    if !ok||!typedIRFieldsFuncPredicateSignature(sig)||len(target.Params)!=1||len(target.Decl.Body.List)!=1{return false}
    ret,ok:=target.Decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    info:=source.Info
    formal:=sig.Params().At(0)
    if target.Params[0]==0||int(target.Params[0])>=len(p.Symbols)||p.Symbols[target.Params[0]].Object!=formal{return false}
    budget:=256
    var pure func(ast.Expr)bool
    pure=func(expr ast.Expr)bool{
        if expr==nil||budget<=0{return false};budget--
        expr=ast.Unparen(expr)
        tv,ok:=info.Types[expr]
        if !ok||tv.Type==nil{return false}
        typ,ok:=types.Unalias(tv.Type).Underlying().(*types.Basic)
        if !ok||(typ.Info()&(types.IsBoolean|types.IsInteger))==0{return false}
        if tv.Value!=nil{return true} // exact Go checked compile-time constant
        switch x:=expr.(type){
        case *ast.Ident:return info.Uses[x]==formal
        case *ast.UnaryExpr:return x.Op==token.NOT&&pure(x.X)
        case *ast.BinaryExpr:
            switch x.Op{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:return pure(x.X)&&pure(x.Y)}
        }
        return false
    }
    if !pure(ret.Results[0])||!types.Identical(info.TypeOf(ret.Results[0]),types.Typ[types.Bool]){return false}
    // Physical body has only scalar computations and local condition
    // temporaries. No address, global/foreign state, callable invocation,
    // channel, resource, allocation or hidden effect is admitted.
    local:=map[IRSymbolID]bool{}
    for _,group:=range [][]IRSymbolID{target.Params,target.Results,target.Locals}{
        for _,id:=range group{
            if id==0||int(id)>=len(p.Symbols){return false}
            row:=p.Symbols[id]
            if row.ID!=id||row.Kind!=IRSymbolVar||row.External||row.Global||row.Package!=target.Package{return false}
            local[id]=true
        }
    }
    for _,pl:=range target.Places[1:]{
        if pl.Kind!=IRPlaceSymbol||!local[pl.Symbol]||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false}
    }
    for _,b:=range target.Blocks[1:]{
        switch b.Term.Kind{case IRJump,IRBranch,IRReturn:default:return false}
        for _,op:=range b.Instrs{
            if op.Symbol!=0&&!local[op.Symbol]||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
                op.DeclaringReceiver!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis||len(op.SelectCases)!=0||op.SelectDefault{return false}
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRConvert:
            case IRUnary:if op.Token!=token.NOT{return false}
            case IRBinary:
                switch op.Token{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:default:return false}
            default:return false
            }
        }
    }
    return true
}

func(s *typedIRStringIndexProvider) checkedFieldsFuncArguments(site *typedIRCheckedExternalFunctionSite)error{
    if s==nil||site==nil{return fmt.Errorf("missing exact actual FieldsFunc site")}
    p,b,f,op:=s.program,s.bindings,site.caller,site.instruction
    fail:=func()error{return irUnsupported(op.Span,"unproved checked direct strings.FieldsFunc callback or slice receipt")}
    if site.origin!=s.fieldsFunc||!typedIRFieldsFuncSignature(site.origin)||b==nil||b.Graph==nil||site.source==nil||site.source.Info==nil||p==nil||f==nil||
        site.expression==nil||len(site.expression.Args)!=2||len(op.Inputs)!=2||len(op.Results)!=1||
        !types.Identical(site.source.Info.TypeOf(site.expression),types.NewSlice(types.Typ[types.String])){return fail()}
    at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
    frame:=typedIRStockScalarProducerFrame(p,f,nil)
    if frame==nil{return fail()}
    _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,at,site.expression.Args[0],op.Inputs[0],types.Typ[types.String],false)
    budget,last:=256,-1
    if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,at,sample,site.expression.Args[0],op.Inputs[0],types.Typ[types.String],0,&budget,&last){return fail()}
    id,ok:=ast.Unparen(site.expression.Args[1]).(*ast.Ident)
    if !ok{return fail()}
    pred,ok:=site.source.Info.Uses[id].(*types.Func)
    if !ok||pred.Pkg()!=site.source.Type||pred.Origin()!=pred{return fail()}
    sig,ok:=pred.Type().(*types.Signature)
    if !ok||!typedIRFieldsFuncPredicateSignature(sig){return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,id)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=pred||ref.Instance==0||ref.Closure!=0||ref.Selection!=nil||
        ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||
        ref.Indirect||ref.DynamicInterface||ref.Signature==nil||!types.Identical(ref.Signature,sig){return fail()}
    value:=op.Inputs[1]
    form,point,ok:=frame.producer(f,value,at)
    if !ok||point.block!=at.block||point.row<=last||form.Op!=IRFuncRef||form.Span!=p.SpanNode(id)||
        len(form.Inputs)!=0||len(form.Places)!=0||len(form.Results)!=1||form.Results[0]!=value||form.Type!=site.params[1]||
        form.Instance!=ref.Instance||form.Symbol==0||int(form.Symbol)>=len(p.Symbols)||p.Symbols[form.Symbol].Object!=pred||
        p.Symbols[form.Symbol].External||b.functions[ref.Instance]!=form.Symbol||form.Callee!=0||form.Closure!=0||
        form.Receiver!=IRReceiverNone||form.DeclaringReceiver!=0||len(form.FieldPath)!=0||form.Spread||form.Ellipsis||
        form.Token!=token.ILLEGAL||form.Constant!=nil||form.Index!=0||form.BoundMask!=0||len(form.CompositeKeys)!=0||len(form.SelectCases)!=0||form.SelectDefault{return fail()}
    target:=p.Function(form.Symbol)
    actual:=b.Graph.Instance(ref.Instance)
    if target==nil||target.Instance!=ref.Instance||actual==nil||actual.ID!=ref.Instance||actual.Origin!=pred||actual.External||actual.InitOwner||actual.Manual!=nil||actual.LocalResource!=nil||
        actual.Package!=site.source||actual.Decl!=target.Decl||len(actual.Args)!=0||actual.Signature==nil||!types.Identical(actual.Signature,sig)||
        !typedIRFieldsFuncPurePredicate(site.source,pred,target,p){return fail()}
    if _,ok:=typedIRExternalFunctionSignature(p,target.Signature,sig);!ok{return fail()}
    if site.params[1]==0||site.results[0]==0||int(site.params[1])>=len(p.Types)||int(site.results[0])>=len(p.Types)||
        p.Types[site.params[1]].Kind!=IRTypeSignature||!types.Identical(p.Types[site.params[1]].Go,sig)||
        p.Types[site.results[0]].Kind!=IRTypeSlice||p.Types[site.results[0]].Elem==0||
        int(p.Types[site.results[0]].Elem)>=len(p.Types)||!types.Identical(p.Types[p.Types[site.results[0]].Elem].Go,types.Typ[types.String]){return fail()}
    // The actual named callback formation belongs only to this sampled
    // argument. It is not an arbitrary retained or passed function value.
    uses:=0
    for _,block:=range f.Blocks[1:]{
        for j,row:=range block.Instrs{
            for k,v:=range row.Inputs{if v==value{if block.ID!=site.block||j!=site.index||k!=1{return fail()};uses++}}
            if row.Callee==value{return fail()}
            for _,c:=range row.SelectCases{if c.Channel==value||c.Send==value{return fail()}}
        }
        for _,v:=range block.Term.Inputs{if v==value{return fail()}}
    }
    for _,pl:=range f.Places[1:]{if pl.Base==value||pl.Index==value{return fail()}}
    if uses!=1{return fail()}
    return nil
}

// Use the existing ordinary raw-string range decoder and callable ABI.
// Go's selected implementation records spans before constructing the
// result slice; exact make(length,length) creates a nonnil empty slice.
const typedIRFieldsFuncBody = `let mut __rg_spans: Vec<(usize,usize)> = Vec::new();
let mut __rg_start: Option<usize> = None;
for (__rg_index, __rg_rune) in crate::go_string_range::StringRange::new(__rg_input.to_vec()) {
    let __rg_end = __rg_index as usize;
    if __rg_pred.call_or((__rg_rune,), crate::go_callable::nil_call) {
        if let Some(__rg_begin) = __rg_start.take() { __rg_spans.push((__rg_begin,__rg_end)); }
    } else if __rg_start.is_none() { __rg_start = Some(__rg_end); }
}
if let Some(__rg_begin) = __rg_start { __rg_spans.push((__rg_begin,__rg_input.len())); }
let __rg_len = __rg_spans.len() as i64;
let __rg_out = crate::go_memory::Slice::<Vec<u8>>::make(__rg_len,__rg_len);
for (__rg_i, (__rg_begin,__rg_end)) in __rg_spans.into_iter().enumerate() {
    __rg_out.set(__rg_i as i64, __rg_input[__rg_begin..__rg_end].to_vec());
}
__rg_out`

func typedIRFieldsFuncInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if len(i.Inputs)!=2||len(i.Results)!=1{return "",true,irUnsupported(i.Span,"different checked FieldsFunc physical argument or result count")}
    id,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err}
    carrier,err:=e.rustType(id);if err!=nil{return "",true,err}
    if carrier!="Vec<u8>"{return "",true,irUnsupported(i.Span,"different checked FieldsFunc raw string carrier")}
    id,err=e.valueType(i.Inputs[1]);if err!=nil{return "",true,err}
    sig,ok,err:=e.callableSignature(id);if err!=nil{return "",true,err}
    if !ok||sig.Go==nil||len(sig.Params)!=1||len(sig.Results)!=1||sig.Variadic{return "",true,irUnsupported(i.Span,"different checked FieldsFunc callback carrier")}
    args,result,err:=e.callableABI(sig);if err!=nil{return "",true,err}
    if args!="(i32,)"||result!="bool"{return "",true,irUnsupported(i.Span,"different checked FieldsFunc callback ABI")}
    id,err=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
    carrier,err=e.rustType(id);if err!=nil{return "",true,err}
    if carrier!="crate::go_memory::Slice<Vec<u8>>"{return "",true,irUnsupported(i.Span,"different checked FieldsFunc returned slice carrier")}
    expr:=fmt.Sprintf("{ let __rg_input = &(%s); let __rg_pred = &(%s); %s }",e.value(i.Inputs[0]),e.value(i.Inputs[1]),typedIRFieldsFuncBody)
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
