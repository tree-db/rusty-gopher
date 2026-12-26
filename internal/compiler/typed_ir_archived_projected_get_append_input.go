package compiler

// Explicit source-only successor experiment over the qualified Get
// projection. The previous nil-only hand GetAppend descriptor is
// custody, not active execution authority. The same exact checked
// original GetAppend body is requested for generation; two further
// source-bound raw lower operations and the exact disabled stats helper
// must subsequently rejoin one actual final source/IR graph.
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

const typedIRArchivedProjectedGetAppendSchema="go2rust-archived-owned-projected-methods-get-append-experiment/v1"
const typedIRArchivedProjectedGetAppendPolicy="bounded-readonly-checked-owner-generated-nil-only-append/v1"

type typedIRArchivedProjectedGetAppendHandSpec struct{
 Module string `json:"module"`
 LookupFunction string `json:"lookup_function"`
 LookupEnum string `json:"lookup_enum"`
 PointerFunction string `json:"pointer_function"`
 RawPointerType string `json:"raw_pointer_type"`
 WitnessType string `json:"witness_type"`
 RustFile string `json:"rust_file"`
 RustSHA256 string `json:"rust_sha256"`
 Maximum int `json:"maximum"`
}
type typedIRArchivedProjectedGetAppendSpec struct{
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 GetManifestFile string `json:"get_manifest_file"`
 GetManifestSHA256 string `json:"get_manifest_sha256"`
 PromoteLowerID string `json:"promote_lower_id"`
 LookupID string `json:"lookup_id"`
 PointerID string `json:"pointer_id"`
 StatsID string `json:"stats_id"`
 ValuePtr typedIRArchivedProjectedNominalSpec `json:"value_ptr"`
 EntryRevision typedIRArchivedProjectedNominalSpec `json:"entry_revision"`
 HandProvider typedIRArchivedProjectedGetAppendHandSpec `json:"hand_provider"`
 ValueMaximum int `json:"value_maximum"`
}
type typedIRArchivedProjectedGetAppendInput struct{
 spec *typedIRArchivedProjectedGetAppendSpec
 raw []byte
 root,path,getPath string
 get *typedIRArchivedProjectedGetInput
}
func typedIRArchivedProjectedGetAppendDecode(raw []byte)(*typedIRArchivedProjectedGetAppendSpec,error){
 fail:=func()(*typedIRArchivedProjectedGetAppendSpec,error){return nil,fmt.Errorf("invalid explicit projected generated GetAppend experiment")}
 d:=json.NewDecoder(bytes.NewReader(raw));if err:=typedIRManualJSONValue(d);err!=nil{return nil,err};if _,err:=d.Token();err!=io.EOF{return fail()}
 top,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","get_manifest_file","get_manifest_sha256","promote_lower_id","lookup_id","pointer_id","stats_id","value_ptr","entry_revision","hand_provider","value_maximum")
 if err!=nil{return nil,err}
 for _,key:=range []string{"value_ptr","entry_revision"}{if _,err:=typedIRDependencyCapsuleKeys(top[key],"package","type","go_file","go_sha256","type_sha256");err!=nil{return nil,err}}
 hand,err:=typedIRDependencyCapsuleKeys(top["hand_provider"],"module","lookup_function","lookup_enum","pointer_function","raw_pointer_type","witness_type","rust_file","rust_sha256","maximum")
 if err!=nil{return nil,err}
 var keyMaximum,valueMaximum *int
 if err=json.Unmarshal(hand["maximum"],&keyMaximum);err!=nil||keyMaximum==nil{return fail()}
 if err=json.Unmarshal(top["value_maximum"],&valueMaximum);err!=nil||valueMaximum==nil{return fail()}
 var s typedIRArchivedProjectedGetAppendSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err=d.Decode(&s);err!=nil{return nil,err}
 if s.Schema!=typedIRArchivedProjectedGetAppendSchema||s.SourcePolicy!=typedIRArchivedProjectedGetAppendPolicy||
 !typedIRManualRelative(s.GetManifestFile,".json")||filepath.Base(s.GetManifestFile)!=s.GetManifestFile||!typedIRManualCanonicalDigest(s.GetManifestSHA256)||
 s.ValueMaximum<=0||s.ValueMaximum>64*1024*1024||s.ValueMaximum!=*valueMaximum{return fail()}
 ids:=map[string]bool{}
 for _,id:=range []string{s.PromoteLowerID,s.LookupID,s.PointerID,s.StatsID}{if id==""||ids[id]{return fail()};ids[id]=true}
 n:=map[string]bool{}
 for _,nominal:=range []typedIRArchivedProjectedNominalSpec{s.ValuePtr,s.EntryRevision}{
  if !typedIRExternalPackagePath(nominal.Package)||!token.IsIdentifier(nominal.Type)||nominal.Type=="_"||!typedIRManualRelative(nominal.GoFile,".go")||
   !typedIRManualCanonicalDigest(nominal.GoSHA256)||!typedIRManualCanonicalDigest(nominal.TypeSHA256)||n[nominal.Package+"#"+nominal.Type]{return fail()}
  n[nominal.Package+"#"+nominal.Type]=true
 }
 hp:=s.HandProvider
 for _,id:=range []string{hp.Module,hp.LookupFunction,hp.LookupEnum,hp.PointerFunction,hp.RawPointerType,hp.WitnessType}{if !typedIROwnedLifecycleRustIdent(id){return fail()}}
 if hp.LookupFunction==hp.PointerFunction||hp.LookupEnum==hp.RawPointerType||hp.LookupEnum==hp.WitnessType||hp.RawPointerType==hp.WitnessType||
 !typedIRManualRelative(hp.RustFile,".rs")||!typedIRManualCanonicalDigest(hp.RustSHA256)||hp.Maximum<=0||hp.Maximum>64*1024*1024||hp.Maximum!=*keyMaximum{return fail()}
 return &s,nil
}
func typedIRArchivedProjectedGetAppendCapture(root,path string,raw []byte)(*typedIRArchivedProjectedGetAppendInput,error){
 fail:=func(reason string)(*typedIRArchivedProjectedGetAppendInput,error){return nil,fmt.Errorf("unproved explicit projected GetAppend experiment input: %s",reason)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical descriptor")}
 physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fail("canonical physical descriptor")}
 st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular(){return fail("regular actual descriptor")}
 current,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(current,raw){return fail("exact physical descriptor bytes")}
 spec,err:=typedIRArchivedProjectedGetAppendDecode(raw);if err!=nil{return nil,err}
 priorRaw,priorPath,err:=typedIROwnedArchiveLibraryReadFile(root,spec.GetManifestFile,spec.GetManifestSHA256);if err!=nil{return nil,err}
 if priorPath==path{return fail("distinct exact nested Get descriptor")}
 prior,err:=typedIRArchivedProjectedGetCapture(root,priorPath,priorRaw);if err!=nil{return nil,err}
 if prior==nil||prior.spec==nil||prior.has==nil||prior.has.spec==nil||prior.has.observer==nil||prior.has.observer.regenRequest!=nil{return fail("same exact nested Get source-only request")}
 hp,old,has:=spec.HandProvider,prior.spec.HandProvider,prior.has.spec.HandProvider
 if hp.Module!=old.Module||hp.RustFile!=old.RustFile||hp.RustSHA256!=old.RustSHA256||hp.Maximum!=old.Maximum||
 spec.ValueMaximum!=prior.spec.ValueMaximum||spec.PromoteLowerID!=prior.spec.LowerMethod.ID||
 spec.LookupID!=prior.spec.CapacitySource.Lookup.ID||spec.PointerID!=prior.spec.CapacitySource.PointerAppend.ID||spec.StatsID!=prior.spec.CapacitySource.StatsInline.ID||
 hp.LookupFunction==old.Function||hp.PointerFunction==old.Function||hp.LookupFunction==has.Function||hp.PointerFunction==has.Function||hp.LookupEnum==old.ResultEnum||hp.LookupEnum==has.ResultEnum{
  return fail("same exact current source and physical hand asset, distinct selected raw operations")
 }
 return &typedIRArchivedProjectedGetAppendInput{spec:spec,raw:append([]byte(nil),raw...),root:root,path:path,getPath:priorPath,get:prior},nil
}
func(in *typedIRArchivedProjectedGetAppendInput) recheckDescriptor()error{
 if in==nil||in.spec==nil||in.get==nil||in.path==""||in.root==""||in.getPath!=in.get.path{return fmt.Errorf("missing actual explicit GetAppend descriptor")}
 physical,err:=filepath.EvalSymlinks(in.path);if err!=nil||physical!=in.path{return fmt.Errorf("different actual physical GetAppend descriptor")}
 st,err:=os.Lstat(in.path);if err!=nil||!st.Mode().IsRegular(){return fmt.Errorf("different actual regular GetAppend descriptor")}
 current,err:=os.ReadFile(in.path);if err!=nil||!bytes.Equal(current,in.raw){return fmt.Errorf("different actual GetAppend descriptor bytes")}
 fresh,err:=typedIRArchivedProjectedGetAppendDecode(current);if err!=nil{return err}
 if !reflect.DeepEqual(fresh,in.spec)||typedIRManualDigest(in.get.raw)!=in.spec.GetManifestSHA256{return fmt.Errorf("different actual closed GetAppend request")}
 return in.get.recheckDescriptor()
}

