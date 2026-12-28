package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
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


// Two genuinely different ordinary combinations. The total-only path
// can compose with an independently proved visible aggregate callback,
// while a mixed command keeps its exact marker containment and catcher.
const typedIRFmtIndependentTotalAggregateSource=`package main
import "fmt"
type Note int
func(n Note) String()string{return noteText(int(n))}
func noteText(n int)string{return "total:"+noteDigits(n)}
func noteDigits(n int)string{return fmt.Sprintf("%d",n)}
type Child int
func(c Child) String()string{return "child"}
type Frame struct{ Visible Child }
func main(){fmt.Printf("%v|%v|tail:%d\n",Note(7),Frame{Visible:3},19)}
`
const typedIRFmtTotalMixedMarkerSource=`package main
import "fmt"
type Stamp int
func(s Stamp) String()string{return stampText(int(s))}
func stampText(n int)string{return "stamp:"+stampDigits(n+1)}
func stampDigits(n int)string{return fmt.Sprintf("%d",n)}
type Signal int
func(s Signal) String()string{if s==0{panic("signal")};return "clear"}
func main(){fmt.Printf("mix=%v|%v|tail:%d\n",Stamp(4),Signal(0),12)}
`
func TestTypedIRFmtTotalAndIndependentMarkerCombinationsFreshNative(t *testing.T){
    for _,row:=range []struct{name,source,want string}{
        {"nested-aggregate",typedIRFmtIndependentTotalAggregateSource,"total:7|{child}|tail:19\n"},
        {"mixed-marker",typedIRFmtTotalMixedMarkerSource,"mix=stamp:5|%!v(PANIC=String method: signal)|tail:12\n"},
    }{
        t.Run(row.name,func(t *testing.T){
            typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-total-"+row.name,func(*testing.T)string{return row.source},row.want,"")
        })
    }
}
func TestTypedIRFmtTotalAndIndependentMarkerCombinationsSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,source string;mixed bool}{
        {"nested-aggregate",typedIRFmtIndependentTotalAggregateSource,false},
        {"mixed-marker",typedIRFmtTotalMixedMarkerSource,true},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual independently checked fmt combination",err)}
            marker,err:=prepareTypedIRFmtRecovery(p,q)
            if err!=nil||!q.fmtRecoverySealed{t.Fatal("actual final combined total/marker effect plan",err)}
            emitter:=irRustEmitter{p:p,interfaces:q}
            var markerSymbol,totalSymbol string
            if row.mixed{
                if marker==nil||len(marker.methods)!=1||len(marker.totals)!=1||len(marker.traps)!=1||
                    len(q.fmtRecoveryCandidates)!=2||len(q.fmtNestedMethods)!=0||len(q.fmtNestedRoots)!=0{t.Fatal("different actual mixed fmt effect roster")}
                for key,sym:=range marker.methods{
                    if q.fmtRecoveryCandidates[key].total||!strings.HasSuffix(q.fmtRecoveryCandidates[key].dynamic.Go.String(),".Signal"){t.Fatal("different actual marker-only selected method")}
                    markerSymbol=emitter.symbol(sym)
                }
                for key,sym:=range marker.totals{
                    if !q.fmtRecoveryCandidates[key].total||!strings.HasSuffix(q.fmtRecoveryCandidates[key].dynamic.Go.String(),".Stamp"){t.Fatal("different actual independent total selected method")}
                    totalSymbol=emitter.symbol(sym)
                }
                if markerSymbol==totalSymbol||markerSymbol==""||totalSymbol==""{t.Fatal("different actual distinct combined adapter symbols")}
            }else{
                if marker!=nil||len(q.fmtRecoveryCandidates)!=1||len(q.fmtNestedMethods)!=1||len(q.fmtNestedRoots)!=1{
                    t.Fatal("independent total-only and nested aggregate composition borrowed marker authority")
                }
                for _,c:=range q.fmtRecoveryCandidates{if !c.total{t.Fatal("unexpected marker candidate in independent total aggregate")}}
            }
            if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checked combined fmt emission",err)}
            catches:=0
            for path,raw:=range p.Compiler.files{
                if !row.mixed&&strings.HasSuffix(path,"/go_recover.rs"){t.Fatal("total-only combination emitted marker runtime")}
                if !strings.HasSuffix(path,".rs"){continue}
                for _,line:=range strings.Split(string(raw),"\n"){
                    if !strings.Contains(line,".fmt_catcher(")&&!strings.Contains(line,".fmt_pointer_catcher("){continue}
                    catches++
                    if !row.mixed||!strings.Contains(line,".fmt_catcher(")||!strings.Contains(line,markerSymbol+"(")||
                        strings.Contains(line,totalSymbol+"("){t.Fatal("different exact per-method catcher scope",path)}
                }
            }
            if catches!=map[bool]int{false:0,true:1}[row.mixed]{t.Fatal("different exact combined emitted catcher count",catches)}
        })
    }
}


