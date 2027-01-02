package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// The pinned errors.Unwrap source asserts the structural anonymous
// interface { Unwrap() error }. Its exported method name and exact
// builtin-error result type determine the same canonical method key as
// a checked user or stock method. This is not a fabricated named type
// or a grant of arbitrary stock method operations.
func(q *typedIRInterfacePlanner) nativeSingleErrorUnwrapMethod()(typedIRMethodID,error){
    errType:=types.Universe.Lookup("error").Type()
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),
        types.NewTuple(types.NewVar(token.NoPos,nil,"",errType)),false)
    return q.methodID(types.NewFunc(token.NoPos,nil,"Unwrap",sig),sig)
}

// A selected dependency capsule may prove an immutable original generated
// error.New global. This early query is deliberately restricted to the
// explicit coherent value-operation scope. It makes no package/global
// grant in the normal path and no observer/startup conclusion by itself.
// The final selected values transaction independently re-proves every
// actual generated global error load against the same New and startup
// authority; any unresolved source or observer refuses that transaction.
func(d *typedIRFmtDomain) selectedImmutableTextErrorLoad(op IRInstr,v IRValueID)(bool,error){
    if d==nil||d.q==nil||d.q.program==nil{return false,fmt.Errorf("missing actual immutable text-error formatting graph")}
    if ordinary:=d.ordinaryErrorWrap;ordinary!=nil&&ordinary.value==v&&ordinary.root!=nil&&ordinary.root.load(d.fn,op,v){return true,nil}
    in:=d.q.program.dependencyCapsuleInput
    if in==nil||in.plan==nil||!in.plan.selectedValueScope(){
        if d.plan!=nil&&d.plan.kind==typedIRStdErrorf&&typedIRSameInitOrderedErrorWrapScope(d.q.program,d.fn){
            _,found,err:=prepareTypedIRTextErrorGlobalLoadMode(d.q,d.fn,op,v,true)
            return found,err
        }
        return false,nil
    }
    root,found,err:=prepareTypedIRImmutableTextErrorGlobalLoad(d.q,d.fn,op,v)
    if err!=nil{return false,err}
    if !found{return false,nil}
    if root==nil||root.planner!=d.q||root.bindings!=d.q.familyBindings||!root.load(d.fn,op,v){
        return false,fmt.Errorf("different actual immutable text-error formatting load")
    }
    return true,nil
}

