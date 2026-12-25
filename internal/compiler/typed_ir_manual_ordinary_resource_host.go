package compiler

// Distinct ordinary hand-only host boundary: checked original host import
// uses may occur only in the selected opaque type or replaced original body.
// Trusted user Rust is not a sandbox and this is not general host startup,
// failure, concurrency, or source-provider equivalence.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
    "strconv"
)

type typedIRManualOrdinaryHostImport struct{
    source *typedIRManualLocalResourceSource
    dependency *types.Package
    spec typedIRManualOrdinaryHostImportSpec
    span IRSpan
    uses []IRSpan
}
type typedIRManualOrdinaryHostRoot struct{
    owner *typedIRManualLocalResourceSource
    spec typedIRManualOrdinaryErrorRootSpec
    root *typedIRImmutableTextErrorGlobalRoot
    errorMethod typedIRMethodID
}
type typedIRManualOrdinaryHostStartup struct{
    site *typedIRCheckedExternalFunctionSite
    init typedIRSelectedTextErrorInitStore
}
type typedIRManualOrdinaryHostProof struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    input *typedIRManualOrdinaryResourceInput
    imports []typedIRManualOrdinaryHostImport
    roots []typedIRManualOrdinaryHostRoot
    memberRoots map[*typedIRManualLocalResourceMember][]*typedIRManualOrdinaryHostRoot
    startup []typedIRManualOrdinaryHostStartup
    stockStartup *typedIRManualOrdinaryIterStartup
    startupBodyless *typedIRManualArchivedStartupReceipt
}
func typedIRManualOrdinaryOriginalRegion(source *typedIRManualLocalResourceSource,node ast.Node)bool{
    if source==nil||node==nil{return false}
    within:=func(owner ast.Node)bool{return owner!=nil&&owner.Pos()<=node.Pos()&&node.End()<=owner.End()}
    if within(source.typeSpec){return true}
    for _,group:=range []map[*types.Func]*typedIRManualLocalResourceMember{source.members,source.ownedBodies}{
        for _,m:=range group{if m!=nil&&m.Decl!=nil&&within(m.Decl.Body){return true}}
    }
    return false
}
func(h *typedIRManualOrdinaryHostProof) importFor(source *typedIRManualLocalResourceSource,
    row typedIRManualOrdinaryHostImportSpec)(typedIRManualOrdinaryHostImport,error){
    fail:=func()(typedIRManualOrdinaryHostImport,error){return typedIRManualOrdinaryHostImport{},fmt.Errorf("unproved exact ordinary hand-only host import: %s",row.ImportPath)}
    p,q,b:=h.program,h.planner,h.bindings
    owner:=source.owner
    var imp *types.PkgName
    var imported *types.Package
    var span IRSpan
    count:=0
    for _,a:=range owner.Files{
        file:=p.Files[p.fileIDs[a]]
        if file.Path!=row.GoFile||typedIRManualDigest(file.Source)!=row.GoSHA256{continue}
        for _,spec:=range a.Imports{
            path,err:=strconv.Unquote(spec.Path.Value)
            if err!=nil||path!=row.ImportPath{continue}
            if spec.Name!=nil{
                imp,_=owner.Info.Defs[spec.Name].(*types.PkgName)
                if spec.Name.Name=="."||spec.Name.Name=="_"{return fail()}
            }else{imp,_=owner.Info.Implicits[spec].(*types.PkgName)}
            if imp==nil||imp.Pkg()!=owner.Type||imp.Imported()==nil{return fail()}
            imported=imp.Imported();span=p.SpanNode(spec)
            if span.File!=file.ID||span.Start<0||span.End<=span.Start||span.End>len(file.Source)||
                typedIRManualDigest(file.Source[span.Start:span.End])!=row.ImportSHA256{return fail()}
            count++
        }
    }
    if count!=1||imported==nil||imported.Path()!=row.ImportPath||imported==types.Unsafe||
        !imported.Complete()||!p.StockPaths[row.ImportPath]||p.packageIDs[imported]!=0||
        q.standardUses[owner.Type][imported]{return fail()}
    canonical,err:=q.actualStockPackage(row.ImportPath);if err!=nil{return typedIRManualOrdinaryHostImport{},err}
    if canonical!=imported{return fail()}
    meta,ok:=p.StockProfile.packages[row.ImportPath]
    if !ok||!meta.Goroot||!meta.Standard||meta.ImportPath!=row.ImportPath||meta.ForTest!=""||meta.Export==""{return fail()}
    out:=typedIRManualOrdinaryHostImport{source:source,dependency:imported,spec:row,span:span}
    seen:=map[*ast.Ident]bool{}
    for _,a:=range owner.Files{
        for _,spec:=range a.Imports{
            path,err:=strconv.Unquote(spec.Path.Value)
            if err==nil&&path==row.ImportPath&&p.SpanNode(spec)!=span{return fail()}
        }
        invalid:=false
        ast.Inspect(a,func(n ast.Node)bool{
            if invalid{return false}
            id,ok:=n.(*ast.Ident);if !ok{return true}
            name,ok:=owner.Info.Uses[id].(*types.PkgName)
            if !ok||name.Imported()!=imported{return true}
            private:=h.input.ownedTypes[source]
            if name!=imp||seen[id]||(!typedIRManualOrdinaryOriginalRegion(source,id)&&(private==nil||!private.containsNode(id))){invalid=true;return false}
            seen[id]=true;out.uses=append(out.uses,p.SpanNode(id));return true
        })
        if invalid{return fail()}
    }
    for id,obj:=range owner.Info.Uses{
        if name,ok:=obj.(*types.PkgName);ok&&name.Imported()==imported&&!seen[id]{return fail()}
    }
    if len(out.uses)==0{return fail()}
    for _,instance:=range b.Graph.instances{
        if instance!=nil&&instance.Origin!=nil&&instance.Origin.Pkg()==imported{return fail()}
    }
    for _,sym:=range p.Symbols[1:]{if sym.Object!=nil&&sym.Object.Pkg()==imported{return fail()}}
    for _,ty:=range p.Types[1:]{
        if ty.Go==nil{continue}
        if named,ok:=types.Unalias(ty.Go).(*types.Named);ok&&named.Obj()!=nil&&named.Obj().Pkg()==imported{return fail()}
    }
    for _,dynamic:=range q.dynamic{
        if dynamic==nil||dynamic.Go==nil{continue}
        t:=types.Unalias(dynamic.Go)
        if ptr,ok:=t.(*types.Pointer);ok{t=types.Unalias(ptr.Elem())}
        if name,ok:=t.(*types.Named);ok&&name.Obj().Pkg()==imported{return fail()}
    }
    return out,nil
}
func(h *typedIRManualOrdinaryHostProof) startupCensus()error{
    p,q,b:=h.program,h.planner,h.bindings
    if p.externalValueStartup!=nil{return fmt.Errorf("unproved additional ordinary resource external value startup action")}
    stock,err:=prepareTypedIRManualOrdinaryIterStartup(p,b,q,h.input);if err!=nil{return err}
    h.stockStartup=stock
    pkg,err:=q.actualStockPackage("errors");if err!=nil{return err}
    var ctor *types.Func
    if pkg!=nil{ctor,_=pkg.Scope().Lookup("New").(*types.Func)}
    seen:=map[IRSymbolID]bool{}
    for _,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages){return fmt.Errorf("different ordinary resource startup owner")}
        owner:=&p.Packages[id]
        if len(owner.InitFuncs)!=0{return fmt.Errorf("unproved explicit ordinary resource init callback")}
        if owner.InitFunction==0{continue}
        fn:=p.Function(owner.InitFunction)
        if fn==nil||!fn.InitOwner||fn.Package!=id{return fmt.Errorf("missing actual ordinary resource InitOrder body")}
        for _,block:=range fn.Blocks[1:]{for n,i:=range block.Instrs{
            switch i.Op{
            case IRConst,IRLoad,IRStore,IRZero,IRDeclare,IRConvert,IRTuple,IRExtract:
            case IRCall:
                if typedIRManualArchivedStartupProfile(p)&&p.manualBodies[i.Symbol]!=nil{
                    if h.startupBodyless!=nil{return fmt.Errorf("duplicate explicit archived resource startup call")}
                    action,err:=typedIRManualArchivedStartupIR(p,fn,block.ID,n);if err!=nil{return err}
                    h.startupBodyless=action;continue
                }
                if ctor==nil||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=ctor||
                    !q.ownsStandardImport(owner.Source.Type,pkg){return fmt.Errorf("unproved actual ordinary resource startup operation")}
                site,err:=typedIRCheckedDirectDependencyFunctionCall(b,fn,block.ID,n,ctor);if err!=nil{return err}
                init,err:=typedIRSelectedTextErrorInit(site);if err!=nil{return err}
                if init==nil||seen[init.symbol]{return fmt.Errorf("different actual ordinary resource startup Store")}
                seen[init.symbol]=true;h.startup=append(h.startup,typedIRManualOrdinaryHostStartup{site,*init})
            default:return fmt.Errorf("unproved actual ordinary resource startup instruction")
            }
        }}
    }
    if typedIRManualArchivedStartupProfile(p)!=(h.startupBodyless!=nil){return fmt.Errorf("missing exact explicit archived resource startup call")}
    return nil
}
func(h *typedIRManualOrdinaryHostProof) rootFor(source *typedIRManualLocalResourceSource,
    row typedIRManualOrdinaryErrorRootSpec)(typedIRManualOrdinaryHostRoot,error){
    fail:=func()(typedIRManualOrdinaryHostRoot,error){return typedIRManualOrdinaryHostRoot{},fmt.Errorf("unproved actual generated canonical resource error root: %s",row.Role)}
    p,q,b:=h.program,h.planner,h.bindings;owner:=source.owner
    v,_:=owner.Type.Scope().Lookup(row.Variable).(*types.Var)
    if v==nil||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope()||!types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return fail()}
    sym:=p.symbolIDs[v];pid:=p.packageIDs[owner.Type]
    if sym==0||int(sym)>=len(p.Symbols)||pid==0||int(pid)>=len(p.Packages)||p.Symbols[sym].Object!=v||
        !p.Symbols[sym].Global||p.Symbols[sym].External||p.Symbols[sym].Package!=pid||
        !typedIRImmutableTextErrorType(p,p.Symbols[sym].Type){return fail()}
    pkg:=&p.Packages[pid]
    if pkg.Source!=owner||len(pkg.InitOrder)!=len(owner.Info.InitOrder){return fail()}
    var init *types.Initializer
    for j,x:=range pkg.InitOrder{
        if x==nil||x!=owner.Info.InitOrder[j]||x.Rhs==nil{return fail()}
        for _,lhs:=range x.Lhs{if lhs==v{if init!=nil||len(x.Lhs)!=1{return fail()};init=x}}
    }
    if init==nil{return fail()}
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||len(call.Args)!=1{return fail()}
    value:=owner.Info.Types[call.Args[0]]
    if value.Value==nil||value.Value.Kind()!=constant.String{return fail()}
    var obj types.Object
    switch name:=ast.Unparen(call.Fun).(type){
    case *ast.Ident:obj=owner.Info.Uses[name]
    case *ast.SelectorExpr:if owner.Info.Selections[name]==nil{obj=owner.Info.Uses[name.Sel]}
    }
    errorsPkg,err:=q.actualStockPackage("errors");if err!=nil{return typedIRManualOrdinaryHostRoot{},err}
    if errorsPkg==nil||!q.ownsStandardImport(owner.Type,errorsPkg){return fail()}
    ctor,_:=errorsPkg.Scope().Lookup("New").(*types.Func)
    if ctor==nil{return fail()}
    sig,_:=ctor.Type().(*types.Signature)
    if obj!=ctor||ctor.Origin()!=ctor||ctor.Pkg()!=errorsPkg||ctor.Parent()!=errorsPkg.Scope()||
        !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Universe.Lookup("error").Type()}){return fail()}
    key,err:=typedIRManualExistingErrorMethod(q);if err!=nil{return typedIRManualOrdinaryHostRoot{},err}
    var rootSite *typedIRCheckedExternalFunctionSite
    var rootInit *typedIRSelectedTextErrorInitStore
    for j:=range h.startup{
        x:=&h.startup[j]
        if x.init.variable!=v{continue}
        if rootSite!=nil||x.init.initializer!=init||x.init.symbol!=sym||x.site.expression!=call||
            x.site.origin!=ctor||x.site.source!=owner{return fail()}
        rootSite,rootInit=x.site,&x.init
    }
    if rootSite==nil||rootInit==nil{return fail()}
    root:=&typedIRImmutableTextErrorGlobalRoot{program:p,bindings:b,planner:q,source:owner,variable:v,symbol:sym,
        constructor:ctor,site:rootSite,init:*rootInit}
    refs,err:=root.sourceCensus();if err!=nil{return typedIRManualOrdinaryHostRoot{},err}
    if err=root.irCensusWithLoadRequirement(refs,false);err!=nil{return typedIRManualOrdinaryHostRoot{},err}
    if err=root.startupCensus();err!=nil{return typedIRManualOrdinaryHostRoot{},err}
    if len(root.manualStartup)!=0||root.declaration==nil||root.declarationFile==0{return fail()}
    for _,startup:=range root.externalStartup{
        if startup==nil||startup.origin!=ctor||startup.source==nil||!q.ownsStandardImport(startup.source.Type,errorsPkg){return fail()}
        if x,e:=typedIRSelectedTextErrorInit(startup);e!=nil||x==nil{return fail()}
    }
    file:=p.Files[root.declarationFile]
    ds,rs:=p.SpanNode(root.declaration),p.SpanNode(init.Rhs)
    if file.Path!=row.GoFile||typedIRManualDigest(file.Source)!=row.GoSHA256||
        ds.File!=file.ID||rs.File!=file.ID||ds.Start<0||ds.End>len(file.Source)||ds.End<=ds.Start||
        rs.Start<0||rs.End>len(file.Source)||rs.End<=rs.Start||
        typedIRManualDigest(file.Source[ds.Start:ds.End])!=row.DeclarationSHA256||
        typedIRManualDigest(file.Source[rs.Start:rs.End])!=row.RHSSHA256{return fail()}
    return typedIRManualOrdinaryHostRoot{owner:source,spec:row,root:root,errorMethod:key},nil
}
func prepareTypedIRManualOrdinaryHostProof(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
    input *typedIRManualOrdinaryResourceInput)(*typedIRManualOrdinaryHostProof,error){
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||q==nil||q.program!=p||q.familyBindings!=b||
        q.inventoryPending||q.stock==nil||!q.stock.matches(p,q)||p.StockProfile==nil||
        input==nil||p.manualOrdinaryResources!=input||input.program!=p||input.use==nil||p.dependencyCapsuleInput!=nil{
        return nil,fmt.Errorf("missing actual final ordinary local resource host boundary")
    }
    h:=&typedIRManualOrdinaryHostProof{program:p,bindings:b,planner:q,input:input,
        memberRoots:map[*typedIRManualLocalResourceMember][]*typedIRManualOrdinaryHostRoot{}}
    if err:=h.startupCensus();err!=nil{return nil,err}
    for _,s:=range input.sources{
        if !input.containsSource(s){return nil,fmt.Errorf("different actual ordinary local resource source")}
        row:=input.rows[s.owner]
        for _,spec:=range row.HostImports{
            witness,err:=h.importFor(s,spec);if err!=nil{return nil,err};h.imports=append(h.imports,witness)
        }
        for _,spec:=range row.ErrorRoots{
            witness,err:=h.rootFor(s,spec);if err!=nil{return nil,err};h.roots=append(h.roots,witness)
        }
    }
    for _,s:=range input.sources{
        if s.readonly==nil{continue}
        roots:=map[*types.Var]*typedIRManualOrdinaryHostRoot{}
        for j:=range h.roots{
            r:=&h.roots[j]
            if r.owner==s{if roots[r.root.variable]!=nil{return nil,fmt.Errorf("duplicate ordinary source error identity")};roots[r.root.variable]=r}
        }
        used:=map[*types.Var]bool{}
        for _,group:=range []struct{member *typedIRManualLocalResourceMember;failures []typedIRManualLocalReadonlyFailure}{
            {s.readonly.Construct,s.readonly.ConstructFailures},{s.readonly.Read,s.readonly.ViewFailures},
        }{
            out:=map[*typedIRManualOrdinaryHostRoot]bool{}
            for _,failure:=range group.failures{
                if failure.Root==nil{
                    if failure.Local==nil||group.member!=s.readonly.Construct{return nil,fmt.Errorf("unsupported ordinary resource error source")}
                    continue // actual guarded LOCAL host error, explicitly unsupported
                }
                root:=roots[failure.Root]
                if root==nil||failure.Return==nil||failure.Name==nil{return nil,fmt.Errorf("missing actual operation-specific canonical error root")}
                used[failure.Root]=true;out[root]=true
            }
            for _,spec:=range input.rows[s.owner].ErrorRoots{
                variable,_:=s.owner.Type.Scope().Lookup(spec.Variable).(*types.Var)
                root:=roots[variable];if out[root]{h.memberRoots[group.member]=append(h.memberRoots[group.member],root)}
            }
            if len(h.memberRoots[group.member])==0{return nil,fmt.Errorf("missing exact operation error root roster")}
        }
        if len(used)!=len(roots){return nil,fmt.Errorf("unused ordinary local source error root")}
    }
    return h,nil
}
func(h *typedIRManualOrdinaryHostProof) owns(source,dependency *types.Package)bool{
    if h==nil||source==nil||dependency==nil{return false}
    n:=0
    for _,row:=range h.imports{if row.source.owner.Type==source&&row.dependency==dependency{n++}}
    return n==1
}
func(h *typedIRManualOrdinaryHostProof) receipt()any{
    imports,roots,startup:=[]any{},[]any{},[]any{}
    for _,r:=range h.imports{imports=append(imports,map[string]any{"owner":h.input.rows[r.source.owner].ID,"source":r.spec,
        "go_span":r.span,"use_spans":r.uses,"contract":"explicit_hand_only_no_generated_host_observer_no_general_startup_parity"})}
    for _,r:=range h.roots{
        x:=r.root;roles:=[]string{}
        for _,spec:=range r.owner.spec.Operations{for _,root:=range h.memberRoots[r.owner.byRole[spec.Role]]{if root.root.variable==x.variable{roles=append(roles,spec.Role)}}}
        roots=append(roots,map[string]any{"owner":h.input.rows[r.owner.owner].ID,"source":r.spec,"symbol":x.symbol,
            "constructor_symbol":x.site.symbol,"initializer_function":x.site.caller.Symbol,"initializer_instance":x.site.caller.Instance,
            "initializer_block":x.init.block,"initializer_store_index":x.init.storeIndex,
            "initializer_rhs_span":h.program.SpanNode(x.init.initializer.Rhs),"error_method":r.errorMethod,"operation_roles":roles})
    }
    for _,r:=range h.startup{startup=append(startup,map[string]any{"variable":r.init.variable.Name(),"package":r.site.source.ImportPath,
        "symbol":r.init.symbol,"constructor_symbol":r.site.symbol,"initializer_function":r.site.caller.Symbol,
        "initializer_instance":r.site.caller.Instance,"initializer_block":r.init.block,"initializer_call_index":r.site.index,
        "initializer_store_index":r.init.storeIndex,"initializer_rhs_span":h.program.SpanNode(r.init.initializer.Rhs)})}
    stockStartup:=[]any{}
    if h.stockStartup!=nil{stockStartup=append(stockStartup,h.stockStartup.receipt())}
    receipt:=map[string]any{"schema":"go2rust-ordinary-local-resource-host/v1","host_imports":imports,"error_roots":roots,
        "ordinary_error_initializers":startup,"stock_startup":stockStartup,"host_fault_policy":"explicit_unsupported_no_close_errno_parity"}
    if h.startupBodyless!=nil{receipt["explicit_archived_bodyless_startup"]=h.startupBodyless}
    return receipt
}
func(h *typedIRManualOrdinaryHostProof) revalidate()error{
    if h==nil||h.input==nil||h.input.host!=h{return fmt.Errorf("different actual retained ordinary local host proof")}
    now,err:=prepareTypedIRManualOrdinaryHostProof(h.program,h.bindings,h.planner,h.input)
    if err!=nil{return err}
    if !reflect.DeepEqual(h.receipt(),now.receipt()){return fmt.Errorf("changed actual ordinary host and error-root scope")}
    return nil
}
