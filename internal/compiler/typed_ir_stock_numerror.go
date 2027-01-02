package compiler

// Stock numeric parsing uses the ordinary exported Go *strconv.NumError
// record, pointer and interface ABI. The parser's private category never
// escapes as a public error. This initial single-thread provider supports
// real direct ParseUint, sampled concrete Error/Unwrap methods and default
// read-only sentinel variables. Any attempt to modify/address a stock
// sentinel or use unowned strconv operations is rejected before emission.

import (
    _ "embed"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
    "strings"
)

//go:embed runtime/go_parse_uint_core.rs
var typedIRParseUintCoreRust []byte

//go:embed runtime/go_parse_float_core.rs
var typedIRParseFloatCoreRust []byte

type typedIRNumErrorMethod uint8
const (
    typedIRNumErrorText typedIRNumErrorMethod = iota+1
    typedIRNumErrorCause
)

type typedIRNumErrorSource struct {
    public, inner, errors, stringslite *typedIRStockInventoryReceipt
}

func authenticateTypedIRNumErrorSource(profile *typedIRStockProfile)(*typedIRNumErrorSource,error){
    if profile==nil{return nil,fmt.Errorf("missing native strconv source profile")}
    selected:=[]typedIRStockInventorySpec{
        {path:"strconv",name:"strconv",selected:[]string{"bytealg.go","doc.go","isprint.go","number.go","quote.go"}},
        {path:"internal/strconv",name:"strconv",selected:[]string{"atob.go","atoc.go","atof.go","atofeisel.go","atoi.go","ctoa.go","decimal.go","deps.go","ftoa.go","ftoadbox.go","ftoafixed.go","itoa.go","math.go","pow10tab.go"}},
    }
    // Reuse existing authenticated complete physical source inventory.
    // Do not use its legacy source-shape or numeric admission machinery.
    for i:=range selected{
        selected[i].sources=map[string]string{}
        prefix:="src/"+selected[i].path+"/"
        for path,pin:=range nativeStartupStrconvSources{
            if strings.HasPrefix(path,prefix){
                selected[i].sources[strings.TrimPrefix(path,prefix)]=pin.sha
            }
        }
    }
    pub,err:=authenticateTypedIRStockInventory(profile,selected[0]);if err!=nil{return nil,err}
    inner,err:=authenticateTypedIRStockInventory(profile,selected[1]);if err!=nil{return nil,err}
    if pub.root!=inner.root||!pinnedNativeStartupStrconvSources(pub.root){
        return nil,fmt.Errorf("different pinned strconv physical source inventory")
    }
    pkg:=profile.packages["strconv"]
    hasInner,hasErrors,hasClone:=false,false,false
    for _,dep:=range pkg.Imports{
        if dep=="internal/strconv"{hasInner=true}
        if dep=="errors"{hasErrors=true}
        if dep=="internal/stringslite"{hasClone=true}
    }
    if !hasInner||!hasErrors||!hasClone{return nil,fmt.Errorf("strconv lacks its actual selected error/conversion/clone dependencies")}
    // The public wrapper creates errors.New causes using the same existing
    // private errorString runtime. Pin its actual selected package, without
    // admitting other exported errors operations or registry observers.
    errors,err:=authenticateTypedIRStockInventory(profile,typedIRStockInventorySpec{
        path:"errors",name:"errors",selected:[]string{"errors.go","join.go","wrap.go"},
        sources:map[string]string{
            "errors.go":"865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e",
            "join.go":"87da7c120f71d17e37f110ae1dc6af6493ec841a22ee825e13a6a8024a014dba",
            "wrap.go":"098116636610ae87dd80e49c4dbe6a2b6c37918d7e1af35ded005be621d68a40",
        },
    });if err!=nil{return nil,err}
    // Each public error constructor clones the actual input string via
    // internal/stringslite.Clone. Its pinned private allocation/copy
    // yields the same immutable bytes as the generated raw Vec clone;
    // this is not an admission of unsafe.String or other stringslite APIs.
    clone,err:=authenticateTypedIRStockInventory(profile,typedIRStockInventorySpec{
        path:"internal/stringslite",name:"stringslite",selected:[]string{"strings.go"},
        sources:map[string]string{"strings.go":"764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
    });if err!=nil{return nil,err}
    if errors.root!=pub.root||clone.root!=pub.root||filepath.Join(pub.root,"src","strconv")!=pub.dir{
        return nil,fmt.Errorf("different selected strconv/error/clone source roots")
    }
    return &typedIRNumErrorSource{pub,inner,errors,clone},nil
}
func(a *typedIRNumErrorSource) same(b *typedIRNumErrorSource)bool{
    return a!=nil&&b!=nil&&a.public.same(b.public)&&a.inner.same(b.inner)&&a.errors.same(b.errors)&&a.stringslite.same(b.stringslite)
}

type typedIRNumErrorOwner struct {
    q *typedIRInterfacePlanner
    profile *typedIRStockProfile
    source *typedIRNumErrorSource
    stock *types.Package
    record *types.Named
    ptr *types.Pointer
    fields [3]*types.Var
    parse,errorMethod,unwrapMethod *types.Func
    itoa *types.Func // exact ordinary direct decimal operation only
    atoi,parseInt,parseBool,parseFloat *types.Func // exact ordinary scalar parse operations only
    parseFloatSites map[*IRFunction]map[typedIRFormatFloatPoint]IRInstr // exact admitted physical call ledger
    signedParseFiles *typedIRRecursiveMethodFileIndex
    signedParseFrames map[*IRFunction]*typedIRSignedParseFrame
    formatInt,formatUint *types.Func // exact ordinary direct radix formatting only
    radixFiles *typedIRRecursiveMethodFileIndex
    radixFrames map[*IRFunction]*typedIRSignedParseFrame
    radixUsed bool
    itoaFiles *typedIRRecursiveMethodFileIndex // actual source occurrence index, only on selected uses
    unitItoa *typedIRItoaUnitReceipt // separate exact unit-only decimal route
    itoaReferences []*typedIRItoaReferenceReceipt // separate closed ordinary retained route
    formatFloat *types.Func
    formatFloatFiles *typedIRRecursiveMethodFileIndex
    formatFloatFrames map[*IRFunction]*typedIRFormatFloatFrame
    rangeVar,syntaxVar *types.Var
    errorKey,unwrapKey typedIRMethodID
    box *typedIRInterfaceBox
    recordID,pointerID IRTypeID
    owners map[*types.Package]bool
    stockTxn *preparedTypedIRStock
    factoryMethods map[typedIRFactoryMethodKey]*typedIRFactoryMethodAuthorization
    quoteSites map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite // separate ordinary receiverless call receipts
}

func typedIRNumErrorActualMethod(ptr *types.Pointer,stock *types.Package,name string,result types.Type)(*types.Func,*types.Signature,error){
    selection:=types.NewMethodSet(ptr).Lookup(stock,name)
    if selection==nil||len(selection.Index())!=1{return nil,nil,fmt.Errorf("missing canonical NumError.%s method",name)}
    fn,_:=selection.Obj().(*types.Func)
    if fn==nil||fn.Pkg()!=stock||fn.Origin()!=fn{return nil,nil,fmt.Errorf("different canonical NumError.%s method",name)}
    sig,_:=fn.Type().(*types.Signature)
    if sig==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||
        typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{
        return nil,nil,fmt.Errorf("different canonical NumError.%s receiver",name)
    }
    bound:=typedIRSignatureWithoutReceiver(selection.Type())
    if !irStdSignature(bound,false,nil,[]types.Type{result}){
        return nil,nil,fmt.Errorf("different canonical NumError.%s signature",name)
    }
    return fn,bound,nil
}

func checkedTypedIRNumError(q *typedIRInterfacePlanner,profile *typedIRStockProfile,stock *types.Package)(*typedIRNumErrorOwner,error){
    if q==nil||stock==nil||q.program==nil||q.program.StockProfile!=profile||
        q.program.IntBits!=64||stock.Path()!="strconv"||!q.program.StockPaths[stock.Path()]||q.program.packageIDs[stock]!=0{
        return nil,fmt.Errorf("missing canonical stock strconv type owner")
    }
    n,_:=stock.Scope().Lookup("NumError").(*types.TypeName)
    if n==nil||n.Pkg()!=stock||n.IsAlias(){return nil,fmt.Errorf("missing actual exported strconv.NumError")}
    record,_:=n.Type().(*types.Named)
    if record==nil||record.Obj()!=n||typedIRParamLen(record.TypeParams())!=0{
        return nil,fmt.Errorf("different actual exported strconv.NumError")
    }
    shape,_:=record.Underlying().(*types.Struct)
    if shape==nil||shape.NumFields()!=3{return nil,fmt.Errorf("different actual NumError record layout")}
    errType:=types.Universe.Lookup("error").Type()
    expected:=[]types.Type{types.Typ[types.String],types.Typ[types.String],errType}
    o:=&typedIRNumErrorOwner{q:q,profile:profile,stock:stock,record:record,ptr:types.NewPointer(record),owners:map[*types.Package]bool{}}
    for i,name:=range []string{"Func","Num","Err"}{
        field:=shape.Field(i)
        if field.Name()!=name||field.Pkg()!=stock||field.Embedded()||shape.Tag(i)!=""||
            !types.Identical(field.Type(),expected[i]){return nil,fmt.Errorf("different actual NumError field %d",i)}
        o.fields[i]=field
    }
    var err error
    var textSig,causeSig *types.Signature
    o.errorMethod,textSig,err=typedIRNumErrorActualMethod(o.ptr,stock,"Error",types.Typ[types.String]);if err!=nil{return nil,err}
    o.unwrapMethod,causeSig,err=typedIRNumErrorActualMethod(o.ptr,stock,"Unwrap",errType);if err!=nil{return nil,err}
    if types.NewMethodSet(o.ptr).Len()!=2{return nil,fmt.Errorf("different actual NumError method set")}
    o.errorKey,err=q.nativeErrorMethod();if err!=nil{return nil,err}
    key,err:=q.methodID(o.errorMethod,textSig);if err!=nil||key!=o.errorKey{return nil,fmt.Errorf("different actual NumError error method key")}
    o.unwrapKey,err=q.methodID(o.unwrapMethod,causeSig);if err!=nil{return nil,err}
    o.parse,_=stock.Scope().Lookup("ParseUint").(*types.Func)
    if o.parse==nil||o.parse.Origin()!=o.parse||o.parse.Pkg()!=stock||
        !irStdSignature(typedIRStockCallableSignature(o.parse.Type()),false,
            []types.Type{types.Typ[types.String],types.Typ[types.Int],types.Typ[types.Int]},
            []types.Type{types.Typ[types.Uint64],errType}){
        return nil,fmt.Errorf("different canonical stock ParseUint declaration")
    }
    actual,_:=o.parse.Type().(*types.Signature)
    if actual==nil||actual.Recv()!=nil||typedIRParamLen(actual.RecvTypeParams())!=0{
        return nil,fmt.Errorf("different canonical stock ParseUint owner")
    }
    o.itoa,_=stock.Scope().Lookup("Itoa").(*types.Func)
    if o.itoa==nil||o.itoa.Origin()!=o.itoa||o.itoa.Pkg()!=stock||
        !irStdSignature(typedIRStockCallableSignature(o.itoa.Type()),false,
            []types.Type{types.Typ[types.Int]},[]types.Type{types.Typ[types.String]}){
        return nil,fmt.Errorf("different canonical stock Itoa declaration")
    }
    itoaSig,_:=o.itoa.Type().(*types.Signature)
    if itoaSig==nil||itoaSig.Recv()!=nil||typedIRParamLen(itoaSig.TypeParams())!=0||typedIRParamLen(itoaSig.RecvTypeParams())!=0{
        return nil,fmt.Errorf("different canonical stock Itoa callable owner")
    }
    o.formatFloat,_=stock.Scope().Lookup("FormatFloat").(*types.Func)
    if o.formatFloat==nil||o.formatFloat.Origin()!=o.formatFloat||o.formatFloat.Pkg()!=stock||
        !irStdSignature(typedIRStockCallableSignature(o.formatFloat.Type()),false,
            []types.Type{types.Typ[types.Float64],types.Typ[types.Uint8],types.Typ[types.Int],types.Typ[types.Int]},
            []types.Type{types.Typ[types.String]}){
        return nil,fmt.Errorf("different canonical stock FormatFloat declaration")
    }
    floatSig,_:=o.formatFloat.Type().(*types.Signature)
    if floatSig==nil||floatSig.Recv()!=nil||typedIRParamLen(floatSig.TypeParams())!=0||typedIRParamLen(floatSig.RecvTypeParams())!=0{
        return nil,fmt.Errorf("different canonical stock FormatFloat callable owner")
    }
    if err=o.checkSignedParseDeclarations();err!=nil{return nil,err}
    if err=o.checkRadixDeclarations();err!=nil{return nil,err}
    o.rangeVar,_=stock.Scope().Lookup("ErrRange").(*types.Var)
    o.syntaxVar,_=stock.Scope().Lookup("ErrSyntax").(*types.Var)
    for _,v:=range []*types.Var{o.rangeVar,o.syntaxVar}{
        if v==nil||v.Pkg()!=stock||!types.Identical(v.Type(),errType){return nil,fmt.Errorf("different actual strconv sentinel declaration")}
    }
    if o.rangeVar==o.syntaxVar{return nil,fmt.Errorf("aliased actual strconv sentinel declarations")}
    o.recordID=q.program.TypeID(o.record)
    o.pointerID=q.program.TypeID(o.ptr)
    return o,nil
}
func(o *typedIRNumErrorOwner) symbol(id IRSymbolID)types.Object{
    if o==nil||id==0||int(id)>=len(o.q.program.Symbols){return nil}
    return o.q.program.Symbols[id].Object
}
func(o *typedIRNumErrorOwner) value(f *IRFunction,id IRValueID,want types.Type)bool{
    actual,err:=irInterfaceValueType(o.q.program,f,id)
    return err==nil&&types.Identical(actual,want)
}
func(o *typedIRNumErrorOwner) sentinel(obj types.Object)string{
    if obj==nil{return ""}
    if obj==o.rangeVar{return "Range"}
    if obj==o.syntaxVar{return "Syntax"}
    return ""
}
func(o *typedIRNumErrorOwner) method(fn *types.Func)typedIRNumErrorMethod{
    if fn==o.errorMethod{return typedIRNumErrorText}
    if fn==o.unwrapMethod{return typedIRNumErrorCause}
    return 0
}
func(o *typedIRNumErrorOwner) methodSignature(method typedIRNumErrorMethod)*types.Signature{
    switch method{
    case typedIRNumErrorText:return typedIRSignatureWithoutReceiver(o.errorMethod.Type())
    case typedIRNumErrorCause:return typedIRSignatureWithoutReceiver(o.unwrapMethod.Type())
    }
    return nil
}
func(o *typedIRNumErrorOwner) checkCall(f *IRFunction,i IRInstr)error{
    p:=o.q.program
    errType:=types.Universe.Lookup("error").Type()
    if o.symbol(i.Symbol)!=o.parse||i.Op!=IRCall||i.Instance==0||i.Callee!=0||
        i.Receiver!=IRReceiverNone||i.Closure!=0||i.Spread||i.Ellipsis||
        len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=3||
        (len(i.Results)!=0&&len(i.Results)!=2)||i.Type==0||int(i.Type)>=len(p.Types)||
        !o.value(f,i.Inputs[0],types.Typ[types.String])||!o.value(f,i.Inputs[1],types.Typ[types.Int])||
        !o.value(f,i.Inputs[2],types.Typ[types.Int]){
        return irUnsupported(i.Span,"different actual canonical stock ParseUint call")
    }
    declared,callable:=typedIRStockFunctionSignatures(o.parse,p.Types[i.Type].Go)
    if declared==nil||callable==nil||!types.Identical(declared,callable)||
        (len(i.Results)==2&&(!o.value(f,i.Results[0],types.Typ[types.Uint64])||!o.value(f,i.Results[1],errType))){
        return irUnsupported(i.Span,"different actual ParseUint typed result tuple")
    }
    return nil
}
// The already authenticated public strconv.Number wrapper and internal
// strconv.Itoa implement signed decimal for the pinned 64-bit int. Own
// only this direct ordinary source call: no retained function, method,
// changed base, named/interface conversion, or other strconv operation.
func(o *typedIRNumErrorOwner) checkItoa(f *IRFunction,i IRInstr)error{
    if o==nil||o.q==nil||o.q.program==nil||o.stockTxn==nil||o.stockTxn.program!=o.q.program||
        o.stockTxn.owner!=o.q||o.stockTxn.bindings==nil||o.stockTxn.bindings.Graph==nil||f==nil{
        return irUnsupported(i.Span,"missing actual ordinary stock Itoa owner")
    }
    p:=o.q.program
    if !typedIRChannelOrdinaryOwnership(p)||(!typedIRMathPureOrdinaryCommand(p,o.profile)&&o.unitItoa==nil)||p.IntBits!=64||
        o.symbol(i.Symbol)!=o.itoa||i.Op!=IRCall||i.Instance==0||i.Callee!=0||
        i.Receiver!=IRReceiverNone||i.Closure!=0||i.DeclaringReceiver!=0||i.Spread||i.Ellipsis||
        len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=1||len(i.Results)>1||
        i.Type==0||int(i.Type)>=len(p.Types)||!o.value(f,i.Inputs[0],types.Typ[types.Int])||
        (len(i.Results)==1&&!o.value(f,i.Results[0],types.Typ[types.String])){
        return irUnsupported(i.Span,"different actual canonical ordinary stock Itoa call")
    }
    declared,callable:=typedIRStockFunctionSignatures(o.itoa,p.Types[i.Type].Go)
    if declared==nil||callable==nil||!types.Identical(declared,callable){
        return irUnsupported(i.Span,"different actual stock Itoa typed callable")
    }
    if err:=o.stockTxn.checkExternalInstance(i);err!=nil{return err}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Info==nil||source.Type==nil{return irUnsupported(i.Span,"missing checked stock Itoa source import")}
    imported:=false
    for _,dep:=range source.Type.Imports(){if dep==o.stock{imported=true}}
    if !imported{return irUnsupported(i.Span,"missing actual canonical stock Itoa import")}
    b:=o.stockTxn.bindings
    if o.itoaFiles==nil{o.itoaFiles=newTypedIRRecursiveMethodFileIndex(p)}
    expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(x ast.Expr)bool{
        call,yes:=ast.Unparen(x).(*ast.CallExpr)
        if !yes||len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
        var id *ast.Ident
        switch fun:=ast.Unparen(call.Fun).(type){
        case *ast.SelectorExpr:id=fun.Sel
        case *ast.Ident:id=fun
        }
        if id==nil||source.Info.Uses[id]!=o.itoa{return false}
        ref,valid:=b.Graph.Resolve(f.Instance,call.Fun)
        return valid&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance&&ref.Origin==o.itoa&&
            ref.Signature!=nil&&types.Identical(ref.Signature,declared)
    },o.itoaFiles)
    if !ok||expr==nil||owner!=source{return irUnsupported(i.Span,"different actual checked stock Itoa source occurrence")}
    if !typedIRMathPureOrdinaryCommand(p,o.profile){return o.unitItoa.checkSite(o,f,i)}
    if o.unitItoa!=nil{return irUnsupported(i.Span,"unexpected ordinary unit Itoa receipt in command")}
    return nil
}

