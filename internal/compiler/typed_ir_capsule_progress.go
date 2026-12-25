package compiler

// Explicit diagnostic timing for an ordinary fixed dependency capsule
// process. The previous default and no-grant preflight emit no trace.
// A progress event is not a source/effect/provider receipt. A new phase
// closes the preceding one; a refusal or process timeout leaves the
// actual last started phase visibly incomplete.

import (
    "encoding/json"
    "fmt"
    "os"
    "time"
)

type typedIRCapsulePhaseProgress struct {
    started,phaseStarted time.Time
    current string
    ordinal int
}
type typedIRCapsulePhaseEvent struct {
    Schema string `json:"schema"`
    Sequence int `json:"sequence"`
    Phase string `json:"phase"`
    Event string `json:"event"`
    TotalElapsedNS int64 `json:"total_elapsed_ns"`
    PhaseElapsedNS int64 `json:"phase_elapsed_ns"`
}
func newTypedIRCapsulePhaseProgress(capsuleManifest,nativeManifest string)*typedIRCapsulePhaseProgress{
    if capsuleManifest==""||nativeManifest==""||os.Getenv("GO2RUST_TYPED_IR_CAPSULE_PROGRESS")!="1"{return nil}
    return &typedIRCapsulePhaseProgress{started:time.Now()}
}
func(t *typedIRCapsulePhaseProgress) emit(now time.Time,event string,phaseNS int64){
    raw,err:=json.Marshal(typedIRCapsulePhaseEvent{
        Schema:"go2rust-typed-ir-capsule-phase/v1",Sequence:t.ordinal,Phase:t.current,Event:event,
        TotalElapsedNS:now.Sub(t.started).Nanoseconds(),PhaseElapsedNS:phaseNS,
    })
    if err==nil{fmt.Fprintf(os.Stderr,"GO2RUST_CAPSULE_PHASE %s\n",raw)}
}
func(t *typedIRCapsulePhaseProgress)phase(name string){
    if t==nil{return}
    now:=time.Now()
    if t.current!=""{t.emit(now,"done",now.Sub(t.phaseStarted).Nanoseconds())}
    t.ordinal++;t.current=name;t.phaseStarted=now;t.emit(now,"start",0)
}
func(t *typedIRCapsulePhaseProgress)finish(){
    if t==nil||t.current==""{return}
    now:=time.Now();t.emit(now,"done",now.Sub(t.phaseStarted).Nanoseconds());t.current=""
}

// Optional inclusive timings for the actual complete outer scan. These
// are diagnostic only and never part of a source/effect/provider receipt.
type typedIRCapsuleOuterScanOwnerTiming struct{
    Path string `json:"path"`
    ElapsedNS int64 `json:"elapsed_ns"`
}
type typedIRCapsuleOuterScanProfile struct{
    started time.Time
    Schema string `json:"schema"`
    TotalNS int64 `json:"total_ns"`
    CompletedOwners int `json:"completed_owners"`
    CommonPrepares int `json:"common_prepares"`
    StandaloneZeroCrossings int `json:"standalone_zero_crossing_count"`
    StageNS map[string]int64 `json:"stage_ns"`
    SlowOwners []typedIRCapsuleOuterScanOwnerTiming `json:"slowest_completed_owners"`
}
func(t *typedIRCapsulePhaseProgress) outerScanProfile()*typedIRCapsuleOuterScanProfile{
    if t==nil{return nil}
    return &typedIRCapsuleOuterScanProfile{started:time.Now(),Schema:"go2rust-typed-ir-outer-scan-profile/v1",
        StageNS:map[string]int64{},SlowOwners:[]typedIRCapsuleOuterScanOwnerTiming{}}
}
func(p *typedIRCapsuleOuterScanProfile) mark()time.Time{
    if p==nil{return time.Time{}}
    return time.Now()
}
func(p *typedIRCapsuleOuterScanProfile) record(stage string,start time.Time){
    if p==nil{return}
    p.StageNS[stage]+=time.Since(start).Nanoseconds()
    if stage=="common_prelude"{p.CommonPrepares++}
    if stage=="standalone_zero_crossing"{p.StandaloneZeroCrossings++}
}
func(p *typedIRCapsuleOuterScanProfile) ownerDone(path string,start time.Time){
    if p==nil{return}
    p.CompletedOwners++
    row:=typedIRCapsuleOuterScanOwnerTiming{Path:path,ElapsedNS:time.Since(start).Nanoseconds()}
    p.SlowOwners=append(p.SlowOwners,row)
    for j:=len(p.SlowOwners)-1;j>0;j--{
        x,y:=p.SlowOwners[j-1],p.SlowOwners[j]
        if x.ElapsedNS>y.ElapsedNS||(x.ElapsedNS==y.ElapsedNS&&x.Path<y.Path){break}
        p.SlowOwners[j-1],p.SlowOwners[j]=y,x
    }
    if len(p.SlowOwners)>5{p.SlowOwners=p.SlowOwners[:5]}
}
func(p *typedIRCapsuleOuterScanProfile) finish(){
    if p==nil{return}
    p.TotalNS=time.Since(p.started).Nanoseconds()
    raw,err:=json.Marshal(p)
    if err==nil{fmt.Fprintf(os.Stderr,"GO2RUST_CAPSULE_SCAN_PROFILE %s\n",raw)}
}
