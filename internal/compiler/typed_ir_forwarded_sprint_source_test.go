package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Source qualification only. The actual LIFO emitter is inspected,
// but no Go or Rust command is built/run here.
func TestTypedIRForwardedSprintPrivateVariadicSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const prefix=`package main
import "fmt"
var history string
`
    const helper=`func collect(v ...interface{}){history+=fmt.Sprint(v...)}
`
    const positive=prefix+helper+`func work(){
    defer collect(1,2)
    defer collect(3,4)
    collect(5,"x")
}
func main(){work();println(history)}
`
    load:=func(t *testing.T,source string)*IRProgram{
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/forwarded-sprint\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,e:=loadTypedIR(dir,".","omit");if e!=nil||p==nil{t.Fatal("actual checked source",e)}
        return p
    }
    forwarded:=func(t *testing.T,p *IRProgram)(*IRFunction,IRInstr){
        t.Helper()
        var f *IRFunction;var i IRInstr
        for _,owner:=range p.Functions{for _,block:=range owner.Blocks{for _,op:=range block.Instrs{
            if op.Op==IRCall&&op.Ellipsis&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].External{
                if f!=nil{t.Fatal("different actual forwarded external call roster")}
                f,i=owner,op
            }
        }}}
        if f==nil{t.Fatal("actual forwarded external call missing")}
        return f,i
    }
    p:=load(t,positive)
    q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||q==nil||q.stock==nil||!q.stock.matches(p,q){t.Fatal("actual private forwarding ordinary preparation",e)}
    f,site:=forwarded(t,p)
    plan,e:=q.standardInterfaceCall(site.Symbol)
    if e!=nil||plan==nil||plan.kind!=typedIRStdSprint||q.directSprintSite(f,site){t.Fatal("actual distinct forwarded Sprint site",e)}
    phase:=newTypedIRDirectSprintPhase(q)
    if e:=phase.proveForwardedSprint(q,f,site,plan);e!=nil{t.Fatal("actual private formal/caller proof",e)}
    if phase.forwarded==nil||len(phase.forwarded.accepted)!=1{t.Fatal("actual phase-scoped forwarding receipt")}
    // Independent actual direct and deferred local registrations.
    var direct,defers int
    var mutation *IRInstr
    var caller *IRFunction
    var callerBlock,callerIndex int
    for _,owner:=range p.Functions{for bi:=range owner.Blocks{for oi:=range owner.Blocks[bi].Instrs{
        i:=&owner.Blocks[bi].Instrs[oi]
        if i.Symbol!=f.Symbol{continue}
        if i.Instance!=f.Instance||i.Ellipsis||len(i.Inputs)!=1||len(i.Results)!=0{t.Fatal("actual one fresh variadic header")}
        switch i.Op{
        case IRCall:direct++;mutation=i;caller=owner;callerBlock,callerIndex=bi,oi
        case IRDefer:defers++
        default:t.Fatal("different actual helper invocation")
        }
        fr:=phase.forwarded.frame(owner)
        pos:=fr.definitions[i.Inputs[0]]
        pack,ok:=phase.forwarded.instruction(pos)
        if !ok||pack.Op!=IRComposite||len(pack.Inputs)!=2||pack.Index!=2||
            len(pack.CompositeKeys)!=2||len(pack.CompositeKeys[0])!=1||pack.CompositeKeys[0][0]!=0||
            len(pack.CompositeKeys[1])!=1||pack.CompositeKeys[1][0]!=1{t.Fatal("actual original two-element private pack")}
        call,_,_,ok:=phase.sourceLookup(q,owner,i.Span,func(e ast.Expr)bool{c,ok:=e.(*ast.CallExpr);return ok&&len(c.Args)==2&&!c.Ellipsis.IsValid()})
        if !ok||call==nil{t.Fatal("actual original registration source")}
    }}}
    if direct!=1||defers!=2||mutation==nil{t.Fatal("different physical caller census",direct,defers)}
    // Same actual slice type/operands but a forged spread flag may not
    // borrow the nonspread source caller receipt. Restore before emission.
    old:=*mutation;mutation.Ellipsis=true
    fresh:=newTypedIRDirectSprintPhase(q)
    if e:=fresh.proveForwardedSprint(q,f,site,plan);e==nil{*mutation=old;t.Fatal("forged source caller spread granted")}
    *mutation=old
    // Remove one actual zero-result call, leaving its original SSA pack
    // untouched. This must be rejected by the independent source roster,
    // not merely by validating the other two physical sites.
    saved:=caller.Blocks[callerBlock].Instrs
    without:=append([]IRInstr(nil),saved[:callerIndex]...)
    without=append(without,saved[callerIndex+1:]...)
    caller.Blocks[callerBlock].Instrs=without
    if e:=verifyTypedIRFunction(p,caller);e!=nil{caller.Blocks[callerBlock].Instrs=saved;t.Fatal("source roster mutant must remain generic-IR valid",e)}
    if e:=newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan);e==nil{caller.Blocks[callerBlock].Instrs=saved;t.Fatal("missing original direct caller granted")}
    caller.Blocks[callerBlock].Instrs=saved
    if e:=verifyTypedIR(p);e!=nil{t.Fatal("actual restored ordinary typed graph",e)}
    if e:=newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan);e!=nil{t.Fatal("actual restored forwarding receipt",e)}
    if e:=emitTypedIR(p,q);e!=nil{t.Fatal("actual source-only ordinary deferred emission",e)}
    output:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(output,"crate::go_interface_std::print_bytes(")!=1||strings.Count(output,"go_deferred.push(Box::new(move ||")!=2{
        t.Fatal("actual forwarded formatter and ordinary captured registrations")
    }

    for _,row:=range []struct{name,source string}{
        {"spread-caller",prefix+helper+`func main(){pack:=[]any{1,2};collect(pack...);println(history)}`},
        {"formal-rebind",prefix+`func collect(v ...any){v=[]any{7};history+=fmt.Sprint(v...)}
func main(){collect(1,2);println(history)}`},
        {"formal-observe",prefix+`func collect(v ...any){println(len(v));history+=fmt.Sprint(v...)}
func main(){collect(1,2);println(history)}`},
        {"retained-caller",prefix+helper+`func main(){fn:=collect;fn(1,2);println(history)}`},
        {"named-pack",prefix+`type Number int
`+helper+`func main(){collect(Number(3),1);println(history)}`},
        {"worker-route",prefix+helper+`func work(){collect(1,2)}
func main(){go work()}
`},
        {"ordinary-slice",prefix+`func collect(v []any){history+=fmt.Sprint(v...)}
func main(){collect([]any{1});println(history)}`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=load(t,row.source)
            b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil{t.Fatal("actual adjacent checked graph",e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual adjacent lowered source",e)}
            q:=newTypedIRInterfacePlanner(p);q.familyBindings=b
            f,site:=forwarded(t,p)
            plan,e:=q.standardInterfaceCall(site.Symbol)
            if e!=nil||plan==nil||plan.kind!=typedIRStdSprint{t.Fatal("actual canonical adjacent Sprint",e)}
            if e:=newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan);e==nil{
                t.Fatal("actual unproved private forwarded pack admitted")
            }
            p=load(t,row.source)
            q,_,e=typedIRErrorsJoinPrepareOrdinary(p)
            if e==nil{e=emitTypedIR(p,q)}
            if e==nil||len(p.Compiler.files)!=0{t.Fatal("actual adjacent unproved source emitted",e)}
        })
    }
}