// A %w operand must be a proved nonnil dynamic error interface, not
// merely a static error-capable interface which might contain no value.
// A typed nil concrete error pointer is still a real nonnil interface;
// the existing fmt callback/nonnil predicate separately controls whether
// its actual formatter is admitted.
func(d *typedIRFmtDomain) wrapErrorOperand(v IRValueID,active map[IRValueID]bool)error{
    unknown:=func()error{return fmt.Errorf("typed fmt.Errorf %%w requires a proved nonnil dynamic error operand")}
    if active[v]{return unknown()}
    active[v]=true;defer delete(active,v)
    p:=d.q.program
    t,err:=irInterfaceValueType(p,d.fn,v);if err!=nil{return err}
    if _,ok:=typedIRRuntimeInterface(t);!ok{return unknown()}
    errorType:=types.Universe.Lookup("error").Type()
    errorIface:=errorType.Underlying().(*types.Interface)
    op,ok:=d.defs[v];if !ok{return unknown()}
    switch op.Op{
    case IRBox,IRConvert:
        if len(op.Inputs)!=1||len(op.Results)!=1||op.Results[0]!=v{return unknown()}
        src,err:=irInterfaceValueType(p,d.fn,op.Inputs[0]);if err!=nil{return err}
        if _,iface:=typedIRRuntimeInterface(src);iface{return d.wrapErrorOperand(op.Inputs[0],active)}
        if op.Op!=IRBox||!types.Implements(src,errorIface){return unknown()}
        // The actual concrete box is nonnil even when its pointer
        // payload is nil. Do not infer pointer nonnil from this fact.
        box,err:=d.q.Box(src,t);if err!=nil{return err}
        if box==nil||box.Nil||box.Dynamic==nil{return unknown()}
        return nil
    case IRLoad:
        if len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=v{return unknown()}
        id:=op.Places[0]
        if id==0||int(id)>=len(d.fn.Places){return unknown()}
        place:=d.fn.Places[id]
        if place.Kind!=IRPlaceSymbol{return unknown()}
        variant,_,err:=d.q.standardIOError(place.Symbol);if err!=nil{return err}
        if variant!=""{return nil}
        immutable,err:=d.selectedImmutableTextErrorLoad(op,v);if err!=nil{return err}
        if immutable{return nil}
        slot:=place.Symbol
        if slot==0||int(slot)>=len(p.Symbols)||!d.locals[slot]||d.escaped[slot]||
            p.Symbols[slot].Global{return unknown()}
        if !d.definite[v]||len(d.writes[slot])==0{
            if d.provedGuardedLocalErrorOperand(v,slot){return nil}
            return unknown()
        }
        // The already-sampled same-block store proves the initial nil
        // has been replaced; conservatively check every actual store.
        for _,input:=range d.writes[slot]{
            if err:=d.wrapErrorOperand(input,active);err!=nil{return err}
        }
        return nil
    case IRCall:
        plan,err:=d.q.standardInterfaceCall(op.Symbol);if err!=nil{return err}
        if plan!=nil&&(plan.kind==typedIRStdErrorNew||plan.kind==typedIRStdErrorf)&&
            len(op.Results)==1&&op.Results[0]==v&&op.Callee==0&&op.Instance!=0&&
            types.Identical(t,errorType){
            // The actual constructor also has its own independent
            // checked operation/site proof before final emission.
            return nil
        }
        if d.q.directFamilies==nil{d.q.directFamilies=prepareTypedIRDirectFamilies(d.q)}
        s:=d.q.directFamilies
        target:=s.target(d.fn,op)
        if target==nil{return unknown()}
        ordinal:=-1
        for j,id:=range op.Results{if id==v{ordinal=j;break}}
        if ordinal<0||ordinal>=len(target.returns){return unknown()}
        family:=target.returns[ordinal]
        if len(family)==0{return unknown()}
        if family[typedIRDirectAtom{kind:directFamilyNil}]||family[typedIRDirectAtom{kind:directFamilyUnknown}]{return unknown()}
        checked:=0
        if family[typedIRDirectAtom{kind:directFamilyNativeError}]{checked++}
        if family[typedIRDirectAtom{kind:directFamilyNativeFmtWrap}]{checked++}
        for id:=IRTypeID(1);int(id)<len(p.Types);id++{
            if !family[typedIRDirectAtom{kind:directFamilyConcrete,typ:id}]{continue}
            if p.Types[id].Go==nil||!types.Implements(p.Types[id].Go,errorIface){return unknown()}
            checked++
        }
        for j,input:=range op.Inputs{
            if !family[typedIRDirectAtom{kind:directFamilyFormal,formal:j}]{continue}
            if err:=d.wrapErrorOperand(input,active);err!=nil{return err}
            checked++
        }
        if checked!=len(family){return unknown()}
        return nil
    }
    return unknown()
}

func typedIRErrorWrappingInventory(path string)(typedIRStockInventorySpec,bool){
    switch path{
    case "fmt":
        return typedIRStockInventorySpec{path:"fmt",name:"fmt",
            selected:[]string{"doc.go","errors.go","format.go","print.go","scan.go"},
            sources:map[string]string{
                "doc.go":"400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05",
                "errors.go":"01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6",
                "format.go":"a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
                "print.go":"57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
                "scan.go":"ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd",
            }},true
    case "errors":
        return typedIRStockInventorySpec{path:"errors",name:"errors",
            selected:[]string{"errors.go","join.go","wrap.go"},
            sources:map[string]string{
                "errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
                "join.go":"87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba",
                "wrap.go":"098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40",
            }},true
    case "internal/stringslite":
        return typedIRStockInventorySpec{path:path,name:"stringslite",
            selected:[]string{"strings.go"},
            sources:map[string]string{"strings.go":"764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"}},true
    }
    return typedIRStockInventorySpec{},false
}

