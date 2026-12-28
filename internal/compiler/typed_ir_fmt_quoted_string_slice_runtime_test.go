package compiler

import(
    "bytes"
    "strings"
    "testing"
)

// Distinct generic live slice receipt, not the original SplitN or the
// prior source-only boundary. The exact unnamed []string plain %q
// descriptor quotes each visible byte string separately.
const typedIRQuotedStringSliceFreshSource=`package main
import "fmt"
type Named []string
func main(){
 var absent []string
 empty:=[]string{}
 ordinary:=[]string{"plain","two"}
 named:=Named{"named"}
 fmt.Printf("ordinary=%v / %v\n",ordinary,named)
 fmt.Printf("nil=%q empty=%q\n",absent,empty)
 data:=[]string{"outside","a b","\xff","雪","\"","\n","outside"}
 view:=data[1:6]
 fmt.Printf("visible=%q\n",view)
 data[2]="a\x00b"
 answer:=fmt.Sprintf("alias=%q\n",view)
 fmt.Print(answer)
}
`

func TestTypedIRQuotedStringSliceFreshNativeParity(t *testing.T){
    const expected="ordinary=[plain two] / [named]\nnil=[] empty=[]\nvisible=[\"a b\" \"\\xff\" \"雪\" \"\\\"\" \"\\n\"]\nalias=[\"a b\" \"a\\x00b\" \"雪\" \"\\\"\" \"\\n\"]\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/quoted-string-slice-generic-fresh",func(*testing.T)string{return typedIRQuotedStringSliceFreshSource},expected,"")
}
func TestTypedIRQuotedStringSliceSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRQuotedStringSliceFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked ordinary quoted string slice source",err)}
    f:=readableStraightActualFunction(t,p,"main")
    domain,err:=q.nativeFmtDomainCensus(f);if err!=nil{t.Fatal(err)}
    var namedSample IRValueID
    var call IRInstr
    var plan *typedIRStdCallPlan
    var boxValue IRValueID
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRCall{continue}
        cp,e:=q.standardInterfaceCall(i.Symbol)
        if e!=nil{t.Fatal(e)}
        if cp==nil||cp.kind!=typedIRStdPrintf||len(i.Inputs)!=2{continue}
        format,e:=domain.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if e!=nil{t.Fatal(e)}
        values,e:=domain.packedValues(i.Inputs[1]);if e!=nil{t.Fatal(e)}
        switch format{
        case "ordinary=%v / %v\n":
            if len(values)!=2||domain.defs[values[1]].Op!=IRBox||len(domain.defs[values[1]].Inputs)!=1{t.Fatal("missing actual adjacent named slice box")}
            namedSample=domain.defs[values[1]].Inputs[0]
        case "nil=%q empty=%q\n":
            if len(values)!=2||domain.defs[values[0]].Op!=IRBox||len(domain.defs[values[0]].Inputs)!=1{t.Fatal("missing actual nil string slice box")}
            call,plan,boxValue=i,cp,values[0]
        }
    }}
    if namedSample==0||boxValue==0||plan==nil||q.proveNativeFmtDomain(f,call,plan)!=nil{t.Fatal("different actual exact quoted slice domain")}
    named,e:=irInterfaceValueType(p,f,namedSample)
    if e!=nil||typedIRFmtQuotedStringSlice(named){t.Fatal("different adjacent actual named slice")}
    var site *IRInstr
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{op:=&block.Instrs[j];if len(op.Results)==1&&op.Results[0]==boxValue{
            if site!=nil{t.Fatal("duplicate actual quoted slice box")};site=op
        }}
    }
    if site==nil{t.Fatal("missing physical quoted slice site")}
    old:=*site;copied:=typedIRRecoverCopiedInstruction(old);copied.Inputs[0]=namedSample;*site=copied
    ordinary:=verifyTypedIR(p);refused:=q.proveNativeFmtDomain(f,call,plan);*site=old
    if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"typed-ir native fmt directive for dynamic")||
        verifyTypedIR(p)!=nil||q.proveNativeFmtDomain(f,call,plan)!=nil{t.Fatal("ordinary-valid copied same-underlying named slice acquired quoted authority",ordinary,refused)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary quoted slice emission",err)}
    count:=0
    for path,raw:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&!strings.HasSuffix(path,"go_fmt_scalar.rs"){
        count+=bytes.Count(raw,[]byte("aggregate_quoted_string(&item, spec)"))
    }}
    if count==0{t.Fatal("missing actual checked string slice descriptor quote branch")}
    for _,row:=range []struct{name,source string}{
        {"named-slice",`package main
import "fmt"
type Words []string
func main(){fmt.Printf("%q",Words{"x"})}
`},
        {"named-element",`package main
import "fmt"
type Word string
func main(){fmt.Printf("%q",[]Word{"x"})}
`},
        {"recursive",`package main
import "fmt"
func main(){fmt.Printf("%q",[][]string{{"x"}})}
`},
        {"flag",`package main
import "fmt"
func main(){fmt.Printf("%+q",[]string{"x"})}
`},
        {"width",`package main
import "fmt"
func main(){fmt.Printf("%4q",[]string{"x"})}
`},
        {"precision",`package main
import "fmt"
func main(){fmt.Printf("%.2q",[]string{"x"})}
`},
    }{t.Run(row.name,func(t *testing.T){
        pp:=readableStraightActualSource(t,row.source)
        qq,_,e:=typedIRErrorsJoinPrepareOrdinary(pp)
        if e==nil&&qq!=nil{e=emitTypedIR(pp,qq)}
        if e==nil{t.Fatal("unproved adjacent quoted slice mode acquired ordinary authority")}
    })}
}
