package compiler

// A checked source-only registration of an opaque stock-linked callable.
// The original assignment remains an actual startup root. This receipt
// observes its source and the complete checked source reference roster,
// not its native link resolution, execution, storage escape or absence
// of later runtime calls. No hand function, generated body or omission.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "path/filepath"
    "reflect"
    "strings"
)

const typedIROwnedV13Schema="go2rust-manual-adapters/v13"
const typedIROwnedV13SourcePolicy="ordinary-archived-owned-cut-with-startup-registrations-v1"

type typedIRArchivedOwnedCallableRegistrationReference struct{
    Owner string `json:"owner"`
    Access string `json:"access"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
}

type typedIRArchivedOwnedCallableRegistrationSpec struct{
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    RootOrdinal int `json:"explicit_init_ordinal"`
    RootOwner string `json:"root_owner"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    RootStart int `json:"root_start"`
    RootEnd int `json:"root_end"`
    RootSHA256 string `json:"root_sha256"`
    UseStart int `json:"use_start"`
    UseEnd int `json:"use_end"`
    UseSHA256 string `json:"use_sha256"`
    BodylessID string `json:"bodyless_id"`
    BodylessStart int `json:"bodyless_start"`
    BodylessEnd int `json:"bodyless_end"`
    BodylessSHA256 string `json:"bodyless_sha256"`
    GlobalID string `json:"global_id"`
    GlobalGoFile string `json:"global_go_file"`
    GlobalGoSHA256 string `json:"global_go_sha256"`
    GlobalStart int `json:"global_start"`
    GlobalEnd int `json:"global_end"`
    GlobalSHA256 string `json:"global_sha256"`
    GlobalReferences []typedIRArchivedOwnedCallableRegistrationReference `json:"global_references"`
    ArchiveBytes int64 `json:"go_archive_bytes"`
    ArchiveSHA256 string `json:"go_archive_sha256"`
    LinkPackage string `json:"link_package"`
    LinkName string `json:"link_name"`
    LinkGoFile string `json:"link_go_file"`
    LinkGoSHA256 string `json:"link_go_sha256"`
    LinkDeclStart int `json:"link_declaration_start"`
    LinkDeclEnd int `json:"link_declaration_end"`
    LinkDeclSHA256 string `json:"link_declaration_sha256"`
}
type typedIRArchivedOwnedCallableRegistrationSupplement struct{
    Schema string `json:"schema"`
    SourcePolicy string `json:"source_policy"`
    StartupManifestFile string `json:"startup_manifest_file"`
    StartupManifestSHA256 string `json:"startup_manifest_sha256"`
    Registrations []typedIRArchivedOwnedCallableRegistrationSpec `json:"opaque_callable_registrations"`
}
type typedIRArchivedOwnedCallableRegistrationReceipt struct{
    Spec typedIRArchivedOwnedCallableRegistrationSpec `json:"source"`
    Status string `json:"status"`
    Signature string `json:"checked_signature"`
}
type typedIRArchivedOwnedCallableRegistrationBinding struct{
    origin *types.Func
    use *ast.Ident
    assignment *ast.AssignStmt
    global *types.Var
    receipt typedIRArchivedOwnedCallableRegistrationReceipt
}
type typedIRArchivedOwnedCallableRegistrationPlan struct{
    program *IRProgram
    byOrigin map[*types.Func]*typedIRArchivedOwnedCallableRegistrationBinding
    rows []typedIRArchivedOwnedCallableRegistrationReceipt
}
func typedIRDecodeArchivedOwnedCallableRegistrationSupplement(raw []byte)(*typedIRArchivedOwnedCallableRegistrationSupplement,error){
    fail:=func()(*typedIRArchivedOwnedCallableRegistrationSupplement,error){return nil,fmt.Errorf("invalid explicit archived owned opaque callable registration supplement")}
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return nil,err}
    if _,err:=d.Token();err!=io.EOF{return fail()}
    top,err:=typedIRDependencyCapsuleKeys(raw,"schema","source_policy","startup_manifest_file","startup_manifest_sha256","opaque_callable_registrations")
    if err!=nil{return nil,err}
    var rows []json.RawMessage
    if err=json.Unmarshal(top["opaque_callable_registrations"],&rows);err!=nil||len(rows)==0||len(rows)>16{return fail()}
    for _,row:=range rows{
        keys,e:=typedIRDependencyCapsuleKeys(row,"package","native_package_index","explicit_init_ordinal","root_owner","go_file","go_sha256",
            "root_start","root_end","root_sha256","use_start","use_end","use_sha256","bodyless_id","bodyless_start","bodyless_end","bodyless_sha256",
            "global_id","global_go_file","global_go_sha256","global_start","global_end","global_sha256","global_references","go_archive_bytes","go_archive_sha256",
            "link_package","link_name","link_go_file","link_go_sha256","link_declaration_start","link_declaration_end","link_declaration_sha256")
        if e!=nil{return nil,e}
        for _,key:=range []string{"native_package_index","explicit_init_ordinal","root_start","root_end","use_start","use_end","bodyless_start","bodyless_end",
            "global_start","global_end","go_archive_bytes","link_declaration_start","link_declaration_end"}{
            var v *int64;if e=json.Unmarshal(keys[key],&v);e!=nil||v==nil{return fail()}
        }
        var refs []json.RawMessage
        if e=json.Unmarshal(keys["global_references"],&refs);e!=nil||len(refs)==0||len(refs)>64{return fail()}
        for _,ref:=range refs{
            f,e:=typedIRDependencyCapsuleKeys(ref,"owner","access","go_file","go_sha256","start","end","sha256")
            if e!=nil{return nil,e}
            for _,key:=range []string{"start","end"}{var v *int;if e=json.Unmarshal(f[key],&v);e!=nil||v==nil{return fail()}}
        }
    }
    var m typedIRArchivedOwnedCallableRegistrationSupplement
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err=d.Decode(&m);err!=nil{return nil,err}
    if m.Schema!=typedIROwnedV13Schema||m.SourcePolicy!=typedIROwnedV13SourcePolicy||
        !typedIRManualRelative(m.StartupManifestFile,".json")||filepath.Base(m.StartupManifestFile)!=m.StartupManifestFile||
        !typedIRManualCanonicalDigest(m.StartupManifestSHA256){return fail()}
    seen:=map[string]bool{};globals:=map[string]bool{}
    validRange:=func(a,b int)bool{return a>=0&&b>a}
    validGo:=func(path string)bool{return typedIRSelectedSourceRelative(path)&&strings.HasSuffix(path,".go")}
    for _,s:=range m.Registrations{
        fn,ok:=strings.CutPrefix(s.BodylessID,"go.func/v1:"+s.Package+"#")
        gl,gok:=strings.CutPrefix(s.GlobalID,"go.global/v1:"+s.Package+"#")
        if !ok||!gok||!token.IsIdentifier(fn)||!token.IsIdentifier(gl)||fn=="_"||gl=="_"||ast.IsExported(gl)||
            seen[s.BodylessID]||globals[s.GlobalID]||!typedIRExternalPackagePath(s.Package)||
            s.NativePackageIndex<0||s.RootOrdinal<0||!strings.HasPrefix(s.RootOwner,"go.source-region/v1:"+s.Package+"#")||
            !validGo(s.GoFile)||!validGo(s.GlobalGoFile)||!validRange(s.RootStart,s.RootEnd)||!validRange(s.UseStart,s.UseEnd)||
            s.UseStart<s.RootStart||s.UseEnd>s.RootEnd||!validRange(s.BodylessStart,s.BodylessEnd)||!validRange(s.GlobalStart,s.GlobalEnd)||
            s.ArchiveBytes<=0||s.ArchiveBytes>128<<20||s.LinkPackage==""||!token.IsIdentifier(s.LinkName)||s.LinkName=="_"||
            !validGo(s.LinkGoFile)||filepath.Base(s.LinkGoFile)!=s.LinkGoFile||!validRange(s.LinkDeclStart,s.LinkDeclEnd){return fail()}
        seen[s.BodylessID]=true;globals[s.GlobalID]=true
        for _,sha:=range []string{s.GoSHA256,s.RootSHA256,s.UseSHA256,s.BodylessSHA256,s.GlobalGoSHA256,s.GlobalSHA256,s.ArchiveSHA256,s.LinkGoSHA256,s.LinkDeclSHA256}{
            if !typedIRManualCanonicalDigest(sha){return fail()}
        }
        refs:=map[string]bool{};writes:=0
        for _,r:=range s.GlobalReferences{
            key:=fmt.Sprintf("%s:%d:%d",r.GoFile,r.Start,r.End)
            if refs[key]||r.Owner==""||!validGo(r.GoFile)||!validRange(r.Start,r.End)||
                !typedIRManualCanonicalDigest(r.GoSHA256)||!typedIRManualCanonicalDigest(r.SHA256)||
                r.Access!="read"&&r.Access!="write"{return fail()}
            if r.Access=="write"{writes++;if r.Owner!=s.RootOwner||r.GoFile!=s.GoFile||r.GoSHA256!=s.GoSHA256||
                r.Start<s.RootStart||r.End>s.RootEnd{return fail()}}
            refs[key]=true
        }
        if writes!=1{return fail()}
    }
    return &m,nil
}
func typedIRReadArchivedOwnedCallableStartupManifest(root string,s *typedIRArchivedOwnedCallableRegistrationSupplement)([]byte,string,error){
    if s==nil||s.Schema!=typedIROwnedV13Schema||s.SourcePolicy!=typedIROwnedV13SourcePolicy||
        !typedIRManualRelative(s.StartupManifestFile,".json")||filepath.Base(s.StartupManifestFile)!=s.StartupManifestFile{
        return nil,"",fmt.Errorf("different explicit retained startup registration manifest")
    }
    abs,err:=filepath.EvalSymlinks(root);if err!=nil||!filepath.IsAbs(root)||abs!=root{return nil,"",fmt.Errorf("different canonical startup registration directory")}
    path:=filepath.Join(root,s.StartupManifestFile)
    b,err:=typedIRSelectedSourceRead(path,2<<20)
    if err!=nil||typedIRManualDigest(b)!=s.StartupManifestSHA256{return nil,"",fmt.Errorf("different exact retained V12 startup manifest")}
    if _,err=typedIRDecodeArchivedOwnedStartupSupplement(b);err!=nil{return nil,"",err}
    return b,path,nil
}
func typedIRCallableRegistrationSignature(t types.Type)bool{
    sig,ok:=t.(*types.Signature)
    return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        sig.Params().Len()==0&&sig.Results().Len()==1&&types.Identical(sig.Results().At(0).Type(),types.NewSlice(types.Typ[types.Uintptr]))
}
func typedIRCallableRegistrationExtent(p *IRProgram,f *ast.File,n ast.Node,file string,sha string,lo,hi int,digest string)bool{
    if p==nil||p.Compiler==nil||f==nil||n==nil{return false}
    fid:=p.fileIDs[f];if fid==0||int(fid)>=len(p.Files){return false}
    row:=p.Files[fid];tf:=p.Compiler.fs.File(f.Pos())
    return row.AST==f&&row.Path==file&&tf!=nil&&tf.Size()==len(row.Source)&&
        typedIRManualDigest(row.Source)==sha&&p.Compiler.fs.File(n.Pos())==tf&&p.Compiler.fs.File(n.End())==tf&&
        lo>=0&&hi>lo&&hi<=len(row.Source)&&tf.Offset(n.Pos())==lo&&tf.Offset(n.End())==hi&&typedIRManualDigest(row.Source[lo:hi])==digest
}
func typedIRCallableRegistrationStockLink(p *IRProgram,s typedIRArchivedOwnedCallableRegistrationSpec)error{
    fail:=func()error{return fmt.Errorf("different selected stock linkname source identity (no link resolution): %s",s.BodylessID)}
    if p.archiveSource==nil||!p.StockPaths[s.LinkPackage]{return fail()}
    // The outer ordinary loader installs its final StockProfile only
    // after source binding. Use the same frozen archived driver rows
    // here, not a second source selection or a guessed stock path.
    a:=p.archiveSource;env:=a.env
    profile:=&typedIRStockProfile{GoRoot:env.GOROOT,GoVersion:env.GOVERSION,GoOS:env.GOOS,GoArch:env.GOARCH,
        GoFlags:env.GOFLAGS,GoAMD64:env.GOAMD64,GoExperiment:env.GOEXPERIMENT,
        packages:map[string]GoPackage{},compiledGoFiles:map[string][]string{}}
    for _,row:=range a.rows{
        if row.ImportPath!=s.LinkPackage{continue}
        if profile.packages[s.LinkPackage].ImportPath!=""||!row.Standard||!row.Goroot{return fail()}
        profile.packages[s.LinkPackage]=row.GoPackage
        profile.compiledGoFiles[s.LinkPackage]=row.CompiledGoFiles
    }
    meta,ok:=profile.packages[s.LinkPackage]
    if !ok||meta.Name==""{return fail()}
    raw,err:=typedIRProcessExitPinned(profile,typedIRProcessExitSourcePin{s.LinkPackage,meta.Name,s.LinkGoFile,s.LinkGoSHA256,false})
    if err!=nil{return err}
    fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,s.LinkGoFile,raw,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{return err}
    tf:=fs.File(file.Pos());if tf==nil||tf.Size()!=len(raw){return fail()}
    found:=0
    for _,node:=range file.Decls{
        d,ok:=node.(*ast.FuncDecl)
        if !ok||d.Name.Name!=s.LinkName{continue}
        if d.Recv!=nil||d.Body==nil||d.Type.TypeParams!=nil||d.Type.Params==nil||len(d.Type.Params.List)!=0||
            d.Type.Results==nil||len(d.Type.Results.List)!=1||len(d.Type.Results.List[0].Names)!=0||
            tf.Offset(d.Pos())!=s.LinkDeclStart||tf.Offset(d.End())!=s.LinkDeclEnd||s.LinkDeclEnd>len(raw)||
            typedIRManualDigest(raw[s.LinkDeclStart:s.LinkDeclEnd])!=s.LinkDeclSHA256{return fail()}
        sl,ok:=d.Type.Results.List[0].Type.(*ast.ArrayType);if !ok||sl.Len!=nil{return fail()}
        id,ok:=sl.Elt.(*ast.Ident);if !ok||id.Name!="uintptr"{return fail()}
        count:=0
        if d.Doc!=nil{for _,c:=range d.Doc.List{if c.Text=="//go:linkname "+s.LinkName{count++}}}
        if count!=1{return fail()}
        found++
    }
    if found!=1{return fail()}
    return nil
}