type typedIRErrorWrappingSite struct{
    function *IRFunction
    block IRBlockID
    index int
    original IRInstr
    kind typedIRStdCallKind
    owner *types.Package
    wrapped int
    errorMethod,unwrapMethod,isMethod,unwrapManyMethod typedIRMethodID
    ordinaryWrap *typedIROrdinaryImmutableErrorWrap
}
type preparedTypedIRErrorWrapping struct{
    stock *preparedTypedIRStock
    sites []typedIRErrorWrappingSite
    inventory map[string]*typedIRStockInventoryReceipt
    comparableSource *typedIRErrorIsComparableSource
    ordinaryConstructors *typedIRSelectedTextErrorCalls
}

func typedIRErrorWrappingCandidate(p *IRProgram,id IRSymbolID)bool{
    if p==nil||id==0||int(id)>=len(p.Symbols){return false}
    fn,_:=p.Symbols[id].Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||p.packageIDs[fn.Pkg()]!=0||!p.StockPaths[fn.Pkg().Path()]{return false}
    return fn.Pkg().Path()=="fmt"&&fn.Name()=="Errorf"||
        fn.Pkg().Path()=="errors"&&(fn.Name()=="Unwrap"||fn.Name()=="Is"||fn.Name()=="Join")
}

func(s *preparedTypedIRStock) errorWrappingSite(f *IRFunction,block IRBlockID,index int,i IRInstr)(typedIRErrorWrappingSite,error){
    var out typedIRErrorWrappingSite
    p,q:=s.program,s.owner
    fail:=func()(typedIRErrorWrappingSite,error){return out,irUnsupported(i.Span,"unproved actual canonical typed error wrapping call")}
    if !typedIRErrorWrappingCandidate(p,i.Symbol)||q==nil||q.program!=p||f==nil||p.Function(f.Symbol)!=f||
        block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs)||
        !typedIRSamePushCall(f.Blocks[block].Instrs[index],i)||i.Op!=IRCall||i.Callee!=0||i.Closure!=0||
        i.Instance==0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
        len(i.Places)!=0||i.Spread||i.Type==0||int(i.Type)>=len(p.Types)||len(i.Results)>1{return fail()}
    fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
    if fn==nil||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return fail()}
    if i.Ellipsis&&(fn.Pkg().Path()!="errors"||fn.Name()!="Join"){return fail()}
    actual,err:=q.actualStockPackage(fn.Pkg().Path());if err!=nil{return out,err}
    if actual!=fn.Pkg(){return fail()}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||!q.standardUses[source.Type][actual]{return fail()}
    if err=s.checkExternalInstance(i);err!=nil{return out,err}
    sig:=typedIRStockCallableSignature(p.Types[i.Type].Go)
    original,_:=fn.Type().(*types.Signature)
    if sig==nil||original==nil||!typedIRStockBoundSignatureMatches(original,sig)||
        len(i.Inputs)!=sig.Params().Len()||sig.Results().Len()!=1{return fail()}
    for j,id:=range i.Inputs{
        t,err:=irInterfaceValueType(p,f,id);if err!=nil{return out,err}
        if !types.Identical(t,sig.Params().At(j).Type()){return fail()}
    }
    if len(i.Results)==1{
        t,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return out,err}
        if !types.Identical(t,sig.Results().At(0).Type()){return fail()}
    }
    // Common instance lowering preserves the checked source Ellipsis
    // bit even after reducing the evaluated operands to the final slice
    // formal. Admit that bit only for canonical Join's single []error
    // argument and an actual ordinary source spread at this exact site.
    if i.Ellipsis{
        if source.Info==nil||!sig.Variadic()||len(i.Inputs)!=1||i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
        file:=p.Files[i.Span.File]
        if file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=i.Span.File{return fail()}
        // Locate the unique checked physical source expression first.
        // The shared source-owner verifier below restricts it to the
        // actual ordinary frame: declaration, InitOrder RHS, literal
        // closure or synthetic range callback's key/value/body roots.
        // Looking only in f.Body loses valid initializer/range targets.
        var call *ast.CallExpr
        count:=0
        ast.Inspect(file.AST,func(n ast.Node)bool{
            candidate,ok:=n.(*ast.CallExpr)
            if ok&&p.SpanNode(candidate)==i.Span{call=candidate;count++}
            return true
        })
        if count!=1||call==nil||!call.Ellipsis.IsValid()||len(call.Args)!=1{return fail()}
        checked,parent:=typedIRMethodSiteSourceOwner(s.bindings,f,call)
        if checked!=source||parent==nil||parent!=s.bindings.Graph.Instance(f.Instance){return fail()}
        ref,ok:=s.bindings.Graph.Resolve(f.Instance,call.Fun)
        if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=fn||ref.Instance!=i.Instance||
            ref.ReceiverMode!=typedIRNoReceiver||ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
            !typedIRStockBoundSignatureMatches(ref.Signature,sig){
            return fail()
        }
        actualType:=source.Info.TypeOf(call.Args[0])
        if actualType==nil{return fail()}
        instantiated,e:=s.bindings.Graph.ActualType(f.Instance,actualType)
        if e!=nil||instantiated==nil||!types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Universe.Lookup("error").Type()))||
            !types.AssignableTo(instantiated,sig.Params().At(0).Type()){
            return fail()
        }
    }
    plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return out,err}
    if plan==nil||plan.kind!=typedIRStdErrorJoin&&plan.unwrapMethod==0{return fail()}
    wrap:=-1
    var ordinaryWrap *typedIROrdinaryImmutableErrorWrap
    switch plan.kind{
    case typedIRStdErrorJoin:
        if len(i.Inputs)!=1||plan.errorMethod==0||plan.unwrapManyMethod==0{return fail()}
    case typedIRStdErrorUnwrap:
        if len(i.Inputs)!=1{return fail()}
    case typedIRStdErrorIs:
        if len(i.Inputs)!=2||plan.isMethod==0||plan.unwrapManyMethod==0{return fail()}
    case typedIRStdErrorf:
        if len(i.Inputs)!=2{return fail()}
        key:=typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
        if _,ok:=q.fmtPieces[key];!ok{return fail()}
        var ok bool
        wrap,ok=q.errorfWraps[key]
        if !ok||wrap< -1{return fail()}
        ordinaryWrap=q.ordinaryErrorWraps[key]
        if ordinaryWrap!=nil&&(wrap<0||ordinaryWrap.wrapped!=wrap||ordinaryWrap.root==nil){return fail()}
        if wrap>=0&&typedIRSameInitOrderedErrorWrapScope(p,f){
            if err:=typedIRRecheckSameInitErrorWrapLoads(q,f,i);err!=nil{return out,err}
        }
    default:return fail()
    }
    stored:=i
    stored.Inputs=append([]IRValueID(nil),i.Inputs...)
    stored.Results=append([]IRValueID(nil),i.Results...)
    return typedIRErrorWrappingSite{function:f,block:block,index:index,original:stored,kind:plan.kind,
        owner:actual,wrapped:wrap,errorMethod:plan.errorMethod,unwrapMethod:plan.unwrapMethod,isMethod:plan.isMethod,unwrapManyMethod:plan.unwrapManyMethod,ordinaryWrap:ordinaryWrap},nil
}

