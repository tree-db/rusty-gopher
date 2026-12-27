package compiler

// Explicit report-only pointer-method fragment with a single
// independently authenticated canonical BinarySearch call and read-only
// checked uint32 slice/map membership. Separate from no-stock alias
// methods and from the ordinary compiler's project/startup route.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRFocusedMethodStockSearchReceipt struct{
    Function string `json:"function"`
    Signature string `json:"signature"`
    TypeArguments []string `json:"type_arguments"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Inputs [2]IRValueID `json:"inputs"`
    Results [2]IRValueID `json:"results"`
    CallSpan IRSpan `json:"source_call_span"`
    SourceSHA256 string `json:"source_call_sha256"`
    ReceiverField string `json:"receiver_field"`
    ScalarFormal string `json:"scalar_formal"`
    GoVersion string `json:"go_version"`
    SlicesSources map[string]string `json:"slices_sources"`
    CmpSources map[string]string `json:"cmp_sources"`
    GoLicenseSHA256 string `json:"go_license_sha256"`
}
type typedIRFocusedLocalSearchMethodFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    typedIRFocusedMethodFragmentRenderData
    StockSearch typedIRFocusedMethodStockSearchReceipt `json:"stock_search"`
    MetadataOnlyTypes []typedIRFocusedMethodFragmentMetadataType `json:"metadata_only_types,omitempty"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

func typedIREmitFocusedLocalSearchMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    local *typedIRArchiveDiagnosticLocalBodyReport,profile *typedIRStockProfile,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalSearchMethodFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalSearchMethodFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused search method fragment: %s",reason)}
    if budget==nil||p==nil||p.Compiler==nil||l==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||
        scope==nil||scope.program!=p||scope.root!=root||!scope.matchesBoundMethod(p,b,root.origin)||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.file==nil||root.decl==nil||root.decl.Body==nil||
        root.origin==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=1||!p.StockPaths["slices"]||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||
        f.Decl!=root.decl||f.Body!=root.decl.Body||f.Receiver==0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(b.Graph.Instances())!=2||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        local==nil||local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=1||len(local.ReturnedReceiverDescriptors)!=0||
        local.Receiver==nil||local.Receiver.Symbol!=f.Receiver||local.Blocks!=len(f.Blocks)-1||
        local.Values!=len(f.Values)-1||local.Places!=len(f.Places)-1{return fail("different exact private bool method and checked one opaque call")}
    instance:=b.Graph.Instance(f.Instance)
    if instance==nil||instance.External||instance.Origin!=root.origin||instance.Decl!=root.decl||
        b.functions[f.Instance]!=f.Symbol||!typedIRDiagnosticConcreteReceiver(p,f,instance){
        return fail("different actual root instance and pointer receiver")
    }
    sig,owner,err:=typedIRArchiveFocusLocalSignature(root)
    wantMap:=types.NewMap(types.Typ[types.Uint32],types.NewStruct(nil,nil))
    if err!=nil||owner==nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=1||len(f.Params)!=2||len(f.Results)!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Uint32])||
        !types.Identical(sig.Params().At(1).Type(),wantMap)||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){
        return fail("exact checked uint32/map[uint32]struct{} to bool method ABI")
    }
    if root.row.Role!="method"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||len(root.raw.raw)>8<<20||
        externalSHA(root.raw.raw)!=root.fileSHA{return fail("different original physical method source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return fail("same complete checked original method declaration")}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    search,err:=prepareTypedIRFocusedMethodBinarySearch(p,b,f,root,scope,l,profile)
    if err!=nil{return nil,err}
    if search.targetObject!=sig.Params().At(0)||search.instance==f.Instance{return fail("different exact actual first search formal")}
    call:=local.Calls[0]
    checkedInstance:=b.Graph.Instance(search.instance)
    if checkedInstance==nil{return fail("missing actual checked stock instance")}
    stockSignature,e:=budget.typeText(checkedInstance.Signature);if e!=nil{return nil,e}
    physical:=f.Blocks[search.block].Instrs[search.index]
    if call.Instance!=search.instance||len(call.TypeArgs)!=2||call.TypeArgs[0]!="[]uint32"||call.TypeArgs[1]!="uint32"||
        call.Site.Owner!=root.row.ID||call.Site.Kind!="opaque_callable"||call.Site.Invocation!="call"||
        call.Site.Package!="slices"||call.Site.Name!="BinarySearch"||!call.Site.Generic||
        call.Site.Start!=physical.Span.Start||call.Site.End!=physical.Span.End||call.Site.SHA256!=search.sourceSHA||
        call.Signature!=stockSignature||
        len(call.Inputs)!=2||call.Inputs[0]!="[]uint32"||call.Inputs[1]!="uint32"||
        len(call.Results)!=2||call.Results[0]!="int"||call.Results[1]!="bool"{
        return fail("different actual checked opaque instance receipt")
    }
    metadata:=[]typedIRFocusedMethodFragmentMetadataType{}
    if err=typedIRFocusedMethodSearchDataTypes(l,entries,p,f,root,sig.Recv().Type(),f.Signature,&metadata,search,sig.Params().At(1));err!=nil{return nil,err}
    // Independently authenticate the original checked slice range and
    // map membership pseudo-place. Ordinary lower/verify owns CFG
    // semantics; this capability grants only these read-only operations.
    info:=root.owner.Info
    var sourceRange *ast.RangeStmt
    var sourceIndex *ast.IndexExpr
    multiple:=false
    callee:=ast.Unparen(search.source.Fun)
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        // The actual authenticated generic call's explicit type argument
        // wrapper is not a runtime index. Skip only that checked callee
        // syntax; every other actual runtime index remains in the census.
        if node==callee{
            switch node.(type){case *ast.IndexExpr,*ast.IndexListExpr:return false}
        }
        switch x:=node.(type){
        case *ast.RangeStmt:
            if sourceRange!=nil{multiple=true}else{sourceRange=x}
        case *ast.IndexExpr:
            if sourceIndex!=nil{multiple=true}else{sourceIndex=x}
        }
        return true
    })
    if multiple||sourceRange==nil||sourceIndex==nil||sourceRange.Tok!=token.DEFINE{return fail("one checked local slice range and map index")}
    rangeField,ok:=ast.Unparen(sourceRange.X).(*ast.SelectorExpr)
    rangeVar,ok2:=sourceRange.Value.(*ast.Ident)
    blank,ok3:=sourceRange.Key.(*ast.Ident)
    if !ok||!ok2||!ok3||blank.Name!="_"||rangeVar.Name=="_"{return fail("different checked value range binding")}
    selection:=info.Selections[rangeField]
    recv,ok:=ast.Unparen(rangeField.X).(*ast.Ident)
    variable,ok2:=info.Defs[rangeVar].(*types.Var)
    mapID,ok3:=ast.Unparen(sourceIndex.X).(*ast.Ident)
    keyID,ok4:=ast.Unparen(sourceIndex.Index).(*ast.Ident)
    if !ok||info.Uses[recv]!=sig.Recv()||selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=search.fieldObject||
        len(selection.Index())!=1||!ok2||variable==nil||!types.Identical(variable.Type(),types.Typ[types.Uint32])||
        !ok3||!ok4||info.Uses[mapID]!=sig.Params().At(1)||info.Uses[keyID]!=variable{
        return fail("different checked receiver field range and key/map operands")
    }
    // Ordinary concrete lowering interns lexical variables in the
    // already bound instance-local table, not the global object table.
    // Read the existing exact slot only; do not create a missing symbol.
    keySymbol:=b.locals[f.Instance][variable]
    if keySymbol==0||int(keySymbol)>=len(p.Symbols){return fail("different checked range local slot")}
    keyRow:=p.Symbols[keySymbol]
    keyCount:=0
    for _,id:=range f.Locals{if id==keySymbol{keyCount++}}
    if keyRow.ID!=keySymbol||keyRow.Object!=variable||keyRow.Kind!=IRSymbolVar||keyRow.Package!=f.Package||
        keyRow.Global||keyRow.External||keyRow.Type==0||int(keyRow.Type)>=len(p.Types)||p.Types[keyRow.Type].Go==nil||
        !types.Identical(p.Types[keyRow.Type].Go,variable.Type())||keyCount!=1{return fail("different checked range local slot")}
    type producer struct{block IRBlockID;index int;op IRInstr}
    producers:=map[IRValueID]producer{}
    var rangeInit,rangeNext,mapLookup IRInstr
    countInit,countNext,countLookup,actualCount:=0,0,0,0
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            actualCount++
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRConvert,IRLen,IRBinary,IRIsNil,IRCall:
            case IRRangeInit:rangeInit=op;countInit++
            case IRRangeNext:rangeNext=op;countNext++
            case IRMapLookup:mapLookup=op;countLookup++
            default:return fail("unproved actual method physical operation")
            }
            if op.Op==IRStore{
                if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||len(op.Inputs)!=1{return fail("different private method store")}
                place:=f.Places[op.Places[0]]
                if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
                    place.Symbol==f.Receiver||place.Symbol==f.Params[0]||place.Symbol==f.Params[1]||
                    p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External{return fail("method acquired nonlocal or projected mutation")}
            }
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values){return fail("different private actual value identity")}
                if _,exists:=producers[id];exists{return fail("different actual value producer")}
                producers[id]=producer{block.ID,j,op}
            }
        }
    }
    if actualCount!=local.Instructions||countInit!=1||countNext!=1||countLookup!=1{return fail("different complete physical range/map census")}
    if len(rangeInit.Inputs)!=1||len(rangeInit.Results)!=1||len(rangeNext.Inputs)!=1||rangeNext.Inputs[0]!=rangeInit.Results[0]||
        rangeNext.Index!=2||len(rangeNext.Results)!=3||rangeNext.Type==0||int(rangeNext.Type)>=len(p.Types){
        return fail("different actual sampled range state")
    }
    state:=p.Types[rangeNext.Type]
    if state.Kind!=IRTypeRangeState||state.RangeSource==0||int(state.RangeSource)>=len(p.Types)||
        !types.Identical(p.Types[state.RangeSource].Go,types.NewSlice(types.Typ[types.Uint32]))||
        state.RangeKey==0||int(state.RangeKey)>=len(p.Types)||!types.Identical(p.Types[state.RangeKey].Go,types.Typ[types.Int])||
        state.RangeValue==0||int(state.RangeValue)>=len(p.Types)||!types.Identical(p.Types[state.RangeValue].Go,types.Typ[types.Uint32]){
        return fail("different exact checked slice range state components")
    }
    readPlace:=func(id IRValueID)(IRPlace,bool){
        prod,ok:=producers[id]
        if !ok||prod.op.Op!=IRLoad||len(prod.op.Places)!=1||prod.op.Places[0]==0||int(prod.op.Places[0])>=len(f.Places){return IRPlace{},false}
        return f.Places[prod.op.Places[0]],true
    }
    fieldPlace,ok:=readPlace(rangeInit.Inputs[0])
    if !ok||fieldPlace.Kind!=IRPlaceField||fieldPlace.Span!=p.Span(f.File,rangeField)||
        len(fieldPlace.Field)!=1||fieldPlace.Field[0]!=selection.Index()[0]||fieldPlace.Parent==0||
        int(fieldPlace.Parent)>=len(f.Places)||fieldPlace.Base!=0{return fail("different actual sampled receiver range field")}
    parent:=f.Places[fieldPlace.Parent]
    recvPlace,ok:=readPlace(parent.Base)
    if parent.Kind!=IRPlaceDeref||parent.Parent!=0||!ok||recvPlace.Kind!=IRPlaceSymbol||recvPlace.Symbol!=f.Receiver{
        return fail("different actual sampled receiver range root")
    }
    rangeStores:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRStore{continue}
        // The complete store census above authenticated every store's
        // physical shape. Count every store to this exact checked local
        // slot, not just stores already fed by the range value.
        place:=f.Places[op.Places[0]]
        keyTarget:=place.Kind==IRPlaceSymbol&&place.Symbol==keySymbol
        rangeValue:=op.Inputs[0]==rangeNext.Results[2]
        if !keyTarget&&!rangeValue{continue}
        if !keyTarget||!rangeValue{return fail("different actual range key slot write")}
        rangeStores++
    }}
    if rangeStores!=1{return fail("different unique local range value store")}
    if len(mapLookup.Places)!=1||mapLookup.Places[0]==0||int(mapLookup.Places[0])>=len(f.Places)||len(mapLookup.Results)!=2{
        return fail("different actual comma-ok map lookup")}
    mapPlace:=f.Places[mapLookup.Places[0]]
    if mapPlace.Kind!=IRPlaceIndex||mapPlace.Parent!=0||mapPlace.Span!=p.Span(f.File,sourceIndex){
        return fail("different checked map pseudo-place")
    }
    mapSlot,ok:=readPlace(mapPlace.Base)
    keySlot,ok2:=readPlace(mapPlace.Index)
    if !ok||!ok2||mapSlot.Kind!=IRPlaceSymbol||mapSlot.Symbol!=f.Params[1]||keySlot.Kind!=IRPlaceSymbol||keySlot.Symbol!=keySymbol{
        return fail("different exact evaluated map and range key slot loads")
    }
    if !types.Identical(p.Types[f.Values[mapLookup.Results[1]].Type].Go,types.Typ[types.Bool]){
        return fail("different exact comma-ok boolean result")
    }
    for _,place:=range f.Places[1:]{
        if place.Kind==IRPlaceSymbol&&(place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
            p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External){return fail("different private method local symbol storage")}
    }
    data,err:=typedIRRenderFocusedMethodFragment(l,p,f,root,row,search,metadata,budget)
    if err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    stockSpec,_:=typedIRPushIterSpec("slices")
    cmpSpec:=typedIRStockCmpSourceSpec()
    stock:=typedIRFocusedMethodStockSearchReceipt{Function:"slices.BinarySearch",
        Signature:stockSignature,
        TypeArguments:[]string{"[]uint32","uint32"},Instance:search.instance,Symbol:search.symbol,
        Block:search.block,Instruction:search.index,Inputs:search.inputs,Results:search.results,
        CallSpan:f.Blocks[search.block].Instrs[search.index].Span,SourceSHA256:search.sourceSHA,
        ReceiverField:search.fieldObject.Name(),ScalarFormal:search.targetObject.Name(),
        GoVersion:profile.GoVersion,SlicesSources:stockSpec.sources,CmpSources:cmpSpec.sources,
        GoLicenseSHA256:externalSHA(typedIRSlicesEqualLicense)}
    return &typedIRFocusedLocalSearchMethodFragmentReceipt{Declaration:row,typedIRFocusedMethodFragmentRenderData:*data,StockSearch:stock,MetadataOnlyTypes:metadata},nil
}