func(o *typedIRNumErrorOwner) checkMethodRef(f *IRFunction,i IRInstr)(typedIRNumErrorMethod,error){
    p:=o.q.program
    fn,_:=o.symbol(i.Symbol).(*types.Func)
    method:=o.method(fn)
    if method==0||i.Op!=IRMethodRef||i.Instance==0||i.Callee!=0||i.Closure!=0||
        (i.Receiver!=IRReceiverPointer&&i.Receiver!=IRReceiverConstraint)||i.Spread||i.Ellipsis||len(i.Places)!=0||
        len(i.Inputs)!=1||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types)||
        (i.Receiver==IRReceiverPointer&&(i.DeclaringReceiver!=0||len(i.FieldPath)!=0||!o.value(f,i.Inputs[0],o.ptr))){
        return 0,irUnsupported(i.Span,"expected actual sampled NumError pointer method")
    }
    sig:=o.methodSignature(method)
    if i.Receiver==IRReceiverConstraint{
        if o.stockTxn==nil||o.stockTxn.program!=p||o.stockTxn.owner!=o.q{
            return 0,irUnsupported(i.Span,"missing actual checked NumError constraint receiver owner")
        }
        if err:=typedIRCheckNativePointerMethodRef(o.stockTxn.bindings,f,i,fn,o.ptr,sig);err!=nil{return 0,err}
    }
    result,err:=irInterfaceValueType(p,f,i.Results[0])
    if err!=nil||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig)||!typedIRStockBoundSignatureMatches(result,sig){
        return 0,irUnsupported(i.Span,"different actual NumError bound callable")
    }
    return method,nil
}
func(o *typedIRNumErrorOwner) sentinelLoad(f *IRFunction,i IRInstr)(string,IRSymbolID,error){
    // Other ordinary fields of the exported NumError record are not
    // external stock globals. Only exact canonical package variables.
    variant:="";var symbol IRSymbolID
    for _,id:=range i.Places{
        if id==0||int(id)>=len(f.Places){continue}
        place:=f.Places[id]
        if place.Kind!=IRPlaceSymbol{continue}
        obj:=o.symbol(place.Symbol)
        if obj==nil||obj.Pkg()!=o.stock{continue}
        v:=o.sentinel(obj)
        if v==""{return "",0,irUnsupported(i.Span,"unowned strconv package storage")}
        if variant!=""||i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||
            !o.value(f,i.Results[0],types.Universe.Lookup("error").Type())||
            place.Type==0||int(place.Type)>=len(o.q.program.Types)||
            o.q.program.Types[place.Type].Go==nil||!types.Identical(o.q.program.Types[place.Type].Go,types.Universe.Lookup("error").Type()){
            return "",0,irUnsupported(i.Span,"stock strconv sentinel mutation/address not yet implemented")
        }
        variant,symbol=v,place.Symbol
    }
    return variant,symbol,nil
}

