package compiler

// Explicit neutral component-test emitter. The actual complete ordinary
// graph/CFG is observed first; only the two original checked generated
// methods and unrelated original singleton init frames are rendered.
// The constructor/retire/provider and driver are explicit trusted hand
// assets. This is not the normal CLI, archive route, or full main port.
import (
 "encoding/json"
 "example.invalid/go2rust/licenses"
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "sort"
 "strings"
 "testing"
)

type typedIRProjectedHasNeutralPhysicalRow struct{
 Path string `json:"path"`
 SHA256 string `json:"sha256"`
 Bytes int `json:"bytes"`
 Role string `json:"role"`
}
type typedIRProjectedHasNeutralReceipt struct{
 Schema string `json:"schema"`
 Status string `json:"status"`
 GeneratedOwner *typedIRProjectedGuardedOwnerRustReceipt `json:"actual_generated_owner"`
 GeneratedChild *typedIRProjectedChildRustReceipt `json:"actual_generated_child"`
 Roots []*typedIRArchivedCheckedSingletonErrorIR `json:"actual_selected_original_singleton_roots"`
 MissingComparison *typedIRArchivedCheckedSingletonErrorIR `json:"actual_missing_identity_comparison"`
 GeneratedMain bool `json:"generated_original_main"`
 HandConstructionRetirement bool `json:"explicit_hand_construction_and_retirement"`
 HandDriver bool `json:"explicit_hand_observation_driver"`
 HandLower bool `json:"explicit_hand_lower_projected_result"`
 OriginalUnenteredEffectsExecuted bool `json:"original_unentered_effects_executed"`
 RustExecuted bool `json:"rust_executed_by_compiler_test"`
 UniversalEquivalence bool `json:"universal_equivalence"`
 CanonicalStockScope string `json:"canonical_stock_scope"`
 FullOrdinaryStockAssets bool `json:"full_ordinary_stock_assets"`
 SourceFiles []typedIRProjectedHasNeutralPhysicalRow `json:"actual_checked_source_files"`
 Files []typedIRProjectedHasNeutralPhysicalRow `json:"physical_emitted_files"`
}

