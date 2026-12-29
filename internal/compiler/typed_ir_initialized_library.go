package compiler

// Explicit ordinary initialized-library consumer. This is deliberately
// separate from command/test emission and from uninitialized ordinary
// library output. Only selected checked scalar Go functions are exposed
// across the Rust crate boundary. The current Go memory carrier is
// single-threaded, so a library session has one process-wide owner.
import (
    "encoding/json"
    "fmt"
    "go/types"
    "slices"
    "strings"
)

type typedIRInitializedLibraryRoot struct {
    Name string
    Source IRSpan
    Instance IRInstanceID
    Symbol IRSymbolID
    ByteSnapshot bool `json:",omitempty"`
    ByteInputCopy bool `json:",omitempty"`
    ByteErrorTuple bool `json:",omitempty"`
    byteInputParameters []int
    origin *types.Func
    frame *IRFunction
}
type typedIRInitializedLibraryPlan struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    owner *Package
    names []string
    snapshotNames []string
    inputNames []string
    errorTupleNames []string
    roots []typedIRInitializedLibraryRoot
    initializedErrors *typedIRSelectedTextErrorCalls
    errorIsCalls int
    errorTupleScope *typedIRInitializedLibraryErrorTupleScope
    resource *typedIRInitializedLibraryResourcePlan
}

func typedIRInitializedLibraryOrdinary(p *IRProgram)bool{
    return typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)&&p.Entry==0&&p.IntBits==64&&p.StockProfile!=nil&&
        p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&p.boundedSpreadAppend==nil&&
        p.manualResourcePlan==nil&&p.manualUnsafeRegions==nil&&p.externalManualProvider==nil&&
        p.dependencyCapsuleProgram==nil&&len(p.manualBodies)==0&&len(p.manualInitializers)==0&&len(p.manualInitializerOwners)==0
}
func typedIRInitializedLibraryScalar(t types.Type)bool{
    b,ok:=types.Unalias(t).(*types.Basic)
    if !ok{return false}
    switch b.Kind(){
    case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
        types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64:
        return true
    }
    return false
}
func typedIRInitializedLibraryByteSlice(t types.Type)bool{
    slice,ok:=types.Unalias(t).(*types.Slice)
    return ok&&types.Identical(types.Unalias(slice.Elem()),types.Typ[types.Byte])
}

