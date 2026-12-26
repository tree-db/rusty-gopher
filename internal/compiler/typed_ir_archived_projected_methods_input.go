package compiler

// Explicit projected method experiment over an unchanged authored
// archived observer input. The base manifest remains source custody;
// a separate checked overlay selects one original generated owner,
// one direct generated projected child, and one lower hand result
// observation. This is not caller-only regeneration or automatic
// promotion, and no original startup/execution authority is implied.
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

const typedIRArchivedProjectedMethodsSchema="go2rust-archived-owned-projected-methods-experiment/v1"
const typedIRArchivedProjectedMethodsPolicy="bounded-readonly-checked-owner-result-projections/v1"

type typedIRArchivedProjectedNominalSpec struct{
 Package string `json:"package"`
 Type string `json:"type"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 TypeSHA256 string `json:"type_sha256"`
}
type typedIRArchivedProjectedDeclarationSpec struct{
 ID string `json:"id"`
 Package string `json:"package"`
 Function string `json:"function"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 DeclarationSHA256 string `json:"declaration_sha256"`
 BodySHA256 string `json:"body_sha256"`
}
type typedIRArchivedProjectedFieldSpec struct{
 Name string `json:"name"`
 Index int `json:"index"`
}
type typedIRArchivedProjectedHandProviderSpec struct{
 Module string `json:"module"`
 Function string `json:"function"`
 ResultEnum string `json:"result_enum"`
 RustFile string `json:"rust_file"`
 RustSHA256 string `json:"rust_sha256"`
 Maximum int `json:"maximum"`
}
type typedIRArchivedProjectedMethodsSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 ObserverManifestFile string `json:"observer_manifest_file"`
 ObserverManifestSHA256 string `json:"observer_manifest_sha256"`
 PromoteParentID string `json:"promote_parent_id"`
 ConstructorID string `json:"constructor_id"`
 RetireID string `json:"retire_id"`
 ClosedErrorRoot string `json:"closed_error_root"`
 ClosedField string `json:"closed_field"`
 RetirementMutexField string `json:"retirement_mutex_field"`
 ProjectedChild typedIRArchivedProjectedNominalSpec `json:"projected_child"`
 OwnerField typedIRArchivedProjectedFieldSpec `json:"owner_field"`
 GeneratedMethod typedIRArchivedProjectedDeclarationSpec `json:"generated_method"`
 LowerMethod typedIRArchivedProjectedDeclarationSpec `json:"lower_method"`
 ResultRecord typedIRArchivedProjectedNominalSpec `json:"result_record"`
 ResultField typedIRArchivedProjectedFieldSpec `json:"result_field"`
 MissingErrorRoot typedIRArchivedCheckedSingletonErrorSpec `json:"missing_error_root"`
 Factories []typedIRArchivedProjectedDeclarationSpec `json:"factories"`
 HandProvider typedIRArchivedProjectedHandProviderSpec `json:"hand_provider"`
}
type typedIRArchivedProjectedMethodsInput struct{
 spec *typedIRArchivedProjectedMethodsSpec
 raw []byte
 root,path,observerPath string
 observer *typedIROwnedArchiveRunnableInputs
}

