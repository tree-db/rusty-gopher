package compiler

// This nullable-free, stable-root receipt is for an explicitly selected
// external CRC dependency which shares the actual stock Table roots.
// B/F authenticate the selected original external source and independent
// export/archive/importer ownership. D owns its actual source effects,
// portable checksum implementation and source-only stock root actions.
// This receipt connects them to ONE actual final retained local graph;
// it grants no import, startup, operation or arbitrary pointer output,
// and does not relax the older standalone whole-source stock CRC fence.

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
    "strconv"
)

type typedIRSelectedCRC32LocalRootRole uint8
const (
    typedIRSelectedCRC32IEEE typedIRSelectedCRC32LocalRootRole = iota+1
    typedIRSelectedCRC32Castagnoli
)

type typedIRSelectedCRC32LocalRoot struct {
    source *Package
    initializer *types.Initializer
    ordinal int
    variable *types.Var
    symbol IRSymbolID
    place IRPlaceID
    site *typedIRCheckedExternalFunctionSite
    storeIndex int
    polynomial uint32
    role typedIRSelectedCRC32LocalRootRole
    constant *types.Const
    constantProducer typedIRStaticCallablePosition
}
type typedIRSelectedCRC32ExternalCall struct {
    site *typedIRCheckedExternalFunctionSite
    root *typedIRSelectedCRC32LocalRoot
    readonly *typedIRReadOnlyFixedArrayArg // nil ONLY for the verified root initializer
    sourceImport *ast.ImportSpec
}
type typedIRSelectedCRC32ConstUse struct {
    source *Package
    expression ast.Expr
    object *types.Const
    sourceImport *ast.ImportSpec
    span IRSpan
}
type typedIRSelectedCRC32ExternalCalls struct {
    bindings *typedIRInstanceBindings
    source *Package
    independent *types.Package
    roots *typedIRCRC32RootEffects
    alias *typedIRReadOnlyArrayAliasCorroboration
    makeTable,checksum,update *types.Func
    ieee,castagnoli *types.Const
    // The supported owner/type correspondence is actual, not a new ABI
    // based on a matching Rust carrier or dependency path.
    functions []*typedIRReadOnlyArrayAliasFunction
    localRoots []*typedIRSelectedCRC32LocalRoot
    sites []typedIRSelectedCRC32ExternalCall
    constants []typedIRSelectedCRC32ConstUse
}

func typedIRSelectedCRC32LocalImport(p *IRProgram,source *Package,dep *types.Package,expr ast.Expr)(*ast.ImportSpec,error){
    fail:=func()(*ast.ImportSpec,error){return nil,fmt.Errorf("missing actual selected CRC physical source import")}
    if p==nil||source==nil||source.Type==nil||source.Info==nil||dep==nil||expr==nil{return fail()}
    fid:=p.SpanNode(expr).File
    if fid==0||int(fid)>=len(p.Files){return fail()}
    file:=p.Files[fid]
    if file.ID!=fid||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=fid||
        p.SourcePackage(file.Package)!=source{return fail()}
    var qualifier *types.PkgName
    dot:=false
    switch x:=ast.Unparen(expr).(type){
    case *ast.Ident:dot=true
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(x.X).(*ast.Ident)
        if id==nil||source.Info.Selections[x]!=nil{return fail()}
        qualifier,_=source.Info.Uses[id].(*types.PkgName)
        if qualifier==nil||qualifier.Imported()!=dep||qualifier.Pkg()!=source.Type{return fail()}
    default:return fail()
    }
    count:=0
    for _,actual:=range source.Type.Imports(){if actual==dep{count++}}
    if count!=1{return fail()}
    var found *ast.ImportSpec
    for _,spec:=range file.AST.Imports{
        actual:=source.Info.PkgNameOf(spec)
        if actual==nil||actual.Imported()!=dep{continue}
        if actual.Pkg()!=source.Type||spec.Path==nil{return fail()}
        path,err:=strconv.Unquote(spec.Path.Value)
        if err!=nil||path!=dep.Path(){return fail()}
        if (!dot&&actual!=qualifier)||(dot&&actual.Name()!="."){continue}
        if found!=nil||p.SpanNode(spec).File!=fid{return fail()}
        found=spec
    }
    if found==nil{return fail()}
    return found,nil
}

func typedIRSelectedCRC32ExternalConst(source *Package,independent,stock,otherStock *types.Package,
    name string,value uint64)(*types.Const,error){
    fail:=func()(*types.Const,error){return nil,fmt.Errorf("different actual selected CRC constant correspondence")}
    if source==nil||source.Type==nil||source.Info==nil||independent==nil||stock==nil||otherStock==nil{return fail()}
    a,err:=typedIRCRC32Constant(source.Type,name,value);if err!=nil{return nil,err}
    z,err:=typedIRCRC32Constant(independent,name,value);if err!=nil{return nil,err}
    canonical,err:=typedIRCRC32Constant(stock,name,value);if err!=nil{return nil,err}
    other,err:=typedIRCRC32Constant(otherStock,name,value);if err!=nil{return nil,err}
    if a==z||!a.Exported()||!z.Exported()||a.Parent()!=source.Type.Scope()||
        z.Parent()!=independent.Scope()||canonical.Parent()!=stock.Scope()||other.Parent()!=otherStock.Scope()||
        !types.Identical(a.Type(),z.Type())||!types.Identical(a.Type(),canonical.Type())||
        !types.Identical(a.Type(),other.Type()){return fail()}
    matches:=0
    for _,file:=range source.Files{if file==nil{return fail()};for _,d:=range file.Decls{
        gen,_:=d.(*ast.GenDecl);if gen==nil||gen.Tok!=token.CONST{continue}
        for _,raw:=range gen.Specs{
            spec,_:=raw.(*ast.ValueSpec);if spec==nil{continue}
            for j,id:=range spec.Names{if source.Info.Defs[id]==a{
                if len(spec.Names)!=len(spec.Values)||j>=len(spec.Values)||
                    typedIRStockRootExprObject(ast.Unparen(spec.Values[j]),source.Info)!=canonical{return fail()}
                tv:=source.Info.Types[ast.Unparen(spec.Values[j])]
                if tv.Value==nil||tv.Value.Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,a.Val()){return fail()}
                matches++
            }}
        }
    }}
    if matches!=1{return fail()}
    return a,nil
}

