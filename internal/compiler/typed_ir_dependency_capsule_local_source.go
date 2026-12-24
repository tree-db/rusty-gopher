package compiler

// Explicit v3 local-source owner roster. The earlier dependency capsule
// schemas still cover only nonlocal dependencies and all local programs are
// generated. In v3 a local source-only owner remains an actual checked
// original package object, not an archive-imported or stock substitute.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
)

type typedIRDependencyCapsuleLocalSpec struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Disposition string `json:"disposition"`
    Provider string `json:"provider"`
    Files []typedIRDependencyCapsuleFileSpec `json:"files"`
    Supported []typedIRDependencyCapsuleMemberSpec `json:"supported"`
    Unsupported []typedIRDependencyCapsuleMemberSpec `json:"unsupported"`
    Effects []typedIRDependencyCapsuleEffectSpec `json:"effects"`
}

func typedIRDependencyCapsuleLocalDecodeRows(raw json.RawMessage) error {
    var rows []json.RawMessage
    if err:=json.Unmarshal(raw,&rows);err!=nil||len(rows)==0{return fmt.Errorf("missing explicit selected local source dispositions")}
    for _,row:=range rows{
        obj,err:=typedIRDependencyCapsuleKeys(row,"path","name","disposition","provider","files","supported","unsupported","effects")
        if err!=nil{return err}
        if err:=typedIRDependencyCapsuleArray(obj["files"],"name","role","sha256");err!=nil{return err}
        for _,k:=range []string{"supported","unsupported"}{
            if err:=typedIRDependencyCapsuleArray(obj[k],"name","kind","reason");err!=nil{return err}
        }
        if err:=typedIRDependencyCapsuleArray(obj["effects"],"file","offset","kind","name","disposition","phase","reason");err!=nil{return err}
    }
    return nil
}

func(p *typedIRDependencyCapsulePlan) localV3() bool {
    return p!=nil&&p.manifest.Schema=="go2rust-dependency-capsules/v3"
}

// A copied internal PackageSpec uses the existing exact physical
// source/member/effect census without masquerading local source as stock
// or external. The manifest's actual LocalSpec pointer stays authoritative.
func typedIRDependencyCapsuleLocalPackageSpec(local *typedIRDependencyCapsuleLocalSpec) *typedIRDependencyCapsulePackageSpec {
    return &typedIRDependencyCapsulePackageSpec{Path:local.Path,Name:local.Name,Provider:local.Provider,
        Role:"local_"+local.Disposition,Files:append([]typedIRDependencyCapsuleFileSpec{},local.Files...),
        Supported:append([]typedIRDependencyCapsuleMemberSpec{},local.Supported...),
        Unsupported:append([]typedIRDependencyCapsuleMemberSpec{},local.Unsupported...),
        Effects:append([]typedIRDependencyCapsuleEffectSpec{},local.Effects...)}
}