// Expression nesting does not consume local helper-call depth.
const typedIRFmtTotalDeepExpressionSource=`package main
import "fmt"
type Deep int
func(d Deep) String()string{return deepText(int(d))+"a"+"b"+"c"+"d"+"e"+"f"+"g"+"h"+"i"+"j"+"k"+"l"+"m"+"n"}
func deepText(n int)string{return fmt.Sprintf("%d",n)}
func main(){fmt.Printf("%v\n",Deep(7))}
`
func TestTypedIRFmtTotalSeparateDepthFreshParity(t *testing.T){
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/implicit-fmt-total-separate-depth",func(*testing.T)string{return typedIRFmtTotalDeepExpressionSource},"7abcdefghijklmn\n","")
}
func typedIRFmtTotalSharedDepthSource(hops int,shortFirst bool)string{
    var b strings.Builder
    b.WriteString("package main\nimport \"fmt\"\ntype Chain int\n")
    order:="shared(int(c))+hop1(int(c))"
    if !shortFirst{order="hop1(int(c))+shared(int(c))"}
    fmt.Fprintf(&b,"func(c Chain) String()string{return %s}\n",order)
    b.WriteString("func shared(n int)string{return tail(n)}\nfunc tail(n int)string{return fmt.Sprintf(\"%d\",n)}\n")
    for j:=1;j<=hops;j++{
        next:="shared"
        if j<hops{next=fmt.Sprintf("hop%d",j+1)}
        fmt.Fprintf(&b,"func hop%d(n int)string{return %s(n)}\n",j,next)
    }
    b.WriteString("func main(){fmt.Printf(\"%v\\n\",Chain(7))}\n")
    return b.String()
}
func TestTypedIRFmtTotalSeparateExpressionAndLongestHelperBounds(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,row:=range []struct{name,source string;longest,bodies int;accept bool}{
        {"deep-expression",typedIRFmtTotalDeepExpressionSource,1,2,true},
        {"shared-short-first-boundary",typedIRFmtTotalSharedDepthSource(10,true),12,13,true},
        {"shared-long-first-boundary",typedIRFmtTotalSharedDepthSource(10,false),12,13,true},
        {"shared-short-first-over",typedIRFmtTotalSharedDepthSource(11,true),13,14,false},
        {"shared-long-first-over",typedIRFmtTotalSharedDepthSource(11,false),13,14,false},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            var decl *ast.FuncDecl
            pkg:=p.SourcePackage(1)
            if pkg==nil||pkg.Info==nil{t.Fatal("missing actual checked source")}
            for _,file:=range pkg.Files{for _,node:=range file.Decls{
                d,ok:=node.(*ast.FuncDecl);if ok&&d.Recv!=nil&&d.Name.Name=="String"{
                    if decl!=nil{t.Fatal("duplicate source callback")}
                    decl=d
                }
            }}
            if decl==nil{t.Fatal("missing actual checked callback")}
            // Directly inspect actual source graph independent of the
            // public eligibility decision to distinguish the depth bound
            // from a different syntax or physical admission refusal.
            tree:=typedIRFmtTotalSourceTree(decl,pkg)
            if tree==nil||len(tree.bodies)!=row.bodies{t.Fatal("different actual checked total callback source tree")}
            depth,within:=tree.longestCallPath()
            if depth!=row.longest||within!=row.accept{t.Fatal("different actual independent longest helper bound",depth,within)}
            proof:=typedIRFmtTotalSource(decl,pkg)
            if row.accept{
                if proof==nil||len(proof.bodies)!=row.bodies{t.Fatal("different exact admitted total callback body count")}
                q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual depth-bounded ordinary source",err)}
                marker,err:=prepareTypedIRFmtRecovery(p,q)
                if err!=nil||marker!=nil||!q.fmtRecoverySealed{t.Fatal("depth-bounded total borrowed marker authority",err)}
                if row.name=="shared-short-first-boundary"{
                    // A self-consistent shorter source graph cannot
                    // substitute a different actual checked callee.
                    var shared,tail,hop *types.Func
                    for fn:=range proof.bodies{switch fn.Name(){case "shared":shared=fn;case "tail":tail=fn;case "hop10":hop=fn}}
                    if shared==nil||tail==nil||hop==nil||len(proof.edges[hop])!=1||!proof.edges[hop][shared]||proof.edges[hop][tail]{t.Fatal("missing distinct actual helper DAG edge")}
                    var root *IRFunction
                    for _,c:=range q.fmtRecoveryCandidates{if c.decl==decl{root=p.Function(q.methodSymbols[c.method.Selection])}}
                    if root==nil||!typedIRFmtTotalPhysical(p,q,root,proof){t.Fatal("missing exact admitted physical helper DAG")}
                    delete(proof.edges[hop],shared);proof.edges[hop][tail]=true
                    shortened,valid:=proof.longestCallPath()
                    admitted:=typedIRFmtTotalPhysical(p,q,root,proof)
                    delete(proof.edges[hop],tail);proof.edges[hop][shared]=true
                    if shortened!=11||!valid||admitted||verifyTypedIR(p)!=nil||!typedIRFmtTotalPhysical(p,q,root,proof){
                        t.Fatal("copied shortened DAG borrowed actual physical helper authority",shortened,valid,admitted)
                    }
                }
                if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual separately bounded ordinary emission",err)}
            }else{
                if proof!=nil{t.Fatal("long shared-helper suffix bypassed whole DAG bound",row.longest)}
                q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
                if err==nil&&q!=nil{err=emitTypedIR(p,q)}
                if err==nil{t.Fatal("over-bound shared helper source acquired total callback authority")}
            }
        })
    }
}