// Source-only ownership is explicit in the v3 capsule. A generated
// package can retain a physical original import of strconv in bodies
// that were never selected. Do not manufacture NumError storage or
// method keys from that import. The unchanged ordinary provider still
// handles actual supported operation/type demand outside this exact
// supported-empty source role.
func(s *preparedTypedIRStock) noDemandPrivateNumErrors(stock *types.Package)(bool,error){
    if s==nil||s.program==nil||s.owner==nil{return false,fmt.Errorf("missing actual strconv source transaction")}
    p,q:=s.program,s.owner
    in:=p.dependencyCapsuleInput
    if in==nil||in.plan==nil||!in.plan.localV3(){return false,nil}
    plan:=in.plan
    if stock==nil||stock.Path()!="strconv"||q.program!=p||s.bindings==nil||
        s.bindings.Program!=p||s.bindings.Graph==nil||p.localSourceDisposition==nil||
        p.localSourceDisposition!=plan.localDisposition{
        return false,fmt.Errorf("different actual v3 strconv source transaction")
    }
    owner:=plan.owner(stock.Path())
    if owner==nil||owner.spec==nil||owner.row==nil||owner.Package==nil||owner.Package.Type!=stock{
        return false,fmt.Errorf("different actual selected v3 strconv owner")
    }
    if owner.spec.Provider!="implementation_private"{return false,nil}
    if owner.spec.Role!="stock_inventory"||!owner.row.Standard||owner.Source!=nil||owner.Export!=stock||
        len(owner.supported)!=0||!p.StockPaths[stock.Path()]||p.packageIDs[stock]!=0||
        q.nativeNumError!=nil||len(q.nativeNumErrorMethods)!=0{
        return false,fmt.Errorf("different explicit supported-empty strconv source/descriptor scope")
    }
    if err:=owner.revalidate();err!=nil{return false,err}
    ownedPackage:=func(pkg *types.Package)bool{return pkg!=nil&&(pkg==stock||pkg.Path()==stock.Path())}
    ownedObject:=func(obj types.Object)bool{
        if typedIRImportOnlyAbsent(obj){return false}
        if ownedPackage(obj.Pkg()){return true}
        if pn,ok:=obj.(*types.PkgName);ok{return ownedPackage(pn.Imported())}
        return false
    }
    // Read only the actual already-interned carrier registry, not an
    // opaque resource's private original Go underlying layout. A
    // independently demanded strconv nominal or callable still refuses.
    var checkType func(types.Type)bool
    seen:=map[types.Type]bool{}
    checkTuple:=func(t *types.Tuple)bool{
        if t==nil{return false}
        for j:=0;j<t.Len();j++{v:=t.At(j);if ownedObject(v)||checkType(v.Type()){return true}}
        return false
    }
    checkType=func(t types.Type)bool{
        if typedIRImportOnlyAbsent(t)||seen[t]{return false};seen[t]=true
        switch v:=t.(type){
        case *types.Named:
            if ownedObject(v.Obj())||ownedObject(v.Origin().Obj()){return true}
            if args:=v.TypeArgs();args!=nil{for j:=0;j<args.Len();j++{if checkType(args.At(j)){return true}}}
            // Underlying children are separately interned by IRType.
            // The exact resource nominal terminal has no such children.
        case *types.Alias:
            if ownedObject(v.Obj())||ownedObject(v.Origin().Obj()){return true}
            if args:=v.TypeArgs();args!=nil{for j:=0;j<args.Len();j++{if checkType(args.At(j)){return true}}}
            return checkType(v.Rhs())
        case *types.Pointer:return checkType(v.Elem())
        case *types.Array:return checkType(v.Elem())
        case *types.Slice:return checkType(v.Elem())
        case *types.Chan:return checkType(v.Elem())
        case *types.Map:return checkType(v.Key())||checkType(v.Elem())
        case *types.Tuple:return checkTuple(v)
        case *types.Struct:
            for j:=0;j<v.NumFields();j++{f:=v.Field(j);if ownedObject(f)||checkType(f.Type()){return true}}
        case *types.Signature:
            if r:=v.Recv();r!=nil&&(ownedObject(r)||checkType(r.Type())){return true}
            return checkTuple(v.Params())||checkTuple(v.Results())
        case *types.Interface:
            v.Complete()
            for j:=0;j<v.NumMethods();j++{m:=v.Method(j);if ownedObject(m)||checkType(m.Type()){return true}}
            for j:=0;j<v.NumEmbeddeds();j++{if checkType(v.EmbeddedType(j)){return true}}
        case *types.TypeParam:return ownedObject(v.Obj())||checkType(v.Constraint())
        case *types.Union:
            for j:=0;j<v.Len();j++{if checkType(v.Term(j).Type()){return true}}
        }
        return false
    }
    for _,t:=range p.Types[1:]{
        if checkType(t.Go){return false,fmt.Errorf("supported-empty strconv has actual retained type metadata demand")}
    }
    for _,sym:=range p.Symbols[1:]{
        if ownedObject(sym.Object){return false,fmt.Errorf("supported-empty strconv has actual retained symbol demand")}
    }
    for _,deps:=range q.standardUses{
        for dep,used:=range deps{if used&&ownedPackage(dep){return false,fmt.Errorf("supported-empty strconv has actual standard operation demand")}}
    }
    for _,inst:=range s.bindings.Graph.Instances(){
        if inst==nil{return false,fmt.Errorf("missing actual selected strconv instance census")}
        if ownedObject(inst.Origin)||checkType(inst.Signature){return false,fmt.Errorf("supported-empty strconv has actual instance demand")}
        for _,arg:=range inst.Args{if checkType(arg){return false,fmt.Errorf("supported-empty strconv has actual instance type argument demand")}}
    }
    for _,cl:=range s.bindings.Graph.Closures(){
        if cl==nil{return false,fmt.Errorf("missing actual strconv closure census")}
        if checkType(cl.Signature){return false,fmt.Errorf("supported-empty strconv has actual closure signature demand")}
        for _,cap:=range cl.Captures{if ownedObject(cap.Var)||checkType(cap.Type){return false,fmt.Errorf("supported-empty strconv has actual closure capture demand")}}
    }
    for _,refs:=range s.bindings.Graph.refs{for _,ref:=range refs{
        if ownedObject(ref.Origin)||checkType(ref.Signature)||checkType(ref.ReceiverType)||checkType(ref.DeclaredReceiver)||
            (ref.Selection!=nil&&ownedObject(ref.Selection.Obj())){
            return false,fmt.Errorf("supported-empty strconv has actual callable demand")
        }
    }}
    for _,d:=range q.dynamic{
        if d==nil{return false,fmt.Errorf("missing actual strconv dynamic type census")}
        if checkType(d.Go){return false,fmt.Errorf("supported-empty strconv has actual dynamic type demand")}
        for _,m:=range d.Methods{
            if ownedObject(m.Method)||checkType(m.Signature)||checkType(m.Receiver)||
                (m.Selection!=nil&&ownedObject(m.Selection.Obj())){
                return false,fmt.Errorf("supported-empty strconv has actual dynamic method demand")
            }
        }
    }
    for sel:=range q.methodSymbols{
        if sel==nil{return false,fmt.Errorf("missing actual strconv selected method census")}
        if ownedObject(sel.Obj())||checkType(sel.Recv())||checkType(sel.Type()){
            return false,fmt.Errorf("supported-empty strconv has actual selected method demand")
        }
    }
    // The enclosing same-graph source/IR/effect observer transaction
    // must still exclude every actual member/crossing and grant no
    // strconv startup or operation. This is only the preparatory
    // absence of an eager native object and its synthetic metadata.
    return true,nil
}

