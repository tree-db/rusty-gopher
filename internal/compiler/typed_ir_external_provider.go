package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
    "reflect"
    "strconv"
    "strings"
)

// An explicitly selected, separately checked nonstandard dependency
// can prove a closed source package has no local initialization work,
// independently of any particular callable. This proof is source
// custody and actual direct import provenance, not a native function
// registration. It emits no fictitious startup code.
type typedIRExternalImportEdge struct {
    source *Package
    packageID IRPackageID
    file IRFileID
    spec *ast.ImportSpec
    name *types.PkgName
    span IRSpan
}
type typedIRExternalStartupProof struct {
    program *IRProgram
    owner *typedIRExternalSourceOwner
    work *typedIRExternalNoLocalInitReceipt
    edges []typedIRExternalImportEdge
}

func prepareTypedIRExternalStartup(p *IRProgram,plan *typedIRExternalPlan)(*typedIRExternalStartupProof,error){
    if p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.GoSizes==nil||
        p.Entry==0||len(p.TestRoots)!=0||p.IntBits!=64||p.StockProfile==nil||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||
        p.StockProfile.GoArch!="amd64"||p.StockProfile.GoFlags!=""||
        plan==nil||plan.owner==nil||plan.owner.Package==nil{
        return nil,fmt.Errorf("missing actual explicit external source initialization transaction")
    }
    owner:=plan.owner
    dep:=owner.Package.Type
    if dep==nil||p.packageIDs[dep]!=0||p.StockPaths[dep.Path()]||
        owner.Package.ImportPath!=dep.Path()||owner.Startup==nil||owner.Startup.owner!=owner||
        owner.Startup.pkg!=dep||owner.Package.Info==nil||len(owner.Package.Info.InitOrder)!=0||
        len(dep.Imports())!=0{
        return nil,fmt.Errorf("different complete external no-local-init package owner")
    }
    if err:=owner.revalidate(owner.Package.GoPackage,owner.compiled,p.Compiler.fs,p.GoSizes);err!=nil{return nil,err}
    // The explicit external package must remain distinct from every
    // actually generated package and the standard provider registry.
    for _,pkg:=range p.Compiler.pkgs{
        if pkg==nil||pkg.Type==dep||pkg.ImportPath==dep.Path(){return nil,fmt.Errorf("external source would enter local source registry")}
    }
    proof:=&typedIRExternalStartupProof{program:p,owner:owner,work:owner.Startup}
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

func(a *typedIRExternalStartupProof) same(b *typedIRExternalStartupProof)bool{
    if a==nil||b==nil||a.program!=b.program||a.owner!=b.owner||a.work!=b.work||len(a.edges)!=len(b.edges){return false}
    for j,e:=range a.edges{if e!=b.edges[j]{return false}}
    return true
}
func(s *typedIRExternalStartupProof) revalidate()error{
    if s==nil||s.owner==nil||s.work==nil{return fmt.Errorf("missing actual external startup proof")}
    now,err:=prepareTypedIRExternalStartup(s.program,s.owner.plan)
    if err!=nil{return err}
    if !s.same(now){return fmt.Errorf("different actual external source initialization proof")}
    return nil
}

// Only actual direct source imports covered by this exact closed
// package proof. Not a standard import, not an arbitrary transitive
// grant, and deliberately does not require a callable site to exist
// in this importing package. Final revalidation is mandatory.
func(s *typedIRExternalStartupProof) ownsImport(p *IRProgram,source,dep *types.Package)bool{
    if s==nil||p==nil||s.program!=p||source==nil||dep==nil||s.owner==nil||s.owner.Package==nil||
        s.owner.Package.Type!=dep||s.owner.Startup!=s.work||p.packageIDs[dep]!=0||p.StockPaths[dep.Path()]{return false}
    for _,edge:=range s.edges{
        if edge.source.Type==source&&p.SourcePackage(edge.packageID)==edge.source&&
            edge.name.Imported()==dep{return true}
    }
    return false
}

func(s *typedIRExternalStartupProof) ownsSite(site *typedIRCheckedExternalFunctionSite)bool{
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

type typedIRExternalStartupFileReceipt struct {
    GoFile string `json:"go_file"` // actual selected package-relative physical source name
    SHA256 string `json:"sha256"`
    Bytes int `json:"bytes"`
}
type typedIRExternalImportReceipt struct {
    GoPackage string `json:"go_package"`
    PackageID IRPackageID `json:"package_id"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Span IRSpan `json:"span"`
    Name string `json:"name"`
    Mode string `json:"mode"`
}
type typedIRExternalStartupReceipt struct {
    Schema string `json:"schema"`
    ModulePath string `json:"module_path"`
    Version string `json:"version"`
    ModuleSum string `json:"module_sum"`
    GoModSum string `json:"go_mod_sum"`
    GoModSHA256 string `json:"go_mod_sha256"`
    GoVersion string `json:"go_version"`
    PackagePath string `json:"package_path"`
    PackageName string `json:"package_name"`
    ExportSHA256 string `json:"export_sha256"`
    SelectedSources []typedIRExternalStartupFileReceipt `json:"selected_sources"`
    CompiledSources []string `json:"compiled_sources"`
    DirectDependencies []string `json:"direct_dependencies"`
    LocalInitRows int `json:"local_init_rows"`
    LocalExplicitInits int `json:"local_explicit_inits"`
    Imports []typedIRExternalImportReceipt `json:"actual_local_imports"`
    Role string `json:"role"`
}

// Independent dependency source/startup ledger, not a local body
// counterpart or emitted native effect. No absolute module-cache
// paths or fabricated physical original local-file IDs.
func(s *typedIRExternalStartupProof) receipt()(*typedIRExternalStartupReceipt,error){
    if err:=s.revalidate();err!=nil{return nil,err}
    o:=s.owner;spec:=o.plan.spec
    out:=&typedIRExternalStartupReceipt{Schema:"go2rust-external-source-startup/v1",
        ModulePath:spec.ModulePath,Version:spec.Version,ModuleSum:spec.ModuleSum,GoModSum:spec.GoModSum,
        GoModSHA256:spec.GoModSHA256,GoVersion:spec.GoVersion,PackagePath:spec.PackagePath,PackageName:spec.PackageName,
        ExportSHA256:o.exportSHA256,DirectDependencies:[]string{},Role:"source_checked_no_local_initialization"}
    for _,file:=range o.files{
        out.SelectedSources=append(out.SelectedSources,typedIRExternalStartupFileReceipt{file.name,file.digest,len(file.source)})
    }
    for _,name:=range o.compiled{out.CompiledSources=append(out.CompiledSources,filepath.Base(name))}
    for _,edge:=range s.edges{
        file:=s.program.Files[edge.file]
        mode:="qualified"
        if edge.spec.Name!=nil{switch edge.spec.Name.Name{case "_":mode="blank";case ".":mode="dot"}}
        out.Imports=append(out.Imports,typedIRExternalImportReceipt{edge.source.Type.Path(),edge.packageID,
            file.Path,typedIRManualDigest(file.Source),edge.span,edge.name.Name(),mode})
    }
    return out,nil
}

// First external bound operations may not materialize an external
// nominal/reference/dynamic type elsewhere in translated Go value
// storage. This is separate from selecting an owned structural call
// ABI and stops a source-check-only package from silently becoming a
// generated record/method/layout provider.
func typedIRExternalTypeExposes(t types.Type,dep *types.Package,seen map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if seen[t]{return false};seen[t]=true
    has:=func(t types.Type)bool{return typedIRExternalTypeExposes(t,dep,seen)}
    switch x:=t.(type){
    case *types.Named:
        if x.Obj().Pkg()==dep{return true}
        if args:=x.TypeArgs();args!=nil{for j:=0;j<args.Len();j++{if has(args.At(j)){return true}}}
        return has(x.Underlying())
    case *types.Pointer:return has(x.Elem())
    case *types.Slice:return has(x.Elem())
    case *types.Array:return has(x.Elem())
    case *types.Map:return has(x.Key())||has(x.Elem())
    case *types.Chan:return has(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{f:=x.Field(j);if f.Pkg()==dep||has(f.Type()){return true}}
    case *types.Tuple:
        if x==nil{return false}
        for j:=0;j<x.Len();j++{if has(x.At(j).Type()){return true}}
    case *types.Signature:
        if x.Recv()!=nil&&has(x.Recv().Type()){return true}
        if has(x.Params())||has(x.Results()){return true}
        for _,list:=range []*types.TypeParamList{x.TypeParams(),x.RecvTypeParams()}{
            if list!=nil{for j:=0;j<list.Len();j++{if has(list.At(j)){return true}}}
        }
    case *types.Interface:
        for j:=0;j<x.NumEmbeddeds();j++{if has(x.EmbeddedType(j)){return true}}
        for j:=0;j<x.NumExplicitMethods();j++{m:=x.ExplicitMethod(j);if m.Pkg()==dep||has(m.Type()){return true}}
    case *types.TypeParam:return has(x.Constraint())
    case *types.Union:
        for j:=0;j<x.Len();j++{if has(x.Term(j).Type()){return true}}
    }
    return false
}

type typedIRExternalCallBinding struct {
    decl *typedIRExternalFunctionDecl
    id int
    params,results []IRTypeID
    sites []*typedIRCheckedExternalFunctionSite
}
type typedIRExternalProvider struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    plan *typedIRExternalPlan
    startup *typedIRExternalStartupProof
    calls []*typedIRExternalCallBinding
    bySymbol map[IRSymbolID]*typedIRExternalCallBinding
    byCaller map[*IRFunction][]*typedIRCheckedExternalFunctionSite
}

// Pure preparation of actual direct selected call sites; source
// startup proof is independently retained, not derived from operation
// recognition. No shared registry insertion, loader admission,
// dependency action, generated output or operation grant yet.
func prepareTypedIRExternalProvider(p *IRProgram,b *typedIRInstanceBindings,plan *typedIRExternalPlan)(*typedIRExternalProvider,error){
    if p==nil||len(p.Types)==0||len(p.Symbols)==0||b==nil||b.Program!=p||b.Graph==nil||plan==nil||plan.owner==nil{
        return nil,fmt.Errorf("missing actual external source/call binding")
    }
    startup,err:=prepareTypedIRExternalStartup(p,plan);if err!=nil{return nil,err}
    dep:=plan.owner.Package.Type
    if b.Graph.packages[dep]!=nil{return nil,fmt.Errorf("external package has an ordinary generated source graph")}
    for _,row:=range p.Types[1:]{if typedIRExternalTypeExposes(row.Go,dep,map[types.Type]bool{}){
        return nil,fmt.Errorf("external nominal/reference type requires a separate actual value provider")
    }}
    out:=&typedIRExternalProvider{program:p,bindings:b,plan:plan,startup:startup,
        bySymbol:map[IRSymbolID]*typedIRExternalCallBinding{},byCaller:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{}}
    byDecl:=map[*typedIRExternalFunctionDecl]*typedIRExternalCallBinding{}
    for j,d:=range plan.owner.Functions{
        if d==nil||d.owner!=plan.owner||plan.owner.function(d.Origin)!=d{return nil,fmt.Errorf("different actual selected external function proof")}
        call:=&typedIRExternalCallBinding{decl:d,id:j+1}
        out.calls=append(out.calls,call);byDecl[d]=call
    }
    for j,sym:=range p.Symbols[1:]{
        if sym.Object==nil||sym.Object.Pkg()!=dep{continue}
        origin,_:=sym.Object.(*types.Func)
        if sym.ID!=IRSymbolID(j+1)||sym.Kind!=IRSymbolFunc||!sym.External||!sym.Global||
            sym.Package!=0||origin==nil||p.Function(sym.ID)!=nil{
            return nil,fmt.Errorf("external non-callable or generated symbol requires a separate provider")
        }
        d:=plan.owner.function(origin)
        if d==nil||byDecl[d]==nil||out.bySymbol[sym.ID]!=nil{return nil,fmt.Errorf("unselected actual external source function")}
        out.bySymbol[sym.ID]=byDecl[d]
    }
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual lowered function")}
        for _,place:=range f.Places[1:]{
            if out.bySymbol[place.Symbol]!=nil{return nil,fmt.Errorf("external function has an unsupported storage place")}
        }
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            call:=out.bySymbol[i.Symbol]
            if call==nil{continue}
            site,err:=typedIRCheckedExternalFunctionCall(b,f,block.ID,j,call.decl.Origin)
            if err!=nil{return nil,err}
            if !startup.ownsSite(site)||!types.Identical(site.signature,call.decl.Signature){
                return nil,irUnsupported(i.Span,"different actual selected external callable/import receipt")
            }
            if len(call.sites)==0{
                call.params=append([]IRTypeID(nil),site.params...)
                call.results=append([]IRTypeID(nil),site.results...)
            }else if !typedIRManualSameTypeIDs(call.params,site.params)||!typedIRManualSameTypeIDs(call.results,site.results){
                return nil,irUnsupported(i.Span,"different actual external manual ABI type slots")
            }
            call.sites=append(call.sites,site);out.byCaller[f]=append(out.byCaller[f],site)
        }}
    }
    for _,call:=range out.calls{
        if len(call.sites)==0{return nil,fmt.Errorf("omitted explicit external manual callable: %s",call.decl.Origin.Name())}
        symbol:=call.sites[0].symbol
        if out.bySymbol[symbol]!=call{return nil,fmt.Errorf("different external callable symbol receipt")}
        for _,site:=range call.sites{if site.symbol!=symbol{return nil,fmt.Errorf("one actual external function has multiple concrete symbols")}}
    }
    if len(out.bySymbol)!=len(out.calls){return nil,fmt.Errorf("different complete selected external symbol census")}
    return out,nil
}

func(p *typedIRExternalProvider) revalidate()error{
    if p==nil{return fmt.Errorf("missing actual external callable proof")}
    now,err:=prepareTypedIRExternalProvider(p.program,p.bindings,p.plan);if err!=nil{return err}
    if !p.startup.same(now.startup)||len(p.calls)!=len(now.calls)||len(p.bySymbol)!=len(now.bySymbol)||len(p.byCaller)!=len(now.byCaller){
        return fmt.Errorf("different actual complete external provider receipt")
    }
    for j,call:=range p.calls{
        checked:=now.calls[j]
        if call.decl!=checked.decl||call.id!=checked.id||!typedIRManualSameTypeIDs(call.params,checked.params)||
            !typedIRManualSameTypeIDs(call.results,checked.results)||len(call.sites)!=len(checked.sites){
            return fmt.Errorf("different actual selected external callable binding")
        }
        for k,site:=range call.sites{if !site.same(checked.sites[k]){return fmt.Errorf("different actual selected external callable site")}}
        symbol:=call.sites[0].symbol
        if p.bySymbol[symbol]!=call||now.bySymbol[symbol]!=checked{return fmt.Errorf("different actual selected external symbol")}
    }
    for f,sites:=range p.byCaller{
        checked:=now.byCaller[f];if len(sites)!=len(checked){return fmt.Errorf("different actual external caller site set")}
        for j,site:=range sites{if !site.same(checked[j]){return fmt.Errorf("different actual external caller receipt")}}
    }
    return nil
}

// Future shared emitter calls only this prepared explicit provider.
// Recheck the actual instruction in its actual caller/frame and
// existing ordinary typed call argument/result contract, then pass
// one Go-value copy of each already sampled input. The hand source
// receives the generated invocation-lifetime readonly view or the
// actual ordinary owned value and returns actual owned results.
func(p *typedIRExternalProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if p==nil{return "",false,nil}
    call:=p.bySymbol[i.Symbol]
    if call==nil{return "",false,nil}
    if e.p!=p.program||e.fn==nil||e.interfaces==nil||e.interfaces.program!=p.program{
        return "",true,irUnsupported(i.Span,"different actual external manual emitter owner")
    }
    var site *typedIRCheckedExternalFunctionSite
    for _,candidate:=range p.byCaller[e.fn]{if reflect.DeepEqual(candidate.instruction,typedIRMethodSiteCloneInstruction(i)){
        if site!=nil{return "",true,irUnsupported(i.Span,"ambiguous actual external manual call site")}
        site=candidate
    }}
    if site==nil||site.origin!=call.decl.Origin{return "",true,irUnsupported(i.Span,"unowned actual external manual call")}
    checked,err:=typedIRCheckedExternalFunctionCall(p.bindings,e.fn,site.block,site.index,call.decl.Origin)
    if err!=nil{return "",true,err}
    if !site.same(checked)||!p.startup.ownsSite(checked){return "",true,irUnsupported(i.Span,"different final external manual call/import identity")}
    args:=make([]string,len(i.Inputs))
    for j,id:=range i.Inputs{args[j]="("+e.value(id)+").clone()"}
    expr:=fmt.Sprintf("crate::manual_external_%d::call(%s)",call.id,strings.Join(args,", "))
    rendered,err:=e.callableAssign(i,expr)
    return rendered,true,err
}

type typedIRExternalCallSiteReceipt struct {
    GoPackage string `json:"go_package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Span IRSpan `json:"span"`
    Caller IRSymbolID `json:"caller_symbol"`
    CallerInstance IRInstanceID `json:"caller_instance"`
    CallerClosure IRClosureID `json:"caller_closure"`
    CallerRust string `json:"caller_rust"`
    CallerRustSymbol string `json:"caller_rust_symbol"`
    CallerFileID IRFileID `json:"caller_file_id"`
    RustStart int `json:"rust_start"`
    RustEnd int `json:"rust_end"`
    RustSHA256 string `json:"rust_sha256"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Discarded bool `json:"discarded"`
}
type typedIRExternalManualArtifact struct {
    Module string `json:"module"`
    GoPackage string `json:"go_package"`
    GoFile string `json:"go_file"` // selected external package-relative source; NOT original local generated file
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"source_start"`
    End int `json:"source_end"`
    Function string `json:"function"`
    GoSignature string `json:"go_signature"` // display only
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    ParamTypes []IRTypeID `json:"param_types"`
    ResultTypes []IRTypeID `json:"result_types"`
    Sites []typedIRExternalCallSiteReceipt `json:"call_sites"`
    WrapperPath string `json:"wrapper_path"`
    SourcePath string `json:"source_path"`
    InputRustFile string `json:"input_rust_file"`
    RustSHA256 string `json:"rust_sha256"`
    WrapperSHA256 string `json:"wrapper_sha256"`
    Modes []typedIRManualArgMode `json:"argument_modes"`
    Role string `json:"role"`
    NeedsReadOnlyBytes bool `json:"readonly_bytes"`
    Wrapper,Source []byte `json:"-"`
}
type typedIRExternalArtifactPacket struct {
    Startup *typedIRExternalStartupReceipt `json:"startup"`
    Functions []*typedIRExternalManualArtifact `json:"manual_external_functions"`
    // The future common asset writer owns the ONE existing
    // go_manual_readonly module/runtime if any local/external adapter
    // needs it. No duplicate runtime embed/namespace here.
    NeedsReadOnlyBytes bool `json:"readonly_runtime_needed"`
}

func(p *typedIRExternalProvider) artifact(e irRustEmitter,call *typedIRExternalCallBinding)(*typedIRExternalManualArtifact,error){
    if p==nil||e.p!=p.program||e.interfaces==nil||e.interfaces.program!=p.program||call==nil||call.decl==nil||
        call.decl.owner!=p.plan.owner||len(call.sites)==0||call.id<=0||call.id>len(p.calls)||p.calls[call.id-1]!=call{
        return nil,fmt.Errorf("different actual external manual artifact owner")
    }
    d:=call.decl
    spec:=d.input.spec
    if len(call.params)!=len(spec.Args)||len(call.results)==0{
        return nil,fmt.Errorf("different external manual ABI slot census")
    }
    module:=fmt.Sprintf("manual_external_%d",call.id)
    sourceName:=module+"_source.rs"
    var body strings.Builder
    fmt.Fprintf(&body,"// Explicit manually owned external callable; generated ABI only.\n#[forbid(unsafe_code)]\n#[path = %s]\nmod source;\n",quote(sourceName))
    var args,formals,sourceFormals,results []string
    readonly:=false
    for j,id:=range call.params{
        rt,err:=e.rustType(id);if err!=nil{return nil,err}
        name,arg:=fmt.Sprintf("Arg%d",j),fmt.Sprintf("a%d",j)
        formals=append(formals,arg+": "+rt)
        if spec.Args[j]==typedIRManualVisibleBytesArg{
            if rt!="crate::go_memory::Slice<u8>"{return nil,fmt.Errorf("different actual external readonly byte view carrier")}
            readonly=true
            fmt.Fprintf(&body,"pub(crate) type %s<'a> = crate::go_manual_readonly::ReadOnlyBytes<'a>;\n",name)
            sourceFormals=append(sourceFormals,name+"<'a>")
            args=append(args,"crate::go_manual_readonly::ReadOnlyBytes::from_slice(&"+arg+")")
        }else{
            fmt.Fprintf(&body,"pub(crate) type %s = %s;\n",name,rt)
            sourceFormals=append(sourceFormals,name)
            args=append(args,arg)
        }
    }
    for j,id:=range call.results{
        rt,err:=e.rustType(id);if err!=nil{return nil,err}
        name:=fmt.Sprintf("Result%d",j)
        fmt.Fprintf(&body,"pub(crate) type %s = %s;\n",name,rt)
        results=append(results,name)
    }
    quantifier:="";if readonly{quantifier="for<'a> "}
    result:=irResultType(results)
    fmt.Fprintf(&body,"const IMPLEMENTATION: %sfn(%s) -> %s = source::invoke;\n",quantifier,strings.Join(sourceFormals,", "),result)
    fmt.Fprintf(&body,"pub(crate) fn call(%s) -> %s {\n    IMPLEMENTATION(%s)\n}\n",strings.Join(formals,", "),result,strings.Join(args,", "))
    wrapper:=[]byte(body.String())
    fs:=d.owner.fset.File(d.Decl.Pos())
    if fs==nil||fs.Name()!=d.file.physical||d.owner.fset.File(d.Decl.End())!=fs{
        return nil,fmt.Errorf("missing actual external source declaration span")
    }
    start,end:=fs.Offset(d.Decl.Pos()),fs.Offset(d.Decl.End())
    if start<0||end<=start||end>len(d.file.source){return nil,fmt.Errorf("different actual external source declaration span")}
    first:=call.sites[0]
    artifact:=&typedIRExternalManualArtifact{Module:module,GoPackage:d.Origin.Pkg().Path(),GoFile:d.file.name,
        GoSHA256:d.file.digest,Start:start,End:end,Function:d.Origin.Name(),
        GoSignature:types.TypeString(d.Signature,func(pkg *types.Package)string{if pkg==nil{return ""};return pkg.Path()}),
        Instance:first.instance.ID,Symbol:first.symbol,
        ParamTypes:append([]IRTypeID{},call.params...),ResultTypes:append([]IRTypeID{},call.results...),
        WrapperPath:"src/"+module+".rs",SourcePath:"src/"+sourceName,InputRustFile:spec.RustFile,
        RustSHA256:spec.RustSHA256,WrapperSHA256:typedIRManualDigest(wrapper),Modes:append([]typedIRManualArgMode{},spec.Args...),
        Role:"manual_external",NeedsReadOnlyBytes:readonly,Wrapper:wrapper,Source:append([]byte(nil),d.input.raw...)}
    for _,site:=range call.sites{
        f:=site.caller
        if f.File==0||int(f.File)>=len(e.p.Files)||site.instruction.Span.File==0||
            int(site.instruction.Span.File)>=len(e.p.Files)||site.instance.ID!=artifact.Instance||site.symbol!=artifact.Symbol{
            return nil,fmt.Errorf("different actual external call physical owner")
        }
        file:=e.p.Files[site.instruction.Span.File]
        ownerFile:=e.p.Files[f.File]
        artifact.Sites=append(artifact.Sites,typedIRExternalCallSiteReceipt{
            GoPackage:site.source.Type.Path(),GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),
            Span:site.instruction.Span,Caller:f.Symbol,CallerInstance:f.Instance,CallerClosure:f.Closure,
            CallerRust:"src/go/"+strings.TrimSuffix(ownerFile.Path,".go")+".rs",Block:site.block,Instruction:site.index,
            Discarded:len(site.instruction.Results)==0,
        })
    }
    return artifact,nil
}

// Final exact source/startup and callable revalidation before the
// future common writer publishes actual assets and root module list.
// External code is explicitly hand-owned, not a generated declaration
// or source-file counterpart. Distinct custody/role/actual linked
// evidence remains necessary in that writer and ordinary runner.
func(p *typedIRExternalProvider) artifacts(e irRustEmitter)(*typedIRExternalArtifactPacket,error){
    if err:=p.revalidate();err!=nil{return nil,err}
    startup,err:=p.startup.receipt();if err!=nil{return nil,err}
    out:=&typedIRExternalArtifactPacket{Startup:startup}
    for _,call:=range p.calls{
        artifact,err:=p.artifact(e,call);if err!=nil{return nil,err}
        out.Functions=append(out.Functions,artifact)
        out.NeedsReadOnlyBytes=out.NeedsReadOnlyBytes||artifact.NeedsReadOnlyBytes
    }
    return out,nil
}
