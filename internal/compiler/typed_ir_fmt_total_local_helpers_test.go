package compiler

import (
    "bytes"
    "go/types"
    "strings"
    "testing"
)

// Two independently selected value methods share one actual scalar
// formatting helper. Both pass distinct sampled arguments through a
// second checked local helper. No language panic catcher is needed.
const typedIRFmtTotalHelperFreshSource = `package main
import "fmt"
type Code int
func(c Code) String() string {return outer(int(c),int(c)+1)}
type Badge int
func(b Badge) String() string {return alternate(int(b),int(b)+1)}
func outer(a,b int)string{return "tag:"+inner(a*10+b)}
func alternate(a,b int)string{return "alt:"+inner(a+b)}
func inner(n int)string{return fmt.Sprintf("%d",n)}
func main(){
 fmt.Printf("%v|%v|%v|%v|tail:%d\n",Code(2),Code(-2),Badge(4),Badge(-4),17)
 fmt.Println(Code(0),Badge(0))
}
`

func TestTypedIRFmtTotalLocalHelpersFreshNativeParity(t *testing.T){
    const want="tag:23|tag:-21|alt:9|alt:-7|tail:17\ntag:1 alt:1\n"
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-total-helper-fresh",func(*testing.T)string{return typedIRFmtTotalHelperFreshSource},want,"")
}
func TestTypedIRFmtTotalLocalHelpersExactSourceAndPhysical(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRFmtTotalHelperFreshSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
        t.Fatal("actual checked acyclic scalar helper callback source",err)
    }
    if len(q.fmtRecoveryCandidates)!=2{t.Fatal("different exact provisional total callback roster")}
    marker,err:=prepareTypedIRFmtRecovery(p,q)
    if err!=nil||marker!=nil||!q.fmtRecoverySealed{t.Fatal("total helper callback unexpectedly needed marker transaction",err)}
    var root *IRFunction
    var source *typedIRFmtTotalSourcePlan
    for key,candidate:=range q.fmtRecoveryCandidates{
        if !candidate.total||candidate.method==nil{t.Fatal("missing independent total callback source candidate")}
        decl,pkg,ok:=typedIRFmtRecoveryDecl(p,candidate.dynamic,candidate.method)
        actual:=p.Function(q.methodSymbols[candidate.method.Selection])
        proof:=typedIRFmtTotalSource(decl,pkg)
        if !ok||candidate.decl!=decl||proof==nil||len(proof.bodies)!=3||!typedIRFmtTotalPhysical(p,q,actual,proof)||
            key.dynamic!=candidate.dynamic.ID||key.method!=candidate.method.ID{
            t.Fatal("different actual exact total callback/three-declaration closure")
        }
        if strings.HasSuffix(candidate.dynamic.Go.String(),".Code"){root=actual;source=proof}
    }
    if root==nil||source==nil{t.Fatal("missing actual Code total callback")}
    var outer,alternate *IRFunction
    for _,f:=range p.Functions{
        if f.Symbol==0||int(f.Symbol)>=len(p.Symbols){continue}
        obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
        if obj==nil||obj.Pkg()!=source.pkg.Type{continue}
        switch obj.Name(){case "outer":outer=f;case "alternate":alternate=f}
    }
    if outer==nil||alternate==nil||outer==alternate||outer.Signature!=alternate.Signature{
        t.Fatal("missing actual same-signature helper retarget controls")
    }
    count:=0
    for j,op:=range root.Blocks[root.Entry].Instrs{
        if op.Op!=IRCall||op.Symbol!=outer.Symbol{continue}
        count++
        if len(op.Inputs)!=2||op.Instance!=outer.Instance||op.Type!=outer.Signature{t.Fatal("different actual direct helper call source")}
        copied:=typedIRRecoverCopiedInstruction(op);copied.Symbol=alternate.Symbol;copied.Instance=alternate.Instance
        root.Blocks[root.Entry].Instrs[j]=copied
        ordinary:=verifyTypedIR(p);admitted:=typedIRFmtTotalPhysical(p,q,root,source)
        root.Blocks[root.Entry].Instrs[j]=op
        if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!typedIRFmtTotalPhysical(p,q,root,source){
            t.Fatal("copied same-signature direct helper retarget accepted",ordinary)
        }
        copied=typedIRRecoverCopiedInstruction(op);copied.Inputs=[]IRValueID{op.Inputs[1],op.Inputs[0]}
        root.Blocks[root.Entry].Instrs[j]=copied
        ordinary=verifyTypedIR(p);admitted=typedIRFmtTotalPhysical(p,q,root,source)
        root.Blocks[root.Entry].Instrs[j]=op
        if ordinary!=nil||admitted||verifyTypedIR(p)!=nil||!typedIRFmtTotalPhysical(p,q,root,source){
            t.Fatal("copied same-type sampled helper argument retarget accepted",ordinary)
        }
    }
    if count!=1{t.Fatal("different actual root helper invocation census")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual total helper ordinary source emission",err)}
    for path,raw:=range p.Compiler.files{
        if strings.HasSuffix(path,"/go_recover.rs")||strings.HasSuffix(path,".rs")&&
            (bytes.Contains(raw,[]byte(".fmt_catcher("))||bytes.Contains(raw,[]byte(".fmt_pointer_catcher("))){
            t.Fatal("proved total callback obtained an unwind catcher or recovery module",path)
        }
    }
    // A real local helper trap or recursion must not borrow a total
    // effect receipt merely because the calling method returns string.
    for _,adjacent:=range []string{
        strings.Replace(typedIRFmtTotalHelperFreshSource,"inner(a*10+b)","inner(a/(b+1))",1),
        strings.Replace(typedIRFmtTotalHelperFreshSource,"return fmt.Sprintf(\"%d\",n)","return inner(n)",1),
    }{
        actual:=readableStraightActualSource(t,adjacent)
        q,_,err:=typedIRErrorsJoinPrepareOrdinary(actual)
        if err==nil&&q!=nil{err=emitTypedIR(actual,q)}
        if err==nil{t.Fatal("adjacent trapping/recursive local helper obtained total callback authority")}
    }
}
