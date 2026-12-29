package compiler

import (
    "go/ast"
    "go/types"
)

// A finite by-value source type proof, independent of any particular
// scalar runtime/profile. The caller continues to own all operations,
// storage/aliasing and emission. Concretely instantiated named records
// retain their original checked type and field identities; a nominal
// record is not admitted merely because another has the same shape.
func typedIRProvedFiniteConcreteValueType(t types.Type,sizes types.Sizes)bool{
    if t==nil||sizes==nil{return false}
    active,done:=map[types.Type]bool{},map[types.Type]bool{}
    budget:=256
    var visit func(types.Type,int)bool
    visit=func(original types.Type,depth int)bool{
        if original==nil||depth>16||budget<=0{return false}
        budget--
        t:=types.Unalias(original)
        if active[t]{return false}
        if done[t]{return true}
        active[t]=true
        defer delete(active,t)
        if n,ok:=t.(*types.Named);ok{
            origin:=n.Origin()
            if origin==nil||origin.Obj()==nil||n.Obj()==nil||n.Obj()!=origin.Obj(){return false}
            nArgs:=n.TypeArgs().Len()
            if nArgs!=0||origin.TypeParams().Len()!=0{
                if n==origin||nArgs==0||nArgs!=origin.TypeParams().Len(){return false}
                template,ok:=origin.Underlying().(*types.Struct)
                actual,yes:=n.Underlying().(*types.Struct)
                if !ok||!yes||template.NumFields()!=actual.NumFields(){return false}
                args:=make([]types.Type,nArgs)
                for j:=range args{
                    args[j]=n.TypeArgs().At(j)
                    if !visit(args[j],depth+1){return false}
                }
                reconstructed,err:=types.Instantiate(types.NewContext(),origin,args,true)
                selected,ok:=reconstructed.(*types.Named)
                if err!=nil||!ok||selected.Origin()!=origin||!types.Identical(selected,n){return false}
                concrete,ok:=selected.Underlying().(*types.Struct)
                if !ok||!types.Identical(concrete,actual)||concrete.NumFields()!=actual.NumFields(){return false}
                actualFields,checkedFields:=make([]*types.Var,actual.NumFields()),make([]*types.Var,actual.NumFields())
                for j:=range actualFields{
                    a,c,o:=actual.Field(j),concrete.Field(j),template.Field(j)
                    if a==nil||c==nil||o==nil||a.Origin()!=o.Origin()||c.Origin()!=o.Origin()||
                        types.Id(a.Pkg(),a.Name())!=types.Id(c.Pkg(),c.Name())||
                        a.Embedded()!=c.Embedded()||a.Embedded()!=o.Embedded()||
                        actual.Tag(j)!=concrete.Tag(j)||actual.Tag(j)!=template.Tag(j)||
                        !types.Identical(a.Type(),c.Type()){return false}
                    actualFields[j],checkedFields[j]=a,c
                }
                a,c:=sizes.Offsetsof(actualFields),sizes.Offsetsof(checkedFields)
                if len(a)!=len(c)||sizes.Sizeof(n)<0||sizes.Sizeof(n)!=sizes.Sizeof(selected)||
                    sizes.Alignof(n)<=0||sizes.Alignof(n)!=sizes.Alignof(selected){return false}
                for j:=range a{if a[j]<0||a[j]!=c[j]{return false}}
            }
        }
        ok:=false
        switch u:=t.Underlying().(type){
        case *types.Basic:
            switch u.Kind(){
            case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
                types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64,
                types.Complex64,types.Complex128:ok=true
            }
        case *types.Struct:
            if u.NumFields()>budget{return false}
            ok=true
            for j:=0;j<u.NumFields();j++{if !visit(u.Field(j).Type(),depth+1){ok=false;break}}
        case *types.Array:
            ok=u.Len()>=0&&visit(u.Elem(),depth+1)
        }
        if !ok||sizes.Sizeof(t)<0||sizes.Alignof(t)<=0{return false}
        done[t]=true
        return true
    }
    return visit(t,0)
}
func typedIRProvedInstantiatedValueRecord(t types.Type,sizes types.Sizes)bool{
    if t==nil{return false}
    n,ok:=types.Unalias(t).(*types.Named)
    if !ok||n.TypeArgs().Len()==0||n.Origin()==n{return false}
    if _,ok:=n.Underlying().(*types.Struct);!ok{return false}
    return typedIRProvedFiniteConcreteValueType(n,sizes)
}

