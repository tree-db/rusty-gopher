package compiler

// Canonical bytes.Buffer, first owned-state profile. The record and Ptr
// are the ordinary typed memory representation, not a second Buffer
// object. Neither private Go layout nor borrowed backing views are
// admitted: every actual buffer value, pointer alias and method sample
// must pass the independent ordinary IR use census below.

import (
    _ "embed"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "slices"
    "strings"
)

//go:embed runtime/go_native_bytes_buffer.rs
var typedIRBytesBufferRust []byte

type typedIRBytesBufferSite struct {
    block IRBlockID
    index int
    op IRInstr
    method *types.Func
    name string
    bound bool
}
type typedIRBytesBufferProvider struct {
    p *IRProgram
    b *typedIRInstanceBindings
    planner *typedIRInterfacePlanner
    profile *typedIRBytesSourceProfile
    pkg *types.Package
    value,readOp *types.Named
    ptr *types.Pointer
    fields [3]*types.Var
    constructor *types.Func
    methods map[*types.Func]string
    errorMethod typedIRMethodID
    sites map[*IRFunction][]typedIRBytesBufferSite
    owners map[IRPackageID]bool
    frames map[*IRFunction]typedIRBytesBufferFrame
    eof bool
}

func(q *typedIRBytesBufferProvider) fail(span IRSpan,reason string)error{
    return irUnsupported(span,"typed bytes.Buffer owned state: %s",reason)
}
func(q *typedIRBytesBufferProvider) typ(id IRTypeID)types.Type{
    if id==0||int(id)>=len(q.p.Types)||q.p.Types[id].ID!=id{return nil};return q.p.Types[id].Go
}
func(q *typedIRBytesBufferProvider) valueType(f *IRFunction,id IRValueID)types.Type{
    if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return q.typ(f.Values[id].Type)
}
func(q *typedIRBytesBufferProvider) symbol(id IRSymbolID)*IRSymbol{
    if id==0||int(id)>=len(q.p.Symbols)||q.p.Symbols[id].ID!=id{return nil};return &q.p.Symbols[id]
}
func(q *typedIRBytesBufferProvider) same(t,u types.Type)bool{return t!=nil&&u!=nil&&types.Identical(t,u)}
func(q *typedIRBytesBufferProvider) allowsNamed(t types.Type)bool{
    // Only the two canonical checker objects are admitted; readOp is
    // representation metadata of the verified private field, never a
    // materialized user variable or alternate stock state.
    n,ok:=types.Unalias(t).(*types.Named)
    return ok&&(n==q.value||n==q.readOp)
}

