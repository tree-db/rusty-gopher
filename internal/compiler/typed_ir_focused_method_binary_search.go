package compiler

// Report-only private method's direct canonical BinarySearch boundary.
// No ordinary statement, startup event, registry or project is admitted.
import (
    "fmt"
    "go/ast"
    "go/types"
)

type typedIRFocusedMethodBinarySearch struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    frame *IRFunction
    root *typedIRArchiveFocusDecl
    scope *typedIRArchiveFocusLocalScope
    profile *typedIRStockProfile
    loader *typedIRLoader
    source *ast.CallExpr
    field *ast.SelectorExpr
    target *ast.Ident
    fieldObject *types.Var
    targetObject *types.Var
    block IRBlockID
    index int
    symbol IRSymbolID
    instance IRInstanceID
    inputs,results [2]IRValueID
    plan typedIRSlicesSortCall
    slicesInventory,cmpInventory *typedIRStockInventoryReceipt
    sourceSHA string
    rendered bool
}

// Select only actual package metadata already held by the authenticated
// archive loader. Optional absence is not a grant to an opaque call.
func typedIRFocusedMethodSearchProfile(env typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage)*typedIRStockProfile{
    if !typedIRDependencyCapsuleProfile(env){return nil}
    next:=&typedIRStockProfile{GoRoot:env.GOROOT,GoVersion:env.GOVERSION,GoOS:env.GOOS,GoArch:env.GOARCH,
        GoFlags:env.GOFLAGS,GoAMD64:env.GOAMD64,GoExperiment:env.GOEXPERIMENT,
        packages:map[string]GoPackage{},compiledGoFiles:map[string][]string{}}
    for _,name:=range []string{"slices","cmp"}{
        row,ok:=rows[name]
        if !ok||!row.Standard||!row.Goroot||row.ImportPath!=name{return nil}
        next.packages[name]=row.GoPackage
        next.compiledGoFiles[name]=append([]string(nil),row.CompiledGoFiles...)
    }
    return next
}

