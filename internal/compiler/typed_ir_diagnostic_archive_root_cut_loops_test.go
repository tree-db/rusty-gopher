package compiler

import(
    "encoding/json"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const typedIRRootLoopNeutral = `package base
type Item struct { Offset uint64; Length uint32 }
type Cursor struct { data []byte; count uint16 }
func(c *Cursor) item(i uint16, flags byte)Item{return Item{}}
func(c *Cursor) Range(fn func(Item)error)error{
    data:=c.data
    other:=byte(1)
    _=other
    for i,flags:=range data{
        if flags&(1|2)!=1{continue}
        item:=c.item(uint16(i),flags)
        if err:=fn(item);err!=nil{return err}
    }
    return nil
}
func(c *Cursor) Count(fn func(Item)error)error{
    count:=c.count
    for i:=uint16(0);i<count;i++{
        if i==1{continue}
        item:=c.item(i,byte(i))
        if err:=fn(item);err!=nil{return err}
    }
    return nil
}
func Run(){var c Cursor;_ = c.Range(nil);_ = c.Count(nil)}
`

func TestTypedIRArchiveRootCutCheckedLoopLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    probes:=[]struct{method,kind,source,reason string;fragment bool}{
        {"Range","slice_pair",typedIRRootLoopNeutral,"",false},
        {"Count","unsigned_count",typedIRRootLoopNeutral,"",false},
        {"Range","slice_pair",typedIRRootLoopNeutral,"",true},
        {"Range","",strings.Replace(typedIRRootLoopNeutral,"if flags&(1|2)!=1{continue}","if flags&(1|2)!=1{break}",1),"only checked unlabeled loop continue",false},
        {"Count","",strings.Replace(typedIRRootLoopNeutral,"if i==1{continue}","if i==1{i++;continue}",1),"loop induction cannot change in body",false},
        {"Range","",strings.Replace(typedIRRootLoopNeutral,"if flags&(1|2)!=1{continue}","if flags&(1|2)!=1{flags=1}",1),"loop induction and sampled descriptor/bound cannot be overwritten",false},
    }
    for _,probe:=range probes{mode:="local";if probe.fragment{mode="fragment"};t.Run(probe.method+"/"+probe.kind+"/"+mode+"/"+probe.reason,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{
            base:probe.source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
        })
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus","go.method/v1:example.test/base#Cursor."+probe.method,"--archive-admission-focus-cut-local-ir"}
        if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean loop diagnostic: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("checked loop diagnostic obtained generated project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=probe.fragment||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0{t.Fatal("different bounded loop source-only authority")}
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.CompleteRootCutCensus||!focus.RootCutsOnly||len(focus.CutDeclarations)!=1||focus.RootCutLocalIR==nil{t.Fatalf("different actual loop source census: %+v",focus)}
        ir:=focus.RootCutLocalIR
        if probe.reason!=""{
            if ir.Status!="refused"||!strings.Contains(ir.Failure,probe.reason)||ir.Instructions!=0||ir.Blocks!=0||len(ir.Loops)!=0||len(ir.CallbackCalls)!=0||ir.Fragment!=nil{t.Fatalf("different exact loop refusal: %+v",ir)}
            return
        }
        if ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.ProviderAuthority||ir.EmissionAuthority||len(ir.Calls)!=1||len(ir.CallbackCalls)!=1||len(ir.Loops)!=1{
            t.Fatalf("different actual private checked loop IR: %+v",ir)
        }
        loop,callback:=ir.Loops[0],ir.CallbackCalls[0]
        if loop.Kind!=probe.kind||loop.Key==0||loop.Sample==0||loop.Test==0||loop.Preheader==0||loop.Header==0||loop.Body==0||loop.Exit==0||loop.Latch==0||
            loop.NaturalTail==0||len(loop.ContinueBlocks)!=1||callback.JoinBlock!=loop.NaturalTail||!callback.CallerOwned||callback.ExecutionAuthority||callback.ResultUse!="guarded_error_return"{t.Fatal("different complete loop/callback continuation receipt",loop,callback)}
        if probe.kind=="slice_pair"{
            if loop.State==0||loop.Value==0||loop.Header!=loop.Latch||ir.Operations["range_init"]!=1||ir.Operations["range_next"]!=1{t.Fatal("missing exact paired range state")}
        }else if loop.State!=0||loop.Value!=0||loop.Header==loop.Latch||ir.Operations["range_init"]!=0||ir.Operations["range_next"]!=0{t.Fatal("different counted induction receipt")}
        if probe.fragment{if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked root loop control is private local IR only")||ir.Fragment.Rust!=""{t.Fatal("source loop acquired emitter authority",ir.Fragment)}}else if ir.Fragment!=nil{t.Fatal("loop source acquired fragment")}
    })}
}