func typedIRSelectedCRC32ExternalABI(b *typedIRInstanceBindings,source *Package,independent *types.Package,
    roots *typedIRCRC32RootEffects,alias *typedIRReadOnlyArrayAliasCorroboration)(*typedIRSelectedCRC32ExternalCalls,error){
    fail:=func()(*typedIRSelectedCRC32ExternalCalls,error){return nil,fmt.Errorf("different actual selected CRC external ABI/source root")}
    if b==nil||b.Program==nil||b.Graph==nil||source==nil||source.Type==nil||source.Info==nil||source.State!=2||
        independent==nil||roots==nil||roots.source==nil||roots.actualTable==nil||roots.actualIEEE==nil||
        alias==nil||alias.source!=source.Type||alias.independent!=independent||alias.canonical!=roots.actualTable||
        alias.corroborating==nil||alias.sourceAlias==nil||alias.independentAlias==nil||
        alias.length!=256||alias.element!=types.Uint32||roots.source.program!=b.Program||
        roots.source.owner==nil||roots.actualTable.Obj().Pkg()!=roots.source.owner||
        roots.actualIEEE.Pkg()!=roots.source.owner||!source.Type.Complete()||
        !independent.Complete()||b.Program.packageIDs[source.Type]!=0||
        b.Program.StockPaths[source.Type.Path()]||b.Graph.packages[source.Type]!=nil{return fail()}
    fresh,err:=typedIRCheckedReadOnlyArrayAliasCorroboration(source.Type,independent,alias.sourceAlias,
        alias.independentAlias,alias.canonical,alias.corroborating)
    if err!=nil||fresh==nil||*fresh!=*alias{return fail()}
    aliases:=0
    for _,file:=range source.Files{if file==nil{return fail()};for _,d:=range file.Decls{
        gen,_:=d.(*ast.GenDecl);if gen==nil||gen.Tok!=token.TYPE{continue}
        for _,raw:=range gen.Specs{
            spec,_:=raw.(*ast.TypeSpec)
            if spec==nil||source.Info.Defs[spec.Name]!=alias.sourceAlias{continue}
            if !spec.Assign.IsValid()||spec.TypeParams!=nil||
                typedIRStockRootExprObject(ast.Unparen(spec.Type),source.Info)!=alias.canonical.Obj(){return fail()}
            aliases++
        }
    }}
    if aliases!=1{return fail()}
    result:=&typedIRSelectedCRC32ExternalCalls{bindings:b,source:source,independent:independent,roots:roots,alias:alias}
    result.ieee,err=typedIRSelectedCRC32ExternalConst(source,independent,roots.source.owner,
        alias.corroborating.Obj().Pkg(),"IEEE",0xedb88320);if err!=nil{return nil,err}
    result.castagnoli,err=typedIRSelectedCRC32ExternalConst(source,independent,roots.source.owner,
        alias.corroborating.Obj().Pkg(),"Castagnoli",0x82f63b78);if err!=nil{return nil,err}
    u32:=types.Typ[types.Uint32];ptr:=types.NewPointer(alias.canonical);bytes:=types.NewSlice(types.Typ[types.Uint8])
    for _,spec:=range []struct{name string;args,results []types.Type;input,result bool;dest **types.Func}{
        {"MakeTable",[]types.Type{u32},[]types.Type{ptr},false,true,&result.makeTable},
        {"Checksum",[]types.Type{bytes,ptr},[]types.Type{u32},true,false,&result.checksum},
        {"Update",[]types.Type{u32,ptr,bytes},[]types.Type{u32},true,false,&result.update},
    }{
        fn,_,err:=typedIRCRC32Function(source.Type,spec.name,spec.args,spec.results);if err!=nil{return nil,err}
        export,_:=independent.Scope().Lookup(spec.name).(*types.Func)
        paired,err:=alias.compareFunction(fn,export);if err!=nil{return nil,err}
        if spec.input!=(len(paired.pointerInputs)==1&&paired.pointerInputs[0]==1)||
            spec.result!=(len(paired.pointerResults)==1&&paired.pointerResults[0]==0)||
            !spec.input&&len(paired.pointerInputs)!=0||!spec.result&&len(paired.pointerResults)!=0{return fail()}
        declarations:=0
        for _,file:=range source.Files{for _,node:=range file.Decls{
            d,_:=node.(*ast.FuncDecl)
            if d!=nil&&source.Info.Defs[d.Name]==fn{
                if d.Recv!=nil||d.Body==nil{return fail()};declarations++
            }
        }}
        if declarations!=1{return fail()}
        *spec.dest=fn;result.functions=append(result.functions,paired)
    }
    return result,nil
}

