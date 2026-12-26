package compiler

// Source-only ownership for an explicit archived owned-resource cut.
// This admits exact selected source to the checker registry, not native
// object execution, source-body omission, unsafe lowering, or provider
// authority. Every original package initializer remains in the actual
// source graph until a separately verified startup transaction exists.
import (
    "fmt"
    "go/ast"
    "go/types"
    "path"
    "path/filepath"
    "reflect"
    "sort"
    "strings"
)

type typedIRArchivedOwnedNativeFile struct{
    Role string `json:"role"`
    GoPath string `json:"go_path"`
    Bytes int64 `json:"bytes"`
    SHA256 string `json:"sha256"`
}
type typedIRArchivedOwnedNativePackage struct{
    Package string `json:"package"`
    Files []typedIRArchivedOwnedNativeFile `json:"files"`
    ExportSHA256 string `json:"export_sha256,omitempty"`
    ExportBytes int64 `json:"export_bytes,omitempty"`
    Disposition string `json:"disposition"`
}
type typedIRArchivedOwnedSource struct{
    compiler *Compiler
    profile typedIRGoEnvironment
    report *typedIRArchiveDiagnosticCheckedSource
    native []typedIRArchivedOwnedNativePackage
    bodylessOrigins map[*types.Func]*typedIRSelectedBodylessReceipt
}

