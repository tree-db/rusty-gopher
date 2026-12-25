package compiler

// Explicit selected canonical ParseUint receipt for the first
// nil-observed source-error result scope. The existing ordinary
// typed NumError provider still creates genuine fresh exported
// *strconv.NumError dynamic pointers, with the same actual range /
// syntax causes, and an actual nil error on success. This receipt
// does not implement a new numeric/parser/error runtime, grant direct
// exported NumError or sentinel operations, or infer native startup
// disposition from a source declaration or unentered fault path.

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "path/filepath"
    "reflect"
    "sort"
)

const typedIRSelectedParseUintNilObserved = "nil_observed"

type typedIRSelectedParseUintRegion struct {
    Package,File string
    Start,End int
    SHA256,FileSHA256 string
}

type typedIRSelectedParseUintCause struct {
    role string
    variable *types.Var // canonical actual exported stock variable
    declaration,rhs typedIRSelectedParseUintRegion // independently checked actual source
    ordinal int // actual original InitOrder, not inferred native phase
    text string
}

type typedIRSelectedParseUintSite struct {
    site *typedIRCheckedExternalFunctionSite
    importSite typedIRStockStartupRoot
    errorValue IRValueID
}

type typedIRSelectedParseUintErrorSlot struct {
    function *IRFunction
    symbol IRSymbolID
}

type typedIRSelectedParseUintCalls struct {
    stock *preparedTypedIRStock
    graph *typedIRStockDependencyGraph
    constructors *typedIRSelectedTextErrorCalls
    owner *types.Package
    native *typedIRNumErrorOwner
    mode string
    parse *types.Func
    public,inner typedIRSelectedParseUintRegion
    roots []typedIRSelectedParseUintCause
    metadata []types.Object // exact provider-owned dynamic carrier metadata only
    metadataTypes []IRTypeID
    sites []typedIRSelectedParseUintSite
    slots []typedIRSelectedParseUintErrorSlot
}

func typedIRSelectedParseUintSourceRegion(source *typedIRCheckedStockStartupSource,node ast.Node)(typedIRSelectedParseUintRegion,error){
    var zero typedIRSelectedParseUintRegion
    if source==nil||source.owner==nil||source.node==nil||source.node.inventory==nil||source.fs==nil||node==nil{
        return zero,fmt.Errorf("missing actual selected ParseUint source region")
    }
    a,b:=source.fs.PositionFor(node.Pos(),false),source.fs.PositionFor(node.End(),false)
    name:=filepath.Base(a.Filename)
    if !a.IsValid()||!b.IsValid()||a.Filename!=b.Filename||!typedIRStockInventoryName(name)||
        a.Filename!=filepath.Join(source.node.inventory.dir,name)||a.Offset<0||b.Offset<=a.Offset{
        return zero,fmt.Errorf("different actual selected ParseUint physical source region")
    }
    // Reuse only the already pinned existing ordinary provider source
    // inventory, never derive a new source identity from the manifest.
    pin,ok:=nativeStartupStrconvSources["src/"+source.owner.Path()+"/"+name]
    if !ok||source.node.spec.sources[name]!=pin.sha{return zero,fmt.Errorf("different original pinned numeric source file")}
    raw,err:=typedIRPrivateInitReadPinned(source.node.inventory.dir,name,pin.sha);if err!=nil{return zero,err}
    if int64(len(raw))!=pin.size||b.Offset>len(raw){return zero,fmt.Errorf("different actual numeric source bytes")}
    return typedIRSelectedParseUintRegion{source.owner.Path(),name,a.Offset,b.Offset,
        fmt.Sprintf("%x",sha256.Sum256(raw[a.Offset:b.Offset])),pin.sha},nil
}

func typedIRSelectedParseUintCauseSource(source *typedIRCheckedStockStartupSource,constructor *types.Func,
    actual *types.Var,role,text string)(typedIRSelectedParseUintCause,error){
    var out typedIRSelectedParseUintCause
    fail:=func()(typedIRSelectedParseUintCause,error){return out,fmt.Errorf("different actual selected strconv cause source: %s",role)}
    errorType:=types.Universe.Lookup("error").Type()
    if source==nil||source.owner==nil||source.checked==nil||source.info==nil||constructor==nil||
        actual==nil||actual.Pkg()!=source.owner||actual.Parent()!=source.owner.Scope()||
        source.owner.Scope().Lookup(actual.Name())!=actual||!types.Identical(actual.Type(),errorType){return fail()}
    original,_:=source.checked.Scope().Lookup(actual.Name()).(*types.Var)
    if original==nil||original.Pkg()!=source.checked||original.Parent()!=source.checked.Scope()||
        !types.Identical(original.Type(),errorType){return fail()}
    var decl *ast.ValueSpec
    var rhs *ast.CallExpr
    for _,file:=range source.files{for _,raw:=range file.Decls{
        g,_:=raw.(*ast.GenDecl);if g==nil||g.Tok!=token.VAR{continue}
        for _,spec:=range g.Specs{
            v,_:=spec.(*ast.ValueSpec);if v==nil{continue}
            for _,name:=range v.Names{if source.info.Defs[name]==original{
                if decl!=nil||len(v.Names)!=1||len(v.Values)!=1{return fail()}
                decl=v;rhs,_=ast.Unparen(v.Values[0]).(*ast.CallExpr)
            }}
        }
    }}
    if decl==nil||rhs==nil||rhs.Ellipsis.IsValid()||len(rhs.Args)!=1||
        typedIRStockRootExprObject(rhs.Fun,source.info)!=constructor||
        !types.Identical(source.info.TypeOf(rhs),errorType){return fail()}
    arg,_:=ast.Unparen(rhs.Args[0]).(*ast.BasicLit)
    if arg==nil||arg.Kind!=token.STRING{return fail()}
    value:=source.info.Types[arg].Value
    if value==nil||value.Kind()!=constant.String||constant.StringVal(value)!=text{return fail()}
    ordinal:=-1
    for j,init:=range source.info.InitOrder{
        if init==nil{return fail()}
        for _,lhs:=range init.Lhs{if lhs==original{
            if ordinal!=-1||len(init.Lhs)!=1||init.Rhs!=rhs{return fail()}
            ordinal=j
        }}
    }
    if ordinal<0||typedIRStockRootHasWriteOrAddress(source.files,source.info,map[types.Object]bool{original:true}){return fail()}
    a,err:=typedIRSelectedParseUintSourceRegion(source,decl);if err!=nil{return out,err}
    b,err:=typedIRSelectedParseUintSourceRegion(source,rhs);if err!=nil{return out,err}
    return typedIRSelectedParseUintCause{role:role,variable:actual,declaration:a,rhs:b,ordinal:ordinal,text:text},nil
}

