package compiler

import (
    "encoding/json"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Real selected checked neutral receiver method, exact named error
// return slots, direct source index and an explicit typed imported
// error-read cut. This gate observes generated source only; the
// refusal cut and generated library are never compiled/executed here.
func TestTypedIRFocusedRootCutNamedErrorResultSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const base=`package base
import "errors"
var ErrBroken = errors.New("broken")
`
    const middle=`package middle
import "example.test/base"
type Cursor struct {data []byte; offset int}
func(c *Cursor) update(v int,ok bool){if ok{c.offset=v}}
func(c *Cursor) Probe(i int)(v byte,err error){
    data:=c.data
    if i<0{return 0,base.ErrBroken}
    v=data[c.offset+i]
    c.update(c.offset+i,true)
    return v,nil
}
func Value(){var c Cursor; _,_=c.Probe(0)}
`
    for _,row:=range []struct{name,middle string;emit bool}{
        {"named-error",middle,true},
        {"bare-return",strings.Replace(middle,"return v,nil","return",1),false},
        {"extra-named-error-store",strings.Replace(middle,"return v,nil","err=nil;return v,nil",1),false},
        {"unnamed-result",strings.Replace(strings.Replace(middle,"(v byte,err error)","(byte,error)",1),"v=data[c.offset+i]","v:=data[c.offset+i]",1),false},
        {"error-not-last",strings.Replace(strings.Replace(strings.Replace(middle,"(v byte,err error)","(err error,v byte)",1),"return 0,base.ErrBroken","return base.ErrBroken,0",1),"return v,nil","return nil,v",1),false},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{base:base,middle:row.middle,
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.method/v1:example.test/middle#Cursor.Probe"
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
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual source-only root stop %d %s",got,raw)}
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private root emitted ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||admission.DiagnosticFocus!=root||
                !admission.DiagnosticFocusCutLocalIR||!admission.DiagnosticFocusCutFragment||admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment||
                report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
                t.Fatal("source-only root acquired ordinary graph authority")}
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||!checked.Complete||!checked.CensusOnly{t.Fatal("missing actual selected checked source")}
            focus:=checked.FocusedSourceCalls
            if focus==nil||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
                len(focus.Bodies)!=1||focus.Bodies[0].ID!=root||len(focus.CutDeclarations)!=1{t.Fatal("different exact checked root cuts")}
            ir:=focus.RootCutLocalIR
            if ir==nil||ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority||
                len(ir.ReadIndexes)!=1||len(ir.ErrorReads)!=1||len(ir.Calls)!=1||ir.Fragment==nil{
                t.Fatalf("different actual verified root read IR: %+v",ir)}
            frag:=ir.Fragment
            if (frag.Status=="fragment_rendered")!=row.emit{t.Fatalf("different actual source named error result render admission: %s %s",frag.Status,frag.Failure)}
            if !row.emit{
                if frag.Status!="refused"||frag.Failure==""||frag.Rust!=""||frag.NamedErrorResult!=nil||len(frag.ErrorReadCuts)!=0{
                    t.Fatal("refused emitter acquired source/typed result authority")}
                return
            }
            result:=frag.NamedErrorResult
            if result==nil||result.ResultIndex!=1||result.Symbol==0||result.Type==0||result.InitialBlock==0||
                len(result.Returns)!=2||len(frag.ErrorReadCuts)!=1||len(frag.Cuts)!=1||len(frag.Results)!=2||
                frag.Results[0].GoType!="byte"||frag.Results[1].GoType!="error"||frag.Results[1].RustType!="crate::go_root_cut_abi::RootCutError"{
                t.Fatal("different exact actual private named error result ABI")}
            kinds:=map[string]int{}
            for _,ret:=range result.Returns{
                kinds[ret.Kind]++
                if ret.ResultSymbol!=result.Symbol||ret.Place==0||ret.Value==0||!ret.Source.Known||!ret.ErrorSource.Known{
                    t.Fatal("different actual physical named result store receipt")}
                if ret.Kind=="canonical_nil"&&ret.ErrorReadSymbol!=0||ret.Kind=="independent_error_read"&&ret.ErrorReadSymbol!=ir.ErrorReads[0].Symbol{
                    t.Fatal("different actual error source return origin")}
            }
            var initial IRValueID
            slots:=map[string]string{}
            for _,op:=range ir.InstructionRows{
                if op.Block==result.InitialBlock&&op.Index==result.InitialStore&&op.Op=="store"&&len(op.Inputs)==1{initial=op.Inputs[0]}
            }
            for _,pl:=range ir.PlaceRows{
                if pl.Name=="v"||pl.Name=="err"{
                    candidate:=fmt.Sprintf("v_%d_%s",pl.Symbol,name(pl.Name))
                    if pl.Symbol==0||slots[pl.Name]!=""&&slots[pl.Name]!=candidate{t.Fatal("different actual neutral result symbol")}
                    slots[pl.Name]=candidate
                }
            }
            ordered:=[]string{slots["v"],slots["err"]}
            if e:=typedIRFocusedRootCutRenderedErrorReturns(frag.Rust,frag.RustSHA256,result,ordered,initial,ir.Blocks);e!=nil{t.Fatal(e)}
            initialPC:=fmt.Sprintf("let mut pc: u32 = %d;",result.InitialBlock)
            alternate:=IRBlockID(1);if alternate==result.InitialBlock{alternate=2}
            if int(alternate)>ir.Blocks||strings.Count(frag.Rust,initialPC)!=1{t.Fatal("missing exact actual named-result dispatch entry")}
            badEntry:=strings.Replace(frag.Rust,initialPC,fmt.Sprintf("let mut pc: u32 = %d;",alternate),1)
            if badEntry==frag.Rust||typedIRFocusedRootCutRenderedErrorReturns(badEntry,externalSHA([]byte(badEntry)),result,ordered,initial,ir.Blocks)==nil{
                t.Fatal("changed initial dispatch arm retained named error return authority")
            }
            for _,changed:=range typedIRRootCutMalformedDelimiters(t,frag.Rust){if typedIRFocusedRootCutRenderedErrorReturns(changed,externalSHA([]byte(changed)),result,ordered,initial,ir.Blocks)==nil{t.Fatal("malformed raw dispatch delimiter retained named return authority")}}
            movedWildcard:=typedIRRootCutMoveWildcardFirst(t,frag.Rust)
            if typedIRFocusedRootCutRenderedErrorReturns(movedWildcard,externalSHA([]byte(movedWildcard)),result,ordered,initial,ir.Blocks)==nil{t.Fatal("wildcard before numbered arms retained named return authority")}
            actual,outer,e:=typedIRFocusedRootCutDispatchLines(frag.Rust,ir.Blocks,result.InitialBlock);if e!=nil{t.Fatal(e)}
            expectedBlocks:=map[IRBlockID][]string{};var expectedOutside []string
            for block,lines:=range actual{for _,line:=range lines{expectedBlocks[block]=append(expectedBlocks[block],line.raw)}}
            for _,line:=range outer{expectedOutside=append(expectedOutside,line.raw)}
            if e=typedIRFocusedRootCutVerifyWholeDispatch(frag.Rust,frag.RustSHA256,result.InitialBlock,expectedBlocks,expectedOutside);e!=nil{t.Fatal(e)}
            var cutValue IRValueID
            var cutBlock IRBlockID
            for _,ret:=range result.Returns{if ret.Kind=="independent_error_read"{cutValue=ret.Value;cutBlock=ret.Block}}
            sample:=fmt.Sprintf("t_%d = Cut::read_error_%d();",cutValue,ir.ErrorReads[0].Symbol)
            if strings.Count(frag.Rust,sample)!=1{t.Fatal("missing exact checked named sampled reader control")}
            bypass:=strings.Replace(frag.Rust,sample,"continue;\n"+sample,1)
            if typedIRFocusedRootCutVerifyWholeDispatch(bypass,externalSHA([]byte(bypass)),result.InitialBlock,expectedBlocks,expectedOutside)==nil{t.Fatal("continue before named sampled error return retained whole dispatch authority")}
            expectedReturn:="return ("+ordered[0]+".load(), "+ordered[1]+".load());"
            wrongReturn:="return ("+ordered[0]+".load(), crate::go_root_cut_abi::RootCutError::Nil);"
            wrongStore:=fmt.Sprintf("(%s).store((t_%d).clone());",ordered[1],cutValue)
            for _,change:=range [][2]string{{expectedReturn,wrongReturn},{wrongStore,fmt.Sprintf("(%s).store((t_%d).clone());",ordered[1],initial)},{wrongStore,wrongStore+"\n"+ordered[1]+" = crate::go_memory::Place::new(<crate::go_root_cut_abi::RootCutError>::default());"},{wrongStore,"if false {\n"+wrongStore+"\n}"},{wrongStore,"/*\n"+wrongStore+"\n*/"},{expectedReturn,"/*\n"+expectedReturn+"\n*/"},{fmt.Sprintf("t_%d = Cut::read_error_%d();",cutValue,ir.ErrorReads[0].Symbol),fmt.Sprintf("/*\nt_%d = Cut::read_error_%d();\n*/",cutValue,ir.ErrorReads[0].Symbol)}}{
                lines:=strings.Split(frag.Rust,"\n");inBlock:=false;changedCount:=0
                for i,line:=range lines{
                    trim:=strings.TrimSpace(line)
                    if strings.HasSuffix(trim," => {"){inBlock=trim==fmt.Sprintf("%d => {",cutBlock)}
                    if inBlock&&trim==change[0]{lines[i]=strings.Replace(line,change[0],change[1],1);changedCount++}
                }
                if changedCount!=1{t.Fatal("missing unique actual emitted error-read return/store mutation source")}
                changed:=strings.Join(lines,"\n")
                if e:=typedIRFocusedRootCutRenderedErrorReturns(changed,externalSHA([]byte(changed)),result,ordered,initial,ir.Blocks);e==nil{t.Fatal("wrong emitted named error return/store was accepted")}
            }
            cut:=frag.ErrorReadCuts[0]
            if kinds["canonical_nil"]!=1||kinds["independent_error_read"]!=1||cut.Calls!=1||cut.Symbol!=ir.ErrorReads[0].Symbol||
                cut.Declaration!=ir.ErrorReads[0].Declaration||cut.Result!=frag.Results[1]||!cut.NeedsIndependentImplementation||
                strings.Count(frag.Rust,"Cut::"+cut.RustName+"()")!=1||
                !strings.Contains(frag.CutTraitRust,"fn "+cut.RustName+"() -> crate::go_root_cut_abi::RootCutError;")||
                !strings.Contains(frag.Rust,"crate::go_root_cut_abi::RootCutError::Nil")||!frag.ErrorNilnessOnly||!frag.FullRootControl||
                frag.CutImplementationAuthority||frag.ApplicationAuthority||frag.FullGoLayout||
                frag.RustSHA256!=externalSHA([]byte(frag.Rust))||frag.CutTraitSHA256!=externalSHA([]byte(frag.CutTraitRust)){
                t.Fatal("different actual explicit typed error-read cut or named nil result source scope")}
        })
    }
}

