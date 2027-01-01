package compiler

import (
    "strings"
    "testing"
)

// A represented ordinary sync startup action adds neither a provider
// nor an initialization effect to the fixed dependency capsule.
func TestTypedIRImportOnlyRepresentedSyncStartupMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different fixed capsule inactive sync startup action census: %v %v",rows,err)
    }
    s.syncStartup=&typedIRSyncStartup{}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"represented sync startup action is outside dependency capsule scope"){
        t.Fatalf("active ordinary sync startup action was not refused: %v %v",rows,err)
    }
    s.syncStartup=nil
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err!=nil||len(rows)!=2||
        rows[0].role!="interface"||rows[0].owner!=q||rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different restored fixed capsule census: %v %v",rows,err)
    }
}
