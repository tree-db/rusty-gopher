package compiler

import (
    "encoding/json"
    "os"
    "testing"
)

func TestTypedIRManualArchivedStartupManifest(t *testing.T){
    raw,err:=os.ReadFile("../../testdata/typed_ir/archive_resource_startup_neutral/resource-manifest.json.txt")
    if err!=nil{t.Fatal(err)}
    actual,err:=typedIRDecodeManualOrdinaryResourceInput(raw)
    if err!=nil||actual.Schema!=typedIRManualArchivedStartupResourceSchema||actual.Startup==nil||
        actual.Startup.Ordinal!=1||actual.Startup.Variable!="ready"{t.Fatalf("actual startup-only manifest: %#v %v",actual.Startup,err)}
    // Ordinal zero is syntactically valid; this is a decoder check,
    // not a claim that the fixture's actual checked source root is 0.
    var zero map[string]any
    if err=json.Unmarshal(raw,&zero);err!=nil{t.Fatal(err)}
    zero["startup"].(map[string]any)["ordinal"]=0
    explicitZero,e:=json.Marshal(zero);if e!=nil{t.Fatal(e)}
    decodedZero,e:=typedIRDecodeManualOrdinaryResourceInput(explicitZero)
    if e!=nil||decodedZero.Startup==nil||decodedZero.Startup.Ordinal!=0{t.Fatalf("valid explicit startup ordinal zero: %v",e)}
    cases:=[]func(map[string]any){
        func(x map[string]any){x["schema"]=typedIRManualArchivedResourceSchema},
        func(x map[string]any){delete(x,"startup")},
        func(x map[string]any){x["startup"].(map[string]any)["ordinal"]=-1},
        func(x map[string]any){x["startup"].(map[string]any)["ordinal"]=nil},
        func(x map[string]any){x["startup"].(map[string]any)["go_file"]="../foreign.go"},
        func(x map[string]any){x["startup"].(map[string]any)["lhs_end"]=0},
        func(x map[string]any){x["startup"].(map[string]any)["manual_manifest_sha256"]=""},
        func(x map[string]any){x["startup"].(map[string]any)["unproved_noop"]=true},
    }
    for j,mutate:=range cases{
        var copy map[string]any
        if err=json.Unmarshal(raw,&copy);err!=nil{t.Fatal(err)}
        mutate(copy);body,e:=json.Marshal(copy);if e!=nil{t.Fatal(e)}
        if _,e=typedIRDecodeManualOrdinaryResourceInput(body);e==nil{t.Fatalf("unexpected malformed startup manifest admission %d",j)}
    }
    if typedIRManualArchiveResourceSchema(typedIRManualOrdinaryResourceSchema)||
        !typedIRManualArchiveResourceSchema(typedIRManualArchivedResourceSchema)||
        !typedIRManualArchiveResourceSchema(typedIRManualArchivedStartupResourceSchema){t.Fatal("different explicit archive resource schema eligibility")}
}
