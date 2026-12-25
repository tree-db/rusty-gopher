package compiler

// Explicit fixed dependency capsule source/checker ownership. All
// selected dependencies (including otherwise unobserved implementation
// packages) keep their actual source/import/foreign inventory. This
// leaf neither executes a dependency nor grants any operation/startup
// authority. The actual common loader uses the same source-check-only
// package object for nonstock imports; stock imports remain the one
// original selected archive importer identity.

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "go/version"
    "io"
    "os"
    "path/filepath"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

type typedIRDependencyCapsuleFileSpec struct {
    Name string `json:"name"`
    Role string `json:"role"`
    SHA256 string `json:"sha256"`
}
type typedIRDependencyCapsuleLicenseSpec struct {
    File string `json:"file"`
    SHA256 string `json:"sha256"`
}
type typedIRDependencyCapsuleModuleSpec struct {
    Path string `json:"path"`
    Version string `json:"version"`
    Sum string `json:"sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA256 string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
    Licenses []typedIRDependencyCapsuleLicenseSpec `json:"licenses"`
}
type typedIRDependencyCapsuleMemberSpec struct {
    Name string `json:"name"`
    Kind string `json:"kind"` // function, constant, type, variable, builtin
    Reason string `json:"reason"`
}
type typedIRDependencyCapsuleEffectSpec struct {
    File string `json:"file"`
    Offset int `json:"offset"`
    Kind string `json:"kind"` // variable, init, directive, bodyless, foreign, embedded
    Name string `json:"name"`
    Disposition string `json:"disposition"`
    Phase string `json:"phase"` // explicit source effect grouping; actual native task validation separate
    Reason string `json:"reason"`
}
type typedIRDependencyCapsulePackageSpec struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Role string `json:"role"`
    Provider string `json:"provider"` // explicit selected owner contract, not callable or import permission
    Module *typedIRDependencyCapsuleModuleSpec `json:"module"`
    Files []typedIRDependencyCapsuleFileSpec `json:"files"`
    Supported []typedIRDependencyCapsuleMemberSpec `json:"supported"`
    Unsupported []typedIRDependencyCapsuleMemberSpec `json:"unsupported"`
    Effects []typedIRDependencyCapsuleEffectSpec `json:"effects"`
}
// These are explicit trusted provider scope declarations, not actual
// provider receipts by themselves. The final concrete binding must
// join each to its actual provider owner and authenticated source/effect
// observer proof. No package-wide operation grant from this declaration.
type typedIRDependencyCapsuleProviderSpec struct {
    Role string `json:"role"`
    ObservedPackages []string `json:"observed_packages"`
    Reason string `json:"reason"`
}
// A version-two native task omission is a declaration about one
// independently measured linked task record, not an invented source
// variable, initializer, or generated startup action.
type typedIRDependencyCapsuleNativeTaskGroupOmissionSpec struct {
    Package string `json:"package"`
    TaskSymbol string `json:"task_symbol"`
    NativeTaskSHA256 string `json:"native_task_sha256"`
    Reason string `json:"reason"`
}
type typedIRDependencyCapsuleManifest struct {
    Schema string `json:"schema"`
    Target string `json:"target"`
    Launch string `json:"launch"`
    DefaultGODEBUG string `json:"default_godebug"`
    Packages []typedIRDependencyCapsulePackageSpec `json:"packages"`
    ProviderObservers []typedIRDependencyCapsuleProviderSpec `json:"provider_observers"`
    NativeTaskGroupOmissions []typedIRDependencyCapsuleNativeTaskGroupOmissionSpec `json:"native_task_group_omissions,omitempty"`
    LocalPackages []typedIRDependencyCapsuleLocalSpec `json:"local_packages,omitempty"`
    ManualResources []typedIRManualResourceSpec `json:"manual_resources,omitempty"`
    LocalResources []typedIRManualLocalResourceSpec `json:"local_resources,omitempty"`
    BoundedSpreadAppend string `json:"bounded_spread_append,omitempty"`
    GuardedResourceErrorWrap string `json:"guarded_resource_error_wrap,omitempty"`
}
type typedIRDependencyCapsuleFile struct {
    name,path,role,sha256 string
    raw []byte
    ast *ast.File // original selected Go syntax only
}
type typedIRDependencyCapsuleMember struct {
    spec typedIRDependencyCapsuleMemberSpec
    Object,SourceObject,ExportObject types.Object
    decl ast.Node
    file *typedIRDependencyCapsuleFile
}
type typedIRDependencyCapsuleLicense struct {
    name,path,sha256 string
    raw []byte
}
type typedIRDependencyCapsuleOwner struct {
    plan *typedIRDependencyCapsulePlan
    row *typedIRSelectedListPackage
    spec *typedIRDependencyCapsulePackageSpec
    // Actual canonical caller object for a nonstock source owner;
    // for stock, Package.Type is the original canonical archive-imported
    // identity, and Source is separate source evidence when requested.
    Package,Source *Package
    Export *types.Package // independent exported nonstock evidence; same canonical package for stock
    files []*typedIRDependencyCapsuleFile
    licenses []typedIRDependencyCapsuleLicense
    imports []*types.Package
    direct []string
    supported,unsupported map[types.Object]*typedIRDependencyCapsuleMember
    local,blockers []typedIRStockStartupLocalSite
    effects []typedIRDependencyCapsuleEffectSpec
    physical typedIRDependencyCapsuleSnapshotPackage
}
type typedIRDependencyCapsulePlan struct {
    root,path,digest string
    rootModSHA,rootSumSHA string
    raw []byte
    manifest typedIRDependencyCapsuleManifest
    specs map[string]*typedIRDependencyCapsulePackageSpec
    localSpecs map[string]*typedIRDependencyCapsuleLocalSpec
    localPhysicalSpecs map[string]*typedIRDependencyCapsulePackageSpec
    localDisposition *typedIRDependencyCapsuleLocalDisposition
    nativeTaskGroupOmissions map[string]*typedIRDependencyCapsuleNativeTaskGroupOmissionSpec
    selection *typedIRDependencyCapsuleSelection
    fset *token.FileSet
    sizes types.Sizes
    stockImporter types.Importer
    independent types.Importer
    owners map[string]*typedIRDependencyCapsuleOwner
    active map[string]bool
    snapshot typedIRDependencyCapsuleSourceSnapshot
}

func typedIRDependencyCapsuleKeys(raw json.RawMessage,want ...string)(map[string]json.RawMessage,error){
    var obj map[string]json.RawMessage
    if err:=json.Unmarshal(raw,&obj);err!=nil{return nil,err}
    if obj==nil||len(obj)!=len(want){return nil,fmt.Errorf("different explicit dependency capsule object fields")}
    for _,key:=range want{if _,ok:=obj[key];!ok{return nil,fmt.Errorf("missing exact dependency capsule field: %s",key)}}
    return obj,nil
}
func typedIRDependencyCapsuleArray(raw json.RawMessage,want ...string)error{
    var rows []json.RawMessage
    if err:=json.Unmarshal(raw,&rows);err!=nil{return err}
    if rows==nil{return fmt.Errorf("missing explicit dependency capsule list")}
    for _,row:=range rows{if _,err:=typedIRDependencyCapsuleKeys(row,want...);err!=nil{return err}}
    return nil
}

func typedIRDependencyCapsuleDecode(raw []byte)(typedIRDependencyCapsuleManifest,error){
    var m typedIRDependencyCapsuleManifest
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err:=typedIRManualJSONValue(d);err!=nil{return m,err}
    if _,err:=d.Token();err!=io.EOF{return m,fmt.Errorf("trailing dependency capsule JSON")}
    var header struct{Schema string `json:"schema"`}
    if err:=json.Unmarshal(raw,&header);err!=nil{return m,err}
    keys:=[]string{"schema","target","launch","default_godebug","packages","provider_observers"}
    switch header.Schema{
    case "go2rust-dependency-capsules/v1":
    case "go2rust-dependency-capsules/v2":keys=append(keys,"native_task_group_omissions")
    case "go2rust-dependency-capsules/v3","go2rust-dependency-capsules/v4":keys=append(keys,"native_task_group_omissions","local_packages","manual_resources")
    case "go2rust-dependency-capsules/v5":
        keys=append(keys,"native_task_group_omissions","local_packages","manual_resources","local_resources","bounded_spread_append","guarded_resource_error_wrap")
    default:return m,fmt.Errorf("different explicit dependency capsule schema")
    }
    obj,err:=typedIRDependencyCapsuleKeys(raw,keys...)
    if err!=nil{return m,err}
    localResourceSchema:=header.Schema=="go2rust-dependency-capsules/v5"
    localSchema:=header.Schema=="go2rust-dependency-capsules/v3"||header.Schema=="go2rust-dependency-capsules/v4"||localResourceSchema
    if header.Schema=="go2rust-dependency-capsules/v2"||localSchema{
        if err:=typedIRDependencyCapsuleArray(obj["native_task_group_omissions"],"package","task_symbol","native_task_sha256","reason");err!=nil{return m,err}
    }
    if localSchema{
        if err:=typedIRDependencyCapsuleLocalDecodeRowsVersion(obj["local_packages"],header.Schema=="go2rust-dependency-capsules/v4");err!=nil{return m,err}
        if err:=typedIRManualResourceDecodeRowsProfile(obj["manual_resources"],header.Schema=="go2rust-dependency-capsules/v4",localResourceSchema);err!=nil{return m,err}
        if localResourceSchema {
            if err:=typedIRManualLocalResourceDecodeRows(obj["local_resources"]);err!=nil{return m,err}
        }
    }
    var packages []json.RawMessage
    if err:=json.Unmarshal(obj["packages"],&packages);err!=nil||packages==nil{return m,fmt.Errorf("missing explicit selected dependency packages")}
    for _,row:=range packages{
        p,err:=typedIRDependencyCapsuleKeys(row,"path","name","role","provider","module","files","supported","unsupported","effects")
        if err!=nil{return m,err}
        if string(bytes.TrimSpace(p["module"]))!="null"{
            mod,err:=typedIRDependencyCapsuleKeys(p["module"],"path","version","sum","go_mod_sum","go_mod_sha256","go_version","licenses");if err!=nil{return m,err}
            if err:=typedIRDependencyCapsuleArray(mod["licenses"],"file","sha256");err!=nil{return m,err}
        }
        for _,k:=range []string{"supported","unsupported"}{if err:=typedIRDependencyCapsuleArray(p[k],"name","kind","reason");err!=nil{return m,err}}
        if err:=typedIRDependencyCapsuleArray(p["files"],"name","role","sha256");err!=nil{return m,err}
        if err:=typedIRDependencyCapsuleArray(p["effects"],"file","offset","kind","name","disposition","phase","reason");err!=nil{return m,err}
    }
    if err:=typedIRDependencyCapsuleArray(obj["provider_observers"],"role","observed_packages","reason");err!=nil{return m,err}
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
    if err:=d.Decode(&m);err!=nil{return m,err}
    if m.Schema!=header.Schema||m.Target!="go1.26.3/linux/amd64/v1"||
        m.Launch!="ordinary-sequential-non-fips"||len(m.Packages)==0||m.ProviderObservers==nil||
        (m.Schema!="go2rust-dependency-capsules/v1")!=(m.NativeTaskGroupOmissions!=nil)||
        localSchema!=(m.LocalPackages!=nil)||
        localSchema!=(m.ManualResources!=nil)||
        localResourceSchema!=(m.LocalResources!=nil){
        return m,fmt.Errorf("different explicit fixed dependency capsule profile")
    }
    if localResourceSchema{
        if m.BoundedSpreadAppend!="checked_preallocated_no_growth"||
            m.GuardedResourceErrorWrap!="direct_guarded_selected_resource_error"{
            return m,fmt.Errorf("different explicit local resource v5 selected value/view scope")
        }
    }else if m.BoundedSpreadAppend!=""||m.GuardedResourceErrorWrap!=""{
        return m,fmt.Errorf("unexpected explicit local resource v5 value/view scope")
    }
    return m,nil
}

func typedIRDependencyCapsuleRelative(name string)bool{
    return name!=""&&!filepath.IsAbs(name)&&filepath.ToSlash(filepath.Clean(name))==name&&
        name!="."&&name!=".."&&!strings.HasPrefix(name,"../")&&!strings.ContainsAny(name,"\\\r\n\x00")
}
func typedIRDependencyCapsuleMemberKind(obj types.Object)string{
    switch obj.(type){
    case *types.Func:return "function"
    case *types.Const:return "constant"
    case *types.TypeName:return "type"
    case *types.Var:return "variable"
    case *types.Builtin:return "builtin"
    }
    return ""
}
func typedIRDependencyCapsuleFileRole(role string)bool{
    switch role{
    case "go","ignored_go","assembly","header","c","cxx","objc","fortran","swig","swigcxx","syso","embed","ignored_other":return true
    }
    return false
}
func typedIRDependencyCapsuleEffectRole(kind string)bool{
    switch kind{case "variable","init","directive","bodyless","foreign","embedded":return true}
    return false
}
func typedIRDependencyCapsuleEffectDisposition(d string)bool{
    switch d{case "represented","represented_static_read","lazy","unrepresented","launch_baseline":return true}
    return false
}

func typedIRDependencyCapsulePhase(phase string)bool{
    switch phase{case "task","static","static_read","lazy","source_only":return true};return false
}
func typedIRDependencyCapsuleProvider(provider string)bool{
    switch provider{case "external_crc32","stock_crc32","stock_text_error","stock_little_endian","stock_iter",
        "runtime_target","import_only","type_only","implementation_private","unsafe_local_layout","launch_baseline",
        "stock_bytes_equal","stock_fmt_errorf_single_wrap","stock_fmt_errorf_scalar_and_single_wrap","stock_text_error_is","stock_sha256_sum256",
        "stock_little_endian_read_write","stock_filepath_base_checked","stock_filepath_base_dir_fromslash_checked",typedIRByteLexicalExtendedPathRuntimeRole,"stock_strings_byte_lexical",
        "stock_strconv_parse_uint":return true}
    return false
}
// A second explicit operation scope, not an inferred source/program
// identity. It changes only these exact declared provider surfaces.
// Actual canonical selected source/external export, every physical
// operation/observer and all startup proof remain separately required.
func typedIRDependencyCapsuleValueProvider(provider string) bool {
    switch provider {
    case "stock_bytes_equal","stock_fmt_errorf_single_wrap","stock_fmt_errorf_scalar_and_single_wrap","stock_text_error_is",
         "stock_sha256_sum256","stock_little_endian_read_write":
        return true
    }
    return false
}
func(p *typedIRDependencyCapsulePlan) checkedSelectedValueScope()(bool,error){
    if p==nil{return false,fmt.Errorf("missing explicit dependency capsule value scope")}
    type contract struct{
        path,name string
        members map[string]string
    }
    expected:=map[string]contract{
        "stock_bytes_equal":{path:"bytes",name:"bytes",members:map[string]string{"Equal":"function"}},
        "stock_fmt_errorf_single_wrap":{path:"fmt",name:"fmt",members:map[string]string{"Errorf":"function"}},
        "stock_text_error_is":{path:"errors",name:"errors",members:map[string]string{"New":"function","Is":"function"}},
        "stock_sha256_sum256":{path:"crypto/sha256",name:"sha256",members:map[string]string{"Sum256":"function"}},
        "stock_little_endian_read_write":{path:"encoding/binary",name:"binary",members:map[string]string{"LittleEndian":"variable"}},
    }
    if p.localV3(){
        delete(expected,"stock_text_error_is")
        expected["stock_text_error"]=contract{path:"errors",name:"errors",members:map[string]string{"New":"function"}}
    }
    if p.localV4()||p.localV5(){
        delete(expected,"stock_fmt_errorf_single_wrap")
        expected["stock_fmt_errorf_scalar_and_single_wrap"]=contract{path:"fmt",name:"fmt",members:map[string]string{"Errorf":"function"}}
    }
    seen:=map[string]bool{}
    for j:=range p.manifest.Packages{
        spec:=&p.manifest.Packages[j]
        plainSchema:=p.localV4()||p.localV5()
        if spec.Provider=="stock_fmt_errorf_scalar_and_single_wrap"&&!plainSchema||
            spec.Provider=="stock_fmt_errorf_single_wrap"&&plainSchema{
            return false,fmt.Errorf("different explicit scalar Errorf capsule schema scope")
        }
        want,ok:=expected[spec.Provider]
        if !ok{continue}
        if (p.manifest.Schema!="go2rust-dependency-capsules/v2"&&!p.localV3())||
            spec.Role!="stock_checked"||spec.Module!=nil||
            spec.Path!=want.path||spec.Name!=want.name||
            p.specs[spec.Path]!=spec||seen[spec.Provider]||len(spec.Supported)!=len(want.members){
            return false,fmt.Errorf("different explicit selected dependency value provider declaration: %s",spec.Path)
        }
        members:=map[string]bool{}
        for _,member:=range spec.Supported{
            kind,ok:=want.members[member.Name]
            if !ok||kind!=member.Kind||members[member.Name]{
                return false,fmt.Errorf("different explicit dependency value provider member: %s.%s",spec.Path,member.Name)
            }
            members[member.Name]=true
        }
        seen[spec.Provider]=true
    }
    if len(seen)==0{return false,nil}
    if len(seen)!=len(expected){return false,fmt.Errorf("incomplete explicit selected dependency value operation scope")}
    for _,spec:=range p.manifest.Packages{
        if spec.Provider=="stock_little_endian"||(!p.localV3()&&spec.Provider=="stock_text_error")||
            (p.localV3()&&spec.Provider=="stock_text_error_is"){
            return false,fmt.Errorf("mixed legacy and expanded dependency operation provider declarations")
        }
    }
    return true,nil
}
// Only a successfully checked explicit manifest can request the new
// operation proof. A false result never grants startup or an observer.
func(p *typedIRDependencyCapsulePlan) selectedValueScope()bool{
    yes,err:=p.checkedSelectedValueScope()
    return err==nil&&yes
}
func(p *typedIRDependencyCapsulePlan) selectedValueErrorIs()bool{
    return p.selectedValueScope()&&!p.localV3()
}
func(p *typedIRDependencyCapsulePlan) selectedValuePlainErrorf()bool{
    return (p.localV4()||p.localV5())&&p.selectedValueScope()
}

// A separate explicit v5 lexical operation selection. It names only
// the canonical exported entry points used by the selected source graph.
// Source/effect/startup and concrete operation/observer proof (including
// ParseUint's internal typed error family) are still required later. In
// particular this is not an exported NumError/cause-object permission.
func(p *typedIRDependencyCapsulePlan) checkedSelectedLexicalScope()(bool,error){
    if p==nil{return false,fmt.Errorf("missing explicit dependency capsule lexical scope")}
    type contract struct{
        path,name string
        members map[string]bool
    }
    expected:=map[string]contract{
        "stock_filepath_base_checked":{path:"path/filepath",name:"filepath",members:map[string]bool{"Base":true}},
        "stock_strings_byte_lexical":{path:"strings",name:"strings",members:map[string]bool{
            "TrimSpace":true,"HasPrefix":true,"HasSuffix":true,"TrimSuffix":true,"TrimPrefix":true,"IndexByte":true}},
        "stock_strconv_parse_uint":{path:"strconv",name:"strconv",members:map[string]bool{"ParseUint":true}},
    }
    // The measured source-only preflight cannot be converted into
    // runtime by attaching observers. The separately selected runtime
    // role requests the same source/member proof and additionally needs
    // a nonempty explicit observer roster. The final binder independently
    // checks its exact actual roles, source effects and linked startup.
    extendedRole:=""
    for _,spec:=range p.manifest.Packages{
        switch spec.Provider{
        case typedIRByteLexicalExtendedPathRole:
            if extendedRole!=""||!p.localV5()||p.manifest.ProviderObservers==nil||len(p.manifest.ProviderObservers)!=0{
                return false,fmt.Errorf("extended selected filepath source requires explicit v5 empty provider observers")
            }
        case typedIRByteLexicalExtendedPathRuntimeRole:
            if extendedRole!=""||!p.localV5()||len(p.manifest.ProviderObservers)==0{
                return false,fmt.Errorf("extended selected filepath runtime requires explicit v5 nonempty provider observers")
            }
        default:continue
        }
        extendedRole=spec.Provider
    }
    if extendedRole!=""{
        delete(expected,"stock_filepath_base_checked")
        expected[extendedRole]=contract{path:"path/filepath",name:"filepath",members:map[string]bool{"Base":true,"Dir":true,"FromSlash":true}}
    }
    seen:=map[string]bool{}
    for j:=range p.manifest.Packages{
        spec:=&p.manifest.Packages[j]
        if extendedRole!=""&&spec.Provider=="stock_filepath_base_checked"{return false,fmt.Errorf("mixed Base-only and extended filepath source roles")}
        want,ok:=expected[spec.Provider]
        if !ok{continue}
        if !p.localV5()||spec.Role!="stock_checked"||spec.Module!=nil||
            spec.Path!=want.path||spec.Name!=want.name||p.specs[spec.Path]!=spec||
            seen[spec.Provider]||len(spec.Supported)!=len(want.members){
            return false,fmt.Errorf("different explicit selected dependency lexical provider declaration: %s",spec.Path)
        }
        members:=map[string]bool{}
        for _,member:=range spec.Supported{
            if !want.members[member.Name]||member.Kind!="function"||members[member.Name]{
                return false,fmt.Errorf("different explicit dependency lexical provider member: %s.%s",spec.Path,member.Name)
            }
            members[member.Name]=true
        }
        seen[spec.Provider]=true
    }
    // A different v5 local resource scope may use none of these
    // operations. A partial lexical declaration never requests a proof.
    if len(seen)==0{return false,nil}
    if len(seen)!=len(expected){return false,fmt.Errorf("incomplete explicit selected dependency lexical operation scope")}
    return true,nil
}
func(p *typedIRDependencyCapsulePlan) selectedLexicalScope()bool{
    yes,err:=p.checkedSelectedLexicalScope()
    return err==nil&&yes
}
func(p *typedIRDependencyCapsulePlan) selectedLexicalExtendedPath()bool{
    if p==nil||!p.selectedLexicalScope()||!p.localV5(){return false}
    actual:=p.specs["path/filepath"]
    return actual!=nil&&(actual.Provider==typedIRByteLexicalExtendedPathRole||
        actual.Provider==typedIRByteLexicalExtendedPathRuntimeRole)
}
func(p *typedIRDependencyCapsulePlan) selectedLexicalExtendedPathRuntime()bool{
    return p.selectedLexicalExtendedPath()&&p.specs["path/filepath"].Provider==typedIRByteLexicalExtendedPathRuntimeRole
}
func readTypedIRDependencyCapsulePlan(root,manifest string)(*typedIRDependencyCapsulePlan,error){
    actual,err:=typedIRExternalCanonicalDir(root);if err!=nil{return nil,err}
    path:=manifest;if !filepath.IsAbs(path){path=filepath.Join(actual,path)}
    if filepath.Ext(path)!=".json"||!in(actual,path){return nil,fmt.Errorf("dependency capsule manifest outside selected local module")}
    raw,err:=typedIRDependencyCapsuleRegular(path);if err!=nil{return nil,err}
    m,err:=typedIRDependencyCapsuleDecode(raw);if err!=nil{return nil,err}
    modRaw,err:=typedIRDependencyCapsuleRegular(filepath.Join(actual,"go.mod"));if err!=nil{return nil,err}
    sumRaw,err:=typedIRDependencyCapsuleRegular(filepath.Join(actual,"go.sum"));if err!=nil{return nil,err}
    p:=&typedIRDependencyCapsulePlan{root:actual,path:path,raw:raw,digest:typedIRManualDigest(raw),manifest:m,
        rootModSHA:typedIRManualDigest(modRaw),rootSumSHA:typedIRManualDigest(sumRaw),specs:map[string]*typedIRDependencyCapsulePackageSpec{},
        nativeTaskGroupOmissions:map[string]*typedIRDependencyCapsuleNativeTaskGroupOmissionSpec{}}
    for j:=range p.manifest.Packages{
        spec:=&p.manifest.Packages[j]
        if !typedIRExternalPackagePath(spec.Path)||!token.IsIdentifier(spec.Name)||spec.Name=="_"||spec.Name=="main"||
            p.specs[spec.Path]!=nil||!typedIRDependencyCapsuleProvider(spec.Provider)||
            spec.Files==nil||spec.Supported==nil||spec.Unsupported==nil||spec.Effects==nil{
            return nil,fmt.Errorf("different explicit selected dependency capsule package")
        }
        switch spec.Role{
        case "external_checked":
            mod:=spec.Module
            if mod==nil||!typedIRExternalPackagePath(mod.Path)||
                (spec.Path!=mod.Path&&!strings.HasPrefix(spec.Path,mod.Path+"/"))||
                !strings.HasPrefix(mod.Version,"v")||strings.ContainsAny(mod.Version,"\\/:@\r\n\t \x00")||
                !typedIRExternalSum(mod.Sum)||!typedIRExternalSum(mod.GoModSum)||!typedIRManualCanonicalDigest(mod.GoModSHA256)||
                !version.IsValid("go"+mod.GoVersion)||mod.Licenses==nil||
                (spec.Provider=="external_crc32"&&len(mod.Licenses)==0){return nil,fmt.Errorf("missing actual external module source/license pin")}
            licenses:=map[string]bool{}
            for _,license:=range mod.Licenses{
                if !typedIRDependencyCapsuleRelative(license.File)||!typedIRManualCanonicalDigest(license.SHA256)||licenses[license.File]{
                    return nil,fmt.Errorf("different selected dependency module license pin")
                }
                licenses[license.File]=true
            }
        case "stock_checked","stock_inventory","stock_launch":
            if spec.Module!=nil||spec.Path=="unsafe"{return nil,fmt.Errorf("different selected stock source role")}
        case "unsafe_pseudo":
            if spec.Module!=nil||spec.Path!="unsafe"||spec.Name!="unsafe"{return nil,fmt.Errorf("different canonical unsafe pseudo-package")}
        default:return nil,fmt.Errorf("unsupported explicit dependency capsule owner role")
        }
        if spec.Provider=="external_crc32"&&spec.Role!="external_checked"||
            (spec.Provider=="import_only"||spec.Provider=="implementation_private"||spec.Provider=="launch_baseline"||spec.Provider=="stock_iter")&&len(spec.Supported)!=0||
            spec.Provider=="unsafe_local_layout"&&spec.Role!="unsafe_pseudo"{
            return nil,fmt.Errorf("different explicit dependency provider scope")
        }
        files:=map[string]bool{}
        for _,file:=range spec.Files{
            if !typedIRDependencyCapsuleRelative(file.Name)||!typedIRDependencyCapsuleFileRole(file.Role)||
                !typedIRManualCanonicalDigest(file.SHA256)||files[file.Name]{return nil,fmt.Errorf("duplicate or invalid pinned dependency source")}
            files[file.Name]=true
        }
        members:=map[string]bool{}
        for _,list:=range [][]typedIRDependencyCapsuleMemberSpec{spec.Supported,spec.Unsupported}{for _,member:=range list{
            if !token.IsIdentifier(member.Name)||member.Name=="_"||!ast.IsExported(member.Name)||member.Reason==""||
                members[member.Name]{return nil,fmt.Errorf("different explicit supported/unsupported exported source member")}
            switch member.Kind{case "function","constant","type","variable","builtin":default:return nil,fmt.Errorf("unsupported dependency capsule member kind")}
            members[member.Name]=true
        }}
        effects:=map[typedIRStockStartupLocalSite]bool{}
        for _,effect:=range spec.Effects{
            key:=typedIRStockStartupLocalSite{file:effect.File,offset:effect.Offset,kind:effect.Kind,name:effect.Name}
            if !files[effect.File]||effect.Offset<0||!typedIRDependencyCapsuleEffectRole(effect.Kind)||effect.Name==""||
                !typedIRDependencyCapsuleEffectDisposition(effect.Disposition)||!typedIRDependencyCapsulePhase(effect.Phase)||
                effect.Reason==""||effects[key]||
                (effect.Disposition=="represented_static_read")!=(effect.Phase=="static_read")||
                effect.Disposition=="lazy"&&effect.Phase!="lazy"||
                (m.Schema=="go2rust-dependency-capsules/v1"&&effect.Phase=="source_only")||
                (m.Schema!="go2rust-dependency-capsules/v1"&&
                    ((effect.Disposition=="unrepresented"||effect.Disposition=="launch_baseline")!=(effect.Phase=="source_only"))){
                return nil,fmt.Errorf("different explicit dependency source effect disposition")
            }
            effects[key]=true
        }
        p.specs[spec.Path]=spec
    }
    if err:=p.prepareLocalSpecs();err!=nil{return nil,err}
    if _,err:=p.checkedSelectedValueScope();err!=nil{return nil,err}
    if _,err:=p.checkedSelectedLexicalScope();err!=nil{return nil,err}
    for j:=range p.manifest.NativeTaskGroupOmissions{
        group:=&p.manifest.NativeTaskGroupOmissions[j]
        local:=p.localSpecs[group.Package]
        if (p.specs[group.Package]==nil&&(local==nil||local.Disposition!=typedIRLocalSourceOnly))||p.nativeTaskGroupOmissions[group.Package]!=nil||
            group.TaskSymbol==""||strings.TrimSpace(group.TaskSymbol)!=group.TaskSymbol||
            !typedIRManualCanonicalDigest(group.NativeTaskSHA256)||strings.TrimSpace(group.Reason)==""{
            return nil,fmt.Errorf("different explicit native task-group omission declaration")
        }
        p.nativeTaskGroupOmissions[group.Package]=group
    }
    providers:=map[string]bool{}
    for _,row:=range m.ProviderObservers{
        if row.Role==""||row.Reason==""||row.ObservedPackages==nil||providers[row.Role]{return nil,fmt.Errorf("different explicit provider observer declaration")}
        providers[row.Role]=true
        observed:=map[string]bool{}
        for _,path:=range row.ObservedPackages{
            if !typedIRExternalPackagePath(path)||observed[path]{return nil,fmt.Errorf("different declared actual provider observer package")}
            observed[path]=true
        }
    }
    return p,nil
}

type typedIRDependencyCapsuleSnapshotFile struct {
    Name string `json:"name"`
    Role string `json:"role"`
    Physical string `json:"physical"`
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
}
type typedIRDependencyCapsuleSnapshotPackage struct {
    Path string `json:"path"`
    Name string `json:"name"`
    Dir string `json:"dir"`
    ModulePath string `json:"module_path"`
    ModuleVersion string `json:"module_version"`
    ModuleSum string `json:"module_sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA256 string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
    GoFiles []string `json:"go_files"`
    CompiledGoFiles []string `json:"compiled_go_files"`
    Files []typedIRDependencyCapsuleSnapshotFile `json:"files"`
    ExportPath string `json:"export_path"`
    ExportSHA256 string `json:"export_sha256"`
    Imports []string `json:"imports"`
    ImportMap map[string]string `json:"import_map"`
}
type typedIRDependencyCapsuleSourceSnapshot struct {
    Schema string `json:"schema"`
    Root string `json:"root"`
    Main string `json:"main"`
    Packages []typedIRDependencyCapsuleSnapshotPackage `json:"packages"`
}

