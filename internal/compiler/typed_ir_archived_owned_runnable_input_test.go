package compiler

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedArchiveRunnableDecodeClosedOwnerBoundary(t *testing.T) {
 digest:=strings.Repeat("a",64)
 raw:=`{"schema":"go2rust-archived-owned-observer-only-experiment/v1","source_policy":"bounded-readonly-observer-selected-generated-startup-unentered-not-executed/v1","material_manifest_file":"material.json","material_manifest_sha256":"`+digest+`","startup_disposition_file":"startup.json","startup_disposition_sha256":"`+digest+`","startup_hand_modules":[{"rust_file":"startup.rs","rust_sha256":"`+digest+`","module":"startup"}]}`
 current,err:=typedIROwnedArchiveRunnableDecode([]byte(raw))
 if err!=nil||current==nil||current.MaterialManifestFile!="material.json"||current.StartupDispositionFile!="startup.json"||len(current.StartupHandModules)!=1 {
  t.Fatalf("exact independent bounded runnable input: %v",err)
 }
 // The historical strict proposal and each mixed policy are explicitly
 // unqualified. They cannot enter the qualified observer decoder.
 for _,mixed:=range []string{
  strings.Replace(raw,typedIROwnedArchiveObserverOnlySchema,typedIROwnedArchiveRunnableSchema,1),
  strings.Replace(raw,typedIROwnedArchiveObserverOnlyPolicy,typedIROwnedArchiveRunnablePolicy,1),
  strings.Replace(strings.Replace(raw,typedIROwnedArchiveObserverOnlySchema,typedIROwnedArchiveRunnableSchema,1),typedIROwnedArchiveObserverOnlyPolicy,typedIROwnedArchiveRunnablePolicy,1),
 }{if got,err:=typedIROwnedArchiveRunnableDecode([]byte(mixed));err==nil||got!=nil{t.Fatal("unqualified strict or mixed policy accepted")}}
 for _,tc:=range []struct{name,old,new string}{
  {"wrong-schema","go2rust-archived-owned-observer-only-experiment/v1","go2rust-archived-owned-library/v1"},
  {"whole-go-startup","bounded-readonly-observer-selected-generated-startup-unentered-not-executed/v1","universal-original-go-startup"},
  {"manifest-alias","startup.json","material.json"},
  {"manifest-parent","startup.json","../startup.json"},
  {"reserved-module",`"module":"startup"`,`"module":"main"`},
  {"runtime-shadow",`"module":"startup"`,`"module":"go_memory"`},
  {"unknown-key",`"module":"startup"`,`"module":"startup","execute":true`},
  {"duplicate-field",`"module":"startup"`,`"module":"startup","module":"other"`},
  {"null-module",`"module":"startup"`,`"module":null`},
  {"empty-hand-roster",`[{"rust_file":"startup.rs","rust_sha256":"`+digest+`","module":"startup"}]`,`[]`},
 }{
  t.Run(tc.name,func(t *testing.T){
   candidate:=strings.Replace(raw,tc.old,tc.new,1)
   if candidate==raw{t.Fatal("missing unique test edit")}
   if got,err:=typedIROwnedArchiveRunnableDecode([]byte(candidate));err==nil||got!=nil{t.Fatal("invalid owner boundary accepted")}
  })
 }
}

// Positive recognition of the historical strict proposal must fail at
// the public input boundary, not fall through to another manual mode.
func TestTypedIRArchivedObserverOnlyPublicStrictRefusal(t *testing.T){
 root:=t.TempDir()
 path:=filepath.Join(root,"strict.json")
 if err:=os.WriteFile(path,[]byte(`{"schema":"go2rust-archived-owned-readonly-observer/v1"}`),0600);err!=nil{t.Fatal(err)}
 got,err:=prepareTypedIROwnedArchiveRunnableInput(root,"strict.json")
 if got!=nil||err==nil||!strings.Contains(err.Error(),"not a qualified public compiler route"){t.Fatalf("historical strict route fell through: %v",err)}
}