// Actual complete existing pinned public and private source inventories,
// checked canonical original public signature/delegate and selected
// cause variable initializers. The second private result type is
// provider-private actual checked source metadata, not a new external
// callable/return-family authority.
func(r *typedIRSelectedParseUintCalls) checkSource()error{
    s,g,o:=r.stock,r.graph,r.native
    public,err:=typedIRSelectedStockOperationSource(s,g,r.owner.Path());if err!=nil{return err}
    if public.owner!=r.owner||o.source==nil||!o.source.public.same(public.node.inventory){
        return fmt.Errorf("different actual selected ParseUint public source inventory")
    }
    innerOwner,err:=g.canonicalOwner("internal/strconv");if err!=nil{return err}
    if innerOwner==nil||g.owners[innerOwner.Path()]!=innerOwner{return fmt.Errorf("missing actual selected private numeric owner")}
    inner,err:=checkTypedIRStockStartupSource(g,innerOwner);if err!=nil{return err}
    if !o.source.inner.same(inner.node.inventory){return fmt.Errorf("different actual selected private numeric source inventory")}
    errNode,cloneNode:=g.nodes["errors"],g.nodes["internal/stringslite"]
    if errNode==nil||cloneNode==nil||!o.source.errors.same(errNode.inventory)||!o.source.stringslite.same(cloneNode.inventory){
        return fmt.Errorf("different actual selected numeric error/string-copy source dependencies")
    }
    params:=[]types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]}
    results:=[]types.Type{types.Typ[types.Uint64],types.Universe.Lookup("error").Type()}
    actual,decl,err:=typedIRSelectedCapsuleFunction(public,r.owner,"ParseUint",false,params,results);if err!=nil{return err}
    if actual!=r.parse||decl==nil||decl.Body==nil{return fmt.Errorf("different actual canonical selected ParseUint function")}
    innerActual,_:=innerOwner.Scope().Lookup("ParseUint").(*types.Func)
    innerChecked,_:=inner.checked.Scope().Lookup("ParseUint").(*types.Func)
    if innerActual==nil||innerChecked==nil||innerActual.Pkg()!=innerOwner||innerChecked.Pkg()!=inner.checked||
        innerActual.Parent()!=innerOwner.Scope()||innerChecked.Parent()!=inner.checked.Scope()||
        innerActual.Origin()!=innerActual||innerChecked.Origin()!=innerChecked{
        return fmt.Errorf("missing actual selected private ParseUint declaration")
    }
    for _,fn:=range []*types.Func{innerActual,innerChecked}{
        sig,_:=fn.Type().(*types.Signature)
        if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
            sig.Params().Len()!=3||sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Uint64]){
            return fmt.Errorf("different actual private ParseUint source ABI")
        }
        for j,t:=range params{if !types.Identical(sig.Params().At(j).Type(),t){return fmt.Errorf("different actual private numeric parameter")}}
    }
    innerDecl:=inner.declaration(innerChecked)
    publicChecked,_:=public.info.Defs[decl.Name].(*types.Func)
    if innerDecl==nil||innerDecl.Body==nil||publicChecked==nil{return fmt.Errorf("missing actual selected numeric source body")}
    signature,_:=publicChecked.Type().(*types.Signature)
    if signature==nil{return fmt.Errorf("missing actual checked public numeric ABI")}
    calls:=0
    valid:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        c,ok:=n.(*ast.CallExpr)
        if !ok||typedIRStockRootExprObject(c.Fun,public.info)!=innerActual{return true}
        calls++
        if c.Ellipsis.IsValid()||len(c.Args)!=len(params){valid=false;return false}
        for j,arg:=range c.Args{
            if typedIRStockRootExprObject(arg,public.info)!=signature.Params().At(j){valid=false;return false}
        }
        return true
    })
    if !valid||calls!=1{return fmt.Errorf("unproved actual public ParseUint private numeric delegate")}
    r.public,err=typedIRSelectedParseUintSourceRegion(public,decl);if err!=nil{return err}
    r.inner,err=typedIRSelectedParseUintSourceRegion(inner,innerDecl);if err!=nil{return err}
    // Bind the original source error roots and their actual source
    // ordering, but never label their native startup phase here. A
    // separate source/effect/native-static proof must own that fact.
    for _,want:=range []struct{role,text string;variable *types.Var}{
        {"range","value out of range",o.rangeVar},{"syntax","invalid syntax",o.syntaxVar},
    }{
        root,err:=typedIRSelectedParseUintCauseSource(public,r.constructors.constructor,want.variable,want.role,want.text)
        if err!=nil{return err};r.roots=append(r.roots,root)
    }
    if len(r.roots)!=2||r.roots[0].variable==r.roots[1].variable||r.roots[0].ordinal>=r.roots[1].ordinal{
        return fmt.Errorf("different actual selected numeric cause source order")
    }
    return nil
}

