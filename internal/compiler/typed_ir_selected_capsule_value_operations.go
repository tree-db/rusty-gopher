package compiler

// Additional explicitly selected ordinary value-operation receipts.
// Each owner is the actual source-checker-selected stock package from
// the same dependency capsule (not a path lookup permission). The old
// page provider path never constructs this proof. Startup/observer
// and the one selected locked Rust dependency remain separate final
// authority in the containing transaction.

import (
    _ "embed"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

//go:embed runtime/go_selected_sha256.rs
var typedIRSelectedSHA256Rust []byte

type typedIRSelectedCapsuleDirectValueSite struct{
    site *typedIRCheckedExternalFunctionSite
    importSite typedIRStockStartupRoot
    role string
    immutableTarget *typedIRImmutableTextErrorGlobalRoot
    shaABI *typedIRManualReadonlyByteArrayABI
}
type typedIRSelectedCapsuleErrorfSite struct{
    site typedIRErrorWrappingSite
    expression *ast.CallExpr
    importSite typedIRStockStartupRoot
    cause *typedIRImmutableTextErrorGlobalRoot
    wrappedValue IRValueID
    plain *typedIRSelectedPlainErrorfProof
    guarded *typedIRGuardedResourceErrorWrapSite // separate exact original sampled resource cause, not immutable local root
}
type typedIRSelectedCapsuleValueOperations struct{
    stock *preparedTypedIRStock
    graph *typedIRStockDependencyGraph
    constructors *typedIRSelectedTextErrorCalls
    bytesOwner,fmtOwner,errorOwner,shaOwner *types.Package
    bytesEqual,errorIs,errorf,shaSum256 *types.Func
    requiresIs bool // exact explicit selected value scope; false is New-only, never guessed from call counts
    allowPlainErrorf bool // separate explicit selected scalar-plus-wrap mode, never inferred from an observed native path
    plainSource *typedIRSelectedPlainErrorfSource
    direct []typedIRSelectedCapsuleDirectValueSite
    errorfs []typedIRSelectedCapsuleErrorfSite
    roots []*typedIRImmutableTextErrorGlobalRoot
    formatMetadata []types.Object // exact generated method signature metadata, not callable/source API
}

func typedIRSelectedCapsuleFunction(source *typedIRCheckedStockStartupSource,owner *types.Package,
    name string,variadic bool,params,results []types.Type)(*types.Func,*ast.FuncDecl,error){
    fail:=func()(*types.Func,*ast.FuncDecl,error){return nil,nil,fmt.Errorf("different actual selected value operation source: %s",name)}
    if source==nil||source.owner!=owner||owner==nil||source.checked==nil||source.info==nil{return fail()}
    actual,_:=owner.Scope().Lookup(name).(*types.Func)
    checked,_:=source.checked.Scope().Lookup(name).(*types.Func)
    if actual==nil||checked==nil||actual.Pkg()!=owner||checked.Pkg()!=source.checked||
        actual.Parent()!=owner.Scope()||checked.Parent()!=source.checked.Scope()||
        actual.Origin()!=actual||checked.Origin()!=checked||!actual.Exported(){return fail()}
    a,_:=actual.Type().(*types.Signature);b,_:=checked.Type().(*types.Signature)
    if a==nil||b==nil||typedIRParamLen(a.TypeParams())!=0||typedIRParamLen(b.TypeParams())!=0||
        typedIRParamLen(a.RecvTypeParams())!=0||typedIRParamLen(b.RecvTypeParams())!=0||
        !irStdSignature(a,variadic,params,results)||!irStdSignature(b,variadic,params,results)||
        !types.Identical(a,b){return fail()}
    d:=source.declaration(checked)
    if d==nil||d.Body==nil{return fail()}
    return actual,d,nil
}

func typedIRSelectedBytesEqualSource(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl)bool{
    if source==nil||source.info==nil||d==nil||d.Body==nil||len(d.Body.List)!=1{return false}
    fn,_:=source.info.Defs[d.Name].(*types.Func)
    if fn==nil{return false}
    sig,_:=fn.Type().(*types.Signature)
    if sig==nil||sig.Params().Len()!=2{return false}
    r,_:=d.Body.List[0].(*ast.ReturnStmt)
    if r==nil||len(r.Results)!=1{return false}
    eq,_:=ast.Unparen(r.Results[0]).(*ast.BinaryExpr)
    if eq==nil||eq.Op!=token.EQL||!types.Identical(source.info.TypeOf(eq),types.Typ[types.Bool]){return false}
    for j,e:=range []ast.Expr{eq.X,eq.Y}{
        call,_:=ast.Unparen(e).(*ast.CallExpr)
        if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1||
            !source.info.Types[call.Fun].IsType()||!types.Identical(source.info.TypeOf(call.Fun),types.Typ[types.String])||
            !types.Identical(source.info.TypeOf(call),types.Typ[types.String])||
            typedIRStockRootExprObject(call.Args[0],source.info)!=sig.Params().At(j){return false}
    }
    return true
}

func typedIRSelectedSHA256Source(source *typedIRCheckedStockStartupSource)bool{
    // Actual selected stock SHA-256 Go entry source; the complete
    // checked source/dependency/foreign and observer effect scope is
    // separately authenticated by the containing capsule. No claim
    // about streaming or private FIPS/CPU/register-hash state follows.
    return source!=nil&&source.node!=nil&&source.node.inventory!=nil&&
        source.node.spec.path=="crypto/sha256"&&source.node.spec.name=="sha256"&&
        typedIRStockInventorySameSet(source.node.spec.selected,[]string{"sha256.go"})&&
        len(source.node.spec.sources)==1&&
        source.node.spec.sources["sha256.go"]=="34c5c7e8408022e7b8fd570453aebe6a95607761c14fbae61f465f9ba6328da9"
}

func(r *typedIRSelectedCapsuleValueOperations) prepareRoots()error{
    s:=r.stock;p,q:=s.program,s.owner
    bySymbol:=map[IRSymbolID]*typedIRImmutableTextErrorGlobalRoot{}
    for _,f:=range p.Functions{
        if f==nil{return fmt.Errorf("missing actual selected value operation body")}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op!=IRLoad||!typedIRImmutableTextErrorType(p,i.Type)||len(i.Places)!=1||len(i.Results)!=1{continue}
            id:=i.Places[0]
            if id==0||int(id)>=len(f.Places){return fmt.Errorf("different actual text-error load place")}
            place:=f.Places[id]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){continue}
            if !p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External{continue}
            root:=bySymbol[place.Symbol]
            if root==nil{
                actual,ok,err:=prepareTypedIRImmutableTextErrorGlobalLoad(q,f,i,i.Results[0]);if err!=nil{return err}
                if !ok||actual==nil||actual.symbol!=place.Symbol||actual.constructor!=r.constructors.constructor{
                    return irUnsupported(i.Span,"unproved selected original initialized error root")
                }
                if err:=actual.revalidateSelected(s,r.constructors);err!=nil{return err}
                root=actual;bySymbol[root.symbol]=root;r.roots=append(r.roots,root)
            }
            if !root.load(f,i,i.Results[0]){return irUnsupported(i.Span,"different actual selected original error-root load")}
        }}
    }
    if len(r.roots)==0{return fmt.Errorf("missing actual selected original error roots")}
    return nil
}