func typedIRInitializedLibraryNames(p *IRProgram,names []string,byteExports ...[]string)(*Package,[]typedIRRoot,error){
    fail:=func(detail string)(*Package,[]typedIRRoot,error){return nil,nil,fmt.Errorf("unproved ordinary initialized library source: %s",detail)}
    if len(byteExports)>3{return fail("explicit byte snapshot/input/error tuple export selections")}
    var snapshots,inputs,errorTuples []string
    if len(byteExports)>=1{snapshots=byteExports[0]}
    if len(byteExports)>=2{inputs=byteExports[1]}
    if len(byteExports)==3{errorTuples=byteExports[2]}
    if !typedIRInitializedLibraryOrdinary(p)||len(names)+len(snapshots)+len(inputs)+len(errorTuples)==0{return fail("actual unique ordinary library package and explicit roots")}
    var owner *Package
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Module==nil||!pkg.Module.Main||
            p.packageIDs[pkg.Type]!=row.ID{return fail("complete actual local package registry")}
        if !pkg.DepOnly{
            if owner!=nil||pkg.Name=="main"{return fail("unique selected non-command library package")}
            owner=pkg
        }
        // The first initialized-session scope uses the existing
        // canonical stateless byte-comparison and exact local initialized
        // text-error singleton providers. This does
        // not turn a direct unknown or inactive stock import into a
        // package-startup grant; common stock ownership still applies.
        for _,dep:=range pkg.Type.Imports(){
            if p.packageIDs[dep]!=0{continue}
            if (dep.Path()!="bytes"&&dep.Path()!="errors")||!p.StockPaths[dep.Path()]{return fail("unproved stock or nonlocal imported package "+dep.Path())}
        }
    }
    if owner==nil{return fail("selected actual library package")}
    seen:=map[string]bool{}
    roots:=[]typedIRRoot{}
    selected:=append(append(append(append([]string(nil),names...),snapshots...),inputs...),errorTuples...)
    snapshotSet,inputSet,errorTupleSet:=map[string]bool{},map[string]bool{},map[string]bool{}
    for _,name:=range snapshots{snapshotSet[name]=true}
    for _,name:=range inputs{inputSet[name]=true}
    for _,name:=range errorTuples{errorTupleSet[name]=true}
    for _,name:=range selected{
        if name==""||seen[name]{return fail("distinct exact export names")};seen[name]=true
        for _,c:=range name{if !(c>='A'&&c<='Z'||c>='a'&&c<='z'||c>='0'&&c<='9'||c=='_'){return fail("bounded ASCII public scalar API name")}}
        fn,ok:=owner.Type.Scope().Lookup(name).(*types.Func)
        if !ok||!fn.Exported()||fn.Pkg()!=owner.Type||fn.Origin()!=fn{return fail("actual checked exported package function "+name)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
            return fail("ordinary nongeneric receiverless fixed-arity scalar entry "+name)
        }
        copyInputs:=0
        for i:=0;i<sig.Params().Len();i++{
            t:=sig.Params().At(i).Type()
            if (inputSet[name]||errorTupleSet[name])&&typedIRInitializedLibraryByteSlice(t){copyInputs++;continue}
            if !typedIRInitializedLibraryScalar(t){return fail("unsupported public non-scalar parameter "+name)}
        }
        if inputSet[name]&&copyInputs==0{return fail("explicit byte input copy requires at least one actual []byte parameter "+name)}
        if errorTupleSet[name]{
            if !typedIRInitializedLibraryErrorTupleSignature(sig){return fail("explicit byte/error export requires unnamed actual []byte,error result "+name)}
        }else if snapshotSet[name]{
            if sig.Results().Len()!=1||!typedIRInitializedLibraryByteSlice(sig.Results().At(0).Type()){
                return fail("explicit owned byte snapshot requires exactly one actual []byte result "+name)
            }
        }else if inputSet[name]&&sig.Results().Len()==1&&typedIRInitializedLibraryByteSlice(sig.Results().At(0).Type()){
            // Copy-in with one byte result also returns an explicit
            // independent snapshot; no Go alias relationship crosses.
        }else{
            for i:=0;i<sig.Results().Len();i++{
                if !typedIRInitializedLibraryScalar(sig.Results().At(i).Type()){return fail("unsupported public non-scalar value "+name)}
            }
        }
        roots=append(roots,typedIRRoot{Func:fn})
    }
    return owner,roots,nil
}

