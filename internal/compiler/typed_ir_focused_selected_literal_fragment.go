package compiler

import(
    "bytes"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "regexp"
    "sort"
    "slices"
    "strings"
)

type typedIRSelectedLiteralFragmentContext struct{
    mode string
    profile typedIRGoEnvironment
    sparse *typedIRArchiveSparseFocusIndex
    focus *typedIRArchiveDiagnosticFocusedCalls
    entries map[string]*typedIRArchiveDiagnosticSourcePackage
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile
}
type typedIRSelectedLiteralFragmentCaptureABI struct{
    Slot typedIRSelectedLiteralCaptureSlot `json:"slot"`
    RustType string `json:"rust_type"`
    RustCellType string `json:"rust_cell_type"`
}
type typedIRSelectedLiteralFragmentReceipt struct{
    Schema string `json:"schema"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Root string `json:"root"`
    SelectedLiteral int `json:"selected_literal"`
    RustSymbol string `json:"rust_symbol,omitempty"`
    Rust string `json:"rust_fragment,omitempty"`
    RustSHA256 string `json:"rust_sha256,omitempty"`
    TypesRust string `json:"rust_types,omitempty"`
    TypesRustSHA256 string `json:"rust_types_sha256,omitempty"`
    TraitRust string `json:"cut_trait_rust,omitempty"`
    TraitRustSHA256 string `json:"cut_trait_sha256,omitempty"`
    Captures []typedIRSelectedLiteralFragmentCaptureABI `json:"captures,omitempty"`
    Formals []typedIRFocusedMethodFragmentABI `json:"formals,omitempty"`
    Cuts []typedIRFocusedRootCutABI `json:"cuts,omitempty"`
    Records []typedIRFocusedRootCutRecord `json:"records,omitempty"`
    HeapProfile string `json:"heap_profile,omitempty"`
    HeapReceipt string `json:"heap_receipt,omitempty"`
    HeapSHA256 string `json:"heap_sha256,omitempty"`
    RuntimeSources []typedIRFocusedClosureRuntimeSource `json:"runtime_sources,omitempty"`
    AncestorBodiesLowered int `json:"ancestor_bodies_lowered"`
    AncestorCallGraphExpanded bool `json:"ancestor_call_graph_expanded"`
    ParentStorageMaterialized bool `json:"parent_storage_materialized"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
    CutImplementationAuthority bool `json:"cut_implementation_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
// A diagnostic receipt serializes zero ordered operands as an allocated
// empty list; the verified physical IR may use nil. Only these two ID
// vectors have sequence semantics. Other sealed physical fields retain
// their original exact representation.
func typedIRSelectedLiteralCutOperandIDs(op IRInstr,row typedIRArchiveRootCutIRCallRow)bool{
    return slices.Equal(op.Inputs,row.Inputs)&&slices.Equal(op.Results,row.Results)
}

// Direct selected field places retain the actual checked identifier
// parent, not an arbitrary same-type owned slot.
func typedIRSelectedLiteralFieldParent(p *IRProgram,f *IRFunction,pl IRPlace,node *ast.SelectorExpr,info *types.Info,canonical map[types.Object]IRSymbolID,owned map[IRSymbolID]bool)bool{
    if p==nil||f==nil||node==nil||info==nil||pl.Kind!=IRPlaceField||pl.Parent==0||int(pl.Parent)>=len(f.Places){return false}
    ident,ok:=ast.Unparen(node.X).(*ast.Ident);if !ok{return false}
    obj,ok:=info.Uses[ident].(*types.Var);if !ok||obj==nil{return false}
    id:=canonical[obj];parent:=f.Places[pl.Parent]
    return id!=0&&int(id)<len(p.Symbols)&&owned[id]&&parent.Kind==IRPlaceSymbol&&parent.Symbol==id&&p.Symbols[id].Object==obj&&
        parent.Span==p.SpanNode(ident)&&parent.Parent==0&&parent.Base==0&&parent.Index==0&&len(parent.Field)==0
}
func typedIRObserveSelectedLiteralFragment(ctx *typedIRSelectedLiteralFragmentContext,l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    root *typedIRArchiveFocusDecl,lit *ast.FuncLit,selected typedIRArchiveLiteralSource,wanted map[IRSpan]*typedIRArchiveFocusDecl,
    wantedSites map[IRSpan]typedIRArchiveDiagnosticSourceCall,budget *typedIRArchiveFocusBudget,proof *typedIRSelectedLiteralIRReport)(out *typedIRSelectedLiteralFragmentReceipt){
    fail:=func(reason string)*typedIRSelectedLiteralFragmentReceipt{return &typedIRSelectedLiteralFragmentReceipt{Schema:"go2rust-selected-literal-fragment/v1",Status:"refused",Failure:reason,Root:proof.Root,SelectedLiteral:proof.SelectedLiteral}}
    defer func(){if recover()!=nil{out=fail("private selected lexical renderer interrupted")}}()
    got,err:=typedIREmitSelectedLiteralFragment(ctx,l,p,b,f,root,lit,selected,wanted,wantedSites,budget,proof)
    if err!=nil{return fail(err.Error())}
    return got
}
func typedIREmitSelectedLiteralFragment(ctx *typedIRSelectedLiteralFragmentContext,l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    root *typedIRArchiveFocusDecl,lit *ast.FuncLit,selected typedIRArchiveLiteralSource,wanted map[IRSpan]*typedIRArchiveFocusDecl,
    wantedSites map[IRSpan]typedIRArchiveDiagnosticSourceCall,budget *typedIRArchiveFocusBudget,proof *typedIRSelectedLiteralIRReport)(*typedIRSelectedLiteralFragmentReceipt,error){
    fail:=func(reason string)(*typedIRSelectedLiteralFragmentReceipt,error){return nil,fmt.Errorf("unproved selected lexical leaf fragment: %s",reason)}
    if ctx==nil||ctx.mode!=heapMode||ctx.focus==nil||ctx.sparse==nil||ctx.sparse.report!=ctx.focus||!ctx.focus.SelectedLiteralFragmentRequested||
        l==nil||p==nil||p.Compiler!=l.c||b==nil||b.Program!=p||f==nil||root==nil||lit==nil||budget==nil||
        proof==nil||proof.Status!="selected_literal_local_ir_checked"||proof.Frame==nil||proof.Frame.StorageMaterialized||
        proof.Frame.AncestorBodiesLowered!=0||proof.Frame.AncestorCallGraphExpanded||proof.StartupExpanded||proof.ProviderAuthority||proof.EmissionAuthority||proof.RuntimeAuthority||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=1||p.Functions[0]!=f||
        f.Closure==0||f.Decl!=nil||f.Body!=lit.Body||f.Receiver!=0||len(f.Results)!=0||len(f.CapturedCells)!=0||f.InitOwner||p.IntBits!=64||
        len(f.Captures)!=len(proof.Frame.Captures)||len(f.Params)!=len(proof.Frame.FormalRows)||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
        p.manualPlan!=nil||p.externalPlan!=nil||p.archiveSource!=nil||p.StockProfile!=nil||len(p.StockPaths)!=0||
        p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{return fail("different complete disposable selected source/IR/heap scope")}
    rejoin:=func()error{
        if p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fmt.Errorf("different original selected lexical source")}
        if er:=budget.spendHash(len(root.raw.raw));er!=nil{return er}
        if externalSHA(root.raw.raw)!=root.fileSHA{return fmt.Errorf("different actual original selected source digest")}
        for _,cut:=range wanted{
            if er:=budget.spendHash(len(cut.raw.raw));er!=nil{return er}
            if externalSHA(cut.raw.raw)!=cut.fileSHA{return fmt.Errorf("different exact checked selected cut source")}
        }
        // Rejoin the original lexical capture source and full physical
        // ordinary frame receipt before and after rendering. Parent
        // bodies are still source observations, not lowered functions.
        node,src,er:=typedIRArchiveSelectedLiteralCapture(l,root,selected.Source.Start,budget,&ctx.focus.VisitedNodes)
        if er!=nil{return er}
        if node!=lit||!reflect.DeepEqual(src,ctx.focus.SelectedLiteral){return fmt.Errorf("different exact selected lexical capture source")}
        if er=verifyTypedIR(p);er!=nil{return er}
        if er=typedIRFocusedLocalExtent(f);er!=nil{return er}
        again,er:=typedIRArchiveSelectedLiteralReportIR(p,b,f,root,selected,wanted,wantedSites,budget,proof,proof.Frame)
        if er!=nil{return er}
        if !reflect.DeepEqual(again,proof){return fmt.Errorf("different complete verified selected ordinary frame")}
        return nil
    }
    if err:=rejoin();err!=nil{return nil,err}
    // Canonical source local storage, not alternative same-object slots.
    slots:=map[IRSymbolID]bool{}
    for _,id:=range append(append(append([]IRSymbolID{},f.Captures...),f.Params...),f.Locals...){
        if slots[id]||id==0||int(id)>=len(p.Symbols){return fail("different unique selected local slot roster")}
        row:=p.Symbols[id];obj,ok:=row.Object.(*types.Var)
        if !ok||obj==nil||row.Global||row.External||b.locals[f.Instance][obj]!=id||row.Type==0||int(row.Type)>=len(p.Types)||!types.Identical(obj.Type(),p.Types[row.Type].Go){return fail("different exact canonical selected local slot")}
        slots[id]=true
    }
    for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceSymbol&&!slots[pl.Symbol]{return fail("different exact selected symbol place")}}
    env:=map[string]string{"GOVERSION":ctx.profile.GOVERSION,"GOOS":ctx.profile.GOOS,"GOARCH":ctx.profile.GOARCH,"GOAMD64":ctx.profile.GOAMD64,
        "GOEXPERIMENT":ctx.profile.GOEXPERIMENT,"GOFLAGS":ctx.profile.GOFLAGS,"GOROOT":ctx.profile.GOROOT}
    classes,heap,flag,goRoot,err:=verifiedHeapProfileFromEnvironment(ctx.mode,env)
    if err!=nil{return nil,err}
    if classes==""||len(heap)==0||len(heap)>16<<10||flag!=heapBuildFlag||goRoot!=ctx.profile.GOROOT{return fail("different authenticated selected heap source")}
    p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,goRoot,ctx.mode
    defer func(){p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
    cap:=&typedIRFocusedRootCutFragment{p:p,f:f,cutCalls:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},methodRefs:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},
        original:map[typedIRFocusedRootCutSite]IRInstr{},errors:map[IRTypeID]bool{},rendered:map[typedIRFocusedRootCutSite]bool{},panicSites:map[typedIRFocusedRootCutSite]bool{},errorNilSites:map[typedIRFocusedRootCutSite]bool{}}
    e:=irRustEmitter{p:p,fn:f,focusedRootCutFragment:cap}
    abi:=func(id IRTypeID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different actual selected ABI type")}
        g,er:=budget.typeText(p.Types[id].Go);if er!=nil{return typedIRFocusedMethodFragmentABI{},er}
        r,er:=e.rustType(id);return typedIRFocusedMethodFragmentABI{GoType:g,RustType:r},er
    }
    selectedTypes,err:=newTypedIRSelectedLiteralTypeResolver(root,lit,ctx.sparse,ctx.focus);if err!=nil{return nil,err}
    projection:=&typedIRFocusedRootCutTypeProjection{l:l,p:p,f:f,e:e,entries:ctx.entries,physical:ctx.physical,
        fields:map[IRTypeID]map[int]bool{},full:map[IRTypeID]bool{},opaqueAllowed:map[IRTypeID]bool{},seen:map[IRTypeID]uint8{},records:map[IRTypeID]bool{},owners:map[*types.Package]bool{},selectedTypes:selectedTypes}
    checkFields:=func()(map[IRTypeID]map[int]bool,error){
        fields:=map[IRTypeID]map[int]bool{}
    selectors:=map[IRSpan]*ast.SelectorExpr{}
    work:=0;bad:=false
    ast.Inspect(lit.Body,func(n ast.Node)bool{
        if n==nil||bad{return false};work++
        if work>4096||work>typedIRArchiveFocusMaxNodes-ctx.focus.VisitedNodes{bad=true;return false}
        x,ok:=n.(*ast.SelectorExpr);if !ok{return true}
        sel:=root.owner.Info.Selections[x]
        if sel==nil{return true} // direct package cut selector
        if sel.Kind()!=types.FieldVal||len(sel.Index())!=1||sel.Indirect(){bad=true;return false}
        span:=p.SpanNode(x);if selectors[span]!=nil{bad=true;return false}
        selectors[span]=x
        return true
    })
    if bad{return nil,fmt.Errorf("unproved selected lexical field source: different bounded direct selected field source")}
    ctx.focus.VisitedNodes+=work
    seenSelectors:=map[IRSpan]bool{}
    for _,pl:=range f.Places[1:]{
        if pl.Kind!=IRPlaceField{continue}
        node:=selectors[pl.Span]
        if node==nil||pl.Parent==0||int(pl.Parent)>=len(f.Places)||len(pl.Field)!=1||!typedIRSelectedLiteralFieldParent(p,f,pl,node,root.owner.Info,b.locals[f.Instance],slots){return nil,fmt.Errorf("unproved selected lexical field source: different exact selected field place/checked parent object")}
        sel:=root.owner.Info.Selections[node]
        parent:=f.Places[pl.Parent].Type
        shape,ok:=e.memoryShape(parent)
        j:=pl.Field[0]
        if !ok||shape.Kind!=IRTypeStruct||j<0||j>=len(shape.Fields)||sel.Index()[0]!=j||shape.Fields[j].Go!=sel.Obj()||
            !types.Identical(root.owner.Info.TypeOf(node.X),p.Types[parent].Go)||!types.Identical(p.Types[pl.Type].Go,sel.Obj().Type()){return nil,fmt.Errorf("unproved selected lexical field source: different exact checked selected field type/object/ordinal")}
        if fields[parent]==nil{fields[parent]=map[int]bool{}}
        fields[parent][j]=true;seenSelectors[pl.Span]=true
    }
    if len(seenSelectors)!=len(selectors){return nil,fmt.Errorf("unproved selected lexical field source: different complete selected checked field census")}
    // This initial leaf profile mutates direct captured field places,
    // never an entire projected carrier or an unobserved field. Rejoin
    // each write to the actual checked single source assignment and
    // its preceding same-block ordinary RHS producer.
    if work>typedIRArchiveFocusMaxNodes-ctx.focus.VisitedNodes{return nil,fmt.Errorf("unproved selected lexical field source: selected captured write source work exceeded bound")}
    ctx.focus.VisitedNodes+=work
    parents:=parentNodes(lit.Body)
    expectedWrites:=map[IRSpan]*ast.AssignStmt{}
    for span,node:=range selectors{
        if stmt,ok:=parents[node].(*ast.AssignStmt);ok{
            for _,lhs:=range stmt.Lhs{if ast.Unparen(lhs)==node{
                if stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1{return nil,fmt.Errorf("unproved selected lexical field source: unproved selected captured field assignment")}
                expectedWrites[span]=stmt
            }}
        }
    }
    seenWrites:=map[IRSpan]bool{}
    producers:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        for _,v:=range op.Results{
            if _,exists:=producers[v];exists{return nil,fmt.Errorf("unproved selected lexical field source: different unique selected SSA producer")}
            producers[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
        }
    }}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op==IRLoad{
            for _,id:=range op.Places{pl:=f.Places[id];if pl.Kind==IRPlaceSymbol&&slices.Contains(f.Captures,pl.Symbol){return nil,fmt.Errorf("unproved selected lexical field source: unproved whole captured projected value load")}}
        }
        if op.Op!=IRStore{continue}
        if len(op.Places)!=1||len(op.Inputs)!=1{return nil,fmt.Errorf("unproved selected lexical field source: different single selected ordinary field/local write")}
        pl:=f.Places[op.Places[0]]
        if pl.Kind==IRPlaceSymbol{
            if !slices.Contains(f.Locals,pl.Symbol){return nil,fmt.Errorf("unproved selected lexical field source: unproved whole selected capture/formal replacement")}
            sh,ok:=e.memoryShape(pl.Type);if !ok||sh.Kind!=IRTypeBasic{return nil,fmt.Errorf("unproved selected lexical field source: unproved selected local storage replacement")}
            continue
        }
        stmt:=expectedWrites[pl.Span]
        if pl.Kind!=IRPlaceField||stmt==nil||seenWrites[pl.Span]||pl.Parent==0||int(pl.Parent)>=len(f.Places)||op.Span!=p.SpanNode(stmt){return nil,fmt.Errorf("unproved selected lexical field source: different exact checked selected captured field write")}
        parent:=f.Places[pl.Parent]
        if parent.Kind!=IRPlaceSymbol||!slices.Contains(f.Captures,parent.Symbol){return nil,fmt.Errorf("unproved selected lexical field source: different direct caller-owned captured field destination")}
        point,ok:=producers[op.Inputs[0]]
        if !ok||point.block!=block.ID||point.index>=j||len(point.op.Results)!=1||point.op.Results[0]!=op.Inputs[0]||
            point.op.Span!=p.SpanNode(ast.Unparen(stmt.Rhs[0]))||f.Values[op.Inputs[0]].Type!=pl.Type{return nil,fmt.Errorf("unproved selected lexical field source: different exact preceding selected captured field RHS")}
        seenWrites[pl.Span]=true
    }}
    if len(seenWrites)==0||len(seenWrites)!=len(expectedWrites){return nil,fmt.Errorf("unproved selected lexical field source: different complete selected captured field write census")}
        return fields,nil
    }
    observedFields,err:=checkFields();if err!=nil{return nil,err}
    for id,fields:=range observedFields{
        projection.fields[id]=map[int]bool{}
        for ordinal:=range fields{projection.fields[id][ordinal]=true}
    }
    for _,v:=range f.Values[1:]{
        shape,ok:=e.memoryShape(v.Type);if !ok{return fail("different actual selected typed value shape")}
        // Go arrays are value copies and comparisons observe every element.
        // Mark the whole SSA representation before any projected symbol walk.
        if shape.Kind==IRTypeStruct||shape.Kind==IRTypeArray{projection.full[v.Type]=true}
    }
    for _,id:=range append(append(append([]IRSymbolID{},f.Captures...),f.Params...),f.Locals...){
        if err=projection.demand(p.Symbols[id].Type,false);err!=nil{return nil,err}
    }
    for _,v:=range f.Values[1:]{if err=projection.demand(v.Type,projection.full[v.Type]);err!=nil{return nil,err}}
    for _,pl:=range f.Places[1:]{if err=projection.demand(pl.Type,false);err!=nil{return nil,err}}
    if err=projection.demand(f.Signature,false);err!=nil{return nil,err}
    typesRust,records,err:=projection.renderRecords(budget);if err!=nil{return nil,err}
    distinct:=map[IRSymbolID]typedIRFocusedRootCutABI{}
    sites:=map[typedIRFocusedRootCutSite]bool{}
    scalar:=func(id IRTypeID)bool{
        if id==0||int(id)>=len(p.Types){return false}
        if p.Types[id].Go==nil{return false}
        t,ok:=p.Types[id].Go.Underlying().(*types.Basic)
        return ok&&t.Info()&(types.IsBoolean|types.IsInteger)!=0
    }
    for _,row:=range proof.Calls{
        key:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
        if sites[key]||row.Block==0||int(row.Block)>=len(f.Blocks)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("different checked selected cut coordinate")}
        op:=f.Blocks[row.Block].Instrs[row.Instruction]
        ref:=wanted[op.Span]
        if ref==nil||row.Declaration!=ref.row||op.Op!=IRCall||op.Symbol!=row.Symbol||op.Instance!=row.Instance||op.Callee!=0||op.Receiver!=IRReceiverNone||
            op.Closure!=0||len(op.Places)!=0||!typedIRSelectedLiteralCutOperandIDs(op,row){return fail("different actual selected typed direct cut")}
        cut,ok:=distinct[row.Symbol]
        if !ok{
            cut=typedIRFocusedRootCutABI{Declaration:row.Declaration,Instance:row.Instance,Symbol:row.Symbol,RustName:fmt.Sprintf("cut_%d",row.Symbol),
                Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
            for _,v:=range op.Inputs{id:=f.Values[v].Type;if !scalar(id){return fail("unproved selected cut input scalar ABI")};a,er:=abi(id);if er!=nil{return nil,er};cut.Params=append(cut.Params,a)}
            for _,v:=range op.Results{id:=f.Values[v].Type;if !scalar(id){return fail("unproved selected cut result scalar ABI")};a,er:=abi(id);if er!=nil{return nil,er};cut.Results=append(cut.Results,a)}
        }else if cut.Instance!=row.Instance||cut.Declaration!=row.Declaration{return fail("different repeated selected cut")}
        cut.Calls++;distinct[row.Symbol]=cut;sites[key]=true
        cap.cutCalls[key]=typedIRFocusedRootCutBinding{abi:cut,target:ref.origin}
        frozen:=op
        frozen.Inputs=slices.Clone(op.Inputs);frozen.Results=slices.Clone(op.Results);frozen.Places=slices.Clone(op.Places)
        frozen.FieldPath=slices.Clone(op.FieldPath);cap.original[key]=frozen
    }
    appendCount,makeCount:=0,0
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        switch op.Op{
        case IRCall:
            if !sites[typedIRFocusedRootCutSite{block.ID,j}]{return fail("unexpected selected call")}
        case IRAppend:appendCount++
        case IRMake:makeCount++
        case IRConst,IRDeclare,IRLoad,IRStore,IRUnary,IRBinary,IRIsNil,IRComposite:
        default:return fail("unsupported selected leaf emission operation "+typedIRArchiveLocalOpName(op.Op))
        }
    }}
    if len(sites)==0||appendCount<=0||makeCount<=0{return fail("different actual selected direct cut and heap operation census")}
    ids:=[]IRSymbolID{};for id:=range distinct{ids=append(ids,id)}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    cuts:=[]typedIRFocusedRootCutABI{}
    var trait strings.Builder
    trait.WriteString("pub trait RootCuts: 'static {\n")
    for _,id:=range ids{
        c:=distinct[id];args,rets:=[]string{},[]string{}
        for j,arg:=range c.Params{args=append(args,fmt.Sprintf("arg_%d: %s",j,arg.RustType))}
        for _,ret:=range c.Results{rets=append(rets,ret.RustType)}
        fmt.Fprintf(&trait,"    fn %s(%s) -> %s;\n",c.RustName,strings.Join(args,", "),irResultType(rets))
        cuts=append(cuts,c)
    }
    trait.WriteString("}\n")
    captureABI:=[]typedIRSelectedLiteralFragmentCaptureABI{}
    for j,id:=range f.Captures{
        a,er:=abi(p.Symbols[id].Type);if er!=nil{return nil,er}
        if proof.Frame.Captures[j].Slot!=id||proof.Frame.Captures[j].Type!=a.GoType{return fail("different exact selected capture ABI")}
        captureABI=append(captureABI,typedIRSelectedLiteralFragmentCaptureABI{proof.Frame.Captures[j],a.RustType,e.placeCarrier()+"<"+a.RustType+">"})
    }
    formals:=[]typedIRFocusedMethodFragmentABI{}
    for j,id:=range f.Params{a,er:=abi(p.Symbols[id].Type);if er!=nil{return nil,er};if proof.Frame.FormalRows[j].Symbol!=id||proof.Frame.FormalRows[j].Type!=a.GoType{return fail("different selected formal ABI")};formals=append(formals,a)}
    typeCount,symbolCount:=len(p.Types),len(p.Symbols)
    symbol:=e.unqualified(f.Symbol)
    rust,err:=e.function(f);if err!=nil{return nil,err}
    if symbol==""||len(rust)==0||len(rust)>256<<10||!strings.HasPrefix(rust,"pub fn "+symbol+"<Cut: crate::go_root_cut_abi::RootCuts>(")||
        len(cap.rendered)!=len(sites)||len(p.Types)!=typeCount||len(p.Symbols)!=symbolCount{return fail("different complete ordinary selected closure fragment")}
    // Code-only scan avoids admitting module/cut marker spellings from
    // a checked string literal or comment. Physical source is unchanged.
    code,err:=typedIRRustCodeOnly(rust+"\n"+typesRust+"\n"+trait.String());if err!=nil{return nil,err}
    for _,c:=range cuts{if strings.Count(code,"Cut::"+c.RustName+"(")!=c.Calls{return fail("different emitted selected direct cut census")}}
    if strings.Count(code,".append_values(")!=appendCount||strings.Count(code,"crate::go_memory::Slice::make(")!=makeCount{return fail("different emitted selected heap operation census")}
    required:=map[string]bool{};primitive:=false
    for _,m:=range regexp.MustCompile(`crate::([A-Za-z_][A-Za-z0-9_]*)::`).FindAllStringSubmatch(code,-1){
        switch m[1]{case "go_memory","go_memory_types","go_root_cut_abi":required[m[1]]=true
        case "typed_ir_runtime":primitive=true
        default:return fail("unexpected selected closure runtime module "+m[1])}
    }
    if !required["go_memory"]||!required["go_memory_types"]||!required["go_root_cut_abi"]{return fail("missing selected ordinary memory/cut modules")}
    assets:=[]struct{path string;raw []byte}{{"go_memory.rs",[]byte(genericMemoryRuntime)}}
    if primitive{assets=append(assets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
    runtime:=[]typedIRFocusedClosureRuntimeSource{}
    for _,asset:=range assets{h:=externalSHA(asset.raw);if err=budget.spendReceipt(1,asset.path,h,string(asset.raw));err!=nil{return nil,err};runtime=append(runtime,typedIRFocusedClosureRuntimeSource{Path:asset.path,SHA256:h,Source:string(asset.raw)})}
    again,heapAgain,flagAgain,rootAgain,err:=verifiedHeapProfileFromEnvironment(ctx.mode,env)
    if err!=nil||again!=classes||!bytes.Equal(heapAgain,heap)||flagAgain!=flag||rootAgain!=goRoot{return fail("different final selected authenticated heap source")}
    if err=rejoin();err!=nil{return nil,err}
    freshFields,err:=checkFields();if err!=nil{return nil,err}
    if !reflect.DeepEqual(freshFields,observedFields){return fail("different final actual selected field source proof")}
    freshTypes,err:=newTypedIRSelectedLiteralTypeResolver(root,lit,ctx.sparse,ctx.focus);if err!=nil{return nil,err}
    projection.selectedTypes=freshTypes
    finalTypes,finalRecords,err:=projection.renderRecords(budget);if err!=nil{return nil,err}
    if finalTypes!=typesRust||!reflect.DeepEqual(finalRecords,records)||len(p.Types)!=typeCount||len(p.Symbols)!=symbolCount{return fail("different final selected lexical nominal record source proof")}
    if err=budget.spendReceipt(0,rust,typesRust,trait.String(),string(heap),symbol);err!=nil{return nil,err}
    return &typedIRSelectedLiteralFragmentReceipt{Schema:"go2rust-selected-literal-fragment/v1",Status:"fragment_rendered",Root:proof.Root,SelectedLiteral:proof.SelectedLiteral,
        RustSymbol:symbol,Rust:rust,RustSHA256:externalSHA([]byte(rust)),TypesRust:typesRust,TypesRustSHA256:externalSHA([]byte(typesRust)),
        TraitRust:trait.String(),TraitRustSHA256:externalSHA([]byte(trait.String())),Captures:captureABI,Formals:formals,Cuts:cuts,Records:records,
        HeapProfile:ctx.mode,HeapReceipt:string(heap),HeapSHA256:externalSHA(heap),RuntimeSources:runtime},nil
}
