package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// The first PutUvarint provider owns only a checked direct ordinary
// call on an explicitly bounded sampled byte-slice view. If either
// source bound is unknown, or the value needs more bytes than the
// proved length, this is not an admitted call. In particular no short
// write or Go bounds-panic behavior is inferred or replaced.
type typedIRPutUvarintPoint struct{
    block IRBlockID
    index int
    op IRInstr
}

type typedIRPutUvarintSite struct{
    block IRBlockID
    index int
}

// The actual frame is sealed once per concrete stock-provider
// transaction. A later dynamic graph expansion builds a new provider
// and indexes. Individual use checks only rejoin their physical site
// and referenced producer instructions, not the entire body.
type typedIRPutUvarintFrameIndex struct{
    program *IRProgram
    function *IRFunction
    owner *Package
    canonical *types.Func
    actual IRFunction
    sourceCalls map[IRSpan]*ast.CallExpr // checked live lookup, not structural custody
    sourceNodes []ast.Node              // original checked identities, compared directly
    sourceDigest [sha256.Size]byte     // immutable structural body receipt
    producers map[IRValueID]typedIRPutUvarintPoint
    sites map[typedIRPutUvarintSite]bool
    guardChecked bool
    guard *typedIRPutUvarintGuardProof
    suffix *typedIRPutUvarintSuffixProof
    appendGuardChecked bool
    appendGuard *typedIRAppendUvarintGuardProof
    localArrayChecked bool
    localArrays *typedIRPutLocalArrayInventory
    localArraySites map[typedIRPutUvarintSite]typedIRPutLocalArraySite
}

// Capture the whole checked body once, including every nested call's
// exact syntax and physical positions. The separate live node/call
// references establish identity only: do not compare their pointed-to
// mutable content against itself. Deprecated parser object/scope
// back-links are not syntax; checked uses are rejoined at each proof.
func typedIRPutUvarintSourceCalls(p *IRProgram,f *IRFunction)(map[IRSpan]*ast.CallExpr,[]ast.Node,[sha256.Size]byte,bool){
    var digest [sha256.Size]byte
    if p==nil||f==nil||f.Body==nil||f.File==0||int(f.File)>=len(p.Files){return nil,nil,digest,false}
    calls:=map[IRSpan]*ast.CallExpr{}
    var nodes []ast.Node
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if node==nil{return false}
        nodes=append(nodes,node)
        if call,ok:=node.(*ast.CallExpr);ok{
            span:=p.Span(f.File,call)
            if _,exists:=calls[span];exists{calls[span]=nil}else{calls[span]=call}
        }
        return true
    })
    h:=sha256.New()
    // A nil FileSet preserves the actual numeric positions. Do not
    // use source formatting, which can erase structural distinctions.
    if err:=ast.Fprint(h,nil,f.Body,func(name string,_ reflect.Value)bool{return name!="Obj"&&name!="Scope"});err!=nil{
        return nil,nil,digest,false
    }
    copy(digest[:],h.Sum(nil))
    return calls,nodes,digest,true
}

func(x *typedIRPutUvarintFrameIndex) sourceUnchanged()bool{
    calls,nodes,digest,ok:=typedIRPutUvarintSourceCalls(x.program,x.function)
    if !ok||digest!=x.sourceDigest||len(calls)!=len(x.sourceCalls)||len(nodes)!=len(x.sourceNodes){return false}
    for span,saved:=range x.sourceCalls{
        live,exists:=calls[span]
        if !exists||live!=saved{return false}
    }
    for j,saved:=range x.sourceNodes{
        if nodes[j]!=saved{return false}
    }
    return true
}

