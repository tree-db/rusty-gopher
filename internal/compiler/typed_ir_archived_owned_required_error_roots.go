package compiler

// Source-only required error-root guard for the explicit archived owned
// cut. A hand operation can report the original source sentinel only if
// that exact original initialized identity remains a required generated
// root. This records its checked source constructor/order, not a Rust
// error provider or a runtime equality/effect proof.
import (
    "fmt"
    "go/types"
)

type typedIRArchivedOwnedRequiredErrorRoot struct{
    GlobalID string `json:"global_id"`
    Package string `json:"package"`
    NativePackageIndex int `json:"native_package_index"`
    GeneratedPackageIndex int `json:"generated_source_package_index"`
    InitOrdinal int `json:"init_ordinal"`
    Owner string `json:"owner"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RHSSHA256 string `json:"rhs_sha256"`
    RHSStart int `json:"rhs_start"`
    RHSEnd int `json:"rhs_end"`
    LHSStart int `json:"lhs_start"`
    LHSEnd int `json:"lhs_end"`
    Disposition string `json:"disposition"`
}

func typedIRArchivedOwnedRequiredErrorRoots(p *IRProgram,m *typedIROwnedV11Manifest)([]typedIRArchivedOwnedRequiredErrorRoot,error){
    if p==nil||p.Compiler==nil||p.archiveSource==nil||p.archiveSource.graph==nil||
        p.archiveSource.graph.ownedSource==nil||p.archiveSource.graph.ownedSource.compiler!=p.Compiler||
        p.archiveSource.graph.checker==nil||p.archiveSource.graph.checker.c!=p.Compiler||
        m==nil||m.Schema!=typedIROwnedV11Schema||m.SourcePolicy!=typedIROwnedV11SourcePolicy{
        return nil,fmt.Errorf("missing exact archived owned source required error-root transaction")
    }
    checked:=p.archiveSource.graph.ownedSource.report
    if checked==nil||!checked.Complete||checked.SourceReferences==nil||!checked.SourceReferences.Complete||
        checked.StartupRoots==nil||!checked.StartupRoots.Complete{return nil,fmt.Errorf("missing actual checked required error-root evidence")}
    pkg:=p.Compiler.pkgs[m.Resource.Package]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=m.Resource.Package||pkg.State!=2{
        return nil,fmt.Errorf("different actual required error-root source owner")
    }
    id:=p.packageIDs[pkg.Type]
    if id==0||int(id)>=len(p.Packages)||p.Packages[id].Source!=pkg{return nil,fmt.Errorf("different actual original error-root source package")}
    generated:=-1
    for i,owner:=range p.InitPackages{if owner==id{if generated!=-1{return nil,fmt.Errorf("duplicate actual error-root startup package")};generated=i}}
    if generated<0{return nil,fmt.Errorf("missing actual original error-root startup package")}
    var ordered *typedIRArchiveDiagnosticInitPackage
    for i:=range checked.StartupRoots.Packages{
        row:=&checked.StartupRoots.Packages[i]
        if row.Package!=pkg.Type.Path(){continue}
        if ordered!=nil||row.Index!=i{return nil,fmt.Errorf("different actual original error-root native package order")}
        ordered=row
    }
    if ordered==nil||len(ordered.Initializers)!=len(pkg.Info.InitOrder){return nil,fmt.Errorf("missing exact original error-root InitOrder")}
    globalDecls:=map[string]typedIRArchiveDiagnosticGlobalDeclaration{}
    for _,g:=range checked.SourceReferences.Globals{
        if globalDecls[g.ID].ID!=""{return nil,fmt.Errorf("duplicate actual original error-root declaration")}
        globalDecls[g.ID]=g
    }
    out:=[]typedIRArchivedOwnedRequiredErrorRoot{}
    seen:=map[string]bool{}
    for _,spec:=range m.ErrorRoots{
        v,ok:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
        global:=typedIRArchiveDiagnosticGlobalID(v)
        if !ok||global==""||seen[global]||!types.Identical(v.Type(),types.Universe.Lookup("error").Type()){
            return nil,fmt.Errorf("different explicit required checked source error root: %s",spec.Variable)
        }
        seen[global]=true
        g,ok:=globalDecls[global]
        if !ok||g.Package!=pkg.Type.Path()||g.GoFile!=spec.GoFile||g.GoSHA256!=spec.GoSHA256||g.SHA256!=spec.DeclarationSHA256{
            return nil,fmt.Errorf("different physical original required error-root declaration: %s",global)
        }
        ordinal:=-1
        for i,init:=range pkg.Info.InitOrder{
            if init==nil{return nil,fmt.Errorf("different actual required error-root checker initialization")}
            for _,lhs:=range init.Lhs{
                if lhs!=v{continue}
                if ordinal!=-1||len(init.Lhs)!=1||!typedIRArchiveDiagnosticCheckedTextErrorRoot(p.archiveSource.graph.checker,pkg,init){
                    return nil,fmt.Errorf("required error root lacks exact canonical checked constant-text constructor: %s",global)
                }
                ordinal=i
            }
        }
        if ordinal<0||ordinal>=len(ordered.Initializers){return nil,fmt.Errorf("missing original required error-root initializer: %s",global)}
        r:=ordered.Initializers[ordinal]
        if r.Index!=ordinal||r.GoFile!=spec.GoFile||r.GoSHA256!=spec.GoSHA256||r.SHA256!=spec.RHSSHA256||
            !r.RHSIsCheckedTextErrorConstructor||len(r.LHS)!=1||r.LHS[0].Name!=spec.Variable||r.LHS[0].Type!=g.Type||
            r.LHS[0].GoStart<g.Start||r.LHS[0].GoEnd>g.End||r.Start<g.Start||r.End>g.End{
            return nil,fmt.Errorf("different actual original required error-root initializer receipt: %s",global)
        }
        out=append(out,typedIRArchivedOwnedRequiredErrorRoot{GlobalID:global,Package:pkg.Type.Path(),
            NativePackageIndex:ordered.Index,GeneratedPackageIndex:generated,InitOrdinal:ordinal,Owner:r.Owner,
            GoFile:r.GoFile,GoSHA256:r.GoSHA256,DeclarationSHA256:g.SHA256,RHSSHA256:r.SHA256,
            RHSStart:r.Start,RHSEnd:r.End,LHSStart:r.LHS[0].GoStart,LHSEnd:r.LHS[0].GoEnd,
            Disposition:"required_original_generated_error_identity_source_checked_no_runtime_grant"})
    }
    return out,nil
}