func TestTypedIRForwardedSprintOriginalVariadicFormalAlias(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    for _,kind:=range []string{"any","interface{}"}{
        t.Run(kind,func(t *testing.T){
            const prefix=`package main
import "fmt"
var result string
func collect(v ...`
            const suffix=`){result+="["+fmt.Sprint(v...)+"]"}
func work(){defer collect(4);collect("x",9);defer collect()}
func main(){work();println(result)}
`
            dir:=t.TempDir()
            for name,data:=range map[string]string{"go.mod":"module example.test/forwarded-formal-alias\n\ngo 1.23\n","main.go":prefix+kind+suffix}{
                if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("actual alias source",err)}
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||q==nil{t.Fatal("actual ordinary alias forwarding",err)}
            var f *IRFunction;var site IRInstr
            for _,owner:=range p.Functions{for _,block:=range owner.Blocks{for _,op:=range block.Instrs{
                if op.Op==IRCall&&op.Ellipsis&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].External{
                    if f!=nil{t.Fatal("different actual forwarding site roster")};f,site=owner,op
                }
            }}}
            if f==nil{t.Fatal("actual forwarding site missing")}
            slot,formal,source,inst,ok:=typedIRForwardedSprintFormal(q,f)
            if !ok||source==nil||inst==nil||slot==0||formal==nil{t.Fatal("actual original checked formal custody")}
            orig:=inst.Origin.Type().(*types.Signature).Params().At(0)
            concrete:=inst.Signature.Params().At(0)
            if formal!=orig||p.Symbols[slot].Object!=orig||q.familyBindings.locals[f.Instance][orig]!=slot||
                source.Info.Defs[f.Decl.Type.Params.List[0].Names[0]]!=orig||!types.Identical(orig.Type(),concrete.Type()){
                t.Fatal("different original source/slot versus concrete signature formal")
            }
            // The alias path must really exercise reconstructed parameter
            // identity; this is not just another interface{} oracle.
            if kind=="any"&&orig==concrete{t.Fatal("expected actual alias-normalized concrete formal reconstruction")}
            plan,err:=q.standardInterfaceCall(site.Symbol)
            if err!=nil||plan==nil{t.Fatal("actual forwarded Sprint plan",err)}
            if err:=newTypedIRDirectSprintPhase(q).proveForwardedSprint(q,f,site,plan);err!=nil{t.Fatal("actual original formal source proof",err)}
            if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary source-only alias emission",err)}
        })
    }
}