func typedIRSelectedCRC32Producer(f *IRFunction,v IRValueID)(IRInstr,typedIRStaticCallablePosition,bool){
    var op IRInstr;var pos typedIRStaticCallablePosition
    if f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return op,pos,false}
    count:=0
    for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{for _,value:=range i.Results{
        if value==v{op=i;pos=typedIRStaticCallablePosition{block.ID,index};count++}
    }}}
    return op,pos,count==1
}

func(c *typedIRSelectedCRC32ExternalCalls) constantSample(site *typedIRCheckedExternalFunctionSite,arg ast.Expr,
    cn *types.Const)(typedIRStaticCallablePosition,error){
    var zero typedIRStaticCallablePosition
    if site==nil||cn==nil||arg==nil||len(site.instruction.Inputs)!=1{return zero,fmt.Errorf("different actual selected CRC constant sample")}
    p,f:=site.program,site.caller
    fail:=func()(typedIRStaticCallablePosition,error){return zero,irUnsupported(site.instruction.Span,"different actual selected CRC constant SSA")}
    if typedIRStockRootExprObject(ast.Unparen(arg),site.source.Info)!=cn{return fail()}
    tv:=site.source.Info.Types[ast.Unparen(arg)]
    if tv.Value==nil||tv.Value.Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,cn.Val()){return fail()}
    id:=site.instruction.Inputs[0]
    op,pos,ok:=typedIRSelectedCRC32Producer(f,id)
    if !ok||!typedIRStaticCallableDominates(f,pos,typedIRStaticCallablePosition{site.block,site.index})||
        !typedIRSelectedStockOnlyValueUse(f,id,site.block,site.index,false)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),types.Typ[types.Uint32]){return fail()}
    // C may materialize the checker-contextual constant directly, or
    // coerce an actual untyped integer constant into the typed formal.
    // No recomputation, name/constant substitution or unknown value.
    if op.Op==IRConvert{
        if len(op.Inputs)!=1||len(op.Results)!=1||op.Results[0]!=id||len(op.Places)!=0||
            op.Span!=p.SpanNode(site.expression){return fail()}
        prev:=op.Inputs[0]
        sourceop,sourcepos,ok:=typedIRSelectedCRC32Producer(f,prev)
        if !ok||!typedIRStaticCallableDominates(f,sourcepos,pos)||
            !typedIRSelectedStockOnlyValueUse(f,prev,pos.block,pos.index,false)||
            typedIRMethodSiteValueType(p,f,prev)==nil||
            !types.AssignableTo(typedIRMethodSiteValueType(p,f,prev),types.Typ[types.Uint32]){return fail()}
        id,op,pos=prev,sourceop,sourcepos
    }
    if op.Op!=IRConst||len(op.Results)!=1||op.Results[0]!=id||len(op.Inputs)!=0||len(op.Places)!=0||
        op.Constant==nil||op.Constant.Kind()!=constant.Int||!constant.Compare(op.Constant,token.EQL,cn.Val())||
        op.Span!=p.SpanNode(ast.Unparen(arg))||f.Values[id].Span!=op.Span{return fail()}
    return pos,nil
}

func(c *typedIRSelectedCRC32ExternalCalls) rootInitializer(site *typedIRCheckedExternalFunctionSite)(*typedIRSelectedCRC32LocalRoot,error){
    if site==nil||site.origin!=c.makeTable||site.expression==nil||len(site.expression.Args)!=1||
        len(site.instruction.Results)!=1||!site.caller.InitOwner{return nil,fmt.Errorf("selected CRC MakeTable requires an actual local root initializer")}
    p,f,source:=site.program,site.caller,site.source
    fail:=func()(*typedIRSelectedCRC32LocalRoot,error){return nil,irUnsupported(site.instruction.Span,"different actual stable CRC local root initializer/store")}
    cn,_:=typedIRStockRootExprObject(ast.Unparen(site.expression.Args[0]),source.Info).(*types.Const)
    var role typedIRSelectedCRC32LocalRootRole
    switch cn{case c.ieee:role=typedIRSelectedCRC32IEEE;case c.castagnoli:role=typedIRSelectedCRC32Castagnoli;default:return fail()}
    n,ok:=constant.Uint64Val(cn.Val());if !ok||n>0xffffffff{return fail()}
    producer,err:=c.constantSample(site,site.expression.Args[0],cn);if err!=nil{return nil,err}
    if _,err=typedIRSelectedCRC32LocalImport(p,source,c.source.Type,site.expression.Args[0]);err!=nil{return nil,err}
    var init *types.Initializer;ordinal:=-1
    for j,x:=range source.Info.InitOrder{
        if x==nil||x.Rhs==nil{return fail()}
        if ast.Unparen(x.Rhs)==site.expression{
            if init!=nil{return fail()};init,ordinal=x,j
        }
    }
    if init==nil||len(init.Lhs)!=1||init.Lhs[0]==nil||f.Package==0||int(f.Package)>=len(p.Packages)||
        p.Packages[f.Package].InitFunction!=f.Symbol||ordinal>=len(p.Packages[f.Package].InitOrder)||
        p.Packages[f.Package].InitOrder[ordinal]!=init{return fail()}
    variable:=init.Lhs[0]
    ptr:=types.NewPointer(c.alias.canonical)
    if variable.Name()=="_"||variable.Exported()||variable.IsField()||variable.Pkg()!=source.Type||
        variable.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(variable.Name())!=variable||
        !types.Identical(variable.Type(),ptr){return fail()}
    result:=site.instruction.Results[0]
    storeIndex:=site.index+1
    block:=f.Blocks[site.block]
    if storeIndex>=len(block.Instrs){return fail()}
    store:=block.Instrs[storeIndex]
    if store.Op!=IRStore||len(store.Inputs)!=1||store.Inputs[0]!=result||len(store.Places)!=1||
        len(store.Results)!=0||store.Span!=p.SpanNode(init.Rhs)||
        !typedIRSelectedStockOnlyValueUse(f,result,site.block,storeIndex,false){return fail()}
    placeID,symbol:=store.Places[0],p.symbolIDs[variable]
    if placeID==0||int(placeID)>=len(f.Places)||symbol==0||int(symbol)>=len(p.Symbols){return fail()}
    place,row:=f.Places[placeID],p.Symbols[symbol]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=symbol||place.Parent!=0||
        place.Base!=0||place.Index!=0||len(place.Field)!=0||row.ID!=symbol||row.Object!=variable||
        row.Kind!=IRSymbolVar||!row.Global||row.External||row.Package!=f.Package||
        place.Type!=row.Type||f.Values[result].Type!=row.Type{return fail()}
    abi,ok:=typedIRReadOnlyArrayShape(p,row.Type,ptr)
    if !ok||abi.scalar!="u32"||abi.length!=256{return fail()}
    count:=0;for _,slot:=range p.Packages[f.Package].Globals{if slot==symbol{count++}}
    if count!=1{return fail()}
    return &typedIRSelectedCRC32LocalRoot{source:source,initializer:init,ordinal:ordinal,variable:variable,
        symbol:symbol,place:placeID,site:site,storeIndex:storeIndex,polynomial:uint32(n),role:role,
        constant:cn,constantProducer:producer},nil
}