// Move only the canonical default arm; all numbered arm bodies and
// digest inputs remain otherwise unchanged.
func typedIRRootCutMoveWildcardFirst(t *testing.T,raw string)string{
    t.Helper()
    wildcard:=`_ => unreachable!("invalid Go IR program counter"),`+"\n"
    first:="\n1 => {\n"
    if strings.Count(raw,wildcard)!=1||strings.Count(raw,first)!=1{t.Fatal("missing unique actual dispatch wildcard/first numbered arm")}
    changed:=strings.Replace(raw,wildcard,"",1)
    return strings.Replace(changed,first,"\n"+wildcard+"1 => {\n",1)
}

func typedIRRootCutMalformedDelimiters(t *testing.T,raw string)[]string{
    t.Helper()
    changes:=[][2]string{
        {"\nmatch pc {\n","\nmatch pc { \"extra\"\n"},
        {"\nloop {\n","\nloop { \"extra\"\n"},
        {"\n1 => {\n","\n+1 => {\n"},
        {"\n}\n2 => {\n","\n} \"extra\"\n2 => {\n"},
    }
    out:=[]string{}
    for _,pair:=range changes{if strings.Count(raw,pair[0])!=1{t.Fatal("missing unique exact raw dispatch delimiter")};out=append(out,strings.Replace(raw,pair[0],pair[1],1))}
    return out
}

