package compiler

import (
    _ "embed"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
)

// Stock ABI mapping is a table of checked canonical Go package objects
// and parameter/result signatures. It is not keyed by caller, module,
// function-body shape or fixture. Unknown external call semantics remain
// explicit unsupported operations of the generic backend.

//go:embed runtime/go_interface_std.rs
var typedIRInterfaceStdRuntime []byte

type typedIRStdCallKind uint8
const (
    typedIRStdErrorNew typedIRStdCallKind = iota+1
    typedIRStdPrint
    typedIRStdPrintln
    typedIRStdPrintf
    typedIRStdSprintf
    typedIRStdIOCopy
    typedIRStdIOReadAtLeast
    typedIRStdIOReadFull
    typedIRStdErrorf
    typedIRStdErrorUnwrap
    typedIRStdErrorIs
    typedIRStdErrorJoin
    typedIRStdSprint
    typedIRStdSprintln
    typedIRStdIOWriteString
)
type typedIRStdCallPlan struct{
    kind typedIRStdCallKind
    errorMethod,stringer,formatter,unwrapMethod typedIRMethodID
    isMethod,unwrapManyMethod typedIRMethodID
    read,write,writeTo,readFrom,writeString typedIRMethodID
}

func (q *typedIRInterfacePlanner) nativeErrorMethod()(typedIRMethodID,error){
    keys,err:=q.required(types.Universe.Lookup("error").Type())
    if err!=nil{return 0,err}
    if len(keys)!=1{return 0,fmt.Errorf("checked builtin Go error method set is not canonical")}
    return keys[0],nil
}
func (q *typedIRInterfacePlanner) nativeInterfaceMethod(pkg *types.Package,name string)(types.Type,typedIRMethodID,error){
    if pkg==nil{return nil,0,fmt.Errorf("missing native interface package")}
    obj,_:=pkg.Scope().Lookup(name).(*types.TypeName)
    if obj==nil||obj.Pkg()!=pkg{return nil,0,fmt.Errorf("missing checked native interface %s.%s",pkg.Path(),name)}
    keys,err:=q.required(obj.Type());if err!=nil{return nil,0,err}
    if len(keys)!=1{return nil,0,fmt.Errorf("unexpected native method set %s.%s",pkg.Path(),name)}
    return obj.Type(),keys[0],nil
}
func irStdSignature(sig *types.Signature,variadic bool,params,results []types.Type)bool{
    if sig==nil||sig.Recv()!=nil||sig.Variadic()!=variadic||sig.Params().Len()!=len(params)||sig.Results().Len()!=len(results){return false}
    for i,t:=range params{if t==nil||!types.Identical(sig.Params().At(i).Type(),t){return false}}
    for i,t:=range results{if t==nil||!types.Identical(sig.Results().At(i).Type(),t){return false}}
    return true
}

// The actual canonical fmt export object may be reachable through an
// original source package's imports even when that source only calls
// testing.T formatting methods. Never invent a package identity.
func (q *typedIRInterfacePlanner) actualStockPackage(path string)(*types.Package,error){
    if !q.program.StockPaths[path]{return nil,nil}
    seen:=map[*types.Package]bool{}
    queue:=[]*types.Package{}
    for _,pkg:=range q.program.Packages{if pkg.Source!=nil&&pkg.Source.Type!=nil{queue=append(queue,pkg.Source.Type)}}
    var result *types.Package
    for len(queue)!=0{
        pkg:=queue[0];queue=queue[1:]
        if pkg==nil||seen[pkg]{continue};seen[pkg]=true
        if pkg.Path()==path&&q.program.packageIDs[pkg]==0{
            if result!=nil&&result!=pkg{return nil,fmt.Errorf("stock package has conflicting checked type identities: %s",path)}
            result=pkg
        }
        queue=append(queue,pkg.Imports()...)
    }
    return result,nil
}

// Shared testing/std fmt method contract. For a testing-only export
// graph without fmt's type object, the exported String() string
// structural key is still exact. Formatter key zero means no actual
// fmt.State identity available and the dynamic family proof refuses
// possible Format methods; the runtime never invents such a method.
func (q *typedIRInterfacePlanner) nativeFormatContract(formatted bool)(*typedIRStdCallPlan,error){
    plan:=&typedIRStdCallPlan{kind:typedIRStdPrintln}
    if formatted{plan.kind=typedIRStdSprintf}
    key,err:=q.nativeErrorMethod();if err!=nil{return nil,err};plan.errorMethod=key
    pkg,err:=q.actualStockPackage("fmt");if err!=nil{return nil,err}
    if pkg!=nil&&!pkg.Complete(){
        // A testing-only gc export may reference the real fmt package
        // without populating its public scope. Complete that exact
        // package via the loader's already configured export importer
        // (same frozen go-list export metadata), not a second importer
        // or an invented Formatter identity.
        p:=q.program
        if p==nil||p.Compiler==nil||p.Compiler.ext==nil||p.StockProfile==nil||
            !p.StockPaths["fmt"]||p.packageIDs[pkg]!=0{
            return nil,fmt.Errorf("incomplete canonical fmt package lacks its actual stock export owner")
        }
        source,ok:=p.StockProfile.packages["fmt"]
        if !ok||!source.Standard||!source.Goroot||source.ImportPath!="fmt"||
            source.Name!="fmt"||source.ForTest!=""||source.Export==""{
            return nil,fmt.Errorf("incomplete canonical fmt package lacks its selected stock export")
        }
        completed,err:=p.Compiler.ext.Import("fmt")
        if err!=nil{return nil,fmt.Errorf("complete actual stock fmt export: %w",err)}
        if completed!=pkg||!completed.Complete(){
            return nil,fmt.Errorf("different or incomplete canonical fmt export identity")
        }
        pkg=completed
    }
    if pkg!=nil{
        _,key,err:=q.nativeInterfaceMethod(pkg,"Stringer");if err!=nil{return nil,err};plan.stringer=key
        _,key,err=q.nativeInterfaceMethod(pkg,"Formatter");if err!=nil{return nil,err};plan.formatter=key
    }else{
        sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(types.NewVar(0,nil,"",types.Typ[types.String])),false)
        fn:=types.NewFunc(0,nil,"String",sig)
        key,err:=q.methodID(fn,sig);if err!=nil{return nil,err};plan.stringer=key
    }
    return plan,nil
}

// Called only by a canonical native method owner, after checking its
// actual receiver and variadic Go signature. The supplied operands are
// the same original IR ValueIDs (receiver already separately staged).
// This shares actual scalar/format-string proof, dynamic demand and
// runtime piece construction with the std fmt call route.
func (q *typedIRInterfacePlanner) proveNativeFormatOperands(fn *IRFunction,i IRInstr,formatted bool,operands []IRValueID)(*typedIRStdCallPlan,error){
    plan,err:=q.nativeFormatContract(formatted);if err!=nil{return nil,err}
    shape:=i;shape.Inputs=operands
    q.demandStandardMethods(plan)
    if err:=q.proveNativeFmtDomain(fn,shape,plan);err!=nil{return nil,err}
    return plan,nil
}

func (q *typedIRInterfacePlanner) standardInterfaceCall(id IRSymbolID)(*typedIRStdCallPlan,error){
    if id==0||int(id)>=len(q.program.Symbols){return nil,nil}
    s:=q.program.Symbols[id]
    fn,_:=s.Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return nil,nil}
    pkg:=fn.Pkg()
    if q.program.packageIDs[pkg]!=0||!q.program.StockPaths[pkg.Path()]{return nil,nil} // an actual translated package owns its original body
    sig,_:=fn.Type().(*types.Signature)
    errType:=types.Universe.Lookup("error").Type()
    intType:=types.Typ[types.Int]
    bytesType:=types.NewSlice(types.Typ[types.Byte])
    p:=&typedIRStdCallPlan{}
    switch pkg.Path(){
    case "errors":
        switch fn.Name(){
        case "New":
            if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{errType}){
                return nil,fmt.Errorf("unexpected canonical errors.New signature")
            }
            p.kind=typedIRStdErrorNew
        case "Join":
            if !irStdSignature(sig,true,[]types.Type{types.NewSlice(errType)},[]types.Type{errType}){
                return nil,fmt.Errorf("unexpected canonical errors.Join signature")
            }
            p.kind=typedIRStdErrorJoin
            key,err:=q.nativeErrorManyUnwrapMethod();if err!=nil{return nil,err};p.unwrapManyMethod=key
        case "Unwrap":
            if !irStdSignature(sig,false,[]types.Type{errType},[]types.Type{errType}){
                return nil,fmt.Errorf("unexpected canonical errors.Unwrap signature")
            }
            p.kind=typedIRStdErrorUnwrap
            key,err:=q.nativeSingleErrorUnwrapMethod();if err!=nil{return nil,err}
            p.unwrapMethod=key
        case "Is":
            if !irStdSignature(sig,false,[]types.Type{errType,errType},[]types.Type{types.Typ[types.Bool]}){
                return nil,fmt.Errorf("unexpected canonical errors.Is signature")
            }
            p.kind=typedIRStdErrorIs
            key,err:=q.nativeSingleErrorUnwrapMethod();if err!=nil{return nil,err};p.unwrapMethod=key
            key,err=q.nativeErrorIsMethod();if err!=nil{return nil,err};p.isMethod=key
            // The exact multi-unwrap identity is used only by the native
            // errors.Join container; other dynamic multi-unwrappers remain refused.
            key,err=q.nativeErrorManyUnwrapMethod();if err!=nil{return nil,err};p.unwrapManyMethod=key
        default:return nil,nil
        }
    case "fmt":
        switch fn.Name(){
        case "Print":p.kind=typedIRStdPrint
        case "Println":p.kind=typedIRStdPrintln
        case "Printf":p.kind=typedIRStdPrintf
        case "Sprintf":p.kind=typedIRStdSprintf
        case "Sprint":
            actual,err:=q.actualStockPackage("fmt");if err!=nil{return nil,err}
            if actual!=pkg||!pkg.Complete()||fn.Origin()!=fn{return nil,fmt.Errorf("different actual canonical fmt.Sprint declaration")}
            p.kind=typedIRStdSprint
        case "Sprintln":
            actual,err:=q.actualStockPackage("fmt");if err!=nil{return nil,err}
            if actual!=pkg||!pkg.Complete()||fn.Origin()!=fn{return nil,fmt.Errorf("different actual canonical fmt.Sprintln declaration")}
            p.kind=typedIRStdSprintln
        case "Errorf":p.kind=typedIRStdErrorf
        default:return nil,nil
        }
        params:=[]types.Type{types.NewSlice(types.Universe.Lookup("any").Type())}
        results:=[]types.Type{intType,errType}
        if p.kind==typedIRStdPrintf||p.kind==typedIRStdSprintf||p.kind==typedIRStdErrorf{
            params=append([]types.Type{types.Typ[types.String]},params...)
        }
        if p.kind==typedIRStdSprintf||p.kind==typedIRStdSprint||p.kind==typedIRStdSprintln{results=[]types.Type{types.Typ[types.String]}}
        if p.kind==typedIRStdErrorf{
            results=[]types.Type{errType}
            key,err:=q.nativeSingleErrorUnwrapMethod();if err!=nil{return nil,err}
            p.unwrapMethod=key
        }
        if !irStdSignature(sig,true,params,results){return nil,fmt.Errorf("unexpected canonical fmt signature")}
        _,key,err:=q.nativeInterfaceMethod(pkg,"Stringer");if err!=nil{return nil,err}
        p.stringer=key
        _,key,err=q.nativeInterfaceMethod(pkg,"Formatter");if err!=nil{return nil,err}
        p.formatter=key
    case "io":
        if fn.Name()=="WriteString"{
            actual,err:=q.actualStockPackage("io");if err!=nil{return nil,err}
            if actual!=pkg||!pkg.Complete()||fn.Origin()!=fn{return nil,fmt.Errorf("different actual canonical io.WriteString declaration")}
            writer,key,err:=q.nativeInterfaceMethod(pkg,"Writer");if err!=nil{return nil,err};p.write=key
            stringWriter,key,err:=q.nativeInterfaceMethod(pkg,"StringWriter");if err!=nil{return nil,err};p.writeString=key
            wi,ok:=writer.Underlying().(*types.Interface);si,ok2:=stringWriter.Underlying().(*types.Interface)
            if !ok||!ok2||wi.NumMethods()!=1||si.NumMethods()!=1||
                wi.Method(0).Name()!="Write"||si.Method(0).Name()!="WriteString"||
                !irStdSignature(typedIRSignatureWithoutReceiver(wi.Method(0).Type().(*types.Signature)),false,[]types.Type{bytesType},[]types.Type{intType,errType})||
                !irStdSignature(typedIRSignatureWithoutReceiver(si.Method(0).Type().(*types.Signature)),false,[]types.Type{types.Typ[types.String]},[]types.Type{intType,errType})||
                !irStdSignature(sig,false,[]types.Type{writer,types.Typ[types.String]},[]types.Type{intType,errType}){
                return nil,fmt.Errorf("unexpected canonical io.WriteString/Writer/StringWriter signature")
            }
            p.kind=typedIRStdIOWriteString
            break
        }
        switch fn.Name(){
        case "Copy":p.kind=typedIRStdIOCopy
        case "ReadAtLeast":p.kind=typedIRStdIOReadAtLeast
        case "ReadFull":p.kind=typedIRStdIOReadFull
        default:return nil,nil
        }
        reader,key,err:=q.nativeInterfaceMethod(pkg,"Reader");if err!=nil{return nil,err};p.read=key
        writer,key,err:=q.nativeInterfaceMethod(pkg,"Writer");if err!=nil{return nil,err};p.write=key
        _,key,err=q.nativeInterfaceMethod(pkg,"WriterTo");if err!=nil{return nil,err};p.writeTo=key
        _,key,err=q.nativeInterfaceMethod(pkg,"ReaderFrom");if err!=nil{return nil,err};p.readFrom=key
        params:=[]types.Type{reader,bytesType};result:=intType
        if p.kind==typedIRStdIOCopy{params=[]types.Type{writer,reader};result=types.Typ[types.Int64]}
        if p.kind==typedIRStdIOReadAtLeast{params=append(params,intType)}
        if !irStdSignature(sig,false,params,[]types.Type{result,errType}){return nil,fmt.Errorf("unexpected canonical %s signature",fn.FullName())}
    default:return nil,nil
    }
    key,err:=q.nativeErrorMethod();if err!=nil{return nil,err}
    p.errorMethod=key
    return p,nil
}