func prepareTypedIRFocusedMethodBinarySearch(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,l *typedIRLoader,profile *typedIRStockProfile)(*typedIRFocusedMethodBinarySearch,error){
    fail:=func(reason string)(*typedIRFocusedMethodBinarySearch,error){return nil,fmt.Errorf("private focused BinarySearch: %s",reason)}
    if p==nil||b==nil||f==nil||root==nil||scope==nil||l==nil||profile==nil||
        !scope.matchesBoundMethod(p,b,root.origin)||p.Function(f.Symbol)!=f||p.StockProfile!=nil||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.decl==nil||root.decl.Body==nil||
        root.row.End<=root.row.Start||root.row.End-root.row.Start>64<<10||len(f.Blocks)>257||
        len(f.Values)>8193||len(f.Places)>8193{return fail("different exact bounded private receiver frame")}
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    if err!=nil||owner==nil||sig.Recv()==nil||f.Receiver==0||int(f.Receiver)>=len(p.Symbols)||
        p.Symbols[f.Receiver].Object!=sig.Recv(){return fail("different checked receiver")}
    var call IRInstr
    var blockID IRBlockID
    callIndex:=-1
    type produced struct{block IRBlockID;index int;op IRInstr}
    producers:=map[IRValueID]produced{}
    count:=0
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            count++;if count>8192{return fail("function instruction extent")}
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values){return fail("different actual result identity")}
                if _,exists:=producers[id];exists{return fail("duplicate actual result producer")}
                producers[id]=produced{block.ID,j,op}
            }
            if op.Op!=IRCall{continue}
            if callIndex>=0{return fail("more than one actual opaque physical call")}
            call,blockID,callIndex=op,block.ID,j
        }
    }
    if callIndex<0||call.Symbol==0||int(call.Symbol)>=len(p.Symbols)||
        call.Callee!=0||call.Closure!=0||call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||
        len(call.FieldPath)!=0||len(call.Places)!=0||call.Spread||call.Ellipsis||call.Token!=0||
        call.Constant!=nil||call.BoundMask!=0||len(call.CompositeKeys)!=0||len(call.SelectCases)!=0||call.SelectDefault||call.Index!=0||
        len(call.Inputs)!=2||len(call.Results)!=2||call.Span.File!=f.File||
        call.Span.Start<root.row.Start||call.Span.End<=call.Span.Start||call.Span.End>root.row.End{
        return fail("different exact direct physical opaque call")
    }
    row:=p.Symbols[call.Symbol]
    fn,ok:=row.Object.(*types.Func)
    if !ok||fn.Pkg()==nil||fn.Pkg().Path()!="slices"||fn.Name()!="BinarySearch"||
        fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||!fn.Pkg().Complete()||
        !p.StockPaths["slices"]||p.packageIDs[fn.Pkg()]!=0||row.ID!=call.Symbol||row.Kind!=IRSymbolFunc||!row.External{
        return fail("different actual canonical external declaration")
    }
    selected,e:=l.check("slices")
    if e!=nil||selected!=fn.Pkg(){return fail("different actual selected stock package object")}
    direct:=false
    for _,dep:=range root.owner.Type.Imports(){if dep==selected{direct=true}}
    if !direct{return fail("missing exact original direct stock import")}
    plan,e:=typedIRSlicesBinarySearchCheckedInstance(p,b,call,fn)
    if e!=nil{return nil,e}
    // First private method scope is non-nominal uint32 slice and scalar.
    // The common ordinary numeric provider remains broader and unchanged.
    if plan.basic!=types.Uint32||!types.Identical(p.Types[plan.params[0]].Go,types.NewSlice(types.Typ[types.Uint32]))||
        !types.Identical(p.Types[plan.params[1]].Go,types.Typ[types.Uint32]){
        return fail("private search requires exact []uint32 and uint32")
    }
    declSig,_:=fn.Type().(*types.Signature)
    cmpType,ok:=types.Unalias(declSig.TypeParams().At(1).Constraint()).(*types.Named)
    if !ok||cmpType.Obj().Pkg()==nil{return fail("missing checked cmp constraint owner")}
    cmp,e:=l.check("cmp")
    if e!=nil||cmp!=cmpType.Obj().Pkg()||!cmp.Complete(){return fail("different actual selected cmp constraint package")}
    if !typedIRSlicesSameType(p,call.Type,plan.signature){return fail("different physical callable type")}
    for j,id:=range call.Inputs{
        t,e:=typedIRSlicesValueType(f,id)
        if e!=nil||!typedIRSlicesSameType(p,t,plan.params[j]){return fail("different physical input type")}
    }
    for j,id:=range call.Results{
        t,e:=typedIRSlicesValueType(f,id)
        if e!=nil||t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil||
            !types.Identical(p.Types[t].Go,[]types.Type{types.Typ[types.Int],types.Typ[types.Bool]}[j]){
            return fail("different physical result type")
        }
    }

    var source *ast.CallExpr
    multiple:=false
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if x,ok:=node.(*ast.CallExpr);ok&&p.Span(f.File,x)==call.Span{
            if source!=nil{multiple=true}else{source=x}
        }
        return true
    })
    if source==nil||multiple||len(source.Args)!=2{return fail("different exact original call span")}
    info:=root.owner.Info
    obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,source.Fun)
    var id *ast.Ident
    funExpr:=ast.Unparen(source.Fun)
    switch x:=funExpr.(type){case *ast.IndexExpr:funExpr=ast.Unparen(x.X);case *ast.IndexListExpr:funExpr=ast.Unparen(x.X)}
    switch x:=funExpr.(type){case *ast.Ident:id=x;case *ast.SelectorExpr:id=x.Sel}
    if obj!=fn||sel!=nil||!generic||id==nil||kind!="direct_function"||info.Uses[id]!=fn{return fail("different exact checked source callable")}
    actualInst,ok:=info.Instances[id]
    instance:=b.Graph.Instance(call.Instance)
    if !ok||instance==nil||actualInst.TypeArgs==nil||actualInst.TypeArgs.Len()!=2||len(instance.Args)!=2||
        !types.Identical(actualInst.Type,instance.Signature)||!types.Identical(info.TypeOf(source.Fun),instance.Signature){
        return fail("different source concrete instance")
    }
    for j,arg:=range instance.Args{if !types.Identical(actualInst.TypeArgs.At(j),arg){return fail("different source generic argument")}}
    field,ok:=ast.Unparen(source.Args[0]).(*ast.SelectorExpr)
    if !ok{return fail("first operand is not exact checked receiver slice field")}
    selection:=info.Selections[field]
    receiver,ok:=ast.Unparen(field.X).(*ast.Ident)
    if !ok||info.Uses[receiver]!=sig.Recv()||selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||
        !types.Identical(selection.Recv(),sig.Recv().Type()){return fail("different original receiver field selection")}
    fieldObject,ok:=selection.Obj().(*types.Var)
    if !ok||info.Uses[field.Sel]!=fieldObject||!types.Identical(fieldObject.Type(),p.Types[plan.params[0]].Go){
        return fail("different checked field object/type")
    }
    target,ok:=ast.Unparen(source.Args[1]).(*ast.Ident)
    if !ok{return fail("second operand is not exact checked scalar formal")}
    targetObject,ok:=info.Uses[target].(*types.Var)
    targetSymbol:=IRSymbolID(0)
    if !ok||!types.Identical(targetObject.Type(),p.Types[plan.params[1]].Go){return fail("different original scalar formal")}
    for j:=0;j<sig.Params().Len();j++{if sig.Params().At(j)==targetObject&&j<len(f.Params){targetSymbol=f.Params[j]}}
    if targetSymbol==0||int(targetSymbol)>=len(p.Symbols)||p.Symbols[targetSymbol].Object!=targetObject{return fail("different actual scalar formal slot")}
    getLoad:=func(id IRValueID,span IRSpan,before int)(IRPlace,bool){
        prod,ok:=producers[id]
        if !ok||prod.block!=blockID||prod.index>=before||prod.op.Op!=IRLoad||
            prod.op.Span!=span||len(prod.op.Results)!=1||prod.op.Results[0]!=id||
            len(prod.op.Places)!=1||prod.op.Places[0]==0||int(prod.op.Places[0])>=len(f.Places){return IRPlace{},false}
        return f.Places[prod.op.Places[0]],true
    }
    fieldPlace,ok:=getLoad(call.Inputs[0],p.Span(f.File,field),callIndex)
    if !ok||fieldPlace.Kind!=IRPlaceField||len(fieldPlace.Field)!=1||fieldPlace.Field[0]!=selection.Index()[0]||
        fieldPlace.Parent==0||int(fieldPlace.Parent)>=len(f.Places)||fieldPlace.Base!=0||
        fieldPlace.Type==0||!typedIRSlicesSameType(p,fieldPlace.Type,plan.params[0]){
        return fail("different actual receiver slice argument load")
    }
    parent:=f.Places[fieldPlace.Parent]
    baseProd,ok:=producers[parent.Base]
    if parent.Kind!=IRPlaceDeref||parent.Parent!=0||parent.Type==0||int(parent.Type)>=len(p.Types)||
        !types.Identical(p.Types[parent.Type].Go,owner)||!ok||baseProd.block!=blockID||
        baseProd.index>=producers[call.Inputs[0]].index{
        return fail("different actual receiver dereference")
    }
    receiverPlace,ok:=getLoad(parent.Base,p.Span(f.File,receiver),producers[call.Inputs[0]].index)
    if !ok||receiverPlace.Kind!=IRPlaceSymbol||receiverPlace.Symbol!=f.Receiver||
        receiverPlace.Type!=p.Symbols[f.Receiver].Type{return fail("different actual receiver symbol load")}
    targetPlace,ok:=getLoad(call.Inputs[1],p.Span(f.File,target),callIndex)
    if !ok||targetPlace.Kind!=IRPlaceSymbol||targetPlace.Symbol!=targetSymbol||
        targetPlace.Type!=p.Symbols[targetSymbol].Type{return fail("different actual scalar target symbol load")}

    // Reuse the existing complete production stock source inventory and
    // independently pinned Go source/license checks. Nothing is prepared
    // for ordinary imports or initialization.
    spec,ok:=typedIRPushIterSpec("slices")
    if !ok||spec.path!="slices"||spec.name!="slices"||len(spec.selected)!=5||len(spec.sources)!=5{return fail("missing canonical pinned slices inventory")}
    slices,e:=authenticateTypedIRStockInventory(profile,spec)
    if e!=nil{return nil,e}
    if e=typedIRPinSlicesEqualSource(profile.GoRoot,profile.GoVersion);e!=nil{return nil,e}
    cmpInventory,e:=authenticateTypedIRStockInventory(profile,typedIRStockCmpSourceSpec())
    if e!=nil{return nil,e}
    if len(root.raw.raw)>8<<20||root.fileSHA!=externalSHA(root.raw.raw)||call.Span.End>len(root.raw.raw){
        return fail("different original physical source bytes")
    }
    return &typedIRFocusedMethodBinarySearch{program:p,bindings:b,frame:f,root:root,scope:scope,
        profile:profile,loader:l,source:source,field:field,target:target,fieldObject:fieldObject,targetObject:targetObject,
        block:blockID,index:callIndex,symbol:call.Symbol,instance:call.Instance,
        inputs:[2]IRValueID{call.Inputs[0],call.Inputs[1]},results:[2]IRValueID{call.Results[0],call.Results[1]},
        plan:plan,slicesInventory:slices,cmpInventory:cmpInventory,
        sourceSHA:externalSHA(root.raw.raw[call.Span.Start:call.Span.End])},nil
}

