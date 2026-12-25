package compiler

import (
    "fmt"
    "go/ast"
    "sort"
)

// appendSites contributes the exact independently checked non-growing
// spread instruction to the selected capsule's existing physical site
// census. It grants neither source admission nor emitter activation.
// The caller owns the distinct selected policy and actual capture.
// The separately checked resource copy-out receipt is logical evidence
// for this same instruction, not another physical operation.
func(r *typedIRBoundedSpreadAppendProof) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||r.program==nil||r.bindings==nil||r.planner==nil||add==nil||len(r.sites)==0{
        return fmt.Errorf("missing actual selected bounded spread append physical site proof")
    }
    if err:=r.revalidate();err!=nil{return err}
    keys:=make([]typedIRBoundedAppendKey,0,len(r.sites))
    for key:=range r.sites{keys=append(keys,key)}
    sort.Slice(keys,func(i,j int)bool{
        a,b:=keys[i],keys[j]
        if a.symbol!=b.symbol{return a.symbol<b.symbol}
        if a.block!=b.block{return a.block<b.block}
        return a.index<b.index
    })
    p:=r.program
    for _,key:=range keys{
        want:=r.sites[key]
        if want==nil||want.function==nil||want.function.Symbol!=key.symbol||
            p.Function(key.symbol)!=want.function||want.source==nil||want.source.appendCall==nil{
            return fmt.Errorf("different actual selected bounded spread append site owner")
        }
        site,ok:=r.site(want.function,key.block,key.index)
        if !ok||site!=want||site.actual==nil||site.actual.Op!=IRAppend||!site.actual.Spread||
            len(site.actual.Inputs)!=2||len(site.actual.Results)!=1||
            site.actual.Inputs[0]!=site.destination||site.actual.Inputs[1]!=site.suffix||
            site.actual.Results[0]!=site.result{
            return fmt.Errorf("different retained checked bounded spread append instruction")
        }
        call:=site.source.appendCall
        span:=p.SpanNode(call)
        if span!=site.instruction.Span||span!=site.actual.Span||span.File==0||
            int(span.File)>=len(p.Files)||p.Files[span.File].Source==nil||
            span.Start<0||span.End<=span.Start||span.End>len(p.Files[span.File].Source){
            return fmt.Errorf("different actual selected bounded spread append source span")
        }
        if err:=add(site.function,key.block,key.index,call,"bounded-spread-append-no-growth");err!=nil{return err}
    }
    return nil
}