// Record a real checked native operation in the original source package.
// The final package startup coordinator can substitute only a directly
// imported stock package whose native provider is actually used; an
// unused blank import or unsupported type-only dependency is not
// silently turned into a no-op startup.
func (q *typedIRInterfacePlanner) recordStandardUse(pk IRPackageID,symbol IRSymbolID) error{
    if pk==0||int(pk)>=len(q.program.Packages)||symbol==0||int(symbol)>=len(q.program.Symbols){return fmt.Errorf("invalid native import owner")}
    src:=q.program.Packages[pk].Source
    obj:=q.program.Symbols[symbol].Object
    if src==nil||src.Type==nil||obj==nil||obj.Pkg()==nil{return fmt.Errorf("missing checked native import package")}
    dep:=obj.Pkg();source:=src.Type
    found:=false
    for _,d:=range source.Imports(){if d==dep{found=true;break}}
    if !found||!q.program.StockPaths[dep.Path()]||q.program.packageIDs[dep]!=0{
        return fmt.Errorf("native operation is not from the same checked direct stock import")
    }
    if q.standardUses[source]==nil{q.standardUses[source]=make(map[*types.Package]bool)}
    q.standardUses[source][dep]=true
    return nil
}

func (q *typedIRInterfacePlanner) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.program==nil||source==nil||dep==nil||q.program.packageIDs[source]==0||
        q.program.packageIDs[dep]!=0||!q.program.StockPaths[dep.Path()]{
        return false
    }
    // The actual canonical unsafe pseudo-package has no runtime
    // initializer. Admit only a complete checked layout-query use
    // census, not arbitrary raw unsafe source or foreign linkage.
    if dep==types.Unsafe{return typedIRLayoutOnlyUnsafeImport(q.program,source,dep)}
    // Canonical runtime constants are checked source facts; the distinct
    // scheduler receipt admits only its exact direct Gosched call. No
    // ordinary symbol use can substitute for this complete source census.
    if dep.Path()=="runtime"{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.runtimeTarget!=nil&&
            q.stock.runtimeTarget.ownsStandardImport(source,dep)
    }
    // This startup class has its own independently authenticated
    // source edge. Even a real native call cannot substitute a missing
    // no-work receipt for a registered package.
    if q.stock!=nil&&q.stock.noopStartup.registered(dep.Path()){
        return q.stock.matches(q.program,q)&&q.stock.noopStartup.owns(q.program,q,source,dep)
    }
    // The checked static WaitGroup lifecycle and exact stock startup
    // projection have no other ordinary sync import authority.
    if dep.Path()=="sync"&&q.stock!=nil&&q.stock.waitGroup!=nil{
        return q.stock.matches(q.program,q)&&q.standardUses[source][dep]&&q.stock.waitGroup.owns(source,dep)
    }
    // A real private stock initializer is not an ordinary operation
    // receipt or a no-work waiver. A direct canonical iter import must
    // have its own checked actual startup edge.
    if dep.Path()=="iter"{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.iterStartup!=nil&&
            q.stock.iterStartup.ownsStandardImport(q.program,source,dep)
    }
    // A checked ordinary constant-return reduction can leave a selected
    // canonical atomic import with no runtime operation. Its independent
    // startup-only receipt owns only this import edge, not standardUses.
    // Rejoin the actual prepared graph and exact installed source; the
    // active operation path and every other import remain unchanged.
    if q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.atomics!=nil&&q.stock.atomics.startupOnlyOwners[source]&&
        q.stock.atomics.ownsStandardImport(source,dep){
        return q.stock.atomics.recheckSource()==nil
    }
    // Math is not a no-work stock package. The exact independently
    // authenticated selected source permits a constant-only import
    // edge without a runtime operation. The distinct active-call
    // owner still requires the physical standardUses ledger.
    if dep.Path()=="unicode"&&q.stock!=nil&&q.stock.unicodePure!=nil{
        return q.stock.matches(q.program,q)&&q.standardUses[source][dep]&&q.stock.unicodePure.owns(source,dep)
    }
    if dep.Path()=="math"{
        if q.stock==nil||!q.stock.matches(q.program,q)||q.stock.mathPure==nil{return false}
        if !q.standardUses[source][dep]&&q.stock.mathPure.ownsConstantStandardImport(source,dep){return true}
        return q.standardUses[source][dep]&&q.stock.mathPure.ownsStandardImport(source,dep)
    }
    // The ordinary raw-string Index projection must retain its own
    // exact selected source and direct-call owner. Reader-only and
    // all other preexisting package paths remain unchanged.
    if dep.Path()=="sort"{
        if q.stock==nil||!q.stock.matches(q.program,q)||q.stock.sortInts==nil{return false}
        if !q.standardUses[source][dep]{return q.stock.sortInts.ownsDormant(source,dep)}
        return q.stock.sortInts.owns(source,dep)
    }
    if dep.Path()=="strings"&&q.stock!=nil&&q.stock.stringBuilder!=nil{
        return q.standardUses[source][dep]&&q.stock.matches(q.program,q)&&q.stock.stringBuilder.owns(source,dep)
    }
    if dep.Path()=="bufio"&&q.stock!=nil&&q.stock.scanner!=nil{
        return q.stock.matches(q.program,q)&&q.standardUses[source][dep]&&q.stock.scanner.owns(source,dep)
    }
    if dep.Path()=="path"{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.standardUses[source][dep]&&q.stock.pathJoin.owns(source,dep)
    }
    if dep.Path()=="strings"&&q.stock!=nil&&q.stock.stringIndex!=nil{
        return q.standardUses[source][dep]&&q.stock.matches(q.program,q)&&q.stock.stringIndex.owns(source,dep)
    }
    // An ordinary flag source edge owns only the actual prepared Bool/Parse
    // transaction and its exact non-lazy stock action. A physical call
    // alone is not authority to skip the real stock initialization.
    if dep.Path()=="flag"{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.flagBool.owns(source,dep)
    }
    if dep.Path()=="log"{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.ordinaryLog.owns(source,dep)
    }
    // An independently checked ordinary folded-only os.Args importer
    // has no executable os operation and must own its redundant startup
    // edge separately. Preserve the generic/dormant fallback below.
    if dep.Path()=="os"&&q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.processExit!=nil&&q.stock.processExit.foldedOwners[source]>0{
        return q.stock.processExit.ownsFoldedStandardImport(q.stock,source,dep)
    }
    // One ordinary finalized flag command can carry a separately
    // checked redundant source-only relative strconv edge. No operation
    // ledger entry or general strconv startup bypass is created.
    if dep.Path()=="strconv"&&!q.standardUses[source][dep]{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.flagBool.ownsRedundantStrconv(source,dep)
    }
    // The earlier actual fmt import is explicitly retained. Consume
    // only the final flag startup-only receipt when no earlier physical
    // fmt operation was independently recorded.
    if dep.Path()=="fmt"&&!q.standardUses[source][dep]{
        return q.stock!=nil&&q.stock.matches(q.program,q)&&q.stock.flagBool.ownsDormantFmt(source,dep)
    }
    if !q.standardUses[source][dep]{return false}
    if dep.Path()=="io"&&(q.stock==nil||!q.stock.matches(q.program,q)||!q.stock.ioStartup.owns(q.program,dep)){
        return false
    }
    if dep.Path()=="strconv"&&(q.stock==nil||!q.stock.matches(q.program,q)||!q.nativeNumError.owns(q.program,source,dep)){
        return false
    }
    for _,d:=range source.Imports(){
        if d==dep{return true}
    }
    return false
}

func (q *typedIRInterfacePlanner) demandStandardMethods(p *typedIRStdCallPlan){
    switch p.kind{
    case typedIRStdPrint,typedIRStdPrintln,typedIRStdPrintf,typedIRStdSprintf,typedIRStdSprintln,typedIRStdErrorf:
        q.demanded[p.errorMethod]=true
        q.demanded[p.stringer]=true
    case typedIRStdErrorJoin:
        q.demanded[p.errorMethod]=true
    case typedIRStdErrorUnwrap:
        q.demanded[p.unwrapMethod]=true
    case typedIRStdErrorIs:
        q.demanded[p.isMethod]=true
        q.demanded[p.unwrapMethod]=true
    case typedIRStdIOCopy:
        q.demanded[p.read]=true
        q.demanded[p.write]=true
        q.demanded[p.writeTo]=true
        q.demanded[p.readFrom]=true
    case typedIRStdIOReadAtLeast,typedIRStdIOReadFull:
        q.demanded[p.read]=true
    case typedIRStdIOWriteString:
        q.demanded[p.write]=true
        q.demanded[p.writeString]=true
    }
}

