package compiler

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedMaintenanceSharedSnapshot(t *testing.T) {
 hand:=[]byte("one user asset")
 digest:=typedIRManualDigest(hand)
 files:=map[string][]byte{"src/hand_operations.rs":hand,"src/manual_adapter_1.rs":[]byte("wrapper1"),"src/manual_adapter_2.rs":[]byte("wrapper2"),
 "src/generated_resource.rs":[]byte("roles"),typedIRManualMaintenancePath:[]byte("report"),"go2rust-manual-adapters.json":[]byte("receipt"),
 "src/go_native_local_resource.rs":[]byte("local"),"src/go_native_readonly_snapshot.rs":[]byte("snapshot"),"src/go_native_owned_resource_lifecycle.rs":[]byte("lifecycle")}
 r:=&typedIROwnedMaintenanceReport{typedIRManualMaintenanceReport:typedIRManualMaintenanceReport{Declarations:[]typedIRManualMaintenanceRow{
 {typedIRManualContractRow:typedIRManualContractRow{ID:"go.func/v1:example.com/p#Open"},WrapperPath:"src/manual_adapter_1.rs"},
 {typedIRManualContractRow:typedIRManualContractRow{ID:"go.method/v1:example.com/p#Owner.Close"},WrapperPath:"src/manual_adapter_2.rs"},
 }},OwnedResource:&typedIROwnedMaintenanceGroup{ID:"go.resource/v1:example.com/p#Owner",Input:"hand.rs",Snapshot:"src/hand_operations.rs",HandSHA256:digest,RootModule:"src/generated_resource.rs",
 RuntimeSHA256:map[string]string{"src/go_native_local_resource.rs":"x","src/go_native_readonly_snapshot.rs":"y","src/go_native_owned_resource_lifecycle.rs":"z"}}}
 // A counterpart is not optional: even both declarations in the same
 // source file retain one separately compiler-owned counterpart.
 goSHA:=typedIRManualDigest([]byte("Go source"))
 for i:=range r.Declarations{
  row:=&r.Declarations[i];row.Counterpart="src/go/owner.rs";row.Package="example.com/p";row.GoFile="owner.go";row.GoSHA256=goSHA
 }
 files["src/go/owner.rs"]=[]byte("mapped")
 entries:=[]Entry{{Go:"owner.go",Rust:"src/go/owner.rs",Package:"example.com/p",Role:"production",SHA256:goSHA}}
 raw,err:=typedIROwnedOwnershipFor(files,entries,r);if err!=nil{t.Fatal(err)}
 if _,err:=typedIRProjectDecodeOwnership(raw);err==nil{t.Fatal("legacy ledger accepted group")}
 var o typedIROwnedProjectOwnership
 if err=typedIROwnedCanonical(raw,&o);err!=nil{t.Fatal(err)}
 if len(o.Group.Members)!=2||len(o.Files)!=len(files){t.Fatal("not one physical hand snapshot and two wrappers")}
 snapshot,wrappers:=0,0
 for _,row:=range o.Files{
  switch row.Role{case typedIROwnedSnapshotRole:snapshot++;case typedIROwnedWrapperRole:wrappers++}
 }
 if snapshot!=1||wrappers!=2{t.Fatal("different actual shared roles")}
 for _,name:=range []string{"wrong group","missing member","retagged old","wrong hand hash","duplicate wrapper"}{
  t.Run(name,func(t *testing.T){
   var changed typedIROwnedProjectOwnership
   if err:=json.Unmarshal(raw,&changed);err!=nil{t.Fatal(err)}
   switch name{
   case "wrong group":changed.Group.ID+="bad"
   case "missing member":changed.Group.Members=changed.Group.Members[:1]
   case "retagged old":changed.Schema=typedIRProjectOwnershipSchema
   case "wrong hand hash":changed.Group.SHA256=typedIRManualDigest([]byte("other"))
   case "duplicate wrapper":changed.Group.Members[1].Wrapper=changed.Group.Members[0].Wrapper
   }
   if _,err:=changed.projection();err==nil{t.Fatal("accepted counterfeit shared resource ledger")}
  })
 }
 makePrior:=func(t *testing.T)string{
  t.Helper();dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
  for name,body:=range files{
   file:=filepath.Join(dir,filepath.FromSlash(name))
   if err:=os.MkdirAll(filepath.Dir(file),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(file,body,0600);err!=nil{t.Fatal(err)}
  }
  if err:=os.WriteFile(filepath.Join(dir,typedIRProjectOwnershipPath),raw,0600);err!=nil{t.Fatal(err)}
  return dir
 }
 good:=makePrior(t)
 if _,_,err:=typedIROwnedReadPrevious(good);err!=nil{t.Fatal(err)}
 if _,err:=typedIRProjectReadPrevious(good);err==nil{t.Fatal("legacy reader accepted group")}
 t.Run("coherent-unlisted-wrapper-with-empty-owner",func(t *testing.T){
  dir:=makePrior(t)
  var changed typedIROwnedProjectOwnership
  if err:=json.Unmarshal(raw,&changed);err!=nil{t.Fatal(err)}
  oldPath:="src/manual_adapter_2.rs";newPath:="src/manual_adapter_3.rs"
  replaced:=false
  for j:=range changed.Files{
   if changed.Files[j].Path==oldPath{
    // Preserve the physical byte/hash, role and count, while replacing
    // a listed wrapper with an unlisted path and empty claimed owner.
    changed.Files[j].Path=newPath;changed.Files[j].Owner="";replaced=true
   }
  }
  if !replaced{t.Fatal("missing actual fixture wrapper")}
  if err:=os.Rename(filepath.Join(dir,filepath.FromSlash(oldPath)),filepath.Join(dir,filepath.FromSlash(newPath)));err!=nil{t.Fatal(err)}
  forged,err:=json.MarshalIndent(changed,"","  ");if err!=nil{t.Fatal(err)}
  if err=os.WriteFile(filepath.Join(dir,typedIRProjectOwnershipPath),append(forged,'\n'),0600);err!=nil{t.Fatal(err)}
  if _,_,err=typedIROwnedReadPrevious(dir);err==nil||!strings.Contains(err.Error(),"different explicit shared resource ownership"){
   t.Fatalf("coherent unlisted wrapper accepted or wrong refusal: %v",err)
  }
 })
 for _,name:=range []string{"edited","missing","unowned","symlink"}{
  t.Run(name,func(t *testing.T){
   dir:=makePrior(t);file:=filepath.Join(dir,"src","hand_operations.rs")
   switch name{
   case "edited":if err:=os.WriteFile(file,[]byte("changed"),0600);err!=nil{t.Fatal(err)}
   case "missing":if err:=os.Remove(file);err!=nil{t.Fatal(err)}
   case "unowned":if err:=os.WriteFile(filepath.Join(dir,"unknown.rs"),[]byte("untouched"),0600);err!=nil{t.Fatal(err)}
   case "symlink":
    if err:=os.Remove(file);err!=nil{t.Fatal(err)}
    if err:=os.Symlink(filepath.Join(good,"src","hand_operations.rs"),file);err!=nil{t.Fatal(err)}
   }
   if _,_,err:=typedIROwnedReadPrevious(dir);err==nil{t.Fatal("accepted modified prior")}
  })
 }
}

func TestTypedIROwnedMaintenanceReceiptRejectsMixedSemantics(t *testing.T) {
 files:=map[string][]byte{"src/hand_operations.rs":[]byte("hand"),"src/generated_resource.rs":[]byte("roots"),
 "src/manual_adapter_1.rs":[]byte("open"),"src/manual_adapter_2.rs":[]byte("close"),"src/go/owner.rs":[]byte("counterpart")}
 digest:=typedIRManualDigest(files["src/hand_operations.rs"])
 spec:=typedIROwnedV7ResourceSpec{Package:"example.com/p",Type:"Owner",RustFile:"hand.rs",RustSHA256:digest}
 a:=typedIROwnedV7AdapterSpec{ID:"go.func/v1:example.com/p#Open",Function:"Open",Mode:"construct_owned",Hand:"open"}
 b:=typedIROwnedV7AdapterSpec{ID:"go.method/v1:example.com/p#Owner.Close",Function:"Close",Mode:"retire_idempotent",Hand:"close"}
 root:=typedIROwnedV7RootSpec{Variable:"ErrClosed"}
 g:=&typedIROwnedMaintenanceGroup{ID:"go.resource/v1:example.com/p#Owner",Manifest:typedIROwnedV7Manifest{Schema:typedIROwnedV7Schema,Resource:spec,Adapters:[]typedIROwnedV7AdapterSpec{a,b},ErrorRoots:[]typedIROwnedV7RootSpec{root}},
 Input:"hand.rs",Snapshot:"src/hand_operations.rs",HandSHA256:digest,RootModule:"src/generated_resource.rs",
 RootModuleSHA256:typedIRManualDigest(files["src/generated_resource.rs"]),RuntimeSHA256:map[string]string{}}
 r:=&typedIROwnedMaintenanceReport{typedIRManualMaintenanceReport:typedIRManualMaintenanceReport{ManualBodies:2,ManualManifestSHA256:"same"},OwnedResource:g}
 rec:=typedIRManualAssetReceipt{Schema:"go2rust-manual-adapters/receipt-v6",ManifestPath:"adapters.json",ManifestSHA256:"same",ManualBodies:2,
 GeneratedOperations:1,GeneratedPackageInitializers:1,ManualWrapperOperations:1,
 OwnedResource:&typedIROwnedV7ResourceReceipt{ID:g.ID,Spec:spec,HandPath:g.Snapshot,HandSHA256:g.HandSHA256,RootModulePath:g.RootModule,RootModuleSHA256:g.RootModuleSHA256,RuntimeSHA256:g.RuntimeSHA256,
 ErrorRoots:[]typedIROwnedV7RootReceipt{{Spec:root,ID:"example.com/p#ErrClosed",Symbol:1}}}}
 for i,s:=range []typedIROwnedV7AdapterSpec{a,b}{
  path:=[]string{"src/manual_adapter_1.rs","src/manual_adapter_2.rs"}[i]
  modes:=[]typedIRManualArgMode{}
  row:=typedIRManualMaintenanceRow{typedIRManualContractRow:typedIRManualContractRow{ID:s.ID,Package:spec.Package,Function:s.Function,Modes:modes},Ownership:"manual",Counterpart:"src/go/owner.rs",WrapperPath:path}
  r.Declarations=append(r.Declarations,row)
  rec.Adapters=append(rec.Adapters,&typedIRManualArtifact{GoPackage:spec.Package,Function:s.Function,Instance:IRInstanceID(i+1),Symbol:IRSymbolID(i+2),OriginalRust:row.Counterpart,
  WrapperPath:path,SourcePath:g.Snapshot,InputRustFile:spec.RustFile,RustSHA256:digest,WrapperSHA256:typedIRManualDigest(files[path]),Modes:modes,Role:"manual",
  OwnedResourceID:g.ID,DeclarationID:s.ID,OwnedOperation:s.Mode,HandSymbol:s.Hand})
 }
 toBytes:=func(r typedIRManualAssetReceipt)[]byte{raw,err:=json.MarshalIndent(r,"","  ");if err!=nil{t.Fatal(err)};return append(raw,'\n')}
 raw:=toBytes(rec);files["go2rust-manual-adapters.json"]=raw
 if err:=typedIROwnedReceiptJoin(files,r);err!=nil{t.Fatal(err)}
 for name,bad:=range map[string]string{
  "duplicate-key":strings.Replace(string(raw),"{\n","{\n  \"schema\": \"go2rust-manual-adapters/receipt-v6\",\n",1),
  "case-variant-key":strings.Replace(string(raw),"\"schema\"","\"Schema\"",1),
  "unknown-key":strings.Replace(string(raw),"{\n","{\n  \"unknown\": true,\n",1),
  "trailing-value":string(raw)+"{}",
 }{
  var decoded typedIRManualAssetReceipt
  if err:=typedIROwnedCanonical([]byte(bad),&decoded);err==nil{t.Fatalf("accepted %s physical receipt",name)}
 }
 t.Run("coherent-retagged-ordinary-forwarding",func(t *testing.T){
  // The baseline receipt already joins every physical hand,
  // wrapper and counterpart member. A later-known extension must
  // not be accepted merely because the v6 schema token is unchanged.
  var changed typedIRManualAssetReceipt
  if err:=json.Unmarshal(raw,&changed);err!=nil{t.Fatal(err)}
  caller:="go.func/v1:example.com/p#main"
  target:="go.func/v1:example.com/p#Forward"
  digest:=typedIRManualDigest([]byte("checked original forwarding source"))
  source:=typedIROwnedForwarderCallReceipt{Caller:caller,Target:target,GoFile:"owner.go",GoSHA256:digest,CallSHA256:digest,Start:1,End:2}
  changed.OwnedResource.OrdinaryForwarding=&typedIROwnedForwardingReceipt{
   Schema:"go2rust-ordinary-owned-forwarding/v1",
   Declarations:[]typedIROwnedForwarderDeclReceipt{{ID:target,GoFile:"owner.go",GoSHA256:digest,DeclarationSHA256:digest,BodySHA256:digest,OwnerParameters:[]typedIROwnedForwarderParamReceipt{{Index:0,Name:"owner"}}}},
   SourceCalls:[]typedIROwnedForwarderCallReceipt{source},
   ReachedCalls:[]typedIROwnedForwarderReachedReceipt{{Source:source,CallerInstance:7,TargetInstance:8,CallerSymbol:9,TargetSymbol:10,Block:1,Instruction:1}},
  }
  forged:=toBytes(changed)
  var canonical typedIRManualAssetReceipt
  if err:=typedIROwnedCanonical(forged,&canonical);err!=nil||canonical.Schema!=rec.Schema||canonical.OwnedResource.OrdinaryForwarding==nil{
   t.Fatalf("wrong canonical retag control: %v",err)
  }
  files["go2rust-manual-adapters.json"]=forged
  if err:=typedIROwnedReceiptJoin(files,r);err==nil||!strings.Contains(err.Error(),"different physical owned resource emission/report join"){
   t.Fatalf("coherent later forwarding receipt accepted as v6: %v",err)
  }
  files["go2rust-manual-adapters.json"]=raw
  if err:=typedIROwnedReceiptJoin(files,r);err!=nil{t.Fatal("baseline no longer joins",err)}
 })
 for _,name:=range []string{"derived-group","derived-operation-owner","derived-delegated-read"}{
  t.Run(name,func(t *testing.T){
   var changed typedIRManualAssetReceipt
   if err:=json.Unmarshal(raw,&changed);err!=nil{t.Fatal(err)}
   switch name{
   case "derived-group":changed.OwnedResource.Derived=&typedIROwnedV10Receipt{ID:"go.resource/v1:example.com/p#Child"}
   case "derived-operation-owner":changed.Adapters[0].OperationOwner="owner"
   case "derived-delegated-read":changed.Adapters[0].DelegatedRead=&typedIROwnedDelegatedRead{ChildID:"go.method/v1:example.com/p#Child.Read"}
   }
   forged:=toBytes(changed)
   var canonical typedIRManualAssetReceipt
   if err:=typedIROwnedCanonical(forged,&canonical);err!=nil||canonical.Schema!=rec.Schema{t.Fatalf("wrong canonical control: %v",err)}
   files["go2rust-manual-adapters.json"]=forged
   if err:=typedIROwnedReceiptJoin(files,r);err==nil{t.Fatal("accepted later derived semantics as v6")}
   files["go2rust-manual-adapters.json"]=raw
   if err:=typedIROwnedReceiptJoin(files,r);err!=nil{t.Fatal(err)}
  })
 }
 for _,name:=range []string{"duplicate-symbol","duplicate-instance","borrowed-receiver","wrong-abi","mixed-runtime"}{
  t.Run(name,func(t *testing.T){
   var changed typedIRManualAssetReceipt
   if err:=json.Unmarshal(raw,&changed);err!=nil{t.Fatal(err)}
   switch name{
   case "duplicate-symbol":changed.Adapters[1].Symbol=changed.Adapters[0].Symbol
   case "duplicate-instance":changed.Adapters[1].Instance=changed.Adapters[0].Instance
   case "borrowed-receiver":changed.Adapters[1].NeedsReceiverBorrow=true
   case "wrong-abi":changed.Adapters[1].OwnedABI=typedIRManualDigest([]byte("forged ABI"))
   case "mixed-runtime":changed.ReceiverRuntimePath="src/other.rs"
   }
   files["go2rust-manual-adapters.json"]=toBytes(changed)
   if err:=typedIROwnedReceiptJoin(files,r);err==nil{t.Fatal("accepted coherent mixed receipt")}
  })
 }
}