func typedIRInitializedLibraryFor(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,names []string,byteExports ...[]string)(*typedIRInitializedLibraryPlan,error){
    fail:=func(detail string)(*typedIRInitializedLibraryPlan,error){return nil,fmt.Errorf("unproved ordinary initialized library graph: %s",detail)}
    owner,roots,e:=typedIRInitializedLibraryNames(p,names,byteExports...)
    if e!=nil{return nil,e}
    var snapshots,inputs,errorTuples []string
    if len(byteExports)>=1{snapshots=byteExports[0]}
    if len(byteExports)>=2{inputs=byteExports[1]}
    if len(byteExports)==3{errorTuples=byteExports[2]}
    snapshotSet,inputSet,errorTupleSet:=map[string]bool{},map[string]bool{},map[string]bool{}
    for _,name:=range snapshots{snapshotSet[name]=true}
    for _,name:=range inputs{inputSet[name]=true}
    for _,name:=range errorTuples{errorTupleSet[name]=true}
    if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
        b.Graph.manualPlan!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil||
        q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||len(p.Compiler.files)!=0{
        return fail("same complete ordinary checked graph and prepared stock")
    }
    if e=verifyTypedIR(p);e!=nil{return nil,e}
    if e=p.checkSourceSnapshot();e!=nil{return nil,e}
    for _,kind:=range p.Types[1:]{if kind.Kind==IRTypeChan{return fail("no channel storage in the single-thread session")}}
    errorImported:=false
    for _,row:=range p.Packages[1:]{
        for _,dep:=range row.Source.Type.Imports(){
            if p.packageIDs[dep]!=0{continue}
            if !q.ownsStandardImport(row.Source.Type,dep){return fail("missing actual ordinary selected stock import owner")}
            if dep.Path()=="errors"{errorImported=true}
        }
    }
    newCalls,isCalls:=0,0
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||f.Closure!=0||f.RangeDeferOwner!=0{
            return fail("ordinary sequential original body")
        }
        for _,bb:=range f.Blocks[1:]{
            if bb.Term.UseResultSlots{return fail("unsupported deferred result path")}
            for _,i:=range bb.Instrs{
                if len(i.SelectCases)!=0{return fail("no selected channel operations")}
                switch i.Op{
                case IRFuncRef,IRMethodRef,IRDefer,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRChanSend,IRChanRecv,
                    IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit,IRRangeFuncCall,IRCallInterface,IRMakeClosure:
                    return fail("no indirect callable, concurrent, deferred, closure or dynamic interface effects in initialized session")
                }
                if i.Op==IRCall&&(i.Callee!=0||i.Symbol==0){
                    return fail("no indirect call in initialized session")
                }
                if i.Symbol!=0{
                    if int(i.Symbol)>=len(p.Symbols){return fail("actual valid call symbol")}
                    sym:=p.Symbols[i.Symbol]
                    if builtin,ok:=sym.Object.(*types.Builtin);ok&&builtin.Name()=="recover"{return fail("no recovery in initialized session")}
                    if sym.External{
                        fn,ok:=sym.Object.(*types.Func)
                        if !ok||fn.Pkg()==nil{return fail("actual direct stock function identity")}
                        switch fn.Pkg().Path(){
                        case "bytes":
                            if q.stock.bytesProvider==nil||fn.Pkg()!=q.stock.bytesProvider.stock||
                                fn.Name()!="Equal"&&fn.Name()!="Compare"{return fail("only actual prepared canonical bytes operations")}
                        case "errors":
                            if !errorImported||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
                                fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
                                return fail("actual direct checked initialized-library error call")
                            }
                            canonical,err:=q.actualStockPackage("errors")
                            if err!=nil||canonical!=fn.Pkg(){return fail("actual canonical initialized-library errors owner")}
                            source:=p.SourcePackage(f.Package)
                            if source==nil||!q.ownsStandardImport(source.Type,canonical){return fail("actual initialized-library errors import edge")}
                            call,err:=q.standardInterfaceCall(i.Symbol)
                            if err!=nil||call==nil{return fail("actual existing canonical initialized-library error operation")}
                            if err=q.stock.checkExternalInstance(i);err!=nil{return nil,err}
                            if fn.Name()=="New"&&call.kind==typedIRStdErrorNew&&f.InitOwner&&len(i.Results)==1{
                                newCalls++
                            }else if fn.Name()=="Is"&&call.kind==typedIRStdErrorIs&&q.stock.errorWrapping!=nil&&
                                q.stock.errorWrapping.owns(q.stock,f,i){
                                isCalls++
                            }else{return fail("only exact initialized text-error roots and actual canonical errors.Is")}
                        default:return fail("only actual prepared canonical bytes and initialized error operations")
                        }
                    }
                }
            }
        }
    }
    out:=&typedIRInitializedLibraryPlan{program:p,bindings:b,planner:q,owner:owner,names:append([]string(nil),names...),snapshotNames:append([]string(nil),snapshots...),inputNames:append([]string(nil),inputs...),errorTupleNames:append([]string(nil),errorTuples...)}
    if errorImported{
        if newCalls==0||isCalls==0&&len(errorTuples)==0{return fail("initialized error scope requires actual source initializer and errors.Is sites")}
        graph,err:=prepareTypedIRStockDependencyGraph(q,p.StockProfile,typedIRStockErrorsSourceSpec())
        if err!=nil{return nil,err}
        constructor,err:=prepareTypedIRSelectedTextErrorCalls(q.stock,graph)
        if err!=nil{return nil,err}
        if constructor==nil||len(constructor.sites)!=newCalls{return fail("actual complete initialized text-error constructor census")}
        seen:=map[*types.Var]bool{}
        for _,row:=range constructor.sites{
            init:=row.initializer
            if init==nil||init.variable==nil||seen[init.variable]{return fail("each actual errors.New initializes one distinct original error-global slot")}
            seen[init.variable]=true
        }
        out.initializedErrors=constructor;out.errorIsCalls=isCalls
    }else if newCalls!=0||isCalls!=0{return fail("unexpected error operations outside actual direct import scope")}
    for _,root:=range roots{
        fn:=root.Func;ids:=b.Graph.byOrigin[fn]
        if len(ids)!=1{return fail("unique actual concrete public root frame")}
        inst:=b.Graph.Instance(ids[0])
        f:=p.Function(b.functions[ids[0]])
        if inst==nil||inst.External||inst.Origin!=fn||inst.Package!=owner||inst.Decl==nil||inst.Decl.Body==nil||
            len(inst.Args)!=0||f==nil||f.Instance!=ids[0]||f.Decl!=inst.Decl||f.Body!=f.Decl.Body||f.Receiver!=0||f.Closure!=0||
            p.Symbols[f.Symbol].Object!=fn{return fail("same actual checked public export and lowered frame")}
        sig:=fn.Type().(*types.Signature)
        for j,slots:=range [][]IRSymbolID{f.Params,f.Results}{
            tuple:=[]*types.Tuple{sig.Params(),sig.Results()}[j]
            if len(slots)!=tuple.Len(){return fail("actual checked public scalar signature arity")}
            for k,id:=range slots{
                if id==0||int(id)>=len(p.Symbols){return fail("actual checked public scalar slot")}
                typ:=p.Symbols[id].Type
                if typ==0||int(typ)>=len(p.Types)||!types.Identical(p.Types[typ].Go,tuple.At(k).Type()){
                    return fail("actual checked public scalar slot type")
                }
            }
        }
        errorTuple:=errorTupleSet[fn.Name()]
        copyIn:=inputSet[fn.Name()]
        var inputPositions []int
        if copyIn||errorTuple{
            for j:=0;j<sig.Params().Len();j++{
                if typedIRInitializedLibraryByteSlice(sig.Params().At(j).Type()){
                    inputPositions=append(inputPositions,j)
                }
            }
            if copyIn&&len(inputPositions)==0{return fail("actual byte input copy parameters")}
            copyIn=len(inputPositions)!=0
        }
        snapshot:=snapshotSet[fn.Name()]||copyIn&&sig.Results().Len()==1&&typedIRInitializedLibraryByteSlice(sig.Results().At(0).Type())
        out.roots=append(out.roots,typedIRInitializedLibraryRoot{Name:fn.Name(),Source:p.SpanNode(inst.Decl),Instance:f.Instance,Symbol:f.Symbol,
            ByteSnapshot:snapshot,ByteInputCopy:copyIn,ByteErrorTuple:errorTuple,byteInputParameters:inputPositions,origin:fn,frame:f})
    }
    if len(errorTuples)!=0{
        scope,err:=typedIRInitializedLibraryErrorTupleFor(p,b,out.roots,out.initializedErrors)
        if err!=nil{return nil,err}
        if scope==nil{return fail("actual selected byte/error return scope")}
        out.errorTupleScope=scope
    }
    return out,nil
}
func (plan *typedIRInitializedLibraryPlan)recheck(p *IRProgram,q *typedIRInterfacePlanner)error{
    if plan==nil||plan.program!=p||plan.planner!=q{return fmt.Errorf("different actual initialized library program/planner")}
    if plan.resource!=nil{return plan.resource.recheck(p,plan.bindings,q)}
    actual,e:=typedIRInitializedLibraryFor(p,plan.bindings,q,plan.names,plan.snapshotNames,plan.inputNames,plan.errorTupleNames)
    if e!=nil{return e}
    if actual.owner!=plan.owner||len(actual.roots)!=len(plan.roots){return fmt.Errorf("different actual explicit initialized library roots")}
    if (actual.initializedErrors==nil)!=(plan.initializedErrors==nil)||actual.errorIsCalls!=plan.errorIsCalls{
        return fmt.Errorf("different actual initialized-library error operation scope")
    }
    if plan.initializedErrors!=nil{
        if err:=plan.initializedErrors.revalidate(q.stock);err!=nil{return err}
    }
    if !typedIRInitializedLibraryErrorTupleScopeSame(actual.errorTupleScope,plan.errorTupleScope){return fmt.Errorf("changed actual initialized library byte/error result scope")}
    for j,x:=range actual.roots{
        previous:=plan.roots[j]
        if !slices.Equal(x.byteInputParameters,previous.byteInputParameters)||!typedIRInitializedLibrarySameRoot(x,previous){
            return fmt.Errorf("changed actual initialized library root")
        }
    }
    return nil
}
func typedIRInitializedLibrarySameRoot(a,b typedIRInitializedLibraryRoot)bool{
    return a.Name==b.Name&&a.Source==b.Source&&a.Instance==b.Instance&&a.Symbol==b.Symbol&&
        a.ByteSnapshot==b.ByteSnapshot&&a.ByteInputCopy==b.ByteInputCopy&&a.ByteErrorTuple==b.ByteErrorTuple&&a.origin==b.origin&&a.frame==b.frame
}
func (plan *typedIRInitializedLibraryPlan)write(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    // Before publication the common emitter has rendered all actual
    // Go package bodies privately. The public API does not expose any
    // raw generated function, package module, global or runtime value.
    if plan==nil||e.p!=plan.program||e.interfaces!=plan.planner||e.sharedPointers!=nil||e.recoverPlan!=nil||
        e.negativeShift!=nil&&e.negativeShift.enabled{return fmt.Errorf("unproved initialized library runtime/effect mode")}
    if plan.resource!=nil{return plan.resource.write(e,root,out)}
    root.WriteString("\n// A single process-wide, single-thread initialized ordinary Go library.\n")
    root.WriteString("static GO_LIBRARY_CLAIMED: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);\n")
    if plan.errorTupleScope!=nil{
        root.WriteString("#[derive(Clone, Copy, Debug, PartialEq, Eq)]\npub struct GoLibraryErrorClass { pub package: &'static str, pub variable: &'static str }\n")
    }
    root.WriteString("pub struct GoLibrarySession { ready: bool, _thread: std::marker::PhantomData<std::rc::Rc<()>> }\n")
    root.WriteString("impl GoLibrarySession {\n    pub fn initialize() -> Option<Self> {\n")
    root.WriteString("    if GO_LIBRARY_CLAIMED.compare_exchange(false, true, std::sync::atomic::Ordering::AcqRel, std::sync::atomic::Ordering::Acquire).is_err() { return None; }\n")
    // A failed initializer never constructs a token or releases the
    // claim. A successful initialized session exclusively owns the
    // actual thread-local storage throughout all safe public calls.
    if err:=e.writePackageInitializers(root);err!=nil{return err}
    root.WriteString("    Some(Self { ready: true, _thread: std::marker::PhantomData })\n    }\n")
    for _,row:=range plan.roots{
        f:=row.frame;args,params,rets:=[]string{},[]string{},[]string{}
        for j,id:=range f.Params{
            name:=fmt.Sprintf("arg_%d",j);rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return err}
            if row.ByteInputCopy&&slices.Contains(row.byteInputParameters,j){
                if rt!="crate::go_memory::Slice<u8>"||!typedIRInitializedLibraryByteSlice(e.p.Types[e.p.Symbols[id].Type].Go){
                    return fmt.Errorf("different actual Go byte input copy carrier")
                }
                rt="Option<&[u8]>"
            }
            args=append(args,name);params=append(params,name+": "+rt)
        }
        for _,id:=range f.Results{rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return err};rets=append(rets,rt)}
        if len(params)!=0{params=append([]string{"&mut self"},params...)}else{params=[]string{"&mut self"}}
        if row.ByteErrorTuple{
            if len(rets)!=2||rets[0]!="crate::go_memory::Slice<u8>"||rets[1]!="crate::go_interface::InterfaceValue"||
                !typedIRInitializedLibraryErrorTupleSignature(row.origin.Type().(*types.Signature))||plan.errorTupleScope==nil{
                return fmt.Errorf("different actual Go byte/error tuple carriers")
            }
            prefix:="byte_error_";if row.ByteInputCopy{prefix="copy_in_byte_error_"}
            fmt.Fprintf(root,"    pub fn %s%s(%s) -> (Option<Vec<u8>>, Option<GoLibraryErrorClass>) {\n",prefix,row.Name,strings.Join(params,", "))
        }else if row.ByteSnapshot{
            if len(rets)!=1||rets[0]!="crate::go_memory::Slice<u8>"||
                !typedIRInitializedLibraryByteSlice(e.p.Types[e.p.Symbols[f.Results[0]].Type].Go){
                return fmt.Errorf("different actual Go byte snapshot carrier")
            }
            prefix:="snapshot_";if row.ByteInputCopy{prefix="copy_in_snapshot_"}
            fmt.Fprintf(root,"    pub fn %s%s(%s) -> Option<Vec<u8>> {\n",prefix,row.Name,strings.Join(params,", "))
        }else{
            prefix:="call_";if row.ByteInputCopy{prefix="copy_in_"}
            fmt.Fprintf(root,"    pub fn %s%s(%s) -> %s {\n",prefix,row.Name,strings.Join(params,", "),irResultType(rets))
        }
        root.WriteString("        assert!(self.ready, \"Go library session poisoned\");\n        self.ready = false;\n")
        for _,position:=range row.byteInputParameters{
            if position<0||position>=len(args){return fmt.Errorf("different actual Go byte input position")}
            arg:=args[position]
            // Borrow only to copy the Rust input. Go owns an independent
            // fresh slice, even if it retains or mutates that slice later.
            // None is nil; Some(empty) is a nonnil empty literal.
            fmt.Fprintf(root,"        let %s = match %s { None => crate::go_memory::Slice::<u8>::default(), Some(bytes) => crate::go_memory::Slice::<u8>::literal(bytes.to_vec()) };\n",arg,arg)
        }
        fmt.Fprintf(root,"        let result = %s(%s);\n",e.symbol(row.Symbol),strings.Join(args,", "))
        if row.ByteErrorTuple{
            if err:=typedIRInitializedLibraryWriteErrorTuple(e,root,row,plan.errorTupleScope);err!=nil{return err}
        }else if row.ByteSnapshot{
            // Snapshot copies the actual visible Go byte values. A
            // nil header becomes None; a live empty header becomes
            // Some(empty). Rust Vec capacity and identity are not Go
            // slice capacity or an alias to the original Go storage.
            root.WriteString("        let result = if result.is_nil() { None } else { Some(result.to_vec()) };\n")
        }
        root.WriteString("        self.ready = true;\n        result\n    }\n")
    }
    root.WriteString("}\n")
    receipt:=struct{
        Schema,Status,Package string
        Exports []typedIRInitializedLibraryRoot
        InitPackages []IRPackageID
        PublicRawGeneratedFunctions,ConcurrentSession,RetryAfterFailure bool
    }{"go2rust-ordinary-initialized-library/v1","actual_checked_scalar_session_emission_not_executed",
        plan.owner.Type.Path(),plan.roots,append([]IRPackageID(nil),e.p.InitPackages...),false,false,false}
    data,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
    out["go2rust-initialized-library.json"]=append(data,'\n')
    actualSnapshots:=[]string{}
    for _,row:=range plan.roots{if row.ByteSnapshot{actualSnapshots=append(actualSnapshots,row.Name)}}
    if len(actualSnapshots)!=0{
        receipt:=struct{
            Schema,Status string
            Exports []string
            RustOwnedCopy,PreservesNilEmpty,GoSliceCapacityExposed,GoMutationAliasPreserved bool
        }{"go2rust-initialized-library-byte-snapshots/v1","actual_checked_byte_result_copy_emission_not_executed",
            actualSnapshots,true,true,false,false}
        raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
        out["go2rust-initialized-library-byte-snapshots.json"]=append(raw,'\n')
    }
    if len(plan.inputNames)!=0{
        type inputRow struct{Name string;Parameter int;ByteSnapshotResult bool}
        type multiInputRow struct{Name string;Parameters []int;ByteSnapshotResult bool}
        actualInputs:=[]inputRow{}
        multiple:=false
        multiInputs:=[]multiInputRow{}
        for _,row:=range plan.roots{if row.ByteInputCopy&&!row.ByteErrorTuple{
            if len(row.byteInputParameters)>1{multiple=true}
            if len(row.byteInputParameters)==0{return fmt.Errorf("missing actual byte input copy positions")}
            actualInputs=append(actualInputs,inputRow{row.Name,row.byteInputParameters[0],row.ByteSnapshot})
            multiInputs=append(multiInputs,multiInputRow{row.Name,append([]int(nil),row.byteInputParameters...),row.ByteSnapshot})
        }}
        var receipt any
        if multiple{
            receipt=struct{
                Schema,Status string
                Exports []multiInputRow
                RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed,DistinctGoInputCopies bool
            }{"go2rust-initialized-library-byte-input-copies/v2","actual_checked_fresh_byte_input_copy_emission_not_executed",
                multiInputs,true,true,false,false,true}
        }else{
            receipt=struct{
                Schema,Status string
                Exports []inputRow
                RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed bool
            }{"go2rust-initialized-library-byte-input-copies/v1","actual_checked_fresh_byte_input_copy_emission_not_executed",
                actualInputs,true,true,false,false}
        }
        raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
        out["go2rust-initialized-library-byte-input-copies.json"]=append(raw,'\n')
    }
    if plan.errorTupleScope!=nil{
        raw,err:=typedIRInitializedLibraryErrorTupleReceipt(plan);if err!=nil{return err}
        out["go2rust-initialized-library-byte-error-results.json"]=raw
    }
    if plan.initializedErrors!=nil{
        type rootRow struct{
            Package,Variable string
            Ordinal int
            Source IRSpan
        }
        selected:=[]rootRow{}
        for _,row:=range plan.initializedErrors.sites{
            init:=row.initializer
            selected=append(selected,rootRow{init.source.Type.Path(),init.variable.Name(),init.ordinal,e.p.SpanNode(init.initializer.Rhs)})
        }
        receipt:=struct{
            Schema,Status,CanonicalPackage string
            LocalInitializers []rootRow
            CanonicalIsCalls int
            PublicErrorValues,AdditionalStockStartupAuthority bool
        }{"go2rust-initialized-library-local-text-errors/v1","actual_checked_local_error_initializers_and_existing_canonical_is_sites_not_executed",
            plan.initializedErrors.owner.Path(),selected,plan.errorIsCalls,false,false}
        raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
        out["go2rust-initialized-library-errors.json"]=append(raw,'\n')
    }
    return nil
}