func(p *typedIRDependencyCapsulePlan) prepareLocalSpecs() error{
    if !p.localV3(){return nil}
    if err:=typedIRValidateManualResourceSpecs(p.manifest.ManualResources);err!=nil{return err}
    p.localSpecs=map[string]*typedIRDependencyCapsuleLocalSpec{}
    p.localPhysicalSpecs=map[string]*typedIRDependencyCapsulePackageSpec{}
    resource:=&p.manifest.ManualResources[0]
    resourceCount:=0
    for i:=range p.manifest.LocalPackages{
        row:=&p.manifest.LocalPackages[i]
        if !typedIRExternalPackagePath(row.Path)||!token.IsIdentifier(row.Name)||row.Name=="_"||
            p.specs[row.Path]!=nil||p.localSpecs[row.Path]!=nil||len(row.Files)==0||
            row.Supported==nil||row.Unsupported==nil||row.Effects==nil{
            return fmt.Errorf("different explicit local source owner")
        }
        files:=map[string]bool{}
        for _,file:=range row.Files{
            if !typedIRDependencyCapsuleRelative(file.Name)||!typedIRDependencyCapsuleFileRole(file.Role)||
                !typedIRManualCanonicalDigest(file.SHA256)||files[file.Name]{
                return fmt.Errorf("different explicit local source file pin")
            }
            files[file.Name]=true
        }
        switch row.Disposition{
        case typedIRLocalGenerated:
            // Generated locals retain their real checked initializer,
            // declaration and body inventory. No declared local omission.
            if row.Provider!="generated_local"||row.Path==resource.Package||
                len(row.Supported)+len(row.Unsupported)+len(row.Effects)!=0{
                return fmt.Errorf("generated local owner cannot declare a provider or source omission")
            }
        case typedIRLocalSourceOnly:
            if row.Name=="main"{return fmt.Errorf("command source cannot be source-only")}
            wantedMembers:=map[string]string{}
            roots:=map[string]string{} // original Var name -> package-relative physical file candidate
            switch row.Provider{
            case "omitted_local":
                if row.Path==resource.Package{return fmt.Errorf("resource owner has ordinary omitted-local role")}
            case "manual_readonly_resource":
                if row.Path!=resource.Package{return fmt.Errorf("different explicit resource owner path")}
                resourceCount++
                wantedMembers[resource.Type]="type"
                for _,op:=range resource.Operations{if op.Role=="open"{
                    if wantedMembers[op.Function]!=""{return fmt.Errorf("duplicate actual resource type/constructor name")}
                    wantedMembers[op.Function]="function"
                }}
                for _,root:=range resource.ErrorRoots{
                    file:=filepath.Base(filepath.FromSlash(root.GoFile))
                    if roots[root.Variable]!=""||file=="."||!files[file]{return fmt.Errorf("different resource error-root source file candidate")}
                    roots[root.Variable]=file
                }
                if len(wantedMembers)!=2||len(roots)!=2{return fmt.Errorf("incomplete selected resource member/root roles")}
            default:return fmt.Errorf("different explicit local source-only provider")
            }
            if len(row.Supported)!=len(wantedMembers){return fmt.Errorf("different exact supported local source-only member roster")}
            members:=map[string]bool{}
            for _,list:=range [][]typedIRDependencyCapsuleMemberSpec{row.Supported,row.Unsupported}{
                for _,m:=range list{
                    if !token.IsIdentifier(m.Name)||!ast.IsExported(m.Name)||m.Name=="_"||
                        m.Reason==""||members[m.Name]{return fmt.Errorf("different explicit local exported member")}
                    switch m.Kind{case "function","constant","type","variable","builtin":default:return fmt.Errorf("different local exported member kind")}
                    members[m.Name]=true
                }
            }
            for _,m:=range row.Supported{
                if wantedMembers[m.Name]!=m.Kind{return fmt.Errorf("different selected local resource type/constructor member")}
            }
            effects:=map[typedIRStockStartupLocalSite]bool{}
            represented:=map[string]bool{}
            for _,effect:=range row.Effects{
                key:=typedIRStockStartupLocalSite{file:effect.File,offset:effect.Offset,kind:effect.Kind,name:effect.Name}
                if !files[effect.File]||effect.Offset<0||!typedIRDependencyCapsuleEffectRole(effect.Kind)||
                    effect.Name==""||effect.Reason==""||effects[key]{return fmt.Errorf("different explicit local source effect")}
                effects[key]=true
                if effect.Disposition=="represented"&&effect.Phase=="static"{
                    if effect.Kind!="variable"||roots[effect.Name]!=effect.File||represented[effect.Name]{
                        return fmt.Errorf("different explicit resource static source root")
                    }
                    represented[effect.Name]=true
                }else if effect.Disposition!="unrepresented"||effect.Phase!="source_only"{
                    return fmt.Errorf("source-only local owner has unproved effect disposition")
                }
            }
            if len(represented)!=len(roots){return fmt.Errorf("missing explicit represented resource error-root source effect")}
        default:return fmt.Errorf("different explicit selected local source disposition")
        }
        p.localSpecs[row.Path]=row
        p.localPhysicalSpecs[row.Path]=typedIRDependencyCapsuleLocalPackageSpec(row)
    }
    if resourceCount!=1{return fmt.Errorf("missing exact source-only local resource owner")}
    return nil
}

func(p *typedIRDependencyCapsulePlan) recheckLocalSpecs() error{
    if !p.localV3(){
        if p.localSpecs!=nil||p.localPhysicalSpecs!=nil||p.localDisposition!=nil{
            return fmt.Errorf("legacy dependency capsule has local source-only roles")
        }
        return nil
    }
    if len(p.localSpecs)!=len(p.manifest.LocalPackages)||len(p.localPhysicalSpecs)!=len(p.localSpecs){
        return fmt.Errorf("changed explicit local disposition roster")
    }
    for j:=range p.manifest.LocalPackages{
        row:=&p.manifest.LocalPackages[j]
        if p.localSpecs[row.Path]!=row||!reflect.DeepEqual(p.localPhysicalSpecs[row.Path],typedIRDependencyCapsuleLocalPackageSpec(row)){
            return fmt.Errorf("changed exact local manifest owner or physical file pins")
        }
    }
    return nil
}