// Read one actual physical producer, without using any package/operation
// name or a separately inferred source value. The shared CFG helper
// subsequently proves strict reachable dominance of its actual use.
func typedIRSelectedValueProducer(f *IRFunction,v IRValueID)(IRInstr,typedIRStaticCallablePosition,bool){
    var op IRInstr;var pos typedIRStaticCallablePosition
    if f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return op,pos,false}
    count:=0
    for _,b:=range f.Blocks[1:]{for j,x:=range b.Instrs{for _,id:=range x.Results{
        if id==v{op=x;pos=typedIRStaticCallablePosition{block:b.ID,index:j};count++}
    }}}
    return op,pos,count==1
}

// Close an already sampled interface value through actual immutable
// root loads and ordinary interface-only forwarding. No dynamic type
// inference from a static error interface, no local-variable or
// arbitrary pointer receiver family grant.
func(r *typedIRSelectedCapsuleValueOperations) rootForValue(f *IRFunction,block IRBlockID,index int,value IRValueID)(*typedIRImmutableTextErrorGlobalRoot,error){
    p:=r.stock.program
    use:=typedIRStaticCallablePosition{block:block,index:index}
    seen:=map[IRValueID]bool{}
    for {
        if value==0||seen[value]{return nil,fmt.Errorf("unproved selected immutable error operand")}
        seen[value]=true
        v,err:=irInterfaceValueType(p,f,value);if err!=nil{return nil,err}
        target,iface:=typedIRRuntimeInterface(v)
        if !iface{return nil,fmt.Errorf("selected immutable error operand is not an interface")}
        op,pos,ok:=typedIRSelectedValueProducer(f,value)
        if !ok||len(op.Results)!=1||op.Results[0]!=value||!typedIRStaticCallableDominates(f,pos,use){
            return nil,fmt.Errorf("different actual selected immutable error operand producer")
        }
        if op.Op==IRLoad{
            var found *typedIRImmutableTextErrorGlobalRoot
            for _,root:=range r.roots{
                if root.load(f,op,value){
                    if found!=nil{return nil,fmt.Errorf("duplicate actual selected immutable error operand")}
                    found=root
                }
            }
            if found==nil{return nil,irUnsupported(op.Span,"unproved selected immutable error load")}
            return found,nil
        }
        if (op.Op!=IRBox&&op.Op!=IRConvert)||len(op.Inputs)!=1{
            return nil,irUnsupported(op.Span,"unproved selected immutable error interface forwarding")
        }
        src,err:=irInterfaceValueType(p,f,op.Inputs[0]);if err!=nil{return nil,err}
        if _,ok:=typedIRRuntimeInterface(src);!ok||!types.Implements(src,target){
            return nil,irUnsupported(op.Span,"selected error operand forwarding changes concrete identity")
        }
        use=pos;value=op.Inputs[0]
    }
}