func(c *typedIRFocusedMethodBinarySearch) recheck()error{
    if c==nil{return fmt.Errorf("missing private focused BinarySearch capability")}
    next,err:=prepareTypedIRFocusedMethodBinarySearch(c.program,c.bindings,c.frame,c.root,c.scope,c.loader,c.profile)
    if err!=nil{return err}
    if next.source!=c.source||next.field!=c.field||next.target!=c.target||next.fieldObject!=c.fieldObject||
        next.targetObject!=c.targetObject||next.block!=c.block||next.index!=c.index||next.symbol!=c.symbol||
        next.instance!=c.instance||next.inputs!=c.inputs||next.results!=c.results||next.plan!=c.plan||
        next.sourceSHA!=c.sourceSHA||!next.slicesInventory.same(c.slicesInventory)||!next.cmpInventory.same(c.cmpInventory){
        return fmt.Errorf("different final private focused BinarySearch source or physical call custody")
    }
    return nil
}

// This explicit private capability is dispatched only by N's sealed
// focused method emitter. No ordinary stock planner is created.
func(c *typedIRFocusedMethodBinarySearch) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if c==nil||i.Op!=IRCall{return "",false,nil}
    if c.rendered||e.p!=c.program||e.fn!=c.frame||e.block!=c.block||e.instructionIndex!=c.index||
        i.Symbol!=c.symbol||i.Instance!=c.instance||len(i.Inputs)!=2||len(i.Results)!=2||
        i.Inputs[0]!=c.inputs[0]||i.Inputs[1]!=c.inputs[1]||i.Results[0]!=c.results[0]||i.Results[1]!=c.results[1]{
        return "",true,fmt.Errorf("different private focused BinarySearch render site")
    }
    if err:=c.recheck();err!=nil{return "",true,err}
    args:=[]string{"("+e.value(i.Inputs[0])+").clone()","("+e.value(i.Inputs[1])+").clone()"}
    expr,err:=typedIRSlicesBinarySearchExpr(c.plan,args)
    if err!=nil{return "",true,err}
    code,err:=e.callableAssign(i,expr)
    if err==nil{c.rendered=true}
    return code,true,err
}