// Actual runtime carrier/type graph rather than an unentered private
// Go layout behind an explicitly checked opaque named terminal. The
// enclosing selected source/resource observer proof still owns the
// meaning and admission of every such terminal. Here only detect
// actual strconv-named/field/method identity and actual IR children.
func typedIRSelectedParseUintTypeExposes(p *IRProgram,id IRTypeID,owner *types.Package,seen map[IRTypeID]bool)bool{
    if id==0||p==nil||int(id)>=len(p.Types)||seen[id]{return false}
    seen[id]=true
    row:=p.Types[id]
    if row.Go!=nil{
        t:=types.Unalias(row.Go)
        if n,ok:=t.(*types.Named);ok&&n.Obj().Pkg()==owner{return true}
        var receiver types.Type
        if sig,ok:=t.(*types.Signature);ok&&sig.Recv()!=nil{receiver=types.Unalias(sig.Recv().Type())}
        if ptr,ok:=receiver.(*types.Pointer);ok{receiver=types.Unalias(ptr.Elem())}
        if n,ok:=receiver.(*types.Named);ok&&n.Obj().Pkg()==owner{return true}
        if iface,ok:=typedIRRuntimeInterface(t);ok{
            for j:=0;j<iface.NumMethods();j++{if iface.Method(j).Pkg()==owner{return true}}
        }
    }
    for _,field:=range row.Fields{
        if field.Go!=nil&&field.Go.Pkg()==owner||typedIRSelectedParseUintTypeExposes(p,field.Type,owner,seen){return true}
    }
    for _,child:=range append(append([]IRTypeID{row.Underlying,row.Elem,row.Key,row.Receiver},row.Params...),row.Results...){
        if typedIRSelectedParseUintTypeExposes(p,child,owner,seen){return true}
    }
    return false
}

