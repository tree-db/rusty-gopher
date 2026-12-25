package compiler

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
    "reflect"
    "sort"
)

// One explicit source-only resource owner. The original checker retains
// every selected local file/object; this plan does not create a second
// checker, change a Go type, omit an effect, or replace an original
// package with a Rust implementation.
type typedIRManualResourcePlan struct {
    program *IRProgram
    input *typedIRDependencyCapsuleInput
    local *typedIRDependencyCapsuleLocalDisposition
    owner *typedIRDependencyCapsuleOwner
    spec typedIRManualResourceSpec
    source *typedIRManualResourceSource
    hand map[string]*typedIRManualResourceHandInput
    use *typedIRManualResourceUseProof
}

func typedIRManualResourceSourceFiles(p *IRProgram,d *typedIRDependencyCapsuleLocalDisposition,path string)(map[*ast.File]typedIRManualResourceSourceFile,error) {
    if p==nil||p.Compiler==nil||d==nil||d.compiler!=p.Compiler||d.checked(path)==nil||!d.sourceOnly(path){
        return nil,fmt.Errorf("missing actual checked manual resource source-only owner")
    }
    actual:=d.owners[path]
    if actual==nil||actual.pkg!=d.checked(path){return nil,fmt.Errorf("different actual manual resource source file owner")}
    files:=map[*ast.File]typedIRManualResourceSourceFile{}
    for _,f:=range actual.files{
        rel,err:=filepath.Rel(p.Compiler.root,f.path)
        if err!=nil||!typedIRManualRelative(filepath.ToSlash(rel),".go")||f.ast==nil||files[f.ast].Path!=""{
            return nil,fmt.Errorf("different actual manual resource physical parser file")
        }
        files[f.ast]=typedIRManualResourceSourceFile{Path:filepath.ToSlash(rel),Source:append([]byte(nil),f.raw...)}
    }
    if len(files)!=len(actual.pkg.Files){return nil,fmt.Errorf("incomplete actual manual resource source files")}
    return files,nil
}

func typedIRManualResourceIndependentExport(owner *typedIRDependencyCapsuleOwner,source *typedIRManualResourceSource)error {
    if owner==nil||owner.Package==nil||owner.Source!=owner.Package||owner.Export==nil||source==nil||source.named==nil||
        owner.Package.Type==nil||owner.Export==owner.Package.Type||owner.Export.Path()!=owner.Package.Type.Path()||
        !owner.Export.Complete()||source.named.Obj().Pkg()!=owner.Package.Type{
        return fmt.Errorf("missing actual independent manual resource export owner")
    }
    typeObject:=owner.Export.Scope().Lookup(source.named.Obj().Name())
    typeName,ok:=typeObject.(*types.TypeName)
    if !ok||typeName.IsAlias()||typeName.Pkg()!=owner.Export||owner.member(source.named.Obj())==nil{
        return fmt.Errorf("different actual selected manual resource type export")
    }
    exported,ok:=typeName.Type().(*types.Named)
    if !ok||exported.Obj()!=typeName||types.Identical(exported,source.named){return fmt.Errorf("different independent nominal manual resource export")}
    methods:=types.NewMethodSet(types.NewPointer(exported))
    for fn,member:=range source.members{
        if member==nil||member.Origin!=fn||fn.Pkg()!=owner.Package.Type{
            return fmt.Errorf("different actual resource source operation owner")
        }
        var export *types.Func
        if member.Spec.Role=="open"{
            export,_=owner.Export.Scope().Lookup(fn.Name()).(*types.Func)
            if owner.member(fn)==nil{return fmt.Errorf("unclassified explicit manual resource constructor")}
        }else{
            selected:=methods.Lookup(owner.Export,fn.Name())
            if selected==nil||len(selected.Index())!=1{return fmt.Errorf("different actual independent resource method export")}
            export,_=selected.Obj().(*types.Func)
        }
        if export==nil||export==fn||export.Pkg()!=owner.Export||export.Name()!=fn.Name()||
            typedIRManualResourceSignature(member.Spec.Role,export,exported)!=nil{
            return fmt.Errorf("different actual independent resource operation ABI: %s",fn.Name())
        }
        // The source/independent archive type universes are distinct by
        // design. Both independently satisfy the same closed role ABI,
        // including the actual owner-specific nominal pointer identity.
    }
    return nil
}

func prepareTypedIRManualResourcePlan(p *IRProgram,in *typedIRDependencyCapsuleInput,d *typedIRDependencyCapsuleLocalDisposition)(*typedIRManualResourcePlan,error) {
    if p==nil||in==nil||in.plan==nil||in.selection==nil||in.native==nil||p.dependencyCapsuleInput!=in||
        p.localSourceDisposition!=d||d==nil||d.selection!=in.selection||in.plan.selection!=in.selection{
        return nil,fmt.Errorf("missing actual explicit resource source plan")
    }
    specs:=in.plan.manifest.ManualResources
    if err:=typedIRValidateManualResourceSpecsProfile(specs,in.plan.localV4(),in.plan.localV5());err!=nil{return nil,err}
    spec:=specs[0]
    spec.Operations=append([]typedIRManualResourceOperationSpec(nil),spec.Operations...)
    spec.ErrorRoots=append([]typedIRManualResourceErrorRootSpec(nil),spec.ErrorRoots...)
    actual:=d.checked(spec.Package)
    owner:=in.plan.owner(spec.Package)
    if actual==nil||!d.sourceOnly(spec.Package)||owner==nil||owner.plan!=in.plan||owner.Package!=actual||
        owner.spec==nil||owner.spec.Provider!="manual_readonly_resource"||actual.Type==nil||
        p.packageIDs[actual.Type]!=0||p.StockPaths[spec.Package]{
        return nil,fmt.Errorf("different actual explicitly selected manual resource owner")
    }
    files,err:=typedIRManualResourceSourceFiles(p,d,spec.Package);if err!=nil{return nil,err}
    source,err:=prepareTypedIRManualResourceSource(p.Compiler,actual,spec,files);if err!=nil{return nil,err}
    if err=typedIRManualResourceIndependentExport(owner,source);err!=nil{return nil,err}
    hand,err:=typedIRReadManualResourceHandInputs(in.plan,spec);if err!=nil{return nil,err}
    return &typedIRManualResourcePlan{program:p,input:in,local:d,owner:owner,spec:spec,source:source,hand:hand},nil
}

