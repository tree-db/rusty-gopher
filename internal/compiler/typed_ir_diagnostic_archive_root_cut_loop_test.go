package compiler

import(
    "encoding/json"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)
func TestTypedIRArchiveRootCutLoopPhysicalIdentity(t *testing.T){
    const source=`package main
func probe(n int)int {
    lo:=0
    hi:=n
    for lo<hi{
        mid:=lo+1
        if mid < hi && lo < hi || lo > hi {lo=mid;hi=lo;continue}
        hi=mid
    }
    return lo
}
func main(){println(probe(4))}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("different unique checked frame")};f=candidate}}
    if f==nil||f.Body==nil{t.Fatal("missing actual verified source frame")}
    info:=p.SourcePackage(f.Package).Info
    locals:=map[*types.Var]bool{}
    ast.Inspect(f.Decl,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{if v,ok:=info.Defs[id].(*types.Var);ok{locals[v]=true}}
        return true
    })
    plan,e:=typedIRArchiveRootCutLoopSourceFor(f.Body,info,locals);if e!=nil||plan==nil{t.Fatal("actual source loop refused",e)}
    prove:=func()(*typedIRArchiveRootCutLoopReceipt,error){
        points:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}}}}
        return plan.physical(p,f,info,points,nil,&typedIRArchiveFocusBudget{})
    }
    got,e:=prove()
    if e!=nil||got==nil||len(got.ContinueRows)!=1||len(got.Stores)!=5||len(got.InnerBranches)!=1||got.Comparison!="<"||len(got.Operands)!=2{t.Fatal("actual source/CFG loop proof refused",e)}
    check:=func(change,restore func()){
        t.Helper();change();v:=verifyTypedIR(p);_,e:=prove();restore()
        if v!=nil||e==nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid loop adversary retained source authority",v,e)}
        if _,e=prove();e!=nil{t.Fatal("restored loop proof refused",e)}
    }
    inner:=got.InnerBranches[0]
    innerTerm:=&f.Blocks[inner.Block].Term
    oldInner:=append([]IRBlockID(nil),innerTerm.Targets...)
    if len(oldInner)!=2||oldInner[0]!=inner.True||oldInner[1]!=inner.False{t.Fatal("missing actual checked ordered inner branch")}
    check(func(){innerTerm.Targets=[]IRBlockID{oldInner[1],oldInner[0]}},func(){innerTerm.Targets=oldInner})
    // The source's nested LAND/LOR must retain the actual ordinary
    // short-circuit polarity and the unique temporary result sample.
    logicalSpans:=map[IRSpan]bool{}
    ast.Inspect(f.Body,func(n ast.Node)bool{if expr,ok:=n.(*ast.BinaryExpr);ok&&(expr.Op==token.LAND||expr.Op==token.LOR){logicalSpans[p.SpanNode(expr)]=true};return true})
    if len(logicalSpans)!=2{t.Fatal("missing two actual checked logical conditions")}
    logical:=0
    for j:=1;j<len(f.Blocks);j++{term:=&f.Blocks[j].Term
        if term.Kind!=IRBranch||!logicalSpans[term.Span]{continue}
        old:=append([]IRBlockID(nil),term.Targets...);if len(old)!=2{t.Fatal("different actual short-circuit targets")}
        check(func(){term.Targets=[]IRBlockID{old[1],old[0]}},func(){term.Targets=old});logical++
    }
    if logical!=2{t.Fatal("missing exact two actual short-circuit branch controls")}
    // The second update samples the first updated variable. Move only
    // that actual same-typed load earlier, keeping its unique producer
    // and destination/span/SSA IDs. The ordinary verifier must pass,
    // but the source operation order proof must refuse.
    var first,second typedIRArchiveRootCutLoopStoreRow
    for _,row:=range got.Stores{
        raw:=p.Files[f.File].Source[row.Span.Start:row.Span.End]
        if string(raw)=="lo=mid"{first=row}
        if string(raw)=="hi=lo"{second=row}
    }
    if first.Block==0||first.Block!=second.Block||first.Instruction>=second.Instruction{t.Fatal("missing actual consecutive loop source updates")}
    owner:=&f.Blocks[first.Block]
    rhsAt:=-1
    for j,op:=range owner.Instrs{if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==second.Value{rhsAt=j}}
    if rhsAt<=first.Instruction||rhsAt>=second.Instruction{t.Fatal("missing actual later sampled RHS load")}
    oldRows:=append([]IRInstr(nil),owner.Instrs...)
    altered:=append([]IRInstr(nil),oldRows[:first.Instruction]...)
    altered=append(altered,oldRows[rhsAt]);altered=append(altered,oldRows[first.Instruction:rhsAt]...)
    altered=append(altered,oldRows[rhsAt+1:]...)
    check(func(){owner.Instrs=altered},func(){owner.Instrs=oldRows})
    cond:=&f.Blocks[got.Header].Term
    old:=append([]IRBlockID(nil),cond.Targets...)
    check(func(){cond.Targets=[]IRBlockID{old[1],old[0]}},func(){cond.Targets=old})
    var predicate *IRInstr
    for j:=range f.Blocks[got.Header].Instrs{r:=&f.Blocks[got.Header].Instrs[j];if len(r.Results)==1&&r.Results[0]==got.Predicate{predicate=r}}
    if predicate==nil||predicate.Token!=token.LSS{t.Fatal("missing exact comparison producer")}
    check(func(){predicate.Token=token.GTR},func(){predicate.Token=token.LSS})
    before:=append([]IRValueID(nil),predicate.Inputs...)
    check(func(){predicate.Inputs=[]IRValueID{before[1],before[0]}},func(){predicate.Inputs=before})
    next:=&f.Blocks[got.ContinueRows[0].Block].Term
    beforeTargets:=append([]IRBlockID(nil),next.Targets...)
    check(func(){next.Targets=[]IRBlockID{got.Header}},func(){next.Targets=beforeTargets})
}


func TestTypedIRArchiveRootCutLoopConditionAndLexicalStorePath(t *testing.T){
    // Distinct bounded neutral source: a control write before an If,
    // a separate update after that If's join, and both explicit empty
    // arms. No native/complete application claim.
    const source=`package main
func probe(n int)int {
    lo:=0
    hi:=n
    for lo<hi{
        mid:=lo+1
        lo=mid
        if lo<hi {continue}
        hi=lo
        if lo<hi {} else {hi=mid}
        if lo<hi {lo=mid+1} else {}
    }
    return lo
}
func main(){println(probe(4))}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("different unique checked frame")};f=candidate}}
    if f==nil||f.Body==nil{t.Fatal("missing actual checked loop frame")}
    info:=p.SourcePackage(f.Package).Info
    locals:=map[*types.Var]bool{}
    ast.Inspect(f.Decl,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{if v,ok:=info.Defs[id].(*types.Var);ok{locals[v]=true}}
        return true
    })
    plan,e:=typedIRArchiveRootCutLoopSourceFor(f.Body,info,locals);if e!=nil||plan==nil{t.Fatal("actual source loop refused",e)}
    prove:=func()(*typedIRArchiveRootCutLoopReceipt,error){
        points:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}}}}
        return plan.physical(p,f,info,points,nil,&typedIRArchiveFocusBudget{})
    }
    got,e:=prove()
    if e!=nil||got==nil||len(got.ContinueRows)!=1||len(got.Stores)!=6||len(got.InnerBranches)!=3{t.Fatal("actual ordered source with explicit empty arms refused",e)}
    // The two explicitly empty arms must be physically exactly the
    // checked entry jump, not an arbitrary no-effect assertion.
    for _,empty:=range []struct{entry,join IRBlockID}{{got.InnerBranches[1].True,got.InnerBranches[1].Join},
        {got.InnerBranches[2].False,got.InnerBranches[2].Join}}{
        block:=f.Blocks[empty.entry]
        if len(block.Instrs)!=0||block.Term.Kind!=IRJump||len(block.Term.Targets)!=1||block.Term.Targets[0]!=empty.join{t.Fatal("missing actual explicit empty arm shape")}
    }
    check:=func(change,restore func()){
        t.Helper();change();v:=verifyTypedIR(p);_,err:=prove();restore()
        if v!=nil||err==nil||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid condition/path custody adversary retained authority",v,err)}
        if _,err=prove();err!=nil{t.Fatal("restored source path proof refused",err)}
    }
    first:=got.InnerBranches[0]
    var preceding,following typedIRArchiveRootCutLoopStoreRow
    for _,row:=range got.Stores{
        raw:=p.Files[f.File].Source[row.Span.Start:row.Span.End]
        if string(raw)=="lo=mid"{preceding=row}
        if string(raw)=="hi=lo"{following=row}
    }
    if preceding.Block!=first.Block||following.Block!=first.Join||preceding.Instruction<0||following.Instruction<0{t.Fatal("different actual precondition store and post-join update")}
    predicate:=&f.Blocks[first.Block]
    var compare IRInstr
    at:=-1
    for j,op:=range predicate.Instrs{if len(op.Results)==1&&op.Results[0]==first.Predicate{compare=op;at=j}}
    if at<0||compare.Op!=IRBinary||len(compare.Inputs)!=2{t.Fatal("missing actual condition comparison")}
    sampleAt:=-1
    for j,op:=range predicate.Instrs{if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==compare.Inputs[0]{sampleAt=j}}
    if sampleAt<=preceding.Instruction||sampleAt>=at{t.Fatal("missing actual sampled condition after preceding write")}
    originalPredicate:=append([]IRInstr(nil),predicate.Instrs...)
    copied:=append([]IRInstr(nil),originalPredicate[:preceding.Instruction]...)
    copied=append(copied,originalPredicate[sampleAt]);copied=append(copied,originalPredicate[preceding.Instruction:sampleAt]...)
    copied=append(copied,originalPredicate[sampleAt+1:]...)
    check(func(){predicate.Instrs=copied},func(){predicate.Instrs=originalPredicate})
    // Move only the post-join update and its actual RHS sample into the
    // predicate block after sampling its condition; the old checked
    // ordered targets and both arm source regions remain untouched.
    // A verifier-valid moved update must be refused by source path.
    join:=&f.Blocks[following.Block]
    originalJoin:=append([]IRInstr(nil),join.Instrs...)
    producer:=-1
    for j,op:=range originalJoin{if op.Op==IRLoad&&len(op.Results)==1&&op.Results[0]==following.Value{producer=j}}
    if producer<0||producer+1!=following.Instruction||originalJoin[following.Instruction].Op!=IRStore{t.Fatal("different exact post-join sampled update")}
    changedPredicate:=append([]IRInstr(nil),originalPredicate...)
    changedPredicate=append(changedPredicate,originalJoin[producer],originalJoin[following.Instruction])
    changedJoin:=append([]IRInstr(nil),originalJoin[:producer]...)
    changedJoin=append(changedJoin,originalJoin[following.Instruction+1:]...)
    check(func(){predicate.Instrs=changedPredicate;join.Instrs=changedJoin},func(){predicate.Instrs=originalPredicate;join.Instrs=originalJoin})
}

