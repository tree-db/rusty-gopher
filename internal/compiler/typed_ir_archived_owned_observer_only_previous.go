package compiler

// Trusted prior observer-only source ownership is custody, never a
// runtime-success assertion. The successor executes its own checked
// source/IR admission, emits a fresh crate, and receives a separate
// external frozen-fixture parity proof. A prior crate is never edited.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "io"
 "io/fs"
 "os"
 "path/filepath"
 "reflect"
 "sort"
)

const typedIROwnedArchivedObserverOnlyRegenerationPath="go2rust-archived-owned-observer-only-regeneration.json"
const typedIROwnedArchivedObserverOnlyRegenerationRole="compiler_generated_observer_only_regeneration_receipt"

type typedIROwnedArchivedObserverOnlyPrevious struct {
 path string
 primarySHA,ownershipSHA string
 primaryRaw,ownershipRaw []byte
 ledger typedIROwnedArchivedObserverOnlyOwnership
 receipt typedIROwnedArchiveLibraryReceipt
 physical map[string]typedIROwnedArchiveLibraryPhysicalFile
}

func typedIROwnedArchivedObserverOnlyPriorPhysical(path string)(map[string]typedIROwnedArchiveLibraryPhysicalFile,error){
 fail:=func(reason string)(map[string]typedIROwnedArchiveLibraryPhysicalFile,error){return nil,fmt.Errorf("unproved actual prior observer-only physical custody: %s",reason)}
 physical:=map[string]typedIROwnedArchiveLibraryPhysicalFile{};dirs:=map[string]bool{}
 if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return fail("canonical absolute prior directory")}
 resolved,err:=filepath.EvalSymlinks(path)
 if err!=nil{return nil,err};if resolved!=path{return fail("no prior directory symlink")}
 info,err:=os.Lstat(path);if err!=nil{return nil,err};if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return fail("actual prior directory")}
 err=filepath.WalkDir(path,func(name string,d fs.DirEntry,e error)error{
  if e!=nil{return e};if name==path{return nil}
  rel,e:=filepath.Rel(path,name);if e!=nil{return e};rel=filepath.ToSlash(rel)
  if !typedIRProjectRelative(rel)||d.Type()&os.ModeSymlink!=0{return fmt.Errorf("invalid prior observer-only physical path")}
  if d.IsDir(){dirs[rel]=true;return nil}
  st,e:=d.Info();if e!=nil{return e};if !st.Mode().IsRegular()||st.Size()<0||st.Size()>128<<20{return fmt.Errorf("invalid prior observer-only physical leaf")}
  raw,e:=os.ReadFile(name);if e!=nil{return e}
  resolved,e:=filepath.EvalSymlinks(name);if e!=nil{return e}
  after,e:=os.Lstat(name);if e!=nil{return e}
  if resolved!=name||!after.Mode().IsRegular()||!os.SameFile(st,after)||int64(len(raw))!=st.Size()||physical[rel].Path!=""{
   return fmt.Errorf("different actual prior observer-only physical leaf")}
  physical[rel]=typedIROwnedArchiveLibraryPhysicalFile{Path:rel,SHA256:typedIRManualDigest(raw),Bytes:len(raw)}
  return nil
 })
 if err!=nil{return nil,err}
 usedDirs:=map[string]bool{};for file:=range physical{for d:=filepath.Dir(filepath.FromSlash(file));d!=".";d=filepath.Dir(d){usedDirs[filepath.ToSlash(d)]=true}}
 if !reflect.DeepEqual(dirs,usedDirs){return fail("unowned prior empty directory or missing physical ancestor")}
 return physical,nil
}

func typedIROwnedArchivedObserverOnlyPriorDecode(raw []byte,out any)error{
 // The exact externally trusted digest is the historical trust boundary.
 // Also retain closed typed JSON and reject duplicate keys anywhere.
 if len(raw)==0||len(raw)>128<<20{return fmt.Errorf("invalid prior observer-only JSON size")}
 tokens:=json.NewDecoder(bytes.NewReader(raw));tokens.UseNumber()
 var visit func(int)error
 visit=func(depth int)error{
  if depth>128{return fmt.Errorf("invalid prior observer-only JSON nesting")}
  t,e:=tokens.Token();if e!=nil{return e}
  delim,ok:=t.(json.Delim);if !ok{return nil}
  switch delim{
  case '{':
   seen:=map[string]bool{}
   for tokens.More(){key,e:=tokens.Token();if e!=nil{return e};k,ok:=key.(string);if !ok||seen[k]{return fmt.Errorf("duplicate prior observer-only JSON key")};seen[k]=true;if e=visit(depth+1);e!=nil{return e}}
   end,e:=tokens.Token();if e!=nil{return e};if end!=json.Delim('}') {return fmt.Errorf("invalid prior observer object")}
  case '[':
   for tokens.More(){if e:=visit(depth+1);e!=nil{return e}}
   end,e:=tokens.Token();if e!=nil{return e};if end!=json.Delim(']'){return fmt.Errorf("invalid prior observer array")}
  default:return fmt.Errorf("invalid prior observer JSON token")
  };return nil
 }
 if err:=visit(0);err!=nil{return err};if _,err:=tokens.Token();err!=io.EOF{return fmt.Errorf("trailing prior observer JSON")}
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields();decoder.UseNumber()
 if err:=decoder.Decode(out);err!=nil{return err}
 var extra any;if err:=decoder.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing prior observer typed JSON")}
 return nil
}