// classify types actually materialized by an ordinary function. A
// callable signature's receiver is not a value member; the bound
// receiver sample is checked separately. Other nested storage forms
// containing Buffer, *Buffer or readOp remain outside this profile.
func(q *typedIRBytesBufferProvider) storage(t types.Type)int{
    if t==nil{return 0} // ordinary synthetic non-Go state has no nominal Buffer storage
    t=types.Unalias(t)
    if q.same(t,q.value){return 1}
    if q.same(t,q.ptr){return 2}
    if q.same(t,q.readOp){return 3}
    seen:=map[types.Type]bool{}
    work:=0
    var includes func(types.Type,int)bool
    includes=func(x types.Type,depth int)bool{
        if x==nil||depth>128||work>=8192{return true}
        x=types.Unalias(x)
        if q.same(x,q.value)||q.same(x,q.ptr)||q.same(x,q.readOp){return true}
        if seen[x]{return false};seen[x]=true;work++
        next:=func(y types.Type)bool{return includes(y,depth+1)}
        tuple:=func(t *types.Tuple)bool{for j:=0;j<t.Len();j++{if next(t.At(j).Type()){return true}};return false}
        switch y:=x.(type){
        case *types.Named:return next(y.Underlying())
        case *types.Pointer:return next(y.Elem())
        case *types.Slice:return next(y.Elem())
        case *types.Array:return next(y.Elem())
        case *types.Map:return next(y.Key())||next(y.Elem())
        case *types.Chan:return next(y.Elem())
        case *types.Struct:for j:=0;j<y.NumFields();j++{if next(y.Field(j).Type()){return true}}
        case *types.Tuple:return tuple(y)
        case *types.Signature:return tuple(y.Params())||tuple(y.Results())
        case *types.Interface:
            y.Complete()
            for j:=0;j<y.NumMethods();j++{if next(y.Method(j).Type()){return true}}
        }
        return false
    }
    if includes(t,0){return 4};return 0
}
func(q *typedIRBytesBufferProvider) ownsSymbol(id IRSymbolID)bool{
    row:=q.symbol(id);if row==nil{return false}
    fn,ok:=row.Object.(*types.Func);if !ok||fn==nil{return false}
    return fn==q.constructor||q.methods[fn]!=""
}
func(q *typedIRBytesBufferProvider) signatureFor(fn *types.Func)(*types.Signature,string){
    if fn==nil{return nil,""}
    sig,ok:=fn.Type().(*types.Signature);if !ok{return nil,""}
    if fn==q.constructor{return sig,"new_buffer"}
    return sig,q.methods[fn]
}
func(q *typedIRBytesBufferProvider) callABI(f *IRFunction,i IRInstr,sig *types.Signature,receiver bool)bool{
    if sig==nil||sig.Variadic()||len(i.Places)!=0||i.Spread||i.Ellipsis{return false}
    shift:=0
    if receiver{shift=1;if len(i.Inputs)==0||!q.same(q.valueType(f,i.Inputs[0]),q.ptr){return false}}
    if len(i.Inputs)!=sig.Params().Len()+shift||(len(i.Results)!=0&&len(i.Results)!=sig.Results().Len()){return false}
    for j:=0;j<sig.Params().Len();j++{if !q.same(q.valueType(f,i.Inputs[j+shift]),sig.Params().At(j).Type()){return false}}
    for j,id:=range i.Results{if !q.same(q.valueType(f,id),sig.Results().At(j).Type()){return false}}
    return true
}
// Bind the actual source selector/call to the existing concrete graph.
// The ordinary checked receiver's place and its physical sample must
// denote the same source local, not just any *Buffer of the same type.
func(q *typedIRBytesBufferProvider) checkedSourceSite(f *IRFunction,i IRInstr,fn *types.Func)bool{
    source:=q.p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||f.Body==nil||i.Span.File==0||i.Span.File!=f.File{return false}
    var expression ast.Expr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil{return false}
        x,ok:=n.(ast.Expr)
        if !ok||q.p.Span(f.File,n)!=i.Span{return true}
        switch ast.Unparen(x).(type){
        case *ast.SelectorExpr:if i.Op!=IRMethodRef{return true}
        case *ast.CallExpr:if i.Op!=IRCall{return true}
        default:return true
        }
        if expression==nil{expression=x}
        return false
    })
    if expression==nil{return false}
    if i.Op==IRCall{
        call,ok:=ast.Unparen(expression).(*ast.CallExpr)
        if !ok||fn!=q.constructor{return false}
        ref,ok:=q.b.Graph.Resolve(f.Instance,call.Fun)
        return ok&&ref.Kind==typedIRDirectFunction&&ref.Origin==fn&&ref.Instance==i.Instance
    }
    selected,ok:=ast.Unparen(expression).(*ast.SelectorExpr);if !ok{return false}
    ref,ok:=q.b.Graph.Resolve(f.Instance,expression)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Selection==nil||
        ref.Selection!=source.Info.Selections[selected]||ref.Selection.Kind()!=types.MethodVal||
        ref.Origin!=fn||ref.Instance!=i.Instance||ref.ReceiverBase!=selected.X||ref.ReceiverMode!=typedIRPointerReceiver||
        len(ref.ReceiverPath)!=0||len(i.Inputs)!=1{return false}
    input:=i.Inputs[0]
    var producer IRInstr;found:=false
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,value:=range op.Results{if value==input{
        if found{return false};producer=op;found=true
    }}}}
    if !found{return false}
    base:=ast.Unparen(selected.X)
    if call,ok:=base.(*ast.CallExpr);ok{
        // A direct fresh constructor can itself be the sampled receiver.
        if producer.Span!=q.p.Span(f.File,call){return false}
        if producer.Op==IRCall{return q.ownsSymbol(producer.Symbol)&&q.symbol(producer.Symbol).Object==q.constructor}
        if producer.Op==IRNew{return q.same(q.valueType(f,input),q.ptr)}
        return false
    }
    if producer.Span!=i.Span&&producer.Span!=q.p.Span(f.File,selected.X)&&producer.Span!=q.p.Span(f.File,base){return false}
    if unary,ok:=base.(*ast.UnaryExpr);ok&&unary.Op==token.AND{base=ast.Unparen(unary.X)}
    id,ok:=base.(*ast.Ident);if !ok{return false}
    object,ok:=source.Info.Uses[id].(*types.Var);if !ok||object==nil{return false}
    if len(producer.Places)!=1||producer.Places[0]==0||int(producer.Places[0])>=len(f.Places){return false}
    pl:=f.Places[producer.Places[0]]
    row:=q.symbol(pl.Symbol)
    if pl.Kind!=IRPlaceSymbol||row==nil||row.Object!=object||q.b.locals[f.Instance][object]!=pl.Symbol{return false}
    if q.same(object.Type(),q.value){return producer.Op==IRAddress}
    if q.same(object.Type(),q.ptr){return producer.Op==IRLoad}
    return false
}

func(q *typedIRBytesBufferProvider) checkedSite(f *IRFunction,i IRInstr)(*typedIRBytesBufferSite,error){
    if !q.ownsSymbol(i.Symbol){return nil,nil}
    row:=q.symbol(i.Symbol);fn:=row.Object.(*types.Func)
    sig,name:=q.signatureFor(fn)
    if !row.External||row.Kind!=IRSymbolFunc||row.Object!=fn||fn.Pkg()!=q.pkg||sig==nil||name==""||
        fn.Origin()!=fn||i.Instance==0||i.Callee!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||i.Closure!=0||len(i.FieldPath)!=0||i.DeclaringReceiver!=0{
        return nil,q.fail(i.Span,"exact canonical external method or constructor")
    }
    if err:=checkTypedIRStockExternalInstance(q.p,q.b,i);err!=nil{return nil,err}
    if !q.checkedSourceSite(f,i,fn){return nil,q.fail(i.Span,"different exact checked source method or constructor sample")}
    source:=q.p.SourcePackage(f.Package)
    if source==nil||source.Type==nil{return nil,q.fail(i.Span,"actual checked caller")}
    direct:=false;for _,dep:=range source.Type.Imports(){if dep==q.pkg{direct=true;break}}
    if !direct{return nil,q.fail(i.Span,"actual direct canonical bytes import")}
    site:=&typedIRBytesBufferSite{op:i,method:fn,name:name}
    if i.Op==IRMethodRef{
        if fn==q.constructor||i.Receiver!=IRReceiverPointer||i.DeclaringReceiver!=0||
            len(i.Inputs)!=1||len(i.Results)!=1||!q.same(q.valueType(f,i.Inputs[0]),q.ptr)||
            !typedIRStockBoundSignatureMatches(q.valueType(f,i.Results[0]),sig)||
            !typedIRStockBoundSignatureMatches(q.typ(i.Type),sig){
            return nil,q.fail(i.Span,"exact sampled direct pointer method")
        }
        site.bound=true;return site,nil
    }
    if i.Op!=IRCall||fn!=q.constructor||!q.callABI(f,i,sig,false){
        return nil,q.fail(i.Span,"exact direct checked call arguments and results")
    }
    return site,nil
}

