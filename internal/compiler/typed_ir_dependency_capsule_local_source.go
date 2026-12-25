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
    "strings"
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
    ForeignSource *typedIRDependencyCapsuleForeignSourceSpec `json:"foreign_source,omitempty"`
    PrivateInitializers []typedIRDependencyCapsulePrivateInitializerSpec `json:"private_initializers,omitempty"`
}

// Separate v4 explicit original-source metadata. The owner path is
// supplied by the same outer local row, never a second path grant.
type typedIRDependencyCapsuleForeignSourceSpec struct {
    Disposition string `json:"disposition"`
    AssemblyFiles []typedIRSelectedAssemblyFile `json:"assembly_files"`
    BodylessFunctions []typedIRSelectedBodylessSpec `json:"bodyless_functions"`
}
type typedIRDependencyCapsulePrivateInitializerSpec struct {
    ID string `json:"id"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    ValueSpecStart int `json:"value_spec_start"`
    ValueSpecEnd int `json:"value_spec_end"`
    ValueSpecSHA256 string `json:"value_spec_sha256"`
    RHSStart int `json:"rhs_start"`
    RHSEnd int `json:"rhs_end"`
    RHSSHA256 string `json:"rhs_sha256"`
    Disposition string `json:"disposition"`
}

const typedIRDependencyCapsuleGeneratedSubset = "generated_subset"
const typedIRDependencyCapsulePrivateClosureRecord = "source_only_unobserved_private_closure_record"

func typedIRDependencyCapsuleLocalDecodeRows(raw json.RawMessage) error {
    return typedIRDependencyCapsuleLocalDecodeRowsVersion(raw,false)
}
func typedIRDependencyCapsuleLocalDecodeRowsVersion(raw json.RawMessage,subsetSchema bool) error {
    var rows []json.RawMessage
    if err:=json.Unmarshal(raw,&rows);err!=nil||len(rows)==0{return fmt.Errorf("missing explicit selected local source dispositions")}
    for _,row:=range rows{
        var header struct{Disposition string `json:"disposition"`}
        if err:=json.Unmarshal(row,&header);err!=nil{return err}
        keys:=[]string{"path","name","disposition","provider","files","supported","unsupported","effects"}
        if header.Disposition==typedIRDependencyCapsuleGeneratedSubset{
            if !subsetSchema{return fmt.Errorf("generated subset requires explicit dependency capsule v4")}
            keys=append(keys,"foreign_source","private_initializers")
        }
        obj,err:=typedIRDependencyCapsuleKeys(row,keys...)
        if err!=nil{return err}
        if header.Disposition==typedIRDependencyCapsuleGeneratedSubset{
            fields,err:=typedIRDependencyCapsuleKeys(obj["foreign_source"],"disposition","assembly_files","bodyless_functions");if err!=nil{return err}
            if err:=typedIRDependencyCapsuleArray(fields["assembly_files"],"file","bytes","sha256");err!=nil{return err}
            if err:=typedIRDependencyCapsuleArray(fields["bodyless_functions"],"id","go_file","go_sha256","declaration_start","declaration_end","declaration_sha256","asm_symbol","directive_start","directive_end","directive_sha256");err!=nil{return err}
            if err:=typedIRDependencyCapsuleArray(obj["private_initializers"],"id","go_file","go_sha256","value_spec_start","value_spec_end","value_spec_sha256","rhs_start","rhs_end","rhs_sha256","disposition");err!=nil{return err}
        }
        if err:=typedIRDependencyCapsuleArray(obj["files"],"name","role","sha256");err!=nil{return err}
        for _,k:=range []string{"supported","unsupported"}{
            if err:=typedIRDependencyCapsuleArray(obj[k],"name","kind","reason");err!=nil{return err}
        }
        if err:=typedIRDependencyCapsuleArray(obj["effects"],"file","offset","kind","name","disposition","phase","reason");err!=nil{return err}
    }
    return nil
}

// localV3 denotes the original explicit local source/resource family,
// also required unchanged by v4. The subset and scalar Errorf cuts are
// separate v4-only selectors.
func(p *typedIRDependencyCapsulePlan) localV3() bool {
    return p!=nil&&(p.manifest.Schema=="go2rust-dependency-capsules/v3"||p.localV4()||p.localV5())
}
func(p *typedIRDependencyCapsulePlan) localV4() bool {
    return p!=nil&&p.manifest.Schema=="go2rust-dependency-capsules/v4"
}
// v5 first local nominal resource keeps the exact complete local source
// roles, without silently importing the v4 foreign/private-init subset.
func(p *typedIRDependencyCapsulePlan) localV5()bool{
    return p!=nil&&p.manifest.Schema=="go2rust-dependency-capsules/v5"
}
func(p *typedIRDependencyCapsulePlan) resourceBorrowDAG()bool{
    return p!=nil&&(p.localV4()||p.localV5())
}
func typedIRDependencyCapsuleLocalGenerated(disposition string)bool{
    return disposition==typedIRLocalGenerated||disposition==typedIRDependencyCapsuleGeneratedSubset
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

// This is a closed declaration policy, not the checked initializer or
// source effect proof. C binds the exact actual original AST/Info rows,
// E independently excludes retained observations, and the final local
// group uses the same actual original source and linked native task.
func(f *typedIRDependencyCapsuleForeignSourceSpec) packageSpec(path string)typedIRSelectedSourceDispositionPackageSpec{
    return typedIRSelectedSourceDispositionPackageSpec{GoPackage:path,Disposition:f.Disposition,
        AssemblyFiles:append([]typedIRSelectedAssemblyFile{},f.AssemblyFiles...),
        BodylessFunctions:append([]typedIRSelectedBodylessSpec{},f.BodylessFunctions...)}
}
func typedIRDependencyCapsuleValidateSubsetSpec(row *typedIRDependencyCapsuleLocalSpec)error{
    if row==nil||row.ForeignSource==nil||row.PrivateInitializers==nil||
        row.ForeignSource.Disposition!=typedIRSelectedUnenteredAssembly||
        len(row.ForeignSource.AssemblyFiles)==0||len(row.ForeignSource.BodylessFunctions)==0||len(row.Effects)==0{
        return fmt.Errorf("missing explicit generated subset source and effect census")
    }
    foreign:=row.ForeignSource.packageSpec(row.Path)
    raw,err:=json.Marshal(typedIRSelectedSourceDispositionsSpec{
        Schema:typedIRSelectedSourceDispositionsSchema,Packages:[]typedIRSelectedSourceDispositionPackageSpec{foreign}})
    if err!=nil{return err}
    // Reuse precisely the existing closed typed foreign declaration
    // parser on this explicit nested policy, never on a second file.
    if _,err=typedIRReadSelectedSourceDispositions(raw);err!=nil{return err}
    files:=map[string]typedIRDependencyCapsuleFileSpec{}
    for _,file:=range row.Files{files[file.Name]=file}
    physical:=func(path,role,sha string)bool{
        if !typedIRSelectedSourceRelative(path){return false}
        f,ok:=files[filepath.Base(filepath.FromSlash(path))]
        return ok&&f.Role==role&&f.SHA256==sha
    }
    known:=map[typedIRStockStartupLocalSite]bool{}
    for _,a:=range foreign.AssemblyFiles{
        if !physical(a.File,"assembly",a.SHA256){return fmt.Errorf("different explicit subset assembly file pin")}
        key:=typedIRStockStartupLocalSite{file:filepath.Base(filepath.FromSlash(a.File)),offset:0,kind:"foreign",name:"assembly"}
        if known[key]{return fmt.Errorf("duplicate selected subset foreign effect")}
        known[key]=true
    }
    // Bodyless lexical Name.Pos and complete original declaration
    // span are distinct. The actual AST-checking receipt supplies the
    // exact Name.Pos; schema matching here only bounds the candidate.
    type bodylessRole struct{file,name string;start,end int}
    bodies:=map[string]bodylessRole{}
    for _,fn:=range foreign.BodylessFunctions{
        name,ok:=typedIRSelectedSourceAsmName(fn.AsmSymbol)
        if !ok||!physical(fn.GoFile,"go",fn.GoSHA256)||bodies[name].name!=""{return fmt.Errorf("different explicit subset bodyless source pin")}
        base:=filepath.Base(filepath.FromSlash(fn.GoFile))
        key:=typedIRStockStartupLocalSite{file:base,offset:fn.DirectiveStart,kind:"directive",name:"//go:noescape"}
        if known[key]{return fmt.Errorf("duplicate selected subset directive effect")}
        known[key]=true
        bodies[name]=bodylessRole{base,name,fn.DeclarationStart,fn.DeclarationEnd}
    }
    private:=map[string]bool{}
    prefix:="go.init-value/v1:"+row.Path+"#"
    for _,init:=range row.PrivateInitializers{
        if !strings.HasPrefix(init.ID,prefix){return fmt.Errorf("different explicit private initializer owner identity")}
        name:=strings.TrimPrefix(init.ID,prefix)
        if !token.IsIdentifier(name)||name=="_"||name=="init"||ast.IsExported(name)||private[name]||
            init.Disposition!=typedIRDependencyCapsulePrivateClosureRecord||
            !physical(init.GoFile,"go",init.GoSHA256)||!typedIRManualCanonicalDigest(init.ValueSpecSHA256)||
            !typedIRManualCanonicalDigest(init.RHSSHA256)||init.ValueSpecStart<0||init.ValueSpecEnd<=init.ValueSpecStart||
            init.RHSStart<=init.ValueSpecStart||init.RHSEnd<=init.RHSStart||init.RHSEnd!=init.ValueSpecEnd{
            return fmt.Errorf("different explicit private singleton initializer source")
        }
        key:=typedIRStockStartupLocalSite{file:filepath.Base(filepath.FromSlash(init.GoFile)),offset:init.ValueSpecStart,kind:"variable",name:name}
        if known[key]{return fmt.Errorf("duplicate explicit private initializer source effect")}
        known[key]=true;private[name]=true
    }
    seen:=map[typedIRStockStartupLocalSite]bool{}
    represented:=0
    for _,effect:=range row.Effects{
        key:=typedIRStockStartupLocalSite{file:effect.File,offset:effect.Offset,kind:effect.Kind,name:effect.Name}
        if files[effect.File].Name==""||effect.Offset<0||effect.Name==""||effect.Reason==""||seen[key]||
            !typedIRDependencyCapsuleEffectRole(effect.Kind){return fmt.Errorf("different explicit generated subset effect row")}
        seen[key]=true
        if effect.Disposition=="unrepresented"&&effect.Phase=="source_only"{
            if known[key]{
                delete(known,key);continue
            }
            body,ok:=bodies[effect.Name]
            if effect.Kind!="bodyless"||!ok||body.file!=effect.File||effect.Offset<body.start||effect.Offset>=body.end{
                return fmt.Errorf("unclassified explicit generated subset source-only effect")
            }
            delete(bodies,effect.Name)
            continue
        }
        if effect.Disposition!="represented"||effect.Phase!="task"||
            (effect.Kind!="variable"&&effect.Kind!="init")||known[key]||
            (effect.Kind=="variable"&&private[effect.Name]){
            return fmt.Errorf("different explicit generated subset represented effect")
        }
        represented++
    }
    if len(known)!=0||len(bodies)!=0||represented==0{return fmt.Errorf("missing complete explicit generated subset source-effect partition")}
    return nil
}

func(p *typedIRDependencyCapsulePlan) prepareLocalSpecs() error{
    if !p.localV3(){return nil}
    if err:=typedIRValidateManualResourceSpecsProfile(p.manifest.ManualResources,p.localV4(),p.localV5());err!=nil{return err}
    if p.localV5(){
        if err:=typedIRValidateManualLocalResourceSpecs(p.manifest.LocalResources);err!=nil{return err}
    }
    p.localSpecs=map[string]*typedIRDependencyCapsuleLocalSpec{}
    p.localPhysicalSpecs=map[string]*typedIRDependencyCapsulePackageSpec{}
    resource:=&p.manifest.ManualResources[0]
    resourceCount,subsetCount:=0,0
    for i:=range p.manifest.LocalPackages{
        row:=&p.manifest.LocalPackages[i]
        if !typedIRExternalPackagePath(row.Path)||!token.IsIdentifier(row.Name)||row.Name=="_"||
            p.specs[row.Path]!=nil||p.localSpecs[row.Path]!=nil||len(row.Files)==0||
            row.Supported==nil||row.Unsupported==nil||row.Effects==nil{
            return fmt.Errorf("different explicit local source owner")
        }
        if row.Disposition!=typedIRDependencyCapsuleGeneratedSubset&&(row.ForeignSource!=nil||row.PrivateInitializers!=nil){
            return fmt.Errorf("unexpected subset metadata on ordinary local source owner")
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
        case typedIRDependencyCapsuleGeneratedSubset:
            if !p.localV4()||row.Provider!="generated_local"||row.Path==resource.Package||row.Name=="main"||
                len(row.Supported)+len(row.Unsupported)!=0{return fmt.Errorf("different explicit generated local subset owner")}
            if err:=typedIRDependencyCapsuleValidateSubsetSpec(row);err!=nil{return err}
            subsetCount++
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
    if p.localV4()!=(subsetCount>0){return fmt.Errorf("missing exact explicit generated local subset roster")}
    if p.localV5(){
        selected:=p.manifest.LocalResources[0]
        owner:=p.localSpecs[selected.Package]
        if owner==nil||owner.Disposition!=typedIRLocalGenerated||owner.Provider!="generated_local"||
            selected.Package==resource.Package||owner.Name=="main"{
            return fmt.Errorf("different explicit v5 local nominal resource generated owner")
        }
    }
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
        if row.Disposition==typedIRDependencyCapsuleGeneratedSubset{
            if !p.localV4(){return fmt.Errorf("legacy capsule contains a generated subset")}
            if err:=typedIRDependencyCapsuleValidateSubsetSpec(row);err!=nil{return err}
        }else if row.ForeignSource!=nil||row.PrivateInitializers!=nil{return fmt.Errorf("unexpected explicit local subset metadata")}
    }
    return nil
}

func(p *typedIRDependencyCapsulePlan) localRoles() map[string]string {
    if !p.localV3(){return nil}
    out:=map[string]string{}
    for path,row:=range p.localSpecs{out[path]=row.Disposition}
    return out
}
func(p *typedIRDependencyCapsulePlan) localSubsetSpecs() map[string]*typedIRDependencyCapsuleLocalSpec{
    if !p.localV4(){return nil}
    out:=map[string]*typedIRDependencyCapsuleLocalSpec{}
    for _,row:=range p.manifest.LocalPackages{
        if row.Disposition==typedIRDependencyCapsuleGeneratedSubset{out[row.Path]=p.localSpecs[row.Path]}
    }
    return out
}
func(p *typedIRDependencyCapsulePlan) localSubsetPrivateSpecs() map[string][]typedIRDependencyCapsulePrivateInitializerSpec{
    if !p.localV4(){return nil}
    out:=map[string][]typedIRDependencyCapsulePrivateInitializerSpec{}
    for path,row:=range p.localSubsetSpecs(){
        if len(row.PrivateInitializers)!=0{out[path]=append([]typedIRDependencyCapsulePrivateInitializerSpec{},row.PrivateInitializers...)}
    }
    return out
}
func(p *typedIRDependencyCapsulePlan) localSubsetForeignSpecs() []typedIRSelectedSourceDispositionPackageSpec{
    if !p.localV4(){return nil}
    out:=[]typedIRSelectedSourceDispositionPackageSpec{}
    for j:=range p.manifest.LocalPackages{
        row:=&p.manifest.LocalPackages[j]
        if row.Disposition==typedIRDependencyCapsuleGeneratedSubset&&row.ForeignSource!=nil{
            out=append(out,row.ForeignSource.packageSpec(row.Path))
        }
    }
    return out
}

func(p *typedIRDependencyCapsulePlan) sourceOnlyOwnerCount() int{
    count:=0
    for _,row:=range p.localSpecs{if row.Disposition==typedIRLocalSourceOnly{count++}}
    return count
}

// Rejoin the generated subset to the original canonical local checker
// and independent selected archive. This is a source/effect inventory,
// not an operation/member policy. Ordinary generated and source-only
// local scopes keep their existing separate paths.
type typedIRDependencyCapsuleSubsetCensus struct {
    source *Package
    spec *typedIRDependencyCapsuleLocalSpec
    effects []typedIRDependencyCapsuleEffectSpec
    local,blockers []typedIRStockStartupLocalSite
}
func(p *typedIRDependencyCapsulePlan) captureGeneratedSubsetCensus(d *typedIRDependencyCapsuleLocalDisposition,
    row *typedIRSelectedListPackage,spec *typedIRDependencyCapsuleLocalSpec,physical typedIRDependencyCapsuleSnapshotPackage,
    files []*typedIRDependencyCapsuleFile)(*typedIRDependencyCapsuleSubsetCensus,error){
    if !p.localV4()||d==nil||d.selection!=p.selection||d.fset!=p.fset||row==nil||
        !typedIRDependencyCapsuleLocal(row)||spec==nil||spec!=p.localSpecs[row.ImportPath]||
        spec.Disposition!=typedIRDependencyCapsuleGeneratedSubset||p.owner(row.ImportPath)!=nil||
        physical.Path!=row.ImportPath||physical.Name!=row.Name{return nil,fmt.Errorf("different actual generated-subset selected source owner")}
    if err:=typedIRDependencyCapsuleValidateSubsetSpec(spec);err!=nil{return nil,err}
    source:=d.checked(row.ImportPath);original:=d.owners[row.ImportPath]
    if source==nil||source.Type==nil||source.Info==nil||!source.Type.Complete()||!d.generated(source)||
        original==nil||original.pkg!=source||len(original.files)!=len(physical.GoFiles)||
        len(source.Files)!=len(original.files)||len(original.imports)!=len(physical.Imports){
        return nil,fmt.Errorf("different actual generated-subset checked original source")}
    for j,file:=range original.files{
        matches:=0
        for _,selected:=range files{
            if selected.name!=physical.GoFiles[j]{continue}
            if selected.role!="go"||selected.path!=file.path||!bytes.Equal(selected.raw,file.raw)||selected.ast!=nil||
                file.ast!=source.Files[j]{return nil,fmt.Errorf("different selected subset original parser file")}
            selected.ast=file.ast;matches++
        }
        if matches!=1{return nil,fmt.Errorf("missing actual original generated-subset parser file")}
    }
    // The independent archive is a corroborating census, never a
    // caller Go type identity or a replacement generated package.
    export,err:=p.independent.Import(row.ImportPath);if err!=nil{return nil,err}
    if export==nil||export==source.Type||export.Path()!=row.ImportPath||export.Name()!=row.Name||!export.Complete(){
        return nil,fmt.Errorf("different independent selected generated-subset archive")
    }
    local:=&typedIRDependencyCapsuleOwner{plan:p,row:row,spec:p.localPhysicalSpecs[row.ImportPath],files:files,direct:physical.Imports,
        physical:physical,Package:source,Source:source,Export:export,imports:append([]*types.Package{},original.imports...)}
    decls,err:=local.parseSource();if err!=nil{return nil,err}
    if err=local.effectsCheck();err!=nil{return nil,err}
    for _,scope:=range []*types.Scope{source.Type.Scope(),export.Scope()}{
        for _,name:=range scope.Names(){
            obj:=scope.Lookup(name);if obj==nil||!obj.Exported(){continue}
            actual,archive:=source.Type.Scope().Lookup(name),export.Scope().Lookup(name)
            decl,ok:=decls[name]
            if actual==nil||archive==nil||!actual.Exported()||!archive.Exported()||
                actual.Pkg()!=source.Type||archive.Pkg()!=export||typedIRDependencyCapsuleMemberKind(actual)==""||
                typedIRDependencyCapsuleMemberKind(actual)!=typedIRDependencyCapsuleMemberKind(archive)||
                !ok||decl.name==nil||decl.file==nil||source.Info.Defs[decl.name]!=actual{
                return nil,fmt.Errorf("different actual generated-subset exported source member: %s",name)
            }
        }
    }
    return &typedIRDependencyCapsuleSubsetCensus{source:source,spec:spec,effects:append([]typedIRDependencyCapsuleEffectSpec{},local.effects...),
        local:append([]typedIRStockStartupLocalSite{},local.local...),blockers:append([]typedIRStockStartupLocalSite{},local.blockers...)},nil
}
// Recompute the current physical source and complete same checked AST
// census for final binding; never retain a preliminary candidate map as
// later effect authority.
func(p *typedIRDependencyCapsulePlan) checkedGeneratedSubsetCensus(path string)(*typedIRDependencyCapsuleSubsetCensus,error){
    if !p.localV4()||p.localDisposition==nil||p.selection==nil||p.localSpecs==nil{
        return nil,fmt.Errorf("missing complete actual checked generated-subset source")
    }
    row,spec:=p.selection.byPath[path],p.localSpecs[path]
    if row==nil||spec==nil||spec.Disposition!=typedIRDependencyCapsuleGeneratedSubset{return nil,fmt.Errorf("different current generated-subset source")}
    physical,files,err:=p.physical(row,p.localPhysicalSpecs[path]);if err!=nil{return nil,err}
    joined:=false
    for _,previous:=range p.snapshot.Packages{if previous.Path==path{
        if joined||!reflect.DeepEqual(physical,previous){return nil,fmt.Errorf("different current generated-subset physical snapshot")}
        joined=true
    }}
    if !joined{return nil,fmt.Errorf("missing generated-subset source snapshot row")}
    return p.captureGeneratedSubsetCensus(p.localDisposition,row,spec,physical,files)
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
            typedIRDependencyCapsuleLocalGenerated(declared.Disposition)!=d.generated(source)||
            p.owner(row.ImportPath)!=nil{
            return fmt.Errorf("different bound actual local source-only ownership")
        }
        spec:=p.localPhysicalSpecs[row.ImportPath]
        physical,files,err:=p.physical(row,spec);if err!=nil{return err}
        if !reflect.DeepEqual(physical,p.snapshot.Packages[i]){return fmt.Errorf("changed actual physical local source snapshot")}
        if d.generated(source){
            if declared.Disposition==typedIRDependencyCapsuleGeneratedSubset{
                if _,err:=p.captureGeneratedSubsetCensus(d,row,declared,physical,files);err!=nil{return err}
            }
            continue
        }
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
