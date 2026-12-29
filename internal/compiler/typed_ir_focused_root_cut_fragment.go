package compiler

// An explicit private root-cut fragment uses the actual ordinary typed
// function renderer. It retains the complete root control flow and
// sampled places. Cut implementations are not synthesized: a generated
// Rust trait exposes the exact checked typed boundary, and no trait
// implementation or application is owned by this diagnostic.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "slices"
    "sort"
    "strings"
)

type typedIRFocusedRootCutField struct{
    Ordinal int `json:"ordinal"`
    GoName string `json:"go_name"`
    GoType string `json:"go_type"`
    RustName string `json:"rust_name,omitempty"`
    RustType string `json:"rust_type,omitempty"`
    Disposition string `json:"disposition"`
}
type typedIRFocusedRootCutRecord struct{
    Type IRTypeID `json:"type_id"`
    GoType string `json:"go_type"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    GoStart int `json:"go_start"`
    GoEnd int `json:"go_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    RustName string `json:"rust_name"`
    RustSHA256 string `json:"rust_sha256"`
    Disposition string `json:"disposition"`
    Fields []typedIRFocusedRootCutField `json:"fields"`
}
type typedIRFocusedRootCutABI struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    RustName string `json:"rust_name"`
    Receiver *typedIRFocusedMethodFragmentABI `json:"receiver,omitempty"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Calls int `json:"calls"`
    NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
}
type typedIRFocusedRootCutWrite struct{
    Field typedIRArchiveRootCutFieldRow `json:"field"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Source typedIRArchiveLocalIRSpan `json:"source_span"`
    Value IRValueID `json:"value"`
}
type typedIRFocusedRootCutFragmentReceipt struct{
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Schema string `json:"schema"`
    Root string `json:"root"`
    RustSymbol string `json:"rust_symbol,omitempty"`
    Rust string `json:"rust_fragment,omitempty"`
    RustSHA256 string `json:"rust_sha256,omitempty"`
    TypesRust string `json:"rust_types,omitempty"`
    TypesRustSHA256 string `json:"rust_types_sha256,omitempty"`
    CutTraitRust string `json:"cut_trait_rust,omitempty"`
    CutTraitSHA256 string `json:"cut_trait_sha256,omitempty"`
    Receiver typedIRFocusedMethodFragmentABI `json:"receiver"`
    Params []typedIRFocusedMethodFragmentABI `json:"params,omitempty"`
    Results []typedIRFocusedMethodFragmentABI `json:"results,omitempty"`
    Records []typedIRFocusedRootCutRecord `json:"records,omitempty"`
    Cuts []typedIRFocusedRootCutABI `json:"cuts,omitempty"`
    ErrorReadCuts []typedIRFocusedRootCutErrorReadABI `json:"error_read_cuts,omitempty"`
    NamedErrorResult *typedIRFocusedRootCutNamedErrorResult `json:"named_error_result,omitempty"`
    CallerState *typedIRFocusedRootCutCallerStateProof `json:"caller_state,omitempty"`
    Iteration *typedIRFocusedRootCutIterationReceipt `json:"checked_iteration,omitempty"`
    CountedTuple *typedIRFocusedRootCutCountedTupleReceipt `json:"checked_counted_tuple,omitempty"`
    CompoundBoolean *typedIRFocusedRootCutCompoundBooleanReceipt `json:"checked_compound_boolean,omitempty"`
    Structured *typedIRRootStructuredReceipt `json:"checked_structured_counted_tuple,omitempty"`
    MetadataABI *typedIRFocusedRootCutMetadataABI `json:"readonly_metadata_abi,omitempty"`
    MetadataRuntimeSources []typedIRFocusedRootObservationRuntimeSource `json:"metadata_runtime_sources,omitempty"`
    CallerRuntimeSources []typedIRFocusedRootObservationRuntimeSource `json:"caller_runtime_sources,omitempty"`
    Writes []typedIRFocusedRootCutWrite `json:"writes,omitempty"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets,omitempty"`
    ExplicitUnsupportedPanicEdges int `json:"explicit_unsupported_panic_edges"`
    ErrorNilnessOnly bool `json:"error_nilness_only"`
    FullRootControl bool `json:"full_root_control"`
    FullGoLayout bool `json:"full_go_layout"`
    CutImplementationAuthority bool `json:"cut_implementation_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

type typedIRFocusedRootCutSite struct{block IRBlockID;index int}
type typedIRFocusedRootCutBinding struct{
    abi typedIRFocusedRootCutABI
    target *types.Func
}
type typedIRFocusedRootCutFragment struct{
    p *IRProgram
    f *IRFunction
    cutCalls map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding
    methodRefs map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding
    original map[typedIRFocusedRootCutSite]IRInstr
    panicSites map[typedIRFocusedRootCutSite]bool
    errorNilSites map[typedIRFocusedRootCutSite]bool
    errorReadSites map[typedIRFocusedRootCutSite]typedIRFocusedRootCutErrorReadABI
    errors map[IRTypeID]bool
    rendered map[typedIRFocusedRootCutSite]bool
    callerState *typedIRFocusedRootCutCallerStateProof
    iteration *typedIRFocusedRootCutIterationProof
    countedTuple *typedIRFocusedRootCutCountedTupleProof
    compoundBoolean *typedIRFocusedRootCutCompoundBooleanProof
    structured *typedIRFocusedRootCutStructuredProof
    metadata *typedIRFocusedRootCutMetadataABI
    scalarReadSites map[typedIRFocusedRootCutSite]typedIRFocusedRootCutScalarABI
}

func (r *typedIRFocusedRootCutFragment) matches(e irRustEmitter)bool{
    return r!=nil&&r.p!=nil&&r.f!=nil&&r.p==e.p&&r.f==e.fn&&r.p.Entry==0&&len(r.p.InitPackages)==0&&
        len(r.p.Functions)==1&&r.p.Functions[0]==r.f&&r.f.Body!=nil&&!r.f.InitOwner
}
func (r *typedIRFocusedRootCutFragment) realErrorCarrier()bool{return r!=nil&&(r.callerState!=nil||r.iteration!=nil||r.countedTuple!=nil||r.structured!=nil)}
func (r *typedIRFocusedRootCutFragment) expectedRendered()int{
    callbacks:=0;if r.iteration!=nil{callbacks=len(r.iteration.callbacks)}
    stock:=0;if r.compoundBoolean!=nil||r.structured!=nil&&r.structured.source!=nil{stock=1}
    return len(r.cutCalls)+len(r.methodRefs)+len(r.panicSites)+len(r.errorNilSites)+len(r.errorReadSites)+len(r.scalarReadSites)+callbacks+stock
}
func (r *typedIRFocusedRootCutFragment) errorType(e irRustEmitter,id IRTypeID)bool{
    return r.matches(e)&&r.errors[id]&&id!=0&&int(id)<len(e.p.Types)&&
        types.Identical(e.p.Types[id].Go,types.Universe.Lookup("error").Type())
}
func (r *typedIRFocusedRootCutFragment) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if !r.matches(e){return "",true,fmt.Errorf("different actual private root-cut rendering frame")}
    site:=typedIRFocusedRootCutSite{e.block,e.instructionIndex}
    call,isCall:=r.cutCalls[site];method,isMethod:=r.methodRefs[site]
    panicEdge,isErrorNil:=r.panicSites[site],r.errorNilSites[site]
    errorRead,isErrorRead:=r.errorReadSites[site]
    scalar,isScalar:=r.scalarReadSites[site]
    isStock:=false
    if r.compoundBoolean!=nil{row:=r.compoundBoolean.receipt.Stock;isStock=site.block==row.Block&&site.index==row.Instruction}
    if r.structured!=nil&&r.structured.source!=nil{row:=r.structured.stock;isStock=site.block==row.Block&&site.index==row.Instruction}
    var callback typedIRArchiveRootCutCallbackRow;isCallback:=false
    if r.iteration!=nil{callback,isCallback=r.iteration.callbacks[site]}
    if !isCall&&!isMethod&&!panicEdge&&!isErrorNil&&!isErrorRead&&!isScalar&&!isCallback&&!isStock{return "",false,nil}
    if r.rendered[site]||!reflect.DeepEqual(i,r.original[site]){return "",true,fmt.Errorf("different actual sealed private root-cut instruction")}
    r.rendered[site]=true
    if isStock{
        var row typedIRArchiveRootCutBytesEqualRow;var src *typedIRArchiveRootCutBytesEqualSource
        if r.compoundBoolean!=nil{row=r.compoundBoolean.receipt.Stock;src=r.compoundBoolean.source}else if r.structured!=nil{row=r.structured.stock;src=r.structured.source}
        if src==nil||src.fn==nil||i.Symbol!=row.Symbol||i.Instance!=row.Instance||!reflect.DeepEqual(i.Inputs,row.Inputs)||len(i.Results)!=1||i.Results[0]!=row.Result{return "",true,fmt.Errorf("different exact canonical compound stock site")}
        q:=&typedIRBytesProvider{program:e.p,stock:src.fn.Pkg()};op,err:=q.checkCall(e.fn,i)
        if err!=nil||op.name!="Equal"||!op.equal{return "",true,fmt.Errorf("different exact canonical Equal rendering ABI")}
        return typedIRRenderCheckedBytesComparison(e,i,op)
    }
    if panicEdge{
        // This is an explicit unsupported exceptional edge. The valid
        // private in-leaf scope supplies no Go unwind or error identity.
        return "{ let _ = "+e.value(i.Inputs[0])+".clone(); panic!(\"unsupported private checked Go panic edge\"); }\n",true,nil
    }
    if isCallback{
        if i.Op!=IRCall||i.Callee!=callback.CalleeValue||len(i.Inputs)!=1||i.Inputs[0]!=callback.ArgumentValue||len(i.Results)!=1||i.Results[0]!=callback.Result{
            return "",true,fmt.Errorf("different actual sealed caller-owned callback invocation")}
        raw,err:=e.callableIndirect(i);return raw,true,err
    }
    if isScalar{
        if r.callerState==nil||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0{return "",true,fmt.Errorf("different actual private sampled scalar load")}
        raw,err:=e.callableAssign(i,"Cut::"+scalar.RustName+"()");return raw,true,err
    }
    if isErrorRead{
        if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0{return "",true,fmt.Errorf("different actual private imported error-read load")}
        raw,err:=e.callableAssign(i,"Cut::"+errorRead.RustName+"()");return raw,true,err
    }
    if isErrorNil{
        expr:=e.value(i.Inputs[0])+".is_nil()"
        if i.Token==token.NEQ{expr="!"+expr}
        raw,err:=e.callableAssign(i,expr);return raw,true,err
    }
    if isMethod{return typedIRRenderVerifiedCutBinding(e,i,method.abi,true)}
    return typedIRRenderVerifiedCutBinding(e,i,call.abi,false)
}

func typedIRRenderVerifiedCutBinding(e irRustEmitter,i IRInstr,abi typedIRFocusedRootCutABI,isMethod bool)(string,bool,error){
    if isMethod{
        sig,err:=e.callableResultSignature(i);if err!=nil{return "",true,err}
        args,pattern,err:=e.callableClosureArgs(sig);if err!=nil{return "",true,err}
        if len(i.Inputs)!=1||abi.Receiver==nil||i.Symbol!=abi.Symbol||i.Instance!=abi.Instance{return "",true,fmt.Errorf("different actual typed cut method")}
        receiver:="_g_receiver"
        target:="Cut::"+abi.RustName+"("+strings.Join(append([]string{receiver+".clone()"},args...),", ")+")"
        expr:="{ let "+receiver+" = "+e.value(i.Inputs[0])+".clone(); crate::go_callable::Func::new(move |"+pattern+"| "+target+") }"
        raw,err:=e.callableAssign(i,expr);return raw,true,err
    }
    if i.Op!=IRCall{return "",true,fmt.Errorf("different actual typed cut invocation")}
    if abi.Receiver!=nil{
        raw,err:=e.callableIndirect(i);return raw,true,err
    }
    if i.Symbol!=abi.Symbol||i.Instance!=abi.Instance{return "",true,fmt.Errorf("different exact direct cut instance")}
    args:=[]string{}
    for _,v:=range i.Inputs{args=append(args,e.value(v)+".clone()")}
    raw,err:=e.callableAssign(i,"Cut::"+abi.RustName+"("+strings.Join(args,", ")+")")
    return raw,true,err
}

// Rejoin each actual projected field store to the checked original
// assignment or increment. The ordinary lowering owns expression and
// branch semantics; this only refuses a mismatched source destination
// or sampled result, never authorizes arbitrary receiver writes.
func typedIRFocusedRootCutWrites(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)([]typedIRFocusedRootCutWrite,error){
    fail:=func()([]typedIRFocusedRootCutWrite,error){return nil,fmt.Errorf("different checked projected root field write")}
    if p==nil||f==nil||plan==nil||local==nil{return fail()}
    parents:=parentNodes(plan.root.decl.Body)
    fields:=map[IRPlaceID]typedIRArchiveRootCutFieldRow{}
    nodes:=map[IRSpan]*ast.SelectorExpr{}
    for node:=range plan.fields{nodes[p.SpanNode(node)]=node}
    expected:=map[*ast.SelectorExpr]bool{}
    for node:=range plan.fields{
        switch stmt:=parents[node].(type){
        case *ast.AssignStmt:
            if len(stmt.Lhs)==1&&stmt.Lhs[0]==node{expected[node]=true}
        case *ast.IncDecStmt:if stmt.X==node{expected[node]=true}
        }
    }
    for _,row:=range local.Fields{fields[row.Place]=row}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,b:=range f.Blocks[1:]{for i,op:=range b.Instrs{
        for _,v:=range op.Results{points[v]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:i}}
    }}
    seen:=map[*ast.SelectorExpr]bool{}
    rows:=[]typedIRFocusedRootCutWrite{}
    for _,b:=range f.Blocks[1:]{for i,op:=range b.Instrs{
        if e:=typedIRArchiveRootCutProjectedStorage(f,op);e!=nil{return fail()}
        if op.Op!=IRStore{continue}
        for j,place:=range op.Places{
            field,ok:=fields[place];if !ok{continue}
            pl:=f.Places[place];node:=nodes[pl.Span]
            if node==nil||!expected[node]||seen[node]||j>=len(op.Inputs)||len(op.Places)!=1||len(op.Inputs)!=1{return fail()}
            value:=op.Inputs[j];point,ok:=points[value]
            if !ok||point.block!=b.ID||point.index>=i||len(point.op.Results)!=1||point.op.Results[0]!=value||f.Values[value].Type!=pl.Type{return fail()}
            switch stmt:=parents[node].(type){
            case *ast.AssignStmt:
                if stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1||stmt.Lhs[0]!=node||op.Span!=p.SpanNode(stmt)||
                    point.op.Span!=p.SpanNode(ast.Unparen(stmt.Rhs[0])){return fail()}
            case *ast.IncDecStmt:
                want:=token.ADD;if stmt.Tok==token.DEC{want=token.SUB}
                if (stmt.Tok!=token.INC&&stmt.Tok!=token.DEC)||stmt.X!=node||op.Span!=p.SpanNode(stmt)||
                    point.op.Op!=IRBinary||point.op.Token!=want||point.op.Span!=op.Span||len(point.op.Inputs)!=2{return fail()}
                prior,ok:=points[point.op.Inputs[0]];one,ok2:=points[point.op.Inputs[1]]
                if !ok||!ok2||prior.block!=b.ID||one.block!=b.ID||prior.index>=one.index||one.index>=point.index||
                    prior.op.Op!=IRLoad||len(prior.op.Places)!=1||prior.op.Places[0]!=place||prior.op.Span!=op.Span||
                    one.op.Op!=IRConst||one.op.Constant==nil||one.op.Constant.ExactString()!="1"||one.op.Span!=op.Span{return fail()}
            default:return fail()
            }
            seen[node]=true
            rows=append(rows,typedIRFocusedRootCutWrite{Field:field,Block:b.ID,Instruction:i,Value:value,
                Source:typedIRArchiveLocalIRSpan{Known:true,Start:op.Span.Start,End:op.Span.End}})
        }
    }}
    if len(seen)!=len(expected){return fail()}
    return rows,nil
}

// Actual nonrecursive complete data layouts are useful to a future
// explicit cut adapter. More complex receiver records remain projected
// to the exact root-demanded field names; omitted fields cannot acquire
// an ordinary runtime representation by appearing in the Go type graph.
// An unused root receiver still participates in the caller ABI. Admit its
// complete logical small-data record only when the actual canonical slot
// is unobserved and no other demanded value aliases this representation.
// This does not grant physical Go layout or any new receiver operation.
func typedIRFocusedRootCutUnusedReceiver(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info) IRTypeID{
    if p==nil||b==nil||b.Program!=p||f==nil||f.Decl==nil||f.Body!=f.Decl.Body||info==nil||f.Receiver==0||int(f.Receiver)>=len(p.Symbols){return 0}
    origin,ok:=info.Defs[f.Decl.Name].(*types.Func);if !ok||origin==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=origin{return 0}
    sig,ok:=origin.Type().(*types.Signature);if !ok||sig.Recv()==nil{return 0}
    recv:=sig.Recv()
    ptr,ok:=types.Unalias(recv.Type()).(*types.Pointer);if !ok{return 0}
    named,ok:=types.Unalias(ptr.Elem()).(*types.Named);if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Pkg().Scope().Lookup(named.Obj().Name())!=named.Obj(){return 0}
    if _,ok=named.Underlying().(*types.Struct);!ok||!typedIRFocusedRootCutSmallData(named){return 0}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    receiver:=p.Symbols[f.Receiver]
    if receiver.ID!=f.Receiver||receiver.Kind!=IRSymbolVar||receiver.Object!=recv||receiver.Package!=f.Package||receiver.Global||receiver.External||
        b.locals[f.Instance][recv]!=f.Receiver||typ(receiver.Type)==nil||!types.Identical(typ(receiver.Type),recv.Type()){return 0}
    for _,sym:=range p.Symbols[1:]{if sym.ID!=f.Receiver&&sym.Object==recv{return 0}}
    used:=false
    ast.Inspect(f.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==recv{used=true};return !used})
    if used{return 0}
    e:=irRustEmitter{p:p,fn:f}
    shape,ok:=e.memoryShape(receiver.Type)
    if !ok||shape.Kind!=IRTypePointer||typ(shape.Elem)==nil||!types.Identical(typ(shape.Elem),named){return 0}
    // A full-record bit is keyed by TypeID. Seal other actual demanded
    // types too, so the unused receiver cannot authorize another use.
    records:=map[types.Type]bool{};dataSeen:=map[types.Type]bool{}
    var collect func(types.Type)
    collect=func(t types.Type){
        t=types.Unalias(t);if dataSeen[t]{return};dataSeen[t]=true
        switch x:=t.(type){
        case *types.Named:if _,ok:=x.Underlying().(*types.Struct);ok{records[x]=true};collect(x.Underlying())
        case *types.Struct:for i:=0;i<x.NumFields();i++{collect(x.Field(i).Type())}
        case *types.Slice:collect(x.Elem())
        case *types.Array:collect(x.Elem())
        }
    }
    collect(named) // SmallData already bounded this complete recursion.
    seen:=map[types.Type]bool{};work:=0
    var disjoint func(types.Type,int)bool
    disjoint=func(t types.Type,depth int)bool{
        if t==nil||depth>128||work>=8192{return false}
        t=types.Unalias(t)
        for record:=range records{if types.Identical(t,record){return false}}
        if seen[t]{return true};seen[t]=true;work++
        next:=func(x types.Type)bool{return disjoint(x,depth+1)}
        tuple:=func(x *types.Tuple)bool{for i:=0;i<x.Len();i++{if !next(x.At(i).Type()){return false}};return true}
        switch x:=t.(type){
        case *types.Named:return next(x.Underlying())
        case *types.Pointer:return next(x.Elem())
        case *types.Slice:return next(x.Elem())
        case *types.Array:return next(x.Elem())
        case *types.Signature:return (x.Recv()==nil||next(x.Recv().Type()))&&tuple(x.Params())&&tuple(x.Results())
        case *types.Tuple:return tuple(x)
        case *types.Struct:for i:=0;i<x.NumFields();i++{if !next(x.Field(i).Type()){return false}};return true
        case *types.Basic:return true
        case *types.Interface:return types.Identical(t,types.Universe.Lookup("error").Type().Underlying())
        default:return false
        }
    }
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range group{
        if id==0||int(id)>=len(p.Symbols)||id==f.Receiver||!disjoint(typ(p.Symbols[id].Type),0){return 0}
    }}
    for _,v:=range f.Values[1:]{if !disjoint(typ(v.Type),0){return 0}}
    for _,pl:=range f.Places[1:]{if pl.Symbol==f.Receiver||!disjoint(typ(pl.Type),0){return 0}}
    for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Symbol==f.Receiver{return 0}
        if i.Symbol!=0&&(int(i.Symbol)>=len(p.Symbols)||!disjoint(typ(p.Symbols[i.Symbol].Type),0)){return 0}
        if i.Type!=0&&!disjoint(typ(i.Type),0)||i.DeclaringReceiver!=0&&!disjoint(typ(i.DeclaringReceiver),0){return 0}
    }}
    return shape.Elem
}

func typedIRFocusedRootCutSmallData(t types.Type)bool{
    active:=map[types.Type]bool{};cost:=0
    var visit func(types.Type,int)bool
    visit=func(raw types.Type,depth int)bool{
        if raw==nil||depth>32||cost>=512{return false};cost++
        t:=types.Unalias(raw)
        if active[t]{return false};active[t]=true;defer delete(active,t)
        switch x:=t.(type){
        case *types.Basic:return x.Info()&(types.IsBoolean|types.IsInteger|types.IsString)!=0
        case *types.Named:return x.Obj()!=nil&&x.Obj().Pkg()!=nil&&typedIRParamLen(x.TypeParams())==0&&visit(x.Underlying(),depth+1)
        case *types.Slice:return visit(x.Elem(),depth+1)
        case *types.Array:return x.Len()>=0&&x.Len()<=4096&&visit(x.Elem(),depth+1)
        case *types.Struct:
            if x.NumFields()>64{return false}
            for i:=0;i<x.NumFields();i++{if x.Field(i).Embedded()||!visit(x.Field(i).Type(),depth+1){return false}}
            return true
        default:return false
        }
    }
    return visit(t,0)
}

type typedIRFocusedRootCutTypeProjection struct{
    l *typedIRLoader
    p *IRProgram
    f *IRFunction
    e irRustEmitter
    entries map[string]*typedIRArchiveDiagnosticSourcePackage
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile
    fields map[IRTypeID]map[int]bool
    full map[IRTypeID]bool
    opaqueAllowed map[IRTypeID]bool
    opaqueMetadata *typedIRFocusedRootCutMetadataABI
    seen map[IRTypeID]uint8
    records map[IRTypeID]bool
    owners map[*types.Package]bool
    work int
}
func(q *typedIRFocusedRootCutTypeProjection) checkedNamed(t *types.Named)bool{
    obj:=t.Obj()
    if obj==nil||obj.Pkg()==nil||t.Origin()!=t||typedIRParamLen(t.TypeParams())!=0||
        (t.TypeArgs()!=nil&&t.TypeArgs().Len()!=0)||obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{return false}
    if q.owners[obj.Pkg()]{return true}
    row:=q.entries[obj.Pkg().Path()]
    if row==nil||row.Status!="source_typechecked"||row.Package!=obj.Pkg().Path(){return false}
    checked,err:=q.l.check(obj.Pkg().Path())
    if err!=nil||checked!=obj.Pkg()||!checked.Complete(){return false}
    q.owners[obj.Pkg()]=true;return true
}
// Array equality observes every recursively compared nonblank field
// even when ordinary source selectors demanded only a subset of the
// same nominal element record. Join exact checked comparable types
// and ordinary equality field identities before projection is frozen.
// Pointer identity is terminal; no pointee layout is inferred.
func(q *typedIRFocusedRootCutTypeProjection) demandEqualityFields(f *IRFunction)error{
    fail:=func()error{return fmt.Errorf("unproved private root array equality projection")}
    if q==nil||q.p==nil||f==nil{return fail()}
    seen:=map[IRTypeID]bool{}
    var visit func(IRTypeID,int)error
    visit=func(id IRTypeID,depth int)error{
        if depth>32||q.work>=8192||id==0||int(id)>=len(q.p.Types){return fail()}
        if seen[id]{return nil};seen[id]=true;q.work++
        actual,shape,e:=q.e.memoryEqualityType(id);if e!=nil{return fail()}
        switch t:=types.Unalias(actual).Underlying().(type){
        case *types.Array:
            if shape.Kind!=IRTypeArray||shape.Len!=t.Len()||t.Len()<0||t.Len()>4096||
                !q.e.memoryEqualityElement(shape.Elem,t.Elem()){return fail()}
            if t.Len()==0{return nil}
            return visit(shape.Elem,depth+1)
        case *types.Struct:
            if shape.Kind!=IRTypeStruct||t.NumFields()!=len(shape.Fields)||len(shape.Fields)>128{return fail()}
            if q.fields[id]==nil{q.fields[id]=map[int]bool{}}
            for ordinal,field:=range shape.Fields{
                if !q.e.memoryEqualityField(t,ordinal,field){return fail()}
                if field.Name=="_"{continue}
                q.fields[id][ordinal]=true
                if e:=visit(field.Type,depth+1);e!=nil{return e}
            }
            return nil
        case *types.Pointer:
            if shape.Kind!=IRTypePointer{return fail()};return nil
        case *types.Basic:
            if shape.Kind!=IRTypeBasic||t.Info()&(types.IsInteger|types.IsBoolean|types.IsString)==0{return fail()};return nil
        default:return fail()
        }
    }
    for _,b:=range f.Blocks[1:]{for _,op:=range b.Instrs{
        if op.Op!=IRBinary||(op.Token!=token.EQL&&op.Token!=token.NEQ){continue}
        if len(op.Inputs)!=2{return fail()}
        ids:=[2]IRTypeID{}
        for j,v:=range op.Inputs{if v==0||int(v)>=len(f.Values){return fail()};ids[j]=f.Values[v].Type
            if ids[j]==0||int(ids[j])>=len(q.p.Types)||q.p.Types[ids[j]].Go==nil{return fail()}
        }
        left,right:=q.p.Types[ids[0]].Go,q.p.Types[ids[1]].Go
        _,la:=types.Unalias(left).Underlying().(*types.Array);_,ra:=types.Unalias(right).Underlying().(*types.Array)
        if !la&&!ra{continue}
        // Match the ordinary memoryComparablePairExpr admission:
        // named and unnamed comparable arrays can be assignable to
        // one another, despite distinct checked operand identities.
        if !la||!ra||!types.Comparable(left)||!types.Comparable(right)||
            !types.Identical(types.Unalias(left).Underlying(),types.Unalias(right).Underlying())||
            (!types.AssignableTo(left,right)&&!types.AssignableTo(right,left)){return fail()}
        for _,id:=range ids{if e:=visit(id,0);e!=nil{return e}}
    }}
    return nil
}

func(q *typedIRFocusedRootCutTypeProjection) demand(id IRTypeID,whole bool)error{
    fail:=func()error{return fmt.Errorf("unproved demanded private root-cut Go representation %d",id)}
    if id==0||int(id)>=len(q.p.Types)||q.p.Types[id].ID!=id||q.work>=8192{return fail()}
    row:=q.p.Types[id]
    if row.Kind==IRTypeRangeState{
        r:=q.e.focusedRootCutFragment
        if r==nil||r.iteration==nil||!r.iteration.rangeStates[id]||row.Go!=nil||whole||q.full[id]||row.RangeSource==0||row.RangeKey==0||row.RangeValue==0{return fail()}
        if q.seen[id]&1!=0{return nil};q.seen[id]|=1;q.work++
        for _,dep:=range []IRTypeID{row.RangeSource,row.RangeKey,row.RangeValue}{if e:=q.demand(dep,false);e!=nil{return e}}
        return nil
    }
    if row.Go==nil{return fail()}
    q.work++
    if q.opaqueMetadata!=nil&&id==q.opaqueMetadata.OpaquePointee{
        if whole||q.full[id]||len(q.fields[id])!=0||q.records[id]||!q.opaqueMetadata.matchesPointee(q.p,id){return fail()}
        q.seen[id]|=1;return nil
    }
    if q.e.focusedRootCutFragment.errors[id]{return nil}
    var bit uint8=1
    if whole||q.full[id]{bit=2;q.full[id]=true}
    if q.seen[id]&bit!=0{return nil};q.seen[id]|=bit
    if named,ok:=types.Unalias(row.Go).(*types.Named);ok&&!q.checkedNamed(named){return fail()}
    shape,ok:=q.e.memoryShape(id);if !ok{return fail()}
    switch shape.Kind{
    case IRTypeBasic:
        basic,ok:=shape.Go.(*types.Basic)
        if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return fail()}
        return nil
    case IRTypePointer:
        // A source pointer retains an actual location for the private
        // projected value; no Go object layout or external pointer grant.
        return q.demand(shape.Elem,false)
    case IRTypeSlice:
        return q.demand(shape.Elem,whole)
    case IRTypeArray:
        if shape.Len<0||shape.Len>4096{return fail()}
        return q.demand(shape.Elem,whole)
    case IRTypeSignature:
        if shape.Variadic||shape.Receiver!=0{return fail()}
        for _,dep:=range shape.Params{if err:=q.demand(dep,false);err!=nil{return err}}
        for _,dep:=range shape.Results{if err:=q.demand(dep,false);err!=nil{return err}}
        return nil
    case IRTypeTuple:
        for _,field:=range shape.Fields{if err:=q.demand(field.Type,false);err!=nil{return err}}
        return nil
    case IRTypeStruct:
        if len(q.records)>64||len(shape.Fields)>128{return fail()}
        // The actual root and cut data records have named checked
        // declarations, including every fully materialized subrecord.
        named,ok:=types.Unalias(row.Go).(*types.Named);if !ok||!q.checkedNamed(named){return fail()}
        q.records[id]=true
        if q.full[id]{
            if !typedIRFocusedRootCutSmallData(row.Go){return fail()}
            if q.fields[id]==nil{q.fields[id]=map[int]bool{}}
            for j:=range shape.Fields{q.fields[id][j]=true}
        }
        if len(q.fields[id])==0&&len(shape.Fields)!=0&&!q.opaqueAllowed[id]{return fail()}
        for j:=range shape.Fields{if q.fields[id][j]{
            if err:=q.demand(shape.Fields[j].Type,q.full[id]);err!=nil{return err}
        }}
        return nil
    }
    return fail()
}

func(q *typedIRFocusedRootCutTypeProjection) checkedRecordSource(id IRTypeID,budget *typedIRArchiveFocusBudget)(string,string,int,int,string,error){
    fail:=func()(string,string,int,int,string,error){return "","",0,0,"",fmt.Errorf("different actual projected record source %d",id)}
    typ,ok:=types.Unalias(q.p.Types[id].Go).(*types.Named);if !ok||!q.checkedNamed(typ){return fail()}
    obj:=typ.Obj();owner:=q.l.c.pkgs[obj.Pkg().Path()]
    if owner==nil||owner.Type!=obj.Pkg()||owner.Info==nil{return fail()}
    var result *ast.TypeSpec
    var actualFile *ast.File
    for _,file:=range owner.Files{for _,decl:=range file.Decls{
        g,ok:=decl.(*ast.GenDecl);if !ok{continue}
        for _,raw:=range g.Specs{if ts,ok:=raw.(*ast.TypeSpec);ok&&owner.Info.Defs[ts.Name]==obj{
            if result!=nil{return fail()};result,actualFile=ts,file
        }}
    }}
    if result==nil||actualFile==nil||!types.Identical(owner.Info.TypeOf(result.Name),typ){return fail()}
    raw,ok:=q.physical[obj.Pkg().Path()][actualFile]
    tf:=q.l.c.fs.File(actualFile.Pos())
    if !ok||tf==nil||tf.Size()!=len(raw.raw)||len(raw.raw)>8<<20{return fail()}
    start,end:=tf.Offset(result.Pos()),tf.Offset(result.End())
    if start<0||end<=start||end>len(raw.raw){return fail()}
    if budget==nil{return fail()}
    if err:=budget.spendHash(len(raw.raw));err!=nil{return "","",0,0,"",err}
    if err:=budget.spendHash(end-start);err!=nil{return "","",0,0,"",err}
    sha:=externalSHA(raw.raw);matches:=0
    for _,row:=range q.entries[obj.Pkg().Path()].Sources{if row.GoFile==raw.logical&&row.SHA256==sha&&row.Bytes==len(raw.raw){matches++}}
    if matches!=1{return fail()}
    return raw.logical,sha,start,end,externalSHA(raw.raw[start:end]),nil
}

func(q *typedIRFocusedRootCutTypeProjection) renderRecords(budget *typedIRArchiveFocusBudget)(string,[]typedIRFocusedRootCutRecord,error){
    fail:=func()(string,[]typedIRFocusedRootCutRecord,error){return "",nil,fmt.Errorf("different exact generated root-cut record projection")}
    ids:=[]IRTypeID{}
    for id:=range q.records{ids=append(ids,id)}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    if len(ids)==0||len(ids)>64{return fail()}
    var raw strings.Builder
    rows:=[]typedIRFocusedRootCutRecord{}
    for _,id:=range ids{
        shape,ok:=q.e.memoryShape(id);actual,ok2:=q.p.Types[id].Go.Underlying().(*types.Struct)
        canonical,ok3:=shape.Go.Underlying().(*types.Struct)
        if !ok||!ok2||!ok3||shape.Kind!=IRTypeStruct||actual.NumFields()!=len(shape.Fields)||canonical.NumFields()!=len(shape.Fields)||
            !types.Identical(actual,canonical){return fail()}
        file,sha,start,end,decl,e:=q.checkedRecordSource(id,budget);if e!=nil{return "",nil,e}
        goText,e:=budget.typeText(q.p.Types[id].Go);if e!=nil{return "",nil,e}
        record:=typedIRFocusedRootCutRecord{Type:id,GoType:goText,GoFile:file,GoSHA256:sha,GoStart:start,GoEnd:end,DeclarationSHA256:decl,RustName:q.e.memoryRecordName(id),
            Disposition:"root_field_projection",Fields:[]typedIRFocusedRootCutField{}}
        if q.full[id]{record.Disposition="complete_checked_data_record"}else if len(q.fields[id])==0&&len(shape.Fields)!=0{record.Disposition="opaque_cut_only"}
        var one strings.Builder
        fmt.Fprintf(&one,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s {\n",record.RustName)
        for j,field:=range shape.Fields{
            actualField,checkedField:=actual.Field(j),canonical.Field(j)
            if field.Go!=checkedField||field.Name!=checkedField.Name()||field.Embedded!=checkedField.Embedded()||field.Tag!=canonical.Tag(j)||
                actualField.Name()!=checkedField.Name()||actualField.Embedded()!=checkedField.Embedded()||actual.Tag(j)!=canonical.Tag(j)||
                field.Type==0||int(field.Type)>=len(q.p.Types)||!types.Identical(q.p.Types[field.Type].Go,actualField.Type())||
                !types.Identical(actualField.Type(),checkedField.Type()){return fail()}
            display,e:=budget.typeText(actualField.Type());if e!=nil{return "",nil,e}
            item:=typedIRFocusedRootCutField{Ordinal:j,GoName:actualField.Name(),GoType:display,Disposition:"omitted_nonobserved"}
            if q.fields[id][j]{
                item.Disposition="root_projected";if q.full[id]{item.Disposition="complete_checked_data"}
                item.RustName=q.e.memoryFieldName(j,field.Name)
                item.RustType,e=q.e.rustType(field.Type);if e!=nil{return "",nil,e}
                fmt.Fprintf(&one,"    pub %s: %s,\n",item.RustName,item.RustType)
            }
            if e=budget.spendReceipt(1,item.GoName,item.GoType,item.RustName,item.RustType,item.Disposition);e!=nil{return "",nil,e}
            record.Fields=append(record.Fields,item)
        }
        one.WriteString("}\n")
        record.RustSHA256=externalSHA([]byte(one.String()))
        if raw.Len()+one.Len()+1>96<<10{return fail()}
        if e=budget.spendReceipt(1,record.GoType,record.GoFile,record.GoSHA256,record.DeclarationSHA256,record.RustName,record.RustSHA256,one.String());e!=nil{return "",nil,e}
        raw.WriteString(one.String());raw.WriteByte('\n')
        rows=append(rows,record)
    }
    return raw.String(),rows,nil
}

// Recheck the actual source declaration under the same remaining budget
// as the completed root render. A budget refusal is not a source mismatch.
func typedIRFocusedRootCutFinalDeclaration(l *typedIRLoader,root *typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)error{
    fail:=func(reason string)error{return fmt.Errorf("unproved private root-cut Rust fragment: %s",reason)}
    if l==nil||root==nil||root.owner==nil||budget==nil{return fail("same final physical original root declaration")}
    if err:=budget.spendHash(len(root.raw.raw));err!=nil{return err}
    againFileSHA:=externalSHA(root.raw.raw)
    if againFileSHA!=root.fileSHA{return fail("same final physical original root file")}
    again,err:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(l,root.owner,root.file,root.raw,root.decl,root.owner.ImportPath,
        againFileSHA,budget.spendHash,budget.typeText)
    if err!=nil{return err}
    if again!=root.row{return fail("same final physical original root declaration")}
    return nil
}

func typedIREmitFocusedRootCutFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget,selectedRows ...map[string]typedIRSelectedListPackage)(*typedIRFocusedRootCutFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedRootCutFragmentReceipt,error){return nil,fmt.Errorf("unproved private root-cut Rust fragment: %s",reason)}
    iterationMode:=typedIRFocusedRootCutIterationCandidate(plan,local)
    structuredMode:=typedIRFocusedRootCutStructuredCandidate(plan,local)
    tupleMode:=!structuredMode&&typedIRFocusedRootCutCountedTupleCandidate(plan,local)
    compoundMode:=typedIRFocusedRootCutCompoundBooleanCandidate(plan,local)
    if !structuredMode&&(plan!=nil&&plan.structured||local!=nil&&local.Structured!=nil){return fail("checked structured counted tuple is private local IR only")}
    if !iterationMode&&!tupleMode&&!structuredMode&&(plan!=nil&&len(plan.loops)!=0||local!=nil&&len(local.Loops)!=0){return fail("checked root loop control is private local IR only")}
    if !iterationMode&&(plan!=nil&&len(plan.callbacks)!=0||local!=nil&&len(local.CallbackCalls)!=0){return fail("checked caller-owned callbacks are private local IR only")}
    if !compoundMode&&!structuredMode&&(plan!=nil&&len(plan.bytesEqual)!=0||local!=nil&&len(local.BytesEqualCalls)!=0){return fail("checked canonical bytes.Equal calls are private local IR only")}
    if !iterationMode&&!tupleMode&&!structuredMode&&(plan!=nil&&len(plan.sameOwnerErrorReads)!=0||local!=nil&&len(local.SameOwnerErrorReads)!=0){return fail("checked same-owner error reads are private local IR only")}
    metadataMode:=plan!=nil&&local!=nil&&plan.metadata!=nil&&local.Metadata!=nil
    if !metadataMode&&(plan!=nil&&plan.metadata!=nil||local!=nil&&local.Metadata!=nil){return fail("different exact readonly metadata source and physical receipt")}
    callerMode:=plan!=nil&&local!=nil&&f!=nil&&len(plan.scalarReads)>0&&len(local.ScalarReads)>0&&typedIRArchiveRootCutSliceArgumentCount(plan)>0&&local.SliceArgumentViews>0&&len(f.Results)>0
    if !callerMode&&(plan!=nil&&len(plan.scalarReads)!=0||local!=nil&&len(local.ScalarReads)!=0){return fail("checked imported scalar reads are private local IR only")}
    if !callerMode&&!iterationMode&&(typedIRArchiveRootCutSliceArgumentCount(plan)!=0||local!=nil&&local.SliceArgumentViews!=0){return fail("checked slice-view cut arguments are private local IR only")}
    if l==nil||p==nil||l.c!=p.Compiler||p.IntBits!=64||b==nil||b.Program!=p||f==nil||plan==nil||local==nil||budget==nil||
        !plan.matchesGraph(b.Graph,plan.root)||local.Status!="local_ir_checked"||local.Declaration==nil||*local.Declaration!=plan.root.row||
        local.StartupExpanded||local.EmissionAuthority||local.ProviderAuthority||len(p.Functions)!=1||p.Functions[0]!=f||
        p.Entry!=0||len(p.InitPackages)!=0||p.manualPlan!=nil||p.externalPlan!=nil||p.archiveSource!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||f.Receiver==0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        local.Instructions<=0||local.Blocks!=len(f.Blocks)-1||local.Places!=len(f.Places)-1||local.Values!=len(f.Values)-1{return fail("exact actual verified non-startup root")}
    if err:=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    if metadataMode{
        if callerMode{return fail("unproved mixed metadata and imported caller state")}
        if err:=typedIRArchiveRootMetadataEmissionRejoin(l,selectedRows,entries,p,b,f,plan,local,budget);err!=nil{return nil,err}
    }
    var namedErrorResult *typedIRFocusedRootCutNamedErrorResult
    var callerState *typedIRFocusedRootCutCallerStateProof
    var iteration *typedIRFocusedRootCutIterationProof
    var countedTuple *typedIRFocusedRootCutCountedTupleProof
    var compoundBoolean *typedIRFocusedRootCutCompoundBooleanProof
    var structured *typedIRFocusedRootCutStructuredProof
    if structuredMode{
        if callerMode||metadataMode||iterationMode||tupleMode||compoundMode{return fail("different mixed private structured counted tuple authority")}
        var e error
        structured,e=typedIRFocusedRootCutStructuredRejoin(l,selectedRows,entries,physical,p,b,f,plan,local,budget)
        if e!=nil{return nil,e}
    }
    if compoundMode{
        if callerMode||metadataMode||iterationMode||tupleMode{return fail("different mixed private compound boolean authority")}
        var e error
        compoundBoolean,e=typedIRFocusedRootCutCompoundBooleanRejoin(l,selectedRows,entries,p,b,f,plan,local,budget)
        if e!=nil{return nil,e}
    }
    if tupleMode{
        if callerMode||metadataMode||iterationMode{return fail("different mixed private counted tuple authority")}
        var e error
        countedTuple,e=typedIRFocusedRootCutCountedTupleRejoin(l,entries,physical,p,b,f,plan,local,budget)
        if e!=nil{return nil,e}
    }
    if iterationMode{
        if callerMode||metadataMode{return fail("different mixed private iteration authority")}
        var e error
        iteration,e=typedIRFocusedRootCutIterationRejoin(l,entries,physical,p,b,f,plan,local,budget)
        if e!=nil{return nil,e}
    }
    if callerMode{
        parents:=typedIRArchiveRootCutParents(plan.root.decl.Body);cached:=map[*types.Var]typedIRRootCutImportedScalarDecl{}
        for expr,row:=range plan.scalarReads{
            actual,e:=typedIRArchiveRootCutScalarReadSource(l,entries,physical,plan.root,expr,parents,cached,budget);if e!=nil{return nil,e}
            if actual!=row{return fail("different actual rechecked live scalar source")}
        }
        if len(plan.errorReads)!=0||len(plan.readIndexes)!=0||plan.alias!=nil{return fail("unproved mixed caller state")}
        exact,e:=plan.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
        if exact==nil||!reflect.DeepEqual(exact,local){return fail("different exact rejoined private caller-state root IR")}
        callerState,e=typedIRFocusedRootCutCallerStateSource(p,f,plan,local);if e!=nil{return nil,e}
        namedErrorResult,e=typedIRFocusedRootCutNamedErrorReturnProof(p,f,plan,local,budget,callerState.Error);if e!=nil{return nil,e}
    }
    extended:=len(plan.readIndexes)!=0||len(plan.errorReads)!=0||len(f.Results)!=0
    if extended&&!callerMode&&!metadataMode&&!iterationMode&&!tupleMode&&!compoundMode&&!structuredMode{
        // Exact source/ordinary physical IR is freshly independently
        // rejoined under the same bounded budget before any emission.
        if len(plan.readIndexes)==0||len(plan.errorReads)==0||len(f.Results)==0{return fail("additional checked root reads are private structural IR only; emission requires independent admission")}
        parents:=typedIRArchiveRootCutParents(plan.root.decl.Body)
        cached:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{}
        for expr:=range plan.readIndexes{
            if !typedIRArchiveRootCutReadIndexSource(plan.root.owner.Info,expr,parents){return fail("different actual checked direct read index source")}
        }
        for expr,row:=range plan.errorReads{
            actual,e:=typedIRArchiveRootCutErrorSourceFor(l,entries,physical,plan.root,expr,parents,budget,cached)
            if e!=nil{return nil,e}
            if actual!=row{return fail("different actual rechecked imported error declaration and use")}
        }
        exact,e:=plan.verifiedIR(p,b,f,budget)
        if e!=nil{return nil,e}
        if exact==nil||!reflect.DeepEqual(exact,local){return fail("different exact rejoined private structural root IR")}
        namedErrorResult,e=typedIRFocusedRootCutNamedErrorReturnProof(p,f,plan,local,budget)
        if e!=nil{return fail("additional checked root reads are private structural IR only: "+e.Error())}
    }
    writes,err:=typedIRFocusedRootCutWrites(p,f,plan,local);if err!=nil{return nil,err}
    if metadataMode&&len(writes)!=0{return fail("readonly metadata cannot write projected storage")}
    r:=&typedIRFocusedRootCutFragment{p:p,f:f,cutCalls:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},
        methodRefs:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},original:map[typedIRFocusedRootCutSite]IRInstr{},
        panicSites:map[typedIRFocusedRootCutSite]bool{},errorNilSites:map[typedIRFocusedRootCutSite]bool{},errorReadSites:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutErrorReadABI{},errors:map[IRTypeID]bool{},
        rendered:map[typedIRFocusedRootCutSite]bool{},callerState:callerState,iteration:iteration,countedTuple:countedTuple,compoundBoolean:compoundBoolean,structured:structured,scalarReadSites:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutScalarABI{}}
    e:=irRustEmitter{p:p,fn:f,focusedRootCutFragment:r}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
    val:=func(id IRValueID)IRTypeID{if id==0||int(id)>=len(f.Values){return 0};return f.Values[id].Type}
    if !metadataMode{for i,row:=range p.Types{if i!=0&&row.Go!=nil&&types.Identical(row.Go,types.Universe.Lookup("error").Type()){r.errors[IRTypeID(i)]=true}}}
    abi:=func(id IRTypeID)(typedIRFocusedMethodFragmentABI,error){
        if typ(id)==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing exact cut type")}
        goText,err:=budget.typeText(typ(id));if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        rt,err:=e.rustType(id);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        if err=budget.spendReceipt(0,goText,rt);err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    q:=&typedIRFocusedRootCutTypeProjection{l:l,p:p,f:f,e:e,entries:entries,physical:physical,fields:map[IRTypeID]map[int]bool{},
        full:map[IRTypeID]bool{},opaqueAllowed:map[IRTypeID]bool{},seen:map[IRTypeID]uint8{},records:map[IRTypeID]bool{},owners:map[*types.Package]bool{}}
    if callerState!=nil{for _,row:=range callerState.OpaquePointers{q.opaqueAllowed[row.Pointee]=true}}
    if structured!=nil&&plan.structuredContinue{
        if id:=typedIRFocusedRootCutUnusedReceiver(p,b,f,plan.root.owner.Info);id!=0{q.full[id]=true}
    }
    for _,field:=range local.Fields{
        if field.Place==0||int(field.Place)>=len(f.Places){return fail("actual field place")}
        pl:=f.Places[field.Place]
        if pl.Kind!=IRPlaceField||pl.Parent!=field.Parent||pl.Parent==0||int(pl.Parent)>=len(f.Places)||len(pl.Field)!=1||pl.Field[0]!=field.Ordinal{return fail("exact actual field projection")}
        parent:=f.Places[pl.Parent].Type
        if q.fields[parent]==nil{q.fields[parent]=map[int]bool{}}
        q.fields[parent][field.Ordinal]=true
    }
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        for _,v:=range i.Results{points[v]=typedIRArchiveRootCutProducer{op:i,block:block.ID,index:j}}
    }}
    copyOp:=func(i IRInstr)IRInstr{
        i.Inputs=append([]IRValueID{},i.Inputs...)
        if len(i.Inputs)==0{i.Inputs=nil}
        i.Results=append([]IRValueID{},i.Results...)
        if len(i.Results)==0{i.Results=nil}
        i.Places=append([]IRPlaceID{},i.Places...)
        if len(i.Places)==0{i.Places=nil}
        i.FieldPath=append([]int{},i.FieldPath...)
        if len(i.FieldPath)==0{i.FieldPath=nil}
        return i
    }
    // Preserve nil versus allocated empty operand vectors exactly when
    // taking the physical copy. Reflect equality then checks the actual
    // instruction at ordinary rendering time.
    copyOpExact:=func(i IRInstr)IRInstr{
        x:=copyOp(i)
        if i.Inputs!=nil&&len(i.Inputs)==0{x.Inputs=[]IRValueID{}}
        if i.Results!=nil&&len(i.Results)==0{x.Results=[]IRValueID{}}
        if i.Places!=nil&&len(i.Places)==0{x.Places=[]IRPlaceID{}}
        if i.FieldPath!=nil&&len(i.FieldPath)==0{x.FieldPath=[]int{}}
        return x
    }
    if compoundBoolean!=nil||structured!=nil&&structured.source!=nil{
        var row typedIRArchiveRootCutBytesEqualRow
        if compoundBoolean!=nil{row=compoundBoolean.receipt.Stock}else{row=structured.stock}
        site:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
        if site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index>=len(f.Blocks[site.block].Instrs){return fail("actual compound stock coordinates")}
        op:=f.Blocks[site.block].Instrs[site.index]
        if op.Op!=IRCall||op.Symbol!=row.Symbol||op.Instance!=row.Instance||!reflect.DeepEqual(op.Inputs,row.Inputs)||len(op.Results)!=1||op.Results[0]!=row.Result{return fail("exact canonical compound stock instruction")}
        r.original[site]=copyOpExact(op)
    }
    if iteration!=nil{for site,row:=range iteration.callbacks{
        if site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index>=len(f.Blocks[site.block].Instrs)||row.Block!=site.block||row.Instruction!=site.index{return fail("exact caller-owned callback site coordinate")}
        r.original[site]=copyOpExact(f.Blocks[site.block].Instrs[site.index])
    }}
    metadataCount:=0
    if metadataMode{
        binding,e:=typedIRFocusedRootCutMetadataBinding(e,plan,local,points,abi,copyOpExact,budget);if e!=nil{return nil,e}
        r.metadata=binding;q.opaqueMetadata=binding;metadataCount=1
    }
    distinct:=map[IRSymbolID]typedIRFocusedRootCutABI{}
    for _,row:=range local.Calls{
        if row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||row.Block==0||int(row.Block)>=len(f.Blocks)||
            row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("exact actual cut physical coordinates")}
        target,ok:=p.Symbols[row.Symbol].Object.(*types.Func)
        if !ok||plan.targets[target]==nil||plan.targets[target].row!=row.Declaration||p.Function(row.Symbol)!=nil{return fail("exact checked unexpanded cut symbol")}
        sig:=target.Type().(*types.Signature)
        cut:=typedIRFocusedRootCutABI{Declaration:row.Declaration,Instance:row.Instance,Symbol:row.Symbol,RustName:fmt.Sprintf("cut_%d",row.Symbol),
            Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
        site:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
        op:=f.Blocks[site.block].Instrs[site.index]
        if op.Op!=IRCall||!slices.Equal(op.Inputs,row.Inputs)||!slices.Equal(op.Results,row.Results){return fail("same actual cut physical invocation")}
        if sig.Recv()!=nil{
            if row.MethodValue==0||row.ReceiverValue==0||!types.Identical(typ(val(row.ReceiverValue)),sig.Recv().Type()){return fail("actual checked cut receiver")}
            receiver,err:=abi(val(row.ReceiverValue));if err!=nil{return nil,err};cut.Receiver=&receiver
            receiverShape,ok:=e.memoryShape(val(row.ReceiverValue));if !ok||receiverShape.Kind!=IRTypePointer{return fail("bounded checked pointer cut receiver")}
            q.opaqueAllowed[receiverShape.Elem]=true
            if typedIRFocusedRootCutSmallData(typ(receiverShape.Elem)){q.full[receiverShape.Elem]=true}
            point,ok:=points[row.MethodValue]
            if !ok||point.op.Op!=IRMethodRef||point.op.Symbol!=row.Symbol||point.op.Instance!=row.Instance||len(point.op.Inputs)!=1||
                point.op.Inputs[0]!=row.ReceiverValue||op.Callee!=row.MethodValue{return fail("exact actual sampled cut callable")}
            msite:=typedIRFocusedRootCutSite{point.block,point.index}
            if _,exists:=r.methodRefs[msite];exists{return fail("unique actual sampled cut method")}
            // Complete ABI is installed below once actual parameters
            // and results have been projected.
            r.original[msite]=copyOpExact(point.op)
            r.methodRefs[msite]=typedIRFocusedRootCutBinding{abi:cut,target:target}
        }else if row.MethodValue!=0||row.ReceiverValue!=0||op.Symbol!=row.Symbol||op.Instance!=row.Instance{return fail("exact checked direct cut")}
        if sig.Params().Len()!=len(row.Inputs)||sig.Results().Len()!=len(row.Results){return fail("exact actual cut arity")}
        for j,v:=range row.Inputs{
            id:=val(v)
            if !types.Identical(typ(id),sig.Params().At(j).Type())||r.errors[id]{return fail("exact supported cut parameter")}
            if callerState!=nil&&typedIRFocusedRootCutSmallData(typ(id)){if e:=q.demand(id,true);e!=nil{return nil,e}}
            item,err:=abi(id);if err!=nil{return nil,err};cut.Params=append(cut.Params,item)
        }
        for j,v:=range row.Results{
            id:=val(v);if !types.Identical(typ(id),sig.Results().At(j).Type()){return fail("exact actual cut result")}
            if callerState!=nil&&typedIRFocusedRootCutSmallData(typ(id)){if e:=q.demand(id,true);e!=nil{return nil,e}}
            item,err:=abi(id);if err!=nil{return nil,err};cut.Results=append(cut.Results,item)
        }
        binding:=typedIRFocusedRootCutBinding{abi:cut,target:target}
        if row.MethodValue!=0{point:=points[row.MethodValue];r.methodRefs[typedIRFocusedRootCutSite{point.block,point.index}]=binding}
        if _,exists:=r.cutCalls[site];exists{return fail("unique actual cut invocation")}
        r.cutCalls[site]=binding;r.original[site]=copyOpExact(op)
        if prior,known:=distinct[row.Symbol];known{
            count:=prior.Calls;prior.Calls=0
            if !reflect.DeepEqual(prior,cut){return fail("same checked cut ABI at every site")}
            cut.Calls=count+1
        }else{cut.Calls=1}
        distinct[row.Symbol]=cut
    }
    stockCount:=0
    if compoundBoolean!=nil||structured!=nil&&structured.source!=nil{
        var src *typedIRArchiveRootCutBytesEqualSource
        if compoundBoolean!=nil{src=compoundBoolean.source}else{src=structured.source}
        if src==nil||src.fn==nil{return fail("exact canonical stock target roster")}
        target,found:=plan.targets[src.fn];if !found||target!=nil{return fail("exact canonical opaque stock target")}
        stockCount=1
    }
    if len(distinct)+metadataCount+stockCount!=len(plan.targets)||len(r.cutCalls)!=len(local.Calls)+metadataCount{return fail("complete actual unexpanded cut ABI roster")}
    distinctReads:=map[IRSymbolID]typedIRFocusedRootCutErrorReadABI{}
    readRows:=local.ErrorReads
    sameOwnerRead:=iteration!=nil||countedTuple!=nil||structured!=nil
    if sameOwnerRead{readRows=local.SameOwnerErrorReads}
    if namedErrorResult!=nil&&!callerMode||sameOwnerRead{
        for _,row:=range readRows{
            if row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||row.Place==0||int(row.Place)>=len(f.Places)||
                row.Block==0||int(row.Block)>=len(f.Blocks)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("exact actual imported error-read cut coordinates")}
            site:=typedIRFocusedRootCutSite{row.Block,row.Instruction};op:=f.Blocks[site.block].Instrs[site.index]
            symbol:=p.Symbols[row.Symbol];pl:=f.Places[row.Place]
            object,ok:=symbol.Object.(*types.Var)
            if !ok||object.Pkg()==nil||object.Pkg().Path()!=row.Declaration.Package||object.Name()!=row.Declaration.Name||!symbol.Global||symbol.External==sameOwnerRead||
                sameOwnerRead&&(symbol.Package!=f.Package||p.symbolIDs[object]!=row.Symbol)||pl.Kind!=IRPlaceSymbol||pl.Symbol!=row.Symbol||op.Op!=IRLoad||len(op.Places)!=1||op.Places[0]!=row.Place||
                len(op.Results)!=1||op.Results[0]!=row.Value||!r.errors[val(row.Value)]{return fail("exact actual independently checked imported error read")}
            result,e:=abi(val(row.Value));if e!=nil{return nil,e}
            item:=typedIRFocusedRootCutErrorReadABI{Declaration:row.Declaration,Symbol:row.Symbol,RustName:fmt.Sprintf("read_error_%d",row.Symbol),
                Result:result,NeedsIndependentImplementation:true}
            if _,exists:=r.errorReadSites[site];exists{return fail("duplicate actual imported error-read site")}
            if prior,ok:=distinctReads[row.Symbol];ok{
                count:=prior.Calls;prior.Calls=0
                if prior!=item{return fail("different actual repeated imported error read ABI")}
                item.Calls=count+1
            }else{item.Calls=1}
            distinctReads[row.Symbol]=item
            r.errorReadSites[site]=item;r.original[site]=copyOpExact(op)
            if e=budget.spendReceipt(1,item.Declaration.Package,item.Declaration.Name,item.RustName,item.Result.GoType,item.Result.RustType);e!=nil{return nil,e}
        }
        if len(r.errorReadSites)!=len(readRows)||len(r.errorReadSites)==0{return fail("incomplete actual imported error-read cut site roster")}
    }else if len(local.ErrorReads)!=0||len(local.ReadIndexes)!=0{return fail("unadmitted extra structural read receipt")}
    if callerState!=nil{
        distinctScalars:=map[IRSymbolID]typedIRFocusedRootCutScalarABI{}
        for _,row:=range callerState.ScalarSites{
            if row.Block==0||int(row.Block)>=len(f.Blocks)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs)||row.Symbol==0||int(row.Symbol)>=len(p.Symbols){return fail("actual scalar read coordinate")}
            site:=typedIRFocusedRootCutSite{row.Block,row.Instruction};op:=f.Blocks[site.block].Instrs[site.index]
            if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=row.Value||len(op.Places)!=1||op.Places[0]!=row.Place||!p.Symbols[row.Symbol].Global||!p.Symbols[row.Symbol].External{return fail("exact actual caller scalar load")}
            typ,err:=abi(val(row.Value));if err!=nil{return nil,err}
            item:=typedIRFocusedRootCutScalarABI{Declaration:row,Symbol:row.Symbol,RustName:fmt.Sprintf("read_scalar_%d",row.Symbol),Result:typ,Calls:1,NeedsIndependentImplementation:true}
            if prior,ok:=distinctScalars[row.Symbol];ok{
                if prior.Result!=item.Result{return fail("different actual repeated scalar read ABI")};item=prior;item.Calls++
            }
            if _,found:=r.scalarReadSites[site];found{return fail("duplicate actual scalar read")}
            distinctScalars[row.Symbol]=item;r.scalarReadSites[site]=item;r.original[site]=copyOpExact(op)
        }
        ids:=[]IRSymbolID{};for id:=range distinctScalars{ids=append(ids,id)};sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
        for _,id:=range ids{callerState.Scalars=append(callerState.Scalars,distinctScalars[id])}
        if len(r.scalarReadSites)!=len(local.ScalarReads){return fail("complete actual caller scalar reads")}
    }
    // Only nilness of canonical error can cross this private type
    // boundary. No general error identity, boxing, method dispatch,
    // nonnil formatting, or source error implementation is supplied.
    for _,block:=range f.Blocks[1:]{
        for _,v:=range block.Term.Inputs{if r.errors[val(v)]&&(iteration==nil||iteration.returns[block.ID]!=v)&&(countedTuple==nil||countedTuple.returns[block.ID]!=v)&&(structured==nil||structured.returns[block.ID]!=v){return fail("canonical error escaped the private frame")}}
        // Named error returns have no Term.Inputs. Their complete actual
        // nil/read result slot flow is separately authenticated above.
        for j,i:=range block.Instrs{
            site:=typedIRFocusedRootCutSite{block.ID,j}
            if i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("panic"){
                if len(i.Inputs)!=1||len(i.Results)!=0||len(i.Places)!=0||i.Callee!=0||
                    !(types.Identical(typ(val(i.Inputs[0])),types.Typ[types.String])||types.Identical(typ(val(i.Inputs[0])),types.Typ[types.UntypedString])){
                    return fail("unproved explicit private panic edge")
                }
                r.panicSites[site]=true;r.original[site]=copyOpExact(i)
            }
            for _,v:=range i.Inputs{if r.errors[val(v)]{
                if countedTuple!=nil||structured!=nil{return fail("unproved counted tuple error input")}
                if iteration!=nil&&iteration.consumes[site]!=v{return fail("unproved exact iteration error input")}
                switch i.Op{
                case IRStore:
                case IRIsNil:
                    if len(i.Inputs)!=1||len(i.Results)!=1||(i.Token!=token.EQL&&i.Token!=token.NEQ){return fail("different exact private error nilness operator")}
                    r.errorNilSites[site]=true;r.original[site]=copyOpExact(i)
                default:return fail("unproved canonical error use in private root")
                }
            }}
            for _,v:=range i.Results{if r.errors[val(v)]{
                if structured!=nil{if structured.produces[site]!=v{return fail("unproved exact structured error producer")};continue}
                if countedTuple!=nil{if countedTuple.produces[site]!=v{return fail("unproved exact counted tuple error producer")};continue}
                if iteration!=nil{if iteration.produces[site]!=v{return fail("unproved exact iteration error producer")};continue}
                switch i.Op{
                case IRZero:
                case IRLoad:if namedErrorResult!=nil{if _,ok:=r.errorReadSites[site];!ok{
                    caller:=callerState!=nil&&((block.ID==callerState.Error.CutBlock&&j==callerState.Error.GuardLoadInstruction)||(block.ID==callerState.Error.ReturnBlock&&j==callerState.Error.ReturnLoadInstruction))
                    if !caller{return fail("unproved actual named error read producer")}
                }}
                case IRCall:if _,ok:=r.cutCalls[site];!ok{return fail("unproved canonical error source")}
                default:return fail("unproved canonical error producer")
                }
            }}
        }
    }
    if err=q.demandEqualityFields(f);err!=nil{return nil,err}
    // Only demanded types/actual projected fields are rendered. The
    // full checker/IR type graph remains unchanged and is not claimed
    // to be a compilable or ABI-compatible Go memory image.
    for _,v:=range f.Values[1:]{
        shape,ok:=e.memoryShape(v.Type)
        if !ok{return fail("actual typed value shape")}
        if shape.Kind==IRTypeStruct{q.full[v.Type]=true}
    }
    for _,id:=range append(append(append([]IRSymbolID{f.Receiver},f.Params...),f.Results...),f.Locals...){
        if id==0||int(id)>=len(p.Symbols){return fail("actual root storage symbol")}
        if err=q.demand(p.Symbols[id].Type,false);err!=nil{return nil,err}
    }
    for _,v:=range f.Values[1:]{if err=q.demand(v.Type,q.full[v.Type]);err!=nil{return nil,err}}
    for _,pl:=range f.Places[1:]{if err=q.demand(pl.Type,false);err!=nil{return nil,err}}
    if err=q.demand(f.Signature,false);err!=nil{return nil,err}
    typesRust,records,err:=q.renderRecords(budget);if err!=nil{return nil,err}
    if metadataMode{
        id:=r.metadata.OpaquePointee
        if q.seen[id]!=1||q.records[id]||q.full[id]||len(q.fields[id])!=0||!r.metadata.matchesPointee(p,id){return fail("exact caller-owned opaque token without any field or whole layout")}
        token:=r.metadata.tokenSource();if externalSHA([]byte(token))!=r.metadata.OpaqueRustSHA256||len(typesRust)+len(token)>96<<10{return fail("same exact opaque Rust identity token")}
        typesRust+=token
    }
    receiverABI,err:=abi(p.Symbols[f.Receiver].Type);if err!=nil{return nil,err}
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{item,e:=abi(p.Symbols[id].Type);if e!=nil{return nil,e};params=append(params,item)}
    for _,id:=range f.Results{item,e:=abi(p.Symbols[id].Type);if e!=nil{return nil,e};results=append(results,item)}
    var trait strings.Builder
    // This is an explicit nilness-only private carrier, not a Go error
    // object or dynamic interface implementation. A later cut must
    // independently qualify any actual source-error behavior.
    if !r.realErrorCarrier()&&!metadataMode{trait.WriteString("#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n")}
    trait.WriteString("pub trait RootCuts: 'static {\n")
    ids:=[]IRSymbolID{};for id:=range distinct{ids=append(ids,id)}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    cuts:=[]typedIRFocusedRootCutABI{}
    for _,id:=range ids{
        cut:=distinct[id]
        args,rets:=[]string{},[]string{}
        if cut.Receiver!=nil{args=append(args,"receiver: "+cut.Receiver.RustType)}
        for j,arg:=range cut.Params{args=append(args,fmt.Sprintf("arg_%d: %s",j,arg.RustType))}
        for _,ret:=range cut.Results{rets=append(rets,ret.RustType)}
        fmt.Fprintf(&trait,"    fn %s(%s) -> %s;\n",cut.RustName,strings.Join(args,", "),irResultType(rets))
        cuts=append(cuts,cut)
    }
    errorIDs:=[]IRSymbolID{};for id:=range distinctReads{errorIDs=append(errorIDs,id)}
    sort.Slice(errorIDs,func(i,j int)bool{return errorIDs[i]<errorIDs[j]})
    errorCuts:=[]typedIRFocusedRootCutErrorReadABI{}
    for _,id:=range errorIDs{row:=distinctReads[id];fmt.Fprintf(&trait,"    fn %s() -> %s;\n",row.RustName,row.Result.RustType);errorCuts=append(errorCuts,row)}
    if callerState!=nil{for _,row:=range callerState.Scalars{fmt.Fprintf(&trait,"    fn %s() -> %s;\n",row.RustName,row.Result.RustType)}}
    if metadataMode{fmt.Fprintf(&trait,"    fn %s(receiver: %s) -> %s;\n",r.metadata.RustName,r.metadata.Receiver.RustType,r.metadata.Result.RustType)}
    trait.WriteString("}\n")
    rendered,err:=typedIRFocusedRootCutRenderChecked(e,f,namedErrorResult,func()(string,error){return e.function(f)})
    if err!=nil{return nil,err}
    raw:=rendered.Rust
    if err:=typedIRFocusedRootCutFinalDeclaration(l,plan.root,budget);err!=nil{return nil,err}
    if metadataMode{if err:=typedIRArchiveRootMetadataEmissionRejoin(l,selectedRows,entries,p,b,f,plan,local,budget);err!=nil{return nil,err}}
    if iteration!=nil{current,e:=typedIRFocusedRootCutIterationRejoin(l,entries,physical,p,b,f,plan,local,budget);if e!=nil{return nil,e};if !reflect.DeepEqual(current,iteration){return fail("different rejoined iteration source and IR after rendering")}}
    if countedTuple!=nil{current,e:=typedIRFocusedRootCutCountedTupleRejoin(l,entries,physical,p,b,f,plan,local,budget);if e!=nil{return nil,e};if !reflect.DeepEqual(current,countedTuple){return fail("different rejoined counted tuple source and IR after rendering")}}
    if compoundBoolean!=nil{current,e:=typedIRFocusedRootCutCompoundBooleanRejoin(l,selectedRows,entries,p,b,f,plan,local,budget);if e!=nil{return nil,e};if !reflect.DeepEqual(current,compoundBoolean){return fail("different exact rejoined compound boolean source/IR after rendering")}}
    if structured!=nil{current,e:=typedIRFocusedRootCutStructuredRejoin(l,selectedRows,entries,physical,p,b,f,plan,local,budget);if e!=nil{return nil,e};if !reflect.DeepEqual(current,structured){return fail("different exact rejoined structured source/IR after rendering")}}
    // Explicitly bind only the ordinary runtime modules actually
    // referenced by generated body, projected types and trait.
    combined,err:=typedIRRustCodeOnly(raw+typesRust+trait.String());if err!=nil{return fail("different lexical private root source")}
    assets:=[]typedIRFocusedMethodFragmentAsset{}
    needed:=map[string]bool{}
    for at:=0;;{
        j:=strings.Index(combined[at:],"crate::");if j<0{break}
        at+=j+len("crate::");tail:=combined[at:];end:=strings.Index(tail,"::");if end<0{return fail("actual generated module reference")}
        module:=tail[:end]
        switch module{
        case "go_memory_types","go_root_cut_abi":
        case "go_memory","go_callable","typed_ir_runtime":needed[module]=true
        case "go_interface":if !r.realErrorCarrier(){return fail("unadmitted canonical error identity")};needed[module]=true
        default:return fail("unproved private generated module "+module)
        }
        at+=end+2
    }
    if needed["go_memory"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))})}
    if needed["go_callable"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"go_callable.rs",SHA256:externalSHA(typedIRCallableRuntime())})}
    if needed["typed_ir_runtime"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"typed_ir_runtime.rs",SHA256:externalSHA([]byte(typedIRRustRuntime))})}
    var callerRuntime []typedIRFocusedRootObservationRuntimeSource
    if r.realErrorCarrier(){
        // Receiverless direct cuts do not necessarily sample a callable.
        // Interface transport needs the interface/memory carrier, while
        // callable is selected by the same actual generated lexical census.
        if !needed["go_interface"]||!needed["go_memory"]||!needed["go_callable"]&&(structured==nil||!plan.structuredContinue){return fail("missing canonical caller runtime")}
        formatter,e:=typedIRFmtRuntimeAssets(l.c);if e!=nil{return nil,e}
        runtime:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),"typed_ir_runtime.rs":[]byte(typedIRRustRuntime),"go_interface.rs":typedIRInterfaceRuntime,"go_interface_std.rs":typedIRInterfaceStdRuntime,"go_fmt_scalar.rs":formatter}
        for _,path:=range []string{"go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:path,SHA256:externalSHA(runtime[path])})}
        for _,item:=range assets{data:=runtime[item.Path];if len(data)==0||len(data)>512<<10||externalSHA(data)!=item.SHA256{return fail("different actual caller runtime")};if !needed["go_callable"]&&strings.Contains(string(data),"go_callable"){return fail("unproved omitted canonical callable runtime dependency")};if e:=budget.spendReceipt(0,string(data));e!=nil{return nil,e};callerRuntime=append(callerRuntime,typedIRFocusedRootObservationRuntimeSource{Path:item.Path,SHA256:item.SHA256,Source:string(data)})}
    }
    var metadataRuntime []typedIRFocusedRootObservationRuntimeSource
    if metadataMode{metadataRuntime,err=typedIRFocusedRootCutMetadataRuntime(assets,budget);if err!=nil{return nil,err}}
    if err=budget.spendReceipt(len(cuts)+len(records)+len(writes)+metadataCount,raw,typesRust,trait.String());err!=nil{return nil,err}
    rendered.Schema="go2rust-focused-root-cut-rust-fragment/v1"
    rendered.Status="fragment_rendered";rendered.Root=plan.root.row.ID;rendered.RustSymbol=e.unqualified(f.Symbol)
    rendered.TypesRust=typesRust;rendered.TypesRustSHA256=externalSHA([]byte(typesRust))
    rendered.CutTraitRust=trait.String();rendered.CutTraitSHA256=externalSHA([]byte(trait.String()))
    rendered.Receiver=receiverABI;rendered.Params=params;rendered.Results=results;rendered.Records=records
    rendered.Cuts=cuts;rendered.ErrorReadCuts=errorCuts;rendered.Writes=writes;rendered.RuntimeAssets=assets
    rendered.ExplicitUnsupportedPanicEdges=len(r.panicSites);rendered.ErrorNilnessOnly=len(r.errors)>0&&!r.realErrorCarrier();rendered.FullRootControl=true;rendered.CallerState=callerState;rendered.CallerRuntimeSources=callerRuntime
    if iteration!=nil{rendered.Iteration=&iteration.receipt}
    if countedTuple!=nil{rendered.CountedTuple=&countedTuple.receipt}
    if compoundBoolean!=nil{rendered.CompoundBoolean=&compoundBoolean.receipt}
    if structured!=nil{rendered.Structured=&structured.receipt}
    rendered.MetadataABI=r.metadata;rendered.MetadataRuntimeSources=metadataRuntime
    return rendered,nil
}

// The private rendering boundary constructs no source receipt until the
// actual sealed frame's emitted body passes all production postconditions.
// The internal renderer callback is explicit, not configurable by CLI or
// external input; tests may transform an actual rendered candidate here.
func typedIRFocusedRootCutRenderChecked(e irRustEmitter,f *IRFunction,named *typedIRFocusedRootCutNamedErrorResult,
    render func()(string,error))(*typedIRFocusedRootCutFragmentReceipt,error){
    fail:=func()(*typedIRFocusedRootCutFragmentReceipt,error){return nil,fmt.Errorf("unproved private root-cut Rust fragment: exact complete private root control and typed cut rendering")}
    r:=e.focusedRootCutFragment
    if r==nil||f==nil||e.fn!=f||!r.matches(e)||render==nil{return fail()}
    raw,err:=render();if err!=nil{return nil,err}
    if len(raw)==0||len(raw)>128<<10||!strings.HasPrefix(raw,"pub fn "+e.unqualified(f.Symbol)+"<Cut: crate::go_root_cut_abi::RootCuts>(")||
        len(r.rendered)!=r.expectedRendered(){return fail()}
    digest:=externalSHA([]byte(raw))
    if named!=nil{
        if named.InitialBlock==0||int(named.InitialBlock)>=len(f.Blocks)||named.InitialStore<0||
            named.InitialStore>=len(f.Blocks[named.InitialBlock].Instrs){return fail()}
        init:=f.Blocks[named.InitialBlock].Instrs[named.InitialStore]
        if init.Op!=IRStore||len(init.Inputs)!=1{return fail()}
        slots:=make([]string,len(f.Results));for j,id:=range f.Results{slots[j]=e.local(id)}
        if err:=typedIRFocusedRootCutRenderedErrorReturns(raw,digest,named,slots,init.Inputs[0],len(f.Blocks)-1);err!=nil{return nil,err}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    if r.metadata!=nil{
        if named!=nil||r.callerState!=nil||len(f.Results)!=1||len(f.Params)!=0{return fail()}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    if r.iteration!=nil{
        if named!=nil||r.callerState!=nil||r.metadata!=nil||len(f.Results)!=1{return fail()}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    if r.countedTuple!=nil{
        if named!=nil||r.callerState!=nil||r.metadata!=nil||r.iteration!=nil||len(f.Results)!=3{return fail()}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    if r.compoundBoolean!=nil{
        if named!=nil||r.callerState!=nil||r.metadata!=nil||r.iteration!=nil||r.countedTuple!=nil||len(f.Results)!=1{return fail()}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    if r.structured!=nil{
        if named!=nil||r.callerState!=nil||r.metadata!=nil||r.iteration!=nil||r.countedTuple!=nil||r.compoundBoolean!=nil||len(f.Results)!=3{return fail()}
        if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}
    }
    return &typedIRFocusedRootCutFragmentReceipt{Rust:raw,RustSHA256:digest,NamedErrorResult:named},nil
}

func typedIRObserveFocusedRootCutFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget,selectedRows ...map[string]typedIRSelectedListPackage)(out *typedIRFocusedRootCutFragmentReceipt){
    refuse:=func(reason string)*typedIRFocusedRootCutFragmentReceipt{
        root:="";if plan!=nil&&plan.root!=nil{root=plan.root.row.ID}
        return &typedIRFocusedRootCutFragmentReceipt{Schema:"go2rust-focused-root-cut-rust-fragment/v1",Root:root,Status:"refused",Failure:reason}
    }
    defer func(){if recover()!=nil{out=refuse("private root-cut Rust renderer interrupted")}}()
    receipt,err:=typedIREmitFocusedRootCutFragment(l,entries,physical,p,b,f,plan,local,budget,selectedRows...)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private root-cut Rust fragment")}
    return receipt
}