// Actual checked source/IR named-return frame, isolated to the one
// private rendering body. This tests the production post-render
// boundary, not imported-error source admission (the source test above
// measures that separately). No CLI flag or mutable global injection.
func TestTypedIRFocusedRootCutNamedErrorRenderBoundary(t *testing.T){
    const source=`package main
type Cursor struct{}
func(c *Cursor) Probe(i int)(v int,err error){
    if i<0{return 0,nil}
    return i,nil
}
func main(){var c Cursor;_,_=c.Probe(1)}
`
    p:=diagnosticCheckedCommand(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,frame:=range p.Functions{if p.Symbols[frame.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual checked named frame")};f=frame}}
    if f==nil||f.Receiver==0||len(f.Results)!=2||f.Entry==0{t.Fatal("missing actual checked named receiver frame")}
    errSymbol:=f.Results[1];errorType:=p.Symbols[errSymbol].Type
    if !types.Identical(p.Types[errorType].Go,types.Universe.Lookup("error").Type()){t.Fatal("different actual named result type")}
    shell:=*p;shell.Entry=0;shell.InitPackages=nil;shell.Functions=[]*IRFunction{f}
    shell.Packages=append([]IRPackage(nil),p.Packages...)
    for j:=range shell.Packages{shell.Packages[j].InitFunction=0;shell.Packages[j].InitFuncs=nil}
    if e=verifyTypedIRFunction(&shell,f);e!=nil{t.Fatal("actual isolated checked frame",e)}
    proof:=&typedIRFocusedRootCutNamedErrorResult{ResultIndex:1,Symbol:errSymbol,Type:errorType,InitialStore:-1}
    points:=map[IRValueID]IRInstr{}
    for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{for _,v:=range op.Results{points[v]=op}}}
    for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
        if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
        pl:=f.Places[op.Places[0]];if pl.Kind!=IRPlaceSymbol||pl.Symbol!=errSymbol{continue}
        v:=op.Inputs[0];zero,ok:=points[v]
        if !ok||zero.Op!=IRZero||f.Values[v].Type!=errorType{t.Fatal("different actual canonical named nil sample")}
        if b.Term.Kind==IRReturn&&op.Span==b.Term.Span{
            source:=typedIRArchiveLocalIRSpan{Known:true,Start:op.Span.Start,End:op.Span.End}
            expr:=typedIRArchiveLocalIRSpan{Known:true,Start:zero.Span.Start,End:zero.Span.End}
            proof.Returns=append(proof.Returns,typedIRFocusedRootCutErrorReturn{Source:source,ErrorSource:expr,Kind:"canonical_nil",
                Block:b.ID,Instruction:at,ResultSymbol:errSymbol,Place:pl.ID,Value:v})
        }else{
            if b.ID!=f.Entry||proof.InitialStore!=-1{t.Fatal("different actual named initialization")}
            proof.InitialBlock=b.ID;proof.InitialStore=at
        }
    }}
    if proof.InitialBlock!=f.Entry||proof.InitialStore<0||len(proof.Returns)!=2{t.Fatal("different actual checked named return roster")}
    r:=&typedIRFocusedRootCutFragment{p:&shell,f:f,errors:map[IRTypeID]bool{errorType:true},rendered:map[typedIRFocusedRootCutSite]bool{}}
    emitter:=irRustEmitter{p:&shell,fn:f,focusedRootCutFragment:r}
    calls:=0
    good,e:=typedIRFocusedRootCutRenderChecked(emitter,f,proof,func()(string,error){calls++;return emitter.function(f)})
    if e!=nil||good==nil||good.Rust==""||good.NamedErrorResult!=proof||calls!=1{t.Fatal("actual checked frame render refused",e)}
    sample:=fmt.Sprintf("t_%d = crate::go_root_cut_abi::RootCutError::Nil;",proof.Returns[0].Value)
    if strings.Count(good.Rust,sample)!=1{t.Fatal("missing unique actual named sampled assignment")}
    refused,e:=typedIRFocusedRootCutRenderChecked(emitter,f,proof,func()(string,error){
        calls++;raw,e:=emitter.function(f);if e!=nil{return "",e}
        if raw!=good.Rust{t.Fatal("different actual fresh private render baseline")}
        return strings.Replace(raw,sample,"continue;\n"+sample,1),nil
    })
    if e==nil||refused!=nil||calls!=2{t.Fatal("production named render boundary published bypassed source/result receipt",e,refused)}
}