// A concrete generated value-only frame retains its checked source
// body, instance graph, formal/result/receiver bindings and actual
// concrete signature. This helper neither forms a new callable nor
// grants an operation. The caller restricts each actual use.
func typedIRProvedConcreteValueFrame(b *typedIRInstanceBindings,f *IRFunction)bool{
    if b==nil||b.Program==nil||f==nil||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||
        len(f.Captures)+len(f.CapturedCells)!=0||!typedIRStaticCallableFamilyBody(b,f){return false}
    p:=b.Program
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.Origin==nil||inst.Signature==nil||inst.Manual!=nil||inst.LocalResource!=nil||inst.Signature.Variadic(){return false}
    source,_:=inst.Origin.Type().(*types.Signature)
    if source==nil||len(inst.Args)==0||len(inst.Args)!=typedIRParamLen(source.RecvTypeParams())+typedIRParamLen(source.TypeParams()){
        return false
    }
    ordinal:=0
    for _,list:=range []*types.TypeParamList{source.RecvTypeParams(),source.TypeParams()}{
        for j:=0;j<typedIRParamLen(list);j++{
            param:=list.At(j)
            actual:=inst.Args[ordinal];ordinal++
            substituted,err:=b.Graph.ActualType(f.Instance,param)
            if err!=nil||!types.Identical(actual,substituted)||!typedIRProvedFiniteConcreteValueType(actual,p.GoSizes){return false}
            constraint,err:=b.Graph.ActualType(f.Instance,param.Constraint())
            if err!=nil||constraint==nil{return false}
            contract,ok:=constraint.Underlying().(*types.Interface)
            if !ok||!types.Satisfies(actual,contract.Complete()){return false}
        }
    }
    resolved,err:=b.Graph.ActualType(f.Instance,source)
    actual,ok:=resolved.(*types.Signature)
    if err!=nil||!ok||actual.Variadic()||typedIRParamLen(actual.TypeParams())!=0||
        !types.Identical(typedIRSignatureWithoutReceiver(actual),typedIRSignatureWithoutReceiver(inst.Signature)){return false}
    if inst.Signature.Recv()!=nil{
        if actual.Recv()==nil||source.Recv()==nil||f.Receiver==0||
            !types.Identical(actual.Recv().Type(),inst.Signature.Recv().Type())||
            !typedIRProvedInstantiatedValueRecord(actual.Recv().Type(),p.GoSizes)||
            b.locals[f.Instance][source.Recv()]!=f.Receiver{return false}
    }else if actual.Recv()!=nil||source.Recv()!=nil||f.Receiver!=0{return false}
    for _,tuple:=range []*types.Tuple{inst.Signature.Params(),inst.Signature.Results()}{
        for j:=0;j<tuple.Len();j++{if !typedIRProvedFiniteConcreteValueType(tuple.At(j).Type(),p.GoSizes){return false}}
    }
    for j,id:=range f.Params{
        original:=source.Params().At(j)
        if original.Name()!=""&&original.Name()!="_"&&b.locals[f.Instance][original]!=id{return false}
    }
    return true
}

