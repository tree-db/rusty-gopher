package compiler

// Explicit source-only two-method focus. The original same-owner pointer
// receiver root and its one direct checked method are the only graph bodies;
// the callback is the actual formal value, never a resolved target, purity,
// nonnil, provider, startup or application authority.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "slices"
    "strconv"
)

type typedIRArchiveFocusMethodClosure struct {
    root, child *typedIRArchiveFocusDecl
    focus *typedIRArchiveDiagnosticFocusedCalls
    rootSig, childSig, callbackSig, boundSig *types.Signature
    receiver, key, callback, value, failure *types.Var
    resultSlice types.Type
    rangeStmt *ast.RangeStmt
    method, invoke *ast.CallExpr
    predicate *ast.BinaryExpr
    errorAssign *ast.AssignStmt
    errorReturn, nilReturn *ast.ReturnStmt
}

type typedIRArchiveLocalClosureBody struct {
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Blocks int `json:"blocks"`
    Instructions int `json:"instructions"`
    Values int `json:"values"`
    Places int `json:"places"`
}
type typedIRArchiveLocalClosureCall struct {
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    Callee IRValueID `json:"callee"`
    Inputs []IRValueID `json:"inputs"`
    Result IRValueID `json:"result"`
    Target IRInstanceID `json:"target_instance,omitempty"`
    TargetSymbol IRSymbolID `json:"target_symbol,omitempty"`
    Receiver IRValueID `json:"receiver_value,omitempty"`
    Formal IRSymbolID `json:"formal_symbol,omitempty"`
    Signature string `json:"signature"`
    Dynamic bool `json:"dynamic"`
}
type typedIRArchiveLocalClosureRange struct {
    Source typedIRArchiveLocalIRSpan `json:"source"`
    State IRValueID `json:"state"`
    Descriptor IRValueID `json:"descriptor"`
    InitBlock IRBlockID `json:"init_block"`
    NextBlock IRBlockID `json:"next_block"`
    ContinueBlock IRBlockID `json:"continue_block"`
    ExhaustedBlock IRBlockID `json:"exhausted_block"`
    Element IRValueID `json:"element"`
    ElementSymbol IRSymbolID `json:"element_symbol"`
    ElementType string `json:"element_type"`
}
type typedIRArchiveLocalClosureError struct {
    Symbol IRSymbolID `json:"symbol"`
    Result IRValueID `json:"callback_result"`
    Predicate IRValueID `json:"nil_predicate"`
    PredicateBlock IRBlockID `json:"predicate_block"`
    ErrorTarget IRBlockID `json:"error_target"`
    ContinueTarget IRBlockID `json:"continue_target"`
    ErrorReturnBlock IRBlockID `json:"error_return_block"`
    ErrorReturnValue IRValueID `json:"error_return_value"`
    NilReturnBlock IRBlockID `json:"nil_return_block"`
    NilReturnValue IRValueID `json:"nil_return_value"`
}
type typedIRArchiveLocalMethodClosureReport struct {
    Schema string `json:"schema"`
    Bodies []typedIRArchiveLocalClosureBody `json:"bodies"`
    ChildSourceProof *typedIRArchiveDiagnosticLocalBodyReport `json:"child_source_proof"`
    StaticCall typedIRArchiveLocalClosureCall `json:"static_call"`
    DynamicCall typedIRArchiveLocalClosureCall `json:"dynamic_call"`
    Range typedIRArchiveLocalClosureRange `json:"range"`
    Error typedIRArchiveLocalClosureError `json:"error"`
    StartupAuthority bool `json:"startup_authority"`
    EmissionAuthority bool `json:"emission_authority"`
    DynamicTargetResolved bool `json:"dynamic_target_resolved"`
}

func (c *typedIRArchiveFocusMethodClosure) matches(root *typedIRArchiveFocusDecl) bool {
    return c!=nil&&c.root==root&&root!=nil&&c.child!=nil&&c.child!=root&&c.child.owner==root.owner&&
        c.child.file==root.file&&c.child.origin!=root.origin&&c.focus!=nil&&c.focus.Complete&&
        c.focus.Status=="complete_static_census"&&c.focus.Root==root.row.ID&&len(c.focus.Bodies)==2&&
        c.focus.Bodies[0]==root.row&&c.focus.Bodies[1]==c.child.row
}

func typedIRArchiveClosureSelectionMatches(selection *types.Selection,row typedIRArchiveDiagnosticSourceCall)bool{
    return selection!=nil&&selection.Kind()==types.MethodVal&&len(selection.Index())==1&&len(row.Selection)==1&&
        row.Selection[0]==selection.Index()[0]&&row.Indirect==selection.Indirect()
}