func typedIRProjectedHasNeutralCompile(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,
 guarded *typedIRArchivedGuardedOwnerProjectionIR,projected *typedIRArchivedProjectedResultFieldIR,
 missing,other,closed,comparison *typedIRArchivedCheckedSingletonErrorIR){
 t.Helper()
 fail:=func(where string,e error){t.Helper();t.Fatalf("neutral projected Has actual emission %s: %v",where,e)}
 if p==nil||b==nil||b.Program!=p||guarded==nil||projected==nil||guarded.program!=p||projected.program!=p||
 guarded.bindings!=b||projected.bindings!=b||comparison==nil||comparison.source!=p||comparison.program!=p||comparison.bindings!=b||
 comparison.projection!=projected||missing==nil||comparison.checked!=missing.checked||comparison.OriginalStore.Symbol!=missing.OriginalStore.Symbol{
  fail("same actual ordinary source/CFG/root credentials",nil)
 }
 roots:=[]*typedIRArchivedCheckedSingletonErrorIR{missing,other,closed}
 for j,r:=range roots{
  if r==nil||r.checked==nil||r.source!=p||r.program!=p||r.bindings!=b||
   r.Status!="checked_actual_ordinary_neutral_singleton_store_ir_only_no_provider_authority"||r.OriginalStore.Symbol==0{fail("exact original singleton root token",nil)}
  for _,old:=range roots[:j]{if old.checked.variable==r.checked.variable||old.OriginalStore.Symbol==r.OriginalStore.Symbol{fail("distinct original identity roles",nil)}}
 }
 if closed.checked.variable!=guarded.checked.SourceGuard.errorRoot{fail("same original closed source error identity",nil)}
 provider,err:=typedIRProjectedHasNeutralErrorProviderFor(p,b,roots);if err!=nil{fail("actual canonical singleton stock source/provider",err)}
 if provider==nil||provider.planner==nil||provider.stock==nil||provider.planner.stock!=provider.stock||!provider.stock.matches(p,provider.planner)||len(provider.stock.initializationActions())!=0||
  provider.Status!="checked_actual_ordinary_neutral_selected_canonical_error_constructor_sites_only_no_emitter_authority"||
  provider.program!=p||provider.bindings!=b||provider.constructor==nil||provider.constructor.source==nil||provider.dependency==nil||provider.constructor.source.graph!=provider.dependency||
  len(provider.roots)!=len(roots)||len(provider.Calls)!=len(roots){fail("exact scoped canonical stock provider",nil)}
 for j,r:=range roots{if provider.roots[j]!=r{fail("same exact selected canonical error root pointers",nil)}}
 // The full ordinary stock asset writer is intentionally NOT this
 // bounded component's provider transaction: it requires unrelated
 // runtime target, wrapping and package startup receipts. The common
 // typed errors.New renderer calls the embedded go_interface_std
 // new_text_error implementation, already included below, as in the
 // separately qualified specialized original observer emitter.
 // Recompute the exact complete selected constructor census, not a
 // fabricated empty ordinary startup receipt or a provider waiver.
 emptyScoped:=&preparedTypedIRStock{program:p,owner:provider.planner,bindings:b,profile:p.StockProfile}
 if !reflect.DeepEqual(provider.stock,emptyScoped){fail("unexpected other prepared stock provider or startup asset",nil)}
 freshProvider,err:=typedIRProjectedHasNeutralErrorProviderFor(p,b,roots)
 if err!=nil{fail("rederive exact selected canonical error source/provider",err)}
 if freshProvider==nil||freshProvider.Status!=provider.Status||freshProvider.program!=p||freshProvider.bindings!=b||
  freshProvider.planner==nil||freshProvider.stock==nil||!freshProvider.stock.matches(p,freshProvider.planner)||
  freshProvider.constructor==nil||freshProvider.constructor.source==nil||freshProvider.dependency==nil||
  freshProvider.constructor.source.graph!=freshProvider.dependency||
  freshProvider.constructor.exportedNew!=provider.constructor.exportedNew||freshProvider.constructor.method!=provider.constructor.method||
  !reflect.DeepEqual(freshProvider.Roots,provider.Roots)||!reflect.DeepEqual(freshProvider.Calls,provider.Calls)||len(freshProvider.roots)!=len(roots)||
  len(freshProvider.stock.initializationActions())!=0||
  !reflect.DeepEqual(freshProvider.stock,&preparedTypedIRStock{program:p,owner:freshProvider.planner,bindings:b,profile:p.StockProfile}){
  fail("different rederived actual selected error constructor/call receipt",nil)
 }
 for j,r:=range roots{if freshProvider.roots[j]!=r{fail("different rederived exact source root pointer",nil)}}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("actual canonical error source dependency",err)}
 if err:=freshProvider.dependency.revalidateSource();err!=nil{fail("rederived canonical error source dependency",err)}
 e:=irRustEmitter{p:p,interfaces:provider.planner}
 // Check independent selected renderers, original root initializer
 // frames and scalar/type layout before refusing; one actual q/p and
 // no source/native rerun or output publication if any check fails.
 diagnostics:=[]string{}
 record:=func(label string,er error){if er!=nil{diagnostics=append(diagnostics,label+": "+er.Error())}}
 parent,pr,ownerErr:=typedIRProjectedGuardedOwnerRustFor(e,guarded,"neutral_hand","State",true);record("actual owner IR renderer",ownerErr)
 child,cr,childErr:=typedIRProjectedChildRustFor(e,guarded,projected,"neutral_hand","State","neutral_hand","projected_lookup","EntryFlagsLookup",256,
  typedIRProjectedChildRustRoot{missing.checked.variable,missing.OriginalStore.Symbol},
  typedIRProjectedChildRustRoot{other.checked.variable,other.OriginalStore.Symbol},true);record("actual projected child common IR renderer",childErr)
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
 if !reflect.DeepEqual(out["src/go_interface_std.rs"],typedIRInterfaceStdRuntime){fail("same embedded canonical error constructor runtime",nil)}
 license,patents:=licenses.Go1263();add("LICENSE-Go","compiler_runtime_license",license);add("PATENTS-Go","compiler_runtime_license",patents)
 handRoot:="../../testdata/typed_ir/projected_has_neutral"
 for _,row:=range []struct{file,sha string}{
  {"neutral_hand.rs","33e7b9896769cb62fbec97f0513d0b62fee41ff28400a03a755254d69f7da2ba"},
  {"neutral_driver.rs","81a298a2571fe3da1acccdf9fcfe52dffe19fd79a7df1879e792ffaac6998f2f"},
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
 fmt.Fprintf(&bridge,"pub(crate) fn owner_has(owner: OwnerHandle, key: crate::go_memory::Slice<u8>) -> (bool, Error) { %s(owner, key) }\n",e.symbol(guarded.frame.Symbol))
 for j,name:=range []string{"missing_error","other_error","closed_error"}{fmt.Fprintf(&bridge,"pub(crate) fn %s() -> Error { %s.with(|slot| slot.load()) }\n",name,e.symbol(roots[j].OriginalStore.Symbol))}
 bridge.WriteString("}\nfn main() { neutral_bridge::initialize(); neutral_driver::run(); }\n")
 root.WriteString(bridge.String())
 add("src/main.rs","compiler_generated_explicit_neutral_hand_driver_bridge",[]byte(root.String()))
 add("Cargo.toml","neutral_component_cargo_manifest",[]byte("[package]\nname = \"projected_has_neutral\"\nversion = \"0.0.0\"\nedition = \"2021\"\nautobins = false\n\n[[bin]]\nname = \"projected_has_neutral\"\npath = \"src/main.rs\"\n"))
 add("Cargo.lock","neutral_component_cargo_lock",[]byte("version = 4\n\n[[package]]\nname = \"projected_has_neutral\"\nversion = \"0.0.0\"\n"))
 receipt:=typedIRProjectedHasNeutralReceipt{Schema:"go2rust-neutral-projected-has-actual-emission/v1",Status:"actual_checked_two_original_methods_emitted_neutral_test_driver_not_executed",
  GeneratedOwner:pr,GeneratedChild:cr,Roots:roots,MissingComparison:comparison,HandConstructionRetirement:true,HandDriver:true,HandLower:true,
  CanonicalStockScope:"exact_selected_canonical_errors_New_embedded_runtime_only_no_full_ordinary_stock_assets"}
 for _,file:=range p.Files[1:]{if file.Path!=""&&len(file.Source)!=0{receipt.SourceFiles=append(receipt.SourceFiles,typedIRProjectedHasNeutralPhysicalRow{file.Path,typedIRManualDigest(file.Source),len(file.Source),"actual_checked_go_source"})}}
 sort.Slice(receipt.SourceFiles,func(i,j int)bool{return receipt.SourceFiles[i].Path<receipt.SourceFiles[j].Path})
 paths:=[]string{};for path:=range out{paths=append(paths,path)};sort.Strings(paths)
 for _,path:=range paths{if roles[path]==""{fail("missing exact physical output role",nil)};receipt.Files=append(receipt.Files,typedIRProjectedHasNeutralPhysicalRow{path,typedIRManualDigest(out[path]),len(out[path]),roles[path]})}
 raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{fail("actual component receipt",err)}
 add("go2rust-projected-has-neutral-emission.json","compiler_generated_neutral_component_receipt",append(raw,'\n'))
 if err:=p.checkSourceSnapshot();err!=nil{fail("final actual source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final actual selected canonical source dependency",err)}
 t.Logf("actual neutral projected Has emitted in-memory %d files, owner %s, child %s",len(out),pr.RustSHA256,cr.RustSHA256)
 // The normal component test has no external output side effect. The
 // explicit dedicated qualification step may supply one fresh path.
 dst:=os.Getenv("RG_PROJECTED_HAS_NEUTRAL_OUT")
 if dst==""{return}
 if !filepath.IsAbs(dst)||filepath.Clean(dst)!=dst{fail("explicit fresh absolute component output",nil)}
 parentDir:=filepath.Dir(dst);physical,err:=filepath.EvalSymlinks(parentDir)
 if err!=nil||physical!=parentDir{fail("canonical physical component output parent",err)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh component output required",err)}
 stage,err:=os.MkdirTemp(parentDir,".projected-has-neutral-");if err!=nil{fail("fresh staging",err)}
 defer os.RemoveAll(stage)
 for path,data:=range out{
  target:=filepath.Join(stage,filepath.FromSlash(path))
  if err:=os.MkdirAll(filepath.Dir(target),0700);err!=nil{fail("stage component path",err)}
  if err:=os.WriteFile(target,data,0600);err!=nil{fail("stage component bytes",err)}
 }
 if err:=p.checkSourceSnapshot();err!=nil{fail("final physical checked source snapshot",err)}
 if err:=provider.dependency.revalidateSource();err!=nil{fail("final physical selected canonical source dependency",err)}
 if _,err:=os.Lstat(dst);!os.IsNotExist(err){fail("fresh component destination changed",err)}
 if err:=os.Rename(stage,dst);err!=nil{fail("publish exact new neutral component",err)}
}
