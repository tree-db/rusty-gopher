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
    factoryError bool
    factoryCopy bool
    factoryString bool
    factoryPositions []int
    factoryStringPositions []int
    pointer *types.Pointer
    nominal *types.Named
    methods []*types.Func
    positions map[*types.Func][]int
    stringPositions map[*types.Func][]int
    errorTuples map[*types.Func]bool
}
type typedIRInitializedLibraryResourceRoot struct {
    Name string
    Source IRSpan
    Instance IRInstanceID
    Symbol IRSymbolID
    ByteSnapshot bool `json:",omitempty"`
    RawStringResult bool `json:",omitempty"`
    ByteErrorTuple bool `json:",omitempty"`
    PointerErrorPair bool `json:",omitempty"`
    ByteInputParameters []int `json:",omitempty"`
    StringInputParameters []int `json:",omitempty"`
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
    factoryError bool
    factoryCopy bool
    factoryString bool
    factoryErrorScope *typedIRInitializedLibraryErrorTupleScope
    methodNames []string
    copiedMethodNames []string
    errorMethodNames []string
    initializedErrors *typedIRSelectedTextErrorCalls
    errorIsCalls int
    errorTupleScope *typedIRInitializedLibraryErrorTupleScope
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
func typedIRInitializedLibraryResourceMethodParams(sig *types.Signature,copyBytes bool)([]int,bool){
    if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,false}
    var positions []int
    for j:=0;j<sig.Params().Len();j++{
        typ:=sig.Params().At(j).Type()
        if copyBytes&&typedIRInitializedLibraryByteSlice(typ){positions=append(positions,j);continue}
        if !typedIRInitializedLibraryScalar(typ){return nil,false}
    }
    return positions,true
}
func typedIRInitializedLibraryResourceRawString(t types.Type)bool{
    basic,ok:=types.Unalias(t).(*types.Basic)
    return ok&&basic.Kind()==types.String
}
func typedIRInitializedLibraryResourceFactoryStringParams(sig *types.Signature)([]int,bool){
    if sig==nil||sig.Recv()!=nil{return nil,false}
    return typedIRInitializedLibraryResourceStringParams(sig)
}
func typedIRInitializedLibraryResourceStringParams(sig *types.Signature)([]int,bool){
    if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,false}
    var positions []int
    for j:=0;j<sig.Params().Len();j++{
        typ:=sig.Params().At(j).Type()
        if typedIRInitializedLibraryResourceRawString(typ){positions=append(positions,j);continue}
        if !typedIRInitializedLibraryScalar(typ){return nil,false}
    }
    return positions,true
}
func typedIRInitializedLibraryResourceMethodRawString(sig *types.Signature)bool{
    return sig!=nil&&sig.Results().Len()==1&&sig.Results().At(0).Name()==""&&
        typedIRInitializedLibraryResourceRawString(sig.Results().At(0).Type())
}
func typedIRInitializedLibraryResourceMethodSnapshot(sig *types.Signature)(bool,bool){
    if sig==nil{return false,false}
    if sig.Results().Len()==1&&typedIRInitializedLibraryByteSlice(sig.Results().At(0).Type()){return true,true}
    for j:=0;j<sig.Results().Len();j++{if !typedIRInitializedLibraryScalar(sig.Results().At(j).Type()){return false,false}}
    return false,true
}