// The real dynamic pointer carrier is provider-owned metadata, not a
// grant for a local source NumError declaration, method value, field
// dereference, Error/Unwrap invocation, assertion, or sentinel load.
func(r *typedIRSelectedParseUintCalls) checkMetadata()error{
    s,o:=r.stock,r.native
    p,q:=s.program,s.owner
    fail:=func()error{return fmt.Errorf("different actual selected ParseUint dynamic metadata")}
    if o.q!=q||o.stockTxn!=s||o.stock!=r.owner||o.record==nil||o.ptr==nil||
        o.record.Obj()==nil||o.record.Obj().Pkg()!=r.owner||o.record.Obj()!=r.owner.Scope().Lookup("NumError")||
        !types.Identical(o.ptr.Elem(),o.record)||o.recordID==0||o.pointerID==0||o.pointerID==o.recordID||
        int(o.recordID)>=len(p.Types)||int(o.pointerID)>=len(p.Types)||
        p.Types[o.recordID].ID!=o.recordID||p.Types[o.pointerID].ID!=o.pointerID||
        p.Types[o.recordID].Kind!=IRTypeNamed||p.Types[o.pointerID].Kind!=IRTypePointer||
        p.Types[o.pointerID].Elem!=o.recordID||
        !types.Identical(p.Types[o.recordID].Go,o.record)||!types.Identical(p.Types[o.pointerID].Go,o.ptr)||
        o.errorMethod==nil||o.unwrapMethod==nil||o.errorMethod==o.unwrapMethod||
        o.errorKey==0||o.unwrapKey==0||o.errorKey==o.unwrapKey||o.errorKey!=r.constructors.errorMethod||
        int(o.errorKey)>len(q.methods)||int(o.unwrapKey)>len(q.methods)||len(o.factoryMethods)!=0||o.box==nil||
        o.box.Nil||o.box.ReuseDynamic||!types.Identical(o.box.Source,o.ptr)||
        !types.Identical(o.box.Target,types.Universe.Lookup("error").Type())||
        len(o.box.Required)!=1||o.box.Required[0]!=o.errorKey||o.box.Dynamic==nil||
        o.box.Dynamic.ID!=o.pointerID||!types.Identical(o.box.Dynamic.Go,o.ptr)||
        !o.box.Dynamic.Comparable||!q.boxed[o.pointerID]{return fail()}
    layout,_:=o.record.Underlying().(*types.Struct)
    if layout==nil||layout.NumFields()!=3{return fail()}
    underlying:=p.Types[o.recordID].Underlying
    if underlying==0||int(underlying)>=len(p.Types)||underlying==o.recordID||underlying==o.pointerID||
        p.Types[underlying].ID!=underlying||p.Types[underlying].Kind!=IRTypeStruct||
        !types.Identical(p.Types[underlying].Go,layout)||len(p.Types[underlying].Fields)!=3{return fail()}
    r.metadataTypes=append(r.metadataTypes,o.recordID,underlying,o.pointerID)
    r.metadata=append(r.metadata,o.record.Obj())
    for j,field:=range o.fields{
        row:=p.Types[underlying].Fields[j]
        if field==nil||field!=layout.Field(j)||field.Pkg()!=r.owner||row.Go!=field||row.Name!=field.Name()||
            row.Embedded||row.Tag!=""||row.Type==0||int(row.Type)>=len(p.Types)||
            !types.Identical(p.Types[row.Type].Go,field.Type()){return fail()}
        r.metadata=append(r.metadata,field)
    }
    r.metadata=append(r.metadata,o.errorMethod,o.unwrapMethod)
    expected:=map[*types.Func]struct{key typedIRMethodID;method typedIRNumErrorMethod}{
        o.errorMethod:{o.errorKey,typedIRNumErrorText},
        o.unwrapMethod:{o.unwrapKey,typedIRNumErrorCause},
    }
    observed:=map[*types.Selection]typedIRNumErrorMethod{}
    var dynamic *typedIRDynamicType
    for _,d:=range q.dynamic{
        if d==nil{return fail()}
        if !typedIRSelectedParseUintTypeExposes(p,d.ID,r.owner,map[IRTypeID]bool{}){continue}
        if dynamic!=nil||d!=o.box.Dynamic||d.ID!=o.pointerID||len(d.Methods)!=2{
            return fail()
        }
        dynamic=d
        seen:=map[*types.Func]bool{}
        for _,m:=range d.Methods{
            want,ok:=expected[m.Method]
            if !ok||seen[m.Method]||m.ID!=want.key||m.Selection==nil||
                m.Selection.Obj()!=m.Method||len(m.Selection.Index())!=1||len(m.Index)!=1||
                !types.Identical(m.Selection.Recv(),o.ptr)||
                !types.Identical(m.Signature,o.methodSignature(want.method)){
                return fail()
            }
            seen[m.Method]=true
            if q.demanded[m.ID]{
                if !types.Identical(m.Receiver,o.ptr)||q.nativeNumErrorMethods[m.Selection]!=want.method||
                    q.methodSymbols[m.Selection]!=0{return fail()}
                observed[m.Selection]=want.method
            }
            registered:=q.methods[m.ID-1]
            if registered.ID!=m.ID||registered.IDName!=types.Id(m.Method.Pkg(),m.Method.Name())||
                !types.Identical(registered.Signature,m.Signature){return fail()}
        }
    }
    if dynamic==nil||len(observed)!=len(q.nativeNumErrorMethods){return fail()}
    for selection,method:=range q.nativeNumErrorMethods{if observed[selection]!=method{return fail()}}
    if q.fmtNestedMethods[o.pointerID]!=0||q.fmtNestedRoots[o.pointerID]{return fail()}
    // Only the exact provider's named and pointer registry identities
    // may contain this stock owner. Ordinary structural signatures and
    // primitive/record field type rows can still share their Go types;
    // they do not thereby gain another exported source carrier.
    for _,t:=range p.Types{
        if t.Go==nil||!typedIRSelectedParseUintTypeExposes(p,t.ID,r.owner,map[IRTypeID]bool{})||
            t.ID==o.recordID||t.ID==underlying||t.ID==o.pointerID{continue}
        sig,_:=t.Go.(*types.Signature)
        if sig==nil||sig.Recv()==nil||t.Kind!=IRTypeSignature||!types.Identical(sig.Recv().Type(),o.ptr)||
            (!types.Identical(typedIRSignatureWithoutReceiver(sig),o.methodSignature(typedIRNumErrorText))&&
                !types.Identical(typedIRSignatureWithoutReceiver(sig),o.methodSignature(typedIRNumErrorCause))){return fail()}
        r.metadataTypes=append(r.metadataTypes,t.ID)
    }
    sort.Slice(r.metadataTypes,func(i,j int)bool{return r.metadataTypes[i]<r.metadataTypes[j]})
    return nil
}

type typedIRSelectedParseUintUse struct{
    block IRBlockID
    index,argument int
    instruction IRInstr
}

func typedIRSelectedParseUintOnlyUse(f *IRFunction,value IRValueID)(typedIRSelectedParseUintUse,bool,error){
    var use typedIRSelectedParseUintUse
    if f==nil||value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value{
        return use,false,fmt.Errorf("missing actual selected numeric error value")
    }
    count:=0
    for _,place:=range f.Places[1:]{if place.Base==value||place.Index==value{
        return use,false,fmt.Errorf("actual selected numeric error used by a Place operand")
    }}
    for _,row:=range f.Blocks[1:]{
        for _,v:=range row.Term.Inputs{if v==value{return use,false,fmt.Errorf("actual selected numeric error escapes through a terminator")}}
        for j,i:=range row.Instrs{
            if i.Callee==value{return use,false,fmt.Errorf("actual selected numeric error used as a callable")}
            for k,v:=range i.Inputs{if v==value{
                count++;use=typedIRSelectedParseUintUse{row.ID,j,k,i}
            }}
        }
    }
    if count>1{return use,false,fmt.Errorf("actual selected numeric error has multiple physical consumers")}
    return use,count==1,nil
}

