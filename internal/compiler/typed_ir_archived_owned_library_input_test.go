package compiler

import (
 "strings"
 "testing"
)

func TestTypedIROwnedArchiveLibraryCargoClosedTarget(t *testing.T){
 original:="[package]\nname = \"neutral-library\"\nversion = \"0.1.0\"\nedition = \"2021\"\nautobins = false\n[dependencies]\n\n[[bin]]\nname = \"neutral-probe\"\npath = \"src/main.rs\"\n"
 library:=strings.Split(original,"[[bin]]")[0]+"[lib]\npath = \"src/lib.rs\"\n"
 if e:=typedIROwnedArchiveLibraryCargoFor([]byte(original),[]byte(library));e!=nil{t.Fatal(e)}
 for _,bad:=range []string{library+"[[bin]]\nname = \"other\"\npath = \"src/main.rs\"\n",strings.Replace(library,"0.1.0","0.2.0",1),strings.Replace(library,"src/lib.rs","src/main.rs",1),strings.Replace(library,"autobins = false","autobins = true",1)}{
  if typedIROwnedArchiveLibraryCargoFor([]byte(original),[]byte(bad))==nil{t.Fatal("changed compile-only target accepted")}
 }
 for _,bad:=range []string{strings.Replace(original,"autobins = false","autobins = true",1),strings.Replace(original,"[[bin]]","[lib]",1),strings.Replace(original,"src/main.rs","src/lib.rs",1),original+"[[bin]]\nname = \"second\"\npath = \"src/main.rs\"\n"}{
  if typedIROwnedArchiveLibraryCargoFor([]byte(bad),[]byte(library))==nil{t.Fatal("unsupported original Cargo shape accepted")}
 }
}

func TestTypedIROwnedArchiveLibraryClosedProfile(t *testing.T){
 digest:=strings.Repeat("a",64)
 raw:="{\"schema\":\""+typedIROwnedArchiveLibrarySchema+"\",\"source_policy\":\""+typedIROwnedArchiveLibraryPolicy+"\",\"resource_manifest_file\":\"adapters.json\",\"resource_manifest_sha256\":\""+digest+"\",\"cargo_library_manifest_file\":\"Cargo.library.toml\",\"cargo_library_manifest_sha256\":\""+digest+"\",\"nil_copy_maximum\":64,\"operations\":[{\"declaration\":\"go.func/v1:example.test/owner#Open\",\"checked_source_abi_sha256\":\""+digest+"\",\"hand\":\"open_fields\",\"state_access\":\"construct_owner\"}]}"
 got,err:=typedIROwnedArchiveLibraryDecode([]byte(raw));if err!=nil||got==nil||got.NilCopyMaximum!=64||len(got.Operations)!=1{t.Fatalf("actual closed compile-only input rejected: %v",err)}
 for _,bad:=range []string{
  strings.Replace(raw,"\"nil_copy_maximum\":64","\"nil_copy_maximum\":null",1),
  strings.Replace(raw,"\"nil_copy_maximum\":64","\"nil_copy_maximum\":0",1),
  strings.Replace(raw,"\"nil_copy_maximum\":64","\"nil_copy_maximum\":67108865",1),
  strings.Replace(raw,"\"state_access\":\"construct_owner\"","\"state_access\":\"unknown\"",1),
  strings.Replace(raw,"\"resource_manifest_file\":\"adapters.json\"","\"resource_manifest_file\":\"../adapters.json\"",1),
  strings.Replace(raw,"\"nil_copy_maximum\":64","\"nil_copy_maximum\":64,\"execute\":true",1),
 }{if _,err:=typedIROwnedArchiveLibraryDecode([]byte(bad));err==nil{t.Fatal("out-of-scope compile-only field accepted")}}
}
