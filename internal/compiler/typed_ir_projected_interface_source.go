package compiler

// Neutral source/IR evidence only.  This proof deliberately does not
// admit an opaque hand operation, select a runtime class, or emit code.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRProjectedInterfaceSourceSpec struct {
    Wrapper, Factory, Constructor *types.Func
    Projection, Closed, AlternateFlag *types.Var
    Selected, Alternate *types.Named
    ErrorType *types.Named
    ErrorValue constant.Value
}

type typedIRProjectedInterfaceAlternative struct {
    Concrete *types.Named
    Source IRSpan
    Block IRBlockID
    Box IRValueID
    ParentField *types.Var
    FormalFields []*types.Var
    AdapterSymbols map[typedIRMethodID]IRSymbolID
}

type typedIRProjectedInterfaceSourceReceipt struct {
    WrapperDeclaration, LowerDeclaration, ConstructorDeclaration string
    WrapperSHA, LowerSHA, ConstructorSHA string
    ProjectionSites []typedIRArchivedOwnerProjectionSite
    Selected, Alternate typedIRProjectedInterfaceAlternative
    GuardReturn, DelegatedReturn IRBlockID
    NeedsIndependentOwnerAndClassAdmission bool
    program *IRProgram
    planner *typedIRInterfacePlanner
}

type typedIRProjectedInterfaceFrame struct {
    program *IRProgram
    frame *IRFunction
    inst *typedIRInstance
    pkg *Package
    decl *ast.FuncDecl
    file IRFileID
    rows map[IRValueID]typedIRArchivedOwnerProjectionActualInstr
}

func typedIRProjectedInterfaceSourceFrame(p *IRProgram,b *typedIRInstanceBindings,origin *types.Func)(*typedIRProjectedInterfaceFrame,error){
    fail:=func(reason string)(*typedIRProjectedInterfaceFrame,error){
        return nil,fmt.Errorf("projected interface source frame: %s",reason)
    }
    if origin==nil||origin.Origin()!=origin{return fail("actual original checked method")}
    pkg,file,decl,e:=typedIROwnedLifecycleSource(p,origin)
    if e!=nil{return nil,e}
    ids:=b.Graph.byOrigin[origin]
    if len(ids)!=1{return fail("unique actual ordinary method instance")}
    inst:=b.Graph.Instance(ids[0]);f:=p.Function(b.functions[ids[0]])
    if inst==nil||f==nil||decl==nil||decl.Body==nil||inst.External||inst.Origin!=origin||f.Instance!=inst.ID||
        f.Receiver==0||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Decl!=decl||f.Body!=decl.Body||
        inst.Signature==nil||inst.Signature.Recv()==nil||p.Symbols[f.Receiver].Object!=inst.Signature.Recv(){
        return fail("actual generated original method frame")
    }
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    rows:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
    for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
        if len(i.SelectCases)!=0||i.SelectDefault{return fail("unexpected selected effect")}
        for _,v:=range i.Results{
            if v==0||rows[v].b!=0{return fail("unique actual SSA producer")}
            rows[v]=typedIRArchivedOwnerProjectionActualInstr{block.ID,at,i}
        }
    }}
    return &typedIRProjectedInterfaceFrame{p,f,inst,pkg,decl,file,rows},nil
}

func(f *typedIRProjectedInterfaceFrame) sourceOp(n ast.Node,op IROp)(typedIRArchivedOwnerProjectionActualInstr,error){
    var out typedIRArchivedOwnerProjectionActualInstr
    count:=0
    for _,bb:=range f.frame.Blocks[1:]{for at,i:=range bb.Instrs{
        if i.Op==op&&i.Span==f.program.SpanNode(n){out=typedIRArchivedOwnerProjectionActualInstr{bb.ID,at,i};count++}
    }}
    if count!=1{return out,fmt.Errorf("projected interface source operation %d at %+v: actual count %d",op,f.program.SpanNode(n),count)}
    return out,nil
}
func(f *typedIRProjectedInterfaceFrame) actualSlot(n ast.Expr,symbol IRSymbolID)(typedIRArchivedOwnerProjectionActualInstr,error){
    var empty typedIRArchivedOwnerProjectionActualInstr
    if symbol==0||int(symbol)>=len(f.program.Symbols){return empty,fmt.Errorf("projected interface actual slot symbol")}
    obj,ok:=f.program.Symbols[symbol].Object.(*types.Var)
    if !ok||!typedIROwnedLifecycleLocal(f.pkg.Info,n,obj){return empty,fmt.Errorf("projected interface actual source slot")}
    row,e:=f.sourceOp(n,IRLoad);if e!=nil{return empty,e}
    if len(row.op.Places)!=1||len(row.op.Results)!=1||len(row.op.Inputs)!=0{return empty,fmt.Errorf("projected interface actual slot load")}
    slot:=f.frame.Places[row.op.Places[0]]
    if slot.Kind!=IRPlaceSymbol||slot.Symbol!=symbol||slot.Parent!=0||slot.Base!=0||slot.Index!=0||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(f.program,slot.Type),obj.Type())||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(f.program,f.frame,row.op.Results[0]),obj.Type()){
        return empty,fmt.Errorf("projected interface exact original source slot")
    }
    return row,nil
}
func(f *typedIRProjectedInterfaceFrame) boolField(n ast.Expr,field *types.Var)(typedIRArchivedOwnerProjectionActualInstr,error){
    var empty typedIRArchivedOwnerProjectionActualInstr
    sel,ok:=ast.Unparen(n).(*ast.SelectorExpr)
    if !ok||field==nil||!typedIRArchivedOwnerProjectionSame(field.Type(),types.Typ[types.Bool]){return empty,fmt.Errorf("projected interface checked bool field")}
    checked:=f.pkg.Info.Selections[sel]
    recv:=f.inst.Signature.Recv()
    if checked==nil||checked.Kind()!=types.FieldVal||checked.Obj()!=field||len(checked.Index())!=1||
        !typedIRArchivedOwnerProjectionSame(checked.Recv(),recv.Type()){
        return empty,fmt.Errorf("projected interface direct selected bool field")
    }
    ptr,ok:=types.Unalias(recv.Type()).(*types.Pointer)
    if !ok{return empty,fmt.Errorf("projected interface pointer receiver")}
    record,ok:=ptr.Elem().Underlying().(*types.Struct);index:=checked.Index()[0]
    if !ok||index<0||index>=record.NumFields()||record.Field(index)!=field{return empty,fmt.Errorf("projected interface actual bool field ordinal")}
    sample,e:=f.actualSlot(sel.X,f.frame.Receiver);if e!=nil{return empty,e}
    row,e:=f.sourceOp(sel,IRLoad);if e!=nil{return empty,e}
    if row.b!=sample.b||row.i<=sample.i||len(row.op.Places)!=1||len(row.op.Results)!=1||len(row.op.Inputs)!=0{
        return empty,fmt.Errorf("projected interface ordered bool field sample")
    }
    place:=f.frame.Places[row.op.Places[0]]
    if place.Kind!=IRPlaceField||place.Parent==0||place.Base!=0||len(place.Field)!=1||place.Field[0]!=index||
        place.Span!=f.program.SpanNode(sel)||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(f.program,place.Type),field.Type()){
        return empty,fmt.Errorf("projected interface exact bool field place")
    }
    deref:=f.frame.Places[place.Parent]
    if deref.Kind!=IRPlaceDeref||deref.Parent!=0||deref.Base!=sample.op.Results[0]||
        deref.Span!=place.Span||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(f.program,deref.Type),ptr.Elem())||
        !typedIRArchivedOwnerProjectionOneUse(f.frame,sample.op.Results[0],typedIRArchivedOwnerProjectionUse{kind:"place_base",place:place.Parent}){
        return empty,fmt.Errorf("projected interface exact terminal pointer sample")
    }
    return row,nil
}
func typedIRProjectedInterfacePred(f *IRFunction,id IRBlockID,want ...IRBlockID)bool{
    seen:=map[IRBlockID]bool{}
    for _,bb:=range f.Blocks[1:]{for _,to:=range bb.Term.Targets{if to==id{
        if seen[bb.ID]{return false};seen[bb.ID]=true
    }}}
    if len(seen)!=len(want){return false}
    for _,x:=range want{if !seen[x]{return false};delete(seen,x)}
    return len(seen)==0
}
// Only an empty chain of unique ordinary jumps is allowed between a
// source branch and the body whose effect is authenticated.
func typedIRProjectedInterfaceEmptyPath(f *IRFunction,from,to IRBlockID)bool{
    seen:=map[IRBlockID]bool{}
    for from!=to{
        if from==0||int(from)>=len(f.Blocks)||seen[from]{return false}
        seen[from]=true;bb:=f.Blocks[from]
        if len(bb.Instrs)!=0||bb.Term.Kind!=IRJump||len(bb.Term.Targets)!=1{return false}
        next:=bb.Term.Targets[0]
        if !typedIRProjectedInterfacePred(f,next,from){return false}
        from=next
    }
    return true
}

