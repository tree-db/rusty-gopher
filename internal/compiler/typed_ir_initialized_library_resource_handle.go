package compiler

// Explicit ordinary initialized-library resource receiver boundary.
// The generated local Go pointer is private to a Rust handle that
// mutably borrows the same non-Send/non-Sync initialized session.
// Actual Go pointer by-value receiver sampling is retained; no public
// raw pointer, cloning, implicit Close or unique Go alias promise.
import (
    "encoding/json"
    "fmt"
    "go/types"
    "slices"
    "strings"
)

type typedIRInitializedLibraryResourceSelection struct {
    owner *Package
    factory *types.Func
    pointer *types.Pointer
    nominal *types.Named
    methods []*types.Func
}
type typedIRInitializedLibraryResourceRoot struct {
    Name string
    Source IRSpan
    Instance IRInstanceID
    Symbol IRSymbolID
    ByteSnapshot bool `json:",omitempty"`
    origin *types.Func
    frame *IRFunction
}
type typedIRInitializedLibraryResourcePlan struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    owner *Package
    pointer *types.Pointer
    nominal *types.Named
    factoryName string
    methodNames []string
    factory typedIRInitializedLibraryResourceRoot
    methods []typedIRInitializedLibraryResourceRoot
}

func typedIRInitializedLibraryResourceASCII(name string)bool{
    if name==""{return false}
    for _,c:=range name{if !(c>='A'&&c<='Z'||c>='a'&&c<='z'||c>='0'&&c<='9'||c=='_'){return false}}
    return true
}
func typedIRInitializedLibraryResourceScalarParams(sig *types.Signature)bool{
    if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return false}
    for j:=0;j<sig.Params().Len();j++{if !typedIRInitializedLibraryScalar(sig.Params().At(j).Type()){return false}}
    return true
}
func typedIRInitializedLibraryResourceMethodSnapshot(sig *types.Signature)(bool,bool){
    if sig==nil{return false,false}
    if sig.Results().Len()==1&&typedIRInitializedLibraryByteSlice(sig.Results().At(0).Type()){return true,true}
    for j:=0;j<sig.Results().Len();j++{if !typedIRInitializedLibraryScalar(sig.Results().At(j).Type()){return false,false}}
    return false,true
}

func typedIRInitializedLibraryResourceNames(p *IRProgram,factoryName string,methodNames []string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){
    fail:=func(detail string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){return nil,nil,fmt.Errorf("unproved ordinary initialized library resource: %s",detail)}
    if !typedIRInitializedLibraryOrdinary(p)||!typedIRInitializedLibraryResourceASCII(factoryName)||len(methodNames)==0{
        return fail("actual ordinary selected library and explicit factory/method names")
    }
    var owner *Package
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Module==nil||!pkg.Module.Main||p.packageIDs[pkg.Type]!=row.ID{
            return fail("complete actual local package registry")
        }
        if !pkg.DepOnly{
            if owner!=nil||pkg.Name=="main"{return fail("unique selected non-command package")}
            owner=pkg
        }
        // First resource scope deliberately has no stock/foreign
        // dependency authority, even if another public mode has some.
        for _,dep:=range pkg.Type.Imports(){if p.packageIDs[dep]==0{return fail("no stock or nonlocal resource dependency")}}
    }
    if owner==nil{return fail("actual selected local resource owner")}
    factory,ok:=owner.Type.Scope().Lookup(factoryName).(*types.Func)
    if !ok||!factory.Exported()||factory.Pkg()!=owner.Type||factory.Origin()!=factory{return fail("actual checked exported package factory "+factoryName)}
    sig,_:=factory.Type().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||!typedIRInitializedLibraryResourceScalarParams(sig)||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""{return fail("actual fixed scalar factory with one unnamed pointer result")}
    pointer,_:=types.Unalias(sig.Results().At(0).Type()).(*types.Pointer)
    if pointer==nil{return fail("actual local concrete pointer factory result")}
    nominal,_:=types.Unalias(pointer.Elem()).(*types.Named)
    if nominal==nil||nominal.Obj()==nil||nominal.Obj().Pkg()!=owner.Type||
        nominal.Obj().Parent()!=owner.Type.Scope()||!nominal.Obj().Exported()||
        typedIRParamLen(nominal.TypeParams())!=0{return fail("actual exported local nongeneric nominal receiver")}
    if _,ok=nominal.Underlying().(*types.Struct);!ok{return fail("actual local concrete struct receiver")}
    selected:=&typedIRInitializedLibraryResourceSelection{owner:owner,factory:factory,pointer:pointer,nominal:nominal}
    roots:=[]typedIRRoot{{Func:factory}}
    seen:=map[string]bool{}
    methodSet:=types.NewMethodSet(pointer)
    for _,name:=range methodNames{
        if !typedIRInitializedLibraryResourceASCII(name)||seen[name]{return fail("distinct actual resource method names")}
        seen[name]=true
        selection:=methodSet.Lookup(owner.Type,name)
        if selection==nil||len(selection.Index())!=1{return fail("actual direct checked pointer receiver method "+name)}
        fn,_:=selection.Obj().(*types.Func)
        if fn==nil||!fn.Exported()||fn.Pkg()!=owner.Type||fn.Origin()!=fn{return fail("actual exported local receiver method "+name)}
        signature,_:=fn.Type().(*types.Signature)
        if signature==nil||signature.Recv()==nil||!types.Identical(signature.Recv().Type(),pointer)||
            !typedIRInitializedLibraryResourceScalarParams(signature){return fail("actual fixed scalar direct pointer receiver method "+name)}
        if _,ok:=typedIRInitializedLibraryResourceMethodSnapshot(signature);!ok{return fail("actual scalar or single owned-byte method result "+name)}
        for j:=0;j<signature.Results().Len();j++{if signature.Results().At(j).Name()!=""{return fail("actual unnamed method result "+name)}}
        selected.methods=append(selected.methods,fn)
        roots=append(roots,typedIRRoot{Func:fn})
    }
    return selected,roots,nil
}

