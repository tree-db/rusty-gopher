package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

func TestTypedIRForwardedSprintActualSpecializedCaller(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const prefix=`package main
import "fmt"
var result string
func collect(v ...any){result+="["+fmt.Sprint(v...)+"]"}
`
    const positive=`func send[T ~int|~uint64](v T){collect(v,1)}
func later[T ~int|~uint64](v T){defer collect(v,2)}
func main(){send[int](3);send[uint64](4);later[int](5);later[uint64](6);println(result)}
`
    load:=func(t *testing.T,source string)*IRProgram{
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/forwarded-sprint-specialized-caller\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,err:=loadTypedIR(dir,".","omit")
        if err!=nil||p==nil{t.Fatal("actual checked specialized caller source",err)}
        return p
    }
    getSite:=func(t *testing.T,p *IRProgram)(*IRFunction,IRInstr){
        t.Helper()
        var f *IRFunction;var site IRInstr
        for _,owner:=range p.Functions{for _,block:=range owner.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op==IRCall&&i.Ellipsis&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].External{
                if f!=nil{t.Fatal("more than one actual forwarded format site")};f,site=owner,i
            }
        }}}
        if f==nil{t.Fatal("actual forwarded site missing")}
        return f,site
    }
    p:=load(t,prefix+positive)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||q.familyBindings==nil{t.Fatal("actual specialized private caller ordinary preparation",err)}
    b:=q.familyBindings
    f,site:=getSite(t,p);plan,err:=q.standardInterfaceCall(site.Symbol)
    if err!=nil||plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("actual forwarded helper plan",err)}
    phase:=newTypedIRDirectSprintPhase(q)
    if err=phase.proveForwardedSprint(q,f,site,plan);err!=nil{t.Fatal("actual specialized private caller proof",err)}
    x:=phase.forwarded
    if x==nil||len(x.accepted)!=1{t.Fatal("actual forwarding receipt roster")}
    type key struct{name string;kind types.BasicKind}
    seen:=map[key]bool{}
    var mutationOwner *IRFunction;var mutationPosition typedIRForwardedSprintPosition
    var oldOperand,replacement IRValueID
    var mutationCall IRInstr
    for pos:=range func()map[typedIRForwardedSprintPosition]bool{
        m:=map[typedIRForwardedSprintPosition]bool{}
        for _,pos:=range x.symbols[f.Symbol]{m[pos]=true};for _,pos:=range x.instances[f.Instance]{m[pos]=true}
        return m
    }(){
        op,ok:=x.instruction(pos)
        if !ok||pos.f==f||pos.f.Decl==nil||pos.f.Decl.Name==nil||op.Instance!=f.Instance||len(op.Inputs)!=1{
            t.Fatal("actual unique specialized direct helper invocation")
        }
        name:=pos.f.Decl.Name.Name
        if name!="send"&&name!="later"||name=="send"&&op.Op!=IRCall||name=="later"&&op.Op!=IRDefer{
            t.Fatal("actual direct/deferred generic caller roster",name)
        }
        caller:=b.Graph.Instance(pos.f.Instance)
        if caller==nil||len(caller.Args)!=1||caller.Decl!=pos.f.Decl||caller.Origin==nil||caller.Package==nil||
            caller.Package.Info.Defs[caller.Decl.Name]!=caller.Origin{t.Fatal("actual specialized caller source/instance")}
        basic,ok:=caller.Args[0].(*types.Basic)
        if !ok||basic.Kind()!=types.Int&&basic.Kind()!=types.Uint64{t.Fatal("actual concrete specialization")}
        k:=key{name,basic.Kind()};if seen[k]{t.Fatal("duplicate actual specialized caller",k)};seen[k]=true
        expr,owner,_,ok:=phase.sourceLookup(q,pos.f,op.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
        if !ok||owner!=caller.Package{t.Fatal("actual source call custody")}
        call:=expr.(*ast.CallExpr)
        if len(call.Args)!=2{t.Fatal("actual scalar source operands")}
        arg:=ast.Unparen(call.Args[0])
        sourceType:=owner.Info.TypeOf(arg)
        tp,ok:=sourceType.(*types.TypeParam)
        if !ok||tp!=caller.Origin.Type().(*types.Signature).TypeParams().At(0){t.Fatal("actual unspecialized checked source operand")}
        concrete,err:=b.Graph.ActualType(pos.f.Instance,sourceType)
        if err!=nil||!types.Identical(concrete,basic)||types.Identical(sourceType,concrete){t.Fatal("actual caller specialization differs",err)}
        fr:=x.frame(pos.f)
        pack,ok:=x.instruction(fr.definitions[op.Inputs[0]])
        if !ok||pack.Op!=IRComposite||len(pack.Inputs)!=2{t.Fatal("actual two-scalar pack")}
        boxPos:=fr.definitions[pack.Inputs[0]]
        box,ok:=x.instruction(boxPos)
        second,sok:=x.instruction(fr.definitions[pack.Inputs[1]])
        if !ok||!sok||box.Op!=IRBox||second.Op!=IRBox||len(box.Inputs)!=1||len(second.Inputs)!=1||
            !types.Identical(typedIRMethodSiteValueType(p,pos.f,box.Inputs[0]),concrete)||
            !types.Identical(typedIRMethodSiteValueType(p,pos.f,second.Inputs[0]),types.Typ[types.Int]){
            t.Fatal("actual typed box operands do not match independently specialized source")
        }
        scalarPos:=fr.definitions[box.Inputs[0]];scalar,ok:=x.instruction(scalarPos)
        if !ok||scalar.Span!=p.SpanNode(arg)||scalarPos.block!=boxPos.block||scalarPos.index>=boxPos.index{
            t.Fatal("actual source span and original same-block producer order")
        }
        if name=="send"&&basic.Kind()==types.Uint64{
            mutationOwner,mutationPosition=pos.f,scalarPos;oldOperand,replacement=box.Inputs[0],second.Inputs[0];mutationCall=op
        }
    }
    if len(seen)!=4||mutationOwner==nil||oldOperand==0||replacement==0||oldOperand==replacement{t.Fatal("incomplete actual direct/deferred int/uint64 specializations")}
    // Proof-only type mutation. The original operand ID, producer
    // position and original caller source span are unchanged, and the
    // independently checked ordinary scalar pack must still pass.
    producer:=&mutationOwner.Blocks[mutationPosition.block].Instrs[mutationPosition.index]
    value:=&mutationOwner.Values[oldOperand]
    originalProducer,originalValue:=producer.Type,value.Type
    wrong:=mutationOwner.Values[replacement].Type
    if originalProducer==0||originalProducer!=originalValue||wrong==0||wrong==originalValue||
        len(producer.Results)!=1||producer.Results[0]!=oldOperand{t.Fatal("different actual forged scalar type control")}
    originalSpan:=producer.Span
    producer.Type,value.Type=wrong,wrong
    badPhase:=newTypedIRDirectSprintPhase(q)
    domain,domainErr:=badPhase.domain(q,mutationOwner,plan)
    ordinaryPack:=domainErr==nil&&domain!=nil&&domain.directSprintPack(mutationCall)==nil
    rejected:=badPhase.proveForwardedSprint(q,f,site,plan)!=nil
    samePosition:=producer.Span==originalSpan&&len(producer.Results)==1&&producer.Results[0]==oldOperand
    producer.Type,value.Type=originalProducer,originalValue
    if !ordinaryPack||!samePosition||!rejected||newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan)!=nil{
        t.Fatal("same source/operand forged scalar type admitted or restored specialization refused",domainErr)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual specialized caller source-only emission",err)}

    // Already-concrete scalar source in an independently authenticated
    // specialized closure retains the original scalar proof. This does
    // not authorize type-parameter substitution in a closure frame.
    p=load(t,prefix+`func send[T ~int](v T){func(){collect(1)}()}
func main(){send[int](3);println(result)}
`)
    q,stock,err=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||q.familyBindings==nil{t.Fatal("actual concrete specialized closure preparation",err)}
    f,site=getSite(t,p);plan,err=q.standardInterfaceCall(site.Symbol)
    if err!=nil||plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("actual closure retained helper plan",err)}
    phase=newTypedIRDirectSprintPhase(q)
    if err=phase.proveForwardedSprint(q,f,site,plan);err!=nil{t.Fatal("already concrete specialized closure source refused",err)}
    x=phase.forwarded
    closureSites:=0
    for _,pos:=range x.symbols[f.Symbol]{
        if pos.f.Closure==0{continue}
        op,ok:=x.instruction(pos)
        inst:=q.familyBindings.Graph.Instance(pos.f.Instance)
        if !ok||op.Op!=IRCall||inst==nil||len(inst.Args)==0{t.Fatal("actual specialized closure invocation")}
        expr,owner,_,ok:=phase.sourceLookup(q,pos.f,op.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
        if !ok||owner!=inst.Package{t.Fatal("actual closure source custody")}
        call:=expr.(*ast.CallExpr)
        if len(call.Args)!=1||!types.Identical(types.Default(owner.Info.TypeOf(ast.Unparen(call.Args[0]))),types.Typ[types.Int]){
            t.Fatal("actual already concrete closure scalar")
        }
        closureSites++
    }
    if closureSites!=1{t.Fatal("actual unique specialized closure source site",closureSites)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual retained concrete specialized closure source emission",err)}

    // A named actual type still lacks the direct private scalar pack
    // authority. Also keep the independent short-circuit join boundary.
    for _,row:=range []struct{name,source string}{
        {"named",`type Number int
func send[T ~int](v T){collect(v)}
func main(){send[Number](3);println(result)}
`},
        {"short-circuit",`func send[T ~int](v T,a,b bool){collect(v,a&&b)}
func main(){send[int](3,true,false);println(result)}
`},
        {"closure-type-parameter",`func send[T ~int](v T){func(){collect(T(1))}()}
func main(){send[int](3);println(result)}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=load(t,prefix+row.source)
            b,err:=prepareTypedIRReachableFunctions(p);if err!=nil||b==nil{t.Fatal("actual adjacent checked graph",err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual adjacent lowered source",err)}
            q:=newTypedIRInterfacePlanner(p);q.familyBindings=b
            f,site:=getSite(t,p)
            plan,err:=q.standardInterfaceCall(site.Symbol)
            if err!=nil||plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("actual adjacent canonical forwarded site",err)}
            if newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan)==nil{t.Fatal("adjacent unproved source obtained specialized caller authority")}
            p=load(t,prefix+row.source)
            q,_,err=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil||len(p.Compiler.files)!=0{t.Fatal("adjacent unproved source emitted")}
        })
    }
}