type typedIRArchivedProjectedGetAppendPlan struct{
 Status string `json:"status"`
 Generated string `json:"original_generated_get_append_declaration"`
 PriorLower typedIROwnedArchiveLibraryOperation `json:"prior_nil_only_lower_custody"`
 Lookup typedIROwnedArchiveLibraryOperation `json:"explicit_six_result_lookup_hand_descriptor"`
 Pointer typedIROwnedArchiveLibraryOperation `json:"explicit_selected_pointer_hand_descriptor"`
 Stats string `json:"original_generated_disabled_stats_declaration"`
 ValuePtr typedIRArchivedProjectedNominalSpec `json:"actual_checked_value_ptr_nominal"`
 EntryRevision typedIRArchivedProjectedNominalSpec `json:"actual_checked_entry_revision_nominal"`
 GeneratedABISHA256 string `json:"actual_generated_get_append_signature_sha256"`
 ValueMaximum int `json:"explicit_value_maximum"`
 SourceAuthority bool `json:"source_authority"`
 PointerAppend *typedIRArchivedProjectedPointerAppendPlan `json:"additional_generated_pointer_append_source,omitempty"`
 input *typedIRArchivedProjectedGetAppendInput
 source *IRProgram
 get *typedIRArchivedProjectedGetPlan
 generated,lookup,pointer,stats *typedIRDiagnosticDeclaration
 record,revision *types.Named
 statsGuard *types.Const
 effectiveHand map[string]typedIROwnedArchiveLibraryOperation
}
func typedIRArchivedProjectedGetAppendSourceFor(source *IRProgram,get *typedIRArchivedProjectedGetPlan,input *typedIRArchivedProjectedGetAppendInput)(*typedIRArchivedProjectedGetAppendPlan,error){
 fail:=func(reason string)(*typedIRArchivedProjectedGetAppendPlan,error){return nil,fmt.Errorf("unproved actual original generated GetAppend source overlay: %s",reason)}
 if source==nil||source.ownedV7==nil||source.archiveSource==nil||source.manualPlan!=nil||get==nil||get.source!=source||get.SourceAuthority||get.input==nil||
 get.has==nil||get.lower==nil||get.LowerCapacity==nil||get.LowerCapacity.source!=source||get.LowerCapacity.SourceAuthority||
 input==nil||input.spec==nil||input.get!=get.input||len(get.effectiveHand)==0{return fail("same exact current checked Get source and capacity base")}
 if err:=input.recheckDescriptor();err!=nil{return nil,err}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 s,cap:=input.spec,get.LowerCapacity
 generated,lookup,pointer,stats:=get.lower,&cap.Lookup,&cap.PointerAppend,&cap.StatsInline
 if generated.ID!=s.PromoteLowerID||generated.ID!=cap.Lower.ID||generated.origin!=cap.Lower.origin||get.Lower.Declaration!=generated.ID||
 lookup.ID!=s.LookupID||pointer.ID!=s.PointerID||stats.ID!=s.StatsID||lookup.origin==nil||pointer.origin==nil||stats.origin==nil||
 generated.origin==nil||s.ValueMaximum!=get.ValueMaximum||cap.Capacity==nil||cap.Capacity.Maximum!=s.ValueMaximum{return fail("same exact original checked append and lower source roles")}
 nominal:=func(spec typedIRArchivedProjectedNominalSpec)(*types.Named,error){
  n,err:=typedIROwnedV11CheckedNamed(source,spec.Package,spec.Type);if err!=nil{return nil,err}
  pin,_,err:=typedIROwnedProjectionNominal(source,n);if err!=nil{return nil,err}
  if pin.GoFile!=spec.GoFile||pin.GoSHA256!=spec.GoSHA256||pin.TypeSHA256!=spec.TypeSHA256{return nil,fmt.Errorf("different exact original nominal source")}
  return n,nil
 }
 record,err:=nominal(s.ValuePtr);if err!=nil{return nil,err}
 ls,ok:=lookup.origin.Type().(*types.Signature);ps,ok2:=pointer.origin.Type().(*types.Signature)
 if !ok||!ok2||ls.Results().Len()!=6||ps.Params().Len()!=3||ls.Results().At(1).Type()!=record||ps.Params().At(1).Type()!=record{return fail("same actual original selected lower tuple and forwarded record identities")}
 // Unlike the checked resource record above, the revision is a named
 // scalar. Bind it from the exact selected original tuple result rather
 // than widening the existing struct-only checked resource lookup.
 revision,ok:=ls.Results().At(3).Type().(*types.Named)
 if !ok||revision.Obj()==nil||revision.Obj().IsAlias()||revision.Obj().Pkg()==nil||revision.Obj().Pkg().Path()!=s.EntryRevision.Package||
 revision.Obj().Name()!=s.EntryRevision.Type||revision.Obj().Pkg().Scope().Lookup(s.EntryRevision.Type)!=revision.Obj()||
 revision.Obj().Type()!=revision||!types.Identical(revision.Underlying(),types.Typ[types.Uint64]){return fail("actual checked original named revision scalar tuple identity")}
 revisionPin,_,err:=typedIROwnedProjectionNominal(source,revision);if err!=nil{return nil,err}
 if revisionPin.GoFile!=s.EntryRevision.GoFile||revisionPin.GoSHA256!=s.EntryRevision.GoSHA256||revisionPin.TypeSHA256!=s.EntryRevision.TypeSHA256{return fail("different exact original revision scalar nominal source")}
 st,ok:=record.Underlying().(*types.Struct)
 if !ok||st.NumFields()!=3||!types.Identical(st.Field(0).Type(),types.Typ[types.Uint64])||!types.Identical(st.Field(1).Type(),types.Typ[types.Uint32])||!types.Identical(st.Field(2).Type(),types.Typ[types.Uint32]){return fail("actual checked ordered forwarded record and revision scalar")}
 guard,_,_,err:=typedIRArchivedNilAppendExactConst(source,cap.StatsGuard);if err!=nil{return nil,err}
 hp:=s.HandProvider
 digest:=func(row *typedIRDiagnosticDeclaration,kind string)(string,error){
  sig,ok:=row.origin.Type().(*types.Signature);if !ok{return "",fmt.Errorf("different actual checked original signature")}
  signature:=types.TypeString(sig,func(p *types.Package)string{if p==nil{return ""};return p.Path()})
  raw,err:=json.Marshal([]any{"go2rust-archived-projected-generated-get-append-abi/v1",row.ID,kind,signature,s.ValuePtr,s.EntryRevision,hp.Maximum,s.ValueMaximum,get.CapacityPolicy,"literal_nil_destination","private_single_use_witness"})
  if err!=nil{return "",err};return typedIRManualDigest(raw),nil
 }
 generatedABI,err:=digest(generated,"generated_original_nil_only");if err!=nil{return nil,err}
 lookupABI,err:=digest(lookup,"six_result_lookup");if err!=nil{return nil,err}
 pointerABI,err:=digest(pointer,"selected_pointer_read");if err!=nil{return nil,err}
 effective:=map[string]typedIROwnedArchiveLibraryOperation{}
 for id,row:=range get.effectiveHand{
  if id==generated.ID{if row!=get.Lower{return fail("same prior explicit nil-only lower custody")};continue}
  if id==lookup.ID||id==pointer.ID||id==stats.ID||row.Hand==hp.LookupFunction||row.Hand==hp.PointerFunction{return fail("distinct explicit new lower operation and generated stats roles")}
  effective[id]=row
 }
 if len(effective)!=len(get.effectiveHand)-1{return fail("exact one original GetAppend promotion")}
 l:=typedIROwnedArchiveLibraryOperation{Declaration:lookup.ID,ABISHA256:lookupABI,Hand:hp.LookupFunction,StateAccess:"owner_read"}
 ptr:=typedIROwnedArchiveLibraryOperation{Declaration:pointer.ID,ABISHA256:pointerABI,Hand:hp.PointerFunction,StateAccess:"owner_read"}
 effective[lookup.ID],effective[pointer.ID]=l,ptr
 if err:=input.recheckDescriptor();err!=nil{return nil,err}
 if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
 return &typedIRArchivedProjectedGetAppendPlan{Status:"checked_actual_original_generated_get_append_source_overlay_no_execution_authority",Generated:generated.ID,PriorLower:get.Lower,Lookup:l,Pointer:ptr,Stats:stats.ID,
  ValuePtr:s.ValuePtr,EntryRevision:s.EntryRevision,GeneratedABISHA256:generatedABI,ValueMaximum:s.ValueMaximum,input:input,source:source,get:get,
  generated:generated,lookup:lookup,pointer:pointer,stats:stats,record:record,revision:revision,statsGuard:guard,effectiveHand:effective},nil
}

