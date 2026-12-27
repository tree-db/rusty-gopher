package compiler

import (
    "crypto/sha256"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// An independently checked semantic width helper, never a preferred
// name or a short-buffer policy. The first exact form partitions all
// uint64 values by ascending powers of 128 and returns 1..10.
type typedIRPutUvarintWidthSource struct{
    body *ast.SwitchStmt
    comparisons []*ast.BinaryExpr
    returns []*ast.ReturnStmt
    original *types.Var
    signature *types.Signature
    conversions map[*ast.CallExpr]bool
}

// Only an exact top-level checked constant conversion may occupy a
// threshold/return call-shaped source node. The complete source call
// inventory remains sealed; nested calls and ordinary function calls
// are not granted by this refinement.
func typedIRPutUvarintWidthConstantConversion(info *types.Info,expr ast.Expr,target types.Type,allowed map[*ast.CallExpr]bool)bool{
    if info==nil||expr==nil||target==nil||allowed==nil{return false}
    call,ok:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok{return true}
    if len(call.Args)!=1||call.Ellipsis.IsValid()||allowed[call]{return false}
    fun:=info.Types[ast.Unparen(call.Fun)]
    checked:=info.Types[call]
    arg:=info.Types[ast.Unparen(call.Args[0])]
    if !fun.IsType()||fun.Type==nil||!types.Identical(fun.Type,target)||
        checked.Type==nil||!types.Identical(checked.Type,target)||checked.Value==nil||checked.Value.Kind()!=constant.Int||
        arg.Value==nil{return false}
    allowed[call]=true
    return true
}

func typedIRPutUvarintWidthSourceShape(owner *Package,f *IRFunction,fn *types.Func)(typedIRPutUvarintWidthSource,bool){
    var result typedIRPutUvarintWidthSource
    if owner==nil||owner.Info==nil||owner.Type==nil||f==nil||f.Decl==nil||f.Body==nil||
        f.Body!=f.Decl.Body||fn==nil||fn.Pkg()!=owner.Type||fn.Origin()!=fn||
        fn.Pkg().Scope().Lookup(fn.Name())!=fn||owner.Info.Defs[f.Decl.Name]!=fn||len(f.Body.List)!=1{return result,false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||
        sig.Params().Len()!=1||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Uint64])||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int]){return result,false}
    sw,ok:=f.Body.List[0].(*ast.SwitchStmt)
    if !ok||sw.Init!=nil||sw.Tag!=nil||sw.Body==nil||len(sw.Body.List)!=10{return result,false}
    original:=sig.Params().At(0)
    result.body,result.original,result.signature=sw,original,sig
    result.conversions=map[*ast.CallExpr]bool{}
    allowed:=map[*ast.Ident]bool{}
    for j,statement:=range sw.Body.List{
        clause,ok:=statement.(*ast.CaseClause)
        if !ok||len(clause.Body)!=1{return result,false}
        ret,ok:=clause.Body[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||!typedIRPutUvarintSuffixConstant(owner.Info,ret.Results[0],int64(j+1))||
            !typedIRPutUvarintWidthConstantConversion(owner.Info,ret.Results[0],types.Typ[types.Int],result.conversions){
            return result,false
        }
        result.returns=append(result.returns,ret)
        if j==9{if len(clause.List)!=0{return result,false};continue}
        if len(clause.List)!=1{return result,false}
        cmp,ok:=ast.Unparen(clause.List[0]).(*ast.BinaryExpr)
        if !ok||cmp.Op!=token.LSS{return result,false}
        checked:=owner.Info.TypeOf(cmp)
        if checked==nil||(!types.Identical(checked,types.Typ[types.Bool])&&!types.Identical(checked,types.Typ[types.UntypedBool])){
            return result,false
        }
        id,ok:=ast.Unparen(cmp.X).(*ast.Ident)
        if !ok||owner.Info.Uses[id]!=original||allowed[id]{return result,false}
        allowed[id]=true
        threshold:=owner.Info.Types[ast.Unparen(cmp.Y)]
        if threshold.Value==nil||threshold.Value.Kind()!=constant.Int||threshold.Type==nil||
            !types.Identical(threshold.Type,types.Typ[types.Uint64]){return result,false}
        n,ok:=constant.Uint64Val(threshold.Value)
        if !ok||n!=uint64(1)<<uint(7*(j+1))||
            !typedIRPutUvarintWidthConstantConversion(owner.Info,cmp.Y,types.Typ[types.Uint64],result.conversions){return result,false}
        result.comparisons=append(result.comparisons,cmp)
    }
    used,wrong:=0,false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&owner.Info.Uses[id]==original{
            used++;if !allowed[id]{wrong=true}
        }
        return true
    })
    return result,!wrong&&used==9
}

