package compiler

import (
    "strings"
    "testing"
)

// Distinct ordinary generic transport with actual canonical Index
// function values, a generated local function, and an independent
// live direct call. The external value can be returned and sampled
// through ordinary callable slots; no Unicode or other stock leaf.
const typedIRStringIndexCallableFreshSource=`package main
import "strings"
func invoke[A any,R any](f func(A,A)R,a,b A)R{return f(a,b)}
func delta(a,b string)int{return len(a)-len(b)}
func pick()func(string,string)int{return strings.Index}
func main(){
    println("direct",strings.Index("aaaa","aa"))
    println("local",invoke(delta,"hello","a"))
    println("argument",invoke(strings.Index,"x\xffy","\xff"))
    f:=pick()
    println("stored",invoke(f,"prefix","suffix"))
}
`
const typedIRStringIndexOnlyCallableFreshSource=`package main
import "strings"
func main(){find:=strings.Index;println("reference-only",find("banana","na"))}
`
func TestTypedIRStockStringsIndexCallableFreshNativeParity(t *testing.T){
    for _,row:=range []struct{name,source,expected string}{
        {"mixed",typedIRStringIndexCallableFreshSource,"direct 0\nlocal 4\nargument 1\nstored -1\n"},
        {"reference-only",typedIRStringIndexOnlyCallableFreshSource,"reference-only 2\n"},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-index-callable/"+row.name,func(*testing.T)string{return row.source},"",row.expected)
        })
    }
}

func TestTypedIRStockStringsIndexCallableActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStringIndexCallableFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked canonical Index callable source",err)}
    s:=stock.stringIndex
    if !s.indexActive||s.cut!=nil||s.splitN!=nil||!s.sealed||len(s.sites)!=1||len(s.references)!=2||
        len(s.checkedUses)!=3||s.revalidate()!=nil{t.Fatal("different exact direct and first-class Index source roster")}
    copiedTargets,sourceControls,signatureControls:=0,0,0
    for _,site:=range s.references{
        if !s.owns(site.source.Type,s.origin.Pkg())||!q.ownsStandardImport(site.source.Type,s.origin.Pkg())||
            site.use==nil||site.source.Info.Uses[site.use]!=s.origin||site.origin!=s.origin||site.signature.Params().Len()!=2||site.signature.Results().Len()!=1{
            t.Fatal("different actual reference source and signature owner")
        }
        f:=site.caller
        i:=f.Blocks[site.block].Instrs[site.index]
        code,handled,err:=s.instruction(irRustEmitter{p:p,fn:f,interfaces:q},i)
        if err!=nil||!handled||!strings.Contains(code,"crate::go_callable::Func::direct")||
            !strings.Contains(code,"__rg_needle.is_empty()")||strings.Contains(code,"from_utf8"){
            t.Fatal("different actual reference uses exact ordinary callable and raw scan",code,err)
        }
        if f.Decl==nil||f.Decl.Name.Name!="main"{continue}
        var alternative IRInstr
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op==IRFuncRef&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==site.source.Type.Scope().Lookup("delta"){
                if alternative.Symbol!=0{t.Fatal("duplicate actual generated alternative descriptor")}
                alternative=op
            }
        }}
        if alternative.Symbol==0||alternative.Type!=i.Type{t.Fatal("missing actual same-signature generated descriptor")}
        block:=&f.Blocks[site.block]
        edited:=typedIRMethodSiteCloneInstruction(i)
        edited.Symbol,edited.Instance,edited.Type=alternative.Symbol,alternative.Instance,alternative.Type
        block.Instrs[site.index]=edited
        ordinary:=verifyTypedIR(p)
        _,freshErr:=typedIRCheckedDirectDependencyFunctionReference(s.bindings,f,site.block,site.index,s.origin)
        retainedErr:=s.revalidate()
        block.Instrs[site.index]=i
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("ordinary-valid alternate function descriptor borrowed stock source",ordinary,freshErr,retainedErr)
        }
        copiedTargets++
        alternateSource:=s.origin.Pkg().Scope().Lookup("LastIndex")
        if alternateSource==nil{t.Fatal("missing actual adjacent canonical LastIndex source object")}
        site.source.Info.Uses[site.use]=alternateSource
        ordinary=verifyTypedIR(p)
        _,freshErr=s.checkedReference(f,site.block,site.index)
        retainedErr=s.revalidate()
        site.source.Info.Uses[site.use]=s.origin
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("different copied source function value identity",ordinary,freshErr,retainedErr)
        }
        sourceControls++
        edited=i;edited.Type=0
        block.Instrs[site.index]=edited
        _,freshErr=s.checkedReference(f,site.block,site.index)
        block.Instrs[site.index]=i
        if freshErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("unproved reference callable signature accepted",freshErr)}
        signatureControls++
    }
    if copiedTargets!=1||sourceControls!=1||signatureControls!=1{
        t.Fatal("different actual reference copied control roster",copiedTargets,sourceControls,signatureControls)
    }
    if roster,ok:=typedIRRecoverIndexSites(p,q);ok||roster!=nil{t.Fatal("retained callable acquired existing direct Index recovery contract")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked stock callable source emission",err)}

    p=typedIRStringIndexTestProgram(t,typedIRStringIndexOnlyCallableFreshSource)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("reference-only canonical Index source transaction",err)}
    s=stock.stringIndex
    if !s.indexActive||len(s.sites)!=0||len(s.references)!=1||len(s.checkedUses)!=1||!s.sealed||s.revalidate()!=nil{
        t.Fatal("reference-only actual physical provider receipt differs")
    }
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual reference-only Index source emission",err)}

    direct:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func main(){println(strings.Index("abc","b"))}
`)
    dq,_,err:=typedIRErrorsJoinPrepareOrdinary(direct)
    if err!=nil||dq==nil{t.Fatal("actual adjacent direct-only owner",err)}
    if roster,ok:=typedIRRecoverIndexSites(direct,dq);!ok||len(roster)!=1{t.Fatal("existing direct Index recovery roster not retained")}
    for _,row:=range []struct{name,source,reason string}{
        {"retained-cut",`package main
import "strings"
func main(){println(strings.Index("a","a"));f:=strings.Cut;a,b,ok:=f("a:b",":");println(a,b,ok)}
`,"unproved actual selected strings function reference"},
        {"retained-splitn",`package main
import "strings"
func main(){println(strings.Index("a","a"));f:=strings.SplitN;println(len(f("a:b",":",1)))}
`,"unproved actual selected strings function reference"},
        {"dormant-index",`package main
import "strings"
func dormant(){f:=strings.Index;_=f}
func main(){println(strings.Index("a","a"))}
`,"unproved checked source strings use"},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,row.source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil||!strings.Contains(err.Error(),row.reason){t.Fatal("unproved stock reference acquired authority",err)}
        })
    }
}
