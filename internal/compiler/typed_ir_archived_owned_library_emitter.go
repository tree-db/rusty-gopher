package compiler

// Shared archived owned emitter: private compile-only library, strict
// bounded original runnable, or explicit observer-only runnable
// experiment. Actual lowered CFG and separate user hand assets are
// shared; each mode has its own credential, root and physical receipt.
// The experiment never claims original unentered startup equivalence.
import(
 _ "embed"
 "encoding/json"
 "example.invalid/go2rust/licenses"
 "fmt"
 "go/types"
 "sort"
 "strings"
)

//go:embed runtime/go_native_checked_nil_copy.rs
var typedIROwnedArchiveLibraryNilCopyRuntime []byte

type typedIROwnedArchiveLibraryPhysicalFile struct{
 Path string `json:"path"`
 Role string `json:"role"`
 SHA256 string `json:"sha256"`
 Bytes int `json:"bytes"`
}
type typedIROwnedArchiveLibrarySourceFile struct{
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Package string `json:"package"`
 Status string `json:"status"`
 RustPath string `json:"rust_path,omitempty"`
}
type typedIROwnedArchiveLibraryWrapper struct{
 Declaration string `json:"declaration"`
 ABISHA256 string `json:"checked_source_abi_sha256"`
 WrapperPath string `json:"wrapper_path"`
 WrapperSHA256 string `json:"wrapper_sha256"`
 OriginalRustPath string `json:"original_rust_path"`
 HandPath string `json:"hand_path"`
 HandSHA256 string `json:"hand_sha256"`
}
type typedIRArchivedProjectedRustSpan struct{Path string `json:"rust_path"`;Start int `json:"start"`;End int `json:"end"`}
type typedIROwnedArchiveLibraryReceipt struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 Runnable bool `json:"runnable"`
 StartupAuthority bool `json:"startup_authority"`
 RootPath string `json:"root_path"`
 RequestSHA256 string `json:"request_sha256"`
 ResourceManifestSHA256 string `json:"resource_manifest_sha256"`
 CargoManifestSHA256 string `json:"cargo_manifest_sha256"`
 CargoLockSHA256 string `json:"cargo_lock_sha256"`
 Binding *typedIROwnedArchiveLibraryBinding `json:"binding"`
 GlobalSlots *typedIROwnedArchiveLibraryGlobalPlan `json:"global_slots"`
 ArchiveNativeInputs []typedIRArchivedOwnedNativePackage `json:"archive_native_inputs_source_only"`
 NilCopyMaximum int64 `json:"nil_copy_maximum"`
 SourceFiles []typedIROwnedArchiveLibrarySourceFile `json:"source_files"`
 Wrappers []typedIROwnedArchiveLibraryWrapper `json:"wrappers"`
 PhysicalFiles []typedIROwnedArchiveLibraryPhysicalFile `json:"physical_files"`
 ReceiptExcludesSelf bool `json:"receipt_excludes_self"`
 RunnableStartupDisposition *typedIROwnedArchivedRunnableStartupDispositionPlan `json:"runnable_startup_disposition,omitempty"`
 ObserverOnlyExperiment *typedIROwnedArchivedObserverOnlyPlan `json:"observer_only_experiment,omitempty"`
 ProjectedMethods *typedIRArchivedProjectedMethodsPlan `json:"projected_methods,omitempty"`
 ProjectedLower *typedIROwnedArchiveLibraryBoundHand `json:"projected_lower_hand_boundary,omitempty"`
 ProjectedOuterRequestSHA256 string `json:"projected_outer_request_sha256,omitempty"`
 ProjectedOwnerRust *typedIRProjectedGuardedOwnerRustReceipt `json:"actual_projected_generated_owner_rust,omitempty"`
 ProjectedChildRust *typedIRProjectedChildRustReceipt `json:"actual_projected_generated_child_rust,omitempty"`
 ProjectedOwnerRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_owner_rust_span,omitempty"`
 ProjectedChildRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_child_rust_span,omitempty"`
 ProjectedGet *typedIRArchivedProjectedGetPlan `json:"projected_get,omitempty"`
 ProjectedGetLower *typedIROwnedArchiveLibraryBoundHand `json:"projected_get_nil_only_lower_hand_boundary,omitempty"`
 ProjectedGetOuterRequestSHA256 string `json:"projected_get_outer_request_sha256,omitempty"`
 ProjectedGetOwnerRust *typedIRProjectedGuardedOwnerBytesRustReceipt `json:"actual_projected_get_generated_owner_rust,omitempty"`
 ProjectedGetChildRust *typedIRProjectedNilAppendGetRustReceipt `json:"actual_projected_get_generated_child_rust,omitempty"`
 ProjectedGetOwnerRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_get_owner_rust_span,omitempty"`
 ProjectedGetChildRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_get_child_rust_span,omitempty"`
 ProjectedGetAppend *typedIRArchivedProjectedGetAppendPlan `json:"projected_get_append,omitempty"`
 ProjectedGetAppendLookup *typedIROwnedArchiveLibraryBoundHand `json:"projected_get_append_six_result_lookup_hand_boundary,omitempty"`
 ProjectedGetAppendPointer *typedIROwnedArchiveLibraryBoundHand `json:"projected_get_append_selected_pointer_hand_boundary,omitempty"`
 ProjectedGetAppendOuterRequestSHA256 string `json:"projected_get_append_outer_request_sha256,omitempty"`
 ProjectedGetAppendRust *typedIRProjectedGetAppendRustReceipt `json:"actual_projected_generated_get_append_rust,omitempty"`
 ProjectedGetAppendRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_get_append_rust_span,omitempty"`
 ProjectedGetAppendStatsRustSHA256 string `json:"actual_projected_get_append_stats_rust_sha256,omitempty"`
 ProjectedGetAppendStatsRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_get_append_stats_rust_span,omitempty"`
 ProjectedPointerAppend *typedIRArchivedProjectedPointerAppendPlan `json:"projected_pointer_append,omitempty"`
 ProjectedPointerAppendProvider *typedIROwnedArchiveLibraryBoundHand `json:"projected_pointer_append_concrete_interface_hand_boundary,omitempty"`
 ProjectedPointerAppendOuterRequestSHA256 string `json:"projected_pointer_append_outer_request_sha256,omitempty"`
 ProjectedPointerAppendRust *typedIRProjectedPointerAppendRustReceipt `json:"actual_projected_generated_pointer_append_rust,omitempty"`
 ProjectedPointerAppendRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_pointer_append_rust_span,omitempty"`
 ProjectedPointerAppendStatsRustSHA256 string `json:"actual_projected_pointer_append_stats_rust_sha256,omitempty"`
 ProjectedPointerAppendStatsRustSpan *typedIRArchivedProjectedRustSpan `json:"actual_projected_pointer_append_stats_rust_span,omitempty"`
 RunnableStartupRust []typedIROwnedArchivedRunnableStartupRustRow `json:"runnable_startup_rust,omitempty"`
 RunnableEntrySource string `json:"runnable_entry_source,omitempty"`
}

