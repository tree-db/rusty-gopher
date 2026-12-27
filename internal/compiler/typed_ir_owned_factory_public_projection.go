package compiler

// Source-only owned factory interface projection. A Go method-set proof is
// not a Rust interface box, live handle, method body/effect, or class gate.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "sort"
)

type typedIROwnedFactoryInterfaceMemberSource struct {
    Name string `json:"name"`
    Span IRSpan `json:"span"`
    SHA256 string `json:"sha256"`
}

type typedIROwnedFactoryInterfaceSource struct {
    Nominal string `json:"nominal"`
    Span IRSpan `json:"span"`
    SHA256 string `json:"sha256"`
    Members []typedIROwnedFactoryInterfaceMemberSource `json:"members"`
}

// Only explicitly declared, checked named interfaces in the captured source
// are selected. Embedded or promoted/transitive methods are not inferred.
func typedIROwnedFactoryInterfaceSourceFor(p *IRProgram,n *types.Named)(*typedIROwnedFactoryInterfaceSource,map[string]*types.Func,error){
    fail:=func()(*typedIROwnedFactoryInterfaceSource,map[string]*types.Func,error){
        return nil,nil,fmt.Errorf("unproved exact explicit factory interface source")
    }
    if p==nil{return fail()}
    id,ok:=typedIROwnedLifecycleNominal(n);if !ok{return fail()}
    iface,ok:=n.Underlying().(*types.Interface);if !ok||!iface.IsMethodSet()||iface.NumEmbeddeds()!=0||iface.NumMethods()==0{return fail()}
    pkgID:=p.packageIDs[n.Obj().Pkg()]
    if pkgID==0||int(pkgID)>=len(p.Packages){return fail()}
    pkg:=p.SourcePackage(pkgID)
    if pkg==nil||pkg.Type!=n.Obj().Pkg()||pkg.Info==nil{return fail()}
    var spec *ast.TypeSpec;var fileID IRFileID;var shape *ast.InterfaceType
    for _,f:=range pkg.Files{
        if f==nil{return fail()}
        fid:=p.fileIDs[f]
        if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=f||p.Files[fid].Package!=pkgID{return fail()}
        for _,d:=range f.Decls{
            g,ok:=d.(*ast.GenDecl);if !ok{continue}
            for _,raw:=range g.Specs{
                t,ok:=raw.(*ast.TypeSpec);if !ok||t.Name==nil||pkg.Info.Defs[t.Name]!=n.Obj(){continue}
                if t.Name.Name!=n.Obj().Name()||t.Name.Pos()!=n.Obj().Pos(){return fail()}
                x,ok:=t.Type.(*ast.InterfaceType);if !ok||spec!=nil||t.Assign.IsValid()||t.TypeParams!=nil||x.Methods==nil{return fail()}
                spec,fileID,shape=t,fid,x
            }
        }
    }
    if spec==nil||len(shape.Methods.List)!=iface.NumMethods(){return fail()}
    sha,err:=typedIRManualMaintenanceRegionSHA(p,fileID,spec);if err!=nil{return nil,nil,err}
    row:=&typedIROwnedFactoryInterfaceSource{Nominal:id,Span:p.Span(fileID,spec),SHA256:sha}
    methods:=map[string]*types.Func{}
    for _,field:=range shape.Methods.List{
        if field==nil||len(field.Names)!=1||field.Names[0]==nil{return fail()}
        if _,ok:=field.Type.(*ast.FuncType);!ok{return fail()}
        m,ok:=pkg.Info.Defs[field.Names[0]].(*types.Func)
        if !ok||m.Pkg()!=pkg.Type||!m.Exported()||m.Origin()!=m||m.Name()!=field.Names[0].Name||m.Pos()!=field.Names[0].Pos()||methods[m.Name()]!=nil{return fail()}
        methods[m.Name()]=m
        sha,err:=typedIRManualMaintenanceRegionSHA(p,fileID,field);if err!=nil{return nil,nil,err}
        row.Members=append(row.Members,typedIROwnedFactoryInterfaceMemberSource{m.Name(),p.Span(fileID,field),sha})
    }
    for j:=0;j<iface.NumMethods();j++{m:=iface.Method(j);if methods[m.Name()]!=m{return fail()}}
    sort.Slice(row.Members,func(i,j int)bool{return row.Members[i].Name<row.Members[j].Name})
    return row,methods,nil
}