// A sole multi-result expression is one evaluation, not an independent
// expression per method input. Initially own only a checked ordinary
// direct zero-argument local producer, no contextual conversions or
// startup/retained/interface/callback producer. The old one-expression
// per-argument proof remains unchanged.
func typedIRProvedValueRecordTupleArgument(b *typedIRInstanceBindings,f *IRFunction,call IRInstr,index *typedIRStaticCallableIndex,edge *typedIRStaticCallableEdge,formation,invocation typedIRStaticCallablePosition)bool{
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.InitOwner||index==nil||!index.matches(b,f)||
        edge==nil||edge.sourceCall==nil||edge.ref.Signature==nil||edge.ref.Signature.Variadic()||
        len(edge.sourceCall.Args)!=1||len(call.Inputs)<2||len(call.Inputs)!=edge.ref.Signature.Params().Len()||
        formation.block!=invocation.block{return false}
    inner,ok:=edge.sourceCall.Args[0].(*ast.CallExpr)
    if !ok||inner.Ellipsis.IsValid()||len(inner.Args)!=0{return false}
    p:=b.Program
    source:=index.base.source
    if source==nil||source.Info==nil{return false}
    checked:=source.Info.TypeOf(inner)
    if checked==nil{return false}
    actual,err:=b.Graph.ActualType(f.Instance,checked)
    tuple,ok:=actual.(*types.Tuple)
    if err!=nil||!ok||tuple.Len()!=len(call.Inputs){return false}
    producer,ok:=index.producer(call.Inputs[0]);at:=index.positions[call.Inputs[0]]
    if !ok||producer.Op!=IRCall||producer.Callee!=0||producer.Symbol==0||producer.Instance==0||
        producer.Ellipsis||len(producer.Inputs)!=0||len(producer.Results)!=tuple.Len()||
        producer.Span!=p.SpanNode(inner)||at.block!=formation.block||
        !index.dominates(formation,at)||!index.dominates(at,invocation){return false}
    expr,owner,parent,ok:=index.base.sourceLookup(producer.Span,func(e ast.Expr)bool{return e==inner})
    actualOwner,actualParent:=typedIRMethodSiteSourceOwner(b,f,inner)
    if !ok||expr!=inner||owner!=source||parent!=index.base.parent||actualOwner!=owner||actualParent!=parent{return false}
    target,ok:=typedIRRegionDirectTarget(b,f,producer)
    if !ok||target==nil||target.Receiver!=0||target.Closure!=0||target.InitOwner{return false}
    checkedTarget:=b.Graph.Instance(target.Instance)
    if checkedTarget==nil||checkedTarget.Signature==nil||checkedTarget.Signature.Recv()!=nil||
        checkedTarget.Signature.Variadic()||checkedTarget.Signature.Params().Len()!=0||
        !types.Identical(checkedTarget.Signature.Results(),tuple){return false}
    counts:=map[IRValueID]int{}
    for j,id:=range call.Inputs{
        want:=edge.ref.Signature.Params().At(j).Type()
        if id==0||producer.Results[j]!=id||index.definitions[id]!=1||index.positions[id]!=at||
            !types.Identical(tuple.At(j).Type(),want)||
            !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,id),want){return false}
        if _,seen:=counts[id];seen{return false}
        counts[id]=0
    }
    // Every sampled component has just the actual outer input as its
    // whole-frame physical consumer, including physically dead rows.
    use:=func(id IRValueID){if _,seen:=counts[id];seen{counts[id]++}}
    for _,place:=range f.Places{use(place.Base);use(place.Index)}
    for _,block:=range f.Blocks{
        for _,v:=range block.Term.Inputs{use(v)}
        for _,op:=range block.Instrs{
            use(op.Callee)
            for _,v:=range op.Inputs{use(v)}
            for _,choice:=range op.SelectCases{use(choice.Channel);use(choice.Send)}
        }
    }
    for _,count:=range counts{if count!=1{return false}}
    // One already authenticated result proves the complete physical
    // producer graph and checked original source effect once. Exact
    // ordered result identity above covers all other components.
    return typedIRExplicitSameBlockArgumentEvents(index,inner,call.Inputs[0],formation,invocation)&&
        typedIRExplicitSameBlockArgumentTail(index,at,invocation,nil)
}