func typedIRArchivedProjectedMethodsDecode(raw []byte)(*typedIRArchivedProjectedMethodsSpec,error){
 fail:=func()(*typedIRArchivedProjectedMethodsSpec,error){return nil,fmt.Errorf("invalid explicit archived projected method experiment")}
 d:=json.NewDecoder(bytes.NewReader(raw));if e:=typedIRManualJSONValue(d);e!=nil{return nil,e};if _,e:=d.Token();e!=io.EOF{return fail()}
 top,e:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","observer_manifest_file","observer_manifest_sha256",
  "promote_parent_id","constructor_id","retire_id","closed_error_root","closed_field","retirement_mutex_field",
  "projected_child","owner_field","generated_method","lower_method","result_record","result_field","missing_error_root","factories","hand_provider")
 if e!=nil{return nil,e}
 nominalKeys:=[]string{"package","type","go_file","go_sha256","type_sha256"}
 declKeys:=[]string{"id","package","function","go_file","go_sha256","declaration_sha256","body_sha256"}
 for _,k:=range []string{"projected_child","result_record"}{if _,e:=typedIRDependencyCapsuleKeys(top[k],nominalKeys...);e!=nil{return nil,e}}
 for _,k:=range []string{"generated_method","lower_method"}{if _,e:=typedIRDependencyCapsuleKeys(top[k],declKeys...);e!=nil{return nil,e}}
 for _,k:=range []string{"owner_field","result_field"}{
  m,e:=typedIRDependencyCapsuleKeys(top[k],"name","index");if e!=nil{return nil,e};var index *int
  if e=json.Unmarshal(m["index"],&index);e!=nil||index==nil{return fail()}
 }
 if _,e=typedIRDependencyCapsuleKeys(top["missing_error_root"],"package","variable","go_file","go_sha256","declaration_sha256","rhs_sha256");e!=nil{return nil,e}
 if e=typedIRDependencyCapsuleArray(top["factories"],declKeys...);e!=nil{return nil,e}
 hand,e:=typedIRDependencyCapsuleKeys(top["hand_provider"],"module","function","result_enum","rust_file","rust_sha256","maximum");if e!=nil{return nil,e}
 var maximum *int;if e=json.Unmarshal(hand["maximum"],&maximum);e!=nil||maximum==nil{return fail()}
 var s typedIRArchivedProjectedMethodsSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e=d.Decode(&s);e!=nil{return nil,e}
 if s.Schema!=typedIRArchivedProjectedMethodsSchema||s.SourcePolicy!=typedIRArchivedProjectedMethodsPolicy||
 !typedIRManualRelative(s.ObserverManifestFile,".json")||filepath.Base(s.ObserverManifestFile)!=s.ObserverManifestFile||!typedIRManualCanonicalDigest(s.ObserverManifestSHA256)||
 s.PromoteParentID==""||s.ConstructorID==""||s.RetireID==""||s.PromoteParentID==s.ConstructorID||s.PromoteParentID==s.RetireID||s.ConstructorID==s.RetireID||
 s.ClosedField==s.RetirementMutexField||len(s.Factories)==0||len(s.Factories)>16{return fail()}
 ident:=func(v string)bool{return token.IsIdentifier(v)&&v!="_"}
 for _,name:=range []string{s.ClosedErrorRoot,s.ClosedField,s.RetirementMutexField,s.OwnerField.Name,s.ResultField.Name}{if !ident(name){return fail()}}
 for _,n:=range []typedIRArchivedProjectedNominalSpec{s.ProjectedChild,s.ResultRecord}{
  if !typedIRExternalPackagePath(n.Package)||!ident(n.Type)||!typedIRManualRelative(n.GoFile,".go")||!typedIRManualCanonicalDigest(n.GoSHA256)||!typedIRManualCanonicalDigest(n.TypeSHA256){return fail()}
 }
 if s.OwnerField.Index<0||s.ResultField.Index<0||s.ProjectedChild.Package==s.ResultRecord.Package&&s.ProjectedChild.Type==s.ResultRecord.Type{return fail()}
 ds:=append([]typedIRArchivedProjectedDeclarationSpec{s.GeneratedMethod,s.LowerMethod},s.Factories...)
 ids:=map[string]bool{s.PromoteParentID:true,s.ConstructorID:true,s.RetireID:true}
 for _,x:=range ds{
  if x.ID==""||ids[x.ID]||!typedIRExternalPackagePath(x.Package)||!ident(x.Function)||!typedIRManualRelative(x.GoFile,".go")||
   !typedIRManualCanonicalDigest(x.GoSHA256)||!typedIRManualCanonicalDigest(x.DeclarationSHA256)||!typedIRManualCanonicalDigest(x.BodySHA256){return fail()}
  ids[x.ID]=true
 }
 r:=s.MissingErrorRoot
 if !typedIRExternalPackagePath(r.Package)||!ident(r.Variable)||!typedIRManualRelative(r.GoFile,".go")||
 !typedIRManualCanonicalDigest(r.GoSHA256)||!typedIRManualCanonicalDigest(r.DeclarationSHA256)||!typedIRManualCanonicalDigest(r.RHSSHA256){return fail()}
 hp:=s.HandProvider
 if !typedIROwnedLifecycleRustIdent(hp.Module)||!typedIROwnedLifecycleRustIdent(hp.Function)||!typedIROwnedLifecycleRustIdent(hp.ResultEnum)||
 !typedIRManualRelative(hp.RustFile,".rs")||!typedIRManualCanonicalDigest(hp.RustSHA256)||hp.Maximum<=0||hp.Maximum>64*1024*1024||hp.Maximum!=*maximum{return fail()}
 return &s,nil
}