func(e irRustEmitter) renderArchivedLibraryNilCopy(i IRInstr,x IRType,base string)(string,bool,error){
 b:=e.archiveLibrary
 fail:=func(reason string)(string,bool,error){return "",true,fmt.Errorf("unproved private compile-only selected nil Copy: %s",reason)}
 if b==nil||b.scratch!=e.p||b.planner!=e.interfaces||e.fn==nil||b.inputs==nil||b.inputs.spec==nil||
 b.inputs.spec.NilCopyMaximum<=0||b.inputs.spec.NilCopyMaximum>64*1024*1024||!i.Spread||len(i.Inputs)!=2||
 x.Kind!=IRTypeSlice||!e.memoryByteType(x.Elem)||len(i.Results)!=1{return fail("actual bounded byte spread instruction")}
 tailID,ok:=e.memoryValueType(i.Inputs[1]);tail,ok2:=e.memoryShape(tailID)
 if !ok||!ok2||tail.Kind!=IRTypeSlice||tail.Elem!=x.Elem{return fail("actual byte spread tail carrier")}
 count:=0
 for _,proof:=range b.SingleViewIR{
  if proof.matchesEntryOnlyNilCopyAppend(b,e.fn,e.block,e.instructionIndex,i,e.archiveLibraryClasses,[]byte(genericMemoryRuntime)){count++}
 }
 if count!=1{return fail("actual exact selected nil Copy source/IR append site")}
 return fmt.Sprintf("crate::go_native_checked_nil_copy::checked_nil_copy(%s, &(%s), %di64, crate::go_native_nil_copy_classes::GO_CLASSES)",base,e.value(i.Inputs[1]),b.inputs.spec.NilCopyMaximum),true,nil
}

