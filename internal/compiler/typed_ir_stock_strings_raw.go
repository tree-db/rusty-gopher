package compiler

import (
    "fmt"
    "go/types"
)

// A separate ordinary-only provider. Its source receipt covers exactly
// the four raw string roots. It neither extends the Reader owner nor
// confers authority on an independent lexical/source-role provider.
type typedIRStringsRawProvider struct{
    receipt *typedIRStringsRawSourceReceipt
    calls []typedIRStringsRawPreparedCall
    callIndex map[typedIRStringsRawCallKey]int
}

type typedIRStringsRawCallKey struct{
    fn *IRFunction
    symbol IRSymbolID
    span IRSpan
    instance IRInstanceID
    typ IRTypeID
    inputs [2]IRValueID
    result IRValueID
    hasResult bool
}
func typedIRStringsRawKey(f *IRFunction,i IRInstr)(typedIRStringsRawCallKey,bool){
    if f==nil||len(i.Inputs)!=2||len(i.Results)>1{return typedIRStringsRawCallKey{},false}
    key:=typedIRStringsRawCallKey{fn:f,symbol:i.Symbol,span:i.Span,instance:i.Instance,typ:i.Type,inputs:[2]IRValueID{i.Inputs[0],i.Inputs[1]}}
    if len(i.Results)==1{key.hasResult=true;key.result=i.Results[0]}
    return key,true
}

type typedIRStringsRawPreparedCall struct{
    site typedIRStringsRawSourceSite
    span IRSpan
    instance IRInstanceID
    typ IRTypeID
    inputs,results []IRValueID
}

func typedIRStringsRawName(name string)bool{
    switch name{case "HasPrefix","HasSuffix","IndexByte","LastIndexByte":return true}
    return false
}
func typedIRStringsRawSameValues(a,b []IRValueID)bool{
    if len(a)!=len(b){return false}
    for j:=range a{if a[j]!=b[j]{return false}}
    return true
}
func(s typedIRStringsRawPreparedCall) sameCall(i IRInstr)bool{
    return i.Op==IRCall&&i.Symbol==s.site.symbol&&i.Instance==s.instance&&i.Type==s.typ&&i.Span==s.span&&
        typedIRStringsRawSameValues(i.Inputs,s.inputs)&&typedIRStringsRawSameValues(i.Results,s.results)
}
func(s typedIRStringsRawSourceSite) instructionAt()(IRInstr,bool){
    if s.fn==nil||s.block<=0||s.block>=len(s.fn.Blocks)||s.instruction<0||s.instruction>=len(s.fn.Blocks[s.block].Instrs){
        return IRInstr{},false
    }
    return s.fn.Blocks[s.block].Instrs[s.instruction],true
}

func prepareTypedIRStringsRawProvider(p *IRProgram,b *typedIRInstanceBindings)(*typedIRStringsRawProvider,error){
    if p==nil{return nil,fmt.Errorf("missing actual ordinary raw strings program")}
    // No raw operation means no descriptor or new import-owner rule,
    // including an existing Reader-only or unrelated command.
    if !p.StockPaths["strings"]{return nil,nil}
    var actual *types.Package
    for _,f:=range p.Functions{
        if f==nil{continue}
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                obj,_:=p.Symbols[i.Symbol].Object.(*types.Func)
                if obj==nil||obj.Pkg()==nil||obj.Pkg().Path()!="strings"||!typedIRStringsRawName(obj.Name()){continue}
                if actual!=nil&&actual!=obj.Pkg(){return nil,fmt.Errorf("different actual raw strings stock owners")}
                actual=obj.Pkg()
            }
        }
    }
    if actual==nil{return nil,nil}
    receipt,err:=authenticateTypedIRStringsRawSource(p,b,actual)
    if err!=nil{return nil,err}
    out:=&typedIRStringsRawProvider{receipt:receipt,callIndex:map[typedIRStringsRawCallKey]int{}}
    for _,site:=range receipt.sites{
        i,ok:=site.instructionAt()
        if !ok{return nil,fmt.Errorf("missing actual raw strings source instruction")}
        if _,err:=typedIRStringsRawSourceCall(p,b,actual,site.fn,i);err!=nil{return nil,err}
        key,ok:=typedIRStringsRawKey(site.fn,i)
        if !ok{return nil,fmt.Errorf("missing actual raw strings site key")}
        if _,exists:=out.callIndex[key];exists{return nil,fmt.Errorf("ambiguous actual raw strings site key")}
        out.callIndex[key]=len(out.calls)
        out.calls=append(out.calls,typedIRStringsRawPreparedCall{site:site,span:i.Span,instance:i.Instance,typ:i.Type,
            inputs:append([]IRValueID(nil),i.Inputs...),results:append([]IRValueID(nil),i.Results...)})
    }
    return out,nil
}

func(q *typedIRStringsRawProvider) matchesSymbol(id IRSymbolID)bool{
    if q==nil||q.receipt==nil||q.receipt.program==nil||id==0||int(id)>=len(q.receipt.program.Symbols){return false}
    obj,_:=q.receipt.program.Symbols[id].Object.(*types.Func)
    return obj!=nil&&obj.Pkg()==q.receipt.stock&&typedIRStringsRawName(obj.Name())
}
func(q *typedIRStringsRawProvider) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.receipt==nil||source==nil||dep==nil{return false}
    r:=q.receipt
    if r.program==nil||r.profile==nil||r.profile!=r.program.StockProfile||r.bindings==nil||r.bindings.Program!=r.program||
        r.bindings.Graph==nil||r.stock!=dep||r.owners[source]==0||!typedIRMathPureOrdinaryCommand(r.program,r.profile){return false}
    for _,actual:=range source.Imports(){if actual==dep{return true}}
    return false
}

