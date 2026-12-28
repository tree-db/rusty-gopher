package compiler

import(
    "encoding/json"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const typedIRRootCallbackNeutralBase = `package base
type Item struct { Offset uint64; Length uint32 }
type Cursor struct{ active bool }
func(c *Cursor) touch(x Item){}
func(c *Cursor) Visit(fn,other func(Item)error,a,b Item)error{
    c.touch(a)
    if err:=fn(a);err!=nil{return err}
    return other(b)
}
func Run(){var c Cursor;var a,b Item;_ = c.Visit(nil,nil,a,b)}
`

func TestTypedIRArchiveRootCutCallerCallbackLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    const root="go.method/v1:example.test/base#Cursor.Visit"
    probes:=[]struct{name,source,reason string;fragment bool}{
        {"exact",typedIRRootCallbackNeutralBase,"",false},
        {"fragment-refused",typedIRRootCallbackNeutralBase,"",true},
        {"reassigned-formal",strings.Replace(typedIRRootCallbackNeutralBase,"    if err:=fn(a);","    fn=other\n    if err:=fn(a);",1),"caller callback formal reassignment, alias or escape",false},
        {"aliased-formal",strings.Replace(typedIRRootCallbackNeutralBase,"    if err:=fn(a);","    alias:=fn\n    if err:=alias(a);",1),"exact checked indirect caller formal only",false},
        {"discarded-error",strings.Replace(typedIRRootCallbackNeutralBase,"    if err:=fn(a);err!=nil{return err}","    fn(a)",1),"callback error result must be directly returned or exactly nil-guarded",false},
        {"not-record",strings.Replace(typedIRRootCallbackNeutralBase,"type Item struct { Offset uint64; Length uint32 }","type Item uint64",1),"one concrete record to canonical error callback signature",false},
    }
    for _,probe:=range probes{t.Run(probe.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{
            base:probe.source,
            middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
            main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n",
        })
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
        if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean callback diagnostic: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("caller callback diagnostic obtained generated project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticFocusCutLocalIR||a.DiagnosticFocusCutFragment!=probe.fragment||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0{
            t.Fatal("different bounded callback source-only authority")
        }
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.CompleteRootCutCensus||!focus.RootCutsOnly||len(focus.CutDeclarations)!=1||focus.RootCutLocalIR==nil{t.Fatalf("different actual callback root source census: %+v",focus)}
        ir:=focus.RootCutLocalIR
        if probe.reason!=""{
            if ir.Status!="refused"||!strings.Contains(ir.Failure,probe.reason)||ir.Instructions!=0||ir.Blocks!=0||len(ir.CallbackCalls)!=0||ir.Fragment!=nil{
                t.Fatalf("different exact caller callback refusal: %+v",ir)
            }
            return
        }
        if ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.ProviderAuthority||ir.EmissionAuthority||len(ir.Calls)!=1||len(ir.CallbackCalls)!=2||
            ir.CallbackCalls[0].ResultUse!="guarded_error_return"||ir.CallbackCalls[1].ResultUse!="direct_error_return"||
            ir.CallbackCalls[0].FormalSymbol==ir.CallbackCalls[1].FormalSymbol||ir.CallbackCalls[0].ArgumentValue==ir.CallbackCalls[1].ArgumentValue{
            t.Fatalf("different actual private ordinary callback IR: %+v",ir)
        }
        for _,row:=range ir.CallbackCalls{
            if !row.CallerOwned||row.ExecutionAuthority||row.Signature!="func(example.test/base.Item) error"||row.CalleePlace==0||row.CalleeValue==0||row.ArgumentPlace==0||row.Result==0||row.Site.Kind!="indirect"{
                t.Fatal("different exact private caller-owned typed function proof",row)
            }
        }
        if probe.fragment{
            if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked caller-owned callbacks are private local IR only")||ir.Fragment.Rust!=""{
                t.Fatalf("private callback obtained emitter grant: %+v",ir.Fragment)
            }
        }else if ir.Fragment!=nil{t.Fatal("local IR-only callback received fragment")}
    })}
}

