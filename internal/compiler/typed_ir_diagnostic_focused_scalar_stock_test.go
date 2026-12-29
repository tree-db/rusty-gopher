package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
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
    const finalElse=`func Probe(a,b []byte)int{
    if len(a)==2&&len(b)==2{
        x:=binary.LittleEndian.Uint16(a);y:=binary.LittleEndian.Uint16(b)
        if x<y{return -1};if x>y{return 1};return 0
    }else{return bytes.Compare(a,b)}
}
`
    const nested=`func Probe(a,b []byte)int{
    if len(a)>=2&&len(b)>=2{
        ok:=len(a)==2
        if len(a)>=2&&len(b)>=2&&ok{
            x:=binary.LittleEndian.Uint16(a);y:=binary.LittleEndian.Uint16(b)
            if x<y{return -1};if x>y{return 1};return 0
        }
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
    const affine=`func Probe(a,b []byte)int{
    la,lb:=len(a),len(b)
    m:=la
    if lb<m{m=lb}
    if m<2{return bytes.Compare(a,b)}
    x:=binary.LittleEndian.Uint16(a[m-2:m]);y:=binary.LittleEndian.Uint16(b[m-2:m])
    if x<y{return -1};if x>y{return 1}
    if m>=4{
        if m==4{return bytes.Compare(a[1:3],b[1:3])}
        return bytes.Compare(a[4:],b[4:])
    }
    return bytes.Compare(a[:2],b[:2])
}
`
    const counted=`func Probe(a,b []byte)int{
    la,lb:=len(a),len(b)
    m:=la
    if lb<m{m=lb}
    if m>=4{
        x:=binary.BigEndian.Uint32(a[:4]);y:=binary.BigEndian.Uint32(b[:4])
        if x<y{return -1};if x>y{return 1}
        return bytes.Compare(a[4:],b[4:])
    }
    for i:=0;i<m;i++{
        if a[i]!=b[i]{if a[i]<b[i]{return -1};return 1}
    }
    if la<lb{return -1};if la>lb{return 1};return 0
}
`
    // Distinct bounded stock source sites, not a special application
    // shape. The last window and lexical suffix are observable in
    // the independent 17-site native/Rust witness.
    many:=func(calls int)string{
        var out strings.Builder
        out.WriteString("func Probe(a,b []byte)int{la,lb:=len(a),len(b);m:=la;if lb<m{m=lb};")
        last:=calls-2
        fmt.Fprintf(&out,"if m>=%d {x:=binary.BigEndian.Uint16(a[:2]);y:=binary.BigEndian.Uint16(b[:2]);if x<y{return -1};if x>y{return 1};",last)
        for i:=2;i<last;i++{
            fmt.Fprintf(&out,"v%d:=bytes.Compare(a[%d:%d],b[%d:%d]);if v%d!=0{return v%d};",i,i,i+1,i,i+1,i,i)
        }
        fmt.Fprintf(&out,"return bytes.Compare(a[%d:],b[%d:])};return bytes.Compare(a,b)}\n",last,last)
        return out.String()
    }
    for _,row:=range []struct{name,source string;pass bool;calls int;order string}{
        {"little-width2",one,true,3,"from_le_bytes"},
        {"final-else-both-return",finalElse,true,3,"from_le_bytes"},
        {"nested-width2",nested,true,3,"from_le_bytes"},
        {"nested-no-verified-outer",strings.Replace(nested,"len(a)>=2&&len(b)>=2{","len(a)>=1&&len(b)>=1{",1),false,0,""},
        {"mixed-width4-8",two,true,3,"from_be_bytes"},
        {"affine-min-views",affine,true,6,"from_le_bytes"},
        {"stock17",many(17),true,17,"from_be_bytes"},
        {"stock24",many(24),true,24,"from_be_bytes"},
        {"stock25",many(25),false,0,""},
        {"counted-prefix",counted,true,3,"from_be_bytes"},
        {"counted-wrong-min",strings.Replace(counted,"i<m","i<la",1),false,0,""},
        {"counted-wrong-start",strings.Replace(counted,"i:=0","i:=1",1),false,0,""},
        {"counted-wrong-step",strings.Replace(counted,"i++","i--",1),false,0,""},
        {"counted-other-index",strings.Replace(counted,"a[i]!=b[i]","a[i+1]!=b[i]",1),false,0,""},
        {"counted-write",strings.Replace(counted,"if a[i]!=b[i]","a[i]=7;if a[i]!=b[i]",1),false,0,""},
        {"counted-break",strings.Replace(counted,"if a[i]!=b[i]","if a[i]!=b[i]{break};if a[i]!=b[i]",1),false,0,""},

        {"affine-insufficient-guard",strings.Replace(affine,"if m<2","if m<1",1),false,0,""},
        {"affine-unproved-min-write",strings.Replace(affine,"if lb<m{m=lb}","if lb<m{m=lb};m=la",1),false,0,""},
        {"affine-unproved-descriptor-write",strings.Replace(affine,"x:=binary","a=b;x:=binary",1),false,0,""},
        {"affine-short-endian-view",strings.Replace(affine,"a[m-2:m]","a[m-1:m]",1),false,0,""},
        {"affine-full-slice",strings.Replace(affine,"a[m-2:m]","a[m-2:m:m]",1),false,0,""},
        {"affine-unproved-return-continuation",strings.Replace(affine,"if m<2{return bytes.Compare(a,b)}","if m<2{if m==0{return bytes.Compare(a,b)}}",1),false,0,""},
        {"affine-unproved-offset",strings.Replace(affine,"a[m-2:m]","a[m-2:m+1]",1),false,0,""},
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
            if row.name=="final-else-both-return"{typedIRNeutralScalarStockRuntime(t,work,header+row.source,frag)}
            if row.name=="affine-min-views"{
                proof:=frag.Physical.Affine
                if proof==nil||proof.MinSymbol==0||proof.MinBranch==0||proof.MinTrue==0||proof.MinJoin==0||
                    proof.LengthSymbols[0]==0||proof.LengthSymbols[1]==0||proof.LengthSymbols[0]==proof.LengthSymbols[1]||
                    len(proof.Views)!=8||ir.Operations["slice_view"]!=8{t.Fatal("different actual affine minimum and view receipt")}
                for _,view:=range proof.Views{if view.Result==0||view.Base==0||view.GuardBranch==0||view.GuardTarget==0||
                    view.RequiredMin<=0||len(view.Inputs)<2||view.BoundMask==0{t.Fatal("different independently checked affine stock view")}}
                typedIRNeutralScalarStockAffineRuntime(t,work,header+row.source,frag)
            }else if row.name=="stock17"||row.name=="stock24"{
                proof:=frag.Physical.Affine
                if proof==nil||proof.MinSymbol==0||frag.Physical.Counted!=nil||len(proof.Views)!=2*row.calls-4||len(frag.Physical.Calls)!=row.calls{t.Fatal("different bounded actual stock site/view census")}
                if row.name=="stock17"{typedIRNeutralScalarStockCallBudgetRuntime(t,work,header+row.source,frag)}
            }else if row.name=="counted-prefix"{
                proof:=frag.Physical.Counted
                if frag.Physical.Affine==nil||proof==nil||proof.IndexSymbol==0||proof.Entry==0||proof.Header==0||proof.Body==0||proof.Post==0||proof.Done==0||!proof.Fresh||len(proof.Reads)!=4||len(frag.Physical.Affine.Views)!=4{t.Fatal("different actual counted minimum/loop receipt")}
                for _,r:=range proof.Reads{if r.Block==0||r.Place==0||r.Base==0||r.Index==0||r.Result==0||r.Consumer==0{t.Fatal("different actual checked counted byte sample")}}
                typedIRNeutralScalarStockCountedRuntime(t,work,header+row.source,frag)
            }else if frag.Physical.Affine!=nil||frag.Physical.Counted!=nil{t.Fatal("existing scalar profile acquired affine/counting authority")}
            if row.name=="nested-width2"{
                // Both endian calls must select the same verified outer
                // edge, because the nearest compound guard depends on a
                // scalar local and is outside the verified guard grammar.
                module:=header+row.source
                const outerStartText="if len(a)>=2&&len(b)>=2{"
                const outerEndText="\n    }\n    return bytes.Compare(a,b)"
                outerStart:=strings.Index(module,outerStartText)
                outerEndAt:=strings.Index(module,outerEndText)
                if outerStart<0||outerEndAt<=outerStart||strings.Count(module,outerStartText)!=1||strings.Count(module,outerEndText)!=1{
                    t.Fatal("missing exact original outer guard source extent")
                }
                outerEnd:=outerEndAt+len("\n    }")
                var outer *typedIRArchiveLocalIRBranch
                for index:=range ir.Branches{
                    candidate:=&ir.Branches[index]
                    if candidate.Span.Known&&candidate.Span.Start==outerStart&&candidate.Span.End==outerEnd{
                        if outer!=nil{t.Fatal("duplicate exact outer source branch")};outer=candidate
                    }
                }
                if outer==nil||outer.Block==0||len(outer.Targets)!=2||outer.Targets[0]==0||outer.Targets[0]==outer.Targets[1]{
                    t.Fatal("missing exact physical outer branch and ordered successors")
                }
                endian:=0
                for _,site:=range frag.Physical.Calls{if site.Width!=0{
                    if site.GuardBranch!=outer.Block||site.GuardTrue!=outer.Targets[0]{t.Fatal("different actual independently proved enclosing outer true edge")}
                    endian++
                }}
                if endian!=2{t.Fatal("different exact two guarded endian calls")}
                typedIRNeutralScalarStockRuntime(t,work,header+row.source,frag)
            }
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

func typedIRNeutralScalarStockRuntime(t *testing.T,work,module string,frag *typedIRFocusedLocalScalarStockFragmentReceipt){
    t.Helper()
    if frag==nil||len(frag.Params)!=2||frag.Params[0].RustType!="crate::go_memory::Slice<u8>"||
        frag.Params[1].RustType!=frag.Params[0].RustType||len(frag.Results)!=1||frag.Results[0].RustType!="i64"{
        t.Fatal("different exact neutral scalar stock ABI")
    }
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"scalar-stock-runtime")
    if q==nil{return}
    // The first pair distinguishes little-endian ordering from bytes.Compare.
    // The second pair is shorter than the width and takes the lexical fallback.
    const native=`package main