func TestTypedIRArchiveRootCutDirectTupleReturnPhysicalIdentity(t *testing.T){
    const source=`package main
func pair(a,b int)(int,int,error){return a,b,nil}
func probe(x int)(int,int,error){return pair(x,x+1)}
func main(){_,_,_=probe(1)}
`
    p:=diagnosticCheckedCommand(t,source)
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,frame:=range p.Functions{if p.Symbols[frame.Symbol].Name=="probe"{if f!=nil{t.Fatal("different unique actual root")};f=frame}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing checked direct tuple frame")}
    info:=p.SourcePackage(f.Package).Info
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.CallExpr);ok{if call!=nil{t.Fatal("different unique actual source call")};call=x};return true})
    if call==nil{t.Fatal("missing actual checked tuple call")}
    root,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing checked root")}
    target,ok:=info.Uses[call.Fun.(*ast.Ident)].(*types.Func);if !ok{t.Fatal("missing checked cut")}
    sp:=p.SpanNode(call)
    plan:=&typedIRArchiveFocusRootCutPlan{root:&typedIRArchiveFocusDecl{origin:root,decl:f.Decl},
        calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{call:{call:call,target:&typedIRArchiveFocusDecl{origin:target}}}}
    var physical *IRBlock
    var row typedIRArchiveRootCutIRCallRow
    for j:=1;j<len(f.Blocks);j++{block:=&f.Blocks[j];for at,op:=range block.Instrs{
        if op.Op==IRCall&&op.Span==sp&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==target{
            if physical!=nil{t.Fatal("different unique actual tuple call")}
            physical=block;row=typedIRArchiveRootCutIRCallRow{Site:typedIRArchiveDiagnosticSourceCall{Start:sp.Start,End:sp.End},
                Symbol:op.Symbol,Instance:op.Instance,Block:block.ID,Instruction:at,Results:append([]IRValueID(nil),op.Results...)}
        }
    }}
    if physical==nil||len(row.Results)!=3||len(physical.Term.Inputs)!=3{t.Fatal("missing actual direct tuple return")}
    prove:=func()bool{rows,e:=typedIRArchiveRootCutTupleReturns(p,f,plan,[]typedIRArchiveRootCutIRCallRow{row},&typedIRArchiveFocusBudget{});return e==nil&&len(rows)==1}
    if !prove(){t.Fatal("actual checked direct return refused")}
    before:=append([]IRValueID(nil),physical.Term.Inputs...)
    for _,copy:=range [][]IRValueID{{before[1],before[0],before[2]},{before[0],before[0],before[2]}}{
        physical.Term.Inputs=copy;verified,accepted:=verifyTypedIR(p),prove()
        physical.Term.Inputs=before
        if verified!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid tuple operand swap/duplicate survived exact return",verified)}
    }
}
func TestTypedIRArchiveRootCutConditionOnlyLoopSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const source=`package base
import "errors"
var ErrBroken=errors.New("bad")
type Cursor struct{}
func(c *Cursor) pair(a,b int)(int,int,error){return a,b,nil}
func(c *Cursor) Probe(n int)(int,int,error){
    if n<0{return 0,0,ErrBroken}
    lo:=0
    hi:=n
    for lo<hi{
        mid:=lo+1
        if mid<hi{lo=mid;continue}
        hi=mid
    }
    return c.pair(lo,hi)
}
`
    for _,row:=range []struct{name,source string;pass bool}{
        {"condition-only",source,true},
        {"has-post",strings.Replace(source,"for lo<hi{","for ;lo<hi;lo++{",1),false},
        {"break",strings.Replace(source,"continue","break",1),false},
        {"labeled",strings.Replace(strings.Replace(source,"for lo<hi{","again: for lo<hi{",1),"continue","continue again",1),false},
        {"same-object",strings.Replace(source,"for lo<hi{","for lo<lo{",1),false},
        {"compound-update",strings.Replace(source,"lo=mid","lo+=mid",1),false},
    }{t.Run(row.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:row.source,
            middle:"package middle\nimport \"example.test/base\"\nfunc Value(){var c base.Cursor;_,_,_=c.Probe(4)}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        const root="go.method/v1:example.test/base#Cursor.Probe"
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different private source loop stop %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private loop emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{t.Fatal("private loop acquired ordinary graph authority")}
        checked:=admission.DiagnosticCheckedSource
        if checked==nil||!checked.Complete||checked.FocusedSourceCalls==nil||!checked.FocusedSourceCalls.CompleteRootCutCensus{t.Fatal("missing checked loop root")}
        ir:=checked.FocusedSourceCalls.RootCutLocalIR
        if ir==nil||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("private loop scope drift")}
        if !row.pass{
            if ir.Status!="refused"||ir.LoopControl!=nil||len(ir.TupleReturns)!=0||ir.Fragment!=nil{t.Fatal("unsupported source acquired physical loop receipt")}
            return
        }
        if ir.Status!="local_ir_checked"||ir.LoopControl==nil||len(ir.LoopControl.Stores)!=4||len(ir.LoopControl.ContinueRows)!=1||
            len(ir.TupleReturns)!=1||len(ir.TupleReturns[0].Results)!=3||len(ir.ErrorReads)!=1||len(ir.Calls)!=1||
            ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"condition-only loop observations are private structural IR only"){
            t.Fatalf("different actual structural loop source/IR: %+v",ir)
        }
    })}
}
