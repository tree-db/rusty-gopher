package compiler

// Separate caller-only observer experiment source/archive successor
// custody. This does not admit a source, provider, startup effect,
// previous output or native process. It is a pure comparison of the
// actual freshly checked current source registry against explicitly
// authenticated prior ownership digests and historical source snapshot.
// The distinct maintenance route must first authenticate the prior
// physical observer ledger and primary receipt; a supplied digest alone
// is never authority to reuse or publish prior output.
import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)
type typedIROwnedArchivedObserverOnlyCallerExport struct{
    Path string `json:"actual_selected_export_cache_path,omitempty"`
    Bytes int64 `json:"actual_regular_archive_bytes,omitempty"`
    SHA256 string `json:"actual_regular_archive_sha256,omitempty"`
}
type typedIROwnedArchivedObserverOnlyCallerArchiveRevision struct{
    Main string `json:"actual_original_command_package"`
    GoFile string `json:"actual_revised_generated_caller_go_file"`
    PriorGoSHA256 string `json:"actual_historical_caller_sha256"`
    CurrentGoSHA256 string `json:"actual_current_revised_caller_sha256"`
    PriorGoBytes int `json:"actual_retained_historical_caller_bytes"`
    CurrentGoBytes int `json:"actual_current_revised_caller_bytes"`
    ChangedDeclarations []string `json:"actual_explicit_changed_generated_declaration_ids"`
    HistoricalSnapshotSHA256 string `json:"historical_native_source_snapshot_sha256_unmodified"`
    CurrentSnapshotSHA256 string `json:"current_derived_selected_source_snapshot_sha256_no_native_execution"`
    PriorArchivePinSHA256 string `json:"actual_prior_archive_graph_pin_sha256"`
    CurrentArchivePinSHA256 string `json:"actual_current_archive_graph_pin_sha256"`
    UnchangedArchiveNativeInputSHA256 string `json:"unchanged_actual_archive_native_assembly_input_receipt_sha256"`
    SelectedPackages int `json:"actual_complete_selected_package_roster_count"`
    SelectedPhysicalSourceRows int `json:"actual_complete_physical_source_row_count"`
    UnchangedNoncallerExports int `json:"actual_unchanged_noncaller_export_archive_count"`
    PriorCallerExport typedIROwnedArchivedObserverOnlyCallerExport `json:"actual_unchanged_historical_command_export,omitempty"`
    CurrentCallerExport typedIROwnedArchivedObserverOnlyCallerExport `json:"actual_current_revised_command_export,omitempty"`
    CurrentCallerExportAbsent bool `json:"actual_current_command_export_absent"`
    HistoricalNativeExecutedForRevision bool `json:"historical_native_reexecuted_for_revision"`
    SourceAuthority bool `json:"source_authority"`
    RuntimeAuthority bool `json:"runtime_authority"`
    Status string `json:"status"`
}
func typedIROwnedArchivedObserverOnlyCallerArchiveRevisionFor(source *IRProgram,
    priorArchivePinSHA,priorNativeInputsSHA string,priorSnapshotRaw []byte,priorSnapshotSHA string,currentSnapshotRaw []byte,currentSnapshotSHA string,
    goFile,priorGoSHA,currentGoSHA string,changedDeclarations []string,priorCallerRaw []byte)(*typedIROwnedArchivedObserverOnlyCallerArchiveRevision,error){
    fail:=func(reason string)(*typedIROwnedArchivedObserverOnlyCallerArchiveRevision,error){return nil,fmt.Errorf("unproved observer-only caller archive successor custody: %s",reason)}
    if source==nil||source.Compiler==nil||source.archiveSource==nil||source.archiveSource.graph==nil||
        source.archiveSource.graph.ownedSource==nil||source.archiveSource.graph.ownedSource.report==nil||
        !typedIRManualCanonicalDigest(priorArchivePinSHA)||!typedIRManualCanonicalDigest(priorNativeInputsSHA)||
        !typedIRManualCanonicalDigest(priorGoSHA)||!typedIRManualCanonicalDigest(currentGoSHA)||priorGoSHA==currentGoSHA||
        !typedIRSelectedSourceRelative(goFile)||!strings.HasSuffix(goFile,".go")||len(changedDeclarations)==0||
        len(priorCallerRaw)==0||len(priorCallerRaw)>8<<20||typedIRManualDigest(priorCallerRaw)!=priorGoSHA{
        return fail("explicit exact prior/current caller and archive ownership input")
    }
    archive:=source.archiveSource
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    if archive.graph.ownedSource.compiler!=source.Compiler||archive.graph.ownedSource.profile!=archive.env||
        archive.pin.LocalSourceSHA[goFile]!=currentGoSHA||archive.graph.main==""||archive.root!=source.Compiler.root{return fail("actual freshly checked current local caller source")}
    // Independently restore exactly ONE prior source SHA in a deep
    // copy of the actual current graph pin. This binds every other
    // local selected source, module, version, H1 and GoMod/Sum pin to
    // the prior authenticated actual emitted ownership digest.
    projected:=archive.pin;projected.LocalSourceSHA=map[string]string{}
    for name,sha:=range archive.pin.LocalSourceSHA{
        if !typedIRSelectedSourceRelative(name)||!typedIRManualCanonicalDigest(sha){return fail("actual current local source graph pin")}
        projected.LocalSourceSHA[name]=sha
    }
    projected.LocalSourceSHA[goFile]=priorGoSHA
    priorPinRaw,e:=json.Marshal(projected);if e!=nil{return nil,e}
    if typedIRManualDigest(priorPinRaw)!=priorArchivePinSHA{return fail("different prior archive graph pin after exact one caller SHA restoration")}
    currentPinRaw,e:=json.Marshal(archive.pin);if e!=nil{return nil,e}
    currentPinSHA:=typedIRManualDigest(currentPinRaw);if currentPinSHA==priorArchivePinSHA{return fail("actual revised current source graph pin did not change")}
    nativeRaw,e:=json.Marshal(archive.graph.ownedSource.native);if e!=nil{return nil,e}
    if len(archive.graph.ownedSource.native)==0||typedIRManualDigest(nativeRaw)!=priorNativeInputsSHA{return fail("actual original selected native assembly-input receipt changed")}
    prior,e:=typedIROwnedArchivedRetainedStockSnapshotDecode(priorSnapshotRaw,priorSnapshotSHA);if e!=nil{return nil,e}
    current,e:=typedIROwnedArchivedRetainedStockSnapshotDecode(currentSnapshotRaw,currentSnapshotSHA);if e!=nil{return nil,e}
    if priorSnapshotSHA==currentSnapshotSHA||prior.Root!=archive.root||current.Root!=archive.root||
        prior.Main!=archive.graph.main||current.Main!=archive.graph.main||len(prior.Packages)!=len(current.Packages)||
        len(current.Packages)!=len(archive.rows){return fail("same complete actual original/current selected package/root identities")}
    wanted:=map[string]bool{}
    for _,id:=range changedDeclarations{if !typedIRProjectIdentity(id)||wanted[id]{return fail("unique explicit revised declaration stable ID")};wanted[id]=true}
    found:=map[string]bool{}
    for _,pkg:=range archive.graph.ownedSource.report.Packages{
        if pkg.Package!=archive.graph.main{continue}
        for _,decl:=range pkg.Declarations{
            if !wanted[decl.ID]{continue}
            if found[decl.ID]||decl.GoFile!=goFile||decl.GoSHA256!=currentGoSHA||decl.Role=="bodyless"||
                !typedIRManualCanonicalDigest(decl.BodySHA256)||!typedIRManualCanonicalDigest(decl.DeclarationSHA256){
                return fail("actual revised stable checked generated caller declaration")
            }
            found[decl.ID]=true
        }
    }
    if len(found)!=len(wanted){return fail("all explicit revised declaration IDs in actual current command source")}
    ids:=append([]string(nil),changedDeclarations...);sort.Strings(ids)
    out:=&typedIROwnedArchivedObserverOnlyCallerArchiveRevision{Main:archive.graph.main,GoFile:goFile,PriorGoSHA256:priorGoSHA,CurrentGoSHA256:currentGoSHA,
        PriorGoBytes:len(priorCallerRaw),ChangedDeclarations:ids,HistoricalSnapshotSHA256:priorSnapshotSHA,CurrentSnapshotSHA256:currentSnapshotSHA,
        PriorArchivePinSHA256:priorArchivePinSHA,CurrentArchivePinSHA256:currentPinSHA,UnchangedArchiveNativeInputSHA256:priorNativeInputsSHA,
        SelectedPackages:len(current.Packages),Status:"actual_checked_caller_only_current_archive_successor_no_native_execution_or_authority"}
    var totalSources,totalExports int64
    export:=func(path,sha string)(typedIROwnedArchivedObserverOnlyCallerExport,error){
        var out typedIROwnedArchivedObserverOnlyCallerExport
        if path==""&&sha==""{return out,nil}
        if !filepath.IsAbs(path)||filepath.Clean(path)!=path||!in(archive.env.GOCACHE,path)||!typedIRManualCanonicalDigest(sha){
            return out,fmt.Errorf("different exact selected export cache identity")
        }
        actual,e:=filepath.EvalSymlinks(path);if e!=nil||actual!=path{return out,fmt.Errorf("different canonical selected export archive")}
        fi,e:=os.Lstat(path);if e!=nil||!fi.Mode().IsRegular()||fi.Size()<8||fi.Size()>128<<20{return out,fmt.Errorf("bounded regular selected export archive required")}
        file,e:=os.Open(path);if e!=nil{return out,e}
        hash:=sha256.New();var header [8]byte
        n,e:=io.ReadFull(file,header[:]);if e!=nil||n!=len(header)||string(header[:])!="!<arch>\n"{_ = file.Close();return out,fmt.Errorf("actual selected regular Go export archive header")}
        _,_ = hash.Write(header[:]);n64,e:=io.Copy(hash,io.LimitReader(file,fi.Size()-int64(len(header))+1));closeErr:=file.Close()
        if e!=nil||closeErr!=nil||n64+int64(len(header))!=fi.Size()||fmt.Sprintf("%x",hash.Sum(nil))!=sha{return out,fmt.Errorf("different actual selected Go export archive bytes")}
        totalExports+=fi.Size();if totalExports>1<<30{return out,fmt.Errorf("bounded actual complete selected export archive bytes")}
        return typedIROwnedArchivedObserverOnlyCallerExport{path,fi.Size(),sha},nil
    }
    seenPackages:=map[string]bool{};callerRows,callerFiles:=0,0
    for i:=range current.Packages{
        old,now:=prior.Packages[i],current.Packages[i];actual:=archive.rows[i]
        if old.Path==""||old.Path!=now.Path||old.Path!=actual.ImportPath||seenPackages[old.Path]||old.Name!=actual.Name||
            old.Dir!=actual.Dir||now.Dir!=actual.Dir||!filepath.IsAbs(actual.Dir)||filepath.Clean(actual.Dir)!=actual.Dir{
            return fail("same actual selected original/current package order, identity and physical directory")
        }
        seenPackages[old.Path]=true
        dir,e:=filepath.EvalSymlinks(actual.Dir);if e!=nil||dir!=actual.Dir{return fail("canonical actual selected package directory")}
        if !reflect.DeepEqual(actual.GoFiles,now.GoFiles){return fail("same actual selected ordinary Go source file roster")}
        compiled,e:=typedIRStockInventoryNames(actual.Dir,actual.CompiledGoFiles,true);if e!=nil{return nil,e}
        if !typedIRStockInventorySameSet(compiled,now.CompiledGoFiles){return fail("same actual independently compiled Go file roster")}
        expectedImports:=[]string{}
        for _,name:=range actual.Imports{target:=name;if x,ok:=actual.ImportMap[name];ok{target=x};expectedImports=append(expectedImports,target)}
        if !typedIRStockInventorySameSet(expectedImports,now.Imports)||len(actual.ImportMap)!=len(now.ImportMap){return fail("same actual selected direct import graph")}
        for key,value:=range actual.ImportMap{if now.ImportMap[key]!=value{return fail("same actual selected direct import map")}}
        isMain:=actual.ImportPath==archive.graph.main
        if isMain{
            callerRows++
            if actual.DepOnly||actual.Module==nil||!actual.Module.Main||actual.Name!="main"||actual.Standard||actual.Goroot||
                !in(archive.root,actual.Dir)||len(actual.SFiles)+len(actual.IgnoredOtherFiles)!=0{return fail("actual exact local generated no-native-input caller command owner")}
        }else if !reflect.DeepEqual(old,now){return fail("noncaller original selected package snapshot changed")}
        if len(old.Files)!=len(now.Files){return fail("same complete actual original/current selected physical source roster")}
        expected:=map[string]string{}
        groups:=[]struct{role string;names []string}{
            {"go",actual.GoFiles},{"ignored_go",actual.IgnoredGoFiles},{"assembly",actual.SFiles},{"header",actual.HFiles},
            {"c",actual.CFiles},{"cxx",actual.CXXFiles},{"objc",actual.MFiles},{"fortran",actual.FFiles},
            {"swig",actual.SwigFiles},{"swigcxx",actual.SwigCXXFiles},{"syso",actual.SysoFiles},
            {"embed",actual.EmbedFiles},{"ignored_other",actual.IgnoredOtherFiles},
        }
        for _,group:=range groups{for _,name:=range group.names{
            if group.role=="ignored_go"&&strings.HasSuffix(name,"_test.go"){continue}
            if !typedIRSelectedSourceRelative(filepath.ToSlash(name))||filepath.Clean(name)!=name||expected[name]!=""{return fail("actual unique selected physical source role")}
            expected[name]=group.role
        }}
        if len(expected)!=len(now.Files){return fail("same complete exact current selected physical source role roster")}
        restored:=now;restored.Files=append([]typedIROwnedArchivedRetainedStockSnapshotFile(nil),now.Files...)
        for j,cur:=range now.Files{
            before:=old.Files[j]
            if expected[cur.Name]!=cur.Role||cur.Physical!=filepath.Join(actual.Dir,cur.Name)||
                cur.Bytes<0||cur.Bytes>32<<20||!typedIRManualCanonicalDigest(cur.SHA){
                return fail("actual exact selected physical source metadata row")
            }
            delete(expected,cur.Name)
            rel,e:=filepath.Rel(archive.root,cur.Physical)
            changed:=isMain&&e==nil&&filepath.ToSlash(rel)==goFile
            if changed{
                callerFiles++
                if cur.Role!="go"||before.Role!=cur.Role||before.Name!=cur.Name||before.Physical!=cur.Physical||
                    before.SHA!=priorGoSHA||before.Bytes!=int64(len(priorCallerRaw))||cur.SHA!=currentGoSHA||cur.SHA==before.SHA{
                    return fail("actual exact one old/current explicit caller source physical row")
                }
                restored.Files[j]=before
                out.CurrentGoBytes=int(cur.Bytes)
            }else if before!=cur{return fail("unrelated original selected physical source row changed")}
            currentPhysical,e:=filepath.EvalSymlinks(cur.Physical);if e!=nil||currentPhysical!=cur.Physical{return fail("canonical actual physical source path")}
            fi,e:=os.Lstat(cur.Physical);if e!=nil||!fi.Mode().IsRegular()||fi.Size()!=cur.Bytes{return fail("actual selected regular source extent")}
            raw,e:=os.ReadFile(cur.Physical);if e!=nil||int64(len(raw))!=cur.Bytes||typedIRManualDigest(raw)!=cur.SHA{return fail("actual selected physical source bytes")}
            totalSources+=cur.Bytes;if totalSources>256<<20{return fail("bounded actual complete selected source bytes")}
            out.SelectedPhysicalSourceRows++
        }
        if len(expected)!=0{return fail("complete selected physical source metadata")}
        if actual.Export!=now.ExportPath{return fail("same actual selected current Go driver export path")}
        if isMain{
            oldExport,e:=export(old.ExportPath,old.ExportSHA);if e!=nil{return nil,e}
            curExport,e:=export(now.ExportPath,now.ExportSHA);if e!=nil{return nil,e}
            if curExport.Path!=""{
                if oldExport.Path!=""&&(curExport.Path==oldExport.Path||curExport.SHA256==oldExport.SHA256){return fail("actual revised selected main command export did not change")}
            }else if oldExport.Path!=""{return fail("actual prior/current selected command export presence changed")}
            out.PriorCallerExport=oldExport;out.CurrentCallerExport=curExport;out.CurrentCallerExportAbsent=curExport.Path==""
            restored.ExportPath=old.ExportPath;restored.ExportSHA=old.ExportSHA
            if !reflect.DeepEqual(restored,old){return fail("caller snapshot has another unrelated metadata change")}
        }else{
            exp,e:=export(now.ExportPath,now.ExportSHA);if e!=nil{return nil,e}
            if exp.Path!=""{out.UnchangedNoncallerExports++}
        }
    }
    if callerRows!=1||callerFiles!=1||out.CurrentGoBytes<=0{return fail("exactly one actual original command selected source file revision")}
    // Current source graph parser captured the exact revised bytes;
    // prior source raw remains an externally authenticated historical
    // input only. No old export has been executed or linked.
    matches:=0
    for _,file:=range source.Files[1:]{if file.Path==goFile{
        if typedIRManualDigest(file.Source)!=currentGoSHA||len(file.Source)!=out.CurrentGoBytes{return fail("actual current parser revised source differs from selected archive pin")}
        matches++
    }}
    if matches!=1{return fail("actual one parser revised caller source")}
    if err:=typedIROwnedV11RecheckSourceOnly(source.ownedV7,source);err!=nil{return nil,err}
    return out,nil
}
