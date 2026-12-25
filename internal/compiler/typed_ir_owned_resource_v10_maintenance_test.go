package compiler

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIROwnedDerivedMaintenanceOwnership(t *testing.T){
 t.Run("effective checked direct and delegated ABI",func(t *testing.T){
  base:=typedIRManualDigest([]byte("base lifecycle ABI"))
  combined:=typedIRManualDigest([]byte("actual delegated parent source ABI"))
  parent:="go.method/v1:example.com/p#Owner.Read"
  for _,tc:=range []struct{declared,delegate,delegated,want string}{
   {base,"","",base},{combined,parent,combined,combined},
   {combined,"","",""},{base,"",combined,""},
   {base,parent,combined,""},{combined,parent,"",""},
  }{
   got,e:=typedIROwnedDerivedMaintenanceABI(base,tc.declared,tc.delegate,tc.delegated)
   if tc.want==""{if e==nil||got!=""{t.Fatalf("accepted contradictory effective ABI: %s",got)}}else if e!=nil||got!=tc.want{t.Fatalf("different exact effective ABI: %s %v",got,e)}
  }
 })
 t.Run("trusted digest only explicit V10 previous",func(t *testing.T){
  digest:=typedIRManualDigest([]byte("trusted ledger"))
  for _,tc:=range []struct{schema string;enabled bool;previous,pin,want string}{
   {typedIROwnedV7Schema,true,"prior",digest,"only for V10-derived previous"},
   {typedIROwnedV10Schema,true,"prior","","requires explicit trusted"},
   {typedIROwnedV10Schema,true,"",digest,"only for V10-derived previous"},
   {typedIROwnedV10Schema,false,"prior",digest,"requires explicit V10-derived maintenance"},
  }{
   p:=&IRProgram{ownedV7:&typedIROwnedV7Input{manifest:typedIROwnedV7Manifest{Schema:tc.schema}}}
   if _,e:=prepareTypedIRManualMaintenance(p,typedIRMaintenanceOptions{Enabled:tc.enabled,Previous:tc.previous,PreviousLedgerSHA256:tc.pin},"unused",nil);e==nil||!strings.Contains(e.Error(),tc.want){t.Fatalf("different exact trusted digest scope refusal: %v",e)}
  }
 })
 hand:=[]byte("shared owner and child operations")
 receipt:=[]byte("prior actual adapter receipt")
 counterpart:=[]byte("ordinary generated Copy")
 files:=map[string][]byte{"src/hand_operations.rs":hand,"src/generated_resource.rs":[]byte("roles"),
  "src/manual_adapter_1.rs":[]byte("owner wrapper"),"src/manual_adapter_2.rs":[]byte("child wrapper"),
  "src/go/child.rs":counterpart,typedIRManualMaintenancePath:[]byte("report"),"go2rust-manual-adapters.json":receipt}
 parentID:="go.resource/v1:example.com/p#Owner";childID:="go.resource/v1:example.com/p#Child"
 generatedID:="go.method/v1:example.com/p#Child.Copy"
 r:=&typedIROwnedDerivedMaintenanceReport{typedIRManualMaintenanceReport:typedIRManualMaintenanceReport{
  Schema:typedIROwnedDerivedMaintenanceSchema,Declarations:[]typedIRManualMaintenanceRow{
   {typedIRManualContractRow:typedIRManualContractRow{ID:"go.func/v1:example.com/p#Open"},WrapperPath:"src/manual_adapter_1.rs"},
   {typedIRManualContractRow:typedIRManualContractRow{ID:"go.method/v1:example.com/p#Child.Close"},WrapperPath:"src/manual_adapter_2.rs"},
  }},DerivedGroup:typedIROwnedDerivedMaintenanceStable{OwnerID:parentID,ChildID:childID,Input:"hand.rs",
  Snapshot:"src/hand_operations.rs",SharedSHA256:typedIRManualDigest(hand),Generated:typedIROwnedV10GeneratedReceipt{
   Declaration:generatedID,OriginalRust:"src/go/child.rs"}},
  ActualAdapterReceiptSHA256:typedIRManualDigest(receipt),GeneratedCounterpartSHA256:typedIRManualDigest(counterpart)}
 entries:=[]Entry{{Go:"child.go",Rust:"src/go/child.rs",Package:"example.com/p",Role:"production",SHA256:typedIRManualDigest([]byte("actual source"))}}
 raw,e:=typedIROwnedDerivedOwnershipFor(files,entries,r);if e!=nil{t.Fatal(e)}
 var good typedIROwnedDerivedProjectOwnership
 if e=typedIROwnedCanonical(raw,&good);e!=nil{t.Fatal(e)}
 if len(good.Group.Members)!=2||good.Group.Members[0].ID==generatedID||good.Group.Members[1].ID==generatedID{t.Fatal("generated Copy incorrectly became manual")}
 if _,e:=typedIRProjectDecodeOwnership(raw);e==nil{t.Fatal("legacy ledger accepted new derived group")}
 if e=typedIROwnedDerivedProjectJoin(&good,r);e!=nil{t.Fatal(e)}
 for _,name:=range []string{"wrong child","fake hand Copy","retagged V7","wrong receipt","generated as hand","wrong counterpart hash","duplicate manual member"}{
  t.Run(name,func(t *testing.T){
   var x typedIROwnedDerivedProjectOwnership
   if e:=json.Unmarshal(raw,&x);e!=nil{t.Fatal(e)}
   switch name{
   case "wrong child":x.ChildID=x.Group.ID
   case "fake hand Copy":x.Group.Members[1].ID=generatedID
   case "retagged V7":x.Schema=typedIROwnedOwnershipSchema
   case "wrong receipt":x.ActualAdapterReceiptSHA256=typedIRManualDigest([]byte("other"))
   case "generated as hand":for j:=range x.Files{if x.Files[j].Path==x.GeneratedCounterpart{x.Files[j].Role=typedIROwnedWrapperRole}}
   case "wrong counterpart hash":for j:=range x.Files{if x.Files[j].Path==x.GeneratedCounterpart{x.Files[j].SHA256=typedIRManualDigest([]byte("changed"))}}
   case "duplicate manual member":x.Group.Members[1].Wrapper=x.Group.Members[0].Wrapper
   }
   if e:=typedIROwnedDerivedProjectJoin(&x,r);e==nil{t.Fatal("accepted contradictory derived ownership")}
  })
 }
 root,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 for name,body:=range files{
  target:=filepath.Join(root,filepath.FromSlash(name));if e:=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(target,body,0600);e!=nil{t.Fatal(e)}
 }
 if e=os.WriteFile(filepath.Join(root,typedIRProjectOwnershipPath),raw,0600);e!=nil{t.Fatal(e)}
 if _,_,e=typedIROwnedDerivedReadPrevious(root);e!=nil{t.Fatal(e)}
 trusted:=typedIRManualDigest(raw)
 if _,_,e=typedIROwnedDerivedReadPreviousPinned(root,trusted);e!=nil{t.Fatal(e)}
 if _,_,e=typedIROwnedDerivedReadPreviousPinned(root,"");e==nil||!strings.Contains(e.Error(),"requires explicit trusted"){t.Fatal("missing explicit trusted ledger accepted",e)}
 if _,_,e=typedIROwnedDerivedReadPreviousPinned(root,typedIRManualDigest([]byte("different")));e==nil||!strings.Contains(e.Error(),"differs from explicit trusted SHA256"){t.Fatal("wrong explicit trusted ledger accepted",e)}
 // Coherently rewrite a physical file and its canonical ledger row. The
 // structural inventory alone can describe these bytes, but the actual
 // externally supplied prior digest must still refuse them.
 var coherent typedIROwnedDerivedProjectOwnership
 if e=json.Unmarshal(raw,&coherent);e!=nil{t.Fatal(e)}
 changed:=[]byte("coherently changed ordinary generated Copy")
 for j:=range coherent.Files{if coherent.Files[j].Path==coherent.GeneratedCounterpart{coherent.Files[j].Bytes=int64(len(changed));coherent.Files[j].SHA256=typedIRManualDigest(changed)}}
 coherentRaw,e:=json.MarshalIndent(&coherent,"","  ");if e!=nil{t.Fatal(e)};coherentRaw=append(coherentRaw,'\n')
 if e=os.WriteFile(filepath.Join(root,"src/go/child.rs"),changed,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(root,typedIRProjectOwnershipPath),coherentRaw,0600);e!=nil{t.Fatal(e)}
 if _,_,e=typedIROwnedDerivedReadPrevious(root);e!=nil{t.Fatal("coherent structural control invalid",e)}
 if _,_,e=typedIROwnedDerivedReadPreviousPinned(root,trusted);e==nil||!strings.Contains(e.Error(),"differs from explicit trusted SHA256"){t.Fatal("coherent modified prior accepted against trusted ledger",e)}
 if e=os.WriteFile(filepath.Join(root,"src/go/child.rs"),counterpart,0600);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(root,typedIRProjectOwnershipPath),raw,0600);e!=nil{t.Fatal(e)}
 if _,_,e=typedIROwnedReadPrevious(root);e==nil{t.Fatal("V7 reader adopted derived ownership")}
 if e=os.WriteFile(filepath.Join(root,"src/go/child.rs"),[]byte("edited"),0600);e!=nil{t.Fatal(e)}
 if _,_,e=typedIROwnedDerivedReadPrevious(root);e==nil{t.Fatal("edited previous actual counterpart accepted")}
}