import("fmt";"example.test/base")
func main(){
 for _,r:=range []struct{label string;a,b []byte;want int}{
  {"little",[]byte{1,0},[]byte{0,1},-1},
  {"short",[]byte{1},[]byte{0,1},1},
  {"equal",[]byte{3,2},[]byte{3,2},0},
  {"local-guard-false",[]byte{1,0,9},[]byte{0,1},1},
 }{got:=base.Probe(r.a,r.b);if got!=r.want{panic(r.label)};fmt.Printf("%s|%d\n",r.label,got)}
}
`
    expected:="little|-1\nshort|1\nequal|0\nlocal-guard-false|1\n"
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "scalar.go":[]byte(module),"cmd/neutral/main.go":[]byte(native),
    },nil,[]string{"little-endian-guard"},map[string]string{"little-endian-guard":expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
@EXTRA@
mod scalar;
use go_memory::Slice;
fn main(){
 for (label,a,b,want) in [
  ("little",vec![1u8,0],vec![0u8,1],-1i64),
  ("short",vec![1u8],vec![0u8,1],1i64),
  ("equal",vec![3u8,2],vec![3u8,2],0i64),
  ("local-guard-false",vec![1u8,0,9],vec![0u8,1],1i64),
 ] {
  let got=scalar::@SYMBOL@(Slice::literal(a),Slice::literal(b));
  assert_eq!(got,want);
  println!("{}|{}",label,got);
 }
}
`
    files:=map[string][]byte{"scalar.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust)}
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    extra:=""
    if strings.Contains(frag.Rust,"crate::typed_ir_runtime::"){expectedAssets["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
    if len(frag.RuntimeAssets)!=len(expectedAssets)||len(frag.RuntimeSources)!=len(expectedAssets){t.Fatal("different exact neutral scalar runtime roster")}
    for _,row:=range frag.RuntimeSources{
        raw,ok:=expectedAssets[row.Path]
        if !ok||files[row.Path]!=nil||string(raw)!=row.Source||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral scalar runtime source")}
        files[row.Path]=raw
    }
    seen:=map[string]bool{}
    for _,row:=range frag.RuntimeAssets{
        raw,ok:=expectedAssets[row.Path]
        if !ok||seen[row.Path]||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral scalar runtime pin")};seen[row.Path]=true
    }
    files["main.rs"]=[]byte(strings.NewReplacer("@EXTRA@",extra,"@SYMBOL@",frag.RustSymbol).Replace(driver))
    q.runFragment(t,"little-endian-guard",files)
}

func TestTypedIRArchiveScalarStockEmptyDeadJoin(t *testing.T){
    const source=`package main
func guarded(x bool)int {if x{return 1}else{return 2}}
func main(){println(guarded(false))}`
    p:=diagnosticCheckedCommand(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,row:=range p.Functions{if p.Symbols[row.Symbol].Name=="guarded"{if f!=nil{t.Fatal("different unique actual frame")};f=row}}
    if f==nil{t.Fatal("missing actual checked frame")}
    var dead IRBlockID
    for _,b:=range f.Blocks[1:]{if b.Term.Kind==IRUnreachable&&len(b.Instrs)==0{
        if dead!=0{t.Fatal("different unique actual empty unreachable join")};dead=b.ID
    }}
    if dead==0||typedIRArchiveScalarStockControlCensus(f)!=nil{t.Fatal("actual verified both-return join rejected")}
    entry:=f.Entry;f.Entry=dead
    rejected:=typedIRArchiveScalarStockControlCensus(f)
    f.Entry=entry
    if rejected==nil||typedIRArchiveScalarStockControlCensus(f)!=nil||verifyTypedIR(p)!=nil{t.Fatal("reachable empty unreachable terminator retained source authority")}
    var sample IRInstr
    for _,b:=range f.Blocks[1:]{if b.ID!=dead&&len(b.Instrs)>0{sample=b.Instrs[0];break}}
    if sample.Op==0{t.Fatal("missing actual ordinary instruction sample")}
    f.Blocks[dead].Instrs=append(f.Blocks[dead].Instrs,sample)
    rejected=typedIRArchiveScalarStockControlCensus(f);f.Blocks[dead].Instrs=nil
    if rejected==nil||typedIRArchiveScalarStockControlCensus(f)!=nil||verifyTypedIR(p)!=nil{t.Fatal("nonempty dead join retained source authority")}
}


func typedIRNeutralScalarStockAffineRuntime(t *testing.T,work,module string,frag *typedIRFocusedLocalScalarStockFragmentReceipt){
    t.Helper()
    if frag==nil||len(frag.Params)!=2||frag.Params[0].RustType!="crate::go_memory::Slice<u8>"||
        frag.Params[1].RustType!=frag.Params[0].RustType||len(frag.Results)!=1||frag.Results[0].RustType!="i64"{
        t.Fatal("different exact neutral affine scalar stock ABI")
    }
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"scalar-stock-affine-runtime")
    if q==nil{return}
    const native=`package main
import("bytes";"fmt";"example.test/base")
func main(){
 offset:=[]byte{9,1,0,9,9,9,9,9}[1:3]
 for _,r:=range []struct{label string;a,b []byte;want int}{
  {"nil-short",nil,[]byte{0},-1},
  {"empty",[]byte{},[]byte{},0},
  {"short",[]byte{1},[]byte{0,1},1},
  {"little",[]byte{1,0},[]byte{0,1},-1},
  {"dynamic3",[]byte{9,1,0},[]byte{8,0,1},-1},
  {"unequal",[]byte{9,1,0},[]byte{0,1},1},
  {"tie2",[]byte{3,2,9},[]byte{3,2},0},
  {"fixed4",[]byte{9,1,5,7},[]byte{8,2,5,7},-1},
  {"suffix5",[]byte{1,2,3,4,5,7},[]byte{9,8,3,4,5},1},
  {"offset-cap",offset,[]byte{0,1},-1},
 }{
  aa,bb:=bytes.Clone(r.a),bytes.Clone(r.b)
  an,bn,al,bl,ac,bc:=r.a==nil,r.b==nil,len(r.a),len(r.b),cap(r.a),cap(r.b)
  got:=base.Probe(r.a,r.b)
  if got!=r.want||(r.a==nil)!=an||(r.b==nil)!=bn||len(r.a)!=al||len(r.b)!=bl||cap(r.a)!=ac||cap(r.b)!=bc||!bytes.Equal(aa,r.a)||!bytes.Equal(bb,r.b){panic(r.label)}
  fmt.Printf("%s|%d\n",r.label,got)
 }
}
`
    expected:="nil-short|-1\nempty|0\nshort|1\nlittle|-1\ndynamic3|-1\nunequal|1\ntie2|0\nfixed4|-1\nsuffix5|1\noffset-cap|-1\n"
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "scalar.go":[]byte(module),"cmd/neutral/main.go":[]byte(native),
    },nil,[]string{"affine-min-views"},map[string]string{"affine-min-views":expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
@EXTRA@
mod scalar;
use go_memory::Slice;
fn main(){
 let offset=Slice::literal(vec![9u8,1,0,9,9,9,9,9]).view(Some(1),Some(3),None);
 for (label,a,b,want) in [
  ("nil-short",Slice::default(),Slice::literal(vec![0u8]),-1i64),
  ("empty",Slice::make(0,0),Slice::make(0,0),0),
  ("short",Slice::literal(vec![1]),Slice::literal(vec![0,1]),1),
  ("little",Slice::literal(vec![1,0]),Slice::literal(vec![0,1]),-1),
  ("dynamic3",Slice::literal(vec![9,1,0]),Slice::literal(vec![8,0,1]),-1),
  ("unequal",Slice::literal(vec![9,1,0]),Slice::literal(vec![0,1]),1),
  ("tie2",Slice::literal(vec![3,2,9]),Slice::literal(vec![3,2]),0),
  ("fixed4",Slice::literal(vec![9,1,5,7]),Slice::literal(vec![8,2,5,7]),-1),
  ("suffix5",Slice::literal(vec![1,2,3,4,5,7]),Slice::literal(vec![9,8,3,4,5]),1),
  ("offset-cap",offset,Slice::literal(vec![0,1]),-1),
 ] {
  let aa=(a.is_nil(),a.len(),a.cap(),a.to_vec());let bb=(b.is_nil(),b.len(),b.cap(),b.to_vec());
  let got=scalar::@SYMBOL@(a.clone(),b.clone());
  assert_eq!(got,want);assert_eq!(aa,(a.is_nil(),a.len(),a.cap(),a.to_vec()));assert_eq!(bb,(b.is_nil(),b.len(),b.cap(),b.to_vec()));
  println!("{}|{}",label,got);
 }
}
`
    files:=map[string][]byte{"scalar.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust)}
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    extra:=""
    if strings.Contains(frag.Rust,"crate::typed_ir_runtime::"){expectedAssets["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
    if len(frag.RuntimeAssets)!=len(expectedAssets)||len(frag.RuntimeSources)!=len(expectedAssets){t.Fatal("different exact neutral affine runtime roster")}
    for _,row:=range frag.RuntimeSources{
        raw,ok:=expectedAssets[row.Path]
        if !ok||files[row.Path]!=nil||string(raw)!=row.Source||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral affine runtime source")}
        files[row.Path]=raw
    }
    seen:=map[string]bool{}
    for _,row:=range frag.RuntimeAssets{
        raw,ok:=expectedAssets[row.Path]
        if !ok||seen[row.Path]||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral affine runtime pin")};seen[row.Path]=true
    }
    files["main.rs"]=[]byte(strings.NewReplacer("@EXTRA@",extra,"@SYMBOL@",frag.RustSymbol).Replace(driver))
    q.runFragment(t,"affine-min-views",files)
}


func TestTypedIRArchiveScalarStockAffinePhysicalIdentity(t *testing.T){
    const source=`package main
func sink(a []byte)int{return len(a)}
func probe(a,b []byte)int{
 la,lb:=len(a),len(b)
 m:=la
 if lb<m{m=lb}
 if m<2{return 0}
 return sink(a[m-2:m])
}
func main(){println(probe(nil,nil))}
`
    p:=diagnosticCheckedCommand(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate actual affine root")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual verified affine root")}
    info:=p.SourcePackage(f.Package).Info
    checked,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing actual checked affine signature")}
    sig:=checked.Type().(*types.Signature)
    formals:=map[*types.Var]bool{sig.Params().At(0):true,sig.Params().At(1):true}
    plan:=typedIRScalarStockAffineCandidate(info,f.Body,formals)
    if plan==nil{t.Fatal("canonical affine candidate refused")}
    parents:=parentNodes(f.Body)
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if c,ok:=node.(*ast.CallExpr);ok{
            if id,ok:=ast.Unparen(c.Fun).(*ast.Ident);ok&&id.Name=="sink"{if call!=nil{t.Fatal("duplicate checked view consumer")};call=c}
        };return true
    })
    if call==nil||len(call.Args)!=1{t.Fatal("missing actual checked affine consumer")}
    view,ok:=plan.view(info,call.Args[0],call,2,parents)
    if !ok||view==nil{t.Fatal("different exact checked affine source view")}
    var consumer,viewOp,boundOp,minSample *IRInstr
    var consumerBlock IRBlockID;consumerAt:=-1
    var alternative IRValueID
    lenB:=ast.Unparen(plan.lengths.Rhs[1]).(*ast.CallExpr).Args[0]
    for j:=1;j<len(f.Blocks);j++{
        block:=&f.Blocks[j]
        for k:=range block.Instrs{op:=&block.Instrs[k]
            switch{
            case op.Op==IRCall&&op.Span==p.SpanNode(call):consumer,consumerBlock,consumerAt=op,block.ID,k
            case op.Op==IRSliceView&&op.Span==p.SpanNode(view.expr):viewOp=op
            case op.Op==IRBinary&&op.Span==p.SpanNode(view.expr.Low):boundOp=op
            case op.Op==IRLoad&&op.Span==p.SpanNode(plan.update.Rhs[0]):minSample=op
            case op.Op==IRLoad&&op.Span==p.SpanNode(lenB):if len(op.Results)==1{alternative=op.Results[0]}
            }
        }
    }
    if consumer==nil||len(consumer.Inputs)!=1||viewOp==nil||len(viewOp.Inputs)!=3||boundOp==nil||boundOp.Token!=token.SUB||
        minSample==nil||len(minSample.Places)!=1||alternative==0{t.Fatal("different actual affine sampled operation census")}
    prove:=func()(*typedIRArchiveScalarStockAffineReceipt,typedIRArchiveScalarStockAffineViewRow,bool){
        points:=map[IRValueID]typedIRArchiveRootCutProducer{};uses:=map[IRValueID]int{}
        for _,block:=range f.Blocks[1:]{
            for _,id:=range block.Term.Inputs{uses[id]++}
            for k,op:=range block.Instrs{
                for _,id:=range op.Inputs{uses[id]++};if op.Callee!=0{uses[op.Callee]++}
                for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:k}}
            }
        }
        physical,e:=newTypedIRScalarStockAffinePhysical(p,binding,f,info,plan,points,uses,nil)
        if e!=nil{return nil,typedIRArchiveScalarStockAffineViewRow{},false}
        row,_,e:=physical.view(view,consumer.Inputs[0],consumerBlock,-1,consumerAt)
        return physical.receipt,row,e==nil
    }
    receipt,first,ok:=prove()
    if !ok||receipt==nil||receipt.MinBranch==0||first.GuardEdge!=1||first.GuardBranch==0||first.GuardTarget==0{
        t.Fatal("actual affine minimum/false-edge view proof refused")
    }
    // All copied adverse controls remain ordinary verifier-valid.
    // The exact checked source proof must independently refuse.
    reject:=func(label string,change,restore func()){
        t.Helper();change()
        verifyErr:=verifyTypedIR(p);_,_,accepted:=prove()
        restore();_,_,restored:=prove()
        if verifyErr!=nil||accepted||!restored||verifyTypedIR(p)!=nil{t.Fatalf("different actual affine copied %s refusal/restoration: %v",label,verifyErr)}
    }
    for _,branchID:=range []IRBlockID{receipt.MinBranch,first.GuardBranch}{
        term:=&f.Blocks[branchID].Term
        original:=term.Targets
        reject("branch polarity",func(){term.Targets=[]IRBlockID{original[1],original[0]}},func(){term.Targets=original})
    }
    place:=&f.Places[minSample.Places[0]]
    originalSymbol:=place.Symbol
    reject("wrong min update source",func(){place.Symbol=receipt.LengthSymbols[0]},func(){place.Symbol=originalSymbol})
    reject("changed affine token",func(){boundOp.Token=token.ADD},func(){boundOp.Token=token.SUB})
    originalType:=viewOp.Type
    if boundOp.Type==0||boundOp.Type==originalType{t.Fatal("missing actual alternate scalar instruction type")}
    reject("different view instruction result type",func(){viewOp.Type=boundOp.Type},func(){viewOp.Type=originalType})
    originalInputs:=viewOp.Inputs
    reject("same-typed descriptor source",func(){viewOp.Inputs=append([]IRValueID(nil),originalInputs...);viewOp.Inputs[0]=alternative},func(){viewOp.Inputs=originalInputs})
    reject("ordered affine bounds",func(){viewOp.Inputs=[]IRValueID{originalInputs[0],originalInputs[2],originalInputs[1]}},func(){viewOp.Inputs=originalInputs})
    originalConsumer:=consumer.Inputs
    reject("same-typed stock view consumer",func(){consumer.Inputs=[]IRValueID{alternative}},func(){consumer.Inputs=originalConsumer})
}


func typedIRNeutralScalarStockCountedRuntime(t *testing.T,work,module string,frag *typedIRFocusedLocalScalarStockFragmentReceipt){
    t.Helper()
    if frag==nil||len(frag.Params)!=2||frag.Params[0].RustType!="crate::go_memory::Slice<u8>"||
        frag.Params[1].RustType!=frag.Params[0].RustType||len(frag.Results)!=1||frag.Results[0].RustType!="i64"{
        t.Fatal("different exact neutral counted scalar stock ABI")
    }
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"scalar-stock-counted-runtime")
    if q==nil{return}
    const native=`package main
import("bytes";"fmt";"example.test/base")
func main(){
 offset:=[]byte{9,1,0,9,9,9,9,9}[1:3]
 for _,r:=range []struct{label string;a,b []byte;want int}{
  {"nil-short",nil,[]byte{0},-1},
  {"empty",[]byte{},[]byte{},0},
  {"one-unsigned",[]byte{255},[]byte{1},1},
  {"two-second",[]byte{1,3},[]byte{1,4},-1},
  {"three-third",[]byte{1,2,255},[]byte{1,2,1},1},
  {"prefix",[]byte{1,2},[]byte{1,2,0},-1},
  {"tie",[]byte{1,2,3},[]byte{1,2,3},0},
  {"fixed4",[]byte{1,2,3,5},[]byte{1,2,3,6},-1},
  {"suffix5",[]byte{1,2,3,4,9},[]byte{1,2,3,4,5},1},
  {"offset-cap",offset,[]byte{1,1},-1},
 }{
  aa,bb:=bytes.Clone(r.a),bytes.Clone(r.b)
  an,bn,al,bl,ac,bc:=r.a==nil,r.b==nil,len(r.a),len(r.b),cap(r.a),cap(r.b)
  got:=base.Probe(r.a,r.b)
  if got!=r.want||(r.a==nil)!=an||(r.b==nil)!=bn||len(r.a)!=al||len(r.b)!=bl||cap(r.a)!=ac||cap(r.b)!=bc||!bytes.Equal(aa,r.a)||!bytes.Equal(bb,r.b){panic(r.label)}
  fmt.Printf("%s|%d\n",r.label,got)
 }
}
`
    expected:="nil-short|-1\nempty|0\none-unsigned|1\ntwo-second|-1\nthree-third|1\nprefix|-1\ntie|0\nfixed4|-1\nsuffix5|1\noffset-cap|-1\n"
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "scalar.go":[]byte(module),"cmd/neutral/main.go":[]byte(native),
    },nil,[]string{"counted-prefix"},map[string]string{"counted-prefix":expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
@EXTRA@
mod scalar;
use go_memory::Slice;
fn main(){
 let offset=Slice::literal(vec![9u8,1,0,9,9,9,9,9]).view(Some(1),Some(3),None);
 for (label,a,b,want) in [
  ("nil-short",Slice::default(),Slice::literal(vec![0u8]),-1i64),
  ("empty",Slice::make(0,0),Slice::make(0,0),0),
  ("one-unsigned",Slice::literal(vec![255]),Slice::literal(vec![1]),1),
  ("two-second",Slice::literal(vec![1,3]),Slice::literal(vec![1,4]),-1),
  ("three-third",Slice::literal(vec![1,2,255]),Slice::literal(vec![1,2,1]),1),
  ("prefix",Slice::literal(vec![1,2]),Slice::literal(vec![1,2,0]),-1),
  ("tie",Slice::literal(vec![1,2,3]),Slice::literal(vec![1,2,3]),0),
  ("fixed4",Slice::literal(vec![1,2,3,5]),Slice::literal(vec![1,2,3,6]),-1),
  ("suffix5",Slice::literal(vec![1,2,3,4,9]),Slice::literal(vec![1,2,3,4,5]),1),
  ("offset-cap",offset,Slice::literal(vec![1,1]),-1),
 ] {
  let aa=(a.is_nil(),a.len(),a.cap(),a.to_vec());let bb=(b.is_nil(),b.len(),b.cap(),b.to_vec());
  let got=scalar::@SYMBOL@(a.clone(),b.clone());
  assert_eq!(got,want);assert_eq!(aa,(a.is_nil(),a.len(),a.cap(),a.to_vec()));assert_eq!(bb,(b.is_nil(),b.len(),b.cap(),b.to_vec()));
  println!("{}|{}",label,got);
 }
}
`
    files:=map[string][]byte{"scalar.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust)}
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    extra:=""
    if strings.Contains(frag.Rust,"crate::typed_ir_runtime::"){expectedAssets["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
    if len(frag.RuntimeAssets)!=len(expectedAssets)||len(frag.RuntimeSources)!=len(expectedAssets){t.Fatal("different exact neutral counted runtime roster")}
    for _,row:=range frag.RuntimeSources{
        raw,ok:=expectedAssets[row.Path]
        if !ok||files[row.Path]!=nil||string(raw)!=row.Source||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral counted runtime source")}
        files[row.Path]=raw
    }
    seen:=map[string]bool{}
    for _,row:=range frag.RuntimeAssets{
        raw,ok:=expectedAssets[row.Path]
        if !ok||seen[row.Path]||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral counted runtime pin")};seen[row.Path]=true
    }
    files["main.rs"]=[]byte(strings.NewReplacer("@EXTRA@",extra,"@SYMBOL@",frag.RustSymbol).Replace(driver))
    q.runFragment(t,"counted-prefix",files)
}

func TestTypedIRArchiveScalarStockCountedPhysicalIdentity(t *testing.T){
    const source=`package main
func probe(a,b []byte)int{
 la,lb:=len(a),len(b)
 m:=la
 if lb<m{m=lb}
 for i:=0;i<m;i++{
  if a[i]!=b[i]{if a[i]<b[i]{return -1};return 1}
 }
 if la<lb{return -1};if la>lb{return 1};return 0
}
func main(){println(probe(nil,nil))}
`
    p:=diagnosticCheckedCommand(t,source)
    binding,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,binding);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate counted root")};f=candidate}}
    if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual counted root")}
    info:=p.SourcePackage(f.Package).Info
    checked,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing counted signature")}
    sig:=checked.Type().(*types.Signature)
    min:=typedIRScalarStockAffineCandidate(info,f.Body,map[*types.Var]bool{sig.Params().At(0):true,sig.Params().At(1):true})
    sourcePlan:=typedIRScalarStockCountedCandidate(info,f.Body,min)
    if sourcePlan==nil{t.Fatal("canonical counted source refused")}
    prove:=func()(*typedIRArchiveScalarStockCountedReceipt,bool){
        points:=map[IRValueID]typedIRArchiveRootCutProducer{};uses:=map[IRValueID]int{}
        for _,block:=range f.Blocks[1:]{
            for _,id:=range block.Term.Inputs{uses[id]++}
            for k,op:=range block.Instrs{
                for _,id:=range op.Inputs{uses[id]++};if op.Callee!=0{uses[op.Callee]++}
                for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:k}}
            }
        }
        edge,e:=typedIRScalarStockCountedEdgeFor(p,f,sourcePlan);if e!=nil{return nil,false}
        affine,e:=newTypedIRScalarStockAffinePhysical(p,binding,f,info,min,points,uses,edge);if e!=nil{return nil,false}
        receipt,_,e:=typedIRScalarStockCountedPhysical(affine,sourcePlan,edge)
        return receipt,e==nil
    }
    receipt,ok:=prove()
    if !ok||receipt==nil||len(receipt.Reads)!=4||receipt.Header==0||receipt.Post==0||receipt.IndexSymbol==0{t.Fatal("actual counted source/physical proof refused")}
    reject:=func(label string,change,restore func()){
        t.Helper();change()
        verifyErr:=verifyTypedIR(p);_,accepted:=prove()
        restore();_,restored:=prove()
        if verifyErr!=nil||accepted||!restored||verifyTypedIR(p)!=nil{t.Fatalf("ordinary verifier-valid counted %s not separately refused/restored: %v",label,verifyErr)}
    }
    first,second:=receipt.Reads[0],receipt.Reads[1]
    if first.Block!=second.Block||first.Base==second.Base||first.Index==second.Index{t.Fatal("different actual two ordered byte samples")}
    place:=&f.Places[second.Place]
    originalBase,originalIndex:=place.Base,place.Index
    reject("same-type descriptor sample",func(){place.Base=first.Base},func(){place.Base=originalBase})
    reject("same-type induction sample",func(){place.Index=first.Index},func(){place.Index=originalIndex})
    var inc *IRInstr
    for i:=range f.Blocks[receipt.Post].Instrs{
        op:=&f.Blocks[receipt.Post].Instrs[i]
        if op.Op==IRBinary&&op.Span==p.SpanNode(sourcePlan.post){if inc!=nil{t.Fatal("duplicate physical increment")};inc=op}
    }
    if inc==nil||inc.Token!=token.ADD{t.Fatal("missing actual increment")}
    reject("increment token",func(){inc.Token=token.SUB},func(){inc.Token=token.ADD})
    var write *IRInstr
    for i:=range f.Blocks[receipt.Post].Instrs{op:=&f.Blocks[receipt.Post].Instrs[i];if op.Op==IRStore&&op.Span==p.SpanNode(sourcePlan.post){write=op}}
    if write==nil||write.Type!=0||inc.Type==0{t.Fatal("different ordinary store/result metadata")}
    reject("store instruction type",func(){write.Type=inc.Type},func(){write.Type=0})
    for _,id:=range []IRBlockID{receipt.Header,first.Block}{
        term:=&f.Blocks[id].Term;old:=term.Targets
        if len(old)!=2{t.Fatal("missing ordered branch edges")}
        reject("branch polarity",func(){term.Targets=[]IRBlockID{old[1],old[0]}},func(){term.Targets=old})
    }
    post:=&f.Blocks[receipt.Post].Term;old:=post.Targets
    reject("post target",func(){post.Targets=[]IRBlockID{receipt.Done}},func(){post.Targets=old})
}


func typedIRNeutralScalarStockCallBudgetRuntime(t *testing.T,work,module string,frag *typedIRFocusedLocalScalarStockFragmentReceipt){
    t.Helper()
    if frag==nil||len(frag.Params)!=2||frag.Params[0].RustType!="crate::go_memory::Slice<u8>"||
        frag.Params[1].RustType!=frag.Params[0].RustType||len(frag.Results)!=1||frag.Results[0].RustType!="i64"{
        t.Fatal("different exact neutral stock budget scalar stock ABI")
    }
    q:=typedIRPrepareNeutralFragmentRuntime(t,work,"scalar-stock-budget-runtime")
    if q==nil{return}
    const native=`package main
import("bytes";"fmt";"example.test/base")
func main(){
 zeros:=func(n int)[]byte{return make([]byte,n)}
 changed:=func(n,i int,v byte)[]byte{out:=zeros(n);out[i]=v;return out}
 offset:=make([]byte,25)[3:18];offset[14]=255
 for _,r:=range []struct{label string;a,b []byte;want int}{
  {"nil-short",nil,[]byte{0},-1},
  {"empty",[]byte{},[]byte{},0},
  {"fallback-unsigned",[]byte{255},[]byte{1},1},
  {"endian-first",changed(15,1,1),changed(15,1,2),-1},
  {"window-first",changed(15,2,1),changed(15,2,2),-1},
  {"window-last",changed(15,14,255),changed(15,14,1),1},
  {"suffix",changed(16,15,7),changed(16,15,4),1},
  {"prefix",zeros(15),zeros(16),-1},
  {"tie",zeros(15),zeros(15),0},
  {"offset-cap",offset,zeros(15),1},
 }{
  aa,bb:=bytes.Clone(r.a),bytes.Clone(r.b)
  an,bn,al,bl,ac,bc:=r.a==nil,r.b==nil,len(r.a),len(r.b),cap(r.a),cap(r.b)
  got:=base.Probe(r.a,r.b)
  if got!=r.want||(r.a==nil)!=an||(r.b==nil)!=bn||len(r.a)!=al||len(r.b)!=bl||cap(r.a)!=ac||cap(r.b)!=bc||!bytes.Equal(aa,r.a)||!bytes.Equal(bb,r.b){panic(r.label)}
  fmt.Printf("%s|%d\n",r.label,got)
 }
}
`
    expected:="nil-short|-1\nempty|0\nfallback-unsigned|1\nendian-first|-1\nwindow-first|-1\nwindow-last|1\nsuffix|1\nprefix|-1\ntie|0\noffset-cap|1\n"
    q.prepareNative(t,map[string][]byte{
        "go.mod":[]byte("module example.test/base\n\ngo 1.26.3\n"),
        "scalar.go":[]byte(module),"cmd/neutral/main.go":[]byte(native),
    },nil,[]string{"stock17"},map[string]string{"stock17":expected})
    const driver=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
mod go_callable;
@EXTRA@
mod scalar;
use go_memory::Slice;
fn main(){
 let zeros=|n:usize|Slice::literal(vec![0u8;n]);
 let changed=|n:usize,i:usize,v:u8|{let mut out=vec![0u8;n];out[i]=v;Slice::literal(out)};
 let mut backing=vec![0u8;25];backing[17]=255;
 let offset=Slice::literal(backing).view(Some(3),Some(18),None);
 for (label,a,b,want) in [
  ("nil-short",Slice::default(),Slice::literal(vec![0u8]),-1i64),
  ("empty",Slice::make(0,0),Slice::make(0,0),0),
  ("fallback-unsigned",Slice::literal(vec![255]),Slice::literal(vec![1]),1),
  ("endian-first",changed(15,1,1),changed(15,1,2),-1),
  ("window-first",changed(15,2,1),changed(15,2,2),-1),
  ("window-last",changed(15,14,255),changed(15,14,1),1),
  ("suffix",changed(16,15,7),changed(16,15,4),1),
  ("prefix",zeros(15),zeros(16),-1),
  ("tie",zeros(15),zeros(15),0),
  ("offset-cap",offset,zeros(15),1),
 ] {
  let aa=(a.is_nil(),a.len(),a.cap(),a.to_vec());let bb=(b.is_nil(),b.len(),b.cap(),b.to_vec());
  let got=scalar::@SYMBOL@(a.clone(),b.clone());
  assert_eq!(got,want);assert_eq!(aa,(a.is_nil(),a.len(),a.cap(),a.to_vec()));assert_eq!(bb,(b.is_nil(),b.len(),b.cap(),b.to_vec()));
  println!("{}|{}",label,got);
 }
}
`
    files:=map[string][]byte{"scalar.rs":[]byte(frag.Rust),"go_memory_types.rs":[]byte(frag.TypesRust)}
    expectedAssets:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime()}
    extra:=""
    if strings.Contains(frag.Rust,"crate::typed_ir_runtime::"){expectedAssets["typed_ir_runtime.rs"]=[]byte(typedIRRustRuntime);extra="mod typed_ir_runtime;"}
    if len(frag.RuntimeAssets)!=len(expectedAssets)||len(frag.RuntimeSources)!=len(expectedAssets){t.Fatal("different exact neutral stock budget runtime roster")}
    for _,row:=range frag.RuntimeSources{
        raw,ok:=expectedAssets[row.Path]
        if !ok||files[row.Path]!=nil||string(raw)!=row.Source||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral stock budget runtime source")}
        files[row.Path]=raw
    }
    seen:=map[string]bool{}
    for _,row:=range frag.RuntimeAssets{
        raw,ok:=expectedAssets[row.Path]
        if !ok||seen[row.Path]||externalSHA(raw)!=row.SHA256{t.Fatal("different actual neutral stock budget runtime pin")};seen[row.Path]=true
    }
    files["main.rs"]=[]byte(strings.NewReplacer("@EXTRA@",extra,"@SYMBOL@",frag.RustSymbol).Replace(driver))
    q.runFragment(t,"stock17",files)
}

func TestTypedIRArchiveScalarStockCountedFileVersions(t *testing.T){
    const source=`package main
func probe(a,b []byte)int{
 la,lb:=len(a),len(b)
 m:=la
 if lb<m{m=lb}
 for i:=0;i<m;i++{if a[i]<b[i]{return -7}}
 return 0
}
func main(){println(probe(nil,nil))}
`
    for _,row:=range []struct{version string;fresh bool;post int}{{"go1.21",false,4},{"go1.22",true,7}}{
        t.Run(row.version,func(t *testing.T){
            // Construct a distinct actual type-checked source file for
            // each language version before lowering, rather than
            // changing a version flag in already lowered IR.
            root:=t.TempDir();fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,filepath.Join(root,"program.go"),source,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
            info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
                Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
                Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
                Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
            sizes:=types.SizesFor("gc","amd64")
            conf:=types.Config{GoVersion:row.version,Sizes:sizes}
            pkg,e:=conf.Check("arbitrary/countedscope",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
            if info.FileVersions[file]!=row.version{t.Fatalf("different selected checked file language version: %q",info.FileVersions[file])}
            owner:=&Package{GoPackage:GoPackage{ImportPath:pkg.Path(),Name:pkg.Name(),Dir:root},Type:pkg,Info:info,Files:[]*ast.File{file},State:2}
            c:=&Compiler{root:root,fs:fs,pkgs:map[string]*Package{pkg.Path():owner}}
            p,e:=newTypedIRProgram(c,map[*ast.File][]byte{file:[]byte(source)});if e!=nil{t.Fatal(e)}
            p.GoSizes=sizes;p.StockPaths=map[string]bool{}
            b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
            if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
            if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
            var f *IRFunction
            for _,candidate:=range p.Functions{if p.Symbols[candidate.Symbol].Name=="probe"{if f!=nil{t.Fatal("duplicate versioned counted root")};f=candidate}}
            if f==nil||f.Decl==nil||f.Body==nil{t.Fatal("missing actual versioned counted root")}
            checked,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok{t.Fatal("missing versioned signature")}
            sig:=checked.Type().(*types.Signature)
            min:=typedIRScalarStockAffineCandidate(info,f.Body,map[*types.Var]bool{sig.Params().At(0):true,sig.Params().At(1):true})
            sourcePlan:=typedIRScalarStockCountedCandidate(info,f.Body,min)
            if sourcePlan==nil{t.Fatal("different versioned counted source")}
            points:=map[IRValueID]typedIRArchiveRootCutProducer{};uses:=map[IRValueID]int{}
            for _,block:=range f.Blocks[1:]{
                for _,id:=range block.Term.Inputs{uses[id]++}
                for i,op:=range block.Instrs{
                    for _,id:=range op.Inputs{uses[id]++};if op.Callee!=0{uses[op.Callee]++}
                    for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}
                }
            }
            edge,e:=typedIRScalarStockCountedEdgeFor(p,f,sourcePlan);if e!=nil{t.Fatal(e)}
            a,e:=newTypedIRScalarStockAffinePhysical(p,b,f,info,min,points,uses,edge);if e!=nil{t.Fatal(e)}
            got,indexes,e:=typedIRScalarStockCountedPhysical(a,sourcePlan,edge);if e!=nil{t.Fatal(e)}
            if got==nil||got.Fresh!=row.fresh||got.Post!=edge.post||len(f.Blocks[got.Post].Instrs)!=row.post||
                got.IndexSymbol!=b.locals[f.Instance][sourcePlan.index]||len(got.Reads)!=2||len(indexes)!=2{
                t.Fatalf("different actual counted version receipt/post shape: %+v",got)
            }
        })
    }
}
