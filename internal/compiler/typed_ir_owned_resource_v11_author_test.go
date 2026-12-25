package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "testing"
 "strings"
)

// Actual original-source manifest author, gated by explicit host intent.
// It performs source acquisition/checking, never generates a crate or
// runs the original target. Physical report is retained on refusal.
func TestTypedIROwnedV11ActualArchiveCutAuthor(t *testing.T){
 root:=os.Getenv("RG_OWNED_V11_ROOT")
 if root==""{
  // Normal first-party execution exercises the real closed schema and
  // adverse input controls; the retained-source author is opt-in.
  TestTypedIROwnedV11ClosedSourceCutSchema(t)
  return
 }
 selector:=os.Getenv("RG_OWNED_V11_SELECTOR")
 intentPath:=os.Getenv("RG_OWNED_V11_INTENT")
 manifestPath:=os.Getenv("RG_OWNED_V11_MANIFEST")
 reportPath:=os.Getenv("RG_OWNED_V11_REPORT")
 if selector==""||intentPath==""||manifestPath==""||reportPath==""||filepath.Dir(intentPath)!=filepath.Dir(manifestPath)||intentPath==manifestPath||manifestPath==reportPath||intentPath==reportPath{t.Fatal("missing separate explicit original source author paths")}
 write:=func(path string,raw []byte){
  f,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if err!=nil{t.Fatal(err)}
  n,err:=f.Write(raw);closeErr:=f.Close();if err!=nil||closeErr!=nil||n!=len(raw){t.Fatalf("short physical author output: %v %v",err,closeErr)}
 }
 raw,err:=os.ReadFile(intentPath);if err!=nil{t.Fatal(err)}
 d:=json.NewDecoder(bytes.NewReader(raw))
 if err:=typedIRManualJSONValue(d);err!=nil{t.Fatal(err)}
 if _,err=d.Token();err!=io.EOF{t.Fatal("trailing author intent")}
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 var intent typedIROwnedV11Manifest
 if err=d.Decode(&intent);err!=nil{t.Fatal(err)}
 if intent.Schema!=typedIROwnedV11Schema||intent.SourcePolicy!=typedIROwnedV11SourcePolicy{t.Fatal("wrong explicit archive source author policy")}
 if err:=typedIROwnedV11CheckAssets(filepath.Dir(intentPath),intent);err!=nil{t.Fatal(err)}
 p,err:=loadTypedIROwnedArchiveAuthor(root,selector)
 if err!=nil{
  report:=&typedIROwnedV11AuthorReport{Schema:"go2rust-owned-archive-cut-author-report/v1",Operations:[]typedIROwnedV11OperationObservation{},Startup:[]typedIROwnedV11StartupObservation{},Refusals:[]string{err.Error()}}
  for _,op:=range intent.Adapters{report.Operations=append(report.Operations,typedIROwnedV11OperationObservation{Owner:op.Owner,Function:op.Function,ID:op.ID,Status:"not_probed_source_acquisition_refused",Detail:"actual original source acquisition refused"})}
  data,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};write(reportPath,append(data,'\n'))
  t.Fatal(err)
 }
 final,report:=typedIROwnedV11Author(p,intent)
 if len(report.Refusals)==0{
  data,e:=json.MarshalIndent(final,"","  ");if e!=nil{t.Fatal(e)}
  data=append(data,'\n')
  if _,e=typedIROwnedV11Decode(data);e!=nil{t.Fatal(e)}
  report.ManifestSHA256=typedIRManualDigest(data)
  write(manifestPath,data)
 }
 data,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)}
 write(reportPath,append(data,'\n'))
 if len(report.Refusals)!=0{t.Fatal(fmt.Errorf("actual source author refused %d boundaries",len(report.Refusals)))}
}