func typedIRInitializedLibraryResourceFor(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,factoryName string,methodNames []string)(*typedIRInitializedLibraryResourcePlan,error){
    fail:=func(detail string)(*typedIRInitializedLibraryResourcePlan,error){return nil,fmt.Errorf("unproved actual initialized library resource: %s",detail)}
    selected,_,err:=typedIRInitializedLibraryResourceNames(p,factoryName,methodNames)
    if err!=nil{return nil,err}
    if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
        b.Graph.manualPlan!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil||
        q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||len(p.Compiler.files)!=0{
        return fail("same complete ordinary checked graph and planner")
    }
    if err=verifyTypedIR(p);err!=nil{return nil,err}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    for _,kind:=range p.Types[1:]{if kind.Kind==IRTypeChan{return fail("no channel storage in resource session")}}
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||f.Closure!=0||f.RangeDeferOwner!=0{
            return fail("actual ordinary sequential original body")
        }
        for _,bb:=range f.Blocks[1:]{
            if bb.Term.UseResultSlots{return fail("no deferred or named resource results")}
            for _,i:=range bb.Instrs{
                if len(i.SelectCases)!=0{return fail("no selected channel operations")}
                switch i.Op{
                case IRFuncRef,IRMethodRef,IRDefer,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRChanSend,IRChanRecv,
                    IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit,IRRangeFuncCall,IRCallInterface,IRMakeClosure,IRBox,IRTypeAssert:
                    return fail("no indirect callable, concurrent, deferred, closure or dynamic interface effects in resource session")
                }
                if i.Op==IRCall&&(i.Callee!=0||i.Symbol==0){return fail("no indirect call in resource session")}
                if i.Symbol!=0{
                    if int(i.Symbol)>=len(p.Symbols){return fail("actual valid resource call symbol")}
                    sym:=p.Symbols[i.Symbol]
                    if builtin,ok:=sym.Object.(*types.Builtin);ok&&builtin.Name()=="recover"{return fail("no recovery in resource session")}
                    if sym.External{return fail("no external resource operation")}
                }
            }
        }
    }
    out:=&typedIRInitializedLibraryResourcePlan{program:p,bindings:b,planner:q,owner:selected.owner,pointer:selected.pointer,
        nominal:selected.nominal,factoryName:factoryName,methodNames:append([]string(nil),methodNames...)}
    bind:=func(fn *types.Func,method bool)(typedIRInitializedLibraryResourceRoot,error){
        invalid:=func()(typedIRInitializedLibraryResourceRoot,error){return typedIRInitializedLibraryResourceRoot{},fmt.Errorf("different actual selected resource declaration/frame")}
        ids:=b.Graph.byOrigin[fn]
        if len(ids)!=1{return invalid()}
        inst:=b.Graph.Instance(ids[0])
        f:=p.Function(b.functions[ids[0]])
        if inst==nil||inst.External||inst.Origin!=fn||inst.Package!=selected.owner||inst.Decl==nil||inst.Decl.Body==nil||
            len(inst.Args)!=0||f==nil||f.Instance!=ids[0]||f.Decl!=inst.Decl||f.Body!=f.Decl.Body||f.Closure!=0||
            f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=fn{return invalid()}
        sig,_:=fn.Type().(*types.Signature)
        slot:=func(id IRSymbolID,t types.Type)bool{
            if id==0||int(id)>=len(p.Symbols){return false}
            typ:=p.Symbols[id].Type
            return typ!=0&&int(typ)<len(p.Types)&&types.Identical(p.Types[typ].Go,t)
        }
        if method{
            if sig.Recv()==nil||!slot(f.Receiver,selected.pointer)||!types.Identical(sig.Recv().Type(),selected.pointer){return invalid()}
        }else if f.Receiver!=0||sig.Recv()!=nil{return invalid()}
        for j,slots:=range [][]IRSymbolID{f.Params,f.Results}{
            tuple:=[]*types.Tuple{sig.Params(),sig.Results()}[j]
            if len(slots)!=tuple.Len(){return invalid()}
            for k,id:=range slots{if !slot(id,tuple.At(k).Type()){return invalid()}}
        }
        snapshot:=false
        if method{var ok bool;snapshot,ok=typedIRInitializedLibraryResourceMethodSnapshot(sig);if !ok{return invalid()}}
        return typedIRInitializedLibraryResourceRoot{Name:fn.Name(),Source:p.SpanNode(inst.Decl),Instance:f.Instance,Symbol:f.Symbol,
            ByteSnapshot:snapshot,origin:fn,frame:f},nil
    }
    out.factory,err=bind(selected.factory,false);if err!=nil{return nil,err}
    for _,fn:=range selected.methods{
        row,err:=bind(fn,true);if err!=nil{return nil,err}
        out.methods=append(out.methods,row)
    }
    return out,nil
}