func loadTypedIROwnedArchivedObserverOnlyPrevious(path,primarySHA,ownershipSHA string)(*typedIROwnedArchivedObserverOnlyPrevious,error){
 fail:=func(reason string)(*typedIROwnedArchivedObserverOnlyPrevious,error){return nil,fmt.Errorf("unproved trusted prior observer-only ownership: %s",reason)}
 if !typedIRManualCanonicalDigest(primarySHA)||!typedIRManualCanonicalDigest(ownershipSHA)||primarySHA==ownershipSHA{return fail("external trusted primary and ownership digests")}
 physical,e:=typedIROwnedArchivedObserverOnlyPriorPhysical(path);if e!=nil{return nil,e}
 primaryName,ledgerName:=typedIROwnedArchivedObserverOnlyPrimaryReceiptPath,typedIROwnedArchivedObserverOnlyOwnershipPath
 if physical[primaryName].SHA256!=primarySHA||physical[ledgerName].SHA256!=ownershipSHA{return fail("actual externally trusted raw receipt pins")}
 primaryRaw,e:=os.ReadFile(filepath.Join(path,primaryName));if e!=nil{return nil,e}
 ownershipRaw,e:=os.ReadFile(filepath.Join(path,ledgerName));if e!=nil{return nil,e}
 if typedIRManualDigest(primaryRaw)!=primarySHA||typedIRManualDigest(ownershipRaw)!=ownershipSHA{return fail("actual raw receipt bytes")}
 p:=&typedIROwnedArchivedObserverOnlyPrevious{path:path,primarySHA:primarySHA,ownershipSHA:ownershipSHA,primaryRaw:primaryRaw,ownershipRaw:ownershipRaw,physical:physical}
 if e=typedIROwnedArchivedObserverOnlyPriorDecode(primaryRaw,&p.receipt);e!=nil{return nil,e}
 if e=typedIROwnedArchivedObserverOnlyPriorDecode(ownershipRaw,&p.ledger);e!=nil{return nil,e}
 a,b:=&p.receipt,&p.ledger
 if a.Schema!="go2rust-archived-owned-observer-only-experiment/receipt-v1"||a.Status!="generated_observer_only_experiment_unentered_original_startup_not_executed_not_yet_observed"||
 !a.Runnable||a.StartupAuthority||!a.ReceiptExcludesSelf||a.RootPath!="src/main.rs"||a.ObserverOnlyExperiment==nil||a.RunnableStartupDisposition!=nil||
 b.Schema!=typedIROwnedArchivedObserverOnlyOwnershipSchema||b.Status!="actual_observer_only_source_ownership_unentered_startup_not_executed_not_yet_observed"||
 !b.Runnable||b.StartupAuthority||!b.ObserverOnlyExperiment||!b.ActiveSelectedStartupAuthority||b.OriginalUnenteredStartupExecuted||
 b.UniversalOriginalStartupEquivalence||b.RustRuntimeExecuted||b.ImplicitPromotion||
 b.StartupDispositionInputRole!="all_original_root_and_owner_identity_custody_only_unentered_startup_not_executed"||
 b.Root!="src/main.rs"||a.RequestSHA256!=b.RequestSHA256||a.ResourceManifestSHA256!=b.ResourceManifestSHA256||
 a.CargoManifestSHA256!=b.CargoManifestSHA256||a.CargoLockSHA256!=b.CargoLockSHA256||a.NilCopyMaximum!=b.NilCopyMaximum||
 a.RunnableEntrySource!=b.Entry||!typedIRManualCanonicalDigest(b.ActualArchivePinSHA256)||!typedIRManualCanonicalDigest(b.ActualArchiveNativeInputSHA256){return fail("prior distinct observer-only source mode and no strict startup or runtime claim")}
 if !reflect.DeepEqual(b.ExcludedReceiptPaths,[]string{ledgerName,primaryName})||len(a.PhysicalFiles)!=len(physical)-1||len(b.Files)!=len(physical)-2{return fail("actual prior physical receipt closure")}
 pr:=map[string]typedIROwnedArchiveLibraryPhysicalFile{};lr:=map[string]typedIROwnedArchiveLibraryPhysicalFile{}
 for _,row:=range a.PhysicalFiles{
  raw,ok:=physical[row.Path];if !ok||row.Path==primaryName||pr[row.Path].Path!=""||row.Role==""||row.SHA256!=raw.SHA256||row.Bytes!=raw.Bytes{return fail("complete actual prior primary physical ledger")};pr[row.Path]=row
 }
 for _,row:=range b.Files{
  if row.Path==primaryName||row.Path==ledgerName||lr[row.Path].Path!=""||!reflect.DeepEqual(row,pr[row.Path]){return fail("complete actual prior ownership physical ledger")};lr[row.Path]=row
 }
 if pr[ledgerName].Role!="compiler_generated_observer_only_runnable_ownership"||pr["src/main.rs"].Role!="compiler_generated_observer_only_experiment_root"||
 b.OriginalEntryRustSHA256!=physical["src/main.rs"].SHA256||b.SourceMappingSHA256!=physical["go2rust-manifest.json"].SHA256||
 b.CargoManifestSHA256!=physical["Cargo.toml"].SHA256||b.CargoLockSHA256!=physical["Cargo.lock"].SHA256||len(b.Hand)==0||len(b.Generated)==0||len(b.Assets)==0{return fail("exact prior root/mapping/cargo and ownership roles")}
 if e=typedIROwnedArchivedObserverOnlyPreviousSourceRows(a,b);e!=nil{return nil,e}
 mappingRaw,e:=os.ReadFile(filepath.Join(path,"go2rust-manifest.json"));if e!=nil{return nil,e}
 if e=typedIROwnedArchivedObserverOnlyPreviousMapping(mappingRaw,b.SourceFiles,pr);e!=nil{return nil,e}
 if e=typedIROwnedArchivedObserverOnlyPreviousPlan(a,b);e!=nil{return nil,e}
 root,e:=os.ReadFile(filepath.Join(path,"src/main.rs"));if e!=nil{return nil,e};lastEnd,lastIndex:=-1,-1
 for _,row:=range b.StartupRust{if row.NativeIndex<0||row.NativeIndex<lastIndex||row.Package==""||row.Kind==""||row.Start<0||row.Start<lastEnd||row.End<=row.Start||row.End>len(root)||typedIRManualDigest(root[row.Start:row.End])!=row.SHA256{return fail("exact prior physical startup Rust spans")};lastEnd=row.End;lastIndex=row.NativeIndex}
 if e=p.recheck();e!=nil{return nil,e}
 return p,nil
}

