package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// Finite ordinary interface transfer, not the recovery observation
// carrier. An incoming transfer retains all original source/physical
// samples; the independently exact assertion leaf reads the real box.
type typedIRRecoverTransparentTransfer struct {
    site typedIRRecoverSite
    call IRInstr
    source *ast.CallExpr
    ident *ast.Ident
    target *IRFunction
    dynamic types.Type
}
type typedIRRecoverTransparentLeaf struct {
    owner *IRFunction
    origin *types.Func
    site typedIRRecoverSite
    load, assertion IRInstr
    place IRPlace
    result types.Type
    resultName string
    resultKey IRTypeID
}
type typedIRRecoverTransparentPlan struct {
    program *IRProgram
    planner *typedIRInterfacePlanner
    callers map[*IRFunction]*typedIRRecoverInterfaceFrame
    leaves map[*IRFunction]*typedIRRecoverTransparentLeaf
    transfers map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer
    carrier *typedIRRecoverCapturedInterfaceReceipt
    mixed bool
}
func typedIRRecoverTransparentScalar(t types.Type) bool {
    if !typedIRRecoverCapturedCurrentType(t){return false}
    b,ok:=types.Unalias(t).(*types.Basic)
    return ok&&b!=nil&&b.Info()&types.IsUntyped==0&&typedIRRecoverScalar(b)
}
func typedIRRecoverTransparentSame(a,b types.Type) bool {
    return typedIRRecoverCapturedCurrentType(a)&&typedIRRecoverCapturedCurrentType(b)&&types.Identical(a,b)
}

// Only ordinary local statements are considered. A result discarded
// by its original expression statement remains a discarded result.
func typedIRRecoverTransparentSourceCall(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr)(*ast.CallExpr,*ast.Ident,*IRFunction,bool){
    return typedIRRecoverTransparentSourceCallMode(p,q,f,i,false)
}
func typedIRRecoverTransparentSourceCallMode(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,captured bool)(*ast.CallExpr,*ast.Ident,*IRFunction,bool){
    return typedIRRecoverTransparentSourceCallCarrierMode(p,q,f,i,captured,nil)
}
func typedIRRecoverTransparentSourceCallCarrierMode(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,captured bool,nonempty *typedIRRecoverNonemptyIdentityReceipt)(*ast.CallExpr,*ast.Ident,*IRFunction,bool){
    fail:=func()(*ast.CallExpr,*ast.Ident,*IRFunction,bool){return nil,nil,nil,false}
    if p==nil||q==nil||q.familyBindings==nil||f==nil||len(i.Inputs)!=1||len(i.Results)>1||i.Ellipsis{return fail()}
    target,ok:=typedIRRegionDirectTarget(q.familyBindings,f,i)
    if !ok||target==nil||target==f||target.Receiver!=0||len(target.Params)!=1||len(target.Results)!=1{return fail()}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{return fail()}
    call:=typedIRRecoverSourceCall(p,f,i,false)
    if call==nil||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail()}
    n:=0;discard:=false
    for _,stmt:=range f.Body.List{
        switch x:=stmt.(type){
        case *ast.ExprStmt:
            if ast.Unparen(x.X)==call{n++;discard=true}
        case *ast.AssignStmt:
            if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1&&ast.Unparen(x.Rhs[0])==call{
                if lhs,yes:=ast.Unparen(x.Lhs[0]).(*ast.Ident);!yes||lhs.Name=="_"{return fail()}
                n++
            }
        }
    }
    if n!=1||discard!=(len(i.Results)==0){return fail()}
    fn:=ast.Unparen(call.Fun)
    switch x:=fn.(type){case *ast.IndexExpr:fn=ast.Unparen(x.X);case *ast.IndexListExpr:fn=ast.Unparen(x.X)}
    id,ok:=fn.(*ast.Ident)
    if !ok{return fail()}
    origin,ok:=source.Info.Uses[id].(*types.Func)
    inst:=q.familyBindings.Graph.Instance(target.Instance)
    if !ok||!typedIRRecoverCurrentLexicalObjectUse(source,id,origin)||inst==nil||inst.Origin!=origin||inst.Signature==nil||
        inst.Signature.Variadic()||inst.Signature.Params().Len()!=1||inst.Signature.Results().Len()!=1||
        (!typedIRRecoveryObservationType(inst.Signature.Params().At(0).Type())&&nonempty==nil)||
        !typedIRRecoverTransparentScalar(inst.Signature.Results().At(0).Type())&&
        (!captured||!discard||!typedIRRecoverCapturedScalar(p,q,target,inst.Signature.Results().At(0).Type(),false)){return fail()}
    if captured&&nonempty==nil&&!typedIRRecoverTransparentScalar(inst.Signature.Results().At(0).Type())&&
        !typedIRRecoverCapturedNamedTransfer(p,source,call,id,inst,target,i){return fail()}
    if nonempty!=nil&&(!captured||!discard||target!=nonempty.leaf||f!=nonempty.target||
        !typedIRRecoverExactInstruction(p,nonempty.transfer,i)||
        !typedIRRecoverTransparentSame(inst.Signature.Params().At(0).Type(),nonempty.carrier)||
        !typedIRRecoverTransparentSame(inst.Signature.Results().At(0).Type(),typedIRRecoverFormalType(p,nonempty.result))){return fail()}
    return call,id,target,true
}