func (r *typedIRInitializedLibraryResourcePlan)recheck(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if r==nil||r.program!=p||r.bindings!=b||r.planner!=q{return fmt.Errorf("different actual initialized resource session graph")}
    actual,err:=typedIRInitializedLibraryResourceFor(p,b,q,r.factoryName,r.methodNames)
    if err!=nil{return err}
    if actual.owner!=r.owner||actual.nominal!=r.nominal||!types.Identical(actual.pointer,r.pointer)||
        actual.factory!=r.factory||!slices.Equal(actual.methods,r.methods){
        return fmt.Errorf("changed actual selected initialized resource roots")
    }
    return nil
}

func (r *typedIRInitializedLibraryResourcePlan)write(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if r==nil||e.p!=r.program||e.interfaces!=r.planner||len(r.factory.frame.Results)!=1||len(r.methods)==0{
        return fmt.Errorf("different actual initialized resource emission")
    }
    ptr,err:=e.rustType(e.p.Symbols[r.factory.frame.Results[0]].Type)
    if err!=nil{return err}
    if !strings.HasPrefix(ptr,"crate::go_memory::Ptr<")||!types.Identical(e.p.Types[e.p.Symbols[r.factory.frame.Results[0]].Type].Go,r.pointer){
        return fmt.Errorf("different actual generated local pointer carrier")
    }
    root.WriteString("\n// One process-wide initialized ordinary resource library.\n")
    root.WriteString("static GO_LIBRARY_CLAIMED: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);\n")
    root.WriteString("pub struct GoLibrarySession { ready: bool, _thread: std::marker::PhantomData<std::rc::Rc<()>> }\n")
    fmt.Fprintf(root,"pub struct GoLibraryHandle<'session> { session: &'session mut GoLibrarySession, receiver: %s }\n",ptr)
    root.WriteString("impl GoLibrarySession {\n    pub fn initialize() -> Option<Self> {\n")
    root.WriteString("    if GO_LIBRARY_CLAIMED.compare_exchange(false, true, std::sync::atomic::Ordering::AcqRel, std::sync::atomic::Ordering::Acquire).is_err() { return None; }\n")
    if err=e.writePackageInitializers(root);err!=nil{return err}
    root.WriteString("    Some(Self { ready: true, _thread: std::marker::PhantomData })\n    }\n")
    paramsFor:=func(f *IRFunction)([]string,[]string,error){
        args:=[]string{};params:=[]string{"&mut self"}
        for j,id:=range f.Params{
            name:=fmt.Sprintf("arg_%d",j)
            rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return nil,nil,err}
            args=append(args,name);params=append(params,name+": "+rt)
        }
        return args,params,nil
    }
    args,params,err:=paramsFor(r.factory.frame);if err!=nil{return err}
    fmt.Fprintf(root,"    pub fn open_%s(%s) -> Option<GoLibraryHandle<'_>> {\n",r.factory.Name,strings.Join(params,", "))
    root.WriteString("        assert!(self.ready, \"Go library session poisoned\");\n        self.ready = false;\n")
    fmt.Fprintf(root,"        let receiver = %s(%s);\n",e.symbol(r.factory.Symbol),strings.Join(args,", "))
    root.WriteString("        let nil = receiver.is_nil();\n        self.ready = true;\n        if nil { None } else { Some(GoLibraryHandle { session: self, receiver }) }\n    }\n}\n")
    root.WriteString("impl<'session> GoLibraryHandle<'session> {\n")
    for _,row:=range r.methods{
        f:=row.frame
        receiver,err:=e.rustType(e.p.Symbols[f.Receiver].Type);if err!=nil{return err}
        if receiver!=ptr{return fmt.Errorf("different actual checked pointer method receiver carrier")}
        args,params,err:=paramsFor(f);if err!=nil{return err}
        rets:=[]string{}
        for _,id:=range f.Results{rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return err};rets=append(rets,rt)}
        name,ret:="call_"+row.Name,irResultType(rets)
        if row.ByteSnapshot{
            if len(rets)!=1||rets[0]!="crate::go_memory::Slice<u8>"||!typedIRInitializedLibraryByteSlice(e.p.Types[e.p.Symbols[f.Results[0]].Type].Go){
                return fmt.Errorf("different actual byte snapshot method result")
            }
            name,ret="snapshot_"+row.Name,"Option<Vec<u8>>"
        }
        fmt.Fprintf(root,"    pub fn %s(%s) -> %s {\n",name,strings.Join(params,", "),ret)
        root.WriteString("        assert!(self.session.ready, \"Go library session poisoned\");\n        self.session.ready = false;\n")
        sampled:=append([]string{"self.receiver.clone()"},args...)
        fmt.Fprintf(root,"        let result = %s(%s);\n",e.symbol(row.Symbol),strings.Join(sampled,", "))
        if row.ByteSnapshot{root.WriteString("        let result = if result.is_nil() { None } else { Some(result.to_vec()) };\n")}
        root.WriteString("        self.session.ready = true;\n        result\n    }\n")
    }
    root.WriteString("}\n")
    receipt:=struct{
        Schema,Status,Package,Nominal string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        InitPackages []IRPackageID
        PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer,ActualPointerReceiverCopies,
            PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
    }{"go2rust-ordinary-initialized-library-resource/v1","actual_checked_local_pointer_factory_and_receiver_emission_not_executed",
        r.owner.Type.Path(),r.nominal.Obj().Name(),r.factory,r.methods,append([]IRPackageID(nil),e.p.InitPackages...),
        true,true,true,true,false,false,false,false,false,false}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
    out["go2rust-initialized-library-resource.json"]=append(raw,'\n')
    general:=struct{
        Schema,Status,Package string
        Exports []typedIRInitializedLibraryResourceRoot
        InitPackages []IRPackageID
        PublicRawGeneratedFunctions,ConcurrentSession,RetryAfterFailure,ResourceHandle bool
    }{"go2rust-ordinary-initialized-library/v1","actual_checked_resource_session_emission_not_executed",
        r.owner.Type.Path(),append([]typedIRInitializedLibraryResourceRoot{r.factory},r.methods...),
        append([]IRPackageID(nil),e.p.InitPackages...),false,false,false,true}
    raw,err=json.MarshalIndent(general,"","  ");if err!=nil{return err}
    out["go2rust-initialized-library.json"]=append(raw,'\n')
    return nil
}