// Prepare on the actual q/instance graph before dynamic method roots.
// All emitted direct uses and places are checked, including source
// initializers and closure bodies. No Go unsafe/concurrent/manual route
// is admitted by this profile. The default sentinel state is immutable
// only in this explicitly checked subset; it is not a general claim
// about the actual exported Go variables.
func(s *preparedTypedIRStock) prepareNumErrors()(*typedIRNumErrorOwner,error){
    p,q:=s.program,s.owner
    var stock *types.Package
    imported:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual strconv caller source")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="strconv"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{continue}
            if stock!=nil&&stock!=dep{return nil,fmt.Errorf("different canonical strconv package identities")}
            stock=dep;imported[pkg.Source.Type]=true
        }
    }
    if stock==nil{return nil,nil}
    canonical,err:=q.actualStockPackage("strconv");if err!=nil{return nil,err}
    if canonical!=stock{return nil,fmt.Errorf("different canonical strconv package owner")}
    private,err:=s.noDemandPrivateNumErrors(stock);if err!=nil{return nil,err};if private{return nil,nil}
    o,err:=checkedTypedIRNumError(q,s.profile,stock);if err!=nil{return nil,err}
    o.source,err=authenticateTypedIRNumErrorSource(s.profile);if err!=nil{return nil,err}
    o.stockTxn=s
    o.factoryMethods=map[typedIRFactoryMethodKey]*typedIRFactoryMethodAuthorization{}
    o.itoaReferences,err=o.collectItoaReferences();if err!=nil{return nil,err}
    for _,f:=range p.Functions{
        src:=p.SourcePackage(f.Package)
        if src==nil||src.Type==nil{return nil,fmt.Errorf("missing actual strconv call source")}
        for _,id:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){
            if o.sentinel(o.symbol(id))!=""{return nil,fmt.Errorf("stock strconv sentinel capture/address not yet implemented")}
        }
        for _,place:=range f.Places[1:]{
            if place.Parent!=0&&int(place.Parent)<len(f.Places)&&o.sentinel(o.symbol(f.Places[place.Parent].Symbol))!=""{
                return nil,irUnsupported(place.Span,"stock strconv sentinel projected address not yet implemented")
            }
        }
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            _,sym,err:=o.sentinelLoad(f,i);if err!=nil{return nil,err}
            if sym!=0{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock strconv sentinel import")}
                if err=q.recordStandardUse(f.Package,sym);err!=nil{return nil,err}
                o.owners[src.Type]=true
            }
            obj:=o.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=stock{continue}
            // Actual function and method use sites only. A stock
            // record field used by ordinary memory lowering is not an
            // exported package global or a callable provider use.
            fn,_:=obj.(*types.Func)
            if fn==nil{
                if o.sentinel(obj)!=""{return nil,irUnsupported(i.Span,"unsupported stock strconv sentinel use")}
                continue
            }
            if o.quoteKind(fn)!=""{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock strconv quote callable import")}
                if err=o.recordQuoteSite(f,block.ID,j,fn);err!=nil{return nil,err}
            }else if fn==o.formatFloat{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock FormatFloat callable import")}
                if _,err=o.checkFormatFloat(f,i);err!=nil{return nil,err}
            }else if fn==o.itoa{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock Itoa callable import")}
                if i.Op==IRFuncRef{
                    // The separate immutable source/formal roster was checked
                    // above; rejoin this exact formation, never a direct call.
                    if len(o.itoaReferences)!=1||o.itoaReferences[0].ref.caller!=f||o.itoaReferences[0].ref.block!=block.ID||
                        o.itoaReferences[0].ref.index!=j||len(i.Results)!=1||o.itoaReferences[0].ref.instruction.Results[0]!=i.Results[0]{return nil,irUnsupported(i.Span,"unproved actual retained stock Itoa formation")}
                }else{
                    if !typedIRMathPureOrdinaryCommand(p,o.profile)&&o.unitItoa==nil&&typedIRMathPureOrdinaryUnit(p,o.profile){
                        o.unitItoa,err=prepareTypedIRItoaUnitReceipt(o);if err!=nil{return nil,err}
                    }
                    if err=o.checkItoa(f,i);err!=nil{return nil,err}
                }
            }else if o.radixFormatKind(fn)!=0{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock radix formatting import")}
                if _,err=o.checkRadixFormat(f,i);err!=nil{return nil,err}
                o.radixUsed=true
            }else if fn==o.parse||o.signedParseKind(fn)!=0{
                if !imported[src.Type]{return nil,irUnsupported(i.Span,"missing actual stock strconv callable import")}
                if fn==o.parse{
                    if err=o.checkCall(f,i);err!=nil{return nil,err}
                }else if err=o.checkSignedParse(f,i);err!=nil{return nil,err}
                if fn==o.parseFloat{if err=o.recordParseFloatSite(f,i);err!=nil{return nil,err}}
                if o.box==nil{
                    o.box,err=q.Box(o.ptr,types.Universe.Lookup("error").Type());if err!=nil{return nil,err}
                    if o.box.Dynamic==nil||o.box.Dynamic.ID!=o.pointerID{return nil,fmt.Errorf("different actual strconv parse dynamic pointer")}
                }
            }else{
                method,err:=o.checkMethodRef(f,i);if err!=nil{return nil,err}
                // A direct native Error call itself invokes the live
                // nested Error interface method; request the actual
                // transitive key before the fixed point.
                if method==typedIRNumErrorText{q.demanded[o.errorKey]=true}
            }
            if err=s.checkExternalInstance(i);err!=nil{return nil,err}
            if imported[src.Type]{
                if err=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                o.owners[src.Type]=true
                continue
            }
            // Direct parse operations still require the caller's own import.
            // Only a checked sampled concrete method may instead have
            // its actual declaring source factory result import edge.
            if fn==o.parse||fn==o.itoa||fn==o.formatFloat||o.signedParseKind(fn)!=0||o.radixFormatKind(fn)!=0||o.quoteKind(fn)!=""{return nil,irUnsupported(i.Span,"missing actual stock strconv callable import")}
            auth,err:=prepareTypedIRFactoryMethodAuthorization(s,f,i,o.record.Obj())
            if err!=nil{return nil,err}
            key:=typedIRFactoryMethodKey{fn:f,result:i.Results[0]}
            if o.factoryMethods[key]!=nil{return nil,fmt.Errorf("duplicate actual NumError factory method site")}
            if err=auth.recordSourceEdge(s);err!=nil{return nil,err}
            o.factoryMethods[key]=auth
            o.owners[auth.exposure.owner.Type]=true
        }}
    }
    return o,nil
}

