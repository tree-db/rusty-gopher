package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "testing"
)

// Exact source bytes of the separately failed fresh runtime witness.
// This diagnostic does not build or execute Go or Rust applications.
const typedIRForwardedSprintFailedSource = `package main
import "fmt"
var history string
var trace int
func mark(n int)int{trace=trace*10+n;return n}
func collect(v ...any){history+="["+fmt.Sprint(v...)+"]"}
func work(){
    for k:=1;k<=2;k++{defer collect(mark(k),mark(k+2))}
    collect("direct",9)
    defer collect()
    history+="<body>"
}
func main(){
    work()
    if history!="[direct9]<body>[][2 4][1 3]"||trace!=1324{
        println("unexpected deferred observations")
        println(history,trace)
    }
    println(history,trace)
}
`

func TestTypedIRForwardedSprintFreshSourceDiagnostic(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    dir:=t.TempDir()
    for name,data:=range map[string]string{"go.mod":"module example.invalid/ordinary-forwarded-sprint-fresh\n\ngo 1.23\n","main.go":typedIRForwardedSprintFailedSource}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
    }
    p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual checked source",e)}
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil{t.Fatal("actual source graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual lowered graph",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual generic IR",e)}
    q:=newTypedIRInterfacePlanner(p);q.familyBindings=b
    var f *IRFunction;var site IRInstr
    for _,owner:=range p.Functions{for _,block:=range owner.Blocks{for _,op:=range block.Instrs{
        if op.Op==IRCall&&op.Ellipsis&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].External{
            if f!=nil{t.Fatal("different actual external spread call roster")};f,site=owner,op
        }
    }}}
    if f==nil{t.Fatal("missing actual forwarded external call")}
    plan,e:=q.standardInterfaceCall(site.Symbol)
    if e!=nil||plan==nil{t.Fatal("actual external call plan",e)}
    phase:=newTypedIRDirectSprintPhase(q)
    t.Logf("actual canonical spread site=%+v source direct=%t explicit=%t",site.Span,q.directSprintSite(f,site),q.directSprintSiteWithPhaseMode(f,site,phase,true))
    x:=newTypedIRForwardedSprintIndex(phase)
    if x==nil{t.Fatal("actual whole forwarding index refused before formal")}
    slot,formal,source,inst,ok:=typedIRForwardedSprintFormal(q,f)
    t.Logf("actual helper frame=%d slot=%d formal=%v instance=%v formalOK=%t",f.Symbol,slot,formal,f.Instance,ok)
    if ok{
        expr,owner,_,lookup:=phase.sourceLookup(q,f,site.Span,func(e ast.Expr)bool{c,ok:=e.(*ast.CallExpr);return ok&&c.Ellipsis.IsValid()&&len(c.Args)==1})
        t.Logf("actual forwarded call source lookup=%t sameOwner=%t",lookup,owner==source)
        if lookup{
            arg,_:=ast.Unparen(expr.(*ast.CallExpr).Args[0]).(*ast.Ident)
            src:=x.source(source)
            t.Logf("actual formal source uses=%d same=%t physical formal load=%t",len(src.variables[formal]),source.Info.Uses[arg]==formal,x.formalLoad(q,f,slot,arg,site))
            callers:=src.functions[inst.Origin]
            if callers==nil{t.Log("actual caller source roster absent")}else{t.Logf("actual source callers=%d invalid=%t",len(callers.calls),callers.invalid)}
        }
        positions:=map[typedIRForwardedSprintPosition]bool{}
        for _,pos:=range x.symbols[f.Symbol]{positions[pos]=true}
        for _,pos:=range x.instances[f.Instance]{positions[pos]=true}
        expected:=x.expected[inst.Origin]
        t.Logf("actual physical callers=%d, actual checked frame source sites=%d",len(positions),len(expected))
        var ordered []typedIRForwardedSprintPosition
        for pos:=range positions{ordered=append(ordered,pos)}
        sort.Slice(ordered,func(i,j int)bool{a,b:=ordered[i],ordered[j];if a.f.Symbol!=b.f.Symbol{return a.f.Symbol<b.f.Symbol};if a.block!=b.block{return a.block<b.block};return a.index<b.index})
        for _,pos:=range ordered{
            op,physical:=x.instruction(pos)
            t.Logf("actual caller frame=%d block=%d instruction=%d physical=%t op=%v span=%+v inputs=%v",pos.f.Symbol,pos.block,pos.index,physical,op.Op,op.Span,op.Inputs)
            if !physical||len(op.Inputs)!=1{continue}
            expr,callerSource,_,sourceOK:=phase.sourceLookup(q,pos.f,op.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
            if !sourceOK{t.Log("actual caller source lookup failed");continue}
            call:=expr.(*ast.CallExpr)
            ref,refOK:=b.Graph.Resolve(pos.f.Instance,call.Fun)
            t.Logf("actual source caller known=%d args=%d spread=%t checked direct ref=%t target=%d",expected[typedIRForwardedSprintSourceSite{pos.f,call}],len(call.Args),call.Ellipsis.IsValid(),refOK,ref.Instance)
            fr:=x.frame(pos.f)
            if fr==nil{t.Log("actual caller frame absent");continue}
            packPos:=fr.definitions[op.Inputs[0]];pack,packOK:=x.instruction(packPos)
            t.Logf("actual pack=%t op=%v physical=%d/%d values=%d uses=%d",packOK,pack.Op,packPos.block,packPos.index,len(pack.Inputs),fr.uses[op.Inputs[0]])
            proof,domainErr:=phase.domain(q,pos.f,plan)
            if domainErr!=nil{t.Logf("actual fmt domain error %v",domainErr)}else{t.Logf("actual private pack proof %v",proof.directSprintPack(op))}
            if !packOK{continue}
            for j,v:=range pack.Inputs{
                boxPos:=fr.definitions[v];box,boxOK:=x.instruction(boxPos)
                if !boxOK||len(box.Inputs)!=1||j>=len(call.Args){t.Logf("actual box %d shape %t",j,boxOK);continue}
                arg:=ast.Unparen(call.Args[j]);typ:=callerSource.Info.TypeOf(arg)
                scalarPos:=fr.definitions[box.Inputs[0]];scalar,scalarOK:=x.instruction(scalarPos)
                sameType:=typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,pos.f,box.Inputs[0]),types.Default(typ))
                t.Logf("actual argument %d box=%d/%d uses=%d scalar=%t %d/%d op=%v sameSpan=%t source=%+v actual=%+v checkedType=%v sameType=%t",j,boxPos.block,boxPos.index,fr.uses[v],scalarOK,scalarPos.block,scalarPos.index,scalar.Op,scalar.Span==p.SpanNode(arg),p.SpanNode(arg),scalar.Span,typ,sameType)
            }
        }
    }
    t.Logf("actual direct forwarding proof: %v",fmt.Sprint(newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan)))
    // Intentionally report the actual ordinary route's first typed
    // refusal, rather than rerunning the native command or hiding it.
    defer func(){
        value:=recover()
        if value==nil{return}
        if refusal,ok:=value.(Reject);ok{t.Fatalf("actual exact ordinary source refusal: %+v",refusal)}
        panic(value)
    }()
    status:=runTypedIR(dir,".",filepath.Join(t.TempDir(),"generated"),"none","","omit")
    t.Fatalf("ordinary exact source returned %d; historical failed witness unchanged, reassess",status)
}
