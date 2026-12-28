package compiler

import (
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

func TestTypedIRArchiveRootCutSelectedMapLocalIR(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    const sample=`package base
import "errors"
type Request struct { Key uint64; Other uint64 }
type Endpoint struct { opaque chan int; irrelevant func() }
type Destination struct { Count int }
type Directory struct { internal func(); routes map[uint64]*Endpoint; other map[uint64]*Endpoint }
type missing struct { key uint64; snapshot bool }
func (e *missing) Error() string {return "missing"}
var badDirectory error=errors.New("bad directory")
func (e *Endpoint) Read(req Request, verify bool, dst *Destination)(bool,error){
    if e==nil{return false,errors.New("nil endpoint")}
    if dst!=nil{dst.Count+=int(req.Other)}
    return verify,nil
}
func (d *Directory) Find(req Request, verify bool, dst *Destination)(bool,error){
    if d==nil{return false,badDirectory}
    entry,ok:=d.routes[req.Key]
    if !ok{return false,&missing{key:req.Key,snapshot:true}}
    return entry.Read(req,verify,dst)
}
func New()*Directory{return &Directory{}}
`
    const scalar=`package base
import "errors"
type Endpoint struct { unobserved chan int }
type Directory struct { unobserved func(); routes map[string]*Endpoint; more map[string]*Endpoint }
type fault struct { key string; active bool }
func (e *fault) Error()string{return "missing"}
var nilDirectory error=errors.New("nil directory")
func(e *Endpoint) Read(key string,verify bool)(bool,error){
    if e==nil{return false,errors.New("nil endpoint")}
    return key=="hit"&&verify,nil
}
func(d *Directory) Find(key string,verify bool)(bool,error){
    if nil==d{return false,nilDirectory}
    hit,present:=d.routes[key]
    if !present{return false,&fault{active:true,key:key}}
    return hit.Read(key,verify)
}
func New()*Directory{return &Directory{}}
`
    // Same checked scalar-key operations, but the unobserved cut receiver
    // consists entirely of otherwise supported small-data fields.
    scalarData:=strings.Replace(scalar,"type Endpoint struct { unobserved chan int }","type Endpoint struct { unobserved int; other bool }",1)
    for _,tc:=range []struct{name,source,middle string;positive,fragment bool}{
        {"checked_formal_field",sample,`package middle
import "example.test/base"
func Value(){base.New().Find(base.Request{},true,&base.Destination{})}
`,true,false},
        {"checked_formal_field_fragment",sample,`package middle
import "example.test/base"
func Value(){base.New().Find(base.Request{},true,&base.Destination{})}
`,true,true},
        {"direct_scalar_key_fragment",scalar,`package middle
import "example.test/base"
func Value(){base.New().Find("k",true)}
`,true,true},
        {"scalar_only_opaque_cut_receiver_fragment",scalarData,`package middle
import "example.test/base"
func Value(){base.New().Find("k",true)}
`,true,true},
        {"parenthesized_guards",strings.Replace(strings.Replace(sample,"if d==nil","if (d==nil)",1),"if !ok","if (!ok)",1),"",true,false},
        {"wrong_error_key",strings.Replace(sample,"key:req.Key","key:req.Other",1),"",false,false},
        {"wrong_guard",strings.Replace(sample,"if !ok","if ok",1),"",false,false},
        {"wrong_guard_fragment",strings.Replace(sample,"if !ok","if ok",1),"",false,true},
        {"wrong_nil_guard",strings.Replace(sample,"if d==nil","if dst==nil",1),"",false,false},
        {"wrong_cut_receiver",strings.Replace(sample,"return entry.Read(req,verify,dst)","_ = entry; return (*Endpoint)(nil).Read(req,verify,dst)",1),"",false,false},
        {"extra_map_mutation",strings.Replace(sample,"return entry.Read(req,verify,dst)","delete(d.routes,req.Key);return entry.Read(req,verify,dst)",1),"",false,false},
        {"wrong_boolean_failure",strings.Replace(sample,"return false,badDirectory","return true,badDirectory",1),"",false,false},
    }{t.Run(tc.name,func(t *testing.T){
        middle:=tc.middle;if middle==""{middle=`package middle
import "example.test/base"
func Value(){base.New().Find(base.Request{},true,&base.Destination{})}
`}
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:tc.source,middle:middle,main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
        work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
        out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
        const root="go.method/v1:example.test/base#Directory.Find"
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
        if tc.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
        oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
        log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatalf("different clean opt-in source stop: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private map diagnostic emitted ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||!a.DiagnosticCensusOnly||a.DiagnosticFocus!=root||!a.DiagnosticFocusCutLocalIR||
            a.DiagnosticFocusCutFragment!=tc.fragment||!a.DiagnosticFocusCutsOnlyStop||report.NormalFailure!=reject||report.Stage!="source"||
            report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete{
            t.Fatalf("different private source-only selected map archive: %+v",a)
        }
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.RootCutsOnly||!focus.CompleteRootCutCensus||focus.Complete||focus.RootCutLocalIR==nil||focus.RootCutLocalIRRequested!=true||
            focus.RootCutFragmentRequested!=tc.fragment||len(focus.Bodies)!=1||focus.Bodies[0].ID!=root{t.Fatalf("different root cut census %+v",focus)}
        r:=focus.RootCutLocalIR
        if !tc.positive{
            if r.Status!="refused"||r.Failure==""||r.MapLookup!=nil||r.Fragment!=nil{t.Fatalf("unproved adjacent map effect admitted: %+v",r)}
            return
        }
        if len(focus.CutDeclarations)!=1||len(focus.Sites)!=1||r.Status!="local_ir_checked"||r.StartupExpanded||r.EmissionAuthority||r.ProviderAuthority||
            r.MapLookup==nil||r.Operations["map_lookup"]!=1||r.Operations["box"]!=1||r.Operations["method_ref"]!=1||r.Operations["call"]!=1||
            len(r.Calls)!=1||len(r.Returns)!=3||len(r.InstructionRows)!=r.Instructions||len(r.ValueRows)!=r.Values||len(r.PlaceRows)!=r.Places{
            t.Fatalf("different actual verified map IR proof: %+v",r)
        }
        m:=r.MapLookup
        if m.MapFieldOrdinal!=1||m.MapField==0||m.MapIndex==0||m.MapValue==0||m.KeyValue==0||m.Element==0||m.OK==0||m.Element==m.OK||
            m.ElementLocal==0||m.OKLocal==0||m.ElementLocal==m.OKLocal||m.NilGuard==0||m.Lookup==0||m.AbsentGuard==0||m.NilGuard==m.AbsentGuard||
            m.NilReturn==0||m.AbsentReturn==0||m.CutReturn==0||m.GlobalError==0||m.GlobalErrorLoad==0||m.ErrorRecord==0||m.ErrorBox==0||
            len(m.NilTargets)!=2||len(m.AbsentTargets)!=2||len(m.ErrorKeys)!=2||len(m.ErrorInputs)!=2||m.GlobalErrorFile==""||m.GlobalErrorDeclarationSHA==""{
            t.Fatalf("different complete actual selected map/typed error receipt: %+v",m)
        }
        scalarKey:=tc.source==scalar||tc.source==scalarData
        want:=[][]int{{0},{1}};if scalarKey{want=[][]int{{1},{0}}}
        for i,k:=range want{if len(m.ErrorKeys[i])!=1||m.ErrorKeys[i][0]!=k[0]{t.Fatal("different actual ordered checked error fields")}}
        call:=r.Calls[0]
        if call.Declaration!=focus.CutDeclarations[0]||call.ReceiverValue==0||call.MethodValue==0||call.Symbol==0||call.Instance==0||call.Block!=m.CutReturn||len(call.Results)!=2{
            t.Fatalf("different actual opaque receiver cut ABI: %+v",call)
        }
        if tc.fragment{
            typedIRQualifyNeutralSelectedMapFragment(t,work,tc.source,scalarKey,tc.source==scalarData,r)
        }else if r.Fragment!=nil{t.Fatal("unrequested fragment")}
    })}
}

func TestTypedIRArchiveRootCutSelectedMapStatusStoreOrder(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    const source=`package main
type End struct{ V int }
func sample(m map[uint64]*End,key uint64)(*End,bool){
    value,present:=m[key]
    if !present{return nil,false}
    return value,true
}
func main(){sample(nil,7)}
`
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    bindings,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,bindings);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    var f *IRFunction
    for _,fn:=range p.Functions{if p.Symbols[fn.Symbol].Name=="sample"{if f!=nil{t.Fatal("ambiguous actual checked sample")};f=fn}}
    if f==nil{t.Fatal("missing actual checked sample")}
    locate:=func()(block IRBlockID,lookup,elementStore,okStore,statusLoad int){
        lookup,elementStore,okStore,statusLoad=-1,-1,-1,-1
        var element,present,status IRValueID
        var statusBlock IRBlockID
        for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
            if i.Op==IRMapLookup&&len(i.Results)==2{
                if block!=0{t.Fatal("duplicate actual comma-ok lookup")}
                block=b.ID;lookup=j;element=i.Results[0];present=i.Results[1]
            }
            if i.Op==IRUnary&&i.Token==token.NOT&&len(i.Inputs)==1{if status!=0{t.Fatal("duplicate actual presence predicate")};status=i.Inputs[0];statusBlock=b.ID}
        }}
        if block==0||status==0||statusBlock!=block{t.Fatal("missing same-block actual map presence predicate")}
        for j,i:=range f.Blocks[block].Instrs{
            if i.Op==IRStore&&len(i.Inputs)==1{
                if i.Inputs[0]==element{elementStore=j}
                if i.Inputs[0]==present{okStore=j}
            }
            if i.Op==IRLoad&&len(i.Results)==1&&i.Results[0]==status{statusLoad=j}
        }
        if lookup<0||elementStore<0||okStore<0||statusLoad<0{t.Fatal("missing actual typed map store/status chronology")}
        return
    }
    block,l,element,ok,status:=locate()
    if !typedIRArchiveRootMapStoresBeforeStatus(block,block,l,element+1,ok+1,status){t.Fatal("actual source map proof rejected physical store order")}
    ops:=f.Blocks[block].Instrs
    // Keep the original typed SSA result, source span, actual local
    // declaration and all stores. Only move the status read to the
    // position just before its store in the same block.
    if ok>=status||status>=len(ops){t.Fatal("different actual neutral read/store order")}
    changed:=append([]IRInstr{},ops[:ok]...)
    changed=append(changed,ops[status])
    changed=append(changed,ops[ok:status]...)
    changed=append(changed,ops[status+1:]...)
    f.Blocks[block].Instrs=changed
    verifyErr:=verifyTypedIR(p)
    b2,l2,el2,ok2,status2:=locate()
    accepted:=typedIRArchiveRootMapStoresBeforeStatus(b2,b2,l2,el2+1,ok2+1,status2)
    f.Blocks[block].Instrs=ops
    if verifyErr!=nil||accepted||verifyTypedIR(p)!=nil{t.Fatalf("ordinary-verifier-valid hoisted local read not independently refused/restored: %v",verifyErr)}
}


