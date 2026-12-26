package compiler

// Explicit successor to the original generated nil-only GetAppend overlay.
// The old selected pointer helper descriptor is custody only. One original
// helper is generated, with its exact ordinary concrete interface method
// exposed as a separately rooted semantic hand boundary (not a fictitious
// direct source call). The full actual conditional helper CFG is checked
// later; no ordinary archive source or provider authority is granted here.
import (
 "bytes"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/types"
 "io"
 "os"
 "path/filepath"
 "reflect"
)

const typedIRArchivedProjectedPointerAppendSchema="go2rust-archived-owned-projected-methods-pointer-append-experiment/v1"
const typedIRArchivedProjectedPointerAppendPolicy="bounded-readonly-checked-owner-generated-selected-pointer-nil-only/v1"

type typedIRArchivedProjectedPointerAppendSpec struct {
 Schema string `json:"schema"`
 SourcePolicy string `json:"source_policy"`
 GetAppendManifestFile string `json:"get_append_manifest_file"`
 GetAppendManifestSHA256 string `json:"get_append_manifest_sha256"`
 PromotePointerID string `json:"promote_pointer_id"`
 ProviderID string `json:"provider_id"`
 StatsID string `json:"stats_id"`
 HandProvider typedIRArchivedProjectedGetAppendHandSpec `json:"hand_provider"`
 ValueMaximum int `json:"value_maximum"`
}
type typedIRArchivedProjectedPointerAppendInput struct {
 spec *typedIRArchivedProjectedPointerAppendSpec
 raw []byte
 root,path,getAppendPath string
 getAppend *typedIRArchivedProjectedGetAppendInput
}
func typedIRArchivedProjectedPointerAppendDecode(raw []byte)(*typedIRArchivedProjectedPointerAppendSpec,error){
 fail:=func()(*typedIRArchivedProjectedPointerAppendSpec,error){return nil,fmt.Errorf("invalid explicit projected generated pointer append experiment")}
 d:=json.NewDecoder(bytes.NewReader(raw));if e:=typedIRManualJSONValue(d);e!=nil{return nil,e};if _,e:=d.Token();e!=io.EOF{return fail()}
 top,e:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","get_append_manifest_file","get_append_manifest_sha256","promote_pointer_id","provider_id","stats_id","hand_provider","value_maximum");if e!=nil{return nil,e}
 hand,e:=typedIRDependencyCapsuleKeys(top["hand_provider"],"module","lookup_function","lookup_enum","pointer_function","raw_pointer_type","witness_type","rust_file","rust_sha256","maximum");if e!=nil{return nil,e}
 var keyMax,valueMax *int
 if e=json.Unmarshal(hand["maximum"],&keyMax);e!=nil||keyMax==nil{return fail()}
 if e=json.Unmarshal(top["value_maximum"],&valueMax);e!=nil||valueMax==nil{return fail()}
 var s typedIRArchivedProjectedPointerAppendSpec
 d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if e=d.Decode(&s);e!=nil{return nil,e}
 if s.Schema!=typedIRArchivedProjectedPointerAppendSchema||s.SourcePolicy!=typedIRArchivedProjectedPointerAppendPolicy||
 !typedIRManualRelative(s.GetAppendManifestFile,".json")||filepath.Base(s.GetAppendManifestFile)!=s.GetAppendManifestFile||!typedIRManualCanonicalDigest(s.GetAppendManifestSHA256)||
 s.ValueMaximum<=0||s.ValueMaximum>64*1024*1024||s.ValueMaximum!=*valueMax{return fail()}
 seen:=map[string]bool{};for _,id:=range []string{s.PromotePointerID,s.ProviderID,s.StatsID}{if id==""||seen[id]{return fail()};seen[id]=true}
 hp:=s.HandProvider
 for _,id:=range []string{hp.Module,hp.LookupFunction,hp.LookupEnum,hp.PointerFunction,hp.RawPointerType,hp.WitnessType}{if !typedIROwnedLifecycleRustIdent(id){return fail()}}
 if hp.LookupFunction==hp.PointerFunction||hp.LookupEnum==hp.RawPointerType||hp.LookupEnum==hp.WitnessType||hp.RawPointerType==hp.WitnessType||
 !typedIRManualRelative(hp.RustFile,".rs")||!typedIRManualCanonicalDigest(hp.RustSHA256)||hp.Maximum<=0||hp.Maximum>64*1024*1024||hp.Maximum!=*keyMax{return fail()}
 return &s,nil
}
func typedIRArchivedProjectedPointerAppendCapture(root,path string,raw []byte)(*typedIRArchivedProjectedPointerAppendInput,error){
 fail:=func(reason string)(*typedIRArchivedProjectedPointerAppendInput,error){return nil,fmt.Errorf("unproved explicit projected pointer append experiment input: %s",reason)}
 if root==""||path==""||filepath.Dir(path)!=root||len(raw)==0{return fail("canonical physical descriptor")}
 physical,e:=filepath.EvalSymlinks(path);if e!=nil||physical!=path{return fail("canonical physical descriptor")}
 st,e:=os.Lstat(path);if e!=nil||!st.Mode().IsRegular(){return fail("regular actual descriptor")}
 current,e:=os.ReadFile(path);if e!=nil||!bytes.Equal(current,raw){return fail("exact physical descriptor bytes")}
 s,e:=typedIRArchivedProjectedPointerAppendDecode(raw);if e!=nil{return nil,e}
 priorRaw,priorPath,e:=typedIROwnedArchiveLibraryReadFile(root,s.GetAppendManifestFile,s.GetAppendManifestSHA256);if e!=nil{return nil,e}
 if priorPath==path{return fail("distinct exact nested GetAppend descriptor")}
 prior,e:=typedIRArchivedProjectedGetAppendCapture(root,priorPath,priorRaw);if e!=nil{return nil,e}
 if prior==nil||prior.spec==nil||prior.get==nil||prior.get.spec==nil||prior.get.has==nil||prior.get.has.observer==nil||prior.get.has.observer.regenRequest!=nil{return fail("same exact nested GetAppend source request")}
 capacity:=prior.get.spec.CapacitySource
 if s.HandProvider!=prior.spec.HandProvider||s.ValueMaximum!=prior.spec.ValueMaximum||s.PromotePointerID!=prior.spec.PointerID||
 s.ProviderID!=capacity.StoreAppend.ID||s.StatsID!=capacity.StatsPointer.ID{return fail("same actual raw asset and exact concrete ordinary appender and pointer statistics source roles")}
 return &typedIRArchivedProjectedPointerAppendInput{spec:s,raw:append([]byte(nil),raw...),root:root,path:path,getAppendPath:priorPath,getAppend:prior},nil
}
func(in *typedIRArchivedProjectedPointerAppendInput) recheckDescriptor()error{
 if in==nil||in.spec==nil||in.getAppend==nil||in.path==""||in.root==""||in.getAppendPath!=in.getAppend.path{return fmt.Errorf("missing actual explicit pointer append descriptor")}
 physical,e:=filepath.EvalSymlinks(in.path);if e!=nil||physical!=in.path{return fmt.Errorf("different actual physical pointer append descriptor")}
 st,e:=os.Lstat(in.path);if e!=nil||!st.Mode().IsRegular(){return fmt.Errorf("different actual regular pointer append descriptor")}
 current,e:=os.ReadFile(in.path);if e!=nil||!bytes.Equal(current,in.raw){return fmt.Errorf("different actual pointer append descriptor bytes")}
 fresh,e:=typedIRArchivedProjectedPointerAppendDecode(current);if e!=nil{return e}
 if !reflect.DeepEqual(fresh,in.spec)||typedIRManualDigest(in.getAppend.raw)!=in.spec.GetAppendManifestSHA256{return fmt.Errorf("different actual closed pointer append request")}
 return in.getAppend.recheckDescriptor()
}

