package compiler

import (
    "fmt"
    "go/types"
    "strings"
    "testing"
)

// New structurally distinct dynamic-method witness. The receiver field
// is sampled to an ordinary local before Cut, so this is only a
// discovery-boundary test, not a new projected operand grant.
const typedIRCutDynamicMethodSource=`package main
import("errors";"strings")
type envelope struct{ message string; next error }
func(e envelope) Error()string{return e.message}
func(e envelope) Unwrap()error{
    text:=e.message
    prefix,rest,found:=strings.Cut(text,"=")
    if found&&prefix=="key"&&rest=="yes"{return e.next}
    return nil
}
func unpack(e error)error{return errors.Unwrap(e)}
func main(){
    cause:=errors.New("actual")
    println("index",strings.Index("left=right","="))
    println("accept",unpack(envelope{"key=yes",cause})==cause)
    println("wrong-prefix",unpack(envelope{"other=yes",cause})==nil)
    println("wrong-value",unpack(envelope{"key=no",cause})==nil)
    println("missing",unpack(envelope{"key",cause})==nil)
    println("first",unpack(envelope{"key=yes=more",cause})==nil)
}
`
func TestTypedIRStockStringsCutDynamicMaterializationNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/stock-cut-dynamic-materialization",func(*testing.T)string{return typedIRCutDynamicMethodSource},
        "","index 4\naccept true\nwrong-prefix true\nwrong-value true\nmissing true\nfirst true\n")
}

func TestTypedIRStockStringsCutDynamicMaterializationSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRCutDynamicMethodSource)
    before,after:=0,0
    q,stock,err:=typedIRErrorsJoinPrepareOrdinaryObserved(p,func(q *typedIRInterfacePlanner,stock *preparedTypedIRStock)error{
        if stock==nil||stock.stringIndex==nil{return fmt.Errorf("missing actual Index discovery owner")}
        s:=stock.stringIndex
        if s.cut==nil{
            before++
            canonical,_:=s.origin.Pkg().Scope().Lookup("Cut").(*types.Func)
            if !typedIRStringCutSignature(canonical)||s.source.cut||s.allowedOrigin(canonical)||s.sealed||len(s.sites)!=1||s.sites[0].origin!=s.origin||
                s.owns(s.sites[0].source.Type,s.origin.Pkg()){
                return fmt.Errorf("temporary Cut source acquired physical or import authority")
            }
        }else{
            after++
            if before==0||!s.source.cut||!s.indexActive||len(s.sites)!=2||!typedIRStringCutSignature(s.cut){
                return fmt.Errorf("different materialized canonical Cut/Index roster")
            }
        }
        return nil
    })
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||before==0||after==0{
        t.Fatal("actual ordinary dynamic discovery and physical materialization",before,after,err)
    }
    s:=stock.stringIndex
    if s.revalidate()!=nil||!s.sealed||len(s.unrooted)!=0||len(s.checkedUses)!=2{t.Fatal("incomplete final source and physical seal")}
    cuts:=0
    for _,site:=range s.sites{
        if site.origin!=s.cut{continue}
        cuts++
        f:=site.caller
        if f.Decl==nil||f.Decl.Name.Name!="Unwrap"||f.Decl.Recv==nil||len(site.instruction.Results)!=3||
            !s.owns(site.source.Type,s.origin.Pkg())||!q.ownsStandardImport(site.source.Type,s.origin.Pkg()){
            t.Fatal("different actual discovered method source/tuple owner")
        }
        old:=f.Blocks[site.block].Instrs[site.index]
        altered:=old
        altered.Results=append([]IRValueID(nil),old.Results...)
        altered.Results[0],altered.Results[1]=altered.Results[1],altered.Results[0]
        f.Blocks[site.block].Instrs[site.index]=altered
        ordinary:=verifyTypedIR(p)
        _,freshErr:=s.checkedSite(f,site.block,site.index)
        retainedErr:=s.revalidate()
        f.Blocks[site.block].Instrs[site.index]=old
        if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
            t.Fatal("copied materialized method tuple order",ordinary,freshErr,retainedErr)
        }
    }
    if cuts!=1{t.Fatal("different materialized method Cut census",cuts)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked dynamic Cut emission",err)}
    // Adjacent method source that never materializes, retains a
    // callable value, or calls a different stock operation receives no
    // provisional final ownership (even with an independent live Index).
    for name,source:=range map[string]string{
        "dormant-method":`package main
import "strings"
type unused struct{}
func(unused) lookup(){strings.Cut("a:b",":")}
func main(){println(strings.Index("abc","b"))}
`,
        "retained":`package main
import "strings"
type unused struct{}
func(unused) lookup(){f:=strings.Cut;_=f}
func main(){println(strings.Index("abc","b"))}
`,
        "other":`package main
import "strings"
type unused struct{}
func(unused) lookup(){strings.Contains("abc","b")}
func main(){println(strings.Index("abc","b"))}
`,
    }{
        t.Run(name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil||!strings.Contains(err.Error(),"unproved checked source strings use"){t.Fatal("unmaterialized or unowned source acquired authority",err)}
        })
    }
}