func TestTypedIRArchiveRootCutSelectedMapExactOwnedSlots(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
    archiveTestProfile(t)
    // The ordinary verifier independently accepts an alternate owned
    // local carrying the same checked object, type, name and span. The
    // private source proof must still distinguish that alternate slot
    // from the actual source instance receiver, formal or map result.
    const source=`package main
type Key struct { ID uint64; Other uint64 }
type End struct { V bool }
type Dir struct { routes map[uint64]*End }
func(e *End) Read(key Key,verify bool)bool{return verify}
func(e *End) ReadScalar(key uint64,verify bool)bool{return verify}
func(d *Dir) Find(key Key,verify bool)(bool,bool){
    if d==nil{return false,false}
    value,present:=d.routes[key.ID]
    if !present{return false,false}
    return value.Read(key,verify),true
}
func(d *Dir) FindScalar(key uint64,verify bool)(bool,bool){
    if d==nil{return false,false}
    value,present:=d.routes[key]
    if !present{return false,false}
    return value.ReadScalar(key,verify),true
}
func main(){var d *Dir;d.Find(Key{ID:7},true);d.FindScalar(7,true)}
`
    p:=diagnosticCheckedCommand(t,source)
    p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal(e)}
    for _,name:=range []string{"Find","FindScalar"}{t.Run(name,func(t *testing.T){
        var f *IRFunction
        for _,fn:=range p.Functions{if p.Symbols[fn.Symbol].Name==name{if f!=nil{t.Fatal("ambiguous actual map source root")};f=fn}}
        if f==nil||f.Decl==nil||len(f.Decl.Body.List)!=4{t.Fatal("missing actual ordinary checked map method")}
        fn,ok:=p.Symbols[f.Symbol].Object.(*types.Func);if !ok{t.Fatal("missing actual checked ordinary method")}
        sig:=fn.Type().(*types.Signature);info:=p.SourcePackage(f.Package).Info
        assignment,ok:=f.Decl.Body.List[1].(*ast.AssignStmt);if !ok||len(assignment.Lhs)!=2{t.Fatal("actual comma-ok source declaration")}
        element,ok:=info.Defs[assignment.Lhs[0].(*ast.Ident)].(*types.Var);if !ok{t.Fatal("actual element local")}
        present,ok:=info.Defs[assignment.Lhs[1].(*ast.Ident)].(*types.Var);if !ok{t.Fatal("actual status local")}
        slots,e:=typedIRArchiveRootMapCanonicalSlots(p,b,f,sig,p.SpanNode(assignment),element,present,nil)
        if e!=nil||typedIRArchiveRootMapPlaceSlotCustody(p,f,slots)!=nil{t.Fatalf("actual checked source slot proof refused: %v",e)}
        producers:=map[IRValueID]IRInstr{}
        var nilGuard,lookup,absence,method,call IRInstr
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            for _,v:=range op.Results{producers[v]=op}
            switch op.Op{
            case IRIsNil:nilGuard=op
            case IRMapLookup:lookup=op
            case IRUnary:if op.Token==token.NOT{absence=op}
            case IRMethodRef:method=op
            case IRCall:call=op
            }
        }}
        placeOf:=func(v IRValueID)IRPlaceID{
            op,ok:=producers[v];if !ok||op.Op!=IRLoad||len(op.Places)!=1{t.Fatalf("missing actual sampled source slot load: %+v",op)}
            return op.Places[0]
        }
        if len(nilGuard.Inputs)!=1||len(lookup.Places)!=1||len(lookup.Results)!=2||len(absence.Inputs)!=1||
            len(method.Inputs)!=1||len(method.Results)!=1||call.Callee!=method.Results[0]||len(call.Inputs)!=2{t.Fatal("different actual ordinary map source operand geometry")}
        mapIndex:=f.Places[lookup.Places[0]]
        keyPlace:=placeOf(mapIndex.Index)
        if name=="Find"{
            if f.Places[keyPlace].Kind!=IRPlaceField||f.Places[keyPlace].Parent==0{t.Fatal("missing actual checked key field parent")}
            keyPlace=f.Places[keyPlace].Parent
        }
        var elementStore,statusStore IRPlaceID
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op==IRStore&&len(op.Inputs)==1&&len(op.Places)==1{
                if op.Inputs[0]==lookup.Results[0]{elementStore=op.Places[0]}
                if op.Inputs[0]==lookup.Results[1]{statusStore=op.Places[0]}
            }
        }}
        cases:=[]struct{name string;place IRPlaceID;want IRSymbolID}{
            {"receiver-nil-load",placeOf(nilGuard.Inputs[0]),f.Receiver},
            {"lookup-key-parent-or-scalar",keyPlace,f.Params[0]},
            {"forwarded-key-formal",placeOf(call.Inputs[0]),f.Params[0]},
            {"forwarded-verify-formal",placeOf(call.Inputs[1]),f.Params[1]},
            {"map-element-store",elementStore,slots[element]},
            {"map-status-store",statusStore,slots[present]},
            {"map-status-load",placeOf(absence.Inputs[0]),slots[present]},
            {"map-cut-receiver-load",placeOf(method.Inputs[0]),slots[element]},
        }
        for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
            if tc.place==0||int(tc.place)>=len(f.Places)||f.Places[tc.place].Kind!=IRPlaceSymbol||f.Places[tc.place].Symbol!=tc.want{
                t.Fatal("different actual original owned slot before copied control")
            }
            original:=f.Places[tc.place];symbols,owned:=p.Symbols,f.Locals
            alternate:=p.Symbols[tc.want];alternate.ID=IRSymbolID(len(symbols))
            p.Symbols=append(append([]IRSymbol{},symbols...),alternate)
            f.Locals=append(append([]IRSymbolID{},owned...),alternate.ID)
            defer func(){f.Places[tc.place]=original;p.Symbols=symbols;f.Locals=owned}()
            // An unused alternate does not affect this exact-use helper;
            // the full selected map profile additionally has only its two
            // actual declared locals. Retarget exactly one physical use.
            copiedSlots,e:=typedIRArchiveRootMapCanonicalSlots(p,b,f,sig,p.SpanNode(assignment),element,present,nil)
            if e!=nil||typedIRArchiveRootMapPlaceSlotCustody(p,f,copiedSlots)!=nil||verifyTypedIR(p)!=nil{
                t.Fatalf("different verifier-valid unused owned alternate: %v",e)
            }
            f.Places[tc.place].Symbol=alternate.ID
            ordinaryErr:=verifyTypedIR(p)
            privateErr:=typedIRArchiveRootMapPlaceSlotCustody(p,f,copiedSlots)
            f.Places[tc.place]=original;p.Symbols=symbols;f.Locals=owned
            if ordinaryErr!=nil||privateErr==nil||privateErr.Error()!="different actual map source slot symbol ID"||
                verifyTypedIR(p)!=nil||typedIRArchiveRootMapPlaceSlotCustody(p,f,slots)!=nil{
                t.Fatalf("different verifier-valid copied duplicate-slot rejection/restore: ordinary=%v, exact=%v",ordinaryErr,privateErr)
            }
        })}
    })}
}
