package compiler

// Explicit separate actual ordinary neutral pointer-append component emission.
// Only original checked pointer append, its actual disabled stats frame and
// original error singleton initializer are emitted. The concrete raw pointer provider, construction and observation driver are distinct hand
// assets. This is not original Go main emission or an archive admission.
import (
 "encoding/json"
 "example.invalid/go2rust/licenses"
 "fmt"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strconv"
 "strings"
 "testing"
)

type typedIRProjectedPointerAppendNeutralReceipt struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 GeneratedPointer *typedIRProjectedPointerAppendRustReceipt `json:"actual_generated_pointer_append"`
 ActualPointerIR *typedIRArchivedProjectedPointerAppendIR `json:"actual_checked_conditional_pointer_append_cfg"`
 StatsRustSHA256 string `json:"actual_generated_disabled_stats_rust_sha256"`
 StatsRustSpan typedIRArchivedProjectedRustSpan `json:"actual_generated_disabled_stats_rust_span"`
 PointerRustSpan typedIRArchivedProjectedRustSpan `json:"actual_generated_pointer_append_rust_span"`
 Roots []*typedIRArchivedCheckedSingletonErrorIR `json:"actual_selected_original_singleton_roots"`
 Capacity *typedIRArchivedNilByteSpreadCapacity `json:"actual_checked_pinned_nil_spread_capacity_source"`
 GeneratedMain bool `json:"generated_original_main"`
 HandConstruction bool `json:"explicit_hand_owner_construction"`
 HandDriver bool `json:"explicit_hand_observation_driver"`
 HandPointer bool `json:"explicit_hand_selected_concrete_pointer_lower"`
 RustExecuted bool `json:"rust_executed_by_compiler_test"`
 UniversalEquivalence bool `json:"universal_equivalence"`
 CanonicalStockScope string `json:"canonical_stock_scope"`
 FullOrdinaryStockAssets bool `json:"full_ordinary_stock_assets"`
 SourceFiles []typedIRProjectedHasNeutralPhysicalRow `json:"actual_checked_source_files"`
 Files []typedIRProjectedHasNeutralPhysicalRow `json:"physical_emitted_files"`
}