func (p *typedIROwnedArchivedObserverOnlyPrevious)recheck()error{
 if p==nil||p.path==""{return fmt.Errorf("missing trusted prior observer-only custody")}
 physical,e:=typedIROwnedArchivedObserverOnlyPriorPhysical(p.path);if e!=nil{return e}
 if !reflect.DeepEqual(physical,p.physical)||physical[typedIROwnedArchivedObserverOnlyPrimaryReceiptPath].SHA256!=p.primarySHA||
 physical[typedIROwnedArchivedObserverOnlyOwnershipPath].SHA256!=p.ownershipSHA{return fmt.Errorf("different immutable trusted previous observer-only physical source")}
 return nil
}

func typedIROwnedArchivedObserverOnlyPreviousSourceRows(a *typedIROwnedArchiveLibraryReceipt,b *typedIROwnedArchivedObserverOnlyOwnership)error{
 key:=func(row typedIROwnedArchiveLibrarySourceFile)string{return row.Package+"\x00"+row.GoFile}
 prior:=map[string]typedIROwnedArchiveLibrarySourceFile{};owned:=map[string]typedIROwnedArchiveLibrarySourceFile{}
 for i,row:=range a.SourceFiles{ k:=key(row);if row.Package==""||row.GoFile==""||prior[k].GoFile!=""||!typedIRManualCanonicalDigest(row.GoSHA256)||i>0&&a.SourceFiles[i-1].GoFile>=row.GoFile{return fmt.Errorf("different prior canonical primary source order or roster")};prior[k]=row }
 for i,row:=range b.SourceFiles{ k:=key(row);if row.Package==""||row.GoFile==""||owned[k].GoFile!=""||i>0&&key(b.SourceFiles[i-1])>=k{return fmt.Errorf("different prior canonical ownership source order or roster")};owned[k]=row }
 if len(prior)==0||!reflect.DeepEqual(prior,owned)||!reflect.DeepEqual(a.RunnableStartupRust,b.StartupRust){return fmt.Errorf("different exact prior full source rows or startup span ownership")}
 return nil
}

