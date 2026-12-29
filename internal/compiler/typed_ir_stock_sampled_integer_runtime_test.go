package compiler

import (
    "go/token"
    "strings"
    "testing"
)

// Two ordinary canonical consumers of the shared scalar proof. Counts
// and base/width are genuine evaluated integer expressions, not source
// rewrites or precomputed temporaries. All root computations remain
// eager and in one checked block.
const typedIRStockSampledIntegerFreshSource=`package main
import("strings";"strconv")
var order int
func left()int{order=order*10+1;return 1}
func right()int{order=order*10+2;return 2}
func last()int{order=order*10+3;return 0}
func sampled(s,sep string)[]string{return strings.SplitN(s,sep,(left()+right())-(last()+1))}
func count(s,sep string,n,d int)[]string{return strings.SplitN(s,sep,(1+n)*(d-1))}
func all(s,sep string,n int)[]string{return strings.SplitN(s,sep,-n)}
func signed(s string,base,width int)(int64,error){return strconv.ParseInt(s,base+1,2*width)}
func main(){
    a:=sampled("k:l:m",":")
    println("sampled",len(a),cap(a),a[0],a[1],order)
    b:=count("p,q,r,s",",",1,2)
    println("count",len(b),cap(b),b[0],b[1])
    c:=all("x:y:z",":",1)
    println("unary",len(c),cap(c),c[0],c[2])
    value,e:=signed("-17",8,4)
    println("parse",value,e==nil)
    value,e=signed("99",8,4)
    println("invalid",value,e==nil)
}
`

func TestTypedIRStockSampledIntegerFreshNativeParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/stock-sampled-eager-integer",func(*testing.T)string{return typedIRStockSampledIntegerFreshSource},
        "","sampled 2 2 k l:m 123\ncount 2 2 p q,r,s\nunary 3 3 x z\nparse -16 true\ninvalid 0 false\n")
}

func TestTypedIRStockSampledIntegerExactSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStockSampledIntegerFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||q.nativeNumError==nil{t.Fatal("actual shared stock integer source",err)}
    s:=stock.stringIndex
    if s.revalidate()!=nil||len(s.sites)!=3||s.splitN==nil{t.Fatal("different actual sampled integer SplitN site roster")}
    binary,unary,cursor:=0,0,0
    for _,site:=range s.sites{
        f:=site.caller
        op:=site.instruction
        frame:=typedIRStockScalarProducerFrame(p,f,nil)
        at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
        if len(op.Inputs)!=3||frame==nil{t.Fatal("missing actual arithmetic count operand")}
        producer,where,ok:=frame.producer(f,op.Inputs[2],at)
        if !ok{t.Fatal("missing actual arithmetic source producer")}
        block:=&f.Blocks[where.block]
        refuse:=func(label string,restore func()){
            t.Helper()
            ordinary:=verifyTypedIR(p)
            _,freshErr:=s.checkedSite(f,site.block,site.index)
            retainedErr:=s.revalidate()
            restore()
            if ordinary!=nil||freshErr==nil||retainedErr==nil||verifyTypedIR(p)!=nil||s.revalidate()!=nil{
                t.Fatal(label,ordinary,freshErr,retainedErr)
            }
        }
        switch f.Decl.Name.Name{
        case "sampled":
            if producer.Op!=IRBinary||producer.Token!=token.SUB||len(producer.Inputs)!=2{t.Fatal("different actual eager sampled root")}
            changed:=producer
            changed.Token=token.ADD
            block.Instrs[where.row]=changed
            refuse("ordinary-valid copied integer operator token",func(){block.Instrs[where.row]=producer})
            changed=producer
            changed.Inputs=append([]IRValueID(nil),producer.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            block.Instrs[where.row]=changed
            refuse("ordinary-valid copied same-type arithmetic operands",func(){block.Instrs[where.row]=producer})
            binary++
            left,leftPoint,ok:=frame.producer(f,producer.Inputs[0],where)
            right,rightPoint,okRight:=frame.producer(f,producer.Inputs[1],where)
            if !ok||!okRight||left.Op!=IRBinary||left.Token!=token.ADD||right.Op!=IRBinary||right.Token!=token.ADD||
                len(left.Inputs)!=2||len(right.Inputs)!=2||rightPoint.row<=leftPoint.row||rightPoint.block!=where.block{
                t.Fatal("different actual nested eager sampled geometry")
            }
            third,thirdPoint,okThird:=frame.producer(f,right.Inputs[0],rightPoint)
            first,firstPoint,ok:=frame.producer(f,left.Inputs[0],leftPoint)
            if !ok||!okThird||first.Op!=IRCall||len(first.Inputs)!=0||third.Op!=IRCall||len(third.Inputs)!=0||
                firstPoint.block!=where.block||thirdPoint.block!=where.block||firstPoint.row>=thirdPoint.row||thirdPoint.row<=leftPoint.row{
                t.Fatal("different checked nested calls")
            }
            // Move only the later no-argument call ahead of the left
            // subtree, retaining dependency-before-use and exact source
            // spans/IDs. Immediate parent producer order still matches.
            oldRows:=block.Instrs
            altered:=append([]IRInstr(nil),oldRows...)
            copy(altered[firstPoint.row+1:thirdPoint.row+1],oldRows[firstPoint.row:thirdPoint.row])
            altered[firstPoint.row]=oldRows[thirdPoint.row]
            block.Instrs=altered
            refuse("ordinary-valid copied nested arithmetic sample order",func(){block.Instrs=oldRows})
            cursor++
        case "all":
            if producer.Op!=IRUnary||producer.Token!=token.SUB||len(producer.Inputs)!=1{t.Fatal("different actual unary arithmetic producer")}
            changed:=producer;changed.Token=token.ADD
            block.Instrs[where.row]=changed
            refuse("ordinary-valid copied unary sign",func(){block.Instrs[where.row]=producer})
            unary++
        case "count":
            if producer.Op!=IRBinary||producer.Token!=token.MUL{t.Fatal("different actual nested constant-context arithmetic")}
        default:t.Fatal("unexpected checked arithmetic consumer",f.Decl.Name.Name)
        }
    }
    if binary!=1||unary!=1||cursor!=1{t.Fatal("different actual copied arithmetic control roster",binary,unary,cursor)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual shared integer arithmetic emission",err)}
    adjacent:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func split(n int)[]string{return strings.SplitN("a:b",":",n/2)}
func main(){println(len(split(4)))}
`)
    _,_,err=typedIRErrorsJoinPrepareOrdinary(adjacent)
    if err==nil||!strings.Contains(err.Error(),"different checked strings.SplitN sampled argument source/order"){
        t.Fatal("unproved division acquired sampled arithmetic authority",err)
    }
}