// Separate actual normalized variadic Errorf source receipt. The E
// ordinary direct dependency call receipt remains nonvariadic.
func(r *typedIRSelectedCapsuleValueOperations) errorfSite(f *IRFunction,block IRBlockID,index int,i IRInstr)(typedIRSelectedCapsuleErrorfSite,error){
    var out typedIRSelectedCapsuleErrorfSite
    s,p,q:=r.stock,r.stock.program,r.stock.owner
    fail:=func()(typedIRSelectedCapsuleErrorfSite,error){return out,irUnsupported(i.Span,"different actual selected single-wrap Errorf source")}
    if !typedIRDirectDependencyCallContext(s.bindings,f,block,index,r.errorf)||i.Span.File==0||
        int(i.Span.File)>=len(p.Files)||i.Op!=IRCall||len(i.Inputs)!=2||!s.errorWrapping.owns(s,f,i){return fail()}
    site,err:=s.errorWrappingSite(f,block,index,i);if err!=nil{return out,err}
    if site.kind!=typedIRStdErrorf||site.owner!=r.fmtOwner||site.wrapped < -1||site.wrapped==-1&&!r.allowPlainErrorf{return fail()}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.AST==nil||file.Source==nil||file.Package!=f.Package||
        p.fileIDs[file.AST]!=i.Span.File{return fail()}
    var call *ast.CallExpr;count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr)
        if ok&&p.SpanNode(c)==i.Span{
            source,_:=typedIRMethodSiteSourceOwner(s.bindings,f,c)
            if source!=nil{call=c;count++}
        };return true
    })
    if count!=1||call==nil||call.Ellipsis.IsValid(){return fail()}
    source,_:=typedIRMethodSiteSourceOwner(s.bindings,f,call)
    if source==nil||source.Info==nil||typedIRStockRootExprObject(call.Fun,source.Info)!=r.errorf||
        !q.standardUses[source.Type][r.fmtOwner]{return fail()}
    ref,ok:=s.bindings.Graph.Resolve(f.Instance,call.Fun)
    original,_:=r.errorf.Type().(*types.Signature)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=r.errorf||ref.Instance!=i.Instance||
        ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
        ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||
        ref.Indirect||ref.DynamicInterface||ref.Signature==nil||original==nil||!types.Identical(ref.Signature,original){return fail()}
    edge,err:=typedIRSelectedStockPhysicalImport(r.graph,source,i.Span.File,r.fmtOwner,call.Fun);if err!=nil{return out,err}
    key:=typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
    wrapped,hasWrap:=q.errorfWraps[key]
    pieces,ok:=q.fmtPieces[key]
    if !ok||!hasWrap||wrapped!=site.wrapped{return fail()}
    pack,pos,ok:=typedIRSelectedValueProducer(f,i.Inputs[1])
    if !ok||pack.Op!=IRComposite||len(pack.Results)!=1||pack.Results[0]!=i.Inputs[1]||
        pack.Index!=len(pack.Inputs)||len(pack.CompositeKeys)!=len(pack.Inputs)||
        site.wrapped>=len(pack.Inputs)||!typedIRSelectedStockOnlyValueUse(f,i.Inputs[1],block,index,false)||
        !typedIRStaticCallableDominates(f,pos,typedIRStaticCallablePosition{block:block,index:index}){return fail()}
    format,formatPos,ok:=typedIRSelectedValueProducer(f,i.Inputs[0])
    if !ok||len(format.Results)!=1||!typedIRStaticCallableDominates(f,formatPos,pos){return fail()}
    for j,path:=range pack.CompositeKeys{
        if len(path)!=1||path[0]!=j{return fail()}
        _,argPos,ok:=typedIRSelectedValueProducer(f,pack.Inputs[j])
        if !ok||!typedIRStaticCallableDominates(f,argPos,pos){return fail()}
    }
    if site.wrapped==-1{
        plain,err:=r.checkedPlainErrorf(f,block,index,i,source,call,pack,pos,pieces);if err!=nil{return out,err}
        return typedIRSelectedCapsuleErrorfSite{site:site,expression:call,importSite:edge,plain:plain},nil
    }
    if q.guardedResourceWrap!=nil{
        guard,found,err:=q.guardedResourceWrap.siteFor(f,i,site.wrapped,pack.Inputs[site.wrapped])
        if err!=nil{return out,err}
        if found{
            if guard==nil||q.guardedResourceWrap.planner!=q||q.guardedResourceWrap.program!=s.program||
                q.guardedResourceWrap.bindings!=s.bindings{return fail()}
            return typedIRSelectedCapsuleErrorfSite{site:site,expression:call,importSite:edge,
                guarded:guard,wrappedValue:pack.Inputs[site.wrapped]},nil
        }
    }
    cause,err:=r.rootForValue(f,pos.block,pos.index,pack.Inputs[site.wrapped]);if err!=nil{return out,err}
    return typedIRSelectedCapsuleErrorfSite{site:site,expression:call,importSite:edge,
        cause:cause,wrappedValue:pack.Inputs[site.wrapped]},nil
}