// The trusted raw ownership digest and physical map SHA do not alone
// establish consistency of provenance. Rejoin the previous emitted
// mapping's exact checked Go/Rust/package/role/source-digest rows and
// complete selected/unselected inventory to the independently agreeing
// primary and ownership ledgers, just as the first emitter does.
func typedIROwnedArchivedObserverOnlyPreviousMapping(raw []byte,sources []typedIROwnedArchiveLibrarySourceFile,
 physical map[string]typedIROwnedArchiveLibraryPhysicalFile)error{
 fail:=func(reason string)error{return fmt.Errorf("different actual prior observer-only source mapping: %s",reason)}
 mapRow:=physical["go2rust-manifest.json"]
 if mapRow.Path!="go2rust-manifest.json"||mapRow.Role!="compiler_generated_source_mapping"||mapRow.SHA256!=typedIRManualDigest(raw)||mapRow.Bytes!=len(raw){return fail("exact physical source mapping bytes and role")}
 type mappingRow struct{Go string `json:"go"`;Rust string `json:"rust"`;Package string `json:"package"`;Role string `json:"role"`;SHA256 string `json:"sha256"`}
 var mapping struct{Schema string `json:"schema"`;Backend string `json:"backend"`;Files []mappingRow `json:"files"`;NotSelected []string `json:"not_selected"`}
 if err:=typedIROwnedArchivedObserverOnlyPriorDecode(raw,&mapping);err!=nil{return err}
 if mapping.Schema!="go2rust-manifest/v1"||mapping.Backend!="typed-ir-bounded-observer-only-experiment"||mapping.Files==nil||mapping.NotSelected==nil{return fail("exact closed observer-only mapping schema")}
 sourceByFile:=map[string]typedIROwnedArchiveLibrarySourceFile{}
 counterparts,wantUnselected:=map[string]bool{},map[string]bool{}
 for _,row:=range sources{
  key:=row.Package+"\x00"+row.GoFile
  if !typedIRProjectIdentity(row.Package)||!typedIRProjectRelative(row.GoFile)||!typedIRManualCanonicalDigest(row.GoSHA256)||sourceByFile[key].GoFile!=""{return fail("unique actual checked source inventory")}
  switch row.Status{
  case "actual_bounded_runnable_source_counterpart":
   leaf:=physical[row.RustPath]
   if !typedIRProjectRelative(row.RustPath)||counterparts[row.RustPath]||leaf.Path!=row.RustPath||leaf.Role!="compiler_generated_original_source_counterpart"||
    leaf.Bytes<=0||!typedIRManualCanonicalDigest(leaf.SHA256){return fail("exact prior generated source counterpart physical role")}
   counterparts[row.RustPath]=true
  case "source_checked_no_actual_generated_runnable_frame":
   if row.RustPath!=""||wantUnselected[row.GoFile]{return fail("exact unselected original source row")}
   wantUnselected[row.GoFile]=true
  default:return fail("unknown original checked source disposition")
  }
  sourceByFile[key]=row
 }
 if len(counterparts)==0||len(mapping.Files)!=len(counterparts){return fail("complete actual prior generated source mapping")}
 for path,row:=range physical{if row.Role=="compiler_generated_original_source_counterpart"&&!counterparts[path]{return fail("unowned prior physical counterpart")}}
 mapped,unselected:=map[string]bool{},map[string]bool{}
 for _,row:=range mapping.Files{
  key:=row.Package+"\x00"+row.Go;source:=sourceByFile[key]
  if mapped[key]||row.Role!="bounded_runnable_source"||source.Status!="actual_bounded_runnable_source_counterpart"||
   source.RustPath!=row.Rust||source.GoSHA256!=row.SHA256{return fail("actual exact prior source counterpart mapping")}
  mapped[key]=true
 }
 for _,path:=range mapping.NotSelected{
  if unselected[path]||!wantUnselected[path]{return fail("actual exact prior unselected source mapping")};unselected[path]=true
 }
 if len(unselected)!=len(wantUnselected){return fail("complete actual prior unselected source roster")}
 return nil
}