func typedIRArchivedProjectedMethodsCapture(root,path string,raw []byte)(*typedIRArchivedProjectedMethodsInput,error){
 fail:=func(reason string)(*typedIRArchivedProjectedMethodsInput,error){return nil,fmt.Errorf("unproved explicit projected method experiment inputs: %s",reason)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical descriptor")}
 phys,e:=filepath.EvalSymlinks(path);if e!=nil||phys!=path{return fail("canonical physical descriptor")}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){return fail("regular actual descriptor")}
 current,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(current,raw){return fail("exact physical descriptor bytes")}
 spec,e:=typedIRArchivedProjectedMethodsDecode(raw);if e!=nil{return nil,e}
 obs,op,e:=typedIROwnedArchiveLibraryReadFile(root,spec.ObserverManifestFile,spec.ObserverManifestSHA256);if e!=nil{return nil,e}
 if op==path{return fail("distinct nested original observer descriptor")}
 observer,e:=typedIROwnedArchiveRunnableCapture(root,op,obs);if e!=nil{return nil,e}
 if observer==nil||!observer.observerOnly()||observer.regenRequest!=nil||observer.combined==nil||observer.combined.library==nil{return fail("explicit original observer-only input, not caller regeneration")}
 hp:=spec.HandProvider;m:=observer.combined.library.source
 if hp.RustFile!=m.Resource.RustFile||hp.RustSHA256!=m.Resource.RustSHA256{return fail("same explicit current projected parent hand asset")}
 count:=0
 for _,a:=range m.HandAssets{if a.Module==hp.Module&&a.RustFile==hp.RustFile&&a.RustSHA256==hp.RustSHA256{count++}}
 if count!=1{return fail("unique current explicit projected provider module/source pin")}
 return &typedIRArchivedProjectedMethodsInput{spec:spec,raw:append([]byte(nil),raw...),root:root,path:path,observerPath:op,observer:observer},nil
}
func(in *typedIRArchivedProjectedMethodsInput) recheckDescriptor()error{
 if in==nil||in.spec==nil||in.observer==nil||in.path==""||in.root==""||in.observerPath!=in.observer.path{return fmt.Errorf("missing exact projected method input")}
 physical,e:=filepath.EvalSymlinks(in.path);if e!=nil||physical!=in.path{return fmt.Errorf("changed canonical projected method input")}
 raw,e:=os.ReadFile(in.path);if e!=nil||!bytes.Equal(raw,in.raw){return fmt.Errorf("changed exact projected method descriptor")}
 spec,e:=typedIRArchivedProjectedMethodsDecode(raw);if e!=nil||!reflect.DeepEqual(spec,in.spec){return fmt.Errorf("changed projected method descriptor shape")}
 obs,op,e:=typedIROwnedArchiveLibraryReadFile(in.root,in.spec.ObserverManifestFile,in.spec.ObserverManifestSHA256)
 if e!=nil||op!=in.observerPath||!bytes.Equal(obs,in.observer.raw){return fmt.Errorf("changed exact nested original observer request")}
 return nil
}

