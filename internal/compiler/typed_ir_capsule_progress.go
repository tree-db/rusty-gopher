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