func typedIRBytesBufferOwner(planner *typedIRInterfacePlanner,b *typedIRInstanceBindings,profile *typedIRBytesSourceProfile)(*typedIRBytesBufferProvider,error){
    if profile==nil{return nil,nil}
    p:=planner.program
    pkg,err:=planner.actualStockPackage("bytes");if err!=nil{return nil,err};if pkg==nil{return nil,nil}
    object,ok:=pkg.Scope().Lookup("Buffer").(*types.TypeName)
    if !ok||object.Pkg()!=pkg{return nil,fmt.Errorf("typed bytes.Buffer: missing canonical type")}
    value,ok:=types.Unalias(object.Type()).(*types.Named)
    if !ok||value.Obj()!=object||value.Origin()!=value||typedIRParamLen(value.TypeParams())!=0{return nil,fmt.Errorf("different canonical bytes.Buffer nominal type")}
    // An unrelated bytes comparison never installs this provider.
    demanded:=false
    for _,row:=range p.Types[1:]{if row.Go!=nil&&types.Identical(types.Unalias(row.Go),value){demanded=true;break}}
    if !demanded{return nil,nil}
    if b==nil||b.Program!=p||b.Graph==nil||p.IntBits!=64{return nil,fmt.Errorf("missing actual canonical bytes.Buffer graph")}
    shape,ok:=value.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=3{return nil,fmt.Errorf("different canonical bytes.Buffer record")}
    o:=&typedIRBytesBufferProvider{p:p,b:b,planner:planner,profile:profile,pkg:pkg,value:value,ptr:types.NewPointer(value),
        methods:map[*types.Func]string{},sites:map[*IRFunction][]typedIRBytesBufferSite{},owners:map[IRPackageID]bool{}}
    names:=[]string{"buf","off","lastRead"}
    for j,name:=range names{
        field:=shape.Field(j);if field==nil||field.Pkg()!=pkg||field.Name()!=name||field.Embedded(){return nil,fmt.Errorf("different canonical bytes.Buffer field")}
        o.fields[j]=field
    }
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    if !types.Identical(o.fields[0].Type(),byteSlice)||!types.Identical(o.fields[1].Type(),types.Typ[types.Int]){return nil,fmt.Errorf("different canonical bytes.Buffer slice/cursor")}
    readOp,ok:=types.Unalias(o.fields[2].Type()).(*types.Named)
    if !ok||readOp.Obj()==nil||readOp.Obj().Pkg()!=pkg||readOp.Obj().Name()!="readOp"||pkg.Scope().Lookup("readOp")!=readOp.Obj()||
        !types.Identical(readOp.Underlying(),types.Typ[types.Int8]){return nil,fmt.Errorf("different canonical bytes.Buffer read state")}
    o.readOp=readOp
    ctor,ok:=pkg.Scope().Lookup("NewBuffer").(*types.Func)
    if !ok||ctor.Pkg()!=pkg||ctor.Origin()!=ctor{return nil,fmt.Errorf("different canonical bytes.NewBuffer")}
    sig,ok:=ctor.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||!irStdSignature(sig,false,[]types.Type{byteSlice},[]types.Type{o.ptr}){return nil,fmt.Errorf("different canonical bytes.NewBuffer ABI")}
    o.constructor=ctor
    er:=types.Universe.Lookup("error").Type()
    type method struct{name,rust string; params,results []types.Type}
    roster:=[]method{
        {"Read","read",[]types.Type{byteSlice},[]types.Type{types.Typ[types.Int],er}},
        {"Write","write",[]types.Type{byteSlice},[]types.Type{types.Typ[types.Int],er}},
        {"ReadByte","read_byte",nil,[]types.Type{types.Typ[types.Uint8],er}},
        {"Len","len",nil,[]types.Type{types.Typ[types.Int]}},
        {"String","string",nil,[]types.Type{types.Typ[types.String]}},
        {"Reset","reset",nil,nil},
    }
    set:=types.NewMethodSet(o.ptr)
    for _,want:=range roster{
        selection:=set.Lookup(pkg,want.name)
        if selection==nil||len(selection.Index())!=1{return nil,fmt.Errorf("missing canonical bytes.Buffer.%s",want.name)}
        fn,ok:=selection.Obj().(*types.Func)
        if !ok||fn.Origin()!=fn||fn.Pkg()!=pkg{return nil,fmt.Errorf("different canonical bytes.Buffer selected method")}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),o.ptr)||
            !irStdSignature(typedIRSignatureWithoutReceiver(sig),false,want.params,want.results){return nil,fmt.Errorf("different canonical bytes.Buffer.%s ABI",want.name)}
        o.methods[fn]=want.rust
    }
    o.errorMethod,err=planner.nativeErrorMethod();if err!=nil{return nil,err}
    if o.errorMethod==0{return nil,fmt.Errorf("missing canonical bytes.Buffer error method")}
    return o,nil
}