func irStdMethod(key typedIRMethodID)string{return fmt.Sprintf("crate::go_interface::MethodKey(%d)",key)}
func (e *irRustEmitter) interfaceStandardCall(i IRInstr)(string,bool,error){
    plan,err:=e.interfaces.standardInterfaceCall(i.Symbol);if err!=nil{return "",true,err}
    if plan==nil{return "",false,nil}
    args:=make([]string,len(i.Inputs));for j,v:=range i.Inputs{args[j]="("+e.value(v)+").clone()"}
    var call string
    switch plan.kind{
    case typedIRStdErrorNew:
        if len(args)!=1||len(i.Results)>1{return "",true,fmt.Errorf("malformed errors.New IR call")}
        call=fmt.Sprintf("crate::go_interface_std::new_text_error(%s,%s)",args[0],irStdMethod(plan.errorMethod))
    case typedIRStdErrorf,typedIRStdErrorUnwrap,typedIRStdErrorIs,typedIRStdErrorJoin:
        if e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces)||
            !e.interfaces.stock.errorWrapping.owns(e.interfaces.stock,e.fn,i){
            return "",true,fmt.Errorf("missing prepared actual typed error-wrapping operation")
        }
        if plan.kind==typedIRStdErrorJoin{
            if len(args)!=1||len(i.Results)>1||plan.errorMethod==0||plan.unwrapManyMethod==0{return "",true,fmt.Errorf("malformed errors.Join IR call")}
            call=fmt.Sprintf("crate::go_interface_std::join_errors(%s,%s,%s)",args[0],irStdMethod(plan.errorMethod),irStdMethod(plan.unwrapManyMethod))
        }else if plan.kind==typedIRStdErrorUnwrap{
            if len(args)!=1||len(i.Results)>1{return "",true,fmt.Errorf("malformed errors.Unwrap IR call")}
            call=fmt.Sprintf("crate::go_interface_std::unwrap_error(%s,%s)",args[0],irStdMethod(plan.unwrapMethod))
        }else if plan.kind==typedIRStdErrorIs{
            if len(args)!=2||len(i.Results)>1||plan.isMethod==0||plan.unwrapMethod==0||plan.unwrapManyMethod==0{
                return "",true,fmt.Errorf("malformed errors.Is IR call")
            }
            call=fmt.Sprintf("crate::go_interface_std::is_error(%s,%s,crate::go_interface_std::ErrorIsKeys { is_method: %s, unwrap: %s, unwrap_many: %s }).expect(\"checked Go errors.Is domain\")",
                args[0],args[1],irStdMethod(plan.isMethod),irStdMethod(plan.unwrapMethod),irStdMethod(plan.unwrapManyMethod))
        }else{
            if len(args)!=2||len(i.Results)>1{return "",true,fmt.Errorf("malformed fmt.Errorf IR call")}
            site:=typedIRFmtSite{fn:e.fn,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
            pieces,ok:=e.interfaces.fmtPieces[site];wrap,proved:=e.interfaces.errorfWraps[site]
            if !ok||!proved{return "",true,fmt.Errorf("missing actual fmt.Errorf format/wrap proof")}
            wrapped:="None"
            if wrap>=0{wrapped=fmt.Sprintf("Some(%dusize)",wrap)}
            keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
            call="crate::go_interface_std::formatted_error(&("+args[1]+").to_vec(),"+typedIRFmtRustPieces(pieces)+","+keys+","+irStdMethod(plan.unwrapMethod)+","+wrapped+").expect(\"checked Go error formatter domain\")"
        }
    case typedIRStdPrint,typedIRStdPrintln:
        if len(i.Results)!=0{return "",true,fmt.Errorf("typed-ir fmt print return/error transport is not yet implemented")}
        if len(i.Inputs)!=1{return "",true,fmt.Errorf("native fmt print requires the actual packed variadic slice")}
        if _,ok:=e.interfaces.fmtPieces[typedIRFmtSite{fn:e.fn,format:0,pack:i.Inputs[0],symbol:i.Symbol}];!ok{
            return "",true,fmt.Errorf("missing checked actual plain fmt domain")
        }
        t,err:=irInterfaceValueType(e.p,e.fn,i.Inputs[0]);if err!=nil{return "",true,err}
        if !types.Identical(t,types.NewSlice(types.Universe.Lookup("any").Type())){
            return "",true,fmt.Errorf("native fmt print requires the checked []any argument")
        }
        target:="crate::go_interface_std::print_discard"
        if e.p.exampleCapture!=nil{
            if err:=e.p.exampleCapture.reserve(*e,i);err!=nil{return "",true,err}
            target="crate::go_typed_example::print_discard"
        }
        call=fmt.Sprintf("%s(&(%s).to_vec(),%t,crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }).expect(\"unsupported Go default formatter\")",target,args[0],plan.kind==typedIRStdPrintln,irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
    case typedIRStdSprint:
        if e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces)||len(i.Inputs)!=1{
            return "",true,fmt.Errorf("missing actual direct ordinary fmt.Sprint call receipt")
        }
        site:=typedIRFmtSite{fn:e.fn,format:0,pack:i.Inputs[0],symbol:i.Symbol}
        if _,ok:=e.interfaces.fmtPieces[site];!ok{return "",true,fmt.Errorf("missing checked actual direct fmt.Sprint pack")}
        // Recheck the same immutable actual direct scalar pack, not
        // an inferred callback family or standalone import grant.
        if err:=e.interfaces.proveNativeFmtDomainWithSprintPhase(e.fn,i,plan,e.sprintPhase);err!=nil{return "",true,err}
        keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
        call="crate::go_interface_std::print_bytes(&("+args[0]+").to_vec(),false,"+keys+").expect(\"checked direct Go fmt.Sprint domain\")"
    case typedIRStdSprintln:
        if e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces)||len(i.Inputs)!=1||len(i.Results)>1{
            return "",true,fmt.Errorf("missing actual direct ordinary fmt.Sprintln call receipt")
        }
        site:=typedIRFmtSite{fn:e.fn,format:0,pack:i.Inputs[0],symbol:i.Symbol}
        if _,ok:=e.interfaces.fmtPieces[site];!ok{return "",true,fmt.Errorf("missing checked actual direct fmt.Sprintln pack")}
        if err:=e.interfaces.proveNativeFmtDomain(e.fn,i,plan);err!=nil{return "",true,err}
        keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
        call="crate::go_interface_std::print_bytes(&("+args[0]+").to_vec(),true,"+keys+").expect(\"checked direct Go fmt.Sprintln domain\")"
    case typedIRStdPrintf,typedIRStdSprintf:
        if len(i.Inputs)!=2{return "",true,fmt.Errorf("typed fmt format requires actual string and packed []any")}
        site:=typedIRFmtSite{fn:e.fn,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
        pieces,ok:=e.interfaces.fmtPieces[site];if !ok{return "",true,fmt.Errorf("missing checked actual fmt directive domain")}
        function:="render"
        if plan.kind==typedIRStdPrintf{
            if len(i.Results)!=0{return "",true,fmt.Errorf("typed-ir fmt.Printf count/error transport is not yet implemented")}
            function="print_discard"
        }else if len(i.Results)>1{return "",true,fmt.Errorf("malformed typed fmt.Sprintf result")}
        keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
        call="crate::go_fmt_scalar::"+function+"(&("+args[1]+").to_vec(),"+typedIRFmtRustPieces(pieces)+","+keys+").expect(\"checked Go scalar fmt domain\")"
    case typedIRStdIOWriteString:
        if len(args)!=2||(len(i.Results)!=0&&len(i.Results)!=2)||plan.write==0||plan.writeString==0||
            e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces){
            return "",true,fmt.Errorf("malformed actual ordinary typed io.WriteString call")
        }
        if err:=e.interfaces.proveOrdinaryIOWriteString(e.fn,i);err!=nil{return "",true,err}
        canonical,err:=e.interfaces.actualStockPackage("io");if err!=nil{return "",true,err}
        source:=e.p.SourcePackage(e.fn.Package)
        if source==nil||source.Type==nil||!e.interfaces.ownsStandardImport(source.Type,canonical){
            return "",true,fmt.Errorf("missing actual ordinary io.WriteString startup owner")
        }
        call=fmt.Sprintf("crate::go_interface_std::write_string(%s,%s,%s,%s)",args[0],args[1],irStdMethod(plan.write),irStdMethod(plan.writeString))
    case typedIRStdIOCopy,typedIRStdIOReadAtLeast,typedIRStdIOReadFull:
        function:="copy";count:=2
        if plan.kind==typedIRStdIOReadAtLeast{function="read_at_least";count=3}
        if plan.kind==typedIRStdIOReadFull{function="read_full"}
        if len(args)!=count||(len(i.Results)!=0&&len(i.Results)!=2){return "",true,fmt.Errorf("malformed typed io native call")}
        keys:=fmt.Sprintf("crate::go_interface_std::IoKeys { error: %s, read: %s, write: %s, write_to: %s, read_from: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.read),irStdMethod(plan.write),irStdMethod(plan.writeTo),irStdMethod(plan.readFrom))
        call="crate::go_interface_std::"+function+"("+strings.Join(append(args,keys),", ")+")"
    default:return "",true,fmt.Errorf("invalid typed standard interface call")
    }
    switch len(i.Results){
    case 0:return call+";",true,nil
    case 1:return e.value(i.Results[0])+" = "+call+";",true,nil
    case 2:
        tmp:=fmt.Sprintf("native_result_%d",i.Results[0])
        return fmt.Sprintf("{ let %s = %s; %s = %s.0; %s = %s.1; }",tmp,call,e.value(i.Results[0]),tmp,e.value(i.Results[1]),tmp),true,nil
    }
    return "",true,fmt.Errorf("unexpected typed native call result tuple")
}

// Canonical stock I/O error variables are actual process singletons.
// Their mutable replacement by a Go program is not yet implemented;
// the backend must refuse assignments rather than silently keep the old
// sentinel. Access through the qualified object, never matching a local
// variable named EOF.
func (q *typedIRInterfacePlanner) standardIOError(id IRSymbolID)(string,typedIRMethodID,error){
    if id==0||int(id)>=len(q.program.Symbols){return "",0,nil}
    v,_:=q.program.Symbols[id].Object.(*types.Var)
    if v==nil||v.Pkg()==nil||v.Pkg().Path()!="io"||q.program.packageIDs[v.Pkg()]!=0||!q.program.StockPaths[v.Pkg().Path()]||v.Pkg().Scope().Lookup(v.Name())!=v{return "",0,nil}
    var variant string
    switch v.Name(){
    case "EOF":variant="Eof"
    case "ErrUnexpectedEOF":variant="UnexpectedEof"
    case "ErrShortWrite":variant="ShortWrite"
    case "ErrShortBuffer":variant="ShortBuffer"
    default:return "",0,nil
    }
    if !types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return "",0,fmt.Errorf("unexpected canonical io error variable type")}
    key,err:=q.nativeErrorMethod();return variant,key,err
}
func (e *irRustEmitter) interfaceStandardLoad(i IRInstr)(string,bool,error){
    if len(i.Places)!=1||len(i.Results)!=1{return "",false,nil}
    id:=i.Places[0];if id==0||int(id)>=len(e.fn.Places){return "",false,nil}
    slot:=e.fn.Places[id]
    if slot.Kind!=IRPlaceSymbol{return "",false,nil}
    variant,key,err:=e.interfaces.standardIOError(slot.Symbol);if err!=nil{return "",true,err}
    if variant==""{return "",false,nil}
    return fmt.Sprintf("%s = crate::go_interface_std::io_error(crate::go_interface_std::IoError::%s,%s);",e.value(i.Results[0]),variant,irStdMethod(key)),true,nil
}
func (e *irRustEmitter) interfaceStandardStore(i IRInstr)(string,bool,error){
    for _,id:=range i.Places{
        if id==0||int(id)>=len(e.fn.Places){continue}
        slot:=e.fn.Places[id];if slot.Kind!=IRPlaceSymbol{continue}
        variant,_,err:=e.interfaces.standardIOError(slot.Symbol);if err!=nil{return "",true,err}
        if variant!=""{return "",true,fmt.Errorf("assignment to stock io error variable is not yet implemented")}
    }
    return "",false,nil
}