// Each operation is authenticated against the same final checked stock
// transaction. The fmt/error packages already have ordinary provider
// startup custody; these selected physical inventories only establish
// the additional actual constructor/Unwrap/Is source, not new package-wide
// callable or state permissions.
func prepareTypedIRErrorWrapping(s *preparedTypedIRStock)(*preparedTypedIRErrorWrapping,error){
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||s.bindings==nil||
        s.bindings.Program!=s.program||s.bindings.Graph==nil||s.profile==nil||s.program.StockProfile!=s.profile{
        return nil,fmt.Errorf("missing actual typed error wrapping transaction")
    }
    p,q:=s.program,s.owner
    out:=&preparedTypedIRErrorWrapping{stock:s,inventory:map[string]*typedIRStockInventoryReceipt{}}
    needed:=map[string]bool{}
    errorf:=0
    var many typedIRMethodID
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0{return nil,fmt.Errorf("missing actual error wrapping source body")}
        for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
            if !typedIRErrorWrappingCandidate(p,i.Symbol){continue}
            site,err:=s.errorWrappingSite(f,b.ID,j,i);if err!=nil{return nil,err}
            out.sites=append(out.sites,site)
            needed["errors"]=true
            if site.kind==typedIRStdErrorIs{
                if many!=0&&many!=site.unwrapManyMethod{return nil,fmt.Errorf("different actual errors.Is multi-unwrap method identity")}
                many=site.unwrapManyMethod
            }
            if site.kind==typedIRStdErrorf{
                errorf++
                needed["fmt"]=true
                needed["internal/stringslite"]=true
            }
        }}
    }
    if len(q.errorfWraps)!=errorf{return nil,fmt.Errorf("different actual fmt.Errorf format proof census")}
    if needed["fmt"]{
        meta,ok:=s.profile.packages["fmt"]
        if !ok{return nil,fmt.Errorf("missing selected fmt.Errorf dependency metadata")}
        found:=map[string]bool{}
        for _,dep:=range meta.Imports{found[dep]=true}
        if !found["errors"]||!found["internal/stringslite"]{return nil,fmt.Errorf("missing actual fmt.Errorf stock source dependency")}
    }
    for _,path:=range []string{"fmt","errors","internal/stringslite"}{
        if !needed[path]{continue}
        spec,ok:=typedIRErrorWrappingInventory(path);if !ok{return nil,fmt.Errorf("missing actual stock error wrapping inventory")}
        inv,err:=authenticateTypedIRStockInventory(s.profile,spec);if err!=nil{return nil,err}
        out.inventory[path]=inv
    }
    if many!=0{
        if err:=s.checkErrorIsSingleUnwrapDomain(many);err!=nil{return nil,err}
        source,err:=authenticateTypedIRErrorIsComparableSource(s.profile);if err!=nil{return nil,err}
        out.comparableSource=source
    }
    return out,nil
}

