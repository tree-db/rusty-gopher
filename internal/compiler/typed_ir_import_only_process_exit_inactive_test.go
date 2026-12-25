package compiler

import (
    "strings"
    "testing"
)

// The ordinary process-exit descriptor has no authority in the fixed
// dependency capsule. An inactive field is known but does not add a role.
func TestTypedIRImportOnlyProcessExitMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different fixed capsule inactive process-exit provider census: %v %v",rows,err)
    }
    s.processExit=&typedIRProcessExitProvider{}
    if rows,err=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
        !strings.Contains(err.Error(),"os.Exit provider is outside dependency capsule scope"){
        t.Fatalf("active ordinary process-exit provider was not refused: %v %v",rows,err)
    }
}