func typedIRProjectedInterfaceSourceFor(p *IRProgram,q *typedIRInterfacePlanner,spec typedIRProjectedInterfaceSourceSpec)(*typedIRProjectedInterfaceSourceReceipt,error){
    fail:=func(reason string)(*typedIRProjectedInterfaceSourceReceipt,error){
        return nil,fmt.Errorf("unproved neutral projected interface source: %s",reason)
    }
    if p==nil||q==nil||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
        p.Compiler==nil||p.Entry==0||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.manualPlan!=nil||
        p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||p.manualUnsafeRegions!=nil||
        len(p.manualBodies)!=0||len(p.manualInitializers)!=0||
        p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||p.externalPlan!=nil||
        p.externalValueStartup!=nil||p.externalManualProvider!=nil||p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||
        p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||p.privateInitializerPartition!=nil||p.selectedSubsetUse!=nil{
        return fail("exact ordinary selected source only")
    }
    b:=q.familyBindings
    if b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil||b.Graph.expanded!=len(b.Graph.instances)||
        (b.Graph.selectedSourceProgram!=nil&&b.Graph.selectedSourceProgram!=p){
        return fail("exact closed ordinary checked graph")
    }
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    if e:=verifyTypedIR(p);e!=nil{return nil,e}
    if spec.Projection==nil||spec.Projection.Exported()||spec.Projection.Embedded()||spec.Closed==nil||
        spec.AlternateFlag==nil||spec.Selected==nil||spec.Alternate==nil||spec.Selected==spec.Alternate||
        spec.Constructor==nil||spec.ErrorType==nil||spec.ErrorValue==nil||spec.ErrorValue.Kind()!=constant.Int{
        return fail("actual explicit checked source objects and candidate classes")
    }
    parent,e:=typedIRProjectedInterfaceSourceFrame(p,b,spec.Wrapper);if e!=nil{return nil,e}
    lower,e:=typedIRProjectedInterfaceSourceFrame(p,b,spec.Factory);if e!=nil{return nil,e}
    sig,ls:=parent.inst.Signature,lower.inst.Signature
    if sig.Variadic()||ls.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(ls.TypeParams())!=0||
        typedIRParamLen(sig.RecvTypeParams())!=0||typedIRParamLen(ls.RecvTypeParams())!=0||
        sig.Params().Len()==0||!types.Identical(sig.Params(),ls.Params())||
        sig.Results().Len()!=2||ls.Results().Len()!=1{return fail("actual unchanged nongeneric original formals and single lower interface result")}
    public,wide,errType:=sig.Results().At(0).Type(),ls.Results().At(0).Type(),types.Universe.Lookup("error").Type()
    for _,typ:=range []types.Type{public,wide}{
        n,ok:=types.Unalias(typ).(*types.Named)
        if !ok||n.Origin()!=n||typedIRParamLen(n.TypeParams())!=0||n.TypeArgs()!=nil&&n.TypeArgs().Len()!=0{
            return fail("initial direct nongeneric named public/wide interfaces only")
        }
    }
    pi,ok:=public.Underlying().(*types.Interface)
    wi,wok:=wide.Underlying().(*types.Interface)
    if !ok||!wok||!pi.IsMethodSet()||!wi.IsMethodSet()||types.Identical(wide,public)||
        !types.AssignableTo(wide,public)||types.AssignableTo(public,wide)||
        !types.Identical(sig.Results().At(1).Type(),errType)||!types.AssignableTo(spec.ErrorType,errType){
        return fail("strict original checked interface narrowing and error carrier")
    }
    for _,n:=range []*types.Named{spec.Selected,spec.Alternate}{
        if n.Origin()!=n||!types.Implements(types.NewPointer(n),wi){return fail("both actual candidate concrete classes implement the lower interface")}
    }
    pp,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
    lp,lok:=types.Unalias(ls.Recv().Type()).(*types.Pointer)
    if !ok||!lok||!types.Identical(spec.Projection.Type(),ls.Recv().Type()){return fail("actual owner and projected child pointer receivers")}
    owner,ok:=pp.Elem().(*types.Named);child,cok:=lp.Elem().(*types.Named)
    if !ok||!cok||owner.Origin()!=owner||child.Origin()!=child{return fail("actual original nominal owner and projected child")}
    parentRecord,ok:=owner.Underlying().(*types.Struct)
    if !ok{return fail("actual owner record")}
    if len(parent.decl.Body.List)!=2||len(lower.decl.Body.List)!=2{return fail("exact direct guard and return source bodies")}
    guard,ok:=parent.decl.Body.List[0].(*ast.IfStmt)
    ret,rok:=parent.decl.Body.List[1].(*ast.ReturnStmt)
    if !ok||!rok||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1||len(ret.Results)!=2{return fail("actual original terminating guard and forwarded tuple")}
    or,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||or.Op!=token.LOR{return fail("actual short-circuit source guard")}
    nilCmp,ok:=ast.Unparen(or.X).(*ast.BinaryExpr)
    isNil:=func(info *types.Info,e ast.Expr)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==types.Universe.Lookup("nil")}
    info:=parent.pkg.Info
    if !ok||nilCmp.Op!=token.EQL||!typedIROwnedLifecycleLocal(info,nilCmp.X,sig.Recv())||!isNil(info,nilCmp.Y)||
        !isNil(info,ret.Results[1]){return fail("actual sampled receiver nil comparison and explicit nil success error")}
    guarded,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(guarded.Results)!=2||!isNil(info,guarded.Results[0])||
        !types.Identical(info.TypeOf(guarded.Results[1]),spec.ErrorType){
        return fail("actual nil public and selected concrete source error return")
    }
    value:=info.Types[ast.Unparen(guarded.Results[1])].Value
    if value==nil||value.Kind()!=constant.Int||!constant.Compare(value,token.EQL,spec.ErrorValue){return fail("actual checked concrete source error sentinel")}
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=sig.Params().Len()||
        !types.Identical(info.TypeOf(call),wide){return fail("actual source single-interface delegation")}
    methodExpr,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok{return fail("actual direct selected child method")}
    fieldExpr,ok:=ast.Unparen(methodExpr.X).(*ast.SelectorExpr)
    if !ok||!typedIROwnedLifecycleLocal(info,fieldExpr.X,sig.Recv()){return fail("same actual source owner projection")}
    selectedField,selectedMethod:=info.Selections[fieldExpr],info.Selections[methodExpr]
    exact:=types.NewMethodSet(spec.Projection.Type()).Lookup(spec.Factory.Pkg(),spec.Factory.Name())
    if selectedField==nil||selectedField.Kind()!=types.FieldVal||selectedField.Obj()!=spec.Projection||
        len(selectedField.Index())!=1||!types.Identical(selectedField.Recv(),sig.Recv().Type())||
        selectedMethod==nil||selectedMethod.Kind()!=types.MethodVal||selectedMethod.Obj()!=spec.Factory||
        len(selectedMethod.Index())!=1||!types.Identical(selectedMethod.Recv(),ls.Recv().Type())||exact==nil||exact.Obj()!=spec.Factory{
        return fail("exact checked field and method without promotion")
    }
    ordinal:=selectedField.Index()[0]
    if ordinal<0||ordinal>=parentRecord.NumFields()||parentRecord.Field(ordinal)!=spec.Projection{return fail("exact checked owner field ordinal")}
    for i,arg:=range call.Args{
        if !typedIROwnedLifecycleLocal(info,arg,sig.Params().At(i))||
            !types.Identical(info.TypeOf(arg),ls.Params().At(i).Type()){return fail("unchanged exact forwarded formal order")}
    }
    shape:=&typedIRArchivedGuardedProjectedDelegateShape{sig.Recv(),spec.Projection,child,spec.Factory,fieldExpr,call,ret,ordinal}
    sites,initializer,e:=typedIRArchivedGuardedOwnerFieldInventory(p,parent.pkg,spec.Constructor,shape)
    if e!=nil{return nil,e}
    if len(sites)!=2||initializer==nil{return fail("only actual selected projected source use and one constructor initializer")}
    ctorPkg,ctorFile,ctorDecl,e:=typedIROwnedLifecycleSource(p,spec.Constructor);if e!=nil{return nil,e}
    ctorSig,ok:=spec.Constructor.Type().(*types.Signature)
    if !ok||ctorSig.Recv()!=nil||ctorSig.Variadic()||typedIRParamLen(ctorSig.TypeParams())!=0||
        ctorSig.Results().Len()!=1||!types.Identical(ctorSig.Results().At(0).Type(),sig.Recv().Type())||
        len(ctorDecl.Body.List)!=1{return fail("actual source owner constructor")}
    ctorRet,ok:=ctorDecl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ctorRet.Results)!=1{return fail("actual owner constructor return")}
    parentAddress,ok:=ast.Unparen(ctorRet.Results[0]).(*ast.UnaryExpr)
    if !ok||parentAddress.Op!=token.AND||!types.Identical(ctorPkg.Info.TypeOf(parentAddress),sig.Recv().Type()){return fail("source owner construction is a fresh pointer literal")}
    parentLiteral,ok:=ast.Unparen(parentAddress.X).(*ast.CompositeLit)
    if !ok{return fail("actual source owner literal")}
    contained:=false
    for _,el:=range parentLiteral.Elts{if el==initializer{contained=true}}
    childAddress,ok:=ast.Unparen(initializer.Value).(*ast.UnaryExpr)
    if !contained||!ok||childAddress.Op!=token.AND||!types.Identical(ctorPkg.Info.TypeOf(childAddress),ls.Recv().Type()){
        return fail("actual fresh nonnil projected constructor field syntax")
    }
    if _,ok:=ast.Unparen(childAddress.X).(*ast.CompositeLit);!ok{return fail("actual fresh projected child literal")}
    delegate,e:=typedIRArchivedOwnerProjectionIRCallFor(p,p,b,parent.frame,parent.inst,parent.rows,call,fieldExpr,spec.Projection,ordinal,spec.Factory,false)
    if e!=nil{return nil,e}
    guardBlock,returnBlock,e:=typedIRProjectedInterfaceParentIR(parent,spec,guard,or,nilCmp,guarded,ret,delegate,public,wide,errType)
    if e!=nil{return nil,e}
    selected,alternate,e:=typedIRProjectedInterfaceLowerIR(lower,spec,wide)
    if e!=nil{return nil,e}
    if e=typedIRProjectedInterfaceAdapters(p,q,public,parent.frame.Symbol,&selected,&alternate);e!=nil{return nil,e}
    wrapperRow,e:=typedIRDiagnosticDeclarationFor(p,parent.file,parent.decl);if e!=nil{return nil,e}
    lowerRow,e:=typedIRDiagnosticDeclarationFor(p,lower.file,lower.decl);if e!=nil{return nil,e}
    ctorRow,e:=typedIRDiagnosticDeclarationFor(p,ctorFile,ctorDecl);if e!=nil{return nil,e}
    wrapperSHA,e:=typedIRManualMaintenanceRegionSHA(p,parent.file,parent.decl);if e!=nil{return nil,e}
    lowerSHA,e:=typedIRManualMaintenanceRegionSHA(p,lower.file,lower.decl);if e!=nil{return nil,e}
    ctorSHA,e:=typedIRManualMaintenanceRegionSHA(p,ctorFile,ctorDecl);if e!=nil{return nil,e}
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    return &typedIRProjectedInterfaceSourceReceipt{WrapperDeclaration:wrapperRow.ID,LowerDeclaration:lowerRow.ID,
        ConstructorDeclaration:ctorRow.ID,WrapperSHA:wrapperSHA,LowerSHA:lowerSHA,ConstructorSHA:ctorSHA,
        ProjectionSites:sites,Selected:selected,Alternate:alternate,GuardReturn:guardBlock,DelegatedReturn:returnBlock,
        NeedsIndependentOwnerAndClassAdmission:true,program:p,planner:q},nil
}

