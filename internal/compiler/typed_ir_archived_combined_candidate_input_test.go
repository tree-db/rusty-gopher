package compiler

import (
 "strings"
 "testing"
)

func TestTypedIROwnedArchiveCombinedClosedInput(t *testing.T){
 digest:=strings.Repeat("a",64)
 base:=`{"schema":"go2rust-archived-owned-combined-candidate/v1","source_policy":"original-caller-retained-startup-combined-observation-no-execution/v1","library_manifest_file":"library-adapters.json","library_manifest_sha256":"`+digest+`","registration_manifest_file":"startup-registrations.json","registration_manifest_sha256":"`+digest+`"}`
 spec,err:=typedIROwnedArchiveCombinedDecode([]byte(base))
 if err!=nil||spec==nil||spec.LibraryManifestFile!="library-adapters.json"||spec.RegistrationManifestFile!="startup-registrations.json"{t.Fatalf("valid exact combined envelope: %v",err)}
 material:=strings.Replace(strings.Replace(base,"go2rust-archived-owned-combined-candidate/v1","go2rust-archived-owned-material-startup-candidate/v1",1),"original-caller-retained-startup-combined-observation-no-execution/v1","original-caller-generated-source-value-startup-observation-no-execution/v1",1)
 material=strings.TrimSuffix(material,"}")+`,"opaque_source_snapshot_file":"opaque-stock-source-snapshot.json","opaque_source_snapshot_sha256":"`+digest+`"}`
 if spec,e:=typedIROwnedArchiveCombinedDecode([]byte(material));e!=nil||spec==nil||spec.Schema!=typedIROwnedArchiveMaterialSchema{t.Fatalf("valid exact material combined envelope: %v",e)}
 cases:=[]string{
  strings.TrimSuffix(base,"}")+`,"opaque_source_snapshot_file":"opaque-stock-source-snapshot.json","opaque_source_snapshot_sha256":"`+digest+`"}`,
  strings.Replace(material,`,"opaque_source_snapshot_file":"opaque-stock-source-snapshot.json"`,"",1),
  strings.Replace(base,"go2rust-archived-owned-combined-candidate/v1","go2rust-archived-owned-material-startup-candidate/v1",1),
  strings.Replace(base,"original-caller-retained-startup-combined-observation-no-execution/v1","original-caller-generated-source-value-startup-observation-no-execution/v1",1),
  strings.Replace(base,"go2rust-archived-owned-combined-candidate/v1","go2rust-archived-owned-library/v1",1),
  strings.Replace(base,"original-caller-retained-startup-combined-observation-no-execution/v1","executable",1),
  strings.Replace(base,"library-adapters.json","../library-adapters.json",1),
  strings.Replace(base,"startup-registrations.json","library-adapters.json",1),
  strings.Replace(base,digest,"not-a-digest",1),
  strings.Replace(base,`"library_manifest_file":`,`"library_manifest_file":"library-adapters.json","library_manifest_file":`,1),
  strings.TrimSuffix(base,"}")+`,"execution_authority":true}`,
  base+" {}",
 }
 for i,raw:=range cases{if got,e:=typedIROwnedArchiveCombinedDecode([]byte(raw));e==nil||got!=nil{t.Fatalf("unexpected combined envelope admission %d: %v",i,e)}}
}
