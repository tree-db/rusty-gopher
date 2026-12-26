package compiler

// Standalone ordinary local resource input custody. Both original Go
// owners remain generated, including all ordinary package globals and
// InitOrder. No native artifact, dependency capsule, provider startup
// projection or old source-only package disposition is manufactured.
// The explicit host hand-only source rows are candidates until the
// complete original checker/graph/IR and resource lifetime proof.

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strconv"
)

const typedIRManualOrdinaryResourceSchema = "go2rust-manual-local-resources/v1"
const typedIRManualArchivedResourceSchema = "go2rust-manual-local-resources/v2" // explicit archived source + no hand-only opaque startup waiver
const typedIRManualArchivedStartupResourceSchema = "go2rust-manual-local-resources/v3" // explicit one checked startup-only bodyless adapter
func typedIRManualArchiveResourceSchema(schema string)bool{return schema==typedIRManualArchivedResourceSchema||schema==typedIRManualArchivedStartupResourceSchema}
const typedIRManualOrdinaryHostImportMode = "hand_only_host_boundary"

type typedIRManualOrdinaryResourceManifest struct {
    Schema string `json:"schema"`
    Resources []typedIRManualOrdinaryResourceSpec `json:"resources"`
    Startup *typedIRManualArchivedStartupSpec `json:"startup,omitempty"`
}
type typedIRManualOrdinaryResourceSpec struct {
    ID string `json:"id"`
    Source typedIRManualLocalResourceSpec `json:"source"`
    HostImports []typedIRManualOrdinaryHostImportSpec `json:"host_imports"`
    ErrorRoots []typedIRManualOrdinaryErrorRootSpec `json:"error_roots"`
    OwnedTypes []typedIRManualOrdinaryOwnedTypeSpec `json:"owned_types"`
}
type typedIRManualOrdinaryHostImportSpec struct {
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    ImportPath string `json:"import_path"`
    ImportSHA256 string `json:"import_sha256"`
    Mode string `json:"mode"`
}
type typedIRManualOrdinaryErrorRootSpec struct {
    Role string `json:"role"`
    Variable string `json:"variable"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RHSSHA256 string `json:"rhs_sha256"`
}
type typedIRManualOrdinaryResourceInput struct {
    compiler *Compiler
    program *IRProgram
    path,root string
    raw []byte
    manifest typedIRManualOrdinaryResourceManifest
    sources []*typedIRManualLocalResourceSource
    plans map[*typedIRManualLocalResourceSource]*typedIRManualLocalResourcePlan
    captured map[*ast.File][]byte
    rows map[*Package]*typedIRManualOrdinaryResourceSpec
    // Final ordinary source/SSA/dual proof is separate from input custody.
    use *typedIRManualOrdinaryResourceUseProof
    host *typedIRManualOrdinaryHostProof
    emission *typedIRManualOrdinaryResourceEmission
    ownedTypes map[*typedIRManualLocalResourceSource]*typedIRManualOrdinaryOwnedTypes
}

func typedIRDecodeManualOrdinaryResourceSource(raw json.RawMessage)error{
    fields,err:=typedIRDependencyCapsuleKeys(raw,"kind","package","type","go_file","go_sha256","type_sha256",
        "operations","owned_bodies","callbacks","callback_calls")
    if err!=nil{return err}
    if err=typedIRDependencyCapsuleArray(fields["operations"],"role","mode","function","go_file","go_sha256",
        "declaration_sha256","body_sha256","rust_file","rust_sha256");err!=nil{return err}
    for _,name:=range []string{"owned_bodies","callbacks"}{
        if err=typedIRDependencyCapsuleArray(fields[name],"role","function","go_file","go_sha256",
            "declaration_sha256","body_sha256");err!=nil{return err}
    }
    return typedIRDependencyCapsuleArray(fields["callback_calls"],"caller_role","callback_role","go_file","go_sha256",
        "start","end","call_sha256","signature_sha256")
}

func typedIRValidateManualOrdinaryReadonlySource(s typedIRManualLocalResourceSpec)error{
    if s.Kind!=typedIRManualLocalReadonlySnapshotKind||!typedIRExternalPackagePath(s.Package)||!token.IsIdentifier(s.Type)||
        s.Type=="_"||!typedIRManualRelative(s.GoFile,".go")||!typedIRManualCanonicalDigest(s.GoSHA256)||
        !typedIRManualCanonicalDigest(s.TypeSHA256)||s.Operations==nil||s.OwnedBodies==nil||
        s.Callbacks==nil||s.CallbackCalls==nil{return fmt.Errorf("invalid actual ordinary readonly snapshot source type")}
    roles:=map[string]string{}
    paths:=map[string]bool{}
    add:=func(row typedIRManualLocalResourceSourceMemberSpec,mode string)error{
        if !typedIRManualLocalResourceRole(row.Role)||roles[row.Role]!=""||
            !token.IsIdentifier(row.Function)||row.Function=="_"||row.Function=="init"||
            !typedIRManualRelative(row.GoFile,".go")||!typedIRManualCanonicalDigest(row.GoSHA256)||
            !typedIRManualCanonicalDigest(row.DeclarationSHA256)||!typedIRManualCanonicalDigest(row.BodySHA256){
            return fmt.Errorf("invalid exact ordinary readonly source member")
        }
        roles[row.Role]=mode
        return nil
    }
    counts:=map[string]int{}
    for _,op:=range s.Operations{
        switch op.Mode{
        case "construct_checked","operation_void","operation","read_view","retire":
        default:return fmt.Errorf("unsupported explicit ordinary readonly operation mode")
        }
        if err:=add(typedIRManualLocalResourceOperationSource(op),op.Mode);err!=nil{return err}
        if paths[op.RustFile]||!typedIRManualRelative(op.RustFile,".rs")||
            !typedIRManualCanonicalDigest(op.RustSHA256){return fmt.Errorf("different ordinary readonly hand source path")}
        paths[op.RustFile]=true;counts[op.Mode]++
    }
    // First ordinary readonly snapshot contract: one guarded
    // constructor, one direct void setting, one scalar observation,
    // one returned readonly byte view and one consuming retirement.
    if counts["construct_checked"]!=1||counts["operation_void"]!=1||counts["operation"]!=1||
        counts["read_view"]!=1||counts["retire"]!=1||len(s.Operations)!=5{
        return fmt.Errorf("incomplete exact ordinary readonly snapshot operation roster")
    }
    for _,group:=range []struct{rows []typedIRManualLocalResourceSourceMemberSpec;mode string}{
        {s.OwnedBodies,"owned_body"},{s.Callbacks,"callback"},
    }{for _,row:=range group.rows{if err:=add(row,group.mode);err!=nil{return err}}}
    type callKey struct{caller,file string;start,end int}
    seen:=map[callKey]bool{}
    for _,call:=range s.CallbackCalls{
        mode:=roles[call.CallerRole]
        key:=callKey{call.CallerRole,call.GoFile,call.Start,call.End}
        if mode==""||mode=="callback"||roles[call.CallbackRole]!="callback"||seen[key]||
            !typedIRManualRelative(call.GoFile,".go")||call.Start<0||call.End<=call.Start||
            !typedIRManualCanonicalDigest(call.GoSHA256)||!typedIRManualCanonicalDigest(call.CallSHA256)||
            !typedIRManualCanonicalDigest(call.SignatureSHA256){
            return fmt.Errorf("different exact ordinary readonly source callback")
        }
        seen[key]=true
    }
    return nil
}

// The exact renderer stem is intentionally stable for all previously
// admitted manifests. Validate the entire wrapper and hand-snapshot
// namespace before source or hand input processing. Underscore labels
// are not an injective separator, so ambiguous combinations must refuse.
func typedIRManualOrdinaryResourceModuleName(owner,role string)string{
    return "manual_local_resource_"+owner+"_"+role
}
func typedIRManualOrdinaryResourceAssetNamespace(rows []typedIRManualOrdinaryResourceSpec)error{
    type binding struct{owner,role,kind string}
    seen:=map[string]binding{}
    for _,row:=range rows{
        if !typedIRManualLocalResourceRole(row.ID){return fmt.Errorf("different ordinary resource asset owner label")}
        for _,op:=range row.Source.Operations{
            if !typedIRManualLocalResourceRole(op.Role){return fmt.Errorf("different ordinary resource asset role label")}
            stem:="src/"+typedIRManualOrdinaryResourceModuleName(row.ID,op.Role)
            for _,asset:=range []struct{path,kind string}{{stem+".rs","wrapper"},{stem+"_source.rs","hand_snapshot"}}{
                if prior,ok:=seen[asset.path];ok{
                    return fmt.Errorf("ambiguous standalone ordinary resource output asset %q: %s/%s (%s) and %s/%s (%s)",
                        asset.path,prior.owner,prior.role,prior.kind,row.ID,op.Role,asset.kind)
                }
                seen[asset.path]=binding{row.ID,op.Role,asset.kind}
            }
        }
    }
    return nil
}

func typedIRDecodeManualOrdinaryResourceInput(raw []byte)(typedIRManualOrdinaryResourceManifest,error){
    var out typedIRManualOrdinaryResourceManifest
    var header struct{Schema string `json:"schema"`}
    if err:=json.Unmarshal(raw,&header);err!=nil{return out,err}
    keys:=[]string{"schema","resources"}
    if header.Schema==typedIRManualArchivedStartupResourceSchema{keys=append(keys,"startup")}
    fields,err:=typedIRDependencyCapsuleKeys(raw,keys...)
    if err!=nil{return out,err}
    if header.Schema==typedIRManualArchivedStartupResourceSchema{
        startupFields,e:=typedIRDependencyCapsuleKeys(fields["startup"],"package","ordinal","variable","go_file","go_sha256","lhs_start","lhs_end","lhs_sha256","rhs_start","rhs_end","rhs_sha256","bodyless_id","declaration_sha256","assembly_go_file","assembly_sha256","manual_manifest_sha256")
        if e!=nil{return out,e}
        // JSON null must not silently become valid explicit InitOrder 0.
        // The actual checked source root proof remains a separate guard.
        var ordinal *int
        if e=json.Unmarshal(startupFields["ordinal"],&ordinal);e!=nil||ordinal==nil{return out,fmt.Errorf("invalid explicit archived resource startup ordinal")}
    }
    var rows []json.RawMessage
    if err:=json.Unmarshal(fields["resources"],&rows);err!=nil||len(rows)==0||len(rows)>2{
        return out,fmt.Errorf("standalone ordinary resource profile requires one or two exact selected local owners")
    }
    for _,row:=range rows{
        fields,err:=typedIRDependencyCapsuleKeys(row,"id","source","host_imports","error_roots","owned_types")
        if err!=nil{return out,err}
        if err=typedIRDecodeManualOrdinaryResourceSource(fields["source"]);err!=nil{return out,err}
        if err=typedIRDependencyCapsuleArray(fields["host_imports"],"go_file","go_sha256","import_path","import_sha256","mode");err!=nil{return out,err}
        if err=typedIRDependencyCapsuleArray(fields["error_roots"],"role","variable","go_file","go_sha256","declaration_sha256","rhs_sha256");err!=nil{return out,err}
        if err=typedIRDependencyCapsuleArray(fields["owned_types"],"type","go_file","go_sha256","type_sha256");err!=nil{return out,err}
    }
    if err:=json.Unmarshal(raw,&out);err!=nil{return out,err}
    if (out.Schema!=typedIRManualOrdinaryResourceSchema&&!typedIRManualArchiveResourceSchema(out.Schema))||len(out.Resources)!=len(rows){return out,fmt.Errorf("different explicit standalone ordinary resource schema")}
    if out.Schema==typedIRManualArchivedStartupResourceSchema{
        if out.Startup==nil||!out.Startup.valid(){return out,fmt.Errorf("invalid explicit archived resource startup row")}
    }else if out.Startup!=nil{return out,fmt.Errorf("unexpected explicit archived resource startup row")}
    ids,pkgs,assets:=map[string]bool{},map[string]bool{},map[string]bool{}
    kinds:=map[string]int{}
    for _,row:=range out.Resources{
        s:=row.Source
        if !typedIRManualLocalResourceRole(row.ID)||ids[row.ID]||pkgs[s.Package]||
            row.HostImports==nil||row.ErrorRoots==nil||row.OwnedTypes==nil{return out,fmt.Errorf("different standalone ordinary resource input owner")}
        if typedIRManualArchiveResourceSchema(out.Schema)&&len(row.HostImports)!=0{
            return out,fmt.Errorf("archived resource profile requires actual prepared stock startup, no hand-only external import waiver")
        }
        ids[row.ID]=true;pkgs[s.Package]=true;kinds[s.Kind]++
        switch s.Kind{
        case typedIRManualLocalResourceKind:
            if err:=typedIRValidateManualLocalResourceSpecs([]typedIRManualLocalResourceSpec{s});err!=nil{return out,err}
            if len(row.ErrorRoots)!=0{return out,fmt.Errorf("ordinary successful-nil local nominal operation has unexpected source error root")}
        case typedIRManualLocalReadonlySnapshotKind:
            if err:=typedIRValidateManualOrdinaryReadonlySource(s);err!=nil{return out,err}
            if len(row.ErrorRoots)==0||len(row.ErrorRoots)>16{return out,fmt.Errorf("missing bounded ordinary readonly source error root roster")}
        default:return out,fmt.Errorf("unknown standalone ordinary local resource kind")
        }
        for _,op:=range s.Operations{
            if assets[op.RustFile]{return out,fmt.Errorf("duplicate standalone ordinary resource handwritten path")}
            assets[op.RustFile]=true
        }
        rootRoles,rootVars:=map[string]bool{},map[string]bool{}
        for _,v:=range row.ErrorRoots{
            if !typedIRManualLocalResourceRole(v.Role)||rootRoles[v.Role]||!token.IsIdentifier(v.Variable)||
                v.Variable=="_"||rootVars[v.Variable]||!typedIRManualRelative(v.GoFile,".go")||
                !typedIRManualCanonicalDigest(v.GoSHA256)||!typedIRManualCanonicalDigest(v.DeclarationSHA256)||
                !typedIRManualCanonicalDigest(v.RHSSHA256){return out,fmt.Errorf("different actual standalone resource error root source row")}
            rootRoles[v.Role]=true;rootVars[v.Variable]=true
        }
        imports:=map[[2]string]bool{}
        for _,v:=range row.HostImports{
            key:=[2]string{v.GoFile,v.ImportPath}
            if imports[key]||v.Mode!=typedIRManualOrdinaryHostImportMode||!typedIRExternalPackagePath(v.ImportPath)||
                !typedIRManualRelative(v.GoFile,".go")||!typedIRManualCanonicalDigest(v.GoSHA256)||
                !typedIRManualCanonicalDigest(v.ImportSHA256){return out,fmt.Errorf("different standalone hand-only source import candidate")}
            imports[key]=true
        }
    }
    if len(rows)==2&&(kinds[typedIRManualLocalResourceKind]!=1||kinds[typedIRManualLocalReadonlySnapshotKind]!=1){
        return out,fmt.Errorf("first standalone ordinary dual profile requires one readonly snapshot and one local nominal resource")
    }
    if err:=typedIRManualOrdinaryResourceAssetNamespace(out.Resources);err!=nil{return out,err}
    return out,nil
}

func typedIRManualOrdinaryRead(root,path string,limit int64)([]byte,error){
    if root==""||path==""||!filepath.IsAbs(root)||!filepath.IsAbs(path)||
        filepath.Clean(path)!=path||!in(root,path){return nil,fmt.Errorf("noncanonical standalone ordinary resource input path")}
    actual,err:=filepath.EvalSymlinks(path)
    if err!=nil||actual!=path{return nil,fmt.Errorf("different physical standalone ordinary resource input path")}
    info,err:=os.Lstat(path)
    if err!=nil||!info.Mode().IsRegular()||info.Size()<0||info.Size()>limit{
        return nil,fmt.Errorf("different regular standalone ordinary resource input extent")
    }
    raw,err:=os.ReadFile(path)
    if err!=nil{return nil,err}
    if int64(len(raw))!=info.Size(){return nil,fmt.Errorf("changed physical ordinary resource input extent")}
    return raw,nil
}

func(r *typedIRManualOrdinaryResourceInput) checkedFiles(owner *Package)(map[*ast.File]typedIRManualResourceSourceFile,error){
    if r==nil||r.compiler==nil||owner==nil||owner.Type==nil||r.compiler.pkgs[owner.ImportPath]!=owner||
        r.rows[owner]==nil||r.rows[owner].Source.Package!=owner.ImportPath||owner.Type.Path()!=owner.ImportPath{
        return nil,fmt.Errorf("different actual standalone generated resource source owner")
    }
    files:=map[*ast.File]typedIRManualResourceSourceFile{}
    for _,a:=range owner.Files{
        if a==nil||files[a].Path!=""{return nil,fmt.Errorf("duplicate ordinary resource physical source file")}
        physical:=r.compiler.fs.PositionFor(a.Pos(),false).Filename
        name,err:=filepath.Rel(r.root,physical)
        if err!=nil||!typedIRManualRelative(filepath.ToSlash(name),".go"){return nil,fmt.Errorf("different standalone resource source file path")}
        pinned,ok:=r.captured[a]
        if !ok||pinned==nil{return nil,fmt.Errorf("missing exact ordinary resource parser source bytes")}
        raw,err:=typedIRManualOrdinaryRead(r.root,physical,64<<20)
        if err!=nil{return nil,err}
        if !bytes.Equal(raw,pinned)||r.compiler.fs.File(a.Pos())==nil||r.compiler.fs.File(a.Pos()).Size()!=len(raw){
            return nil,fmt.Errorf("changed exact standalone ordinary resource parser source")
        }
        files[a]=typedIRManualResourceSourceFile{Path:filepath.ToSlash(name),Source:append([]byte(nil),raw...)}
    }
    return files,nil
}

func(r *typedIRManualOrdinaryResourceInput) containsSource(s *typedIRManualLocalResourceSource)bool{
    if r==nil||s==nil||s.compiler!=r.compiler||s.owner==nil||r.rows[s.owner]==nil||r.plans[s]==nil||
        r.plans[s].source!=s||r.plans[s].ordinary!=r||r.plans[s].owner!=s.owner||
        !reflect.DeepEqual(r.rows[s.owner].Source,s.spec){return false}
    count:=0
    for _,actual:=range r.sources{if actual==s{count++}}
    return count==1
}

func(r *typedIRManualOrdinaryResourceInput) readHand(s *typedIRManualLocalResourceSource)(map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceHandInput,error){
    if r==nil||s==nil||s.owner==nil||r.rows[s.owner]==nil||!reflect.DeepEqual(r.rows[s.owner].Source,s.spec){
        return nil,fmt.Errorf("different actual standalone ordinary resource hand source")
    }
    out:=map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceHandInput{}
    dir:=filepath.Dir(r.path)
    for _,op:=range s.spec.Operations{
        m:=s.byRole[op.Role]
        if m==nil||m.Operation!=op||s.members[m.Origin]!=m||out[m]!=nil{
            return nil,fmt.Errorf("different actual ordinary resource hand member")
        }
        path:=filepath.Join(dir,filepath.FromSlash(op.RustFile))
        raw,err:=typedIRManualOrdinaryRead(r.root,path,4<<20)
        if err!=nil{return nil,err}
        if !in(dir,path)||len(raw)==0||typedIRManualDigest(raw)!=op.RustSHA256{return nil,fmt.Errorf("changed exact ordinary resource handwritten source")}
        out[m]=&typedIRManualLocalResourceHandInput{member:m,spec:op,physical:path,raw:raw}
    }
    return out,nil
}

// Check physical candidate source regions here; only the final
// complete checked original use proof may admit these hand-only
// imports, and the original error globals are always generated.
func(r *typedIRManualOrdinaryResourceInput) checkSourceRows(owner *Package,files map[*ast.File]typedIRManualResourceSourceFile)error{
    row:=r.rows[owner]
    if row==nil{return fmt.Errorf("missing actual ordinary resource source row")}
    region:=func(f *ast.File,n ast.Node)([]byte,int,int,bool){
        raw:=files[f].Source
        tf:=r.compiler.fs.File(f.Pos())
        if raw==nil||n==nil||tf==nil||tf!=r.compiler.fs.File(n.Pos())||tf!=r.compiler.fs.File(n.End())||tf.Size()!=len(raw){
            return nil,0,0,false
        }
        a,b:=tf.Offset(n.Pos()),tf.Offset(n.End())
        return raw,a,b,a>=0&&b>a&&b<=len(raw)
    }
    for _,spec:=range row.HostImports{
        count:=0
        for f,file:=range files{
            if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256{continue}
            for _,imp:=range f.Imports{
                path,err:=strconv.Unquote(imp.Path.Value)
                if err!=nil||path!=spec.ImportPath{continue}
                raw,a,b,ok:=region(f,imp)
                if !ok||typedIRManualDigest(raw[a:b])!=spec.ImportSHA256{return fmt.Errorf("changed actual ordinary host import source")}
                count++
            }
        }
        if count!=1{return fmt.Errorf("missing unique actual ordinary host import source candidate")}
    }
    for _,spec:=range row.ErrorRoots{
        root,_:=owner.Type.Scope().Lookup(spec.Variable).(*types.Var)
        if root==nil||root.Pkg()!=owner.Type||root.Parent()!=owner.Type.Scope()||
            !types.Identical(root.Type(),types.Universe.Lookup("error").Type()){
            return fmt.Errorf("different actual ordinary resource source error variable")
        }
        count:=0
        for f,file:=range files{
            if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256{continue}
            for _,decl:=range f.Decls{
                gd,ok:=decl.(*ast.GenDecl)
                if !ok||gd.Tok!=token.VAR{continue}
                for _,rawSpec:=range gd.Specs{
                    vs,ok:=rawSpec.(*ast.ValueSpec)
                    if !ok||len(vs.Names)!=1||len(vs.Values)!=1||owner.Info.Defs[vs.Names[0]]!=root{continue}
                    raw,a,b,ok:=region(f,vs)
                    rootRaw,x,y,good:=region(f,vs.Values[0])
                    if !ok||!good||typedIRManualDigest(raw[a:b])!=spec.DeclarationSHA256||
                        typedIRManualDigest(rootRaw[x:y])!=spec.RHSSHA256{return fmt.Errorf("changed actual ordinary resource error root source")}
                    count++
                }
            }
        }
        if count!=1{return fmt.Errorf("missing exact original ordinary resource error root candidate")}
    }
    return nil
}

// Read only the same explicit source manifest through its existing
// physical custody gate, before deciding whether archive selection may
// be used. Rejoin its exact bytes after the actual checked graph.
func typedIRManualOrdinaryArchiveIntent(source,manifest string)(bool,string,error){
    schema,digest,err:=typedIRManualOrdinaryArchiveSchemaIntent(source,manifest)
    return typedIRManualArchiveResourceSchema(schema),digest,err
}
func typedIRManualOrdinaryArchiveSchemaIntent(source,manifest string)(string,string,error){
    if manifest==""{return "","",nil}
    // The legacy v1 path retains its existing full-input check and
    // refusal ordering. Only a positively read v2 schema requests
    // archived source selection; the full strict decode is repeated
    // on these exact bytes before any new source authority.
    root,err:=filepath.Abs(source);if err!=nil{return "","",nil}
    root,err=filepath.EvalSymlinks(root);if err!=nil{return "","",nil}
    p,err:=filepath.Abs(manifest);if err!=nil{return "","",nil}
    raw,err:=typedIRManualOrdinaryRead(root,p,1<<20);if err!=nil{return "","",nil}
    var header struct{Schema string `json:"schema"`}
    if json.Unmarshal(raw,&header)!=nil||!typedIRManualArchiveResourceSchema(header.Schema){return "","",nil}
    spec,err:=typedIRDecodeManualOrdinaryResourceInput(raw);if err!=nil{return "","",err}
    return spec.Schema,externalSHA(raw),nil
}
func prepareTypedIRManualOrdinaryResourceInput(c *Compiler,manifest string,captured map[*ast.File][]byte)(*typedIRManualOrdinaryResourceInput,error){
    if manifest==""{return nil,nil}
    if c==nil||c.fs==nil||c.root==""||captured==nil{return nil,fmt.Errorf("missing actual ordinary checked resource compiler")}
    path,err:=filepath.Abs(manifest)
    if err!=nil{return nil,err}
    raw,err:=typedIRManualOrdinaryRead(c.root,path,1<<20)
    if err!=nil{return nil,err}
    spec,err:=typedIRDecodeManualOrdinaryResourceInput(raw)
    if err!=nil{return nil,err}
    r:=&typedIRManualOrdinaryResourceInput{compiler:c,path:path,root:c.root,raw:append([]byte(nil),raw...),manifest:spec,
        plans:map[*typedIRManualLocalResourceSource]*typedIRManualLocalResourcePlan{},
        captured:map[*ast.File][]byte{},rows:map[*Package]*typedIRManualOrdinaryResourceSpec{},
        ownedTypes:map[*typedIRManualLocalResourceSource]*typedIRManualOrdinaryOwnedTypes{}}
    for j:=range r.manifest.Resources{
        row:=&r.manifest.Resources[j]
        owner:=c.pkgs[row.Source.Package]
        if owner==nil||owner.Type==nil||owner.Info==nil||owner.Type.Path()!=row.Source.Package||r.rows[owner]!=nil||
            typedIRManualArchiveResourceSchema(spec.Schema)&&(owner.Module==nil||!owner.Module.Main||owner.Module.Dir!=c.root){
            return nil,fmt.Errorf("different actual standalone ordinary generated owner")
        }
        r.rows[owner]=row
        for _,f:=range owner.Files{
            content,ok:=captured[f]
            if !ok||content==nil||r.captured[f]!=nil{return nil,fmt.Errorf("missing exact ordinary selected parser source")}
            r.captured[f]=append([]byte(nil),content...)
        }
        files,err:=r.checkedFiles(owner)
        if err!=nil{return nil,err}
        if err:=r.checkSourceRows(owner,files);err!=nil{return nil,err}
        source,err:=prepareTypedIRManualLocalResourceOrdinaryCheckedSource(c,owner,row.Source,files,r)
        if err!=nil{return nil,err}
        if source==nil{return nil,fmt.Errorf("missing actual standalone ordinary resource source")}
        hand,err:=r.readHand(source)
        if err!=nil{return nil,err}
        r.sources=append(r.sources,source)
        r.plans[source]=&typedIRManualLocalResourcePlan{ordinary:r,id:row.ID,owner:owner,source:source,spec:source.spec,hand:hand}
        proof,err:=prepareTypedIRManualOrdinaryOwnedTypes(c,r,source,row.OwnedTypes)
        if err!=nil{return nil,err}
        if proof==nil{return nil,fmt.Errorf("missing explicit ordinary owned private type proof")}
        r.ownedTypes[source]=proof
    }
    return r,nil
}

func(r *typedIRManualOrdinaryResourceInput) bindProgram(p *IRProgram)error{
    if r==nil||r.program!=nil||p==nil||p.Compiler!=r.compiler||p.manualOrdinaryResources!=r||
        p.localSourceDisposition!=nil||p.manualLocalResourcePlan!=nil||p.dependencyCapsuleInput!=nil||len(r.sources)==0||
        len(r.sources)>2||len(r.plans)!=len(r.sources)||
        typedIRManualArchiveResourceSchema(r.manifest.Schema)!=(p.archiveSource!=nil)||
        p.archiveSource!=nil&&(p.archiveSource.graph==nil||p.archiveSource.graph.resourceForeign==nil||p.archiveSource.compatibility!=nil){
        return fmt.Errorf("different actual standalone ordinary resource program")
    }
    r.program=p
    for _,source:=range r.sources{
        if !r.containsSource(source)||source.owner==nil||p.packageIDs[source.owner.Type]==0||
            p.SourcePackage(p.packageIDs[source.owner.Type])!=source.owner{
            return fmt.Errorf("different actual ordinary generated resource registry")
        }
        if err:=source.bindProgram(p);err!=nil{return err}
        r.plans[source].program=p
    }
    return nil
}

func(r *typedIRManualOrdinaryResourceInput) revalidatePlan(plan *typedIRManualLocalResourcePlan)error{
    if r==nil||r.program==nil||r.program.manualOrdinaryResources!=r||plan==nil||plan.ordinary!=r||
        plan.program!=r.program||plan.source==nil||!r.containsSource(plan.source)||r.plans[plan.source]!=plan||
        plan.owner!=plan.source.owner||r.rows[plan.owner]==nil||plan.id!=r.rows[plan.owner].ID||
        !reflect.DeepEqual(plan.spec,plan.source.spec)||plan.input!=nil||plan.local!=nil{
        return fmt.Errorf("different actual standalone ordinary resource plan")
    }
    raw,err:=typedIRManualOrdinaryRead(r.root,r.path,1<<20)
    if err!=nil{return err}
    if !bytes.Equal(raw,r.raw){return fmt.Errorf("changed exact standalone ordinary resource manifest")}
    if err:=plan.source.revalidate();err!=nil{return err}
    private:=r.ownedTypes[plan.source]
    if private==nil{return fmt.Errorf("missing exact ordinary owned private type proof")}
    if err:=private.revalidate();err!=nil{return err}
    files,err:=r.checkedFiles(plan.owner);if err!=nil{return err}
    if err=r.checkSourceRows(plan.owner,files);err!=nil{return err}
    next,err:=r.readHand(plan.source)
    if err!=nil{return err}
    if len(next)!=len(plan.hand){return fmt.Errorf("different ordinary resource hand asset count")}
    for m,hand:=range plan.hand{
        actual:=next[m]
        if hand==nil||actual==nil||hand.member!=m||actual.member!=m||hand.spec!=actual.spec||
            hand.physical!=actual.physical||!bytes.Equal(hand.raw,actual.raw){return fmt.Errorf("changed actual ordinary resource hand asset")}
    }
    return nil
}

func(r *typedIRManualOrdinaryResourceInput) sourceForNamed(named *types.Named)*typedIRManualLocalResourceSource{
    if r==nil||named==nil{return nil}
    for _,s:=range r.sources{if s!=nil&&s.named==named&&r.containsSource(s){return s}}
    return nil
}
func(p *IRProgram) localResourcePlanForSource(s *typedIRManualLocalResourceSource)*typedIRManualLocalResourcePlan{
    if p==nil||s==nil{return nil}
    if ordinary:=p.manualOrdinaryResources;ordinary!=nil{
        if ordinary.program==p&&p.manualLocalResourcePlan==nil&&p.manualLocalResourceSource==nil&&ordinary.containsSource(s){
            return ordinary.plans[s]
        }
        return nil
    }
    if p.manualLocalResourcePlan!=nil&&p.manualLocalResourceSource==s&&p.manualLocalResourcePlan.source==s{
        return p.manualLocalResourcePlan
    }
    return nil
}
func(p *IRProgram) localResourcePlanForMember(m *typedIRManualLocalResourceMember)*typedIRManualLocalResourcePlan{
    if p==nil||m==nil||m.Origin==nil{return nil}
    if ordinary:=p.manualOrdinaryResources;ordinary!=nil{
        for _,s:=range ordinary.sources{
            if s!=nil&&s.members[m.Origin]==m{return p.localResourcePlanForSource(s)}
        }
        return nil
    }
    if s:=p.manualLocalResourceSource;s!=nil&&s.members[m.Origin]==m{return p.localResourcePlanForSource(s)}
    return nil
}

func(r *typedIRManualOrdinaryResourceInput) ownedBody(origin *types.Func)*typedIRManualLocalResourceMember{
    if r==nil||origin==nil{return nil}
    for _,s:=range r.sources{if s!=nil&&s.ownedBodies[origin]!=nil{return s.ownedBodies[origin]}}
    return nil
}
func(r *typedIRManualOrdinaryResourceInput) ownedTypeSpec(spec *ast.TypeSpec)bool{
    if r==nil||spec==nil{return false}
    n:=0
    for _,s:=range r.sources{if proof:=r.ownedTypes[s];proof!=nil&&proof.ownedTypeSpec(spec){n++}}
    return n==1
}