// The actual renderer uses the instruction carrier and storage form,
// not merely the SSA result table. Authenticate both before issuing
// a source receipt.
func typedIRProjectedInterfaceBoxTarget(p *IRProgram,op IRInstr,result IRValueID,target types.Type)bool{
    return op.Op==IRBox&&len(op.Results)==1&&op.Results[0]==result&&len(op.Inputs)==1&&op.Symbol==0&&len(op.Places)==0&&
        typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),target)
}
func typedIRProjectedInterfaceValueZero(p *IRProgram,op IRInstr,result IRValueID,target types.Type)bool{
    return op.Op==IRZero&&len(op.Results)==1&&op.Results[0]==result&&len(op.Inputs)==0&&op.Symbol==0&&len(op.Places)==0&&
        typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),target)
}

func typedIRProjectedInterfaceParentIR(f *typedIRProjectedInterfaceFrame,spec typedIRProjectedInterfaceSourceSpec,guard *ast.IfStmt,or,nilCmp *ast.BinaryExpr,guarded,ret *ast.ReturnStmt,
    delegate *typedIRArchivedOwnerProjectionIRCall,public,wide,errType types.Type)(IRBlockID,IRBlockID,error){
    fail:=func(reason string)(IRBlockID,IRBlockID,error){return 0,0,fmt.Errorf("projected interface parent IR: %s",reason)}
    frame,p:=f.frame,f.program
    type point struct{b IRBlockID;i int}
    expected:=map[point]bool{}
    mark:=func(row typedIRArchivedOwnerProjectionActualInstr){expected[point{row.b,row.i}]=true}
    markPoint:=func(row typedIRArchivedOwnerProjectionIRPoint){expected[point{row.Block,row.Instruction}]=true}
    nilOwner,e:=f.actualSlot(nilCmp.X,frame.Receiver);if e!=nil{return 0,0,e};mark(nilOwner)
    nilTest,e:=f.sourceOp(nilCmp,IRIsNil);if e!=nil{return 0,0,e};mark(nilTest)
    if nilTest.b!=frame.Entry||nilOwner.b!=nilTest.b||nilOwner.i>=nilTest.i||
        nilTest.op.Token!=token.EQL||len(nilTest.op.Inputs)!=1||nilTest.op.Inputs[0]!=nilOwner.op.Results[0]||
        len(nilTest.op.Results)!=1||!typedIRArchivedOwnerProjectionOneUse(frame,nilOwner.op.Results[0],typedIRArchivedOwnerProjectionUse{nilTest.b,nilTest.i,"input",0}){
        return fail("actual original receiver nil test")
    }
    closed,e:=f.boolField(or.Y,spec.Closed);if e!=nil{return 0,0,e};mark(closed)
    closedSel:=ast.Unparen(or.Y).(*ast.SelectorExpr)
    closedOwner,e:=f.actualSlot(closedSel.X,frame.Receiver);if e!=nil{return 0,0,e};mark(closedOwner)
    term:=frame.Blocks[nilTest.b].Term
    left:=nilTest.op.Results[0]
    if term.Kind!=IRBranch||term.Span!=p.SpanNode(or)||len(term.Inputs)!=1||term.Inputs[0]!=left||
        len(term.Targets)!=2||term.Targets[1]!=closed.b||!typedIRProjectedInterfacePred(frame,nilTest.b){
        return fail("actual nil true skips closed field, false samples field")
    }
    skip,rhs:=term.Targets[0],term.Targets[1]
    if skip==0||rhs==0||skip==rhs||!typedIRProjectedInterfacePred(frame,skip,nilTest.b)||!typedIRProjectedInterfacePred(frame,rhs,nilTest.b){
        return fail("no alternate predecessor for short circuit")
    }
    sb,rb:=frame.Blocks[skip],frame.Blocks[rhs]
    if sb.Term.Kind!=IRJump||rb.Term.Kind!=IRJump||len(sb.Term.Targets)!=1||len(rb.Term.Targets)!=1||
        sb.Term.Targets[0]!=rb.Term.Targets[0]||len(sb.Instrs)!=1||len(rb.Instrs)!=closed.i+2{
        return fail("actual two short-circuit stores join")
    }
    a,z:=sb.Instrs[0],rb.Instrs[closed.i+1]
    if a.Op!=IRStore||z.Op!=IRStore||a.Span!=p.SpanNode(or)||z.Span!=a.Span||
        len(a.Places)!=1||len(z.Places)!=1||a.Places[0]!=z.Places[0]||
        len(a.Inputs)!=1||a.Inputs[0]!=left||len(z.Inputs)!=1||z.Inputs[0]!=closed.op.Results[0]||
        !typedIRArchivedOwnerProjectionOneUse(frame,closed.op.Results[0],typedIRArchivedOwnerProjectionUse{rhs,closed.i+1,"input",0}){
        return fail("exact same local OR temp stores original nil and closed values")
    }
    leftUses:=typedIRArchivedOwnerProjectionUses(frame,left)
    if len(leftUses)!=2{return fail("exact nil test use census")}
    wantLeft:=map[typedIRArchivedOwnerProjectionUse]bool{{nilTest.b,len(frame.Blocks[nilTest.b].Instrs),"term",0}:true,{skip,0,"input",0}:true}
    for _,use:=range leftUses{if !wantLeft[use]{return fail("unexpected nil test consumer")};delete(wantLeft,use)}
    mark(typedIRArchivedOwnerProjectionActualInstr{skip,0,a});mark(typedIRArchivedOwnerProjectionActualInstr{rhs,closed.i+1,z})
    tmp:=frame.Places[a.Places[0]]
    if tmp.Kind!=IRPlaceSymbol||tmp.Symbol==0||int(tmp.Symbol)>=len(p.Symbols)||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,tmp.Type),types.Typ[types.Bool]){
        return fail("actual ordinary local boolean temporary")
    }
    tempRow:=p.Symbols[tmp.Symbol];localCount:=0
    for _,id:=range frame.Locals{if id==tmp.Symbol{localCount++}}
    if tempRow.Global||tempRow.Object!=nil||tempRow.Kind!=IRSymbolVar||tempRow.Package!=frame.Package||
        tempRow.Span!=p.SpanNode(or)||tempRow.Name!=fmt.Sprintf("tmp_%d",tmp.Symbol)||localCount!=1||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,tempRow.Type),types.Typ[types.Bool]){
        return fail("actual fresh generated OR temporary with no source object")
    }
    for _,group:=range [][]IRSymbolID{frame.Params,frame.Results,frame.Captures,frame.CapturedCells,[]IRSymbolID{frame.Receiver}}{
        for _,id:=range group{if id==tmp.Symbol{return fail("actual fresh generated OR temporary is not a source frame slot")}}
    }
    declared,zeroed,initialized:=-1,-1,-1
    for j,op:=range frame.Blocks[nilTest.b].Instrs{
        if expected[point{nilTest.b,j}]{continue}
        if op.Span!=p.SpanNode(or){return fail("unexpected original instruction before nil branch")}
        switch op.Op{
        case IRDeclare:
            if declared!=-1||op.Symbol!=tmp.Symbol||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),types.Typ[types.Bool]){
                return fail("actual OR temporary declaration")
            }
            declared=j
        case IRZero:
            if zeroed!=-1||len(op.Results)!=1||!typedIRProjectedInterfaceValueZero(p,op,op.Results[0],types.Typ[types.Bool])||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,op.Results[0]),types.Typ[types.Bool]){
                return fail("actual pure OR temporary zero")
            }
            zeroed=j
        case IRStore:
            if initialized!=-1||len(op.Places)!=1||len(op.Inputs)!=1||frame.Places[op.Places[0]].Kind!=IRPlaceSymbol||
                frame.Places[op.Places[0]].Symbol!=tmp.Symbol{return fail("actual OR temp initialization")}
            initialized=j
        default:return fail("unexpected original preguard instruction")
        }
        expected[point{nilTest.b,j}]=true
    }
    if declared<0||zeroed<=declared||initialized<=zeroed{return fail("ordered local temporary initialization")}
    zeroValue:=frame.Blocks[nilTest.b].Instrs[zeroed].Results[0]
    if frame.Blocks[nilTest.b].Instrs[initialized].Inputs[0]!=zeroValue||
        !typedIRArchivedOwnerProjectionOneUse(frame,zeroValue,typedIRArchivedOwnerProjectionUse{nilTest.b,initialized,"input",0}){
        return fail("actual local temporary zero stores exactly once")
    }
    merged,e:=f.sourceOp(or,IRLoad);if e!=nil{return 0,0,e};mark(merged)
    done:=sb.Term.Targets[0]
    if merged.b!=done||merged.i!=0||!typedIRProjectedInterfacePred(frame,done,skip,rhs)||len(frame.Blocks[done].Instrs)!=1||
        len(merged.op.Places)!=1||merged.op.Places[0]!=a.Places[0]||len(merged.op.Results)!=1{
        return fail("actual OR merged temporary load")
    }
    branch:=frame.Blocks[done].Term
    if branch.Kind!=IRBranch||branch.Span!=p.SpanNode(guard)||len(branch.Targets)!=2||
        len(branch.Inputs)!=1||branch.Inputs[0]!=merged.op.Results[0]||
        !typedIRArchivedOwnerProjectionOneUse(frame,merged.op.Results[0],typedIRArchivedOwnerProjectionUse{done,1,"term",0}){
        return fail("actual original guard consumes merged boolean")
    }
    yes,no:=branch.Targets[0],branch.Targets[1]
    if yes==no||!typedIRProjectedInterfacePred(frame,yes,done)||!typedIRProjectedInterfacePred(frame,no,done)||
        !typedIRProjectedInterfaceEmptyPath(frame,no,delegate.Call.Block){return fail("actual guarded continuation has no bypass")}
    failure:=frame.Blocks[yes].Term
    if failure.Kind!=IRReturn||failure.UseResultSlots||failure.Span!=p.SpanNode(guarded)||len(failure.Inputs)!=2{
        return fail("actual original failure return")
    }
    pubZero,errorBox:=f.rows[failure.Inputs[0]],f.rows[failure.Inputs[1]]
    if !typedIRProjectedInterfaceValueZero(p,pubZero.op,failure.Inputs[0],public){return fail("actual pure public return zero")}
    if !typedIRProjectedInterfaceBoxTarget(p,errorBox.op,failure.Inputs[1],errType){return fail("actual error box instruction target")}
    if pubZero.b!=yes||errorBox.b!=yes||pubZero.op.Op!=IRZero||errorBox.op.Op!=IRBox||len(errorBox.op.Inputs)!=1||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,failure.Inputs[0]),public)||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,failure.Inputs[1]),errType){
        return fail("actual typed nil public result and error box")
    }
    constantRow:=f.rows[errorBox.op.Inputs[0]]
    if constantRow.b!=yes||constantRow.i>=errorBox.i||constantRow.op.Op!=IRConst||
        constantRow.op.Span!=p.SpanNode(ast.Unparen(guarded.Results[1]))||constantRow.op.Constant==nil||
        constantRow.op.Constant.Kind()!=constant.Int||!constant.Compare(constantRow.op.Constant,token.EQL,spec.ErrorValue)||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,errorBox.op.Inputs[0]),spec.ErrorType)||
        !typedIRArchivedOwnerProjectionOneUse(frame,errorBox.op.Inputs[0],typedIRArchivedOwnerProjectionUse{yes,errorBox.i,"input",0}){
        return fail("actual checked named concrete error value boxed")
    }
    for _,r:=range []typedIRArchivedOwnerProjectionActualInstr{pubZero,errorBox,constantRow}{mark(r)}
    if len(delegate.Results)!=1||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,delegate.Results[0]),wide){return fail("one checked delegated wide interface value")}
    db:=delegate.Call.Block;out:=frame.Blocks[db].Term
    if out.Kind!=IRReturn||out.UseResultSlots||out.Span!=p.SpanNode(ret)||len(out.Inputs)!=2{return fail("actual original successful return")}
    rebox,nilErr:=f.rows[out.Inputs[0]],f.rows[out.Inputs[1]]
    if !typedIRProjectedInterfaceBoxTarget(p,rebox.op,out.Inputs[0],public){return fail("actual public box instruction target")}
    if !typedIRProjectedInterfaceValueZero(p,nilErr.op,out.Inputs[1],errType){return fail("actual pure nil error return zero")}
    if rebox.b!=db||nilErr.b!=db||rebox.i<=delegate.Call.Instruction||nilErr.i<=delegate.Call.Instruction||
        rebox.op.Op!=IRBox||len(rebox.op.Inputs)!=1||rebox.op.Inputs[0]!=delegate.Results[0]||nilErr.op.Op!=IRZero||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,out.Inputs[0]),public)||
        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,out.Inputs[1]),errType)||
        !typedIRArchivedOwnerProjectionOneUse(frame,delegate.Results[0],typedIRArchivedOwnerProjectionUse{db,rebox.i,"input",0}){
        return fail("actual selected wide value reboxed and independent nil success error")
    }
    for _,pair:=range []struct{block IRBlockID;values []IRValueID}{{yes,failure.Inputs},{db,out.Inputs}}{
        for _,v:=range pair.values{if !typedIRArchivedOwnerProjectionOneUse(frame,v,typedIRArchivedOwnerProjectionUse{pair.block,len(frame.Blocks[pair.block].Instrs),"term",0}){
            return fail("actual returned value has another consumer")
        }}
    }
    for _,row:=range []typedIRArchivedOwnerProjectionIRPoint{delegate.OwnerSample,delegate.FieldSample,delegate.MethodRef,delegate.Call}{markPoint(row)}
    for _,v:=range delegate.originalCall.Inputs{mark(f.rows[v])}
    mark(rebox);mark(nilErr)
    for _,bb:=range frame.Blocks[1:]{for at,op:=range bb.Instrs{
        if !expected[point{bb.ID,at}]{return fail(fmt.Sprintf("unexpected original wrapper instruction %d/%d/%d",bb.ID,at,op.Op))}
    }}
    return yes,db,nil
}