func typedIRDependencyCapsuleDirect(row *typedIRSelectedListPackage)([]string,error){
    if row==nil{return nil,fmt.Errorf("missing selected dependency metadata")}
    out:=[]string{};seen:=map[string]bool{}
    for _,path:=range row.Imports{
        if mapped:=row.ImportMap[path];mapped!=""{path=mapped}
        if path==""||seen[path]{return nil,fmt.Errorf("different actual direct dependency identity")}
        seen[path]=true;out=append(out,path)
    }
    return out,nil
}
func typedIRDependencyCapsuleLocal(row *typedIRSelectedListPackage)bool{
    return row!=nil&&!row.Standard&&row.Module!=nil&&row.Module.Main
}
func typedIRDependencyCapsulePhysicalName(dir,name string,absolute bool)(string,error){
    if filepath.IsAbs(name){
        if !absolute||filepath.Dir(name)!=dir||filepath.Clean(name)!=name{return "",fmt.Errorf("noncanonical compiled dependency source")}
        name=filepath.Base(name)
    }
    if !typedIRDependencyCapsuleRelative(name){return "",fmt.Errorf("different selected physical dependency source")}
    return name,nil
}

// Same actual physical selected/compiled/foreign files, including
// ignored non-test source alternatives. Nothing here loads/executes
// assembly or grants foreign operations. All actual selected source
// bytes are independent of the module ZIP/checksum evidence.
func(p *typedIRDependencyCapsulePlan) physical(row *typedIRSelectedListPackage,spec *typedIRDependencyCapsulePackageSpec)(typedIRDependencyCapsuleSnapshotPackage,[]*typedIRDependencyCapsuleFile,error){
    var out typedIRDependencyCapsuleSnapshotPackage
    if p==nil||p.selection==nil||row==nil||p.selection.byPath[row.ImportPath]!=row{return out,nil,fmt.Errorf("different actual selected dependency row")}
    dir,err:=typedIRExternalCanonicalDir(row.Dir);if err!=nil{return out,nil,err}
    out=typedIRDependencyCapsuleSnapshotPackage{Path:row.ImportPath,Name:row.Name,Dir:dir,
        GoFiles:[]string{},CompiledGoFiles:[]string{},Files:[]typedIRDependencyCapsuleSnapshotFile{},
        Imports:[]string{},ImportMap:map[string]string{},GoVersion:p.selection.environment.GOVERSION}
    for k,v:=range row.ImportMap{out.ImportMap[k]=v}
    out.Imports,err=typedIRDependencyCapsuleDirect(row);if err!=nil{return out,nil,err}
    local:=typedIRDependencyCapsuleLocal(row)
    if local&&p.localV3(){
        if spec==nil||p.localPhysicalSpecs[row.ImportPath]!=spec||spec.Path!=row.ImportPath||spec.Name!=row.Name{
            return out,nil,fmt.Errorf("different explicit selected local source pin identity")
        }
    }else{
        if local!=(spec==nil){return out,nil,fmt.Errorf("different selected local/dependency source disposition")}
        if spec!=nil&&(spec.Path!=row.ImportPath||spec.Name!=row.Name||(spec.Role=="external_checked")==row.Standard){
            return out,nil,fmt.Errorf("different actual selected capsule package identity")
        }
    }
    if row.Standard{
        root,err:=filepath.EvalSymlinks(p.selection.environment.GOROOT);if err!=nil{return out,nil,err}
        if row.Module!=nil||dir!=filepath.Join(root,"src",filepath.FromSlash(row.ImportPath)){
            return out,nil,fmt.Errorf("different selected stock source directory")
        }
    }else{
        if row.Module==nil||row.Module.Replace!=nil{return out,nil,fmt.Errorf("missing original selected module")}
        mod:=row.Module
        root,err:=typedIRExternalCanonicalDir(mod.Dir);if err!=nil{return out,nil,err}
        if row.ImportPath!=mod.Path&&!strings.HasPrefix(row.ImportPath,mod.Path+"/"){return out,nil,fmt.Errorf("different selected package/module")}
        rel:=strings.TrimPrefix(strings.TrimPrefix(row.ImportPath,mod.Path),"/")
        if dir!=filepath.Join(root,filepath.FromSlash(rel)){return out,nil,fmt.Errorf("different selected package directory")}
        raw,err:=typedIRDependencyCapsuleRegular(filepath.Join(root,"go.mod"));if err!=nil{return out,nil,err}
        out.ModulePath,out.ModuleVersion,out.ModuleSum,out.GoModSum,out.GoModSHA256,out.GoVersion=
            mod.Path,mod.Version,mod.Sum,mod.GoModSum,typedIRManualDigest(raw),mod.GoVersion
        if local{
            if root!=p.root||!mod.Main{return out,nil,fmt.Errorf("different actual local module")}
        }else{
            cache,err:=filepath.EvalSymlinks(p.selection.environment.GOMODCACHE);if err!=nil{return out,nil,err}
            if !in(cache,root)||!typedIRExternalSum(mod.Sum)||!typedIRExternalSum(mod.GoModSum)||
                typedIRExternalGoModSum(raw)!=mod.GoModSum||spec.Module==nil||
                spec.Module.Path!=mod.Path||spec.Module.Version!=mod.Version||spec.Module.Sum!=mod.Sum||
                spec.Module.GoModSum!=mod.GoModSum||spec.Module.GoModSHA256!=out.GoModSHA256||
                spec.Module.GoVersion!=mod.GoVersion{
                return out,nil,fmt.Errorf("different actual selected external module/cache/source pin")
            }
            sums,err:=typedIRDependencyCapsuleRegular(filepath.Join(p.root,"go.sum"));if err!=nil{return out,nil,err}
            if !typedIRExternalRecordedSums(sums,typedIRExternalPackageEntry{ModulePath:mod.Path,Version:mod.Version,
                ModuleSum:mod.Sum,GoModSum:mod.GoModSum}){
                return out,nil,fmt.Errorf("different recorded actual external module sums")
            }
        }
    }
    if len(row.CgoFiles)!=0{return out,nil,fmt.Errorf("generated cgo source outside fixed dependency capsule profile")}
    for _,name:=range row.GoFiles{
        rel,err:=typedIRDependencyCapsulePhysicalName(dir,name,false);if err!=nil{return out,nil,err}
        if !typedIRExternalSourceName(rel){return out,nil,fmt.Errorf("invalid selected ordinary Go source")}
        out.GoFiles=append(out.GoFiles,rel)
    }
    for _,name:=range row.CompiledGoFiles{
        rel,err:=typedIRDependencyCapsulePhysicalName(dir,name,true);if err!=nil{return out,nil,err}
        if !typedIRExternalSourceName(rel){return out,nil,fmt.Errorf("different compiled physical Go source")}
        out.CompiledGoFiles=append(out.CompiledGoFiles,rel)
    }
    // The canonical unsafe pseudo-package can have real selected
    // declaration source and no compiled archive/file row; preserve
    // that actual absence rather than fabricate a compiled file.
    if !(row.ImportPath=="unsafe"&&row.Standard&&len(out.CompiledGoFiles)==0)&&
        !typedIRStockInventorySameSet(out.GoFiles,out.CompiledGoFiles){
        return out,nil,fmt.Errorf("different selected versus compiled physical ordinary Go source")
    }
    if len(out.GoFiles)==0{return out,nil,fmt.Errorf("missing selected dependency Go source")}
    expected:=map[string]typedIRDependencyCapsuleFileSpec{}
    if spec!=nil{for _,f:=range spec.Files{expected[f.Name]=f}}
    files:=map[string]*typedIRDependencyCapsuleFile{}
    add:=func(role string,names []string)error{
        for _,name:=range names{
            if role=="ignored_go"&&strings.HasSuffix(name,"_test.go"){continue}
            rel,err:=typedIRDependencyCapsulePhysicalName(dir,name,false);if err!=nil{return err}
            path:=filepath.Join(dir,filepath.FromSlash(rel))
            if files[rel]!=nil{return fmt.Errorf("duplicate actual selected dependency source role")}
            raw,err:=typedIRExternalFileBytes(path);if err!=nil{return err}
            f:=&typedIRDependencyCapsuleFile{name:rel,path:path,role:role,sha256:typedIRManualDigest(raw),raw:raw}
            if spec!=nil{
                pin,ok:=expected[rel]
                if !ok||pin.Role!=role||pin.SHA256!=f.sha256{return fmt.Errorf("different pinned actual dependency source: %s",rel)}
                delete(expected,rel)
            }
            files[rel]=f
        }
        return nil
    }
    for _,group:=range []struct{role string;names []string}{
        {"go",out.GoFiles},{"ignored_go",row.IgnoredGoFiles},{"assembly",row.SFiles},{"header",row.HFiles},
        {"c",row.CFiles},{"cxx",row.CXXFiles},{"objc",row.MFiles},{"fortran",row.FFiles},
        {"swig",row.SwigFiles},{"swigcxx",row.SwigCXXFiles},{"syso",row.SysoFiles},
        {"embed",row.EmbedFiles},{"ignored_other",row.IgnoredOtherFiles},
    }{if err:=add(group.role,group.names);err!=nil{return out,nil,err}}
    if len(expected)!=0{return out,nil,fmt.Errorf("unselected pinned dependency source")}
    names:=make([]string,0,len(files));for name:=range files{names=append(names,name)};sort.Strings(names)
    ordered:=make([]*typedIRDependencyCapsuleFile,0,len(names))
    for _,name:=range names{f:=files[name];ordered=append(ordered,f);out.Files=append(out.Files,typedIRDependencyCapsuleSnapshotFile{f.name,f.role,f.path,f.sha256,len(f.raw)})}
    if row.ImportPath=="unsafe"{
        if row.Export!=""||!row.Standard{return out,nil,fmt.Errorf("different selected canonical unsafe pseudo-package archive")}
    }else if !(local&&row.Export==""&&!p.localV3()){
        cache,err:=filepath.EvalSymlinks(p.selection.environment.GOCACHE);if err!=nil{return out,nil,err}
        if !filepath.IsAbs(row.Export)||!in(cache,row.Export){return out,nil,fmt.Errorf("selected dependency export outside actual Go cache")}
        out.ExportPath=row.Export
        out.ExportSHA256,err=typedIRExternalExportDigest(row.Export);if err!=nil{return out,nil,err}
    }
    return out,ordered,nil
}