func TestTypedIROwnedV11ClosedSourceCutSchema(t *testing.T){
 digest:=strings.Repeat("a",64)
 resource:=typedIROwnedV7ResourceSpec{Package:"example.com/owner",Type:"Owner",GoFile:"owner/owner.go",GoSHA256:digest,TypeSHA256:digest,RustFile:"hand.rs",RustSHA256:digest,State:"OwnerState"}
 child:=typedIROwnedV10ChildSpec{Package:"example.com/child",Type:"Child",GoFile:"child/child.go",GoSHA256:digest,TypeSHA256:digest,State:"ChildState"}
 m:=typedIROwnedV11Manifest{Schema:typedIROwnedV11Schema,SourcePolicy:typedIROwnedV11SourcePolicy,Resource:resource,Child:child,
 HandAssets:[]typedIROwnedV11HandAsset{{RustFile:"hand.rs",RustSHA256:digest,Module:"hand_operations"}},
 Cargo:typedIROwnedV11CargoInput{ManifestFile:"Cargo.toml",ManifestSHA256:digest,LockFile:"Cargo.lock",LockSHA256:digest},
 ErrorRoots:[]typedIROwnedV7RootSpec{{Variable:"ErrClosed",GoFile:"owner/owner.go",GoSHA256:digest,DeclarationSHA256:digest,RHSSHA256:digest}}}
 add:=func(owner,name,mode,hand,result string,fields []typedIROwnedProjectionFieldSpec,inputs []typedIROwnedV11ByteInput){
  file:=resource.GoFile;if owner=="child"{file=child.GoFile}
  m.Adapters=append(m.Adapters,typedIROwnedV11AdapterSpec{Owner:owner,ID:owner+"."+name,Function:name,Mode:mode,Hand:hand,GoFile:file,GoSHA256:digest,DeclarationSHA256:digest,BodySHA256:digest,ABISHA256:digest,ProjectedFields:fields,ByteInputs:inputs,ResultPolicy:result})
 }
 visible:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"synchronous_readonly",Maximum:16}}
 retained:=[]typedIROwnedV11ByteInput{{Parameter:0,Mode:"retained_fresh_bound",Maximum:16},{Parameter:1,Mode:"retained_fresh_bound",Maximum:16}}
 add("parent","Open","construct_owned_projected","open_fields","owned_pointer",[]typedIROwnedProjectionFieldSpec{{Name:"Dir",Mode:"raw_string_bytes"}},nil)
 add("parent","Get","read_owned_observed","get","observer_owned_bytes",nil,visible)
 add("parent","Has","read_scalar_error","has","scalar_error",nil,visible)
 add("parent","Iterator","derive_interface","derive","selected_concrete_with_runtime_guard",nil,retained)
 add("parent","Close","retire_idempotent_checked","close","source_error_roots",nil,nil)
 add("child","Key","generated_method","","original_generated_delegate",nil,nil)
 add("child","Close","retire_checked","close_child","source_error_roots",nil,nil)
 raw,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
 if _,err=typedIROwnedV11Decode(raw);err!=nil{t.Fatalf("closed declaration schema: %v",err)}
 controls:=[][2]string{
  {"\"source_policy\":\""+typedIROwnedV11SourcePolicy+"\"","\"source_policy\":\"ordinary\""},
  {"\"parameter\":0","\"parameter\":null"},
  {"\"maximum\":16","\"maximum\":0"},
  {"\"raw_string_bytes\"","\"guessed_omission\""},
  {"\"result_policy\":\"original_generated_delegate\"","\"result_policy\":\"owned_pointer\""},
  {"\"module\":\"hand_operations\"","\"module\":\"other\""},
  {"\"lock_file\":\"Cargo.lock\"","\"lock_file\":\"../Cargo.lock\""},
 }
 for _,x:=range controls{
  if !bytes.Contains(raw,[]byte(x[0])){t.Fatal("missing closed schema negative anchor")}
  bad:=bytes.Replace(raw,[]byte(x[0]),[]byte(x[1]),1)
  if _,err=typedIROwnedV11Decode(bad);err==nil{t.Fatalf("accepted invalid closed schema: %s",x[1])}
 }
}
