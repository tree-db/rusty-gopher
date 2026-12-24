package compiler

// Physical direct local import and exact checked caller-file custody
// for an explicitly selected canonical external source owner. This
// is pure evidence, deliberately independent of no-local-work,
// initialized state, callable admission or startup scheduling. A
// caller must combine it with the actual explicit dependency startup
// and operation proof; this helper alone grants no import or call.

import (
    "fmt"
    "go/ast"
    "go/types"
    "strconv"
)

type typedIRExternalImportEdge struct {
    source *Package
    packageID IRPackageID
    file IRFileID
    spec *ast.ImportSpec
    name *types.PkgName
    span IRSpan
}
type typedIRExternalImportCensus struct {
    program *IRProgram
    owner *typedIRExternalSourceOwner
    edges []typedIRExternalImportEdge
}

func prepareTypedIRExternalImportCensus(p *IRProgram,owner *typedIRExternalSourceOwner)(*typedIRExternalImportCensus,error){
    if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.GoSizes==nil||
        p.Entry==0||len(p.TestRoots)!=0||p.IntBits!=64||p.StockProfile==nil||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||
        p.StockProfile.GoArch!="amd64"||p.StockProfile.GoFlags!=""||
        owner==nil||owner.plan==nil||owner.plan.owner!=owner||owner.Package==nil||
        owner.Package.Info==nil||owner.fset!=p.Compiler.fs||owner.sizes!=p.GoSizes{
        return nil,fmt.Errorf("missing actual canonical external source import census")
    }
    dep:=owner.Package.Type
    if dep==nil||!dep.Complete()||p.packageIDs[dep]!=0||p.StockPaths[dep.Path()]||
        owner.Package.ImportPath!=dep.Path(){
        return nil,fmt.Errorf("different actual external source import owner")
    }
    // The explicit external package must remain distinct from every
    // actually generated package and the standard provider registry.
    for _,pkg:=range p.Compiler.pkgs{
        if pkg==nil||pkg.Type==dep||pkg.ImportPath==dep.Path(){return nil,fmt.Errorf("external source would enter local source registry")}
    }
    proof:=&typedIRExternalImportCensus{program:p,owner:owner}
    for j:=1;j<len(p.Packages);j++{
        row:=p.Packages[j]
        source:=row.Source
        id:=IRPackageID(j)
        if row.ID!=id||source==nil||source.Type==nil||source.Info==nil||
            p.packageIDs[source.Type]!=id||source.Type==dep||source.Type.Path()==dep.Path(){
            return nil,fmt.Errorf("different actual external import caller package")
        }
        direct:=0
        for _,actual:=range source.Type.Imports(){
            if actual==nil{return nil,fmt.Errorf("missing actual source import")}
            if actual.Path()==dep.Path()&&actual!=dep{return nil,fmt.Errorf("different external type-checker package identity")}
            if actual==dep{direct++}
        }
        listed:=0
        for _,name:=range source.GoPackage.Imports{if name==dep.Path(){listed++}}
        if direct>1||listed!=direct{return nil,fmt.Errorf("different actual selected external direct import census")}
        before:=len(proof.edges)
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files){return nil,fmt.Errorf("missing actual external import source file")}
            file:=p.Files[fid]
            if file.ID!=fid||file.Package!=id||file.AST==nil||file.Source==nil||
                p.fileIDs[file.AST]!=fid{return nil,fmt.Errorf("different actual external import physical file")}
            found:=false
            for _,spec:=range file.AST.Imports{
                if spec==nil||spec.Path==nil{return nil,fmt.Errorf("missing actual source import declaration")}
                literal,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return nil,err}
                resolved:=literal;if mapped:=source.ImportMap[literal];mapped!=""{resolved=mapped}
                imported:=source.Info.PkgNameOf(spec)
                if resolved!=dep.Path()&&(imported==nil||imported.Imported()!=dep){continue}
                if found||direct!=1||literal!=dep.Path()||resolved!=dep.Path()||
                    imported==nil||imported.Pkg()!=source.Type||imported.Imported()!=dep||
                    imported.Name()==""{
                    return nil,fmt.Errorf("different actual external import spec/object")
                }
                span:=p.SpanNode(spec)
                if span.File!=fid||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
                    return nil,fmt.Errorf("missing physical source span of actual external direct import")
                }
                proof.edges=append(proof.edges,typedIRExternalImportEdge{source,id,fid,spec,imported,span})
                found=true
            }
        }
        if (len(proof.edges)>before)!=(direct==1){
            return nil,fmt.Errorf("different actual external direct import source census")
        }
    }
    if len(proof.edges)==0{return nil,fmt.Errorf("selected external dependency has no actual local direct import")}
    return proof,nil
}

