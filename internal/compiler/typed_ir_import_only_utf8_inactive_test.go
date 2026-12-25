package compiler

import (
    "strings"
    "testing"
)

// The ordinary UTF-8 provider has no permission in a fixed dependency
// capsule. Recognize the explicit nil descriptor without adding a role;
// reject activation even before any nonempty observer manifest could
// claim it. The reflection field census remains otherwise unchanged.
func TestTypedIRImportOnlyUTF8MustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different fixed capsule inactive UTF8 provider census: %v %v",rows,err)
    }
    s.utf8=&typedIRUTF8Provider{}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"unicode/utf8 provider is outside dependency capsule scope"){
        t.Fatalf("active ordinary UTF8 provider was not refused: %v %v",rows,err)
    }
}