type typedIRArchivedProjectedMethodsPlan struct{
 Status string `json:"status"`
 Promoted string `json:"promoted_original_parent_declaration"`
 Generated string `json:"original_generated_projected_child_declaration"`
 Lower typedIROwnedArchiveLibraryOperation `json:"explicit_projected_lower_hand_descriptor"`
 SourceGuard *typedIRArchivedGuardedOwnerProjectionSource `json:"actual_checked_projected_owner_source"`
 NonNil *typedIRArchivedProjectedOwnerNonNilSource `json:"actual_checked_projected_owner_constructor_source"`
 ProjectedField *typedIRArchivedProjectedResultFieldSource `json:"actual_checked_local_projected_result_source"`
 GeneratedABISHA256 string `json:"actual_generated_child_signature_sha256"`
 SourceAuthority bool `json:"execution_authority"`
 Get *typedIRArchivedProjectedGetPlan `json:"additional_projected_bytes_source,omitempty"`
 input *typedIRArchivedProjectedMethodsInput
 source *IRProgram
 owner,child,record *types.Named
 promote,target,lower *typedIRDiagnosticDeclaration
 effectiveHand map[string]typedIROwnedArchiveLibraryOperation
 closedSpec,missingSpec typedIRArchivedCheckedSingletonErrorSpec
 closedSource,missingSource *typedIRArchivedCheckedSingletonErrorSource
}