func(q *typedIRStringsRawProvider) checkCall(f *IRFunction,i IRInstr)(typedIRStringsRawSourceOp,error){
    bad:=func()(typedIRStringsRawSourceOp,error){return typedIRStringsRawSourceOp{},irUnsupported(i.Span,"missing exact prepared raw strings source call")}
    if q==nil||q.receipt==nil||f==nil||!q.matchesSymbol(i.Symbol){return bad()}
    r:=q.receipt
    owner:=r.program.SourcePackage(f.Package)
    if owner==nil||!q.ownsStandardImport(owner.Type,r.stock){return bad()}
    op,err:=typedIRStringsRawSourceCall(r.program,r.bindings,r.stock,f,i)
    if err!=nil{return op,err}
    key,ok:=typedIRStringsRawKey(f,i)
    if !ok{return bad()}
    j,ok:=q.callIndex[key]
    if !ok||j<0||j>=len(q.calls){return bad()}
    call:=q.calls[j]
    if call.site.fn!=f||call.site.name!=op.name||!call.sameCall(i){return bad()}
    current,ok:=call.site.instructionAt()
    if !ok||!call.sameCall(current){return bad()}
    if _,err=typedIRStringsRawSourceCall(r.program,r.bindings,r.stock,f,current);err!=nil{return op,err}
    return op,nil
}

// Reauthenticate the physical selected SDK/source/effect projection at
// the final registry boundary and compare the exact owner and site
// snapshots. No new runtime asset is necessary for these expressions.
func(q *typedIRStringsRawProvider) revalidate()error{
    bad:=func()error{return fmt.Errorf("different final prepared raw strings source receipt")}
    if q==nil||q.receipt==nil{return bad()}
    r:=q.receipt
    next,err:=authenticateTypedIRStringsRawSource(r.program,r.bindings,r.stock)
    if err!=nil{return err}
    if next.program!=r.program||next.profile!=r.profile||next.bindings!=r.bindings||next.stock!=r.stock||
        len(next.owners)!=len(r.owners)||len(next.sites)!=len(r.sites)||len(next.sites)!=len(q.calls)||len(q.callIndex)!=len(q.calls)||
        len(next.selections)!=len(r.selections)||len(next.unprojected)!=len(r.unprojected)||len(next.metadata)!=len(r.metadata){return bad()}
    for source,count:=range r.owners{if next.owners[source]!=count{return bad()}}
    for j,selection:=range r.selections{if next.selections[j]!=selection{return bad()}}
    for j,path:=range r.unprojected{if next.unprojected[j]!=path{return bad()}}
    for j,row:=range r.metadata{if next.metadata[j]!=row{return bad()}}
    for j,site:=range next.sites{
        call:=q.calls[j]
        if site!=r.sites[j]||site!=call.site{return bad()}
        i,ok:=site.instructionAt()
        if !ok||!call.sameCall(i){return bad()}
        key,ok:=typedIRStringsRawKey(site.fn,i)
        if !ok{return bad()}
        if pos,exists:=q.callIndex[key];!exists||pos!=j{return bad()}
        if _,err:=q.checkCall(site.fn,i);err!=nil{return err}
    }
    return nil
}

func typedIRStringsRawRustKind(kind types.BasicKind)string{
    switch kind{
    case types.String:return "Vec<u8>"
    case types.Uint8:return "u8"
    case types.Bool:return "bool"
    case types.Int:return "i64"
    }
    return ""
}
func(q *typedIRStringsRawProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||!q.matchesSymbol(i.Symbol){return "",false,nil}
    if q.receipt.program!=e.p||e.fn==nil{return "",true,irUnsupported(i.Span,"different actual raw strings emission program")}
    op,err:=q.checkCall(e.fn,i)
    if err!=nil{return "",true,err}
    for j,kind:=range []types.BasicKind{types.String,op.second}{
        ty,err:=e.valueType(i.Inputs[j]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
        if rust!=typedIRStringsRawRustKind(kind){return "",true,irUnsupported(i.Span,"different actual raw strings input carrier")}
    }
    if len(i.Results)==1{
        ty,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
        if rust!=typedIRStringsRawRustKind(op.result){return "",true,irUnsupported(i.Span,"different actual raw strings result carrier")}
    }
    a,b:=e.value(i.Inputs[0]),e.value(i.Inputs[1])
    // Typed Go strings already have the raw Vec<u8> representation.
    // Work on those exact bytes, not Rust UTF-8 string/rune indices.
    var expression string
    switch op.name{
    case "HasPrefix","HasSuffix":
        method:="starts_with";if op.name=="HasSuffix"{method="ends_with"}
        expression=fmt.Sprintf("(%s).as_slice().%s((%s).as_slice())",a,method,b)
    case "IndexByte","LastIndexByte":
        method:="position";if op.name=="LastIndexByte"{method="rposition"}
        expression=fmt.Sprintf("{ let __rg_string = &(%s); let __rg_byte = %s; __rg_string.iter().%s(|__rg_x| *__rg_x == __rg_byte).map_or(-1i64, |__rg_index| __rg_index as i64) }",a,b,method)
    default:return "",true,irUnsupported(i.Span,"unprojected ordinary raw strings operation")
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}
