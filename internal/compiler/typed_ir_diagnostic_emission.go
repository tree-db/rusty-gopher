package compiler

// A function can lower and verify successfully yet be refused by the
// actual Rust renderer. These optional body-local observations are not
// Cargo results, a partial crate or a new manual override entitlement.

import (
    "fmt"
    "reflect"
)

type typedIRDiagnosticEmissionBody struct {
    Instance typedIRDiagnosticInstance `json:"instance"`
    Status string `json:"status"`
    Failure *typedIRDiagnosticFailure `json:"failure,omitempty"`
    Detail string `json:"detail,omitempty"`
}
type typedIRDiagnosticEmissionReport struct {
    Status string `json:"status"`
    Original *typedIRDiagnosticEmissionBody `json:"original_body,omitempty"`
    Bodies []typedIRDiagnosticEmissionBody `json:"bodies"`
    Attempted int `json:"attempted"`
    Unmapped int `json:"unmapped"`
    Limits []string `json:"limits"`
}

func typedIRDiagnosticEmitBody(p *IRProgram,row typedIRDiagnosticInstance,err error) typedIRDiagnosticEmissionBody {
    out:=typedIRDiagnosticEmissionBody{Instance:row,Status:"body_render_checked"}
    if err==nil{return out}
    out.Status="direct_emit_failure"
    out.Detail=err.Error()
    // The actual selected function boundary already identifies its
    // owner. A renderer without a checked source span remains an
    // unlocated refusal; never invent a Go position from a name.
    x,ok:=err.(*irRustError)
    if !ok||x==nil||p==nil||p.Compiler==nil||p.Compiler.fs==nil||x.span.File!=row.Span.File||
        x.span.File==0||int(x.span.File)>=len(p.Files)||x.span.Start<row.Span.Start||
        x.span.End<x.span.Start||x.span.End>row.Span.End{return out}
    file:=p.Files[x.span.File]
    if file.Path!=row.GoFile||file.AST==nil||x.span.End>len(file.Source){return out}
    tf:=p.Compiler.fs.File(file.AST.Pos())
    if tf==nil||x.span.Start<0||x.span.Start>tf.Size(){return out}
    pos:=tf.PositionFor(tf.Pos(x.span.Start),false)
    if pos.Line<1||pos.Column<1{return out}
    out.Failure=&typedIRDiagnosticFailure{Stage:"emit",
        Reject:Reject{"typed-ir-unsupported",file.Path,pos.Line,pos.Column,x.message},
        Span:x.span,FrameSpan:row.Span}
    return out
}

func typedIRDiagnosticSameEmitError(a,b error)bool{
    if a==nil||b==nil{return a==nil&&b==nil}
    if x,ok:=a.(*irRustError);ok{
        y,yes:=b.(*irRustError)
        return yes&&x!=nil&&y!=nil&&x.span==y.span&&x.message==y.message
    }
    return reflect.TypeOf(a)==reflect.TypeOf(b)&&a.Error()==b.Error()
}

// Only the already verified ordinary graph without stateful emission
// captures can be probed with a fresh body renderer. The original
// normal render returned an error; no additional rendered bytes are
// published or considered a successful whole-program emission.
func typedIRDiagnosticPlainEmitProfile(t *typedIRDiagnosticTxn,e irRustEmitter)bool{
    p,q:=e.p,e.interfaces
    if !(t!=nil&&p!=nil&&p.Compiler!=nil&&q!=nil&&q.program==p&&q.stock!=nil&&q.stock.matches(p,q)&&
        q.familyBindings==t.bindings&&!q.inventoryPending&&
        p.archiveSource==nil&&!t.maintenanceExpected&&p.manualPlan==nil&&
        p.externalPlan==nil&&p.externalValueStartup==nil&&p.externalManualProvider==nil&&
        p.dependencyCapsuleInput==nil&&p.dependencyCapsuleProgram==nil&&p.manualUnsafeRegions==nil&&
        p.manualOrdinaryResources==nil&&p.manualResourcePlan==nil&&p.manualLocalResourcePlan==nil&&
        p.localSourceDisposition==nil&&p.selectedSourceDispositions==nil&&
        len(p.TestRoots)==0&&p.TestingPackage==nil&&p.TestingType==nil&&
        p.boundedSpreadAppend==nil&&p.Compiler.heapProfileName==""&&
        e.privateAppend==nil&&e.privateAppendPhases==nil&&e.ordinaryResource==nil){return false}
    // First admit all-checked local package graphs only. No opaque
    // provider render state or hidden asset capture participates in
    // the independent body probe; the real normal owner is still
    // recorded for commands with retained external/stock imports.
    for _,owner:=range p.Packages[1:]{
        if owner.Source==nil||owner.Source.Type==nil{return false}
        for _,dep:=range owner.Source.Type.Imports(){
            if dep==nil||p.packageIDs[dep]==0{return false}
        }
    }
    return true
}