// Native fmt default formatting currently has exact typed scalar and
// Error/Stringer adapters. Prove those actual dynamic arguments at the
// typed-IR boundary; do not translate unknown valid Go values into a
// Rust program that fails at runtime merely because its formatter is
// missing. This is a local def/use proof of the real packed variadic
// Slice and its element values, independent of unrelated interface
// boxes, program names, or source-body patterns.
type typedIRFmtDomain struct {
    q *typedIRInterfacePlanner
    fn *IRFunction
    plan *typedIRStdCallPlan
    defs map[IRValueID]IRInstr
    uses map[IRValueID]int
    locals map[IRSymbolID]bool
    escaped map[IRSymbolID]bool
    writes map[IRSymbolID][]IRValueID
    active map[IRValueID]bool
    definite map[IRValueID]bool
    spec *typedIRFmtSpec
    localErrorPrintlnLoad IRValueID
    ordinaryErrorWrap *typedIROrdinaryImmutableErrorWrap
}
// Sprint is a distinct direct ordinary operation, not a permission
// to forward a []any header or invoke arbitrary formatting callbacks.
// Check the actual source call, canonical external instance, exact
// variadic signature and string result each time the site is joined.
func(q *typedIRInterfacePlanner) directSprintSite(f *IRFunction,i IRInstr)bool{
    return q.directSprintSiteWithPhase(f,i,nil)
}
func(q *typedIRInterfacePlanner) directSprintSiteWithPhase(f *IRFunction,i IRInstr,phase *typedIRDirectSprintPhase)bool{
    return q.directSprintSiteWithPhaseMode(f,i,phase,false)
}
func(q *typedIRInterfacePlanner) directSprintSiteWithPhaseMode(f *IRFunction,i IRInstr,phase *typedIRDirectSprintPhase,spread bool)bool{
    return q.directStringPrintSite(f,i,phase,"Sprint",spread)!=nil
}

// Exact canonical direct source identity shared by the two string-return
// operations. Only the existing Sprint path can request a spread proof.
func(q *typedIRInterfacePlanner) directStringPrintSite(f *IRFunction,i IRInstr,phase *typedIRDirectSprintPhase,name string,spread bool)*ast.CallExpr{
    if name!="Sprint"&&name!="Sprintln"||name=="Sprintln"&&spread{return nil}
    if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||
        !typedIRMathPureOrdinaryCommand(q.program,q.program.StockProfile)||f==nil||q.program.Function(f.Symbol)!=f||
        i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||i.Callee!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||
        i.Ellipsis!=spread||i.Spread||i.Token!=0||len(i.Inputs)!=1||len(i.Results)>1||
        len(i.SelectCases)!=0||i.SelectDefault||i.Index!=0||i.BoundMask!=0||i.Constant!=nil||len(i.CompositeKeys)!=0{return nil}
    p,b:=q.program,q.familyBindings
    actual,err:=q.actualStockPackage("fmt")
    row:=p.Symbols[i.Symbol]
    fn,ok:=row.Object.(*types.Func)
    if err!=nil||actual==nil||!actual.Complete()||!ok||fn==nil||fn.Pkg()!=actual||fn.Origin()!=fn||
        actual.Scope().Lookup(name)!=fn||checkTypedIRStockExternalInstance(p,b,i)!=nil{return nil}
    sig,ok:=fn.Type().(*types.Signature)
    packType:=types.NewSlice(types.Universe.Lookup("any").Type())
    if !ok||!irStdSignature(sig,true,[]types.Type{packType},[]types.Type{types.Typ[types.String]})||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Inputs[0]),packType){return nil}
    if len(i.Results)==1&&!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.String]){return nil}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||source.Info==nil{return nil}
    imported:=false
    for _,dep:=range source.Type.Imports(){if dep==actual{imported=true}}
    if !imported{return nil}
    accept:=func(x ast.Expr)bool{
        call,yes:=ast.Unparen(x).(*ast.CallExpr)
        if !yes||call.Ellipsis.IsValid()!=spread{return false}
        ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
        return yes&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance&&ref.Origin==fn&&
            ref.Signature!=nil&&types.Identical(ref.Signature,sig)
    }
    var expr ast.Expr
    if phase!=nil{expr,_,_,ok=phase.sourceLookup(q,f,i.Span,accept)}else{expr,_,_,ok=typedIRWorkerLocalSource(b,f,i.Span,accept)}
    if !ok||expr==nil{return nil}
    call,_:=ast.Unparen(expr).(*ast.CallExpr)
    return call
}

// Existing plain format packing is shared, but Sprint's first direct
// scope is explicitly limited to predeclared integer, bool and string
// boxes. Named types, interface forwarding, spread and callbacks are
// not admitted by extending the canonical operation table.
// Same private sequential []any pack and actual sole-use interface boxes.
// The two result-producing operations retain distinct domain checks.
func(d *typedIRFmtDomain) directStringPrintBoxes(call IRInstr,label string)([]IRValueID,[]IRInstr,error){
    v:=call.Inputs[0]
    values,err:=d.packedValues(v);if err!=nil{return nil,nil,err}
    p:=d.q.program
    plain:=func(i IRInstr)bool{
        return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&
            i.DeclaringReceiver==0&&len(i.FieldPath)==0&&len(i.Places)==0&&!i.Spread&&!i.Ellipsis&&
            i.Token==0&&i.Constant==nil&&i.BoundMask==0&&len(i.SelectCases)==0&&!i.SelectDefault
    }
    pack:=d.defs[v]
    anyType:=types.Universe.Lookup("any").Type()
    if !plain(pack)||pack.Span!=call.Span||len(pack.Results)!=1||pack.Results[0]!=v||d.uses[v]!=1||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pack.Type),types.NewSlice(anyType)){
        return nil,nil,fmt.Errorf("%s requires its actual private typed variadic pack",label)
    }
    if pack.Op==IRZero&&(len(pack.Inputs)!=0||pack.Index!=0||len(pack.CompositeKeys)!=0){
        return nil,nil,fmt.Errorf("%s requires its actual value-only empty variadic pack",label)
    }
    boxes:=make([]IRInstr,len(values))
    for j,id:=range values{
        box,ok:=d.defs[id]
        if label=="fmt.Sprintln"&&ok&&box.Op==IRZero&&plain(box)&&box.Index==0&&len(box.CompositeKeys)==0&&
            len(box.Inputs)==0&&len(box.Results)==1&&box.Results[0]==id&&d.uses[id]==1&&
            typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),anyType){
            // A direct canonical nil literal is contextually an actual
            // any zero, not a concrete value followed by IRBox.
            // The caller rejoins its checked literal and source order.
            boxes[j]=box;continue
        }
        if !ok||box.Op!=IRBox||!plain(box)||box.Span!=call.Span||box.Index!=0||len(box.CompositeKeys)!=0||
            len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=id||d.uses[id]!=1||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),anyType){
            return nil,nil,fmt.Errorf("%s currently requires direct typed scalar variadic boxes",label)
        }
        boxes[j]=box
    }
    return values,boxes,nil
}
func(d *typedIRFmtDomain) directSprintPack(call IRInstr)error{
    values,boxes,err:=d.directStringPrintBoxes(call,"fmt.Sprint");if err!=nil{return err}
    p:=d.q.program
    for j,id:=range values{
        box:=boxes[j]
        actual,err:=irInterfaceValueType(p,d.fn,box.Inputs[0]);if err!=nil{return err}
        if actual==nil{return fmt.Errorf("missing checked fmt.Sprint direct scalar operand")}
        basic,ok:=types.Unalias(actual).(*types.Basic)
        if !ok{return fmt.Errorf("fmt.Sprint currently requires predeclared scalar operands")}
        switch basic.Kind(){
        case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64:
        case types.Uintptr:
            // Ordinary numeric uintptr only, with the actual checked
            // word-size proof. This grants no pointer conversion.
            if p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8||p.GoSizes.Sizeof(actual)!=8{
                return fmt.Errorf("fmt.Sprint requires checked 64-bit numeric uintptr")
            }
        default:return fmt.Errorf("fmt.Sprint currently requires predeclared scalar operands")
        }
        if err:=d.value(id);err!=nil{return err}
    }
    return nil
}


// A direct value-record constructor is a separate structural
// source/physical receipt. It selects no formatter or dynamic method
// body. The caller must independently verify each sampled scalar
// producer in lexical order and then its existing dynamic domain.
type typedIRCheckedScalarRecordConstructorField struct{
    source ast.Expr
    value IRValueID
}

// Eligibility is a property of the original checked source type, not
// the outcome of a physical proof. Outside the bounded flat scalar
// record receipt, preserve only the previous ordinary formatter
// admission. An eligible source type can never fall back after a
// failed field/source/IR proof.
func typedIRScalarRecordConstructorType(t types.Type)*types.Struct{
    if t==nil{return nil}
    named,ok:=types.Unalias(t).(*types.Named)
    if !ok||named.Obj()==nil{return nil}
    record,ok:=named.Underlying().(*types.Struct)
    if !ok||record.NumFields()>64{return nil}
    for j:=0;j<record.NumFields();j++{
        field:=record.Field(j);basic,ok:=types.Unalias(field.Type()).(*types.Basic)
        if !ok||field.Embedded()||field.Name()=="_"||basic.Kind()==types.Uintptr||
            basic.Info()&types.IsUntyped!=0||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return nil}
    }
    return record
}

func typedIRCheckedScalarRecordConstructor(p *IRProgram,f *IRFunction,info *types.Info,literal *ast.CompositeLit,op IRInstr,id IRValueID)([]typedIRCheckedScalarRecordConstructorField,bool){
    fail:=func()([]typedIRCheckedScalarRecordConstructorField,bool){return nil,false}
    if p==nil||f==nil||info==nil||literal==nil||id==0||int(id)>=len(f.Values)||
        op.Op!=IRComposite||op.Span!=p.SpanNode(literal)||op.Type!=f.Values[id].Type||
        f.Values[id].ID!=id||f.Values[id].Span!=op.Span||len(op.Results)!=1||op.Results[0]!=id||
        op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||
        len(op.FieldPath)!=0||len(op.Places)!=0||op.Spread||op.Ellipsis||op.Token!=token.ILLEGAL||
        op.Constant!=nil||op.Index!=0||op.BoundMask!=0||len(op.SelectCases)!=0||op.SelectDefault||
        len(op.Inputs)!=len(literal.Elts)||len(op.CompositeKeys)!=len(literal.Elts)||len(literal.Elts)>64{return fail()}
    actual,e:=irInterfaceValueType(p,f,id)
    if e!=nil||actual==nil||!types.Identical(info.TypeOf(literal),actual){return fail()}
    record:=typedIRScalarRecordConstructorType(actual)
    if record==nil{return fail()}
    seenFields:=map[int]bool{};seenValues:=map[IRValueID]bool{}
    fields:=make([]typedIRCheckedScalarRecordConstructorField,0,len(literal.Elts))
    for position,element:=range literal.Elts{
        ordinal,expr:=position,element
        if pair,ok:=element.(*ast.KeyValueExpr);ok{
            key,ok:=ast.Unparen(pair.Key).(*ast.Ident);if !ok{return fail()}
            selected,ok:=info.Uses[key].(*types.Var);if !ok||!selected.IsField(){return fail()}
            ordinal=-1
            for j:=0;j<record.NumFields();j++{
                field:=record.Field(j)
                if field==selected||field.Origin()==selected.Origin(){
                    if ordinal>=0{return fail()};ordinal=j
                }
            }
            expr=pair.Value
        }
        if ordinal<0||ordinal>=record.NumFields()||seenFields[ordinal]||
            len(op.CompositeKeys[position])!=1||op.CompositeKeys[position][0]!=ordinal{return fail()}
        input:=op.Inputs[position]
        if input==0||int(input)>=len(f.Values)||seenValues[input]{return fail()}
        selected:=record.Field(ordinal).Type()
        physical,e:=irInterfaceValueType(p,f,input)
        tv,ok:=info.Types[ast.Unparen(expr)]
        if e!=nil||!types.Identical(physical,selected)||!ok||tv.Type==nil||
            (!types.Identical(tv.Type,selected)&&(tv.Value==nil||!types.AssignableTo(tv.Type,selected))){return fail()}
        seenFields[ordinal]=true;seenValues[input]=true
        fields=append(fields,typedIRCheckedScalarRecordConstructorField{source:expr,value:input})
    }
    return fields,true
}