type typedIRSelectedCRC32IRPosition struct{f *IRFunction;block IRBlockID;index int}

func(c *typedIRSelectedCRC32ExternalCalls) readSite(site *typedIRCheckedExternalFunctionSite,
    local map[*types.Var]*typedIRSelectedCRC32LocalRoot)(*typedIRSelectedCRC32LocalRoot,*typedIRReadOnlyFixedArrayArg,error){
    fail:=func()(*typedIRSelectedCRC32LocalRoot,*typedIRReadOnlyFixedArrayArg,error){
        return nil,nil,irUnsupported(site.instruction.Span,"different actual retained readonly CRC root argument")
    }
    if site==nil||site.expression==nil||len(site.expression.Args)<2{return nil,nil,fmt.Errorf("missing actual selected CRC direct read site")}
    f,p:=site.caller,site.program
    arg:=ast.Unparen(site.expression.Args[1])
    variable,_:=typedIRStockRootExprObject(arg,site.source.Info).(*types.Var)
    root:=local[variable]
    if root==nil||root.source!=site.source{return fail()}
    view,err:=typedIRCheckedReadOnlyFixedArrayArg(c.bindings,f,site.block,site.index,1,site.origin)
    if err!=nil{return nil,nil,err}
    if view==nil||view.expression!=site.expression||view.source!=site.source||
        view.sample!=site.instruction.Inputs[1]||view.abi.scalar!="u32"||view.abi.length!=256||
        !typedIRSelectedStockOnlyValueUse(f,view.sample,site.block,site.index,false){return fail()}
    load:=view.definition
    if load.Op!=IRLoad||len(load.Inputs)!=0||len(load.Results)!=1||load.Results[0]!=view.sample||
        len(load.Places)!=1||load.Span!=p.SpanNode(arg){return fail()}
    placeID:=load.Places[0]
    if placeID==0||int(placeID)>=len(f.Places){return fail()}
    place:=f.Places[placeID]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=root.symbol||place.Parent!=0||
        place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Type!=view.abi.pointer||
        place.Span!=p.SpanNode(arg)||f.Values[view.sample].Span!=load.Span{return fail()}
    return root,view,nil
}

func(c *typedIRSelectedCRC32ExternalCalls) collectSites()error{
    p:=c.bindings.Program
    owner:=c.source.Type
    var pending []*typedIRCheckedExternalFunctionSite
    imports:=map[*typedIRCheckedExternalFunctionSite]*ast.ImportSpec{}
    roots:=map[*types.Var]*typedIRSelectedCRC32LocalRoot{}
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2{return fmt.Errorf("missing actual selected CRC lowered caller")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Symbol==0{continue}
            if int(i.Symbol)>=len(p.Symbols){return fmt.Errorf("different actual selected CRC caller symbol")}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=owner{continue}
            origin,_:=obj.(*types.Func)
            if origin==nil||(origin!=c.makeTable&&origin!=c.checksum&&origin!=c.update){
                return irUnsupported(i.Span,"unrepresented selected external CRC operation")
            }
            site,err:=typedIRCheckedDirectDependencyFunctionCall(c.bindings,f,block.ID,index,origin)
            if err!=nil{return err}
            edge,err:=typedIRSelectedCRC32LocalImport(p,site.source,owner,site.expression.Fun);if err!=nil{return err}
            imports[site]=edge
            if origin==c.makeTable{
                root,err:=c.rootInitializer(site);if err!=nil{return err}
                if roots[root.variable]!=nil{return fmt.Errorf("duplicate actual CRC local root initializer")}
                roots[root.variable]=root;c.localRoots=append(c.localRoots,root)
            }
            pending=append(pending,site)
        }}
    }
    if len(c.localRoots)==0{return fmt.Errorf("missing actual selected CRC local root initializers")}
    for _,site:=range pending{
        if site.origin==c.makeTable{
            var root *typedIRSelectedCRC32LocalRoot
            for _,r:=range c.localRoots{if r.site==site{root=r;break}}
            if root==nil{return fmt.Errorf("missing exact actual selected CRC root site")}
            c.sites=append(c.sites,typedIRSelectedCRC32ExternalCall{site:site,root:root,sourceImport:imports[site]})
        }else{
            root,view,err:=c.readSite(site,roots);if err!=nil{return err}
            c.sites=append(c.sites,typedIRSelectedCRC32ExternalCall{site:site,root:root,readonly:view,sourceImport:imports[site]})
        }
    }
    return nil
}

