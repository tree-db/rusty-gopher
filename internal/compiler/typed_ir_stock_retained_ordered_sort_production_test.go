package compiler

import (
    "bytes"
    "go/ast"
    "go/types"
    "testing"
)

// One complete ordinary program: two concrete generic formal transfers,
// local storage and repeated invocation, slice aliasing, raw Go string
// ordering and a nil slice. Neither source names nor fixture-specific
// callback patterns are used by the compiler.
const typedIRRetainedOrderedSortProgram = `package main
import order "sort"
func apply[T any](x []T, action func([]T)) { action(x) }
func main(){
 ints:=[]int{99,3,-1,3,88}
 alias:=ints; view:=ints[1:4]
 apply(view,order.Ints)
 labels:=[]string{"L","\xff","a","\x00","R"}
 others:=labels; words:=labels[1:4]
 apply(words,order.Strings)
 f:=order.Ints
 g:=order.Strings
 f(view);g(words)
 var absent []int
 f(absent)
 view[1]=17
 println(alias[0],alias[1],alias[2],alias[3],alias[4],len(view),cap(view))
 println(others[0],int(others[1][0]),int(others[2][0]),int(others[3][0]),others[4],len(words),cap(words))
 println(absent==nil,len(absent))
}
`
const typedIRRetainedOrderedSortOracle = "99 -1 17 3 88 3 4\nL 0 97 255 R 3 4\ntrue 0\n"

func TestTypedIRRetainedOrderedSortActualSource(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    for _,readable:=range []bool{false,true}{
        name:="default";if readable{name="readable"}
        t.Run(name,func(t *testing.T){
            p:=readableStraightActualSource(t,typedIRRetainedOrderedSortProgram)
            p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||stock.sortInts==nil||verifyTypedIR(p)!=nil{t.Fatal("actual retained ordered sort source",err)}
            owner:=stock.sortInts
            if len(owner.owners)!=1||len(owner.receipts)!=6||len(owner.sites)!=0||len(owner.operands)!=0||
                stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different actual retained ordered sort owner")}
            counts:=map[types.BasicKind]int{}
            copied:=0
            for f,refs:=range owner.references{
                for _,site:=range refs{
                    ref:=site.reference;origin,kind:=owner.operation(ref.origin)
                    if origin==nil||ref.caller!=f||!owner.owns(ref.source.Type,origin.Pkg())||!stock.iterStartup.dueFor(f.Package){t.Fatal("different actual retained source and startup owner")}
                    counts[kind]++
                    op:=f.Blocks[ref.block].Instrs[ref.index]
                    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q},op)
                    if err!=nil||!handled||!bytes.Contains([]byte(code),[]byte("crate::go_callable::Func::direct"))||!bytes.Contains([]byte(code),[]byte("_g_scalar_sort_values.sort_unstable()")){
                        t.Fatal("different actual generic callable carrier/kernel",code,err)}
                    altered:=typedIRMethodSiteCloneInstruction(op);altered.Instance=0
                    f.Blocks[ref.block].Instrs[ref.index]=altered
                    bad:=owner.revalidate(stock)
                    f.Blocks[ref.block].Instrs[ref.index]=op
                    if bad==nil||owner.revalidate(stock)!=nil{t.Fatal("copied retained function instance accepted or restore failed")}
                    copied++
                    // Lexical qualifier and selector are independently rejoined.
                    sel,ok:=ast.Unparen(ref.expression).(*ast.SelectorExpr)
                    if !ok||sel.Sel!=ref.use{t.Fatal("different actual retained source selector")}
                    old:=ref.source.Info.Uses[ref.use]
                    ref.source.Info.Uses[ref.use]=origin.Pkg().Scope().Lookup("Float64s")
                    bad=owner.revalidate(stock)
                    ref.source.Info.Uses[ref.use]=old
                    if bad==nil||owner.revalidate(stock)!=nil{t.Fatal("copied retained lexical source accepted or restore failed")}
                    copied++
                }
                if len(refs)==0{t.Fatal("missing actual reference roster")}
                owner.references[f]=refs[:len(refs)-1]
                bad:=owner.revalidate(stock)
                owner.references[f]=refs
                if bad==nil||owner.revalidate(stock)!=nil{t.Fatal("missing retained formation census accepted or restore failed")}
                copied++
            }
            if counts[types.Int]!=2||counts[types.String]!=2||len(counts)!=2||copied!=9{t.Fatal("different retained ordered sort observation census",counts,copied)}
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual retained ordered sort source emission",err)}
            t.Logf("EXACT_RETAINED_ORDERED_SORT_SOURCE readable=%t ints=2 strings=2 copied=9",readable)
        })
    }
}
func TestTypedIRRetainedOrderedSortProfileRefusals(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    for _,r:=range []struct{name,raw string}{
        {"deferred",`package main
import "sort"
func main(){a:=[]int{3,1};f:=sort.Ints;defer f(a)}
`},
        {"worker",`package main
import "sort"
func main(){a:=[]int{3,1};f:=sort.Ints;go f(a)}
`},
        {"unowned-kernel",`package main
import "sort"
func main(){a:=[]float64{3,1};f:=sort.Float64sAreSorted;println(f(a))}
`},
    }{t.Run(r.name,func(t *testing.T){
        p:=readableStraightActualSource(t,r.raw)
        _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err==nil||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("unproved new retained ordered sort profile",err)}
    })}
}
func TestTypedIRRetainedOrderedSortOrdinaryProductionParity(t *testing.T){
    typedIRSortStringsRequiredProfile(t)
    typedIRSortStringsLinkedProfile(t)
    module:="example.test/retained-ordered-sort"
    typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
        layout:"readable",
        source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":typedIRRetainedOrderedSortProgram},
        aliases:map[string]string{module:"retained_ordered_sort"},packages:map[string]string{"main.go":module},
        expectedStderr:typedIRRetainedOrderedSortOracle,expectedExit:0,canonicalStockIterStartup:true,
        verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
            t.Helper()
            for _,dir:=range []string{plain,readable}{
                raw:=readFile(dir,"src/go/main.rs")
                if bytes.Count(raw,[]byte("_g_scalar_sort_values.sort_unstable()"))!=4||
                    bytes.Count(raw,[]byte("crate::go_callable::Func::direct"))!=4{
                    t.Fatal("different ordinary retained ordered sort function value/kernel roster",dir)
                }
            }
        },
    })
}