type typedIRDependencyCapsuleASTDecl struct {
    node ast.Node
    name *ast.Ident
    file *typedIRDependencyCapsuleFile
}

// Check the original physical selected direct imports and all local
// source declarations/directives, independently of exported API use.
// For a manually owned dependency, this is an explicit source effect
// inventory, not a claim that these declarations are never executed.
func(o *typedIRDependencyCapsuleOwner) parseSource()(map[string]typedIRDependencyCapsuleASTDecl,error){
    decls:=map[string]typedIRDependencyCapsuleASTDecl{}
    files:=map[string]*typedIRDependencyCapsuleFile{}
    for _,file:=range o.files{files[file.name]=file
        if file.role!="go"&&file.role!="ignored_go"&&file.role!="ignored_other"{
            kind:="foreign";if file.role=="embed"{kind="embedded"}
            o.blockers=append(o.blockers,typedIRStockStartupLocalSite{file.name,0,kind,file.role})
        }
    }
    imported:=map[string]bool{};usedMap:=map[string]bool{}
    for _,name:=range o.physical.GoFiles{
        f:=files[name]
        actual:=f.ast
        if actual==nil{
            parsed,err:=parser.ParseFile(o.plan.fset,f.path,f.raw,parser.ParseComments|parser.SkipObjectResolution);if err!=nil{return nil,err}
            actual=parsed;f.ast=actual
        }
        physical:=o.plan.fset.File(actual.Pos())
        if actual.Name==nil||actual.Name.Name!=o.row.Name||physical==nil||physical.Name()!=f.path||physical.Size()!=len(f.raw){
            return nil,fmt.Errorf("different selected dependency package declaration")
        }
        offset:=func(pos token.Pos)int{return o.plan.fset.PositionFor(pos,false).Offset}
        for _,im:=range actual.Imports{
            path,err:=strconvUnquoteCapsuleImport(im.Path.Value);if err!=nil{return nil,err}
            if mapped:=o.row.ImportMap[path];mapped!=""{usedMap[path]=true;path=mapped}
            if o.plan.selection.byPath[path]==nil{return nil,fmt.Errorf("physical source import outside actual selected graph")}
            imported[path]=true
        }
        for _,group:=range actual.Comments{for _,comment:=range group.List{
            if strings.HasPrefix(comment.Text,"//go:")&&!strings.HasPrefix(comment.Text,"//go:build "){
                o.blockers=append(o.blockers,typedIRStockStartupLocalSite{f.name,offset(comment.Pos()),"directive",comment.Text})
            }
        }}
        remember:=func(id *ast.Ident,n ast.Node)error{
            if id==nil{return fmt.Errorf("missing actual dependency declaration identity")}
            if id.Name=="_"||id.Name=="init"{return nil}
            if _,exists:=decls[id.Name];exists{return fmt.Errorf("duplicate actual dependency declaration")}
            decls[id.Name]=typedIRDependencyCapsuleASTDecl{n,id,f};return nil
        }
        for _,d:=range actual.Decls{
            switch x:=d.(type){
            case *ast.GenDecl:
                for _,spec:=range x.Specs{switch row:=spec.(type){
                case *ast.ImportSpec:
                case *ast.TypeSpec:if err:=remember(row.Name,row);err!=nil{return nil,err}
                case *ast.ValueSpec:
                    for _,id:=range row.Names{
                        if err:=remember(id,row);err!=nil{return nil,err}
                        if x.Tok==token.VAR{o.local=append(o.local,typedIRStockStartupLocalSite{f.name,offset(id.Pos()),"variable",id.Name})}
                    }
                default:return nil,fmt.Errorf("different actual dependency source declaration")
                }}
            case *ast.FuncDecl:
                if x.Name==nil{return nil,fmt.Errorf("missing actual source function")}
                if x.Recv==nil{
                    if x.Name.Name=="init"{o.local=append(o.local,typedIRStockStartupLocalSite{f.name,offset(x.Name.Pos()),"init","init"})}
                    if err:=remember(x.Name,x);err!=nil{return nil,err}
                }
                if x.Body==nil{o.blockers=append(o.blockers,typedIRStockStartupLocalSite{f.name,offset(x.Name.Pos()),"bodyless",x.Name.Name})}
            default:return nil,fmt.Errorf("unclassified selected dependency source declaration")
            }
        }
    }
    if len(usedMap)!=len(o.row.ImportMap)||len(imported)!=len(o.direct){return nil,fmt.Errorf("different selected physical dependency direct imports")}
    for _,path:=range o.direct{if !imported[path]{return nil,fmt.Errorf("missing actual physical direct dependency source edge")}}
    return decls,nil
}