// Source uses which fold away (particularly exported polynomial
// constants) are still part of the explicit observable API. Scan
// original declarations and every actual reached source frame. Do
// not turn an unsupported original but unreached function into a
// live root, or claim its original upstream body has no behavior.
func(c *typedIRSelectedCRC32ExternalCalls) retainedSource()error{
    p,g:=c.bindings.Program,c.bindings.Graph
    owner,stock,ptr:=c.source.Type,c.roots.source.owner,types.NewPointer(c.alias.canonical)
    if g.expanded!=len(g.instances)||g.packages[owner]!=nil{return fmt.Errorf("incomplete actual selected CRC source graph")}
    allowedCalls:=map[*ast.Ident]bool{}
    allowedPointers:=map[ast.Expr]bool{}
    variables:=map[*types.Var]bool{}
    for _,root:=range c.localRoots{
        variables[root.variable]=true;allowedPointers[root.site.expression]=true
    }
    for _,call:=range c.sites{
        id:=typedIRGenericIdent(call.site.expression.Fun)
        if id==nil{return fmt.Errorf("missing actual selected CRC source callable identity")}
        allowedCalls[id]=true
        if call.readonly!=nil{allowedPointers[ast.Unparen(call.site.expression.Args[1])]=true}
    }
    seen:=map[*Package]map[ast.Node]bool{}
    usedCalls:=map[*ast.Ident]bool{}
    scan:=func(pkg *Package,root ast.Node)error{
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||root==nil||g.packages[pkg.Type]!=pkg{
            return fmt.Errorf("missing actual retained CRC source frame")
        }
        if seen[pkg]==nil{seen[pkg]=map[ast.Node]bool{}}
        allowedQualifier:=map[*ast.Ident]bool{}
        processed:=map[*ast.Ident]bool{}
        var err error
        recordConstant:=func(e ast.Expr,cn *types.Const)error{
            if cn!=c.ieee&&cn!=c.castagnoli{return irUnsupported(p.SpanNode(e),"unrepresented selected CRC constant")}
            tv:=pkg.Info.Types[e]
            if tv.Value==nil||tv.Value.Kind()!=constant.Int||!constant.Compare(tv.Value,token.EQL,cn.Val()){
                return irUnsupported(p.SpanNode(e),"different actual selected CRC constant source value")
            }
            edge,err:=typedIRSelectedCRC32LocalImport(p,pkg,owner,e);if err!=nil{return err}
            c.constants=append(c.constants,typedIRSelectedCRC32ConstUse{pkg,e,cn,edge,p.SpanNode(e)})
            return nil
        }
        member:=func(e ast.Expr,id *ast.Ident,obj types.Object)error{
            if obj==nil||obj.Pkg()!=owner{return irUnsupported(p.SpanNode(e),"different actual selected CRC source member")}
            if fn,ok:=obj.(*types.Func);ok{
                if (fn!=c.makeTable&&fn!=c.checksum&&fn!=c.update)||!allowedCalls[id]{
                    return irUnsupported(p.SpanNode(e),"unrepresented selected CRC callable source use")
                }
                usedCalls[id]=true;return nil
            }
            if cn,ok:=obj.(*types.Const);ok{return recordConstant(e,cn)}
            return irUnsupported(p.SpanNode(e),"unrepresented selected CRC source object")
        }
        ast.Inspect(root,func(node ast.Node)bool{
            if node==nil||err!=nil||seen[pkg][node]{return false}
            seen[pkg][node]=true
            if e,ok:=node.(ast.Expr);ok{
                tv:=pkg.Info.Types[e]
                if !tv.IsType()&&tv.Type!=nil&&types.Identical(tv.Type,ptr)&&!allowedPointers[ast.Unparen(e)]{
                    id,_:=ast.Unparen(e).(*ast.Ident)
                    v,_:=pkg.Info.Defs[id].(*types.Var)
                    // Definition of the one verified original root is
                    // not another pointer producer or observation.
                    if id==nil||!variables[v]{err=irUnsupported(p.SpanNode(e),"retained CRC table pointer escapes its verified direct root/read domain");return false}
                }
            }
            switch x:=node.(type){
            case *ast.SelectorExpr:
                id,_:=ast.Unparen(x.X).(*ast.Ident)
                if id==nil{break}
                q,_:=pkg.Info.Uses[id].(*types.PkgName)
                if q==nil||q.Imported()==nil{break}
                dep:=q.Imported()
                if dep==stock||dep.Path()==stock.Path()||dep!=owner&&dep.Path()==owner.Path(){
                    err=irUnsupported(p.SpanNode(x),"unrepresented or different selected CRC imported owner");return false
                }
                if dep==owner{
                    if pkg.Info.Selections[x]!=nil{err=irUnsupported(p.SpanNode(x),"different selected CRC qualified member");return false}
                    err=member(x,x.Sel,pkg.Info.Uses[x.Sel])
                    if err!=nil{return false}
                    processed[x.Sel]=true;allowedQualifier[id]=true
                }
            case *ast.Ident:
                if processed[x]{break}
                obj:=pkg.Info.Uses[x]
                if q,ok:=obj.(*types.PkgName);ok{
                    dep:=q.Imported()
                    if dep!=nil&&(dep==owner||dep.Path()==owner.Path()||dep==stock||dep.Path()==stock.Path())&&!allowedQualifier[x]{
                        err=irUnsupported(p.SpanNode(x),"unrepresented selected CRC import qualifier");return false
                    }
                }
                if obj!=nil&&obj.Pkg()!=nil{
                    dep:=obj.Pkg()
                    if dep==owner{err=member(x,x,obj);if err!=nil{return false}
                    }else if dep.Path()==owner.Path()||dep==stock||dep.Path()==stock.Path(){
                        err=irUnsupported(p.SpanNode(x),"different or unrepresented selected CRC source object");return false
                    }
                }
            }
            return true
        })
        return err
    }
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Info==nil||pkg.Type==nil||g.packages[pkg.Type]!=pkg||
            p.packageIDs[pkg.Type]!=row.ID||len(pkg.Files)!=len(row.Files)||
            len(pkg.Info.InitOrder)!=len(row.InitOrder){return fmt.Errorf("different actual retained CRC source package")}
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST==nil||p.Files[fid].Source==nil||
                p.Files[fid].ID!=fid||p.Files[fid].Package!=row.ID||p.fileIDs[p.Files[fid].AST]!=fid{
                return fmt.Errorf("different actual retained CRC selected source file")
            }
            for _,node:=range p.Files[fid].AST.Decls{
                if gen,ok:=node.(*ast.GenDecl);ok&&gen.Tok!=token.IMPORT{if err:=scan(pkg,gen);err!=nil{return err}}
            }
        }
        for ordinal,init:=range pkg.Info.InitOrder{
            if init==nil||init.Rhs==nil||init!=row.InitOrder[ordinal]{return fmt.Errorf("different actual CRC original InitOrder")}
            if err:=scan(pkg,init.Rhs);err!=nil{return err}
        }
    }
    for ordinal,x:=range g.instances{
        if x==nil||x.ID!=IRInstanceID(ordinal+1)||g.Instance(x.ID)!=x{return fmt.Errorf("missing actual retained CRC instance")}
        if x.External{
            if x.Origin==nil{return fmt.Errorf("missing actual retained external origin")}
            dep:=x.Origin.Pkg()
            if dep==owner{
                if x.Origin!=c.makeTable&&x.Origin!=c.checksum&&x.Origin!=c.update{
                    return fmt.Errorf("unrepresented selected external CRC callable instance")
                }
                have:=false;for _,site:=range c.sites{if site.site.instance==x{have=true;break}}
                if !have{return fmt.Errorf("selected external CRC instance lacks actual checked direct call")}
            }else if dep!=nil&&(dep.Path()==owner.Path()||dep==stock||dep.Path()==stock.Path()){
                return fmt.Errorf("different or unrepresented selected CRC callable owner")
            }
            continue
        }
        f:=p.Function(c.bindings.functions[x.ID])
        if f==nil||f.Instance!=x.ID||f.Closure!=0||f.InitOwner!=x.InitOwner||
            x.Package==nil||x.Package.Type==nil||g.packages[x.Package.Type]!=x.Package||
            p.SourcePackage(f.Package)!=x.Package{return fmt.Errorf("missing actual retained CRC lowered frame")}
        if x.InitOwner{
            if x.Origin!=nil||x.Signature!=nil||g.Initializer(x.Package.Type)!=x.ID||f.Package==0||
                int(f.Package)>=len(p.Packages)||p.Packages[f.Package].InitFunction!=f.Symbol{
                return fmt.Errorf("different actual retained CRC synthetic initializer")
            }
        }else{
            if x.Origin==nil||x.Signature==nil||x.Decl==nil||x.Decl.Body==nil||f.Decl!=x.Decl{
                return fmt.Errorf("different actual retained CRC source declaration")
            }
            if err:=scan(x.Package,x.Decl);err!=nil{return err}
        }
    }
    for _,closure:=range g.closures{
        if closure==nil||g.Instance(closure.Instance)==nil||
            (closure.Literal==nil)==(closure.Range==nil){return fmt.Errorf("different actual retained CRC closure")}
        f:=p.Function(c.bindings.closures[closure.ID])
        if f==nil||f.Closure!=closure.ID{return fmt.Errorf("missing actual retained CRC lowered closure")}
        if closure.Range!=nil{if err:=scan(closure.Package,closure.Range);err!=nil{return err}
        }else if err:=scan(closure.Package,closure.Literal);err!=nil{return err}
    }
    if len(usedCalls)!=len(allowedCalls){return fmt.Errorf("incomplete actual retained CRC source call census")}
    return nil
}