func typedIROwnedArchivedObserverOnlyPreviousPlan(a *typedIROwnedArchiveLibraryReceipt,b *typedIROwnedArchivedObserverOnlyOwnership)error{
 p:=a.ObserverOnlyExperiment
 if p==nil||p.Status!=typedIROwnedArchivedObserverOnlyPlanStatus||!p.ExperimentalRunnableCandidate||p.StartupAuthority||p.StrictStartupSealed||
 p.UniversalStartupEquivalence||!p.RequiresActualFixtureParity||p.OriginalRootCount!=len(p.RootRows)||p.OpaqueNotExecutedCount!=len(p.OpaqueRows)||
 p.OriginalRootCount!=b.OriginalSourceRootCount||p.GeneratedRootCount!=b.ActiveSelectedSourceRootCount||
 p.UnenteredRootCount!=b.OriginalUnenteredSourceRootCount||p.OpaqueNotExecutedCount!=b.OriginalUnenteredOpaqueOwnerCount||
 p.ManifestSHA!=b.StartupDispositionSHA256||p.ResourceManifestSHA!=b.ResourceManifestSHA256||p.OriginalCargoSHA!=b.CargoManifestSHA256||
 len(p.CanonicalActiveStockOperationOwners)!=b.CanonicalActiveStockOperationOwnerCount{return fmt.Errorf("different actual previous distinct observer-only active plan")}
 roots:=map[string]bool{};opaque:=map[string]bool{};active,unentered:=0,0
 for _,row:=range p.RootRows{
  k:=fmt.Sprintf("%s\x00%s\x00%d",row.Spec.Source.Package,row.Spec.Source.Kind,row.Spec.Source.Ordinal)
  if roots[k]||row.OwnershipContract!=nil||row.Failure!=""{return fmt.Errorf("invalid actual previous observer-only original root")}
  roots[k]=true
  switch row.Status{case typedIROwnedArchivedObserverOnlyGeneratedStatus:active++
  case typedIROwnedArchivedObserverOnlyUnenteredStatus:unentered++;if len(row.GeneratedStores)!=0||row.GeneratedInitFrame!=0{return fmt.Errorf("unentered original root cannot have generated execution")}
  default:return fmt.Errorf("invalid actual previous original root status")}
 }
 for _,row:=range p.OpaqueRows{
  k:=row.Spec.Package
  if k==""||opaque[k]||row.OwnershipContract!=nil||row.Failure!=""||
   row.Status!=typedIROwnedArchivedObserverOnlyOpaqueStatus&&row.Status!=typedIROwnedArchivedObserverOnlyOpaqueProviderStatus{return fmt.Errorf("invalid actual previous opaque startup status")}
  opaque[k]=true
 }
 if active!=p.GeneratedRootCount||unentered!=p.UnenteredRootCount||active+unentered!=len(roots){return fmt.Errorf("different previous source root status partition")}
 return nil
}

type typedIROwnedArchivedObserverOnlyRegenerationChange struct {
 Declaration string `json:"generated_declaration"`
 GoFile string `json:"go_file"`
 PriorDeclarationSHA string `json:"prior_declaration_sha256"`
 CurrentDeclarationSHA string `json:"current_declaration_sha256"`
 PriorBodySHA string `json:"prior_body_sha256"`
 CurrentBodySHA string `json:"current_body_sha256"`
 PriorRustPath string `json:"prior_rust_path"`
 CurrentRustPath string `json:"current_rust_path"`
 PriorRustSHA string `json:"prior_rust_sha256"`
 CurrentRustSHA string `json:"current_rust_sha256"`
}