// Clone the actual ordinary frame so final revalidation cannot accept
// a different prepared alias/store/call or stale mutable operand slice.
type typedIRBytesBufferFrame struct{
    blocks []IRBlock
    places []IRPlace
    values []IRValue
    locals []IRSymbol
}
func typedIRBytesBufferSnapshot(f *IRFunction,p *IRProgram)typedIRBytesBufferFrame{
    out:=typedIRBytesBufferFrame{blocks:slices.Clone(f.Blocks),places:slices.Clone(f.Places),values:slices.Clone(f.Values)}
    for j:=range out.places{out.places[j].Field=slices.Clone(out.places[j].Field)}
    for j:=range out.blocks{
        block:=&out.blocks[j]
        block.Term.Inputs=slices.Clone(block.Term.Inputs);block.Term.Targets=slices.Clone(block.Term.Targets)
        block.Instrs=slices.Clone(block.Instrs)
        for k:=range block.Instrs{
            i:=&block.Instrs[k]
            i.Inputs=slices.Clone(i.Inputs);i.Results=slices.Clone(i.Results);i.Places=slices.Clone(i.Places)
            i.FieldPath=slices.Clone(i.FieldPath);i.SelectCases=slices.Clone(i.SelectCases)
            i.CompositeKeys=slices.Clone(i.CompositeKeys);for k:=range i.CompositeKeys{i.CompositeKeys[k]=slices.Clone(i.CompositeKeys[k])}
        }
    }
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
        for _,id:=range group{if id!=0&&int(id)<len(p.Symbols){out.locals=append(out.locals,p.Symbols[id])}}
    }
    return out
}

type typedIRBytesBufferPoint struct{block IRBlockID;index int}
type typedIRBytesBufferUse struct{point typedIRBytesBufferPoint;position int;callee bool}
type typedIRBytesBufferProducer struct{point typedIRBytesBufferPoint;op IRInstr}

func(q *typedIRBytesBufferProvider) sourceCall(f *IRFunction,span IRSpan)*ast.CallExpr{
    if f.Body==nil||span.File!=f.File{return nil}
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil||call!=nil{return false}
        if x,ok:=n.(*ast.CallExpr);ok&&q.p.Span(f.File,x)==span{call=x;return false}
        return true
    })
    return call
}
func(q *typedIRBytesBufferProvider) sourceArgument(f *IRFunction,arg ast.Expr,v IRValueID,producers map[IRValueID]typedIRBytesBufferProducer)bool{
    prod,ok:=producers[v];if !ok||arg==nil{return false}
    direct:=func(op IRInstr)bool{return op.Span==q.p.Span(f.File,arg)||op.Span==q.p.Span(f.File,ast.Unparen(arg))}
    if !direct(prod.op){return false}
    // A direct local sample must be the exact checker object, not merely
    // an unrelated same-typed value with a copied source span.
    if id,ok:=ast.Unparen(arg).(*ast.Ident);ok{
        source:=q.p.SourcePackage(f.Package)
        if source==nil||source.Info==nil{return false}
        if object,ok:=source.Info.Uses[id].(*types.Var);ok{
            if prod.op.Op!=IRLoad||len(prod.op.Places)!=1||prod.op.Places[0]==0||int(prod.op.Places[0])>=len(f.Places){return false}
            pl:=f.Places[prod.op.Places[0]]
            row:=q.symbol(pl.Symbol)
            return pl.Kind==IRPlaceSymbol&&row!=nil&&row.Object==object
        }
    }
    return true
}