// Next explicit original GetAppend promotion follows the independently
// checked Has and Get graph cuts. The previous lower descriptor is
// retained only in its source proof; the final graph must contain the
// actual generated body and two distinct selected source lower shells.
func typedIRArchivedApplyProjectedGetAppendGraphCut(p *IRProgram,cut *typedIROwnedV11GraphObservation,out *typedIROwnedV11GraphReport,has *typedIRArchivedProjectedMethodsPlan)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved exact final original generated GetAppend graph cut: %s",reason)}
 if p==nil||cut==nil||out==nil||has==nil||has.Get==nil||has.Get.GetAppend==nil||has.source!=p||cut.program!=p||cut.entryOnly||
 cut.combinedStartup==nil||cut.combinedStartup.projected!=has{return fail("same explicit final combined source overlay")}
 get:=has.Get;plan:=get.GetAppend
 if plan.source!=p||plan.get!=get||plan.SourceAuthority||plan.generated==nil||plan.lookup==nil||plan.pointer==nil||plan.stats==nil||plan.statsGuard==nil||
 plan.generated!=get.lower||plan.PriorLower!=get.Lower||plan.input==nil||plan.input.get!=get.input{return fail("same exact checked original GetAppend source overlay")}
 old,ok:=cut.rows[plan.generated.origin]
 if !ok||old.ID!=plan.Generated||old.origin!=plan.generated.origin||old.decl!=plan.generated.decl||
 cut.rows[plan.lookup.origin].origin!=nil||cut.rows[plan.pointer.origin].origin!=nil||cut.rows[plan.stats.origin].origin!=nil{return fail("exact prior selected lower and distinct original source roles")}
 retained:=[]string{};removed:=0
 for _,id:=range out.ProposedHandCut{if id==plan.Generated{removed++;continue};if id==plan.Lookup.Declaration||id==plan.Pointer.Declaration||id==plan.Stats{return fail("duplicate new source roles")};retained=append(retained,id)}
 if removed!=1{return fail("exact prior nil-only lower roster member")}
 for _,id:=range out.GeneratedSelected{if id==plan.Generated||id==plan.Lookup.Declaration||id==plan.Pointer.Declaration||id==plan.Stats{return fail("distinct newly generated and hand source roles")}}
 delete(cut.rows,plan.generated.origin)
 cut.rows[plan.lookup.origin]=*plan.lookup;cut.rows[plan.pointer.origin]=*plan.pointer
 out.ProposedHandCut=append(retained,plan.Lookup.Declaration,plan.Pointer.Declaration)
 out.GeneratedSelected=append(out.GeneratedSelected,plan.Generated,plan.Stats)
 effective:=plan.effectiveHand
 if len(effective)!=len(get.effectiveHand)+1||len(cut.rows)!=len(effective)||len(out.ProposedHandCut)!=len(effective){return fail("exact final three-promotion/two-raw-lower source roster")}
 for _,row:=range cut.rows{if op,ok:=effective[row.ID];!ok||op.Declaration!=row.ID{return fail("same exact final effective hand source descriptor")}}
 return nil
}