func typedIRArchiveFocusMethodClosureSource(l *typedIRLoader,root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,
    focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,fragment bool)(*typedIRArchiveFocusMethodClosure,error){
    fail:=func(reason string)(*typedIRArchiveFocusMethodClosure,error){return nil,fmt.Errorf("focused two-method source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||l.sizes==nil||root==nil||root.owner==nil||root.owner.Info==nil||
        idx==nil||focus==nil||!focus.Complete||focus.Status!="complete_static_census"||
        focus.Root!=root.row.ID||len(focus.Bodies)!=2||focus.Bodies[0]!=root.row||
        focus.LocalFragmentRequested!=fragment||!focus.LocalBodyRequested||focus.VisitedNodes<=0||focus.VisitedNodes>4096||
        idx.byID[root.row.ID]!=root||idx.byOrigin[root.origin]!=root{return fail("different exact original focused root")}
    child:=idx.byID[focus.Bodies[1].ID]
    if child==nil||child==root||child.row!=focus.Bodies[1]||idx.byOrigin[child.origin]!=child||
        child.owner!=root.owner||child.file!=root.file||child.fileSHA!=root.fileSHA||child.raw.logical!=root.raw.logical||
        !bytes.Equal(child.raw.raw,root.raw.raw)||root.row.End-root.row.Start>64<<10||child.row.End-child.row.Start>64<<10{
        return fail("different actual same-owner/file checked child")
    }
    rs,owner,e:=typedIRArchiveFocusLocalSignature(root);if e!=nil||owner==nil{return fail("different root checked pointer method")}
    cs,co,e:=typedIRArchiveFocusLocalSignature(child);if e!=nil||co!=owner{return fail("different child checked pointer method")}
    if rs.Variadic()||cs.Variadic()||rs.Params().Len()!=2||rs.Results().Len()!=1||cs.Params().Len()!=1||cs.Results().Len()!=1||
        !types.Identical(rs.Recv().Type(),cs.Recv().Type())||!types.Identical(rs.Params().At(0).Type(),cs.Params().At(0).Type()){
        return fail("different actual two-method receiver and argument signatures")
    }
    key:=rs.Params().At(0);kb,ok:=key.Type().Underlying().(*types.Basic)
    if !ok||kb.Info()&types.IsInteger==0{return fail("unproved checked integral method key")}
    errno:=types.Universe.Lookup("error")
    if errno==nil||rs.Results().At(0).Name()!=""||!types.Identical(rs.Results().At(0).Type(),errno.Type()){return fail("different canonical error result")}
    sliceType:=cs.Results().At(0).Type();slice,ok:=sliceType.Underlying().(*types.Slice)
    if !ok||!typedIRArchiveFocusReferenceFreeRangeElement(slice.Elem()){return fail("unproved reference-free slice iteration value")}
    cb:=rs.Params().At(1);cbSig,ok:=cb.Type().(*types.Signature)
    if !ok||cbSig.Recv()!=nil||cbSig.Variadic()||typedIRParamLen(cbSig.TypeParams())!=0||
        cbSig.Params().Len()!=1||cbSig.Results().Len()!=1||!types.Identical(cbSig.Params().At(0).Type(),slice.Elem())||
        !types.Identical(cbSig.Results().At(0).Type(),errno.Type()){return fail("different actual callback formal signature")}
    info:=root.owner.Info
    uses:=func(x ast.Expr,obj types.Object)bool{
        id,ok:=ast.Unparen(x).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj
    }
    body:=root.decl.Body.List
    if len(body)!=2{return fail("root has other statements outside bounded range/error forwarding")}
    loop,ok:=body[0].(*ast.RangeStmt)
    if !ok||loop.Tok!=token.DEFINE||loop.Key==nil||loop.Value==nil||loop.Body==nil||len(loop.Body.List)!=1{
        return fail("different exact checked range profile")
    }
    blank,ok:=loop.Key.(*ast.Ident);if !ok||blank.Name!="_"{return fail("range key is not discarded")}
    valueID,ok:=loop.Value.(*ast.Ident);if !ok||valueID.Name=="_"{return fail("missing actual range value definition")}
    value,_:=info.Defs[valueID].(*types.Var)
    if value==nil||value.IsField()||!types.Identical(value.Type(),slice.Elem()){return fail("different actual range value definition")}
    call,ok:=ast.Unparen(loop.X).(*ast.CallExpr)
    if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||!uses(call.Args[0],key){return fail("different single direct method range expression")}
    selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok||!uses(selector.X,rs.Recv()){return fail("different sampled receiver")}
    selection:=info.Selections[selector]
    if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=child.origin||info.Uses[selector.Sel]!=child.origin||
        len(selection.Index())!=1||!types.Identical(selection.Recv(),rs.Recv().Type())||
        !types.Identical(info.TypeOf(call),sliceType){return fail("different checked direct nonpromoted method call")}
    bound,ok:=info.TypeOf(selector).(*types.Signature)
    if !ok||bound.Recv()!=nil||bound.Params().Len()!=1||bound.Results().Len()!=1||bound.Variadic()||
        !types.Identical(bound.Params().At(0).Type(),key.Type())||!types.Identical(bound.Results().At(0).Type(),sliceType){
        return fail("different checked bound method callable signature")
    }
    guard,ok:=loop.Body.List[0].(*ast.IfStmt)
    if !ok||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("different exact callback error forwarding branch")}
    assign,ok:=guard.Init.(*ast.AssignStmt)
    if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return fail("different actual callback result definition")}
    errID,ok:=assign.Lhs[0].(*ast.Ident);if !ok||errID.Name=="_"{return fail("missing actual error binding")}
    errVar,_:=info.Defs[errID].(*types.Var)
    if errVar==nil||errVar==value||!types.Identical(errVar.Type(),errno.Type()){return fail("different checked error binding")}
    invoke,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
    if !ok||invoke.Ellipsis.IsValid()||len(invoke.Args)!=1||!uses(invoke.Fun,cb)||!uses(invoke.Args[0],value)||
         !types.Identical(info.TypeOf(invoke),errno.Type()){return fail("different actual indirect formal callback invocation")}
    cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.NEQ||!uses(cond.X,errVar)||!uses(cond.Y,types.Universe.Lookup("nil")){
        return fail("different exact canonical nonnil error predicate")
    }
    er,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(er.Results)!=1||!uses(er.Results[0],errVar){return fail("different exact callback error forwarding return")}
    nr,ok:=body[1].(*ast.ReturnStmt)
    if !ok||len(nr.Results)!=1||!uses(nr.Results[0],types.Universe.Lookup("nil")){return fail("different exact terminal nil error return")}
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual original source file")}
    siteKey:=func(node ast.Node)([2]int,bool){
        if node==nil||l.c.fs.File(node.Pos())!=tf||l.c.fs.File(node.End())!=tf{return [2]int{},false}
        key:=[2]int{tf.Offset(node.Pos()),tf.Offset(node.End())}
        return key,key[0]>=root.row.Start&&key[1]>key[0]&&key[1]<=root.row.End
    }
    directKey,ok:=siteKey(call);if !ok{return fail("different actual direct call span")}
    callbackKey,ok:=siteKey(invoke);if !ok{return fail("different actual callback call span")}
    recvText,e:=budget.typeText(rs.Recv().Type());if e!=nil{return fail(e.Error())}
    matched:=map[[2]int]bool{}
    for _,edge:=range focus.Sites{
        row:=edge.Site
        if row.Owner==child.row.ID{
            if (row.Kind!="builtin"&&row.Kind!="conversion")||edge.Boundary!=""||row.Target!=""||
                row.Generic||row.ClosureDepth!=0||row.Invocation!="call"{return fail("child acquired another local or opaque call")}
            continue
        }
        k:=[2]int{row.Start,row.End}
        if row.Owner!=root.row.ID||row.GoFile!=root.row.GoFile||row.GoSHA256!=root.fileSHA||
            row.Generic||row.ClosureDepth!=0||row.Invocation!="call"||matched[k]||(k!=directKey&&k!=callbackKey){
            return fail("different exact root source call census")
        }
        if e:=budget.spendHash(k[1]-k[0]);e!=nil{return fail(e.Error())}
        if row.SHA256!=externalSHA(root.raw.raw[k[0]:k[1]]){return fail("different root call original bytes")}
        if k==directKey{
            if row.Kind!="direct_method"||edge.Boundary!=""||row.Target!=child.row.ID||row.Package!=child.origin.Pkg().Path()||
                row.Name!=child.origin.Name()||row.Receiver!=recvText||!typedIRArchiveClosureSelectionMatches(selection,row){
                return fail("different checked direct method source receipt")
            }
        }else if row.Kind!="indirect"||edge.Boundary!="indirect"||row.Target!=""||row.Package!=root.owner.Type.Path()||
            row.Name!=cb.Name()||row.Receiver!=""||len(row.Selection)!=0||row.Indirect{
            return fail("different unresolved callback formal source receipt")
        }
        matched[k]=true
    }
    if len(matched)!=2{return fail("incomplete direct/indirect source closure")}
    c:=&typedIRArchiveFocusMethodClosure{root:root,child:child,focus:focus,rootSig:rs,childSig:cs,callbackSig:cbSig,boundSig:bound,
        receiver:rs.Recv(),key:key,callback:cb,value:value,failure:errVar,resultSlice:sliceType,rangeStmt:loop,method:call,
        invoke:invoke,predicate:cond,errorAssign:assign,errorReturn:er,nilReturn:nr}
    if !c.matches(root){return fail("different actual two-method source closure")}
    return c,nil
}

type typedIRArchiveClosureOp struct {
    block IRBlockID
    index int
    row *IRInstr
}

func typedIRArchiveClosureBodyReceipt(f *IRFunction, row typedIRArchiveDiagnosticSourceDeclaration) typedIRArchiveLocalClosureBody {
    n:=0
    for _,b:=range f.Blocks{n+=len(b.Instrs)}
    return typedIRArchiveLocalClosureBody{Declaration:row,Instance:f.Instance,Symbol:f.Symbol,
        Blocks:len(f.Blocks)-1,Instructions:n,Values:len(f.Values)-1,Places:len(f.Places)-1}
}