func prepareTypedIRInitializedLibraryResource(p *IRProgram,factory string,methods []string)(*typedIRInitializedLibraryPlan,error){
    _,roots,err:=typedIRInitializedLibraryResourceNames(p,factory,methods)
    if err!=nil{return nil,err}
    b,q,err:=typedIRInitializedLibraryBindingsForRoots(p,roots)
    if err!=nil{return nil,err}
    r,err:=typedIRInitializedLibraryResourceFor(p,b,q,factory,methods)
    if err!=nil{return nil,err}
    return &typedIRInitializedLibraryPlan{program:p,bindings:b,planner:q,owner:r.owner,resource:r},nil
}

func runTypedIRInitializedLibraryResource(src,selector,out,factory string,methods []string)int{
    p,err:=loadTypedIR(src,selector,"omit")
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    fresh,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    plan,err:=prepareTypedIRInitializedLibraryResource(p,factory,methods)
    if err!=nil{typedIRReport(p,err)}
    if err=emitTypedIRInitializedLibrary(p,plan.planner,plan);err!=nil{typedIRReport(p,err)}
    if err=p.checkSourceSnapshot();err!=nil{fail("typed-ir-initialized-library",err.Error())}
    same,err:=typedIRSelectedSourceOutput(p.Compiler.root,fresh)
    if err!=nil||same!=fresh{fail("typed-ir-initialized-library","changed exact fresh initialized resource output")}
    if err=p.Compiler.publishFiles(fresh,"none");err!=nil{fail("typed-ir-initialized-library",err.Error())}
    fmt.Printf("typed-ir: generated initialized ordinary library with one local pointer factory and %d selected receiver methods\n",len(plan.resource.methods))
    return 0
}
