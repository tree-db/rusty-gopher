package compiler

import (
    "encoding/json"
    "go/ast"
    "go/token"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveFocusedScalarStockSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const header=`package base
import("bytes";"encoding/binary")
`
    const one=`func Probe(a,b []byte)int{
    if len(a)==2&&len(b)==2{
        x:=binary.LittleEndian.Uint16(a);y:=binary.LittleEndian.Uint16(b)
        if x<y{return -1};if x>y{return 1};return 0
    }
    return bytes.Compare(a,b)
}
`
    const two=`func Probe(a,b []byte)int{
    if len(a)>=4&&len(b)>=8{
        x:=binary.BigEndian.Uint32(a);y:=binary.BigEndian.Uint64(b)
        if x==0&&y!=0{return 1}
    }
    return bytes.Compare(a,b)
}
`
    for _,row:=range []struct{name,source string;pass bool;calls int;order string}{
        {"little-width2",one,true,3,"from_le_bytes"},
        {"mixed-width4-8",two,true,3,"from_be_bytes"},
        {"insufficient-guard",strings.Replace(one,"len(a)==2","len(a)==1",1),false,0,""},
        {"missing-one-guard",strings.Replace(one,"len(a)==2&&len(b)==2","len(a)==2",1),false,0,""},
        {"descriptor-write",strings.Replace(one,"x:=binary.LittleEndian.Uint16(a)","a[0]=7;x:=binary.LittleEndian.Uint16(a)",1),false,0,""},
        {"local-descriptor-reassignment",strings.Replace(one,"x:=binary.LittleEndian.Uint16(a)","a=b;x:=binary.LittleEndian.Uint16(a)",1),false,0,""},
        {"unproved-stock-operation",strings.Replace(one,"bytes.Compare(a,b)","bytes.Index(a,b)",1),false,0,""},
        {"unproved-method-value",strings.Replace(one,"x:=binary.LittleEndian.Uint16(a)","bound:=binary.LittleEndian.Uint16;x:=bound(a)",1),false,0,""},
    }{
        t.Run(row.name,func(t *testing.T){
            app:=archiveTestMakeFixture(t,archiveTestVariation{
                base:header+row.source,middle:"package middle\nimport \"example.test/base\"\nfunc Value(){_ = base.Probe(nil,nil)}\n",
                main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
            work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
            const root="go.func/v1:example.test/base#Probe"
            args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
                "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
                "--archive-admission-focus",root,"--archive-admission-local-body","--archive-admission-local-fragment"}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
            log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            oldStderr:=os.Stderr;got:=0
            func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
            if e=log.Close();e!=nil{t.Fatal(e)}
            raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
            var reject Reject
            if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit focused local fragment report-only observation; normal source preflight complete"{
                t.Fatalf("different source-only mixed scalar local result: %d %s",got,raw)
            }
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private scalar observer emitted ordinary project")}
            raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
            admission:=report.ArchiveAdmission
            if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
                report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0{
                t.Fatal("private scalar source obtained ordinary authority")
            }
            checked:=admission.DiagnosticCheckedSource
            if checked==nil||checked.FocusedSourceCalls==nil{if row.pass{t.Fatal("missing actual private source observation")};return}
            focus:=checked.FocusedSourceCalls
            ir:=focus.LocalBody
            if !row.pass{
                if ir!=nil&&(ir.Status=="local_ir_checked"||ir.ScalarStock!=nil||ir.Fragment!=nil&&ir.Fragment.Status=="fragment_rendered"){
                    t.Fatal("unsupported scalar stock source obtained private IR or emitter authority")
                }
                return
            }
            if ir==nil||ir.Status!="local_ir_checked"||ir.StartupExpanded||ir.EmissionAuthority||ir.ScalarStock==nil||
                !ir.ScalarStock.ReadOnly||ir.ScalarStock.StartupAuthority||ir.ScalarStock.EmissionAuthority||
                len(ir.Calls)!=row.calls||len(ir.ScalarStock.Calls)!=row.calls||ir.Operations["method_ref"]!=2||ir.Fragment==nil||
                ir.Fragment.Status!="fragment_rendered"||ir.Fragment.ScalarStockReceipt==nil{
                if ir==nil{t.Fatal("missing actual scalar stock root")};t.Fatalf("different actual scalar stock root/fragment: %s %s %+v",ir.Status,ir.Failure,ir.Fragment)
            }
            frag:=ir.Fragment.ScalarStockReceipt
            if frag.StartupAuthority||frag.ApplicationAuthority||frag.RustSHA256!=externalSHA([]byte(frag.Rust))||
                frag.TypesRustSHA256!=externalSHA([]byte(frag.TypesRust))||len(frag.Params)!=2||len(frag.Results)!=1||
                frag.Results[0].RustType!="i64"||strings.Count(frag.Rust,row.order)!=2||!strings.Contains(frag.Rust,"__rg_ord")||
                len(frag.Physical.Calls)!=row.calls{t.Fatal("different actual mixed stock scalar source/ABI")}
        })
    }
}