func typedIRArchivedProjectedMethodsSourceFor(source *IRProgram,input *typedIRArchivedProjectedMethodsInput)(*typedIRArchivedProjectedMethodsPlan,error){
 fail:=func(reason string)(*typedIRArchivedProjectedMethodsPlan,error){return nil,fmt.Errorf("unproved exact archived projected method source overlay: %s",reason)}
 if source==nil||source.Compiler==nil||source.ownedV7==nil||!source.ownedV7.archiveSourceIntent()||
 source.ownedV7.program!=nil||source.manualPlan!=nil||source.archiveSource==nil||input==nil||input.observer==nil||
 source.ownedV7.archiveCombined!=input.observer.combined||!input.observer.observerOnly()||input.observer.regenRequest!=nil{return fail("exact explicit original source-only registry and projected observer descriptor")}
 if e:=input.recheckDescriptor();e!=nil{return nil,e}
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 library:=input.observer.combined.library;m:=library.source;s:=input.spec
 owner,e:=typedIROwnedV11CheckedNamed(source,m.Resource.Package,m.Resource.Type);if e!=nil{return nil,e}
 baseChild,e:=typedIROwnedV11CheckedNamed(source,m.Child.Package,m.Child.Type);if e!=nil{return nil,e}
 nominal:=func(spec typedIRArchivedProjectedNominalSpec)(*types.Named,error){
  n,er:=typedIROwnedV11CheckedNamed(source,spec.Package,spec.Type);if er!=nil{return nil,er}
  pin,_,er:=typedIROwnedProjectionNominal(source,n);if er!=nil{return nil,er}
  if pin.GoFile!=spec.GoFile||pin.GoSHA256!=spec.GoSHA256||pin.TypeSHA256!=spec.TypeSHA256{return nil,fmt.Errorf("different exact projected original nominal source")}
  return n,nil
 }
 child,e:=nominal(s.ProjectedChild);if e!=nil{return nil,e}
 record,e:=nominal(s.ResultRecord);if e!=nil{return nil,e}
 if child==owner||child==baseChild||record==owner||record==baseChild||record==child{return fail("distinct projected nominal source types from existing resources")}
 fieldFor:=func(n *types.Named,field typedIRArchivedProjectedFieldSpec)(*types.Var,error){
  st,ok:=n.Underlying().(*types.Struct);if !ok||field.Index<0||field.Index>=st.NumFields(){return nil,fmt.Errorf("different exact projected field index")}
  f:=st.Field(field.Index);if f.Name()!=field.Name||f.Embedded()||f.Pkg()!=n.Obj().Pkg(){return nil,fmt.Errorf("different exact projected source field")}
  return f,nil
 }
 ownerField,e:=fieldFor(owner,s.OwnerField);if e!=nil{return nil,e}
 flags,e:=fieldFor(record,s.ResultField);if e!=nil{return nil,e}
 if ownerField.Exported()||!types.Identical(ownerField.Type(),types.NewPointer(child))||!types.Identical(flags.Type(),types.Typ[types.Uint8]){return fail("actual private same-owner pointer and raw byte result field")}
 oldOp:=func(id,mode string)(typedIROwnedV11AdapterSpec,*typedIRDiagnosticDeclaration,error){
  var found *typedIROwnedV11AdapterSpec
  for j:=range m.Adapters{row:=&m.Adapters[j];if row.ID==id{if found!=nil{return typedIROwnedV11AdapterSpec{},nil,fmt.Errorf("duplicate source custody row")};found=row}}
  if found==nil||found.Mode!=mode||found.Owner!="parent"{return typedIROwnedV11AdapterSpec{},nil,fmt.Errorf("different exact selected original base declaration row")}
  return typedIROwnedV11CheckedOperation(source,owner,baseChild,*found)
 }
 promoted,pr,e:=oldOp(s.PromoteParentID,"read_scalar_error");if e!=nil{return nil,e}
 _,ctor,e:=oldOp(s.ConstructorID,"construct_owned_projected");if e!=nil{return nil,e}
 _,retire,e:=oldOp(s.RetireID,"retire_idempotent_checked");if e!=nil{return nil,e}
 if len(promoted.ByteInputs)!=1||promoted.ByteInputs[0].Parameter!=0||promoted.ByteInputs[0].Mode!="synchronous_readonly"||
 int64(promoted.ByteInputs[0].Maximum)!=int64(s.HandProvider.Maximum)||promoted.Hand==s.HandProvider.Function{return fail("same exact original parent byte budget and distinct new provider")}
 guardContract,e:=typedIROwnedLifecycleContractFor(source,owner,pr.origin,"generated_method",nil);if e!=nil{return nil,e}
 retireContract,e:=typedIROwnedLifecycleContractFor(source,owner,retire.origin,"retire_idempotent",nil);if e!=nil{return nil,e}
 exactDecl:=func(spec typedIRArchivedProjectedDeclarationSpec,n *types.Named)(*typedIRDiagnosticDeclaration,error){
  pkg:=source.Compiler.pkgs[spec.Package];if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=spec.Package{return nil,fmt.Errorf("different selected source declaration owner")}
  var fn *types.Func
  if n==nil{fn,_=pkg.Type.Scope().Lookup(spec.Function).(*types.Func)}else{
   if n.Obj().Pkg()!=pkg.Type{return nil,fmt.Errorf("different projected receiver package")}
   sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,spec.Function);if sel==nil||len(sel.Index())!=1{return nil,fmt.Errorf("different exact direct projected pointer method")}
   fn,_=sel.Obj().(*types.Func)
  }
  if fn==nil||fn.Origin()!=fn||fn.Pkg()!=pkg.Type{return nil,fmt.Errorf("different exact checked projected source function")}
  sig,_:=fn.Type().(*types.Signature);if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
   n==nil&&sig.Recv()!=nil||n!=nil&&(sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(n))){return nil,fmt.Errorf("different actual projected receiver ABI")}
  _,fid,decl,er:=typedIROwnedLifecycleSource(source,fn);if er!=nil{return nil,er}
  row,er:=typedIRDiagnosticDeclarationFor(source,fid,decl);if er!=nil{return nil,er}
  if row.origin!=fn||row.Generic||row.ID!=spec.ID||row.GoFile!=spec.GoFile||row.GoSHA256!=spec.GoSHA256||
   row.DeclarationSHA256!=spec.DeclarationSHA256||row.BodySHA256!=spec.BodySHA256{return nil,fmt.Errorf("different exact projected original source declaration pins")}
  return &row,nil
 }
 target,e:=exactDecl(s.GeneratedMethod,child);if e!=nil{return nil,e}
 lower,e:=exactDecl(s.LowerMethod,child);if e!=nil{return nil,e}
 sigFor:=func(row *typedIRDiagnosticDeclaration,result types.Type)bool{
  sig,_:=row.origin.Type().(*types.Signature)
  return sig!=nil&&sig.Params().Len()==1&&types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Typ[types.Uint8]))&&
   sig.Results().Len()==2&&types.Identical(sig.Results().At(0).Type(),result)&&types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type())
 }
 if !sigFor(target,types.Typ[types.Bool])||!sigFor(lower,record)||target.origin==lower.origin{return fail("actual checked generated bool/error and lower record/error byte signatures")}
 factories:=[]*types.Func{};for _,spec:=range s.Factories{row,er:=exactDecl(spec,nil);if er!=nil{return nil,er};factories=append(factories,row.origin)}
 canonical,e:=source.Compiler.ext.Import("errors");if e!=nil||canonical==nil{return fail("actual selected canonical errors package")}
 newFn,_:=canonical.Scope().Lookup("New").(*types.Func);if newFn==nil{return fail("actual selected canonical fresh error constructor")}
 rootFor:=func(spec typedIRArchivedCheckedSingletonErrorSpec)(*typedIRArchivedCheckedSingletonErrorSource,error){
  pkg:=source.Compiler.pkgs[spec.Package];if pkg==nil||pkg.Type==nil||pkg.Info==nil{return nil,fmt.Errorf("actual selected original singleton source package")}
  variable,_:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
  checked,er:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,variable,newFn);if er!=nil{return nil,er}
  ds,rs:=source.SpanNode(checked.declaration),source.SpanNode(checked.call)
  if ds.File==0||int(ds.File)>=len(source.Files)||rs.File!=ds.File{return nil,fmt.Errorf("actual singleton source extent")}
  file:=source.Files[ds.File]
  if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||
   ds.Start<0||ds.End<=ds.Start||ds.End>len(file.Source)||rs.Start<ds.Start||rs.End<=rs.Start||rs.End>ds.End||
   typedIRManualDigest(file.Source[ds.Start:ds.End])!=spec.DeclarationSHA256||typedIRManualDigest(file.Source[rs.Start:rs.End])!=spec.RHSSHA256{return nil,fmt.Errorf("different actual singleton source pins")}
  return checked,nil
 }
 var closedSpec typedIRArchivedCheckedSingletonErrorSpec
 for _,row:=range m.ErrorRoots{if row.Variable==s.ClosedErrorRoot{
  if closedSpec.Variable!=""{return fail("duplicate existing source closed root")}
  closedSpec=typedIRArchivedCheckedSingletonErrorSpec{Package:m.Resource.Package,Variable:row.Variable,GoFile:row.GoFile,GoSHA256:row.GoSHA256,DeclarationSHA256:row.DeclarationSHA256,RHSSHA256:row.RHSSHA256}
 }}
 if closedSpec.Variable==""{return fail("existing exact original closed source root")}
 closed,e:=rootFor(closedSpec);if e!=nil{return nil,e}
 missing,e:=rootFor(s.MissingErrorRoot);if e!=nil{return nil,e}
 if closed.variable==missing.variable{return fail("distinct original selected error roots")}
 guard,e:=typedIRArchivedGuardedOwnerProjectionSourceFor(source,guardContract,retireContract,s.ClosedField,s.RetirementMutexField,closed.variable,ctor.origin,ownerField,child,target.origin);if e!=nil{return nil,e}
 nonnil,e:=typedIRArchivedProjectedOwnerNonNilSourceFor(source,guard,factories);if e!=nil{return nil,e}
 pkg:=source.Compiler.pkgs[s.GeneratedMethod.Package]
 projected,e:=typedIRArchivedProjectedResultFieldSourceFor(pkg.Info,target.decl,lower.origin,record,flags,[]*types.Var{missing.variable});if e!=nil{return nil,e}
 digestABI:=func(row *typedIRDiagnosticDeclaration,mode string)(string,error){
  // Checked exact signature above + nominal type source and projected
  // field contract. Never hash transient compiler instance/symbol IDs.
  raw,er:=json.Marshal([]any{"go2rust-archived-projected-method-abi/v1",row.ID,mode,s.ProjectedChild.Package,s.ProjectedChild.Type,s.ProjectedChild.TypeSHA256,
   "pointer_receiver","readonly_bytes","canonical_error",s.ResultRecord.Package,s.ResultRecord.Type,s.ResultRecord.TypeSHA256,s.ResultField.Name,s.ResultField.Index,"uint8",s.HandProvider.Maximum})
  if er!=nil{return "",er};return typedIRManualDigest(raw),nil
 }
 generatedABI,e:=digestABI(target,"generated_bool_error");if e!=nil{return nil,e}
 lowerABI,e:=digestABI(lower,"projected_raw_field_error");if e!=nil{return nil,e}
 effective:=map[string]typedIROwnedArchiveLibraryOperation{}
 for id,row:=range library.byID{
  if id==pr.ID{if row.Hand!=promoted.Hand||row.ABISHA256!=promoted.ABISHA256{return fail("exact prior promoted hand ABI row")};continue}
  if id==target.ID||id==lower.ID||row.Hand==s.HandProvider.Function{return fail("distinct explicit projected provider from existing retained hand rows")}
  effective[id]=row
 }
 if len(effective)!=len(library.byID)-1{return fail("exact one promoted original parent hand source row")}
 projectedHand:=typedIROwnedArchiveLibraryOperation{Declaration:lower.ID,ABISHA256:lowerABI,Hand:s.HandProvider.Function,StateAccess:"owner_read"}
 effective[lower.ID]=projectedHand
 if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 if e:=input.recheckDescriptor();e!=nil{return nil,e}
 return &typedIRArchivedProjectedMethodsPlan{Status:"checked_actual_original_projected_methods_source_overlay_no_execution_authority",
  Promoted:pr.ID,Generated:target.ID,Lower:projectedHand,SourceGuard:guard,NonNil:nonnil,ProjectedField:projected,GeneratedABISHA256:generatedABI,
  input:input,source:source,owner:owner,child:child,record:record,promote:pr,target:target,lower:lower,effectiveHand:effective,closedSpec:closedSpec,missingSpec:s.MissingErrorRoot,closedSource:closed,missingSource:missing},nil
}