// Only an actual syntactic bound value method immediately invoked by
// its sole consumer may join this new value-record frame profile.
// Reuse the existing concrete checked static edge and receiver storage
// and chronology proof. There is no arbitrary retained callable grant.
func typedIRProvedImmediateValueRecordMethod(b *typedIRInstanceBindings,f *IRFunction,call IRInstr,index *typedIRStaticCallableIndex)(*typedIRStaticCallableEdge,bool){
    if b==nil||index==nil||f==nil||call.Op!=IRCall||call.Callee==0||call.Ellipsis{return nil,false}
    edge,err:=typedIRCheckedStaticConcreteValueMethodEdgeWithIndex(b,f,call,index)
    if err!=nil||edge==nil||edge.sourceCall==nil||edge.target==nil||
        edge.ref.Kind!=typedIRBoundMethod||edge.ref.ReceiverMode!=typedIRCopyReceiver||
        edge.ref.DynamicInterface||edge.ref.Indirect||len(edge.ref.ReceiverPath)!=0||
        !typedIRMethodSiteIdentical(edge.ref.ReceiverType,edge.ref.DeclaredReceiver)||
        !typedIRProvedInstantiatedValueRecord(edge.ref.DeclaredReceiver,b.Program.GoSizes)||
        !typedIRProvedConcreteValueFrame(b,edge.target)||
        edge.constructorBlock!=edge.callBlock||edge.ref.Signature==nil||edge.ref.Signature.Variadic(){return nil,false}
    formation:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex}
    invocation:=typedIRStaticCallablePosition{edge.callBlock,edge.callIndex}
    constructor:=f.Blocks[formation.block].Instrs[formation.index]
    if constructor.Op!=IRMethodRef||constructor.Receiver!=IRReceiverCopy{return nil,false}
    if len(edge.sourceCall.Args)!=len(call.Inputs){
        if !typedIRProvedValueRecordTupleArgument(b,f,call,index,edge,formation,invocation){return nil,false}
        return edge,true
    }
    // The static edge above already rejoined the concrete local source
    // receiver and its complete sampled storage window. The separate
    // checkedBoundMethodSite API is for external native targets only.
    source:=b.Program.SourcePackage(f.Package)
    proof:=&typedIRExplicitReceiverStorage{b:b,p:b.Program,f:f,index:index,source:source,
        activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{},operandBlock:invocation.block,complexRecordArguments:true}
    previous:=formation
    var conversions []IRValueID
    for j,arg:=range edge.sourceCall.Args{
        want:=edge.ref.Signature.Params().At(j).Type()
        proof.after=previous
        root,ok:=proof.assignedValue(arg,b.Program.SpanNode(edge.sourceCall),call.Inputs[j],want,invocation,0,true)
        if !ok||!typedIRExplicitSameBlockArgumentEvents(index,arg,root,previous,invocation){return nil,false}
        if root!=call.Inputs[j]{conversions=append(conversions,call.Inputs[j])}
        previous=index.positions[root]
    }
    if !typedIRExplicitSameBlockArgumentTail(index,previous,invocation,conversions){return nil,false}
    return edge,true
}

// Only the ordinary concrete value-record method census may construct
// a per-file index for a synthetic package-variable initialization
// frame. Authenticate the actual checker InitOrder roots, actual
// selected file and same graph owner. Source expressions are indexed
// by this file; producers/uses and CFG still cover the entire frame.
func typedIRValueRecordInitStaticIndex(b *typedIRInstanceBindings,f *IRFunction,fileID IRFileID,files *typedIRRecursiveMethodFileIndex)*typedIRStaticCallableIndex{
    if b==nil||b.Program==nil||f==nil||!f.InitOwner||fileID==0||int(fileID)>=len(b.Program.Files){return nil}
    p:=b.Program
    source,parent,roots:=typedIRMethodSiteSourceRoots(b,f)
    if source==nil||parent==nil||!parent.InitOwner||len(roots)==0{return nil}
    file:=p.Files[fileID]
    if file.ID!=fileID||file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=fileID{return nil}
    base:=newTypedIRCheckedMethodExpressionIndex(b,p,f,source,parent,files.expressions(p,fileID),roots,fileID)
    return newTypedIRStaticCallableIndexFromCheckedBase(b,f,base)
}
func typedIRValueRecordInitSourceOwnsCall(index *typedIRStaticCallableIndex,edge *typedIRStaticCallableEdge,call IRInstr)bool{
    if index==nil||index.base==nil||index.f==nil||!index.f.InitOwner||edge==nil||edge.sourceCall==nil||index.base.sourceFile!=call.Span.File{return false}
    if index.p.SpanNode(edge.sourceCall)!=call.Span||!index.base.frame[edge.sourceCall]{return false}
    expr,source,parent,ok:=index.base.sourceLookup(call.Span,func(e ast.Expr)bool{
        c,yes:=e.(*ast.CallExpr);return yes&&c==edge.sourceCall
    })
    owner,inst:=typedIRMethodSiteSourceOwner(index.bindings,index.f,edge.sourceCall)
    return ok&&expr==edge.sourceCall&&source==index.base.source&&parent==index.base.parent&&owner==source&&inst==parent
}