// Direct nonspread Sprintln keeps its exact original argument source,
// sampled value and private box order. The current direct receipt is
// deliberately same-block; it grants no new CFG or forwarded-pack proof.
func(d *typedIRFmtDomain) directSprintlnPack(call IRInstr,source *ast.CallExpr)error{
    values,boxes,err:=d.directStringPrintBoxes(call,"fmt.Sprintln");if err!=nil{return err}
    if source==nil||len(source.Args)!=len(values){return fmt.Errorf("different exact direct fmt.Sprintln source argument roster")}
    p,f:=d.q.program,d.fn
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Info==nil{return fmt.Errorf("missing exact direct fmt.Sprintln source package")}
    type point struct{block IRBlockID;row int}
    defs:=map[IRValueID]point{}
    var consumer point
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values)||defs[id].block!=0{return fmt.Errorf("different exact fmt.Sprintln producer census")}
                defs[id]=point{block.ID,j}
            }
            if op.Op==IRCall&&op.Span==call.Span&&op.Symbol==call.Symbol&&op.Instance==call.Instance&&
                typedIRRecoverExactInstruction(p,typedIRRecoverSite{owner:f,block:block.ID,index:j},call){
                if consumer.block!=0{return fmt.Errorf("different unique fmt.Sprintln call coordinate")}
                consumer=point{block.ID,j}
            }
        }
    }
    pack:=defs[call.Inputs[0]]
    if consumer.block==0||pack.block!=consumer.block||pack.row>=consumer.row{return fmt.Errorf("different exact fmt.Sprintln pack coordinate")}
    firstBox:=pack.row
    for j,id:=range values{if boxes[j].Op==IRBox{firstBox=defs[id].row;break}}
    lastSource,lastBox:=-1,-1
    // A single source cursor crosses every independently checked
    // scalar descendant, not only the final outer argument producers.
    // The ordinary aggregate/dynamic formatter proof stays separate.
    scalar:=func(t types.Type)bool{
        if t==nil{return false}
        basic,ok:=types.Unalias(t).Underlying().(*types.Basic)
        return ok&&basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString)!=0
    }
    commit:=func(row int)bool{if row<=lastSource{return false};lastSource=row;return true}
    // Source-disjoint effects in one actual physical block preserve
    // their original relative order. This is deliberately not a
    // cross-block reaching-definition or general effect proof: the
    // ordinary CFG/IR verifier remains responsible for those cases.
    sourceEffects:=map[IRSpan]bool{}
    sourceAssignments:=map[IRSpan]*ast.AssignStmt{}
    sourceDeclarations:=map[IRSpan]bool{}
    sourceSends:=map[IRSpan]bool{}
    sourceReceives:=map[IRSpan]bool{}
    sourceSelects:=map[IRSpan]bool{}
    sourceSelectCases:=map[IRSpan]bool{}
    sourceRanges:=map[IRSpan]bool{}
    if f.Body!=nil{ast.Inspect(f.Body,func(n ast.Node)bool{
        if n==nil{return false}
        if _,nested:=n.(*ast.FuncLit);nested{return false}
        switch n.(type){
        case *ast.CallExpr,*ast.IncDecStmt,*ast.DeferStmt,*ast.GoStmt,*ast.AssignStmt,*ast.ValueSpec,
            *ast.SendStmt,*ast.UnaryExpr,*ast.SelectStmt,*ast.CommClause,*ast.RangeStmt:
        default:return true
        }
        span:=p.SpanNode(n)
        if span.File!=f.File||span.End<=span.Start{return true}
        switch x:=n.(type){
        case *ast.CallExpr,*ast.IncDecStmt,*ast.DeferStmt,*ast.GoStmt:
            sourceEffects[span]=true
        case *ast.AssignStmt:
            sourceEffects[span]=true
            if x.Tok==token.ASSIGN||x.Tok==token.DEFINE{sourceAssignments[span]=x}
            if x.Tok==token.DEFINE{sourceDeclarations[span]=true}
        case *ast.ValueSpec:
            sourceEffects[span]=true;sourceDeclarations[span]=true
        case *ast.SendStmt:
            sourceEffects[span]=true;sourceSends[span]=true
        case *ast.UnaryExpr:
            if x.Op==token.ARROW{sourceEffects[span]=true;sourceReceives[span]=true}
        case *ast.SelectStmt:
            sourceEffects[span]=true;sourceSelects[span]=true
        case *ast.CommClause:
            if x.Comm!=nil{
                sourceEffects[span]=true;sourceSelectCases[span]=true
                if _,send:=x.Comm.(*ast.SendStmt);send{sourceSends[span]=true}
            }
        case *ast.RangeStmt:
            sourceEffects[span]=true;sourceRanges[span]=true
            if x.Tok==token.DEFINE{sourceDeclarations[span]=true}
        }
        return true
    })}
    sourceOrder:=func(at point,span IRSpan,selectEffect func(IRInstr)bool)bool{
        if at.block==0||int(at.block)>=len(f.Blocks)||f.Blocks[at.block].ID!=at.block||
            at.row<0||at.row>=len(f.Blocks[at.block].Instrs)||span.File!=f.File||span.End<=span.Start{return false}
        for j,other:=range f.Blocks[at.block].Instrs{
            if j==at.row||other.Span.File!=span.File||!sourceEffects[other.Span]||!selectEffect(other){continue}
            if other.Span.End<=span.Start&&j>at.row||span.End<=other.Span.Start&&j<at.row{return false}
        }
        return true
    }
    // Ordinary simultaneous assignment stages all evaluated LHS
    // address/index operands and all RHS values before any write.
    // An enclosing assignment's Store span overlaps these samples,
    // so the disjoint-span rule alone cannot establish this order.
    // Rejoin only an actual checked ordinary assignment and its
    // evaluated destination or RHS source extent.
    sampleBeforeEnclosingStores:=func(at point,span IRSpan)bool{
        if at.block==0||int(at.block)>=len(f.Blocks)||f.Blocks[at.block].ID!=at.block||
            at.row<0||at.row>=len(f.Blocks[at.block].Instrs){return false}
        for j,other:=range f.Blocks[at.block].Instrs{
            if j>=at.row||other.Op!=IRStore{continue}
            assign:=sourceAssignments[other.Span]
            if assign==nil{continue}
            contains:=func(expr ast.Expr)bool{
                extent:=p.SpanNode(expr)
                return extent.File==span.File&&extent.Start<=span.Start&&span.End<=extent.End
            }
            for _,rhs:=range assign.Rhs{if contains(rhs){return false}}
            for _,lhs:=range assign.Lhs{
                // A simple identifier designates a place without
                // sampling its value. Only these checked destination
                // expressions can evaluate address/index operands.
                switch ast.Unparen(lhs).(type){
                case *ast.IndexExpr,*ast.SelectorExpr,*ast.StarExpr:
                    if contains(lhs){return false}
                }
            }
        }
        return true
    }
    // Keep the same source-disjoint, same-block restriction for observed
    // ordinary mutation/call effects. These are barriers to a global or
    // escaped scalar read or a nested generated call, not permission to
    // lower the operation or an inference about arbitrary aliases.
    sourceEffectBarrier:=func(other IRInstr)bool{
        switch other.Op{
        case IRCall,IRCallInterface,IRStore,IRDelete,IRClear,IRCopy,IRAppend,IRDefer,
            IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:
            return true
        case IRDeclare,IRZero:
            // Value-only zero is an SSA producer, not a write.
            return other.Symbol!=0||len(other.Places)!=0
        case IRChanSend:return sourceSends[other.Span]
        case IRChanRecv:return sourceReceives[other.Span]||sourceRanges[other.Span]
        case IRSelectReady:return sourceSelectCases[other.Span]
        case IRSelectCommit,IRSelectChoose,IRSelectDeadlock:return sourceSelects[other.Span]
        case IRRangeFuncCall:return sourceRanges[other.Span]
        }
        return false
    }
    // Follow only inline value projections, never a loaded base or
    // a dereferenced pointee. Ordinary field/array writes change the
    // owning value slot; a slice/map/pointer projection instead has
    // its own live backing relation and must not be called a slot write.
    valueSlotRoot:=func(id IRPlaceID)IRSymbolID{
        seen:=map[IRPlaceID]bool{}
        for id!=0&&int(id)<len(f.Places)&&!seen[id]{
            seen[id]=true
            place:=f.Places[id]
            if place.ID!=id||place.Base!=0{return 0}
            if place.Kind==IRPlaceSymbol{
                if place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Index!=0||len(place.Field)!=0{return 0}
                symbol:=p.Symbols[place.Symbol]
                if symbol.ID!=place.Symbol||symbol.Type!=place.Type{return 0}
                return place.Symbol
            }
            if place.Symbol!=0||place.Parent==0||int(place.Parent)>=len(f.Places){return 0}
            parent:=f.Places[place.Parent]
            parentType:=typedIRMethodSiteType(p,parent.Type)
            childType:=typedIRMethodSiteType(p,place.Type)
            if parentType==nil||childType==nil{return 0}
            switch place.Kind{
            case IRPlaceField:
                record,ok:=types.Unalias(parentType).Underlying().(*types.Struct)
                if !ok||len(place.Field)!=1||place.Field[0]<0||place.Field[0]>=record.NumFields()||place.Index!=0||
                    !types.Identical(record.Field(place.Field[0]).Type(),childType){return 0}
            case IRPlaceIndex:
                array,ok:=types.Unalias(parentType).Underlying().(*types.Array)
                if !ok||place.Index==0||len(place.Field)!=0||!types.Identical(array.Elem(),childType){return 0}
            default:return 0
            }
            id=place.Parent
        }
        return 0
    }
    // The existing ordinary dynamic admission census remains
    // unchanged. For Sprintln ordering only, an address of an inline
    // descendant makes its owning value slot observable by calls.
    orderEscaped:=map[IRSymbolID]bool{}
    for _,block:=range f.Blocks[1:]{
        for _,op:=range block.Instrs{
            if op.Op==IRAddress&&len(op.Places)==1{
                if root:=valueSlotRoot(op.Places[0]);root!=0{orderEscaped[root]=true}
            }
        }
    }
    // The ordinary emitter writes every IRStore destination and
    // resets storage for symbol/place-targeted Declare or Zero. A
    // value-only Zero never writes the sampled slot.
    writesSlot:=func(op IRInstr,slot IRSymbolID)bool{
        switch op.Op{
        case IRStore:
            for _,place:=range op.Places{if valueSlotRoot(place)==slot{return true}}
        case IRDeclare,IRZero:
            if len(op.Places)!=0{
                for _,place:=range op.Places{if valueSlotRoot(place)==slot{return true}}
            }else if op.Symbol==slot{return true}
        }
        return false
    }
    slotLoadOrder:=func(id IRValueID,op IRInstr)bool{
        if len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
        slot:=f.Places[op.Places[0]].Symbol
        if slot==0||int(slot)>=len(p.Symbols){return false}
        at:=defs[id]
        if at.block==0||int(at.block)>=len(f.Blocks){return false}
        // The declaration reset and its initializer can have the
        // identical checked assignment/value-spec/range span. Verify
        // their internal order independently of source-disjoint spans.
        instructions:=f.Blocks[at.block].Instrs
        for j,reset:=range instructions{
            if j>=at.row||!sourceDeclarations[reset.Span]||
                (reset.Op!=IRDeclare&&reset.Op!=IRZero)||!writesSlot(reset,slot){continue}
            for _,prior:=range instructions[:j]{
                if prior.Op==IRStore&&prior.Span==reset.Span&&writesSlot(prior,slot){return false}
            }
        }
        shared:=p.Symbols[slot].Global||d.escaped[slot]||orderEscaped[slot]
        return sourceOrder(at,op.Span,func(other IRInstr)bool{
            if shared&&sourceEffectBarrier(other){return true}
            return writesSlot(other,slot)
        })
    }
    nestedCallOrder:=func(at point,op IRInstr)bool{
        return sourceOrder(at,op.Span,sourceEffectBarrier)
    }
    variableSource:=func(ident *ast.Ident,id IRValueID,op IRInstr)bool{
        variable,ok:=pkg.Info.Uses[ident].(*types.Var)
        if !ok||variable.Pkg()!=pkg.Type||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1||op.Symbol!=0||
            op.Type!=f.Values[id].Type{return false}
        global:=variable.Parent()==variable.Pkg().Scope()
        slot:=d.q.familyBindings.locals[f.Instance][variable]
        if global{slot=p.symbolIDs[variable]}
        placeID:=op.Places[0]
        if slot==0||int(slot)>=len(p.Symbols)||placeID==0||int(placeID)>=len(f.Places){return false}
        symbol,place:=p.Symbols[slot],f.Places[placeID]
        return symbol.ID==slot&&symbol.Object==variable&&symbol.Kind==IRSymbolVar&&symbol.Package==f.Package&&!symbol.External&&symbol.Global==global&&symbol.Type==op.Type&&
            place.ID==placeID&&place.Kind==IRPlaceSymbol&&place.Symbol==slot&&place.Type==symbol.Type&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==p.SpanNode(ident)
    }
    plainScalar:=func(op IRInstr,id IRValueID,kind IROp,tok token.Token,arity int)bool{
        return op.Op==kind&&op.Token==tok&&op.Type==f.Values[id].Type&&len(op.Inputs)==arity&&len(op.Results)==1&&op.Results[0]==id&&
            op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
            len(op.Places)==0&&len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0&&op.Constant==nil&&op.Index==0&&
            len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    budget:=4096
    var sampledFields *typedIRFormatFloatFrame
    var proveScalar func(ast.Expr,IRValueID,point,IRInstr,int)bool
    proveScalar=func(original ast.Expr,id IRValueID,before point,parent IRInstr,depth int)bool{
        if original==nil||id==0||int(id)>=len(f.Values)||depth>32||budget<=0||d.uses[id]!=1{return false}
        budget--
        expr:=ast.Unparen(original)
        tv,ok:=pkg.Info.Types[expr]
        physical,e:=irInterfaceValueType(p,f,id)
        at,op:=defs[id],d.defs[id]
        if !ok||tv.Type==nil||e!=nil||!scalar(physical)||!scalar(tv.Type)||
            (!types.Identical(tv.Type,physical)&&(!irIsUntyped(tv.Type)||!types.AssignableTo(tv.Type,physical)))||
            at.block!=before.block||at.row>=before.row||len(op.Results)!=1||op.Results[0]!=id||
            f.Values[id].ID!=id||f.Values[id].Span!=op.Span{return false}
        span:=p.SpanNode(expr)
        if !sampleBeforeEnclosingStores(at,span){return false}
        if tv.Value!=nil{
            // The actual lowerer may place a pure assignment
            // conversion after other source samples. Rejoin its own
            // enclosing consumer and count the original constant
            // evaluation, not the later conversion, in the cursor.
            if op.Op==IRConvert{
                if !irIsUntyped(tv.Type)||!plainScalar(op,id,IRConvert,0,1)||
                    (op.Span!=span&&op.Span!=parent.Span){return false}
                inner:=op.Inputs[0]
                if inner==0||int(inner)>=len(f.Values)||d.uses[inner]!=1{return false}
                innerPoint,innerOp:=defs[inner],d.defs[inner]
                actual,e:=irInterfaceValueType(p,f,inner)
                if e!=nil||!types.Identical(actual,tv.Type)||innerPoint.block!=at.block||innerPoint.row>=at.row||
                    len(innerOp.Results)!=1||innerOp.Results[0]!=inner||innerOp.Span!=span||
                    f.Values[inner].ID!=inner||f.Values[inner].Span!=span||innerOp.Type!=f.Values[inner].Type{return false}
                op,at,id=innerOp,innerPoint,inner
            }
            if op.Op!=IRConst||op.Span!=span||op.Type!=f.Values[id].Type||len(op.Inputs)!=0||len(op.Places)!=0||
                op.Constant==nil||op.Constant.Kind()!=tv.Value.Kind()||!constant.Compare(op.Constant,token.EQL,tv.Value){return false}
            return commit(at.row)
        }
        if op.Span!=span||!types.Identical(tv.Type,physical){return false}
        switch x:=expr.(type){
        case *ast.Ident:
            return variableSource(x,id,op)&&slotLoadOrder(id,op)&&commit(at.row)
        case *ast.SelectorExpr:
            // Reuse the independently qualified ordinary stock
            // direct value-field sample proof, not a second field
            // grammar. Its exact canonical local/formal/receiver
            // slot, field ordinal and sampled load remain private.
            // No pointer, promoted field, global or capture grant.
            if sampledFields==nil{sampledFields=typedIRStockScalarProducerFrame(p,f,nil)}
            if sampledFields==nil||!sourceOrder(at,span,sourceEffectBarrier){return false}
            // The shared leaf proof accounts for the already entered
            // scalar sample and advances the same lexical cursor.
            budget++
            return typedIRStockSampledScalarDynamicArgument(p,d.q.familyBindings,f,sampledFields,
                typedIRFormatFloatPoint{before.block,before.row},typedIRFormatFloatPoint{at.block,at.row},
                x,id,physical,depth,&budget,&lastSource)
        case *ast.UnaryExpr:
            if x.Op==token.AND||x.Op==token.ARROW||!plainScalar(op,id,IRUnary,x.Op,1){return false}
            return proveScalar(x.X,op.Inputs[0],at,op,depth+1)&&commit(at.row)
        case *ast.BinaryExpr:
            if x.Op==token.LAND||x.Op==token.LOR||!plainScalar(op,id,IRBinary,x.Op,2){return false}
            // A sampled integer division/remainder or signed runtime
            // shift can panic before its formatter invocation. Preserve
            // source-disjoint same-block effects around that actual
            // producer, not a general panic/unwind or alias authority.
            potentiallyPanics:=false
            switch x.Op{
            case token.QUO,token.REM:
                basic,ok:=types.Unalias(physical).Underlying().(*types.Basic)
                if ok&&basic.Info()&types.IsInteger!=0{
                    rhs:=pkg.Info.Types[ast.Unparen(x.Y)]
                    potentiallyPanics=rhs.Value==nil||constant.Sign(rhs.Value)==0
                }
            case token.SHL,token.SHR:
                rhs:=pkg.Info.Types[ast.Unparen(x.Y)]
                if rhs.Type==nil{return false}
                basic,ok:=types.Unalias(rhs.Type).Underlying().(*types.Basic)
                if !ok||basic.Info()&types.IsInteger==0{return false}
                potentiallyPanics=basic.Info()&types.IsUnsigned==0&&(rhs.Value==nil||constant.Sign(rhs.Value)<0)
            }
            if potentiallyPanics&&!sourceOrder(at,span,sourceEffectBarrier){return false}
            return proveScalar(x.X,op.Inputs[0],at,op,depth+1)&&proveScalar(x.Y,op.Inputs[1],at,op,depth+1)&&commit(at.row)
        case *ast.CallExpr:
            if x.Ellipsis.IsValid(){return false}
            if pkg.Info.Types[x.Fun].IsType(){
                if len(x.Args)!=1||!plainScalar(op,id,IRConvert,0,1){return false}
                return proveScalar(x.Args[0],op.Inputs[0],at,op,depth+1)&&commit(at.row)
            }
            // The canonical builtin len on a runtime predeclared
            // string is an ordinary eager scalar producer, not a
            // generated callable or a new aggregate/capacity domain.
            if callee,ok:=ast.Unparen(x.Fun).(*ast.Ident);ok&&pkg.Info.Uses[callee]==types.Universe.Lookup("len"){
                if len(x.Args)!=1||!types.Identical(tv.Type,types.Typ[types.Int])||
                    !types.Identical(physical,types.Typ[types.Int])||
                    !types.Identical(pkg.Info.TypeOf(ast.Unparen(x.Args[0])),types.Typ[types.String])||
                    op.Symbol==0||int(op.Symbol)>=len(p.Symbols){return false}
                row:=p.Symbols[op.Symbol]
                if row.ID!=op.Symbol||row.Kind!=IRSymbolBuiltin||row.Object!=types.Universe.Lookup("len"){return false}
                shape:=op;shape.Symbol=0
                if !plainScalar(shape,id,IRLen,0,1){return false}
                operand,e:=irInterfaceValueType(p,f,op.Inputs[0])
                if e!=nil||!types.Identical(operand,types.Typ[types.String]){return false}
                return proveScalar(x.Args[0],op.Inputs[0],at,op,depth+1)&&commit(at.row)
            }
            ref,ok:=d.q.familyBindings.Graph.Resolve(f.Instance,x.Fun)
            if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin==nil||ref.Signature==nil||ref.Instance==0||
                op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Instance!=ref.Instance||
                d.q.familyBindings.functions[ref.Instance]!=op.Symbol||p.Symbols[op.Symbol].Object!=ref.Origin||
                p.Symbols[op.Symbol].Kind!=IRSymbolFunc||p.Symbols[op.Symbol].External||
                op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||len(op.Places)!=0||
                len(op.FieldPath)!=0||op.Spread||op.Ellipsis||op.Token!=0||op.Constant!=nil||op.Index!=0||op.BoundMask!=0||
                len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault||
                !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),ref.Signature)||
                ref.Signature.Variadic()||ref.Signature.Params().Len()!=len(x.Args)||len(op.Inputs)!=len(x.Args)||
                ref.Signature.Results().Len()!=1||!types.Identical(ref.Signature.Results().At(0).Type(),physical){return false}
            target:=p.Function(op.Symbol)
            if target==nil||target.Instance!=ref.Instance||target.Symbol!=op.Symbol||target.Closure!=0||target.ManualAdapter!=0||target.localResource!=nil{return false}
            signature:=directFamilySignature(p,target.Signature)
            if signature==nil||!types.Identical(signature,ref.Signature){return false}
            for j,child:=range x.Args{
                actual,e:=irInterfaceValueType(p,f,op.Inputs[j])
                if e!=nil||!types.Identical(actual,ref.Signature.Params().At(j).Type())||
                    !proveScalar(child,op.Inputs[j],at,op,depth+1){return false}
            }
            return nestedCallOrder(at,op)&&commit(at.row)
        }
        return false
    }
    // Existing plain aggregate formatting reads a live slice/map
    // backing even when nested within a copied value record/array.
    // The existing exact top-level plain-pointer aggregate formatter
    // also loads its pointee at invocation. Selecting an ordering
    // barrier here never grants new dynamic formatting eligibility.
    var sharedBacking func(types.Type,map[types.Type]bool,map[types.Type]bool)bool
    sharedBacking=func(t types.Type,active,done map[types.Type]bool)bool{
        if t==nil{return false}
        t=types.Unalias(t)
        if active[t]{return false}
        if done[t]{return false}
        active[t]=true;defer delete(active,t)
        switch k:=t.Underlying().(type){
        case *types.Slice,*types.Map:return true
        case *types.Array:
            if sharedBacking(k.Elem(),active,done){return true}
        case *types.Struct:
            for j:=0;j<k.NumFields();j++{if sharedBacking(k.Field(j).Type(),active,done){return true}}
        }
        done[t]=true
        return false
    }
    liveAggregate:=false
    for j,id:=range values{
        box:=boxes[j];sample:=id
        if box.Op==IRBox{sample=box.Inputs[0]}
        a,b:=defs[sample],defs[id]
        arg:=ast.Unparen(source.Args[j])
        goType:=pkg.Info.TypeOf(arg)
        physicalType,e:=irInterfaceValueType(p,f,sample)
        actual,ok:=d.defs[sample]
        if box.Op==IRZero{
            lit,ok:=arg.(*ast.Ident)
            if !ok||e!=nil||physicalType==nil||pkg.Info.Uses[lit]!=types.Universe.Lookup("nil")||!types.Identical(physicalType,types.Universe.Lookup("any").Type())||
                actual.Span!=p.SpanNode(source.Args[j])||a.block!=consumer.block||a.row<=lastSource||a.row>=firstBox||d.uses[id]!=1{
                return fmt.Errorf("different exact fmt.Sprintln canonical nil source")
            }
            lastSource=a.row
            if err:=d.value(id);err!=nil{return err};continue
        }
        if goType==nil||e!=nil||physicalType==nil||
            (!types.Identical(goType,physicalType)&&!types.Identical(types.Default(goType),physicalType))||
            !ok||actual.Span!=p.SpanNode(arg)||d.uses[sample]!=1||
            a.block!=consumer.block||b.block!=consumer.block||a.row<=lastSource||a.row>=firstBox||
            b.row<=lastBox||b.row>=pack.row{return fmt.Errorf("different exact fmt.Sprintln source operand and box order")}
        if !liveAggregate{
            _,pointer:=typedIRFmtPlainPointerAggregate(physicalType)
            liveAggregate=pointer||sharedBacking(physicalType,map[types.Type]bool{},map[types.Type]bool{})
        }
        if scalar(physicalType){
            if !proveScalar(source.Args[j],sample,point{consumer.block,firstBox},box,0){
                return fmt.Errorf("different exact fmt.Sprintln scalar source producer")
            }
        }else if literal,ok:=arg.(*ast.CompositeLit);ok{
            if typedIRScalarRecordConstructorType(goType)!=nil{
                fields,ok:=typedIRCheckedScalarRecordConstructor(p,f,pkg.Info,literal,actual,sample)
                if !ok{return fmt.Errorf("different exact fmt.Sprintln direct scalar record constructor")}
                for _,field:=range fields{
                    if !proveScalar(field.source,field.value,a,actual,0){return fmt.Errorf("different exact fmt.Sprintln scalar record field producer")}
                }
                if !commit(a.row){return fmt.Errorf("different exact fmt.Sprintln scalar record sample order")}
            }else{
                // Preserve the prior ordinary formatter route for
                // source types outside this checked scalar-record
                // eligibility (including float-containing records).
                // No new constructor or dynamic-domain authority.
                lastSource=a.row
            }
        }else{
            // The prior ordinary formatter domain remains unchanged.
            // For its canonical non-scalar identifier loads, however,
            // preserve exact same-slot source-disjoint stores and the
            // enclosing simultaneous-assignment RHS-before-store rule.
            if ident,ok:=arg.(*ast.Ident);ok&&(!variableSource(ident,sample,actual)||
                !slotLoadOrder(sample,actual)||!sampleBeforeEnclosingStores(a,actual.Span)){
                return fmt.Errorf("different exact fmt.Sprintln variable slot or sample order")
            }
            lastSource=a.row
        }
        lastBox=b.row
        // Same dynamic default-formatter proof used by Println.
        if err:=d.value(id);err!=nil{return err}
    }
    // A copied aggregate can still observe shared backing or the
    // plain top-level pointee at invocation time. Check the actual
    // consumer against recognized source-disjoint same-block effects
    // and enclosing ordinary assignment stores. No cross-CFG or
    // general alias proof.
    if liveAggregate&&(!sourceOrder(consumer,call.Span,sourceEffectBarrier)||!sampleBeforeEnclosingStores(consumer,call.Span)){
        return fmt.Errorf("different exact fmt.Sprintln live aggregate consumer source effect order")
    }
    return nil
}

