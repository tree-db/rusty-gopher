package compiler

import (
 "strings"
 "testing"
)

func TestTypedIROwnedArchiveRunnableDecodeClosedOwnerBoundary(t *testing.T) {
 digest:=strings.Repeat("a",64)
 raw:=`{"schema":"go2rust-archived-owned-readonly-observer/v1","source_policy":"bounded-readonly-observer-explicit-original-startup-ownership/v1","material_manifest_file":"material.json","material_manifest_sha256":"`+digest+`","startup_disposition_file":"startup.json","startup_disposition_sha256":"`+digest+`","startup_hand_modules":[{"rust_file":"startup.rs","rust_sha256":"`+digest+`","module":"startup"}]}`
 current,err:=typedIROwnedArchiveRunnableDecode([]byte(raw))
 if err!=nil||current==nil||current.MaterialManifestFile!="material.json"||current.StartupDispositionFile!="startup.json"||len(current.StartupHandModules)!=1 {
  t.Fatalf("exact independent bounded runnable input: %v",err)
 }
 // Explicit observer-only experiment is a separate closed policy
 // pair; neither policy can silently promote the other.
 experimentRaw:=strings.Replace(strings.Replace(raw,typedIROwnedArchiveRunnableSchema,typedIROwnedArchiveObserverOnlySchema,1),typedIROwnedArchiveRunnablePolicy,typedIROwnedArchiveObserverOnlyPolicy,1)
 experiment,err:=typedIROwnedArchiveRunnableDecode([]byte(experimentRaw))
 if err!=nil||experiment==nil||!(&typedIROwnedArchiveRunnableInputs{spec:experiment}).observerOnly(){t.Fatalf("exact observer-only request: %v",err)}
 for _,mixed:=range []string{strings.Replace(raw,typedIROwnedArchiveRunnableSchema,typedIROwnedArchiveObserverOnlySchema,1),strings.Replace(raw,typedIROwnedArchiveRunnablePolicy,typedIROwnedArchiveObserverOnlyPolicy,1)}{
  if got,err:=typedIROwnedArchiveRunnableDecode([]byte(mixed));err==nil||got!=nil{t.Fatal("implicit strict/experiment policy transition accepted")}
 }
 for _,tc:=range []struct{name,old,new string}{
  {"wrong-schema","go2rust-archived-owned-readonly-observer/v1","go2rust-archived-owned-library/v1"},
  {"whole-go-startup","bounded-readonly-observer-explicit-original-startup-ownership/v1","universal-original-go-startup"},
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
