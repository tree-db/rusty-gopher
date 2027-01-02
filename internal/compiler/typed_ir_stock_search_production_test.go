package compiler

import (
 "bytes"
 "testing"
)

// The same actual program runs as native Go and as generated Rust.
// Observe callback count, order, state changes, slice field/descriptor
// reads, negative/zero length, and the ordinary returned index.
const typedIRStockSearchParityProgram = `package main

import "sort"

var trace int
var count int

func named(i int) bool {
    trace = trace*10+i
    count++
    return i >= 4
}

type series struct { values []int }

func (s *series) lower(x int) (int,int,int) {
    steps := 0
    seen := 0
    k := sort.Search(len(s.values), func(i int) bool {
        steps++
        seen = seen*10+i
        return s.values[i] >= x
    })
    return k,steps,seen
}

func main() {
    k := sort.Search(9,named)
    println(k,count,trace)
    println(sort.Search(0,named),sort.Search(-1,named),count,trace)

    n := 7
    step := 0
    seq := 0
    // Intentionally nonmonotone and stateful: compare actual callback
    // order rather than assuming a mathematical insertion search.
    p := sort.Search(n,func(i int) bool {
        step++
        seq=seq*10+i
        return step%2==0
    })
    println(p,step,seq)

    s := series{values:[]int{1,1,5,7,7,9}}
    a,b,c:=s.lower(7)
    println(a,b,c)
    a,b,c=s.lower(100)
    println(a,b,c)
    a,b,c=s.lower(-1)
    println(a,b,c)

    values:=[]int{1,3,8,9}
    hits:=0
    ix:=sort.Search(len(values),func(i int)bool{
        hits++
        return values[i]>=8
    })
    println(ix,hits)
}
`

func TestTypedIRStockSearchActualSource(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 for _,readable:=range []bool{false,true}{
  name:="default";if readable{name="readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,typedIRStockSearchParityProgram)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.sortInts==nil||verifyTypedIR(p)!=nil{t.Fatal("actual Search source",err)}
   owner:=stock.sortInts
   if owner.searchOrigin==nil||len(owner.owners)!=1||len(owner.receipts)!=6||stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different actual Search owner")}
   direct,named,literal,length,copied:=0,0,0,0,0
   for f,sites:=range owner.searchSites{for _,site:=range sites{
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q,block:site.call.block,instructionIndex:site.call.index},site.call.instruction)
    if err!=nil||!handled||!bytes.Contains([]byte(code),[]byte("_g_search_pred.call_or"))||!bytes.Contains([]byte(code),[]byte("wrapping_add")){t.Fatal("different actual Search callback loop",code,err)}
    direct++
    if site.literal==nil{named++}else{literal++}
    if site.sourceLen!=nil{
     length++
     op,at,ok:=typedIRStockSearchProducer(f,site.n)
     if !ok||op.Op!=IRLen||op.Symbol==0||op.Symbol==site.call.instruction.Symbol{t.Fatal("different actual sampled builtin length")}
     // Two wrong physical symbols on each genuine original length.
     // Keep the actual AST, checked builtin, producer and operands.
     for _,bad:=range []IRSymbolID{0,site.call.instruction.Symbol}{
      f.Blocks[at.block].Instrs[at.index].Symbol=bad
      if _,err:=typedIRStockSearchSite(stock.bindings,f,site.call.block,site.call.index,owner.searchOrigin);err==nil{t.Fatal("different physical builtin symbol granted Search")}
      f.Blocks[at.block].Instrs[at.index]=op
      now,err:=typedIRStockSearchSite(stock.bindings,f,site.call.block,site.call.index,owner.searchOrigin)
      if err!=nil||!site.same(now){t.Fatal("restored actual sampled builtin lost Search",err)}
      copied++
     }
    }
   }}
   if direct!=6||named!=3||literal!=3||length!=2||copied!=4{t.Fatal("different actual original Search roster",direct,named,literal,length,copied)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual Search source emission",err)}
   t.Logf("EXACT_STOCK_SEARCH_SOURCE readable=%t direct=%d named=%d literal=%d length=%d copied=%d",readable,direct,named,literal,length,copied)
  })
 }
}
func TestTypedIRStockSearchOrdinaryProductionParity(t *testing.T){
 typedIRNumericProductionParity(t,"example.invalid/ordinary-stock-search",typedIRStockSearchParityProgram,7)
}
