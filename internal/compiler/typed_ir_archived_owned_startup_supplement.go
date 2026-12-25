package compiler

// Explicit successor startup supplement for an archived owned source
// cut. The old V11 resource manifest remains byte-exact. These rows
// bind only exact checked startup-only source and selected object
// identities, and exact authored hand bytes. This is an observation
// plan, never a generated Rust/provider/native-linkage authority.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "io"
    "path/filepath"
    "reflect"
    "strings"
)

type typedIRArchivedOwnedStartupSourceSpec struct{
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    RootKind string `json:"root_kind"`
    RootOrdinal int `json:"root_ordinal"`
    RootOwner string `json:"root_owner"`
    RootGoFile string `json:"root_go_file"`
    RootGoSHA256 string `json:"root_go_sha256"`
    RootSHA256 string `json:"root_extent_sha256"`
    CallStart int `json:"call_start"`
    CallEnd int `json:"call_end"`
    CallSHA256 string `json:"call_sha256"`
    BodylessID string `json:"bodyless_id"`
    BodylessGoFile string `json:"bodyless_go_file"`
    BodylessGoSHA256 string `json:"bodyless_go_sha256"`
    BodylessDeclarationSHA256 string `json:"bodyless_declaration_sha256"`
    BodylessStart int `json:"bodyless_declaration_start"`
    BodylessEnd int `json:"bodyless_declaration_end"`
    GoSignature string `json:"go_signature"`
    GlobalIDs []string `json:"result_global_ids"`
    GlobalDeclarationSHA256 []string `json:"result_global_declaration_sha256"`
    ResultCount int `json:"bool_result_count"`
}
type typedIRArchivedOwnedStartupObjectSpec struct{
    AssemblyGoPath string `json:"assembly_go_path"`
    AssemblySHA256 string `json:"assembly_sha256"`
    AssemblyBytes int64 `json:"assembly_bytes"`
    ArchiveSHA256 string `json:"go_archive_sha256"`
    ArchiveBytes int64 `json:"go_archive_bytes"`
    ObjectMember string `json:"object_member"`
    ObjectSHA256 string `json:"object_sha256"`
    ObjectBytes int `json:"object_bytes"`
    NMSHA256 string `json:"nm_stdout_sha256"`
    OwnTextSymbol string `json:"own_text_symbol"`
}
type typedIRArchivedOwnedStartupHandSpec struct{
    RustFile string `json:"rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    RustSymbol string `json:"rust_symbol"`
}
type typedIRArchivedOwnedStartupAdapterSpec struct{
    Source typedIRArchivedOwnedStartupSourceSpec `json:"source"`
    Object typedIRArchivedOwnedStartupObjectSpec `json:"object"`
    Hand typedIRArchivedOwnedStartupHandSpec `json:"hand"`
}
type typedIRArchivedOwnedStartupSupplement struct{
    Schema string `json:"schema"`
    SourcePolicy string `json:"source_policy"`
    SourceManifestFile string `json:"source_manifest_file"`
    SourceManifestSHA256 string `json:"source_manifest_sha256"`
    StartupAdapters []typedIRArchivedOwnedStartupAdapterSpec `json:"startup_adapters"`
}
type typedIRArchivedOwnedStartupAdapterReceipt struct{
    Source typedIRArchivedOwnedStartupSourceSpec `json:"source"`
    Object typedIRArchivedOwnedStartupObjectSpec `json:"object"`
    Hand typedIRArchivedOwnedStartupHandSpec `json:"hand"`
    Status string `json:"status"`
}
type typedIRArchivedOwnedStartupAdapterBinding struct{
    origin *types.Func
    use *ast.Ident
    call *ast.CallExpr
    source *typedIRSelectedBodylessReceipt
    receipt typedIRArchivedOwnedStartupAdapterReceipt
}
type typedIRArchivedOwnedStartupAdapterPlan struct{
    program *IRProgram
    Receipts []typedIRArchivedOwnedStartupAdapterReceipt
    byOrigin map[*types.Func]*typedIRArchivedOwnedStartupAdapterBinding
}

func typedIRDecodeArchivedOwnedStartupSupplement(raw []byte)(*typedIRArchivedOwnedStartupSupplement,error){
    fail:=func()(*typedIRArchivedOwnedStartupSupplement,error){return nil,fmt.Errorf("invalid explicit archived owned startup supplement")}
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
    if _,err:=d.Token();err!=io.EOF{return fail()}
    fields,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","source_manifest_file","source_manifest_sha256","startup_adapters")
    if err!=nil{return nil,err}
    var rows []json.RawMessage
    if err=json.Unmarshal(fields["startup_adapters"],&rows);err!=nil||len(rows)==0||len(rows)>64{return fail()}
    for _,row:=range rows{
        r,e:=typedIRDependencyCapsuleKeys(row,"source","object","hand");if e!=nil{return nil,e}
        s,e:=typedIRDependencyCapsuleKeys(r["source"],"package","native_package_index","root_kind","root_ordinal","root_owner",
            "root_go_file","root_go_sha256","root_extent_sha256","call_start","call_end","call_sha256","bodyless_id",
            "bodyless_go_file","bodyless_go_sha256","bodyless_declaration_sha256","bodyless_declaration_start","bodyless_declaration_end",
            "go_signature","result_global_ids","result_global_declaration_sha256","bool_result_count");if e!=nil{return nil,e}
        for _,key:=range []string{"native_package_index","root_ordinal","call_start","call_end","bodyless_declaration_start","bodyless_declaration_end","bool_result_count"}{
            var value *int;if e=json.Unmarshal(s[key],&value);e!=nil||value==nil{return fail()}
        }
        o,e:=typedIRDependencyCapsuleKeys(r["object"],"assembly_go_path","assembly_sha256","assembly_bytes","go_archive_sha256",
            "go_archive_bytes","object_member","object_sha256","object_bytes","nm_stdout_sha256","own_text_symbol");if e!=nil{return nil,e}
        for _,key:=range []string{"assembly_bytes","go_archive_bytes","object_bytes"}{
            var value *int64;if e=json.Unmarshal(o[key],&value);e!=nil||value==nil{return fail()}
        }
        if _,e=typedIRDependencyCapsuleKeys(r["hand"],"rust_file","rust_sha256","rust_symbol");e!=nil{return nil,e}
    }
    var m typedIRArchivedOwnedStartupSupplement
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err=d.Decode(&m);err!=nil{return nil,err}
    if m.Schema!=typedIROwnedV12Schema||m.SourcePolicy!=typedIROwnedV12SourcePolicy||
        !typedIRManualRelative(m.SourceManifestFile,".json")||filepath.Base(m.SourceManifestFile)!=m.SourceManifestFile||
        !typedIRManualCanonicalDigest(m.SourceManifestSHA256){return fail()}
    seenID:=map[string]bool{};seenRoot:=map[string]bool{};hands:=map[string]string{}
    for _,row:=range m.StartupAdapters{
        s,o,h:=row.Source,row.Object,row.Hand
        leaf,ok:=strings.CutPrefix(s.BodylessID,"go.func/v1:"+s.Package+"#")
        if !ok||!token.IsIdentifier(leaf)||leaf=="_"||leaf=="init"||leaf=="main"||!typedIRExternalPackagePath(s.Package)||
            s.NativePackageIndex<0||s.RootOrdinal<0||s.RootKind!="variable_initializer"&&s.RootKind!="explicit_init_function"||
            !strings.HasPrefix(s.RootOwner,"go.source-region/v1:"+s.Package+"#")||
            !typedIRSelectedSourceRelative(s.RootGoFile)||!strings.HasSuffix(s.RootGoFile,".go")||
            !typedIRSelectedSourceRelative(s.BodylessGoFile)||!strings.HasSuffix(s.BodylessGoFile,".go")||
            s.CallStart<0||s.CallEnd<=s.CallStart||s.BodylessStart<0||s.BodylessEnd<=s.BodylessStart||
            s.GoSignature==""||s.ResultCount<1||s.ResultCount>2||len(s.GlobalIDs)!=s.ResultCount||
            len(s.GlobalDeclarationSHA256)!=s.ResultCount||seenID[s.BodylessID]{return fail()}
        rootKey:=fmt.Sprintf("%s:%s:%d",s.Package,s.RootKind,s.RootOrdinal)
        if seenRoot[rootKey]{return fail()}
        seenID[s.BodylessID]=true;seenRoot[rootKey]=true
        globals:=map[string]bool{}
        for i,id:=range s.GlobalIDs{
            name,ok:=strings.CutPrefix(id,"go.global/v1:"+s.Package+"#")
            if !ok||!token.IsIdentifier(name)||name=="_"||globals[id]||!typedIRManualCanonicalDigest(s.GlobalDeclarationSHA256[i]){return fail()}
            globals[id]=true
        }
        for _,digest:=range []string{s.RootGoSHA256,s.RootSHA256,s.CallSHA256,s.BodylessGoSHA256,s.BodylessDeclarationSHA256,
            o.AssemblySHA256,o.ArchiveSHA256,o.ObjectSHA256,o.NMSHA256,h.RustSHA256}{
            if !typedIRManualCanonicalDigest(digest){return fail()}
        }
        if !typedIRSelectedSourceRelative(o.AssemblyGoPath)||!strings.HasSuffix(o.AssemblyGoPath,".s")||
            o.AssemblyBytes<=0||o.AssemblyBytes>8<<20||o.ArchiveBytes<=0||o.ArchiveBytes>128<<20||
            o.ObjectMember==""||filepath.Base(o.ObjectMember)!=o.ObjectMember||len(o.ObjectMember)>16||
            o.ObjectBytes<=0||o.ObjectBytes>32<<20||o.OwnTextSymbol!=typedIRArchivedResourceObjectPrefix(s.Package)+"."+leaf||
            !typedIRManualRelative(h.RustFile,".rs")||!typedIROwnedLifecycleRustIdent(h.RustSymbol){return fail()}
        member:=strings.TrimSuffix(filepath.Base(o.AssemblyGoPath),".s")+".o"
        if len(member)>16{member=member[:16]}
        if o.ObjectMember!=member{return fail()}
        if old,ok:=hands[h.RustFile];ok&&old!=h.RustSHA256{return fail()}
        hands[h.RustFile]=h.RustSHA256
    }
    return &m,nil
}

func typedIRReadArchivedOwnedStartupResourceManifest(root string,s *typedIRArchivedOwnedStartupSupplement)([]byte,string,error){
    if s==nil||s.Schema!=typedIROwnedV12Schema||s.SourcePolicy!=typedIROwnedV12SourcePolicy||
        !typedIRManualRelative(s.SourceManifestFile,".json")||filepath.Base(s.SourceManifestFile)!=s.SourceManifestFile{
        return nil,"",fmt.Errorf("different explicit archived owned retained resource manifest path")
    }
    absolute,err:=filepath.EvalSymlinks(root)
    if err!=nil||!filepath.IsAbs(root)||absolute!=root{return nil,"",fmt.Errorf("different canonical startup supplement directory")}
    path:=filepath.Join(root,s.SourceManifestFile)
    raw,err:=typedIRSelectedSourceRead(path,2<<20)
    if err!=nil||typedIRManualDigest(raw)!=s.SourceManifestSHA256{
        return nil,"",fmt.Errorf("different exact retained V11 resource manifest")
    }
    m,err:=typedIROwnedV11Decode(raw)
    if err!=nil||m.Schema!=typedIROwnedV11Schema||m.SourcePolicy!=typedIROwnedV11SourcePolicy{
        return nil,"",fmt.Errorf("different exact retained V11 resource manifest schema")
    }
    return raw,path,nil
}

func typedIRArchivedOwnedStartupObservationSpecs(row typedIRArchivedOwnedStartupObjectObservation)(typedIRArchivedOwnedStartupSourceSpec,typedIRArchivedOwnedStartupObjectSpec,error){
    c,o:=row.Candidate,row.Object
    if row.Status!="exact_selected_object_named_text_source_shape_only"||row.Failure!=""||o==nil||row.Symbol==""||
        c.SourceUseCount!=1||len(c.GlobalIDs)!=c.ResultCount||len(c.GlobalDeclarations)!=c.ResultCount{
        return typedIRArchivedOwnedStartupSourceSpec{},typedIRArchivedOwnedStartupObjectSpec{},fmt.Errorf("missing exact checked startup source and selected object observation")
    }
    globals:=[]string{}
    for i,g:=range c.GlobalDeclarations{
        if g.ID!=c.GlobalIDs[i]{return typedIRArchivedOwnedStartupSourceSpec{},typedIRArchivedOwnedStartupObjectSpec{},fmt.Errorf("different actual startup global declaration identity")}
        globals=append(globals,g.SHA256)
    }
    s:=typedIRArchivedOwnedStartupSourceSpec{Package:c.Package,NativePackageIndex:c.NativePackageIndex,RootKind:c.RootKind,
        RootOrdinal:c.RootOrdinal,RootOwner:c.RootOwner,RootGoFile:c.RootGoFile,RootGoSHA256:c.RootGoSHA256,RootSHA256:c.RootSHA256,
        CallStart:c.CallStart,CallEnd:c.CallEnd,CallSHA256:c.CallSHA256,BodylessID:c.BodylessID,BodylessGoFile:c.BodylessGoFile,
        BodylessGoSHA256:c.BodylessGoSHA256,BodylessDeclarationSHA256:c.BodylessDeclarationSHA256,BodylessStart:c.BodylessStart,BodylessEnd:c.BodylessEnd,
        GoSignature:c.CheckedSignature,GlobalIDs:append([]string(nil),c.GlobalIDs...),GlobalDeclarationSHA256:globals,ResultCount:c.ResultCount}
    x:=typedIRArchivedOwnedStartupObjectSpec{AssemblyGoPath:o.GoPath,AssemblySHA256:o.GoSHA,AssemblyBytes:o.GoBytes,
        ArchiveSHA256:o.ArchiveSHA,ArchiveBytes:c.NativeInputs.ExportBytes,ObjectMember:o.Member,ObjectSHA256:o.ObjectSHA,
        ObjectBytes:o.ObjectBytes,NMSHA256:o.NMSHA,OwnTextSymbol:row.Symbol}
    return s,x,nil
}

func typedIRBindArchivedOwnedStartupAdapters(p *IRProgram,root string,s *typedIRArchivedOwnedStartupSupplement,actualV11Raw []byte)(*typedIRArchivedOwnedStartupAdapterPlan,error){
    if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||
        p.archiveSource.graph.checker==nil||p.archiveSource.graph.checker.c!=p.Compiler||p.ownedV7==nil||
        !p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.manualPlan!=nil||s==nil||
        typedIRManualDigest(actualV11Raw)!=s.SourceManifestSHA256{
        return nil,fmt.Errorf("different exact startup supplement source-only resource registry")
    }
    raw,_,err:=typedIRReadArchivedOwnedStartupResourceManifest(root,s)
    if err!=nil||!bytes.Equal(raw,actualV11Raw){return nil,fmt.Errorf("changed actual retained V11 resource manifest before startup observation")}
    wanted:=map[string]bool{}
    for _,row:=range s.StartupAdapters{
        if row.Source.BodylessID==""||wanted[row.Source.BodylessID]{return nil,fmt.Errorf("different explicit startup supplement requested bodyless roster")}
        wanted[row.Source.BodylessID]=true
    }
    if len(wanted)==0{return nil,fmt.Errorf("missing explicit startup supplement requested bodyless roster")}
    report,err:=typedIRArchivedOwnedStartupObjectCandidatesForIDs(p.archiveSource,nil,wanted)
    if err!=nil{return nil,err}
    if report==nil||report.ToolFailure!=""{return nil,fmt.Errorf("unproved actual selected startup object metadata reader")}
    observed:=map[string]typedIRArchivedOwnedStartupObjectObservation{}
    for _,row:=range report.Observations{
        id:=row.Candidate.BodylessID
        if id==""||observed[id].Candidate.BodylessID!=""{return nil,fmt.Errorf("duplicate actual startup object candidate")}
        observed[id]=row
    }
    out:=&typedIRArchivedOwnedStartupAdapterPlan{program:p,Receipts:[]typedIRArchivedOwnedStartupAdapterReceipt{},byOrigin:map[*types.Func]*typedIRArchivedOwnedStartupAdapterBinding{}}
    source:=p.archiveSource.graph.ownedSource
    for _,spec:=range s.StartupAdapters{
        got,ok:=observed[spec.Source.BodylessID]
        actualSrc,actualObj,e:=typedIRArchivedOwnedStartupObservationSpecs(got)
        if !ok||e!=nil||!reflect.DeepEqual(spec.Source,actualSrc)||!reflect.DeepEqual(spec.Object,actualObj){
            return nil,fmt.Errorf("different actual exact startup source/object adapter pins: %s",spec.Source.BodylessID)
        }
        handPath,handRaw,e:=typedIRManualRustBytes(root,spec.Hand.RustFile)
        if e!=nil||handPath==""||typedIRManualDigest(handRaw)!=spec.Hand.RustSHA256{
            return nil,fmt.Errorf("different actual explicit startup hand source bytes: %s",spec.Source.BodylessID)
        }
        pkg:=p.Compiler.pkgs[spec.Source.Package]
        if pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil,fmt.Errorf("missing exact checked startup source package")}
        var binding *typedIRArchivedOwnedStartupAdapterBinding
        invalid:=false
        for _,f:=range pkg.Files{
            fid:=p.fileIDs[f];if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=f{return nil,fmt.Errorf("different actual startup physical parser file")}
            file:=p.Files[fid]
            if file.Path!=spec.Source.RootGoFile||typedIRManualDigest(file.Source)!=spec.Source.RootGoSHA256{continue}
            tf:=p.Compiler.fs.File(f.Pos())
            if tf==nil||tf.Size()!=len(file.Source){return nil,fmt.Errorf("different actual startup checker file extent")}
            ast.Inspect(f,func(n ast.Node)bool{
                call,ok:=n.(*ast.CallExpr);if !ok{return true}
                if tf.Offset(call.Pos())!=spec.Source.CallStart||tf.Offset(call.End())!=spec.Source.CallEnd{return true}
                x,use,fn,receipt:=typedIRArchivedOwnedStartupBodylessCall(source,pkg,call)
                if x!=call||use==nil||fn==nil||receipt==nil||receipt.id!=spec.Source.BodylessID||binding!=nil||
                    out.byOrigin[fn]!=nil||spec.Source.CallStart<0||spec.Source.CallEnd>len(file.Source)||spec.Source.CallEnd<=spec.Source.CallStart||
                    typedIRManualDigest(file.Source[spec.Source.CallStart:spec.Source.CallEnd])!=spec.Source.CallSHA256{
                    invalid=true
                    return false
                }
                binding=&typedIRArchivedOwnedStartupAdapterBinding{origin:fn,use:use,call:call,source:receipt,
                    receipt:typedIRArchivedOwnedStartupAdapterReceipt{spec.Source,spec.Object,spec.Hand,"source_bound_startup_only_observation_no_provider_or_execution"}}
                return false
            })
        }
        if invalid||binding==nil{return nil,fmt.Errorf("missing exact actual original startup-only bodyless call: %s",spec.Source.BodylessID)}
        out.byOrigin[binding.origin]=binding
        out.Receipts=append(out.Receipts,binding.receipt)
    }
    return out,nil
}

func(p *typedIRArchivedOwnedStartupAdapterPlan) receipts()[]typedIRArchivedOwnedStartupAdapterReceipt{
    if p==nil{return nil};return append([]typedIRArchivedOwnedStartupAdapterReceipt(nil),p.Receipts...)
}
func(p *typedIRArchivedOwnedStartupAdapterPlan) matchOrigin(fn *types.Func)(string,bool){
    if p==nil||p.program==nil||fn==nil||fn.Origin()!=fn{return "",false}
    b:=p.byOrigin[fn]
    if b==nil||b.origin!=fn||b.source==nil||b.source.origin!=fn||b.receipt.Source.BodylessID!=b.source.id{return "",false}
    return b.receipt.Source.BodylessID,true
}
func(p *typedIRArchivedOwnedStartupAdapterPlan) checkUse(fn *types.Func,use ast.Node)(string,bool){
    id,ok:=p.matchOrigin(fn);if !ok{return "",false}
    b:=p.byOrigin[fn]
    if use==nil||use!=b.use||b.call==nil||ast.Unparen(b.call.Fun)!=b.use{return "",false}
    return id,true
}
