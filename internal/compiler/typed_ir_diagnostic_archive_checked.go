package compiler

// A failed emitting archive selection may still have independently
// authenticated original Go source owners. This is a separate disposable
// source-only checker. It never builds an IRProgram, emits a crate, binds
// manual adapters or admits a foreign implementation. The original
// selection's first refusal is not replaced by this diagnostic census.
import (
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "os"
    "path"
    "path/filepath"
    "slices"
    "sort"
    "strconv"
    "strings"
)

type typedIRArchiveDiagnosticSourceFile struct{
    GoFile string `json:"go_file"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
}

type typedIRArchiveDiagnosticSourceDeclaration struct{
    ID string `json:"id"`
    Function string `json:"function"`
    Role string `json:"role"`
    Generic bool `json:"generic"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoFileVersion string `json:"go_file_version"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256,omitempty"`
    Signature string `json:"go_signature"`
    Start int `json:"go_start"`
    End int `json:"go_end"`
    Line int `json:"line"`
    Column int `json:"column"`
    Status string `json:"status"` // source_checked_unprobed or bodyless_source_checked_unprobed; no IR check
}

type typedIRArchiveDiagnosticSourcePackage struct{
    Package string `json:"package"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    BlockingDependencies []string `json:"blocking_dependencies,omitempty"`
    Sources []typedIRArchiveDiagnosticSourceFile `json:"sources"`
    Declarations []typedIRArchiveDiagnosticSourceDeclaration `json:"declarations"`
}

type typedIRArchiveDiagnosticCheckedSource struct{
    Schema string `json:"schema"`
    CensusOnly bool `json:"census_only,omitempty"`
    Complete bool `json:"diagnostic_roster_complete"` // diagnostic roster coverage, not all owners successfully checked
    Failure string `json:"failure,omitempty"`
    Packages []typedIRArchiveDiagnosticSourcePackage `json:"packages"`
    TypecheckedPackages int `json:"typechecked_packages"`
    CheckedDeclarations int `json:"checked_declarations"`
    BodylessDeclarations int `json:"bodyless_declarations"`
    SourceCalls *typedIRArchiveDiagnosticSourceCalls `json:"source_calls,omitempty"`
    SourceReferences *typedIRArchiveDiagnosticSourceReferences `json:"source_references,omitempty"`
    StartupRoots *typedIRArchiveDiagnosticStartupRoots `json:"startup_roots,omitempty"`
    FocusedSourceCalls *typedIRArchiveDiagnosticFocusedCalls `json:"focused_source_calls,omitempty"`
    FocusedBaseWork *typedIRArchiveFocusedBaseWork `json:"focused_base_work,omitempty"`
}

type typedIRArchiveDiagnosticPhysicalFile struct{
    logical string
    raw []byte
}

// The frozen real driver already selected the sources. For diagnostics
// only, require exact GoFiles/CompiledGoFiles membership confined to the
// selected original directory, in the actual compiled order. We do not
// recompute build-tag semantics or use a generated/transformed Go file.
func typedIRArchiveDiagnosticSelectedNames(row typedIRSelectedListPackage)([]string,error){
    p:=row.GoPackage
    if len(p.CgoFiles)+len(p.SwigFiles)+len(p.SwigCXXFiles)!=0{return nil,fmt.Errorf("diagnostic source checker refuses transformed cgo or SWIG sources")}
    compiled,err:=typedIRStockInventoryNames(p.Dir,row.CompiledGoFiles,true)
    if err!=nil||len(compiled)==0||len(compiled)!=len(p.GoFiles){return nil,fmt.Errorf("different actual original Go/compiled source inventory")}
    chosen:=slices.Clone(p.GoFiles)
    sorted:=slices.Clone(compiled)
    sort.Strings(chosen);sort.Strings(sorted)
    if !slices.Equal(chosen,sorted){return nil,fmt.Errorf("different actual original Go/compiled source membership")}
    for i,n:=range chosen{
        if n==""||filepath.Base(n)!=n||!strings.HasSuffix(n,".go")||strings.HasSuffix(n,"_test.go")||i>0&&chosen[i-1]==n{
            return nil,fmt.Errorf("different exact selected original Go basename")
        }
    }
    return compiled,nil
}

// Rejoin the same authenticated module snapshot and exact extracted
// subtree, or the selected pinned local source. Selected native file
// names/directives are observations in the outer admission report;
// no foreign body is opened as a compiler implementation.
func typedIRArchiveDiagnosticSourceOwner(root string,profile typedIRGoEnvironment,row typedIRSelectedListPackage,
    authority typedIRArchivedModulePin,archive *typedIRArchivedModuleSnapshot,pin typedIRArchivedGraphPin,
    direct []string,l *typedIRLoader,base *typedIRArchiveFocusedBaseBudget,cachedFileSHA map[*ast.File]string)(*Package,map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,error){
    p:=&Package{GoPackage:row.GoPackage}
    names,err:=typedIRArchiveDiagnosticSelectedNames(row)
    if err!=nil{return nil,nil,err}
    if row.Module==nil||row.Module.Replace!=nil||len(row.ImportMap)!=0{return nil,nil,fmt.Errorf("different actual diagnostic source owner identity")}
    archived:=!row.Module.Main
    var prefix string
    var sub string
    if archived{
        _,sub,prefix,err=typedIRArchivedPackageLocation(profile.GOMODCACHE,row,authority,archive)
        if err!=nil{return nil,nil,err}
        if err=archive.verifySubtree(profile.GOMODCACHE,sub,prefix);err!=nil{return nil,nil,fmt.Errorf("different actual diagnostic archive subtree: %w",err)}
        if authority.Language==""{
            if err=typedIRAuthenticateArchivedImplicitLanguage(profile);err!=nil{return nil,nil,err}
            l.archivedImplicitLanguage[p]="1.16"
        }
    }else{
        dir,e:=filepath.EvalSymlinks(row.Dir)
        if e!=nil||dir!=row.Dir||!in(root,dir)||row.Module.Dir!=root{return nil,nil,fmt.Errorf("different actual diagnostic local package directory")}
    }
    captures:=map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
    for _,name:=range names{
        var raw []byte
        var logical string
        if archived{
            member,ok:=archive.members[prefix+name]
            if !ok||!member.captured{return nil,nil,fmt.Errorf("missing exact authenticated selected diagnostic Go member")}
            raw=member.source
            logical=path.Join("@modules",authority.Path+"@"+authority.Version,prefix,name)
        }else{
            rel,e:=filepath.Rel(root,filepath.Join(row.Dir,name));logical=filepath.ToSlash(rel)
            if e!=nil||!typedIRSelectedSourceRelative(logical){return nil,nil,fmt.Errorf("different actual diagnostic local source path")}
            raw,e=externalSourceReadCache(root,logical,8<<20)
            if e!=nil{return nil,nil,fmt.Errorf("different exact diagnostic local source bytes")}
        }
        // The focused base budget measures attempted parser input, not
        // only retained successful package owners. Charge before parser
        // allocation and the per-file digest; never refund later refusal.
        if base!=nil{if err=base.spendFile(len(raw));err!=nil{return nil,nil,err}}
        digest:=""
        if !archived||base!=nil{digest=externalSHA(raw)}
        if !archived&&digest!=pin.LocalSourceSHA[logical]{return nil,nil,fmt.Errorf("different exact diagnostic local source bytes")}
        f,e:=parser.ParseFile(l.c.fs,filepath.Join(root,filepath.FromSlash(logical)),raw,parser.ParseComments|parser.SkipObjectResolution)
        if e!=nil{return nil,nil,e}
        if f.Name.Name!=row.Name{return nil,nil,fmt.Errorf("different checked diagnostic package name")}
        for _,im:=range f.Imports{
            dep,e:=strconv.Unquote(im.Path.Value)
            if e!=nil||dep=="C"||!slices.Contains(direct,dep){return nil,nil,fmt.Errorf("unproved actual diagnostic source import: %s",logical)}
        }
        // Directive comments and unsafe's checked type identity are not
        // evaluator input. In particular go:linkname, embed payloads,
        // bodyless assembly and //line do not acquire implementation
        // authority or adjusted physical source offsets here.
        p.Files=append(p.Files,f)
        captures[f]=typedIRArchiveDiagnosticPhysicalFile{logical,raw}
        l.captured[f]=raw
        if base!=nil{cachedFileSHA[f]=digest}
    }
    return p,captures,nil
}

func typedIRArchiveDiagnosticSourceDeclarationFor(l *typedIRLoader,p *Package,f *ast.File,
    physical typedIRArchiveDiagnosticPhysicalFile,d *ast.FuncDecl,main string)(typedIRArchiveDiagnosticSourceDeclaration,error){
    return typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,p,f,physical,d,main,"",nil,nil)
}

// The ordinary checked census keeps its existing hashes and type text.
// Focused diagnostics supply a once-authenticated file digest and bounded
// span/type work, rather than rehashing a whole file for each declaration.
func typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l *typedIRLoader,p *Package,f *ast.File,
    physical typedIRArchiveDiagnosticPhysicalFile,d *ast.FuncDecl,main,fileSHA string,
    spend func(int)error,render func(types.Type)(string,error))(typedIRArchiveDiagnosticSourceDeclaration,error){
    identity,err:=typedIRArchiveDiagnosticSourceDeclarationIdentity(l,p,f,physical,d,main,fileSHA)
    if err!=nil{return typedIRArchiveDiagnosticSourceDeclaration{},err}
    row:=identity.row
    if spend!=nil{if err=spend(row.End-row.Start);err!=nil{return typedIRArchiveDiagnosticSourceDeclaration{},err}}
    if row.GoSHA256==""{row.GoSHA256=externalSHA(physical.raw)}
    row.DeclarationSHA256=externalSHA(physical.raw[row.Start:row.End])
    if render==nil{row.Signature=typedIRDiagnosticTypeDisplay(identity.signature)}else{
        row.Signature,err=render(identity.signature);if err!=nil{return typedIRArchiveDiagnosticSourceDeclaration{},err}
    }
    if d.Body!=nil{
        lo,hi:=identity.bodyLo,identity.bodyHi
        if spend!=nil{if err=spend(hi-lo);err!=nil{return typedIRArchiveDiagnosticSourceDeclaration{},err}}
        row.BodySHA256=externalSHA(physical.raw[lo:hi])
    }
    return row,nil
}

type typedIRArchiveDeclarationIdentity struct {
    row typedIRArchiveDiagnosticSourceDeclaration
    signature *types.Signature
    bodyLo,bodyHi int
}

// A checked identity has exact owner, declaration object, role and
// physical coordinates. It does not hash or render a signature merely
// to locate an unvisited declaration in a focused owner's index.
func typedIRArchiveDiagnosticSourceDeclarationIdentity(l *typedIRLoader,p *Package,f *ast.File,
    physical typedIRArchiveDiagnosticPhysicalFile,d *ast.FuncDecl,main,fileSHA string)(typedIRArchiveDeclarationIdentity,error){
    fail:=func()(typedIRArchiveDeclarationIdentity,error){return typedIRArchiveDeclarationIdentity{},fmt.Errorf("unproved exact checked source-only declaration")}
    if l==nil||l.c==nil||l.c.fs==nil||p==nil||p.Type==nil||p.Info==nil||p.State!=2||f==nil||d==nil||d.Name==nil{return fail()}
    origin,ok:=p.Info.Defs[d.Name].(*types.Func)
    if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=p.Type||origin.Name()!=d.Name.Name||origin.Pos()!=d.Name.Pos(){return fail()}
    sig,ok:=origin.Type().(*types.Signature);if !ok{return fail()}
    tf:=l.c.fs.File(f.Pos())
    if tf==nil||tf.Size()!=len(physical.raw)||!version.IsValid(p.Info.FileVersions[f])||d.Pos()<f.Pos()||d.End()>f.End()||d.End()<=d.Pos(){return fail()}
    start,end:=tf.Offset(d.Pos()),tf.Offset(d.End())
    if start<0||end<=start||end>len(physical.raw){return fail()}
    name,pkg:=origin.Name(),p.Type.Path()
    if pkg==""||strings.Contains(pkg,"#")||!token.IsIdentifier(name){return fail()}
    pos:=l.c.fs.PositionFor(d.Name.Pos(),false)
    if pos.Line<1||pos.Column<1{return fail()}
    row:=typedIRArchiveDiagnosticSourceDeclaration{Function:name,Role:"function",Generic:typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0,
        GoFile:physical.logical,GoSHA256:fileSHA,GoFileVersion:p.Info.FileVersions[f],
        Start:start,End:end,Line:pos.Line,Column:pos.Column,Status:"source_checked_unprobed"}
    if sig.Recv()!=nil{
        if d.Recv==nil{return fail()}
        recv:=types.Unalias(sig.Recv().Type())
        if ptr,ok:=recv.(*types.Pointer);ok{recv=types.Unalias(ptr.Elem())}
        named,ok:=recv.(*types.Named);if !ok||named.Origin()==nil||named.Origin().Obj()==nil{return fail()}
        obj:=named.Origin().Obj()
        if obj.Pkg()!=p.Type||obj.Parent()!=p.Type.Scope()||p.Type.Scope().Lookup(obj.Name())!=obj{return fail()}
        row.Role="method"
        row.ID="go.method/v1:"+pkg+"#"+obj.Name()+"."+name
    }else{
        if d.Recv!=nil{return fail()}
        if name!="init"&&name!="_"&&(origin.Parent()!=p.Type.Scope()||p.Type.Scope().Lookup(name)!=origin){return fail()}
        row.ID="go.func/v1:"+pkg+"#"+name
        if name=="init"{row.Role="init"}else if name=="main"&&pkg==main{row.Role="entry"}else if row.Generic{row.Role="generic_template"}
    }
    if name=="_"||name=="init"{
        row.ID=fmt.Sprintf("go.source-region/v1:%s#%s:%d",pkg,physical.logical,start)
        if name=="_"{row.Role="blank"}
    }
    out:=typedIRArchiveDeclarationIdentity{signature:sig}
    if d.Body==nil{
        row.Role="bodyless"
        row.Status="bodyless_source_checked_unprobed"
    }else{
        lo,hi:=tf.Offset(d.Body.Pos()),tf.Offset(d.Body.End())
        if lo<start||hi<=lo||hi>end{return fail()}
        out.bodyLo,out.bodyHi=lo,hi
    }
    out.row=row
    return out,nil
}

// Rejoin the actually imported opaque package objects to the pinned
// normal driver graph. Export data can retain transitive referenced
// packages, so exact direct source imports are checked separately;
// every observed opaque dependency must lie in its actual selected
// opaque-only transitive closure and use the same importer identity.
// No failed/unavailable selected source owner can appear at any depth.
type typedIRArchiveDiagnosticOpaqueProof struct{
    l *typedIRLoader
    rows map[string]typedIRSelectedListPackage
    source map[string]bool
    direct map[string][]string
    checked map[string]*types.Package
    active map[string]bool
}
func(q *typedIRArchiveDiagnosticOpaqueProof) actualOpaque(path string)bool{
    row,ok:=q.rows[path]
    return ok&&row.ImportPath==path&&row.Standard&&row.Goroot&&!q.source[path]
}
func(q *typedIRArchiveDiagnosticOpaqueProof) closure(owner string)(map[string]bool,error){
    seen:=map[string]bool{}
    stack:=append([]string(nil),q.direct[owner]...)
    for len(stack)!=0{
        path:=stack[len(stack)-1];stack=stack[:len(stack)-1]
        if !q.actualOpaque(path)||path==owner{return nil,fmt.Errorf("different actual opaque-only source dependency closure")}
        if seen[path]{continue}
        seen[path]=true;stack=append(stack,q.direct[path]...)
    }
    return seen,nil
}
func(q *typedIRArchiveDiagnosticOpaqueProof) verify(p *types.Package)error{
    if p==nil||!q.actualOpaque(p.Path()){return fmt.Errorf("unproved opaque checked source dependency owner")}
    path:=p.Path()
    if path=="unsafe"&&p!=types.Unsafe{return fmt.Errorf("different actual canonical unsafe source identity")}
    if prior:=q.checked[path];prior!=nil{
        if prior!=p{return fmt.Errorf("different canonical opaque source dependency identity")}
        return nil
    }
    if q.active[path]{return fmt.Errorf("cyclic opaque source dependency identity")}
    q.active[path]=true;defer delete(q.active,path)
    same,err:=q.l.check(path)
    if err!=nil||same!=p||!p.Complete(){return fmt.Errorf("different actual opaque checked source dependency identity: %s",path)}
    allowed,err:=q.closure(path);if err!=nil{return err}
    for _,dep:=range p.Imports(){
        if dep==nil||!allowed[dep.Path()]{return fmt.Errorf("unproved actual opaque export dependency: %s",path)}
        if err=q.verify(dep);err!=nil{return err}
    }
    q.checked[path]=p
    return nil
}

func typedIRArchiveDiagnosticCheckSource(root string,profile typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage,
    source map[string]bool,planned map[string]typedIRArchivedModulePin,direct map[string][]string,pin typedIRArchivedGraphPin,
    modules map[string]*typedIRArchivedModuleSnapshot,failedModules map[string]error,main string)*typedIRArchiveDiagnosticCheckedSource{
    return typedIRArchiveDiagnosticCheckSourceWithCensus(root,profile,rows,source,planned,direct,pin,modules,failedModules,main,false,"",false,false)
}

func typedIRArchiveDiagnosticCheckSourceWithCensus(root string,profile typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage,
    source map[string]bool,planned map[string]typedIRArchivedModulePin,direct map[string][]string,pin typedIRArchivedGraphPin,
    modules map[string]*typedIRArchivedModuleSnapshot,failedModules map[string]error,main string,censusOnly bool,focus string,localBody,fragment bool,routes ...typedIRArchiveFocusRoute)*typedIRArchiveDiagnosticCheckedSource{
    report,_:=typedIRArchiveCheckedSourceRegistryWithCensus(root,profile,rows,source,planned,direct,pin,modules,failedModules,main,censusOnly,focus,localBody,fragment,routes...)
    return report
}

// The ordinary diagnostic report remains source-only. The independent
// explicit archive-owned acquisition can also consume this SAME exact
// fresh checked registry only when every selected source owner, physical
// declaration, direct import and complete source census was proved.
// Source acquisition never grants lowering, foreign or provider authority.
func typedIRArchiveCheckedSourceRegistry(root string,profile typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage,
    source map[string]bool,planned map[string]typedIRArchivedModulePin,direct map[string][]string,pin typedIRArchivedGraphPin,
    modules map[string]*typedIRArchivedModuleSnapshot,failedModules map[string]error,main string)(result *typedIRArchiveDiagnosticCheckedSource,registry *typedIRLoader){
    return typedIRArchiveCheckedSourceRegistryWithCensus(root,profile,rows,source,planned,direct,pin,modules,failedModules,main,false,"",false,false)
}

func typedIRArchiveCheckedSourceRegistryWithCensus(root string,profile typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage,
    source map[string]bool,planned map[string]typedIRArchivedModulePin,direct map[string][]string,pin typedIRArchivedGraphPin,
    modules map[string]*typedIRArchivedModuleSnapshot,failedModules map[string]error,main string,censusOnly bool,focus string,localBody,fragment bool,routes ...typedIRArchiveFocusRoute)(result *typedIRArchiveDiagnosticCheckedSource,registry *typedIRLoader){
    result=&typedIRArchiveDiagnosticCheckedSource{Schema:"go2rust-archive-diagnostic-checked-source/v1",CensusOnly:censusOnly,Packages:[]typedIRArchiveDiagnosticSourcePackage{}}
    var base *typedIRArchiveFocusedBaseBudget
    var cachedFileSHA map[*ast.File]string
    if censusOnly&&focus!=""{
        base=&typedIRArchiveFocusedBaseBudget{}
        cachedFileSHA=map[*ast.File]string{}
        defer func(){if result!=nil{work:=base.work;result.FocusedBaseWork=&work}}()
    }
    refuseBase:=func(err error)*typedIRArchiveDiagnosticCheckedSource{
        return &typedIRArchiveDiagnosticCheckedSource{Schema:"go2rust-archive-diagnostic-checked-source/v1",CensusOnly:censusOnly,
            Failure:err.Error(),Packages:[]typedIRArchiveDiagnosticSourcePackage{}}
    }
    // No incomplete scratch escapes if a source-only checker itself cannot
    // form the census. The ordinary first refusal is owned by the caller.
    defer func(){if r:=recover();r!=nil{registry=nil;result=&typedIRArchiveDiagnosticCheckedSource{Schema:"go2rust-archive-diagnostic-checked-source/v1",CensusOnly:censusOnly,Failure:"independent source checker interrupted",Packages:[]typedIRArchiveDiagnosticSourcePackage{}}}}()
    c:=&Compiler{root:root,fs:token.NewFileSet(),pkgs:map[string]*Package{},files:map[string][]byte{},workspaceOff:true}
    l:=&typedIRLoader{c:c,sizes:types.SizesFor("gc","amd64"),captured:map[*ast.File][]byte{},archivedImplicitLanguage:map[*Package]string{}}
    l.external=importer.ForCompiler(c.fs,"gc",func(n string)(io.ReadCloser,error){
        if source[n]||!filepath.IsAbs(rows[n].Export){return nil,fmt.Errorf("missing actual opaque export or forbidden selected source fallback: %s",n)}
        return os.Open(rows[n].Export)
    })
    c.ext=l.external
    opaque:=&typedIRArchiveDiagnosticOpaqueProof{l:l,rows:rows,source:source,direct:direct,checked:map[string]*types.Package{},active:map[string]bool{}}
    names:=typedIRArchivedMapKeys(source);sort.Strings(names)
    entries:=map[string]*typedIRArchiveDiagnosticSourcePackage{}
    physical:=map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile{}
    checked:=map[string]bool{}
    for _,name:=range names{
        if !source[name]{continue}
        row:=rows[name]
        item:=&typedIRArchiveDiagnosticSourcePackage{Package:name,Status:"pending",Sources:[]typedIRArchiveDiagnosticSourceFile{},Declarations:[]typedIRArchiveDiagnosticSourceDeclaration{}}
        entries[name]=item
        authority:=planned[name]
        if failure:=failedModules[authority.Path];failure!=nil{item.Status="blocked_by_module";item.Failure=failure.Error();continue}
        p,files,err:=typedIRArchiveDiagnosticSourceOwner(root,profile,row,authority,modules[authority.Path],pin,direct[name],l,base,cachedFileSHA)
        if err!=nil{
            if _,limit:=err.(*typedIRArchiveFocusedBaseLimit);limit{return refuseBase(err),nil}
            item.Status="source_refused";item.Failure=err.Error();continue
        }
        if c.pkgs[name]!=nil{item.Status="source_refused";item.Failure="duplicate selected diagnostic source owner";continue}
        c.pkgs[name]=p;physical[name]=files
        for _,f:=range p.Files{
            v:=files[f]
            digest:=""
            if base!=nil{
                digest=cachedFileSHA[f]
                if digest==""{return refuseBase(fmt.Errorf("missing focused base checked parser digest")),nil}
                if err:=base.spendFileRow(v.logical,digest);err!=nil{return refuseBase(err),nil}
            }else{digest=externalSHA(v.raw)}
            item.Sources=append(item.Sources,typedIRArchiveDiagnosticSourceFile{v.logical,digest,len(v.raw)})
        }
    }
    // A failed selected source owner never falls back to export data.
    // Only dependency-closed prepared packages use the shared Go checker,
    // and a failed check is not reused by independent consumers.
    for {
        progress,pending:=false,false
        for _,name:=range names{
            item:=entries[name];if item==nil||item.Status!="pending"{continue}
            pending=true
            var blocked []string;waiting:=false
            for _,dep:=range direct[name]{
                if !source[dep]{continue}
                other:=entries[dep]
                if checked[dep]{continue}
                if other!=nil&&other.Status=="pending"{waiting=true;continue}
                blocked=append(blocked,dep)
            }
            if len(blocked)!=0{item.Status="blocked_by_dependency";item.BlockingDependencies=blocked;progress=true;continue}
            if waiting{continue}
            progress=true
            p,err:=l.check(name)
            if err!=nil||p==nil||p.Path()!=name||!p.Complete(){
                item.Status="source_typecheck_refused";if err!=nil{item.Failure=err.Error()}else{item.Failure="different checked source-only package identity"};continue
            }
            owner:=c.pkgs[name]
            var imports []string
            valid:=owner!=nil&&owner.Type==p&&owner.State==2
            for _,dep:=range p.Imports(){
                same,e:=l.check(dep.Path());if e!=nil||same!=dep{valid=false}
                if !source[dep.Path()]{if e:=opaque.verify(dep);e!=nil{valid=false;item.Failure=e.Error()}}
                imports=append(imports,dep.Path())
            }
            sort.Strings(imports)
            if !valid||!slices.Equal(imports,direct[name]){
                item.Status="source_typecheck_refused";if item.Failure==""{item.Failure="different actual checked source-only import identity"};continue
            }
            checked[name]=true
            result.TypecheckedPackages++
            item.Status="source_typechecked"
            rows:=[]typedIRArchiveDiagnosticSourceDeclaration{};ids:=map[string]bool{}
            for _,f:=range owner.Files{for _,node:=range f.Decls{
                decl,ok:=node.(*ast.FuncDecl);if !ok{continue}
                var row typedIRArchiveDiagnosticSourceDeclaration
                var e error
                if base==nil{row,e=typedIRArchiveDiagnosticSourceDeclarationFor(l,owner,f,physical[name][f],decl,main)
                }else{
                    digest:=cachedFileSHA[f]
                    if digest==""{return refuseBase(fmt.Errorf("missing focused base checked parser digest")),nil}
                    row,e=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,owner,f,physical[name][f],decl,main,digest,base.spendHash,base.typeText)
                    if _,bounded:=e.(*typedIRArchiveFocusedBaseLimit);bounded{return refuseBase(e),nil}
                }
                if e!=nil||ids[row.ID]{item.Status="source_typechecked_declaration_census_refused";item.Failure="different exact checked source-only declaration census";valid=false;break}
                if base!=nil{if err:=base.spendRow(row);err!=nil{return refuseBase(err),nil}}
                ids[row.ID]=true;rows=append(rows,row)
            };if !valid{break}}
            if valid{
                sort.Slice(rows,func(i,j int)bool{return rows[i].ID<rows[j].ID});item.Declarations=rows
                result.CheckedDeclarations+=len(rows);for _,row:=range rows{if row.Status=="bodyless_source_checked_unprobed"{result.BodylessDeclarations++}}
            }
        }
        if !pending{break}
        if !progress{
            for _,name:=range names{if item:=entries[name];item!=nil&&item.Status=="pending"{item.Status="blocked_by_dependency";item.Failure="unresolved selected source dependency order"}}
            break
        }
    }
    for _,name:=range names{if item:=entries[name];item!=nil{result.Packages=append(result.Packages,*item)}}
    result.Complete=true
    // A census-only receipt deliberately has no graph claims and never
    // returns a checked registry to any source-ownership acquisition.
    if censusOnly{
        if focus!=""{
            var fragmentProfile *typedIRStockProfile
            route:=typedIRArchiveFocusRoute{}
            if len(routes)>0{route=routes[0]}
            if route.RootObservation&&route.RootCutFragment{
                fragmentProfile=typedIRFocusedRootObservationSourceProfile(profile,rows)
                if route.AppendProfile!=""&&fragmentProfile==nil&&typedIRDependencyCapsuleProfile(profile){
                    fragmentProfile=&typedIRStockProfile{GoRoot:profile.GOROOT,GoVersion:profile.GOVERSION,GoOS:profile.GOOS,GoArch:profile.GOARCH,
                        GoFlags:profile.GOFLAGS,GoAMD64:profile.GOAMD64,GoExperiment:profile.GOEXPERIMENT}
                }
            }else if fragment{
                if strings.HasPrefix(focus,"go.method/v1:"){
                    fragmentProfile=typedIRFocusedMethodSearchProfile(profile,rows)
                }else{
                    fragmentProfile=typedIRFocusedLocalFragmentProfile(profile,rows)
                }
            }
            result.FocusedSourceCalls=typedIRArchiveDiagnosticFocusCalls(l,rows,entries,physical,cachedFileSHA,main,focus,localBody,fragment,fragmentProfile,routes...)
        }
        return result,nil
    }
    result.SourceCalls=typedIRArchiveDiagnosticCallSites(l,entries,physical,main)
    result.SourceReferences=typedIRArchiveDiagnosticReferenceCensus(l,entries,physical,main)
    result.StartupRoots=typedIRArchiveDiagnosticStartupRootCensus(l,profile,rows,direct,entries,physical,main)
    // A partial diagnostic census is never an emitting source registry.
    if result.Complete&&result.TypecheckedPackages==len(source)&&len(result.Packages)==len(source)&&
        result.SourceCalls!=nil&&result.SourceCalls.Complete&&result.SourceReferences!=nil&&result.SourceReferences.Complete&&
        result.StartupRoots!=nil&&result.StartupRoots.Complete{
        all:=true
        for _,owner:=range result.Packages{if owner.Status!="source_typechecked"{all=false;break}}
        if all{registry=l}
    }
    return result,registry
}
