package compiler

// Explicit startup-only bodyless adapter ownership. The original checked
// InitOrder call and global assignment remain generated. Only the actual
// selected named native symbol's bool ABI may be replaced by the separate
// submitted hand manifest. No package startup omission or foreign linkage.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
)

type typedIRManualArchivedStartupSpec struct {
    Package string `json:"package"`
    Ordinal int `json:"ordinal"`
    Variable string `json:"variable"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    LHSStart int `json:"lhs_start"`
    LHSEnd int `json:"lhs_end"`
    LHSSHA256 string `json:"lhs_sha256"`
    RHSStart int `json:"rhs_start"`
    RHSEnd int `json:"rhs_end"`
    RHSSHA256 string `json:"rhs_sha256"`
    BodylessID string `json:"bodyless_id"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    AssemblyGoFile string `json:"assembly_go_file"`
    AssemblySHA256 string `json:"assembly_sha256"`
    ManualManifestSHA256 string `json:"manual_manifest_sha256"`
}
func(s *typedIRManualArchivedStartupSpec) valid()bool{
    if s==nil||!typedIRExternalPackagePath(s.Package)||s.Ordinal<0||!token.IsIdentifier(s.Variable)||s.Variable=="_"||
        !typedIRManualRelative(s.GoFile,".go")||!strings.HasPrefix(s.GoFile,"@modules/")||
        !typedIRManualRelative(s.AssemblyGoFile,".s")||!strings.HasPrefix(s.AssemblyGoFile,"@modules/")||
        s.LHSStart<0||s.LHSEnd<=s.LHSStart||s.RHSStart<s.LHSEnd||s.RHSEnd<=s.RHSStart||
        !strings.HasPrefix(s.BodylessID,"go.func/v1:"+s.Package+"#"){return false}
    for _,sha:=range []string{s.GoSHA256,s.LHSSHA256,s.RHSSHA256,s.DeclarationSHA256,s.AssemblySHA256,s.ManualManifestSHA256}{
        if !typedIRManualCanonicalDigest(sha){return false}
    }
    return true
}
func typedIRManualArchivedStartupProfile(p *IRProgram)bool{
    if !typedIRManualProgramProfile(p)||p.Entry==0||len(p.TestRoots)!=0||
        p.archiveSource==nil||p.archiveSource.compatibility!=nil||p.archiveSource.graph==nil||
        p.archiveSource.graph.resourceForeign==nil||p.externalPlan!=nil||p.externalValueStartup!=nil||
        p.dependencyCapsuleInput!=nil||p.localSourceDisposition!=nil||p.manualResourcePlan!=nil||
        p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||p.privateInitializerPartition!=nil||
        p.ownedV7!=nil||p.selectedSourceDispositions!=nil||p.selectedSourceModules==nil||
        p.manualOrdinaryResources==nil||p.manualOrdinaryResources.program!=p{return false}
    r:=p.manualOrdinaryResources
    return r.manifest.Schema==typedIRManualArchivedStartupResourceSchema&&r.manifest.Startup.valid()&&
        p.archiveSource.graph.resourceForeign.compiler==p.Compiler
}
// Every existing v2 transaction continues to forbid a manual plan.
// V3 accepts exactly the actual bound explicit startup-only plan.
func typedIRManualArchivedResourcePlanAllowed(p *IRProgram)bool{
    if p==nil||p.manualOrdinaryResources==nil{return false}
    if p.manualOrdinaryResources.manifest.Schema==typedIRManualArchivedResourceSchema{return p.manualPlan==nil}
    m:=p.manualPlan
    return typedIRManualArchivedStartupProfile(p)&&m!=nil&&m.program==p&&m.bodylessOnly&&
        len(m.decls)==1&&len(m.initializers)==0&&len(m.omissions)==0&&m.validBodyless(m.decls[0])&&
        m.declaration(m.decls[0].origin)==m.decls[0]
}
type typedIRManualArchivedStartupSource struct{
    owner *Package
    initializer *types.Initializer
    variable *types.Var
    call *ast.CallExpr
    assembly typedIRArchivedResourceAsmFile
}
func typedIRManualArchivedStartupSourceFor(m *typedIRManualPlan,d *typedIRManualDecl)(*typedIRManualArchivedStartupSource,error){
    fail:=func()(*typedIRManualArchivedStartupSource,error){return nil,fmt.Errorf("unproved exact archived resource startup-only source call")}
    if m==nil||d==nil||m.program==nil||!typedIRManualArchivedStartupProfile(m.program)||!m.bodylessOnly||
        d.program!=m.program||d.pkg==nil||d.origin==nil||d.foreignBodyless==nil{return fail()}
    p:=m.program;r:=p.manualOrdinaryResources;spec:=r.manifest.Startup
    a:=p.archiveSource.graph.resourceForeign;row:=a.bodylessOrigins[d.origin]
    if row==nil||row!=d.foreignBodyless||row.id!=spec.BodylessID||row.declarationSHA256!=spec.DeclarationSHA256||
        d.pkg.Type.Path()!=spec.Package||typedIRManualDigest(m.manifest)!=spec.ManualManifestSHA256{return fail()}
    pid:=p.packageIDs[d.pkg.Type]
    if pid==0||int(pid)>=len(p.Packages){return fail()}
    pkg:=&p.Packages[pid];owner:=pkg.Source
    if owner!=d.pkg||owner.Info==nil||len(pkg.InitOrder)!=len(owner.Info.InitOrder)||spec.Ordinal>=len(pkg.InitOrder){return fail()}
    for j,init:=range pkg.InitOrder{if init!=owner.Info.InitOrder[j]{return fail()}}
    init:=pkg.InitOrder[spec.Ordinal]
    if init==nil||init.Rhs==nil||len(init.Lhs)!=1||init.Lhs[0]==nil{return fail()}
    v:=init.Lhs[0]
    if v.Name()!=spec.Variable||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope()||
        owner.Type.Scope().Lookup(v.Name())!=v||!types.Identical(v.Type(),types.Typ[types.Bool]){return fail()}
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=0||!types.Identical(owner.Info.TypeOf(call),types.Typ[types.Bool]){return fail()}
    name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||owner.Info.Uses[name]!=d.origin||!types.Identical(owner.Info.TypeOf(call.Fun),d.signature){return fail()}
    var lhs *ast.Ident
    for id,obj:=range owner.Info.Defs{
        if obj==v{if lhs!=nil{return fail()};lhs=id}
    }
    if lhs==nil{return fail()}
    ls,rs:=p.SpanNode(lhs),p.SpanNode(init.Rhs)
    if ls.File==0||ls.File!=rs.File||int(ls.File)>=len(p.Files)||ls.Start!=spec.LHSStart||ls.End!=spec.LHSEnd||
        rs.Start!=spec.RHSStart||rs.End!=spec.RHSEnd{return fail()}
    f:=p.Files[ls.File]
    if f.Package!=pid||f.Path!=spec.GoFile||typedIRManualDigest(f.Source)!=spec.GoSHA256||
        ls.Start<0||ls.End>len(f.Source)||rs.Start<0||rs.End>len(f.Source)||
        typedIRManualDigest(f.Source[ls.Start:ls.End])!=spec.LHSSHA256||
        typedIRManualDigest(f.Source[rs.Start:rs.End])!=spec.RHSSHA256{return fail()}
    // Exactly one actual selected source object use, in this original
    // root. A direct ordinary call, value, callback or foreign body use
    // cannot acquire the startup-only hand authority.
    count:=0
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return fail()}
        for id,obj:=range pkg.Source.Info.Uses{
            if obj==d.origin{
                if pkg.Source!=owner||id!=name{return nil,irUnsupported(p.SpanNode(id),"explicit archived resource startup bodyless call is used outside its original root")}
                count++
            }
        }
    }
    if count!=1{return fail()}
    var asm *typedIRArchivedResourceAsmFile
    for j:=range a.files{
        x:=&a.files[j]
        for _,symbol:=range x.Symbols{
            if symbol.Code=="T"&&symbol.Name==typedIRArchivedResourceObjectPrefix(spec.Package)+"."+d.origin.Name(){
                if asm!=nil||x.Package!=spec.Package||x.GoPath!=spec.AssemblyGoFile||x.GoSHA!=spec.AssemblySHA256{return fail()}
                asm=x
            }
        }
    }
    if asm==nil||!typedIRManualCanonicalDigest(asm.ObjectSHA){return fail()}
    return &typedIRManualArchivedStartupSource{owner:owner,initializer:init,variable:v,call:call,assembly:*asm},nil
}