func strconvUnquoteCapsuleImport(s string)(string,error){
    // JSON strings are not Go raw string literals. Go syntax has already
    // been parsed; use its exact quoted literal unquoting helper.
    path,err:=strconv.Unquote(s)
    if err!=nil||!typedIRExternalPackagePath(path){return "",fmt.Errorf("different checked physical source import")}
    return path,nil
}

type typedIRDependencyCapsuleImporter struct{ owner *typedIRDependencyCapsuleOwner }
func(i typedIRDependencyCapsuleImporter) Import(path string)(*types.Package,error){
    o:=i.owner;if o==nil||o.plan==nil{return nil,fmt.Errorf("missing actual dependency source importer")}
    if mapped:=o.row.ImportMap[path];mapped!=""{path=mapped}
    for _,dep:=range o.imports{if dep.Path()==path{return dep,nil}}
    return nil,fmt.Errorf("source checker imported outside the actual selected direct dependency owner: %s",path)
}

func(o *typedIRDependencyCapsuleOwner) effectsCheck()error{
    expected:=map[typedIRStockStartupLocalSite]typedIRDependencyCapsuleEffectSpec{}
    for _,effect:=range o.spec.Effects{expected[typedIRStockStartupLocalSite{file:effect.File,offset:effect.Offset,kind:effect.Kind,name:effect.Name}]=effect}
    for _,site:=range append(append([]typedIRStockStartupLocalSite(nil),o.local...),o.blockers...){
        effect,ok:=expected[site];if !ok{return fmt.Errorf("actual selected dependency source effect not explicitly disposed")}
        o.effects=append(o.effects,effect);delete(expected,site)
    }
    if len(expected)!=0{return fmt.Errorf("unmatched explicit selected dependency source effect")}
    return nil
}