func(c *typedIRSelectedCRC32ExternalCalls) retainedIR()error{
    p:=c.bindings.Program
    owner,stock,ptr:=c.source.Type,c.roots.source.owner,types.NewPointer(c.alias.canonical)
    rootSymbols:=map[IRSymbolID]*typedIRSelectedCRC32LocalRoot{}
    type valueKey struct{f *IRFunction;id IRValueID}
    type placeKey struct{f *IRFunction;id IRPlaceID}
    values:=map[valueKey]bool{}
    accesses:=map[typedIRSelectedCRC32IRPosition]IRPlaceID{}
    places:=map[placeKey]bool{}
    for _,r:=range c.localRoots{
        if rootSymbols[r.symbol]!=nil{return fmt.Errorf("duplicate actual retained CRC root symbol")}
        rootSymbols[r.symbol]=r
        values[valueKey{r.site.caller,r.site.instruction.Results[0]}]=true
        accesses[typedIRSelectedCRC32IRPosition{r.site.caller,r.site.block,r.storeIndex}]=r.place
        places[placeKey{r.site.caller,r.place}]=true
    }
    for _,s:=range c.sites{
        if s.readonly==nil{continue}
        v:=s.readonly
        pos:=typedIRSelectedCRC32IRPosition{v.caller,v.producer.block,v.producer.index}
        if values[valueKey{v.caller,v.sample}]||accesses[pos]!=0{return fmt.Errorf("duplicate actual retained CRC header sample")}
        values[valueKey{v.caller,v.sample}]=true
        accesses[pos]=v.definition.Places[0]
        places[placeKey{v.caller,v.definition.Places[0]}]=true
    }
    isPointer:=func(id IRTypeID)bool{
        return id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,ptr)
    }
    for _,row:=range p.Symbols[1:]{
        if isPointer(row.Type)&&rootSymbols[row.ID]==nil{return fmt.Errorf("unrepresented retained CRC pointer symbol")}
        obj:=row.Object
        if obj==nil||obj.Pkg()==nil{continue}
        dep:=obj.Pkg()
        if dep==owner{
            if obj!=c.makeTable&&obj!=c.checksum&&obj!=c.update&&obj!=c.ieee&&obj!=c.castagnoli{
                return fmt.Errorf("unrepresented retained selected CRC external symbol")
            }
        }else if dep.Path()==owner.Path()||dep==stock||dep.Path()==stock.Path(){
            return fmt.Errorf("different or unrepresented retained selected CRC canonical symbol")
        }
    }
    checkedValues,checkedPlaces,checkedAccesses:=0,0,0
    for _,f:=range p.Functions{
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
            for _,id:=range ids{if rootSymbols[id]!=nil{return fmt.Errorf("retained CRC root is an escaping lexical slot")}}
        }
        for index,v:=range f.Values[1:]{
            if v.ID!=IRValueID(index+1){return fmt.Errorf("different actual retained CRC value inventory")}
            known:=values[valueKey{f,v.ID}]
            if known!=isPointer(v.Type){return fmt.Errorf("unrepresented or different retained CRC pointer SSA")}
            if known{checkedValues++}
        }
        for index,place:=range f.Places[1:]{
            if place.ID!=IRPlaceID(index+1)||places[placeKey{f,place.Parent}]{
                return fmt.Errorf("different actual retained CRC place inventory or root projection")
            }
            known:=places[placeKey{f,place.ID}]
            if known!=(rootSymbols[place.Symbol]!=nil)||known!=isPointer(place.Type){
                return fmt.Errorf("unrepresented or different retained CRC header Place")
            }
            if known{checkedPlaces++}
        }
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if rootSymbols[i.Symbol]!=nil{return irUnsupported(i.Span,"unrepresented direct CRC root symbol operation")}
            expected:=accesses[typedIRSelectedCRC32IRPosition{f,block.ID,index}]
            for _,id:=range i.Places{
                if places[placeKey{f,id}]{
                    if expected!=id||len(i.Places)!=1||(i.Op!=IRLoad&&i.Op!=IRStore){
                        return irUnsupported(i.Span,"retained CRC header written, addressed or otherwise observed")
                    }
                    checkedAccesses++
                }
            }
        }}
    }
    if checkedValues!=len(values)||checkedPlaces!=len(places)||checkedAccesses!=len(accesses){
        return fmt.Errorf("incomplete actual retained CRC root SSA/Place/access census")
    }
    return nil
}