func typedIRProjectedInterfaceLowerIR(f *typedIRProjectedInterfaceFrame,spec typedIRProjectedInterfaceSourceSpec,wide types.Type)(typedIRProjectedInterfaceAlternative,typedIRProjectedInterfaceAlternative,error){
    var empty typedIRProjectedInterfaceAlternative
    fail:=func(reason string)(typedIRProjectedInterfaceAlternative,typedIRProjectedInterfaceAlternative,error){
        return empty,empty,fmt.Errorf("projected interface lower IR: %s",reason)
    }
    info:=f.pkg.Info;frame,p:=f.frame,f.program
    g,ok:=f.decl.Body.List[0].(*ast.IfStmt)
    if !ok||g.Init!=nil||g.Else!=nil||len(g.Body.List)!=1{return fail("actual original alternative guard source")}
    yes,ok:=g.Body.List[0].(*ast.ReturnStmt)
    no,nok:=f.decl.Body.List[1].(*ast.ReturnStmt)
    if !ok||!nok||len(yes.Results)!=1||len(no.Results)!=1{return fail("actual original two alternative source returns")}
    alt,e:=f.boolField(g.Cond,spec.AlternateFlag);if e!=nil{return empty,empty,e}
    sel:=ast.Unparen(g.Cond).(*ast.SelectorExpr)
    altOwner,e:=f.actualSlot(sel.X,frame.Receiver);if e!=nil{return empty,empty,e}
    branch:=frame.Blocks[alt.b].Term
    if alt.b!=frame.Entry||branch.Kind!=IRBranch||branch.Span!=p.SpanNode(g)||len(branch.Inputs)!=1||
        branch.Inputs[0]!=alt.op.Results[0]||len(branch.Targets)!=2||branch.Targets[0]==branch.Targets[1]||
        !typedIRProjectedInterfacePred(frame,branch.Targets[0],alt.b)||!typedIRProjectedInterfacePred(frame,branch.Targets[1],alt.b)||
        !typedIRArchivedOwnerProjectionOneUse(frame,alt.op.Results[0],typedIRArchivedOwnerProjectionUse{alt.b,len(frame.Blocks[alt.b].Instrs),"term",0}){
        return fail("exact actual alternate bool sample and branch")
    }
    type point struct{b IRBlockID;i int}
    expected:=map[point]bool{{alt.b,alt.i}:true,{altOwner.b,altOwner.i}:true}
    mark:=func(row typedIRArchivedOwnerProjectionActualInstr){expected[point{row.b,row.i}]=true}
    sig:=f.inst.Signature
    prove:=func(ret *ast.ReturnStmt,n *types.Named,target IRBlockID)(typedIRProjectedInterfaceAlternative,error){
        bad:=func(reason string)(typedIRProjectedInterfaceAlternative,error){return empty,fmt.Errorf("projected interface alternative %s: %s",n.Obj().Name(),reason)}
        var out typedIRProjectedInterfaceAlternative
        address,ok:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
        if !ok||address.Op!=token.AND||!types.Identical(info.TypeOf(address),types.NewPointer(n)){return bad("actual original selected concrete pointer allocation")}
        literal,ok:=ast.Unparen(address.X).(*ast.CompositeLit)
        record,rok:=n.Underlying().(*types.Struct)
        if !ok||!rok||record.NumFields()!=sig.Params().Len()+1||len(literal.Elts)!=record.NumFields()||
            len(frame.Params)!=sig.Params().Len(){return bad("actual closed source constructor for parent and unchanged formals")}
        ctor,e:=f.sourceOp(address,IRComposite);if e!=nil{return empty,e};mark(ctor)
        if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,ctor.op.Type),types.NewPointer(n)){
            return bad("actual concrete pointer allocation instruction type")
        }
        if len(ctor.op.Results)!=1||len(ctor.op.Inputs)!=len(literal.Elts)||len(ctor.op.CompositeKeys)!=len(literal.Elts)||
            !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,ctor.op.Results[0]),types.NewPointer(n))||
            !typedIRProjectedInterfaceEmptyPath(frame,target,ctor.b){return bad("actual expected branch reaches only selected constructor")}
        out.Concrete=n;out.Source=p.SpanNode(ret);out.Block=ctor.b
        out.FormalFields=make([]*types.Var,sig.Params().Len())
        seen:=map[int]bool{}
        prior:=-1
        for j,el:=range literal.Elts{
            kv,ok:=el.(*ast.KeyValueExpr)
            if !ok{return bad("exact keyed original constructor fields")}
            key,ok:=ast.Unparen(kv.Key).(*ast.Ident)
            if !ok||len(ctor.op.CompositeKeys[j])!=1{return bad("actual checked field key")}
            ordinal:=ctor.op.CompositeKeys[j][0]
            if ordinal<0||ordinal>=record.NumFields()||seen[ordinal]||info.Uses[key]!=record.Field(ordinal){return bad("exact distinct source/IR constructor field ordinal")}
            seen[ordinal]=true;field:=record.Field(ordinal)
            symbol:=IRSymbolID(0)
            if typedIROwnedLifecycleLocal(info,kv.Value,sig.Recv()){
                if out.ParentField!=nil{return bad("duplicated original parent receiver")}
                out.ParentField=field;symbol=frame.Receiver
            }else{
                for k:=0;k<sig.Params().Len();k++{if typedIROwnedLifecycleLocal(info,kv.Value,sig.Params().At(k)){
                    if out.FormalFields[k]!=nil{return bad("duplicated forwarded original formal")}
                    out.FormalFields[k]=field;symbol=frame.Params[k];break
                }}
            }
            if symbol==0||!types.Identical(info.TypeOf(kv.Value),field.Type()){
                return bad("actual unchanged receiver or original formal")
            }
            sample,e:=f.actualSlot(kv.Value,symbol);if e!=nil{return empty,e};mark(sample)
            if sample.b!=ctor.b||sample.i<=prior||sample.i>=ctor.i||ctor.op.Inputs[j]!=sample.op.Results[0]||
                !typedIRArchivedOwnerProjectionOneUse(frame,sample.op.Results[0],typedIRArchivedOwnerProjectionUse{ctor.b,ctor.i,"input",0}){
                return bad("actual ordered original sampled constructor operand")
            }
            prior=sample.i
        }
        if out.ParentField==nil{return bad("actual parent receiver retained")}
        for _,field:=range out.FormalFields{if field==nil{return bad("actual every formal forwarded once")}}
        term:=frame.Blocks[ctor.b].Term
        if term.Kind!=IRReturn||term.UseResultSlots||term.Span!=p.SpanNode(ret)||len(term.Inputs)!=1{
            return bad("actual original alternative return")
        }
        box:=f.rows[term.Inputs[0]];mark(box)
        if !typedIRProjectedInterfaceBoxTarget(p,box.op,term.Inputs[0],wide){return bad("actual wide box instruction target")}
        if box.b!=ctor.b||box.i<=ctor.i||box.op.Op!=IRBox||len(box.op.Inputs)!=1||box.op.Inputs[0]!=ctor.op.Results[0]||
            !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,frame,term.Inputs[0]),wide)||
            !typedIRArchivedOwnerProjectionOneUse(frame,ctor.op.Results[0],typedIRArchivedOwnerProjectionUse{box.b,box.i,"input",0})||
            !typedIRArchivedOwnerProjectionOneUse(frame,term.Inputs[0],typedIRArchivedOwnerProjectionUse{ctor.b,len(frame.Blocks[ctor.b].Instrs),"term",0}){
            return bad("actual concrete constructor boxed exactly once and returned")
        }
        out.Box=term.Inputs[0]
        return out,nil
    }
    // The actual checked source declarations specify both possible
    // classes; the selected candidate is not a runtime admission.
    alternate,e:=prove(yes,spec.Alternate,branch.Targets[0]);if e!=nil{return empty,empty,e}
    selected,e:=prove(no,spec.Selected,branch.Targets[1]);if e!=nil{return empty,empty,e}
    if selected.Block==alternate.Block||selected.Box==alternate.Box{return fail("distinct actual concrete branches")}
    for _,bb:=range frame.Blocks[1:]{for at,op:=range bb.Instrs{
        if !expected[point{bb.ID,at}]{return fail(fmt.Sprintf("unexpected original lower instruction %d/%d/%d",bb.ID,at,op.Op))}
    }}
    return selected,alternate,nil
}

