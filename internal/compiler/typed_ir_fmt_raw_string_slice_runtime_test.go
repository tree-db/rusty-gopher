package compiler

import(
    "bytes"
    "strings"
    "testing"
)

// Independent ordinary dynamic string-slice formatting: the original
// interface box retains a live slice header and each visible item is
// formatted with the exact plain scalar %s text semantics.
const typedIRRawStringSliceFreshSource=`package main
import "fmt"
type Alias = []string
type Named []string
func main(){
 var absent []string
 empty:=[]string{}
 named:=Named{"named"}
 fmt.Printf("default=%v\n",named)
 fmt.Printf("nil=%s empty=%s\n",absent,empty)
 data:=Alias{"outside","a b","\xff","雪","","outside"}
 view:=data[1:5]
 fmt.Printf("visible=%s\n",view)
 data[2]="a\x00b"
 other:=[]string{"two",""}
 answer:=fmt.Sprintf("both=%s / %s\n",view,other)
 fmt.Print(answer)
 fmt.Printf("quoted=%q\n",other)
}
`

func TestTypedIRRawStringSliceFreshNativeParity(t *testing.T){
    const expected="default=[named]\nnil=[] empty=[]\nvisible=[a b \xff 雪 ]\nboth=[a b a\x00b 雪 ] / [two ]\nquoted=[\"two\" \"\"]\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/raw-string-slice-generic-fresh",func(*testing.T)string{return typedIRRawStringSliceFreshSource},expected,"")
}
func TestTypedIRRawStringSliceSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRRawStringSliceFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual checked ordinary raw string slice source",err)}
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
        case "default=%v\n":
            if len(values)!=1||domain.defs[values[0]].Op!=IRBox||len(domain.defs[values[0]].Inputs)!=1{t.Fatal("missing actual adjacent named slice box")}
            namedSample=domain.defs[values[0]].Inputs[0]
        case "nil=%s empty=%s\n":
            if len(values)!=2||domain.defs[values[0]].Op!=IRBox||len(domain.defs[values[0]].Inputs)!=1{t.Fatal("missing actual nil string slice box")}
            call,plan,boxValue=i,cp,values[0]
        }
    }}
    if namedSample==0||boxValue==0||plan==nil||q.proveNativeFmtDomain(f,call,plan)!=nil{t.Fatal("different actual exact raw slice domain")}
    named,e:=irInterfaceValueType(p,f,namedSample)
    if e!=nil||typedIRFmtRawStringSliceSpec(&typedIRFmtSpec{verb:'s',width:-1,precision:-1},named){t.Fatal("different adjacent actual named slice")}
    var site *IRInstr
    for bi:=range f.Blocks[1:]{
        block:=&f.Blocks[bi+1]
        for j:=range block.Instrs{op:=&block.Instrs[j];if len(op.Results)==1&&op.Results[0]==boxValue{
            if site!=nil{t.Fatal("duplicate actual raw slice box")};site=op
        }}
    }
    if site==nil{t.Fatal("missing physical raw slice site")}
    old:=*site;copied:=typedIRRecoverCopiedInstruction(old);copied.Inputs[0]=namedSample;*site=copied
    ordinary:=verifyTypedIR(p);refused:=q.proveNativeFmtDomain(f,call,plan);*site=old
    if ordinary!=nil||refused==nil||!strings.Contains(refused.Error(),"typed-ir native fmt directive for dynamic")||
        verifyTypedIR(p)!=nil||q.proveNativeFmtDomain(f,call,plan)!=nil{t.Fatal("ordinary-valid copied same-underlying named slice acquired raw authority",ordinary,refused)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary raw slice emission",err)}
    rawCount,quotedCount:=0,0
    for path,raw:=range p.Compiler.files{if strings.HasSuffix(path,".rs")&&!strings.HasSuffix(path,"go_fmt_scalar.rs"){
        rawCount+=bytes.Count(raw,[]byte("aggregate_raw_string(&item, spec)"))
        quotedCount+=bytes.Count(raw,[]byte("aggregate_quoted_string(&item, spec)"))
    }}
    if rawCount==0||quotedCount==0{t.Fatal("missing actual checked string slice raw/quoted mode branches",rawCount,quotedCount)}
    for _,row:=range []struct{name,source string}{
        {"named-slice",`package main
import "fmt"
type Words []string
func main(){fmt.Printf("%s",Words{"x"})}
`},
        {"named-element",`package main
import "fmt"
type Word string
func main(){fmt.Printf("%s",[]Word{"x"})}
`},
        {"recursive",`package main
import "fmt"
func main(){fmt.Printf("%s",[][]string{{"x"}})}
`},
        {"flag",`package main
import "fmt"
func main(){fmt.Printf("%+s",[]string{"x"})}
`},
        {"width",`package main
import "fmt"
func main(){fmt.Printf("%4s",[]string{"x"})}
`},
        {"precision",`package main
import "fmt"
func main(){fmt.Printf("%.2s",[]string{"x"})}
`},
    }{t.Run(row.name,func(t *testing.T){
        pp:=readableStraightActualSource(t,row.source)
        qq,_,e:=typedIRErrorsJoinPrepareOrdinary(pp)
        if e==nil&&qq!=nil{e=emitTypedIR(pp,qq)}
        if e==nil{t.Fatal("unproved adjacent raw slice mode acquired ordinary authority")}
    })}
}
