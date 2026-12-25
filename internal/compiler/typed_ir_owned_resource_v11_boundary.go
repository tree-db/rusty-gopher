package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
)

func (in *typedIROwnedV7Input) archiveSourceIntent()bool{
 return in!=nil&&in.archiveCut!=nil&&in.manifest.Schema==typedIROwnedV11Schema&&
 in.archiveCut.Schema==typedIROwnedV11Schema&&in.archiveCut.SourcePolicy==typedIROwnedV11SourcePolicy
}

func typedIROwnedV11PhysicalInput(root,relative,sha string)error{
 if !typedIRProjectRelative(relative){return fmt.Errorf("noncanonical explicit hand dependency path")}
 full:=filepath.Join(root,filepath.FromSlash(relative))
 if !in(root,full){return fmt.Errorf("explicit hand dependency outside manifest directory")}
 actual,err:=filepath.EvalSymlinks(full)
 if err!=nil||actual!=full{return fmt.Errorf("noncanonical physical hand dependency %s",relative)}
 info,err:=os.Lstat(actual)
 if err!=nil||!info.Mode().IsRegular(){return fmt.Errorf("nonregular physical hand dependency %s",relative)}
 raw,err:=os.ReadFile(actual)
 if err!=nil{return err}
 if typedIRManualDigest(raw)!=sha{return fmt.Errorf("changed explicit hand dependency %s",relative)}
 return nil
}

func typedIROwnedV11CheckAssets(root string,m typedIROwnedV11Manifest)error{
 for _,asset:=range m.HandAssets{
  physical,raw,err:=typedIRManualRustBytes(root,asset.RustFile)
  if err!=nil{return err}
  if physical==""||typedIRManualDigest(raw)!=asset.RustSHA256{return fmt.Errorf("changed explicit hand asset %s",asset.RustFile)}
 }
 if err:=typedIROwnedV11PhysicalInput(root,m.Cargo.ManifestFile,m.Cargo.ManifestSHA256);err!=nil{return err}
 return typedIROwnedV11PhysicalInput(root,m.Cargo.LockFile,m.Cargo.LockSHA256)
}

type typedIROwnedV11CutRefusal struct{
 Schema string `json:"schema"`
 Stage string `json:"stage"`
 Emission string `json:"emission"`
 Source *typedIROwnedV11AuthorReport `json:"source"`
 Operations []typedIROwnedV11OperationObservation `json:"operation_boundaries"`
 Startup string `json:"startup"`
}
func (r *typedIROwnedV11CutRefusal)Error()string{
 raw,err:=json.Marshal(r);if err!=nil{return "refused explicit archived resource cut before emission"}
 return string(raw)
}