func TestTypedIRArchiveRootCutCallerCallbackCopiedPhysical(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    source:=strings.Replace(typedIRRootCallbackNeutralBase,"package base","package main",1)
    source=strings.Replace(source,"func Run(){var c Cursor;var a,b Item;_ = c.Visit(nil,nil,a,b)}",
        "func alpha(Item)error{return nil}\nfunc beta(Item)error{return nil}\nfunc main(){var c Cursor;var a,b Item;_ = c.Visit(alpha,beta,a,b)}",1)
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="Visit"{if f!=nil{t.Fatal("ambiguous root")};f=candidate}}
    if f==nil||f.Decl==nil||len(f.Params)!=4{t.Fatal("missing actual checked callback root")}
    info:=p.SourcePackage(f.Package).Info
    origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing exact checked root source")}
    sig:=origin.Type().(*types.Signature)
    sources,e:=typedIRArchiveRootCutCallbackSources(f.Decl,info,sig);if e!=nil||len(sources)!=2{t.Fatal("actual checked source callback proof",e)}
    fresh:=func()map[IRValueID]typedIRArchiveRootCutProducer{
        rows:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,v:=range op.Results{rows[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
        return rows
    }
    prove:=func()([]typedIRArchiveRootCutCallbackRow,error){
        points:=fresh();rows:=[]typedIRArchiveRootCutCallbackRow{}
        for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
            if op.Op!=IRCall{continue}
            for call,s:=range sources{
                if op.Span!=p.SpanNode(call){continue}
                row,e:=typedIRArchiveRootCutCallbackPhysical(p,binding,f,info,s,block.ID,i,op,points,nil)
                if e!=nil{return nil,e};rows=append(rows,row)
            }
        }}
        if len(rows)!=2{t.Fatal("different source/physical callback roster")}
        return rows,typedIRArchiveRootCutCallbackStorage(p,f,rows)
    }
    rows,e:=prove();if e!=nil||len(rows)!=2||rows[0].ResultUse!="guarded_error_return"||rows[1].ResultUse!="direct_error_return"{t.Fatal("exact actual ordinary callback proof",rows,e)}
    guarded,returned:=rows[0],rows[1]
    check:=func(label string,change func(),restore func(),why string){
        change();ordinary:=verifyTypedIR(p);_,rejected:=prove();restore();_,again:=prove()
        if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIR(p)!=nil{
            t.Fatalf("%s copied actual ordinary-valid callback contradiction not refused/restored: %v / %v / %v",label,ordinary,rejected,again)
        }
    }
    // Source-identical places for distinct same-signature formals and
    // distinct equal-record arguments must not acquire the wrong slots.
    fnPlace:=&f.Places[guarded.CalleePlace];savedFn:=fnPlace.Symbol
    check("same-type alternate callback formal",func(){fnPlace.Symbol=returned.FormalSymbol},func(){fnPlace.Symbol=savedFn},"sampled caller callback formal")
    argPlace:=&f.Places[guarded.ArgumentPlace];savedArg:=argPlace.Symbol
    check("same-type alternate record argument",func(){argPlace.Symbol=f.Places[returned.ArgumentPlace].Symbol},func(){argPlace.Symbol=savedArg},"record operand sample/order")
    block:=&f.Blocks[guarded.Block]
    pred:=&block.Instrs[len(block.Instrs)-1];savedToken:=pred.Token
    if pred.Op!=IRIsNil||savedToken!=token.NEQ{t.Fatal("missing actual canonical callback error predicate")}
    check("stale guard predicate",func(){pred.Token=token.EQL},func(){pred.Token=savedToken},"nonnil callback guard predicate")
    savedTargets:=append([]IRBlockID(nil),block.Term.Targets...)
    check("swapped guard arms",func(){block.Term.Targets=[]IRBlockID{savedTargets[1],savedTargets[0]}},func(){block.Term.Targets=savedTargets},"callback false continuation and true return arm")
    // Earlier sampled same-signature callback SSA dominates the later
    // continuation, so ordinary verification need not reject this copy.
    later:=&f.Blocks[returned.Block].Instrs[returned.Instruction];savedCallee:=later.Callee
    check("stale earlier same-type callee extra use",func(){later.Callee=guarded.CalleeValue},func(){later.Callee=savedCallee},"unproved physical caller callback: exact sole caller callback sample, operand and error result uses")
}