// Only the actual opaque formatter-signature metadata needed by
// the existing checked method keys. The original local program
// neither names this State nor materializes any such typed carrier,
// and no Format/custom method callback is newly granted.
func(r *typedIRSelectedCapsuleValueOperations) prepareFormatMetadata(source *typedIRCheckedStockStartupSource)error{
    p,q:=r.stock.program,r.stock.owner
    fail:=func()error{return fmt.Errorf("different actual selected fmt signature-only metadata")}
    if len(r.errorfs)==0||source==nil||source.owner!=r.fmtOwner{return fail()}
    state,_:=r.fmtOwner.Scope().Lookup("State").(*types.TypeName)
    original,_:=source.checked.Scope().Lookup("State").(*types.TypeName)
    formatter,_:=r.fmtOwner.Scope().Lookup("Formatter").(*types.TypeName)
    if state==nil||original==nil||formatter==nil||state.Pkg()!=r.fmtOwner||original.Pkg()!=source.checked||
        formatter.Pkg()!=r.fmtOwner{return fail()}
    st,_:=state.Type().Underlying().(*types.Interface);orig,_:=original.Type().Underlying().(*types.Interface)
    if st==nil||orig==nil{return fail()};st.Complete();orig.Complete()
    if !types.Identical(st,orig){return fail()}
    set:=types.NewMethodSet(formatter.Type());if set.Len()!=1{return fail()}
    method,_:=set.At(0).Obj().(*types.Func)
    fsig:=typedIRSignatureWithoutReceiver(set.At(0).Type())
    if method==nil||method.Pkg()!=r.fmtOwner||method.Name()!="Format"||fsig==nil||
        !irStdSignature(fsig,false,[]types.Type{state.Type(),types.Typ[types.Rune]},nil){return fail()}
    plan,err:=q.standardInterfaceCall(r.errorfs[0].site.original.Symbol);if err!=nil{return err}
    if plan==nil||plan.formatter==0||int(plan.formatter)>len(q.methods){return fail()}
    registered:=q.methods[plan.formatter-1]
    if registered.ID!=plan.formatter||registered.Signature==nil||
        registered.IDName!=types.Id(method.Pkg(),method.Name())||!types.Identical(registered.Signature,fsig){return fail()}
    r.formatMetadata=append(r.formatMetadata,state)
    for j:=0;j<st.NumMethods();j++{
        m:=st.Method(j)
        if m==nil||m.Pkg()!=r.fmtOwner||m.Origin()!=m{return fail()}
        r.formatMetadata=append(r.formatMetadata,m)
    }
    // Do not let signature-only State/type-method objects become
    // source or value/Place/operation capabilities. All local selected
    // source is checked here (including unrooted bodies).
    metadata:=map[types.Object]bool{}
    for _,obj:=range r.formatMetadata{metadata[obj]=true}
    for _,pkg:=range p.Packages[1:]{
        source:=p.SourcePackage(pkg.ID);if source==nil||source.Info==nil{return fail()}
        for _,obj:=range source.Info.Uses{if metadata[obj]{return fail()}}
    }
    exposed:=func(id IRTypeID)bool{
        return id!=0&&int(id)<len(p.Types)&&typedIRExternalTypeExposes(p.Types[id].Go,r.fmtOwner,map[types.Type]bool{})
    }
    for _,f:=range p.Functions{
        if f==nil||len(f.Values)==0||len(f.Places)==0||len(f.Blocks)==0||exposed(f.Signature){return fail()}
        for _,v:=range f.Values[1:]{if exposed(v.Type){return fail()}}
        for _,place:=range f.Places[1:]{if exposed(place.Type){return fail()}}
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&metadata[p.Symbols[i.Symbol].Object]{return fail()}
        }}
    }
    for id:=range q.boxed{if q.boxed[id]&&exposed(id){return fail()}}
    for _,m:=range q.methods{
        if exposed(m.SignatureID)&&m.ID!=registered.ID{return fail()}
    }
    return nil
}