func TestTypedIRArchiveScalarStockGuardPhysicalIdentity(t *testing.T){
    const source=`package main
func guarded(a,b []byte) int { if len(a)==2&&len(b)>=2{return 1};return 0 }
func main(){println(guarded(nil,nil))}
`
    p:=diagnosticCheckedCommand(t,source)
    bindings,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,bindings);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,x:=range p.Functions{if p.Symbols[x.Symbol].Name=="guarded"{if f!=nil{t.Fatal("duplicate actual guard frame")};f=x}}
    if f==nil||f.Body==nil{t.Fatal("missing actual checked guard frame")}
    info:=p.SourcePackage(f.Package).Info
    var guard *ast.IfStmt
    ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.IfStmt);ok{if guard!=nil{t.Fatal("duplicate actual guard source")};guard=x};return true})
    if guard==nil{t.Fatal("missing actual checked guard source")}
    var outer,logical *IRBlock
    var compare *IRInstr
    for j:=1;j<len(f.Blocks);j++{
        b:=&f.Blocks[j]
        if b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(guard){outer=b}
        if b.Term.Kind==IRBranch&&b.Term.Span==p.SpanNode(guard.Cond){logical=b}
        for k:=range b.Instrs{op:=&b.Instrs[k];if op.Op==IRBinary&&op.Token==token.EQL{compare=op}}
    }
    if outer==nil||logical==nil||compare==nil||len(outer.Term.Targets)!=2||len(logical.Term.Targets)!=2{t.Fatal("missing actual physical short circuit and source branch")}
    trueTarget:=outer.Term.Targets[0]
    prove:=func()bool{
        points:=map[IRValueID]typedIRArchiveRootCutProducer{}
        for _,b:=range f.Blocks[1:]{for k,op:=range b.Instrs{for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:k}}}}
        branch,yes,e:=typedIRScalarStockGuardPhysical(p,f,info,guard,trueTarget,points)
        return e==nil&&branch==outer.ID&&yes==trueTarget
    }
    if !prove(){t.Fatal("actual original guard CFG/operand proof refused")}
    for _,b:=range []*IRBlock{outer,logical}{
        before:=append([]IRBlockID(nil),b.Term.Targets...)
        b.Term.Targets=[]IRBlockID{before[1],before[0]}
        verifyErr,accepted:=verifyTypedIR(p),prove()
        b.Term.Targets=before
        if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid original guard branch swap retained authority",verifyErr)}
    }
    compare.Token=token.NEQ
    verifyErr,accepted:=verifyTypedIR(p),prove()
    compare.Token=token.EQL
    if verifyErr!=nil||accepted||!prove()||verifyTypedIR(p)!=nil{t.Fatal("verifier-valid different guard comparison retained authority",verifyErr)}
}

func TestTypedIRFocusedScalarStockActualSelectedBytesProfile(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    p,_:=typedIRBytesBoundarySourceProgram(t,`package main
import ("bytes";"encoding/binary")
func main(){a:=[]byte{1,2};println(bytes.Compare(a,a),binary.LittleEndian.Uint16(a))}
`)
    actual:=p.StockProfile
    if actual==nil{t.Fatal("missing actual ordinary selected stock source profile")}
    env:=typedIRGoEnvironment{GOROOT:actual.GoRoot,GOVERSION:actual.GoVersion,GOOS:actual.GoOS,GOARCH:actual.GoArch,
        GOAMD64:"v1",CGO_ENABLED:"0",GOFIPS140:"off",GOPROXY:"off",GONOPROXY:"none",GOSUMDB:"off",GOVCS:"*:off",
        GOMODCACHE:t.TempDir(),GOCACHE:t.TempDir()}
    rows:=map[string]typedIRSelectedListPackage{}
    for _,name:=range []string{"encoding/binary","bytes","internal/bytealg"}{
        pkg,ok:=actual.packages[name];if !ok{t.Fatal("missing actual selected stock source row",name)}
        rows[name]=typedIRSelectedListPackage{GoPackage:pkg,CompiledGoFiles:append([]string(nil),actual.compiledGoFiles[name]...)}
    }
    profile:=typedIRFocusedLocalFragmentProfile(env,rows)
    if profile==nil{t.Fatal("missing private selected stock metadata")}
    if _,e:=authenticateTypedIRBytesSource(profile);e!=nil{t.Fatal("actual selected bytes metadata did not authenticate",e)}
    for _,name:=range []string{"bytes","internal/bytealg"}{
        selected:=rows[name]
        delete(rows,name)
        absent:=typedIRFocusedLocalFragmentProfile(env,rows)
        if absent==nil{t.Fatal("endian-only private profile unexpectedly refused")}
        if _,ok:=absent.packages[name];ok{t.Fatal("absent selected package metadata synthesized",name)}
        if _,e:=authenticateTypedIRBytesSource(absent);e==nil{t.Fatal("incomplete selected bytes metadata authenticated",name)}
        selected.Standard=false
        rows[name]=selected
        untrusted:=typedIRFocusedLocalFragmentProfile(env,rows)
        if untrusted==nil{t.Fatal("endian-only private profile unexpectedly refused")}
        if _,ok:=untrusted.packages[name];ok{t.Fatal("nonstandard selected metadata retained",name)}
        if _,e:=authenticateTypedIRBytesSource(untrusted);e==nil{t.Fatal("nonstandard selected bytes metadata authenticated",name)}
        selected.Standard=true
        rows[name]=selected
        restored:=typedIRFocusedLocalFragmentProfile(env,rows)
        if _,e:=authenticateTypedIRBytesSource(restored);e!=nil{t.Fatal("restored exact selected metadata refused",name,e)}
    }
}