func(o *typedIRDependencyCapsuleOwner) memberCheck(decls map[string]typedIRDependencyCapsuleASTDecl)error{
    if o.Package==nil||o.Package.Type==nil||o.Export==nil||!o.Package.Type.Complete()||!o.Export.Complete(){
        return fmt.Errorf("missing actual canonical source/archive scope")
    }
    o.supported=map[types.Object]*typedIRDependencyCapsuleMember{}
    o.unsupported=map[types.Object]*typedIRDependencyCapsuleMember{}
    seen:=map[string]bool{}
    for _,list:=range []struct{supported bool;rows []typedIRDependencyCapsuleMemberSpec}{{true,o.spec.Supported},{false,o.spec.Unsupported}}{
        for _,member:=range list.rows{
            actual,export:=o.Package.Type.Scope().Lookup(member.Name),o.Export.Scope().Lookup(member.Name)
            if actual==nil||export==nil||!actual.Exported()||!export.Exported()||actual.Pkg()!=o.Package.Type||export.Pkg()!=o.Export||
                typedIRDependencyCapsuleMemberKind(actual)!=member.Kind||typedIRDependencyCapsuleMemberKind(export)!=member.Kind||
                seen[member.Name]{return fmt.Errorf("different actual selected source/archive exported member: %s",member.Name)}
            src:=decls[member.Name]
            if src.file==nil||src.name==nil||src.node==nil{return fmt.Errorf("selected exported member lacks physical defining source: %s",member.Name)}
            var checked types.Object
            if o.Source!=nil{
                checked=o.Source.Info.Defs[src.name]
                if checked==nil||checked.Pkg()!=o.Source.Type||o.Source.Type.Scope().Lookup(member.Name)!=checked||
                    typedIRDependencyCapsuleMemberKind(checked)!=member.Kind{return fmt.Errorf("different checked dependency source member")}
            }
            // Supported nominal/alias ABI is checked by its actual
            // operation provider separately. The independent export
            // object must never become a caller TypeID. Here inventory
            // the exact two actual declarations and physical source.
            item:=&typedIRDependencyCapsuleMember{member,actual,checked,export,src.node,src.file}
            if list.supported{o.supported[actual]=item}else{o.unsupported[actual]=item}
            seen[member.Name]=true
        }
    }
    for _,scope:=range []*types.Scope{o.Package.Type.Scope(),o.Export.Scope()}{
        for _,name:=range scope.Names(){if obj:=scope.Lookup(name);obj!=nil&&obj.Exported()&&!seen[name]{return fmt.Errorf("unclassified actual exported dependency member: %s",name)}}
    }
    return nil
}