type typedIRArchivedProjectedPointerAppendPlan struct {
 Status string `json:"status"`
 Generated string `json:"original_generated_pointer_append_declaration"`
 PriorLower typedIROwnedArchiveLibraryOperation `json:"prior_selected_pointer_lower_custody"`
 Provider typedIROwnedArchiveLibraryOperation `json:"explicit_concrete_interface_provider_hand_descriptor"`
 Stats string `json:"original_generated_disabled_pointer_stats_declaration"`
 GeneratedABISHA256 string `json:"actual_generated_pointer_append_signature_sha256"`
 ValueMaximum int `json:"explicit_value_maximum"`
 SourceAuthority bool `json:"source_authority"`
 input *typedIRArchivedProjectedPointerAppendInput
 source *IRProgram
 getAppend *typedIRArchivedProjectedGetAppendPlan
 generated,provider,stats *typedIRDiagnosticDeclaration
 record,store *types.Named
 statsGuard *types.Const
 appender,keyAppender,keyReader,reader *types.Var
 effectiveHand map[string]typedIROwnedArchiveLibraryOperation
}

func typedIRArchivedProjectedPointerAppendSourceFor(source *IRProgram,getAppend *typedIRArchivedProjectedGetAppendPlan,input *typedIRArchivedProjectedPointerAppendInput)(*typedIRArchivedProjectedPointerAppendPlan,error){
 fail:=func(reason string)(*typedIRArchivedProjectedPointerAppendPlan,error){return nil,fmt.Errorf("unproved actual original generated pointer append source overlay: %s",reason)}
 if source==nil||source.ownedV7==nil||source.archiveSource==nil||source.manualPlan!=nil||getAppend==nil||getAppend.source!=source||getAppend.SourceAuthority||
 getAppend.input==nil||getAppend.get==nil||getAppend.get.has==nil||getAppend.pointer==nil||getAppend.record==nil||getAppend.statsGuard==nil||
 getAppend.get.LowerCapacity==nil||getAppend.get.LowerCapacity.source!=source||getAppend.get.LowerCapacity.SourceAuthority||
 input==nil||input.spec==nil||input.getAppend!=getAppend.input||len(getAppend.effectiveHand)==0{return fail("same exact current checked original GetAppend source and capacity base")}
 if e:=input.recheckDescriptor();e!=nil{return nil,e};if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 s,cap:=input.spec,getAppend.get.LowerCapacity
 generated,provider,stats:=getAppend.pointer,&cap.StoreAppend,&cap.StatsPointer
 if generated.ID!=s.PromotePointerID||generated.ID!=cap.PointerAppend.ID||generated.origin!=cap.PointerAppend.origin||generated.decl!=cap.PointerAppend.decl||
 getAppend.Pointer.Declaration!=generated.ID||provider.ID!=s.ProviderID||stats.ID!=s.StatsID||provider.origin==nil||stats.origin==nil||generated.origin==nil||
 s.HandProvider!=getAppend.input.spec.HandProvider||s.ValueMaximum!=getAppend.ValueMaximum||cap.Capacity==nil||cap.Capacity.Maximum!=s.ValueMaximum||cap.spec==nil{return fail("same actual checked helper, concrete append provider and distinct statistics source roles")}
 store,e:=typedIROwnedV11CheckedNamed(source,cap.Store.Package,cap.Store.Type);if e!=nil{return nil,e}
 pin,_,e:=typedIROwnedProjectionNominal(source,store);if e!=nil{return nil,e}
 if pin.GoFile!=cap.Store.GoFile||pin.GoSHA256!=cap.Store.GoSHA256||pin.TypeSHA256!=cap.Store.TypeSHA256{return fail("same exact actual concrete store nominal source")}
 sg,ok:=generated.origin.Type().(*types.Signature);sp,ok2:=provider.origin.Type().(*types.Signature)
 if !ok||!ok2||sg.Recv()==nil||sp.Recv()==nil||sg.Params().Len()!=3||sp.Params().Len()!=2||sg.Results().Len()!=2||sp.Results().Len()!=2||
 sg.Params().At(1).Type()!=getAppend.record||sp.Params().At(0).Type()!=getAppend.record||!types.Identical(sp.Recv().Type(),types.NewPointer(store))||
 !types.Identical(sg.Params().At(2).Type(),sp.Params().At(1).Type())||!types.Identical(sg.Results().At(0).Type(),sp.Results().At(0).Type())||
 !types.Identical(sg.Results().At(1).Type(),sp.Results().At(1).Type()){return fail("same actual original generated helper and concrete two-result appender signatures")}
 child:=getAppend.get.has.child
 if child==nil||!types.Identical(sg.Recv().Type(),types.NewPointer(child)){return fail("same exact actual projected child receiver")}
 st,ok:=child.Underlying().(*types.Struct);if !ok{return fail("actual projected child nominal fields")}
 field:=func(name string)*types.Var{var out *types.Var;for i:=0;i<st.NumFields();i++{f:=st.Field(i);if f.Name()==name{if out!=nil{return nil};out=f}};return out}
 appender,keyAppender,keyReader:=field(cap.spec.AppenderField),field(cap.spec.KeyAppenderField),field(cap.spec.KeyReaderField)
 if appender==nil||keyAppender==nil||keyReader==nil||appender==keyAppender||appender==keyReader||keyAppender==keyReader{return fail("distinct checked concrete ordinary and inactive key-aware interface fields")}
 // The original fourth fallback reader is also retained in the actual
 // full source and IR. Resolve only its real checked direct field
 // operand; the later conditional proof must show this path infeasible.
 pkg:=source.Compiler.pkgs[generated.origin.Pkg().Path()]
 if pkg==nil||pkg.Info==nil||generated.decl==nil||generated.decl.Body==nil||len(generated.decl.Body.List)<4{return fail("actual original full pointer helper source")}
 fallback,ok:=generated.decl.Body.List[3].(*ast.AssignStmt);if !ok||len(fallback.Rhs)!=1{return fail("actual original fallback reader assignment")}
 call,ok:=ast.Unparen(fallback.Rhs[0]).(*ast.CallExpr);if !ok{return fail("actual original fallback reader call")}
 method,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return fail("actual original fallback reader method")}
 fieldExpr,ok:=ast.Unparen(method.X).(*ast.SelectorExpr);if !ok{return fail("actual original fallback reader field")}
 selection:=pkg.Info.Selections[fieldExpr]
 receiver,ok:=ast.Unparen(fieldExpr.X).(*ast.Ident)
 if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||!types.Identical(selection.Recv(),sg.Recv().Type())||!ok||pkg.Info.Uses[receiver]!=sg.Recv(){return fail("actual checked fallback reader field source")}
 reader,ok:=selection.Obj().(*types.Var);if !ok||reader==nil||reader==appender||reader==keyAppender||reader==keyReader||field(reader.Name())!=reader{return fail("distinct actual original inactive fallback reader field")}
 if _,ok:=reader.Type().Underlying().(*types.Interface);!ok{return fail("actual checked fallback reader interface")}
 ai,ok:=appender.Type().Underlying().(*types.Interface);ka,ok2:=keyAppender.Type().Underlying().(*types.Interface);kr,ok3:=keyReader.Type().Underlying().(*types.Interface)
 if !ok||!ok2||!ok3||!types.Implements(types.NewPointer(store),ai)||types.Implements(types.NewPointer(store),ka)||types.Implements(types.NewPointer(store),kr){return fail("actual exact ordinary appender implementation and inactive key-aware fields")}
 ifaceMethod:=types.NewMethodSet(appender.Type()).Lookup(provider.origin.Pkg(),provider.origin.Name())
 if ifaceMethod==nil||len(ifaceMethod.Index())!=1{return fail("actual concrete appender method corresponds to checked interface source role")}
 actualConcrete:=types.NewMethodSet(types.NewPointer(store)).Lookup(ifaceMethod.Obj().Pkg(),ifaceMethod.Obj().Name())
 if actualConcrete==nil||actualConcrete.Obj()!=provider.origin{return fail("same exact selected concrete interface implementation")}
 guard,_,_,e:=typedIRArchivedNilAppendExactConst(source,cap.StatsGuard);if e!=nil||guard!=getAppend.statsGuard{return fail("same exact checked original disabled statistics constant")}
 digest:=func(row *typedIRDiagnosticDeclaration,kind string)(string,error){
  sig,ok:=row.origin.Type().(*types.Signature);if !ok{return "",fmt.Errorf("different actual selected source signature")}
  signature:=types.TypeString(sig,func(p *types.Package)string{if p==nil{return ""};return p.Path()})
  raw,e:=json.Marshal([]any{"go2rust-archived-projected-generated-pointer-append-abi/v1",row.ID,kind,signature,getAppend.ValuePtr,cap.Store,s.HandProvider,s.ValueMaximum,"literal_nil_destination","private_single_use_witness","checked_dynamic_interface_method"});if e!=nil{return "",e};return typedIRManualDigest(raw),nil
 }
 generatedABI,e:=digest(generated,"generated_original_pointer_helper_nil_only");if e!=nil{return nil,e}
 providerABI,e:=digest(provider,"selected_concrete_interface_provider");if e!=nil{return nil,e}
 effective:=map[string]typedIROwnedArchiveLibraryOperation{}
 for id,row:=range getAppend.effectiveHand{if id==generated.ID{if row!=getAppend.Pointer{return fail("same prior selected pointer helper custody")};continue};if id==provider.ID||id==stats.ID||row.Hand==s.HandProvider.PointerFunction{return fail("distinct final ordinary interface provider and generated statistics roles")};effective[id]=row}
 if len(effective)!=len(getAppend.effectiveHand)-1{return fail("exact one original pointer helper promotion")}
 op:=typedIROwnedArchiveLibraryOperation{Declaration:provider.ID,ABISHA256:providerABI,Hand:s.HandProvider.PointerFunction,StateAccess:"owner_read"}
 effective[provider.ID]=op
 if e:=input.recheckDescriptor();e!=nil{return nil,e};if e:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);e!=nil{return nil,e}
 return &typedIRArchivedProjectedPointerAppendPlan{Status:"checked_actual_original_generated_pointer_append_source_overlay_no_execution_authority",Generated:generated.ID,PriorLower:getAppend.Pointer,Provider:op,Stats:stats.ID,GeneratedABISHA256:generatedABI,ValueMaximum:s.ValueMaximum,input:input,source:source,getAppend:getAppend,generated:generated,provider:provider,stats:stats,record:getAppend.record,store:store,statsGuard:guard,appender:appender,keyAppender:keyAppender,keyReader:keyReader,reader:reader,effectiveHand:effective},nil
}