func newTypedIRArchivedOwnedSource(root string,profile typedIRGoEnvironment,l *typedIRLoader,checked *typedIRArchiveDiagnosticCheckedSource,
    rows map[string]typedIRSelectedListPackage,source map[string]bool,planned map[string]typedIRArchivedModulePin,
    modules map[string]*typedIRArchivedModuleSnapshot,pin typedIRArchivedGraphPin,main string)(*typedIRArchivedOwnedSource,error){
    if l==nil||l.c==nil||l.c.root!=root||!typedIRDependencyCapsuleProfile(profile)||checked==nil||!checked.Complete||
        checked.TypecheckedPackages!=len(source)||len(checked.Packages)!=len(source)||checked.SourceCalls==nil||!checked.SourceCalls.Complete||
        checked.SourceReferences==nil||!checked.SourceReferences.Complete||checked.StartupRoots==nil||!checked.StartupRoots.Complete{
        return nil,fmt.Errorf("missing complete actual archived owned checked source registry")
    }
    out:=&typedIRArchivedOwnedSource{compiler:l.c,profile:profile,report:checked,native:[]typedIRArchivedOwnedNativePackage{},
        bodylessOrigins:map[*types.Func]*typedIRSelectedBodylessReceipt{}}
    locals:=map[string]bool{}
    var nativeBytes int64
    for _,owner:=range checked.Packages{
        if owner.Status!="source_typechecked"{return nil,fmt.Errorf("unproved actual archived owned source package: %s",owner.Package)}
        pkg:=l.c.pkgs[owner.Package];row:=rows[owner.Package]
        if pkg==nil||pkg.Info==nil||pkg.Type==nil||pkg.State!=2||pkg.Type.Path()!=owner.Package||!source[owner.Package]||
            row.ImportPath!=owner.Package||row.Module==nil||row.Module.Replace!=nil||len(pkg.Files)!=len(owner.Sources){
            return nil,fmt.Errorf("different actual archived owned checked source owner: %s",owner.Package)
        }
        expectedDecl:=map[string]typedIRArchiveDiagnosticSourceDeclaration{}
        for _,d:=range owner.Declarations{if expectedDecl[d.ID].ID!=""{return nil,fmt.Errorf("duplicate actual archived owned source declaration")};expectedDecl[d.ID]=d}
        for j,f:=range pkg.Files{
            raw,ok:=l.captured[f];tf:=l.c.fs.File(f.Pos());physical:=owner.Sources[j]
            if !ok||tf==nil||tf.Size()!=len(raw)||externalSHA(raw)!=physical.SHA256||len(raw)!=physical.Bytes{return nil,fmt.Errorf("different actual archived owned parser file")}
            rel,err:=filepath.Rel(root,tf.Name());if err!=nil||filepath.ToSlash(rel)!=physical.GoFile{return nil,fmt.Errorf("different actual archived owned logical source file")}
            if row.Module.Main{
                if locals[physical.GoFile]||pin.LocalSourceSHA[physical.GoFile]!=physical.SHA256{return nil,fmt.Errorf("different actual archived owned local source pin")}
                locals[physical.GoFile]=true
            }
            for _,node:=range f.Decls{
                d,ok:=node.(*ast.FuncDecl);if !ok{continue}
                got,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,pkg,f,typedIRArchiveDiagnosticPhysicalFile{physical.GoFile,raw},d,main)
                if err!=nil{return nil,err}
                want,ok:=expectedDecl[got.ID]
                if !ok||got!=want{return nil,fmt.Errorf("different actual archived owned declaration extent")}
                delete(expectedDecl,got.ID)
                if d.Body!=nil{continue}
                fn,_:=pkg.Info.Defs[d.Name].(*types.Func)
                if fn==nil||fn.Origin()!=fn||out.bodylessOrigins[fn]!=nil||want.Role!="bodyless"||want.Status!="bodyless_source_checked_unprobed"{
                    return nil,fmt.Errorf("different actual archived owned bodyless source declaration")
                }
                out.bodylessOrigins[fn]=&typedIRSelectedBodylessReceipt{pkg:pkg,decl:d,origin:fn,file:f,
                    id:want.ID,goFile:want.GoFile,goSHA256:want.GoSHA256,declarationSHA256:want.DeclarationSHA256,
                    declarationStart:want.Start,declarationEnd:want.End}
            }
        }
        if len(expectedDecl)!=0{return nil,fmt.Errorf("incomplete actual archived owned source declaration roster")}
        // First source-only opaque native scope admits only actual
        // selected Go assembly metadata. No cgo, transformed source,
        // embed/native object inputs or language/compiler flags.
        g:=row.GoPackage
        if len(g.CgoFiles)+len(g.CFiles)+len(g.CXXFiles)+len(g.MFiles)+len(g.HFiles)+len(g.FFiles)+
            len(g.SwigFiles)+len(g.SwigCXXFiles)+len(g.SysoFiles)+len(g.EmbedFiles)+len(g.EmbedPatterns)!=0{
            return nil,fmt.Errorf("unrepresented actual archived owned non-assembly input: %s",owner.Package)
        }
        if len(g.SFiles)+len(g.IgnoredOtherFiles)==0{continue}
        observed:=typedIRArchivedOwnedNativePackage{Package:owner.Package,Files:[]typedIRArchivedOwnedNativeFile{},
            Disposition:"source_only_native_inputs_no_callable_or_linkage_authority"}
        var snapshot *typedIRArchivedModuleSnapshot
        var prefix string
        base:=g.Dir
        if !row.Module.Main{
            authority:=planned[owner.Package];snapshot=modules[authority.Path]
            dir,_,part,err:=typedIRArchivedPackageLocation(profile.GOMODCACHE,row,authority,snapshot)
            if err!=nil{return nil,err};base,prefix=dir,part
        }
        seen:=map[string]bool{}
        for _,group:=range []struct{role string;names []string}{{"selected_assembly",g.SFiles},{"ignored_other",g.IgnoredOtherFiles}}{
            for _,name:=range group.names{
                if name==""||filepath.Base(name)!=name||!typedIRSelectedSourceRelative(name)||seen[name]||
                    group.role=="selected_assembly"&&!strings.HasSuffix(name,".s"){
                    return nil,fmt.Errorf("different actual archived owned native file identity: %s",owner.Package)
                }
                seen[name]=true
                body,err:=typedIRSelectedSourceRead(filepath.Join(base,name),8<<20)
                if err!=nil{return nil,err}
                hash:=externalSHA(body);logical:=""
                if snapshot!=nil{
                    member,ok:=snapshot.members[prefix+name]
                    if !ok||member.size!=int64(len(body))||member.sha!=hash{return nil,fmt.Errorf("different authenticated archived owned native source member")}
                    logical=path.Join("@modules",row.Module.Path+"@"+row.Module.Version,prefix,name)
                }else{
                    rel,err:=filepath.Rel(root,filepath.Join(base,name));if err!=nil||!typedIRSelectedSourceRelative(rel){return nil,fmt.Errorf("different actual local owned native path")}
                    logical=filepath.ToSlash(rel)
                }
                observed.Files=append(observed.Files,typedIRArchivedOwnedNativeFile{group.role,logical,int64(len(body)),hash})
            }
        }
        if len(g.SFiles)!=0{
            if !filepath.IsAbs(row.Export)||!in(profile.GOCACHE,row.Export){
                return nil,fmt.Errorf("missing actual archived owned selected export archive: %s",owner.Package)
            }
            raw,err:=typedIRSelectedSourceRead(row.Export,128<<20)
            if err!=nil||len(raw)<8||string(raw[:8])!="!<arch>\n"{
                return nil,fmt.Errorf("different actual archived owned selected export archive: %s",owner.Package)
            }
            nativeBytes+=int64(len(raw));if nativeBytes>512<<20{return nil,fmt.Errorf("archived owned export archive aggregate exceeded bound")}
            observed.ExportSHA256,observed.ExportBytes=externalSHA(raw),int64(len(raw))
        }
        sort.Slice(observed.Files,func(i,j int)bool{return observed.Files[i].GoPath<observed.Files[j].GoPath})
        out.native=append(out.native,observed)
    }
    if len(locals)!=len(pin.LocalSourceSHA)||len(out.bodylessOrigins)!=checked.BodylessDeclarations{return nil,fmt.Errorf("incomplete actual archived owned source custody")}
    sort.Slice(out.native,func(i,j int)bool{return out.native[i].Package<out.native[j].Package})
    return out,nil
}
func(a *typedIRArchivedOwnedSource) bodyless(pkg *Package,d *ast.FuncDecl,fn *types.Func)bool{
    if a==nil||a.compiler==nil||pkg==nil||pkg.Info==nil||pkg.Type==nil||d==nil||fn==nil||d.Body!=nil||fn.Origin()!=fn{return false}
    row:=a.bodylessOrigins[fn]
    return row!=nil&&row.pkg==pkg&&row.decl==d&&row.origin==fn&&row.file!=nil&&a.compiler.pkgs[pkg.ImportPath]==pkg&&pkg.Info.Defs[d.Name]==fn
}
func typedIRSameArchivedOwnedSource(a,b *typedIRArchivedOwnedSource)bool{
    if (a==nil)!=(b==nil){return false};if a==nil{return true}
    return a.profile==b.profile&&reflect.DeepEqual(a.report,b.report)&&reflect.DeepEqual(a.native,b.native)
}
