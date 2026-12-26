package compiler

import (
    "go/types"
    "strings"
    "testing"
)

// The ordinary Math projection contributes no owner or observer in the
// fixed dependency capsule. Accept nil and an actually inert descriptor
// for the exact program, and reject every active or misbound component.
func TestTypedIRImportOnlyMathPureMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    inactive:=func(){
        t.Helper()
        rows,err:=typedIRImportOnlyKnownProviders(p,q)
        if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||rows[1].role!="stock"||rows[1].owner!=s{
            t.Fatalf("different fixed capsule inert Math provider census: %v %v",rows,err)
        }
    }
    inactive()
    s.mathPure=&typedIRMathPureProvider{program:p,owners:map[*types.Package]bool{}}
    inactive()
    stock:=types.NewPackage("math","math")
    source:=types.NewPackage("example.invalid/source","source")
    for _,provider:=range []*typedIRMathPureProvider{
        {program:&IRProgram{}},
        {program:p,stock:stock},
        {program:p,receipt:&typedIRMathPureSourceReceipt{}},
        {program:p,owners:map[*types.Package]bool{source:true}},
    }{
        s.mathPure=provider
        if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||!strings.Contains(err.Error(),"stock math provider is outside dependency capsule scope"){
            t.Fatalf("active or misbound ordinary Math provider entered capsule: %v %v",rows,err)
        }
    }
}
