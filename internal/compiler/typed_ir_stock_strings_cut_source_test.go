package compiler

import(
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRStockStringsCutActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func direct(a,b string)(string,string,bool){return strings.Cut(a,b)}
func pick(a,b string)string{return a}
func nested(a,b string)(string,string,bool){return strings.Cut(pick(a,b),":")}
func dormant(a,b string)(string,string,bool){return strings.Cut(a,b)}
func main(){
    a,b,ok:=direct("a:b",":")
    println(a,b,ok)
    a,b,ok=nested("x:y","unused")
    println(a,b,ok)
    strings.Cut("discarded",":")
    println(strings.Index("abc","b"))
}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary canonical Cut/Index owner",err)}
    s:=stock.stringIndex
    if s.source==nil||!s.source.cut||!s.indexActive||!typedIRStringIndexSignature(s.origin)||!typedIRStringCutSignature(s.cut)||
        s.cut.Pkg()!=s.origin.Pkg()||len(s.sites)!=4||len(s.unrooted)!=1||len(s.owners)!=1{
        t.Fatal("different actual mixed canonical Cut/Index source roster")
    }
    cuts,indexes,discarded,sourceControls,swaps,slots,nestedSwaps,resultSwaps:=0,0,0,0,0,0,0,0
    for _,site:=range s.sites{
        f:=site.caller
        op:=f.Blocks[site.block].Instrs[site.index]
        if !q.ownsStandardImport(site.source.Type,s.origin.Pkg())||!s.owns(site.source.Type,s.origin.Pkg()){t.Fatal("missing exact selected strings import owner")}
        if site.origin==s.origin{indexes++;continue}
        if site.origin!=s.cut||site.signature.Results().Len()!=3||
            !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.String])||
            !types.Identical(site.signature.Results().At(1).Type(),types.Typ[types.String])||
            !types.Identical(site.signature.Results().At(2).Type(),types.Typ[types.Bool]){
            t.Fatal("different exact checked Cut tuple")
        }
        cuts++
        emitter:=irRustEmitter{p:p,fn:f}
        code,handled,err:=s.instruction(emitter,op)
        if err!=nil||!handled||!strings.Contains(code,"__rg_hay[..__rg_at].to_vec()")||
            !strings.Contains(code,"__rg_hay[__rg_at+__rg_needle.len()..].to_vec()")||strings.Contains(code,"from_utf8"){
            t.Fatal("different actual checked Cut raw-byte output",code,err)
        }
        if len(op.Results)==0{discarded++;continue}
        frame:=typedIRStockScalarProducerFrame(p,f,nil)
        at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
        producer,where,yes:=frame.producer(f,op.Inputs[0],at)
        if !yes{t.Fatal("missing exact Cut operand producer")}
        switch f.Decl.Name.Name{
        case "direct":
            sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
            if !ok||site.source.Info.Uses[sel.Sel]!=s.cut{t.Fatal("different actual Cut selector")}
            site.source.Info.Uses[sel.Sel]=s.origin
            ordinary:=verifyTypedIR(p)
            _,sourceErr:=s.checkedSite(f,site.block,site.index)
            site.source.Info.Uses[sel.Sel]=s.cut
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different actual Cut source owner custody",ordinary,sourceErr)}
            sourceControls++
            changed:=op
            changed.Inputs=append([]IRValueID(nil),op.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            f.Blocks[site.block].Instrs[site.index]=changed
            ordinary=verifyTypedIR(p)
            _,sourceErr=s.checkedSite(f,site.block,site.index)
            f.Blocks[site.block].Instrs[site.index]=op
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different actual Cut ordered operands",ordinary,sourceErr)}
            swaps++
            if producer.Op!=IRLoad||len(producer.Places)!=1||len(f.Params)!=2{t.Fatal("different actual Cut parameter source")}
            id:=producer.Places[0]
            oldPlace:=f.Places[id]
            altered:=oldPlace
            if oldPlace.Symbol!=f.Params[0]||f.Params[0]==f.Params[1]{t.Fatal("different actual raw-string parameter slots")}
            altered.Symbol=f.Params[1];f.Places[id]=altered
            ordinary=verifyTypedIR(p)
            _,sourceErr=s.checkedSite(f,site.block,site.index)
            f.Places[id]=oldPlace
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different Cut same-type sampled place custody",ordinary,sourceErr)}
            slots++
            // Ordinary tuple types cannot distinguish the first two
            // positions; require both a fresh checked site and the retained
            // verification to reject reversed canonical result producers.
            changed=op
            changed.Results=append([]IRValueID(nil),op.Results...)
            changed.Results[0],changed.Results[1]=changed.Results[1],changed.Results[0]
            f.Blocks[site.block].Instrs[site.index]=changed
            ordinary=verifyTypedIR(p)
            _,freshErr:=s.checkedSite(f,site.block,site.index)
            retainedErr:=s.revalidate()
            f.Blocks[site.block].Instrs[site.index]=op
            if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different fresh/retained Cut same-type output order",ordinary,freshErr,retainedErr)}
            resultSwaps++
        case "nested":
            if producer.Op!=IRCall||len(producer.Inputs)!=2||producer.Inputs[0]==producer.Inputs[1]{t.Fatal("different actual nested Cut producer")}
            changed:=producer
            changed.Inputs=append([]IRValueID(nil),producer.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            f.Blocks[where.block].Instrs[where.row]=changed
            ordinary:=verifyTypedIR(p)
            _,sourceErr:=s.checkedSite(f,site.block,site.index)
            f.Blocks[where.block].Instrs[where.row]=producer
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("different actual nested Cut input custody",ordinary,sourceErr)}
            nestedSwaps++
        }
    }
    if cuts!=3||indexes!=1||discarded!=1||sourceControls!=1||swaps!=1||slots!=1||nestedSwaps!=1||resultSwaps!=1{
        t.Fatal("different exact Cut checked physical and copied control census",cuts,indexes,discarded,sourceControls,swaps,slots,nestedSwaps,resultSwaps)
    }
    owner:=s.sites[0].source.Type
    s.source.cut=false
    if s.owns(owner,s.origin.Pkg()){t.Fatal("Cut import ownership retained without its source proof")}
    s.source.cut=true
    if err:=s.revalidate();err!=nil{t.Fatal("restored exact Cut source proof",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked Cut emission",err)}
    raw:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(raw,"__rg_needle.is_empty()")!=4||strings.Count(raw,"__rg_hay[..__rg_at].to_vec()")!=3{
        t.Fatal("different actual Cut/Index physical emitter census")
    }
}

func TestTypedIRStockStringsCutExactOnlySource(t *testing.T){
    const prefix=`package main
import "strings"
func main(){a,b,ok:=strings.Cut("a:b",":");println(a,b,ok)}
`
    p:=typedIRStringIndexTestProgram(t,prefix)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual Cut-only source ownership",err)}
    s:=stock.stringIndex
    if s.indexActive||s.cut==nil||!s.source.cut||len(s.sites)!=1{t.Fatal("different actual Cut-only selected scope")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual Cut-only emission",err)}
    for name,extra:=range map[string]string{
        "retained":`func dormant(){f:=strings.Cut;_=f}`,
        "inactive-index":`func dormant(a,b string)int{return strings.Index(a,b)}`,
        "other":`func dormant(a,b string)bool{return strings.Contains(a,b)}`,
    }{
        t.Run(name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,prefix+extra)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil||!strings.Contains(err.Error(),"unproved checked source strings use"){t.Fatal("adjacent unowned string operation acquired authority",err)}
        })
    }
}
