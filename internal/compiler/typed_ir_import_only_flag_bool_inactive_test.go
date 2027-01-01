package compiler

import (
    "strings"
    "testing"
)

// The ordinary flag.Bool/Parse provider supplies no fixed-capsule
// observer, operation or startup authority. Recognize only nil; even a
// provisional descriptor without a ready action must be refused.
func TestTypedIRImportOnlyFlagBoolMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    inactive:=func(){
        t.Helper()
        rows,err:=typedIRImportOnlyKnownProviders(p,q)
        if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
            rows[1].role!="stock"||rows[1].owner!=s{
            t.Fatalf("different fixed capsule inactive flag provider census: %v %v",rows,err)
        }
    }
    inactive()
    for _,provider:=range []*typedIRFlagBoolProvider{
        {},
        {transaction:s},
        {transaction:s,ready:true},
    }{
        s.flagBool=provider
        if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
            !strings.Contains(err.Error(),"flag.Bool/Parse provider is outside dependency capsule scope"){
            t.Fatalf("ordinary flag provider entered fixed capsule: %v %v",rows,err)
        }
    }
    s.flagBool=nil
    inactive()
}