func typedIRRecoverTransparentLeafProof(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(*typedIRRecoverTransparentLeaf,bool){
    return typedIRRecoverTransparentLeafProofMode(p,q,f,false)
}
func typedIRRecoverTransparentLeafProofMode(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,captured bool)(*typedIRRecoverTransparentLeaf,bool){
    return typedIRRecoverTransparentLeafProofCarrierMode(p,q,f,captured,nil)
}
func typedIRRecoverTransparentLeafProofCarrierMode(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,captured bool,nonempty *typedIRRecoverNonemptyIdentityReceipt)(*typedIRRecoverTransparentLeaf,bool){
    return typedIRRecoverTransparentLeafProofNominalMode(p,q,f,captured,nonempty,false)
}
func typedIRRecoverTransparentLeafProofNominalMode(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,captured bool,nonempty *typedIRRecoverNonemptyIdentityReceipt,nominalBox bool)(*typedIRRecoverTransparentLeaf,bool){
    fail:=func()(*typedIRRecoverTransparentLeaf,bool){return nil,false}
    if nominalBox&&(!captured||nonempty!=nil){return fail()}
    if p==nil||q==nil||q.familyBindings==nil||!typedIRStaticCallableFamilyBody(q.familyBindings,f)||
        f.InitOwner||f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||f.Decl==nil||f.Decl.Type==nil||
        f.Body==nil||f.Decl.Body!=f.Body||len(f.Body.List)!=1||len(f.Params)!=1||len(f.Results)!=1||
        f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=1||len(f.Blocks[1].Instrs)!=2{return fail()}
    b:=q.familyBindings
    inst:=b.Graph.Instance(f.Instance)
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||source.Type==nil||inst==nil||inst.Signature==nil||inst.Origin==nil||
        inst.Origin.Pkg()!=source.Type||inst.Origin.Parent()!=source.Type.Scope()||
        source.Info.Defs[f.Decl.Name]!=inst.Origin||inst.Signature.Recv()!=nil||inst.Signature.Variadic()||
        inst.Signature.Params().Len()!=1||inst.Signature.Results().Len()!=1||
        (!typedIRRecoveryObservationType(inst.Signature.Params().At(0).Type())&&nonempty==nil)||
        !typedIRRecoverTransparentScalar(inst.Signature.Results().At(0).Type())&&
        (!captured||!typedIRRecoverCapturedScalar(p,q,f,inst.Signature.Results().At(0).Type(),false)){return fail()}
    originSig,ok:=inst.Origin.Type().(*types.Signature)
    if !ok||!typedIRRecoverCurrentTypeParamConstraints(p,source,f.Decl,originSig)||!typedIRRecoverCurrentSignatureSource(p,source,f.Decl,inst.Origin,originSig){return fail()}
    formal,result:=inst.Signature.Params().At(0).Type(),inst.Signature.Results().At(0).Type()
    if nonempty!=nil&&(!captured||f!=nonempty.leaf||f.Params[0]!=nonempty.formal||
       !typedIRRecoverTransparentSame(formal,nonempty.carrier)||
       !typedIRRecoverTransparentSame(result,typedIRRecoverFormalType(p,nonempty.result))){return fail()}
    if f.Decl.Type.Params==nil||len(f.Decl.Type.Params.List)!=1||
        len(f.Decl.Type.Params.List[0].Names)!=1||f.Decl.Type.Results==nil||
        len(f.Decl.Type.Results.List)!=1||len(f.Decl.Type.Results.List[0].Names)!=0{return fail()}
    id:=f.Decl.Type.Params.List[0].Names[0]
    obj,ok:=source.Info.Defs[id].(*types.Var)
    if !ok||obj==nil||id.Name!=obj.Name()||id.Pos()!=obj.Pos()||!typedIRRecoverTransparentSame(obj.Type(),formal)||b.locals[f.Instance][obj]!=f.Params[0]{return fail()}
    slot:=f.Params[0]
    if slot==0||int(slot)>=len(p.Symbols){return fail()}
    row:=p.Symbols[slot]
    if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||
        !typedIRRecoverTransparentSame(typedIRMethodSiteType(p,row.Type),formal){return fail()}
    ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1||!typedIRRecoverCurrentSourceRole(p,source,ret){return fail()}
    expr,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
    if !ok||expr.Type==nil{return fail()}
    base,ok:=ast.Unparen(expr.X).(*ast.Ident)
    if !ok||!typedIRRecoverCurrentLexicalObjectUse(source,base,obj)||!source.Info.Types[ast.Unparen(expr.Type)].IsType(){return fail()}
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if x,ok:=n.(*ast.Ident);ok&&source.Info.Uses[x]==obj{count++}
        return true
    })
    // A single-result assertion's current expression record is the
    // original target type, before any concrete instantiation.
    targetRecord,targetOK:=source.Info.Types[ast.Unparen(expr.Type)]
    resultRecord,resultOK:=source.Info.Types[expr]
    if !targetOK||!targetRecord.IsType()||!resultOK||!resultRecord.IsValue()||
        !typedIRRecoverTransparentSame(targetRecord.Type,resultRecord.Type){return fail()}
    checkedTarget,checkedResult:=targetRecord.Type,resultRecord.Type
    if (nominalBox||!typedIRRecoverTransparentScalar(result))&&!captured{return fail()}
    if !typedIRRecoverCapturedAssertionTypeUse(source,inst,expr.Type,checkedTarget){return fail()}
    target,err:=b.Graph.ActualType(f.Instance,checkedTarget)
    actual,err2:=b.Graph.ActualType(f.Instance,checkedResult)
    if count!=1||err!=nil||err2!=nil||!typedIRRecoverTransparentSame(target,result)||!typedIRRecoverTransparentSame(actual,result){return fail()}
    resultName,ok:=typedIRRecoverInterfaceTypeName(result)
    if !ok{return fail()}
    iface,ok:=typedIRRuntimeInterface(formal)
    if !ok||!types.AssertableTo(iface,result){return fail()}
    // Ordinary interface preparation already censused the actual assertion
    // target. Do not call q.Assert here: its concrete fallback can intern
    // a new row, which would let a stale/copied proof change the inventory.
    var descriptor *typedIRDynamicType
    for _,d:=range q.dynamic{if d!=nil&&typedIRRecoverTransparentSame(d.Go,result){
        if descriptor!=nil{return fail()}
        descriptor=d
    }}
    if descriptor==nil||descriptor.Name!=resultName||!descriptor.Comparable||
        len(descriptor.Methods)!=0&&(!captured||typedIRRecoverTransparentScalar(result)||!typedIRRecoverCapturedScalar(p,q,f,result,false))||
        !typedIRRecoverTransparentSame(typedIRMethodSiteType(p,descriptor.ID),result){return fail()}
    l,a:=f.Blocks[1].Instrs[0],f.Blocks[1].Instrs[1]
    if l.Op!=IRLoad||a.Op!=IRTypeAssert||l.Symbol!=0||a.Symbol!=0||
        !typedIRRetainedPlainLocalEffect(l)||!typedIRRetainedPlainLocalEffect(a)||
        l.Span!=p.SpanNode(base)||a.Span!=p.SpanNode(expr)||
        len(l.Inputs)!=0||len(l.Results)!=1||len(l.Places)!=1||
        len(a.Inputs)!=1||len(a.Results)!=1||len(a.Places)!=0||
        l.Results[0]!=a.Inputs[0]||l.Results[0]==a.Results[0]||
        len(f.Values)!=3||len(f.Places)!=2||l.Places[0]!=1{return fail()}
    valueType:=func(v IRValueID)types.Type{
        if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
        return typedIRMethodSiteType(p,f.Values[v].Type)
    }
    place:=f.Places[1]
    if place.ID!=1||place.Kind!=IRPlaceSymbol||place.Symbol!=slot||place.Parent!=0||place.Base!=0||
        place.Index!=0||len(place.Field)!=0||
        !typedIRRecoverTransparentSame(typedIRMethodSiteType(p,place.Type),formal)||
        !typedIRRecoverTransparentSame(typedIRMethodSiteType(p,l.Type),formal)||
        !typedIRRecoverTransparentSame(valueType(l.Results[0]),formal)||
        !typedIRRecoverTransparentSame(typedIRMethodSiteType(p,a.Type),result)||
        !typedIRRecoverTransparentSame(valueType(a.Results[0]),result){return fail()}
    term:=f.Blocks[1].Term
    if term.Kind!=IRReturn||term.UseResultSlots||len(term.Targets)!=0||len(term.Inputs)!=1||
        term.Inputs[0]!=a.Results[0]||term.Span!=p.SpanNode(ret){return fail()}
    for _,s:=range f.Locals{
        if s!=slot&&s!=f.Results[0]{return fail()}
    }
    if nonempty!=nil&&(descriptor.ID!=nonempty.result||nonempty.assertion!=(typedIRRecoverSite{f,1,1})||
       !typedIRRecoverExactInstruction(p,nonempty.assertion,a)){return fail()}
    return &typedIRRecoverTransparentLeaf{f,inst.Origin,typedIRRecoverSite{f,1,1},typedIRRecoverCopiedInstruction(l),typedIRRecoverCopiedInstruction(a),place,result,resultName,descriptor.ID},true
}
func(r *typedIRRecoverTransparentPlan) ordinary(f *IRFunction)bool{
    return r!=nil&&f!=nil&&(r.callers[f]!=nil||r.leaves[f]!=nil)
}
func prepareTypedIRRecoverTransparent(p *IRProgram,q *typedIRInterfacePlanner)*typedIRRecoverTransparentPlan{
    if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||
        q.stock==nil||!q.stock.matches(p,q)||q.inventoryPending||len(p.Packages)!=2{return nil}
    source:=p.SourcePackage(1)
    if source==nil||source.Type==nil||source.Info==nil||len(source.Type.Imports())!=0||
        len(source.Info.InitOrder)!=0||len(p.Packages[1].InitOrder)!=0||len(p.Packages[1].InitFuncs)!=0{return nil}
    r:=&typedIRRecoverTransparentPlan{p,q,map[*IRFunction]*typedIRRecoverInterfaceFrame{},map[*IRFunction]*typedIRRecoverTransparentLeaf{},map[typedIRRecoverSite]*typedIRRecoverTransparentTransfer{},nil,false}
    for _,f:=range p.Functions{
        if leaf,ok:=typedIRRecoverTransparentLeafProof(p,q,f);ok{r.leaves[f]=leaf}
    }
    if len(r.leaves)==0||len(r.leaves)>64{return nil}
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)<2{return nil}
        haveBox:=false
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if i.Op==IRBox{haveBox=true}}}
        if !haveBox{continue}
        if f.InitOwner||f.Closure!=0||f.Decl==nil||f.Decl.Type==nil||
            f.Decl.Type.TypeParams!=nil&&f.Decl.Type.TypeParams.NumFields()!=0{return nil}
        data,ok:=typedIRRecoverInterfaceDataFrameWithTransfers(p,q,f,r.transfers)
        if !ok||data==nil||len(data.traps)!=0{return nil}
        // No unrelated ordinary any value, local, or projected Place
        // may borrow this frame's normal carrier representation.
        for _,v:=range f.Values[1:]{if typedIRRecoveryObservationType(typedIRMethodSiteType(p,v.Type))&&!data.values[v.ID]{return nil}}
        for _,s:=range f.Locals{
            if s==0||int(s)>=len(p.Symbols){return nil}
            if typedIRRecoveryObservationType(typedIRMethodSiteType(p,p.Symbols[s].Type))&&!data.locals[s]{return nil}
        }
        r.callers[f]=data
    }
    if len(r.transfers)==0||len(r.transfers)>128{return nil}
    counts:=map[*IRFunction]int{}
    used:=map[*ast.Ident]bool{}
    origins:=map[*types.Func]bool{}
    for f,leaf:=range r.leaves{if f.Symbol==p.Entry{return nil};origins[leaf.origin]=true}
    for k,edge:=range r.transfers{
        if edge==nil||edge.site!=k||r.callers[k.owner]==nil||r.leaves[edge.target]==nil||
            edge.ident==nil||used[edge.ident]||!typedIRRecoverTransparentScalar(edge.dynamic)||
            !typedIRRecoverExactInstruction(p,k,edge.call){return nil}
        used[edge.ident]=true;counts[edge.target]++
    }
    for f:=range r.leaves{if counts[f]==0{return nil}}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Info==nil{return nil}
        for id,obj:=range pkg.Source.Info.Uses{
            if f,ok:=obj.(*types.Func);ok&&origins[f]{if !used[id]{return nil};delete(used,id)}
        }
    }
    if len(used)!=0{return nil}
    count:=0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        target:=p.Function(i.Symbol)
        if r.leaves[target]==nil{continue}
        k:=typedIRRecoverSite{f,block.ID,j};edge:=r.transfers[k]
        if edge==nil||edge.target!=target||!reflect.DeepEqual(edge.call,i){return nil}
        count++
    }}}
    if count!=len(r.transfers){return nil}
    return r
}