func(q *typedIRVarintProvider) newPutFrameIndex(f *IRFunction,fn *types.Func)(*typedIRPutUvarintFrameIndex,error){
    if q==nil||q.program==nil||f==nil||fn==nil||fn.Pkg()!=q.stock||f.Body==nil||len(f.Blocks)<2{
        return nil,fmt.Errorf("missing actual binary PutUvarint frame index owner")
    }
    p:=q.program
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return nil,fmt.Errorf("missing checked binary PutUvarint source frame")}
    calls,nodes,digest,ok:=typedIRPutUvarintSourceCalls(p,f)
    if !ok{return nil,fmt.Errorf("missing checked binary PutUvarint call inventory")}
    frame:=&typedIRPutUvarintFrameIndex{program:p,function:f,owner:owner,canonical:fn,
        actual:typedIRInterfaceInventoryCloneBody(f),sourceCalls:calls,sourceNodes:nodes,sourceDigest:digest,
        producers:map[IRValueID]typedIRPutUvarintPoint{},sites:map[typedIRPutUvarintSite]bool{}}
    for j,b:=range frame.actual.Blocks[1:]{
        if b.ID!=IRBlockID(j+1){return nil,fmt.Errorf("invalid actual binary PutUvarint block identity")}
        for index,i:=range b.Instrs{
            if i.Op==IRCall&&q.symbol(i.Symbol)==fn{frame.sites[typedIRPutUvarintSite{b.ID,index}]=true}
            for _,v:=range i.Results{
                if v==0||int(v)>=len(frame.actual.Values)||frame.actual.Values[v].ID!=v{
                    return nil,fmt.Errorf("invalid actual binary PutUvarint SSA result identity")
                }
                if _,exists:=frame.producers[v];exists{return nil,fmt.Errorf("duplicate actual binary PutUvarint SSA producer")}
                frame.producers[v]=typedIRPutUvarintPoint{b.ID,index,i}
            }
        }
    }
    if len(frame.sites)==0{return nil,fmt.Errorf("missing actual direct binary PutUvarint call")}
    return frame,nil
}

func(x *typedIRPutUvarintFrameIndex) matches(q *typedIRVarintProvider,f *IRFunction)bool{
    return x!=nil&&q!=nil&&q.program!=nil&&x.program==q.program&&x.function==f&&f!=nil&&
        q.program.SourcePackage(f.Package)==x.owner&&f.Decl==x.actual.Decl&&f.Body==x.actual.Body&&
        f.File==x.actual.File&&f.Instance==x.actual.Instance&&f.Symbol==x.actual.Symbol&&
        len(f.Blocks)==len(x.actual.Blocks)
}

func(x *typedIRPutUvarintFrameIndex) physical(point typedIRPutUvarintPoint)bool{
    f:=x.function
    if point.block==0||int(point.block)>=len(f.Blocks)||int(point.block)>=len(x.actual.Blocks)||point.index<0{return false}
    now,saved:=f.Blocks[point.block],x.actual.Blocks[point.block]
    return now.ID==point.block&&saved.ID==point.block&&len(now.Instrs)==len(saved.Instrs)&&
        point.index<len(now.Instrs)&&reflect.DeepEqual(now.Instrs[point.index],point.op)&&
        reflect.DeepEqual(saved.Instrs[point.index],point.op)
}

func(x *typedIRPutUvarintFrameIndex) producer(v IRValueID)(typedIRPutUvarintPoint,bool){
    point,ok:=x.producers[v]
    return point,ok&&x.physical(point)
}