// Lower the original two checked method bodies using the existing ordinary
// lowerer and verifier, but in a disposable exact private local graph.
func typedIRArchiveDiagnosticLocalMethodClosure(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,
    entries map[string]*typedIRArchiveDiagnosticSourcePackage,root *typedIRArchiveFocusDecl,idx *typedIRArchiveFocusIndex,
    focus *typedIRArchiveDiagnosticFocusedCalls,budget *typedIRArchiveFocusBudget,fragment bool)(out *typedIRArchiveDiagnosticLocalBodyReport){
    makeReport:=func(status,reason string)*typedIRArchiveDiagnosticLocalBodyReport{
        report:=&typedIRArchiveDiagnosticLocalBodyReport{Schema:"go2rust-archive-diagnostic-focused-local-ir/v1",Status:status,Failure:reason,
            Operations:map[string]int{},Calls:[]typedIRArchiveDiagnosticLocalBodyCall{},FormalRows:[]typedIRArchiveLocalIRFormal{},
            ValueRows:[]typedIRArchiveLocalIRValue{},PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
        if root!=nil{report.Root=root.row.ID;decl:=root.row;report.Declaration=&decl}
        if fragment{report.Fragment=&typedIRArchiveLocalFragmentObservation{Status:"blocked_by_local_ir"}}
        return report
    }
    fail:=func(reason string)*typedIRArchiveDiagnosticLocalBodyReport{return makeReport("refused",reason)}
    active:=""
    defer func(){
        if x:=recover();x!=nil{
            if f,ok:=x.(irLowerFailure);ok&&active!=""{out=fail("two-method local lower "+active+": "+f.Error())}else{
                out=fail("independent focused two-method local typed IR diagnostic interrupted")
            }
        }
    }()
    c,e:=typedIRArchiveFocusMethodClosureSource(l,root,idx,focus,budget,fragment)
    if e!=nil{return fail(e.Error())}
    // The child is independently source/call/place checked by the
    // already scoped singleton proof, selecting its exact rows from
    // the real complete two-body focus rather than fabricating a
    // normal program, focus receipt, or startup transaction.
    childProof:=typedIRArchiveDiagnosticLocalBodySelected(l,rows,entries,c.child,idx,focus,budget,false,nil,c)
    if childProof==nil||childProof.Status!="local_ir_checked"||childProof.Declaration==nil||*childProof.Declaration!=c.child.row||
        childProof.StartupExpanded||childProof.EmissionAuthority||childProof.Fragment!=nil||len(childProof.Calls)!=0||
        len(childProof.ReturnedReceiverDescriptors)!=1{
        if childProof!=nil&&childProof.Failure!=""{return fail("checked child local source proof: "+childProof.Failure)}
        return fail("checked child lacks the exact returned receiver descriptor source proof")
    }
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different actual local checker target")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    if len(root.owner.Info.InitOrder)>4096{return fail("focused local checked initializer metadata exceeds bound")}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
        InitOrder:append([]*types.Initializer(nil),root.owner.Info.InitOrder...)}
    file,ok:=idx.files[root.file]
    if !ok||file.raw.logical!=root.raw.logical||file.sha!=root.fileSHA||len(file.raw.raw)>8<<20||
        !bytes.Equal(file.raw.raw,root.raw.raw){return fail("different exact original checked two-method source file")}
    p.fileIDs[root.file]=1
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:file.raw.logical,
        Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:root.file})
    p.Packages[1].Files=[]IRFileID{1}
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root,methodClosure:c}
    graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
    if e!=nil{return fail("focused two-method instance graph: "+e.Error())}
    if graph==nil||graph.expanded!=len(graph.instances)||len(graph.instances)!=2||len(graph.initOwners)!=0||len(graph.closures)!=0||
        len(graph.decls)!=2{return fail("different actual two-method non-startup graph")}
    for _,inst:=range graph.Instances(){
        if inst==nil||inst.External||inst.InitOwner||inst.Manual!=nil||len(inst.Args)!=0||inst.Package!=root.owner||
            !((inst.Origin==root.origin&&inst.Decl==root.decl)||(inst.Origin==c.child.origin&&inst.Decl==c.child.decl)){
            return fail("two-method graph acquired an unrelated source authority")
        }
    }
    b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{return fail(e.Error())}
    if e=b.AddConcreteBodies();e!=nil{return fail(e.Error())}
    if len(p.Functions)!=2||p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0{
        return fail("different exact two-method non-startup shell")
    }
    frames:=map[*types.Func]*IRFunction{}
    for _,f:=range p.Functions{
        if f==nil||!typedIRDiagnosticPristine(f)||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Package!=1||f.File!=1||
            f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f{
            return fail("different exact pristine original method frame")
        }
        inst:=graph.Instance(f.Instance)
        if inst==nil||inst.Origin==nil||inst.Decl!=f.Decl||inst.Decl.Body!=f.Body||p.Symbols[f.Symbol].Object!=inst.Origin||
            frames[inst.Origin]!=nil||!typedIRDiagnosticConcreteReceiver(p,f,inst){
            return fail("different exact original method frame identity")
        }
        frames[inst.Origin]=f
    }
    rf,cf:=frames[root.origin],frames[c.child.origin]
    if rf==nil||cf==nil||rf==cf{return fail("missing actual original root/child frames")}
    ordered:=[]*IRFunction{rf,cf}
    receipts:=[]typedIRArchiveLocalClosureBody{}
    totalBlocks,totalInstructions,totalValues,totalPlaces:=0,0,0,0
    for i,f:=range ordered{
        source:=root.row;if i==1{source=c.child.row}
        active=source.ID
        if e:=lowerIRFunction(p,b,f);e!=nil{return fail("two-method local lower "+source.ID+": "+e.Error())}
        active=""
        if e:=typedIRFocusedLocalExtent(f);e!=nil{return fail(e.Error())}
        body:=typedIRArchiveClosureBodyReceipt(f,source)
        receipts=append(receipts,body)
        totalBlocks+=body.Blocks;totalInstructions+=body.Instructions;totalValues+=body.Values;totalPlaces+=body.Places
        if totalBlocks>256||totalInstructions>8192||totalValues>8192||totalPlaces>8192{return fail("focused two-method aggregate local IR extent exceeds bound")}
    }
    for _,f:=range ordered{if e:=verifyTypedIRFunction(p,f);e!=nil{return fail("two-method local verifier: "+e.Error())}}
    if receipts[1].Blocks!=childProof.Blocks||receipts[1].Instructions!=childProof.Instructions||
        receipts[1].Values!=childProof.Values||receipts[1].Places!=childProof.Places{
        return fail("different verified child body physical extent in the two-method graph")
    }
    if e:=typedIRArchiveClosureChildRejoin(p,cf,childProof,budget);e!=nil{return fail(e.Error())}
    detail,e:=typedIRArchiveVerifyMethodClosure(p,b,rf,cf,c,budget)
    if e!=nil{return fail(e.Error())}
    detail.Bodies=receipts
    detail.ChildSourceProof=childProof
    out=makeReport("local_method_closure_checked","")
    out.MethodClosure=detail
    if fragment{out.Fragment=typedIRObserveFocusedLocalClosureFragment(l,entries,p,b,rf,cf,c,out,budget)}
    return out
}

