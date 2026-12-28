package compiler

// A disposable selected lexical leaf literal IR observation. The genuine
// enclosing declaration and ancestor literals are lexical context only;
// only the original selected FuncLit receives an ordinary closure shell
// and common IR body. No parent call graph, startup, provider or renderer.
import(
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)
type typedIRSelectedLiteralAncestorRow struct{
    Literal int `json:"literal"`
    Closure IRClosureID `json:"closure"`
    Parent IRClosureID `json:"parent"`
    Source typedIRArchiveLexicalSpan `json:"source"`
    Signature string `json:"signature"`
    CaptureCount int `json:"capture_count"`
    Selected bool `json:"selected"`
}
type typedIRSelectedLiteralCaptureSlot struct{
    Variable int `json:"variable"`
    OwnerLiteral int `json:"owner_literal"`
    Name string `json:"name"`
    Type string `json:"go_type"`
    Definition typedIRArchiveLexicalSpan `json:"definition"`
    Slot IRSymbolID `json:"symbol"`
    SharedCell bool `json:"shared_cell"`
    CallerOwnedEnvironment bool `json:"caller_owned_environment"`
}
type typedIRSelectedLiteralFrameReceipt struct{
    RootInstance IRInstanceID `json:"root_instance"`
    SelectedClosure IRClosureID `json:"selected_closure"`
    Symbol IRSymbolID `json:"selected_symbol"`
    Ancestors []typedIRSelectedLiteralAncestorRow `json:"lexical_context_chain"`
    Captures []typedIRSelectedLiteralCaptureSlot `json:"ordered_capture_slots"`
    FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
    ResultRows []typedIRSelectedLiteralResultRow `json:"result_rows,omitempty"`
    AncestorBodiesLowered int `json:"ancestor_bodies_lowered"`
    AncestorCallGraphExpanded bool `json:"ancestor_call_graph_expanded"`
    StorageMaterialized bool `json:"storage_materialized"`
}
type typedIRSelectedLiteralBlockRow struct{
    Block IRBlockID `json:"block"`
    Term string `json:"terminator"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRSelectedLiteralInstructionRow struct{
    typedIRArchiveLocalIRInstruction
    CompositeKeys [][]int `json:"composite_keys,omitempty"`
    OperationIndex int `json:"operation_index,omitempty"`
    Ellipsis bool `json:"ellipsis,omitempty"`
}
type typedIRSelectedLiteralIRReport struct{
    Schema string `json:"schema"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Root string `json:"root"`
    SelectedLiteral int `json:"selected_literal"`
    Frame *typedIRSelectedLiteralFrameReceipt `json:"frame,omitempty"`
    Entry IRBlockID `json:"entry,omitempty"`
    TypeRows int `json:"type_rows,omitempty"`
    Blocks int `json:"blocks,omitempty"`
    Values int `json:"values,omitempty"`
    Places int `json:"places,omitempty"`
    Instructions int `json:"instructions,omitempty"`
    Operations map[string]int `json:"operations,omitempty"`
    Calls []typedIRArchiveRootCutIRCallRow `json:"calls,omitempty"`
    MapLookups []typedIRSelectedLiteralMapRow `json:"map_lookups,omitempty"`
    ExplicitReturns []typedIRSelectedLiteralReturnRow `json:"explicit_returns,omitempty"`
    ValueRows []typedIRArchiveLocalIRValue `json:"value_rows,omitempty"`
    PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows,omitempty"`
    InstructionRows []typedIRSelectedLiteralInstructionRow `json:"instruction_rows,omitempty"`
    BlockRows []typedIRSelectedLiteralBlockRow `json:"block_rows,omitempty"`
    StartupExpanded bool `json:"startup_expanded"`
    ProviderAuthority bool `json:"provider_authority"`
    EmissionAuthority bool `json:"emission_authority"`
    RuntimeAuthority bool `json:"runtime_authority"`
    Fragment *typedIRSelectedLiteralFragmentReceipt `json:"fragment,omitempty"`
}
func typedIRArchiveSelectedLiteralLocalIR(l *typedIRLoader,root *typedIRArchiveFocusDecl,lit *ast.FuncLit,focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget,contexts ...*typedIRSelectedLiteralFragmentContext)(out *typedIRSelectedLiteralIRReport){
    out=&typedIRSelectedLiteralIRReport{Schema:"go2rust-archive-selected-literal-local-ir/v1",Status:"refused"}
    if root!=nil{out.Root=root.row.ID}
    var sealedFrame *typedIRSelectedLiteralFrameReceipt
    fail:=func(reason string)*typedIRSelectedLiteralIRReport{return &typedIRSelectedLiteralIRReport{Schema:out.Schema,Status:"refused",Root:out.Root,SelectedLiteral:out.SelectedLiteral,Failure:reason,Frame:sealedFrame}}
    if len(contexts)>1{return fail("multiple selected lexical fragment contexts")}
    stage:="selected literal source"
    defer func(){if x:=recover();x!=nil{if e,ok:=x.(irLowerFailure);ok{out=fail(stage+": "+e.Error())}else{out=fail(stage+": independent selected literal diagnostic interrupted")}}}()
    if l==nil||l.c==nil||l.c.fs==nil||l.sizes==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.origin==nil||root.decl==nil||root.decl.Body==nil||lit==nil||lit.Body==nil||focus==nil||budget==nil||
        !focus.CompleteSelectedLiteralCutCensus||focus.SelectedLiteral==nil||!focus.SelectedLiteral.Complete||focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||
        root.row.Generic||root.row.Status!="source_checked_unprobed"||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin{return fail("different exact complete selected lexical source")}
    source:=focus.SelectedLiteral;out.SelectedLiteral=source.Selected
    if source.Root!=root.row.ID||source.RootDeclarationSHA!=root.row.DeclarationSHA256||source.GoSHA!=root.fileSHA||source.GoFile!=root.raw.logical||
        source.Selected<=0||source.Selected>len(source.Literals)||len(source.SelectedPath)==0||source.SelectedPath[len(source.SelectedPath)-1]!=source.Selected||source.StorageAuthority||source.EmissionAuthority{return fail("different checked selected capture source receipt")}
    selected:=source.Literals[source.Selected-1]
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw)||selected.Source.Start<root.row.Start||selected.Source.End>root.row.End||selected.Source.End<=selected.Source.Start||lit.Pos()!=tf.Pos(selected.Source.Start)||lit.End()!=tf.Pos(selected.Source.End)||selected.Source.End-selected.Source.Start>64<<10{return fail("different bounded selected source extent")}
    actualSig,ok:=root.owner.Info.TypeOf(lit).(*types.Signature)
    if !ok||actualSig==nil||actualSig.Recv()!=nil||actualSig.Results().Len()>2||actualSig.Variadic(){return fail("selected leaf frame requires bounded nonvariadic signature")}
    for j:=0;j<actualSig.Results().Len();j++{if actualSig.Results().At(j).Name()!=""{return fail("selected leaf named result slots are unproved")}}
    // Initial frame route admits one actual leaf literal only. Descendant
    // source closures or range-produced callback frames need separate scope.
    for _,row:=range source.Literals{if row.Parent==source.Selected{return fail("selected local closure frame has nested literals")}}
    rootSig,ok:=root.origin.Type().(*types.Signature)
    if !ok||typedIRParamLen(rootSig.TypeParams())!=0||typedIRParamLen(rootSig.RecvTypeParams())!=0{return fail("selected lexical context must be actual nongeneric declaration")}
    charge:=func(node ast.Node,passes,cap int)error{
        n:=0;overflow:=false
        ast.Inspect(node,func(x ast.Node)bool{
            if x==nil||overflow{return false}
            n++
            if n>cap||n>(typedIRArchiveFocusMaxNodes-focus.VisitedNodes)/(passes+1){overflow=true;return false}
            return true
        })
        if overflow{return fmt.Errorf("selected literal checked source/frame work exceeds bound")}
        focus.VisitedNodes+=n*(passes+1);return nil
    }
    if e:=charge(root.decl,3,typedIRArchiveFocusMaxNodes);e!=nil{return fail(e.Error())}
    if e:=charge(lit.Body,1,4096);e!=nil{return fail(e.Error())}
    // The original root is registered solely for checked lexical object
    // identity, substitutions and actual closure-parent chain. Only the
    // selected literal will be scanned for runtime callable references.
    q:=&typedIRInstanceGraph{context:types.NewContext(),order:[]*Package{root.owner},packages:map[*types.Package]*Package{root.owner.Type:root.owner},
        decls:map[*types.Func]typedIRDeclaration{root.origin:{root.owner,root.decl}},
        byOrigin:map[*types.Func][]IRInstanceID{},initOwners:map[*types.Package]IRInstanceID{},refs:map[IRInstanceID]map[ast.Expr]typedIRCallableRef{},
        closureIDs:map[IRInstanceID]map[*ast.FuncLit]IRClosureID{},rangeIDs:map[IRInstanceID]map[*ast.RangeStmt]IRClosureID{},
        owners:map[*types.Var]typedIRVariableOwner{},templateLocalOwners:map[*types.TypeName]*ast.FuncDecl{},interfaceMethodOrigins:map[*types.Func]*types.Func{},
        lexicalParent:map[ast.Node]ast.Node{},captured:map[IRInstanceID]map[*types.Var]bool{}}
    stage="checked lexical context"
    if e:=q.collectTemplateLocalTypes(root.owner,root.decl,root.origin);e!=nil{return fail(e.Error())}
    if e:=q.collectLexicalOwnersIn(root.owner,root.decl);e!=nil{return fail(e.Error())}
    iid,e:=q.intern(root.origin,nil);if e!=nil{return fail(e.Error())}
    inst:=q.Instance(iid)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||inst.Package!=root.owner||len(q.instances)!=1||len(q.initOwners)!=0{return fail("different checked lexical root instance")}
    // A function-range body and assignment targets run in the actual
    // synthetic yield frame. This selected literal route has only
    // genuine source FuncLit parents; do not omit a synthetic ancestor.
    if e=charge(root.decl,1,typedIRArchiveFocusMaxNodes);e!=nil{return fail(e.Error())}
    rangeFailure:=""
    ast.Inspect(root.decl,func(n ast.Node)bool{
        if n==nil||rangeFailure!=""{return false}
        r,ok:=n.(*ast.RangeStmt);if !ok||!typedIRRangeOwnsNode(r,lit){return true}
        _,callable,err:=typedIRRangeYield(inst,r)
        if err!=nil{rangeFailure="selected literal function-range ancestry: "+err.Error();return false}
        if callable{rangeFailure="selected literal is inside unmodeled function-range yield callback";return false}
        return true
    })
    if rangeFailure!=""{return fail(rangeFailure)}
    chain:=[]*ast.FuncLit{}
    var owner ast.Node=lit
    for owner!=root.decl{
        x,ok:=owner.(*ast.FuncLit);if !ok||len(chain)>=128{return fail("different actual lexical parent chain")}
        chain=append(chain,x);owner=q.lexicalParent[owner]
    }
    if len(chain)!=len(source.SelectedPath){return fail("different original selected literal ancestry")}
    frame:=&typedIRSelectedLiteralFrameReceipt{RootInstance:iid,Ancestors:[]typedIRSelectedLiteralAncestorRow{},Captures:[]typedIRSelectedLiteralCaptureSlot{},FormalRows:[]typedIRArchiveLocalIRFormal{}}
    literalIDs:=map[ast.Node]int{root.decl:0}
    var parent IRClosureID
    for j:=len(chain)-1;j>=0;j--{
        x:=chain[j];sid:=source.SelectedPath[len(chain)-1-j]
        if sid<=0||sid>len(source.Literals){return fail("invalid source lexical chain ID")}
        row:=source.Literals[sid-1]
        pid,known:=literalIDs[q.lexicalParent[x]]
        if !known||pid!=row.Parent||row.Source.Start<root.row.Start||row.Source.End>root.row.End||row.Source.End<=row.Source.Start||x.Pos()!=tf.Pos(row.Source.Start)||x.End()!=tf.Pos(row.Source.End){return fail("different original physical ancestor literal")}
        if e=budget.spendHash(row.Source.End-row.Source.Start);e!=nil{return fail(e.Error())}
        if externalSHA(root.raw.raw[row.Source.Start:row.Source.End])!=row.Source.SHA{return fail("different exact ancestor literal source digest")}
        literalIDs[x]=sid
        // Ordinary addClosure observes lexical capture identities only;
        // no ancestor body is scanned for reachable callables or lowered.
        if e=charge(x.Body,1,typedIRArchiveFocusMaxNodes);e!=nil{return fail(e.Error())}
        ref,e:=q.addClosure(inst,x,parent);if e!=nil{return fail(e.Error())}
        c:=q.Closure(ref.Closure)
        if c==nil||c.Literal!=x||c.Range!=nil||c.Instance!=iid||c.Parent!=parent||c.Package!=root.owner||len(c.Captures)>8192{return fail("different actual checked ancestor closure identity")}
        signature,e:=budget.typeText(c.Signature);if e!=nil{return fail(e.Error())}
        if signature!=row.Signature{return fail("different actual ancestor literal checked signature")}
        if e=budget.spendReceipt(0,signature,row.Source.SHA);e!=nil{return fail(e.Error())}
        frame.Ancestors=append(frame.Ancestors,typedIRSelectedLiteralAncestorRow{sid,c.ID,parent,row.Source,signature,len(c.Captures),x==lit})
        parent=c.ID
    }
    c:=q.Closure(parent)
    if c==nil||c.Literal!=lit||len(q.closures)!=len(chain)||len(q.instances)!=1||len(q.refs[iid])!=0||q.expanded!=0{return fail("different selected lexical closure without parent call expansion")}
    frame.SelectedClosure=c.ID
    // All ordinary runtime capture descriptors must rejoin the complete
    // actual selected leaf source capture identities, including distinct
    // same-name variable objects. More general loop/synthetic/unevaluated
    // operand cases remain a separate proof.
    if len(c.Captures)!=len(source.Captures){return fail("different selected lexical source/runtime capture identity census")}
    capturedIDs:=map[int]bool{}
    typesToCheck:=[]types.Type{c.Signature}
    for _,v:=range c.Captures{
        if v.Var==nil||v.Owner==nil||v.Declaration==nil||!v.SharedCell||v.Iteration!=typedIRCaptureOrdinary||!types.Identical(v.Type,v.Var.Type())||q.owners[v.Var].owner!=v.Owner||
            q.owners[v.Var].decl!=v.Declaration||q.captureFrame(iid,v)!=v.Owner||!q.CapturedCell(iid,v.Var){return fail("different actual ordinary lexical captured-cell ownership")}
        id,owned:=literalIDs[v.Owner]
        if !owned||id==source.Selected{return fail("different actual capture ancestor identity")}
        start,end:=tf.Offset(v.Declaration.Pos()),tf.Offset(v.Declaration.End())
        if start<root.row.Start||end>root.row.End||start>=end||l.c.fs.File(v.Declaration.Pos())!=tf||l.c.fs.File(v.Declaration.End())!=tf{return fail("different actual capture definition extent")}
        if e=budget.spendHash(end-start);e!=nil{return fail(e.Error())}
        display,e:=budget.typeText(v.Type);if e!=nil{return fail(e.Error())}
        if !v.Var.Pos().IsValid()||l.c.fs.File(v.Var.Pos())!=tf{return fail("different actual capture object source position")}
        digest:=externalSHA(root.raw.raw[start:end])
        found:=0;var checked typedIRArchiveLexicalVariable
        for _,r:=range source.Captures{if r.Owner==id&&r.Name==v.Var.Name()&&r.Type==display&&r.Definition.Start==start&&r.Definition.End==end&&r.Definition.SHA==digest&&r.ObjectStart==tf.Offset(v.Var.Pos()){found++;checked=r}}
        if found!=1||capturedIDs[checked.ID]{return fail("different actual checked source capture object identity")}
        direct:=0
        for _,d:=range source.Demands{if d.Variable==checked.ID&&d.Literal==source.Selected&&d.Direct&&!d.Transitive{direct++}}
        if direct!=1{return fail("different actual selected leaf direct capture demand")}
        capturedIDs[checked.ID]=true
        if e=budget.spendReceipt(0,display,checked.Name,checked.Definition.SHA);e!=nil{return fail(e.Error())}
        frame.Captures=append(frame.Captures,typedIRSelectedLiteralCaptureSlot{Variable:checked.ID,OwnerLiteral:id,Name:checked.Name,Type:display,Definition:checked.Definition,SharedCell:true,CallerOwnedEnvironment:true})
        typesToCheck=append(typesToCheck,v.Type)
    }
    // Only actual checked source direct receiverless calls become explicit
    // unexpanded cut signatures. No package global storage or dynamic call.
    wanted:=map[IRSpan]*typedIRArchiveFocusDecl{}
    wantedSites:=map[IRSpan]typedIRArchiveDiagnosticSourceCall{}
    wantedOrigins:=map[*types.Func]bool{}
    for _,row:=range focus.Sites{
        site:=row.Site
        if site.Invocation!="call"||site.ClosureDepth!=selected.Depth{return fail("selected literal has unsupported callable ancestry")}
        switch site.Kind{
        case "builtin","conversion":if site.Target!=""{return fail("different selected builtin/conversion cut")}
        case "direct_function":
            target:=cutRefs[site.Target]
            if row.Boundary!="nested_closure"||target==nil||target.origin==nil||target.origin==root.origin||target.owner==nil||target.origin.Origin()!=target.origin||target.row.Generic{return fail("different checked selected direct callable cut")}
            sig,ok:=target.origin.Type().(*types.Signature)
            if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail("unproved selected closure direct cut signature")}
            key:=IRSpan{File:1,Start:site.Start,End:site.End}
            if key.Start<selected.Source.Start||key.End>selected.Source.End||key.End<=key.Start||wanted[key]!=nil{return fail("different selected direct cut span")}
            wanted[key]=target;wantedSites[key]=site;wantedOrigins[target.origin]=true;typesToCheck=append(typesToCheck,sig)
        default:return fail("selected literal has unproved callable kind "+site.Kind)
        }
    }
    if len(wantedOrigins)!=len(cutRefs)||len(wanted)>128{return fail("different complete selected direct cut roster")}
    failure:=""
    info:=root.owner.Info
    ast.Inspect(lit.Body,func(n ast.Node)bool{
        if failure!=""||n==nil{return false}
        if x,ok:=n.(ast.Expr);ok{if tv,known:=info.Types[x];known&&tv.Type!=nil{typesToCheck=append(typesToCheck,tv.Type)}}
        if x,ok:=n.(*ast.Ident);ok{
            if v,ok:=info.Uses[x].(*types.Var);ok&&!v.IsField()&&(v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope()){failure="unproved selected literal nonlocal variable storage";return false}
        }
        return true
    })
    if failure!=""{return fail(failure)}
    if e=typedIRArchiveRootCutTypeExtent(typesToCheck);e!=nil{return fail(e.Error())}
    // Actual selected-only callable graph. Ancestor descriptors remain
    // lexical context; no q.expand of the original enclosing declaration.
    stage="selected closure checked callable graph"
    if e=q.scan(inst,lit.Body,c.ID);e!=nil{return fail(stage+": "+e.Error())}
    if len(q.closures)!=len(chain)||q.expanded!=0||len(q.initOwners)!=0||len(q.instances)!=1+len(wantedOrigins){return fail("different selected closure-only callable graph")}
    for _,v:=range q.Instances(){if v==inst{continue};if !v.External||v.Decl!=nil||v.Origin==nil||!wantedOrigins[v.Origin]||len(v.Args)!=0{return fail("different selected checked external cut shell")}}
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different selected lexical checker target width")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),Symbols:make([]IRSymbol,1),
        IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},
        fileIDs:map[*ast.File]IRFileID{root.file:1},symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,Files:[]IRFileID{1}}
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:root.raw.logical,Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(root.raw.raw),AST:root.file})
    b,e:=newTypedIRInstanceBindings(p,q);if e!=nil{return fail(e.Error())}
    symbol,e:=b.ClosureSymbol(c.ID);if e!=nil{return fail(e.Error())}
    f,e:=b.closureShell(c,symbol);if e!=nil{return fail(e.Error())}
    if f.Decl!=nil||f.Body!=lit.Body||f.Closure!=c.ID||f.Instance!=iid||f.Receiver!=0||f.InitOwner||len(f.Results)!=actualSig.Results().Len()||len(f.Params)!=actualSig.Params().Len()||len(f.CapturedCells)!=0||len(f.Captures)!=len(frame.Captures)||p.Entry!=0||len(p.InitPackages)!=0{return fail("different exact selected leaf closure shell")}
    frame.Symbol=symbol
    for j,id:=range f.Captures{
        want,e:=b.LocalSymbol(iid,c.Captures[j].Var);if e!=nil{return fail(e.Error())}
        if id!=want||id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object!=c.Captures[j].Var||p.Symbols[id].Global||p.Symbols[id].External||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||!types.Identical(p.Types[p.Symbols[id].Type].Go,c.Captures[j].Type){return fail("different canonical selected capture symbol")}
        frame.Captures[j].Slot=id
    }
    type sourceFormal struct{ident *ast.Ident;typ ast.Expr}
    sourceFormals:=[]sourceFormal{}
    if lit.Type==nil||lit.Type.Params==nil{return fail("missing actual selected source parameter list")}
    for _,field:=range lit.Type.Params.List{
        if field==nil||field.Type==nil{return fail("different exact selected source parameter field")}
        if len(field.Names)==0{sourceFormals=append(sourceFormals,sourceFormal{typ:field.Type})
        }else{for _,ident:=range field.Names{sourceFormals=append(sourceFormals,sourceFormal{ident,field.Type})}}
    }
    if len(sourceFormals)!=len(f.Params){return fail("different actual selected source formal census")}
    for j,id:=range f.Params{
        if id==0||int(id)>=len(p.Symbols){return fail("different exact selected formal symbol")}
        row:=p.Symbols[id];want:=actualSig.Params().At(j)
        if row.Object!=want||row.Global||row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(p.Types[row.Type].Go,want.Type())||
            !types.Identical(want.Type(),c.Signature.Params().At(j).Type()){return fail("different actual selected formal")}
        source:=sourceFormals[j]
        var extent IRSpan
        if source.ident!=nil{
            if root.owner.Info.Defs[source.ident]!=want||source.ident.Name!=want.Name()||row.Span!=p.SpanNode(source.ident){return fail("different exact named selected formal source")}
            extent=row.Span
        }else{
            // An unnamed checked parameter has an ordinary binding
            // object but no positive-width identifier. Use the actual
            // checked AST type extent, not a fabricated identifier.
            if want.Name()!=""||row.Name!=""||!types.Identical(root.owner.Info.TypeOf(source.typ),want.Type()){return fail("different exact unnamed selected formal source")}
            extent=p.SpanNode(source.typ)
        }
        if extent.File!=1||extent.Start<selected.Source.Start||extent.End>selected.Source.End||extent.End<=extent.Start{return fail("different bounded actual selected formal source extent")}
        display,e:=budget.typeText(want.Type());if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,display,row.Name);e!=nil{return fail(e.Error())}
        frame.FormalRows=append(frame.FormalRows,typedIRArchiveLocalIRFormal{Index:j,Symbol:id,Name:row.Name,Type:display,Span:typedIRArchiveLocalIRSpan{Known:true,Start:extent.Start,End:extent.End}})
    }
    resultTypes,e:=typedIRSelectedLiteralResultSource(p,b,f,root,lit,actualSig,budget);if e!=nil{return fail(e.Error())}
    frame.ResultRows=resultTypes
    sealedFrame=frame
    // Only this genuine leaf closure has an IR body. No ancestor shell is
    // registered in p.Functions. The frame receipt remains source/abstract
    // slot evidence even if ordinary local lowering refuses.
    p.Functions=[]*IRFunction{f};p.funcBySymbol[symbol]=f
    stage="selected closure ordinary typed IR"
    if e=lowerIRFunction(p,b,f);e!=nil{return fail(stage+": "+e.Error())}
    if e=verifyTypedIR(p);e!=nil{return fail(stage+" verify: "+e.Error())}
    if len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Types)>4097||len(p.Symbols)>8193||len(q.closures)!=len(chain)||typedIRFocusedLocalExtent(f)!=nil{return fail("different bounded verified isolated lexical frame")}
    result,e:=typedIRArchiveSelectedLiteralReportIR(p,b,f,root,selected,wanted,wantedSites,budget,out,frame);if e!=nil{return fail(e.Error())}
    if len(contexts)==1{
        if actualSig.Results().Len()!=0{
            result.Fragment=&typedIRSelectedLiteralFragmentReceipt{Schema:"go2rust-selected-literal-fragment/v1",Status:"refused",Failure:"selected nonvoid leaf fragment emission is unproved",Root:result.Root,SelectedLiteral:result.SelectedLiteral}
        }else{result.Fragment=typedIRObserveSelectedLiteralFragment(contexts[0],l,p,b,f,root,lit,selected,wanted,wantedSites,budget,result)}
    }
    return result
}

func typedIRArchiveSelectedLiteralReportIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,selected typedIRArchiveLiteralSource,
    wanted map[IRSpan]*typedIRArchiveFocusDecl,wantedSites map[IRSpan]typedIRArchiveDiagnosticSourceCall,budget *typedIRArchiveFocusBudget,
    out *typedIRSelectedLiteralIRReport,frame *typedIRSelectedLiteralFrameReceipt)(*typedIRSelectedLiteralIRReport,error){
    fail:=func(reason string)(*typedIRSelectedLiteralIRReport,error){return nil,fmt.Errorf("selected literal verified ordinary IR: %s",reason)}
    if p==nil||b==nil||b.Graph==nil||f==nil||root==nil||budget==nil||out==nil||frame==nil||f.Closure!=frame.SelectedClosure||f.Symbol!=frame.Symbol||f.Instance!=frame.RootInstance{
        return fail("different exact local lexical frame")
    }
    checkedDisplay:=func(id IRTypeID,optional bool)(string,error){
        if id==0&&optional{return "none",nil}
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Go==nil{return "",fmt.Errorf("different checked selected IR type")}
        return budget.typeText(p.Types[id].Go)
    }
    display:=func(id IRTypeID)(string,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return "",fmt.Errorf("different checked selected IR type")}
        row:=p.Types[id]
        if row.Go!=nil{return checkedDisplay(id,false)}
        if row.Kind!=IRTypeRangeState{return "",fmt.Errorf("different checked selected IR type")}
        // A verified ordinary iterator state has no Go alias. Retain
        // its actual checked source/key/value type metadata only.
        source,e:=checkedDisplay(row.RangeSource,false);if e!=nil{return "",e}
        key,e:=checkedDisplay(row.RangeKey,true);if e!=nil{return "",e}
        value,e:=checkedDisplay(row.RangeValue,true);if e!=nil{return "",e}
        return "range-state(source="+source+";key="+key+";value="+value+")",nil
    }
    span:=func(x IRSpan)(typedIRArchiveLocalIRSpan,error){
        if x.File==0{return typedIRArchiveLocalIRSpan{},nil}
        if x.File!=f.File||x.Start<selected.Source.Start||x.End<x.Start||x.End>selected.Source.End{return typedIRArchiveLocalIRSpan{},fmt.Errorf("different selected literal physical source span")}
        return typedIRArchiveLocalIRSpan{Known:true,Start:x.Start,End:x.End},nil
    }
    seenCalls:=map[IRSpan]bool{}
    capturePlaces:=map[IRSymbolID]bool{}
    captureSlots:=map[IRSymbolID]bool{}
    for _,v:=range frame.Captures{if v.Slot==0||captureSlots[v.Slot]{return fail("different unique lexical capture slot roster")};captureSlots[v.Slot]=true}
    captureUsed:=func(i IRPlaceID)error{
        for depth:=0;i!=0;depth++{
            if depth>=len(f.Places)||int(i)>=len(f.Places){return fmt.Errorf("different physical captured place ancestry")}
            pl:=f.Places[i]
            if pl.Kind==IRPlaceSymbol&&captureSlots[pl.Symbol]{capturePlaces[pl.Symbol]=true}
            i=pl.Parent
        }
        return nil
    }
    mapRows,mapErr:=typedIRSelectedLiteralMapProof(p,b,f,root,budget);if mapErr!=nil{return fail(mapErr.Error())}
    returns,returnErr:=typedIRSelectedLiteralReturnProof(p,b,f,root,frame,budget);if returnErr!=nil{return fail(returnErr.Error())}
    result:=&typedIRSelectedLiteralIRReport{Schema:out.Schema,Status:"selected_literal_local_ir_checked",Root:out.Root,SelectedLiteral:out.SelectedLiteral,Frame:frame,
        Entry:f.Entry,TypeRows:len(p.Types)-1,Blocks:len(f.Blocks)-1,Values:len(f.Values)-1,Places:len(f.Places)-1,Operations:map[string]int{},
        Calls:[]typedIRArchiveRootCutIRCallRow{},MapLookups:mapRows,ExplicitReturns:returns,ValueRows:[]typedIRArchiveLocalIRValue{},PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRSelectedLiteralInstructionRow{},BlockRows:[]typedIRSelectedLiteralBlockRow{}}
    for _,v:=range f.Values[1:]{
        typ,e:=display(v.Type);if e!=nil{return fail(e.Error())}
        source,e:=span(v.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,typ);e!=nil{return fail(e.Error())}
        result.ValueRows=append(result.ValueRows,typedIRArchiveLocalIRValue{ID:v.ID,Type:typ,Span:source})
    }
    for _,pl:=range f.Places[1:]{
        typ,e:=display(pl.Type);if e!=nil{return fail(e.Error())}
        source,e:=span(pl.Span);if e!=nil{return fail(e.Error())}
        name:=""
        if pl.Symbol!=0{
            row:=p.Symbols[pl.Symbol]
            if row.Global||row.External{return fail("unproved selected closure global storage")}
            name=row.Name
        }
        kind:=typedIRArchiveLocalPlaceName(pl.Kind)
        if e=budget.spendReceipt(len(pl.Field),kind,typ,name);e!=nil{return fail(e.Error())}
        result.PlaceRows=append(result.PlaceRows,typedIRArchiveLocalIRPlace{ID:pl.ID,Kind:kind,Type:typ,Symbol:pl.Symbol,Name:name,
            Parent:pl.Parent,Base:pl.Base,Index:pl.Index,Field:append([]int(nil),pl.Field...),Span:source})
    }
    for _,block:=range f.Blocks[1:]{
        for i,op:=range block.Instrs{
            // Initial leaf frame scope retains ordinary nonconcurrent
            // scalar/record/slice/local operations and explicit direct
            // typed source cuts only. It does not confer implementation
            // or storage authority on those operations.
            switch op.Op{
            case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,IRCall,IRTuple,IRExtract,IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,IRMake,IRNew,IRIsNil,IRComposite,IRRangeInit,IRRangeNext,IRMapLookup:
            default:return fail("unproved selected leaf IR operation "+typedIRArchiveLocalOpName(op.Op))
            }
            if op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||len(op.SelectCases)!=0||op.SelectDefault{return fail("unproved selected leaf IR callable/worker operation metadata")}
            for _,pl:=range op.Places{if e:=captureUsed(pl);e!=nil{return fail(e.Error())}}
            if op.Op==IRCall{
                cut,ok:=wanted[op.Span]
                if !ok||seenCalls[op.Span]||cut==nil||op.Instance==0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0{return fail("different exact selected direct cut instruction")}
                target:=b.Graph.Instance(op.Instance);sym:=p.Symbols[op.Symbol]
                if target==nil||!target.External||target.Decl!=nil||target.Origin!=cut.origin||sym.Object!=cut.origin||p.Function(op.Symbol)!=nil||sym.External!=(p.packageIDs[cut.origin.Pkg()]==0){
                    return fail("different selected explicit unexpanded callable symbol")
                }
                sig,ok:=cut.origin.Type().(*types.Signature)
                if !ok||sig.Recv()!=nil||sig.Params().Len()!=len(op.Inputs)||sig.Results().Len()!=len(op.Results)||sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,sig){return fail("different selected actual cut callable ABI")}
                for j,v:=range op.Inputs{if v==0||int(v)>=len(f.Values)||!types.Identical(p.Types[f.Values[v].Type].Go,sig.Params().At(j).Type()){return fail("different selected direct cut input SSA type")}}
                for j,v:=range op.Results{if v==0||int(v)>=len(f.Values)||!types.Identical(p.Types[f.Values[v].Type].Go,sig.Results().At(j).Type()){return fail("different selected direct cut result SSA type")}}
                if e:=budget.spendReceipt(len(op.Inputs)+len(op.Results),cut.row.ID,cut.row.Signature);e!=nil{return fail(e.Error())}
                result.Calls=append(result.Calls,typedIRArchiveRootCutIRCallRow{Declaration:cut.row,Site:wantedSites[op.Span],Instance:op.Instance,Symbol:op.Symbol,Block:block.ID,Instruction:i,
                    Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...)})
                seenCalls[op.Span]=true
            }
            result.Instructions++
            kind:=typedIRArchiveLocalOpName(op.Op)
            switch op.Op{case IRAppend:kind="append";case IRMake:kind="make";case IRNew:kind="new";case IRComposite:kind="composite";case IRAddress:kind="address";case IRCopy:kind="copy";case IRTuple:kind="tuple";case IRExtract:kind="extract"}
            result.Operations[kind]++
            typ,name:="","";var e error
            if op.Type!=0{typ,e=display(op.Type);if e!=nil{return fail(e.Error())}}
            if op.Symbol!=0{name=p.Symbols[op.Symbol].Name}
            source,e:=span(op.Span);if e!=nil{return fail(e.Error())}
            tokenText,valueText:="",""
            if op.Token!=token.ILLEGAL{tokenText=op.Token.String()};if op.Constant!=nil{valueText=op.Constant.ExactString()}
            keys:=[][]int(nil);keyCount:=0
            for _,k:=range op.CompositeKeys{if len(k)>128||keyCount>65536-len(k){return fail("different bounded selected composite keys")};keyCount+=len(k);keys=append(keys,append([]int{},k...))}
            if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places)+len(op.FieldPath)+keyCount,kind,typ,name,tokenText,valueText);e!=nil{return fail(e.Error())}
            result.InstructionRows=append(result.InstructionRows,typedIRSelectedLiteralInstructionRow{
                typedIRArchiveLocalIRInstruction:typedIRArchiveLocalIRInstruction{Block:block.ID,Index:i,Op:kind,Type:typ,Symbol:op.Symbol,Name:name,
                Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,
                Token:tokenText,ScalarConstant:valueText,Instance:op.Instance,Callee:op.Callee,Spread:op.Spread,FieldPath:append([]int(nil),op.FieldPath...),Span:source},
                CompositeKeys:keys,OperationIndex:op.Index,Ellipsis:op.Ellipsis})
        }
        term:=""
        switch block.Term.Kind{case IRJump:term="jump";case IRBranch:term="branch";case IRReturn:term="return";case IRUnreachable:term="unreachable";default:return fail("different selected leaf verified term")}
        if block.Term.UseResultSlots{return fail("unproved selected leaf named result slot")}
        source,e:=span(block.Term.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(len(block.Term.Inputs)+len(block.Term.Targets),term);e!=nil{return fail(e.Error())}
        result.BlockRows=append(result.BlockRows,typedIRSelectedLiteralBlockRow{Block:block.ID,Term:term,Inputs:append([]IRValueID{},block.Term.Inputs...),Targets:append([]IRBlockID{},block.Term.Targets...),Span:source})
    }
    if len(seenCalls)!=len(wanted)||len(capturePlaces)!=len(captureSlots){return fail("different complete selected direct cut/captured place census")}
    return result,nil
}