// The existing complete physical formatter census. Ordinary formatter
// calls still construct it independently; only the new direct Sprint
// path may share it within one immutable verified phase.
func(q *typedIRInterfacePlanner) nativeFmtDomainCensus(fn *IRFunction)(*typedIRFmtDomain,error){
    proof:=&typedIRFmtDomain{q:q,fn:fn,defs:map[IRValueID]IRInstr{},uses:map[IRValueID]int{},
        locals:map[IRSymbolID]bool{},escaped:map[IRSymbolID]bool{},writes:map[IRSymbolID][]IRValueID{},active:map[IRValueID]bool{},definite:map[IRValueID]bool{}}
    for _,local:=range fn.Locals{proof.locals[local]=true}
    for _,id:=range append(append(append([]IRSymbolID{},fn.Params...),fn.Results...),fn.Captures...){
        proof.escaped[id]=true
    }
    if fn.Receiver!=0{proof.escaped[fn.Receiver]=true}
    for _,id:=range fn.CapturedCells{proof.escaped[id]=true}
    // Count actual place operand uses too: a slice referenced by a
    // saved indexed/field place must not masquerade as fresh private
    // argument packing.
    for _,place:=range fn.Places{
        if place.Base!=0{proof.uses[place.Base]++}
        if place.Index!=0{proof.uses[place.Index]++}
    }
    for _,b:=range fn.Blocks{
        assigned:=map[IRSymbolID]bool{}
        for _,v:=range b.Term.Inputs{proof.uses[v]++}
        for _,op:=range b.Instrs{
            for _,v:=range op.Inputs{proof.uses[v]++}
            if op.Callee!=0{proof.uses[op.Callee]++}
            for _,v:=range op.Results{
                if _,exists:=proof.defs[v];exists{return nil,fmt.Errorf("native fmt proof found nonunique typed value producer")}
                proof.defs[v]=op
            }
            if op.Op==IRStore{
                if len(op.Places)!=len(op.Inputs){return nil,fmt.Errorf("native fmt proof found malformed typed store")}
                for j,id:=range op.Places{
                    if id==0||int(id)>=len(fn.Places){return nil,fmt.Errorf("native fmt proof found invalid store place")}
                    place:=fn.Places[id]
                    if place.Kind==IRPlaceSymbol{proof.writes[place.Symbol]=append(proof.writes[place.Symbol],op.Inputs[j]);assigned[place.Symbol]=true}
                }
            }
            if op.Op==IRDeclare||op.Op==IRZero{
                if op.Symbol!=0{delete(assigned,op.Symbol)}
                for _,id:=range op.Places{if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{delete(assigned,place.Symbol)}}}
            }
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                id:=op.Places[0]
                if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{proof.definite[op.Results[0]]=assigned[place.Symbol]}}
            }
            if op.Op==IRAddress||op.Op==IRMakeClosure||op.Op==IRDefer{
                for _,id:=range op.Places{
                    if id==0||int(id)>=len(fn.Places){return nil,fmt.Errorf("native fmt proof found invalid escaped place")}
                    place:=fn.Places[id]
                    if place.Kind==IRPlaceSymbol{proof.escaped[place.Symbol]=true}
                }
            }
            // Any other direct symbol initialization with an operand is
            // not the ordinary explicit Store contract. Fail closed if
            // that local is later used by the formatter proof.
            if op.Op==IRDeclare&&len(op.Inputs)!=0{
                if op.Symbol!=0{proof.escaped[op.Symbol]=true}
                for _,id:=range op.Places{
                    if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{proof.escaped[place.Symbol]=true}}
                }
            }
        }
    }
    return proof,nil
}

