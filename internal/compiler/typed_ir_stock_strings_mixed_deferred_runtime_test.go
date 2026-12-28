package compiler

import (
    "fmt"
    "testing"
)

// Complete combined owner witness: Index and SplitN are physically
// selected before the dynamic Unwrap body containing the only Cut.
// The SplitN count also exercises the independent eager integer proof.
const typedIRStockStringsMixedDeferredSource=`package main
import("errors";"strings")
type wireError struct{ detail string; cause error }
func(e wireError)Error()string{return e.detail}
func(e wireError)Unwrap()error{
    payload:=e.detail
    head,tail,found:=strings.Cut(payload,"/")
    if found&&head=="open"&&tail=="yes"{return e.cause}
    return nil
}
func unpack(e error)error{return errors.Unwrap(e)}
func parts(text string,n int)[]string{return strings.SplitN(text,":",n+1)}
func main(){
    cause:=errors.New("source")
    println("index",strings.Index("start/end","/"))
    p:=parts("a\xff:b:c",1)
    println("parts",len(p),cap(p),p[0]=="a\xff",p[1])
    println("open",unpack(wireError{"open/yes",cause})==cause)
    println("closed",unpack(wireError{"closed/yes",cause})==nil)
    println("missing",unpack(wireError{"open",cause})==nil)
    println("first",unpack(wireError{"open/yes/later",cause})==nil)
}
`

func TestTypedIRStockStringsMixedDeferredNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/stock-strings-mixed-deferred",func(*testing.T)string{return typedIRStockStringsMixedDeferredSource},
        "","index 5\nparts 2 2 true b:c\nopen true\nclosed true\nmissing true\nfirst true\n")
}

func TestTypedIRStockStringsMixedDeferredSourceReceipt(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStockStringsMixedDeferredSource)
    var initial *typedIRStringIndexSource
    before,after:=0,0
    q,stock,err:=typedIRErrorsJoinPrepareOrdinaryObserved(p,func(q *typedIRInterfacePlanner,stock *preparedTypedIRStock)error{
        if stock==nil||stock.stringIndex==nil{return fmt.Errorf("missing actual mixed strings discovery owner")}
        s:=stock.stringIndex
        if s.source==nil||!s.indexActive||!typedIRStringSplitNSignature(s.splitN)||!s.source.splitN||
            s.source.splitUTF8==(typedIRUTF8SDKSnapshot{})||s.source.splitUTF8Inventory.profile!=p.StockProfile{
            return fmt.Errorf("different active SplitN/UTF8 source receipt")
        }
        snapshot:=*s.source
        if s.cut==nil{
            before++
            if s.source.cut||s.sealed||len(s.sites)!=2||s.owns(s.sites[0].source.Type,s.origin.Pkg()){
                return fmt.Errorf("pending Cut obtained early owner or physical authority")
            }
            if initial==nil{initial=&snapshot}else if snapshot!=*initial{return fmt.Errorf("changed active source receipt before discovery")}
        }else{
            after++
            if before==0||!typedIRStringCutSignature(s.cut)||!s.source.cut||len(s.sites)!=3{return fmt.Errorf("different final mixed physical roster")}
            snapshot.cut=false
            if initial==nil||snapshot!=*initial{return fmt.Errorf("Cut discovery changed active SplitN/UTF8 source receipt")}
        }
        return nil
    })
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||before==0||after==0{
        t.Fatal("actual mixed dynamic discovery and materialization",before,after,err)
    }
    s:=stock.stringIndex
    if s.revalidate()!=nil||!s.sealed||len(s.sites)!=3||len(s.checkedUses)!=3||len(s.unrooted)!=0{t.Fatal("different final mixed source and physical seal")}
    index,split,cut:=0,0,0
    for _,site:=range s.sites{
        if !s.owns(site.source.Type,s.origin.Pkg())||!q.ownsStandardImport(site.source.Type,s.origin.Pkg()){
            t.Fatal("missing final common owner of independently proved operations")
        }
        switch site.origin{
        case s.origin:
            index++
        case s.splitN:
            split++
            if site.caller.Decl==nil||site.caller.Decl.Name.Name!="parts"||len(site.instruction.Results)!=1{t.Fatal("different actual SplitN arithmetic caller")}
        case s.cut:
            cut++
            if site.caller.Decl==nil||site.caller.Decl.Name.Name!="Unwrap"||site.caller.Decl.Recv==nil||len(site.instruction.Results)!=3{
                t.Fatal("different actual final deferred Cut tuple")
            }
        default:t.Fatal("unproved additional mixed strings operation")
        }
    }
    if index!=1||split!=1||cut!=1{t.Fatal("different exact mixed physical census",index,split,cut)}
    owner:=s.sites[0].source.Type
    s.source.cut=false
    cutOwner:=s.owns(owner,s.origin.Pkg())
    s.source.cut=true
    s.source.splitN=false
    splitOwner:=s.owns(owner,s.origin.Pkg())
    s.source.splitN=true
    if cutOwner||splitOwner||s.revalidate()!=nil{t.Fatal("complete owner remained after copied missing source operation receipt")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked mixed deferred strings emission",err)}
}
