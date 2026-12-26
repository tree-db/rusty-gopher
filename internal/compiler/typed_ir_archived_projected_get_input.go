package compiler

// Explicit additive projected bytes experiment over the same current
// original Has descriptor and physical hand assets. This is a fresh
// source/ABI transaction, not automatic promotion or previous-output
// regeneration. Both original methods must later be proved on the
// same combined actual registry. Only a nil-destination lower append
// is requested; arbitrary append/body equivalence is not granted.
import(
 "bytes"
 "encoding/json"
 "fmt"
 "go/token"
 "go/types"
 "io"
 "os"
 "path/filepath"
 "reflect"
)

const typedIRArchivedProjectedGetSchema="go2rust-archived-owned-projected-methods-get-experiment/v1"
const typedIRArchivedProjectedGetPolicy="bounded-readonly-checked-owner-bytes-nil-append/v1"
const typedIRArchivedProjectedGetCapacityPolicy="checked-stock-default-nil-byte-spread-capacity/v1"
type typedIRArchivedProjectedGetSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 HasManifestFile string `json:"has_manifest_file"`
 HasManifestSHA256 string `json:"has_manifest_sha256"`
 PromoteParentID string `json:"promote_parent_id"`
 GeneratedMethod typedIRArchivedProjectedDeclarationSpec `json:"generated_method"`
 LowerMethod typedIRArchivedProjectedDeclarationSpec `json:"lower_method"`
 HandProvider typedIRArchivedProjectedHandProviderSpec `json:"hand_provider"`
 ValueMaximum int `json:"value_maximum"`
 CapacityPolicy string `json:"capacity_policy"`
 CapacitySource typedIRArchivedNilAppendCapacitySpec `json:"capacity_source"`
}
type typedIRArchivedProjectedGetInput struct{
 spec *typedIRArchivedProjectedGetSpec
 raw []byte
 root,path,hasPath string
 has *typedIRArchivedProjectedMethodsInput
}
func typedIRArchivedProjectedGetDecode(raw []byte)(*typedIRArchivedProjectedGetSpec,error){
 fail:=func()(*typedIRArchivedProjectedGetSpec,error){return nil,fmt.Errorf("invalid explicit projected bytes nil-append experiment")}
 d:=json.NewDecoder(bytes.NewReader(raw));if e:=typedIRManualJSONValue(d);e!=nil{return nil,e};if _,e:=d.Token();e!=io.EOF{return fail()}
 top,e:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","has_manifest_file","has_manifest_sha256","promote_parent_id","generated_method","lower_method","hand_provider","value_maximum","capacity_policy","capacity_source")
 if e!=nil{return nil,e}
 declKeys:=[]string{"id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"}
 for _,k:=range []string{"generated_method","lower_method"}{if _,e:=typedIRDependencyCapsuleKeys(top[k],declKeys...);e!=nil{return nil,e}}
 hand,e:=typedIRDependencyCapsuleKeys(top["hand_provider"],"module","function","result_enum","rust_file","rust_sha256","maximum");if e!=nil{return nil,e}
 capacity,e:=typedIRArchivedNilAppendCapacitySpecDecode(top["capacity_source"]);if e!=nil{return nil,e}
 var maximum,valueMaximum *int
 if e=json.Unmarshal(hand["maximum"],&maximum);e!=nil||maximum==nil{return fail()}
 if e=json.Unmarshal(top["value_maximum"],&valueMaximum);e!=nil||valueMaximum==nil{return fail()}
 var s typedIRArchivedProjectedGetSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e=d.Decode(&s);e!=nil{return nil,e}
 if s.Schema!=typedIRArchivedProjectedGetSchema||s.SourcePolicy!=typedIRArchivedProjectedGetPolicy||s.CapacityPolicy!=typedIRArchivedProjectedGetCapacityPolicy||
 !typedIRManualRelative(s.HasManifestFile,".json")||filepath.Base(s.HasManifestFile)!=s.HasManifestFile||!typedIRManualCanonicalDigest(s.HasManifestSHA256)||
 s.PromoteParentID==""||s.ValueMaximum<=0||s.ValueMaximum>64*1024*1024||s.ValueMaximum!=*valueMaximum||capacity==nil||!reflect.DeepEqual(*capacity,s.CapacitySource){return fail()}
 ids:=map[string]bool{s.PromoteParentID:true}
 for _,v:=range []typedIRArchivedProjectedDeclarationSpec{s.GeneratedMethod,s.LowerMethod}{
  if v.ID==""||ids[v.ID]||!typedIRExternalPackagePath(v.Package)||!token.IsIdentifier(v.Function)||v.Function=="_"||
   !typedIRManualRelative(v.GoFile,".go")||!typedIRManualCanonicalDigest(v.GoSHA256)||!typedIRManualCanonicalDigest(v.DeclarationSHA256)||!typedIRManualCanonicalDigest(v.BodySHA256){return fail()};ids[v.ID]=true
 }
 hp:=s.HandProvider
 if !typedIROwnedLifecycleRustIdent(hp.Module)||!typedIROwnedLifecycleRustIdent(hp.Function)||!typedIROwnedLifecycleRustIdent(hp.ResultEnum)||
 !typedIRManualRelative(hp.RustFile,".rs")||!typedIRManualCanonicalDigest(hp.RustSHA256)||hp.Maximum<=0||hp.Maximum>64*1024*1024||hp.Maximum!=*maximum{return fail()}
 return &s,nil
}
func typedIRArchivedProjectedGetCapture(root,path string,raw []byte)(*typedIRArchivedProjectedGetInput,error){
 fail:=func(reason string)(*typedIRArchivedProjectedGetInput,error){return nil,fmt.Errorf("unproved explicit projected bytes experiment inputs: %s",reason)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical descriptor")}
 phys,e:=filepath.EvalSymlinks(path);if e!=nil||phys!=path{return fail("canonical physical descriptor")}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){return fail("regular actual descriptor")}
 current,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(current,raw){return fail("exact physical descriptor bytes")}
 spec,e:=typedIRArchivedProjectedGetDecode(raw);if e!=nil{return nil,e}
 hraw,hpath,e:=typedIROwnedArchiveLibraryReadFile(root,spec.HasManifestFile,spec.HasManifestSHA256);if e!=nil{return nil,e}
 if hpath==path{return fail("distinct actual Has projection descriptor")}
 has,e:=typedIRArchivedProjectedMethodsCapture(root,hpath,hraw);if e!=nil{return nil,e}
 if has==nil||has.observer==nil||has.observer.regenRequest!=nil||has.spec==nil||has.observer.combined==nil||has.observer.combined.library==nil{return fail("exact current Has projection base only")}
 hp,old:=spec.HandProvider,has.spec.HandProvider
 if hp.Module!=old.Module||hp.RustFile!=old.RustFile||hp.RustSHA256!=old.RustSHA256||hp.Function==old.Function||hp.ResultEnum==old.ResultEnum||
 spec.PromoteParentID==has.spec.PromoteParentID||spec.PromoteParentID==has.spec.ConstructorID||spec.PromoteParentID==has.spec.RetireID||
 spec.GeneratedMethod.ID==has.spec.GeneratedMethod.ID||spec.GeneratedMethod.ID==has.spec.LowerMethod.ID||
 spec.LowerMethod.ID==has.spec.GeneratedMethod.ID||spec.LowerMethod.ID==has.spec.LowerMethod.ID{return fail("distinct explicit bytes projection over same checked current hand asset")}
 return &typedIRArchivedProjectedGetInput{spec:spec,raw:append([]byte(nil),raw...),root:root,path:path,hasPath:hpath,has:has},nil
}
func(in *typedIRArchivedProjectedGetInput)recheckDescriptor()error{
 if in==nil||in.spec==nil||in.has==nil||in.path==""||in.root==""||in.hasPath!=in.has.path{return fmt.Errorf("missing actual projected bytes experiment input")}
 physical,e:=filepath.EvalSymlinks(in.path);if e!=nil||physical!=in.path{return fmt.Errorf("changed canonical projected bytes experiment input")}
 raw,e:=os.ReadFile(in.path);if e!=nil||!bytes.Equal(raw,in.raw){return fmt.Errorf("changed exact projected bytes descriptor")}
 spec,e:=typedIRArchivedProjectedGetDecode(raw);if e!=nil||!reflect.DeepEqual(in.spec,spec){return fmt.Errorf("changed projected bytes descriptor shape")}
 hraw,hpath,e:=typedIROwnedArchiveLibraryReadFile(in.root,in.spec.HasManifestFile,in.spec.HasManifestSHA256)
 if e!=nil||hpath!=in.hasPath||!bytes.Equal(hraw,in.has.raw){return fmt.Errorf("changed exact nested Has projection descriptor")}
 return in.has.recheckDescriptor()
}
type typedIRArchivedProjectedGetPlan struct{
 Status string `json:"status"`
 Promoted string `json:"promoted_original_parent_declaration"`
 Generated string `json:"original_generated_projected_child_declaration"`
 Lower typedIROwnedArchiveLibraryOperation `json:"explicit_nil_only_lower_hand_descriptor"`
 SourceGuard *typedIRArchivedGuardedOwnerProjectionSource `json:"actual_checked_projected_bytes_owner_source"`
 NonNil *typedIRArchivedProjectedOwnerNonNilSource `json:"actual_checked_projected_owner_constructor_source"`
 ChildSource *typedIRArchivedNilAppendGetSource `json:"actual_checked_projected_nil_append_get_source"`
 LowerCapacity *typedIRArchivedNilAppendLowerCapacitySource `json:"actual_checked_original_nil_append_capacity_source"`
 GeneratedABISHA256 string `json:"actual_generated_bytes_child_signature_sha256"`
 ValueMaximum int `json:"explicit_value_maximum"`
 CapacityPolicy string `json:"requested_actual_lower_capacity_policy"`
 SourceAuthority bool `json:"execution_authority"`
 input *typedIRArchivedProjectedGetInput
 source *IRProgram
 has *typedIRArchivedProjectedMethodsPlan
 promote,target,lower *typedIRDiagnosticDeclaration
 GetAppend *typedIRArchivedProjectedGetAppendPlan `json:"additional_generated_get_append_source,omitempty"`
 effectiveHand map[string]typedIROwnedArchiveLibraryOperation
}
func typedIRArchivedProjectedGetSourceFor(source *IRProgram,has *typedIRArchivedProjectedMethodsPlan,input *typedIRArchivedProjectedGetInput)(*typedIRArchivedProjectedGetPlan,error){
 fail:=func(reason string)(*typedIRArchivedProjectedGetPlan,error){return nil,fmt.Errorf("unproved exact archived projected bytes overlay: %s",reason)}
 if source==nil||source.Compiler==nil||source.ownedV7==nil||!source.ownedV7.archiveSourceIntent()||source.ownedV7.program!=nil||
 source.archiveSource==nil||source.manualPlan!=nil||has==nil||has.source!=source||has.SourceAuthority||has.input==nil||has.SourceGuard==nil||has.NonNil==nil||
 has.closedSource==nil||has.missingSource==nil||has.owner==nil||has.child==nil||has.SourceGuard.shape==nil||
 input==nil||input.has!=has.input||input.spec==nil||input.has.observer==nil||source.ownedV7.archiveCombined!=input.has.observer.combined{return fail("exact current checked Has source transaction")}
 if e:=input.recheckDescriptor();e!=nil{return nil,e}
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 m:=input.has.observer.combined.library.source;s:=input.spec
 baseChild,e:=typedIROwnedV11CheckedNamed(source,m.Child.Package,m.Child.Type);if e!=nil{return nil,e}
 var old *typedIROwnedV11AdapterSpec
 for j:=range m.Adapters{row:=&m.Adapters[j];if row.ID==s.PromoteParentID{if old!=nil{return fail("unique actual prior bytes operation")};old=row}}
 if old==nil||old.Owner!="parent"||old.Mode!="read_owned_observed"||old.ResultPolicy!="observer_owned_bytes"||
 len(old.ByteInputs)!=1||old.ByteInputs[0].Parameter!=0||old.ByteInputs[0].Mode!="synchronous_readonly"||
 int64(old.ByteInputs[0].Maximum)!=int64(s.HandProvider.Maximum){return fail("same actual prior selected owned bytes operation and explicit key budget")}
 promoted,pr,e:=typedIROwnedV11CheckedOperation(source,has.owner,baseChild,*old);if e!=nil{return nil,e}
 if pr==nil||pr.origin==nil||promoted.ID!=old.ID||promoted.ABISHA256!=old.ABISHA256||pr.origin==has.promote.origin{return fail("distinct prior checked source bytes operation")}
 _,target,e:=typedIRArchivedNilAppendExactDecl(source,s.GeneratedMethod,has.child);if e!=nil{return nil,e}
 _,lower,e:=typedIRArchivedNilAppendExactDecl(source,s.LowerMethod,has.child);if e!=nil{return nil,e}
 if target.origin==has.target.origin||target.origin==has.lower.origin||lower.origin==has.target.origin||lower.origin==has.lower.origin||target.origin==lower.origin{return fail("actual distinct Has and bytes projected method identities")}
 pkg:=source.Compiler.pkgs[s.GeneratedMethod.Package]
 childSource,e:=typedIRArchivedNilAppendGetSourceFor(pkg.Info,target.decl,target.origin,lower.origin);if e!=nil{return nil,e}
 if childSource==nil||childSource.SourceAuthority||!childSource.NilDestination{return fail("actual distinct checked nil-destination child source proof")}
 contract,e:=typedIROwnedLifecycleContractFor(source,has.owner,pr.origin,"generated_method",nil);if e!=nil{return nil,e}
 canonical,e:=source.Compiler.ext.Import("errors");if e!=nil{return nil,e}
 if canonical==nil{return fail("actual canonical error source package")}
 is,_:=canonical.Scope().Lookup("Is").(*types.Func);if is==nil{return fail("actual canonical errors.Is source object")}
 guard,e:=typedIRArchivedGuardedOwnerBytesProjectionSourceFor(source,contract,has.SourceGuard.retireContract,has.input.spec.ClosedField,has.input.spec.RetirementMutexField,
  has.closedSource.variable,has.SourceGuard.constructor,has.SourceGuard.shape.field,has.child,target.origin,has.missingSource.variable,is,false)
 if e!=nil{return nil,e}
 factories:=[]*types.Func{};for _,row:=range has.NonNil.Factories{if row.origin==nil||row.program!=source{return fail("exact existing checked factory source identity")};factories=append(factories,row.origin)}
 nonnil,e:=typedIRArchivedProjectedOwnerNonNilSourceFor(source,guard,factories);if e!=nil{return nil,e}
 capacity,e:=typedIRArchivedNilAppendCapacityFor(source,childSource,guard,nonnil,has.missingSource.variable,&s.CapacitySource,s.ValueMaximum);if e!=nil{return nil,e}
 if capacity==nil||capacity.SourceAuthority||capacity.Capacity==nil||capacity.Capacity.CapacityAuthority||capacity.Capacity.Maximum!=s.ValueMaximum{return fail("actual checked original nil-only lower source and pinned capacity profile")}
 hp:=s.HandProvider
 digestABI:=func(row *typedIRDiagnosticDeclaration,mode string)(string,error){
  raw,e:=json.Marshal([]any{"go2rust-archived-projected-nil-append-method-abi/v1",row.ID,mode,has.input.spec.ProjectedChild.Package,has.input.spec.ProjectedChild.Type,has.input.spec.ProjectedChild.TypeSHA256,
   "pointer_receiver","readonly_bytes","owned_bytes","canonical_error","literal_nil_destination",hp.Maximum,s.ValueMaximum,s.CapacityPolicy})
  if e!=nil{return "",e};return typedIRManualDigest(raw),nil
 }
 generatedABI,e:=digestABI(target,"generated_bytes_error");if e!=nil{return nil,e}
 lowerABI,e:=digestABI(lower,"nil_only_raw_bytes_error");if e!=nil{return nil,e}
 effective:=map[string]typedIROwnedArchiveLibraryOperation{}
 for id,row:=range has.effectiveHand{
  if id==pr.ID{if row.Hand!=promoted.Hand||row.ABISHA256!=promoted.ABISHA256{return fail("actual prior promoted Get hand ABI row")};continue}
  if id==target.ID||id==lower.ID||row.Hand==hp.Function{return fail("distinct new nil-only hand provider and method identities")}
  effective[id]=row
 }
 if len(effective)!=len(has.effectiveHand)-1{return fail("exact one additional projected parent promotion")}
 lowerHand:=typedIROwnedArchiveLibraryOperation{Declaration:lower.ID,ABISHA256:lowerABI,Hand:hp.Function,StateAccess:"owner_read"}
 effective[lower.ID]=lowerHand
 if e:=input.recheckDescriptor();e!=nil{return nil,e}
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 return &typedIRArchivedProjectedGetPlan{Status:"checked_actual_original_projected_bytes_source_overlay_no_execution_authority",Promoted:pr.ID,Generated:target.ID,
 Lower:lowerHand,SourceGuard:guard,NonNil:nonnil,ChildSource:childSource,LowerCapacity:capacity,GeneratedABISHA256:generatedABI,ValueMaximum:s.ValueMaximum,CapacityPolicy:s.CapacityPolicy,
 input:input,source:source,has:has,promote:pr,target:target,lower:lower,effectiveHand:effective},nil
}