func(q *typedIRBytesBufferProvider) proveFunction(f *IRFunction)([]typedIRBytesBufferSite,bool,bool,error){
    fail:=func(span IRSpan,why string)([]typedIRBytesBufferSite,bool,bool,error){return nil,false,false,q.fail(span,why)}
    if f==nil{return fail(IRSpan{},"missing actual function")}
    local:=map[IRSymbolID]int{}
    decls:=map[IRSymbolID]int{}
    stores:=map[IRSymbolID][]IRValueID{}
    storePoints:=map[IRSymbolID][]typedIRBytesBufferPoint{}
    declPoints:=map[IRSymbolID]typedIRBytesBufferPoint{}
    addressSlots:=map[IRValueID]IRSymbolID{}
    bufPlaces:=map[IRPlaceID]IRSymbolID{}
    ptrPlaces:=map[IRPlaceID]IRSymbolID{}
    placeUses:=map[IRPlaceID]int{}
    producers:=map[IRValueID]typedIRBytesBufferProducer{}
    uses:=map[IRValueID][]typedIRBytesBufferUse{}
    sites:=[]typedIRBytesBufferSite{}
    bound:=map[IRValueID]typedIRBytesBufferSite{}
    ptrRoots:=map[IRValueID]bool{}
    ptrSources:=map[IRValueID]IRSymbolID{}
    rawBuffers:=map[IRValueID]bool{}
    actual,eof:=false,false
    for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
        for _,id:=range group{
            if id==0&&f.Receiver==0{continue}
            row:=q.symbol(id);if row==nil{return fail(IRSpan{},"invalid actual function storage")}
            if q.storage(q.typ(row.Type))!=0{return fail(row.Span,"Buffer storage cannot cross a callable boundary or escape capture")}
        }
    }
    for _,id:=range f.Locals{
        row:=q.symbol(id);if row==nil{return fail(IRSpan{},"invalid actual local storage")}
        kind:=q.storage(q.typ(row.Type));if kind==0{continue}
        obj,ok:=row.Object.(*types.Var)
        if (kind!=1&&kind!=2)||!ok||obj==nil||row.Package!=f.Package||row.Global||row.External||row.Kind!=IRSymbolVar||
            q.b.locals[f.Instance][obj]!=id||!q.same(q.typ(row.Type),obj.Type()){
            return fail(row.Span,"only canonical owned Buffer or pointer local storage")
        }
        local[id]=kind;actual=true
    }
    for _,pl:=range f.Places[1:]{
        kind:=q.storage(q.typ(pl.Type));if kind==0{continue}
        if (kind!=1&&kind!=2)||pl.Kind!=IRPlaceSymbol||pl.Symbol==0||local[pl.Symbol]!=kind||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{
            return fail(pl.Span,"no Buffer aggregate, global, private field or indirect place")
        }
        if kind==1{bufPlaces[pl.ID]=pl.Symbol}else{ptrPlaces[pl.ID]=pl.Symbol}
    }
    for _,block:=range f.Blocks[1:]{
        for at,op:=range block.Instrs{
            point:=typedIRBytesBufferPoint{block.ID,at}
            for _,v:=range op.Results{if _,ok:=producers[v];ok{return fail(op.Span,"duplicate actual sampled value")};producers[v]=typedIRBytesBufferProducer{point,op}}
            for j,v:=range op.Inputs{uses[v]=append(uses[v],typedIRBytesBufferUse{point,j,false})}
            if op.Callee!=0{uses[op.Callee]=append(uses[op.Callee],typedIRBytesBufferUse{point,-1,true})}
            for _,pl:=range op.Places{placeUses[pl]++}
            site,err:=q.checkedSite(f,op);if err!=nil{return nil,false,false,err}
            if site!=nil{
                site.block,site.index=block.ID,at
                site.op.Inputs=append([]IRValueID(nil),op.Inputs...)
                site.op.Results=append([]IRValueID(nil),op.Results...)
                // Keep exact nil/allocated-empty vectors for renderer
                // rejoin. All other method metadata is checked below.
                if op.Inputs!=nil&&len(op.Inputs)==0{site.op.Inputs=[]IRValueID{}}
                if op.Results!=nil&&len(op.Results)==0{site.op.Results=[]IRValueID{}}
                sites=append(sites,*site);actual=true
                if site.name=="read"||site.name=="read_byte"{eof=true}
                if site.bound{bound[op.Results[0]]=*site}
            }else if symbol:=q.symbol(op.Symbol);symbol!=nil&&symbol.Object!=nil&&symbol.Object.Pkg()==q.pkg{
                // Existing byte comparison/search operations remain
                // independent. A method on Buffer outside this roster is
                // never treated like a free bytes comparison.
                if fn,ok:=symbol.Object.(*types.Func);ok{
                    if sig,ok:=fn.Type().(*types.Signature);ok&&sig.Recv()!=nil&&q.same(sig.Recv().Type(),q.ptr){return fail(op.Span,"unadmitted canonical Buffer method")}
                }
            }
            if kind:=local[op.Symbol];kind!=0{
                if op.Op!=IRDeclare||!q.same(q.typ(op.Type),q.typ(q.symbol(op.Symbol).Type))||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0{
                    return fail(op.Span,"exact owned local declaration")
                }
                decls[op.Symbol]++;declPoints[op.Symbol]=point
            }
            for _,pl:=range op.Places{
                if sid:=bufPlaces[pl];sid!=0{
                    switch op.Op{
                    case IRStore:if len(op.Places)!=1||len(op.Inputs)!=1||!q.same(q.valueType(f,op.Inputs[0]),q.value){return fail(op.Span,"exact zero Buffer initialization")};stores[sid]=append(stores[sid],op.Inputs[0]);storePoints[sid]=append(storePoints[sid],point)
                    case IRAddress:if len(op.Places)!=1||len(op.Results)!=1||len(op.Inputs)!=0||!q.same(q.valueType(f,op.Results[0]),q.ptr){return fail(op.Span,"exact owned Buffer address")};ptrRoots[op.Results[0]]=true;addressSlots[op.Results[0]]=sid
                    default:return fail(op.Span,"by-value Buffer load, mutation or escape is not admitted")
                    }
                }
                if sid:=ptrPlaces[pl];sid!=0{
                    switch op.Op{
                    case IRStore:if len(op.Places)!=1||len(op.Inputs)!=1||!q.same(q.valueType(f,op.Inputs[0]),q.ptr){return fail(op.Span,"exact Buffer pointer alias store")};stores[sid]=append(stores[sid],op.Inputs[0]);storePoints[sid]=append(storePoints[sid],point)
                    case IRLoad:if len(op.Places)!=1||len(op.Results)!=1||len(op.Inputs)!=0||!q.same(q.valueType(f,op.Results[0]),q.ptr){return fail(op.Span,"exact Buffer pointer alias sample")};ptrSources[op.Results[0]]=sid
                    default:return fail(op.Span,"unadmitted Buffer pointer storage operation")
                    }
                }
            }
            for j,v:=range op.Inputs{
                switch q.storage(q.valueType(f,v)){
                case 0:
                case 1:
                    if op.Op!=IRStore||j!=0||len(op.Places)!=1||bufPlaces[op.Places[0]]==0{return fail(op.Span,"by-value Buffer copy or escape")}
                case 2:
                    allowed:=op.Op==IRStore&&j==0&&len(op.Places)==1&&ptrPlaces[op.Places[0]]!=0
                    if site!=nil&&site.method!=q.constructor&&j==0{allowed=true}
                    if !allowed{return fail(op.Span,"unadmitted Buffer pointer operand or escape")}
                default:return fail(op.Span,"private Buffer state or nested storage operand")
                }
            }
            for _,v:=range op.Results{
                switch q.storage(q.valueType(f,v)){
                case 0:
                case 1:
                    if op.Op!=IRZero||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=0{return fail(op.Span,"only a physical zero Buffer value")}
                    rawBuffers[v]=true;actual=true
                case 2:
                    if site!=nil&&site.method==q.constructor{if len(op.Results)!=1{return fail(op.Span,"exact fresh Buffer constructor result")};ptrRoots[v]=true
                    }else if op.Op==IRNew&&len(op.Inputs)==0&&len(op.Places)==0&&len(op.Results)==1&&q.same(q.typ(op.Type),q.ptr)&&q.symbol(op.Symbol)!=nil&&q.symbol(op.Symbol).Object==types.Universe.Lookup("new"){ptrRoots[v]=true;actual=true
                    }else if !ptrRoots[v]&&ptrSources[v]==0{return fail(op.Span,"unproved Buffer pointer producer")}
                default:return fail(op.Span,"private Buffer state or nested storage result")
                }
            }
        }
        for _,v:=range block.Term.Inputs{
            uses[v]=append(uses[v],typedIRBytesBufferUse{typedIRBytesBufferPoint{block.ID,len(block.Instrs)},-2,false})
            if q.storage(q.valueType(f,v))!=0{return fail(block.Term.Span,"Buffer storage escapes through terminator")}
        }
    }
    for _,pl:=range f.Places[1:]{
        if pl.Base!=0{uses[pl.Base]=append(uses[pl.Base],typedIRBytesBufferUse{position:-3});if q.storage(q.valueType(f,pl.Base))!=0{return fail(pl.Span,"Buffer pointer or value used as projected place base")}}
        if pl.Index!=0{uses[pl.Index]=append(uses[pl.Index],typedIRBytesBufferUse{position:-3});if q.storage(q.valueType(f,pl.Index))!=0{return fail(pl.Span,"Buffer state used as place index")}}
    }
    // The whole checked actual value/place occurrence graph must agree
    // with the narrow operations above. A retained method value or a
    // constructor seed copied to any other place has no ownership proof.
    for v,site:=range bound{
        u:=uses[v]
        if len(u)!=1||!u[0].callee||u[0].point.block!=site.block||u[0].point.index<=site.index||int(u[0].point.block)>=len(f.Blocks)||u[0].point.index>=len(f.Blocks[u[0].point.block].Instrs){
            return fail(site.op.Span,"retained or non-direct Buffer method value")
        }
        call:=f.Blocks[u[0].point.block].Instrs[u[0].point.index]
        sig,_:=q.signatureFor(site.method)
        if call.Op!=IRCall||call.Callee!=v||call.Symbol!=0||call.Instance!=0||!q.callABI(f,call,sig,false){
            return fail(call.Span,"exact immediate bound Buffer method invocation")
        }
        source:=q.sourceCall(f,call.Span)
        if source==nil||q.p.Span(f.File,source.Fun)!=site.op.Span||len(source.Args)!=len(call.Inputs){
            return fail(call.Span,"different exact checked Buffer call source")
        }
        for j,arg:=range source.Args{if !q.sourceArgument(f,arg,call.Inputs[j],producers){return fail(call.Span,"different exact checked Buffer argument sample")}}

    }
    for _,site:=range sites{
        if site.method!=q.constructor{continue}
        if len(site.op.Inputs)!=1||len(site.op.Results)!=1{return fail(site.op.Span,"fresh owned Buffer constructor")}
        seed:=site.op.Inputs[0];prod,ok:=producers[seed]
        call:=q.sourceCall(f,site.op.Span)
        if call==nil||len(call.Args)!=1||!q.sourceArgument(f,call.Args[0],seed,producers){return fail(site.op.Span,"NewBuffer seed differs from the exact checked source sample")}

        if !ok||len(uses[seed])!=1||uses[seed][0].point!=(typedIRBytesBufferPoint{site.block,site.index})||
            uses[seed][0].position!=0||uses[seed][0].callee||!q.same(q.valueType(f,seed),types.NewSlice(types.Typ[types.Uint8])){
            return fail(site.op.Span,"NewBuffer seed ownership is not freshly consumed")
        }
        switch prod.op.Op{
        case IRZero,IRComposite:
        case IRMake:
            if q.symbol(prod.op.Symbol)==nil||q.symbol(prod.op.Symbol).Object!=types.Universe.Lookup("make"){return fail(site.op.Span,"NewBuffer seed lacks actual fresh slice allocation")}
        case IRConvert:
            if len(prod.op.Inputs)!=1{return fail(site.op.Span,"NewBuffer conversion seed arity")}
            from:=q.valueType(f,prod.op.Inputs[0]);var basic *types.Basic;if from!=nil{basic,_=from.Underlying().(*types.Basic)}
            if basic==nil||basic.Info()&types.IsString==0{
                return fail(site.op.Span,"NewBuffer conversion seed is not a fresh string-to-byte value")
            }
        default:return fail(site.op.Span,"NewBuffer seed must be fresh, not a retained slice descriptor")
        }
    }
    for sid,kind:=range local{
        row:=q.symbol(sid)
        if decls[sid]!=1||len(stores[sid])==0{return fail(row.Span,"exact initialized owned local storage")}
        if kind==1{
            if len(stores[sid])!=1||!rawBuffers[stores[sid][0]]||len(uses[stores[sid][0]])!=1{return fail(row.Span,"single zero initialization; by-value Buffer copy refused")}
        }
    }
    for v:=range rawBuffers{if len(uses[v])!=1{return fail(producers[v].op.Span,"unconsumed or copied zero Buffer value")}}
    // The ordinary no-initializer VarSpec first allocates a source
    // identifier place, then declares/zeros through a separate
    // ValueSpec-span place. Authenticate that exact unused source row,
    // not arbitrary unmatched physical storage.
    unusedDecl:=map[IRSymbolID]bool{}
    for id,sid:=range bufPlaces{if placeUses[id]==0{
        pl:=f.Places[id];row:=q.symbol(sid);source:=q.p.SourcePackage(f.Package)
        found:=false
        if source!=nil&&source.Info!=nil&&f.Body!=nil&&!unusedDecl[sid]{
            ast.Inspect(f.Body,func(n ast.Node)bool{
                spec,ok:=n.(*ast.ValueSpec);if !ok||len(spec.Values)!=0{return true}
                for _,name:=range spec.Names{
                    if source.Info.Defs[name]==row.Object&&q.p.Span(f.File,name)==pl.Span&&
                        declPoints[sid].block!=0&&f.Blocks[declPoints[sid].block].Instrs[declPoints[sid].index].Span==q.p.Span(f.File,spec){found=true}
                }
                return !found
            })
        }
        if !found{return fail(pl.Span,"unjoined Buffer storage place")}
        unusedDecl[sid]=true
    }}
    for id:=range ptrPlaces{if placeUses[id]==0{return fail(f.Places[id].Span,"unjoined Buffer pointer place")}}
    // The canonical zero/store and declarations precede every actual
    // owned address/sample. Ordinary SSA checks operand producers, not
    // independently the source-local initialization chronology.
    reach:=map[IRBlockID]map[IRBlockID]bool{}
    reachable:=func(avoid IRBlockID)map[IRBlockID]bool{
        if old:=reach[avoid];old!=nil{return old}
        seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{f.Entry}
        for len(todo)>0{block:=todo[len(todo)-1];todo=todo[:len(todo)-1]
            if block==avoid||seen[block]||block==0||int(block)>=len(f.Blocks){continue}
            seen[block]=true;todo=append(todo,f.Blocks[block].Term.Targets...)
        }
        reach[avoid]=seen;return seen
    }
    precedes:=func(a,b typedIRBytesBufferPoint)bool{
        if a.block==0||b.block==0||!reachable(0)[a.block]||!reachable(0)[b.block]{return false}
        if a.block==b.block{return a.index<b.index}
        return !reachable(a.block)[b.block]
    }
    initialized:=func(sid IRSymbolID,at typedIRBytesBufferPoint)bool{
        if !precedes(declPoints[sid],at){return false}
        for _,store:=range storePoints[sid]{if precedes(store,at){return true}}
        return false
    }
    for sid,rows:=range storePoints{for _,at:=range rows{if !precedes(declPoints[sid],at){return fail(q.symbol(sid).Span,"owned local declaration does not precede its store")}}}
    for v,sid:=range addressSlots{if !initialized(sid,producers[v].point){return fail(producers[v].op.Span,"zero Buffer initialization does not precede address")}}
    for v,sid:=range ptrSources{if !initialized(sid,producers[v].point){return fail(producers[v].op.Span,"owned Buffer pointer initialization does not precede sample")}}
    // Root the entire alias relation, not just the currently inspected
    // method argument. Every candidate pointer load needs all admitted
    // stores into its exact owned slot to have already proved origins.
    for changed:=true;changed;{
        changed=false
        for v,sid:=range ptrSources{
            if ptrRoots[v]{continue};good:=true
            for _,stored:=range stores[sid]{if !ptrRoots[stored]{good=false;break}}
            if good&&len(stores[sid])!=0{ptrRoots[v]=true;changed=true}
        }
    }
    for _,row:=range f.Values[1:]{
        switch q.storage(q.typ(row.Type)){
        case 0:
        case 1:if !rawBuffers[row.ID]{return fail(row.Span,"unproved Buffer value row")}
        case 2:if !ptrRoots[row.ID]{return fail(row.Span,"unrooted Buffer pointer alias")}
        default:return fail(row.Span,"unadmitted Buffer value type")
        }
    }
    for _,site:=range sites{
        if site.method!=q.constructor&&!ptrRoots[site.op.Inputs[0]]{return fail(site.op.Span,"unproved nonnil owned Buffer receiver")}
    }
    for sid,kind:=range local{if kind==2{for _,v:=range stores[sid]{if !ptrRoots[v]{return fail(q.symbol(sid).Span,"unrooted Buffer pointer store")}}}}
    if actual{
        source:=q.p.SourcePackage(f.Package);direct:=false
        if source!=nil&&source.Type!=nil{for _,dep:=range source.Type.Imports(){if dep==q.pkg{direct=true;break}}}
        if !direct{return fail(IRSpan{},"actual owned Buffer state lacks canonical direct import")}
    }
    return sites,actual,eof,nil
}