// Called at the actual first failing normal body boundary, not from a
// guessed Go line. A separate fresh emitter struct has no mutable
// physical output capture or partial string builder. It reads the same
// already checked source/IR/interface/provider transaction. The
// original normal failure always survives, including an internal panic
// during this optional investigation.
func(t *typedIRDiagnosticTxn) noteEmissionFailure(e irRustEmitter,fn *IRFunction,normal error){
    if t==nil||t.program!=e.p||t.stage!="emit"||normal==nil{return}
    r:=&typedIRDiagnosticEmissionReport{Status:"owner_only",
        Bodies:[]typedIRDiagnosticEmissionBody{},
        Limits:[]string{"Body-local Rust render checks are not a successful crate or Cargo compilation."}}
    t.emission=r
    defer func(){
        if recover()!=nil{
            r.Status="owner_only";r.Bodies=[]typedIRDiagnosticEmissionBody{};r.Attempted=0;r.Unmapped=0
            r.Limits=append(r.Limits,"Independent renderer investigation encountered an internal refusal; partial results discarded.")
        }
    }()
    if !t.graphBound||!t.graphCurrent||!t.inventoryComplete||t.bindings==nil||t.bindings.Program!=e.p{
        r.Status="unavailable";r.Limits=append(r.Limits,"No complete current checked body graph.");return
    }
    if err:=t.snapshot();err!=nil{
        r.Status="unavailable";r.Limits=append(r.Limits,"Checked input snapshot unavailable: "+err.Error());return
    }
    original,err:=typedIRDiagnosticInstanceForFunction(t.bindings,fn)
    if err!=nil{
        r.Status="unavailable";r.Limits=append(r.Limits,"Original renderer body identity not established: "+err.Error());return
    }
    first:=typedIRDiagnosticEmitBody(e.p,original,normal)
    r.Original=&first
    if !t.manualReady||!typedIRDiagnosticPlainEmitProfile(t,e){
        r.Limits=append(r.Limits,"Additional body-local render probes are limited to the plain ordinary all-checked local package command profile (no opaque imports).");return
    }
    bodies:=make([]typedIRDiagnosticEmissionBody,0,len(e.p.Functions))
    replayed:=false
    unmapped:=0
    for _,candidate:=range e.p.Functions{
        row,err:=typedIRDiagnosticInstanceForFunction(t.bindings,candidate)
        if err!=nil{unmapped++;continue}
        // Fresh per body; never reuse the normal failed emitter or
        // append to its strings.Builder / source map / crate files.
        fresh:=irRustEmitter{p:e.p,interfaces:e.interfaces,recursiveSlices:e.recursiveSlices,panicDeferContext:e.panicDeferContext,negativeShift:e.negativeShift,recoverPlan:e.recoverPlan,defaultGlobalAppend:e.defaultGlobalAppend}
        if e.frozenArrays!=nil{fresh.frozenArrays=e.frozenArrays;fresh.complexScalars=e.complexScalars}
        _,probe:=fresh.function(candidate)
        if candidate==fn{
            if !typedIRDiagnosticSameEmitError(normal,probe){
                r.Limits=append(r.Limits,"Independent first renderer refusal did not match the original normal error; additional claims discarded.");return
            }
            replayed=true
        }
        bodies=append(bodies,typedIRDiagnosticEmitBody(e.p,row,probe))
    }
    if !replayed{
        r.Limits=append(r.Limits,"Original body not independently rendered; additional claims discarded.");return
    }
    r.Bodies=bodies;r.Attempted=len(bodies);r.Unmapped=unmapped
    r.Status="complete"
    if unmapped!=0{r.Status="partial";r.Limits=append(r.Limits,fmt.Sprintf("%d actual body identities were unproved and not rendered.",unmapped))}
}
