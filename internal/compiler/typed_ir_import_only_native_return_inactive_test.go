package compiler

import (
    "strings"
    "testing"
)

func TestTypedIRImportOnlyNativeReturnedFamilyMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    s:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=s
    rows,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||
        rows[1].role!="stock"||rows[1].owner!=s{
        t.Fatalf("different fixed capsule inactive native return census: %v %v",rows,err)
    }
    fail:=func(){
        t.Helper()
        if rows,err:=typedIRImportOnlyKnownProviders(p,q);err==nil||rows!=nil||
            !strings.Contains(err.Error(),"native returned family proof is outside dependency capsule scope"){
            t.Fatalf("ordinary native return proof reached fixed capsule census: %v %v",rows,err)
        }
    }
    q.nativeReturned=&typedIRNativeReturnProof{}
    fail()
    q.nativeReturned=nil
    q.nativeReturnBuilding=true
    fail()
    q.nativeReturnBuilding=false
    p.dependencyCapsuleInput=&typedIRDependencyCapsuleInput{}
    if typedIRNativeReturnedOrdinaryProfile(p){t.Fatal("fixed capsule reached ordinary native family proof phase")}
    p.dependencyCapsuleInput=nil
    p.privateBoundedValueAppend=&typedIRPrivateBoundedValueAppendProof{}
    if typedIRNativeReturnedOrdinaryProfile(p){t.Fatal("restricted capacity proof reached ordinary native family proof phase")}
}