func prepareTypedIRSelectedCapsuleValueOperations(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    constructors *typedIRSelectedTextErrorCalls,bytesOwner,fmtOwner,errorOwner,shaOwner *types.Package)(*typedIRSelectedCapsuleValueOperations,error){
    return prepareTypedIRSelectedCapsuleValueOperationsForScope(s,g,constructors,bytesOwner,fmtOwner,errorOwner,shaOwner,true,false)
}

// Separate explicit New-only selected error scope. The actual source owner
// contract excludes Is, not merely a particular native run that didn't call
// it. The old selected Is-required operation transaction remains strict.
func prepareTypedIRSelectedCapsuleValueOperationsNewOnly(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    constructors *typedIRSelectedTextErrorCalls,bytesOwner,fmtOwner,errorOwner,shaOwner *types.Package)(*typedIRSelectedCapsuleValueOperations,error){
    return prepareTypedIRSelectedCapsuleValueOperationsForScope(s,g,constructors,bytesOwner,fmtOwner,errorOwner,shaOwner,false,false)
}

// A distinct explicit selected plain-scalar plus prior single-wrap role.
// It is not inferred from a selected native positive execution or a
// missing wrapped operand. The previous constructors remain strict.
func prepareTypedIRSelectedCapsuleValueOperationsWithPlainErrorf(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    constructors *typedIRSelectedTextErrorCalls,bytesOwner,fmtOwner,errorOwner,shaOwner *types.Package,requiresIs bool)(*typedIRSelectedCapsuleValueOperations,error){
    return prepareTypedIRSelectedCapsuleValueOperationsForScope(s,g,constructors,bytesOwner,fmtOwner,errorOwner,shaOwner,requiresIs,true)
}