// One final linear recheck before stock assets/ordinary emission. No
// per-site proof can evade a changed unrelated producer or source-call
// inventory; the actual frame must still be the same sealed snapshot.
func(q *typedIRVarintProvider) recheckPutIndexes()error{
    if q==nil||q.program==nil{return fmt.Errorf("missing final binary PutUvarint index owner")}
    if len(q.putIndexes)==0{return nil}
    if !q.recheckPutGuardOwners(){return fmt.Errorf("different actual sealed binary PutUvarint guard ownership census")}
    current:=map[*IRFunction]bool{}
    for _,f:=range q.program.Functions{current[f]=true}
    for f,index:=range q.putIndexes{
        if !current[f]||!index.matches(q,f)||!reflect.DeepEqual(index.actual,*f)||
            !index.sourceUnchanged(){
            return fmt.Errorf("different actual sealed binary PutUvarint frame index")
        }
        if !q.recheckPutLocalArrays(index){return fmt.Errorf("different actual checked binary PutUvarint local array source/storage")}
        if index.suffix!=nil&&index.suffix.helper!=nil&&!index.suffix.recheckWidthSource(q,index){
            return fmt.Errorf("different actual checked binary PutUvarint width caller source")
        }
    }
    for f,helper:=range q.putWidthHelpers{
        if !current[f]||!helper.recheck(q,f){return fmt.Errorf("different actual sealed binary PutUvarint width helper index")}
    }
    return nil
}

func typedIRPutUvarintPlain(i IRInstr)bool{
    return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&
        i.DeclaringReceiver==0&&len(i.FieldPath)==0&&len(i.SelectCases)==0&&!i.SelectDefault&&
        !i.Spread&&!i.Ellipsis&&len(i.CompositeKeys)==0&&i.Index==0&&i.Token==token.ILLEGAL
}

func typedIRPutUvarintConst(p *IRProgram,f *IRFunction,point typedIRPutUvarintPoint,value IRValueID,source ast.Expr)bool{
    i:=point.op
    return value!=0&&int(value)<len(f.Values)&&f.Values[value].ID==value&&i.Type!=0&&
        int(i.Type)<len(p.Types)&&f.Values[value].Type==i.Type&&i.Op==IRConst&&typedIRPutUvarintPlain(i)&&
        i.BoundMask==0&&len(i.Places)==0&&len(i.Inputs)==0&&len(i.Results)==1&&i.Results[0]==value&&
        i.Constant!=nil&&i.Constant.Kind()==constant.Int&&source!=nil&&i.Span==p.Span(f.File,source)
}

// An index may be a checked typed integer constant, not just int.
// Require exact normalized source/IR Go type identity and the same
// actual integer memory shape used by memoryIndex's checked i64
// conversion. The caller still proves a nonnegative exact Int64 value.
func typedIRPutUvarintIntegerBound(p *IRProgram,id IRTypeID,source types.Type)bool{
    if p==nil||id==0||int(id)>=len(p.Types)||source==nil{return false}
    lowered:=p.Types[id].Go
    if lowered==nil||!types.Identical(types.Default(source),types.Default(lowered)){return false}
    checked,ok:=types.Default(source).Underlying().(*types.Basic)
    if !ok||checked.Info()&types.IsInteger==0{return false}
    shape,ok:=(irRustEmitter{p:p}).memoryShape(id)
    return ok&&shape.Kind==IRTypeBasic&&shape.Basic>types.Invalid&&int(shape.Basic)<len(types.Typ)&&
        types.Typ[shape.Basic]!=nil&&types.Typ[shape.Basic].Info()&types.IsInteger!=0&&
        types.Identical(types.Default(types.Typ[shape.Basic]),checked)
}

