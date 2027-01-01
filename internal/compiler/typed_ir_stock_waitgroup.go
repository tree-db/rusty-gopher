package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
)

// The initial WaitGroup owner is one private zero-declared global and
// one bounded batch of direct worker launches. The actual Go receiver
// identity is shared, never a copied Go record or an ordinary Rc Place.
// No other sync type, operation, alias, retained callable or lifetime
// gains authority from this receipt.
type typedIRWaitGroupUse struct{
    source *ast.CallExpr
    deferred *ast.DeferStmt // actual literal worker registration, nil for immediate use
    selector *ast.SelectorExpr
    receiver *ast.Ident
    method *types.Func
    owner *IRFunction
}
type typedIRWaitGroupSite struct{
    kind string
    use *typedIRWaitGroupUse
    op IRInstr
    rootPlace IRPlace
}
type typedIRWaitGroupProvider struct{
    transaction *preparedTypedIRStock
    stock, source *types.Package
    root IRSymbolID
    // A local receipt owns exactly one lexical root and one checked
    // formal per direct worker. The original global profile has nil maps.
    local bool
    literal bool // exclusive local literal capture batch, not direct pointer workers
    deferredLiteral bool // every worker registers its same-root Done once
    localFormals map[*IRFunction]IRSymbolID
    localSpawnArgs map[typedIRRecoverSite]int
    localInit map[typedIRRecoverSite]IRInstr
    record *types.Named
    pointer *types.Pointer
    entry *IRFunction
    workers map[*IRFunction]bool
    sites map[typedIRRecoverSite]typedIRWaitGroupSite
    spawns map[typedIRRecoverSite]IRInstr
}