// Preserve exact source declaration structure as well as all original
// body identities: a live AST pointer is not a structural receipt.
func typedIRPutUvarintWidthDeclDigest(f *IRFunction)([sha256.Size]byte,bool){
    var digest [sha256.Size]byte
    if f==nil||f.Decl==nil{return digest,false}
    h:=sha256.New()
    if err:=ast.Fprint(h,nil,f.Decl,func(name string,_ reflect.Value)bool{return name!="Obj"&&name!="Scope"});err!=nil{return digest,false}
    copy(digest[:],h.Sum(nil))
    return digest,true
}

type typedIRPutUvarintWidthHelper struct{
    frame *typedIRPutUvarintFrameIndex
    original *types.Func
    signature *types.Signature
    slot typedIRPutUvarintSuffixSlot
    declaration [sha256.Size]byte
}

func(h *typedIRPutUvarintWidthHelper) matches(q *typedIRVarintProvider,f *IRFunction,fn *types.Func)bool{
    if h==nil||h.frame==nil||h.original==nil||h.signature==nil||q==nil||q.program==nil||fn!=h.original||
        !h.frame.matches(q,f)||!h.slot.valid(q.program,f)||q.program.Function(f.Symbol)!=f||
        f.Symbol==0||int(f.Symbol)>=len(q.program.Symbols)||q.program.Symbols[f.Symbol].Object!=fn||
        q.program.Symbols[f.Symbol].External||h.frame.owner.Info.Defs[f.Decl.Name]!=fn||
        !types.Identical(fn.Type(),h.signature){return false}
    declared:=directFamilySignature(q.program,q.program.Symbols[f.Symbol].Type)
    concrete:=directFamilySignature(q.program,f.Signature)
    if declared==nil||concrete==nil||!types.Identical(declared,h.signature)||!types.Identical(concrete,h.signature){return false}
    row,ok:=q.putGuardOwners[h.slot.id]
    return ok&&row.frame==f&&!row.multiple
}

func(h *typedIRPutUvarintWidthHelper) recheck(q *typedIRVarintProvider,f *IRFunction)bool{
    if h==nil||!h.matches(q,f,h.original)||!reflect.DeepEqual(h.frame.actual,*f)||!h.frame.sourceUnchanged(){return false}
    digest,ok:=typedIRPutUvarintWidthDeclDigest(f)
    shape,yes:=typedIRPutUvarintWidthSourceShape(h.frame.owner,f,h.original)
    if !ok||!yes||digest!=h.declaration||shape.original!=h.slot.original||!types.Identical(shape.signature,h.signature)||
        len(shape.conversions)!=len(h.frame.sourceCalls){return false}
    for span,call:=range h.frame.sourceCalls{
        if call==nil||!shape.conversions[call]||span!=q.program.Span(f.File,call){return false}
    }
    return true
}

// The actual local checked direct call must still name its exact
// concrete helper body and signature. No cross-package/indirect,
// generic, receiver or manual provider family is inferred.
func(q *typedIRVarintProvider) putWidthHelper(caller *IRFunction,call IRInstr,fn *types.Func)(*typedIRPutUvarintWidthHelper,bool){
    if q==nil||q.program==nil||caller==nil||fn==nil||call.Op!=IRCall||call.Callee!=0||
        call.Instance==0||call.Symbol==0||int(call.Symbol)>=len(q.program.Symbols)||call.Closure!=0||
        call.Receiver!=IRReceiverNone||call.DeclaringReceiver!=0||len(call.FieldPath)!=0||len(call.Places)!=0||
        len(call.SelectCases)!=0||call.SelectDefault||call.Spread||call.Ellipsis||call.BoundMask!=0||
        len(call.CompositeKeys)!=0||call.Token!=token.ILLEGAL||call.Constant!=nil||call.Index!=0||
        len(call.Inputs)!=1||len(call.Results)!=1||!q.valueMatches(caller,call.Inputs[0],types.Typ[types.Uint64])||
        !q.valueMatches(caller,call.Results[0],types.Typ[types.Int]){return nil,false}
    p:=q.program
    symbol:=p.Symbols[call.Symbol]
    f:=p.Function(call.Symbol)
    if f==nil||f==caller||f.Symbol!=call.Symbol||f.Instance!=call.Instance||
        f.Instance==0||f.Package!=caller.Package||f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||symbol.ID!=call.Symbol||symbol.External||symbol.Object!=fn||
        len(f.Params)!=1||len(f.Results)!=1||f.Decl==nil||f.Body==nil{return nil,false}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner!=p.SourcePackage(caller.Package)||owner.Type!=fn.Pkg(){return nil,false}
    a,b,c:=directFamilySignature(p,call.Type),directFamilySignature(p,symbol.Type),directFamilySignature(p,f.Signature)
    if a==nil||b==nil||c==nil||!types.Identical(a,fn.Type())||!types.Identical(b,fn.Type())||!types.Identical(c,fn.Type()){
        return nil,false
    }
    if q.putWidthHelpers==nil{q.putWidthHelpers=map[*IRFunction]*typedIRPutUvarintWidthHelper{}}
    if saved,exists:=q.putWidthHelpers[f];exists{return saved,saved!=nil&&saved.matches(q,f,fn)}
    q.putWidthHelpers[f]=nil
    h,ok:=q.provePutWidthHelper(f,owner,fn)
    if !ok{return nil,false}
    q.putWidthHelpers[f]=h
    return h,true
}