func typedIRBindArchivedOwnedCallableRegistrations(p *IRProgram,s *typedIRArchivedOwnedCallableRegistrationSupplement)(*typedIRArchivedOwnedCallableRegistrationPlan,error){
    if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||p.archiveSource.graph.ownedSource==nil||
        p.ownedV7==nil||!p.ownedV7.archiveSourceIntent()||p.ownedV7.program!=nil||p.manualPlan!=nil||s==nil||
        s.Schema!=typedIROwnedV13Schema||s.SourcePolicy!=typedIROwnedV13SourcePolicy{return nil,fmt.Errorf("missing exact opaque callable registration source-only transaction")}
    a:=p.archiveSource.graph.ownedSource
    if a.compiler!=p.Compiler||a.report==nil||!a.report.Complete||a.report.StartupRoots==nil||!a.report.StartupRoots.Complete||
        a.report.SourceReferences==nil||!a.report.SourceReferences.Complete{return nil,fmt.Errorf("missing exact complete selected callable registration source census")}
    out:=&typedIRArchivedOwnedCallableRegistrationPlan{program:p,byOrigin:map[*types.Func]*typedIRArchivedOwnedCallableRegistrationBinding{},rows:[]typedIRArchivedOwnedCallableRegistrationReceipt{}}
    for _,spec:=range s.Registrations{
        fail:=func()(*typedIRArchivedOwnedCallableRegistrationPlan,error){return nil,fmt.Errorf("different exact opaque callable startup registration: %s",spec.BodylessID)}
        pkg:=p.Compiler.pkgs[spec.Package];if pkg==nil||pkg.Type==nil||pkg.Info==nil{return fail()}
        fnName:=strings.TrimPrefix(spec.BodylessID,"go.func/v1:"+spec.Package+"#")
        fn,ok:=pkg.Type.Scope().Lookup(fnName).(*types.Func)
        body:=a.bodylessOrigins[fn]
        if !ok||fn==nil||fn.Pkg()!=pkg.Type||fn.Origin()!=fn||!typedIRCallableRegistrationSignature(fn.Type())||
            body==nil||!a.bodyless(pkg,body.decl,fn)||body.id!=spec.BodylessID||body.goFile!=spec.GoFile||
            body.goSHA256!=spec.GoSHA256||body.declarationStart!=spec.BodylessStart||body.declarationEnd!=spec.BodylessEnd||
            body.declarationSHA256!=spec.BodylessSHA256||
            !typedIRCallableRegistrationExtent(p,body.file,body.decl,spec.GoFile,spec.GoSHA256,spec.BodylessStart,spec.BodylessEnd,spec.BodylessSHA256){return fail()}
        linkDirective:="//go:linkname "+fnName+" "+spec.LinkPackage+"."+spec.LinkName
        directives:=0
        if body.decl.Doc!=nil{for _,c:=range body.decl.Doc.List{if strings.HasPrefix(c.Text,"//go:linkname"){if c.Text!=linkDirective{return fail()};directives++}}}
        if directives!=1{return fail()}
        if err:=typedIRCallableRegistrationStockLink(p,spec);err!=nil{return nil,err}
        nativeCount:=0
        for _,row:=range a.native{if row.Package==spec.Package{
            if row.ExportBytes!=spec.ArchiveBytes||row.ExportSHA256!=spec.ArchiveSHA256{return fail()}
            nativeCount++
        }}
        if nativeCount!=1{return fail()}
        globalName:=strings.TrimPrefix(spec.GlobalID,"go.global/v1:"+spec.Package+"#")
        global,ok:=pkg.Type.Scope().Lookup(globalName).(*types.Var)
        if !ok||global==nil||global.Exported()||typedIRArchiveDiagnosticGlobalID(global)!=spec.GlobalID||
            !types.Identical(global.Type(),fn.Type()){return fail()}
        globalCount:=0
        for _,row:=range a.report.SourceReferences.Globals{if row.ID==spec.GlobalID{
            if row.Package!=spec.Package||row.GoFile!=spec.GlobalGoFile||row.GoSHA256!=spec.GlobalGoSHA256||
                row.Start!=spec.GlobalStart||row.End!=spec.GlobalEnd||row.SHA256!=spec.GlobalSHA256{return fail()}
            globalCount++
        }}
        if globalCount!=1{return fail()}
        declCount:=0
        for _,file:=range pkg.Files{for _,node:=range file.Decls{
            gen,ok:=node.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
            for _,raw:=range gen.Specs{
                vs,ok:=raw.(*ast.ValueSpec);if !ok{continue}
                for _,id:=range vs.Names{if pkg.Info.Defs[id]==global{
                    if len(vs.Names)!=1||len(vs.Values)!=0||vs.Type==nil||
                        !typedIRCallableRegistrationExtent(p,file,vs,spec.GlobalGoFile,spec.GlobalGoSHA256,spec.GlobalStart,spec.GlobalEnd,spec.GlobalSHA256){return fail()}
                    declCount++
                }}
            }
        }}
        if declCount!=1{return fail()}
        for _,init:=range pkg.Info.InitOrder{if init==nil{return fail()};for _,v:=range init.Lhs{if v==global{return fail()}}}
        // Exact original explicit init ordering, root extent and checked
        // sole function-value assignment. No call is fabricated.
        ordinal:=0
        var assign *ast.AssignStmt;var use,lhsID *ast.Ident
        for _,file:=range pkg.Files{for _,node:=range file.Decls{
            d,ok:=node.(*ast.FuncDecl);if !ok||d.Recv!=nil||d.Name.Name!="init"{continue}
            index:=ordinal;ordinal++
            if index!=spec.RootOrdinal{continue}
            if d.Body==nil||len(d.Body.List)!=1||
                !typedIRCallableRegistrationExtent(p,file,d,spec.GoFile,spec.GoSHA256,spec.RootStart,spec.RootEnd,spec.RootSHA256){return fail()}
            assign,ok=d.Body.List[0].(*ast.AssignStmt)
            if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail()}
            use,ok=ast.Unparen(assign.Rhs[0]).(*ast.Ident)
            if !ok||pkg.Info.Uses[use]!=fn||!typedIRCallableRegistrationExtent(p,file,use,spec.GoFile,spec.GoSHA256,spec.UseStart,spec.UseEnd,spec.UseSHA256){return fail()}
            lhsID,ok=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
            if !ok||pkg.Info.Uses[lhsID]!=global{return fail()}
        }}
        rootCount:=0
        for _,row:=range a.report.StartupRoots.Packages{if row.Package==spec.Package{
            if row.Index!=spec.NativePackageIndex||len(row.InitFunctions)!=ordinal||spec.RootOrdinal>=len(row.InitFunctions)||
                row.InitFunctions[spec.RootOrdinal]!=spec.RootOwner{return fail()}
            // The source declaration's physical owner is also retained
            // by the complete reference census below.
            rootCount++
        }}
        if rootCount!=1||assign==nil||use==nil||lhsID==nil||out.byOrigin[fn]!=nil{return fail()}
        // Reconstruct the complete checked use identities across all
        // selected source packages, including otherwise unentered bodies.
        functionUses,globalUses:=0,0
        actualRefs:=map[string]typedIRArchivedOwnedCallableRegistrationReference{}
        for _,name:=range p.Compiler.keys(){
            actual:=p.Compiler.pkgs[name];if actual==nil||actual.Info==nil{return fail()}
            seen:=map[*ast.Ident]bool{}
            for _,file:=range actual.Files{
                fid:=p.fileIDs[file];if fid==0||int(fid)>=len(p.Files){return fail()}
                physical:=p.Files[fid];tf:=p.Compiler.fs.File(file.Pos())
                if physical.AST!=file||tf==nil||tf.Size()!=len(physical.Source){return fail()}
                parents:=typedIRDiagnosticParents(file)
                var malformed bool
                ast.Inspect(file,func(n ast.Node)bool{
                    id,ok:=n.(*ast.Ident);if !ok{return true}
                    obj:=actual.Info.Uses[id]
                    if obj!=fn&&obj!=global{return true}
                    if seen[id]||parents.ambiguous[id]||p.Compiler.fs.File(id.Pos())!=tf||p.Compiler.fs.File(id.End())!=tf{
                        malformed=true;return false
                    }
                    seen[id]=true
                    if obj==fn{functionUses++;if actual!=pkg||id!=use{malformed=true;return false};return true}
                    globalUses++
                    // The selected global is private to its real checked
                    // package. Its exact identifier, not a selector or
                    // another textual name, supplies this source place.
                    if actual!=pkg{malformed=true;return false}
                    lo,hi:=tf.Offset(id.Pos()),tf.Offset(id.End())
                    if lo<0||hi<=lo||hi>len(physical.Source){malformed=true;return false}
                    key:=fmt.Sprintf("%s:%d:%d",physical.Path,lo,hi)
                    if _,duplicate:=actualRefs[key];duplicate{malformed=true;return false}
                    actualRefs[key]=typedIRArchivedOwnedCallableRegistrationReference{
                        Access:typedIRArchiveDiagnosticGlobalAccess(id,parents),GoFile:physical.Path,
                        GoSHA256:typedIRManualDigest(physical.Source),Start:lo,End:hi,
                        SHA256:typedIRManualDigest(physical.Source[lo:hi])}
                    return true
                })
                if malformed{return fail()}
            }
            for id,obj:=range actual.Info.Uses{if (obj==fn||obj==global)&&!seen[id]{return fail()}}
        }
        if functionUses!=1||globalUses!=len(spec.GlobalReferences)||len(actualRefs)!=globalUses{return fail()}
        refs:=[]typedIRArchivedOwnedCallableRegistrationReference{}
        fnRows:=0
        for _,row:=range a.report.SourceReferences.Sites{
            if row.Target==spec.BodylessID{
                if row.Kind!="function_value"||row.Owner!=spec.RootOwner||row.GoFile!=spec.GoFile||row.GoSHA256!=spec.GoSHA256||
                    row.Start!=spec.UseStart||row.End!=spec.UseEnd||row.SHA256!=spec.UseSHA256{return fail()}
                fnRows++
            }
            if row.Target==spec.GlobalID{
                if row.Kind!="global"{return fail()}
                if row.Access=="write"{
                    tf:=p.Compiler.fs.File(lhsID.Pos())
                    if tf==nil||row.Owner!=spec.RootOwner||row.GoFile!=spec.GoFile||
                        tf.Offset(lhsID.Pos())!=row.Start||tf.Offset(lhsID.End())!=row.End{return fail()}
                }
                key:=fmt.Sprintf("%s:%d:%d",row.GoFile,row.Start,row.End)
                actual,ok:=actualRefs[key]
                expected:=typedIRArchivedOwnedCallableRegistrationReference{row.Owner,row.Access,row.GoFile,row.GoSHA256,row.Start,row.End,row.SHA256}
                actual.Owner=row.Owner
                if !ok||actual!=expected{return fail()}
                delete(actualRefs,key)
                refs=append(refs,expected)
            }
        }
        if fnRows!=1||len(actualRefs)!=0||!reflect.DeepEqual(refs,spec.GlobalReferences){return fail()}
        receipt:=typedIRArchivedOwnedCallableRegistrationReceipt{spec,"exact_checked_source_registration_opaque_callable_storage_and_effect_unresolved_no_linkage_or_provider",typedIRDiagnosticTypeDisplay(fn.Type())}
        binding:=&typedIRArchivedOwnedCallableRegistrationBinding{fn,use,assign,global,receipt}
        out.byOrigin[fn]=binding;out.rows=append(out.rows,receipt)
    }
    return out,nil
}
func(p *typedIRArchivedOwnedCallableRegistrationPlan) receipts()[]typedIRArchivedOwnedCallableRegistrationReceipt{
    if p==nil{return nil};return append([]typedIRArchivedOwnedCallableRegistrationReceipt(nil),p.rows...)
}
func(p *typedIRArchivedOwnedCallableRegistrationPlan) matchOrigin(fn *types.Func)(string,bool){
    if p==nil||p.program==nil||fn==nil||fn.Origin()!=fn{return "",false}
    row:=p.byOrigin[fn];if row==nil||row.origin!=fn||row.global==nil||row.assignment==nil{return "",false}
    return row.receipt.Spec.BodylessID,true
}
func(p *typedIRArchivedOwnedCallableRegistrationPlan) checkUse(fn *types.Func,use ast.Node)(string,bool){
    id,ok:=p.matchOrigin(fn);if !ok{return "",false}
    row:=p.byOrigin[fn]
    if use==nil||use!=row.use||len(row.assignment.Rhs)!=1||ast.Unparen(row.assignment.Rhs[0])!=row.use{return "",false}
    return id,true
}