func prepareTypedIRSelectedCapsuleValueOperationsForScope(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    constructors *typedIRSelectedTextErrorCalls,bytesOwner,fmtOwner,errorOwner,shaOwner *types.Package,requiresIs,allowPlainErrorf bool)(*typedIRSelectedCapsuleValueOperations,error){
    if s==nil||s.program==nil||s.owner==nil||!s.matches(s.program,s.owner)||s.owner.inventoryPending||
        s.program.dependencyCapsuleInput==nil||s.program.dependencyCapsuleInput.plan==nil||
        !s.program.dependencyCapsuleInput.plan.selectedValueScope()||
        s.program.dependencyCapsuleInput.plan.selectedValueErrorIs()!=requiresIs||
        s.program.dependencyCapsuleInput.plan.selectedValuePlainErrorf()!=allowPlainErrorf||g==nil||
        constructors==nil||constructors.stock!=s||constructors.graph!=g||constructors.owner!=errorOwner||
        bytesOwner==nil||fmtOwner==nil||errorOwner==nil||shaOwner==nil||
        s.bytesProvider==nil||s.bytesProvider.stock!=bytesOwner||s.bytesProvider.profile==nil||s.errorWrapping==nil{
        return nil,fmt.Errorf("missing actual selected value operation transaction")
    }
    if err:=constructors.revalidate(s);err!=nil{return nil,err}
    if err:=s.errorWrapping.revalidate(s);err!=nil{return nil,err}
    if (s.errorWrapping.comparableSource!=nil)!=requiresIs{return nil,fmt.Errorf("different actual selected errors.Is comparability source scope")}
    q,p:=s.owner,s.program
    if len(q.fmtNestedMethods)!=0||len(q.fmtNestedRoots)!=0||len(q.deferredFmt)!=0||len(q.deferredTesting)!=0{
        return nil,fmt.Errorf("unrepresented selected value formatting observer")
    }
    r:=&typedIRSelectedCapsuleValueOperations{stock:s,graph:g,constructors:constructors,
        bytesOwner:bytesOwner,fmtOwner:fmtOwner,errorOwner:errorOwner,shaOwner:shaOwner,requiresIs:requiresIs,allowPlainErrorf:allowPlainErrorf}
    source:=func(owner *types.Package,path string)(*typedIRCheckedStockStartupSource,error){
        a,err:=typedIRSelectedStockOperationSource(s,g,path);if err!=nil{return nil,err}
        if a.owner!=owner||owner.Path()!=path{return nil,fmt.Errorf("different actual selected value operation owner")}
        return a,nil
    }
    bytesSource,err:=source(bytesOwner,"bytes");if err!=nil{return nil,err}
    fmtSource,err:=source(fmtOwner,"fmt");if err!=nil{return nil,err}
    errorsSource,err:=source(errorOwner,"errors");if err!=nil{return nil,err}
    shaSource,err:=source(shaOwner,"crypto/sha256");if err!=nil{return nil,err}
    for _,a:=range []*typedIRCheckedStockStartupSource{fmtSource,errorsSource}{
        inv:=s.errorWrapping.inventory[a.owner.Path()]
        if inv==nil||!inv.same(a.node.inventory){return nil,fmt.Errorf("different actual selected value error/format source inventory")}
    }
    actualBytes,err:=authenticateTypedIRBytesSource(s.profile);if err!=nil{return nil,err}
    if actualBytes==nil||*actualBytes!=*s.bytesProvider.profile||!typedIRSelectedSHA256Source(shaSource){
        return nil,fmt.Errorf("different actual selected byte comparison or SHA source profile")
    }
    byts,errType:=types.NewSlice(types.Typ[types.Uint8]),types.Universe.Lookup("error").Type()
    truth:=types.Typ[types.Bool]
    var eq *ast.FuncDecl
    r.bytesEqual,eq,err=typedIRSelectedCapsuleFunction(bytesSource,bytesOwner,"Equal",false,[]types.Type{byts,byts},[]types.Type{truth})
    if err!=nil{return nil,err}
    if !typedIRSelectedBytesEqualSource(bytesSource,eq){return nil,fmt.Errorf("different actual bytes.Equal source body")}
    if requiresIs{
        r.errorIs,_,err=typedIRSelectedCapsuleFunction(errorsSource,errorOwner,"Is",false,[]types.Type{errType,errType},[]types.Type{truth})
        if err!=nil{return nil,err}
    }
    var errorfDecl *ast.FuncDecl
    r.errorf,errorfDecl,err=typedIRSelectedCapsuleFunction(fmtSource,fmtOwner,"Errorf",true,
        []types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{errType})
    if err!=nil{return nil,err}
    if allowPlainErrorf{
        r.plainSource,err=typedIRSelectedPlainErrorfSourcePath(fmtSource,errorfDecl,constructors.constructor);if err!=nil{return nil,err}
    }
    r.shaSum256,_,err=typedIRSelectedCapsuleFunction(shaSource,shaOwner,"Sum256",false,[]types.Type{byts},
        []types.Type{types.NewArray(types.Typ[types.Uint8],32)})
    if err!=nil{return nil,err}
    if err:=r.prepareRoots();err!=nil{return nil,err}
    counts:=map[*types.Func]int{}
    plainCount,wrapCount,guardedCount:=0,0,0
    observedBytes:=map[*types.Package]bool{}
    for _,f:=range p.Functions{
        if f==nil{return nil,fmt.Errorf("missing actual selected value-operation caller")}
        for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil{continue}
            dep:=obj.Pkg()
            if dep!=bytesOwner&&dep!=fmtOwner&&dep!=errorOwner&&dep!=shaOwner{continue}
            if obj==constructors.constructor{continue} // the same existing independently revalidated New receipt
            if obj==r.errorf{
                site,err:=r.errorfSite(f,b.ID,j,i);if err!=nil{return nil,err}
                if site.plain!=nil{plainCount++}else{wrapCount++}
                if site.guarded!=nil{guardedCount++}
                r.errorfs=append(r.errorfs,site);counts[r.errorf]++;continue
            }
            fn,_:=obj.(*types.Func)
            if fn==nil||fn!=r.bytesEqual&&fn!=r.errorIs&&fn!=r.shaSum256{
                return nil,irUnsupported(i.Span,"unrepresented selected value dependency operation")
            }
            site,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,f,b.ID,j,fn);if err!=nil{return nil,err}
            edge,err:=typedIRSelectedStockPhysicalImport(g,site.source,i.Span.File,dep,site.expression.Fun);if err!=nil{return nil,err}
            if err:=s.checkExternalInstance(i);err!=nil{return nil,err}
            row:=typedIRSelectedCapsuleDirectValueSite{site:site,importSite:edge}
            switch fn{
            case r.bytesEqual:
                op,err:=s.bytesProvider.checkCall(f,i);if err!=nil{return nil,err}
                if !op.equal||!s.bytesProvider.ownsStandardImport(site.source.Type,dep)||!q.standardUses[site.source.Type][dep]{
                    return nil,irUnsupported(i.Span,"different actual selected byte comparison operation")
                }
                observedBytes[site.source.Type]=true
                row.role="bytes-equal"
            case r.errorIs:
                wrap,err:=s.errorWrappingSite(f,b.ID,j,i);if err!=nil{return nil,err}
                if wrap.kind!=typedIRStdErrorIs||wrap.owner!=errorOwner||!s.errorWrapping.owns(s,f,i)||
                    !q.standardUses[site.source.Type][dep]||len(i.Inputs)!=2{return nil,irUnsupported(i.Span,"different actual selected error identity comparison")}
                target,err:=r.rootForValue(f,b.ID,j,i.Inputs[1]);if err!=nil{return nil,err}
                row.immutableTarget=target;row.role="errors-is"
            case r.shaSum256:
                abi,err:=checkTypedIRManualReadonlyByteArrayABI(p,f,i,fn,32);if err!=nil{return nil,err}
                row.shaABI=abi;row.role="sha256-sum256"
            }
            r.direct=append(r.direct,row);counts[fn]++
        }}
    }
    if q.guardedResourceWrap!=nil{
        if guardedCount!=len(q.guardedResourceWrap.sites)||guardedCount==0||
            s.program.dependencyCapsuleInput==nil||s.program.dependencyCapsuleInput.plan==nil||
            !s.program.dependencyCapsuleInput.plan.localV5(){return nil,fmt.Errorf("different actual selected guarded resource Errorf census")}
    }else if guardedCount!=0{return nil,fmt.Errorf("unowned actual guarded resource Errorf site")}
    if counts[r.bytesEqual]==0||counts[r.errorf]==0||counts[r.shaSum256]==0||wrapCount==0||
        (allowPlainErrorf!=(plainCount>0))||plainCount+wrapCount!=counts[r.errorf]||
        requiresIs&&(r.errorIs==nil||counts[r.errorIs]==0)||!requiresIs&&(r.errorIs!=nil||counts[r.errorIs]!=0)||
        len(s.errorWrapping.sites)!=counts[r.errorIs]+counts[r.errorf]||
        len(q.fmtPieces)!=counts[r.errorf]||len(q.errorfWraps)!=counts[r.errorf]||
        len(observedBytes)!=len(s.bytesProvider.owners){
        return nil,fmt.Errorf("different complete actual selected value operation census")
    }
    for src,yes:=range s.bytesProvider.owners{if !yes||!observedBytes[src]{return nil,fmt.Errorf("unrepresented selected bytes provider observer")}}
    if err:=r.prepareFormatMetadata(fmtSource);err!=nil{return nil,err}
    return r,nil
}