func (q *typedIRInterfacePlanner) proveNativeFmtDomain(fn *IRFunction,i IRInstr,plan *typedIRStdCallPlan)error{
    return q.proveNativeFmtDomainWithSprintPhase(fn,i,plan,nil)
}
func(q *typedIRInterfacePlanner) proveNativeFmtDomainWithSprintPhase(fn *IRFunction,i IRInstr,plan *typedIRStdCallPlan,phase *typedIRDirectSprintPhase)error{
    errorf:=plan.kind==typedIRStdErrorf
    formatted:=plan.kind==typedIRStdPrintf||plan.kind==typedIRStdSprintf||errorf
    sprint:=plan.kind==typedIRStdSprint
    sprintln:=plan.kind==typedIRStdSprintln
    if !formatted&&!sprint&&!sprintln&&plan.kind!=typedIRStdPrint&&plan.kind!=typedIRStdPrintln{return nil}
    var directLine *ast.CallExpr
    if sprintln{
        directLine=q.directStringPrintSite(fn,i,nil,"Sprintln",false)
        if directLine==nil{return fmt.Errorf("fmt.Sprintln currently requires a checked direct ordinary nonspread call")}
    }else if sprint{
        if i.Ellipsis{
            if phase==nil{phase=newTypedIRDirectSprintPhase(q)}
            if err:=phase.proveForwardedSprint(q,fn,i,plan);err!=nil{return err}
        }else if !q.directSprintSiteWithPhase(fn,i,phase){return fmt.Errorf("fmt.Sprint currently requires a checked direct ordinary nonspread call")}
    }else if formatted{
        if len(i.Inputs)!=2||(plan.kind==typedIRStdPrintf&&len(i.Results)!=0)||
            ((plan.kind==typedIRStdSprintf||errorf)&&len(i.Results)>1){
            return fmt.Errorf("native formatted fmt call has unsupported actual argument/result shape")
        }
    }else if len(i.Inputs)!=1||len(i.Results)!=0{
        return fmt.Errorf("native fmt print requires the actual packed variadic slice and discarded return")
    }
    var proof *typedIRFmtDomain
    var err error
    if sprint&&phase!=nil{proof,err=phase.domain(q,fn,plan)}else{
        proof,err=q.nativeFmtDomainCensus(fn)
        if err==nil{proof.plan=plan}
    }
    if err!=nil{return err}
    if !formatted{
        if sprint{if !i.Ellipsis{if err:=proof.directSprintPack(i);err!=nil{return err}}}else if sprintln{
            if err:=proof.directSprintlnPack(i,directLine);err!=nil{return err}
        }else{
            if plan.kind==typedIRStdPrintln&&q.nativeReturnBuilding&&typedIRLocalErrorOrdinaryProfile(q.program,q.familyBindings){
                proof.localErrorPrintlnLoad=proof.directPrintlnLocalErrorLoad(i)
            }
            if err:=proof.packed(i.Inputs[0]);err!=nil{return err}
        }
        if q.fmtPieces==nil{q.fmtPieces=make(map[typedIRFmtSite][]typedIRFmtPiece)}
        // Presence is an actual admitted plain formatting site even
        // though there are no directive pieces. Native testing uses
        // this same verified row after dynamic method-root binding.
        q.fmtPieces[typedIRFmtSite{fn:fn,format:0,pack:i.Inputs[0],symbol:i.Symbol}]=nil
        return nil
    }
    format,err:=proof.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if err!=nil{return err}
    args,err:=proof.packedValues(i.Inputs[1]);if err!=nil{return err}
    pieces,err:=parseTypedIRFmtMode(format,len(args),errorf);if err!=nil{return err}
    wrapped:=-1
    for j:=range pieces{
        piece:=&pieces[j]
        if piece.index<0{continue}
        guardedResource:=false
        if piece.spec.verb=='w'{
            // The admitted plain single %w has Go's ordinary %v
            // formatting semantics, and retains exactly this sampled
            // nonnil dynamic error. Invalid or multiwrap domains are
            // not represented by an invented successful wrapper.
            if !errorf||wrapped>=0||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{
                return fmt.Errorf("typed fmt.Errorf requires at most one ordinary %%w directive")
            }
            if q.guardedResourceWrap!=nil{
                site,found,err:=q.guardedResourceWrap.siteFor(fn,i,piece.index,args[piece.index])
                if err!=nil{return err}
                if found{
                    if site==nil||q.guardedResourceWrap.planner!=q||q.guardedResourceWrap.program!=q.program||
                        q.guardedResourceWrap.bindings!=q.familyBindings{
                        return fmt.Errorf("different actual selected guarded resource Errorf operand")
                    }
                    guardedResource=true
                }
            }
            if !guardedResource{
                if err:=proof.prepareOrdinaryImmutableErrorWrap(args[piece.index],piece.index);err!=nil{return err}
                if err:=proof.wrapErrorOperand(args[piece.index],map[IRValueID]bool{});err!=nil{return err}
            }
            wrapped=piece.index
            piece.spec.verb='v'
        }
        spec:=piece.spec;proof.spec=&spec
        if guardedResource{
            // Only this exact original nonnil sampled resource error
            // has the explicit provisional singleton cause proof.
            // Final resource use/static/native roots rejoin separately.
            if err:=proof.nativeErrorFmt();err!=nil{return err}
        }else if err:=proof.value(args[piece.index]);err!=nil{return err}
    }
    proof.spec=nil
    key:=typedIRFmtSite{fn:fn,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}
    if q.fmtPieces==nil{q.fmtPieces=make(map[typedIRFmtSite][]typedIRFmtPiece)}
    q.fmtPieces[key]=pieces
    if errorf{
        if q.errorfWraps==nil{q.errorfWraps=make(map[typedIRFmtSite]int)}
        q.errorfWraps[key]=wrapped
        if proof.ordinaryErrorWrap!=nil{
            if wrapped!=proof.ordinaryErrorWrap.wrapped{return fmt.Errorf("different actual provisional ordinary immutable error wrap index")}
            if q.ordinaryErrorWraps==nil{q.ordinaryErrorWraps=make(map[typedIRFmtSite]*typedIROrdinaryImmutableErrorWrap)}
            q.ordinaryErrorWraps[key]=proof.ordinaryErrorWrap
        }else{delete(q.ordinaryErrorWraps,key)}
    }
    return nil
}