func typedIRArchiveVerifyMethodClosure(p *IRProgram,b *typedIRInstanceBindings,f,child *IRFunction,
    c *typedIRArchiveFocusMethodClosure,budget *typedIRArchiveFocusBudget)(*typedIRArchiveLocalMethodClosureReport,error){
    fail:=func(reason string)(*typedIRArchiveLocalMethodClosureReport,error){return nil,fmt.Errorf("focused two-method physical proof: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||child==nil||c==nil||f.Entry==0||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=2||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        f.Closure!=0||f.RangeDeferOwner!=0||f.InitOwner||len(f.Params)!=2||len(f.Results)!=1{
        return fail("different actual original root frame")
    }
    typeAt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    valType:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return typeAt(f.Values[id].Type)}
    sym:=func(obj *types.Var)IRSymbolID{
        id:=b.locals[f.Instance][obj];if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id||p.Symbols[id].Object!=obj||
            p.Symbols[id].Global||p.Symbols[id].Kind!=IRSymbolVar||!types.Identical(typeAt(p.Symbols[id].Type),obj.Type()){return 0};return id
    }
    recv,key,callback,value,errSym:=sym(c.receiver),sym(c.key),sym(c.callback),sym(c.value),sym(c.failure)
    anonymousResult:=sym(c.rootSig.Results().At(0))
    if recv==0||key==0||callback==0||value==0||errSym==0||anonymousResult==0||f.Results[0]!=anonymousResult||f.Receiver!=recv||f.Params[0]!=key||f.Params[1]!=callback{
        return fail("different actual receiver/formal/private slots")
    }
    allowed:=map[IRSymbolID]bool{recv:true,key:true,callback:true,value:true,errSym:true}
    if len(allowed)!=5||allowed[anonymousResult]{return fail("different distinct original slot identities")}
    for _,id:=range f.Locals{if !allowed[id]||id==recv||id==key||id==callback{return fail("unproved actual root local")}}
    for _,place:=range f.Places[1:]{
        if place.Kind!=IRPlaceSymbol||!allowed[place.Symbol]||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
            place.Type!=p.Symbols[place.Symbol].Type{return fail("root acquires a projected or other place")}
    }
    ops:=map[IROp][]typedIRArchiveClosureOp{}
    producers:=map[IRValueID]typedIRArchiveClosureOp{}
    uses:=map[IRValueID]int{}
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=&f.Blocks[bi]
        if block.ID!=IRBlockID(bi){return fail("different root block identity")}
        for i:=range block.Instrs{
            row:=&block.Instrs[i]
            op:=typedIRArchiveClosureOp{block:block.ID,index:i,row:row}
            switch row.Op{
            case IRLoad,IRStore,IRDeclare,IRZero,IRMethodRef,IRCall,IRRangeInit,IRRangeNext,IRIsNil:
            default:return fail("root acquired an unproved operation")
            }
            ops[row.Op]=append(ops[row.Op],op)
            for _,v:=range row.Results{if v==0||producers[v].row!=nil{return fail("different actual root value definition")};producers[v]=op}
            for _,v:=range row.Inputs{uses[v]++}
            if row.Callee!=0{uses[row.Callee]++}
        }
        for _,v:=range block.Term.Inputs{uses[v]++}
    }
    exact:=func(kind IROp,node ast.Node)(typedIRArchiveClosureOp,bool){
        span:=p.SpanNode(node);var found typedIRArchiveClosureOp
        for _,op:=range ops[kind]{if op.row.Span==span{if found.row!=nil{return typedIRArchiveClosureOp{},false};found=op}}
        return found,found.row!=nil&&span.File==f.File&&span.End>span.Start
    }
    result:=func(op typedIRArchiveClosureOp)IRValueID{
        if op.row==nil||len(op.row.Results)!=1{return 0};return op.row.Results[0]
    }
    loadFrom:=func(v IRValueID,s IRSymbolID)bool{
        op:=producers[v].row
        return op!=nil&&op.Op==IRLoad&&len(op.Inputs)==0&&len(op.Places)==1&&op.Places[0]!=0&&
            int(op.Places[0])<len(f.Places)&&f.Places[op.Places[0]].Symbol==s&&len(op.Results)==1&&op.Results[0]==v&&
            types.Identical(valType(v),typeAt(p.Symbols[s].Type))
    }
    storeFor:=func(s IRSymbolID,v IRValueID)(typedIRArchiveClosureOp,bool){
        var found typedIRArchiveClosureOp
        for _,op:=range ops[IRStore]{
            row:=op.row
            if len(row.Places)!=1||len(row.Inputs)!=1||row.Places[0]==0||int(row.Places[0])>=len(f.Places){return typedIRArchiveClosureOp{},false}
            if f.Places[row.Places[0]].Symbol!=s{continue}
            if found.row!=nil||row.Inputs[0]!=v{return typedIRArchiveClosureOp{},false};found=op
        }
        return found,found.row!=nil
    }
    if len(ops[IRMethodRef])!=1||len(ops[IRCall])!=2||len(ops[IRRangeInit])!=1||len(ops[IRRangeNext])!=1||
        len(ops[IRIsNil])!=1||len(ops[IRStore])!=2||len(ops[IRDeclare])!=2||len(ops[IRZero])!=1{
        return fail("different exact root operation census")
    }
    declared:=map[IRSymbolID]typedIRArchiveClosureOp{}
    for _,op:=range ops[IRDeclare]{
        s:=op.row.Symbol
        if (s!=value&&s!=errSym)||declared[s].row!=nil||op.row.Type!=p.Symbols[s].Type{return fail("different actual private declaration inventory")};declared[s]=op
    }
    methodRef,ok:=exact(IRMethodRef,c.method.Fun);if !ok{return fail("missing actual checked bound method constructor")}
    direct,ok:=exact(IRCall,c.method);if !ok{return fail("missing actual static local method invocation")}
    callbackCall,ok:=exact(IRCall,c.invoke);if !ok||callbackCall.row==direct.row{return fail("missing distinct actual formal callback invocation")}
    ref,ok:=b.Graph.Resolve(f.Instance,c.method.Fun)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.Origin!=c.child.origin||ref.Instance!=child.Instance||ref.DynamicInterface||
        ref.ReceiverBase==nil||len(ref.ReceiverPath)!=0||!types.Identical(ref.Signature,c.boundSig){
        return fail("different actual checked bound method graph reference")
    }
    m,d,cb:=methodRef.row,direct.row,callbackCall.row
    ordinaryMeta:=func(row *IRInstr)bool{
        return row.Closure==0&&row.DeclaringReceiver==0&&!row.Ellipsis&&!row.Spread&&row.BoundMask==0&&
            len(row.CompositeKeys)==0&&len(row.SelectCases)==0&&!row.SelectDefault&&row.Token==token.ILLEGAL&&row.Constant==nil&&
            row.Index==0&&len(row.Places)==0
    }
    if !ordinaryMeta(m)||!ordinaryMeta(d)||!ordinaryMeta(cb)||m.Callee!=0{return fail("different ordinary physical callable metadata")}
    if m.Symbol!=child.Symbol||m.Instance!=child.Instance||m.Receiver!=IRReceiverPointer||m.DeclaringReceiver!=0||len(m.FieldPath)!=0||
        len(m.Inputs)!=1||!loadFrom(m.Inputs[0],recv)||result(methodRef)==0||
        !types.Identical(typeAt(m.Type),c.boundSig)||!types.Identical(valType(result(methodRef)),c.boundSig)||d.Symbol!=0||d.Instance!=0||d.Callee!=result(methodRef)||
        d.Receiver!=IRReceiverNone||len(d.FieldPath)!=0||len(d.Inputs)!=1||!loadFrom(d.Inputs[0],key)||
        !types.Identical(typeAt(d.Type),c.boundSig)||result(direct)==0||!types.Identical(valType(result(direct)),c.resultSlice)||
        methodRef.block!=direct.block||methodRef.index>=direct.index||uses[result(methodRef)]!=1{
        return fail("different actual bound method constructor/call/receiver/argument identity")
    }
    if resolved,exists:=b.Graph.Resolve(f.Instance,c.invoke.Fun);exists&&
        (resolved.Kind!=typedIRIndirectFunction||resolved.Origin!=nil||resolved.Instance!=0||!types.Identical(resolved.Signature,c.callbackSig)){
        return fail("formal callback has a fabricated direct graph target")
    }
    if cb.Symbol!=0||cb.Instance!=0||cb.Receiver!=IRReceiverNone||len(cb.FieldPath)!=0||cb.Callee==0||!loadFrom(cb.Callee,callback)||
        len(cb.Inputs)!=1||!loadFrom(cb.Inputs[0],value)||!types.Identical(typeAt(cb.Type),c.callbackSig)||
        result(callbackCall)==0||!types.Identical(valType(result(callbackCall)),types.Universe.Lookup("error").Type()){
        return fail("different actual indirect formal callback operands/result")
    }
    init,ok:=exact(IRRangeInit,c.rangeStmt);if !ok{return fail("missing actual descriptor-sampled range init")}
    next,ok:=exact(IRRangeNext,c.rangeStmt);if !ok{return fail("missing actual synchronous slice range next")}
    ri,rn:=init.row,next.row
    slice:=c.resultSlice.Underlying().(*types.Slice)
    if ri.Type==0||int(ri.Type)>=len(p.Types){return fail("missing actual verified synthetic range type")}
    state:=p.Types[ri.Type]
    if state.ID!=ri.Type||state.Kind!=IRTypeRangeState||state.Go!=nil||!types.Identical(typeAt(state.RangeSource),c.resultSlice)||
        !types.Identical(typeAt(state.RangeKey),types.Typ[types.Int])||!types.Identical(typeAt(state.RangeValue),slice.Elem())||
        ri.Index!=2||rn.Index!=2||len(ri.Inputs)!=1||ri.Inputs[0]!=result(direct)||result(init)==0||f.Values[result(init)].Type!=ri.Type||
        rn.Type!=ri.Type||len(rn.Inputs)!=1||rn.Inputs[0]!=result(init)||len(rn.Results)!=3||
        !types.Identical(valType(rn.Results[0]),types.Typ[types.Bool])||!types.Identical(valType(rn.Results[1]),types.Typ[types.Int])||
        !types.Identical(valType(rn.Results[2]),slice.Elem())||uses[result(direct)]!=1||uses[result(init)]!=1||uses[rn.Results[1]]!=0||
        direct.block!=f.Entry||init.block!=f.Entry||direct.index>=init.index{
        return fail("different exact once-sampled returned slice descriptor and range state")
    }
    storeValue,ok:=storeFor(value,rn.Results[2]);if !ok{return fail("different range element binding")}
    storeError,ok:=storeFor(errSym,result(callbackCall));if !ok{return fail("different callback error result binding")}
    pred,ok:=exact(IRIsNil,c.predicate)
    if !ok||pred.row.Token!=token.NEQ||len(pred.row.Inputs)!=1||!loadFrom(pred.row.Inputs[0],errSym)||result(pred)==0||
        uses[rn.Results[2]]!=1||uses[result(callbackCall)]!=1||uses[cb.Callee]!=1||uses[cb.Inputs[0]]!=1{
        return fail("different exact canonical nonnil callback error predicate")
    }
    before:=func(a,z typedIRArchiveClosureOp)bool{return a.row!=nil&&z.row!=nil&&a.block==z.block&&a.index<z.index}
    if declared[value].row.Span!=p.SpanNode(c.rangeStmt)||storeValue.row.Span!=p.SpanNode(c.rangeStmt)||
        declared[errSym].row.Span!=p.SpanNode(c.errorAssign)||storeError.row.Span!=p.SpanNode(c.errorAssign)||
        !before(declared[value],storeValue)||!before(storeValue,producers[cb.Callee])||
        !before(producers[cb.Callee],producers[cb.Inputs[0]])||!before(producers[cb.Inputs[0]],callbackCall)||
        !before(callbackCall,declared[errSym])||!before(declared[errSym],storeError)||
        !before(storeError,producers[pred.row.Inputs[0]])||!before(producers[pred.row.Inputs[0]],pred){
        return fail("different synchronous range value/callback/error ordering")
    }
    if !before(producers[m.Inputs[0]],methodRef)||!before(methodRef,producers[d.Inputs[0]])||!before(producers[d.Inputs[0]],direct){
        return fail("different exact method receiver/argument evaluation order")
    }
    terms:=func(id IRBlockID)*IRTerminator{if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil};return &f.Blocks[id].Term}
    nt,et,it:=terms(next.block),terms(pred.block),terms(init.block)
    if nt==nil||et==nil||it==nil||nt.Kind!=IRBranch||len(nt.Inputs)!=1||nt.Inputs[0]!=rn.Results[0]||len(nt.Targets)!=2||
        et.Kind!=IRBranch||len(et.Inputs)!=1||et.Inputs[0]!=result(pred)||len(et.Targets)!=2||nt.Targets[0]!=storeValue.block||
        it.Kind!=IRJump||len(it.Targets)!=1||it.Targets[0]!=next.block||uses[rn.Results[0]]!=1||uses[result(pred)]!=1{
        return fail("different actual ordered range/error branch successors")
    }
    lookupReturn:=func(node *ast.ReturnStmt)(IRBlockID,*IRTerminator){
        var id IRBlockID;var found *IRTerminator
        for bi:=1;bi<len(f.Blocks);bi++{term:=&f.Blocks[bi].Term
            if term.Kind==IRReturn&&term.Span==p.SpanNode(node){if found!=nil{return 0,nil};id,found=f.Blocks[bi].ID,term}
        }
        return id,found
    }
    eb,er:=lookupReturn(c.errorReturn);nb,nr:=lookupReturn(c.nilReturn)
    if er==nil||nr==nil||eb==nb||er.UseResultSlots||nr.UseResultSlots||len(er.Inputs)!=1||len(nr.Inputs)!=1||
        !loadFrom(er.Inputs[0],errSym)||producers[nr.Inputs[0]].row==nil||producers[nr.Inputs[0]].row.Op!=IRZero||
        !types.Identical(valType(nr.Inputs[0]),types.Universe.Lookup("error").Type())||
        producers[er.Inputs[0]].block!=eb||producers[nr.Inputs[0]].block!=nb||uses[nr.Inputs[0]]!=1{
        return fail("different exact returned callback error or terminal canonical nil")
    }
    follows:=func(start,target IRBlockID)bool{
        seen:=map[IRBlockID]bool{}
        for start!=0&&!seen[start]{
            if start==target{return true};seen[start]=true
            term:=terms(start);if term==nil||term.Kind!=IRJump||len(term.Targets)!=1||len(f.Blocks[start].Instrs)!=0{return false}
            start=term.Targets[0]
        }
        return false
    }
    branches,returns:=0,0
    for _,block:=range f.Blocks[1:]{
        switch block.Term.Kind{case IRBranch:branches++;case IRReturn:returns++;case IRJump,IRUnreachable:default:return fail("unproved root terminator")}
    }
    if branches!=2||returns!=2||!follows(nt.Targets[1],nb)||!follows(et.Targets[0],eb)||!follows(et.Targets[1],next.block){
        return fail("different error early-return/normal loop/exhaustion control")
    }
    loadValues:=[]IRValueID{m.Inputs[0],d.Inputs[0],cb.Callee,cb.Inputs[0],pred.row.Inputs[0],er.Inputs[0]}
    if len(ops[IRLoad])!=len(loadValues){return fail("different complete actual root load inventory")}
    seenLoads:=map[IRValueID]bool{}
    for _,v:=range loadValues{if v==0||seenLoads[v]||uses[v]!=1{return fail("different exact original load-use identities")};seenLoads[v]=true}
    source:=func(node ast.Node)typedIRArchiveLocalIRSpan{
        span:=p.SpanNode(node);return typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End}
    }
    staticSig,e:=budget.typeText(c.boundSig);if e!=nil{return fail(e.Error())}
    dynamicSig,e:=budget.typeText(c.callbackSig);if e!=nil{return fail(e.Error())}
    elementType,e:=budget.typeText(slice.Elem());if e!=nil{return fail(e.Error())}
    if e:=budget.spendReceipt(64,staticSig,dynamicSig,elementType,c.root.row.ID,c.child.row.ID);e!=nil{return fail(e.Error())}
    return &typedIRArchiveLocalMethodClosureReport{Schema:"go2rust-archive-diagnostic-focused-two-method-ir/v1",
        StaticCall:typedIRArchiveLocalClosureCall{Source:source(c.method),Block:direct.block,Index:direct.index,Callee:d.Callee,
            Inputs:append([]IRValueID(nil),d.Inputs...),Result:result(direct),Target:child.Instance,TargetSymbol:child.Symbol,
            Receiver:m.Inputs[0],Signature:staticSig},
        DynamicCall:typedIRArchiveLocalClosureCall{Source:source(c.invoke),Block:callbackCall.block,Index:callbackCall.index,Callee:cb.Callee,
            Inputs:append([]IRValueID(nil),cb.Inputs...),Result:result(callbackCall),Formal:callback,Signature:dynamicSig,Dynamic:true},
        Range:typedIRArchiveLocalClosureRange{Source:source(c.rangeStmt),State:result(init),Descriptor:result(direct),InitBlock:init.block,
            NextBlock:next.block,ContinueBlock:nt.Targets[0],ExhaustedBlock:nt.Targets[1],Element:rn.Results[2],ElementSymbol:value,ElementType:elementType},
        Error:typedIRArchiveLocalClosureError{Symbol:errSym,Result:result(callbackCall),Predicate:result(pred),PredicateBlock:pred.block,
            ErrorTarget:et.Targets[0],ContinueTarget:et.Targets[1],ErrorReturnBlock:eb,ErrorReturnValue:er.Inputs[0],
            NilReturnBlock:nb,NilReturnValue:nr.Inputs[0]}},nil
}