// Prove only a private whole local whose address is never observed
// and which is never captured. Without that premise a direct store
// census cannot exclude an intervening indirect write through an alias.
func typedIRProjectedInterfaceCallerStore(p *IRProgram,f *IRFunction,info *types.Info,local *types.Var,symbol IRSymbolID,block IRBlockID,before int)(int,IRValueID,error){
    fail:=func(reason string)(int,IRValueID,error){return -1,0,fmt.Errorf("projected interface actual caller store custody: %s",reason)}
    if p==nil||f==nil||f.Body==nil||info==nil||local==nil||symbol==0||int(symbol)>=len(p.Symbols)||
        p.Symbols[symbol].Global||p.Symbols[symbol].Object!=local||block==0||int(block)>=len(f.Blocks)||
        before<0||before>=len(f.Blocks[block].Instrs){return fail("actual whole local")}
    count:=0
    for _,id:=range f.Locals{
        if id==0||int(id)>=len(p.Symbols){return fail("actual local symbol roster")}
        if p.Symbols[id].Object==local{if id!=symbol{return fail("different physical symbol for same checked local")};count++}
    }
    if count!=1{return fail("unique actual frame-owned local")}
    for _,list:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Params,f.Results,[]IRSymbolID{f.Receiver}}{
        for _,id:=range list{
            if id==symbol||(id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==local){
                return fail("captured or non-private caller local")
            }
        }
    }
    sourceAddress,sourceCapture:=false,false
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.UnaryExpr:
            if x.Op==token.AND&&typedIROwnedLifecycleLocal(info,x.X,local){sourceAddress=true}
        case *ast.FuncLit:
            ast.Inspect(x.Body,func(node ast.Node)bool{
                if id,ok:=node.(*ast.Ident);ok&&info.Uses[id]==local{sourceCapture=true}
                return true
            })
            return false
        }
        return true
    })
    if sourceAddress||sourceCapture{return fail("actual source address-taken or captured caller local")}
    // Every place ancestry is inspected. No aggregate projection of
    // the whole interface slot is admitted, nor a second symbol for
    // the same checked local. Other unrelated private slots may exist.
    roots:=map[IRPlaceID]bool{}
    for _,place:=range f.Places[1:]{
        if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
            p.Symbols[place.Symbol].Object!=local{continue}
        if place.Symbol!=symbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
            !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,place.Type),local.Type()){
            return fail("actual canonical whole local place")
        }
        roots[place.ID]=true
    }
    if len(roots)==0{return fail("missing actual whole local places")}
    for _,place:=range f.Places[1:]{
        seen:=map[IRPlaceID]bool{}
        for parent:=place.Parent;parent!=0;parent=f.Places[parent].Parent{
            if int(parent)>=len(f.Places)||seen[parent]{return fail("malformed actual place ancestry")}
            if roots[parent]{return fail("projected caller local place")}
            seen[parent]=true
        }
    }
    storeAt,declareAt:=-1,-1
    declared:=0
    var written IRValueID
    for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
        if i.Symbol==symbol{
            if i.Op!=IRDeclare{return fail("unaccounted symbol-based caller local operation")}
            if len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,i.Type),local.Type()){
                return fail("unexpected actual caller local declaration form")
            }
            declared++
            if bb.ID==block{declareAt=j}
        }
        for _,place:=range i.Places{
            if !roots[place]{continue}
            switch i.Op{
            case IRLoad:
                if len(i.Places)!=1||len(i.Inputs)!=0||len(i.Results)!=1{return fail("unexpected caller local load")}
            case IRStore:
                if len(i.Places)!=1||len(i.Inputs)!=1||len(i.Results)!=0{return fail("multi-destination or malformed caller local store")}
                if bb.ID==block&&j<before{storeAt=j;written=i.Inputs[0]}
            case IRAddress:return fail("actual IR address-taken caller local")
            default:return fail("unclassified physical caller local place use")
            }
        }
    }}
    if declared!=1||declareAt<0||storeAt<=declareAt||written==0{return fail("actual same-block declaration and reaching direct store before receiver")}
    return storeAt,written,nil
}