func typedIRWaitGroupSourceProfile(profile *typedIRStockProfile,sourcePath string)error{
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""{
        return fmt.Errorf("sync.WaitGroup requires actual ordinary pinned Linux/amd64 Go1.26.3 source")
    }
    for _,name:=range []string{"testing","runtime/race","runtime/cgo","runtime/asan","runtime/msan","internal/coverage/cfile"}{
        if _,ok:=profile.packages[name];ok{return fmt.Errorf("sync.WaitGroup cannot omit actual selected instrumentation")}
    }
    // A sync pool registration is inert in this sole checked source
    // owner: no other selected package can import sync and every
    // original use of its package is independently restricted below.
    // The only stock sync init actions are the pinned notifyList size
    // consistency check and registering empty-pool cleanup. The pinned
    // default target shapes in sync/runtime2.go and runtime/sema.go
    // agree; runtime/mgc.go only records/invokes the empty-pool hook.
    for path,meta:=range profile.packages{
        for _,dep:=range meta.Imports{
            if dep=="sync"&&path!=sourcePath{return fmt.Errorf("unproved selected sync startup observer: %s",path)}
        }
    }
    pins:=map[string]string{
        "waitgroup.go":"274e43a7cbc76eb0da4635a2680785200dfaf94d85e2d55cdd5122c76a4791d9",
        "pool.go":"d03a971c04ba5be782e997ba2c20e24d313f3540595b0a51b52f0081143a29c2",
        "runtime.go":"a2be85512b59e11270b099f264581343cc1589bb782e03a476102406defd5f33",
        "runtime2.go":"5bc4014718a892af6591e26e6c87105a001b7d1d1f93c3ec4c289128c80f6ba4",
        "mutex.go":"3dec4264678744c4ce15a05ba0cc88e5e8b155f071b71d74eb7ed229ca72c114",
        "cond.go":"324314fd3a484897ce540a242f9de85d00407040c8cd2ee7db5d5761f5d14d4f",
        "once.go":"3bc00bab32acd134ddf50c87fdbd1dd70502f224b7684a801a077dfe0a05eb3f",
        "oncefunc.go":"0853c1ad885c593d2810e601c495f00abe197b10d12b679f94badf3efe5fa365",
        "map.go":"ea2b7b418426ba83ed9b77c5926dcb28a6a94dc84b26ea7b581c782a36a646b4",
        "poolqueue.go":"25b900ffeb803a9ecd4c1926a5faaa3ba8d7b4adcd71bbfbd373cb8606910dae",
        "rwmutex.go":"4ecc9b2fa7771cbe37e1670e4caefd7a28939683bfe1614fcf5e9d545261d17f",
    }
    meta,err:=typedIRPrivateInitActualStockMetadata(profile,"sync","sync")
    if err!=nil{return err}
    if len(meta.GoFiles)!=len(pins)||len(meta.SFiles)+len(meta.HFiles)+len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+
        len(meta.MFiles)+len(meta.FFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0||
        len(meta.ImportMap)!=0{return fmt.Errorf("different actual selected sync source inventory")}
    dir,err:=filepath.EvalSymlinks(meta.Dir)
    if err!=nil{return err}
    selected,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles["sync"],true)
    if err!=nil||!typedIRStockInventorySameSet(selected,meta.GoFiles){return fmt.Errorf("different actual compiled sync source inventory")}
    for name,digest:=range pins{
        if !typedIRProcessExitContainsOnce(meta.GoFiles,name){return fmt.Errorf("missing actual selected sync source %s",name)}
        raw,err:=typedIRProcessExitReadFile(dir,name)
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=digest{return fmt.Errorf("different pinned sync source %s",name)}
    }
    // Complete the incremental startup dependency closure. Runtime,
    // internal/abi, internal/goarch and unsafe are pre-existing ordinary
    // process startup dependencies (not imports introduced by sync).
    // Each additional dependency is the exact selected pinned no-work
    // implementation, including the otherwise transitive atomic package.
    if !typedIRStockInventorySameSet(meta.Imports,[]string{"internal/race","internal/sync","internal/synctest","runtime","sync/atomic","unsafe"}){
        return fmt.Errorf("different actual selected sync dependency roster")
    }
    if _,err:=typedIRPrivateInitRuntimeBaselineFacts(profile);err!=nil{return err}
    runtimeMeta,err:=typedIRPrivateInitActualStockMetadata(profile,"runtime","runtime")
    if err!=nil{return err}
    if !typedIRProcessExitContainsOnce(runtimeMeta.Imports,"internal/goarch")||runtimeMeta.ImportMap["internal/goarch"]!=""&&runtimeMeta.ImportMap["internal/goarch"]!="internal/goarch"{
        return fmt.Errorf("different actual ordinary runtime goarch baseline edge")
    }
    // The already authenticated exact runtime proc.go includes this
    // direct import alongside internal/abi and unsafe.
    if _,err:=typedIRPrivateInitActualStockMetadata(profile,"internal/goarch","goarch");err!=nil{return err}
    if _,err:=typedIRPrivateInitNonraceFacts(profile);err!=nil{return err}
    for _,row:=range []struct{spec typedIRStockInventorySpec;imports []string}{
        {typedIRStockInventorySpec{path:"internal/sync",name:"sync",selected:[]string{"hashtriemap.go","mutex.go","runtime.go"},sources:map[string]string{
            "hashtriemap.go":"ac36cd5db5c5c659b17255056d88b25c132ed1550bc35c1437be70e0e7d537cc",
            "mutex.go":"0535ca03e44cb62cf3e4a511b989ffd0f08ec899d864e2a817b77c4025bec48c",
            "runtime.go":"e3445cf3a17f6b322cb3136e30a28eab7a70c0f37fac44ba5dc7912a19930a17",
        }},[]string{"internal/abi","internal/goarch","internal/race","sync/atomic","unsafe"}},
        {typedIRStockInventorySpec{path:"internal/synctest",name:"synctest",selected:[]string{"synctest.go"},sources:map[string]string{
            "synctest.go":"3291fd3debb2430be3017c9a3cd783ad4d1a2791d8b4133b473a11a29e250449",
        }},[]string{"internal/abi","unsafe"}},
    }{
        if _,err:=authenticateTypedIRStockInventory(profile,row.spec);err!=nil{return err}
        dependency:=profile.packages[row.spec.path]
        if len(dependency.ImportMap)!=0||!typedIRStockInventorySameSet(dependency.Imports,row.imports){
            return fmt.Errorf("different actual selected sync dependency edges: %s",row.spec.path)
        }
    }
    // Both the Go and independent compiled inventory must be the exact
    // four canonical atomic files even when sync/atomic is not a direct
    // source import. Its pinned assembly trampoline and selected source
    // have no additional startup action (only a blank value assertion
    // and a zero byte declaration). No other selected init can hide.
    atomicSource,err:=authenticateTypedIRAtomicUint64Source(profile)
    if err!=nil{return err}
    atomicMeta,err:=typedIRPrivateInitActualStockMetadata(profile,"sync/atomic","atomic")
    if err!=nil{return err}
    atomicExpected:=[]string{"doc.go","doc_64.go","type.go","value.go"}
    atomicCompiled,err:=typedIRStockInventoryNames(atomicSource.dir,profile.compiledGoFiles["sync/atomic"],true)
    if err!=nil||!typedIRStockInventorySameSet(atomicMeta.GoFiles,atomicExpected)||!typedIRStockInventorySameSet(atomicCompiled,atomicExpected)||
        len(atomicMeta.HFiles)!=0||len(atomicMeta.ImportMap)!=0||!typedIRStockInventorySameSet(atomicMeta.Imports,[]string{"unsafe"}){
        return fmt.Errorf("different actual selected transitive sync/atomic startup inventory")
    }
    for _,pin:=range []typedIRProcessExitSourcePin{
        {"runtime","runtime","sema.go","451de314f2db754e318c0ab7857ec3b808d604845e6306eed064a57b8b2cd52b",false},
        {"runtime","runtime","mgc.go","8ac2523177e5915edfaf4e122a903eceef08b5abd765f8d7ed96a8cc1ed3a504",false},
        {"runtime","runtime","lockrank_off.go","7939436cf311332dfaf11dad3d4ad42176e549409bd735f1c6eb2e0e264cea5a",false},
        {"runtime","runtime","runtime2.go","1aae37f643d6092ab3911ae5bf95b14941e88efc2c17609bb1db29f6c70841dd",false},
    }{if _,err:=typedIRProcessExitPinned(profile,pin);err!=nil{return err}}
    return nil
}
func(q *typedIRWaitGroupProvider) rootID(id IRSymbolID)bool{return q!=nil&&id!=0&&q.root==id}
func(q *typedIRWaitGroupProvider) workerRoot(f *IRFunction,id IRSymbolID)bool{return q.rootID(id)&&q.workers[f]}
func(q *typedIRWaitGroupProvider) owns(source,dep *types.Package)bool{return q!=nil&&source==q.source&&dep==q.stock}
func(q *typedIRWaitGroupProvider) method(obj types.Object)(string,*types.Signature,bool){
    if q==nil||obj==nil{return "",nil,false}
    fn,ok:=obj.(*types.Func)
    if !ok||fn.Origin()!=fn||fn.Pkg()!=q.stock{return "",nil,false}
    selection:=types.NewMethodSet(q.pointer).Lookup(q.stock,fn.Name())
    sig,ok:=fn.Type().(*types.Signature)
    if selection==nil||selection.Obj()!=fn||len(selection.Index())!=1||!ok||sig.Recv()==nil||
        !types.Identical(sig.Recv().Type(),q.pointer)||sig.Variadic()||sig.TypeParams().Len()!=0||
        sig.RecvTypeParams().Len()!=0||sig.Results().Len()!=0{return "",nil,false}
    switch fn.Name(){
    case "Add":if sig.Params().Len()!=1||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int]){return "",nil,false}
    case "Done","Wait":if sig.Params().Len()!=0{return "",nil,false}
    default:return "",nil,false
    }
    return fn.Name(),sig,true
}
func(q *typedIRWaitGroupProvider) value(f *IRFunction,v IRValueID,t types.Type)bool{
    actual,err:=irInterfaceValueType(q.transaction.program,f,v)
    return err==nil&&actual!=nil&&types.Identical(actual,t)
}
func(q *typedIRWaitGroupProvider) pointerType(p *IRProgram,id IRTypeID)bool{
    return q!=nil&&q.transaction.program==p&&id!=0&&int(id)<len(p.Types)&&p.Types[id].Go!=nil&&types.Identical(p.Types[id].Go,q.pointer)
}
func typedIRWaitGroupFrame(f *IRFunction)bool{
    return f!=nil&&!f.InitOwner&&f.Closure==0&&f.ManualAdapter==0&&f.localResource==nil&&f.RangeDeferOwner==0&&
        f.Decl!=nil&&f.Body==f.Decl.Body&&typedIRSharedDynamicFrameFor(f)!=nil&&len(f.Captures)==0&&len(f.CapturedCells)==0
}
func typedIRWaitGroupOnce(frame *typedIRSharedDynamicFrame,pt typedIRSharedDynamicPoint)bool{
    if frame==nil||!frame.reachable[pt.block]||!typedIRSharedDynamicNoRevisit(frame.fn,pt.block){return false}
    returns:=0
    for _,block:=range frame.fn.Blocks[1:]{
        if !frame.reachable[block.ID]||block.Term.Kind!=IRReturn{continue}
        returns++
        if !frame.pointBefore(pt,typedIRSharedDynamicPoint{block:block.ID,at:len(block.Instrs)}){return false}
    }
    return returns!=0
}