func typedIRSelectedParseUintNilTest(p *IRProgram,f *IRFunction,use typedIRSelectedParseUintUse,value IRValueID)bool{
    i:=use.instruction
    if p==nil||f==nil||f.Body==nil||p.Function(f.Symbol)!=f||
        i.Op!=IRIsNil||use.argument!=0||len(i.Inputs)!=1||i.Inputs[0]!=value||
        len(i.Results)!=1||len(i.Places)!=0||(i.Token!=token.NEQ&&i.Token!=token.EQL)||
        !types.Identical(typedIRMethodSiteValueType(p,f,value),types.Universe.Lookup("error").Type()){return false}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil{return false}
    // A checked nil comparison can have Go's untyped bool result
    // (including a bare short-circuit operand). Do not normalize it
    // or admit arbitrary bool-like values: bind the actual unique
    // original comparison source and its exact checked result type.
    var comparison *ast.BinaryExpr
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,nested:=n.(*ast.FuncLit);nested{return false}
        if c,ok:=n.(*ast.BinaryExpr);ok&&p.SpanNode(c)==i.Span{comparison=c;count++}
        return true
    })
    if count!=1||comparison==nil||comparison.Op!=i.Token{return false}
    checked:=source.Info.TypeOf(comparison)
    basic,ok:=checked.(*types.Basic)
    if !ok||basic==nil||(basic.Kind()!=types.Bool&&basic.Kind()!=types.UntypedBool)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),checked){return false}
    isNil:=func(e ast.Expr)bool{
        id,_:=ast.Unparen(e).(*ast.Ident)
        return id!=nil&&source.Info.Uses[id]==types.Universe.Lookup("nil")&&source.Info.Types[id].IsNil()
    }
    x,y:=isNil(comparison.X),isNil(comparison.Y)
    if x==y{return false}
    operand:=comparison.X
    if x{operand=comparison.Y}
    operand=ast.Unparen(operand)
    if !typedIRMethodSiteIdentical(source.Info.TypeOf(operand),types.Universe.Lookup("error").Type()){return false}
    input,_,ok:=typedIRSelectedValueProducer(f,value)
    if !ok||input.Span!=p.SpanNode(operand){return false}
    _,def,ok:=typedIRSelectedValueProducer(f,i.Results[0])
    return ok&&def.block==use.block&&def.index==use.index
}

func typedIRSelectedParseUintStoreSlot(p *IRProgram,f *IRFunction,use typedIRSelectedParseUintUse,value IRValueID)(typedIRSelectedParseUintErrorSlot,bool){
    var out typedIRSelectedParseUintErrorSlot
    i:=use.instruction
    if i.Op!=IRStore||use.argument!=0||len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Places)!=1{
        return out,false
    }
    id:=i.Places[0]
    if id==0||int(id)>=len(f.Places){return out,false}
    place:=f.Places[id]
    if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
        place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return out,false}
    sym:=p.Symbols[place.Symbol]
    v,_:=sym.Object.(*types.Var)
    if v==nil||sym.ID!=place.Symbol||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
        sym.Type!=place.Type||!types.Identical(typedIRMethodSiteType(p,sym.Type),types.Universe.Lookup("error").Type()){
        return out,false
    }
    slot,ok:=typedIRManualResourceSlotFor(p,f,v,f.Locals)
    if !ok||slot.symbol!=place.Symbol{return out,false}
    return typedIRSelectedParseUintErrorSlot{f,slot.symbol},true
}

// A first selected nil-observed local may receive multiple genuine
// ParseUint error results (including ordinary later reassignment of the
// same local). It cannot have an escaped Place, arbitrary reaching
// error source, interface forwarding, dynamic assertion or return.
// No inference of nonnil from the static interface.
func(r *typedIRSelectedParseUintCalls) checkErrorSlots()error{
    p:=r.stock.program
    fail:=func()error{return fmt.Errorf("unproved selected ParseUint nil-observed source error result")}
    produced:=map[*IRFunction]map[IRValueID]bool{}
    slots:=map[typedIRSelectedParseUintErrorSlot]bool{}
    nilTests:=map[typedIRSelectedParseUintErrorSlot]int{}
    for _,row:=range r.sites{
        f:=row.site.caller
        if produced[f]==nil{produced[f]=map[IRValueID]bool{}}
        if produced[f][row.errorValue]{return fail()}
        produced[f][row.errorValue]=true
        use,ok,err:=typedIRSelectedParseUintOnlyUse(f,row.errorValue);if err!=nil{return err}
        if !ok||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{block:row.site.block,index:row.site.index},
            typedIRStaticCallablePosition{block:use.block,index:use.index}){return fail()}
        if typedIRSelectedParseUintNilTest(p,f,use,row.errorValue){continue}
        slot,ok:=typedIRSelectedParseUintStoreSlot(p,f,use,row.errorValue)
        if !ok{return fail()}
        slots[slot]=true
    }
    for slot:=range slots{
        f:=slot.function
        if f==nil||slot.symbol==0||int(slot.symbol)>=len(p.Symbols)||f.Receiver==slot.symbol{return fail()}
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,id:=range ids{if id==slot.symbol{return fail()}}
        }
        places:=map[IRPlaceID]bool{}
        for _,place:=range f.Places[1:]{if place.Symbol==slot.symbol{
            if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
                place.Type!=p.Symbols[slot.symbol].Type{return fail()}
            places[place.ID]=true
        }}
        if len(places)==0{return fail()}
        for _,place:=range f.Places[1:]{if places[place.Parent]{return fail()}}
        useCount:=map[IRPlaceID]int{}
        declares,stores,loads:=0,0,0
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==slot.symbol{
                if i.Op!=IRDeclare{return fail()};declares++
            }
            for _,id:=range i.Places{
                if !places[id]{continue}
                if len(i.Places)!=1{return fail()}
                useCount[id]++
                switch i.Op{
                case IRStore:
                    stores++
                    if len(i.Inputs)!=1{return fail()}
                    value:=i.Inputs[0]
                    if produced[f][value]{continue}
                    // The only other admissible initial source is a
                    // real zero of the exact canonical error type.
                    op,at,ok:=typedIRSelectedValueProducer(f,value)
                    if !ok||op.Op!=IRZero||len(op.Results)!=1||len(op.Inputs)!=0||
                        !types.Identical(typedIRMethodSiteValueType(p,f,value),types.Universe.Lookup("error").Type())||
                        !typedIRStaticCallableDominates(f,at,typedIRStaticCallablePosition{block:block.ID,index:j})||
                        !typedIRSelectedStockOnlyValueUse(f,value,block.ID,j,false){return fail()}
                case IRLoad:
                    loads++
                    if len(i.Results)!=1||len(i.Inputs)!=0{return fail()}
                    value:=i.Results[0]
                    op,at,ok:=typedIRSelectedValueProducer(f,value)
                    if !ok||at!=(typedIRStaticCallablePosition{block:block.ID,index:j})||!reflect.DeepEqual(op,i){return fail()}
                    use,ok,err:=typedIRSelectedParseUintOnlyUse(f,value);if err!=nil{return err}
                    if !ok||!typedIRSelectedParseUintNilTest(p,f,use,value)||
                        !typedIRStaticCallableDominates(f,at,typedIRStaticCallablePosition{block:use.block,index:use.index}){
                        return fail()
                    }
                    nilTests[slot]++
                default:return fail()
                }
            }
        }}
        if declares!=1||stores==0||loads==0||loads!=nilTests[slot]||len(useCount)!=len(places){return fail()}
        for id:=range places{if useCount[id]!=1{return fail()}}
        r.slots=append(r.slots,slot)
    }
    sort.Slice(r.slots,func(i,j int)bool{
        a,b:=r.slots[i],r.slots[j]
        if a.function.Symbol!=b.function.Symbol{return a.function.Symbol<b.function.Symbol}
        return a.symbol<b.symbol
    })
    return nil
}