// Production explicit ordinary library route. The ordinary loader still
// owns the complete local package selection, physical sources and actual
// stock imports. No command is fabricated and no alternate source or
// startup mode is selected. In the first direct-only session scope
// discovering any additional local dynamic method root is a refusal.
func prepareTypedIRInitializedLibrary(p *IRProgram,names []string,byteExports ...[]string)(*typedIRInitializedLibraryPlan,error){
    _,roots,err:=typedIRInitializedLibraryNames(p,names,byteExports...)
    if err!=nil{return nil,err}
    b,planner,err:=typedIRInitializedLibraryBindingsForRoots(p,roots)
    if err!=nil{return nil,err}
    return typedIRInitializedLibraryFor(p,b,planner,names,byteExports...)
}

func typedIRInitializedLibraryBindingsForRoots(p *IRProgram,roots []typedIRRoot)(*typedIRInstanceBindings,*typedIRInterfacePlanner,error){
    b,err:=prepareTypedIRReachableFunctions(p,roots...)
    if err!=nil{return nil,nil,err}
    if err=lowerTypedIRInstances(p,b);err!=nil{return nil,nil,err}
    if err=verifyTypedIR(p);err!=nil{return nil,nil,err}
    inventory,err:=collectTypedIRInterfaceInventory(p,b)
    if err!=nil{return nil,nil,err}
    local,err:=inventory.localRoots()
    if err!=nil{return nil,nil,err}
    if len(local)!=0{return nil,nil,fmt.Errorf("initialized library requires a direct-only actual local call graph")}
    planner,err:=inventory.finish()
    if err!=nil{return nil,nil,err}
    if _,err=prepareTypedIRStock(planner,b);err!=nil{return nil,nil,err}
    dynamic,err:=planner.dynamicMethodRoots()
    if err!=nil{return nil,nil,err}
    if len(dynamic)!=0{return nil,nil,fmt.Errorf("initialized library requires no additional dynamic method roots")}
    if err=b.Graph.AddRoots(dynamic);err!=nil{return nil,nil,err}
    if err=b.AddConcreteBodies();err!=nil{return nil,nil,err}
    if err=planner.bindDynamicMethods(b);err!=nil{return nil,nil,err}
    return b,planner,nil
}

