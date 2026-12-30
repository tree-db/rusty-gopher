package compiler

import (
    "go/ast"
    "strings"
    "testing"
)

const typedIRRecursiveCallableNeutralSource=`package main
type F func(string) F
type L func(string) R
type R func(string) L
type Plain func(int) int
var log string
func first(s string) F { log+="f("+s+")"; return F(first) }
func other(s string) F { log+="o("+s+")"; return F(other) }
func left(s string) R { log+="l("+s+")"; return R(right) }
func right(s string) L { log+="r("+s+")"; return L(left) }
func argument(s string)string { log+="a("+s+")"; return s }
func ordinary(x int)int{return x+1}
func take(n int) F{return F(first)}
func main(){
    var zero F
    f:=F(first)
    g:=F(other)
    var raw func(string)F=f
    f=F(raw)
    f(argument("1"))(argument("2"))
    g("3")
    L(left)("4")("5")("6")
    take(0)("7")
    var plain Plain=ordinary
    println(zero==nil,f!=nil,plain(9),log)
}
`
const typedIRRecursiveCallableExpected="true true 10 a(1)f(1)a(2)f(2)o(3)l(4)r(5)l(6)f(7)\n"

func TestTypedIRRecursiveNamedCallableSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRRecursiveCallableNeutralSource)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings
    plan,err:=prepareTypedIRRecursiveCallables(p,b)
    if err!=nil||plan==nil||len(plan.members)!=3{t.Fatal("actual recursive callable SCC",err)}
    e:=irRustEmitter{p:p,recursiveCallables:plan}
    module,err:=e.recursiveCallableModule()
    if err!=nil||strings.Count(module,"pub struct RecursiveCallable_")!=3||strings.Count(module,"impl Clone for RecursiveCallable_")!=3{t.Fatal("actual nominal callable module",module,err)}
    for id,m:=range plan.members{
        x,err:=e.rustType(id)
        if err!=nil||x!=e.recursiveCallableCarrier(id){t.Fatal("different actual nominal callable shell",m.named,err)}
        y,err:=e.rustType(m.signature)
        if err!=nil||!strings.Contains(y,"crate::go_callable::Func<"){t.Fatal("unproved finite underlying callable signature",y,err)}
    }
    // This related anonymous signature is not an SCC member's
    // underlying row. Preserve its checked Go signature, but corrupt
    // one physical parameter ID. The nominal plan must reject the
    // mismatch independently of ordinary IR verification.
    var anon,wrong IRTypeID
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="take"{anon=fn.Signature}}
    for _,row:=range p.Types{if row.Kind==IRTypeBasic&&row.Go!=nil&&row.Go.String()=="string"{wrong=row.ID;break}}
    if anon==0||wrong==0||p.Types[anon].Kind!=IRTypeSignature||len(p.Types[anon].Params)!=1||p.Types[anon].Params[0]==wrong||!plan.signature(anon){t.Fatal("missing actual anonymous signature control")}
    original:=p.Types[anon]
    copied:=original;copied.Params=append([]IRTypeID(nil),original.Params...);copied.Params[0]=wrong;p.Types[anon]=copied
    bad:=plan.signature(anon);_,badPrepare:=prepareTypedIRRecursiveCallables(p,b)
    p.Types[anon]=original
    if bad||badPrepare==nil||!plan.signature(anon){t.Fatal("copied anonymous checker/IR ABI contradiction admitted",bad,badPrepare)}
    // Initial qualification is deliberately default-only. Readable
    // modules and readable locals each need their own verified route.
    p.Compiler.typedIRReadableModules=true;_,badModules:=prepareTypedIRRecursiveCallables(p,b);p.Compiler.typedIRReadableModules=false
    p.Compiler.typedIRReadableLocals=true;_,badLocals:=prepareTypedIRRecursiveCallables(p,b);p.Compiler.typedIRReadableLocals=false
    if badModules==nil||badLocals==nil{t.Fatal("unproved readable recursive callable profile admitted")}
    var first,other *IRInstr
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{_ = block
        for j:=range f.Blocks[block.ID].Instrs{
            i:=&f.Blocks[block.ID].Instrs[j]
            if i.Op!=IRFuncRef||i.Symbol==0||f.Decl==nil||f.Decl.Name.Name!="main"{continue}
            switch p.Symbols[i.Symbol].Name{case "first":first=i;case "other":other=i}
        }
    }}
    if first==nil||other==nil||first.Symbol==other.Symbol{t.Fatal("missing actual distinct checked formation")}
    old:=*first;copyInstr:=typedIRRecoverCopiedInstruction(old);copyInstr.Symbol=other.Symbol;copyInstr.Instance=other.Instance;*first=copyInstr
    ordinary:=verifyTypedIR(p);_,reject:=prepareTypedIRRecursiveCallables(p,b)
    *first=old
    if ordinary!=nil||reject==nil||verifyTypedIR(p)!=nil{t.Fatal("copied same-signature function target not refused",ordinary,reject)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual recursive named callable emission",err)}
}

func TestTypedIRRecursiveNamedCallableAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,tc:=range []struct{name,source string}{
        {"aggregate",`package main
type F func()F
func f()F{return F(f)}
func main(){var x []F; x=append(x,F(f));println(x[0]!=nil)}
`},
        {"interface",`package main
type F func()F
func f()F{return F(f)}
func main(){var x any=F(f);println(x!=nil)}
`},
        {"captured",`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);g:=func()F{return x};println(g()!=nil)}
`},
        {"defer",`package main
type F func()F
func f()F{return F(f)}
func main(){x:=F(f);defer x()}
`},
    }{
        t.Run(tc.name,func(t *testing.T){
            p:=readableStraightActualSource(t,tc.source)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil{t.Fatal("adjacent unsupported recursive callable admitted")}
        })
    }
}
func TestTypedIRRecursiveNamedCallableProductionParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-recursive-callable",func(*testing.T)string{return typedIRRecursiveCallableNeutralSource},"",typedIRRecursiveCallableExpected)
}

func TestTypedIRRecursiveNamedCallableValueSpecSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
type F func(string) F
func first(s string) F { return F(first) }
func second(s string) F { return F(second) }
func main(){
    f,g:=F(first),F(second)
    var x,y func(string) F=f,g
    println(x!=nil,y!=nil)
}
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    plan,err:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    if err!=nil||plan==nil{t.Fatal("actual implicit ValueSpec proof",err)}
    var main *IRFunction
    for _,fn:=range p.Functions{if fn.Decl!=nil&&fn.Decl.Name.Name=="main"{main=fn}}
    if main==nil{t.Fatal("missing physical main")}
    var spec *ast.ValueSpec
    ast.Inspect(main.Body,func(n ast.Node)bool{
        if v,ok:=n.(*ast.ValueSpec);ok&&len(v.Names)==2&&v.Names[0].Name=="x"&&v.Names[1].Name=="y"{spec=v}
        return true
    })
    if spec==nil{t.Fatal("missing actual two-name declaration")}
    var converts,stores []*IRInstr
    span:=p.SpanNode(spec)
    for _,block:=range main.Blocks[1:]{for j:=range main.Blocks[block.ID].Instrs{
        i:=&main.Blocks[block.ID].Instrs[j]
        if i.Span!=span{continue}
        if i.Op==IRConvert{converts=append(converts,i)}
        if i.Op==IRStore{stores=append(stores,i)}
    }}
    if len(converts)!=2||len(stores)!=2||converts[0].Inputs[0]==converts[1].Inputs[0]||
        converts[0].Type!=converts[1].Type||!plan.convert(main,*converts[0])||!plan.convert(main,*converts[1])||
        stores[0].Inputs[0]!=converts[0].Results[0]||stores[1].Inputs[0]!=converts[1].Results[0]||
        stores[0].Places[0]==stores[1].Places[0]{t.Fatal("different actual two-ordinal source/physical roster")}
    old:=*converts[1];copyOp:=typedIRRecoverCopiedInstruction(old);copyOp.Inputs[0]=converts[0].Inputs[0];*converts[1]=copyOp
    ordinary:=verifyTypedIR(p);bad:=plan.convert(main,*converts[1]);_,refuse:=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    *converts[1]=old
    if ordinary!=nil||bad||refuse==nil||!plan.convert(main,*converts[1])||verifyTypedIR(p)!=nil{t.Fatal("copied earlier same-type ValueSpec sample not refused",ordinary,bad,refuse)}
    old=*stores[1];copyOp=typedIRRecoverCopiedInstruction(old);copyOp.Places[0]=stores[0].Places[0];*stores[1]=copyOp
    ordinary=verifyTypedIR(p);bad=plan.convert(main,*converts[1]);_,refuse=prepareTypedIRRecursiveCallables(p,q.familyBindings)
    *stores[1]=old
    if ordinary!=nil||bad||refuse==nil||!plan.convert(main,*converts[1])||verifyTypedIR(p)!=nil{t.Fatal("copied same-type ValueSpec destination ordinal not refused",ordinary,bad,refuse)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual two-name ValueSpec source emission",err)}
}