func typedIRArchivedApplyProjectedPointerAppendGraphCut(p *IRProgram,cut *typedIROwnedV11GraphObservation,out *typedIROwnedV11GraphReport,has *typedIRArchivedProjectedMethodsPlan)error{
 fail:=func(reason string)error{return fmt.Errorf("unproved exact final original generated pointer append graph cut: %s",reason)}
 if p==nil||cut==nil||out==nil||has==nil||has.Get==nil||has.Get.GetAppend==nil||has.Get.GetAppend.PointerAppend==nil||has.source!=p||cut.program!=p||cut.entryOnly||cut.combinedStartup==nil||cut.combinedStartup.projected!=has{return fail("same explicit current final original source overlay")}
 prior:=has.Get.GetAppend;plan:=prior.PointerAppend
 if plan.source!=p||plan.getAppend!=prior||plan.SourceAuthority||plan.generated!=prior.pointer||plan.provider==nil||plan.stats==nil||plan.statsGuard!=prior.statsGuard||plan.PriorLower!=prior.Pointer||plan.input==nil||plan.input.getAppend!=prior.input{return fail("same exact checked original selected pointer successor")}
 old,ok:=cut.rows[plan.generated.origin]
 if !ok||old.ID!=plan.Generated||old.origin!=plan.generated.origin||old.decl!=plan.generated.decl||cut.rows[plan.provider.origin].origin!=nil||cut.rows[plan.stats.origin].origin!=nil{return fail("same prior selected pointer helper and new concrete provider and statistics source roles")}
 retained:=[]string{};removed:=0
 for _,id:=range out.ProposedHandCut{if id==plan.Generated{removed++;continue};if id==plan.Provider.Declaration||id==plan.Stats{return fail("duplicate distinct new provider source role")};retained=append(retained,id)}
 if removed!=1{return fail("exact prior selected pointer lower roster member")}
 for _,id:=range out.GeneratedSelected{if id==plan.Generated||id==plan.Provider.Declaration||id==plan.Stats{return fail("distinct final generated and hand source roles")}}
 delete(cut.rows,plan.generated.origin);cut.rows[plan.provider.origin]=*plan.provider
 out.ProposedHandCut=append(retained,plan.Provider.Declaration);out.GeneratedSelected=append(out.GeneratedSelected,plan.Generated,plan.Stats)
 effective:=has.actualEffectiveHand()
 if len(effective)!=len(prior.effectiveHand)||len(cut.rows)!=len(effective)||len(out.ProposedHandCut)!=len(effective){return fail("exact final four-promotion source roster with concrete interface lower")}
 for _,row:=range cut.rows{if op,ok:=effective[row.ID];!ok||op.Declaration!=row.ID{return fail("same exact final effective hand source descriptors")}}
 return nil
}