func TestTypedIRFocusedRootCutVoidRenderBoundary(t *testing.T){
    // Actual verified ordinary result-free method with two direct
    // source calls to one explicitly sealed independent cut.
    const source=`package main
type Cursor struct{}
func cut(v int){println(v)}
func(c *Cursor) Probe(i int){
    if i<0{cut(i);return}
    cut(i+1)
}
func main(){var c Cursor;c.Probe(1)}
`
    p:=diagnosticCheckedCommand(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,frame:=range p.Functions{if p.Symbols[frame.Symbol].Name=="Probe"{if f!=nil{t.Fatal("duplicate actual checked void frame")};f=frame}}
    if f==nil||f.Receiver==0||len(f.Results)!=0||f.Entry==0{t.Fatal("missing actual checked result-free receiver")}
    shell:=*p;shell.Entry=0;shell.InitPackages=nil;shell.Functions=[]*IRFunction{f}
    shell.Packages=append([]IRPackage(nil),p.Packages...)
    for j:=range shell.Packages{shell.Packages[j].InitFunction=0;shell.Packages[j].InitFuncs=nil}
    if e=verifyTypedIRFunction(&shell,f);e!=nil{t.Fatal("actual isolated checked result-free frame",e)}
    // The actual root body and direct-call instruction/identity are
    // verified before creating this private rendering-boundary test
    // scope. No archive startup or real provider implementation.
    cuts:=map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{}
    originals:=map[typedIRFocusedRootCutSite]IRInstr{}
    var target *types.Func
    var branch *IRTerminator
    for _,block:=range f.Blocks[1:]{
        if block.Term.Kind==IRBranch{
            if branch!=nil||len(block.Term.Targets)!=2||len(block.Term.Inputs)!=1{t.Fatal("different actual unique branch")}
            copy:=block.Term;branch=&copy
        }
        for at,i:=range block.Instrs{
            if i.Op!=IRCall{continue}
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Name!="cut"||len(i.Inputs)!=1||len(i.Results)!=0||i.Callee!=0{t.Fatal("different checked direct void cut")}
            object,ok:=p.Symbols[i.Symbol].Object.(*types.Func)
            if !ok||target!=nil&&object!=target{t.Fatal("different actual checked cut identity")};target=object
            site:=typedIRFocusedRootCutSite{block.ID,at}
            cuts[site]=typedIRFocusedRootCutBinding{abi:typedIRFocusedRootCutABI{Symbol:i.Symbol,Instance:i.Instance,RustName:"cut_void"},target:target}
            copy:=i
            if i.Inputs!=nil{copy.Inputs=append([]IRValueID{},i.Inputs...)}
            if i.Results!=nil{copy.Results=append([]IRValueID{},i.Results...)}
            if i.Places!=nil{copy.Places=append([]IRPlaceID{},i.Places...)}
            if i.FieldPath!=nil{copy.FieldPath=append([]int{},i.FieldPath...)}
            originals[site]=copy
        }
    }
    if len(cuts)!=2||branch==nil{t.Fatal("missing actual checked direct-call and branch roster")}
    newEmitter:=func()irRustEmitter{
        r:=&typedIRFocusedRootCutFragment{p:&shell,f:f,cutCalls:cuts,original:originals,rendered:map[typedIRFocusedRootCutSite]bool{}}
        return irRustEmitter{p:&shell,fn:f,focusedRootCutFragment:r}
    }
    emitter:=newEmitter();calls:=0
    good,e:=typedIRFocusedRootCutRenderChecked(emitter,f,nil,func()(string,error){calls++;return emitter.function(f)})
    if e!=nil||good==nil||good.Rust==""||good.NamedErrorResult!=nil||calls!=1{t.Fatal("actual checked void render boundary refused",e)}
    original:=fmt.Sprintf("pc = if %s { %d } else { %d };",emitter.value(branch.Inputs[0]),branch.Targets[0],branch.Targets[1])
    changed:=fmt.Sprintf("pc = if %s { %d } else { %d };",emitter.value(branch.Inputs[0]),branch.Targets[1],branch.Targets[0])
    if original==changed||strings.Count(good.Rust,original)!=1||strings.Count(good.Rust,"Cut::cut_void(")!=2{t.Fatal("missing actual rendered void branch/cut source")}
    emitter=newEmitter()
    refused,e:=typedIRFocusedRootCutRenderChecked(emitter,f,nil,func()(string,error){
        calls++;raw,e:=emitter.function(f);if e!=nil{return "",e}
        if raw!=good.Rust{t.Fatal("different actual fresh result-free render baseline")}
        return strings.Replace(raw,original,changed,1),nil
    })
    if e==nil||refused!=nil||calls!=2{t.Fatal("production void render boundary emitted retargeted branch source receipt",e,refused)}
}