func TestTypedIRArchiveRootCutCheckedLoopCopiedPhysical(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    source:=strings.Replace(typedIRRootLoopNeutral,"package base","package main",1)
    source=strings.Replace(source,"func Run(){var c Cursor;_ = c.Range(nil);_ = c.Count(nil)}","func receiver(Item)error{return nil}\nfunc main(){var c Cursor;_ = c.Range(receiver);_ = c.Count(receiver)}",1)
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    for _,method:=range []string{"Range","Count"}{t.Run(method,func(t *testing.T){
        var f *IRFunction
        for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name==method{if f!=nil{t.Fatal("ambiguous actual method")};f=candidate}}
        if f==nil||f.Decl==nil{t.Fatal("missing actual loop root")}
        info:=p.SourcePackage(f.Package).Info;origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing exact original checked method")}
        sources,e:=typedIRArchiveRootCutLoopSources(f.Decl,info);if e!=nil||len(sources)!=1{t.Fatal("checked loop source",e)}
        callbacks,e:=typedIRArchiveRootCutCallbackSources(f.Decl,info,origin.Type().(*types.Signature));if e!=nil||len(callbacks)!=1{t.Fatal("checked loop callback source",e)}
        points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
            out:=map[IRValueID]typedIRArchiveRootCutProducer{}
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{out[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
            return out
        }
        prove:=func()(*typedIRArchiveRootCutLoopPhysical,error){return typedIRArchiveRootCutLoopsPhysical(p,binding,f,info,sources,points(),&typedIRArchiveFocusBudget{})}
        physical,e:=prove();if e!=nil||len(physical.rows)!=1{t.Fatal("actual ordinary loop receipt",e)}
        row:=physical.rows[0]
        callbackProof:=func(loops *typedIRArchiveRootCutLoopPhysical)(typedIRArchiveRootCutCallbackRow,error){
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{if op.Op==IRCall{for call,src:=range callbacks{if op.Span==p.SpanNode(call){return typedIRArchiveRootCutCallbackPhysical(p,binding,f,info,src,block.ID,i,op,points(),nil,loops)}}}}}
            t.Fatal("missing actual checked callback call");return typedIRArchiveRootCutCallbackRow{},nil
        }
        cb,e:=callbackProof(physical);if e!=nil||cb.JoinBlock!=row.NaturalTail{t.Fatal("actual checked loop-tail callback",cb,e)}
        check:=func(label string,change,restore func(),why string){
            change();ordinary:=verifyTypedIR(p);_,rejected:=prove();restore();_,again:=prove()
            if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIR(p)!=nil{t.Fatalf("%s copied ordinary-valid loop contradiction not refused/restored: %v / %v / %v",label,ordinary,rejected,again)}
        }
        if method=="Range"{
            store:=f.Blocks[row.Body].Instrs[3];place:=&f.Places[store.Places[0]];saved:=place.Symbol
            var alternate IRSymbolID
            for _,id:=range f.Locals{if p.Symbols[id].Name=="other"{alternate=id}}
            if alternate==0||p.Symbols[alternate].Type!=place.Type{t.Fatal("missing independent same-type local range destination")}
            check("same-type unrelated current range destination",func(){place.Symbol=alternate},func(){place.Symbol=saved},"exact current range destination declarations and tuple bindings")
        }else{
            cmp:=&f.Blocks[row.Header].Instrs[2];saved:=append([]IRValueID(nil),cmp.Inputs...)
            check("swapped same-typed counted bound",func(){cmp.Inputs=[]IRValueID{saved[1],saved[0]}},func(){cmp.Inputs=saved},"exact count bound/induction sampled comparison")
            add:=&f.Blocks[row.Latch].Instrs[5];tok:=add.Token
            check("counted increment changed",func(){add.Token=token.SUB},func(){add.Token=tok},"exact fresh counted cell and increment/backedge")
        }
        cont:=&f.Blocks[row.ContinueBlocks[0]].Term;savedCont:=append([]IRBlockID(nil),cont.Targets...)
        check("continue bypasses latch",func(){cont.Targets=[]IRBlockID{row.Exit}},func(){cont.Targets=savedCont},"exact distinct loop arm and exit predecessors")
        var guardBlock IRBlockID
        for _,block:=range f.Blocks[1:]{if block.Term.Kind==IRBranch&&len(block.Term.Targets)==2&&block.Term.Targets[0]==row.ContinueBlocks[0]{guardBlock=block.ID}}
        if guardBlock==0{t.Fatal("missing actual checked continue guard")}
        gb:=&f.Blocks[guardBlock];cond:=&gb.Instrs[len(gb.Instrs)-1];originalToken:=cond.Token
        swappedToken:=token.EQL;if originalToken==token.EQL{swappedToken=token.NEQ}
        check("copied continue comparison token",func(){cond.Token=swappedToken},func(){cond.Token=originalToken},"exact continue guard checked scalar token/operand sample")
        cp:=points()[cond.Inputs[1]];if cp.op.Op==IRConvert{cp=points()[cp.op.Inputs[0]]}
        if cp.op.Op!=IRConst||cp.block!=guardBlock{t.Fatal("missing actual continue constant source")}
        k:=&f.Blocks[cp.block].Instrs[cp.index];savedConstant:=k.Constant
        check("copied continue comparison constant",func(){k.Constant=constant.MakeInt64(7)},func(){k.Constant=savedConstant},"exact continue guard checked scalar token/operand sample")
        no:=f.Blocks[guardBlock].Term.Targets[1];falseContinue:=&f.Blocks[no].Term;originalFalse:=append([]IRBlockID(nil),falseContinue.Targets...)
        check("continue false arm bypasses next lexical statement",func(){falseContinue.Targets=[]IRBlockID{row.NaturalTail}},func(){falseContinue.Targets=originalFalse},"exact source continue and natural loop tail/closed region")
        tail:=&f.Blocks[row.NaturalTail].Term;savedTail:=append([]IRBlockID(nil),tail.Targets...)
        check("natural body tail bypasses latch",func(){tail.Targets=[]IRBlockID{row.Exit}},func(){tail.Targets=savedTail},"exact distinct loop arm and exit predecessors")
        // Retain the previously checked independent loop proof and
        // explicitly rejoin the changed callback false continuation.
        falseTerm:=&f.Blocks[cb.FalseBlock].Term;previous:=append([]IRBlockID(nil),falseTerm.Targets...)
        falseTerm.Targets=[]IRBlockID{row.Latch};ordinary:=verifyTypedIR(p);_,rejected:=callbackProof(physical)
        falseTerm.Targets=previous;_,restored:=callbackProof(physical)
        if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),"exact callback false lexical continuation/CFG predecessors")||restored!=nil||verifyTypedIR(p)!=nil{t.Fatalf("copied loop tail callback false jump: %v / %v / %v",ordinary,rejected,restored)}
    })}
}