func typedIRObserveFocusedLocalSearchMethodFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,scope *typedIRArchiveFocusLocalScope,
    local *typedIRArchiveDiagnosticLocalBodyReport,profile *typedIRStockProfile,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private focused search method fragment renderer interrupted")}}()
    if budget==nil||profile==nil{return refuse("missing actual private search method profile and receipt budget")}
    receipt,err:=typedIREmitFocusedLocalSearchMethodFragment(l,entries,p,b,f,root,scope,local,profile,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private search method receipt")}
    // Shared renderer already charged exact ABI/record/assets/metadata receipts.
    stock:=receipt.StockSearch
    if err=budget.spendReceipt(1,stock.Function,stock.Signature,stock.SourceSHA256,stock.ReceiverField,stock.ScalarFormal,
        stock.GoVersion,stock.GoLicenseSHA256);err!=nil{return refuse(err.Error())}
    for _,arg:=range stock.TypeArguments{if err=budget.spendReceipt(0,arg);err!=nil{return refuse(err.Error())}}
    for _,sources:=range []map[string]string{stock.SlicesSources,stock.CmpSources}{
        for path,hash:=range sources{if err=budget.spendReceipt(1,path,hash);err!=nil{return refuse(err.Error())}}
    }
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",SearchMethodReceipt:receipt}
}