// All caller operands are bound to the actual checked global identity,
// the source immediate bound method and its unique sampled physical
// address -> MethodRef -> call. No stored receiver or callable.
func(q *typedIRWaitGroupProvider) checkedUse(f *IRFunction,u *typedIRWaitGroupUse,block IRBlockID,index int,
    uses map[IRValueID]int,placeUses map[IRPlaceID]int)(int,int,bool){
    p,b:=q.transaction.program,q.transaction.bindings
    if (!typedIRWaitGroupFrame(f)&&!q.literalFrame(f))||u==nil||u.owner!=f||block==0||int(block)>=len(f.Blocks)||index<1||index>=len(f.Blocks[block].Instrs){return 0,0,false}
    rows:=f.Blocks[block].Instrs
    address,method:=rows[index-1],rows[index]
    kind,sig,ok:=q.method(u.method)
    if !ok{return 0,0,false}
    ptrSpan:=p.SpanNode(u.selector)
    receiverType,receiverSlot,receiverOp,receiverKind:=types.Type(q.record),q.root,IRAddress,"address"
    if q.local&&!q.literal&&q.workers[f]{
        receiverType,receiverSlot,receiverOp,receiverKind=q.pointer,q.localFormals[f],IRLoad,"receiverLoad"
    }
    if receiverSlot==0||int(receiverSlot)>=len(p.Symbols){return 0,0,false}
    ref,known:=b.Graph.Resolve(f.Instance,u.selector)
    instance:=b.Graph.Instance(method.Instance)
    if !known||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin!=u.method||ref.Instance!=method.Instance||
        ref.Selection!=p.SourcePackage(f.Package).Info.Selections[u.selector]||ref.ReceiverMode!=typedIRPointerReceiver||
        ref.ReceiverBase!=u.receiver||!types.Identical(ref.ReceiverType,receiverType)||!types.Identical(ref.DeclaredReceiver,q.pointer)||
        len(ref.ReceiverPath)!=0||ref.Signature==nil||!typedIRStockBoundSignatureMatches(ref.Signature,sig)||
        instance==nil||!instance.External||instance.Origin!=u.method||b.functions[method.Instance]!=method.Symbol||
        method.Symbol==0||int(method.Symbol)>=len(p.Symbols)||p.Symbols[method.Symbol].Object!=u.method||!p.Symbols[method.Symbol].External||
        method.Op!=IRMethodRef||method.Receiver!=IRReceiverPointer||method.Span!=ptrSpan||method.Callee!=0||
        method.Closure!=0||method.DeclaringReceiver!=0||len(method.FieldPath)!=0||len(method.Places)!=0||
        len(method.Inputs)!=1||len(method.Results)!=1||method.Spread||method.Ellipsis||
        method.Type==0||int(method.Type)>=len(p.Types)||!typedIRStockBoundSignatureMatches(p.Types[method.Type].Go,sig)||
        !q.value(f,method.Results[0],types.NewSignatureType(nil,nil,nil,sig.Params(),sig.Results(),false))||
        address.Op!=receiverOp||address.Span!=ptrSpan||address.Symbol!=0||address.Instance!=0||address.Callee!=0||
        address.Closure!=0||address.Receiver!=IRReceiverNone||address.DeclaringReceiver!=0||len(address.FieldPath)!=0||
        len(address.Places)!=1||len(address.Inputs)!=0||len(address.Results)!=1||address.Spread||address.Ellipsis||
        address.Type==0||!q.pointerType(p,address.Type)||
        address.Results[0]!=method.Inputs[0]||!q.value(f,address.Results[0],q.pointer)||uses[address.Results[0]]!=1||
        uses[method.Results[0]]!=1||f.Values[address.Results[0]].Span!=ptrSpan||f.Values[method.Results[0]].Span!=ptrSpan||
        f.Values[address.Results[0]].Type!=address.Type||f.Values[method.Results[0]].Type!=method.Type{return 0,0,false}
    placeID:=address.Places[0]
    if placeID==0||int(placeID)>=len(f.Places)||placeUses[placeID]!=1{return 0,0,false}
    place:=f.Places[placeID]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=receiverSlot||place.Type!=p.Symbols[receiverSlot].Type||
        place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=p.SpanNode(u.receiver){return 0,0,false}
    callIndex:=index+1
    count:=0
    if kind=="Add"{
        callIndex++
        if callIndex>=len(rows)||len(u.source.Args)!=1{return 0,0,false}
        arg:=ast.Unparen(u.source.Args[0])
        tv:=p.SourcePackage(f.Package).Info.Types[arg]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int{return 0,0,false}
        n,exact:=constant.Int64Val(tv.Value)
        if !exact||n<1||n>64{return 0,0,false};count=int(n)
        sample:=rows[index+1]
        if sample.Op!=IRConst||sample.Span!=p.SpanNode(arg)||sample.Symbol!=0||sample.Instance!=0||sample.Callee!=0||
            len(sample.Inputs)!=0||len(sample.Places)!=0||sample.Constant==nil||sample.Constant.Kind()!=constant.Int||
            !constant.Compare(sample.Constant,token.EQL,tv.Value)||len(sample.Results)!=1||
            !q.value(f,sample.Results[0],types.Typ[types.Int])||uses[sample.Results[0]]!=1||
            f.Values[sample.Results[0]].Type!=sample.Type||f.Values[sample.Results[0]].Span!=sample.Span||
            len(rows[callIndex].Inputs)!=1||rows[callIndex].Inputs[0]!=sample.Results[0]{return 0,0,false}
    }else if len(u.source.Args)!=0{return 0,0,false}
    if callIndex>=len(rows){return 0,0,false}
    call:=rows[callIndex]
    callOp,callKind:=IRCall,"call"
    if u.deferred!=nil{
        if !q.local||!q.literal||!q.deferredLiteral||!q.workers[f]||kind!="Done"||u.deferred.Call!=u.source{return 0,0,false}
        callOp,callKind=IRDefer,"defer"
    }else if q.deferredLiteral&&q.workers[f]{return 0,0,false}
    if call.Op!=callOp||call.Callee!=method.Results[0]||call.Symbol!=0||call.Instance!=0||call.Closure!=0||
        call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||len(call.Places)!=0||
        len(call.Results)!=0||len(call.Inputs)!=sig.Params().Len()||call.Spread||call.Ellipsis||
        call.Span!=p.SpanNode(u.source)||call.Type!=method.Type{return 0,0,false}
    for at,kind:=range map[int]string{index-1:receiverKind,index:kind,callIndex:callKind}{
        k:=typedIRRecoverSite{owner:f,block:block,index:at}
        if _,exists:=q.sites[k];exists{return 0,0,false}
        q.sites[k]=typedIRWaitGroupSite{kind:kind,use:u,op:typedIRRecoverCopiedInstruction(rows[at]),rootPlace:place}
    }
    return callIndex,count,true
}