func(r *typedIRManualResourcePlan) revalidateInputs()error{
    if r==nil||r.program==nil||r.program.manualResourcePlan!=r||r.source==nil||r.input==nil||r.local==nil{
        return fmt.Errorf("different actual retained manual resource input")
    }
    if err:=r.source.revalidate();err!=nil{return err}
    now,err:=prepareTypedIRManualResourcePlan(r.program,r.input,r.local);if err!=nil{return err}
    if now.owner!=r.owner||now.source.named!=r.source.named||!reflect.DeepEqual(now.spec,r.spec)||
        len(now.source.members)!=len(r.source.members)||len(now.hand)!=len(r.hand){
        return fmt.Errorf("changed actual explicit manual resource owner")
    }
    for fn,member:=range r.source.members{
        next:=now.source.members[fn]
        if member==nil||next==nil||next.Origin!=member.Origin||next.Signature!=member.Signature||
            next.Decl!=member.Decl||next.Package!=member.Package||next.ID!=member.ID||next.Spec!=member.Spec||
            next.GoFile!=member.GoFile||next.DeclarationStart!=member.DeclarationStart||next.DeclarationEnd!=member.DeclarationEnd||
            next.BodyStart!=member.BodyStart||next.BodyEnd!=member.BodyEnd{
            return fmt.Errorf("changed actual manual resource source declaration")
        }
    }
    for role,hand:=range r.hand{
        other:=now.hand[role]
        if hand==nil||other==nil||other.spec!=hand.spec||other.physical!=hand.physical||!bytes.Equal(other.raw,hand.raw){
            return fmt.Errorf("changed explicit manual resource handwritten bytes")
        }
    }
    return nil
}

// A source plan is established before the concrete demand registry is
// rebuilt. Only the same actual checked local source-only nominal object
// may terminate the runtime type walk; this is no operation/usage grant.
// The original Go type is never changed and final resource use is mandatory.
func(p *IRProgram) manualResourceNominalTerminal(named *types.Named)bool{
    if p==nil||named==nil||p.manualResourcePlan==nil{return false}
    r:=p.manualResourcePlan
    return r.program==p&&r.input!=nil&&r.input==p.dependencyCapsuleInput&&
        r.local!=nil&&r.local==p.localSourceDisposition&&r.source!=nil&&r.source.named==named&&
        r.owner!=nil&&r.owner.Package!=nil&&r.owner.Source==r.owner.Package&&r.owner.Package.Type!=nil&&
        r.source.owner==r.owner.Package&&r.local.checked(r.spec.Package)==r.owner.Package&&
        r.local.sourceOnly(r.spec.Package)&&named.Obj()!=nil&&named.Obj().Pkg()==r.owner.Package.Type&&
        p.packageIDs[r.owner.Package.Type]==0&&!p.StockPaths[r.spec.Package]
}

func(e irRustEmitter) manualResourceType(id IRTypeID)(string,bool,error){
    if e.p==nil||e.p.manualResourcePlan==nil{return "",false,nil}
    r:=e.p.manualResourcePlan
    if id==0||int(id)>=len(e.p.Types){return "",false,nil}
    row:=e.p.Types[id]
    if r.source==nil||row.Go!=r.source.named{return "",false,nil}
    if r.program!=e.p||r.use==nil||r.use.namedType!=id||row.ID!=id||row.Kind!=IRTypeNamed||
        row.Underlying!=0||!e.p.manualResourceNominalTerminal(r.source.named){
        return "",true,fmt.Errorf("unproved actual opaque manual resource type terminal")
    }
    // The Go nominal identity remains on this actual IRType. Only the
    // private referent representation terminates the Rust layout walk.
    return "crate::go_native_readonly_resource::ReadOnlyResourceHeader",true,nil
}

func(p *IRProgram) manualResourceNotSelected()([]string,error){
    out:=[]string{}
    if p==nil||p.localSourceDisposition==nil{return out,nil}
    d:=p.localSourceDisposition
    if p.manualResourcePlan==nil||d.compiler!=p.Compiler{return nil,fmt.Errorf("different explicit local source disposition output")}
    if err:=d.revalidate();err!=nil{return nil,err}
    seen:=map[string]bool{}
    for path,owner:=range d.owners{
        if !d.sourceOnly(path){continue}
        if owner==nil||d.checked(path)!=owner.pkg||p.packageIDs[owner.checked]!=0{return nil,fmt.Errorf("source-only owner gained a generated counterpart")}
        for _,file:=range owner.files{
            rel,err:=filepath.Rel(p.Compiler.root,file.path)
            name:=filepath.ToSlash(rel)
            if err!=nil||!typedIRManualRelative(name,".go")||seen[name]{return nil,fmt.Errorf("different explicit source-only physical Go file")}
            seen[name]=true;out=append(out,name)
        }
    }
    for _,file:=range p.Files[1:]{if seen[file.Path]{return nil,fmt.Errorf("source-only physical file gained generated counterpart")}}
    sort.Strings(out)
    return out,nil
}