func runTypedIRInitializedLibrary(src,selector,out string,names []string,byteExports ...[]string)int{
    return runTypedIRInitializedLibraryWithFailureDiagnostics(src,selector,out,nil,names,byteExports...)
}
func runTypedIRInitializedLibraryWithFailureDiagnostics(src,selector,out string,diag *typedIRInitializedLibraryDiagnosticTxn,names []string,byteExports ...[]string)int{
    return runTypedIRLibraryProduct(src, selector, out, diag, nil, false, names, byteExports...)
}

func runTypedIRLibraryProduct(src, selector, out string, diag *typedIRInitializedLibraryDiagnosticTxn, crateNames []string, tests bool, names []string, byteExports ...[]string) int {
    if diag!=nil{defer diag.finishFailure()}
    var p *IRProgram
    var err error
    var modules *typedIRMaintenanceModuleSnapshot
    if diag != nil {
        p, err = loadTypedIRForLibraryDiagnostic(src, selector, &diag.profile)
    } else if tests || len(crateNames) != 0 {
        modules = &typedIRMaintenanceModuleSnapshot{}
        p, err = loadOrdinaryLibrarySources(src, selector, modules)
    } else {
        p, err = loadTypedIR(src, selector, "omit")
    }
    if diag!=nil{diag.stage="source";if err==nil{diag.program=p}}
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    if diag!=nil{diag.stage="output"}
    fresh,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    if diag!=nil{diag.stage="prepare"}
    plan,err:=prepareTypedIRInitializedLibrary(p,names,byteExports...)
    if err!=nil{typedIRReport(p,err)}
    if diag!=nil{diag.stage="emit"}
    if err=emitTypedIRInitializedLibrary(p,plan.planner,plan);err!=nil{typedIRReport(p,err)}
    var unit *IRProgram
    if len(crateNames) != 0 {
        p.Compiler.selectedLibrary = plan.owner
        p.Compiler.nameLibraryCrate(crateNames)
    }
    if tests {
        if status := runTypedIRProduct(&unit, p.Compiler.root, selector, fresh, "none", "", "unit", "", "", "", typedIRMaintenanceOptions{}, typedIRDiagnosticOptions{}, false, "", "", false, false); status != 0 {
            return status
        }
        if err = plan.attachOriginalTests(unit); err != nil {
            fail("typed-ir-initialized-library", err.Error())
        }
    }
    if diag!=nil{diag.stage="source_recheck"}
    if err=p.checkSourceSnapshot();err!=nil{fail("typed-ir-initialized-library",err.Error())}
    same,err:=typedIRSelectedSourceOutput(p.Compiler.root,fresh)
    if err!=nil||same!=fresh{fail("typed-ir-initialized-library","changed exact fresh initialized library output")}
    if diag!=nil{diag.stage="publish";if err=diag.paths.ensureOutput();err!=nil{fail("typed-ir-initialized-library",err.Error())}}
    var check func() error
    if modules != nil {
        check = func() error { return plan.checkLibrarySources(modules, unit, selector) }
    }
    if err=p.Compiler.publishFilesChecked(fresh,"none",check);err!=nil{fail("typed-ir-initialized-library",err.Error())}
    fmt.Printf("typed-ir: generated initialized ordinary library with %d selected scalar exports\n",len(plan.roots))
    return 0
}