// The checked singleton and two-method graphs have separate symbol ID
// spaces. Rejoin them bijectively; only compiler-created actual temporary
// Vars have ID-derived names. Never normalize a checked source object
// merely because its user-authored spelling resembles tmp_N.
type typedIRArchiveClosureSymbolRow struct{
    object types.Object
    goType types.Type
    name string
    kind IRSymbolKind
    global,external bool
    pkg IRPackageID
    span typedIRArchiveLocalIRSpan
}
type typedIRArchiveClosureConstantSite struct{block IRBlockID; index int}
// Capture the actual instruction's otherwise unserialized semantics. Child focus
// has no selected calls, method receivers, closures or select edges.
type typedIRArchiveClosureInstructionMetadata struct{
    index int
    spread,ellipsis bool
    compositeKeys [][]int
}
func typedIRArchiveClosureInstructionMetadataFor(op IRInstr)(typedIRArchiveClosureInstructionMetadata,error){
    if op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=0||op.DeclaringReceiver!=0||
        len(op.SelectCases)!=0||op.SelectDefault{return typedIRArchiveClosureInstructionMetadata{},fmt.Errorf("unproved exact child instruction control/call metadata")}
    item:=typedIRArchiveClosureInstructionMetadata{index:op.Index,spread:op.Spread,ellipsis:op.Ellipsis}
    if len(op.CompositeKeys)>8192{return item,fmt.Errorf("focused child composite metadata exceeds bound")}
    count:=0
    for _,positions:=range op.CompositeKeys{
        if len(positions)>8192-count{return item,fmt.Errorf("focused child composite metadata exceeds bound")}
        count+=len(positions)
        item.compositeKeys=append(item.compositeKeys,append([]int(nil),positions...))
    }
    return item,nil
}
func (m typedIRArchiveClosureInstructionMetadata) same(op IRInstr)bool{
    actual,e:=typedIRArchiveClosureInstructionMetadataFor(op)
    if e!=nil||m.index!=actual.index||m.spread!=actual.spread||m.ellipsis!=actual.ellipsis||len(m.compositeKeys)!=len(actual.compositeKeys){return false}
    for i,positions:=range m.compositeKeys{if !slices.Equal(positions,actual.compositeKeys[i]){return false}}
    return true
}
type typedIRArchiveClosureSymbolCustody struct{
    function,receiver IRSymbolID
    params,results,locals []IRSymbolID
    entry IRBlockID
    rows map[IRSymbolID]typedIRArchiveClosureSymbolRow
    constants map[typedIRArchiveClosureConstantSite]constant.Value
    instructionMetadata map[typedIRArchiveClosureConstantSite]typedIRArchiveClosureInstructionMetadata
}
func typedIRArchiveClosureConstantsSame(a,b constant.Value)bool{
    if a==nil||b==nil{return a==nil&&b==nil}
    if a.Kind()!=b.Kind(){return false}
    switch a.Kind(){
    case constant.Bool,constant.String,constant.Int,constant.Float,constant.Complex:
        return constant.Compare(a,token.EQL,b)
    default:return false
    }
}
func(c *typedIRArchiveClosureSymbolCustody) entryMatches(f *IRFunction)bool{
    return c!=nil&&f!=nil&&c.entry!=0&&f.Entry==c.entry&&int(f.Entry)<len(f.Blocks)&&f.Blocks[f.Entry].ID==f.Entry
}
type typedIRArchiveClosureSymbolRejoin struct{
    prior map[IRSymbolID]typedIRArchiveClosureSymbolRow
    forward map[IRSymbolID]IRSymbolID
    reverse map[IRSymbolID]IRSymbolID
}
func typedIRArchiveClosureRejoinSpan(f *IRFunction,s IRSpan)typedIRArchiveLocalIRSpan{
    if s.File==0{return typedIRArchiveLocalIRSpan{}}
    if s.File!=f.File{return typedIRArchiveLocalIRSpan{Known:true,Start:-1,End:-1}}
    return typedIRArchiveLocalIRSpan{Known:true,Start:s.Start,End:s.End}
}
func typedIRArchiveClosureSymbolRowFor(p *IRProgram,f *IRFunction,id IRSymbolID)(typedIRArchiveClosureSymbolRow,error){
    fail:=func(reason string)(typedIRArchiveClosureSymbolRow,error){return typedIRArchiveClosureSymbolRow{},fmt.Errorf("child actual symbol %d: %s",id,reason)}
    if p==nil||f==nil||id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return fail("different actual symbol identity")}
    symbol:=p.Symbols[id]
    if symbol.Type==0||int(symbol.Type)>=len(p.Types)||p.Types[symbol.Type].ID!=symbol.Type||p.Types[symbol.Type].Go==nil{
        return fail("different actual checked symbol type")
    }
    span:=typedIRArchiveClosureRejoinSpan(f,symbol.Span)
    if symbol.Object==nil{
        if symbol.Kind!=IRSymbolVar||symbol.Global||symbol.External||symbol.Package!=f.Package||
            symbol.Name!=fmt.Sprintf("tmp_%d",id)||!span.Known||span.Start<0||span.End<=span.Start{
            return fail("different canonical actual generated temporary")
        }
    }else if symbol.Object.Name()!=symbol.Name{return fail("different actual checked object name")}
    return typedIRArchiveClosureSymbolRow{object:symbol.Object,goType:p.Types[symbol.Type].Go,name:symbol.Name,kind:symbol.Kind,
        global:symbol.Global,external:symbol.External,pkg:symbol.Package,span:span},nil
}
// Retain only actual used singleton symbol identities, not the program,
// graph, emitter, or a serializable checker object. Both probes share the
// same checked source loader, so actual Go object identity is comparable.
func typedIRArchiveClosureCaptureSymbols(p *IRProgram,f *IRFunction)(*typedIRArchiveClosureSymbolCustody,error){
    if p==nil||f==nil{return nil,fmt.Errorf("missing actual singleton child symbol custody")}
    c:=&typedIRArchiveClosureSymbolCustody{function:f.Symbol,receiver:f.Receiver,
        params:append([]IRSymbolID(nil),f.Params...),results:append([]IRSymbolID(nil),f.Results...),
        locals:append([]IRSymbolID(nil),f.Locals...),entry:f.Entry,rows:map[IRSymbolID]typedIRArchiveClosureSymbolRow{},
        constants:map[typedIRArchiveClosureConstantSite]constant.Value{},
        instructionMetadata:map[typedIRArchiveClosureConstantSite]typedIRArchiveClosureInstructionMetadata{}}
    if !c.entryMatches(f){return nil,fmt.Errorf("different actual singleton child entry")}
    add:=func(id IRSymbolID)error{
        if id==0{return nil};if _,ok:=c.rows[id];ok{return nil}
        row,e:=typedIRArchiveClosureSymbolRowFor(p,f,id);if e!=nil{return e};c.rows[id]=row
        if len(c.rows)>8192{return fmt.Errorf("focused child actual symbol custody exceeds bound")};return nil
    }
    for _,id:=range []IRSymbolID{c.function,c.receiver}{if e:=add(id);e!=nil{return nil,e}}
    for _,group:=range [][]IRSymbolID{c.params,c.results,c.locals}{for _,id:=range group{if e:=add(id);e!=nil{return nil,e}}}
    for _,place:=range f.Places[1:]{if e:=add(place.Symbol);e!=nil{return nil,e}}
    metadataWork:=0
    for _,block:=range f.Blocks[1:]{
        for index,op:=range block.Instrs{
            if e:=add(op.Symbol);e!=nil{return nil,e}
            site:=typedIRArchiveClosureConstantSite{block.ID,index}
            meta,e:=typedIRArchiveClosureInstructionMetadataFor(op);if e!=nil{return nil,e}
            work:=1+len(meta.compositeKeys)
            for _,positions:=range meta.compositeKeys{work+=len(positions)}
            if work>32768-metadataWork{return nil,fmt.Errorf("focused child total instruction metadata exceeds bound")}
            metadataWork+=work;c.instructionMetadata[site]=meta
            if op.Constant!=nil{
                if !typedIRArchiveClosureConstantsSame(op.Constant,op.Constant){return nil,fmt.Errorf("unproved actual singleton constant kind")}
                c.constants[typedIRArchiveClosureConstantSite{block.ID,index}]=op.Constant
            }else if op.Op==IRConst{return nil,fmt.Errorf("missing actual singleton constant")}
        }
    }
    if c.rows[c.function].object==nil||c.rows[c.receiver].object==nil{return nil,fmt.Errorf("missing actual singleton child method/receiver objects")}
    return c,nil
}
func (j *typedIRArchiveClosureSymbolRejoin) match(p *IRProgram,f *IRFunction,oldID IRSymbolID,oldName string,
    newID IRSymbolID,source typedIRArchiveLocalIRSpan)error{
    fail:=func(reason string)error{return fmt.Errorf("child symbol correspondence (%d,%d): %s",oldID,newID,reason)}
    if oldID==0||newID==0{
        if oldID==0&&newID==0&&oldName==""{return nil}
        return fail("different absent symbol")
    }
    if j==nil||j.prior==nil{return fail("missing actual singleton child custody")}
    old,ok:=j.prior[oldID]
    if !ok||old.name!=oldName{return fail("different actual singleton symbol receipt")}
    current,e:=typedIRArchiveClosureSymbolRowFor(p,f,newID);if e!=nil{return e}
    if old.object!=current.object||!types.Identical(old.goType,current.goType)||old.kind!=current.kind||
        old.global!=current.global||old.external!=current.external||old.pkg!=current.pkg||old.span!=current.span{
        return fail("different actual checker object/type/storage/declaration")
    }
    if old.object==nil{
        if old.name!=fmt.Sprintf("tmp_%d",oldID)||current.name!=fmt.Sprintf("tmp_%d",newID)||
            !source.Known||old.span!=source{
            return fail("different canonical compiler temporary origin/name/span")
        }
    }else if old.name!=current.name||current.object.Name()!=oldName{
        return fail("different actual checked source object name")
    }
    if j.forward==nil{j.forward=map[IRSymbolID]IRSymbolID{};j.reverse=map[IRSymbolID]IRSymbolID{}}
    if before:=j.forward[oldID];before!=0&&before!=newID{return fail("old symbol rejoined to two actual objects")}
    if before:=j.reverse[newID];before!=0&&before!=oldID{return fail("distinct old symbols merged into one actual object")}
    j.forward[oldID]=newID;j.reverse[newID]=oldID
    return nil
}