func(o *typedIRDependencyCapsuleOwner) member(obj types.Object)*typedIRDependencyCapsuleMember{
    if o==nil||obj==nil||o.Package==nil||obj.Pkg()!=o.Package.Type{return nil}
    return o.supported[obj]
}

func(p *typedIRDependencyCapsulePlan) build(path string)(*typedIRDependencyCapsuleOwner,error){
    if p.active[path]{return nil,fmt.Errorf("cyclic actual dependency capsule source graph")}
    if prior:=p.owners[path];prior!=nil{return prior,nil}
    row,spec:=p.selection.byPath[path],p.specs[path]
    if row==nil||spec==nil||typedIRDependencyCapsuleLocal(row){return nil,fmt.Errorf("unowned actual selected dependency package")}
    physical,files,err:=p.physical(row,spec);if err!=nil{return nil,err}
    o:=&typedIRDependencyCapsuleOwner{plan:p,row:row,spec:spec,files:files,direct:physical.Imports,physical:physical}
    p.active[path]=true;defer delete(p.active,path)
    for _,dep:=range o.direct{
        actual,err:=p.build(dep);if err!=nil{return nil,err}
        if actual.Package==nil||actual.Package.Type==nil{return nil,fmt.Errorf("missing actual dependency checker owner")}
        o.imports=append(o.imports,actual.Package.Type)
    }
    decls,err:=o.parseSource();if err!=nil{return nil,err}
    if err:=o.effectsCheck();err!=nil{return nil,err}
    if !row.Standard{
        licenses,err:=o.readLicenses();if err!=nil{return nil,err};o.licenses=licenses
    }
    if row.Standard{
        actual,err:=p.stockImporter.Import(path);if err!=nil{return nil,err}
        if actual==nil||actual.Path()!=path||actual.Name()!=row.Name||!actual.Complete()||
            (path=="unsafe"&&actual!=types.Unsafe){return nil,fmt.Errorf("different selected canonical stock package object")}
        o.Package=&Package{GoPackage:row.GoPackage,Type:actual,State:2}
        o.Export=actual
    }
    if spec.Role=="external_checked"||spec.Role=="stock_checked"{
        pkg:=&Package{GoPackage:row.GoPackage}
        pkg.Info=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
            Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},
            Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
            Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
        for _,name:=range physical.GoFiles{
            for _,file:=range o.files{if file.name==name{pkg.Files=append(pkg.Files,file.ast);break}}
        }
        if len(pkg.Files)!=len(physical.GoFiles){return nil,fmt.Errorf("different selected checked source file set")}
        goversion:=p.selection.environment.GOVERSION
        if row.Module!=nil{goversion="go"+row.Module.GoVersion}
        cfg:=types.Config{Importer:typedIRDependencyCapsuleImporter{o},Sizes:p.sizes,GoVersion:goversion}
        checked,err:=cfg.Check(path,p.fset,pkg.Files,pkg.Info);if err!=nil{return nil,err}
        if checked==nil||checked.Path()!=path||checked.Name()!=row.Name||!checked.Complete(){
            return nil,fmt.Errorf("different actual checked dependency source owner")}
        for _,file:=range pkg.Files{if !version.IsValid(pkg.Info.FileVersions[file]){return nil,fmt.Errorf("missing actual checked file language version")}}
        actualImports:=map[*types.Package]bool{}
        for _,dep:=range checked.Imports(){if dep==nil||actualImports[dep]{return nil,fmt.Errorf("different checked direct source import identity")};actualImports[dep]=true}
        if len(actualImports)!=len(o.imports){return nil,fmt.Errorf("different checked dependency source import census")}
        for _,dep:=range o.imports{if !actualImports[dep]{return nil,fmt.Errorf("source checker imported different canonical dependency")}}
        pkg.Type=checked;pkg.State=2;o.Source=pkg
        if !row.Standard{
            o.Package=pkg
            export,err:=p.independent.Import(path);if err!=nil{return nil,err}
            if export==nil||export==checked||export.Path()!=path||export.Name()!=row.Name||!export.Complete(){
                return nil,fmt.Errorf("different independent selected external archive scope")}
            o.Export=export
        }
    }
    if o.Package==nil||o.Export==nil{return nil,fmt.Errorf("missing actual canonical selected dependency owner")}
    if err:=o.memberCheck(decls);err!=nil{return nil,err}
    p.owners[path]=o
    return o,nil
}

