package compiler

import(
 "strings"
 "testing"
)

// Re-pinning contradictory source mapping bytes does not reconcile
// their provenance to the independently agreeing prior ownership rows.
func TestTypedIROwnedArchivedObserverOnlyPreviousMapping(t *testing.T){
 goSHA,rustSHA:=strings.Repeat("a",64),strings.Repeat("b",64)
 sources:=[]typedIROwnedArchiveLibrarySourceFile{
  {Package:"example.test/probe",GoFile:"main.go",GoSHA256:goSHA,Status:"actual_bounded_runnable_source_counterpart",RustPath:"src/p/main.rs"},
  {Package:"example.test/probe",GoFile:"unused.go",GoSHA256:goSHA,Status:"source_checked_no_actual_generated_runnable_frame"},
 }
 raw:=`{"schema":"go2rust-manifest/v1","backend":"typed-ir-bounded-observer-only-experiment","files":[{"go":"main.go","rust":"src/p/main.rs","package":"example.test/probe","role":"bounded_runnable_source","sha256":"`+goSHA+`"}],"not_selected":["unused.go"]}`
 physical:=map[string]typedIROwnedArchiveLibraryPhysicalFile{
  "src/p/main.rs":{Path:"src/p/main.rs",Role:"compiler_generated_original_source_counterpart",SHA256:rustSHA,Bytes:23},
 }
 check:=func(text string,rows []typedIROwnedArchiveLibrarySourceFile,ok bool){
  t.Helper()
  // Every mutated map has the correct independently recomputed
  // physical digest. The semantic cross-receipt join must reject it.
  b:=[]byte(text)
  physical["go2rust-manifest.json"]=typedIROwnedArchiveLibraryPhysicalFile{Path:"go2rust-manifest.json",Role:"compiler_generated_source_mapping",SHA256:typedIRManualDigest(b),Bytes:len(b)}
  err:=typedIROwnedArchivedObserverOnlyPreviousMapping(b,rows,physical)
  if (err==nil)!=ok{t.Fatalf("prior semantic mapping join success=%v, want=%v: %v",err==nil,ok,err)}
 }
 check(raw,sources,true)
 for _,tc:=range []struct{name,old,new string}{
  {"go-path","\"go\":\"main.go\"","\"go\":\"other.go\""},
  {"rust-path","src/p/main.rs","src/p/other.rs"},
  {"package","\"package\":\"example.test/probe\"","\"package\":\"example.test/other\""},
  {"role","bounded_runnable_source","compiler_generated"},
  {"source-digest",goSHA,rustSHA},
  {"unselected","\"unused.go\"","\"unexpected.go\""},
  {"missing-unselected","[\"unused.go\"]","[]"},
  {"duplicate-unselected","[\"unused.go\"]","[\"unused.go\",\"unused.go\"]"},
  {"duplicate-key","\"go\":\"main.go\"","\"go\":\"main.go\",\"go\":\"main.go\""},
  {"unqualified-backend","typed-ir-bounded-observer-only-experiment","typed-ir-bounded-readonly-runnable"},
 }{
  t.Run(tc.name,func(t *testing.T){bad:=strings.Replace(raw,tc.old,tc.new,1);if bad==raw{t.Fatal("missing exact test edit")};check(bad,sources,false)})
 }
 badRows:=append([]typedIROwnedArchiveLibrarySourceFile(nil),sources...)
 badRows[0].GoSHA256=rustSHA
 check(raw,badRows,false)
 badRows=append([]typedIROwnedArchiveLibrarySourceFile(nil),sources...)
 badRows[0].RustPath="src/p/other.rs"
 check(raw,badRows,false)
 old:=physical["src/p/main.rs"];wrong:=old;wrong.Role="compiler_runtime";physical[old.Path]=wrong
 check(raw,sources,false);physical[old.Path]=old
 physical["src/p/extra.rs"]=typedIROwnedArchiveLibraryPhysicalFile{Path:"src/p/extra.rs",Role:"compiler_generated_original_source_counterpart",SHA256:rustSHA,Bytes:11}
 check(raw,sources,false)
}