func typedIRInitializedLibraryResourceFactoryErrorSignature(sig *types.Signature,pointer *types.Pointer)bool{
    if sig==nil||pointer==nil||sig.Recv()!=nil||sig.Results().Len()!=2{return false}
    first,second:=sig.Results().At(0),sig.Results().At(1)
    return first.Name()==""&&second.Name()==""&&types.Identical(first.Type(),pointer)&&
        types.Identical(second.Type(),types.Universe.Lookup("error").Type())
}
func typedIRInitializedLibraryResourceNames(p *IRProgram,factoryName string,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){
    return typedIRInitializedLibraryResourceNamesFor(p,factoryName,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceNamesFor(p *IRProgram,factoryName string,factoryError bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){
    return typedIRInitializedLibraryResourceNamesMode(p,factoryName,factoryError,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceNamesMode(p *IRProgram,factoryName string,factoryError,factoryCopy bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){
    return typedIRInitializedLibraryResourceNamesInputMode(p,factoryName,factoryError,factoryCopy,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceNamesInputMode(p *IRProgram,factoryName string,factoryError,factoryCopy,factoryString bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){
    fail:=func(detail string)(*typedIRInitializedLibraryResourceSelection,[]typedIRRoot,error){return nil,nil,fmt.Errorf("unproved ordinary initialized library resource: %s",detail)}
    if factoryCopy&&!factoryError{return fail("explicit resource byte-input/error factory selection required")}
    if factoryString&&(!factoryError||factoryCopy){return fail("explicit separate raw-string-input/error factory selection required")}
    if len(byteMethods)>2{return fail("explicit copied-input/error receiver method selections")}
    var copied,errorMethods []string
    if len(byteMethods)>=1{copied=byteMethods[0]}
    if len(byteMethods)==2{errorMethods=byteMethods[1]}
    if !typedIRInitializedLibraryOrdinary(p)||!typedIRInitializedLibraryResourceASCII(factoryName)||len(methodNames)+len(copied)+len(errorMethods)==0{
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
        // Only the explicitly selected byte/error method mode can
        // ask for the prior canonical checked local errors proof.
        // No general stock/foreign dependency is admitted.
        for _,dep:=range pkg.Type.Imports(){if p.packageIDs[dep]==0&&
            (!factoryError&&len(errorMethods)==0||dep.Path()!="errors"||!p.StockPaths[dep.Path()]){
                return fail("no unproved stock or nonlocal resource dependency")
            }}
    }
    if owner==nil{return fail("actual selected local resource owner")}
    factory,ok:=owner.Type.Scope().Lookup(factoryName).(*types.Func)
    if !ok||!factory.Exported()||factory.Pkg()!=owner.Type||factory.Origin()!=factory{return fail("actual checked exported package factory "+factoryName)}
    sig,_:=factory.Type().(*types.Signature)
    var factoryPositions,factoryStringPositions []int
    if factoryString{
        var ok bool
        factoryStringPositions,ok=typedIRInitializedLibraryResourceFactoryStringParams(sig)
        if !ok{return fail("actual fixed scalar or explicitly copied raw Go string resource factory parameters")}
        if len(factoryStringPositions)==0{return fail("explicit resource raw-string factory requires at least one actual string parameter")}
    }else if factoryCopy{
        var ok bool
        if sig==nil||sig.Recv()!=nil{return fail("actual checked receiverless byte-input/error factory")}
        factoryPositions,ok=typedIRInitializedLibraryResourceMethodParams(sig,true)
        if !ok{return fail("actual fixed scalar or explicitly copied-byte resource factory parameters")}
        if len(factoryPositions)==0{return fail("explicit resource factory byte input copy requires at least one actual []byte parameter")}
    }else if sig==nil||sig.Recv()!=nil||!typedIRInitializedLibraryResourceScalarParams(sig){
        return fail("actual fixed scalar factory with one unnamed pointer result")
    }
    if factoryError{
        if sig.Results().Len()!=2||sig.Results().At(0).Name()!=""||sig.Results().At(1).Name()!=""{
            return fail("actual fixed scalar factory with unnamed pointer,error result")
        }
    }else if sig.Results().Len()!=1||sig.Results().At(0).Name()!=""{
        return fail("actual fixed scalar factory with one unnamed pointer result")
    }
    pointer,_:=types.Unalias(sig.Results().At(0).Type()).(*types.Pointer)
    if factoryError&&!typedIRInitializedLibraryResourceFactoryErrorSignature(sig,pointer){
        return fail("actual fixed scalar factory with one unnamed local pointer and canonical error result")
    }
    if pointer==nil{return fail("actual local concrete pointer factory result")}
    nominal,_:=types.Unalias(pointer.Elem()).(*types.Named)
    if nominal==nil||nominal.Obj()==nil||nominal.Obj().Pkg()!=owner.Type||
        nominal.Obj().Parent()!=owner.Type.Scope()||!nominal.Obj().Exported()||
        typedIRParamLen(nominal.TypeParams())!=0{return fail("actual exported local nongeneric nominal receiver")}
    if _,ok=nominal.Underlying().(*types.Struct);!ok{return fail("actual local concrete struct receiver")}
    selected:=&typedIRInitializedLibraryResourceSelection{owner:owner,factory:factory,factoryError:factoryError,factoryCopy:factoryCopy,factoryString:factoryString,factoryPositions:factoryPositions,factoryStringPositions:factoryStringPositions,pointer:pointer,nominal:nominal,
        positions:map[*types.Func][]int{},stringPositions:map[*types.Func][]int{},errorTuples:map[*types.Func]bool{}}
    roots:=[]typedIRRoot{{Func:factory}}
    seen:=map[string]bool{}
    methodSet:=types.NewMethodSet(pointer)
    copySet,errorSet:=map[string]bool{},map[string]bool{}
    for _,name:=range copied{copySet[name]=true}
    for _,name:=range errorMethods{errorSet[name]=true}
    names:=append(append(append([]string(nil),methodNames...),copied...),errorMethods...)
    for _,name:=range names{
        if !typedIRInitializedLibraryResourceASCII(name)||seen[name]{return fail("distinct actual resource method names")}
        seen[name]=true
        selection:=methodSet.Lookup(owner.Type,name)
        if selection==nil||len(selection.Index())!=1{return fail("actual direct checked pointer receiver method "+name)}
        fn,_:=selection.Obj().(*types.Func)
        if fn==nil||!fn.Exported()||fn.Pkg()!=owner.Type||fn.Origin()!=fn{return fail("actual exported local receiver method "+name)}
        signature,_:=fn.Type().(*types.Signature)
        if signature==nil||signature.Recv()==nil||!types.Identical(signature.Recv().Type(),pointer){
            return fail("actual fixed scalar direct pointer receiver method "+name)
        }
        var positions,stringPositions []int
        var ok bool
        if factoryString&&!copySet[name]&&!errorSet[name]{
            stringPositions,ok=typedIRInitializedLibraryResourceStringParams(signature)
            if !ok{return fail("actual fixed scalar or explicitly copied raw Go string pointer receiver parameters "+name)}
        }else{
            positions,ok=typedIRInitializedLibraryResourceMethodParams(signature,copySet[name]||errorSet[name])
            if !ok{return fail("actual fixed scalar or explicitly copied-byte direct pointer receiver parameters "+name)}
        }
        if copySet[name]&&len(positions)==0{return fail("explicit receiver byte input copy requires at least one actual []byte parameter "+name)}
        if errorSet[name]{
            if !typedIRInitializedLibraryErrorTupleSignature(signature){return fail("explicit receiver byte/error method requires unnamed actual []byte,error result "+name)}
        }else if _,ok:=typedIRInitializedLibraryResourceMethodSnapshot(signature);!ok&&
            !(factoryString&&!copySet[name]&&typedIRInitializedLibraryResourceMethodRawString(signature)){
            if factoryString&&!copySet[name]{return fail("actual scalar, single owned-byte or single raw Go string method result "+name)}
            return fail("actual scalar or single owned-byte method result "+name)
        }
        if len(stringPositions)!=0{
            if snapshot,_:=typedIRInitializedLibraryResourceMethodSnapshot(signature);snapshot{
                return fail("raw Go string input method requires fixed scalar or single raw Go string result "+name)
            }
        }
        selected.positions[fn]=positions
        selected.stringPositions[fn]=stringPositions
        selected.errorTuples[fn]=errorSet[name]
        for j:=0;j<signature.Results().Len();j++{if signature.Results().At(j).Name()!=""{return fail("actual unnamed method result "+name)}}
        selected.methods=append(selected.methods,fn)
        roots=append(roots,typedIRRoot{Func:fn})
    }
    return selected,roots,nil
}

func typedIRInitializedLibraryResourceFor(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,factoryName string,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourcePlan,error){
    return typedIRInitializedLibraryResourceForFactory(p,b,q,factoryName,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceForFactory(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,factoryName string,factoryError bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourcePlan,error){
    return typedIRInitializedLibraryResourceForMode(p,b,q,factoryName,factoryError,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceForMode(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,factoryName string,factoryError,factoryCopy bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourcePlan,error){
    return typedIRInitializedLibraryResourceForInputMode(p,b,q,factoryName,factoryError,factoryCopy,false,methodNames,byteMethods...)
}
func typedIRInitializedLibraryResourceForInputMode(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,factoryName string,factoryError,factoryCopy,factoryString bool,methodNames []string,byteMethods ...[]string)(*typedIRInitializedLibraryResourcePlan,error){
    fail:=func(detail string)(*typedIRInitializedLibraryResourcePlan,error){return nil,fmt.Errorf("unproved actual initialized library resource: %s",detail)}
    selected,_,err:=typedIRInitializedLibraryResourceNamesInputMode(p,factoryName,factoryError,factoryCopy,factoryString,methodNames,byteMethods...)
    if err!=nil{return nil,err}
    if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
        b.Graph.manualPlan!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil||
        q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q)||len(p.Compiler.files)!=0{
        return fail("same complete ordinary checked graph and planner")
    }
    if err=verifyTypedIR(p);err!=nil{return nil,err}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    var copied,errorMethods []string
    if len(byteMethods)>=1{copied=byteMethods[0]}
    if len(byteMethods)==2{errorMethods=byteMethods[1]}
    errorScope,err:=typedIRInitializedLibraryResourceErrorsFor(p,q,factoryError||len(errorMethods)!=0)
    if err!=nil{return nil,err}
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
                    if sym.External&&!errorScope.owns(f,i){return fail("no unproved external resource operation")}
                }
            }
        }
    }
    out:=&typedIRInitializedLibraryResourcePlan{program:p,bindings:b,planner:q,owner:selected.owner,pointer:selected.pointer,
        nominal:selected.nominal,factoryName:factoryName,factoryError:factoryError,factoryCopy:factoryCopy,factoryString:factoryString,methodNames:append([]string(nil),methodNames...),
        copiedMethodNames:append([]string(nil),copied...),errorMethodNames:append([]string(nil),errorMethods...),
        initializedErrors:errorScope.constructors,errorIsCalls:errorScope.isCalls}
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
        snapshot,errorTuple,rawString:=false,false,false
        var positions,stringPositions []int
        if method{
            errorTuple=selected.errorTuples[fn]
            positions=append([]int(nil),selected.positions[fn]...)
            stringPositions=append([]int(nil),selected.stringPositions[fn]...)
            if len(stringPositions)!=0&&(!selected.factoryString||errorTuple||len(positions)!=0){return invalid()}
            if !errorTuple{
                rawString=selected.factoryString&&len(positions)==0&&typedIRInitializedLibraryResourceMethodRawString(sig)
                if !rawString{var ok bool;snapshot,ok=typedIRInitializedLibraryResourceMethodSnapshot(sig);if !ok{return invalid()}}
            }
        }else{
            positions=append([]int(nil),selected.factoryPositions...)
            stringPositions=append([]int(nil),selected.factoryStringPositions...)
        }
        return typedIRInitializedLibraryResourceRoot{Name:fn.Name(),Source:p.SpanNode(inst.Decl),Instance:f.Instance,Symbol:f.Symbol,
            ByteSnapshot:snapshot,RawStringResult:rawString,ByteErrorTuple:errorTuple,PointerErrorPair:!method&&selected.factoryError,ByteInputParameters:positions,StringInputParameters:stringPositions,origin:fn,frame:f},nil
    }
    out.factory,err=bind(selected.factory,false);if err!=nil{return nil,err}
    if selected.factoryError{
        root:=out.factory.errorRoot()
        actual:=&typedIRInitializedLibraryResourceFactoryErrorSource{root:out.factory,pointer:selected.pointer,nominal:selected.nominal}
        scope,err:=typedIRInitializedLibraryDirectErrorResultsFor(p,[]typedIRInitializedLibraryRoot{root},out.initializedErrors,actual)
        if err!=nil{return nil,err}
        if scope==nil||scope.flow!=nil||len(scope.returns)!=1{return fail("actual checked direct local pointer/error factory result scope")}
        out.factoryErrorScope=scope
    }
    for _,fn:=range selected.methods{
        row,err:=bind(fn,true);if err!=nil{return nil,err}
        out.methods=append(out.methods,row)
    }
    if len(errorMethods)!=0{
        roots:=[]typedIRInitializedLibraryRoot{}
        for _,row:=range out.methods{if row.ByteErrorTuple{
            roots=append(roots,row.errorRoot())
        }}
        scope,err:=typedIRInitializedLibraryDirectErrorTupleFor(p,roots,out.initializedErrors)
        if err!=nil{return nil,err}
        if scope==nil{return fail("actual checked pointer method direct byte/error result scope")}
        out.errorTupleScope=scope
    }
    return out,nil
}

func (row typedIRInitializedLibraryResourceRoot)errorRoot()typedIRInitializedLibraryRoot{
    return typedIRInitializedLibraryRoot{Name:row.Name,Source:row.Source,Instance:row.Instance,Symbol:row.Symbol,
        ByteErrorTuple:row.ByteErrorTuple,ByteInputCopy:len(row.ByteInputParameters)!=0,
        byteInputParameters:row.ByteInputParameters,origin:row.origin,frame:row.frame}
}
func typedIRInitializedLibraryResourceRootSame(a,b typedIRInitializedLibraryResourceRoot)bool{
    return a.Name==b.Name&&a.Source==b.Source&&a.Instance==b.Instance&&a.Symbol==b.Symbol&&
        a.ByteSnapshot==b.ByteSnapshot&&a.RawStringResult==b.RawStringResult&&a.ByteErrorTuple==b.ByteErrorTuple&&a.PointerErrorPair==b.PointerErrorPair&&
        slices.Equal(a.ByteInputParameters,b.ByteInputParameters)&&slices.Equal(a.StringInputParameters,b.StringInputParameters)&&a.origin==b.origin&&a.frame==b.frame
}

func (r *typedIRInitializedLibraryResourcePlan)recheck(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if r==nil||r.program!=p||r.bindings!=b||r.planner!=q{return fmt.Errorf("different actual initialized resource session graph")}
    actual,err:=typedIRInitializedLibraryResourceForInputMode(p,b,q,r.factoryName,r.factoryError,r.factoryCopy,r.factoryString,r.methodNames,r.copiedMethodNames,r.errorMethodNames)
    if err!=nil{return err}
    if actual.owner!=r.owner||actual.nominal!=r.nominal||actual.factoryCopy!=r.factoryCopy||actual.factoryString!=r.factoryString||!types.Identical(actual.pointer,r.pointer)||
        !typedIRInitializedLibraryResourceRootSame(actual.factory,r.factory)||len(actual.methods)!=len(r.methods)||
        (actual.initializedErrors==nil)!=(r.initializedErrors==nil)||actual.errorIsCalls!=r.errorIsCalls||
        !typedIRInitializedLibraryErrorTupleScopeSame(actual.errorTupleScope,r.errorTupleScope)||
        !typedIRInitializedLibraryErrorTupleScopeSame(actual.factoryErrorScope,r.factoryErrorScope){
        return fmt.Errorf("changed actual selected initialized resource roots")
    }
    if r.initializedErrors!=nil{if err:=r.initializedErrors.revalidate(q.stock);err!=nil{return err}}
    for j,row:=range actual.methods{if !typedIRInitializedLibraryResourceRootSame(row,r.methods[j]){
        return fmt.Errorf("changed actual selected initialized resource method")
    }}
    return nil
}

func (r *typedIRInitializedLibraryResourcePlan)write(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
    if r==nil||e.p!=r.program||e.interfaces!=r.planner||len(r.methods)==0||
        r.factoryError&&len(r.factory.frame.Results)!=2||!r.factoryError&&len(r.factory.frame.Results)!=1{
        return fmt.Errorf("different actual initialized resource emission")
    }
    ptr,err:=e.rustType(e.p.Symbols[r.factory.frame.Results[0]].Type)
    if err!=nil{return err}
    if !strings.HasPrefix(ptr,"crate::go_memory::Ptr<")||!types.Identical(e.p.Types[e.p.Symbols[r.factory.frame.Results[0]].Type].Go,r.pointer){
        return fmt.Errorf("different actual generated local pointer carrier")
    }
    root.WriteString("\n// One process-wide initialized ordinary resource library.\n")
    root.WriteString("static GO_LIBRARY_CLAIMED: std::sync::atomic::AtomicBool = std::sync::atomic::AtomicBool::new(false);\n")
    if r.errorTupleScope!=nil||r.factoryErrorScope!=nil{
        root.WriteString("#[derive(Clone, Copy, Debug, PartialEq, Eq)]\npub struct GoLibraryErrorClass { pub package: &'static str, pub variable: &'static str }\n")
    }
    root.WriteString("pub struct GoLibrarySession { ready: bool, _thread: std::marker::PhantomData<std::rc::Rc<()>> }\n")
    fmt.Fprintf(root,"pub struct GoLibraryHandle<'session> { session: &'session mut GoLibrarySession, receiver: %s }\n",ptr)
    root.WriteString("impl GoLibrarySession {\n    pub fn initialize() -> Option<Self> {\n")
    root.WriteString("    if GO_LIBRARY_CLAIMED.compare_exchange(false, true, std::sync::atomic::Ordering::AcqRel, std::sync::atomic::Ordering::Acquire).is_err() { return None; }\n")
    if err=e.writePackageInitializers(root);err!=nil{return err}
    root.WriteString("    Some(Self { ready: true, _thread: std::marker::PhantomData })\n    }\n")
    paramsFor:=func(f *IRFunction,positions,stringPositions []int)([]string,[]string,error){
        args:=[]string{};params:=[]string{"&mut self"}
        for j,id:=range f.Params{
            name:=fmt.Sprintf("arg_%d",j)
            rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return nil,nil,err}
            if slices.Contains(positions,j){
                if rt!="crate::go_memory::Slice<u8>"||!typedIRInitializedLibraryByteSlice(e.p.Types[e.p.Symbols[id].Type].Go){
                    return nil,nil,fmt.Errorf("different actual receiver byte input carrier")
                }
                rt="Option<&[u8]>"
            }
            if slices.Contains(stringPositions,j){
                if slices.Contains(positions,j)||rt!="Vec<u8>"||!typedIRInitializedLibraryResourceRawString(e.p.Types[e.p.Symbols[id].Type].Go){
                    return nil,nil,fmt.Errorf("different actual resource factory raw Go string input carrier")
                }
                rt="&[u8]"
            }
            args=append(args,name);params=append(params,name+": "+rt)
        }
        return args,params,nil
    }
    args,params,err:=paramsFor(r.factory.frame,r.factory.ByteInputParameters,r.factory.StringInputParameters);if err!=nil{return err}
    if r.factoryCopy!=(len(r.factory.ByteInputParameters)!=0)||r.factoryString!=(len(r.factory.StringInputParameters)!=0)||r.factoryCopy&&r.factoryString{return fmt.Errorf("different actual selected resource factory input copy positions")}
    if r.factoryError{
        rt,err:=e.rustType(e.p.Symbols[r.factory.frame.Results[1]].Type)
        if err!=nil||rt!="crate::go_interface::InterfaceValue"||r.factoryErrorScope==nil||!r.factory.PointerErrorPair{
            return fmt.Errorf("different actual checked local pointer/error factory carrier")
        }
        prefix:="open_error_"
        if r.factoryCopy{prefix="open_copy_in_error_"}
        if r.factoryString{prefix="open_raw_string_error_"}
        fmt.Fprintf(root,"    pub fn %s%s(%s) -> (Option<GoLibraryHandle<'_>>, Option<GoLibraryErrorClass>) {\n",prefix,r.factory.Name,strings.Join(params,", "))
        root.WriteString("        assert!(self.ready, \"Go library session poisoned\");\n        self.ready = false;\n")
        if err:=typedIRInitializedLibraryResourceWriteByteCopies(root,args,r.factory.ByteInputParameters);err!=nil{return err}
        if err:=typedIRInitializedLibraryResourceWriteRawStringCopies(root,args,r.factory.StringInputParameters);err!=nil{return err}
        fmt.Fprintf(root,"        let (receiver, error) = %s(%s);\n",e.symbol(r.factory.Symbol),strings.Join(args,", "))
        if err:=typedIRInitializedLibraryWriteErrorIdentity(e,root,r.factory.Symbol,r.factoryErrorScope);err!=nil{return err}
        root.WriteString("        let nil = receiver.is_nil();\n        self.ready = true;\n        let handle = if nil { None } else { Some(GoLibraryHandle { session: self, receiver }) };\n        (handle, error)\n    }\n}\n")
    }else{
        fmt.Fprintf(root,"    pub fn open_%s(%s) -> Option<GoLibraryHandle<'_>> {\n",r.factory.Name,strings.Join(params,", "))
        root.WriteString("        assert!(self.ready, \"Go library session poisoned\");\n        self.ready = false;\n")
        fmt.Fprintf(root,"        let receiver = %s(%s);\n",e.symbol(r.factory.Symbol),strings.Join(args,", "))
        root.WriteString("        let nil = receiver.is_nil();\n        self.ready = true;\n        if nil { None } else { Some(GoLibraryHandle { session: self, receiver }) }\n    }\n}\n")
    }
    root.WriteString("impl<'session> GoLibraryHandle<'session> {\n")
    for _,row:=range r.methods{
        f:=row.frame
        receiver,err:=e.rustType(e.p.Symbols[f.Receiver].Type);if err!=nil{return err}
        if receiver!=ptr{return fmt.Errorf("different actual checked pointer method receiver carrier")}
        args,params,err:=paramsFor(f,row.ByteInputParameters,row.StringInputParameters);if err!=nil{return err}
        if len(row.StringInputParameters)!=0&&(!r.factoryString||len(row.ByteInputParameters)!=0||row.ByteErrorTuple||row.ByteSnapshot){
            return fmt.Errorf("different actual selected pointer receiver raw Go string input positions")
        }
        rets:=[]string{}
        for _,id:=range f.Results{rt,err:=e.rustType(e.p.Symbols[id].Type);if err!=nil{return err};rets=append(rets,rt)}
        name,ret:="call_"+row.Name,irResultType(rets)
        if len(row.ByteInputParameters)!=0{name="copy_in_"+row.Name}
        if row.ByteErrorTuple{
            if len(rets)!=2||rets[0]!="crate::go_memory::Slice<u8>"||rets[1]!="crate::go_interface::InterfaceValue"||r.errorTupleScope==nil{
                return fmt.Errorf("different actual receiver byte/error result carriers")
            }
            name,ret="byte_error_"+row.Name,"(Option<Vec<u8>>, Option<GoLibraryErrorClass>)"
            if len(row.ByteInputParameters)!=0{name="copy_in_byte_error_"+row.Name}
        }else if row.RawStringResult{
            if !r.factoryString||row.ByteSnapshot||len(row.ByteInputParameters)!=0||
                len(rets)!=1||rets[0]!="Vec<u8>"||!typedIRInitializedLibraryResourceRawString(e.p.Types[e.p.Symbols[f.Results[0]].Type].Go){
                return fmt.Errorf("different actual raw Go string method result carrier")
            }
            name,ret="raw_string_"+row.Name,"Vec<u8>"
        }else if row.ByteSnapshot{
            if len(rets)!=1||rets[0]!="crate::go_memory::Slice<u8>"||!typedIRInitializedLibraryByteSlice(e.p.Types[e.p.Symbols[f.Results[0]].Type].Go){
                return fmt.Errorf("different actual byte snapshot method result")
            }
            name,ret="snapshot_"+row.Name,"Option<Vec<u8>>"
            if len(row.ByteInputParameters)!=0{name="copy_in_snapshot_"+row.Name}
        }
        if len(row.StringInputParameters)!=0{name="raw_string_in_"+row.Name}
        fmt.Fprintf(root,"    pub fn %s(%s) -> %s {\n",name,strings.Join(params,", "),ret)
        root.WriteString("        assert!(self.session.ready, \"Go library session poisoned\");\n        self.session.ready = false;\n")
        if err:=typedIRInitializedLibraryResourceWriteByteCopies(root,args,row.ByteInputParameters);err!=nil{return err}
        if err:=typedIRInitializedLibraryResourceWriteRawStringCopies(root,args,row.StringInputParameters);err!=nil{return err}
        sampled:=append([]string{"self.receiver.clone()"},args...)
        fmt.Fprintf(root,"        let result = %s(%s);\n",e.symbol(row.Symbol),strings.Join(sampled,", "))
        if row.ByteErrorTuple{
            if err:=typedIRInitializedLibraryWriteErrorTuple(e,root,row.errorRoot(),r.errorTupleScope);err!=nil{return err}
        }else if row.ByteSnapshot{root.WriteString("        let result = if result.is_nil() { None } else { Some(result.to_vec()) };\n")}
        root.WriteString("        self.session.ready = true;\n        result\n    }\n")
    }
    root.WriteString("}\n")
    extended:=len(r.copiedMethodNames)+len(r.errorMethodNames)!=0
    schema,status:="go2rust-ordinary-initialized-library-resource/v1","actual_checked_local_pointer_factory_and_receiver_emission_not_executed"
    if extended{schema,status="go2rust-ordinary-initialized-library-resource/v2","actual_checked_local_pointer_factory_and_extended_receiver_emission_not_executed"}
    if r.factoryError{schema,status="go2rust-ordinary-initialized-library-resource/v3","actual_checked_local_pointer_error_factory_and_receiver_emission_not_executed"}
    if r.factoryCopy{schema,status="go2rust-ordinary-initialized-library-resource/v4","actual_checked_copied_input_local_pointer_error_factory_and_receiver_emission_not_executed"}
    if r.factoryString{schema,status="go2rust-ordinary-initialized-library-resource/v5","actual_checked_raw_string_input_local_pointer_error_factory_and_receiver_emission_not_executed"}
    copies,rawResults,rawMethodInputs:=false,false,false
    for _,row:=range r.methods{
        if len(row.ByteInputParameters)!=0{copies=true}
        if row.RawStringResult{rawResults=true}
        if len(row.StringInputParameters)!=0{rawMethodInputs=true}
    }
    if rawResults{schema,status="go2rust-ordinary-initialized-library-resource/v6","actual_checked_raw_string_input_and_owned_string_result_local_pointer_error_factory_and_receiver_emission_not_executed"}
    if rawMethodInputs{schema,status="go2rust-ordinary-initialized-library-resource/v7","actual_checked_raw_string_input_local_pointer_error_factory_and_copied_string_receiver_emission_not_executed"}
    receipt:=struct{
        Schema,Status,Package,Nominal string
        Factory typedIRInitializedLibraryResourceRoot
        Methods []typedIRInitializedLibraryResourceRoot
        InitPackages []IRPackageID
        PrivateGoPointerCarrier,BorrowsInitializedSession,PreservesNilPointer,ActualPointerReceiverCopies,
            PublicRawGoPointer,PublicClone,ImplicitCloseOnDrop,UniqueGoAliasClaim,ConcurrentSession,RetryAfterFailure bool
        IndependentByteInputCopies bool `json:",omitempty"`
        PreservesInputNilEmpty bool `json:",omitempty"`
        OwnedByteErrorPairs bool `json:",omitempty"`
        PreservesPointerAndError bool `json:",omitempty"`
        IndependentFactoryByteInputCopies bool `json:",omitempty"`
        PreservesFactoryInputNilEmpty bool `json:",omitempty"`
        IndependentFactoryRawStringInputCopies bool `json:",omitempty"`
        FactoryRawStringBytes bool `json:",omitempty"`
        OwnedRawStringResults bool `json:",omitempty"`
        IndependentMethodRawStringInputCopies bool `json:",omitempty"`
    }{schema,status,
        r.owner.Type.Path(),r.nominal.Obj().Name(),r.factory,r.methods,append([]IRPackageID(nil),e.p.InitPackages...),
        true,true,true,true,false,false,false,false,false,false,copies,copies,r.errorTupleScope!=nil,r.factoryError,r.factoryCopy,r.factoryCopy,r.factoryString,r.factoryString,rawResults,rawMethodInputs}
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
    if r.errorTupleScope!=nil{
        raw,err:=r.errorReceipt();if err!=nil{return err}
        out["go2rust-initialized-library-resource-byte-error-results.json"]=raw
    }
    if r.factoryErrorScope!=nil{
        raw,err:=r.factoryErrorReceipt();if err!=nil{return err}
        out["go2rust-initialized-library-resource-factory-error-result.json"]=raw
    }
    return nil
}

func prepareTypedIRInitializedLibraryResource(p *IRProgram,factory string,methods []string,byteMethods ...[]string)(*typedIRInitializedLibraryPlan,error){
    return prepareTypedIRInitializedLibraryResourceForFactory(p,factory,false,methods,byteMethods...)
}
func prepareTypedIRInitializedLibraryResourceForFactory(p *IRProgram,factory string,factoryError bool,methods []string,byteMethods ...[]string)(*typedIRInitializedLibraryPlan,error){
    return prepareTypedIRInitializedLibraryResourceForMode(p,factory,factoryError,false,methods,byteMethods...)
}
func prepareTypedIRInitializedLibraryResourceForMode(p *IRProgram,factory string,factoryError,factoryCopy bool,methods []string,byteMethods ...[]string)(*typedIRInitializedLibraryPlan,error){
    return prepareTypedIRInitializedLibraryResourceForInputMode(p,factory,factoryError,factoryCopy,false,methods,byteMethods...)
}
func prepareTypedIRInitializedLibraryResourceForInputMode(p *IRProgram,factory string,factoryError,factoryCopy,factoryString bool,methods []string,byteMethods ...[]string)(*typedIRInitializedLibraryPlan,error){
    _,roots,err:=typedIRInitializedLibraryResourceNamesInputMode(p,factory,factoryError,factoryCopy,factoryString,methods,byteMethods...)
    if err!=nil{return nil,err}
    b,q,err:=typedIRInitializedLibraryBindingsForRoots(p,roots)
    if err!=nil{return nil,err}
    r,err:=typedIRInitializedLibraryResourceForInputMode(p,b,q,factory,factoryError,factoryCopy,factoryString,methods,byteMethods...)
    if err!=nil{return nil,err}
    return &typedIRInitializedLibraryPlan{program:p,bindings:b,planner:q,owner:r.owner,resource:r},nil
}

func runTypedIRInitializedLibraryResource(src,selector,out,factory string,methods []string,byteMethods ...[]string)int{
    return runTypedIRInitializedLibraryResourceForFactory(src,selector,out,factory,false,methods,byteMethods...)
}
func runTypedIRInitializedLibraryResourceForFactory(src,selector,out,factory string,factoryError bool,methods []string,byteMethods ...[]string)int{
    return runTypedIRInitializedLibraryResourceForMode(src,selector,out,factory,factoryError,false,methods,byteMethods...)
}
func runTypedIRInitializedLibraryResourceForMode(src,selector,out,factory string,factoryError,factoryCopy bool,methods []string,byteMethods ...[]string)int{
    return runTypedIRInitializedLibraryResourceForInputMode(src,selector,out,factory,factoryError,factoryCopy,false,methods,byteMethods...)
}
func runTypedIRInitializedLibraryResourceForInputMode(src,selector,out,factory string,factoryError,factoryCopy,factoryString bool,methods []string,byteMethods ...[]string)int{
    p,err:=loadTypedIR(src,selector,"omit")
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    fresh,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
    if err!=nil{fail("typed-ir-initialized-library",err.Error())}
    plan,err:=prepareTypedIRInitializedLibraryResourceForInputMode(p,factory,factoryError,factoryCopy,factoryString,methods,byteMethods...)
    if err!=nil{typedIRReport(p,err)}
    if err=emitTypedIRInitializedLibrary(p,plan.planner,plan);err!=nil{typedIRReport(p,err)}
    if err=p.checkSourceSnapshot();err!=nil{fail("typed-ir-initialized-library",err.Error())}
    same,err:=typedIRSelectedSourceOutput(p.Compiler.root,fresh)
    if err!=nil||same!=fresh{fail("typed-ir-initialized-library","changed exact fresh initialized resource output")}
    if err=p.Compiler.publishFiles(fresh,"none");err!=nil{fail("typed-ir-initialized-library",err.Error())}
    fmt.Printf("typed-ir: generated initialized ordinary library with one local pointer factory and %d selected receiver methods\n",len(plan.resource.methods))
    return 0
}

func (r *typedIRInitializedLibraryResourcePlan)factoryErrorReceipt()([]byte,error){
    if r==nil||!r.factoryError||!r.factory.PointerErrorPair||r.factoryErrorScope==nil||r.factoryErrorScope.flow!=nil||
        len(r.factoryErrorScope.returns)!=1||len(r.factoryErrorScope.returns[r.factory.Symbol])==0{
        return nil,fmt.Errorf("missing actual checked pointer/error factory result scope")
    }
    schema,status:="go2rust-initialized-library-resource-factory-error-result/v1","actual_checked_local_pointer_and_initialized_error_factory_result_emission_not_executed"
    if r.factoryCopy{schema,status="go2rust-initialized-library-resource-factory-error-result/v2","actual_checked_independent_copied_byte_inputs_local_pointer_and_initialized_error_factory_result_emission_not_executed"}
    if r.factoryString{schema,status="go2rust-initialized-library-resource-factory-error-result/v3","actual_checked_raw_go_string_inputs_local_pointer_and_initialized_error_factory_result_emission_not_executed"}
    receipt:=struct{
        Schema,Status,Package,Nominal string
        Factory typedIRInitializedLibraryResourceRoot
        Returns []typedIRInitializedLibraryErrorReturn
        SingletonRoots []typedIRInitializedLibraryErrorRoot
        PreservesSimultaneousPointerAndError,PreservesNilPointer,ActualErrorIdentity,
            PrivateGoPointerCarrier,BorrowsInitializedSession,PublicRawGoErrors,PublicRawGoPointer bool
        IndependentFactoryByteInputCopies bool `json:",omitempty"`
        PreservesFactoryInputNilEmpty bool `json:",omitempty"`
        IndependentFactoryRawStringInputCopies bool `json:",omitempty"`
        FactoryRawStringBytes bool `json:",omitempty"`
    }{schema,status,
        r.owner.Type.Path(),r.nominal.Obj().Name(),r.factory,r.factoryErrorScope.returns[r.factory.Symbol],r.factoryErrorScope.roots,
        true,true,true,true,true,false,false,r.factoryCopy,r.factoryCopy,r.factoryString,r.factoryString}
    raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}

func typedIRInitializedLibraryResourceWriteByteCopies(root *strings.Builder,args []string,positions []int)error{
    previous:=-1
    for _,position:=range positions{
        if position<=previous||position<0||position>=len(args){return fmt.Errorf("different actual ordered resource byte input parameter")}
        previous=position
        arg:=args[position]
        fmt.Fprintf(root,"        let %s = match %s { None => crate::go_memory::Slice::<u8>::default(), Some(bytes) => crate::go_memory::Slice::<u8>::literal(bytes.to_vec()) };\n",arg,arg)
    }
    return nil
}

func typedIRInitializedLibraryResourceWriteRawStringCopies(root *strings.Builder,args []string,positions []int)error{
    previous:=-1
    for _,position:=range positions{
        if position<=previous||position<0||position>=len(args){return fmt.Errorf("different actual ordered resource raw Go string input parameter")}
        previous=position
        arg:=args[position]
        fmt.Fprintf(root,"        let %s = %s.to_vec();\n",arg,arg)
    }
    return nil
}