// Apply only to the one final combined actual graph. The first-entry
// graph retained under the authored base descriptor is source/custody
// comparison evidence only and carries no projected emission authority.
func typedIRArchivedApplyProjectedMethodsGraphCut(p *IRProgram,cut *typedIROwnedV11GraphObservation,out *typedIROwnedV11GraphReport,plan *typedIRArchivedProjectedMethodsPlan)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved exact final original projected method graph cut: %s",reason)}
 if p==nil||cut==nil||out==nil||plan==nil||plan.source!=p||plan.SourceAuthority||cut.program!=p||cut.entryOnly||
 cut.combinedStartup==nil||cut.combinedStartup.projected!=plan||
 plan.promote==nil||plan.target==nil||plan.lower==nil||plan.SourceGuard==nil||plan.NonNil==nil||plan.ProjectedField==nil{return fail("same explicit actual final combined source overlay")}
 // Existing authored source rows remain verified. Only the requested
 // parent changes from hand-cut to genuinely generated, and only the
 // exact checked lower becomes a proposed hand body.
 old,ok:=cut.rows[plan.promote.origin]
 if !ok||old.ID!=plan.Promoted||old.origin!=plan.promote.origin||old.decl!=plan.promote.decl||
 cut.rows[plan.target.origin].origin!=nil||cut.rows[plan.lower.origin].origin!=nil{return fail("exact one promoted original hand source and distinct new generated/lower sources")}
 retained:=[]string{};removed:=0
 for _,id:=range out.ProposedHandCut{if id==plan.Promoted{removed++;continue};if id==plan.Lower.Declaration{return fail("duplicate new lower source")};retained=append(retained,id)}
 if removed!=1{return fail("exact original promoted hand roster member")}
 for _,id:=range out.GeneratedSelected{if id==plan.Promoted||id==plan.Generated||id==plan.Lower.Declaration{return fail("distinct projected generated roster")}}
 delete(cut.rows,plan.promote.origin)
 cut.rows[plan.lower.origin]=*plan.lower
 out.ProposedHandCut=append(retained,plan.Lower.Declaration)
 out.GeneratedSelected=append(out.GeneratedSelected,plan.Promoted,plan.Generated)
 if len(cut.rows)!=len(plan.effectiveHand)||len(out.ProposedHandCut)!=len(plan.effectiveHand){return fail("exact final projected hand source roster")}
 for _,row:=range cut.rows{if op,ok:=plan.effectiveHand[row.ID];!ok||op.Declaration!=row.ID{return fail("different effective checked hand descriptor")}}
 return nil
}