// No extra dynamic Table value, method or stock observer may lend
// authority to this direct external operation class. Actual other
// provider-to-provider/effect scopes remain in the enclosing owner.
func(c *typedIRSelectedCRC32ExternalCalls) retainedDynamic()error{
    p,q:=c.bindings.Program,c.roots.source.planner
    if q==nil||q.program!=p||q.familyBindings!=c.bindings||q.inventoryPending{
        return fmt.Errorf("different actual selected CRC final interface graph")
    }
    owner,stock:=c.source.Type,c.roots.source.owner
    owns:=func(pkg *types.Package)bool{
        return pkg!=nil&&(pkg==owner||pkg.Path()==owner.Path()||pkg==stock||pkg.Path()==stock.Path())
    }
    tableValue:=func(t types.Type)bool{
        return t!=nil&&(types.Identical(t,c.alias.canonical)||types.Identical(t,types.NewPointer(c.alias.canonical)))
    }
    for _,dynamic:=range q.dynamic{
        if dynamic==nil||dynamic.Go==nil||tableValue(dynamic.Go){
            return fmt.Errorf("unrepresented selected CRC dynamic value")
        }
        for _,method:=range dynamic.Methods{
            if method.Method==nil||owns(method.Method.Pkg())||tableValue(method.Receiver){
                return fmt.Errorf("unrepresented selected CRC dynamic method")
            }
        }
    }
    for id:=range q.boxed{
        if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil||tableValue(p.Types[id].Go){
            return fmt.Errorf("unrepresented selected CRC boxed value")
        }
    }
    for sel:=range q.methodSymbols{
        if sel==nil||sel.Obj()==nil||owns(sel.Obj().Pkg())||tableValue(sel.Recv()){
            return fmt.Errorf("unrepresented selected CRC bound dynamic method")
        }
    }
    for _,used:=range q.standardUses{for actual,yes:=range used{
        if yes&&owns(actual){return fmt.Errorf("unrepresented selected CRC stock operation observer")}
    }}
    return nil
}