func typedIRProjectedPointerAppendNeutralCompile(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,
 proof *typedIRArchivedProjectedPointerAppendIR,capacity *typedIRArchivedNilByteSpreadCapacity,
 other *typedIRArchivedCheckedSingletonErrorIR,provider *typedIRProjectedHasNeutralErrorProvider){
 t.Helper()
 fail:=func(where string,e error){t.Helper();t.Fatalf("neutral projected pointer append actual emission %s: %v",where,e)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.archiveCutObservation!=nil||proof==nil||proof.source!=p||proof.p!=p||proof.bindings!=b||
 !proof.neutral||proof.SourceAuthority||proof.frame==nil||capacity==nil||capacity.source!=p||capacity.CapacityAuthority||capacity.Maximum!=65536{
  fail("same actual ordinary pointer-append frame and physical profile",nil)
 }
 roots:=[]*typedIRArchivedCheckedSingletonErrorIR{other}
 for j,r:=range roots{
  if r==nil||r.checked==nil||r.source!=p||r.program!=p||r.bindings!=b||r.Status!="checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority"||r.OriginalStore.Symbol==0{fail("exact original singleton source/IR root",nil)}
  for _,old:=range roots[:j]{if old.checked.variable==r.checked.variable||old.OriginalStore.Symbol==r.OriginalStore.Symbol{fail("distinct actual singleton error root",nil)}}
 }
 if provider==nil||provider.planner==nil||provider.stock==nil||provider.planner.stock!=provider.stock||!provider.stock.matches(p,provider.planner)||
 provider.Status!="checked_actual_ordinary_neutral_selected_canonical_error_constructor_sites_only_no_emitter_authority"||
 provider.program!=p||provider.bindings!=b||provider.getGuard!=nil||provider.IsCall!=nil||provider.constructor==nil||provider.constructor.source==nil||
 provider.dependency==nil||provider.constructor.source.graph!=provider.dependency||len(provider.roots)!=len(roots)||len(provider.Calls)!=len(roots)||
 len(provider.stock.initializationActions())!=0||!reflect.DeepEqual(provider.stock,&preparedTypedIRStock{program:p,owner:provider.planner,bindings:b,profile:p.StockProfile}){
  fail("same selected constructor-only canonical stock scope",nil)
 }
 for j,r:=range roots{if provider.roots[j]!=r{fail("same exact selected root pointer order",nil)}}
 again,err:=typedIRProjectedHasNeutralErrorProviderFor(p,b,roots)
 if err!=nil{fail("recompute actual selected canonical root provider",err)}
 if again==nil||again.Status!=provider.Status||again.program!=p||again.bindings!=b||again.planner==nil||again.stock==nil||
 !again.stock.matches(p,again.planner)||again.constructor==nil||again.constructor.source==nil||again.dependency==nil||again.constructor.source.graph!=again.dependency||
 again.constructor.exportedNew!=provider.constructor.exportedNew||again.constructor.method!=provider.constructor.method||
 !reflect.DeepEqual(again.Roots,provider.Roots)||!reflect.DeepEqual(again.Calls,provider.Calls)||len(again.roots)!=len(roots)||
 len(again.stock.initializationActions())!=0||!reflect.DeepEqual(again.stock,&preparedTypedIRStock{program:p,owner:again.planner,bindings:b,profile:p.StockProfile}){
  fail("different actual rederived constructor-only provider",nil)
 }
 for j,r:=range roots{if again.roots[j]!=r{fail("different rederived actual root pointer order",nil)}}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("actual selected canonical source dependency",err)}
 if err:=again.dependency.revalidateSource();err!=nil{fail("rederived canonical source dependency",err)}
 fresh,err:=typedIRArchivedNilByteSpreadCapacityFor(p,capacity.Maximum)
 if err!=nil||!reflect.DeepEqual(fresh,capacity){fail("rederived pinned physical default nil-spread",err)}
 classes:=[]string{};for _,n:=range capacity.SizeClasses{classes=append(classes,strconv.Itoa(n))}
 classBytes:=[]byte("pub const GO_CLASSES:&[usize]=&["+strings.Join(classes,",")+"];\n")
 e:=irRustEmitter{p:p,interfaces:provider.planner,archiveRunnableClasses:classBytes}
 lower:=typedIRProjectedPointerAppendLowerRust{typedIRProjectedGetAppendLowerRust:typedIRProjectedGetAppendLowerRust{stateModule:"neutral_hand",stateType:"State",providerModule:"neutral_hand",pointerFunction:"append_pointer_value_for_key_raw",rawPointerType:"RawOriginalValuePtr",witnessType:"SelectedPointerWitness",keyMaximum:256,valueMaximum:65536,neutral:true},neutralPointerEnum:"PointerAppendLookup"}
 if proof.RecordType==0||int(proof.RecordType)>=len(p.Types){fail("actual nominal pointer formal type",nil)}
 nominal,ok:=p.Types[proof.RecordType].Go.(*types.Named);if !ok{fail("actual named source pointer record",nil)}
 e.fn=proof.frame
 pointerRecord,err:=typedIRProjectedGetAppendRecordRustForFormal(e,proof.frame,1,nominal);if err!=nil{fail("common actual nominal record formal",err)}
 diagnostics:=[]string{}
 record:=func(label string,e error){if e!=nil{diagnostics=append(diagnostics,label+": "+e.Error())}}
 code,pointerReceipt,err:=typedIRProjectedPointerAppendRustCore(e,proof,capacity,pointerRecord,other,lower);record("actual original conditional pointer append CFG renderer",err)
 stats:=p.Function(b.functions[proof.Stats]);statsCode:=""
 if stats==nil||stats.Instance!=proof.Stats||stats.Package!=proof.frame.Package||stats.Decl==nil||stats.File!=proof.frame.File{
  record("same actual original disabled stats frame",fmt.Errorf("different selected generated stats frame"))
 }else{statsCode,err=e.function(stats);record("actual ordinary generated disabled stats renderer",err)}
 initFrames:=map[IRPackageID]*IRFunction{}
 typeRoots:=[]IRTypeID{proof.RecordType}
 for _,r:=range roots{
  sym:=p.Symbols[r.OriginalStore.Symbol];typeRoots=append(typeRoots,sym.Type)
  f:=typedIRArchivedSingletonFrameFor(p,r.OriginalStore.Instance)
  if f==nil||!f.InitOwner||f.Package!=sym.Package||p.Function(f.Symbol)!=f||f.Package!=proof.frame.Package{
   record("same actual original selected initializer",fmt.Errorf("different root initializer frame"));continue
  }
  if old:=initFrames[f.Package];old!=nil&&old!=f{record("unique actual original initializer frame",fmt.Errorf("different selected root frame"));continue}
  initFrames[f.Package]=f
 }
 init:=initFrames[proof.frame.Package];initCode:=""
 if len(initFrames)!=1||init==nil||p.Packages[init.Package].InitFunction!=init.Symbol||len(p.Packages[init.Package].InitFuncs)!=0{
  record("complete actual selected package schedule",fmt.Errorf("different original package initializer"))
 }else{
  initCode,err=e.function(init);record("actual common source initializer renderer",err)
  for _,v:=range init.Values[1:]{typeRoots=append(typeRoots,v.Type)}
 }
 for _,id:=range append(append([]IRSymbolID{},proof.frame.Params...),proof.frame.Results...){typeRoots=append(typeRoots,p.Symbols[id].Type)}
 layouts,err:=e.memoryRecordModule(typeRoots);record("common selected nominal record layout",err)
 fmtAsset,err:=typedIRFmtRuntimeAssets(p.Compiler);record("common scalar formatting assets",err)
 if len(diagnostics)!=0{t.Fatalf("independent actual neutral pointer append emission findings:\n%s",strings.Join(diagnostics,"\n"))}
 if pointerReceipt==nil||code==""||statsCode==""||initCode==""||layouts==""{fail("complete actual selected code and receipt",nil)}
 out:=map[string][]byte{};roles:=map[string]string{}
 add:=func(path,role string,data []byte){
  if path==""||role==""||len(data)==0||out[path]!=nil||filepath.IsAbs(path)||filepath.Clean(path)!=path||strings.HasPrefix(path,"../"){fail("exact distinct output path "+path,nil)}
  out[path]=append([]byte(nil),data...);roles[path]=role
 }
 var root strings.Builder
 root.WriteString("#![allow(non_snake_case, non_camel_case_types, unused_mut, unused_variables, unused_assignments, dead_code, unused_imports)]\n")
 for _,a:=range []struct{name string;raw []byte}{
  {"typed_ir_runtime",[]byte(typedIRRustRuntime)},{"go_memory",[]byte(genericMemoryRuntime)},{"go_map",[]byte(genericMapRuntime)},
  {"go_callable",typedIRCallableRuntime()},{"go_interface",typedIRInterfaceRuntime},{"go_interface_std",typedIRInterfaceStdRuntime},
  {"go_fmt_scalar",fmtAsset},{"go_string_range",[]byte(genericStringRangeRuntime())},
  {"go_native_local_resource",typedIRManualLocalResourceRuntime},{"go_native_readonly_snapshot",typedIRManualReadonlySnapshotRuntime},
  {"go_native_owned_resource_lifecycle",typedIROwnedV7Runtime},{"go_native_visible_byte_input",typedIROwnedVisibleByteRuntime},
 }{
  add("src/"+a.name+".rs","compiler_runtime",a.raw);fmt.Fprintf(&root,"mod %s;\n",a.name)
 }
 add("src/go_exit.rs","compiler_runtime",typedIRGoexitRuntime);root.WriteString("#[path = \"go_exit.rs\"]\nmod typed_ir_goexit;\npub mod go_memory_types;\n")
 if !reflect.DeepEqual(out["src/go_interface_std.rs"],typedIRInterfaceStdRuntime){fail("same embedded canonical error runtime",nil)}
 add("src/go_native_nil_copy_classes.rs","compiler_generated_checked_nil_capacity_classes",classBytes);root.WriteString("mod go_native_nil_copy_classes;\n")
 license,patents:=licenses.Go1263();add("LICENSE-Go","compiler_runtime_license",license);add("PATENTS-Go","compiler_runtime_license",patents)
 handRoot:="../../testdata/typed_ir/projected_pointer_append_neutral"
 for _,row:=range []struct{file,sha string}{
  {"neutral_hand.rs","49765200c12e370e24d7195a9b5091f0610d30b80f823e88fc57bc3c5dc2681a"},
  {"neutral_driver.rs","9f1c99c8dfe458e5ab40dae99eee265eab84dfc208dff1b00278223114337ec3"},
 }{
  raw,err:=os.ReadFile(filepath.Join(handRoot,row.file));if err!=nil{fail("read exact hand asset "+row.file,err)}
  if typedIRManualDigest(raw)!=row.sha{fail("different exact hand asset "+row.file,nil)}
  add("src/"+row.file,"explicit_hand_neutral_asset",raw);fmt.Fprintf(&root,"mod %s;\n",strings.TrimSuffix(row.file,".rs"))
 }
 file:=p.Files[proof.frame.File]
 if !typedIRManualRelative(file.Path,".go"){fail("actual source counterpart relative path",nil)}
 var module strings.Builder
 module.WriteString("// Actual checked Go source counterpart: "+file.Path+"\n")
 for _,r:=range roots{
  sym:=p.Symbols[r.OriginalStore.Symbol]
  if !sym.Global||sym.External||sym.Object!=r.checked.variable||sym.Span.File!=proof.frame.File||sym.Package!=proof.frame.Package{fail("same exact original selected root slot/file",nil)}
  rt,err:=e.rustType(sym.Type);if err!=nil{fail("actual original error carrier",err)}
  z,err:=e.zero(sym.Type);if err!=nil{fail("actual original error zero",err)}
  fmt.Fprintf(&module,"thread_local! { pub(crate) static %s: crate::go_memory::Place<%s> = crate::go_memory::Place::new(%s); }\n",e.unqualified(sym.ID),rt,z)
 }
 rel:="go/"+strings.TrimSuffix(file.Path,".go")+".rs"
 statsSpan:=typedIRArchivedProjectedRustSpan{Path:"src/"+rel,Start:module.Len(),End:module.Len()+len(statsCode)}
 module.WriteString(statsCode)
 pointerSpan:=typedIRArchivedProjectedRustSpan{Path:"src/"+rel,Start:module.Len(),End:module.Len()+len(code)}
 module.WriteString(code);module.WriteString(initCode)
 add("src/"+rel,"compiler_generated_selected_original_source",[]byte(module.String()))
 fmt.Fprintf(&root,"#[path = %s]\nmod %s;\n",quote(rel),e.packageName(proof.frame.Package))
 add("src/go_memory_types.rs","compiler_generated_selected_type_layouts",[]byte(layouts))
 errType,err:=e.rustType(p.Symbols[other.OriginalStore.Symbol].Type);if err!=nil{fail("actual driver error carrier",err)}
 root.WriteString("mod neutral_bridge {\n")
 root.WriteString("pub(crate) type OwnerHandle = crate::go_native_local_resource::LocalResourceHandle<crate::neutral_hand::State>;\n")
 fmt.Fprintf(&root,"pub(crate) type Error = %s;\n",errType)
 fmt.Fprintf(&root,"pub(crate) fn initialize() { %s(); }\n",e.symbol(init.Symbol))
 fmt.Fprintf(&root,"pub(crate) fn pointer_append_nil(owner: OwnerHandle, key: crate::go_memory::Slice<u8>, raw_ptr: crate::neutral_hand::RawOriginalValuePtr, witness: crate::neutral_hand::SelectedPointerWitness) -> (crate::go_memory::Slice<u8>, Error) { let ptr = %s; crate::go_native_local_resource::with_local_resource_projected_ref(&owner, |projected_owner| %s(&projected_owner, key, ptr, crate::go_memory::Slice::<u8>::default(), witness)).expect(\"unsupported neutral pointer append owner\") }\n",pointerRecord.fromRaw("raw_ptr"),e.symbol(proof.frame.Symbol))
 fmt.Fprintf(&root,"pub(crate) fn other_error() -> Error { %s.with(|slot| slot.load()) }\n",e.symbol(other.OriginalStore.Symbol))
 root.WriteString("}\nfn main() { neutral_bridge::initialize(); neutral_driver::run(); }\n")
 add("src/main.rs","compiler_generated_explicit_neutral_hand_driver_bridge",[]byte(root.String()))
 add("Cargo.toml","neutral_component_cargo_manifest",[]byte("[package]\nname = \"projected_pointer_append_neutral\"\nversion = \"0.0.0\"\nedition = \"2021\"\nautobins = false\n\n[[bin]]\nname = \"projected_pointer_append_neutral\"\npath = \"src/main.rs\"\n"))
 add("Cargo.lock","neutral_component_cargo_lock",[]byte("version = 4\n\n[[package]]\nname = \"projected_pointer_append_neutral\"\nversion = \"0.0.0\"\n"))
 receipt:=typedIRProjectedPointerAppendNeutralReceipt{Schema:"go2rust-neutral-projected-pointer-append-actual-emission/v1",Status:"actual_checked_original_pointer_append_emitted_neutral_test_driver_not_executed",
  GeneratedPointer:pointerReceipt,ActualPointerIR:proof,StatsRustSHA256:typedIRManualDigest([]byte(statsCode)),StatsRustSpan:statsSpan,PointerRustSpan:pointerSpan,Roots:roots,Capacity:capacity,
  HandConstruction:true,HandDriver:true,HandPointer:true,CanonicalStockScope:"exact_selected_canonical_errors_New_embedded_runtime_only_no_full_ordinary_stock_assets"}
 for _,f:=range p.Files[1:]{if f.Path!=""&&len(f.Source)!=0{receipt.SourceFiles=append(receipt.SourceFiles,typedIRProjectedHasNeutralPhysicalRow{f.Path,typedIRManualDigest(f.Source),len(f.Source),"actual_checked_go_source"})}}
 sort.Slice(receipt.SourceFiles,func(i,j int)bool{return receipt.SourceFiles[i].Path<receipt.SourceFiles[j].Path})
 paths:=[]string{};for path:=range out{paths=append(paths,path)};sort.Strings(paths)
 for _,path:=range paths{receipt.Files=append(receipt.Files,typedIRProjectedHasNeutralPhysicalRow{path,typedIRManualDigest(out[path]),len(out[path]),roles[path]})}
 raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{fail("actual component receipt",err)}
 add("go2rust-projected-pointer-append-neutral-emission.json","compiler_generated_neutral_component_receipt",append(raw,'\n'))
 if err:=p.checkSourceSnapshot();err!=nil{fail("final actual source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final actual canonical dependency",err)}
 t.Logf("actual neutral projected pointer append emitted in-memory %d files, body %s",len(out),pointerReceipt.RustSHA256)
 dst:=os.Getenv("RG_PROJECTED_POINTER_APPEND_NEUTRAL_OUT")
 if dst==""{return}
 if !filepath.IsAbs(dst)||filepath.Clean(dst)!=dst{fail("explicit fresh absolute output",nil)}
 dir:=filepath.Dir(dst);physical,err:=filepath.EvalSymlinks(dir);if err!=nil||physical!=dir{fail("canonical physical output parent",err)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh output required",err)}
 stage,err:=os.MkdirTemp(dir,".projected-pointer-append-neutral-");if err!=nil{fail("fresh output staging",err)};defer os.RemoveAll(stage)
 for path,data:=range out{
  target:=filepath.Join(stage,filepath.FromSlash(path));if err:=os.MkdirAll(filepath.Dir(target),0700);err!=nil{fail("stage path",err)}
  if err:=os.WriteFile(target,data,0600);err!=nil{fail("stage bytes",err)}
 }
 if err:=p.checkSourceSnapshot();err!=nil{fail("final checked source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final canonical dependency",err)}
 if final,e:=typedIRArchivedNilByteSpreadCapacityFor(p,capacity.Maximum);e!=nil||!reflect.DeepEqual(final,capacity){fail("final pinned physical capacity source",e)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh destination changed",err)}
 if err:=os.Rename(stage,dst);err!=nil{fail("publish actual neutral component",err)}
}