func(r *typedIRRecoverTransparentPlan) current(p *IRProgram,q *typedIRInterfacePlanner)bool{
    if r==nil||r.program!=p||r.planner!=q{return false}
    var fresh *typedIRRecoverTransparentPlan
    if r.mixed{
        partition,ok:=typedIRRecoverMixedPartition(p,q,nil);if !ok||partition==nil{return false}
        fresh=typedIRRecoverCapturedInterfaceTransparent(p,q,partition.formal)
    }else if r.carrier!=nil{
        formal,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);if !ok{return false}
        fresh=typedIRRecoverCapturedInterfaceTransparent(p,q,formal)
    }else{fresh=prepareTypedIRRecoverTransparent(p,q)}
    return fresh!=nil&&reflect.DeepEqual(fresh,r)
}
func(r *typedIRRecoverTransparentPlan) closed(s *typedIRRecoverPlan,frames map[*IRFunction]*typedIRRecoverFrame,pending map[*IRFunction]*typedIRRecoverErrorProjection)bool{
    if r==nil{return true}
    if s==nil||s.program!=r.program||s.formals!=nil&&r.carrier==nil||s.combinedInit!=nil||s.sliceIndexes!=nil||
        len(s.interfaceFrames)+len(s.interfaceTrapSites)+len(s.errorProjections)+len(pending)+len(s.named)+
        len(s.namedRegistrations)+len(s.nilCalls)+len(s.divisions)+len(s.shifts)+len(s.panicCalls)!=0||
        len(s.literals)==0{return false}
    for f,a:=range frames{
        if len(a.nilSites)!=0||len(a.callNilSites)!=0{return false}
        if r.ordinary(f)&&(len(a.recoverSites)!=0||a.defers!=0||len(a.callbacks)!=0||len(a.literals)!=0){return false}
        if len(a.recoverSites)!=0{
            if _,ok:=s.literals[f];!ok{return false}
        }
        if r.leaves[f]!=nil&&!a.transparentTrap{return false}
    }
    return true
}
func(e irRustEmitter) recoverTransparentAssertion(r *typedIRRecoverTransparentPlan,k typedIRRecoverSite,i IRInstr)(string,error){
    leaf:=r.leaves[e.fn]
    if leaf==nil||leaf.site!=k||!reflect.DeepEqual(leaf.assertion,i)||!typedIRRecoverExactInstruction(e.p,k,i){
        return "",fmt.Errorf("different exact recovery-transparent assertion")
    }
    repr,err:=e.rustType(leaf.resultKey);if err!=nil{return "",err}
    value:=e.value(i.Inputs[0])
    return fmt.Sprintf("%s = (%s).assert_concrete::<%s>(crate::go_interface::TypeKey(%d)).unwrap_or_else(|| crate::go_recover::recover_interface_assertion((%s).dynamic_type().expect(\"verified nonnil ordinary interface sample\").name, %s));\n",
        e.value(i.Results[0]),value,repr,leaf.resultKey,value,irInterfaceRustText(leaf.resultName)),nil
}