func(o *typedIRNumErrorOwner) owns(p *IRProgram,source,dep *types.Package)bool{
    return o!=nil&&o.q!=nil&&o.q.program==p&&p.StockProfile==o.profile&&dep==o.stock&&
        o.source!=nil&&o.owners[source]&&(o.unitItoa==nil||o.unitItoa.matches(o)&&o.unitItoa.source.Type==source)
}
func(o *typedIRNumErrorOwner) revalidate()error{
    if o==nil{return nil}
    if o.q==nil{return fmt.Errorf("different final NumError provider source owner")}
    return o.revalidatePrepared(o.q.stock)
}
// The native returned family's own bound transaction is rejoined before
// q.stock is installed; that check does not itself authorize emission.
func(o *typedIRNumErrorOwner) revalidatePrepared(s *preparedTypedIRStock)error{
    if o==nil{return nil}
    if o.q==nil||o.q.program.StockProfile!=o.profile{return fmt.Errorf("different final NumError provider source owner")}
    now,err:=authenticateTypedIRNumErrorSource(o.profile);if err!=nil{return err}
    if !o.source.same(now){return fmt.Errorf("different final strconv/error source inventory")}
    if o.unitItoa!=nil{if err=o.unitItoa.revalidate(o);err!=nil{return err}}
    if err=o.revalidateParseFloatSitesAt(s);err!=nil{return err}
    if err=o.revalidateItoaReferences();err!=nil{return err}
    if err=o.revalidateQuoteSites(s);err!=nil{return err}
    for _,auth:=range o.factoryMethods{
        if auth==nil||auth.exposure==nil||!o.ownsFactoryMethod(auth.exposure.caller,auth.original){
            return fmt.Errorf("different final NumError factory method source owner")
        }
    }
    return nil
}