func prepareTypedIRWaitGroup(s *preparedTypedIRStock)(*typedIRWaitGroupProvider,error){
    if s==nil||s.program==nil||!s.program.StockPaths["sync"]{return nil,nil}
    p,b:=s.program,s.bindings
    bad:=func()(*typedIRWaitGroupProvider,error){return nil,fmt.Errorf("sync.WaitGroup requires exact checked private global Add/direct worker Done/Wait batch")}
    selected:=false
    for _,row:=range p.Packages[1:]{
        if row.Source==nil||row.Source.Type==nil{continue}
        for _,dep:=range row.Source.Type.Imports(){if dep!=nil&&dep.Path()=="sync"&&p.StockPaths["sync"]&&p.packageIDs[dep]==0{selected=true}}
    }
    if !selected{return nil,nil}
    stock,err:=s.owner.actualStockPackage("sync")
    if err!=nil{return nil,err}
    if stock==nil{return nil,nil}
    typeName,_:=stock.Scope().Lookup("WaitGroup").(*types.TypeName)
    if typeName==nil{return nil,nil}
    record,ok:=typeName.Type().(*types.Named)
    if !ok{return bad()}
    // Leave unrelated existing sync source paths unchanged; a genuinely
    // selected WaitGroup global must meet this complete proof.
    var root IRSymbolID
    for _,sym:=range p.Symbols[1:]{
        if sym.Kind!=IRSymbolVar||!sym.Global||sym.Type==0||int(sym.Type)>=len(p.Types)||
            p.Types[sym.Type].Go==nil||!types.Identical(p.Types[sym.Type].Go,record){continue}
        if root!=0{return bad()};root=sym.ID
    }
    if root==0{return prepareTypedIRLocalWaitGroup(s,stock,typeName,record)}
    shape,ok:=record.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=3||shape.Field(0).Name()!="noCopy"||shape.Field(1).Name()!="state"||shape.Field(2).Name()!="sema"||
        shape.Field(0).Pkg()!=stock||shape.Field(1).Pkg()!=stock||shape.Field(2).Pkg()!=stock||
        !types.Identical(shape.Field(2).Type(),types.Typ[types.Uint32]){return bad()}
    noCopy,ok:=shape.Field(0).Type().(*types.Named)
    state,atomic:=shape.Field(1).Type().(*types.Named)
    if !ok||noCopy.Obj()==nil||noCopy.Obj().Pkg()!=stock||noCopy.Obj().Name()!="noCopy"||!atomic||state.Obj()==nil||state.Obj().Pkg()==nil||
        state.Obj().Pkg().Path()!="sync/atomic"||state.Obj().Pkg().Scope().Lookup("Uint64")!=state.Obj(){return bad()}
    if !typedIRChannelOrdinaryOwnership(p)||p.archiveSource!=nil||p.Entry==0||len(p.Packages)!=2||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.IntBits!=64||
        b==nil||b.Program!=p||b.Graph==nil||!stock.Complete()||stock.Path()!="sync"||stock.Name()!="sync"||
        typeName.Pkg()!=stock||typeName.Parent()!=stock.Scope()||record.Obj()!=typeName||record.TypeParams().Len()!=0||
        !typedIRWaitGroupFrame(p.Function(p.Entry))||len(p.Packages[1].InitFuncs)!=0{return bad()}
    entry:=p.Function(p.Entry)
    if entry.Symbol!=p.Entry||int(p.Entry)>=len(p.Symbols)||entry.Instance==0{return bad()}
    sym:=p.Symbols[root];source:=p.SourcePackage(sym.Package)
    obj,_:=sym.Object.(*types.Var)
    if obj==nil||obj.Exported()||sym.External||source==nil||source.Info==nil||source.Type==nil||entry.Package!=sym.Package||
        entry.Receiver!=0||len(entry.Results)!=0{return bad()}
    for _,dep:=range source.Type.Imports(){
        if dep==stock{continue}
        if s.atomics==nil||s.atomics.int32Plan==nil||dep!=s.atomics.stock{return bad()}
    }
    entryObject,_:=p.Symbols[p.Entry].Object.(*types.Func)
    if entryObject==nil||entryObject.Name()!="main"||entryObject.Pkg()!=source.Type||
        entryObject.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup("main")!=entryObject||
        source.Info.Defs[entry.Decl.Name]!=entryObject{return bad()}
    for _,bound:=range source.Info.Uses{if bound==entryObject{return bad()}}
    audit:=&typedIRFrozenArrayAudit{}
    if !typedIRFrozenArrayZeroDeclaration(p,sym,obj,audit){return bad()}
    q:=&typedIRWaitGroupProvider{transaction:s,stock:stock,source:source.Type,root:root,record:record,pointer:types.NewPointer(record),entry:entry,
        workers:map[*IRFunction]bool{},sites:map[typedIRRecoverSite]typedIRWaitGroupSite{},spawns:map[typedIRRecoverSite]IRInstr{}}
    // Exact checked source package/type/receiver/call roster, including
    // unselected original uses. No source name other than the stock
    // WaitGroup declaration or one of its three direct methods.
    uses:=map[IRSpan]*typedIRWaitGroupUse{}
    allowed:=map[*ast.Ident]bool{}
    byDecl:=map[*ast.FuncDecl]*IRFunction{}
    for _,f:=range p.Functions{if f!=nil&&f.Decl!=nil{
        if byDecl[f.Decl]!=nil{return bad()};byDecl[f.Decl]=f
    }}
    imports,typesSeen:=0,0
    for _,file:=range source.Files{
        parents:=parentNodes(file)
        for _,im:=range file.Imports{
            pn:=source.Info.PkgNameOf(im)
            if pn==nil||pn.Name()=="_"||pn.Name()=="."{return bad()}
            if pn.Imported()==stock{imports++}else if s.atomics==nil||s.atomics.int32Plan==nil||pn.Imported()!=s.atomics.stock{return bad()}
        }
        for id,bound:=range source.Info.Uses{
            if bound==typeName{
                if parents[id]==nil{continue}
                sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.Sel!=id{return bad()}
                spec,ok:=parents[sel].(*ast.ValueSpec)
                if !ok||spec.Type!=sel||len(spec.Names)!=1||source.Info.Defs[spec.Names[0]]!=obj{return bad()}
                qualifier,ok:=sel.X.(*ast.Ident)
                pn,_:=source.Info.Uses[qualifier].(*types.PkgName)
                if !ok||pn==nil||pn.Imported()!=stock{return bad()}
                allowed[id]=true;allowed[qualifier]=true;typesSeen++
            }
            if bound!=obj||parents[id]==nil{continue}
            sel,ok:=parents[id].(*ast.SelectorExpr);if !ok||sel.X!=id{return bad()}
            selection:=source.Info.Selections[sel]
            if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1||
                !types.Identical(selection.Recv(),record)||source.Info.Uses[sel.Sel]!=selection.Obj(){return bad()}
            fn,_:=selection.Obj().(*types.Func)
            if _,_,ok:=q.method(fn);!ok{return bad()}
            call,ok:=parents[sel].(*ast.CallExpr)
            if !ok||call.Fun!=sel||call.Ellipsis.IsValid(){return bad()}
            stmt,ok:=parents[call].(*ast.ExprStmt);if !ok||stmt.X!=call{return bad()}
            owner:=byDecl[typedIRFrozenArraySourceOwner(parents,id)]
            if owner==nil||uses[p.SpanNode(sel)]!=nil{return bad()}
            uses[p.SpanNode(sel)]=&typedIRWaitGroupUse{source:call,selector:sel,receiver:id,method:fn,owner:owner}
            allowed[sel.Sel]=true
        }
        for _,group:=range file.Comments{for _,comment:=range group.List{
            if comment==nil||len(comment.Text)>=5&&comment.Text[:5]=="//go:"{return bad()}
        }}
    }
    if imports!=1||typesSeen!=1||len(uses)<3||len(uses)>66{return bad()}
    for id,bound:=range source.Info.Uses{
        pn,_:=bound.(*types.PkgName)
        if (pn!=nil&&pn.Imported()==stock||bound!=nil&&bound.Pkg()==stock)&&!allowed[id]{return bad()}
    }
    // Complete direct launch and helper-source roster. Count each
    // actual site once only if its CFG point executes on every normal
    // return and cannot be revisited; acyclic unique callers connect
    // helper sites to one actual entry point between Add and Wait.
    expected:=map[IRSpan]*ast.GoStmt{}
    launchOwners:=map[*ast.GoStmt]*IRFunction{}
    callSources:=map[*IRFunction]map[IRSpan]*ast.CallExpr{}
    frames:=map[*IRFunction]*typedIRSharedDynamicFrame{}
    for _,f:=range p.Functions{
        if f==nil{return bad()}
        frames[f]=typedIRSharedDynamicFrameFor(f)
        if f.Decl==nil||f.Body==nil{continue}
        callSources[f]=map[IRSpan]*ast.CallExpr{}
        clean:=true
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if _,ok:=n.(*ast.FuncLit);ok{return false}
            switch x:=n.(type){
            case *ast.GoStmt:
                span:=p.SpanNode(x.Call);if expected[span]!=nil{clean=false;return false}
                expected[span]=x;launchOwners[x]=f
            case *ast.CallExpr:
                span:=p.SpanNode(x);if callSources[f][span]!=nil{clean=false;return false};callSources[f][span]=x
            }
            return true
        })
        if !clean{return bad()}
    }
    allowedLaunches:=map[*ast.Ident]bool{}
    launches:=0
    type launchPoint struct{owner *IRFunction;point typedIRSharedDynamicPoint}
    var launchPoints []launchPoint
    type callEdge struct{caller *IRFunction;point typedIRSharedDynamicPoint;source *ast.CallExpr}
    incoming:=map[*IRFunction][]callEdge{}
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            if op.Symbol==p.Entry||op.Instance==entry.Instance{return bad()}
            point:=typedIRSharedDynamicPoint{block:block.ID,at:j,op:op}
            switch op.Op{
            case IRGoClosure,IRGoIndirect:return bad()
            case IRCall:
                if op.Callee!=0||op.Symbol==0{continue}
                target:=p.Function(op.Symbol);if target==nil{continue}
                incoming[target]=append(incoming[target],callEdge{caller:f,point:point,source:callSources[f][op.Span]})
            case IRGo,IRGoMethod:
                stmt:=expected[op.Span]
                if stmt==nil||launchOwners[stmt]!=f||!typedIRWaitGroupFrame(f)||!typedIRWaitGroupOnce(frames[f],point){return bad()}
                delete(expected,op.Span)
                target:=p.Function(op.Symbol)
                if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||target==nil||!typedIRWaitGroupFrame(target)||len(target.Results)!=0{return bad()}
                ref,known:=b.Graph.Resolve(f.Instance,stmt.Call.Fun)
                if !known||ref.Origin!=p.Symbols[op.Symbol].Object||ref.Instance!=op.Instance{return bad()}
                if op.Op==IRGo{
                    id,ok:=ast.Unparen(stmt.Call.Fun).(*ast.Ident)
                    if !ok||ref.Kind!=typedIRDirectFunction||target.Receiver!=0||verifyTypedIRGoInstruction(p,f,op)!=nil{return bad()}
                    allowedLaunches[id]=true
                }else{
                    sel,ok:=ast.Unparen(stmt.Call.Fun).(*ast.SelectorExpr)
                    if !ok||target.Receiver==0||ref.Kind!=typedIRBoundMethod||ref.ReceiverMode!=typedIRCopyReceiver||
                        verifyTypedIRGoMethodBinding(b,f,op)!=nil{return bad()}
                    receiver,ok:=ast.Unparen(ref.ReceiverBase).(*ast.Ident)
                    if !ok||len(op.Inputs)==0{return bad()}
                    variable,_:=source.Info.Uses[receiver].(*types.Var)
                    slot,ok:=typedIRSharedDynamicLocal(p,b,f,variable)
                    if !ok||!typedIRAtomicInt32ScalarRecord(variable.Type())||!types.Identical(variable.Type(),ref.DeclaredReceiver){return bad()}
                    sample,ok:=frames[f].load(p,op.Inputs[0],slot,p.SpanNode(stmt.Call),p.SpanNode(receiver))
                    if !ok||sample.block!=block.ID||sample.at>=j||frames[f].uses[op.Inputs[0]]!=1{return bad()}
                    allowedLaunches[sel.Sel]=true
                }
                if !typedIRGoArgumentsSend(p,f,op){return bad()}
                q.workers[target]=true;launches++
                launchPoints=append(launchPoints,launchPoint{f,point})
                q.spawns[typedIRRecoverSite{owner:f,block:block.ID,index:j}]=typedIRRecoverCopiedInstruction(op)
            }
        }}
    }
    if launches==0||launches>64||len(expected)!=0{return bad()}
    workerObjects:=map[types.Object]bool{}
    for worker:=range q.workers{workerObjects[p.Symbols[worker.Symbol].Object]=true}
    for id,bound:=range source.Info.Uses{
        if workerObjects[bound]&&!allowedLaunches[id]{return bad()}
        if allowedLaunches[id]&&!workerObjects[bound]{return bad()}
    }
    helperObjects:=map[types.Object]bool{}
    allowedHelpers:=map[*ast.Ident]bool{}
    helperCalls:=map[*IRFunction]callEdge{}
    var anchors []typedIRSharedDynamicPoint
    for _,launch:=range launchPoints{
        owner,point:=launch.owner,launch.point
        seen:=map[*IRFunction]bool{}
        for owner!=entry{
            if owner==nil||seen[owner]||q.workers[owner]||owner.Receiver!=0||!typedIRWaitGroupFrame(owner)||len(incoming[owner])!=1{return bad()}
            seen[owner]=true
            edge:=incoming[owner][0]
            c:=edge.source
            if c==nil||edge.caller==nil||q.workers[edge.caller]||!typedIRWaitGroupFrame(edge.caller)||
                !typedIRWaitGroupOnce(frames[edge.caller],edge.point){return bad()}
            id,ok:=ast.Unparen(c.Fun).(*ast.Ident)
            obj:=p.Symbols[owner.Symbol].Object
            ref,known:=b.Graph.Resolve(edge.caller.Instance,c.Fun)
            op:=edge.point.op
            if !ok||source.Info.Uses[id]!=obj||!known||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance!=owner.Instance||
                op.Symbol!=owner.Symbol||op.Instance!=owner.Instance||op.Receiver!=IRReceiverNone||op.Callee!=0||op.Closure!=0{return bad()}
            helperObjects[obj]=true;allowedHelpers[id]=true;helperCalls[owner]=edge
            owner,point=edge.caller,edge.point
        }
        anchors=append(anchors,point)
    }
    for id,obj:=range source.Info.Uses{if helperObjects[obj]&&!allowedHelpers[id]||allowedHelpers[id]&&!helperObjects[obj]{return bad()}}
    var add,wait typedIRSharedDynamicPoint
    count:=0
    done:=map[*IRFunction]bool{}
    seenUses:=map[*typedIRWaitGroupUse]bool{}
    for _,f:=range p.Functions{
        valueUses:=map[IRValueID]int{};placeUses:=map[IRPlaceID]int{}
        for _,block:=range f.Blocks[1:]{
            for _,v:=range block.Term.Inputs{valueUses[v]++}
            for _,op:=range block.Instrs{
                for _,v:=range op.Inputs{valueUses[v]++}
                if op.Callee!=0{valueUses[op.Callee]++}
                for _,pl:=range op.Places{placeUses[pl]++}
                for _,row:=range op.SelectCases{if row.Channel!=0{valueUses[row.Channel]++};if row.Send!=0{valueUses[row.Send]++}}
            }
        }
        for _,pl:=range f.Places[1:]{if pl.Parent!=0{placeUses[pl.Parent]++};if pl.Base!=0{valueUses[pl.Base]++};if pl.Index!=0{valueUses[pl.Index]++}}
        for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
            if op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object!=nil&&p.Symbols[op.Symbol].Object.Pkg()==stock{
                use:=uses[op.Span]
                if use==nil||seenUses[use]||op.Op!=IRMethodRef{return bad()}
                call,n,ok:=q.checkedUse(f,use,block.ID,j,valueUses,placeUses)
                if !ok{return bad()};seenUses[use]=true
                switch use.method.Name(){
                case "Add":
                    if f!=entry||add.block!=0{return bad()};add=typedIRSharedDynamicPoint{block:block.ID,at:call};count=n
                case "Wait":
                    if f!=entry||wait.block!=0{return bad()};wait=typedIRSharedDynamicPoint{block:block.ID,at:j-1}
                case "Done":
                    if !q.workers[f]||done[f]||!typedIRWaitGroupOnce(frames[f],typedIRSharedDynamicPoint{block:block.ID,at:call}){return bad()};done[f]=true
                }
            }
            if op.Symbol!=0&&q.workers[p.Function(op.Symbol)]&&op.Op!=IRGo&&op.Op!=IRGoMethod{return bad()}
            if edge,ok:=helperCalls[p.Function(op.Symbol)];ok{
                if op.Op!=IRCall||edge.caller!=f||edge.point.block!=block.ID||edge.point.at!=j{return bad()}
            }
        }}
        // Every actual WaitGroup-related Place or value must be the
        // exact selected direct receiver sample; no dynamic alias,
        // whole value read/write, root address escape or hidden storage.
        for _,pl:=range f.Places[1:]{
            if pl.Symbol!=q.root&&pl.Type!=p.Symbols[q.root].Type&&!q.pointerType(p,pl.Type){continue}
            found:=false
            for site,row:=range q.sites{if site.owner==f&&row.kind=="address"&&len(row.op.Places)==1&&row.op.Places[0]==pl.ID{found=true}}
            if !found{return bad()}
        }
        for _,v:=range f.Values[1:]{
            if v.Type!=p.Symbols[q.root].Type&&!q.pointerType(p,v.Type){continue}
            found:=false
            for site,row:=range q.sites{if site.owner==f&&row.kind=="address"&&len(row.op.Results)==1&&row.op.Results[0]==v.ID{found=true}}
            if !found{return bad()}
        }
        for _,ids:=range [][]IRSymbolID{f.Params,f.Locals,f.Results,[]IRSymbolID{f.Receiver}}{for _,id:=range ids{
            if id!=0&&(p.Symbols[id].Type==p.Symbols[q.root].Type||q.pointerType(p,p.Symbols[id].Type)){return bad()}
        }}
    }
    if len(seenUses)!=len(uses)||len(done)!=len(q.workers)||count!=launches||
        !typedIRWaitGroupOnce(frames[entry],add)||!typedIRWaitGroupOnce(frames[entry],wait)||!frames[entry].pointBefore(add,wait){return bad()}
    for _,point:=range anchors{if !frames[entry].pointBefore(add,point)||!frames[entry].pointBefore(point,wait){return bad()}}
    if err:=typedIRWaitGroupSourceProfile(s.profile,source.Type.Path());err!=nil{return nil,err}
    return q,nil
}
func(q *typedIRWaitGroupProvider) revalidate(s *preparedTypedIRStock)error{
    if q==nil{return nil}
    if q.transaction!=s{return fmt.Errorf("different prepared sync.WaitGroup transaction")}
    now,err:=prepareTypedIRWaitGroup(s)
    if err!=nil{return err}
    // Actual checked source objects and all exact physical sites must
    // survive the complete fresh source/IR preparation unchanged.
    if now==nil||!reflect.DeepEqual(now,q){return fmt.Errorf("different actual checked sync.WaitGroup receipt")}
    return nil
}
func(q *typedIRWaitGroupProvider) ownsInstruction(f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    if q==nil||!q.workers[f]{return false}
    k:=typedIRRecoverSite{owner:f,block:block,index:index};row,ok:=q.sites[k]
    return ok&&reflect.DeepEqual(row.op,i)&&typedIRRecoverExactInstruction(q.transaction.program,k,i)
}
func(q *typedIRWaitGroupProvider) spawn(e irRustEmitter,i IRInstr)bool{
    if q==nil||e.p!=q.transaction.program||e.interfaces!=q.transaction.owner{return false}
    k:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex};row,ok:=q.spawns[k]
    return ok&&reflect.DeepEqual(row,i)&&typedIRRecoverExactInstruction(e.p,k,i)
}
func(e irRustEmitter) waitGroupOwner()*typedIRWaitGroupProvider{
    if e.interfaces==nil||e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces){return nil}
    return e.interfaces.stock.waitGroup
}
// Only the original sealed deferred registration may use this route.
// The ordinary dispatcher still refuses a normalized synthetic IRCall
// at this site; normalDeferredCall alone invokes this checked ABI in
// its existing LIFO capture closure, not at registration.
func(q *typedIRWaitGroupProvider) deferredInvocation(e irRustEmitter,i,call IRInstr)(string,bool,error){
    if q==nil{return "",false,nil}
    k:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
    row,ok:=q.sites[k]
    if !ok||row.kind!="defer"{return "",false,nil}
    bad:=func()(string,bool,error){return "",true,fmt.Errorf("different exact checked deferred sync.WaitGroup registration")}
    if q.transaction==nil||q.transaction.program!=e.p||q.transaction.owner!=e.interfaces||!q.local||!q.literal||
        !q.deferredLiteral||!q.workers[e.fn]||i.Op!=IRDefer||row.use==nil||row.use.owner!=e.fn||row.use.deferred==nil||
        row.use.deferred.Call!=row.use.source||row.use.method==nil||row.use.method.Name()!="Done"||
        !reflect.DeepEqual(row.op,i)||!typedIRRecoverExactInstruction(e.p,k,i)||row.rootPlace.ID==0||
        int(row.rootPlace.ID)>=len(e.fn.Places)||!reflect.DeepEqual(e.fn.Places[row.rootPlace.ID],row.rootPlace){return bad()}
    normalized:=i;normalized.Op=IRCall
    if !reflect.DeepEqual(normalized,call)||e.recoverPlan!=nil{return bad()}
    code,err:=e.callableIndirect(call)
    return code,true,err
}
func(q *typedIRWaitGroupProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil{return "",false,nil}
    k:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
    row,ok:=q.sites[k]
    if !ok{return "",false,nil}
    bad:=func()(string,bool,error){return "",true,fmt.Errorf("different exact checked sync.WaitGroup source/IR site")}
    if q.transaction.program!=e.p||q.transaction.owner!=e.interfaces||!reflect.DeepEqual(row.op,i)||
        !typedIRRecoverExactInstruction(e.p,k,i)||row.rootPlace.ID==0||int(row.rootPlace.ID)>=len(e.fn.Places)||
        !reflect.DeepEqual(e.fn.Places[row.rootPlace.ID],row.rootPlace){return bad()}
    if row.kind=="address"{
        if q.local{
            expr,handled,err:=e.memoryPlaceLoad(row.rootPlace.ID)
            if err!=nil{return "",true,err}
            if !handled{return bad()}
            return e.value(i.Results[0])+" = Some("+expr+");\n",true,nil
        }
        return e.value(i.Results[0])+" = Some(&"+e.symbol(q.root)+");\n",true,nil
    }
    if row.kind=="receiverLoad"||row.kind=="capture"{return "",false,nil}
    if row.kind=="call"{return "",false,nil} // ordinary immediate checked callable invocation
    _,sig,ok:=q.method(row.use.method)
    if !ok{return bad()}
    a,r,err:=e.interfaceMethodTypes(sig)
    if err!=nil{return "",true,err}
    prefix:="let receiver = "+e.value(i.Inputs[0])+".expect(\"checked WaitGroup receiver\"); "
    var body string
    switch row.kind{
    case "Add":body="let mut count = receiver.0.lock().expect(\"WaitGroup lock\"); assert_eq!(*count, 0); *count = arguments.0; ()"
    case "Done":body="let mut count = receiver.0.lock().expect(\"WaitGroup lock\"); assert!(*count > 0); *count -= 1; if *count == 0 { receiver.1.notify_all(); } ()"
    case "Wait":body="let mut count = receiver.0.lock().expect(\"WaitGroup lock\"); while *count != 0 { count = receiver.1.wait(count).expect(\"WaitGroup wait\"); } ()"
    default:return bad()
    }
    if q.transaction.syncStartup==nil||q.transaction.syncStartup.caller!=q{return bad()}
    // The checked method's actual invocation observes completed startup,
    // including runtime callback registration, not only a source marker.
    body="crate::go_sync_startup::ordinary_sync_startup().require_ready().expect(\"missing checked sync startup\"); "+body
    expr:=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",prefix,a,r,a,r,body)
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