func(a *typedIRExternalImportCensus) same(b *typedIRExternalImportCensus)bool{
    if a==nil||b==nil||a.program!=b.program||a.owner!=b.owner||len(a.edges)!=len(b.edges){return false}
    for j,e:=range a.edges{if e!=b.edges[j]{return false}}
    return true
}
func(s *typedIRExternalImportCensus) revalidate()error{
    if s==nil||s.owner==nil{return fmt.Errorf("missing actual external import census")}
    now,err:=prepareTypedIRExternalImportCensus(s.program,s.owner)
    if err!=nil{return err}
    if !s.same(now){return fmt.Errorf("different actual external source import census")}
    return nil
}

// The actual source edge and caller-file PkgName scope only; callers
// must still bind the distinct initializer/no-work proof and operation.
func(s *typedIRExternalImportCensus) ownsImport(p *IRProgram,source,dep *types.Package)bool{
    if s==nil||p==nil||s.program!=p||source==nil||dep==nil||s.owner==nil||s.owner.Package==nil||
        s.owner.Package.Type!=dep||s.owner.plan==nil||s.owner.plan.owner!=s.owner||p.packageIDs[dep]!=0||p.StockPaths[dep.Path()]{return false}
    for _,edge:=range s.edges{
        if edge.source.Type==source&&p.SourcePackage(edge.packageID)==edge.source&&
            edge.name.Imported()==dep{return true}
    }
    return false
}

func(s *typedIRExternalImportCensus) ownsSite(site *typedIRCheckedExternalFunctionSite)bool{
    if s==nil||site==nil||site.program!=s.program||site.origin==nil||site.source==nil||site.source.Info==nil||
        site.caller==nil||site.expression==nil||
        !s.ownsImport(site.program,site.source.Type,site.origin.Pkg()){return false}
    // Actual import scope is file-local. Qualified references use
    // that checked PkgName object; dot uses only the actual source
    // function selected by E and a dot-import receipt in that file.
    var qualifier *types.PkgName
    switch x:=ast.Unparen(site.expression.Fun).(type){
    case *ast.Ident:
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(x.X).(*ast.Ident)
        if id==nil{return false}
        qualifier,_=site.source.Info.Uses[id].(*types.PkgName)
        if qualifier==nil{return false}
    default:return false
    }
    found:=0
    for _,edge:=range s.edges{
        if edge.source!=site.source||edge.packageID!=site.caller.Package||edge.file!=site.instruction.Span.File{continue}
        if qualifier==edge.name||(qualifier==nil&&edge.spec.Name!=nil&&edge.spec.Name.Name=="."){
            found++
        }
    }
    return found==1
}


func(s *typedIRExternalImportCensus) receipts()([]typedIRExternalImportReceipt,error){
    if err:=s.revalidate();err!=nil{return nil,err}
    out:=[]typedIRExternalImportReceipt{}
    for _,edge:=range s.edges{
        file:=s.program.Files[edge.file]
        mode:="qualified"
        if edge.spec.Name!=nil{switch edge.spec.Name.Name{case "_":mode="blank";case ".":mode="dot"}}
        out=append(out,typedIRExternalImportReceipt{edge.source.Type.Path(),edge.packageID,
            file.Path,typedIRManualDigest(file.Source),edge.span,edge.name.Name(),mode})
    }

    return out,nil
}
