package compiler

// Explicit independent neutral Get component emitter. The same complete
// ordinary checked source graph and actual parent/child CFG are used.
// Original singleton initializer frames and both original Get methods
// are rendered; the driver, owner construction/retirement and raw nil-
// only lower provider are explicit hand boundaries. This is not an
// archive route, full stock pass or original main emission.
import(
 "bytes"
 "encoding/json"
 "example.invalid/go2rust/licenses"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strconv"
 "strings"
 "testing"
)

type typedIRProjectedGetNeutralReceipt struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 GeneratedOwner *typedIRProjectedGuardedOwnerBytesRustReceipt `json:"actual_generated_owner"`
 GeneratedChild *typedIRProjectedNilAppendGetRustReceipt `json:"actual_generated_child"`
 Roots []*typedIRArchivedCheckedSingletonErrorIR `json:"actual_selected_original_singleton_roots"`
 DirectLower *typedIRArchivedNilAppendDirectLowerSource `json:"actual_checked_neutral_direct_nil_spread_lower_source"`
 Capacity *typedIRArchivedNilByteSpreadCapacity `json:"actual_checked_pinned_nil_spread_capacity_source"`
 CanonicalIs *typedIROwnedArchivedCombinedErrorCall `json:"actual_selected_canonical_errors_is_call"`
 GeneratedMain bool `json:"generated_original_main"`
 HandConstructionRetirement bool `json:"explicit_hand_construction_and_retirement"`
 HandDriver bool `json:"explicit_hand_observation_driver"`
 HandLower bool `json:"explicit_hand_nil_only_raw_bytes_lower"`
 ExactIntermediateProbe bool `json:"explicit_same_generated_nil_only_adapter_observation"`
 OriginalUnenteredEffectsExecuted bool `json:"original_unentered_effects_executed"`
 RustExecuted bool `json:"rust_executed_by_compiler_test"`
 UniversalEquivalence bool `json:"universal_equivalence"`
 CanonicalStockScope string `json:"canonical_stock_scope"`
 FullOrdinaryStockAssets bool `json:"full_ordinary_stock_assets"`
 SourceFiles []typedIRProjectedHasNeutralPhysicalRow `json:"actual_checked_source_files"`
 Files []typedIRProjectedHasNeutralPhysicalRow `json:"physical_emitted_files"`
}
func typedIRProjectedGetNeutralCompile(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,
 guarded *typedIRArchivedGuardedOwnerProjectionIR,projected *typedIRArchivedNilAppendGetIR,
 direct *typedIRArchivedNilAppendDirectLowerSource,capacity *typedIRArchivedNilByteSpreadCapacity,
 closed,missing,other *typedIRArchivedCheckedSingletonErrorIR,provider *typedIRProjectedHasNeutralErrorProvider){
 t.Helper()
 fail:=func(where string,e error){t.Helper();t.Fatalf("neutral projected Get actual emission %s: %v",where,e)}
 if p==nil||b==nil||b.Program!=p||guarded==nil||guarded.Bytes==nil||projected==nil||guarded.program!=p||projected.program!=p||
 guarded.bindings!=b||projected.bindings!=b||guarded.Delegate==nil||guarded.Delegate.Target!=projected.Caller||direct==nil||direct.SourceAuthority||
 capacity==nil||capacity.CapacityAuthority||capacity.source!=p||capacity.Maximum!=65536{fail("same actual ordinary bytes source/CFG/neutral capacity credentials",nil)}
 roots:=[]*typedIRArchivedCheckedSingletonErrorIR{closed,missing,other}
 for j,r:=range roots{
  if r==nil||r.checked==nil||r.source!=p||r.program!=p||r.bindings!=b||r.Status!="checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority"||r.OriginalStore.Symbol==0{fail("exact original singleton root token",nil)}
  for _,old:=range roots[:j]{if old.checked.variable==r.checked.variable||old.OriginalStore.Symbol==r.OriginalStore.Symbol{fail("distinct original identity roles",nil)}}
 }
 if closed.checked.variable!=guarded.checked.SourceGuard.errorRoot||missing.checked.variable!=guarded.checked.bytesShape.spec.missing||missing.OriginalStore.Symbol!=guarded.Bytes.MissingRoot{fail("same actual original closed/missing source roles",nil)}
 if provider==nil||provider.planner==nil||provider.stock==nil||provider.planner.stock!=provider.stock||!provider.stock.matches(p,provider.planner)||len(provider.stock.initializationActions())!=0||
 provider.Status!="checked_actual_ordinary_neutral_selected_canonical_error_constructor_and_is_sites_only_no_emitter_authority"||
 provider.program!=p||provider.bindings!=b||provider.getGuard!=guarded||provider.constructor==nil||provider.constructor.source==nil||provider.dependency==nil||provider.constructor.source.graph!=provider.dependency||
 len(provider.roots)!=len(roots)||len(provider.Calls)!=len(roots)+1||provider.IsCall==nil||provider.stock.errorWrapping==nil||len(provider.stock.errorWrapping.sites)!=1{fail("exact scoped canonical constructor/Is provider",nil)}
 for j,r:=range roots{if provider.roots[j]!=r{fail("same exact original selected root pointers",nil)}}
 if provider.IsCall.Caller!=guarded.frame.Instance||provider.IsCall.Callee!=guarded.Bytes.CanonicalTarget||provider.IsCall.Block!=guarded.Bytes.CanonicalCall.Block||provider.IsCall.Instruction!=guarded.Bytes.CanonicalCall.Instruction||provider.IsCall.Span!=guarded.Bytes.CanonicalCall.Span||provider.IsCall.Operation!="Is"{fail("actual sole selected canonical Is call",nil)}
 // No fabricated unrelated target/startup assets. Only the actual
 // selected constructor and checked Is wrapping plan are retained.
 if !reflect.DeepEqual(provider.stock,&preparedTypedIRStock{program:p,owner:provider.planner,bindings:b,profile:p.StockProfile,errorWrapping:provider.stock.errorWrapping}){fail("unexpected unrelated prepared stock asset",nil)}
 freshProvider,err:=typedIRProjectedGetNeutralErrorProviderFor(p,b,roots,guarded)
 if err!=nil{fail("rederive actual selected canonical error source/provider",err)}
 if freshProvider==nil||freshProvider.Status!=provider.Status||freshProvider.program!=p||freshProvider.bindings!=b||freshProvider.getGuard!=guarded||
 freshProvider.planner==nil||freshProvider.stock==nil||!freshProvider.stock.matches(p,freshProvider.planner)||freshProvider.constructor==nil||freshProvider.constructor.source==nil||freshProvider.dependency==nil||freshProvider.constructor.source.graph!=freshProvider.dependency||
 freshProvider.constructor.exportedNew!=provider.constructor.exportedNew||freshProvider.constructor.method!=provider.constructor.method||
 !reflect.DeepEqual(freshProvider.Roots,provider.Roots)||!reflect.DeepEqual(freshProvider.Calls,provider.Calls)||!reflect.DeepEqual(freshProvider.IsCall,provider.IsCall)||len(freshProvider.roots)!=len(roots)||
 freshProvider.stock.errorWrapping==nil||len(freshProvider.stock.errorWrapping.sites)!=1||len(freshProvider.stock.initializationActions())!=0||
 !reflect.DeepEqual(freshProvider.stock,&preparedTypedIRStock{program:p,owner:freshProvider.planner,bindings:b,profile:p.StockProfile,errorWrapping:freshProvider.stock.errorWrapping}){fail("different rederived actual canonical selected constructor/Is receipt",nil)}
 for j,r:=range roots{if freshProvider.roots[j]!=r{fail("different rederived actual source root pointer",nil)}}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("actual canonical source dependency",err)}
 if err:=freshProvider.dependency.revalidateSource();err!=nil{fail("rederived canonical source dependency",err)}
 again,err:=typedIRArchivedNilByteSpreadCapacityFor(p,capacity.Maximum);if err!=nil||!reflect.DeepEqual(again,capacity){fail("actual rederived pinned default nil-spread capacity source",err)}
 parts:=[]string{};for _,n:=range capacity.SizeClasses{parts=append(parts,strconv.Itoa(n))}
 classBytes:=[]byte("pub const GO_CLASSES:&[usize]=&["+strings.Join(parts,",")+"];\n")
 if len(parts)==0{fail("actual exact capacity class table",nil)}
 e:=irRustEmitter{p:p,interfaces:provider.planner,archiveRunnableClasses:classBytes}
 // Check independent selected renderers, original root initializer
 // frames and scalar/type layout before refusing; one actual q/p and
 // no source/native rerun or output publication if any check fails.
 diagnostics:=[]string{}
 record:=func(label string,er error){if er!=nil{diagnostics=append(diagnostics,label+": "+er.Error())}}
 parent,pr,ownerErr:=typedIRProjectedGuardedOwnerBytesNeutralRustFor(e,guarded,provider,closed,missing,"neutral_hand","State");record("actual bytes owner IR renderer",ownerErr)
 child,cr,childErr:=typedIRProjectedNilAppendGetNeutralRustFor(e,guarded,projected,capacity,missing,other,direct,"neutral_hand","State","neutral_hand","lookup_entry_bytes","EntryBytesLookup",256,65536);record("actual projected Get child common IR renderer",childErr)
 initFrames:=map[IRPackageID]*IRFunction{}
 initCode:=map[IRPackageID]string{}
 typeRoots:=[]IRTypeID{}
 for _,r:=range roots{
  sym:=p.Symbols[r.OriginalStore.Symbol]
  typeRoots=append(typeRoots,sym.Type)
  f:=typedIRArchivedSingletonFrameFor(p,r.OriginalStore.Instance)
  if f==nil||!f.InitOwner||f.Package!=sym.Package||p.Function(f.Symbol)!=f{record("same actual original initializer frame",fmt.Errorf("different selected root initializer"));continue}
  if old:=initFrames[f.Package];old!=nil&&old!=f{record("unique actual original package initializer",fmt.Errorf("different selected root initializer"));continue}
  initFrames[f.Package]=f
 }
 for _,f:=range []*IRFunction{guarded.frame,projected.frame}{for _,id:=range append(append([]IRSymbolID{},f.Params...),f.Results...){typeRoots=append(typeRoots,p.Symbols[id].Type)}}
 for _,pkg:=range p.InitPackages{
  f:=initFrames[pkg];if f==nil{continue}
  if p.Packages[pkg].InitFunction!=f.Symbol||len(p.Packages[pkg].InitFuncs)!=0{record("same actual selected initializer schedule",fmt.Errorf("different original package init owner"));continue}
  code,er:=e.function(f);record("actual common source singleton initializer renderer",er)
  if er==nil{initCode[pkg]=code}
  for _,v:=range f.Values[1:]{typeRoots=append(typeRoots,v.Type)}
 }
 if len(initFrames)!=2||len(initCode)!=len(initFrames){record("complete two-package selected initializer rendering",fmt.Errorf("missing actual generated initializer"))}
 layouts,layoutErr:=e.memoryRecordModule(typeRoots);record("common selected type layout emission",layoutErr)
 fmtAsset,fmtErr:=typedIRFmtRuntimeAssets(p.Compiler);record("common scalar formatting assets",fmtErr)
 if len(diagnostics)!=0{t.Fatalf("independent actual neutral projected component emission findings:\n%s",strings.Join(diagnostics,"\n"))}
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
 if !reflect.DeepEqual(out["src/go_interface_std.rs"],typedIRInterfaceStdRuntime){fail("same embedded canonical error constructor/Is runtime",nil)}
 add("src/go_native_nil_copy_classes.rs","compiler_generated_checked_nil_capacity_classes",classBytes);root.WriteString("mod go_native_nil_copy_classes;\n")
 if !bytes.Equal(out["src/go_native_nil_copy_classes.rs"],classBytes){fail("same actual source-authenticated capacity class bytes",nil)}
 license,patents:=licenses.Go1263();add("LICENSE-Go","compiler_runtime_license",license);add("PATENTS-Go","compiler_runtime_license",patents)
 handRoot:="../../testdata/typed_ir/projected_get_neutral"
 for _,row:=range []struct{file,sha string}{
  {"neutral_hand.rs","fa630016f3fca08d5e15b3e6c9ef2f958e858886889d39cc37364c7604d8a681"},
  {"neutral_driver.rs","38fb1bdb169f1da92e3950a662d0194f7be19040f9858afd2b3b399a75875787"},
 }{
  raw,er:=os.ReadFile(filepath.Join(handRoot,row.file));if er!=nil{fail("read exact hand asset "+row.file,er)}
  if typedIRManualDigest(raw)!=row.sha{fail("different exact hand asset "+row.file,nil)}
  add("src/"+row.file,"explicit_hand_neutral_asset",raw)
  fmt.Fprintf(&root,"mod %s;\n",strings.TrimSuffix(row.file,".rs"))
 }
 // Exact source-mapped selected modules and actual root initializer
 // owners only. No ordinary whole-program emission or unentered main.
 codes:=map[IRPackageID]*strings.Builder{}
 moduleFile:=map[IRPackageID]IRFileID{}
 getModule:=func(pkg IRPackageID,file IRFileID)*strings.Builder{
  if pkg==0||int(pkg)>=len(p.Packages)||file==0||int(file)>=len(p.Files){fail("actual original selected source package/file",nil)}
  if old:=codes[pkg];old!=nil{if moduleFile[pkg]!=file{fail("first neutral profile one source file per selected package",nil)};return old}
  var code strings.Builder;code.WriteString("// Actual checked Go source counterpart: "+p.Files[file].Path+"\n")
  codes[pkg]=&code;moduleFile[pkg]=file;return &code
 }
 for _,r:=range roots{
  sym:=p.Symbols[r.OriginalStore.Symbol]
  if !sym.Global||sym.External||sym.Object!=r.checked.variable||sym.Span.File==0{fail("same actual original selected global slot",nil)}
  rt,er:=e.rustType(sym.Type);if er!=nil{fail("actual original error carrier",er)}
  z,er:=e.zero(sym.Type);if er!=nil{fail("actual original zero error slot",er)}
  fmt.Fprintf(getModule(sym.Package,sym.Span.File),"thread_local! { pub(crate) static %s: crate::go_memory::Place<%s> = crate::go_memory::Place::new(%s); }\n",e.unqualified(sym.ID),rt,z)
 }
 for _,item:=range []struct{f *IRFunction;code string}{{guarded.frame,parent},{projected.frame,child}}{
  getModule(item.f.Package,item.f.File).WriteString(item.code)
 }
 initCalls:=[]string{}
 for _,pkg:=range p.InitPackages{
  f:=initFrames[pkg];if f==nil{continue}
  if codes[pkg]==nil||p.Packages[pkg].InitFunction!=f.Symbol||len(p.Packages[pkg].InitFuncs)!=0{fail("same actual original selected initializer schedule",nil)}
  code:=initCode[pkg];if code==""{fail("missing independently checked actual initializer code",nil)}
  codes[pkg].WriteString(code);initCalls=append(initCalls,e.symbol(f.Symbol)+"();")
 }
 if len(initCalls)!=len(initFrames)||len(initFrames)!=2{fail("complete actual two-package selected initializer schedule",nil)}
 pkgs:=[]IRPackageID{};for pkg:=range codes{pkgs=append(pkgs,pkg)};sort.Slice(pkgs,func(i,j int)bool{return pkgs[i]<pkgs[j]})
 for _,pkg:=range pkgs{
  file:=p.Files[moduleFile[pkg]]
  if !typedIRManualRelative(file.Path,".go"){fail("actual source counterpart relative path",nil)}
  rel:="go/"+strings.TrimSuffix(file.Path,".go")+".rs"
  add("src/"+rel,"compiler_generated_selected_original_source",[]byte(codes[pkg].String()))
  fmt.Fprintf(&root,"#[path = %s]\nmod %s;\n",quote(rel),e.packageName(pkg))
 }
 if layouts==""{layouts="// No full record layout is required by the actual selected projection.\n"}
 add("src/go_memory_types.rs","compiler_generated_selected_type_layouts",[]byte(layouts))
 // Explicit hand-driver bridge has direct source-derived symbols only.
 // It is not an emitted original neutral main or a Go API export.
 errorType,err:=e.rustType(p.Symbols[closed.OriginalStore.Symbol].Type);if err!=nil{fail("actual driver error interface",err)}
 var bridge strings.Builder
 bridge.WriteString("mod neutral_bridge {\n")
 bridge.WriteString("pub(crate) type OwnerHandle = crate::go_native_local_resource::LocalResourceHandle<crate::neutral_hand::State>;\n")
 fmt.Fprintf(&bridge,"pub(crate) type Error = %s;\n",errorType)
 fmt.Fprintf(&bridge,"pub(crate) fn initialize() { %s }\n",strings.Join(initCalls," "))
 fmt.Fprintf(&bridge,"pub(crate) fn owner_get(owner: OwnerHandle, key: crate::go_memory::Slice<u8>) -> (crate::go_memory::Slice<u8>, Error) { %s(owner, key) }\n",e.symbol(guarded.frame.Symbol))
 fmt.Fprintf(&bridge,"pub(crate) fn tree_get(owner: OwnerHandle, key: crate::go_memory::Slice<u8>) -> (crate::go_memory::Slice<u8>, Error) { crate::go_native_local_resource::with_local_resource_projected_ref(&owner, |projected_owner| %s(projected_owner, key)).expect(\"unsupported neutral tree Get owner\") }\n",e.symbol(projected.frame.Symbol))
 if cr==nil||!typedIROwnedLifecycleRustIdent(cr.LowerAdapter)||cr.LowerAdapterRustSHA256==""||cr.LowerAdapterRustBytes<=0||cr.LowerAdapterRustBytes>len(child)||typedIRManualDigest([]byte(child[:cr.LowerAdapterRustBytes]))!=cr.LowerAdapterRustSHA256{fail("actual exact emitted private nil-only lower adapter",nil)}
 fmt.Fprintf(&bridge,"pub(crate) fn lower_get_append_nil(owner: OwnerHandle, key: crate::go_memory::Slice<u8>) -> (crate::go_memory::Slice<u8>, Error) { crate::go_native_local_resource::with_local_resource_projected_ref(&owner, |projected_owner| crate::%s::%s(&projected_owner, &key)).expect(\"unsupported neutral nil-only lower owner\") }\n",e.packageName(projected.frame.Package),cr.LowerAdapter)
 for j,name:=range []string{"closed_error","missing_error","other_error"}{fmt.Fprintf(&bridge,"pub(crate) fn %s() -> Error { %s.with(|slot| slot.load()) }\n",name,e.symbol(roots[j].OriginalStore.Symbol))}
 bridge.WriteString("}\nfn main() { neutral_bridge::initialize(); neutral_driver::run(); }\n")
 root.WriteString(bridge.String())
 add("src/main.rs","compiler_generated_explicit_neutral_hand_driver_bridge",[]byte(root.String()))
 add("Cargo.toml","neutral_component_cargo_manifest",[]byte("[package]\nname = \"projected_get_neutral\"\nversion = \"0.0.0\"\nedition = \"2021\"\nautobins = false\n\n[[bin]]\nname = \"projected_get_neutral\"\npath = \"src/main.rs\"\n"))
 add("Cargo.lock","neutral_component_cargo_lock",[]byte("version = 4\n\n[[package]]\nname = \"projected_get_neutral\"\nversion = \"0.0.0\"\n"))
 receipt:=typedIRProjectedGetNeutralReceipt{Schema:"go2rust-neutral-projected-get-actual-emission/v1",Status:"actual_checked_two_original_get_methods_emitted_neutral_test_driver_not_executed",
  GeneratedOwner:pr,GeneratedChild:cr,Roots:roots,DirectLower:direct,Capacity:capacity,CanonicalIs:provider.IsCall,HandConstructionRetirement:true,HandDriver:true,HandLower:true,ExactIntermediateProbe:true,
  CanonicalStockScope:"exact_selected_canonical_errors_New_and_Is_embedded_runtime_only_no_full_ordinary_stock_assets"}
 for _,file:=range p.Files[1:]{if file.Path!=""&&len(file.Source)!=0{receipt.SourceFiles=append(receipt.SourceFiles,typedIRProjectedHasNeutralPhysicalRow{file.Path,typedIRManualDigest(file.Source),len(file.Source),"actual_checked_go_source"})}}
 sort.Slice(receipt.SourceFiles,func(i,j int)bool{return receipt.SourceFiles[i].Path<receipt.SourceFiles[j].Path})
 paths:=[]string{};for path:=range out{paths=append(paths,path)};sort.Strings(paths)
 for _,path:=range paths{if roles[path]==""{fail("missing exact physical output role",nil)};receipt.Files=append(receipt.Files,typedIRProjectedHasNeutralPhysicalRow{path,typedIRManualDigest(out[path]),len(out[path]),roles[path]})}
 raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{fail("actual component receipt",err)}
 add("go2rust-projected-get-neutral-emission.json","compiler_generated_neutral_component_receipt",append(raw,'\n'))
 if err:=p.checkSourceSnapshot();err!=nil{fail("final actual source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final actual selected canonical source dependency",err)}
 t.Logf("actual neutral projected Get emitted in-memory %d files, owner %s, child %s",len(out),pr.RustSHA256,cr.RustSHA256)
 // The normal component test has no external output side effect. The
 // explicit dedicated qualification step may supply one fresh path.
 dst:=os.Getenv("RG_PROJECTED_GET_NEUTRAL_OUT")
 if dst==""{return}
 if !filepath.IsAbs(dst)||filepath.Clean(dst)!=dst{fail("explicit fresh absolute component output",nil)}
 parentDir:=filepath.Dir(dst);physical,err:=filepath.EvalSymlinks(parentDir)
 if err!=nil||physical!=parentDir{fail("canonical physical component output parent",err)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh component output required",err)}
 stage,err:=os.MkdirTemp(parentDir,".projected-get-neutral-");if err!=nil{fail("fresh staging",err)}
 defer os.RemoveAll(stage)
 for path,data:=range out{
  target:=filepath.Join(stage,filepath.FromSlash(path))
  if err:=os.MkdirAll(filepath.Dir(target),0700);err!=nil{fail("stage component path",err)}
  if err:=os.WriteFile(target,data,0600);err!=nil{fail("stage component bytes",err)}
 }
 if err:=p.checkSourceSnapshot();err!=nil{fail("final physical checked source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final physical selected canonical source dependency",err)}
 if final,e:=typedIRArchivedNilByteSpreadCapacityFor(p,capacity.Maximum);e!=nil||!reflect.DeepEqual(final,capacity){fail("final physical pinned nil-spread capacity source",e)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh component destination changed",err)}
 if err:=os.Rename(stage,dst);err!=nil{fail("publish exact new neutral component",err)}
}