func(r *typedIRSelectedParseUintCalls) checkRetainedScope()error{
    s,o:=r.stock,r.native
    p,q:=s.program,s.owner
    fail:=func()error{return fmt.Errorf("different actual selected ParseUint retained observer scope")}
    callers:=map[*types.Package]bool{}
    type sourceUse struct{function *IRFunction; id *ast.Ident}
    allowedIdentifiers:=map[sourceUse]bool{}
    for _,row:=range r.sites{
        a:=row.site
        if a==nil||a.origin!=r.parse||a.source==nil||a.source.Type==nil||a.source.Info==nil||a.expression==nil{return fail()}
        var id *ast.Ident
        switch x:=ast.Unparen(a.expression.Fun).(type){
        case *ast.Ident:id=x
        case *ast.SelectorExpr:id=x.Sel
        }
        if id==nil||a.source.Info.Uses[id]!=r.parse||allowedIdentifiers[sourceUse{a.caller,id}]{return fail()}
        allowedIdentifiers[sourceUse{a.caller,id}]=true;callers[a.source.Type]=true
    }
    if len(callers)==0||len(callers)!=len(o.owners){return fail()}
    for caller:=range callers{if !o.owners[caller]||!q.standardUses[caller][r.owner]{return fail()}}
    for caller,deps:=range q.standardUses{if deps[r.owner]&&!callers[caller]{return fail()}}
    for caller,yes:=range o.owners{if !yes||!callers[caller]{return fail()}}
    metadata:=map[types.Object]bool{}
    for _,obj:=range r.metadata{if obj==nil||metadata[obj]{return fail()};metadata[obj]=true}
    for _,sym:=range p.Symbols{
        obj:=sym.Object
        if obj==nil||obj.Pkg()!=r.owner{continue}
        if obj==r.parse{continue}
        // Exact provider-owned type/field/method registration only;
        // none of these become ordinary local source-use authority.
        if !metadata[obj]||sym.Global&&!sym.External{return fail()}
    }
    exposes:=func(id IRTypeID)bool{
        return id!=0&&int(id)<len(p.Types)&&typedIRSelectedParseUintTypeExposes(p,id,r.owner,map[IRTypeID]bool{})
    }
    for _,f:=range p.Functions{
        if f==nil||len(f.Values)==0||len(f.Places)==0||len(f.Blocks)==0||
            exposes(f.Signature){return fail()}
        for _,v:=range f.Values[1:]{if exposes(v.Type){return fail()}}
        for _,slot:=range append(append(append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Locals...),f.Captures...),f.CapturedCells...){
            if slot==0||int(slot)>=len(p.Symbols)||exposes(p.Symbols[slot].Type){return fail()}
        }
        if f.Receiver!=0&&(int(f.Receiver)>=len(p.Symbols)||exposes(p.Symbols[f.Receiver].Type)){return fail()}
        for _,place:=range f.Places[1:]{
            if exposes(place.Type){return fail()}
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object
                if obj!=nil&&obj.Pkg()==r.owner{return fail()}
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if exposes(i.Type)||exposes(i.DeclaringReceiver){return fail()}
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj!=nil&&obj.Pkg()==r.owner&&(obj!=r.parse||i.Op!=IRCall){return fail()}
        }}
        // Inspect the actual checked lexical frame of every retained
        // source body. An unentered neighboring original source body
        // is still governed by the separate B source-disposition audit,
        // not made callable by this operation receipt.
        if f.Body==nil{continue}
        caller:=p.SourcePackage(f.Package)
        if caller==nil||caller.Info==nil{return fail()}
        bad:=false
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if bad{return false}
            if _,nested:=n.(*ast.FuncLit);nested{return false}
            id,ok:=n.(*ast.Ident)
            if !ok{return true}
            obj:=caller.Info.Uses[id]
            if obj==nil||obj.Pkg()!=r.owner{return true}
            source,frame:=typedIRMethodSiteSourceOwner(s.bindings,f,id)
            if source!=caller||frame==nil||frame!=s.bindings.Graph.Instance(f.Instance){bad=true;return false}
            if obj!=r.parse||!allowedIdentifiers[sourceUse{f,id}]{bad=true}
            return !bad
        })
        if bad{return fail()}
    }
    return nil
}

func prepareTypedIRSelectedParseUintCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,
    owner *types.Package,constructors *typedIRSelectedTextErrorCalls,mode string)(*typedIRSelectedParseUintCalls,error){
    fail:=func()(*typedIRSelectedParseUintCalls,error){return nil,fmt.Errorf("missing actual explicit selected ParseUint nil-observed transaction")}
    if s==nil||s.program==nil||s.owner==nil||!s.matches(s.program,s.owner)||s.owner.inventoryPending||
        s.program.dependencyCapsuleInput==nil||s.program.dependencyCapsuleInput.plan==nil||
        owner==nil||owner.Path()!="strconv"||!owner.Complete()||mode!=typedIRSelectedParseUintNilObserved||
        g==nil||g.program!=s.program||g.planner!=s.owner||g.profile!=s.profile||
        constructors==nil||constructors.stock!=s||constructors.graph!=g||constructors.constructor==nil||
        constructors.errorMethod==0||s.owner.nativeNumError==nil{return fail()}
    plan:=s.program.dependencyCapsuleInput.plan
    actual:=plan.owners[owner.Path()]
    spec:=plan.specs[owner.Path()]
    o:=s.owner.nativeNumError
    if actual==nil||spec==nil||actual.spec!=spec||actual.plan!=plan||spec.Role!="stock_checked"||
        spec.Provider!="stock_strconv_parse_uint"||actual.Package==nil||actual.Package.Type!=owner||
        actual.Export!=owner||actual.Source==nil||len(spec.Supported)!=1||len(actual.supported)!=1||
        o.stock!=owner||o.parse==nil||o.parse!=owner.Scope().Lookup("ParseUint")||
        spec.Supported[0].Name!="ParseUint"||spec.Supported[0].Kind!="function"{return fail()}
    member:=actual.supported[o.parse]
    if member==nil||member.Object!=o.parse||member.spec!=spec.Supported[0]{return fail()}
    if err:=actual.revalidate();err!=nil{return nil,err}
    if err:=constructors.revalidate(s);err!=nil{return nil,err}
    if err:=o.revalidate();err!=nil{return nil,err}
    r:=&typedIRSelectedParseUintCalls{stock:s,graph:g,constructors:constructors,owner:owner,native:o,mode:mode,parse:o.parse}
    if err:=r.checkSource();err!=nil{return nil,err}
    if err:=r.checkMetadata();err!=nil{return nil,err}
    p:=s.program
    for _,f:=range p.Functions{
        if f==nil{return fail()}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=owner{continue}
            if obj!=o.parse||i.Op!=IRCall||len(i.Results)!=2||f.InitOwner||f.Body==nil{
                return nil,irUnsupported(i.Span,"unrepresented selected ParseUint dependency operation")
            }
            call,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,f,block.ID,j,o.parse);if err!=nil{return nil,err}
            edge,err:=typedIRSelectedStockPhysicalImport(g,call.source,i.Span.File,owner,call.expression.Fun);if err!=nil{return nil,err}
            if err=s.checkExternalInstance(i);err!=nil{return nil,err}
            if err=o.checkCall(f,i);err!=nil{return nil,err}
            if !o.owns(p,call.source.Type,owner)||!s.owner.standardUses[call.source.Type][owner]||
                !types.Identical(typedIRMethodSiteValueType(p,f,i.Results[1]),types.Universe.Lookup("error").Type()){
                return fail()
            }
            r.sites=append(r.sites,typedIRSelectedParseUintSite{call,edge,i.Results[1]})
        }}
    }
    if len(r.sites)==0{return nil,fmt.Errorf("missing actual selected ParseUint calls")}
    if err:=r.checkErrorSlots();err!=nil{return nil,err}
    if err:=r.checkRetainedScope();err!=nil{return nil,err}
    return r,nil
}

func(r *typedIRSelectedParseUintCalls) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||s.owner==nil||r.stock!=s||r.native!=s.owner.nativeNumError||!s.matches(s.program,s.owner){
        return fmt.Errorf("different final actual selected ParseUint transaction")
    }
    fresh,err:=prepareTypedIRSelectedParseUintCalls(s,r.graph,r.owner,r.constructors,r.mode);if err!=nil{return err}
    fail:=func()error{return fmt.Errorf("different final actual selected ParseUint receipt")}
    if fresh.parse!=r.parse||fresh.native!=r.native||fresh.public!=r.public||fresh.inner!=r.inner||
        !reflect.DeepEqual(fresh.roots,r.roots)||!reflect.DeepEqual(fresh.metadata,r.metadata)||
        !reflect.DeepEqual(fresh.metadataTypes,r.metadataTypes)||!reflect.DeepEqual(fresh.slots,r.slots)||
        len(fresh.sites)!=len(r.sites){return fail()}
    for j,row:=range r.sites{
        other:=fresh.sites[j]
        if !row.site.same(other.site)||row.importSite!=other.importSite||row.errorValue!=other.errorValue{return fail()}
    }
    return nil
}