func(o *typedIRNumErrorOwner) ownsFactoryMethod(f *IRFunction,i IRInstr)bool{
    if o==nil||o.q==nil||o.stockTxn==nil||o.q.stock!=o.stockTxn||
        !o.stockTxn.matches(o.q.program,o.q)||f==nil||len(i.Results)!=1{return false}
    if _,err:=o.checkMethodRef(f,i);err!=nil{return false}
    auth:=o.factoryMethods[typedIRFactoryMethodKey{fn:f,result:i.Results[0]}]
    if auth==nil||auth.exposure==nil||auth.recheck(o.stockTxn,f,i)!=nil{return false}
    owner:=auth.exposure.owner
    return owner!=nil&&o.owns(o.q.program,owner.Type,o.stock)&&o.q.ownsStandardImport(owner.Type,o.stock)
}

// Dynamic method owner is called only from the shared actual selection
// root/bind traversal. For promoted methods, the checked receiver
// projection is still emitted by the shared interface renderer.
func(q *typedIRInterfacePlanner) numErrorDynamicMethod(m typedIRMethodBinding,declaring types.Type)(typedIRNumErrorMethod,error){
    o:=q.nativeNumError
    if o==nil||m.Method==nil||m.Method.Pkg()!=o.stock{return 0,nil}
    method:=o.method(m.Method)
    if method==0||!types.Identical(declaring,o.ptr)||m.Selection==nil||
        !types.Identical(m.Signature,o.methodSignature(method)){
        return 0,fmt.Errorf("different actual dynamic NumError method/receiver")
    }
    if method==typedIRNumErrorText&&m.ID!=o.errorKey||
        method==typedIRNumErrorCause&&m.ID!=o.unwrapKey{
        return 0,fmt.Errorf("different actual dynamic NumError method key")
    }
    return method,nil
}