func(p *typedIRDependencyCapsulePlan) localRoles() map[string]string {
    if !p.localV3(){return nil}
    out:=map[string]string{}
    for path,row:=range p.localSpecs{out[path]=row.Disposition}
    return out
}

func(p *typedIRDependencyCapsulePlan) sourceOnlyOwnerCount() int{
    count:=0
    for _,row:=range p.localSpecs{if row.Disposition==typedIRLocalSourceOnly{count++}}
    return count
}

func(p *typedIRDependencyCapsulePlan) bindSelectedLocals(d *typedIRDependencyCapsuleLocalDisposition) error{
    if !p.localV3()||p.localDisposition!=nil||d==nil||d.selection!=p.selection||
        d.fset!=p.fset||!reflect.DeepEqual(d.roles,p.localRoles())||len(p.owners)!=len(p.specs){
        return fmt.Errorf("different actual selected local capsule source checker")
    }
    if err:=d.revalidate();err!=nil{return err}
    for i:=range p.selection.rows{
        row:=&p.selection.rows[i]
        if !typedIRDependencyCapsuleLocal(row){continue}
        declared:=p.localSpecs[row.ImportPath]
        source:=d.checked(row.ImportPath)
        if declared==nil||source==nil||source.Type==nil||source.Info==nil||
            (declared.Disposition==typedIRLocalGenerated)!=d.generated(source)||
            p.owner(row.ImportPath)!=nil{
            return fmt.Errorf("different bound actual local source-only ownership")
        }
        spec:=p.localPhysicalSpecs[row.ImportPath]
        physical,files,err:=p.physical(row,spec);if err!=nil{return err}
        if !reflect.DeepEqual(physical,p.snapshot.Packages[i]){return fmt.Errorf("changed actual physical local source snapshot")}
        if d.generated(source){continue}
        checked:=d.owners[row.ImportPath]
        if checked==nil||checked.pkg!=source||len(checked.files)!=len(physical.GoFiles)||
            len(checked.imports)!=len(physical.Imports){return fmt.Errorf("different actual local source-only checked owner")}
        for j,original:=range checked.files{
            matches:=0
            for _,file:=range files{
                if file.name==physical.GoFiles[j]{
                    if file.role!="go"||file.path!=original.path||!bytes.Equal(file.raw,original.raw)||file.ast!=nil||
                        original.ast!=source.Files[j]{return fmt.Errorf("different actual local checked parser source")}
                    file.ast=original.ast;matches++
                }
            }
            if matches!=1{return fmt.Errorf("missing actual local original AST")}
        }
        export,err:=p.independent.Import(row.ImportPath);if err!=nil{return err}
        if export==nil||export==source.Type||export.Path()!=row.ImportPath||export.Name()!=row.Name||!export.Complete(){
            return fmt.Errorf("different independent local selected archive scope")
        }
        o:=&typedIRDependencyCapsuleOwner{plan:p,row:row,spec:spec,files:files,direct:physical.Imports,
            physical:physical,Package:source,Source:source,Export:export,imports:append([]*types.Package{},checked.imports...)}
        decls,err:=o.parseSource();if err!=nil{return err}
        if err:=o.effectsCheck();err!=nil{return err}
        if err:=o.memberCheck(decls);err!=nil{return err}
        p.owners[row.ImportPath]=o
    }
    if len(p.owners)!=len(p.specs)+p.sourceOnlyOwnerCount(){
        return fmt.Errorf("different complete actual source-only local owner census")
    }
    p.localDisposition=d
    if _,err:=p.sourceSnapshot();err!=nil{return err}
    return nil
}

// Uses actual original checked source imports across a v3 local cut.
// A source-only local owner never allocates an independent IR package ID.
func(p *typedIRDependencyCapsulePlan) canonicalSourceImport(path string) *types.Package{
    if p==nil{return nil}
    if p.localDisposition!=nil&&p.selection!=nil&&typedIRDependencyCapsuleLocal(p.selection.byPath[path]){
        if q:=p.localDisposition.checked(path);q!=nil{return q.Type}
        return nil
    }
    if o:=p.owner(path);o!=nil&&o.Package!=nil{return o.Package.Type}
    return nil
}
