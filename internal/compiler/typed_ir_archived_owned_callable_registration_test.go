package compiler

import (
    "encoding/json"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

func TestTypedIRArchivedCallableRegistrationClosedInput(t *testing.T){
    // Synthetic source manifest schema only; this test does not
    // authorize any native or stock source provider.
    raw:=[]byte("{\n  \"schema\": \"go2rust-manual-adapters/v13\",\n  \"source_policy\": \"ordinary-archived-owned-cut-with-startup-registrations-v1\",\n  \"startup_manifest_file\": \"startup-adapters.json\",\n  \"startup_manifest_sha256\": \"af2b86558cee0c2bb15ce7d2a487eaeb82032b28c0680302ad2ebe78ce32a9aa\",\n  \"opaque_callable_registrations\": [\n    {\n      \"package\": \"golang.org/x/sys/cpu\",\n      \"native_package_index\": 140,\n      \"explicit_init_ordinal\": 1,\n      \"root_owner\": \"go.source-region/v1:golang.org/x/sys/cpu#@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv_go121.go:312\",\n      \"go_file\": \"@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv_go121.go\",\n      \"go_sha256\": \"6eee9d1a593dce53d22545dc5d5f6ed9127a43e6568ef5f5521920946510d445\",\n      \"root_start\": 312,\n      \"root_end\": 356,\n      \"root_sha256\": \"1c21397555f43bd49623f610ff1816c3e3555d05c553d126d98ba5057c8751c1\",\n      \"use_start\": 339,\n      \"use_end\": 354,\n      \"use_sha256\": \"b1b94920186bded79df2af3492e4c7df156f5055d5d345f2f134d189fc581007\",\n      \"bodyless_id\": \"go.func/v1:golang.org/x/sys/cpu#runtime_getAuxv\",\n      \"bodyless_start\": 278,\n      \"bodyless_end\": 310,\n      \"bodyless_sha256\": \"ee7d6c335916266e3dc4a12019320ca700c60cf8c2e50ae965311ed9fdffb948\",\n      \"global_id\": \"go.global/v1:golang.org/x/sys/cpu#getAuxvFn\",\n      \"global_go_file\": \"@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv.go\",\n      \"global_go_sha256\": \"d898ace395866bed261d403c8cd0ea6eab6d6d77f52042204957e389c38938cf\",\n      \"global_start\": 277,\n      \"global_end\": 303,\n      \"global_sha256\": \"80e674ed2906ab5c000cdf577d79d85d1a5b4de48f38e157a9107fbabb0ee990\",\n      \"global_references\": [\n        {\n          \"owner\": \"go.func/v1:golang.org/x/sys/cpu#getAuxv\",\n          \"access\": \"read\",\n          \"go_file\": \"@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv.go\",\n          \"go_sha256\": \"d898ace395866bed261d403c8cd0ea6eab6d6d77f52042204957e389c38938cf\",\n          \"start\": 336,\n          \"end\": 345,\n          \"sha256\": \"5d61191cf91129b52d4571edfa7185585248e779b1f02a47827f62c75d186c62\"\n        },\n        {\n          \"owner\": \"go.func/v1:golang.org/x/sys/cpu#getAuxv\",\n          \"access\": \"read\",\n          \"go_file\": \"@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv.go\",\n          \"go_sha256\": \"d898ace395866bed261d403c8cd0ea6eab6d6d77f52042204957e389c38938cf\",\n          \"start\": 379,\n          \"end\": 388,\n          \"sha256\": \"5d61191cf91129b52d4571edfa7185585248e779b1f02a47827f62c75d186c62\"\n        },\n        {\n          \"owner\": \"go.source-region/v1:golang.org/x/sys/cpu#@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv_go121.go:312\",\n          \"access\": \"write\",\n          \"go_file\": \"@modules/golang.org/x/sys@v0.48.0/cpu/runtime_auxv_go121.go\",\n          \"go_sha256\": \"6eee9d1a593dce53d22545dc5d5f6ed9127a43e6568ef5f5521920946510d445\",\n          \"start\": 327,\n          \"end\": 336,\n          \"sha256\": \"5d61191cf91129b52d4571edfa7185585248e779b1f02a47827f62c75d186c62\"\n        }\n      ],\n      \"go_archive_bytes\": 179980,\n      \"go_archive_sha256\": \"8207b983ab0d5b622944cd829ddba07a793de2c23d047cbd634166820c4289db\",\n      \"link_package\": \"runtime\",\n      \"link_name\": \"getAuxv\",\n      \"link_go_file\": \"runtime.go\",\n      \"link_go_sha256\": \"fe478d164989b5cd5783c9820d99879623780ba353f836f499238e76efb24fd8\",\n      \"link_declaration_start\": 9599,\n      \"link_declaration_end\": 9639,\n      \"link_declaration_sha256\": \"562508e4afb32c4efd22a36e7a9110c60e3963401cdf291227f08de92a793ffc\"\n    }\n  ]\n}\n")
    if _,err:=typedIRDecodeArchivedOwnedCallableRegistrationSupplement(raw);err!=nil{t.Fatal(err)}
    mutate:=func(fn func(map[string]any,map[string]any))[]byte{
        var m map[string]any;if err:=json.Unmarshal(raw,&m);err!=nil{t.Fatal(err)}
        rows:=m["opaque_callable_registrations"].([]any);row:=rows[0].(map[string]any)
        fn(m,row)
        b,err:=json.Marshal(m);if err!=nil{t.Fatal(err)};return b
    }
    controls:=[]struct{name string;raw []byte}{
        {"old schema",mutate(func(m,row map[string]any){m["schema"]="go2rust-manual-adapters/v12"})},
        {"parent path",mutate(func(m,row map[string]any){m["startup_manifest_file"]="../other.json"})},
        {"null ordinal",mutate(func(m,row map[string]any){row["explicit_init_ordinal"]=nil})},
        {"not actual use extent",mutate(func(m,row map[string]any){row["use_start"]=float64(1)})},
        {"unknown",mutate(func(m,row map[string]any){row["provider_grant"]=true})},
        {"exported global",mutate(func(m,row map[string]any){row["global_id"]="go.global/v1:golang.org/x/sys/cpu#Exposed"})},
        {"double registration",mutate(func(m,row map[string]any){m["opaque_callable_registrations"]=[]any{row,row}})},
        {"address reference",mutate(func(m,row map[string]any){row["global_references"].([]any)[0].(map[string]any)["access"]="address"})},
        {"zero archive",mutate(func(m,row map[string]any){row["go_archive_bytes"]=0})},
        {"duplicate key",[]byte(strings.Replace(string(raw),"\"schema\":","\"schema\":\"invalid\",\"schema\":",1))},
        {"trailing token",append(append([]byte(nil),raw...),[]byte("{}")...)},
    }
    for _,c:=range controls{t.Run(c.name,func(t *testing.T){if _,err:=typedIRDecodeArchivedOwnedCallableRegistrationSupplement(c.raw);err==nil{t.Fatal("unsafe input accepted")}})}
}

func TestTypedIRArchivedCallableRegistrationPointerUseOnly(t *testing.T){
    pkg:=types.NewPackage("example.test/registration","registration")
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(types.NewVar(token.NoPos,nil,"",types.NewSlice(types.Typ[types.Uintptr]))),false)
    fn:=types.NewFunc(token.NoPos,pkg,"opaque",sig)
    other:=types.NewFunc(token.NoPos,pkg,"opaque",sig)
    if !typedIRCallableRegistrationSignature(sig){t.Fatal("exact initial checked callable shape refused")}
    wrong:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(types.NewVar(token.NoPos,nil,"",types.NewSlice(types.Typ[types.Uint64]))),false)
    if typedIRCallableRegistrationSignature(wrong){t.Fatal("unrelated scalar slice accepted")}
    v:=types.NewVar(token.NoPos,pkg,"slot",sig)
    use:=&ast.Ident{Name:"opaque"}
    row:=typedIRArchivedOwnedCallableRegistrationSpec{BodylessID:"go.func/v1:example.test/registration#opaque"}
    plan:=&typedIRArchivedOwnedCallableRegistrationPlan{program:&IRProgram{},byOrigin:map[*types.Func]*typedIRArchivedOwnedCallableRegistrationBinding{
        fn:{origin:fn,use:use,global:v,assignment:&ast.AssignStmt{Tok:token.ASSIGN,Rhs:[]ast.Expr{use},Lhs:[]ast.Expr{&ast.Ident{Name:"slot"}}},receipt:typedIRArchivedOwnedCallableRegistrationReceipt{Spec:row}},
    }}
    if got,ok:=plan.checkUse(fn,use);!ok||got!=row.BodylessID{t.Fatal("exact registered use refused")}
    if _,ok:=plan.checkUse(other,use);ok{t.Fatal("different checked function accepted")}
    if _,ok:=plan.checkUse(fn,&ast.Ident{Name:"opaque"});ok{t.Fatal("unrelated callable source use accepted")}
    if _,ok:=plan.checkUse(fn,&ast.CallExpr{Fun:use});ok{t.Fatal("direct call accepted by registration proof")}
}