// The admitted method constructor and its exact immediate consumer
// are accounted for together. Reject every retained/explicit/other
// method-reference that targets a newly admitted concrete value frame,
// even when its callable signature happens not to mention that payload.
func typedIRProvedValueRecordMethodRows(b *typedIRInstanceBindings,f *IRFunction)(map[typedIRStaticCallablePosition]bool,bool){
    rows:=map[typedIRStaticCallablePosition]bool{}
    if b==nil||f==nil{return rows,true}
    var index *typedIRStaticCallableIndex
    var files *typedIRRecursiveMethodFileIndex
    // The source owner of a synthetic InitOwner may span files. Each
    // lazy file index independently retains the whole physical frame.
    var initIndices map[IRFileID]*typedIRStaticCallableIndex
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if i.Op!=IRCall||i.Callee==0{continue}
            if files==nil{files=newTypedIRRecursiveMethodFileIndex(b.Program)}
            if f.InitOwner{
                if initIndices==nil{initIndices=map[IRFileID]*typedIRStaticCallableIndex{}}
                var seen bool
                index,seen=initIndices[i.Span.File]
                if !seen{index=typedIRValueRecordInitStaticIndex(b,f,i.Span.File,files);initIndices[i.Span.File]=index}
            }else if index==nil{index=newTypedIRStaticCallableIndex(b,f,files)}
            if index==nil{continue}
            ctor,ok:=index.producer(i.Callee)
            if !ok||ctor.Op!=IRMethodRef||ctor.Symbol==0{continue}
            target:=b.Program.Function(ctor.Symbol)
            if target==nil||target.Receiver==0||!typedIRProvedConcreteValueFrame(b,target){continue}
            edge,ok:=typedIRProvedImmediateValueRecordMethod(b,f,i,index)
            if !ok||f.InitOwner&&!typedIRValueRecordInitSourceOwnsCall(index,edge,i){return nil,false}
            if edge.callBlock!=block.ID||edge.callIndex!=j{return nil,false}
            a,c:=typedIRStaticCallablePosition{edge.constructorBlock,edge.constructorIndex},typedIRStaticCallablePosition{block.ID,j}
            if rows[a]||rows[c]{return nil,false}
            rows[a],rows[c]=true,true
        }
    }
    for _,block:=range f.Blocks[1:]{
        for j,i:=range block.Instrs{
            if (i.Op!=IRMethodRef&&i.Op!=IRFuncRef)||i.Symbol==0{continue}
            target:=b.Program.Function(i.Symbol)
            if target!=nil&&typedIRProvedConcreteValueFrame(b,target)&&!rows[typedIRStaticCallablePosition{block.ID,j}]{
                return nil,false
            }
        }
    }
    return rows,true
}

// A direct ordinary generic free call still uses the existing source
// and actual graph/target/ABI ownership; it does not become an
// unchecked function-value path.
func typedIRProvedConcreteValueDirectCall(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)bool{
    if b==nil||f==nil||i.Op!=IRCall||i.Callee!=0||i.Symbol==0||i.Ellipsis{return false}
    target,ok:=typedIRRegionDirectTarget(b,f,i)
    return ok&&target!=nil&&target.Receiver==0&&typedIRProvedConcreteValueFrame(b,target)
}