func emitTypedIROwnedArchiveLibrary(b *typedIROwnedArchiveLibraryBinding,assets *typedIROwnedArchiveLibraryAssetPlan,globals *typedIROwnedArchiveLibraryGlobalPlan)(map[string][]byte,error){
 return emitTypedIROwnedArchiveProduct(b,assets,globals,nil)
}
func emitTypedIROwnedArchivedRunnable(r *typedIROwnedArchivedRunnableBinding)(map[string][]byte,error){
 if r==nil||!typedIROwnedArchivedRunnableIRScope(r,r.program,r.bindings,r.source){return nil,fmt.Errorf("missing exact final bounded runnable credential")}
 assets,err:=typedIROwnedArchiveLibraryCaptureAssets(r.carriers.inputs);if err!=nil{return nil,err}
 return emitTypedIROwnedArchiveProduct(r.carriers,assets,r.globals.Slots,r)
}
func emitTypedIROwnedArchiveProduct(b *typedIROwnedArchiveLibraryBinding,assets *typedIROwnedArchiveLibraryAssetPlan,globals *typedIROwnedArchiveLibraryGlobalPlan,r *typedIROwnedArchivedRunnableBinding)(map[string][]byte,error){
 fail:=func(reason string)(map[string][]byte,error){return nil,fmt.Errorf("unproved private compile-only archive library emission: %s",reason)}
 runnable:=r!=nil
 projected:=runnable&&r.projected!=nil
 projectedGet:=projected&&r.combined.projected.Get!=nil
 projectedGetAppend:=projectedGet&&r.combined.projected.Get.GetAppend!=nil
 projectedPointerAppend:=projectedGetAppend&&r.combined.projected.Get.GetAppend.PointerAppend!=nil
 if b==nil||b.inputs==nil||b.source==nil||b.scratch==nil||
 b.bindings==nil||b.planner==nil||b.scratch.archiveDisposableTerminal==nil||b.scratch.archiveDisposableTerminal.graph!=b.bindings.Graph||
 b.scratch.Entry!=0||len(b.scratch.TestRoots)!=0||b.scratch.manualPlan!=nil||
 assets==nil||assets.input!=b.inputs||globals==nil||globals.Startup==nil||!globals.Startup.Complete{return fail("same actual sealed source and generated global binding")}
 if runnable{
  if !typedIROwnedArchivedRunnableIRScope(r,b.scratch,b.bindings,b.source)||r.carriers!=b||r.globals.Slots!=globals{return fail("same actual complete bounded runnable authority")}
  if err:=r.input.recheck();err!=nil{return nil,err}
 }else if b.Status!="actual_compile_only_source_and_shell_binding_not_executable"||globals.binding!=b{return fail("same actual sealed uninitialized compile-only binding")}
 if err:=b.inputs.recheck();err!=nil{return nil,err}
 if err:=typedIROwnedV11RecheckSourceOnly(b.source.ownedV7,b.source);err!=nil{return nil,err}
 classes,err:=typedIROwnedArchiveLibraryStockClasses(b);if err!=nil{return nil,err}
 if runnable{
  if r.experiment==nil||r.startup!=nil{return fail("actual observer-only provider transaction, no strict startup ownership")}
  stock,err:=r.experiment.preparedProvidersForActual(r.source,r.program,r.bindings,r.planner,r.combined,r.errors)
  if err!=nil{return nil,err}
  if stock==nil||r.planner.stock!=nil{return fail("same actual complete prepared bounded runtime provider plan")}
  r.planner.stock=stock;if !stock.matches(r.program,r.planner){return fail("different actual final stock provider credential")}
 }else if err:=typedIROwnedArchiveLibraryPrepareErrorSource(b);err!=nil{return nil,err}
 p:=b.scratch
 e:=irRustEmitter{p:p,interfaces:b.planner,archiveLibrary:b,archiveLibraryClasses:classes}
 if runnable{e.archiveLibrary=nil;e.archiveLibraryClasses=nil;e.archiveRunnable=r;e.archiveRunnableClasses=classes}
 out:=map[string][]byte{};roles:=map[string]string{}
 add:=func(path,role string,raw []byte)error{
  if !typedIRProjectRelative(path)||len(raw)==0||role==""{return fmt.Errorf("invalid actual compile-only emitted path %s",path)}
  if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual compile-only emitted path %s",path)}
  out[path]=append([]byte(nil),raw...);roles[path]=role;return nil
 }
 var root strings.Builder
 root.WriteString("#![allow(non_snake_case, non_camel_case_types, unused_mut, unused_variables, unused_assignments, dead_code, unused_imports)]\n")
 if projectedPointerAppend{root.WriteString("// PROJECTED METHODS POINTER APPEND OBSERVER EXPERIMENT: actual original nil-only GetAppend and conditional pointer helper, separate concrete interface provider; unentered original startup NOT EXECUTED.\n")}else if projectedGetAppend{root.WriteString("// PROJECTED METHODS GETAPPEND OBSERVER EXPERIMENT: actual generated nil-only GetAppend and two explicit raw lower boundaries; unentered original startup NOT EXECUTED.\n")}else if projectedGet{root.WriteString("// PROJECTED METHODS GET OBSERVER EXPERIMENT: actual generated Has and Get, explicit field-only and nil-only lower hand boundaries; unentered original startup NOT EXECUTED.\n")}else if projected{root.WriteString("// PROJECTED METHODS OBSERVER EXPERIMENT: original selected generated methods, explicit field-only lower hand boundary; unentered original startup NOT EXECUTED.\n")}else if runnable{root.WriteString("// OBSERVER-ONLY EXPERIMENT: selected generated startup and actual caller; unentered original startup NOT EXECUTED, no full Go startup equivalence.\n")}else{root.WriteString("// PRIVATE COMPILE-ONLY LIBRARY. No runnable entry or original startup.\n")}
 fmtAsset,err:=typedIRFmtRuntimeAssets(b.source.Compiler);if err!=nil{return nil,err}
 runtimes:=[]struct{name string;raw []byte}{
  {"typed_ir_runtime",[]byte(typedIRRustRuntime)},{"go_memory",[]byte(genericMemoryRuntime)},{"go_map",[]byte(genericMapRuntime)},
  {"go_callable",typedIRCallableRuntime()},{"go_interface",typedIRInterfaceRuntime},{"go_interface_std",typedIRInterfaceStdRuntime},
  {"go_fmt_scalar",fmtAsset},{"go_string_range",[]byte(genericStringRangeRuntime())},
  {"go_native_local_resource",typedIRManualLocalResourceRuntime},{"go_native_readonly_snapshot",typedIRManualReadonlySnapshotRuntime},
  {"go_native_owned_resource_lifecycle",typedIROwnedV7Runtime},{"go_native_visible_byte_input",typedIROwnedVisibleByteRuntime},
  {"go_native_checked_nil_copy",typedIROwnedArchiveLibraryNilCopyRuntime},{"go_native_nil_copy_classes",classes},
 }
 for _,r:=range runtimes{if err:=add("src/"+r.name+".rs","compiler_runtime",r.raw);err!=nil{return nil,err};fmt.Fprintf(&root,"mod %s;\n",r.name)}
 if err:=add("src/go_exit.rs","compiler_runtime",typedIRGoexitRuntime);err!=nil{return nil,err}
 root.WriteString("#[path = \"go_exit.rs\"]\nmod typed_ir_goexit;\nmod go_memory_types;\n")
 license,patents:=licenses.Go1263()
 if err:=add("LICENSE-Go","compiler_license",license);err!=nil{return nil,err}
 if err:=add("PATENTS-Go","compiler_license",patents);err!=nil{return nil,err}
 receipt:=&typedIROwnedArchiveLibraryReceipt{Schema:"go2rust-archived-owned-library/receipt-v1",Status:"generated_private_compile_only_library_no_startup_or_execution_authority",RootPath:"src/lib.rs",
 RequestSHA256:typedIRManualDigest(b.inputs.raw),ResourceManifestSHA256:typedIRManualDigest(b.inputs.sourceManifest),
 CargoManifestSHA256:assets.CargoManifestSHA256,CargoLockSHA256:assets.CargoLockSHA256,Binding:b,GlobalSlots:globals,
 ArchiveNativeInputs:append([]typedIRArchivedOwnedNativePackage(nil),b.source.archiveSource.graph.ownedSource.native...),NilCopyMaximum:b.inputs.spec.NilCopyMaximum,
 SourceFiles:[]typedIROwnedArchiveLibrarySourceFile{},Wrappers:[]typedIROwnedArchiveLibraryWrapper{},PhysicalFiles:[]typedIROwnedArchiveLibraryPhysicalFile{},ReceiptExcludesSelf:true}
 if runnable{
  receipt.Runnable=true;receipt.RootPath="src/main.rs";receipt.RequestSHA256=typedIRManualDigest(r.input.raw);receipt.CargoManifestSHA256=typedIRManualDigest(r.input.originalCargo)
  if r.experiment==nil||r.startup!=nil{return fail("observer-only experiment cannot carry strict startup ownership")}
  receipt.Schema="go2rust-archived-owned-observer-only-experiment/receipt-v1";receipt.Status="generated_observer_only_experiment_unentered_original_startup_not_executed_not_yet_observed";receipt.StartupAuthority=false;receipt.ObserverOnlyExperiment=r.experiment
  if projected{receipt.Schema="go2rust-archived-owned-projected-methods-experiment/receipt-v1";receipt.Status="generated_projected_methods_observer_experiment_unentered_original_startup_not_executed_not_yet_observed";receipt.ProjectedMethods=r.combined.projected;receipt.ProjectedLower=r.projectedLower;receipt.ProjectedOuterRequestSHA256=typedIRManualDigest(r.input.projectedRequest.raw)}
  if projectedGet{receipt.Schema="go2rust-archived-owned-projected-methods-get-experiment/receipt-v1";receipt.Status="generated_projected_methods_get_experiment_unentered_original_startup_not_executed_not_yet_observed";receipt.ProjectedGet=r.combined.projected.Get;receipt.ProjectedGetLower=r.projectedGetLower;receipt.ProjectedGetOuterRequestSHA256=typedIRManualDigest(r.input.projectedGetRequest.raw)}
  if projectedGetAppend{receipt.Schema="go2rust-archived-owned-projected-methods-get-append-experiment/receipt-v1";receipt.Status="generated_projected_methods_get_append_experiment_unentered_original_startup_not_executed_not_yet_observed";receipt.ProjectedGetAppend=r.combined.projected.Get.GetAppend;receipt.ProjectedGetAppendLookup=r.projectedGetAppendLookup;receipt.ProjectedGetAppendPointer=r.projectedGetAppendPointer;receipt.ProjectedGetAppendOuterRequestSHA256=typedIRManualDigest(r.input.projectedGetAppendRequest.raw)}
  if projectedPointerAppend{receipt.Schema="go2rust-archived-owned-projected-methods-pointer-append-experiment/receipt-v1";receipt.Status="generated_projected_methods_pointer_append_experiment_unentered_original_startup_not_executed_not_yet_observed";receipt.ProjectedPointerAppend=r.combined.projected.Get.GetAppend.PointerAppend;receipt.ProjectedPointerAppendProvider=r.projectedPointerAppendProvider;receipt.ProjectedPointerAppendOuterRequestSHA256=typedIRManualDigest(r.input.projectedPointerAppendRequest.raw)}
  _,fid,decl,e:=typedIROwnedLifecycleSourceForMainObservation(r.source,r.combined.entry);if e!=nil{return nil,e}
  row,e:=typedIRDiagnosticDeclarationFor(r.source,fid,decl);if e!=nil{return nil,e};receipt.RunnableEntrySource=row.ID}
 handModule,err:=typedIROwnedArchiveLibraryHandModule(b);if err!=nil{return nil,err}
 if projected{hp:=r.combined.projected.input.spec.HandProvider;if hp.Module!=handModule||hp.RustSHA256!=b.inputs.source.Resource.RustSHA256||hp.RustFile!=b.inputs.source.Resource.RustFile{return fail("actual projected lower hand module physical asset")}}
 if projectedGet{hp:=r.combined.projected.Get.input.spec.HandProvider;if hp.Module!=handModule||hp.RustSHA256!=b.inputs.source.Resource.RustSHA256||hp.RustFile!=b.inputs.source.Resource.RustFile{return fail("actual projected nil-only lower hand module physical asset")}}
 if projectedGetAppend{hp:=r.combined.projected.Get.GetAppend.input.spec.HandProvider;if hp.Module!=handModule||hp.RustSHA256!=b.inputs.source.Resource.RustSHA256||hp.RustFile!=b.inputs.source.Resource.RustFile{return fail("actual distinct GetAppend raw lower hand module physical asset")}}
 if projectedPointerAppend{hp:=r.combined.projected.Get.GetAppend.PointerAppend.input.spec.HandProvider;if hp.Module!=handModule||hp.RustSHA256!=b.inputs.source.Resource.RustSHA256||hp.RustFile!=b.inputs.source.Resource.RustFile{return fail("actual selected concrete pointer interface raw hand asset")}}
 var roleCode strings.Builder
 if runnable{roleCode.WriteString("// Actual original initialized source error roles.\n")}else{roleCode.WriteString("// Explicit original source roles; original startup is NOT run in this private library.\n")}
 roleCode.WriteString("#[derive(Clone, Copy, Debug, PartialEq, Eq)]\npub(crate) enum RootRole {\n")
 roots:=map[string]IRSymbolID{}
 owner:=p.archiveDisposableTerminal.selection.owner
 for _,spec:=range b.inputs.source.ErrorRoots{
  v,_:=owner.Obj().Pkg().Scope().Lookup(spec.Variable).(*types.Var)
  if v==nil||!typedIROwnedLifecycleRustIdent(spec.Variable){return fail("actual original source error role")}
  stable:=typedIRArchiveDiagnosticGlobalID(v)
  for _,row:=range globals.Rows{if row.Source.ID==stable{if roots[spec.Variable]!=0{return fail("duplicate actual original error slot")};roots[spec.Variable]=row.Symbol}}
  if roots[spec.Variable]==0{return fail("actual original error source slot required by generated wrapper")}
  fmt.Fprintf(&roleCode,"    %s,\n",spec.Variable)
 }
 roleCode.WriteString("}\npub(crate) fn original_error_role(role: RootRole) -> crate::go_interface::InterfaceValue {\n    match role {\n")
 names:=[]string{};for name:=range roots{names=append(names,name)};sort.Strings(names)
 for _,name:=range names{fmt.Fprintf(&roleCode,"        RootRole::%s => %s.with(|slot| slot.load()),\n",name,e.symbol(roots[name]))}
 roleCode.WriteString("    }\n}\n")
 rootRole:="compiler_generated_root_roles_uninitialized";if runnable{rootRole="compiler_generated_original_error_roles"}
 if err:=add("src/generated_resource.rs",rootRole,[]byte(roleCode.String()));err!=nil{return nil,err};root.WriteString("mod generated_resource;\n")
 byFile:=map[IRFileID][]*IRFunction{};globalByFile:=map[IRFileID][]typedIROwnedArchiveLibraryGlobal{}
 wrappers:=map[*IRFunction]string{}
 for _,f:=range p.Functions{
  if f==nil||f.InitOwner&&!runnable||f.Closure!=0||f.File==0||int(f.File)>=len(p.Files){return fail("actual original compile-only function frame")}
  byFile[f.File]=append(byFile[f.File],f)
 }
 for _,row:=range globals.Rows{if row.Symbol==0||int(row.Symbol)>=len(p.Symbols){return fail("actual original global symbol")};sym:=p.Symbols[row.Symbol];globalByFile[sym.Span.File]=append(globalByFile[sym.Span.File],row)}
 for j:=range b.Hand{
  own:=&b.Hand[j]
  if wrappers[own.function]!=""{return fail("duplicate exact selected hand wrapper")}
  name:=fmt.Sprintf("manual_adapter_%d",j+1);path:="src/"+name+".rs"
  local:=e;local.fn=own.function
  code,err:=local.typedIROwnedArchiveLibraryHandWrapper(b,own);if err!=nil{return nil,err}
  if err:=add(path,"compiler_generated_hand_abi_wrapper",[]byte(code));err!=nil{return nil,err}
  root.WriteString("mod "+name+";\n");wrappers[own.function]=name
  original:="src/go/"+strings.TrimSuffix(p.Files[own.function.File].Path,".go")+".rs"
  receipt.Wrappers=append(receipt.Wrappers,typedIROwnedArchiveLibraryWrapper{own.Source.ID,own.Descriptor.ABISHA256,path,typedIRManualDigest([]byte(code)),original,"src/"+handModule+".rs",b.inputs.source.Resource.RustSHA256})
 }
 type manifestRow struct{Go string `json:"go"`;Rust string `json:"rust"`;Package string `json:"package"`;Role string `json:"role"`;SHA256 string `json:"sha256"`}
 manifest:=[]manifestRow{};notSelected:=[]string{};typeRoots:=[]IRTypeID{}
 for _,fn:=range p.Functions{
  if projected&&(fn==r.projected.Active.guard.frame||fn==r.projected.Active.projected.frame||fn==r.projectedLower.function||projectedGet&&(fn==r.combined.getGuardIR.frame||fn==r.combined.getChildIR.frame||r.projectedGetLower!=nil&&fn==r.projectedGetLower.function)||projectedGetAppend&&(fn==r.combined.getAppendIR.frame||fn==r.projectedGetAppendLookup.function||r.projectedGetAppendPointer!=nil&&fn==r.projectedGetAppendPointer.function)||projectedPointerAppend&&(fn==r.combined.pointerAppendIR.frame||fn==r.projectedPointerAppendProvider.function)){
   // Only actual exposed argument/result carriers for the two selected
   // generated method projections. Lower whole record is NOT emitted.
   if fn==r.projectedLower.function||r.projectedGetLower!=nil&&fn==r.projectedGetLower.function||projectedGetAppend&&(fn==r.projectedGetAppendLookup.function||r.projectedGetAppendPointer!=nil&&fn==r.projectedGetAppendPointer.function)||projectedPointerAppend&&fn==r.projectedPointerAppendProvider.function{continue}
   if projectedGetAppend&&fn==r.combined.getAppendIR.frame{typeRoots=append(typeRoots,r.combined.getAppendIR.LookupTuple.Method.ResultTypes...)}
   if projectedPointerAppend&&fn==r.combined.pointerAppendIR.frame{
    proof:=r.combined.pointerAppendIR
    for _,id:=range proof.ActiveSlots{if id==0||int(id)>=len(p.Symbols){return fail("actual checked active pointer slot type")};typeRoots=append(typeRoots,p.Symbols[id].Type)}
    for _,id:=range proof.ActiveValues{if id==0||int(id)>=len(fn.Values){return fail("actual checked active pointer value type")};typeRoots=append(typeRoots,fn.Values[id].Type)}
   }
   for _,group:=range [][]IRSymbolID{fn.Params,fn.Results}{for _,id:=range group{if id==0||int(id)>=len(p.Symbols){return fail("actual projected visible parameter/result type")};typeRoots=append(typeRoots,p.Symbols[id].Type)}}
   continue
  }
  typeRoots=append(typeRoots,fn.Signature)
  groups:=[][]IRSymbolID{fn.Params,fn.Results,fn.Locals,fn.Captures,fn.CapturedCells}
  if fn.Receiver!=0{groups=append(groups,[]IRSymbolID{fn.Receiver})}
  for _,group:=range groups{for _,id:=range group{if id==0||int(id)>=len(p.Symbols){return fail("actual typed local/formal layout")};typeRoots=append(typeRoots,p.Symbols[id].Type)}}
  for _,value:=range fn.Values[1:]{typeRoots=append(typeRoots,value.Type)}
  for _,place:=range fn.Places[1:]{typeRoots=append(typeRoots,place.Type)}
 }
 usedSourceFiles:=map[IRFileID]bool{}
 for _,pkg:=range p.Packages[1:]{
  var module strings.Builder;pn:=e.packageName(pkg.ID);has:=false
  for _,fid:=range pkg.Files{
   file:=p.Files[fid];sha:=typedIRManualDigest(file.Source)
   sourceRow:=typedIROwnedArchiveLibrarySourceFile{GoFile:file.Path,GoSHA256:sha,Package:pkg.Path,Status:"source_checked_no_compile_only_generated_frame"}
   if runnable{sourceRow.Status="source_checked_no_actual_generated_runnable_frame"}
   if len(byFile[fid])==0&&len(globalByFile[fid])==0{receipt.SourceFiles=append(receipt.SourceFiles,sourceRow);notSelected=append(notSelected,file.Path);continue}
   usedSourceFiles[fid]=true;has=true
   rel:=strings.TrimSuffix(file.Path,".go")+".rs";rustPath:="src/go/"+rel;name:=fmt.Sprintf("source_%d",fid)
   fmt.Fprintf(&module,"#[path = %s]\nmod %s;\n",quote("go/"+rel),name)
   var code strings.Builder
   if runnable{code.WriteString("// Actual checked Go source counterpart (bounded read-only runnable): "+file.Path+"\n")}else{code.WriteString("// Actual checked Go source counterpart (private compile-only): "+file.Path+"\n")}
   for _,row:=range globalByFile[fid]{
    rt,err:=e.rustType(row.Type);if err!=nil{return nil,err};typeRoots=append(typeRoots,row.Type)
    // A thread-local of the actual Go type is only a compile-time slot.
    // Access explicitly refuses; original initializer/sentinel is never
    // substituted. There is no startup implementation or setter.
    if runnable{zero,err:=e.originalRunnableGlobalSlot(row);if err!=nil{return nil,err};code.WriteString(zero)}else{
    fmt.Fprintf(&code,"thread_local! { pub(crate) static %s: crate::go_memory::Place<%s> = panic!(%s); }\n",e.unqualified(row.Symbol),rt,quote("compile-only original startup slot uninitialized: "+row.Source.ID))
    }
    fmt.Fprintf(&module,"pub(crate) use self::%s::%s;\n",name,e.unqualified(row.Symbol))
   }
   for _,fn:=range byFile[fid]{
    if projected&&fn==r.projectedLower.function{fmt.Fprintf(&code,"// Explicit field-only hand boundary for %s; integrated at the actual generated projected child call, no whole-record callable emitted.\n",r.projectedLower.Source.ID);continue}
    if r!=nil&&r.projectedGetLower!=nil&&fn==r.projectedGetLower.function{fmt.Fprintf(&code,"// Explicit nil-only byte append boundary for %s; integrated at the actual generated Get child call, no arbitrary destination callable emitted.\n",r.projectedGetLower.Source.ID);continue}
    if projectedGetAppend&&(fn==r.projectedGetAppendLookup.function||r.projectedGetAppendPointer!=nil&&fn==r.projectedGetAppendPointer.function){own:=r.projectedGetAppendLookup;if r.projectedGetAppendPointer!=nil&&fn==r.projectedGetAppendPointer.function{own=r.projectedGetAppendPointer};fmt.Fprintf(&code,"// Explicit selected raw lower boundary for %s; integrated only at the actual generated GetAppend frame.\n",own.Source.ID);continue}
    if projectedPointerAppend&&fn==r.projectedPointerAppendProvider.function{fmt.Fprintf(&code,"// Explicit selected concrete interface hand boundary for %s; reached only through the actual generated conditional pointer helper. No callable Go receiver stub emitted.\n",r.projectedPointerAppendProvider.Source.ID);continue}
    symbol:=e.unqualified(fn.Symbol)
    if wrapper:=wrappers[fn];wrapper!=""{
     fmt.Fprintf(&code,"pub(crate) use crate::%s::invoke as %s;\n",wrapper,symbol)
    }else{
     if b.bindings.Graph.archiveCutObservation.seen[fn.Instance]!=""{return fail("selected hand source body accidentally generated")}
     var rendered string;var err error
     if projected&&fn==r.projected.Active.guard.frame{
      if receipt.ProjectedOwnerRust!=nil{return fail("duplicate actual projected owner renderer")};rendered,receipt.ProjectedOwnerRust,err=typedIRProjectedGuardedOwnerRustFor(e,r.projected.Active.guard,handModule,b.inputs.source.Resource.State,false)
     }else if projected&&fn==r.projected.Active.projected.frame{
      if receipt.ProjectedChildRust!=nil{return fail("duplicate actual projected child renderer")};hp:=r.combined.projected.input.spec.HandProvider
      rendered,receipt.ProjectedChildRust,err=typedIRProjectedChildRustFor(e,r.projected.Active.guard,r.projected.Active.projected,handModule,b.inputs.source.Resource.State,hp.Module,hp.Function,hp.ResultEnum,hp.Maximum,typedIRProjectedChildRustRoot{r.projected.Missing.checked.variable,r.projected.Missing.OriginalStore.Symbol},typedIRProjectedChildRustRoot{},false)
     }else if projectedGet&&fn==r.combined.getGuardIR.frame{
      if receipt.ProjectedGetOwnerRust!=nil{return fail("duplicate actual projected Get owner renderer")}
      rendered,receipt.ProjectedGetOwnerRust,err=typedIRProjectedGuardedOwnerBytesRustFor(e,r.combined.getGuardIR,r.errors,r.projected.Closed,r.projected.Missing,handModule,b.inputs.source.Resource.State)
     }else if projectedGet&&fn==r.combined.getChildIR.frame{
      if receipt.ProjectedGetChildRust!=nil{return fail("duplicate actual projected Get child renderer")};get:=r.combined.projected.Get;hp:=get.input.spec.HandProvider
      rendered,receipt.ProjectedGetChildRust,err=typedIRProjectedNilAppendGetRustFor(e,r.combined.getGuardIR,r.combined.getChildIR,get.LowerCapacity.Capacity,r.projected.Missing,handModule,b.inputs.source.Resource.State,hp.Module,hp.Function,hp.ResultEnum,hp.Maximum,get.ValueMaximum)
     }else if projectedGetAppend&&fn==r.combined.getAppendIR.frame{
      if receipt.ProjectedGetAppendRust!=nil{return fail("duplicate actual generated GetAppend renderer")};plan:=r.combined.projected.Get.GetAppend;hp:=plan.input.spec.HandProvider
      lower:=typedIRProjectedGetAppendLowerRust{stateModule:handModule,stateType:b.inputs.source.Resource.State,providerModule:hp.Module,lookupFunction:hp.LookupFunction,lookupEnum:hp.LookupEnum,pointerFunction:hp.PointerFunction,rawPointerType:hp.RawPointerType,witnessType:hp.WitnessType,keyMaximum:hp.Maximum,valueMaximum:plan.ValueMaximum}
      rendered,receipt.ProjectedGetAppendRust,err=typedIRProjectedGetAppendRustCore(e,r.combined.getAppendIR,r.combined.projected.Get.LowerCapacity.Capacity,r.projected.Missing,nil,lower)
     }else if projectedPointerAppend&&fn==r.combined.pointerAppendIR.frame{
      if receipt.ProjectedPointerAppendRust!=nil{return fail("duplicate actual generated pointer append renderer")}
      pointer:=r.combined.projected.Get.GetAppend.PointerAppend;hp:=pointer.input.spec.HandProvider
      local:=e;local.fn=fn
      record,re:=typedIRProjectedGetAppendRecordRustForFormal(local,fn,1,pointer.record);if re!=nil{return nil,re}
      lower:=typedIRProjectedPointerAppendLowerRust{typedIRProjectedGetAppendLowerRust:typedIRProjectedGetAppendLowerRust{stateModule:handModule,stateType:b.inputs.source.Resource.State,providerModule:hp.Module,pointerFunction:hp.PointerFunction,rawPointerType:hp.RawPointerType,witnessType:hp.WitnessType,keyMaximum:hp.Maximum,valueMaximum:pointer.ValueMaximum}}
      rendered,receipt.ProjectedPointerAppendRust,err=typedIRProjectedPointerAppendRustCore(local,r.combined.pointerAppendIR,r.combined.projected.Get.LowerCapacity.Capacity,record,nil,lower)
     }else{rendered,err=e.functionWithCapsuleEmissions(fn,nil,nil,nil)}
     if err!=nil{return nil,err}
     if rendered==""{return fail("empty actual generated original CFG body")}
     if projected&&fn==r.projected.Active.guard.frame{receipt.ProjectedOwnerRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projected&&fn==r.projected.Active.projected.frame{receipt.ProjectedChildRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedGet&&fn==r.combined.getGuardIR.frame{receipt.ProjectedGetOwnerRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedGet&&fn==r.combined.getChildIR.frame{receipt.ProjectedGetChildRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedGetAppend&&fn==r.combined.getAppendIR.frame{receipt.ProjectedGetAppendRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedGetAppend&&fn.Instance==r.combined.getAppendIR.Stats{if receipt.ProjectedGetAppendStatsRustSpan!=nil{return fail("duplicate actual generated disabled stats renderer")};receipt.ProjectedGetAppendStatsRustSHA256=typedIRManualDigest([]byte(rendered));receipt.ProjectedGetAppendStatsRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedPointerAppend&&fn==r.combined.pointerAppendIR.frame{receipt.ProjectedPointerAppendRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     if projectedPointerAppend&&fn.Instance==r.combined.pointerAppendIR.Stats{if receipt.ProjectedPointerAppendStatsRustSpan!=nil{return fail("duplicate actual generated disabled pointer stats renderer")};receipt.ProjectedPointerAppendStatsRustSHA256=typedIRManualDigest([]byte(rendered));receipt.ProjectedPointerAppendStatsRustSpan=&typedIRArchivedProjectedRustSpan{rustPath,code.Len(),code.Len()+len(rendered)}}
     code.WriteString(rendered)
    }
    fmt.Fprintf(&module,"pub(crate) use self::%s::%s;\n",name,symbol)
   }
   if err:=add(rustPath,"compiler_generated_original_source_counterpart",[]byte(code.String()));err!=nil{return nil,err}
   role:="compile_only_source";sourceRow.Status="actual_compile_only_source_counterpart"
   if runnable{role="bounded_runnable_source";sourceRow.Status="actual_bounded_runnable_source_counterpart"}
   manifest=append(manifest,manifestRow{file.Path,rustPath,pkg.Path,role,sha})
   sourceRow.RustPath=rustPath;receipt.SourceFiles=append(receipt.SourceFiles,sourceRow)
  }
  if has{if err:=add("src/"+pn+".rs","compiler_generated_package_module",[]byte(module.String()));err!=nil{return nil,err};fmt.Fprintf(&root,"mod %s;\n",pn)}
 }
 if projected&&(receipt.ProjectedOwnerRust==nil||receipt.ProjectedChildRust==nil||receipt.ProjectedOwnerRustSpan==nil||receipt.ProjectedChildRustSpan==nil){return fail("actual both checked projected original method renderers")}
 if projectedGet&&(receipt.ProjectedGetOwnerRust==nil||receipt.ProjectedGetChildRust==nil||receipt.ProjectedGetOwnerRustSpan==nil||receipt.ProjectedGetChildRustSpan==nil){return fail("actual both checked projected original Get method renderers")}
 if projectedGetAppend&&(receipt.ProjectedGetAppendRust==nil||receipt.ProjectedGetAppendRustSpan==nil||receipt.ProjectedGetAppendStatsRustSpan==nil||receipt.ProjectedGetAppendStatsRustSHA256==""||!receipt.ProjectedGetChildRust.ActualGeneratedLower||receipt.ProjectedGetChildRust.LowerAdapter!=""){return fail("actual generated GetAppend and disabled stats renderers, no prior raw adapter")}
 if projectedPointerAppend&&(receipt.ProjectedPointerAppendRust==nil||receipt.ProjectedPointerAppendRustSpan==nil||receipt.ProjectedPointerAppendStatsRustSpan==nil||receipt.ProjectedPointerAppendStatsRustSHA256==""||receipt.ProjectedGetAppendRust==nil||!receipt.ProjectedGetAppendRust.ActualGeneratedPointerLower||receipt.ProjectedGetAppendPointer!=nil){return fail("actual generated original pointer helper and disabled stats renderers, no prior selected hand helper")}
 if len(receipt.ArchiveNativeInputs)==0{return fail("complete actual archived native source custody roster")}
 if len(receipt.SourceFiles)!=len(p.Files)-1||len(manifest)==0{return fail("complete original source file disposition")}
 for fid:=range byFile{if !usedSourceFiles[fid]{return fail("missing actual original generated function counterpart")}}
 for fid:=range globalByFile{if !usedSourceFiles[fid]{return fail("missing actual original global source counterpart")}}
 layouts,err:=e.memoryRecordModule(typeRoots);if err!=nil{return nil,err}
 if err:=add("src/go_memory_types.rs","compiler_generated_selected_type_layouts",[]byte(layouts));err!=nil{return nil,err}
 if typedIRUsesChannel(p,typeRoots){return fail("unproved channel runtime in private compile-only resource library")}
 if err:=assets.checkOutputs(out);err!=nil{return nil,err}
 for _,row:=range assets.Rows{if err:=add(row.Output,"user_owned_handwritten_source",row.raw);err!=nil{return nil,err};fmt.Fprintf(&root,"#[forbid(unsafe_code)]\nmod %s;\n",row.Module)}
 if runnable{
  for _,row:=range r.input.spec.StartupHandModules{
   raw:=r.input.startupHand[row.RustFile]
   if len(raw)==0||typedIRManualDigest(raw)!=row.RustSHA256{return fail("exact actual runnable startup hand module bytes")}
   if err:=add("src/"+row.Module+".rs","user_owned_explicit_startup_hand_source",raw);err!=nil{return nil,err}
   // Separately source-qualified host CPU providers may contain
   // explicitly verified unsafe intrinsic calls; resource hand assets
   // retain their original forbid(unsafe_code) boundary above.
   fmt.Fprintf(&root,"mod %s;\n",row.Module)
  }
  if err:=add("Cargo.toml","user_owned_original_binary_cargo_manifest",r.input.originalCargo);err!=nil{return nil,err}
  root.WriteString("fn main() {\n")
  startup,err:=e.writeArchivedRunnableStartup(&root);if err!=nil{return nil,err};receipt.RunnableStartupRust=startup
  main,err:=e.originalRunnableMainCall();if err!=nil{return nil,err};root.WriteString(main);root.WriteString("}\n")
  if receipt.RunnableEntrySource==""{return fail("actual original generated source entry identity")}
  entryRole:="compiler_generated_observer_only_experiment_root";if projected{entryRole="compiler_generated_projected_methods_experiment_root"};if projectedGet{entryRole="compiler_generated_projected_methods_get_experiment_root"};if projectedGetAppend{entryRole="compiler_generated_projected_methods_get_append_experiment_root"};if projectedPointerAppend{entryRole="compiler_generated_projected_methods_pointer_append_experiment_root"}
  if err:=add("src/main.rs",entryRole,[]byte(root.String()));err!=nil{return nil,err}
 }else{
  if err:=add("Cargo.toml","user_owned_compile_only_cargo_manifest",b.inputs.cargo);err!=nil{return nil,err}
  if err:=add("src/lib.rs","compiler_generated_private_library_root",[]byte(root.String()));err!=nil{return nil,err}
 }
 if err:=add("Cargo.lock","user_owned_original_cargo_lock",b.inputs.lock);err!=nil{return nil,err}
 sort.Slice(receipt.SourceFiles,func(i,j int)bool{return receipt.SourceFiles[i].GoFile<receipt.SourceFiles[j].GoFile})
 sort.Slice(manifest,func(i,j int)bool{return manifest[i].Go<manifest[j].Go});sort.Strings(notSelected)
 backend:="typed-ir-compile-only-library";if runnable{backend="typed-ir-bounded-observer-only-experiment"};if projected{backend="typed-ir-bounded-projected-methods-experiment"};if projectedGet{backend="typed-ir-bounded-projected-methods-get-experiment"};if projectedGetAppend{backend="typed-ir-bounded-projected-methods-get-append-experiment"};if projectedPointerAppend{backend="typed-ir-bounded-projected-methods-pointer-append-experiment"}
 raw,err:=json.MarshalIndent(struct{Schema string `json:"schema"`;Backend string `json:"backend"`;Files []manifestRow `json:"files"`;NotSelected []string `json:"not_selected"`}{"go2rust-manifest/v1",backend,manifest,notSelected},"","  ")
 if err!=nil{return nil,err};if err:=add("go2rust-manifest.json","compiler_generated_source_mapping",append(raw,'\n'));err!=nil{return nil,err}
 if projectedPointerAppend{if err:=appendTypedIROwnedArchivedProjectedPointerAppendOwnership(r,receipt,out,roles);err!=nil{return nil,err}}else if projectedGetAppend{if err:=appendTypedIROwnedArchivedProjectedGetAppendOwnership(r,receipt,out,roles);err!=nil{return nil,err}}else if projectedGet{if err:=appendTypedIROwnedArchivedProjectedGetOwnership(r,receipt,out,roles);err!=nil{return nil,err}}else if projected{if err:=appendTypedIROwnedArchivedProjectedMethodsOwnership(r,receipt,out,roles);err!=nil{return nil,err}}else if runnable{if err:=appendTypedIROwnedArchivedObserverOnlyOwnership(r,receipt,out,roles);err!=nil{return nil,err}}
 paths:=[]string{};for path:=range out{paths=append(paths,path)};sort.Strings(paths)
 for _,path:=range paths{
  if !runnable&&path=="src/main.rs"||runnable&&path=="src/lib.rs"||strings.HasPrefix(path,"src/bin/")||path=="build.rs"||strings.HasPrefix(path,"examples/")||strings.HasPrefix(path,"tests/")||strings.HasPrefix(path,"benches/"){return fail("unexpected runnable or auto-discovered Cargo target")}
  raw:=out[path];receipt.PhysicalFiles=append(receipt.PhysicalFiles,typedIROwnedArchiveLibraryPhysicalFile{path,roles[path],typedIRManualDigest(raw),len(raw)})
 }
 raw,err=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
 receiptPath,receiptRole:="go2rust-archived-owned-library.json","compiler_generated_compile_only_receipt"
 if runnable{receiptPath,receiptRole="go2rust-archived-owned-observer-only-experiment.json","compiler_generated_observer_only_experiment_receipt"}
 if projected{receiptPath,receiptRole="go2rust-archived-owned-projected-methods-experiment.json","compiler_generated_projected_methods_experiment_receipt"}
 if projectedGet{receiptPath,receiptRole="go2rust-archived-owned-projected-methods-get-experiment.json","compiler_generated_projected_methods_get_experiment_receipt"}
 if projectedGetAppend{receiptPath,receiptRole="go2rust-archived-owned-projected-methods-get-append-experiment.json","compiler_generated_projected_methods_get_append_experiment_receipt"}
 if projectedPointerAppend{receiptPath,receiptRole="go2rust-archived-owned-projected-methods-pointer-append-experiment.json","compiler_generated_projected_methods_pointer_append_experiment_receipt"}
 if err:=add(receiptPath,receiptRole,append(raw,'\n'));err!=nil{return nil,err}
 return out,nil
}
