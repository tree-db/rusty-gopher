package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
    "reflect"
)

//go:embed runtime/go_strconv_quote_ascii.rs
var typedIRQuoteASCIIRust []byte

// Ordinary direct quote operations share the already authenticated stock
// strconv physical source inventory. This is a distinct receiverless
// callable receipt; it does not identify, admit, or invoke NumError methods.
func(o *typedIRNumErrorOwner) quoteKind(fn *types.Func) string {
    if o==nil||o.stock==nil||fn==nil||fn.Pkg()!=o.stock||fn.Origin()!=fn||
        fn.Parent()!=o.stock.Scope()||o.stock.Scope().Lookup(fn.Name())!=fn||
        (fn.Name()!="Quote"&&fn.Name()!="QuoteToASCII"){return ""}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||
        typedIRParamLen(sig.RecvTypeParams())!=0||
        !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Typ[types.String]}){
        return ""
    }
    return fn.Name()
}

// The existing canonical direct call receipt proves the real source
// occurrence, external graph instance, typed ABI, and physical dominance.
// Bind the one string input to its exact ordinary sampled source producer,
// not a name, copied signature, or a guessed prior SSA value.
func(o *typedIRNumErrorOwner) checkedQuoteSite(f *IRFunction,block IRBlockID,row int,fn *types.Func)(*typedIRCheckedExternalFunctionSite,error){
    bad:=func()(*typedIRCheckedExternalFunctionSite,error){return nil,fmt.Errorf("unproved actual direct ordinary stock strconv quote site")}
    if o==nil||o.q==nil||o.source==nil||o.source.public==nil||o.source.public.profile!=o.profile||
        o.source.public.path!="strconv"||o.stockTxn==nil||o.stockTxn.owner!=o.q||
        o.stockTxn.program!=o.q.program||o.stockTxn.bindings==nil||o.quoteKind(fn)==""{return bad()}
    p,b:=o.q.program,o.stockTxn.bindings
    if !typedIRMathPureOrdinaryCommand(p,o.profile)||!typedIRChannelOrdinaryOwnership(p)||
        !p.StockPaths["strconv"]||p.packageIDs[o.stock]!=0||
        f==nil||f.InitOwner{return bad()}
    site,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,row,fn)
    if err!=nil{return nil,err}
    if site.source==nil||site.expression==nil||len(site.expression.Args)!=1||
        len(site.instruction.Inputs)!=1||len(site.instruction.Results)>1||
        len(site.params)!=1||len(site.results)!=1||
        !types.Identical(site.signature.Params().At(0).Type(),types.Typ[types.String])||
        !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String]){return bad()}
    i:=site.instruction
    frame:=typedIRStockScalarProducerFrame(p,f,nil)
    at:=typedIRFormatFloatPoint{block,row}
    if frame==nil{return bad()}
    expr:=site.expression.Args[0]
    _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,i,at,expr,i.Inputs[0],types.Typ[types.String],false)
    budget,last:=128,-1
    if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,at,sample,expr,i.Inputs[0],
        types.Typ[types.String],0,&budget,&last){return bad()}
    return site,nil
}

func(o *typedIRNumErrorOwner) recordQuoteSite(f *IRFunction,block IRBlockID,row int,fn *types.Func)error{
    site,err:=o.checkedQuoteSite(f,block,row,fn);if err!=nil{return err}
    if o.quoteSites==nil{o.quoteSites=map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{}}
    if o.quoteSites[f]==nil{o.quoteSites[f]=map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{}}
    at:=typedIRFormatFloatPoint{block,row}
    if o.quoteSites[f][at]!=nil{return fmt.Errorf("duplicate actual direct strconv quote site")}
    o.quoteSites[f][at]=site
    return nil
}

// Rejoin every currently emitted canonical quote occurrence and the
// original exact admission ledger, including the final source graph.
func(o *typedIRNumErrorOwner) revalidateQuoteSites(s *preparedTypedIRStock)error{
    if o==nil||len(o.quoteSites)==0{return nil}
    if s==nil||s!=o.stockTxn||s.owner!=o.q||s.program!=o.q.program{
        return fmt.Errorf("different final ordinary strconv quote transaction")
    }
    count:=0
    for _,f:=range s.program.Functions{
        for _,block:=range f.Blocks[1:]{for row,i:=range block.Instrs{
            fn,_:=o.symbol(i.Symbol).(*types.Func)
            if o.quoteKind(fn)==""{continue}
            at:=typedIRFormatFloatPoint{block.ID,row}
            prior:=o.quoteSites[f][at]
            fresh,err:=o.checkedQuoteSite(f,block.ID,row,fn)
            if err!=nil{return err}
            if prior==nil||!prior.same(fresh)||!o.owns(s.program,fresh.source.Type,o.stock){
                return fmt.Errorf("different final ordinary strconv quote source/physical receipt")
            }
            count++
        }}
    }
    expected:=0
    for _,sites:=range o.quoteSites{expected+=len(sites)}
    if count!=expected{return fmt.Errorf("different final ordinary strconv quote site census")}
    return nil
}

func(o *typedIRNumErrorOwner) quoteInstruction(e irRustEmitter,i IRInstr,fn *types.Func)(string,error){
    bad:=func()(string,error){return "",irUnsupported(i.Span,"missing final actual ordinary strconv quote site")}
    if o==nil||o.q==nil||o.stockTxn==nil||o.q!=e.interfaces||o.q.stock!=o.stockTxn||!o.stockTxn.matches(e.p,o.q)||e.fn==nil{return bad()}
    kind:=o.quoteKind(fn);if kind==""{return bad()}
    var selected *typedIRCheckedExternalFunctionSite
    for at,prior:=range o.quoteSites[e.fn]{
        if prior==nil||!reflect.DeepEqual(prior.instruction,i){continue}
        if selected!=nil{return bad()}
        fresh,err:=o.checkedQuoteSite(e.fn,at.block,at.row,fn)
        if err!=nil{return "",err}
        if !prior.same(fresh)||!o.owns(e.p,fresh.source.Type,o.stock)||
            !o.q.ownsStandardImport(fresh.source.Type,o.stock){return bad()}
        selected=fresh
    }
    if selected==nil{return bad()}
    // The string value has already been sampled exactly once. As for
    // existing pure scalar formats, a discarded successful allocation
    // has no further ordinary value effect.
    if len(i.Results)==0{return fmt.Sprintf("let _ = %s;",e.value(i.Inputs[0])),nil}
    renderer:="crate::go_fmt_scalar::strconv_quote"
    if kind=="QuoteToASCII"{renderer="crate::go_strconv_quote_ascii::quote_to_ascii"}
    return fmt.Sprintf("%s = %s(&%s);",e.value(i.Results[0]),renderer,e.value(i.Inputs[0])),nil
}

// The separate runtime asset follows only an actual admitted and
// revalidated ASCII operation; never rewrite the shared formatter asset.
func(o *typedIRNumErrorOwner) usesQuoteASCII()bool{
    if o==nil{return false}
    for _,sites:=range o.quoteSites{for _,site:=range sites{
        if site!=nil&&o.quoteKind(site.origin)=="QuoteToASCII"{return true}
    }}
    return false
}