func(q *typedIRBytesBufferProvider) prove()error{
    if q==nil{return nil}
    sites:=map[*IRFunction][]typedIRBytesBufferSite{};owners:=map[IRPackageID]bool{};frames:=map[*IRFunction]typedIRBytesBufferFrame{};eof:=false
    for _,s:=range q.p.Symbols[1:]{if s.Kind==IRSymbolVar&&s.Global&&q.storage(q.typ(s.Type))!=0{return q.fail(s.Span,"global Buffer storage is not admitted")}}
    for _,f:=range q.p.Functions{
        rows,actual,read,err:=q.proveFunction(f);if err!=nil{return err}
        if actual{owners[f.Package]=true;sites[f]=rows;frames[f]=typedIRBytesBufferSnapshot(f,q.p)}
        eof=eof||read
    }
    if len(owners)==0{return fmt.Errorf("typed bytes.Buffer: no proved actual owned state")}
    q.sites,q.owners,q.frames,q.eof=sites,owners,frames,eof
    return nil
}
func prepareTypedIRBytesBufferProvider(planner *typedIRInterfacePlanner,b *typedIRInstanceBindings,profile *typedIRBytesSourceProfile)(*typedIRBytesBufferProvider,error){
    o,err:=typedIRBytesBufferOwner(planner,b,profile);if err!=nil||o==nil{return o,err}
    if err=o.prove();err!=nil{return nil,err}
    id:=o.p.SymbolID(o.value.Obj())
    for pk:=range o.owners{if err=planner.recordStandardUse(pk,id);err!=nil{return nil,err}}
    return o,nil
}
func(q *typedIRBytesBufferProvider) revalidate()error{
    if q==nil{return nil}
    same:=*q
    if err:=same.prove();err!=nil{return err}
    if !reflect.DeepEqual(q.sites,same.sites)||!reflect.DeepEqual(q.owners,same.owners)||!reflect.DeepEqual(q.frames,same.frames)||q.eof!=same.eof{return fmt.Errorf("different final checked bytes.Buffer owned-state receipt")}
    return nil
}

