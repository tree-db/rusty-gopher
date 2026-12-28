package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRStockStringsSplitNActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func direct(a,b string,n,other int)[]string{println(other);return strings.SplitN(a,b,n)}
func pick(a,b string)string{return a}
func nested(a,b string,n int)[]string{return strings.SplitN(pick(a,b),":",n)}
func dormant(s,sep string,n int)[]string{return strings.SplitN(s,sep,n)}
func main(){
    v:=direct("a:b",":",2,7)
    println(v[0],v[1])
    v=nested("x:y","unused",1)
    println(v[0])
    strings.SplitN("discarded",":",0)
    a,b,ok:=strings.Cut("p:q",":")
    println(a,b,ok,strings.Index("abc","b"))
}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary canonical SplitN/Cut/Index source",err)}
    provider:=stock.stringIndex
    if provider.source==nil||!provider.source.splitN||!provider.source.cut||!provider.indexActive||
        !typedIRStringSplitNSignature(provider.splitN)||!typedIRStringCutSignature(provider.cut)||!typedIRStringIndexSignature(provider.origin)||
        provider.splitN.Pkg()!=provider.origin.Pkg()||len(provider.sites)!=5||len(provider.unrooted)!=1||
        len(provider.owners)!=1||provider.source.splitUTF8==(typedIRUTF8SDKSnapshot{}){
        t.Fatal("different exact selected SplitN dependency and site roster")
    }
    splits,discarded,indexes,cuts,sourceControls,swaps,slots,nestedSwaps:=0,0,0,0,0,0,0,0
    for _,site:=range provider.sites{
        f:=site.caller
        i:=f.Blocks[site.block].Instrs[site.index]
        if !provider.owns(site.source.Type,provider.origin.Pkg())||!q.ownsStandardImport(site.source.Type,provider.origin.Pkg()){
            t.Fatal("missing independently prepared exact strings owner")
        }
        if site.origin==provider.origin{indexes++;continue}
        if site.origin==provider.cut{cuts++;continue}
        if site.origin!=provider.splitN||site.signature.Results().Len()!=1||
            !types.Identical(site.signature.Results().At(0).Type(),types.NewSlice(types.Typ[types.String])){
            t.Fatal("different actual checked SplitN result type")
        }
        splits++
        code,handled,err:=provider.instruction(irRustEmitter{p:p,fn:f,interfaces:q},i)
        if err!=nil||!handled||!strings.Contains(code,"crate::go_memory::Slice::<Vec<u8>>::make")||
            !strings.Contains(code,"__rg_out.view(None, Some((__rg_i+1) as i64), None)")||
            !strings.Contains(code,"crate::go_string_range::raw_rune_width"){
            t.Fatal("different actual checked ordinary SplitN slice source",err)
        }
        if len(i.Results)==0{discarded++;continue}
        frame:=typedIRStockScalarProducerFrame(p,f,nil)
        at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
        if frame==nil{t.Fatal("missing actual sampled SplitN frame")}
        switch f.Decl.Name.Name{
        case "direct":
            sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr)
            if !ok||site.source.Info.Uses[sel.Sel]!=provider.splitN{t.Fatal("different actual SplitN source selector")}
            site.source.Info.Uses[sel.Sel]=provider.cut
            ordinary:=verifyTypedIR(p)
            _,sourceErr:=provider.checkedSite(f,site.block,site.index)
            site.source.Info.Uses[sel.Sel]=provider.splitN
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||provider.revalidate()!=nil{t.Fatal("different actual SplitN source callable",ordinary,sourceErr)}
            sourceControls++
            altered:=i
            altered.Inputs=append([]IRValueID(nil),i.Inputs...)
            altered.Inputs[0],altered.Inputs[1]=altered.Inputs[1],altered.Inputs[0]
            f.Blocks[site.block].Instrs[site.index]=altered
            ordinary=verifyTypedIR(p)
            _,sourceErr=provider.checkedSite(f,site.block,site.index)
            f.Blocks[site.block].Instrs[site.index]=i
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||provider.revalidate()!=nil{t.Fatal("different ordered SplitN arguments",ordinary,sourceErr)}
            swaps++
            count,_,ok:=frame.producer(f,i.Inputs[2],at)
            if !ok||count.Op!=IRLoad||len(count.Places)!=1||len(f.Params)!=4{t.Fatal("different actual SplitN sampled int")}
            id:=count.Places[0];old:=f.Places[id];changed:=old
            if old.Symbol!=f.Params[2]||f.Params[2]==f.Params[3]{t.Fatal("different actual SplitN count slots")}
            changed.Symbol=f.Params[3];f.Places[id]=changed
            ordinary=verifyTypedIR(p)
            _,sourceErr=provider.checkedSite(f,site.block,site.index)
            f.Places[id]=old
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||provider.revalidate()!=nil{t.Fatal("different SplitN sampled count slot",ordinary,sourceErr)}
            slots++
        case "nested":
            producer,where,ok:=frame.producer(f,i.Inputs[0],at)
            if !ok||producer.Op!=IRCall||len(producer.Inputs)!=2||producer.Inputs[0]==producer.Inputs[1]{t.Fatal("different actual nested SplitN input")}
            changed:=producer
            changed.Inputs=append([]IRValueID(nil),producer.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            f.Blocks[where.block].Instrs[where.row]=changed
            ordinary:=verifyTypedIR(p)
            _,sourceErr:=provider.checkedSite(f,site.block,site.index)
            f.Blocks[where.block].Instrs[where.row]=producer
            if ordinary!=nil||sourceErr==nil||verifyTypedIR(p)!=nil||provider.revalidate()!=nil{t.Fatal("different checked nested SplitN operand identity",ordinary,sourceErr)}
            nestedSwaps++
        }
    }
    if splits!=3||discarded!=1||indexes!=1||cuts!=1||sourceControls!=1||swaps!=1||slots!=1||nestedSwaps!=1{
        t.Fatal("different actual SplitN source and copied control roster",splits,discarded,indexes,cuts,sourceControls,swaps,slots,nestedSwaps)
    }
    inv:=provider.source.splitUTF8Inventory
    provider.source.splitUTF8Inventory.profile=nil
    if provider.owns(provider.sites[0].source.Type,provider.origin.Pkg()){
        t.Fatal("SplitN ownership retained without exact UTF8 proof")
    }
    provider.source.splitUTF8Inventory=inv
    if err:=provider.revalidate();err!=nil{t.Fatal("restored UTF8 dependency and SplitN source",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked SplitN emission",err)}
    raw:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(raw,"__rg_out.view(None, Some((__rg_i+1) as i64), None)")!=3||
        strings.Count(raw,"__rg_needle.is_empty()")!=5{
        t.Fatal("different actual SplitN/Cut/Index physical emission roster")
    }
}

func TestTypedIRStockStringsSplitNExactOnlySource(t *testing.T){
    const prefix=`package main
import "strings"
func main(){v:=strings.SplitN("x:y",":",2);println(v[0],v[1])}
`
    p:=typedIRStringIndexTestProgram(t,prefix)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual SplitN-only source",err)}
    s:=stock.stringIndex
    if s.indexActive||s.cut!=nil||s.splitN==nil||!s.source.splitN||len(s.sites)!=1{
        t.Fatal("different actual SplitN-only selected source")
    }
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual SplitN-only emission",err)}
    for name,extra:=range map[string]string{
        "retained":`func dormant(){f:=strings.SplitN;_=f}`,
        "inactive-cut":`func dormant(a,b string)(string,string,bool){return strings.Cut(a,b)}`,
        "inactive-index":`func dormant(a,b string)int{return strings.Index(a,b)}`,
        "other":`func dormant(a,b string)[]string{return strings.Split(a,b)}`,
    }{
        t.Run(name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,prefix+extra)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil||!strings.Contains(err.Error(),"unproved checked source strings use"){
                t.Fatal("adjacent unowned strings operation acquired authority",err)
            }
        })
    }
}