func(p *typedIRDependencyCapsulePlan) prepareSelected(selection *typedIRDependencyCapsuleSelection,fs *token.FileSet,
    sizes types.Sizes,stockImporter types.Importer)error{
    if p==nil||p.selection!=nil||selection==nil||fs==nil||sizes==nil||stockImporter==nil||selection.root!=p.root||
        sizes.Sizeof(types.Typ[types.Int])!=8||sizes.Sizeof(types.Typ[types.Uintptr])!=8{
        return fmt.Errorf("missing actual fixed dependency capsule source checker profile")
    }
    if err:=selection.revalidate();err!=nil{return err}
    if selection.byPath[selection.main].DefaultGODEBUG!=""||p.manifest.DefaultGODEBUG!=""{
        return fmt.Errorf("first fixed dependency capsule requires empty actual effective command default GODEBUG")
    }
    if err:=p.recheckManifest();err!=nil{return err}
    p.selection,p.fset,p.sizes,p.stockImporter=selection,fs,sizes,stockImporter
    p.owners=map[string]*typedIRDependencyCapsuleOwner{};p.active=map[string]bool{}
    p.independent=importer.ForCompiler(token.NewFileSet(),"gc",func(path string)(io.ReadCloser,error){
        row:=selection.byPath[path]
        if row==nil||row.Export==""{return nil,fmt.Errorf("missing independent selected archive")}
        if err:=typedIRExternalRegular(row.Export);err!=nil{return nil,err};return os.Open(row.Export)
    })
    localCount:=0
    for j:=range selection.rows{
        row:=&selection.rows[j]
        if typedIRDependencyCapsuleLocal(row){
            if p.specs[row.ImportPath]!=nil{return fmt.Errorf("local generated package cannot be a manual dependency capsule")}
            localCount++
            if p.localV3(){
                local:=p.localSpecs[row.ImportPath]
                if local==nil||local.Name!=row.Name||row.ImportPath==selection.main&&local.Disposition!=typedIRLocalGenerated{
                    return fmt.Errorf("missing actual selected local source disposition")
                }
            }
            continue
        }
        if p.specs[row.ImportPath]==nil{return fmt.Errorf("missing explicit selected dependency effect owner: %s",row.ImportPath)}
        if _,err:=p.build(row.ImportPath);err!=nil{return err}
    }
    if len(p.owners)!=len(p.specs){return fmt.Errorf("unselected explicit dependency capsule owner")}
    if p.localV3()&&localCount!=len(p.localSpecs){return fmt.Errorf("unselected explicit local source owner")}
    snapshot,err:=p.currentSourceSnapshot();if err!=nil{return err}
    p.snapshot=snapshot
    return nil
}

// Only explicit nonstock selected source owners are served through the
// future local loader check hook. Never return a second stock archive
// object, or a default provider for an unowned external dependency.
func(p *typedIRDependencyCapsulePlan) check(path string)(*Package,error){
    if p==nil||p.selection==nil{return nil,fmt.Errorf("missing prepared dependency capsule owner")}
    o:=p.owner(path)
    if o==nil{return nil,nil}
    if o.row.Standard{return nil,nil}
    if typedIRDependencyCapsuleLocal(o.row){return nil,fmt.Errorf("local source-only owner must use its original local checker")}
    if err:=o.revalidate();err!=nil{return nil,err}
    if o.Source==nil||o.Source!=o.Package{return nil,fmt.Errorf("different nonstock canonical source owner")}
    return o.Package,nil
}
func(p *typedIRDependencyCapsulePlan) owner(path string)*typedIRDependencyCapsuleOwner{
    if p==nil{return nil};return p.owners[path]
}
func(p *typedIRDependencyCapsulePlan) recheckManifest()error{
    if p==nil{return fmt.Errorf("missing dependency capsule manifest")}
    raw,err:=typedIRDependencyCapsuleRegular(p.path);if err!=nil{return err}
    if !bytes.Equal(raw,p.raw)||typedIRManualDigest(raw)!=p.digest{return fmt.Errorf("different actual dependency capsule manifest")}
    modRaw,err:=typedIRDependencyCapsuleRegular(filepath.Join(p.root,"go.mod"));if err!=nil{return err}
    sumRaw,err:=typedIRDependencyCapsuleRegular(filepath.Join(p.root,"go.sum"));if err!=nil{return err}
    if typedIRManualDigest(modRaw)!=p.rootModSHA||typedIRManualDigest(sumRaw)!=p.rootSumSHA{return fmt.Errorf("changed actual original module/checksum file")}
    checked,err:=typedIRDependencyCapsuleDecode(raw);if err!=nil{return err}
    if !reflect.DeepEqual(checked,p.manifest)||len(p.specs)!=len(p.manifest.Packages)||
        len(p.nativeTaskGroupOmissions)!=len(p.manifest.NativeTaskGroupOmissions){return fmt.Errorf("changed actual parsed dependency capsule plan")}
    for j:=range p.manifest.Packages{spec:=&p.manifest.Packages[j];if p.specs[spec.Path]!=spec{return fmt.Errorf("different dependency capsule manifest owner identity")}}
    for j:=range p.manifest.NativeTaskGroupOmissions{group:=&p.manifest.NativeTaskGroupOmissions[j];if p.nativeTaskGroupOmissions[group.Package]!=group{return fmt.Errorf("different native task-group omission declaration identity")}}
    if err:=p.recheckLocalSpecs();err!=nil{return err}
    if _,err:=p.checkedSelectedValueScope();err!=nil{return err}
    if _,err:=p.checkedSelectedLexicalScope();err!=nil{return err}
    return nil
}
func(o *typedIRDependencyCapsuleOwner) revalidate()error{
    if o==nil||o.plan==nil||o.row==nil||o.spec==nil||o.plan.owner(o.row.ImportPath)!=o||
        o.Package==nil||o.Package.Type==nil||o.Export==nil||len(o.direct)!=len(o.imports){return fmt.Errorf("different actual dependency capsule owner")}
    p:=o.plan
    local:=typedIRDependencyCapsuleLocal(o.row)
    if local{
        if !p.localV3()||p.localDisposition==nil||!p.localDisposition.sourceOnly(o.row.ImportPath)||
            p.localDisposition.checked(o.row.ImportPath)!=o.Package||o.Source!=o.Package||
            p.localPhysicalSpecs[o.row.ImportPath]!=o.spec||o.spec.Role!="local_source_only"{
            return fmt.Errorf("different actual checked explicit local source-only owner")
        }
    }else if p.specs[o.row.ImportPath]!=o.spec{return fmt.Errorf("different actual dependency capsule owner spec")}
    if err:=p.recheckManifest();err!=nil{return err};if err:=p.selection.revalidate();err!=nil{return err}
    physical,files,err:=p.physical(o.row,o.spec);if err!=nil{return err}
    if !reflect.DeepEqual(physical,o.physical)||len(files)!=len(o.files){return fmt.Errorf("different actual selected dependency physical inventory")}
    for j,f:=range files{old:=o.files[j];if f.name!=old.name||f.path!=old.path||f.role!=old.role||f.sha256!=old.sha256||!bytes.Equal(f.raw,old.raw){return fmt.Errorf("changed actual selected dependency source")}}
    if o.row.Standard{
        actual,err:=p.stockImporter.Import(o.row.ImportPath);if err!=nil{return err}
        if actual!=o.Package.Type||o.Export!=actual{return fmt.Errorf("different canonical selected stock owner")}
    }else{
        independent,err:=p.independent.Import(o.row.ImportPath);if err!=nil{return err}
        if o.Source!=o.Package||o.Export==o.Package.Type||independent!=o.Export||!independent.Complete(){
            return fmt.Errorf("different canonical external source/archive owner")
        }
    }
    checkedSource:=local||o.spec.Role=="external_checked"||o.spec.Role=="stock_checked"
    if (o.Source!=nil)!=checkedSource{return fmt.Errorf("different retained source checker role")}
    if o.Source!=nil&&(o.Source.Info==nil||o.Source.Type==nil){return fmt.Errorf("missing actual retained source checker")}
    for _,file:=range o.files{if file.role=="go"&&file.ast==nil{return fmt.Errorf("missing original selected source syntax pointer")}}
    for j,path:=range o.direct{actual:=p.canonicalSourceImport(path);if actual==nil||actual!=o.imports[j]{return fmt.Errorf("different actual canonical dependency source import")}}
    if !o.row.Standard&&!local{
        now,err:=o.readLicenses();if err!=nil{return err}
        if !reflect.DeepEqual(now,o.licenses){return fmt.Errorf("changed actual selected dependency module license")}
    }
    // Re-census the same original physical checked AST and actual
    // package scopes. Checking only extant map entries would miss a
    // deleted member, changed support role, or mutated effect list.
    next:=*o;next.local=nil;next.blockers=nil;next.effects=nil
    decls,err:=next.parseSource();if err!=nil{return err}
    if err=next.effectsCheck();err!=nil{return err}
    if err=next.memberCheck(decls);err!=nil{return err}
    if !reflect.DeepEqual(next.local,o.local)||!reflect.DeepEqual(next.blockers,o.blockers)||
        !reflect.DeepEqual(next.effects,o.effects)||!typedIRDependencyCapsuleSameMembers(next.supported,o.supported)||
        !typedIRDependencyCapsuleSameMembers(next.unsupported,o.unsupported){
        return fmt.Errorf("different actual retained canonical member role or source-effect census")
    }
    if o.Source!=nil{
        if o.Source.Info==nil||o.Source.Type==nil||len(o.Source.Files)!=len(o.physical.GoFiles){return fmt.Errorf("different actual retained checked dependency source")}
        for j,name:=range o.physical.GoFiles{
            found:=false
            for _,f:=range o.files{if f.name==name&&f.ast==o.Source.Files[j]{found=true;break}}
            if !found{return fmt.Errorf("different retained actual source file pointer")}
        }
    }
    return nil
}