func(e irRustEmitter) numErrorMethodCall(method typedIRNumErrorMethod,receiver string)(string,error){
    o:=e.interfaces.nativeNumError
    if o==nil{return "",fmt.Errorf("missing final NumError observer owner")}
    f:=func(i int)string{return irInterfaceField(i,o.fields[i])}
    switch method{
    case typedIRNumErrorCause:
        return fmt.Sprintf("((%s).deref_place().load()).%s",receiver,f(2)),nil
    case typedIRNumErrorText:
        // The actual live record is copied at invocation. Do not retain
        // a Place borrow across the actual nested Error callback.
        return fmt.Sprintf("{ let record = (%s).deref_place().load(); let mut message=b\"strconv.\".to_vec(); message.extend_from_slice(&record.%s); message.extend_from_slice(b\": parsing \"); message.extend_from_slice(&crate::go_fmt_scalar::strconv_quote(&record.%s)); message.extend_from_slice(b\": \"); let cause=record.%s.bind_method::<(),Vec<u8>>(%s).expect(\"Go error method dispatch\").call(()); message.extend_from_slice(&cause); message }",
            receiver,f(0),f(1),f(2),irStdMethod(o.errorKey)),nil
    }
    return "",fmt.Errorf("unknown actual NumError observer")
}
func(e irRustEmitter) numErrorInstruction(i IRInstr)(string,bool,error){
    o:=e.interfaces.nativeNumError
    if o==nil||o.q!=e.interfaces||e.fn==nil{return "",false,nil}
    variant,_,err:=o.sentinelLoad(e.fn,i);if err!=nil{return "",true,err}
    if variant!=""{
        source:=e.p.SourcePackage(e.fn.Package)
        if source==nil||!o.owns(e.p,source.Type,o.stock){return "",true,irUnsupported(i.Span,"missing final prepared strconv sentinel owner")}
        return fmt.Sprintf("%s = crate::go_interface_std::strconv_error(crate::go_interface_std::StrconvError::%s,%s);",e.value(i.Results[0]),variant,irStdMethod(o.errorKey)),true,nil
    }
    obj:=o.symbol(i.Symbol)
    if obj==nil||obj.Pkg()!=o.stock{return "",false,nil}
    fn,_:=obj.(*types.Func)
    if fn==nil{return "",false,nil}
    src:=e.p.SourcePackage(e.fn.Package)
    if src==nil||src.Type==nil{return "",true,irUnsupported(i.Span,"missing final prepared NumError callable source")}
    if o.quoteKind(fn)!=""{
        code,err:=o.quoteInstruction(e,i,fn);return code,true,err
    }
    if fn==o.formatFloat{
        if !o.owns(e.p,src.Type,o.stock){return "",true,irUnsupported(i.Span,"missing final prepared stock FormatFloat owner")}
        mode,err:=o.checkFormatFloat(e.fn,i);if err!=nil{return "",true,err}
        if len(i.Results)==0{return fmt.Sprintf("let _ = %s;",e.value(i.Inputs[0])),true,nil}
        return fmt.Sprintf("%s = crate::go_fmt_scalar::format_stock_shortest_float(%s, %du8, %du8);",e.value(i.Results[0]),e.value(i.Inputs[0]),mode.verb,mode.bits),true,nil
    }
    if fn==o.itoa{
        if !o.owns(e.p,src.Type,o.stock){return "",true,irUnsupported(i.Span,"missing final prepared stock Itoa owner")}
        if i.Op==IRFuncRef{return o.itoaReferenceInstruction(e,i)}
        if err=o.checkItoa(e.fn,i);err!=nil{return "",true,err}
        // The argument was already evaluated by the ordinary SSA producer.
        // A discarded decimal result has no further observable effect.
        if len(i.Results)==0{return fmt.Sprintf("let _ = %s;",e.value(i.Inputs[0])),true,nil}
        return fmt.Sprintf("%s = format!(\"{}\", %s).into_bytes();",e.value(i.Results[0]),e.value(i.Inputs[0])),true,nil
    }
    radixKind:=o.radixFormatKind(fn)
    if radixKind!=0{
        if !o.radixUsed||!o.owns(e.p,src.Type,o.stock){return "",true,irUnsupported(i.Span,"missing final prepared stock radix formatting owner")}
        base,err:=o.checkRadixFormat(e.fn,i);if err!=nil{return "",true,err}
        if len(i.Results)==0{return fmt.Sprintf("let _ = %s;",e.value(i.Inputs[0])),true,nil}
        helper:="format_uint"
        if radixKind==typedIRRadixFormatInt{helper="format_int"}
        return fmt.Sprintf("%s = crate::go_format_radix_core::%s(%s,%du8);",e.value(i.Results[0]),helper,e.value(i.Inputs[0]),base),true,nil
    }
    signedKind:=o.signedParseKind(fn)
    if fn!=o.parse&&signedKind==0{
        method,err:=o.checkMethodRef(e.fn,i);if err!=nil{return "",true,err}
        if !o.owns(e.p,src.Type,o.stock)&&!o.ownsFactoryMethod(e.fn,i){
            return "",true,irUnsupported(i.Span,"missing final prepared NumError method owner")
        }
        a,r,err:=e.interfaceMethodTypes(o.methodSignature(method));if err!=nil{return "",true,err}
        _,capture,project,err:=e.nativePointerMethodReceiver(i);if err!=nil{return "",true,err}
        body,err:=e.numErrorMethodCall(method,"receiver");if err!=nil{return "",true,err}
        return fmt.Sprintf("%s = { %scrate::go_callable::Func::<%s,%s>::new(move |arguments:%s| -> %s { %s%s }) };",
            e.value(i.Results[0]),capture,a,r,a,r,project,body),true,nil
    }
    if !o.owns(e.p,src.Type,o.stock){
        return "",true,irUnsupported(i.Span,"missing final prepared NumError callable owner")
    }
    if fn==o.parse{
        if err=o.checkCall(e.fn,i);err!=nil{return "",true,err}
    }else if err=o.checkSignedParse(e.fn,i);err!=nil{return "",true,err}
    if fn==o.parseFloat&&!o.matchesParseFloatSite(e.fn,i){return "",true,irUnsupported(i.Span,"different final prepared ParseFloat site")}
    if o.box==nil||o.box.Dynamic==nil{return "",true,fmt.Errorf("missing actual native strconv parse box producer")}
    boxed,err:=e.interfaceBoxExpression(o.box,"native_num_error");if err!=nil{return "",true,err}
    f:=func(i int)string{return irInterfaceField(i,o.fields[i])}
    key:=irStdMethod(o.errorKey)
    // The pure scalar kernel returns the actual scalar result even on an error.
    // Every category below creates the real fresh exported pointer
    // and ordinary dynamic error box; no fake bool/text error.
    parseName,parseExpr:="",""
    switch signedKind{
    case typedIRSignedParseAtoi:
        parseName="Atoi"
        parseExpr="crate::go_parse_uint_core::parse_int(&input,10,0)"
    case typedIRSignedParseInt:
        parseName="ParseInt"
        parseExpr=fmt.Sprintf("crate::go_parse_uint_core::parse_int(&input,%s,%s)",e.value(i.Inputs[1]),e.value(i.Inputs[2]))
    case typedIRStockScalarParseFloat:
        parseName="ParseFloat"
        parseExpr=fmt.Sprintf("crate::go_parse_float_core::parse_float(&input,%s)",e.value(i.Inputs[1]))
    case typedIRStockScalarParseBool:
        parseName="ParseBool"
        parseExpr="crate::go_parse_uint_core::parse_bool(&input)"
    default:
        parseName="ParseUint"
        parseExpr=fmt.Sprintf("crate::go_parse_uint_core::parse_uint(&input,%s,%s)",e.value(i.Inputs[1]),e.value(i.Inputs[2]))
    }
    code:=fmt.Sprintf("{ let input=(%s).clone(); let (number,fault)=%s; let error=match fault { None=>crate::go_interface::InterfaceValue::nil(), Some(fault)=>{ use crate::go_parse_uint_core::ParseUintFault; let cause=match fault { ParseUintFault::Syntax=>crate::go_interface_std::strconv_error(crate::go_interface_std::StrconvError::Syntax,%s), ParseUintFault::Range=>crate::go_interface_std::strconv_error(crate::go_interface_std::StrconvError::Range,%s), ParseUintFault::Base(n)=>crate::go_interface_std::new_text_error(format!(\"invalid base {}\",n).into_bytes(),%s), ParseUintFault::BitSize(n)=>crate::go_interface_std::new_text_error(format!(\"invalid bit size {}\",n).into_bytes(),%s) }; let native_num_error=crate::go_memory::Ptr::new(crate::go_memory_types::%s { %s:b\"%s\".to_vec(), %s:input, %s:cause }); %s } }; (number,error) }",
        e.value(i.Inputs[0]),parseExpr,key,key,key,key,e.memoryRecordName(o.recordID),f(0),parseName,f(1),f(2),boxed)
    if len(i.Results)==0{return "let _ = "+code+";",true,nil}
    return fmt.Sprintf("{ let (number,error)=%s; %s=number; %s=error; }",code,e.value(i.Results[0]),e.value(i.Results[1])),true,nil
}