func(r *typedIRSelectedCapsuleValueOperations) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||r.stock!=s||r.constructors==nil||!s.matches(s.program,s.owner){
        return fmt.Errorf("different final selected value operation transaction")
    }
    n,err:=prepareTypedIRSelectedCapsuleValueOperationsForScope(s,r.graph,r.constructors,
        r.bytesOwner,r.fmtOwner,r.errorOwner,r.shaOwner,r.requiresIs,r.allowPlainErrorf);if err!=nil{return err}
    fail:=func()error{return fmt.Errorf("different final actual selected value operation receipt")}
    if n.requiresIs!=r.requiresIs||n.allowPlainErrorf!=r.allowPlainErrorf||!reflect.DeepEqual(n.plainSource,r.plainSource)||n.bytesEqual!=r.bytesEqual||n.errorIs!=r.errorIs||n.errorf!=r.errorf||n.shaSum256!=r.shaSum256||
        len(n.direct)!=len(r.direct)||len(n.errorfs)!=len(r.errorfs)||len(n.roots)!=len(r.roots)||
        len(n.formatMetadata)!=len(r.formatMetadata){return fail()}
    sameRoot:=func(a,b *typedIRImmutableTextErrorGlobalRoot)bool{
        return a==nil&&b==nil||a!=nil&&b!=nil&&a.variable==b.variable&&a.symbol==b.symbol&&a.site.same(b.site)&&a.init==b.init
    }
    for j,a:=range r.direct{
        b:=n.direct[j]
        if !a.site.same(b.site)||a.importSite!=b.importSite||a.role!=b.role||
            !sameRoot(a.immutableTarget,b.immutableTarget)||(a.shaABI==nil)!=(b.shaABI==nil)||
            a.shaABI!=nil&&!a.shaABI.same(b.shaABI){return fail()}
    }
    for j,a:=range r.errorfs{
        b:=n.errorfs[j]
        if !a.site.same(b.site)||a.expression!=b.expression||a.importSite!=b.importSite||
            !sameRoot(a.cause,b.cause)||a.wrappedValue!=b.wrappedValue||a.guarded!=b.guarded||!reflect.DeepEqual(a.plain,b.plain){return fail()}
    }
    for j,a:=range r.roots{
        if !sameRoot(a,n.roots[j]){return fail()}
        if err:=a.revalidateSelected(s,r.constructors);err!=nil{return err}
    }
    for j,obj:=range r.formatMetadata{if n.formatMetadata[j]!=obj{return fail()}}
    return nil
}

