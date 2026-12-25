package compiler

import (
    "strings"
    "testing"
)

func TestTypedIRManualCapsuleLocalResourceAssetNamespace(t *testing.T){
    valid:=[]typedIRManualLocalResourceOperationSpec{
        {Role:"vlog_construct"}, {Role:"vlog_scan"}, {Role:"vlog_contains"}, {Role:"vlog_retire"},
    }
    if err:=typedIRManualCapsuleLocalResourceAssetNamespace(valid);err!=nil{
        t.Fatalf("actual capsule operation role roster rejected: %v",err)
    }
    if got:=typedIRManualCapsuleLocalResourceModuleName("vlog_scan");got!="manual_local_resource_vlog_scan"{
        t.Fatalf("existing capsule asset stem changed: %s",got)
    }
    for _,ops:=range [][]typedIRManualLocalResourceOperationSpec{
        {{Role:"scan"},{Role:"scan_source"}},
        {{Role:"scan_source"},{Role:"scan"}},
    }{
        if err:=typedIRManualCapsuleLocalResourceAssetNamespace(ops);err==nil||
            !strings.Contains(err.Error(),"ambiguous capsule local resource output asset")||
            !strings.Contains(err.Error(),"src/manual_local_resource_scan_source.rs"){
            t.Fatalf("capsule wrapper/hand collision not rejected at namespace admission: %v",err)
        }
    }
}
