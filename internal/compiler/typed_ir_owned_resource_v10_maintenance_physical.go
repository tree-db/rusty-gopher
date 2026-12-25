package compiler

// Versioned prior physical derived-resource receipt rejoin for a future
// V10-only maintenance transaction. This is intentionally not the V7
// receipt reader, and it cannot grant source, runtime, method, ownership,
// promotion or emission authority. Current checked V10 source/IR must be
// independently rebuilt by the ordinary compiler for every regeneration.
import (
 "encoding/json"
 "fmt"
 "path"
 "reflect"
 "sort"
)

type typedIROwnedDerivedMaintenanceStable struct{
 Manifest typedIROwnedV7Manifest `json:"manifest"`
 OwnerID string `json:"owner_id"`
 ChildID string `json:"child_id"`
 Interface string `json:"interface"`
 DeriveID string `json:"derive_id"`
 ParentField string `json:"parent_field"`
 Input string `json:"hand_input"`
 Snapshot string `json:"hand_snapshot"`
 SharedSHA256 string `json:"hand_sha256"`
 Generated typedIROwnedV10GeneratedReceipt `json:"generated_method"`
 DelegatedABI map[string]string `json:"delegated_abi_sha256"`
 ErrorIDs []string `json:"error_roots"`
}
type typedIROwnedDerivedPhysicalReceipt struct{
 Stable typedIROwnedDerivedMaintenanceStable
 Receipt typedIRManualAssetReceipt
 Counterparts map[string]Entry
 ReceiptSHA256 string
}
func typedIROwnedDerivedReceiptPhysical(files map[string][]byte,manifest typedIROwnedV7Manifest,manifestSHA string)(*typedIROwnedDerivedPhysicalReceipt,error){
 fail:=func(reason string)(*typedIROwnedDerivedPhysicalReceipt,error){return nil,fmt.Errorf("different physical owned derived emission/report join: %s",reason)}
 mbytes,e:=json.Marshal(manifest);if e!=nil{return nil,e}
 m,e:=typedIROwnedV7Decode(mbytes);if e!=nil||m.Schema!=typedIROwnedV10Schema||m.Child==nil||!typedIRManualCanonicalDigest(manifestSHA){return fail("explicit V10 manifest")}
 raw:=files["go2rust-manual-adapters.json"]
 var rec typedIRManualAssetReceipt
 if e=typedIROwnedCanonical(raw,&rec);e!=nil{return nil,e}
 a:=rec.OwnedResource
 ownerID:="go.resource/v1:"+m.Resource.Package+"#"+m.Resource.Type
 childID:="go.resource/v1:"+m.Child.Package+"#"+m.Child.Type
 if rec.Schema!="go2rust-manual-adapters/receipt-v9"||rec.ManifestSHA256!=manifestSHA||a==nil||a.Derived==nil||a.OrdinaryForwarding!=nil||
 rec.ReadOnlyRuntimePath!=""||rec.ReadOnlyRuntimeSHA256!=""||rec.ReceiverRuntimePath!=""||rec.ReceiverRuntimeSHA256!=""||rec.ResultRuntimePath!=""||rec.ResultRuntimeSHA256!=""||
 rec.ManualWrapperOperations<=0||rec.GeneratedOperations<=0||rec.GeneratedPackageInitializers<=0||
 a.ID!=ownerID||a.Spec!=m.Resource||a.HandPath!="src/hand_operations.rs"||a.HandSHA256!=m.Resource.RustSHA256||
 a.RootModulePath!="src/generated_resource.rs"||!typedIRProjectRelative(rec.ManifestPath)||!typedIRManualCanonicalDigest(a.RootModuleSHA256)||
 typedIRManualDigest(files[a.HandPath])!=a.HandSHA256||typedIRManualDigest(files[a.RootModulePath])!=a.RootModuleSHA256{return fail("explicit parent and shared physical hand/root module")}
 for _,n:=range []string{"src/go_native_local_resource.rs","src/go_native_readonly_snapshot.rs","src/go_native_owned_resource_lifecycle.rs","src/go_native_derived_copy.rs"}{
  h:=a.RuntimeSHA256[n];if !typedIRManualCanonicalDigest(h)||typedIRManualDigest(files[n])!=h{return fail("physical runtime roster")}
 }
 if len(a.RuntimeSHA256)!=4{return fail("exact runtime roster")}
 d:=a.Derived
 if d.ID!=childID||d.Source!=*m.Child||d.Interface==""||d.ParentField==""||d.ChildType==0||
 d.SourceViews==nil||d.IRViews==nil||d.IRViews.CopyBound==nil||!d.IRViews.CopyBound.RequiresRuntimeNoGrowth||
 d.IRViews.CopyGrowthPolicy!="checked-source-no-growth-runtime-fenced"||d.IRViews.CopyBound.MaxViewBytes<0||
 d.IRViews.CopyBound.MaxViewBytes>d.IRViews.CopyBound.MinDestinationCapacity{return fail("explicit derived source and bounded generated Copy")}
 // All original counterpart identities are independently assigned by
 // the emitter. Source/call spans remain historical evidence only.
 var fm struct{
  Schema string `json:"schema"`
  Backend string `json:"backend"`
  Files []Entry `json:"files"`
  NotSelected []string `json:"not_selected"`
 }
 if e=typedIROwnedCanonical(files["go2rust-manifest.json"],&fm);e!=nil{return nil,e}
 if fm.Schema!="go2rust-manifest/v1"||fm.Backend!="typed-ir"||len(fm.NotSelected)!=0||len(fm.Files)==0{return fail("complete ordinary source counterparts")}
 cps:=map[string]Entry{}
 outputPaths:=map[string]bool{}
 for _,row:=range fm.Files{
  if !typedIRManualRelative(row.Go,".go")||!typedIRManualRelative(row.Rust,".rs")||!typedIRManualCanonicalDigest(row.SHA256)||
  row.Role!="production"||row.Package==""||cps[row.Go].Go!=""||outputPaths[row.Rust]||len(files[row.Rust])==0{return fail("physical counterpart roster")}
  cps[row.Go]=row;outputPaths[row.Rust]=true
 }
 specs:=map[string]typedIROwnedV7AdapterSpec{}
 var generated,derive typedIROwnedV7AdapterSpec
 for _,sp:=range m.Adapters{
  cp:=cps[sp.GoFile];if cp.SHA256!=sp.GoSHA256||cp.Package!=m.Resource.Package{return fail("exact original operation counterpart")}
  specs[sp.ID]=sp
  if sp.Mode=="generated_method"{generated=sp}
  if sp.Mode=="derive_owned_interface"{derive=sp}
 }
 if generated.ID==""||derive.ID==""||d.Derive!=derive.ID||d.Generated.Declaration!=generated.ID||
 d.Generated.GoFile!=generated.GoFile||d.Generated.GoSHA256!=generated.GoSHA256||d.Generated.DeclarationSHA256!=generated.DeclarationSHA256||
 d.Generated.BodySHA256!=generated.BodySHA256||d.Generated.ABISHA256!=generated.ABISHA256||
 d.Generated.OriginalRust!=cps[generated.GoFile].Rust||typedIRManualDigest(files[d.Generated.OriginalRust])!=d.Generated.OriginalRustSHA256{
  return fail("actual original generated method counterpart, not a manual body")
 }
 if d.SourceViews.CopyDeclaration!=generated.ID||d.IRViews.Views!=len(d.SourceViews.Views)||d.IRViews.Copies!=len(d.SourceViews.Copies)||
 d.IRViews.IndependentCopies!=1||d.IRViews.CopyAppend.Instance==0||d.IRViews.CopyAppend.Block==0||d.IRViews.CopyAppend.Instruction<0||
 d.IRViews.CopyAppend.Span.File==0||d.IRViews.CopyAppend.Span.End<=d.IRViews.CopyAppend.Span.Start{return fail("actual bounded view/Copy receipt shape")}
 for _,site:=range d.SourceViews.Views{
  cp:=cps[site.File];if cp.SHA256!=site.GoSHA256||!typedIRManualCanonicalDigest(site.CallSHA256)||site.Call.File==0||site.Call.End<=site.Call.Start{return fail("historical exact source view counterpart")}
 }
 for _,site:=range d.SourceViews.Copies{
  cp:=cps[site.File];if cp.SHA256!=site.GoSHA256||!typedIRManualCanonicalDigest(site.CallSHA256)||site.DestinationCapacity<d.IRViews.CopyBound.MaxViewBytes||
  site.Call.File==0||site.Call.End<=site.Call.Start{return fail("historical exact generated Copy source counterpart")}
 }
 stable:=typedIROwnedDerivedMaintenanceStable{Manifest:m,OwnerID:ownerID,ChildID:childID,Interface:d.Interface,DeriveID:derive.ID,ParentField:d.ParentField,
 Input:path.Join(path.Dir(rec.ManifestPath),m.Resource.RustFile),Snapshot:a.HandPath,SharedSHA256:a.HandSHA256,
 Generated:d.Generated,DelegatedABI:map[string]string{},ErrorIDs:[]string{}}
 stable.Generated.OriginalRustSHA256="" // regenerated Rust may improve
 // Canonical generated error identities; transient symbols cannot be
 // reused as stable declaration identifiers across regeneration.
 roots:=map[string]typedIROwnedV7RootSpec{};symbols:=map[IRSymbolID]bool{};instances:=map[IRInstanceID]bool{}
 for _,root:=range m.ErrorRoots{roots[m.Resource.Package+"#"+root.Variable]=root}
 for _,root:=range a.ErrorRoots{
  sp,ok:=roots[root.ID];if !ok||sp!=root.Spec||root.Symbol==0||symbols[root.Symbol]{return fail("exact original initialized error root")}
  symbols[root.Symbol]=true;delete(roots,root.ID);stable.ErrorIDs=append(stable.ErrorIDs,root.ID)
 }
 if len(roots)!=0{return fail("complete original error root roster")}
 sort.Strings(stable.ErrorIDs)
 wrappers:=map[string]*typedIRManualArtifact{};wrapperPaths:=map[string]bool{}
 if len(rec.Adapters)!=len(specs)-1||rec.ManualBodies!=len(rec.Adapters){return fail("complete manual operation rows except generated method")}
 for _,row:=range rec.Adapters{
  if row==nil||row.Symbol==0||row.Instance==0||symbols[row.Symbol]||instances[row.Instance]||row.NeedsReadOnlyBytes||row.NeedsReceiverBorrow||
  row.ResultModes!=nil||row.FreshResultSource!=nil||row.FreshResultErrorBridge!=nil||row.VisibleByteInput!=nil||row.ForeignBodylessID!=""||
  wrappers[row.DeclarationID]!=nil||wrapperPaths[row.WrapperPath]||!typedIRManualRelative(row.WrapperPath,".rs")||outputPaths[row.WrapperPath]||
  row.WrapperPath==a.HandPath||row.WrapperPath==a.RootModulePath{return fail("unique exact manual operation ownership")}
  sp,ok:=specs[row.DeclarationID]
  cp:=cps[sp.GoFile]
  if !ok||sp.Mode=="generated_method"||row.OperationOwner!=sp.Owner||row.OwnedResourceID!=ownerID||row.OwnedOperation!=sp.Mode||
  row.HandSymbol!=sp.Hand||row.GoPackage!=cp.Package||row.GoFile!=sp.GoFile||row.GoSHA256!=sp.GoSHA256||row.Function!=sp.Function||
  row.DeclarationSHA256!=sp.DeclarationSHA256||row.BodySHA256!=sp.BodySHA256||row.OwnedABI!=sp.ABISHA256||
  row.OriginalRust!=cp.Rust||row.SourcePath!=a.HandPath||row.InputRustFile!=m.Resource.RustFile||row.RustSHA256!=a.HandSHA256||
  row.Role!="manual"||row.GoSignature==""||!typedIRManualCanonicalDigest(row.WrapperSHA256)||typedIRManualDigest(files[row.WrapperPath])!=row.WrapperSHA256{return fail("manual operation source, role, ABI and physical wrapper")}
  expectedType:=m.Resource.Type;if sp.Owner=="child"{expectedType=m.Child.Type}
  if sp.Mode=="construct_owned"{if row.ReceiverType!=""||row.ReceiverMode!=""{return fail("constructor receiver")}}else if row.ReceiverType!=expectedType||row.ReceiverMode!=typedIROwnedV7ReceiverMode{return fail("exact actual manual receiver")}
  if sp.Delegate!=""{
   delegated:=row.DelegatedRead
   if delegated==nil||delegated.ChildID!=sp.ID||delegated.ParentID!=sp.Delegate||delegated.DeriveID!=derive.ID||delegated.ParentField!=d.ParentField||
   delegated.GoFile!=sp.GoFile||delegated.GoSHA256!=sp.GoSHA256||delegated.ABISHA256!=sp.ABISHA256||
   !typedIRManualCanonicalDigest(delegated.CallSHA256)||len(delegated.Fields)!=len(sp.DelegateFields){return fail("exact delegated operation ABI")}
   for j,f:=range delegated.Fields{if f.Name!=sp.DelegateFields[j]||f.Index<0||!typedIRManualCanonicalDigest(f.SourceSHA256){return fail("exact derived delegate field roster")}}
   if i:=sort.SearchStrings(stable.ErrorIDs,delegated.ErrorRoot);i>=len(stable.ErrorIDs)||stable.ErrorIDs[i]!=delegated.ErrorRoot{return fail("exact delegated source error root")}
   stable.DelegatedABI[sp.ID]=delegated.ABISHA256
  }else if row.DelegatedRead!=nil{return fail("unrelated delegated authority")}
  symbols[row.Symbol]=true;instances[row.Instance]=true;wrappers[sp.ID]=row;wrapperPaths[row.WrapperPath]=true
 }
 methods:=map[string]typedIROwnedV10DynamicMethod{};methodIDs:=map[typedIRMethodID]bool{}
 for _,method:=range d.Methods{
  sp,ok:=specs[method.Declaration]
  if !ok||sp.Owner!="child"||methods[method.Declaration].Declaration!=""||method.Method==0||methodIDs[method.Method]||method.Symbol==0||method.Instance==0{return fail("unique exact child method roster")}
  if sp.Mode=="generated_method"{if symbols[method.Symbol]||instances[method.Instance]||method.Declaration!=generated.ID||method.Instance!=d.IRViews.CopyAppend.Instance{return fail("generated method identity")}}else{
   w:=wrappers[sp.ID];if w==nil||w.Symbol!=method.Symbol||w.Instance!=method.Instance{return fail("actual selected child wrapper method")}
  }
  methods[method.Declaration]=method;methodIDs[method.Method]=true
 }
 for _,sp:=range specs{if sp.Owner=="child"&&methods[sp.ID].Declaration==""{return fail("missing child interface method")}}
 calls:=map[IRSpan]bool{}
 for _,call:=range d.Calls{
  method,ok:=methods[call.Declaration]
  if !ok||call.Method!=method.Method||call.Symbol!=method.Symbol||call.Caller==0||call.Block==0||call.Index<0||
  call.Span.File==0||call.Span.End<=call.Span.Start||calls[call.Span]||cps[call.File].Go==""||!typedIRManualCanonicalDigest(call.SHA256){return fail("historical actual child dispatch source site")}
  calls[call.Span]=true
 }
 if len(calls)==0{return fail("missing historical actual child dispatch")}
 for _,site:=range d.Assertions{
  if site.Caller==0||site.Block==0||site.Index<0||site.Span.File==0||site.Span.End<=site.Span.Start||calls[site.Span]||
  cps[site.File].Go==""||!typedIRManualCanonicalDigest(site.SHA256){return fail("historical actual child assertion site")}
  calls[site.Span]=true
 }
 return &typedIROwnedDerivedPhysicalReceipt{Stable:stable,Receipt:rec,Counterparts:cps,ReceiptSHA256:typedIRManualDigest(raw)},nil
}
func typedIROwnedDerivedStableRejoin(before,after *typedIROwnedDerivedPhysicalReceipt)error{
 if before==nil||after==nil||!reflect.DeepEqual(before.Stable,after.Stable){return fmt.Errorf("stale or changed explicit derived owner group; new baseline required")}
 return nil
}