func(r *typedIRSelectedCapsuleValueOperations) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||add==nil{return fmt.Errorf("missing actual selected value site writer")}
    if err:=r.revalidate(r.stock);err!=nil{return err}
    for _,v:=range r.direct{a:=v.site;if err:=add(a.caller,a.block,a.index,a.expression,v.role);err!=nil{return err}}
    for _,v:=range r.errorfs{
        a:=v.site;role:="fmt-errorf-single-wrap"
        if v.plain!=nil{role="fmt-errorf-plain-scalar"}
        if v.guarded!=nil{role="fmt-errorf-guarded-resource-wrap"}
        if err:=add(a.function,a.block,a.index,v.expression,role);err!=nil{return err}
    }
    for _,root:=range r.roots{for _,a:=range root.loads{
        if err:=add(a.function,a.block,a.index,a.source.expression,"immutable-text-error-global-load");err!=nil{return err}
    }}
    return nil
}

func(r *typedIRSelectedCapsuleValueOperations) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if r==nil||e.p==nil||e.fn==nil||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
    obj:=e.p.Symbols[i.Symbol].Object
    if obj==nil||obj.Pkg()!=r.shaOwner{return "",false,nil}
    fail:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"unproved actual selected SHA256 operation")}
    if e.p!=r.stock.program||e.interfaces!=r.stock.owner||obj!=r.shaSum256||i.Op!=IRCall{return fail()}
    if err:=r.revalidate(r.stock);err!=nil{return "",true,err}
    var found *typedIRSelectedCapsuleDirectValueSite
    for j:=range r.direct{
        v:=&r.direct[j]
        if v.site.caller==e.fn&&reflect.DeepEqual(v.site.instruction,i){
            if found!=nil{return fail()};found=v
        }
    }
    if found==nil||found.shaABI==nil||found.site.origin!=r.shaSum256{return fail()}
    if err:=found.shaABI.checkRustCarriers(e,i);err!=nil{return "",true,err}
    expr:=fmt.Sprintf("crate::go_selected_sha256::sum256((%s).clone())",e.value(found.shaABI.input))
    if found.shaABI.result==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(found.shaABI.result)+" = "+expr+";\n",true,nil
}

func(r *typedIRSelectedCapsuleValueOperations) assets()(map[string][]byte,error){
    if r==nil{return nil,fmt.Errorf("missing actual selected value assets")}
    if err:=r.revalidate(r.stock);err!=nil{return nil,err}
    if len(typedIRSelectedSHA256Rust)==0{return nil,fmt.Errorf("missing actual selected SHA kernel")}
    return map[string][]byte{"go_selected_sha256.rs":append([]byte(nil),typedIRSelectedSHA256Rust...)},nil
}
func(r *typedIRSelectedCapsuleValueOperations) cargo()(manifest,lock []byte,err error){
    if r==nil{return nil,nil,fmt.Errorf("missing actual selected SHA Cargo source owner")}
    if err=r.revalidate(r.stock);err!=nil{return nil,nil,err}
    pair,err:=typedIRPinnedSHA256CommandCargoPair();if err!=nil{return nil,nil,err}
    return pair.manifest,pair.lock,nil
}