func typedIROwnedArchivedObserverOnlyReconcile(r *typedIROwnedArchivedRunnableBinding,current *typedIROwnedArchivedObserverOnlyOwnership,receipt *typedIROwnedArchiveLibraryReceipt,out map[string][]byte,roles map[string]string)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved actual caller-only observer-only regeneration: %s",reason)}
 if r==nil||r.regeneration==nil||r.regeneration.request==nil||r.regeneration.previous==nil||r.regeneration.revision==nil||
 r.regeneration.source!=r.source||r.regeneration.input!=r.input||r.experiment==nil||r.startup!=nil||
 current==nil||receipt==nil||receipt.ObserverOnlyExperiment!=r.experiment||!typedIROwnedArchivedRunnableIRScope(r,r.program,r.bindings,r.source){return fail("actual current revision source and private observer binding")}
 previous:=r.regeneration.previous;prior:=&previous.ledger;spec:=r.regeneration.request.spec
 if e:=previous.recheck();e!=nil{return e}
 if e:=typedIROwnedArchivedObserverOnlyPreviousSourceRows(receipt,current);e!=nil{return e}
 if e:=typedIROwnedArchivedObserverOnlyPreviousPlan(receipt,current);e!=nil{return e}
 if current.StartupAuthority||current.OriginalUnenteredStartupExecuted||current.UniversalOriginalStartupEquivalence||current.RustRuntimeExecuted||
 !current.ObserverOnlyExperiment||!current.ActiveSelectedStartupAuthority||
 current.ResourceManifestSHA256!=prior.ResourceManifestSHA256||current.LibraryManifestSHA256!=prior.LibraryManifestSHA256||
 current.RegistrationManifestSHA256!=prior.RegistrationManifestSHA256||current.NilCopyMaximum!=prior.NilCopyMaximum||
 current.ActualArchiveNativeInputSHA256!=prior.ActualArchiveNativeInputSHA256||
 current.CargoManifestSHA256!=prior.CargoManifestSHA256||current.CargoLockSHA256!=prior.CargoLockSHA256||
 current.Profile!=prior.Profile||current.Entry!=prior.Entry||current.Root!=prior.Root||
 current.ActualArchivePinSHA256==prior.ActualArchivePinSHA256||current.CurrentSourceCensusSHA256==prior.CurrentSourceCensusSHA256||
 !reflect.DeepEqual(current.Resource,prior.Resource)||!reflect.DeepEqual(current.Child,prior.Child)||
 !reflect.DeepEqual(current.ErrorRoots,prior.ErrorRoots)||!reflect.DeepEqual(current.Assets,prior.Assets)||
 !reflect.DeepEqual(current.StartupAdapters,prior.StartupAdapters){return fail("stable checked resource/child/error/hand/startup/cargo/profile and fresh source custody")}
 oldHand:=map[string]typedIROwnedArchivedRunnableOwnedHand{};handIDs:=[]string{}
 for _,row:=range prior.Hand{if row.Source.ID==""||oldHand[row.Source.ID].Source.ID!=""{return fail("unique trusted prior hand IDs")};oldHand[row.Source.ID]=row}
 if len(oldHand)!=len(current.Hand)||len(oldHand)==0{return fail("complete current hand declaration count")}
 for _,row:=range current.Hand{
  old,ok:=oldHand[row.Source.ID]
  if !ok||!reflect.DeepEqual(old.Source,row.Source)||!reflect.DeepEqual(old.Contract,row.Contract)||!reflect.DeepEqual(old.Descriptor,row.Descriptor)||
   old.Wrapper.HandPath!=row.Wrapper.HandPath||old.Wrapper.HandSHA256!=row.Wrapper.HandSHA256||row.Source.GoFile==spec.GoFile{return fail("stable exact handwritten declaration source/ABI/state/asset contract")}
  delete(oldHand,row.Source.ID);handIDs=append(handIDs,row.Source.ID)
 }
 if len(oldHand)!=0{return fail("all prior handwritten declarations retained")};sort.Strings(handIDs)
 for _,asset:=range current.Assets{
  raw,ok:=out[asset.RustPath]
  if !ok||len(raw)!=asset.Bytes||typedIRManualDigest(raw)!=asset.SHA256||previous.physical[asset.RustPath].SHA256!=asset.SHA256||
   previous.physical[asset.RustPath].Bytes!=asset.Bytes{return fail("unchanged exact actual user-owned hand and startup asset bytes")}
 }
 // Whole-file SHA changes in all declarations from that one file, but
 // declaration/body identity changes only for the explicit generated
 // functions. Current counterparts are separately owned actual bytes.
 changeIDs:=map[string]bool{}
 if spec.GoFile==""||!typedIRManualCanonicalDigest(spec.PriorGoSHA256)||!typedIRManualCanonicalDigest(spec.CurrentGoSHA256)||
 spec.PriorGoSHA256==spec.CurrentGoSHA256||len(spec.ChangedDeclarations)==0{return fail("explicit changed original caller source file and functions")}
 for i,id:=range spec.ChangedDeclarations{if id==""||changeIDs[id]||i>0&&spec.ChangedDeclarations[i-1]>=id{return fail("exact unique sorted changed generated function IDs")};changeIDs[id]=true}
 oldGenerated:=map[string]typedIROwnedArchivedRunnableOwnedGenerated{};changes:=[]typedIROwnedArchivedObserverOnlyRegenerationChange{}
 for _,row:=range prior.Generated{if row.Source.ID==""||oldGenerated[row.Source.ID].Source.ID!=""{return fail("unique prior generated function IDs")};oldGenerated[row.Source.ID]=row}
 if len(oldGenerated)!=len(current.Generated)||len(oldGenerated)==0{return fail("complete current generated declaration roster")}
 for _,row:=range current.Generated{
  old,ok:=oldGenerated[row.Source.ID];if !ok||!reflect.DeepEqual(old.SelectedContract,row.SelectedContract){return fail("stable generated declaration ID and selected contract")}
  expected:=old.Source
  if expected.GoFile==spec.GoFile{
   if old.Source.GoSHA256!=spec.PriorGoSHA256||row.Source.GoSHA256!=spec.CurrentGoSHA256{return fail("exact changed caller whole-file digest")}
   expected.GoSHA256=spec.CurrentGoSHA256
  }
  if changeIDs[row.Source.ID]{
   if expected.GoFile!=spec.GoFile||old.SelectedContract!=nil||row.SelectedContract!=nil||
    old.Source.DeclarationSHA256==row.Source.DeclarationSHA256||old.Source.BodySHA256==row.Source.BodySHA256||
    old.RustPath==""||row.RustPath!=old.RustPath||row.RustSHA256==old.RustSHA256||
    previous.physical[old.RustPath].SHA256!=old.RustSHA256||typedIRManualDigest(out[row.RustPath])!=row.RustSHA256{return fail("actual changed generated original caller declaration/body and mapped Rust counterpart")}
   expected.DeclarationSHA256=row.Source.DeclarationSHA256;expected.BodySHA256=row.Source.BodySHA256
   changes=append(changes,typedIROwnedArchivedObserverOnlyRegenerationChange{row.Source.ID,spec.GoFile,old.Source.DeclarationSHA256,row.Source.DeclarationSHA256,old.Source.BodySHA256,row.Source.BodySHA256,old.RustPath,row.RustPath,old.RustSHA256,row.RustSHA256})
   delete(changeIDs,row.Source.ID)
  }
  if !reflect.DeepEqual(expected,row.Source){return fail("different unrequested generated declaration, body, receiver, source or ABI identity")}
  delete(oldGenerated,row.Source.ID)
 }
 if len(oldGenerated)!=0||len(changeIDs)!=0||len(changes)!=len(spec.ChangedDeclarations){return fail("complete exact generated caller-only revision")}
 sort.Slice(changes,func(i,j int)bool{return changes[i].Declaration<changes[j].Declaration})
 // Join the entire checked original source census by stable package/path
 // identity. The single caller file is the only allowed Go byte delta.
 key:=func(row typedIROwnedArchiveLibrarySourceFile)string{return row.Package+"\x00"+row.GoFile}
 oldFiles:=map[string]typedIROwnedArchiveLibrarySourceFile{};changedFiles:=0
 for _,row:=range prior.SourceFiles{oldFiles[key(row)]=row}
 if len(oldFiles)!=len(current.SourceFiles){return fail("same full checked original source census")}
 for _,row:=range current.SourceFiles{
  old,ok:=oldFiles[key(row)];if !ok{return fail("new or missing original checked source file")}
  if row.GoFile==spec.GoFile{
   if old.GoSHA256!=spec.PriorGoSHA256||row.GoSHA256!=spec.CurrentGoSHA256{return fail("exact revised checked caller source row")}
   old.GoSHA256=spec.CurrentGoSHA256;changedFiles++
  }
  if !reflect.DeepEqual(old,row){return fail("unrequested original checked source or counterpart identity change")}
  delete(oldFiles,key(row))
 }
 if len(oldFiles)!=0||changedFiles!=1{return fail("exactly one changed checked original caller file")}
 oldPlan,newPlan:=previous.receipt.ObserverOnlyExperiment,receipt.ObserverOnlyExperiment
 if oldPlan==nil||newPlan==nil||len(oldPlan.RootRows)!=len(newPlan.RootRows)||len(oldPlan.OpaqueRows)!=len(newPlan.OpaqueRows)||
 oldPlan.OriginalRootCount!=newPlan.OriginalRootCount||oldPlan.GeneratedRootCount!=newPlan.GeneratedRootCount||
 oldPlan.UnenteredRootCount!=newPlan.UnenteredRootCount||oldPlan.OpaqueNotExecutedCount!=newPlan.OpaqueNotExecutedCount||
 oldPlan.ActualConcreteInterfaceSites!=newPlan.ActualConcreteInterfaceSites||oldPlan.ActualHandOperations!=newPlan.ActualHandOperations||
 len(oldPlan.CanonicalExternalInstances)!=len(newPlan.CanonicalExternalInstances)||
 !reflect.DeepEqual(oldPlan.CanonicalActiveStockOperationOwners,newPlan.CanonicalActiveStockOperationOwners)||
 oldPlan.HandAssetsSHA!=newPlan.HandAssetsSHA||oldPlan.StartupHandAssetsSHA!=newPlan.StartupHandAssetsSHA||
 !reflect.DeepEqual(oldPlan.HandSourceObserverReplacements,newPlan.HandSourceObserverReplacements){return fail("stable selected active original startup/observer/hand closure identities")}
 for i,old:=range oldPlan.RootRows{
  row:=newPlan.RootRows[i];expected:=old.Spec
  if expected.Source.GoFile==spec.GoFile{if old.Spec.Source.GoSHA256!=spec.PriorGoSHA256||row.Spec.Source.GoSHA256!=spec.CurrentGoSHA256{return fail("exact revised original caller root file custody")};expected.Source.GoSHA256=spec.CurrentGoSHA256}
  if !reflect.DeepEqual(expected,row.Spec)||old.Status!=row.Status||len(old.GeneratedStores)!=len(row.GeneratedStores)||
  (old.GeneratedInitFrame!=0)!=(row.GeneratedInitFrame!=0){return fail("stable all original checked root dispositions and active generated actions")}
  og,ng:=[]string{},[]string{};for _,s:=range old.GeneratedStores{og=append(og,s.Global)};for _,s:=range row.GeneratedStores{ng=append(ng,s.Global)};sort.Strings(og);sort.Strings(ng)
  if !reflect.DeepEqual(og,ng){return fail("stable exact original generated initializer global identities")}
 }
 for i,old:=range oldPlan.OpaqueRows{row:=newPlan.OpaqueRows[i];if !reflect.DeepEqual(old.Spec,row.Spec)||old.Status!=row.Status{return fail("stable all original opaque owner NOT EXECUTED identities")}}
 if len(prior.StartupRust)!=len(current.StartupRust){return fail("stable actual native-order selected generated startup action count")}
 for i,old:=range prior.StartupRust{row:=current.StartupRust[i];if old.NativeIndex!=row.NativeIndex||old.Package!=row.Package||old.Kind!=row.Kind{return fail("stable original selected generated startup action order")}}
 if e:=previous.recheck();e!=nil{return e}
 if _,ok:=out[typedIROwnedArchivedObserverOnlyRegenerationPath];ok{return fail("fresh regeneration evidence path already present")}
 result:=struct{
  Schema string `json:"schema"`
  Status string `json:"status"`
  PriorPrimarySHA string `json:"trusted_prior_primary_sha256"`
  PriorOwnershipSHA string `json:"trusted_prior_ownership_sha256"`
  PriorArchivePin string `json:"prior_checked_archive_pin_sha256"`
  CurrentArchivePin string `json:"actual_current_checked_archive_pin_sha256"`
  NativeInputSHA string `json:"stable_actual_archive_native_input_sha256"`
  GoFile string `json:"revised_go_file"`
  PriorGoSHA string `json:"prior_go_sha256"`
  CurrentGoSHA string `json:"actual_revised_go_sha256"`
  Changes []typedIROwnedArchivedObserverOnlyRegenerationChange `json:"actual_changed_generated_declarations"`
  StableHandIDs []string `json:"stable_manual_declaration_ids"`
  StableHandAssets []typedIROwnedArchivedRunnableOwnedAsset `json:"stable_actual_hand_source_assets"`
  PriorSourceMap string `json:"prior_source_mapping_sha256"`
  CurrentSourceMap string `json:"current_source_mapping_sha256"`
  SourceRootCount int `json:"all_original_source_root_count"`
  ActiveRootCount int `json:"actual_selected_generated_original_root_count"`
  UnenteredRootCount int `json:"original_unentered_source_startup_not_executed_count"`
  OpaqueOwnerCount int `json:"original_opaque_startup_not_executed_count"`
  PriorDirectoryImmutable bool `json:"actual_prior_source_directory_immutable"`
  StartupAuthority bool `json:"startup_authority"`
  OriginalUnenteredStartupExecuted bool `json:"original_unentered_startup_executed"`
  UniversalStartupEquivalence bool `json:"universal_original_startup_equivalence"`
  RustRuntimeExecuted bool `json:"rust_runtime_executed"`
  ImplicitPromotion bool `json:"implicit_promotion"`
  RequiresFreshFixtureParity bool `json:"requires_actual_revised_frozen_fixture_external_parity"`
 }{Schema:"go2rust-archived-owned-observer-only-regeneration/receipt-v1",Status:"actual_caller_only_regenerated_source_preserved_hand_ownership_not_yet_observed",
 PriorPrimarySHA:previous.primarySHA,PriorOwnershipSHA:previous.ownershipSHA,PriorArchivePin:prior.ActualArchivePinSHA256,CurrentArchivePin:current.ActualArchivePinSHA256,
 NativeInputSHA:current.ActualArchiveNativeInputSHA256,GoFile:spec.GoFile,PriorGoSHA:spec.PriorGoSHA256,CurrentGoSHA:spec.CurrentGoSHA256,
 Changes:changes,StableHandIDs:handIDs,StableHandAssets:current.Assets,PriorSourceMap:prior.SourceMappingSHA256,CurrentSourceMap:current.SourceMappingSHA256,
 SourceRootCount:newPlan.OriginalRootCount,ActiveRootCount:newPlan.GeneratedRootCount,UnenteredRootCount:newPlan.UnenteredRootCount,OpaqueOwnerCount:newPlan.OpaqueNotExecutedCount,
 PriorDirectoryImmutable:true,RequiresFreshFixtureParity:true}
 encoded,e:=json.MarshalIndent(result,"","  ");if e!=nil{return e};encoded=append(encoded,'\n')
 out[typedIROwnedArchivedObserverOnlyRegenerationPath]=encoded;roles[typedIROwnedArchivedObserverOnlyRegenerationPath]=typedIROwnedArchivedObserverOnlyRegenerationRole
 current.Files=append(current.Files,typedIROwnedArchiveLibraryPhysicalFile{Path:typedIROwnedArchivedObserverOnlyRegenerationPath,Role:typedIROwnedArchivedObserverOnlyRegenerationRole,SHA256:typedIRManualDigest(encoded),Bytes:len(encoded)})
 sort.Slice(current.Files,func(i,j int)bool{return current.Files[i].Path<current.Files[j].Path})
 return previous.recheck()
}