type typedIROwnedFactoryProjectedMethodSource struct {
    Name string `json:"name"`
    Public bool `json:"public"`
    Declaration string `json:"declaration"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    PublicShape []any `json:"public_shape,omitempty"`
}

type typedIROwnedFactoryProjectionClass struct {
    Nominal string `json:"nominal"`
    SelectedForCandidate bool `json:"selected_for_candidate"`
    Methods []typedIROwnedFactoryProjectedMethodSource `json:"methods"`
}

type typedIROwnedFactoryPublicProjection struct {
    FactorySourceABI string `json:"factory_source_abi"`
    Public *typedIROwnedFactoryInterfaceSource `json:"public"`
    Lower *typedIROwnedFactoryInterfaceSource `json:"lower"`
    Classes []typedIROwnedFactoryProjectionClass `json:"classes"`
    ProjectionABI string `json:"projection_abi"`
    NeedsIndependentLiveClass bool `json:"needs_independent_live_class"`
    NeedsIndependentPublicBox bool `json:"needs_independent_public_box"`
    NeedsIndependentMemberABIAndEffects bool `json:"needs_independent_member_abi_and_effects"`
    NeedsIndependentErrorAndLifetime bool `json:"needs_independent_error_and_lifetime"`
}

// Reauthenticate the exact source factory and complete actual return-class
// census before checking both interfaces and every direct concrete method.
// Public method shapes have no receiver/body/effect or runtime-box authority.
func typedIROwnedFactoryPublicProjectionFor(p *IRProgram,contract *typedIROwnedLifecycleContract,closed string,
    errorRoot,field *types.Var,lower *types.Func,rootInput typedIROwnedFactoryRootInputSpec,classes []*types.Named)(*typedIROwnedFactoryPublicProjection,error){
    fail:=func(reason string)(*typedIROwnedFactoryPublicProjection,error){return nil,fmt.Errorf("unproved checked owned factory public projection: %s",reason)}
    source,err:=typedIROwnedForwardedFactorySourceFor(p,contract,closed,errorRoot,field,lower,rootInput)
    if err!=nil{return nil,err}
    if source.Factory==nil||source.Factory.Inventory==nil||source.Factory.Inventory.OwnershipAuthority||
        !source.Factory.RequiresActualRuntimeRootClass||!source.Factory.RequiresActualCursorLifetime||!source.Factory.Inventory.RequiresRuntimeAlternativeExclusion{return fail("missing independent selected class and lifetime")}
    sig:=contract.Origin.Type().(*types.Signature)
    lsig:=lower.Type().(*types.Signature)
    pub,ok:=types.Unalias(sig.Results().At(0).Type()).(*types.Named);if !ok||pub.Obj().Type()!=pub{return fail("exact public named interface")}
    wide,ok:=types.Unalias(lsig.Results().At(0).Type()).(*types.Named);if !ok||wide.Obj().Type()!=wide||wide==pub{return fail("exact lower named interface")}
    public,pm,err:=typedIROwnedFactoryInterfaceSourceFor(p,pub);if err!=nil{return nil,err}
    lowerSource,lm,err:=typedIROwnedFactoryInterfaceSourceFor(p,wide);if err!=nil{return nil,err}
    if public.Nominal!=source.PublicInterface||lowerSource.Nominal!=source.LowerInterface||
        len(pm)>=len(lm)||!types.AssignableTo(wide,pub){return fail("exact widening-source subset")}
    for name,m:=range pm{
        w:=lm[name]
        if w==nil||!types.Identical(w.Type(),m.Type()){return fail("different checked public member shape")}
    }
    ids:=source.Factory.Inventory.ConcreteAlternatives
    if len(classes)!=len(ids)||len(classes)<2{return fail("complete actual returned concrete roster")}
    byID:=map[string]*types.Named{}
    for _,n:=range classes{
        id,ok:=typedIROwnedLifecycleNominal(n)
        if !ok||n.Obj().Type()!=n||byID[id]!=nil{return fail("distinct checked class identities")}
        byID[id]=n
    }
    if byID[source.Factory.SelectedConcrete]!=contract.Derived{return fail("actual selected candidate child")}
    result:=&typedIROwnedFactoryPublicProjection{FactorySourceABI:source.CandidateABI,Public:public,Lower:lowerSource,
        NeedsIndependentLiveClass:true,NeedsIndependentPublicBox:true,NeedsIndependentMemberABIAndEffects:true,NeedsIndependentErrorAndLifetime:true}
    for _,id:=range ids{
        n:=byID[id];if n==nil{return fail("missing actual alternate class")}
        ptr:=types.NewPointer(n)
        if !types.Implements(ptr,pub.Underlying().(*types.Interface))||!types.Implements(ptr,wide.Underlying().(*types.Interface)){return fail("actual concrete class does not implement both interfaces")}
        class:=typedIROwnedFactoryProjectionClass{Nominal:id,SelectedForCandidate:n==contract.Derived}
        set:=types.NewMethodSet(ptr)
        for _,member:=range lowerSource.Members{
            w:=lm[member.Name]
            selected:=set.Lookup(w.Pkg(),w.Name())
            if selected==nil||len(selected.Index())!=1||!types.Identical(selected.Recv(),ptr){return fail("exact direct concrete member source")}
            f,ok:=selected.Obj().(*types.Func)
            if !ok||f.Pkg()!=n.Obj().Pkg()||f.Origin()!=f||!types.Identical(f.Type(),w.Type()){return fail("different actual concrete member signature")}
            fs,ok:=f.Type().(*types.Signature)
            if !ok||fs.Recv()==nil||!types.Identical(fs.Recv().Type(),ptr){return fail("different declared concrete receiver")}
            actual,err:=typedIROwnedFactoryNodeFor(p,f);if err!=nil{return nil,err}
            row:=typedIROwnedFactoryProjectedMethodSource{Name:w.Name(),Public:pm[w.Name()]!=nil,
                Declaration:actual.row.ID,DeclarationSHA256:actual.row.DeclarationSHA256,BodySHA256:actual.row.BodySHA256}
            if m:=pm[w.Name()];m!=nil{
                row.PublicShape,err=typedIROwnedLifecycleInterfaceMethodShape(m);if err!=nil{return nil,err}
            }
            class.Methods=append(class.Methods,row)
        }
        result.Classes=append(result.Classes,class)
    }
    raw,err:=json.Marshal([]any{"go2rust-checked-owned-factory-interface-projection/v1",result.FactorySourceABI,
        result.Public,result.Lower,result.Classes})
    if err!=nil{return nil,err}
    result.ProjectionABI=typedIRManualDigest(raw)
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return result,nil
}