// Scope only actual blocks potentially entered from the ordinary
// entry CFG. Exact constant boolean branches may narrow this structural
// reachability; this is not an actual execution trace.
func typedIRProjectedInterfaceEntryBlocks(f *IRFunction)map[IRBlockID]bool{
    reached:=map[IRBlockID]bool{}
    constants:=map[IRValueID]constant.Value{}
    for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
        if i.Op==IRConst&&len(i.Results)==1&&i.Constant!=nil&&i.Constant.Kind()==constant.Bool{constants[i.Results[0]]=i.Constant}
    }}
    todo:=[]IRBlockID{f.Entry}
    for len(todo)!=0{
        id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
        if id==0||int(id)>=len(f.Blocks)||reached[id]{continue}
        reached[id]=true;term:=f.Blocks[id].Term
        if term.Kind==IRBranch&&len(term.Inputs)==1&&len(term.Targets)==2{
            if value:=constants[term.Inputs[0]];value!=nil{
                if constant.BoolVal(value){todo=append(todo,term.Targets[0])}else{todo=append(todo,term.Targets[1])}
                continue
            }
        }
        todo=append(todo,term.Targets...)
    }
    return reached
}
func typedIRProjectedInterfacePublicMethodRef(p *IRProgram,f *IRFunction,i IRInstr,public types.Type)bool{
    if i.Op!=IRMethodRef{return false}
    if typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,i.DeclaringReceiver),public){return true}
    if len(i.Inputs)==1&&typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,i.Inputs[0]),public){return true}
    if len(i.Inputs)!=0||len(i.Results)!=1{return false}
    t:=typedIRArchivedOwnerProjectionValueType(p,f,i.Results[0])
    if t==nil{return false}
    sig,ok:=t.Underlying().(*types.Signature)
    if !ok||sig.Params().Len()==0{return false}
    receiver:=sig.Params().At(0).Type()
    if types.Identical(receiver,public){return true}
    reached,e:=typedIRSelectedReceiver(receiver,i.FieldPath)
    return e==nil&&typedIRArchivedOwnerProjectionSame(reached,public)
}
func typedIRProjectedInterfaceTupleAssignment(p *IRProgram,f *IRFunction,info *types.Info,call *ast.CallExpr,store IRInstr,local *types.Var)bool{
    var assignment *ast.AssignStmt;assignments:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        if a,ok:=n.(*ast.AssignStmt);ok&&len(a.Rhs)==1&&a.Rhs[0]==call{assignment=a;assignments++}
        return true
    })
    if assignments!=1||len(assignment.Lhs)!=2||store.Span!=p.SpanNode(assignment){return false}
    lhs,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident)
    return ok&&(info.Defs[lhs]==local||info.Uses[lhs]==local)
}