func typedIRDependencyCapsuleSameMembers(a,b map[types.Object]*typedIRDependencyCapsuleMember)bool{
    if len(a)!=len(b){return false}
    for obj,x:=range a{
        y:=b[obj]
        if x==nil||y==nil||x.spec!=y.spec||x.Object!=y.Object||x.SourceObject!=y.SourceObject||
            x.ExportObject!=y.ExportObject||x.decl!=y.decl||x.file!=y.file{return false}
    }
    return true
}
func(o *typedIRDependencyCapsuleOwner) readLicenses()([]typedIRDependencyCapsuleLicense,error){
    if o==nil||o.row==nil||o.row.Module==nil||o.spec==nil||o.spec.Module==nil{return nil,fmt.Errorf("missing selected module license owner")}
    root,err:=typedIRExternalCanonicalDir(o.row.Module.Dir);if err!=nil{return nil,err}
    out:=[]typedIRDependencyCapsuleLicense{}
    for _,spec:=range o.spec.Module.Licenses{
        path:=filepath.Join(root,filepath.FromSlash(spec.File))
        if !in(root,path){return nil,fmt.Errorf("different selected physical module notice")}
        raw,err:=typedIRDependencyCapsuleRegular(path);if err!=nil{return nil,err}
        if typedIRManualDigest(raw)!=spec.SHA256{return nil,fmt.Errorf("changed selected dependency module notice")}
        out=append(out,typedIRDependencyCapsuleLicense{spec.File,path,spec.SHA256,raw})
    }
    return out,nil
}
func(p *typedIRDependencyCapsulePlan) corroboratingOwner(path string)(*types.Package,error){
    owner:=p.owner(path)
    if owner==nil{return nil,fmt.Errorf("missing actual selected independent archive owner")}
    if err:=owner.revalidate();err!=nil{return nil,err}
    actual,err:=p.independent.Import(path);if err!=nil{return nil,err}
    if actual==nil||actual.Path()!=path||actual.Name()!=owner.row.Name||!actual.Complete()||
        (owner.row.Standard&&path!="unsafe"&&actual==owner.Package.Type)||
        (!owner.row.Standard&&actual!=owner.Export){
        return nil,fmt.Errorf("different completed independent selected archive identity")
    }
    return actual,nil
}
func(p *typedIRDependencyCapsulePlan) currentSourceSnapshot()(typedIRDependencyCapsuleSourceSnapshot,error){
    out:=typedIRDependencyCapsuleSourceSnapshot{Schema:"go2rust-dependency-capsules/source-snapshot-v1",Root:p.root,Main:p.selection.main,
        Packages:[]typedIRDependencyCapsuleSnapshotPackage{}}
    for j:=range p.selection.rows{
        row:=&p.selection.rows[j]
        if typedIRDependencyCapsuleLocal(row){
            var spec *typedIRDependencyCapsulePackageSpec
            if p.localV3(){
                spec=p.localPhysicalSpecs[row.ImportPath]
                if p.localDisposition!=nil&&p.localDisposition.sourceOnly(row.ImportPath){
                    owner:=p.owner(row.ImportPath)
                    if owner==nil{return out,fmt.Errorf("missing actual selected local source-only snapshot owner")}
                    if err:=owner.revalidate();err!=nil{return out,err}
                    out.Packages=append(out.Packages,owner.physical)
                    continue
                }
            }
            physical,_,err:=p.physical(row,spec);if err!=nil{return out,err}
            out.Packages=append(out.Packages,physical)
        }else{
            owner:=p.owner(row.ImportPath);if owner==nil{return out,fmt.Errorf("unowned actual selected dependency snapshot")}
            if err:=owner.revalidate();err!=nil{return out,err}
            out.Packages=append(out.Packages,owner.physical)
        }
    }
    return out,nil
}
func(p *typedIRDependencyCapsulePlan) sourceSnapshot()(typedIRDependencyCapsuleSourceSnapshot,error){
    if p==nil||p.selection==nil{return typedIRDependencyCapsuleSourceSnapshot{},fmt.Errorf("missing prepared source snapshot")}
    if err:=p.recheckManifest();err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},err}
    if err:=p.selection.revalidate();err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},err}
    if p.localV3(){
        if p.localDisposition==nil||len(p.owners)!=len(p.specs)+p.sourceOnlyOwnerCount(){return typedIRDependencyCapsuleSourceSnapshot{},fmt.Errorf("missing actual checked explicit local source disposition")}
        if err:=p.localDisposition.revalidate();err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},err}
    }
    out,err:=p.currentSourceSnapshot();if err!=nil{return out,err}
    if !reflect.DeepEqual(out,p.snapshot){return out,fmt.Errorf("different selected physical dependency source snapshot")}
    return out,nil
}
func(p *typedIRDependencyCapsulePlan) checkedNativeSourceSnapshot(raw []byte)(typedIRDependencyCapsuleSourceSnapshot,string,error){
    actual,err:=p.sourceSnapshot();if err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
    d:=json.NewDecoder(bytes.NewReader(raw))
    if err=typedIRManualJSONValue(d);err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
    if _,err=d.Token();err!=io.EOF{return typedIRDependencyCapsuleSourceSnapshot{},"",fmt.Errorf("trailing native source snapshot data")}
    fields,err:=typedIRDependencyCapsuleKeys(raw,"schema","root","main","packages");if err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
    var rows []json.RawMessage
    if err=json.Unmarshal(fields["packages"],&rows);err!=nil||rows==nil{return typedIRDependencyCapsuleSourceSnapshot{},"",fmt.Errorf("missing actual native selected source rows")}
    for _,row:=range rows{
        f,err:=typedIRDependencyCapsuleKeys(row,"path","name","dir","module_path","module_version","module_sum","go_mod_sum","go_mod_sha256","go_version","go_files","compiled_go_files","files","export_path","export_sha256","imports","import_map")
        if err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
        if err=typedIRDependencyCapsuleArray(f["files"],"name","role","physical","sha256","bytes");err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
    }
    var current typedIRDependencyCapsuleSourceSnapshot
    d=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields();if err=d.Decode(&current);err!=nil{return typedIRDependencyCapsuleSourceSnapshot{},"",err}
    if !reflect.DeepEqual(actual,current){return typedIRDependencyCapsuleSourceSnapshot{},"",fmt.Errorf("different native compared to actual selected physical source snapshot")}
    return actual,typedIRManualDigest(raw),nil
}
func(p *typedIRDependencyCapsulePlan) checkNativeSourceSnapshot(raw []byte)(string,error){
    _,sha,err:=p.checkedNativeSourceSnapshot(raw)
    return sha,err
}