func(q *typedIRBytesBufferProvider) access(e irRustEmitter)(string,error){
    if q==nil||e.p!=q.p{return "",fmt.Errorf("missing prepared bytes.Buffer representation")}
    ty,err:=e.rustType(e.p.TypeID(q.value));if err!=nil{return "",err}
    b,o,r:=e.memoryFieldName(0,q.fields[0].Name()),e.memoryFieldName(1,q.fields[1].Name()),e.memoryFieldName(2,q.fields[2].Name())
    return fmt.Sprintf("crate::go_native_bytes_buffer::BufferAccess::<%s> { state: |v| (v.%s.clone(), v.%s), update: |v, b, off, last| { v.%s=b; v.%s=off; v.%s=last; }, fresh: |b| %s { %s:b, %s:0, %s:0 } }",
        ty,b,o,b,o,r,ty,b,o,r),nil
}
func(q *typedIRBytesBufferProvider) expression(e irRustEmitter,name string,receiver string,args []string)(string,error){
    access,err:=q.access(e);if err!=nil{return "",err}
    actual:=[]string{}
    if receiver!=""{actual=append(actual,receiver)}
    actual=append(actual,args...)
    actual=append(actual,access)
    if name=="read"||name=="read_byte"{actual=append(actual,irStdMethod(q.errorMethod))}
    return "crate::go_native_bytes_buffer::"+name+"("+strings.Join(actual,", ")+")",nil
}
func(q *typedIRBytesBufferProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||!q.ownsSymbol(i.Symbol){return "",false,nil}
    if e.p!=q.p||e.fn==nil||!q.owners[e.fn.Package]{return "",true,q.fail(i.Span,"missing actual prepared caller")}
    site,err:=q.checkedSite(e.fn,i);if err!=nil{return "",true,err}
    if site==nil{return "",true,q.fail(i.Span,"missing actual prepared method site")}
    matched:=0
    for _,prior:=range q.sites[e.fn]{if prior.method==site.method&&reflect.DeepEqual(prior.op,i){matched++}}
    if matched!=1{return "",true,q.fail(i.Span,"different exact prepared Buffer instruction")}
    var expr string
    if site.bound{
        sig,_:=q.signatureFor(site.method)
        a,r,err:=e.interfaceMethodTypes(sig);if err!=nil{return "",true,err}
        args:=make([]string,sig.Params().Len());for j:=range args{args[j]=fmt.Sprintf("arguments.%d",j)}
        _,capture,project,err:=e.nativePointerMethodReceiver(i);if err!=nil{return "",true,err}
        body,err:=q.expression(e,site.name,"receiver.clone()",args);if err!=nil{return "",true,err}
        expr=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s%s }) }",capture,a,r,a,r,project,body)
    }else{
        args:=make([]string,len(i.Inputs));for j,id:=range i.Inputs{args[j]="("+e.value(id)+").clone()"}
        receiver:=""
        if site.method!=q.constructor{receiver=args[0];args=args[1:]}
        expr,err=q.expression(e,site.name,receiver,args);if err!=nil{return "",true,err}
    }
    switch len(i.Results){
    case 0:return expr+";\n",true,nil
    case 1:return e.value(i.Results[0])+" = "+expr+";\n",true,nil
    case 2:return fmt.Sprintf("{ let (value, read_error) = %s; %s = value; %s = read_error; }\n",expr,e.value(i.Results[0]),e.value(i.Results[1])),true,nil
    }
    return "",true,q.fail(i.Span,"different exact Buffer result tuple")
}
