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

// Paired adverse manifests keep the *same* complete prefix and
// valid exact bin/lib suffixes. Rejection therefore tests the closed
// prefix policy, not the existing byte-equality check.
func TestTypedIROwnedArchiveLibraryCargoClosedPrefix(t *testing.T){
 prefix:="[package]\nname = \"neutral-library\"\nversion = \"0.1.0\"\nedition = \"2021\"\nautobins = false\n[dependencies]\nlocal-codec = { package = \"external-codec\", path = \"../codec-source\" }\nregistry-codec = { version = \"=0.13.3\", default-features = false }\n\nsha2 = \"=0.10.9\"\nserde_json = \"=1.0.145\"\n\n"
 pair:=func(p string)([]byte,[]byte){return []byte(p+"[[bin]]\nname = \"neutral-probe\"\npath = \"src/main.rs\"\n"),[]byte(p+"[lib]\npath = \"src/lib.rs\"\n")}
 before,after:=pair(prefix)
 if err:=typedIROwnedArchiveLibraryCargoFor(before,after);err!=nil{t.Fatal(err)}
 packageKey:=func(line string)string{return strings.Replace(prefix,"[dependencies]",line+"\n[dependencies]",1)}
 for _,tc:=range []struct{name,prefix string}{
  {"literal-build",packageKey("build = \"other.rs\"")},
  {"no-space-build",packageKey("build=\"other.rs\"")},
  {"quoted-build",packageKey("\"build\" = \"other.rs\"")},
  {"single-quoted-build",packageKey("'build' = 'other.rs'")},
  {"indented-build",packageKey("  build = \"other.rs\"")},
  {"tab-build",packageKey("build\t=\t\"other.rs\"")},
  {"dotted-package-build","package.build = \"other.rs\"\n"+prefix},
  {"quoted-package-table",strings.Replace(prefix,"[package]","[\"package\"]",1)},
  {"spaced-package-table",strings.Replace(prefix,"[package]","[ package ]",1)},
  {"alternate-target-table",prefix+"[ target.'cfg(unix)'.dependencies ]\n"},
  {"alternate-test-table",prefix+"[[ test ]]\nname = \"alternate\"\n"},
  {"multiline-string",strings.Replace(prefix,"version = \"0.1.0\"","version = \"\"\"\n0.1.0\n\"\"\"",1)},
  {"duplicate-dependency",prefix+"sha2 = \"=0.10.9\"\n"},
  {"dependency-dotted",prefix+"new.version = \"1.0\"\n"},
  {"dependency-inline-extra",strings.Replace(prefix,"default-features = false","default-features = false, build = \"other.rs\"",1)},
 }{
  t.Run(tc.name,func(t *testing.T){a,b:=pair(tc.prefix);if typedIROwnedArchiveLibraryCargoFor(a,b)==nil{t.Fatal("unsupported equivalent/alternate Cargo prefix accepted")}})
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
