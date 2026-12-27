package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Distinct nonfault ordinary witness. The body containing the actual
// supported string panic also contains a direct integer Sprintf call,
// after a separate completed defer frame. The only caller passes
// false to the checked guard; the fatal branch is never exercised.
const typedIRFmtLeafDeferNonfaultProgram=`package main
import "fmt"
var trace string
func note(n int){trace += fmt.Sprintf("%d",n) + "|"}
func work(){defer note(1);defer note(2);note(3)}
func check(fail bool){
    work()
    trace += fmt.Sprintf("%d",4) + "|"
    if fail {panic("not executed")}
}
func main(){
    check(false)
    if trace=="3|2|1|4|" {println(trace)} else {println("bad");println(trace)}
}
`

func TestTypedIRFmtLeafCompletedDeferNonfaultParity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const module="example.test/fmt-leaf-defer-nonfault"
    dir:=t.TempDir()
    for name,data:=range map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRFmtLeafDeferNonfaultProgram}{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil||p.Entry==0||p.Function(p.Entry)==nil{t.Fatal("actual original ordinary witness source",err)}
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||q.familyBindings==nil||q.stock!=stock||!stock.matches(p,q){
        t.Fatal("actual source and prepared ordinary graph",err)
    }
    entry:=p.Function(p.Entry)
    pkg:=p.SourcePackage(entry.Package)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual source package and fmt import")}
    imported:=pkg.Type.Imports()[0]
    sprintf,ok:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||imported.Path()!="fmt"||!typedIRPlainPanicFmtLeaf(p,q,pkg.Type,imported){
        t.Fatal("actual canonical callback-free fmt source leaf")
    }
    frames:=map[string]*IRFunction{}
    for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name!=nil{frames[f.Decl.Name.Name]=f}}
    check,work,note:=frames["check"],frames["work"],frames["note"]
    if check==nil||work==nil||note==nil||len(check.Params)!=1||len(check.Decl.Body.List)!=3{t.Fatal("actual checked disjoint source frames")}
    guard,ok:=check.Decl.Body.List[2].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1{t.Fatal("actual checked fatal guard")}
    cond,ok:=ast.Unparen(guard.Cond).(*ast.Ident)
    if !ok||pkg.Info.Uses[cond]!=p.Symbols[check.Params[0]].Object{t.Fatal("actual guarded original boolean formal")}
    type point struct{block IRBlockID;at int;op IRInstr}
    producer:=func(f *IRFunction,id IRValueID)point{
        var out point
        for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{for _,v:=range i.Results{if v==id{
            if out.block!=0{t.Fatal("actual unique producer")};out=point{bb.ID,at,i}
        }}}}
        if out.block==0{t.Fatal("missing actual producer",id)}
        return out
    }
    var panicSite,formatSite,workSite point
    checkCalls,defers:=0,0
    var checkArg IRValueID
    for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{
        if i.Op==IRDefer{
            if f!=work||i.Symbol!=note.Symbol||i.Instance!=note.Instance{t.Fatal("actual only original local defer registrations")}
            defers++
        }
        if i.Symbol==check.Symbol{
            if i.Op!=IRCall{t.Fatal("unexpected retained or alternate checked caller of guarded function")}
            checkCalls++
            if f!=entry||i.Instance!=check.Instance||len(i.Inputs)!=1||len(i.Results)!=0{
                t.Fatal("actual sole ordinary check caller")
            }
            checkArg=i.Inputs[0]
            input:=producer(f,checkArg)
            if input.op.Op!=IRConst||input.op.Constant==nil||input.op.Constant.Kind()!=constant.Bool||constant.BoolVal(input.op.Constant){
                t.Fatal("actual sole checked caller did not supply false")
            }
        }
        if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        obj:=p.Symbols[i.Symbol].Object
        if obj==types.Universe.Lookup("panic"){
            if f!=check||panicSite.block!=0{t.Fatal("actual sole literal fatal branch")}
            panicSite=point{bb.ID,at,i}
        }
        if f==check&&obj==sprintf{
            if formatSite.block!=0{t.Fatal("actual unique same-frame direct Sprintf")}
            formatSite=point{bb.ID,at,i}
        }
        if f==check&&i.Symbol==work.Symbol{
            if workSite.block!=0{t.Fatal("actual unique completed defer caller")}
            workSite=point{bb.ID,at,i}
        }
    }}}
    if checkCalls!=1||defers!=2||panicSite.block==0||formatSite.block!=check.Entry||workSite.block!=check.Entry||
        workSite.at>=formatSite.at||len(formatSite.op.Inputs)!=2{t.Fatal("actual original source call ordering and deferred registrations")}
    term:=check.Blocks[check.Entry].Term
    if term.Kind!=IRBranch||len(term.Targets)!=2||len(term.Inputs)!=1||term.Targets[0]!=panicSite.block{
        t.Fatal("actual original true fatal branch and false continuation")
    }
    condition:=producer(check,term.Inputs[0])
    if condition.block!=check.Entry||condition.at<=formatSite.at||condition.op.Op!=IRLoad||len(condition.op.Places)!=1||
        check.Places[condition.op.Places[0]].Symbol!=check.Params[0]{
        t.Fatal("actual guard load from unchanged checked boolean formal")
    }
    // The original checked formal is never written or addressed. Its
    // only actual physical place use is this exact condition load.
    formal:=check.Params[0]
    if len(check.Captures)!=0||len(check.CapturedCells)!=0{t.Fatal("unexpected guarded formal capture")}
    roots:=map[IRPlaceID]bool{}
    for _,place:=range check.Places[1:]{
        if place.Symbol!=formal{continue}
        if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0{
            t.Fatal("actual guarded formal is not a whole original place")
        }
        roots[place.ID]=true
    }
    for _,bb:=range check.Blocks[1:]{for at,i:=range bb.Instrs{
        if i.Symbol==formal{t.Fatal("unexpected guarded formal operation")}
        for _,place:=range i.Places{if roots[place]&&(bb.ID!=condition.block||at!=condition.at||i.Op!=IRLoad){
            t.Fatal("actual guarded formal written, addressed, or otherwise used")
        }}
    }}
    seen:=map[IRBlockID]bool{}
    todo:=[]IRBlockID{term.Targets[1]}
    for len(todo)>0{
        block:=todo[0];todo=todo[1:]
        if seen[block]{continue};seen[block]=true
        if block==0||int(block)>=len(check.Blocks)||block==panicSite.block{t.Fatal("actual false continuation reaches fatal path")}
        todo=append(todo,check.Blocks[block].Term.Targets...)
    }
    if proof,ok:=prepareTypedIRPanicDeferContextsWithPlanner(p,q.familyBindings,q);!ok||proof==nil||
        proof.active[check]||!proof.active[work]||!proof.active[note]{
        t.Fatal("actual newly admitted disjoint ordinary fmt predicate")
    }
    if err=typedIRPlainStringPanicScope(p,q,check);err!=nil{t.Fatal("actual exact ordinary fatal source scope",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary source emission",err)}
    generated:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(generated,"std::process::exit(2)")!=1||!strings.Contains(generated,"crate::typed_ir_goexit::with_defers"){
        t.Fatal("actual source result lacks original separate fatal and normal defer paths")
    }
    // Check the actual physical emitted main false value and exact
    // true/false branch targets using the actual default emitter names.
    e:=irRustEmitter{p:p}
    body:=func(f *IRFunction)string{
        t.Helper()
        marker:="pub fn "+e.unqualified(f.Symbol)+"("
        if strings.Count(generated,marker)!=1{t.Fatal("actual unique emitted source function",marker)}
        out:=generated[strings.Index(generated,marker):]
        if end:=strings.Index(out,"\npub fn ");end>=0{out=out[:end]}
        return out
    }
    emittedMain,emittedCheck:=body(entry),body(check)
    falseAssign:=fmt.Sprintf("t_%d = false;\n",checkArg)
    call:=e.symbol(check.Symbol)+"("+e.value(checkArg)+".clone())"
    if strings.Count(emittedMain,falseAssign)!=1||strings.Count(emittedMain,call)!=1||
        strings.Index(emittedMain,falseAssign)>=strings.Index(emittedMain,call){
        t.Fatal("actual emitted sole caller does not pass the original false value")
    }
    branch:=fmt.Sprintf("pc = if %s { %d } else { %d };\n",e.value(term.Inputs[0]),term.Targets[0],term.Targets[1])
    local:=e.local(formal)
    loadDirect:=e.value(term.Inputs[0])+" = "+local+".clone();\n"
    loadPlace:=e.value(term.Inputs[0])+" = ("+local+").load();\n"
    loadAt:=strings.Index(emittedCheck,loadDirect)
    if strings.Count(emittedCheck,loadDirect)==1{
        if strings.Count(emittedCheck,local)!=2{t.Fatal("unexpected emitted direct guard formal custody")}
    }else{
        loadAt=strings.Index(emittedCheck,loadPlace)
        init:="let mut "+local+" = crate::go_memory::Place::new("+local+");"
        if strings.Count(emittedCheck,loadPlace)!=1||strings.Count(emittedCheck,init)!=1||
            strings.Count(emittedCheck,local)!=4||strings.Index(emittedCheck,init)>=loadAt{
            t.Fatal("actual original formal not carried into emitted place guard")
        }
    }
    if loadAt<0||loadAt>=strings.Index(emittedCheck,branch){
        t.Fatal("actual emitted original formal load does not precede branch")
    }
    arm:=fmt.Sprintf("\n%d => {\n",panicSite.block)
    armAt:=strings.Index(emittedCheck,arm)
    fatalAt:=strings.Index(emittedCheck,"std::process::exit(2)")
    if strings.Count(emittedCheck,branch)!=1||strings.Count(emittedCheck,arm)!=1||
        armAt<0||fatalAt<armAt{
        t.Fatal("actual emitted true-only fatal branch differs from checked source")
    }
    for _,bb:=range check.Blocks[1:]{
        if bb.ID==panicSite.block{continue}
        at:=strings.Index(emittedCheck,fmt.Sprintf("\n%d => {\n",bb.ID))
        if at>armAt&&at<fatalAt{t.Fatal("actual emitted fatal path escaped its authenticated true block")}
    }
    // Fresh native and Go-free linked Rust debug/release only execute
    // the normal path. The checked source's mismatch branch prints two
    // lines, so one native row plus exact D/R equality independently
    // establishes the expected single 3|2|1|4| line. No fault replay.
    typedIRNumericProductionParity(t,module,typedIRFmtLeafDeferNonfaultProgram,1)
}
