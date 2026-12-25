package compiler

// A separate source-only census of original opaque selected stock
// startup owners using exact *retained native source snapshot* file
// pins. It authenticates the current selected SDK physical Go files;
// never creates a callable provider, runtime action or package omission.
import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "go/parser"
    "go/token"
    "os"
    "io"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

type typedIROwnedArchivedRetainedStockSnapshotFile struct {
    Name string `json:"name"`
    Role string `json:"role"`
    Physical string `json:"physical"`
    SHA string `json:"sha256"`
    Bytes int64 `json:"bytes"`
}
type typedIROwnedArchivedRetainedStockSnapshotPackage struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Dir string `json:"dir"`
    ModulePath string `json:"module_path"`
    ModuleVersion string `json:"module_version"`
    ModuleSum string `json:"module_sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    Files []typedIROwnedArchivedRetainedStockSnapshotFile `json:"files"`
    ExportPath string `json:"export_path"`
    ExportSHA string `json:"export_sha256"`
    Imports []string `json:"imports"`
    ImportMap map[string]string `json:"import_map"`
}
type typedIROwnedArchivedRetainedStockSnapshot struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Main string `json:"main"`
    Packages []typedIROwnedArchivedRetainedStockSnapshotPackage `json:"packages"`
}

type typedIROwnedArchivedStockLocalSite struct {
    File string `json:"go_file"`
    Offset int `json:"physical_offset"`
    Kind string `json:"kind"`
    Name string `json:"name"`
}
type typedIROwnedArchivedStockLocalSourceReceipt struct {
    Original typedIROwnedArchivedStartupOpaqueDisposition `json:"original_opaque_owner"`
    Status string `json:"status_no_execution_or_omission_authority"`
    Failure string `json:"failure,omitempty"`
    SelectedGoFiles []string `json:"authenticated_selected_go_files,omitempty"`
    CompiledGoFiles []string `json:"authenticated_compiled_go_files,omitempty"`
    IgnoredGoFiles []string `json:"authenticated_ignored_production_go_files,omitempty"`
    SourceSHA map[string]string `json:"authenticated_production_sha256,omitempty"`
    PhysicalSourceFiles []typedIROwnedArchivedRetainedStockSnapshotFile `json:"authenticated_original_physical_source_files,omitempty"`
    NativeExportSHA string `json:"authenticated_original_selected_export_sha256,omitempty"`
    PhysicalSourceAuthenticated bool `json:"actual_original_selected_source_export_physical_custody,omitempty"`
    DirectDependencies []string `json:"actual_direct_stock_source_dependencies,omitempty"`
    LocalSites []typedIROwnedArchivedStockLocalSite `json:"actual_stock_source_local_sites,omitempty"`
    Blockers []typedIROwnedArchivedStockLocalSite `json:"unmodeled_stock_source_blockers,omitempty"`
    LocalValueEffects *typedIROwnedArchivedStockLocalValueEffects `json:"actual_checked_local_source_value_effects,omitempty"`
    LocalValueEffectsFailure string `json:"local_source_value_effect_census_failure,omitempty"`
    CheckedSourceInitOrder bool `json:"actual_private_stock_source_typechecked_initorder"`
    InitializerCount int `json:"actual_checked_stock_variable_initializers"`
    ExplicitInitCount int `json:"actual_checked_stock_explicit_init_functions"`
    NoLocalKnownDirectiveCandidate bool `json:"exact_checked_known_compile_only_directives_no_local_startup_candidate,omitempty"`
    NoLocalKnownDirectiveFailure string `json:"known_compile_only_directives_no_local_startup_refusal,omitempty"`
    BuiltinPseudoNoNativeStartupCandidate bool `json:"exact_builtin_pseudo_no_native_startup_candidate,omitempty"`
    NoLocalWorkCandidate bool `json:"exact_selected_source_no_local_work_candidate"`
}
type typedIROwnedArchivedStockLocalSourceCensus struct {
    Status string `json:"status"`
    RetainedSnapshotSHA string `json:"retained_original_source_snapshot_sha256"`
    Rows []typedIROwnedArchivedStockLocalSourceReceipt `json:"all_original_opaque_startup_rows"`
    AuthenticatedSourceOwners int `json:"authenticated_current_stock_source_owner_count"`
    CheckedSourceOwners int `json:"actual_private_source_typechecked_owner_count"`
    LocalNoWorkCandidates int `json:"local_no_work_source_candidate_count"`
    SourceRefusedOwners int `json:"source_refused_or_unprobed_owner_count"`
    ExecutionAuthority bool `json:"execution_authority"`
    OmissionAuthority bool `json:"omission_authority"`
}

func typedIROwnedArchivedRetainedStockSnapshotDecode(raw []byte,sha string)(*typedIROwnedArchivedRetainedStockSnapshot,error){
    fail:=func()(*typedIROwnedArchivedRetainedStockSnapshot,error){return nil,fmt.Errorf("different exact retained original stock source snapshot")}
    if len(raw)==0||len(raw)>4<<20||!typedIRManualCanonicalDigest(sha)||typedIRManualDigest(raw)!=sha{return fail()}
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
    if _,err:=d.Token();err!=io.EOF{return fail()}
    top,err:=typedIRDependencyCapsuleKeys(raw,"schema","root","main","packages");if err!=nil{return nil,err}
    var rows []json.RawMessage
    if err=json.Unmarshal(top["packages"],&rows);err!=nil||len(rows)==0||len(rows)>512{return fail()}
    for _,raw:=range rows{
        fields,e:=typedIRDependencyCapsuleKeys(raw,"path","name","dir","module_path","module_version","module_sum","go_mod_sum","go_mod_sha256","go_version",
            "go_files","compiled_go_files","files","export_path","export_sha256","imports","import_map");if e!=nil{return nil,e}
        if e=typedIRDependencyCapsuleArray(fields["files"],"name","role","physical","sha256","bytes");e!=nil{return nil,e}
    }
    var out typedIROwnedArchivedRetainedStockSnapshot
    dec:=json.NewDecoder(bytes.NewReader(raw));dec.DisallowUnknownFields()
    if err=dec.Decode(&out);err!=nil{return nil,err}
    if out.Schema!="go2rust-dependency-capsules/source-snapshot-v1"||out.Root==""||out.Main==""||len(out.Packages)==0{return fail()}
    return &out,nil
}

// Physical original source/export custody, separate from semantic local
// effect proof. Rejoin the exact selected Go-list role groups used by
// the retained original native source snapshot. Foreign text/objects
// remain source bytes only; no assembler, linkage, provider or effect
// authority is inferred.
func typedIROwnedArchivedStockPhysicalCustody(profile *typedIRStockProfile,current typedIRSelectedListPackage,
    old typedIROwnedArchivedRetainedStockSnapshotPackage,row *typedIROwnedArchivedStockLocalSourceReceipt,
    totalSource,totalExport *int64)error{
    fail:=func(detail string)error{return fmt.Errorf("different exact retained/current stock physical source custody %s: %s",old.Path,detail)}
    if profile==nil||row==nil||totalSource==nil||totalExport==nil||old.Path!=current.ImportPath||
        old.Dir!=current.Dir||old.Name!=current.Name||current.Export!=old.ExportPath||len(current.CgoFiles)!=0{return fail("actual selected metadata")}
    root,e:=filepath.EvalSymlinks(profile.GoRoot);if e!=nil{return e}
    directory:=filepath.Join(root,"src",filepath.FromSlash(old.Path))
    actual,e:=filepath.EvalSymlinks(old.Dir);if e!=nil||actual!=directory{return fail("canonical actual stock directory")}
    canonical,e:=filepath.EvalSymlinks(directory);if e!=nil||canonical!=directory{return fail("canonical physical SDK package")}
    validName:=func(name string)bool{
        return name!=""&&name!="."&&!filepath.IsAbs(name)&&filepath.Clean(name)==name&&name!=".."&&
            !strings.HasPrefix(name,".."+string(filepath.Separator))&&!strings.ContainsAny(name,"\\\r\n\x00")
    }
    expected:=map[string]string{}
    groups:=[]struct{role string;names []string}{
        {"go",current.GoFiles},{"ignored_go",current.IgnoredGoFiles},{"assembly",current.SFiles},
        {"header",current.HFiles},{"c",current.CFiles},{"cxx",current.CXXFiles},{"objc",current.MFiles},
        {"fortran",current.FFiles},{"swig",current.SwigFiles},{"swigcxx",current.SwigCXXFiles},
        {"syso",current.SysoFiles},{"embed",current.EmbedFiles},{"ignored_other",current.IgnoredOtherFiles},
    }
    for _,group:=range groups{for _,name:=range group.names{
        if group.role=="ignored_go"&&strings.HasSuffix(name,"_test.go"){continue}
        if !validName(name)||expected[name]!=""{return fail("unique actual selected physical file role")}
        expected[name]=group.role
    }}
    compiled,e:=typedIRStockInventoryNames(old.Dir,current.CompiledGoFiles,true);if e!=nil{return e}
    if !reflect.DeepEqual(current.GoFiles,old.GoFiles)||!typedIRStockInventorySameSet(compiled,old.CompiledGoFiles)||
        len(expected)!=len(old.Files){return fail("exact selected and independently compiled source roster")}
    imports:=[]string{}
    for _,name:=range current.Imports{if to,ok:=current.ImportMap[name];ok{name=to};imports=append(imports,name)}
    if !typedIRStockInventorySameSet(imports,old.Imports)||len(current.ImportMap)!=len(old.ImportMap){return fail("exact original direct dependencies")}
    for key,value:=range current.ImportMap{if old.ImportMap[key]!=value{return fail("exact original checked import map")}}
    for _,f:=range old.Files{
        if !validName(f.Name)||expected[f.Name]!=f.Role||f.Physical!=filepath.Join(old.Dir,f.Name)||f.Bytes<0||f.Bytes>32<<20||
            !typedIRManualCanonicalDigest(f.SHA){return fail("exact original selected physical file row")}
        physical:=filepath.Join(directory,f.Name);now,e:=filepath.EvalSymlinks(f.Physical)
        if e!=nil||now!=physical{return fail("different canonical selected physical file")}
        fi,e:=os.Lstat(physical);if e!=nil||!fi.Mode().IsRegular()||fi.Size()!=f.Bytes{return fail("exact regular selected source file")}
        raw,e:=os.ReadFile(physical);if e!=nil||int64(len(raw))!=f.Bytes||typedIRManualDigest(raw)!=f.SHA{return fail("actual selected original physical file digest")}
        *totalSource+=f.Bytes;if *totalSource>256<<20{return fail("bounded total original stock source bytes")}
        delete(expected,f.Name)
        row.PhysicalSourceFiles=append(row.PhysicalSourceFiles,f)
    }
    if len(expected)!=0{return fail("complete selected physical source roster")}
    if old.Path=="unsafe"{
        if old.ExportPath!=""||old.ExportSHA!=""{return fail("canonical built-in pseudo-package has no native export")}
    }else{
        if old.ExportPath==""||!filepath.IsAbs(old.ExportPath)||filepath.Clean(old.ExportPath)!=old.ExportPath||
            !typedIRManualCanonicalDigest(old.ExportSHA){return fail("exact selected retained native export row")}
        physical,e:=filepath.EvalSymlinks(old.ExportPath);if e!=nil||physical!=old.ExportPath{return fail("canonical retained/current native export")}
        fi,e:=os.Lstat(physical);if e!=nil||!fi.Mode().IsRegular()||fi.Size()<=0||fi.Size()>128<<20{return fail("bounded actual regular native export")}
        file,e:=os.Open(physical);if e!=nil{return e}
        digest:=sha256.New();n,e:=io.Copy(digest,io.LimitReader(file,fi.Size()+1));closeErr:=file.Close()
        if e!=nil||closeErr!=nil||n!=fi.Size()||fmt.Sprintf("%x",digest.Sum(nil))!=old.ExportSHA{return fail("different actual selected original native export bytes")}
        *totalExport+=n;if *totalExport>1<<30{return fail("bounded total original selected native exports")}
        row.NativeExportSHA=old.ExportSHA
    }
    row.PhysicalSourceAuthenticated=true
    return nil
}

func typedIROwnedArchivedStockLocalSourceCensusFor(source *IRProgram,dynamic *typedIROwnedV12EntryDynamicReport,
    snapshotRaw []byte,snapshotSHA string,providers ...*typedIROwnedArchivedCombinedErrorPlan)(*typedIROwnedArchivedStockLocalSourceCensus,error){
    fail:=func(reason string)(*typedIROwnedArchivedStockLocalSourceCensus,error){return nil,fmt.Errorf("unproved original stock local startup source census: %s",reason)}
    if source==nil||source.Compiler==nil||source.archiveSource==nil||source.archiveSource.graph==nil||
        dynamic==nil||dynamic.Status!="actual_provisional_dynamic_combined_cfg_bound_not_executable"||dynamic.IR==nil||
        dynamic.IR.Status!="complete_combined_cfg_observation_not_execution"||dynamic.IR.bindings==nil||dynamic.IR.bindings.Graph==nil{return fail("actual complete same combined source and IR")}
    p:=dynamic.IR.scratch;q:=dynamic.planner
    if p==nil||q==nil||q.program!=p||p.Compiler!=source.Compiler||p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||
        p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"{return fail("actual pinned same compiler SDK/stock profile")}
    cut:=dynamic.IR.bindings.Graph.archiveCutObservation
    if cut==nil||cut.combinedStartup==nil||cut.combinedStartup.disposition==nil||
        cut.combinedStartup.disposition.program!=source||cut.combinedStartup.disposition.executionReady{return fail("actual complete original source-only opaque owner plan")}
    if len(providers)>1{return fail("one exact optional canonical source error provider")}
    if len(providers)==1{
        proof:=providers[0]
        if proof==nil||proof.source!=source||proof.program!=p||proof.bindings!=dynamic.IR.bindings||proof.planner!=q||
            proof.constructor==nil||proof.dependency==nil||proof.constructor.source==nil||proof.constructor.source.graph!=proof.dependency{
            return fail("exact same current canonical source constructor operation proof")
        }
        if err:=proof.dependency.revalidateSource();err!=nil{return nil,err}
    }
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    snapshot,err:=typedIROwnedArchivedRetainedStockSnapshotDecode(snapshotRaw,snapshotSHA);if err!=nil{return nil,err}
    if snapshot.Root!=source.Compiler.root||snapshot.Main!=source.archiveSource.graph.main||len(snapshot.Packages)!=len(source.archiveSource.rows){
        return fail("same exact retained native source/package roster")
    }
    byPath:=map[string]typedIROwnedArchivedRetainedStockSnapshotPackage{}
    selected:=map[string]typedIRSelectedListPackage{}
    for _,r:=range source.archiveSource.rows{if r.ImportPath==""||selected[r.ImportPath].ImportPath!=""{return fail("unique current original selected package roster")};selected[r.ImportPath]=r}
    for _,r:=range snapshot.Packages{
        actual,ok:=selected[r.Path]
        if !ok||r.Path==""||byPath[r.Path].Path!=""||actual.Name!=r.Name||actual.Dir!=r.Dir{return fail("exact retained/current selected package metadata")}
        byPath[r.Path]=r
    }
    out:=&typedIROwnedArchivedStockLocalSourceCensus{Status:"actual_original_opaque_owner_local_stock_source_candidates_no_runtime_or_omission_authority",
        RetainedSnapshotSHA:snapshotSHA,Rows:[]typedIROwnedArchivedStockLocalSourceReceipt{}}
    // A private source dependency graph, not installed in the current
    // stock runtime action/provider registry.
    g:=&typedIRStockDependencyGraph{program:p,planner:q,profile:p.StockProfile,
        specs:map[string]typedIRStockInventorySpec{},owners:map[string]*types.Package{},
        nodes:map[string]*typedIRStockStartupSourceNode{},unresolved:map[string]*types.Package{}}
    seen:=map[string]bool{}
    var stockSourceBytes,retainedSourceBytes,retainedExportBytes int64
    for _,owner:=range cut.combinedStartup.disposition.OpaqueOwners{
        row:=typedIROwnedArchivedStockLocalSourceReceipt{Original:owner,Status:"original_opaque_owner_local_source_unprobed"}
        if seen[owner.Package]||owner.Disposition!="retained_opaque_original_startup_effect_unprobed"{return fail("actual unique original opaque owner")}
        seen[owner.Package]=true
        old,found:=byPath[owner.Package];current,ok:=selected[owner.Package]
        if !found||!ok||!current.Standard||!current.Goroot||!current.DepOnly||current.ForTest!=""||
            old.ModulePath!=""||old.ModuleVersion!=""||old.ModuleSum!=""||old.GoModSum!=""||old.GoModSHA!=""||
            old.GoVersion!="go1.26.3"||old.Dir!=filepath.Join(p.StockProfile.GoRoot,"src",filepath.FromSlash(owner.Package)){
            return fail("exact original stock package source metadata")
        }
        meta,observed:=p.StockProfile.packages[owner.Package]
        if !observed||!p.StockPaths[owner.Package]{
            row.Failure="stock owner absent from current combined stock profile"
            out.SourceRefusedOwners++;out.Rows=append(out.Rows,row);continue
        }
        if !reflect.DeepEqual(current.GoPackage,meta){return fail("different actual current selected stock package metadata")}
        if e:=typedIROwnedArchivedStockPhysicalCustody(p.StockProfile,current,old,&row,&retainedSourceBytes,&retainedExportBytes);e!=nil{return nil,e}
        if owner.Package=="unsafe"{
            // Canonical language pseudo-package has no runtime package
            // init or native export. This is not a permission to lower
            // an unsafe operation, nor a general missing-export waiver.
            if current.Name!="unsafe"||current.Export!=""||owner.SelectedExportPresent||old.ExportPath!=""||old.ExportSHA!=""||
                len(current.SFiles)+len(current.CgoFiles)+len(current.CFiles)+len(current.CXXFiles)+len(current.MFiles)+len(current.HFiles)+
                len(current.FFiles)+len(current.SwigFiles)+len(current.SwigCXXFiles)+len(current.SysoFiles)+len(current.EmbedFiles)+len(current.EmbedPatterns)!=0||
                len(current.Imports)!=0||len(old.Imports)!=0||len(current.ImportMap)!=0||len(old.ImportMap)!=0{
                return fail("actual canonical built-in unsafe pseudo-package metadata")
            }
            canonical,e:=g.canonicalOwner(owner.Package)
            if e!=nil||canonical!=types.Unsafe{return fail("actual canonical checked language unsafe identity")}
            goFiles,e:=typedIRStockInventoryNames(old.Dir,current.GoFiles,false);if e!=nil{return nil,e}
            compiled,e:=typedIRStockInventoryNames(old.Dir,current.CompiledGoFiles,true);if e!=nil{return nil,e}
            if len(goFiles)!=1||goFiles[0]!="unsafe.go"||!reflect.DeepEqual(goFiles,old.GoFiles)||
                !typedIRStockInventorySameSet(compiled,old.CompiledGoFiles)||len(compiled)>1||
                len(compiled)==1&&compiled[0]!="unsafe.go"{return fail("exact built-in pseudo-package source selection")}
            var pin *typedIROwnedArchivedRetainedStockSnapshotFile
            for i:=range old.Files{
                f:=&old.Files[i]
                if f.Role=="go"||f.Role=="ignored_go"{
                    if pin!=nil||f.Role!="go"||f.Name!="unsafe.go"||f.Physical!=filepath.Join(old.Dir,f.Name)||
                        !typedIRManualCanonicalDigest(f.SHA)||f.Bytes<=0||f.Bytes>1<<20{return fail("exact retained built-in pseudo-package production file")}
                    pin=f
                }
            }
            if pin==nil{return fail("missing retained built-in pseudo-package source")}
            root,e:=filepath.EvalSymlinks(p.StockProfile.GoRoot);if e!=nil{return nil,e}
            physical:=filepath.Join(root,"src","unsafe","unsafe.go")
            actual,e:=filepath.EvalSymlinks(pin.Physical);if e!=nil||actual!=physical{return fail("canonical current built-in pseudo-package physical source")}
            fi,e:=os.Lstat(physical);if e!=nil||!fi.Mode().IsRegular()||fi.Size()!=pin.Bytes{return fail("exact regular current built-in pseudo-package source")}
            raw,e:=os.ReadFile(physical);if e!=nil||int64(len(raw))!=pin.Bytes||typedIRManualDigest(raw)!=pin.SHA{return fail("different retained/current built-in pseudo-package source")}
            file,e:=parser.ParseFile(token.NewFileSet(),physical,raw,parser.ParseComments)
            if e!=nil||file==nil||file.Name.Name!="unsafe"||len(file.Imports)!=0{return fail("actual selected pseudo-package source syntax")}
            for _,decl:=range file.Decls{
                switch d:=decl.(type){
                case *ast.GenDecl:if d.Tok!=token.TYPE&&d.Tok!=token.CONST{return fail("unexpected built-in pseudo-package local startup declaration")}
                case *ast.FuncDecl:if d.Body!=nil||d.Recv!=nil||d.Name==nil||d.Name.Name=="init"{return fail("unexpected built-in pseudo-package source body")}
                default:return fail("unexpected built-in pseudo-package declaration")
                }
            }
            row.SelectedGoFiles=goFiles;row.CompiledGoFiles=compiled;row.SourceSHA=map[string]string{"unsafe.go":pin.SHA}
            row.BuiltinPseudoNoNativeStartupCandidate=true
            row.Status="actual_canonical_builtin_pseudo_package_no_native_startup_action_candidate_no_operation_authority"
            out.AuthenticatedSourceOwners++;out.Rows=append(out.Rows,row);continue
        }
        if len(current.SFiles)+len(current.CgoFiles)+len(current.CFiles)+len(current.CXXFiles)+len(current.MFiles)+len(current.HFiles)+
            len(current.FFiles)+len(current.SwigFiles)+len(current.SwigCXXFiles)+len(current.SysoFiles)+len(current.EmbedFiles)+len(current.EmbedPatterns)!=0{
            row.Failure="selected stock foreign/embedded/pseudo-package source effect outside pure-Go local inventory scope"
            out.SourceRefusedOwners++;out.Rows=append(out.Rows,row);continue
        }
        selectedNames,e:=typedIRStockInventoryNames(old.Dir,current.GoFiles,false);if e!=nil{return nil,e}
        compiledNames,e:=typedIRStockInventoryNames(old.Dir,current.CompiledGoFiles,true);if e!=nil{return nil,e}
        if !reflect.DeepEqual(selectedNames,old.GoFiles)||!reflect.DeepEqual(compiledNames,old.CompiledGoFiles){
            return fail("different retained/current stock Go/Compiled source metadata")
        }
        expectedImports:=[]string{}
        for _,name:=range current.Imports{actual:=name;if to,ok:=current.ImportMap[name];ok{actual=to};expectedImports=append(expectedImports,actual)}
        if !reflect.DeepEqual(expectedImports,old.Imports)||!reflect.DeepEqual(current.ImportMap,old.ImportMap){
            // Empty lists/maps may be encoded nil vs empty by the Go
            // driver; compare exact elements, not representation.
            if !typedIRStockInventorySameSet(expectedImports,old.Imports)||len(current.ImportMap)!=len(old.ImportMap){return fail("different retained/current selected direct stock dependencies")}
            for k,v:=range current.ImportMap{if old.ImportMap[k]!=v{return fail("different retained/current selected stock import map")}}
        }
        spec:=typedIRStockInventorySpec{path:owner.Package,name:old.Name,selected:append([]string(nil),selectedNames...),sources:map[string]string{}}
        for _,f:=range old.Files{
            if f.Role!="go"&&f.Role!="ignored_go"{continue}
            if !typedIRStockInventoryName(f.Name)||f.Physical!=filepath.Join(old.Dir,f.Name)||!typedIRManualCanonicalDigest(f.SHA)||
                f.Bytes<=0||f.Bytes>16<<20||spec.sources[f.Name]!=""{return fail("exact retained stock production file source pin")}
            stockSourceBytes+=f.Bytes;if stockSourceBytes>128<<20{return fail("bounded actual retained stock source inventory byte count")}
            spec.sources[f.Name]=f.SHA
        }
        // The exact existing inventory verifier compares current
        // selected Go and independently compiled files and all
        // ignored non-test production source pins physically.
        g.specs[owner.Package]=typedIRStockStartupCopySpec(spec)
        canonical,e:=g.canonicalOwner(owner.Package)
        if e!=nil{row.Failure=e.Error();out.SourceRefusedOwners++;out.Rows=append(out.Rows,row);continue}
        node,e:=g.sourceNode(canonical,spec)
        if e!=nil{row.Failure=e.Error();out.SourceRefusedOwners++;out.Rows=append(out.Rows,row);continue}
        if node==nil||node.owner!=canonical||node.inventory==nil||node.inventory.profile!=p.StockProfile{return fail("actual authenticated selected source inventory")}
        g.nodes[owner.Package]=node
        out.AuthenticatedSourceOwners++
        row.SourceSHA=map[string]string{}
        for file,sha:=range node.spec.sources{row.SourceSHA[file]=sha}
        split:=func(order string)[]string{if order==""{return []string{}};return strings.Split(order,"\x00")}
        row.SelectedGoFiles=split(node.inventory.goOrder);row.CompiledGoFiles=split(node.inventory.compiledOrder);row.IgnoredGoFiles=split(node.inventory.ignoredOrder)
        for _,dep:=range node.deps{row.DirectDependencies=append(row.DirectDependencies,dep.Path())}
        sort.Strings(row.DirectDependencies)
        for _,site:=range node.local{row.LocalSites=append(row.LocalSites,typedIROwnedArchivedStockLocalSite{site.file,site.offset,site.kind,site.name})}
        for _,site:=range node.blockers{row.Blockers=append(row.Blockers,typedIROwnedArchivedStockLocalSite{site.file,site.offset,site.kind,site.name})}
        row.Status="actual_authenticated_selected_stock_source_local_effects_unresolved"
        if len(node.blockers)==0{
            // Typecheck actual private selected stock source against the
            // canonical selected imported package identities; never
            // install this new checker type registry in generated IR.
            checked,e:=checkTypedIRStockStartupSource(g,canonical)
            if e!=nil{row.Failure=e.Error()}else{
                if checked==nil||checked.owner!=canonical||checked.info==nil||checked.checked==canonical{return fail("actual separate checked stock source identity")}
                row.CheckedSourceInitOrder=true;out.CheckedSourceOwners++
                row.InitializerCount=len(checked.info.InitOrder)
                for _,file:=range checked.files{for _,decl:=range file.Decls{
                    d,ok:=decl.(*ast.FuncDecl);if !ok||d.Name==nil||d.Name.Name!="init"||d.Recv!=nil{continue}
                    fn,ok:=checked.info.Defs[d.Name].(*types.Func);if !ok||fn==nil||fn.Pkg()!=checked.checked||d.Body==nil{return fail("actual checked stock explicit init declaration")}
                    row.ExplicitInitCount++
                }}
                if row.InitializerCount!=0{
                    effects,e:=typedIROwnedArchivedStockLocalValueEffectsFor(p,checked,row,providers...)
                    if e!=nil{row.LocalValueEffectsFailure=e.Error()}else{row.LocalValueEffects=effects}
                }
                if node.noLocalInit()&&row.InitializerCount==0&&row.ExplicitInitCount==0{
                    row.NoLocalWorkCandidate=true;out.LocalNoWorkCandidates++
                    row.Status="actual_checked_stock_owner_no_local_initializers_variables_or_source_blockers_direct_dependencies_retained"
                }else if row.InitializerCount==0&&row.ExplicitInitCount==0{
                    row.Status="actual_checked_stock_zero_only_or_unhandled_local_source_storage_effect_unresolved"
                }else{row.Status="actual_checked_stock_local_initializer_source_effects_unresolved"}
            }
        }
        if len(node.local)==0&&len(node.blockers)!=0{
            checked,e:=checkTypedIRStockStartupSource(g,canonical)
            if e!=nil{row.NoLocalKnownDirectiveFailure=e.Error()}else if e=typedIROwnedArchivedStockNoLocalKnownDirectiveSource(checked,node);e!=nil{
                row.NoLocalKnownDirectiveFailure=e.Error()
            }else{
                row.CheckedSourceInitOrder=true;out.CheckedSourceOwners++
                row.NoLocalKnownDirectiveCandidate=true
                row.Status="actual_checked_stock_known_compile_only_directive_bodyless_no_local_action_candidate_no_operation_authority"
            }
        }
        out.Rows=append(out.Rows,row)
    }
    if len(out.Rows)!=len(cut.combinedStartup.disposition.OpaqueOwners)||
        len(out.Rows)!=out.AuthenticatedSourceOwners+out.SourceRefusedOwners{return fail("complete original opaque local source candidates")}
    return out,nil
}