// This prebind intentionally cannot admit terminals or generate a partial
// crate. It runs actual independent checked source/ABI joins and the
// available projected-constructor source proof, retaining all original
// startup roots as unresolved. Future operation-specific executable
// proofs must replace these precise refusal boundaries, not bypass them.
func (in *typedIROwnedV7Input) bindArchiveSourceCut(p *IRProgram)error{
 if !in.archiveSourceIntent()||p==nil||p.Compiler==nil||p.ownedV7!=in||in.program!=nil||in.owner!=nil||
 p.archiveSource==nil||in.modules==nil||p.manualOrdinaryResources!=nil||len(p.Files)<2{return fmt.Errorf("missing exact archived owned source registry")}
 if err:=typedIROwnedV11CheckAssets(in.root,*in.archiveCut);err!=nil{return err}
 if err:=typedIRRecheckMaintenanceModules(p.Compiler.root,in.modules);err!=nil{return fmt.Errorf("archived owned source module snapshot: %w",err)}
 if err:=p.archiveSource.verify(p);err!=nil{return fmt.Errorf("archived owned authenticated source snapshot: %w",err)}
 // Deep-copy input through the closed decoded form. Author observations
 // must not mutate the authenticated input or grant an emitter profile.
 spec,err:=typedIROwnedV11Decode(in.raw);if err!=nil{return err}
 recomputed,report:=typedIROwnedV11Author(p,spec)
 want,err:=json.Marshal(in.archiveCut);if err!=nil{return err}
 got,err:=json.Marshal(recomputed);if err!=nil{return err}
 if !bytes.Equal(want,got){report.Refusals=append(report.Refusals,"actual checked source ABI/manifest differs")}
 out:=&typedIROwnedV11CutRefusal{Schema:"go2rust-owned-archive-cut-refusal/v1",Stage:"source_prebind",Emission:"refused_before_terminal_or_ir_grant",Source:report,Operations:[]typedIROwnedV11OperationObservation{},Startup:"all checked source initializers retained; no effect ownership or execution authority assigned"}
 owner,ownerErr:=typedIROwnedV11CheckedNamed(p,spec.Resource.Package,spec.Resource.Type)
 child,childErr:=typedIROwnedV11CheckedNamed(p,spec.Child.Package,spec.Child.Type)
 for j,op:=range spec.Adapters{
  obs:=report.Operations[j]
  if obs.Status=="refused"{out.Operations=append(out.Operations,obs);continue}
  obs.Status="refused_unimplemented_executable_contract"
  switch op.Mode{
  case "construct_owned_projected":
   obs.Detail="actual projected-constructor source proof does not yet authorize original fresh-owner callback/cleanup effects or actual projected IR"
   if ownerErr==nil&&obs.Source!=nil{
    if _,e:=typedIROwnedProjectionSourceFence(p,owner,obs.Source.origin,op.ProjectedFields);e!=nil{obs.Detail="existing projection source/snapshot theorem at prebind: "+e.Error()+"; "+obs.Detail}
   }
  case "read_owned_observed":obs.Detail="actual observer-bounded byte result ownership and synchronous argument IR proof required"
  case "read_scalar_error":obs.Detail="actual checked atomic lifecycle/error and synchronous argument IR proof required"
  case "derive_interface":obs.Detail="actual cross-package concrete alternatives, regular-root runtime guard and retained bound lineage/IR proof required"
  case "retire_idempotent_checked":obs.Detail="actual original atomic/lock/cleanup lifecycle contract required"
  case "retire_checked":obs.Detail="actual original selected cursor retirement/effect contract required"
  case "observe_scalar","operate_void","observe_error":obs.Detail="actual selected derived dynamic/reached dispatch and lifecycle contract required"
  case "read_view_single":obs.Detail="actual transient single-result observer lifetime/IR proof required"
  case "generated_method":obs.Detail="actual generated original delegate or growing Copy consumer/heap contract required"
  default:obs.Detail="unsupported explicit operation mode"
  }
  // Exercise the existing executable-profile source theorems on the
  // genuine original declarations where their checked signature fits.
  // A successful narrow theorem is not a later-stage executable grant;
  // a failure is the actual measured source boundary, not a guessed
  // package-shaped refusal.
  if ownerErr==nil&&childErr==nil&&obs.Source!=nil&&op.Mode!="construct_owned_projected"{
   n:=owner;if op.Owner=="child"{n=child}
   oldMode:=""
   switch op.Mode{
   case "read_owned_observed","read_scalar_error":oldMode="read_owned"
   case "derive_interface":oldMode="derive_owned_interface"
   case "retire_idempotent_checked","retire_checked":oldMode="retire_idempotent"
   case "observe_scalar","operate_void","observe_error","generated_method":oldMode=op.Mode
   }
   if oldMode!=""{
    derived:=child;if oldMode!="derive_owned_interface"{derived=nil}
    c,e:=typedIROwnedLifecycleContractFor(p,n,obs.Source.origin,oldMode,derived)
    if e==nil{
     switch op.Mode{
     case "read_owned_observed":e=typedIROwnedLifecycleFreshByteReturns(p,c)
     case "read_scalar_error":_,e=typedIROwnedLifecycleGuardFor(p,c,nil,nil)
     case "derive_interface":e=typedIROwnedLifecycleDirectFreshReturns(p,c)
     case "retire_idempotent_checked","retire_checked":
      g,guardErr:=typedIROwnedLifecycleGuardFor(p,c,nil,nil)
      if guardErr!=nil{e=guardErr}else{e=typedIROwnedLifecycleDirectBoolRetire(p,g)}
     }
    }
    if e!=nil{obs.Detail=e.Error()+"; "+obs.Detail}
   }
  }
  out.Operations=append(out.Operations,obs)
 }
 return out
}