func (d *typedIRFmtDomain) packed(v IRValueID)error{
    values,err:=d.packedValues(v);if err!=nil{return err}
    for _,value:=range values{if err:=d.value(value);err!=nil{return err}}
    return nil
}
func (d *typedIRFmtDomain) packedValues(v IRValueID)([]IRValueID,error){
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return nil,err}
    if !types.Identical(t,types.NewSlice(types.Universe.Lookup("any").Type())){
        return nil,fmt.Errorf("native fmt domain requires actual checked []any")
    }
    op,ok:=d.defs[v];if !ok{return nil,fmt.Errorf("native fmt variadic input producer is unknown")}
    if op.Op==IRZero{return nil,nil} // nil variadic slice has no dynamic arguments
    if op.Op!=IRComposite||d.uses[v]!=1||op.Index!=len(op.Inputs)||len(op.CompositeKeys)!=len(op.Inputs){
        return nil,fmt.Errorf("typed-ir native fmt spread/shared variadic argument domain is not yet implemented")
    }
    for j,arg:=range op.Inputs{
        if len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=j{
            return nil,fmt.Errorf("native fmt variadic composite is not a checked sequential pack")
        }
        _=arg
    }
    return op.Inputs,nil
}
func (d *typedIRFmtDomain) value(v IRValueID)error{
    if d.active[v]{return fmt.Errorf("native fmt cyclic dynamic argument producer is not yet proved")}
    d.active[v]=true;defer delete(d.active,v)
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return err}
    if _,iface:=typedIRRuntimeInterface(t);!iface{return fmt.Errorf("native fmt element is not a checked runtime interface")}
    op,ok:=d.defs[v];if !ok{return fmt.Errorf("native fmt dynamic argument producer is unknown")}
    switch op.Op{
    case IRZero:
        if !d.nilFmtSupported(){return fmt.Errorf("typed fmt nil directive is not yet implemented")}
        return nil
    case IRBox,IRConvert:
        if len(op.Inputs)!=1{return fmt.Errorf("malformed native fmt typed conversion")}
        src,err:=irInterfaceValueType(d.q.program,d.fn,op.Inputs[0]);if err!=nil{return err}
        if _,iface:=typedIRRuntimeInterface(src);iface{return d.value(op.Inputs[0])}
        if op.Op!=IRBox{return fmt.Errorf("native fmt dynamic argument requires an actual interface box")}
        box,err:=d.q.Box(src,t);if err!=nil{return err}
        if box.Nil{if !d.nilFmtSupported(){return fmt.Errorf("typed fmt nil directive is not yet implemented")};return nil}
        if box.Dynamic==nil{return fmt.Errorf("native fmt concrete dynamic box was not checked")}
        return d.concreteFormatted(box.Dynamic.Go,op.Inputs[0])
    case IRTypeAssert:
        // A successful asserted interface retains the dynamic source;
        // comma-ok failure yields a true nil interface. Either case
        // has the same supported default-format family or nil.
        if len(op.Inputs)!=1{return fmt.Errorf("malformed native fmt interface assertion")}
        if len(op.Results)==2&&!d.nilFmtSupported(){return fmt.Errorf("typed fmt comma-ok nil argument domain is not yet proved")}
        return d.value(op.Inputs[0])
    case IRCall:
        plan,err:=d.q.standardInterfaceCall(op.Symbol);if err!=nil{return err}
        if plan!=nil&&(plan.kind==typedIRStdErrorNew||plan.kind==typedIRStdErrorf){return d.nativeErrorFmt()}
        return d.directReturnedValue(op,v)
    case IRLoad:
        if len(op.Places)!=1{return fmt.Errorf("malformed native fmt load")}
        id:=op.Places[0]
        if id==0||int(id)>=len(d.fn.Places){return fmt.Errorf("native fmt load place is invalid")}
        place:=d.fn.Places[id]
        if place.Kind==IRPlaceField{
            if found,err:=d.genericRecordErrorField(v,op);found{return err}
            return d.immutableRangeInterfaceField(v,op)
        }
        if place.Kind==IRPlaceIndex{if family,ok:=d.q.closedIndexedInterfaceFormalFamily(d.fn,v,op);ok{return d.checkReturnedFamily(op,0,family)}}
        if place.Kind!=IRPlaceSymbol{return fmt.Errorf("native fmt dynamic nonlocal storage is not yet proved")}
        variant,_,err:=d.q.standardIOError(place.Symbol);if err!=nil{return err}
        if variant!=""{return d.nativeErrorFmt()} // actual stock errorString sentinel
        immutable,err:=d.selectedImmutableTextErrorLoad(op,v);if err!=nil{return err}
        if immutable{return d.nativeErrorFmt()}
        // The ordinary census treats every formal as nonlocal. Only
        // an independently checked immutable predeclared float64 formal
        // family may cross this particular formatter boundary.
        for _,formal:=range d.fn.Params{
            if formal==place.Symbol{
                if family,ok:=typedIRClosedScalarFormalFamily(d.q.program,d.q.familyBindings,d.fn,v,op);ok{return d.checkReturnedFamily(op,0,family)}
                break
            }
        }
        if place.Symbol==0||int(place.Symbol)>=len(d.q.program.Symbols)||!d.locals[place.Symbol]||d.escaped[place.Symbol]||d.q.program.Symbols[place.Symbol].Global{
            return fmt.Errorf("native fmt dynamic value from escaped/nonlocal storage is not yet proved")
        }
        if !d.nilFmtSupported()&&!d.definite[v]&&!d.checkedInterfaceLocalAssignment(v,place.Symbol){return fmt.Errorf("typed fmt possibly nil local argument is not yet proved")}
        if selected,ok:=d.checkedFmtLocalErrorCallWrite(v,place.Symbol);ok{return d.value(selected)}
        // A nonescaping local is initially nil. Every typed Store to
        // that exact slot must belong to the supported dynamic family.
        for _,source:=range d.writes[place.Symbol]{
            if err:=d.value(source);err!=nil{return err}
        }
        return nil
    }
    return fmt.Errorf("typed-ir native fmt dynamic producer operation %d is not yet proved",op.Op)
}

// Conservative nonnil proof for the actual pointer source of an
// interface box. A Go allocation or successful addressable place
// yields a nonnil pointer. Pointer conversions retain that identity.
// For a private local require a store in the same executed basic
// block before the actual load, and prove every reaching store source.
// Cycles, parameters, escaped/captured slots, unknown calls and typed
// nil zeros are intentionally unsupported at the fmt boundary.
func (d *typedIRFmtDomain) pointerNonNil(v IRValueID,seen map[IRValueID]bool)bool{
    if seen[v]{return false}
    seen[v]=true;defer delete(seen,v)
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return false}
    if _,ptr:=t.Underlying().(*types.Pointer);!ptr{return false}
    op,ok:=d.defs[v];if !ok{return false}
    switch op.Op{
    case IRNew:
        return true
    case IRAddress:
        if len(op.Places)!=1{return false}
        id:=op.Places[0];if id==0||int(id)>=len(d.fn.Places){return false}
        place:=d.fn.Places[id]
        switch place.Kind{
        case IRPlaceSymbol,IRPlaceField,IRPlaceIndex:return true
        case IRPlaceDeref:return d.pointerNonNil(place.Base,seen)
        }
    case IRConvert:
        return len(op.Inputs)==1&&d.pointerNonNil(op.Inputs[0],seen)
    case IRLoad:
        if len(op.Places)!=1{return false}
        id:=op.Places[0];if id==0||int(id)>=len(d.fn.Places){return false}
        place:=d.fn.Places[id]
        if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(d.q.program.Symbols)||
            !d.locals[place.Symbol]||d.escaped[place.Symbol]||d.q.program.Symbols[place.Symbol].Global{return false}
        writes:=d.writes[place.Symbol]
        if len(writes)==0{return false}
        if d.definite[v]{
            good:=true
            for _,from:=range writes{if !d.pointerNonNil(from,seen){good=false;break}}
            if good{return true}
        }
        // A separately checked source local may be assigned across
        // blocks. This route never relaxes the existing all-store,
        // escape, or callback proof and admits only exact allocations.
        return d.checkedPointerLocalAssignment(v,place.Symbol)
    }
    return false
}
