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
    ScalarCutResult *typedIRFocusedRootCutScalarResult `json:"scalar_cut_result,omitempty"`
    GuardedBoolResult *typedIRFocusedRootCutGuardedResult `json:"guarded_bool_result,omitempty"`
    Writes []typedIRFocusedRootCutWrite `json:"writes,omitempty"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets,omitempty"`
    SelectedMapErrorABI *typedIRFocusedRootMapErrorABI `json:"selected_map_error_abi,omitempty"`
    SelectedMapRuntimeSources []typedIRFocusedClosureRuntimeSource `json:"selected_map_runtime_sources,omitempty"`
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
    selectedMap *typedIRFocusedRootMapRenderScope
}

func (r *typedIRFocusedRootCutFragment) matches(e irRustEmitter)bool{
    return r!=nil&&r.p!=nil&&r.f!=nil&&r.p==e.p&&r.f==e.fn&&r.p.Entry==0&&len(r.p.InitPackages)==0&&
        len(r.p.Functions)==1&&r.p.Functions[0]==r.f&&r.f.Body!=nil&&!r.f.InitOwner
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
    isMapError:=r.selectedMap.isSite(site)
    if !isCall&&!isMethod&&!panicEdge&&!isErrorNil&&!isErrorRead&&!isMapError{return "",false,nil}
    if r.rendered[site]||!reflect.DeepEqual(i,r.original[site]){return "",true,fmt.Errorf("different actual sealed private root-cut instruction")}
    r.rendered[site]=true
    if isMapError{raw,err:=r.selectedMap.instruction(e,site,i);return raw,true,err}
    if panicEdge{
        // This is an explicit unsupported exceptional edge. The valid
        // private in-leaf scope supplies no Go unwind or error identity.
        return "{ let _ = "+e.value(i.Inputs[0])+".clone(); panic!(\"unsupported private checked Go panic edge\"); }\n",true,nil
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
    if isMethod{
        sig,err:=e.callableResultSignature(i);if err!=nil{return "",true,err}
        args,pattern,err:=e.callableClosureArgs(sig);if err!=nil{return "",true,err}
        if len(i.Inputs)!=1||method.abi.Receiver==nil||i.Symbol!=method.abi.Symbol||i.Instance!=method.abi.Instance{return "",true,fmt.Errorf("different actual typed cut method")}
        receiver:="_g_receiver"
        target:="Cut::"+method.abi.RustName+"("+strings.Join(append([]string{receiver+".clone()"},args...),", ")+")"
        expr:="{ let "+receiver+" = "+e.value(i.Inputs[0])+".clone(); crate::go_callable::Func::new(move |"+pattern+"| "+target+") }"
        raw,err:=e.callableAssign(i,expr);return raw,true,err
    }
    if i.Op!=IRCall{return "",true,fmt.Errorf("different actual typed cut invocation")}
    if call.abi.Receiver!=nil{
        raw,err:=e.callableIndirect(i);return raw,true,err
    }
    if i.Symbol!=call.abi.Symbol||i.Instance!=call.abi.Instance{return "",true,fmt.Errorf("different exact direct cut instance")}
    args:=[]string{}
    for _,v:=range i.Inputs{args=append(args,e.value(v)+".clone()")}
    raw,err:=e.callableAssign(i,"Cut::"+call.abi.RustName+"("+strings.Join(args,", ")+")")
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
    seen map[IRTypeID]uint8
    records map[IRTypeID]bool
    owners map[*types.Package]bool
    // Non-nil only for independently checked selected lexical leaves.
    // Their demanded package/local TypeSpecs use bounded direct custody.
    selectedTypes *typedIRSelectedLiteralTypeResolver
    work int
}
func(q *typedIRFocusedRootCutTypeProjection) checkedNamed(t *types.Named)bool{
    obj:=t.Obj()
    if obj==nil||obj.Pkg()==nil||t.Origin()!=t||typedIRParamLen(t.TypeParams())!=0||
        (t.TypeArgs()!=nil&&t.TypeArgs().Len()!=0)||obj.Parent()==nil||obj.Parent().Lookup(obj.Name())!=obj{return false}
    if q.selectedTypes!=nil||obj.Parent()!=obj.Pkg().Scope(){
        if q.selectedTypes==nil{return false}
        local,err:=q.selectedTypes.resolve(t)
        if err!=nil||local.typ!=t||local.spec==nil||local.owner==nil||local.owner.Type!=obj.Pkg()||
            local.owner.Info==nil||local.owner.Info.Defs[local.spec.Name]!=obj||!types.Identical(local.owner.Info.TypeOf(local.spec.Name),t){return false}
    }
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
    if id==0||int(id)>=len(q.p.Types)||q.p.Types[id].ID!=id||q.p.Types[id].Go==nil||q.work>=8192{return fail()}
    q.work++
    row:=q.p.Types[id]
    if q.e.focusedRootCutFragment.errors[id]{return nil}
    // A full demand may already have been sealed before this walk.
    // Propagate the effective whole requirement before the seen mark,
    // including through every fixed-array or slice element.
    whole=whole||q.full[id]
    var bit uint8=1
    if whole{bit=2;q.full[id]=true}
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
    case IRTypeMap:
        if q.e.focusedRootCutFragment.selectedMap==nil{return fail()}
        return q.e.focusedRootCutFragment.selectedMap.mapDemand(q,id,shape)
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
    var selectedFile *typedIRArchiveSparseFocusFile
    if q.selectedTypes!=nil{
        local,err:=q.selectedTypes.resolve(typ)
        if err!=nil||local.owner!=owner{return fail()}
        result,actualFile,selectedFile=local.spec,local.file,local.checked
    }else{for _,file:=range owner.Files{for _,decl:=range file.Decls{
        g,ok:=decl.(*ast.GenDecl);if !ok{continue}
        for _,raw:=range g.Specs{if ts,ok:=raw.(*ast.TypeSpec);ok&&owner.Info.Defs[ts.Name]==obj{
            if result!=nil{return fail()};result,actualFile=ts,file
        }}
    }}}
    if result==nil||actualFile==nil||!types.Identical(owner.Info.TypeOf(result.Name),typ){return fail()}
    raw,ok:=q.physical[obj.Pkg().Path()][actualFile]
    tf:=q.l.c.fs.File(actualFile.Pos())
    if !ok||tf==nil||tf.Size()!=len(raw.raw)||len(raw.raw)>8<<20{return fail()}
    start,end:=tf.Offset(result.Pos()),tf.Offset(result.End())
    if start<0||end<=start||end>len(raw.raw){return fail()}
    if budget==nil{return fail()}
    if err:=budget.spendHash(len(raw.raw));err!=nil{return "","",0,0,"",err}
    if err:=budget.spendHash(end-start);err!=nil{return "","",0,0,"",err}
    sha:=externalSHA(raw.raw)
    if q.selectedTypes!=nil{
        // The selected source route has already authenticated this
        // exact sparse source coordinate; do not rescan the owner's
        // complete checked file roster for every demanded TypeSpec.
        if selectedFile==nil||selectedFile.owner.p!=owner||selectedFile.file!=actualFile||selectedFile.token!=tf||selectedFile.sha!=sha||
            selectedFile.raw.logical!=raw.logical||len(selectedFile.raw.raw)!=len(raw.raw)||string(selectedFile.raw.raw)!=string(raw.raw){return fail()}
    }else{
        matches:=0
        for _,row:=range q.entries[obj.Pkg().Path()].Sources{if row.GoFile==raw.logical&&row.SHA256==sha&&row.Bytes==len(raw.raw){matches++}}
        if matches!=1{return fail()}
    }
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
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedRootCutFragmentReceipt,error){return nil,fmt.Errorf("unproved private root-cut Rust fragment: %s",reason)}
    mapMode:=plan!=nil&&plan.mapPlan!=nil
    if l==nil||p==nil||l.c!=p.Compiler||p.IntBits!=64||b==nil||b.Program!=p||f==nil||plan==nil||local==nil||budget==nil||
        !plan.matchesGraph(b.Graph,plan.root)||local.Status!="local_ir_checked"||local.Declaration==nil||*local.Declaration!=plan.root.row||
        local.StartupExpanded||local.EmissionAuthority||local.ProviderAuthority||len(p.Functions)!=1||p.Functions[0]!=f||
        p.Entry!=0||len(p.InitPackages)!=0||p.manualPlan!=nil||p.externalPlan!=nil||p.archiveSource!=nil||
        p.StockProfile!=nil||len(p.StockPaths)!=0||f.Receiver==0||(mapMode&&len(f.Results)!=2)||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        local.Instructions<=0||local.Blocks!=len(f.Blocks)-1||local.Places!=len(f.Places)-1||local.Values!=len(f.Values)-1{return fail("exact actual verified non-startup root")}
    if err:=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    var namedErrorResult *typedIRFocusedRootCutNamedErrorResult
    if mapMode&&(len(plan.readIndexes)!=0||len(plan.errorReads)!=0||plan.descriptor!=nil||len(local.ErrorReads)!=0||len(local.ReadIndexes)!=0||local.ReceiverDescriptor!=nil){return fail("mixed private selected-map and structural root profile")}
    var scalarResult *typedIRFocusedRootCutScalarResult
    scalarSource:=typedIRFocusedRootCutScalarSourceFor(plan)
    if scalarSource!=nil{
        // Keep the ordinary source/physical cut receipt and the direct
        // returned scalar proof independently rejoined before emission.
        exact,e:=plan.verifiedIR(p,b,f,budget)
        if e!=nil{return nil,e}
        if exact==nil||!reflect.DeepEqual(exact,local){return fail("different exact rejoined private scalar root IR")}
        scalarResult,e=typedIRFocusedRootCutScalarPhysical(p,b,f,plan.root.owner.Info,scalarSource)
        if e!=nil{return nil,e}
        if len(local.Calls)!=1||local.Calls[0].Symbol!=scalarResult.CutSymbol||local.Calls[0].Instance!=scalarResult.CutInstance||
            len(local.Calls[0].Results)!=1||local.Calls[0].Results[0]!=scalarResult.ReturnValue{return fail("different actual scalar cut receipt")}
    }
    var guardedResult *typedIRFocusedRootCutGuardedResult
    guardedSource:=typedIRFocusedRootCutGuardedSourceFor(plan)
    if guardedSource!=nil{
        exact,e:=plan.verifiedIR(p,b,f,budget)
        if e!=nil{return nil,e}
        if exact==nil||!reflect.DeepEqual(exact,local){return fail("different exact rejoined private guarded Boolean root IR")}
        guardedResult,e=typedIRFocusedRootCutGuardedPhysical(p,b,f,plan.root.owner.Info,guardedSource)
        if e!=nil{return nil,e}
        if len(local.Calls)!=1||local.Calls[0].Symbol!=guardedResult.CutSymbol||local.Calls[0].Instance!=guardedResult.CutInstance||
            local.Calls[0].MethodValue!=guardedResult.MethodValue||local.Calls[0].ReceiverValue!=guardedResult.MethodReceiver||
            len(local.Calls[0].Results)!=1||local.Calls[0].Results[0]!=guardedResult.CutResult{return fail("different actual guarded Boolean cut receipt")}
    }
    extended:=!mapMode&&scalarResult==nil&&guardedResult==nil&&(len(plan.readIndexes)!=0||len(plan.errorReads)!=0||len(f.Results)!=0)
    if extended{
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
    r:=&typedIRFocusedRootCutFragment{p:p,f:f,cutCalls:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},
        methodRefs:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},original:map[typedIRFocusedRootCutSite]IRInstr{},
        panicSites:map[typedIRFocusedRootCutSite]bool{},errorNilSites:map[typedIRFocusedRootCutSite]bool{},errorReadSites:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutErrorReadABI{},errors:map[IRTypeID]bool{},
        rendered:map[typedIRFocusedRootCutSite]bool{}}
    if mapMode{
        r.selectedMap,err=typedIRNewFocusedRootMapRenderScope(p,b,f,plan,local,budget);if err!=nil{return nil,err}
    }else if local.MapLookup!=nil{return fail("unproved selected map fragment profile")}
    e:=irRustEmitter{p:p,fn:f,focusedRootCutFragment:r}
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
    val:=func(id IRValueID)IRTypeID{if id==0||int(id)>=len(f.Values){return 0};return f.Values[id].Type}
    for i,row:=range p.Types{if i!=0&&row.Go!=nil&&types.Identical(row.Go,types.Universe.Lookup("error").Type()){r.errors[IRTypeID(i)]=true}}
    abi:=func(id IRTypeID)(typedIRFocusedMethodFragmentABI,error){
        if typ(id)==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing exact cut type")}
        goText,err:=budget.typeText(typ(id));if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        rt,err:=e.rustType(id);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        if err=budget.spendReceipt(0,goText,rt);err!=nil{return typedIRFocusedMethodFragmentABI{},err}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    q:=&typedIRFocusedRootCutTypeProjection{l:l,p:p,f:f,e:e,entries:entries,physical:physical,fields:map[IRTypeID]map[int]bool{},
        full:map[IRTypeID]bool{},opaqueAllowed:map[IRTypeID]bool{},seen:map[IRTypeID]uint8{},records:map[IRTypeID]bool{},owners:map[*types.Package]bool{}}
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
    distinct:=map[IRSymbolID]typedIRFocusedRootCutABI{}
    for _,row:=range local.Calls{
        if row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||row.Block==0||int(row.Block)>=len(f.Blocks)||
            row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("exact actual cut physical coordinates")}
        target,ok:=p.Symbols[row.Symbol].Object.(*types.Func)
        if !ok||plan.targets[target]==nil||plan.targets[target].row!=row.Declaration||p.Function(row.Symbol)!=nil{return fail("exact checked unexpanded cut symbol")}
        sig:=target.Type().(*types.Signature)
        cut:=typedIRFocusedRootCutABI{Declaration:row.Declaration,Instance:row.Instance,Symbol:row.Symbol,RustName:fmt.Sprintf("cut_%d",row.Symbol),
            Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
        if mapMode{cut.RustName="cut_selected_"+externalSHA([]byte(row.Declaration.ID))[:16]}
        site:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
        op:=f.Blocks[site.block].Instrs[site.index]
        if op.Op!=IRCall||!slices.Equal(op.Inputs,row.Inputs)||!slices.Equal(op.Results,row.Results){return fail("same actual cut physical invocation")}
        if sig.Recv()!=nil{
            if row.MethodValue==0||row.ReceiverValue==0||!types.Identical(typ(val(row.ReceiverValue)),sig.Recv().Type()){return fail("actual checked cut receiver")}
            receiver,err:=abi(val(row.ReceiverValue));if err!=nil{return nil,err};cut.Receiver=&receiver
            receiverShape,ok:=e.memoryShape(val(row.ReceiverValue));if !ok||receiverShape.Kind!=IRTypePointer{return fail("bounded checked pointer cut receiver")}
            q.opaqueAllowed[receiverShape.Elem]=true
            // A selected-map root only forwards this receiver identity; its cut
            // must not confer data-layout authority. Independent root/parameter
            // observations retain any projection already required by them.
            if !mapMode&&typedIRFocusedRootCutSmallData(typ(receiverShape.Elem)){q.full[receiverShape.Elem]=true}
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
            item,err:=abi(id);if err!=nil{return nil,err};cut.Params=append(cut.Params,item)
        }
        for j,v:=range row.Results{
            id:=val(v);if !types.Identical(typ(id),sig.Results().At(j).Type()){return fail("exact actual cut result")}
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
    if r.selectedMap!=nil{
        if len(r.cutCalls)!=1||len(r.methodRefs)!=1{return fail("one actual selected map pointer method cut")}
        for _,site:=range []typedIRFocusedRootCutSite{r.selectedMap.readSite,r.selectedMap.boxSite}{
            if _,exists:=r.original[site];exists||site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index>=len(f.Blocks[site.block].Instrs){return fail("distinct sealed selected map error site")}
            r.original[site]=copyOpExact(f.Blocks[site.block].Instrs[site.index])
        }
    }
    if len(distinct)!=len(plan.targets)||len(r.cutCalls)!=len(local.Calls){return fail("complete actual unexpanded cut ABI roster")}
    distinctReads:=map[IRSymbolID]typedIRFocusedRootCutErrorReadABI{}
    if namedErrorResult!=nil{
        for _,row:=range local.ErrorReads{
            if row.Symbol==0||int(row.Symbol)>=len(p.Symbols)||row.Place==0||int(row.Place)>=len(f.Places)||
                row.Block==0||int(row.Block)>=len(f.Blocks)||row.Instruction<0||row.Instruction>=len(f.Blocks[row.Block].Instrs){return fail("exact actual imported error-read cut coordinates")}
            site:=typedIRFocusedRootCutSite{row.Block,row.Instruction};op:=f.Blocks[site.block].Instrs[site.index]
            symbol:=p.Symbols[row.Symbol];pl:=f.Places[row.Place]
            object,ok:=symbol.Object.(*types.Var)
            if !ok||object.Pkg()==nil||object.Pkg().Path()!=row.Declaration.Package||object.Name()!=row.Declaration.Name||!symbol.Global||!symbol.External||
                pl.Kind!=IRPlaceSymbol||pl.Symbol!=row.Symbol||op.Op!=IRLoad||len(op.Places)!=1||op.Places[0]!=row.Place||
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
        if len(r.errorReadSites)!=len(local.ErrorReads)||len(r.errorReadSites)==0{return fail("incomplete actual imported error-read cut site roster")}
    }else if len(local.ErrorReads)!=0||len(local.ReadIndexes)!=0{return fail("unadmitted extra structural read receipt")}
    // Ordinary root cuts retain the existing nilness-only carrier.
    // The selected map alternative independently rejoined all three
    // canonical error producers and their exact returned tuples.
    if !mapMode{for _,block:=range f.Blocks[1:]{
        for _,v:=range block.Term.Inputs{if r.errors[val(v)]{return fail("canonical error escaped the private frame")}}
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
                switch i.Op{
                case IRStore:
                case IRIsNil:
                    if len(i.Inputs)!=1||len(i.Results)!=1||(i.Token!=token.EQL&&i.Token!=token.NEQ){return fail("different exact private error nilness operator")}
                    r.errorNilSites[site]=true;r.original[site]=copyOpExact(i)
                default:return fail("unproved canonical error use in private root")
                }
            }}
            for _,v:=range i.Results{if r.errors[val(v)]{
                switch i.Op{
                case IRZero:
                case IRLoad:if namedErrorResult!=nil{if _,ok:=r.errorReadSites[site];!ok{return fail("unproved actual named error read producer")}}
                case IRCall:if _,ok:=r.cutCalls[site];!ok{return fail("unproved canonical error source")}
                default:return fail("unproved canonical error producer")
                }
            }}
        }
    }
    }
    if mapMode{
        shape,ok:=e.memoryShape(r.selectedMap.recordPointer)
        if !ok||shape.Kind!=IRTypePointer||!typedIRFocusedRootCutSmallData(typ(shape.Elem)){return fail("complete selected map concrete error data record")}
        q.full[shape.Elem]=true
        // A forwarded checked pointer formal may carry a complete small
        // data record; other opaque formal shapes are not granted here.
        for _,id:=range f.Params{
            shape,ok:=e.memoryShape(p.Symbols[id].Type);if !ok{return fail("actual selected map formal shape")}
            if shape.Kind==IRTypePointer{
                if !typedIRFocusedRootCutSmallData(typ(shape.Elem)){return fail("unproved selected map pointer formal data")}
                q.full[shape.Elem]=true
            }
        }
    }
    if scalarResult!=nil||guardedResult!=nil{
        // This alternate profile was admitted only for complete small
        // data records; render that complete source record, never a
        // nominally incompatible partial receiver for this direct cut.
        receiverShape,ok:=e.memoryShape(p.Symbols[f.Receiver].Type)
        if !ok||receiverShape.Kind!=IRTypePointer||!typedIRFocusedRootCutSmallData(typ(receiverShape.Elem)){return fail("exact complete scalar cut receiver data")}
        q.full[receiverShape.Elem]=true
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
    receiverABI,err:=abi(p.Symbols[f.Receiver].Type);if err!=nil{return nil,err}
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{item,e:=abi(p.Symbols[id].Type);if e!=nil{return nil,e};params=append(params,item)}
    for _,id:=range f.Results{item,e:=abi(p.Symbols[id].Type);if e!=nil{return nil,e};results=append(results,item)}
    var trait strings.Builder
    var mapABI *typedIRFocusedRootMapErrorABI
    if mapMode{mapABI,err=r.selectedMap.receipt(abi);if err!=nil{return nil,err}}
    // This is an explicit nilness-only private carrier, not a Go error
    // object or dynamic interface implementation. A later cut must
    // independently qualify any actual source-error behavior.
    if !mapMode{trait.WriteString("#[derive(Clone, Copy, Default)]\npub enum RootCutError { #[default] Nil, NonNil }\nimpl RootCutError { pub fn is_nil(self) -> bool { matches!(self, Self::Nil) } }\n")}
    trait.WriteString("pub trait RootCuts: 'static {\n")
    if mapMode{
        fmt.Fprintf(&trait,"    fn %s() -> %s;\n",mapABI.CallerReadName,mapABI.CallerError.RustType)
        fmt.Fprintf(&trait,"    fn %s(record: %s) -> %s;\n",mapABI.BoxRecordName,mapABI.ConcreteRecord.RustType,mapABI.CallerError.RustType)
    }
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
    trait.WriteString("}\n")
    rendered,err:=typedIRFocusedRootCutRenderChecked(e,f,namedErrorResult,func()(string,error){return e.function(f)})
    if err!=nil{return nil,err}
    raw:=rendered.Rust
    if mapMode{
        checked,e:=typedIRArchiveRootMapIRProof(plan,p,b,f,budget);if e!=nil{return nil,e}
        if !reflect.DeepEqual(checked,local){return fail("different actual selected map proof after rendering")}
    }
    if err:=typedIRFocusedRootCutFinalDeclaration(l,plan.root,budget);err!=nil{return nil,err}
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
        case "go_map","go_interface":if !mapMode{return fail("unproved private generated module "+module)};needed[module]=true
        default:return fail("unproved private generated module "+module)
        }
        at+=end+2
    }
    if needed["go_memory"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"go_memory.rs",SHA256:externalSHA([]byte(genericMemoryRuntime))})}
    if needed["go_callable"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"go_callable.rs",SHA256:externalSHA(typedIRCallableRuntime())})}
    if needed["typed_ir_runtime"]{assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:"typed_ir_runtime.rs",SHA256:externalSHA([]byte(typedIRRustRuntime))})}
    var mapRuntimeSources []typedIRFocusedClosureRuntimeSource
    if mapMode{
        if !needed["go_map"]||!needed["go_interface"]||!needed["go_memory"]||!needed["go_callable"]{return fail("missing actual selected map/canonical interface runtime module")}
        formatter,e:=typedIRFmtRuntimeAssets(l.c);if e!=nil{return nil,e}
        runtime:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),
            "typed_ir_runtime.rs":[]byte(typedIRRustRuntime),"go_map.rs":[]byte(genericMapRuntime),"go_interface.rs":typedIRInterfaceRuntime,
            "go_interface_std.rs":typedIRInterfaceStdRuntime,"go_fmt_scalar.rs":formatter}
        for _,path:=range []string{"go_map.rs","go_interface.rs","go_interface_std.rs","go_fmt_scalar.rs"}{
            assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:path,SHA256:externalSHA(runtime[path])})
        }
        seen:=map[string]bool{}
        for _,item:=range assets{
            data,ok:=runtime[item.Path];if !ok||seen[item.Path]||len(data)==0||len(data)>512<<10||externalSHA(data)!=item.SHA256{return fail("different bounded selected map runtime asset")}
            seen[item.Path]=true;if e=budget.spendReceipt(0,string(data));e!=nil{return nil,e}
            mapRuntimeSources=append(mapRuntimeSources,typedIRFocusedClosureRuntimeSource{Path:item.Path,SHA256:item.SHA256,Source:string(data)})
        }
    }
    if err=budget.spendReceipt(len(cuts)+len(records)+len(writes),raw,typesRust,trait.String());err!=nil{return nil,err}
    rendered.Schema="go2rust-focused-root-cut-rust-fragment/v1"
    rendered.Status="fragment_rendered";rendered.Root=plan.root.row.ID;rendered.RustSymbol=e.unqualified(f.Symbol)
    rendered.TypesRust=typesRust;rendered.TypesRustSHA256=externalSHA([]byte(typesRust))
    rendered.CutTraitRust=trait.String();rendered.CutTraitSHA256=externalSHA([]byte(trait.String()))
    rendered.Receiver=receiverABI;rendered.Params=params;rendered.Results=results;rendered.Records=records
    rendered.Cuts=cuts;rendered.ErrorReadCuts=errorCuts;rendered.Writes=writes;rendered.RuntimeAssets=assets
    if scalarResult!=nil{
        if len(cuts)!=1||len(writes)!=0||len(errorCuts)!=0||len(r.panicSites)!=0||len(r.errors)!=0{return fail("exact scalar cut source-only ABI")}
        rendered.ScalarCutResult=scalarResult
    }
    if guardedResult!=nil{
        if len(cuts)!=1||len(r.methodRefs)!=1||len(r.cutCalls)!=1||len(writes)!=0||len(errorCuts)!=0||len(r.panicSites)!=0||len(r.errors)!=0{return fail("exact guarded Boolean cut source-only ABI")}
        rendered.GuardedBoolResult=guardedResult
    }
    rendered.ExplicitUnsupportedPanicEdges=len(r.panicSites);rendered.ErrorNilnessOnly=!mapMode&&len(r.errors)>0;rendered.FullRootControl=true
    rendered.SelectedMapErrorABI=mapABI;rendered.SelectedMapRuntimeSources=mapRuntimeSources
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
    mapSites:=0;if r.selectedMap!=nil{mapSites=2}
    if len(raw)==0||len(raw)>128<<10||!strings.HasPrefix(raw,"pub fn "+e.unqualified(f.Symbol)+"<Cut: crate::go_root_cut_abi::RootCuts>(")||
        len(r.rendered)!=len(r.cutCalls)+len(r.methodRefs)+len(r.panicSites)+len(r.errorNilSites)+len(r.errorReadSites)+mapSites{return fail()}
    digest:=externalSHA([]byte(raw))
    if named!=nil{
        if named.InitialBlock==0||int(named.InitialBlock)>=len(f.Blocks)||named.InitialStore<0||
            named.InitialStore>=len(f.Blocks[named.InitialBlock].Instrs){return fail()}
        init:=f.Blocks[named.InitialBlock].Instrs[named.InitialStore]
        if init.Op!=IRStore||len(init.Inputs)!=1{return fail()}
        slots:=make([]string,len(f.Results));for j,id:=range f.Results{slots[j]=e.local(id)}
        if err:=typedIRFocusedRootCutRenderedErrorReturns(raw,digest,named,slots,init.Inputs[0],len(f.Blocks)-1);err!=nil{return nil,err}
    }
    // Non-map ordinary roots, including void roots, require shared
    // complete dispatch custody. The map-specific path retains its
    // independent selected map source/physical postcondition.
    if r.selectedMap==nil{if err:=typedIRFocusedRootCutRenderedWholeDispatch(raw,digest,e,f);err!=nil{return nil,err}}
    return &typedIRFocusedRootCutFragmentReceipt{Rust:raw,RustSHA256:digest,NamedErrorResult:named},nil
}

func typedIRObserveFocusedRootCutFragment(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,
    f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(out *typedIRFocusedRootCutFragmentReceipt){
    refuse:=func(reason string)*typedIRFocusedRootCutFragmentReceipt{
        root:="";if plan!=nil&&plan.root!=nil{root=plan.root.row.ID}
        return &typedIRFocusedRootCutFragmentReceipt{Schema:"go2rust-focused-root-cut-rust-fragment/v1",Root:root,Status:"refused",Failure:reason}
    }
    defer func(){if recover()!=nil{out=refuse("private root-cut Rust renderer interrupted")}}()
    receipt,err:=typedIREmitFocusedRootCutFragment(l,entries,physical,p,b,f,plan,local,budget)
    if err!=nil{return refuse(err.Error())}
    if receipt==nil{return refuse("missing actual private root-cut Rust fragment")}
    return receipt
}
