package compiler

import (
    "fmt"
    "testing"
)

// Pure source-level diagnostic controls only: no actual cache, selected
// graph, module pin, foreign source or emitter authority is constructed.
func TestTypedIRArchivedSourceAdmissionLimitsDiagnostics(t *testing.T){
    profile:=typedIRGoEnvironment{GOVERSION:"go1.26.3",GOOS:"linux",GOARCH:"amd64",
        GOAMD64:"v1",CGO_ENABLED:"0",GOFIPS140:"off",GOPROXY:"off",GONOPROXY:"none",
        GOSUMDB:"off",GOVCS:"*:off",GOROOT:"test-nonempty",GOMODCACHE:"test-nonempty",GOCACHE:"test-nonempty"}
    if !typedIRDependencyCapsuleProfile(profile){t.Fatal("source-only valid predicate control")}
    for _,counts:=range [][2]int{{1,1},{512,8},{512,1},{1,8},{17,2}}{
        if err:=typedIRArchivedSourceAdmissionLimits(profile,counts[0],counts[1]);err!=nil{
            t.Fatal("existing fixed admission boundary changed",counts,err)
        }
    }
    const graph="archived source checker selected graph outside fixed admission limits (profile accepted=true; selected package rows=%d, allowed 1..512; external module pins=%d, allowed 1..8)"
    for _,counts:=range [][2]int{{0,1},{513,1},{1,0},{1,9},{513,9},{-1,1},{1,-1}}{
        want:=fmt.Sprintf(graph,counts[0],counts[1])
        if err:=typedIRArchivedSourceAdmissionLimits(profile,counts[0],counts[1]);err==nil||err.Error()!=want{
            t.Fatal("different exact count-limit refusal",counts,err,want)
        }
    }
    invalid:=profile
    invalid.GOPROXY="not-cache-only"
    const badProfile="archived source checker requires the fixed ordinary cached Go profile (profile accepted=false; selected package rows=%d; external module pins=%d)"
    for _,counts:=range [][2]int{{1,1},{512,8},{513,9},{0,0}}{
        want:=fmt.Sprintf(badProfile,counts[0],counts[1])
        if err:=typedIRArchivedSourceAdmissionLimits(invalid,counts[0],counts[1]);err==nil||err.Error()!=want{
            t.Fatal("different exact profile refusal",counts,err,want)
        }
    }
}