// The child is independently locally proved first. Rejoin its actual physical
// body in the new two-method graph; per-frame SSA/place/block IDs, source
// spans, typed operations, and descriptor return remain exact. Instance-local
// symbol IDs may change in the new graph, so compare the actual checked
// symbol name/type/source and never claim an ID from the old private graph.
func typedIRArchiveClosureChildRejoin(p *IRProgram,f *IRFunction,proof *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)error{
    fail:=func(reason string)error{return fmt.Errorf("different actual verified child rejoin: %s",reason)}
    if p==nil||f==nil||proof==nil||proof.Status!="local_ir_checked"||proof.Declaration==nil||
        len(f.Values)!=len(proof.ValueRows)+1||len(f.Places)!=len(proof.PlaceRows)+1||
        len(proof.ReturnedReceiverDescriptors)!=1||proof.Receiver==nil||len(proof.FormalRows)!=1{
        return fail("receipt extent")
    }
    span:=func(s IRSpan)typedIRArchiveLocalIRSpan{return typedIRArchiveClosureRejoinSpan(f,s)}
    custody:=proof.closureSymbolCustody
    if custody==nil||!custody.entryMatches(f)||len(custody.params)!=len(f.Params)||len(custody.results)!=len(f.Results)||len(custody.locals)!=len(f.Locals){
        return fail("different private actual singleton symbol custody")
    }
    symbols:=&typedIRArchiveClosureSymbolRejoin{prior:custody.rows}
    rejoinExact:=func(oldID,newID IRSymbolID)error{
        row:=custody.rows[oldID];return symbols.match(p,f,oldID,row.name,newID,row.span)
    }
    if e:=rejoinExact(custody.function,f.Symbol);e!=nil{return e}
    if e:=rejoinExact(custody.receiver,f.Receiver);e!=nil{return e}
    if proof.Receiver.Symbol!=custody.receiver||proof.FormalRows[0].Symbol!=custody.params[0]{return fail("different prior actual receiver/formal receipt")}
    for _,group:=range [][2][]IRSymbolID{{custody.params,f.Params},{custody.results,f.Results},{custody.locals,f.Locals}}{
        for i,oldID:=range group[0]{if e:=rejoinExact(oldID,group[1][i]);e!=nil{return e}}
    }
    display:=func(id IRTypeID)(string,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return "",fail("type identity")}
        t:=p.Types[id]
        if t.Go!=nil{return budget.typeText(t.Go)}
        if t.Kind!=IRTypeRangeState{return "",fail("synthetic type")}
        components:=[]IRTypeID{t.RangeSource,t.RangeKey,t.RangeValue}
        names:=[]string{}
        for _,k:=range components{
            if k==0||int(k)>=len(p.Types)||p.Types[k].ID!=k||p.Types[k].Go==nil{return "",fail("range component")}
            name,e:=budget.typeText(p.Types[k].Go);if e!=nil{return "",e};names=append(names,name)
        }
        slice,ok:=p.Types[t.RangeSource].Go.Underlying().(*types.Slice)
        if !ok||!types.Identical(p.Types[t.RangeKey].Go,types.Typ[types.Int])||!types.Identical(p.Types[t.RangeValue].Go,slice.Elem()){
            return "",fail("verified slice range type")
        }
        return "range_state<"+names[0]+","+names[1]+","+names[2]+">",nil
    }
    for i,value:=range f.Values[1:]{
        row:=proof.ValueRows[i];typ,e:=display(value.Type);if e!=nil{return e}
        if row.ID!=value.ID||row.Type!=typ||row.Span!=span(value.Span){return fail("typed value/source")}
    }
    for i,place:=range f.Places[1:]{
        row:=proof.PlaceRows[i];typ,e:=display(place.Type);if e!=nil{return e}
        if place.Kind==IRPlaceSymbol{
            if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Global{return fail("global storage")}
        }else if place.Symbol!=0||row.Symbol!=0{return fail("unexpected symbol on nonsymbol child place")}
        if e:=symbols.match(p,f,row.Symbol,row.Name,place.Symbol,row.Span);e!=nil{return e}
        if p.Types[place.Type].Go==nil{return fail("synthetic place type")}
        array,ok:=types.Unalias(p.Types[place.Type].Go).Underlying().(*types.Array)
        if ok!=(row.ArrayLength!=nil)||ok&&array.Len()!=*row.ArrayLength||row.ID!=place.ID||
            row.Type!=typ||row.Kind!=typedIRArchiveLocalPlaceName(place.Kind)||
            row.Parent!=place.Parent||row.Base!=place.Base||row.Index!=place.Index||!slices.Equal(row.Field,place.Field)||
            row.Span!=span(place.Span){
            return fail(fmt.Sprintf("typed source place %d/receiver ancestry: kind=%t type=%t span=%t parent/base/index=%t field=%t",
                place.ID,row.Kind==typedIRArchiveLocalPlaceName(place.Kind),row.Type==typ,row.Span==span(place.Span),
                row.Parent==place.Parent&&row.Base==place.Base&&row.Index==place.Index,slices.Equal(row.Field,place.Field)))
        }
    }
    instruction,branch,jump,ret,constants:=0,0,0,0,0
    for _,block:=range f.Blocks[1:]{
        for index,op:=range block.Instrs{
            if instruction>=len(proof.InstructionRows)||op.Callee!=0||op.Closure!=0||op.Instance!=0{return fail("unexpected child call or instruction")}
            row:=proof.InstructionRows[instruction];instruction++
            site:=typedIRArchiveClosureConstantSite{block.ID,index}
            meta,knownMeta:=custody.instructionMetadata[site]
            if !knownMeta||!meta.same(op){return fail("different exact child instruction metadata")}
            oldConstant,known:=custody.constants[site]
            if known!=(op.Constant!=nil)||!typedIRArchiveClosureConstantsSame(oldConstant,op.Constant)||
                op.Op==IRConst&&!known{return fail("different actual exact child constant kind/value")}
            if known{constants++}
            typ:="";var e error
            if op.Type!=0{typ,e=display(op.Type);if e!=nil{return e}}
            if e:=symbols.match(p,f,row.Symbol,row.Name,op.Symbol,row.Span);e!=nil{return e}
            tok,scalar:="",""
            if op.Token!=token.ILLEGAL{tok=op.Token.String()}
            if op.Op==IRConst&&op.Constant!=nil{
                switch op.Constant.Kind(){
                case constant.Int:
                    if v,ok:=constant.Int64Val(op.Constant);ok{scalar=strconv.FormatInt(v,10)}else if v,ok:=constant.Uint64Val(op.Constant);ok{scalar=strconv.FormatUint(v,10)}
                case constant.Bool:scalar=strconv.FormatBool(constant.BoolVal(op.Constant))
                }
            }
            if row.Block!=block.ID||row.Index!=index||row.Op!=typedIRArchiveLocalOpName(op.Op)||row.Type!=typ||
                !slices.Equal(row.Inputs,op.Inputs)||!slices.Equal(row.Results,op.Results)||
                !slices.Equal(row.Places,op.Places)||row.BoundMask!=op.BoundMask||row.Token!=tok||row.ScalarConstant!=scalar||
                row.Instance!=0||!slices.Equal(row.FieldPath,op.FieldPath)||row.Span!=span(op.Span){
                return fail(fmt.Sprintf("typed operation/source/value/place at block %d instruction %d",block.ID,index))
            }
        }
        term:=block.Term
        switch term.Kind{
        case IRBranch:
            if branch>=len(proof.Branches){return fail("extra branch")}
            row:=proof.Branches[branch];branch++
            if row.Block!=block.ID||!slices.Equal(row.Inputs,term.Inputs)||!slices.Equal(row.Targets,term.Targets)||row.Span!=span(term.Span){return fail("branch")}
        case IRJump:
            if jump>=len(proof.Jumps)||len(term.Targets)!=1{return fail("extra jump")}
            row:=proof.Jumps[jump];jump++
            if row.Block!=block.ID||row.Target!=term.Targets[0]||row.Span!=span(term.Span){return fail("jump")}
        case IRReturn:
            if ret>=len(proof.Returns){return fail("extra return")}
            row:=proof.Returns[ret];ret++
            if row.Block!=block.ID||row.UseResultSlots!=term.UseResultSlots||!slices.Equal(row.Inputs,term.Inputs)||
                row.Span!=span(term.Span){return fail("return")}
        case IRUnreachable:
        default:return fail("unknown child terminator")
        }
    }
    if instruction!=len(proof.InstructionRows)||branch!=len(proof.Branches)||jump!=len(proof.Jumps)||ret!=len(proof.Returns){
        return fail("incomplete physical child instruction/terminator census")
    }
    if len(symbols.forward)!=len(custody.rows)||len(symbols.reverse)!=len(custody.rows)||constants!=len(custody.constants)||instruction!=len(custody.instructionMetadata){
        return fail("incomplete exact actual singleton symbol/constant rejoin")
    }
    alias:=proof.ReturnedReceiverDescriptors[0]
    if alias.Field==0||int(alias.Field)>=len(f.Places)||alias.Index==0||int(alias.Index)>=len(f.Places)||
        alias.RootField==0||int(alias.RootField)>=len(f.Places)||alias.Descriptor==0||int(alias.Descriptor)>=len(f.Values)||
        alias.ReturnBlock==0||int(alias.ReturnBlock)>=len(f.Blocks)||f.Places[alias.Field].Kind!=IRPlaceField||
        f.Places[alias.Field].Parent!=alias.Index||f.Places[alias.Index].Kind!=IRPlaceIndex||
        f.Places[alias.RootField].Kind!=IRPlaceField||span(f.Places[alias.Field].Span)!=alias.Source||
        f.Blocks[alias.ReturnBlock].Term.Kind!=IRReturn||!slices.Equal(f.Blocks[alias.ReturnBlock].Term.Inputs,[]IRValueID{alias.Descriptor}){
        return fail("exact receiver descriptor return")
    }
    return nil
}