func(q *typedIRVarintProvider) putSufficientView(f *IRFunction,block IRBlockID,instruction int,call IRInstr,fn *types.Func)bool{
    if q==nil||q.program==nil||f==nil||fn==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||len(f.Blocks)<2||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(call.Inputs)!=2{
        return false
    }
    p:=q.program
    if p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||
        p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{
        return false
    }
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil{return false}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    // The original directly selected stock declaration and physical
    // call/view spans must match the actual lowered call and producers.
    frame:=q.putIndexes[f]
    at:=typedIRPutUvarintPoint{block,instruction,call}
    if !frame.matches(q,f)||frame.canonical!=fn||
        !frame.sites[typedIRPutUvarintSite{block,instruction}]||!frame.physical(at){return false}
    source:=frame.sourceCalls[call.Span]
    if source==nil||p.Span(f.File,source)!=call.Span||len(source.Args)!=2||source.Ellipsis.IsValid(){return false}
    selection,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
    if !ok||owner.Info.Selections[selection]!=nil||owner.Info.Uses[selection.Sel]!=fn{return false}
    view,ok:=ast.Unparen(source.Args[0]).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Low==nil||view.High==nil||view.Max!=nil||
        !types.Identical(owner.Info.TypeOf(view),byts)||!types.Identical(owner.Info.TypeOf(ast.Unparen(view.X)),byts){
        return false
    }
    // Rejoin the actual unique indexed SSA producers in the same
    // concrete block, in checked evaluation order. No reaching-definition,
    // alias/header identity, capacity, or implicit upper-bound inference.
    vp,ok:=frame.producer(call.Inputs[0])
    vi:=vp.op
    if !ok||vp.block!=at.block||vp.index>=at.index||vi.Op!=IRSliceView||
        !typedIRPutUvarintPlain(vi)||vi.BoundMask!=3||vi.Constant!=nil||len(vi.Places)!=0||
        len(vi.Inputs)!=3||len(vi.Results)!=1||vi.Results[0]!=call.Inputs[0]||vi.Span!=p.Span(f.File,view)||
        vi.Type!=f.Values[call.Inputs[0]].Type||!q.valueMatches(f,vi.Inputs[0],byts){
        return false
    }
    base,ok:=frame.producer(vi.Inputs[0])
    if !ok||base.block!=at.block||base.index>=vp.index||base.op.Span!=p.Span(f.File,ast.Unparen(view.X)){return false}
    // Numeric literal or compile-time constant bound; the actual IR
    // constant and its exact checked source value must agree.
    bound:=func(value IRValueID,expr ast.Expr,previous int)(int64,int,bool){
        expr=ast.Unparen(expr)
        point,ok:=frame.producer(value)
        info:=owner.Info.Types[expr]
        if !ok||point.block!=at.block||point.index<=previous||point.index>=vp.index||
            info.Value==nil||info.Value.Kind()!=constant.Int||
            !typedIRPutUvarintConst(p,f,point,value,expr)||
            !typedIRPutUvarintIntegerBound(p,point.op.Type,info.Type){
            return 0,0,false
        }
        n,ok:=constant.Int64Val(point.op.Constant)
        expected,yes:=constant.Int64Val(info.Value)
        return n,point.index,ok&&yes&&n>=0&&n==expected
    }
    low,lowAt,ok:=bound(vi.Inputs[1],view.Low,base.index)
    high,_,yes:=bound(vi.Inputs[2],view.High,lowAt)
    if !ok||!yes||high<low{return false}
    length:=high-low // both nonnegative and ordered; cannot overflow int64
    scalarSource:=ast.Unparen(source.Args[1])
    scalar,ok:=frame.producer(call.Inputs[1])
    if !ok||scalar.block!=at.block||scalar.index<=vp.index||scalar.index>=at.index||
        scalar.op.Span!=p.Span(f.File,scalarSource){
        return false
    }
    // On a successfully formed checked view, len is exactly high-low,
    // independent of its backing alias or capacity. uint64 needs at most
    // ten bytes. A smaller view is admitted only for an actual constant
    // value whose exact canonical encoding needs no more than len.
    if length>=10{return true}
    value:=owner.Info.Types[scalarSource].Value
    if value==nil||value.Kind()!=constant.Int||
        !typedIRPutUvarintConst(p,f,scalar,call.Inputs[1],scalarSource){
        return false
    }
    x,ok:=constant.Uint64Val(scalar.op.Constant)
    expected,yes:=constant.Uint64Val(value)
    if !ok||!yes||x!=expected{return false}
    needed:=int64(1)
    for x>=0x80{x>>=7;needed++}
    return length>=needed
}