func(q *typedIRVarintProvider) provePutWidthHelper(f *IRFunction,owner *Package,fn *types.Func)(*typedIRPutUvarintWidthHelper,bool){
    if q==nil||q.program==nil||f==nil||owner==nil||fn==nil{return nil,false}
    p:=q.program
    shape,ok:=typedIRPutUvarintWidthSourceShape(owner,f,fn)
    if !ok||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Params)!=1{return nil,false}
    slot:=typedIRPutUvarintSuffixSlot{id:f.Params[0],original:shape.original}
    if !slot.valid(p,f)||!typedIRPutUvarintGuardPlaceAncestry(f.Places,slot.id){return nil,false}
    if q.putGuardOwners==nil{q.putGuardOwners=typedIRPutUvarintGuardOwners(p)}
    ownerRow,ok:=q.putGuardOwners[slot.id]
    if !ok||ownerRow.frame!=f||ownerRow.multiple{return nil,false}
    calls,nodes,digest,ok:=typedIRPutUvarintSourceCalls(p,f)
    declaration,yes:=typedIRPutUvarintWidthDeclDigest(f)
    if !ok||!yes||len(calls)!=len(shape.conversions){return nil,false}
    for span,call:=range calls{
        if call==nil||!shape.conversions[call]||span!=p.Span(f.File,call){return nil,false}
    }
    frame:=&typedIRPutUvarintFrameIndex{program:p,function:f,owner:owner,canonical:fn,actual:typedIRInterfaceInventoryCloneBody(f),
        sourceCalls:calls,sourceNodes:nodes,sourceDigest:digest,producers:map[IRValueID]typedIRPutUvarintPoint{}}
    for j,b:=range frame.actual.Blocks[1:]{
        if b.ID!=IRBlockID(j+1){return nil,false}
        for index,i:=range b.Instrs{
            for _,v:=range i.Results{
                if v==0||int(v)>=len(frame.actual.Values)||frame.actual.Values[v].ID!=v{return nil,false}
                if _,exists:=frame.producers[v];exists{return nil,false}
                frame.producers[v]=typedIRPutUvarintPoint{b.ID,index,i}
            }
        }
    }
    validBlock:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    usedBlocks:=map[IRBlockID]bool{}
    mark:=func(id IRBlockID)bool{
        if !validBlock(id)||usedBlocks[id]{return false};usedBlocks[id]=true;return true
    }
    point:=func(block IRBlockID,index int)(typedIRPutUvarintPoint,bool){
        if !validBlock(block)||index<0||index>=len(frame.actual.Blocks[block].Instrs){return typedIRPutUvarintPoint{},false}
        r:=typedIRPutUvarintPoint{block,index,frame.actual.Blocks[block].Instrs[index]}
        return r,frame.physical(r)
    }
    scalar:=func(i IRInstr,inputs int,typ types.Type)bool{
        return len(i.Inputs)==inputs&&len(i.Results)==1&&len(i.Places)==0&&i.Type!=0&&
            q.valueMatches(f,i.Results[0],typ)&&f.Values[i.Results[0]].Type==i.Type
    }
    binary:=func(i IRInstr,tok token.Token,typ types.Type)bool{
        a:=i;a.Token=token.ILLEGAL
        return i.Op==IRBinary&&i.Token==tok&&typedIRPutUvarintPlain(a)&&i.BoundMask==0&&i.Constant==nil&&scalar(i,2,typ)
    }
    whole:=func(i IRInstr,source ast.Expr)bool{
        if i.Op!=IRLoad||!typedIRPutUvarintPlain(i)||i.Constant!=nil||i.BoundMask!=0||
            len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places)||
            i.Span!=p.Span(f.File,source)||!q.valueMatches(f,i.Results[0],types.Typ[types.Uint64])||
            i.Type!=f.Values[i.Results[0]].Type{return false}
        place:=f.Places[i.Places[0]]
        return place.ID==i.Places[0]&&place.Kind==IRPlaceSymbol&&place.Symbol==slot.id&&place.Type==p.Symbols[slot.id].Type&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    retBlock:=func(id IRBlockID,source *ast.ReturnStmt,n int64)bool{
        if !mark(id)||len(f.Blocks[id].Instrs)!=1{return false}
        pt,ok:=point(id,0)
        i:=pt.op
        if !ok||len(i.Results)!=1||!typedIRPutUvarintConst(p,f,pt,i.Results[0],ast.Unparen(source.Results[0]))||
            !q.valueMatches(f,i.Results[0],types.Typ[types.Int]){return false}
        v,ok:=constant.Int64Val(i.Constant)
        term:=f.Blocks[id].Term
        return ok&&v==n&&term.Kind==IRReturn&&!term.UseResultSlots&&len(term.Inputs)==1&&term.Inputs[0]==i.Results[0]&&
            len(term.Targets)==0&&term.Span==p.Span(f.File,source)
    }
    tag,ok:=point(f.Entry,0)
    ti:=tag.op
    if !ok||ti.Op!=IRConst||!typedIRPutUvarintPlain(ti)||ti.BoundMask!=0||!scalar(ti,0,types.Typ[types.Bool])||
        ti.Constant==nil||ti.Constant.Kind()!=constant.Bool||!constant.BoolVal(ti.Constant)||ti.Span!=p.Span(f.File,shape.body){return nil,false}
    tagValue:=ti.Results[0]
    branch:=f.Entry
    loadPlaces:=map[IRPlaceID]bool{}
    for j,n:=range shape.comparisons{
        if !mark(branch){return nil,false}
        at:=0;if j==0{at=1}
        load,ok:=point(branch,at)
        threshold,yes:=point(branch,at+1)
        comparison,found:=point(branch,at+2)
        li,ci,cmp:=load.op,threshold.op,comparison.op
        if !ok||!yes||!found||!whole(li,ast.Unparen(n.X))||
            len(ci.Results)!=1||!typedIRPutUvarintConst(p,f,threshold,ci.Results[0],ast.Unparen(n.Y))||
            !q.valueMatches(f,ci.Results[0],types.Typ[types.Uint64]){return nil,false}
        number,ok:=constant.Uint64Val(ci.Constant)
        checked:=owner.Info.TypeOf(n)
        if !ok||number!=uint64(1)<<uint(7*(j+1))||!binary(cmp,token.LSS,checked)||
            cmp.Inputs[0]!=li.Results[0]||cmp.Inputs[1]!=ci.Results[0]||cmp.Span!=p.Span(f.File,n){return nil,false}
        loadPlaces[li.Places[0]]=true
        at+=3
        comparisonValue:=cmp.Results[0]
        if types.Identical(checked,types.Typ[types.UntypedBool]){
            convert,ok:=point(branch,at);i:=convert.op
            if !ok||i.Op!=IRConvert||!typedIRPutUvarintPlain(i)||i.Constant!=nil||i.BoundMask!=0||
                !scalar(i,1,types.Typ[types.Bool])||i.Inputs[0]!=comparisonValue||i.Span!=p.Span(f.File,n){return nil,false}
            comparisonValue=i.Results[0];at++
        }
        equality,ok:=point(branch,at)
        eq:=equality.op
        if !ok||!binary(eq,token.EQL,types.Typ[types.Bool])||eq.Inputs[0]!=tagValue||
            eq.Inputs[1]!=comparisonValue||eq.Span!=p.Span(f.File,n)||len(f.Blocks[branch].Instrs)!=at+1{return nil,false}
        term:=f.Blocks[branch].Term
        if term.Kind!=IRBranch||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=eq.Results[0]||
            len(term.Targets)!=2||term.Targets[0]==term.Targets[1]||term.Span!=p.Span(f.File,n)||
            !retBlock(term.Targets[0],shape.returns[j],int64(j+1)){return nil,false}
        branch=term.Targets[1]
    }
    if !mark(branch)||len(f.Blocks[branch].Instrs)!=0{return nil,false}
    miss:=f.Blocks[branch].Term
    if miss.Kind!=IRJump||miss.UseResultSlots||len(miss.Inputs)!=0||len(miss.Targets)!=1||
        miss.Span!=p.Span(f.File,shape.body)||!retBlock(miss.Targets[0],shape.returns[9],10){return nil,false}
    // The exact successful-return partition reaches all ten returns.
    // Any synthetic completion block must be inert and disconnected.
    // No extra reachable or hidden instruction is accepted.
    for _,b:=range f.Blocks[1:]{
        if usedBlocks[b.ID]{continue}
        if len(b.Instrs)!=0||b.Term.Kind!=IRUnreachable||b.Term.UseResultSlots||len(b.Term.Inputs)!=0||len(b.Term.Targets)!=0{
            return nil,false
        }
    }
    for _,place:=range f.Places[1:]{
        if place.Symbol==slot.id&&!loadPlaces[place.ID]{return nil,false}
    }
    return &typedIRPutUvarintWidthHelper{frame:frame,original:fn,signature:shape.signature,slot:slot,declaration:declaration},true
}