func typedIRProjectedInterfaceAdapters(p *IRProgram,q *typedIRInterfacePlanner,public types.Type,wrapper IRSymbolID,alternatives ...*typedIRProjectedInterfaceAlternative)error{
    fail:=func(reason string)error{return fmt.Errorf("projected interface actual caller/adapter: %s",reason)}
    wrapperFrame:=p.Function(wrapper)
    if wrapperFrame==nil||len(alternatives)!=2{return fail("actual original wrapper and two candidate classes")}
    b:=q.familyBindings;methods:=map[typedIRMethodID]*types.Func{}
    originalWrapper:=b.Graph.Instance(wrapperFrame.Instance)
    if originalWrapper==nil||originalWrapper.Signature==nil||originalWrapper.Signature.Recv()==nil||originalWrapper.Signature.Results().Len()!=2||
        !types.Identical(originalWrapper.Signature.Results().At(0).Type(),public){return fail("actual wrapper checked signature")}
    wrapperSig:=originalWrapper.Signature
    entry:=p.Function(p.Entry)
    if entry==nil{return fail("actual ordinary execution entry")}
    reachable:=typedIRProjectedInterfaceEntryBlocks(entry)
    // First account for every actual physical frame, including a
    // synthetic package initializer without an AST Body. No owner
    // route may disappear into a source-only filtering decision.
    for _,f:=range p.Functions{
        if f==nil{return fail("actual complete ordinary frame roster")}
        for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
            if op.Symbol!=wrapper{continue}
            if f!=entry||!reachable[bb.ID]||op.Op!=IRMethodRef{
                return fail("wrapper caller is not structurally entry reachable in ordinary entry frame")
            }
        }}
    }
    // The initial receipt admits direct wrapper receivers only. A
    // possible actual demanded adapter target equal to this wrapper
    // cannot lend or evade direct-call custody (no points-to grant).
    for _,d:=range q.dynamic{
        if !q.boxed[d.ID]{continue}
        for _,row:=range d.Methods{
            if q.demanded[row.ID]&&q.methodSymbols[row.Selection]==wrapper{
                return fail("initial direct wrapper profile excludes a demanded dynamic wrapper adapter")
            }
        }
    }
    consumers:=0
    for _,f:=range p.Functions{
        if f==nil||f.Body==nil||f.Instance==0{continue}
        pkg:=p.SourcePackage(f.Package)
        if pkg==nil||pkg.Info==nil{continue}
        rows:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
        for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{for _,v:=range op.Results{
            if v==0||rows[v].b!=0{return fail("unique actual caller value producers")}
            rows[v]=typedIRArchivedOwnerProjectionActualInstr{bb.ID,at,op}
        }}}
        sourceCall:=func(span IRSpan)(*ast.CallExpr,error){
            var out *ast.CallExpr;count:=0
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if _,ok:=n.(*ast.FuncLit);ok{return false}
                if call,ok:=n.(*ast.CallExpr);ok&&p.SpanNode(call)==span{out=call;count++}
                return true
            })
            if count!=1{return nil,fail("actual unique checked caller source call")}
            return out,nil
        }
        // Exact complete wrapper-result recipient slots, not every
            // unrelated public interface slot in the source frame.
        tracked:=map[IRSymbolID]*types.Var{}
        wrapperResults:=map[IRValueID]bool{}
        for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{
            if typedIRProjectedInterfacePublicMethodRef(p,f,op,public){
                return fail("initial direct public consumer profile excludes related method values and expressions")
            }
            if op.Op==IRCall&&op.Symbol==wrapper{return fail("unproved direct wrapper recipient route")}
            if op.Op!=IRMethodRef||op.Symbol!=wrapper{continue}
            if f!=entry||!reachable[bb.ID]{return fail("wrapper caller is not structurally entry reachable in ordinary entry frame")}
            if op.Instance!=wrapperFrame.Instance||len(op.Results)!=1||len(op.Inputs)!=1||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,op.Inputs[0]),wrapperSig.Recv().Type()){
                return fail("actual checked wrapper method value")
            }
            uses:=typedIRArchivedOwnerProjectionUses(f,op.Results[0])
            if len(uses)!=1||uses[0].kind!="callee"||uses[0].b!=bb.ID||uses[0].i<=at{
                return fail("unsupported retained or escaped wrapper method recipient")
            }
            invocation:=f.Blocks[uses[0].b].Instrs[uses[0].i]
            if invocation.Op!=IRCall||invocation.Callee!=op.Results[0]||invocation.Instance!=0||invocation.Symbol!=0||
                len(invocation.Inputs)!=wrapperSig.Params().Len()||len(invocation.Results)!=2{return fail("actual wrapper public tuple result")}
            for j,v:=range invocation.Inputs{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),wrapperSig.Params().At(j).Type()){
                return fail("actual wrapper caller checked argument type")
            }}
            for j,v:=range invocation.Results{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),wrapperSig.Results().At(j).Type()){
                return fail("actual wrapper caller checked tuple result type")
            }}
            result:=invocation.Results[0]
            resultUses:=typedIRArchivedOwnerProjectionUses(f,result)
            if len(resultUses)!=1||resultUses[0].kind!="input"||resultUses[0].b!=bb.ID||resultUses[0].i<=uses[0].i{
                return fail("unsupported wrapper public result escape")
            }
            write:=f.Blocks[resultUses[0].b].Instrs[resultUses[0].i]
            if write.Op!=IRStore||len(write.Places)!=1||len(write.Inputs)!=1||write.Inputs[0]!=result{
                return fail("actual direct wrapper first-result local store")
            }
            slot:=f.Places[write.Places[0]]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol==0||p.Symbols[slot.Symbol].Global{return fail("actual wrapper private local recipient")}
            local,ok:=p.Symbols[slot.Symbol].Object.(*types.Var)
            if !ok||!types.Identical(local.Type(),public){return fail("actual checked public local recipient")}
            made,e:=sourceCall(invocation.Span);if e!=nil{return e}
            ref,ok:=b.Graph.Resolve(f.Instance,made.Fun)
            if !ok||ref.Instance!=wrapperFrame.Instance||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
                op.Span!=p.SpanNode(made.Fun)||!typedIRProjectedInterfaceTupleAssignment(p,f,pkg.Info,made,write,local){
                return fail("actual original wrapper result assignment source")
            }
            tracked[slot.Symbol]=local;wrapperResults[result]=true
        }}
        loads:=map[IRSymbolID]int{}
        for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{
            for _,place:=range op.Places{
                slot:=f.Places[place]
                local:=tracked[slot.Symbol]
                if slot.Kind!=IRPlaceSymbol||local==nil{continue}
                switch op.Op{
                case IRStore:
                    if len(op.Inputs)!=1||len(op.Places)!=1{return fail("multi-destination or malformed caller local store")}
                    if !wrapperResults[op.Inputs[0]]{
                        return fail("unsupported alternate wrapper recipient store")
                    }
                case IRLoad:
                    if len(op.Results)!=1||len(op.Places)!=1||!reachable[bb.ID]{return fail("unsupported or disconnected wrapper recipient load")}
                    if _,written,e:=typedIRProjectedInterfaceCallerStore(p,f,pkg.Info,local,slot.Symbol,bb.ID,at);e!=nil{return e}else if !wrapperResults[written]{
                        return fail("actual wrapper recipient load must reach a wrapper result")
                    }
                    uses:=typedIRArchivedOwnerProjectionUses(f,op.Results[0])
                    if len(uses)!=1||uses[0].kind!="input"||uses[0].b!=bb.ID||uses[0].i<=at{return fail("unsupported wrapper recipient value escape")}
                    consumer:=f.Blocks[uses[0].b].Instrs[uses[0].i]
                    if consumer.Op!=IRIsNil&&(consumer.Op!=IRCallInterface||len(consumer.Inputs)==0||consumer.Inputs[0]!=op.Results[0]){
                        return fail("unsupported wrapper recipient beyond nil or direct public method")
                    }
                    loads[slot.Symbol]++
                case IRAddress:return fail("IR address-taken caller local")
                default:return fail("unsupported wrapper recipient other local operation")
                }
            }
        }}
        for symbol:=range tracked{if loads[symbol]==0{return fail("unobserved wrapper public local recipient")}}
        // Independently enumerate checked direct consumers of these
        // exact source locals. Physical retargeting must neither
        // silently disappear from the roster nor fabricate a caller.
        expectedCalls:=map[IRSpan]*types.Var{}
        observedCalls:=map[IRSpan]int{}
        trackedObjects:=map[*types.Var]bool{}
        for _,local:=range tracked{trackedObjects[local]=true}
        duplicateSource:=false
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if _,ok:=n.(*ast.FuncLit);ok{return false}
            call,ok:=n.(*ast.CallExpr);if !ok{return true}
            selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok{return true}
            base,ok:=ast.Unparen(selector.X).(*ast.Ident);if !ok{return true}
            local,ok:=pkg.Info.Uses[base].(*types.Var);if !ok||!trackedObjects[local]{return true}
            selection:=pkg.Info.Selections[selector]
            if selection==nil||selection.Kind()!=types.MethodVal||!types.Identical(selection.Recv(),public){return true}
            span:=p.SpanNode(call)
            if span.File==0||expectedCalls[span]!=nil{duplicateSource=true}
            expectedCalls[span]=local
            return true
        })
        if duplicateSource{return fail("unique checked tracked public source consumer roster")}
        for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{
            if op.Op!=IRCallInterface{continue}
            expected:=expectedCalls[op.Span]
            if len(op.Inputs)==0||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,op.Inputs[0]),public){
                if expected!=nil{return fail("actual tracked source consumer receiver differs")}
                continue
            }
            receiverRow:=rows[op.Inputs[0]]
            var actual *types.Var
            if receiverRow.op.Op==IRLoad&&len(receiverRow.op.Places)==1{
                place:=f.Places[receiverRow.op.Places[0]]
                if place.Kind==IRPlaceSymbol{actual=tracked[place.Symbol]}
            }
            if expected==nil&&actual==nil{continue}
            if expected==nil||actual!=expected{return fail("actual tracked source consumer receiver differs")}
            observedCalls[op.Span]++
            if f!=entry||!reachable[bb.ID]{return fail("actual public consumer must be entry reachable")}
            m,e:=irInterfaceMethodObject(p,op.Symbol);if e!=nil{return e}
            plan,e:=q.MethodFor(public,m);if e!=nil{return e}
            if plan.Method==0||!q.demanded[plan.Method]{return fail("actual demanded public method key")}
            consumer,e:=sourceCall(op.Span);if e!=nil{return e}
            discarded:=false
            if len(op.Results)==0{
                ast.Inspect(f.Body,func(n ast.Node)bool{
                    if _,ok:=n.(*ast.FuncLit);ok{return false}
                    if stmt,ok:=n.(*ast.ExprStmt);ok&&ast.Unparen(stmt.X)==consumer{discarded=true}
                    return true
                })
            }
            if plan.Signature==nil||len(op.Inputs)!=1+plan.Signature.Params().Len()||(!discarded&&len(op.Results)!=plan.Signature.Results().Len()){
                return fail("actual public method consumer argument and result arity")
            }
            for j,v:=range op.Inputs[1:]{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),plan.Signature.Params().At(j).Type()){
                return fail("actual public method consumer argument type")
            }}
            for j,v:=range op.Results{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),plan.Signature.Results().At(j).Type()){
                return fail("actual public method consumer result type")
            }}
            if old:=methods[plan.Method];old!=nil&&old!=m{return fail("different same-key checked public method")}
            methods[plan.Method]=m
            sel,ok:=ast.Unparen(consumer.Fun).(*ast.SelectorExpr)
            if !ok{return fail("actual source public method call")}
            checked:=pkg.Info.Selections[sel]
            name,ok:=ast.Unparen(sel.X).(*ast.Ident)
            if checked==nil||checked.Kind()!=types.MethodVal||checked.Obj()!=m||!ok{return fail("actual direct source public method on local result")}
            local,ok:=pkg.Info.Uses[name].(*types.Var)
            if !ok{return fail("actual consumer local variable")}
            read:=rows[op.Inputs[0]]
            if read.b!=bb.ID||read.i>=at||read.op.Op!=IRLoad||len(read.op.Places)!=1||
                read.op.Span!=p.SpanNode(consumer)||!typedIRArchivedOwnerProjectionOneUse(f,op.Inputs[0],typedIRArchivedOwnerProjectionUse{bb.ID,at,"input",0}){
                return fail("actual immediate public local receiver sample")
            }
            slot:=f.Places[read.op.Places[0]]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol==0||p.Symbols[slot.Symbol].Object!=local||p.Symbols[slot.Symbol].Global{
                return fail("actual same checked public local result slot")
            }
            storeAt,written,e:=typedIRProjectedInterfaceCallerStore(p,f,pkg.Info,local,slot.Symbol,bb.ID,read.i)
            if e!=nil{return e}
            made:=rows[written]
            if made.b!=bb.ID||made.i>=storeAt||made.op.Op!=IRCall||len(made.op.Results)!=2||
                made.op.Results[0]!=written||made.op.Callee==0||made.op.Instance!=0||made.op.Symbol!=0{
                return fail("actual first result of direct original wrapper call reaches public local")
            }
            methodRef:=rows[made.op.Callee]
            if methodRef.b!=bb.ID||methodRef.i>=made.i||methodRef.op.Op!=IRMethodRef||methodRef.op.Symbol!=wrapper||
                methodRef.op.Instance!=wrapperFrame.Instance||len(methodRef.op.Inputs)!=1||
                !typedIRArchivedOwnerProjectionOneUse(f,made.op.Callee,typedIRArchivedOwnerProjectionUse{bb.ID,made.i,"callee",0}){
                return fail("actual original selected wrapper bound method producer")
            }
            madeSource,e:=sourceCall(made.op.Span);if e!=nil{return e}
            ref,ok:=b.Graph.Resolve(f.Instance,madeSource.Fun)
            if !ok||ref.Instance!=wrapperFrame.Instance||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
                methodRef.op.Span!=p.SpanNode(madeSource.Fun){return fail("actual checked original wrapper source resolution")}
            if !typedIRProjectedInterfaceTupleAssignment(p,f,pkg.Info,madeSource,bb.Instrs[storeAt],local){
                return fail("actual original first result local used by public call")
            }
            consumers++
        }}
        for span:=range expectedCalls{if observedCalls[span]!=1{return fail("actual complete checked tracked consumer roster")}}
    }
    if consumers==0||len(methods)==0{return fail("actual public dynamic consumer demand")}
    for _,a:=range alternatives{
        a.AdapterSymbols=map[typedIRMethodID]IRSymbolID{}
        ptr:=types.NewPointer(a.Concrete)
        found:=0
        for _,d:=range q.dynamic{
            if !types.Identical(d.Go,ptr){continue}
            found++
            if d.ID==0||!q.boxed[d.ID]{return fail("actual boxed candidate concrete dynamic type")}
            pi:=public.Underlying().(*types.Interface)
            for j:=0;j<pi.NumMethods();j++{
                method:=pi.Method(j)
                selected:=types.NewMethodSet(ptr).Lookup(method.Pkg(),method.Name())
                if selected==nil||len(selected.Index())!=1||selected.Obj().(*types.Func).Origin()!=selected.Obj(){
                    return fail("initial direct nonpromoted candidate public methods only")
                }
                count:=0
                for _,row:=range d.Methods{if row.Method==selected.Obj(){
                    count++
                    if row.ID==0||q.demanded[row.ID]&&methods[row.ID]==nil{return fail("unaccounted demanded public method key")}
                }}
                if count!=1{return fail("actual candidate public method membership")}
            }
            for _,row:=range d.Methods{
                called:=methods[row.ID]
                if called==nil{continue}
                target:=types.NewMethodSet(ptr).Lookup(called.Pkg(),called.Name())
                sym:=q.methodSymbols[row.Selection];body:=p.Function(sym)
                if target==nil||len(target.Index())!=1||target.Obj()!=row.Method||a.AdapterSymbols[row.ID]!=0||sym==0||body==nil||
                    b.Graph.Instance(body.Instance)==nil||b.Graph.Instance(body.Instance).Origin!=row.Method||
                    body.ManualAdapter!=0||body.Body==nil||body.Closure!=0{return fail("actual candidate method adapter bound to concrete checked body")}
                a.AdapterSymbols[row.ID]=sym
            }
        }
        if found!=1||len(a.AdapterSymbols)!=len(methods){return fail("actual each candidate covers all observed public method keys")}
    }
    return nil
}