func(plan *typedIRArchivedProjectedMethodsPlan)actualEffectiveHand()map[string]typedIROwnedArchiveLibraryOperation{
 if plan==nil{return nil}
 if plan.Get==nil{return plan.effectiveHand}
 if plan.Get.has!=plan||plan.Get.source!=plan.source||plan.Get.SourceAuthority{return nil}
 if plan.Get.GetAppend==nil{return plan.Get.effectiveHand}
 next:=plan.Get.GetAppend
 if next.get!=plan.Get||next.source!=plan.source||next.SourceAuthority{return nil}
 if next.PointerAppend==nil{return next.effectiveHand}
 pointer:=next.PointerAppend
 if pointer.getAppend!=next||pointer.source!=plan.source||pointer.SourceAuthority{return nil}
 return pointer.effectiveHand
}

// An additive Get projection is applied after the independently exact
// Has cut. The old Has-only graph and source manifest remain unchanged.
func typedIRArchivedApplyProjectedGetGraphCut(p *IRProgram,cut *typedIROwnedV11GraphObservation,out *typedIROwnedV11GraphReport,has *typedIRArchivedProjectedMethodsPlan)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved exact final original projected bytes method graph cut: %s",reason)}
 if p==nil||cut==nil||out==nil||has==nil||has.Get==nil||has.source!=p||cut.program!=p||cut.entryOnly||
 cut.combinedStartup==nil||cut.combinedStartup.projected!=has{return fail("same explicit actual final combined Has and Get source overlay")}
 get:=has.Get
 if get.source!=p||get.has!=has||get.SourceAuthority||get.promote==nil||get.target==nil||get.lower==nil||get.SourceGuard==nil||get.NonNil==nil||get.ChildSource==nil||get.ChildSource.SourceAuthority{return fail("actual exact additional nil-append source shape")}
 old,ok:=cut.rows[get.promote.origin]
 if !ok||old.ID!=get.Promoted||old.origin!=get.promote.origin||old.decl!=get.promote.decl||
 cut.rows[get.target.origin].origin!=nil||cut.rows[get.lower.origin].origin!=nil{return fail("exact one additional promoted source and distinct generated/lower")}
 retained:=[]string{};removed:=0
 for _,id:=range out.ProposedHandCut{if id==get.Promoted{removed++;continue};if id==get.Lower.Declaration{return fail("duplicate additional lower")};retained=append(retained,id)}
 if removed!=1{return fail("exact prior Get hand roster member")}
 for _,id:=range out.GeneratedSelected{if id==get.Promoted||id==get.Generated||id==get.Lower.Declaration{return fail("distinct additional bytes generated roster")}}
 delete(cut.rows,get.promote.origin);cut.rows[get.lower.origin]=*get.lower
 out.ProposedHandCut=append(retained,get.Lower.Declaration);out.GeneratedSelected=append(out.GeneratedSelected,get.Promoted,get.Generated)
 effective:=get.effectiveHand
 if len(effective)!=len(has.effectiveHand)||len(cut.rows)!=len(effective)||len(out.ProposedHandCut)!=len(effective){return fail("exact final two-promotion hand source roster")}
 for _,row:=range cut.rows{if op,ok:=effective[row.ID];!ok||op.Declaration!=row.ID{return fail("different effective checked hand source descriptor")}}
 return nil
}
