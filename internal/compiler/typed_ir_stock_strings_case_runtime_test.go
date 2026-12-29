package compiler

import (
    "strings"
    "testing"
)

const typedIRStringCaseFreshSource=`package main
import "strings"
func invoke[A any,R any](f func(A)R,a A)R{return f(a)}
func invoke2[A any,R any](f func(A,A)R,a,b A)R{return f(a,b)}
func alternate(a,b string)bool{return a==b}
func alternateLower(s string)string{return s}
func sample(s string)string{println("sample",s);return s}
func main(){
    println("direct",strings.EqualFold("K","K"),strings.ToLower("İẞΣςK"))
    fold:=strings.EqualFold
    lower:=strings.ToLower
    println("local",invoke2(alternate,"a","A"),invoke(alternateLower,"X"))
    println("fold",invoke2(fold,"ſ","S"),invoke2(fold,"Σ","ς"),fold("ẞ","ß"),fold("ß","SS"),fold("İ","i"))
    println("invalid",fold("\xff","\xfe"),fold("\xff","\uFFFD"),fold("\xe2\x82","\uFFFD"),fold("",""))
    println("lower",invoke(lower,"Iİı"),lower("\xffA"),lower("UNCHANGED"),lower(""),lower("\xe2\x82"))
    println("sampled",strings.EqualFold(sample("A"),sample("a")),strings.ToLower(sample("B")))
    strings.EqualFold(sample("Q"),"q")
    strings.ToLower(sample("Z"))
    println("index",strings.Index("abc","b"))
}
`
const typedIRStringCaseOnlyReferenceSource=`package main
import "strings"
func apply[T any,U any](fn func(T)U,value T)U{return fn(value)}
func compare[T any](fn func(T,T)bool,a,b T)bool{return fn(a,b)}
func main(){println(apply(strings.ToLower,"KK"),compare(strings.EqualFold,"Σ","σ"))}
`

func TestTypedIRStockStringsCaseFreshNativeParity(t *testing.T){
    for _,row:=range []struct{name,source,expected string}{
        {"mixed",typedIRStringCaseFreshSource,"direct true ißσςk\nlocal false X\nfold true true true false false\ninvalid true true false true\nlower iiı �a unchanged  ��\nsample A\nsample a\nsample B\nsampled true b\nsample Q\nsample Z\nindex 1\n"},
        {"ref-only",typedIRStringCaseOnlyReferenceSource,"kk true\n"},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-string-case/"+row.name,func(*testing.T)string{return row.source},"",row.expected)
        })
    }
}

func TestTypedIRStockStringsCaseActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStringCaseFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked stock strings case source",err)}
    s:=stock.stringIndex
    if !s.sealed||!s.indexActive||s.equalFold==nil||s.toLower==nil||s.cut!=nil||s.splitN!=nil||
        !s.source.caseSource.equalFold||!s.source.caseSource.toLower||len(s.references)!=2||len(s.sites)!=7||len(s.checkedUses)!=9||s.revalidate()!=nil{
        t.Fatal("different exact source case callable roster")
    }
    for _,site:=range s.references{
        if !s.caseOrigin(site.origin)||!s.owns(site.source.Type,s.origin.Pkg())||site.source.Info.Uses[site.use]!=site.origin{
            t.Fatal("different actual case reference owner")
        }
        f:=site.caller
        i:=f.Blocks[site.block].Instrs[site.index]
        code,handled,err:=s.instruction(irRustEmitter{p:p,fn:f,interfaces:q},i)
        if err!=nil||!handled||!strings.Contains(code,"crate::go_callable::Func::direct")||
            !strings.Contains(code,"crate::go_native_string_case::"){t.Fatal("different actual case callable",code,err)}
        alternateName,otherStock:="alternate","Contains"
        if site.origin==s.toLower{alternateName,otherStock="alternateLower","ToUpper"}
        var alternative IRInstr
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op==IRFuncRef&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==site.source.Type.Scope().Lookup(alternateName){
                if alternative.Symbol!=0{t.Fatal("duplicate exact same-type alternate callable")};alternative=op
            }
        }}
        if alternative.Symbol==0||alternative.Type!=i.Type{t.Fatal("missing actual same-type generated callable")}
        block:=&f.Blocks[site.block]
        edited:=typedIRMethodSiteCloneInstruction(i)
        edited.Symbol,edited.Instance,edited.Type=alternative.Symbol,alternative.Instance,alternative.Type
        block.Instrs[site.index]=edited
        ordinary:=verifyTypedIR(p)
        _,freshErr:=s.checkedReference(f,site.block,site.index)
        retainedErr:=s.revalidate()
        block.Instrs[site.index]=i
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("ordinary-valid case alternate callable borrowed receipt",ordinary,freshErr,retainedErr)
        }
        alt:=s.origin.Pkg().Scope().Lookup(otherStock)
        if alt==nil{t.Fatal("missing actual adjacent canonical source")}
        site.source.Info.Uses[site.use]=alt
        ordinary=verifyTypedIR(p)
        _,freshErr=s.checkedReference(f,site.block,site.index)
        retainedErr=s.revalidate()
        site.source.Info.Uses[site.use]=site.origin
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("same-signature copied adjacent source case callable accepted",ordinary,freshErr,retainedErr)
        }
    }
    copied:=0
    for _,site:=range s.sites{
        if site.origin!=s.equalFold||len(site.instruction.Results)!=1{continue}
        f:=site.caller
        block:=&f.Blocks[site.block]
        original:=block.Instrs[site.index]
        if len(original.Inputs)!=2{t.Fatal("different EqualFold argument roster")}
        edited:=typedIRMethodSiteCloneInstruction(original)
        edited.Inputs[0],edited.Inputs[1]=edited.Inputs[1],edited.Inputs[0]
        block.Instrs[site.index]=edited
        ordinary:=verifyTypedIR(p)
        _,freshErr:=s.checkedSite(f,site.block,site.index)
        retainedErr:=s.revalidate()
        block.Instrs[site.index]=original
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("ordinary-valid swapped case arguments accepted",ordinary,freshErr,retainedErr)
        }
        copied++
    }
    if copied!=2{t.Fatal("different exact direct EqualFold copy control roster",copied)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual canonical strings case source emission",err)}

    p=typedIRStringIndexTestProgram(t,typedIRStringCaseOnlyReferenceSource)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual case refs-only source receipt",err)}
    s=stock.stringIndex
    if s.indexActive||s.equalFold==nil||s.toLower==nil||len(s.sites)!=0||len(s.references)!=2||
        len(s.checkedUses)!=2||!s.sealed||s.revalidate()!=nil{t.Fatal("different case refs-only receipt")}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual case refs-only source emission",err)}
    for _,row:=range []string{
        "package main\nimport \"strings\"\nfunc main(){println(strings.ToLower(\"A\"));f:=strings.ToUpper;println(f(\"b\"))}\n",
        "package main\nimport \"strings\"\nfunc dormant(){f:=strings.ToLower;_=f}\nfunc main(){println(strings.ToLower(\"A\"))}\n",
        "package main\nimport (\"strings\"; \"unicode\")\nfunc main(){println(strings.ToLower(\"A\"));println(unicode.Version)}\n",
    }{
        fresh:=typedIRStringIndexTestProgram(t,row)
        _,_,err:=typedIRErrorsJoinPrepareOrdinary(fresh)
        if err==nil{t.Fatal("unproved adjacent strings case or Unicode storage source accepted")}
    }
}