func prepareTypedIRSelectedCRC32ExternalCalls(b *typedIRInstanceBindings,source *Package,independent *types.Package,
    roots *typedIRCRC32RootEffects,alias *typedIRReadOnlyArrayAliasCorroboration)(*typedIRSelectedCRC32ExternalCalls,error){
    c,err:=typedIRSelectedCRC32ExternalABI(b,source,independent,roots,alias);if err!=nil{return nil,err}
    if err=c.collectSites();err!=nil{return nil,err}
    if err=c.retainedSource();err!=nil{return nil,err}
    if err=c.retainedIR();err!=nil{return nil,err}
    if err=c.retainedDynamic();err!=nil{return nil,err}
    return c,nil
}

func(a *typedIRSelectedCRC32LocalRoot) same(b *typedIRSelectedCRC32LocalRoot)bool{
    return a!=nil&&b!=nil&&a.source==b.source&&a.initializer==b.initializer&&a.ordinal==b.ordinal&&
        a.variable==b.variable&&a.symbol==b.symbol&&a.place==b.place&&a.site.same(b.site)&&
        a.storeIndex==b.storeIndex&&a.polynomial==b.polynomial&&a.role==b.role&&
        a.constant==b.constant&&a.constantProducer==b.constantProducer
}

// Recheck only this exact local graph/source/IR receipt. The concrete
// enclosing capsule still revalidates both selected source/archive
// owners, D's source-only stock effect roots and explicit external
// alias initialization/effect receipt before either output or action.
func(c *typedIRSelectedCRC32ExternalCalls) revalidate()error{
    if c==nil{return fmt.Errorf("missing actual selected CRC external call receipt")}
    n,err:=prepareTypedIRSelectedCRC32ExternalCalls(c.bindings,c.source,c.independent,c.roots,c.alias)
    if err!=nil{return err}
    if n.makeTable!=c.makeTable||n.checksum!=c.checksum||n.update!=c.update||n.ieee!=c.ieee||n.castagnoli!=c.castagnoli||
        len(n.functions)!=len(c.functions)||len(n.localRoots)!=len(c.localRoots)||len(n.sites)!=len(c.sites)||
        len(n.constants)!=len(c.constants){return fmt.Errorf("different final selected CRC external receipt")}
    for j,a:=range c.functions{
        b:=n.functions[j]
        if a==nil||b==nil||a.alias!=b.alias||a.source!=b.source||a.independent!=b.independent||
            !reflect.DeepEqual(a.pointerInputs,b.pointerInputs)||!reflect.DeepEqual(a.pointerResults,b.pointerResults){
            return fmt.Errorf("different final selected CRC external ABI")
        }
    }
    for j,a:=range c.localRoots{if !a.same(n.localRoots[j]){return fmt.Errorf("different final selected CRC local root")}}
    for j,a:=range c.sites{
        b:=n.sites[j]
        if !a.site.same(b.site)||!a.root.same(b.root)||a.sourceImport!=b.sourceImport||
            (a.readonly==nil)!=(b.readonly==nil)||a.readonly!=nil&&!a.readonly.same(b.readonly){
            return fmt.Errorf("different final selected CRC direct read/root site")
        }
    }
    for j,a:=range c.constants{if a!=n.constants[j]{return fmt.Errorf("different final selected CRC source constant use")}}
    return nil
}

// The enclosing selected owner rechecks the complete receipt once
// before rendering and again at final source/asset validation. At one
// emitted instruction recheck its exact physical source/call and
// sample receipt, rather than reconstructing or selecting a root.
func(c *typedIRSelectedCRC32ExternalCalls) callSite(f *IRFunction,block IRBlockID,index int)(*typedIRSelectedCRC32ExternalCall,error){
    if c==nil{return nil,fmt.Errorf("missing actual selected CRC external call receipt")}
    for j:=range c.sites{
        s:=&c.sites[j]
        if s.site.caller!=f||s.site.block!=block||s.site.index!=index{continue}
        fresh,err:=typedIRCheckedDirectDependencyFunctionCall(c.bindings,f,block,index,s.site.origin)
        if err!=nil{return nil,err}
        if !s.site.same(fresh){return nil,fmt.Errorf("different actual selected CRC physical call")}
        if s.readonly!=nil{
            root,view,err:=c.readSite(fresh,map[*types.Var]*typedIRSelectedCRC32LocalRoot{s.root.variable:s.root})
            if err!=nil{return nil,err}
            if root!=s.root||!s.readonly.same(view){return nil,fmt.Errorf("different actual selected CRC pointer input")}
        }else{
            root,err:=c.rootInitializer(fresh);if err!=nil{return nil,err}
            if !s.root.same(root){return nil,fmt.Errorf("different actual selected CRC stable root initializer")}
        }
        return s,nil
    }
    return nil,fmt.Errorf("unowned actual selected CRC external call")
}
