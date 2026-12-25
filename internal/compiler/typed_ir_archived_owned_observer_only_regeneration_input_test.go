package compiler

import (
 "encoding/json"
 "path/filepath"
 "strings"
 "testing"
)

// The successor envelope is closed and deliberately different from
// an ordinary observer request or a strict startup-ownership manifest.
func TestTypedIRArchivedObserverOnlyRegenerationEnvelope(t *testing.T){
 oldSHA,newSHA:=strings.Repeat("a",64),strings.Repeat("b",64)
 spec:=typedIROwnedArchivedObserverOnlyRegenerationSpec{
  Schema:typedIROwnedArchiveObserverOnlyRegenerationSchema,SourcePolicy:typedIROwnedArchiveObserverOnlyRegenerationPolicy,
  CurrentObserverManifestFile:"observer-only-adapters.json",CurrentObserverManifestSHA256:newSHA,
  PreviousOutputDir:filepath.Join(string(filepath.Separator),"previous-immutable-observer"),PreviousPrimarySHA256:oldSHA,PreviousOwnershipSHA256:newSHA,
  PriorObserverManifestFile:"prior-observer.json",PriorObserverManifestSHA256:oldSHA,
  PriorMaterialManifestFile:"prior-material.json",PriorMaterialManifestSHA256:oldSHA,
  PriorStartupDispositionFile:"prior-disposition.json",PriorStartupDispositionSHA256:oldSHA,
  PriorSourceSnapshotFile:"prior-source.json",PriorSourceSnapshotSHA256:oldSHA,
  PriorCallerFile:"prior-caller.go",GoFile:"cmd/example/main.go",PriorGoSHA256:oldSHA,CurrentGoSHA256:newSHA,
  ChangedDeclarations:[]string{"go.func/v1:example.org/cmd/example#main"},
 }
 check:=func(s typedIROwnedArchivedObserverOnlyRegenerationSpec,ok bool){
  t.Helper();raw,err:=json.Marshal(s);if err!=nil{t.Fatal(err)}
  got,err:=typedIROwnedArchivedObserverOnlyRegenerationDecode(raw);if (err==nil)!=ok||(got!=nil)!=ok{t.Fatalf("decode success=%v, err=%v, expected=%v",got!=nil,err,ok)}
 }
 check(spec,true)
 bad:=spec;bad.SourcePolicy=typedIROwnedArchiveObserverOnlyPolicy;check(bad,false)
 bad=spec;bad.CurrentGoSHA256=bad.PriorGoSHA256;check(bad,false)
 bad=spec;bad.PriorCallerFile="../prior-caller.go";check(bad,false)
 bad=spec;bad.PriorMaterialManifestFile=bad.PriorObserverManifestFile;check(bad,false)
 bad=spec;bad.PreviousOutputDir="relative";check(bad,false)
 bad=spec;bad.ChangedDeclarations=[]string{spec.ChangedDeclarations[0],spec.ChangedDeclarations[0]};check(bad,false)
 raw,err:=json.Marshal(spec);if err!=nil{t.Fatal(err)}
 malformed:=append(append([]byte(nil),raw[:len(raw)-1]...),[]byte(",\"implicit_promotion\":true}")...)
 if _,err:=typedIROwnedArchivedObserverOnlyRegenerationDecode(malformed);err==nil{t.Fatal("unknown promotion grant accepted")}
}