func(a typedIRErrorWrappingSite) same(b typedIRErrorWrappingSite)bool{
    return a.function==b.function&&a.block==b.block&&a.index==b.index&&a.kind==b.kind&&
        a.owner==b.owner&&a.wrapped==b.wrapped&&a.errorMethod==b.errorMethod&&a.unwrapMethod==b.unwrapMethod&&a.isMethod==b.isMethod&&
        a.unwrapManyMethod==b.unwrapManyMethod&&a.ordinaryWrap==b.ordinaryWrap&&typedIRSamePushCall(a.original,b.original)
}

func(p *preparedTypedIRErrorWrapping) owns(s *preparedTypedIRStock,f *IRFunction,i IRInstr)bool{
    if p==nil||p.stock!=s||s==nil||!s.matches(s.program,s.owner){return false}
    found:=0
    for _,site:=range p.sites{
        if site.function!=f||!typedIRSamePushCall(site.original,i){continue}
        now,err:=s.errorWrappingSite(f,site.block,site.index,i)
        if err!=nil||!site.same(now){return false}
        if site.kind==typedIRStdErrorIs&&p.comparableSource==nil{return false}
        if site.ordinaryWrap!=nil&&p.ordinaryConstructors==nil{return false}
        found++
    }
    return found==1
}
func(p *preparedTypedIRErrorWrapping) revalidate(s *preparedTypedIRStock)error{
    if p==nil||p.stock!=s||s==nil||!s.matches(s.program,s.owner){return fmt.Errorf("different actual final error wrapping transaction")}
    now,err:=prepareTypedIRErrorWrapping(s);if err!=nil{return err}
    if err=now.sealOrdinaryImmutableErrorWraps(s);err!=nil{return err}
    if (p.ordinaryConstructors==nil)!=(now.ordinaryConstructors==nil){return fmt.Errorf("different final ordinary immutable error constructor scope")}
    if p.ordinaryConstructors!=nil{if err=p.ordinaryConstructors.revalidate(s);err!=nil{return err}}
    if len(now.sites)!=len(p.sites)||len(now.inventory)!=len(p.inventory){return fmt.Errorf("different final error wrapping scope")}
    for j,site:=range p.sites{if !site.same(now.sites[j]){return fmt.Errorf("different final error wrapping site")}}
    for path,inv:=range p.inventory{
        if fresh:=now.inventory[path];fresh==nil||!inv.same(fresh){return fmt.Errorf("different final error wrapping stock inventory")}
    }
    if (p.comparableSource==nil)!=(now.comparableSource==nil)||
        p.comparableSource!=nil&&!p.comparableSource.same(now.comparableSource){
        return fmt.Errorf("different final errors.Is defining source receipt")
    }
    return nil
}
