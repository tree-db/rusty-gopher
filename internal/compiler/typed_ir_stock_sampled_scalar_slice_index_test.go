package compiler

import (
    "strings"
    "testing"
)

const typedIRStockSampledScalarSliceIndexFixture=`package main
import "strings"
var sampled int
func mark(n,k int)int{sampled=sampled*10+n;return k}
func split(a,b []string,counts,otherCounts []int,i,j,k int)[]string{
    println(len(b),len(otherCounts))
    return strings.SplitN(a[mark(1,i)],a[mark(2,j)],counts[mark(3,k)])
}
func cut(a []string,i,j int)(string,string,bool){
    return strings.Cut(a[mark(4,i)],a[mark(5,j)])
}
func main(){
    a:=[]string{"a:b:c",":"}
    b:=[]string{"other"}
    counts:=[]int{2}
    otherCounts:=[]int{9}
    v:=split(a,b,counts,otherCounts,0,1,0)
    println(v[0],v[1],sampled)
    left,right,ok:=cut(a,0,1)
    println(left,right,ok,sampled)
}
`

func TestTypedIRStockSampledScalarSliceIndexActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,typedIRStockSampledScalarSliceIndexFixture)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual shared sampled slice-index source",err)}
    s:=stock.stringIndex
    if !s.sealed||s.splitN==nil||s.cut==nil||len(s.sites)!=2||s.revalidate()!=nil{
        t.Fatal("different exact existing SplitN/Cut sampled site roster")
    }
    count:=0
    for _,site:=range s.sites{
        if site.origin!=s.splitN{continue}
        f:=site.caller
        frame:=typedIRStockScalarProducerFrame(p,f,nil)
        if frame==nil||len(f.Params)!=7{t.Fatal("actual distinct sampled slice/index formal roster")}
        i:=f.Blocks[site.block].Instrs[site.index]
        at:=typedIRFormatFloatPoint{block:site.block,row:site.index}
        sampled,elementAt,ok:=frame.producer(f,i.Inputs[0],at)
        if !ok||sampled.Op!=IRLoad||len(sampled.Places)!=1{t.Fatal("actual sampled element load")}
        sampledPlace:=f.Places[sampled.Places[0]]
        if sampledPlace.Kind!=IRPlaceIndex||sampledPlace.Parent!=0||sampledPlace.Base==0||sampledPlace.Index==0{
            t.Fatal("actual sampled direct slice element place")
        }
        base,baseAt,ok:=frame.producer(f,sampledPlace.Base,elementAt)
        if !ok||base.Op!=IRLoad||len(base.Places)!=1{t.Fatal("actual earlier sampled local slice descriptor")}
        index,indexAt,ok:=frame.producer(f,sampledPlace.Index,elementAt)
        if !ok||index.Op!=IRCall||len(index.Inputs)!=2||baseAt.block!=indexAt.block||baseAt.row>=indexAt.row{
            t.Fatal("actual later sampled helper index")
        }
        indexArg,_,ok:=frame.producer(f,index.Inputs[1],indexAt)
        if !ok||indexArg.Op!=IRLoad||len(indexArg.Places)!=1{t.Fatal("actual sampled integer helper argument")}
        check:=func(){
            t.Helper()
            if e:=verifyTypedIR(p);e!=nil{t.Fatal("copied IR must preserve ordinary typing",e)}
            if _,e:=s.checkedSite(f,site.block,site.index);e==nil{t.Fatal("copied sampled slice source admitted")}
            if e:=s.revalidate();e==nil{t.Fatal("stale sampled slice source receipt admitted")}
        }
        t.Run("copied-slice-base",func(t *testing.T){
            id:=base.Places[0];old:=f.Places[id]
            if old.Symbol!=f.Params[0]||f.Params[0]==f.Params[1]{t.Fatal("different original slice slots")}
            changed:=old;changed.Symbol=f.Params[1];f.Places[id]=changed
            check();f.Places[id]=old
            if verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("restored exact sampled slice source")}
        })
        t.Run("copied-index-slot",func(t *testing.T){
            id:=indexArg.Places[0];old:=f.Places[id]
            if old.Symbol!=f.Params[4]||f.Params[4]==f.Params[5]{t.Fatal("different original sampled integer slots")}
            changed:=old;changed.Symbol=f.Params[5];f.Places[id]=changed
            check();f.Places[id]=old
            if verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("restored exact sampled integer source")}
        })
        t.Run("copied-base-after-index",func(t *testing.T){
            block:=&f.Blocks[baseAt.block]
            old:=append([]IRInstr(nil),block.Instrs...)
            // Preserve every operand SSA definition, signature, span,
            // and load use. Move just the earlier descriptor sample
            // after the original complete index helper. Such a copied
            // order is ordinary-typed but not the original source order.
            copy(block.Instrs[baseAt.row:indexAt.row],block.Instrs[baseAt.row+1:indexAt.row+1])
            block.Instrs[indexAt.row]=old[baseAt.row]
            check();block.Instrs=old
            if verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("restored exact base/index sequence")}
        })
        t.Run("copied-sibling",func(t *testing.T){
            changed:=i;changed.Inputs=append([]IRValueID(nil),i.Inputs...)
            changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
            f.Blocks[site.block].Instrs[site.index]=changed
            check();f.Blocks[site.block].Instrs[site.index]=i
            if verifyTypedIR(p)!=nil||s.revalidate()!=nil{t.Fatal("restored exact sibling source order")}
        })
        count++
    }
    if count!=1{t.Fatal("different actual shared sampled operation count",count)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual source-only existing slice descriptor/element emission",err)}
}