func(r *typedIRSelectedParseUintCalls) appendSites(add func(*IRFunction,IRBlockID,int,ast.Expr,string)error)error{
    if r==nil||add==nil{return fmt.Errorf("missing actual selected ParseUint site writer")}
    if err:=r.revalidate(r.stock);err!=nil{return err}
    for _,row:=range r.sites{
        a:=row.site
        if err:=add(a.caller,a.block,a.index,a.expression,"strconv-parse-uint-nil-observed");err!=nil{return err}
    }
    return nil
}

// Deterministic selected source receipt. Native startup/static effect
// ownership is independently retained by the enclosing transaction;
// these cause source rows alone neither imply a native phase nor
// authorize the lazy Rust implementation as a general source-equivalent
// startup action.
type typedIRSelectedParseUintRegionRow struct {
    Package string `json:"package"`
    File string `json:"file"`
    Start int `json:"start"`
    End int `json:"end"`
    SHA256 string `json:"sha256"`
    FileSHA256 string `json:"file_sha256"`
}
func typedIRSelectedParseUintReceiptRegion(r typedIRSelectedParseUintRegion)typedIRSelectedParseUintRegionRow{
    return typedIRSelectedParseUintRegionRow{r.Package,r.File,r.Start,r.End,r.SHA256,r.FileSHA256}
}
type typedIRSelectedParseUintCauseRow struct {
    Role string `json:"role"`
    Variable string `json:"variable"`
    SourceInitOrdinal int `json:"source_init_ordinal"`
    TextSHA256 string `json:"text_sha256"`
    Declaration typedIRSelectedParseUintRegionRow `json:"declaration"`
    RHS typedIRSelectedParseUintRegionRow `json:"rhs"`
}
type typedIRSelectedParseUintSiteRow struct {
    CallerPackage string `json:"caller_package"`
    Function IRSymbolID `json:"function"`
    Instance IRInstanceID `json:"instance"`
    Block IRBlockID `json:"block"`
    Index int `json:"index"`
    ErrorResult IRValueID `json:"error_result"`
    Region typedIRSelectedParseUintRegionRow `json:"region"`
}
type typedIRSelectedParseUintSlotRow struct {
    Function IRSymbolID `json:"function"`
    Symbol IRSymbolID `json:"symbol"`
}
type typedIRSelectedParseUintReceipt struct {
    Schema string `json:"schema"`
    Mode string `json:"mode"`
    Public typedIRSelectedParseUintRegionRow `json:"public_source"`
    Inner typedIRSelectedParseUintRegionRow `json:"private_numeric_source"`
    Causes []typedIRSelectedParseUintCauseRow `json:"cause_sources"`
    ErrorMethod typedIRMethodID `json:"error_method"`
    UnwrapMethod typedIRMethodID `json:"unwrap_method"`
    RecordType IRTypeID `json:"record_type"`
    PointerType IRTypeID `json:"pointer_type"`
    MetadataTypes []IRTypeID `json:"provider_metadata_types"`
    Sites []typedIRSelectedParseUintSiteRow `json:"sites"`
    Slots []typedIRSelectedParseUintSlotRow `json:"nil_observed_error_slots"`
}

func(r *typedIRSelectedParseUintCalls) receipt()(typedIRSelectedParseUintReceipt,error){
    var out typedIRSelectedParseUintReceipt
    if r==nil{return out,fmt.Errorf("missing actual selected ParseUint receipt")}
    if err:=r.revalidate(r.stock);err!=nil{return out,err}
    out=typedIRSelectedParseUintReceipt{
        Schema:"go2rust-selected-parse-uint/v1",Mode:r.mode,
        Public:typedIRSelectedParseUintReceiptRegion(r.public),Inner:typedIRSelectedParseUintReceiptRegion(r.inner),
        ErrorMethod:r.native.errorKey,UnwrapMethod:r.native.unwrapKey,RecordType:r.native.recordID,PointerType:r.native.pointerID,
        MetadataTypes:append([]IRTypeID(nil),r.metadataTypes...),Slots:[]typedIRSelectedParseUintSlotRow{},
    }
    for _,root:=range r.roots{out.Causes=append(out.Causes,typedIRSelectedParseUintCauseRow{
        Role:root.role,Variable:root.variable.Name(),SourceInitOrdinal:root.ordinal,TextSHA256:typedIRManualDigest([]byte(root.text)),
        Declaration:typedIRSelectedParseUintReceiptRegion(root.declaration),RHS:typedIRSelectedParseUintReceiptRegion(root.rhs),
    })}
    for _,row:=range r.sites{
        a:=row.site
        file,span,sha,err:=typedIRSelectedSourceUseRegion(r.stock.program,a.source,a.expression);if err!=nil{return out,err}
        out.Sites=append(out.Sites,typedIRSelectedParseUintSiteRow{
            CallerPackage:a.source.Type.Path(),Function:a.caller.Symbol,Instance:a.caller.Instance,Block:a.block,Index:a.index,
            ErrorResult:row.errorValue,Region:typedIRSelectedParseUintRegionRow{
                Package:a.source.Type.Path(),File:file.Path,Start:span.Start,End:span.End,SHA256:sha,FileSHA256:typedIRManualDigest(file.Source),
            },
        })
    }
    for _,slot:=range r.slots{out.Slots=append(out.Slots,typedIRSelectedParseUintSlotRow{slot.function.Symbol,slot.symbol})}
    return out,nil
}