type typedIRManualArchivedStartupReceipt struct{
    Source typedIRManualArchivedStartupSpec `json:"source"`
    Initializer IRSymbolID `json:"initializer_symbol"`
    InitInstance IRInstanceID `json:"initializer_instance"`
    CallTarget IRSymbolID `json:"manual_symbol"`
    CallInstance IRInstanceID `json:"manual_instance"`
    CallBlock IRBlockID `json:"call_block"`
    CallIndex int `json:"call_index"`
    StoreIndex int `json:"store_index"`
    Global IRSymbolID `json:"global_symbol"`
    Assembly typedIRArchivedResourceAsmFile `json:"assembly"`
    NativeLinked bool `json:"native_linked"`
}

func typedIRManualArchivedStartupIR(p *IRProgram,f *IRFunction,block IRBlockID,index int)(*typedIRManualArchivedStartupReceipt,error){
    fail:=func()(*typedIRManualArchivedStartupReceipt,error){return nil,fmt.Errorf("unproved exact archived resource startup-only call and generated global Store")}
    if !typedIRManualArchivedResourcePlanAllowed(p)||!typedIRManualArchivedStartupProfile(p)||f==nil||
        !f.InitOwner||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return fail()}
    m:=p.manualPlan;d:=m.decls[0];source,err:=typedIRManualArchivedStartupSourceFor(m,d);if err!=nil{return nil,err}
    pid:=p.packageIDs[source.owner.Type]
    if f.Package!=pid||p.Packages[pid].InitFunction!=f.Symbol||p.Function(f.Symbol)!=f{return fail()}
    i:=f.Blocks[block].Instrs[index]
    binding:=p.manualBodies[i.Symbol]
    if i.Op!=IRCall||binding==nil||binding.decl!=d||binding.function==nil||binding.function.Symbol!=i.Symbol||
        binding.function.Instance!=i.Instance||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||
        len(i.Inputs)!=0||len(i.Results)!=1||len(binding.results)!=1||i.Span!=p.SpanNode(source.call){return fail()}
    result:=i.Results[0];global:=p.symbolIDs[source.variable]
    if result==0||int(result)>=len(f.Values)||global==0||int(global)>=len(p.Symbols)||
        p.Symbols[global].Object!=source.variable||!p.Symbols[global].Global||p.Symbols[global].External||
        p.Symbols[global].Package!=pid||f.Values[result].Type!=binding.results[0]||
        p.Symbols[global].Type!=binding.results[0]{return fail()}
    store:=index+1
    if store>=len(f.Blocks[block].Instrs){return fail()}
    x:=f.Blocks[block].Instrs[store]
    if x.Op!=IRStore||x.Span!=p.SpanNode(source.initializer.Rhs)||len(x.Inputs)!=1||x.Inputs[0]!=result||
        len(x.Places)!=1||len(x.Results)!=0||!typedIRSelectedStockOnlyValueUse(f,result,block,store,false){return fail()}
    place:=x.Places[0]
    if place==0||int(place)>=len(f.Places){return fail()}
    row:=f.Places[place]
    if row.ID!=place||row.Kind!=IRPlaceSymbol||row.Symbol!=global||row.Parent!=0||row.Base!=0||row.Index!=0||
        len(row.Field)!=0||row.Type==0||int(row.Type)>=len(p.Types)||row.Type!=p.Symbols[global].Type||
        p.Symbols[global].ID!=global||p.Symbols[global].Kind!=IRSymbolVar||
        !types.Identical(p.Types[row.Type].Go,types.Typ[types.Bool]){return fail()}
    uses:=0
    for _,other:=range p.Functions{
        for _,b:=range other.Blocks[1:]{for j,x:=range b.Instrs{
            if x.Symbol!=i.Symbol||x.Op==IRManualInvoke{continue}
            if other!=f||b.ID!=block||j!=index||x.Op!=IRCall{return fail()}
            uses++
        }}
    }
    if uses!=1{return fail()}
    return &typedIRManualArchivedStartupReceipt{Source:*p.manualOrdinaryResources.manifest.Startup,
        Initializer:f.Symbol,InitInstance:f.Instance,CallTarget:i.Symbol,CallInstance:i.Instance,CallBlock:block,
        CallIndex:index,StoreIndex:store,Global:global,Assembly:source.assembly,NativeLinked:false},nil
}