func TestTypedIRStockSampledScalarSliceIndexAdjacentSource(t *testing.T){
    for _,source:=range []string{
        `package main
import "strings"
var a=[]string{"a:b"}
func main(){println(len(strings.SplitN(a[0],":",2)))}
`,
        `package main
import "strings"
func main(){a:=[1]string{"a:b"};println(len(strings.SplitN(a[0],":",2)))}
`,
        `package main
import "strings"
func main(){m:=map[int]string{0:"a:b"};println(len(strings.SplitN(m[0],":",2)))}
`,
        `package main
import "strings"
func values()[]string{return []string{"a:b"}}
func main(){println(len(strings.SplitN(values()[0],":",2)))}
`,
    }{
        p:=typedIRStringIndexTestProgram(t,source)
        _,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil||s!=nil||!strings.Contains(err.Error(),"sampled argument source/order"){
            t.Fatal("unproved aggregate sample acquired direct local/formal slice authority",err)
        }
    }
}

// Source-only nil/out-of-range observations retain the ordinary
// generated slice-place load. No execution or general panic/failure
// parity is claimed by this source proof.
func TestTypedIRStockSampledScalarSliceIndexBoundsSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func at(a []string,i int)[]string{return strings.SplitN(a[i],":",2)}
func main(){var a []string;println(len(at(a,1)))}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary nil/bounds slice source",err)}
    s:=stock.stringIndex
    if len(s.sites)!=1||s.revalidate()!=nil{t.Fatal("different actual nil/bounds source roster")}
    site:=s.sites[0]
    f:=site.caller;i:=f.Blocks[site.block].Instrs[site.index]
    frame:=typedIRStockScalarProducerFrame(p,f,nil)
    load,_,ok:=frame.producer(f,i.Inputs[0],typedIRFormatFloatPoint{block:site.block,row:site.index})
    if !ok||load.Op!=IRLoad||len(load.Places)!=1||f.Places[load.Places[0]].Kind!=IRPlaceIndex{
        t.Fatal("different existing ordinary explicit bounds-checked indexed read")
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary bounds source emission",err)}
}

// Future normal native/Rust parity, independently source-first.
// The generic operand proof itself adds no runtime/allocator logic.
func TestTypedIRStockSampledScalarSliceIndexProductionParity(t *testing.T){
    const expected="1 1\na b:c 123\na b:c true 12345\n"
    typedIRNumericProductionParityExactHeapSourceFirst(t,"example.invalid/ordinary-sampled-slice-index-parity",
        func(*testing.T)string{return typedIRStockSampledScalarSliceIndexFixture},"",expected)
}
